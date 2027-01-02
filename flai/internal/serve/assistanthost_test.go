//go:build !windows

package serve

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/assistant"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
)

// hostOf is an assistant host serving the lab's project, key t, under life,
// with no upgrade to wait for its turns.
func hostOf(lab *agentLab, life context.Context) *assistantHost {
	return hostDraining(lab, life, nil)
}

// hostDraining is hostOf's host, counting its turns in drain, of a flai serve
// that does not stop.
func hostDraining(lab *agentLab, life context.Context, drain *jobDrain) *assistantHost {
	return hostStopping(lab, context.Background(), life, drain)
}

// hostStopping is hostDraining's host, of a flai serve that stops with ctx.
func hostStopping(lab *agentLab, ctx, life context.Context, drain *jobDrain) *assistantHost {
	return newAssistantHost(ctx.Done(), drain, func(key, root string) (Options, Entry, context.Context, bool) {
		if key != "t" || root != lab.root {
			return Options{}, Entry{}, nil, false
		}
		return lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, life, true
	})
}

// turnRunning waits until conversation id's turn is marked as running.
func (lab *agentLab) turnRunning(id string) {
	lab.t.Helper()
	s := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root})
	waitFor(lab.t, "the turn in conversation "+id+" marked as running", func() bool {
		c, err := s.Get(id)
		return err == nil && c.Turn != nil
	})
}

// releaseTurn lets the assistant stub's held turns end.
func (lab *agentLab) releaseTurn() {
	_ = os.WriteFile(filepath.Join(lab.outDir, "release"), nil, 0o644)
}

// ADR-0374 § 2: assistant.send answers the conversation's id once the
// operator's message is in it, before its turn ends; the turn runs on under
// the project's context, not the request's, and flai serve waits for it.
func TestAssistantHostSendAnswersOnceTheMessageIsIn(t *testing.T) {
	lab := assistantLab(t)
	lab.hold()
	h := hostOf(lab, context.Background())
	request, cancel := context.WithCancel(context.Background())
	id, err := h.Send(request, "t", lab.root, "", "What is in progress?", nil)
	cancel()
	if err != nil {
		t.Fatal(err)
	}
	s := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root})
	c, err := s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Messages) != 1 || c.Messages[0].Author != assistant.AuthorOperator {
		t.Fatalf("messages once answered = %+v, want the operator's alone", c.Messages)
	}
	lab.turnGiven(1)
	lab.releaseTurn()
	h.wait()
	c, err = s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Messages) != 2 || lastMessage(c).Text != "The answer." || c.Turn != nil {
		t.Errorf("conversation once the turn ended = %+v, want its reply and no turn", c)
	}
}

// ADR-0374 § 2: a send the assistant refuses writes nothing and starts no
// turn, its refusal an *AssistantRefusal saying what to turn on; a project
// flai serve does not serve is an error.
func TestAssistantHostRefusedSendWritesNothing(t *testing.T) {
	lab := assistantLab(t)
	lab.cfg.Assistant = false
	h := hostOf(lab, context.Background())
	_, err := h.Send(context.Background(), "t", lab.root, "", "Hello", nil)
	var no *hostapi.AssistantRefusal
	if !errors.As(err, &no) || !strings.Contains(no.Why, "**Turn on assistant**") {
		t.Fatalf("err = %v, want a refusal naming Turn on assistant", err)
	}
	if err := h.Check("t", lab.root); err == nil || !strings.Contains(err.Error(), "**Turn on assistant**") {
		t.Errorf("Check = %v, want the same refusal", err)
	}
	h.wait()
	if list, err := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root}).List(); err != nil || len(list) != 0 {
		t.Errorf("conversations = %+v, %v; want none", list, err)
	}
	if _, err := os.Stat(filepath.Join(lab.outDir, "turn-1.txt")); err == nil {
		t.Error("the assistant's harness was started")
	}
	if _, err := h.Send(context.Background(), "other", lab.root, "", "Hello", nil); err == nil || !strings.Contains(err.Error(), "does not serve project other") {
		t.Errorf("a project not served: %v, want an error saying so", err)
	}
}

