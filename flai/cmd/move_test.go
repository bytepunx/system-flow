package cmd

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0552 criterion 2: while the merge queue batches and is not held, flai move
// <story> done from review enqueues the story as flai accept does, and lands
// nothing: the story stays in review and the batch under way is not dropped.
func TestMoveToDoneEnqueuesWhileTheQueueBatches(t *testing.T) {
	root, _ := orchestratedQueueProject(t, true)
	mergeQueueOn(t, root)
	queueUnderWay(t, root, false)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	out, errOut, code := runIn(t, root, "move", "S-0001", "done", "--by", "alex")
	if want := "enqueued S-0001 in the merge queue at position 2 as alex, and it stays in review"; code != 0 || !strings.Contains(out, want) {
		t.Fatalf("flai move done must answer %q: %d %s\n%s", want, code, errOut, out)
	}
	assertNothingAccepted(t, root, mainBefore)
	st := readQueueState(t, root)
	if len(st.Enqueued) != 2 || st.Enqueued[1].Story != "S-0001" || st.Enqueued[1].By != "alex" {
		t.Errorf("enqueued %+v, want S-0001 after S-0005, by alex", st.Enqueued)
	}
	assertBatchUnderWay(t, st)
}

// I-0347: S-0678 was accepted and archived with a blocked interval open.
// flai unblock reaches the archived item and closes the interval at its
// close, as the item was not blocked after it.
func TestUnblockClosesAnArchivedItemsIntervalAtItsClose(t *testing.T) {
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	dir := filepath.Join(root, "wip", "archive", "kanban", "stories")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	doc := `---
id: S-0001
type: story
nature: improvement
title: Accepted while blocked
status: done
owner: alex
created: 2026-09-15T08:00:00Z
updated: 2026-09-15T10:15:07Z
transitions:
  - to: ready
    at: 2026-09-15T09:00:00Z
    by: alex
  - to: in-progress
    at: 2026-09-15T09:18:41Z
    by: agent-S-0001
  - to: review
    at: 2026-09-15T10:13:48Z
    by: agent-S-0001
  - to: done
    at: 2026-09-15T10:15:07Z
    by: orchestrator
blocked:
  - from: 2026-09-15T09:26:16Z
    reason: pause for urgent fix
---

# S-0001 Accepted while blocked

## Goal

g

## Acceptance criteria

- [x] c

## Notes
`
	path := filepath.Join(dir, "S-0001-accepted-while-blocked.md")
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := runIn(t, root, "unblock", "S-0001")
	if want := "S-0001 unblocked at its close, 2026-09-15T10:15:07Z"; code != 0 || !strings.Contains(out, want) {
		t.Fatalf("flai unblock must answer %q: %d %s\n%s", want, code, errOut, out)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	if !it.Archived || it.Path != path {
		t.Errorf("the item must stay in the archive at %s, got %s (archived %v)", path, it.Path, it.Archived)
	}
	if it.IsBlocked() || it.Blocked[0].Until != "2026-09-15T10:15:07Z" {
		t.Errorf("blocked = %+v, want the interval closed at the item's close", it.Blocked)
	}
	if _, errOut, code := runIn(t, root, "unblock", "S-0001"); code == 0 || !strings.Contains(errOut, "not blocked") {
		t.Errorf("a second unblock must say the item is not blocked: %d %s", code, errOut)
	}
}

// The commits of moveKlusterGit's history, oldest first: the first two
// change code, the third only the docs folder.
var (
	moveKlusterC1 = strings.Repeat("a", 40)
	moveKlusterC2 = strings.Repeat("b", 40)
	moveKlusterC3 = strings.Repeat("c", 40)
)

// moveKlusterGit is an execx.Runner that answers git from a linear history
// whose story/S-0001 branch is at head: rev-parse resolves the branch,
// merge-base --is-ancestor walks the history, and diff --name-only lists
// what each commit changed; anything else answers nothing.
type moveKlusterGit struct{ head string }

var (
	moveKlusterParent = map[string]string{moveKlusterC2: moveKlusterC1, moveKlusterC3: moveKlusterC2}
	moveKlusterFiles  = map[string][]string{moveKlusterC2: {"cli/feature.go"}, moveKlusterC3: {"docs/users/feature.md"}}
)

func (g moveKlusterGit) Run(_, name string, args ...string) (string, error) {
	if name != "git" || len(args) == 0 {
		return "", nil
	}
	switch args[0] {
	case "rev-parse":
		if args[len(args)-1] == "refs/heads/story/S-0001^{commit}" {
			return g.head + "\n", nil
		}
		return "", errors.New("exit status 1")
	case "merge-base":
		for c := args[len(args)-1]; c != ""; c = moveKlusterParent[c] {
			if c == args[len(args)-2] {
				return "", nil
			}
		}
		return "", errors.New("exit status 1")
	case "diff":
		from, to := args[len(args)-2], args[len(args)-1]
		var out []string
		for c := to; c != "" && c != from; c = moveKlusterParent[c] {
			out = append(out, moveKlusterFiles[c]...)
		}
		return strings.Join(out, "\x00"), nil
	}
	return "", nil
}

func (g moveKlusterGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (moveKlusterGit) LookPath(name string) (string, error) { return name, nil }

// moveKlusterProject is a project whose manifest has a kluster: block that
// names a deploy, with S-0001 in progress and its one task done; with
// unticked, one of S-0001's two acceptance criteria is not ticked.
func moveKlusterProject(t *testing.T, unticked bool) string {
	t.Helper()
	root := tempProject(t)
	box := "x"
	if unticked {
		box = " "
	}
	writeFiles(t, root, map[string]string{
		"system-flow.yaml": "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nkluster:\n  config: kluster.yaml\n  deploy: [scripts/kluster-deploy.sh]\n",
		"kluster.yaml":     "name: t-kluster\nprofile: authstar\nprovider: k3d\n",
		"wip/kanban/stories/S-0001-deployed.md": `---
id: S-0001
type: story
nature: feature
title: Deployed
status: in-progress
owner: alex
created: 2026-09-15T08:00:00Z
updated: 2026-09-15T09:18:41Z
transitions:
  - to: ready
    at: 2026-09-15T09:00:00Z
    by: alex
  - to: in-progress
    at: 2026-09-15T09:18:41Z
    by: agent-S-0001
---

# S-0001 Deployed

## Goal

g

## Acceptance criteria

- [x] one
- [` + box + `] two

## Notes
`,
		"wip/kanban/tasks/T-0001-piece.md": `---
id: T-0001
type: task
nature: feature
title: Piece
status: done
parent: S-0001
owner: alex
created: 2026-09-15T08:00:00Z
updated: 2026-09-15T10:00:00Z
transitions:
  - to: ready
    at: 2026-09-15T09:20:00Z
    by: agent-S-0001
  - to: in-progress
    at: 2026-09-15T09:20:00Z
    by: agent-S-0001
  - to: done
    at: 2026-09-15T10:00:00Z
    by: agent-S-0001
---

# T-0001 Piece
`,
	})
	return root
}

// moveKlusterCases are the states of S-0001's namespace that its move to
// review reads: the kluster host action on or off, the record, the branch's
// head, what the namespace's sentence says (empty for none), and whether a
// warning of its own says it with the commands that deploy and check.
func moveKlusterCases() []struct {
	name   string
	on     bool
	record kluster.Record
	head   string
	says   string
	warns  bool
} {
	c1, c2 := moveKlusterC1[:12], moveKlusterC2[:12]
	return []struct {
		name   string
		on     bool
		record kluster.Record
		head   string
		says   string
		warns  bool
	}{
		{"the action off", false, kluster.Record{Commit: moveKlusterC1, Outcome: kluster.OutcomeFailed}, moveKlusterC2, "", false},
		{"deployed and checked at the head", true, kluster.Record{Commit: moveKlusterC2, Outcome: kluster.OutcomePassed, ChecksCommit: moveKlusterC2, ChecksOutcome: kluster.OutcomePassed}, moveKlusterC2,
			"S-0001's namespace s-0001 is deployed and checked at the head " + c2, false},
		{"deployed and checked before a docs commit", true, kluster.Record{Commit: moveKlusterC2, Outcome: kluster.OutcomePassed, ChecksCommit: moveKlusterC2, ChecksOutcome: kluster.OutcomePassed}, moveKlusterC3,
			"S-0001's namespace s-0001 is deployed and checked at the head " + moveKlusterC3[:12] + " (at " + c2, false},
		{"not deployed", true, kluster.Record{}, moveKlusterC2,
			"S-0001's namespace s-0001 is not deployed at the head " + c2 + ": no deploy of it is recorded", true},
		{"deployed at an older commit", true, kluster.Record{Commit: moveKlusterC1, Outcome: kluster.OutcomePassed, ChecksCommit: moveKlusterC1, ChecksOutcome: kluster.OutcomePassed}, moveKlusterC2,
			"S-0001's namespace s-0001 is not deployed at the head " + c2 + ": its last deploy, at " + c1 + ", passed, and 1 path outside design, docs, and wip changed", true},
		{"deploy failed", true, kluster.Record{Commit: moveKlusterC2, Outcome: kluster.OutcomeFailed, FailedStep: kluster.StepDeploy}, moveKlusterC2,
			"S-0001's namespace s-0001 is not deployed at the head " + c2 + ": its last deploy there failed at the deploy step", true},
		{"checks failed", true, kluster.Record{Commit: moveKlusterC2, Outcome: kluster.OutcomePassed, ChecksCommit: moveKlusterC2, ChecksOutcome: kluster.OutcomeFailed}, moveKlusterC2,
			"S-0001's namespace s-0001 is deployed at the head " + c2 + ", and its checks run there ended failed", true},
	}
}

// moveKlusterCommands are what a warning of a namespace not deployed and
// checked at the head names.
var moveKlusterCommands = []string{"flai kluster deploy S-0001 --job", "kluster_deploy", "flai checks run S-0001 --job", "kluster_checks", "The move is made all the same"}

// S-0662 criteria 1 and 2, ADR-0292 §6: flai move to review reads S-0001's
// namespace's record against its branch's head. It warns, naming the
// commands that deploy and check, when the namespace was not deployed and
// checked there, says nothing of it while the kluster host action is off or
// it passed at the head, and refuses nothing for it; a criterion left
// unticked refuses the move, and the refusal adds what stands (S-0969).
func TestMoveToReviewSaysWhatItsKlusterNamespaceShowsAtItsHead(t *testing.T) {
	t.Parallel()
	for _, c := range moveKlusterCases() {
		for _, unticked := range []bool{false, true} {
			name := c.name
			if unticked {
				name += " with a criterion unticked"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				root := moveKlusterProject(t, unticked)
				if c.on {
					klusterOn(t, root, true)
				}
				writeS0001Deploy(t, root, c.record)
				out, errOut, code := runWithApp(t, &app{cwd: root, runner: moveKlusterGit{head: c.head}}, "move", "S-0001", "review", "--json")
				if unticked {
					// refused, and the refusal adds what stands (S-0969)
					switch {
					case code == 0 || !strings.Contains(errOut, "S-0001 cannot go to review while acceptance criterion 2 is neither ticked nor waived"):
						t.Errorf("the move with criterion 2 unticked must be refused: %d %s", code, errOut)
					case c.says == "" && strings.Contains(errOut, "namespace"):
						t.Errorf("with the action off the refusal must say nothing of the namespace: %s", errOut)
					case c.says != "" && !strings.Contains(errOut, "(ADR-0379); "+c.says):
						t.Errorf("the refusal must add %q: %s", c.says, errOut)
					}
					return
				}
				var res struct {
					Status   string   `json:"status"`
					Warnings []string `json:"warnings"`
				}
				if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.Status != workitem.Review {
					t.Fatalf("the move to review must go through: %d %s\n%s", code, errOut, out)
				}
				var namespace []string
				for _, w := range res.Warnings {
					if strings.Contains(w, "namespace") {
						namespace = append(namespace, w)
					}
				}
				switch {
				case !c.warns && len(namespace) > 0:
					t.Errorf("no warning of the namespace is wanted, got %q", namespace)
				case c.warns && (len(namespace) != 1 || !strings.Contains(namespace[0], c.says)):
					t.Errorf("one warning saying %q is wanted, got %q", c.says, namespace)
				case c.warns:
					for _, cmd := range moveKlusterCommands {
						if !strings.Contains(namespace[0], cmd) {
							t.Errorf("the warning must name %q: %s", cmd, namespace[0])
						}
					}
				}
			})
		}
	}
}

// ADR-0292 §6: a record that cannot be read is a warning, not a refusal:
// the move to review is made.
func TestMoveToReviewWarnsOfAKlusterRecordItCannotRead(t *testing.T) {
	t.Parallel()
	root := moveKlusterProject(t, false)
	klusterOn(t, root, true)
	writeFiles(t, root, map[string]string{".flai-cache/kluster/deployments/s-0001.json": "not json"})
	out, errOut, code := runWithApp(t, &app{cwd: root, runner: moveKlusterGit{head: moveKlusterC2}}, "move", "S-0001", "review", "--json")
	if want := "S-0001 went to review, but what its kluster namespace shows at its head was not read"; code != 0 || !strings.Contains(out, want) || !strings.Contains(out, `"review"`) {
		t.Fatalf("the move must go through and warn %q: %d %s\n%s", want, code, errOut, out)
	}
}

// S-1035 (ADR-0402 § 2, row B12): the operator's send back whose thread
// cannot be opened, the threads folder a file here, keeps its words, which
// tell its agent with flai thread new, and carries the operator's opening of
// that thread, its title and text as flai would have written them, in the
// fatal event.
func TestASendBackWhoseThreadCannotOpenCarriesOpenThreadT4492(t *testing.T) {
	root := storyInReviewOnTheBaseline(t)
	t.Setenv("LOG_FORMAT", "json")
	dir := filepath.Join(root, "wip", threads.Folder)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir, []byte("not a folder\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := runIn(t, root, "move", "S-0001", "in-progress", "--reason", "tests missing", "--by", "alex")
	fatal := find(events(t, errOut), "command failed")
	if code != 1 || fatal == nil {
		t.Fatalf("exit 1 with a fatal event: %d %s", code, errOut)
	}
	title, text := sendback.ByHandTitle("alex", "S-0001", "review", "in-progress"), sendback.ByHandText("alex", "S-0001", "review", "in-progress", "tests missing")
	if msg, _ := fatal["err"].(string); !strings.Contains(msg, "S-0001 moved to in-progress, but its send back's thread could not be opened") || !strings.Contains(msg, "tell its agent with flai thread new --on S-0001 --by flai") {
		t.Errorf("the words are as they were: %q", msg)
	}
	acts := fatalActionsT4404(t, errOut)
	if len(acts) != 1 || acts[0]["method"] != "thread.new" || acts[0]["label"] != "Open the thread on S-0001" {
		t.Fatalf("the fatal event carries %v, want thread.new alone", acts)
	}
	if params, _ := acts[0]["params"].(map[string]any); params["on"] != "S-0001" || params["title"] != title || params["text"] != text {
		t.Errorf("thread.new's params: %v, want on S-0001, %q, and %q", params, title, text)
	}
}

// moveAnswered opens threads on S-0001 in root, from 2026-09-16T10:00:00Z,
// each step a minute after the last, and returns every thread file's
// content by its path:
//
//   - TH-0001 replays TH-1620: agent-S-0001 asks, the orchestrator
//     recommends, alex confirms, and the agent does its work, writing
//     nothing on the thread.
//   - TH-0002: the agent asks, alex answers, and the agent asks again.
//   - TH-0003: planner-S-0001 asks and alex answers.
//   - TH-0004: the agent asks and the orchestrator's recommendation awaits
//     alex.
func moveAnswered(t *testing.T, root string) map[string]string {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 9, 16, 9, 59, 0, 0, time.UTC)
	next := func() time.Time { at = at.Add(time.Minute); return at }
	must := func(_ *threads.Thread, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, by := range []string{"agent-S-0001", "agent-S-0001", "planner-S-0001", "agent-S-0001"} {
		must(threads.New(repo, threads.NewOptions{Title: "Where does each row land", On: "S-0001", Author: by, Text: "Where?", Now: next()}))
	}
	must(threads.ReplyWith(repo, "TH-0001", "orchestrator", "In the inventory.", next(), threads.Marks{Recommendation: true}))
	must(threads.Confirm(repo, "TH-0001", "alex", next()))
	must(threads.Reply(repo, "TH-0002", "alex", "Here.", next()))
	must(threads.Reply(repo, "TH-0002", "agent-S-0001", "And the totals?", next()))
	must(threads.Reply(repo, "TH-0003", "alex", "Here.", next()))
	must(threads.ReplyWith(repo, "TH-0004", "orchestrator", "In the inventory.", next(), threads.Marks{Recommendation: true}))
	return moveThreadFiles(t, root)
}

// moveSettle resolves, by alex, each of ids in root, the threads of
// moveAnswered that the move to review does not resolve and that would
// otherwise hold it (ADR-0410 §1), and returns every thread file's content
// by its path.
func moveSettle(t *testing.T, root string, ids ...string) map[string]string {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if _, err := threads.Resolve(repo, id, "alex", "Settled.", time.Date(2026, 9, 16, 11, 0, 0, 0, time.UTC)); err != nil {
			t.Fatal(err)
		}
	}
	return moveThreadFiles(t, root)
}

// moveThreadFiles is every thread file in root's content, by its path.
func moveThreadFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(filepath.Join(threads.Dir(repo), "TH-*.md"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, m := range matches {
		data, err := os.ReadFile(m)
		if err != nil {
			t.Fatal(err)
		}
		out[m] = string(data)
	}
	return out
}

// moveThreadsKept fails the test unless every thread file in root is
// byte for byte as was holds it, but for those named in except.
func moveThreadsKept(t *testing.T, root string, was map[string]string, except ...string) {
	t.Helper()
	now := moveThreadFiles(t, root)
	if len(now) != len(was) {
		t.Errorf("%d thread files, want %d", len(now), len(was))
	}
	for path, data := range was {
		if slices.ContainsFunc(except, func(id string) bool { return strings.HasPrefix(filepath.Base(path), id+"-") }) {
			continue
		}
		if now[path] != data {
			t.Errorf("%s changed:\n--- was\n%s\n--- now\n%s", filepath.Base(path), data, now[path])
		}
	}
}

// moveStatus is S-0001's state in root, as its file says.
func moveStatus(t *testing.T, root string) string {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	return it.Status
}

// S-1062 criteria 3 and 5, ADR-0403 §3: flai move of S-0001 to review
// resolves TH-0001, the replay of TH-1620, by the mover, with a reason that
// names the confirmation and the move, and names it in resolved_threads and
// in its text. The others, which would hold the move (ADR-0410 §1), are
// resolved before it, and it leaves them as they were.
func TestMoveToReviewResolvesTheAnsweredThreadsItsAgentOpened(t *testing.T) {
	t.Parallel()
	const reason = "Resolved: answered by alex's confirmation at 2026-09-16T10:05:00Z of the recommendation by orchestrator at 2026-09-16T10:04:00Z and carried out; resolved at S-0001's move to review"
	for _, asJSON := range []bool{true, false} {
		name := "text"
		if asJSON {
			name = "json"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := moveKlusterProject(t, false)
			moveAnswered(t, root)
			was := moveSettle(t, root, "TH-0002", "TH-0003", "TH-0004")
			args := []string{"move", "S-0001", "review", "--by", "agent-S-0001"}
			if asJSON {
				args = append(args, "--json")
			}
			out, errOut, code := runWithApp(t, &app{cwd: root, runner: moveKlusterGit{head: moveKlusterC2}}, args...)
			if code != 0 {
				t.Fatalf("the move to review must go through: %d %s\n%s", code, errOut, out)
			}
			if asJSON {
				var res struct {
					Status   string   `json:"status"`
					Resolved []string `json:"resolved_threads"`
				}
				if err := json.Unmarshal([]byte(out), &res); err != nil || res.Status != workitem.Review || !slices.Equal(res.Resolved, []string{"TH-0001"}) {
					t.Errorf("--json: %v %s; want status review and resolved_threads [TH-0001]", err, out)
				}
			} else if want := "resolved TH-0001, answered threads its agent opened on it"; !strings.Contains(out, want) {
				t.Errorf("the text must say %q:\n%s", want, out)
			}
			repo, err := workitem.Open(root)
			if err != nil {
				t.Fatal(err)
			}
			th, err := threads.Get(repo, "TH-0001")
			if err != nil {
				t.Fatal(err)
			}
			es := th.Entries()
			if last := es[len(es)-1]; th.Open() || last.Author != "agent-S-0001" || last.Text != reason {
				t.Errorf("TH-0001: status %s, last entry by %s: %q; want resolved by agent-S-0001: %q", th.Status, last.Author, last.Text, reason)
			}
			moveThreadsKept(t, root, was, "TH-0001")
		})
	}
}

// S-1062 criterion 5: a move to review a rule refuses resolves nothing, and
// neither does a move other than to review: back to ready, and from there to
// in-progress again.
func TestAMoveOtherThanTheMoveToReviewResolvesNoAnsweredThread(t *testing.T) {
	t.Parallel()
	t.Run("a move to review a rule refuses", func(t *testing.T) {
		t.Parallel()
		root := moveKlusterProject(t, true)
		moveAnswered(t, root)
		was := moveSettle(t, root, "TH-0002", "TH-0003", "TH-0004")
		_, errOut, code := runWithApp(t, &app{cwd: root, runner: moveKlusterGit{head: moveKlusterC2}}, "move", "S-0001", "review", "--by", "agent-S-0001")
		if code == 0 || !strings.Contains(errOut, "acceptance criterion 2 is neither ticked nor waived") {
			t.Fatalf("an unticked criterion must refuse the move: %d %s", code, errOut)
		}
		if st := moveStatus(t, root); st != workitem.InProgress {
			t.Errorf("S-0001 is %s, want in-progress", st)
		}
		moveThreadsKept(t, root, was)
	})
	t.Run("moves back to ready and on to in-progress", func(t *testing.T) {
		t.Parallel()
		root := moveKlusterProject(t, false)
		was := moveAnswered(t, root)
		for _, to := range []string{workitem.Ready, workitem.InProgress} {
			out, errOut, code := runWithApp(t, &app{cwd: root, runner: moveKlusterGit{head: moveKlusterC2}}, "move", "S-0001", to, "--by", "agent-S-0001", "--json")
			if code != 0 || strings.Contains(out, "resolved_threads") {
				t.Fatalf("the move to %s must go through and resolve nothing: %d %s\n%s", to, code, errOut, out)
			}
		}
		moveThreadsKept(t, root, was)
	})
}

// S-1062 criterion 5, ADR-0403 §3: a resolve that fails, the threads folder
// unwritable, refuses the move to review naming the thread, and leaves the
// story in progress and every thread file as it was.
func TestAFailedResolveRefusesTheMoveToReviewNamingTheThread(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes into a folder without write permission")
	}
	root := moveKlusterProject(t, false)
	moveAnswered(t, root)
	was := moveSettle(t, root, "TH-0002", "TH-0003", "TH-0004")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	dir := threads.Dir(repo)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	_, errOut, code := runWithApp(t, &app{cwd: root, runner: moveKlusterGit{head: moveKlusterC2}}, "move", "S-0001", "review", "--by", "agent-S-0001")
	for _, want := range []string{"S-0001 stays in-progress: resolve TH-0001, answered by alex's confirmation", "no thread was resolved: resolve it with flai thread resolve TH-0001"} {
		if code == 0 || !strings.Contains(errOut, want) {
			t.Errorf("the move must be refused saying %q: %d %s", want, code, errOut)
		}
	}
	if st := moveStatus(t, root); st != workitem.InProgress {
		t.Errorf("S-0001 is %s, want in-progress", st)
	}
	moveThreadsKept(t, root, was)
}

