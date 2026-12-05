package hostapi

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
)

// lsFiles is a git that answers ls-files with the paths it holds, as git
// does with -z, and records the arguments it was run with.
type lsFiles struct {
	paths []string
	err   error
	dir   string
	args  []string
}

func (g *lsFiles) Run(dir, _ string, args ...string) (string, error) {
	g.dir, g.args = dir, args
	return strings.Join(g.paths, "\x00") + "\x00", g.err
}

func (g *lsFiles) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (g *lsFiles) LookPath(name string) (string, error) { return name, nil }

// The repository's files as git lists them for the completion tests.
var listedPaths = []string{
	"README.md",
	"flai/Changes.md",
	"flai/cmd/hostapi.go",
	"flai/cmd/main.go",
	"flai/cmd/sub/deep.go",
	"flai/config/x.yaml",
	"flai/go.mod",
	"flaiover/package.json",
}

func paths(c PathCompletion) []string {
	out := []string{}
	for _, e := range c.Entries {
		out = append(out, e.Path)
	}
	return out
}

// S-0872: an entry is one level below the prefix's folder, its next segment
// starting with the rest of the prefix whatever its case: folders first,
// each ending in a slash, then files, each group by name.
func TestCompletePathsOffersTheNextSegmentFoldersFirst(t *testing.T) {
	for _, c := range []struct {
		prefix string
		want   []string
	}{
		{"", []string{"flai/", "flaiover/", "README.md"}},
		{"fl", []string{"flai/", "flaiover/"}},
		{"flai/c", []string{"flai/cmd/", "flai/config/", "flai/Changes.md"}},
		{"flai/C", []string{"flai/cmd/", "flai/config/", "flai/Changes.md"}},
		{"FLAI/c", []string{}},
		{"flai/", []string{"flai/cmd/", "flai/config/", "flai/Changes.md", "flai/go.mod"}},
		{"flai/cmd/hostapi", []string{"flai/cmd/hostapi.go"}},
		{"flai/cmd/", []string{"flai/cmd/sub/", "flai/cmd/hostapi.go", "flai/cmd/main.go"}},
		{"flai/cmd/hostapi.go/", []string{}},
		{"nowhere/x", []string{}},
	} {
		folder, partial, e := splitPrefix(c.prefix)
		if e != nil {
			t.Fatalf("%q: %+v", c.prefix, e)
		}
		got := completePaths(listedPaths, c.prefix, folder, partial, completeLimit)
		if !slices.Equal(paths(got), c.want) || got.Truncated || got.Prefix != c.prefix {
			t.Errorf("%q: %v truncated %v prefix %q, want %v", c.prefix, paths(got), got.Truncated, got.Prefix, c.want)
		}
		for _, e := range got.Entries {
			if e.Dir != strings.HasSuffix(e.Path, "/") {
				t.Errorf("%q: %+v: a folder, and only a folder, ends in a slash", c.prefix, e)
			}
		}
	}
}

// S-0872: no more entries than the limit, and truncated says more matched.
func TestCompletePathsStopsAtTheLimit(t *testing.T) {
	got := completePaths(listedPaths, "flai/", "flai", "", 2)
	if !slices.Equal(paths(got), []string{"flai/cmd/", "flai/config/"}) || !got.Truncated {
		t.Errorf("limit 2: %v truncated %v", paths(got), got.Truncated)
	}
	got = completePaths(listedPaths, "flai/", "flai", "", 4)
	if len(got.Entries) != 4 || got.Truncated {
		t.Errorf("limit 4, four match: %v truncated %v", paths(got), got.Truncated)
	}
}