// ADR-0374 § 2: a send to a conversation whose turn runs, or whose turn lock
// a message waiting holds, is refused with nothing written, saying to wait
// for its reply, rather than queued behind it; an unknown conversation is
// not found.
func TestAssistantHostSendIsRefusedWhileATurnRuns(t *testing.T) {
	lab := assistantLab(t)
	lab.hold()
	h := hostOf(lab, context.Background())
	id, err := h.Send(context.Background(), "t", lab.root, "", "Hold on", nil)
	if err != nil {
		t.Fatal(err)
	}
	lab.turnRunning(id)
	var no *hostapi.AssistantRefusal
	if _, err := h.Send(context.Background(), "t", lab.root, id, "And now?", nil); !errors.As(err, &no) || !strings.Contains(no.Why, "a turn runs in conversation "+id) || !strings.Contains(no.Why, "wait for its reply") {
		t.Errorf("a send while the turn runs: %v, want a refusal saying to wait for its reply", err)
	}

	s := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root})
	waiting, err := s.Create("Waiting", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := s.LockTurn(waiting.ID, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.Send(context.Background(), "t", lab.root, waiting.ID, "Me too", nil); !errors.As(err, &no) || !strings.Contains(no.Why, "waits for its turn or runs one") {
		t.Errorf("a send while a message holds the turn lock: %v, want a refusal saying a message waits", err)
	}
	unlock()
	if c, _ := s.Get(waiting.ID); len(c.Messages) != 1 {
		t.Errorf("a refused message was written: %+v", c.Messages)
	}
	if _, err := h.Send(context.Background(), "t", lab.root, "c-20261212T230000Z-abcdef", "Hello", nil); !errors.Is(err, assistant.ErrNotFound) {
		t.Errorf("an unknown conversation: %v, want ErrNotFound", err)
	}
	lab.releaseTurn()
	h.wait()
	if c, _ := s.Get(id); len(c.Messages) != 2 {
		t.Errorf("messages = %+v, want the first message and its reply alone", c.Messages)
	}
}

// ADR-0374 § 2: a delete is refused while a turn runs in the conversation,
// and deletes it once the turn ended.
func TestAssistantHostDeleteIsRefusedWhileATurnRuns(t *testing.T) {
	lab := assistantLab(t)
	lab.hold()
	h := hostOf(lab, context.Background())
	id, err := h.Send(context.Background(), "t", lab.root, "", "Hold on", nil)
	if err != nil {
		t.Fatal(err)
	}
	lab.turnRunning(id)
	var no *hostapi.AssistantRefusal
	if err := h.Delete("t", lab.root, id); !errors.As(err, &no) || !strings.Contains(no.Why, "a turn runs in conversation "+id) {
		t.Errorf("a delete while the turn runs: %v, want a refusal", err)
	}
	lab.releaseTurn()
	h.wait()
	if err := h.Delete("t", lab.root, id); err != nil {
		t.Fatalf("a delete once the turn ended: %v", err)
	}
	if err := h.Delete("t", lab.root, id); !errors.Is(err, assistant.ErrNotFound) {
		t.Errorf("a delete again: %v, want ErrNotFound", err)
	}
}

// ADR-0374 § 2: a turn ends with its project's context, and once flai serve
// waited for the turns, a send starts none.
func TestAssistantHostTurnEndsWithItsProject(t *testing.T) {
	lab := assistantLab(t)
	lab.hold()
	life, stop := context.WithCancel(context.Background())
	h := hostOf(lab, life)
	id, err := h.Send(context.Background(), "t", lab.root, "", "Hold on", nil)
	if err != nil {
		t.Fatal(err)
	}
	lab.turnRunning(id)
	stop()
	h.wait()
	c, err := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root}).Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Messages) != 2 || lastMessage(c).Author != assistant.AuthorFlai || c.Turn != nil {
		t.Errorf("conversation once its project stopped = %+v, want flai's word that the turn ended", c)
	}
	var no *hostapi.AssistantRefusal
	if _, err := h.Send(context.Background(), "t", lab.root, id, "Again", nil); !errors.As(err, &no) || !strings.Contains(no.Why, "flai serve is stopping") {
		t.Errorf("a send once flai serve stopped: %v, want a refusal saying it is stopping", err)
	}
}

