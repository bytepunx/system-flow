package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/lock"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

// diffPathJSON is flai upgrade diff <path> --json.
type diffPathJSON struct {
	Path           string          `json:"path"`
	Class          string          `json:"class"`
	FromVersion    string          `json:"from_version"`
	ToVersion      string          `json:"to_version"`
	Base           diffBase        `json:"base"`
	FileBaseReason string          `json:"file_base_reason"`
	Lines          []upgrade.Line  `json:"lines"`
	Blocks         []upgrade.Block `json:"blocks"`
	Counts         map[string]int  `json:"counts"`
}

// diffListJSON is flai upgrade diff --json with no path.
type diffListJSON struct {
	FromVersion string     `json:"from_version"`
	ToVersion   string     `json:"to_version"`
	Base        diffBase   `json:"base"`
	Files       []diffFile `json:"files"`
}

// writeFile writes content to rel under dir, making its folders.
func writeFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// diffState reads the files flai upgrade diff must leave alone.
func diffState(t *testing.T, dest string, files ...string) string {
	t.Helper()
	var b strings.Builder
	for _, f := range append([]string{manifest.File, lock.File}, files...) {
		c, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(f)))
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString(f + "\n" + string(c) + "\n")
	}
	return b.String()
}

// localUpgrade makes a project from a local copy of the mini template at
// 9.9.9 and takes the template to 10.0.0, where plain.txt changed where the
// project changed it too and new.txt is new. It returns the template and
// the project.
func localUpgrade(t *testing.T) (tpl, dest string) {
	t.Helper()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	tpl = copyTemplate(t)
	dest = filepath.Join(t.TempDir(), "proj")
	if _, errOut, code := runIn(t, ".", "new", dest, "--template", tpl, "--defaults", "--no-git"); code != 0 {
		t.Fatalf("new: %s", errOut)
	}
	forkVersion(t, tpl, "10.0.0", "", "team\n")
	writeFile(t, tpl, "root/plain.txt", "verbatim v2\nthe shared tail of the file\n")
	writeFile(t, tpl, "root/new.txt", "new\n")
	writeFile(t, dest, "plain.txt", "edited by the project\nthe shared tail of the file\n")
	return tpl, dest
}

// S-1016: flai upgrade diff <path> prints a conflict file's lines with their
// classes and its block, in text and --json, and says why a local template
// gives no base; it changes nothing (ADR-0398 §2, §3, §8).
func TestUpgradeDiffPathClassesAConflictFile(t *testing.T) {
	t.Parallel()
	tpl, dest := localUpgrade(t)
	before := diffState(t, dest, "plain.txt")

	out, errOut, code := runIn(t, dest, "upgrade", "diff", "--template", tpl, "plain.txt")
	if code != 0 {
		t.Fatalf("upgrade diff plain.txt: %d %s", code, errOut)
	}
	for _, want := range []string{
		"template " + tpl + " at 10.0.0: " + reasonTemplate + "\n",
		"plain.txt: conflict, 9.9.9 -> 10.0.0\n",
		"base: none: " + upgrade.LocalTemplate + "\n",
		"lines: 1 template, 1 conflict\n",
		"\n   1 conflict           #1  | verbatim v2\n",
		"\n   2 template               | the shared tail of the file\n",
		"\nblock 1: conflict, after line 0\n  base: (none)\n  template:\n    verbatim v2\n  project:\n    edited by the project\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("text output lacks %q:\n%s", want, out)
		}
	}

	out, errOut, code = runIn(t, dest, "--json", "upgrade", "diff", "--template", tpl, "plain.txt")
	var got diffPathJSON
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil {
		t.Fatalf("--json: %d %v %s\n%s", code, err, errOut, out)
	}
	if got.Path != "plain.txt" || got.Class != upgrade.Conflict || got.FromVersion != "9.9.9" || got.ToVersion != "10.0.0" {
		t.Errorf("--json header: %+v", got)
	}
	if got.Base.Rendered || got.Base.Reason != upgrade.LocalTemplate || !strings.Contains(got.FileBaseReason, upgrade.LocalTemplate) {
		t.Errorf("--json base: %+v %q", got.Base, got.FileBaseReason)
	}
	wantLines := []upgrade.Line{
		{Number: 1, Text: "verbatim v2", Class: upgrade.ClassConflict, Block: 1},
		{Number: 2, Text: "the shared tail of the file", Class: upgrade.ClassTemplate},
	}
	if len(got.Lines) != len(wantLines) {
		t.Fatalf("--json lines: %+v", got.Lines)
	}
	for i, l := range wantLines {
		if got.Lines[i] != l {
			t.Errorf("--json line %d: %+v, want %+v", i+1, got.Lines[i], l)
		}
	}
	if len(got.Blocks) != 1 || got.Blocks[0].Kind != upgrade.ClassConflict || strings.Join(got.Blocks[0].Project, "\n") != "edited by the project" || strings.Join(got.Blocks[0].Template, "\n") != "verbatim v2" {
		t.Errorf("--json blocks: %+v", got.Blocks)
	}
	if got.Counts[upgrade.ClassConflict] != 1 || got.Counts[upgrade.ClassTemplate] != 1 {
		t.Errorf("--json counts: %v", got.Counts)
	}

	if diffState(t, dest, "plain.txt") != before {
		t.Error("flai upgrade diff changed the project")
	}
	if _, err := os.Stat(filepath.Join(dest, "new.txt")); err == nil {
		t.Error("flai upgrade diff wrote new.txt")
	}
	if _, errOut, code := runIn(t, dest, "upgrade", "diff", "--template", tpl, "missing.txt"); code == 0 || !strings.Contains(errOut, "diff missing.txt: the template at 10.0.0 does not render it") {
		t.Errorf("a path the template does not render: %d %s", code, errOut)
	}
}

