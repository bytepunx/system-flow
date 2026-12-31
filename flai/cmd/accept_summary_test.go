package cmd

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// I-0419, ADR-0363: the main checkout holds an issue's bump, uncommitted,
// and the story's branch wrote the issues summary from its own copy of that
// issue, so the acceptance commits the bump beside the branch's summary.
// The acceptance writes the summary again from the files it commits, so
// main's summary is what its issue files render.
func TestAnAcceptanceWritesTheSummaryAgainFromTheFilesItCommits(t *testing.T) {
	t.Parallel()
	root, _ := orchestratedStoryInReview(t, false)
	now := time.Now()
	open := func(dir string) *workitem.Repo {
		t.Helper()
		repo, err := workitem.Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		return repo
	}
	record := func(repo *workitem.Repo, title string) {
		t.Helper()
		if _, err := issues.New(repo, issues.NewOptions{Title: title, Class: "defect", Cost: "10m", Now: now}); err != nil {
			t.Fatal(err)
		}
		if _, err := issues.WriteSummary(repo, now); err != nil {
			t.Fatal(err)
		}
	}
	// main has an issue at count 1 and its summary
	record(open(root), "The board is slow to load")
	gitIn(t, root, "add", "-A", "--", "design")
	gitIn(t, root, "commit", "-q", "-m", "docs: record I-0001")

	// the branch records another and writes the summary from its own copy of
	// I-0001, at count 1
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	gitIn(t, wt, "rebase", "-q", "main")
	record(open(wt), "The sync is slow")
	gitIn(t, wt, "add", "-A", "--", "design")
	gitIn(t, wt, "commit", "-q", "-m", "docs: [S-0001] record I-0002")

	// the analyzer bumps I-0001 in the main checkout and leaves it
	// uncommitted, the summary as the head has it, so the story's change
	// overwrites nothing uncommitted and the bump goes with the acceptance
	// commit
	repo := open(root)
	list, err := issues.List(repo)
	if err != nil || len(list) != 1 {
		t.Fatalf("main's issues %v: %v", list, err)
	}
	if err := issues.Bump(repo, list[0], "", "", "seen again", now); err != nil {
		t.Fatal(err)
	}
	summary := issues.SummaryPath(repo)
	if st := gitIn(t, root, "status", "--porcelain", "--", summary); st != "" {
		t.Fatalf("the summary must be as the head has it before the acceptance: %q", st)
	}

	if out, errOut, code := runInAt(t, root, landedAt, "accept", "S-0001", "--by", "alex"); code != 0 {
		t.Fatalf("flai accept: %d %s\n%s", code, errOut, out)
	}
	if story := acceptedS0001(t, root); !story.Archived || story.Status != workitem.Done {
		t.Fatalf("S-0001 must be accepted and archived: %s, archived %v", story.Status, story.Archived)
	}
	list, err = issues.List(open(root))
	if err != nil || len(list) != 2 {
		t.Fatalf("main's issues after the acceptance %v: %v", list, err)
	}
	head := gitIn(t, root, "show", "HEAD:"+summary)
	if want := issues.Summary(list, now); !issues.SameSummary(head+"\n", want) {
		t.Errorf("main's summary does not match its issue files:\n%s\nwant\n%s", head, want)
	}
	if st := gitIn(t, root, "status", "--porcelain", "--", "design"); st != "" {
		t.Errorf("the acceptance leaves nothing under design uncommitted: %q", st)
	}
	if b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(summary))); err != nil || !issues.SameSummary(string(b), head+"\n") {
		t.Errorf("the main checkout's summary is not the head's: %v\n%s", err, b)
	}
}
