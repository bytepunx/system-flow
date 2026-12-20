package upgrade

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/lock"
)

// approveNow is when the files in these tests are approved.
var approveNow = time.Date(2026, 12, 19, 12, 0, 0, 0, time.FixedZone("CET", 3600))

// approveAt is approveNow as a session records it.
const approveAt = "2026-12-19T11:00:00Z"

// approveSession saves, in a new main checkout, a session whose worktree
// holds kept.txt and lacks gone.txt, a removed file, and answers the root.
func approveSession(t *testing.T) (string, *Session) {
	t.Helper()
	root := t.TempDir()
	wt := WorktreePath(root)
	sessionWrite(t, wt, "kept.txt", "template line\n")
	sessionWrite(t, StatePath(root), "template/kept.txt", "template line\n")
	s := &Session{To: "2.0.0", Branch: BranchName("2.0.0"), Worktree: wt, StartCommit: "abc"}
	s.Files = []File{
		{Path: "kept.txt", Class: Add, Status: StatusPending},
		{Path: "gone.txt", Class: Remove, Status: StatusPending},
	}
	if err := Save(root, s); err != nil {
		t.Fatal(err)
	}
	return root, s
}

func TestApproveRecordsTheHashAndRefusesAPathTheSessionLacks(t *testing.T) {
	root, _ := approveSession(t)
	for _, bad := range [][]string{{"kept.txt", "other.txt"}, {"/kept.txt"}, {""}} {
		got, err := Approve(root, bad, "operator", approveNow)
		if err == nil || got != nil {
			t.Fatalf("Approve(%q) = %v, %v; want a refusal", bad, got, err)
		}
		if !strings.Contains(err.Error(), "flai upgrade status lists") {
			t.Errorf("the refusal of %q does not point at flai upgrade status: %v", bad, err)
		}
	}
	s, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range s.Files {
		if f.Status != StatusPending {
			t.Errorf("a refused approval approved %s", f.Path)
		}
	}

	got, err := Approve(root, []string{"./gone.txt", "kept.txt", "kept.txt"}, "operator", approveNow)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"kept.txt", "gone.txt"}) {
		t.Errorf("approved %v, want the session's order once each", got)
	}
	s, err = Load(root)
	if err != nil {
		t.Fatal(err)
	}
	kept := s.File("kept.txt")
	if kept.Status != StatusApproved || kept.ApprovedHash != lock.Hash([]byte("template line\n")) || kept.ApprovedBy != "operator" || kept.ApprovedAt != approveAt {
		t.Errorf("kept.txt: %+v", kept)
	}
	// a removed file is approved absent
	if gone := s.File("gone.txt"); gone.Status != StatusApproved || gone.ApprovedHash != "" {
		t.Errorf("gone.txt: %+v", gone)
	}
}

func TestApproveAgainRecordsTheNewContentAndApproveAllOnlyPending(t *testing.T) {
	root, s := approveSession(t)
	if _, err := Approve(root, []string{"kept.txt"}, "operator", approveNow); err != nil {
		t.Fatal(err)
	}
	sessionWrite(t, s.Worktree, "kept.txt", "edited\n")
	got, err := ApproveAll(root, "agent", approveNow)
	if err != nil {
		t.Fatal(err)
	}
	// the edit sent kept.txt back to pending, so ApproveAll takes it too
	if !reflect.DeepEqual(got, []string{"kept.txt", "gone.txt"}) {
		t.Errorf("ApproveAll approved %v", got)
	}
	back, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if k := back.File("kept.txt"); k.ApprovedHash != lock.Hash([]byte("edited\n")) || k.ApprovedBy != "agent" {
		t.Errorf("kept.txt after ApproveAll: %+v", k)
	}
	got, err = ApproveAll(root, "agent", approveNow)
	if err != nil || len(got) != 0 {
		t.Errorf("a second ApproveAll = %v, %v; want none and no error", got, err)
	}
}

func TestApproveAndStatusWithoutASession(t *testing.T) {
	root := t.TempDir()
	if _, err := Approve(root, []string{"a"}, "operator", approveNow); !errors.Is(err, ErrNoSession) {
		t.Errorf("Approve: %v, want ErrNoSession", err)
	}
	if _, err := ApproveAll(root, "operator", approveNow); !errors.Is(err, ErrNoSession) {
		t.Errorf("ApproveAll: %v, want ErrNoSession", err)
	}
	if _, err := StatusOf(root); !errors.Is(err, ErrNoSession) {
		t.Errorf("StatusOf: %v, want ErrNoSession", err)
	}
}

func TestStatusOfCountsEachFileAndSavesARefresh(t *testing.T) {
	root, s := approveSession(t)
	if _, err := Approve(root, []string{"kept.txt", "gone.txt"}, "operator", approveNow); err != nil {
		t.Fatal(err)
	}
	sessionWrite(t, s.Worktree, "kept.txt", "template line\nmine\n")
	st, err := StatusOf(root)
	if err != nil {
		t.Fatal(err)
	}
	if st.Pending != 1 || st.Approved != 1 || len(st.Files) != 2 {
		t.Fatalf("status: %+v", st)
	}
	kept, gone := st.Files[0], st.Files[1]
	if kept.Path != "kept.txt" || kept.Status != StatusPending || kept.ApprovedBy != "" {
		t.Errorf("kept.txt: %+v", kept)
	}
	if !reflect.DeepEqual(kept.Counts, map[string]int{ClassTemplate: 1, ClassProject: 1}) {
		t.Errorf("kept.txt counts %v", kept.Counts)
	}
	if gone.Status != StatusApproved || gone.ApprovedAt != approveAt || gone.Counts == nil || len(gone.Counts) != 0 {
		t.Errorf("gone.txt, absent on every side: %+v", gone)
	}
	back, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if back.File("kept.txt").Status != StatusPending {
		t.Error("StatusOf did not save the file it sent back to pending")
	}
}

