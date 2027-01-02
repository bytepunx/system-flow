package sendback

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/mdlint"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// newProject is a project on the baseline workflow with one story in it.
func newProject(t *testing.T) (*workitem.Repo, *workitem.Item) {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	epic, err := repo.Create(workitem.NewOptions{Type: workitem.Epic, Title: "Epic", Owner: "alex", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	st, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Send me back", Parent: epic.ID, Owner: "alex", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	return repo, st
}

// On the baseline workflow a story in review is sent back to in-progress.
func TestTargetIsTheBaselinesInProgress(t *testing.T) {
	t.Parallel()
	repo, st := newProject(t)
	st.Status = workitem.Review
	if got := Target(repo.Flow(), st); got != workitem.InProgress {
		t.Errorf("Target = %q, want %q", got, workitem.InProgress)
	}
}

// ADR-0248: the first send back opens the thread by flai on the story, the
// one flai serve starts its agent on; a later one, while it is open, writes
// on it rather than opening another; once it is resolved, a send back opens
// a new one.
func TestThreadOpensOneThreadByFlaiAndWritesOnItWhileItIsOpen(t *testing.T) {
	t.Parallel()
	repo, st := newProject(t)
	title := storygit.SentBackPrefix + "story/" + st.ID + " stopped rebasing onto main"
	// a minute apart, since entries by one author at one minute are one
	at := time.Now()
	first, err := Thread(repo, st.ID, title, "first", at)
	if err != nil {
		t.Fatal(err)
	}
	if first.Opener() != storygit.SentBackAuthor || first.Title != title || first.Anchor.Item != st.ID {
		t.Errorf("the thread: %+v by %s", first, first.Opener())
	}
	second, err := Thread(repo, st.ID, title+" again", "second", at.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID || len(second.Entries()) != 2 || second.Entries()[1].Text != "second" || second.Entries()[1].Author != storygit.SentBackAuthor {
		t.Errorf("the second send back did not write on the open thread: %+v", second.Entries())
	}
	if _, err := threads.Resolve(repo, first.ID, "flai serve", "back in review", at.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	third, err := Thread(repo, st.ID, title, "third", at.Add(3*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if third.ID == first.ID {
		t.Errorf("a send back after the thread was resolved wrote on it: %s", third.ID)
	}
}

// ADR-0402, S-1031: the actions a send back gives Thread ride on the entry
// it writes, a new thread's first and a reply on the open one, and are read
// back out of the entry's text; a send back with none writes none.
func TestThreadCarriesTheSendBacksActionsOnTheEntryItWrites(t *testing.T) {
	t.Parallel()
	repo, st := newProject(t)
	title := storygit.SentBackPrefix + "story/" + st.ID + " stopped rebasing onto main"
	at := time.Now()
	act := actions.RebaseAndResolve(st.ID)
	if _, err := Thread(repo, st.ID, title, "first", at, act); err != nil {
		t.Fatal(err)
	}
	if _, err := Thread(repo, st.ID, title, "second", at.Add(time.Minute), act); err != nil {
		t.Fatal(err)
	}
	th, err := Thread(repo, st.ID, title, "third", at.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	read, err := threads.Get(repo, th.ID)
	if err != nil {
		t.Fatal(err)
	}
	es := read.Entries()
	if len(es) != 3 {
		t.Fatalf("entries: %+v", es)
	}
	for i, e := range es[:2] {
		if len(e.Actions) != 1 || e.Actions[0].Method != "accept.resolve" || e.Actions[0].Label != "Rebase and resolve" ||
			e.Actions[0].Params["id"] != st.ID || e.Actions[0].Follow != (actions.Follow{Kind: actions.FollowResolve, Story: st.ID}) {
			t.Errorf("entry %d's actions: %+v, want Rebase and resolve of %s", i, e.Actions, st.ID)
		}
		if strings.Contains(e.Text, "flai-actions") {
			t.Errorf("entry %d's text keeps the actions block:\n%s", i, e.Text)
		}
	}
	if es[0].Text != "first" || es[1].Text != "second" || len(es[2].Actions) != 0 {
		t.Errorf("the entries' words or the plain send back's actions: %+v", es)
	}
}

// writeLint gives repo's project the markdown lint rules, a configuration
// that refuses a thread that breaks it.
func writeLint(t *testing.T, repo *workitem.Repo, rules string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repo.Root, ".markdownlint.yaml"), []byte(rules), 0o644); err != nil {
		t.Fatal(err)
	}
}

// sendBackLint is this repository's own lint for what a thread's words break.
const sendBackLint = "default: true\nMD013: false\nMD022:\n  lines_below: 0\nMD024:\n  siblings_only: true\nMD025:\n  front_matter_title: \"\"\nMD032: false\nMD041: false\n"

// I-0614: a send back whose words the project's markdown lint refuses is
// written all the same, on a new thread and as a reply on the open one, its
// words whole in one block under a line that says so and names the rules,
// with the operator's actions; words the lint passes are written as they are.
func TestThreadQuotesWordsTheLintRefusesWhole(t *testing.T) {
	t.Parallel()
	repo, st := newProject(t)
	writeLint(t, repo, sendBackLint)
	title := storygit.SentBackPrefix + "story/" + st.ID + " rebased onto main but its close-out stopped"
	act := actions.RebaseAndResolve(st.ID)
	at := time.Now()
	texts := []string{
		"- ui/list.tsx:12: an error\n      \n      more\n\n**Rebase and resolve**",
		"plain words, `quoted`",
		"a line\twith a tab\n\n````\nfour backticks\n````",
	}
	for i, text := range texts {
		if _, err := Thread(repo, st.ID, title, text, at.Add(time.Duration(i)*time.Minute), act); err != nil {
			t.Fatalf("send back %d: %v", i, err)
		}
	}
	all, err := threads.For(repo, st.ID)
	if err != nil || len(all) != 1 || all[0].Title != title || !all[0].Open() {
		t.Fatalf("the threads: %+v, %v; want one open, titled %q", all, err, title)
	}
	es := all[0].Entries()
	refused := func(rules, text string) string {
		return "The project's markdown lint refused these words as flai wrote them (" + rules + "), so flai quotes them whole:\n\n" + mdlint.Fenced(text)
	}
	want := []string{refused("MD009, MD036", texts[0]), texts[1], refused("MD010, MD040", texts[2])}
	if len(es) != len(want) {
		t.Fatalf("entries: %+v", es)
	}
	for i, e := range es {
		if e.Text != want[i] {
			t.Errorf("entry %d:\n%s\nwant:\n%s", i, e.Text, want[i])
		}
		if e.Author != storygit.SentBackAuthor || len(e.Actions) != 1 || e.Actions[0].Label != act.Label {
			t.Errorf("entry %d is by %s with the actions %+v", i, e.Author, e.Actions)
		}
	}
	if !strings.Contains(es[2].Text, "\n`````text\n") {
		t.Errorf("the fence is no longer than the words' own:\n%s", es[2].Text)
	}
}

// A send back whose words the lint refuses quoted too, as one whose title it
// refuses, is answered as the lint's error and writes nothing; one that fails
// otherwise is answered as it failed and not written a second time.
func TestThreadAnswersWhatQuotingDoesNotSettle(t *testing.T) {
	t.Parallel()
	t.Run("a second refusal", func(t *testing.T) {
		t.Parallel()
		repo, st := newProject(t)
		// no line past 80 characters (MD013), which the quoting's own first is
		writeLint(t, repo, "default: true\nMD041: false\nMD025: false\n")
		_, err := Thread(repo, st.ID, storygit.SentBackPrefix+"stopped", "trailing \nspace", time.Now())
		var refused *mdlint.Error
		if !errors.As(err, &refused) {
			t.Fatalf("the error is %v, want the lint's", err)
		}
		if all, err := threads.For(repo, st.ID); err != nil || len(all) != 0 {
			t.Errorf("threads written: %+v, %v", all, err)
		}
	})
	t.Run("another failure", func(t *testing.T) {
		t.Parallel()
		repo, _ := newProject(t)
		writeLint(t, repo, sendBackLint)
		_, err := Thread(repo, "S-9999", storygit.SentBackPrefix+"stopped", "trailing \nspace", time.Now())
		var refused *mdlint.Error
		if err == nil || errors.As(err, &refused) || strings.Contains(err.Error(), "markdown lint") {
			t.Errorf("the error is %v, want the missing story's", err)
		}
		if all, err := threads.List(repo); err != nil || len(all) != 0 {
			t.Errorf("threads written: %+v, %v", all, err)
		}
	})
}

// ADR-0402 § 3: the words a send back gives its agent name the operator's
// step by the label its action carries, and no command to type.
func TestRebaseAgainNamesTheOperatorsStepByItsLabel(t *testing.T) {
	t.Parallel()
	got := RebaseAgain("S-0007")
	if !strings.Contains(got, "the operator's **"+actions.RebaseAndResolve("S-0007").Label+"**") || !strings.Contains(got, "S-0007 is back in review") {
		t.Errorf("RebaseAgain: %s", got)
	}
	if strings.Contains(got, "`") || strings.Contains(got, "flai ") {
		t.Errorf("RebaseAgain gives the operator a command: %s", got)
	}
}

// I-0397: a send back by hand's title begins with the prefix flai serve
// finds the send back's thread by, and gives back who made it; the
// acceptance's and the rebase and resolve job's are not one.
func TestByHandTitleSaysWhoSentItBack(t *testing.T) {
	t.Parallel()
	title := ByHandTitle("alex", "S-0823", "review", "in-progress")
	if want := "Acceptance sent back: alex sent S-0823 back from review to in-progress by hand"; title != want {
		t.Errorf("ByHandTitle = %q, want %q", title, want)
	}
	if by, ok := ByHandMover(title); !ok || by != "alex" || !IsByHand(title) {
		t.Errorf("ByHandMover(%q) = %q, %v", title, by, ok)
	}
	for _, other := range []string{
		storygit.SentBackTitle("story/S-0823", "main", []string{"a.go"}),
		storygit.SentBackPrefix + "story/S-0823 could not be rebased onto main by rebase and resolve",
		"alex sent S-0823 back from review to in-progress by hand",
	} {
		if IsByHand(other) {
			t.Errorf("IsByHand(%q) is true", other)
		}
	}
}

// ADR-0312 §4: a state job's send back's thread is titled with the prefix,
// the story, the state, and what stopped it, and the state reads back from
// it; no other send back's title, nor one without the prefix, names a state,
// and a state job's is no send back by hand.
func TestStateJobTitleNamesTheStateItsJobRanFor(t *testing.T) {
	t.Parallel()
	title := StateJobTitle("S-0823", "integration", "suite smoke failed")
	if want := "Acceptance sent back: S-0823's job on entering integration: suite smoke failed"; title != want {
		t.Errorf("StateJobTitle = %q, want %q", title, want)
	}
	if state, what, ok := StateJobOf(title); !ok || state != "integration" || what != "suite smoke failed" || IsByHand(title) {
		t.Errorf("StateJobOf(%q) = %q, %q, %v; by hand %v", title, state, what, ok, IsByHand(title))
	}
	for _, other := range []string{
		storygit.SentBackTitle("story/S-0823", "main", []string{"a.go"}),
		ByHandTitle("alex", "S-0823", "review", "in-progress"),
		"S-0823's job on entering integration: suite smoke failed",
		storygit.SentBackPrefix + "S-0823's job on entering : nothing",
	} {
		if state, _, ok := StateJobOf(other); ok {
			t.Errorf("StateJobOf(%q) = %q, true", other, state)
		}
	}
}

// S-0923: the title of the thread on a job that waits on another names the
// story, the job, and its id, reads back, and is no send back's, which flai
// serve would start the story's agent on.
func TestJobWaitTitleNamesTheJobAndIsNoSendBack(t *testing.T) {
	t.Parallel()
	title := JobWaitTitle("S-0079", "state job", "S-0079-20261209T172404Z")
	if want := "S-0079's state job S-0079-20261209T172404Z waits on another job"; title != want {
		t.Errorf("JobWaitTitle = %q, want %q", title, want)
	}
	if strings.HasPrefix(title, storygit.SentBackPrefix) {
		t.Errorf("JobWaitTitle = %q begins with %q, which starts the story's agent", title, storygit.SentBackPrefix)
	}
	if story, id, ok := JobWaitOf(title); !ok || story != "S-0079" || id != "S-0079-20261209T172404Z" {
		t.Errorf("JobWaitOf(%q) = %q, %q, %v", title, story, id, ok)
	}
	if story, id, ok := JobWaitOf(JobWaitTitle("S-0079", "rebase and resolve job", "S-0079-1")); !ok || story != "S-0079" || id != "S-0079-1" {
		t.Errorf("JobWaitOf of a rebase and resolve job's = %q, %q, %v", story, id, ok)
	}
	for _, other := range []string{
		StateJobTitle("S-0079", "integration", "suite smoke failed"),
		"S-0079's state job waits on another job",
		"E-0001's state job E-0001-1 waits on another job",
		"S-0079's state job S-0079-1 waits on another job again",
	} {
		if story, id, ok := JobWaitOf(other); ok {
			t.Errorf("JobWaitOf(%q) = %q, %q, true", other, story, id)
		}
	}
}

// I-0397: the operator's move of a story from review to in-progress opens
// the send back's thread by flai with the reason, and a second one while it
// is open writes on it; with no reason the thread says so and has the agent
// ask the mover.
func TestByHandOpensTheSendBacksThreadForTheOperatorsMove(t *testing.T) {
	t.Parallel()
	repo, st := newProject(t)
	at := time.Now()
	th, ok, err := ByHand(repo, repo.Flow(), st, workitem.Review, workitem.InProgress, "alex", "tests missing", at)
	if err != nil || !ok {
		t.Fatalf("ByHand = %v, %v", ok, err)
	}
	if th.Opener() != storygit.SentBackAuthor || th.Anchor.Item != st.ID || !IsByHand(th.Title) || !strings.Contains(th.Entries()[0].Text, "tests missing") {
		t.Errorf("the thread: %q by %s on %s: %q", th.Title, th.Opener(), th.Anchor.Item, th.Entries()[0].Text)
	}
	again, ok, err := ByHand(repo, repo.Flow(), st, workitem.Review, workitem.InProgress, "alex", "", at.Add(time.Minute))
	if err != nil || !ok {
		t.Fatalf("ByHand again = %v, %v", ok, err)
	}
	es := again.Entries()
	if again.ID != th.ID || len(es) != 2 || !strings.Contains(es[1].Text, "gave no reason") || !strings.Contains(es[1].Text, "ask alex on this thread") {
		t.Errorf("the second send back did not write on the open thread: %s %+v", again.ID, es)
	}
	if all, _ := threads.For(repo, st.ID); len(all) != 1 {
		t.Errorf("%d threads on %s, want 1", len(all), st.ID)
	}
}

// I-0397: flai's own send backs open their thread themselves, the story's
// agent is on it already, and a move that is no send back needs no thread.
func TestByHandOpensNoThreadForFlaiTheAgentOrAnotherMove(t *testing.T) {
	t.Parallel()
	repo, st := newProject(t)
	for _, c := range []struct{ from, to, by string }{
		{workitem.Review, workitem.InProgress, storygit.SentBackAuthor},
		{workitem.Review, workitem.InProgress, "agent-" + st.ID},
		{workitem.Ready, workitem.InProgress, "alex"},
	} {
		th, ok, err := ByHand(repo, repo.Flow(), st, c.from, c.to, c.by, "why", time.Now())
		if err != nil || ok || th != nil {
			t.Errorf("ByHand from %s to %s by %s = %v, %v, %v; want no thread", c.from, c.to, c.by, th, ok, err)
		}
	}
	if all, _ := threads.For(repo, st.ID); len(all) != 0 {
		t.Errorf("%d threads on %s, want none", len(all), st.ID)
	}
}

// S-1061 criterion 1: the reason of a send back on the operator's reply
// names the operator and the thread and quotes the reply's first line with
// words, trimmed, and the thread reads back from it.
func TestReplyReasonNamesTheThreadAndQuotesTheRepliesFirstLine(t *testing.T) {
	t.Parallel()
	got := ReplyReason("TH-1623", "alex", "\n  Criterion 5 is not met: the guide says nothing of it.  \n\nAdd a section.")
	if want := `the operator alex replied on TH-1623: "Criterion 5 is not met: the guide says nothing of it."`; got != want {
		t.Errorf("ReplyReason = %s, want %s", got, want)
	}
	if id, ok := ReplyThreadOf(got); !ok || id != "TH-1623" {
		t.Errorf("ReplyThreadOf(%q) = %q, %v; want TH-1623", got, id, ok)
	}
	if got := ReplyReason("TH-0007", "alex", " \n "); got != "the operator alex replied on TH-0007" {
		t.Errorf("ReplyReason of a reply with no words = %q", got)
	}
	if id, ok := ReplyThreadOf("the operator alex replied on TH-0007"); !ok || id != "TH-0007" {
		t.Errorf("ReplyThreadOf of a reason with no quote = %q, %v", id, ok)
	}
}

// S-1061: a first line longer than the reason quotes is cut there and ends
// with an ellipsis; the thread still reads back.
func TestReplyReasonCutsALongFirstLine(t *testing.T) {
	t.Parallel()
	got := ReplyReason("TH-1623", "alex", strings.Repeat("é", replyQuoteMax+40)+"\nnext")
	want := `the operator alex replied on TH-1623: "` + strings.Repeat("é", replyQuoteMax) + `…"`
	if got != want {
		t.Errorf("ReplyReason = %s, want %s", got, want)
	}
	if id, ok := ReplyThreadOf(got); !ok || id != "TH-1623" {
		t.Errorf("ReplyThreadOf(%q) = %q, %v", got, id, ok)
	}
}

// S-1061, ADR-0396 §4: the reason's own words begin and hold none of the
// words the rework metrics read another cause from, so that a send back on
// the operator's reply counts as one by hand; no other send back's reason
// reads as one on a reply.
func TestReplyReasonReadsAsNoOtherSendBack(t *testing.T) {
	t.Parallel()
	got := ReplyReason("TH-1623", "alex", "Please look again.")
	for _, word := range []string{"merge queue batch", "flai serve's kluster", "flai serve's checks of", "rebase and resolve job", "state job"} {
		if strings.HasPrefix(got, word) {
			t.Errorf("%q begins with %q", got, word)
		}
	}
	for _, word := range []string{"stopped on conflicts", "could not rebase", "required check", "requested changes", " stopped"} {
		if strings.Contains(got, word) {
			t.Errorf("%q holds %q", got, word)
		}
	}
	for _, other := range []string{
		"",
		"state job: suite smoke failed",
		"merge queue batch B-1 failed",
		"alex replied on TH-1623",
		"the operator alex replied on S-1061",
		"the operator alex replied on TH-: x",
		"the operator alex sent it back",
		"the delegate decided TH-1623",
		"the delegate decided TH-1623 for the operator: \"x\"",
		"the delegate decided S-1136 in place of the operator: \"x\"",
		"the delegate decided  in place of the operator",
		"delegate decided TH-1623 in place of the operator",
	} {
		if id, ok := ReplyThreadOf(other); ok {
			t.Errorf("ReplyThreadOf(%q) = %q, true", other, id)
		}
	}
}

// S-1136 criterion 3, ADR-0433 §5: the reason of a send back on a decision of
// the delegate's names the delegate and the thread and quotes the verdict, and
// no operator; the thread reads back from it, whatever the verdict says; and
// its own words read as no other send back's, so that it counts as one by
// hand.
func TestDecisionReasonNamesTheDelegateAndTheThread(t *testing.T) {
	t.Parallel()
	got := DecisionReason("TH-1623", "Meet criterion 5: add the section.")
	if want := `the delegate decided TH-1623 in place of the operator: "Meet criterion 5: add the section."`; got != want {
		t.Errorf("DecisionReason = %s, want %s", got, want)
	}
	for _, reason := range []string{
		got,
		DecisionReason("TH-1623", " "),
		DecisionReason("TH-1623", "the operator alex replied on TH-0001: no"),
		DecisionReason("TH-1623", strings.Repeat("é", replyQuoteMax+40)),
	} {
		if id, ok := ReplyThreadOf(reason); !ok || id != "TH-1623" {
			t.Errorf("ReplyThreadOf(%q) = %q, %v; want TH-1623", reason, id, ok)
		}
		for _, word := range []string{"merge queue batch", "flai serve's kluster", "flai serve's checks of", "rebase and resolve job", "state job"} {
			if strings.HasPrefix(reason, word) {
				t.Errorf("%q begins with %q", reason, word)
			}
		}
		for _, word := range []string{"stopped on conflicts", "could not rebase", "required check", "requested changes", " stopped"} {
			if strings.Contains(reason, word) {
				t.Errorf("%q holds %q", reason, word)
			}
		}
	}
	// an operator's words that quote a decision are still the operator's
	if id, ok := ReplyThreadOf(ReplyReason("TH-0007", "alex", "the delegate decided TH-1623 in place of the operator: no")); !ok || id != "TH-0007" {
		t.Errorf("a reply that quotes a decision reads back as %q, %v; want TH-0007", id, ok)
	}
}

// ADR-0433 § 10: the reason of a send back on the operator's overrule names the
// operator, the thread, and that they overruled the delegate, and quotes the
// first line of their answer; the thread reads back from it, whatever the
// answer quotes; and its own words read as no other send back's, so that it
// counts as one by hand.
func TestOverruleReasonNamesTheOperatorAndTheThread(t *testing.T) {
	t.Parallel()
	got := OverruleReason("TH-1623", "alex", "\n  Keep the old port: clients name it.  \n\nSay so in the guide.")
	if want := `the operator alex overruled the delegate's decision on TH-1623: "Keep the old port: clients name it."`; got != want {
		t.Errorf("OverruleReason = %s, want %s", got, want)
	}
	for _, reason := range []string{
		got,
		OverruleReason("TH-1623", "alex", " "),
		OverruleReason("TH-1623", "Alex Robson", "the operator alex replied on TH-0001: no"),
		OverruleReason("TH-1623", "alex", "the delegate decided TH-0001 in place of the operator: no"),
		OverruleReason("TH-1623", "alex", strings.Repeat("é", replyQuoteMax+40)),
		ReplyReason("TH-1623", "alex", "the operator alex overruled the delegate's decision on TH-0001: no"),
		DecisionReason("TH-1623", "the operator alex overruled the delegate's decision on TH-0001: no"),
	} {
		if id, ok := ReplyThreadOf(reason); !ok || id != "TH-1623" {
			t.Errorf("ReplyThreadOf(%q) = %q, %v; want TH-1623", reason, id, ok)
		}
		for _, word := range []string{"merge queue batch", "flai serve's kluster", "flai serve's checks of", "rebase and resolve job", "state job"} {
			if strings.HasPrefix(reason, word) {
				t.Errorf("%q begins with %q", reason, word)
			}
		}
		for _, word := range []string{"stopped on conflicts", "could not rebase", "required check", "requested changes", " stopped"} {
			if strings.Contains(reason, word) {
				t.Errorf("%q holds %q", reason, word)
			}
		}
	}
	for _, other := range []string{
		"the operator alex overruled the delegate's decision on S-1140",
		"the operator alex overruled the delegate's decision on ",
		"alex overruled the delegate's decision on TH-1623",
	} {
		if id, ok := ReplyThreadOf(other); ok {
			t.Errorf("ReplyThreadOf(%q) = %q, true", other, id)
		}
	}
}

// gitProject is newProject in a git repository on main with everything in
// it committed and its story ready, and a git that runs in its root.
func gitProject(t *testing.T) (*workitem.Repo, *workitem.Item, func(args ...string) string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo, st := newProject(t)
	data, _ := os.ReadFile(st.Path)
	if err := os.WriteFile(st.Path, []byte(strings.Replace(string(data), "## Acceptance criteria\n", "## Acceptance criteria\n- [ ] works\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := repo.Get(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Transition(st, workitem.Ready, "alex", "", time.Now()); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		out, err := (execx.System{}).Run(repo.Root, "git", args...)
		if err != nil {
			t.Fatal(out, err)
		}
		return out
	}
	git("init", "-q", "-b", "main")
	for _, kv := range [][2]string{{"user.name", "t"}, {"user.email", "t@t"}, {"commit.gpgsign", "false"}} {
		git("config", kv[0], kv[1])
	}
	git("add", "-A")
	git("commit", "-q", "-m", "init")
	return repo, st, git
}

// rel is path relative to repo's root, as git names it.
func rel(t *testing.T, repo *workitem.Repo, path string) string {
	t.Helper()
	r, err := filepath.Rel(repo.Root, path)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(r)
}

// S-0922 criterion 2: Commit commits on main what the send back wrote since
// Begin, the story's file, the epic that followed it, and the thread, and
// the story's own file even though it was uncommitted before; another
// story's change and a new file under wip that were uncommitted before stay
// uncommitted, and a file staged outside wip stays staged.
func TestCommitCommitsWhatTheSendBackWroteAndLeavesTheRest(t *testing.T) {
	t.Parallel()
	repo, st, git := gitProject(t)
	other, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Someone else's", Parent: st.Parent, Owner: "alex", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "another story")
	before := git("rev-parse", "HEAD")
	data, _ := os.ReadFile(other.Path)
	if err := os.WriteFile(other.Path, append(data, []byte("\nhalf-done edit\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	scratch := filepath.Join(repo.Root, "wip", "agents", "scratch.md")
	if err := os.WriteFile(scratch, []byte("# Scratch\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(st.Path)
	if err := os.WriteFile(st.Path, append(data, []byte("\nthe story's own edit\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if st, err = repo.Get(st.ID); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo.Root, "staged.txt"), []byte("staged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "staged.txt")

	w := Begin(execx.System{}, repo, st.ID)
	if _, err := repo.Transition(st, workitem.InProgress, storygit.SentBackAuthor, "sent back", time.Now()); err != nil {
		t.Fatal(err)
	}
	th, err := Thread(repo, st.ID, storygit.SentBackPrefix+"story/"+st.ID+" stopped rebasing onto main", "sent back", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	c := w.Commit(nil, st.Path, th.Path)
	if c == nil {
		t.Fatal("nothing committed")
	}
	epic, err := repo.Get(st.Parent)
	if err != nil {
		t.Fatal(err)
	}
	if c.Subject != "chore: ["+st.ID+"] send back to its agent" {
		t.Errorf("the commit's subject is %q", c.Subject)
	}
	for _, p := range []string{rel(t, repo, epic.Path), rel(t, repo, st.Path), rel(t, repo, th.Path)} {
		if !slices.Contains(c.Paths, p) {
			t.Errorf("the commit of %v leaves out %s", c.Paths, p)
		}
	}
	for _, p := range []string{rel(t, repo, other.Path), "wip/agents/scratch.md", "staged.txt"} {
		if slices.Contains(c.Paths, p) {
			t.Errorf("the commit of %v sweeps in %s, uncommitted before the send back", c.Paths, p)
		}
	}
	if got := git("rev-parse", "HEAD~1"); got != before {
		t.Errorf("the send back's commit is on %s, want on %s", got, before)
	}
	if got := strings.Fields(git("show", "--name-only", "--format=", "HEAD")); !slices.Equal(got, c.Paths) {
		t.Errorf("the commit changes %v, want %v", got, c.Paths)
	}
	if got, want := git("status", "--porcelain", "--untracked-files=all"), "A  staged.txt\n M "+rel(t, repo, other.Path)+"\n?? wip/agents/scratch.md"; got != want {
		t.Errorf("git status after the commit:\n%s\nwant:\n%s", got, want)
	}
}

// S-0922 criterion 2: a commit the main checkout's hook refuses is warned
// of and leaves the send back as it wrote it, uncommitted; outside git,
// Commit commits nothing.
func TestCommitThatFailsIsWarnedOfAndUndoesNothing(t *testing.T) {
	t.Parallel()
	repo, st, git := gitProject(t)
	before := git("rev-parse", "HEAD")
	hook := filepath.Join(repo.Root, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho refused by the hook\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	w := Begin(execx.System{}, repo, st.ID)
	if _, err := repo.Transition(st, workitem.InProgress, storygit.SentBackAuthor, "sent back", time.Now()); err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	if c := w.Commit(slog.New(slog.NewTextHandler(&logged, nil)), st.Path); c != nil {
		t.Errorf("committed %+v past the hook", c)
	}
	if got := git("rev-parse", "HEAD"); got != before {
		t.Errorf("main moved to %s", got)
	}
	if !strings.Contains(logged.String(), "level=WARN") || !strings.Contains(logged.String(), "refused by the hook") {
		t.Errorf("the failed commit is not warned of with what the hook said:\n%s", logged.String())
	}
	if got, err := repo.Get(st.ID); err != nil || got.Status != workitem.InProgress {
		t.Errorf("the send back was undone: %v %v", got, err)
	}
	if status := git("status", "--porcelain"); !strings.Contains(status, rel(t, repo, st.Path)) {
		t.Errorf("the story's file is not left uncommitted as the send back wrote it:\n%s", status)
	}
	outside, story := newProject(t)
	if c := Begin(execx.System{}, outside, story.ID).Commit(nil, story.Path); c != nil {
		t.Errorf("committed %+v outside git", c)
	}
}

// repeatLab is a project in git with a story and its earlier send back by
// an acceptance logged over paths at the main branch's head, and what makes
// the next one.
type repeatLab struct {
	t     *testing.T
	repo  *workitem.Repo
	story *workitem.Item
	git   func(args ...string) string
	first storygit.Conflict
}

// newRepeatLab logs the acceptance's send back of a new story over paths, an
// hour ago, at the main branch's head.
func newRepeatLab(t *testing.T, paths ...string) *repeatLab {
	t.Helper()
	repo, st, git := gitProject(t)
	lab := &repeatLab{t: t, repo: repo, story: st, git: git}
	lab.first = lab.log(storygit.WhereAccept, time.Now().Add(-time.Hour), paths...)
	return lab
}

// head is the main branch's head commit.
func (lab *repeatLab) head() string { return strings.TrimSpace(lab.git("rev-parse", "HEAD")) }

// commit commits a change to path, from the project's root, on main.
func (lab *repeatLab) commit(path string) {
	lab.t.Helper()
	abs := filepath.Join(lab.repo.Root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		lab.t.Fatal(err)
	}
	data, _ := os.ReadFile(abs)
	if err := os.WriteFile(abs, append(data, []byte("one more line\n")...), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	lab.git("add", "--", path)
	lab.git("commit", "-q", "-m", "change "+path)
}

// log appends the story's line met where at at, over paths, at the main
// branch's head, and answers it as the log has it.
func (lab *repeatLab) log(where string, at time.Time, paths ...string) storygit.Conflict {
	lab.t.Helper()
	c, ok := storygit.RecordConflict(lab.repo.CacheDir(), storygit.Conflict{At: at, Story: lab.story.ID, Where: where, Paths: paths, Main: lab.head()}, storygit.Files{}, nil)
	if !ok {
		lab.t.Fatalf("no line logged for %v", paths)
	}
	return c
}

// S-0922 criterion 3: a send back over the same paths as the story's earlier
// one by an acceptance or the rebase and resolve job, over a main branch that
// gained only commits under flai's folders, the send backs' own among them,
// repeats it; whichever made either.
func TestASendBackOverTheSamePathsAndOnlyFlaisCommitsRepeats(t *testing.T) {
	t.Parallel()
	lab := newRepeatLab(t, "wip/kanban/stories/S-0002-x.md", "src/app.go")
	lab.commit("wip/kanban/stories/S-0002-x.md")
	lab.commit("design/digest/D-0001-x.md")
	// the agent's own sync over the same paths is no send back
	lab.log(storygit.WhereSync, time.Now().Add(-30*time.Minute), "src/app.go", "wip/kanban/stories/S-0002-x.md")
	again := lab.log(storygit.WhereResolve, time.Now(), "src/app.go", "wip/kanban/stories/S-0002-x.md")
	prev, err := Repeat(execx.System{}, lab.repo, again)
	if err != nil || prev == nil {
		t.Fatalf("Repeat = %+v, %v, want the acceptance's send back", prev, err)
	}
	if prev.Where != storygit.WhereAccept || prev.Main != lab.first.Main || !prev.At.Equal(lab.first.At) {
		t.Errorf("Repeat = %+v, want %+v", prev, lab.first)
	}
	if prev, err := Repeat(execx.System{}, lab.repo, lab.first); err != nil || prev != nil {
		t.Errorf("the first send back repeats %+v, %v", prev, err)
	}
}

// S-0922 criterion 3: no repeat after a commit on the main branch outside
// flai's folders, over other paths, for another story, from the agent's own
// sync alone, after an earlier line that recorded no main head, or for a
// line that records none itself.
func TestASendBackIsNoRepeatWhenMainOrThePathsChanged(t *testing.T) {
	t.Parallel()
	paths := []string{"src/app.go"}
	noRepeat := func(t *testing.T, lab *repeatLab, c storygit.Conflict) {
		t.Helper()
		if prev, err := Repeat(execx.System{}, lab.repo, c); err != nil || prev != nil {
			t.Errorf("Repeat = %+v, %v, want none", prev, err)
		}
	}
	t.Run("a commit outside flai's folders", func(t *testing.T) {
		lab := newRepeatLab(t, paths...)
		lab.commit("wip/agents/S-0002.md")
		lab.commit("docs/guide.md")
		noRepeat(t, lab, lab.log(storygit.WhereAccept, time.Now(), paths...))
	})
	t.Run("other paths", func(t *testing.T) {
		lab := newRepeatLab(t, paths...)
		noRepeat(t, lab, lab.log(storygit.WhereAccept, time.Now(), "src/app.go", "src/other.go"))
	})
	t.Run("another story", func(t *testing.T) {
		lab := newRepeatLab(t, paths...)
		c := lab.log(storygit.WhereAccept, time.Now(), paths...)
		c.Story = "S-0999"
		noRepeat(t, lab, c)
	})
	t.Run("the agent's own sync alone", func(t *testing.T) {
		lab := newRepeatLab(t, "src/other.go")
		lab.log(storygit.WhereSync, time.Now().Add(-time.Minute), paths...)
		noRepeat(t, lab, lab.log(storygit.WhereAccept, time.Now(), paths...))
	})
	t.Run("an earlier line with no main head", func(t *testing.T) {
		lab := newRepeatLab(t, "src/other.go")
		if err := storygit.AppendConflict(lab.repo.CacheDir(), storygit.Conflict{At: time.Now().Add(-time.Minute), Story: lab.story.ID, Where: storygit.WhereAccept, Paths: paths}); err != nil {
			t.Fatal(err)
		}
		noRepeat(t, lab, lab.log(storygit.WhereAccept, time.Now(), paths...))
	})
	t.Run("no main head of its own", func(t *testing.T) {
		lab := newRepeatLab(t, paths...)
		c := lab.log(storygit.WhereAccept, time.Now(), paths...)
		c.Main = ""
		noRepeat(t, lab, c)
	})
}

// S-0922 criterion 3: Escalate writes on a repeated send back's thread, by
// flai, the entry for the operator naming the paths and both send backs, so
// that the thread awaits the operator and IsRepeat finds it; it writes
// nothing on a send back that repeats none. A thread's entries are headed by
// their second and author, so the entry joins the send back's own when one
// second holds both, and stands alone when a second's boundary is between
// them (S-0928).
func TestEscalateAsksTheOperatorOnARepeatedSendBacksThread(t *testing.T) {
	t.Parallel()
	sent := time.Date(2026, time.December, 10, 20, 29, 14, int(900*time.Millisecond), time.UTC)
	const sentBack = "sent back"
	for _, c := range []struct {
		name  string
		after time.Duration // from the send back's entry to Escalate's
		joins bool
	}{
		{"in the send back's second", 99 * time.Millisecond, true},
		{"in the next second", 100 * time.Millisecond, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab := newRepeatLab(t, "src/app.go")
			th, err := Thread(lab.repo, lab.story.ID, storygit.SentBackPrefix+"story/"+lab.story.ID+" stopped rebasing onto main", sentBack, sent)
			if err != nil {
				t.Fatal(err)
			}
			now := sent.Add(c.after)
			if prev, err := Escalate(execx.System{}, lab.repo, th.ID, lab.first, now); err != nil || prev != nil {
				t.Fatalf("the first send back was escalated: %+v %v", prev, err)
			}
			if got, _ := threads.Get(lab.repo, th.ID); IsRepeat(got) || len(got.Entries()) != 1 {
				t.Fatalf("the first send back's thread holds %+v", got.Entries())
			}
			lab.commit("wip/kanban/stories/S-0002-x.md")
			again := lab.log(storygit.WhereAccept, time.Now(), "src/app.go")
			prev, err := Escalate(execx.System{}, lab.repo, th.ID, again, now)
			if err != nil || prev == nil {
				t.Fatalf("the repeated send back was not escalated: %+v %v", prev, err)
			}
			got, err := threads.Get(lab.repo, th.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !IsRepeat(got) {
				t.Error("IsRepeat does not find the entry Escalate wrote")
			}
			entries := got.Entries()
			last := entries[len(entries)-1]
			count, opens := 2, RepeatLine+"\n\n"
			if c.joins {
				count, opens = 1, sentBack+"\n\n"+opens
			}
			if len(entries) != count || last.Author != storygit.SentBackAuthor || !strings.HasPrefix(last.Text, opens) {
				t.Errorf("%d entries, want %d, the last by %s opening %q: %+v", len(entries), count, storygit.SentBackAuthor, opens, last)
			}
			if first := entries[0]; !c.joins && first.Text != sentBack {
				t.Errorf("the send back's own entry: %+v", first)
			}
			for _, want := range []string{"`src/app.go`", again.At.UTC().Format(workitem.TimeFormat), lab.first.At.UTC().Format(workitem.TimeFormat), again.Main[:12], lab.first.Main[:12], "cannot settle them alone", "resolve this thread"} {
				if !strings.Contains(last.Text, want) {
					t.Errorf("the entry for the operator lacks %q:\n%s", want, last.Text)
				}
			}
			if sum := inbox.Summarize(lab.repo, inbox.Reader{Agent: "alex"}, got); sum.Awaiting != "operator" {
				t.Errorf("the thread awaits %q, want the operator", sum.Awaiting)
			}
		})
	}
}

// atReviewFlow is the baseline with the validating lane after review, as
// this repository's board has it, whose move to review asks for a reason,
// so that a move with none is one its rules refuse.
const atReviewFlow = `---
title: Board
updated: 2026-12-29
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: validate, kind: waiting, limit: true}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: in-progress, effects: [pull]}
  - {from: in-progress, to: review, rules: [reason-given]}
  - {from: review, to: validate, types: [epic, story]}
  - {from: validate, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: review, to: done, types: [task]}
  - {from: in-progress, to: done, types: [task]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given]}
  - {from: validate, to: in-progress, effects: [send-back], rules: [reason-given]}
  - {from: validate, to: review, types: [epic, story], rules: [reason-given]}
  - {from: in-progress, to: ready}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: [review, validate], to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen]}
---
`

// sentBackLab is S-1029 up to its agent's fix: a story in the validating
// lane whose state job's rebase stopped, sent back to in-progress by flai,
// with the send back's thread flai opened on it.
type sentBackLab struct {
	t     *testing.T
	repo  *workitem.Repo
	story *workitem.Item
	th    *threads.Thread
	at    time.Time
}

func newSentBackLab(t *testing.T) *sentBackLab {
	t.Helper()
	repo, st := newProject(t)
	w, problem := workflow.Parse("design/workflows/board.md", atReviewFlow)
	if problem != nil {
		t.Fatalf("the board: %v", problem)
	}
	repo.Workflow = &w
	lab := &sentBackLab{t: t, repo: repo, story: st, at: time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)}
	for n, to := range []string{workitem.Ready, workitem.InProgress, workitem.Review, "validate"} {
		lab.move(to, "agent-"+st.ID, "the agent moves it", n)
	}
	lab.move(workitem.InProgress, storygit.SentBackAuthor, "the validating lane's state job: the rebase stopped on conflicts in flai/cmd/a.go", 4)
	th, err := Thread(repo, st.ID, StateJobTitle(st.ID, "validate", "the rebase stopped on conflicts in flai/cmd/a.go"), "The rebase of the branch stopped; fix it and move the story to review again.", lab.at.Add(4*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	lab.th = th
	return lab
}

// move moves the story to to by by with reason at the lab's n-th minute,
// with no checks, as flai serve moves it.
func (lab *sentBackLab) move(to, by, reason string, n int) {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story.ID)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(st, to, by, reason, lab.at.Add(time.Duration(n)*time.Minute)); err != nil {
		lab.t.Fatal(err)
	}
	if lab.story, err = lab.repo.Get(st.ID); err != nil {
		lab.t.Fatal(err)
	}
}

// moveChecked is the story's agent's move of it to to with reason, at the
// lab's tenth minute, after the send back, as flai move and item_move make
// it: with the resolve at the move to review that AtReview selects for.
func (lab *sentBackLab) moveChecked(to, reason string) (*workitem.MoveResult, error) {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story.ID)
	if err != nil {
		lab.t.Fatal(err)
	}
	now := lab.at.Add(10 * time.Minute)
	by := "agent-" + st.ID
	res, moved := lab.repo.TransitionChecked(st, to, by, reason, now, false, workitem.MoveChecks{ResolveAnswered: atReviewResolver(lab.repo, by, now)})
	if lab.story, err = lab.repo.Get(st.ID); err != nil {
		lab.t.Fatal(err)
	}
	return res, moved
}

// atReviewResolver resolves, at a story's move to review, the threads
// AtReview selects, by by at now, as flai move's and item_move's resolver
// does (ADR-0403 §3, ADR-0410 §2).
func atReviewResolver(repo *workitem.Repo, by string, now time.Time) workitem.AnswerResolver {
	return func(story *workitem.Item) (workitem.Resolution, error) {
		list, err := AtReview(repo, story)
		if err != nil || len(list) == 0 {
			return workitem.Resolution{}, err
		}
		ids, undo, err := threads.ResolveAnswered(repo, list, by, fmt.Sprintf("resolved at %s's move to review", story.ID), now)
		if err != nil && undo == nil {
			return workitem.Resolution{}, err
		}
		return workitem.Resolution{Threads: ids, Undo: undo}, nil
	}
}

// thread is the lab's send back's thread as its file holds it now.
func (lab *sentBackLab) thread() *threads.Thread {
	lab.t.Helper()
	th, err := threads.Get(lab.repo, lab.th.ID)
	if err != nil {
		lab.t.Fatal(err)
	}
	return th
}

// openOnStory are the IDs of the threads not resolved on the lab's story.
func (lab *sentBackLab) openOnStory() []string {
	lab.t.Helper()
	all, err := threads.List(lab.repo)
	if err != nil {
		lab.t.Fatal(err)
	}
	var out []string
	for _, th := range all {
		if th.Open() && workitem.CanonicalID(threads.StoryOf(lab.repo, th)) == workitem.CanonicalID(lab.story.ID) {
			out = append(out, th.ID)
		}
	}
	return out
}

// S-1067 criterion 3, ADR-0410 §2: S-1029 replayed. The validating lane's
// state job stopped on a rebase, flai sent the story back with its thread,
// the agent fixed it, on its branch, which the move does not read, and moved
// the story to review, and the move resolves the thread, by the agent with a
// reason naming the move, so that no thread holds the story's approval into
// the lane (the merge queue's openThreads).
func TestTheMoveBackToReviewResolvesTheStateJobsSendBack(t *testing.T) {
	t.Parallel()
	lab := newSentBackLab(t)
	id := lab.story.ID
	if got := lab.openOnStory(); !slices.Equal(got, []string{lab.th.ID}) {
		t.Fatalf("open on the story before the fix: %v, want the send back's thread", got)
	}
	res, err := lab.moveChecked(workitem.Review, "the rebase is settled and closed out")
	if err != nil {
		t.Fatalf("the move to review: %v", err)
	}
	if !slices.Equal(res.ResolvedThreads, []string{lab.th.ID}) {
		t.Errorf("resolved at the move: %v, want %s", res.ResolvedThreads, lab.th.ID)
	}
	th := lab.thread()
	es := th.Entries()
	last := es[len(es)-1]
	want := fmt.Sprintf("Resolved: sent back by %s at %s, and %s's agent moved %s back to review with the fix; resolved at %s's move to review",
		storygit.SentBackAuthor, lab.at.Add(4*time.Minute).Format(workitem.TimeFormat), id, id, id)
	if th.Open() || last.Author != "agent-"+id || last.Text != want {
		t.Errorf("the send back's thread after the move: %s, last entry by %s: %q, want %q", th.Status, last.Author, last.Text, want)
	}
	if got := lab.openOnStory(); len(got) != 0 {
		t.Errorf("open on the story in review: %v, want none", got)
	}
	if list, err := AtReview(lab.repo, lab.story); err != nil || len(list) != 0 {
		t.Errorf("AtReview once in review: %d, %v, want none", len(list), err)
	}
}

// ADR-0410 §2: a move its rules refuse, to review with no reason or to
// validate, which no transition from in-progress allows, resolves nothing.
func TestARefusedMoveResolvesNoSendBack(t *testing.T) {
	t.Parallel()
	lab := newSentBackLab(t)
	for _, to := range []string{workitem.Review, "validate"} {
		if _, err := lab.moveChecked(to, ""); err == nil {
			t.Fatalf("the move to %s with no reason went through", to)
		}
		if th := lab.thread(); !th.Open() || len(th.Entries()) != 1 {
			t.Errorf("after the refused move to %s the thread is %s with %d entries, want open as it was", to, th.Status, len(th.Entries()))
		}
	}
}

// ADR-0410 §2: only the move to review resolves the send back's thread; a
// move between other states resolves nothing.
func TestAMoveOtherThanToReviewResolvesNoSendBack(t *testing.T) {
	t.Parallel()
	lab := newSentBackLab(t)
	res, err := lab.moveChecked(workitem.Ready, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.ResolvedThreads) != 0 || !lab.thread().Open() {
		t.Errorf("the move to ready resolved %v; the thread is %s", res.ResolvedThreads, lab.thread().Status)
	}
}

// ADR-0410 §2: a send back's thread that another agent wrote on after flai
// is still the move's to resolve, with every entry kept.
func TestTheMoveResolvesASendBackAnotherAgentWroteOn(t *testing.T) {
	t.Parallel()
	lab := newSentBackLab(t)
	if _, err := threads.Reply(lab.repo, lab.th.ID, "merger-"+lab.story.ID, "The conflict in flai/cmd/a.go is the merger's no longer.", lab.at.Add(6*time.Minute)); err != nil {
		t.Fatal(err)
	}
	before := lab.thread().Entries()
	res, err := lab.moveChecked(workitem.Review, "fixed")
	if err != nil {
		t.Fatal(err)
	}
	th := lab.thread()
	after := th.Entries()
	if !slices.Equal(res.ResolvedThreads, []string{lab.th.ID}) || th.Open() || len(after) != len(before)+1 {
		t.Fatalf("resolved %v; the thread is %s with %d entries, want resolved with %d", res.ResolvedThreads, th.Status, len(after), len(before)+1)
	}
	for i, e := range before {
		if a := after[i]; a.Author != e.Author || a.At != e.At || a.Text != e.Text {
			t.Errorf("entry %d changed: %+v, was %+v", i, after[i], e)
		}
	}
}

// ADR-0410 §4: a send back's thread that repeats an earlier send back awaits
// the operator, so the move back to review leaves it open.
func TestTheMoveLeavesARepeatedSendBackOpen(t *testing.T) {
	t.Parallel()
	lab := newSentBackLab(t)
	if _, err := threads.Reply(lab.repo, lab.th.ID, storygit.SentBackAuthor, RepeatLine+"\n\nOperator: settle it.", lab.at.Add(4*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if list, err := AtReview(lab.repo, lab.story); err != nil || len(list) != 0 {
		t.Errorf("AtReview of a repeated send back: %d, %v, want none", len(list), err)
	}
	res, err := lab.moveChecked(workitem.Review, "fixed")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.ResolvedThreads) != 0 || !lab.thread().Open() {
		t.Errorf("the move resolved %v; the repeated send back's thread is %s, want open", res.ResolvedThreads, lab.thread().Status)
	}
}

// ADR-0410 §1, §2: AtReview selects, in thread ID order, the answered
// threads the story's agent opened (ADR-0403) and flai's send backs' threads
// on the story; not a thread that only carries the send back's title, one
// still awaiting an answer, or a send back on another story.
func TestAtReviewSelectsTheAnsweredAndTheSendBacks(t *testing.T) {
	t.Parallel()
	lab := newSentBackLab(t)
	id, agent := lab.story.ID, "agent-"+lab.story.ID
	other, err := lab.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Another", Parent: lab.story.Parent, Owner: "alex", Now: lab.at})
	if err != nil {
		t.Fatal(err)
	}
	open := func(title, on, by string, n int) string {
		t.Helper()
		th, err := threads.New(lab.repo, threads.NewOptions{Title: title, On: on, Author: by, Text: title + "?", Now: lab.at.Add(time.Duration(n) * time.Minute)})
		if err != nil {
			t.Fatal(err)
		}
		return th.ID
	}
	answered := open("Which way", id, agent, 5)
	if _, err := threads.Reply(lab.repo, answered, "alex", "This way.", lab.at.Add(6*time.Minute)); err != nil {
		t.Fatal(err)
	}
	open("Still asking", id, agent, 7)
	open(storygit.SentBackPrefix+"not flai's", id, agent, 8)
	if _, err := Thread(lab.repo, other.ID, storygit.SentBackPrefix+"another story", "Fix it.", lab.at.Add(9*time.Minute)); err != nil {
		t.Fatal(err)
	}
	list, err := AtReview(lab.repo, lab.story)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, a := range list {
		got = append(got, fmt.Sprintf("%s %v", a.Thread.ID, a.SentBack))
	}
	if want := []string{lab.th.ID + " true", answered + " false"}; !slices.Equal(got, want) {
		t.Errorf("AtReview: %v, want %v", got, want)
	}
	if !ResolvesAtReview(lab.th) {
		t.Error("ResolvesAtReview of the state job's send back: false")
	}
}

// ADR-0410 §2: KindOf knows each of flai's threads on a story by its opener
// and its title, as the code that opens it words the title; a thread with
// the same title by anyone else is none of them.
func TestKindOfKnowsEachOfFlaisThreads(t *testing.T) {
	t.Parallel()
	const id = "S-0104"
	for _, c := range []struct {
		title, by string
		want      Kind
		newCommit bool
	}{
		{StateJobTitle(id, "validate", "the rebase stopped"), storygit.SentBackAuthor, KindSentBack, false},
		{PullRequestTitle(12, id, "the required check ci failed"), ServeAuthor, KindPullRequest, true},
		{PushFailureTitle(id), ServeAuthor, KindPush, false},
		{QueueTitle("20261019-160000", id, "unit"), ServeAuthor, KindQueue, true},
		{KlusterDeployTitle(id), ServeAuthor, KindKluster, false},
		{KlusterChecksTitle(id), ServeAuthor, KindKluster, false},
		{RestartLimitTitle(id, "3 times"), ServeAuthor, KindRestartLimit, false},
		{RebaseStoppedPrefix + id, storygit.SentBackAuthor, KindRebaseStopped, false},
		{RebaseStoppedPrefix + id, "agent-" + id, KindNone, false},
		{PullRequestTitle(12, id, "the required check ci failed"), "agent-" + id, KindNone, false},
		{QueueTitle("20261019-160000", id, "unit"), "alex", KindNone, false},
		{"Pull request #twelve of " + id + ": ci failed", ServeAuthor, KindNone, false},
		{JobWaitTitle(id, "state job", id+"-20261209T172404Z"), ServeAuthor, KindNone, false},
	} {
		th := &threads.Thread{ID: "TH-0001", Title: c.title, Status: "open", Body: "### 2026-12-20T09:00:00Z " + c.by + "\n\nText.\n"}
		if got := KindOf(th); got != c.want || got.AsksNewCommit() != c.newCommit {
			t.Errorf("KindOf(%q by %s) = %d, asks a new commit %v; want %d, %v", c.title, c.by, got, got.AsksNewCommit(), c.want, c.newCommit)
		}
	}
}

// kindFlow is atReviewFlow with the no-open-question rule on the move to
// review, as this repository's board has it, so that a thread the move does
// not resolve refuses it.
var kindFlow = strings.Replace(atReviewFlow, "{from: in-progress, to: review, rules: [reason-given]}", "{from: in-progress, to: review, rules: [reason-given, no-open-question]}", 1)

// kindLab is a story in a git repository sent back to in-progress, its
// branch at failed, the commit that failed, with one of flai's threads on it.
type kindLab struct {
	t      *testing.T
	repo   *workitem.Repo
	story  *workitem.Item
	git    func(args ...string) string
	failed string
	th     *threads.Thread
	at     time.Time
}

// newKindLab is a kindLab whose thread, by flai serve, is titled title,
// saying what failed and, for a send back that asks for a new commit,
// AtNewCommit of the commit that failed.
func newKindLab(t *testing.T, title string, newCommit bool) *kindLab {
	t.Helper()
	return newKindLabBy(t, title, ServeAuthor, newCommit)
}

// newKindLabBy is newKindLab with the thread opened by by.
func newKindLabBy(t *testing.T, title, by string, newCommit bool) *kindLab {
	t.Helper()
	repo, st, git := gitProject(t)
	w, problem := workflow.Parse("design/workflows/board.md", kindFlow)
	if problem != nil {
		t.Fatalf("the board: %v", problem)
	}
	repo.Workflow = &w
	repo.Git = execx.System{}
	git("branch", storygit.Branch(st.ID))
	lab := &kindLab{t: t, repo: repo, story: st, git: git, failed: strings.TrimSpace(git("rev-parse", "HEAD")), at: time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)}
	for n, to := range []string{workitem.InProgress, workitem.Review} {
		lab.move(to, "agent-"+st.ID, "the agent moves it", n)
	}
	lab.move(workitem.InProgress, "flai", "flai serve sends it back", 2)
	text := "It failed; fix it."
	if newCommit {
		text += " " + AtNewCommit(st.ID, workitem.Review, lab.failed)
	}
	th, err := threads.NewByFlai(repo, threads.NewOptions{Title: title, On: st.ID, Author: by, Text: text, Now: lab.at.Add(3 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	lab.th = th
	return lab
}

func (lab *kindLab) move(to, by, reason string, n int) {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story.ID)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, err := lab.repo.Transition(st, to, by, reason, lab.at.Add(time.Duration(n)*time.Minute)); err != nil {
		lab.t.Fatal(err)
	}
	lab.story, _ = lab.repo.Get(st.ID)
}

// fix commits the agent's fix on the story's branch, which the main
// checkout does not check out, and answers its head.
func (lab *kindLab) fix() string {
	lab.t.Helper()
	commit := strings.TrimSpace(lab.git("commit-tree", lab.failed+"^{tree}", "-p", lab.failed, "-m", "fix"))
	lab.git("update-ref", "refs/heads/"+storygit.Branch(lab.story.ID), commit)
	return commit
}

// toReview is the agent's move of the story to review, as flai move and
// item_move make it: the no-open-question rule with the threads AtReview
// selects passed over, and the resolve at the move.
func (lab *kindLab) toReview() (*workitem.MoveResult, error) {
	lab.t.Helper()
	st, err := lab.repo.Get(lab.story.ID)
	if err != nil {
		lab.t.Fatal(err)
	}
	now := lab.at.Add(10 * time.Minute)
	by := "agent-" + st.ID
	checks := workitem.MoveChecks{ResolveAnswered: atReviewResolver(lab.repo, by, now), OpenThreads: atReviewThreads(lab.repo)}
	res, moved := lab.repo.TransitionChecked(st, workitem.Review, by, "fixed and closed out", now, false, checks)
	lab.story, _ = lab.repo.Get(st.ID)
	return res, moved
}

// atReviewThreads is the no-open-question rule's ThreadCheck as flai move's
// and item_move's is: each thread not resolved on the story, marked AtReview
// that AtReview selects.
func atReviewThreads(repo *workitem.Repo) workitem.ThreadCheck {
	return func(story *workitem.Item) ([]workitem.OpenThread, error) {
		list, err := threads.Unresolved(repo, story.ID)
		if err != nil {
			return nil, err
		}
		at, err := AtReview(repo, story)
		if err != nil {
			return nil, err
		}
		resolves := map[string]bool{}
		for _, a := range at {
			resolves[a.Thread.ID] = true
		}
		var out []workitem.OpenThread
		for _, th := range list {
			out = append(out, workitem.OpenThread{ID: th.ID, Title: th.Title, Awaits: story.ID + "'s agent", AtReview: resolves[th.ID]})
		}
		return out, nil
	}
}

func (lab *kindLab) thread() *threads.Thread {
	lab.t.Helper()
	th, err := threads.Get(lab.repo, lab.th.ID)
	if err != nil {
		lab.t.Fatal(err)
	}
	return th
}

// kindCases are flai's threads that the move back to review resolves, other
// than those titled with storygit.SentBackPrefix, each with what its resolve
// says it was, and who opens it, flai serve when by is "".
func kindCases(id string) []struct {
	name, title, said, by string
	newCommit             bool
} {
	return []struct {
		name, title, said, by string
		newCommit             bool
	}{
		{"a failed required check or a requested change", PullRequestTitle(1, id, "the required check build failed"), "sent back by flai serve", "", true},
		{"a failing merge queue batch", QueueTitle("20261019-160000", id, "unit"), "sent back by flai serve", "", true},
		{"a failed push or pull request", PushFailureTitle(id), "sent back by flai serve", "", false},
		{"a failed kluster deploy", KlusterDeployTitle(id), "sent back by flai serve", "", false},
		{"a failed kluster checks run", KlusterChecksTitle(id), "sent back by flai serve", "", false},
		{"the agent past its restarts", RestartLimitTitle(id, "3 times"), "opened by flai serve", "", false},
		{"a rebase's stop its agent settles", RebaseStoppedPrefix + id, "sent back by flai", storygit.SentBackAuthor, false},
	}
}

// S-1067, ADR-0410 §2: for each of the forge's, the merge queue's, and the
// kluster's threads, and the thread at the limit of the agent's restarts, a
// story sent back, fixed at a new commit, and moved to review has the thread
// resolved by the move, by its agent, with a reason naming the move, and the
// new commit for one that asked for it.
func TestTheMoveBackToReviewAtANewCommitResolvesEachKindOfFlaisThread(t *testing.T) {
	t.Parallel()
	for _, c := range kindCases("S-0001") {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab := newKindLabBy(t, c.title, cmp.Or(c.by, ServeAuthor), c.newCommit)
			id := lab.story.ID
			if id != "S-0001" {
				t.Fatalf("the lab's story is %s, want S-0001", id)
			}
			head := lab.fix()
			res, err := lab.toReview()
			if err != nil {
				t.Fatalf("the move to review: %v", err)
			}
			if !slices.Equal(res.ResolvedThreads, []string{lab.th.ID}) {
				t.Errorf("resolved at the move: %v, want %s", res.ResolvedThreads, lab.th.ID)
			}
			th := lab.thread()
			last := th.Entries()[len(th.Entries())-1]
			if th.Open() || last.Author != "agent-"+id || !strings.Contains(last.Text, c.said) || !strings.HasSuffix(last.Text, "resolved at "+id+"'s move to review") {
				t.Errorf("the thread after the move: %s, last entry by %s: %q", th.Status, last.Author, last.Text)
			}
			if at := head[:12] + ", a new commit"; c.newCommit != strings.Contains(last.Text, at) {
				t.Errorf("the resolve names the new commit %v, want %v: %q", strings.Contains(last.Text, at), c.newCommit, last.Text)
			}
		})
	}
}

// S-1067, ADR-0410 §2: at the commit that failed, a failed required check's
// and a failing batch's threads are not AtReview's, so that the rule refuses
// the move naming the thread, and the refused move resolves nothing; the
// kinds that resolve at any head go through at that commit.
func TestAtTheCommitThatFailedTheMoveIsRefusedForANewCommitsThreadOnly(t *testing.T) {
	t.Parallel()
	for _, c := range kindCases("S-0001") {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab := newKindLabBy(t, c.title, cmp.Or(c.by, ServeAuthor), c.newCommit)
			list, err := AtReview(lab.repo, lab.story)
			if err != nil {
				t.Fatal(err)
			}
			if c.newCommit == (len(list) == 1) {
				t.Fatalf("AtReview at the commit that failed: %d threads, want one only for a kind that resolves at any head", len(list))
			}
			res, err := lab.toReview()
			if !c.newCommit {
				if err != nil || lab.thread().Open() {
					t.Fatalf("the move at the same head: %v, the thread %s; want it through and the thread resolved", err, lab.thread().Status)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), lab.th.ID) || !strings.Contains(err.Error(), c.title) {
				t.Fatalf("the move at the commit that failed: %v, want refused naming %s %q", err, lab.th.ID, c.title)
			}
			if res != nil && len(res.ResolvedThreads) != 0 {
				t.Errorf("the refused move resolved %v", res.ResolvedThreads)
			}
			if th := lab.thread(); !th.Open() || len(th.Entries()) != 1 || lab.story.Status != workitem.InProgress {
				t.Errorf("after the refused move the thread is %s with %d entries and the story %s, want open as it was, in progress", th.Status, len(th.Entries()), lab.story.Status)
			}
		})
	}
}

// ADR-0410 §2: a send back that asks for a new commit whose thread names no
// commit that failed, as one an older flai opened, or whose story's branch
// git cannot read, is not AtReview's: the move cannot tell its head is new.
func TestANewCommitsThreadWithNoFailedCommitOrBranchIsNotAtReviews(t *testing.T) {
	t.Parallel()
	lab := newKindLab(t, QueueTitle("20261019-160000", "S-0001", "unit"), false)
	lab.fix()
	if list, err := AtReview(lab.repo, lab.story); err != nil || len(list) != 0 {
		t.Errorf("AtReview of a thread naming no commit that failed: %d, %v, want none", len(list), err)
	}
	lab = newKindLab(t, QueueTitle("20261019-160000", "S-0001", "unit"), true)
	lab.fix()
	lab.repo.Git = nil
	if list, err := AtReview(lab.repo, lab.story); err != nil || len(list) != 0 {
		t.Errorf("AtReview with no git to read the branch: %d, %v, want none", len(list), err)
	}
}

// ADR-0410 §2, §3: AsksAgent is each send back of flai's that asks the
// story's agent for a fix, which flai serve's awaiting block passes over,
// and not the thread at the limit of the agent's restarts, which awaits the
// operator, nor a resolved one; ResolvesAtReview is both.
func TestAsksAgentIsEachSendBackButNotTheRestartLimit(t *testing.T) {
	t.Parallel()
	for _, c := range kindCases("S-0104") {
		th := &threads.Thread{ID: "TH-0001", Title: c.title, Status: "open", Body: "### 2026-12-20T09:00:00Z " + cmp.Or(c.by, ServeAuthor) + "\n\nText.\n"}
		restart := c.name == "the agent past its restarts"
		if AsksAgent(th) == restart || !ResolvesAtReview(th) {
			t.Errorf("%s: AsksAgent %v, ResolvesAtReview %v", c.name, AsksAgent(th), ResolvesAtReview(th))
		}
		th.Status = "resolved"
		if AsksAgent(th) || ResolvesAtReview(th) {
			t.Errorf("%s resolved: AsksAgent %v, ResolvesAtReview %v, want neither", c.name, AsksAgent(th), ResolvesAtReview(th))
		}
	}
}

// FailedAt reads back the commit AtNewCommit names, from the opener's
// newest entry that names one.
func TestFailedAtReadsBackTheCommitAtNewCommitNames(t *testing.T) {
	t.Parallel()
	const a, b = "aaaaaaaaaaaa1111111111111111111111111111", "bbbbbbbbbbbb2222222222222222222222222222"
	body := "### 2026-12-20T09:00:00Z flai serve\n\nFailed. " + AtNewCommit("S-0104", "review", a) + "\n\n" +
		"### 2026-12-20T09:05:00Z flai serve\n\nFailed again. " + AtNewCommit("S-0104", "review", b) + "\n\n" +
		"### 2026-12-20T09:06:00Z agent-S-0104\n\nAt a commit other than `cccccccccccc`, the one that failed.\n"
	th := &threads.Thread{ID: "TH-0001", Title: QueueTitle("1", "S-0104", "unit"), Status: "open", Body: body}
	if got := FailedAt(th); got != b {
		t.Errorf("FailedAt = %q, want %q", got, b)
	}
}

// S-1067, ADR-0410 §2: the move back to review resolves flai serve's
// Rebase stopped thread only once no rebase waits in the story's worktree;
// while one waits, AtReview leaves it out, so the rule refuses the move
// naming it.
func TestARebaseStoppedThreadWaitsForTheRebaseInTheWorktree(t *testing.T) {
	t.Parallel()
	lab := newKindLabBy(t, RebaseStoppedPrefix+"S-0001", storygit.SentBackAuthor, false)
	wt := lab.repo.WorktreePath(lab.story.ID)
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", wt, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	waits := filepath.Join(wt, ".git", "rebase-merge")
	if err := os.MkdirAll(waits, 0o755); err != nil {
		t.Fatal(err)
	}
	if list, err := AtReview(lab.repo, lab.story); err != nil || len(list) != 0 {
		t.Errorf("AtReview while a rebase waits: %d, %v, want none", len(list), err)
	}
	if err := os.RemoveAll(waits); err != nil {
		t.Fatal(err)
	}
	if list, err := AtReview(lab.repo, lab.story); err != nil || len(list) != 1 || list[0].Thread.ID != lab.th.ID {
		t.Errorf("AtReview once no rebase waits: %d, %v, want %s", len(list), err, lab.th.ID)
	}
}
