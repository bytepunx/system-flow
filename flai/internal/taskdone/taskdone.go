// Package taskdone closes a task in one call (ADR-0107): it commits the
// paths changed in the story's worktree that the task covers and those no
// other open task of the story covers, leaving those only another open task
// covers for that task's close (ADR-0128), tells the other open stories
// whose claim covers what the commit changed, syncs the story's branch,
// moves the task to done, the workflow's state of kind accepted (ADR-0301),
// logs the narrative, widens the touches, checks the story, and reads the
// agent's inbox for the story, in that order, stopping at the first step
// that fails. flai task done, the MCP tool task_done, and
// the host channel's task.done answer its Result, fitted to
// ctxpack.PartLimit bytes of JSON (ADR-0179).
package taskdone

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/check"
	ctxpack "github.com/bytepunx/system-flow/flai/internal/context"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The steps, in the order Run takes them, as Result.Stopped names them.
const (
	StepCommit  = "commit"
	StepTell    = "tell"
	StepSync    = "sync"
	StepMove    = "move"
	StepLog     = "log"
	StepTouches = "touches"
	StepCheck   = "check"
	StepInbox   = "inbox"
)

// Options say which task to close, in which project, as whom.
type Options struct {
	// Repo is the project, opened from its main checkout or from the story's
	// worktree: work items, narratives, and the cache are the main
	// checkout's either way.
	Repo   *workitem.Repo
	Runner execx.Runner
	Task   string // the task's ID, in any zero padding
	// Message is the commit message, needed only when there is something
	// to commit; its subject line is the log entry when LogEntry is empty.
	Message  string
	LogEntry string
	// Agent is who closes the task: the move's actor, the narrative's
	// agent, and whose inbox is read; "agent" when empty.
	Agent   string
	Session string
	Now     func() time.Time // time.Now when nil
	Version string           // the running flai's, for the inbox
	// HostBudget reads the host's budget state for the inbox (S-0534); nil
	// leaves it out.
	HostBudget func() []inbox.Budget
	Logger     *slog.Logger // nil discards
	// Rules is the running flai's task-done rules number (ADR-0180);
	// buildinfo.TaskDoneRules when 0.
	Rules int
	// Fix rewrites in place the paths of the worktree that the project's fix
	// commands select (S-0367), before the commit and after the sync's
	// rebase; nil runs the fix commands the worktree's manifest declares.
	Fix storygit.FixFunc
	// Job is the id of the job of flai serve's the close runs in, which
	// flai task done takes from closeout.JobEnv: the commit and sync steps
	// do not refuse for that job (I-0424). Empty refuses for any job of the
	// story's.
	Job string
	// MergerCanRun says whether the merger can run for the project now, and
	// why not: while it can, the sync hands a stop on conflicts it cannot
	// settle to the merger and continues the rebase once every file of the
	// story's rebase merge is approved (ADR-0400). nil leaves every stop to
	// the agent.
	MergerCanRun func() (bool, string)
}

// Result is what each step did, nil for a step not reached, and the step
// the run stopped at.
type Result struct {
	Task   string  `json:"task"`
	Story  string  `json:"story"`
	Commit *Commit `json:"commit"`
	// Left is the changed paths only another open task of the story covers,
	// left uncommitted for that task's close (ADR-0128).
	Left    []string             `json:"left"`
	Told    []Told               `json:"told"`
	Sync    *storygit.SyncResult `json:"sync"`
	Move    *Move                `json:"move"`
	Log     *Log                 `json:"log"`
	Touches *Touches             `json:"touches"`
	Check   *Check               `json:"check"`
	Inbox   *inbox.Inbox         `json:"inbox"`
	// Stopped is the step that failed, empty when every step ran.
	Stopped string `json:"stopped"`
	// Error says why that step failed and what to do.
	Error string `json:"error,omitempty"`
	// ClosedBy is set only by the MCP tool task_done when the installed flai
	// closed the task in place of an outdated server's (ADR-0160), naming its
	// version and path, such as "flai 1.50.1 at /home/u/.flai/bin/flai".
	ClosedBy string `json:"closed_by,omitempty"`
}

// Commit is the commit step's commit; Result.Commit is nil when there was
// nothing to commit.
type Commit struct {
	Hash    string   `json:"hash"`
	Subject string   `json:"subject"`
	Paths   []string `json:"paths"` // what it changed, as git names them
}

// Told is a story in progress or in review, other than the task's, whose
// claim covers paths the commit changed, and the conversation the notice of
// them went to it in (S-0333).
type Told struct {
	Story        string   `json:"story" jsonschema:"the other open story"`
	Title        string   `json:"title" jsonschema:"its title"`
	Paths        []string `json:"paths" jsonschema:"the changed paths its claim covers"`
	Conversation string   `json:"conversation" jsonschema:"the conversation, MS-nnnn, the notice is in"`
}

// Move is the task's move to done.
type Move struct {
	ID    string `json:"id"`
	State string `json:"state"`
	// Skipped is set when the task was done already, so was not moved again.
	Skipped bool `json:"skipped"`
	// Followed is each story or epic that moved with the task.
	Followed []workitem.Followed `json:"followed"`
	Warnings []string            `json:"warnings"`
}

// Log is the entry written to the story's narrative.
type Log struct {
	Stream string `json:"stream"`
	Entry  string `json:"entry"`
	At     string `json:"at"`
}

