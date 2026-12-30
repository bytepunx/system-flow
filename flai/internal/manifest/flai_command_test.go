package manifest

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
)

// S-1097: FlaiCommand answers the key of a manifest Load would refuse for
// any other reason, and refuses the paths Load refuses, naming the key.
func TestFlaiCommandIsReadWithoutLoadsOtherRules(t *testing.T) {
	path := filepath.Join(t.TempDir(), File)
	for _, c := range []struct{ name, yaml, want, err string }{
		{"no flai block", "version: 1\nname: t\n", "", ""},
		{"no command", "flai:\n  minimum: 1.27.0\n", "", ""},
		{"an empty manifest", "", "", ""},
		{"a command", "flai:\n  command: scripts/flai.sh\n", "scripts/flai.sh", ""},
		{"a command with spaces around it", "flai:\n  command: \" scripts/flai.sh \"\n", "scripts/flai.sh", ""},
		{"no version, name, or layout", "flai:\n  command: scripts/flai.sh\nclaims: 3\n", "scripts/flai.sh", ""},
		{"an absolute path", "flai:\n  command: /usr/local/bin/flai\n", "", `flai.command "/usr/local/bin/flai" is an absolute path`},
		{"a path that leaves", "flai:\n  command: ../flai.sh\n", "", `flai.command "../flai.sh" leaves the repository`},
		{"a path that is not clean", "flai:\n  command: scripts//flai.sh\n", "", `flai.command "scripts//flai.sh" is not a clean path`},
		{"a command that is a list", "flai:\n  command: [scripts/flai.sh, check]\n", "", "parse " + path},
		{"no YAML", "flai: [\n", "", "parse " + path},
	} {
		if err := os.WriteFile(path, []byte(c.yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := FlaiCommand(path)
		switch {
		case c.err == "" && (err != nil || got != c.want):
			t.Errorf("%s: %q, %v; want %q", c.name, got, err, c.want)
		case c.err != "" && (err == nil || got != "" || !strings.Contains(err.Error(), c.err)):
			t.Errorf("%s: %q, %v; want an error with %q", c.name, got, err, c.err)
		}
	}
}

func TestFlaiCommandOfAMissingManifest(t *testing.T) {
	got, err := FlaiCommand(filepath.Join(t.TempDir(), File))
	if got != "" || !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%q, %v; want an error that says the file is not there", got, err)
	}
}

// S-1097: a manifest whose flai.minimum is above the running flai, which
// Load refuses, still says its command.
func TestFlaiCommandPassesOverAMinimumAboveTheRunningFlai(t *testing.T) {
	running := buildinfo.Version
	t.Cleanup(func() { buildinfo.Version = running })
	buildinfo.Version = "1.136.1"
	path := filepath.Join(t.TempDir(), File)
	text := "version: 1\nname: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nflai:\n  minimum: 1.136.17\n  command: scripts/flai.sh\n"
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	var old *TooOldError
	if _, err := Load(path); !errors.As(err, &old) {
		t.Fatalf("Load: %v; want it to refuse the manifest as too new", err)
	}
	if got, err := FlaiCommand(path); err != nil || got != "scripts/flai.sh" {
		t.Errorf("%q, %v; want scripts/flai.sh", got, err)
	}
}