// S-1067 criteria 1 and 5, ADR-0410 §1: flai move of S-0001 to review is
// refused while a thread on it is open, or answered and not resolved, naming
// each, its title, and whom it awaits, but for TH-0001, which the move
// resolves itself; nothing is resolved and S-0001 stays in progress. Once the
// others are resolved it goes through.
func TestMoveToReviewRefusesWhileAThreadOnItIsNotResolved(t *testing.T) {
	t.Parallel()
	root := moveKlusterProject(t, false)
	was := moveAnswered(t, root)
	app := &app{cwd: root, runner: moveKlusterGit{head: moveKlusterC2}}
	_, errOut, code := runWithApp(t, app, "move", "S-0001", "review", "--by", "agent-S-0001")
	fatal := find(events(t, errOut), "command failed")
	if fatal == nil {
		t.Fatalf("the move must be refused with a fatal event: %d %s", code, errOut)
	}
	msg, _ := fatal["err"].(string)
	for _, want := range []string{
		`rule: S-0001 cannot go to review while threads on it, on its tasks, or on its narrative are not resolved: TH-0002 "Where does each row land" awaits the operator; TH-0003 "Where does each row land" awaits S-0001's agent (agent-S-0001); TH-0004 "Where does each row land" awaits the operator; `,
		"S-0001 stays in-progress until the operator settles each that awaits them (ADR-0410)",
	} {
		if code == 0 || !strings.Contains(msg, want) {
			t.Errorf("the move must be refused saying %q: %d %s", want, code, msg)
		}
	}
	if strings.Contains(msg, "TH-0001") {
		t.Errorf("TH-0001, which the move resolves, must not be named: %s", msg)
	}
	if st := moveStatus(t, root); st != workitem.InProgress {
		t.Errorf("S-0001 is %s, want in-progress", st)
	}
	moveThreadsKept(t, root, was)
	moveSettle(t, root, "TH-0002", "TH-0003", "TH-0004")
	if out, errOut, code := runWithApp(t, app, "move", "S-0001", "review", "--by", "agent-S-0001", "--json"); code != 0 || !strings.Contains(out, `"TH-0001"`) {
		t.Fatalf("with the others resolved the move must go through, resolving TH-0001: %d %s\n%s", code, errOut, out)
	}
}

