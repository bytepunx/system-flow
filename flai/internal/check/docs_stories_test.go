package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// gates is the story I-0414's line lists as still to come.
const gates = "S-0808"

// writeStory writes the story gates with status under repo's stories, as a
// hand-written fixture: what the docs rule reads is its ID and status.
func writeStory(t *testing.T, repo *workitem.Repo, status string) {
	t.Helper()
	id := gates
	writeFile(t, filepath.Join(repo.Root, "wip/kanban/stories", id+"-gates.md"), "---\nid: "+id+"\ntype: story\nnature: feature\ntitle: Gates\nstatus: "+status+
		"\nparent: E-0001\nowner: t\ncreated: 2026-08-25T09:00:00Z\nupdated: 2026-08-25T09:00:00Z\ntags: []\n---\n\n# "+id+" Gates\n\n## Goal\n\ng\n\n## Acceptance criteria\n\n- [ ] works\n\n## Tasks\n\n## Notes\n")
}

// unstartedFindings runs the check on repo and returns its
// docs.unstarted-story findings and the run.
func unstartedFindings(t *testing.T, repo *workitem.Repo) ([]Finding, *Result) {
	t.Helper()
	res, err := Run(repo, now)
	if err != nil {
		t.Fatal(err)
	}
	var out []Finding
	for _, f := range res.Findings {
		if f.Rule == "docs.unstarted-story" {
			out = append(out, f)
		}
	}
	return out, res
}

// I-0414, ADR-0324: a design document's line that lists S-0808, in backlog,
// as still to come gets one advisory docs.unstarted-story on that line, and
// so does one naming a ready story; a done or in-progress story, an ID in a
// code span or a fenced block, a longer token, and an ADR give none.
func TestUnstartedStory(t *testing.T) {
	repo := overlapProject(t)
	mustItem(t, repo, workitem.Epic, "E", "")
	const doc = "design/system/workflow.md"
	const line = "The close-out reads the suites, and, still to come, the acceptance's gates (S-0808)."
	write := func(body string) {
		t.Helper()
		writeFile(t, filepath.Join(repo.Root, doc), "---\ntitle: Workflow\nupdated: 2026-11-28\nstatus: active\ntopics: [all]\n---\n\n# Workflow\n\n"+body+"\n")
	}
	write(line)

	for _, status := range []string{"backlog", "ready"} {
		writeStory(t, repo, status)
		got, res := unstartedFindings(t, repo)
		want := doc + " names S-0808, which is in " + status + ": describe what is true now and leave a story's plan to the board, since a list of stories still to come is the line each later sibling rewrites (ADR-0324)"
		if len(got) != 1 || got[0].Path != doc || got[0].Line != 10 || got[0].Level != Warning || !got[0].advisory || got[0].Message != want {
			t.Fatalf("S-0808 in %s: docs.unstarted-story = %+v, want one advisory on %s:10: %s", status, got, doc, want)
		}
		if res.Advisory < 1 {
			t.Errorf("S-0808 in %s: the finding is not counted advisory: %+v", status, res)
		}
	}

	writeStory(t, repo, "backlog")
	write(line + " Again S-0808, and S-0808-gates.md.")
	if got, _ := unstartedFindings(t, repo); len(got) != 1 {
		t.Errorf("a line naming S-0808 three times gives one finding: %+v", got)
	}

	for name, body := range map[string]string{
		"a code span":          "The close-out reads the suites, and, still to come, the acceptance's gates (`S-0808`).",
		"a double code span":   "Still to come: ``the gates of S-0808``.",
		"a fenced block":       "Before.\n\n```text\nstill to come: S-0808\n```\n\nAfter.",
		"a tilde fenced block": "~~~\nS-0808\n~~~",
		"a lowercase anchor":   "See [the gates](#s-0808-gates).",
		"a longer token":       "XS-0808, S-08080, S-0808a, T-S-0808.",
		"no story ID":          "The acceptance's gates read the suites.",
	} {
		write(body)
		if got, _ := unstartedFindings(t, repo); len(got) != 0 {
			t.Errorf("%s: docs.unstarted-story = %+v, want none", name, got)
		}
	}

	write("Before.\n\n```text\nstill to come: S-0808\n```\n\nAfter S-0808.")
	if got, _ := unstartedFindings(t, repo); len(got) != 1 || got[0].Line != 16 {
		t.Errorf("a line after a closed fence is read: %+v, want one on line 16", got)
	}

	write(line)
	for _, status := range []string{"in-progress", "done", "cancelled"} {
		writeStory(t, repo, status)
		if got, _ := unstartedFindings(t, repo); len(got) != 0 {
			t.Errorf("S-0808 %s: docs.unstarted-story = %+v, want none", status, got)
		}
	}
	write("Still to come: S-0999, which no story is.")
	if got, _ := unstartedFindings(t, repo); len(got) != 0 {
		t.Errorf("an ID no story has: docs.unstarted-story = %+v, want none", got)
	}

	writeStory(t, repo, "backlog")
	write("Nothing to come.")
	writeFile(t, filepath.Join(repo.Root, "design/adrs/0001-gates.md"), "---\nid: ADR-0001\ntitle: Gates\nstatus: accepted\ndate: 2026-11-28\n---\n\n# ADR-0001 Gates\n\n## Decision\n\nThe gates come in S-0808.\n")
	writeFile(t, filepath.Join(repo.Root, "docs/users/guide.md"), "---\ntitle: Guide\nupdated: 2026-11-28\nstatus: active\n---\n\n# Guide\n\nS-0808 adds the gates.\n")
	got, _ := unstartedFindings(t, repo)
	if len(got) != 1 || !strings.HasSuffix(got[0].Path, "docs/users/guide.md") || got[0].Line != 9 {
		t.Errorf("an ADR gives none and a docs file gives one: %+v", got)
	}
}
