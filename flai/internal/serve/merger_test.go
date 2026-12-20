//go:build !windows

package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

// mergerLab is a roleLab with the template-upgrade host action on, whose
// project has the merger's role file the baseline flai carries, as a
// project made from the template has it, which makes merger an activity
// kind of the project's.
func mergerLab(t *testing.T) *agentLab {
	t.Helper()
	lab := roleLab(t)
	data, err := os.ReadFile(filepath.Join("..", "roles", "baseline", roles.Merger+".md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lab.root, "design", "workflows", "roles", roles.Merger+".md"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	lab.cfg.TemplateUpgrade = true
	return lab
}

// openSession opens a template upgrade session in the lab's main checkout,
// as flai upgrade start leaves it, started at at, to template version to.
func (lab *agentLab) openSession(to string, at time.Time) {
	lab.t.Helper()
	s := &upgrade.Session{From: "1.0.0", To: to, Branch: upgrade.BranchName(to), Worktree: upgrade.WorktreePath(lab.root),
		StartedBy: "alex", StartedAt: at.UTC().Format(time.RFC3339)}
	if err := upgrade.Save(lab.root, s); err != nil {
		lab.t.Fatal(err)
	}
}

// mergerWatchOf is a merger watch on the lab's project, starting the merger
// with the lab's launcher.
func (lab *agentLab) mergerWatchOf() *mergerWatch {
	return newMergerWatch(lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, lab.l, &sync.WaitGroup{})
}

// mergerStarts counts the merger runs started, from the journal.
func (lab *agentLab) mergerStarts() int {
	n := 0
	for _, e := range lab.entries() {
		if e.Action == hostapi.ActionTemplateUpgrade && e.Outcome == "done" && strings.Contains(e.Detail, "started ") && strings.Contains(e.Detail, "the role merger") {
			n++
		}
	}
	return n
}

// mergerEnded waits for the newest merger run to end.
func (lab *agentLab) mergerEnded() {
	lab.t.Helper()
	waitFor(lab.t, "the merger run ended", func() bool { r := mergerRun(lab.state()); return r != nil && r.Ended != "" })
}

// ADR-0398 §4: a template upgrade session's start starts the merger once,
// in the project's main checkout, as the merger in role merge from its role
// file, recorded under roles as merger on no item and journalled under the
// template-upgrade action; a second look while it runs, a look once it
// ended, and another flai serve's look, as after a restart, start none for
// the same session, and a new session starts another.
func TestASessionStartStartsTheMergerOnce(t *testing.T) {
	lab := mergerLab(t)
	lab.hold()
	stream := strings.Join([]string{streamCall("s", "m1", runStart, 999), streamFinal("Merged CLAUDE.md; left none open.", 2000, 0.5)}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(lab.outDir, "stream-"+roles.Merger), []byte(stream), 0o644); err != nil {
		t.Fatal(err)
	}
	w := lab.mergerWatchOf()
	w.look(context.Background())
	if n := lab.mergerStarts(); n != 0 {
		t.Fatalf("started %d merger runs with no session open", n)
	}
	lab.openSession("2.0.0", time.Now())
	w.look(context.Background())
	if n := lab.mergerStarts(); n != 1 {
		t.Fatalf("started %d merger runs for the session, want one", n)
	}
	run := mergerRun(lab.state())
	if run == nil || run.Agent != roles.Merger || run.Role != conventions.RoleMerge || run.RoleName != roles.Merger || run.Action != hostapi.ActionTemplateUpgrade ||
		run.Item != "" || run.Story != "" || run.Trigger != TriggerAsked || run.PID == 0 || run.Harness != "command" {
		t.Fatalf("run = %+v", run)
	}
	got := lab.roleGiven(roles.Merger)
	real, _ := filepath.EvalSymlinks(lab.root)
	for _, want := range []string{"dir: " + real + "\n", "agent: merger\n", "role: merge\n", "item: unset\n", "story: unset\n", "by: flai-serve\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("the merger was given\n%s\nwithout %q", got, want)
		}
	}
	w.look(context.Background())
	if n := lab.mergerStarts(); n != 1 || !mergerRun(lab.state()).same(run) {
		t.Errorf("a second look while it runs started %d runs in all", n)
	}
	lab.release(roles.Merger)
	lab.mergerEnded()
	waitFor(t, "its activity logged in the merger's document", func() bool {
		doc, err := lab.repo.Activity(roles.Merger)
		return err == nil && len(doc.Entries) == 1 && doc.Entries[0].Trigger == TriggerAsked && strings.Contains(doc.Entries[0].Summary, "Merged CLAUDE.md")
	})
	w.look(context.Background())
	lab.mergerWatchOf().look(context.Background()) // another flai serve, after a restart
	if n := lab.mergerStarts(); n != 1 {
		t.Errorf("the same session started %d runs in all once the first ended", n)
	}
	lab.openSession("3.0.0", time.Now().Add(time.Hour))
	w.look(context.Background())
	if n := lab.mergerStarts(); n != 2 {
		t.Errorf("a new session started %d runs in all, want two", n)
	}
	lab.release(roles.Merger)
	lab.mergerEnded()
}

// ADR-0398 §4: with the template-upgrade host action off, a session starts
// no merger and Merge is refused, saying how to turn it on; once it is
// turned on, the session still open is merged.
func TestTheMergerIsNotStartedWhileTemplateUpgradeIsOff(t *testing.T) {
	lab := mergerLab(t)
	lab.cfg.TemplateUpgrade = false
	lab.openSession("2.0.0", time.Now())
	w := lab.mergerWatchOf()
	w.look(context.Background())
	if n := lab.mergerStarts(); n != 0 || mergerRun(lab.state()) != nil {
		t.Fatalf("started %d merger runs with the action off", n)
	}
	_, err := Merge(context.Background(), lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, TriggerAsked)
	var no *Refused
	if !errors.As(err, &no) || !strings.Contains(no.Why, "flai serve enable template-upgrade") {
		t.Errorf("Merge with the action off: %v", err)
	}
	lab.cfg.TemplateUpgrade = true
	w.look(context.Background())
	if n := lab.mergerStarts(); n != 1 {
		t.Errorf("turning the action on started %d runs for the open session, want one", n)
	}
	lab.mergerEnded()
}

// labClock is a clock a test moves on by hand, for the launcher's now.
type labClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *labClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

// add moves the clock on by d and answers the new time.
func (c *labClock) add(d time.Duration) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
	return c.at
}

