package overrule

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/decide"
	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const (
	agent     = "agent-S-0001"
	manifestY = "version: 1\nname: t\nkey: t\nowner: alex\nlayout:\n  design: design\n  docs: docs\n  wip: wip\norchestration:\n  permissions:\n    accept_reviews: true\n"
	document  = "design/system/plan.md"
	held      = ".mcp.json"
)

// boardY is a board with the validating lane.
const boardY = `---
title: Board
updated: 2026-12-29
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: validate, kind: waiting, limit: true}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: in-progress, effects: [pull]}
  - {from: in-progress, to: review}
  - {from: review, to: validate, types: [epic, story]}
  - {from: validate, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: review, to: done, types: [task]}
  - {from: in-progress, to: done, types: [task]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given]}
  - {from: validate, to: in-progress, effects: [send-back], rules: [reason-given]}
  - {from: validate, to: review, types: [epic, story], rules: [reason-given]}
  - {from: in-progress, to: ready}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: [review, validate], to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen]}
---
`

// lab is a project linted as this one is, with an epic, its story S-0001, and
// that story's task.
type lab struct {
	t                 *testing.T
	repo              *workitem.Repo
	run               execx.Runner
	at                time.Time
	epic, story, task string
}

// newLab is a project in no git repository.
func newLab(t *testing.T) *lab {
	t.Helper()
	root := t.TempDir()
	lint, err := os.ReadFile("../mdlint/testdata/cases/.markdownlint.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for rel, text := range map[string]string{
		"system-flow.yaml": manifestY, ".gitignore": ".flai-cache/\n", ".markdownlint.yaml": string(lint), "app.go": "package app\n",
		document:                    "---\ntitle: Plan\nupdated: 2027-01-01\nstatus: active\ntopics: [threads]\n---\n\n# Plan\n\nIt is planned.\n",
		"design/workflows/board.md": boardY, "design/workflows/roles/.keep": "", "wip/kanban/epics/.keep": "", "wip/kanban/stories/.keep": "", "wip/kanban/tasks/.keep": "", "wip/agents/.keep": "",
	} {
		put(t, root, rel, text)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	l := &lab{t: t, repo: repo, run: execx.System{}, at: time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC)}
	body := "## Goal\n\nIt is there.\n\n## Acceptance criteria\n- [x] it is built\n- [ ] it runs on the host\n- [ ] it is seen by hand\n\n## Tasks\n\n## Notes\n"
	l.epic = l.create(workitem.NewOptions{Type: workitem.Epic, Title: "All of it", Tags: []string{"template"}, Topics: []string{"roles"}})
	l.story = l.create(workitem.NewOptions{Type: workitem.Story, Title: "Build it", Parent: l.epic, Tags: []string{"cli"}, Topics: []string{"threads"}, Body: body})
	l.task = l.create(workitem.NewOptions{Type: workitem.Task, Title: "Start", Parent: l.story})
	return l
}

// newGitLab is the project in a git repository, with a branch and a worktree
// for the story. It needs real git, so it skips in the short run.
func newGitLab(t *testing.T) *lab {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	gittest.Identity(t, "t", "t@t")
	l := newLab(t)
	l.git(l.repo.Root, "init", "-q", "-b", "main")
	l.git(l.repo.Root, "add", "-A")
	l.git(l.repo.Root, "commit", "-q", "-m", "chore: all")
	l.git(l.repo.Root, "worktree", "add", "-q", "-b", storygit.Branch(l.story), l.repo.WorktreePath(l.story))
	return l
}

