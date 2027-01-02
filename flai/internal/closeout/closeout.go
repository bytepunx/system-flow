// Package closeout is the hand-off of a story's close-out to flai serve
// (S-0546, ADR-0229): the files a story's agent writes to ask for its
// close-out as a job, and those flai serve writes to answer it and to keep the
// job's state, under the project's .flai-cache/verify/jobs. The asker, the MCP
// tool verify or flai verify --job, writes S-nnnn.request.json; flai serve
// takes it by renaming it to S-nnnn.taken.json and answers in
// S-nnnn.answer.json with the job's id, or the verdict the verify record
// holds, as the merge pass takes a merge request. The job's state is
// S-nnnn.job.json and its output S-nnnn.log; a state job's, which flai serve
// starts itself when a story enters a state whose runs name something
// (ADR-0312 §4), are S-nnnn.state.json and S-nnnn.state.log. A request
// flai serve holds while its upgrade waits for the jobs and assistant turns
// it runs to end is kept as S-nnnn.held.json until it is put back as a request (ADR-0320).
// Both sides import this package, so neither imports the other.
package closeout

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
)

// The suffixes of a story's files in the jobs folder: its request, the
// request once flai serve took it, the request flai serve holds until it
// restarts on a newer flai, flai serve's answer, the job's state, the job's
// output, and a state job's state and output, kept apart from the
// close-out's.
const (
	RequestSuffix  = ".request.json"
	TakenSuffix    = ".taken.json"
	HeldSuffix     = ".held.json"
	AnswerSuffix   = ".answer.json"
	JobSuffix      = ".job.json"
	LogSuffix      = ".log"
	StateSuffix    = ".state.json"
	StateLogSuffix = ".state.log"
)

// The verdicts of a close-out (ADR-0229 §3).
const (
	// VerdictPassed is a close-out that exited 0.
	VerdictPassed = "passed"
	// VerdictStopped is one that did not, at the step the verify record names.
	VerdictStopped = "stopped"
	// VerdictFailed is one that did not, at no step the verify record names.
	VerdictFailed = "failed"
	// VerdictInterrupted is a job flai serve was running when it stopped.
	VerdictInterrupted = "interrupted"
)

// KindResolve is the kind of a Rebase and resolve job: the story's branch
// rebased onto the main branch, then its close-out run at the rebased head,
// the story sent back to its agent only when the rebase stops on conflicts
// or a step of the close-out fails (S-0804). A close-out's kind is "".
const KindResolve = "resolve"

// KindState is the kind of a state job, which flai serve starts once for
// each entry of a story into a state whose runs name something (ADR-0312
// §4): the story's branch rebased onto the main branch, then the state's
// suites and cluster steps run, each a StateStep, the story sent back by the
// state's send-back transition when one fails. Its state is S-nnnn.state.json
// and its output S-nnnn.state.log, apart from the close-out's.
const KindState = "state"

// The ends of a resolve or state job, as its Outcome says.
const (
	// OutcomeStayed is a resolve job whose rebase was clean and whose
	// close-out passed, or whose conflicts the merger or the story's agent
	// took: the story stays in review. A lane's state job whose conflicted
	// rebase went back to review ends so too (ADR-0401 §3, §5).
	OutcomeStayed = "stayed in review"
	// OutcomeSentBack is one that sent the story back to in-progress, or a
	// state job that sent it back by its state's send-back transition.
	OutcomeSentBack = "sent back"
	// OutcomeLeft is a resolve job whose story left review while it ran:
	// flai left the story in the state it was moved to, and the job's Reason
	// names that state, who moved it there, and when.
	OutcomeLeft = "left review"
	// OutcomeStayedInState is a state job none of whose steps failed: the
	// story stays in the state, for the transition out of it.
	OutcomeStayedInState = "stayed in its state"
	// OutcomeNotSentBack is a state job a step of which failed that moved
	// nothing: the story left the state or entered it again meanwhile, the
	// state has no send-back transition, or the move was refused; its Reason
	// says which.
	OutcomeNotSentBack = "not sent back"
	// OutcomeMoved is a state job whose cluster step waited at a head the
	// story's branch moved off, which flai serve's kluster pass would never
	// deploy: it ended there, stopped at that step, moving nothing and
	// opening no thread, and the next look starts a state job for the same
	// entry at the new head (S-0923).
	OutcomeMoved = "head moved"
	// OutcomeMainMoved is a validating lane's state job that main's move,
	// since the commit its rebase ran over (Job.Base), by paths that overlap
	// the story's change ended, or that main's move refused the landing of
	// once it passed (ADR-0394 choice 6): it moved nothing, opened no thread,
	// and kept the approval, and the next look starts a state job for the
	// same entry at main's new head.
	OutcomeMainMoved = "main moved"
)

// The kinds of a state job's steps, in the order they run: the rebase, each
// suite, then the cluster's steps.
const (
	StateStepRebase  = "rebase"
	StateStepSuite   = "suite"
	StateStepKluster = "kluster"
)

