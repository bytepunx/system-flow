package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// resolveS0001 is what flai accept S-0001 --by alex --resolve --json says at
// at, with its exit code.
func resolveS0001(t *testing.T, root string, at time.Time) (string, int) {
	t.Helper()
	out, _, code := runInAt(t, root, at, "accept", "S-0001", "--by", "alex", "--resolve", "--json")
	return out, code
}

// heldStoryInReview is orchestratedStoryInReview's project with S-0001 held
// by an uncommitted file in its worktree, which the acceptance's preview
// lists as a blocker, and the story's file as it is then.
func heldStoryInReview(t *testing.T) (root, head string, story []byte) {
	t.Helper()
	root, head = orchestratedStoryInReview(t, false)
	if err := os.WriteFile(filepath.Join(root, ".flai-cache", "worktrees", "S-0001", "cli", "extra.go"), []byte("package cli\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, head, storyFile(t, root)
}

// storyFile is S-0001's file in the main checkout.
func storyFile(t *testing.T, root string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "wip/kanban/stories/S-0001-ship-it.md"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// assertResolveChangedNothing fails unless S-0001's file is still before,
// its branch still at head, main still at mainBefore, and no thread is on
// it: flai accept --resolve moves nothing and opens no thread (S-0804).
func assertResolveChangedNothing(t *testing.T, root, head, mainBefore string, before []byte) {
	t.Helper()
	assertNothingAccepted(t, root, mainBefore)
	if got := gitIn(t, root, "rev-parse", "story/S-0001"); got != head {
		t.Errorf("story/S-0001 moved from %s to %s", head, got)
	}
	if after := storyFile(t, root); string(after) != string(before) {
		t.Errorf("--resolve changed S-0001's file:\n%s", after)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if all, err := threads.For(repo, "S-0001"); err != nil || len(all) != 0 {
		t.Errorf("--resolve opens no thread: %+v %v", all, err)
	}
}

// takeResolve stands in for flai serve, as takeCloseOut does, for the request
// of the fixture's S-0001.
func takeResolve(t *testing.T, cacheDir string, answer func(closeout.Request) closeout.Answer) <-chan closeout.Request {
	t.Helper()
	return takeCloseOutOf(t, cacheDir, "S-0001", answer)
}

// refusedOf is the refusal flai accept --resolve --json printed in out.
func refusedOf(t *testing.T, out string) resolveRefusal {
	t.Helper()
	var r struct {
		Refused resolveRefusal `json:"refused"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return r.Refused
}

// S-0804 criteria 1 and 8: flai accept --resolve on a story in review that
// its acceptance's blockers hold asks flai serve for a rebase and resolve job
// as the operator and answers at once with the job, saying what it does and
// where its output is; it moves nothing and opens no thread. A request while
// a job of the story runs answers that job, a rebase and resolve or a
// close-out, and starts nothing.
func TestAcceptResolveAsksFlaiServeForTheJobAndAnswersAtOnce(t *testing.T) {
	t.Parallel()
	root, head, before := heldStoryInReview(t)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	cache := openProject(t, root).CacheDir()
	log := closeout.LogPath(cache, "S-0001")
	const id = "S-0001-20261116T090000Z"

	got := takeResolve(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Job: id, Story: r.Story, Started: true, Log: log}
	})
	out, code := resolveS0001(t, root, time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC))
	if code != 0 {
		t.Fatalf("flai accept --resolve: %d\n%s", code, out)
	}
	if req := <-got; req.Story != "S-0001" || req.Kind != closeout.KindResolve || req.By != "alex" || req.Message != "" || req.All || req.Fresh {
		t.Errorf("the request flai serve read: %+v", req)
	}
	var ans resolveAnswer
	if err := json.Unmarshal([]byte(out), &ans); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	does := "flai serve rebases story/S-0001 onto the main branch and closes it out at the rebased head, and S-0001 stays in review, ready to accept, unless the rebase stops on conflicts or a step of the close-out fails, when the job sends it back to its agent"
	want := resolveAnswer{ID: "S-0001", Job: id, Started: true, Log: log, Reason: "rebase and resolve job " + id + " started for S-0001: " + does + "; its output is in " + log}
	if ans != want {
		t.Errorf("--json\n got %+v\nwant %+v", ans, want)
	}
	for _, key := range []string{`"id"`, `"job"`, `"started"`, `"running"`, `"log"`, `"reason"`} {
		if !strings.Contains(out, key) {
			t.Errorf("--json must carry %s:\n%s", key, out)
		}
	}
	assertResolveChangedNothing(t, root, head, mainBefore, before)

	// a rebase and resolve job of the story runs: its id, and nothing starts
	dir := closeout.Dir(cache)
	if err := closeout.WriteJob(dir, closeout.Job{ID: id, Story: "S-0001", Kind: closeout.KindResolve, By: "alex", Started: time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	takeResolve(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Job: id, Story: r.Story, Log: log}
	})
	text, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex", "--resolve")
	if want := "rebase and resolve job " + id + " is already running for S-0001, so nothing more starts: " + does + "; its output is in " + log + "\n"; code != 0 || text != want {
		t.Errorf("a job running: exit %d\n got %q\nwant %q\n%s", code, text, want, errOut)
	}

	// a close-out job of the story runs: no rebase and resolve starts
	const closeOut = "S-0001-20261116T091500Z"
	if err := closeout.WriteJob(dir, closeout.Job{ID: closeOut, Story: "S-0001", By: "agent-S-0001", Started: time.Date(2026, 11, 16, 9, 15, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	takeResolve(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Job: closeOut, Story: r.Story, Log: log}
	})
	out, code = resolveS0001(t, root, time.Date(2026, 11, 16, 9, 16, 0, 0, time.UTC))
	ans = resolveAnswer{}
	if err := json.Unmarshal([]byte(out), &ans); err != nil || code != 0 || ans.Job != closeOut || ans.Started || !ans.Running ||
		ans.Reason != "close-out job "+closeOut+" is running for S-0001, so no rebase and resolve starts: ask again once it ends; its output is in "+log {
		t.Errorf("a close-out running: exit %d %v\n%s", code, err, out)
	}
	assertResolveChangedNothing(t, root, head, mainBefore, before)
}

// S-0804, ADR-0302: flai accept --resolve on a story nothing holds is
// refused, saying to accept it, as one on a task and one not in review are;
// beside an acceptance's flags, --yes, or as the orchestrator while
// accept_reviews is off (ADR-0331) it is refused before anything is read. None asks flai serve for anything, and none
// changes the story or opens a thread.
func TestAcceptResolveRefusesAStoryNothingHoldsAndTheFlagsOfAnAcceptance(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, false)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	before := storyFile(t, root)
	cache := openProject(t, root).CacheDir()

	out, code := resolveS0001(t, root, time.Date(2026, 11, 14, 9, 0, 0, 0, time.UTC))
	if want := (resolveRefusal{ID: "S-0001", Reason: "nothing holds S-0001's acceptance, so there is nothing to rebase and resolve: accept it with flai accept S-0001", Actions: []actions.Action{actions.Accept("S-0001")}}); code != exitDocRefused || !reflect.DeepEqual(refusedOf(t, out), want) {
		t.Errorf("a story nothing holds must be refused with exit %d: %d\n%s", exitDocRefused, code, out)
	}
	out, _, code = runIn(t, root, "accept", "T-0001", "--by", "alex", "--resolve", "--json")
	if r := refusedOf(t, out); code != exitDocRefused || r.ID != "T-0001" || !strings.HasPrefix(r.Reason, "T-0001 is not a story: ") {
		t.Errorf("a task must be refused with exit %d: %d\n%s", exitDocRefused, code, out)
	}

	for _, args := range [][]string{
		{"--dry-run"}, {"--batch", "20261114-090000"}, {"--yes"}, {"--without-kluster"}, {"--trailer", "X: y"},
	} {
		_, errOut, code := runIn(t, root, append([]string{"accept", "S-0001", "--by", "alex", "--resolve"}, args...)...)
		if code == 0 || !strings.Contains(errOut, "--resolve accepts nothing") {
			t.Errorf("--resolve %v must be refused: %d %s", args, code, errOut)
		}
	}
	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--resolve"); code == 0 ||
		!strings.Contains(errOut, "the orchestrator asks for a story's rebase and resolve only with orchestration.permissions.accept_reviews, which is off") {
		t.Errorf("--resolve by the orchestrator while accept_reviews is off must be refused, naming the permission: %d %s", code, errOut)
	}
	if _, err := os.Stat(closeout.File(closeout.Dir(cache), "S-0001", closeout.RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("a refused --resolve asked flai serve: %v", err)
	}
	assertResolveChangedNothing(t, root, head, mainBefore, before)

	// a story not in review
	if _, errOut, code := runIn(t, root, "move", "S-0001", "in-progress", "--reason", "more to do"); code != 0 {
		t.Fatal(errOut)
	}
	out, code = resolveS0001(t, root, time.Date(2026, 11, 14, 9, 5, 0, 0, time.UTC))
	if r := refusedOf(t, out); code != exitDocRefused || r.ID != "S-0001" || !strings.HasPrefix(r.Reason, "S-0001 is in in-progress, not in review: ") {
		t.Errorf("a story in progress must be refused with exit %d: %d\n%s", exitDocRefused, code, out)
	}
}

// S-0804: a request flai serve refuses is refused with exit 4 and its
// reason, naming flai serve, and so is an answer with no job, as a flai serve
// older than the resolve job gives; neither changes the story or opens a
// thread.
func TestAcceptResolveRefusesWhatFlaiServeRefuses(t *testing.T) {
	t.Parallel()
	root, head, before := heldStoryInReview(t)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	cache := openProject(t, root).CacheDir()

	why := "S-0001 is in in-progress, not in review: rebase and resolve runs only for a story in review, so nothing runs"
	takeResolve(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Story: r.Story, Reason: why}
	})
	out, code := resolveS0001(t, root, time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC))
	if want := (resolveRefusal{ID: "S-0001", Reason: "flai serve runs no rebase and resolve for S-0001: " + why}); code != exitDocRefused || !reflect.DeepEqual(refusedOf(t, out), want) {
		t.Errorf("a refusal: exit %d\n%s", code, out)
	}

	takeResolve(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Story: r.Story, Recorded: true, Verdict: closeout.VerdictPassed, Commit: head}
	})
	_, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex", "--resolve")
	if code != exitDocRefused || !strings.Contains(errOut, "as a flai serve older than S-0804 does, so nothing runs: upgrade flai with flai self-upgrade, restart flai serve with flai host restart serve, and ask again") {
		t.Errorf("an answer with no job: exit %d\n%s", code, errOut)
	}
	// S-1035 (ADR-0402): the answer with no job carries Upgrade flai, to the
	// latest release, in the fatal event accept.resolve reads
	if acts := fatalActionsT4404(t, errOut); len(acts) != 1 || acts[0]["method"] != "host.upgrade" || acts[0]["params"].(map[string]any)["version"] != "" {
		t.Errorf("an answer with no job must carry Upgrade flai: %v\n%s", acts, errOut)
	}
	assertResolveChangedNothing(t, root, head, mainBefore, before)
}

// ADR-0320: a request flai serve holds while its upgrade waits for the jobs
// it runs is no refusal: flai accept --resolve prints why and exits 0, and
// the story stays as it was until the job runs after the restart.
func TestAcceptResolveSaysWhenFlaiServeHoldsTheRequest(t *testing.T) {
	t.Parallel()
	root, head, before := heldStoryInReview(t)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	cache := openProject(t, root).CacheDir()

	why := "flai serve upgrades to flai 1.49.0 once the jobs it runs end, at most 45 minutes from now, so it holds S-0001's rebase and resolve and starts it once it has restarted"
	takeResolve(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Story: r.Story, Held: true, Reason: why}
	})
	out, _, code := runIn(t, root, "accept", "S-0001", "--by", "alex", "--resolve")
	if code != 0 || strings.TrimSpace(out) != why {
		t.Errorf("a held request: exit %d\n%s", code, out)
	}
	assertResolveChangedNothing(t, root, head, mainBefore, before)
}

// S-0804: with no flai serve to take the request, flai accept --resolve
// withdraws it and is refused with exit 4, saying to start flai serve; the
// story stays as it was. It shortens resolveJobWait, so it does not run in
// parallel.
func TestAcceptResolveWithoutFlaiServeIsRefused(t *testing.T) {
	root, head, before := heldStoryInReview(t)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	was := resolveJobWait
	resolveJobWait = closeout.Wait{Take: 50 * time.Millisecond, Poll: 5 * time.Millisecond}
	t.Cleanup(func() { resolveJobWait = was })

	out, code := resolveS0001(t, root, time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC))
	want := resolveRefusal{ID: "S-0001", Reason: "flai serve did not take the request for S-0001's rebase and resolve, so nothing runs and S-0001 stays in review: start flai serve for this project with flai host start serve, and ask again"}
	if code != exitDocRefused || !reflect.DeepEqual(refusedOf(t, out), want) {
		t.Errorf("no flai serve: exit %d\n%s", code, out)
	}
	cache := openProject(t, root).CacheDir()
	if _, err := os.Stat(closeout.File(closeout.Dir(cache), "S-0001", closeout.RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("the request was not withdrawn: %v", err)
	}
	assertResolveChangedNothing(t, root, head, mainBefore, before)
}

// I-0572, ADR-0430: when flai serve runs for the project and does not take
// the request, flai accept --resolve withdraws it and is refused with exit 4,
// naming flai serve's process and saying to ask again, not to start it; the
// story stays as it was. It shortens resolveJobWait, so it does not run in
// parallel.
func TestAcceptResolveNotTakenByARunningFlaiServeSaysToAskAgain(t *testing.T) {
	root, head, before := heldStoryInReview(t)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	was := resolveJobWait
	resolveJobWait = closeout.Wait{Take: 50 * time.Millisecond, Poll: 5 * time.Millisecond}
	t.Cleanup(func() { resolveJobWait = was })
	writeServeState(t, configOf(t), serve.Status{Connections: map[string]channel.State{root: {}}})

	out, code := resolveS0001(t, root, time.Date(2026, 11, 16, 9, 0, 0, 0, time.UTC))
	want := resolveRefusal{ID: "S-0001", Reason: fmt.Sprintf("flai serve (pid %d) runs for this project but did not take the request for S-0001's rebase and resolve within 50ms: the request is withdrawn, nothing runs for it, and S-0001 stays in review, so ask again", os.Getpid())}
	if code != exitDocRefused || !reflect.DeepEqual(refusedOf(t, out), want) {
		t.Errorf("a running flai serve: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(closeout.File(closeout.Dir(openProject(t, root).CacheDir()), "S-0001", closeout.RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("the request was not withdrawn: %v", err)
	}
	assertResolveChangedNothing(t, root, head, mainBefore, before)
}

// ADR-0331 §1, §2: under accept_reviews the orchestrator's flai accept
// --resolve, by its --by or by its role with no --by, asks flai serve for
// the same rebase and resolve job as the operator's, by the orchestrator,
// while the story's last flai verify did not pass; it moves nothing and
// opens no thread. Under its role a --by of another's is refused.
func TestAcceptResolveByTheOrchestratorAsksForTheJobWhileTheVerifyHoldsTheStory(t *testing.T) {
	root, head := orchestratedStoryInReview(t, true)
	mainBefore := gitIn(t, root, "rev-parse", "main")
	repo := openProject(t, root)
	if err := verify.SaveReport(repo, verify.Report{Story: "S-0001", Commit: head, Passed: false, StoppedAt: "vet"}); err != nil {
		t.Fatal(err)
	}
	before := storyFile(t, root)
	cache := repo.CacheDir()
	log := closeout.LogPath(cache, "S-0001")
	const id = "S-0001-20261129T090000Z"
	answer := func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Job: id, Story: r.Story, Started: true, Log: log}
	}

	got := takeResolve(t, cache, answer)
	out, _, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--resolve", "--json")
	if code != 0 {
		t.Fatalf("the orchestrator's --resolve: %d\n%s", code, out)
	}
	if req := <-got; req.Story != "S-0001" || req.Kind != closeout.KindResolve || req.By != "orchestrator" {
		t.Errorf("the request flai serve read: %+v", req)
	}
	var ans resolveAnswer
	if err := json.Unmarshal([]byte(out), &ans); err != nil || ans.Job != id || !ans.Started {
		t.Errorf("--json: %v\n%s", err, out)
	}
	assertResolveChangedNothing(t, root, head, mainBefore, before)

	t.Setenv("FLAI_ROLE", "orchestrate")
	got = takeResolve(t, cache, answer)
	if out, errOut, code := runIn(t, root, "accept", "S-0001", "--resolve", "--json"); code != 0 {
		t.Fatalf("--resolve under the orchestrator's role: %d\n%s%s", code, out, errOut)
	}
	if req := <-got; req.By != "orchestrator" {
		t.Errorf("under the orchestrator's role the request is the orchestrator's: %+v", req)
	}
	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex", "--resolve"); code == 0 ||
		!strings.Contains(errOut, "the orchestrator asks for S-0001's rebase and resolve only as itself, so give --by orchestrator, not --by alex (ADR-0331)") {
		t.Errorf("--by another under the orchestrator's role must be refused: %d %s", code, errOut)
	}
	assertResolveChangedNothing(t, root, head, mainBefore, before)
}

// ADR-0331 §2: the orchestrator's flai accept --resolve on a story whose
// last flai verify passed at its head and covers the main branch is refused
// with exit 4, naming what holds it, here an open thread by its code and an
// uncommitted file in its worktree by its text, which a rebase and resolve
// does not settle; the operator's request on the same story is taken as
// before. With nothing holding it, the orchestrator's is refused as the
// operator's is.
func TestAcceptResolveByTheOrchestratorIsRefusedWhenTheVerifyDoesNotHoldTheStory(t *testing.T) {
	t.Parallel()
	root, head := orchestratedStoryInReview(t, true)
	repo := openProject(t, root)
	if err := verify.SaveReport(repo, verify.Report{Story: "S-0001", Commit: head, Passed: true}); err != nil {
		t.Fatal(err)
	}
	cache := repo.CacheDir()

	out, _, code := runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--resolve", "--json")
	if want := (resolveRefusal{ID: "S-0001", Reason: "nothing holds S-0001's acceptance, so there is nothing to rebase and resolve: accept it with flai accept S-0001", Actions: []actions.Action{actions.Accept("S-0001")}}); code != exitDocRefused || !reflect.DeepEqual(refusedOf(t, out), want) {
		t.Errorf("a story nothing holds must be refused to the orchestrator with exit %d: %d\n%s", exitDocRefused, code, out)
	}

	if err := os.WriteFile(filepath.Join(root, ".flai-cache", "worktrees", "S-0001", "cli", "extra.go"), []byte("package cli\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := runIn(t, root, "thread", "new", "--on", "S-0001", "--by", "alex", "Is it done?", "Say so."); code != 0 {
		t.Fatal(errOut)
	}
	out, _, code = runIn(t, root, "accept", "S-0001", "--by", "orchestrator", "--resolve", "--json")
	r := refusedOf(t, out)
	want := "the orchestrator asks for a story's rebase and resolve only while its verify holds it, and S-0001's last flai verify passed at its head " + head[:7] + " and covers the main branch; what holds it is thread_open, and "
	if code != exitDocRefused || r.ID != "S-0001" || !strings.HasPrefix(r.Reason, want) || !strings.Contains(r.Reason, "extra.go") ||
		!strings.HasSuffix(r.Reason, ", which a rebase and resolve settles none of, so S-0001 stays the operator's (ADR-0331)") {
		t.Errorf("a story its verify does not hold must be refused to the orchestrator with exit %d, naming what holds it: %d\n%s", exitDocRefused, code, out)
	}
	if _, err := os.Stat(closeout.File(closeout.Dir(cache), "S-0001", closeout.RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("a refused --resolve asked flai serve: %v", err)
	}

	// the operator's request on the same story is taken
	got := takeResolve(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Job: "S-0001-20261129T091000Z", Story: r.Story, Started: true, Log: closeout.LogPath(cache, "S-0001")}
	})
	if out, code := resolveS0001(t, root, time.Date(2026, 11, 29, 9, 10, 0, 0, time.UTC)); code != 0 {
		t.Fatalf("the operator's --resolve: %d\n%s", code, out)
	}
	if req := <-got; req.By != "alex" {
		t.Errorf("the operator's request: %+v", req)
	}
}

// validatingBoard is the workflow file with ADR-0394's validating lane after
// review, the only state a story's acceptance leaves from (S-1011).
const validatingBoard = "../internal/workflow/testdata/validating-board.md"

// writeValidatingBoard writes validatingBoard as the workflow file of the
// project at root, so that every command and repo opened in it runs it.
func writeValidatingBoard(t *testing.T, root string) {
	t.Helper()
	board, err := os.ReadFile(validatingBoard)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "design", "workflows")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "board.md"), board, 0o644); err != nil {
		t.Fatal(err)
	}
}

// S-1029, ADR-0401 §1, which lifts ADR-0394 choice 8's refusal: on a board
// whose acceptance leaves from validating alone, flai accept --resolve asks
// flai serve for the rebase and resolve of a story in review, waiting before
// the lane, saying the story stays in review; once the story is in
// validating, which the lane's state job rebases, it is refused with exit 4,
// naming review, and asks flai serve nothing.
func TestAcceptResolveOnAValidatingLaneTakesAStoryInReview(t *testing.T) {
	t.Parallel()
	root, _, _ := heldStoryInReview(t)
	writeValidatingBoard(t, root)
	gitIn(t, root, "add", "design/workflows/board.md")
	gitIn(t, root, "commit", "-q", "-m", "chore: the validating lane")
	repo := openProject(t, root)
	cache := repo.CacheDir()

	log := closeout.LogPath(cache, "S-0001")
	const id = "S-0001-20261218T091000Z"
	got := takeResolve(t, cache, func(r closeout.Request) closeout.Answer {
		return closeout.Answer{Job: id, Story: r.Story, Started: true, Log: log}
	})
	out, code := resolveS0001(t, root, time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))
	if code != 0 {
		t.Fatalf("flai accept --resolve on a story in review: %d\n%s", code, out)
	}
	if req := <-got; req.Story != "S-0001" || req.Kind != closeout.KindResolve || req.By != "alex" {
		t.Errorf("the request flai serve read: %+v", req)
	}
	var ans resolveAnswer
	if err := json.Unmarshal([]byte(out), &ans); err != nil || ans.Job != id || !ans.Started ||
		!strings.Contains(ans.Reason, "and S-0001 stays in review, ready to accept,") {
		t.Errorf("--json: %v\n%s", err, out)
	}

	it, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	it.Status = "validating"
	if err := repo.Save(it); err != nil {
		t.Fatal(err)
	}
	out, code = resolveS0001(t, root, time.Date(2026, 12, 18, 9, 10, 0, 0, time.UTC))
	want := resolveRefusal{ID: "S-0001", Reason: "S-0001 is in validating, not in review: flai accept --resolve asks flai serve to rebase and close out only a story in review whose acceptance something holds"}
	if code != exitDocRefused || !reflect.DeepEqual(refusedOf(t, out), want) {
		t.Errorf("a story in validating must be refused with exit %d, naming review: %d\n%s", exitDocRefused, code, out)
	}
	if _, err := os.Stat(closeout.File(closeout.Dir(cache), "S-0001", closeout.RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("a refused --resolve asked flai serve: %v", err)
	}
}