func put(t *testing.T, root, rel, text string) {
	t.Helper()
	at := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(at, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (l *lab) git(dir string, args ...string) string {
	l.t.Helper()
	out, err := (execx.System{}).Run(dir, "git", args...)
	if err != nil {
		l.t.Fatal(err)
	}
	return out
}

// commit commits text as the file rel in the checkout dir, written at at, and
// answers its hash.
func (l *lab) commit(dir, rel, text, message string, at time.Time) string {
	l.t.Helper()
	put(l.t, dir, rel, text)
	l.git(dir, "add", "--", rel)
	l.git(dir, "commit", "-q", "-m", message, "--date", at.Format(time.RFC3339), "--", rel)
	return l.git(dir, "rev-parse", "HEAD")
}

func (l *lab) next() time.Time {
	l.at = l.at.Add(time.Minute)
	return l.at
}

func (l *lab) create(opt workitem.NewOptions) string {
	l.t.Helper()
	opt.Owner, opt.Now = "alex", l.next()
	it, err := l.repo.Create(opt)
	if err != nil {
		l.t.Fatal(err)
	}
	return it.ID
}

func (l *lab) item(id string) *workitem.Item {
	l.t.Helper()
	it, err := l.repo.Get(id)
	if err != nil {
		l.t.Fatal(err)
	}
	return it
}

// move takes the item along the board to the state to, as its moves would: a
// story opens its narrative on the way, and starts its epic.
func (l *lab) move(id, to string) {
	l.t.Helper()
	it := l.item(id)
	path := []string{"backlog", "ready", "in-progress", "review", "validate", "done"}
	if it.Type == workitem.Task {
		path = []string{"backlog", "ready", "in-progress", "done"}
	}
	steps := []string{to}
	if to != "cancelled" {
		steps = path[slices.Index(path, it.Status)+1 : slices.Index(path, to)+1]
	}
	for _, step := range steps {
		at := l.next()
		it.Status, it.Updated = step, at.Format(workitem.TimeFormat)
		it.Transitions = append(it.Transitions, workitem.Transition{To: step, At: it.Updated, By: "alex"})
		if step == "in-progress" && it.Type == workitem.Story {
			if _, err := l.repo.OpenStream(it, workitem.StreamOptions{Agent: agent, Now: at}); err != nil {
				l.t.Fatal(err)
			}
		}
	}
	if err := l.repo.Save(it); err != nil {
		l.t.Fatal(err)
	}
	if it.Type == workitem.Story && len(steps) > 1 && l.item(l.epic).Status == "backlog" {
		l.move(l.epic, "in-progress")
	}
}

func (l *lab) archive(ids ...string) {
	l.t.Helper()
	items, err := l.repo.List(false)
	if err != nil {
		l.t.Fatal(err)
	}
	plan, err := l.repo.PlanArchive(items, ids)
	if err != nil {
		l.t.Fatal(err)
	}
	if err := l.repo.Archive(plan); err != nil {
		l.t.Fatal(err)
	}
}

// ask opens a thread of the story's agent.
func (l *lab) ask(opt threads.NewOptions) string {
	l.t.Helper()
	if opt.Title == "" {
		opt.Title, opt.Text = "Which library?", "We need one."
	}
	opt.Author, opt.Now = agent, l.next()
	th, err := threads.New(l.repo, opt)
	if err != nil {
		l.t.Fatal(err)
	}
	return th.ID
}

// prompt opens the thread by which the story's agent asks to write a file.
func (l *lab) prompt(path string) string {
	l.t.Helper()
	return l.ask(threads.NewOptions{Title: "Allow Write " + path + "?", On: l.story, Text: agent + " asks to Write `" + path + "` in " + l.story + "'s worktree. The path is protected.\n\nReply `allow` to let it write."})
}

// decide writes a decision of the delegate's and answers its time.
func (l *lab) decide(id string, form decide.Form, opt threads.DecideOptions) string {
	l.t.Helper()
	at := l.next()
	if _, err := decide.Decide(l.run, l.repo, id, form, opt, at); err != nil {
		l.t.Fatal(err)
	}
	return at.Format(workitem.TimeFormat)
}

func (l *lab) resolve(id, by string) {
	l.t.Helper()
	if _, err := threads.Resolve(l.repo, id, by, "", l.next()); err != nil {
		l.t.Fatal(err)
	}
}

func choice() threads.DecideOptions {
	return threads.DecideOptions{Answer: "Use the first.", Verdict: "The first library.", Classes: []string{"design"}, Reason: "It fits."}
}

func form() threads.DecideOptions {
	return threads.DecideOptions{Verdict: "It may.", Reason: "Only the host shows it."}
}

func not() Options { return Options{By: "alex", Answer: "No, the second."} }

// decided is a thread on on, decided and resolved by the agent that asked.
func (l *lab) decided(on string) string {
	l.t.Helper()
	id := l.ask(threads.NewOptions{On: on})
	l.decide(id, decide.Form{}, choice())
	l.resolve(id, agent)
	return id
}

// files is every file of the project but its cache and git's own.
func (l *lab) files() map[string]string {
	l.t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(l.repo.Root, func(path string, d os.DirEntry, err error) error {
		if err == nil && d.IsDir() && (d.Name() == ".git" || d.Name() == ".flai-cache") {
			return filepath.SkipDir
		}
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		out[l.repo.RelToMain(path)] = string(data)
		return err
	})
	if err != nil {
		l.t.Fatal(err)
	}
	return out
}

func (l *lab) same(name string, was map[string]string) {
	l.t.Helper()
	is := l.files()
	for rel, text := range is {
		if was[rel] != text {
			l.t.Errorf("%s: %s is now\n%s", name, rel, text)
		}
	}
	for rel := range was {
		if _, there := is[rel]; !there {
			l.t.Errorf("%s: %s is gone", name, rel)
		}
	}
}

// drafts are the draft stories there are.
func (l *lab) drafts() []*workitem.Item {
	l.t.Helper()
	items, err := l.repo.List(true)
	if err != nil {
		l.t.Fatal(err)
	}
	return slices.DeleteFunc(items, func(it *workitem.Item) bool { return it.Type != workitem.Story || !it.Draft })
}

func (l *lab) preferences() []preferences.Entry {
	l.t.Helper()
	rec, err := preferences.Read(l.repo)
	if err != nil || len(rec.Problems) > 0 {
		l.t.Fatal(err, rec.Problems)
	}
	return rec.Entries
}

func (l *lab) findings() map[string]bool {
	l.t.Helper()
	res, err := check.Run(l.repo, l.at)
	if err != nil {
		l.t.Fatal(err)
	}
	out := map[string]bool{}
	for _, f := range res.Findings {
		out[f.Rule+" "+f.Path+": "+f.Message] = true
	}
	return out
}

func (l *lab) thread(id string) *threads.Thread {
	l.t.Helper()
	th, err := threads.Get(l.repo, id)
	if err != nil {
		l.t.Fatal(err)
	}
	return th
}

// overrule overrules the decision, and finds that what was done is what Check
// said, that flai check finds nothing new, and that the same call does nothing
// more.
func (l *lab) overrule(id string, opt Options) *Result {
	l.t.Helper()
	at, was, findings := l.next(), l.files(), l.findings()
	would, err := Check(l.run, l.repo, id, opt, at)
	if err != nil {
		l.t.Fatal(err)
	}
	l.same("the check", was)
	res, err := Overrule(l.run, l.repo, id, opt, at)
	if err != nil {
		var refused *docedit.RefusedError
		if errors.As(err, &refused) {
			l.t.Logf("the check finds %+v", refused.Findings)
		}
		l.t.Fatal(err)
	}
	if !reflect.DeepEqual(res.Did, would) {
		l.t.Errorf("it did\n%+v\nand the check said\n%+v", res.Did, would)
	}
	l.done(id, res)
	for f := range l.findings() {
		if !findings[f] {
			l.t.Errorf("flai check finds now: %s", f)
		}
	}
	is := l.files()
	if _, err := Overrule(l.run, l.repo, id, opt, l.next()); err == nil || !strings.Contains(err.Error(), "already") {
		l.t.Errorf("the same call again: %v", err)
	}
	l.same("the same call again", is)
	return res
}

// done finds in the files what the result says was done.
func (l *lab) done(id string, res *Result) {
	l.t.Helper()
	th, did := l.thread(id), res.Did
	ds := th.Decisions()
	by := ds[len(ds)-1].OverruledBy
	if by == nil || by.Overrule.Of.At != did.Decision || th.Open() != did.Reopens || res.Status != th.Status || res.Thread == nil {
		l.t.Fatalf("the thread is %s, overruled by %+v, and the result is %+v", th.Status, by, res)
	}
	drafts := l.drafts()
	if (len(drafts) > 0) != (did.Drafts != "") || len(drafts) > 1 || (res.Draft != nil) != (did.Drafts != "") {
		l.t.Fatalf("the drafts are %+v, and the result is %+v", drafts, res)
	}
	if res.Draft != nil && (res.Draft.ID != drafts[0].ID || drafts[0].Nature != did.Drafts || drafts[0].Status != "backlog" || !strings.Contains(by.Text, res.Draft.ID)) {
		l.t.Errorf("the draft %+v is\n%s\nand the entry\n%s", res.Draft, drafts[0].Marshal(), by.Text)
	}
	if !reflect.DeepEqual(res.Removed, did.Waivers) {
		l.t.Errorf("the waivers taken back are %+v, want %+v", res.Removed, did.Waivers)
	}
	if prefs := l.preferences(); res.Preference == nil && (by.Overrule.Preference != "" || len(prefs) > 0) ||
		res.Preference != nil && (by.Overrule.Preference != res.Preference.ID || len(prefs) != 1 || prefs[0].ID != res.Preference.ID) {
		l.t.Errorf("the preferences are %+v, and the result is %+v", prefs, res.Preference)
	}
}

// says finds each of want among the lines.
func says(t *testing.T, lines []string, want ...string) {
	t.Helper()
	all := strings.Join(lines, "\n")
	for _, w := range want {
		if !strings.Contains(all, w) {
			t.Errorf("it says\n%s\nwant %q", all, w)
		}
	}
}

// byLab runs test in a project without git, and in one with it.
func byLab(t *testing.T, name string, test func(t *testing.T, l *lab)) {
	t.Run(name, func(t *testing.T) { test(t, newLab(t)) })
	t.Run(name+", in git", func(t *testing.T) { test(t, newGitLab(t)) })
}

// The first table of T-4924: each state of the item.
func TestWhatFollowsByTheStateOfTheItem(t *testing.T) {
	for _, c := range []struct {
		name, state string
		on          func(l *lab) string
		standing    threads.Standing
		starts      string
		back        bool
		drafts      string
	}{
		{"waiting", "backlog", nil, threads.OnOpenItem, "", false, ""},
		{"in progress", "in-progress", nil, threads.OnOpenItem, agent, false, ""},
		{"in review", "review", nil, threads.OnOpenItem, agent, true, ""},
		{"validating", "validate", nil, threads.OnOpenItem, agent, true, ""},
		{"done", "done", nil, threads.OnDoneItem, "", false, "remediation"},
		{"cancelled", "cancelled", nil, threads.OnCancelledItem, "", false, ""},
		{"a task of a story in review", "review", func(l *lab) string { return l.task }, threads.OnOpenItem, agent, true, ""},
		{"a task of a done story", "done", func(l *lab) string { return l.task }, threads.OnDoneItem, "", false, "remediation"},
		{"a document", "in-progress", func(*lab) string { return document }, threads.OnNoItem, "", false, "improvement"},
	} {
		byLab(t, c.name, func(t *testing.T, l *lab) {
			on := l.story
			if c.on != nil {
				on = c.on(l)
			}
			id := l.decided(on)
			l.move(l.task, "done")
			l.move(l.story, c.state)
			res := l.overrule(id, not())
			d := res.Did
			if d.Standing != c.standing || d.Starts != c.starts || d.SendsBack != c.back || d.Drafts != c.drafts || d.Reopens == c.standing.Finished() || len(d.CannotUndo) != 0 || res.Changed != "" {
				t.Errorf("it did %+v", d)
			}
			if on != document {
				if d.Item != on || d.Work != l.story || d.State != c.state {
					t.Errorf("the item is %s of %s in %s", d.Item, d.Work, d.State)
				}
				if c.standing.Finished() {
					says(t, d.Does, l.story+" is "+c.state, "stays resolved")
				}
			}
			if got := l.item(l.story).Status; got != c.state {
				t.Errorf("the overrule itself moved the story to %s", got)
			}
		})
	}
}

// A block written by hand holds the story's agent, and flai serve's own, for a
// thread that awaits the operator, does not.
func TestABlockByHandHoldsTheStartOfTheAgent(t *testing.T) {
	for _, c := range []struct {
		name, reason string
		held         bool
	}{
		{"by hand", "waits on a key", true},
		{"by flai serve", workitem.AwaitingOperatorReason("TH-0009"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := newLab(t)
			id := l.decided(l.story)
			l.move(l.story, "in-progress")
			it := l.item(l.story)
			it.Blocked = []workitem.Block{{From: l.next().Format(workitem.TimeFormat), Reason: c.reason}}
			if err := l.repo.Save(it); err != nil {
				t.Fatal(err)
			}
			d := l.overrule(id, not()).Did
			if d.Starts != agent {
				t.Errorf("it starts %q", d.Starts)
			}
			if c.held {
				says(t, d.Does, "only once you lift the block: flai unblock "+l.story)
			} else {
				says(t, d.Does, "flai serve starts "+agent+" again, unless it runs")
			}
		})
	}
}

func TestWhatFlaiServeDoesNotDo(t *testing.T) {
	l := newLab(t)
	id := l.decided(l.story)
	l.move(l.story, "review")
	it := l.item(l.story)
	it.Blocked = []workitem.Block{{From: l.next().Format(workitem.TimeFormat), Reason: "waits on a key"}}
	if err := l.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	d := l.overrule(id, not()).Did
	if d.SendsBack {
		t.Error("a blocked story is said to go back")
	}
	says(t, d.Does, "sends no blocked story back", "only once you lift the block: flai unblock "+l.story)

	l = newLab(t)
	id = l.decided(l.task)
	l.move(l.task, "cancelled")
	l.move(l.story, "in-progress")
	if d := l.overrule(id, not()).Did; d.Work != l.task || d.State != "cancelled" {
		t.Errorf("a cancelled task of an open story: %+v", d)
	}

	l = newLab(t)
	id = l.decided(l.epic)
	l.move(l.epic, "review")
	if d := l.overrule(id, not()).Did; d.SendsBack || d.Work != l.epic || !d.Reopens {
		t.Errorf("an epic in review, which no agent works: %+v", d)
	}
}

// waived is a thread by which the delegate waived criteria ns of those it asks
// about, 2 and 3.
func (l *lab) waived(ns ...int) string {
	l.t.Helper()
	id := l.ask(threads.NewOptions{Title: "Waive them?", Text: "Only the host shows them.", On: l.story, AskWaiver: []int{2, 3}})
	l.decide(id, decide.Form{Waive: ns}, form())
	return id
}

// edit replaces a text of the story's file.
func (l *lab) edit(was, is string) {
	l.t.Helper()
	file := l.item(l.story).Path
	data, err := os.ReadFile(file)
	if err != nil {
		l.t.Fatal(err)
	}
	if !strings.Contains(string(data), was) {
		l.t.Fatalf("the story lacks %q:\n%s", was, data)
	}
	put(l.t, filepath.Dir(file), filepath.Base(file), strings.ReplaceAll(string(data), was, is))
}

// left are the criteria that have a waiver still, by their words.
func (l *lab) left() []string {
	l.t.Helper()
	out := []string{}
	for _, w := range l.item(l.story).Waivers {
		out = append(out, w.Criterion)
	}
	return out
}

func TestAWaiverIsTakenBack(t *testing.T) {
	const host, hand = "it runs on the host", "it is seen by hand"
	byLab(t, "both", func(t *testing.T, l *lab) {
		id := l.waived(2, 3)
		l.move(l.story, "review")
		res := l.overrule(id, not())
		if want := []Waived{{N: 2, Criterion: host}, {N: 3, Criterion: hand}}; !reflect.DeepEqual(res.Removed, want) || len(l.left()) != 0 {
			t.Errorf("taken back %+v, left %v", res.Removed, l.left())
		}
		says(t, res.Did.Does, "criteria 2 and 3 of "+l.story)
	})
	for name, c := range map[string]struct {
		then func(l *lab)
		want []Waived
		left []string
		says string
	}{
		"one the operator gave stays": {func(l *lab) { l.edit("by: delegate", "by: alex") }, nil, []string{host}, "None of the waivers it gave is left"},
		"one of another thread stays": {func(l *lab) { l.edit("thread: TH-0001", "thread: TH-0009") }, nil, []string{host}, "None of the waivers"},
		"ticked since":                {func(l *lab) { l.edit("- [ ] "+host, "- [x] "+host) }, []Waived{{N: 2, Criterion: host, Ticked: true}}, []string{}, "criterion 2"},
		"reworded since":              {func(l *lab) { l.edit("- [ ] "+host, "- [ ] it runs on any host") }, nil, []string{host}, "None of the waivers"},
		"moved since":                 {func(l *lab) { l.edit("- [x] it is built\n", "") }, []Waived{{N: 1, Criterion: host}}, []string{}, "criterion 1"},
		"done since":                  {func(l *lab) { l.move(l.story, "done") }, nil, []string{host}, "stay as they are"},
		"cancelled since":             {func(l *lab) { l.move(l.story, "cancelled") }, nil, []string{host}, "Nothing else follows"},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLab(t)
			id := l.waived(2)
			c.then(l)
			res := l.overrule(id, not())
			if !reflect.DeepEqual(res.Removed, c.want) || !slices.Equal(l.left(), c.left) {
				t.Errorf("taken back %+v, left %v", res.Removed, l.left())
			}
			says(t, res.Did.Does, c.says)
		})
	}
}