// Touches is what the touches step added to the task's touches and to the
// story's, the committed paths it left out because the story's branch no
// longer changes them against the main branch (ADR-0144), the stories in
// progress the story's claim grew into, and the files it removed from the
// task's touches and the story's because the branch does not change them
// (ADR-0284).
type Touches struct {
	Task      []string               `json:"task"`
	Story     []string               `json:"story"`
	Unchanged []string               `json:"unchanged"`
	Overlaps  []itemedit.Overlapping `json:"overlaps"`
	Narrowed  itemedit.Narrowed      `json:"narrowed"`
}

// MaxNotes is the most of the check's notes outside the story that a Check
// lists; it counts the rest in NotesOmitted (ADR-0198).
const MaxNotes = 10

// Check is flai check --strict scoped to the story (ADR-0085), the running
// flai's own or, when the manifest names flai.command, that command's
// (ADR-0201): Findings are inside the story, every one listed, and Notes
// outside it, the first MaxNotes listed and the rest counted in NotesOmitted
// (ADR-0198).
type Check struct {
	Passed       bool            `json:"passed"`
	Findings     []check.Finding `json:"findings"`
	Notes        []check.Finding `json:"notes"`
	NotesOmitted int             `json:"notes_omitted,omitempty"`
	// CheckedBy is set only when the manifest's flai.command checked the
	// story (ADR-0201), naming the command and the version its version --json
	// prints, such as "scripts/flai.sh (flai 1.70.0)", or the command alone
	// when that version cannot be read.
	CheckedBy string `json:"checked_by,omitempty"`
}

// newCheck is a check's findings as the close answers them: split into
// those inside the story and the notes outside it, at most MaxNotes of them,
// with whether the check passed.
func newCheck(findings []check.Finding, passed bool) *Check {
	c := &Check{Passed: passed, Findings: []check.Finding{}, Notes: []check.Finding{}}
	for _, f := range findings {
		switch {
		case !f.Outside:
			c.Findings = append(c.Findings, f)
		case len(c.Notes) < MaxNotes:
			c.Notes = append(c.Notes, f)
		default:
			c.NotesOmitted++
		}
	}
	return c
}

// ExitCode is flai task done's exit status for r (ADR-0107): 0 when every
// step ran, 3 when the sync stopped the run, 4 when the check did, else 1.
func (r Result) ExitCode() int {
	switch r.Stopped {
	case "":
		return 0
	case StepSync:
		return 3
	case StepCheck:
		return 4
	}
	return 1
}

// Run closes the task as ADR-0107 orders it. It returns an error only when
// it could not start: a task, story, or worktree it cannot find, or a flai
// behind the newest release's task-done rules (ADR-0142, ADR-0180). Once the
// commit step has begun, a step that fails, whether refused or unable to
// run, is the Result's Stopped and Error, alongside what the steps before it
// did: they have changed the repository, and the caller reports them either
// way.
func Run(ctx context.Context, o Options) (Result, error) {
	r, err := start(o)
	if err != nil {
		return Result{Task: o.Task}, err
	}
	steps := []struct {
		name string
		do   func() error
	}{
		{StepCommit, r.commit},
		{StepTell, r.tell},
		{StepSync, r.sync},
		{StepMove, r.move},
		{StepLog, r.log},
		{StepTouches, r.touches},
		{StepCheck, r.check},
		{StepInbox, func() error { return r.inbox(ctx) }},
	}
	for _, s := range steps {
		if err := s.do(); err != nil {
			r.res.Stopped, r.res.Error = s.name, err.Error()
			r.logger.Info("task close stopped", "component", "taskdone", "task", r.task.ID, "step", s.name, "err", err)
			return r.res, nil
		}
	}
	return r.res, nil
}

// run is one close: the options with their defaults, what start found, and
// the result so far.
type run struct {
	o      Options
	logger *slog.Logger
	task   *workitem.Item
	story  *workitem.Item
	wt     string         // the story's worktree
	wtRepo *workitem.Repo // the project as checked out in the worktree
	res    Result
}

// start fills in the defaults, finds the task, refuses the close while this
// flai is outdated (ADR-0142, ADR-0180), and finds its story and the story's worktree.
func start(o Options) (*run, error) {
	if o.Repo == nil || o.Runner == nil {
		return nil, errors.New("taskdone needs a project and a runner")
	}
	// the close writes wip/ on the main checkout, which a worktree mounted
	// alone does not have (I-0219)
	if err := o.Repo.RequireMain("flai task done"); err != nil {
		return nil, err
	}
	if o.Agent == "" {
		o.Agent = "agent"
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	r := &run{o: o, logger: o.Logger}
	if r.logger == nil {
		r.logger = slog.New(slog.DiscardHandler)
	}
	if r.o.Fix == nil {
		r.o.Fix = func(dir string, paths []string) ([]string, error) {
			return verify.CheckoutFix(context.Background(), dir, paths, r.logger)
		}
	}
	task, err := o.Repo.Get(o.Task)
	if err != nil {
		return nil, err
	}
	if task.Type != workitem.Task {
		return nil, fmt.Errorf("%s is a %s; flai task done closes a task (T-nnnn)", task.ID, task.Type)
	}
	if err := refuseOutdated(o, task.ID); err != nil {
		return nil, err
	}
	if task.Parent == "" {
		return nil, fmt.Errorf("%s has no story; give it one with flai edit %s --parent S-nnnn", task.ID, task.ID)
	}
	story, err := o.Repo.Get(task.Parent)
	if err != nil {
		return nil, fmt.Errorf("read %s's story: %w", task.ID, err)
	}
	r.task, r.story = task, story
	r.wt = o.Repo.WorktreePath(story.ID)
	if st, err := os.Stat(r.wt); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("%s has no worktree at %s; open one with flai stream open %s", story.ID, r.rel(r.wt), story.ID)
	}
	if r.wtRepo, err = workitem.Open(r.wt); err != nil {
		return nil, fmt.Errorf("read the project in %s's worktree %s: %w", story.ID, r.rel(r.wt), err)
	}
	// the worktree's items are the main checkout's, whatever the .git file says
	r.wtRepo.MainRoot = mainRoot(o.Repo)
	r.res = Result{Task: task.ID, Story: story.ID}
	return r, nil
}

