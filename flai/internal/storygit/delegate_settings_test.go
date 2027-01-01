package storygit

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const delegateYAML = `name: demo
roles:
  assistant:
    after: 1h
  delegate:
    after: 30m
    permissions:
      spend: false
`

// delegateRepo is a repository whose main has text as its manifest, none when
// it is empty, with the branch of S-0001 checked out from it. Integration: it
// runs real git.
func delegateRepo(t *testing.T, text string) *workitem.Repo {
	t.Helper()
	gittest.Identity(t, "t", "t@t")
	dir := gitRepo(t)
	if text != "" {
		commitManifest(t, dir, text)
	}
	git(t, dir, "branch", Branch("S-0001"))
	return &workitem.Repo{Root: dir, MainRoot: dir}
}

// commitManifest commits text as the manifest on the branch checked out.
func commitManifest(t *testing.T, dir, text string) {
	t.Helper()
	write(t, dir, manifest.File, text)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "chore: change the manifest")
}

// onStory runs change with the story's branch checked out, then goes back to
// main.
func onStory(t *testing.T, dir string, change func()) {
	t.Helper()
	git(t, dir, "checkout", "-q", Branch("S-0001"))
	change()
	git(t, dir, "checkout", "-q", "main")
}

// gitCounter is real git, and notes each command it is given.
type gitCounter struct {
	execx.System
	ran []string
}

func (c *gitCounter) Run(dir, name string, args ...string) (string, error) {
	c.ran = append(c.ran, strings.Join(args, " "))
	return c.System.Run(dir, name, args...)
}

func (c *gitCounter) RunInput(dir, name, input string, args ...string) (string, error) {
	c.ran = append(c.ran, strings.Join(args, " "))
	return c.System.RunInput(dir, name, input, args...)
}