// Two decisions of one thread waive different criteria. The newest is
// overruled, and the waiver of the first stays, unless the second waived it
// again in the same words.
func TestOnlyTheWaiversOfTheOverruledDecisionGo(t *testing.T) {
	for again, want := range map[int][]string{3: {"it runs on the host"}, 2: {}} {
		l := newLab(t)
		id := l.waived(2)
		if _, err := threads.Reply(l.repo, id, agent, "And the other?", l.next()); err != nil {
			t.Fatal(err)
		}
		waive := []int{3}
		if again == 2 {
			waive = []int{2, 3}
		}
		l.decide(id, decide.Form{Waive: waive}, form())
		if res := l.overrule(id, not()); len(res.Removed) != len(waive) || !slices.Equal(l.left(), want) {
			t.Errorf("waived %v: taken back %+v, left %v", waive, res.Removed, l.left())
		}
	}
}

// gitLog is a runner whose git log answers out, or fails with err.
type gitLog struct {
	execx.System
	out  string
	err  error
	asks *int
}

func (g gitLog) Run(dir, name string, args ...string) (string, error) {
	if args[0] == "log" {
		*g.asks++
		return g.out, g.err
	}
	return g.System.Run(dir, name, args...)
}

func TestAnAllowedWriteIsNamed(t *testing.T) {
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	for name, c := range map[string]struct {
		log      string
		err      error
		state    string
		hashes   []string
		says, on string
	}{
		"two commits":       {"\x01" + b + "\x022027-01-01T20:00:00+02:00\x02two\x00\n" + held + "\x00app.go\x00\x00\x01" + a + "\x022027-01-01T09:00:00Z\x02one\x00\n" + held + "\x00", nil, "in-progress", []string{b, a}, "newest first: `bbbbbbbbbb`, `aaaaaaaaaa`", "newest first"},
		"one before it":     {"\x01" + a + "\x022027-01-01T07:00:00Z\x02one\n\n" + held + "\x00", nil, "in-progress", nil, "the worktree may hold the change", "the worktree may hold"},
		"one of another":    {"\x01" + a + "\x022027-01-01T09:00:00Z\x02one\x00\napp.go\x00", nil, "in-progress", nil, "the worktree may hold the change", "No commit of S-0001"},
		"none, and done":    {"", nil, "done", nil, "No commit of S-0001 has changed the file since.", "No commit of S-0001"},
		"git is not read":   {"", errors.New("git broke"), "in-progress", nil, "cannot be read: look for the change yourself", "look for the change"},
		"git says nonsense": {"\x01nonsense", nil, "in-progress", nil, "cannot be read", "cannot be read"},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLab(t)
			asks := 0
			l.run = gitLog{out: c.log, err: c.err, asks: &asks}
			id := l.prompt(held)
			l.decide(id, decide.Form{Allow: true}, form())
			l.move(l.story, c.state)
			res := l.overrule(id, not())
			w := res.Did.Allowed
			if w == nil || w.Path != held || (w.Error != "") != strings.HasPrefix(name, "git") {
				t.Fatalf("the write is %+v", w)
			}
			var got []string
			for _, x := range w.Commits {
				got = append(got, x.Hash)
			}
			if !slices.Equal(got, c.hashes) {
				t.Errorf("the commits are %v", got)
			}
			says(t, res.Did.Does, held, c.says)
			es := l.thread(id).Entries()
			says(t, []string{es[len(es)-1].Text}, held, c.on)
			if c.state == "done" {
				draft := l.drafts()[0]
				says(t, []string{draft.Body}, held, c.says)
				if !slices.Equal(draft.Touches, []string{held}) {
					t.Errorf("the draft touches %v", draft.Touches)
				}
			}
		})
	}
	l := newLab(t)
	id := l.prompt(held)
	l.decide(id, decide.Form{Deny: true}, form())
	if w := l.overrule(id, not()).Did.Allowed; w != nil {
		t.Errorf("a write that was denied: %+v", w)
	}
	// a title flai shortened does not name the file for sure
	id = l.prompt("a  b.json")
	l.decide(id, decide.Form{Allow: true}, form())
	if w := l.would(id).Allowed; w.Path != "" || w.Error == "" {
		t.Errorf("a file the title does not name: %+v", w)
	}
}

