package storygit

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// I-0469: the files that name a word as a whole word are listed, sorted, and
// a file that names it only inside a longer word, or that lies under a folder
// flai writes, is not.
func TestFilesNamingListsTheFilesThatNameAWholeWord(t *testing.T) {
	r, dir := execx.Runner(execx.System{}), gitRepo(t)
	writeText(t, dir, "cli/b.go", "x := m.providers\n")
	writeText(t, dir, "cli/a.go", "// the providers map\n")
	writeText(t, dir, "cli/c.go", "x := providersMap\n")
	writeText(t, dir, "untracked.go", "providers\n")
	writeText(t, dir, "wip/agents/S-0001.md", "providers\n")
	writeText(t, dir, "design/issues/I-0001-a.md", "providers\n")
	writeText(t, dir, "design/digest/D-0001-a.md", "providers\n")
	writeText(t, dir, "design/system/a.md", "the `providers` key\n")
	git(t, dir, "add", "cli", "wip", "design")
	git(t, dir, "commit", "-q", "-m", "feat: files")
	repo := &workitem.Repo{Root: dir, MainRoot: dir, Manifest: manifest.Manifest{Layout: map[string]string{"wip": "wip", "design": "design"}}}

	got, err := FilesNaming(r, repo, []string{"providers", "nowhere"})
	if err != nil {
		t.Fatal(err)
	}
	want := []Refs{
		{Word: "providers", Files: []string{"cli/a.go", "cli/b.go", "design/system/a.md"}},
		{Word: "nowhere", Files: []string{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("files naming = %v, want %v", got, want)
	}
}

// A project in a folder of a larger repository searches only its own files,
// named from its root.
func TestFilesNamingKeepsToTheProjectsFolder(t *testing.T) {
	r, dir := execx.Runner(execx.System{}), gitRepo(t)
	writeText(t, dir, "proj/cli/a.go", "providers\n")
	writeText(t, dir, "proj/wip/x.md", "providers\n")
	writeText(t, dir, "outside.go", "providers\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "feat: files")
	sub := filepath.Join(dir, "proj")
	repo := &workitem.Repo{Root: sub, MainRoot: sub, Manifest: manifest.Manifest{Layout: map[string]string{"wip": "wip/"}}}
	got, err := FilesNaming(r, repo, []string{"providers"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []Refs{{Word: "providers", Files: []string{"cli/a.go"}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("files naming = %v, want %v", got, want)
	}
}

func TestFilesNamingFails(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	dir := t.TempDir()
	repo := &workitem.Repo{Root: dir, Manifest: manifest.Manifest{Layout: map[string]string{"wip": "wip"}}}
	if got, err := FilesNaming(execx.System{}, repo, []string{"providers"}); err == nil || got != nil || !strings.Contains(err.Error(), `cannot list the files that name "providers" in `+dir) {
		t.Errorf("not a repository: %v %v", got, err)
	}
	if _, err := FilesNaming(execx.System{}, repo, []string{" "}); err == nil || !strings.Contains(err.Error(), "empty word") {
		t.Errorf("empty word: %v", err)
	}
}

// writeText writes content to rel under dir, making its folders.
func writeText(t *testing.T, dir, rel, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(rel)), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, dir, rel, content)
}