// OutdatedError is Run's refusal to close a task while the running flai is
// older than the newest flai release in the project's history and that
// release raised the task-done rules number or the major version, or, for a
// release that carries no number, its minor version (ADR-0142, ADR-0180).
type OutdatedError struct {
	Task         string // the task not closed
	Running      string // the running flai's version
	Newest       string // the newest flai release in the project's history
	Behind       string // "major", "minor", or "rules"
	RunningRules int    // the running flai's task-done rules number
	NewestRules  int    // the newest release's, 0 when it carries none
	Upgrade      string // the command that upgrades the host's flai
}

func (e *OutdatedError) Error() string {
	why := fmt.Sprintf("a %s version behind flai %s in the project's history", e.Behind, e.Newest)
	if e.Behind == "rules" {
		why = fmt.Sprintf("older than flai %s in the project's history, which raised task done's rules from %d to %d", e.Newest, e.RunningRules, e.NewestRules)
	}
	return fmt.Sprintf("flai task done refuses to close %s: this flai is %s, %s, and would close it by older rules (ADR-0142, ADR-0180); upgrade it with %s and close it again",
		e.Task, e.Running, why, e.Upgrade)
}

// BehindRelease says how far version is behind the release newest by
// ADR-0142's rule: "major" or "minor", or "" when it is not, when it is only
// a patch behind, or when either is not a release, such as dev.
func BehindRelease(version, newest string) string {
	v, ok := buildinfo.Semver(version)
	n, ok2 := buildinfo.Semver(newest)
	switch {
	case !ok || !ok2 || v[0] > n[0]:
		return ""
	case v[0] < n[0]:
		return "major"
	case v[1] < n[1]:
		return "minor"
	}
	return ""
}

// BehindRules says why a flai of version and task-done rules number rules
// may not close a task by the rules of the release newest, whose number is
// newestRules (ADR-0180): "major" when its major version is below newest's,
// "rules" when its number is below newestRules, or "" when neither. A
// release or a flai that carries no number, 0, keeps ADR-0142's rule,
// BehindRelease.
func BehindRules(version string, rules int, newest string, newestRules int) string {
	behind := BehindRelease(version, newest)
	switch {
	case newestRules < 1 || rules < 1 || behind == "major":
		return behind
	case rules < newestRules:
		return "rules"
	}
	return ""
}

// refuseOutdated refuses to close the task with an *OutdatedError while the
// running flai is older than the newest flai release in the project's
// history and BehindRules says why (ADR-0142, ADR-0180); a release that kept
// the task-done rules number, a patch behind one that carries none, or a
// build that is not a release closes it.
func refuseOutdated(o Options, task string) error {
	out := release.FlaiOutdated(o.Runner, mainRoot(o.Repo), o.Version)
	if out == nil {
		return nil
	}
	rules := o.Rules
	if rules == 0 {
		rules = buildinfo.TaskDoneRules
	}
	behind := BehindRules(out.Running, rules, out.Newest, out.NewestRules)
	if behind == "" {
		return nil
	}
	return &OutdatedError{Task: task, Running: out.Running, Newest: out.Newest, Behind: behind, RunningRules: rules, NewestRules: out.NewestRules, Upgrade: out.Upgrade}
}

// again is the command that runs this close again.
func (r *run) again() string { return "flai task done " + r.task.ID }

// git runs git in the story's worktree.
func (r *run) git(args ...string) (string, error) { return r.o.Runner.Run(r.wt, "git", args...) }

