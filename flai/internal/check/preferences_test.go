package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const preferencesHead = "---\ntitle: Preferences\nupdated: 2026-10-23\nstatus: active\ntopics: [orchestration]\n---\n\n# Preferences\n\n## Entries\n"

// preferenceEntry is a sound entry on TH-0001, with old replaced by new.
func preferenceEntry(id, old, new string) string {
	e := "\n### " + id + "\n\n- **Rule:** Rule " + id + "\n- **Applies:** always\n- **Threads:** TH-0001\n- **Kind:** stated\n- **Since:** 2026-10-23\n"
	return strings.Replace(e, old, new, 1)
}

const preferenceStrike = "- **Struck by:** alex\n- **Struck on:** 2026-10-24\n- **Reason:** none given\n"

// preferencesProject is a project with the thread TH-0001, resolved, and the
// record text, none when it is empty.
func preferencesProject(t *testing.T, text string) *workitem.Repo {
	t.Helper()
	repo := planningProject(t, "")
	it := mustItem(t, repo, workitem.Epic, "An epic", "")
	th, err := threads.New(repo, threads.NewOptions{Title: "Which", On: it.ID, Author: "alex", Text: "Which?", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := threads.Resolve(repo, th.ID, "alex", "Done.", now); err != nil {
		t.Fatal(err)
	}
	if text != "" {
		writePreferences(t, repo, text)
	}
	return repo
}

func writePreferences(t *testing.T, repo *workitem.Repo, text string) {
	t.Helper()
	file := filepath.Join(repo.Root, "design", "system", preferences.File)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// S-1139 criterion 7: flai check reports each thing wrong with an entry of
// the preferences record, an error on its line that says what to do, and
// nothing on the sound entries beside it.
func TestThePreferencesRecordIsChecked(t *testing.T) {
	sound := preferencesHead + preferenceEntry("P-01", "", "")
	struck := sound + "\n## Struck\n" + preferenceEntry("P-02", "", "")
	for _, c := range []struct {
		name, text string
		line, want []string // the text of each line reported, and what its message holds
	}{
		{"no thread", sound + preferenceEntry("P-02", "- **Threads:** TH-0001\n", ""), []string{"### P-02"}, []string{"P-02 names no thread"}},
		{"a number twice", sound + preferenceEntry("P-01", "Rule P", "Other P"), []string{"### P-01"}, []string{"used twice"}},
		{"a struck number twice", struck + preferenceStrike + preferenceEntry("P-01", "", "") + preferenceStrike, []string{"### P-01"}, []string{"used twice"}},
		{"a field missing", sound + preferenceEntry("P-02", "- **Applies:** always\n", ""), []string{"### P-02"}, []string{"P-02 has no Applies"}},
		{"a field twice", sound + preferenceEntry("P-02", "- **Kind:** stated\n", "- **Kind:** stated\n- **Kind:** inferred\n"), []string{"- **Kind:** inferred"}, []string{"twice"}},
		{"a kind that is neither", sound + preferenceEntry("P-02", "stated", "guessed"), []string{"- **Kind:** guessed"}, []string{"it is stated or inferred"}},
		{"a strike by nobody at no time", struck + "- **Reason:** wrong\n", []string{"### P-02", "### P-02"}, []string{"has no Struck by", "has no Struck on"}},
		{"a thread that is not there", sound + preferenceEntry("P-02", "TH-0001", "TH-0001, TH-0009"), []string{"- **Threads:** TH-0001, TH-0009"}, []string{"TH-0009, a thread this project does not have"}},
		{"no front matter", "# Preferences\n" + strings.SplitN(sound, "# Preferences\n", 2)[1], []string{"# Preferences"}, []string{"front matter"}},
	} {
		got := findings(t, preferencesProject(t, c.text), rulePreferencesEntry)
		if len(got) != len(c.want) {
			t.Errorf("%s: %+v, want %d", c.name, got, len(c.want))
			continue
		}
		lines := strings.Split(c.text, "\n")
		for i, f := range got {
			if f.Level != Error || !strings.HasSuffix(f.Path, "design/system/"+preferences.File) || lines[f.Line-1] != c.line[i] || !strings.Contains(f.Message, c.want[i]) {
				t.Errorf("%s: %+v on %q, want %q on %q", c.name, f, lines[f.Line-1], c.want[i], c.line[i])
			}
		}
	}
}

// S-1139 criterion 6: a project without the record, with one that holds no
// entry, and with a sound one, whose thread is resolved, has no finding.
func TestASoundOrAbsentPreferencesRecordHasNoFinding(t *testing.T) {
	for name, text := range map[string]string{
		"absent": "", "empty": preferencesHead,
		"sound": preferencesHead + preferenceEntry("P-01", "", "") + "\n## Struck\n" + preferenceEntry("P-02", "", "") + preferenceStrike,
	} {
		repo := preferencesProject(t, text)
		for _, rule := range []string{rulePreferencesEntry, rulePreferencesSecret} {
			if got := findings(t, repo, rule); len(got) != 0 {
				t.Errorf("%s: %+v", name, got)
			}
		}
	}
}

// S-1139: a secret in a struck entry is reported by its field, and no part of
// it is repeated; a record that cannot be read is an error.
func TestAPreferencesRecordWithASecretOrUnreadable(t *testing.T) {
	token := "ghp_" + strings.Repeat("a1B2", 9)
	repo := preferencesProject(t, preferencesHead+preferenceEntry("P-01", "", "")+"\n## Struck\n"+preferenceEntry("P-02", "", "")+strings.Replace(preferenceStrike, "none given", token, 1))
	got := findings(t, repo, rulePreferencesSecret)
	if len(got) != 1 || got[0].Level != Error || !strings.Contains(got[0].Message, "P-02's Reason holds a GitHub token") || strings.Contains(got[0].Message, "a1B2") {
		t.Errorf("secret: %+v", got)
	}
	repo = preferencesProject(t, "")
	if err := os.MkdirAll(filepath.Join(repo.Root, "design", "system", preferences.File), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := findings(t, repo, rulePreferencesEntry); len(got) != 1 || got[0].Level != Error || !strings.Contains(got[0].Message, "reading the operator's preferences") {
		t.Errorf("unreadable: %+v", got)
	}
}

// S-1139: flai check --story fails a story that changes the record on its
// findings, and leaves them a note for one that does not.
func TestAPreferencesFindingIsTheStorysThatChangesTheRecord(t *testing.T) {
	repo := preferencesProject(t, preferencesHead+preferenceEntry("P-01", "TH-0001", ""))
	story := mustItem(t, repo, workitem.Story, "A story", "")
	for _, changed := range [][]string{{"design/system/" + preferences.File}, {"design/system/other.md"}} {
		res, err := Run(repo, now)
		if err != nil {
			t.Fatal(err)
		}
		if err := ScopeToStory(res, repo, story.ID, changed); err != nil {
			t.Fatal(err)
		}
		at := slices.IndexFunc(res.Findings, func(f Finding) bool { return f.Rule == rulePreferencesEntry })
		if at < 0 || res.Findings[at].Outside != (changed[0] != "design/system/"+preferences.File) {
			t.Errorf("changed %v: finding %d of %+v", changed, at, res.Findings)
		}
	}
}
