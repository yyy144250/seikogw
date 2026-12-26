package metering

import (
	"testing"
	"time"
)

func TestProjectWeekBoundaries(t *testing.T) {
	loc := time.FixedZone("local", 8*3600)
	monday := time.Date(2026, 1, 5, 0, 0, 0, 0, loc)
	for _, tc := range []struct {
		now             time.Time
		offset, daysAgo int
	}{
		{monday, 0, 0}, {monday.Add(-time.Millisecond), 0, 7},
		{monday.AddDate(0, 0, 6), 0, 0}, {monday.AddDate(0, 0, 6), 1, 7},
		{monday.AddDate(0, 0, 6), RollingWeek, -6}, {monday, OldestWeek, 49},
	} {
		p, err := ProjectWeek(tc.now, tc.offset)
		end := monday.AddDate(0, 0, -tc.daysAgo)
		want := ProjectPeriod{Days: 7, Until: end.UnixMilli(), From: end.AddDate(0, 0, -7).UnixMilli(), Previous: end.AddDate(0, 0, -14).UnixMilli()}
		if err != nil || p != want {
			t.Fatalf("%+v: %+v %v, want %+v", tc, p, err, want)
		}
	}
	for _, n := range []int{-2, 8, 1 << 30} {
		if _, err := ProjectWeek(monday, n); err == nil {
			t.Fatal(n)
		}
	}
}

func TestProjectWeekClockChange(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		month      time.Month
		day, hours int
	}{{time.March, 9, 167}, {time.November, 2, 169}} {
		now := time.Date(2026, tc.month, tc.day, 15, 0, 0, 0, loc)
		p, err := ProjectWeek(now, 0)
		if err != nil || p.Until-p.From != int64(tc.hours)*time.Hour.Milliseconds() {
			t.Fatalf("%+v %v", p, err)
		}
		before, _ := ProjectWeek(now, 1)
		if before.From != p.Previous || before.Until != p.From {
			t.Fatal(before, p)
		}
	}
}
