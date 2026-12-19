package upgrade

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/lock"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/template"
)

// baseApplied is when the project in the base tests was rendered.
var baseApplied = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// baseFixture is a git template remote with releases v1.0.0 and v1.1.0 on
// main, the work tree that pushes to it, and a project rendered at v1.0.0.
type baseFixture struct {
	remote string // file:// URL of the bare remote
	work   string // the template's work tree
	root   string // the project
	mf     manifest.Manifest
	lk     *lock.Lock
	git    func(dir string, args ...string)
}

// writeTemplate writes a template at version into dir: README and team.txt
// use variables, dated.txt the render date, plain.txt none.
func writeTemplate(t *testing.T, dir, version, plain string) {
	t.Helper()
	files := map[string]string{
		template.ManifestFile: "version: " + version + "\nvariables:\n  - name: project_name\n    required: true\n  - name: team\n    default: core\n",
		"root/README.md.tmpl": "# {{ .project_name }} " + version + "\n",
		"root/team.txt.tmpl":  "team {{ .team }}\n",
		"root/dated.txt.tmpl": "rendered {{ .today }}\n",
		"root/plain.txt":      plain,
	}
	for rel, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func newBaseFixture(t *testing.T) baseFixture {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: needs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	gittest.Identity(t, "t", "t@t")
	f := baseFixture{work: t.TempDir(), root: t.TempDir()}
	f.git = func(dir string, args ...string) {
		t.Helper()
		if out, err := (execx.System{}).Run(dir, "git", args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	bare := filepath.Join(t.TempDir(), "t.git")
	f.remote = "file://" + bare
	f.git("", "init", "-q", "--bare", "-b", "main", bare)
	f.git(f.work, "init", "-q", "-b", "main")
	f.git(f.work, "remote", "add", "origin", f.remote)

	writeTemplate(t, f.work, "1.0.0", "plain one\n")
	f.git(f.work, "add", "-A")
	f.git(f.work, "commit", "-q", "-m", "one")
	f.git(f.work, "tag", "v1.0.0")

	m, err := template.LoadManifest(f.work)
	if err != nil {
		t.Fatal(err)
	}
	f.mf = manifest.Manifest{Name: "p", Key: "p", Description: "d"}
	src := template.Source{Repo: f.remote, Ref: "main"}
	res, err := template.Render(m, f.work, f.root, template.Options{
		Vars:   map[string]any{"project_name": "p", "team": "billing"},
		Source: src,
		Now:    baseApplied,
	})
	if err != nil {
		t.Fatal(err)
	}
	f.lk = &lock.Lock{
		Template: lock.Template{Repo: f.remote, Ref: "main", Version: "1.0.0", Applied: baseApplied.Format("2006-01-02T15:04:05Z")},
		Files:    res.Hashes,
		Vars:     map[string]string{"project_name": "p", "team": "billing"},
	}

	writeTemplate(t, f.work, "1.1.0", "plain two\n")
	f.git(f.work, "commit", "-q", "-am", "two")
	f.git(f.work, "tag", "v1.1.0")
	f.git(f.work, "push", "-q", "origin", "main", "v1.0.0", "v1.1.0")
	return f
}

func (f baseFixture) render(t *testing.T, lk *lock.Lock) *Base {
	t.Helper()
	b, err := RenderBase(execx.System{}, f.root, t.TempDir(), f.mf, lk)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRenderBaseRendersTheLocksVersionWithItsVariables(t *testing.T) {
	f := newBaseFixture(t)
	out, err := (execx.System{}).Run(f.work, "git", "rev-parse", "v1.0.0^{commit}")
	if err != nil {
		t.Fatal(err)
	}
	commit := strings.TrimSpace(out)
	// a branch and the default branch render at the release tag of the lock's version
	for ref, at := range map[string]string{"main": "v1.0.0", "v1.0.0": "v1.0.0", "": "v1.0.0", commit: commit} {
		lk := *f.lk
		lk.Template.Ref = ref
		b := f.render(t, &lk)
		if !b.Rendered() || b.Version != "1.0.0" || b.Ref != at {
			t.Fatalf("lock ref %q: want the base rendered at %s, got %+v", ref, at, b)
		}
		want := map[string]string{
			"README.md": "# p 1.0.0\n",
			"team.txt":  "team billing\n",
			"dated.txt": "rendered 2026-01-02\n",
			"plain.txt": "plain one\n",
		}
		for rel, body := range want {
			got, ok := b.File(rel)
			if !ok || string(got) != body {
				t.Errorf("lock ref %q: base %s = %q, %v; want %q (%s)", ref, rel, got, ok, body, b.FileReason(rel))
			}
			if r := b.FileReason(rel); r != "" {
				t.Errorf("lock ref %q: %s has a base, yet its reason is %q", ref, rel, r)
			}
		}
	}
}

func TestRenderBaseLeavesAFileWhoseRenderDiffersFromTheLockWithoutABase(t *testing.T) {
	f := newBaseFixture(t)
	lk := *f.lk
	lk.Files = map[string]string{}
	for k, v := range f.lk.Files {
		lk.Files[k] = v
	}
	lk.Files["plain.txt"] = lock.Hash([]byte("something else\n"))
	delete(lk.Files, "team.txt")
	lk.Vars = map[string]string{} // team takes its default, core
	b := f.render(t, &lk)
	if !b.Rendered() {
		t.Fatalf("want a base, got reason %q", b.Reason)
	}
	if _, ok := b.File("README.md"); !ok {
		t.Errorf("README.md should have a base: %s", b.FileReason("README.md"))
	}
	if _, ok := b.File("plain.txt"); ok || !strings.Contains(b.FileReason("plain.txt"), "renders it differently") {
		t.Errorf("plain.txt: want no base, as its render differs from the lock; reason %q", b.FileReason("plain.txt"))
	}
	if _, ok := b.File("team.txt"); ok || !strings.Contains(b.FileReason("team.txt"), "records no hash") {
		t.Errorf("team.txt: want no base, as the lock has no hash for it; reason %q", b.FileReason("team.txt"))
	}
	if _, ok := b.File("absent.txt"); ok || !strings.Contains(b.FileReason("absent.txt"), "does not render it") {
		t.Errorf("absent.txt: want no base; reason %q", b.FileReason("absent.txt"))
	}

	lk.Files["team.txt"] = f.lk.Files["team.txt"]
	if b := f.render(t, &lk); b.FileReason("team.txt") == "" {
		t.Error("team.txt rendered with its default core should differ from the lock's billing")
	}
}

func TestRenderBaseSaysWhyNoBaseWasRendered(t *testing.T) {
	f := newBaseFixture(t)
	check := func(name string, lk *lock.Lock, want string) {
		t.Helper()
		b := f.render(t, lk)
		if b.Rendered() || b.Reason != want {
			t.Errorf("%s: want reason %q, got %q", name, want, b.Reason)
		}
		if _, ok := b.File("README.md"); ok || !strings.Contains(b.FileReason("README.md"), want) {
			t.Errorf("%s: README.md should have no base, reason %q", name, b.FileReason("README.md"))
		}
	}
	check("no lock", nil, NoLock)

	local := *f.lk
	local.Template.Repo = f.work
	check("local template", &local, LocalTemplate)

	f.git(f.work, "push", "-q", "origin", ":refs/tags/v1.0.0")
	tag := *f.lk
	tag.Template.Ref = "v1.0.0"
	check("tag gone", &tag, RefGone)
	// main moved on to 1.1.0 and no release tag holds 1.0.0 any longer
	check("branch moved on", f.lk, RefGone)
	branch := *f.lk
	branch.Template.Ref = "gone"
	check("branch gone", &branch, RefGone)
}
