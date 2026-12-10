package workitem

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/mdlint"
)

func TestOpenQuestions(t *testing.T) {
	body := "## Open questions\n- First?\n  continued here\n* Second?\n<!-- threads:start -->\n- TH-0001 generated\n<!-- threads:end -->\n- Third?\n\n## Log\n"
	got := OpenQuestions(body)
	if strings.Join(got, "|") != "First? continued here|Second?|Third?" {
		t.Errorf("questions: %q", got)
	}
	if OpenQuestions("## Log\n") != nil {
		t.Error("nothing to find must find nothing")
	}
}

// A story's narrative that still has a hand-written open question refuses
// to go to review (S-0089): the operator's answer, not the agent's guess,
// is what the story needs before it can be reviewed.
func TestMoveToReviewRefusesAnOpenQuestion(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "E", "")
	s := mustCreate(t, r, Story, "S", "E-0001")
	s.Body = strings.Replace(s.Body, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [ ] works\n", 1)
	_ = r.Save(s)
	mustMove(t, r, s, Ready, "")
	mustMove(t, r, s, InProgress, "")
	mustCreate(t, r, Task, "T", "S-0001")
	s, _ = r.Get("S-0001")

	if _, err := r.OpenStream(s, StreamOptions{Agent: "test", Now: t0}); err != nil {
		t.Fatal(err)
	}
	n, err := ReadNarrative(r.NarrativePath("S-0001"))
	if err != nil {
		t.Fatal(err)
	}
	n.Body = strings.Replace(n.Body, "## Open questions\n", "## Open questions\n- Which port should it use?\n", 1)
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}

	items, _ := r.List(false)
	if _, err := r.Move(s, Review, MoveOptions{Now: t0, Items: items}); err == nil ||
		!strings.Contains(err.Error(), "Which port should it use?") {
		t.Errorf("review with an open question must be refused, saying which: %v", err)
	}

	// removing it (by hand, as the convention has it) lets the move through
	n, _ = ReadNarrative(r.NarrativePath("S-0001"))
	n.Body = strings.Replace(n.Body, "- Which port should it use?\n", "", 1)
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}
	items, _ = r.List(false)
	if _, err := r.Move(s, Review, MoveOptions{Now: t0, Items: items}); err != nil {
		t.Errorf("review once the question is gone: %v", err)
	}
}

// A story with no stream open yet has no narrative to check, so nothing
// here refuses it: the "at least one task" rule still applies on its own.
func TestMoveToReviewWithNoNarrativeIsUnaffected(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "E", "")
	s := mustCreate(t, r, Story, "S", "E-0001")
	s.Body = strings.Replace(s.Body, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [ ] works\n", 1)
	_ = r.Save(s)
	mustMove(t, r, s, Ready, "")
	mustMove(t, r, s, InProgress, "")
	mustCreate(t, r, Task, "T", "S-0001")
	s, _ = r.Get("S-0001")
	items, _ := r.List(false)
	if _, err := r.Move(s, Review, MoveOptions{Now: t0, Items: items}); err != nil {
		t.Errorf("review with no narrative: %v", err)
	}
}

func openStreamWithQuestion(t *testing.T, r *Repo, question string) *Item {
	t.Helper()
	mustCreate(t, r, Epic, "E", "")
	s := mustCreate(t, r, Story, "S", "E-0001")
	s.Body = strings.Replace(s.Body, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [ ] works\n", 1)
	_ = r.Save(s)
	mustMove(t, r, s, Ready, "")
	mustMove(t, r, s, InProgress, "")
	mustCreate(t, r, Task, "T", "S-0001")
	s, _ = r.Get("S-0001")
	if _, err := r.OpenStream(s, StreamOptions{Agent: "test", Now: t0}); err != nil {
		t.Fatal(err)
	}
	n, err := ReadNarrative(r.NarrativePath("S-0001"))
	if err != nil {
		t.Fatal(err)
	}
	n.Body = strings.Replace(n.Body, "## Open questions\n", "## Open questions\n- "+question+"\n", 1)
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}
	return s
}

// Answering moves the question out of Open questions and into Decisions
// with the answer beside it (design/system/agent-narrative.md: "Answered
// questions move to Decisions", S-0090).
func TestAnswerOpenQuestion(t *testing.T) {
	r := newProject(t)
	openStreamWithQuestion(t, r, "Which port should it use?")

	n, err := r.AnswerOpenQuestion("S-0001", "Which port should it use?", "Nine.", "alex", t0)
	if err != nil {
		t.Fatal(err)
	}
	if OpenQuestions(n.Body) != nil {
		t.Errorf("question still open: %q", OpenQuestions(n.Body))
	}
	if !strings.Contains(n.Body, "Which port should it use?") || !strings.Contains(n.Body, "Nine.") ||
		!strings.Contains(n.Body, "answered by alex") {
		t.Errorf("decision not recorded:\n%s", n.Body)
	}
	decisions := n.Body[strings.Index(n.Body, "## Decisions"):strings.Index(n.Body, "## Open questions")]
	if !strings.Contains(decisions, "Which port should it use?") {
		t.Errorf("answer landed outside Decisions:\n%s", n.Body)
	}

	// once it is gone, answering it again is refused, not silently a no-op
	if _, err := r.AnswerOpenQuestion("S-0001", "Which port should it use?", "again", "alex", t0); err == nil {
		t.Error("answering a question twice must be refused")
	}
}

