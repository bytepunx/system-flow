package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// guideText is a guide's text, with each day as <day> and each line without
// the blanks that begin and end it, so that a block in a list reads as one that
// is not.
func guideText(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../../docs/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return plainDays(string(data))
}

var aDay = regexp.MustCompile(`\d{4}-\d\d-\d\d`)

func plainDays(text string) string {
	lines := strings.Split(aDay.ReplaceAllString(text, "<day>"), "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return strings.Join(lines, "\n")
}

// S-1139: the guides' way from an answer to a preference the delegate goes by,
// and from one the operator disagrees with to its strike: both guides give the
// commands run here, as they are run, and the guide to flai shows what they
// then print. The delegate's next pack holds the one and not the other.
func TestTheGuidesWayToAddAndStrikeAPreference(t *testing.T) {
	repo := preferenceProject(t)
	// flai prime needs the conventions' folder
	conventions := filepath.Join(repo.Root, "design", "conventions")
	if err := os.MkdirAll(conventions, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"README.md": "# Conventions\n\n| Order | File | Covers |\n|---|---|---|\n| 10 | [safety.md](safety.md) | Safety |\n",
		"safety.md": "---\ntitle: Safety\nupdated: 2026-09-15\naudience: agent\norder: 10\nstatus: active\n---\n\n# Safety\n\nBe safe.\n"} {
		if err := os.WriteFile(filepath.Join(conventions, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	inGit(t, repo.Root)
	guides := map[string]string{"users/flai.md": guideText(t, "users/flai.md"), "operators/index.md": guideText(t, "operators/index.md")}
	written := func(line string) {
		t.Helper()
		for name, text := range guides {
			if !strings.Contains(text, "\n"+line) {
				t.Errorf("docs/%s does not give %s", name, line)
			}
		}
	}
	sessionOf(t, nil)
	written(`flai preference add "Prefer a library we already use" --applies "An option would add a dependency" --thread TH-0003`)
	if out := mustPreference(t, repo.Root, "add", "Prefer a library we already use", "--applies", "An option would add a dependency", "--thread", "TH-0003"); !strings.Contains(out, "P-01 (stated, ") {
		t.Errorf("the operator's add: %s", out)
	}
	sessionOf(t, theDelegate)
	if out := mustPreference(t, repo.Root, "add", "Build the dashboard first", "--applies", "Both would do", "--thread", "TH-0001"); !strings.Contains(out, "P-02 (inferred, ") {
		t.Errorf("the delegate's add: %s", out)
	}
	pack := func() string {
		t.Helper()
		out, errOut, code := runIn(t, repo.Root, "prime", "--role", "decide")
		if code != 0 {
			t.Fatalf("the delegate's pack: %d %s", code, errOut)
		}
		return out
	}
	if p := pack(); !strings.Contains(p, "Prefer a library we already use") || !strings.Contains(p, "Build the dashboard first") {
		t.Error("the delegate's pack does not hold both preferences")
	}
	sessionOf(t, nil)
	written(`flai preference strike P-02 --reason "That was for one story"`)
	mustPreference(t, repo.Root, "strike", "P-02", "--reason", "That was for one story")
	if p := pack(); !strings.Contains(p, "Prefer a library we already use") || strings.Contains(p, "Build the dashboard first") {
		t.Error("the delegate's pack after the strike does not hold the stated preference alone")
	}
	if out := plainDays(mustPreference(t, repo.Root, "list", "--all")); !strings.Contains(guides["users/flai.md"], "```text\n"+out+"```") {
		t.Errorf("docs/users/flai.md does not show what flai preference list --all prints:\n%s", out)
	}
	sessionOf(t, theDelegate)
	if _, errOut, code := addPreference(t, repo.Root, "Build it first", "--applies", "Both would do", "--thread", "TH-0001"); code == 0 {
		t.Errorf("the delegate draws a rule from the thread again: %s", errOut)
	}
}
