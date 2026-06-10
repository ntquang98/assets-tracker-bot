package app

import (
	"testing"
	"time"

	"assets-tracker/internal/domain"
)

func TestParsePollTimesVN(t *testing.T) {
	times, err := ParsePollTimesVN("16:05,09:05,12:35")
	if err != nil {
		t.Fatal(err)
	}
	if got := formatPollTimesVN(times); got != "09:05,12:35,16:05" {
		t.Fatalf("poll times = %q", got)
	}
}

func TestParsePollTimesVNRejectsDuplicates(t *testing.T) {
	if _, err := ParsePollTimesVN("09:05,09:05"); err == nil {
		t.Fatal("expected duplicate poll time error")
	}
}

func TestNextPollTime(t *testing.T) {
	loc := mustVietnamLocation(t)
	times, err := ParsePollTimesVN("09:05,12:35,16:05")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		now  time.Time
		want string
	}{
		{
			name: "before first poll",
			now:  time.Date(2026, 6, 10, 8, 0, 0, 0, loc),
			want: "2026-06-10 09:05",
		},
		{
			name: "at poll time moves forward",
			now:  time.Date(2026, 6, 10, 9, 5, 0, 0, loc),
			want: "2026-06-10 12:35",
		},
		{
			name: "after last poll moves to next day",
			now:  time.Date(2026, 6, 10, 16, 6, 0, 0, loc),
			want: "2026-06-11 09:05",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := nextPollTime(tc.now, loc, times).Format("2006-01-02 15:04")
			if got != tc.want {
				t.Fatalf("next poll = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestNextSummaryTimeUsesFinalPoll(t *testing.T) {
	loc := mustVietnamLocation(t)
	times, err := ParsePollTimesVN("09:05,12:35,16:05")
	if err != nil {
		t.Fatal(err)
	}

	beforeFinal := time.Date(2026, 6, 10, 12, 36, 0, 0, loc)
	if got := nextSummaryTime(beforeFinal, loc, times).Format("2006-01-02 15:04"); got != "2026-06-10 16:05" {
		t.Fatalf("next summary = %s", got)
	}

	afterFinal := time.Date(2026, 6, 10, 16, 6, 0, 0, loc)
	if got := nextSummaryTime(afterFinal, loc, times).Format("2006-01-02 15:04"); got != "2026-06-11 16:05" {
		t.Fatalf("next summary = %s", got)
	}
}

func TestIsFinalPollTime(t *testing.T) {
	loc := mustVietnamLocation(t)
	times, err := ParsePollTimesVN("09:05,12:35,16:05")
	if err != nil {
		t.Fatal(err)
	}
	if isFinalPollTime(time.Date(2026, 6, 10, 12, 35, 0, 0, loc), loc, times) {
		t.Fatal("12:35 should not be final")
	}
	if !isFinalPollTime(time.Date(2026, 6, 10, 16, 5, 0, 0, loc), loc, times) {
		t.Fatal("16:05 should be final")
	}
}

func mustVietnamLocation(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(domain.VietnamLocation)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}
