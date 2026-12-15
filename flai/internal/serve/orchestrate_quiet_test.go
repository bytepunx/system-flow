//go:build !windows

package serve

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// hostZone is the host's zone in the tests of the quiet hours, six hours
// behind UTC, so that a span read in UTC would fail them.
var hostZone = time.FixedZone("host", -6*60*60)

// hostTime is hour:minute on the host's clock, day days after 1 January 2030.
func hostTime(day, hour, minute int) time.Time {
	return time.Date(2030, 1, 1+day, hour, minute, 0, 0, hostZone)
}

// orchestration writes the lab's manifest with settings, each a line of its
// orchestration block.
func (lab *orchestrateLab) orchestration(settings ...string) {
	lab.t.Helper()
	m := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\norchestration:\n  " + strings.Join(settings, "\n  ") + "\n"
	if err := os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), []byte(m), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// restarted has the lab's orchestrator made again at, as by a flai serve
// started again, on the host's zone.
func (lab *orchestrateLab) restarted(at time.Time) {
	lab.at = at
	lab.orch = newOrchestrator(lab.orch.o, lab.entry(), lab.l)
	lab.orch.zone = hostZone
}

// logged counts the lines of the lab's log that say what.
func (lab *orchestrateLab) logged(what string) int {
	lab.logs.mu.Lock()
	defer lab.logs.mu.Unlock()
	return strings.Count(lab.logs.buf.String(), what)
}

// startsAt looks at, and again once what that look queued has waited out
// coalesce, and returns the reasons of the run that started, once it has
// ended; nil when none did.
func (lab *orchestrateLab) startsAt(at time.Time) []string {
	lab.t.Helper()
	before := lab.orchestrator()
	for _, lab.at = range []time.Time{at, at.Add(manifest.DefaultCoalesce)} {
		lab.look()
		if run := lab.orchestrator(); run != nil && (before == nil || run.Session != before.Session) {
			lab.ended(run.Session)
			return lab.reasonsGiven(run.PID)
		}
	}
	return nil
}

// startedFrom is when a run started, looking every half hour from from up to
// to, as 15:04 on the host's clock.
func (lab *orchestrateLab) startedFrom(from, to time.Time) []string {
	lab.t.Helper()
	var out []string
	for at := from; !at.After(to); at = at.Add(30 * time.Minute) {
		if lab.startsAt(at) != nil {
			out = append(out, at.In(hostZone).Format("02 15:04"))
		}
	}
	return out
}

// scheduled turns the lab's orchestrator on at, with settings, so that the
// schedule among them is set then.
func (lab *orchestrateLab) scheduled(at time.Time, settings ...string) {
	lab.t.Helper()
	lab.orchestration(settings...)
	lab.restarted(at)
	lab.firstRun(at)
}

// S-0968 criterion 1, ADR-0378 §1: a frequency comes round that long after it
// was set, and again that long after it last did, with no quiet hours at any
// hour of the day.
func TestAFrequencyComesRoundEveryTimeItPasses(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.scheduled(hostTime(0, 20, 0), "schedule: 2h")
	got := lab.startedFrom(hostTime(0, 20, 30), hostTime(1, 2, 30))
	if want := []string{"01 22:00", "02 00:00", "02 02:00"}; !slices.Equal(got, want) {
		t.Errorf("started at %v, want %v", got, want)
	}
	if got := lab.startsAt(hostTime(1, 4, 0)); !slices.Equal(got, []string{"schedule 2h came round"}) {
		t.Errorf("FLAI_REASONS = %q, want the schedule's", got)
	}
}