// S-0872: a prefix that is absolute, leaves the repository, or holds a NUL
// or a backslash is a bad argument, refused before git runs.
func TestPathsCompleteRefusesAPrefixOutsideTheRepository(t *testing.T) {
	p := channel.Project{Key: "harbour", Root: t.TempDir()}
	for _, prefix := range []string{`../x`, `/etc`, `flai/../../x`, `..`, `flai/..`, `flai\\cmd`, `flai\u0000x`} {
		var into PathCompletion
		e := call(t, p, "paths.complete", `{"prefix":"`+prefix+`"}`, &into)
		if e == nil || e.Code != channel.CodeInvalidParams {
			t.Errorf("%q: %+v, want it refused as invalid params", prefix, e)
		}
	}
	for _, prefix := range []string{"", "flai/c", "a..b/c", "./flai", "flai//c"} {
		if _, _, e := splitPrefix(prefix); e != nil {
			t.Errorf("%q refused: %+v", prefix, e)
		}
	}
}

// S-0872: the paths come from git ls-files in the project's root, tracked
// and untracked but not ignored, scoped to the prefix's folder and with the
// pathspec taken literally.
func TestListPathsAsksGitForTheFolder(t *testing.T) {
	g := &lsFiles{paths: []string{"flai/cmd/hostapi.go", "flai/go.mod"}}
	got, err := listPaths(g, "/repo", "flai")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"--literal-pathspecs", "ls-files", "--cached", "--others", "--exclude-standard", "-z", "--", "flai/"}
	if g.dir != "/repo" || !slices.Equal(g.args, want) || !slices.Equal(got, g.paths) {
		t.Errorf("ran in %s with %v, listed %v", g.dir, g.args, got)
	}
	if _, err := listPaths(g, "/repo", ""); err != nil || slices.Contains(g.args, "--") {
		t.Errorf("the root: ran with %v: %v", g.args, err)
	}
	g.err = errors.New("not a git repository")
	if _, err := listPaths(g, "/repo", "flai"); err == nil || !strings.Contains(err.Error(), "git ls-files") {
		t.Errorf("git failing: %v", err)
	}
}

// S-0872, with real git: an untracked file is offered, an ignored folder
// never is, and the answer names no path on the host.
func TestPathsCompleteListsWhatGitWouldAdd(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	gittest.Identity(t, "Olive Owner", "olive@example.com")
	root := t.TempDir()
	for rel, content := range map[string]string{
		".gitignore":          "build/\n",
		"flai/Changes.md":     "# changes\n",
		"flai/cmd/hostapi.go": "package cmd\n",
		"flai/cmd/main.go":    "package main\n",
	} {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "fixture")
	for rel, content := range map[string]string{"flai/cmd/new.go": "package cmd\n", "flai/build/out.go": "package out\n"} {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p := channel.Project{Key: "harbour", Root: root}
	ask := func(params string) PathCompletion {
		t.Helper()
		var got PathCompletion
		if e := call(t, p, "paths.complete", params, &got); e != nil {
			t.Fatalf("%s: %+v", params, e)
		}
		return got
	}
	if got := ask(`{"prefix":"flai/C"}`); !reflect.DeepEqual(got, PathCompletion{Prefix: "flai/C", Entries: []PathEntry{
		{Path: "flai/cmd/", Dir: true}, {Path: "flai/Changes.md"}}}) {
		t.Errorf("flai/C: %+v", got)
	}
	if got := ask(`{"prefix":"flai/"}`); slices.Contains(paths(got), "flai/build/") {
		t.Errorf("the ignored folder is offered: %v", paths(got))
	}
	if got := ask(`{"prefix":"flai/cmd/"}`); !slices.Equal(paths(got), []string{"flai/cmd/hostapi.go", "flai/cmd/main.go", "flai/cmd/new.go"}) {
		t.Errorf("flai/cmd/: %v, want the untracked new.go among them", paths(got))
	}
	if got := ask(`{"prefix":"flai/cmd/hostapi"}`); !slices.Equal(paths(got), []string{"flai/cmd/hostapi.go"}) {
		t.Errorf("flai/cmd/hostapi: %v", paths(got))
	}
	if got := ask(`{"prefix":"flai/cmd/","limit":2}`); len(got.Entries) != 2 || !got.Truncated {
		t.Errorf("limit 2: %+v", got)
	}
	if got := ask(`{"prefix":""}`); !slices.Equal(paths(got), []string{"flai/", ".gitignore"}) {
		t.Errorf("the root: %v", paths(got))
	}
}
