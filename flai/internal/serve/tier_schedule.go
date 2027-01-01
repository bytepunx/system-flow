package serve

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/cron"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/tierrun"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A manual tier run on the schedule test_schedules holds (ADR-0391 §§ 3-5).
//
// A tier scheduler per served project looks whenever the project's launcher
// does, as the formula scheduler does (S-0422). At each look, while the
// manual-tests host action is on for the project, it reads test_schedules
// from the main checkout's manifest. A tier is due when its schedule's next
// time after its last run's start, as .flai-cache/tests/<tier>/last.json
// keeps it, is past; with no record, its next time after this scheduler
// first read the entry. A due tier is run with flai test <tier> --json in
// the main checkout, in flai serve's environment and so with the provider
// keys it holds, in the background, one run of a tier at a time; flai test
// keeps the run's record and log itself. Because the record is on disk, a
// time missed while flai serve was down comes round once when it looks
// again, never more than once.
//
// When a run it started fails, it opens one thread to the operator on
// system-flow.yaml naming the tier, its first findings, and its log, unless
// one is open for the tier already. At every look, whatever the host action
// says, it resolves the thread of a tier whose last run passed, whoever ran
// it. Its threads are found by their author and title, so that a restart
// opens no second one.

// tierRunTimeout is how long a scheduled run of a manual tier may take
// before it is stopped. It is generous because the run is in the background
// and a manual tier is the slow and paid kind: the gateway tier runs go test
// and claude against a provider for each check, and the race tier the whole
// Go suite under -race.
const tierRunTimeout = time.Hour

// tierMethod is the method a scheduled run of a manual tier is journalled
// under.
const tierMethod = "serve.tests"

// tierFindings is how many of a failed run's findings its thread quotes.
const tierFindings = 3

// tierSeen is a test_schedules entry as a tier scheduler first read it.
type tierSeen struct {
	spec string
	at   time.Time
}

// tierScheduler runs one project's manual tiers on the schedules
// test_schedules holds, and tells the operator of a scheduled run that
// failed (ADR-0391).
type tierScheduler struct {
	o       Options
	e       Entry
	starter *launcher
	// run runs flai test, and exe is this flai's executable.
	run outputRunner
	exe func() (string, error)

	mu sync.Mutex
	// seen are the entries followed, by tier; an entry that goes or whose
	// schedule changes is seen again.
	seen map[string]tierSeen
	// tried is when this scheduler last started a run of each tier, so that
	// a run that kept no record is not started again before its next time.
	tried map[string]time.Time
	// busy are the tiers this scheduler's own run of is in flight.
	busy map[string]bool
	// open are the tiers with a thread on a failed run open, by tier; nil
	// until the thread files are first read.
	open map[string]string
	said map[string]bool // the problems warned of
	runs sync.WaitGroup
}

// newTierScheduler is the tier scheduler for project e, logging and
// journalling through starter, the project's launcher.
func newTierScheduler(o Options, e Entry, starter *launcher) *tierScheduler {
	return &tierScheduler{o: o, e: e, starter: starter, run: runOutput, exe: os.Executable,
		seen: map[string]tierSeen{}, tried: map[string]time.Time{}, busy: map[string]bool{}, said: map[string]bool{}}
}

// look resolves the thread of each tier whose last run passed, then, while
// manual-tests is on, starts a run of each tier whose schedule has come
// round. A test_schedules that does not parse, or whose entries are wrong,
// is warned of once and runs nothing.
func (s *tierScheduler) look(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.o.Now().UTC()
	repo, err := workitem.Open(s.e.Root)
	if err != nil {
		s.warnOnce("tier scheduler could not read the project", err)
		return
	}
	s.settle(repo, now)
	if s.o.Host.Enabled == nil || !s.o.Host.Enabled(hostapi.ActionManualTests, s.e.Root) {
		return
	}
	scheds, err := repo.Manifest.ManualSchedules()
	if err != nil {
		s.warnOnce("manual tier schedules not valid, so none runs; fix test_schedules", err, "path", manifest.File)
		return
	}
	for tier := range s.seen {
		if _, ok := scheds[tier]; !ok {
			delete(s.seen, tier)
		}
	}
	for _, tier := range slices.Sorted(maps.Keys(scheds)) {
		sched := scheds[tier]
		seen, ok := s.seen[tier]
		if !ok || seen.spec != sched.String() {
			seen = tierSeen{spec: sched.String(), at: now}
			s.seen[tier] = seen
		}
		s.lookAt(ctx, tier, sched, seen.at, now)
	}
}

