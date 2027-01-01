package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0220, ADR-0090: flai thread reply posts a recommendation citing a
// source, which leaves the thread awaiting the operator; a source that names
// no file, or a heading not in it, is refused; flai thread show marks the
// recommendation; and flai thread confirm makes it the answer.
func TestAThreadRecommendationIsPostedWithItsSourceAndConfirmed(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	if err := os.MkdirAll(filepath.Join(root, "design", "system"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "design", "system", "plan.md"), []byte("---\ntitle: Plan\n---\n\n# Plan\n\n## Shape\n\nThe CLI first.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := runIn(t, root, "thread", "new", "--on", "design/system/plan.md", "--by", "planner", "Which first?", "The CLI or the dashboard?"); code != 0 {
		t.Fatalf("thread new: %d %s", code, errOut)
	}

	// errOut is the JSON log line, its quotes escaped
	for source, want := range map[string]string{
		"design/system/nope.md":       "design/system/nope.md does not exist",
		"design/system/plan.md#Nope":  `Nope\" is not in design/system/plan.md`,
		"#Shape":                      `names no file before its #: give <path> or <path>#<heading>`,
		"design/system/plan.md #Nope": `Nope\" is not in design/system/plan.md`,
	} {
		if _, errOut, code := runIn(t, root, "thread", "reply", "TH-0001", "--by", "orchestrator", "--recommend", "--source", source, "The CLI."); code == 0 || !strings.Contains(errOut, want) {
			t.Errorf("--source %q: exit %d, %q, want it refused with %q", source, code, errOut, want)
		}
	}

	out, errOut, code := runIn(t, root, "thread", "reply", "TH-0001", "--by", "orchestrator", "--recommend", "--source", "design/system/plan.md#Shape", "The CLI, as the plan says.")
	if code != 0 || !strings.HasPrefix(out, "TH-0001 is open (2 entries)") || !strings.Contains(out, "flai thread confirm TH-0001") {
		t.Fatalf("recommend: %d %q %s", code, out, errOut)
	}
	out, _, _ = runIn(t, root, "thread", "show", "TH-0001")
	for _, want := range []string{"the recommendation of 2026-09-15T21:00:00Z orchestrator awaits the operator", "2026-09-15T21:00:00Z orchestrator (recommendation)\nThe CLI, as the plan says.\n\nSource: design/system/plan.md § Shape"} {
		if !strings.Contains(out, want) {
			t.Errorf("show lacks %q:\n%s", want, out)
		}
	}

	if _, errOut, code := runIn(t, root, "thread", "confirm", "TH-0001", "--by", "orchestrator"); code == 0 || !strings.Contains(errOut, "cannot confirm it") {
		t.Errorf("the recommender confirming: exit %d, %q", code, errOut)
	}
	out, errOut, code = runIn(t, root, "thread", "confirm", "TH-0001", "--by", "alex", "--json")
	if code != 0 {
		t.Fatalf("confirm: %d %s", code, errOut)
	}
	var view struct {
		Status  string `json:"status"`
		Entries []struct {
			Author string `json:"author"`
			Text   string `json:"text"`
			Source *struct {
				Path    string `json:"path"`
				Heading string `json:"heading"`
			} `json:"source"`
		} `json:"entries"`
		Pending any `json:"pending_recommendation"`
	}
	if err := json.Unmarshal([]byte(out), &view); err != nil {
		t.Fatalf("confirm --json: %v\n%s", err, out)
	}
	last := view.Entries[len(view.Entries)-1]
	if view.Status != "answered" || view.Pending != nil || last.Author != "alex" || !strings.HasPrefix(last.Text, "Confirmed the recommendation of 2026-09-15T21:00:00Z orchestrator.") || last.Source == nil || last.Source.Path != "design/system/plan.md" || last.Source.Heading != "Shape" {
		t.Errorf("confirmed: %s", out)
	}
	if _, errOut, code := runIn(t, root, "thread", "confirm", "TH-0001", "--by", "alex"); code == 0 || !strings.Contains(errOut, "no recommendation awaiting confirmation") {
		t.Errorf("a second confirm: exit %d, %q", code, errOut)
	}
}

// ADR-0206: flai thread reply --recommend --operator-only marks the
// recommendation for the operator alone, written above its source line and
// shown as operator_only in --json; --operator-only without --recommend is
// refused, writing nothing.
func TestAThreadRecommendationIsMarkedForTheOperatorAlone(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	if err := os.MkdirAll(filepath.Join(root, "design", "system"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "design", "system", "plan.md"), []byte("---\ntitle: Plan\n---\n\n# Plan\n\n## Hosts\n\nOne host.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := runIn(t, root, "thread", "new", "--on", "design/system/plan.md", "--by", "planner-S-0001", "Which host?", "Buy a second host?"); code != 0 {
		t.Fatalf("thread new: %d %s", code, errOut)
	}
	if _, errOut, code := runIn(t, root, "thread", "reply", "TH-0001", "--by", "orchestrator", "--operator-only", "Buy it."); code == 0 || !strings.Contains(errOut, "give --recommend with it") {
		t.Errorf("--operator-only without --recommend: exit %d, %q", code, errOut)
	}
	out, errOut, code := runIn(t, root, "thread", "reply", "TH-0001", "--by", "orchestrator", "--recommend", "--operator-only", "--source", "design/system/plan.md#Hosts", "Buy it.", "--json")
	if code != 0 {
		t.Fatalf("reply: %d %s", code, errOut)
	}
	var view struct {
		Entries []struct {
			Text           string `json:"text"`
			Recommendation bool   `json:"recommendation"`
			OperatorOnly   bool   `json:"operator_only"`
			Source         *struct {
				Path string `json:"path"`
			} `json:"source"`
		} `json:"entries"`
		Pending *struct {
			OperatorOnly bool `json:"operator_only"`
		} `json:"pending_recommendation"`
	}
	if err := json.Unmarshal([]byte(out), &view); err != nil {
		t.Fatalf("reply --json: %v\n%s", err, out)
	}
	if len(view.Entries) != 2 {
		t.Fatalf("entries: %s", out)
	}
	last := view.Entries[1]
	if !last.Recommendation || !last.OperatorOnly || last.Source == nil || last.Source.Path != "design/system/plan.md" || view.Pending == nil || !view.Pending.OperatorOnly {
		t.Errorf("marked: %s", out)
	}
	if want := "Buy it.\n\nFor the operator alone: flai serve does not confirm this after orchestration.permissions.confirm_after.\n\nSource: design/system/plan.md § Hosts"; last.Text != want {
		t.Errorf("text %q, want %q", last.Text, want)
	}
}

// ADR-0345, I-0441: flai thread new --operator-only ends the opening entry
// with the opener's paragraph, and the thread reads back as opened for the
// operator alone; without the flag the entry has no such paragraph.
func TestAThreadIsOpenedForTheOperatorAlone(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	if _, errOut, code := runIn(t, root, "thread", "new", "--on", "system-flow.yaml", "--by", "agent-S-0001", "--operator-only", "Analysis agent", "Set analysis.agent back to claude-code in system-flow.yaml."); code != 0 {
		t.Fatalf("thread new --operator-only: %d %s", code, errOut)
	}
	if _, errOut, code := runIn(t, root, "thread", "new", "--on", "system-flow.yaml", "--by", "agent-S-0001", "Which port?", "Eight or nine?"); code != 0 {
		t.Fatalf("thread new: %d %s", code, errOut)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	const mark = "For the operator alone: flai serve does not confirm a recommendation on this thread after orchestration.permissions.confirm_after."
	for id, want := range map[string]bool{"TH-0001": true, "TH-0002": false} {
		th, err := threads.Get(repo, id)
		if err != nil {
			t.Fatal(err)
		}
		es := th.Entries()
		if len(es) != 1 || strings.Contains(es[0].Text, mark) != want || th.OpenedForOperatorAlone() != want {
			t.Errorf("%s: opened for the operator alone %v, want %v:\n%s", id, th.OpenedForOperatorAlone(), want, th.Body)
		}
	}
}

// ADR-0433 § 6: flai thread new --needs-credential ends the opening entry with
// the mark's paragraph and says so in --json; with --ask-waiver it is refused.
func TestAThreadIsOpenedNeedingACredential(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	args := []string{"thread", "new", "--on", "system-flow.yaml", "--by", "agent-S-0001", "--needs-credential", "A token", "Create one.", "--json"}
	if _, errOut, code := runIn(t, root, append(args, "--ask-waiver", "1")...); code == 0 || !strings.Contains(errOut, "needs no credential") {
		t.Errorf("with --ask-waiver: exit %d, %q", code, errOut)
	}
	if _, errOut, code := runIn(t, root, args...); code != 0 {
		t.Fatalf("thread new --needs-credential: %d %s", code, errOut)
	}
	out, errOut, code := runIn(t, root, "thread", "show", "TH-0001", "--json")
	var view struct {
		Needs   bool `json:"needs_credential"`
		Entries []struct {
			Text string `json:"text"`
		} `json:"entries"`
	}
	if err := json.Unmarshal([]byte(out), &view); code != 0 || err != nil {
		t.Fatalf("show --json: %d %s %v", code, errOut, err)
	}
	if want := "Create one.\n\nNeeds a credential: the operator answers this thread, and the credential itself is never written on it."; !view.Needs || len(view.Entries) != 1 || view.Entries[0].Text != want {
		t.Errorf("the mark is not read back: %s", out)
	}
}

// S-1031 criterion 3, ADR-0402 § 2: flai thread show prints each action an
// entry of flai's own carries, its label and its method, after the entry's
// text, and --json carries them as actions.
func TestActionThreadShowPrintsEachActionsLabelAndMethod(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := threads.New(repo, threads.NewOptions{On: "system-flow.yaml", Title: "Sent back", Author: "flai", Text: "S-0001 conflicts with main.",
		Actions: []actions.Action{actions.RebaseAndResolve("S-0001")}, Now: time.Date(2026, 9, 15, 21, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := runIn(t, root, "thread", "show", "TH-0001")
	if code != 0 || !strings.Contains(out, "S-0001 conflicts with main.\n  action: Rebase and resolve (accept.resolve)\n") || strings.Contains(out, "flai-actions") {
		t.Errorf("show: %d %s\n%s", code, errOut, out)
	}
	out, errOut, code = runIn(t, root, "thread", "show", "TH-0001", "--json")
	var got struct {
		Entries []struct {
			Text    string           `json:"text"`
			Actions []actions.Action `json:"actions"`
		} `json:"entries"`
	}
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil {
		t.Fatalf("show --json: %d %v %s\n%s", code, err, errOut, out)
	}
	if len(got.Entries) != 1 || len(got.Entries[0].Actions) != 1 || got.Entries[0].Actions[0].Method != "accept.resolve" ||
		got.Entries[0].Actions[0].Label != "Rebase and resolve" || got.Entries[0].Text != "S-0001 conflicts with main." {
		t.Errorf("show --json: %s", out)
	}
}

// S-0369: a thread entry without --by is FLAI_AGENT's when it is set, else
// the config's author, so the operator's own shell answers as the operator.
func TestAThreadEntryIsTheConfigAuthorsWithoutFLAIAGENT(t *testing.T) {
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	for _, args := range [][]string{{"config", "set", "author", "olive"}, {"thread", "new", "--on", "system-flow.yaml", "--by", "planner", "Which first?", "The CLI or the dashboard?"}} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("%v: %d %s", args, code, errOut)
		}
	}
	lastAuthor := func(args ...string) string {
		t.Helper()
		out, errOut, code := runIn(t, root, append([]string{"thread", "reply", "TH-0001", "--json"}, args...)...)
		if code != 0 {
			t.Fatalf("reply %v: %d %s", args, code, errOut)
		}
		var view struct {
			Entries []struct {
				Author string `json:"author"`
			} `json:"entries"`
		}
		if err := json.Unmarshal([]byte(out), &view); err != nil {
			t.Fatalf("reply --json: %v\n%s", err, out)
		}
		return view.Entries[len(view.Entries)-1].Author
	}
	if got := lastAuthor("The CLI."); got != "olive" {
		t.Errorf("without FLAI_AGENT the config author replied, got %q", got)
	}
	t.Setenv("FLAI_AGENT", "claude")
	if got := lastAuthor("The dashboard."); got != "claude" {
		t.Errorf("with FLAI_AGENT the agent replied, got %q", got)
	}
	if got := lastAuthor("--by", "dana", "Both."); got != "dana" {
		t.Errorf("--by wins, got %q", got)
	}
}

// answerProject is a project owned by alex with TH-0001, "Which first?",
// which claude opened on the manifest.
func answerProject(t *testing.T) string {
	t.Helper()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nowner: alex\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := runIn(t, root, "thread", "new", "--on", "system-flow.yaml", "--by", "claude", "Which first?", "The CLI or the dashboard?"); code != 0 {
		t.Fatalf("thread new: %d %s", code, errOut)
	}
	return root
}

// answered is a thread reply or confirm's --json: the thread's status and
// entries, and the digest entry its answer became, if any.
type answered struct {
	Status  string `json:"status"`
	Entries []struct {
		Author string `json:"author"`
		Text   string `json:"text"`
	} `json:"entries"`
	Digest *struct {
		ID      string `json:"id"`
		Path    string `json:"path"`
		Action  string `json:"action"`
		Warning string `json:"warning"`
	} `json:"digest"`
}

// answerAt is the clock at minute m past the thread's opening, so each
// answer has a time of its own, as the entry citing its thread records it.
func answerAt(m int) time.Time { return time.Date(2026, 9, 15, 21, m, 0, 0, time.UTC) }

// answer runs a thread reply or confirm with --json in root at minute m, and
// fails the test unless it exits 0 with the thread's view; raw is the output.
func answer(t *testing.T, root string, m int, args ...string) (view answered, raw map[string]any) {
	t.Helper()
	out, errOut, code := runInAt(t, root, answerAt(m), append([]string{"--json"}, args...)...)
	if code != 0 {
		t.Fatalf("%v: %d %s", args, code, errOut)
	}
	if err := json.Unmarshal([]byte(out), &view); err != nil {
		t.Fatalf("%v --json: %v\n%s", args, err, out)
	}
	if err := json.Unmarshal([]byte(out), &raw); err != nil {
		t.Fatal(err)
	}
	return view, raw
}

// entryText is the digest entry at path, from root.
func entryText(t *testing.T, root, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// S-0433 criteria 1 to 3: the operator's reply on a thread an agent opened
// is written as a digest entry, named under digest in --json and on a line of
// its own in the text; a second answer updates that entry.
func TestThreadReplyByTheOperatorWritesADigestEntry(t *testing.T) {
	t.Parallel()
	root := answerProject(t)
	view, _ := answer(t, root, 1, "thread", "reply", "TH-0001", "--by", "alex", "--", "The CLI. It is what agents use.")
	d := view.Digest
	if view.Status != "answered" || d == nil || d.ID != "D-0001" || d.Action != "written" || d.Warning != "" || !strings.HasPrefix(d.Path, "design/digest/D-0001-") {
		t.Fatalf("reply --json: %+v digest %+v", view, d)
	}
	text := entryText(t, root, d.Path)
	for _, want := range []string{"kind: answer", "TH-0001", "The CLI. It is what agents use."} {
		if !strings.Contains(text, want) {
			t.Errorf("entry lacks %q:\n%s", want, text)
		}
	}

	out, errOut, code := runInAt(t, root, answerAt(2), "thread", "reply", "TH-0001", "--by", "alex", "Then the dashboard.")
	want := "TH-0001 is answered (3 entries)\n  digest: updated D-0001 (" + d.Path + ")\n"
	if code != 0 || out != want {
		t.Fatalf("second reply: %d %q %s, want %q", code, out, errOut, want)
	}
	if files := digestFiles(t, root); len(files) != 1 {
		t.Errorf("one entry, updated: %v", files)
	}
	if text := entryText(t, root, d.Path); !strings.Contains(text, "Then the dashboard.") || !strings.Contains(text, "The CLI. It is what agents use.") {
		t.Errorf("the entry does not hold both answers:\n%s", text)
	}
	view, _ = answer(t, root, 3, "thread", "reply", "TH-0001", "--by", "alex", "And the docs.")
	if view.Digest == nil || view.Digest.ID != "D-0001" || view.Digest.Action != "updated" || view.Digest.Path != d.Path {
		t.Errorf("a third answer updates D-0001: %+v", view.Digest)
	}
}

// S-0433 criterion 2: the operator's confirmation of an agent's pending
// recommendation writes an entry with the recommendation's text.
func TestThreadConfirmByTheOperatorWritesADigestEntry(t *testing.T) {
	t.Parallel()
	root := answerProject(t)
	view, raw := answer(t, root, 1, "thread", "reply", "TH-0001", "--by", "orchestrator", "--recommend", "The CLI, as the plan says.")
	if _, ok := raw["digest"]; ok || view.Digest != nil {
		t.Fatalf("a recommendation writes no entry: %v", raw["digest"])
	}
	view, _ = answer(t, root, 2, "thread", "confirm", "TH-0001", "--by", "alex")
	d := view.Digest
	if view.Status != "answered" || d == nil || d.ID != "D-0001" || d.Action != "written" {
		t.Fatalf("confirm --json: %+v digest %+v", view, d)
	}
	if text := entryText(t, root, d.Path); !strings.Contains(text, "The CLI, as the plan says.") {
		t.Errorf("the entry lacks the recommendation's text:\n%s", text)
	}
}

// S-0433 criterion 1: an agent's reply, and the operator's on a thread of
// their own, write no entry and print no digest.
func TestThreadReplyByAnAgentWritesNoDigestEntry(t *testing.T) {
	t.Parallel()
	root := answerProject(t)
	view, raw := answer(t, root, 1, "thread", "reply", "TH-0001", "--by", "planner", "The CLI.")
	if _, ok := raw["digest"]; ok || view.Status != "answered" {
		t.Errorf("an agent's reply: %v", raw)
	}
	if _, errOut, code := runInAt(t, root, answerAt(2), "thread", "new", "--on", "system-flow.yaml", "--by", "alex", "Mine?", "My own question."); code != 0 {
		t.Fatalf("thread new: %d %s", code, errOut)
	}
	out, errOut, code := runInAt(t, root, answerAt(3), "thread", "reply", "TH-0002", "--by", "alex", "My own answer.")
	if code != 0 || strings.Contains(out, "digest") {
		t.Errorf("the operator on their own thread: %d %q %s", code, out, errOut)
	}
	if files := digestFiles(t, root); len(files) != 0 {
		t.Errorf("no entry is written: %v", files)
	}
}

// S-0433 criterion 4: an entry that cannot be written leaves the reply saved
// and the command's exit 0, with the warning logged and under digest.warning.
func TestThreadReplyKeepsTheAnswerWhenItsDigestEntryFails(t *testing.T) {
	t.Parallel()
	root := answerProject(t)
	if err := os.MkdirAll(filepath.Join(root, "design"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "design", "digest"), []byte("not a folder\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := runInAt(t, root, answerAt(1), "thread", "reply", "TH-0001", "--by", "alex", "--json", "The CLI.")
	if code != 0 {
		t.Fatalf("reply: %d %s", code, errOut)
	}
	var view answered
	if err := json.Unmarshal([]byte(out), &view); err != nil {
		t.Fatalf("reply --json: %v\n%s", err, out)
	}
	if d := view.Digest; d == nil || d.ID != "" || d.Action != "" || !strings.Contains(d.Warning, "the answer is saved on the thread") {
		t.Errorf("digest: %+v", d)
	}
	if last := view.Entries[len(view.Entries)-1]; view.Status != "answered" || last.Author != "alex" || last.Text != "The CLI." {
		t.Errorf("the reply is not saved: %s", out)
	}
	if !strings.Contains(errOut, `"level":"WARN"`) || !strings.Contains(errOut, `"thread":"TH-0001"`) || !strings.Contains(errOut, `"detail":"no digest entry was written`) {
		t.Errorf("no warning logged: %s", errOut)
	}

	out, errOut, code = runInAt(t, root, answerAt(2), "thread", "reply", "TH-0001", "--by", "alex", "The dashboard.")
	if code != 0 || out != "TH-0001 is answered (3 entries)\n" || !strings.Contains(errOut, `"level":"WARN"`) {
		t.Errorf("text reply: %d %q %s", code, out, errOut)
	}
}

// finishedThreadsProject has TH-0001 open on the cancelled S-0001, TH-0002
// on T-0001, done, of the open S-0002, and TH-0003 on S-0002.
func finishedThreadsProject(t *testing.T) string {
	t.Helper()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	repo := openProject(t, root)
	for _, o := range []workitem.NewOptions{
		{Type: workitem.Story, Title: "Cancelled"},
		{Type: workitem.Story, Title: "Open"},
		{Type: workitem.Task, Title: "Done", Parent: "S-0002"},
	} {
		o.Owner, o.Now = "t", time.Date(2026, 9, 15, 20, 0, 0, 0, time.UTC)
		if _, err := repo.Create(o); err != nil {
			t.Fatal(err)
		}
	}
	for _, on := range []string{"S-0001", "T-0001", "S-0002"} {
		if _, errOut, code := runIn(t, root, "thread", "new", "--on", on, "--by", "claude", "On "+on, "?"); code != 0 {
			t.Fatalf("thread new on %s: %s", on, errOut)
		}
	}
	setStoryStatus(t, repo, "S-0001", "cancelled")
	setStoryStatus(t, repo, "T-0001", "done")
	return root
}

// S-0965: flai thread resolve --finished resolves the threads left open on
// finished items, each with the reason its item finished, and leaves a
// thread on an open story and on a done task of it; --dry-run names them and
// writes nothing; --json lists them in resolved_threads; a thread ID or
// --reason with the flag, and --dry-run without it, are refused.
func TestThreadResolveFinished(t *testing.T) {
	t.Parallel()
	root := finishedThreadsProject(t)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"TH-0001", "--finished"}, "--finished resolves every thread left open on a finished item and takes no thread ID"},
		{[]string{"--finished", "--reason", "x"}, "leave out --reason"},
		{[]string{"TH-0001", "--dry-run"}, "--dry-run previews --finished"},
	} {
		if _, errOut, code := runIn(t, root, append([]string{"thread", "resolve"}, tc.args...)...); code == 0 || !strings.Contains(errOut, tc.want) {
			t.Errorf("%v: exit %d, %q, want it refused with %q", tc.args, code, errOut, tc.want)
		}
	}
	before := readThreadFiles(t, root)

	out, errOut, code := runIn(t, root, "thread", "resolve", "--finished", "--dry-run")
	if code != 0 || out != "would resolve TH-0001, open on S-0001: S-0001 was cancelled\n" {
		t.Fatalf("--dry-run: %d %q %s", code, out, errOut)
	}
	out, _, code = runIn(t, root, "thread", "resolve", "--finished", "--dry-run", "--json")
	var view struct {
		Resolved []string `json:"resolved_threads"`
		Threads  []struct {
			Thread, Item, State, Reason string
		} `json:"threads"`
		DryRun bool `json:"dry_run"`
	}
	if err := json.Unmarshal([]byte(out), &view); err != nil || code != 0 {
		t.Fatalf("--dry-run --json: %d %v\n%s", code, err, out)
	}
	if !view.DryRun || strings.Join(view.Resolved, " ") != "TH-0001" || len(view.Threads) != 1 || view.Threads[0].Item != "S-0001" || view.Threads[0].State != "cancelled" || view.Threads[0].Reason != "S-0001 was cancelled" {
		t.Errorf("--dry-run --json: %s", out)
	}
	if after := readThreadFiles(t, root); after != before {
		t.Errorf("--dry-run wrote the threads:\n%s", after)
	}

	out, errOut, code = runIn(t, root, "thread", "resolve", "--finished", "--by", "alex", "--json")
	view.DryRun = true
	if err := json.Unmarshal([]byte(out), &view); err != nil || code != 0 || view.DryRun || strings.Join(view.Resolved, " ") != "TH-0001" {
		t.Fatalf("--finished --json: %d %v %s\n%s", code, err, errOut, out)
	}
	th := thread(t, root, "TH-0001")
	es := th.Entries()
	if last := es[len(es)-1]; th.Open() || last.Author != "alex" || last.Text != "Resolved: S-0001 was cancelled" {
		t.Errorf("TH-0001: %s, %+v", th.Status, last)
	}
	for _, id := range []string{"TH-0002", "TH-0003"} {
		if th := thread(t, root, id); !th.Open() {
			t.Errorf("%s, on work still open, is left open: %s", id, th.Status)
		}
	}

	// the story's acceptance finishes T-0001's thread too
	setStoryStatus(t, openProject(t, root), "S-0002", "done")
	out, errOut, code = runIn(t, root, "thread", "resolve", "--finished", "--by", "alex")
	if code != 0 || out != "resolved TH-0002, open on T-0001: S-0002 was accepted\nresolved TH-0003, open on S-0002: S-0002 was accepted\n" {
		t.Errorf("--finished: %d %q %s", code, out, errOut)
	}
	if out, _, code := runIn(t, root, "thread", "resolve", "--finished"); code != 0 || out != "no thread is left open on a finished item\n" {
		t.Errorf("nothing left: %d %q", code, out)
	}
}

// readThreadFiles is every thread file of the project at root, joined.
func readThreadFiles(t *testing.T, root string) string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(root, "wip", "threads", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(data)
	}
	return b.String()
}

// S-1075, ADR-0408: flai thread new --ask-waiver names the criteria the thread
// asks to waive, and refuses one there is nothing to waive in; flai thread
// resolve refuses to close it in silence, with exit 4 and under --json the
// action that waives, and passes with --reason or once they are waived.
func TestThreadAskWaiver(t *testing.T) {
	t.Parallel()
	root, _ := criteriaProject(t)
	open := func(on, ns string) (string, string, int) {
		return runIn(t, root, "thread", "new", "--on", on, "--by", "agent-S-0001", "--ask-waiver", ns, "Waive them?", "No button can carry them.")
	}
	for _, tc := range []struct{ on, ns, want string }{
		{"S-0001", "1,4", "no acceptance criterion 4 of S-0001"},
		{"S-0001", "2", "criterion 2 of S-0001 is ticked"},
		{"system-flow.yaml", "1", "system-flow.yaml is not a story"},
	} {
		if _, errOut, code := open(tc.on, tc.ns); code == 0 || !strings.Contains(errOut, tc.want) {
			t.Errorf("--ask-waiver %s on %s: exit %d, %q, want it refused with %q", tc.ns, tc.on, code, errOut, tc.want)
		}
	}
	if files := readThreadFiles(t, root); files != "" {
		t.Fatalf("a refused ask opened a thread:\n%s", files)
	}

	for range 2 {
		out, errOut, code := open("S-0001", "1,3")
		if code != 0 || !strings.Contains(out, "asks the operator to waive, of S-0001:\n    1 it works (neither ticked nor waived)\n    3 it is small (neither ticked nor waived)\n") {
			t.Fatalf("thread new --ask-waiver: %d %q %s", code, out, errOut)
		}
	}
	before := readThreadFiles(t, root)

	_, errOut, code := runIn(t, root, "thread", "resolve", "TH-0001", "--by", "alex")
	if code != 4 || !strings.Contains(errOut, "criteria 1, 3 are neither ticked nor waived") || !strings.Contains(errOut, "flai criteria waive S-0001 1 3 --reason") {
		t.Errorf("a silent resolve: exit %d, %q", code, errOut)
	}
	out, _, code := runIn(t, root, "thread", "resolve", "TH-0001", "--by", "alex", "--json")
	var refused struct {
		Refused struct {
			ID      string           `json:"id"`
			Reason  string           `json:"reason"`
			Actions []actions.Action `json:"actions"`
		} `json:"refused"`
	}
	if err := json.Unmarshal([]byte(out), &refused); err != nil || code != 4 {
		t.Fatalf("a silent resolve --json: exit %d %v\n%s", code, err, out)
	}
	if r := refused.Refused; r.ID != "TH-0001" || strings.Contains(r.Reason, "flai criteria") || len(r.Actions) != 1 || r.Actions[0].Method != "item.criteria" || r.Actions[0].Label != "Waive criteria 1, 3" {
		t.Errorf("the refusal: %+v", r)
	}
	if after := readThreadFiles(t, root); after != before {
		t.Errorf("the refused resolves wrote the thread:\n%s", after)
	}

	out, errOut, code = runIn(t, root, "thread", "resolve", "TH-0001", "--by", "alex", "--reason", "Do them as worded.")
	if code != 0 || !strings.HasPrefix(out, "TH-0001 resolved\n") || !strings.Contains(out, "1 it works (neither ticked nor waived)") {
		t.Errorf("a resolve with a reason: %d %q %s", code, out, errOut)
	}
	if es := thread(t, root, "TH-0001").Entries(); es[len(es)-1].Text != "Resolved: of S-0001, criteria 1, 3 are neither ticked nor waived. Do them as worded." {
		t.Errorf("the resolving entry: %q", es[len(es)-1].Text)
	}

	// the action's write waives them, and is a conflict once the story changed
	hash, _ := refused.Refused.Actions[0].Params["hash"].(string)
	waive := []string{"criteria", "waive", "S-0001", "1", "3", "--by", "alex", "--hash", hash, "--reason", "As asked on TH-0002"}
	if _, errOut, code := runIn(t, root, waive...); code != 0 {
		t.Fatalf("criteria waive: %d %s", code, errOut)
	}
	if _, errOut, code := runIn(t, root, waive...); code != 3 {
		t.Errorf("the same write on the changed story: exit %d, want a conflict, 3: %s", code, errOut)
	}
	out, errOut, code = runIn(t, root, "thread", "resolve", "TH-0002", "--by", "alex")
	if code != 0 || !strings.Contains(out, "1 it works (waived by alex at ") {
		t.Errorf("a resolve once they are waived: %d %q %s", code, out, errOut)
	}
	if out, _, _ := runIn(t, root, "thread", "show", "TH-0002"); !strings.Contains(out, "3 it is small (waived by alex at ") || !strings.Contains(out, "Resolved: of S-0001, criteria 1, 3 are waived by alex at ") {
		t.Errorf("thread show: %s", out)
	}
}

// flai's own resolve of a thread left on a finished story gives a reason, so
// an ask for a waiver nobody settled does not stop it.
func TestThreadResolveFinishedTakesAnUnsettledAsk(t *testing.T) {
	t.Parallel()
	root, _ := criteriaProject(t)
	if _, errOut, code := runIn(t, root, "thread", "new", "--on", "S-0001", "--by", "agent-S-0001", "--ask-waiver", "1", "Waive it?", "It cannot be seen here."); code != 0 {
		t.Fatalf("thread new: %d %s", code, errOut)
	}
	setStoryStatus(t, openProject(t, root), "S-0001", "cancelled")
	out, errOut, code := runIn(t, root, "thread", "resolve", "--finished", "--by", "alex")
	if code != 0 || !strings.HasPrefix(out, "resolved TH-0001, open on S-0001") || thread(t, root, "TH-0001").Open() {
		t.Errorf("--finished: %d %q %s", code, out, errOut)
	}
}
