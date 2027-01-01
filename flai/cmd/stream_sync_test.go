package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/proc"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// syncProject is a git repository with an epic, for stories whose branches
// sync checks against each other (S-0131). Integration: it runs real git.
func syncProject(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("integration: runs real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	inEnv(t, "FLAI_AGENT", "tester")
	root := tempProject(t)
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents", "wip/archive", "design", "docs"} {
		_ = os.MkdirAll(filepath.Join(root, d), 0o755)
		_ = os.WriteFile(filepath.Join(root, d, ".gitkeep"), nil, 0o644)
	}
	_ = os.WriteFile(filepath.Join(root, ".gitignore"), []byte(".flai-cache/\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("line one\n"), 0o644)
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "config", "user.email", "t@t")
	gitIn(t, root, "config", "user.name", "t")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "init")
	if _, errOut, code := runIn(t, root, "epic", "new", "Epic"); code != 0 {
		t.Fatal(errOut)
	}
	return root
}

// TestAsTester runs the tests whose commands run as the agent tester, as
// together runs them: FLAI_AGENT tester, set once here, so that they run in
// parallel with each other (S-0548).
func TestAsTester(t *testing.T) {
	t.Setenv("FLAI_AGENT", "tester")
	together(t,
		testAcceptFixesTheMainCheckoutsMarkdownBeforeItCommits,
		testAcceptRefusesABranchWhoseLintTheFixLeaves,
		testAcceptRefusesTheMainCheckoutsLintBeforeAnythingChanges,
		testAcceptJSONRefusesABranchsLintWithEachFinding,
		testAcceptJSONRefusesTheMainCheckoutsLintWithEachFinding,
		testAcceptInstallsASubProjectWhoseLockTheStoryChanged,
		testAcceptInstallsNothingForAStoryThatChangesNoInstallPath,
		testAcceptReportsAFailedInstallAndStillAccepts,
		testAcceptDryRunInstallsNothing,
		testDesignProposalsListsTheStoriesChangingTheDesignSystem,
		testTaskAfterIsSetByTaskNewAndEdit,
		testMovingAHeldStoryWarns,
		testBoardMarksAHeldStory,
		testEditAfterHoldsAStoryUntilTheOtherIsDone,
		testMCPOverHTTP,
		testMCPOverHTTPRefusesAnUnansweredWriteBeforeClaudeCodeGivesUp,
		testMoveToDoneJSONRefusesABranchsLintAsAcceptDoes,
		testMoveToDoneJSONRefusesTheMainCheckoutsLintAsAcceptDoes,
		testSharedList,
		testSharedListWarnsOfAnInvalidPattern,
		testSharedAddRemove,
		testSharedCheck,
		testSharedHelpGivesTheDialect,
		testSharedAddAutocommitsTheManifestAlone,
		testSyncTrialMergesOtherOpenBranches,
		testSyncConflictIsAMessageBetweenThePair,
		testSyncListsPathsChangedOutsideTheClaim,
		testSyncListsPathsChangedOutsideANarrowedClaim,
		testSyncRefusesUncommittedChanges,
		testSyncConflictListsPathsAndHowToContinueOrAbort,
		testSyncHandsAStopToTheMergerAndContinuesOnceItIsApproved,
		testSyncRunAgainContinuesAResolvedStopAndSettlesTheStopsAfterIt,
		testSyncOnAReadOnlyGitDirNamesGitsErrorAndTheWayBack,
		testSyncOnAReadOnlyGitDirSaysTheTrialMergeDidNotRun,
		testSyncRegeneratesTheIssueSummaryWhenTheRebaseStopsOnItAlone,
		testAcceptRegeneratesTheIssueSummaryWhenTheRebaseStopsOnItAlone,
		testSyncAndAcceptRegenerateTheIssueSummaryChangedOnMainItself,
		testSyncStopsWhenTheIssueSummaryIsNotTheOnlyConflict,
		testSyncTrialMergeLeavesOutTheIssueSummary,
		testSyncTrialMergeReportsOtherConflictsWithoutTheIssueSummary,
		testSyncTrialMergeLeavesOutTheADRIndex,
		testSyncWritesTheADRIndexBothSidesAddedAnADRToFromTheirFiles,
		testSyncWritesARowOfTheADRIndexBothSidesChangedFromItsFile,
		testSyncTrialMergeLeavesOutWhatMainBrought,
		testSyncTrialMergeReportsWhatBothChangedBesideWhatMainBrought,
		testSyncResolvesAThreadOnWhatMainBrought,
		testSyncFoldsTheBranchsIssueIntoMainsOfTheSameTitle,
		testSyncMergesAnIssueBothSidesBumped,
		testSyncMergesTheBranchsCloseWithTheRemediatesLineMainWrote,
		testSyncTrialMergeLeavesOutIssueFiles,
		testSyncMergesBySectionsADesignDocumentOutsideTheSharedPaths,
		testAcceptMergesBySectionsADesignDocumentOutsideTheSharedPaths,
		testSyncMergesBySentencesAParagraphMainChangedAnotherSentenceOf,
		testAcceptLandsAStoryThatChangedAnotherSentenceOfAParagraphMainChanged,
		testAcceptSendsBackAStoryThatChangedTheSentenceOfAParagraphMainChanged,
		testSyncMergesByWordsATableRowAndASentenceMainInsertedOtherWordsInto,
		testAcceptLandsAStoryThatInsertedOtherWordsIntoATableRowAndASentenceMainChanged,
		testAcceptSendsBackAStoryThatInsertedWordsWhereMainInsertedIntoATableRow,
		testSyncMergesTwoStoriesChangelogLinesByUnion,
		testSyncTrialMergeReadsMergeUnionFromTheMainCheckout,
		testSyncPutsTheBranchsChangelogLinesBackUnderUnreleased,
		testSyncTakesOutTheImportAnotherStoryAddedToo,
		testAcceptMergesAnIssueBothSidesBumped,
		testSyncMergesABumpIntoTheIssueMainClosed,
		testSyncContinuesOverAnIssueTheAgentMergedByHand,
		testSyncAcceptsAPathTheRebasedBranchRemovesOfMain,
		testSyncFixesTheLintOfTheFilesTheBranchChanges,
		testAcceptFixesTheLintOfTheFilesTheBranchChanges,
		testSubprojectAddCreatesTheFolderAndListShowsIt,
		testSubprojectListEmpty,
		testSubprojectAddIntoAFolderThatIsThere,
		testSubprojectSet,
		testSubprojectRemove,
		testSubprojectRefusals,
		testSubprojectAddAutocommitsTheManifestAndTheReadme,
		testShowPrintsTheTaskPlan,
		testBoardCountsAStorysTasks,
		testMovingAWaitingTaskWarnsAndMoves,
		testTopicsOnStoriesAndEpics,
		testShowPrintsAStorysTopics,
		testATouchInsideAnotherClaimTellsBothStories,
		testWorkItemLifecycle,
		testAcceptTellsOverlappingOpenStories,
		testAcceptTellsNoOpenStoryOfASharedPath,
		testAcceptCompletesAnUnacceptedStory,
		testStoryBranchLifecycle,
		testMigrateIDs,
	)
}

// openSyncStory creates story n in progress with touches and opens its
// worktree, returning the worktree's path.
func openSyncStory(t *testing.T, root string, n int, touches string) string {
	t.Helper()
	id := fmt.Sprintf("S-%04d", n)
	title := fmt.Sprintf("Story %d", n)
	if _, errOut, code := runIn(t, root, "story", "new", title, "--epic", "E-0001", "--touches", touches); code != 0 {
		t.Fatal(errOut)
	}
	file := filepath.Join(root, "wip/kanban/stories", fmt.Sprintf("%s-story-%d.md", id, n))
	s, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(file, []byte(strings.Replace(string(s), "## Acceptance criteria\n", "## Acceptance criteria\n- [ ] done\n", 1)), 0o644)
	for _, st := range []string{"ready", "in-progress"} {
		if _, errOut, code := runIn(t, root, "move", id, st); code != 0 {
			t.Fatal(errOut)
		}
	}
	if _, errOut, code := runIn(t, root, "stream", "open", id); code != 0 {
		t.Fatal(errOut)
	}
	return filepath.Join(root, ".flai-cache", "worktrees", id)
}

// commitIn writes content to rel in the worktree and commits it.
func commitIn(t *testing.T, wt, rel, content string) {
	t.Helper()
	p := filepath.Join(wt, rel)
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "change "+rel)
}