// S-1016: flai upgrade diff with no path lists each file the upgrade would
// change, with its class and its count of lines per class, in text and
// --json; a file the upgrade leaves as it is is not listed.
func TestUpgradeDiffListsTheFilesAnUpgradeChanges(t *testing.T) {
	t.Parallel()
	tpl, dest := localUpgrade(t)
	before := diffState(t, dest, "plain.txt")

	out, errOut, code := runIn(t, dest, "upgrade", "diff", "--template", tpl)
	if code != 0 {
		t.Fatalf("upgrade diff: %d %s", code, errOut)
	}
	for _, want := range []string{
		"9.9.9 -> 10.0.0, base none: " + upgrade.LocalTemplate + "\n",
		"  add       new.txt    1 template\n",
		"  conflict  plain.txt  1 template, 1 conflict\n",
		"  add       team.txt   1 template\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("listing lacks %q:\n%s", want, out)
		}
	}
	// README.md renders the template's version: the upgrade replaces it, and
	// the project's file, unchanged since the lock, is its base, so no conflict.
	if !regexp.MustCompile(`(?m)^  replace   README\.md  +\d+ template$`).MatchString(out) {
		t.Errorf("listing lacks README.md replaced, all template:\n%s", out)
	}
	if strings.Contains(out, "CLAUDE.md") {
		t.Errorf("listing names a file the upgrade leaves as it is:\n%s", out)
	}

	out, errOut, code = runIn(t, dest, "--json", "upgrade", "diff", "--template", tpl)
	var got diffListJSON
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil {
		t.Fatalf("--json: %d %v %s\n%s", code, err, errOut, out)
	}
	if got.FromVersion != "9.9.9" || got.ToVersion != "10.0.0" || got.Base.Rendered || got.Base.Reason != upgrade.LocalTemplate {
		t.Errorf("--json header: %+v", got)
	}
	files := map[string]diffFile{}
	for _, f := range got.Files {
		files[f.Path] = f
	}
	if f := files["new.txt"]; f.Class != upgrade.Add || f.Counts[upgrade.ClassTemplate] != 1 || len(f.Counts) != 1 {
		t.Errorf("--json new.txt: %+v", f)
	}
	if f := files["plain.txt"]; f.Class != upgrade.Conflict || f.Counts[upgrade.ClassConflict] != 1 || f.Counts[upgrade.ClassTemplate] != 1 {
		t.Errorf("--json plain.txt: %+v", f)
	}
	for _, f := range got.Files {
		if f.Class == upgrade.Same {
			t.Errorf("--json lists a file the upgrade leaves as it is: %+v", f)
		}
	}
	if diffState(t, dest, "plain.txt") != before {
		t.Error("flai upgrade diff changed the project")
	}
}