// The two halves meet (S-0089, S-0090): a question blocks review until it is
// answered, and answering it, not deleting it by hand, is what lets the story
// through.
func TestAnsweringAnOpenQuestionUnblocksReview(t *testing.T) {
	r := newProject(t)
	s := openStreamWithQuestion(t, r, "Which port should it use?")
	items, _ := r.List(false)
	if _, err := r.Move(s, Review, MoveOptions{Now: t0, Items: items}); err == nil {
		t.Fatal("review with an unanswered question must be refused")
	}
	if _, err := r.AnswerOpenQuestion("S-0001", "Which port should it use?", "Nine.", "alex", t0); err != nil {
		t.Fatal(err)
	}
	s, _ = r.Get("S-0001")
	items, _ = r.List(false)
	if _, err := r.Move(s, Review, MoveOptions{Now: t0, Items: items}); err != nil {
		t.Errorf("review once the question is answered: %v", err)
	}
}

func TestAnswerOpenQuestionRefusesWhatDoesNotMatch(t *testing.T) {
	r := newProject(t)
	openStreamWithQuestion(t, r, "Which port should it use?")
	if _, err := r.AnswerOpenQuestion("S-0001", "A different question", "x", "alex", t0); err == nil ||
		!strings.Contains(err.Error(), "no open question matching") {
		t.Errorf("unmatched question: %v", err)
	}
	if _, err := r.AnswerOpenQuestion("S-9999", "x", "y", "alex", t0); err == nil {
		t.Error("no such story must be refused")
	}
}

// A multi-line question (a continuation, as OpenQuestions joins it) is
// removed as one bullet, continuation lines included.
func TestAnswerOpenQuestionRemovesAContinuedBullet(t *testing.T) {
	r := newProject(t)
	openStreamWithQuestion(t, r, "First line")
	n, _ := ReadNarrative(r.NarrativePath("S-0001"))
	n.Body = strings.Replace(n.Body, "- First line\n", "- First line\n  more of it\n- Second?\n", 1)
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}
	n, err := r.AnswerOpenQuestion("S-0001", "First line more of it", "done", "alex", t0)
	if err != nil {
		t.Fatal(err)
	}
	if got := OpenQuestions(n.Body); len(got) != 1 || got[0] != "Second?" {
		t.Errorf("the other question should remain: %q", got)
	}
}

