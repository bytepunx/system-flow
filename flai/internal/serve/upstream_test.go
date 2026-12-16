package serve

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// S-0978: the system-flow project is the one whose manifest's repo names
// github.com/bytepunx/system-flow, in any form of its address.
func TestIsUpstream(t *testing.T) {
	for repo, want := range map[string]bool{
		"https://github.com/bytepunx/system-flow":       true,
		"https://github.com/bytepunx/system-flow/":      true,
		"https://github.com/bytepunx/system-flow.git":   true,
		"https://GitHub.com/BytePunx/System-Flow":       true,
		"git@github.com:bytepunx/system-flow.git":       true,
		"ssh://git@github.com/bytepunx/system-flow.git": true,
		"":                                       false,
		"system-flow":                            false,
		"https://github.com/bytepunx/kluster":    false,
		"https://github.com/someone/system-flow": false,
		"https://gitlab.com/bytepunx/system-flow":          false,
		"https://github.com/bytepunx/system-flow-template": false,
	} {
		if got := IsUpstream(&manifest.Manifest{Repo: repo}); got != want {
			t.Errorf("IsUpstream(%q) = %v, want %v", repo, got, want)
		}
	}
}

// S-0978: Upstream finds the project among the served ones, passes over one
// whose manifest does not load, and with none says so, naming that one.
func TestUpstream(t *testing.T) {
	project := func(text string) string {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, manifest.File), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return root
	}
	const layout = "\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	other := project("version: 1\nname: app\nkey: app\nrepo: https://github.com/bytepunx/app" + layout)
	broken := project("version: [\n")
	// named system-flow, but another repository's
	namesake := project("version: 1\nname: system-flow\nkey: sf\nrepo: https://github.com/someone/fork" + layout)
	upstream := project("version: 1\nname: flow\nkey: sf\nrepo: git@github.com:bytepunx/system-flow.git" + layout)

	if got, err := Upstream([]string{other, broken, namesake, upstream}); err != nil || got != upstream {
		t.Errorf("Upstream: %q, %v, want %q", got, err, upstream)
	}
	for _, roots := range [][]string{nil, {other, namesake}} {
		if got, err := Upstream(roots); !errors.Is(err, ErrNoUpstream) || got != "" {
			t.Errorf("Upstream(%v): %q, %v", roots, got, err)
		}
	}
	if _, err := Upstream([]string{other, broken}); !errors.Is(err, ErrNoUpstream) || !strings.Contains(err.Error(), broken) || strings.Contains(err.Error(), other) {
		t.Errorf("a manifest that does not load: %v", err)
	}
}
