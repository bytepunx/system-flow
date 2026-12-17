package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/planning"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0210: flai touches suggest is a subcommand, while flai touches <id>
// <path> still sets touches; it refuses what is not a story, and a story with
// nothing to start from, before it reads git.
func TestTouchesSuggestRoutesAndRefuses(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	for _, step := range [][]string{{"epic", "new", "E"}, {"story", "new", "S", "--epic", "E-0001"}, {"task", "new", "T", "--story", "S-0001"}} {
		if _, errOut, code := runIn(t, root, step...); code != 0 {
			t.Fatalf("%v: %s", step, errOut)
		}
	}
	if out, errOut, code := runIn(t, root, "touches", "S-0001", "a/b/"); code != 0 || out != "S-0001 touches a/b\n" {
		t.Errorf("touches still sets: %d %q %s", code, out, errOut)
	}
	for _, id := range []string{"E-0001", "T-0001"} {
		if _, errOut, code := runIn(t, root, "touches", "suggest", id); code == 0 || !strings.Contains(errOut, id+" is not a story") || !strings.Contains(errOut, "flai touches suggest S-nnnn <path>") {
			t.Errorf("suggest %s: %d %s", id, code, errOut)
		}
	}
	if _, _, code := runIn(t, root, "touches", "S-0001", "--clear"); code != 0 {
		t.Fatal("clear")
	}
	if _, errOut, code := runIn(t, root, "touches", "suggest", "S-1"); code == 0 || !strings.Contains(errOut, "S-0001 touches nothing and no path was given") || !strings.Contains(errOut, "flai touches suggest S-0001 <path>") || !strings.Contains(errOut, "flai touches suggest S-0001 --refs <name>") {
		t.Errorf("suggest with no seeds: %d %s", code, errOut)
	}
	if _, errOut, code := runIn(t, root, "touches", "suggest"); code == 0 || !strings.Contains(errOut, "requires at least 1 arg") {
		t.Errorf("suggest with no ID: %d %s", code, errOut)
	}
}