// The outcomes of a state job's step.
const (
	StepPassed  = "passed"
	StepFailed  = "failed"
	StepSkipped = "skipped"
)

// StateStep is one step of a state job: the rebase, a suite, or a cluster
// step, as it starts and ends.
type StateStep struct {
	// Kind is StateStepRebase, StateStepSuite, or StateStepKluster.
	Kind string `json:"kind"`
	// Name is the step's: StepRebase, the suite's name or all, or the
	// cluster step's, deploy or checks.
	Name string `json:"name"`
	// Started is when it started; zero for one skipped.
	Started time.Time `json:"started,omitzero"`
	// Ended is when it ended, and Outcome how: StepPassed, StepFailed, or
	// StepSkipped; zero and "" until then.
	Ended   time.Time `json:"ended,omitzero"`
	Outcome string    `json:"outcome,omitempty"`
	// Reason says why it was skipped or failed, or what it ran.
	Reason string `json:"reason,omitempty"`
}

// Label is the step as a job's log and threads name it: "rebase", "suite
// <name>", "every suite", or "kluster <name>".
func (s StateStep) Label() string {
	switch {
	case s.Kind == StateStepSuite && s.Name == "all":
		return "every suite"
	case s.Kind == StateStepSuite || s.Kind == StateStepKluster:
		return s.Kind + " " + s.Name
	}
	return s.Name
}

// ErrServeNotTaking is a close-out request no flai serve took in time, where
// none is known to run for the project; ServeBusyError is one where it runs.
var ErrServeNotTaking = errors.New("flai serve is not running for this project: run the close-out script, or flai verify where the project has none, yourself")

// ServeBusyError is a close-out request that the flai serve running for the
// project did not take in time. The request is withdrawn, as with
// ErrServeNotTaking, which it does not match: the asker asks again, and does
// not run the close-out itself.
type ServeBusyError struct {
	// Story is the story asked for, PID the flai serve that runs, and Waited
	// how long it had to take the request.
	Story  string
	PID    int
	Waited time.Duration
}

// Error says that flai serve runs, that nothing runs for the request, and to
// ask again.
func (e *ServeBusyError) Error() string {
	return fmt.Sprintf("flai serve (pid %d) runs for this project but did not take the request for %s's close-out within %s: the request is withdrawn and nothing runs for it, so ask again", e.PID, e.Story, e.Waited)
}

// Request is a story's agent asking flai serve for its close-out.
type Request struct {
	// Story is the story's ID, zero padded.
	Story string `json:"story"`
	// Kind is the job asked for: KindResolve, or "" for a close-out.
	Kind string `json:"kind,omitempty"`
	// By is the agent that asks, FLAI_AGENT of the job.
	By string `json:"by"`
	// Message is the commit message the close-out commits with; "" for none.
	Message string `json:"message,omitempty"`
	// All and Fresh are flai verify's --all and --fresh.
	All   bool `json:"all,omitempty"`
	Fresh bool `json:"fresh,omitempty"`
	// Settled is the stop of the rebase waiting in the story's worktree that
	// its agent settled, set by flai serve on a close-out it takes as a rebase
	// and resolve; "" for one flai or the operator asked for. A held or
	// interrupted request keeps it, so that the job stages that stop alone,
	// never a later one (ADR-0428 §4).
	Settled string `json:"settled,omitempty"`
	// Again is a request flai serve wrote itself, asking again for the job
	// of the story that its restart interrupted (ADR-0320 §5).
	Again bool `json:"again,omitempty"`
	// At is when it was asked; Ask stamps it when zero.
	At time.Time `json:"at"`
}

// Answer is flai serve's answer to a close-out request.
type Answer struct {
	// Job is the job's id; "" when none runs for the request.
	Job   string `json:"job,omitempty"`
	Story string `json:"story"`
	// Started is whether this request started the job; false when a job of
	// the story was running and its id is answered.
	Started bool `json:"started"`
	// Recorded is an answer from the verify record: Verdict, StoppedAt,
	// Commit, and RanAt are its run's, and nothing runs.
	Recorded  bool      `json:"recorded,omitempty"`
	Verdict   string    `json:"verdict,omitempty"`
	StoppedAt string    `json:"stopped_at,omitempty"`
	Commit    string    `json:"commit,omitempty"`
	RanAt     time.Time `json:"ran_at,omitzero"`
	// Log is where the job's output is kept.
	Log string `json:"log,omitempty"`
	// Reason is why flai serve ran nothing for the request, saying what to
	// do; "" when it started a job, found one, or answered from the record.
	Reason string `json:"reason,omitempty"`
	// Held is a request flai serve keeps while its upgrade waits for the jobs
	// and assistant turns it runs to end, and starts once it has restarted, its end told by
	// a verified event (ADR-0320); Reason says so.
	Held bool `json:"held,omitempty"`
	// Actions are the operator's steps beside Reason, such as Open the
	// narrative of a story with no worktree, which the asker's refusal
	// carries (ADR-0402 § 2); Reason keeps the commands a story's agent runs.
	Actions []actions.Action `json:"actions,omitempty"`
}