// approveFile answers the file StatusOf lists at path, failing t when it
// lists none.
func approveFile(t *testing.T, st *Status, path string) FileStatus {
	t.Helper()
	for _, f := range st.Files {
		if f.Path == path {
			return f
		}
	}
	t.Fatalf("status lists no %s: %+v", path, st.Files)
	return FileStatus{}
}

func TestStatusAfterStartListsEveryFilePendingWithCounts(t *testing.T) {
	f := sessionFixture(t)
	if _, err := Start(f.opts); err != nil {
		t.Fatal(err)
	}
	st, err := StatusOf(f.root)
	if err != nil {
		t.Fatal(err)
	}
	if st.Pending != 4 || st.Approved != 0 || len(st.Files) != 4 {
		t.Fatalf("status: pending %d, approved %d, files %+v", st.Pending, st.Approved, st.Files)
	}
	for _, fs := range st.Files {
		if fs.Status != StatusPending || len(fs.Counts) == 0 {
			t.Errorf("%s: %+v, want pending with counts", fs.Path, fs)
		}
	}
	// the project and the template changed the same line of plain.txt, and
	// the replace left the template's on disk: an unsettled conflict (ADR-0398 §2)
	if plain := approveFile(t, st, "plain.txt"); plain.Counts[ClassConflict] == 0 || plain.Class != Conflict {
		t.Errorf("plain.txt: %+v, want conflict lines", plain)
	}
	if nw := approveFile(t, st, "new.txt"); !reflect.DeepEqual(nw.Counts, map[string]int{ClassTemplate: 1}) {
		t.Errorf("new.txt counts %v, want only one template line", nw.Counts)
	}
	if cl := approveFile(t, st, "CLAUDE.md"); cl.Counts[ClassProject] == 0 || cl.Counts[ClassTemplate] == 0 {
		t.Errorf("CLAUDE.md counts %v, want template and project lines", cl.Counts)
	}
}

func TestApproveInASessionAndAnEditSendsItBack(t *testing.T) {
	f := sessionFixture(t)
	s, err := Start(f.opts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Approve(f.root, []string{"nope.txt"}, "operator", approveNow); err == nil || !strings.Contains(err.Error(), "nope.txt") {
		t.Fatalf("want a refusal naming nope.txt, got %v", err)
	}
	got, err := Approve(f.root, []string{filepath.FromSlash("plain.txt")}, "operator", approveNow)
	if err != nil || !reflect.DeepEqual(got, []string{"plain.txt"}) {
		t.Fatalf("Approve = %v, %v", got, err)
	}
	st, err := StatusOf(f.root)
	if err != nil {
		t.Fatal(err)
	}
	plain := approveFile(t, st, "plain.txt")
	if plain.Status != StatusApproved || plain.ApprovedBy != "operator" || plain.ApprovedAt != approveAt || st.Approved != 1 || st.Pending != 3 {
		t.Errorf("after approving plain.txt: %+v, approved %d, pending %d", plain, st.Approved, st.Pending)
	}
	back, err := Load(f.root)
	if err != nil {
		t.Fatal(err)
	}
	if h := back.File("plain.txt").ApprovedHash; h != lock.Hash([]byte("verbatim v2\n")) {
		t.Errorf("plain.txt approved at %s", h)
	}

	sessionWrite(t, s.Worktree, "plain.txt", "verbatim v2\nedited by project\n")
	st, err = StatusOf(f.root)
	if err != nil {
		t.Fatal(err)
	}
	if plain := approveFile(t, st, "plain.txt"); plain.Status != StatusPending || plain.ApprovedBy != "" {
		t.Errorf("an edit after approval left plain.txt %+v", plain)
	}
	if _, err := Approve(f.root, []string{"plain.txt"}, "operator", approveNow); err != nil {
		t.Fatal(err)
	}
	back, err = Load(f.root)
	if err != nil {
		t.Fatal(err)
	}
	if h := back.File("plain.txt").ApprovedHash; h != lock.Hash([]byte("verbatim v2\nedited by project\n")) {
		t.Errorf("approving again recorded %s, not the new content's hash", h)
	}

	got, err = ApproveAll(f.root, "operator", approveNow)
	if err != nil || len(got) != 3 {
		t.Fatalf("ApproveAll = %v, %v; want the three pending files", got, err)
	}
	if got, err := ApproveAll(f.root, "operator", approveNow); err != nil || len(got) != 0 {
		t.Errorf("a second ApproveAll = %v, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(f.root, "new.txt")); err == nil {
		t.Error("approving wrote to the main checkout")
	}
}