// commit commits, with the message, the paths changed in the worktree that
// the task's touches cover and those no other open task of the story covers,
// and leaves in Result.Left, uncommitted, those only another open task
// covers (ADR-0128); everything else in the worktree, staged or not, stays
// as it was. Nothing to commit leaves Result.Commit nil and needs no
// message. While a rebase of the story's branch waits on a stop the agent
// resolved and staged, it commits nothing and leaves the rebase to the sync
// step, which continues it (ADR-0294); any other rebase in progress it
// refuses, as the sync does. While another job of the story's runs in its
// worktree it commits nothing and refuses, as the sync would (I-0424).
func (r *run) commit() error {
	r.res.Left = []string{}
	if err := storygit.JobRefusal(r.o.Repo, r.story.ID, r.o.Job, r.again()); err != nil {
		return err
	}
	if storygit.RebaseInProgress(r.o.Runner, r.wt) {
		return r.waitingRebase()
	}
	changed, untracked, err := r.changed()
	if err != nil {
		return err
	}
	if len(changed) == 0 {
		return nil
	}
	mine, others, err := r.coverage()
	if err != nil {
		return err
	}
	var paths []string
	for _, p := range changed {
		if !covers(mine, p) && covers(others, p) {
			r.res.Left = append(r.res.Left, p)
			continue
		}
		paths = append(paths, p)
	}
	if len(paths) == 0 {
		return nil
	}
	if strings.TrimSpace(r.o.Message) == "" {
		return fmt.Errorf("a commit message is needed to commit %s: %s -m \"<message>\"", strings.Join(paths, ", "), r.again())
	}
	r.fix(paths)
	// git commit with paths takes each from the worktree, a deletion
	// included, and leaves the rest of the index as it was; only a path git
	// does not know yet is staged first.
	var add []string
	for _, p := range paths {
		if slices.Contains(untracked, p) {
			add = append(add, p)
		}
	}
	if len(add) > 0 {
		if _, err := storygit.RunPastIndexLock(r.o.Runner, r.wt, append([]string{"--literal-pathspecs", "add", "--"}, add...)...); err != nil {
			return fmt.Errorf("stage %s in %s: %w; fix what git says and run %s again", strings.Join(add, ", "), r.rel(r.wt), err, r.again())
		}
	}
	if _, err := storygit.RunPastIndexLock(r.o.Runner, r.wt, append([]string{"--literal-pathspecs", "commit", "-q", "-m", r.o.Message, "--"}, paths...)...); err != nil {
		return fmt.Errorf("commit %s on %s in %s: %w; fix what git says and run %s again", strings.Join(paths, ", "), storygit.Branch(r.story.ID), r.rel(r.wt), err, r.again())
	}
	hash, err := r.git("rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("read the commit just made in %s: %w", r.rel(r.wt), err)
	}
	r.res.Commit = &Commit{Hash: strings.TrimSpace(hash), Subject: subject(r.o.Message), Paths: paths}
	return nil
}

// waitingRebase is the commit step's answer to a rebase waiting in the
// worktree: nil, committing nothing, when it is the story's branch's own and
// its stop is resolved and staged, so that the sync step continues it
// (ADR-0294), or the merger has it in the story's rebase merge, so that the
// sync step continues it once every file is approved and says what waits
// before (ADR-0400); otherwise a refusal naming the paths left unresolved,
// or why the sync cannot continue it at all.
func (r *run) waitingRebase() error {
	unresolved, err := storygit.ResolvedStop(r.o.Runner, r.wt, storygit.Branch(r.story.ID))
	switch {
	case err != nil:
		return fmt.Errorf("a rebase is unfinished in %s that the sync cannot continue: %w; undo it with git rebase --abort there, then run %s again", r.rel(r.wt), err, r.again())
	case len(unresolved) > 0 && r.mergeOpen():
		// ADR-0400 §4: the paths are the merger's; the sync step continues
		// the rebase once every file is approved, and says what waits before
		r.logger.Info("the merger has the waiting rebase; nothing committed, the sync reports it", "component", "taskdone", "task", r.task.ID)
		return nil
	case len(unresolved) > 0:
		return fmt.Errorf("a rebase is unfinished in %s on %s: resolve each of them, git add it, then run %s again, which continues the rebase; or undo it with git rebase --abort there", r.rel(r.wt), strings.Join(unresolved, ", "), r.again())
	}
	r.logger.Info("a resolved rebase waits; nothing committed, the sync continues it", "component", "taskdone", "task", r.task.ID)
	return nil
}

// mergeOpen says whether a rebase merge is open for the story in the main
// checkout, which the merger settles (ADR-0400).
func (r *run) mergeOpen() bool {
	_, err := upgrade.LoadRebase(mainRoot(r.o.Repo), r.story.ID)
	return err == nil
}

// fix runs the project's fix commands over the paths the commit step is
// about to commit, so that it commits them fixed (S-0367). A fix that fails
// is logged and the commit goes on.
func (r *run) fix(paths []string) {
	fixed, err := r.o.Fix(r.wt, paths)
	if err != nil {
		r.logger.Warn("the lint of the paths to commit not fixed; they are committed as they are", "component", "taskdone", "task", r.task.ID, "err", err)
		return
	}
	if len(fixed) > 0 {
		r.logger.Info("the lint of the paths to commit fixed", "component", "taskdone", "task", r.task.ID, "paths", fixed)
	}
}

// changed is the paths whose content in the worktree differs from the
// commit checked out there, tracked and untracked, relative to the
// worktree's root and sorted, and which of them git does not know yet.
func (r *run) changed() (changed, untracked []string, err error) {
	tracked, err := r.git("diff", "--name-only", "--no-renames", "-z", "HEAD")
	if err != nil {
		return nil, nil, fmt.Errorf("list the changes in %s: %w", r.rel(r.wt), err)
	}
	others, err := r.git("ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, nil, fmt.Errorf("list the untracked files in %s: %w", r.rel(r.wt), err)
	}
	untracked = nulSeparated(others)
	changed = append(nulSeparated(tracked), untracked...)
	slices.Sort(changed)
	return slices.Compact(changed), untracked, nil
}