// Refused reports whether flai serve ran nothing for the request and will
// not: a held request runs later, so it is not refused.
func (a Answer) Refused() bool { return a.Reason != "" && !a.Held }

// Running reports whether the answer names a job of the story that was
// running already, which the request did not start.
func (a Answer) Running() bool { return a.Job != "" && !a.Started }

// Job is the state of a story's close-out or resolve job, S-nnnn.job.json,
// or of its state job, S-nnnn.state.json.
type Job struct {
	ID    string `json:"id"`
	Story string `json:"story"`
	// Kind is the job's kind: KindResolve, KindState, or "" for a close-out.
	Kind    string `json:"kind,omitempty"`
	By      string `json:"by"`
	Message string `json:"message,omitempty"`
	All     bool   `json:"all,omitempty"`
	Fresh   bool   `json:"fresh,omitempty"`
	// Settled is the request's.
	Settled string `json:"settled,omitempty"`
	// Again is a job flai serve started from its own request, asked again
	// after its restart interrupted the story's job; such a job is not asked
	// again when it is interrupted too (ADR-0320 §5).
	Again   bool      `json:"again,omitempty"`
	Started time.Time `json:"started"`
	// ServePID and ServeStart are the PID of the flai serve that runs the
	// job and when that process started, as the system counts it, so that a
	// reader can tell a job its flai serve left running when it ended
	// (RunningJob); 0 in a job a flai serve older than S-0889 wrote, which
	// RunningJob does not count as running, and ServeStart 0 where the start
	// is not known.
	ServePID   int   `json:"serve_pid,omitempty"`
	ServeStart int64 `json:"serve_start,omitempty"`
	// Head is the worktree's head when the job's run began, written once it
	// is read, before the close-out starts; "" until then, when it could not
	// be read, and in a job written before S-0799.
	Head string `json:"head,omitempty"`
	// Ended and the rest are set once the job ended: ExitCode is the
	// close-out's, -1 when it could not run or was interrupted; Commit is
	// the worktree's head at the end; DurationMS is how long it ran.
	Ended      time.Time `json:"ended,omitzero"`
	ExitCode   *int      `json:"exit_code,omitempty"`
	Verdict    string    `json:"verdict,omitempty"`
	StoppedAt  string    `json:"stopped_at,omitempty"`
	Commit     string    `json:"commit,omitempty"`
	DurationMS int64     `json:"duration_ms,omitempty"`
	// Outcome is how a resolve job ended, OutcomeStayed, OutcomeSentBack, or
	// OutcomeLeft, or a state job, OutcomeStayedInState, OutcomeSentBack,
	// OutcomeNotSentBack, OutcomeMoved, or OutcomeMainMoved; "" for a
	// close-out, for a job while it runs, and for one interrupted.
	Outcome string `json:"outcome,omitempty"`
	// Thread is the send-back thread a resolve or state job opened; "" when
	// it sent nothing back.
	Thread string `json:"thread,omitempty"`
	// Conflicts are the paths a resolve or state job's rebase stopped on,
	// which it aborted.
	Conflicts []string `json:"conflicts,omitempty"`
	// Reason says why a resolve or state job sent the story back, or what it
	// did when the story stayed.
	Reason string `json:"reason,omitempty"`
	// State is the state a state job ran for, and Entry when the story
	// entered it, the transition's time, which keys the job: one per entry.
	State string    `json:"state,omitempty"`
	Entry time.Time `json:"entry,omitzero"`
	// Base is the commit of the main branch a validating lane's state job's
	// rebase ran over, the merge base of the rebased branch and main, from
	// which main's moves are judged while the job runs and when it lands
	// (ADR-0394 choice 6); "" for any other job, for one whose rebase did not
	// pass or ran nothing, and when git could not say it.
	Base string `json:"base,omitempty"`
	// StateSteps are a state job's steps in the order they run, each as it
	// stands.
	StateSteps []StateStep `json:"state_steps,omitempty"`
	// WaitsOn is what the running job waits on, and since when; nil while it
	// waits on nothing, once it ended, and in a job a flai older than S-0923
	// wrote, which ignores it.
	WaitsOn *JobWait `json:"waits_on,omitempty"`
}

// What a running job waits on, JobWait's Kind (S-0923).
const (
	// WaitKlusterDeploy is flai serve's kluster pass recording the deploy of
	// the story at a head.
	WaitKlusterDeploy = "kluster deploy"
	// WaitKlusterChecks is flai serve's kluster pass recording the checks
	// run of the story at a head.
	WaitKlusterChecks = "kluster checks"
)

