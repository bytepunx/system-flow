//go:build !windows

package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/filelock"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// agentsWriterEnv tells this test binary, run as a child by
// TestAgentsStateKeepsEveryWriteOfManyProcesses, to be a process of its own
// that records runs in serve/agents.json, as flai serve agent restart does,
// and exit: its value is the writer's number.
const agentsWriterEnv = "FLAI_SERVE_TEST_AGENTS_WRITER"

// requestsWriterEnv tells this test binary, run as a child by
// TestRequestsKeepEveryRecordOfManyProcesses, to be a process of its own that
// records requests in serve/requests.json, as each flai hostapi does, and
// exit: its value is the writer's number.
const requestsWriterEnv = "FLAI_SERVE_TEST_REQUESTS_WRITER"

// wholeWriterEnv tells this test binary, run as a child by
// TestWriteOfManyProcessesLeavesAWholeFile, to be a process of its own that
// replaces one file of the serve folder over and over, and exit: its value is
// the writer's number.
const wholeWriterEnv = "FLAI_SERVE_TEST_WHOLE_WRITER"

// writerDir is the child writer's serve folder.
const writerDir = "FLAI_SERVE_TEST_WRITER_DIR"

// agentsWrites and requestsWrites are how many runs and requests each writer
// records, and wholeWrites how many times each replaces the file.
const (
	agentsWrites   = 25
	requestsWrites = 25
	wholeWrites    = 25
)