// coverage is the task's touches and those of the story's other open tasks,
// each as a path, a component's name or tag read as its path, as flai
// touches compares them.
func (r *run) coverage() (mine, others []string, err error) {
	items, err := r.o.Repo.List(false)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s's tasks to sort the changes in %s by their touches: %w", r.story.ID, r.rel(r.wt), err)
	}
	holds := workitem.NewHolds(nil, r.o.Repo.Manifest.Projects)
	mine = holds.Claim(&workitem.Item{Touches: r.task.Touches})
	story, task := workitem.CanonicalID(r.story.ID), workitem.CanonicalID(r.task.ID)
	flow := r.o.Repo.Flow()
	for _, it := range items {
		if it.Type != workitem.Task || workitem.CanonicalID(it.Parent) != story || workitem.CanonicalID(it.ID) == task || closed(flow, it.Status) {
			continue
		}
		others = append(others, holds.Claim(&workitem.Item{Touches: it.Touches})...)
	}
	return mine, others, nil
}

// closed says whether status is a state of flow of kind accepted or
// cancelled: a task no longer open, whatever the board names its state
// (ADR-0301).
func closed(flow workflow.Workflow, status string) bool {
	switch flow.Kind(status) {
	case workflow.KindAccepted, workflow.KindCancelled:
		return true
	}
	return false
}

// covers says whether an entry of touches names path or a folder above it.
func covers(touches []string, path string) bool {
	return slices.ContainsFunc(touches, func(t string) bool { return workitem.PathsOverlap(path, t) })
}

// tell messages each other story in progress or in review whose claim covers
// a path the commit changed, the shared paths included, on the conversation
// open between the two stories or a new one (S-0333). The paths sync
// regenerates are no one's business (ADR-0098, ADR-0154), and nor are the
// files of the issues folder, whose instances a rebase merges (ADR-0126,
// ADR-0334): they are dropped before the claims are read, since an empty
// claim covers every path, and a commit that changes only them tells no
// one. It runs before the sync, so
// that a sync stopped on conflicts, after which a second call has nothing to
// commit, does not lose the notice. It never stops the run: a notice that
// cannot be sent is logged and left out of Result.Told.
func (r *run) tell() error {
	r.res.Told = []Told{}
	c := r.res.Commit
	if c == nil {
		return nil
	}
	generated := issues.Generated(r.o.Repo, r.story.ID, r.o.Now)
	issuesFolder := path.Dir(issues.SummaryPath(r.o.Repo))
	paths := slices.DeleteFunc(slices.Clone(c.Paths), func(p string) bool {
		return path.Dir(p) == issuesFolder || slices.ContainsFunc(generated, func(g storygit.GeneratedFile) bool { return g.Path == p })
	})
	if len(paths) == 0 {
		return nil
	}
	items, err := r.o.Repo.List(false)
	if err != nil {
		r.logger.Warn("change notices not sent", "component", "taskdone", "task", r.task.ID, "err", err)
		return nil
	}
	for _, cov := range itemedit.CoveringIn(r.o.Repo.Flow(), items, r.o.Repo.Manifest.Projects, r.story.ID, paths) {
		conv, err := messages.Notify(r.o.Repo, messages.SendOptions{
			From: r.story.ID, To: cov.ID, Author: r.o.Agent, Text: r.notice(cov), About: cov.Paths, Now: r.o.Now(), Notice: true,
		})
		if err != nil {
			r.logger.Warn("change notice not sent", "component", "taskdone", "task", r.task.ID, "item", cov.ID, "err", err)
			continue
		}
		r.res.Told = append(r.res.Told, Told{Story: cov.ID, Title: cov.Title, Paths: cov.Paths, Conversation: conv.ID})
	}
	return nil
}

// notice is the message that tells cov's agent of the commit: the task, its
// story, the commit and its subject, the paths cov's claim covers, and what
// to do about them.
func (r *run) notice(cov itemedit.Covered) string {
	c := r.res.Commit
	paths := make([]string, len(cov.Paths))
	for i, p := range cov.Paths {
		paths[i] = code(p)
	}
	hash := abbrev(c.Hash)
	return fmt.Sprintf("%s of %s changed paths %s's claim covers.\n\n%s, %s, committed %s on %s, %s, changing %s. It reaches the main branch when %s is accepted; %s shows it until then. Reply here if it breaks your work, or adjust to it early.",
		r.task.ID, r.story.ID, cov.ID,
		r.task.ID, r.task.Title, hash, storygit.Branch(r.story.ID), code(c.Subject), strings.Join(paths, ", "),
		r.story.ID, code("git show "+hash))
}

// sync is the story's flai stream sync; a refusal or a stop on conflicts
// stops the run with how to continue. A refusal for uncommitted paths the
// commit step left, and nothing else, does not: those paths are not a
// failure (ADR-0128), and the branch is synced by the close that leaves
// nothing.
func (r *run) sync() error {
	res, err := storygit.Sync(storygit.SyncOptions{
		Runner: r.o.Runner, Repo: r.o.Repo, Story: r.story, Now: r.o.Now(),
		Files: issues.SyncFiles(r.o.Repo, r.story.ID, r.o.Runner, r.o.Now), Fix: r.o.Fix,
		Install: verify.SyncInstall(context.Background(), verify.OS{}, os.Stderr, r.logger), Again: r.again(), Job: r.o.Job, Log: r.logger,
		Merger: upgrade.SyncMerger(r.o.Runner, mainRoot(r.o.Repo), r.story.ID, r.o.Repo.WorktreePath(r.story.ID), r.o.Agent, r.o.Now, r.o.MergerCanRun),
	})
	r.res.Sync = &res
	if err != nil {
		return fmt.Errorf("sync %s onto the main branch: %w", storygit.Branch(r.story.ID), err)
	}
	switch res.Stopped {
	case "":
		return nil
	case storygit.StopUncommitted:
		if r.leftOnly(res.Uncommitted) {
			res.Continue = fmt.Sprintf("the uncommitted paths wait for the close of the open tasks that cover them; the close that leaves none syncs %s", res.Branch)
			return nil
		}
		return fmt.Errorf("the sync refused %s: it has uncommitted changes in %s; %s", res.Worktree, strings.Join(res.Uncommitted, ", "), res.Continue)
	}
	return rebaseStopped(res)
}