// lookAt starts a run of tier when sched has come round by now since its
// last run's start, or since firstSeen with none kept, and no run of it is
// under way.
func (s *tierScheduler) lookAt(ctx context.Context, tier string, sched cron.Schedule, firstSeen, now time.Time) {
	if s.busy[tier] || tierrun.Running(s.e.Root, tier) {
		return
	}
	from := firstSeen
	last, kept, err := tierrun.Last(s.e.Root, tier)
	if err != nil {
		s.warnOnce("manual tier's last run not readable; its schedule counts from when flai serve first read it", err, "tier", tier)
	}
	if kept {
		from = last.StartedAt
	}
	if tried := s.tried[tier]; tried.After(from) {
		from = tried
	}
	if !scheduleDue(sched, from, now) {
		return
	}
	trigger := scheduleTrigger(&sched)
	flai, err := s.exe()
	if err != nil {
		s.warnOnce("scheduled manual tier not run", fmt.Errorf("this flai's executable is not known: %w", err), "tier", tier, "trigger", trigger)
		return
	}
	s.tried[tier] = now
	s.busy[tier] = true
	s.journal(now, "started", fmt.Sprintf("started flai test %s, by %s", tier, trigger), "", 0)
	s.starter.log("scheduled manual tier run started", "tier", tier, "trigger", trigger)
	s.runs.Add(1)
	go s.runTier(ctx, flai, tier, sched.String(), last.StartedAt, kept, now)
}

// runTier runs flai test tier --json with flai, on the schedule spec,
// journals how it ended, and tells the operator when it failed. before is the
// start of the last run kept before it, when had says one was, so that a run
// that kept no record of its own is told from one that did.
func (s *tierScheduler) runTier(ctx context.Context, flai, tier, spec string, before time.Time, had bool, started time.Time) {
	defer s.runs.Done()
	trigger := "schedule " + spec
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.busy, tier)
	}()
	rctx, cancel := context.WithTimeout(ctx, tierRunTimeout)
	defer cancel()
	_, stderr, err := s.run(rctx, s.e.Root, acceptEnv(os.Environ()), flai, "test", tier, "--json")
	ended := s.o.Now().UTC()
	took := ended.Sub(started).Milliseconds()
	if err != nil && strings.Contains(string(stderr), tierrun.ErrRunning.Error()) {
		s.journal(ended, "refused", fmt.Sprintf("flai test %s, by %s, found a run of it under way and did not start", tier, trigger), "", took)
		s.starter.log("scheduled manual tier run not started: a run of it is under way", "tier", tier, "trigger", trigger)
		return
	}
	rec, kept, rerr := tierrun.Last(s.e.Root, tier)
	if rerr != nil || !kept || (had && rec.StartedAt.Equal(before)) {
		reason := lastLines(string(stderr), formulaSaid)
		switch {
		case rerr != nil:
			reason = rerr.Error()
		case reason == "" && err != nil:
			reason = err.Error()
		}
		s.journal(ended, "failed", fmt.Sprintf("flai test %s, by %s, kept no record of its run: %s", tier, trigger, reason), "", took)
		s.starter.warn("scheduled manual tier run kept no record", "tier", tier, "trigger", trigger, "reason", reason)
		return
	}
	verdict, outcome := string(verify.Failed), "failed"
	if rec.Passed {
		verdict, outcome = string(verify.Passed), "done"
	}
	s.journal(ended, outcome, fmt.Sprintf("flai test %s, by %s, %s; its log is %s", tier, trigger, verdict, tierLog(tier, rec)), verdict, took)
	s.starter.log("scheduled manual tier run ended", "tier", tier, "trigger", trigger, "verdict", verdict)
	if !rec.Passed && ctx.Err() == nil {
		s.notice(tier, spec, rec, ended)
	}
}