func TestMain(m *testing.M) {
	for env, write := range map[string]func(Dir, int) error{agentsWriterEnv: writeAgents, requestsWriterEnv: writeRequests, wholeWriterEnv: writeWhole} {
		writer := os.Getenv(env)
		if writer == "" {
			continue
		}
		n, err := strconv.Atoi(writer)
		if err == nil {
			err = write(Dir(os.Getenv(writerDir)), n)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// runWriters has children processes of this test binary, each told by env its
// number from 1, and this process, as the last number, write in d at once
// with write, and fails t with what any of them failed with.
func runWriters(t *testing.T, d Dir, env string, children int, write func(Dir, int) error) {
	t.Helper()
	var wg sync.WaitGroup
	errs := make(chan error, children+1)
	for w := 1; w <= children; w++ {
		wg.Go(func() {
			cmd := exec.Command(os.Args[0], "-test.run=^$")
			cmd.Env = append(os.Environ(), env+"="+strconv.Itoa(w), writerDir+"="+string(d))
			if out, err := cmd.CombinedOutput(); err != nil {
				errs <- fmt.Errorf("writer %d: %w: %s", w, err, out)
			}
		})
	}
	wg.Go(func() {
		if err := write(d, children+1); err != nil {
			errs <- fmt.Errorf("writer %d: %w", children+1, err)
		}
	})
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if t.Failed() {
		t.FailNow()
	}
}

// writeAgents records agentsWrites runs of writer's own stories in d, each
// with a read and a write of the whole state.
func writeAgents(d Dir, writer int) error {
	for i := range agentsWrites {
		d.updateAgent("/p", func(s *AgentState) { s.put(&AgentRun{Story: fmt.Sprintf("S-%d%03d", writer, i)}) })
	}
	return nil
}

// writeRequests records requestsWrites requests of writer's own in d, each
// with a read and a write of all the records. The details differ in length,
// so that two writes at once through one temporary file would leave bytes of
// the longer after the shorter's JSON.
func writeRequests(d Dir, writer int) error {
	for i := range requestsWrites {
		if err := d.Requests(func(all map[string]hostapi.Request) {
			all[fmt.Sprintf("%d/%d", writer, i)] = hostapi.Request{PID: writer, Detail: strings.Repeat("x", writer*i)}
		}); err != nil {
			return fmt.Errorf("request %d: %w", i, err)
		}
	}
	return nil
}

// S-0377: flai serve and the processes flai serve agent restart runs record
// runs in serve/agents.json at once; each reads the state and writes it back
// under the lock, and no run is lost (I-0140).
func TestAgentsStateKeepsEveryWriteOfManyProcesses(t *testing.T) {
	d := Dir(t.TempDir())
	const children = 4
	runWriters(t, d, agentsWriterEnv, children, writeAgents)
	got := d.AgentStates()["/p"].Stories
	if want := (children + 1) * agentsWrites; len(got) != want {
		t.Fatalf("%d of %d runs recorded: writes were lost", len(got), want)
	}
	for w := 1; w <= children+1; w++ {
		for i := range agentsWrites {
			if id := fmt.Sprintf("S-%d%03d", w, i); got[id] == nil {
				t.Errorf("run of %s lost", id)
			}
		}
	}
}

// wholeFile is the file writeWhole replaces in d.
func wholeFile(d Dir) string { return filepath.Join(string(d), "whole.json") }

// writeWhole replaces wholeFile wholeWrites times with no turn taken, each
// time with a text of another length, and reads it back each time: the file
// is one writer's text, whichever wrote last.
func writeWhole(d Dir, writer int) error {
	for i := range wholeWrites {
		if err := d.write(wholeFile(d), strings.Repeat(strconv.Itoa(writer), 1000*writer+i)); err != nil {
			return fmt.Errorf("write %d: %w", i, err)
		}
		data, err := os.ReadFile(wholeFile(d))
		if err != nil {
			return err
		}
		var got string
		if err := json.Unmarshal(data, &got); err != nil {
			return fmt.Errorf("after write %d the file does not parse: %w", i, err)
		}
		if got == "" || strings.Trim(got, got[:1]) != "" {
			return fmt.Errorf("after write %d the file mixes the texts of two writers", i)
		}
	}
	return nil
}

// S-1079: a file of the serve folder that several processes replace at once,
// with no lock between them, is one's text or another's, never a mix, and no
// write fails because another's took its temporary file (I-0539).
func TestWriteOfManyProcessesLeavesAWholeFile(t *testing.T) {
	runWriters(t, Dir(t.TempDir()), wholeWriterEnv, 4, writeWhole)
}

// S-1079: each flai hostapi and flai serve record the writes they run in one
// serve/requests.json at once; every record is kept, and the file is never
// left with bytes after its JSON, which every later write is refused on
// (I-0539).
func TestRequestsKeepEveryRecordOfManyProcesses(t *testing.T) {
	d := Dir(t.TempDir())
	const children = 4
	runWriters(t, d, requestsWriterEnv, children, writeRequests)
	data, err := os.ReadFile(d.requests())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]hostapi.Request{}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("requests.json does not parse: %v", err)
	}
	if want := (children + 1) * requestsWrites; len(got) != want {
		t.Errorf("%d of %d requests recorded: writes were lost", len(got), want)
	}
	left, err := filepath.Glob(filepath.Join(string(d), "*.tmp"))
	hidden, herr := filepath.Glob(filepath.Join(string(d), ".*.tmp"))
	if err != nil || herr != nil || len(left)+len(hidden) != 0 {
		t.Errorf("temporary files left: %v %v (%v, %v)", left, hidden, err, herr)
	}
}

// S-0377: a lock on serve/agents.json that another process holds is waited
// for however old its file is (I-0140).
func TestAgentsStateWaitsForAHeldLockWhateverItsAge(t *testing.T) {
	d := Dir(t.TempDir())
	lock := d.agents() + ".lock"
	unlock, err := filelock.Lock(lock, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		d.updateAgent("/p", func(s *AgentState) { s.put(&AgentRun{Story: "S-0001"}) })
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("wrote the state while another process held the lock")
	case <-time.After(200 * time.Millisecond):
	}
	unlock()
	<-done
	if d.AgentStates()["/p"].Stories["S-0001"] == nil {
		t.Error("the run was not recorded once the lock was free")
	}
	if _, err := os.Stat(lock); err != nil {
		t.Errorf("the lock file is gone: %v", err)
	}
}

// agentSession is a story's agent's flai mcp, in process: a fresh server on
// the lab's project, as the agent's harness starts one with each session.
// armed says whether a held wait_for_events armed its deadline, that is,
// whether it held rather than answered at once.
type agentSession struct {
	cs    *mcp.ClientSession
	armed *atomic.Bool
}

// session starts agent's flai mcp on the lab's project, in the session of
// story's agent as flai serve starts it. Its deadline fires as soon as it
// is armed, so a wait that holds times out at once.
func (lab *agentLab) session(agent, story string) *agentSession {
	lab.t.Helper()
	repo, err := workitem.Open(lab.root)
	if err != nil {
		lab.t.Fatal(err)
	}
	armed := &atomic.Bool{}
	srv := mcpserver.New(mcpserver.Options{Repo: repo, Agent: agent, Story: story, Version: "test", Poll: 20 * time.Millisecond, MaxWait: time.Minute,
		After: func(time.Duration) <-chan time.Time {
			armed.Store(true)
			c := make(chan time.Time, 1)
			c <- time.Now()
			return c
		}})
	ctx, cancel := context.WithCancel(context.Background())
	lab.t.Cleanup(cancel)
	ct, st := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(ctx, st, nil); err != nil {
		lab.t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: agent, Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		lab.t.Fatal(err)
	}
	lab.t.Cleanup(func() { _ = cs.Close() })
	return &agentSession{cs: cs, armed: armed}
}

// call invokes a tool and decodes its structured result into out.
func (a *agentSession) call(t *testing.T, name string, args, out any) {
	t.Helper()
	res, err := a.cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if res.IsError {
		t.Fatalf("%s failed: %+v", name, res.Content)
	}
	data, _ := json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// S-0272: an agent that flai serve started, holding wait_for_events with its
// own question open on its story and no task in progress, is told to end at
// once; it ends asking, and serve starts it again, as itself in its session,
// when the question is answered, with the answer in its first inbox, and
// its wait_for_events holds again.
func TestAnAgentThatWaitForEventsEndsOnAQuestionIsStartedAgainOnTheAnswerWithItInItsFirstInbox(t *testing.T) {
	for _, env := range []string{"FLAI_STORY", "FLAI_AGENT", "FLAI_ROLE", "FLAI_SESSION", "FLAI_ANSWERED", "FLAI_STARTED_BY"} {
		t.Setenv(env, "")
	}
	lab := newAgentLab(t)
	ctx := context.Background()
	lab.hold()
	id := lab.ready("Asks through wait_for_events")
	lab.l.look(ctx, false)
	waitFor(t, "it runs", func() bool { return lab.run(id).live() })
	first := lab.run(id)
	lab.move(id, workitem.InProgress)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: id, Author: first.Agent, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}

	// the agent, as serve starts it, holds wait_for_events: it is told to end
	asking := lab.session(first.Agent, id)
	var told mcpserver.WaitOut
	began := time.Now()
	asking.call(t, "wait_for_events", map[string]any{"timeout_seconds": 60}, &told)
	if !told.End || !strings.Contains(told.Why, th.ID) || !strings.Contains(told.Why, id) {
		t.Fatalf("told to end, naming the question: %+v", told)
	}
	if asking.armed.Load() || told.TimedOut || time.Since(began) > 5*time.Second {
		t.Fatalf("it held rather than answered at once (%s): %+v", time.Since(began), told)
	}

	// it ends, asking; nothing starts it again while the question is open
	lab.release(id)
	waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
	if r := lab.run(id); r.Outcome != OutcomeAsked || r.Thread != th.ID {
		t.Fatalf("it ended asking: %+v", r)
	}
	_ = os.Remove(filepath.Join(lab.outDir, "release-"+id))
	lab.l.look(ctx, false)
	if lab.run(id).live() {
		t.Fatal("started again before the answer")
	}

	// the designer answers: serve starts the same agent again in its session
	if _, err := threads.Reply(lab.repo, th.ID, "alex", "Nine.", time.Now()); err != nil {
		t.Fatal(err)
	}
	lab.l.look(ctx, false)
	waitFor(t, "it runs again", func() bool { return lab.run(id).live() })
	again := lab.run(id)
	if again.Agent != first.Agent || again.Session != first.Session || again.Answered != th.ID {
		t.Fatalf("the same agent, in its session, for the answer: %+v, first %+v", again, first)
	}

	// its first inbox, in a session of its own, holds the answer
	answered := lab.session(again.Agent, id)
	var in mcpserver.InboxOut
	answered.call(t, "inbox", map[string]any{}, &in)
	var got *mcpserver.ThreadSummary
	for i := range in.Threads {
		if in.Threads[i].ID == th.ID {
			got = &in.Threads[i]
		}
	}
	if got == nil || got.Awaiting != "you" || got.LastBy != "alex" || got.LastEntry != "Nine." || got.Story != id || in.AwaitingYou < 1 {
		t.Fatalf("the answer in its first inbox: %+v in %+v", got, in)
	}
	// answered, the question no longer ends its wait: it holds
	var held mcpserver.WaitOut
	answered.call(t, "wait_for_events", map[string]any{"timeout_seconds": 60}, &held)
	if held.End || held.Why != "" || !held.TimedOut || !answered.armed.Load() {
		t.Fatalf("told to end with its question answered: %+v", held)
	}

	lab.release(id)
	waitFor(t, "it ends again", func() bool { return !lab.run(id).live() })
}

// I-0214, ADR-0242: a story whose agent runs elsewhere gets no new agent on
// the operator's word, in ready or in progress after a run that failed, with
// a command set on the host or without one: nothing is started or queued.
func TestAStoryWhoseAgentRunsElsewhereIsNotRestarted(t *testing.T) {
	ctx := context.Background()
	lab := newAgentLab(t)
	lab.hold()
	none := &manifest.Agent{Harness: harness.None}
	ready := lab.readyWith("By hand", none)
	failed := lab.putEnded("By hand in progress", AgentRun{Outcome: OutcomeFailed})
	lab.setAgent(failed, none)
	was := lab.run(failed)
	before := len(lab.entries())
	for _, command := range []bool{true, false} {
		if !command {
			lab.cfg.Command = nil
		}
		for _, id := range []string{ready, failed} {
			_, err := Restart(ctx, lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, id)
			var no *Refused
			if !errors.As(err, &no) || !strings.Contains(no.Why, "runs elsewhere (harness none)") || !strings.Contains(no.Why, "flai story start "+id) {
				t.Errorf("restart %s, command set %v: %v, want refused as running elsewhere", id, command, err)
			}
		}
	}
	if r := lab.run(ready); r != nil {
		t.Errorf("a refused restart left a run: %+v", r)
	}
	if r := lab.run(failed); r == nil || r.Session != was.Session || r.Started != was.Started || r.Queued != "" || r.PID != 0 {
		t.Errorf("a refused restart changed the run: %+v, was %+v", r, was)
	}
	if j := lab.entries(); len(j) != before {
		t.Errorf("a refused restart journalled a start: %+v", j[before:])
	}
}

// S-0742: under the kinds board, the operator's restart starts a new agent
// for a story in testing, of the active kind, as for one in in-progress
// under the baseline, and refuses one in awaiting, naming the states it
// restarts in; their start refuses a story in doing, pointing at restart.
func TestTheOperatorsRestartAndStartReadTheKindOfTheStorysState(t *testing.T) {
	ctx := context.Background()
	lab := t3213KindsLab(t)
	e := Entry{Key: "t", Name: "t", Root: lab.root}
	awaited := lab.t3213PutEnded("Awaited", "awaiting", AgentRun{Outcome: OutcomeFailed})
	_, err := Restart(ctx, lab.o, e, awaited)
	var no *Refused
	if !errors.As(err, &no) || !strings.Contains(no.Why, "is in awaiting; only a story in ready, doing, or testing is restarted") {
		t.Errorf("restart in awaiting: %v, want refused naming ready, doing, and testing", err)
	}
	busy := lab.ready("Busy")
	lab.t3213To(busy, "doing")
	_, err = Start(ctx, lab.o, e, busy)
	if !errors.As(err, &no) || !strings.Contains(no.Why, "is in doing; only a story in ready is started; the operator's **Restart the agent** starts a new agent for one in progress") {
		t.Errorf("start in doing: %v, want refused pointing at restart", err)
	}
	refusedAgentStepWant(t, "the start of a story in doing", err, "agent.restart", busy, "flai serve agent restart")
	tested := lab.t3213PutEnded("Tested", "testing", AgentRun{Outcome: OutcomeFailed})
	run, err := Restart(ctx, lab.o, e, tested)
	if err != nil || run.Session == "earlier" || run.PID == 0 {
		t.Fatalf("restart in testing: %+v, %v", run, err)
	}
}

// S-1056, ADR-0402: the operator's restart, refused while the agent host
// action is off, carries Turn on agent, and refused while the story's start
// waits for the HTTP MCP server or its image job, carries Stop the agent for
// it; neither names a command to type, and each is still a *Refused.
func TestARefusedRestartCarriesTheOperatorsStep(t *testing.T) {
	ctx := context.Background()
	lab := newAgentLab(t)
	lab.hold()
	e := Entry{Key: "t", Name: "t", Root: lab.root}
	held := func(title string, run AgentRun) string {
		t.Helper()
		id := lab.ready(title)
		lab.move(id, workitem.InProgress)
		run.Story, run.Agent, run.Started = id, "builder-"+id, time.Now().UTC().Format(time.RFC3339)
		lab.l.dir.updateAgent(lab.root, func(s *AgentState) { s.put(&run) })
		return id
	}
	mcp := held("Waits for the MCP server", AgentRun{MCPHeld: true})
	_, err := Restart(ctx, lab.o, e, mcp)
	refusedAgentStepWant(t, "the restart of a start that waits for the MCP server", err, "agent.stop", mcp, "flai serve agent stop")
	image := held("Waits for its image", AgentRun{ImageHeld: true, ImageJob: "job-1"})
	_, err = Restart(ctx, lab.o, e, image)
	refusedAgentStepWant(t, "the restart of a start that waits for its image job", err, "agent.stop", image, "flai serve agent stop")
	var no *Refused
	if errors.As(err, &no) && !strings.Contains(no.Why, "waits for the image job job-1") {
		t.Errorf("the image-held refusal no longer names its job: %s", no.Why)
	}
	lab.cfg.Enabled = false
	_, err = Restart(ctx, lab.o, e, mcp)
	refusedAgentOffWant(t, "the restart while the agent action is off", err)
}
