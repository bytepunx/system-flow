package agreement

import (
	"errors"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const (
	agentFile = ".claude/agents/helper.md"
	settings  = ".claude/settings.json"
	manifestY = "version: 1\nname: t\nkey: t\nowner: alex\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nroles:\n  delegate:\n    after: 30m\n"
)

// lab is a project in a git repository, its story S-0001 in review with a
// worktree of its branch, which changes agentFile and app.go.
type lab struct {
	t       *testing.T
	repo    *workitem.Repo
	story   string
	wt      string // the worktree of the story's branch
	at      time.Time
	git     execx.Runner
	project string // the project's folder in the repository, "" for its root
}

// newLab needs real git, so it skips in the short run, as storygit's do.
func newLab(t *testing.T) *lab { return newLabIn(t, "") }

func newLabIn(t *testing.T, project string) *lab {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	gittest.Identity(t, "t", "t@t")
	dir := t.TempDir()
	root := filepath.Join(dir, "main", project)
	l := &lab{t: t, wt: filepath.Join(dir, "wt"), at: time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC), git: execx.System{}, project: project}
	write(t, root, "system-flow.yaml", manifestY)
	write(t, root, "design/workflows/roles/delegate.md", "the delegate\n")
	write(t, root, agentFile, "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\n")
	write(t, root, settings, "{}\n")
	write(t, root, "app.go", "package app\n")
	run(t, filepath.Join(dir, "main"), "init", "-q", "-b", "main")
	l.commit(root)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	l.repo = repo
	it, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "S", Owner: "sam", Now: l.at})
	if err != nil {
		t.Fatal(err)
	}
	l.story = it.ID
	it.Status = "review"
	if err := repo.Save(it); err != nil {
		t.Fatal(err)
	}
	run(t, root, "worktree", "add", "-q", "-b", storygit.Branch(it.ID), l.wt)
	l.change(agentFile, "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7, by the story\n")
	l.change("app.go", "package app // new\n")
	return l
}

func write(t *testing.T, dir, rel, text string) {
	t.Helper()
	at := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(at, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := (execx.System{}).Run(dir, "git", args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// commit commits all there is in the checkout dir, but the project's wip.
func (l *lab) commit(dir string) {
	l.t.Helper()
	run(l.t, dir, "add", "-A", "--", ".", ":(exclude,glob)**/wip/**", ":(exclude)wip")
	run(l.t, dir, "commit", "-q", "--allow-empty", "-m", "chore: change")
}

// change commits text as the file path on the story's branch.
func (l *lab) change(path, text string) {
	l.t.Helper()
	write(l.t, filepath.Join(l.wt, l.project), path, text)
	l.commit(l.wt)
}

// onMain commits text as the file path on main.
func (l *lab) onMain(path, text string) {
	l.t.Helper()
	write(l.t, l.repo.MainRoot, path, text)
	l.commit(l.repo.MainRoot)
}

func (l *lab) head() string { return run(l.t, l.wt, "rev-parse", "HEAD") }

func (l *lab) next() time.Time {
	l.at = l.at.Add(time.Minute)
	return l.at
}

func (l *lab) ask() *threads.Thread {
	l.t.Helper()
	th, err := Ask(l.git, l.repo, l.request())
	if err != nil {
		l.t.Fatal(err)
	}
	return th
}

func (l *lab) request() threads.NewOptions {
	return threads.NewOptions{Title: "May it land", On: l.story, Author: "orchestrator", Text: "It changes an agent.", Now: l.next()}
}

func yes() threads.DecideOptions {
	return threads.DecideOptions{Verdict: "It may land.", Reason: "I read it."}
}

func (l *lab) agree(id string) {
	l.t.Helper()
	if err := CheckAgree(l.git, l.repo, id, l.head(), yes()); err != nil {
		l.t.Fatal(err)
	}
	if _, err := Agree(l.git, l.repo, id, l.head(), yes(), l.next()); err != nil {
		l.t.Fatal(err)
	}
}

// of is the standing for the head of the story's branch.
func (l *lab) of() *Standing {
	l.t.Helper()
	s, err := Of(l.git, l.repo, l.story, l.head(), true)
	if err != nil {
		l.t.Fatal(err)
	}
	return s
}

// threadsDir is each thread file's content, by name.
func (l *lab) threadsDir() map[string]string {
	l.t.Helper()
	out := map[string]string{}
	files, _ := filepath.Glob(filepath.Join(threads.Dir(l.repo), "*"))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			l.t.Fatal(err)
		}
		out[f] = string(data)
	}
	return out
}

func (l *lab) unchanged(name string, was map[string]string) {
	l.t.Helper()
	is := l.threadsDir()
	if len(is) != len(was) {
		l.t.Errorf("%s: %d threads, were %d", name, len(is), len(was))
	}
	for f, text := range was {
		if is[f] != text {
			l.t.Errorf("%s: %s changed:\n%s", name, f, is[f])
		}
	}
}

func refusal(t *testing.T, name string, err error, want ...string) {
	t.Helper()
	if err == nil {
		t.Errorf("%s is not refused", name)
		return
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("%s: refused with %q, want %q", name, err, w)
		}
	}
}

