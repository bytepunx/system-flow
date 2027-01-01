package serve

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// unwritable is what the send back's title names and the markdown lint
// refuses there, a bare address, so that quoting the thread's words does not
// save it: the step a close-out stops at, or a path in conflict.
const unwritable = "www.example.com/notes.md"

// unthreadedLab is a lab whose story's rebase and resolve job has its
// close-out stop at unwritable, or whose state job has its rebase stop on it,
// with its agent able to be started and a run of it on record, and a function
// that has the job of kind run, by asking for it or by entering its state,
// and answers it once it ended.
func unthreadedLab(t *testing.T, kind string) (*verifyLab, func() closeout.Job) {
	t.Helper()
	newLab := newResolveLab
	if kind == closeout.KindState {
		newLab = newStateLab
	}
	lab, fake, git := newLab(t)
	fake.answer = closeOutStopsWith(lab, unwritable, 0, verify.Finding{Path: "ui/list.tsx", Line: 12, Message: "an error"})
	if kind == closeout.KindState {
		git.conflicts = []string{unwritable}
		fake.answer = func([]string, io.Writer) int {
			_ = os.MkdirAll(filepath.Join(lab.worktree, "rebase-merge"), 0o755)
			return 1
		}
	}
	lab.pass.agentCan = func(string) error { return nil }
	lab.pass.o.Dir = Dir(t.TempDir())
	lab.pass.o.Dir.updateAgent(lab.repo.Root, func(s *AgentState) {
		s.put(&AgentRun{Story: lab.story, Agent: "agent-" + lab.story, Started: "2026-12-01T00:00:00Z", Ended: "2026-12-01T00:01:00Z", Outcome: OutcomeWorked})
	})
	return lab, func() closeout.Job {
		t.Helper()
		if kind == closeout.KindState {
			lab.moveStory(integration)
			lab.lookOnce()
			job, _ := lab.stateJob()
			return job
		}
		lab.start()
		lab.askResolve()
		return lab.endedJob()
	}
}

// recordStarts reports whether the launcher of the lab's project finds the
// story's agent to start from job's record.
func (lab *verifyLab) recordStarts(job closeout.Job) bool {
	lab.t.Helper()
	it, err := lab.repo.Get(lab.story)
	if err != nil {
		lab.t.Fatal(err)
	}
	got, ok := newLauncher(lab.pass.o, lab.pass.e).unthreadedJob(lab.repo, it)
	return ok && got.ID == job.ID
}

// unthreadedJournal is the lab's journal entries of a send back's thread that
// could not be opened.
func (lab *verifyLab) unthreadedJournal() []hostapi.Entry {
	lab.mu.Lock()
	defer lab.mu.Unlock()
	var out []hostapi.Entry
	for _, e := range lab.entries {
		if e.Method == sendBackThreadMethod {
			out = append(out, e)
		}
	}
	return out
}

// ADR-0432, I-0614: a rebase and resolve job and a state job whose send
// back's thread is refused, quoted too, still send the story back, with a
// record flai serve starts its agent from, and tell the operator on one
// thread on system-flow.yaml and in the journal, naming the error. Before
// ADR-0432 the story sat in progress with nobody on it.
func TestAJobThatCannotOpenItsThreadTellsTheOperator(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{closeout.KindResolve, closeout.KindState} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			lab, run := unthreadedLab(t, kind)
			lintProject(t, lab.repo.Root)
			job := run()
			if job.Kind != kind || job.Outcome != closeout.OutcomeSentBack || job.Thread != "" || !strings.Contains(job.Reason, "its thread could not be opened (") {
				t.Fatalf("the ended job: %+v", job)
			}
			for _, no := range []string{"has not been told", "flai thread new"} {
				if strings.Contains(job.Reason, no) {
					t.Errorf("the job's reason says %q: %s", no, job.Reason)
				}
			}
			if status, by := lab.status(); status != workitem.InProgress || by != storygit.SentBackAuthor {
				t.Errorf("the story is %s, last moved by %s; want it sent back", status, by)
			}
			if ths := lab.threadsOn(); len(ths) != 0 {
				t.Errorf("threads on the story: %+v", ths)
			}
			if !lab.recordStarts(job) {
				t.Errorf("flai serve starts no agent from the record: %+v", job)
			}
			ths, err := threads.OpenByFlai(lab.repo, manifest.File, forgeAuthor, unthreadedTitle(lab.story))
			if err != nil || len(ths) != 1 {
				t.Fatalf("the operator's threads: %+v, %v; want one", ths, err)
			}
			text := ths[0].Entries()[0].Text
			for _, want := range []string{"job " + job.ID + " sent " + lab.story + " back", "```text\n", "MD034", "flai serve starts " + lab.story + "'s agent from the job's record instead", "`" + closeout.JobLogPath(lab.repo.CacheDir(), job) + "`"} {
				if !strings.Contains(text, want) {
					t.Errorf("the operator's thread lacks %q:\n%s", want, text)
				}
			}
			js := lab.unthreadedJournal()
			if len(js) != 1 || js[0].Outcome != "failed" || js[0].By != job.By || !strings.Contains(js[0].Detail, lab.story+" job "+job.ID) ||
				!strings.Contains(js[0].Detail, "MD034") || !strings.HasSuffix(js[0].Detail, "the operator is told on "+ths[0].ID) {
				t.Errorf("the journal: %+v", js)
			}
		})
	}
}

