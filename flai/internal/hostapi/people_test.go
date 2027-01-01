package hostapi

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

func TestKeyHashIsTheDashboardsHash(t *testing.T) {
	// Reference values from the TypeScript the dashboard keyed entries with.
	for s, want := range map[string]string{
		"Which port should it use?": "150ucnp",
		"Ünïcödé — 🚢 question":      "1fsj6j3",
		"S-0002 touches flai/cmd, which S-0001 (in progress) also touches as flai/cmd": "16nj7jv",
	} {
		if got := keyHash(s); got != want {
			t.Errorf("keyHash(%q) = %s, want %s", s, got, want)
		}
	}
}

func TestLastLogEntry(t *testing.T) {
	body := "## Open questions\n- First?\n\n## Log\n\n### 2026-09-20T08:00:00Z\nOpened.\n\n### 2026-09-20T09:00:00Z\nDid a thing.\nAnd another.\n\n## After\n### 2026-09-21T00:00:00Z\nnot the log\n"
	last := lastLogEntry(body)
	if last == nil || last.At != "2026-09-20T09:00:00Z" || last.Text != "Did a thing.\nAnd another." {
		t.Errorf("last log: %+v", last)
	}
	if lastLogEntry("no log\n") != nil {
		t.Error("nothing to find must find nothing")
	}
}

