package main

import (
	"testing"
	"time"
)

func TestSuppressNearbyPeaksOnlyKeptPeaksSuppress(t *testing.T) {
	base := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	at := func(seconds int) time.Time { return base.Add(time.Duration(seconds) * time.Second) }

	// best-first: a peak at T, a row 55s later that it suppresses, and a
	// separate moment 110s after T. The old SQL let the suppressed T+55 row
	// knock out T+110; only kept peaks should count.
	candidates := []rollingPeak{
		{CreatedAt: at(0), RollingSum: 300},
		{CreatedAt: at(55), RollingSum: 250},
		{CreatedAt: at(110), RollingSum: 200},
		{CreatedAt: at(-30), RollingSum: 150},
		{CreatedAt: at(400), RollingSum: 100},
	}

	got := suppressNearbyPeaks(candidates, time.Minute, 10)

	want := []time.Time{at(0), at(110), at(400)}
	if len(got) != len(want) {
		t.Fatalf("kept %d peaks %v, want %v", len(got), got, want)
	}
	for i := range want {
		if !got[i].CreatedAt.Equal(want[i]) {
			t.Errorf("peak %d at %v, want %v", i, got[i].CreatedAt, want[i])
		}
	}
}

func TestSuppressNearbyPeaksStopsAtLimit(t *testing.T) {
	base := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	var candidates []rollingPeak
	for i := 0; i < 10; i++ {
		candidates = append(candidates, rollingPeak{CreatedAt: base.Add(time.Duration(i) * 5 * time.Minute), RollingSum: 100 - i})
	}

	got := suppressNearbyPeaks(candidates, time.Minute, 3)
	if len(got) != 3 || got[2].RollingSum != 98 {
		t.Fatalf("got %v, want the first 3 candidates", got)
	}
}

func TestLevelEmoteCodesCoverBothEras(t *testing.T) {
	codes := map[string]bool{}
	for _, code := range levelEmoteCodes() {
		codes[code] = true
	}
	for _, want := range []string{lul_kekw_icant, pog_pogcrazy_letsgo, "LUL", "KEKW", "ICANT", "Pog", "Cereal"} {
		if !codes[want] {
			t.Errorf("missing %s", want)
		}
	}
	if codes["two"] {
		t.Errorf("+2/-2 can go negative and must not count toward the level")
	}
}