func TestDelegateSettingsChangedReadsTheStorysCommit(t *testing.T) {
	const after, spend = "roles.delegate.after", "roles.delegate.permissions.spend"
	commit := func(text string) func(*testing.T, string) {
		return func(t *testing.T, dir string) { commitManifest(t, dir, text) }
	}
	for _, tc := range []struct {
		name   string
		main   string
		change func(t *testing.T, dir string)
		want   []string
	}{
		{"a key changed", delegateYAML, commit(strings.Replace(delegateYAML, "spend: false", "spend: true", 1)), []string{spend}},
		{"a key added", delegateYAML, commit(delegateYAML + "      design: true\n"), []string{"roles.delegate.permissions.design"}},
		{"a key removed", delegateYAML, commit(strings.Replace(delegateYAML, "    after: 30m\n", "", 1)), []string{after}},
		{"another role changed", delegateYAML, commit(strings.Replace(delegateYAML, "after: 1h", "after: 2h", 1)), nil},
		{"a comment and blank lines added", delegateYAML, commit("\n\n# settings\n" + delegateYAML + "\n\n"), nil},
		{"the file added", "", commit(delegateYAML), []string{after, spend}},
		{"no file on either side", "", func(t *testing.T, dir string) { commitFiles(t, dir, "feat: [S-0001] b", "b.md") }, nil},
		{"the file emptied", delegateYAML, commit(""), []string{after, spend}},
		{"the file deleted", delegateYAML, func(t *testing.T, dir string) {
			git(t, dir, "rm", "-q", manifest.File)
			git(t, dir, "commit", "-q", "-m", "chore: delete it")
		}, []string{after, spend}},
		{"the file renamed", delegateYAML, func(t *testing.T, dir string) {
			git(t, dir, "mv", manifest.File, "other.yaml")
			git(t, dir, "commit", "-q", "-m", "chore: rename it")
		}, []string{after, spend}},
		{"changed and changed back", delegateYAML, func(t *testing.T, dir string) {
			commitManifest(t, dir, "name: demo\n")
			commitManifest(t, dir, delegateYAML)
		}, nil},
		// What the runner trims from git's output is part of the value here.
		{"only the line ends at the file's end", "roles:\n  delegate:\n    note: |+\n      a\n", commit("roles:\n  delegate:\n    note: |+\n      a\n\n\n"), []string{"roles.delegate.note"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := delegateRepo(t, tc.main)
			onStory(t, repo.MainRoot, func() { tc.change(t, repo.MainRoot) })
			got, err := DelegateSettingsChanged(execx.System{}, repo, "S-0001", Branch("S-0001"))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// What the operator changes on main after the branch left it is no change of
// the story's, and neither is it once the branch is rebased onto it, whether
// or not the story changes the file itself.
func TestDelegateSettingsChangedLeavesOutWhatMainChanged(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, dir string)
		want   []string
	}{
		{"a story that leaves the file alone", func(t *testing.T, dir string) {
			commitFiles(t, dir, "feat: [S-0001] b", "b.md")
		}, nil},
		{"a story that changes another setting", func(t *testing.T, dir string) {
			commitManifest(t, dir, strings.Replace(delegateYAML, "name: demo", "name: other", 1))
		}, nil},
		{"a story that changes another key of the block", func(t *testing.T, dir string) {
			commitManifest(t, dir, strings.Replace(delegateYAML, "after: 30m", "after: 2h", 1))
		}, []string{"roles.delegate.after"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Lines between the settings, so that the rebase has no conflict.
			spaced := func(s string) string { return strings.ReplaceAll(s, "    permissions:", "\n\n\n\n    permissions:") }
			repo := delegateRepo(t, spaced(delegateYAML))
			dir := repo.MainRoot
			onStory(t, dir, func() {
				tc.change(t, dir)
				if data, err := os.ReadFile(filepath.Join(dir, manifest.File)); err != nil {
					t.Fatal(err)
				} else if text := string(data); text != spaced(delegateYAML) {
					write(t, dir, manifest.File, spaced(text))
					git(t, dir, "commit", "-q", "-a", "--amend", "--no-edit")
				}
			})
			commitManifest(t, dir, strings.Replace(spaced(delegateYAML), "spend: false", "spend: true", 1))

			check := func(when string) {
				t.Helper()
				got, err := DelegateSettingsChanged(execx.System{}, repo, "S-0001", Branch("S-0001"))
				if err != nil {
					t.Fatalf("%s: %v", when, err)
				}
				if !slices.Equal(got, tc.want) {
					t.Errorf("%s: got %q, want %q", when, got, tc.want)
				}
			}
			check("before the rebase")
			onStory(t, dir, func() { git(t, dir, "rebase", "-q", "main") })
			check("after the rebase")
		})
	}
}

// A project in a folder of a larger repository has its manifest there, and
// not at the repository's root.
func TestDelegateSettingsChangedKeepsToTheProjectsFolder(t *testing.T) {
	repo := delegateRepo(t, "")
	dir := repo.MainRoot
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	commitManifest(t, sub, delegateYAML)
	git(t, dir, "branch", "-f", Branch("S-0001"))
	onStory(t, dir, func() {
		commitManifest(t, dir, "roles: {delegate: {schedule: daily}}\n")
		commitManifest(t, sub, strings.Replace(delegateYAML, "30m", "1h", 1))
	})
	got, err := DelegateSettingsChanged(execx.System{}, &workitem.Repo{Root: sub, MainRoot: sub}, "S-0001", Branch("S-0001"))
	if want := []string{"roles.delegate.after"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q and %v, want %q", got, err, want)
	}
}

// A story that leaves the file alone costs no read of its contents.
func TestDelegateSettingsChangedReadsNothingWhenTheFileIsTheSame(t *testing.T) {
	repo := delegateRepo(t, delegateYAML)
	onStory(t, repo.MainRoot, func() { commitFiles(t, repo.MainRoot, "feat: [S-0001] b", "b.md") })
	r := &gitCounter{}
	got, err := DelegateSettingsChanged(r, repo, "S-0001", Branch("S-0001"))
	if err != nil || len(got) != 0 {
		t.Fatalf("got %q and %v, want nothing", got, err)
	}
	if last := r.ran[len(r.ran)-1]; !strings.HasPrefix(last, "diff-tree ") {
		t.Errorf("the last git command is %q, want the comparison of the trees; all: %q", last, r.ran)
	}
}

func TestDelegateSettingsChangedFailsOnWhatItCannotRead(t *testing.T) {
	changed := strings.Replace(delegateYAML, "30m", "1h", 1)
	const broken = "roles: {delegate: {after: 1h}\n"
	branch := Branch("S-0001")
	for _, tc := range []struct {
		name        string
		main, story string
		commit      string
		want        string
	}{
		{"the story's version is not valid YAML", delegateYAML, broken, branch, "the version after: system-flow.yaml does not parse"},
		{"the merge base's version is not valid YAML", broken, delegateYAML, branch, "the version before: system-flow.yaml does not parse"},
		{"no such commit", delegateYAML, changed, strings.Repeat("1", 40), "git finds no commit 1111"},
		{"no such branch", delegateYAML, changed, "story/S-0002", "git finds no commit story/S-0002"},
		{"an option as the commit", delegateYAML, changed, "--all", `"--all" names no commit`},
		{"no commit", delegateYAML, changed, "", `"" names no commit`},
		{"all but a commit", delegateYAML, changed, "^" + branch, "is not one commit"},
		{"a range", delegateYAML, changed, "main.." + branch, "git finds no commit main.."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := delegateRepo(t, tc.main)
			onStory(t, repo.MainRoot, func() { commitManifest(t, repo.MainRoot, tc.story) })
			got, err := DelegateSettingsChanged(execx.System{}, repo, "S-0001", tc.commit)
			if err == nil || got != nil {
				t.Fatalf("got %q and %v, want an error", got, err)
			}
			if !strings.Contains(err.Error(), "S-0001") || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %q, want the story and %q", err, tc.want)
			}
		})
	}

	t.Run("no repository", func(t *testing.T) {
		for _, root := range []string{"", t.TempDir()} {
			if got, err := DelegateSettingsChanged(execx.System{}, &workitem.Repo{MainRoot: root}, "S-0001", branch); err == nil {
				t.Errorf("root %q: got %q and no error", root, got)
			}
		}
	})

	t.Run("no history in common", func(t *testing.T) {
		repo := delegateRepo(t, delegateYAML)
		git(t, repo.MainRoot, "checkout", "-q", "--orphan", "alone")
		commitManifest(t, repo.MainRoot, changed)
		git(t, repo.MainRoot, "checkout", "-q", "main")
		if got, err := DelegateSettingsChanged(execx.System{}, repo, "S-0001", "alone"); err == nil {
			t.Errorf("got %q and no error", got)
		}
	})

	t.Run("a symbolic link in place of the file", func(t *testing.T) {
		repo := delegateRepo(t, delegateYAML)
		dir := repo.MainRoot
		onStory(t, dir, func() {
			git(t, dir, "mv", manifest.File, "other.yaml")
			if err := os.Symlink("other.yaml", filepath.Join(dir, manifest.File)); err != nil {
				t.Skip("no symbolic links here:", err)
			}
			git(t, dir, "add", "-A")
			git(t, dir, "commit", "-q", "-m", "chore: link it")
		})
		got, err := DelegateSettingsChanged(execx.System{}, repo, "S-0001", branch)
		if err == nil || !strings.Contains(err.Error(), "not a regular file") {
			t.Errorf("got %q and %v, want an error for the link", got, err)
		}
	})

	// The commit has the file, and the repository has lost its contents:
	// that is not a file the branch deleted.
	t.Run("contents git has lost", func(t *testing.T) {
		repo := delegateRepo(t, delegateYAML)
		dir := repo.MainRoot
		onStory(t, dir, func() { commitManifest(t, dir, changed) })
		blob, err := (execx.System{}).Run(dir, "git", "rev-parse", branch+":"+manifest.File)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(dir, ".git", "objects", blob[:2], blob[2:])); err != nil {
			t.Fatal(err)
		}
		got, err := DelegateSettingsChanged(execx.System{}, repo, "S-0001", branch)
		if err == nil || !strings.Contains(err.Error(), "at commit ") || !strings.Contains(err.Error(), "missing") {
			t.Errorf("got %q and %v, want an error for the story's version", got, err)
		}
	})
}

