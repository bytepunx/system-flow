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

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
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

// mergerStarts counts the merger runs started for a template upgrade
// session, from the journal.
func (lab *agentLab) mergerStarts() int { return lab.mergerStartsUnder(hostapi.ActionTemplateUpgrade) }

// mergerStartsUnder counts the merger runs started under the host action,
// from the journal.
func (lab *agentLab) mergerStartsUnder(action string) int {
	n := 0
	for _, e := range lab.entries() {
		if e.Action == action && e.Outcome == "done" && strings.Contains(e.Detail, "started ") && strings.Contains(e.Detail, "the role merger") {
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

// S-1034 criterion 5: with the template-upgrade host action on and no
// template upgrade session open, Merge is refused with the operator's Start
// the template upgrade, upgrade.start with no params followed on the Template
// upgrade page, and its words give no command to type.
func TestMergeWithNoSessionOpenCarriesStartTheTemplateUpgrade(t *testing.T) {
	lab := mergerLab(t)
	_, err := Merge(context.Background(), lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, TriggerAsked)
	var no *Refused
	if !errors.As(err, &no) || no.Why != "no template upgrade session is open in this project, and the merger merges one: **Start the template upgrade** opens one" {
		t.Fatalf("Merge with no session open: %v", err)
	}
	got := carriedActs(t, err)
	if len(got) != 1 || got[0].Method != "upgrade.start" || len(got[0].Params) != 0 || got[0].Follow.Kind != actions.FollowTemplateUpgrade {
		t.Errorf("Merge with no session open carries %+v, want upgrade.start alone", got)
	}
	mergerNoCommand(t, err.Error())
}

// mergerNoCommand checks that words, a merger's refusal for the operator,
// give none of the commands they named before their actions (ADR-0402 § 3).
func mergerNoCommand(t *testing.T, words string) {
	t.Helper()
	for _, command := range []string{"flai serve enable", "flai upgrade start"} {
		if strings.Contains(words, command) {
			t.Errorf("the refusal gives %q to type: %s", command, words)
		}
	}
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
	if !errors.As(err, &no) || !strings.Contains(no.Why, "the template-upgrade host action is off for this project, so the merger merges no template upgrade session: **Turn on template-upgrade** turns it on") {
		t.Errorf("Merge with the action off: %v", err)
	}
	turnOnWant(t, "Merge with template-upgrade off", carriedActs(t, err), "template-upgrade")
	mergerNoCommand(t, err.Error())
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
	lab.sayIn(upgrade.StatePath(lab.root), path, n, author, at)
}

// sayIn adds a message by author at at to the conversation on block n of the
// file at path, in the merge whose state is under dir, as flai upgrade block
// --say leaves it.
func (lab *agentLab) sayIn(dir, path string, n int, author string, at time.Time) {
	lab.t.Helper()
	p := filepath.Join(dir, upgrade.ConversationsDir, filepath.FromSlash(path), fmt.Sprintf("%d.jsonl", n))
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

// rebaseLab is a mergerLab with the rebase-merge host action on and the
// template-upgrade one off.
func rebaseLab(t *testing.T) *agentLab {
	t.Helper()
	lab := mergerLab(t)
	lab.cfg.TemplateUpgrade, lab.cfg.RebaseMerge = false, true
	return lab
}

// openRebase records round of story's rebase merge in the lab's main
// checkout, as a stop of its rebase leaves it, started at started and
// stopped at stopped, with each of paths a pending conflicting file.
func (lab *agentLab) openRebase(story string, round int, started, stopped time.Time, paths ...string) {
	lab.t.Helper()
	m := upgrade.RebaseMerge{Story: story, Worktree: filepath.Join(lab.root, ".flai-cache", "worktrees", story), Branch: "story/" + story,
		Main: "0123abc", Replayed: fmt.Sprintf("feed%03d", round), Round: round, StartedBy: "flai", StartedAt: started.UTC().Format(time.RFC3339),
		StoppedAt: stopped.UTC().Format(time.RFC3339), Files: []upgrade.File{}}
	for _, p := range paths {
		m.Files = append(m.Files, upgrade.File{Path: p, Class: upgrade.Conflict, Status: upgrade.StatusPending})
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		lab.t.Fatal(err)
	}
	dir := upgrade.RebasePath(lab.root, story)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, upgrade.SessionFile), data, 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// ADR-0400 §3: a round of a story's rebase merge starts the merger once, in
// the project's main checkout, as the merger in role merge, given the story
// in FLAI_MERGE_STORY and the merge as its inputs, recorded on no item with
// the story as its merge and journalled under the rebase-merge action; a
// look while it runs, a look once it ended, and another flai serve's look,
// as after a restart, start none for the same round, and the merge's next
// round starts another.
func TestARoundOfAStorysRebaseMergeStartsTheMergerOnce(t *testing.T) {
	lab := rebaseLab(t)
	clock := &labClock{at: time.Now().UTC().Truncate(time.Second)}
	lab.l.now = clock.now
	lab.hold()
	w := lab.mergerWatchOf()
	w.look(context.Background())
	if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 0 {
		t.Fatalf("started %d merger runs with no rebase merge open", n)
	}
	started := clock.now()
	lab.openRebase("S-0007", 1, started, started, "flai/a.go", "README.md")
	w.look(context.Background())
	if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 1 {
		t.Fatalf("started %d merger runs for the round, want one", n)
	}
	run := mergerRun(lab.state())
	if run == nil || run.Agent != roles.Merger || run.Role != conventions.RoleMerge || run.RoleName != roles.Merger || run.Action != hostapi.ActionRebaseMerge ||
		run.Merge != "S-0007" || run.Item != "" || run.Story != "" || run.Trigger != TriggerAsked || run.PID == 0 {
		t.Fatalf("run = %+v", run)
	}
	got := lab.roleGiven(roles.Merger)
	real, _ := filepath.EvalSymlinks(lab.root)
	for _, want := range []string{"dir: " + real + "\n", "agent: merger\n", "role: merge\n", "item: unset\n", "story: unset\n", "merge: S-0007\n",
		`{"name":"story","value":"S-0007"}`, `{"name":"worktree","value":".flai-cache/worktrees/S-0007"}`, `{"name":"round","value":"1"}`,
		`{"name":"paths","value":"flai/a.go (pending), README.md (pending)"}`} {
		if !strings.Contains(got, want) {
			t.Errorf("the merger was given\n%s\nwithout %q", got, want)
		}
	}
	w.look(context.Background())
	if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 1 {
		t.Errorf("a second look while it runs started %d runs in all", n)
	}
	lab.release(roles.Merger)
	lab.mergerEnded()
	clock.add(5 * time.Second)
	w.look(context.Background())
	lab.mergerWatchOf().look(context.Background()) // another flai serve, after a restart
	if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 1 {
		t.Errorf("the same round started %d runs in all once the first ended", n)
	}
	if err := os.Remove(filepath.Join(lab.outDir, "release-"+roles.Merger)); err != nil {
		t.Fatal(err)
	}
	lab.openRebase("S-0007", 2, started, clock.add(5*time.Second), "flai/b.go")
	w.look(context.Background())
	if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 2 {
		t.Errorf("the merge's next round started %d runs in all, want two", n)
	}
	if n := lab.mergerStarts(); n != 0 {
		t.Errorf("%d runs journalled under the template-upgrade action", n)
	}
	lab.release(roles.Merger)
	lab.mergerEnded()
}

// ADR-0400 §3, ADR-0398 §4, §6: once the merger has been started for a
// round, a message by the merger on a block's conversation asks for no run;
// the operator's asks for one, once no run is running, and one at most:
// neither another look once that run has ended without answering it, nor
// another flai serve's look, starts another. Another story's open round
// then starts a run for that story.
func TestAnOperatorMessageOnARebaseBlockStartsTheMergerOnce(t *testing.T) {
	lab := rebaseLab(t)
	clock := &labClock{at: time.Now().UTC().Truncate(time.Second)}
	lab.l.now = clock.now
	lab.hold()
	lab.openRebase("S-0007", 1, clock.now(), clock.now(), "flai/a.go")
	w := lab.mergerWatchOf()
	w.look(context.Background())
	if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 1 {
		t.Fatalf("the round started %d merger runs, want one", n)
	}
	lab.release(roles.Merger)
	lab.mergerEnded()

	dir := upgrade.RebasePath(lab.root, "S-0007")
	lab.sayIn(dir, "flai/a.go", 1, roles.Merger, clock.add(5*time.Second))
	w.look(context.Background())
	if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 1 {
		t.Fatalf("a message by the merger started %d runs in all, want none beyond the first", n)
	}

	lab.sayIn(dir, "flai/a.go", 1, "alex", clock.add(5*time.Second))
	lab.sayIn(dir, "design/x.md", 2, "alex", clock.now()) // a path the round does not hold
	if err := os.Remove(filepath.Join(lab.outDir, "release-"+roles.Merger)); err != nil {
		t.Fatal(err)
	}
	clock.add(5 * time.Second)
	w.look(context.Background())
	if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 2 {
		t.Fatalf("the operator's message started %d runs in all, want two", n)
	}
	if run := mergerRun(lab.state()); run.Merge != "S-0007" {
		t.Errorf("the run for the message settles %q's merge", run.Merge)
	}
	lab.logs.mu.Lock()
	logged := lab.logs.buf.String()
	lab.logs.mu.Unlock()
	if !strings.Contains(logged, `blocks="flai/a.go block 1"`) || !strings.Contains(logged, "story=S-0007") {
		t.Errorf("the start for the conversation does not name its story and block:\n%s", logged)
	}
	lab.release(roles.Merger)
	lab.mergerEnded()
	clock.add(5 * time.Second)
	w.look(context.Background())
	lab.mergerWatchOf().look(context.Background()) // another flai serve, after a restart
	if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 2 {
		t.Errorf("the operator's message left unanswered started %d runs in all, want two", n)
	}
	lab.openRebase("S-0008", 1, clock.now(), clock.now(), "web/x.ts")
	w.look(context.Background())
	if n, run := lab.mergerStartsUnder(hostapi.ActionRebaseMerge), mergerRun(lab.state()); n != 3 || run.Merge != "S-0008" {
		t.Errorf("another story's round started %d runs in all, the newest for %q; want three, for S-0008", n, run.Merge)
	}
	lab.mergerEnded()
}

// ADR-0400 §1, §6, §7: with the rebase-merge host action off, a round of a
// story's rebase merge starts no merger, and MergerCanRun says the merger
// cannot run, and why: no flai serve, a flai serve that serves another
// project, the action off, or the merger's agent turned off; with flai serve
// serving the project and the action on, it can, and the open round is
// merged once the action is turned on.
func TestTheMergerIsNotStartedOnARebaseMergeWhileRebaseMergeIsOff(t *testing.T) {
	lab := rebaseLab(t)
	lab.cfg.RebaseMerge = false
	lab.openRebase("S-0007", 1, time.Now(), time.Now(), "flai/a.go")
	w := lab.mergerWatchOf()
	w.look(context.Background())
	if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 0 || mergerRun(lab.state()) != nil {
		t.Fatalf("started %d merger runs with the action off", n)
	}
	_, err := mergerCheckFor(lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, "S-0007")
	if err == nil || !strings.Contains(err.Error(), "the rebase-merge host action is off for this project, so the merger settles no rebase merge: **Turn on rebase-merge** turns it on") {
		t.Errorf("the checks with the action off: %v", err)
	}
	if err != nil {
		turnOnWant(t, "the checks with rebase-merge off", carriedActs(t, err), "rebase-merge")
		mergerNoCommand(t, err.Error())
	}

	if ok, why := MergerCanRun(lab.o, lab.root); ok || !strings.Contains(why, "flai serve is not running on this host") {
		t.Errorf("MergerCanRun with no flai serve: %v, %q", ok, why)
	}
	serving := func(roots ...string) {
		st := Status{PID: os.Getpid(), Updated: time.Now().UTC().Format(time.RFC3339), Connections: map[string]channel.State{}}
		for _, r := range roots {
			st.Connections[r] = channel.State{}
		}
		if err := lab.o.Dir.write(lab.o.Dir.status(), st); err != nil {
			t.Fatal(err)
		}
	}
	serving(t.TempDir())
	if ok, why := MergerCanRun(lab.o, lab.root); ok || !strings.Contains(why, "does not serve the project at "+lab.root) {
		t.Errorf("MergerCanRun under a flai serve of another project: %v, %q", ok, why)
	}
	serving(lab.root)
	if ok, why := MergerCanRun(lab.o, lab.root); ok || why != "the rebase-merge host action is off for this project" {
		t.Errorf("MergerCanRun with the action off: %v, %q", ok, why)
	}
	lab.cfg.RebaseMerge = true
	if ok, why := MergerCanRun(lab.o, lab.root); !ok || why != "" {
		t.Errorf("MergerCanRun with flai serve serving the project and the action on: %v, %q", ok, why)
	}
	w.look(context.Background())
	if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 1 {
		t.Errorf("turning the action on started %d runs for the open round, want one", n)
	}
	lab.mergerEnded()
	lab.manifestAdds("roles:\n  merger:\n    agent:\n      enabled: false\n")
	if ok, why := MergerCanRun(lab.o, lab.root); ok || !strings.Contains(why, "the merger's agent is turned off: roles.merger.agent.enabled is false") {
		t.Errorf("MergerCanRun with the merger's agent off: %v, %q", ok, why)
	}
}

// staysInReviewGit answers git rev-parse --git-path <state> in a worktree
// with that folder below it, as storygit.RebaseInProgress asks it, and fails
// every other command.
type staysInReviewGit struct{}

func (staysInReviewGit) Run(dir, name string, args ...string) (string, error) {
	if name == "git" && len(args) == 3 && args[0] == "rev-parse" && args[1] == "--git-path" {
		return filepath.Join(dir, args[2]), nil
	}
	return "", fmt.Errorf("staysInReviewGit does not answer %s %s", name, strings.Join(args, " "))
}

func (g staysInReviewGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (staysInReviewGit) LookPath(name string) (string, error) { return name, nil }

// staysInReviewRound records round of story's rebase merge, as openRebase
// does, with every path approved, and, when waits, a rebase waiting in the
// story's worktree, as staysInReviewGit reads it.
func staysInReviewRound(lab *agentLab, story string, round int, at time.Time, waits bool, paths ...string) {
	lab.t.Helper()
	lab.openRebase(story, round, at, at, paths...)
	m, err := upgrade.LoadRebase(lab.root, story)
	if err != nil {
		lab.t.Fatal(err)
	}
	for i := range m.Files {
		m.Files[i].Status = upgrade.StatusApproved
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(upgrade.RebasePath(lab.root, story), upgrade.SessionFile), data, 0o644); err != nil {
		lab.t.Fatal(err)
	}
	if waits {
		if err := os.MkdirAll(filepath.Join(m.Worktree, "rebase-merge"), 0o755); err != nil {
			lab.t.Fatal(err)
		}
	}
}

// staysInReviewAsked is the rebase and resolve request of story waiting in
// the lab's jobs folder, and whether one waits.
func staysInReviewAsked(lab *agentLab, story string) (closeout.Request, bool) {
	lab.t.Helper()
	data, err := os.ReadFile(closeout.File(closeout.Dir(filepath.Join(lab.root, ".flai-cache")), story, closeout.RequestSuffix))
	if errors.Is(err, os.ErrNotExist) {
		return closeout.Request{}, false
	}
	var req closeout.Request
	if err == nil {
		err = json.Unmarshal(data, &req)
	}
	if err != nil {
		lab.t.Fatal(err)
	}
	return req, true
}

// ADR-0401 §3, S-1029 criterion 3: once every file of a round of the rebase
// merge of a story in review is approved, with its rebase waiting in its
// worktree, the merger's watch asks its rebase and resolve, as flai, once
// for the round, even while a thread holds the story, and journals that it
// asked; the round's next one asks again. A round with a file pending, a
// story in progress, which its agent continues, and a story in review with
// no rebase waiting ask for nothing.
func TestTheMergerWatchAsksTheRebaseContinuationOnceARoundIsApproved(t *testing.T) {
	lab := rebaseLab(t)
	at := time.Now().UTC().Truncate(time.Second)
	review := lab.inProgress("Waits in review")
	lab.move(review, workitem.Review)
	if _, err := threads.New(lab.repo, threads.NewOptions{Title: "Which way", On: review, Author: "alex", Text: "Which?", Now: at}); err != nil {
		t.Fatal(err)
	}
	working := lab.inProgress("Works")
	idle := lab.inProgress("Rebased already")
	lab.move(idle, workitem.Review)
	o := lab.o
	o.Git = staysInReviewGit{}
	w := newMergerWatch(o, Entry{Key: "t", Name: "t", Root: lab.root}, lab.l, &sync.WaitGroup{})

	lab.openRebase(review, 1, at, at, "flai/a.go")
	if err := os.MkdirAll(filepath.Join(lab.root, ".flai-cache", "worktrees", review, "rebase-merge"), 0o755); err != nil {
		t.Fatal(err)
	}
	w.lookContinuations()
	if _, asked := staysInReviewAsked(lab, review); asked {
		t.Fatal("the continuation was asked while a file of the round is pending")
	}
	staysInReviewRound(lab, review, 1, at, true, "flai/a.go")
	staysInReviewRound(lab, working, 1, at, true, "flai/b.go")
	staysInReviewRound(lab, idle, 1, at, false, "flai/c.go")
	w.lookContinuations()
	req, asked := staysInReviewAsked(lab, review)
	if !asked || req.Story != review || req.Kind != closeout.KindResolve || req.By != storygit.SentBackAuthor {
		t.Fatalf("the continuation's request: %+v, asked %v; want a rebase and resolve of %s by %s", req, asked, review, storygit.SentBackAuthor)
	}
	for _, story := range []string{working, idle} {
		if _, asked := staysInReviewAsked(lab, story); asked {
			t.Errorf("the continuation of %s was asked", story)
		}
	}
	journalled := 0
	for _, e := range lab.entries() {
		if e.Action == closeOutAction && e.Method == resolveMethod && e.Outcome == autoResolveAsked && e.By == storygit.SentBackAuthor && strings.Contains(e.Detail, review+"'s rebase merge, round 1") {
			journalled++
		}
	}
	if journalled != 1 {
		t.Errorf("the continuation was journalled %d times, want once: %+v", journalled, lab.entries())
	}

	// the verify pass takes the request; the same round asks no more
	if err := os.Remove(closeout.File(closeout.Dir(filepath.Join(lab.root, ".flai-cache")), review, closeout.RequestSuffix)); err != nil {
		t.Fatal(err)
	}
	w.lookContinuations()
	if _, asked := staysInReviewAsked(lab, review); asked {
		t.Error("the same round's continuation was asked twice")
	}
	staysInReviewRound(lab, review, 2, at.Add(time.Minute), true, "flai/d.go")
	w.lookContinuations()
	if _, asked := staysInReviewAsked(lab, review); !asked {
		t.Error("the merge's next round asked no continuation")
	}
}