// ADR-0378 §2: a frequency is counted from when it last came round across a
// flai serve started again, comes round once for what passed while none ran,
// and is counted from the start when it was changed meanwhile.
func TestAFrequencyGoesOnAcrossARestart(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.scheduled(hostTime(0, 9, 0), "schedule: 1d")
	lab.restarted(hostTime(0, 21, 0))
	if got := lab.startedFrom(hostTime(0, 21, 0), hostTime(1, 10, 0)); !slices.Equal(got, []string{"02 09:00"}) {
		t.Fatalf("started at %v, want a day after it was set", got)
	}
	lab.restarted(hostTime(1, 20, 0))
	if got := lab.startedFrom(hostTime(1, 20, 0), hostTime(2, 10, 0)); !slices.Equal(got, []string{"03 09:00"}) {
		t.Fatalf("started at %v, want a day after it last came round", got)
	}
	lab.restarted(hostTime(5, 12, 0))
	if got := lab.startedFrom(hostTime(5, 12, 0), hostTime(6, 11, 30)); !slices.Equal(got, []string{"06 12:00"}) {
		t.Fatalf("started at %v, want once for the days no flai serve ran", got)
	}
	lab.orchestration("schedule: 3h")
	lab.restarted(hostTime(6, 11, 30))
	if got := lab.startedFrom(hostTime(6, 11, 30), hostTime(6, 15, 0)); !slices.Equal(got, []string{"07 14:30"}) {
		t.Fatalf("started at %v, want three hours after the restart that saw it", got)
	}
	// with the action off nothing is kept to go on from
	lab.cfg.Orchestrate = false
	lab.look()
	if q := lab.o.Dir.reasonQueue(lab.root); q.Schedule != "" || q.Marked != "" {
		t.Errorf("kept with orchestrate off: %+v", q)
	}
}

// ADR-0378 §2, §3: a cron expression is tied to the clock, so nothing of it
// is kept, and a restart takes its next time from then.
func TestACronScheduleKeepsNoMark(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.scheduled(hostTime(0, 9, 0), `schedule: "0 * * * *"`)
	if q := lab.o.Dir.reasonQueue(lab.root); q.Schedule != "" || q.Marked != "" {
		t.Errorf("kept for a cron expression: %+v", q)
	}
	lab.restarted(hostTime(0, 12, 30))
	if got := lab.startedFrom(hostTime(0, 12, 30), hostTime(0, 13, 30)); !slices.Equal(got, []string{"01 13:00"}) {
		t.Errorf("started at %v, want the hour after the restart", got)
	}
}

// S-0968 criterion 2, ADR-0378 §5, §6: inside the quiet hours, on the host's
// clock and past midnight, an event starts nothing and waits, and one run
// starts for every one of them when the span ends.
func TestQuietHoursHoldEventsUntilTheyEnd(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.history()
	one, _ := lab.inProgress("One")
	two, _ := lab.inProgress("Two")
	lab.scheduled(hostTime(0, 21, 0), "quiet_hours: \"22:00-07:00\"")
	lab.moveAt(one, workitem.Review, hostTime(0, 22, 10))
	if got := lab.startedFrom(hostTime(0, 22, 15), hostTime(1, 0, 15)); got != nil {
		t.Fatalf("started at %v, in the quiet hours", got)
	}
	lab.moveAt(two, workitem.Review, hostTime(1, 1, 0))
	lab.restarted(hostTime(1, 1, 5)) // the hold is the span's, not the process's
	if got := lab.startedFrom(hostTime(1, 1, 5), hostTime(1, 6, 35)); got != nil {
		t.Fatalf("started at %v, in the quiet hours", got)
	}
	if got := lab.startsAt(hostTime(1, 6, 59)); got != nil {
		t.Fatalf("started for %q a minute before the end", got)
	}
	lab.at = hostTime(1, 7, 0)
	before := lab.orchestrator()
	lab.look() // at once: they waited out coalesce long ago
	run := lab.orchestrator()
	if run.Session == before.Session {
		t.Fatal("not started when the quiet hours ended")
	}
	lab.ended(run.Session)
	want := []string{"moved " + one + " to review: One", "moved " + two + " to review: Two"}
	if got := lab.reasonsGiven(run.PID); !slices.Equal(got, want) {
		t.Errorf("FLAI_REASONS = %q, want %q", got, want)
	}
	if got := lab.startedFrom(hostTime(1, 7, 30), hostTime(1, 9, 0)); got != nil {
		t.Errorf("started again at %v, with nothing queued", got)
	}
	// once by each of the two orchestrators the span saw
	if n := lab.logged("orchestrator held for quiet hours"); n != 2 {
		t.Errorf("logged the hold %d times, want once a span", n)
	}
}