// ADR-0432: with no thread able to be written at all, the operator's neither,
// the story is still sent back with a record its agent is started from, and
// the journal says that both failed.
func TestAJobThatCanWriteNoThreadSaysSoInTheJournal(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{closeout.KindResolve, closeout.KindState} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			lab, run := unthreadedLab(t, kind)
			// a file where the threads' folder belongs
			if err := os.WriteFile(threads.Dir(lab.repo), nil, 0o644); err != nil {
				t.Fatal(err)
			}
			job := run()
			if job.Outcome != closeout.OutcomeSentBack || job.Thread != "" || !lab.recordStarts(job) {
				t.Errorf("the ended job: %+v", job)
			}
			js := lab.unthreadedJournal()
			if len(js) != 1 || js[0].Outcome != "failed" || !strings.Contains(js[0].Detail, "its thread could not be opened: ") || !strings.Contains(js[0].Detail, "nor could the operator's on "+manifest.File+": ") {
				t.Errorf("the journal: %+v", js)
			}
		})
	}
}

// ADR-0432 §5: the operator's thread says whether flai serve starts the
// agent, and carries their step when it does not; another send back of the
// story with no thread adds an entry to the one open.
func TestTheOperatorsThreadSaysWhoTakesTheStory(t *testing.T) {
	t.Parallel()
	lab, _ := unthreadedLab(t, closeout.KindResolve)
	lintProject(t, lab.repo.Root)
	job := closeout.Job{ID: lab.story + "-1", Story: lab.story, Kind: closeout.KindResolve, By: "alex"}
	turnOn := actions.TurnOn(hostapi.ActionAgent)
	restart := actions.RestartAgent(lab.story)
	for i, tc := range []struct {
		set  func()
		says string
		acts []actions.Action
	}{
		{func() {}, "so the send back needs nothing from you", nil},
		{func() {
			lab.pass.agentCan = func(string) error { return withActions(errors.New("the agent host action is off"), turnOn) }
		}, "now it cannot: the agent host action is off.", []actions.Action{turnOn}},
		{func() { // words the lint refuses, a bare URL, are quoted whole
			lab.pass.agentCan = func(string) error { return errors.New("see https://example.com/why") }
		}, "now it cannot: see https://example.com/why.", nil},
		{func() {
			lab.pass.agentCan = func(string) error { return nil }
			lab.pass.o.Dir = Dir(t.TempDir())
		}, "**" + restart.Label + "** has flai serve start one", []actions.Action{restart}},
	} {
		tc.set()
		at := time.Now().Add(time.Duration(i) * time.Minute)
		lab.pass.o.Now = func() time.Time { return at }
		th := lab.pass.unthreaded(lab.repo, &job, errors.New("no space left on device"))
		if th == nil {
			t.Fatalf("send back %d: no thread", i)
		}
		es := th.Entries()
		if len(es) != i+1 || !strings.Contains(es[i].Text, tc.says) || !strings.Contains(es[i].Text, "```text\nno space left on device\n```") {
			t.Fatalf("send back %d: %d entries, the last:\n%s\nwant %q", i, len(es), es[len(es)-1].Text, tc.says)
		}
		klusterActSame(t, "the operator's entry", es[i].Actions, tc.acts)
	}
}