// notice opens the thread on tier's failed run rec, on the schedule spec,
// to the operator, unless one is open for the tier already.
func (s *tierScheduler) notice(tier, spec string, rec tierrun.Record, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	repo, err := workitem.Open(s.e.Root)
	if err != nil {
		s.starter.warn("manual tier thread: the project could not be read, so the operator is not told of the failed run here", "tier", tier, "err", err)
		return
	}
	open, err := openTierThreads(repo, []string{tier})
	if err != nil {
		s.starter.warn("manual tier thread: the threads on system-flow.yaml could not be read, so the operator is not told of the failed run here", "tier", tier, "err", err)
		return
	}
	if s.open == nil {
		s.open = map[string]string{}
	}
	if id, ok := open[tier]; ok {
		s.open[tier] = id
		return
	}
	th, err := threads.New(repo, threads.NewOptions{Title: tierThreadTitle(tier), On: manifest.File, Author: readyEmptyAuthor,
		Text: tierThreadText(tier, spec, rec), Now: now, OperatorOnly: true, Actions: tierThreadActions(tier)})
	if err != nil {
		s.starter.warn("manual tier thread: the thread on the failed run could not be opened, so the operator is not told here", "tier", tier, "err", err)
		return
	}
	s.open[tier] = th.ID
	s.starter.warn("scheduled manual tier run failed; a thread to the operator is opened", "tier", tier, "thread", th.ID)
}

// settle resolves the open thread of each tier whose last run passed, and
// forgets it, first finding the open threads among the thread files when
// none were read yet. A failure is warned of and tried again at the next
// look.
func (s *tierScheduler) settle(repo *workitem.Repo, now time.Time) {
	if s.open == nil {
		var tiers []string
		for _, t := range repo.Manifest.Tests {
			if name := strings.TrimSpace(t.Name); t.Manual && name != "" {
				tiers = append(tiers, name)
			}
		}
		open, err := openTierThreads(repo, tiers)
		if err != nil {
			s.warnOnce("manual tier thread: the threads on system-flow.yaml could not be read, so none on a failed run is resolved", err)
			return
		}
		s.open = open
	}
	for _, tier := range slices.Sorted(maps.Keys(s.open)) {
		rec, kept, err := tierrun.Last(s.e.Root, tier)
		if err != nil || !kept || !rec.Passed {
			continue
		}
		// read again: the operator may have resolved it by hand
		open, err := openTierThreads(repo, []string{tier})
		if err != nil {
			s.warnOnce("manual tier thread: the threads on system-flow.yaml could not be read, so none on a failed run is resolved", err)
			return
		}
		if id, ok := open[tier]; ok {
			why := fmt.Sprintf("The run of %s that started %s passed, so this is resolved.", tier, rec.StartedAt.UTC().Format(time.RFC3339))
			if _, err := threads.Resolve(repo, id, readyEmptyAuthor, why, now); err != nil {
				s.starter.warn("manual tier thread: the thread on a failed run could not be resolved; the next look tries again", "tier", tier, "thread", id, "err", err)
				continue
			}
			s.starter.log("manual tier thread resolved", "tier", tier, "thread", id)
		}
		delete(s.open, tier)
	}
}

// wait waits for the runs this scheduler started to end, as they do once
// the context the looks were given ends.
func (s *tierScheduler) wait() { s.runs.Wait() }

// journal records a scheduled run's start or end under the manual-tests
// action.
func (s *tierScheduler) journal(at time.Time, outcome, detail, verdict string, took int64) {
	if s.starter.record == nil {
		return
	}
	s.starter.record(hostapi.Entry{At: at.Format(time.RFC3339), Action: hostapi.ActionManualTests, Method: tierMethod, Project: s.e.Key, Root: s.e.Root,
		By: readyEmptyAuthor, Outcome: outcome, Detail: detail, Verdict: verdict, DurationMS: took})
}

