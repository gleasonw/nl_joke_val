package main

import (
	"testing"
	"time"
)

func TestPickDailyWinners(t *testing.T) {
	day1 := time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)
	day2 := day1.AddDate(0, 0, 1)

	rows := []dailyEmoteSum{
		{Day: day2, EmoteID: 4, Code: "Pog", Sum: 50},
		{Day: day1, EmoteID: 1, Code: "KEKW", Sum: 100},
		{Day: day1, EmoteID: 2, Code: "COPIUM", Sum: 300},
		{Day: day1, EmoteID: 3, Code: "Sure", Sum: 20},
		{Day: day2, EmoteID: 5, Code: "NOOO", Sum: 50},
		{Day: day2, EmoteID: 1, Code: "KEKW", Sum: 10},
	}

	got := pickDailyWinners(rows)
	if len(got) != 2 {
		t.Fatalf("got %d winners, want 2: %v", len(got), got)
	}

	if !got[0].Day.Equal(day1) || got[0].Code != "COPIUM" || got[0].Sum != 300 || got[0].Total != 420 {
		t.Errorf("day 1 winner = %+v, want COPIUM 300 of 420", got[0])
	}
	// tie on day 2: lower emote id wins
	if !got[1].Day.Equal(day2) || got[1].Code != "Pog" || got[1].Total != 110 {
		t.Errorf("day 2 winner = %+v, want Pog with total 110", got[1])
	}
}

func TestPickDailyWinnersEmpty(t *testing.T) {
	if got := pickDailyWinners(nil); len(got) != 0 {
		t.Fatalf("got %v, want no winners", got)
	}
}
