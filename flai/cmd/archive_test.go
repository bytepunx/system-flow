package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// I-0073: flai archive resolves the threads still open or answered on the
// items it archives (a story and its tasks), naming each as archived, and
// leaves a thread on an item it does not archive open. The dry run names the
// threads and resolves none.
func testArchiveResolvesTheThreadsOnWhatItArchives(t *testing.T) {
	useConfig(t, t.TempDir()+"/cfg.json")
	inEnv(t, "FLAI_AGENT", "alex")
	root := tempProject(t)
	// the author flai archive resolves as is the config's, which a fresh config fills with this
	// host's user: pin it, so the test does not depend on who runs it (I-0013)
	for _, args := range [][]string{
		{"config", "set", "author", "alex"},
		{"story", "new", "Slice"},
		{"task", "new", "--story", "S-0001", "Piece"},
		{"story", "new", "Other"},
		{"thread", "new", "--on", "S-0001", "--by", "alex", "Is the flag right?", "Say which."},
		{"thread", "new", "--on", "T-0001", "--by", "claude", "Is the task done?", "Say so."},
		{"thread", "new", "--on", "S-0002", "--by", "claude", "When is it next?", "Say when."},
		{"thread", "reply", "TH-0001", "--by", "claude", "Use the flag."},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
	}
	// cancelled with its threads left open, as a flai before S-0929 left them
	for _, file := range []string{"stories/S-0001-slice.md", "tasks/T-0001-piece.md"} {
		file = filepath.Join(root, "wip", "kanban", file)
		doc, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(strings.Replace(string(doc), "status: backlog", "status: cancelled", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	out, errOut, code := runIn(t, root, "archive", "S-0001", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("the dry run: %d %s", code, errOut)
	}
	var res struct {
		Archived []string `json:"archived"`
		Resolved []string `json:"resolved_threads"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if got := strings.Join(res.Resolved, " "); got != "TH-0001 TH-0002" {
		t.Errorf("the dry run names the threads it would resolve: %q", got)
	}
	if out, _, _ := runIn(t, root, "archive", "S-0001", "--dry-run"); !strings.Contains(out, "would resolve TH-0001, TH-0002, open or answered on what it archives\n") {
		t.Errorf("the dry run's text names them:\n%s", out)
	}
	for _, id := range []string{"TH-0001", "TH-0002"} {
		if th := thread(t, root, id); !th.Open() {
			t.Errorf("the dry run resolves nothing: %s is %s", id, th.Status)
		}
	}

	out, errOut, code = runIn(t, root, "archive", "S-0001")
	if code != 0 {
		t.Fatalf("the archive: %d %s\n%s", code, errOut, out)
	}
	if !strings.Contains(out, "resolved TH-0001, TH-0002, open or answered on what it archives\n") {
		t.Errorf("the output names the threads resolved:\n%s", out)
	}
	for id, item := range map[string]string{"TH-0001": "S-0001", "TH-0002": "T-0001"} {
		th := thread(t, root, id)
		es := th.Entries()
		last := es[len(es)-1]
		if th.Status != "resolved" || last.Author != "alex" || last.Text != "Resolved: "+item+" was archived" {
			t.Errorf("%s is resolved as %s archived: status %s, last entry %+v", id, item, th.Status, last)
		}
	}
	if th := thread(t, root, "TH-0003"); th.Status != "open" {
		t.Errorf("a thread on another item is left open: %s", th.Status)
	}
	if out, _, _ := runIn(t, root, "check"); strings.Contains(out, "threads.archived") {
		t.Errorf("flai check finds no thread open on an archived item:\n%s", out)
	}
}

// ADR-0120: flai archive closes the conversations still open of the stories
// it archives, each with the entry "Closed: S-0001 was archived" by the
// author, and leaves a conversation between two other stories open. The dry
// run names the conversations and closes none.
func testArchiveClosesTheConversationsOfWhatItArchives(t *testing.T) {
	useConfig(t, t.TempDir()+"/cfg.json")
	inEnv(t, "FLAI_AGENT", "alex")
	root := tempProject(t)
	for _, args := range [][]string{
		{"config", "set", "author", "alex"},
		{"story", "new", "Slice"},
		{"story", "new", "Other"},
		{"story", "new", "Third"},
		{"move", "S-0001", "cancelled", "--reason", "not needed"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
	}
	writeConversation(t, root, "MS-0001", "S-0002", "S-0001", "open")
	writeConversation(t, root, "MS-0002", "S-0002", "S-0003", "open")

	out, errOut, code := runIn(t, root, "archive", "S-0001", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("the dry run: %d %s", code, errOut)
	}
	var res struct {
		Closed []string `json:"closed_messages"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if got := strings.Join(res.Closed, " "); got != "MS-0001" {
		t.Errorf("the dry run names the conversations it would close: %q", got)
	}
	if out, _, _ := runIn(t, root, "archive", "S-0001", "--dry-run"); !strings.Contains(out, "would close MS-0001, open with S-0002\n") {
		t.Errorf("the dry run's text names it with the story it is open with:\n%s", out)
	}
	if c := conversation(t, root, "MS-0001"); c.Status != "open" {
		t.Errorf("the dry run closes nothing: MS-0001 is %s", c.Status)
	}

	out, errOut, code = runIn(t, root, "archive", "S-0001", "--json")
	if code != 0 {
		t.Fatalf("the archive: %d %s\n%s", code, errOut, out)
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || strings.Join(res.Closed, " ") != "MS-0001" {
		t.Errorf("--json lists the conversations closed in closed_messages: %v %s", err, out)
	}
	assertClosedAs(t, root, "Closed: S-0001 was archived", "MS-0001")
	if c := conversation(t, root, "MS-0002"); c.Status != "open" || len(c.Entries()) != 1 {
		t.Errorf("a conversation between two other stories is left open: %s %+v", c.Status, c.Entries())
	}
	if out, _, _ := runIn(t, root, "check"); strings.Contains(out, "messages.") {
		t.Errorf("flai check finds nothing in the conversations:\n%s", out)
	}
}

// The text of flai archive names each conversation it closes with the story
// it was open with, or both stories when it archives both.
func testArchiveNamesTheConversationsItCloses(t *testing.T) {
	useConfig(t, t.TempDir()+"/cfg.json")
	inEnv(t, "FLAI_AGENT", "alex")
	root := tempProject(t)
	for _, args := range [][]string{
		{"config", "set", "author", "alex"},
		{"story", "new", "Slice"},
		{"story", "new", "Other"},
		{"story", "new", "Third"},
		{"move", "S-0001", "cancelled", "--reason", "not needed"},
		{"move", "S-0002", "cancelled", "--reason", "not needed"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
	}
	writeConversation(t, root, "MS-0001", "S-0001", "S-0002", "open")
	writeConversation(t, root, "MS-0002", "S-0003", "S-0002", "open")
	out, errOut, code := runIn(t, root, "archive", "S-0001", "S-0002")
	if code != 0 || !strings.Contains(out, "closed MS-0001, open between S-0001 and S-0002\nclosed MS-0002, open with S-0003\n") {
		t.Fatalf("the archive names the conversations it closed: %d %s\n%s", code, errOut, out)
	}
	assertClosedAs(t, root, "Closed: S-0001 and S-0002 were archived", "MS-0001")
	assertClosedAs(t, root, "Closed: S-0002 was archived", "MS-0002")
}

// I-0377, S-0842: on a board whose accepted state is shipped, flai archive
// refused a story an acceptance had left in shipped, "S-0002 is shipped; only
// done or cancelled items can be archived", because an item read as closed
// only in done or cancelled. It archives such a story with its task, named by
// its ID or, with no ID, among every closed story.
func TestArchiveTakesAStoryInTheAcceptedStateOfTheWorkflow(t *testing.T) {
	root := renamedProject(t)
	mustRun(t, root, "story", "new", "Second")
	// a story reaches shipped only by an acceptance: leave each, as the
	// refused acceptance of I-0377 did, in shipped with its task, unarchived
	mustRun(t, root, "task", "new", "--story", "S-0001", "Step")
	mustRun(t, root, "task", "new", "--story", "S-0002", "Piece")
	for _, m := range [][]string{
		{"S-0001", "ready"}, {"S-0001", "in-progress"}, {"T-0001", "ready"}, {"T-0001", "in-progress"}, {"T-0001", "shipped"}, {"S-0001", "testing"}, {"S-0001", "acceptance-review"},
		{"S-0002", "ready"}, {"S-0002", "in-progress"}, {"T-0002", "ready"}, {"T-0002", "in-progress"}, {"T-0002", "shipped"}, {"S-0002", "testing"}, {"S-0002", "acceptance-review"},
	} {
		mustRun(t, root, "move", m[0], m[1])
	}
	for _, f := range []string{"S-0001-moved.md", "S-0002-second.md"} {
		path := filepath.Join(root, "wip/kanban/stories", f)
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "\nstatus: acceptance-review\n") {
			t.Fatalf("%s is in acceptance-review:\n%s", f, b)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(b), "\nstatus: acceptance-review\n", "\nstatus: shipped\n", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	archived := func(files ...string) {
		t.Helper()
		for _, f := range files {
			b, err := os.ReadFile(filepath.Join(root, "wip/archive/kanban", f))
			if err != nil || !strings.Contains(string(b), "status: shipped\n") {
				t.Errorf("%s is archived in shipped: %v\n%s", f, err, b)
			}
		}
	}
	if out, errOut, code := runIn(t, root, "archive", "S-0001"); code != 0 {
		t.Fatalf("flai archive S-0001 archives a story in shipped: exit %d\n%s%s", code, out, errOut)
	}
	archived("stories/S-0001-moved.md", "tasks/T-0001-step.md")
	if got := stateOf(t, root, "S-0002"); got != "shipped" {
		t.Errorf("archiving S-0001 leaves S-0002 on the board: status %q", got)
	}
	if out, errOut, code := runIn(t, root, "archive"); code != 0 {
		t.Fatalf("flai archive with no ID archives a story in shipped: exit %d\n%s%s", code, out, errOut)
	}
	archived("stories/S-0002-second.md", "tasks/T-0002-piece.md")
}

// TestAsAlex runs the tests whose commands run as the operator's agent name
// alex, as together runs them: FLAI_AGENT alex, set once here, so that they
// run in parallel with each other (S-0548).
func TestAsAlex(t *testing.T) {
	t.Setenv("FLAI_AGENT", "alex")
	together(t,
		testMessagesStayApartFromThreads,
		testArchiveResolvesTheThreadsOnWhatItArchives,
		testArchiveClosesTheConversationsOfWhatItArchives,
		testArchiveNamesTheConversationsItCloses,
		testTouchesLeavesAnEditNotice,
	)
}
