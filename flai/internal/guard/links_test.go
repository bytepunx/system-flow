package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// outsideTemp is a new folder that is not under the temporary folder, as
// t.TempDir is, removed when the test ends.
func outsideTemp(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp(".", "outside-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	if abs, err = filepath.EvalSymlinks(abs); err != nil {
		t.Fatal(err)
	}
	if temporary(abs) {
		t.Skipf("the checkout, %s, is under the temporary folder", abs)
	}
	return abs
}

// link makes name a symbolic link to target.
func link(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Fatal(err)
	}
}

// I-0479, ADR-0414 § 7: a path under the temporary folder counts as one there
// only when it leads there: through a link to a file or a folder outside it,
// through a link that leads nowhere yet, or through .. after a link, it does
// not; a loop of links leads nowhere; and a file or folder not made yet, a
// link within the folder, and the devices that hold nothing count.
func TestTemporaryFollowsLinks(t *testing.T) {
	out, tmp := outsideTemp(t), t.TempDir()
	if err := os.WriteFile(filepath.Join(out, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(out, "a", "b"), 0o750); err != nil {
		t.Fatal(err)
	}
	link(t, filepath.Join(out, "file"), filepath.Join(tmp, "file"))
	link(t, out, filepath.Join(tmp, "folder"))
	link(t, filepath.Join(out, "a", "b"), filepath.Join(tmp, "deep"))
	link(t, filepath.Join(out, "new"), filepath.Join(tmp, "dangling"))
	link(t, "loop2", filepath.Join(tmp, "loop1"))
	link(t, "loop1", filepath.Join(tmp, "loop2"))
	link(t, "later", filepath.Join(tmp, "within"))
	for file, want := range map[string]bool{
		"file": false, "folder": false, "folder/x": false, "folder/a/new/x": false, "deep/../x": false, "dangling": false, "dangling/x": false,
		"loop1": false, "loop1/x": false, "within": true, "within/x": true, "new": true, "new/deep/x": true, "": true, "folder/../x": false,
	} {
		if got := temporary(tmp + "/" + file); got != want {
			t.Errorf("temporary(%s): %v, want %v", file, got, want)
		}
	}
	for file, want := range map[string]bool{
		"/dev/null": true, "/dev/stdout": true, "/dev/stderr": true, "/dev/fd/3": true, "/dev/tty": true, "/dev/./null": true, "/dev/shm/x": true, "/tmp": true,
		"/dev/sda": false, "/dev/tcp/x/80": false, "/dev/fd/../sda": false, "/dev": false, "/tmp/../etc/x": false, "/etc/x": false, "x": false, "$TMPDIR/x": false, "": false,
	} {
		if got := temporary(file); got != want {
			t.Errorf("temporary(%q): %v, want %v", file, got, want)
		}
	}
	for file, want := range map[string]string{
		"folder/x": tmp + "/folder/x, which leads to " + out + "/x", "loop1": tmp + "/loop1, whose links cannot be followed",
	} {
		if got := leads(tmp + "/" + file); got != want {
			t.Errorf("leads(%s): %q, want %q", file, got, want)
		}
	}
	if got := leads("a/b"); got != "a/b" {
		t.Errorf("leads(a/b): %q", got)
	}
}

// I-0479, ADR-0414 § 7: a role's and a read-only sub-agent's write through a
// link under the temporary folder, there already or made earlier on the line,
// is refused, naming where it leads, and one that stays there passes.
func TestAWriteThroughALinkIsRefused(t *testing.T) {
	out, tmp := outsideTemp(t), t.TempDir()
	link(t, out, filepath.Join(tmp, "folder"))
	link(t, filepath.Join(out, "new"), filepath.Join(tmp, "dangling"))
	planner := Guard{Commands: g.Commands, Role: RolePlan, Root: out, Design: "design"}
	readOnly := Guard{Commands: g.Commands, ReadOnly: func(string) bool { return true }}
	fill := strings.NewReplacer("OUT", out, "TMP", tmp).Replace
	for _, c := range []struct{ line, names string }{
		{"echo x > TMP/folder/f", "TMP/folder/f, which leads to OUT/f"},
		{"cp a TMP/folder", "TMP/folder, which leads to OUT"},
		{"tee TMP/dangling", "TMP/dangling, which leads to OUT/new"},
		{"ln -s OUT/system-flow.yaml TMP/l && echo x > TMP/l", "OUT/system-flow.yaml"},
		{"ln OUT/system-flow.yaml TMP/l && echo x > TMP/l", "OUT/system-flow.yaml"},
		{"ln -sfn OUT TMP/l && echo x > TMP/l/f", "OUT"},
		{"ln --symbolic OUT/a OUT/b TMP/", "OUT/a"},
		{"ln -s -t TMP OUT/a", "OUT/a"},
		{"cp -s OUT/a TMP/l", "OUT/a"},
		{"cp --link OUT/a TMP/l", "OUT/a"},
		{"ln a TMP/l", "a"},
		// /usr is a folder on Linux and on macOS, where /etc is a link and the
		// refusal would add where it leads.
		{"ln -s ../../../../../../../../../usr/x TMP/l", "TMP/../../../../../../../../../usr/x"},
		{"ln -s folder/x TMP/l", "TMP/folder/x, which leads to OUT/x"},
		{`ln -s "$x" TMP/l`, "$x"},
	} {
		c.line, c.names = fill(c.line), fill(c.names)
		if v := Decide(planner, Call{Role: RolePlan, Kind: Shell, Command: c.line}); v.Outcome != Deny || !strings.Contains(v.Reason, "this writes "+c.names+", and its role file") {
			t.Errorf("planner, %q: %+v, want %q", c.line, v, c.names)
		}
		if why := readOnly.Check(bash("verifier", c.line)); !strings.Contains(why, "this writes "+c.names+". Put") {
			t.Errorf("verifier, %q: %q, want %q", c.line, why, c.names)
		}
	}
	for _, line := range []string{
		"echo x > TMP/new/x", "mkdir -p TMP/a", "ls 2>/dev/null", "echo x > /dev/stderr", "ln -s TMP/a TMP/b", "ln -s a TMP/b", "ln -s ../x TMP/d/", "ln TMP/a TMP/b", "cp -r a TMP/b", "cp a b TMP",
	} {
		line = fill(line)
		if v := Decide(planner, Call{Role: RolePlan, Kind: Shell, Command: line}); v.Outcome != Allow {
			t.Errorf("planner, %q refused: %s", line, v.Reason)
		}
		if why := readOnly.Check(bash("verifier", line)); why != "" {
			t.Errorf("verifier, %q refused: %s", line, why)
		}
	}
}

// ADR-0414 § 6: run_commands opens a write through a link under the
// temporary folder, but none to a file closed names, whether the link leads
// to it already or the line makes it.
func TestALinkOpensNoClosedFileToTheAssistant(t *testing.T) {
	out, tmp := outsideTemp(t), t.TempDir()
	if err := os.WriteFile(filepath.Join(out, manifest.File), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link(t, filepath.Join(out, manifest.File), filepath.Join(tmp, "settings"))
	link(t, out, filepath.Join(tmp, "folder"))
	gr := assisting(with(t, manifest.PermitRunCommands))
	fill := strings.NewReplacer("OUT", out, "TMP", tmp).Replace
	for _, line := range []string{
		"echo x > TMP/settings", "echo x > TMP/folder/system-flow.yaml", "echo x > TMP/folder/.git/config",
		"ln -s OUT/system-flow.yaml TMP/l && echo x > TMP/l", "ln -s OUT TMP/l && echo x > TMP/l/system-flow.yaml", "bash -c 'ln -s OUT TMP/l; echo x > TMP/l/.mcp.json'",
	} {
		if v := Decide(gr, Call{Role: RoleAssist, Kind: Shell, Command: fill(line)}); v.Outcome != Deny || !strings.Contains(v.Reason, closedToShell) {
			t.Errorf("%q: %+v", line, v)
		}
	}
	for _, line := range []string{"echo x > TMP/folder/notes.txt", "echo x > TMP/system-flow.yaml", "ln -s OUT TMP/l && echo x > TMP/l/notes.txt"} {
		if v := Decide(gr, Call{Role: RoleAssist, Kind: Shell, Command: fill(line)}); v.Outcome != Allow {
			t.Errorf("%q refused: %s", line, v.Reason)
		}
	}
}