func TestARequestIsAgreedToAndStands(t *testing.T) {
	l := newLab(t)
	if s := l.of(); s.State != NotAsked || s.Stands() {
		t.Errorf("before the request: %+v", s)
	}
	th := l.ask()
	if s := l.of(); s.State != Undecided || s.Thread != th.ID || s.Stands() {
		t.Errorf("before the decision: %+v", s)
	}
	l.agree(th.ID)
	at := l.at.Format(workitem.TimeFormat)
	blob := run(t, l.wt, "rev-parse", "HEAD:"+agentFile)
	files := []threads.AgreedFile{{Path: agentFile, Mode: "100644", Blob: blob}}
	s := l.of()
	if !s.Stands() || s.Why != "" || s.By != "delegate" || s.At != at || s.Thread != th.ID || s.Commit != l.head() || !slices.Equal(s.Files, files) {
		t.Errorf("after it: %+v, want %+v at %s", s, files, at)
	}
	if th, err := threads.Get(l.repo, th.ID); err != nil {
		t.Error(err)
	} else if r, err := Request(l.git, l.repo, th, true); err != nil || !r.Stands() || r.At != at {
		t.Errorf("the request: %+v and %v", r, err)
	}
}

// Each row of the task's table, and what bears on it.
func TestWhatChangedSinceTheAgreement(t *testing.T) {
	for _, c := range []struct {
		name   string
		before func(l *lab) // before the request
		since  func(l *lab, th string)
		state  State
		over   []string
		why    string
	}{
		{"a rebase that leaves the files alone", nil, func(l *lab, _ string) {
			was := l.head()
			l.onMain("other.go", "package app\n")
			l.onMain(settings, "{\"main\": 1}\n")
			run(l.t, l.wt, "rebase", "-q", "main")
			if l.head() == was {
				l.t.Fatal("the rebase moved nothing")
			}
		}, Stands, nil, ""},
		{"a change to another file", nil, func(l *lab, _ string) { l.change("app.go", "package app // newer\n") }, Stands, nil, ""},
		{"a rebase that merges main's change into a file", nil, func(l *lab, _ string) {
			l.onMain(agentFile, "line 1, by main\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\n")
			run(l.t, l.wt, "rebase", "-q", "main")
		}, Fell, []string{agentFile}, "has other content"},
		{"other content", nil, func(l *lab, _ string) { l.change(agentFile, "line 1\n") }, Fell, []string{agentFile}, agentFile + " has other content"},
		{"another mode", nil, func(l *lab, _ string) {
			run(l.t, l.wt, "update-index", "--chmod=+x", agentFile)
			run(l.t, l.wt, "commit", "-q", "-m", "chore: mode")
		}, Fell, []string{agentFile}, "has another mode"},
		{"a file gone", nil, func(l *lab, _ string) {
			run(l.t, l.wt, "rm", "-q", agentFile)
			run(l.t, l.wt, "commit", "-q", "-m", "chore: gone")
		}, Fell, []string{agentFile}, "is gone"},
		{"a file that was gone is back with other content", func(l *lab) {
			run(l.t, l.wt, "rm", "-q", agentFile)
			run(l.t, l.wt, "commit", "-q", "-m", "chore: gone")
		}, func(l *lab, _ string) { l.change(agentFile, "line 1\n") }, Fell, []string{agentFile}, "is there now"},
		{"one more protected path", nil, func(l *lab, _ string) { l.change(settings, "{\"a\": 1}\n") }, Fell, []string{settings}, "is changed too"},
		{"a file renamed", nil, func(l *lab, _ string) {
			run(l.t, l.wt, "mv", agentFile, ".claude/agents/other.md")
			run(l.t, l.wt, "commit", "-q", "-m", "chore: rename")
		}, Fell, []string{agentFile, ".claude/agents/other.md"}, "is gone"},
		{"a file put back to what main has", func(l *lab) { l.change(settings, "{\"a\": 1}\n") }, func(l *lab, _ string) { l.change(settings, "{}\n") }, Fell, []string{settings}, "is changed no more, and is not as it was agreed to"},
		{"a file added and taken out again", func(l *lab) { l.change(".mcp.json", "{}\n") }, func(l *lab, _ string) {
			run(l.t, l.wt, "rm", "-q", ".mcp.json")
			run(l.t, l.wt, "commit", "-q", "-m", "chore: gone")
		}, Fell, []string{".mcp.json"}, "is not as it was agreed to"},
		{"main has the same change of a file", func(l *lab) { l.change(settings, "{\"a\": 1}\n") }, func(l *lab, _ string) {
			l.onMain(settings, "{\"a\": 1}\n")
			run(l.t, l.wt, "rebase", "-q", "main")
		}, Stands, nil, ""},
		{"no protected file changed any more", nil, func(l *lab, _ string) {
			run(l.t, l.wt, "checkout", "-q", "main", "--", agentFile)
			run(l.t, l.wt, "commit", "-q", "-m", "chore: back")
		}, Fell, []string{agentFile}, "is not as it was agreed to"},
		{"the delegate's role file changed", nil, func(l *lab, _ string) { l.change("design/workflows/roles/delegate.md", "more powers\n") }, Fell, []string{"design/workflows/roles/delegate.md"}, "only the operator accepts"},
		{"the class turned off", nil, func(l *lab, _ string) {
			write(l.t, l.repo.MainRoot, "system-flow.yaml", manifestY+"    permissions:\n      protected_paths: false\n")
		}, Off, nil, "roles.delegate.permissions.protected_paths"},
		{"the class turned off and on", nil, func(l *lab, _ string) {
			write(l.t, l.repo.MainRoot, "system-flow.yaml", manifestY+"    permissions:\n      protected_paths: false\n")
			if s := l.of(); s.State != Off {
				l.t.Errorf("while it is off: %+v", s)
			}
			write(l.t, l.repo.MainRoot, "system-flow.yaml", manifestY+"    permissions:\n      protected_paths: true\n")
		}, Stands, nil, ""},
		{"the thread resolved", nil, func(l *lab, th string) { resolve(l, th, "orchestrator", "Agreed.") }, Stands, nil, ""},
		{"the thread resolved by the operator", nil, func(l *lab, th string) { resolve(l, th, "alex", "") }, Stands, nil, ""},
		{"the operator answered", nil, func(l *lab, th string) { reply(l, th, "alex", "No.") }, Fell, nil, "the operator (alex) wrote"},
		{"the story's owner answered", nil, func(l *lab, th string) { reply(l, th, "sam", "No.") }, Fell, nil, "the operator (sam) wrote"},
		{"the operator overruled it", nil, overrule, Fell, nil, "the operator (alex) wrote"},
		{"the operator overruled it once it was resolved", nil, func(l *lab, th string) {
			resolve(l, th, "orchestrator", "Agreed.")
			overrule(l, th)
		}, Fell, nil, "the operator (alex) wrote"},
		{"overruled, and agreed to again", nil, func(l *lab, th string) {
			overrule(l, th)
			reply(l, th, "orchestrator", "May it land now?")
			l.agree(th)
		}, Stands, nil, ""},
		{"the orchestrator wrote", nil, func(l *lab, th string) { reply(l, th, "orchestrator", "Thanks.") }, Stands, nil, ""},
		{"a later decision that does not agree", nil, func(l *lab, th string) {
			reply(l, th, "orchestrator", "And now?")
			no(l, th)
		}, Declined, nil, "ends any agreement before it"},
		{"a later no on a second request", nil, func(l *lab, th string) {
			resolve(l, th, "orchestrator", "")
			no(l, l.ask().ID)
		}, Declined, nil, "TH-0002"},
		{"a second request the delegate has not decided, with the first still good", nil, func(l *lab, th string) {
			resolve(l, th, "orchestrator", "")
			l.ask()
		}, Stands, nil, ""},
		{"a second request the delegate has not decided, with the first fallen", nil, func(l *lab, th string) {
			resolve(l, th, "orchestrator", "")
			l.change(agentFile, "line 1\n")
			l.ask()
		}, Undecided, nil, "has not decided TH-0002 yet"},
		{"a new agreement to what changed", nil, func(l *lab, th string) {
			l.change(agentFile, "line 1\n")
			reply(l, th, "orchestrator", "It changed.")
			l.agree(th)
		}, Stands, nil, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := newLab(t)
			if c.before != nil {
				c.before(l)
			}
			th := l.ask()
			l.agree(th.ID)
			if s := l.of(); !s.Stands() {
				t.Fatalf("right after the agreement: %+v", s)
			}
			c.since(l, th.ID)
			s := l.of()
			over := slices.Clone(c.over)
			slices.Sort(over)
			got := slices.Clone(s.Over)
			slices.Sort(got)
			if s.State != c.state || !slices.Equal(got, over) || !strings.Contains(s.Why, c.why) || s.Stands() != (s.Why == "") {
				t.Errorf("%+v\nwant %s over %v, saying %q", s, c.state, over, c.why)
			}
		})
	}
}