// I-0139: answering the only open question of a narrative in the template's
// layout leaves one blank line between ## Open questions and ## Log, not the
// two that were around the bullet; a bullet between two others leaves them
// adjacent.
func TestAnswerOpenQuestionLeavesOneBlankLine(t *testing.T) {
	r := inProgressStream(t)
	n, err := r.AnswerOpenQuestion("S-0001", "Which?", "This one.", "alex", t0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(n.Body, "## Open questions\n\n## Log") || strings.Contains(n.Body, "\n\n\n") {
		t.Errorf("want one blank line where the question was:\n%s", n.Body)
	}
	if got := readFile(t, n.Path); strings.Contains(got, "\n\n\n") {
		t.Errorf("saved narrative has two blank lines:\n%s", got)
	}

	n.Body = strings.Replace(n.Body, "## Open questions\n\n", "## Open questions\n\n- A?\n- B?\n- C?\n\n", 1)
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}
	n, err = r.AnswerOpenQuestion("S-0001", "B?", "Yes.", "alex", t0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(n.Body, "## Open questions\n\n- A?\n- C?\n\n## Log") {
		t.Errorf("want the other two questions together:\n%s", n.Body)
	}
}

// An answer that would bring a markdown finding is refused, with the rule,
// and the narrative is left as it was.
func TestAnswerOpenQuestionRefusesWhatTheLintRejects(t *testing.T) {
	r := inProgressStream(t)
	path := r.NarrativePath("S-0001")
	before := readFile(t, path)
	var le *mdlint.Error
	if _, err := r.AnswerOpenQuestion("S-0001", "Which?", "One.\n\n\nTwo.", "alex", t0); !errors.As(err, &le) || le.Findings[0].Rule != "MD012" {
		t.Fatalf("want an MD012 refusal, got %v", err)
	}
	if readFile(t, path) != before {
		t.Error("a refused answer must write nothing")
	}
}

// stateBody is a narrative with something in every section.
const stateBody = "\n# S-0001 S\n\n## Context\n\nWhy.\n\n## Current state\n\nOld state.\n\n## Next steps\n\n1. Old step.\n\n## Decisions\n\n- One.\n\n## Open questions\n\n- Which?\n\n## Log\n\n### 2026-09-15T20:00:00Z\nStream opened.\n"

// inProgressStream is S-0001, in progress, with stateBody for its narrative,
// in a project whose markdown lint is the template's.
func inProgressStream(t *testing.T) *Repo {
	t.Helper()
	r := lintProject(t)
	s, err := r.Create(NewOptions{Type: Story, Title: "S", Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	s.Status = InProgress
	if err := r.Save(s); err != nil {
		t.Fatal(err)
	}
	n, err := r.OpenStream(s, StreamOptions{Agent: "a", Session: "s1", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	n.Body = stateBody
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}
	return r
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// S-0271: both sections are replaced, every other byte of the body stays as
// it was, nothing is logged, and the index shows the new stamp and agent.
func TestSetStreamStateReplacesBothSections(t *testing.T) {
	r := inProgressStream(t)
	later := t0.Add(time.Hour)
	res, err := r.SetStreamState("S-0001", "New state.\n\nMore of it.\n", "1. Step one.\n2. Step two.", StreamOptions{Agent: "b", Now: later})
	if err != nil {
		t.Fatal(err)
	}
	stamp := later.Format(TimeFormat)
	if !res.Changed || strings.Join(res.Written, "|") != "Current state|Next steps" || res.Updated != stamp ||
		res.Stream != "S-0001" || res.Path != r.NarrativePath("S-0001") {
		t.Errorf("result: %+v", res)
	}
	n, err := ReadNarrative(r.NarrativePath("S-0001"))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(stateBody, "## Current state\n\nOld state.\n\n## Next steps\n\n1. Old step.\n",
		"## Current state\n\nNew state.\n\nMore of it.\n\n## Next steps\n\n1. Step one.\n2. Step two.\n", 1)
	if n.Body != want {
		t.Errorf("body:\n%s\nwant:\n%s", n.Body, want)
	}
	if n.Updated != stamp || n.Agent != "b" || n.Session != "s1" || n.Title != "S" {
		t.Errorf("front matter: %+v", n)
	}
	if index := readFile(t, filepath.Join(r.AgentsDir(), "index.md")); !strings.Contains(index, "| b | "+stamp+" |") {
		t.Errorf("index does not show the write:\n%s", index)
	}
}

// S-0668, I-0277: Context is replaced, each decision is appended as a bullet
// under Decisions, each question as a dated bullet under Open questions, and
// every other section stays as it was. Written lists them in template order.
func TestWriteStreamStateWritesContextDecisionsAndQuestions(t *testing.T) {
	r := inProgressStream(t)
	later := t0.Add(time.Hour)
	res, err := r.WriteStreamState("S-0001", StreamText{
		Context:   "Why, now.",
		Decisions: []string{"Two, since one was not enough.", "- Three.\nWith a second line."},
		Questions: []string{"Which port?", "  "},
	}, StreamOptions{Agent: "b", Now: later})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Changed || strings.Join(res.Written, "|") != "Context|Decisions|Open questions" || res.Updated != later.Format(TimeFormat) {
		t.Errorf("result: %+v", res)
	}
	n, err := ReadNarrative(r.NarrativePath("S-0001"))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer(
		"## Context\n\nWhy.\n", "## Context\n\nWhy, now.\n",
		"- One.\n", "- One.\n- Two, since one was not enough.\n- Three.\n  With a second line.\n",
		"- Which?\n", "- Which?\n- 2026-09-15: Which port?\n",
	).Replace(stateBody)
	if n.Body != want {
		t.Errorf("body:\n%s\nwant:\n%s", n.Body, want)
	}
	if got := OpenQuestions(n.Body); strings.Join(got, "|") != "Which?|2026-09-15: Which port?" {
		t.Errorf("open questions: %q", got)
	}

	// The same context again writes nothing; a decision always appends.
	res, err = r.WriteStreamState("S-0001", StreamText{Context: "Why, now."}, StreamOptions{Now: later.Add(time.Hour)})
	if err != nil || res.Changed || strings.Join(res.Written, "|") != "Context" {
		t.Errorf("the same context again: %+v, %v", res, err)
	}
	res, err = r.WriteStreamState("S-0001", StreamText{Decisions: []string{"Two, since one was not enough."}}, StreamOptions{Now: later})
	if err != nil || !res.Changed {
		t.Errorf("the same decision again: %+v, %v", res, err)
	}
	if s, _ := NarrativeSection(readFile(t, n.Path), DecisionsSection); strings.Count(s.Text, "Two, since") != 2 {
		t.Errorf("a decision given again must be appended again:\n%s", s.Text)
	}

	// Only blank entries is giving nothing, which is refused naming all five.
	if _, err := r.WriteStreamState("S-0001", StreamText{Decisions: []string{" "}, Questions: []string{""}}, StreamOptions{Now: t0}); err == nil ||
		!strings.Contains(err.Error(), "give the current state, the next steps, the context, a decision, or a question") {
		t.Errorf("only blank entries: %v", err)
	}
	// A second-level heading in a decision is refused as in the state.
	if _, err := r.WriteStreamState("S-0001", StreamText{Decisions: []string{"x\n## Log"}}, StreamOptions{Now: t0}); err == nil || !strings.Contains(err.Error(), "use ### or deeper") {
		t.Errorf("a heading in a decision: %v", err)
	}
}

// I-0344: a task file of another story that holds only PLACEHOLDER, as one
// does for the moment it is half-written, once failed the list the index is
// written from, so stream_state wrote the narrative and failed on the index.
// Both are written now, and the index still has every stream's status.
func TestWriteStreamStateWritesTheIndexPastAnUnreadableItem(t *testing.T) {
	r := inProgressStream(t)
	other := mustCreate(t, r, Story, "Other", "")
	task := mustCreate(t, r, Task, "Half-written", other.ID)
	if err := os.WriteFile(task.Path, []byte("PLACEHOLDER"), 0o644); err != nil {
		t.Fatal(err)
	}
	later := t0.Add(time.Hour)
	res, err := r.WriteStreamState("S-0001", StreamText{Current: "Past it."}, StreamOptions{Agent: "b", Now: later})
	if err != nil {
		t.Fatalf("stream state with an unreadable task file: %v", err)
	}
	if !res.Changed {
		t.Errorf("result: %+v", res)
	}
	n, err := ReadNarrative(r.NarrativePath("S-0001"))
	if err != nil {
		t.Fatal(err)
	}
	if s, _ := NarrativeSection(n.Body, CurrentState); s.Text != "Past it." {
		t.Errorf("current state: %q", s.Text)
	}
	stamp := later.Format(TimeFormat)
	if index := readFile(t, filepath.Join(r.AgentsDir(), "index.md")); !strings.Contains(index, "| [S-0001](S-0001.md) | S | in-progress | b | "+stamp+" |") {
		t.Errorf("index does not show the write with the stream's status:\n%s", index)
	}
	if bad := r.Unreadable(); len(bad) != 1 || bad[0].Path != task.Path {
		t.Errorf("unreadable: %+v, want the task file the list left out", bad)
	}
}

// I-0391: log entries and states written to one narrative at once, each a
// read and a save of the whole file, are all kept. Without the narratives
// lock a writer saves a copy read before another's save, and the other's
// entry or state is lost.
func TestConcurrentLogAndStateWritesKeepEveryChange(t *testing.T) {
	r := inProgressStream(t)
	// Each writer waits a while between its read and its save, as a slow
	// disk would, so that without the lock every writer reads before another
	// saves and the race I-0391 lost is lost every run, on one core too.
	orig := beforeNarrativeSave
	t.Cleanup(func() { beforeNarrativeSave = orig })
	beforeNarrativeSave = func() { time.Sleep(5 * time.Millisecond) }
	const logs, states = 8, 4
	start := make(chan struct{})
	errs := make(chan error, logs+states)
	var wg sync.WaitGroup
	for i := range logs {
		wg.Go(func() {
			<-start
			// each entry at an hour of its own, so each has a heading of its own
			at := t0.Add(time.Duration(i+1) * time.Hour)
			if _, err := r.LogStream("S-0001", fmt.Sprintf("Entry %d.", i), StreamOptions{Agent: "a", Now: at}); err != nil {
				errs <- fmt.Errorf("log entry %d: %w", i, err)
			}
		})
	}
	// the states one after the other, so that the last written is known
	wg.Go(func() {
		<-start
		for i := range states {
			text := StreamText{Current: fmt.Sprintf("State %d.", i), Decisions: []string{fmt.Sprintf("Decision %d.", i)}}
			if _, err := r.WriteStreamState("S-0001", text, StreamOptions{Agent: "b", Now: t0.Add(time.Duration(i+1) * time.Minute)}); err != nil {
				errs <- fmt.Errorf("state %d: %w", i, err)
			}
		}
	})
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	n, err := ReadNarrative(r.NarrativePath("S-0001"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range logs {
		if !strings.Contains(n.Body, fmt.Sprintf("\nEntry %d.\n", i)) {
			t.Errorf("log entry %d was lost:\n%s", i, n.Body)
		}
	}
	for i := range states {
		if !strings.Contains(n.Body, fmt.Sprintf("\n- Decision %d.\n", i)) {
			t.Errorf("decision %d was lost:\n%s", i, n.Body)
		}
	}
	if s, _ := NarrativeSection(n.Body, CurrentState); s.Text != fmt.Sprintf("State %d.", states-1) {
		t.Errorf("current state: %q, want the last written, State %d.", s.Text, states-1)
	}
}

// WriteStreamState saves the narrative and writes the index under one hold
// of the narratives lock, .flai-cache/narratives.lock in the main checkout:
// the lock is not reentrant, so a second take by its holder would wait on
// itself until it timed out.
func TestWriteStreamStateWritesTheIndexUnderOneHoldOfTheLock(t *testing.T) {
	r := inProgressStream(t)
	want := filepath.Join(r.CacheDir(), "narratives.lock")
	orig := lockFile
	t.Cleanup(func() { lockFile = orig })
	taken, held := 0, 0
	lockFile = func(path string, wait time.Duration) (func(), error) {
		if filepath.Base(path) != "narratives.lock" {
			return orig(path, wait)
		}
		taken++
		if path != want {
			t.Errorf("narratives lock at %s, want %s", path, want)
		}
		if held > 0 {
			return nil, fmt.Errorf("the narratives lock was taken again by its holder")
		}
		unlock, err := orig(path, wait)
		if err != nil {
			return nil, err
		}
		held++
		return func() { held--; unlock() }, nil
	}
	later := t0.Add(time.Hour)
	if _, err := r.SetStreamState("S-0001", "Locked once.", "", StreamOptions{Agent: "b", Now: later}); err != nil {
		t.Fatal(err)
	}
	if taken != 1 || held != 0 {
		t.Errorf("narratives lock taken %d times and held %d after, want taken once and let go", taken, held)
	}
	if index := readFile(t, filepath.Join(r.AgentsDir(), "index.md")); !strings.Contains(index, "| b | "+later.Format(TimeFormat)+" |") {
		t.Errorf("index does not show the write:\n%s", index)
	}
}

// A question is written above the block that mirrors threads, which stays
// byte for byte as it was; OpenQuestions lists it and AnswerOpenQuestion
// moves it to Decisions. Writing it by replacing the whole section would
// lose the block, and this test fails.
func TestWriteStreamStateKeepsTheThreadsBlock(t *testing.T) {
	r := inProgressStream(t)
	block := "<!-- threads:start -->\n- [TH-0007](../threads/TH-0007-x.md) Which way? (awaiting operator)\n<!-- threads:end -->\n"
	n, _ := ReadNarrative(r.NarrativePath("S-0001"))
	n.Body = strings.Replace(n.Body, "- Which?\n", "- Which?\n\n"+block, 1)
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.WriteStreamState("S-0001", StreamText{Questions: []string{"Which port?"}}, StreamOptions{Now: t0}); err != nil {
		t.Fatal(err)
	}
	n, _ = ReadNarrative(r.NarrativePath("S-0001"))
	if !strings.Contains(n.Body, "## Open questions\n\n- Which?\n- 2026-09-15: Which port?\n\n"+block+"\n## Log") {
		t.Errorf("want the question above the threads block, the block unchanged:\n%s", n.Body)
	}
	if got := OpenQuestions(n.Body); strings.Join(got, "|") != "Which?|2026-09-15: Which port?" {
		t.Errorf("open questions: %q", got)
	}
	n, err := r.AnswerOpenQuestion("S-0001", "2026-09-15: Which port?", "Nine.", "alex", t0)
	if err != nil {
		t.Fatal(err)
	}
	if got := OpenQuestions(n.Body); strings.Join(got, "|") != "Which?" {
		t.Errorf("answered question still open: %q", got)
	}
	if s, _ := NarrativeSection(n.Body, DecisionsSection); !strings.Contains(s.Text, "Which port? — Nine.") {
		t.Errorf("answer not in Decisions:\n%s", s.Text)
	}
	if !strings.Contains(n.Body, block) {
		t.Errorf("the threads block changed:\n%s", n.Body)
	}

	// A section holding only the block gets the question above it too.
	n.Body = strings.Replace(n.Body, "- Which?\n\n", "", 1)
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.WriteStreamState("S-0001", StreamText{Questions: []string{"Only one?"}}, StreamOptions{Now: t0}); err != nil {
		t.Fatal(err)
	}
	n, _ = ReadNarrative(r.NarrativePath("S-0001"))
	if !strings.Contains(n.Body, "## Open questions\n\n- 2026-09-15: Only one?\n\n"+block) {
		t.Errorf("want the question above the block:\n%s", n.Body)
	}
}

// Empty sections, and missing ones, get their bullets with one blank line on
// each side, where the template puts the section.
func TestWriteStreamStateAppendsToEmptyAndMissingSections(t *testing.T) {
	r := inProgressStream(t)
	n, _ := ReadNarrative(r.NarrativePath("S-0001"))
	n.Body = "\n# S-0001 S\n\n## Context\n\n## Current state\n\nNow.\n\n## Decisions\n\n## Open questions\n\n## Log\n"
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.WriteStreamState("S-0001", StreamText{Context: "Why.", Decisions: []string{"D."}, Questions: []string{"Q?"}}, StreamOptions{Now: t0}); err != nil {
		t.Fatal(err)
	}
	n, _ = ReadNarrative(r.NarrativePath("S-0001"))
	if want := "\n# S-0001 S\n\n## Context\n\nWhy.\n\n## Current state\n\nNow.\n\n## Decisions\n\n- D.\n\n## Open questions\n\n- 2026-09-15: Q?\n\n## Log\n"; n.Body != want {
		t.Errorf("empty sections:\n%q\nwant:\n%q", n.Body, want)
	}

	n.Body = "\n# S-0001 S\n\n## Current state\n\nNow.\n\n## Log\n"
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.WriteStreamState("S-0001", StreamText{Decisions: []string{"D."}, Questions: []string{"Q?"}}, StreamOptions{Now: t0}); err != nil {
		t.Fatal(err)
	}
	n, _ = ReadNarrative(r.NarrativePath("S-0001"))
	if want := "\n# S-0001 S\n\n## Current state\n\nNow.\n\n## Decisions\n\n- D.\n\n## Open questions\n\n- 2026-09-15: Q?\n\n## Log\n"; n.Body != want {
		t.Errorf("missing sections:\n%q\nwant:\n%q", n.Body, want)
	}
}

// Text left out leaves its section as it was; giving neither is refused; the
// same text again writes nothing.
func TestSetStreamStateLeavesASectionLeftOut(t *testing.T) {
	r := inProgressStream(t)
	path := r.NarrativePath("S-0001")
	res, err := r.SetStreamState("S-0001", "", "- Only the steps.", StreamOptions{Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(res.Written, "|") != "Next steps" {
		t.Errorf("written: %q", res.Written)
	}
	body := readFile(t, path)
	if s, _ := NarrativeSection(body, CurrentState); s.Text != "Old state." {
		t.Errorf("current state left out was changed: %q", s.Text)
	}
	if s, _ := NarrativeSection(body, NextSteps); s.Text != "- Only the steps." {
		t.Errorf("next steps: %q", s.Text)
	}

	if _, err := r.SetStreamState("S-0001", "Only the state.", "  \n", StreamOptions{Now: t0}); err != nil {
		t.Fatal(err)
	}
	body = readFile(t, path)
	if s, _ := NarrativeSection(body, NextSteps); s.Text != "- Only the steps." {
		t.Errorf("next steps left out was changed: %q", s.Text)
	}
	if s, _ := NarrativeSection(body, CurrentState); s.Text != "Only the state." {
		t.Errorf("current state: %q", s.Text)
	}

	if _, err := r.SetStreamState("S-0001", " ", "", StreamOptions{Now: t0}); err == nil || !strings.Contains(err.Error(), "give the current state, the next steps, the context, a decision, or a question") {
		t.Errorf("neither text: %v", err)
	}
	res, err = r.SetStreamState("S-0001", "Only the state.", "", StreamOptions{Now: t0.Add(time.Hour)})
	if err != nil || res.Changed || res.Updated != t0.Format(TimeFormat) {
		t.Errorf("the same text again: %+v, %v", res, err)
	}
	if readFile(t, path) != body {
		t.Error("nothing to change must write nothing")
	}
}

// A story not in progress or in review, or with no narrative, is refused
// with its state and what to do, and its narrative is left as it was.
func TestSetStreamStateRefusesAStoryItMayNotWrite(t *testing.T) {
	r := inProgressStream(t)
	path := r.NarrativePath("S-0001")
	was := readFile(t, path)
	var refused *StreamRefusedError
	for status, todo := range map[string]string{Ready: "`flai move S-0001 in-progress`", Done: "narrative is finished", Backlog: "`flai move S-0001 in-progress`"} {
		s, _ := r.Get("S-0001")
		s.Status = status
		if err := r.Save(s); err != nil {
			t.Fatal(err)
		}
		_, err := r.SetStreamState("S-0001", "New.", "1. Next.", StreamOptions{Now: t0})
		if !errors.As(err, &refused) || refused.Status != status || !strings.Contains(err.Error(), "S-0001 is "+status) || !strings.Contains(err.Error(), todo) {
			t.Errorf("%s: %v", status, err)
		}
		if readFile(t, path) != was {
			t.Errorf("%s: the narrative was changed", status)
		}
	}
	s, _ := r.Get("S-0001")
	s.Status = Review
	if err := r.Save(s); err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetStreamState("S-0001", "In review.", "", StreamOptions{Now: t0}); err != nil {
		t.Errorf("a story in review: %v", err)
	}

	other, err := r.Create(NewOptions{Type: Story, Title: "Other", Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	other.Status = InProgress
	if err := r.Save(other); err != nil {
		t.Fatal(err)
	}
	_, err = r.SetStreamState("S-0002", "New.", "", StreamOptions{Now: t0})
	if !errors.As(err, &refused) || refused.Status != InProgress || !strings.Contains(err.Error(), "no narrative") || !strings.Contains(err.Error(), "`flai stream open S-0002`") {
		t.Errorf("no narrative: %v", err)
	}
	if _, err := os.Stat(r.NarrativePath("S-0002")); !os.IsNotExist(err) {
		t.Errorf("no narrative must be made: %v", err)
	}
	if _, err := r.SetStreamState("S-9999", "New.", "", StreamOptions{Now: t0}); !errors.Is(err, ErrNotFound) {
		t.Errorf("no such story: %v", err)
	}
}

// Text the lint rejects, or that holds a heading that would end the section,
// is refused and the narrative is left as it was.
func TestSetStreamStateRefusesTextTheLintRejects(t *testing.T) {
	r := inProgressStream(t)
	path := r.NarrativePath("S-0001")
	was := readFile(t, path)
	var le *mdlint.Error
	if _, err := r.SetStreamState("S-0001", "Fine.", "1. Do it.\n\n**Looks like a heading**", StreamOptions{Now: t0}); !errors.As(err, &le) || le.Findings[0].Rule != "MD036" {
		t.Errorf("text the lint rejects: %v", err)
	}
	if _, err := r.SetStreamState("S-0001", "Fine.\n\n## Decisions\n\n- Sneaked in.", "", StreamOptions{Now: t0}); err == nil || !strings.Contains(err.Error(), "use ### or deeper") {
		t.Errorf("a second-level heading in the text: %v", err)
	}
	if readFile(t, path) != was {
		t.Error("a refused write changed the narrative")
	}
}

// A section the narrative lacks is inserted where the template puts it.
func TestSetStreamStateInsertsAMissingSection(t *testing.T) {
	r := inProgressStream(t)
	n, _ := ReadNarrative(r.NarrativePath("S-0001"))
	n.Body = strings.Replace(n.Body, "## Next steps\n\n1. Old step.\n\n", "", 1)
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetStreamState("S-0001", "", "1. Back again.", StreamOptions{Now: t0}); err != nil {
		t.Fatal(err)
	}
	n, _ = ReadNarrative(r.NarrativePath("S-0001"))
	if want := strings.Replace(stateBody, "1. Old step.", "1. Back again.", 1); n.Body != want {
		t.Errorf("body:\n%s\nwant:\n%s", n.Body, want)
	}

	n.Body = "\n# S-0001 S\n\n## Context\n\nWhy.\n"
	if err := n.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.SetStreamState("S-0001", "Now.", "1. Then.", StreamOptions{Now: t0}); err != nil {
		t.Fatal(err)
	}
	n, _ = ReadNarrative(r.NarrativePath("S-0001"))
	if want := "\n# S-0001 S\n\n## Context\n\nWhy.\n\n## Current state\n\nNow.\n\n## Next steps\n\n1. Then.\n"; n.Body != want {
		t.Errorf("appended:\n%q\nwant:\n%q", n.Body, want)
	}
}

func TestNarrativeSection(t *testing.T) {
	text := "---\nstream: S-0001\n---\n\n## Current state\n\n\nSaid.\n\n## Next steps\n1.\n\n## Log\n"
	s, ok := NarrativeSection(text, CurrentState)
	if !ok || s.Line != 5 || s.Text != "Said." || s.Name != CurrentState || !s.Written() {
		t.Errorf("current state: %+v, %v", s, ok)
	}
	s, ok = NarrativeSection(text, NextSteps)
	if !ok || s.Line != 10 || s.Text != "1." || s.Written() {
		t.Errorf("the template's lone 1. is not written: %+v, %v", s, ok)
	}
	if s, ok := NarrativeSection(text, "Log"); !ok || s.Text != "" || s.Written() {
		t.Errorf("an empty last section: %+v, %v", s, ok)
	}
	if _, ok := NarrativeSection(text, "Decisions"); ok {
		t.Error("a missing section must not be found")
	}
	for text, want := range map[string]bool{"-": false, "  * ": false, "12.": false, "- [ ] x": true, "x": true, "\n\n2. y": true} {
		if got := (Section{Text: text}).Written(); got != want {
			t.Errorf("Written(%q) = %v, want %v", text, got, want)
		}
	}
}

// I-0129: a narrative that does not parse, such as an empty file, is listed in
// the index as unreadable, in its stream's place, and fails no other story's
// log or index; its own story's log still fails, naming the file.
func TestIndexListsAnUnreadableNarrative(t *testing.T) {
	r := lintProject(t)
	for _, title := range []string{"One", "Two", "Three"} {
		mustCreate(t, r, Story, title, "")
	}
	for _, id := range []string{"S-0001", "S-0003"} {
		s, _ := r.Get(id)
		if _, err := r.OpenStream(s, StreamOptions{Agent: "test", Now: t0}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(r.NarrativePath("S-0002"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := r.LogStream("S-0001", "Still logs.", StreamOptions{Agent: "test", Now: t0}); err != nil {
		t.Fatalf("another story's log: %v", err)
	}
	items, _ := r.List(false)
	if err := r.WriteIndex(items, t0); err != nil {
		t.Fatalf("index with an empty narrative: %v", err)
	}
	index := filepath.Join(r.AgentsDir(), "index.md")
	data, _ := os.ReadFile(index)
	one := strings.Index(string(data), "| [S-0001](S-0001.md) | One |")
	two := strings.Index(string(data), "| [S-0002](S-0002.md) | unreadable, see flai check | backlog | | |\n")
	three := strings.Index(string(data), "| [S-0003](S-0003.md) | Three |")
	if one < 0 || two < one || three < two {
		t.Errorf("index, want S-0002 listed as unreadable between S-0001 and S-0003:\n%s", data)
	}
	mustLintClean(t, index)
	if _, err := r.LogStream("S-0002", "Fails.", StreamOptions{Agent: "test", Now: t0}); err == nil || !strings.Contains(err.Error(), "S-0002.md") {
		t.Errorf("the story's own log on its empty narrative: %v, want an error naming the file", err)
	}
}

// I-0137: a crash mid-write left a story's narrative empty, and stream open
// refused it as existing while reopen could not read it. An empty or
// whitespace-only narrative is written afresh from the template, and the
// replacement is logged.
func TestOpenStreamWritesOverABlankNarrative(t *testing.T) {
	for name, blank := range map[string]string{"empty": "", "whitespace": " \n\t\n\n"} {
		t.Run(name, func(t *testing.T) {
			r := newProject(t)
			s := mustCreate(t, r, Story, "Crashed", "")
			path := r.NarrativePath(s.ID)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(blank), 0o644); err != nil {
				t.Fatal(err)
			}
			logs := captureWarnings(t)
			n, err := r.OpenStream(s, StreamOptions{Agent: "bot", Session: "abc", Now: t0})
			if err != nil {
				t.Fatalf("open over a %s narrative: %v", name, err)
			}
			got, err := ReadNarrative(path)
			if err != nil {
				t.Fatalf("narrative written afresh does not read: %v", err)
			}
			if got.Stream != s.ID || got.Agent != "bot" || n.Path != path {
				t.Errorf("narrative: %+v", got)
			}
			for _, section := range []string{"# S-0001 Crashed", "## Current state", "## Next steps", "## Open questions", "## Log"} {
				if !strings.Contains(got.Body, section) {
					t.Errorf("narrative lacks %q:\n%s", section, got.Body)
				}
			}
			for _, field := range []string{"level=INFO", "component=workitem", "story=S-0001", "path="} {
				if !strings.Contains(logs.String(), field) {
					t.Errorf("log lacks %s: %q", field, logs.String())
				}
			}
		})
	}
}

// I-0137: a narrative with any content, even front matter that does not
// parse, may be the agent's work: OpenStream still refuses it and leaves
// every byte as it was.
func TestOpenStreamRefusesANarrativeWithContent(t *testing.T) {
	r := newProject(t)
	s := mustCreate(t, r, Story, "Kept", "")
	path := r.NarrativePath(s.ID)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "\n  half a front matter: [\nNotes the agent wrote.\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := r.OpenStream(s, StreamOptions{Agent: "bot", Now: t0})
	var exists *StreamExistsError
	if !errors.As(err, &exists) || exists.Path != path {
		t.Errorf("open over a narrative with content: %v, want a *StreamExistsError naming %s", err, path)
	}
	if got := readFile(t, path); got != content {
		t.Errorf("narrative changed:\n%q\nwant\n%q", got, content)
	}
}

// S-0739, ADR-0301 §2: a narrative's state is written while its story is in
// a state of the active or the waiting kind, the added active state among
// them; one closed by its state's kind keeps the state it closed with, and
// any other is told to move to the pull's target, under every workflow alike.
func TestNarrativeKindStreamStateFollowsTheWorkflow(t *testing.T) {
	for _, f := range promoteKindFlows() {
		t.Run(f.name, func(t *testing.T) {
			r, st := inProgressStream(t), f.state
			r.Workflow = f.flow(t)
			start := func(status string) string {
				return "S-0001 is " + status + ", and only a story in progress or in review has its narrative's state written; move it to " +
					st(InProgress) + " first with `flai move S-0001 " + st(InProgress) + "`"
			}
			closed := func(status string) string {
				return "S-0001 is " + status + ", so its narrative is finished and keeps the state it closed with; write new work's state in the narrative of the story that takes it up"
			}
			for _, c := range []struct{ status, refused string }{
				{st(InProgress), ""}, {f.added, ""}, {st(Review), ""},
				{st(Backlog), start(st(Backlog))}, {st(Ready), start(st(Ready))},
				{st(Done), closed(st(Done))}, {st(Cancelled), closed(st(Cancelled))},
			} {
				s, err := r.Get("S-0001")
				if err != nil {
					t.Fatal(err)
				}
				s.Status = c.status
				if err := r.Save(s); err != nil {
					t.Fatal(err)
				}
				_, err = r.SetStreamState("S-0001", "In "+c.status+".", "", StreamOptions{Now: t0})
				var refused *StreamRefusedError
				switch {
				case c.refused == "" && err != nil:
					t.Errorf("%s: %v", c.status, err)
				case c.refused != "" && (!errors.As(err, &refused) || refused.Reason != c.refused):
					t.Errorf("%s: %v, want %q", c.status, err, c.refused)
				}
			}
		})
	}
}