// rebaseStopped is the error of a sync that left a rebase waiting in the
// worktree: one it found, one it stopped on conflicts, or one git stopped
// with no path in conflict, which names what git said in place of conflicts
// (I-0272); a rebase the merger has names its rebase merge and what waits
// (ADR-0400).
func rebaseStopped(res storygit.SyncResult) error {
	switch {
	case res.Merge != nil && res.Stopped == storygit.StopRebaseInProgress:
		return fmt.Errorf("the sync refused %s: the merger has the rebase waiting there, with %s not approved yet; %s; %s", res.Worktree, orNothing(res.Conflicts), res.Merge.Line(), res.Continue)
	case res.Merge != nil:
		return fmt.Errorf("the rebase of %s onto %s stopped on conflicts in %s, which the merger has; %s; %s", res.Branch, res.Base, orNothing(res.Conflicts), res.Merge.Line(), res.Continue)
	}
	switch res.Stopped {
	case storygit.StopRebaseInProgress:
		return fmt.Errorf("the sync refused %s: a rebase waits there, unresolved on %s; %s, or %s", res.Worktree, orNothing(res.Conflicts), res.Continue, res.Abort)
	case storygit.StopGitError:
		return fmt.Errorf("the rebase of %s onto %s stopped with no path in conflict; git said: %s; %s; to abort: %s", res.Branch, res.Base, res.RebaseError, res.Continue, res.Abort)
	}
	return fmt.Errorf("the rebase of %s onto %s stopped on conflicts in %s; %s, or %s", res.Branch, res.Base, orNothing(res.Conflicts), res.Continue, res.Abort)
}

// leftOnly says whether the commit step left paths and the uncommitted paths
// a sync refused, an untracked folder named whole among them, hold nothing
// else.
func (r *run) leftOnly(uncommitted []string) bool {
	if len(r.res.Left) == 0 {
		return false
	}
	for _, p := range uncommitted {
		if !covers(r.res.Left, p) {
			return false
		}
	}
	return true
}

// move moves the task along its transition to a state of kind accepted,
// done on the baseline, under flai move's rules, with what follows it,
// unless it sits in such a state already (ADR-0301).
func (r *run) move() error {
	task, err := r.o.Repo.Get(r.task.ID)
	if err != nil {
		return fmt.Errorf("read %s to move it: %w", r.task.ID, err)
	}
	m := &Move{ID: task.ID, State: task.Status, Followed: []workitem.Followed{}, Warnings: []string{}}
	flow := r.o.Repo.Flow()
	if flow.Kind(task.Status) == workflow.KindAccepted {
		m.Skipped = true
		r.res.Move = m
		return nil
	}
	to, err := closing(flow, task)
	if err != nil {
		return err
	}
	moved, err := r.o.Repo.TransitionAll(task, to, r.o.Agent, "", r.o.Now(), false)
	if err != nil {
		return fmt.Errorf("move %s to %s: %w", task.ID, to, err)
	}
	m.State = task.Status
	if moved.Followed != nil {
		m.Followed = append(m.Followed, *moved.Followed)
	}
	m.Warnings = append(m.Warnings, moved.Warnings...)
	for _, w := range moved.Warnings {
		r.logger.Warn("workflow policy warning", "component", "workitem", "item", task.ID, "detail", w)
	}
	r.res.Move = m
	return nil
}

// closing is the state the task's first transition out of its state into a
// state of kind accepted leads to, or why there is none: the workflow gives
// a task in that state no way to close, and the error names the moves it has.
func closing(flow workflow.Workflow, task *workitem.Item) (string, error) {
	var moves []string
	for _, t := range flow.From(workitem.Task, task.Status) {
		if flow.Kind(t.To) == workflow.KindAccepted {
			return t.To, nil
		}
		moves = append(moves, t.To)
	}
	var accepted []string
	for _, s := range flow.OfKind(workflow.KindAccepted) {
		accepted = append(accepted, s.Name)
	}
	allowed := "none"
	if len(moves) > 0 {
		allowed = strings.Join(moves, ", ")
	}
	return "", fmt.Errorf("%s is %s, and the workflow has no move for a task from %s to a state of kind accepted (%s); its moves from %s: %s",
		task.ID, task.Status, task.Status, strings.Join(accepted, ", "), task.Status, allowed)
}

// log appends the log entry, or the message's subject line, or with neither
// "Closed T-nnnn: <title>" (ADR-0128), to the story's narrative and writes
// the narratives' index again.
func (r *run) log() error {
	entry := strings.TrimSpace(r.o.LogEntry)
	if entry == "" {
		entry = subject(r.o.Message)
	}
	if entry == "" {
		entry = fmt.Sprintf("Closed %s: %s", r.task.ID, r.task.Title)
	}
	now := r.o.Now()
	n, err := r.o.Repo.LogStream(r.story.ID, entry, workitem.StreamOptions{Agent: r.o.Agent, Session: r.o.Session, Now: now})
	if err != nil {
		return fmt.Errorf("log to %s's narrative: %w", r.story.ID, err)
	}
	items, err := r.o.Repo.List(false)
	if err == nil {
		err = r.o.Repo.WriteIndex(items, now)
	}
	if err != nil {
		return fmt.Errorf("write the narratives' index after logging to %s: %w", r.story.ID, err)
	}
	r.res.Log = &Log{Stream: n.Stream, Entry: entry, At: n.Updated}
	return nil
}