// S-1016: the board's workflow file, which the upgrade never writes, is
// listed as kept, and its diff is the project's file classed against the
// new template (ADR-0307 §4).
func TestUpgradeDiffShowsTheKeptWorkflowFile(t *testing.T) {
	t.Parallel()
	const board = "design/workflows/board.md"
	// the baseline workflow file flai carries, so the project opens
	baseline, err := os.ReadFile("../internal/workflow/baseline/board.md")
	if err != nil {
		t.Fatal(err)
	}
	baseText := string(baseline)
	own := baseText + "\nThe project's own board, as the team runs it.\n"
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	tpl := copyTemplate(t)
	writeFile(t, tpl, "root/"+board, baseText+"\nThe template's board, version one of it.\n")
	dest := filepath.Join(t.TempDir(), "proj")
	if _, errOut, code := runIn(t, ".", "new", dest, "--template", tpl, "--defaults", "--no-git"); code != 0 {
		t.Fatalf("new: %s", errOut)
	}
	writeFile(t, dest, board, own)
	forkVersion(t, tpl, "10.0.0", "", "team\n")
	writeFile(t, tpl, "root/"+board, baseText+"\nThe template's board, version two of it.\n")

	out, errOut, code := runIn(t, dest, "upgrade", "diff", "--template", tpl)
	if code != 0 || !strings.Contains(out, "  keep      "+board) {
		t.Fatalf("listing: %d %s\n%s", code, errOut, out)
	}
	out, errOut, code = runIn(t, dest, "upgrade", "diff", "--template", tpl, board)
	if code != 0 || !strings.Contains(out, board+": keep, 9.9.9 -> 10.0.0\n") || !strings.Contains(out, "the result is the project's file") {
		t.Fatalf("text: %d %s\n%s", code, errOut, out)
	}
	out, errOut, code = runIn(t, dest, "--json", "upgrade", "diff", "--template", tpl, board)
	var got diffPathJSON
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil {
		t.Fatalf("--json: %d %v %s\n%s", code, err, errOut, out)
	}
	var result []string
	for _, l := range got.Lines {
		if l.Number > 0 {
			result = append(result, l.Text)
		}
	}
	if got.Class != upgrade.Keep || strings.Join(result, "\n")+"\n" != own {
		t.Errorf("--json: class %s, result %q, want the project's file", got.Class, result)
	}
	classOf := map[string]string{}
	for _, l := range got.Lines {
		classOf[l.Text] = l.Class
	}
	if classOf["The project's own board, as the team runs it."] != upgrade.ClassProject || classOf["The template's board, version two of it."] != upgrade.ClassTemplateDropped {
		t.Errorf("--json classes: %+v", got.Lines)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, filepath.FromSlash(board))); string(b) != own {
		t.Errorf("flai upgrade diff wrote the project's workflow file: %q", b)
	}
}

// S-1016: with a git template at two release tags and the lock at the older,
// the base is the older release rendered again, so a file the project and
// the template both changed, in different places, merges with no block.
func TestUpgradeDiffMergesAgainstTheBase(t *testing.T) {
	t.Parallel()
	tpl, url, commitVersion := gitTemplate(t)
	const doc = "doc.md"
	writeFile(t, tpl, "root/"+doc, "# The document\n\nThe first paragraph says one thing.\n\nThe second paragraph says another.\n\nThe third paragraph closes it all.\n")
	gitIn(t, tpl, "add", "-A")
	gitIn(t, tpl, "commit", "-q", "-m", "doc")
	gitIn(t, tpl, "tag", "v9.9.9")
	dest := newFromGit(t, url, "v9.9.9")
	writeFile(t, tpl, "root/"+doc, "# The document\n\nThe first paragraph now says something new.\n\nThe second paragraph says another.\n\nThe third paragraph closes it all.\n")
	commitVersion("10.0.0", "v10.0.0")
	writeFile(t, dest, doc, "# The document\n\nThe first paragraph says one thing.\n\nThe second paragraph says another.\n\nThe third paragraph closes it, for this project.\n")

	out, errOut, code := runIn(t, dest, "upgrade", "diff", doc)
	if code != 0 || !strings.Contains(out, "template v10.0.0 at 10.0.0: "+reasonNewest) || !strings.Contains(out, "base: template v9.9.9 at 9.9.9\n") {
		t.Fatalf("text: %d %s\n%s", code, errOut, out)
	}
	out, errOut, code = runIn(t, dest, "--json", "upgrade", "diff", doc)
	var got diffPathJSON
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil {
		t.Fatalf("--json: %d %v %s\n%s", code, err, errOut, out)
	}
	if !got.Base.Rendered || got.Base.Ref != "v9.9.9" || got.Base.Version != "9.9.9" || got.FileBaseReason != "" {
		t.Errorf("--json base: %+v %q", got.Base, got.FileBaseReason)
	}
	if len(got.Blocks) != 0 || got.Counts[upgrade.ClassConflict] != 0 {
		t.Errorf("a file both changed in different places has a block: %+v", got.Blocks)
	}
	classOf := map[string]string{}
	for _, l := range got.Lines {
		classOf[l.Text] = l.Class
	}
	if classOf["The first paragraph now says something new."] != upgrade.ClassTemplate || classOf["The third paragraph closes it, for this project."] != upgrade.ClassProject {
		t.Errorf("--json lines: %+v", got.Lines)
	}
	if _, ok := classOf["The first paragraph says one thing."]; ok {
		t.Errorf("the base's line the template changed is in the result: %+v", got.Lines)
	}
}