func resolve(l *lab, th, by, reason string) {
	l.t.Helper()
	if _, err := threads.Resolve(l.repo, th, by, reason, l.next()); err != nil {
		l.t.Fatal(err)
	}
}

func reply(l *lab, th, by, text string) {
	l.t.Helper()
	if _, err := threads.Reply(l.repo, th, by, text, l.next()); err != nil {
		l.t.Fatal(err)
	}
}

// overrule is the operator's overrule of the newest decision on th (S-1140).
func overrule(l *lab, th string) {
	l.t.Helper()
	if _, err := threads.OverruleDecision(l.repo, th, threads.OverruleOptions{By: "alex", Answer: "It may not land."}, l.next()); err != nil {
		l.t.Fatal(err)
	}
}

func no(l *lab, th string) {
	l.t.Helper()
	opt := yes()
	opt.Answer = "Take it out first."
	if _, err := threads.Decide(l.repo, th, opt, l.next()); err != nil {
		l.t.Fatal(err)
	}
}

func TestTheHostActionOff(t *testing.T) {
	l := newLab(t)
	l.agree(l.ask().ID)
	s, err := Of(l.git, l.repo, l.story, l.head(), false)
	if err != nil || s.State != Off || !strings.Contains(s.Why, "the host action delegate is off") {
		t.Errorf("%+v and %v", s, err)
	}
	if s := l.of(); !s.Stands() {
		t.Errorf("once it is on again: %+v", s)
	}
}

