//go:build !windows

package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/forge"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/host"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mcphttp"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// agentLab is a project with an epic, and a launcher whose command is a stub
// that writes what it was given and, when told to, stays until released.
type agentLab struct {
	t       *testing.T
	root    string
	repo    *workitem.Repo
	epic    *workitem.Item
	l       *launcher
	others  []*launcher // the launchers made after l, as by a restart; settle waits for them too
	cfg     AgentConfig
	mu      sync.Mutex
	journal []hostapi.Entry
	stub    string
	outDir  string
	now     time.Time
	o       Options
	logs    lockedBuffer
}

// attend leaves the sign of someone attending: an MCP cursor written now.
func (lab *agentLab) attend() {
	lab.t.Helper()
	cursor := filepath.Join(lab.root, ".flai-cache", "mcp", "claude.json")
	_ = os.MkdirAll(filepath.Dir(cursor), 0o755)
	if err := os.WriteFile(cursor, []byte(`{}`), 0o600); err != nil {
		lab.t.Fatal(err)
	}
}

// lockedBuffer is a log the stub's goroutines and the test share.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// said counts the lines logged as agent not started for story.
func (lab *agentLab) said(story string) int {
	lab.logs.mu.Lock()
	defer lab.logs.mu.Unlock()
	n := 0
	for line := range strings.Lines(lab.logs.buf.String()) {
		if strings.Contains(line, `msg="agent not started"`) && strings.Contains(line, "story="+story+" ") {
			n++
		}
	}
	return n
}

func newAgentLab(t *testing.T) *agentLab {
	t.Helper()
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	lab := &agentLab{t: t, root: root, repo: repo, outDir: t.TempDir(), now: time.Now()}
	lab.epic, err = repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: "Epic", Owner: "alex", Now: lab.now})
	if err != nil {
		t.Fatal(err)
	}
	// The stub is a program, not a shell command line: flai runs it as it
	// stands. It records its arguments, directory, and environment, then
	// waits for a file named after its story to appear, if asked to.
	lab.stub = filepath.Join(lab.outDir, "stub-agent")
	// Asked to stop (S-0170), it marks its exit as it would have ended.
	script := "#!/bin/sh\n" +
		"trap 'touch \"" + lab.outDir + "/ended-$$\"; exit 143' TERM\n" +
		"out=\"" + lab.outDir + "/$FLAI_STORY.txt\"\n" +
		"{ echo \"args: $*\"; echo \"dir: $(pwd)\"; echo \"agent: $FLAI_AGENT\"; echo \"story: $FLAI_STORY\"; echo \"session: $FLAI_SESSION\"; echo \"answered: $FLAI_ANSWERED\"; echo \"host: ${FLAI_HOST_URL-unset} ${FLAI_HOST_TOKEN-unset}\"; echo \"config: ${FLAI_CONFIG-unset}\"; echo \"gateway: ${ANTHROPIC_BASE_URL-unset} ${ANTHROPIC_AUTH_TOKEN-unset}\"; echo \"forge: ${GITHUB_TOKEN-unset} ${S0393_FORGE_TOKEN-unset} ${S0393_KEPT-unset}\"; echo \"mcp: ${FLAI_MCP_URL-unset} ${FLAI_MCP_TOKEN-unset}\"; } > \"$out\"\n" +
		"while [ -f \"" + lab.outDir + "/hold\" ] && [ ! -f \"" + lab.outDir + "/release-$FLAI_STORY\" ]; do sleep 0.05; done\n" +
		"touch \"" + lab.outDir + "/ended-$$\"\n"
	if err := os.WriteFile(lab.stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	// The command cannot ask before a protected write: the operator says
	// their arguments deny the protected paths, so it starts (ADR-0131).
	lab.cfg = AgentConfig{Enabled: true, Command: []string{lab.stub, "work on {story}", "--root={root}", "$(echo not a shell)"}, Name: "builder",
		Lifts: map[string]HarnessLifts{harness.Command: {DenyProtected: true}}}
	o := Options{Dir: Dir(filepath.Join(t.TempDir(), "serve")), Logger: slog.New(slog.NewTextHandler(&lab.logs, nil)), Now: time.Now,
		Agent: func(string) AgentConfig { return lab.cfg },
		Host: hostapi.Host{Record: func(e hostapi.Entry) {
			lab.mu.Lock()
			defer lab.mu.Unlock()
			lab.journal = append(lab.journal, e)
		}}}
	_ = os.MkdirAll(string(o.Dir), 0o700)
	lab.o = o
	lab.l = newLauncher(o, Entry{Key: "t", Name: "t", Root: root})
	lab.l.look(context.Background(), false) // what flai serve does when it begins to serve a project
	// Registered after the temp folders, so it runs before they are removed:
	// a stub still writing, or the launcher recording that one ended, would
	// otherwise put a file in a folder as testing removes it.
	t.Cleanup(lab.settle)
	return lab
}

// startedPID finds the process ID in a journal entry for a started agent.
var startedPID = regexp.MustCompile(`\(pid (\d+)\)`)

// launcher is another flai serve on the lab's project, as after a restart.
// The lab waits for its agents too before its folders go: a launcher records
// an agent's end under the root after the stub has exited (I-0343).
func (lab *agentLab) launcher() *launcher {
	l := newLauncher(lab.o, lab.l.entry)
	lab.others = append(lab.others, l)
	return l
}

// settle ends every stub still held and waits, for a few seconds at most,
// until nothing of the lab is unsettled. Past the deadline it logs what it
// still waited for, so that a cleanup that then fails names it.
func (lab *agentLab) settle() {
	_ = os.Remove(filepath.Join(lab.outDir, "hold"))
	deadline := time.Now().Add(5 * time.Second)
	for {
		waited, running := lab.unsettled()
		if len(waited) == 0 && len(running) == 0 {
			return
		}
		if !time.Now().Before(deadline) {
			lab.t.Logf("settle gave up waiting: launchers still wait for %v; stubs not ended: %v", waited, running)
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// unsettled is what settle waits for: each agent a launcher of the lab has
// not recorded as ended yet, and each stub the journal says was started that
// runs and has not marked its exit. A stub that was killed, or that marks
// nothing, has ended once its process has. A run the test made up, with no
// PID or that of a process that is gone, has no process to wait for.
func (lab *agentLab) unsettled() (waited, running []string) {
	for i, l := range append([]*launcher{lab.l}, lab.others...) {
		l.mu.Lock()
		for pid := range l.waiting {
			waited = append(waited, fmt.Sprintf("launcher %d pid %d", i, pid))
		}
		l.mu.Unlock()
	}
	for _, e := range lab.entries() {
		m := startedPID.FindStringSubmatch(e.Detail)
		if m == nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(lab.outDir, "ended-"+m[1])); err == nil {
			continue
		}
		// every agent is started through Detach, so Owns knows it, and a PID
		// of 0 is no process
		if pid, err := strconv.Atoi(m[1]); err == nil && Owns(pid, 0) {
			running = append(running, "pid "+m[1])
		}
	}
	return waited, running
}

// I-0343: the lab's cleanup waits for every launcher the lab made, not only
// its first, so that a second launcher still recording an agent's end does
// not write into a folder as testing removes it.
func TestTheLabSettlesEveryLauncherItMade(t *testing.T) {
	lab := newAgentLab(t)
	fresh := lab.launcher()
	// an agent fresh waits for, whose end it records in 200 ms
	fresh.mu.Lock()
	fresh.waiting[-1] = true
	fresh.mu.Unlock()
	go func() {
		time.Sleep(200 * time.Millisecond)
		fresh.mu.Lock()
		delete(fresh.waiting, -1)
		fresh.mu.Unlock()
	}()
	lab.settle()
	fresh.mu.Lock()
	defer fresh.mu.Unlock()
	if len(fresh.waiting) != 0 {
		t.Errorf("settle returned while the second launcher still waited for %v", fresh.waiting)
	}
}

// S-1240: the lab's cleanup waits for an agent a test started until it has
// ended and its end is recorded, and for nothing that does not run: neither a
// run the test made up nor an agent that ended without marking its exit.
func TestTheLabSettlesOnlyWhatRuns(t *testing.T) {
	// command has the lab start a program of its own, which marks no exit
	command := func(t *testing.T, lab *agentLab, script string) {
		t.Helper()
		path := filepath.Join(lab.outDir, "unmarked-agent")
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		lab.cfg.Command = []string{path}
	}
	nothing := func(t *testing.T, lab *agentLab) {
		t.Helper()
		if waited, running := lab.unsettled(); len(waited) != 0 || len(running) != 0 {
			t.Errorf("settle waits for launchers' %v and stubs %v, want nothing", waited, running)
		}
	}
	t.Run("an agent still running is waited for", func(t *testing.T) {
		lab := newAgentLab(t)
		busy := filepath.Join(lab.outDir, "busy")
		if err := os.WriteFile(busy, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		command(t, lab, "while [ -f \""+busy+"\" ]; do sleep 0.05; done")
		lab.hold() // settle removes it as it begins
		id := lab.ready("Busy")
		lab.l.look(context.Background(), false)
		run := lab.run(id)
		if !run.live() {
			t.Fatalf("the agent did not start: %+v", run)
		}
		settled := make(chan struct{})
		go func() {
			defer close(settled)
			lab.settle()
		}()
		waitFor(t, "settle began", func() bool { _, err := os.Stat(filepath.Join(lab.outDir, "hold")); return err != nil })
		if _, running := lab.unsettled(); !slices.Equal(running, []string{"pid " + strconv.Itoa(run.PID)}) {
			t.Errorf("stubs settle waits for = %v, want the agent's, pid %d", running, run.PID)
		}
		select {
		case <-settled:
			t.Error("settle returned while the agent ran")
		default:
		}
		if err := os.Remove(busy); err != nil {
			t.Fatal(err)
		}
		<-settled
		if r := lab.run(id); r.Ended == "" || Alive(run.PID) {
			t.Errorf("settle returned before the agent's end was recorded: %+v", r)
		}
		nothing(t, lab)
	})
	t.Run("a run the test made up is not", func(t *testing.T) {
		lab := newAgentLab(t)
		gone := exec.Command("true")
		if err := gone.Run(); err != nil {
			t.Fatal(err)
		}
		for _, pid := range []int{0, gone.Process.Pid} {
			lab.o.Host.Record(hostapi.Entry{Detail: fmt.Sprintf("the made-up run (pid %d), ended, worked", pid)})
		}
		nothing(t, lab)
	})
	t.Run("an agent that ended without marking its exit is not", func(t *testing.T) {
		lab := newAgentLab(t)
		command(t, lab, "exit 0")
		id := lab.ready("Unmarked")
		lab.l.look(context.Background(), false)
		waitFor(t, "the agent ended", func() bool { r := lab.run(id); return r != nil && r.Ended != "" })
		pid := strconv.Itoa(lab.run(id).PID)
		if j := lab.entries(); len(j) == 0 || !strings.Contains(j[0].Detail, "(pid "+pid+")") {
			t.Fatalf("journal: %+v, want the agent's start with pid %s", j, pid)
		}
		if _, err := os.Stat(filepath.Join(lab.outDir, "ended-"+pid)); err == nil {
			t.Fatal("the agent marked its exit")
		}
		lab.settle()
		nothing(t, lab)
	})
}

func (lab *agentLab) ready(title string) string { return lab.readyWith(title, nil) }

// readyWith makes a story with an agent and moves it to ready.
func (lab *agentLab) readyWith(title string, a *manifest.Agent) string {
	lab.t.Helper()
	id := lab.backlog(title, a)
	lab.toReady(id)
	return id
}

// readyOn makes a story whose agent names a harness flai check refuses, as
// a story written by hand or by another flai may, and moves it to ready: for
// a start-time refusal, or an adapter a test adds to harness.Adapters
// (I-0440).
func (lab *agentLab) readyOn(title string, a *manifest.Agent) string {
	lab.t.Helper()
	id := lab.backlog(title, nil)
	lab.setAgent(id, a)
	lab.toReady(id)
	return id
}

// backlog makes a story with an agent and a criterion, in backlog. It
// touches a path of its own, so that no other story holds it (S-0128).
func (lab *agentLab) backlog(title string, a *manifest.Agent, touches ...string) string {
	lab.t.Helper()
	if touches == nil {
		touches = []string{"docs/" + strings.ToLower(strings.ReplaceAll(title, " ", "-"))}
	}
	st, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Parent: lab.epic.ID, Owner: "alex", Agent: a, Touches: touches, Now: lab.now})
	if err != nil {
		lab.t.Fatal(err)
	}
	data, _ := os.ReadFile(st.Path)
	_ = os.WriteFile(st.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [x] works\n", 1)), 0o644)
	return st.ID
}

// toReady moves a story to ready, as the designer does from the board.
func (lab *agentLab) toReady(id string) {
	lab.t.Helper()
	st, err := lab.repo.Get(id)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(st, workitem.Ready, "alex", "", lab.now); err != nil {
		lab.t.Fatal(err)
	}
}

// S-0116: a story moved from backlog to ready gets its agent at the next look
// while the in-progress limit has room, and once there is room when it has none.
func TestAStoryMovedFromBacklogToReadyGetsItsAgentWhenThereIsRoom(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limit(1)
	lab.hold()
	first, second := lab.backlog("First", nil), lab.backlog("Second", nil)
	lab.l.look(ctx, false)
	if len(lab.entries()) != 0 {
		t.Fatalf("a story in backlog was started: %+v", lab.entries())
	}
	lab.toReady(first)
	lab.l.look(ctx, false)
	waitFor(t, "the first story's agent runs", func() bool { return lab.run(first).live() })
	// its agent pulls it; the limit is full when the second is moved to ready
	lab.move(first, workitem.InProgress)
	lab.toReady(second)
	lab.l.look(ctx, false)
	if lab.run(second) != nil || !strings.Contains(lab.state().Waiting, "limit leaves no room for "+second) {
		t.Fatalf("started over the limit: %+v", lab.state())
	}
	// the first reaches review: there is room, and the second is started
	lab.move(first, workitem.Review)
	lab.l.look(ctx, false)
	waitFor(t, "the second story's agent runs", func() bool { return lab.run(second).live() })
	lab.release(first)
	lab.release(second)
	waitFor(t, "both end", func() bool { return !lab.run(first).live() && !lab.run(second).live() })
}

// S-0243, I-0007: while review is full no ready story's agent is started,
// whatever room the in-progress limit leaves, and the state says why; an
// agent already started goes on; once a story leaves review, the waiting
// one is started.
func TestNoAgentStartsWhileReviewIsFull(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limits(3, 1)
	lab.hold()
	started := lab.ready("Started")
	lab.l.look(ctx, false)
	waitFor(t, "the started story's agent runs", func() bool { return lab.run(started).live() })
	reviewed := lab.ready("Reviewed")
	lab.move(reviewed, workitem.InProgress)
	lab.move(reviewed, workitem.Review)
	waiting := lab.ready("Waiting")
	lab.l.look(ctx, false)
	full := "review is full (1 of 1): accept or send back a story; it holds " + waiting
	if lab.run(waiting) != nil || !strings.Contains(lab.state().Waiting, full) || lab.said(waiting) != 1 {
		t.Fatalf("started with review full: %+v", lab.state())
	}
	if !lab.run(started).live() {
		t.Errorf("a full review stopped an agent already started: %+v", lab.run(started))
	}
	// the reviewed story is sent back: review has room, and the waiting one is started
	back, _ := lab.repo.Get(reviewed)
	if _, err := lab.repo.Transition(back, workitem.InProgress, "alex", "not yet", lab.now); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "the waiting story's agent runs", func() bool { return lab.run(waiting).live() })
	lab.release(started)
	lab.release(waiting)
	waitFor(t, "both end", func() bool { return !lab.run(started).live() && !lab.run(waiting).live() })
}

func (lab *agentLab) state() AgentState { return lab.l.dir.AgentStates()[lab.root] }

// onTheHostsCommand gives the project a default agent naming the host's
// command in system-flow.yaml. With no command set, nothing can start an
// agent, and flai's built-in default, which would run the host's real
// claude, is never reached (ADR-0261).
func (lab *agentLab) onTheHostsCommand() {
	lab.t.Helper()
	path := filepath.Join(lab.root, manifest.File)
	data, err := os.ReadFile(path)
	if err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, "agent:\n  harness: command\n"...), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

func (lab *agentLab) run(id string) *AgentRun { return lab.state().Stories[id] }

// move puts a story in a state, as its agent would.
func (lab *agentLab) move(id, to string) {
	lab.t.Helper()
	if to == workitem.Review {
		// a story goes to review with its tasks written
		if _, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Work", Parent: id, Owner: "builder-" + id, Now: lab.now}); err != nil {
			lab.t.Fatal(err)
		}
	}
	st, _ := lab.repo.Get(id)
	if _, err := lab.repo.Transition(st, to, "builder-"+id, "", lab.now); err != nil {
		lab.t.Fatal(err)
	}
}

func (lab *agentLab) limit(inProgress int) { lab.limits(inProgress, 3) }

// limits sets the in-progress and review limits (S-0243).
func (lab *agentLab) limits(inProgress, review int) {
	_ = os.WriteFile(filepath.Join(lab.root, "wip/kanban/board.md"), []byte(fmt.Sprintf("---\ntitle: Board\nstatus: active\nwip_limits:\n  ready: 5\n  in-progress: %d\n  review: %d\n---\n\n# Board\n", inProgress, review)), 0o644)
}

func (lab *agentLab) release(id string) {
	_ = os.WriteFile(filepath.Join(lab.outDir, "release-"+id), nil, 0o644)
}

func (lab *agentLab) hold() { _ = os.WriteFile(filepath.Join(lab.outDir, "hold"), nil, 0o644) }

func (lab *agentLab) entries() []hostapi.Entry {
	lab.mu.Lock()
	defer lab.mu.Unlock()
	return append([]hostapi.Entry{}, lab.journal...)
}

// waitFor polls ok until it holds, failing the test after 30 seconds: a
// condition that holds is seen within a poll on a fast host, and the
// deadline is there for a loaded one (load 23.7 in I-0226), not for speed.
func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("never happened: %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestAStoryEnteringReadyStartsTheOperatorsCommand(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	id := lab.ready("First")
	lab.l.look(ctx, false)
	out := filepath.Join(lab.outDir, id+".txt")
	waitFor(t, "the stub ran", func() bool { _, err := os.Stat(out); return err == nil })
	waitFor(t, "the stub ended", func() bool { r := lab.run(id); return r != nil && r.Ended != "" })
	got, _ := os.ReadFile(out)
	real, _ := filepath.EvalSymlinks(lab.root)
	for _, want := range []string{
		"args: work on " + id + " --root=" + lab.root + " $(echo not a shell)", // replaced, and nothing else interpreted
		"dir: " + real, "agent: builder-" + id, "story: " + id, "session: 2",
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the stub was given\n%s\nwithout %q", got, want)
		}
	}
	last := lab.state().Last
	if last.Story != id || last.Command != "stub-agent" || last.Harness != harness.Command || last.Agent != "builder-"+id || last.PID == 0 || last.Exit == nil || *last.Exit != 0 || last.Log == "" {
		t.Errorf("state: %+v", last)
	}
	// it ended with its story still in ready: that is no work done
	if last.Outcome != OutcomeFailed || !strings.Contains(last.Why, "ended (exit 0) with "+id+" in ready") {
		t.Errorf("outcome: %+v", last)
	}
	j := lab.entries()
	if len(j) != 1 || j[0].Action != hostapi.ActionAgent || j[0].Outcome != "done" || !strings.Contains(j[0].Detail, "started stub-agent (command) for "+id) || j[0].Project != "t" {
		t.Errorf("journal: %+v", j)
	}
	// tried since it entered ready: another look starts nothing, until it
	// enters ready again, and says so once
	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	if len(lab.entries()) != 1 {
		t.Errorf("started twice: %+v", lab.entries())
	}
	if w := lab.state().Waiting; !strings.Contains(w, id+" has had its agent since it entered ready") || !strings.Contains(w, "failed: ended (exit 0)") {
		t.Errorf("waiting: %q", w)
	}
	if n := lab.said(id); n != 1 {
		t.Errorf("logged %d times why %s waits", n, id)
	}
}

// S-0183: an agent gets no way to the operator's host and no config of flai
// serve's (I-0044), and keeps the rest of its environment.
func TestAnAgentIsStartedWithoutTheHostsAddressTokenOrConfig(t *testing.T) {
	t.Setenv(host.URLEnv, "http://127.0.0.1:4241")
	t.Setenv(host.TokenEnv, "host-secret")
	t.Setenv(config.EnvVar, filepath.Join(t.TempDir(), "config.json"))
	lab := newAgentLab(t)
	id := lab.ready("Clean")
	lab.l.look(context.Background(), false)
	out := filepath.Join(lab.outDir, id+".txt")
	waitFor(t, "the stub ended", func() bool { r := lab.run(id); return r != nil && r.Ended != "" })
	got, _ := os.ReadFile(out)
	for _, want := range []string{"host: unset unset\n", "config: unset\n", "story: " + id + "\n"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the stub was given\n%s\nwithout %q", got, want)
		}
	}
}

// S-0393: an agent gets no forge's token, neither in the forge's default
// variable nor in the one the host names, whatever the project's acceptance
// mode, and keeps the rest of its environment.
func TestAnAgentIsStartedWithoutAForgesToken(t *testing.T) {
	t.Setenv(config.DefaultGitHubTokenEnv, "ghp_default-never-given")
	t.Setenv("S0393_FORGE_TOKEN", "ghp_named-never-given")
	t.Setenv("S0393_KEPT", "kept")
	lab := newAgentLab(t)
	lab.cfg.ForgeTokenEnvs = []string{"S0393_FORGE_TOKEN"}
	id := lab.ready("Tokenless")
	lab.l.look(context.Background(), false)
	waitFor(t, "the stub ended", func() bool { r := lab.run(id); return r != nil && r.Ended != "" })
	got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
	if !strings.Contains(string(got), "forge: unset unset kept\n") || strings.Contains(string(got), "ghp_") {
		t.Errorf("the stub was given\n%s\nwant neither forge token and the rest kept", got)
	}
}

// The forges' tokens are left out of an environment whether or not the host
// names a variable for one, and with no say from the host at all.
func TestWithoutForgeTokens(t *testing.T) {
	env := []string{"PATH=/bin", "GITHUB_TOKEN=d", "GH_PAT=n", "GITHUB_TOKEN_X=x", "HOME=/h"}
	lab := newAgentLab(t)
	lab.cfg.ForgeTokenEnvs = []string{"GH_PAT"}
	if got := lab.l.withoutForgeTokens(slices.Clone(env)); !slices.Equal(got, []string{"PATH=/bin", "GITHUB_TOKEN_X=x", "HOME=/h"}) {
		t.Errorf("named: env = %v, want both tokens left out and the rest kept", got)
	}
	lab.cfg.ForgeTokenEnvs = nil
	if got := lab.l.withoutForgeTokens(slices.Clone(env)); !slices.Equal(got, []string{"PATH=/bin", "GH_PAT=n", "GITHUB_TOKEN_X=x", "HOME=/h"}) {
		t.Errorf("default: env = %v, want GITHUB_TOKEN left out", got)
	}
	bare := &launcher{}
	if got := bare.withoutForgeTokens(slices.Clone(env)); !slices.Equal(got, []string{"PATH=/bin", "GH_PAT=n", "GITHUB_TOKEN_X=x", "HOME=/h"}) {
		t.Errorf("no config: env = %v, want GITHUB_TOKEN left out", got)
	}
}

// setAgent changes a story's agent, as the dashboard or flai edit would.
func (lab *agentLab) setAgent(id string, a *manifest.Agent) {
	lab.t.Helper()
	it, err := lab.repo.Get(id)
	if err != nil {
		lab.t.Fatal(err)
	}
	it.Agent = a
	if err := lab.repo.Save(it); err != nil {
		lab.t.Fatal(err)
	}
}

// S-0116: a story in ready whose agent failed gets another once its agent is
// changed, within the in-progress limit, and not while its agent runs.
func TestAChangedAgentStartsAReadyStoryAgain(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limit(2)
	started := func() int { return len(lab.entries()) }
	ended := func(id string) func() bool {
		return func() bool { r := lab.run(id); return r != nil && r.Ended != "" }
	}
	// a harness flai cannot start: the run fails, and records what it was started with
	id := lab.readyOn("A", &manifest.Agent{Harness: "no-such-harness"})
	lab.l.look(ctx, false)
	if r := lab.run(id); r == nil || r.Outcome != OutcomeFailed || r.StoryAgent == nil || r.StoryAgent.Harness != "no-such-harness" {
		t.Fatalf("the failed start: %+v", r)
	}
	lab.l.look(ctx, false)
	if started() != 1 || !strings.Contains(lab.state().Waiting, "it gets another when it enters ready again, its agent is changed, or it is restarted") {
		t.Fatalf("started again with nothing changed: %d, %q", started(), lab.state().Waiting)
	}
	// the designer changes its agent while it stays in ready
	lab.setAgent(id, &manifest.Agent{Model: "m1"})
	lab.l.look(ctx, false)
	if started() != 2 {
		t.Fatalf("a changed harness started nothing: %+v", lab.entries())
	}
	waitFor(t, "the second run ended", ended(id))
	if r := lab.run(id); r.StoryAgent == nil || r.StoryAgent.Model != "m1" || r.Harness != harness.Command {
		t.Errorf("the second run: %+v", r)
	}
	lab.l.look(ctx, false)
	if started() != 2 {
		t.Fatalf("started again with nothing changed since: %+v", lab.entries())
	}
	// a config value is a change; the in-progress limit still holds it back
	busy := lab.ready("Busy")
	lab.move(busy, workitem.InProgress)
	other := lab.ready("Other")
	lab.move(other, workitem.InProgress)
	lab.setAgent(id, &manifest.Agent{Model: "m1", Config: map[string]string{"effort": "high"}})
	lab.l.look(ctx, false)
	if started() != 2 || !strings.Contains(lab.state().Waiting, "limit leaves no room for "+id) {
		t.Fatalf("started over the limit: %d, %q", started(), lab.state().Waiting)
	}
	lab.move(busy, workitem.Review)
	lab.hold()
	lab.l.look(ctx, false)
	waitFor(t, "the third run", func() bool { return lab.run(id).live() })
	if started() != 3 || lab.run(id).StoryAgent.Config["effort"] != "high" {
		t.Fatalf("room again: %+v", lab.run(id))
	}
	// a change while its agent runs starts nothing more
	lab.setAgent(id, &manifest.Agent{Model: "m2"})
	lab.l.look(ctx, false)
	if started() != 3 {
		t.Errorf("a change while its agent ran started another: %+v", lab.entries())
	}
	lab.release(id)
	waitFor(t, "the third run ended", ended(id))
}

// A run recorded before S-0116 says nothing of the story's agent: it counts as
// unchanged, so upgrading flai starts no story again on its own.
func TestARunWithoutItsStorysAgentCountsAsUnchanged(t *testing.T) {
	for _, c := range []struct {
		run  *manifest.Agent
		now  *manifest.Agent
		want bool
	}{
		{nil, &manifest.Agent{Model: "m"}, false},
		{&manifest.Agent{}, nil, false},
		{&manifest.Agent{}, &manifest.Agent{Harness: "claude-code"}, true},
		{&manifest.Agent{Model: "m", Config: map[string]string{"effort": "high"}}, &manifest.Agent{Model: "m", Config: map[string]string{"effort": "high"}}, false},
		{&manifest.Agent{Model: "m", Config: map[string]string{"effort": "high"}}, &manifest.Agent{Model: "m", Config: map[string]string{"effort": "low"}}, true},
	} {
		if got := agentChanged(&AgentRun{StoryAgent: c.run}, c.now); got != c.want {
			t.Errorf("run %+v, story %+v: changed %v, want %v", c.run, c.now, got, c.want)
		}
	}
}

// S-0104: one agent per story, as many as the in-progress limit leaves room
// for, counting those started for stories still in ready.
func TestAnAgentForEveryReadyStoryWithinTheLimit(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limit(2)
	lab.hold()
	a, b, c := lab.ready("A"), lab.ready("B"), lab.ready("C")
	lab.l.look(ctx, false)
	waitFor(t, "two run", func() bool { return lab.run(a).live() && lab.run(b).live() })
	if lab.run(c) != nil || !strings.Contains(lab.state().Waiting, "leaves no room for "+c) {
		t.Fatalf("the third waits: %+v", lab.state())
	}
	// A's agent pulls its story and finishes it; C still waits while B is in ready with an agent
	lab.move(a, workitem.InProgress)
	lab.l.look(ctx, false)
	if lab.run(c) != nil {
		t.Fatalf("A in progress and B reserved leave no room: %+v", lab.run(c))
	}
	lab.move(a, workitem.Review)
	lab.release(a)
	select {
	case <-lab.l.again:
	case <-time.After(5 * time.Second):
		t.Fatal("the launcher was not told the agent ended")
	}
	if r := lab.run(a); r.Outcome != OutcomeWorked || r.Why != "" {
		t.Errorf("A reached review: %+v", r)
	}
	lab.l.look(ctx, true)
	waitFor(t, "C runs", func() bool { return lab.run(c).live() })
	lab.release(b)
	lab.release(c)
	waitFor(t, "all end", func() bool { return !lab.run(b).live() && !lab.run(c).live() })
}

// S-0104: a story's harness is started through its adapter with the story's
// model and options and the operator's program for it.
func TestAStorysHarnessIsStartedWithItsModel(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Command = nil
	lab.cfg.Flai = "/usr/local/bin/flai"
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub, Args: []string{"--permission-mode", "acceptEdits"}}}
	id := lab.readyWith("Worked by claude", &manifest.Agent{Harness: harness.ClaudeCode, Model: "claude-haiku-4-5", Config: map[string]string{"effort": "low"}})
	lab.l.look(ctx, false)
	out := filepath.Join(lab.outDir, id+".txt")
	waitFor(t, "it ended", func() bool { r := lab.run(id); return r != nil && !r.live() })
	got, _ := os.ReadFile(out)
	for _, want := range []string{"-p You are builder-" + id, "--model claude-haiku-4-5", "--effort low", "--permission-mode acceptEdits", `"command":"/usr/local/bin/flai"`, "agent: builder-" + id} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the harness was given\n%s\nwithout %q", got, want)
		}
	}
	if r := lab.run(id); r.Harness != harness.ClaudeCode || r.Model != "claude-haiku-4-5" || r.Command != "stub-agent" {
		t.Errorf("run: %+v", r)
	}

	// what the story says that the harness does not take is refused, and said
	bad := lab.readyWith("Asks for too much", &manifest.Agent{Harness: harness.ClaudeCode, Config: map[string]string{"permission_mode": "bypassPermissions"}})
	lab.l.look(ctx, false)
	if r := lab.run(bad); r == nil || r.Outcome != OutcomeFailed || !strings.Contains(r.Why, `takes no config key "permission_mode"`) || r.PID != 0 {
		t.Fatalf("refused: %+v", r)
	}
	unknown := lab.readyOn("Some other harness", &manifest.Agent{Harness: "cursor"})
	lab.l.look(ctx, false)
	if r := lab.run(unknown); r == nil || !strings.Contains(r.Why, `harness "cursor" is not one of the project's harnesses`) || !strings.Contains(r.Why, "flai serve agent harness cursor --add --type <type>") {
		t.Fatalf("unknown harness: %+v", r)
	}
	// the thread on the refused option journals its opening beside them
	j := slices.DeleteFunc(lab.entries(), func(e hostapi.Entry) bool { return e.Method != "serve.agent" })
	if len(j) != 3 || j[1].Outcome != "failed" || j[2].Outcome != "failed" {
		t.Errorf("journal: %+v", j)
	}
}