// touches adds the paths the commit changed that the story's branch still
// changes against the main branch (ADR-0144) and the task's touches do not
// cover to the task, and those the story's do not cover to the story, as
// flai touches --add records them; the wip folder is flai's and is left out,
// and so is each path the commit step left for another task (ADR-0128). The
// committed paths the branch no longer changes are listed in
// Touches.Unchanged. Then, with a commit or without, it narrows: it removes
// from the task's touches each file the branch does not change, and from the
// story's each of those no other open task names (ADR-0284).
func (r *run) touches() error {
	t := &Touches{Task: []string{}, Story: []string{}, Unchanged: []string{}, Overlaps: []itemedit.Overlapping{},
		Narrowed: itemedit.Narrowed{Task: []string{}, Story: []string{}}}
	r.res.Touches = t
	branch, err := r.branchChanges()
	if err != nil {
		return err
	}
	if err := r.widen(t, branch); err != nil {
		return err
	}
	n, err := itemedit.NarrowStory(itemedit.NarrowOptions{
		Repo: r.o.Repo, Story: r.story.ID, Task: r.task.ID, Tree: r.wt, Changed: branch, By: r.o.Agent, Now: r.o.Now,
	})
	t.Narrowed = n
	if err != nil {
		return fmt.Errorf("narrow the touches of %s and %s to what %s changes: %w; run %s again", r.task.ID, r.story.ID, storygit.Branch(r.story.ID), err, r.again())
	}
	return nil
}

// widen is the touches step's widening (ADR-0144): it adds the committed
// paths among branch to the task's and the story's touches, and lists the
// others in t.Unchanged. With no commit it adds nothing.
func (r *run) widen(t *Touches, branch []string) error {
	if r.res.Commit == nil {
		return nil
	}
	var paths []string
	for _, p := range r.res.Commit.Paths {
		if slices.Contains(branch, p) {
			paths = append(paths, p)
		} else {
			t.Unchanged = append(t.Unchanged, p)
		}
	}
	if len(paths) == 0 {
		return nil
	}
	w, err := itemedit.WidenStory(itemedit.WidenOptions{
		Repo: r.o.Repo, Story: r.story.ID, Task: r.task.ID, Paths: paths, By: r.o.Agent, Now: r.o.Now,
	})
	t.Task, t.Story, t.Overlaps = w.Task, w.Story, w.Overlaps
	if err != nil {
		return err
	}
	if w.Untold != nil {
		// advisory, as flai touches has it: the touches stand
		r.logger.Warn("overlap notices not sent", "component", "touches", "item", r.story.ID, "err", w.Untold)
	}
	return nil
}

// branchChanges is the paths the story's branch changes against its merge
// base with the main branch, both sides of a rename included (ADR-0144,
// ADR-0284).
func (r *run) branchChanges() ([]string, error) {
	base, err := storygit.MainBranch(r.o.Runner, mainRoot(r.o.Repo))
	if err != nil {
		return nil, fmt.Errorf("read the main branch's name in the main checkout to list what %s changes against it and widen and narrow the touches: %w; fix what git says and run %s again", storygit.Branch(r.story.ID), err, r.again())
	}
	out, err := r.git("diff", "--name-only", "--no-renames", "-z", base+"...HEAD")
	if err != nil {
		return nil, fmt.Errorf("list the paths %s changes against %s in %s to widen and narrow the touches: %w; fix what git says and run %s again", storygit.Branch(r.story.ID), base, r.rel(r.wt), err, r.again())
	}
	return nulSeparated(out), nil
}

// check runs flai check --strict on the worktree, scoped to the story as the
// close-out scopes it (ADR-0085): a finding inside the story stops the run.
// When the worktree's manifest names flai.command, that command's flai
// checks it, so that the branch's own rules check the branch (ADR-0201);
// otherwise the running flai checks it in-process.
func (r *run) check() error {
	if command := r.wtRepo.Manifest.Flai.Command; command != "" {
		return r.treeCheck(command)
	}
	res, err := check.RunScoped(r.wtRepo, r.o.Runner, r.o.Now(), r.story.ID)
	if err != nil {
		return fmt.Errorf("run flai check in %s: %w", r.rel(r.wt), err)
	}
	return r.answerCheck(newCheck(res.Findings, res.OK(true)))
}

// answerCheck records c as the check step's and stops the run when it did
// not pass.
func (r *run) answerCheck(c *Check) error {
	r.res.Check = c
	if c.Passed {
		return nil
	}
	by := ""
	if c.CheckedBy != "" {
		by = ", run by " + c.CheckedBy + ","
	}
	return fmt.Errorf("flai check --strict%s fails on %s in %s: fix them, then run %s again, which commits the fix", by, plural(len(c.Findings), "finding"), r.story.ID, r.again())
}

// maxOutput is the most of a command's output, its last bytes, that an
// error quotes.
const maxOutput = 2000

