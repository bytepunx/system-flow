package cron

import (
	"strings"
	"testing"
	"time"
)

// S-0968 (ADR-0378 §5): a span holds its start and not its end, and runs past
// midnight when it ends before it starts.
func TestSpan(t *testing.T) {
	for _, tc := range []struct {
		spec, at string
		in       bool
		end      string
	}{
		{"22:00-07:00", "2026-12-15 21:59:59", false, "2026-12-16 07:00:00"},
		{"22:00-07:00", "2026-12-15 22:00:00", true, "2026-12-16 07:00:00"},
		{"22:00-07:00", "2026-12-31 23:30:00", true, "2027-01-01 07:00:00"},
		{"22:00-07:00", "2026-12-16 00:00:00", true, "2026-12-16 07:00:00"},
		{"22:00-07:00", "2026-12-16 06:59:59", true, "2026-12-16 07:00:00"},
		{"22:00-07:00", "2026-12-16 07:00:00", false, "2026-12-17 07:00:00"},
		{" 09:15-17:45 ", "2026-12-15 09:14:59", false, "2026-12-15 17:45:00"},
		{" 09:15-17:45 ", "2026-12-15 09:15:00", true, "2026-12-15 17:45:00"},
		{" 09:15-17:45 ", "2026-12-15 17:45:00", false, "2026-12-16 17:45:00"},
		{"22:00-00:00", "2026-12-15 23:59:00", true, "2026-12-16 00:00:00"},
		{"22:00-00:00", "2026-12-16 00:00:00", false, "2026-12-17 00:00:00"},
		{"00:00-23:59", "2026-12-15 23:59:30", false, "2026-12-16 23:59:00"},
	} {
		s, err := ParseSpan(tc.spec)
		if err != nil {
			t.Fatalf("ParseSpan(%q): %v", tc.spec, err)
		}
		if s.String() != strings.TrimSpace(tc.spec) {
			t.Errorf("ParseSpan(%q).String() = %q", tc.spec, s)
		}
		if got := s.Contains(at(tc.at)); got != tc.in {
			t.Errorf("%s contains %s: %v", s, tc.at, got)
		}
		if got := s.End(at(tc.at)); !got.Equal(at(tc.end)) {
			t.Errorf("%s ends after %s at %s, want %s", s, tc.at, got, tc.end)
		}
	}
	if (Span{}).Contains(at("2026-12-15 00:00:00")) {
		t.Error("the zero span contains midnight")
	}
}

// The span is judged in the zone of the time asked about, also where the
// clock goes back or forward over its end.
func TestSpanIsInTheTimesOwnZone(t *testing.T) {
	zone, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Skip("no zone data:", err)
	}
	s, err := ParseSpan("22:00-07:00")
	if err != nil {
		t.Fatal(err)
	}
	// 05:30 UTC is 23:30 the day before in Chicago
	utc := at("2026-12-15 05:30:00")
	if got, want := s.End(utc.In(zone)), at("2026-12-15 13:00:00"); !s.Contains(utc.In(zone)) || !got.Equal(want) {
		t.Errorf("at %s the span ends at %s, want %s", utc.In(zone), got, want)
	}
	// each end is after the time asked about, however the clock changes: the
	// 02:30 of 2026-03-08 does not exist, and the 01:30 of 2026-11-01 is twice
	for spec, from := range map[string]string{"22:00-02:30": "2026-03-08 04:00:00", "22:00-01:30": "2026-11-01 03:00:00"} {
		s, err := ParseSpan(spec)
		if err != nil {
			t.Fatal(err)
		}
		for now := at(from); now.Before(at(from).Add(12 * time.Hour)); now = now.Add(5 * time.Minute) {
			end := s.End(now.In(zone))
			if !end.After(now) || end.Sub(now) > 26*time.Hour {
				t.Errorf("%s: at %s the span ends at %s", spec, now.In(zone), end)
			}
		}
	}
}

func TestParseSpanRefuses(t *testing.T) {
	for spec, want := range map[string]string{
		"":                  "is not a span",
		"22:00":             "is not a span",
		"22:00-":            "is not a span",
		"-07:00":            "is not a span",
		"22-07":             "is not a span",
		"9:00-17:00":        "is not a span",
		"09:0-17:00":        "is not a span",
		"24:00-07:00":       "is not a span",
		"22:00-07:60":       "is not a span",
		"10pm-7am":          "is not a span",
		"22:00 - 07:00":     "is not a span",
		"22:00-07:00-08:00": "is not a span",
		"22:00:00-07:00:00": "is not a span",
		"07:00-07:00":       "ends when it starts",
	} {
		_, err := ParseSpan(spec)
		if err == nil {
			t.Errorf("ParseSpan(%q) took it, want a refusal", spec)
			continue
		}
		if msg := err.Error(); !strings.Contains(msg, want) || !strings.Contains(msg, "22:00-07:00, HH:MM-HH:MM") {
			t.Errorf("ParseSpan(%q) = %q, want it to say %q and what to write", spec, msg, want)
		}
	}
}