// JobWait is what a running job waits on, and since when (S-0923).
type JobWait struct {
	// Kind is what is awaited: WaitKlusterDeploy or WaitKlusterChecks.
	Kind  string `json:"kind"`
	Story string `json:"story"`
	// Commit is the head the awaited deploy or checks run must be recorded at.
	Commit string    `json:"commit"`
	Since  time.Time `json:"since"`
	// Held is the flai release an upgrade waits on the drain to ask for while
	// the job waits, which holds the kluster pass's jobs (ADR-0320,
	// ADR-0335); "" when none.
	Held string `json:"held,omitempty"`
}

// Describe is the wait as one phrase: what, of which story, at which head,
// since when, and the upgrade that holds it, if one does.
func (w JobWait) Describe() string {
	commit := w.Commit
	if len(commit) > 12 {
		commit = commit[:12]
	}
	s := fmt.Sprintf("the %s of %s at %s since %s", w.Kind, w.Story, commit, w.Since.UTC().Format("15:04:05Z"))
	if w.Held != "" {
		s += ", held for the upgrade to flai " + w.Held
	}
	return s
}

// Running reports whether the job has not ended.
func (j Job) Running() bool { return j.Ended.IsZero() }

// RanAny reports whether a state job ran, or runs, a step rather than
// skipping every one; true for a job of any other kind.
func (j Job) RanAny() bool {
	if j.Kind != KindState {
		return true
	}
	return slices.ContainsFunc(j.StateSteps, func(s StateStep) bool { return s.Outcome != StepSkipped })
}

// The steps of a close-out as its log shows them, in the order they run,
// named as the close-out's last line names the step it stopped at; after
// StepSync the next round begins again at StepVerify (ADR-0156).
const (
	// StepVerify is flai verify, from the rebase to the last tier.
	StepVerify = "flai verify"
	// StepCommit is the commit of what is outstanding.
	StepCommit = "commit"
	// StepSyncCheck is flai verify --sync-only.
	StepSyncCheck = "the sync check"
	// StepSync is flai stream sync once main moved, before the next round.
	StepSync = "flai stream sync"
)

// The steps of a resolve job, in the order they run, as its progress lines
// name them.
const (
	// StepRebase is the rebase of the story's branch onto the main branch.
	StepRebase = "rebase"
	// StepCloseOut is the story's close-out at the rebased head.
	StepCloseOut = "close-out"
)

// ProgressEnv names the variable that, set to 1, has flai verify write a
// progress line to stderr as each of its steps and tiers starts and ends,
// for a job's log.
const ProgressEnv = "FLAI_VERIFY_PROGRESS"

// JobEnv names the variable that carries the id of the job of flai serve's
// that started the process, in every process a job starts (S-0889).
const JobEnv = "FLAI_JOB"

// The sources of the progress lines a job's log holds: flai verify's, with
// ProgressEnv set, the resolve job's own, and the state job's own.
const (
	SourceVerify  = "verify"
	SourceResolve = "resolve"
	SourceState   = "state"
)

// The kinds of what a progress line says started or ended: a step, or a
// test or lint tier.
const (
	LineStep = "step"
	LineTier = "tier"
)

// StartedLine is the progress line source writes as story's step or tier,
// by kind, named name starts at at: "<source>: <story> <at> <kind> started
// <name>", at in RFC 3339 UTC, with no newline.
func StartedLine(source, story, kind, name string, at time.Time) string {
	return fmt.Sprintf("%s: %s %s %s started %s", source, story, at.UTC().Format(time.RFC3339), kind, name)
}

// EndedLine is the progress line source writes as story's step or tier ends
// at at with outcome, one word such as passed, failed, skipped, reused, or
// queued: "<source>: <story> <at> <kind> ended <outcome> <name>", with no
// newline.
func EndedLine(source, story, kind, outcome, name string, at time.Time) string {
	return fmt.Sprintf("%s: %s %s %s ended %s %s", source, story, at.UTC().Format(time.RFC3339), kind, outcome, name)
}

// StepProgress is a step or tier of a job as its log's progress lines show
// it.
type StepProgress struct {
	Name string `json:"name"`
	// Kind is LineStep or LineTier.
	Kind string `json:"kind"`
	// Source is who ran it: SourceVerify, SourceResolve, or SourceState.
	Source string `json:"source"`
	// Started is when it started; zero for a tier that ended without
	// running, as one reused, skipped, or left to the merge queue.
	Started time.Time `json:"started,omitzero"`
	// Ended is when it ended, and Outcome how; zero and "" while it runs.
	Ended   time.Time `json:"ended,omitzero"`
	Outcome string    `json:"outcome,omitempty"`
}