// S-0211: setting a story's touches leaves an edit notice, as flai edit does,
// naming touches and who set them, so that flai serve plans the story again;
// showing them, or setting what is already there, leaves none.
func testTouchesLeavesAnEditNotice(t *testing.T) {
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	inEnv(t, "FLAI_AGENT", "alex")
	root := tempProject(t)
	for _, step := range [][]string{{"epic", "new", "E"}, {"story", "new", "S", "--epic", "E-0001"}, {"touches", "S-0001", "a/b"}, {"touches", "S-0001"}, {"touches", "S-0001", "a/b"}} {
		if _, errOut, code := runIn(t, root, step...); code != 0 {
			t.Fatalf("%v: %s", step, errOut)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	var touched []itemedit.Notice
	for _, n := range itemedit.Notices(repo) {
		if slices.Contains(n.Changed, "touches") {
			touched = append(touched, n)
		}
	}
	if len(touched) != 1 || touched[0].ID != "S-0001" || touched[0].By != "alex" || touched[0].Type != workitem.Story || touched[0].At == "" {
		t.Errorf("one touches notice by alex on S-0001, got %+v", touched)
	}
}

// I-0071: flai touches takes a path that starts with a dot, as flai edit
// does, and refuses one that leaves the repository, writing nothing.
func TestTouchesTakesADotPathAndRefusesOneOutside(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	for _, step := range [][]string{{"epic", "new", "E"}, {"story", "new", "S", "--epic", "E-0001"}} {
		if _, errOut, code := runIn(t, root, step...); code != 0 {
			t.Fatalf("%v: %s", step, errOut)
		}
	}
	if out, errOut, code := runIn(t, root, "touches", "S-0001", ".github/workflows/", "flai", ".github/workflows"); code != 0 || out != "S-0001 touches .github/workflows, flai\n" {
		t.Errorf("a dot path: %d %q %s", code, out, errOut)
	}
	file := filepath.Join(root, "wip/kanban/stories/S-0001-s.md")
	before := read(t, file)
	for _, touch := range []string{"../x", "/etc", "a,b"} {
		if _, errOut, code := runIn(t, root, "touches", "S-0001", touch); code == 0 || !strings.Contains(errOut, "give a repository path or component name") {
			t.Errorf("touch %q: %d %s", touch, code, errOut)
		}
	}
	if read(t, file) != before {
		t.Error("no refusal wrote anything")
	}
}

// I-0067: paths given alone replace an item's touches, as the help says;
// --add adds to them and --remove takes out, leaving the rest. --remove of a
// path the item does not touch, either flag with no path, and two of the
// flags together are refused, writing nothing.
func TestTouchesAddsRemovesAndReplaces(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	for _, step := range [][]string{{"epic", "new", "E"}, {"story", "new", "S", "--epic", "E-0001", "--touches", "a,b"}} {
		if _, errOut, code := runIn(t, root, step...); code != 0 {
			t.Fatalf("%v: %s", step, errOut)
		}
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--add", "c", "a", "d/"}, "S-0001 touches a, b, c, d\n"},
		{[]string{"--remove", "b", "d"}, "S-0001 touches a, c\n"},
		{[]string{"x", "y"}, "S-0001 touches x, y\n"},
		{[]string{"--remove", "x", "y"}, "S-0001 touches nothing\n"},
	} {
		if out, errOut, code := runIn(t, root, append([]string{"touches", "S-0001"}, c.args...)...); code != 0 || out != c.want {
			t.Errorf("%v: %d %q %s", c.args, code, out, errOut)
		}
	}
	if _, errOut, code := runIn(t, root, "touches", "S-0001", "a"); code != 0 {
		t.Fatal(errOut)
	}
	file := filepath.Join(root, "wip/kanban/stories/S-0001-s.md")
	before := read(t, file)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--remove", "z"}, "S-0001 does not touch z; it touches a"},
		{[]string{"--add"}, "--add and --remove need the paths to change"},
		{[]string{"--remove"}, "--add and --remove need the paths to change"},
		{[]string{"--add", "--remove", "b"}, "none of the others can be"},
		{[]string{"--add", "--clear", "b"}, "none of the others can be"},
	} {
		if _, errOut, code := runIn(t, root, append([]string{"touches", "S-0001"}, c.args...)...); code == 0 || !strings.Contains(errOut, c.want) {
			t.Errorf("%v: %d %s", c.args, code, errOut)
		}
	}
	if read(t, file) != before {
		t.Error("no refusal wrote anything")
	}
	if out, _, code := runIn(t, root, "touches", "--help"); code != 0 || !strings.Contains(out, "given alone replace the item's touches") {
		t.Errorf("the help says paths alone replace:\n%s", out)
	}
}

// S-0210: the seeds are the story's touches, its own and its tasks' not
// cancelled, a component named by a tag read as its path, and the paths
// given; the files changed with them on the main branch are counted.
func TestTouchesSuggestCountsFilesChangedWithTheSeeds(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nprojects:\n  - name: cli\n    path: cli\n    kind: go\n    tags: [command]\n"), 0o644)
	r := execx.System{}
	gitRun := func(args ...string) {
		t.Helper()
		if out, err := r.Run(root, "git", args...); err != nil {
			t.Fatalf("git %v: %s %v", args, out, err)
		}
	}
	commit := func(subject string, files ...string) {
		t.Helper()
		for _, f := range files {
			_ = os.MkdirAll(filepath.Join(root, filepath.Dir(f)), 0o755)
			_ = os.WriteFile(filepath.Join(root, f), []byte(subject+"\n"), 0o644)
		}
		gitRun("add", "-A")
		gitRun("commit", "-q", "-m", subject)
	}
	gitRun("init", "-q", "-b", "main")
	gitRun("config", "user.email", "t@t")
	gitRun("config", "user.name", "t")
	// flai's cache, the edit notices among it, is ignored as a project's is
	_ = os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644)
	commit("init")
	for _, step := range [][]string{
		{"story", "new", "S"}, {"task", "new", "T", "--story", "S-0001"}, {"task", "new", "U", "--story", "S-0001"},
		{"touches", "S-0001", "command"}, {"touches", "T-0001", "docs/guide.md"}, {"touches", "T-0002", "web"},
		{"move", "T-0002", "cancelled", "--reason", "dropped", "--yes"},
	} {
		if _, errOut, code := runIn(t, root, step...); code != 0 {
			t.Fatalf("%v: %s", step, errOut)
		}
	}
	commit("feat: [S-0001] a", "cli/a.go", "lib/x.go", "lib/y.go")
	commit("feat: b", "cli/b.go", "lib/x.go")
	commit("fix: c", "docs/guide.md", "lib/z.go")
	commit("feat: d", "web/w.go", "lib/z.go")
	commit("chore: publish flai 1.0.0", "cli/CHANGELOG.md", "CHANGELOG.md")

	out, errOut, code := runIn(t, root, "touches", "suggest", "S-0001", "--min", "1", "--json")
	if code != 0 {
		t.Fatalf("suggest --json: %d %s", code, errOut)
	}
	var got touchesSuggestion
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	want := touchesSuggestion{ID: "S-0001", Seeds: []string{"cli", "docs/guide.md"}, Suggestions: planning.Suggestions{
		Commits: 5, SeedCommits: 3, Suggestions: []planning.Suggestion{
			{Path: "lib/x.go", Count: 2, Share: 2.0 / 3},
			{Path: "lib/y.go", Count: 1, Share: 1.0 / 3},
			{Path: "lib/z.go", Count: 1, Share: 1.0 / 3},
		},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("suggest --json:\n got %+v\nwant %+v", got, want)
	}
	for _, key := range []string{`"id"`, `"seeds"`, `"commits"`, `"seed_commits"`, `"suggestions"`, `"path"`, `"count"`, `"share"`} {
		if !strings.Contains(out, key) {
			t.Errorf("suggest --json has no %s: %s", key, out)
		}
	}

	out, errOut, code = runIn(t, root, "touches", "suggest", "S-1")
	if wantOut := "S-0001 from cli, docs/guide.md: 3 of 5 commits changed them\nlib/x.go  2   67%\n"; code != 0 || out != wantOut {
		t.Errorf("suggest: %d %q %s, want %q", code, out, errOut, wantOut)
	}
	out, errOut, code = runIn(t, root, "touches", "suggest", "S-0001", "web/", "--min", "1", "--limit", "1")
	if wantOut := "S-0001 from cli, docs/guide.md, web: 4 of 5 commits changed them\nlib/x.go  2   50%\n"; code != 0 || out != wantOut {
		t.Errorf("suggest with a path and a limit: %d %q %s, want %q", code, out, errOut, wantOut)
	}
	out, errOut, code = runIn(t, root, "touches", "suggest", "S-0001", "--min", "3")
	if code != 0 || !strings.Contains(out, "no other file was changed with them often enough; lower --min") {
		t.Errorf("suggest with none: %d %q %s", code, out, errOut)
	}
	out, errOut, code = runIn(t, root, "touches", "suggest", "S-0001", "flaiover")
	if code != 0 || !strings.Contains(out, "S-0001 from cli, docs/guide.md, flaiover: 3 of 5") {
		t.Errorf("suggest with a path that changed nothing: %d %q %s", code, out, errOut)
	}
	if _, errOut, code := runIn(t, root, "story", "new", "Other"); code != 0 {
		t.Fatal(errOut)
	}
	out, errOut, code = runIn(t, root, "touches", "suggest", "S-0002", "flaiover")
	if code != 0 || !strings.Contains(out, "S-0002 from flaiover: 0 of 5 commits changed them\nno commit on the main branch changed them") {
		t.Errorf("suggest with no seed commit: %d %q %s", code, out, errOut)
	}
}

// I-0469: a story that removes a key touches the file that defines it, and
// co-change, which counts what changed with that file, lists none of the
// files that name the key: S-0945's callers. --refs lists every one, in the
// text and in --json, and leaves out the folders flai writes; with --refs, a
// story that touches nothing is not refused.
func TestTouchesSuggestRefsListsTheFilesThatNameWhatAStoryRemoves(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	r := execx.System{}
	gitRun := func(args ...string) {
		t.Helper()
		if out, err := r.Run(root, "git", args...); err != nil {
			t.Fatalf("git %v: %s %v", args, out, err)
		}
	}
	commit := func(subject string, files map[string]string) {
		t.Helper()
		for f, text := range files {
			_ = os.MkdirAll(filepath.Join(root, filepath.Dir(f)), 0o755)
			_ = os.WriteFile(filepath.Join(root, f), []byte(text), 0o644)
		}
		gitRun("add", "-A")
		gitRun("commit", "-q", "-m", subject)
	}
	gitRun("init", "-q", "-b", "main")
	gitRun("config", "user.email", "t@t")
	gitRun("config", "user.name", "t")
	_ = os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644)
	commit("init", nil)
	for _, step := range [][]string{{"story", "new", "Remove providers"}, {"story", "new", "Other"}, {"touches", "S-0001", "cli/keys.go"}} {
		if _, errOut, code := runIn(t, root, step...); code != 0 {
			t.Fatalf("%v: %s", step, errOut)
		}
	}
	commit("feat: callers", map[string]string{
		"cli/guard.go":         "if m.providers != nil {}\n",
		"web/form.ts":          "const providers = [];\n",
		"design/system/x.md":   "The `providers` map.\n",
		"cli/other.go":         "providersMap := 1\n",
		"wip/agents/S-0001.md": "providers\n",
	})
	commit("feat: the key", map[string]string{"cli/keys.go": "providers map[string]string\n"})
	commit("fix: the key", map[string]string{"cli/keys.go": "providers map[string]any\n", "lib/z.go": "z\n"})

	out, errOut, code := runIn(t, root, "touches", "suggest", "S-0001", "--min", "1", "--json")
	if code != 0 {
		t.Fatalf("suggest --json: %d %s", code, errOut)
	}
	var plain touchesSuggestion
	if err := json.Unmarshal([]byte(out), &plain); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	callers := []string{"cli/guard.go", "design/system/x.md", "web/form.ts"}
	for _, s := range plain.Suggestions.Suggestions {
		if slices.Contains(callers, s.Path) {
			t.Errorf("co-change lists the caller %s, so it does not reproduce I-0469: %s", s.Path, out)
		}
	}
	if plain.Refs != nil || strings.Contains(out, `"refs"`) {
		t.Errorf("suggest without --refs gives refs: %s", out)
	}

	out, errOut, code = runIn(t, root, "touches", "suggest", "S-0001", "--min", "1", "--refs", "providers", "--refs", "nowhere", "--json")
	if code != 0 {
		t.Fatalf("suggest --refs --json: %d %s", code, errOut)
	}
	var got touchesSuggestion
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	want := []storygit.Refs{
		{Word: "providers", Files: []string{"cli/guard.go", "cli/keys.go", "design/system/x.md", "web/form.ts"}},
		{Word: "nowhere", Files: []string{}},
	}
	if !reflect.DeepEqual(got.Refs, want) || !reflect.DeepEqual(got.Suggestions, plain.Suggestions) {
		t.Errorf("suggest --refs --json:\n got %+v\nwant refs %+v beside %+v", got, want, plain.Suggestions)
	}

	out, errOut, code = runIn(t, root, "touches", "suggest", "S-1", "--refs", "providers", "--refs", "nowhere")
	wantOut := "S-0001 from cli/keys.go: 2 of 4 commits changed them\nno other file was changed with them often enough; lower --min to see more\n" +
		"4 files name providers:\n  cli/guard.go\n  cli/keys.go\n  design/system/x.md\n  web/form.ts\n" +
		"no tracked file outside the folders flai writes names nowhere\n"
	if code != 0 || out != wantOut {
		t.Errorf("suggest --refs:\n got %d %q %s\nwant %q", code, out, errOut, wantOut)
	}

	out, errOut, code = runIn(t, root, "touches", "suggest", "S-0002", "--refs", "providers")
	wantOut = "S-0002 touches nothing and no path was given, so nothing changed with it is counted\n" +
		"4 files name providers:\n  cli/guard.go\n  cli/keys.go\n  design/system/x.md\n  web/form.ts\n"
	if code != 0 || out != wantOut {
		t.Errorf("suggest --refs with no seeds:\n got %d %q %s\nwant %q", code, out, errOut, wantOut)
	}
}