// The commit that lands may be a rebased copy on no branch of the story's.
func TestARebasedCopyIsJudgedByItsOwnContent(t *testing.T) {
	l := newLab(t)
	l.agree(l.ask().ID)
	l.onMain("other.go", "package app\n")
	run(t, l.wt, "checkout", "-q", "--detach")
	run(t, l.wt, "rebase", "-q", "main")
	if s := l.of(); !s.Stands() {
		t.Errorf("a clean copy: %+v", s)
	}
	l.change(agentFile, "line 1\n")
	if s := l.of(); s.State != Fell {
		t.Errorf("a copy with another file: %+v", s)
	}
	if s, err := Of(l.git, l.repo, l.story, storygit.Branch(l.story), true); err != nil || !s.Stands() {
		t.Errorf("the branch itself: %+v and %v", s, err)
	}
}

// What the operator alone accepts, each as a change to the story's branch and
// the words that name it.
var operators = []struct {
	name   string
	change func(l *lab)
	want   string
}{
	{"the workflow file", func(l *lab) { l.change("design/workflows/board.md", "x\n") }, "the board's workflow file, design/workflows/board.md"},
	{"the delegate's harness definition", func(l *lab) { l.change(".claude/agents/delegate.md", "x\n") }, "what defines the delegate, .claude/agents/delegate.md"},
	{"the delegate's role file", func(l *lab) { l.change("design/workflows/roles/delegate.md", "x\n") }, "what defines the delegate, design/workflows/roles/delegate.md"},
	{"a setting of the delegate's", func(l *lab) { l.change("system-flow.yaml", strings.Replace(manifestY, "30m", "1m", 1)) }, "the delegate's settings in system-flow.yaml, roles.delegate.after"},
	{"a class of the delegate's", func(l *lab) { l.change("system-flow.yaml", manifestY+"    permissions:\n      spend: true\n") }, "roles.delegate.permissions.spend"},
}