func testSyncTrialMergesOtherOpenBranches(t *testing.T) {
	root := syncProject(t)
	one := openSyncStory(t, root, 1, "docs")
	two := openSyncStory(t, root, 2, "docs/guide.md")
	three := openSyncStory(t, root, 3, "design")
	commitIn(t, one, "docs/guide.md", "one's line\n")
	commitIn(t, two, "docs/guide.md", "two's line\n")
	commitIn(t, three, "design/note.md", "three\n")

	out, errOut, code := runIn(t, one, "stream", "sync", "S-0001")
	if code != 0 {
		t.Fatalf("sync: %d %s %s", code, out, errOut)
	}
	for _, want := range []string{
		"story/S-0001 is rebased onto main",
		"story/S-0001 conflicts with story/S-0002 (in progress) in docs/guide.md",
		"story/S-0001 merges cleanly with story/S-0003 (in progress)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("sync output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "outside") {
		t.Errorf("S-0001 changed only what it touches:\n%s", out)
	}
	// the trial merge writes nothing to any worktree
	for _, wt := range []string{one, two, three} {
		if st := gitIn(t, wt, "status", "--porcelain"); st != "" {
			t.Errorf("%s is not clean after sync: %s", wt, st)
		}
	}
	if got := gitIn(t, two, "show", "HEAD:docs/guide.md"); got != "two's line" {
		t.Errorf("story/S-0002 changed: %q", got)
	}

	out, errOut, code = runIn(t, one, "--json", "stream", "sync", "S-0001")
	if code != 0 {
		t.Fatalf("sync --json: %d %s %s", code, out, errOut)
	}
	var res struct {
		OK       bool                   `json:"ok"`
		Branches []storygit.BranchCheck `json:"branches"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if !res.OK || len(res.Branches) != 2 {
		t.Fatalf("branches: %+v", res)
	}
	if b := res.Branches[0]; b.Story != "S-0002" || b.Clean || strings.Join(b.Conflicts, ",") != "docs/guide.md" || b.Branch != "story/S-0002" || b.Status != "in-progress" {
		t.Errorf("conflicting pair: %+v", b)
	}
	if b := res.Branches[1]; b.Story != "S-0003" || !b.Clean || len(b.Conflicts) != 0 {
		t.Errorf("clean pair: %+v", b)
	}
}

// agentInbox is the MCP inbox of agent on the project at root.
func agentInbox(t *testing.T, root, agent string) mcpserver.InboxOut {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ct, st := mcp.NewInMemoryTransports()
	if _, err := mcpserver.New(mcpserver.Options{Repo: repo, Agent: agent, Version: "test"}).Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: agent, Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "inbox", Arguments: map[string]any{}})
	if err != nil || res.IsError {
		t.Fatalf("inbox: %v %+v", err, res)
	}
	var out mcpserver.InboxOut
	data, _ := json.Marshal(res.StructuredContent)
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// ADR-0121: a conflict is a message from the syncing story to the other in
// the pair's conversation, which the sync names and --json gives as the
// branch's conversation; no thread is opened.
func testSyncConflictIsAMessageBetweenThePair(t *testing.T) {
	root := syncProject(t)
	one := openSyncStory(t, root, 1, "docs")
	two := openSyncStory(t, root, 2, "docs/guide.md")
	commitIn(t, one, "docs/guide.md", "one's line\n")
	commitIn(t, two, "docs/guide.md", "two's line\n")
	at := time.Date(2026, 9, 26, 10, 0, 0, 0, time.UTC)
	sync := func(wt, id string, minutes int, args ...string) string {
		t.Helper()
		out, errOut, code := runInAt(t, wt, at.Add(time.Duration(minutes)*time.Minute), append(args, "stream", "sync", id)...)
		if code != 0 {
			t.Fatalf("sync %s: %d %s %s", id, code, out, errOut)
		}
		return out
	}
	conversation := func() *messages.Conversation {
		t.Helper()
		repo, _ := workitem.Open(root)
		c, err := messages.Get(repo, "MS-0001")
		if err != nil {
			t.Fatal(err)
		}
		return c
	}

	out := sync(one, "S-0001", 1)
	if !strings.Contains(out, "story/S-0001 conflicts with story/S-0002 (in progress) in docs/guide.md; see MS-0001\n") {
		t.Fatalf("sync names no conversation:\n%s", out)
	}
	c := conversation()
	if c.From != "S-0001" || c.To != "S-0002" || strings.Join(c.About, ",") != "docs/guide.md" || c.Status != "open" || c.Awaiting() != "S-0002" {
		t.Fatalf("conversation: %+v", c)
	}
	if e := c.Entries(); len(e) != 1 || e[0].Author != "flai" || !strings.Contains(e[0].Text, "story/S-0001 and story/S-0002 conflict when merged") || !strings.Contains(e[0].Text, "- `docs/guide.md`") {
		t.Fatalf("entry: %+v", e)
	}
	repo, _ := workitem.Open(root)
	if all, err := threads.List(repo); err != nil || len(all) != 0 {
		t.Errorf("a thread was opened: %v %+v", err, all)
	}
	// each story's agent finds it in its inbox, S-0002's to answer
	for agent, awaiting := range map[string]string{"agent-S-0001": "other", "agent-S-0002": "you"} {
		if in := agentInbox(t, root, agent); len(in.Messages) != 1 || in.Messages[0].ID != "MS-0001" || in.Messages[0].Awaiting != awaiting {
			t.Errorf("%s's inbox messages: %+v", agent, in.Messages)
		}
	}

	// the other story's sync finds the same paths and writes nothing
	if out := sync(two, "S-0002", 2); !strings.Contains(out, "story/S-0002 conflicts with story/S-0001 (in progress) in docs/guide.md; see MS-0001\n") {
		t.Fatalf("second sync:\n%s", out)
	}
	var res struct {
		Branches []storygit.BranchCheck `json:"branches"`
	}
	if err := json.Unmarshal([]byte(sync(two, "S-0002", 3, "--json")), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Branches) != 1 || res.Branches[0].Conversation != "MS-0001" || res.Branches[0].Thread != "" {
		t.Errorf("--json branches: %+v", res.Branches)
	}
	if n := len(conversation().Entries()); n != 1 {
		t.Errorf("same paths wrote %d entries", n)
	}

	// once the two merge cleanly, sync closes it
	commitIn(t, two, "docs/guide.md", "one's line\n")
	if out := sync(one, "S-0001", 4); !strings.Contains(out, "story/S-0001 merges cleanly with story/S-0002 (in progress)\n") {
		t.Fatalf("clean:\n%s", out)
	}
	if c := conversation(); c.Status != "closed" || !strings.Contains(c.Entries()[1].Text, "merge cleanly at the sync of S-0001") {
		t.Fatalf("not closed: %+v %+v", c, c.Entries())
	}
}

func testSyncListsPathsChangedOutsideTheClaim(t *testing.T) {
	root := syncProject(t)
	wt := openSyncStory(t, root, 1, "docs/guide.md")
	if _, errOut, code := runIn(t, root, "task", "new", "Design it", "--story", "S-0001", "--touches", "design/note.md"); code != 0 {
		t.Fatal(errOut)
	}
	commitIn(t, wt, "docs/guide.md", "inside the story's touches\n")
	commitIn(t, wt, "design/note.md", "inside its task's touches\n")
	commitIn(t, wt, "docs/other.md", "outside\n")
	commitIn(t, wt, "README.md", "outside\n")
	commitIn(t, wt, "wip/stray.md", "flai's folder, left out\n")

	out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001")
	if code != 0 {
		t.Fatalf("sync: %d %s %s", code, out, errOut)
	}
	for _, want := range []string{
		"story/S-0001 changed 2 paths outside S-0001's touches: README.md, docs/other.md",
		"flai touches S-0001 --add README.md docs/other.md",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("sync output lacks %q:\n%s", want, out)
		}
	}
	out, _, _ = runIn(t, wt, "--json", "stream", "sync", "S-0001")
	var res struct {
		Outside []string `json:"outside_touches"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || strings.Join(res.Outside, ",") != "README.md,docs/other.md" {
		t.Errorf("outside_touches: %v %s", err, out)
	}

	// widened as sync says, nothing is outside
	if _, errOut, code := runIn(t, root, "touches", "S-0001", "--add", "README.md", "docs/other.md"); code != 0 {
		t.Fatal(errOut)
	}
	if out, _, _ := runIn(t, wt, "stream", "sync", "S-0001"); strings.Contains(out, "outside") {
		t.Errorf("widened, still outside:\n%s", out)
	}
}

// ADR-0096: once a task names a file in the story's folder touch, the claim
// is narrowed to it, so a file the branch changed elsewhere in the folder is
// reported; a done task's file stays claimed, and widening the task's touches
// clears the report.
func testSyncListsPathsChangedOutsideANarrowedClaim(t *testing.T) {
	root := syncProject(t)
	wt := openSyncStory(t, root, 1, "docs")
	if _, errOut, code := runIn(t, root, "task", "new", "Write the guide", "--story", "S-0001", "--touches", "docs/guide.md"); code != 0 {
		t.Fatal(errOut)
	}
	commitIn(t, wt, "docs/guide.md", "inside the task's touches\n")
	commitIn(t, wt, "docs/other.md", "in the story's folder, outside the narrowed claim\n")
	outside := func() string {
		t.Helper()
		out, errOut, code := runIn(t, wt, "--json", "stream", "sync", "S-0001")
		if code != 0 {
			t.Fatalf("sync: %d %s %s", code, out, errOut)
		}
		var res struct {
			Outside []string `json:"outside_touches"`
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return strings.Join(res.Outside, ",")
	}

	out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001")
	if code != 0 {
		t.Fatalf("sync: %d %s %s", code, out, errOut)
	}
	if want := "story/S-0001 changed 1 path outside S-0001's touches: docs/other.md"; !strings.Contains(out, want) {
		t.Errorf("sync output lacks %q:\n%s", want, out)
	}
	for _, st := range []string{"ready", "in-progress", "done"} {
		if _, errOut, code := runIn(t, root, "move", "T-0001", st); code != 0 {
			t.Fatal(errOut)
		}
	}
	if got := outside(); got != "docs/other.md" {
		t.Errorf("with the task done, outside_touches = %q, want docs/other.md", got)
	}

	// widened in the task's touches, as the ADR tells the agent, nothing is outside
	if _, errOut, code := runIn(t, root, "touches", "T-0001", "docs/guide.md", "docs/other.md"); code != 0 {
		t.Fatal(errOut)
	}
	if got := outside(); got != "" {
		t.Errorf("widened, still outside: %s", got)
	}
}

// ADR-0069: sync never stashes; it refuses a worktree with uncommitted
// changes, touching nothing, and names each path.
func testSyncRefusesUncommittedChanges(t *testing.T) {
	root := syncProject(t)
	wt := openSyncStory(t, root, 1, "docs")
	commitIn(t, wt, "docs/guide.md", "branch's line\n")
	// main moves on, so a rebase would have something to do
	_ = os.WriteFile(filepath.Join(root, "README.md"), []byte("readme\n"), 0o644)
	gitIn(t, root, "add", "README.md")
	gitIn(t, root, "commit", "-q", "-m", "docs: readme")
	head := gitIn(t, wt, "rev-parse", "HEAD")
	_ = os.WriteFile(filepath.Join(wt, "docs", "guide.md"), []byte("half done\n"), 0o644)
	_ = os.WriteFile(filepath.Join(wt, "notes.txt"), []byte("untracked\n"), 0o644)

	out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001")
	if code == 0 {
		t.Fatalf("sync over uncommitted changes succeeded: %s", out)
	}
	for _, want := range []string{
		"story/S-0001 was not synced: its worktree .flai-cache/worktrees/S-0001 has uncommitted changes in 2 paths:\n",
		"\n  docs/guide.md\n",
		"\n  notes.txt\n",
		"To continue: commit them on story/S-0001 (or stash them), then run flai stream sync S-0001 again\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("refusal lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "To abort") {
		t.Errorf("nothing to abort:\n%s", out)
	}
	if !strings.Contains(errOut, "uncommitted changes in docs/guide.md, notes.txt") {
		t.Errorf("error: %s", errOut)
	}

	out, _, code = runIn(t, wt, "--json", "stream", "sync", "S-0001")
	var res struct {
		OK          bool     `json:"ok"`
		Uncommitted []string `json:"uncommitted"`
		Conflicts   []string `json:"conflicts"`
		InProgress  bool     `json:"rebase_in_progress"`
		Continue    string   `json:"continue"`
		Abort       string   `json:"abort"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if code == 0 || res.OK || strings.Join(res.Uncommitted, ",") != "docs/guide.md,notes.txt" || res.Conflicts == nil || len(res.Conflicts) != 0 ||
		res.InProgress || !strings.Contains(res.Continue, "commit them on story/S-0001") || res.Abort != "" {
		t.Errorf("json: %d %+v", code, res)
	}

	// nothing was touched: no rebase, no stash, the work as it was
	if got := gitIn(t, wt, "rev-parse", "HEAD"); got != head {
		t.Errorf("HEAD moved: %s, was %s", got, head)
	}
	if got := gitIn(t, wt, "stash", "list"); got != "" {
		t.Errorf("a stash was made: %s", got)
	}
	for rel, want := range map[string]string{"docs/guide.md": "half done\n", "notes.txt": "untracked\n"} {
		if got, _ := os.ReadFile(filepath.Join(wt, rel)); string(got) != want {
			t.Errorf("%s is %q", rel, got)
		}
	}
}

// I-0219: in S-004's worktree mounted without its main checkout, as in an
// agent container, flai stream sync refuses before it reads the base branch
// from the main checkout, naming it and the MCP tools verify and task_done, and
// changes nothing.
func TestSyncRefusesAWorktreeWhoseMainCheckoutIsAbsent(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	worktree, main := absentMainWorktree(t)
	before := treeOf(t, worktree)
	out, errOut, code := runIn(t, worktree, "stream", "sync", "S-004")
	want := "flai stream sync needs the main checkout " + main + ", which is not here: " + worktree + " is a story worktree mounted without it, as in an agent container; run it on the host, or call the MCP tool verify or task_done"
	if code == 0 || out != "" || !strings.Contains(errOut, want) {
		t.Errorf("exit %d\nout %q\nerr %q, want %q", code, out, errOut, want)
	}
	if after := treeOf(t, worktree); !maps.Equal(before, after) {
		t.Error("a refused sync changed the worktree")
	}
}

// I-0272: in S-0001's agent container its flai reads its configuration from
// the story's cache folder, FLAI_STORY names the story, and the main
// checkout's system-flow.yaml is mounted (ADR-0253) but its .git read-only
// (ADR-0246). There flai stream sync refuses before any git call, naming the
// MCP tools task_done and verify, and the branch and HEAD stay as they were.
// With FLAI_STORY set and the configuration outside the story's cache folder,
// as on the host, it rebases as before.
func TestSyncRefusesInAStorysContainer(t *testing.T) {
	t.Setenv("FLAI_AGENT", "tester")
	root := syncProject(t)
	wt := openSyncStory(t, root, 1, "docs")
	commitIn(t, wt, "docs/guide.md", "branch's line\n")
	// main moves on, so a rebase would have something to do
	_ = os.WriteFile(filepath.Join(root, "README.md"), []byte("readme\n"), 0o644)
	gitIn(t, root, "add", "README.md")
	gitIn(t, root, "commit", "-q", "-m", "docs: readme")
	head := gitIn(t, wt, "rev-parse", "HEAD")
	roleCacheConfig(t, root, "S-0001") // the configuration S-0001's container gives its flai
	t.Setenv("FLAI_STORY", "S-0001")

	out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001")
	if code == 0 || out != "" {
		t.Fatalf("sync in the story's container must be refused: exit %d\n%s", code, out)
	}
	for _, want := range []string{"flai stream sync cannot run in S-0001's agent container", "the main checkout's .git is mounted read-only there", "the MCP tool task_done", "the MCP tool verify", "ADR-0274"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("the refusal must say %q:\n%s", want, errOut)
		}
	}
	if got := gitIn(t, wt, "rev-parse", "HEAD"); got != head {
		t.Errorf("a refused sync moved HEAD from %s to %s", head, got)
	}
	if branch := gitIn(t, wt, "rev-parse", "--abbrev-ref", "HEAD"); branch != "story/S-0001" {
		t.Errorf("a refused sync left %s checked out", branch)
	}
	if storygit.RebaseInProgress(execx.System{}, wt) {
		t.Error("a refused sync started a rebase")
	}

	useConfig(t, filepath.Join(t.TempDir(), "host.json"))
	if out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001"); code != 0 || !strings.Contains(out, "story/S-0001 is rebased onto main") {
		t.Errorf("sync on the host rebases: exit %d\n%s%s", code, out, errOut)
	}
}

// I-0424: while the story's close-out job runs in its worktree, flai stream
// sync refuses before any git call, exits non-zero, and names the job, its
// log, and what to do; the branch and HEAD stay as they were. Run with the
// job's id in FLAI_JOB, as the job's own sync, it rebases.
func TestSyncRefusesWhileTheStorysCloseOutJobRuns(t *testing.T) {
	t.Setenv("FLAI_AGENT", "tester")
	t.Setenv(closeout.JobEnv, "")
	root := syncProject(t)
	wt := openSyncStory(t, root, 1, "docs")
	commitIn(t, wt, "docs/guide.md", "branch's line\n")
	// main moves on, so a rebase would have something to do
	_ = os.WriteFile(filepath.Join(root, "README.md"), []byte("readme\n"), 0o644)
	gitIn(t, root, "add", "README.md")
	gitIn(t, root, "commit", "-q", "-m", "docs: readme")
	head := gitIn(t, wt, "rev-parse", "HEAD")
	dir := closeout.Dir(filepath.Join(root, ".flai-cache"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	job := closeout.Job{ID: "S-0001-20261208T090000Z", Story: "S-0001", By: "agent-S-0001", Started: time.Now(),
		ServePID: os.Getpid(), ServeStart: proc.Started(os.Getpid())}
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}

	out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001")
	if code == 0 || out != "" {
		t.Fatalf("sync while the close-out job runs must be refused: exit %d\n%s", code, out)
	}
	for _, want := range []string{
		"S-0001's close-out job S-0001-20261208T090000Z runs in its worktree, so story/S-0001 is not synced",
		"its log is .flai-cache/verify/jobs/S-0001.log",
		"Wait for the job's verified event (the MCP tool wait_for_events), or for it to end, then run flai stream sync S-0001 again and ask for the close-out again",
	} {
		if !strings.Contains(errOut, want) {
			t.Errorf("the refusal must say %q:\n%s", want, errOut)
		}
	}
	if got := gitIn(t, wt, "rev-parse", "HEAD"); got != head {
		t.Errorf("a refused sync moved HEAD from %s to %s", head, got)
	}
	if storygit.RebaseInProgress(execx.System{}, wt) {
		t.Error("a refused sync started a rebase")
	}

	t.Setenv(closeout.JobEnv, job.ID)
	if out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001"); code != 0 || !strings.Contains(out, "story/S-0001 is rebased onto main") {
		t.Errorf("the job's own sync rebases: exit %d\n%s%s", code, out, errOut)
	}
}

// A sync that stops on conflicts lists each path and how to continue or
// abort, leaves the rebase in progress, and a sync while it is in progress
// is refused with the same paths and steps.
func testSyncConflictListsPathsAndHowToContinueOrAbort(t *testing.T) {
	root := syncProject(t)
	wt := openSyncStory(t, root, 1, "docs")
	// one commit, so the rebase stops on both paths at once
	_ = os.WriteFile(filepath.Join(wt, "docs", "more.md"), []byte("branch's more\n"), 0o644)
	commitIn(t, wt, "docs/guide.md", "branch's line\n")
	head := gitIn(t, wt, "rev-parse", "HEAD")
	_ = os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("main's line\n"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "docs", "more.md"), []byte("main's more\n"), 0o644)
	gitIn(t, root, "add", "docs")
	gitIn(t, root, "commit", "-q", "-m", "docs: on main")
	inProgress := func() bool { return storygit.RebaseInProgress(execx.System{}, wt) }
	steps := []string{
		"\n  docs/guide.md\n",
		"\n  docs/more.md\n",
		"To continue: in .flai-cache/worktrees/S-0001, resolve each conflicting path, git add it, then run flai stream sync S-0001 again\n",
		"To abort: in .flai-cache/worktrees/S-0001, run git rebase --abort, which puts story/S-0001 back as it was before the sync\n",
	}
	type result struct {
		OK          bool     `json:"ok"`
		Uncommitted []string `json:"uncommitted"`
		Conflicts   []string `json:"conflicts"`
		InProgress  bool     `json:"rebase_in_progress"`
		Continue    string   `json:"continue"`
		Abort       string   `json:"abort"`
	}
	syncJSON := func() {
		t.Helper()
		out, _, code := runIn(t, wt, "--json", "stream", "sync", "S-0001")
		var res result
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		if code == 0 || res.OK || !res.InProgress || strings.Join(res.Conflicts, ",") != "docs/guide.md,docs/more.md" ||
			res.Uncommitted == nil || len(res.Uncommitted) != 0 ||
			!strings.Contains(res.Continue, "git add it, then run flai stream sync S-0001 again") || strings.Contains(res.Continue, "rebase --continue") || !strings.Contains(res.Abort, "git rebase --abort") {
			t.Errorf("json: %d %+v", code, res)
		}
	}

	// the sync stops on the conflicts
	out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001")
	if code == 0 {
		t.Fatalf("conflicting sync succeeded: %s", out)
	}
	for _, want := range append([]string{"story/S-0001 was not synced: the rebase onto main stopped on conflicts in 2 paths:\n"}, steps...) {
		if !strings.Contains(out, want) {
			t.Errorf("conflict report lacks %q:\n%s", want, out)
		}
	}
	if !strings.Contains(errOut, "stopped on conflicts in docs/guide.md, docs/more.md") {
		t.Errorf("error: %s", errOut)
	}
	if !inProgress() {
		t.Fatal("the rebase is not left in progress")
	}

	// syncing again while it is in progress is refused with the same steps
	out, errOut, code = runIn(t, wt, "stream", "sync", "S-0001")
	if code == 0 {
		t.Fatalf("sync during a rebase succeeded: %s", out)
	}
	for _, want := range append([]string{"story/S-0001 was not synced: a rebase is already in progress in .flai-cache/worktrees/S-0001, with 2 paths unresolved:\n"}, steps...) {
		if !strings.Contains(out, want) {
			t.Errorf("in-progress report lacks %q:\n%s", want, out)
		}
	}
	if !strings.Contains(errOut, "already in progress") {
		t.Errorf("error: %s", errOut)
	}
	syncJSON()
	if !inProgress() {
		t.Fatal("the refused sync touched the rebase")
	}

	// abort as it says puts the branch back; a --json sync stops the same way
	gitIn(t, wt, "rebase", "--abort")
	if got := gitIn(t, wt, "rev-parse", "HEAD"); got != head {
		t.Errorf("abort left HEAD at %s, was %s", got, head)
	}
	syncJSON()
	if !inProgress() {
		t.Fatal("the --json sync did not stop on the conflicts")
	}
}

// ADR-0400 §5: while the merger can run, flai stream sync records its stop
// on a conflict as the story's rebase merge and reports that the merger has
// it, naming the merge, what waits, and what happens next, in the line
// scripts/close-out.sh repeats; run again with the block open, it refuses,
// and --json names the merge and its pending file; once the merger resolved
// the block, the sync continues the rebase and says so.
func testSyncHandsAStopToTheMergerAndContinuesOnceItIsApproved(t *testing.T) {
	root := syncProject(t)
	wt := openSyncStory(t, root, 1, "docs")
	commitIn(t, wt, "docs/guide.md", "branch's line\n")
	_ = os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("main's line\n"), 0o644)
	gitIn(t, root, "commit", "-q", "-am", "docs: guide on main")
	sync := func(args ...string) (string, string, int) {
		t.Helper()
		a := &app{configPath: configOf(t), cwd: wt, mergerCan: func(string) (bool, string) { return true, "" }}
		return runWithApp(t, a, append(args, "stream", "sync", "S-0001")...)
	}

	out, errOut, code := sync()
	if code == 0 {
		t.Fatalf("the stopped sync succeeded: %s", out)
	}
	for _, want := range []string{
		"story/S-0001 was not synced: the rebase onto main stopped on conflicts in 1 path, which the merger has:\n  docs/guide.md\n",
		"\nThe merger has it: S-0001's rebase merge, round 1, 1 of 1 files wait: docs/guide.md; flai upgrade status --story S-0001 shows them\n",
		"To continue: the merger settles the conflicts in .flai-cache/worktrees/S-0001",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the report lacks %q:\n%s", want, out)
		}
	}
	if !strings.Contains(errOut, "stopped on conflicts in docs/guide.md, which the merger has; the merger settles") {
		t.Errorf("error: %s", errOut)
	}
	if !storygit.RebaseInProgress(execx.System{}, wt) {
		t.Fatal("the rebase is not left waiting for the merger")
	}

	out, _, code = sync("--json")
	var res struct {
		OK        bool                  `json:"ok"`
		Conflicts []string              `json:"conflicts"`
		Merge     *storygit.MergeReport `json:"merge"`
		Continue  string                `json:"continue"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if code == 0 || res.OK || res.Merge == nil || res.Merge.Recorded || res.Merge.Story != "S-0001" || strings.Join(res.Merge.Pending, ",") != "docs/guide.md" ||
		!strings.Contains(res.Continue, "1 file(s) of S-0001's rebase merge are not approved yet: docs/guide.md") {
		t.Fatalf("json with the block open: %d %s", code, out)
	}

	_ = os.WriteFile(filepath.Join(wt, "docs", "guide.md"), []byte("main's line\nbranch's line\n"), 0o644)
	if _, err := upgrade.ResolveIn(upgrade.RebaseStore(root, "S-0001"), "docs/guide.md", 1, "kept both lines", false, "merger", time.Now()); err != nil {
		t.Fatal(err)
	}
	if out, errOut, code := sync(); code != 0 || !strings.Contains(out, "story/S-0001 is rebased onto main: the sync continued the rebase whose rebase merge was approved") {
		t.Fatalf("once approved: %d %s %s", code, out, errOut)
	}
	if got := gitIn(t, wt, "show", "HEAD:docs/guide.md"); got != "main's line\nbranch's line" {
		t.Errorf("docs/guide.md on the branch: %q", got)
	}
}

// I-0351, ADR-0294: S-0002's first commit changes docs/guide.md, as main
// does, which no merge of flai's settles, and its second bumps the issue
// S-0001 bumped on main. The sync stops on docs/guide.md alone; once the
// agent resolves and stages it, flai stream sync run again continues the
// rebase, merges the issue file by its instances and writes the summary
// again at the stop on them, and ends clean, saying it continued the rebase.
func testSyncRunAgainContinuesAResolvedStopAndSettlesTheStopsAfterIt(t *testing.T) {
	root := syncProject(t)
	if _, errOut, code := runInAt(t, root, issueClock, "issue", "new", "Shared friction", "--class", "efficiency"); code != 0 {
		t.Fatal(errOut)
	}
	gitIn(t, root, "add", "design")
	gitIn(t, root, "commit", "-q", "-m", "docs: record shared friction")
	a := openSyncStory(t, root, 1, "design,docs")
	b := openSyncStory(t, root, 2, "design,docs")
	commitIn(t, b, "docs/guide.md", "branch's line\n")
	for i, wt := range []string{a, b} {
		id := fmt.Sprintf("S-%04d", i+1)
		if _, errOut, code := runInAt(t, wt, issueClock.Add(time.Duration(i+1)*time.Hour), "issue", "bump", "I-0001", "--story", id, "--note", "Again in "+id+"."); code != 0 {
			t.Fatal(errOut)
		}
		gitIn(t, wt, "add", "-A")
		gitIn(t, wt, "commit", "-q", "-m", "chore: bump I-0001 in "+id)
	}
	gitIn(t, root, "merge", "-q", "--no-edit", "story/S-0001")
	_ = os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("main's line\n"), 0o644)
	gitIn(t, root, "commit", "-q", "-am", "docs: guide on main")
	at := issueClock.Add(4 * time.Hour)

	out, errOut, code := runInAt(t, b, at, "stream", "sync", "S-0002")
	if code == 0 || !strings.Contains(out, "stopped on conflicts in 1 path:\n  docs/guide.md\n") {
		t.Fatalf("the first sync: %d %s %s", code, out, errOut)
	}
	_ = os.WriteFile(filepath.Join(b, "docs", "guide.md"), []byte("main's line\nbranch's line\n"), 0o644)
	gitIn(t, b, "add", "docs/guide.md")

	js, errOut, code := runInAt(t, b, at, "--json", "stream", "sync", "S-0002")
	if code != 0 {
		t.Fatalf("the sync of the resolved stop: %d %s %s", code, js, errOut)
	}
	var res struct {
		OK      bool     `json:"ok"`
		Resumed bool     `json:"resumed"`
		Merged  []string `json:"merged"`
	}
	if err := json.Unmarshal([]byte(js), &res); err != nil {
		t.Fatalf("%v: %s", err, js)
	}
	if !res.OK || !res.Resumed || strings.Join(res.Merged, ",") != "design/issues/I-0001-shared-friction.md" {
		t.Errorf("sync --json: %s", js)
	}
	if storygit.RebaseInProgress(execx.System{}, b) {
		t.Fatal("a rebase still waits")
	}
	if st := gitIn(t, b, "status", "--porcelain"); st != "" {
		t.Errorf("the worktree is not clean after the sync: %s", st)
	}
	if got := gitIn(t, b, "show", "HEAD:docs/guide.md"); got != "main's line\nbranch's line" {
		t.Errorf("docs/guide.md on the branch: %q", got)
	}
	is := issuesIn(t, b)["I-0001-shared-friction.md"]
	if is == nil || is.Count != 3 {
		t.Fatalf("the merged issue: %+v", is)
	}
	hasInstances(t, is, 0, 1, 2)
	summary := gitIn(t, b, "show", "HEAD:design/issues/summary.md")
	if !strings.Contains(summary, "[I-0001]") || strings.Contains(summary, strings.Repeat("<", 7)) {
		t.Errorf("the summary is not written from the merged issue:\n%s", summary)
	}

	// a plain sync now has nothing to continue
	out, errOut, code = runInAt(t, b, at, "stream", "sync", "S-0002")
	if code != 0 || !strings.Contains(out, "story/S-0002 is rebased onto main\n") || strings.Contains(out, "continued") {
		t.Errorf("the sync after: %d %s %s", code, out, errOut)
	}
}

// readOnlyGitDir makes root's .git read-only but for story's worktree
// registration, as a story's agent container mounts them (ADR-0246), and
// makes it writable again before the test's folders are removed. Root
// ignores file modes, so the test is skipped under root.
func readOnlyGitDir(t *testing.T, root, story string) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root ignores file modes, so the main checkout's .git cannot be made read-only")
	}
	common := filepath.Join(root, ".git")
	chmod := func(dirMode, fileMode os.FileMode, skip string) {
		err := filepath.WalkDir(common, func(p string, d os.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case p == skip:
				return filepath.SkipDir
			case d.Type()&os.ModeSymlink != 0:
				return nil
			case d.IsDir():
				return os.Chmod(p, dirMode)
			}
			return os.Chmod(p, fileMode)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// restore before TempDir's own cleanup, which runs after, removes it
	t.Cleanup(func() { chmod(0o755, 0o644, "") })
	chmod(0o555, 0o444, filepath.Join(common, "worktrees", story))
}

// I-0272: with the main checkout's .git read-only but for the story's
// registration, as in its agent container, the rebase stops on git's error
// with no path in conflict. flai stream sync names what git said, gives
// nothing to resolve, and names git symbolic-ref after the abort, since git
// cannot update the branch's ref there, rather than promising the abort puts
// the branch back; the branch stays at its head.
func testSyncOnAReadOnlyGitDirNamesGitsErrorAndTheWayBack(t *testing.T) {
	root := syncProject(t)
	wt := openSyncStory(t, root, 1, "docs")
	commitIn(t, wt, "docs/guide.md", "branch's line\n")
	// main moves on, so the rebase has a commit to write
	_ = os.WriteFile(filepath.Join(root, "README.md"), []byte("readme\n"), 0o644)
	gitIn(t, root, "add", "README.md")
	gitIn(t, root, "commit", "-q", "-m", "docs: readme")
	head := gitIn(t, wt, "rev-parse", "refs/heads/story/S-0001")
	readOnlyGitDir(t, root, "S-0001")

	out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001")
	if code == 0 {
		t.Fatalf("a sync whose rebase git stopped succeeded: %s", out)
	}
	for _, want := range []string{
		"story/S-0001 was not synced: the rebase onto main stopped with no path in conflict; git said: ",
		"\nTo continue: in .flai-cache/worktrees/S-0001 nothing conflicts, so there is nothing to resolve: once what git said is cleared, run flai stream sync S-0001 again\n",
		"\nTo abort: in .flai-cache/worktrees/S-0001, run git rebase --abort and then git symbolic-ref HEAD refs/heads/story/S-0001: git cannot update refs/heads/story/S-0001 there (",
		"), so the abort alone leaves HEAD detached; story/S-0001 stays at its head " + head[:12] + "\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	for _, said := range []string{out, errOut} {
		for _, not := range []string{"resolve them", "resolve each conflicting path", "back as it was before the sync"} {
			if strings.Contains(said, not) {
				t.Errorf("a stop with nothing in conflict says %q:\n%s", not, said)
			}
		}
	}
	if !strings.Contains(errOut, "stopped with no path in conflict; git said: ") || !strings.Contains(errOut, "; to abort: in .flai-cache/worktrees/S-0001, run git rebase --abort and then git symbolic-ref HEAD refs/heads/story/S-0001") {
		t.Errorf("error: %s", errOut)
	}
	if got := gitIn(t, root, "rev-parse", "refs/heads/story/S-0001"); got != head {
		t.Errorf("the branch moved from %s to %s", head, got)
	}
}

// I-0272: with the main checkout's .git read-only but for the story's
// registration and main not ahead, the rebase has nothing to do, but git
// cannot write the trial merge's objects: flai stream sync says the trial
// merge did not run to its end, and why, and names no pair as clean.
func testSyncOnAReadOnlyGitDirSaysTheTrialMergeDidNotRun(t *testing.T) {
	root := syncProject(t)
	one := openSyncStory(t, root, 1, "docs")
	two := openSyncStory(t, root, 2, "docs/guide.md")
	commitIn(t, one, "docs/guide.md", "one's line\n")
	commitIn(t, two, "docs/guide.md", "two's line\n")
	readOnlyGitDir(t, root, "S-0001")

	out, errOut, code := runIn(t, one, "stream", "sync", "S-0001")
	if code != 0 {
		t.Fatalf("sync: %d %s %s", code, out, errOut)
	}
	if strings.Contains(out, "no trial merge with the other open story branches: git ") {
		t.Skip(out)
	}
	for _, want := range []string{
		"story/S-0001 is rebased onto main\n",
		"the trial merge with the other open story branches did not run to its end: git could not trial-merge story/S-0001 with story/S-0002: ",
		"; a conflict with a branch it did not merge goes unfound until a sync runs it\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("sync output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "merges cleanly") || strings.Contains(out, "conflicts with") {
		t.Errorf("a trial merge that did not run names no pair:\n%s", out)
	}
	out, errOut, code = runIn(t, one, "stream", "sync", "S-0001", "--json")
	var got struct {
		OK               bool   `json:"ok"`
		TrialMergeFailed string `json:"trial_merge_failed"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil || !got.OK || !strings.HasPrefix(got.TrialMergeFailed, "git could not trial-merge story/S-0001 with story/S-0002: ") {
		t.Errorf("--json does not say the trial merge did not run: %d %s %s", code, out, errOut)
	}
}

// I-0272: the report says why the trial merge did not run to its end, after
// the pairs it merged before.
func TestPrintSyncChecksSaysTheTrialMergeDidNotRunToItsEnd(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	printSyncChecks(&out, &workitem.Item{ID: "S-0001"}, storygit.SyncResult{
		TrialMergeFailed: "git could not trial-merge story/S-0001 with story/S-0003: fatal: unable to create temporary file: Read-only file system",
		Branches:         []storygit.BranchCheck{{Story: "S-0002", Status: "in-progress", Branch: "story/S-0002", Clean: true}},
	})
	want := "the trial merge with the other open story branches did not run to its end: git could not trial-merge story/S-0001 with story/S-0003: fatal: unable to create temporary file: Read-only file system; a conflict with a branch it did not merge goes unfound until a sync runs it\n" +
		"story/S-0001 merges cleanly with story/S-0002 (in progress)\n"
	if out.String() != want {
		t.Errorf("report:\n%s\nwant:\n%s", out.String(), want)
	}
}

// ADR-0354: the report names each sub-project install the sync ran in the
// worktree, after the lint fix, and for a failed one the command to run by
// hand and where, as flai accept's lines do.
func TestPrintSyncChecksNamesEachInstall(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	printSyncChecks(&out, &workitem.Item{ID: "S-0001"}, storygit.SyncResult{
		Fixed: []string{"docs/a.md"},
		Installs: []storygit.InstallRun{
			{Project: "web", Command: []string{"pnpm", "install", "--frozen-lockfile"}, OK: true, Folder: "/wt/web", Exit: 0},
			{Project: "api", Command: []string{"go", "mod", "download"}, Error: "exit status 1", Folder: "/wt/svc/api", Exit: 1, Output: "boom"},
		},
	})
	want := "fixed the lint of 1 file and committed it: docs/a.md\n" +
		"installed web: pnpm install --frozen-lockfile\n" +
		"install for api failed: exit status 1; run go mod download in /wt/svc/api\n"
	if out.String() != want {
		t.Errorf("report:\n%s\nwant:\n%s", out.String(), want)
	}
}

// I-0074: two stories that each record an issue both rewrite
// design/issues/summary.md, its updated line and its rows, so the rebase
// onto main after one is accepted stopped on it. The file is generated from
// the issue files, so the sync writes it again at each such stop and goes on
// (ADR-0098).
func testSyncRegeneratesTheIssueSummaryWhenTheRebaseStopsOnItAlone(t *testing.T) {
	_, b := issueStories(t, nil)
	// a second commit that rewrites the summary stops the rebase again
	recordIssueIn(t, b, issueClock.Add(3*time.Hour), "B's second issue", nil)

	out, errOut, code := runInAt(t, b, issueClock.Add(4*time.Hour), "stream", "sync", "S-0002")
	if code != 0 {
		t.Fatalf("sync stopped on the generated summary: %d %s %s", code, out, errOut)
	}
	if !strings.Contains(out, "story/S-0002 is rebased onto main") {
		t.Errorf("sync output:\n%s", out)
	}
	if storygit.RebaseInProgress(execx.System{}, b) {
		t.Fatal("the rebase is left in progress")
	}
	if st := gitIn(t, b, "status", "--porcelain"); st != "" {
		t.Errorf("the worktree is not clean after the sync: %s", st)
	}
	if got := gitIn(t, b, "log", "--format=%s", "main..HEAD"); got != "chore: record B's second issue\nchore: record B's issue" {
		t.Errorf("story/S-0002's commits on main:\n%s", got)
	}
	summary := gitIn(t, b, "show", "HEAD:design/issues/summary.md")
	for _, want := range []string{"[I-0001]", "A's issue", "[I-0002]", "B's issue", "[I-0003]", "B's second issue", "updated: 2026-09-16T01:00:00Z"} {
		if !strings.Contains(summary, want) {
			t.Errorf("the summary lacks %q:\n%s", want, summary)
		}
	}
	if strings.Contains(summary, strings.Repeat("<", 7)) || strings.Contains(summary, strings.Repeat(">", 7)) {
		t.Errorf("the summary carries conflict markers:\n%s", summary)
	}
}

// The acceptance syncs through the same rebase, so the second story whose
// branch records an issue is accepted without stopping on the summary.
func testAcceptRegeneratesTheIssueSummaryWhenTheRebaseStopsOnItAlone(t *testing.T) {
	root, b := issueStories(t, nil)
	issueStoryInReview(t, root, "S-0002", "T-0001")

	if _, errOut, code := runInAt(t, root, issueClock.Add(4*time.Hour), "accept", "S-0002"); code != 0 {
		t.Fatalf("acceptance stopped on the generated summary: %d %s", code, errOut)
	}
	if _, err := os.Stat(b); err == nil {
		t.Error("an accepted story's worktree is removed")
	}
	summary := gitIn(t, root, "show", "main:design/issues/summary.md")
	for _, want := range []string{"[I-0001]", "[I-0002]"} {
		if !strings.Contains(summary, want) {
			t.Errorf("main's summary lacks %s:\n%s", want, summary)
		}
	}
	if strings.Contains(summary, strings.Repeat("<", 7)) {
		t.Errorf("main's summary carries conflict markers:\n%s", summary)
	}
}

// I-0089: a story's branch records an issue while issues are recorded and
// closed on main itself, not through another story's acceptance, so both
// sides rewrite design/issues/summary.md and the story's sync stopped on it.
// The sync and the acceptance regenerate it from the issue files (ADR-0098).
func testSyncAndAcceptRegenerateTheIssueSummaryChangedOnMainItself(t *testing.T) {
	root := syncProject(t)
	onMain := func(at time.Time, msg string, args ...string) {
		t.Helper()
		if _, errOut, code := runInAt(t, root, at, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
		gitIn(t, root, "add", "design")
		gitIn(t, root, "commit", "-q", "-m", msg)
	}
	onMain(issueClock, "docs: record main's old issue", "issue", "new", "Main's old issue", "--class", "efficiency")
	b := openSyncStory(t, root, 1, "design,docs")
	recordIssueIn(t, b, issueClock.Add(time.Hour), "The story's issue", nil)
	onMain(issueClock.Add(2*time.Hour), "docs: record main's new issue", "issue", "new", "Main's new issue", "--class", "efficiency")
	onMain(issueClock.Add(3*time.Hour), "docs: close main's old issue", "issue", "close", "I-0001", "--reason", "fixed on main")

	out, errOut, code := runInAt(t, b, issueClock.Add(4*time.Hour), "stream", "sync", "S-0001")
	if code != 0 {
		t.Fatalf("sync stopped on the generated summary: %d %s %s", code, out, errOut)
	}
	if storygit.RebaseInProgress(execx.System{}, b) {
		t.Fatal("the rebase is left in progress")
	}
	if st := gitIn(t, b, "status", "--porcelain"); st != "" {
		t.Errorf("the worktree is not clean after the sync: %s", st)
	}
	open := []string{"[I-0002]", "The story's issue", "[I-0003]", "Main's new issue"}
	summary := gitIn(t, b, "show", "HEAD:design/issues/summary.md")
	for _, want := range open {
		if !strings.Contains(summary, want) {
			t.Errorf("the story's summary lacks %q:\n%s", want, summary)
		}
	}
	if strings.Contains(summary, "Main's old issue") {
		t.Errorf("the story's summary lists the issue closed on main:\n%s", summary)
	}
	if strings.Contains(summary, strings.Repeat("<", 7)) || strings.Contains(summary, strings.Repeat(">", 7)) {
		t.Errorf("the story's summary carries conflict markers:\n%s", summary)
	}

	issueStoryInReview(t, root, "S-0001", "T-0001")
	if _, errOut, code := runInAt(t, root, issueClock.Add(5*time.Hour), "accept", "S-0001"); code != 0 {
		t.Fatalf("acceptance stopped on the generated summary: %d %s", code, errOut)
	}
	summary = gitIn(t, root, "show", "main:design/issues/summary.md")
	for _, want := range open {
		if !strings.Contains(summary, want) {
			t.Errorf("main's summary lacks %q:\n%s", want, summary)
		}
	}
	if strings.Contains(summary, "Main's old issue") || strings.Contains(summary, strings.Repeat("<", 7)) {
		t.Errorf("main's summary lists the closed issue or carries conflict markers:\n%s", summary)
	}
}

// When another path conflicts as well, the summary's rows may depend on it,
// so the sync stops as before and names every path, the summary included.
func testSyncStopsWhenTheIssueSummaryIsNotTheOnlyConflict(t *testing.T) {
	_, b := issueStories(t, map[string][2]string{"docs/guide.md": {"A's line\n", "B's line\n"}})

	out, errOut, code := runInAt(t, b, issueClock.Add(4*time.Hour), "stream", "sync", "S-0002")
	if code == 0 {
		t.Fatalf("a sync with another conflict succeeded: %s", out)
	}
	for _, want := range []string{"stopped on conflicts in 2 paths:\n", "\n  design/issues/summary.md\n", "\n  docs/guide.md\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("the stop lacks %q:\n%s", want, out)
		}
	}
	if !strings.Contains(errOut, "stopped on conflicts in design/issues/summary.md, docs/guide.md") {
		t.Errorf("error: %s", errOut)
	}
	if !storygit.RebaseInProgress(execx.System{}, b) {
		t.Fatal("the rebase is not left in progress for the agent")
	}
	if got, _ := os.ReadFile(filepath.Join(b, "design", "issues", "summary.md")); !strings.Contains(string(got), strings.Repeat("<", 7)) {
		t.Errorf("the summary was rewritten though another path conflicts:\n%s", got)
	}
}

// trialSync syncs S-0002 from its worktree wt and returns the sync's text
// output, its --json branches, the conflict threads open on the project at
// root, and its conversations.
func trialSync(t *testing.T, root, wt string) (string, []storygit.BranchCheck, []*threads.Thread, []*messages.Conversation) {
	t.Helper()
	out, errOut, code := runInAt(t, wt, issueClock.Add(4*time.Hour), "stream", "sync", "S-0002")
	if code != 0 {
		t.Fatalf("sync: %d %s %s", code, out, errOut)
	}
	js, errOut, code := runInAt(t, wt, issueClock.Add(5*time.Hour), "--json", "stream", "sync", "S-0002")
	if code != 0 {
		t.Fatalf("sync --json: %d %s %s", code, js, errOut)
	}
	var res struct {
		Branches []storygit.BranchCheck `json:"branches"`
	}
	if err := json.Unmarshal([]byte(js), &res); err != nil {
		t.Fatalf("%v: %s", err, js)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	all, err := threads.List(repo)
	if err != nil {
		t.Fatal(err)
	}
	var open []*threads.Thread
	for _, th := range all {
		if th.Open() && storygit.IsConflictTitle(th.Title) {
			open = append(open, th)
		}
	}
	convs, err := messages.List(repo)
	if err != nil {
		t.Fatal(err)
	}
	return out, res.Branches, open, convs
}

// I-0074: two open stories that each record an issue conflict in
// design/issues/summary.md alone, which the trial merge reported, telling
// the pair. The file is generated, so the pair is clean (ADR-0098).
func testSyncTrialMergeLeavesOutTheIssueSummary(t *testing.T) {
	root, b := openIssueStories(t, nil)
	// git itself reports the pair as conflicting in the summary
	if raw, err := storygit.TrialMerge(execx.System{}, root, "story/S-0002", "story/S-0001"); err != nil || strings.Join(raw, ",") != "design/issues/summary.md" {
		t.Fatalf("git's trial merge: %v %q", err, raw)
	}

	out, branches, _, convs := trialSync(t, root, b)
	if !strings.Contains(out, "story/S-0002 merges cleanly with story/S-0001 (in progress)\n") || strings.Contains(out, "conflicts with") {
		t.Errorf("sync output:\n%s", out)
	}
	if len(branches) != 1 || branches[0].Story != "S-0001" || !branches[0].Clean || branches[0].Conflicts == nil || len(branches[0].Conflicts) != 0 || branches[0].Conversation != "" {
		t.Errorf("branches: %+v", branches)
	}
	if len(convs) != 0 {
		t.Errorf("the pair was told of a conflict: %+v", convs)
	}
}

// When the pair conflicts in another file as well, the trial merge reports
// that file alone, in the sync's output and in the pair's conversation.
func testSyncTrialMergeReportsOtherConflictsWithoutTheIssueSummary(t *testing.T) {
	root, b := openIssueStories(t, map[string][2]string{"docs/guide.md": {"A's line\n", "B's line\n"}})

	out, branches, _, convs := trialSync(t, root, b)
	if !strings.Contains(out, "story/S-0002 conflicts with story/S-0001 (in progress) in docs/guide.md; see MS-0001\n") {
		t.Errorf("sync output:\n%s", out)
	}
	if len(branches) != 1 || branches[0].Clean || strings.Join(branches[0].Conflicts, ",") != "docs/guide.md" || branches[0].Conversation != "MS-0001" {
		t.Errorf("branches: %+v", branches)
	}
	if len(convs) != 1 || strings.Join(convs[0].About, ",") != "docs/guide.md" {
		t.Fatalf("conversations: %+v", convs)
	}
	for _, e := range convs[0].Entries() {
		if !strings.Contains(e.Text, "- `docs/guide.md`\n") || strings.Contains(e.Text, "summary.md") {
			t.Errorf("conflict message: %s", e.Text)
		}
	}
}

// adrIndexPath is the ADR index of the fixture projects, which flai adr new
// adds a row to.
const adrIndexPath = "design/adrs/README.md"

// adrIndex is an ADR index whose table holds rows.
func adrIndex(rows ...string) string {
	return "# Architecture Decision Records\n\nOne decision per file.\n\n| ADR | Title | Status |\n|-----|-------|--------|\n" + strings.Join(rows, "\n") + "\n"
}

// adrRow is the index row of ADR n with status.
func adrRow(n int, status string) string {
	return fmt.Sprintf("| [%04d](%04d-decision-%d.md) | Decision %d | %s |", n, n, n, n, status)
}

// adrDecision writes ADR n, accepted, whose row adrRow(n, "accepted") is,
// in the checkout at dir.
func adrDecision(t *testing.T, dir string, n int) {
	t.Helper()
	text := fmt.Sprintf("---\nid: ADR-%04d\ntitle: Decision %d\nstatus: accepted\ndate: 2026-10-31\nsupersedes: []\nsuperseded_by: []\n---\n\n# ADR-%04d Decision %d\n\n## Decision\n\nWe decide.\n", n, n, n, n)
	if err := os.WriteFile(filepath.Join(dir, "design", "adrs", fmt.Sprintf("%04d-decision-%d.md", n, n)), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// adrStories commits ADRs 0001 and 0002 and their index on main, then makes
// S-0001 and S-0002 in progress, whose branches each commit the ADRs
// numbered in their adds and the index with their rows, a and b. It returns
// the main checkout and S-0002's worktree.
func adrStories(t *testing.T, a, b []string, aAdds, bAdds []int) (root, wt string) {
	t.Helper()
	root = syncProject(t)
	if err := os.MkdirAll(filepath.Join(root, "design", "adrs"), 0o755); err != nil {
		t.Fatal(err)
	}
	adrDecision(t, root, 1)
	adrDecision(t, root, 2)
	if err := os.WriteFile(filepath.Join(root, adrIndexPath), []byte(adrIndex(adrRow(1, "accepted"), adrRow(2, "accepted"))), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "add", "design/adrs")
	gitIn(t, root, "commit", "-q", "-m", "docs: ADR index")
	wa := openSyncStory(t, root, 1, "design,docs")
	wt = openSyncStory(t, root, 2, "design,docs")
	for _, n := range aAdds {
		adrDecision(t, wa, n)
	}
	for _, n := range bAdds {
		adrDecision(t, wt, n)
	}
	commitIn(t, wa, adrIndexPath, adrIndex(a...))
	commitIn(t, wt, adrIndexPath, adrIndex(b...))
	return root, wt
}

// I-0099: two open stories that each add an ADR append a row to the index
// where the other does, which git's trial merge reports. The index is
// generated, written again by a rebase that stops on it, so the pair is
// clean and not told (ADR-0157, ADR-0228).
func testSyncTrialMergeLeavesOutTheADRIndex(t *testing.T) {
	root, b := adrStories(t,
		[]string{adrRow(1, "accepted"), adrRow(2, "accepted"), adrRow(3, "accepted")},
		[]string{adrRow(1, "accepted"), adrRow(2, "accepted"), adrRow(4, "accepted")}, []int{3}, []int{4})
	// git itself reports the pair as conflicting in the index
	if raw, err := storygit.TrialMerge(execx.System{}, root, "story/S-0002", "story/S-0001"); err != nil || strings.Join(raw, ",") != adrIndexPath {
		t.Fatalf("git's trial merge: %v %q", err, raw)
	}

	out, branches, _, convs := trialSync(t, root, b)
	if !strings.Contains(out, "story/S-0002 merges cleanly with story/S-0001 (in progress)\n") || strings.Contains(out, "conflicts with") {
		t.Errorf("sync output:\n%s", out)
	}
	if len(branches) != 1 || !branches[0].Clean || len(branches[0].Conflicts) != 0 || branches[0].Conversation != "" {
		t.Errorf("branches: %+v", branches)
	}
	if len(convs) != 0 {
		t.Errorf("the pair was told of a conflict: %+v", convs)
	}
}

// I-0099, as S-0306 met it, and S-0550: once one story's ADR is on main, the
// other's sync stops on the index. It writes the index again from the
// rebased tree's ADR files, both sides' among them, merging nothing, and
// goes on with no person's help (ADR-0228).
func testSyncWritesTheADRIndexBothSidesAddedAnADRToFromTheirFiles(t *testing.T) {
	root, b := adrStories(t,
		[]string{adrRow(1, "accepted"), adrRow(2, "accepted"), adrRow(4, "accepted")},
		[]string{adrRow(1, "accepted"), adrRow(2, "accepted"), adrRow(3, "accepted")}, []int{4}, []int{3})
	gitIn(t, root, "merge", "-q", "--no-edit", "story/S-0001")
	if raw, err := storygit.TrialMerge(execx.System{}, root, "main", "story/S-0002"); err != nil || strings.Join(raw, ",") != adrIndexPath {
		t.Fatalf("git's merge onto main: %v %q", err, raw)
	}

	res := syncIssuesJSON(t, b)
	if len(res.Merged) != 0 {
		t.Errorf("merged %v; the index is written again, not merged", res.Merged)
	}
	want := adrIndex(adrRow(1, "accepted"), adrRow(2, "accepted"), adrRow(3, "accepted"), adrRow(4, "accepted"))
	if got, _ := os.ReadFile(filepath.Join(b, adrIndexPath)); string(got) != want {
		t.Errorf("the index in the worktree:\n%s\nwant:\n%s", got, want)
	}
	if got := gitIn(t, b, "show", "HEAD:"+adrIndexPath); got+"\n" != want {
		t.Errorf("the index committed on the branch:\n%s", got)
	}
	if got := gitIn(t, b, "log", "--format=%s", "main..HEAD"); got != "change "+adrIndexPath {
		t.Errorf("story/S-0002's commits on main:\n%s", got)
	}
}

// A row both sides changed by hand, differently, no longer stops the sync:
// the index is written from the ADR files, which neither side changed, and
// both hand edits go (ADR-0228).
func testSyncWritesARowOfTheADRIndexBothSidesChangedFromItsFile(t *testing.T) {
	root, b := adrStories(t,
		[]string{adrRow(1, "accepted"), adrRow(2, "accepted, superseded in part by 0003")},
		[]string{adrRow(1, "accepted"), adrRow(2, "rejected")}, nil, nil)
	gitIn(t, root, "merge", "-q", "--no-edit", "story/S-0001")

	res := syncIssuesJSON(t, b)
	if len(res.Merged) != 0 {
		t.Errorf("merged %v", res.Merged)
	}
	if got, want := gitIn(t, b, "show", "HEAD:"+adrIndexPath)+"\n", adrIndex(adrRow(1, "accepted"), adrRow(2, "accepted")); got != want {
		t.Errorf("the index committed on the branch:\n%s\nwant:\n%s", got, want)
	}
}

// staleStories makes S-0001, whose branch changes docs/guide.md and then
// falls behind main, which changes it too, and S-0002, opened after main's
// change, whose branch changes design/note.md (I-0064). Each story then
// commits its side of files. It returns the main checkout and S-0002's
// worktree.
func staleStories(t *testing.T, files map[string][2]string) (root, a string) {
	t.Helper()
	root = syncProject(t)
	b := openSyncStory(t, root, 1, "docs")
	commitIn(t, b, "docs/guide.md", "stale branch's line\n")
	_ = os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("main's line\n"), 0o644)
	gitIn(t, root, "add", "docs/guide.md")
	gitIn(t, root, "commit", "-q", "-m", "docs: main's guide")
	a = openSyncStory(t, root, 2, "design,docs")
	commitIn(t, a, "design/note.md", "fresh branch's note\n")
	for p, c := range files {
		commitIn(t, b, p, c[0])
		commitIn(t, a, p, c[1])
	}
	return root, a
}

// I-0064: a stale branch's change to a path main has changed since conflicts
// with main, not with a fresh branch that carries main's change and leaves
// the path alone. The trial merge stopped on it and blamed the fresh story's
// sync; a pair's conflicts are the paths both changed, so the pair is clean.
func testSyncTrialMergeLeavesOutWhatMainBrought(t *testing.T) {
	root, a := staleStories(t, nil)
	// git itself reports the pair as conflicting in main's change
	if raw, err := storygit.TrialMerge(execx.System{}, root, "story/S-0002", "story/S-0001"); err != nil || strings.Join(raw, ",") != "docs/guide.md" {
		t.Fatalf("git's trial merge: %v %q", err, raw)
	}

	out, branches, _, convs := trialSync(t, root, a)
	if !strings.Contains(out, "story/S-0002 merges cleanly with story/S-0001 (in progress)\n") || strings.Contains(out, "conflicts with") {
		t.Errorf("sync output:\n%s", out)
	}
	if len(branches) != 1 || branches[0].Story != "S-0001" || !branches[0].Clean || branches[0].Conflicts == nil || len(branches[0].Conflicts) != 0 || branches[0].Conversation != "" {
		t.Errorf("branches: %+v", branches)
	}
	if len(convs) != 0 {
		t.Errorf("the pair was told of a conflict: %+v", convs)
	}
}

// A path both branches change still conflicts beside one main brought, and
// is the only one the sync and the pair's conversation name.
func testSyncTrialMergeReportsWhatBothChangedBesideWhatMainBrought(t *testing.T) {
	root, a := staleStories(t, map[string][2]string{"docs/more.md": {"stale branch's more\n", "fresh branch's more\n"}})
	if raw, err := storygit.TrialMerge(execx.System{}, root, "story/S-0002", "story/S-0001"); err != nil || strings.Join(raw, ",") != "docs/guide.md,docs/more.md" {
		t.Fatalf("git's trial merge: %v %q", err, raw)
	}

	out, branches, _, convs := trialSync(t, root, a)
	if !strings.Contains(out, "story/S-0002 conflicts with story/S-0001 (in progress) in docs/more.md; see MS-0001\n") {
		t.Errorf("sync output:\n%s", out)
	}
	if len(branches) != 1 || branches[0].Clean || strings.Join(branches[0].Conflicts, ",") != "docs/more.md" || branches[0].Conversation != "MS-0001" {
		t.Errorf("branches: %+v", branches)
	}
	if len(convs) != 1 {
		t.Fatalf("conversations: %+v", convs)
	}
	for _, e := range convs[0].Entries() {
		if !strings.Contains(e.Text, "- `docs/more.md`\n") || strings.Contains(e.Text, "guide.md") {
			t.Errorf("conflict message: %s", e.Text)
		}
	}
}

// A pair's thread that named only what main brought, as a sync before the
// fix wrote it, is resolved at the next sync, which finds the pair clean and
// names the thread; it opens no conversation.
func testSyncResolvesAThreadOnWhatMainBrought(t *testing.T) {
	root, a := staleStories(t, nil)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	th, err := threads.New(repo, threads.NewOptions{Title: storygit.ConflictTitle("S-0002", "S-0001"), On: "S-0002", Author: storygit.ConflictAuthor,
		Text: storygit.ConflictText("S-0002", "S-0001", []string{"docs/guide.md"}), Now: issueClock.Add(3 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	out, _, open, convs := trialSync(t, root, a)
	if want := "story/S-0002 merges cleanly with story/S-0001 (in progress); resolved " + th.ID + "\n"; !strings.Contains(out, want) {
		t.Errorf("sync output lacks %q:\n%s", want, out)
	}
	if len(open) != 0 || len(convs) != 0 {
		t.Errorf("conflict threads left open: %+v, conversations: %+v", open, convs)
	}
	th, err = threads.Get(repo, th.ID)
	if err != nil {
		t.Fatal(err)
	}
	if e := th.Entries(); th.Open() || !strings.Contains(e[len(e)-1].Text, "story/S-0001 and story/S-0002 merge cleanly at the sync of S-0002") {
		t.Errorf("not resolved: %+v", e)
	}
}

// The generated files are one list, the issue summary and the ADR index,
// named as git names them (ADR-0098, ADR-0228).
func TestGeneratedPathsAreTheIssueSummaryAndTheADRIndex(t *testing.T) {
	repo, err := workitem.Open(tempProject(t))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range issues.Generated(repo, "S-0001", time.Now) {
		got = append(got, f.Path)
	}
	if strings.Join(got, ",") != "design/issues/summary.md,design/adrs/README.md" {
		t.Errorf("generated paths: %q", got)
	}
}

// issueClock is when main's summary is generated; the stories record their
// issues an hour and two after it.
var issueClock = time.Date(2026, 9, 15, 21, 0, 0, 0, time.UTC)

// issueStories makes the two stories of openIssueStories and merges S-0001
// into main as its acceptance would (I-0074). It returns the main checkout
// and S-0002's worktree.
func issueStories(t *testing.T, files map[string][2]string) (root, b string) {
	t.Helper()
	root, b = openIssueStories(t, files)
	gitIn(t, root, "merge", "-q", "--no-edit", "story/S-0001")
	return root, b
}

// openIssueStories makes S-0001 and S-0002 in progress, each of whose
// branches records an issue at its own time, and so rewrites
// design/issues/summary.md's updated line and rows where the other does.
// Each story commits its side of files with its issue. It returns the main
// checkout and S-0002's worktree.
func openIssueStories(t *testing.T, files map[string][2]string) (root, b string) {
	t.Helper()
	root = syncProject(t)
	if _, errOut, code := runInAt(t, root, issueClock, "issue", "summary"); code != 0 {
		t.Fatal(errOut)
	}
	gitIn(t, root, "add", "design")
	gitIn(t, root, "commit", "-q", "-m", "docs: issue summary")
	a := openSyncStory(t, root, 1, "design,docs")
	b = openSyncStory(t, root, 2, "design,docs")
	side := func(i int) map[string]string {
		m := map[string]string{}
		for p, c := range files {
			m[p] = c[i]
		}
		return m
	}
	recordIssueIn(t, a, issueClock.Add(time.Hour), "A's issue", side(0))
	recordIssueIn(t, b, issueClock.Add(2*time.Hour), "B's issue", side(1))
	return root, b
}

// recordIssueIn records an issue with flai issue new in the worktree wt at
// at, writes files there, and commits them all.
func recordIssueIn(t *testing.T, wt string, at time.Time, title string, files map[string]string) {
	t.Helper()
	if _, errOut, code := runInAt(t, wt, at, "issue", "new", title, "--class", "efficiency"); code != 0 {
		t.Fatal(errOut)
	}
	for p, c := range files {
		if err := os.WriteFile(filepath.Join(wt, p), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "chore: record "+title)
}

// issueStoryInReview ticks the story's criterion, does a task for it, and
// moves it to review, for flai accept.
func issueStoryInReview(t *testing.T, root, id, task string) {
	t.Helper()
	matches, _ := filepath.Glob(filepath.Join(root, "wip/kanban/stories", id+"-*.md"))
	if len(matches) != 1 {
		t.Fatalf("story file for %s: %v", id, matches)
	}
	s, _ := os.ReadFile(matches[0])
	_ = os.WriteFile(matches[0], []byte(strings.Replace(string(s), "- [ ] done\n", "- [x] done\n", 1)), 0o644)
	for _, args := range [][]string{
		{"task", "new", "Do it", "--story", id},
		{"move", task, "ready"}, {"move", task, "in-progress"}, {"move", task, "done"},
	} {
		if _, errOut, code := runIn(t, root, args...); code != 0 {
			t.Fatalf("flai %v: %s", args, errOut)
		}
	}
	// The story reached review before main moved on, as a story in review
	// does while other stories are accepted: flai move would now refuse it
	// by the rebased rule (S-1027), which these tests do not exercise.
	backToReviewBehindMain(t, root, id)
}

// issueSync is what flai stream sync --json says of the issue files its
// rebase merged and the issues it folded (ADR-0126).
type issueSync struct {
	OK     bool              `json:"ok"`
	Merged []string          `json:"merged"`
	Folded []storygit.Folded `json:"folded"`
}

// syncIssuesJSON syncs S-0002 from its worktree wt with --json, at issueClock
// and four hours, and returns what it says.
func syncIssuesJSON(t *testing.T, wt string) issueSync {
	t.Helper()
	js, errOut, code := runInAt(t, wt, issueClock.Add(4*time.Hour), "--json", "stream", "sync", "S-0002")
	if code != 0 {
		t.Fatalf("sync stopped: %d %s %s", code, js, errOut)
	}
	var res issueSync
	if err := json.Unmarshal([]byte(js), &res); err != nil {
		t.Fatalf("%v: %s", err, js)
	}
	if !res.OK || res.Merged == nil || res.Folded == nil {
		t.Errorf("sync --json: %s", js)
	}
	if storygit.RebaseInProgress(execx.System{}, wt) {
		t.Fatal("the rebase is left in progress")
	}
	if st := gitIn(t, wt, "status", "--porcelain"); st != "" {
		t.Errorf("the worktree is not clean after the sync: %s", st)
	}
	return res
}

// issuesIn reads the issue files in the checkout dir, by base name.
func issuesIn(t *testing.T, dir string) map[string]*issues.Issue {
	t.Helper()
	matches, _ := filepath.Glob(filepath.Join(dir, "design", "issues", "I-*.md"))
	out := map[string]*issues.Issue{}
	for _, m := range matches {
		is, err := issues.Read(m)
		if err != nil {
			t.Fatal(err)
		}
		out[filepath.Base(m)] = is
	}
	return out
}

// hasInstances fails t unless the issue holds an instance at each of the
// hours after issueClock, and no conflict markers.
func hasInstances(t *testing.T, is *issues.Issue, hours ...int) {
	t.Helper()
	for _, h := range hours {
		if heading := "### " + issueClock.Add(time.Duration(h)*time.Hour).Format(workitem.TimeFormat); !strings.Contains(is.Body, heading) {
			t.Errorf("%s lacks the instance %q:\n%s", is.ID, heading, is.Body)
		}
	}
	if strings.Contains(is.Body, strings.Repeat("<", 7)) || strings.Contains(is.Body, strings.Repeat(">", 7)) {
		t.Errorf("%s carries conflict markers:\n%s", is.ID, is.Body)
	}
}

// I-0112, as S-0275 and S-0265 met it: two branches open an issue under one
// title, each its own number. Once the first is on main, the second's sync
// folds its issue into main's, so that one issue of the title holds both
// occurrences, and commits the fold on the branch (ADR-0126).
func testSyncFoldsTheBranchsIssueIntoMainsOfTheSameTitle(t *testing.T) {
	root := syncProject(t)
	if _, errOut, code := runInAt(t, root, issueClock, "issue", "summary"); code != 0 {
		t.Fatal(errOut)
	}
	gitIn(t, root, "add", "design")
	gitIn(t, root, "commit", "-q", "-m", "docs: issue summary")
	a := openSyncStory(t, root, 1, "design,docs")
	b := openSyncStory(t, root, 2, "design,docs")
	recordIssueIn(t, a, issueClock.Add(time.Hour), "The same friction", nil)
	recordIssueIn(t, b, issueClock.Add(2*time.Hour), "The same friction", nil)
	if got := issuesIn(t, b); got["I-0002-the-same-friction.md"] == nil {
		t.Fatalf("the second branch's issue is not I-0002: %v", got)
	}
	gitIn(t, root, "merge", "-q", "--no-edit", "story/S-0001")

	res := syncIssuesJSON(t, b)
	if len(res.Folded) != 1 || res.Folded[0] != (storygit.Folded{From: "I-0002", Into: "I-0001"}) {
		t.Errorf("folded: %+v", res.Folded)
	}
	got := issuesIn(t, b)
	if len(got) != 1 {
		t.Fatalf("the branch holds %d issue files, want 1: %v", len(got), got)
	}
	is := got["I-0001-the-same-friction.md"]
	if is == nil || is.Status != "open" || is.Count != 2 {
		t.Fatalf("main's issue after the fold: %+v", is)
	}
	hasInstances(t, is, 1, 2)
	if subject := gitIn(t, b, "log", "-1", "--format=%s"); subject != "docs: [S-0002] fold I-0002 into I-0001" {
		t.Errorf("the fold's commit: %q", subject)
	}
	if tracked := gitIn(t, b, "ls-files", "design/issues"); strings.Contains(tracked, "I-0002") {
		t.Errorf("the folded issue is still committed:\n%s", tracked)
	}
	summary := gitIn(t, b, "show", "HEAD:design/issues/summary.md")
	if !strings.Contains(summary, "[I-0001]") || strings.Contains(summary, "I-0002") {
		t.Errorf("the summary is not written after the fold:\n%s", summary)
	}
}

// bumpStories records an issue on main, then makes S-0001 and S-0002 in
// progress, each of whose branches bumps it at its own time, an hour and two
// after it was recorded. It returns the main checkout and S-0002's worktree.
func bumpStories(t *testing.T) (root, b string) {
	t.Helper()
	root = syncProject(t)
	if _, errOut, code := runInAt(t, root, issueClock, "issue", "new", "Shared friction", "--class", "efficiency"); code != 0 {
		t.Fatal(errOut)
	}
	gitIn(t, root, "add", "design")
	gitIn(t, root, "commit", "-q", "-m", "docs: record shared friction")
	a := openSyncStory(t, root, 1, "design,docs")
	b = openSyncStory(t, root, 2, "design,docs")
	for i, wt := range []string{a, b} {
		id := fmt.Sprintf("S-%04d", i+1)
		if _, errOut, code := runInAt(t, wt, issueClock.Add(time.Duration(i+1)*time.Hour), "issue", "bump", "I-0001", "--story", id, "--note", "Again in "+id+"."); code != 0 {
			t.Fatal(errOut)
		}
		gitIn(t, wt, "add", "-A")
		gitIn(t, wt, "commit", "-q", "-m", "chore: bump I-0001 in "+id)
	}
	return root, b
}

// I-0112, as S-0318 and S-0316 met it: two branches bump one issue. Once the
// first is on main, the second's sync stopped on the issue file and the
// summary; it now merges the issue by its instances, keeping both and adding
// up the count, writes the summary again, and goes on (ADR-0126).
func testSyncMergesAnIssueBothSidesBumped(t *testing.T) {
	root, b := bumpStories(t)
	gitIn(t, root, "merge", "-q", "--no-edit", "story/S-0001")

	res := syncIssuesJSON(t, b)
	if strings.Join(res.Merged, ",") != "design/issues/I-0001-shared-friction.md" || len(res.Folded) != 0 {
		t.Errorf("merged %v, folded %+v", res.Merged, res.Folded)
	}
	is := issuesIn(t, b)["I-0001-shared-friction.md"]
	if is == nil || is.Count != 3 {
		t.Fatalf("the merged issue: %+v", is)
	}
	hasInstances(t, is, 0, 1, 2)
	if got := gitIn(t, b, "log", "--format=%s", "main..HEAD"); got != "chore: bump I-0001 in S-0002" {
		t.Errorf("story/S-0002's commits on main:\n%s", got)
	}
	summary := gitIn(t, b, "show", "HEAD:design/issues/summary.md")
	if !strings.Contains(summary, "[I-0001]") || strings.Contains(summary, strings.Repeat("<", 7)) {
		t.Errorf("the summary is not written from the merged issue:\n%s", summary)
	}
}

// I-0433, as S-0859 met it closing I-0425: main names the story made from an
// open issue in the issue's Remediation section, as flai issue story does
// (LinkStory), and the story's branch closes the issue, which adds its Closed
// line under the same heading. The sync stopped on the issue file; it now
// merges it, keeping main's remediates line and then the branch's close, the
// branch's status, and the later updated, writes the summary again, and goes
// on.
func testSyncMergesTheBranchsCloseWithTheRemediatesLineMainWrote(t *testing.T) {
	at := func(h int) time.Time { return issueClock.Add(time.Duration(h) * time.Hour) }
	stamp := func(h int) string { return at(h).Format(workitem.TimeFormat) }
	root := syncProject(t)
	if _, errOut, code := runInAt(t, root, issueClock, "issue", "new", "Shared friction", "--class", "efficiency"); code != 0 {
		t.Fatal(errOut)
	}
	gitIn(t, root, "add", "design")
	gitIn(t, root, "commit", "-q", "-m", "docs: record shared friction")
	openSyncStory(t, root, 1, "design,docs")
	b := openSyncStory(t, root, 2, "design,docs")
	is, err := issues.Read(filepath.Join(root, filepath.FromSlash(sharedFriction)))
	if err != nil {
		t.Fatal(err)
	}
	if err := issues.LinkStory(is, "S-0002", at(1)); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "add", "design")
	gitIn(t, root, "commit", "-q", "-m", "docs: S-0002 remediates shared friction")
	if _, errOut, code := runInAt(t, b, at(2), "issue", "close", "I-0001", "--reason", "fixed by S-0002"); code != 0 {
		t.Fatal(errOut)
	}
	gitIn(t, b, "add", "-A")
	gitIn(t, b, "commit", "-q", "-m", "docs: close shared friction")
	stopsOnSharedFriction(t, root)

	res := syncIssuesJSON(t, b)
	if strings.Join(res.Merged, ",") != sharedFriction || len(res.Folded) != 0 {
		t.Errorf("merged %v, folded %+v", res.Merged, res.Folded)
	}
	got := issuesIn(t, b)["I-0001-shared-friction.md"]
	if got == nil {
		t.Fatal("the merged issue is missing")
	}
	if got.Status != "closed" || got.Count != 1 || got.Updated != stamp(2) {
		t.Errorf("closed, the later updated: %+v", got)
	}
	hasInstances(t, got, 0)
	linked := "Story S-0002 remediates this issue, created from it at " + stamp(1) + "."
	closing := "Closed " + stamp(2) + ": fixed by S-0002"
	_, remediation, _ := strings.Cut(got.Body, "## Remediation\n")
	if i, j := strings.Index(remediation, linked), strings.Index(remediation, closing); i < 0 || j < i {
		t.Errorf("the merged issue's Remediation lacks main's remediates line and then the branch's close:\n%s", got.Body)
	}
	if subjects := gitIn(t, b, "log", "--format=%s", "main..HEAD"); subjects != "docs: close shared friction" {
		t.Errorf("story/S-0002's commits on main:\n%s", subjects)
	}
	summary := gitIn(t, b, "show", "HEAD:design/issues/summary.md")
	if strings.Contains(summary, "[I-0001]") || strings.Contains(summary, strings.Repeat("<", 7)) || strings.Contains(summary, strings.Repeat(">", 7)) {
		t.Errorf("the summary is not written from the closed issue:\n%s", summary)
	}
}

// Two open branches that bump one issue conflict in its file and the summary
// alone, which a rebase merges and writes again, so the trial merge counts
// the pair clean and tells it nothing (ADR-0126).
func testSyncTrialMergeLeavesOutIssueFiles(t *testing.T) {
	root, b := bumpStories(t)
	raw, err := storygit.TrialMerge(execx.System{}, root, "story/S-0002", "story/S-0001")
	if err != nil || !slices.Contains(raw, "design/issues/I-0001-shared-friction.md") {
		t.Fatalf("git's trial merge: %v %q", err, raw)
	}

	out, branches, _, convs := trialSync(t, root, b)
	if len(branches) != 1 || !branches[0].Clean || len(branches[0].Conflicts) != 0 {
		t.Errorf("branches: %+v", branches)
	}
	if !strings.Contains(out, "story/S-0002 merges cleanly with story/S-0001") || len(convs) != 0 {
		t.Errorf("sync output:\n%s\nconversations: %d", out, len(convs))
	}
}

// causesDoc is a design document outside claims.shared, shaped as
// design/system/server-performance.md was when I-0315 met it: a pass's
// Stories table, after which each story added its own cause section at the
// same spot, before the document's last section.
const causesDoc = "design/system/server-performance.md"

// causesText is causesDoc updated on updated, with the cause sections added
// after the pass's Stories table.
func causesText(updated string, causes ...string) string {
	text := "---\ntitle: Server-side response times\nupdated: " + updated + "\nstatus: active\n---\n\n" +
		"# Server-side response times\n\nHow long a request takes.\n\n" +
		"## A second pass at 596 stories (S-0596)\n\nWhat the pass measured.\n\n" +
		"### Stories\n\n| Cause | Story |\n|---|---|\n| 8 | S-0598 |\n| 9 | S-0599 |\n\n"
	for _, c := range causes {
		text += c
	}
	return text + "## Stories\n\nThe stories of the first pass.\n"
}

// mainsCause and storysCause are the sections main and the story's branch
// each add at the same spot of causesDoc.
const (
	mainsCause  = "### Cause 9 fixed: the forecasts written in one pass (S-0599)\n\nMain's fix.\n\n"
	storysCause = "### Cause 8 fixed: a checked write runs only the rules it can affect (S-0598)\n\nThe story's fix.\n\n"
)

// sectionStories makes S-0001 in progress, whose branch adds storysCause to
// causesDoc, and commits mainsCause at the same spot on main, as the
// acceptance of another story would (I-0315). The project's manifest shares
// no path, so causesDoc is outside claims.shared. It fails t unless git's own
// merge of the branch onto main conflicts in causesDoc, so that a rebase
// without the section merge would stop. It returns the main checkout and
// S-0001's worktree.
func sectionStories(t *testing.T) (root, wt string) {
	t.Helper()
	root = syncProject(t)
	_ = os.MkdirAll(filepath.Join(root, "design", "system"), 0o755)
	_ = os.WriteFile(filepath.Join(root, filepath.FromSlash(causesDoc)), []byte(causesText("2026-11-01")), 0o644)
	gitIn(t, root, "add", causesDoc)
	gitIn(t, root, "commit", "-q", "-m", "docs: the server's response times")
	wt = openSyncStory(t, root, 1, causesDoc)
	commitIn(t, wt, causesDoc, causesText("2026-11-09", storysCause))
	_ = os.WriteFile(filepath.Join(root, filepath.FromSlash(causesDoc)), []byte(causesText("2026-11-08", mainsCause)), 0o644)
	gitIn(t, root, "add", causesDoc)
	gitIn(t, root, "commit", "-q", "-m", "docs: cause 9 fixed")
	raw, err := storygit.TrialMerge(execx.System{}, root, "main", "story/S-0001")
	if err != nil || !slices.Contains(raw, causesDoc) {
		t.Fatalf("git's merge onto main does not conflict in %s: %v %q", causesDoc, err, raw)
	}
	return root, wt
}

// hasBothCauses fails t unless text is causesDoc with main's cause section
// and then the story's, each once, after the Stories table and before the
// last section, with the later updated date and no conflict marker.
func hasBothCauses(t *testing.T, where, text string) {
	t.Helper()
	if want := causesText("2026-11-09", mainsCause, storysCause); text != strings.TrimSuffix(want, "\n") && text != want {
		t.Errorf("%s:\n%s\nwant:\n%s", where, text, want)
	}
	if strings.Count(text, "### Cause 9 fixed") != 1 || strings.Count(text, "### Cause 8 fixed") != 1 || strings.Contains(text, strings.Repeat("<", 7)) {
		t.Errorf("%s does not hold each cause once, unconflicted:\n%s", where, text)
	}
}

// I-0315, ADR-0276: the stories that each added a section at one spot of a
// design document outside claims.shared stopped at every sync. The sync now
// merges the file by sections, keeping main's section and then the story's
// and the later updated date, and finishes the rebase with no one's help.
func testSyncMergesBySectionsADesignDocumentOutsideTheSharedPaths(t *testing.T) {
	_, wt := sectionStories(t)

	js, errOut, code := runIn(t, wt, "--json", "stream", "sync", "S-0001")
	if code != 0 {
		t.Fatalf("the sync stopped on %s: %d %s %s", causesDoc, code, js, errOut)
	}
	var res struct {
		OK     bool     `json:"ok"`
		Merged []string `json:"merged"`
	}
	if err := json.Unmarshal([]byte(js), &res); err != nil {
		t.Fatalf("%v: %s", err, js)
	}
	if !res.OK || !slices.Equal(res.Merged, []string{causesDoc}) {
		t.Errorf("sync --json: ok %v, merged %q; want %s merged", res.OK, res.Merged, causesDoc)
	}
	if storygit.RebaseInProgress(execx.System{}, wt) {
		t.Fatal("the rebase is left in progress")
	}
	if st := gitIn(t, wt, "status", "--porcelain"); st != "" {
		t.Errorf("the worktree is not clean after the sync: %s", st)
	}
	if got := gitIn(t, wt, "log", "--format=%s", "main..HEAD"); got != "change "+causesDoc {
		t.Errorf("story/S-0001's commits on main:\n%s", got)
	}
	hasBothCauses(t, "the branch's "+causesDoc, gitIn(t, wt, "show", "HEAD:"+causesDoc))
}

// adaptersDoc is a design document outside claims.shared, shaped as
// design/system/agent-adapters.md was when I-0346 met it: a section whose
// paragraph is one line of sentences, of which two stories each changed one.
const adaptersDoc = "design/system/agent-adapters.md"

// The sentences of adaptersDoc's paragraph: as main had them before either
// story, and as a story rewrote the first, the second, or the third.
const (
	adaptersFirst  = "The container harness runs the agent in a container."
	adaptersSecond = "It mounts the story's worktree and nothing else."
	adaptersThird  = "It ends when the agent ends."

	adaptersFirstMain    = "The container harness runs the agent in a container of flai's own."
	adaptersSecondMain   = "It mounts the story's worktree read-write and nothing else."
	adaptersSecondStorys = "It mounts the story's worktree and the shared cache."
	adaptersSecondAtMain = "It mounts the story's worktree read-only and nothing else."
	adaptersThirdStorys  = "It ends when the agent ends, and removes the container."
)

// adaptersText is adaptersDoc with its paragraph of sentences, on one line as
// this repository writes a paragraph.
func adaptersText(sentences ...string) string {
	return "---\ntitle: Agent adapters\nupdated: 2026-11-10\nstatus: active\n---\n\n" +
		"# Agent adapters\n\nWhat starts an agent.\n\n" +
		"## A container harness of flai's own\n\n" + strings.Join(sentences, " ") + "\n\n" +
		"## Today\n\nOne harness.\n"
}

// sentenceStories is docStories on adaptersDoc, whose paragraph S-0001's
// branch changes to ones and S-0002's to twos, as S-0666 was accepted before
// S-0688 (I-0346).
func sentenceStories(t *testing.T, ones, twos []string) (root, wt string) {
	t.Helper()
	return docStories(t, adaptersDoc, adaptersText(adaptersFirst, adaptersSecond, adaptersThird), adaptersText(ones...), adaptersText(twos...))
}

// docStories commits doc on main as base, makes S-0001 and S-0002 in
// progress, whose branches change it to one and to two, and accepts S-0001.
// The project's manifest shares no path, so doc is outside claims.shared. It
// fails t unless git's own merge of story/S-0002 onto main then conflicts in
// doc, so that a rebase without the section merge would stop. It returns the
// main checkout and S-0002's worktree.
func docStories(t *testing.T, doc, base, one, two string) (root, wt string) {
	t.Helper()
	root = syncProject(t)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(root, filepath.FromSlash(doc))), 0o755)
	_ = os.WriteFile(filepath.Join(root, filepath.FromSlash(doc)), []byte(base), 0o644)
	gitIn(t, root, "add", doc)
	gitIn(t, root, "commit", "-q", "-m", "docs: "+doc)
	first := openSyncStory(t, root, 1, doc)
	wt = openSyncStory(t, root, 2, doc)
	commitIn(t, first, doc, one)
	commitIn(t, wt, doc, two)
	issueStoryInReview(t, root, "S-0001", "T-0001")
	if _, errOut, code := runIn(t, root, "accept", "S-0001", "--by", "alex"); code != 0 {
		t.Fatalf("acceptance of S-0001: %d %s", code, errOut)
	}
	raw, err := storygit.TrialMerge(execx.System{}, root, "main", "story/S-0002")
	if err != nil || !slices.Contains(raw, doc) {
		t.Fatalf("git's merge onto main does not conflict in %s: %v %q", doc, err, raw)
	}
	return root, wt
}

// I-0346, ADR-0287: two stories that each changed a different sentence of
// one one-line paragraph of a design document change the same line, which
// the section merge's line merge could not keep both of, so the second's sync
// stopped once the first was accepted. The sync now merges the paragraph by
// sentences, keeping main's sentence and the story's, and finishes the rebase
// with no conflict left in the worktree.
func testSyncMergesBySentencesAParagraphMainChangedAnotherSentenceOf(t *testing.T) {
	_, wt := sentenceStories(t,
		[]string{adaptersFirstMain, adaptersSecond, adaptersThird},
		[]string{adaptersFirst, adaptersSecond, adaptersThirdStorys})
	syncSettles(t, wt, adaptersDoc, adaptersText(adaptersFirstMain, adaptersSecond, adaptersThirdStorys))
}

// syncSettles runs S-0002's sync in wt and fails t unless it finishes the
// rebase with doc merged, no conflict left, and doc on the branch as want.
func syncSettles(t *testing.T, wt, doc, want string) {
	t.Helper()
	js, errOut, code := runIn(t, wt, "--json", "stream", "sync", "S-0002")
	if code != 0 {
		t.Fatalf("the sync stopped on %s: %d %s %s", doc, code, js, errOut)
	}
	var res struct {
		OK     bool     `json:"ok"`
		Merged []string `json:"merged"`
	}
	if err := json.Unmarshal([]byte(js), &res); err != nil {
		t.Fatalf("%v: %s", err, js)
	}
	if !res.OK || !slices.Equal(res.Merged, []string{doc}) {
		t.Errorf("sync --json: ok %v, merged %q; want %s merged", res.OK, res.Merged, doc)
	}
	if storygit.RebaseInProgress(execx.System{}, wt) {
		t.Fatal("the rebase is left in progress")
	}
	if unmerged := gitIn(t, wt, "diff", "--name-only", "--diff-filter=U"); unmerged != "" {
		t.Errorf("paths are left unmerged: %s", unmerged)
	}
	if st := gitIn(t, wt, "status", "--porcelain"); st != "" {
		t.Errorf("the worktree is not clean after the sync: %s", st)
	}
	if got := gitIn(t, wt, "log", "--format=%s", "main..HEAD"); got != "change "+doc {
		t.Errorf("story/S-0002's commits on main:\n%s", got)
	}
	isText(t, "the branch's "+doc, gitIn(t, wt, "show", "HEAD:"+doc), want)
}

// isText fails t unless text, as git show prints it, is want.
func isText(t *testing.T, where, text, want string) {
	t.Helper()
	if text != strings.TrimSuffix(want, "\n") {
		t.Errorf("%s:\n%s\nwant:\n%s", where, text, want)
	}
}

// cliDoc is a design document outside claims.shared, shaped as
// design/system/flai-cli.md was when I-0387 met it: a section with a table
// row and a paragraph, each one line, into which main and a story each
// inserted words at different places.
const cliDoc = "design/system/flai-cli.md"

// The table row and the paragraph's first sentence of cliDoc's section: as
// main had them before either story, with words main inserted, with words the
// story inserted at another place, with both, and with words the story
// inserted where main inserted its own.
const (
	cliRow        = "| `flai queue [--json]` | Lists the merge queue's entries in order. |"
	cliRowMain    = "| `flai queue [--json]` | Lists the merge queue's waiting entries in order. |"
	cliRowStorys  = "| `flai queue [--json]` | Lists the merge queue's entries in pull order. |"
	cliRowBoth    = "| `flai queue [--json]` | Lists the merge queue's waiting entries in pull order. |"
	cliRowAtMains = "| `flai queue [--json]` | Lists the merge queue's open entries in order. |"

	cliSentence       = "With `--json` it prints the queue as one object."
	cliSentenceMain   = "With `--json` it prints the whole queue as one object."
	cliSentenceStorys = "With `--json` it prints the queue as one JSON object."
	cliSentenceBoth   = "With `--json` it prints the whole queue as one JSON object."
)

// cliText is cliDoc with row as its commands table's last row and sentence
// as the first of the paragraph after the table, each on one line as this
// repository writes them.
func cliText(row, sentence string) string {
	return "---\ntitle: flai CLI\nupdated: 2026-11-16\nstatus: active\n---\n\n" +
		"# flai CLI\n\nThe commands.\n\n" +
		"## Commands\n\n| Command | What it does |\n| --- | --- |\n| `flai board` | Prints the board. |\n" + row + "\n\n" +
		sentence + " Each entry names its story.\n\n" +
		"## Today\n\nOne CLI.\n"
}

// cliStories is docStories on cliDoc, whose table row and sentence S-0001's
// branch changes to rowOne and sentenceOne and S-0002's to rowTwo and
// sentenceTwo, as S-0799 and S-0805 were accepted before S-0797 (I-0387).
func cliStories(t *testing.T, rowOne, sentenceOne, rowTwo, sentenceTwo string) (root, wt string) {
	t.Helper()
	return docStories(t, cliDoc, cliText(cliRow, cliSentence), cliText(rowOne, sentenceOne), cliText(rowTwo, sentenceTwo))
}

// I-0387, ADR-0314: main and a story each inserted words at different places
// of one table row and of one sentence of a paragraph of a design document,
// which neither the line merge nor the sentence merge could keep both of, so
// the story's sync stopped. The sync now merges those lines by their words,
// keeping main's words and the story's, and finishes the rebase.
func testSyncMergesByWordsATableRowAndASentenceMainInsertedOtherWordsInto(t *testing.T) {
	_, wt := cliStories(t, cliRowMain, cliSentenceMain, cliRowStorys, cliSentenceStorys)
	syncSettles(t, wt, cliDoc, cliText(cliRowBoth, cliSentenceBoth))
}

// sharedFriction is the issue file bumpStories records on main.
const sharedFriction = "design/issues/I-0001-shared-friction.md"

// stopsOnSharedFriction fails t unless git's merge of story/S-0002 onto main
// conflicts in the issue file, so that a rebase without the merge would stop.
func stopsOnSharedFriction(t *testing.T, root string) {
	t.Helper()
	raw, err := storygit.TrialMerge(execx.System{}, root, "main", "story/S-0002")
	if err != nil || !slices.Contains(raw, sharedFriction) {
		t.Fatalf("git's merge onto main: %v %q", err, raw)
	}
}

// I-0092's second instance, as S-0254 and S-0228 met it: two stories bump one
// issue on their branches. Once the first is accepted, the second's
// acceptance stopped on the issue file and the summary until the instances
// were merged by hand; its rebase now merges them, adding up the count, and
// writes the summary again (ADR-0126).
func testAcceptMergesAnIssueBothSidesBumped(t *testing.T) {
	root, _ := bumpStories(t)
	issueStoryInReview(t, root, "S-0001", "T-0001")
	if _, errOut, code := runInAt(t, root, issueClock.Add(3*time.Hour), "accept", "S-0001"); code != 0 {
		t.Fatalf("acceptance of S-0001: %d %s", code, errOut)
	}
	stopsOnSharedFriction(t, root)
	issueStoryInReview(t, root, "S-0002", "T-0002")

	if _, errOut, code := runInAt(t, root, issueClock.Add(4*time.Hour), "accept", "S-0002"); code != 0 {
		t.Fatalf("acceptance stopped on the issue both sides bumped: %d %s", code, errOut)
	}
	is, err := issues.Parse(gitIn(t, root, "show", "main:"+sharedFriction))
	if err != nil {
		t.Fatal(err)
	}
	if is.Status != "open" || is.Count != 3 {
		t.Fatalf("main's issue after the acceptance: %+v", is)
	}
	hasInstances(t, is, 0, 1, 2)
	summary := gitIn(t, root, "show", "main:design/issues/summary.md")
	if !strings.Contains(summary, "[I-0001]") || strings.Contains(summary, strings.Repeat("<", 7)) || strings.Contains(summary, strings.Repeat(">", 7)) {
		t.Errorf("main's summary is not written from the merged issue:\n%s", summary)
	}
}

// I-0092's third instance, as S-0275 met it beside S-0213 and S-0246: a
// branch bumps an issue that main closes meanwhile. The sync's rebase stopped
// on the issue file and the branch dropped its bump; it now merges them into
// a closed issue that holds the bump and counts it, and writes the summary
// again without it (ADR-0126).
func testSyncMergesABumpIntoTheIssueMainClosed(t *testing.T) {
	root, b := bumpStories(t)
	if _, errOut, code := runInAt(t, root, issueClock.Add(3*time.Hour), "issue", "close", "I-0001", "--reason", "fixed on main"); code != 0 {
		t.Fatal(errOut)
	}
	gitIn(t, root, "add", "design")
	gitIn(t, root, "commit", "-q", "-m", "docs: close shared friction")
	stopsOnSharedFriction(t, root)

	res := syncIssuesJSON(t, b)
	if strings.Join(res.Merged, ",") != sharedFriction || len(res.Folded) != 0 {
		t.Errorf("merged %v, folded %+v", res.Merged, res.Folded)
	}
	is := issuesIn(t, b)["I-0001-shared-friction.md"]
	if is == nil {
		t.Fatal("the merged issue is missing")
	}
	at := func(h int) string { return issueClock.Add(time.Duration(h) * time.Hour).Format(workitem.TimeFormat) }
	if is.Status != "closed" || is.Count != 2 || is.LastReported != at(2) || is.Updated != at(3) {
		t.Errorf("closed, counting the branch's bump: %+v", is)
	}
	hasInstances(t, is, 0, 2)
	if !strings.Contains(is.Body, "Closed "+at(3)+": fixed on main") || strings.Contains(is.Body, "### "+at(1)) {
		t.Errorf("the merged issue lacks main's close or holds S-0001's bump:\n%s", is.Body)
	}
	summary := gitIn(t, b, "show", "HEAD:design/issues/summary.md")
	if strings.Contains(summary, "[I-0001]") || strings.Contains(summary, strings.Repeat("<", 7)) || strings.Contains(summary, strings.Repeat(">", 7)) {
		t.Errorf("the summary is not written from the closed issue:\n%s", summary)
	}
}

// describeIn rewrites the Description line of the shared friction issue in
// the worktree wt as words and amends its last commit with it, so that the
// commit both bumps the issue and describes it its own way.
func describeIn(t *testing.T, wt, words string) {
	t.Helper()
	p := filepath.Join(wt, sharedFriction)
	text, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	described := strings.Replace(string(text), "## Description\nShared friction\n", "## Description\n"+words+"\n", 1)
	if described == string(text) {
		t.Fatalf("no Description line to rewrite in %s:\n%s", p, text)
	}
	if err := os.WriteFile(p, []byte(described), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "--amend", "--no-edit")
}

// I-0428, as another project met it: S-0001, now on main, and S-0002's
// branch each bump one issue and describe it each its own way, so the issue
// merge refuses the file and the sync stops on it for the agent. The agent
// resolves it as the merge would have: both sides' instances, the count
// main's plus the branch's bump, the later last_reported and updated, and
// main's Description line; then stages it and syncs again. The rebase
// continues, and the branch holds the issue as the agent resolved it.
func testSyncContinuesOverAnIssueTheAgentMergedByHand(t *testing.T) {
	root, b := bumpStories(t)
	describeIn(t, filepath.Join(root, ".flai-cache", "worktrees", "S-0001"), "Main's words.")
	describeIn(t, b, "The branch's words.")
	gitIn(t, root, "merge", "-q", "--no-edit", "story/S-0001")
	at := issueClock.Add(4 * time.Hour)

	out, errOut, code := runInAt(t, b, at, "stream", "sync", "S-0002")
	if code == 0 || !strings.Contains(out, "\n  "+sharedFriction+"\n") || !storygit.RebaseInProgress(execx.System{}, b) {
		t.Fatalf("the first sync did not stop on the issue file: %d %s %s", code, out, errOut)
	}
	// the hand resolution: main's issue with the branch's bump added to it
	p := filepath.Join(b, sharedFriction)
	if err := os.WriteFile(p, []byte(gitIn(t, b, "show", "main:"+sharedFriction)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	is, err := issues.Read(p)
	if err != nil {
		t.Fatal(err)
	}
	repo, err := workitem.Open(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := issues.Bump(repo, is, "S-0002", "", "Again in S-0002.", issueClock.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := runInAt(t, b, at, "issue", "summary"); code != 0 {
		t.Fatal(errOut)
	}
	gitIn(t, b, "add", "design/issues")

	js, errOut, code := runInAt(t, b, at, "--json", "stream", "sync", "S-0002")
	if code != 0 {
		t.Fatalf("the sync of the resolved stop: %d %s %s", code, js, errOut)
	}
	var res struct {
		OK      bool `json:"ok"`
		Resumed bool `json:"resumed"`
	}
	if err := json.Unmarshal([]byte(js), &res); err != nil {
		t.Fatalf("%v: %s", err, js)
	}
	if !res.OK || !res.Resumed {
		t.Errorf("the sync did not continue the resolved stop: %+v\n%s", res, js)
	}
	got := issuesIn(t, b)["I-0001-shared-friction.md"]
	if got == nil || got.Count != 3 || !strings.Contains(got.Body, "## Description\nMain's words.\n") {
		t.Fatalf("the issue resolved by hand: %+v", got)
	}
	hasInstances(t, got, 0, 1, 2)
}

// The files a rebase merges are the I-nnnn files directly in the issues
// folder, not summary.md or README.md (ADR-0126); the ADR index is generated
// (ADR-0228).
func TestSyncFilesMergeTheIssueFilesAndGenerateTheADRIndex(t *testing.T) {
	repo, err := workitem.Open(tempProject(t))
	if err != nil {
		t.Fatal(err)
	}
	f := issues.SyncFiles(repo, "S-0001", execx.System{}, time.Now)
	for p, want := range map[string]bool{
		"design/issues/I-0118-the-sync-stops.md": true,
		"design/issues/summary.md":               false,
		"design/issues/README.md":                false,
		"design/issues/old/I-0001-moved.md":      false,
		"docs/I-0001-elsewhere.md":               false,
		"design/issues/I-0118-notes.txt":         false,
		"design/adrs/README.md":                  false,
		"design/adrs/0157-merge-the-index.md":    false,
		"docs/README.md":                         false,
	} {
		if got := f.Merged.Match(p); got != want {
			t.Errorf("merges %s: %v, want %v", p, got, want)
		}
	}
	if len(f.Generated) != 2 || f.Generated[0].Path != "design/issues/summary.md" || f.Generated[1].Path != "design/adrs/README.md" || f.Fold == nil {
		t.Errorf("files: %+v", f)
	}
}

// The text report names each file merged, by what it kept, and each issue
// folded.
func TestPrintSyncChecksNamesTheMergedFilesAndTheFolds(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	printSyncChecks(&out, &workitem.Item{ID: "S-0002"}, storygit.SyncResult{
		Merged: []string{"design/issues/I-0118-the-sync-stops.md", "docs/users/flai.md"},
		Folded: []storygit.Folded{{From: "I-0112", Into: "I-0111"}},
	})
	if want := "merged design/issues/I-0118-the-sync-stops.md: kept both sides' instances\nmerged docs/users/flai.md: kept both sides' sections\nfolded I-0112 into I-0111\n"; out.String() != want {
		t.Errorf("report:\n%s\nwant:\n%s", out.String(), want)
	}
}

// The text report names the files whose lint the sync fixed and committed.
func TestPrintSyncChecksNamesTheFilesFixed(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	printSyncChecks(&out, &workitem.Item{ID: "S-0002"}, storygit.SyncResult{Fixed: []string{"docs/a.md", "docs/b.md"}})
	if want := "fixed the lint of 2 files and committed it: docs/a.md, docs/b.md\n"; out.String() != want {
		t.Errorf("report:\n%s\nwant:\n%s", out.String(), want)
	}
}

// I-0124, ADR-0339: flai stream sync on a revert replayed over main's
// identical change exits 0 and keeps the branch's content, saying nothing of
// the line it removes of main's, in text or under --json, then or at a later
// sync whose rebase starts past main's change.
func testSyncAcceptsAPathTheRebasedBranchRemovesOfMain(t *testing.T) {
	root := syncProject(t)
	wt := openSyncStory(t, root, 1, "docs")
	commitIn(t, wt, "docs/guide.md", "line one\nline two\n")
	commitIn(t, wt, "docs/guide.md", "line one\n")
	_ = os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("line one\nline two\n"), 0o644)
	gitIn(t, root, "add", "docs/guide.md")
	gitIn(t, root, "commit", "-q", "-m", "feat: [S-0002] line two")

	out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001")
	if code != 0 {
		t.Fatalf("sync: %d %s %s", code, out, errOut)
	}
	if got, _ := os.ReadFile(filepath.Join(wt, "docs", "guide.md")); string(got) != "line one\n" {
		t.Fatalf("the revert was not replayed over main's change: %q", got)
	}
	if strings.Contains(out+errOut, "main added") || strings.Contains(out+errOut, "restore") {
		t.Errorf("the sync tells of the line the branch removes:\n%s%s", out, errOut)
	}

	_ = os.WriteFile(filepath.Join(root, "design", "unrelated.md"), []byte("unrelated\n"), 0o644)
	gitIn(t, root, "add", "design/unrelated.md")
	gitIn(t, root, "commit", "-q", "-m", "docs: [S-0003] unrelated")
	out, errOut, code = runIn(t, wt, "--json", "stream", "sync", "S-0001")
	if code != 0 {
		t.Fatalf("second sync: %d %s %s", code, out, errOut)
	}
	var res map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("second sync's JSON: %v %s", err, out)
	}
	if undoes, has := res["undoes_main"]; has || string(res["ok"]) != "true" {
		t.Errorf("second sync: ok %s, undoes_main %s; want ok and no undoes_main:\n%s", res["ok"], undoes, out)
	}
}

// fixSubject is the subject of the lint fix's commit on S-0001's branch.
const fixSubject = "chore: [S-0001] fix the lint of the files the branch changes, after the sync"

// fixProject is syncProject whose manifest declares a tier over docs whose
// fix command writes "good" into each file it is given, committed on main.
func fixProject(t *testing.T) string {
	t.Helper()
	root := syncProject(t)
	m, err := os.ReadFile(filepath.Join(root, "system-flow.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	tiers := "tests:\n  - name: md\n    command: [\"true\"]\n    paths: [\"docs/**\"]\n" +
		"    fix_command: [sh, -c, 'for f; do printf \"good\\n\" > \"$f\"; done', sh, \"{files}\"]\n"
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), append(m, tiers...), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "chore: a fix command")
	return root
}

// S-0367: flai stream sync runs the manifest's fix commands over the files
// the branch changes right after its rebase, not over those only main
// changed, and commits what they rewrote on the branch.
func testSyncFixesTheLintOfTheFilesTheBranchChanges(t *testing.T) {
	root := fixProject(t)
	wt := openSyncStory(t, root, 1, "docs")
	commitIn(t, wt, "docs/new.md", "bad\n")
	commitIn(t, root, "docs/main.md", "bad\n")

	js, errOut, code := runIn(t, wt, "--json", "stream", "sync", "S-0001")
	if code != 0 {
		t.Fatalf("sync: %d %s %s", code, js, errOut)
	}
	var res struct {
		OK    bool     `json:"ok"`
		Fixed []string `json:"fixed"`
	}
	if err := json.Unmarshal([]byte(js), &res); err != nil || !res.OK || strings.Join(res.Fixed, ",") != "docs/new.md" {
		t.Fatalf("sync --json: %v %s", err, js)
	}
	if got := gitIn(t, wt, "log", "-1", "--format=%s"); got != fixSubject {
		t.Errorf("the branch's last commit: %q", got)
	}
	if got := gitIn(t, wt, "show", "HEAD:docs/new.md"); got != "good" {
		t.Errorf("docs/new.md committed as %q", got)
	}
	if got := gitIn(t, wt, "show", "HEAD:docs/main.md"); got != "bad" {
		t.Errorf("main's docs/main.md was fixed on the branch: %q", got)
	}
	if st := gitIn(t, wt, "status", "--porcelain"); st != "" {
		t.Errorf("the worktree is not clean after the sync: %s", st)
	}
}

// flai accept fixes the same way before it merges the branch, so the fix
// reaches main with the story.
func testAcceptFixesTheLintOfTheFilesTheBranchChanges(t *testing.T) {
	root := fixProject(t)
	wt := openSyncStory(t, root, 1, "docs")
	commitIn(t, wt, "docs/new.md", "bad\n")
	issueStoryInReview(t, root, "S-0001", "T-0001")

	if _, errOut, code := runIn(t, root, "accept", "S-0001"); code != 0 {
		t.Fatalf("accept: %d %s", code, errOut)
	}
	if got := gitIn(t, root, "show", "main:docs/new.md"); got != "good" {
		t.Errorf("main's docs/new.md: %q", got)
	}
	if got := gitIn(t, root, "log", "--format=%s", "main"); !strings.Contains(got, fixSubject) {
		t.Errorf("main lacks the fix's commit:\n%s", got)
	}
}

// changelogBase is a changelog with a line under "## Unreleased", and
// changelogWith that changelog with line added below it, as a story writes
// its entry (S-0550).
const changelogBase = "# Changelog\n\n## Unreleased\n\n- S-0000 An earlier line (patch).\n\n## 1.0.0 - 2026-01-01\n\n- start\n"

func changelogWith(line string) string {
	return strings.Replace(changelogBase, "(patch).\n\n## 1.0.0", "(patch).\n"+line+"\n\n## 1.0.0", 1)
}

// unionStories commits changelogBase on main, with .gitattributes giving
// CHANGELOG.md merge=union on main when onMain or on the two branches
// alone otherwise, then makes S-0001 and S-0002 in progress, each of whose
// branches adds a line under "## Unreleased". It returns the main checkout
// and S-0002's worktree.
func unionStories(t *testing.T, onMain bool) (root, b string) {
	t.Helper()
	root = syncProject(t)
	files := map[string]string{"CHANGELOG.md": changelogBase}
	if onMain {
		files[".gitattributes"] = "CHANGELOG.md merge=union\n"
	}
	for p, c := range files {
		if err := os.WriteFile(filepath.Join(root, p), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
		gitIn(t, root, "add", p)
	}
	gitIn(t, root, "commit", "-q", "-m", "docs: changelog")
	a := openSyncStory(t, root, 1, "CHANGELOG.md,.gitattributes")
	b = openSyncStory(t, root, 2, "CHANGELOG.md,.gitattributes")
	if !onMain {
		commitIn(t, a, ".gitattributes", "CHANGELOG.md merge=union\n")
		commitIn(t, b, ".gitattributes", "CHANGELOG.md merge=union\n")
	}
	commitIn(t, a, "CHANGELOG.md", changelogWith("- S-0001 One story's line (patch)."))
	commitIn(t, b, "CHANGELOG.md", changelogWith("- S-0002 Another story's line (patch)."))
	return root, b
}

// hasBothLines fails t unless changelog holds each story's line once, under
// one "## Unreleased", with no conflict markers.
func hasBothLines(t *testing.T, what, changelog string) {
	t.Helper()
	for _, line := range []string{"- S-0001 One story's line (patch).\n", "- S-0002 Another story's line (patch).\n", "- S-0000 An earlier line (patch).\n"} {
		if strings.Count(changelog, line) != 1 {
			t.Errorf("%s lacks %q once:\n%s", what, line, changelog)
		}
	}
	if strings.Count(changelog, "## Unreleased") != 1 || strings.Contains(changelog, "<<<<<<<") {
		t.Errorf("%s:\n%s", what, changelog)
	}
}

// S-0550: with .gitattributes giving CHANGELOG.md merge=union on main, two
// stories that each add a line under "## Unreleased" do not conflict: the
// trial merge at sync finds the pair clean and its tree keeps both lines, and
// once one is on main the other's sync rebases over it with both.
func testSyncMergesTwoStoriesChangelogLinesByUnion(t *testing.T) {
	root, b := unionStories(t, true)
	if raw, err := storygit.TrialMerge(execx.System{}, root, "story/S-0002", "story/S-0001"); err != nil || len(raw) != 0 {
		t.Fatalf("git's trial merge: %v %q", err, raw)
	}
	tree := strings.SplitN(gitIn(t, root, "merge-tree", "--write-tree", "story/S-0002", "story/S-0001"), "\n", 2)[0]
	hasBothLines(t, "the trial merge's tree", gitIn(t, root, "show", tree+":CHANGELOG.md")+"\n")

	out, branches, _, convs := trialSync(t, root, b)
	if !strings.Contains(out, "story/S-0002 merges cleanly with story/S-0001 (in progress)\n") || strings.Contains(out, "conflicts with") {
		t.Errorf("sync output:\n%s", out)
	}
	if len(branches) != 1 || !branches[0].Clean || len(branches[0].Conflicts) != 0 {
		t.Errorf("branches: %+v", branches)
	}
	if len(convs) != 0 {
		t.Errorf("the pair was told of a conflict: %+v", convs)
	}

	gitIn(t, root, "merge", "-q", "--no-edit", "story/S-0001")
	if out, errOut, code := runIn(t, b, "stream", "sync", "S-0002"); code != 0 {
		t.Fatalf("sync over S-0001's line on main: %d %s %s", code, out, errOut)
	}
	got, err := os.ReadFile(filepath.Join(b, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	hasBothLines(t, "the rebased worktree", string(got))
}

// I-0599, ADR-0437: two stories add one import to a component at different
// places. Once the first is on main, flai stream sync takes the second's copy
// out and names the file, in its report and under --json; a stopped sync lists
// no imports, and one that finds nothing doubled lists none.
func testSyncTakesOutTheImportAnotherStoryAddedToo(t *testing.T) {
	const file, link = "src/Review.svelte", "\timport IdLink from './IdLink.svelte';\n"
	source := func(early, late string) string {
		return "<script>\n" + early + "\timport a from './a';\n\timport b from './b';\n\timport c from './c';\n\timport d from './d';\n" + late + "\tlet x = a + b + c + d;\n</script>\n"
	}
	root := syncProject(t)
	commitIn(t, root, file, source("", ""))
	wt := openSyncStory(t, root, 1, "src,docs")
	commitIn(t, wt, file, source("", link))
	syncJSON := func(wantCode int) (imports []string, listed bool) {
		t.Helper()
		out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001", "--json")
		if code != wantCode {
			t.Fatalf("sync --json: %d, want %d: %s %s", code, wantCode, out, errOut)
		}
		var res map[string]json.RawMessage
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatalf("sync --json: %v\n%s", err, out)
		}
		raw, listed := res["imports"]
		if listed {
			if err := json.Unmarshal(raw, &imports); err != nil {
				t.Fatal(err)
			}
		}
		return imports, listed
	}
	if imports, _ := syncJSON(0); imports == nil || len(imports) != 0 {
		t.Errorf("imports with nothing doubled: %#v, want an empty list", imports)
	}

	commitIn(t, root, file, source(link, ""))
	out, errOut, code := runIn(t, wt, "stream", "sync", "S-0001")
	if code != 0 {
		t.Fatalf("sync: %d %s %s", code, out, errOut)
	}
	line := "took the branch's copy of an import main has too out of src/Review.svelte and committed it (ADR-0437)\n"
	if !strings.Contains(out, line) {
		t.Errorf("sync output:\n%s", out)
	}
	if got, err := os.ReadFile(filepath.Join(wt, file)); err != nil || string(got) != source(link, "") {
		t.Errorf("the component: %v\n%s", err, got)
	}
	if subject := gitIn(t, wt, "log", "-1", "--format=%s"); subject != "fix: [S-0001] take out the import main added too" {
		t.Errorf("head: %q", subject)
	}
	if out, errOut, code = runIn(t, wt, "stream", "sync", "S-0001"); code != 0 || strings.Contains(out, "import") {
		t.Errorf("a sync with nothing doubled: %d %s %s", code, out, errOut)
	}

	// another import on both sides, beside a conflict: the stop lists none, and
	// the sync that continues the rebase takes it out
	other := strings.ReplaceAll(link, "IdLink", "Other")
	commitIn(t, wt, file, source(link, other))
	commitIn(t, wt, "docs/guide.md", "the story's line\n")
	commitIn(t, root, file, source(other+link, ""))
	commitIn(t, root, "docs/guide.md", "main's line\n")
	if _, listed := syncJSON(1); listed {
		t.Error("a stopped sync lists imports")
	}
	if err := os.WriteFile(filepath.Join(wt, "docs/guide.md"), []byte("both lines\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, wt, "add", "docs/guide.md")
	if imports, _ := syncJSON(0); !slices.Equal(imports, []string{file}) {
		t.Errorf("imports: %v, want %s", imports, file)
	}
}

// I-0251, ADR-0257: a release on main between two syncs names the
// "## Unreleased" a story's line is under; flai stream sync puts the line
// back under main's new top "## Unreleased", where union alone would keep the
// old heading or the line inside the version's section, and says so.
func testSyncPutsTheBranchsChangelogLinesBackUnderUnreleased(t *testing.T) {
	root, b := unionStories(t, true)
	released := "# Changelog\n\n## Unreleased\n\n## 1.1.0 - 2026-11-02\n\n- S-0000 An earlier line (patch).\n\n## 1.0.0 - 2026-01-01\n\n- start\n"
	if err := os.WriteFile(filepath.Join(root, "CHANGELOG.md"), []byte(released), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "add", "CHANGELOG.md")
	gitIn(t, root, "commit", "-q", "-m", "chore: publish 1.1.0")

	out, errOut, code := runIn(t, b, "stream", "sync", "S-0002")
	if code != 0 {
		t.Fatalf("sync across the release: %d %s %s", code, out, errOut)
	}
	if !strings.Contains(out, "put the branch's changelog lines under ## Unreleased in CHANGELOG.md and committed it\n") {
		t.Errorf("sync output:\n%s", out)
	}
	got, err := os.ReadFile(filepath.Join(b, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(released, "## Unreleased\n\n", "## Unreleased\n\n- S-0002 Another story's line (patch).\n\n", 1)
	if string(got) != want {
		t.Errorf("changelog:\n%s\nwant:\n%s", got, want)
	}
	if subject := gitIn(t, b, "log", "-1", "--format=%s"); subject != "docs: [S-0002] put the changelog lines under ## Unreleased" {
		t.Errorf("head: %q", subject)
	}

	// a second release, of another story's line, as I-0251's second instance:
	// --json names the changelog it put back
	again := strings.Replace(released, "## Unreleased\n\n", "## Unreleased\n\n## 1.2.0 - 2026-11-03\n\n- S-0003 A third story's line (patch).\n\n", 1)
	if err := os.WriteFile(filepath.Join(root, "CHANGELOG.md"), []byte(again), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "add", "CHANGELOG.md")
	gitIn(t, root, "commit", "-q", "-m", "chore: publish 1.2.0")
	out, errOut, code = runIn(t, b, "stream", "sync", "S-0002", "--json")
	if code != 0 {
		t.Fatalf("sync across the second release: %d %s %s", code, out, errOut)
	}
	var res struct {
		Changelogs []string `json:"changelogs"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("sync --json: %v\n%s", err, out)
	}
	if !slices.Equal(res.Changelogs, []string{"CHANGELOG.md"}) {
		t.Errorf("changelogs: %v\n%s", res.Changelogs, out)
	}
	got, err = os.ReadFile(filepath.Join(b, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	want = strings.Replace(again, "## Unreleased\n\n", "## Unreleased\n\n- S-0002 Another story's line (patch).\n\n", 1)
	if string(got) != want {
		t.Errorf("changelog after the second release:\n%s\nwant:\n%s", got, want)
	}
}

// git merge-tree reads merge attributes from the .gitattributes files of the
// checkout it runs in, flai's main checkout, and not from the two trees it
// merges (git 2.47; nor from the index, when the file is not checked out): with merge=union
// committed on the two branches alone, git's trial merge still conflicts in
// the changelog, which both changed, so the sync names it; --attr-source
// set to a branch would read it from there.
func testSyncTrialMergeReadsMergeUnionFromTheMainCheckout(t *testing.T) {
	root, b := unionStories(t, false)
	if raw, err := storygit.TrialMerge(execx.System{}, root, "story/S-0002", "story/S-0001"); err != nil || strings.Join(raw, ",") != "CHANGELOG.md" {
		t.Fatalf("git's trial merge: %v %q", err, raw)
	}
	if out := gitIn(t, root, "--attr-source=story/S-0002", "merge-tree", "--write-tree", "--name-only", "--no-messages", "story/S-0002", "story/S-0001"); strings.Contains(out, "CHANGELOG.md") {
		t.Errorf("merge-tree with the branch as attribute source: %s", out)
	}
	out, branches, _, _ := trialSync(t, root, b)
	if !strings.Contains(out, "story/S-0002 conflicts with story/S-0001 (in progress) in CHANGELOG.md") {
		t.Errorf("sync output:\n%s", out)
	}
	if len(branches) != 1 || branches[0].Clean || strings.Join(branches[0].Conflicts, ",") != "CHANGELOG.md" {
		t.Errorf("branches: %+v", branches)
	}
}
