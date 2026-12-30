package storygit

import (
	"errors"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
)

// refsRunner answers every git command with out and err.
type refsRunner struct {
	out string
	err error
}

func (f refsRunner) Run(string, string, ...string) (string, error) { return f.out, f.err }
func (f refsRunner) RunInput(string, string, string, ...string) (string, error) {
	return f.out, f.err
}
func (f refsRunner) LookPath(name string) (string, error) { return name, nil }

// The main branch is the first that exists of origin's default, main, master,
// and the branch checked out, and only a checkout on it passes.
func TestRequireOnMainNamesTheProjectsMainBranch(t *testing.T) {
	const origin = "refs/remotes/origin/HEAD  refs/remotes/origin/"
	for _, tc := range []struct {
		name, refs string
		main       string // the main branch read
		checked    string // the branch checked out
		fromOrigin bool
	}{
		{"origin's default before main", "refs/heads/develop *\nrefs/heads/main  \n" + origin + "develop", "develop", "develop", true},
		{"an origin default with a slash", "refs/heads/release/next *\n" + origin + "release/next", "release/next", "release/next", true},
		{"main when origin's default is not a local branch", "refs/heads/main *\n" + origin + "trunk", "main", "main", false},
		{"main with no origin/HEAD, before master", "refs/heads/main *\nrefs/heads/master  ", "main", "main", false},
		{"master without main", "refs/heads/feature  \nrefs/heads/master *", "master", "master", false},
		{"the branch checked out when nothing else names one", "refs/heads/story/S-0001  \nrefs/heads/trunk *", "trunk", "trunk", false},
		{"off main", "refs/heads/main  \nrefs/heads/template-upgrade *", "main", "template-upgrade", false},
		{"off origin's default", "refs/heads/develop  \nrefs/heads/main *\n" + origin + "develop", "develop", "main", true},
		{"a branch below main is not main", "refs/heads/main/old  \nrefs/heads/trunk *", "trunk", "trunk", false},
		{"a detached HEAD with main", "refs/heads/main  ", "main", "", false},
		{"a detached HEAD with no main to name", "refs/heads/trunk  ", "", "", false},
		{"no branch at all", "", "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := refsRunner{out: tc.refs}
			p, err := ReadProjectMain(r, "/p")
			if err != nil {
				t.Fatal(err)
			}
			if want := (ProjectMain{Main: tc.main, FromOrigin: tc.fromOrigin, Checked: tc.checked}); p != want {
				t.Errorf("project main = %+v, want %+v", p, want)
			}
			got, err := RequireOnMain(r, "/p")
			if tc.checked != "" && tc.checked == tc.main {
				if err != nil || got != tc.main {
					t.Errorf("on main = %q, %v, want %q", got, err, tc.main)
				}
				return
			}
			var off *OffMainError
			if !errors.As(err, &off) || off.ProjectMain != p || off.Root != "/p" {
				t.Fatalf("off main = %v, want an OffMainError with %+v", err, p)
			}
		})
	}
}

// The refusal names the branch checked out, main, and the way back, and
// origin's default only when that named main.
func TestOffMainErrorSaysHowToGoBack(t *testing.T) {
	for _, tc := range []struct {
		name      string
		p         ProjectMain
		has, lack []string
	}{
		{"another branch", ProjectMain{Main: "main", Checked: "template-upgrade"},
			[]string{"/p", "on the branch template-upgrade", "main branch main", "commit or carry over", "git switch main"}, []string{"set-head"}},
		{"origin named main", ProjectMain{Main: "develop", Checked: "main", FromOrigin: true},
			[]string{"git switch develop", "git remote set-head origin <branch>"}, nil},
		{"a detached HEAD", ProjectMain{Main: "main"}, []string{"detached HEAD", "git switch main"}, []string{"on the branch"}},
		{"no main to name", ProjectMain{}, []string{"detached HEAD", "git switch <branch>"}, []string{"set-head"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg := (&OffMainError{Root: "/p", ProjectMain: tc.p}).Error()
			for _, w := range tc.has {
				if !strings.Contains(msg, w) {
					t.Errorf("%q lacks %q", msg, w)
				}
			}
			for _, w := range tc.lack {
				if strings.Contains(msg, w) {
					t.Errorf("%q has %q", msg, w)
				}
			}
		})
	}
}

// A git command that fails is an error of its own, never a missing branch.
func TestRequireOnMainReturnsGitsFailure(t *testing.T) {
	failed := errors.New("exit status 128")
	_, err := RequireOnMain(refsRunner{out: "fatal: not a git repository", err: failed}, "/p")
	var off *OffMainError
	if !errors.Is(err, failed) || errors.As(err, &off) || !strings.Contains(err.Error(), "not a git repository") {
		t.Errorf("error = %v, want git's own failure", err)
	}
}

// git itself prints the refs as ReadProjectMain reads them.
func TestReadProjectMainReadsGitsRefs(t *testing.T) {
	r, dir := execx.Runner(execx.System{}), gitRepo(t)
	first, err := ReadProjectMain(r, dir)
	if err != nil || first.Checked == "" || first.Main != first.Checked || first.FromOrigin {
		t.Fatalf("a new repository = %+v, %v, want its one branch", first, err)
	}
	git(t, dir, "branch", "develop")
	git(t, dir, "update-ref", "refs/remotes/origin/develop", "HEAD")
	git(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/develop")
	p, err := ReadProjectMain(r, dir)
	if want := (ProjectMain{Main: "develop", FromOrigin: true, Checked: first.Checked}); err != nil || p != want {
		t.Errorf("with origin's default = %+v, %v, want %+v", p, err, want)
	}
	git(t, dir, "switch", "-q", "--detach")
	if p, err = ReadProjectMain(r, dir); err != nil || p.Checked != "" || p.Main != "develop" {
		t.Errorf("detached = %+v, %v, want no branch checked out and main develop", p, err)
	}
}