// would is what an overrule of the thread's decision would do.
func (l *lab) would(id string) *Effects {
	l.t.Helper()
	items, err := l.repo.List(true)
	if err != nil {
		l.t.Fatal(err)
	}
	e, err := NewReader(l.run, l.repo, items).Would(l.thread(id), "")
	if err != nil {
		l.t.Fatal(err)
	}
	return e
}

// The commits of a branch, and of a story that landed, read from git itself.
func TestTheCommitsOfAnAllowedWrite(t *testing.T) {
	l := newGitLab(t)
	wt := l.repo.WorktreePath(l.story)
	l.commit(wt, held, "{}\n", "feat: ["+l.story+"] before", l.at)
	id := l.prompt(held)
	l.decide(id, decide.Form{Allow: true}, form())
	l.commit(wt, "a name.txt", "a\n", "feat: ["+l.story+"] another file", l.next())
	since := l.commit(wt, held, "{ }\n", "feat: no story is named", l.next())
	l.commit(l.repo.Root, held, "[]\n", "chore: on main", l.next())
	if w := l.would(id).Allowed; w.Error != "" || len(w.Commits) != 1 || w.Commits[0].Hash != since || w.Commits[0].Subject != "feat: no story is named" {
		t.Errorf("on the branch: %+v", w)
	}

	landed := l.commit(l.repo.Root, held, "[1]\n", "feat: ["+l.story+"] landed", l.next())
	l.move(l.task, "done")
	l.move(l.story, "done")
	l.archive(l.story)
	if w := l.would(id).Allowed; w.Error != "" || len(w.Commits) != 1 || w.Commits[0].Hash != landed {
		t.Errorf("on main: %+v", w)
	}
	res := l.overrule(id, not())
	draft := l.item(res.Draft.ID)
	says(t, []string{draft.Body}, landed[:10])
	if !slices.Equal(draft.Touches, []string{held}) || len(res.Did.Allowed.Commits) != 1 {
		t.Errorf("the draft touches %v, and it did %+v", draft.Touches, res.Did)
	}

	// a story that has no branch has no commits, and that is no error
	other := l.create(workitem.NewOptions{Type: workitem.Story, Title: "Another"})
	items, err := l.repo.List(true)
	if err != nil {
		t.Fatal(err)
	}
	asks := 0
	rd := NewReader(counted{asks: &asks}, l.repo, items)
	for range 2 {
		if got, err := rd.Commits(other); err != nil || len(got) != 0 {
			t.Errorf("with no branch: %+v %v", got, err)
		}
	}
	if asks != 1 {
		t.Errorf("git was asked %d times", asks)
	}
	if _, err := rd.Commits("S-0099"); err == nil {
		t.Error("the commits of no story are read")
	}
}

