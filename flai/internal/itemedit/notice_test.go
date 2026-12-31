package itemedit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The notices are a log beside the cursors, and stay bounded.
func TestNoticesStayBounded(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if Notices(repo) != nil {
		t.Fatal("none to begin with")
	}
	for i := 0; i < 2*keep+5; i++ {
		Record(repo, Notice{At: "2026-09-20T15:00:00Z", By: "alex", ID: fmt.Sprintf("S-%04d", i), Changed: []string{"title"}})
	}
	all := Notices(repo)
	if len(all) > 2*keep || len(all) < keep || all[len(all)-1].ID != fmt.Sprintf("S-%04d", 2*keep+4) {
		t.Errorf("kept %d, the newest last: %+v", len(all), all[len(all)-1])
	}
	if st, err := os.Stat(NoticesPath(repo)); err != nil || st.Mode().Perm() != 0o600 {
		t.Errorf("the file is the owner's: %v %v", st, err)
	}
}

// An append parses the log's lines only when it cuts the log: every writer of
// the log waits for its lock, and a parse of each line on each append held it
// long enough that 16 writers outwaited lockWait and lost notices (S-0928).
// ok, asked of every line parsed, counts the parses.
func TestAppendParsesTheLogOnlyAtACut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "edits.jsonl")
	parsed := 0
	ok := func(n Notice) bool { parsed++; return validNotice(n) }
	for i := range 3*keep + 1 { // two cuts: at 2*keep lines, and keep appends after
		if err := appendKept(path, Notice{At: "2026-12-10T00:00:00Z", ID: fmt.Sprintf("S-%04d", i)}, ok); err != nil {
			t.Fatal(err)
		}
		want := 0
		if i >= 2*keep {
			want = 2 * keep
		}
		if i == 3*keep {
			want = 4 * keep
		}
		if parsed != want {
			t.Fatalf("append %d: %d lines parsed so far, want %d", i+1, parsed, want)
		}
	}
	lines, err := countLines(path)
	if all, rerr := readKept(path, validNotice); err != nil || rerr != nil || lines != keep+1 || len(all) != lines || all[0].ID != fmt.Sprintf("S-%04d", 2*keep) {
		t.Errorf("after the second cut the log holds its newest %d and the append: %d lines, %d entries, %v %v", keep, lines, len(all), err, rerr)
	}
}