// S-0970: the dashboard's send allows permissions for its turn as the
// command does, and one that is no permission of the assistant's is refused.
func TestAssistantHostSendAllowsForItsTurn(t *testing.T) {
	lab := assistantLab(t)
	h := hostOf(lab, context.Background())
	var no *hostapi.AssistantRefusal
	if _, err := h.Send(context.Background(), "t", lab.root, "", "Publish", []string{"publish_releases"}); !errors.As(err, &no) || !strings.Contains(no.Why, "publish_releases") {
		t.Errorf("err = %v, want a refusal naming publish_releases", err)
	}
	if _, err := h.Send(context.Background(), "t", lab.root, "", "Run it", []string{"run_scripts"}); err != nil {
		t.Fatal(err)
	}
	if given := lab.turnGiven(1); !strings.Contains(given, "\nallow: run_scripts\n") {
		t.Errorf("the turn was not told what its message allows:\n%s", given)
	}
	h.wait()
}

// upgradeDue is an upgrade lab whose project harbour is behind flai 1.49.0 with
// auto-upgrade on.
func upgradeDue(t *testing.T) *upgradeLab {
	t.Helper()
	up := newUpgradeLab(t)
	up.auto["harbour"] = true
	up.newest["harbour"] = "1.49.0"
	return up
}

// lookNext is a look a minute after the last.
func (lab *upgradeLab) lookNext() {
	lab.after(time.Minute)
	lab.look("harbour")
}

// I-0536, ADR-0441 §1 and §2: an upgrade due while a turn from the dashboard
// runs is not asked until the turn has answered, the wait logged once with
// the turns running; a message sent meanwhile is answered and waited for
// too, while no job starts.
func TestTheUpgradeWaitsForTheAssistantsTurns(t *testing.T) {
	lab, up := assistantLab(t), upgradeDue(t)
	lab.hold()
	h := hostDraining(lab, context.Background(), up.drain)
	first, err := h.Send(context.Background(), "t", lab.root, "", "What is in progress?", nil)
	if err != nil {
		t.Fatal(err)
	}
	lab.turnRunning(first)
	up.look("harbour")
	up.lookNext()
	if len(up.asked) != 0 {
		t.Fatalf("the host was asked for %v while a turn ran", up.asked)
	}
	logs := up.logs.String()
	if n := strings.Count(logs, `level=INFO msg="flai upgrade waits for a job or an assistant turn"`); n != 1 || !strings.Contains(logs, " jobs=0 kluster_jobs=0 turns=1") {
		t.Errorf("the wait is logged once, with the turns running (%d times):\n%s", n, logs)
	}
	if up.drain.begin() {
		t.Error("a job started while the upgrade waited for a turn")
	}
	second, err := h.Send(context.Background(), "t", lab.root, "", "And what is next?", nil)
	if err != nil {
		t.Fatalf("a message sent while the upgrade waits: %v, want its turn started", err)
	}
	lab.turnRunning(second)
	up.lookNext()
	if len(up.asked) != 0 {
		t.Fatalf("the host was asked for %v while two turns ran", up.asked)
	}
	lab.releaseTurn()
	h.wait()
	up.lookNext()
	if strings.Join(up.asked, " ") != "1.49.0" {
		t.Errorf("once the turns ended the host was asked for %v, want 1.49.0", up.asked)
	}
	for _, id := range []string{first, second} {
		c, err := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root}).Get(id)
		if err != nil {
			t.Fatal(err)
		}
		if len(c.Messages) != 2 || lastMessage(c).Text != "The answer." {
			t.Errorf("conversation %s = %+v, want its answer", id, c.Messages)
		}
	}
}