// S-1067 criterion 5, ADR-0410 §2: the operator's send back by hand opens
// flai's thread on S-0001, and the agent's move of S-0001 back to review is
// not held by it but resolves it.
func TestTheMoveBackToReviewResolvesTheSendBacksThread(t *testing.T) {
	root := storyInReviewOnTheBaseline(t)
	mustRun(t, root, "move", "S-0001", "in-progress", "--reason", "tests missing", "--by", "alex")
	out := mustRun(t, root, "--json", "move", "S-0001", "review", "--by", "agent-S-0001")
	var res struct {
		Status   string   `json:"status"`
		Resolved []string `json:"resolved_threads"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Status != workitem.Review || !slices.Equal(res.Resolved, []string{"TH-0001"}) {
		t.Fatalf("the move back to review: %v %s; want review, resolving TH-0001", err, out)
	}
	if all := sentBackThreads(t, root); len(all) != 1 || all[0].Open() {
		t.Errorf("the send back's thread must be resolved: %+v", all)
	}
}

// S-1067 criterion 5, ADR-0410 §1: a thread file that cannot be read refuses
// flai move of S-0001 to review, naming the file.
func TestMoveToReviewRefusesOnAThreadThatCannotBeRead(t *testing.T) {
	t.Parallel()
	root := moveKlusterProject(t, false)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(threads.Dir(repo), "TH-0001-bad.md")
	writeFiles(t, root, map[string]string{"wip/threads/TH-0001-bad.md": "no front matter\n"})
	_, errOut, code := runWithApp(t, &app{cwd: root, runner: moveKlusterGit{head: moveKlusterC2}}, "move", "S-0001", "review", "--by", "agent-S-0001")
	for _, want := range []string{"rule: S-0001 cannot go to review while the threads that may be on it cannot be read: ", bad} {
		if code == 0 || !strings.Contains(errOut, want) {
			t.Errorf("the move must be refused saying %q: %d %s", want, code, errOut)
		}
	}
	if st := moveStatus(t, root); st != workitem.InProgress {
		t.Errorf("S-0001 is %s, want in-progress", st)
	}
}

// evMoveProject is a git project whose S-0001, in progress with its one task
// done, has its one criterion ticked, and its worktree a commit on
// story/S-0001 that adds flai/x.go. evidence gives the criterion's evidence's
// commit and file from the branch's head and a commit off the branch.
func evMoveProject(t *testing.T, evidence func(head, side string) (string, string)) string {
	t.Helper()
	root := tempProject(t)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	wt := repo.WorktreePath("S-0001")
	writeFiles(t, root, map[string]string{".gitignore": ".flai-cache/\n"})
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "init")
	gitIn(t, root, "worktree", "add", "-q", "-b", "story/S-0001", wt)
	writeFiles(t, wt, map[string]string{"flai/x.go": "package x\n"})
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "S-0001's change")
	head := gitIn(t, wt, "rev-parse", "HEAD")
	side := gitIn(t, root, "commit-tree", "main^{tree}", "-p", "main", "-m", "a side commit")
	commit, file := evidence(head, side)
	writeFiles(t, root, map[string]string{
		"wip/kanban/stories/S-0001-evidenced.md": `---
id: S-0001
type: story
nature: feature
title: Evidenced
status: in-progress
owner: alex
created: 2026-09-15T08:00:00Z
updated: 2026-09-15T09:18:41Z
transitions:
  - to: ready
    at: 2026-09-15T09:00:00Z
    by: alex
  - to: in-progress
    at: 2026-09-15T09:18:41Z
    by: agent-S-0001
evidence:
  - criterion: one
    commit: ` + commit + `
    files: [` + file + `]
    test: go test ./x
    by: agent-S-0001
    at: 2026-09-15T10:00:00Z
---

# S-0001 Evidenced

## Goal

g

## Acceptance criteria

- [x] one

## Notes
`,
		"wip/kanban/tasks/T-0001-piece.md": `---
id: T-0001
type: task
nature: feature
title: Piece
status: done
parent: S-0001
owner: alex
created: 2026-09-15T08:00:00Z
updated: 2026-09-15T10:00:00Z
transitions:
  - to: ready
    at: 2026-09-15T09:20:00Z
    by: agent-S-0001
  - to: in-progress
    at: 2026-09-15T09:20:00Z
    by: agent-S-0001
  - to: done
    at: 2026-09-15T10:00:00Z
    by: agent-S-0001
---

# T-0001 Piece
`,
	})
	return root
}

// S-1064 criteria 3 and 4, ADR-0404 §4: flai move to review refuses S-0001
// while its ticked criterion's evidence names a commit off its branch or a
// file the branch no longer changes against main, naming the criterion and
// what to do, and moves it while the evidence holds at the head.
func TestMoveToReviewRefusesEvidenceThatNoLongerHoldsAtTheHead(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name     string
		evidence func(head, side string) (string, string)
		refusal  func(head, side string) string
	}{
		{"a commit off the branch", func(_, side string) (string, string) { return side, "flai/x.go" },
			func(_, side string) string {
				return "criterion 1 names commit " + side[:7] + ", which is not story/S-0001's head or an ancestor of it"
			}},
		{"a file the branch no longer changes", func(head, _ string) (string, string) { return head, "flai/gone.go" },
			func(string, string) string {
				return "criterion 1 names flai/gone.go, which story/S-0001 no longer changes against the main branch"
			}},
		{"evidence that holds", func(head, _ string) (string, string) { return head, "flai/x.go" }, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var head, side string
			root := evMoveProject(t, func(h, s string) (string, string) {
				head, side = h, s
				return c.evidence(h, s)
			})
			out, errOut, code := runWithApp(t, &app{cwd: root, runner: execx.System{}}, "move", "S-0001", "review", "--json")
			if c.refusal == nil {
				if code != 0 || !strings.Contains(out, `"review"`) {
					t.Fatalf("the move to review must go through: %d %s\n%s", code, errOut, out)
				}
				return
			}
			for _, want := range []string{"S-0001 cannot go to review while the evidence of a ticked acceptance criterion no longer holds at its branch's head: " + c.refusal(head, side), "tick it again with evidence from the head", "flai criteria tick S-0001 <n> --commit <rev> --file <path>"} {
				if code == 0 || !strings.Contains(errOut, want) {
					t.Errorf("the move must be refused saying %q: %d %s\n%s", want, code, errOut, out)
				}
			}
		})
	}
}
