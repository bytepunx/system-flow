package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/verify"
)

// ADR-0185: the text output names each run, and for one that failed the
// reason and the command to run by hand, quoted for a shell, and where.
func TestPrintAcceptNamesEachInstall(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	a := &app{configPath: configOf(t), out: &out}
	acc := &accepted{Acceptance: &preview.Acceptance{ID: "S-0001"}, Installs: []verify.InstallRun{
		{Project: "web", Command: []string{"pnpm", "install"}, OK: true, Folder: "/main/web"},
		{Project: "site", Command: []string{"sh", "-c", "it's done"}, Error: "exit status 3", Folder: "/main/site", Exit: 3, Output: "boom"},
	}}
	if err := a.printAccept(acc); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"installed web: pnpm install\n",
		`install for site failed: exit status 3; run sh -c 'it'\''s done' in /main/site` + "\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the output lacks %q:\n%s", want, out.String())
		}
	}
}

// ADR-0185: --json names each run's project, command, whether it went, and
// why not, and nothing of where it ran or what it printed.
func TestAcceptJSONNamesEachInstall(t *testing.T) {
	t.Parallel()
	runs := []verify.InstallRun{
		{Project: "web", Command: []string{"pnpm", "install"}, OK: true, Folder: "/main/web"},
		{Project: "site", Command: []string{"sh"}, Error: "exit status 3", Folder: "/main/site", Exit: 3, Output: "boom"},
	}
	got, err := json.Marshal(runs)
	if err != nil {
		t.Fatal(err)
	}
	if want := `[{"project":"web","command":["pnpm","install"],"ok":true},{"project":"site","command":["sh"],"ok":false,"error":"exit status 3"}]`; string(got) != want {
		t.Errorf("installs JSON %s, want %s", got, want)
	}
}

// installRuns is what flai accept --json says of the installs it ran.
type installRuns struct {
	Installs []struct {
		Project string   `json:"project"`
		Command []string `json:"command"`
		OK      bool     `json:"ok"`
		Error   string   `json:"error"`
	} `json:"installs"`
}

// installProject is syncProject with the sub-project web, whose install
// command is command on web/lock.yaml, and S-0001 in review, whose branch
// writes content to rel. Integration: it runs real git.
func installProject(t *testing.T, command, rel, content string) string {
	t.Helper()
	root := syncProject(t)
	m, err := os.ReadFile(filepath.Join(root, manifest.File))
	if err != nil {
		t.Fatal(err)
	}
	m = append(m, "projects:\n  - name: web\n    path: web\n    kind: node\n    install:\n      command: "+command+"\n      paths: [lock.yaml]\n"...)
	if err := os.WriteFile(filepath.Join(root, manifest.File), m, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "web"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "web", "lock.yaml"), []byte("left-pad: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\nweb/installed.txt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "chore: the web sub-project")
	wt := openSyncStory(t, root, 1, "web")
	commitIn(t, wt, rel, content)
	issueStoryInReview(t, root, "S-0001", "T-0001")
	return root
}

// copyLock is an install command that copies the lock file it installs
// from to installed.txt, so a test sees which lock it ran on.
const copyLock = "[sh, -c, 'cp lock.yaml installed.txt']"

// I-0179: accepting a story that changed a sub-project's lock file left the
// main checkout's install as it was, since nothing installed after the
// merge. The acceptance now runs the sub-project's install command in the
// main checkout, on the lock file it merged.
func testAcceptInstallsASubProjectWhoseLockTheStoryChanged(t *testing.T) {
	root := installProject(t, copyLock, "web/lock.yaml", "left-pad: 2\n")

	out, errOut, code := runIn(t, root, "accept", "S-0001")
	if code != 0 {
		t.Fatalf("accept: %d %s", code, errOut)
	}
	got, err := os.ReadFile(filepath.Join(root, "web", "installed.txt"))
	if err != nil || string(got) != "left-pad: 2\n" {
		t.Errorf("the main checkout's install is %q (%v), want the story's lock file", got, err)
	}
	if want := "installed web: sh -c 'cp lock.yaml installed.txt'\n"; !strings.Contains(out, want) {
		t.Errorf("the output lacks %q:\n%s", want, out)
	}
}

// ADR-0185: a story that changes none of a sub-project's install paths runs
// no install.
func testAcceptInstallsNothingForAStoryThatChangesNoInstallPath(t *testing.T) {
	root := installProject(t, copyLock, "web/readme.md", "web\n")

	out, errOut, code := runIn(t, root, "--json", "accept", "S-0001")
	if code != 0 {
		t.Fatalf("accept: %d %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(root, "web", "installed.txt")); !os.IsNotExist(err) {
		t.Errorf("an install ran: %v", err)
	}
	var got installRuns
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got.Installs) != 0 {
		t.Errorf("installs %+v (%v):\n%s", got.Installs, err, out)
	}
}

// ADR-0185: an install that fails leaves the acceptance done and committed
// with exit 0, and --json reports it with its command and why, while what it
// printed goes to standard error, out of the JSON.
func testAcceptReportsAFailedInstallAndStillAccepts(t *testing.T) {
	cmd := "[sh, -c, 'echo boom; exit 3']"
	root := installProject(t, cmd, "web/lock.yaml", "left-pad: 2\n")

	out, errOut, code := runIn(t, root, "--json", "accept", "S-0001")
	if code != 0 {
		t.Fatalf("accept failed with the install: %d %s", code, errOut)
	}
	var got installRuns
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("accept --json: %v\n%s", err, out)
	}
	want := []string{"sh", "-c", "echo boom; exit 3"}
	if len(got.Installs) != 1 || got.Installs[0].Project != "web" || !slices.Equal(got.Installs[0].Command, want) || got.Installs[0].OK || got.Installs[0].Error != "exit status 3" {
		t.Errorf("installs %+v", got.Installs)
	}
	if subject := gitIn(t, root, "log", "-1", "--format=%s"); !strings.Contains(subject, "[S-0001] accept") {
		t.Errorf("the acceptance is not committed: %q", subject)
	}
	if left := gitIn(t, root, "status", "--porcelain"); left != "" {
		t.Errorf("the acceptance left uncommitted: %s", left)
	}
	for _, field := range []string{"boom", `"project":"web"`, `"exit":3`, `"err":"exit status 3"`} {
		if !strings.Contains(errOut, field) {
			t.Errorf("standard error lacks %s:\n%s", field, errOut)
		}
	}
}

// ADR-0185: --dry-run runs no install.
func testAcceptDryRunInstallsNothing(t *testing.T) {
	root := installProject(t, copyLock, "web/lock.yaml", "left-pad: 2\n")

	if _, errOut, code := runIn(t, root, "accept", "--dry-run", "S-0001"); code != 0 {
		t.Fatalf("accept --dry-run: %d %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(root, "web", "installed.txt")); !os.IsNotExist(err) {
		t.Errorf("an install ran: %v", err)
	}
}