// warnOnce warns of err with msg, and args, the first time it is seen.
func (s *tierScheduler) warnOnce(msg string, err error, args ...any) {
	if key := msg + "\x00" + err.Error(); !s.said[key] {
		s.said[key] = true
		s.starter.warn(msg, append(args, "err", err)...)
	}
}

// tierThreadTitle is the title of the thread on tier's failed scheduled
// run, fixed for the tier, so that an open one is found by it.
func tierThreadTitle(tier string) string {
	return workitem.CleanTitle(fmt.Sprintf("The manual tier %s failed its scheduled run", tier))
}

// openTierThreads are the open threads flai serve opened on the project's
// system-flow.yaml on a failed scheduled run of one of tiers, by tier: the
// lowest ID when a tier has more than one.
func openTierThreads(repo *workitem.Repo, tiers []string) (map[string]string, error) {
	out := map[string]string{}
	if len(tiers) == 0 {
		return out, nil
	}
	all, err := threads.For(repo, manifest.File)
	if err != nil {
		return nil, fmt.Errorf("read the threads on %s: %w; fix the thread file it names", manifest.File, err)
	}
	byTitle := map[string]string{}
	for _, tier := range tiers {
		byTitle[tierThreadTitle(tier)] = tier
	}
	for _, th := range all {
		tier, ok := byTitle[th.Title]
		if !ok || !th.Open() || th.Opener() != readyEmptyAuthor {
			continue
		}
		if id, had := out[tier]; !had || th.ID < id {
			out[tier] = th.ID
		}
	}
	return out, nil
}

// tierLog is the path, relative to the main checkout, of the log of tier's
// run rec: as its record names it, else where flai test keeps it.
func tierLog(tier string, rec tierrun.Record) string {
	for _, t := range rec.Tiers {
		if t.Name == tier && t.Log != "" {
			return t.Log
		}
	}
	return tierrun.RelDir(tier) + "/last.log"
}

// tierThreadText is the text of the thread on tier's failed run rec, on the
// schedule spec: the run, its first findings, its log, how to clear it with
// the button tierThreadActions carries, Run the tier, and that flai serve
// resolves it when a run passes. It names no command to type (ADR-0402 § 3).
func tierThreadText(tier, spec string, rec tierrun.Record) string {
	var b strings.Builder
	fmt.Fprintf(&b, "The run of the manual tier `%s` that flai serve started at %s, on the schedule `test_schedules.%s` in system-flow.yaml gives it, `%s`, failed.\n\n",
		tier, rec.StartedAt.UTC().Format(time.RFC3339), tier, spec)
	var findings []verify.Finding
	more := 0
	for _, t := range rec.Tiers {
		if t.State != verify.Failed {
			continue
		}
		for _, f := range t.Findings {
			if len(findings) < tierFindings {
				findings = append(findings, f)
			} else {
				more++
			}
		}
		more += t.Omitted
	}
	if len(findings) > 0 {
		b.WriteString("Its first findings:\n\n")
		var lines []string
		for _, f := range findings {
			lines = append(lines, firstLine(f.Text(), f.Message))
		}
		b.WriteString(mdlint.Fenced(strings.Join(lines, "\n")) + "\n\n")
		if more > 0 {
			fmt.Fprintf(&b, "And %d more.\n\n", more)
		}
	} else {
		b.WriteString("It reported no findings.\n\n")
	}
	fmt.Fprintf(&b, "Its whole output is in `%s` in the main checkout.\n\n", tierLog(tier, rec))
	fmt.Fprintf(&b, "Fix what the findings name, such as adding credit to the provider's key the tier spends on, "+
		"then run it again with **Run the tier**, which runs `%s` in the main checkout and shows the run on Ops › Tests, or wait for its next scheduled time. "+
		"flai serve resolves this thread when a run of `%s` passes, whoever starts it, and opens no other for the tier while this one is open.", tier, tier)
	return b.String()
}

// tierThreadActions are the buttons the thread on tier's failed run carries:
// Run the tier, for tier (ADR-0402).
func tierThreadActions(tier string) []actions.Action {
	return []actions.Action{actions.RunTier(tier)}
}
