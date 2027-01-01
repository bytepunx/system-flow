package mergequeue

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// t0 is when the fixtures' stories are made; each enters review after it.
var t0 = time.Date(2026, 10, 19, 6, 0, 0, 0, time.UTC)

// scriptedGit answers the git commands scripted for it, by their arguments,
// and fails every other.
type scriptedGit map[string]string

func (g scriptedGit) script(out string, args ...string) { g[strings.Join(args, " ")] = out }

// head scripts the head of story's branch.
func (g scriptedGit) head(story, commit string) {
	g.script(commit, "rev-parse", "--verify", "--quiet", storygit.Branch(story)+"^{commit}")
}

func (g scriptedGit) Run(_, name string, args ...string) (string, error) {
	if out, ok := g[strings.Join(args, " ")]; ok && name == "git" {
		return out, nil
	}
	if name == "git" && len(args) == 3 && args[0] == "for-each-ref" && args[2] == "refs/heads/" {
		return g.refs(), nil
	}
	return "", errors.New("unscripted: " + name + " " + strings.Join(args, " "))
}

// refs is what git for-each-ref answers storygit.ReadHeads from the heads
// scripted as rev-parse answers: each branch at its commit, the one the
// abbrev-ref of HEAD names marked checked out.
func (g scriptedGit) refs() string {
	const verify = "rev-parse --verify --quiet "
	var lines []string
	for args, commit := range g {
		branch, ok := strings.CutPrefix(args, verify)
		if !ok || !strings.HasSuffix(branch, "^{commit}") {
			continue
		}
		branch = strings.TrimPrefix(strings.TrimSuffix(branch, "^{commit}"), "refs/heads/")
		mark := ""
		if g["rev-parse --abbrev-ref HEAD"] == branch {
			mark = "*"
		}
		lines = append(lines, "refs/heads/"+branch+"\t"+mark+"\t\t\tcommit\t"+commit)
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

func (g scriptedGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (scriptedGit) LookPath(name string) (string, error) { return name, nil }

// project is a project, not a git repository, accepting by mode.
func project(t *testing.T, mode string) *workitem.Repo {
	t.Helper()
	root := t.TempDir()
	manifest := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if mode != "" {
		manifest += "acceptance:\n  mode: " + mode + "\n"
	}
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

// story makes a story with one task done and the criteria ticks, and moves
// it to review at each of reviews, back to in-progress between them; with
// no reviews it stays in progress. What is unticked is waived until it is in
// review, and unwaived there. It returns the story and its task.
func story(t *testing.T, repo *workitem.Repo, title string, ticks []bool, reviews ...time.Time) (*workitem.Item, *workitem.Item) {
	t.Helper()
	s, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Nature: "feature", Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	var boxes strings.Builder
	for i, tick := range ticks {
		mark := " "
		if tick {
			mark = "x"
		}
		boxes.WriteString("- [" + mark + "] criterion " + string(rune('a'+i)) + "\n")
	}
	data, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n"+boxes.String(), 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if s, err = repo.Get(s.ID); err != nil {
		t.Fatal(err)
	}
	// what is unticked is waived, so that it goes to review (S-0969)
	for i, tick := range ticks {
		if !tick {
			s.Waivers = append(s.Waivers, workitem.Waiver{Criterion: "criterion " + string(rune('a'+i)), Reason: "seen in review", By: "alex", At: t0.UTC().Format(workitem.TimeFormat)})
		}
	}
	for _, st := range []string{workitem.Ready, workitem.InProgress} {
		if _, err := repo.Transition(s, st, "alex", "", t0); err != nil {
			t.Fatal(err)
		}
	}
	task, err := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Build " + title, Parent: s.ID, Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range []string{workitem.Ready, workitem.InProgress, workitem.Done} {
		if _, err := repo.Transition(task, st, "alex", "", t0); err != nil {
			t.Fatal(err)
		}
	}
	for i, at := range reviews {
		if i > 0 {
			if _, err := repo.Transition(s, workitem.InProgress, "alex", "rework", at.Add(-time.Minute)); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := repo.Transition(s, workitem.Review, "alex", "", at); err != nil {
			t.Fatal(err)
		}
	}
	// the waivers only brought it here: a waived criterion holds no
	// acceptance (ADR-0406)
	waive(t, repo, s)
	return s, task
}

// waive leaves s waived for the criteria with these words and no other.
func waive(t *testing.T, repo *workitem.Repo, s *workitem.Item, criteria ...string) {
	t.Helper()
	s.Waivers = nil
	for _, c := range criteria {
		s.Waivers = append(s.Waivers, workitem.Waiver{Criterion: c, Reason: "seen in review", By: "alex", At: t0.UTC().Format(workitem.TimeFormat)})
	}
	if err := repo.Save(s); err != nil {
		t.Fatal(err)
	}
}

// passed stores a passing flai verify result for story at commit, and
// scripts commit as its branch's head.
func passed(t *testing.T, repo *workitem.Repo, g scriptedGit, story, commit string) {
	t.Helper()
	if err := verify.SaveReport(repo, verify.Report{Story: story, Commit: commit, Passed: true}); err != nil {
		t.Fatal(err)
	}
	g.head(story, commit)
}

// ids are the stories of entries, in order.
func ids(entries []Entry) []string {
	out := []string{}
	for _, e := range entries {
		out = append(out, e.Story)
	}
	return out
}

// kinds are the kinds of e's reasons, in order.
func kinds(e Entry) []string {
	out := []string{}
	for _, r := range e.Reasons {
		out = append(out, r.Kind)
	}
	return out
}

// compute is the queue of repo through g, failing the test on an error.
func compute(t *testing.T, g scriptedGit, repo *workitem.Repo) Queue {
	t.Helper()
	q, err := Compute(g, repo)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

// ADR-0173: the eligible stories are in the order they last entered review,
// oldest first, then by ID; a story sent back and moved to review again is
// ordered by its last entry. A story not in review is not listed.
func TestEligibleStoriesAreInTheOrderTheyLastEnteredReview(t *testing.T) {
	repo := project(t, "")
	g := scriptedGit{}
	s1, _ := story(t, repo, "Bounced", []bool{true}, t0.Add(time.Hour), t0.Add(4*time.Hour))
	s2, _ := story(t, repo, "Early", []bool{true, true}, t0.Add(2*time.Hour))
	s3, _ := story(t, repo, "Tied", []bool{true}, t0.Add(2*time.Hour))
	story(t, repo, "Working", []bool{true})
	for _, s := range []*workitem.Item{s1, s2, s3} {
		passed(t, repo, g, s.ID, "c0ffee"+s.ID)
	}
	q := compute(t, g, repo)
	if got, want := ids(q.Eligible), []string{s2.ID, s3.ID, s1.ID}; !slices.Equal(got, want) {
		t.Errorf("eligible %v, want %v", got, want)
	}
	if len(q.Ineligible) != 0 {
		t.Errorf("ineligible %+v, want none", q.Ineligible)
	}
	if q.Mode != "local" || q.Off {
		t.Errorf("mode %q off %v, want local and on", q.Mode, q.Off)
	}
	first := q.Eligible[2]
	if !first.EnteredReview.Equal(t0.Add(4*time.Hour)) || first.Head != "c0ffee"+s1.ID || first.Title != "Bounced" {
		t.Errorf("entry %+v, want its last entry to review and its head", first)
	}
}

// ADR-0173: each other story in review is listed after the eligible ones,
// in the same order, with every reason it is not eligible, each by kind,
// naming what fails.
func TestEachOtherStoryInReviewHasEveryReasonItIsNotEligible(t *testing.T) {
	repo := project(t, "")
	g := scriptedGit{}
	g.script("main", "rev-parse", "--abbrev-ref", "HEAD")

	ok, _ := story(t, repo, "Ok", []bool{true}, t0.Add(9*time.Hour))
	passed(t, repo, g, ok.ID, "aaaa")

	missing, _ := story(t, repo, "Unverified", []bool{true}, t0.Add(1*time.Hour))

	failed, _ := story(t, repo, "Failed", []bool{true}, t0.Add(2*time.Hour))
	if err := verify.SaveReport(repo, verify.Report{Story: failed.ID, Commit: "bbbb", Passed: false, StoppedAt: "test:flai"}); err != nil {
		t.Fatal(err)
	}

	stale, _ := story(t, repo, "Stale", []bool{true}, t0.Add(3*time.Hour))
	passed(t, repo, g, stale.ID, "cccc")
	g.head(stale.ID, "dddd")

	noBranch, _ := story(t, repo, "No branch", []bool{true}, t0.Add(4*time.Hour))
	if err := verify.SaveReport(repo, verify.Report{Story: noBranch.ID, Commit: "eeee", Passed: true}); err != nil {
		t.Fatal(err)
	}

	unticked, _ := story(t, repo, "Unticked", []bool{true, false, false}, t0.Add(5*time.Hour))
	passed(t, repo, g, unticked.ID, "ffff")

	threaded, task := story(t, repo, "Threaded", []bool{true}, t0.Add(6*time.Hour))
	passed(t, repo, g, threaded.ID, "1111")
	onStory := openThread(t, repo, threaded.ID, "Which way")
	// its task is done, and none opens on a done item (S-0929): this one was
	// opened while it was in progress
	task.Status = workitem.InProgress
	if err := repo.Save(task); err != nil {
		t.Fatal(err)
	}
	onTask := openThread(t, repo, task.ID, "Which name")
	task.Status = workitem.Done
	if err := repo.Save(task); err != nil {
		t.Fatal(err)
	}
	resolved := openThread(t, repo, threaded.ID, "Settled")
	if _, err := threads.Resolve(repo, resolved, "alex", "settled", t0); err != nil {
		t.Fatal(err)
	}

	broken, _ := story(t, repo, "Broken record", []bool{true}, t0.Add(8*time.Hour))
	if err := os.WriteFile(verify.ReportPath(repo, broken.ID), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}

	all, _ := story(t, repo, "Everything", []bool{false}, t0.Add(30*time.Minute))
	openThread(t, repo, all.ID, "Open")

	// I-0384: a sync moved the head past a failed result, and the close-out
	// job runs at the new head; the same with no job; and a job running on a
	// story with no result, at the head of its branch, as it has not written
	// its own.
	syncing, _ := story(t, repo, "Syncing", []bool{true}, t0.Add(10*time.Hour))
	if err := verify.SaveReport(repo, verify.Report{Story: syncing.ID, Commit: "3333", Passed: false, StoppedAt: "sync"}); err != nil {
		t.Fatal(err)
	}
	g.head(syncing.ID, "4444")
	runningJob(t, repo, syncing.ID, "job-1", "4444", "close-out: flai verify "+syncing.ID+" --all\n")

	moved, _ := story(t, repo, "Moved", []bool{true}, t0.Add(11*time.Hour))
	if err := verify.SaveReport(repo, verify.Report{Story: moved.ID, Commit: "5555", Passed: false, StoppedAt: "sync"}); err != nil {
		t.Fatal(err)
	}
	g.head(moved.ID, "6666")

	first, _ := story(t, repo, "First close-out", []bool{true}, t0.Add(12*time.Hour))
	g.head(first.ID, "7777")
	runningJob(t, repo, first.ID, "job-2", "", "")

	q := compute(t, g, repo)
	if got := ids(q.Eligible); !slices.Equal(got, []string{ok.ID}) {
		t.Errorf("eligible %v, want only %s", got, ok.ID)
	}
	wantOrder := []string{all.ID, missing.ID, failed.ID, stale.ID, noBranch.ID, unticked.ID, threaded.ID, broken.ID, syncing.ID, moved.ID, first.ID}
	if got := ids(q.Ineligible); !slices.Equal(got, wantOrder) {
		t.Fatalf("ineligible %v, want %v", got, wantOrder)
	}
	byID := map[string]Entry{}
	for _, e := range q.Ineligible {
		byID[e.Story] = e
	}
	cases := []struct {
		story string
		kinds []string
		says  []string
	}{
		{all.ID, []string{KindVerifyMissing, KindCriteriaUnticked, KindThreadOpen}, []string{"no flai verify result"}},
		{missing.ID, []string{KindVerifyMissing}, []string{"flai verify " + missing.ID}},
		{failed.ID, []string{KindVerifyFailed}, []string{"failed at its step test:flai", "bbbb"}},
		{stale.ID, []string{KindVerifyStale}, []string{"passed at cccc", "head of story/" + stale.ID + " is dddd"}},
		{noBranch.ID, []string{KindBranchUnread}, []string{"cannot read the head of story/" + noBranch.ID}},
		{unticked.ID, []string{KindCriteriaUnticked}, []string{"criteria 2, 3 are unticked", "flai criteria tick " + unticked.ID}},
		{threaded.ID, []string{KindThreadOpen}, []string{"threads " + onStory + ", " + onTask + " are not resolved"}},
		{broken.ID, []string{KindUnreadable}, []string{"cannot read the last flai verify result", "delete it"}},
		{syncing.ID, []string{KindVerifyRunning}, []string{"failed at its step sync, at 3333", "close-out job job-1 runs at 4444, at its step flai verify", syncing.ID + " is eligible once it passes"}},
		{moved.ID, []string{KindVerifyFailed}, []string{"failed at its step sync, at 5555, before the head of story/" + moved.ID + " moved to 6666", "flai verify " + moved.ID + " --job"}},
		{first.ID, []string{KindVerifyRunning}, []string{first.ID + " has no flai verify result yet, and close-out job job-2 runs at 7777: " + first.ID + " is eligible once it passes"}},
	}
	for _, c := range cases {
		e := byID[c.story]
		if got := kinds(e); !slices.Equal(got, c.kinds) {
			t.Errorf("%s reasons %v, want %v", c.story, got, c.kinds)
			continue
		}
		for _, says := range c.says {
			if !strings.Contains(e.Reasons[0].Text, says) {
				t.Errorf("%s's reason %q does not say %q", c.story, e.Reasons[0].Text, says)
			}
		}
	}
	// each reason that asks for flai verify again carries the close-out as
	// its action, and one that waits on a running job none (ADR-0402)
	for _, id := range []string{missing.ID, failed.ID, stale.ID, moved.ID} {
		if got := byID[id].Reasons[0].Actions; !reflect.DeepEqual(got, []actions.Action{actions.CloseOut(id)}) {
			t.Errorf("%s's reason carries %+v, want its close-out", id, got)
		}
	}
	for _, id := range []string{syncing.ID, first.ID, noBranch.ID, threaded.ID} {
		if got := byID[id].Reasons[0].Actions; len(got) != 0 {
			t.Errorf("%s's reason carries %+v, want no action", id, got)
		}
	}
	data, err := os.ReadFile(unticked.Path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := byID[unticked.ID].Reasons[0].Actions, []actions.Action{actions.TickCriteria(unticked.ID, docedit.Hash(string(data)), []int{2, 3})}; !reflect.DeepEqual(got, want) {
		t.Errorf("the unticked reason carries %+v, want %+v", got, want)
	} else if a := got[0]; a.Method != "item.criteria" || a.Params["id"] != unticked.ID || !slices.Equal(a.Params["tick"].([]int), []int{2, 3}) || a.Confirm == "" {
		t.Errorf("the ticking %+v must be item.criteria of criteria 2 and 3, asked first", a)
	}
	if got := ActionsOf(byID[all.ID].Reasons); len(got) != 2 || got[0].Method != "verify.run" || got[1].Method != "item.criteria" {
		t.Errorf("the actions of %s's reasons are %+v, want its close-out and its ticking", all.ID, got)
	}
	if got := byID[unticked.ID].Reasons[0].Criteria; !slices.Equal(got, []int{2, 3}) {
		t.Errorf("unticked criteria %v, want [2 3]", got)
	}
	if got := byID[threaded.ID].Reasons[0].Threads; !slices.Equal(got, []string{onStory, onTask}) {
		t.Errorf("open threads %v, want %s and %s, not the resolved %s", got, onStory, onTask, resolved)
	}
	if byID[stale.ID].Head != "dddd" || byID[missing.ID].Head != "" {
		t.Errorf("heads %q and %q, want the stale story's head and none for the unverified", byID[stale.ID].Head, byID[missing.ID].Head)
	}
	if job := byID[syncing.ID].Reasons[0].Job; job == nil || job.ID != "job-1" || job.Head != "4444" || job.Step != closeout.StepVerify || !job.Started.Equal(t0) {
		t.Errorf("syncing job %+v, want job-1 at 4444 on its step flai verify", job)
	}
	if job := byID[first.ID].Reasons[0].Job; job == nil || job.ID != "job-2" || job.Head != "7777" || job.Step != "" {
		t.Errorf("first job %+v, want job-2 at the branch's head 7777 with no step", job)
	}
	if job := byID[moved.ID].Reasons[0].Job; job != nil {
		t.Errorf("moved job %+v, want none", job)
	}
}

// S-1070, ADR-0406: a criterion the operator waived holds a story out of the
// queue no more than a ticked one. The reason, its numbers, and its ticking
// name only the criteria neither ticked nor waived, and a waiver whose
// criterion was reworded, or one that was ended, holds the story again.
func TestAWaivedCriterionHoldsNoStoryOutOfTheQueue(t *testing.T) {
	for name, c := range map[string]struct {
		ticks  []bool
		waived []string
		reword bool   // criterion b, after the waiving
		holds  []int  // the criteria named; none when the story is eligible
		text   string // what the reason says
	}{
		"every one ticked or waived":      {ticks: []bool{true, false, false}, waived: []string{"criterion b", "criterion c"}},
		"every one waived":                {ticks: []bool{false, false}, waived: []string{"criterion a", "criterion b"}},
		"one waived and one not":          {ticks: []bool{true, false, false}, waived: []string{"criterion b"}, holds: []int{3}, text: "acceptance criterion 3 is unticked"},
		"a waived criterion was reworded": {ticks: []bool{true, false}, waived: []string{"criterion b"}, reword: true, holds: []int{2}, text: "acceptance criterion 2 is unticked"},
		"the waivers were ended":          {ticks: []bool{true, false, false}, holds: []int{2, 3}, text: "acceptance criteria 2, 3 are unticked"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := project(t, "")
			g := scriptedGit{}
			s, _ := story(t, repo, "Waived", c.ticks, t0.Add(time.Hour))
			passed(t, repo, g, s.ID, "aaaa")
			waive(t, repo, s, c.waived...)
			if c.reword {
				s.Body = strings.Replace(s.Body, "] criterion b", "] criterion b, reworded", 1)
				if err := repo.Save(s); err != nil {
					t.Fatal(err)
				}
			}
			q := compute(t, g, repo)
			if len(c.holds) == 0 {
				if !slices.Equal(ids(q.Eligible), []string{s.ID}) || len(q.Ineligible) != 0 {
					t.Errorf("eligible %v, ineligible %+v; want %s eligible", ids(q.Eligible), q.Ineligible, s.ID)
				}
				return
			}
			if len(q.Eligible) != 0 || len(q.Ineligible) != 1 || !slices.Equal(kinds(q.Ineligible[0]), []string{KindCriteriaUnticked}) {
				t.Fatalf("eligible %v, ineligible %+v; want %s held by %s alone", ids(q.Eligible), q.Ineligible, s.ID, KindCriteriaUnticked)
			}
			r := q.Ineligible[0].Reasons[0]
			if !slices.Equal(r.Criteria, c.holds) || !strings.Contains(r.Text, c.text) || !strings.Contains(r.Text, "waive it with flai criteria waive "+s.ID) {
				t.Errorf("reason %q on %v, want one saying %q on %v", r.Text, r.Criteria, c.text, c.holds)
			}
			data, err := os.ReadFile(s.Path)
			if err != nil {
				t.Fatal(err)
			}
			if want := []actions.Action{actions.TickCriteria(s.ID, docedit.Hash(string(data)), c.holds)}; !reflect.DeepEqual(r.Actions, want) {
				t.Errorf("the reason carries %+v, want %+v", r.Actions, want)
			}
		})
	}
}

// S-1070, ADR-0406: under the validating lane a story with its unticked
// criterion waived is approved, and one approved whose waiver has since ended
// is not eligible, so the lane does not pull it.
func TestUnderTheLaneAStoryWithAWaivedCriterionIsApproved(t *testing.T) {
	repo := runBoard(t, project(t, ""), laneBoard)
	g := scriptedGit{}
	s, _ := story(t, repo, "Waived", []bool{true, false}, t0.Add(time.Hour))
	passed(t, repo, g, s.ID, "aaaa")

	var refused *Refusal
	if _, err := Add(g, repo, s.ID, "alex", t0.Add(2*time.Hour)); !errors.As(err, &refused) || len(refused.Reasons) != 1 || refused.Reasons[0].Kind != KindCriteriaUnticked {
		t.Errorf("approve %s with a criterion neither ticked nor waived: %v; want %s", s.ID, err, KindCriteriaUnticked)
	}
	waive(t, repo, s, "criterion b")
	if no, waits := compute(t, g, repo).ApprovalOf(s.ID); len(no) != 0 || len(waits) != 0 {
		t.Errorf("the approval of %s is refused by %+v and waits for %+v, want neither", s.ID, no, waits)
	}
	if ch, err := Add(g, repo, s.ID, "alex", t0.Add(2*time.Hour)); err != nil || !ch.Changed {
		t.Fatalf("approve %s with its criterion waived: %+v, %v; want it kept", s.ID, ch, err)
	}
	if q := compute(t, g, repo); len(q.Eligible) != 1 || !q.Eligible[0].Enqueued {
		t.Errorf("eligible %+v, want %s approved", q.Eligible, s.ID)
	}
	waive(t, repo, s)
	if q := compute(t, g, repo); len(q.Eligible) != 0 || len(q.Ineligible) != 1 || !slices.Equal(kinds(q.Ineligible[0]), []string{KindCriteriaUnticked}) {
		t.Errorf("once its waiver ended: eligible %v, ineligible %+v; want %s held", ids(q.Eligible), q.Ineligible, s.ID)
	}
}

// runningJob writes a running close-out job id of story under repo's cache
// dir, started at t0 at head, and, when log is not "", its log.
func runningJob(t *testing.T, repo *workitem.Repo, story, id, head, log string) {
	t.Helper()
	dir := closeout.Dir(repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := closeout.WriteJob(dir, closeout.Job{ID: id, Story: story, By: "agent", Started: t0, Head: head}); err != nil {
		t.Fatal(err)
	}
	if log != "" {
		if err := os.WriteFile(closeout.LogPath(repo.CacheDir(), story), []byte(log), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// openThread opens a thread on the item on and returns its ID.
func openThread(t *testing.T, repo *workitem.Repo, on, title string) string {
	t.Helper()
	th, err := threads.New(repo, threads.NewOptions{Title: title, On: on, Author: "agent", Text: "Which?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	return th.ID
}

// ADR-0173: under pull-request acceptance the queue is off, says why, and
// lists no story, eligible or not, reading neither git nor the state.
func TestUnderPullRequestAcceptanceTheQueueIsOff(t *testing.T) {
	repo := project(t, "pull-request")
	g := scriptedGit{}
	s, _ := story(t, repo, "Ready to land", []bool{true}, t0.Add(time.Hour))
	passed(t, repo, g, s.ID, "aaaa")
	writeState(t, repo.CacheDir(), "{")
	q, err := Compute(g, repo)
	if err != nil {
		t.Fatal(err)
	}
	if !q.Off || q.Mode != "pull-request" || len(q.Eligible) != 0 || len(q.Ineligible) != 0 || q.Batch != nil {
		t.Errorf("queue %+v, want off with no story", q)
	}
	for _, says := range []string{"local acceptance only", "required checks", "forge_stale", "ADR-0169"} {
		if !strings.Contains(q.OffReason, says) {
			t.Errorf("off reason %q does not say %q", q.OffReason, says)
		}
	}
	data, err := json.Marshal(q)
	if err != nil {
		t.Fatal(err)
	}
	for _, says := range []string{`"off":true`, `"eligible":[]`, `"ineligible":[]`} {
		if !strings.Contains(string(data), says) {
			t.Errorf("JSON %s does not hold %s", data, says)
		}
	}
}

// countingGit is scriptedGit that counts every process it is asked for,
// from any goroutine.
type countingGit struct {
	scriptedGit
	calls *[]string
	mu    *sync.Mutex
}

func (g countingGit) Run(dir, name string, args ...string) (string, error) {
	g.mu.Lock()
	*g.calls = append(*g.calls, name+" "+strings.Join(args, " "))
	g.mu.Unlock()
	return g.scriptedGit.Run(dir, name, args...)
}

func (g countingGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// S-0604: while no story is in review the queue reads no thread and runs no
// git, not even the main checkout's git status, and answers as it did: the
// state, no story listed, and no window. With a story in review it reads the
// threads, so a thread file that cannot be read is its error again.
func TestWithNoStoryInReviewTheQueueReadsNoThreadAndRunsNoGit(t *testing.T) {
	repo := project(t, "")
	story(t, repo, "Working", []bool{true})
	writeState(t, repo.CacheDir(), `{"enqueued": [{"story": "S-9", "by": "orchestrator", "at": "2026-10-19T08:00:00Z"}]}`)
	dir := filepath.Join(repo.WipDir(), threads.Folder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "TH-0001-broken.md"), []byte("---\nid: [unclosed\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var calls []string
	g := countingGit{scriptedGit: scriptedGit{}, calls: &calls, mu: &sync.Mutex{}}

	q, err := ComputeAt(g, repo, t0)
	if err != nil {
		t.Fatalf("queue with no story in review read the threads: %v", err)
	}
	if len(calls) != 0 {
		t.Errorf("queue with no story in review ran %q, want no process", calls)
	}
	if q.Mode != "local" || q.Off || len(q.Eligible) != 0 || len(q.Ineligible) != 0 || q.Window != nil || q.Batch != nil || len(q.Outcomes) != 0 {
		t.Errorf("queue %+v, want local with no story listed, no batch, outcome, or window", q)
	}
	if len(q.Enqueued) != 1 || q.Enqueued[0].Story != "S-9" {
		t.Errorf("enqueued %+v, want the state's S-9", q.Enqueued)
	}

	story(t, repo, "Done building", []bool{true}, t0.Add(time.Hour))
	if _, err := ComputeAt(g, repo, t0); err == nil || !strings.Contains(err.Error(), "TH-0001-broken.md") {
		t.Errorf("queue with a story in review gave %v, want the broken thread file's error", err)
	}
}

// The queue carries the state's enqueued stories, its batch and step, and
// its outcomes, and marks each enqueued story; with no state it has no
// batch and no outcomes.
func TestTheQueueCarriesTheState(t *testing.T) {
	repo := project(t, "")
	g := scriptedGit{}
	s1, _ := story(t, repo, "One", []bool{true}, t0.Add(time.Hour))
	s2, _ := story(t, repo, "Two", []bool{true}, t0.Add(2*time.Hour))
	passed(t, repo, g, s1.ID, "aaaa")
	passed(t, repo, g, s2.ID, "bbbb")

	empty := compute(t, g, repo)
	if empty.Batch != nil || len(empty.Outcomes) != 0 || len(empty.Enqueued) != 0 || empty.Eligible[0].Enqueued {
		t.Errorf("queue with no state %+v, want no batch, outcomes, or enqueued", empty)
	}

	writeState(t, repo.CacheDir(), `{"enqueued": [{"story": "S-2", "by": "orchestrator", "at": "2026-10-19T08:00:00Z"}],
  "batch": {"stories": ["`+s2.ID+`"], "step": "verifying"},
  "outcomes": [{"story": "`+s1.ID+`", "outcome": "sent-back", "at": "2026-10-19T07:00:00Z", "detail": "test:flai failed"}]}`)
	q := compute(t, g, repo)
	if q.Batch == nil || q.Batch.Step != "verifying" || !slices.Equal(q.Batch.Stories, []string{s2.ID}) {
		t.Errorf("batch %+v, want %s verifying", q.Batch, s2.ID)
	}
	if len(q.Outcomes) != 1 || q.Outcomes[0].Outcome != "sent-back" || len(q.Enqueued) != 1 {
		t.Errorf("outcomes %+v, enqueued %+v", q.Outcomes, q.Enqueued)
	}
	if q.Eligible[0].Enqueued || !q.Eligible[1].Enqueued {
		t.Errorf("enqueued marks %v and %v, want only %s, enqueued as S-2", q.Eligible[0].Enqueued, q.Eligible[1].Enqueued, s2.ID)
	}
}

// ADR-0234: the queue carries the preflight's hold as the state has it, apart
// from the operator's, with when it began, each finding, and its thread, and
// flai board --json shows it under queue as preflight; with no hold it has
// none.
func TestTheQueueCarriesThePreflightHold(t *testing.T) {
	repo := project(t, "")
	g := scriptedGit{}
	if q := compute(t, g, repo); q.Preflight != nil {
		t.Errorf("preflight %+v with no state, want none", q.Preflight)
	}
	writeState(t, repo.CacheDir(), `{"preflight": {"since": "2026-10-19T08:00:00Z", "main": "m1",
  "findings": [{"tier": "lint", "checkout": "main", "path": "wip/kanban/tasks/T-1-x.md", "line": 3, "column": 5, "level": "error", "rule": "MD051", "alias": "link-fragments", "message": "Link fragments should be valid"}],
  "thread": "TH-0042"}, "outcomes": []}`)
	q := compute(t, g, repo)
	h := q.Preflight
	if h == nil || !h.Since.Equal(time.Date(2026, 10, 19, 8, 0, 0, 0, time.UTC)) || h.Main != "m1" || h.Thread != "TH-0042" {
		t.Fatalf("preflight %+v, want the state's hold since 08:00 at m1 with TH-0042", h)
	}
	if len(h.Findings) != 1 || h.Findings[0].Path != "wip/kanban/tasks/T-1-x.md" || h.Findings[0].Line != 3 || h.Findings[0].Rule != "MD051" {
		t.Errorf("findings %+v, want the one MD051 at line 3", h.Findings)
	}
	if q.Held {
		t.Error("held, want the preflight's hold apart from the operator's")
	}
	data, err := json.Marshal(Board{Queue: &q})
	if err != nil || !strings.Contains(string(data), `"queue":{`) || !strings.Contains(string(data), `"preflight":{"since":"2026-10-19T08:00:00Z","main":"m1","findings":[{"tier":"lint","checkout":"main","path":"wip/kanban/tasks/T-1-x.md","line":3,"column":5,"level":"error","rule":"MD051","alias":"link-fragments","message":"Link fragments should be valid"}],"thread":"TH-0042"}`) {
		t.Errorf("as the board's JSON: %v\n%s", err, data)
	}
}

// A malformed state is an error of the queue, naming the file.
func TestAMalformedStateIsAnErrorOfTheQueue(t *testing.T) {
	repo := project(t, "")
	writeState(t, repo.CacheDir(), "{")
	if _, err := Compute(scriptedGit{}, repo); err == nil || !strings.Contains(err.Error(), StatePath(repo.CacheDir())) {
		t.Errorf("error %v, want one naming %s", err, StatePath(repo.CacheDir()))
	}
}

// ADR-0174: the queue can batch only with the host action on, accept_reviews
// on, and local acceptance, as flai serve builds a batch.
func TestTheQueueBatchesOnlyWithTheActionAcceptReviewsAndLocalAcceptance(t *testing.T) {
	on := manifest.Manifest{Orchestration: manifest.Orchestration{Permissions: manifest.Permissions{AcceptReviews: true}}}
	local := on
	local.Acceptance.Mode = manifest.AcceptLocal
	pr := on
	pr.Acceptance.Mode = manifest.AcceptPullRequest
	for _, c := range []struct {
		name   string
		action bool
		m      manifest.Manifest
		want   bool
	}{
		{"every condition holds, acceptance by default", true, on, true},
		{"every condition holds, acceptance named local", true, local, true},
		{"the host action off", false, on, false},
		{"accept_reviews off", true, manifest.Manifest{}, false},
		{"pull-request acceptance", true, pr, false},
	} {
		if got := Batches(c.action, c.m, workflow.Baseline()); got != c.want {
			t.Errorf("%s: Batches = %v, want %v", c.name, got, c.want)
		}
	}
	// ADR-0394 §5: with the validating lane in the workflow, never.
	if Batches(true, local, runBoard(t, project(t, ""), laneBoard).Flow()) {
		t.Error("Batches under the validating lane = true, want false")
	}
}

// S-0552: the window opens when the first of the stories picked was
// enqueued, whatever their order, and lasts the coalesce; there is none
// once it ends, with no story, with as many stories as the limit, and with
// no coalesce.
func TestTheWindowOpensWithTheFirstStoryEnqueued(t *testing.T) {
	picks := []Entry{{Story: "S-0002"}, {Story: "S-0001"}}
	enqueued := []Enqueued{{Story: "S-1", At: t0.Add(time.Minute)}, {Story: "S-0002", At: t0.Add(2 * time.Minute)}, {Story: "S-0003", At: t0}}
	w := window(picks, enqueued, 4, 3*time.Minute, t0.Add(3*time.Minute))
	if w == nil || !w.Ends.Equal(t0.Add(4*time.Minute)) || !slices.Equal(w.Stories, []string{"S-0002", "S-0001"}) || w.BatchMax != 4 {
		t.Errorf("window %+v, want S-0002 and S-0001 until %s, of 4", w, t0.Add(4*time.Minute))
	}
	for _, c := range []struct {
		name  string
		picks []Entry
		limit int
		wait  time.Duration
		now   time.Time
	}{
		{"ended", picks, 4, 3 * time.Minute, t0.Add(4 * time.Minute)},
		{"no story", nil, 4, 3 * time.Minute, t0},
		{"as many as the limit", picks, 2, 3 * time.Minute, t0},
		{"no coalesce", picks, 4, 0, t0},
	} {
		if w := window(c.picks, enqueued, c.limit, c.wait, c.now); w != nil {
			t.Errorf("%s: window %+v, want none", c.name, w)
		}
	}
}

// S-0552: the queue carries the window its next batch fills in, as flai
// queue --json and the board give it, while no batch is under way or the
// last was dropped with its result; not while the queue is held, by the
// operator or the preflight, a batch is
// under way or waits to land, the window has ended, or the main branch's
// head cannot be read.
func TestTheQueueCarriesTheWindow(t *testing.T) {
	repo := project(t, "")
	g := scriptedGit{}
	g.script("main", "rev-parse", "--abbrev-ref", "HEAD")
	g.script("m1", "rev-parse", "--verify", "--quiet", "refs/heads/main^{commit}")
	s, _ := story(t, repo, "Ready", []bool{true}, t0.Add(time.Hour))
	passed(t, repo, g, s.ID, "aaaa")
	enqueued := `"enqueued": [{"story": "` + s.ID + `", "by": "alex", "at": "2026-10-19T08:00:00Z"}]`
	ends := time.Date(2026, 10, 19, 8, 3, 0, 0, time.UTC)

	writeState(t, repo.CacheDir(), "{"+enqueued+"}")
	q, err := ComputeAt(g, repo, ends.Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if w := q.Window; w == nil || !w.Ends.Equal(ends) || !slices.Equal(w.Stories, []string{s.ID}) || w.BatchMax != 4 {
		t.Fatalf("window %+v, want %s until %s", w, s.ID, ends)
	}
	data, err := json.Marshal(q)
	if err != nil || !strings.Contains(string(data), `"window":{"ends":"2026-10-19T08:03:00Z","stories":["`+s.ID+`"],"batch_max":4}`) {
		t.Errorf("as JSON: %v\n%s", err, data)
	}
	if q, err := ComputeAt(g, repo, ends); err != nil || q.Window != nil {
		t.Errorf("window %+v, %v once it ended", q.Window, err)
	}
	dropped := `"batch": {"stories": ["` + s.ID + `"], "step": "verified", "result": {"passed": true, "finished_at": "2026-10-19T08:01:00Z"}, "dropped": {"reason": "x", "by": "alex", "at": "2026-10-19T08:01:30Z"}}`
	writeState(t, repo.CacheDir(), "{"+enqueued+", "+dropped+"}")
	if q, err := ComputeAt(g, repo, ends.Add(-time.Minute)); err != nil || q.Window == nil {
		t.Errorf("window %+v, %v with the last batch dropped, want one", q.Window, err)
	}

	for name, state := range map[string]string{
		"held":                  `"held": true, "held_by": "alex", "held_at": "2026-10-19T08:00:30Z"`,
		"held by the preflight": `"preflight": {"since": "2026-10-19T08:00:30Z", "findings": [{"tier": "lint", "checkout": "main", "path": "a.md", "message": "x"}]}`,
		"a batch under way":     `"batch": {"stories": ["` + s.ID + `"], "step": "verifying unit"}`,
		"a batch to land":       `"batch": {"stories": ["` + s.ID + `"], "step": "verified", "result": {"passed": true, "finished_at": "2026-10-19T08:01:00Z"}}`,
		"dropped while it ran":  `"batch": {"stories": ["` + s.ID + `"], "step": "verifying unit", "dropped": {"reason": "x", "by": "alex", "at": "2026-10-19T08:01:30Z"}}`,
	} {
		writeState(t, repo.CacheDir(), "{"+enqueued+", "+state+"}")
		if q, err := ComputeAt(g, repo, ends.Add(-time.Minute)); err != nil || q.Window != nil {
			t.Errorf("%s: window %+v, %v; want none", name, q.Window, err)
		}
	}
	writeState(t, repo.CacheDir(), "{"+enqueued+"}")
	delete(g, "rev-parse --abbrev-ref HEAD")
	if q, err := ComputeAt(g, repo, ends.Add(-time.Minute)); err != nil || q.Window != nil {
		t.Errorf("main unread: window %+v, %v; want none", q.Window, err)
	}
}

// S-0698, I-0333: the queue reads every branch head with one git
// for-each-ref and the main checkout's status with one git status, however
// many stories are in review, where it ran a rev-parse for each story and two
// more for the main branch. While no story in review has a passing flai
// verify result, no head can be held back by the main checkout's dirt, and
// it reads only the heads, to tell a result from before the head moved
// (I-0384); with no result and no close-out job, it runs no git at all.
func TestTheQueuesGitDoesNotGrowWithTheStoriesInReview(t *testing.T) {
	status := []string{"-c", "core.quotePath=false", "status", "--porcelain", "--no-renames", "--untracked-files=all"}
	for _, n := range []int{1, 3, 6} {
		repo := project(t, "")
		var calls []string
		g := countingGit{scriptedGit: scriptedGit{}, calls: &calls, mu: &sync.Mutex{}}
		g.script("main", "rev-parse", "--abbrev-ref", "HEAD")
		g.script("m1", "rev-parse", "--verify", "--quiet", "refs/heads/main^{commit}")
		g.script("", status...)
		var stories []string
		for i := range n {
			s, _ := story(t, repo, "Verified", []bool{true}, t0.Add(time.Duration(i+1)*time.Hour))
			passed(t, repo, g.scriptedGit, s.ID, "c0ffee"+s.ID)
			stories = append(stories, s.ID)
		}
		writeState(t, repo.CacheDir(), `{"enqueued": [{"story": "`+stories[0]+`", "by": "alex", "at": "2026-10-19T08:00:00Z"}]}`)

		q, err := ComputeAt(g, repo, time.Date(2026, 10, 19, 8, 1, 0, 0, time.UTC))
		if err != nil {
			t.Fatal(err)
		}
		if got := ids(q.Eligible); !slices.Equal(got, stories) {
			t.Errorf("%d in review: eligible %v, want %v", n, got, stories)
		}
		if q.Window == nil {
			t.Errorf("%d in review: no window, want the enqueued story's, from main's head", n)
		}
		slices.Sort(calls)
		want := []string{"git -c core.quotePath=false status --porcelain --no-renames --untracked-files=all", "git for-each-ref"}
		if len(calls) != 2 || calls[0] != want[0] || !strings.HasPrefix(calls[1], want[1]+" ") {
			t.Errorf("%d in review: the queue ran %q, want one git status and one git for-each-ref", n, calls)
		}

		calls = calls[:0]
		for _, id := range stories {
			if err := verify.SaveReport(repo, verify.Report{Story: id, Commit: "c0ffee" + id, Passed: false}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := ComputeAt(g, repo, t0); err != nil {
			t.Fatal(err)
		}
		if len(calls) != 1 || !strings.HasPrefix(calls[0], "git for-each-ref ") {
			t.Errorf("%d in review, none passed: the queue ran %q, want one git for-each-ref", n, calls)
		}

		calls = calls[:0]
		for _, id := range stories {
			if err := os.Remove(verify.ReportPath(repo, id)); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := ComputeAt(g, repo, t0); err != nil {
			t.Fatal(err)
		}
		if len(calls) != 0 {
			t.Errorf("%d in review, none verified: the queue ran %q, want no git", n, calls)
		}
	}
}

// ADR-0301 §7, I-0380: a story whose branch changes the workflow file, as
// its last flai verify at the head of its branch lists the files it changed,
// is listed with the reason workflow_file, naming the file, and never
// batched, since the operator alone accepts it; the file is the one under the
// manifest's design folder, and a story that changes other files is eligible.
func TestAStoryThatChangesTheWorkflowFileIsNeverBatched(t *testing.T) {
	for _, design := range []string{"design", "spec"} {
		repo := project(t, "")
		repo.Manifest.Layout["design"] = design
		g := scriptedGit{}
		wf := design + "/workflows/board.md"
		changes, _ := story(t, repo, "Changes the board", []bool{true}, t0.Add(time.Hour))
		other, _ := story(t, repo, "Changes the code", []bool{true}, t0.Add(2*time.Hour))
		for id, paths := range map[string][]string{changes.ID: {"cli/main.go", wf}, other.ID: {"cli/main.go", "elsewhere/workflows/board.md"}} {
			if err := verify.SaveReport(repo, verify.Report{Story: id, Commit: "c0ffee" + id, Passed: true, Paths: paths}); err != nil {
				t.Fatal(err)
			}
			g.head(id, "c0ffee"+id)
		}
		q := compute(t, g, repo)
		if got := ids(q.Eligible); !slices.Equal(got, []string{other.ID}) {
			t.Errorf("design %s: eligible %v, want only %s", design, got, other.ID)
		}
		if len(q.Ineligible) != 1 {
			t.Fatalf("design %s: ineligible %+v, want %s alone", design, q.Ineligible, changes.ID)
		}
		e := q.Ineligible[0]
		if e.Story != changes.ID || !slices.Equal(kinds(e), []string{KindWorkflowFile}) || !slices.Equal(e.Reasons[0].Paths, []string{wf}) {
			t.Errorf("design %s: %+v, want %s with the one reason %s naming %s", design, e, changes.ID, KindWorkflowFile, wf)
		}
		for _, says := range []string{"story/" + changes.ID + " changes the workflow file " + wf, "only the operator accepts " + changes.ID, "the queue never batches it", "ADR-0301 §7"} {
			if !strings.Contains(e.Reasons[0].Text, says) {
				t.Errorf("design %s: reason %q does not say %q", design, e.Reasons[0].Text, says)
			}
		}
	}
}

// I-0638: a project may be a folder of its repository, whose own workflow file
// is the one that counts. Another of that name, such as a template's, leaves
// the story eligible.
func TestTheWorkflowFileOfAProjectInAFolderIsNeverBatched(t *testing.T) {
	repo := project(t, "")
	g := scriptedGit{}
	g.script("sub/", "rev-parse", "--show-prefix")
	const wf = "sub/design/workflows/board.md"
	changes, _ := story(t, repo, "Changes the board", []bool{true}, t0.Add(time.Hour))
	other, _ := story(t, repo, "Changes a template's", []bool{true}, t0.Add(2*time.Hour))
	for id, path := range map[string]string{changes.ID: wf, other.ID: "sub/template/design/workflows/board.md"} {
		if err := verify.SaveReport(repo, verify.Report{Story: id, Commit: "c0ffee" + id, Passed: true, Paths: []string{path}}); err != nil {
			t.Fatal(err)
		}
		g.head(id, "c0ffee"+id)
	}
	q := compute(t, g, repo)
	if got := ids(q.Eligible); !slices.Equal(got, []string{other.ID}) {
		t.Errorf("eligible %v, want only %s", got, other.ID)
	}
	if len(q.Ineligible) != 1 || q.Ineligible[0].Story != changes.ID || !slices.Equal(kinds(q.Ineligible[0]), []string{KindWorkflowFile}) || !slices.Equal(q.Ineligible[0].Reasons[0].Paths, []string{wf}) {
		t.Errorf("ineligible %+v, want %s with the reason %s naming %s", q.Ineligible, changes.ID, KindWorkflowFile, wf)
	}
}

// ADR-0394 §4: under the validating lane a story that changes the workflow
// file is eligible, since the operator approves it and the lane lands it on
// that approval; the orchestrator's vouch refuses its own approval of it.
func TestUnderTheLaneAStoryThatChangesTheWorkflowFileIsEligible(t *testing.T) {
	repo := runBoard(t, project(t, ""), laneBoard)
	g := scriptedGit{}
	wf := "design/workflows/board.md"
	changes, _ := story(t, repo, "Changes the board", []bool{true}, t0.Add(time.Hour))
	if err := verify.SaveReport(repo, verify.Report{Story: changes.ID, Commit: "c0ffee", Passed: true, Paths: []string{"cli/main.go", wf}}); err != nil {
		t.Fatal(err)
	}
	g.head(changes.ID, "c0ffee")
	q := compute(t, g, repo)
	if got := ids(q.Eligible); !slices.Equal(got, []string{changes.ID}) {
		t.Errorf("eligible %v, ineligible %+v; want %s eligible under the lane", got, q.Ineligible, changes.ID)
	}
}

// deployed writes the kluster record of story's namespace in repo's main
// checkout: its deploy at commit with outcome, failed at failedStep when it
// failed, and its checks' commit and outcome.
func deployed(t *testing.T, repo *workitem.Repo, story, commit, outcome, failedStep, checksCommit, checksOutcome string) {
	t.Helper()
	ns, err := kluster.StoryNamespace(story)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(kluster.Record{Story: story, Namespace: ns, Commit: commit, Outcome: outcome, FailedStep: failedStep, ChecksCommit: checksCommit, ChecksOutcome: checksOutcome})
	if err != nil {
		t.Fatal(err)
	}
	path := kluster.RecordPath(repo.MainRoot, ns)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// ADR-0254 §5a: while the kluster host action is on, a story whose
// namespace was not deployed, or whose checks did not pass, at its branch's
// head is listed with the reason kluster, naming the last job and its
// outcome, and left out of every batch, as flai accept --batch would refuse
// it; once the gate passes, or with the action off, it is eligible.
func TestTheKlusterGateHoldsAStoryOutOfTheQueue(t *testing.T) {
	repo := project(t, "")
	repo.Manifest.Kluster = &manifest.Kluster{Config: "kluster.yaml"}
	g := scriptedGit{}
	s, _ := story(t, repo, "Deployed", []bool{true}, t0.Add(time.Hour))
	passed(t, repo, g, s.ID, "aaaa")
	writeState(t, repo.CacheDir(), `{"enqueued": [{"story": "`+s.ID+`", "by": "alex", "at": "2026-10-19T07:30:00Z"}]}`)
	on := Actions{Kluster: true, Checks: true}
	queue := func(act Actions) Queue {
		t.Helper()
		q, err := ComputeWith(g, repo, t0.Add(2*time.Hour), act)
		if err != nil {
			t.Fatal(err)
		}
		return q
	}
	held := func(name string, act Actions, says ...string) {
		t.Helper()
		q := queue(act)
		if len(q.Eligible) != 0 || len(q.Ineligible) != 1 {
			t.Fatalf("%s: eligible %v, ineligible %v; want %s held", name, ids(q.Eligible), ids(q.Ineligible), s.ID)
		}
		e := q.Ineligible[0]
		if got := kinds(e); !slices.Equal(got, []string{KindKluster}) {
			t.Fatalf("%s: reasons %v, want only %s", name, got, KindKluster)
		}
		for _, w := range append(says, "ADR-0254", "flai kluster deploy "+s.ID) {
			if !strings.Contains(e.Reasons[0].Text, w) {
				t.Errorf("%s: reason %q does not say %q", name, e.Reasons[0].Text, w)
			}
		}
		if got := e.Reasons[0].Actions; !reflect.DeepEqual(got, []actions.Action{actions.Deploy(s.ID)}) {
			t.Errorf("%s: the reason carries %+v, want the deploy of %s", name, got, s.ID)
		}
		if picks := pick(q, "m1", 4); len(picks) != 0 {
			t.Errorf("%s: batch %v, want none", name, ids(picks))
		}
	}
	eligible := func(name string, act Actions) {
		t.Helper()
		q := queue(act)
		if !slices.Equal(ids(q.Eligible), []string{s.ID}) || len(q.Ineligible) != 0 {
			t.Errorf("%s: eligible %v, ineligible %+v; want %s eligible", name, ids(q.Eligible), q.Ineligible, s.ID)
		}
		if picks := pick(q, "m1", 4); !slices.Equal(ids(picks), []string{s.ID}) {
			t.Errorf("%s: batch %v, want %s", name, ids(picks), s.ID)
		}
	}

	held("never deployed", on, "was never deployed")
	eligible("never deployed, the action off", Actions{Checks: true})
	deployed(t, repo, s.ID, "aaaa", kluster.OutcomeFailed, kluster.StepDeploy, "", "")
	held("deploy failed", on, "the deploy of "+s.ID, "failed at the deploy step")
	eligible("deploy failed, the action off", Actions{})
	deployed(t, repo, s.ID, "9999", kluster.OutcomePassed, "", "9999", kluster.OutcomePassed)
	held("deployed at an older head", on, "was at 9999, not at the story's head aaaa")
	deployed(t, repo, s.ID, "aaaa", kluster.OutcomePassed, "", "aaaa", kluster.OutcomeFailed)
	held("checks failed", on, "checks run against it there ended failed", "and the checks run against it passed")
	eligible("checks failed, checks off", Actions{Kluster: true})
	deployed(t, repo, s.ID, "aaaa", kluster.OutcomePassed, "", "aaaa", kluster.OutcomePassed)
	eligible("deploy and checks passed at the head", on)

	repo.Manifest.Kluster = nil
	deployed(t, repo, s.ID, "aaaa", kluster.OutcomeFailed, kluster.StepDeploy, "", "")
	eligible("no kluster: block", on)
}

// renamedBoard is a workflow other than the baseline (S-0743): in-progress
// is doing and review is awaiting, neither with an alias, and testing, of
// the active kind, sits between them. A queue that reads a state's name in
// place of its kind or a transition's effect takes, or sends back, the wrong
// story under it.
const renamedBoard = `---
title: Board
updated: 2026-11-15
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: doing, kind: active, limit: true}
  - {name: testing, kind: active, limit: true}
  - {name: awaiting, kind: waiting, limit: true}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: doing, effects: [pull]}
  - {from: doing, to: testing}
  - {from: testing, to: awaiting}
  - {from: awaiting, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: awaiting, to: done, types: [task]}
  - {from: doing, to: done, types: [task]}
  - {from: awaiting, to: doing, effects: [send-back]}
  - {from: testing, to: doing}
  - {from: doing, to: ready}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, doing, testing], to: cancelled, effects: [cancel]}
  - {from: awaiting, to: cancelled, by: [cascade], effects: [cancel]}
  - {from: cancelled, to: backlog, effects: [reopen]}
---
`

// runRenamed has repo run renamedBoard in place of the baseline.
func runRenamed(t *testing.T, repo *workitem.Repo) *workitem.Repo {
	t.Helper()
	w, p := workflow.Parse("design/workflows/board.md", renamedBoard)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	repo.Workflow = &w
	return repo
}

// renamedStory makes, in repo running renamedBoard, a story with its one
// criterion ticked and one task done, moved through doing and testing to
// awaiting at each of awaits, back to doing between them; with no awaits it
// stays in testing. It returns the story.
func renamedStory(t *testing.T, repo *workitem.Repo, title string, awaits ...time.Time) *workitem.Item {
	t.Helper()
	s, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Nature: "feature", Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	s.Body = strings.Replace(s.Body, "## Acceptance criteria\n", "## Acceptance criteria\n- [x] criterion a\n", 1)
	if err := repo.Save(s); err != nil {
		t.Fatal(err)
	}
	move := func(it *workitem.Item, to, reason string, at time.Time) {
		t.Helper()
		if _, err := repo.Transition(it, to, "alex", reason, at); err != nil {
			t.Fatal(err)
		}
	}
	move(s, workitem.Ready, "", t0)
	move(s, "doing", "", t0)
	task, err := repo.Create(workitem.NewOptions{Type: workitem.Task, Title: "Build " + title, Parent: s.ID, Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	move(task, workitem.Ready, "", t0)
	move(task, "doing", "", t0)
	move(task, workitem.Done, "", t0)
	move(s, "testing", "", t0)
	for i, at := range awaits {
		if i > 0 {
			move(s, "doing", "rework", at.Add(-2*time.Minute))
			move(s, "testing", "", at.Add(-time.Minute))
		}
		move(s, "awaiting", "", at)
	}
	return s
}

// S-0743: under a workflow with review renamed awaiting and testing added
// before it, the queue takes the stories in awaiting, the state the
// acceptance leaves from, in the order they last entered it, and leaves the
// story in testing out of both lists, eligible or not.
func TestUnderAnotherWorkflowTheQueueTakesTheStoriesTheAcceptanceLeavesFrom(t *testing.T) {
	repo := runRenamed(t, project(t, ""))
	g := scriptedGit{}
	bounced := renamedStory(t, repo, "Bounced", t0.Add(time.Hour), t0.Add(4*time.Hour))
	early := renamedStory(t, repo, "Early", t0.Add(3*time.Hour))
	inTesting := renamedStory(t, repo, "Testing")
	for _, s := range []*workitem.Item{bounced, early, inTesting} {
		passed(t, repo, g, s.ID, "c0ffee"+s.ID)
	}
	q := compute(t, g, repo)
	if got, want := ids(q.Eligible), []string{early.ID, bounced.ID}; !slices.Equal(got, want) {
		t.Errorf("eligible %v, want %v", got, want)
	}
	if len(q.Ineligible) != 0 {
		t.Errorf("ineligible %+v, want none: %s in testing is not the queue's", q.Ineligible, inTesting.ID)
	}
	if got := q.Eligible[1]; !got.EnteredReview.Equal(t0.Add(4 * time.Hour)) {
		t.Errorf("%s entered review at %s, want its last entry to awaiting, %s", got.Story, got.EnteredReview, t0.Add(4*time.Hour))
	}
	if got := q.Eligible[0]; !got.EnteredReview.Equal(t0.Add(3 * time.Hour)) {
		t.Errorf("%s entered review at %s, want its entry to awaiting, %s", got.Story, got.EnteredReview, t0.Add(3*time.Hour))
	}
}

// S-0743: under a workflow with review renamed awaiting, flai queue add
// refuses a story in testing, naming awaiting as where the queue takes it,
// and enqueues a story in awaiting.
func TestUnderAnotherWorkflowAddTakesAStoryTheAcceptanceLeavesFrom(t *testing.T) {
	repo := runRenamed(t, project(t, ""))
	g := scriptedGit{}
	waiting := renamedStory(t, repo, "Waiting", t0.Add(time.Hour))
	inTesting := renamedStory(t, repo, "Testing")
	for _, s := range []*workitem.Item{waiting, inTesting} {
		passed(t, repo, g, s.ID, "c0ffee"+s.ID)
	}
	_, err := Add(g, repo, inTesting.ID, "alex", t1)
	var refused *Refusal
	want := inTesting.ID + " is not enqueued: the merge queue takes a story in awaiting, and " + inTesting.ID + " is testing; move it to awaiting once its work is done"
	if !errors.As(err, &refused) || refused.Text != want {
		t.Errorf("add %s: %v; want the refusal %q", inTesting.ID, err, want)
	}
	if _, err := Add(g, repo, waiting.ID, "alex", t1); err != nil {
		t.Fatalf("add %s in awaiting: %v", waiting.ID, err)
	}
	st, err := ReadState(repo.CacheDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := st.EnqueuedAs(waiting.ID); !ok {
		t.Errorf("%s in awaiting is not enqueued", waiting.ID)
	}
	if _, ok := st.EnqueuedAs(inTesting.ID); ok {
		t.Errorf("%s in testing is enqueued", inTesting.ID)
	}
}

// acceptNeeds has repo run the baseline workflow with the verify of its
// acceptance listing suites, none when suites is nil, and its manifest
// declare the tiers go-test, of the suite behavior, and integration, of its
// own (ADR-0312 §3).
func acceptNeeds(t *testing.T, repo *workitem.Repo, suites []string) {
	t.Helper()
	w := workflow.Baseline()
	i := slices.IndexFunc(w.Transitions, func(tr workflow.Transition) bool {
		return tr.Takes(workitem.Story) && tr.HasEffect(workflow.EffectAccept)
	})
	if i < 0 {
		t.Fatal("the baseline has no acceptance of a story")
	}
	w.Transitions[i].Verify = nil
	if suites != nil {
		w.Transitions[i].Verify = &workflow.Verify{Suites: workflow.Suites{Names: suites}}
	}
	repo.Workflow = &w
	repo.Manifest.Tests = []manifest.TestTier{
		{Name: "go-test", Command: []string{"go", "test"}, Suite: "behavior"},
		{Name: "integration", Command: []string{"scripts/integration.sh"}},
	}
}

// ranTiers stores story's last flai verify at commit, which ran the steps
// before the tiers and then go-test and integration as given, failing at the
// first tier that did not pass or was not skipped or left to the queue, and
// scripts commit as its branch's head.
func ranTiers(t *testing.T, repo *workitem.Repo, g scriptedGit, story, commit string, goTest, integration verify.State) {
	t.Helper()
	rep := verify.Report{Story: story, Commit: commit, Passed: true, Steps: []verify.Step{
		{Name: "sync", State: verify.Passed}, {Name: "check", State: verify.Passed},
		{Name: "go-test", Tier: true, State: goTest}, {Name: "integration", Tier: true, State: integration},
	}}
	for _, s := range rep.Steps[2:] {
		if s.State == verify.Failed {
			rep.Passed, rep.StoppedAt = false, s.Name
			break
		}
	}
	if err := verify.SaveReport(repo, rep); err != nil {
		t.Fatal(err)
	}
	g.head(story, commit)
}

// ADR-0312 §3: while the acceptance needs only the suite behavior, a story
// whose last flai verify passed go-test at its head is eligible though its
// integration tier, of a suite the acceptance does not need, failed, and its
// head is the entry's; so is one whose go-test was left to the merge queue.
func TestAFailedTierOfASuiteTheAcceptanceDoesNotNeedLeavesAStoryEligible(t *testing.T) {
	repo := project(t, "")
	acceptNeeds(t, repo, []string{"behavior"})
	g := scriptedGit{}
	s, _ := story(t, repo, "Integration failed", []bool{true}, t0.Add(time.Hour))
	ranTiers(t, repo, g, s.ID, "aaaa", verify.Passed, verify.Failed)
	queued, _ := story(t, repo, "Left to the queue", []bool{true}, t0.Add(2*time.Hour))
	ranTiers(t, repo, g, queued.ID, "bbbb", verify.Queued, verify.Failed)
	q := compute(t, g, repo)
	if got := ids(q.Eligible); !slices.Equal(got, []string{s.ID, queued.ID}) {
		t.Fatalf("eligible %v, ineligible %+v; want %s and %s eligible", got, q.Ineligible, s.ID, queued.ID)
	}
	if q.Eligible[0].Head != "aaaa" || q.Eligible[1].Head != "bbbb" {
		t.Errorf("heads %q and %q, want aaaa and bbbb", q.Eligible[0].Head, q.Eligible[1].Head)
	}
}

// ADR-0312 §3: while the acceptance needs the suite behavior, a story whose
// last flai verify failed go-test, or did not reach it because a step before
// the tiers or a tier of another suite before it failed, is ineligible, as
// verify_failed, beside one whose integration tier alone failed, which is
// eligible.
func TestAFailedTierOfASuiteTheAcceptanceNeedsMakesAStoryIneligible(t *testing.T) {
	repo := project(t, "")
	acceptNeeds(t, repo, []string{"behavior"})
	g := scriptedGit{}
	other, _ := story(t, repo, "Integration failed", []bool{true}, t0.Add(30*time.Minute))
	ranTiers(t, repo, g, other.ID, "dddd", verify.Passed, verify.Failed)
	failed, _ := story(t, repo, "Go test failed", []bool{true}, t0.Add(time.Hour))
	ranTiers(t, repo, g, failed.ID, "aaaa", verify.Failed, verify.NotReached)

	unreached, _ := story(t, repo, "Go test not reached", []bool{true}, t0.Add(2*time.Hour))
	if err := verify.SaveReport(repo, verify.Report{Story: unreached.ID, Commit: "bbbb", Passed: false, StoppedAt: "integration", Steps: []verify.Step{
		{Name: "integration", Tier: true, State: verify.Failed}, {Name: "go-test", Tier: true, State: verify.NotReached},
	}}); err != nil {
		t.Fatal(err)
	}
	g.head(unreached.ID, "bbbb")

	synced, _ := story(t, repo, "Sync failed", []bool{true}, t0.Add(3*time.Hour))
	if err := verify.SaveReport(repo, verify.Report{Story: synced.ID, Commit: "cccc", Passed: false, StoppedAt: "sync", Steps: []verify.Step{
		{Name: "sync", State: verify.Failed},
	}}); err != nil {
		t.Fatal(err)
	}
	g.head(synced.ID, "cccc")

	q := compute(t, g, repo)
	if got := ids(q.Eligible); !slices.Equal(got, []string{other.ID}) {
		t.Fatalf("eligible %v, want only %s", got, other.ID)
	}
	byID := map[string]Entry{}
	for _, e := range q.Ineligible {
		byID[e.Story] = e
	}
	for id, says := range map[string]string{failed.ID: "failed at its step go-test", unreached.ID: "failed at its step integration", synced.ID: "failed at its step sync"} {
		e := byID[id]
		if got := kinds(e); !slices.Equal(got, []string{KindVerifyFailed}) {
			t.Errorf("%s reasons %v, want only %s", id, got, KindVerifyFailed)
			continue
		}
		if !strings.Contains(e.Reasons[0].Text, says) {
			t.Errorf("%s's reason %q does not say %q", id, e.Reasons[0].Text, says)
		}
	}
}

// ADR-0312 §3: while the acceptance needs the suites behavior and smoke, a
// story whose last flai verify, at its head, ran only the suite behavior is
// ineligible with the reason verify_suites, naming smoke and the close-out
// that runs it; one that ran every suite is eligible.
func TestAStoryWhoseVerifyDidNotRunASuiteTheAcceptanceNeedsIsIneligible(t *testing.T) {
	repo := project(t, "")
	acceptNeeds(t, repo, []string{"behavior", "smoke"})
	g := scriptedGit{}
	s, _ := story(t, repo, "Behavior only", []bool{true}, t0.Add(time.Hour))
	if err := verify.SaveReport(repo, verify.Report{Story: s.ID, Commit: "aaaa", Passed: true, Suites: []string{"behavior"}, Steps: []verify.Step{
		{Name: "go-test", Tier: true, State: verify.Passed},
	}}); err != nil {
		t.Fatal(err)
	}
	g.head(s.ID, "aaaa")
	every, _ := story(t, repo, "Every suite", []bool{true}, t0.Add(2*time.Hour))
	ranTiers(t, repo, g, every.ID, "bbbb", verify.Passed, verify.Passed)

	q := compute(t, g, repo)
	if got := ids(q.Eligible); !slices.Equal(got, []string{every.ID}) {
		t.Errorf("eligible %v, want only %s", got, every.ID)
	}
	if len(q.Ineligible) != 1 || q.Ineligible[0].Story != s.ID {
		t.Fatalf("ineligible %+v, want only %s", q.Ineligible, s.ID)
	}
	e := q.Ineligible[0]
	if got := kinds(e); !slices.Equal(got, []string{KindVerifySuites}) {
		t.Fatalf("reasons %v, want only %s", got, KindVerifySuites)
	}
	for _, says := range []string{"did not run suite smoke", "flai verify " + s.ID + " --job", "ADR-0312"} {
		if !strings.Contains(e.Reasons[0].Text, says) {
			t.Errorf("reason %q does not say %q", e.Reasons[0].Text, says)
		}
	}
	if e.Reasons[0].Text != verify.SuitesNotRunText(s.ID, []string{"smoke"}) {
		t.Errorf("reason %q, want the acceptance's words %q", e.Reasons[0].Text, verify.SuitesNotRunText(s.ID, []string{"smoke"}))
	}
}

// ADR-0312 §3: while the acceptance needs no suite, a story in review with no
// flai verify result, or a failed one, is eligible from the head of its
// branch, which the batch rebases; one whose head cannot be read is not.
func TestWhenTheAcceptanceNeedsNoSuiteNoVerifyResultHoldsAStory(t *testing.T) {
	repo := project(t, "")
	acceptNeeds(t, repo, nil)
	g := scriptedGit{}
	unverified, _ := story(t, repo, "Unverified", []bool{true}, t0.Add(time.Hour))
	g.head(unverified.ID, "aaaa")
	failed, _ := story(t, repo, "Failed", []bool{true}, t0.Add(2*time.Hour))
	ranTiers(t, repo, g, failed.ID, "bbbb", verify.Failed, verify.NotReached)
	noBranch, _ := story(t, repo, "No branch", []bool{true}, t0.Add(3*time.Hour))

	q := compute(t, g, repo)
	if got := ids(q.Eligible); !slices.Equal(got, []string{unverified.ID, failed.ID}) {
		t.Fatalf("eligible %v, ineligible %+v; want %s and %s", got, q.Ineligible, unverified.ID, failed.ID)
	}
	if q.Eligible[0].Head != "aaaa" || q.Eligible[1].Head != "bbbb" {
		t.Errorf("heads %q and %q, want aaaa and bbbb", q.Eligible[0].Head, q.Eligible[1].Head)
	}
	if len(q.Ineligible) != 1 || !slices.Equal(kinds(q.Ineligible[0]), []string{KindBranchUnread}) {
		t.Fatalf("ineligible %+v, want %s with only %s", q.Ineligible, noBranch.ID, KindBranchUnread)
	}
	if says := "cannot read the head of story/" + noBranch.ID; !strings.Contains(q.Ineligible[0].Reasons[0].Text, says) {
		t.Errorf("reason %q does not say %q", q.Ineligible[0].Reasons[0].Text, says)
	}
}

// acceptNeedsWhen is acceptNeeds with the acceptance's verify listing
// behavior and smoke and giving smoke when ["cli/**"] (ADR-0359 §1).
func acceptNeedsWhen(t *testing.T, repo *workitem.Repo) {
	t.Helper()
	acceptNeeds(t, repo, []string{"behavior", "smoke"})
	for i, tr := range repo.Workflow.Transitions {
		if tr.Takes(workitem.Story) && tr.HasEffect(workflow.EffectAccept) {
			repo.Workflow.Transitions[i].Verify.When = map[string][]string{"smoke": {"cli/**"}}
		}
	}
}

// ranBehavior stores story's last flai verify at commit, which ran the suite
// behavior alone, go-test passing, over the changed paths given, and scripts
// commit as its branch's head.
func ranBehavior(t *testing.T, repo *workitem.Repo, g scriptedGit, story, commit string, changed ...string) {
	t.Helper()
	if err := verify.SaveReport(repo, verify.Report{Story: story, Commit: commit, Passed: true, Suites: []string{"behavior"}, Paths: changed, Steps: []verify.Step{
		{Name: "go-test", Tier: true, State: verify.Passed},
	}}); err != nil {
		t.Fatal(err)
	}
	g.head(story, commit)
}

// ADR-0359 §2, §3: the queue's eligibility reads the acceptance's when. While
// it lists behavior and smoke and gives smoke when ["cli/**"], a story whose
// last flai verify ran behavior alone is eligible when neither its changed
// paths nor its claim match, the batch running smoke; one whose changed path
// matches, or whose claim does, is ineligible as verify_suites, naming smoke.
func TestTheQueuesEligibilityReadsTheAcceptancesWhen(t *testing.T) {
	repo := project(t, "")
	acceptNeedsWhen(t, repo)
	g := scriptedGit{}
	docs, _ := story(t, repo, "Docs only", []bool{true}, t0.Add(time.Hour))
	ranBehavior(t, repo, g, docs.ID, "aaaa", "docs/a.md")
	changed, _ := story(t, repo, "Changes cli", []bool{true}, t0.Add(2*time.Hour))
	ranBehavior(t, repo, g, changed.ID, "bbbb", "cli/x.go")
	claimed, _ := story(t, repo, "Claims cli", []bool{true}, t0.Add(3*time.Hour))
	data, err := os.ReadFile(claimed.Path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "\ntouches:") {
		t.Fatal("the fixture story already gives touches")
	}
	if err := os.WriteFile(claimed.Path, []byte(strings.Replace(string(data), "\ntype: story\n", "\ntype: story\ntouches: [cli/feature]\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	ranBehavior(t, repo, g, claimed.ID, "cccc", "docs/b.md")

	q := compute(t, g, repo)
	if got := ids(q.Eligible); !slices.Equal(got, []string{docs.ID}) {
		t.Errorf("eligible %v, want only %s", got, docs.ID)
	}
	want := verify.SuitesNotRunText(changed.ID, []string{"smoke"})
	var got []string
	for _, e := range q.Ineligible {
		got = append(got, e.Story)
		if k := kinds(e); !slices.Equal(k, []string{KindVerifySuites}) || e.Reasons[0].Text != verify.SuitesNotRunText(e.Story, []string{"smoke"}) {
			t.Errorf("%s: reasons %+v, want only %s in the words %q", e.Story, e.Reasons, KindVerifySuites, want)
		}
	}
	if !slices.Equal(got, []string{changed.ID, claimed.ID}) {
		t.Errorf("ineligible %v, want %s and %s", got, changed.ID, claimed.ID)
	}

	acceptNeeds(t, repo, []string{"behavior", "smoke"})
	if q := compute(t, g, repo); len(q.Eligible) != 0 {
		t.Errorf("with no when every story needs smoke: eligible %v", ids(q.Eligible))
	}
}

// laneBoard is the workflow package's fixture board, the baseline with
// ADR-0394's validating lane after review; suitesBoard is flai cmd's
// S-0815 board, whose integration state after review has no limit, so no
// lane.
var (
	laneBoard   = filepath.Join("..", "workflow", "testdata", "validating-board.md")
	suitesBoard = filepath.Join("..", "..", "cmd", "testdata", "e2e-suites-board.md")
)

// runBoard has repo run the workflow file at path in place of the baseline.
func runBoard(t *testing.T, repo *workitem.Repo, path string) *workitem.Repo {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	w, p := workflow.Parse("design/workflows/board.md", string(data))
	if p != nil {
		t.Fatalf("%s does not parse: %s", path, p)
	}
	repo.Workflow = &w
	return repo
}

// moveTo moves it to state at at, as alex, with a reason, which a move back
// to review needs, failing the test on an error.
func moveTo(t *testing.T, repo *workitem.Repo, it *workitem.Item, state string, at time.Time) {
	t.Helper()
	if _, err := repo.Transition(it, state, "alex", "moved by the test", at); err != nil {
		t.Fatal(err)
	}
}

// ADR-0394 §3, §5: under the validating lane the queue names the lane and
// why it builds no batch, takes the stories waiting for their approval in
// review, by their last entry there, and leaves out a story in the lane,
// eligible or not; it has no window, though a story is approved, eligible,
// and the coalesce has not ended.
func TestUnderTheLaneTheQueueTakesTheStoriesInReviewAndBuildsNoBatch(t *testing.T) {
	repo := runBoard(t, project(t, ""), laneBoard)
	g := scriptedGit{}
	g.script("main", "rev-parse", "--abbrev-ref", "HEAD")
	g.script("m1", "rev-parse", "--verify", "--quiet", "refs/heads/main^{commit}")
	returned, _ := story(t, repo, "Returned", []bool{true}, t0.Add(time.Hour))
	moveTo(t, repo, returned, "validating", t0.Add(2*time.Hour))
	moveTo(t, repo, returned, workitem.Review, t0.Add(5*time.Hour))
	waiting, _ := story(t, repo, "Waiting", []bool{true}, t0.Add(3*time.Hour))
	inLane, _ := story(t, repo, "Validating", []bool{true}, t0.Add(30*time.Minute))
	moveTo(t, repo, inLane, "validating", t0.Add(4*time.Hour))
	for _, s := range []*workitem.Item{returned, waiting, inLane} {
		passed(t, repo, g, s.ID, "c0ffee"+s.ID)
	}
	writeState(t, repo.CacheDir(), `{"enqueued": [{"story": "`+waiting.ID+`", "by": "alex", "at": "2026-10-19T08:00:00Z"}]}`)

	q, err := ComputeAt(g, repo, time.Date(2026, 10, 19, 8, 1, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ids(q.Eligible), []string{waiting.ID, returned.ID}; !slices.Equal(got, want) {
		t.Errorf("eligible %v, want %v: %s in the lane is not the queue's", got, want, inLane.ID)
	}
	if len(q.Ineligible) != 0 {
		t.Errorf("ineligible %+v, want none", q.Ineligible)
	}
	if got := q.Eligible[1].EnteredReview; !got.Equal(t0.Add(5 * time.Hour)) {
		t.Errorf("%s entered review at %s, want its last entry there, %s", returned.ID, got, t0.Add(5*time.Hour))
	}
	if q.Lane != "validating" || q.Off {
		t.Errorf("lane %q, off %v; want validating, and the queue on", q.Lane, q.Off)
	}
	for _, says := range []string{"validating lane validating", "from review", "builds no batch", "merge_queue.batch_max", "flai queue add", "ADR-0394"} {
		if !strings.Contains(q.NoBatch, says) {
			t.Errorf("no batch %q does not say %q", q.NoBatch, says)
		}
	}
	if q.Window != nil {
		t.Errorf("window %+v, want none: the lane builds no batch", q.Window)
	}
	// B100: the approvals no_batch names come with it, one per story not
	// approved yet.
	var unapproved []actions.Action
	for _, e := range q.Eligible {
		if !e.Enqueued {
			unapproved = append(unapproved, actions.Enqueue(e.Story))
		}
	}
	if len(unapproved) == 0 || !reflect.DeepEqual(q.NoBatchActions, unapproved) {
		t.Errorf("no batch actions %+v, want %+v", q.NoBatchActions, unapproved)
	}
	data, err := json.Marshal(q)
	if err != nil || !strings.Contains(string(data), `"lane":"validating","no_batch":"the workflow has the validating lane validating`) || !strings.Contains(string(data), `"no_batch_actions":[{"method":"queue.add"`) {
		t.Errorf("as JSON: %v\n%s", err, data)
	}
}

// ADR-0394 §10: on the baseline and on S-0815's board, whose integration
// state has no limit, the queue names no lane, takes the stories the
// acceptance leaves from, and keeps its window.
func TestWithNoLaneTheQueueNamesNoneAndTakesTheStoriesTheAcceptanceLeavesFrom(t *testing.T) {
	repo := runBoard(t, project(t, ""), suitesBoard)
	g := scriptedGit{}
	g.script("main", "rev-parse", "--abbrev-ref", "HEAD")
	g.script("m1", "rev-parse", "--verify", "--quiet", "refs/heads/main^{commit}")
	inReview, _ := story(t, repo, "Review", []bool{true}, t0.Add(time.Hour))
	integrating, _ := story(t, repo, "Integration", []bool{true}, t0.Add(time.Hour))
	moveTo(t, repo, integrating, "integration", t0.Add(2*time.Hour))
	for _, s := range []*workitem.Item{inReview, integrating} {
		passed(t, repo, g, s.ID, "c0ffee"+s.ID)
	}
	writeState(t, repo.CacheDir(), `{"enqueued": [{"story": "`+integrating.ID+`", "by": "alex", "at": "2026-10-19T08:00:00Z"}]}`)
	q, err := ComputeAt(g, repo, time.Date(2026, 10, 19, 8, 1, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(q.Eligible); !slices.Equal(got, []string{integrating.ID}) || len(q.Ineligible) != 0 {
		t.Errorf("eligible %v, ineligible %v; want only %s, in integration", got, ids(q.Ineligible), integrating.ID)
	}
	if q.Lane != "" || q.NoBatch != "" || q.Window == nil {
		t.Errorf("lane %q, no batch %q, window %+v; want no lane and a window", q.Lane, q.NoBatch, q.Window)
	}
	data, err := json.Marshal(q)
	if err != nil || strings.Contains(string(data), `"lane"`) || strings.Contains(string(data), `"no_batch"`) {
		t.Errorf("as JSON: %v; want neither lane nor no_batch\n%s", err, data)
	}
}

// ADR-0394 §9: the approvals are the approved stories the queue lists, first
// approved first, then by entry into review, then by ID, whatever order the
// state holds them in. One approved but not eligible keeps its place with
// its reasons; one in review not approved, and one approved and in the lane
// already, are not among them.
func TestTheApprovalsAreInTheOrderTheyWereApproved(t *testing.T) {
	repo := runBoard(t, project(t, ""), laneBoard)
	g := scriptedGit{}
	early, _ := story(t, repo, "Approved late", []bool{true}, t0.Add(time.Hour))
	unverified, _ := story(t, repo, "Approved first", []bool{true}, t0.Add(2*time.Hour))
	tiedA, _ := story(t, repo, "Tied a", []bool{true}, t0.Add(3*time.Hour))
	tiedB, _ := story(t, repo, "Tied b", []bool{true}, t0.Add(3*time.Hour))
	tiedEarlier, _ := story(t, repo, "Tied, in review earlier", []bool{true}, t0.Add(90*time.Minute))
	unapproved, _ := story(t, repo, "Not approved", []bool{true}, t0.Add(time.Hour))
	inLane, _ := story(t, repo, "In the lane", []bool{true}, t0.Add(time.Hour))
	moveTo(t, repo, inLane, "validating", t0.Add(4*time.Hour))
	for _, s := range []*workitem.Item{early, tiedA, tiedB, tiedEarlier, unapproved, inLane} {
		passed(t, repo, g, s.ID, "c0ffee"+s.ID)
	}
	at := func(hm string) string { return "2026-10-19T" + hm + ":00Z" }
	var enq []string
	for _, e := range []struct{ story, by, at string }{
		{tiedB.ID, "orchestrator", at("09:00")},
		{early.ID, "alex", at("09:30")},
		{inLane.ID, "alex", at("06:00")},
		{tiedA.ID, "alex", at("09:00")},
		{unverified.ID, "alex", at("07:00")},
		{tiedEarlier.ID, "alex", at("09:00")},
	} {
		enq = append(enq, `{"story": "`+e.story+`", "by": "`+e.by+`", "at": "`+e.at+`"}`)
	}
	writeState(t, repo.CacheDir(), `{"enqueued": [`+strings.Join(enq, ", ")+`]}`)

	approvals := compute(t, g, repo).Approvals()
	var got []string
	for _, a := range approvals {
		got = append(got, a.Story)
	}
	if want := []string{unverified.ID, tiedEarlier.ID, tiedA.ID, tiedB.ID, early.ID}; !slices.Equal(got, want) {
		t.Fatalf("approvals %v, want %v", got, want)
	}
	first := approvals[0]
	if k := kinds(first.Entry); !slices.Equal(k, []string{KindVerifyMissing}) || !first.Enqueued {
		t.Errorf("%s: reasons %v, enqueued %v; want it approved and held by %s", first.Story, k, first.Enqueued, KindVerifyMissing)
	}
	if a := approvals[3]; a.Approved.By != "orchestrator" || !a.Approved.At.Equal(time.Date(2026, 10, 19, 9, 0, 0, 0, time.UTC)) || len(a.Reasons) != 0 || a.Head != "c0ffee"+tiedB.ID {
		t.Errorf("%s: %+v, want it eligible at its head, approved by the orchestrator at 09:00", tiedB.ID, a)
	}
	if got := (Queue{}).Approvals(); len(got) != 0 {
		t.Errorf("an empty queue's approvals %+v, want none", got)
	}
}

// ADR-0394 §1: under the lane a story's namespace is deployed on its entry
// into the lane, after its approval, so the kluster gate holds no story in
// review out of the queue, though the host action is on and it was never
// deployed; with no lane, it does, as before.
func TestUnderTheLaneTheKlusterGateHoldsNoStoryInReview(t *testing.T) {
	repo := runBoard(t, project(t, ""), laneBoard)
	repo.Manifest.Kluster = &manifest.Kluster{Config: "kluster.yaml"}
	g := scriptedGit{}
	s, _ := story(t, repo, "Never deployed", []bool{true}, t0.Add(time.Hour))
	passed(t, repo, g, s.ID, "aaaa")
	on := Actions{Kluster: true, Checks: true}
	q, err := ComputeWith(g, repo, t0.Add(2*time.Hour), on)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ids(q.Eligible), []string{s.ID}) || len(q.Ineligible) != 0 {
		t.Errorf("under the lane: eligible %v, ineligible %+v; want %s eligible", ids(q.Eligible), q.Ineligible, s.ID)
	}
	repo.Workflow = nil
	q, err = ComputeWith(g, repo, t0.Add(2*time.Hour), on)
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Ineligible) != 1 || !slices.Equal(kinds(q.Ineligible[0]), []string{KindKluster}) {
		t.Errorf("on the baseline: ineligible %+v, want %s held by %s", q.Ineligible, s.ID, KindKluster)
	}
}

// staysInReviewReason is e's reason of kind KindRebaseUnsettled, or nil.
func staysInReviewReason(e Entry) *Reason {
	for i, r := range e.Reasons {
		if r.Kind == KindRebaseUnsettled {
			return &e.Reasons[i]
		}
	}
	return nil
}

// staysInReviewEntry is story's entry in q, eligible or not.
func staysInReviewEntry(t *testing.T, q Queue, story string) Entry {
	t.Helper()
	for _, e := range slices.Concat(q.Eligible, q.Ineligible) {
		if e.Story == story {
			return e
		}
	}
	t.Fatalf("%s is not in the queue: %+v", story, q)
	return Entry{}
}

// staysInReviewRequest writes story's request of kind in repo's jobs folder,
// with suffix, closeout.RequestSuffix or HeldSuffix, and answers its path.
func staysInReviewRequest(t *testing.T, repo *workitem.Repo, story, kind, suffix string) string {
	t.Helper()
	dir := closeout.Dir(repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(closeout.Request{Story: story, Kind: kind, By: "flai", At: t0})
	if err != nil {
		t.Fatal(err)
	}
	path := closeout.File(dir, story, suffix)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// ADR-0401 §3, S-1029 criterion 3: a story whose last flai verify passed at
// its head is held as rebase_unsettled while a rebase waits unfinished in its
// worktree, a linked worktree whose .git file names its git directory, saying
// so; once the rebase is continued its head has moved, and the verify that
// passed before it no longer holds at the head, so the story is held as
// verify_stale until a close-out passes there, not as rebase_unsettled. A
// rebase and resolve asked for, held until flai serve restarts, or running
// holds it as rebase_unsettled too, each naming which; a close-out asked for
// or ended jobs do not. With none of them and a pass at the head it is
// eligible.
func TestAStoryWhoseRebaseIsUnsettledIsHeldAsRebaseUnsettled(t *testing.T) {
	repo := project(t, "")
	g := scriptedGit{}
	s, _ := story(t, repo, "Rebased", []bool{true}, t0.Add(time.Hour))
	passed(t, repo, g, s.ID, "aaaa")
	if q := compute(t, g, repo); !slices.Equal(ids(q.Eligible), []string{s.ID}) {
		t.Fatalf("eligible %v, want %s before its rebase", ids(q.Eligible), s.ID)
	}

	worktree := repo.WorktreePath(s.ID)
	gitDir := filepath.Join(repo.Root, ".git", "worktrees", s.ID)
	for _, dir := range []string{worktree, filepath.Join(gitDir, "rebase-merge")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte("gitdir: "+gitDir+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := staysInReviewEntry(t, compute(t, g, repo), s.ID)
	r := staysInReviewReason(e)
	if r == nil || r.Unsettled != UnsettledRebaseWaits || !strings.Contains(r.Text, "a rebase of story/"+s.ID+" waits unfinished in "+worktree) || len(e.Reasons) != 1 {
		t.Fatalf("while the rebase waits: %+v, want only rebase_unsettled, its rebase waiting", e.Reasons)
	}

	// the rebase is continued: the head moved, and no close-out passed there
	if err := os.RemoveAll(filepath.Join(gitDir, "rebase-merge")); err != nil {
		t.Fatal(err)
	}
	g.head(s.ID, "bbbb")
	if e := staysInReviewEntry(t, compute(t, g, repo), s.ID); !slices.Equal(kinds(e), []string{KindVerifyStale}) {
		t.Errorf("once the rebase is continued: %v, want verify_stale until a close-out passes at the head", kinds(e))
	}

	for _, c := range []struct {
		suffix, unsettled, says string
	}{
		{closeout.RequestSuffix, UnsettledResolveAsked, "a rebase and resolve of " + s.ID + " is asked for"},
		{closeout.HeldSuffix, UnsettledResolveAsked, "a rebase and resolve of " + s.ID + " is asked for"},
	} {
		path := staysInReviewRequest(t, repo, s.ID, closeout.KindResolve, c.suffix)
		r := staysInReviewReason(staysInReviewEntry(t, compute(t, g, repo), s.ID))
		if r == nil || r.Unsettled != c.unsettled || !strings.Contains(r.Text, c.says) {
			t.Errorf("with a request %s: %+v, want rebase_unsettled %s", c.suffix, r, c.unsettled)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	path := staysInReviewRequest(t, repo, s.ID, "", closeout.RequestSuffix)
	if r := staysInReviewReason(staysInReviewEntry(t, compute(t, g, repo), s.ID)); r != nil {
		t.Errorf("a close-out asked for holds the story as rebase_unsettled: %+v", r)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	dir := closeout.Dir(repo.CacheDir())
	job := closeout.Job{ID: s.ID + "-1", Story: s.ID, Kind: closeout.KindResolve, By: "flai", Started: t0, Head: "aaaa"}
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	r = staysInReviewReason(staysInReviewEntry(t, compute(t, g, repo), s.ID))
	if r == nil || r.Unsettled != UnsettledResolveRunning || !strings.Contains(r.Text, "rebase and resolve job "+job.ID+" of "+s.ID+" runs") {
		t.Errorf("while its rebase and resolve runs: %+v, want rebase_unsettled, its job running", r)
	}
	code := 0
	job.Ended, job.ExitCode = t0.Add(time.Minute), &code
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	passed(t, repo, g, s.ID, "bbbb")
	if q := compute(t, g, repo); !slices.Equal(ids(q.Eligible), []string{s.ID}) {
		t.Errorf("once its close-out passed at the head: eligible %v, ineligible %+v; want %s eligible", ids(q.Eligible), q.Ineligible, s.ID)
	}
}

// B100: with the validating lane, the approvals NoBatchInLane names are the
// enqueue of each eligible story not approved yet; without it, none.
func TestNoBatchInLaneOffersTheApprovalOfEachEligibleStory(t *testing.T) {
	q := Queue{Lane: "validating", Eligible: []Entry{{Story: "S-0001"}, {Story: "S-0002", Enqueued: true}, {Story: "S-0003"}}}
	want := []actions.Action{actions.Enqueue("S-0001"), actions.Enqueue("S-0003")}
	if got := NoBatchActions(q); !reflect.DeepEqual(got, want) {
		t.Errorf("actions %+v, want %+v", got, want)
	}
	q.Lane = ""
	if got := NoBatchActions(q); len(got) != 0 {
		t.Errorf("without the lane: actions %+v, want none", got)
	}
	if text := NoBatchInLane(workflow.Lane{State: "validating", Approve: "review"}); !strings.Contains(text, "approve a story in review with flai queue add") {
		t.Errorf("the words %q no longer name flai queue add", text)
	}
}

// S-1046 criterion 2, ADR-0402: the dirty_main reason names the files the
// story's change would overwrite, keeps the command for a reader in a shell
// beside words that name none, and carries Set the changes aside of exactly
// those files for the story.
func TestTheDirtyMainReasonCarriesSetTheChangesAsideWithItsPaths(t *testing.T) {
	repo := &workitem.Repo{MainRoot: t.TempDir()}
	g := scriptedGit{}
	g.script("b.md\na.txt\nother.go", "-c", "core.quotePath=false", "diff", "--name-only", "--no-renames", "c0ffee...aaaa")
	d := dirt{files: []string{"a.txt", "b.md", "untouched.go"}, main: "c0ffee"}
	r := d.holds(g, repo, "S-0001", "aaaa")
	paths := []string{"a.txt", "b.md"}
	if r == nil || r.Kind != KindDirtyMain || !slices.Equal(r.Paths, paths) || r.Command != "git stash push -- a.txt b.md" || r.Text != HeldBackText("S-0001", paths) {
		t.Fatalf("reason %+v, want dirty_main on %v with its command", r, paths)
	}
	if strings.Contains(r.Text, "git ") {
		t.Errorf("the reason's words name a command for the operator to type: %s", r.Text)
	}
	if len(r.Actions) != 1 {
		t.Fatalf("the reason carries %+v, want Set the changes aside alone", r.Actions)
	}
	a := r.Actions[0]
	if a.Method != "main.stash" || !reflect.DeepEqual(a.Params["paths"], []any{"a.txt", "b.md"}) || a.Params["hold"] != actions.HoldDirtyMain || a.Params["story"] != "S-0001" ||
		a.Label != "Set the changes aside" || a.Follow.Kind != actions.FollowRun || a.Confirm == "" {
		t.Errorf("the action is %+v, want main.stash of a.txt and b.md for S-0001's dirty_main hold, labelled Set the changes aside", a)
	}
	if got := ActionsOf([]Reason{*r}); !reflect.DeepEqual(got, r.Actions) {
		t.Errorf("ActionsOf = %+v, want the reason's own", got)
	}
}
