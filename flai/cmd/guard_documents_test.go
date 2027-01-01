package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/guard"
)

// S-1131, I-0624, ADR-0434: with edit_documents on in the manifest, flai
// guard lets the assistant's save through, and the save itself writes the
// document and commits it alone on main; the guard takes the design and docs
// folders from the manifest, and refuses the same save in a story's worktree.
func TestGuardLetsTheAssistantSaveADocumentWhichIsCommittedOnMain(t *testing.T) {
	gittest.Identity(t, "Test", "test@example.com")
	root := tempProject(t)
	manifest := filepath.Join(root, "system-flow.yaml")
	data, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, []byte(strings.Replace(string(data), "design: design", "design: plans", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	appendToManifest(t, root, "roles:\n  assistant:\n    permissions:\n      edit_documents: true\n")
	const old = "# Overview\n\nWhat it is.\n"
	for _, name := range []string{"plans/system/overview.md", "plans/workflows/README.md"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(old), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		out, err := (execx.System{}).Run(root, "git", args...)
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(out)
	}
	if _, err := (execx.System{}).Run(root, "git", "init", "-q", "-b", "main"); err != nil {
		t.Skip("git not installed")
	}
	git("add", "-A")
	git("commit", "-q", "-m", "start")
	start := git("rev-parse", "main")

	t.Setenv("FLAI_ROLE", "assist")
	t.Setenv(guard.AllowEnv, "")
	t.Setenv(guard.ImportRootsEnv, "")
	t.Setenv("CLAUDE_PROJECT_DIR", root)
	guarded := func(dir, command string) (string, int) {
		t.Helper()
		in, err := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": command}})
		if err != nil {
			t.Fatal(err)
		}
		_, errOut, code := runStdin(t, dir, string(in), "guard")
		return errOut, code
	}

	save := []string{"doc", "save", "plans/system/overview.md", "--hash", docedit.Hash(old), "--message", "say more"}
	command := "flai doc save plans/system/overview.md --hash " + docedit.Hash(old) + " --message 'say more' < /tmp/new.md"
	if errOut, code := guarded(root, command); code != 0 || errOut != "" {
		t.Fatalf("the guard refuses the save: code %d, %s", code, errOut)
	}
	const revised = "# Overview\n\nWhat it is, and that system-flow.yaml names it.\n"
	if out, errOut, code := runStdin(t, root, revised, save...); code != 0 {
		t.Fatalf("the save: code %d, %s%s", code, out, errOut)
	}
	if got := git("rev-list", "--count", start+"..main"); got != "1" {
		t.Errorf("%s commits on main after the save, want 1", got)
	}
	if got := git("show", "--name-only", "--format=", "main"); got != "plans/system/overview.md" {
		t.Errorf("the save's commit holds %q", got)
	}
	if got := git("show", "main:plans/system/overview.md"); got != strings.TrimSpace(revised) {
		t.Errorf("main holds %q", got)
	}
	if got := git("status", "--porcelain"); got != "" {
		t.Errorf("the save leaves %q", got)
	}

	worktree := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	git("worktree", "add", "-q", "-b", "story/S-0001", worktree)
	for _, c := range []struct{ project, dir, command, err string }{
		{root, root, "flai doc save plans/workflows/README.md < /tmp/new.md", "is under plans/workflows/, which holds the role files"},
		{root, root, "flai doc save design/system/overview.md < /tmp/new.md", "is under neither the design folder, plans/, nor the docs folder, docs/"},
		{root, root, "cd " + worktree + " && " + command, "the line may run in another folder than the project's root"},
		{root, worktree, command, "begins with cd " + root + " &&"},
		{"", worktree, command, "is a story's worktree"},
		{root, root, "flai serve enable push", "host configuration"},
	} {
		t.Setenv("CLAUDE_PROJECT_DIR", c.project)
		if errOut, code := guarded(c.dir, c.command); code != 2 || !strings.Contains(errOut, c.err) {
			t.Errorf("in %s, started in %q, %s: code %d, %q, want %q", c.dir, c.project, c.command, code, errOut, c.err)
		}
	}
}