// sessionWith adds the file at path, pending and of class merge, to the
// session open in the lab's main checkout.
func (lab *agentLab) sessionWith(path string) {
	lab.t.Helper()
	s, err := upgrade.Load(lab.root)
	if err != nil {
		lab.t.Fatal(err)
	}
	s.Files = append(s.Files, upgrade.File{Path: path, Class: upgrade.Merge, Status: upgrade.StatusPending})
	if err := upgrade.Save(lab.root, s); err != nil {
		lab.t.Fatal(err)
	}
}

// say adds a message by author at at to the conversation on block n of the
// file at path, as flai upgrade block --say leaves it.
func (lab *agentLab) say(path string, n int, author string, at time.Time) {
	lab.t.Helper()
	p := filepath.Join(upgrade.StatePath(lab.root), upgrade.ConversationsDir, filepath.FromSlash(path), fmt.Sprintf("%d.jsonl", n))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	line, err := json.Marshal(upgrade.Message{Author: author, At: at.UTC().Format(time.RFC3339), Text: "about block " + strconv.Itoa(n)})
	if err != nil {
		lab.t.Fatal(err)
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		lab.t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Write(append(line, '\n')); err != nil {
		lab.t.Fatal(err)
	}
}

// ADR-0398 §4, §6: once the merger has been started for the session, a
// message by the merger on a block's conversation asks for no run; the
// operator's asks for one, once no run is running; and one operator message
// asks for one run at most: neither another look once that run has ended
// without answering it, nor another flai serve's look, as after a restart,
// starts another. A second operator message asks for another.
func TestAnOperatorMessageOnABlockStartsTheMergerOnce(t *testing.T) {
	lab := mergerLab(t)
	clock := &labClock{at: time.Now().UTC().Truncate(time.Second)}
	lab.l.now = clock.now
	lab.hold()
	lab.openSession("2.0.0", clock.now())
	lab.sessionWith("CLAUDE.md")
	w := lab.mergerWatchOf()
	w.look(context.Background())
	if n := lab.mergerStarts(); n != 1 {
		t.Fatalf("the session started %d merger runs, want one", n)
	}
	lab.release(roles.Merger)
	lab.mergerEnded()

	lab.say("CLAUDE.md", 1, roles.Merger, clock.add(5*time.Second))
	w.look(context.Background())
	if n := lab.mergerStarts(); n != 1 {
		t.Fatalf("a message by the merger started %d runs in all, want none beyond the first", n)
	}

	lab.say("CLAUDE.md", 1, "alex", clock.add(5*time.Second))
	lab.say("design/x.md", 2, "alex", clock.now()) // a path the session does not hold
	if err := os.Remove(filepath.Join(lab.outDir, "release-"+roles.Merger)); err != nil {
		t.Fatal(err)
	}
	clock.add(5 * time.Second)
	w.look(context.Background())
	if n := lab.mergerStarts(); n != 2 {
		t.Fatalf("the operator's message started %d runs in all, want two", n)
	}
	lab.logs.mu.Lock()
	logged := lab.logs.buf.String()
	lab.logs.mu.Unlock()
	if !strings.Contains(logged, "blocks=\"CLAUDE.md block 1\"") {
		t.Errorf("the start for the conversation does not name its block:\n%s", logged)
	}
	lab.say("CLAUDE.md", 1, "alex", clock.add(time.Second)) // said while it runs
	w.look(context.Background())
	if n := lab.mergerStarts(); n != 2 {
		t.Errorf("a look while the merger runs started %d runs in all, want two", n)
	}
	lab.release(roles.Merger)
	lab.mergerEnded()

	// the message said while it ran asks for one more run, and no more
	if err := os.Remove(filepath.Join(lab.outDir, "release-"+roles.Merger)); err != nil {
		t.Fatal(err)
	}
	clock.add(5 * time.Second)
	w.look(context.Background())
	if n := lab.mergerStarts(); n != 3 {
		t.Fatalf("the message said while the merger ran started %d runs in all, want three", n)
	}
	lab.release(roles.Merger)
	lab.mergerEnded()
	clock.add(5 * time.Second)
	w.look(context.Background())
	lab.mergerWatchOf().look(context.Background()) // another flai serve, after a restart
	if n := lab.mergerStarts(); n != 3 {
		t.Errorf("the operator's message left unanswered started %d runs in all, want three", n)
	}
}

// ADR-0398 §4: with the template-upgrade host action off, the operator's
// message on a block's conversation starts no merger.
func TestAnOperatorMessageStartsNoMergerWhileTemplateUpgradeIsOff(t *testing.T) {
	lab := mergerLab(t)
	clock := &labClock{at: time.Now().UTC().Truncate(time.Second)}
	lab.l.now = clock.now
	lab.openSession("2.0.0", clock.now())
	lab.sessionWith("CLAUDE.md")
	w := lab.mergerWatchOf()
	w.look(context.Background())
	lab.mergerEnded()
	lab.cfg.TemplateUpgrade = false
	lab.say("CLAUDE.md", 1, "alex", clock.add(5*time.Second))
	clock.add(5 * time.Second)
	w.look(context.Background())
	lab.mergerWatchOf().look(context.Background())
	if n := lab.mergerStarts(); n != 1 {
		t.Errorf("the operator's message started %d runs in all with the action off, want none beyond the first", n)
	}
}

// ADR-0398 §4: the operator's asking starts the merger through the same
// checks: refused with no session open, and while a merger runs, naming
// it; and the watch starts none for a session it already runs for.
func TestMergeStartsTheMergerWhenAsked(t *testing.T) {
	lab := mergerLab(t)
	lab.hold()
	e := Entry{Key: "t", Name: "t", Root: lab.root}
	_, err := Merge(context.Background(), lab.o, e, TriggerAsked)
	var no *Refused
	if !errors.As(err, &no) || !strings.Contains(no.Why, "no template upgrade session is open") {
		t.Errorf("Merge with no session: %v", err)
	}
	lab.openSession("2.0.0", time.Now())
	run, err := Merge(context.Background(), lab.o, e, TriggerAsked)
	if err != nil {
		t.Fatal(err)
	}
	if run.Agent != roles.Merger || run.Role != conventions.RoleMerge || run.Trigger != TriggerAsked || run.PID == 0 {
		t.Errorf("run = %+v", run)
	}
	if _, err := Merge(context.Background(), lab.o, e, TriggerAsked); !errors.As(err, &no) || !strings.Contains(no.Why, "the merger is already running for this project") {
		t.Errorf("a second Merge while it runs: %v", err)
	}
	lab.mergerWatchOf().look(context.Background())
	if n := lab.mergerStarts(); n != 1 {
		t.Errorf("the watch started another merger for the session it runs for: %d runs", n)
	}
	lab.release(roles.Merger)
	// handed over to the serving flai, which settles it at a look
	waitFor(t, "the asked merger run settled", func() bool {
		lab.l.look(context.Background(), false)
		r := mergerRun(lab.state())
		return r != nil && r.Ended != ""
	})
}