// people is harbour with work under way: S-0001 in progress with a narrative,
// an open question, a task in progress that is blocked; S-0002 in progress
// touching the same path; S-0004 in review; an agent wrote last on the thread.
func people(t *testing.T) channel.Project {
	t.Helper()
	p := harbour(t)
	repo, _ := workitem.Open(p.Root)
	set := func(id string, f func(it *workitem.Item)) {
		it, err := repo.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		f(it)
		if err := repo.Save(it); err != nil {
			t.Fatal(err)
		}
	}
	move := func(id string, states ...string) {
		for i, to := range states {
			it, _ := repo.Get(id)
			if _, err := repo.Transition(it, to, "claude", "", t0.Add(time.Duration(10+i)*time.Minute)); err != nil {
				t.Fatalf("%s to %s: %v", id, to, err)
			}
		}
	}
	set("S-0001", func(it *workitem.Item) { it.Touches = []string{"flai/cmd"} })
	set("S-0002", func(it *workitem.Item) { it.Touches = []string{"flai/cmd/move.go"} })
	berths, _ := repo.Get("S-0001")
	if _, err := repo.OpenStream(berths, workitem.StreamOptions{Agent: "claude", Session: "abc", Now: t0.Add(5 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	move("S-0001", workitem.InProgress)
	move("T-0001", workitem.Ready, workitem.InProgress)
	set("T-0001", func(it *workitem.Item) {
		if err := workitem.BlockItem(it, "tide is out", t0.Add(20*time.Minute)); err != nil {
			t.Fatal(err)
		}
	})
	if _, err := repo.LogStream("S-0001", "Dredging started.", workitem.StreamOptions{Agent: "claude", Now: t0.Add(30 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	narrative := repo.NarrativePath("S-0001")
	data, _ := os.ReadFile(narrative)
	_ = os.WriteFile(narrative, []byte(strings.Replace(string(data), "## Open questions\n", "## Open questions\n- Which port should it use?\n", 1)), 0o644)

	// S-0002 in progress too, touching the same place: the check's overlap rule counts work in progress.
	move("S-0002", workitem.Ready, workitem.InProgress)
	customs, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Customs", Parent: "E-0001", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(customs.Path)
	_ = os.WriteFile(customs.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] works\n", 1)), 0o644)
	if _, err := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Forms", Parent: customs.ID, Now: t0}); err != nil {
		t.Fatal(err)
	}
	move(customs.ID, workitem.Ready, workitem.InProgress, workitem.Review)
	if _, err := threads.Reply(repo, "TH-0001", "claude", "Nine, I think.", t0.Add(40*time.Minute)); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(repo.AgentsDir(), "README.md"), []byte("# not a narrative\n\n## Open questions\n- ignored?\n"), 0o644)
	return p
}

func TestActivityGet(t *testing.T) {
	p := people(t)
	var got struct{ Streams []StreamActivity }
	if err := call(t, p, "activity.get", `{}`, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Streams) != 1 {
		t.Fatalf("streams: %+v", got.Streams)
	}
	s := got.Streams[0]
	if s.Stream != "S-0001" || s.Agent != "claude" || s.Session != "abc" || s.Status != "in-progress" || !s.Blocked ||
		s.Task == nil || s.Task.ID != "T-0001" || s.LastLog == nil || s.LastLog.Text != "Dredging started." ||
		s.Path != "wip/agents/S-0001.md" || s.Updated != "2026-09-20T08:30:00Z" || s.AgeSeconds != 30*60 {
		t.Errorf("%+v task %+v log %+v", s, s.Task, s.LastLog)
	}
}

// S-0259: activity.document answers the planner's document as flai reads it,
// with its path in the repository, and an empty one before its first entry.
func TestActivityDocument(t *testing.T) {
	p := harbour(t)
	var empty map[string]any
	if err := call(t, p, "activity.document", `{"kind":"planner"}`, &empty); err != nil {
		t.Fatal(err)
	}
	if b, _ := json.Marshal(empty); string(b) != `{"accrued_cost":0,"accrued_seconds":0,"entries":[],"kind":"planner","last_run":"","path":"wip/agents/planner.md","tasks_completed":0}` {
		t.Errorf("before the first activity: %s", b)
	}

	repo, _ := workitem.Open(p.Root)
	for i, e := range []workitem.ActivityEntry{
		{At: t0, Summary: "Drafted the stories of E-0001.", Trigger: "asked", Items: []string{"E-0001", "S-0001"}, Seconds: 300, Cost: 0.5},
		{At: t0.Add(time.Hour), Summary: "Revisited S-0002.", Items: []string{"S-0002"}, Seconds: 60, Cost: 0.25, Estimated: true},
	} {
		if _, err := repo.AppendActivity(workitem.ActivityPlanner, e); err != nil {
			t.Fatalf("entry %d: %v", i, err)
		}
	}
	var got workitem.Activity
	if err := call(t, p, "activity.document", `{"kind":"planner"}`, &got); err != nil {
		t.Fatal(err)
	}
	if got.Kind != "planner" || got.AccruedCost != 0.75 || got.AccruedSeconds != 360 || got.TasksCompleted != 2 ||
		got.LastRun != "2026-09-20T09:00:00Z" || got.Path != "wip/agents/planner.md" || len(got.Entries) != 2 {
		t.Fatalf("document: %+v", got)
	}
	if e := got.Entries[0]; !e.At.Equal(t0) || e.Summary != "Drafted the stories of E-0001." || e.Trigger != "asked" ||
		strings.Join(e.Items, ",") != "E-0001,S-0001" || e.Seconds != 300 || e.Cost != 0.5 || e.Estimated {
		t.Errorf("first entry: %+v", e)
	}
	if e := got.Entries[1]; e.Summary != "Revisited S-0002." || e.Trigger != "" || !e.Estimated {
		t.Errorf("second entry: %+v", e)
	}

	for _, raw := range []string{`{"kind":"S-0001"}`, `{}`} {
		var none any
		if err := call(t, p, "activity.document", raw, &none); err == nil || err.Code != channel.CodeInvalidParams || !strings.Contains(err.Message, "planner, orchestrator, analyzer") {
			t.Errorf("%s: %+v, want a bad request naming the kinds", raw, err)
		}
	}
	var none any
	if err := call(t, p, "activity.document", `{"kind":7}`, &none); err == nil || err.Code != channel.CodeInvalidParams {
		t.Errorf("a kind that is not a string: %+v, want a bad request", err)
	}
}

func TestInboxDesigner(t *testing.T) {
	p := people(t)
	var in DesignerInbox
	if err := call(t, p, "inbox.designer", `{}`, &in); err != nil {
		t.Fatal(err)
	}
	byKind := map[string]InboxEntry{}
	for _, e := range in.Entries {
		byKind[e.Kind] = e
	}
	if in.Total != 5 || in.Counts["thread"] != 1 || in.Counts["question"] != 1 || in.Counts["review"] != 1 || in.Counts["blocked"] != 1 || in.Counts["overlap"] != 1 {
		t.Fatalf("counts %v total %d entries %+v", in.Counts, in.Total, in.Entries)
	}
	if e := byKind["thread"]; e.Key != "thread:TH-0001" || e.Item != "S-0001" || e.Detail != "claude wrote last, on S-0001" || e.At != "2026-09-20T08:40:00Z" {
		t.Errorf("thread: %+v", e)
	}
	if e := byKind["question"]; e.Key != "question:S-0001:150ucnp" || e.Title != "Which port should it use?" || e.Path != "wip/agents/S-0001.md" || e.Detail != "asked in the narrative of S-0001" || e.Item != "S-0001" {
		t.Errorf("question: %+v", e)
	}
	if e := byKind["review"]; e.Key != "review:S-0004" || e.Item != "S-0004" || e.Title != "S-0004 Customs" {
		t.Errorf("review: %+v", e)
	}
	if e := byKind["blocked"]; e.Key != "blocked:T-0001:2026-09-20T08:20:00Z" || e.Detail != "blocked: tide is out" {
		t.Errorf("blocked: %+v", e)
	}
	if e := byKind["overlap"]; e.Item == "" || !strings.Contains(e.Title, "also touches") || e.Key != "overlap:"+keyHash(e.Title) {
		t.Errorf("overlap: %+v", e)
	}
}

// The inbox runs the overlap rule alone, not the whole check (S-0158), and
// lists what the check's wip.overlap findings say, in the check's order.
func TestInboxDesignerOverlapsAreTheChecksFindings(t *testing.T) {
	p := people(t)
	repo, _ := workitem.Open(p.Root)
	// A third story in progress over both, and S-0001's task over S-0002's
	// path: several findings, and a parent and child that do not overlap.
	tugs, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Tugs", Parent: "E-0001", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(tugs.Path)
	_ = os.WriteFile(tugs.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] works\n", 1)), 0o644)
	for i, to := range []string{workitem.Ready, workitem.InProgress} {
		it, _ := repo.Get(tugs.ID)
		if _, err := repo.Transition(it, to, "claude", "", t0.Add(time.Duration(50+i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	for id, touches := range map[string][]string{tugs.ID: {"flai"}, "T-0001": {"flai/cmd/move.go"}} {
		it, _ := repo.Get(id)
		it.Touches = touches
		if err := repo.Save(it); err != nil {
			t.Fatal(err)
		}
	}

	res, err := check.Run(repo, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, f := range res.Findings {
		if f.Rule == "wip.overlap" {
			want = append(want, f.Message)
		}
	}
	var in DesignerInbox
	if err := call(t, p, "inbox.designer", `{}`, &in); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range in.Entries {
		if e.Kind == "overlap" {
			got = append(got, e.Title)
		}
	}
	if len(want) < 3 || strings.Join(got, "\n") != strings.Join(want, "\n") || in.Counts["overlap"] != len(want) {
		t.Errorf("inbox overlaps\n%s\ncheck's wip.overlap\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A hand-written open question has no "answered" marker of its own (unlike
// a thread), so once the story it belongs to no longer needs the designer
// (in review, done, or cancelled), it is left out of the inbox whatever the
// narrative still says (S-0089): the move-to-review rule (workitem package)
// stops this from happening through flai move, but this is the inbox's own
// guarantee, checked here by moving the status directly, bypassing that rule,
// the way an item from before it existed could still be found.
func TestInboxDesignerLeavesOutAQuestionOnceItsStoryNoLongerNeedsIt(t *testing.T) {
	p := people(t)
	repo, _ := workitem.Open(p.Root)
	for _, status := range []string{workitem.Review, workitem.Done, workitem.Cancelled} {
		it, err := repo.Get("S-0001")
		if err != nil {
			t.Fatal(err)
		}
		it.Status = status
		if err := repo.Save(it); err != nil {
			t.Fatal(err)
		}
		var in DesignerInbox
		if err := call(t, p, "inbox.designer", `{}`, &in); err != nil {
			t.Fatal(err)
		}
		for _, e := range in.Entries {
			if e.Kind == "question" {
				t.Errorf("status %s: a question still shows: %+v", status, e)
			}
		}
		if in.Counts["question"] != 0 {
			t.Errorf("status %s: question count %d", status, in.Counts["question"])
		}
	}
}

// S-0220: a thread with a recommendation awaiting the designer's
// confirmation is in their inbox with the recommendation and its source, so
// that the dashboard can offer to confirm it (ADR-0090); once confirmed, it
// awaits the agent that asked, not the designer.
func TestInboxDesignerOffersAPendingRecommendationToConfirm(t *testing.T) {
	p := people(t)
	repo, _ := workitem.Open(p.Root)
	th, err := threads.New(repo, threads.NewOptions{On: "S-0001", Title: "Which crane?", Author: "claude", Text: "Gantry or jib?", Now: t0.Add(41 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := threads.ReplyWith(repo, th.ID, workitem.ActivityOrchestrator, "Gantry.", t0.Add(42*time.Minute), threads.Marks{Recommendation: true, Source: threads.Source{Path: "S-0001"}}); err != nil {
		t.Fatal(err)
	}
	find := func() *InboxEntry {
		var in DesignerInbox
		if err := call(t, p, "inbox.designer", `{}`, &in); err != nil {
			t.Fatal(err)
		}
		for _, e := range in.Entries {
			if e.Key == "thread:"+th.ID {
				return &e
			}
		}
		return nil
	}
	e := find()
	if e == nil {
		t.Fatal("a thread with a pending recommendation is not in the designer's inbox")
	}
	r := e.PendingRecommendation
	if r == nil || !r.Recommendation || r.Author != workitem.ActivityOrchestrator || !strings.HasPrefix(r.Text, "Gantry.") || r.Source == nil || r.Source.Path != "wip/kanban/stories/S-0001-berths.md" || r.At != "2026-09-20T08:42:00Z" {
		t.Fatalf("the recommendation and its source: %+v", r)
	}
	if e.Detail != "orchestrator recommends an answer to confirm, on S-0001" || e.At != "2026-09-20T08:42:00Z" {
		t.Errorf("entry: %+v", e)
	}
	if _, err := threads.Confirm(repo, th.ID, "olive", t0.Add(43*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if e := find(); e != nil {
		t.Errorf("a confirmed recommendation still awaits the designer: %+v", e)
	}
}

// S-1136 criterion 3, ADR-0433 §5: a thread the delegate decided, with a
// recommendation pending or with none, on a story or on a document, leaves the
// designer's inbox until the agent asks again; an entry by an author named
// delegate that is no decision leaves the thread's entry there as it was.
func TestInboxDesignerLeavesOutAThreadTheDelegateDecided(t *testing.T) {
	for _, on := range []string{"S-0001", "system-flow.yaml"} {
		for _, recommended := range []bool{false, true} {
			t.Run(fmt.Sprintf("on %s, recommended %t", on, recommended), func(t *testing.T) {
				p := people(t)
				repo, _ := workitem.Open(p.Root)
				at := t0.Add(41 * time.Minute)
				next := func() time.Time { at = at.Add(time.Minute); return at }
				th, err := threads.New(repo, threads.NewOptions{On: on, Title: "Which crane?", Author: "claude", Text: "Gantry or jib?", Now: next()})
				if err != nil {
					t.Fatal(err)
				}
				reply := func(by string, marks threads.Marks) {
					t.Helper()
					if _, err := threads.ReplyWith(repo, th.ID, by, "Gantry.", next(), marks); err != nil {
						t.Fatal(err)
					}
				}
				find := func() *InboxEntry {
					t.Helper()
					var in DesignerInbox
					if err := call(t, p, "inbox.designer", `{}`, &in); err != nil {
						t.Fatal(err)
					}
					for _, e := range in.Entries {
						if e.Key == "thread:"+th.ID {
							return &e
						}
					}
					return nil
				}
				if recommended {
					reply(workitem.ActivityOrchestrator, threads.Marks{Recommendation: true})
				}
				before := find()
				if before == nil || (before.PendingRecommendation != nil) != recommended {
					t.Fatalf("the question awaits the designer: %+v", before)
				}
				reply(threads.Delegate, threads.Marks{})
				if after := find(); !reflect.DeepEqual(before, after) {
					t.Errorf("an entry by delegate that is no decision changed %+v to %+v", before, after)
				}

				if _, err := threads.Decide(repo, th.ID, threads.DecideOptions{Answer: "Jib.", Verdict: "Jib.", Classes: []string{"routine"}, Reason: "It is cheaper."}, next()); err != nil {
					t.Fatal(err)
				}
				if e := find(); e != nil {
					t.Errorf("a decided thread still awaits the designer: %+v", e)
				}
				reply(threads.Delegate, threads.Marks{})
				if e := find(); e != nil {
					t.Errorf("an entry that is no decision made a decided thread await the designer: %+v", e)
				}
				reply("claude", threads.Marks{})
				if e := find(); e == nil || !strings.HasPrefix(e.Detail, "claude wrote last") {
					t.Errorf("the agent asked again, which awaits the designer: %+v", e)
				}
			})
		}
	}
}

// designerThread is the designer's inbox entry for the thread id, nil when
// there is none.
func designerThread(t *testing.T, p channel.Project, id string) *InboxEntry {
	t.Helper()
	var in DesignerInbox
	if err := call(t, p, "inbox.designer", `{}`, &in); err != nil {
		t.Fatal(err)
	}
	for _, e := range in.Entries {
		if e.Key == "thread:"+id {
			return &e
		}
	}
	return nil
}

// hostOff turns off the class of decision host in the project's manifest.
func hostOff(t *testing.T, p channel.Project) {
	t.Helper()
	path := filepath.Join(p.Root, "system-flow.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, "roles:\n  delegate:\n    permissions:\n      host: false\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
}

// ADR-0433 §§ 2, 6, 7: a thread the delegate left stays in the designer's
// inbox, and its line says what credential it needs, or that the delegate left
// it and why, before the recommendation that is still theirs to confirm; once
// they answer, it is gone.
func TestInboxDesignerSaysWhyTheDelegateLeftAThread(t *testing.T) {
	for reason, c := range map[string]struct {
		opt  threads.LeaveOptions
		want string
	}{
		"a credential":       {threads.LeaveOptions{Credential: "A token that\npushes images."}, "needs a credential: A token that pushes images"},
		"about the delegate": {threads.LeaveOptions{Reason: "It asks to widen\n\nmy role file."}, "the delegate left it to you, since it is about the delegate itself: It asks to widen my role file"},
		"its class":          {threads.LeaveOptions{Classes: []string{"routine", "host"}, Reason: "It installs a package."}, "the delegate left it to you for its class (host, routine): It installs a package"},
	} {
		for _, on := range []string{"S-0001", "system-flow.yaml"} {
			for _, recommended := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s, on %s, recommended %t", reason, on, recommended), func(t *testing.T) {
					p := people(t)
					hostOff(t, p)
					repo, _ := workitem.Open(p.Root)
					at := t0.Add(41 * time.Minute)
					next := func() time.Time { at = at.Add(time.Minute); return at }
					th, err := threads.New(repo, threads.NewOptions{On: on, Title: "Which crane?", Author: "claude", Text: "Gantry or jib?", Now: next()})
					if err != nil {
						t.Fatal(err)
					}
					want := c.want
					if recommended {
						if _, err := threads.ReplyWith(repo, th.ID, workitem.ActivityOrchestrator, "Gantry.", next(), threads.Marks{Recommendation: true}); err != nil {
							t.Fatal(err)
						}
						want += "; orchestrator recommends an answer to confirm"
					}
					before := designerThread(t, p, th.ID)
					if _, err := threads.LeaveToOperator(repo, th.ID, c.opt, next()); err != nil {
						t.Fatal(err)
					}
					e := designerThread(t, p, th.ID)
					if e == nil || e.Detail != want+", on "+on {
						t.Fatalf("the left thread: %+v, want the detail %q", e, want+", on "+on)
					}
					if e.At != before.At || !reflect.DeepEqual(e.PendingRecommendation, before.PendingRecommendation) || (e.PendingRecommendation != nil) != recommended {
						t.Errorf("the leave changed more than the line: %+v, before %+v", e, before)
					}
					if _, err := threads.Reply(repo, th.ID, "olive", "Jib.", next()); err != nil {
						t.Fatal(err)
					}
					if e := designerThread(t, p, th.ID); e != nil {
						t.Errorf("the designer answered, and the thread still awaits them: %+v", e)
					}
				})
			}
		}
	}
}

// ADR-0433 § 6: a thread whose opener marked it says that it needs a
// credential, with its heading; one left for a class that flai sets itself
// needs no reason; and a thread whose story cannot be read has its line too.
func TestInboxDesignerSaysThatAThreadNeedsACredentialOrWasLeftWithNoReason(t *testing.T) {
	p := people(t)
	repo, _ := workitem.Open(p.Root)
	if err := os.MkdirAll(filepath.Join(p.Root, "design"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Root, "design", "cranes.md"), []byte("# Cranes\n\n## Gantry\n\nTall.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	open := func(on, title string, credential bool) string {
		t.Helper()
		opt := threads.NewOptions{On: on, Title: title, Author: "claude", Text: "May I?", NeedsCredential: credential, Now: t0.Add(41 * time.Minute)}
		if strings.HasSuffix(on, ".md") {
			opt.Heading = "Gantry"
		}
		th, err := threads.New(repo, opt)
		if err != nil {
			t.Fatal(err)
		}
		return th.ID
	}
	want := func(id, detail string) {
		t.Helper()
		if e := designerThread(t, p, id); e == nil || e.Detail != detail {
			t.Errorf("%s: %+v, want the detail %q", id, e, detail)
		}
	}
	marked := open("design/cranes.md", "The registry's token", true)
	want(marked, "needs a credential, and the thread says which, on design/cranes.md (Gantry)")
	onStory := open("S-0001", "The crane's key", true)
	prompt := open("S-0001", "Allow Write .claude/agents/delegate.md?", false)
	hostOff(t, p)
	if _, err := threads.LeaveToOperator(repo, prompt, threads.LeaveOptions{Classes: []string{"host"}, Reason: "It writes on the host."}, t0.Add(42*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if got := leftDetail(threads.Leave{Kind: threads.LeftForClass, Classes: []string{"waivers"}}); got != "the delegate left it to you for its class (waivers)" {
		t.Errorf("a leave with no reason: %q", got)
	}
	it, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(it.Path); err != nil {
		t.Fatal(err)
	}
	want(onStory, "needs a credential, and the thread says which, on S-0001")
	want(prompt, "the delegate left it to you for its class (host): It writes on the host, on S-0001")
}

// ADR-0433 § 7: a decision whose act waits is in the designer's inbox as that
// act, since the decision, whoever opened the thread and whoever writes there
// after it, until they write; and it leaves once they resolve the thread
// without a word.
func TestInboxDesignerShowsADecisionsActUntilTheDesignerWrites(t *testing.T) {
	for _, on := range []string{"S-0001", "system-flow.yaml"} {
		for _, opener := range []string{"claude", "olive"} {
			t.Run("on "+on+", opened by "+opener, func(t *testing.T) {
				p := people(t)
				repo, _ := workitem.Open(p.Root)
				at := t0.Add(41 * time.Minute)
				next := func() time.Time { at = at.Add(time.Minute); return at }
				decided := func() string {
					t.Helper()
					th, err := threads.New(repo, threads.NewOptions{On: on, Title: "Which crane?", Author: opener, Text: "Gantry or jib?", Now: next()})
					if err != nil {
						t.Fatal(err)
					}
					if opener == "olive" {
						if _, err := threads.Reply(repo, th.ID, "claude", "Which do you have?", next()); err != nil {
							t.Fatal(err)
						}
					}
					if _, err := threads.Decide(repo, th.ID, threads.DecideOptions{Answer: "Jib.", Act: "Buy a jib,\nand tell us its name.", Verdict: "Jib.", Classes: []string{"spend"}, Reason: "It is cheaper."}, next()); err != nil {
						t.Fatal(err)
					}
					return th.ID
				}
				id := decided()
				since := at.Format(workitem.TimeFormat)
				const act = "the delegate decided and left you an act to carry out: Buy a jib, and tell us its name"
				want := func(when, detail string, recommended bool) {
					t.Helper()
					if e := designerThread(t, p, id); e == nil || e.Detail != detail+", on "+on || e.At != since || (e.PendingRecommendation != nil) != recommended {
						t.Errorf("%s: %+v, want the detail %q", when, e, detail+", on "+on)
					}
				}
				want("decided", act, false)
				if _, err := threads.Reply(repo, id, "claude", "How long will it take?", next()); err != nil {
					t.Fatal(err)
				}
				want("after the agent wrote", act, false)
				if _, err := threads.ReplyWith(repo, id, workitem.ActivityOrchestrator, "The small one.", next(), threads.Marks{Recommendation: true}); err != nil {
					t.Fatal(err)
				}
				want("after a recommendation", act+"; orchestrator recommends an answer to confirm", true)
				if opener != "olive" {
					if _, err := threads.Reply(repo, id, "olive", "Bought.", next()); err != nil {
						t.Fatal(err)
					}
					if e := designerThread(t, p, id); e != nil {
						t.Errorf("the designer wrote, and the thread still awaits them: %+v", e)
					}
				}

				resolved := decided()
				if _, err := threads.Resolve(repo, resolved, "olive", "", next()); err != nil {
					t.Fatal(err)
				}
				if e := designerThread(t, p, resolved); e != nil {
					t.Errorf("the thread the designer resolved still awaits them: %+v", e)
				}
			})
		}
	}
}

// S-0747: the people reads take a state's meaning from the project's
// workflow (ADR-0301): on a board where testing sits between in-progress
// and review, renamed acceptance-review, a task in testing is the stream's
// task at work, a story in testing still asks its narrative's question, and
// a story in acceptance-review awaits the designer's review.
func TestPeopleReadsFollowTheProjectsWorkflow(t *testing.T) {
	p := people(t)
	withWorkflow(t, testingWorkflow)
	repo, err := openRepo(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	move := func(id string, states ...string) {
		t.Helper()
		for i, to := range states {
			it, _ := repo.Get(id)
			if _, err := repo.Transition(it, to, "claude", "to test again", t0.Add(time.Duration(50+i)*time.Minute)); err != nil {
				t.Fatalf("%s to %s: %v", id, to, err)
			}
		}
	}
	move("S-0001", "testing")
	move("T-0001", "testing")
	move("S-0004", "in-progress", "testing", "acceptance-review")

	var got struct{ Streams []StreamActivity }
	if err := call(t, p, "activity.get", `{}`, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Streams) != 1 || got.Streams[0].Status != "testing" || got.Streams[0].Task == nil || got.Streams[0].Task.ID != "T-0001" {
		t.Errorf("the stream in testing, its task in testing at work: %+v", got.Streams)
	}
	var in DesignerInbox
	if err := call(t, p, "inbox.designer", `{}`, &in); err != nil {
		t.Fatal(err)
	}
	keys := map[string]bool{}
	for _, e := range in.Entries {
		keys[e.Key] = true
	}
	if !keys["review:S-0004"] || !keys["question:S-0001:150ucnp"] || in.Counts["review"] != 1 || in.Counts["question"] != 1 {
		t.Errorf("S-0004 in acceptance-review awaits review, S-0001 in testing asks: %v %+v", in.Counts, in.Entries)
	}
}
