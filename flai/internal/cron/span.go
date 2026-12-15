package cron

import (
	"fmt"
	"strings"
	"time"
)

// Span is a part of every day, from one wall-clock time to another, past
// midnight when it ends before it starts (ADR-0378). It names no time zone:
// it is judged in the zone of the time it is asked about.
type Span struct {
	spec string
	// from and to are minutes into the day; from is inside, to is not.
	from, to int
}

// ParseSpan reads a span written HH:MM-HH:MM in 24-hour time.
func ParseSpan(spec string) (Span, error) {
	const hint = "write one such as 22:00-07:00, HH:MM-HH:MM in 24-hour time"
	spec = strings.TrimSpace(spec)
	fromText, toText, _ := strings.Cut(spec, "-")
	from, fromOK := clock(fromText)
	to, toOK := clock(toText)
	if !fromOK || !toOK {
		return Span{}, fmt.Errorf("%q is not a span of the day; %s", spec, hint)
	}
	if from == to {
		return Span{}, fmt.Errorf("%q ends when it starts, so it is no span of the day; %s", spec, hint)
	}
	return Span{spec: spec, from: from, to: to}, nil
}

// clock reads HH:MM as minutes into the day.
func clock(text string) (int, bool) {
	hour, minute, ok := strings.Cut(text, ":")
	h, hOK := number(hour)
	m, mOK := number(minute)
	if !ok || !hOK || !mOK || len(hour) != 2 || len(minute) != 2 || h > 23 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

// String returns the span as it was written, trimmed.
func (s Span) String() string { return s.spec }

// Contains says whether t, on the wall clock of its own zone, is inside the
// span. The zero Span contains no time.
func (s Span) Contains(t time.Time) bool {
	at := t.Hour()*60 + t.Minute()
	if s.from < s.to {
		return s.from <= at && at < s.to
	}
	return s.from > s.to && (at >= s.from || at < s.to)
}

// End is when the span next ends after t, in t's zone.
func (s Span) End(t time.Time) time.Time {
	y, m, d := t.Date()
	if t.Hour()*60+t.Minute() >= s.to {
		d++
	}
	end := time.Date(y, m, d, s.to/60, s.to%60, 0, 0, t.Location())
	if !end.After(t) {
		// the clock went back over the end: t is in the repeated hour, and
		// time.Date gave the first of the two
		end = end.Add(time.Hour)
	}
	return end
}