func TestTheRequestIsRefused(t *testing.T) {
	for _, c := range operators {
		l := newLab(t)
		c.change(l)
		_, err := Ask(l.git, l.repo, l.request())
		refusal(t, c.name, err, c.want, "ask them to accept "+l.story)
		refusal(t, c.name, Askable(l.git, l.repo, l.story, l.head()), c.want)
		l.unchanged(c.name, nil)
	}
	back := func(l *lab) {
		run(l.t, l.wt, "checkout", "-q", "main", "--", agentFile)
		run(l.t, l.wt, "commit", "-q", "-m", "chore: back")
	}
	for name, c := range map[string]struct {
		change func(l *lab, opt *threads.NewOptions)
		want   string
	}{
		"no protected path":     {func(l *lab, _ *threads.NewOptions) { back(l) }, "changes no protected path"},
		"the story's agent":     {func(l *lab, opt *threads.NewOptions) { opt.Author = "agent-" + l.story }, "only the orchestrator asks"},
		"a story in progress":   {func(l *lab, _ *threads.NewOptions) { l.status("in-progress") }, "is in-progress"},
		"a branch that is gone": {func(l *lab, _ *threads.NewOptions) { l.dropBranch() }, "has no branch"},
		"a git that fails":      {func(l *lab, _ *threads.NewOptions) { l.git = failing{word: "diff-tree"} }, "git broke"},
		"a manifest unread":     {func(l *lab, _ *threads.NewOptions) { l.change("system-flow.yaml", "a: [\n") }, "cannot tell whether"},
	} {
		l := newLab(t)
		opt := l.request()
		c.change(l, &opt)
		_, err := Ask(l.git, l.repo, opt)
		refusal(t, name, err, c.want)
		l.unchanged(name, nil)
	}
	l := newLab(t)
	th := l.ask()
	was := l.threadsDir()
	_, err := Ask(l.git, l.repo, l.request())
	refusal(t, "a second request", err, th.ID+" asks for the acceptance")
	l.unchanged("a second request", was)
}

func (l *lab) status(to string) {
	l.t.Helper()
	it, err := l.repo.Get(l.story)
	if err != nil {
		l.t.Fatal(err)
	}
	it.Status = to
	if err := l.repo.Save(it); err != nil {
		l.t.Fatal(err)
	}
}

func (l *lab) dropBranch() {
	l.t.Helper()
	run(l.t, l.wt, "checkout", "-q", "--detach")
	run(l.t, l.wt, "branch", "-q", "-D", storygit.Branch(l.story))
}

// failing is real git whose commands with word among their arguments fail.
type failing struct {
	execx.System
	word string
}

func (f failing) Run(dir, name string, args ...string) (string, error) {
	if slices.Contains(args, f.word) {
		return "", errors.New("git broke")
	}
	return f.System.Run(dir, name, args...)
}