// counted is real git that counts what it is asked.
type counted struct {
	execx.System
	asks *int
}

func (c counted) Run(dir, name string, args ...string) (string, error) {
	*c.asks++
	return c.System.Run(dir, name, args...)
}

// An overruled agreement falls, and the orchestrator's acceptance has its
// blocker again.
func TestAnAgreementFalls(t *testing.T) {
	l := newGitLab(t)
	l.commit(l.repo.WorktreePath(l.story), held, "{}\n", "feat: ["+l.story+"] a server", l.next())
	l.move(l.story, "validate")
	th, err := agreement.Ask(l.run, l.repo, threads.NewOptions{Title: "May it land?", On: l.story, Author: "orchestrator", Text: "It adds a server.", Now: l.next()})
	if err != nil {
		t.Fatal(err)
	}
	head := l.git(l.repo.WorktreePath(l.story), "rev-parse", "HEAD")
	l.decide(th.ID, decide.Form{Accept: true, Commit: head}, form())
	blocked := func() bool {
		t.Helper()
		res, err := preview.AcceptWith(l.run, l.repo, l.item(l.story), "orchestrator", l.at, slog.New(slog.NewTextHandler(io.Discard, nil)),
			preview.AcceptOptions{Orchestrator: true, DelegateOn: func() (bool, error) { return true, nil }})
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(res.OrchestratorBlockers, func(b preview.Blocker) bool { return b.Code == preview.BlockProtectedPaths })
	}
	if blocked() {
		t.Fatal("the agreement does not stand")
	}
	res := l.overrule(th.ID, not())
	if res.Did.EndsAgreement != l.story || !blocked() {
		t.Errorf("it did %+v, and the protected path holds the story: %v", res.Did, blocked())
	}
	if s, err := agreement.Of(l.run, l.repo, l.story, head, true); err != nil || s.Stands() {
		t.Errorf("the agreement is %+v %v", s, err)
	}
	es := l.thread(th.ID).Entries()
	says(t, []string{es[len(es)-1].Text}, "No agreement to the acceptance of "+l.story)
}