// Progress is how far a story's running close-out or resolve job has got.
type Progress struct {
	// ID is the job's id.
	ID string `json:"id"`
	// Started is when the job started.
	Started time.Time `json:"started"`
	// Head is the worktree's head when its run began; "" while the job has
	// not written it yet and in a job written before S-0799.
	Head string `json:"head,omitempty"`
	// Kind is the job's kind: KindResolve, KindState, or "" for a close-out.
	Kind string `json:"kind,omitempty"`
	// Step is the step the job is on: StepRebase while a resolve job's
	// rebase runs, else the close-out's, one of StepVerify, StepCommit,
	// StepSyncCheck, and StepSync, or "" when its log cannot say.
	Step string `json:"step,omitempty"`
	// Tier is the tier running, the last its log says started and has not
	// ended; "" when none does.
	Tier string `json:"tier,omitempty"`
	// Round is the round of its close-out the job is on, and Rounds the most
	// it may run, as its log's last round line says (ADR-0330 §6); both 0
	// while it is on its first, for a job of one round says nothing of
	// rounds.
	Round  int `json:"round,omitempty"`
	Rounds int `json:"rounds,omitempty"`
}

// RoundReason is why a close-out started a round after its first, as the
// round line its log prints as the round starts says it: "the branch is
// behind main", "main moved during the run", or "main moved during the run
// and sends back <tiers> for <paths>" (ADR-0330 §5).
type RoundReason struct {
	// Round is the round it started, 2 or more.
	Round int `json:"round"`
	// Why is the round line's reason.
	Why string `json:"why"`
}

// Running is the progress of story's close-out, resolve, or state job under
// the project's cache dir (lastJob) and true while the job runs, or false with no error
// when the story has had no job or its job ended. The step, the tier, and
// the round are read from the job's log (readLog); Status gives its steps
// and each later round's why too. The step is that of the
// lines the close-out script, and flai serve's close-out of a container
// story, print as each step begins, and StepVerify throughout flai verify,
// whose own steps and tiers are the progress lines it writes with
// ProgressEnv set. Step is "" when the log has no such line yet: before the
// verify starts, when the log is not there, between a resolve job's rebase
// and its close-out, and for the whole of a close-out that is flai serve's
// own flai verify, run where the worktree has no close-out script.
func Running(cacheDir, story string) (Progress, bool, error) {
	j, ok, err := lastJob(cacheDir, story)
	if err != nil || !ok || !j.Running() {
		return Progress{}, false, err
	}
	lp, err := readJobLog(cacheDir, j)
	if err != nil {
		return Progress{}, false, err
	}
	return Progress{ID: j.ID, Started: j.Started, Head: j.Head, Kind: j.Kind, Step: lp.step, Tier: lp.tier, Round: lp.round, Rounds: lp.rounds}, true, nil
}

// JobStatus is a story's last job, running or ended, with what its log says
// of its progress and where the log is: what the dashboard follows.
type JobStatus struct {
	Job
	// Step is the step it is on, as Progress has it; for an ended job, the
	// step it was on as it ended.
	Step string `json:"step,omitempty"`
	// Tier is the tier running; "" when none does, and once the job ended.
	Tier string `json:"tier,omitempty"`
	// Steps are the steps and tiers its log's progress lines say started or
	// ended, in the order they began: by their start, or by their end for
	// one that never started.
	Steps []StepProgress `json:"steps,omitempty"`
	// Round and Rounds are as Progress has them; for an ended job, the round
	// it ended on. Both are 0 for a job of one round.
	Round  int `json:"round,omitempty"`
	Rounds int `json:"rounds,omitempty"`
	// RoundReasons are why each round after the first started, in the order
	// they ran; none for a job of one round.
	RoundReasons []RoundReason `json:"round_reasons,omitempty"`
	// Log is where the job's output is kept, LogPath.
	Log string `json:"log"`
}

// Status is story's last close-out, resolve, or state job under the
// project's cache dir (lastJob), running or ended, with its progress read
// from its log as Running reads it, and true; or false with no error when
// the story has had no job.
func Status(cacheDir, story string) (JobStatus, bool, error) {
	j, ok, err := lastJob(cacheDir, story)
	if err != nil || !ok {
		return JobStatus{}, false, err
	}
	lp, err := readJobLog(cacheDir, j)
	if err != nil {
		return JobStatus{}, false, err
	}
	st := JobStatus{Job: j, Step: lp.step, Steps: lp.steps, Round: lp.round, Rounds: lp.rounds, RoundReasons: lp.reasons, Log: JobLogPath(cacheDir, j)}
	if j.Running() {
		st.Tier = lp.tier
	}
	return st, true, nil
}

// lastJob is story's last job under the project's cache dir and true: its
// close-out or resolve job, or its state job when that started later and ran
// a step (RanAny), so that a state job that skipped every step, as one on
// the baseline's review of a project with no cluster does, never stands in
// for the close-out; false with no error when it has had neither.
func lastJob(cacheDir, story string) (Job, bool, error) {
	j, ok, err := ReadJob(cacheDir, story)
	if err != nil {
		return Job{}, false, err
	}
	s, sok, err := ReadStateJob(cacheDir, story)
	if err != nil {
		return Job{}, false, err
	}
	if sok && s.RanAny() && (!ok || s.Started.After(j.Started)) {
		return s, true, nil
	}
	return j, ok, nil
}