// The loop is woken when the quiet hours end, not at its next look.
func TestTheEndOfTheQuietHoursWakesTheLoop(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.scheduled(hostTime(0, 21, 0), "quiet_hours: \"22:00-07:00\"")
	lab.at = hostTime(1, 7, 0).Add(-20 * time.Millisecond)
	lab.queueReason(reviewReason, lab.at)
	lab.look()
	select {
	case <-lab.orch.wake:
	case <-time.After(5 * time.Second):
		t.Error("not woken when the quiet hours ended")
	}
}

// ADR-0378 §7: the operator's word starts a run inside the quiet hours, as
// turning orchestrate on and starting it from its page do, and that run takes
// every reason that waited.
func TestTheOperatorStartsARunInTheQuietHours(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.scheduled(hostTime(0, 23, 0), "quiet_hours: \"22:00-07:00\"") // turned on inside them
	lab.queueReason(reviewReason, hostTime(0, 23, 30))
	if got := lab.startsAt(hostTime(0, 23, 45)); got != nil {
		t.Fatalf("started for %q in the quiet hours", got)
	}
	run, err := OrchestratorStart(context.Background(), lab.o, lab.entry())
	if err != nil {
		t.Fatal(err)
	}
	if got, want := lab.reasonsGiven(run.PID), []string{reviewReason.line(), "asked: the operator asked"}; !slices.Equal(got, want) {
		t.Errorf("FLAI_REASONS = %q, want %q", got, want)
	}
}

// ADR-0378 §8: a schedule time inside the quiet hours is dropped, not saved
// for their end: the next is one frequency later.
func TestAScheduleTimeInTheQuietHoursIsDropped(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.scheduled(hostTime(0, 19, 0), "schedule: 5h", "quiet_hours: \"22:00-07:00\"")
	// 00:00 and 05:00 are dropped
	if got := lab.startedFrom(hostTime(0, 19, 30), hostTime(1, 15, 30)); !slices.Equal(got, []string{"02 10:00", "02 15:00"}) {
		t.Errorf("started at %v, want 10:00 and 15:00 alone", got)
	}
}

// ADR-0378 §8: a schedule whose every time is inside the quiet hours, such as
// 1d set at 23:00, is not silenced: it comes round when they end, and from
// then on outside them.
func TestAScheduleOnlyInTheQuietHoursComesRoundAtTheirEnd(t *testing.T) {
	for _, schedule := range []string{"1d", "1w", "2w"} {
		t.Run(schedule, func(t *testing.T) {
			days := map[string]int{"1d": 1, "1w": 7, "2w": 14}[schedule]
			lab := newOrchestrateLab(t)
			lab.scheduled(hostTime(0, 23, 0), "schedule: "+schedule, "quiet_hours: \"22:00-07:00\"")
			got := lab.startedFrom(hostTime(days, 22, 0), hostTime(days+1, 8, 0))
			if want := []string{hostTime(days+1, 7, 0).Format("02 15:04")}; !slices.Equal(got, want) {
				t.Errorf("started at %v, want %v", got, want)
			}
		})
	}
	// a cron expression that names one hour inside them is held alike
	lab := newOrchestrateLab(t)
	lab.scheduled(hostTime(0, 12, 0), `schedule: "0 6 * * *"`, "quiet_hours: \"22:00-07:00\"") // 00:00 here
	if got := lab.startedFrom(hostTime(0, 12, 30), hostTime(1, 8, 0)); !slices.Equal(got, []string{"02 07:00"}) {
		t.Errorf("cron: started at %v, want the span's end", got)
	}
}

// Quiet hours that do not parse, which flai check refuses, hold nothing and
// are warned of once.
func TestQuietHoursThatDoNotParseHoldNothing(t *testing.T) {
	lab := newOrchestrateLab(t)
	lab.scheduled(hostTime(0, 22, 0), "quiet_hours: 10pm-7am")
	lab.queueReason(reviewReason, hostTime(0, 23, 0))
	if got := lab.startsAt(hostTime(0, 23, 0)); !slices.Equal(got, []string{reviewReason.line()}) {
		t.Errorf("started for %q, want the reason queued", got)
	}
	if n := lab.logged("orchestration quiet hours not valid"); n != 1 {
		t.Errorf("warned %d times, want once", n)
	}
}
