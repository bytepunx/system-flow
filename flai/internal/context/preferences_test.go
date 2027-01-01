package context

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const preferencesFile = "design/system/operator-preferences.md"

// preferencesRepo is strategicRepo with a record of three entries, the second
// struck, on a topic the delegate's role does not name.
func preferencesRepo(t *testing.T) *workitem.Repo {
	t.Helper()
	repo, _, _ := strategicRepo(t)
	now := time.Date(2026, 10, 3, 9, 0, 0, 0, time.UTC)
	for _, rule := range []string{"Keep a rule strict", "Avoid spend", "Assume it runs hosted"} {
		if _, err := preferences.Add(repo, preferences.AddOptions{Rule: rule, Applies: "always", Threads: []string{"TH-0001"}, Kind: preferences.Stated, Now: now}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := preferences.Strike(repo, preferences.StrikeOptions{ID: "P-02", By: "alex", Now: now}); err != nil {
		t.Fatal(err)
	}
	editRecord(t, repo, "topics: [orchestration, delegate]", "topics: [elsewhere]")
	return repo
}

func editRecord(t *testing.T, repo *workitem.Repo, old, new string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo.Root, filepath.FromSlash(preferencesFile)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("the record holds no %q:\n%s", old, data)
	}
	writeRepo(t, repo, preferencesFile, strings.Replace(string(data), old, new, 1))
}

func decidePack(t *testing.T, repo *workitem.Repo, budget string) *Pack {
	t.Helper()
	p, err := ForStrategic(repo, conventions.RoleDecide, "", "", budget)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// preferenceItems are the pack's items on the record.
func preferenceItems(p *Pack) []Item {
	var out []Item
	for _, it := range p.Items {
		if it.Path == preferencesFile {
			out = append(out, it)
		}
	}
	return out
}

// S-1139 criterion 4: the delegate's pack holds each preference that applies,
// whole and once, before the briefs, and no struck one, whatever the budget
// and its role's topics, in the printed pack and across the parts.
func TestTheDelegatesPackHoldsEveryPreference(t *testing.T) {
	repo := preferencesRepo(t)
	rec, err := preferences.Read(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ budget, exceeded string }{
		{"", ""},
		{"1", ExceededConventions},
		{"2000", ExceededNamed},
	} {
		p := decidePack(t, repo, c.budget)
		if p.Exceeded != c.exceeded {
			t.Errorf("budget %q: exceeded %q, want %q, at %d bytes", c.budget, p.Exceeded, c.exceeded, p.Size.Bytes)
		}
		got := preferenceItems(p)
		if len(got) != 1 || p.Items[0].Path != preferencesFile || got[0].Step != StepNamed || got[0].Reason != PreferencesReason {
			t.Fatalf("budget %q: items on the record %+v", c.budget, got)
		}
		for name, text := range map[string]string{"pack": p.Header() + p.Body(), "parts": partsText(p)} {
			for _, e := range rec.Entries {
				if n := strings.Count(text, "- **Rule:** "+e.Rule+"\n"); n != 1 {
					t.Errorf("budget %q: the %s holds %s %d times", c.budget, name, e.ID, n)
				}
			}
			if strings.Contains(text, "Avoid spend") || strings.Contains(text, "## Struck") {
				t.Errorf("budget %q: the %s holds the struck entry", c.budget, name)
			}
			if !strings.Contains(text, "When two entries disagree") || !strings.Contains(text, "preferences: 2 of the operator's standing preferences apply") {
				t.Errorf("budget %q: the %s lacks the record's own words or the header's line", c.budget, name)
			}
		}
	}
	if h := decidePack(t, repo, "2000").Header(); !strings.Contains(h, "over budget: the conventions and the operator's standing preferences exceed it") {
		t.Errorf("header:\n%s", h)
	}
}

// partsText is the text of the pack's parts one after another.
func partsText(p *Pack) string {
	parts := p.Parts(PartLimit)
	var b strings.Builder
	b.WriteString(parts[0].Preferences)
	for _, q := range parts {
		for _, it := range q.Items {
			b.WriteString(it.Text)
		}
	}
	return b.String()
}

// S-1139 criterion 6: with no record the delegate's pack is as it was, and a
// record with no entry, or with every one struck, loads with none.
func TestTheDelegatesPackWithNoPreference(t *testing.T) {
	repo, _, _ := strategicRepo(t)
	before := decidePack(t, repo, "")
	if before.Preferences != "" || strings.Contains(before.Header(), "preferences") || len(preferenceItems(before)) != 0 {
		t.Errorf("no record:\n%s", before.Header())
	}
	repo = preferencesRepo(t)
	for _, id := range []string{"P-01", "P-03"} {
		if _, err := preferences.Strike(repo, preferences.StrikeOptions{ID: id, By: "alex"}); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name string) {
		p := decidePack(t, repo, "")
		if got := preferenceItems(p); len(got) != 1 || strings.Contains(got[0].Text, "### P-") || !strings.Contains(p.Header(), "preferences: 0 of") {
			t.Errorf("%s: %+v\n%s", name, got, p.Header())
		}
	}
	check("every one struck")
	writeRepo(t, repo, preferencesFile, "---\ntitle: P\nupdated: 2026-10-03\nstatus: active\n---\n\n# P\n\n## Entries\n")
	check("no entry")
}

// S-1139 criterion 4: a record with a problem loads as the file stands, and
// the header says what is wrong; one that cannot be read is named, and the
// pack is made all the same.
func TestTheDelegatesPackWithABrokenRecord(t *testing.T) {
	for _, c := range []struct{ name, old, new, why string }{
		{"a field missing", "- **Kind:** stated\n", "", "P-01 has no Kind"},
		{"front matter that is not YAML", "status: active", "status: [", "1 problem"},
	} {
		repo := preferencesRepo(t)
		editRecord(t, repo, c.old, c.new)
		if c.name != "a field missing" {
			editRecord(t, repo, "---\n\n#", "\n#") // no end either, so that nothing of it reads
		}
		p := decidePack(t, repo, "")
		got := preferenceItems(p)
		if len(got) != 1 || !strings.Contains(got[0].Text, "### P-01") || !strings.Contains(got[0].Text, "## Struck") {
			t.Errorf("%s: %+v", c.name, got)
		}
		if h := p.Header(); !strings.Contains(h, "below as the file stands") || !strings.Contains(h, c.why) {
			t.Errorf("%s:\n%s", c.name, h)
		}
	}
	repo := preferencesRepo(t)
	file := filepath.Join(repo.Root, filepath.FromSlash(preferencesFile))
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(file, 0o755); err != nil {
		t.Fatal(err)
	}
	p := decidePack(t, repo, "")
	if h := p.Header(); len(preferenceItems(p)) != 0 || !strings.Contains(h, preferencesFile) || !strings.Contains(h, "holds none of them") {
		t.Errorf("unreadable:\n%s", h)
	}
}

// S-1139: for every other role the record is a design document like any
// other, briefed when its topics reach the role and else in the catalog.
func TestTheRecordIsADesignDocumentForEveryOtherRole(t *testing.T) {
	repo := preferencesRepo(t)
	plain, _, _ := strategicRepo(t)
	epics, err := repo.List(true)
	if err != nil {
		t.Fatal(err)
	}
	epic := epics[slices.IndexFunc(epics, func(it *workitem.Item) bool { return it.Type == workitem.Epic })].ID
	for _, role := range []string{conventions.RolePlan, conventions.RoleOrchestrate, conventions.RoleAnalyze, conventions.RoleCurate} {
		id := ""
		if role == conventions.RolePlan {
			id = epic
		}
		with, err := ForStrategic(repo, role, id, "", "1")
		if err != nil {
			t.Fatal(err)
		}
		without, err := ForStrategic(plain, role, id, "", "1")
		if err != nil {
			t.Fatal(err)
		}
		if with.Preferences != "" || !slices.EqualFunc(with.Items, without.Items, func(a, b Item) bool { return a.Path == b.Path && a.Text == b.Text }) {
			t.Errorf("%s: the pack's items changed:\n%s", role, with.Header())
		}
		if !slices.ContainsFunc(with.Catalog.NotLoaded, func(e Entry) bool { return e.Path == preferencesFile }) {
			t.Errorf("%s: the catalog does not list the record", role)
		}
	}
	editRecord(t, repo, "topics: [elsewhere]", "topics: [orchestration]")
	p, err := ForStrategic(repo, conventions.RoleOrchestrate, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := preferenceItems(p); len(got) != 1 || got[0].Step != StepBriefed {
		t.Errorf("the orchestrator, by its topic: %+v", got)
	}
}