func TestWhatFlaiCannotUndo(t *testing.T) {
	act := choice()
	act.Act, act.Classes = "Buy the\nlicence.", []string{"spend"}
	outside := choice()
	outside.Classes = []string{"design", "outside"}
	for name, c := range map[string]struct {
		opt    threads.DecideOptions
		then   func(l *lab, id string)
		cannot []string
		does   string
	}{
		"outside":               {outside, func(*lab, string) {}, []string{"outside the repository"}, ""},
		"an act that waits":     {act, func(*lab, string) {}, nil, "no longer waits"},
		"an act carried out":    {act, func(l *lab, id string) { l.resolve(id, "alex") }, []string{"where they carried it out: Buy the licence."}, ""},
		"an act on a done item": {act, func(l *lab, id string) { l.resolve(id, agent); l.move(l.story, "done") }, []string{"Buy the licence."}, ""},
	} {
		byLab(t, name, func(t *testing.T, l *lab) {
			id := l.ask(threads.NewOptions{On: l.story})
			l.decide(id, decide.Form{}, c.opt)
			c.then(l, id)
			d := l.overrule(id, not()).Did
			if len(d.CannotUndo) != len(c.cannot) {
				t.Errorf("it cannot undo %q", d.CannotUndo)
			}
			says(t, d.CannotUndo, c.cannot...)
			says(t, d.Does, c.does)
			es := l.thread(id).Entries()
			says(t, []string{es[len(es)-1].Text}, c.cannot...)
		})
	}
}

func TestThePreferenceOfAnOverrule(t *testing.T) {
	byLab(t, "with when it applies, on a cancelled item", func(t *testing.T, l *lab) {
		id := l.decided(l.story)
		l.move(l.story, "cancelled")
		opt := not()
		opt.Preference, opt.Applies = "Prefer the second", "there are two."
		res := l.overrule(id, opt)
		e := l.preferences()[0]
		if e.Rule != opt.Preference || e.Applies != opt.Applies || e.Kind != preferences.Stated || !slices.Equal(e.Threads, []string{id}) {
			t.Errorf("the preference is %+v", e)
		}
		if inGit := storygit.InWorkTree(l.run, l.repo.Root); res.Preference.Committed != inGit || res.Preference.CommitError != "" {
			t.Errorf("the preference is %+v, in git %v", res.Preference, inGit)
		}
	})
	l := newLab(t)
	id := l.ask(threads.NewOptions{On: l.story})
	opt := choice()
	opt.Classes = []string{"design", "protected_paths"}
	l.decide(id, decide.Form{}, opt)
	o := not()
	o.Preference = "Prefer the second."
	res := l.overrule(id, o)
	if want := `a decision of the class design and protected paths, as on "Which library?"`; res.Preference.Applies != want {
		t.Errorf("it applies to %q, want %q", res.Preference.Applies, want)
	}
	says(t, res.Did.Does, "kept as P-01")
}

