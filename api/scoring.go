package main

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Clip peaks are ranked by how big a reaction was relative to how busy chat
// was that stream, not by raw counts. Otherwise the biggest-audience days
// dominate every ranking.
//
// A stream's "level" is its average emote activity per active 10 second slot.
// Two things keep it comparable across the years of history:
//   - it only counts the emotes tracked since the start (levelEmoteCodes).
//     Early streams tracked ~18 emotes and later ones ~100, so counting every
//     emote made early streams look quiet and their clips score 3-5x higher.
//   - it averages over 10 second slots of clock time that had any activity,
//     not over rows. Early data was recorded several times per 10 seconds and
//     sometimes for hours outside the stream.
// Streams are keyed by UTC day: NL streams sit well inside one.

// scoringVersion changes whenever levels or scores are computed differently;
// startup rebuilds stored levels and top clips when it doesn't match.
const scoringVersion = 2

// emoteValueSQL is what a row contributes: unique chatters when recorded,
// raw message count for older rows.
const emoteValueSQL = "COALESCE(chatters, count)"

// a stream needs at least this level, so a dead chat can't produce huge ratios.
const minStreamLevel = 1.0

// levelEmoteCodes are the emotes tracked through all of history. Older days
// stored LUL/KEKW/ICANT and Pog/POGCRAZY/LETSGO only in the combined emotes
// and newer days only individually, so both forms are included.
func levelEmoteCodes() []string {
	codes := []string{lul_kekw_icant, pog_pogcrazy_letsgo}
	for _, code := range legacyCodes() {
		if code != "two" {
			codes = append(codes, code)
		}
	}
	return codes
}

func sqlStringList(values []string) string {
	quoted := make([]string, len(values))
	for i, value := range values {
		quoted[i] = "'" + strings.ReplaceAll(value, "'", "''") + "'"
	}
	return strings.Join(quoted, ", ")
}

func ensureScoringSchema(db *gorm.DB) error {
	statements := []string{
		"ALTER TABLE emote_counts ADD COLUMN IF NOT EXISTS chatters integer",
		"ALTER TABLE top_clips ADD COLUMN IF NOT EXISTS score double precision",
		"CREATE TABLE IF NOT EXISTS stream_levels (day date PRIMARY KEY, level double precision NOT NULL)",
		"CREATE TABLE IF NOT EXISTS scoring_meta (id integer PRIMARY KEY, version integer NOT NULL)",
	}
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return fmt.Errorf("%s: %w", statement, err)
		}
	}
	return nil
}

func streamLevelSelect(where string) string {
	return fmt.Sprintf(`
	SELECT (slot AT TIME ZONE 'UTC')::date AS day, GREATEST(AVG(n), %f) AS level
	FROM (
		SELECT date_bin('10 seconds', created_at, timestamptz '2000-01-01 00:00:00+00') AS slot,
			SUM(%s)::float8 AS n
		FROM emote_counts
		WHERE emote_id IN (SELECT id FROM emotes WHERE code IN (%s))
		AND %s
		GROUP BY 1
		HAVING SUM(%s) > 0
	) active_slots
	GROUP BY 1`, minStreamLevel, emoteValueSQL, sqlStringList(levelEmoteCodes()), where, emoteValueSQL)
}

// windowSlotsSQL is how many 10 second slots a rolling window covers: rows
// within the window plus the slot the earliest row represents.
func windowSlotsSQL(grouping string) string {
	return fmt.Sprintf("((EXTRACT(epoch FROM INTERVAL '%s') + 5) / 10)", grouping)
}

// refreshStreamLevels recomputes the level of every stream since the given time
// (zero time for all of them).
func refreshStreamLevels(db *gorm.DB, since time.Time) error {
	query := fmt.Sprintf(`
	INSERT INTO stream_levels (day, level)
	%s
	ON CONFLICT (day) DO UPDATE SET level = EXCLUDED.level`, streamLevelSelect("created_at >= $1"))
	return db.Exec(query, since).Error
}

// streamLevelsCTE yields (day, level) for every stream. Today's stream may
// still be live, so its level is computed from its rows so far.
func streamLevelsCTE() string {
	todayStart := "(date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC')"
	return fmt.Sprintf(`
	stream_level AS (
		SELECT day, level FROM stream_levels WHERE day < (now() AT TIME ZONE 'UTC')::date
		UNION ALL
		%s
	)`, streamLevelSelect("created_at >= "+todayStart))
}

// prepareScoring adds the scoring columns, which must exist before chat counts
// are inserted, then backfills in the background. Backfilling scans every
// past stream, which can take a while on the full history, so it must not
// hold up startup. Until it finishes, past streams have no level: clip queries
// skip them and stored top clips show raw counts.
func prepareScoring(db *gorm.DB) error {
	if err := ensureScoringSchema(db); err != nil {
		return err
	}
	go func() {
		if err := backfillScoring(db); err != nil {
			fmt.Println("error backfilling clip scoring", err)
		}
	}()
	return nil
}

func backfillScoring(db *gorm.DB) error {
	var haveLevels, unscored bool
	var version int
	if err := db.Raw("SELECT EXISTS (SELECT 1 FROM stream_levels)").Scan(&haveLevels).Error; err != nil {
		return err
	}
	if err := db.Raw("SELECT EXISTS (SELECT 1 FROM top_clips WHERE score IS NULL)").Scan(&unscored).Error; err != nil {
		return err
	}
	if err := db.Raw("SELECT COALESCE((SELECT version FROM scoring_meta WHERE id = 1), 0)").Scan(&version).Error; err != nil {
		return err
	}

	started := time.Now()

	if unscored || version != scoringVersion {
		// scores computed differently (or not at all) need a full rebuild,
		// which also recomputes every stream's level
		fmt.Printf("rebuilding top clips for scoring version %d (stored %d)\n", scoringVersion, version)
		if err := initializeTopClips(db); err != nil {
			return fmt.Errorf("rebuilding top clips: %w", err)
		}
		err := db.Exec(`INSERT INTO scoring_meta (id, version) VALUES (1, ?)
			ON CONFLICT (id) DO UPDATE SET version = EXCLUDED.version`, scoringVersion).Error
		if err != nil {
			return fmt.Errorf("recording scoring version: %w", err)
		}
	} else {
		since := time.Now().AddDate(0, 0, -3)
		if !haveLevels {
			since = time.Time{}
		}
		if err := refreshStreamLevels(db, since); err != nil {
			return fmt.Errorf("refreshing stream levels: %w", err)
		}
	}

	fmt.Println("clip scoring backfill finished in", time.Since(started).Round(time.Second))
	return nil
}