// RunningJob is story's job under the project's cache dir that runs now, its
// close-out or resolve job or its state job, and true; false with no error
// when neither runs. A job whose flai serve alive says has ended does not run,
// nor does one that names no flai serve (ADR-0346).
func RunningJob(cacheDir, story string, alive func(pid int, start int64) bool) (Job, bool, error) {
	for _, read := range []func(string, string) (Job, bool, error){ReadJob, ReadStateJob} {
		j, ok, err := read(cacheDir, story)
		if err != nil {
			return Job{}, false, err
		}
		// a job that names no flai serve was written by one older than
		// S-0889, which gives the job's processes no JobEnv: its own syncs
		// could not be told from another's, so it refuses none (ADR-0346)
		if ok && j.Running() && j.ServePID != 0 && alive(j.ServePID, j.ServeStart) {
			return j, true, nil
		}
	}
	return Job{}, false, nil
}

// readJobLog is what job j's log under the project's cache dir says of its
// progress; nothing when the log is not there.
func readJobLog(cacheDir string, j Job) (logProgress, error) {
	path := JobLogPath(cacheDir, j)
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return logProgress{}, nil
	case err != nil:
		return logProgress{}, fmt.Errorf("read the log of job %s at %s: %w; check that the project's .flai-cache is readable", j.ID, path, err)
	}
	return readLog(string(data), j.Story), nil
}

// logProgress is what a job's log says of its progress, as Progress has it.
type logProgress struct {
	step, tier    string
	steps         []StepProgress
	round, rounds int
	reasons       []RoundReason
}

// readLog is what story's job's log says of its progress: each progress
// line of story's, in order, a step or tier begun by its start, or by its
// end when it has none open of its source, kind, and name; the tier running,
// the last begun that has not ended; the step, StepRebase while a resolve
// or state job's rebase runs, StepSync once a round line says the next round
// syncs, whatever its why, else as the close-out's other lines say
// (stepAfter); and the round, the rounds, and each later round's why, from
// the round lines (roundLine).
func readLog(log, story string) logProgress {
	var p logProgress
	rebasing := false
	for line := range strings.Lines(log) {
		line = strings.TrimRight(line, "\r\n")
		if r, rounds, ok := roundLine(line, story); ok {
			p.step, p.round, p.rounds = StepSync, r.Round, rounds
			p.reasons = append(p.reasons, r)
			continue
		}
		m, ok := parseLine(line, story)
		if !ok {
			p.step = stepAfter(p.step, line, story)
			continue
		}
		p.add(m)
		if (m.Source == SourceResolve || m.Source == SourceState) && m.Kind == LineStep && m.Name == StepRebase {
			rebasing = m.Ended.IsZero()
		}
	}
	if rebasing {
		p.step = StepRebase
	}
	for _, s := range slices.Backward(p.steps) {
		if s.Kind == LineTier && !s.Started.IsZero() && s.Ended.IsZero() {
			p.tier = s.Name
			break
		}
	}
	return p
}

// add puts the step or tier a progress line says started or ended on p: a
// start begins one; an end ends the last of its source, kind, and name that
// is open, or begins one that ended without a start.
func (p *logProgress) add(m StepProgress) {
	if m.Ended.IsZero() {
		p.steps = append(p.steps, m)
		return
	}
	for i := len(p.steps) - 1; i >= 0; i-- {
		s := &p.steps[i]
		if s.Ended.IsZero() && s.Source == m.Source && s.Kind == m.Kind && s.Name == m.Name {
			s.Ended, s.Outcome = m.Ended, m.Outcome
			return
		}
	}
	p.steps = append(p.steps, m)
}

// parseLine reads a progress line of story's, as StartedLine and EndedLine
// write it, into the step or tier it says started, with Started set, or
// ended, with Ended and Outcome set; false for any other line.
func parseLine(line, story string) (StepProgress, bool) {
	source, rest, ok := strings.Cut(line, ": ")
	if !ok || (source != SourceVerify && source != SourceResolve && source != SourceState) {
		return StepProgress{}, false
	}
	f := strings.SplitN(rest, " ", 5)
	if len(f) < 5 || f[0] != story || (f[2] != LineStep && f[2] != LineTier) {
		return StepProgress{}, false
	}
	at, err := time.Parse(time.RFC3339, f[1])
	if err != nil {
		return StepProgress{}, false
	}
	s := StepProgress{Kind: f[2], Source: source}
	switch f[3] {
	case "started":
		s.Name, s.Started = f[4], at
	case "ended":
		s.Outcome, s.Name, _ = strings.Cut(f[4], " ")
		s.Ended = at
	default:
		return StepProgress{}, false
	}
	return s, s.Name != "" && (s.Ended.IsZero() || s.Outcome != "")
}

