package upgrade

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/lock"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/template"
)

// sessionNow is when the sessions in these tests start.
var sessionNow = time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)

// sessionFix is a project rendered from the mini template at 9.9.9 and
// committed on main, with options that start a session to 10.0.0. The
// project changed plain.txt, so the upgrade replaces it as a conflict, and
// added a rule below CLAUDE.md's marker, so the upgrade merges it; README.md
// is replaced and new.txt added.
type sessionFix struct {
	root   string       // the main checkout
	runner execx.Runner // real git
	opts   StartOptions // ready for Start
	head   string       // main's head commit
	fields string       // the manifest path WriteFields was called with
}

// git runs git in dir and answers its trimmed output, failing t on error.
func (f *sessionFix) git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := f.runner.Run(dir, "git", args...)
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(out)
}

// sessionFixture builds a sessionFix; it skips under -short, as it needs
// real git.
func sessionFixture(t *testing.T) *sessionFix {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: needs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	gittest.Isolate(t)
	root, lk := render(t)
	f := &sessionFix{root: root, runner: execx.System{}}
	sessionWrite(t, root, ".gitignore", ".flai-cache/\n")
	sessionWrite(t, root, "plain.txt", "edited by project\n")
	claude, err := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	sessionWrite(t, root, "CLAUDE.md", string(claude)+"- my rule\n")
	f.git(t, root, "init", "-q", "-b", "main")
	f.git(t, root, "config", "user.name", "t")
	f.git(t, root, "config", "user.email", "t@t")
	f.git(t, root, "add", "-A")
	f.git(t, root, "commit", "-q", "-m", "the project at 9.9.9")
	f.head = f.git(t, root, "rev-parse", "HEAD")

	nt := newer(t)
	m, err := template.LoadManifest(nt)
	if err != nil {
		t.Fatal(err)
	}
	src := template.Source{Repo: nt, Local: true, Dir: nt}
	f.opts = StartOptions{
		Runner:   f.runner,
		Root:     root,
		Manifest: m,
		Source:   src,
		Options:  template.Options{Vars: vars(), Source: src},
		Lock:     lk,
		From:     "9.9.9",
		Base:     sessionBase(t, lk),
		Vars:     map[string]string{"project_name": "p"},
		By:       "operator",
		Now:      sessionNow,
	}
	f.opts.WriteFields = func(path string) error {
		f.fields = path
		return nil
	}
	return f
}

// sessionBase renders the mini template at 9.9.9 in memory as a merge base:
// each file whose hash is the one lk records.
func sessionBase(t *testing.T, lk *lock.Lock) *Base {
	t.Helper()
	m, err := template.LoadManifest(mini)
	if err != nil {
		t.Fatal(err)
	}
	b := &Base{Version: m.Version, files: map[string][]byte{}}
	src := template.Source{Repo: mini, Local: true, Dir: mini}
	opt := template.Options{Vars: vars(), Source: src, Collect: func(rel string, content []byte, _ fs.FileMode) {
		if lk.Files[rel] == lock.Hash(content) {
			b.files[rel] = content
		}
	}}
	if _, err := template.Render(m, mini, t.TempDir(), opt); err != nil {
		t.Fatal(err)
	}
	return b
}

