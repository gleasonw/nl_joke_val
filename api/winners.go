package main

import (
	"fmt"
	"sort"
	"time"

	"gorm.io/gorm"
)

type StreamWinnersInput struct {
	Year int `query:"year" minimum:"2023" maximum:"2100"`
}

// StreamWinner is the emote chat used most on one stream day.
type StreamWinner struct {
	Day      time.Time `json:"day"`
	EmoteID  int       `json:"emote_id"`
	Code     string    `json:"code"`
	EmoteURL string    `json:"emote_url"`
	HexColor string    `json:"hex_color"`
	Sum      int       `json:"sum"`
	// Total is every tracked emote used that day, so Sum/Total is the winner's share.
	Total int `json:"total"`
}

type StreamWinnersOutput struct {
	Body []StreamWinner
}

type dailyEmoteSum struct {
	Day      time.Time
	EmoteID  int
	Code     string
	EmoteURL string
	HexColor string
	Sum      int
}

// pickDailyWinners reduces per-emote daily sums to one winner per day, ordered
// by day. Ties go to the lower emote id so the result is stable.
func pickDailyWinners(rows []dailyEmoteSum) []StreamWinner {
	byDay := map[time.Time]*StreamWinner{}
	for _, row := range rows {
		day := row.Day.UTC().Truncate(24 * time.Hour)
		winner, ok := byDay[day]
		if !ok {
			winner = &StreamWinner{Day: day}
			byDay[day] = winner
		}
		winner.Total += row.Sum
		if winner.Code == "" || row.Sum > winner.Sum || (row.Sum == winner.Sum && row.EmoteID < winner.EmoteID) {
			winner.EmoteID = row.EmoteID
			winner.Code = row.Code
			winner.EmoteURL = row.EmoteURL
			winner.HexColor = row.HexColor
			winner.Sum = row.Sum
		}
	}

	winners := make([]StreamWinner, 0, len(byDay))
	for _, winner := range byDay {
		if winner.Total > 0 {
			winners = append(winners, *winner)
		}
	}
	sort.Slice(winners, func(i, j int) bool { return winners[i].Day.Before(winners[j].Day) })
	return winners
}

func selectStreamWinners(p StreamWinnersInput, db *gorm.DB) (*StreamWinnersOutput, error) {
	year := p.Year
	if year == 0 {
		year = time.Now().UTC().Year()
	}
	start := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(1, 0, 0)

	query, args, err := statementBuilder().
		Select("daily.bucket AS day", "daily.emote_id", "emotes.code", "emotes.url AS emote_url", "emotes.hex_color", "daily.sum").
		From(fmt.Sprintf("%s daily", dailyViewAggregate)).
		Join("emotes ON emotes.id = daily.emote_id").
		Where("emotes.code <> 'two'").
		Where("daily.bucket >= ? AND daily.bucket < ?", start, end).
		Where("daily.sum > 0").
		ToSql()
	if err != nil {
		return nil, err
	}

	var rows []dailyEmoteSum
	if err := db.Raw(query, args...).Scan(&rows).Error; err != nil {
		fmt.Println("error selecting stream winners", err)
		return nil, err
	}

	return &StreamWinnersOutput{Body: pickDailyWinners(rows)}, nil
}