// ADR-0441 §3: a message sent while the host is asked for the upgrade, or
// after it took the ask, is refused naming the release, with nothing
// written; once the host has refused the upgrade a send works again.
func TestASendIsRefusedOnceTheHostIsAskedForTheUpgrade(t *testing.T) {
	const want = "flai serve is upgrading flai to 1.49.0 and is about to restart, so it starts no turn: send the message again once flai serve is back"
	for _, tc := range []struct {
		name   string
		refuse error
		after  bool // a send after the ask is refused too
	}{
		{name: "the host takes the ask", after: true},
		{name: "the host refuses the ask", refuse: errors.New("no such release")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lab, up := assistantLab(t), upgradeDue(t)
			h := hostDraining(lab, context.Background(), up.drain)
			send := func() error {
				_, err := h.Send(context.Background(), "t", lab.root, "", "Hello", nil)
				return err
			}
			refused := func(when string, err error) {
				t.Helper()
				var no *hostapi.AssistantRefusal
				if !errors.As(err, &no) || no.Why != want {
					t.Errorf("a send %s: %v, want the refusal %q", when, err, want)
				}
			}
			up.refuse = tc.refuse
			up.asking = func() { refused("while the host is asked", send()) }
			up.look("harbour")
			if len(up.asked) != 1 {
				t.Fatalf("the host was asked for %v, want 1.49.0 once", up.asked)
			}
			if tc.after {
				refused("after the host took the ask", send())
			}
			if list, err := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root}).List(); err != nil || len(list) != 0 {
				t.Errorf("conversations after the refusals = %+v, %v, want none", list, err)
			}
			if !tc.after {
				if err := send(); err != nil {
					t.Errorf("a send once the host refused: %v, want its turn started", err)
				}
			}
			h.wait()
		})
	}
}

// ADR-0441 §1 and §3: 45 minutes from the look that first found the upgrade
// waiting, it is asked with a turn still running, logged at warn with the
// turns; no turn starts from then.
func TestTheUpgradeStopsWaitingForATurnAfter45Minutes(t *testing.T) {
	up := upgradeDue(t)
	if _, ok := up.drain.beginTurn(); !ok {
		t.Fatal("a turn could not start before any upgrade was due")
	}
	up.look("harbour")
	for range 44 {
		up.lookNext()
	}
	if len(up.asked) != 0 {
		t.Fatalf("the host was asked for %v within 45 minutes of the wait", up.asked)
	}
	up.asking = func() {
		if release, ok := up.drain.beginTurn(); ok || release != "1.49.0" {
			t.Errorf("a turn starting while the host is asked: %q, %v; want none, for 1.49.0", release, ok)
		}
	}
	up.lookNext()
	if strings.Join(up.asked, " ") != "1.49.0" {
		t.Fatalf("45 minutes on the host was asked for %v, want 1.49.0", up.asked)
	}
	if logs := up.logs.String(); !strings.Contains(logs, `level=WARN msg="flai upgrade stops waiting for jobs and assistant turns"`) || !strings.Contains(logs, " jobs=0 kluster_jobs=0 turns=1 waited=45m0s") {
		t.Errorf("the end of the wait is logged at warn with the turns running:\n%s", logs)
	}
}

// ADR-0441 §1: a send that is refused, and a turn that could not start,
// leave no turn counted, so the next look asks the host.
func TestATurnThatNeverRanHoldsNoUpgrade(t *testing.T) {
	lab, up := assistantLab(t), upgradeDue(t)
	h := hostDraining(lab, context.Background(), up.drain)
	broken := filepath.Join(lab.outDir, "broken-agent")
	if err := os.WriteFile(broken, []byte("#!"+filepath.Join(lab.outDir, "no-such-shell")+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: broken}}
	if _, err := h.Send(context.Background(), "t", lab.root, "", "   ", nil); err == nil {
		t.Error("an empty message was sent")
	}
	id, err := h.Send(context.Background(), "t", lab.root, "", "Hello", nil)
	if err != nil {
		t.Fatal(err)
	}
	h.wait()
	if c, err := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root}).Get(id); err != nil || lastMessage(c).Author != assistant.AuthorFlai {
		t.Fatalf("conversation = %+v, %v, want flai's word that the turn could not start", c, err)
	}
	up.look("harbour")
	if strings.Join(up.asked, " ") != "1.49.0" {
		t.Errorf("the host was asked for %v, want 1.49.0, since no turn runs; log:\n%s", up.asked, up.logs.String())
	}
}