// scriptedGit answers each git command by the word in its arguments, without
// git, so that these tests run where the ones above skip.
type scriptedGit map[string]struct {
	out string
	err error
}

func (scriptedGit) LookPath(name string) (string, error) { return name, nil }

func (g scriptedGit) Run(dir, name string, args ...string) (string, error) {
	return g.RunInput(dir, name, "", args...)
}

func (g scriptedGit) RunInput(_, _, _ string, args ...string) (string, error) {
	for word, answer := range g {
		if slices.Contains(args, word) {
			return answer.out, answer.err
		}
	}
	return "", errors.New("no answer for git " + strings.Join(args, " "))
}

// Each git command that fails, or answers what it should not, such as a
// warning among its output, is an error.
func TestDelegateSettingsChangedFailsWhenGitDoes(t *testing.T) {
	type answer = struct {
		out string
		err error
	}
	base, head := strings.Repeat("a", 40), strings.Repeat("b", 40)
	was, is, none := strings.Repeat("c", 40), strings.Repeat("d", 40), strings.Repeat("0", 40)
	const (
		before = "roles: {delegate: {after: 1h}}\n" // 31 bytes
		after  = "roles: {delegate: {after: 2h}}\n"
	)
	changed := ":100644 100644 " + was + " " + is + " M\x00" + manifest.File + "\x00"
	blobs := was + " blob 31\n" + before + "\n" + is + " blob 31\n" + after + "\n" + none + " missing"
	script := func(word string, a answer) scriptedGit {
		g := scriptedGit{
			"--is-inside-work-tree": {out: "true"},
			"--verify":              {out: head},
			"--abbrev-ref":          {out: "main"},
			"merge-base":            {out: base},
			"diff-tree":             {out: changed},
			"cat-file":              {out: blobs},
		}
		if word != "" {
			g[word] = a
		}
		return g
	}
	repo := &workitem.Repo{Root: "/demo", MainRoot: "/demo"}

	got, err := DelegateSettingsChanged(script("", answer{}), repo, "S-0001", head)
	if want := []string{"roles.delegate.after"}; err != nil || !slices.Equal(got, want) {
		t.Fatalf("with git well: got %q and %v, want %q", got, err, want)
	}
	got, err = DelegateSettingsChanged(script("diff-tree", answer{}), repo, "S-0001", head)
	if err != nil || len(got) != 0 {
		t.Fatalf("with the file the same: got %q and %v, want nothing", got, err)
	}

	failure := errors.New("git broke")
	for _, tc := range []struct {
		name, word string
		answer     answer
		want       string
	}{
		{"no work tree", "--is-inside-work-tree", answer{err: failure}, "not a git repository"},
		{"the commit's ID fails", "--verify", answer{err: failure}, "git broke"},
		{"the commit's ID is none", "--verify", answer{out: "warning: odd"}, "is not one commit"},
		{"the main branch fails", "--abbrev-ref", answer{err: failure}, "git broke"},
		{"no main branch checked out", "--abbrev-ref", answer{out: "HEAD"}, "detached HEAD"},
		{"the merge base fails", "merge-base", answer{err: failure}, "git broke"},
		{"the merge base is none", "merge-base", answer{}, "git merge-base answered"},
		{"the comparison fails", "diff-tree", answer{err: failure}, "git broke"},
		{"the comparison is none", "diff-tree", answer{out: "warning: odd"}, "not one changed file"},
		{"a link", "diff-tree", answer{out: strings.Replace(changed, " 100644", " 120000", 1)}, "not a regular file"},
		{"the contents fail", "cat-file", answer{err: failure}, "git broke"},
		{"no contents", "cat-file", answer{}, "at merge base " + base},
		{"the first contents are missing", "cat-file", answer{out: was + " missing"}, "at merge base " + base},
		{"the second contents are missing", "cat-file", answer{out: strings.Replace(blobs, is+" blob 31", is+" missing", 1)}, "at commit " + head},
		{"the contents are cut short", "cat-file", answer{out: blobs[:len(blobs)-60]}, "at commit " + head},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DelegateSettingsChanged(script(tc.word, tc.answer), repo, "S-0001", head)
			if err == nil || got != nil {
				t.Fatalf("got %q and %v, want an error", got, err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %q, want %q in it", err, tc.want)
			}
		})
	}
}