// sessionWrite writes body to rel under root.
func sessionWrite(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// sessionRead reads rel under root, failing t when it cannot.
func sessionRead(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// sessionMainUnchanged fails t unless main's head and the main checkout's
// files are as the fixture committed them.
func sessionMainUnchanged(t *testing.T, f *sessionFix) {
	t.Helper()
	if got := f.git(t, f.root, "rev-parse", "HEAD"); got != f.head {
		t.Errorf("main's head moved from %s to %s", f.head, got)
	}
	if got := f.git(t, f.root, "rev-parse", "--abbrev-ref", "HEAD"); got != "main" {
		t.Errorf("the main checkout is on %s, want main", got)
	}
	if st := f.git(t, f.root, "status", "--porcelain"); st != "" {
		t.Errorf("the main checkout changed:\n%s", st)
	}
	if got := sessionRead(t, f.root, "plain.txt"); got != "edited by project\n" {
		t.Errorf("main's plain.txt = %q", got)
	}
	if _, err := os.Stat(filepath.Join(f.root, "new.txt")); err == nil {
		t.Error("main gained new.txt")
	}
}

func TestStartCutsTheBranchAppliesTheTemplateAndRecordsTheSession(t *testing.T) {
	f := sessionFixture(t)
	s, err := Start(f.opts)
	if err != nil {
		t.Fatal(err)
	}
	wt := WorktreePath(f.root)
	if s.Branch != "template-upgrade/v10.0.0" || s.Worktree != wt || s.StartCommit != f.head {
		t.Fatalf("session: branch %q, worktree %q, start %q", s.Branch, s.Worktree, s.StartCommit)
	}
	if got := f.git(t, f.root, "branch", "--list", s.Branch); got == "" {
		t.Errorf("no branch %s", s.Branch)
	}
	if got := f.git(t, wt, "rev-parse", "--abbrev-ref", "HEAD"); got != s.Branch {
		t.Errorf("the worktree is on %s, want %s", got, s.Branch)
	}
	if got := f.git(t, wt, "log", "-1", "--format=%s"); got != "chore: apply template v10.0.0 as flai upgrade --replace-all applies it" {
		t.Errorf("the branch's first commit is %q", got)
	}
	if got := f.git(t, wt, "rev-parse", "HEAD"); got != s.AppliedCommit {
		t.Errorf("applied commit %s, the branch is at %s", s.AppliedCommit, got)
	}
	if got := f.git(t, wt, "rev-parse", "HEAD^"); got != f.head {
		t.Errorf("the branch's first commit has parent %s, want main's %s", got, f.head)
	}
	if st := f.git(t, wt, "status", "--porcelain"); st != "" {
		t.Errorf("the worktree has uncommitted changes:\n%s", st)
	}
	for rel, want := range map[string]string{"plain.txt": "verbatim v2\n", "new.txt": "brand new\n", "README.md": "# p v2\n"} {
		if got := sessionRead(t, wt, rel); got != want {
			t.Errorf("worktree %s = %q, want %q", rel, got, want)
		}
	}
	if got := sessionRead(t, wt, "CLAUDE.md"); !strings.Contains(got, "Baseline line two.") || !strings.Contains(got, "- my rule") {
		t.Errorf("worktree CLAUDE.md is not merged:\n%s", got)
	}
	nl, err := lock.Load(wt)
	if err != nil || nl == nil || nl.Template.Version != "10.0.0" || nl.Vars["project_name"] != "p" || nl.Files["plain.txt"] != lock.Hash([]byte("verbatim v2\n")) {
		t.Errorf("worktree lock: %+v, %v", nl, err)
	}
	if f.fields != filepath.Join(wt, manifest.File) {
		t.Errorf("WriteFields was called with %q", f.fields)
	}
	sessionMainUnchanged(t, f)

	back, err := Load(f.root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, s) {
		t.Errorf("saved session %+v, started %+v", back, s)
	}
	if back.From != "9.9.9" || back.To != "10.0.0" || back.StartedBy != "operator" || back.StartedAt != "2026-12-19T10:00:00Z" || back.BaseRendered != true {
		t.Errorf("session: %+v", back)
	}
	want := map[string]string{"README.md": Replace, "CLAUDE.md": Merge, "plain.txt": Conflict, "new.txt": Add}
	if len(back.Files) != len(want) {
		t.Errorf("files: %+v, want %v", back.Files, want)
	}
	for rel, class := range want {
		fl := back.File(rel)
		if fl == nil || fl.Class != class || fl.Status != StatusPending {
			t.Errorf("%s: %+v, want class %s pending", rel, fl, class)
		}
	}
	if fl := back.File("plain.txt"); fl == nil || !fl.HasBase {
		t.Errorf("plain.txt should have a base: %+v", fl)
	}
	if fl := back.File("new.txt"); fl == nil || fl.HasBase {
		t.Errorf("new.txt has no base in the old template: %+v", fl)
	}
	if b, ok, err := BaseCopy(f.root, "plain.txt"); err != nil || !ok || string(b) != "verbatim {{ not rendered }}\n" {
		t.Errorf("base copy of plain.txt: %q, %v, %v", b, ok, err)
	}
	if _, ok, err := BaseCopy(f.root, "new.txt"); err != nil || ok {
		t.Errorf("new.txt should have no base copy: %v, %v", ok, err)
	}
	// the template's copy is its own render, not the merge
	if b, ok, err := TemplateCopy(f.root, "CLAUDE.md"); err != nil || !ok || strings.Contains(string(b), "- my rule") || !strings.Contains(string(b), "Baseline line two.") {
		t.Errorf("template copy of CLAUDE.md: %q, %v, %v", b, ok, err)
	}
	if b, ok, err := TemplateCopy(f.root, "new.txt"); err != nil || !ok || string(b) != "brand new\n" {
		t.Errorf("template copy of new.txt: %q, %v, %v", b, ok, err)
	}
}

func TestStartRefusesADirtyMainCheckoutButNotAWipFile(t *testing.T) {
	f := sessionFixture(t)
	sessionWrite(t, f.root, "notes.md", "mine\n")
	_, err := Start(f.opts)
	if err == nil || !strings.Contains(err.Error(), "notes.md") || !strings.Contains(err.Error(), "uncommitted") {
		t.Fatalf("want a refusal naming notes.md, got %v", err)
	}
	if got := f.git(t, f.root, "branch", "--list", BranchName("10.0.0")); got != "" {
		t.Errorf("a refused start made the branch %s", got)
	}
	if _, err := Load(f.root); !errors.Is(err, ErrNoSession) {
		t.Errorf("a refused start saved a session: %v", err)
	}
	if err := os.Remove(filepath.Join(f.root, "notes.md")); err != nil {
		t.Fatal(err)
	}
	sessionWrite(t, f.root, "wip/scratch.md", "flai's\n")
	s, err := Start(f.opts)
	if err != nil {
		t.Fatalf("an uncommitted file under wip/ should not refuse a start: %v", err)
	}
	if _, err := os.Stat(filepath.Join(s.Worktree, "wip", "scratch.md")); err == nil {
		t.Error("the main checkout's uncommitted wip file is in the worktree")
	}
}

// startRefused fails t unless Start refuses with every word of has, shows
// none of git's own ref error, and leaves no upgrade branch, worktree, or
// session.
func startRefused(t *testing.T, f *sessionFix, has ...string) {
	t.Helper()
	before := f.git(t, f.root, "for-each-ref")
	_, err := Start(f.opts)
	if err == nil {
		t.Fatal("Start opened a session, want a refusal")
	}
	for _, w := range has {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("the refusal %q lacks %q", err, w)
		}
	}
	if strings.Contains(err.Error(), "cannot lock ref") {
		t.Errorf("the refusal shows git's lock error: %v", err)
	}
	if after := f.git(t, f.root, "for-each-ref"); after != before {
		t.Errorf("a refused start changed the refs from\n%s\nto\n%s", before, after)
	}
	if _, err := os.Stat(StatePath(f.root)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a refused start left the session's folder: %v", err)
	}
	if _, err := Load(f.root); !errors.Is(err, ErrNoSession) {
		t.Errorf("a refused start left a session: %v", err)
	}
}

// I-0510: the main checkout stood on template-upgrade, left by an upgrade
// made by hand. Start names the branch, main, and the rename in one refusal,
// and once both are put right cuts the upgrade from main's head.
func TestStartRefusesAMainCheckoutLeftOnTemplateUpgrade(t *testing.T) {
	f := sessionFixture(t)
	f.git(t, f.root, "switch", "-q", "-c", "template-upgrade")
	sessionWrite(t, f.root, "by-hand.txt", "a commit main lacks\n")
	f.git(t, f.root, "add", "-A")
	f.git(t, f.root, "commit", "-q", "-m", "a replace-all by hand")
	const rename = "git branch -m template-upgrade old-template-upgrade"
	startRefused(t, f, "on the branch template-upgrade", "main branch main", "git switch main", rename, "renaming alone is not enough")

	// back on main alone, the branch is still in the way
	f.git(t, f.root, "switch", "-q", "main")
	startRefused(t, f, "the branch template-upgrade", "template-upgrade/v10.0.0", rename)

	f.git(t, f.root, "branch", "-m", "template-upgrade", "old-template-upgrade")
	s, err := Start(f.opts)
	if err != nil {
		t.Fatal(err)
	}
	if s.StartCommit != f.head {
		t.Errorf("start commit = %s, want main's head %s", s.StartCommit, f.head)
	}
	if _, err := os.Stat(filepath.Join(s.Worktree, "by-hand.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the worktree holds the other branch's file: %v", err)
	}
	sessionMainUnchanged(t, f)
}

func TestStartRefusesAMainCheckoutOffMain(t *testing.T) {
	for name, tc := range map[string]struct {
		git [][]string
		has []string
	}{
		"another branch":               {[][]string{{"switch", "-q", "-c", "feature"}}, []string{"on the branch feature", "git switch main"}},
		"a detached HEAD":              {[][]string{{"switch", "-q", "--detach"}}, []string{"detached HEAD", "git switch main"}},
		"a branch below the upgrade's": {[][]string{{"branch", "template-upgrade/v10.0.0/old"}}, []string{"git branch -m template-upgrade/v10.0.0/old old-template-upgrade-v10.0.0-old"}},
	} {
		t.Run(name, func(t *testing.T) {
			f := sessionFixture(t)
			for _, args := range tc.git {
				f.git(t, f.root, args...)
			}
			startRefused(t, f, tc.has...)
		})
	}
}

// startRefs answers git's for-each-ref as RequireStartable reads it: the
// branches with the one checked out, or their names alone, failing the call
// numbered fail, from 1.
type startRefs struct {
	branches []string // the first is checked out unless detached
	detached bool
	fail     int
	calls    int
}

func (r *startRefs) Run(_, _ string, args ...string) (string, error) {
	r.calls++
	if r.calls == r.fail {
		return "fatal: bad ref store", errors.New("exit status 128")
	}
	var out []string
	for i, b := range r.branches {
		line := "refs/heads/" + b
		if i == 0 && !r.detached && strings.Contains(strings.Join(args, " "), "%(HEAD)") {
			line += " *"
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n"), nil
}

func (r *startRefs) RunInput(dir, name, _ string, args ...string) (string, error) {
	return r.Run(dir, name, args...)
}
func (r *startRefs) LookPath(name string) (string, error) { return name, nil }

func TestRequireStartable(t *testing.T) {
	for _, tc := range []struct {
		name, to  string
		r         startRefs
		has, lack []string // none for has: it may start
	}{
		{"on main", "2.0.0", startRefs{branches: []string{"main", "template-upgrades", "template-upgrade/v1.0.0"}}, nil, nil},
		{"on main, a branch in the way", "2.0.0", startRefs{branches: []string{"main", "template-upgrade"}},
			[]string{"git branch -m template-upgrade old-template-upgrade"}, []string{"not on the project's main branch"}},
		{"on main before the version is known", "", startRefs{branches: []string{"main", "template-upgrade"}}, nil, nil},
		{"off main before the version is known", "", startRefs{branches: []string{"template-upgrade", "main", "template-upgrade/x"}},
			[]string{"git switch main", "git branch -m template-upgrade old-template-upgrade", "renaming alone is not enough"}, []string{"template-upgrade/x"}},
		{"off main, nothing in the way", "2.0.0", startRefs{branches: []string{"feature", "main"}},
			[]string{"on the branch feature", "git switch main"}, []string{"git branch -m"}},
		{"detached", "2.0.0", startRefs{branches: []string{"main"}, detached: true}, []string{"detached HEAD", "git switch main"}, nil},
		{"the new name is taken", "2.0.0", startRefs{branches: []string{"main", "template-upgrade", "old-template-upgrade", "old-template-upgrade-2/x"}},
			[]string{"git branch -m template-upgrade old-template-upgrade-3"}, nil},
		{"git fails to name main", "2.0.0", startRefs{branches: []string{"main"}, fail: 1}, []string{"bad ref store", "exit status 128"}, []string{"git switch"}},
		{"git fails to list the branches", "2.0.0", startRefs{branches: []string{"main"}, fail: 2}, []string{"bad ref store", "exit status 128"}, []string{"git branch -m"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := RequireStartable(&tc.r, "/p", tc.to)
			if len(tc.has) == 0 {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("may start, want a refusal")
			}
			for _, w := range tc.has {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("%q lacks %q", err, w)
				}
			}
			for _, w := range tc.lack {
				if strings.Contains(err.Error(), w) {
					t.Errorf("%q has %q", err, w)
				}
			}
		})
	}
}

func TestStartRefusesWhileASessionIsOpen(t *testing.T) {
	f := sessionFixture(t)
	if _, err := Start(f.opts); err != nil {
		t.Fatal(err)
	}
	_, err := Start(f.opts)
	if err == nil || !strings.Contains(err.Error(), "session to v10.0.0 is open since 2026-12-19T10:00:00Z by operator") || !strings.Contains(err.Error(), "flai upgrade abandon") {
		t.Fatalf("want a refusal naming the open session, got %v", err)
	}
}

func TestAFailedStartLeavesNothing(t *testing.T) {
	f := sessionFixture(t)
	f.opts.WriteFields = func(string) error { return errors.New("no fields today") }
	if _, err := Start(f.opts); err == nil || !strings.Contains(err.Error(), "no fields today") {
		t.Fatalf("want the WriteFields error, got %v", err)
	}
	if got := f.git(t, f.root, "branch", "--list", BranchName("10.0.0")); got != "" {
		t.Errorf("a failed start left the branch %s", got)
	}
	if _, err := os.Stat(WorktreePath(f.root)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a failed start left the worktree: %v", err)
	}
	if got := f.git(t, f.root, "worktree", "list", "--porcelain"); strings.Count(got, "worktree ") != 1 {
		t.Errorf("git still lists the worktree:\n%s", got)
	}
	if _, err := Load(f.root); !errors.Is(err, ErrNoSession) {
		t.Errorf("a failed start saved a session: %v", err)
	}
	sessionMainUnchanged(t, f)
}

func TestAbandonRemovesTheWorktreeBranchAndState(t *testing.T) {
	f := sessionFixture(t)
	if _, err := Start(f.opts); err != nil {
		t.Fatal(err)
	}
	sessionWrite(t, StatePath(f.root), "finished/v9.9.9.json", "{}\n")
	// an edit in the worktree is lost with it
	sessionWrite(t, WorktreePath(f.root), "plain.txt", "half merged\n")
	s, err := Abandon(f.runner, f.root)
	if err != nil {
		t.Fatal(err)
	}
	if s.To != "10.0.0" || s.Branch != BranchName("10.0.0") {
		t.Errorf("abandoned %+v", s)
	}
	if got := f.git(t, f.root, "branch", "--list", s.Branch); got != "" {
		t.Errorf("abandon left the branch %s", got)
	}
	if got := f.git(t, f.root, "worktree", "list", "--porcelain"); strings.Count(got, "worktree ") != 1 {
		t.Errorf("git still lists the worktree:\n%s", got)
	}
	entries, err := os.ReadDir(StatePath(f.root))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != FinishedDir {
		t.Errorf("abandon left %v in the session's folder, want only %s", entries, FinishedDir)
	}
	if _, err := Load(f.root); !errors.Is(err, ErrNoSession) {
		t.Errorf("after abandon Load answers %v, want ErrNoSession", err)
	}
	sessionMainUnchanged(t, f)
	if _, err := Abandon(f.runner, f.root); !errors.Is(err, ErrNoSession) {
		t.Errorf("a second abandon answers %v, want ErrNoSession", err)
	}
	// a new start succeeds once the session is gone
	if _, err := Start(f.opts); err != nil {
		t.Errorf("start after abandon: %v", err)
	}
}

func TestRefreshSendsAChangedApprovedFileBackToPending(t *testing.T) {
	wt := t.TempDir()
	sessionWrite(t, wt, "same.txt", "approved\n")
	sessionWrite(t, wt, "edited.txt", "edited since\n")
	approved := func(path, hash string) File {
		return File{Path: path, Class: Conflict, Status: StatusApproved, ApprovedHash: hash, ApprovedBy: "operator", ApprovedAt: "2026-12-19T10:00:00Z"}
	}
	s := &Session{Worktree: wt}
	s.Files = []File{
		approved("same.txt", lock.Hash([]byte("approved\n"))),
		approved("edited.txt", lock.Hash([]byte("approved\n"))),
		// approved absent and still absent
		approved("removed.txt", ""),
		// approved absent, then written
		approved("recreated.txt", ""),
		// approved present, then deleted
		approved("deleted.txt", lock.Hash([]byte("was here\n"))),
		{Path: "pending.txt", Class: Add, Status: StatusPending},
	}
	sessionWrite(t, wt, "recreated.txt", "back\n")
	if !s.Refresh() {
		t.Fatal("Refresh reported no change")
	}
	for path, want := range map[string]string{"same.txt": StatusApproved, "removed.txt": StatusApproved, "edited.txt": StatusPending, "recreated.txt": StatusPending, "deleted.txt": StatusPending, "pending.txt": StatusPending} {
		f := s.File(path)
		if f.Status != want {
			t.Errorf("%s: %s, want %s", path, f.Status, want)
		}
		if want == StatusPending && (f.ApprovedHash != "" || f.ApprovedBy != "" || f.ApprovedAt != "") {
			t.Errorf("%s went back to pending but kept its approval: %+v", path, f)
		}
	}
	if s.Refresh() {
		t.Error("a second Refresh reported a change")
	}
	if s.File("absent.txt") != nil {
		t.Error("File found a path the session does not hold")
	}
}

func TestSaveAndLoadRoundTripASession(t *testing.T) {
	root := t.TempDir()
	if _, err := Load(root); !errors.Is(err, ErrNoSession) {
		t.Fatalf("Load with no session: %v, want ErrNoSession", err)
	}
	s := &Session{
		From:          "1.0.0",
		To:            "1.1.0",
		Ref:           "v1.1.0",
		Repo:          "https://example.com/t.git",
		Branch:        BranchName("1.1.0"),
		Worktree:      WorktreePath(root),
		StartCommit:   "abc",
		AppliedCommit: "def",
		StartedBy:     "operator",
		StartedAt:     "2026-12-19T10:00:00Z",
		BaseReason:    LocalTemplate,
	}
	s.Files = []File{
		{Path: "a.md", Class: Merge, Status: StatusApproved, HasBase: true, ApprovedHash: "h", ApprovedBy: "operator", ApprovedAt: "2026-12-19T11:00:00Z"},
		{Path: "b.md", Class: Remove, Status: StatusPending},
	}
	if err := Save(root, s); err != nil {
		t.Fatal(err)
	}
	back, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, s) {
		t.Errorf("round trip: %+v, want %+v", back, s)
	}
	raw := sessionRead(t, StatePath(root), SessionFile)
	for _, key := range []string{`"start_commit"`, `"applied_commit"`, `"base_rendered"`, `"has_base"`, `"approved_hash"`} {
		if !strings.Contains(raw, key) {
			t.Errorf("session.json lacks %s:\n%s", key, raw)
		}
	}
	sessionWrite(t, StatePath(root), "finished/v1.0.0.json", "{}\n")
	sessionWrite(t, StatePath(root), "template/a.md", "t\n")
	if err := Clear(root); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(StatePath(root))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != FinishedDir {
		t.Errorf("Clear left %v, want only %s", entries, FinishedDir)
	}
	if _, err := Load(root); !errors.Is(err, ErrNoSession) {
		t.Errorf("Load after Clear: %v, want ErrNoSession", err)
	}
}

func TestBranchNameHasOneV(t *testing.T) {
	for _, to := range []string{"1.2.3", "v1.2.3"} {
		if got := BranchName(to); got != "template-upgrade/v1.2.3" {
			t.Errorf("BranchName(%q) = %q", to, got)
		}
	}
	if got := AppliedSubject("v1.2.3"); got != "chore: apply template v1.2.3 as flai upgrade --replace-all applies it" {
		t.Errorf("AppliedSubject = %q", got)
	}
}