// sentBackNoThread moves story id from progress to review and back as flai
// does for a job of kind, and writes the record of that job, ended sent back
// with no thread.
func (lab *agentLab) sentBackNoThread(id, kind string) closeout.Job {
	lab.t.Helper()
	lab.move(id, workitem.Review)
	job := closeout.Job{ID: id + "-20261224T100000Z", Story: id, Kind: kind, By: "alex", Started: lab.now, Ended: lab.now, Verdict: closeout.VerdictStopped, StoppedAt: "web-lint", Outcome: closeout.OutcomeSentBack}
	reason := "rebase and resolve job " + job.ID + ": its close-out stopped at web-lint"
	if kind == closeout.KindState {
		job.State = workitem.Review
		reason = "state job " + job.ID + " on entering review: web-lint failed"
	}
	st, err := lab.repo.Get(id)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(st, workitem.InProgress, storygit.SentBackAuthor, reason, lab.now); err != nil {
		lab.t.Fatal(err)
	}
	job.Reason = reason + "; but its thread could not be opened (no space left on device), so this record says why it was sent back"
	lab.writeJob(job)
	return job
}

// writeJob writes job's record in the lab's project.
func (lab *agentLab) writeJob(job closeout.Job) {
	lab.t.Helper()
	dir := closeout.Dir(lab.repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := closeout.WriteJob(dir, job); err != nil {
		lab.t.Fatal(err)
	}
}

// ADR-0432 §1, §2, §4: a story a job sent back with no thread gets its agent
// started from the job's record, by a flai serve started since too, in its
// last session where it has one, spending no automatic restart, told the
// job, its reason, and its log; and once, a second look and another flai
// serve starting nothing.
func TestAStorySentBackWithNoThreadGetsItsAgentFromTheRecord(t *testing.T) {
	for _, tc := range []struct{ name, kind, session, again string }{
		{"rebase and resolve, in its session", closeout.KindResolve, "earlier", "it is accepted again after that move"},
		{"state job, in a new session", closeout.KindState, "", "the state's job runs again once"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lab := newAgentLab(t)
			ctx := context.Background()
			lab.cfg.Command = nil
			lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: lab.stub}}
			id := lab.putEnded("Sent back with no thread", AgentRun{Outcome: OutcomeWorked})
			lab.setAgent(id, &manifest.Agent{Harness: harness.ClaudeCode})
			lab.endedAgo(id, 2*time.Minute)
			lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
				r := *s.Stories[id]
				r.Session = tc.session
				s.put(&r)
			})
			job := lab.sentBackNoThread(id, tc.kind)
			before := lab.run(id).Started
			lab.launcher().look(ctx, false)
			waitFor(t, "it ran for the send back", func() bool { r := lab.run(id); return r.Started != before && !r.live() })
			again := lab.run(id)
			if again.AutoRestarts != 0 || again.Agent != "builder-"+id || tc.session != "" && again.Session != tc.session {
				t.Errorf("the run for the send back: %+v", again)
			}
			got, _ := os.ReadFile(filepath.Join(lab.outDir, id+".txt"))
			for _, want := range []string{"flai serve's job " + job.ID + " sent it back", "there is no thread to read", job.Reason, closeout.JobLogPath(lab.repo.CacheDir(), job), tc.again} {
				if !strings.Contains(string(got), want) {
					t.Errorf("the agent was given\n%s\nwithout %q", got, want)
				}
			}
			var started []string
			for _, e := range lab.entries() {
				if e.Method == "serve.agent" && strings.HasPrefix(e.Detail, "started ") {
					started = append(started, e.Detail)
				}
			}
			if len(started) != 1 || !strings.Contains(started[0], "on the record of job "+job.ID+", which could not open its thread") {
				t.Errorf("the journal's starts: %q", started)
			}
			// the run ended with the story in progress, which an automatic
			// restart, not the record, would take up
			lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
				r := *s.Stories[id]
				r.Outcome = OutcomeWorked
				s.put(&r)
			})
			lab.l.look(ctx, false)
			lab.launcher().look(ctx, false)
			if r := lab.run(id); r.Started != again.Started || r.PID != again.PID {
				t.Errorf("started again from the same record: %+v", r)
			}
		})
	}
}