// S-0468: flai touches refuses a task a folder touch it adds, replacing or
// with --add, writing nothing, and names the folder, its file count, and what
// to do instead; it keeps one the task already had, takes a file and a path
// to be made, and leaves a story's folder touch alone; flai task new
// --touches refuses one as well (ADR-0188).
func TestTouchesRefusesATaskAFolderTouch(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	for _, p := range []string{"flai/cmd/a.go", "flai/cmd/b.go"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range [][]string{{"epic", "new", "E"}, {"story", "new", "S", "--epic", "E-0001", "--touches", "flai/cmd"}, {"task", "new", "T", "--story", "S-0001", "--touches", "flai/cmd/a.go"}} {
		if _, errOut, code := runIn(t, root, step...); code != 0 {
			t.Fatalf("%v: %s", step, errOut)
		}
	}
	const refusal = "T-0001's touch flai/cmd is a folder holding 2 files: a task takes no folder touch (ADR-0188); name the files the task changes, or leave the folder to the story's touches with a ### Planning note"
	file := filepath.Join(root, "wip/kanban/tasks/T-0001-t.md")
	before := read(t, file)
	for _, args := range [][]string{{"flai/cmd"}, {"--add", "flai/cmd/"}} {
		if _, errOut, code := runIn(t, root, append([]string{"touches", "T-0001"}, args...)...); code == 0 || !strings.Contains(errOut, refusal) {
			t.Errorf("%v: %d %s", args, code, errOut)
		}
	}
	if read(t, file) != before {
		t.Error("no refusal wrote anything")
	}
	if _, errOut, code := runIn(t, root, "task", "new", "U", "--story", "S-0001", "--touches", "flai/cmd"); code == 0 || !strings.Contains(errOut, "T-0002's touch flai/cmd is a folder holding 2 files") {
		t.Errorf("task new: %d %s", code, errOut)
	}
	if out, errOut, code := runIn(t, root, "touches", "T-0001", "--add", "flai/cmd/b.go", "flai/new"); code != 0 || out != "T-0001 touches flai/cmd/a.go, flai/cmd/b.go, flai/new\n" {
		t.Errorf("a file and a path to be made: %d %q %s", code, out, errOut)
	}
	// a task written before the rule keeps its folder touch
	if err := os.WriteFile(file, []byte(strings.Replace(read(t, file), "touches: [flai/cmd/a.go, flai/cmd/b.go, flai/new]", "touches: [flai/cmd]", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, errOut, code := runIn(t, root, "touches", "T-0001", "--add", "flai/cmd/a.go"); code != 0 || out != "T-0001 touches flai/cmd, flai/cmd/a.go\n" {
		t.Errorf("a folder touch the task had: %d %q %s", code, out, errOut)
	}
	if out, errOut, code := runIn(t, root, "touches", "S-0001", "flai/cmd", "flai"); code != 0 || out != "S-0001 touches flai/cmd, flai\n" {
		t.Errorf("a story's folder touch: %d %q %s", code, out, errOut)
	}
}

// S-0468: under FLAI_ROLE=plan, flai touches and flai edit --touches refuse
// a story a folder touch its Planning note does not name, writing nothing,
// and take a file and a path to be made; once the note names the folder it
// is taken; another author's story folder touch is taken (ADR-0188).
func TestTouchesHoldsThePlannersStoryFolderTouchToItsNote(t *testing.T) {
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	t.Setenv("FLAI_AGENT", "alex")
	root := tempProject(t)
	for _, p := range []string{"flai/cmd/a.go", "flai/cmd/b.go"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range [][]string{{"epic", "new", "E"}, {"story", "new", "S", "--epic", "E-0001"}} {
		if _, errOut, code := runIn(t, root, step...); code != 0 {
			t.Fatalf("%v: %s", step, errOut)
		}
	}
	file := filepath.Join(root, "wip/kanban/stories/S-0001-s.md")
	before := read(t, file)

	t.Setenv("FLAI_ROLE", "plan")
	const refusal = "S-0001's touch flai/cmd is a folder holding 2 files: the planner's folder touch on a story needs the story's Planning note to name it (ADR-0188); name the files the story changes, or name flai/cmd under ### Planning in the story's Notes with why files may be added there"
	for _, args := range [][]string{{"touches", "S-0001", "flai/cmd"}, {"touches", "S-0001", "--add", "flai/cmd/"}, {"edit", "S-0001", "--touches", "flai/cmd"}} {
		if _, errOut, code := runIn(t, root, args...); code == 0 || !strings.Contains(errOut, refusal) {
			t.Errorf("%v: %d %s", args, code, errOut)
		}
	}
	if read(t, file) != before {
		t.Error("no refusal wrote anything")
	}
	if out, errOut, code := runIn(t, root, "touches", "S-0001", "flai/cmd/a.go", "flai/new"); code != 0 || out != "S-0001 touches flai/cmd/a.go, flai/new\n" {
		t.Errorf("a file and a path to be made: %d %q %s", code, out, errOut)
	}
	noted := strings.Replace(read(t, file), "## Notes\n", "## Notes\n\n### Planning\n\n`flai/cmd` because each new command adds a file there.\n", 1)
	if err := os.WriteFile(file, []byte(noted), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, errOut, code := runIn(t, root, "touches", "S-0001", "--add", "flai/cmd"); code != 0 || out != "S-0001 touches flai/cmd/a.go, flai/new, flai/cmd\n" {
		t.Errorf("the note admits the folder: %d %q %s", code, out, errOut)
	}

	t.Setenv("FLAI_ROLE", "")
	if out, errOut, code := runIn(t, root, "touches", "S-0001", "flai"); code != 0 || out != "S-0001 touches flai\n" {
		t.Errorf("another author's story folder touch: %d %q %s", code, out, errOut)
	}
}
