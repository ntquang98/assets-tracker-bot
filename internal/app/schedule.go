package app

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const DefaultPollTimesVN = "09:05,12:35,16:05"

type PollSchedule struct {
	Times []time.Duration
}

func DefaultPollSchedule() PollSchedule {
	times, err := ParsePollTimesVN(DefaultPollTimesVN)
	if err != nil {
		panic(err)
	}
	return PollSchedule{Times: times}
}

func ParsePollTimesVN(raw string) ([]time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = DefaultPollTimesVN
	}
	parts := strings.Split(raw, ",")
	times := make([]time.Duration, 0, len(parts))
	seen := map[time.Duration]bool{}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("poll time must not be empty")
		}
		parsed, err := time.Parse("15:04", part)
		if err != nil {
			return nil, fmt.Errorf("invalid poll time %q; use HH:MM", part)
		}
		offset := time.Duration(parsed.Hour())*time.Hour + time.Duration(parsed.Minute())*time.Minute
		if seen[offset] {
			return nil, fmt.Errorf("duplicate poll time %q", part)
		}
		seen[offset] = true
		times = append(times, offset)
	}
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	return times, nil
}

func nextPollTime(now time.Time, loc *time.Location, pollTimes []time.Duration) time.Time {
	if len(pollTimes) == 0 {
		pollTimes = DefaultPollSchedule().Times
	}
	local := now.In(loc)
	for _, pollTime := range pollTimes {
		candidate := timeOnLocalDate(local, pollTime, loc)
		if candidate.After(local) {
			return candidate
		}
	}
	return timeOnLocalDate(local.Add(24*time.Hour), pollTimes[0], loc)
}

func nextSummaryTime(now time.Time, loc *time.Location, pollTimes []time.Duration) time.Time {
	if len(pollTimes) == 0 {
		pollTimes = DefaultPollSchedule().Times
	}
	lastPoll := pollTimes[len(pollTimes)-1]
	local := now.In(loc)
	candidate := timeOnLocalDate(local, lastPoll, loc)
	if candidate.After(local) {
		return candidate
	}
	return timeOnLocalDate(local.Add(24*time.Hour), lastPoll, loc)
}

func isFinalPollTime(pollTime time.Time, loc *time.Location, pollTimes []time.Duration) bool {
	if len(pollTimes) == 0 {
		pollTimes = DefaultPollSchedule().Times
	}
	local := pollTime.In(loc)
	final := pollTimes[len(pollTimes)-1]
	return time.Duration(local.Hour())*time.Hour+time.Duration(local.Minute())*time.Minute == final
}

func formatPollTimesVN(pollTimes []time.Duration) string {
	if len(pollTimes) == 0 {
		pollTimes = DefaultPollSchedule().Times
	}
	parts := make([]string, 0, len(pollTimes))
	for _, pollTime := range pollTimes {
		hour := int(pollTime / time.Hour)
		minute := int((pollTime % time.Hour) / time.Minute)
		parts = append(parts, fmt.Sprintf("%02d:%02d", hour, minute))
	}
	return strings.Join(parts, ",")
}

func timeOnLocalDate(local time.Time, offset time.Duration, loc *time.Location) time.Time {
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc).Add(offset)
}