// roundLine reads a round line of story's close-out, as the close-out
// script's sync_round and flai serve's close-out of a container story print
// it as a round after the first starts, "close-out: <why>; flai stream sync
// <story> (round N of M)" (ADR-0330 §5), into the round it starts with its
// why, and M, the most the close-out may run; false for any other line. The
// why is all before the last "; flai stream sync <story> (round ", so that a
// why naming tiers and paths may hold "; " itself.
func roundLine(line, story string) (RoundReason, int, bool) {
	rest, ok := strings.CutPrefix(line, "close-out: ")
	if !ok {
		return RoundReason{}, 0, false
	}
	sync := "; flai stream sync " + story + " (round "
	i := strings.LastIndex(rest, sync)
	if i <= 0 {
		return RoundReason{}, 0, false
	}
	counts, ok := strings.CutSuffix(rest[i+len(sync):], ")")
	if !ok {
		return RoundReason{}, 0, false
	}
	n, m, ok := strings.Cut(counts, " of ")
	if !ok {
		return RoundReason{}, 0, false
	}
	round, err := strconv.Atoi(n)
	if err != nil {
		return RoundReason{}, 0, false
	}
	rounds, err := strconv.Atoi(m)
	if err != nil || round < 2 || rounds < round {
		return RoundReason{}, 0, false
	}
	return RoundReason{Round: round, Why: rest[:i]}, rounds, true
}

// stepAfter is the step story's close-out is on after line of its log, from
// step before it: the step a line that begins one names, StepCommit once
// flai verify said it passed every step, or step when line says neither. A
// round line, the sync's, is readLog's (roundLine).
func stepAfter(step, line, story string) string {
	switch {
	case strings.HasPrefix(line, "close-out: flai verify "+story+" --sync-only"):
		return StepSyncCheck
	case strings.HasPrefix(line, "close-out: flai verify "+story+" "):
		return StepVerify
	case line == "close-out: commit":
		return StepCommit
	case step == StepVerify && strings.HasPrefix(line, "verify: "+story+" passed every step"):
		// the commit logs a line only when something is outstanding
		return StepCommit
	}
	return step
}

// Wait is how long Ask waits for flai serve.
type Wait struct {
	// Take is how long flai serve has to take the request: 10s.
	Take time.Duration
	// Answer is how long it has to answer once it took it: 10s.
	Answer time.Duration
	// Poll is how often the files are looked at: 250ms.
	Poll time.Duration
	// Serving says whether flai serve runs for the project, and as which
	// process, when it did not take the request in time: the caller reads
	// flai serve's state, which this package does not. nil, or false, which
	// is also the answer of a caller that cannot tell, has Ask say that flai
	// serve is not running.
	Serving func() (pid int, ok bool)
}

func (w Wait) orDefaults() Wait {
	if w.Take <= 0 {
		w.Take = 10 * time.Second
	}
	if w.Answer <= 0 {
		w.Answer = 10 * time.Second
	}
	if w.Poll <= 0 {
		w.Poll = 250 * time.Millisecond
	}
	return w
}

// Dir is where close-out requests, answers, jobs, and logs are, under the
// project's cache dir.
func Dir(cacheDir string) string { return filepath.Join(cacheDir, "verify", "jobs") }

// File is story's file of the given suffix in dir, the jobs folder.
func File(dir, story, suffix string) string { return filepath.Join(dir, story+suffix) }

// LogPath is where the output of story's close-out job is kept, under the
// project's cache dir.
func LogPath(cacheDir, story string) string { return File(Dir(cacheDir), story, LogSuffix) }

// JobLogPath is where the output of job j is kept, under the project's cache
// dir: LogPath, or a state job's S-nnnn.state.log.
func JobLogPath(cacheDir string, j Job) string {
	if j.Kind == KindState {
		return File(Dir(cacheDir), j.Story, StateLogSuffix)
	}
	return LogPath(cacheDir, j.Story)
}

