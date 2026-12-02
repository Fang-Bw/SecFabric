package filter

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type TimeSpec struct {
	Earliest string `json:"earliest"`
	Latest   string `json:"latest"`
	TZ       string `json:"tz,omitempty"`
}
type TimeRange struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

var relative = regexp.MustCompile(`^(now|-[0-9]+[smhdw])(?:@([smhdw]))?$`)

func ResolveTime(s TimeSpec, now time.Time, maxSpan time.Duration) (TimeRange, error) {
	if maxSpan <= 0 {
		maxSpan = 30 * 24 * time.Hour
	}
	if s.Earliest == "" {
		s.Earliest = "-1h"
	}
	if s.Latest == "" {
		s.Latest = "now"
	}
	loc := time.UTC
	var err error
	if s.TZ != "" {
		loc, err = time.LoadLocation(s.TZ)
		if err != nil {
			return TimeRange{}, fmt.Errorf("invalid IANA timezone")
		}
	}
	from, err := parseTime(s.Earliest, now.In(loc))
	if err != nil {
		return TimeRange{}, err
	}
	to, err := parseTime(s.Latest, now.In(loc))
	if err != nil {
		return TimeRange{}, err
	}
	if !from.Before(to) || to.Sub(from) > maxSpan {
		return TimeRange{}, fmt.Errorf("time range must be positive and within the configured span")
	}
	return TimeRange{from.UTC(), to.UTC()}, nil
}
func parseTime(s string, now time.Time) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, nil
	}
	m := relative.FindStringSubmatch(s)
	if m == nil {
		return time.Time{}, fmt.Errorf("invalid relative or RFC3339 time")
	}
	t := now
	if m[1] != "now" {
		raw := strings.TrimPrefix(m[1], "-")
		n, err := strconv.ParseInt(raw[:len(raw)-1], 10, 64)
		unit := map[byte]time.Duration{'s': time.Second, 'm': time.Minute, 'h': time.Hour, 'd': 24 * time.Hour, 'w': 7 * 24 * time.Hour}[raw[len(raw)-1]]
		if err != nil || n > int64((1<<63-1)/unit) {
			return time.Time{}, fmt.Errorf("relative time overflow")
		}
		t = t.Add(-time.Duration(n) * unit)
	}
	if m[2] != "" {
		t = align(t, m[2])
	}
	return t, nil
}
func align(t time.Time, unit string) time.Time {
	y, m, d := t.Date()
	h, min, s := t.Clock()
	switch unit {
	case "w":
		d -= int(t.Weekday())
		h, min, s = 0, 0, 0
	case "d":
		h, min, s = 0, 0, 0
	case "h":
		min, s = 0, 0
	case "m":
		s = 0
	}
	return time.Date(y, m, d, h, min, s, 0, t.Location())
}