// I-0265, ADR-0289: the start request of a story's agent carries the
// operator's outside folders for the harness it runs on, and no other
// harness's, so that claude-code passes each as --add-dir after flai's
// permission handler and before the operator's arguments; a strategic
// agent's start request carries them too. On the container harness they are
// the container entry's, which it mounts, carried in pilot's start request.
func TestAStorysAgentGetsTheOutsideFoldersOfItsHarness(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Command = nil
	lab.cfg.Flai = "/usr/local/bin/flai"
	lab.cfg.Harnesses = map[string]harness.Host{
		harness.ClaudeCode: {Program: lab.stub, Args: []string{"--permission-mode", "acceptEdits"}, Outside: []string{"/srv/other-repo", "/home/me/src/kluster"}},
		harness.OpenCode:   {Outside: []string{"/srv/opencode-only"}},
	}
	id := lab.readyWith("Reads another repository", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it ended", func() bool { r := lab.run(id); return r != nil && !r.live() })
	got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
	if want := "--permission-prompt-tool mcp__flai__permission_prompt --add-dir /srv/other-repo --add-dir /home/me/src/kluster --permission-mode acceptEdits"; !strings.Contains(string(got), want) {
		t.Errorf("the harness was given\n%s\nwithout %q", got, want)
	}
	if strings.Contains(string(got), "/srv/opencode-only") {
		t.Errorf("another harness's folder was given:\n%s", got)
	}

	// a strategic agent's start builds its request in the same place
	agent := &manifest.Agent{Harness: harness.ClaudeCode}
	name, adapter, err := harness.For(agent, false)
	if err != nil {
		t.Fatal(err)
	}
	st, _, err := lab.l.startOf(lab.cfg, &AgentRun{}, adapter, name, harness.Request{Role: conventions.RolePlan, Item: lab.epic.ID, Root: lab.root, Project: "t", Agent: agent, Name: "planner-" + lab.epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	if i := slices.Index(st.Argv, "--add-dir"); i < 0 || !slices.Equal(st.Argv[i:i+4], []string{"--add-dir", "/srv/other-repo", "--add-dir", "/home/me/src/kluster"}) {
		t.Errorf("the planner was not given the folders: %q", st.Argv)
	}
}

// I-0265, ADR-0289: a story's agent on the container harness running
// claude-code inside gets the container entry's outside folders in pilot's
// start request, not the claude-code entry's.
func TestAContainerStartRequestCarriesTheContainersOutsideFolders(t *testing.T) {
	lab, _ := containerLab(t)
	ctx := context.Background()
	c := lab.cfg.Harnesses[harness.Container]
	c.Outside = []string{"/srv/mounted"}
	lab.cfg.Harnesses[harness.Container] = c
	lab.cfg.Harnesses[harness.ClaudeCode] = harness.Host{Outside: []string{"/srv/host-only"}}
	id := containerStory(lab, "Reads another repository in a container", &manifest.Agent{Harness: harness.Container})
	lab.l.look(ctx, false)
	waitFor(t, "it ended", func() bool { r := lab.run(id); return r != nil && !r.live() })
	if r := lab.run(id); r.Error != "" {
		t.Fatalf("run: %+v", r)
	}
	if req := lab.pilotRequest(id); !slices.Equal(req.Outside, []string{"/srv/mounted"}) {
		t.Errorf("the start request's outside folders %q, want the container entry's", req.Outside)
	}
}

// waitsAre fails the test unless the state's waits are want, both as the
// launcher keeps them and as another process parses them from agents.json,
// and waiting is their words joined.
func (lab *agentLab) waitsAre(want ...Wait) {
	lab.t.Helper()
	parsed, err := parseAgents(lab.l.dir.agents())
	if err != nil {
		lab.t.Fatal(err)
	}
	var whys []string
	for _, w := range want {
		whys = append(whys, w.Why)
	}
	for from, st := range map[string]AgentState{"kept": lab.state(), "agents.json": parsed[lab.root]} {
		if !reflect.DeepEqual(st.Waits, want) {
			lab.t.Errorf("%s: waits = %+v, want %+v", from, st.Waits, want)
		}
		if joined := strings.Join(whys, "; "); st.Waiting != joined {
			lab.t.Errorf("%s: waiting = %q, want %q", from, st.Waiting, joined)
		}
	}
}

// I-0563: the reason a ready story that has had its agent waits, whose words
// name Retry, is kept apart from the others with the story and the restart it
// names, so that the story page can draw it as a button.
func TestATriedStorysReasonCarriesItsRestart(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	id := lab.ready("Tried")
	lab.l.look(ctx, false)
	waitFor(t, "the agent ended", func() bool { r := lab.run(id); return r != nil && r.Ended != "" })
	lab.l.look(ctx, false)
	lab.waitsAre(Wait{Why: tried(id, lab.run(id)), Stories: []string{id}, Actions: []actions.Action{actions.RestartAgent(id)}})
	if a := lab.state().Waits[0].Actions[0]; a.Method != "agent.restart" || a.Params["id"] != id {
		t.Errorf("action = %+v, want agent.restart with id %s", a, id)
	}
	data, err := os.ReadFile(lab.l.dir.agents())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"waits":`, `"why":`, `"stories":`, `"actions":`} {
		if !strings.Contains(string(data), key) {
			t.Errorf("agents.json has no %s:\n%s", key, data)
		}
	}
}

// S-1072: the reason of the stories the budget state holds carries Clear the
// hold on the provider it names, and one whose words name no step, such as
// that of an agent that runs elsewhere, carries no action.
func TestAHeldStorysReasonCarriesClearTheHold(t *testing.T) {
	lab := newAgentLab(t)
	lab.claudeStub()
	now := time.Now()
	lab.budgetClock(&now)
	lab.holdBudget(now.Add(time.Hour))
	away := lab.readyWith("Worked elsewhere", &manifest.Agent{Harness: harness.None})
	held := lab.readyWith("On claude", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(context.Background(), false)
	b, _ := lab.budget()
	lab.waitsAre(
		Wait{Why: away + "'s agent runs elsewhere (harness none): flai serve starts nothing for it", Stories: []string{away}},
		Wait{Why: budgetHeldWhy(b, now) + "; it holds " + held, Stories: []string{held}, Actions: []actions.Action{actions.ClearHold(harness.ClaudeCode)}},
	)
}

// S-1072: a reason over two stories lists both, and a later look that leaves
// nothing waiting clears waits and waiting together.
func TestAReasonOverTwoStoriesListsBothUntilNothingWaits(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limit(1)
	lab.hold()
	first := lab.ready("First")
	lab.l.look(ctx, false)
	waitFor(t, "the first story's agent runs", func() bool { return lab.run(first).live() })
	second, third := lab.ready("Second"), lab.ready("Third")
	lab.l.look(ctx, false)
	lab.waitsAre(Wait{Why: "the in-progress limit leaves no room for " + second + ", " + third, Stories: []string{second, third}})
	lab.limit(3)
	lab.l.look(ctx, false)
	waitFor(t, "the other two run", func() bool { return lab.run(second).live() && lab.run(third).live() })
	lab.waitsAre()
	for _, id := range []string{first, second, third} {
		lab.release(id)
	}
	waitFor(t, "all end", func() bool { return !lab.run(first).live() && !lab.run(second).live() && !lab.run(third).live() })
}

// S-0116, ADR-0043: someone attending holds nothing back. A fresh MCP cursor
// and a narrative written now do not keep a ready story from its agent while
// the in-progress limit has room.
func TestSomeoneAttendingHoldsNothingBack(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	lab.attend()
	a := lab.ready("A")
	// an agent at work on another story writes its narrative
	_ = os.WriteFile(filepath.Join(lab.root, "wip", "agents", "S-0009.md"), []byte("---\nstream: S-0009\ntitle: Other\nupdated: 2026-09-24T00:00:00Z\nagent: someone\n---\n\n# S-0009 Other\n"), 0o644)
	lab.l.look(ctx, false)
	waitFor(t, "A runs", func() bool { return lab.run(a).live() })
	if w := lab.state().Waiting; w != "" {
		t.Errorf("nothing waits: %q", w)
	}
	lab.release(a)
	waitFor(t, "A ends", func() bool { return !lab.run(a).live() })
}

func TestAnAgentThatOutlivedFlaiServeIsSettled(t *testing.T) {
	lab := newAgentLab(t)
	id := lab.ready("Left running")
	lab.move(id, workitem.InProgress)
	lab.move(id, workitem.Review)
	// a process that has gone, recorded as running by an earlier flai serve
	gone := exec.Command("true")
	_ = gone.Run()
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		s.put(&AgentRun{Story: id, Agent: "builder-" + id, PID: gone.Process.Pid, Started: time.Now().UTC().Format(time.RFC3339)})
	})
	lab.l.look(context.Background(), false)
	if r := lab.run(id); r.live() || r.Outcome != OutcomeWorked || r.Exit != nil {
		t.Fatalf("settled: %+v", r)
	}
	if lab.state().Running != nil || lab.state().Last.Story != id {
		t.Errorf("running and last: %+v", lab.state())
	}
}

// S-0112: flai host restarts flai serve on every upgrade, host restart, and
// crash. The first look after one starts what has had no agent since it
// entered ready, and nothing that has.
func TestARestartStartsWhatIsReadyAndNothingTwice(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	// tried: its agent ran and ended with the story still in ready
	tried := lab.ready("Tried")
	lab.l.look(ctx, false)
	waitFor(t, "the first agent ended", func() bool { r := lab.run(tried); return r != nil && r.Ended != "" })
	// running: its agent outlives the flai serve that started it
	lab.hold()
	running := lab.ready("Running")
	lab.l.look(ctx, false)
	waitFor(t, "the second agent runs", func() bool { return lab.run(running).live() })
	// missed: it entered ready while no flai serve ran
	missed := lab.ready("Missed")

	fresh := lab.launcher()
	fresh.look(ctx, false)
	fresh.look(ctx, false)
	waitFor(t, "the missed story's agent runs", func() bool { return lab.run(missed).live() })
	started := map[string]int{}
	for _, e := range lab.entries() {
		for _, id := range []string{tried, running, missed} {
			if strings.Contains(e.Detail, "for "+id) {
				started[id]++
			}
		}
	}
	if started[tried] != 1 || started[running] != 1 || started[missed] != 1 {
		t.Errorf("each story started once in all: %v, journal %+v", started, lab.entries())
	}
	if w := lab.state().Waiting; !strings.Contains(w, tried+" has had its agent since it entered ready") || strings.Contains(w, running) || strings.Contains(w, missed) {
		t.Errorf("waiting: %q", w)
	}
	lab.release(running)
	lab.release(missed)
	waitFor(t, "both end", func() bool { return !lab.run(running).live() && !lab.run(missed).live() })
}

func TestNothingIsStartedWhenItShouldNotBe(t *testing.T) {
	ctx := context.Background()
	t.Run("off, then on with nothing naming a harness", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Enabled = false
		a := lab.ready("A")
		lab.l.look(ctx, false)
		if st := lab.state(); !strings.Contains(st.Waiting, "the agent host action is off") || lab.said(a) != 1 {
			t.Errorf("off: %q, logged %d", st.Waiting, lab.said(a))
		}
		// on, with no command set and nothing naming a harness: it starts on
		// flai's built-in default, claude-code, rather than waiting (ADR-0261)
		lab.cfg.Enabled, lab.cfg.Command = true, nil
		lab.claudeStub()
		lab.l.look(ctx, false)
		waitFor(t, "its agent starts", func() bool { r := lab.run(a); return r != nil && r.Started != "" })
		if r := lab.run(a); r.Harness != harness.ClaudeCode {
			t.Errorf("run = %+v, want claude-code", r)
		}
		if st := lab.state(); strings.Contains(st.Waiting, "no harness") {
			t.Errorf("waiting: %q", st.Waiting)
		}
	})
	t.Run("the limit leaves no room", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.limit(1)
		busy := lab.ready("Busy")
		st, _ := lab.repo.Get(busy)
		if _, err := lab.repo.Transition(st, workitem.InProgress, "alex", "", lab.now); err != nil {
			t.Fatal(err)
		}
		lab.l.look(ctx, false)
		waiting := lab.ready("Waiting")
		lab.l.look(ctx, false)
		if st := lab.state(); st.Running != nil || st.Last != nil || !strings.Contains(st.Waiting, "limit leaves no room for "+waiting) || lab.said(waiting) != 1 {
			t.Errorf("over the limit: %+v", st)
		}
	})
	t.Run("a command that cannot start is reported and journalled", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Command = []string{filepath.Join(lab.outDir, "no-such-program"), "{story}"}
		id := lab.ready("A")
		lab.l.look(ctx, false)
		st := lab.state()
		if st.Running != nil || st.Last == nil || st.Last.Story != id || st.Last.Error == "" || st.Last.Outcome != OutcomeFailed {
			t.Fatalf("state: %+v", st)
		}
		j := lab.entries()
		if len(j) != 1 || j[0].Outcome != "failed" || !strings.Contains(j[0].Detail, "could not be started") {
			t.Errorf("journal: %+v", j)
		}
	})
}

// I-0300, S-0589: a story already in ready when the agent action is turned on
// gets its agent at the next look, with no Start agent and no move back to
// ready, since the launcher reads the action at every look (ADR-0041). In
// I-0300's instance it waited because its project's default agent named no
// harness and no command was set; once something can start it, it starts.
func TestAStoryAlreadyReadyGetsItsAgentOnceTheActionIsOnAndSomethingStartsIt(t *testing.T) {
	ctx := context.Background()
	startedFor := func(lab *agentLab, id string) int {
		n := 0
		for _, e := range lab.entries() {
			if strings.Contains(e.Detail, "for "+id+" ") {
				n++
			}
		}
		return n
	}
	t.Run("ready while the action was off", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Enabled = false
		id := lab.ready("Waited")
		lab.l.look(ctx, false)
		if st := lab.state(); st.Stories[id] != nil || !strings.Contains(st.Waiting, "the agent host action is off") {
			t.Fatalf("off: %+v", st)
		}
		lab.cfg.Enabled = true
		lab.l.look(ctx, false)
		waitFor(t, "its agent starts", func() bool { r := lab.run(id); return r != nil && r.Started != "" })
		lab.l.look(ctx, false)
		if n := startedFor(lab, id); n != 1 {
			t.Errorf("started %d times, want once: %+v", n, lab.entries())
		}
	})
	t.Run("on, with nothing naming a harness and no command, on the built-in default", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Enabled, lab.cfg.Command = false, nil
		lab.claudeStub()
		id := lab.ready("Imported")
		lab.l.look(ctx, false)
		if st := lab.state(); !strings.Contains(st.Waiting, "the agent host action is off") {
			t.Fatalf("off: %q", st.Waiting)
		}
		// the operator turns the action on: the story names no harness, as the
		// project's default agent named none, and no command is set, so it
		// starts on flai's built-in default (ADR-0261); it stays in ready
		lab.cfg.Enabled = true
		lab.l.look(ctx, false)
		waitFor(t, "its agent starts", func() bool { r := lab.run(id); return r != nil && r.Started != "" })
		if r := lab.run(id); r.Harness != harness.ClaudeCode {
			t.Errorf("run = %+v, want claude-code", r)
		}
		lab.l.look(ctx, false)
		if n := startedFor(lab, id); n != 1 {
			t.Errorf("started %d times, want once: %+v", n, lab.entries())
		}
		if it, _ := lab.repo.Get(id); len(it.Transitions) != 1 {
			t.Errorf("the story moved: %+v", it.Transitions)
		}
	})
}

// S-0104: what each story's agent is doing, as the board's dots show it.
func TestWhatEachStorysAgentIsDoing(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limit(3)
	lab.hold()
	asks, blocked, fails := lab.ready("Asks"), lab.ready("Blocked"), lab.ready("Fails")
	lab.l.look(ctx, false)
	waitFor(t, "three run", func() bool { return lab.run(asks).live() && lab.run(blocked).live() && lab.run(fails).live() })
	act := func() map[string]StoryActivity { return Activity(context.Background(), lab.root, lab.state(), false) }
	for _, id := range []string{asks, blocked, fails} {
		if a := act()[id]; a.State != ActivityWorking || a.Run.Story != id {
			t.Fatalf("%s at work: %+v", id, a)
		}
	}
	// the agent asks the designer: it waits for the answer
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: asks, Author: "builder-" + asks, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if a := act()[asks]; a.State != ActivityWaiting || a.Thread != th.ID || !strings.Contains(a.Why, "Which port?") {
		t.Fatalf("asked: %+v", a)
	}
	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	if a := act()[asks]; a.State != ActivityWorking {
		t.Fatalf("answered: %+v", a)
	}
	// a blocked story's agent is waiting too
	st, _ := lab.repo.Get(blocked)
	if err := workitem.BlockItem(st, "the API key", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(st); err != nil {
		t.Fatal(err)
	}
	if a := act()[blocked]; a.State != ActivityWaiting || a.Why != "blocked: the API key" {
		t.Fatalf("blocked: %+v", a)
	}
	// one that ends with its story still in ready has failed; one that reached review has worked
	lab.release(fails)
	lab.move(asks, workitem.InProgress)
	lab.move(asks, workitem.Review)
	lab.release(asks)
	waitFor(t, "both end", func() bool { return !lab.run(fails).live() && !lab.run(asks).live() })
	if a := act()[fails]; a.State != ActivityFailed || !strings.Contains(a.Why, "in ready") {
		t.Errorf("failed: %+v", a)
	}
	if a := act()[asks]; a.State != ActivityWorked {
		t.Errorf("worked: %+v", a)
	}
	lab.release(blocked)
	waitFor(t, "the last ends", func() bool { return !lab.run(blocked).live() })
}

// S-0104: an agent that ends with a question of its own open on its story is
// waiting, not failed, and is started again, as itself, once it is answered.
func TestAnAgentThatEndedAskingIsStartedAgainWhenAnswered(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	id := lab.ready("Asks and ends")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: first.Agent, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	r := lab.run(id)
	if r.Outcome != OutcomeAsked || r.Thread != th.ID || !strings.Contains(r.Why, "waiting for an answer to "+th.ID) {
		t.Fatalf("asked: %+v", r)
	}
	if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.State != ActivityWaiting || a.Thread != th.ID {
		t.Fatalf("activity: %+v", a)
	}
	// nothing is started again while the question is open
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	lab.l.look(ctx, false)
	if lab.run(id).live() {
		t.Fatal("started again before the answer")
	}
	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again", func() bool { return lab.run(id).live() })
	again := lab.run(id)
	if again.Agent != first.Agent || again.Session != first.Session || again.Answered != th.ID {
		t.Errorf("the same agent, in its session, for the answer: %+v, first %+v", again, first)
	}
	lab.release(id)
	waitFor(t, "it ends again", func() bool { return !lab.run(id).live() })
	got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
	if !strings.Contains(string(got), "answered: "+th.ID) {
		t.Errorf("the command was told what was answered:\n%s", got)
	}
	// this time it ended with no question open and its story in progress: failed
	if r := lab.run(id); r.Outcome != OutcomeFailed {
		t.Errorf("after the answer: %+v", r)
	}
	if j := lab.entries(); len(j) != 2 || !strings.Contains(j[1].Detail, "again for "+id) {
		t.Errorf("journal: %+v", j)
	}
}

// S-0182: an agent that ended asking is started again on the answer only
// while its story is open. Sent back to ready meanwhile, the story waits for
// the answer and then for its hold, as any ready story does, and its agent
// is started again in its session once nothing holds it.
func TestAnAnsweredAgentWhoseStoryIsBackInReadyWaitsForItsHold(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limit(3)
	lab.hold()
	id := lab.readyTouching("Asks and goes back", "flai/cmd")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: first.Agent, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	lab.release(id)
	waitFor(t, "it ends asking", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeAsked })
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))

	// the designer sends it back to ready, and another story claims a file in its folder
	st, _ := lab.repo.Get(id)
	if _, err := lab.repo.Transition(st, workitem.Ready, "alex", "not yet", lab.now); err != nil {
		t.Fatal(err)
	}
	other := lab.backlog("Other", nil, "flai/cmd/prime.go")
	lab.toReady(other)
	lab.move(other, workitem.InProgress)
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || !strings.Contains(lab.state().Waiting, id+"'s agent is waiting for an answer to "+th.ID) {
		t.Fatalf("before the answer: %+v, waiting %q", r, lab.state().Waiting)
	}

	// answered while held: nothing starts, and the board says what holds it
	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	why := "held (overlap): touches flai/cmd, which holds flai/cmd/prime.go that " + other + " (in progress) touches"
	if r := lab.run(id); r.live() || !strings.Contains(lab.state().Waiting, id+" "+why) {
		t.Fatalf("started past its hold: %+v, waiting %q", r, lab.state().Waiting)
	}
	if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.Hold == nil || !strings.HasPrefix(a.Why, why) {
		t.Errorf("activity: %+v", a)
	}

	// the other story is cancelled: started again, in its session, for the answer
	o, _ := lab.repo.Get(other)
	if _, err := lab.repo.Transition(o, workitem.Cancelled, "alex", "not now", lab.now); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again", func() bool { return lab.run(id).live() })
	if again := lab.run(id); again.Agent != first.Agent || again.Session != first.Session || again.Answered != th.ID {
		t.Errorf("the same agent, in its session, for the answer: %+v, first %+v", again, first)
	}
	lab.release(id)
	waitFor(t, "it ends again", func() bool { return !lab.run(id).live() })
}

// S-0182: an answered agent whose story went back to backlog is not started.
func TestAnAnsweredAgentWhoseStoryIsInBacklogIsNotStarted(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	id := lab.ready("Asks and is shelved")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: first.Agent, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	lab.release(id)
	waitFor(t, "it ends asking", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeAsked })
	st, _ := lab.repo.Get(id)
	if _, err := lab.repo.Transition(st, workitem.Backlog, "alex", "later", lab.now); err != nil {
		t.Fatal(err)
	}
	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.Answered != "" {
		t.Fatalf("started for a story in backlog: %+v", r)
	}
}

// inProgress makes a story in progress that no agent here works, for a
// story's agent to converse with.
func (lab *agentLab) inProgress(title string) string {
	lab.t.Helper()
	id := lab.backlog(title, nil)
	lab.toReady(id)
	lab.move(id, workitem.InProgress)
	return id
}

// endedAgo makes story's newest run, which has ended, read as one that
// started and ended d earlier than it did.
func (lab *agentLab) endedAgo(story string, d time.Duration) {
	lab.t.Helper()
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		r := *s.Stories[story]
		for _, at := range []*string{&r.Started, &r.Ended} {
			t, err := time.Parse(time.RFC3339, *at)
			if err != nil {
				lab.t.Fatal(err)
			}
			*at = t.Add(-d).Format(time.RFC3339)
		}
		s.put(&r)
	})
}

// S-0335: an agent that ends waiting on another story's agent's reply ended
// asking, and says it waits on that story rather than on the operator, while
// it runs and once it has ended. Its story sent back to ready waits for the
// reply, and once the other story's agent replies its agent is started again,
// as itself, in its session, for the conversation.
func TestAnAgentThatEndedOnAConversationIsStartedAgainOnTheReply(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	other := lab.inProgress("Other")
	id := lab.ready("Messages and ends")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	c, err := messages.Send(lab.repo, messages.SendOptions{From: id, To: other, Author: first.Agent, Text: "Which port do you bind?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	waits := other + "'s agent to reply on " + c.ID + ": " + c.Title
	if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.State != ActivityWaiting || a.Thread != "" || !slices.Equal(a.WaitsOn, []string{other}) ||
		!slices.Equal(a.Conversations, []string{c.ID}) || a.Why != "waiting for "+waits {
		t.Fatalf("running, it waits on the other story's agent: %+v", a)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	r := lab.run(id)
	if r.Outcome != OutcomeAsked || r.Thread != "" || !slices.Equal(r.Conversations, []string{c.ID}) || !slices.Equal(r.WaitsOn, []string{other}) || r.Why != "waiting for "+waits {
		t.Fatalf("asked: %+v", r)
	}
	if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.State != ActivityWaiting || a.Thread != "" || !slices.Equal(a.WaitsOn, []string{other}) ||
		!slices.Equal(a.Conversations, []string{c.ID}) || a.Why != r.Why {
		t.Fatalf("ended, it waits on the other story's agent: %+v", a)
	}

	// sent back to ready, it waits for the reply, and the board says so
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	st, _ := lab.repo.Get(id)
	if _, err := lab.repo.Transition(st, workitem.Ready, "alex", "not yet", lab.now); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || !strings.Contains(lab.state().Waiting, id+"'s agent is waiting for "+other+"'s agent to reply on "+c.ID) {
		t.Fatalf("before the reply: %+v, waiting %q", r, lab.state().Waiting)
	}

	if _, err := messages.Reply(lab.repo, c.ID, other, "builder-"+other, "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again", func() bool { return lab.run(id).live() })
	if again := lab.run(id); again.Agent != first.Agent || again.Session != first.Session || again.Answered != c.ID {
		t.Errorf("the same agent, in its session, for the reply: %+v, first %+v", again, first)
	}
	lab.release(id)
	waitFor(t, "it ends again", func() bool { return !lab.run(id).live() })
	got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
	if !strings.Contains(string(got), "answered: "+c.ID) {
		t.Errorf("the command was told what was answered:\n%s", got)
	}
	if j := lab.entries(); len(j) != 2 || !strings.Contains(j[1].Detail, "again for "+id+" as "+first.Agent+", a message on "+c.ID) {
		t.Errorf("journal: %+v", j)
	}
}

// S-0335: an agent that ended asking the operator and waiting on another
// story's agent records both. A new message to its story starts it again, in
// its session, while the question to the operator is still open, and the
// message it was started for does not start it again when it ends once more.
func TestAnAgentThatEndedAskingIsStartedAgainOnANewMessageToItsStory(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	other := lab.inProgress("Other")
	id := lab.ready("Asks both and ends")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: first.Agent, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	c, err := messages.Send(lab.repo, messages.SendOptions{From: id, To: other, Author: first.Agent, Text: "Do you change flai/cmd?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	both := "waiting for an answer to " + th.ID + ": " + th.Title + "; and for " + other + "'s agent to reply on " + c.ID + ": " + c.Title
	if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.State != ActivityWaiting || a.Thread != th.ID || !slices.Equal(a.WaitsOn, []string{other}) || a.Why != both {
		t.Fatalf("running, the operator's question is its thread, and the other story is named too: %+v", a)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	if r := lab.run(id); r.Outcome != OutcomeAsked || r.Thread != th.ID || !slices.Equal(r.Conversations, []string{c.ID}) || !slices.Equal(r.WaitsOn, []string{other}) || r.Why != both {
		t.Fatalf("asked on both: %+v", r)
	}
	if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.State != ActivityWaiting || a.Thread != th.ID || !slices.Equal(a.WaitsOn, []string{other}) {
		t.Fatalf("ended: %+v", a)
	}
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	lab.l.look(ctx, false)
	if lab.run(id).live() {
		t.Fatal("started again before an answer, a reply, or a message")
	}

	// a minute on, the other story's agent writes to it about something else
	lab.endedAgo(id, time.Minute)
	c2, err := messages.Send(lab.repo, messages.SendOptions{From: other, To: id, Author: "builder-" + other, Text: "I am renaming flai/cmd/prime.go.", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again", func() bool { return lab.run(id).live() })
	if again := lab.run(id); again.Agent != first.Agent || again.Session != first.Session || again.Answered != c2.ID {
		t.Errorf("the same agent, in its session, for the message: %+v, first %+v", again, first)
	}
	if open, _ := threads.Get(lab.repo, th.ID); !awaitsAnswer(lab.repo, open, first.Agent) {
		t.Errorf("the question to the operator was answered: %+v", open)
	}

	// it ends with its question still open, and the message it read starts nothing
	lab.release(id)
	waitFor(t, "it ends again", func() bool { return !lab.run(id).live() })
	if r := lab.run(id); r.Outcome != OutcomeAsked || r.Thread != th.ID || !slices.Equal(r.Conversations, []string{c.ID}) {
		t.Fatalf("asked again: %+v", r)
	}
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || len(lab.entries()) != 2 {
		t.Fatalf("started again for the message it was started for: %+v, journal %+v", r, lab.entries())
	}
}

// S-0335, I-0095: a reply that comes before the end of a run is judged, after
// the run started, leaves its agent with a message unanswered: it ended
// asking on that conversation, which answers it at once, and the next look
// starts it again in its session. A message that came before the run started
// is no such reply.
func TestAReplyBeforeTheEndIsJudgedStartsTheAgentAgain(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	other, id := lab.inProgress("Other"), lab.inProgress("Messages")
	agent := "builder-" + id
	started := time.Now().UTC().Add(-time.Minute)
	c, err := messages.Send(lab.repo, messages.SendOptions{From: id, To: other, Author: agent, Text: "Which port do you bind?", Now: started.Add(10 * time.Second)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := messages.Reply(lab.repo, c.ID, other, "builder-"+other, "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	later := AgentRun{Story: id, Agent: agent, Started: time.Now().UTC().Add(time.Minute).Format(time.RFC3339)}
	if judgeRun(lab.root, &later, new(int)); later.Outcome != OutcomeFailed || len(later.Conversations) != 0 {
		t.Errorf("a run started after the reply: %+v", later)
	}

	run := AgentRun{Story: id, Agent: agent, Started: started.Format(time.RFC3339), Ended: time.Now().UTC().Format(time.RFC3339), Session: "earlier"}
	judgeRun(lab.root, &run, new(int))
	if run.Outcome != OutcomeAsked || run.Thread != "" || !slices.Equal(run.Conversations, []string{c.ID}) || len(run.WaitsOn) != 0 ||
		run.Why != "ended with a message from "+other+"'s agent on "+c.ID+" unanswered: "+c.Title {
		t.Fatalf("judged: %+v", run)
	}
	if got := answered(lab.repo, &run); got != c.ID {
		t.Errorf("answered at once by %q", got)
	}
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.put(&run) })
	if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.State != ActivityWaiting || len(a.WaitsOn) != 0 || !slices.Equal(a.Conversations, []string{c.ID}) {
		t.Errorf("activity: %+v", a)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again", func() bool { r := lab.run(id); return r.Answered == c.ID })
	if again := lab.run(id); again.Agent != agent || again.Session != "earlier" {
		t.Errorf("the same agent, in its session: %+v", again)
	}
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// S-0317, I-0095: an answer to the question an agent ended waiting on that
// comes before the end of its run is judged leaves no question open: the run
// ended asking on that thread, which answers it at once, and the next look
// starts it again in its session. A question asked before the run started
// is no such question, and the run started again for its answer, writing on
// it no more, ends failed rather than asking on it once more.
func TestAnAnswerBeforeTheEndIsJudgedStartsTheAgentAgain(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	id := lab.inProgress("Asks")
	agent := "builder-" + id
	started := time.Now().UTC().Add(-time.Minute)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: agent, Text: "Eight or nine?", Now: started.Add(10 * time.Second)})
	if err != nil {
		t.Fatal(err)
	}
	ended := time.Now().UTC()
	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", ended); err != nil {
		t.Fatal(err)
	}
	later := AgentRun{Story: id, Agent: agent, Started: ended.Add(time.Minute).Format(time.RFC3339)}
	if judgeRun(lab.root, &later, new(int)); later.Outcome != OutcomeFailed || later.Thread != "" {
		t.Errorf("a run started after the question: %+v", later)
	}

	run := AgentRun{Story: id, Agent: agent, Started: started.Format(time.RFC3339), Ended: ended.Format(time.RFC3339), Session: "earlier"}
	judgeRun(lab.root, &run, new(int))
	if run.Outcome != OutcomeAsked || run.Thread != th.ID || len(run.Conversations) != 0 ||
		run.Why != "ended asking on "+th.ID+", answered before the end was judged: "+th.Title {
		t.Fatalf("judged: %+v", run)
	}
	if got := answered(lab.repo, &run); got != th.ID {
		t.Errorf("answered at once by %q", got)
	}
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.put(&run) })
	if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.State != ActivityWaiting || a.Thread != th.ID {
		t.Errorf("activity: %+v", a)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again", func() bool { r := lab.run(id); return r.Answered == th.ID })
	if again := lab.run(id); again.Agent != agent || again.Session != "earlier" {
		t.Errorf("the same agent, in its session: %+v", again)
	}
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	if r := lab.run(id); r.Outcome != OutcomeFailed || r.Thread != "" {
		t.Errorf("asked again on the answer it was started for: %+v", r)
	}
}

// S-0317, I-0095: which thread on its story answers the question a run's
// agent wrote after the second the run started.
func TestAskedAnswered(t *testing.T) {
	lab := newAgentLab(t)
	id, other := lab.inProgress("Asks"), lab.inProgress("Other")
	agent := "builder-" + id
	started := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	run := AgentRun{Story: id, Agent: agent, Started: started.Format(time.RFC3339)}
	ask := func(on string, at time.Time) *threads.Thread {
		t.Helper()
		th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: on, Author: agent, Text: "Eight or nine?", Now: at})
		if err != nil {
			t.Fatal(err)
		}
		return th
	}
	check := func(what string, want *threads.Thread) {
		t.Helper()
		got := askedAnswered(lab.repo, &run)
		if want == nil && got != nil || want != nil && (got == nil || got.ID != want.ID) {
			t.Errorf("%s: answered by %+v, want %+v", what, got, want)
		}
	}
	during, then := started.Add(time.Second), started.Add(time.Minute)

	// in the second the run started, the last run's question, maybe
	before := ask(id, started)
	if _, err := threads.Reply(lab.repo, before.ID, "alex", "Nine.", then); err != nil {
		t.Fatal(err)
	}
	elsewhere := ask(other, during)
	if _, err := threads.Reply(lab.repo, elsewhere.ID, "alex", "Nine.", then); err != nil {
		t.Fatal(err)
	}
	unanswered := ask(id, during)
	recommended := ask(id, during)
	if _, err := threads.ReplyWith(lab.repo, recommended.ID, "planner", "Nine.", then, threads.Marks{Recommendation: true}); err != nil {
		t.Fatal(err)
	}
	selfResolved := ask(id, during)
	if _, err := threads.Resolve(lab.repo, selfResolved.ID, agent, "found it", then); err != nil {
		t.Fatal(err)
	}
	check("asked as the run started, on another story, unanswered, recommended, or resolved by itself", nil)

	if _, err := threads.Confirm(lab.repo, recommended.ID, "alex", then); err != nil {
		t.Fatal(err)
	}
	check("a recommendation confirmed", recommended)
	if _, err := threads.Resolve(lab.repo, recommended.ID, agent, "done", then); err != nil {
		t.Fatal(err)
	}

	if _, err := threads.Resolve(lab.repo, unanswered.ID, "alex", "use nine", then); err != nil {
		t.Fatal(err)
	}
	check("resolved by the operator", unanswered)
}

// S-0335: a message written in the second a run ended, after it was judged,
// is new to it; one its story answered in that second, or one from before,
// is not.
func TestAMessageInTheSecondARunEndedIsNew(t *testing.T) {
	lab := newAgentLab(t)
	other, id := lab.inProgress("Other"), lab.inProgress("Asks")
	ended := time.Now().UTC().Truncate(time.Second)
	run := AgentRun{Story: id, Agent: "builder-" + id, Started: ended.Add(-time.Hour).Format(time.RFC3339), Ended: ended.Format(time.RFC3339), Outcome: OutcomeAsked, Thread: "TH-0001"}
	before, err := messages.Send(lab.repo, messages.SendOptions{From: other, To: id, Author: "builder-" + other, Text: "Before.", Now: ended.Add(-time.Second)})
	if err != nil {
		t.Fatal(err)
	}
	answeredThen, err := messages.Send(lab.repo, messages.SendOptions{From: other, To: id, Author: "builder-" + other, Text: "Answered then.", Now: ended})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := messages.Reply(lab.repo, answeredThen.ID, id, run.Agent, "Noted.", ended); err != nil {
		t.Fatal(err)
	}
	if got := messaged(lab.repo, &run, true, nil); got != "" {
		t.Fatalf("%s and %s are not new to it, yet %q is", before.ID, answeredThen.ID, got)
	}
	then, err := messages.Send(lab.repo, messages.SendOptions{From: other, To: id, Author: "builder-" + other, Text: "Then.", Now: ended})
	if err != nil {
		t.Fatal(err)
	}
	if got := answered(lab.repo, &run); got != then.ID {
		t.Errorf("answered by %q, not %s", got, then.ID)
	}
}

// settled writes story's settled reply on conversation id, by its agent.
func (lab *agentLab) settled(id, story, text string) {
	lab.t.Helper()
	if _, err := messages.ReplyWith(lab.repo, id, story, "builder-"+story, text, time.Now(), messages.Marks{Settled: true}); err != nil {
		lab.t.Fatal(err)
	}
}

// asksOn opens a question by story's agent on story, as its run ended
// asking, and records it on the run.
func (lab *agentLab) asksOn(story string, at time.Time) *threads.Thread {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: story, Author: "builder-" + story, Text: "Eight or nine?", Now: at})
	if err != nil {
		lab.t.Fatal(err)
	}
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.Stories[story].Thread = th.ID })
	return th
}

// S-0372, I-0125: a settled reply to a story whose agent ended waiting on the
// operator's answer does not start it again, as the agreement on MS-0109
// started S-0380's; a message that awaits its reply still does.
func TestASettledReplyDoesNotStartAnAgentThatEndedForAThread(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	other := lab.inProgress("Other")
	id := lab.putEnded("Waits on the operator", AgentRun{Outcome: OutcomeAsked})
	before := time.Now().Add(-2 * time.Minute)
	lab.asksOn(id, before)
	c, err := messages.Send(lab.repo, messages.SendOptions{From: other, To: id, Author: "builder-" + other, Text: "I take docs/, you take flai/.", Now: before})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := messages.ReplyWith(lab.repo, c.ID, id, "builder-"+id, "Agreed; nothing to change.", before, messages.Marks{Settled: true}); err != nil {
		t.Fatal(err)
	}
	lab.endedAgo(id, time.Minute)

	lab.settled(c.ID, other, "Agreed.")
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.Session != "earlier" || len(lab.entries()) != 0 {
		t.Fatalf("started again for a settled reply: %+v, journal %+v", r, lab.entries())
	}

	if _, err := messages.Reply(lab.repo, c.ID, other, "builder-"+other, "One more: I renamed docs/ports.md.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again for the message", func() bool { return lab.run(id).Answered == c.ID })
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// S-0372, I-0125: an agent that ended waiting on another story's agent's
// reply is started again once when that reply comes settled, and not again
// when it answers settled in turn; nor is the other story's agent, which
// ended waiting on the operator, started for that answer. A run that ends
// with only settled conversations is not asked on them.
func TestASettledReplyStartsTheAgentWaitingOnItOnce(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	other := lab.putEnded("Other", AgentRun{Outcome: OutcomeAsked})
	// I-0158: as when the clock's second turns before the next run is put
	lab.endedAgo(other, time.Second)
	lab.asksOn(other, time.Now())
	id := lab.putEnded("Messages and waits", AgentRun{Outcome: OutcomeAsked})
	// its message comes before the other's run started, so that it is never
	// new to the other's agent, however the seconds fall (I-0158)
	lab.endedAgo(id, time.Minute)
	run := lab.run(id)
	started, _ := time.Parse(time.RFC3339, run.Started)
	th := lab.asksOn(id, started)
	c, err := messages.Send(lab.repo, messages.SendOptions{From: id, To: other, Author: run.Agent, Text: "Do you change flai/cmd?", Now: started})
	if err != nil {
		t.Fatal(err)
	}
	if judgeRun(lab.root, run, new(int)); run.Outcome != OutcomeAsked || run.Thread != th.ID || !slices.Equal(run.Conversations, []string{c.ID}) {
		t.Fatalf("asked on both: %+v", run)
	}
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.put(run) })
	lab.l.look(ctx, false)
	if len(lab.entries()) != 0 {
		t.Fatalf("started before the reply: %+v", lab.entries())
	}

	lab.settled(c.ID, other, "No; nothing to change.")
	lab.l.look(ctx, false)
	waitFor(t, "it runs again for the settled reply", func() bool { return lab.run(id).Answered == c.ID })
	if again := lab.run(id); again.Session != "earlier" {
		t.Errorf("the same session: %+v", again)
	}
	lab.settled(c.ID, id, "Settled; no reply is needed.")
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	if r := lab.run(id); r.Outcome != OutcomeAsked || r.Thread != th.ID || len(r.Conversations) != 0 {
		t.Fatalf("asked on the settled conversation: %+v", r)
	}
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	lab.l.look(ctx, false)
	if r, o := lab.run(id), lab.run(other); r.live() || o.live() || len(lab.entries()) != 1 {
		t.Fatalf("started again for a settled answer: %+v, %+v, journal %+v", r, o, lab.entries())
	}

	// with no question of its own open, it ends neither asking nor waiting
	alone := AgentRun{Story: id, Agent: "someone-else", Started: started.Format(time.RFC3339)}
	if judgeRun(lab.root, &alone, new(int)); alone.Outcome != OutcomeFailed || len(alone.Conversations) != 0 {
		t.Errorf("judged on a settled conversation: %+v", alone)
	}
}

// notice writes from's task-done notice to story to, by from's agent, at at,
// as flai task done does (ADR-0252).
func (lab *agentLab) notice(from, to, text string, at time.Time) *messages.Conversation {
	lab.t.Helper()
	c, err := messages.Notify(lab.repo, messages.SendOptions{From: from, To: to, Author: "builder-" + from, Text: text, Now: at, Notice: true})
	if err != nil {
		lab.t.Fatal(err)
	}
	return c
}

// S-0545, I-0232: a task-done notice to a story whose agent ended asking the
// operator does not start it again, as MS-0323 and MS-0315 started S-0510's
// agent on 2026-11-02 while TH-0814 was open; nor does a second. The answer
// to its question starts it once, for the thread, with the notices still
// awaiting its reply (ADR-0252).
func TestATaskDoneNoticeDoesNotStartAnAgentThatEndedForAThread(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	other := lab.inProgress("Other")
	id := lab.putEnded("Waits on the operator", AgentRun{Outcome: OutcomeAsked})
	th := lab.asksOn(id, time.Now().Add(-2*time.Minute))
	lab.endedAgo(id, time.Minute)

	now := time.Now()
	c := lab.notice(other, id, "T-0001 of "+other+" changed paths "+id+"'s claim covers.", now)
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.Session != "earlier" || len(lab.entries()) != 0 {
		t.Fatalf("started again for a notice: %+v, journal %+v", r, lab.entries())
	}
	lab.notice(other, id, "T-0002 of "+other+" changed paths "+id+"'s claim covers.", now.Add(time.Second))
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || len(lab.entries()) != 0 {
		t.Fatalf("started again for a second notice: %+v, journal %+v", r, lab.entries())
	}

	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again for the answer", func() bool { return lab.run(id).Answered == th.ID })
	if again := lab.run(id); again.Session != "earlier" || len(lab.entries()) != 1 {
		t.Errorf("started once, in its session: %+v, journal %+v", again, lab.entries())
	}
	if got, err := messages.Get(lab.repo, c.ID); err != nil || !owesReply(got, id) {
		t.Errorf("the notices no longer await its reply: %v", err)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// S-0545: what answers a run that ended asking, given what the other story
// wrote after it ended, while its question to the operator is unanswered or
// with none: notices alone answer nothing while it asks, on a new
// conversation or on one it ended waiting on; anything else answers as
// before (ADR-0252).
func TestOnlyNoticesDoNotAnswerARunAskingTheOperator(t *testing.T) {
	cases := []struct {
		name string
		// waited sends the run's message to the other story before the end,
		// so the run ended waiting on that conversation
		waited, noThread, answer bool
		// after are what the other story writes after the end, in order:
		// true a notice, false a plain message
		after []bool
		want  string // "thread", "conversation", or ""
	}{
		{name: "a notice alone", after: []bool{true}},
		{name: "two notices", after: []bool{true, true}},
		{name: "a plain message", after: []bool{false}, want: "conversation"},
		{name: "a notice, then a plain message", after: []bool{true, false}, want: "conversation"},
		{name: "a notice on the conversation it waited on", waited: true, after: []bool{true}},
		{name: "a notice on the conversation it waited on, with no thread", waited: true, noThread: true, after: []bool{true}, want: "conversation"},
		{name: "a notice with no thread", noThread: true, after: []bool{true}, want: "conversation"},
		{name: "a notice, with its question answered", after: []bool{true}, answer: true, want: "thread"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lab := newAgentLab(t)
			other, id := lab.inProgress("Other"), lab.inProgress("Asks")
			agent := "builder-" + id
			ended := time.Now().UTC().Truncate(time.Second).Add(-time.Minute)
			run := AgentRun{Story: id, Agent: agent, Started: ended.Add(-time.Hour).Format(time.RFC3339), Ended: ended.Format(time.RFC3339), Outcome: OutcomeAsked}
			th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: agent, Text: "Eight or nine?", Now: ended.Add(-time.Minute)})
			if err != nil {
				t.Fatal(err)
			}
			if !tc.noThread {
				run.Thread = th.ID
			}
			if tc.waited {
				c, err := messages.Send(lab.repo, messages.SendOptions{From: id, To: other, Author: agent, Text: "Do you change flai/cmd?", Now: ended.Add(-10 * time.Second)})
				if err != nil {
					t.Fatal(err)
				}
				run.Conversations = []string{c.ID}
			}
			var conv string
			for i, notice := range tc.after {
				at := ended.Add(time.Duration(10*(i+1)) * time.Second)
				if notice {
					conv = lab.notice(other, id, fmt.Sprintf("T-%04d of %s changed paths %s's claim covers.", i+1, other, id), at).ID
					continue
				}
				c, err := messages.Notify(lab.repo, messages.SendOptions{From: other, To: id, Author: "builder-" + other, Text: "Which file do you change?", Now: at})
				if err != nil {
					t.Fatal(err)
				}
				conv = c.ID
			}
			if tc.answer {
				if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", ended.Add(time.Minute)); err != nil {
					t.Fatal(err)
				}
			}
			want := map[string]string{"thread": th.ID, "conversation": conv}[tc.want]
			if got := answered(lab.repo, &run); got != want {
				t.Errorf("answered by %q, want %q", got, want)
			}
		})
	}
}

// i0452Lab is I-0452's project: other, a story in progress whose agent asked
// the operator on a thread and owes no reply yet, and id, a story in progress
// whose run started an hour ago, before what each case writes; run is that
// run, not yet judged.
func i0452Lab(t *testing.T) (lab *agentLab, other, id string, run AgentRun) {
	t.Helper()
	lab = newAgentLab(t)
	other, id = lab.inProgress("Asked the operator"), lab.inProgress("Sent a notice")
	if _, err := threads.New(lab.repo, threads.NewOptions{Title: "Which store?", On: other, Author: "builder-" + other, Text: "SQL or files?", Now: time.Now().Add(-2 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	run = AgentRun{Story: id, Agent: "builder-" + id, Started: time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)}
	return lab, other, id, run
}

// I-0452, ADR-0347: how a story's agent's run is judged by its exit and what
// is open on its story. Its own task-done notice to a story that has not
// replied, as S-0096's MS-0182 to S-0094, makes it wait on nothing, whatever
// the exit; a non-zero exit with no question of its own open is failed, its
// conversations and the messages to it unanswered notwithstanding; a question
// of its own still makes it asked, and so do conversations on an exit 0 or
// one nobody saw.
func TestACrashOrAStorysOwnNoticeIsNoQuestion(t *testing.T) {
	for _, c := range []struct {
		name string
		exit *int
		// message is id's plain message to other, notice its task-done
		// notice to other, after the message on the same conversation when
		// both are; toIt is other's message to id; question is id's own
		// question to the operator on a thread: each open, with no reply
		message, notice, toIt, question bool
		want                            string
		code                            string // what a failed run's why says of the exit
	}{
		{name: "its notice, exit 0", exit: new(int), notice: true, want: OutcomeFailed, code: "exit 0"},
		{name: "its notice, exit 1", exit: exitOf(1), notice: true, want: OutcomeFailed, code: "exit 1"},
		{name: "its notice, an exit nobody saw", notice: true, want: OutcomeFailed, code: "an exit code nobody saw"},
		{name: "its message, exit 1", exit: exitOf(1), message: true, want: OutcomeFailed, code: "exit 1"},
		{name: "its message, exit 0", exit: new(int), message: true, want: OutcomeAsked},
		{name: "its message, an exit nobody saw", message: true, want: OutcomeAsked},
		{name: "its message behind its notice, exit 0", exit: new(int), message: true, notice: true, want: OutcomeAsked},
		{name: "a message to it unanswered, exit 1", exit: exitOf(1), toIt: true, want: OutcomeFailed, code: "exit 1"},
		{name: "its question and its message, exit 1", exit: exitOf(1), message: true, question: true, want: OutcomeAsked},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab, other, id, run := i0452Lab(t)
			at := time.Now().Add(-10 * time.Minute)
			var convs, waitsOn []string
			if c.message {
				m, err := messages.Send(lab.repo, messages.SendOptions{From: id, To: other, Author: run.Agent, Text: "Do you change flai/cmd?", Now: at})
				if err != nil {
					t.Fatal(err)
				}
				convs, waitsOn = []string{m.ID}, []string{other}
			}
			if c.notice {
				lab.notice(id, other, "T-0001 of "+id+" changed paths "+other+"'s claim covers.", at.Add(time.Minute))
			}
			if c.toIt {
				if _, err := messages.Send(lab.repo, messages.SendOptions{From: other, To: id, Author: "builder-" + other, Text: "Which file do you change?", Now: at}); err != nil {
					t.Fatal(err)
				}
			}
			var thread string
			if c.question {
				th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: run.Agent, Text: "Eight or nine?", Now: at})
				if err != nil {
					t.Fatal(err)
				}
				thread = th.ID
			}
			judgeIn(lab.repo, nil, &run, c.exit)
			if run.Outcome != c.want {
				t.Fatalf("judged %s (%s), want %s", run.Outcome, run.Why, c.want)
			}
			if c.want == OutcomeFailed {
				if want := "ended (" + c.code + ") with " + id + " in in-progress"; run.Why != want || run.Thread != "" || len(run.Conversations) != 0 || len(run.WaitsOn) != 0 {
					t.Errorf("failed: %+v, want why %q and nothing waited on", run, want)
				}
				return
			}
			if run.Thread != thread || !slices.Equal(run.Conversations, convs) || !slices.Equal(run.WaitsOn, waitsOn) {
				t.Errorf("asked: %+v, want thread %q, conversations %v, waits on %v", run, thread, convs, waitsOn)
			}
		})
	}
}

// exitOf is a pointer to the exit code n, as a run's end observes it.
func exitOf(n int) *int { return &n }

// I-0452, ADR-0347, ADR-0108: S-0096's agent, which ended on exit 1 with only
// its own notice to S-0094 open, is judged failed and restarted on its own at
// the next look, automatic restart 1 of 2, rather than left with no agent
// until the operator restarts it.
func TestAnAgentThatCrashedWithItsNoticeOpenIsRestarted(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.AutoRestarts = 2
	lab.hold()
	other := lab.inProgress("Asked the operator")
	if _, err := threads.New(lab.repo, threads.NewOptions{Title: "Which store?", On: other, Author: "builder-" + other, Text: "SQL or files?", Now: time.Now().Add(-2 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	id := lab.putEnded("Sent a notice", AgentRun{})
	lab.endedAgo(id, time.Hour)
	lab.notice(id, other, "T-0001 of "+id+" changed paths "+other+"'s claim covers.", time.Now().Add(-10*time.Minute))
	run := *lab.run(id)
	if judgeRun(lab.root, &run, exitOf(1)); run.Outcome != OutcomeFailed || !endedEarly(&run) {
		t.Fatalf("judged %s (%s), not one restarted on its own: %+v", run.Outcome, run.Why, run)
	}
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.put(&run) })

	lab.l.look(ctx, false)
	waitFor(t, "another agent is started", func() bool { return lab.run(id).Session != "earlier" })
	if again := lab.run(id); again.AutoRestarts != 1 || again.Answered != "" || !again.live() {
		t.Errorf("restart 1 of 2: %+v", again)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// I-0452, ADR-0347, ADR-0154: a run that an older flai serve recorded asked
// on its own notice alone, as S-0096's on MS-0182, is answered by that
// conversation, which awaits no reply on its story's side, and started again
// at the next look, though the told story has not replied.
func TestARunAskedOnItsOwnNoticeIsStartedAgain(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	other := lab.inProgress("Asked the operator")
	id := lab.putEnded("Sent a notice", AgentRun{Outcome: OutcomeAsked})
	lab.endedAgo(id, time.Minute)
	c := lab.notice(id, other, "T-0001 of "+id+" changed paths "+other+"'s claim covers.", time.Now().Add(-2*time.Minute))
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		s.Stories[id].Conversations, s.Stories[id].WaitsOn = []string{c.ID}, []string{other}
	})
	if got := answered(lab.repo, lab.run(id)); got != c.ID {
		t.Fatalf("answered by %q, want %s", got, c.ID)
	}

	lab.l.look(ctx, false)
	waitFor(t, "it runs again", func() bool { return lab.run(id).Answered == c.ID })
	if again := lab.run(id); again.Session != "earlier" || again.AutoRestarts != 0 {
		t.Errorf("started again in its session, spending no restart: %+v", again)
	}
	if got, err := messages.Get(lab.repo, c.ID); err != nil || !owesReply(got, other) {
		t.Errorf("the notice no longer awaits %s's reply: %v", other, err)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// S-0372, I-0125: while its story is blocked, an agent that ended asking is
// not started again for a new message to its story, as S-0337's was twelve
// times, nor for the conversation it waited on closing; the answer to the
// question it asked still starts it.
func TestABlockedStorysAgentIsStartedOnlyForTheAnswerToItsQuestion(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	other := lab.inProgress("Other")
	id := lab.putEnded("Blocked and waits", AgentRun{Outcome: OutcomeAsked})
	before := time.Now().Add(-2 * time.Minute)
	th := lab.asksOn(id, before)
	c, err := messages.Send(lab.repo, messages.SendOptions{From: id, To: other, Author: "builder-" + id, Text: "Do you change flai/cmd?", Now: before})
	if err != nil {
		t.Fatal(err)
	}
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		s.Stories[id].Conversations, s.Stories[id].WaitsOn = []string{c.ID}, []string{other}
	})
	lab.endedAgo(id, 30*time.Second)
	st, _ := lab.repo.Get(id)
	if err := workitem.BlockItem(st, "waiting on "+th.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(st); err != nil {
		t.Fatal(err)
	}
	notStarted := func(what string) {
		t.Helper()
		lab.l.look(ctx, false)
		if r := lab.run(id); r.live() || r.Session != "earlier" || len(lab.entries()) != 0 {
			t.Fatalf("started while blocked for %s: %+v, journal %+v", what, r, lab.entries())
		}
	}

	if _, err := messages.Send(lab.repo, messages.SendOptions{From: other, To: id, Author: "builder-" + other, Text: "I changed flai/cmd/prime.go.", Now: time.Now()}); err != nil {
		t.Fatal(err)
	}
	notStarted("a new message")
	if _, err := messages.Close(lab.repo, c.ID, "builder-"+other, "nothing to change", time.Now()); err != nil {
		t.Fatal(err)
	}
	notStarted("a closed conversation")

	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again for the answer", func() bool { return lab.run(id).Answered == th.ID })
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// S-0116, ADR-0043: the operator restarts the agent of a story in ready or in
// progress whose agent dropped or failed, and is told why when it cannot be.
func TestAStoryWhoseAgentDroppedOrFailedIsRestarted(t *testing.T) {
	ctx := context.Background()
	restart := func(lab *agentLab, id string) (*AgentRun, error) {
		return Restart(ctx, lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, id)
	}
	refusedFor := func(t *testing.T, lab *agentLab, id, want string) {
		t.Helper()
		_, err := restart(lab, id)
		var no *Refused
		if !errors.As(err, &no) || !strings.Contains(no.Why, want) {
			t.Errorf("restart %s: %v, want refused for %q", id, err, want)
		}
	}
	t.Run("a failed agent of a story in progress", func(t *testing.T) {
		lab := newAgentLab(t)
		id := lab.ready("A")
		lab.l.look(ctx, false)
		waitFor(t, "its agent ended", func() bool { r := lab.run(id); return r != nil && r.Ended != "" })
		lab.move(id, workitem.InProgress) // the agent pulled it, then failed
		first := lab.run(id)
		run, err := restart(lab, id)
		if err != nil {
			t.Fatal(err)
		}
		if run.Session == first.Session || run.Agent != "builder-"+id || run.PID == 0 {
			t.Errorf("a new session for the same agent: %+v, was %+v", run, first)
		}
		waitFor(t, "the new agent ran", func() bool { r := lab.run(id); return r.Started != first.Started || r.Session != first.Session })
		if j := lab.entries(); len(j) != 2 || !strings.Contains(j[1].Detail, "started stub-agent (command) for "+id) {
			t.Errorf("journal: %+v", j)
		}
	})
	t.Run("an agent whose process is gone", func(t *testing.T) {
		lab := newAgentLab(t)
		id := lab.ready("A")
		lab.move(id, workitem.InProgress)
		lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
			s.put(&AgentRun{Story: id, Agent: "builder-" + id, PID: 999999999, Started: time.Now().UTC().Format(time.RFC3339), Command: "stub-agent"})
		})
		if _, err := restart(lab, id); err != nil {
			t.Fatal(err)
		}
	})
	// S-0118: a retry for a story in ready while the limit is full waits for
	// room, and flai serve starts it as it starts a story entering ready
	t.Run("a story in ready while the in-progress limit is full is queued", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		lab.limit(1)
		id := lab.ready("A")
		lab.l.look(ctx, false)
		waitFor(t, "it runs", func() bool { return lab.run(id).live() })
		lab.release(id)
		waitFor(t, "it ends in ready", func() bool { return !lab.run(id).live() })
		busy := lab.ready("Busy")
		lab.move(busy, workitem.InProgress)
		// the step a failed start named is not offered again once it is taken (S-1072)
		lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
			r := *s.Stories[id]
			r.Actions = []actions.Action{actions.RestartAgent(id)}
			s.put(&r)
		})
		first := lab.run(id)

		run, err := restart(lab, id)
		if err != nil {
			t.Fatal(err)
		}
		if len(first.Actions) != 1 || run.Actions != nil || lab.run(id).Actions != nil {
			t.Errorf("queued with the failed start's actions %+v, was %+v", lab.run(id).Actions, first.Actions)
		}
		if run.Queued == "" || run.Started != first.Started || run.PID != first.PID {
			t.Errorf("queued, not started: %+v, was %+v", run, first)
		}
		if r := lab.run(id); r.Queued == "" || r.Started != first.Started {
			t.Errorf("recorded: %+v", r)
		}
		a := Activity(context.Background(), lab.root, lab.state(), false)[id]
		if a.State != ActivityWaiting || !strings.Contains(a.Why, "queued") {
			t.Errorf("a queued agent waits: %+v", a)
		}
		if j := lab.entries(); len(j) != 2 || !strings.Contains(j[1].Detail, "queued another agent for "+id) {
			t.Errorf("journal: %+v", j)
		}
		refusedFor(t, lab, id, "already queued")

		// no room: the launcher leaves it queued
		lab.l.look(ctx, false)
		if r := lab.run(id); r.Started != first.Started || r.Queued == "" {
			t.Errorf("started with no room: %+v", r)
		}
		if w := lab.state().Waiting; !strings.Contains(w, "in-progress limit leaves no room for "+id) {
			t.Errorf("waiting: %q", w)
		}
		// room: it starts, and the new run is no longer queued
		lab.move(busy, workitem.Review)
		lab.l.look(ctx, false)
		waitFor(t, "the queued agent started", func() bool { return lab.run(id).Started != first.Started || lab.run(id).Session != first.Session })
		if r := lab.run(id); r.Queued != "" || r.PID == 0 {
			t.Errorf("the new run: %+v", r)
		}
		lab.release(id)
		waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
		// ended again, in ready, not queued: the launcher holds it as before
		if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.State != ActivityFailed {
			t.Errorf("after the queued agent failed: %+v", a)
		}
	})
	t.Run("a queued story that leaves ready is not waiting", func(t *testing.T) {
		lab := newAgentLab(t)
		id := lab.ready("A")
		lab.move(id, workitem.InProgress)
		lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
			s.put(&AgentRun{Story: id, Agent: "builder-" + id, Started: "2026-09-26T00:00:00Z", Ended: "2026-09-26T00:01:00Z",
				Outcome: OutcomeFailed, Why: "ended (exit 1)", Queued: "2026-09-26T00:02:00Z"})
		})
		if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.State != ActivityFailed {
			t.Errorf("in progress, a queued retry is moot: %+v", a)
		}
		// in progress, a retry starts at once, queued or not
		run, err := restart(lab, id)
		if err != nil {
			t.Fatal(err)
		}
		if run.Queued != "" || run.PID == 0 {
			t.Errorf("started: %+v", run)
		}
	})
	// S-0177, ADR-0064: a story begun on another host, which this host has
	// had no agent for, gets one told where, when, and by whom
	t.Run("a story in progress begun on another host", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		id := lab.ready("Elsewhere")
		lab.move(id, workitem.InProgress) // by its agent, on the other host
		there := &workitem.Narrative{Stream: id, Title: "Elsewhere", Updated: lab.now.UTC().Format(workitem.TimeFormat),
			Agent: "builder-" + id, Session: "there", Host: "far-away", Path: lab.repo.NarrativePath(id), Body: "\n# " + id + " Elsewhere\n"}
		if err := there.Save(); err != nil {
			t.Fatal(err)
		}
		asked, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: "builder-" + id, Text: "Eight or nine?", Now: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := threads.Reply(lab.repo, asked.ID, "alex", "Nine.", time.Now()); err != nil {
			t.Fatal(err)
		}
		if _, err := threads.New(lab.repo, threads.NewOptions{Title: "Unanswered", On: id, Author: "builder-" + id, Text: "And then?", Now: time.Now()}); err != nil {
			t.Fatal(err)
		}
		it, _ := lab.repo.Get(id)
		b := begun(lab.repo, it)
		if b.By != "builder-"+id || b.At == "" || b.Agent != "builder-"+id || b.Host != "far-away" || len(b.Threads) != 1 || b.Threads[0] != asked.ID {
			t.Errorf("where it was begun, and the thread answered since: %+v", b)
		}

		// the dashboard is told it was begun elsewhere, and has no agent here
		a := Activity(context.Background(), lab.root, lab.state(), false)[id]
		if a.State != ActivityWaiting || a.Elsewhere == nil || a.Elsewhere.Host != "far-away" || a.Elsewhere.Here || a.Run == nil || a.Run.Started != "" ||
			a.Why != "begun by builder-"+id+" on far-away at "+b.At+"; no agent here" {
			t.Errorf("a story begun elsewhere: %+v %+v", a, a.Elsewhere)
		}
		there.Host = workitem.ThisHost()
		_ = there.Save()
		if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.Elsewhere == nil || !a.Elsewhere.Here || !strings.Contains(a.Why, "on this host, outside flai serve") {
			t.Errorf("a story begun on this host outside flai serve: %+v", a)
		}

		run, err := restart(lab, id)
		if err != nil {
			t.Fatal(err)
		}
		// with an agent here it is this host's; the question its namesake asked
		// there is its own
		if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.Elsewhere != nil || a.State != ActivityWaiting || a.Thread == "" {
			t.Errorf("with an agent here it is this host's: %+v", a)
		}
		if run.PID == 0 || run.Agent != "builder-"+id || run.Queued != "" {
			t.Errorf("started at once: %+v", run)
		}
		if j := lab.entries(); len(j) != 1 || !strings.Contains(j[0].Detail, "begun by builder-"+id) || !strings.Contains(j[0].Detail, "on the host "+workitem.ThisHost()) {
			t.Errorf("journal: %+v", j)
		}
		waitFor(t, "it runs", func() bool { return lab.run(id).running() })
		// this host's agent now runs for it, and is not started twice
		refusedFor(t, lab, id, "agent is running")
	})
	t.Run("refusals", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		none := lab.backlog("Never started", nil)
		refusedFor(t, lab, none, "is in backlog")
		lab.toReady(none)
		lab.limit(1)
		busy := lab.ready("Busy")
		lab.move(busy, workitem.InProgress)
		// one that never had an agent here is queued, as a retry is (S-0177)
		if run, err := restart(lab, none); err != nil || run.Queued == "" || run.Started != "" {
			t.Errorf("a story in ready with no agent here and no room is queued: %+v %v", run, err)
		}
		refusedFor(t, lab, none, "already queued")
		// running
		lab.limit(5)
		running := lab.ready("Running")
		lab.l.look(ctx, false)
		waitFor(t, "it runs", func() bool { return lab.run(running).live() })
		refusedFor(t, lab, running, "agent is running")
		lab.release(running)
		waitFor(t, "it ends", func() bool { return !lab.run(running).live() })
		lab.limit(1)
		// asked
		lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
			r := *s.Stories[running]
			r.Outcome, r.Thread = OutcomeAsked, "TH-0001"
			s.put(&r)
		})
		refusedFor(t, lab, running, "waiting for an answer to TH-0001")
		// its run failed
		lab.limit(5)
		lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
			r := *s.Stories[running]
			r.Outcome = OutcomeFailed
			s.put(&r)
		})
		// the action off
		lab.cfg.Enabled = false
		refusedFor(t, lab, running, "agent host action is off")
	})
}

// S-0220: a recommendation on the question an agent ended asking is no
// answer until the operator confirms it (ADR-0090): the agent is not started
// again on it, but on the confirmation; and an answer citing a source, as the
// orchestrator gives with answer_threads autonomous, starts it again too.
func TestAnAgentThatEndedAskingIsStartedAgainOnAConfirmationNotARecommendation(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	id := lab.ready("Asks and is recommended")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	agent := lab.run(id).Agent
	lab.move(id, workitem.InProgress)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: agent, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	// recommended while it still runs: it is waiting all the same
	if _, err := threads.ReplyWith(lab.repo, th.ID, workitem.ActivityOrchestrator, "Nine.", time.Now(), threads.Marks{Recommendation: true, Source: threads.Source{Path: id}}); err != nil {
		t.Fatal(err)
	}
	if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.State != ActivityWaiting || a.Thread != th.ID {
		t.Fatalf("a recommendation leaves the agent waiting: %+v", a)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	if r := lab.run(id); r.Outcome != OutcomeAsked || r.Thread != th.ID {
		t.Fatalf("it ended asking, with a recommendation pending: %+v", r)
	}
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	lab.l.look(ctx, false)
	if lab.run(id).live() {
		t.Fatal("started again on a recommendation")
	}
	if _, err := threads.Confirm(lab.repo, th.ID, "alex", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again on the confirmation", func() bool { return lab.run(id).live() })
	if r := lab.run(id); r.Answered != th.ID {
		t.Errorf("started again for the confirmed recommendation: %+v", r)
	}

	// asked again, it is answered by the orchestrator with a source
	again, err := threads.New(lab.repo, threads.NewOptions{Title: "Which host?", On: id, Author: agent, Text: "Here or there?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	lab.release(id)
	waitFor(t, "it ends again", func() bool { return !lab.run(id).live() })
	if r := lab.run(id); r.Outcome != OutcomeAsked || r.Thread != again.ID {
		t.Fatalf("it ended asking again: %+v", r)
	}
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	if _, err := threads.ReplyWith(lab.repo, again.ID, workitem.ActivityOrchestrator, "Here.", time.Now(), threads.Marks{Source: threads.Source{Path: id}}); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again on the orchestrator's answer", func() bool { return lab.run(id).live() })
	if r := lab.run(id); r.Answered != again.ID {
		t.Errorf("started again for the orchestrator's answer: %+v", r)
	}
	lab.release(id)
	waitFor(t, "it ends at last", func() bool { return !lab.run(id).live() })
}

// pendingRecPlanThread opens, at at, the thread story's planner opens on on,
// the story or a task of it, and, when recommend is set, the orchestrator's
// recommendation on it a second later, left awaiting the operator's
// confirmation, as S-1026's planner-S-1026 thread was.
func pendingRecPlanThread(lab *agentLab, story, on string, at time.Time, recommend bool) *threads.Thread {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Plan of " + story, On: on, Author: "planner-" + story, Text: "Split T-0002 in two?", Now: at})
	if err != nil {
		lab.t.Fatal(err)
	}
	if !recommend {
		return th
	}
	if th, err = threads.ReplyWith(lab.repo, th.ID, workitem.ActivityOrchestrator, "Split it.", at.Add(time.Second), threads.Marks{Recommendation: true, Source: threads.Source{Path: story}}); err != nil {
		lab.t.Fatal(err)
	}
	if th.PendingRecommendation() == nil {
		lab.t.Fatalf("the recommendation on %s is not pending", th.ID)
	}
	return th
}

// I-0515, ADR-0407 § 5, ADR-0347: a story's agent's run that ended while a
// recommendation on another's thread on its story, a task of it, awaits the
// operator is asked on that thread when it ended on exit 0 or one nobody
// saw, spending no automatic restart, and is answered by the confirmation,
// the operator's or flai serve's on the timeout; a crash with no question of
// its own is still failed, and so is a run whose story has only a plan thread
// open with nothing recommended on it or a recommendation confirmed already.
// The agent's own question comes first.
func TestAPendingRecommendationOnAnothersThreadOnItsStoryIsAQuestionOnACleanEnd(t *testing.T) {
	for _, c := range []struct {
		name string
		exit *int
		// recommend leaves a recommendation pending on the planner's
		// thread, onTask opens it on a task of the story, confirmed
		// confirms it before the end, and own is the agent's own question
		// on the story, unanswered
		recommend, onTask, confirmed, own bool
		want                              string
	}{
		{name: "pending, exit 0", exit: new(int), recommend: true, want: OutcomeAsked},
		{name: "pending, an exit nobody saw", recommend: true, want: OutcomeAsked},
		{name: "pending on a task of it, exit 0", exit: new(int), recommend: true, onTask: true, want: OutcomeAsked},
		{name: "pending, exit 1", exit: exitOf(1), recommend: true, want: OutcomeFailed},
		{name: "a plan thread with nothing recommended, exit 0", exit: new(int), want: OutcomeFailed},
		{name: "a recommendation confirmed already, exit 0", exit: new(int), recommend: true, confirmed: true, want: OutcomeFailed},
		{name: "pending and its own question, exit 0", exit: new(int), recommend: true, own: true, want: OutcomeAsked},
		{name: "pending and its own question, exit 1", exit: exitOf(1), recommend: true, own: true, want: OutcomeAsked},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab, _, id, run := i0452Lab(t)
			at := time.Now().Add(-10 * time.Minute)
			on := id
			if c.onTask {
				task, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Work", Parent: id, Owner: run.Agent, Now: lab.now})
				if err != nil {
					t.Fatal(err)
				}
				on = task.ID
			}
			plan := pendingRecPlanThread(lab, id, on, at, c.recommend)
			if c.confirmed {
				if _, err := threads.Confirm(lab.repo, plan.ID, "alex", at.Add(time.Minute)); err != nil {
					t.Fatal(err)
				}
			}
			want := plan.ID
			if c.own {
				th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: run.Agent, Text: "Eight or nine?", Now: at.Add(2 * time.Minute)})
				if err != nil {
					t.Fatal(err)
				}
				want = th.ID
			}
			judgeIn(lab.repo, nil, &run, c.exit)
			if run.Outcome != c.want {
				t.Fatalf("judged %s (%s), want %s", run.Outcome, run.Why, c.want)
			}
			if c.want == OutcomeFailed {
				if run.Thread != "" || !endedEarly(&run) {
					t.Errorf("failed, it is not one restarted on its own: %+v", run)
				}
				return
			}
			if run.Thread != want || endedEarly(&run) || run.Why != "waiting for an answer to "+want+": "+pendingRecTitle(t, lab, want) {
				t.Fatalf("asked: %+v, want on %s", run, want)
			}
			if c.own {
				return
			}
			if got := answered(lab.repo, &run); got != "" {
				t.Fatalf("answered by %q while the recommendation is pending", got)
			}
			if _, err := threads.ConfirmByTimeout(lab.repo, plan.ID, time.Minute, time.Now()); err != nil {
				t.Fatal(err)
			}
			if got := answered(lab.repo, &run); got != plan.ID {
				t.Errorf("answered by %q after flai serve's confirmation, want %s", got, plan.ID)
			}
		})
	}
}

// pendingRecTitle is the title of the thread id, as an asked run's why names
// it.
func pendingRecTitle(t *testing.T, lab *agentLab, id string) string {
	t.Helper()
	th, err := threads.Get(lab.repo, id)
	if err != nil {
		t.Fatal(err)
	}
	return th.Title
}

// I-0515: S-1026's agent ended, exit 0, with nothing left but to wait on its
// planner's thread, on which the orchestrator's recommendation awaited the
// operator. It is asked on that thread and spends no automatic restart; the
// recommendation starts nothing at the looks that follow, and the operator's
// confirmation starts it again, in its session, for that thread.
func TestAStorysAgentThatEndsOnARecommendationOnItsPlannersThreadWaitsForTheConfirmation(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.AutoRestarts = 2
	lab.hold()
	id := lab.ready("Waits on its planner's thread")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	lab.move(id, workitem.InProgress)
	th := pendingRecPlanThread(lab, id, id, time.Now(), true)
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	first := lab.run(id)
	if first.Outcome != OutcomeAsked || first.Thread != th.ID || first.AutoRestarts != 0 || endedEarly(first) {
		t.Fatalf("it ended asked on its planner's thread: %+v", first)
	}

	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	for range 2 {
		lab.l.look(ctx, false)
	}
	if r := lab.run(id); r.live() || r.Started != first.Started || r.AutoRestarts != 0 {
		t.Fatalf("started again on the recommendation: %+v", r)
	}

	if _, err := threads.Confirm(lab.repo, th.ID, "alex", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again on the confirmation", func() bool { return lab.run(id).live() })
	if r := lab.run(id); r.Answered != th.ID || r.AutoRestarts != 0 || r.Session != first.Session {
		t.Errorf("started again in its session for the confirmed recommendation, spending no restart: %+v", r)
	}
	lab.release(id)
	waitFor(t, "it ends at last", func() bool { return !lab.run(id).live() })
}

func TestTheOrchestratorsAndTheAnalyzersEarlierRunsAreKeptNewestFirst(t *testing.T) {
	var s AgentState
	for i := 1; i <= pastRuns+2; i++ {
		started := fmt.Sprintf("2026-10-07T00:%02d:00Z", i)
		s.put(&AgentRun{Agent: "orchestrator", Started: started, PID: i})
		s.put(&AgentRun{Agent: "analyzer", Focus: "risk", Started: started, PID: i})
	}
	// The newest run recorded again, as when it ends, is no earlier run.
	ended := *s.Orchestrator
	ended.Ended = "2026-10-07T01:00:00Z"
	s.put(&ended)
	for name, past := range map[string][]*AgentRun{"orchestrator": s.PastOrchestrators, "analyzer": s.PastAnalyzers} {
		if len(past) != pastRuns {
			t.Fatalf("%s: kept %d earlier runs, want %d", name, len(past), pastRuns)
		}
		if past[0].PID != pastRuns+1 || past[pastRuns-1].PID != 2 {
			t.Errorf("%s: earlier runs from pid %d to %d, want %d newest first to 2", name, past[0].PID, past[pastRuns-1].PID, pastRuns+1)
		}
	}
	if s.Orchestrator.PID != pastRuns+2 || s.Orchestrator.Ended == "" {
		t.Errorf("newest orchestrator run = %+v, want pid %d ended", s.Orchestrator, pastRuns+2)
	}
}

// S-0420: a planner run, a curator run, and a defined role's run that a newer
// run of the same role on the same item replaces are kept among that role's
// past runs, newest first, at most pastRuns; a run recorded again, as when it
// ends, is no past run, and a run on another item replaces none.
func TestEveryRolesEarlierRunsAreKept(t *testing.T) {
	var s AgentState
	for i := 1; i <= pastRuns+2; i++ {
		started := fmt.Sprintf("2026-10-07T00:%02d:00Z", i)
		s.put(&AgentRun{Item: "E-0001", Agent: "planner-E-0001", Started: started, PID: i})
		s.put(&AgentRun{Agent: "curator", Role: conventions.RoleCurate, Started: started, PID: i})
		s.put(&AgentRun{Item: "S-0001", RoleName: "reviewer", Role: "review", Action: "review", Started: started, PID: i})
	}
	s.put(&AgentRun{Item: "S-0002", Agent: "planner-S-0002", Started: "2026-10-07T01:00:00Z", PID: 99})
	s.put(&AgentRun{Item: "S-0002", RoleName: "reviewer", Role: "review", Action: "review", Started: "2026-10-07T01:00:00Z", PID: 99})
	ended := *s.Roles["reviewer"]["S-0001"]
	ended.Ended = "2026-10-07T01:00:00Z"
	s.put(&ended)
	for name, past := range map[string][]*AgentRun{"planner": s.PastPlans, "curator": s.PastCurators, "reviewer": s.PastRoles["reviewer"]} {
		if len(past) != pastRuns {
			t.Fatalf("%s: kept %d earlier runs, want %d", name, len(past), pastRuns)
		}
		if past[0].PID != pastRuns+1 || past[pastRuns-1].PID != 2 {
			t.Errorf("%s: earlier runs from pid %d to %d, want %d newest first to 2", name, past[0].PID, past[pastRuns-1].PID, pastRuns+1)
		}
	}
	if r := s.Roles["reviewer"]["S-0001"]; r.PID != pastRuns+2 || r.Ended == "" || s.Roles["reviewer"]["S-0002"].PID != 99 || s.Plans["S-0002"].PID != 99 {
		t.Errorf("the newest runs = %+v, want pid %d ended on S-0001 and pid 99 on S-0002", s.Roles["reviewer"], pastRuns+2)
	}
}

// S-0795, I-0369: a run held for its image job (PID 0) that its start
// replaces is kept among no role's past runs, in the one put that records the
// start, so that no reader between two writes sees it there; an earlier run
// that ran is still kept.
func TestAHeldRunItsStartReplacesIsNoPastRun(t *testing.T) {
	kinds := map[string]AgentRun{
		"planner":      {Item: "E-0001", Agent: "planner-E-0001"},
		"orchestrator": {Agent: "orchestrator"},
		"analyzer":     {Agent: "analyzer", Focus: "all"},
		"curator":      {Agent: "curator", Role: conventions.RoleCurate},
		"reviewer":     {Item: "S-0001", RoleName: "reviewer", Role: "review", Action: "review"},
	}
	for name, kind := range kinds {
		var s AgentState
		earlier := kind
		earlier.Started, earlier.Ended, earlier.PID, earlier.Outcome = "2026-11-16T00:00:00Z", "2026-11-16T00:01:00Z", 7, OutcomeWorked
		s.put(&earlier)
		held := kind
		held.Started, held.ImageJob, held.ImageHeld = "2026-11-16T00:02:00Z", "job-1", true
		s.put(&held)
		start := held
		start.ImageHeld, start.PID = false, 42
		s.put(&start)
		past := map[string][]*AgentRun{"planner": s.PastPlans, "orchestrator": s.PastOrchestrators, "analyzer": s.PastAnalyzers, "curator": s.PastCurators, "reviewer": s.PastRoles["reviewer"]}[name]
		if len(past) != 1 || !past[0].same(&earlier) {
			t.Errorf("%s: past runs after the held run's start = %+v, want only the earlier run", name, past)
		}
		if cur := s.of(&start); !cur.same(&start) {
			t.Errorf("%s: newest run = %+v, want the start", name, cur)
		}
	}
}

// S-0420: RoleStates gives each role the files name, by name, with its file's
// verb, path, items, and trigger kinds, its action's state, its newest run
// under way, every run under way, its ended runs newest first and at most
// pastRuns, and held, the orchestrator's alone; a built-in role's runs come
// from the fields kept for it, a defined role's from Roles and PastRoles.
func TestRoleStatesCarryEveryRolesRuns(t *testing.T) {
	ended := func(item string, minute, pid int) *AgentRun {
		at := fmt.Sprintf("2026-10-07T00:%02d:00Z", minute)
		return &AgentRun{Item: item, Started: at, Ended: at, Outcome: OutcomeWorked, PID: pid}
	}
	running := func(item string, minute, pid int) *AgentRun {
		return &AgentRun{Item: item, Started: fmt.Sprintf("2026-10-07T00:%02d:00Z", minute), PID: pid}
	}
	st := AgentState{
		Plans:             map[string]*AgentRun{"E-0001": running("E-0001", 50, 1), "S-0001": running("S-0001", 55, 2), "S-0002": ended("S-0002", 40, 3)},
		PastPlans:         []*AgentRun{ended("E-0001", 30, 4)},
		Orchestrator:      &AgentRun{Started: "2026-10-07T00:20:00Z", Ended: "2026-10-07T00:21:00Z", PID: 5, Held: true},
		PastOrchestrators: []*AgentRun{ended("", 10, 6)},
		Roles:             map[string]map[string]*AgentRun{"reviewer": {"S-0001": running("S-0001", 45, 7)}},
		PastRoles:         map[string][]*AgentRun{"reviewer": {}},
	}
	for i := range pastRuns + 3 {
		st.PastRoles["reviewer"] = append(st.PastRoles["reviewer"], ended("S-0001", 44-i, 100+i))
	}
	files := []roles.Role{
		{Name: "planner", Role: "plan", Path: "design/workflows/roles/planner.md", Action: "plan", Item: roles.Kinds{"epic", "story"}, Trigger: []roles.Trigger{{Kind: roles.TriggerAsked}, {Kind: roles.TriggerEvent, Event: "ready"}, {Kind: roles.TriggerEvent, Event: "edited"}}},
		{Name: "orchestrator", Role: "orchestrate", Path: "design/workflows/roles/orchestrator.md", Action: "orchestrate"},
		{Name: "curator", Role: "curate", Path: "design/workflows/roles/curator.md", Action: "curate"},
		{Name: "reviewer", Role: "review", Path: "design/workflows/roles/reviewer.md", Action: "review", Item: roles.Kinds{"story"}, Trigger: []roles.Trigger{{Kind: roles.TriggerAsked}}},
	}
	got := RoleStates(st, files, func(action string) bool { return action == "plan" || action == "review" })
	if len(got) != len(files) {
		t.Fatalf("%d roles, want %d: %+v", len(got), len(files), got)
	}
	pids := func(runs []*AgentRun) []int {
		var out []int
		for _, r := range runs {
			out = append(out, r.PID)
		}
		return out
	}
	p := got["planner"]
	if p.Name != "planner" || p.Role != "plan" || p.Path != "design/workflows/roles/planner.md" || !slices.Equal(p.Item, []string{"epic", "story"}) ||
		!slices.Equal(p.Trigger, []string{"asked", "event"}) || p.Action != (hostapi.RoleAction{Name: "plan", Enabled: true}) || p.Held {
		t.Errorf("planner = %+v", p)
	}
	if p.Run == nil || p.Run.PID != 2 || !slices.Equal(pids(p.Running), []int{2, 1}) || !slices.Equal(pids(p.Runs), []int{3, 4}) {
		t.Errorf("planner's runs: run %+v, running %v, runs %v; want 2, then 2 and 1 under way, then 3 and 4 ended", p.Run, pids(p.Running), pids(p.Runs))
	}
	o := got["orchestrator"]
	if o.Action != (hostapi.RoleAction{Name: "orchestrate"}) || o.Run != nil || len(o.Running) != 0 || !slices.Equal(pids(o.Runs), []int{5, 6}) || !o.Held || o.Item == nil || len(o.Item) != 0 || o.Trigger == nil {
		t.Errorf("orchestrator = %+v; want its two ended runs, held, and empty lists", o)
	}
	if c := got["curator"]; c.Run != nil || c.Running == nil || c.Runs == nil || len(c.Runs) != 0 || c.Held {
		t.Errorf("curator = %+v; want no runs, as empty lists", c)
	}
	r := got["reviewer"]
	if r.Run == nil || r.Run.PID != 7 || len(r.Runs) != pastRuns || r.Runs[0].PID != 100 || r.Runs[pastRuns-1].PID != 100+pastRuns-1 || r.Held || !r.Action.Enabled {
		t.Errorf("reviewer = run %+v, %d runs from %v; want 7 under way and the %d newest ended", r.Run, len(r.Runs), pids(r.Runs), pastRuns)
	}
	if b, err := json.Marshal(got["curator"]); err != nil || string(b) != `{"name":"curator","role":"curate","path":"design/workflows/roles/curator.md","item":[],"trigger":[],"action":{"name":"curate","enabled":false},"indicator":null,"run":null,"running":[],"runs":[],"held":false}` {
		t.Errorf("a role with no runs reads %s, %v", b, err)
	}
}

// S-0294, ADR-0108, I-0084: a story's agent that ends with its story in
// progress, unblocked and asking nothing, is restarted at the next look, in
// a new session, as the same agent, told that flai serve restarted it on its
// own.
func TestAgentRestartedAfterEndingInProgress(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.AutoRestarts = 2
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	lab.hold()
	id := lab.readyWith("Ends early", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	lab.move(id, workitem.InProgress) // its agent pulled it
	first := lab.run(id)
	// claude -p ends it while its story is in progress (I-0084)
	lab.release(id)
	waitFor(t, "it ends in progress", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeFailed })

	lab.l.look(ctx, false)
	waitFor(t, "another agent is started", func() bool { return lab.run(id).Session != first.Session })
	again := lab.run(id)
	if again.Agent != first.Agent || again.AutoRestarts != 1 || again.Answered != "" || again.PID == 0 || first.AutoRestarts != 0 {
		t.Errorf("the same agent, in a new session, restart 1: %+v, first %+v", again, first)
	}
	if j := lab.entries(); len(j) != 2 || !strings.Contains(j[1].Detail, "again for "+id+" as "+first.Agent+" on its own, automatic restart 1 of 2") {
		t.Errorf("journal: %+v", j)
	}
	waitFor(t, "it ends again", func() bool { return !lab.run(id).live() })
	got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
	for _, want := range []string{"its last agent ended (exit 0) with " + id + " in in-progress", "flai serve started it again on its own, automatic restart 1 of 2"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the agent was told\n%s\nwithout %q", got, want)
		}
	}
	if strings.Contains(string(got), "the operator restarted it") {
		t.Errorf("the agent was told the operator restarted it:\n%s", got)
	}
}

// limitThreads are the threads flai serve opened on story at the limit of
// automatic restarts.
func (lab *agentLab) limitThreads(story string) []*threads.Thread {
	lab.t.Helper()
	all, err := threads.List(lab.repo)
	if err != nil {
		lab.t.Fatal(err)
	}
	var out []*threads.Thread
	for _, th := range all {
		if th.Opener() == limitAuthor && threads.StoryOf(lab.repo, th) == story {
			out = append(out, th)
		}
	}
	return out
}

// S-0294, ADR-0108: flai serve restarts a story's agent up to the limit,
// then opens one thread to the operator, and restarts it no more; the
// operator's restart starts the count again from 0.
func TestAgentRestartsStopAtTheLimitWithOneThread(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.AutoRestarts = 2
	lab.hold()
	id := lab.ready("Ends every time")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	lab.move(id, workitem.InProgress)
	lab.release(id) // every agent for it ends at once
	for n := 1; n <= 2; n++ {
		waitFor(t, "it ends", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeFailed })
		// its end is appended just after it is recorded: in the log before the next start
		waitFor(t, "its end is in the event log", func() bool { return len(lab.storyEvents(id)) == 2*n })
		was := lab.run(id).Session
		lab.l.look(ctx, false)
		waitFor(t, "it is restarted", func() bool { return lab.run(id).Session != was })
		if r := lab.run(id); r.AutoRestarts != n {
			t.Fatalf("restart %d: %+v", n, r)
		}
	}
	waitFor(t, "it ends a third time", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeFailed })
	failed := [2]string{inbox.AgentFailed, "ended (exit 0) with " + id + " in in-progress"}
	restarted := func(n int) [2]string {
		return [2]string{inbox.AgentStarted, fmt.Sprintf("flai serve started it again on its own, automatic restart %d of 2: its last agent ended (exit 0) with %s in in-progress", n, id)}
	}
	lab.eventsAre(id, "Ends every time", [2]string{inbox.AgentStarted, "it entered ready"}, failed, restarted(1), failed, restarted(2), failed)
	events := lab.storyEvents(id)
	last := lab.run(id)
	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	r := lab.run(id)
	if r.Session != last.Session || r.live() || r.AutoRestarts != 2 {
		t.Fatalf("restarted past the limit: %+v", r)
	}
	ths := lab.limitThreads(id)
	if len(ths) != 1 {
		t.Fatalf("%d threads at the limit, want 1", len(ths))
	}
	th := ths[0]
	if r.LimitThread != th.ID || !strings.Contains(th.Title, id+"'s agent ended 3 times") {
		t.Errorf("thread %s %q, run %+v", th.ID, th.Title, r)
	}
	text := th.Entries()[0].Text
	for _, want := range []string{"ended 3 times in a row", "restarted it on its own 2 times", "Its last run ended (exit 0) with " + id + " in in-progress", "**Restart the agent**", "Retry", "I-0489"} {
		if !strings.Contains(text, want) {
			t.Errorf("the thread says\n%s\nwithout %q", text, want)
		}
	}
	// S-0532: between its first paragraph and its advice, the agent events of
	// the three runs it counts, each start and end with its time and why
	list := "Its agent events since the first of those runs, oldest first:\n\n"
	for _, e := range events {
		list += "- " + e.At + " " + e.To + ": `" + e.Fields[inbox.FieldWhy] + "`\n"
	}
	want := id + "'s agent has ended 3 times in a row with " + id + " in progress, and flai serve has restarted it on its own 2 times, as many as the host's agent.auto_restarts allows, and restarts it no more: the story has no agent now. Its last run ended (exit 0) with " + id + " in in-progress.\n\n" +
		list + "\n" + limitAdvice(id, 2) + "\n\n" + limitResolvedSaid(id)
	if text != want {
		t.Errorf("the thread says\n%s\nwant\n%s", text, want)
	}
	started := 0
	for _, e := range lab.entries() {
		if strings.HasPrefix(e.Detail, "started ") {
			started++
		}
	}
	if started != 3 {
		t.Errorf("%d agents started, want 3: %+v", started, lab.entries())
	}
	if a := Activity(context.Background(), lab.root, lab.state(), false)[id]; a.State != ActivityFailed {
		t.Errorf("at the limit it reads failed: %+v", a)
	}

	// the operator restarts it: a run of the count 0, with no thread
	run, err := Restart(ctx, lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, id)
	if err != nil {
		t.Fatal(err)
	}
	if run.AutoRestarts != 0 || run.LimitThread != "" || run.Session == last.Session {
		t.Fatalf("the operator's restart: %+v", run)
	}
	// it ends in progress, as seen at a look: restarted on its own again, as the first of 2
	ended := *run
	ended.PID, ended.Ended, ended.Outcome, ended.Why = 0, time.Now().UTC().Format(time.RFC3339), OutcomeFailed, "ended (exit 0) with "+id+" in in-progress"
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.put(&ended) })
	lab.l.look(ctx, false)
	waitFor(t, "it is restarted on its own", func() bool { return lab.run(id).Session != run.Session })
	if r := lab.run(id); r.AutoRestarts != 1 {
		t.Errorf("the count starts again from 0: %+v", r)
	}
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// limitAdvice is the paragraph before the last of the thread flai serve
// opens on story at the limit of automatic restarts, limit, word for word:
// what its two actions do, by their labels, and no command (S-1056).
func limitAdvice(story string, limit int) string {
	return limitAdviceSaid(limitActions(story, limit), limit+1)
}

// S-0532: the thread at the limit lists the agent events of the story's last
// ends runs, from the ends-th last started event on, oldest first; what a
// log holds of fewer runs, all of it; and nothing for a log with none. A why
// is one line in a code span, whatever markdown it holds.
func TestTheThreadAtTheLimitListsTheAgentEventsOfTheRunsItCounts(t *testing.T) {
	lab := newAgentLab(t)
	id, other := lab.ready("Counted"), lab.ready("Elsewhere")
	if got := countedRuns(lab.repo, id, 2); got != "" {
		t.Fatalf("with no events: %q", got)
	}
	t0 := time.Date(2026, 10, 28, 9, 0, 0, 0, time.UTC)
	logEvent := func(story string, minute int, to, why string) {
		e := inbox.AgentEvent(story, workitem.Story, "Counted", to, "builder-"+story, conventions.RoleStory, why)
		e.At = t0.Add(time.Duration(minute) * time.Minute).Format(workitem.TimeFormat)
		if err := inbox.AppendEvent(lab.repo, e); err != nil {
			t.Fatal(err)
		}
	}
	logEvent(id, 0, inbox.AgentStarted, "it entered ready")
	logEvent(id, 1, inbox.AgentEnded, "ended with its work done")
	logEvent(id, 2, inbox.AgentStarted, "the operator restarted it")
	logEvent(other, 3, inbox.AgentStarted, "it entered ready")
	logEvent(id, 4, inbox.AgentFailed, "ended (exit 1) with *two*\nlines and `ticks`")
	logEvent(id, 5, inbox.AgentStarted, "flai serve started it again on its own, automatic restart 1 of 1")
	logEvent(id, 6, inbox.AgentFailed, "ended (exit 0) with "+id+" in in-progress")
	head := "Its agent events since the first of those runs, oldest first:\n\n"
	last := "- 2026-10-28T09:02:00Z started: `the operator restarted it`\n" +
		"- 2026-10-28T09:04:00Z failed: `` ended (exit 1) with *two* lines and `ticks` ``\n" +
		"- 2026-10-28T09:05:00Z started: `flai serve started it again on its own, automatic restart 1 of 1`\n" +
		"- 2026-10-28T09:06:00Z failed: `ended (exit 0) with " + id + " in in-progress`\n"
	all := "- 2026-10-28T09:00:00Z started: `it entered ready`\n" +
		"- 2026-10-28T09:01:00Z ended: `ended with its work done`\n" + last
	for ends, want := range map[int]string{
		1: head + "- 2026-10-28T09:05:00Z started: `flai serve started it again on its own, automatic restart 1 of 1`\n- 2026-10-28T09:06:00Z failed: `ended (exit 0) with " + id + " in in-progress`\n\n",
		2: head + last + "\n",
		3: head + all + "\n",
		5: head + all + "\n",
	} {
		if got := countedRuns(lab.repo, id, ends); got != want {
			t.Errorf("ends %d:\n%s\nwant\n%s", ends, got, want)
		}
	}
}

// putEnded makes a story in progress whose agent's run ended as run says,
// with its story, agent, and times filled in.
func (lab *agentLab) putEnded(title string, run AgentRun) string {
	lab.t.Helper()
	id := lab.ready(title)
	lab.move(id, workitem.InProgress)
	now := time.Now().UTC().Format(time.RFC3339)
	run.Story, run.Agent, run.Started, run.Ended, run.Session = id, "builder-"+id, now, now, "earlier"
	if run.Why == "" && run.Outcome == OutcomeFailed {
		run.Why = "ended (exit 0) with " + id + " in in-progress"
	}
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.put(&run) })
	return id
}

// S-0294, ADR-0108: with agent.auto_restarts 0, an agent that ends in
// progress is not restarted, and the thread is opened at once, once.
func TestAgentRestartsOffOpensTheThreadAtTheFirstEnd(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.AutoRestarts = 0
	id := lab.putEnded("Ends with restarts off", AgentRun{Outcome: OutcomeFailed})
	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	r := lab.run(id)
	ths := lab.limitThreads(id)
	if r.Session != "earlier" || len(ths) != 1 || r.LimitThread != ths[0].ID {
		t.Fatalf("run %+v, threads %d", r, len(ths))
	}
	if text := ths[0].Entries()[0].Text; !strings.Contains(text, "ended once in a row") || !strings.Contains(text, "agent.auto_restarts is 0") {
		t.Errorf("the thread says\n%s", text)
	}
	// S-0532: with no agent events of the story in the log, it lists none
	want := id + "'s agent has ended once in a row with " + id + " in progress, and flai serve does not restart a story's agent on its own here (the host's agent.auto_restarts is 0): the story has no agent now. Its last run ended (exit 0) with " + id + " in in-progress.\n\n" + limitAdvice(id, 0) + "\n\n" + limitResolvedSaid(id)
	if text := ths[0].Entries()[0].Text; text != want {
		t.Errorf("the thread says\n%s\nwant\n%s", text, want)
	}
	if j := lab.entries(); len(j) != 1 || j[0].Outcome != "done" || !strings.Contains(j[0].Detail, "opened "+ths[0].ID) {
		t.Errorf("journal: %+v", j)
	}
}

// ADR-0368: the project's manifest's agent.auto_restarts wins over the
// limit flai serve was given, the host's, read again at each look, and the
// thread at the limit names it as the project's.
func TestTheProjectsAutoRestartsWinsOverTheHosts(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.AutoRestarts, lab.cfg.AutoRestartsFrom = 2, manifest.RestartsFromHost
	file := filepath.Join(lab.root, manifest.File)
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, append(data, "agent:\n  auto_restarts: 0\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := lab.cfg.withProjectRestarts(manifest.Manifest{}); got.AutoRestarts != 2 || got.AutoRestartsFrom != manifest.RestartsFromHost {
		t.Errorf("a manifest that names none keeps the host's: %+v", got)
	}
	id := lab.putEnded("Ends with the project's restarts off", AgentRun{Outcome: OutcomeFailed})
	lab.l.look(ctx, false)
	r := lab.run(id)
	ths := lab.limitThreads(id)
	if r.Session != "earlier" || len(ths) != 1 || r.LimitThread != ths[0].ID {
		t.Fatalf("restarted under the host's 2, not the project's 0: run %+v, threads %d", r, len(ths))
	}
	if text := ths[0].Entries()[0].Text; !strings.Contains(text, "flai serve does not restart a story's agent on its own here (this project's agent.auto_restarts is 0)") {
		t.Errorf("the thread says\n%s", text)
	}
}

// ADR-0368: the thread at the limit says which of the project, the host,
// and the default set the limit; no source is the host's, as before.
func TestTheThreadAtTheLimitNamesWhereTheLimitCameFrom(t *testing.T) {
	for _, c := range []struct {
		n      int
		source string
		want   string
	}{
		{3, manifest.RestartsFromProject, "flai serve has restarted it on its own 3 times, as many as this project's agent.auto_restarts allows, and restarts it no more"},
		{1, manifest.RestartsFromHost, "flai serve has restarted it on its own 1 time, as many as the host's agent.auto_restarts allows, and restarts it no more"},
		{2, "", "as many as the host's agent.auto_restarts allows"},
		{2, manifest.RestartsFromDefault, "flai serve has restarted it on its own 2 times, as many as it does by default with agent.auto_restarts set neither in this project's manifest nor on the host, and restarts it no more"},
		{0, manifest.RestartsFromProject, "flai serve does not restart a story's agent on its own here (this project's agent.auto_restarts is 0)"},
		{0, manifest.RestartsFromHost, "flai serve does not restart a story's agent on its own here (the host's agent.auto_restarts is 0)"},
	} {
		if got := restartLimitSaid(c.n, c.source); !strings.Contains(got, c.want) {
			t.Errorf("%d from %q: %q, want %q", c.n, c.source, got, c.want)
		}
	}
}

// S-0294, ADR-0108: what flai serve does not restart on its own, and opens
// no thread for.
func TestAnEndedAgentIsNotRestartedOnItsOwnWhenItShouldNotBe(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name string
		run  AgentRun
		set  func(lab *agentLab, id string)
	}{
		{"its story is blocked", AgentRun{Outcome: OutcomeFailed}, func(lab *agentLab, id string) {
			st, _ := lab.repo.Get(id)
			if err := workitem.BlockItem(st, "the API key", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
			if err := lab.repo.Save(st); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"the operator stopped it", AgentRun{Outcome: OutcomeStopped, Stopped: "2026-10-06T00:00:00Z"}, nil},
		{"it could not be started", AgentRun{Outcome: OutcomeFailed, Error: "no such program"}, nil},
		{"it ended asking, unanswered", AgentRun{Outcome: OutcomeAsked}, func(lab *agentLab, id string) {
			th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: "builder-" + id, Text: "Eight or nine?", Now: time.Now()})
			if err != nil {
				lab.t.Fatal(err)
			}
			lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.Stories[id].Thread = th.ID })
		}},
		{"it ended in ready", AgentRun{Outcome: OutcomeFailed}, func(lab *agentLab, id string) {
			st, _ := lab.repo.Get(id)
			if _, err := lab.repo.Transition(st, workitem.Ready, "alex", "not yet", lab.now); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"the agent action is off", AgentRun{Outcome: OutcomeFailed}, func(lab *agentLab, _ string) { lab.cfg.Enabled = false }},
		{"its thread at the limit is open", AgentRun{Outcome: OutcomeFailed, AutoRestarts: 2, LimitThread: "TH-0001"}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			lab.cfg.AutoRestarts = 2
			id := lab.putEnded("Ended", c.run)
			if c.set != nil {
				c.set(lab, id)
			}
			lab.l.look(ctx, false)
			if r := lab.run(id); r.Session != "earlier" || r.live() {
				t.Errorf("restarted: %+v", r)
			}
			if j := lab.entries(); len(j) != 0 {
				t.Errorf("journal: %+v", j)
			}
			if ths := lab.limitThreads(id); len(ths) != 0 {
				t.Errorf("%d threads opened", len(ths))
			}
		})
	}
}

// I-0214, ADR-0242: a story whose agent runs elsewhere gets no agent when it
// enters ready, though the agent action is on, a command is set on the host,
// and the limit has room, as S-0513 got one within a second; waiting names it
// with the reason, logged once, and the story beside it is started.
func TestAStoryWhoseAgentRunsElsewhereIsNotStartedFromReady(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	away := lab.readyWith("Worked in a container", &manifest.Agent{Harness: harness.None})
	beside := lab.ready("Beside it")
	lab.l.look(ctx, false)
	waitFor(t, "the story beside it runs", func() bool { return lab.run(beside).live() })
	lab.l.look(ctx, false)
	if r := lab.run(away); r != nil {
		t.Fatalf("started for a story whose agent runs elsewhere: %+v", r)
	}
	if n := lab.startedCount(); n != 1 {
		t.Errorf("%d agents started, want 1: %+v", n, lab.entries())
	}
	want := away + "'s agent runs elsewhere (harness none): flai serve starts nothing for it"
	if w := lab.state().Waiting; !strings.Contains(w, want) || strings.Contains(w, beside) {
		t.Errorf("waiting: %q, want %q", w, want)
	}
	if lab.said(away) != 1 {
		t.Errorf("logged %d for %s, want once", lab.said(away), away)
	}
	lab.release(beside)
	waitFor(t, "the story beside it ends", func() bool { return !lab.run(beside).live() })
}

// I-0214, ADR-0242: a story in progress whose agent runs elsewhere, whose
// newest run ended early, is not started again on its own, as S-0513's was as
// automatic restart 1 of 2 while its container agent worked it, and gets no
// thread at the limit, however agent.auto_restarts stands; nor is it started
// again once its run's usage limit passes, nor for the answer to a question
// its run asked.
func TestAStoryWhoseAgentRunsElsewhereIsNotRestartedOnItsOwn(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name  string
		limit int
		run   AgentRun
	}{
		{"restarts left", 2, AgentRun{Outcome: OutcomeFailed}},
		{"at the limit", 2, AgentRun{Outcome: OutcomeFailed, AutoRestarts: 2}},
		{"restarts off", 0, AgentRun{Outcome: OutcomeFailed}},
		{"ended on the usage limit", 2, AgentRun{Outcome: OutcomeFailed, UsageLimited: true}},
		{"asked, and answered", 2, AgentRun{Outcome: OutcomeAsked}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			lab.cfg.AutoRestarts = c.limit
			id := lab.putEnded("Worked in a container", c.run)
			if c.run.Outcome == OutcomeAsked {
				th := lab.asksOn(id, time.Now().Add(-2*time.Minute))
				lab.endedAgo(id, 30*time.Second)
				if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
					t.Fatal(err)
				}
			}
			lab.setAgent(id, &manifest.Agent{Harness: harness.None})
			lab.l.look(ctx, false)
			lab.l.look(ctx, false)
			if r := lab.run(id); r.Session != "earlier" || r.live() || r.LimitThread != "" {
				t.Errorf("started again: %+v", r)
			}
			if j := lab.entries(); len(j) != 0 {
				t.Errorf("journal: %+v", j)
			}
			if ths := lab.limitThreads(id); len(ths) != 0 {
				t.Errorf("%d threads opened at the limit", len(ths))
			}
		})
	}
}

// asks counts, by holding story, the messages flai wrote on held's
// conversations asking about its hold (ADR-0134).
func (lab *agentLab) asks(held string) map[string]int {
	lab.t.Helper()
	cs, err := messages.For(lab.repo, held)
	if err != nil {
		lab.t.Fatal(err)
	}
	out := map[string]int{}
	for _, c := range cs {
		for _, e := range c.Entries() {
			if e.Author == messages.AskAuthor {
				out[c.Other(held)]++
			}
		}
	}
	return out
}

// heldNow is why story is held, as the board reads it.
func (lab *agentLab) heldNow(story string) *workitem.Hold {
	lab.t.Helper()
	items, err := lab.repo.List(false)
	if err != nil {
		lab.t.Fatal(err)
	}
	it, err := lab.repo.Get(story)
	if err != nil {
		lab.t.Fatal(err)
	}
	return lab.repo.Holds(items).Of(it)
}

// logged counts the lines logged with msg.
func (lab *agentLab) logged(msg string) int { return strings.Count(lab.logText(), `msg="`+msg+`"`) }

// ADR-0134: at each look flai serve asks the agent of each story in progress
// that holds a ready story on overlap alone about the hold, once per pair
// while the held story stays in ready, the in-progress limit full or not:
// a second look writes nothing new.
func TestAHoldOnOverlapAloneIsAskedAboutOncePerPair(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limit(1)
	holder := lab.readyTouching("Holder", "flai/cmd")
	lab.move(holder, workitem.InProgress)
	held := lab.readyTouching("Held", "flai/cmd/serve.go")
	lab.l.look(ctx, false)
	cs, err := messages.For(lab.repo, held)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 1 || cs[0].From != held || cs[0].To != holder || !slices.Equal(cs[0].About, []string{"flai/cmd/serve.go"}) {
		t.Fatalf("one conversation from %s to %s about the overlap: %+v", held, holder, cs)
	}
	if got := lab.asks(held); len(got) != 1 || got[holder] != 1 {
		t.Fatalf("asks: %v", got)
	}
	if n := lab.logged("hold asked about"); n != 1 || !strings.Contains(lab.logText(), `msg="hold asked about" component=serve project=t held=`+held+" holder="+holder+" conversation="+cs[0].ID) {
		t.Errorf("logged %d asks:\n%s", n, lab.logText())
	}
	lab.l.look(ctx, false)
	if got := lab.asks(held); len(got) != 1 || got[holder] != 1 {
		t.Errorf("a second look asked again: %v", got)
	}
	if again, _ := messages.Get(lab.repo, cs[0].ID); len(again.Entries()) != len(cs[0].Entries()) {
		t.Errorf("a second look wrote on %s: %d entries, then %d", cs[0].ID, len(cs[0].Entries()), len(again.Entries()))
	}
	if n := lab.logged("hold asked about"); n != 1 {
		t.Errorf("logged %d asks after two looks", n)
	}
	if lab.run(held) != nil {
		t.Errorf("a held story was started: %+v", lab.run(held))
	}
}

// ADR-0134: a story held by after:, or by a story with no touches, or one
// whose own claim is empty, is held on more than overlap and is not asked
// about; nor is a story held only by one whose agent was started and is
// still in ready.
func TestNoAskForAHoldThatIsNotOnOverlapAlone(t *testing.T) {
	ctx := context.Background()
	t.Run("after", func(t *testing.T) {
		lab := newAgentLab(t)
		holder := lab.readyTouching("Holder", "flai/cmd")
		lab.move(holder, workitem.InProgress)
		st, err := lab.repo.Get(lab.backlog("Waits", nil, "flai/cmd/serve.go"))
		if err != nil {
			t.Fatal(err)
		}
		st.After = []string{holder}
		if err := lab.repo.Save(st); err != nil {
			t.Fatal(err)
		}
		lab.toReady(st.ID)
		if h := lab.heldNow(st.ID); h == nil || h.Code != workitem.HoldAfter {
			t.Fatalf("held by after: %+v", h)
		}
		lab.l.look(ctx, false)
		if got := lab.asks(st.ID); len(got) != 0 {
			t.Errorf("asked about a story held by after: %v", got)
		}
	})
	t.Run("no touches", func(t *testing.T) {
		lab := newAgentLab(t)
		bare := lab.readyTouching("Bare", []string{}...)
		lab.move(bare, workitem.InProgress)
		held := lab.readyTouching("Held", "flai/cmd/serve.go")
		if h := lab.heldNow(held); h == nil || h.Code != workitem.HoldNoTouches {
			t.Fatalf("held by a story with no touches: %+v", h)
		}
		lab.l.look(ctx, false)
		if got := lab.asks(held); len(got) != 0 {
			t.Errorf("asked about a story held by one with no touches: %v", got)
		}
	})
	t.Run("a holder still ready", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.limit(3)
		lab.hold()
		first := lab.readyTouching("First", "flai/cmd")
		held := lab.readyTouching("Held", "flai/cmd/serve.go")
		lab.l.look(ctx, false)
		waitFor(t, "the first story's agent runs", func() bool { return lab.run(first).live() })
		lab.l.look(ctx, false)
		if lab.run(held) != nil {
			t.Fatalf("started a story held by one whose agent started: %+v", lab.run(held))
		}
		if got := lab.asks(held); len(got) != 0 {
			t.Errorf("asked a story still in ready: %v", got)
		}
		if n := lab.logged("hold not asked about"); n != 0 {
			t.Errorf("warned %d times", n)
		}
		lab.release(first)
		waitFor(t, "it ends", func() bool { return !lab.run(first).live() })
	})
}

// ADR-0134: an ask that cannot be written is warned of with the held and
// holding stories and the error, once until the error changes, and the look
// goes on.
func TestAnAskThatCannotBeWrittenIsWarnedOfOnce(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limit(3)
	lab.hold()
	holder := lab.readyTouching("Holder", "flai/cmd")
	lab.move(holder, workitem.InProgress)
	held := lab.readyTouching("Held", "flai/cmd/serve.go")
	clear := lab.readyTouching("Clear", "docs/clear")
	// a file where the conversations' folder goes: no conversation can be written
	if err := os.WriteFile(filepath.Join(lab.root, "wip", messages.Folder), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	if n := lab.logged("hold not asked about"); n != 1 || !strings.Contains(lab.logText(), `msg="hold not asked about" component=serve project=t held=`+held+" holder="+holder+" err=") {
		t.Errorf("warned %d times:\n%s", n, lab.logText())
	}
	waitFor(t, "the look went on to the clear story", func() bool { return lab.run(clear).live() })
	lab.release(clear)
	waitFor(t, "it ends", func() bool { return !lab.run(clear).live() })
}

// ADR-0134: a story held on overlap alone by two stories in progress is asked
// about of each, with the paths each holds it on.
func TestAHoldByTwoIsAskedAboutOfEach(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limit(3)
	a := lab.readyTouching("A", "flai/cmd/a.go")
	lab.move(a, workitem.InProgress)
	b := lab.readyTouching("B", "docs/guide.md")
	lab.move(b, workitem.InProgress)
	held := lab.readyTouching("Held", "flai/cmd", "docs/guide.md")
	lab.l.look(ctx, false)
	if got := lab.asks(held); len(got) != 2 || got[a] != 1 || got[b] != 1 {
		t.Fatalf("asks: %v", got)
	}
	cs, err := messages.For(lab.repo, held)
	if err != nil {
		t.Fatal(err)
	}
	about := map[string][]string{}
	for _, c := range cs {
		about[c.Other(held)] = c.About
	}
	if !slices.Equal(about[a], []string{"flai/cmd/a.go"}) || !slices.Equal(about[b], []string{"docs/guide.md"}) {
		t.Errorf("about: %v", about)
	}
}

// ADR-0134: once the holding story's agent shares the paths, the held story
// is started, and its agent's prompt names the conversation, the holder, the
// paths, and the split; a story started on no share is told of none.
func TestAStoryStartedOnAShareIsToldTheSplit(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limit(3)
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	claude := &manifest.Agent{Harness: harness.ClaudeCode}
	holder := lab.readyTouching("Holder", "flai/cmd")
	lab.move(holder, workitem.InProgress)
	id := lab.backlog("Held", claude, "flai/cmd/serve.go")
	lab.toReady(id)
	lab.l.look(ctx, false)
	cs, err := messages.For(lab.repo, id)
	if err != nil || len(cs) != 1 {
		t.Fatalf("asked: %v %+v", err, cs)
	}
	if lab.run(id) != nil {
		t.Fatalf("started before the share: %+v", lab.run(id))
	}
	split := "Holder changes the flags; Held adds the serve command below them."
	if _, err := messages.Share(lab.repo, messages.ShareOptions{ID: cs[0].ID, Story: holder, Author: "builder-" + holder, Paths: []string{"flai/cmd/serve.go"}, Split: split, Now: lab.now.Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "the held story's agent ran", func() bool { r := lab.run(id); return r != nil && !r.live() })
	got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
	for _, want := range []string{
		id + " works on a share (ADR-0134)",
		"On " + cs[0].ID + ", " + holder + "'s agent shared `flai/cmd/serve.go` with " + id + `, split so: "` + split + `".`,
		"Keep to the split",
		"Your first inbox lists " + cs[0].ID + " under messages",
		"message_reply (flai message reply " + cs[0].ID + " on the host)",
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the prompt lacks %q:\n%s", want, got)
		}
	}

	other := lab.backlog("Unshared", claude, "docs/unshared.md")
	lab.toReady(other)
	lab.l.look(ctx, false)
	waitFor(t, "the other story's agent ran", func() bool { r := lab.run(other); return r != nil && !r.live() })
	if got, _ := os.ReadFile(filepath.Join(lab.outDir, other+".txt")); !strings.Contains(string(got), "You are builder-"+other) || strings.Contains(string(got), "works on a share") {
		t.Errorf("a story started on no share is told of one:\n%s", got)
	}
}

// gatewayProvider is a provider whose key is in S0350_GATEWAY_KEY.
func gatewayProvider() *manifest.Provider {
	return &manifest.Provider{API: manifest.APIAnthropicMessages, BaseURL: "https://gateway.example.com", KeyEnv: "S0350_GATEWAY_KEY",
		Models: map[string]string{"haiku": "anthropic/claude-haiku-5"}}
}

// providerLab is an agentLab whose stories' agents run claude-code, its
// program the stub, on a harness that carries no provider until carry gives
// it one.
func providerLab(t *testing.T) *agentLab {
	t.Helper()
	lab := newAgentLab(t)
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	return lab
}

// carry has the lab's harness name carry the provider p (ADR-0369).
func (lab *agentLab) carry(name string, p *manifest.Provider) {
	h := lab.cfg.Harnesses[name]
	h.Provider = p
	lab.cfg.Harnesses[name] = h
}

// S-0350, ADR-0369 § 2, § 3: a story's agent on a harness that carries a
// provider is started with the provider's base URL and the key copied from
// flai serve's environment into the child's alone: the run records the
// harness's name as its provider, with the provider's non-secret values,
// and the key is in no run log, record, journal entry, or line flai serve
// logs. A manifest's retired providers change nothing.
func TestAHarnesssProviderKeyReachesItsAgentAlone(t *testing.T) {
	const key = "sk-sentinel-S0350-never-logged"
	t.Setenv("S0350_GATEWAY_KEY", key)
	lab := providerLab(t)
	p := gatewayProvider()
	p.SpendKeyEnv = "S0357_SPEND_KEY"
	lab.carry(harness.ClaudeCode, p)
	m, _ := os.ReadFile(filepath.Join(lab.root, manifest.File))
	if err := os.WriteFile(filepath.Join(lab.root, manifest.File), append(m, "providers:\n  gateway:\n    base_url: https://project.example.com\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	id := lab.readyWith("Through the gateway", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it ended", func() bool { r := lab.run(id); return r != nil && !r.live() })
	if got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt")); !strings.Contains(string(got), "gateway: https://gateway.example.com "+key+"\n") {
		t.Errorf("the agent was not given the harness's provider's URL and key:\n%s", got)
	}
	r := lab.run(id)
	if r.Provider != harness.ClaudeCode || r.KeyEnv != "S0350_GATEWAY_KEY" || r.ProviderAPI != manifest.APIAnthropicMessages || r.ProviderBaseURL != "https://gateway.example.com" ||
		r.SpendKeyEnv != "S0357_SPEND_KEY" || r.BudgetKey != "provider "+harness.ClaudeCode || r.PID == 0 || r.Error != "" {
		t.Errorf("run: %+v", r)
	}
	record, _ := os.ReadFile(lab.o.Dir.agents())
	for _, want := range []string{`"provider": "claude-code"`, `"key_env": "S0350_GATEWAY_KEY"`, `"provider_api": "anthropic-messages"`, `"provider_base_url": "https://gateway.example.com"`, `"spend_key_env": "S0357_SPEND_KEY"`} {
		if !strings.Contains(string(record), want) {
			t.Errorf("the start record lacks %s:\n%s", want, record)
		}
	}
	runLog, err := os.ReadFile(r.Log)
	if err != nil {
		t.Fatal(err)
	}
	for what, text := range map[string]string{"the run log": string(runLog), "serve/agents.json": string(record), "the journal": fmt.Sprintf("%+v", lab.entries()), "flai serve's log": lab.logText()} {
		if strings.Contains(text, key) {
			t.Errorf("%s holds the key:\n%s", what, text)
		}
	}
}

// mcpAskingHarness is the name of mcpAsking, an adapter that asks for the
// HTTP MCP server: claude-code's start, run by the stub, whose agent reaches
// the server over HTTP, as one in a container does (S-0506).
const mcpAskingHarness = "s0506-over-http"

type mcpAsking struct{ harness.Adapter }

func (mcpAsking) MCPOverHTTP() bool { return true }

// S-0506, ADR-0348: a start for an adapter that asks for the HTTP MCP server
// gets its URL, the one the server's state names, and a credential of its
// own in FLAI_MCP_URL and FLAI_MCP_TOKEN, in its environment alone: not its
// argv, run, record, journal, or flai serve's log. The credential is never
// the project's token (I-0416), each start's is another, and the run records
// its hash alone. A start for claude-code gets neither, not even the token
// flai serve was handed itself; and one that asks while the server is not
// running is refused, saying what to run.
func TestAnAdapterThatAsksIsHandedTheMCPServerByEnvironment(t *testing.T) {
	const handed, token, url = "handed-to-serve-sentinel", "mcp-token-sentinel-S0506", "http://127.0.0.1:4299/mcp"
	t.Setenv(MCPURLEnv, "http://serve.example.com/mcp")
	t.Setenv(MCPTokenEnv, handed)
	harness.Adapters[mcpAskingHarness] = mcpAsking{harness.Adapters[harness.ClaudeCode]}
	t.Cleanup(func() { delete(harness.Adapters, mcpAskingHarness) })
	lab := providerLab(t)
	lab.cfg.Harnesses[mcpAskingHarness] = harness.Host{Program: lab.stub}
	ctx := context.Background()
	cache := filepath.Join(lab.root, ".flai-cache")
	if err := os.MkdirAll(cache, 0o700); err != nil {
		t.Fatal(err)
	}

	asking := lab.readyOn("Over HTTP before the server", &manifest.Agent{Harness: mcpAskingHarness})
	lab.l.look(ctx, false)
	if r := lab.run(asking); r == nil || r.Outcome != OutcomeFailed || r.PID != 0 || !strings.Contains(r.Why, "not running") || !strings.Contains(r.Why, "**Start the MCP server**") || strings.Contains(r.Why, "flai mcp start") {
		t.Fatalf("started with no server: %+v", r)
	}

	state := fmt.Sprintf(`{"pid": %d, "url": %q, "updated": %q}`, os.Getpid(), url, time.Now().UTC().Format(time.RFC3339))
	if err := os.WriteFile(filepath.Join(cache, MCPStateFile), []byte(state), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, MCPTokenFile), []byte(token+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	asking = lab.readyOn("Over HTTP", &manifest.Agent{Harness: mcpAskingHarness})
	again := lab.readyOn("Over HTTP again", &manifest.Agent{Harness: mcpAskingHarness})
	stdio := lab.readyWith("On stdio", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.limit(5) // the refused start's story holds a place in progress
	lab.l.look(ctx, false)
	waitFor(t, "all ended", func() bool {
		a, g, s := lab.run(asking), lab.run(again), lab.run(stdio)
		return a != nil && !a.live() && g != nil && !g.live() && s != nil && !s.live()
	})
	credentials := map[string]string{}
	for _, id := range []string{asking, again} {
		got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
		args, _, _ := strings.Cut(string(got), "\n")
		credential := handedCredential(t, string(got), url)
		if strings.Contains(args, url) || strings.Contains(args, credential) {
			t.Errorf("%s: the asking adapter's agent was not handed the server by environment alone:\n%s", id, got)
		}
		if credential == token || credential == handed || !strings.HasPrefix(credential, "flai-run-") {
			t.Errorf("%s: the agent was handed %q, not a credential of its own (I-0416)", id, credential)
		}
		if r := lab.run(id); r.MCPCredentialHash == "" || r.MCPCredentialHash != mcphttp.CredentialHash(credential) {
			t.Errorf("%s: the run records %q, not the hash of the credential it was handed", id, r.MCPCredentialHash)
		}
		credentials[id] = credential
	}
	if credentials[asking] == credentials[again] {
		t.Errorf("two starts were handed one credential: %q", credentials[asking])
	}
	if got, _ := os.ReadFile(filepath.Join(lab.outDir, stdio+".txt")); !strings.Contains(string(got), "mcp: unset unset\n") {
		t.Errorf("claude-code's agent was handed the server:\n%s", got)
	}
	if r := lab.run(stdio); r.MCPCredentialHash != "" {
		t.Errorf("a run on stdio records a credential's hash: %q", r.MCPCredentialHash)
	}
	record, _ := os.ReadFile(lab.o.Dir.agents())
	for _, id := range []string{asking, again} {
		if !strings.Contains(string(record), `"mcp_credential_hash": "`+lab.run(id).MCPCredentialHash+`"`) {
			t.Errorf("serve/agents.json does not hold the hash of %s's credential:\n%s", id, record)
		}
	}
	texts := map[string]string{"serve/agents.json": string(record), "the journal": fmt.Sprintf("%+v", lab.entries()), "flai serve's log": lab.logText()}
	for _, id := range []string{asking, again, stdio} {
		r := lab.run(id)
		runLog, _ := os.ReadFile(r.Log)
		texts["the run log of "+id], texts["the run of "+id] = string(runLog), fmt.Sprintf("%+v", *r)
	}
	for what, text := range texts {
		for _, secret := range []string{token, handed, credentials[asking], credentials[again]} {
			if strings.Contains(text, secret) {
				t.Errorf("%s holds the secret %q:\n%s", what, secret, text)
			}
		}
	}
}

// handedCredential is the FLAI_MCP_TOKEN the stub agent wrote it was handed,
// from got, its output, beside url, the FLAI_MCP_URL it was handed.
func handedCredential(t *testing.T, got, url string) string {
	t.Helper()
	for line := range strings.Lines(got) {
		if rest, ok := strings.CutPrefix(strings.TrimSuffix(line, "\n"), "mcp: "+url+" "); ok {
			return rest
		}
	}
	t.Fatalf("the agent was not handed the server at %s:\n%s", url, got)
	return ""
}

// S-0897, ADR-0348: RunWithCredential finds the current run whose recorded
// hash is the one asked for, a story's agent's, a planner's, the
// orchestrator's, the analyzer's, the curator's, or a defined role's, and no
// run for a hash no current run records, one only a past run records, or an
// empty one.
func TestRunWithCredentialFindsTheCurrentRunThatRecordsTheHash(t *testing.T) {
	hash := func(s string) string { return mcphttp.CredentialHash("flai-run-" + s) }
	story := &AgentRun{Story: "S-0001", Agent: "agent-S-0001", MCPCredentialHash: hash("story")}
	stdio := &AgentRun{Story: "S-0002", Agent: "agent-S-0002"}
	planner := &AgentRun{Item: "E-0001", Agent: "planner-E-0001", MCPCredentialHash: hash("planner")}
	orchestrator := &AgentRun{Agent: workitem.ActivityOrchestrator, MCPCredentialHash: hash("orchestrator")}
	analyzer := &AgentRun{Agent: workitem.ActivityAnalyzer, Focus: "risk", MCPCredentialHash: hash("analyzer")}
	curator := &AgentRun{Agent: workitem.ActivityCurator, Role: conventions.RoleCurate, MCPCredentialHash: hash("curator")}
	role := &AgentRun{Agent: "reviewer-S-0001", RoleName: "reviewer", Item: "S-0001", MCPCredentialHash: hash("role")}
	st := AgentState{
		Stories:           map[string]*AgentRun{"S-0001": story, "S-0002": stdio},
		Plans:             map[string]*AgentRun{"E-0001": planner},
		Orchestrator:      orchestrator,
		Analyzer:          analyzer,
		Curator:           curator,
		Roles:             map[string]map[string]*AgentRun{"reviewer": {"S-0001": role}},
		PastOrchestrators: []*AgentRun{{Agent: workitem.ActivityOrchestrator, MCPCredentialHash: hash("past orchestrator")}},
		PastPlans:         []*AgentRun{{Item: "E-0001", MCPCredentialHash: hash("past planner")}},
		PastRoles:         map[string][]*AgentRun{"reviewer": {{RoleName: "reviewer", Item: "S-0001", MCPCredentialHash: hash("past role")}}},
	}
	for name, want := range map[string]*AgentRun{"story": story, "planner": planner, "orchestrator": orchestrator, "analyzer": analyzer, "curator": curator, "role": role} {
		if got := st.RunWithCredential(hash(name)); got != want {
			t.Errorf("the %s's hash found %+v", name, got)
		}
	}
	for _, h := range []string{"", hash("unknown"), hash("past orchestrator"), hash("past planner"), hash("past role"), mcphttp.CredentialHash("")} {
		if got := st.RunWithCredential(h); got != nil {
			t.Errorf("hash %q found %+v", h, got)
		}
	}
	if got := (AgentState{}).RunWithCredential(hash("story")); got != nil {
		t.Errorf("an empty state found %+v", got)
	}
}

// S-0350, ADR-0369: a story's agent on a harness whose provider's key
// variable is unset or empty in flai serve's environment, or whose api the
// harness cannot speak, is not started: the run fails as an adapter's
// refusal does, saying what to set on the harness, and no process is
// started.
func TestAStorysAgentIsRefusedAProviderItCannotHave(t *testing.T) {
	t.Setenv("S0350_GATEWAY_KEY", "sk-sentinel")
	t.Setenv("S0350_EMPTY_KEY", "")
	lab := providerLab(t)
	ctx := context.Background()
	for _, c := range []struct {
		what     string
		provider manifest.Provider
		want     []string
	}{
		{"unset", manifest.Provider{API: manifest.APIAnthropicMessages, BaseURL: "https://keyless.example.com", KeyEnv: "S0350_UNSET_KEY"},
			[]string{"the provider of harness claude-code reads its key from S0350_UNSET_KEY", "unset or empty in flai serve's environment", "in key_env on harness claude-code's page under Harnesses"}},
		{"empty", manifest.Provider{API: manifest.APIAnthropicMessages, BaseURL: "https://empty.example.com", KeyEnv: "S0350_EMPTY_KEY"},
			[]string{"S0350_EMPTY_KEY", "in key_env on harness claude-code's page under Harnesses"}},
		{"openai", manifest.Provider{API: manifest.APIOpenAIChat, BaseURL: "https://openai.example.com", KeyEnv: "S0350_GATEWAY_KEY"},
			[]string{"claude-code speaks anthropic-messages alone", "flai serve agent harness claude-code --api anthropic-messages"}},
	} {
		lab.cfg.Harnesses[harness.ClaudeCode] = harness.Host{Program: lab.stub, Provider: &c.provider}
		id := lab.readyWith("Through "+c.what, &manifest.Agent{Harness: harness.ClaudeCode})
		lab.l.look(ctx, false)
		r := lab.run(id)
		if r == nil || r.Outcome != OutcomeFailed || r.PID != 0 || r.Provider != harness.ClaudeCode || !strings.HasPrefix(r.Why, "could not be started: ") {
			t.Fatalf("%s: run %+v", c.what, r)
		}
		for _, want := range c.want {
			if !strings.Contains(r.Why, want) {
				t.Errorf("%s: %q does not say %q", c.what, r.Why, want)
			}
		}
		if _, err := os.Stat(filepath.Join(lab.outDir, id+".txt")); err == nil {
			t.Errorf("%s: the agent was started", c.what)
		}
		if j := lab.entries(); j[len(j)-1].Outcome != "failed" || !strings.Contains(j[len(j)-1].Detail, id+" could not be started") {
			t.Errorf("%s: journal %+v", c.what, j[len(j)-1])
		}
	}
	if strings.Contains(lab.logText(), "sk-sentinel") {
		t.Errorf("flai serve's log holds a key:\n%s", lab.logText())
	}
}

// I-0562: the error of a key's variable that is unset or empty carries the
// operators guide's reason for setting it in a shell, and no action, since no
// button can know the variable; neither it nor the reason holds a key.
func TestAKeysRefusalCarriesWhyItStaysInAShell(t *testing.T) {
	t.Setenv("S1071_EMPTY_KEY", "")
	t.Setenv("S1071_OTHER_KEY", "sk-sentinel")
	req := func(v string) harness.Request {
		return harness.Request{ProviderName: harness.Command, Provider: &manifest.Provider{KeyEnv: v}}
	}
	spec := harness.Start{EnvFrom: map[string]string{"CHILD_KEY": "S1071_OTHER_KEY"}}
	_, unset := providerKeys(req("S1071_UNSET_KEY"), spec, os.LookupEnv)
	_, empty := providerKeys(req("S1071_EMPTY_KEY"), spec, os.LookupEnv)
	_, _, spend := spendOf(&spendRecord{Provider: "gateway", KeyEnv: "S1071_OTHER_KEY", SpendKeyEnv: "S1071_UNSET_KEY"})
	for what, err := range map[string]error{"unset": unset, "empty": empty, "spend": spend} {
		if err == nil || strings.Contains(err.Error(), "sk-sentinel") {
			t.Errorf("%s: %v, want a refusal with no key in it", what, err)
		}
		if got := actions.ShellStepOf(err); got != actions.ShellKey {
			t.Errorf("%s: carries %+v, want %+v", what, got, actions.ShellKey)
		}
		var carried interface{ Actions() []actions.Action }
		if errors.As(err, &carried) {
			t.Errorf("%s: carries %+v, want no action", what, carried.Actions())
		}
	}
	if keys, err := providerKeys(req("S1071_OTHER_KEY"), spec, os.LookupEnv); err != nil || !slices.Equal(keys, []string{"CHILD_KEY=sk-sentinel"}) {
		t.Errorf("a key that is set: %q, %v", keys, err)
	}
}

// ADR-0369 § 4: a story's agent that names a provider, which ADR-0369
// retires, is refused before anything runs, even on a harness that carries
// a provider of its own: the refusal names the command that sets the
// retired provider's values on the harness, the host's entry with the
// manifest's base_url laid over, and how to remove the key, the story's and
// the manifest's default agent's; one whose provider has no entry anywhere
// is advised with placeholders.
func TestAStartWhoseAgentNamesAProviderIsRefusedWithTheHarnessThatReplacesIt(t *testing.T) {
	t.Setenv("S0350_GATEWAY_KEY", "sk-sentinel")
	lab := providerLab(t)
	lab.carry(harness.ClaudeCode, gatewayProvider())
	lab.cfg.RetiredProviders = map[string]manifest.Provider{"litellm": {API: manifest.APIAnthropicMessages, BaseURL: "https://host.example.com", KeyEnv: "LITELLM_KEY", SpendKeyEnv: "LITELLM_MASTER"}}
	m, _ := os.ReadFile(filepath.Join(lab.root, manifest.File))
	if err := os.WriteFile(filepath.Join(lab.root, manifest.File), append(m, "agent:\n  provider: litellm\nproviders:\n  litellm:\n    base_url: https://project.example.com\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, c := range []struct {
		provider string
		want     []string
	}{
		{"litellm", []string{
			manifest.HarnessAdvice(harness.ClaudeCode, manifest.Provider{API: manifest.APIAnthropicMessages, BaseURL: "https://project.example.com", KeyEnv: "LITELLM_KEY", SpendKeyEnv: "LITELLM_MASTER"}),
			"flai serve agent harness claude-code --api anthropic-messages --base-url https://project.example.com --key-env LITELLM_KEY --spend-key-env LITELLM_MASTER",
			`and provider from agent in system-flow.yaml`}},
		{"nowhere", []string{"flai serve agent harness claude-code --api <api> --base-url <url> --key-env <variable>"}},
	} {
		id := lab.readyWith("Through "+c.provider, &manifest.Agent{Harness: harness.ClaudeCode, Provider: c.provider})
		lab.l.look(ctx, false)
		r := lab.run(id)
		if r == nil || r.Outcome != OutcomeFailed || r.PID != 0 || r.Provider != "" || !strings.HasPrefix(r.Why, "could not be started: ") {
			t.Fatalf("%s: run %+v", c.provider, r)
		}
		want := append([]string{"the agent names provider " + c.provider + ", which ADR-0369 retires", "remove the key with flai edit " + id + ` --provider ""`}, c.want...)
		for _, w := range want {
			if !strings.Contains(r.Why, w) {
				t.Errorf("%s: %q does not say %q", c.provider, r.Why, w)
			}
		}
		if _, err := os.Stat(filepath.Join(lab.outDir, id+".txt")); err == nil {
			t.Errorf("%s: the agent was started", c.provider)
		}
	}
}

// S-0350, ADR-0369: a strategic agent's start reads its harness's provider,
// and is refused, as a story's agent's is: the planner, through the
// operator's command whose harness carries a provider, records it, and is
// refused while the key's variable is unset; a planner whose agent names a
// retired provider is refused, naming the manifest's key to remove.
func TestThePlannersProviderIsItsHarnesssAsAStorysAgentsIs(t *testing.T) {
	lab := planLab(t)
	command := lab.cfg.host(harness.Command)
	command.Provider = &manifest.Provider{API: manifest.APIOpenAIChat, BaseURL: "https://gateway.example.com", KeyEnv: "S0350_PLANNER_KEY"}
	lab.cfg.Harnesses = map[string]harness.Host{harness.Command: command}
	start := func(id string, agent *manifest.Agent) bool {
		lab.l.mu.Lock()
		defer lab.l.mu.Unlock()
		started, _ := lab.l.plan(context.Background(), lab.cfg, id, agent, TriggerAsked)
		return started
	}
	id := lab.epic.ID
	if start(id, nil) {
		t.Fatal("the planner was started without its provider's key")
	}
	r := lab.planRun(id)
	if r == nil || r.Outcome != OutcomeFailed || r.PID != 0 || r.Provider != harness.Command || !strings.Contains(r.Why, "S0350_PLANNER_KEY") || !strings.Contains(r.Why, "in key_env on harness command's page under Harnesses") {
		t.Fatalf("refused: %+v", r)
	}
	if j := lab.entries(); len(j) != 1 || j[0].Outcome != "failed" || !strings.Contains(j[0].Detail, "the planner for "+id+" could not be started") {
		t.Errorf("journal: %+v", j)
	}
	if _, err := os.Stat(filepath.Join(lab.outDir, "plan-"+id+".txt")); err == nil {
		t.Error("the planner was started")
	}

	t.Setenv("S0350_PLANNER_KEY", "sk-sentinel")
	m, _ := os.ReadFile(filepath.Join(lab.root, manifest.File))
	if err := os.WriteFile(filepath.Join(lab.root, manifest.File), append(m, "planning:\n  agent:\n    provider: gateway\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if start(id, &manifest.Agent{Provider: "gateway"}) {
		t.Fatal("the planner was started with an agent that names a retired provider")
	}
	if r := lab.planRun(id); r.Outcome != OutcomeFailed || !strings.Contains(r.Why, "the agent names provider gateway, which ADR-0369 retires") ||
		!strings.Contains(r.Why, "flai serve agent harness command --api <api>") || !strings.Contains(r.Why, "remove provider from planning.agent in system-flow.yaml") {
		t.Fatalf("refused: %+v", r)
	}

	if !start(id, nil) {
		t.Fatalf("not started with the key set: %+v", lab.planRun(id))
	}
	if r := lab.planRun(id); r.Provider != harness.Command || r.KeyEnv != "S0350_PLANNER_KEY" || r.ProviderBaseURL != "https://gateway.example.com" || r.PID == 0 {
		t.Errorf("run: %+v", r)
	}
	lab.given(id)
}

// S-0355, ADR-0131: what a harness cannot do refuses a story's agent unless
// the operator lifts it: roles without the guard unless guard none is set,
// which the start then says; a start without asking unless auto-approve is
// on or deny_protected is set; both refusals at once when both hold, each
// naming what lifts it. A harness that can do both is never refused.
// S-1056, ADR-0402: each refusal carries its step as an action, Run the
// roles unguarded (settings.harness, guard none) for the guard and Deny the
// protected paths (settings.harness, deny_protected) for the ask, and its
// words name no command; auto-approve, kept to a shell, carries none.
// I-0562: the ask's refusal carries the guide's reason for auto-approve
// beside its button, once when both hold, and the guard's alone none.
func TestStartAllowedWeighsWhatAHarnessCannotDo(t *testing.T) {
	none := harness.Adapters[harness.Command].Capabilities()
	claude := harness.Adapters[harness.ClaudeCode].Capabilities()
	roles := &manifest.Agent{Roles: map[string]manifest.Role{manifest.RoleVerify: {Model: "sonnet"}, manifest.RoleExplore: {Model: "haiku"}}}
	lift := func(l HarnessLifts) map[string]HarnessLifts { return map[string]HarnessLifts{harness.Command: l} }
	guardRefusal := "harness command cannot run flai guard, so the story's roles (explore, verify) cannot run; **Run the roles unguarded on command** runs them without it (guard none, ADR-0131)"
	askRefusal := "harness command cannot ask before a protected write, so flai serve does not start a story's agent on it; the project's auto-approve host action, which is turned on only in a shell, lifts this, or **Deny the protected paths on command** says your arguments for it deny them (deny_protected, ADR-0131)"
	unguarded := "its roles (explore, verify) run without flai guard (guard: none on harness command, ADR-0131)"
	openCode := harness.Adapters[harness.OpenCode].Capabilities()
	openCodeAskRefusal := strings.ReplaceAll(askRefusal, "command", "opencode")
	guardAct := map[string]any{"name": harness.Command, "guard": "none"}
	askAct := map[string]any{"name": harness.Command, "deny_protected": true}
	for _, c := range []struct {
		name      string
		harness   string
		caps      harness.Capabilities
		agent     *manifest.Agent
		cfg       AgentConfig
		unguarded string
		refused   string
		acts      []map[string]any
	}{
		{"roles without the guard", harness.Command, none, roles, AgentConfig{Lifts: lift(HarnessLifts{DenyProtected: true})}, "", guardRefusal, []map[string]any{guardAct}},
		{"roles with guard none", harness.Command, none, roles, AgentConfig{Lifts: lift(HarnessLifts{GuardNone: true, DenyProtected: true})}, unguarded, "", nil},
		{"no roles needs no guard", harness.Command, none, &manifest.Agent{Model: "m"}, AgentConfig{AutoApprove: true}, "", "", nil},
		{"no ask", harness.Command, none, nil, AgentConfig{}, "", askRefusal, []map[string]any{askAct}},
		{"no ask, auto-approve on", harness.Command, none, nil, AgentConfig{AutoApprove: true}, "", "", nil},
		{"no ask, deny_protected", harness.Command, none, nil, AgentConfig{Lifts: lift(HarnessLifts{DenyProtected: true})}, "", "", nil},
		{"another harness's lifts lift nothing", harness.Command, none, nil, AgentConfig{Lifts: map[string]HarnessLifts{harness.ClaudeCode: {DenyProtected: true}}}, "", askRefusal, []map[string]any{askAct}},
		{"neither", harness.Command, none, roles, AgentConfig{}, "", guardRefusal + "; and " + askRefusal, []map[string]any{guardAct, askAct}},
		{"claude-code with roles", harness.ClaudeCode, claude, roles, AgentConfig{}, "", "", nil},
		// S-0407: the flai-guard plugin guards opencode, so its roles run;
		// it still cannot ask, so only that refusal stands.
		{"opencode with roles, auto-approve on", harness.OpenCode, openCode, roles, AgentConfig{AutoApprove: true}, "", "", nil},
		{"opencode with roles, no ask", harness.OpenCode, openCode, roles, AgentConfig{}, "", openCodeAskRefusal, []map[string]any{{"name": harness.OpenCode, "deny_protected": true}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := startAllowed(c.harness, c.caps, c.agent, c.cfg)
			if c.refused != "" {
				if err == nil || err.Error() != c.refused || got != "" {
					t.Errorf("startAllowed = %q, %v; want refused with\n%s", got, err, c.refused)
				}
				for _, gone := range []string{"flai serve agent", "flai serve enable", "--guard", "--deny-protected"} {
					if err != nil && strings.Contains(err.Error(), gone) {
						t.Errorf("the refusal still names %q: %v", gone, err)
					}
				}
				var carried interface{ Actions() []actions.Action }
				if !errors.As(err, &carried) {
					t.Fatalf("%v carries no actions, want %v", err, c.acts)
				}
				var params []map[string]any
				for _, a := range carried.Actions() {
					if a.Method != "settings.harness" {
						t.Errorf("an action's method is %q, want settings.harness: %+v", a.Method, a)
					}
					params = append(params, a.Params)
				}
				if !reflect.DeepEqual(params, c.acts) {
					t.Errorf("the refusal carries %v, want %v", params, c.acts)
				}
				var step actions.ShellStep
				if strings.Contains(c.refused, "auto-approve") {
					step = actions.ShellAutoApprove
				}
				if got := actions.ShellStepOf(err); got != step {
					t.Errorf("the refusal carries the shell step %+v, want %+v", got, step)
				}
				return
			}
			if err != nil || got != c.unguarded {
				t.Errorf("startAllowed = %q, %v; want %q", got, err, c.unguarded)
			}
		})
	}
}

// S-0355, ADR-0131: a story on the command harness, which can neither run
// flai guard nor ask, is refused before its agent starts unless the
// operator lifts what it lacks: the refusal is the run's failure, in the
// journal and in the story's agent status as the dashboard's story page
// reads it, and no process is started. Lifted, it starts, and a start
// whose roles run unguarded says so in the journal and the log.
func TestACommandStartIsRefusedWhatItsHarnessCannotDo(t *testing.T) {
	ctx := context.Background()
	verify := &manifest.Agent{Roles: map[string]manifest.Role{manifest.RoleVerify: {Model: "sonnet"}}}
	refused := func(t *testing.T, lab *agentLab, id string, want ...string) {
		t.Helper()
		r := lab.run(id)
		if r == nil || r.Outcome != OutcomeFailed || r.PID != 0 || r.Harness != harness.Command || !strings.HasPrefix(r.Why, "could not be started: harness command cannot ") {
			t.Fatalf("run %+v", r)
		}
		a := Activity(context.Background(), lab.root, lab.state(), false)[id]
		if a.State != ActivityFailed {
			t.Errorf("the story's agent status: %+v", a)
		}
		for _, w := range want {
			if !strings.Contains(a.Why, w) {
				t.Errorf("the story's agent status %q does not say %q", a.Why, w)
			}
		}
		if j := lab.entries(); len(j) == 0 || j[len(j)-1].Outcome != "failed" || !strings.Contains(j[len(j)-1].Detail, "an agent for "+id+" could not be started: harness command cannot ") {
			t.Errorf("journal: %+v", j)
		}
		if _, err := os.Stat(filepath.Join(lab.outDir, id+".txt")); err == nil {
			t.Error("the agent was started")
		}
	}
	started := func(t *testing.T, lab *agentLab, id string) hostapi.Entry {
		t.Helper()
		waitFor(t, "it ended", func() bool { r := lab.run(id); return r != nil && r.PID != 0 && !r.live() })
		j := lab.entries()
		if len(j) == 0 || j[len(j)-1].Outcome != "done" || !strings.Contains(j[len(j)-1].Detail, "started stub-agent (command) for "+id) {
			t.Fatalf("journal: %+v", j)
		}
		return j[len(j)-1]
	}
	t.Run("roles without the guard are refused", func(t *testing.T) {
		lab := newAgentLab(t)
		id := lab.readyWith("Roles", verify)
		lab.l.look(ctx, false)
		refused(t, lab, id, "harness command cannot run flai guard", "roles (verify)", "**Run the roles unguarded on command**")
	})
	t.Run("roles with guard none start unguarded, and say so", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Lifts = map[string]HarnessLifts{harness.Command: {GuardNone: true, DenyProtected: true}}
		id := lab.readyWith("Roles unguarded", verify)
		lab.l.look(ctx, false)
		e := started(t, lab, id)
		said := "its roles (verify) run without flai guard (guard: none on harness command, ADR-0131)"
		if !strings.Contains(e.Detail, said) {
			t.Errorf("the journal does not say the roles run unguarded: %q", e.Detail)
		}
		if !strings.Contains(lab.logText(), `msg="agent started"`) || !strings.Contains(lab.logText(), `roles="`+said+`"`) {
			t.Errorf("the log does not say the roles run unguarded:\n%s", lab.logText())
		}
	})
	t.Run("without asking it is refused", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Lifts = nil
		id := lab.ready("No ask")
		lab.l.look(ctx, false)
		refused(t, lab, id, "harness command cannot ask before a protected write", "auto-approve host action", "**Deny the protected paths on command**")
	})
	t.Run("auto-approve on starts it", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Lifts, lab.cfg.AutoApprove = nil, true
		id := lab.ready("Auto-approved")
		lab.l.look(ctx, false)
		if e := started(t, lab, id); strings.Contains(e.Detail, "without flai guard") {
			t.Errorf("a start with no roles says they run unguarded: %q", e.Detail)
		}
	})
	t.Run("deny_protected starts it", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Lifts = map[string]HarnessLifts{harness.Command: {DenyProtected: true}}
		id := lab.ready("Denied")
		lab.l.look(ctx, false)
		started(t, lab, id)
	})
}

// S-0355, ADR-0131: a claude-code start, whose harness runs flai guard and
// asks, is unchanged with nothing lifted: a story with roles starts, and
// nothing says they run unguarded.
func TestAClaudeCodeStartIsUnchangedByWhatOtherHarnessesCannotDo(t *testing.T) {
	lab := newAgentLab(t)
	lab.cfg.Command, lab.cfg.Lifts, lab.cfg.AutoApprove = nil, nil, false
	lab.cfg.Flai = "/usr/local/bin/flai"
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	id := lab.readyWith("Worked by claude", &manifest.Agent{Harness: harness.ClaudeCode, Roles: map[string]manifest.Role{manifest.RoleVerify: {Harness: harness.ClaudeCode}}})
	lab.l.look(context.Background(), false)
	waitFor(t, "it ended", func() bool { r := lab.run(id); return r != nil && !r.live() })
	if r := lab.run(id); r.PID == 0 || r.Error != "" || r.Harness != harness.ClaudeCode {
		t.Fatalf("run: %+v", r)
	}
	j := lab.entries()
	if len(j) != 1 || j[0].Outcome != "done" || strings.Contains(j[0].Detail, "without flai guard") {
		t.Errorf("journal: %+v", j)
	}
	if strings.Contains(lab.logText(), "without flai guard") {
		t.Errorf("the log says the roles run unguarded:\n%s", lab.logText())
	}
}

// sendBack does what flai serve's forge pass does when a required check
// fails at commit on story's pull request (ADR-0167): it opens a thread on the
// story by flai serve and keeps the send back, made at at, in the story's
// pull request status. The story's move is the test's.
func (lab *agentLab) sendBack(story, commit string, at time.Time) *threads.Thread {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Pull request #12 of " + story + ": the required check ci failed", On: story, Author: forgeAuthor, Text: "The required check ci failed.", Now: at})
	if err != nil {
		lab.t.Fatal(err)
	}
	st, _, err := forge.ReadStatus(lab.repo.CacheDir(), story)
	if err != nil {
		lab.t.Fatal(err)
	}
	st.Story, st.PullRequest, st.HeadSHA = story, 12, commit
	st.SentBack = append(st.SentBack, forge.SendBack{Key: forge.CheckKey("ci", commit), Kind: forge.EventCheck, Name: "ci", Commit: commit, Thread: th.ID, At: at.UTC().Format(time.RFC3339)})
	if err := forge.WriteStatus(lab.repo.CacheDir(), st); err != nil {
		lab.t.Fatal(err)
	}
	return th
}

// backToInProgress moves story from review to in-progress, as flai does when
// it sends the story back.
func (lab *agentLab) backToInProgress(story string) {
	lab.t.Helper()
	st, _ := lab.repo.Get(story)
	if _, err := lab.repo.Transition(st, workitem.InProgress, sendBackBy, "the required check ci failed", lab.now); err != nil {
		lab.t.Fatal(err)
	}
}

// startedCount counts the agents the journal says were started.
func (lab *agentLab) startedCount() int {
	n := 0
	for _, e := range lab.entries() {
		if strings.HasPrefix(e.Detail, "started ") {
			n++
		}
	}
	return n
}

// S-0394, ADR-0167: a story flai sent back from review gets its agent started
// once, in its last session, told the thread, whatever room the in-progress
// limit leaves and without spending an automatic restart; a second look
// starts no second agent, and a later send back starts it again.
func TestAStorySentBackFromReviewGetsItsAgentOnce(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	lab.limit(1)
	lab.hold()
	id := lab.readyWith("Sent back", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	lab.move(id, workitem.Review)
	lab.release(id)
	waitFor(t, "it ends in review", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeWorked })
	lab.endedAgo(id, 3*time.Minute)
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))

	lab.backToInProgress(id)
	th := lab.sendBack(id, "abc1234def5678", time.Now().Add(-2*time.Minute))
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the send back", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	again := lab.run(id)
	if again.Agent != first.Agent || again.Session != first.Session || again.AutoRestarts != 0 || again.Answered != "" {
		t.Errorf("the same agent, in its session, spending no restart: %+v, first %+v", again, first)
	}
	out := filepath.Join(lab.outDir, id+".txt")
	waitFor(t, "the stub was told the thread", func() bool { got, _ := os.ReadFile(out); return strings.Contains(string(got), th.ID) })
	got, _ := os.ReadFile(out)
	for _, want := range []string{
		"flai sent " + id + " back from review to in-progress, on thread " + th.ID + ": the required check `ci` failed on abc1234def56 of pull request #12.",
		"thread_get (flai thread show " + th.ID + " on the host); your inbox lists it, awaiting you",
		"move " + id + " to review again; the move of " + id + " back to review resolves " + th.ID + " once its branch is at a new commit, refusing at the commit that failed, and flai serve pushes the fix",
		"--resume " + first.Session,
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the agent was given\n%s\nwithout %q", got, want)
		}
	}
	if j := lab.entries(); len(j) != 2 || !strings.Contains(j[1].Detail, "again for "+id+" as "+first.Agent+" in its session, flai having sent it back from review on "+th.ID) {
		t.Errorf("journal: %+v", j)
	}

	// a second look starts no second agent for the same send back
	lab.l.look(ctx, false)
	if r := lab.run(id); !r.same(again) || lab.startedCount() != 2 {
		t.Fatalf("started twice for one send back: %+v, journal %+v", r, lab.entries())
	}
	// the agent fixes the branch and moves the story to review again
	lab.move(id, workitem.Review)
	lab.release(id)
	waitFor(t, "it ends in review again", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeWorked })
	lab.l.look(ctx, false)
	if lab.startedCount() != 2 {
		t.Fatalf("started for a story in review: %+v", lab.entries())
	}

	// a later send back starts it again
	lab.endedAgo(id, 90*time.Second)
	lab.backToInProgress(id)
	later := lab.sendBack(id, "0123456789abcdef", time.Now().Add(-time.Minute))
	lab.l.look(ctx, false)
	waitFor(t, "it is started for the later send back", func() bool { return lab.run(id).SentBack == later.ID })
	if r := lab.run(id); r.Session != first.Session || lab.startedCount() != 3 {
		t.Errorf("the later send back: %+v, journal %+v", r, lab.entries())
	}
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// S-0394, ADR-0167: a story sent back with no run of its agent here is
// started in a new session, told to take the story up; one whose run failed
// after the send back is started for the send back, in its session, before
// flai serve would restart it on its own, and spends no automatic restart.
func TestAStorySentBackIsStartedAfreshOrBeforeARestart(t *testing.T) {
	ctx := context.Background()
	t.Run("no run, then a run without a session", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Command = nil
		lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
		id := lab.backlog("Begun elsewhere", &manifest.Agent{Harness: harness.ClaudeCode})
		lab.toReady(id)
		lab.move(id, workitem.InProgress)
		th := lab.sendBack(id, "abc1234", time.Now().Add(-time.Minute))
		// worked from a session of its own, which flai serve did not start:
		// nothing is started beside it
		lab.l.look(ctx, false)
		if r := lab.run(id); r != nil {
			t.Fatalf("a story flai serve never ran an agent for got one: %+v", r)
		}
		// a run from before sessions were kept, before the send back
		ago := time.Now().Add(-2 * time.Minute).UTC().Format(time.RFC3339)
		lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
			s.put(&AgentRun{Story: id, Agent: "builder-" + id, Started: ago, Ended: ago, Outcome: OutcomeWorked})
		})
		lab.l.look(ctx, false)
		waitFor(t, "it ends", func() bool { r := lab.run(id); return r != nil && r.SentBack != "" && !r.live() })
		r := lab.run(id)
		if r.SentBack != th.ID || r.Session == "" || r.Agent != "builder-"+id || r.AutoRestarts != 0 {
			t.Fatalf("run: %+v", r)
		}
		got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
		for _, want := range []string{
			"because flai sent it back from review to in-progress, on thread " + th.ID + ": the required check `ci` failed on abc1234 of pull request #12.",
			"This host has no session of its last agent to go on in.",
			"your first inbox lists it, awaiting you",
			"flai stream open " + id,
			"--session-id " + r.Session,
		} {
			if !strings.Contains(string(got), want) {
				t.Errorf("the agent was given\n%s\nwithout %q", got, want)
			}
		}
		if strings.Contains(string(got), "--resume") || strings.Contains(string(got), "story_start") {
			t.Errorf("a new session resumed, or was told to start the story:\n%s", got)
		}
		// One start. The stub ends with the story in progress, so flai serve
		// may journal the thread it opens for that as soon as it ends; that
		// entry is not a second start (S-0507, TH-0724).
		j := lab.entries()
		if len(j) == 0 || !strings.Contains(j[0].Detail, "in a new session, flai having sent it back from review on "+th.ID) {
			t.Errorf("journal: %+v", j)
		}
		for _, e := range j[min(1, len(j)):] {
			if strings.HasPrefix(e.Detail, "started ") {
				t.Errorf("started twice: %+v", j)
			}
		}
	})
	t.Run("a failed run from before the send back", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.AutoRestarts = 2
		// Held, so that the stub cannot end in progress before the same look
		// restarts what ended (restartEnded), which would start it again as
		// automatic restart 1 in place of the run for the send back (I-0226).
		lab.hold()
		id := lab.putEnded("Failed before", AgentRun{Outcome: OutcomeFailed, AutoRestarts: 1})
		lab.endedAgo(id, 2*time.Minute)
		th := lab.sendBack(id, "abc1234", time.Now().Add(-time.Minute))
		lab.l.look(ctx, false)
		waitFor(t, "it is started for the send back", func() bool { return lab.run(id).SentBack == th.ID })
		if r := lab.run(id); r.Session != "earlier" || r.AutoRestarts != 0 || !r.live() || lab.startedCount() != 1 {
			t.Errorf("run %+v, journal %+v", r, lab.entries())
		}
		lab.release(id)
		waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	})
}

// S-0394, ADR-0167: what a send back does not start an agent for.
func TestASentBackStorysAgentIsNotStartedWhenItShouldNotBe(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name string
		run  AgentRun
		ago  time.Duration // how long before now flai sent it back; its run started 2 minutes ago
		set  func(lab *agentLab, id string, th *threads.Thread)
	}{
		{"its thread is resolved", AgentRun{Outcome: OutcomeWorked}, time.Minute, func(lab *agentLab, _ string, th *threads.Thread) {
			if _, err := threads.Resolve(lab.repo, th.ID, "alex", "fixed by hand", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"its story is blocked", AgentRun{Outcome: OutcomeWorked}, time.Minute, func(lab *agentLab, id string, _ *threads.Thread) {
			st, _ := lab.repo.Get(id)
			if err := workitem.BlockItem(st, "the CI runner", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
			if err := lab.repo.Save(st); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"its story is still in review", AgentRun{Outcome: OutcomeWorked}, time.Minute, func(lab *agentLab, id string, _ *threads.Thread) {
			lab.move(id, workitem.Review)
		}},
		{"its run started after the send back", AgentRun{Outcome: OutcomeWorked}, 5 * time.Minute, nil},
		{"the operator stopped its run", AgentRun{Outcome: OutcomeStopped, Stopped: "2026-10-06T00:00:00Z"}, time.Minute, nil},
		{"the agent action is off", AgentRun{Outcome: OutcomeWorked}, time.Minute, func(lab *agentLab, _ string, _ *threads.Thread) { lab.cfg.Enabled = false }},
		{"its harness is the command and none is set", AgentRun{Outcome: OutcomeWorked}, time.Minute, func(lab *agentLab, id string, _ *threads.Thread) {
			lab.cfg.Command = nil
			lab.setAgent(id, &manifest.Agent{Harness: harness.Command}) // ADR-0261
		}},
		{"its agent runs elsewhere", AgentRun{Outcome: OutcomeWorked}, time.Minute, func(lab *agentLab, id string, _ *threads.Thread) {
			lab.setAgent(id, &manifest.Agent{Harness: harness.None}) // ADR-0242
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			id := lab.putEnded("Sent back", c.run)
			lab.endedAgo(id, 2*time.Minute)
			th := lab.sendBack(id, "abc1234", time.Now().Add(-c.ago))
			if c.set != nil {
				c.set(lab, id, th)
			}
			lab.l.look(ctx, false)
			if r := lab.run(id); r.Session != "earlier" || r.live() {
				t.Errorf("started: %+v", r)
			}
			if j := lab.entries(); len(j) != 0 {
				t.Errorf("journal: %+v", j)
			}
		})
	}
}

// queueBatch is the merge queue batch the lab's queue send backs fail.
const queueBatch = "20261019-220000"

// queueSendBack does what the merge queue's send back does when batch
// queueBatch fails with story at unit (ADR-0176): it opens a thread on the
// story by flai serve and records the story's outcome, failing at at, at a
// head of its branch. No pull request status is written. The story's move
// is the test's.
func (lab *agentLab) queueSendBack(story string, at time.Time) *threads.Thread {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Merge queue batch " + queueBatch + " fails with " + story + " at unit", On: story, Author: "flai serve",
		Text: "Merge queue batch " + queueBatch + " fails with " + story + " at unit.", Now: at})
	if err != nil {
		lab.t.Fatal(err)
	}
	lab.queueOutcome(story, mergequeue.OutcomeFailing, "sent back to in-progress: merge queue batch "+queueBatch+" fails with it at unit", at)
	return th
}

// queueOutcome records outcome, with detail, at at, as story's last in the
// merge queue's state.
func (lab *agentLab) queueOutcome(story, outcome, detail string, at time.Time) {
	lab.t.Helper()
	if _, err := mergequeue.Update(lab.repo.CacheDir(), func(s *mergequeue.State) error {
		s.RecordOutcome(mergequeue.Outcome{Story: story, Outcome: outcome, At: at.UTC(), Detail: detail, Base: "ba5e0000000000000000", Head: "fa11fa11fa11fa11"})
		return nil
	}); err != nil {
		lab.t.Fatal(err)
	}
}

// queueBackToInProgress moves story from review to in-progress, as flai does
// when the merge queue sends it back.
func (lab *agentLab) queueBackToInProgress(story string) {
	lab.t.Helper()
	st, _ := lab.repo.Get(story)
	if _, err := lab.repo.Transition(st, workitem.InProgress, sendBackBy, "merge queue batch "+queueBatch+" fails with "+story+" at 4e4e4e4e4e4e: unit failed", lab.now); err != nil {
		lab.t.Fatal(err)
	}
}

// S-0400, ADR-0176: a story the merge queue sent back gets its agent started
// once, in its last session, told the thread and that the queue batches it
// again once it is enqueued, with no pull request status at all; a second
// look starts no second agent, nor does one after that agent ended.
func TestAStoryTheMergeQueueSentBackGetsItsAgentOnce(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	lab.hold()
	id := lab.readyWith("Sent back by the queue", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	lab.move(id, workitem.Review)
	lab.release(id)
	waitFor(t, "it ends in review", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeWorked })
	lab.endedAgo(id, 3*time.Minute)
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))

	lab.queueBackToInProgress(id)
	th := lab.queueSendBack(id, time.Now().Add(-2*time.Minute))
	if files, _ := filepath.Glob(forge.StatusPath(lab.repo.CacheDir(), "*")); len(files) != 0 {
		t.Fatalf("pull request statuses %v, want none", files)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the send back", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	again := lab.run(id)
	if again.Agent != first.Agent || again.Session != first.Session || again.AutoRestarts != 0 || again.Answered != "" {
		t.Errorf("the same agent, in its session, spending no restart: %+v, first %+v", again, first)
	}
	out := filepath.Join(lab.outDir, id+".txt")
	waitFor(t, "the stub was told the thread", func() bool { got, _ := os.ReadFile(out); return strings.Contains(string(got), th.ID) })
	got, _ := os.ReadFile(out)
	for _, want := range []string{
		"flai sent " + id + " back from review to in-progress, on thread " + th.ID + ": merge queue batch " + queueBatch + " fails with it at unit.",
		"thread_get (flai thread show " + th.ID + " on the host); your inbox lists it, awaiting you",
		"move " + id + " to review again; the move of " + id + " back to review resolves " + th.ID + " once its branch is at a new commit, refusing at the commit that failed, and the merge queue batches it again once it is enqueued.",
		"--resume " + first.Session,
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the agent was given\n%s\nwithout %q", got, want)
		}
	}
	if strings.Contains(string(got), "pushes the fix") || strings.Contains(string(got), "sent back to in-progress: ") {
		t.Errorf("the agent was told of a push, or the outcome's prefix:\n%s", got)
	}
	if j := lab.entries(); len(j) != 2 || !strings.Contains(j[1].Detail, "again for "+id+" as "+first.Agent+" in its session, flai having sent it back from review on "+th.ID) {
		t.Errorf("journal: %+v", j)
	}

	// a second look starts no second agent for the same send back
	lab.l.look(ctx, false)
	if r := lab.run(id); !r.same(again) || lab.startedCount() != 2 {
		t.Fatalf("started twice for one send back: %+v, journal %+v", r, lab.entries())
	}
	// nor does one once that agent ended, the story still in progress
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	lab.l.look(ctx, false)
	if lab.startedCount() != 2 {
		t.Fatalf("started again for the send back its agent was started for: %+v", lab.entries())
	}
}

// S-0400, ADR-0176: what a merge queue send back does not start an agent for.
func TestAStoryTheMergeQueueSentBackIsNotStartedWhenItShouldNotBe(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name string
		ago  time.Duration // how long before now the queue sent it back; its run started 2 minutes ago
		set  func(lab *agentLab, id string, th *threads.Thread)
	}{
		{"its thread is resolved", time.Minute, func(lab *agentLab, _ string, th *threads.Thread) {
			if _, err := threads.Resolve(lab.repo, th.ID, "alex", "fixed by hand", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"its thread is not flai serve's", time.Minute, func(lab *agentLab, id string, th *threads.Thread) {
			if _, err := threads.Resolve(lab.repo, th.ID, "alex", "fixed by hand", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
			if _, err := threads.New(lab.repo, threads.NewOptions{Title: th.Title, On: id, Author: "builder-" + id, Text: "Is it?", Now: time.Now()}); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"its outcome is not failing", time.Minute, func(lab *agentLab, id string, _ *threads.Thread) {
			lab.queueOutcome(id, mergequeue.OutcomeLanded, "landed by merge queue batch "+queueBatch+" as alex", time.Now().Add(-30*time.Second))
		}},
		{"its story is blocked", time.Minute, func(lab *agentLab, id string, _ *threads.Thread) {
			st, _ := lab.repo.Get(id)
			if err := workitem.BlockItem(st, "the CI runner", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
			if err := lab.repo.Save(st); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"its story is in review again", time.Minute, func(lab *agentLab, id string, _ *threads.Thread) {
			lab.move(id, workitem.Review)
		}},
		{"its run started after the send back", 5 * time.Minute, nil},
		{"its agent runs elsewhere", time.Minute, func(lab *agentLab, id string, _ *threads.Thread) {
			lab.setAgent(id, &manifest.Agent{Harness: harness.None}) // ADR-0242
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			id := lab.putEnded("Sent back by the queue", AgentRun{Outcome: OutcomeWorked})
			lab.endedAgo(id, 2*time.Minute)
			th := lab.queueSendBack(id, time.Now().Add(-c.ago))
			if c.set != nil {
				c.set(lab, id, th)
			}
			lab.l.look(ctx, false)
			if r := lab.run(id); r.Session != "earlier" || r.live() || r.SentBack != "" {
				t.Errorf("started: %+v", r)
			}
			if j := lab.entries(); len(j) != 0 {
				t.Errorf("journal: %+v", j)
			}
		})
	}
	// the control: the same story, sent back a minute ago, is started
	lab := newAgentLab(t)
	id := lab.putEnded("Sent back by the queue", AgentRun{Outcome: OutcomeWorked})
	lab.endedAgo(id, 2*time.Minute)
	th := lab.queueSendBack(id, time.Now().Add(-time.Minute))
	lab.l.look(ctx, false)
	waitFor(t, "it is started for the send back", func() bool { return lab.run(id).SentBack == th.ID })
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// acceptSendBack opens the thread flai accept opens, by flai, when an
// acceptance of story stops on a conflict in cli/x.go it cannot settle
// (ADR-0248), at at. The story's move is the test's.
func (lab *agentLab) acceptSendBack(story string, at time.Time) *threads.Thread {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: storygit.SentBackTitle(storygit.Branch(story), "main", []string{"cli/x.go"}), On: story, Author: storygit.SentBackAuthor,
		Text: "The acceptance of " + story + " by alex stopped on conflicts in `cli/x.go`.", Now: at})
	if err != nil {
		lab.t.Fatal(err)
	}
	return th
}

// ADR-0248: a story an acceptance, whoever made it, sent back over a rebase
// it could not settle gets its agent started once, in its last session, told
// the thread and the paths, with words that name the acceptance and not the
// orchestrator; a second look starts no second agent. Once the story is back
// in review, flai serve resolves the thread, so that it holds the next
// acceptance no longer.
func TestAStoryAnAcceptanceSentBackGetsItsAgentOnce(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	lab.hold()
	id := lab.readyWith("Sent back by the acceptance", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	lab.move(id, workitem.Review)
	lab.release(id)
	waitFor(t, "it ends in review", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeWorked })
	lab.endedAgo(id, 3*time.Minute)
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))

	st, _ := lab.repo.Get(id)
	if _, err := lab.repo.Transition(st, workitem.InProgress, storygit.SentBackAuthor, "the rebase of story/"+id+" onto main stopped on conflicts in cli/x.go", lab.now); err != nil {
		t.Fatal(err)
	}
	th := lab.acceptSendBack(id, time.Now().Add(-2*time.Minute))
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the send back", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	again := lab.run(id)
	if again.Agent != first.Agent || again.Session != first.Session || again.AutoRestarts != 0 || again.Answered != "" {
		t.Errorf("the same agent, in its session, spending no restart: %+v, first %+v", again, first)
	}
	out := filepath.Join(lab.outDir, id+".txt")
	waitFor(t, "the stub was told the thread", func() bool { got, _ := os.ReadFile(out); return strings.Contains(string(got), th.ID) })
	got, _ := os.ReadFile(out)
	for _, want := range []string{
		"flai sent " + id + " back from review to in-progress, on thread " + th.ID + ": the acceptance of " + id + " found that story/" + id + " stopped rebasing onto main on conflicts in cli/x.go",
		"the thread says how to settle it in its worktree and sync it with flai stream sync " + id,
		"thread_get (flai thread show " + th.ID + " on the host)",
		"--resume " + first.Session,
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the agent was given\n%s\nwithout %q", got, want)
		}
	}

	// a second look starts no second agent for the same send back
	lab.l.look(ctx, false)
	if r := lab.run(id); !r.same(again) || lab.startedCount() != 2 {
		t.Fatalf("started twice for one send back: %+v, journal %+v", r, lab.entries())
	}

	// back in review, the thread is resolved by flai serve
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	st, _ = lab.repo.Get(id)
	if _, err := lab.repo.Transition(st, workitem.Review, "builder-"+id, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	resolved, err := threads.Get(lab.repo, th.ID)
	if err != nil {
		t.Fatal(err)
	}
	if entries := resolved.Entries(); resolved.Open() || entries[len(entries)-1].Author != forgeAuthor || !strings.Contains(entries[len(entries)-1].Text, id+" is back in review since") {
		t.Errorf("the thread is resolved by flai serve once the story is back in review: %s %+v", resolved.Status, entries)
	}
}

// I-0397: a story the operator sent back from review to in-progress by hand,
// with flai move or the dashboard, which opens the send back's thread by flai,
// gets its agent started once, in its last session, told who sent it back and
// the thread that holds why, with no words of an acceptance's rebase; its
// journal entry names the operator. Back in review, flai serve resolves the
// thread.
func TestAStorySentBackByHandGetsItsAgentToldWhoSentItBack(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.cfg.Command = nil
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
	lab.hold()
	id := lab.readyWith("Sent back by hand", &manifest.Agent{Harness: harness.ClaudeCode})
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	lab.move(id, workitem.Review)
	lab.release(id)
	waitFor(t, "it ends in review", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeWorked })
	lab.endedAgo(id, 3*time.Minute)
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))

	st, _ := lab.repo.Get(id)
	if _, err := lab.repo.Transition(st, workitem.InProgress, "alex", "the empty state is not drawn", lab.now); err != nil {
		t.Fatal(err)
	}
	th, err := sendback.Thread(lab.repo, id, sendback.ByHandTitle("alex", id, workitem.Review, workitem.InProgress),
		sendback.ByHandText("alex", id, workitem.Review, workitem.InProgress, "the empty state is not drawn"), time.Now().Add(-2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs for the send back", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
	if again := lab.run(id); again.Agent != first.Agent || again.Session != first.Session || again.AutoRestarts != 0 {
		t.Errorf("the same agent, in its session, spending no restart: %+v, first %+v", again, first)
	}
	out := filepath.Join(lab.outDir, id+".txt")
	waitFor(t, "the stub was told the thread", func() bool { got, _ := os.ReadFile(out); return strings.Contains(string(got), th.ID) })
	got, _ := os.ReadFile(out)
	for _, want := range []string{
		"alex sent " + id + " back from review to in-progress by hand; thread " + th.ID + " holds why",
		"thread_get (flai thread show " + th.ID + " on the host)",
		"ask on " + th.ID + " with the flai MCP tool thread_reply",
		"the move of " + id + " back to review resolves " + th.ID,
		"--resume " + first.Session,
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("the agent was given\n%s\nwithout %q", got, want)
		}
	}
	for _, not := range []string{"the acceptance of", "rebase", "accepted again", "pushes the fix"} {
		if strings.Contains(string(got), not) {
			t.Errorf("the agent of a story sent back by hand was told %q:\n%s", not, got)
		}
	}
	if j := lab.entries(); len(j) != 2 || !strings.Contains(j[1].Detail, "in its session, alex having sent it back from review by hand on "+th.ID) {
		t.Errorf("the journal names who sent it back by hand: %+v", j)
	}

	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	st, _ = lab.repo.Get(id)
	if _, err := lab.repo.Transition(st, workitem.Review, "builder-"+id, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	if resolved, err := threads.Get(lab.repo, th.ID); err != nil || resolved.Open() {
		t.Errorf("the thread is resolved by flai serve once the story is back in review: %v %+v", err, resolved)
	}
}

// ADR-0248: what an acceptance's send back does not start an agent for.
func TestAStoryAnAcceptanceSentBackIsNotStartedWhenItShouldNotBe(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name string
		ago  time.Duration // how long before now it was sent back; its run started 2 minutes ago
		set  func(lab *agentLab, id string, th *threads.Thread)
	}{
		{"its thread is resolved", time.Minute, func(lab *agentLab, _ string, th *threads.Thread) {
			if _, err := threads.Resolve(lab.repo, th.ID, "alex", "fixed by hand", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"its thread is not flai's", time.Minute, func(lab *agentLab, id string, th *threads.Thread) {
			if _, err := threads.Resolve(lab.repo, th.ID, "alex", "fixed by hand", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
			if _, err := threads.New(lab.repo, threads.NewOptions{Title: th.Title, On: id, Author: "builder-" + id, Text: "Is it?", Now: time.Now()}); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"its story is blocked", time.Minute, func(lab *agentLab, id string, _ *threads.Thread) {
			st, _ := lab.repo.Get(id)
			if err := workitem.BlockItem(st, "the CI runner", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
			if err := lab.repo.Save(st); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"its run started after the send back", 5 * time.Minute, nil},
		{"its agent runs elsewhere", time.Minute, func(lab *agentLab, id string, _ *threads.Thread) {
			lab.setAgent(id, &manifest.Agent{Harness: harness.None}) // ADR-0242
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			id := lab.putEnded("Sent back by the acceptance", AgentRun{Outcome: OutcomeWorked})
			lab.endedAgo(id, 2*time.Minute)
			th := lab.acceptSendBack(id, time.Now().Add(-c.ago))
			if c.set != nil {
				c.set(lab, id, th)
			}
			lab.l.look(ctx, false)
			if r := lab.run(id); r.Session != "earlier" || r.live() || r.SentBack != "" {
				t.Errorf("started: %+v", r)
			}
			if j := lab.entries(); len(j) != 0 {
				t.Errorf("journal: %+v", j)
			}
		})
	}
	// the control: the same story, sent back a minute ago, is started
	lab := newAgentLab(t)
	id := lab.putEnded("Sent back by the acceptance", AgentRun{Outcome: OutcomeWorked})
	lab.endedAgo(id, 2*time.Minute)
	th := lab.acceptSendBack(id, time.Now().Add(-time.Minute))
	lab.l.look(ctx, false)
	waitFor(t, "it is started for the send back", func() bool { return lab.run(id).SentBack == th.ID })
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
}

// ADR-0248: while the agent of a story an acceptance sent back still runs,
// no second one is started beside it; once it ends, the story's agent is
// started for the send back.
func TestAStoryAnAcceptanceSentBackWaitsForItsLiveRun(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	id := lab.ready("Sent back while its agent runs")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	lab.move(id, workitem.InProgress)
	// sent back in a later second than its run, still live, started
	th := lab.acceptSendBack(id, time.Now().Add(2*time.Second))
	lab.l.look(ctx, false)
	if r := lab.run(id); r.SentBack != "" || lab.startedCount() != 1 {
		t.Fatalf("started beside its live run: %+v, journal %+v", r, lab.entries())
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	lab.l.look(ctx, false)
	waitFor(t, "it is started for the send back once its run ended", func() bool { return lab.run(id).SentBack == th.ID })
	waitFor(t, "it ends again", func() bool { return !lab.run(id).live() })
}

// klusterSendBack has flai serve's kluster pass deploy story, in review with
// its branch at klHeadA, into the lab's kluster: the deploy fails at its
// deploy step or, with checks, passes and a checks run against the namespace
// fails. The pass sends the story back; it answers the thread it opened.
func (lab *agentLab) klusterSendBack(story string, checks bool) *threads.Thread {
	lab.t.Helper()
	m := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n" + klusterBlock
	config := filepath.Join(lab.root, "integration", "kluster.yaml")
	for _, err := range []error{
		os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), []byte(m), 0o644),
		os.MkdirAll(filepath.Dir(config), 0o755),
		os.WriteFile(config, []byte("name: t-int\nprovider: k3d\n"), 0o644),
		os.MkdirAll(lab.repo.WorktreePath(story), 0o755),
	} {
		if err != nil {
			lab.t.Fatal(err)
		}
	}
	fake := &fakeKluster{}
	title := checksFailureTitle(story)
	if !checks {
		title = klusterFailureTitle(story)
		fake.fail = func(string, string) error {
			return &kluster.StepError{Step: kluster.StepDeploy, ExitCode: 3, Err: errors.New("exit status 3")}
		}
	}
	o := Options{Logger: slog.New(slog.DiscardHandler), Git: &klusterHeads{root: lab.root, heads: map[string]string{story: klHeadA}}, Kluster: fake, Now: time.Now,
		Host: hostapi.Host{Enabled: func(action, root string) bool { return action == hostapi.ActionKluster && root == lab.root }}}
	if checks {
		cfg, _ := nsCheck(lab.t, 3)
		o.Dir = Dir(lab.t.TempDir())
		o.Checks = func(*workitem.Repo) (ChecksConfig, error) { return cfg, nil }
	}
	pass := newKlusterPass(o, Entry{Key: "t", Name: "t", Root: lab.root}, &sync.WaitGroup{})
	pass.look(context.Background())
	pass.drain(context.Background())
	th := klusterThread(lab.repo, story, title)
	if th == nil {
		lab.t.Fatalf("the kluster pass opened no thread titled %q on %s", title, story)
	}
	return th
}

// ADR-0254 §5a: a story flai serve's kluster pass sent back to in-progress,
// as flai, after its deploy or its checks run against its namespace failed,
// gets its agent started once, in its last session, told the thread, what
// failed, that it may ask for its own deploy before review, and that flai
// serve deploys it again in place only when that has not passed at its head
// (I-0357); a second look starts no second agent.
func TestAStoryTheKlusterSentBackGetsItsAgentOnce(t *testing.T) {
	for _, c := range []struct {
		name   string
		checks bool
		what   string
	}{
		{"deploy", false, "flai serve's kluster deploy of %s failed at the deploy step, at commit " + short(klHeadA)},
		{"checks", true, "flai serve's checks of %s against its kluster namespace ended failed, at the check golden, at commit " + short(klHeadA)},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			ctx := context.Background()
			lab.cfg.Command = nil
			lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
			lab.hold()
			id := lab.readyWith("Sent back by the kluster", &manifest.Agent{Harness: harness.ClaudeCode})
			lab.l.look(ctx, false)
			waitFor(t, "it runs", func() bool { return lab.run(id).live() })
			first := lab.run(id)
			lab.move(id, workitem.InProgress)
			lab.move(id, workitem.Review)
			lab.release(id)
			waitFor(t, "it ends in review", func() bool { r := lab.run(id); return !r.live() && r.Outcome == OutcomeWorked })
			lab.endedAgo(id, 3*time.Minute)
			_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))

			th := lab.klusterSendBack(id, c.checks)
			st, err := lab.repo.Get(id)
			if err != nil {
				t.Fatal(err)
			}
			if last := st.Transitions[len(st.Transitions)-1]; st.Status != workitem.InProgress || last.By != sendBackBy {
				t.Fatalf("%s is %s, last moved by %s; want it sent back to in-progress by %s", id, st.Status, last.By, sendBackBy)
			}
			lab.l.look(ctx, false)
			waitFor(t, "it runs for the send back", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
			again := lab.run(id)
			if again.Agent != first.Agent || again.Session != first.Session || again.AutoRestarts != 0 {
				t.Errorf("the same agent, in its session, spending no restart: %+v, first %+v", again, first)
			}
			out := filepath.Join(lab.outDir, id+".txt")
			waitFor(t, "the stub was told the thread", func() bool { got, _ := os.ReadFile(out); return strings.Contains(string(got), th.ID) })
			got, _ := os.ReadFile(out)
			for _, want := range []string{
				"flai sent " + id + " back from review to in-progress, on thread " + th.ID + ": " + fmt.Sprintf(c.what, id),
				"move " + id + " to review again; before that move, you may ask flai serve to deploy " + id + " at its committed head with the flai MCP tool kluster_deploy (flai kluster deploy " + id + " --job on the host)",
				"flai serve deploys " + id + " again in place only when its deploy, and its checks while the checks host action is on, have not passed at its head",
				"--resume " + first.Session,
			} {
				if !strings.Contains(string(got), want) {
					t.Errorf("the agent was given\n%s\nwithout %q", got, want)
				}
			}

			// a second look starts no second agent for the same send back
			lab.l.look(ctx, false)
			if r := lab.run(id); !r.same(again) || lab.startedCount() != 2 {
				t.Fatalf("started twice for one send back: %+v, journal %+v", r, lab.entries())
			}
			lab.release(id)
			waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
		})
	}
}

// blocks are story's blocked intervals as it stands on disk.
func (lab *agentLab) blocks(story string) []workitem.Block {
	lab.t.Helper()
	st, err := lab.repo.Get(story)
	if err != nil {
		lab.t.Fatal(err)
	}
	return st.Blocked
}

// S-0498, ADR-0205, I-0151: a story whose agent ended asking on a thread is
// blocked, the reason naming the thread, rather than idling in progress
// unmarked; it stays blocked while the question is open, and the answer
// closes the interval before it starts the agent again. The run that ends
// with no question open blocks nothing.
func TestAStoryWhoseAgentEndedAskingIsBlockedUntilTheAnswerStartsItAgain(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	id := lab.ready("Asks and idles")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	lab.move(id, workitem.InProgress)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: lab.run(id).Agent, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	if r := lab.run(id); r.Outcome != OutcomeAsked || r.Thread != th.ID {
		t.Fatalf("asked: %+v", r)
	}
	// endRun records the end before it writes the block (markAwaitingEnded),
	// so the run reads as ended a moment before the story reads as blocked
	// (I-0220).
	waitFor(t, "the story is blocked on "+th.ID+" rather than idling in progress", func() bool {
		b := lab.blocks(id)
		return len(b) == 1 && b[0].Until == "" && b[0].Reason == workitem.AwaitingOperatorReason(th.ID)
	})

	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	lab.l.look(ctx, false)
	if r, b := lab.run(id), lab.blocks(id); r.live() || len(b) != 1 || b[0].Until != "" {
		t.Fatalf("while the question is open: run %+v, blocked %+v", r, b)
	}

	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again", func() bool { return lab.run(id).live() })
	if r, b := lab.run(id), lab.blocks(id); r.Answered != th.ID || len(b) != 1 || b[0].Until == "" {
		t.Fatalf("its agent works blocked: run %+v, blocked %+v", r, b)
	}
	if b, u := lab.logged("story blocked awaiting the operator"), lab.logged("story unblocked: no thread on it awaits the operator"); b != 1 || u != 1 {
		t.Errorf("logged %d blocks and %d unblocks:\n%s", b, u, lab.logText())
	}
	lab.release(id)
	waitFor(t, "it ends again", func() bool { return !lab.run(id).live() })
	if r, b := lab.run(id), lab.blocks(id); r.Outcome != OutcomeFailed || len(b) != 1 || b[0].Until == "" {
		t.Errorf("ended with no question open: run %+v, blocked %+v", r, b)
	}
}

// S-0498, ADR-0205: a story blocked already when its agent ends asking is
// not blocked twice, and the interval an agent or the operator wrote stays
// open when the answer to the question starts its agent again (ADR-0108,
// ADR-0154). Nor is a story blocked twice for the same question judged again.
func TestAStoryBlockedAlreadyKeepsItsOwnIntervalThroughItsAgentsQuestion(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	id := lab.ready("Blocked and asks")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	lab.move(id, workitem.InProgress)
	st, _ := lab.repo.Get(id)
	if err := workitem.BlockItem(st, "the API key", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Save(st); err != nil {
		t.Fatal(err)
	}
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which key?", On: id, Author: lab.run(id).Agent, Text: "Staging or production?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	if r, b := lab.run(id), lab.blocks(id); r.Outcome != OutcomeAsked || r.Thread != th.ID || len(b) != 1 || b[0].Reason != "the API key" || b[0].Until != "" {
		t.Fatalf("blocked twice or not as it was: run %+v, blocked %+v", r, b)
	}
	again := *lab.run(id)
	if lab.l.endRun(&again, new(int)); len(lab.blocks(id)) != 1 {
		t.Fatalf("judged again, blocked %+v", lab.blocks(id))
	}

	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Staging.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again for the answer", func() bool { return lab.run(id).Answered == th.ID })
	if b := lab.blocks(id); len(b) != 1 || b[0].Reason != "the API key" || b[0].Until != "" {
		t.Errorf("the operator's interval was closed: %+v", b)
	}
	lab.release(id)
	waitFor(t, "it ends again", func() bool { return !lab.run(id).live() })
}

// S-0498, ADR-0205: a run that ended any other way than asking on an open
// question of its own blocks nothing: one that worked or failed, one that
// asked on a conversation with another story's agent alone, one whose
// question was answered before the end was judged, which is started again at
// once, and one whose story is not in progress.
func TestARunThatEndedWithoutAnOpenQuestionBlocksNothing(t *testing.T) {
	lab := newAgentLab(t)
	other := lab.inProgress("Other")
	started := time.Now().UTC().Add(-time.Minute)
	for _, c := range []struct {
		name    string
		outcome string
		set     func(id string)
	}{
		{"it failed", OutcomeFailed, func(string) {}},
		{"it worked", OutcomeWorked, func(id string) { lab.move(id, workitem.Review) }},
		{"it asked on a conversation alone", OutcomeAsked, func(id string) {
			if _, err := messages.Send(lab.repo, messages.SendOptions{From: id, To: other, Author: "builder-" + id, Text: "Which port do you bind?", Now: started.Add(10 * time.Second)}); err != nil {
				t.Fatal(err)
			}
		}},
		{"its question was answered before the end was judged", OutcomeAsked, func(id string) {
			th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: "builder-" + id, Text: "Eight or nine?", Now: started.Add(10 * time.Second)})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
				t.Fatal(err)
			}
		}},
		{"its story is in ready", OutcomeAsked, func(id string) {
			st, _ := lab.repo.Get(id)
			if _, err := lab.repo.Transition(st, workitem.Ready, "alex", "", lab.now); err != nil {
				t.Fatal(err)
			}
			if _, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: "builder-" + id, Text: "Eight or nine?", Now: started.Add(10 * time.Second)}); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			id := lab.inProgress(c.name)
			c.set(id)
			run := AgentRun{Story: id, Agent: "builder-" + id, Started: started.Format(time.RFC3339), Ended: time.Now().UTC().Format(time.RFC3339)}
			lab.l.endRun(&run, new(int))
			if run.Outcome != c.outcome {
				t.Fatalf("judged: %+v", run)
			}
			if b := lab.blocks(id); len(b) != 0 {
				t.Errorf("blocked %+v", b)
			}
		})
	}
	if n := lab.logged("story blocked awaiting the operator"); n != 0 {
		t.Errorf("logged %d blocks", n)
	}
}

// S-0498, ADR-0205, ADR-0410 § 3: the interval flai serve opened on a story
// whose agent ended asking is closed at the next look once its story is
// sent back to ready, where a blocked story is never started, and kept while
// the question awaits the operator, whether or not the last run is the one
// that asked. An interval an agent or the operator wrote is left alone.
func TestAStoryNoLongerWaitingOnItsAgentsQuestionIsUnblocked(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name   string
		reason func(thread string) string
		set    func(lab *agentLab, id string)
		open   bool
	}{
		{"sent back to ready", workitem.AwaitingOperatorReason, func(lab *agentLab, id string) {
			st, _ := lab.repo.Get(id)
			if _, err := lab.repo.Transition(st, workitem.Ready, "alex", "not yet", lab.now); err != nil {
				lab.t.Fatal(err)
			}
		}, false},
		{"its last run did not ask", workitem.AwaitingOperatorReason, func(lab *agentLab, id string) {
			lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.Stories[id].Outcome, s.Stories[id].Thread = OutcomeFailed, "" })
		}, true},
		{"still waiting in progress", workitem.AwaitingOperatorReason, func(*agentLab, string) {}, true},
		{"blocked by the operator and sent back", func(string) string { return "the API key" }, func(lab *agentLab, id string) {
			st, _ := lab.repo.Get(id)
			if _, err := lab.repo.Transition(st, workitem.Ready, "alex", "not yet", lab.now); err != nil {
				lab.t.Fatal(err)
			}
		}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			lab.cfg.Enabled = false // nothing is started: the look only releases
			id := lab.putEnded("Asked", AgentRun{Outcome: OutcomeAsked})
			th := lab.asksOn(id, time.Now().Add(-time.Minute))
			st, _ := lab.repo.Get(id)
			if err := workitem.BlockItem(st, c.reason(th.ID), time.Now()); err != nil {
				t.Fatal(err)
			}
			if err := lab.repo.Save(st); err != nil {
				t.Fatal(err)
			}
			c.set(lab, id)
			lab.l.look(ctx, false)
			if b := lab.blocks(id); len(b) != 1 || (b[0].Until == "") != c.open {
				t.Errorf("blocked %+v, want open %v", b, c.open)
			}
		})
	}
}

// opensToTheOperator opens a thread on story by author, asking the operator,
// and returns it.
func (lab *agentLab) opensToTheOperator(story, author, title string) *threads.Thread {
	lab.t.Helper()
	th, err := threads.New(lab.repo, threads.NewOptions{Title: title, On: story, Author: author, Text: "Operator: which way?", Now: time.Now().Add(-time.Minute)})
	if err != nil {
		lab.t.Fatal(err)
	}
	return th
}

// answers writes the operator's answer on thread.
func (lab *agentLab) answers(thread string) {
	lab.t.Helper()
	if _, err := threads.Reply(lab.repo, thread, "alex", "This way.", time.Now()); err != nil {
		lab.t.Fatal(err)
	}
}

// openBlock is the reason of story's open blocked interval on disk, and
// whether it has one.
func (lab *agentLab) openBlock(story string) (string, bool) {
	lab.t.Helper()
	return lab.storyNow(story).OpenBlock()
}

// S-1067 criterion 2, ADR-0410 § 3: a thread on a story in progress that
// awaits the operator, whoever opened it, here the orchestrator, blocks the
// story at the next look with the reason that names the thread, whether its
// agent runs or not, and the story stays in progress; the operator's answer
// releases the block at the next look.
func TestAThreadAwaitingTheOperatorBlocksAStoryInProgressUntilItIsAnswered(t *testing.T) {
	ctx := context.Background()
	t.Run("its agent runs", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		id := lab.ready("Runs while it awaits the operator")
		lab.l.look(ctx, false)
		waitFor(t, "it runs", func() bool { return lab.run(id).live() })
		lab.move(id, workitem.InProgress)
		th := lab.opensToTheOperator(id, "orchestrator", "Ship "+id+" behind a flag?")
		lab.l.look(ctx, false)
		if reason, open := lab.openBlock(id); !open || reason != workitem.AwaitingOperatorReason(th.ID) {
			t.Fatalf("blocked %q (open %v), want %q", reason, open, workitem.AwaitingOperatorReason(th.ID))
		}
		if it := lab.storyNow(id); it.Status != workitem.InProgress || !lab.run(id).live() {
			t.Fatalf("the story left progress or its agent stopped: %s, %+v", it.Status, lab.run(id))
		}
		lab.answers(th.ID)
		lab.l.look(ctx, false)
		if b := lab.blocks(id); len(b) != 1 || b[0].Until == "" || lab.storyNow(id).Status != workitem.InProgress {
			t.Errorf("not released by the answer: %+v", b)
		}
		lab.release(id)
		waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	})
	t.Run("no agent runs", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Enabled = false
		id := lab.inProgress("Awaits the operator with no agent")
		th := lab.opensToTheOperator(id, "orchestrator", "Ship "+id+" behind a flag?")
		lab.l.look(ctx, false)
		if reason, open := lab.openBlock(id); !open || reason != workitem.AwaitingOperatorReason(th.ID) {
			t.Fatalf("blocked %q (open %v), want %q", reason, open, workitem.AwaitingOperatorReason(th.ID))
		}
		lab.l.look(ctx, false)
		if b := lab.blocks(id); len(b) != 1 {
			t.Fatalf("blocked again at a second look: %+v", b)
		}
		lab.answers(th.ID)
		lab.l.look(ctx, false)
		if b := lab.blocks(id); len(b) != 1 || b[0].Until == "" {
			t.Errorf("not released by the answer: %+v", b)
		}
		if b, u := lab.logged("story blocked awaiting the operator"), lab.logged("story unblocked: no thread on it awaits the operator"); b != 1 || u != 1 {
			t.Errorf("logged %d blocks and %d releases:\n%s", b, u, lab.logText())
		}
	})
}

// S-1067 criterion 2, ADR-0410 § 3: what the awaiting block leaves alone. A
// thread that awaits the story's agent, the operator's own, blocks nothing; a
// block the agent wrote is kept, and none is written beside it, through the
// thread and its answer; and a story not in progress is not blocked. A send
// back of flai serve's, the forge's, the queue's, or the kluster's, blocks
// nothing either while flai wrote its newest entry; once the story's agent
// asks the operator on one, it blocks the story, until flai writes on it
// again. The thread at the limit of the agent's restarts, which awaits the
// operator, blocks it too (ADR-0410 §2).
func TestTheAwaitingBlockLeavesAloneWhatIsNotItsOwn(t *testing.T) {
	ctx := context.Background()
	t.Run("a thread that awaits the agent", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Enabled = false
		id := lab.inProgress("Asked by the operator")
		lab.opensToTheOperator(id, "alex", "Cover the empty case too")
		lab.l.look(ctx, false)
		if b := lab.blocks(id); len(b) != 0 {
			t.Errorf("blocked %+v", b)
		}
	})
	t.Run("a send back's thread of flai's, which asks the agent for a fix", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Enabled = false
		id := lab.inProgress("Sent back")
		lab.opensToTheOperator(id, storygit.SentBackAuthor, storygit.SentBackPrefix+id+" stopped in validate")
		lab.l.look(ctx, false)
		if b := lab.blocks(id); len(b) != 0 {
			t.Errorf("blocked on a send back's thread: %+v", b)
		}
	})
	t.Run("a send back's thread on which the agent asks the operator", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Enabled = false
		id := lab.inProgress("Sent back then asked")
		th := lab.opensToTheOperator(id, storygit.SentBackAuthor, storygit.SentBackPrefix+id+" stopped in validate")
		if _, err := threads.Reply(lab.repo, th.ID, "builder-"+id, "Operator: drop the empty case, or cover it?", time.Now()); err != nil {
			t.Fatal(err)
		}
		lab.l.look(ctx, false)
		if reason, open := lab.openBlock(id); !open || reason != workitem.AwaitingOperatorReason(th.ID) {
			t.Fatalf("blocked %q (open %v), want %q", reason, open, workitem.AwaitingOperatorReason(th.ID))
		}
		// flai writes on it again: it asks the agent for a fix once more
		if _, err := threads.Reply(lab.repo, th.ID, storygit.SentBackAuthor, "Sent back again: validate still stops.", time.Now()); err != nil {
			t.Fatal(err)
		}
		lab.l.look(ctx, false)
		if b := lab.blocks(id); len(b) != 1 || b[0].Until == "" {
			t.Errorf("not released once flai wrote the newest entry: %+v", b)
		}
	})
	// ADR-0410 §2, §3: the forge's, the merge queue's, and the kluster's
	// send backs ask the agent for a fix too
	for _, title := range []func(string) string{
		func(id string) string { return sendback.PullRequestTitle(1, id, "the required check build failed") },
		func(id string) string { return sendback.QueueTitle("20261019-160000", id, "unit") },
		sendback.PushFailureTitle, sendback.KlusterDeployTitle, sendback.KlusterChecksTitle,
	} {
		lab := newAgentLab(t)
		lab.cfg.Enabled = false
		id := lab.inProgress("Sent back by flai serve")
		th := lab.opensToTheOperator(id, sendback.ServeAuthor, title(id))
		lab.l.look(ctx, false)
		if b := lab.blocks(id); len(b) != 0 {
			t.Errorf("blocked on %q: %+v", th.Title, b)
		}
	}
	t.Run("the thread at the limit of the agent's restarts is the operator's", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Enabled = false
		id := lab.inProgress("Past its restarts")
		th := lab.opensToTheOperator(id, limitAuthor, sendback.RestartLimitTitle(id, "3 times"))
		lab.l.look(ctx, false)
		if reason, open := lab.openBlock(id); !open || reason != workitem.AwaitingOperatorReason(th.ID) {
			t.Errorf("blocked %q (open %v), want %q", reason, open, workitem.AwaitingOperatorReason(th.ID))
		}
	})
	t.Run("a block the agent wrote", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Enabled = false
		id := lab.inProgress("Blocked by its agent")
		it := lab.storyNow(id)
		if err := workitem.BlockItem(it, "waiting on the API key", time.Now()); err != nil {
			t.Fatal(err)
		}
		if err := lab.repo.Save(it); err != nil {
			t.Fatal(err)
		}
		th := lab.opensToTheOperator(id, "orchestrator", "Ship "+id+" behind a flag?")
		lab.l.look(ctx, false)
		lab.answers(th.ID)
		lab.l.look(ctx, false)
		if b := lab.blocks(id); len(b) != 1 || b[0].Reason != "waiting on the API key" || b[0].Until != "" {
			t.Errorf("the agent's block was not kept as it was: %+v", b)
		}
	})
	for _, state := range []string{workitem.Backlog, workitem.Ready, workitem.Review} {
		t.Run("a story in "+state, func(t *testing.T) {
			lab := newAgentLab(t)
			lab.cfg.Enabled = false
			id := lab.backlog("Not in progress", nil)
			switch state {
			case workitem.Ready:
				lab.toReady(id)
			case workitem.Review:
				lab.toReady(id)
				lab.move(id, workitem.InProgress)
				lab.move(id, workitem.Review)
			}
			lab.opensToTheOperator(id, "orchestrator", "Ship "+id+" behind a flag?")
			lab.l.look(ctx, false)
			if b := lab.blocks(id); len(b) != 0 {
				t.Errorf("blocked in %s: %+v", lab.storyNow(id).Status, b)
			}
		})
	}
}

// S-1067 criterion 2, ADR-0410 § 3: of two threads that await the operator
// on a story in progress, the block names the first; the answer to the
// other leaves it as it is, and the answer to the one it names closes the
// interval and opens one that names the other, which its answer closes.
func TestOfTwoThreadsAwaitingTheOperatorAnsweringOneLeavesTheStoryBlockedOnTheOther(t *testing.T) {
	ctx := context.Background()
	lab := newAgentLab(t)
	lab.cfg.Enabled = false
	id := lab.inProgress("Two questions")
	first := lab.opensToTheOperator(id, "orchestrator", "Ship "+id+" behind a flag?")
	second := lab.opensToTheOperator(id, "builder-"+id, "Which port?")
	third := lab.opensToTheOperator(id, "orchestrator", "Split "+id+"?")
	lab.l.look(ctx, false)
	if reason, _ := lab.openBlock(id); reason != workitem.AwaitingOperatorReason(first.ID) {
		t.Fatalf("blocked %q, want on %s", reason, first.ID)
	}
	lab.answers(third.ID)
	lab.l.look(ctx, false)
	if b := lab.blocks(id); len(b) != 1 || b[0].Until != "" {
		t.Fatalf("the answer to a thread it does not name changed the block: %+v", b)
	}
	lab.answers(first.ID)
	lab.l.look(ctx, false)
	b := lab.blocks(id)
	if len(b) != 2 || b[0].Until == "" || b[1].Until != "" || b[1].Reason != workitem.AwaitingOperatorReason(second.ID) {
		t.Fatalf("not blocked on %s once %s was answered: %+v", second.ID, first.ID, b)
	}
	if it := lab.storyNow(id); it.Status != workitem.InProgress {
		t.Fatalf("left progress: %s", it.Status)
	}
	lab.answers(second.ID)
	lab.l.look(ctx, false)
	if b := lab.blocks(id); len(b) != 2 || b[1].Until == "" {
		t.Errorf("not released once neither awaits the operator: %+v", b)
	}
	if n := lab.logged("story blocked awaiting the operator on another thread"); n != 1 {
		t.Errorf("logged %d moves to another thread:\n%s", n, lab.logText())
	}
}

// storyEvents are the agent events in the project's event log on story.
func (lab *agentLab) storyEvents(story string) []inbox.LoggedEvent {
	return inbox.AgentEventsOf(lab.repo, story, time.Time{})
}

// eventsAre says that the agent events on story, the one titled title,
// are one per change, to and why as want, in turn, each by the story's
// agent and of its role (S-0532). The launcher appends a run's end just
// after it records it, so they are waited for.
func (lab *agentLab) eventsAre(story, title string, want ...[2]string) {
	lab.t.Helper()
	var got []inbox.LoggedEvent
	waitFor(lab.t, fmt.Sprintf("%d agent events on %s", len(want), story), func() bool {
		got = lab.storyEvents(story)
		return len(got) >= len(want)
	})
	if len(got) != len(want) {
		lab.t.Fatalf("%d agent events on %s, want %d: %+v", len(got), story, len(want), got)
	}
	for i, e := range got {
		if e.ID != story || e.Type != workitem.Story || e.Title != title || e.By != "builder-"+story || e.Fields[inbox.FieldRole] != conventions.RoleStory ||
			e.To != want[i][0] || e.Fields[inbox.FieldWhy] != want[i][1] {
			lab.t.Errorf("event %d: %+v, want %s %q by builder-%s for %q", i+1, e, story, title, story, want[i])
		}
	}
}

// S-0532: a story's agent's run appends one agent event at its start and
// one at its end, ended for a run that worked or asked and failed for one
// that did not, each for the words its journal or judgement gives; a run
// judged again appends nothing more.
func TestAStorysAgentAppendsAnAgentEventAtItsStartAndItsEnd(t *testing.T) {
	ctx := context.Background()
	started := [2]string{inbox.AgentStarted, "it entered ready"}
	t.Run("worked is ended", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		id := lab.ready("Works")
		lab.l.look(ctx, false)
		waitFor(t, "it runs", func() bool { return lab.run(id).live() })
		lab.eventsAre(id, "Works", started)
		lab.move(id, workitem.InProgress)
		lab.move(id, workitem.Review)
		lab.release(id)
		waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
		lab.eventsAre(id, "Works", started, [2]string{inbox.AgentEnded, "ended with its work done"})
		// judged again, as a second end of the same run would
		again := *lab.run(id)
		lab.l.endRun(&again, again.Exit)
		lab.l.look(ctx, false)
		lab.eventsAre(id, "Works", started, [2]string{inbox.AgentEnded, "ended with its work done"})
	})
	t.Run("asked is ended", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.hold()
		id := lab.ready("Asks")
		lab.l.look(ctx, false)
		waitFor(t, "it runs", func() bool { return lab.run(id).live() })
		lab.move(id, workitem.InProgress)
		th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: lab.run(id).Agent, Text: "Eight or nine?", Now: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		lab.release(id)
		waitFor(t, "it ends asking", func() bool { return lab.run(id).Outcome == OutcomeAsked })
		lab.eventsAre(id, "Asks", started, [2]string{inbox.AgentEnded, "waiting for an answer to " + th.ID + ": Which port?"})
	})
	t.Run("ended with its story where it was is failed", func(t *testing.T) {
		lab := newAgentLab(t)
		id := lab.ready("Drops")
		lab.l.look(ctx, false)
		waitFor(t, "it ends", func() bool { r := lab.run(id); return r != nil && r.Ended != "" })
		lab.eventsAre(id, "Drops", started, [2]string{inbox.AgentFailed, "ended (exit 0) with " + id + " in ready"})
	})
	t.Run("a start that could not be made is failed", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.cfg.Command = []string{filepath.Join(lab.outDir, "no-such-program"), "{story}"}
		id := lab.ready("Cannot")
		lab.l.look(ctx, false)
		r := lab.run(id)
		if r == nil || r.Error == "" || !strings.HasPrefix(r.Why, "could not be started: ") {
			t.Fatalf("not recorded as failed to start: %+v", r)
		}
		lab.eventsAre(id, "Cannot", [2]string{inbox.AgentFailed, r.Why})
	})
}

// S-0532: a run whose process was gone when flai serve looked is settled as
// it ends, with one agent event; the next look appends nothing more.
func TestAnOrphanedRunSettledAtALookAppendsItsEndOnce(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	id := lab.ready("Orphan")
	lab.move(id, workitem.InProgress)
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	// started by a flai serve that was restarted while it ran
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		s.put(&AgentRun{Story: id, Agent: "builder-" + id, Started: time.Now().UTC().Format(time.RFC3339), PID: gone.Process.Pid, Session: "earlier"})
	})
	lab.l.look(ctx, false)
	if r := lab.run(id); r.live() || r.Outcome != OutcomeFailed {
		t.Fatalf("not settled: %+v", r)
	}
	want := [2]string{inbox.AgentFailed, "ended (an exit code nobody saw) with " + id + " in in-progress"}
	lab.eventsAre(id, "Orphan", want)
	lab.l.look(ctx, false)
	lab.eventsAre(id, "Orphan", want)
}

// S-0532: the started event says why the agent was started, in a short form
// of its journal entry's words, the reason that wins in the journal winning.
func TestAStartedEventSaysWhyTheAgentWasStarted(t *testing.T) {
	begun := &harness.Begun{By: "alex", At: "2026-10-28T09:00:00Z", Host: "elsewhere"}
	for _, c := range []struct {
		name  string
		story readyStory
		run   AgentRun
		want  string
	}{
		{"ready", readyStory{}, AgentRun{}, "it entered ready"},
		{"the operator's start", readyStory{Started: true}, AgentRun{}, "the operator started it"},
		{"past a hold", readyStory{Started: true, Past: []string{"S-0002 holds docs/a", "the limit is full"}}, AgentRun{}, "the operator started it, past S-0002 holds docs/a; the limit is full"},
		{"begun elsewhere", readyStory{Begun: begun}, AgentRun{}, "the operator started it here, begun by alex, who moved it to in-progress at 2026-10-28T09:00:00Z, on the host elsewhere"},
		{"the operator's restart", readyStory{Restart: "ended (exit 1) with S-0001 in in-progress"}, AgentRun{}, "the operator restarted it: its last agent ended (exit 1) with S-0001 in in-progress"},
		{"an automatic restart", readyStory{AutoRestarts: 1, Restart: "ended (exit 0) with S-0001 in in-progress"}, AgentRun{},
			"flai serve started it again on its own, automatic restart 1 of 2: its last agent ended (exit 0) with S-0001 in in-progress"},
		{"an answer", readyStory{}, AgentRun{Answered: "TH-0007"}, "started again in its session, TH-0007 answered"},
		{"a message", readyStory{}, AgentRun{Answered: "MS-0003"}, "started again in its session, for a message on MS-0003"},
		{"sent back, resumed", readyStory{Resume: &AgentRun{}}, AgentRun{SentBack: "TH-0009"}, "started again in its session, flai having sent it back from review on TH-0009"},
		{"sent back, new session", readyStory{}, AgentRun{SentBack: "TH-0009"}, "started again in a new session, flai having sent it back from review on TH-0009"},
		{"sent back by hand", readyStory{Resume: &AgentRun{}, SentBack: &harness.SentBack{ByHand: "alex"}}, AgentRun{SentBack: "TH-0009"}, "started again in its session, alex having sent it back from review by hand on TH-0009"},
		{"to commit", readyStory{Started: true, Commit: "/w/S-0001"}, AgentRun{}, "the operator started it to commit what its worktree holds"},
	} {
		if got := startWhy(c.story, &c.run, 2); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// usageLimitResult is Claude Code's recorded end of a run the API refused on
// the account's usage limit, I-0212's log cut short: its rate_limit_event,
// resetting at limitResetsAt, and its result on usage_limit_reached with
// status 429.
const usageLimitResult = "testdata/usage-limit-result.jsonl"

// limitResult is the log of a run that ended on the recorded refusal; with
// reset false its rate_limit_event is left out, so that the refusal names no
// reset time.
func limitResult(t *testing.T, reset bool) string {
	t.Helper()
	data, err := os.ReadFile(usageLimitResult)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if reset || !strings.Contains(line, `"type":"rate_limit_event"`) {
			lines = append(lines, line)
		}
	}
	return limitLog(t, lines...)
}

// cleanResult is the log of a run that ended on no limit.
func cleanResult(t *testing.T) string {
	t.Helper()
	return limitLog(t, streamCall("s", "m1", runStart, 999), streamFinal("Done.", 2000, 0.5))
}

// budgetClock pins the clock of the lab's launcher to *at, which the test
// moves, so that the recorded reset is still ahead of it.
func (lab *agentLab) budgetClock(at *time.Time) { lab.l.now = func() time.Time { return *at } }

// budget is the budget state of the runs on harness claude-code, which name
// no provider, at the launcher's clock, and whether it holds a start.
func (lab *agentLab) budget() (Budget, bool) {
	lab.t.Helper()
	b, held, err := lab.l.dir.budgetHeld(harness.ClaudeCode, lab.l.now())
	if err != nil {
		lab.t.Fatal(err)
	}
	return b, held
}

// budgetChanges are the kinds of the changes to the budget state the
// journal recorded, in order.
func (lab *agentLab) budgetChanges() []string {
	var kinds []string
	for _, e := range lab.entries() {
		if e.Method == "serve.budget" {
			kind, _, _ := strings.Cut(e.Detail, ":")
			kinds = append(kinds, kind)
		}
	}
	return kinds
}

// probing has run, on claude-code, go through as the budget state's probe,
// as the first start once its hold has passed does.
func (lab *agentLab) probing(run *AgentRun) {
	lab.t.Helper()
	if gate := lab.l.budgetStart(run); !gate.Go || !gate.Probe {
		lab.t.Fatalf("%s did not go as the probe: %+v", probeOf(lab.root, run).Work, gate)
	}
}

// heldUntil fails the test unless the budget state holds until until, for
// the reset the API reported when reset, else for backoff.
func (lab *agentLab) heldUntil(until time.Time, reset bool, backoff string) {
	lab.t.Helper()
	b, held := lab.budget()
	wantReset := time.Time{}
	if reset {
		wantReset = until
	}
	if !held || !b.Until.Equal(until) || !b.Reset.Equal(wantReset) || b.Backoff != backoff || b.Limit != "usage_limit_reached" || b.Status != 429 || b.Probe != nil {
		lab.t.Errorf("budget state %+v, held %v; want held until %s, reset %v, backoff %s", b, held, until, reset, backoff)
	}
}

// S-0534: a story's agent whose log ends on the recorded usage-limit refusal
// sets the budget state until the reset the API reported, once however often
// its end is settled, is recorded failed on the limit, and is not restarted
// on its own, its count of automatic restarts unchanged; one that failed
// otherwise is restarted as before. A probe that ends clean clears the state.
func TestAStorysAgentOnTheUsageLimitSetsTheBudgetStateAndIsNotRestarted(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	at := limitReset.Add(-time.Hour)
	lab.budgetClock(&at)
	lab.cfg.AutoRestarts = 2
	lab.claudeStub()
	id := lab.readyWith("Limited", &manifest.Agent{Harness: harness.ClaudeCode}) // on the provider the state holds
	lab.move(id, workitem.InProgress)
	one := 1
	run := AgentRun{Story: id, Agent: "builder-" + id, Harness: harness.ClaudeCode, Session: "limited", Started: at.Format(time.RFC3339), AutoRestarts: 1, Log: limitResult(t, true)}
	again := run
	lab.l.endRun(&run, &one)
	lab.l.endRun(&again, &one) // seen again, as at a look
	lab.heldUntil(limitReset, true, "5m0s")
	if got := lab.budgetChanges(); !slices.Equal(got, []string{"set the budget state"}) {
		t.Errorf("budget changes journalled: %q", got)
	}
	r := lab.run(id)
	if r.Outcome != OutcomeFailed || !r.UsageLimited || r.ResetsAt != limitResetsAt || r.Why != limitWhyText || r.AutoRestarts != 1 {
		t.Errorf("run = %+v; want failed on the limit, its count 1", r)
	}
	other := lab.putEnded("Failed otherwise", AgentRun{Outcome: OutcomeFailed, AutoRestarts: 1})

	at = at.Add(2 * time.Minute)
	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	if r := lab.run(id); r.Session != "limited" || r.live() || r.AutoRestarts != 1 || r.LimitThread != "" {
		t.Errorf("the limited story's run = %+v; want it left as it ended, its count 1", r)
	}
	if ths := lab.limitThreads(id); len(ths) != 0 {
		t.Errorf("%d threads at the restart limit opened", len(ths))
	}
	waitFor(t, "the other story's agent is restarted", func() bool { return lab.run(other).Session != "earlier" })
	if r := lab.run(other); r.AutoRestarts != 2 {
		t.Errorf("the other story's restart = %+v; want automatic restart 2", r)
	}
	lab.settle()

	at = limitReset
	probe := AgentRun{Story: id, Agent: "builder-" + id, Harness: harness.ClaudeCode, Session: "probe", Started: at.Format(time.RFC3339), Log: cleanResult(t)}
	lab.probing(&probe)
	zero := 0
	lab.l.endRun(&probe, &zero)
	if b, held := lab.budget(); held || b.Provider != "" {
		t.Errorf("budget state after the probe's clean end = %+v, held %v; want none", b, held)
	}
	if got := lab.budgetChanges(); !slices.Equal(got, []string{"set the budget state", "started a probe of the budget state", "cleared the budget state"}) {
		t.Errorf("budget changes journalled: %q", got)
	}
}

// claudeStub has the lab's stories that name claude-code run the stub as
// their harness's program, beside the command the others run.
func (lab *agentLab) claudeStub() {
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
}

// holdBudget sets the budget state of claude-code, as a run that ended on
// its usage limit does, held until until, with no probe.
func (lab *agentLab) holdBudget(until time.Time) {
	lab.t.Helper()
	b := Budget{Provider: harness.ClaudeCode, Limit: "usage_limit_reached", Status: 429, Since: until.Add(-time.Hour).UTC(), Until: until.UTC(), Backoff: budgetBackoffFirst.String()}
	if err := lab.l.dir.write(lab.l.dir.budgetFile(), map[string]Budget{harness.ClaudeCode: b}); err != nil {
		lab.t.Fatal(err)
	}
}

// clearBudget clears every budget state, as the probe's clean end does.
func (lab *agentLab) clearBudget() {
	lab.t.Helper()
	if err := lab.l.dir.write(lab.l.dir.budgetFile(), map[string]Budget{}); err != nil {
		lab.t.Fatal(err)
	}
}

// failedStarts are the journal's entries for a start that could not be made.
func (lab *agentLab) failedStarts() []hostapi.Entry {
	var out []hostapi.Entry
	for _, e := range lab.entries() {
		if e.Outcome == "failed" {
			out = append(out, e)
		}
	}
	return out
}

// S-0534, ADR-0209 §5: while the budget state holds claude-code, no ready
// story's agent on it is started, nor one that ended in progress, failed or
// on the limit: their runs stay as they ended, nothing is recorded or counted
// against agent.auto_restarts, the ready one waits saying why, and two looks
// log the held ones once; a story on another harness starts as before. Once
// the state clears, each is started at the next look: the one that ended on
// the limit spending no restart, its count as it was, and saying so.
func TestAHeldProviderStartsNoStorysAgentUntilItClears(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.cfg.AutoRestarts = 2
	lab.limit(10)
	lab.hold()
	claude := &manifest.Agent{Harness: harness.ClaudeCode}
	lab.holdBudget(time.Now().Add(time.Hour))
	ready := lab.readyWith("Ready on claude", claude)
	other := lab.ready("Ready on the command")
	early := lab.putEnded("Ended early", AgentRun{Outcome: OutcomeFailed, AutoRestarts: 1})
	lab.setAgent(early, claude)
	limited := lab.putEnded("Ended on the limit", AgentRun{Outcome: OutcomeFailed, AutoRestarts: 1, UsageLimited: true, Why: "ended on the usage limit (usage_limit_reached, 429)"})
	lab.setAgent(limited, claude)

	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	waitFor(t, "the story on the command is started", func() bool { return lab.run(other).live() })
	if r := lab.run(ready); r != nil {
		t.Errorf("the ready story on the held provider has a run: %+v", r)
	}
	for _, id := range []string{early, limited} {
		if r := lab.run(id); r.Session != "earlier" || r.AutoRestarts != 1 || r.LimitThread != "" || r.Error != "" {
			t.Errorf("%s's run = %+v; want it left as it ended, its count 1", id, r)
		}
		if ths := lab.limitThreads(id); len(ths) != 0 {
			t.Errorf("%d threads at the restart limit opened on %s", len(ths), id)
		}
	}
	if w := lab.state().Waiting; !strings.Contains(w, "held: claude-code usage limit (usage_limit_reached) until ") || !strings.Contains(w, "; it holds "+ready) {
		t.Errorf("waiting = %q; want the hold and the ready story it holds", w)
	}
	if f := lab.failedStarts(); len(f) != 0 || lab.startedCount() != 1 {
		t.Errorf("journal: %+v; want the command's story's start alone", lab.entries())
	}
	if n := lab.logged("agents not started: the budget state holds them"); n != 1 {
		t.Errorf("the held stories outside ready were logged %d times over two looks, want 1:\n%s", n, lab.logText())
	}
	if n := lab.said(ready); n != 1 {
		t.Errorf("the held ready story was logged %d times over two looks, want 1", n)
	}

	lab.clearBudget()
	lab.l.look(ctx, false)
	waitFor(t, "each held story's agent is started", func() bool {
		return lab.run(ready).live() && lab.run(early).live() && lab.run(limited).live()
	})
	if r := lab.run(early); r.AutoRestarts != 2 || r.Retry {
		t.Errorf("the early end's restart = %+v; want automatic restart 2", r)
	}
	if r := lab.run(limited); r.AutoRestarts != 1 || !r.Retry || r.Session == "earlier" {
		t.Errorf("the limited story's start = %+v; want a new session, its count 1, a retry", r)
	}
	var detail string
	for _, e := range lab.entries() {
		if strings.Contains(e.Detail, "again for "+limited) {
			detail = e.Detail
		}
	}
	if !strings.Contains(detail, "again for "+limited+" as builder-"+limited+" on its own, its last agent having ended on the usage limit, which no longer holds claude-code "+lab.stub+"; no automatic restart spent (pid ") {
		t.Errorf("the limited story's start was journalled as %q", detail)
	}
	events := lab.storyEvents(limited)
	if len(events) == 0 || events[len(events)-1].To != inbox.AgentStarted ||
		events[len(events)-1].Fields[inbox.FieldWhy] != "flai serve started it again on its own once the usage limit no longer held it, spending no automatic restart: its last agent ended on the usage limit (usage_limit_reached, 429)" {
		t.Errorf("the limited story's agent events: %+v", events)
	}
	if f := lab.failedStarts(); len(f) != 0 {
		t.Errorf("failed starts: %+v", f)
	}
	for _, id := range []string{ready, other, early, limited} {
		lab.release(id)
	}
}

// S-0534: a story in progress whose agent's question was answered, and one
// flai sent back from review, wait while the budget state holds their
// provider, with nothing recorded, and are started for the answer and the
// send back once it clears.
func TestAnAnsweredOrSentBackStoryWaitsForAHeldProvider(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.hold()
	claude := &manifest.Agent{Harness: harness.ClaudeCode}
	lab.holdBudget(time.Now().Add(time.Hour))
	asked := lab.putEnded("Asked", AgentRun{Outcome: OutcomeAsked})
	lab.setAgent(asked, claude)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: asked, Author: "builder-" + asked, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		r := *s.Stories[asked]
		r.Thread = th.ID
		s.put(&r)
	})
	back := lab.putEnded("Sent back", AgentRun{Outcome: OutcomeWorked})
	lab.setAgent(back, claude)
	lab.endedAgo(back, 3*time.Minute)
	sent := lab.sendBack(back, "abc1234def5678", time.Now().Add(-2*time.Minute))

	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	if r := lab.run(asked); r.Session != "earlier" || r.Outcome != OutcomeAsked || r.Answered != "" {
		t.Errorf("the answered story's run = %+v; want it left asking", r)
	}
	if r := lab.run(back); r.Session != "earlier" || r.SentBack != "" {
		t.Errorf("the sent back story's run = %+v; want it left as it ended", r)
	}
	if len(lab.entries()) != 0 {
		t.Errorf("journal: %+v; want nothing", lab.entries())
	}
	if n := lab.logged("agents not started: the budget state holds them"); n != 1 || !strings.Contains(lab.logText(), "stories=\""+asked+", "+back+"\"") {
		t.Errorf("the held stories were logged %d times, want once with both:\n%s", n, lab.logText())
	}

	lab.clearBudget()
	lab.l.look(ctx, false)
	waitFor(t, "both are started", func() bool { return lab.run(asked).live() && lab.run(back).live() })
	if r := lab.run(asked); r.Answered != th.ID || r.Session != "earlier" {
		t.Errorf("the answered story's start = %+v; want in its session, for %s", r, th.ID)
	}
	if r := lab.run(back); r.SentBack != sent.ID || r.Session != "earlier" {
		t.Errorf("the sent back story's start = %+v; want in its session, for %s", r, sent.ID)
	}
	lab.release(asked)
	lab.release(back)
}

// S-0534, ADR-0209 §5: once the hold has passed, the look starts exactly one
// story's agent on the provider, as the probe, its process recorded on it,
// and the others wait while it runs, saying so; its clean end clears the
// state, and the next look starts the rest.
func TestOnceTheHoldPassesOneStoryProbesAndTheRestWaitForIt(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.claudeStub()
	lab.limit(10)
	lab.hold()
	claude := &manifest.Agent{Harness: harness.ClaudeCode}
	lab.holdBudget(time.Now().Add(-time.Minute))
	first := lab.readyWith("First", claude)
	second := lab.readyWith("Second", claude)

	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	waitFor(t, "the first is started", func() bool { return lab.run(first).live() })
	if r := lab.run(second); r != nil {
		t.Fatalf("a second story was started beside the probe: %+v", r)
	}
	b, held := lab.budget()
	if r := lab.run(first); !held || b.Probe == nil || b.Probe.Work != first || b.Probe.PID != r.PID || b.Probe.Started != r.Started {
		t.Errorf("budget state %+v, held %v; want the first's run as its probe, its process recorded", b, held)
	}
	if w := lab.state().Waiting; !strings.Contains(w, "held: claude-code usage limit (usage_limit_reached), a probe running since ") || !strings.Contains(w, "; it holds "+second) {
		t.Errorf("waiting = %q; want the probe and the story it holds", w)
	}
	if got := lab.budgetChanges(); !slices.Equal(got, []string{"started a probe of the budget state"}) {
		t.Errorf("budget changes journalled: %q", got)
	}
	probed := false
	for _, e := range lab.entries() {
		probed = probed || strings.HasPrefix(e.Detail, "started ") && strings.Contains(e.Detail, "for "+first+" as builder-"+first) && strings.HasSuffix(e.Detail, "; the probe of the budget state of claude-code")
	}
	if !probed {
		t.Errorf("the probe's start does not say it probes: %+v", lab.entries())
	}
	starts := 0
	for _, e := range lab.entries() {
		if e.Method == "serve.agent" && strings.HasPrefix(e.Detail, "started ") {
			starts++
		}
	}
	if starts != 1 || len(lab.failedStarts()) != 0 {
		t.Errorf("journal: %+v; want the probe's start alone", lab.entries())
	}

	lab.release(first)
	waitFor(t, "the probe's clean end clears the state", func() bool { b, held := lab.budget(); return !held && b.Provider == "" })
	lab.l.look(ctx, false)
	waitFor(t, "the second is started", func() bool { return lab.run(second).live() })
	lab.release(second)
}

// S-0534: every project one flai serve serves reads the one budget state: a
// story's agent in one project that ends on the usage limit holds both
// projects' stories on its provider at their next look, and its clear starts
// both.
func TestTwoProjectsUnderOneServeFolderHoldOnOneState(t *testing.T) {
	one, two := newAgentLab(t), newAgentLab(t)
	ctx := context.Background()
	two.l.dir = one.l.dir
	claude := &manifest.Agent{Harness: harness.ClaudeCode}
	for _, lab := range []*agentLab{one, two} {
		lab.claudeStub()
		lab.limit(10)
		lab.hold()
	}
	limited := one.inProgress("Limited")
	one.setAgent(limited, claude)
	exit := 1
	run := AgentRun{Story: limited, Agent: "builder-" + limited, Harness: harness.ClaudeCode, Session: "limited", Started: time.Now().UTC().Format(time.RFC3339), Log: limitResult(t, false)}
	one.l.endRun(&run, &exit)
	if _, held := one.budget(); !held {
		t.Fatal("the run on the limit set no budget state")
	}
	inOne, inTwo := one.readyWith("Ready in one", claude), two.readyWith("Ready in two", claude)
	one.l.look(ctx, false)
	two.l.look(ctx, false)
	if one.run(inOne) != nil || two.run(inTwo) != nil || one.run(limited).Session != "limited" {
		t.Fatalf("started on the held provider: one %+v, two %+v, the limited story %+v", one.run(inOne), two.run(inTwo), one.run(limited))
	}
	for _, lab := range []*agentLab{one, two} {
		if w := lab.state().Waiting; !strings.Contains(w, "held: claude-code usage limit (usage_limit_reached) until ") {
			t.Errorf("waiting = %q; want the hold", w)
		}
	}

	one.clearBudget()
	one.l.look(ctx, false)
	two.l.look(ctx, false)
	waitFor(t, "both projects' stories are started", func() bool {
		return one.run(inOne).live() && two.run(inTwo).live() && one.run(limited).live()
	})
	one.release(inOne)
	one.release(limited)
	two.release(inTwo)
}

// openCodeRun is the stream the stub opencode replays: an opencode run
// --format json in the event shapes of OpenCode v1.19.5 (agent-adapters.md
// § The --format json events), two steps ending on stop, every event in
// session openCodeRunSession.
const (
	openCodeRun        = "testdata/opencode-run.jsonl"
	openCodeRunSession = "ses_1f2e3d4c5b6aQwErTyUiOpAsDf"
)

// openCodeStub has the lab's stories that name opencode run a stub opencode,
// with nothing lifted and auto-approve on: on each run it records its
// arguments, its FLAI_ and OPENCODE_ variables, and its directory under the
// lab's out folder, numbered from 0 per story, its arguments last, so that a
// run's arguments are there once all three are, replays openCodeRun on its
// output, and then waits as the lab's stub does.
func (lab *agentLab) openCodeStub() {
	lab.t.Helper()
	stream, err := filepath.Abs(openCodeRun)
	if err != nil {
		lab.t.Fatal(err)
	}
	stub := filepath.Join(lab.outDir, "opencode")
	script := "#!/bin/sh\n" +
		"trap 'touch \"" + lab.outDir + "/ended-$$\"; exit 143' TERM\n" +
		"n=$(ls \"" + lab.outDir + "\" | grep -c \"^$FLAI_STORY\\.args\\.\")\n" +
		"out=\"" + lab.outDir + "/$FLAI_STORY\"\n" +
		"env | grep -E '^(FLAI|OPENCODE)_' > \"$out.env.$n\"\n" +
		"pwd -P > \"$out.dir.$n\"\n" +
		"printf '%s\\0' \"$@\" > \"$out.argv\" && mv \"$out.argv\" \"$out.args.$n\"\n" +
		"cat \"" + stream + "\"\n" +
		"while [ -f \"" + lab.outDir + "/hold\" ] && [ ! -f \"" + lab.outDir + "/release-$FLAI_STORY\" ]; do sleep 0.05; done\n" +
		"touch \"" + lab.outDir + "/ended-$$\"\n"
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	lab.cfg.Command, lab.cfg.Lifts, lab.cfg.AutoApprove = nil, nil, true
	lab.cfg.Flai = "/usr/local/bin/flai"
	lab.cfg.Harnesses = map[string]harness.Host{harness.OpenCode: {Program: stub}}
}

// openCodeCall is what the stub opencode was given on one run.
type openCodeCall struct {
	args []string
	env  map[string]string
	dir  string
}

// openCodeCalls are the stub opencode's runs for story, in the order made.
func (lab *agentLab) openCodeCalls(story string) []openCodeCall {
	lab.t.Helper()
	var calls []openCodeCall
	for n := 0; ; n++ {
		file := func(what string) string { return filepath.Join(lab.outDir, fmt.Sprintf("%s.%s.%d", story, what, n)) }
		args, err := os.ReadFile(file("args"))
		if err != nil {
			return calls
		}
		env, err := os.ReadFile(file("env"))
		if err != nil {
			lab.t.Fatal(err)
		}
		dir, err := os.ReadFile(file("dir"))
		if err != nil {
			lab.t.Fatal(err)
		}
		call := openCodeCall{args: strings.Split(strings.TrimSuffix(string(args), "\x00"), "\x00"), env: map[string]string{}, dir: strings.TrimSpace(string(dir))}
		for line := range strings.Lines(string(env)) {
			if k, v, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "="); ok {
				call.env[k] = v
			}
		}
		calls = append(calls, call)
	}
}

// openCodeAgent is a story's agent on opencode, its model as provider/model.
var openCodeAgent = &manifest.Agent{Harness: harness.OpenCode, Model: "anthropic/claude-opus-5-5"}

// S-0406, ADR-0260: flai serve starts a story's agent on opencode with
// auto-approve on as opencode run, its events as JSON, its model, and the
// prompt last, in the project's directory, with flai's MCP server in
// OPENCODE_CONFIG_CONTENT, no deny rules, and no file of OpenCode's written
// into the project. When the run ends asking, the session its stream names
// is recorded, and the start that resumes it on the answer goes on in it.
func TestAStorysAgentOnOpenCodeStartsAndResumesInItsSession(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.openCodeStub()
	lab.hold()
	id := lab.readyWith("Worked by opencode", openCodeAgent)
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: first.Agent, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	if r := lab.run(id); r.Outcome != OutcomeAsked || r.Harness != harness.OpenCode || r.Session != openCodeRunSession {
		t.Fatalf("the run that ended asking, in the session its stream names: %+v", r)
	}
	calls := lab.openCodeCalls(id)
	if len(calls) != 1 {
		t.Fatalf("%d runs of opencode; want 1", len(calls))
	}
	c := calls[0]
	prompt := c.args[len(c.args)-1]
	if want := []string{"run", "--format", "json", "--model", "anthropic/claude-opus-5-5"}; !slices.Equal(c.args[:len(c.args)-1], want) || !strings.HasPrefix(prompt, "You are builder-"+id) {
		t.Errorf("opencode was given %q; want %q and the prompt last", c.args, want)
	}
	root, err := filepath.EvalSymlinks(lab.root)
	if err != nil {
		t.Fatal(err)
	}
	if c.dir != root {
		t.Errorf("opencode ran in %s; want the project's %s", c.dir, root)
	}
	if !strings.Contains(c.env["OPENCODE_CONFIG_CONTENT"], `"command":["/usr/local/bin/flai","mcp","--agent","builder-`+id+`"]`) || c.env["OPENCODE_DISABLE_AUTOUPDATE"] != "1" || c.env["FLAI_STORY"] != id || c.env["FLAI_AGENT"] != "builder-"+id {
		t.Errorf("opencode's environment: %q", c.env)
	}
	if p, ok := c.env["OPENCODE_PERMISSION"]; ok {
		t.Errorf("deny rules with auto-approve on and deny_protected not set: %s", p)
	}
	for _, f := range []string{"opencode.json", "opencode.jsonc", ".opencode", "AGENTS.md"} {
		if _, err := os.Stat(filepath.Join(lab.root, f)); err == nil {
			t.Errorf("%s was written into the project", f)
		}
	}

	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it ends again", func() bool { return !lab.run(id).live() })
	calls = lab.openCodeCalls(id)
	if len(calls) != 2 {
		t.Fatalf("%d runs of opencode; want 2, the second resuming: %+v", len(calls), lab.run(id))
	}
	again := calls[1]
	want := []string{"run", "--format", "json", "--model", "anthropic/claude-opus-5-5", "--session", openCodeRunSession}
	if !slices.Equal(again.args[:len(again.args)-1], want) {
		t.Errorf("the resumed opencode was given %q; want %q and the prompt last", again.args, want)
	}
	if r := lab.run(id); r.Answered != th.ID || r.Error != "" || r.Session != openCodeRunSession {
		t.Errorf("the resumed run: %+v", r)
	}
}

// S-0406, S-0407, ADR-0131, ADR-0260: opencode runs flai guard through the
// flai-guard plugin but cannot ask before a protected write, so flai serve
// starts a story whose agent has roles on it where the project keeps the
// plugin, refuses it, naming the plugin and flai upgrade, where it does not,
// and refuses any story unless auto-approve is on or the host sets
// deny_protected for it, naming what lifts it, with no process started.
// Under deny_protected it starts, and opencode is given the deny rules for
// the protected paths.
func TestAStorysAgentOnOpenCodeIsRefusedWhatOpenCodeCannotDo(t *testing.T) {
	ctx := context.Background()
	refused := func(t *testing.T, lab *agentLab, id string, want ...string) {
		t.Helper()
		r := lab.run(id)
		if r == nil || r.Outcome != OutcomeFailed || r.PID != 0 || r.Harness != harness.OpenCode {
			t.Fatalf("run %+v", r)
		}
		for _, w := range want {
			if !strings.Contains(r.Why, w) {
				t.Errorf("the refusal %q does not say %q", r.Why, w)
			}
		}
		if calls := lab.openCodeCalls(id); len(calls) != 0 {
			t.Errorf("opencode was started: %+v", calls)
		}
	}
	roles := &manifest.Agent{Harness: harness.OpenCode, Model: "anthropic/claude-opus-5-5", Roles: map[string]manifest.Role{manifest.RoleVerify: {Model: "anthropic/claude-sonnet-5-5"}}}
	t.Run("roles without the guard plugin are refused", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.openCodeStub()
		id := lab.readyWith("Roles", roles)
		lab.l.look(ctx, false)
		refused(t, lab, id, "opencode cannot run the story's roles", harness.OpenCodeGuardPlugin, "flai upgrade")
		if r := lab.run(id); strings.Contains(r.Why, "cannot run flai guard") {
			t.Errorf("the refusal %q says opencode cannot run flai guard, which its plugin runs", r.Why)
		}
	})
	t.Run("roles run where the guard plugin is", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.openCodeStub()
		plugin := filepath.Join(lab.root, filepath.FromSlash(harness.OpenCodeGuardPlugin))
		if err := os.MkdirAll(filepath.Dir(plugin), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(plugin, []byte("export const FlaiGuard = async () => ({})\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		id := lab.readyWith("Guarded roles", roles)
		lab.l.look(ctx, false)
		waitFor(t, "it ended", func() bool { r := lab.run(id); return r != nil && r.PID != 0 && !r.live() })
		if calls := lab.openCodeCalls(id); len(calls) != 1 {
			t.Fatalf("%d runs of opencode; want 1", len(calls))
		}
	})
	t.Run("without auto-approve or deny_protected it is refused", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.openCodeStub()
		lab.cfg.AutoApprove = false
		id := lab.readyWith("No ask", openCodeAgent)
		lab.l.look(ctx, false)
		refused(t, lab, id, "harness opencode cannot ask before a protected write", "auto-approve host action", "**Deny the protected paths on opencode**")
	})
	t.Run("deny_protected starts it with the deny rules", func(t *testing.T) {
		lab := newAgentLab(t)
		lab.openCodeStub()
		lab.cfg.AutoApprove = false
		lab.cfg.Lifts = map[string]HarnessLifts{harness.OpenCode: {DenyProtected: true}}
		id := lab.readyWith("Denied", openCodeAgent)
		lab.l.look(ctx, false)
		waitFor(t, "it ended", func() bool { r := lab.run(id); return r != nil && r.PID != 0 && !r.live() })
		calls := lab.openCodeCalls(id)
		if len(calls) != 1 {
			t.Fatalf("%d runs of opencode; want 1", len(calls))
		}
		var permission struct {
			Edit map[string]string `json:"edit"`
		}
		if err := json.Unmarshal([]byte(calls[0].env["OPENCODE_PERMISSION"]), &permission); err != nil {
			t.Fatalf("OPENCODE_PERMISSION %q: %v", calls[0].env["OPENCODE_PERMISSION"], err)
		}
		for _, p := range []string{".claude/*", "*/.claude/*", ".opencode/*", "opencode.json", ".git/*"} {
			if permission.Edit[p] != "deny" {
				t.Errorf("OPENCODE_PERMISSION does not deny %s: %v", p, permission.Edit)
			}
		}
	})
}

// countParses counts the parses of agents.json under d, and calls each with
// the parse's number, from 1, before it parses.
func countParses(t *testing.T, d Dir, each func(n int)) func() int {
	t.Helper()
	var mu sync.Mutex
	n := 0
	hook := func(path string) {
		if path != d.agents() {
			return
		}
		mu.Lock()
		n++
		at := n
		mu.Unlock()
		if each != nil {
			each(at)
		}
	}
	agentsParsed.Store(&hook)
	t.Cleanup(func() { agentsParsed.Store(nil) })
	return func() int {
		mu.Lock()
		defer mu.Unlock()
		return n
	}
}

// recordedRun is story's run as serve/agents.json holds it, parsed anew, not
// what AgentStates keeps of it.
func (lab *agentLab) recordedRun(story string) *AgentRun {
	lab.t.Helper()
	data, err := os.ReadFile(lab.o.Dir.agents())
	if err != nil {
		lab.t.Fatal(err)
	}
	var all map[string]AgentState
	if err := json.Unmarshal(data, &all); err != nil {
		lab.t.Fatal(err)
	}
	run := all[lab.root].Stories[story]
	if run == nil {
		lab.t.Fatalf("%s records no run for %s", lab.o.Dir.agents(), story)
	}
	return run
}

func writeAgentsFile(t *testing.T, d Dir, all map[string]AgentState) {
	t.Helper()
	data, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(string(d), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(d.agents(), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// S-0603: AgentStates keeps agents.json parsed. Two reads of an unchanged
// file parse it once; a write by updateAgent is read back without a parse;
// a write from outside, with a new size or a new modification time, is
// parsed on the next read.
func TestAgentStatesKeepsTheParse(t *testing.T) {
	d := Dir(filepath.Join(t.TempDir(), "serve"))
	parses := countParses(t, d, nil)
	writeAgentsFile(t, d, map[string]AgentState{"/p": {Waiting: "one"}})

	if got := d.AgentStates()["/p"].Waiting; got != "one" {
		t.Fatalf("first read: waiting %q, want one", got)
	}
	if got := d.AgentStates()["/p"].Waiting; got != "one" || parses() != 1 {
		t.Fatalf("an unchanged file read twice: waiting %q, %d parses, want one and 1", got, parses())
	}

	d.updateAgent("/p", func(s *AgentState) { s.Waiting = "two" })
	if parses() != 1 {
		t.Errorf("updateAgent parsed a file it had kept: %d parses, want 1", parses())
	}
	if got := d.AgentStates()["/p"].Waiting; got != "two" || parses() != 1 {
		t.Errorf("read after updateAgent: waiting %q, %d parses, want two and 1", got, parses())
	}

	// from outside, a new size
	writeAgentsFile(t, d, map[string]AgentState{"/p": {Waiting: "three!"}})
	if got := d.AgentStates()["/p"].Waiting; got != "three!" || parses() != 2 {
		t.Errorf("read after a write of a new size: waiting %q, %d parses, want three! and 2", got, parses())
	}

	// from outside, the same size in place, with only the modification time to tell
	info, err := os.Stat(d.agents())
	if err != nil {
		t.Fatal(err)
	}
	writeAgentsFile(t, d, map[string]AgentState{"/p": {Waiting: "four!!"}})
	at := info.ModTime().Add(time.Second)
	if err := os.Chtimes(d.agents(), at, at); err != nil {
		t.Fatal(err)
	}
	if got := d.AgentStates()["/p"].Waiting; got != "four!!" || parses() != 3 {
		t.Errorf("read after a write of the same size and a new time: waiting %q, %d parses, want four!! and 3", got, parses())
	}

	// gone: nothing, and nothing kept
	if err := os.Remove(d.agents()); err != nil {
		t.Fatal(err)
	}
	if got := d.AgentStates(); len(got) != 0 {
		t.Errorf("read of no file: %v, want nothing", got)
	}
}

// S-0603: a parse of agents.json holds no lock: a read that finds the file
// changed parses it while another's parse is under way, and is kept; the
// older parse, ending after, does not replace it.
func TestAgentStatesDoesNotWaitOnAnotherParse(t *testing.T) {
	d := Dir(filepath.Join(t.TempDir(), "serve"))
	entered, release := make(chan struct{}), make(chan struct{})
	parses := countParses(t, d, func(n int) {
		if n == 2 { // the first read after the outside write
			close(entered)
			<-release
		}
	})
	writeAgentsFile(t, d, map[string]AgentState{"/p": {Waiting: "one"}})
	d.AgentStates()
	writeAgentsFile(t, d, map[string]AgentState{"/p": {Waiting: "two!"}})

	done := make(chan string)
	go func() { done <- d.AgentStates()["/p"].Waiting }()
	<-entered
	if got := d.AgentStates()["/p"].Waiting; got != "two!" {
		t.Errorf("a read beside a parse under way: waiting %q, want two!", got)
	}
	if got := d.AgentStates()["/p"].Waiting; got != "two!" || parses() != 3 {
		t.Errorf("a read once the file is kept again: waiting %q, %d parses, want two! and 3", got, parses())
	}
	close(release)
	if got := <-done; got != "two!" {
		t.Errorf("the held read: waiting %q, want two!", got)
	}
	if d.AgentStates(); parses() != 3 {
		t.Errorf("the held read replaced what was kept after it: %d parses, want 3", parses())
	}
}

// S-0603: what updateAgent keeps is a copy, so a run its change put in and
// its caller goes on changing does not change what AgentStates returns.
func TestUpdateAgentKeepsACopy(t *testing.T) {
	d := Dir(filepath.Join(t.TempDir(), "serve"))
	exit := 0
	run := &AgentRun{Story: "S-0001", Agent: "agent-S-0001", Started: "2026-11-08T00:00:00Z", PID: 42, Exit: &exit,
		Entries: []string{"a"}, Actions: []actions.Action{actions.RestartAgent("S-0001")}, StoryAgent: &manifest.Agent{Harness: "claude-code", Config: map[string]string{"effort": "high"}}}
	d.updateAgent("/p", func(s *AgentState) { s.put(run) })
	run.Why, *run.Exit, run.Entries[0], run.StoryAgent.Config["effort"] = "changed", 1, "b", "low"
	run.Actions[0].Params["id"] = "changed"
	got := d.AgentStates()["/p"].Stories["S-0001"]
	if got.Why != "" || *got.Exit != 0 || got.Entries[0] != "a" || got.StoryAgent.Config["effort"] != "high" || got.Actions[0].Params["id"] != "S-0001" {
		t.Errorf("a change to the run after the write reached what is kept: %+v", got)
	}
}

// S-1072, S-0603: a change to a cloned state's waits, to what an action's
// params hold too, leaves the original as it was.
func TestAgentStateCloneCopiesItsWaits(t *testing.T) {
	made := func() AgentState {
		return AgentState{Waits: []Wait{{Why: "held", Stories: []string{"S-0001"}, Actions: []actions.Action{
			{Method: "m", Params: map[string]any{"id": "S-0001", "list": []any{"a"}, "set": map[string]any{"k": 1}}},
			{Method: "no params"},
		}}}}
	}
	s := made()
	c := s.clone()
	if !reflect.DeepEqual(c, s) {
		t.Fatalf("clone = %+v, want %+v", c, s)
	}
	w := &c.Waits[0]
	params := w.Actions[0].Params
	params["id"], params["list"].([]any)[0], params["set"].(map[string]any)["k"] = "changed", "changed", 2
	w.Why, w.Stories[0], w.Actions[0].Method = "changed", "changed", "changed"
	if want := made(); !reflect.DeepEqual(s, want) {
		t.Errorf("a change to the clone reached the original: %+v, want %+v", s, want)
	}
}

// S-1072: a failed start's run records the actions its error carries, under
// whatever wraps it, and none when it carries none, even over a run that had
// some. Start its agent is recorded as Restart the agent, which takes the
// story in progress too, and left out of a commit's.
func TestAFailedStartRecordsTheActionsItsErrorCarries(t *testing.T) {
	lab := newAgentLab(t)
	id := lab.ready("Fails to start")
	restart := actions.RestartAgent(id)
	for _, c := range []struct {
		name   string
		err    error
		commit bool
		want   []actions.Action
	}{
		{"carried", actions.WithActions(errors.New("no agent"), restart, actions.StartMCP()), false, []actions.Action{restart, actions.StartMCP()}},
		{"carried under a wrap", fmt.Errorf("it failed: %w", actions.WithActions(errors.New("no agent"), restart)), false, []actions.Action{restart}},
		{"a start", actions.WithActions(errors.New("no agent"), actions.StartMCP(), actions.StartAgent(id)), false, []actions.Action{actions.StartMCP(), restart}},
		{"a commit's start", actions.WithActions(errors.New("no agent"), actions.StartMCP(), actions.StartAgent(id)), true, []actions.Action{actions.StartMCP()}},
		{"none", errors.New("no agent"), false, nil},
	} {
		run := &AgentRun{Story: id, Agent: "builder-" + id, Started: "2026-12-29T08:00:00Z", Actions: []actions.Action{{Method: "of.before"}}}
		lab.l.startFailed(run, c.err, run.Started, c.commit)
		got := lab.recordedRun(id)
		if got.Outcome != OutcomeFailed || got.Error != c.err.Error() || !reflect.DeepEqual(got.Actions, c.want) {
			t.Errorf("%s: recorded %+v, want the error %q and the actions %+v", c.name, got, c.err, c.want)
		}
	}
}

// S-0603: clone copies every field of a run that points, so a field added
// with a pointer, a slice, or a map must be cloned there too.
func TestAgentRunCloneCoversEveryField(t *testing.T) {
	cloned := map[string]bool{"Exit": true, "Entries": true, "Conversations": true, "WaitsOn": true, "StoryAgent": true, "Mounts": true, "Actions": true, "Allowed": true}
	typ := reflect.TypeOf(AgentRun{})
	for i := range typ.NumField() {
		f := typ.Field(i)
		switch f.Type.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface, reflect.Func, reflect.Chan:
			if !cloned[f.Name] {
				t.Errorf("AgentRun.%s points, and AgentRun.clone does not copy it", f.Name)
			}
		}
	}
}

// S-0603: one Activity call reads the conversations once, whatever the
// number of live runs, and answers as the functions that read them for each
// run and for the holds do: a run waiting on a conversation, one on a
// thread, one at work, a ready story held on overlap, and one whose overlap
// a share in force clears.
func TestActivityReadsTheConversationsOnce(t *testing.T) {
	lab := newAgentLab(t)
	talker, asker, worker := lab.inProgress("Talks"), lab.inProgress("Asks"), lab.inProgress("Works")
	peer := lab.inProgress("Peer")
	holder := lab.readyTouching("Holder", "flai/cmd")
	lab.move(holder, workitem.InProgress)
	heldID := lab.readyTouching("Held", "flai/cmd/serve.go")
	sharedID := lab.readyTouching("Shared", "flai/cmd/flags.go")

	c, err := messages.Send(lab.repo, messages.SendOptions{From: talker, To: peer, Author: "builder-" + talker, Text: "Which port do you bind?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: asker, Author: "builder-" + asker, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	// holder shares flai/cmd/flags.go with Shared after flai asked about the hold
	at := time.Now().UTC().Add(2 * time.Second).Format(workitem.TimeFormat)
	id := messages.NextID(lab.repo)
	share := &messages.Conversation{ID: id, Title: "Hold on " + sharedID, From: holder, To: sharedID, Status: "open",
		Participants: []string{"flai"}, Created: at, Updated: at,
		Shares: []workitem.Share{{Holder: holder, Held: sharedID, Paths: []string{"flai/cmd/flags.go"}, Split: "Holder keeps the rest.", By: "builder-" + holder, At: at}},
		Path:   filepath.Join(messages.Dir(lab.repo), id+"-hold.md"),
		Body:   "\n### " + at + " flai " + sharedID + "\n\nDo you change flai/cmd/flags.go?\n"}
	if err := share.Save(); err != nil {
		t.Fatal(err)
	}

	started := time.Now().UTC().Format(time.RFC3339)
	st := AgentState{Stories: map[string]*AgentRun{}}
	for _, story := range []string{talker, asker, worker} {
		st.Stories[story] = &AgentRun{Story: story, Agent: "builder-" + story, PID: os.Getpid(), Started: started}
	}

	// what the functions that read the conversations for each use answer
	wantWaits, err := messages.AwaitingOther(lab.repo, talker)
	if err != nil || len(wantWaits) != 1 {
		t.Fatalf("awaiting other: %v %+v", err, wantWaits)
	}
	ref, err := workitem.Open(lab.root)
	if err != nil {
		t.Fatal(err)
	}
	withTrial(ref, nil)
	items, err := ref.List(false)
	if err != nil {
		t.Fatal(err)
	}
	holds := ref.Holds(items)
	heldItem, _ := ref.Get(heldID)
	sharedItem, _ := ref.Get(sharedID)
	wantHold := holds.Of(heldItem)
	if wantHold == nil || holds.Of(sharedItem) != nil {
		t.Fatalf("holds: %s held %+v, %s held %+v", heldID, wantHold, sharedID, holds.Of(sharedItem))
	}

	// once read, the conversations go: a second read would find none
	dir := messages.Dir(lab.repo)
	reads := 0
	read := func(*workitem.Repo) {
		reads++
		if err := os.Rename(dir, dir+".gone"); err != nil {
			t.Error(err)
		}
	}
	conversationsRead.Store(&read)
	got := Activity(context.Background(), lab.root, st, false)
	conversationsRead.Store(nil)
	if reads != 1 {
		t.Errorf("read the conversations %d times, want once", reads)
	}

	why := "waiting for " + peer + "'s agent to reply on " + c.ID + ": " + c.Title
	if a := got[talker]; a.State != ActivityWaiting || a.Thread != "" || !slices.Equal(a.WaitsOn, []string{peer}) ||
		!slices.Equal(a.Conversations, conversationIDs(wantWaits)) || a.Why != why {
		t.Errorf("waiting on a conversation: %+v", a)
	}
	if a := got[asker]; a.State != ActivityWaiting || a.Thread != th.ID || len(a.WaitsOn) != 0 {
		t.Errorf("waiting on a thread: %+v", a)
	}
	if a := got[worker]; a.State != ActivityWorking || a.Why != "" {
		t.Errorf("at work: %+v", a)
	}
	if a := got[heldID]; a.State != ActivityWaiting || a.Hold == nil || a.Hold.Reason != wantHold.Reason || a.Why != wantHold.Reason {
		t.Errorf("held: %+v, want the hold %+v", a, wantHold)
	}
	if a, ok := got[sharedID]; ok {
		t.Errorf("the share in force left %s held: %+v", sharedID, a)
	}

	// read again with the conversations gone, the answer changes: the first
	// call took them from its one read
	again := Activity(context.Background(), lab.root, st, false)
	if a := again[talker]; a.State != ActivityWorking {
		t.Errorf("with no conversations, %s still waits: %+v", talker, a)
	}
	if _, ok := again[sharedID]; !ok {
		t.Errorf("with no conversations, %s is not held", sharedID)
	}
}

// t3213KindsLab is an agent lab whose project runs kindsWorkflow: a
// launcher the lab makes after it, lab.launcher(), runs that workflow.
func t3213KindsLab(t *testing.T) *agentLab {
	t.Helper()
	lab := newAgentLab(t)
	wf := kindsWorkflow(t)
	lab.repo.Workflow, lab.o.Workflow = wf, wf
	return lab
}

// t3213Limits sets the WIP limits of the kinds board's two states of the
// active kind, doing and testing. A story's move writes board.md again with
// the baseline's limited columns alone, so it is set after the moves it is
// to hold for.
func (lab *agentLab) t3213Limits(doingLimit, testingLimit int) {
	lab.t.Helper()
	board := fmt.Sprintf("---\ntitle: Board\nstatus: active\nwip_limits:\n  ready: 5\n  doing: %d\n  testing: %d\n  awaiting: 3\n---\n\n# Board\n", doingLimit, testingLimit)
	if err := os.WriteFile(filepath.Join(lab.root, "wip/kanban/board.md"), []byte(board), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// t3213To moves a story in ready along the kinds board's transitions,
// ready, doing, testing, awaiting, until it is in state.
func (lab *agentLab) t3213To(id, state string) {
	lab.t.Helper()
	for _, s := range []string{"doing", "testing", "awaiting"} {
		lab.move(id, s)
		if s == state {
			return
		}
	}
	lab.t.Fatalf("%s is no state the kinds board moves a story to from ready", state)
}

// t3213PutEnded makes a story in state on the kinds board whose agent's run
// ended as run says, as putEnded does one in progress.
func (lab *agentLab) t3213PutEnded(title, state string, run AgentRun) string {
	lab.t.Helper()
	id := lab.ready(title)
	lab.t3213To(id, state)
	now := time.Now().UTC().Format(time.RFC3339)
	run.Story, run.Agent, run.Started, run.Ended, run.Session = id, "builder-"+id, now, now, "earlier"
	if run.Why == "" && run.Outcome == OutcomeFailed {
		run.Why = "ended (exit 0) with " + id + " in " + state
	}
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.put(&run) })
	return id
}

// S-0742, ADR-0043: under a workflow with in-progress renamed doing and
// testing, of the active kind, added after it, a story in ready, the state
// the pull takes from, gets its agent while the limits of doing and testing
// together leave room, counting the stories in both, and once a story leaves
// them for awaiting, of the waiting kind.
func TestAReadyStoryStartsWithinTheRoomOfEveryActiveState(t *testing.T) {
	lab := t3213KindsLab(t)
	l := lab.launcher()
	ctx := context.Background()
	lab.hold()
	doing := lab.ready("In doing")
	l.look(ctx, false)
	waitFor(t, "the first story's agent runs", func() bool { return lab.run(doing).live() })
	lab.t3213To(doing, "doing")
	tested := lab.ready("In testing")
	l.look(ctx, false)
	waitFor(t, "the second story's agent runs, one of two places taken", func() bool { return lab.run(tested).live() })
	lab.t3213To(tested, "testing")
	waiting := lab.ready("Waits")
	lab.t3213Limits(1, 1)
	l.look(ctx, false)
	if lab.run(waiting) != nil || !strings.Contains(lab.state().Waiting, "limit leaves no room for "+waiting) {
		t.Fatalf("started with doing and testing full: %+v", lab.state())
	}
	// the story in testing goes on to awaiting: a place is free
	lab.move(tested, "awaiting")
	lab.t3213Limits(1, 1)
	l.look(ctx, false)
	waitFor(t, "the waiting story's agent runs", func() bool { return lab.run(waiting).live() })
	for _, id := range []string{doing, tested, waiting} {
		lab.release(id)
	}
	waitFor(t, "every agent ends", func() bool {
		return !lab.run(doing).live() && !lab.run(tested).live() && !lab.run(waiting).live()
	})
}

// S-0742, ADR-0108: under the kinds board, a story's agent that ended failed
// is restarted on its own while its story is in a state of the active kind,
// doing or testing, as one in in-progress is under the baseline, and not
// once its story is in awaiting, of the waiting kind.
func TestAnAgentIsRestartedWhileItsStoryIsInAStateOfTheActiveKind(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		state     string
		restarted bool
	}{{"doing", true}, {"testing", true}, {"awaiting", false}} {
		t.Run(c.state, func(t *testing.T) {
			lab := t3213KindsLab(t)
			l := lab.launcher()
			lab.cfg.AutoRestarts = 2
			id := lab.t3213PutEnded("Ended in "+c.state, c.state, AgentRun{Outcome: OutcomeFailed})
			l.look(ctx, false)
			if !c.restarted {
				if r := lab.run(id); r.Session != "earlier" || r.live() || len(lab.entries()) != 0 || len(lab.limitThreads(id)) != 0 {
					t.Fatalf("restarted in %s: %+v, journal %+v", c.state, r, lab.entries())
				}
				return
			}
			waitFor(t, "another agent is started", func() bool { return lab.run(id).Session != "earlier" })
			if r := lab.run(id); r.AutoRestarts != 1 {
				t.Errorf("restart 1 of 2 in %s: %+v", c.state, r)
			}
			waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
		})
	}
}

// S-0742: a run that ended is judged by the kind of the state its story is
// in: worked once the story left the active and queue kinds forward, for
// awaiting, of the waiting kind, and failed in ready, doing, or testing.
func TestARunIsJudgedByTheKindOfItsStorysState(t *testing.T) {
	lab := t3213KindsLab(t)
	for _, c := range []struct{ state, want string }{
		{"ready", OutcomeFailed}, {"doing", OutcomeFailed}, {"testing", OutcomeFailed}, {"awaiting", OutcomeWorked},
	} {
		id := lab.ready("Judged in " + c.state)
		if c.state != "ready" {
			lab.t3213To(id, c.state)
		}
		run := AgentRun{Story: id, Agent: "builder-" + id, Started: time.Now().UTC().Format(time.RFC3339)}
		if judgeIn(lab.repo, nil, &run, new(int)); run.Outcome != c.want {
			t.Errorf("a run that ended with its story in %s was judged %s (%s), want %s", c.state, run.Outcome, run.Why, c.want)
		}
	}
}

// manifestAdds appends yaml to the project's system-flow.yaml, as the
// operator's flai manifest set would write it.
func (lab *agentLab) manifestAdds(yaml string) {
	lab.t.Helper()
	path := filepath.Join(lab.root, manifest.File)
	data, err := os.ReadFile(path)
	if err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, yaml...), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// onClaudeHarnesses has the lab's project list Claude Code (Default), on the
// stub with --plain-mode, Claude Code (fast), on the stub with --fast-mode
// and an outside folder of its own, and Claude Code (off), disabled, with
// no command set (ADR-0367).
func (lab *agentLab) onClaudeHarnesses() {
	plain, fast := []string{"--plain-mode"}, []string{"--fast-mode"}
	lab.cfg.Command = nil
	lab.cfg.Flai = "/usr/local/bin/flai"
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub, Args: plain}}
	lab.cfg.Listed = []config.NamedHarness{
		{Name: config.DefaultHarness, Type: harness.ClaudeCode, Enabled: true, Default: true, From: config.FromEveryProject, HarnessHost: config.HarnessHost{Program: lab.stub, Args: &plain}},
		{Name: "Claude Code (fast)", Type: harness.ClaudeCode, Enabled: true, From: config.FromProject, HarnessHost: config.HarnessHost{Program: lab.stub, Args: &fast, Outside: []string{"/srv/fast"}}},
		{Name: "Claude Code (off)", Type: harness.ClaudeCode, From: config.FromProject, HarnessHost: config.HarnessHost{Program: lab.stub}},
	}
}

// S-0944, ADR-0372 §§ 2, 3: a story's agent naming a harness of the
// project's list by its name starts on its type's adapter with that
// harness's settings; one naming plain claude-code starts as before, on the
// settings flai serve holds for claude-code; a name the project does not
// list is refused with the command that adds it, and a disabled harness
// with the command that enables it, each naming the harness.
func TestAStorysAgentStartsOnTheHarnessItsNameResolvesTo(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.limit(5)
	lab.onClaudeHarnesses()
	fast := lab.readyWith("On the fast harness", &manifest.Agent{Harness: "Claude Code (fast)"})
	plain := lab.readyWith("On claude-code", &manifest.Agent{Harness: harness.ClaudeCode})
	unlisted := lab.readyWith("On a harness not listed", &manifest.Agent{Harness: "Claude Code (slow)"})
	off := lab.readyWith("On a disabled harness", &manifest.Agent{Harness: "Claude Code (off)"})
	lab.l.look(ctx, false)
	for _, id := range []string{fast, plain} {
		waitFor(t, id+" ended", func() bool { r := lab.run(id); return r != nil && !r.live() })
	}
	got, _ := os.ReadFile(filepath.Join(lab.outDir, fast+".txt"))
	if !strings.Contains(string(got), "--add-dir /srv/fast --fast-mode") || strings.Contains(string(got), "--plain-mode") {
		t.Errorf("the fast harness's agent was given\n%s\nwant its own folder and arguments", got)
	}
	if r := lab.run(fast); r.Harness != harness.ClaudeCode || r.Error != "" {
		t.Errorf("run on the fast harness: %+v, want claude-code", r)
	}
	got, _ = os.ReadFile(filepath.Join(lab.outDir, plain+".txt"))
	if !strings.Contains(string(got), "--plain-mode") || strings.Contains(string(got), "--fast-mode") {
		t.Errorf("claude-code's agent was given\n%s\nwant claude-code's arguments", got)
	}
	if r := lab.run(unlisted); r == nil || r.PID != 0 || !strings.Contains(r.Why, harness.UnlistedRefusal(unlisted, "Claude Code (slow)")) || !strings.Contains(r.Why, "flai serve agent harness 'Claude Code (slow)' --add --type <type>") {
		t.Errorf("unlisted: %+v, want refused with the command that adds it", r)
	}
	if r := lab.run(off); r == nil || r.PID != 0 || !strings.Contains(r.Why, harness.DisabledRefusal(off, "Claude Code (off)")) || !strings.Contains(r.Why, "flai serve agent harness 'Claude Code (off)' --enable") {
		t.Errorf("disabled: %+v, want refused with the command that enables it", r)
	}
	// claude-code reaches Claude Code (Default): disabled, it refuses a
	// story naming claude-code, naming the default
	lab.cfg.Listed[0].Enabled = false
	_, err := Start(ctx, lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, lab.ready("On claude-code with its default off"))
	var no *Refused
	if !errors.As(err, &no) || !strings.Contains(no.Why, `harness "Claude Code (Default)" is disabled`) {
		t.Errorf("claude-code with its default disabled: %v, want refused naming Claude Code (Default)", err)
	}
}

// S-0944, ADR-0372 § 4: agent.enabled false turns every story's agent off:
// a ready story gets no agent, no run, no journal entry, and no thread, and
// stays ready; the reason is said in the waiting state and logged once,
// however many looks; and the operator's start and restart are refused with
// the same reason.
func TestAStorysAgentTurnedOffStartsNothing(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.manifestAdds("agent:\n  enabled: false\n")
	id := lab.ready("Its agent is off")
	lab.l.look(ctx, false)
	lab.l.look(ctx, false)
	if r := lab.run(id); r != nil {
		t.Errorf("a run was recorded: %+v", r)
	}
	if j := lab.entries(); len(j) != 0 {
		t.Errorf("journalled: %+v", j)
	}
	if w := lab.state().Waiting; !strings.Contains(w, "the story's agent is turned off: agent.enabled is false in system-flow.yaml") {
		t.Errorf("waiting: %q", w)
	}
	if n := lab.said(id); n != 1 {
		t.Errorf("logged %d times why %s waits, want once", n, id)
	}
	if st, _ := lab.repo.Get(id); st.Status != workitem.Ready || st.IsBlocked() {
		t.Errorf("the story moved or was blocked: %s, blocked %v", st.Status, st.IsBlocked())
	}
	if all, _ := threads.List(lab.repo); len(all) != 0 {
		t.Errorf("threads opened: %+v", all)
	}
	want := id + "'s agent is turned off: agent.enabled is false in system-flow.yaml"
	e := Entry{Key: "t", Name: "t", Root: lab.root}
	for what, start := range map[string]func() (*AgentRun, error){
		"start":   func() (*AgentRun, error) { return Start(ctx, lab.o, e, id) },
		"restart": func() (*AgentRun, error) { return Restart(ctx, lab.o, e, id) },
	} {
		_, err := start()
		var no *Refused
		if !errors.As(err, &no) || no.Why != want {
			t.Errorf("%s: %v, want refused: %s", what, err, want)
		}
	}
	if r := lab.run(id); r != nil {
		t.Errorf("a refused start left a run: %+v", r)
	}
}

// S-0944, ADR-0372 §§ 2, 4: a role under agent.roles naming a harness of
// type claude-code by its name, Claude Code (Default), runs in the story's
// claude-code session as one naming claude-code does; agent.roles.verify
// enabled false denies the session the verifier, passing no definition for
// it even when the story's agent gives it a model.
func TestAStorysRolesResolveAndADisabledRoleIsDenied(t *testing.T) {
	ctx := context.Background()
	lab := newAgentLab(t)
	lab.onClaudeHarnesses()
	id := lab.readyWith("A verifier on the default", &manifest.Agent{Harness: harness.ClaudeCode, Roles: map[string]manifest.Role{manifest.RoleVerify: {Harness: config.DefaultHarness}}})
	lab.l.look(ctx, false)
	waitFor(t, "it ended", func() bool { r := lab.run(id); return r != nil && !r.live() })
	if r := lab.run(id); r.Error != "" {
		t.Errorf("a role on Claude Code (Default) was refused: %+v", r)
	}

	lab = newAgentLab(t)
	lab.onClaudeHarnesses()
	lab.manifestAdds("agent:\n  harness: claude-code\n  roles:\n    verify:\n      enabled: false\n")
	id = lab.readyWith("Its verifier is off", &manifest.Agent{Harness: harness.ClaudeCode, Roles: map[string]manifest.Role{manifest.RoleVerify: {Model: "claude-haiku-4-5"}}})
	lab.l.look(ctx, false)
	waitFor(t, "it ended", func() bool { r := lab.run(id); return r != nil && !r.live() })
	if r := lab.run(id); r.Error != "" {
		t.Fatalf("run: %+v", r)
	}
	got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
	if !strings.Contains(string(got), "--disallowedTools Agent(verifier)") || strings.Contains(string(got), "--agents") {
		t.Errorf("the session was given\n%s\nwant the verifier denied and not defined", got)
	}
}

// S-0944, ADR-0372 §§ 3, 4: planning.agent.enabled false refuses every start
// of the planner with the reason, before its harness is looked at, and
// records no run; on, a planner whose harness is disabled is refused naming
// it.
func TestAPlannerTurnedOffOrOnADisabledHarnessStartsNothing(t *testing.T) {
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.onClaudeHarnesses()
	lab.cfg.Plan = true
	lab.manifestAdds("planning:\n  agent:\n    harness: Claude Code (off)\n    enabled: false\n")
	e := Entry{Key: "t", Name: "t", Root: lab.root}
	_, err := Plan(ctx, lab.o, e, lab.epic.ID)
	var no *Refused
	if !errors.As(err, &no) || no.Why != "the planner's agent is turned off: planning.agent.enabled is false in system-flow.yaml" {
		t.Errorf("plan: %v, want refused as turned off", err)
	}
	if r := lab.state().Plans[lab.epic.ID]; r != nil {
		t.Errorf("a run was recorded: %+v", r)
	}
	path := filepath.Join(lab.root, manifest.File)
	data, _ := os.ReadFile(path)
	_ = os.WriteFile(path, []byte(strings.Replace(string(data), "    enabled: false\n", "", 1)), 0o644)
	_, err = Plan(ctx, lab.o, e, lab.epic.ID)
	if !errors.As(err, &no) || !strings.Contains(no.Why, harness.DisabledRefusal("the planner", "Claude Code (off)")) {
		t.Errorf("plan on a disabled harness: %v, want refused naming it", err)
	}
}