// Ask asks flai serve for req.Story's close-out and waits for its answer:
// the job's id, or the verdict the verify record holds. A request flai serve
// does not take within w.Take is withdrawn, and the error is a
// ServeBusyError when w.Serving says flai serve runs for the project, and
// wraps ErrServeNotTaking otherwise; one it took but did not answer within
// w.Answer is an error saying where to look.
func Ask(ctx context.Context, cacheDir string, req Request, w Wait) (Answer, error) {
	w = w.orDefaults()
	if req.At.IsZero() {
		req.At = time.Now().UTC()
	}
	dir := Dir(cacheDir)
	request, taken, answer := File(dir, req.Story, RequestSuffix), File(dir, req.Story, TakenSuffix), File(dir, req.Story, AnswerSuffix)
	for _, stale := range []string{answer, taken} {
		if err := os.Remove(stale); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return Answer{}, fmt.Errorf("remove the stale %s before asking flai serve for %s's close-out: %w; check that the project's .flai-cache is writable", stale, req.Story, err)
		}
	}
	data, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		return Answer{}, fmt.Errorf("write the request for %s's close-out: %w", req.Story, err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Answer{}, fmt.Errorf("write the request for %s's close-out: %w; check that the project's .flai-cache is writable", req.Story, err)
	}
	if err := atomicfile.WriteFile(request, append(data, '\n'), 0o644); err != nil {
		return Answer{}, fmt.Errorf("write the request for %s's close-out at %s: %w; check that the project's .flai-cache is writable", req.Story, request, err)
	}
	asked := time.Now()
	var tookAt time.Time
	tick := time.NewTicker(w.Poll)
	defer tick.Stop()
	for {
		if a, ok, err := readAnswer(answer, req.Story); err != nil || ok {
			_ = os.Remove(answer)
			_ = os.Remove(taken)
			return a, err
		}
		switch {
		case tookAt.IsZero() && !exists(request):
			tookAt = time.Now()
		case tookAt.IsZero() && time.Since(asked) >= w.Take:
			if err := os.Remove(request); err == nil {
				if w.Serving != nil {
					if pid, ok := w.Serving(); ok {
						return Answer{}, &ServeBusyError{Story: req.Story, PID: pid, Waited: w.Take}
					}
				}
				return Answer{}, fmt.Errorf("flai serve did not take the request for %s's close-out within %s, so nothing runs: %w", req.Story, w.Take, ErrServeNotTaking)
			}
			tookAt = time.Now() // taken as the wait ran out
		case !tookAt.IsZero() && time.Since(tookAt) >= w.Answer:
			return Answer{}, fmt.Errorf("flai serve took the request for %s's close-out but did not answer within %s; its log says why, and a job it started ends with a verified event", req.Story, w.Answer)
		}
		select {
		case <-ctx.Done():
			if tookAt.IsZero() && os.Remove(request) == nil {
				return Answer{}, fmt.Errorf("stopped waiting for flai serve to take the request for %s's close-out, and withdrew it: %w", req.Story, ctx.Err())
			}
			return Answer{}, fmt.Errorf("stopped waiting for flai serve's answer to the request for %s's close-out, which it took: %w; a job it started ends with a verified event", req.Story, ctx.Err())
		case <-tick.C:
		}
	}
}

// exists reports whether path names a file or folder that can be seen.
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// readAnswer is the answer at path, and false with no error while there is none.
func readAnswer(path, story string) (Answer, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Answer{}, false, nil
	}
	if err != nil {
		return Answer{}, false, fmt.Errorf("read flai serve's answer to the request for %s's close-out at %s: %w; check that the project's .flai-cache is readable", story, path, err)
	}
	var a Answer
	if err := json.Unmarshal(data, &a); err != nil {
		return Answer{}, false, fmt.Errorf("read flai serve's answer to the request for %s's close-out at %s: %w; ask again, and a job running is answered, not started twice", story, path, err)
	}
	return a, true, nil
}

// WriteAnswer writes a in dir, the jobs folder, where the asker waits for it.
func WriteAnswer(dir string, a Answer) error {
	path := File(dir, a.Story, AnswerSuffix)
	data, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return fmt.Errorf("answer the request for %s's close-out: %w", a.Story, err)
	}
	if err := atomicfile.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("answer the request for %s's close-out at %s: %w; check that the project's .flai-cache is writable", a.Story, path, err)
	}
	return nil
}

// ReadJob is story's close-out job under the project's cache dir and true,
// or false with no error when it has had none.
func ReadJob(cacheDir, story string) (Job, bool, error) {
	return ReadJobAt(File(Dir(cacheDir), story, JobSuffix))
}

// ReadStateJob is story's last state job under the project's cache dir and
// true, or false with no error when it has had none.
func ReadStateJob(cacheDir, story string) (Job, bool, error) {
	return ReadJobAt(File(Dir(cacheDir), story, StateSuffix))
}

// ReadJobAt is the close-out job whose state is at path and true, or false
// with no error when there is none.
func ReadJobAt(path string) (Job, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("read the close-out job at %s: %w; check that the project's .flai-cache is readable", path, err)
	}
	var j Job
	if err := json.Unmarshal(data, &j); err != nil {
		return Job{}, false, fmt.Errorf("read the close-out job at %s: %w; delete it and ask for the close-out again", path, err)
	}
	return j, true, nil
}

// WriteJob writes j's state in dir, the jobs folder, in one step: to
// S-nnnn.job.json, or a state job's to S-nnnn.state.json.
func WriteJob(dir string, j Job) error {
	suffix := JobSuffix
	if j.Kind == KindState {
		suffix = StateSuffix
	}
	path := File(dir, j.Story, suffix)
	data, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return fmt.Errorf("write the state of close-out job %s: %w", j.ID, err)
	}
	if err := atomicfile.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write the state of close-out job %s at %s: %w; check that the project's .flai-cache is writable", j.ID, path, err)
	}
	return nil
}