// A refusal writes nothing, whatever would have been written before it.
func TestWhatIsRefused(t *testing.T) {
	secret := "ghp_" + strings.Repeat("a1B2", 9)
	with := func(f func(*Options)) func(*lab, string) Options {
		return func(*lab, string) Options { o := not(); f(&o); return o }
	}
	for name, c := range map[string]struct {
		opt  func(l *lab, id string) Options
		want string
	}{
		"two sentences":            {with(func(o *Options) { o.Preference = "Do this. Then that." }), "more than one sentence"},
		"a secret as a preference": {with(func(o *Options) { o.Preference = "Use " + secret }), "shape of"},
		"a secret as an answer":    {with(func(o *Options) { o.Answer = "Use " + secret }), "secret"},
		"when alone":               {with(func(o *Options) { o.Applies = "always" }), "no preference"},
		"no answer":                {with(func(o *Options) { o.Answer = " " }), "no answer"},
		"not the operator":         {with(func(o *Options) { o.By = agent }), "none of the operator's names"},
		"another decision":         {with(func(o *Options) { o.Decision = "2027-01-01T00:00:00Z" }), "no decision of the time given"},
		"a rule that is there": {func(l *lab, _ string) Options {
			if _, err := preferences.Add(l.repo, preferences.AddOptions{Rule: "Prefer the second", Applies: "always", Threads: []string{"TH-0009"}, Kind: preferences.Stated, Now: l.next()}); err != nil {
				l.t.Fatal(err)
			}
			o := not()
			o.Preference = "Prefer the second."
			return o
		}, "P-01 holds this rule already"},
		"a draft the check refuses": {func(l *lab, _ string) Options {
			// the next story takes the ID this file holds already
			put(l.t, l.repo.ItemDir(workitem.Story, false), "S-0002-odd.md", strings.ReplaceAll(l.item(l.story).Marshal(), l.story, "S-0003"))
			o := not()
			o.Preference = "Prefer the second"
			return o
		}, "flai check has"},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLab(t)
			id := l.decided(l.story)
			l.move(l.story, "done")
			opt := c.opt(l, id)
			was := l.files()
			res, err := Overrule(l.run, l.repo, id, opt, l.next())
			if err == nil || res != nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), secret) {
				t.Errorf("refused with %v, and answers %+v", err, res)
			}
			l.same("the refusal", was)
			if _, err := Check(l.run, l.repo, id, opt, l.at); (err == nil) != strings.HasPrefix(name, "a draft") {
				t.Errorf("the check says %v", err)
			}
		})
	}
	l := newLab(t)
	id := l.ask(threads.NewOptions{On: l.story})
	if _, err := NewReader(l.run, l.repo, nil).Would(l.thread(id), ""); err == nil {
		t.Error("a thread with no decision can be overruled")
	}
	at := l.decide(id, decide.Form{}, choice())
	rd := NewReader(l.run, l.repo, nil)
	if _, err := rd.Would(l.thread(id), at); err != nil {
		t.Error(err)
	}
	if _, err := rd.Would(l.thread(id), "2027-01-01T00:00:00Z"); err == nil {
		t.Error("another decision can be overruled")
	}
	l.overrule(id, not())
	if _, err := rd.Would(l.thread(id), ""); err == nil {
		t.Error("an overruled decision can be overruled")
	}
}