func TestTheAgreementIsRefused(t *testing.T) {
	type try struct {
		id, commit string
		opt        threads.DecideOptions
	}
	type refused struct {
		name   string
		change func(l *lab, a *try)
		want   []string
	}
	cases := []refused{
		{"no commit", func(_ *lab, a *try) { a.commit = "" }, []string{"by its hash"}},
		{"a branch's name", func(l *lab, a *try) { a.commit = storygit.Branch(l.story) }, []string{"by its hash"}},
		{"an option", func(_ *lab, a *try) { a.commit = "--all" }, []string{"by its hash"}},
		{"too short a hash", func(_ *lab, a *try) { a.commit = a.commit[:6] }, []string{"at least 7"}},
		{"a hash of no commit", func(_ *lab, a *try) { a.commit = strings.Repeat("e", 40) }, []string{"git finds no commit"}},
		{"a branch named as a hash is", func(l *lab, a *try) {
			run(l.t, l.wt, "branch", "deadbee")
			a.commit = "deadbee"
		}, []string{"is not its hash"}},
		{"a commit of main", func(l *lab, a *try) {
			l.onMain("other.go", "package app\n")
			a.commit = run(l.t, l.repo.MainRoot, "rev-parse", "main")
		}, []string{"is not on story/S-0001"}},
		{"a commit rebased away", func(l *lab, a *try) {
			l.onMain("other.go", "package app\n")
			run(l.t, l.wt, "rebase", "-q", "main")
		}, []string{"is not on story/S-0001", "read what the branch changes now"}},
		{"the commit the branch left main at", func(l *lab, a *try) { a.commit = run(l.t, l.wt, "merge-base", "main", "HEAD") }, []string{"differ", agentFile}},
		{"a file changed since", func(l *lab, _ *try) { l.change(agentFile, "line 1\n") }, []string{"moved on", agentFile}},
		{"a file put back since", func(l *lab, _ *try) {
			run(l.t, l.wt, "checkout", "-q", "main", "--", agentFile)
			run(l.t, l.wt, "commit", "-q", "-m", "chore: back")
		}, []string{"moved on", agentFile}},
		{"a file more since", func(l *lab, _ *try) { l.change(settings, "{\"a\": 1}\n") }, []string{"moved on", settings}},
		{"a branch that changes none any more", func(l *lab, a *try) {
			run(l.t, l.wt, "checkout", "-q", "main", "--", agentFile)
			run(l.t, l.wt, "commit", "-q", "-m", "chore: back")
			a.commit = l.head()
		}, []string{"nothing to agree to"}},
		{"a branch that is gone", func(l *lab, _ *try) { l.dropBranch() }, []string{"has no branch"}},
		{"git that cannot compare", func(l *lab, _ *try) { l.git = failing{word: "diff-tree"} }, []string{"git broke"}},
		{"git that cannot place the commit", func(l *lab, _ *try) { l.git = failing{word: "--is-ancestor"} }, []string{"tell whether commit", "git broke"}},
		{"a manifest on the branch that cannot be read", func(l *lab, a *try) {
			l.change("system-flow.yaml", "a: [\n")
			a.commit = l.head()
		}, []string{"delegate's settings"}},
		{"a manifest on main that cannot be read", func(l *lab, _ *try) { write(l.t, l.repo.MainRoot, "system-flow.yaml", "a: [\n") }, []string{"cannot be read"}},
		{"the class off", func(l *lab, _ *try) {
			write(l.t, l.repo.MainRoot, "system-flow.yaml", manifestY+"    permissions:\n      protected_paths: false\n")
		}, []string{"roles.delegate.permissions.protected_paths is not on"}},
		{"an answer beside it", func(_ *lab, a *try) { a.opt.Answer = "Yes." }, []string{"one form"}},
		{"a confirmation beside it", func(_ *lab, a *try) { a.opt.Confirm = true }, []string{"agree to nothing"}},
		{"no reason", func(_ *lab, a *try) { a.opt.Reason = "" }, []string{"no reason"}},
		{"a resolved thread, its branch gone", func(l *lab, a *try) {
			resolve(l, a.id, "orchestrator", "")
			l.dropBranch()
		}, []string{"is resolved"}},
		{"another thread", func(l *lab, a *try) {
			th, err := threads.New(l.repo, threads.NewOptions{Title: "Which", On: l.story, Author: "orchestrator", Text: "This?", Now: l.next()})
			if err != nil {
				l.t.Fatal(err)
			}
			a.id = th.ID
		}, []string{"does not ask for the acceptance"}},
		{"no thread", func(_ *lab, a *try) { a.id = "TH-0099" }, []string{"TH-0099 not found"}},
	}
	// what the operator alone accepts, come to the branch since the request:
	// read, or pushed after the commit read
	for _, c := range operators {
		cases = append(cases,
			refused{c.name + ", read", func(l *lab, a *try) {
				c.change(l)
				a.commit = l.head()
			}, []string{c.want, "only the operator accepts"}},
			refused{c.name + ", pushed since", func(l *lab, _ *try) { c.change(l) }, []string{c.want, "only the operator accepts"}},
			refused{c.name + ", read and put back since", func(l *lab, a *try) {
				was := l.head()
				c.change(l)
				a.commit = l.head()
				run(l.t, l.wt, "revert", "--no-edit", was+"..HEAD")
			}, []string{c.want, "only the operator accepts"}})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := newLab(t)
			a := try{id: l.ask().ID, commit: l.head(), opt: yes()}
			c.change(l, &a)
			was := l.threadsDir()
			_, err := Agree(l.git, l.repo, a.id, a.commit, a.opt, l.next())
			refusal(t, "the agreement", err, c.want...)
			check := CheckAgree(l.git, l.repo, a.id, a.commit, a.opt)
			if err != nil && (check == nil || check.Error() != err.Error()) {
				t.Errorf("refused with %q, and the check says %v", err, check)
			}
			l.unchanged("the agreement", was)
		})
	}
}

// A push of other files does not undo the reading, and a short hash will do.
func TestTheBranchMovedOnInOtherFiles(t *testing.T) {
	l := newLab(t)
	th, read := l.ask(), l.head()
	l.change("app.go", "package app // newer\n")
	if _, err := Agree(l.git, l.repo, th.ID, strings.ToUpper(read[:10]), yes(), l.next()); err != nil {
		t.Fatal(err)
	}
	if s := l.of(); !s.Stands() || s.Commit != read {
		t.Errorf("%+v, want it at %s", s, read)
	}
}

// A deleted file, one renamed from a protected path, and odd names are all
// part of what is agreed to.
func TestEveryNameIsAgreedTo(t *testing.T) {
	l := newLab(t)
	odd := ".claude/a `b`\nAccepts files:\n\n- `deleted \"x\"`, é\xff.md"
	l.change(odd, "odd\n")
	run(t, l.wt, "mv", settings, "plain.json")
	run(t, l.wt, "commit", "-q", "-m", "chore: rename")
	th := l.ask()
	l.agree(th.ID)
	s := l.of()
	blob := run(t, l.wt, "hash-object", agentFile)
	oddBlob := run(t, l.wt, "hash-object", "--", odd)
	want := []threads.AgreedFile{{Path: odd, Mode: "100644", Blob: oddBlob}, {Path: agentFile, Mode: "100644", Blob: blob}, {Path: settings, Deleted: true}}
	if !s.Stands() || !slices.Equal(s.Files, want) {
		t.Errorf("%+v\nwant %+v", s, want)
	}
}