// treeCheck runs command, the manifest's flai.command, as flai check
// --strict --json scoped to the story in the worktree, and reads the result
// it prints (ADR-0201): it passes when the command exits 0, and a command
// that cannot run or prints no result stops the run with its output.
func (r *run) treeCheck(command string) error {
	path := filepath.Join(r.wt, filepath.FromSlash(command))
	args := []string{"check", "--strict", "--story", r.story.ID, "--json"}
	out, runErr := r.o.Runner.Run(r.wt, path, args...)
	res, ok := check.ResultFromOutput(out)
	if !ok {
		why := ""
		if runErr != nil {
			first, _, _ := strings.Cut(runErr.Error(), "\n")
			why = " (" + first + ")"
		}
		return fmt.Errorf("%s %s in %s, the manifest's flai.command (ADR-0201), gave no check result%s: fix the tree's flai so that it builds and runs, then run %s again; its output:\n%s",
			command, strings.Join(args, " "), r.rel(r.wt), why, r.again(), outputTail(out))
	}
	c := newCheck(res.Findings, runErr == nil)
	c.CheckedBy = r.checkedBy(command, path)
	return r.answerCheck(c)
}

// checkedBy names command, run from path, and the version its version
// --json prints; a version it cannot tell is logged, and command named
// alone.
func (r *run) checkedBy(command, path string) string {
	out, err := r.o.Runner.Run(r.wt, path, "version", "--json")
	var v struct {
		Version string `json:"version"`
	}
	raw, ok := check.JSONObject(out)
	if err == nil && ok {
		err = json.Unmarshal(raw, &v)
	}
	if err != nil || !ok || v.Version == "" {
		r.logger.Warn("the version of the tree's flai not read; the check names its command alone", "component", "taskdone", "task", r.task.ID, "command", command, "err", err)
		return command
	}
	return fmt.Sprintf("%s (flai %s)", command, v.Version)
}

// outputTail is the last maxOutput bytes of out, from a line's start, or
// "(none)" when it is empty.
func outputTail(out string) string {
	out = strings.TrimSpace(out)
	if out == "" {
		return "(none)"
	}
	if len(out) <= maxOutput {
		return out
	}
	tail := out[len(out)-maxOutput:]
	if i := strings.IndexByte(tail, '\n'); i >= 0 {
		tail = tail[i+1:]
	}
	return "…\n" + tail
}

// inbox reads the agent's inbox as the MCP tool inbox does, advancing its
// cursor, but listing only the threads on the story and its tasks and
// counting the rest (ADR-0179), and the answered threads the story's agent
// opened, when it is the caller (S-1062), and fits the result to
// ctxpack.PartLimit.
func (r *run) inbox(ctx context.Context) error {
	in, err := inbox.Read(ctx, inbox.Options{Repo: r.o.Repo, Agent: r.o.Agent, Story: r.story.ID, Own: r.story.ID, Now: r.o.Now, Runner: r.o.Runner, Version: r.o.Version, Budget: r.o.HostBudget})
	if err != nil {
		return fmt.Errorf("read %s's inbox: %w", r.o.Agent, err)
	}
	r.res.Inbox = &in
	if !r.res.Fit() {
		r.logger.Warn("task close answer over the limit", "component", "taskdone", "task", r.task.ID, "bytes", r.res.size(), "limit", ctxpack.PartLimit)
	}
	return nil
}

// Fit cuts the result's inbox, with inbox.Fit, until the whole result is at
// most ctxpack.PartLimit bytes of JSON as flai task done --json prints it,
// indented, which is never fewer bytes than the MCP tool task_done's compact
// answer (ADR-0179), and reports whether it is. Nothing but the inbox is cut;
// a result without one is left as it is.
func (r *Result) Fit() bool {
	return inbox.Fit(r.Inbox, ctxpack.PartLimit, r.size)
}

// size is how many bytes r encodes to as flai task done --json prints it.
func (r *Result) size() int {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		panic(err) // a result holds strings, numbers, and lists, which always encode
	}
	return len(data) + 1 // the encoder's newline
}

// rel is p relative to the main checkout, for messages.
func (r *run) rel(p string) string {
	if rel, err := filepath.Rel(mainRoot(r.o.Repo), p); err == nil {
		return rel
	}
	return p
}

// mainRoot is the project's main checkout.
func mainRoot(repo *workitem.Repo) string {
	if repo.MainRoot != "" {
		return repo.MainRoot
	}
	return repo.Root
}

// subject is a commit message's first line.
func subject(message string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(message), "\n")
	return strings.TrimSpace(first)
}

// abbrev is a commit's hash cut to the seven characters git shows.
func abbrev(hash string) string {
	if len(hash) > 7 {
		return hash[:7]
	}
	return hash
}

// code is s as a markdown code span, fenced with more backticks than any run
// of them in s, so that a subject or a path reads as git wrote it.
func code(s string) string {
	fence := "`"
	for strings.Contains(s, fence) {
		fence += "`"
	}
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		s = " " + s + " "
	}
	return fence + s + fence
}

// nulSeparated is git's -z output, one path ended by a NUL each, as written,
// without empty entries.
func nulSeparated(out string) []string {
	var paths []string
	for _, p := range strings.Split(out, "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	return paths
}

// orNothing joins paths for a message.
func orNothing(paths []string) string {
	if len(paths) == 0 {
		return "no path"
	}
	return strings.Join(paths, ", ")
}

// plural is n with noun, made plural unless n is one.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