// Each write fails in turn. What was written before it is said, and the same
// call finishes the rest and writes nothing twice.
func TestTheSameCallFinishesAnOverrule(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root writes to any folder")
	}
	for name, c := range map[string]struct {
		state, folder string
		wrote         []string // nil when nothing is
	}{
		"the preference":                 {"in-progress", "design/system", nil},
		"the preference, with the draft": {"done", "design/system", nil},
		"the draft":                      {"done", "wip/kanban/stories", nil},
		"the thread":                     {"in-progress", "wip/threads", []string{"the preference P-01"}},
		"the thread, with the draft":     {"done", "wip/threads", []string{"the preference P-01", "the draft story S-0002"}},
		"the waivers":                    {"in-progress", "wip/kanban/stories", []string{"the preference P-01", "the entry on TH-0001"}},
	} {
		t.Run(name, func(t *testing.T) {
			l := newLab(t)
			id := l.waived(2)
			l.move(l.story, c.state)
			opt := not()
			opt.Preference = "Prefer the second"
			was := l.files()
			dir := filepath.Join(l.repo.Root, filepath.FromSlash(c.folder))
			if err := os.Chmod(dir, 0o555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
			res, err := Overrule(l.run, l.repo, id, opt, l.next())
			if err := os.Chmod(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			var stopped *StoppedError
			if err == nil || errors.As(err, &stopped) != (c.wrote != nil) || (res != nil) != (c.wrote != nil) {
				t.Fatalf("it ends with %v, and answers %+v", err, res)
			}
			if stopped == nil {
				l.same("the failed call", was)
			} else {
				if !slices.Equal(stopped.Written, c.wrote) {
					t.Errorf("it says it wrote %q", stopped.Written)
				}
				says(t, []string{err.Error()}, append(c.wrote, "make the same call again")...)
			}

			res, err = Overrule(l.run, l.repo, id, opt, l.next())
			if err != nil {
				t.Fatal(err)
			}
			if res.Resumed != (name == "the waivers") {
				t.Errorf("resumed %v", res.Resumed)
			}
			if res.Resumed {
				if len(l.left()) != 0 || len(res.Removed) != 1 || len(l.preferences()) != 1 || len(l.thread(id).Decisions()) != 1 {
					t.Errorf("left %v, and answers %+v", l.left(), res)
				}
				return
			}
			l.done(id, res)
			if found := stopped != nil; res.Preference.Found != found || res.Draft != nil && res.Draft.Found != found {
				t.Errorf("found: the preference %+v, the draft %+v", res.Preference, res.Draft)
			}
		})
	}
}

// onCommit is real git that does then before the first commit.
type onCommit struct {
	execx.System
	then *func()
}

func (o onCommit) Run(dir, name string, args ...string) (string, error) {
	if args[0] == "commit" && *o.then != nil {
		then := *o.then
		*o.then = nil
		then()
	}
	return o.System.Run(dir, name, args...)
}

// A story that is accepted between the card and the call is done to the call,
// and so is one accepted while the preference is written, or in the moment
// before the thread is.
func TestAStoryAcceptedMeanwhile(t *testing.T) {
	l := newLab(t)
	id := l.decided(l.story)
	l.move(l.story, "review")
	if d := l.would(id); !d.SendsBack {
		t.Errorf("before it is accepted: %+v", d)
	}
	l.move(l.story, "done")
	res := l.overrule(id, not())
	says(t, res.Did.Does, l.story+" is done")
	es := l.thread(id).Entries()
	says(t, []string{es[len(es)-1].Text}, l.story+" was done when this was written")

	l = newGitLab(t)
	id = l.decided(l.story)
	l.move(l.story, "review")
	accept := func() { l.move(l.story, "done") }
	l.run = onCommit{then: &accept}
	opt := not()
	opt.Preference = "Prefer the second"
	res, err := Overrule(l.run, l.repo, id, opt, l.next())
	if err != nil {
		t.Fatal(err)
	}
	l.done(id, res)
	if want := l.story + " was in review when the overrule began, and is done now."; res.Changed != want || res.Did.Drafts == "" {
		t.Errorf("it says %q, and did %+v", res.Changed, res.Did)
	}
	if log := l.git(l.repo.Root, "log", "--format=%s", "-2"); !strings.Contains(log, "create story") || !strings.Contains(log, "preference P-01") {
		t.Errorf("the commits are\n%s", log)
	}

	l = newLab(t)
	id = l.waived(2)
	l.move(l.story, "review")
	writeOverrule = func(r *workitem.Repo, id string, opt threads.OverruleOptions, now time.Time) (*threads.Thread, error) {
		l.move(l.story, "done")
		return threads.OverruleDecision(r, id, opt, now)
	}
	t.Cleanup(func() { writeOverrule = threads.OverruleDecision })
	res, err = Overrule(l.run, l.repo, id, not(), l.next())
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "resolved" || res.Changed == "" || res.Draft == nil || len(l.drafts()) != 1 || len(l.left()) != 1 || res.Did.Standing != threads.OnDoneItem {
		t.Errorf("accepted as the thread was written: %+v, did %+v", res, res.Did)
	}
}

// When the draft fails after that moment, a second call would be refused, and
// so the error does not ask for one.
func TestADraftThatFailsAfterTheThread(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root writes to any folder")
	}
	l := newLab(t)
	id := l.decided(l.story)
	l.move(l.story, "review")
	dir := l.repo.ItemDir(workitem.Story, false)
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755); writeOverrule = threads.OverruleDecision })
	writeOverrule = func(r *workitem.Repo, id string, opt threads.OverruleOptions, now time.Time) (*threads.Thread, error) {
		l.move(l.story, "done")
		th, err := threads.OverruleDecision(r, id, opt, now)
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		return th, err
	}
	res, err := Overrule(l.run, l.repo, id, not(), l.next())
	var stopped *StoppedError
	if !errors.As(err, &stopped) || !stopped.Final || res == nil || res.Thread == nil || res.Draft != nil {
		t.Fatalf("it ends with %v, and answers %+v", err, res)
	}
	says(t, []string{err.Error()}, "the entry on "+id, "flai story new")
	if strings.Contains(err.Error(), "same call again") {
		t.Errorf("it asks for a call that is refused: %v", err)
	}
	if _, err := Overrule(l.run, l.repo, id, not(), l.next()); err == nil || !strings.Contains(err.Error(), "already") {
		t.Errorf("a second call: %v", err)
	}
}

// From a story's worktree the record, the draft, and the thread are the main
// checkout's.
func TestAnOverruleFromAWorktree(t *testing.T) {
	l := newGitLab(t)
	id := l.decided(document)
	wt, err := workitem.Open(l.repo.WorktreePath(l.story))
	if err != nil {
		t.Fatal(err)
	}
	opt := not()
	opt.Preference = "Prefer the second"
	res, err := Overrule(l.run, wt, id, opt, l.next())
	if err != nil {
		t.Fatal(err)
	}
	l.done(id, res)
	if !res.Draft.Committed || !res.Preference.Committed {
		t.Errorf("the draft %+v, the preference %+v", res.Draft, res.Preference)
	}
	if status := l.git(wt.Root, "status", "--porcelain"); status != "" {
		t.Errorf("the worktree changed:\n%s", status)
	}
}
