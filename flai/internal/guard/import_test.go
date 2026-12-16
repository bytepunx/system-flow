package guard

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// S-0973: a clone into, or an import of, a folder below none of the host's
// import folders is refused while import_projects is on, naming the folders
// and that only the operator adds one; while it is off, the refusal names the
// setting too. .. and links are judged where they lead.
func TestTheAssistantClonesAndImportsBelowAnImportFolderAlone(t *testing.T) {
	top := t.TempDir()
	roots, outside := filepath.Join(top, "repos"), filepath.Join(top, "outside")
	for _, d := range []string{filepath.Join(roots, "x", "sub"), filepath.Join(outside, "deep")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for link, to := range map[string]string{filepath.Join(roots, "out"): filepath.Join(outside, "deep"), filepath.Join(outside, "in"): filepath.Join(roots, "x", "sub"), filepath.Join(top, "linked"): roots} {
		if err := os.Symlink(to, link); err != nil {
			t.Fatal(err)
		}
	}
	on, off := assisting(manifest.Permissions{ImportProjects: true}), assisting(manifest.Permissions{})
	on.ImportRoots, off.ImportRoots = []string{roots, "/srv/more"}, []string{roots, "/srv/more"}
	run := func(g Guard, line string) Verdict {
		return Decide(g, Call{Role: RoleAssist, Kind: Shell, Command: line})
	}
	for folder, passes := range map[string]bool{
		roots + "/new":             true,
		roots + "/x/":              true,
		roots + "/x/../y":          true,
		roots + "/x/sub":           true,
		top + "/linked/x":          true,
		outside + "/in/y":          true,
		roots:                      false,
		roots + "/":                false,
		roots + "/x/..":            false,
		roots + "/../outside/y":    false,
		roots + "/out":             false,
		roots + "/out/y":           false,
		roots + "/out/../y":        false, // where the link leads, not where the words do
		outside + "/in/../../../y": false,
		outside + "/y":             false,
		roots + "-more/y":          false,
	} {
		for _, line := range []string{"git clone https://example.com/x.git " + folder, "flai import " + folder + " --yes"} {
			v := run(on, line)
			if passes != (v.Outcome == Allow) {
				t.Errorf("%s: %+v, want it to pass %v", line, v, passes)
			}
			says := "its folder, " + folder + ", is below none of the host's import folders, " + roots + ", /srv/more; only the operator adds one, with flai serve import add <folder>"
			if !passes && (!strings.Contains(v.Reason, says) || v.Needs != "") {
				t.Errorf("%s: %+v, want %q", line, v, says)
			}
			setting := manifest.AssistantPermissionKey(manifest.PermitImportProjects)
			if v := run(off, line); v.Outcome != Deny || v.Needs != setting || !strings.Contains(v.Reason, setting+", which is off") || strings.Contains(v.Reason, says) == passes {
				t.Errorf("%s while import_projects is off: %+v", line, v)
			}
		}
	}
	none := on
	none.ImportRoots = nil
	if v := run(none, "flai import "+roots+"/x --yes"); v.Outcome != Deny || !strings.Contains(v.Reason, "is below none of the host's import folders, and it has none; only the operator adds one, with flai serve import add") {
		t.Errorf("with no import folder: %+v", v)
	}
}

// S-0973: a clone or an import the guard cannot read whole is refused while
// import_projects is on, saying the form that passes: a folder not given by
// its full path, a flag that names a program, a template, a configuration,
// or a folder, git's own flags or environment, and a word the shell expands.
func TestTheAssistantsClonesAndImportsAreReadWhole(t *testing.T) {
	on := assisting(manifest.Permissions{ImportProjects: true})
	for line, want := range map[string]string{
		"git clone https://example.com/x.git":                                    "one repository and one folder",
		"cd /srv/repos && git clone https://example.com/x.git x":                 "give the folder's full path",
		"git clone https://example.com/x.git ~/x":                                "give the folder's full path",
		"git clone https://example.com/x.git /srv/repos/*":                       "give the folder's full path",
		"git clone https://example.com/x.git /srv/repos/x$(echo /../../../etc)":  "the line substitutes a command's output",
		"flai import /srv/repos/x`echo /../../../etc` --yes":                     "the line substitutes a command's output",
		"git clone https://example.com/x.git /srv/repos/$X":                      "the shell may make another word of /srv/repos/$X",
		"git clone $X /srv/repos/x":                                              "the shell may make another word of $X",
		"git clone https://example.com/x.git /srv/repos/{a,../../etc/x}":         "the shell may make another word of",
		`git clone https://example.com/x.git /srv/repos/$'\x2e\x2e'/x`:           "the shell may make another word of",
		"git clone -- https://example.com/x.git /srv/repos/$X":                   "the shell may make another word of",
		"git clone -c core.hooksPath=/tmp/h https://example.com/x /srv/repos/x":  "it may not give -c",
		"git clone --upload-pack=/tmp/x https://example.com/x /srv/repos/x":      "it may not give --upload-pack=/tmp/x",
		"git clone --template /tmp/t https://example.com/x /srv/repos/x":         "it may not give --template",
		"git clone --separate-git-dir=/tmp/g https://example.com/x /srv/repos/x": "it may not give --separate-git-dir=/tmp/g",
		"git clone https://example.com/x /srv/repos/x --depth":                   "cannot read the value of --depth",
		"git clone ext::sh /srv/repos/x":                                         "cannot tell what git reads ext::sh with",
		"git -C /tmp clone https://example.com/x /srv/repos/x":                   "cannot read this clone",
		"GIT_SSH_COMMAND=/tmp/x git clone git@example.com:x /srv/repos/x":        "cannot read this clone",
		"echo /etc/x | xargs git clone https://example.com/x":                    "cannot read this clone",
		"flai import --yes":                                      "it does not name one folder",
		"flai import . --yes":                                    "give the folder's full path",
		"flai import $HOME/x --yes":                              "the shell may make another word of",
		"flai import /srv/repos/x --yes --template /tmp/t":       "it may not give --template",
		"flai import /srv/repos/x --yes --layout design=../../x": "it may not give --layout",
		"flai import /srv/repos/x --yes --force":                 "it may not give --force",
		"flai import /srv/repos/x --yes --config /tmp/c.json":    "it may not give --config",
		"flai --config /tmp/c.json import /srv/repos/x --yes":    "cannot read this import",
		"sh -c 'git clone https://example.com/x.git /etc/x'":     "is below none of",
	} {
		if v := Decide(on, Call{Role: RoleAssist, Kind: Shell, Command: line}); v.Outcome != Deny || !strings.Contains(v.Reason, want) {
			t.Errorf("%s: %+v, want %q", line, v, want)
		}
	}
}

// S-0973: no other session flai serve starts, and no sub-agent, the
// assistant's own among them, clones or imports by the assistant's
// permission.
func TestNoOtherSessionClonesOrImportsByTheAssistantsPermission(t *testing.T) {
	on := assisting(manifest.Permissions{ImportProjects: true}, manifest.PermitImportProjects)
	for _, line := range []string{"git clone https://example.com/x.git /srv/repos/x", "flai import /srv/repos/x --yes"} {
		if v := Decide(on, Call{Role: RoleAssist, Subagent: true, Agent: "general-purpose", Kind: Shell, Command: line}); v.Outcome != Deny {
			t.Errorf("the assistant's sub-agent runs %s", line)
		}
		for _, role := range []string{RolePlan, RoleOrchestrate, RoleAnalyze, RoleCurate} {
			other := on
			other.Role = role
			if v := Decide(other, Call{Role: role, Kind: Shell, Command: line}); v.Outcome != Deny {
				t.Errorf("%s runs %s", role, line)
			}
		}
	}
}

// S-0973: ImportRootsEnv's value is the folders joined as PATH is.
func TestImportRootsIn(t *testing.T) {
	for value, want := range map[string][]string{"": nil, "/srv/a": {"/srv/a"}, "/srv/a::/srv/b c": {"/srv/a", "/srv/b c"}} {
		if got := ImportRootsIn(value); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", value, got, want)
		}
	}
}