// I-0536, ADR-0441 §4 and §6: a turn flai serve cuts off ends failed, with no
// stopped time, and the conversation and the run's record say that flai serve
// cut it off, for which release when flai host was asked for one, and never
// that the operator stopped it. Its end leaves the provider's budget state as
// it was, and the next message starts a turn.
func TestATurnFlaiServeCutsOffSaysSo(t *testing.T) {
	for _, tc := range []struct {
		name string
		// stop ends the project's context, with unserve alone or as flai
		// serve stops
		stop func(up *upgradeLab, serveStops, unserve context.CancelFunc)
		want string // after the time it was cut off at
	}{
		{"restarted once the host took the upgrade", func(up *upgradeLab, serveStops, _ context.CancelFunc) {
			up.look("harbour")
			up.after(upgradeDrainLimit)
			up.look("harbour")
			serveStops()
		}, ", when it stopped to upgrade flai to 1.49.0: send the message again"},
		{"restarted while the host is asked", func(up *upgradeLab, serveStops, _ context.CancelFunc) {
			ctx, cancel := context.WithCancel(context.Background())
			up.asking = func() { cancel(); serveStops() }
			up.look("harbour")
			up.after(upgradeDrainLimit)
			up.upgrader.look(ctx, []Entry{{Key: "harbour", Root: "harbour"}})
		}, ", when it stopped to upgrade flai to 1.49.0: send the message again"},
		{"stopped while the upgrade waits", func(up *upgradeLab, serveStops, _ context.CancelFunc) {
			up.look("harbour")
			serveStops()
		}, ", when it stopped: send the message again"},
		{"no longer serving the project", func(_ *upgradeLab, _, unserve context.CancelFunc) { unserve() },
			", when it stopped serving this project: send the message again once it serves the project"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lab, up := assistantLab(t), upgradeDue(t)
			lab.hold()
			ctx, serveStops := context.WithCancel(context.Background())
			defer serveStops()
			life, unserve := context.WithCancel(ctx)
			defer unserve()
			h := hostStopping(lab, ctx, life, up.drain)
			// a hold that is over makes the turn the probe, whose end, fed,
			// would clear the state
			lab.holdBudget(time.Now().Add(-time.Minute))
			id, err := h.Send(context.Background(), "t", lab.root, "", "Write the story", nil)
			if err != nil {
				t.Fatal(err)
			}
			lab.turnRunning(id)
			before, err := lab.l.dir.budgets()
			if err != nil || before[harness.ClaudeCode].Probe == nil {
				t.Fatalf("budget state = %+v, %v, want the turn its probe", before, err)
			}
			tc.stop(up, serveStops, unserve)
			h.wait()

			run := lab.state().Assistant[id]
			if run == nil {
				t.Fatal("the turn is not recorded")
			}
			want := "flai serve cut it off at " + run.Ended + tc.want
			if run.Outcome != OutcomeFailed || run.Stopped != "" || run.Ended == "" || run.Why != want {
				t.Errorf("run = outcome %q, stopped %q, why %q; want failed, never stopped, and why %q", run.Outcome, run.Stopped, run.Why, want)
			}
			s := AssistantStore(lab.o, Entry{Key: "t", Root: lab.root})
			c, err := s.Get(id)
			if err != nil {
				t.Fatal(err)
			}
			if last := lastMessage(c); last.Author != assistant.AuthorFlai || !strings.Contains(last.Text, want) || c.Turn != nil {
				t.Errorf("the conversation ends on %+v, turn %v; want flai's word holding %q", last, c.Turn, want)
			}
			if after, err := lab.l.dir.budgets(); err != nil || !reflect.DeepEqual(after, before) {
				t.Errorf("budget state after the cut = %+v, %v, want it as it was, %+v", after, err, before)
			}
			lab.releaseTurn()
			again := hostOf(lab, context.Background())
			if _, err := again.Send(context.Background(), "t", lab.root, id, "Write the story", nil); err != nil {
				t.Fatalf("the message sent again: %v", err)
			}
			again.wait()
			if c, err := s.Get(id); err != nil || len(c.Messages) != 4 || lastMessage(c).Text != "The answer." {
				t.Errorf("the conversation once sent again = %+v, %v, want its answer", c.Messages, err)
			}
		})
	}
}