// ADR-0432 §1, §3: what a send back with no thread does not start an agent
// for. A record that cannot be read is warned of once, not at each look.
func TestASentBackRecordStartsNoAgentWhenItShouldNot(t *testing.T) {
	ctx := context.Background()
	record := func(lab *agentLab, job closeout.Job) string {
		return closeout.File(closeout.Dir(lab.repo.CacheDir()), job.Story, closeout.JobSuffix)
	}
	for _, tc := range []struct {
		name string
		run  AgentRun
		set  func(lab *agentLab, id string, job closeout.Job)
		warn int
	}{
		{name: "its story is blocked by hand", set: func(lab *agentLab, id string, _ closeout.Job) {
			st, _ := lab.repo.Get(id)
			if err := workitem.BlockItem(st, "the CI runner", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
			if err := lab.repo.Save(st); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{name: "the operator stopped its run", run: AgentRun{Outcome: OutcomeStopped, Stopped: "2026-10-06T00:00:00Z"}},
		{name: "the agent action is off", set: func(lab *agentLab, _ string, _ closeout.Job) { lab.cfg.Enabled = false }},
		{name: "its agent runs elsewhere", set: func(lab *agentLab, id string, _ closeout.Job) {
			lab.setAgent(id, &manifest.Agent{Harness: harness.None})
		}},
		{name: "flai serve never ran an agent for it", set: func(lab *agentLab, id string, _ closeout.Job) {
			lab.l.dir.updateAgent(lab.root, func(s *AgentState) { delete(s.Stories, id) })
		}},
		{name: "its story is back in review", set: func(lab *agentLab, id string, _ closeout.Job) { lab.move(id, workitem.Review) }},
		{name: "its story was sent back by hand since", set: func(lab *agentLab, id string, _ closeout.Job) {
			lab.move(id, workitem.Review)
			st, _ := lab.repo.Get(id)
			if _, err := lab.repo.Transition(st, workitem.InProgress, "alex", "one more thing", lab.now.Add(time.Second)); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{name: "flai sent its story back for another reason since", set: func(lab *agentLab, id string, _ closeout.Job) {
			lab.move(id, workitem.Review)
			st, _ := lab.repo.Get(id)
			if _, err := lab.repo.Transition(st, workitem.InProgress, storygit.SentBackAuthor, "the required check ci failed", lab.now.Add(time.Second)); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{name: "the record is missing", set: func(lab *agentLab, _ string, job closeout.Job) {
			if err := os.Remove(record(lab, job)); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{name: "the record cannot be read", warn: 1, set: func(lab *agentLab, _ string, job closeout.Job) {
			if err := os.WriteFile(record(lab, job), []byte("{"), 0o644); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{name: "the record names its thread", set: func(lab *agentLab, _ string, job closeout.Job) {
			job.Thread = "TH-0009"
			lab.writeJob(job)
		}},
		{name: "the record's job still runs", set: func(lab *agentLab, _ string, job closeout.Job) {
			job.Ended = time.Time{}
			lab.writeJob(job)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lab := newAgentLab(t)
			if tc.run.Outcome == "" {
				tc.run.Outcome = OutcomeWorked
			}
			id := lab.putEnded("Sent back", tc.run)
			lab.endedAgo(id, 2*time.Minute)
			job := lab.sentBackNoThread(id, closeout.KindResolve)
			if tc.set != nil {
				tc.set(lab, id, job)
			}
			lab.l.look(ctx, false)
			lab.l.look(ctx, false)
			if r := lab.run(id); r != nil && (r.Session != "earlier" || r.live()) {
				t.Errorf("started: %+v", r)
			}
			if j := lab.entries(); len(j) != 0 {
				t.Errorf("journal: %+v", j)
			}
			if got := lab.logged("job of a story sent back not read"); got != tc.warn {
				t.Errorf("warned %d times of a record not read, want %d", got, tc.warn)
			}
		})
	}
}
