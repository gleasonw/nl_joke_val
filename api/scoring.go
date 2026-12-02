package main

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Clip peaks are ranked by how big a reaction was relative to how busy chat
// was that stream, not by raw counts. Otherwise the biggest-audience days
// dominate every ranking.
//
// A stream's "level" is the average number of emote uses (each user counted
// once per emote per tick, where we have that) per 10 second tick, across
// every emote except the +2/-2 tracker, which can go negative. Streams are
// keyed by UTC day: NL streams sit well inside one.
//
// Older days stored LUL/KEKW/ICANT only in the combined emote and newer days
// only individually, so including both keeps the level comparable across eras.

// emoteValueSQL is what a row contributes: unique chatters when recorded,
// raw message count for older rows.
const emoteValueSQL = "COALESCE(chatters, count)"

// a stream needs at least this level, so a dead chat can't produce huge ratios.
const minStreamLevel = 1.0

func ensureScoringSchema(db *gorm.DB) error {
	statements := []string{
		"ALTER TABLE emote_counts ADD COLUMN IF NOT EXISTS chatters integer",
		"ALTER TABLE top_clips ADD COLUMN IF NOT EXISTS score double precision",
		"CREATE TABLE IF NOT EXISTS stream_levels (day date PRIMARY KEY, level double precision NOT NULL)",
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
	SELECT (created_at AT TIME ZONE 'UTC')::date AS day,
		GREATEST(SUM(%s)::float8 / COUNT(DISTINCT created_at), %f) AS level
	FROM emote_counts
	WHERE emote_id NOT IN (SELECT id FROM emotes WHERE code = 'two')
	AND %s
	GROUP BY 1`, emoteValueSQL, minStreamLevel, where)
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
	if err := db.Raw("SELECT EXISTS (SELECT 1 FROM stream_levels)").Scan(&haveLevels).Error; err != nil {
		return err
	}
	if err := db.Raw("SELECT EXISTS (SELECT 1 FROM top_clips WHERE score IS NULL)").Scan(&unscored).Error; err != nil {
		return err
	}

	started := time.Now()

	if unscored {
		// top clips ranked before scores existed need a full rebuild, which
		// also computes every stream's level
		fmt.Println("rebuilding top clips with stream-relative scores")
		if err := initializeTopClips(db); err != nil {
			return fmt.Errorf("rebuilding top clips: %w", err)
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