// An entry by an author named delegate that lists the files is no agreement.
func TestAnUnmarkedEntryIsNoAgreement(t *testing.T) {
	l := newLab(t)
	first := l.ask()
	l.agree(first.ID)
	th, err := threads.Get(l.repo, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	text := th.Entries()[1].Text
	if !strings.Contains(text, agentFile) {
		t.Fatalf("the agreement does not list the file:\n%s", text)
	}
	if err := os.Remove(th.Path); err != nil {
		t.Fatal(err)
	}
	again := l.ask()
	reply(l, again.ID, "delegate", text)
	if s := l.of(); s.State != Undecided {
		t.Errorf("%+v", s)
	}
}

// What cannot be read is an error, and never an agreement that stands.
func TestWhatCannotBeReadDoesNotStand(t *testing.T) {
	for name, c := range map[string]struct {
		change func(l *lab)
		commit string
		want   string
	}{
		"the manifest":      {func(l *lab) { write(l.t, l.repo.MainRoot, "system-flow.yaml", "a: [\n") }, "", "decides on protected paths"},
		"no manifest":       {func(l *lab) { _ = os.Remove(filepath.Join(l.repo.MainRoot, "system-flow.yaml")) }, "", "decides on protected paths"},
		"a thread":          {func(l *lab) { write(l.t, threads.Dir(l.repo), "TH-0050-broken.md", "broken") }, "", "TH-0050"},
		"the story":         {func(l *lab) { l.story = "S-0999" }, "", "S-0999"},
		"the comparison":    {func(l *lab) { l.git = failing{word: "diff-tree"} }, "", "git broke"},
		"the merge base":    {func(l *lab) { l.git = failing{word: "merge-base"} }, "", "git broke"},
		"the commit":        {func(*lab) {}, strings.Repeat("e", 40), "git finds no commit"},
		"no commit":         {func(*lab) {}, "-", "no commit is named"},
		"the main checkout": {func(l *lab) { run(l.t, l.repo.MainRoot, "checkout", "-q", "--detach") }, "", "find the main branch"},
	} {
		l := newLab(t)
		l.agree(l.ask().ID)
		commit := l.head()
		if c.commit != "" {
			commit = c.commit
		}
		c.change(l)
		s, err := Of(l.git, l.repo, l.story, commit, true)
		refusal(t, name, err, c.want, "none counts")
		if s.Stands() {
			t.Errorf("%s: %+v stands", name, s)
		}
	}
}

func TestWhatBecameOfARequest(t *testing.T) {
	for _, c := range []struct {
		name  string
		then  func(l *lab, th string)
		state State
		why   string
	}{
		{"not decided", func(*lab, string) {}, Undecided, "has not decided it yet"},
		{"declined", no, Declined, "does not agree"},
		{"agreed", func(l *lab, th string) { l.agree(th) }, Stands, ""},
		{"fell", func(l *lab, th string) {
			l.agree(th)
			l.change(agentFile, "line 1\n")
		}, Fell, "has other content"},
		{"asked again", func(l *lab, th string) {
			l.agree(th)
			resolve(l, th, "orchestrator", "")
			no(l, l.ask().ID)
		}, Fell, "again on TH-0002"},
		{"accepted, its branch gone", func(l *lab, th string) {
			l.agree(th)
			l.dropBranch()
			l.status("done")
		}, Ended, "is done"},
	} {
		l := newLab(t)
		id := l.ask().ID
		c.then(l, id)
		th, err := threads.Get(l.repo, id)
		if err != nil {
			t.Fatal(err)
		}
		s, err := Request(l.git, l.repo, th, true)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if s.State != c.state || s.Thread != id || !strings.Contains(s.Why, c.why) {
			t.Errorf("%s: %+v, want %s saying %q", c.name, s, c.state, c.why)
		}
	}
}

// A project in a folder of its repository has its workflow file there.
func TestAProjectInAFolder(t *testing.T) {
	l := newLabIn(t, "sub dir")
	th := l.ask()
	l.agree(th.ID)
	if s := l.of(); !s.Stands() || len(s.Files) != 1 || s.Files[0].Path != "sub dir/"+agentFile {
		t.Errorf("%+v", s)
	}
	l.change("design/workflows/board.md", "x\n")
	refusal(t, "the workflow file", Askable(l.git, l.repo, l.story, l.head()), "the board's workflow file")
}

func TestOnlyARequestIsReported(t *testing.T) {
	_, err := Request(execx.System{}, &workitem.Repo{}, &threads.Thread{ID: "TH-0001"}, true)
	refusal(t, "another thread", err, "asks for no acceptance")
}

// Git's own words, without git, so that this runs where the ones above skip.
func TestChangedFilesReadsWhatGitWrites(t *testing.T) {
	a, b, none := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("0", 40)
	rec := func(was, is, from, to, status, path string) string {
		return ":" + was + " " + is + " " + from + " " + to + " " + status + "\x00" + path + "\x00"
	}
	got, err := changedFiles(rec("100644", "000000", a, none, "D", ".claude/b") + rec("000000", "120000", none, b, "A", ".claude/a\n:x") + rec("100644", "100755", a, a, "M", "c d"))
	want := []threads.AgreedFile{{Path: ".claude/a\n:x", Mode: "120000", Blob: b}, {Path: ".claude/b", Deleted: true}, {Path: "c d", Mode: "100755", Blob: a}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("%+v and %v, want %+v", got, err, want)
	}
	if got, err := changedFiles(""); err != nil || got != nil {
		t.Errorf("nothing changed: %+v and %v", got, err)
	}
	good := rec("100644", "100644", a, b, "M", "x")
	for name, out := range map[string]string{
		"a warning before":  "warning: odd\n" + good,
		"a warning after":   good + "warning: odd",
		"cut short":         good[:len(good)-1],
		"no path":           rec("100644", "100644", a, b, "M", ""),
		"a short hash":      rec("100644", "100644", a, "bbbb", "M", "x"),
		"an unmerged file":  rec("100644", "100644", a, b, "U", "x"),
		"a renamed file":    strings.Replace(good, " M", " R100", 1) + "y\x00",
		"only words":        "fatal: odd",
		"an unknown status": rec("100644", "100644", a, b, "X", "x"),
	} {
		if got, err := changedFiles(out); err == nil {
			t.Errorf("%s is read as %+v", name, got)
		}
	}
}

func TestNamesAreReadAsNames(t *testing.T) {
	if got, want := names("a/b.md", "a b", "a\nb", "a,b"), `a/b.md, "a b", "a\nb", "a,b"`; got != want {
		t.Errorf("%s, want %s", got, want)
	}
}

// What a merge made on a forge would land: main's change of a file agreed to
// is named, and its change of another is not.
func TestMainMovedOnInAFileAgreedTo(t *testing.T) {
	l := newLab(t)
	l.agree(l.ask().ID)
	s := l.of()
	l.onMain("other.go", "package app\n")
	l.onMain(settings, "{\"main\": 1}\n")
	if moved, err := MovedOn(l.git, l.repo, s, "main"); err != nil || len(moved) != 0 {
		t.Errorf("main changed other files: %v, %v", moved, err)
	}
	l.onMain(agentFile, "line 1, by main\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\n")
	if moved, err := MovedOn(l.git, l.repo, s, "main"); err != nil || !slices.Equal(moved, []string{agentFile}) {
		t.Errorf("main changed the file: %v, %v", moved, err)
	}
	// the branch's change is on main, as a squash merge on the forge leaves it
	l.onMain(agentFile, "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7, by the story\n")
	if moved, err := MovedOn(l.git, l.repo, s, "main"); err != nil || len(moved) != 0 {
		t.Errorf("main has the content agreed to: %v, %v", moved, err)
	}
	if _, err := MovedOn(l.git, l.repo, s, "no-such-branch"); err == nil {
		t.Error("a main branch git does not know must be an error")
	}
	if _, err := MovedOn(failing{word: "ls-tree"}, l.repo, s, "main"); err == nil {
		t.Error("files git cannot read must be an error")
	}
}

// What a commit changes of what not everyone may accept, in a project that is
// a folder of the repository too.
func TestChangedNamesTheProtectedPathsAndTheWorkflowFile(t *testing.T) {
	for _, project := range []string{"", "sub"} {
		l := newLabIn(t, project)
		if guarded, wf, err := Changed(l.git, l.repo, l.head()); err != nil || wf != "" || !slices.Equal(guarded, []string{path.Join(project, agentFile)}) {
			t.Errorf("project %q, before: %v, %q, %v", project, guarded, wf, err)
		}
		l.change("design/workflows/board.md", "another board\n")
		if _, wf, err := Changed(l.git, l.repo, l.head()); err != nil || wf != path.Join(project, "design/workflows/board.md") {
			t.Errorf("project %q: %q, %v", project, wf, err)
		}
		if _, _, err := Changed(l.git, l.repo, "no-such-commit"); err == nil {
			t.Errorf("project %q: a commit git does not know must be an error", project)
		}
	}
}
