package kluster

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
)

// I-0528, ADR-0423, with git itself: a story branch deployed at a commit and
// rebased over a commit of main that changed only wip/ is still deployed at
// its head, not at the exact head; rebased over code of main's it is not, and
// the code is named; and a commit git does not have is not at the head.
func TestAtHeadAfterARealRebase(t *testing.T) {
	if testing.Short() {
		t.Skip("runs git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	gittest.Identity(t, "t", "t@example.com")
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := execx.System{}.Run(root, "git", args...)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(out)
	}
	commit := func(path string) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(path+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", "-A")
		git("commit", "-q", "-m", "add "+path)
	}
	rebased := func() string {
		t.Helper()
		git("checkout", "-q", "story/S-0662")
		git("rebase", "-q", "main")
		return git("rev-parse", "HEAD")
	}

	git("init", "-q", "-b", "main")
	commit("app/main.go")
	git("checkout", "-q", "-b", "story/S-0662")
	commit("app/story.go")
	deployed := git("rev-parse", "HEAD")

	git("checkout", "-q", "main")
	commit("wip/kanban/board.md")
	head := rebased()
	if head == deployed {
		t.Fatal("the rebase moved nothing")
	}
	if j, err := AtHead(execx.System{}, root, evManifest(), deployed, head); err != nil || !j.AtHead || j.Exact || j.Why != "" {
		t.Errorf("rebased over wip/ alone: %+v, %v; want it at the head, not exactly", j, err)
	}

	git("checkout", "-q", "main")
	commit("app/other.go")
	head = rebased()
	if j, err := AtHead(execx.System{}, root, evManifest(), deployed, head); err != nil || j.AtHead || !slices.Equal(j.Outside, []string{"app/other.go"}) {
		t.Errorf("rebased over code: %+v, %v; want it not at the head for app/other.go", j, err)
	}
	if j, err := AtHead(execx.System{}, root, evManifest(), strings.Repeat("1", 40), head); err != nil || j.AtHead || !strings.Contains(j.Why, "git no longer has 111111111111") {
		t.Errorf("a commit git does not have: %+v, %v; want it not at the head, with no error", j, err)
	}
}