// A line that is no entry, torn or of another flai, counts towards the cut,
// which drops it: the log stays bounded and loses no entry to it.
func TestACutDropsLinesThatAreNoEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "edits.jsonl")
	entry := `{"at":"2026-12-10T00:00:00Z","id":"S-0001"}` + "\n"
	if err := os.WriteFile(path, []byte(entry+strings.Repeat("torn\n", 2*keep-1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := appendKept(path, Notice{At: "2026-12-10T00:00:01Z", ID: "S-0002"}, validNotice); err != nil {
		t.Fatal(err)
	}
	all, err := readKept(path, validNotice)
	if lines, cerr := countLines(path); err != nil || cerr != nil || lines != 2 || len(all) != 2 || all[0].ID != "S-0001" || all[1].ID != "S-0002" {
		t.Errorf("%d lines, entries %+v, %v %v", lines, all, err, cerr)
	}
}

// Writers that record at once, across the cut of the log at 2*keep, lose
// none of the newest notices and tear no line (I-0391). Each writer records
// its own numbered run; with every write under the log's lock the log is the
// newest of all the appends in their order, so it holds as many lines as one
// writer recording them all would leave, and each writer's lines, if any are
// kept, are an unbroken run ending at its last. A cut that drops an append
// made between its read and its write leaves a gap, loses a writer's last,
// or leaves the log a line short.
func TestConcurrentRecordsAcrossACutLoseNoneOfTheNewest(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	const writers, each = 16, 80 // 1280 appends: one cut, at the 1001st
	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			for i := range each {
				Record(repo, Notice{At: "2026-12-09T00:00:00Z", By: fmt.Sprintf("w%02d", w), ID: fmt.Sprintf("S-%04d", i), Changed: []string{"title"}})
			}
		})
	}
	wg.Wait()

	want := 0
	for range writers * each {
		if want >= 2*keep {
			want = keep
		}
		want++
	}
	data, err := os.ReadFile(NoticesPath(repo))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(lines) != want || want < keep {
		t.Fatalf("the log holds %d lines, want %d: appends were lost or kept twice", len(lines), want)
	}
	seen := map[string][]int{}
	for i, line := range lines {
		var n Notice
		if err := json.Unmarshal([]byte(line), &n); err != nil {
			t.Fatalf("line %d is torn: %q: %v", i+1, line, err)
		}
		var seq int
		if _, err := fmt.Sscanf(n.ID, "S-%04d", &seq); err != nil {
			t.Fatalf("line %d names %q: %v", i+1, n.ID, err)
		}
		seen[n.By] = append(seen[n.By], seq)
	}
	// A writer that finished before the newest want appends began is rightly
	// gone; one with any line kept has its last kept too.
	for w := range writers {
		by := fmt.Sprintf("w%02d", w)
		got := seen[by]
		if len(got) == 0 {
			continue
		}
		if got[len(got)-1] != each-1 {
			t.Fatalf("writer %s's last notice, S-%04d, is lost: kept %v", by, each-1, got)
		}
		for i := 1; i < len(got); i++ {
			if got[i] != got[i-1]+1 {
				t.Fatalf("writer %s's notices have a gap after S-%04d: kept %v", by, got[i-1], got)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(repo.CacheDir(), "edits.lock")); err != nil {
		t.Errorf("the edit notices are written under edits.lock: %v", err)
	}
	RecordOverlap(repo, Overlap{At: "2026-12-09T00:00:00Z", By: "alex", ID: "S-0002", Title: "Open", Accepted: "S-0001", Paths: []string{"a.go"}})
	if _, err := os.Stat(filepath.Join(repo.CacheDir(), "overlaps.lock")); err != nil {
		t.Errorf("the overlap notices are written under overlaps.lock: %v", err)
	}
}

// Overlap notices are a log of their own: an older flai reads every line of
// the edit notices as an edit (S-0132).
func TestOverlapsAreALogOfTheirOwn(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	RecordOverlap(repo, Overlap{At: "2026-09-26T18:00:00Z", By: "alex", ID: "S-0002", Title: "Open", Accepted: "S-0001", Paths: []string{"flai/cmd/a.go"}})
	got := Overlaps(repo)
	if len(got) != 1 || got[0].ID != "S-0002" || got[0].Accepted != "S-0001" || len(got[0].Paths) != 1 {
		t.Errorf("overlaps: %+v", got)
	}
	if Notices(repo) != nil {
		t.Errorf("an overlap is not an edit notice: %+v", Notices(repo))
	}
	if OverlapsPath(repo) == NoticesPath(repo) {
		t.Error("two logs, two files")
	}
}

// A notice of claims that grew to overlap names both stories and no
// acceptance (I-0059); a notice written at acceptance before it reads as it
// did, and one that names only one of the two stories is not read.
func TestOverlapsReadOldAndGrownNotices(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(OverlapsPath(repo)), 0o700)
	old := `{"at":"2026-09-26T18:00:00Z","by":"alex","id":"S-0002","title":"Open","accepted":"S-0001","paths":["flai/cmd/a.go"]}` + "\n" +
		`{"at":"2026-09-26T18:00:01Z","by":"claude","id":"S-0003","title":"Half","grew":"S-0003","paths":["docs"]}` + "\n"
	if err := os.WriteFile(OverlapsPath(repo), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	RecordOverlap(repo, Overlap{At: "2026-09-26T18:01:00Z", By: "claude", ID: "S-0004", Title: "Grew", Grew: "S-0004", Reached: "S-0005", Paths: []string{"docs/a.md"}})
	RecordOverlap(repo, Overlap{At: "2026-09-26T18:01:00Z", By: "claude", ID: "S-0005", Title: "Reached", Grew: "S-0004", Reached: "S-0005", Paths: []string{"docs/a.md"}})
	got := Overlaps(repo)
	if len(got) != 3 {
		t.Fatalf("read: %+v", got)
	}
	if o := got[0]; o.ID != "S-0002" || o.Accepted != "S-0001" || o.Cause() != "S-0001" || o.Grew != "" {
		t.Errorf("the old notice: %+v", o)
	}
	if got[1].Cause() != "S-0005" || got[2].Cause() != "S-0004" || got[1].Accepted != "" {
		t.Errorf("each story's cause is the other: %+v", got[1:])
	}
	data, _ := os.ReadFile(OverlapsPath(repo))
	if lines := strings.Split(strings.TrimSpace(string(data)), "\n"); strings.Contains(lines[len(lines)-1], `"accepted"`) {
		t.Errorf("a grown notice names no acceptance, so an older flai passes over it: %s", lines[len(lines)-1])
	}
}

// ADR-0401 §4: a sync notice is a log of its own, read back as written; one
// with an outcome this flai does not know, or no head, is not read; and its
// summary says what landed and what the sync did, for each outcome.
func TestSyncNoticesAreALogOfTheirOwnAndSayWhatTheSyncDid(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if SyncNoticesPath(repo) == OverlapsPath(repo) || SyncNoticesPath(repo) == NoticesPath(repo) {
		t.Fatal("a log of its own")
	}
	base := SyncNotice{At: "2026-12-23T04:00:00Z", By: "flai", ID: "S-0002", Title: "Open", Main: "main", Head: "0123456789abcdef", Landed: []string{"S-0001"}, Paths: []string{"ci.yml", "docs/a.md"}}
	clean, stopped, notRun := base, base, base
	clean.Outcome, clean.Onto = SyncClean, "0123456789abcdef"
	stopped.Outcome, stopped.Conflicts = SyncStopped, []string{"ci.yml"}
	notRun.Outcome, notRun.Why = SyncNotRun, "its worktree has uncommitted changes: notes.txt"
	for _, s := range []SyncNotice{clean, stopped, notRun} {
		RecordSync(repo, s)
	}
	RecordSync(repo, SyncNotice{At: "2026-12-23T04:00:01Z", ID: "S-0003", Head: "abc", Outcome: "rebased"})
	RecordSync(repo, SyncNotice{At: "2026-12-23T04:00:01Z", ID: "S-0003", Outcome: SyncClean})
	got := SyncNotices(repo)
	if len(got) != 3 || got[0].Outcome != SyncClean || got[1].Conflicts[0] != "ci.yml" || got[2].Why == "" || got[0].Landed[0] != "S-0001" {
		t.Fatalf("read: %+v", got)
	}
	if Overlaps(repo) != nil || Notices(repo) != nil {
		t.Errorf("a sync notice is neither an overlap nor an edit: %+v %+v", Overlaps(repo), Notices(repo))
	}
	for _, c := range []struct {
		s    SyncNotice
		want []string
	}{
		{clean, []string{"main moved to 0123456789ab with S-0001 and changed ci.yml, docs/a.md, which S-0002 Open changes too", "flai synced S-0002 cleanly onto 0123456789ab"}},
		{stopped, []string{"stopped on conflicts in ci.yml and flai aborted it, so the branch is as it was", "flai stream sync S-0002 meets the same stop"}},
		{notRun, []string{"flai did not sync S-0002, as its worktree has uncommitted changes: notes.txt", "syncs it"}},
	} {
		for _, w := range c.want {
			if s := c.s.Summary(); !strings.Contains(s, w) {
				t.Errorf("%s summary %q lacks %q", c.s.Outcome, s, w)
			}
		}
	}
	unaborted := stopped
	unaborted.Why = "flai could not abort the rebase: boom, so it waits in the worktree"
	if s := unaborted.Summary(); !strings.Contains(s, "and flai could not abort the rebase: boom") || strings.Contains(s, "as it was") {
		t.Errorf("a rebase not aborted: %s", s)
	}
	edited := stopped
	edited.Aborted, edited.Why = true, "flai aborted it, so the branch is as it was; flai put back, not staged, the edits made meanwhile to a.txt"
	if s := edited.Summary(); !strings.Contains(s, "stopped on conflicts in ci.yml, and "+edited.Why+". Your next task_done or flai stream sync S-0002 meets the same stop") || strings.Contains(s, "Settle it") {
		t.Errorf("a rebase aborted with an edit put back: %s", s)
	}
}

// S-1076 criterion 4: a sync git stopped with no path in conflict says so,
// and what git said, or that git gave no reason, and names no conflicts,
// whether flai aborted it or not; a notice written before GitSaid, with no
// conflicts, reads and says only that the sync stopped.
func TestASyncNoticeGitStoppedWithNoConflictGivesGitsWords(t *testing.T) {
	root := t.TempDir()
	_ = os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	said, none := "error: gpg failed to sign the data", ""
	const unaborted = "flai could not abort the rebase, so it waits in the worktree: boom"
	base := SyncNotice{At: "2026-12-29T04:00:00Z", By: "flai", ID: "S-0002", Title: "Open", Main: "main", Head: "0123456789abcdef", Paths: []string{"ci.yml"}, Outcome: SyncStopped}
	for _, c := range []struct {
		name    string
		gitSaid *string
		why     string
		want    []string
	}{
		{"git's words, aborted", &said, "", []string{
			"git stopped flai's sync of S-0002 with no path in conflict, and flai aborted it, so the branch is as it was. Git said: " + said + ".",
			"Your next task_done or flai stream sync S-0002 meets the same stop until what git said is cleared",
		}},
		{"no reason, aborted", &none, "", []string{
			"git stopped flai's sync of S-0002 with no path in conflict and gave no reason, and flai aborted it, so the branch is as it was.",
			"meets the same stop until what stops git is cleared",
		}},
		{"git's words, not aborted", &said, unaborted, []string{
			"git stopped flai's sync of S-0002 with no path in conflict, and " + unaborted + ". Git said: " + said + ".",
			"Once what git said is cleared, run flai stream sync S-0002 again",
		}},
		{"no reason, not aborted", &none, unaborted, []string{
			"with no path in conflict and gave no reason, and " + unaborted + ".",
			"Once what stops git is cleared, run flai stream sync S-0002 again",
		}},
	} {
		n := base
		n.GitSaid, n.Why = c.gitSaid, c.why
		s := n.Summary()
		for _, w := range c.want {
			if !strings.Contains(s, w) {
				t.Errorf("%s: summary %q lacks %q", c.name, s, w)
			}
		}
		if strings.Contains(s, "conflicts in") || (c.why != "" && strings.Contains(s, "as it was")) || (*c.gitSaid == "" && strings.Contains(s, "Git said")) {
			t.Errorf("%s: summary says more than it knows: %q", c.name, s)
		}
	}

	quiet := base
	quiet.GitSaid = &none
	RecordSync(repo, quiet)
	path := SyncNoticesPath(repo)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.WriteString(`{"at":"2026-12-29T04:00:01Z","by":"flai","id":"S-0003","title":"Old","main":"main","head":"abc","paths":["ci.yml"],"outcome":"stopped"}` + "\n")
	if cerr := f.Close(); err != nil || cerr != nil {
		t.Fatal(err, cerr)
	}
	got := SyncNotices(repo)
	if len(got) != 2 || got[0].GitSaid == nil || *got[0].GitSaid != "" || got[1].GitSaid != nil {
		t.Fatalf("read: %+v", got)
	}
	old := got[1].Summary()
	if !strings.Contains(old, "flai's sync of S-0003 stopped and flai aborted it, so the branch is as it was. Your next task_done or flai stream sync S-0003 meets the same stop") ||
		strings.Contains(old, "conflict") || strings.Contains(old, "git") {
		t.Errorf("an old notice with no conflicts says %q", old)
	}
}
