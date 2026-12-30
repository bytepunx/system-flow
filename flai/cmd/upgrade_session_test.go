package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

// sessionProject makes a git repository of a project from a local copy of
// the mini template at 9.9.9, with the template at 10.0.0, as localUpgrade
// makes them, and its cache git-ignored. It returns the project, whose main
// branch has one commit.
func sessionProject(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("needs git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	_, dest := localUpgrade(t)
	writeFile(t, dest, ".gitignore", ".flai-cache/\n")
	sessionCommit(t, dest)
	return dest
}

// sessionCommit makes dest a git repository whose main branch has one
// commit holding every file.
func sessionCommit(t *testing.T, dest string) {
	t.Helper()
	gitIn(t, dest, "init", "-q", "-b", "main")
	gitIn(t, dest, "config", "user.email", "t@t")
	gitIn(t, dest, "config", "user.name", "t")
	gitIn(t, dest, "add", "-A")
	gitIn(t, dest, "commit", "-q", "-m", "the project")
}

// sessionTo is the version sessionTemplateProject takes the template to.
const sessionTo = "99.0.0"

// sessionTemplateProject makes a git repository of a project from a copy of
// the monorepo template, which passes flai check --strict as flai upgrade
// finish runs it, and takes the copy to sessionTo with one changed file. It
// returns the project and the version it is at.
func sessionTemplateProject(t *testing.T) (dest, from string) {
	t.Helper()
	if testing.Short() {
		t.Skip("needs git and renders the monorepo template")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	proto := filepath.Join("..", "..", "template")
	if _, err := os.Stat(filepath.Join(proto, "template.yaml")); err != nil {
		t.Skip("monorepo template not present")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	tpl := t.TempDir()
	err := filepath.WalkDir(proto, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(proto, path)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(tpl, rel), 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(tpl, rel), b, info.Mode().Perm())
	})
	if err != nil {
		t.Fatalf("copy the monorepo template: %v", err)
	}
	dest = filepath.Join(t.TempDir(), "proj")
	if _, errOut, code := runIn(t, ".", "new", dest, "--template", tpl, "--defaults", "--no-git"); code != 0 {
		t.Fatalf("new from the monorepo template: %s", errOut)
	}
	sessionCommit(t, dest)
	y, err := os.ReadFile(filepath.Join(tpl, "template.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	version := regexp.MustCompile(`(?m)^version: (.*)$`)
	m := version.FindSubmatch(y)
	if m == nil {
		t.Fatalf("the template's manifest has no version:\n%s", y)
	}
	writeFile(t, tpl, "template.yaml", version.ReplaceAllString(string(y), "version: "+sessionTo))
	ec, err := os.ReadFile(filepath.Join(tpl, "root", ".editorconfig"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, tpl, "root/.editorconfig", string(ec)+"\n# changed by template "+sessionTo+"\n")
	return dest, strings.TrimSpace(string(m[1]))
}

// sessionBranch is the upgrade branch to 10.0.0 as git lists it in dest,
// empty when it does not exist.
func sessionBranch(t *testing.T, dest string) string {
	t.Helper()
	return gitIn(t, dest, "branch", "--list", upgrade.BranchName("10.0.0"))
}

// sessionStatus is flai upgrade status --json in dest.
func sessionStatus(t *testing.T, dest string) upgrade.Status {
	t.Helper()
	out, errOut, code := runIn(t, dest, "--json", "upgrade", "status")
	var st upgrade.Status
	if err := json.Unmarshal([]byte(out), &st); code != 0 || err != nil {
		t.Fatalf("upgrade status --json: %d %v %s\n%s", code, err, errOut, out)
	}
	return st
}

// sessionFile is the status of path in st, failing the test when st lacks it.
func sessionFile(t *testing.T, st upgrade.Status, path string) upgrade.FileStatus {
	t.Helper()
	for _, f := range st.Files {
		if f.Path == path {
			return f
		}
	}
	t.Fatalf("the session lacks %s: %+v", path, st.Files)
	return upgrade.FileStatus{}
}

// S-1017: a template upgrade session starts on its own branch and worktree,
// leaving main alone, refuses a second start, lists every file pending with
// its class and counts, approves one path, refuses to finish while files are
// pending, and approves the rest (ADR-0398 §1, §5, §7).
func TestUpgradeSessionStartsAndApproves(t *testing.T) {
	t.Parallel()
	dest := sessionProject(t)
	head := gitIn(t, dest, "rev-parse", "HEAD")

	out, errOut, code := runIn(t, dest, "upgrade", "start")
	if code != 0 {
		t.Fatalf("upgrade start: %d %s\n%s", code, errOut, out)
	}
	for _, want := range []string{
		"started a template upgrade from 9.9.9 to 10.0.0\n",
		"branch:   " + upgrade.BranchName("10.0.0") + "\n",
		"worktree: " + upgrade.WorktreePath(dest) + "\n",
		"base:     none: " + upgrade.LocalTemplate + "\n",
		"  conflict  plain.txt\n",
		"  add       new.txt\n",
		"flai upgrade finish",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("start's output lacks %q:\n%s", want, out)
		}
	}
	if sessionBranch(t, dest) == "" {
		t.Error("start made no upgrade branch")
	}
	if got := gitIn(t, dest, "rev-parse", "HEAD"); got != head {
		t.Errorf("start moved main's head from %s to %s", head, got)
	}
	if _, err := os.Stat(filepath.Join(dest, "new.txt")); err == nil {
		t.Error("start wrote new.txt into the main checkout")
	}
	if _, err := os.Stat(filepath.Join(upgrade.WorktreePath(dest), "new.txt")); err != nil {
		t.Errorf("start did not apply the template in the worktree: %v", err)
	}

	if _, errOut, code := runIn(t, dest, "upgrade", "start"); code == 0 || !strings.Contains(errOut, "a template upgrade session to v10.0.0 is open") {
		t.Errorf("a second start: %d %s", code, errOut)
	}

	out, errOut, code = runIn(t, dest, "upgrade", "status")
	if code != 0 {
		t.Fatalf("upgrade status: %d %s", code, errOut)
	}
	st := sessionStatus(t, dest)
	if len(st.Files) < 2 || st.Pending != len(st.Files) || st.Approved != 0 {
		t.Fatalf("status --json after start: %d pending, %d approved, %+v", st.Pending, st.Approved, st.Files)
	}
	header := "template upgrade from 9.9.9 to 10.0.0 on " + upgrade.BranchName("10.0.0") + " in " + upgrade.WorktreePath(dest) + ": "
	if !strings.HasPrefix(out, header+fmt.Sprintf("%d pending, 0 approved; %s\n", len(st.Files), blocksLabel(st.BlockCounts))) {
		t.Errorf("status's header:\n%s", out)
	}
	for _, f := range st.Files {
		if f.Status != upgrade.StatusPending {
			t.Errorf("%s is %s after start, want pending", f.Path, f.Status)
		}
		row := regexp.MustCompile(`(?m)^  pending  ` + regexp.QuoteMeta(f.Class) + ` +` + regexp.QuoteMeta(f.Path) + ` {2,}` + regexp.QuoteMeta(countsLabel(f.Counts)+"; "+blocksLabel(f.BlockCounts)) + `$`)
		if !row.MatchString(out) {
			t.Errorf("status lacks the row of %s (%s, %s):\n%s", f.Path, f.Class, countsLabel(f.Counts), out)
		}
	}
	if c := sessionFile(t, st, "plain.txt"); c.Class != upgrade.Conflict || c.Counts[upgrade.ClassConflict] == 0 || c.BlockCounts[upgrade.DecisionOpen] != 1 {
		t.Errorf("plain.txt in status: %+v", c)
	}
	if a := sessionFile(t, st, "new.txt"); a.Class != upgrade.Add || a.Counts[upgrade.ClassTemplate] != 1 {
		t.Errorf("new.txt in status: %+v", a)
	}

	out, errOut, code = runIn(t, dest, "upgrade", "approve", "plain.txt")
	if code != 0 || out != "approved 1 file(s):\n  plain.txt\n" {
		t.Fatalf("approve plain.txt: %d %s\n%s", code, errOut, out)
	}
	st = sessionStatus(t, dest)
	if f := sessionFile(t, st, "plain.txt"); f.Status != upgrade.StatusApproved || f.ApprovedAt == "" {
		t.Errorf("plain.txt after its approval: %+v", f)
	}
	if st.Pending != len(st.Files)-1 || st.Approved != 1 {
		t.Errorf("after one approval: %d pending, %d approved", st.Pending, st.Approved)
	}

	if _, errOut, code := runIn(t, dest, "upgrade", "finish"); code != 1 || !strings.Contains(errOut, "pending: ") || !strings.Contains(errOut, "new.txt") {
		t.Errorf("finish with files pending: %d %s", code, errOut)
	}

	out, errOut, code = runIn(t, dest, "--json", "upgrade", "approve", "--all")
	var approved struct{ Approved []string }
	if err := json.Unmarshal([]byte(out), &approved); code != 0 || err != nil {
		t.Fatalf("approve --all --json: %d %v %s\n%s", code, err, errOut, out)
	}
	if len(approved.Approved) != len(st.Files)-1 || !slices.Contains(approved.Approved, "new.txt") || slices.Contains(approved.Approved, "plain.txt") {
		t.Errorf("approve --all approved %v of %+v", approved.Approved, st.Files)
	}
	if out, _, code := runIn(t, dest, "upgrade", "approve", "--all"); code != 0 || out != "no file was pending: nothing approved\n" {
		t.Errorf("approve --all with none pending: %d %s", code, out)
	}

}

// S-1017: once every file is approved, finish lands the session on main in
// one merge commit whose subject names the versions and whose message ends
// with the trailer, after flai check --strict passes on the worktree, and
// leaves no worktree, branch, or session (ADR-0398 §7).
func TestUpgradeSessionFinishLandsOneMergeCommit(t *testing.T) {
	t.Parallel()
	dest, from := sessionTemplateProject(t)
	head := gitIn(t, dest, "rev-parse", "HEAD")
	if out, errOut, code := runIn(t, dest, "upgrade", "start"); code != 0 || !strings.Contains(out, "  replace   .editorconfig\n") {
		t.Fatalf("upgrade start: %d %s\n%s", code, errOut, out)
	}
	if out, errOut, code := runIn(t, dest, "upgrade", "approve", "--all"); code != 0 || !strings.Contains(out, "  .editorconfig\n") {
		t.Fatalf("approve --all: %d %s\n%s", code, errOut, out)
	}

	out, errOut, code := runIn(t, dest, "upgrade", "finish", "--trailer", "Co-Authored-By: T <t@t>")
	if code != 0 {
		t.Fatalf("upgrade finish: %d %s\n%s", code, errOut, out)
	}
	subject := "chore: upgrade the template from v" + from + " to v" + sessionTo
	record := regexp.MustCompile(`(?m)^record: (.+)$`).FindStringSubmatch(out)
	if !strings.Contains(out, subject) || record == nil {
		t.Fatalf("finish's output:\n%s", out)
	}
	if want := filepath.Join(upgrade.StatePath(dest), upgrade.FinishedDir, "v"+sessionTo+".json"); record[1] != want {
		t.Errorf("finish kept the session at %s, want %s", record[1], want)
	}
	if _, err := os.Stat(record[1]); err != nil {
		t.Errorf("finish kept no record of the session: %v", err)
	}
	if got := gitIn(t, dest, "log", "-1", "--format=%s"); got != subject {
		t.Errorf("main's last commit is %q, want %q", got, subject)
	}
	if parents := strings.Fields(gitIn(t, dest, "log", "-1", "--format=%P")); len(parents) != 2 || parents[0] != head {
		t.Errorf("the merge commit's parents are %v, want main's head %s and the branch", parents, head)
	}
	if body := gitIn(t, dest, "log", "-1", "--format=%B"); !strings.HasSuffix(body, "Co-Authored-By: T <t@t>") {
		t.Errorf("the merge commit does not end with the trailer:\n%s", body)
	}
	if got := gitIn(t, dest, "rev-list", "--count", head+"..HEAD", "--first-parent"); got != "1" {
		t.Errorf("finish put %s commits on main's first-parent line, want one merge commit", got)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, ".editorconfig")); !strings.Contains(string(b), "# changed by template "+sessionTo) {
		t.Errorf("the landed upgrade lacks the template's change to .editorconfig:\n%s", b)
	}
	if _, err := os.Stat(upgrade.WorktreePath(dest)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("finish left the worktree: %v", err)
	}
	if b := gitIn(t, dest, "branch", "--list", upgrade.BranchName(sessionTo)); b != "" {
		t.Errorf("finish left the branch: %s", b)
	}
	if _, err := upgrade.Load(dest); !errors.Is(err, upgrade.ErrNoSession) {
		t.Errorf("finish left the session: %v", err)
	}
	if _, errOut, code := runIn(t, dest, "upgrade", "status"); code != 1 || !strings.Contains(errOut, upgrade.ErrNoSession.Error()) {
		t.Errorf("status with no session: %d %s", code, errOut)
	}
}

// S-1017: abandon removes the upgrade's branch, worktree, and state and
// leaves main as it was; abandon with no session is refused (ADR-0398 §7).
func TestUpgradeSessionAbandonRemovesTheBranchAndState(t *testing.T) {
	t.Parallel()
	dest := sessionProject(t)
	head := gitIn(t, dest, "rev-parse", "HEAD")
	if out, errOut, code := runIn(t, dest, "upgrade", "start"); code != 0 {
		t.Fatalf("upgrade start: %d %s\n%s", code, errOut, out)
	}

	out, errOut, code := runIn(t, dest, "upgrade", "abandon")
	if code != 0 || !strings.Contains(out, "abandoned the template upgrade from 9.9.9 to 10.0.0") || !strings.Contains(out, "removed the branch "+upgrade.BranchName("10.0.0")) {
		t.Fatalf("upgrade abandon: %d %s\n%s", code, errOut, out)
	}
	if b := sessionBranch(t, dest); b != "" {
		t.Errorf("abandon left the branch: %s", b)
	}
	if _, err := os.Stat(upgrade.WorktreePath(dest)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("abandon left the worktree: %v", err)
	}
	if _, err := os.Stat(filepath.Join(upgrade.StatePath(dest), upgrade.SessionFile)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("abandon left the session's state: %v", err)
	}
	if got := gitIn(t, dest, "rev-parse", "HEAD"); got != head {
		t.Errorf("abandon moved main's head from %s to %s", head, got)
	}
	if st := gitIn(t, dest, "status", "--porcelain"); st != "" {
		t.Errorf("abandon left the main checkout changed:\n%s", st)
	}
	if _, errOut, code := runIn(t, dest, "upgrade", "abandon"); code != 1 || !strings.Contains(errOut, upgrade.ErrNoSession.Error()) {
		t.Errorf("abandon with no session: %d %s", code, errOut)
	}
}

// S-1017: start refuses a main checkout with uncommitted changes outside the
// folders flai writes, naming them, and opens no session.
func TestUpgradeSessionStartRefusesADirtyMainCheckout(t *testing.T) {
	t.Parallel()
	dest := sessionProject(t)
	writeFile(t, dest, "plain.txt", "an edit not committed\n")

	_, errOut, code := runIn(t, dest, "upgrade", "start")
	if code == 0 || !strings.Contains(errOut, "uncommitted changes outside the folders flai writes") || !strings.Contains(errOut, "plain.txt") {
		t.Fatalf("start on a dirty main checkout: %d %s", code, errOut)
	}
	if b := sessionBranch(t, dest); b != "" {
		t.Errorf("a refused start made the branch: %s", b)
	}
	if _, err := upgrade.Load(dest); !errors.Is(err, upgrade.ErrNoSession) {
		t.Errorf("a refused start opened a session: %v", err)
	}
}

// I-0510: on a branch left by a replace-all made by hand, the lock is that
// branch's and names the new version, so start judges the checkout before it
// would answer "already at template".
func TestUpgradeSessionStartRefusesOffMainBeforeItReadsTheVersion(t *testing.T) {
	t.Parallel()
	dest := sessionProject(t)
	gitIn(t, dest, "switch", "-q", "-c", "template-upgrade")
	if _, errOut, code := runIn(t, dest, "upgrade", "--replace-all", "--yes"); code != 0 {
		t.Fatalf("the upgrade by hand: %d %s", code, errOut)
	}
	gitIn(t, dest, "add", "-A")
	gitIn(t, dest, "commit", "-q", "-m", "a replace-all by hand")

	out, errOut, code := runIn(t, dest, "upgrade", "start")
	if code == 0 || strings.Contains(out+errOut, "already at template") {
		t.Fatalf("start off main: %d %s%s", code, out, errOut)
	}
	for _, w := range []string{"on the branch template-upgrade", "git switch main", "git branch -m template-upgrade old-template-upgrade"} {
		if !strings.Contains(errOut, w) {
			t.Errorf("the refusal %q lacks %q", errOut, w)
		}
	}
	if _, err := upgrade.Load(dest); !errors.Is(err, upgrade.ErrNoSession) {
		t.Errorf("a refused start opened a session: %v", err)
	}
}

// S-1017: approve takes paths or --all, and refuses both and neither before
// it looks for a project.
func TestUpgradeApproveRefusesBothOrNeither(t *testing.T) {
	t.Parallel()
	if err := upgradeApproveArgs(nil, false); err == nil || !strings.Contains(err.Error(), "give the paths to approve") {
		t.Errorf("neither paths nor --all: %v", err)
	}
	if err := upgradeApproveArgs([]string{"CLAUDE.md"}, true); err == nil || !strings.Contains(err.Error(), "not both (CLAUDE.md)") {
		t.Errorf("paths and --all: %v", err)
	}
	if err := upgradeApproveArgs([]string{"CLAUDE.md"}, false); err != nil {
		t.Errorf("paths alone: %v", err)
	}
	if err := upgradeApproveArgs(nil, true); err != nil {
		t.Errorf("--all alone: %v", err)
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	dir := t.TempDir()
	if _, errOut, code := runIn(t, dir, "upgrade", "approve"); code != 1 || !strings.Contains(errOut, "give the paths to approve") {
		t.Errorf("flai upgrade approve with neither: %d %s", code, errOut)
	}
	if _, errOut, code := runIn(t, dir, "upgrade", "approve", "--all", "CLAUDE.md"); code != 1 || !strings.Contains(errOut, "not both") {
		t.Errorf("flai upgrade approve with both: %d %s", code, errOut)
	}
}
