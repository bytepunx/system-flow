package manifest

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// S-0901, I-0451: ReadChecks reads a manifest's checks: and
// checks_timeout_minutes alone, as a story's checks read them from the
// manifest at the commit they check.
func TestReadChecks(t *testing.T) {
	const head = "version: 1\nname: demo\nlayout: {design: design, docs: docs, wip: wip}\n"
	t.Run("both keys", func(t *testing.T) {
		m, err := ReadChecks([]byte(head + "checks:\n  - name: unit\n    command: [scripts/test.sh, '{story}']\n  - {name: lint, command: [make, lint]}\nchecks_timeout_minutes: 40\n"))
		if err != nil {
			t.Fatal(err)
		}
		want := []NamedCommand{{Name: "unit", Command: []string{"scripts/test.sh", "{story}"}}, {Name: "lint", Command: []string{"make", "lint"}}}
		if !slices.EqualFunc(m.Checks, want, func(a, b NamedCommand) bool { return a.Name == b.Name && slices.Equal(a.Command, b.Command) }) {
			t.Errorf("checks = %+v, want %+v", m.Checks, want)
		}
		if m.Name != "demo" || m.ChecksTimeoutMinutes != 40 {
			t.Errorf("name %q, timeout %d; want demo, 40", m.Name, m.ChecksTimeoutMinutes)
		}
	})
	t.Run("neither key", func(t *testing.T) {
		m, err := ReadChecks([]byte(head))
		if err != nil || m.Checks != nil || m.ChecksTimeoutMinutes != 0 {
			t.Errorf("got checks %+v, timeout %d, err %v; want none, 0, no error", m.Checks, m.ChecksTimeoutMinutes, err)
		}
	})
	t.Run("negative timeout", func(t *testing.T) {
		const data = head + "checks_timeout_minutes: -5\n"
		_, err := ReadChecks([]byte(data))
		if err == nil || !strings.Contains(err.Error(), "checks_timeout_minutes is -5") {
			t.Fatalf("ReadChecks err = %v; want checks_timeout_minutes is -5", err)
		}
		p := filepath.Join(t.TempDir(), "system-flow.yaml")
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		_, lerr := Load(p)
		if lerr == nil || !strings.HasSuffix(lerr.Error(), checksTimeoutError(-5).Error()) || !strings.HasSuffix(err.Error(), checksTimeoutError(-5).Error()) {
			t.Errorf("Load err %v, ReadChecks err %v; want both to end in %q", lerr, err, checksTimeoutError(-5))
		}
	})
	t.Run("not YAML", func(t *testing.T) {
		if _, err := ReadChecks([]byte("checks: [\n")); err == nil || !strings.Contains(err.Error(), "parse the manifest") {
			t.Errorf("err = %v; want parse the manifest", err)
		}
	})
	t.Run("other keys fault", func(t *testing.T) {
		const data = "version: one\nname: demo\ndashboard: [not, a, block]\ncolour: blue\nchecks:\n  - {name: unit, command: [go, test]}\nchecks_timeout_minutes: 20\n"
		p := filepath.Join(t.TempDir(), "system-flow.yaml")
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(p); err == nil {
			t.Fatal("Load read a manifest whose version and dashboard fault; the case shows nothing")
		}
		m, err := ReadChecks([]byte(data))
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Checks) != 1 || m.Checks[0].Name != "unit" || !slices.Equal(m.Checks[0].Command, []string{"go", "test"}) || m.ChecksTimeoutMinutes != 20 {
			t.Errorf("checks %+v, timeout %d; want unit [go test], 20", m.Checks, m.ChecksTimeoutMinutes)
		}
	})
}
