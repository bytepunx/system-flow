package hostapi

import (
	"log/slog"
	"path/filepath"
	"slices"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/checksstate"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// boardRebase sets Rebase on each story card in a state of kind active or
// waiting, in progress or in review on the baseline, to the step of rebase
// and resolve the story is on (cardRebase), so that its card can say it
// (S-0867), and CloseOut to its own close-out job while that runs
// (cardCloseOut, S-0874), and Deploy and Checks to its running deploy and
// checks run (cardDeploy, cardChecks, ADR-0357 §1), and LaneStep, on a story
// in the workflow's validating lane, to the step of its state job it is on
// (cardLaneStep, S-1013). It reads each story's job records, a running job's
// log, the thread of a rebase and resolve job that sent its story back, and
// its checks state, and the project's kluster job and its namespace's record
// once for every card; a card in any other state is not read.
func boardRebase(repo *workitem.Repo, v *workitem.BoardView) {
	wf := repo.Flow()
	lane, hasLane := wf.Lane(workflow.TypeStory)
	root := filepath.Dir(repo.CacheDir())
	deployNS, deploy := runningDeploy(root)
	open := func(id string) bool {
		th, err := threads.Get(repo, id)
		if err != nil {
			slog.Default().Warn("the thread a rebase and resolve job sent its story back on not read; the card's rebase step left out", "component", "hostapi", "thread", id, "err", err)
			return false
		}
		return th.Open()
	}
	for st, col := range v.Columns {
		if !activeOrWaiting(wf, st) {
			continue
		}
		active := wf.Kind(st) == workflow.KindActive
		for i := range col {
			if col[i].Type == workitem.Story {
				col[i].Rebase = cardRebase(repo.CacheDir(), col[i].ID, active, open)
				col[i].CloseOut = cardCloseOut(repo.CacheDir(), col[i].ID)
				col[i].Deploy = cardDeploy(deployNS, deploy, col[i].ID)
				col[i].Checks = cardChecks(root, col[i].ID)
				if hasLane && st == lane.State {
					col[i].LaneStep = cardLaneStep(repo.CacheDir(), col[i])
				}
			}
		}
	}
}

// cardRebase is the step of rebase and resolve story is on, from its job
// records under the project's cache dir, or nil when it is on none:
//
//   - a rebase and resolve job running gives RebaseRebasing until its log
//     says its close-out started, then RebaseClosingOut with the tier
//     running and the round and rounds (runningResolve);
//   - a state job running its rebase step, as its record says, gives
//     RebaseRebasing (ADR-0312 §4); its later steps are not a close-out;
//   - a story active, in progress on the baseline, whose last rebase and
//     resolve job sent it back on a thread that threadOpen says is still
//     open gives RebaseResolvingConflicts when the job's rebase stopped on
//     conflicts, else RebaseFixing with the tier or step it stopped at.
//
// Only a running rebase and resolve job's log is read.
func cardRebase(cacheDir, story string, active bool, threadOpen func(id string) bool) *workitem.CardRebase {
	j, ok, err := closeout.ReadJob(cacheDir, story)
	if err != nil {
		warnRebase(story, err)
		return nil
	}
	resolve := ok && j.Kind == closeout.KindResolve
	if resolve && j.Running() {
		if r := runningResolve(cacheDir, story, j.ID); r != nil {
			return r
		}
	}
	s, ok, err := closeout.ReadStateJob(cacheDir, story)
	if err != nil {
		warnRebase(story, err)
		return nil
	}
	if ok && s.Running() && slices.ContainsFunc(s.StateSteps, func(st closeout.StateStep) bool {
		return st.Kind == closeout.StateStepRebase && !st.Started.IsZero() && st.Ended.IsZero()
	}) {
		return &workitem.CardRebase{Step: workitem.RebaseRebasing, Job: s.ID}
	}
	if !resolve || !active || j.Running() || j.Outcome != closeout.OutcomeSentBack || j.Thread == "" || !threadOpen(j.Thread) {
		return nil
	}
	if len(j.Conflicts) > 0 {
		return &workitem.CardRebase{Step: workitem.RebaseResolvingConflicts, Job: j.ID}
	}
	return &workitem.CardRebase{Step: workitem.RebaseFixing, Tier: j.StoppedAt, Job: j.ID}
}

// cardLaneStep is the step of its validating lane's state job that c, a
// story card in the lane, is on, from the story's last state job under the
// project's cache dir, when that job is of c's entry into the lane, its state
// c's status and its entry c's EnteredAt (S-1013):
//
//   - a job running gives the step that has started and not ended, with when
//     it started: LaneRebase for the rebase, LaneSuites with the suite's name
//     for a suite, and LaneCluster with deploy or checks for a cluster step;
//   - a job that passed, ending as closeout.OutcomeStayedInState, gives
//     LaneLanding, since the story is still in the lane;
//   - a job that main's move ended (closeout.OutcomeMainMoved, ADR-0397 §4),
//     which kept the approval, gives LaneRestarting until flai serve starts
//     the next job for the same entry;
//
// with when the job ended for the last two. A job of an earlier entry or of
// another state, a running job between steps, one that ended any other way,
// and no job give nil.
func cardLaneStep(cacheDir string, c workitem.BoardCard) *workitem.CardLaneStep {
	j, ok, err := closeout.ReadStateJob(cacheDir, c.ID)
	if err != nil {
		slog.Default().Warn("the story's state job not read; the card's lane step left out", "component", "hostapi", "story", c.ID, "err", err)
		return nil
	}
	if !ok || j.State != c.Status || j.Entry.IsZero() || j.Entry.UTC().Format(workitem.TimeFormat) != c.EnteredAt {
		return nil
	}
	if !j.Running() {
		step := ""
		switch {
		case j.Verdict == closeout.VerdictPassed && j.Outcome == closeout.OutcomeStayedInState:
			step = workitem.LaneLanding
		case j.Outcome == closeout.OutcomeMainMoved:
			step = workitem.LaneRestarting
		default:
			return nil
		}
		return &workitem.CardLaneStep{Step: step, Job: j.ID, Started: j.Ended.UTC().Format(time.RFC3339)}
	}
	at := slices.IndexFunc(j.StateSteps, func(s closeout.StateStep) bool { return !s.Started.IsZero() && s.Ended.IsZero() })
	if at < 0 {
		return nil
	}
	s := j.StateSteps[at]
	out := &workitem.CardLaneStep{Job: j.ID, Started: s.Started.UTC().Format(time.RFC3339)}
	switch s.Kind {
	case closeout.StateStepRebase:
		out.Step = workitem.LaneRebase
	case closeout.StateStepSuite:
		out.Step, out.Name = workitem.LaneSuites, s.Name
	case closeout.StateStepKluster:
		out.Step, out.Name = workitem.LaneCluster, s.Name
	default:
		return nil
	}
	return out
}

// runningResolve is the step of story's running rebase and resolve job id,
// as closeout.Status reads it from its log: RebaseClosingOut, with the tier
// running and the round and rounds, once the log says the job's close-out
// started, else RebaseRebasing; nil when Status answers another job, a state
// job that started after it, or cannot read it.
func runningResolve(cacheDir, story, id string) *workitem.CardRebase {
	st, ok, err := closeout.Status(cacheDir, story)
	if err != nil {
		warnRebase(story, err)
		return nil
	}
	if !ok || st.ID != id {
		return nil
	}
	if !slices.ContainsFunc(st.Steps, func(s closeout.StepProgress) bool {
		return s.Source == closeout.SourceResolve && s.Kind == closeout.LineStep && s.Name == closeout.StepCloseOut
	}) {
		return &workitem.CardRebase{Step: workitem.RebaseRebasing, Job: id}
	}
	return &workitem.CardRebase{Step: workitem.RebaseClosingOut, Tier: st.Tier, Round: st.Round, Rounds: st.Rounds, Job: id}
}

// cardCloseOut is story's own close-out job, of kind "", while it runs, with
// the tier its log says runs when closeout.Status answers that job; nil when
// its job is of another kind, has ended, or cannot be read. A rebase and
// resolve job's close-out is its card's Rebase, not this.
func cardCloseOut(cacheDir, story string) *workitem.CardCloseOut {
	j, ok, err := closeout.ReadJob(cacheDir, story)
	if err != nil {
		warnCloseOut(story, err)
		return nil
	}
	if !ok || j.Kind != "" || !j.Running() {
		return nil
	}
	c := &workitem.CardCloseOut{Job: j.ID}
	st, ok, err := closeout.Status(cacheDir, story)
	if err != nil {
		warnCloseOut(story, err)
		return c
	}
	if ok && st.ID == j.ID {
		c.Tier = st.Tier
	}
	return c
}

// runningDeploy is the project's running kluster job, as kluster.Running
// names it in the folder .flai-cache/kluster of its main checkout root, when
// it is a deploy: its namespace, and its card's step and start. The step is
// the one its namespace's record says runs, "" before the first starts or
// when the record cannot be read. Any other job, a teardown or a promotion,
// and no job give "" and nil.
func runningDeploy(root string) (string, *workitem.CardJob) {
	j, ok := kluster.Running(root)
	if !ok || j.Kind != kluster.KindDeploy || j.Namespace == "" {
		return "", nil
	}
	c := &workitem.CardJob{Started: j.StartedAt.UTC().Format(time.RFC3339)}
	r, ok, err := kluster.ReadRecord(root, j.Namespace)
	if err != nil {
		slog.Default().Warn("the running deploy's record not read; the card's deploy step left out", "component", "hostapi", "namespace", j.Namespace, "err", err)
		return j.Namespace, c
	}
	if ok && r.Outcome == kluster.OutcomeRunning {
		if at := slices.IndexFunc(r.Steps, func(s kluster.Step) bool { return s.Outcome == kluster.OutcomeRunning }); at >= 0 {
			c.Step = r.Steps[at].Name
		}
	}
	return j.Namespace, c
}

// cardDeploy is story's running deploy, deploy, when ns, the namespace it
// deploys, is story's (kluster.StoryNamespace); nil for any other story, or
// when no deploy runs.
func cardDeploy(ns string, deploy *workitem.CardJob, story string) *workitem.CardJob {
	if deploy == nil {
		return nil
	}
	if own, err := kluster.StoryNamespace(story); err != nil || own != ns {
		return nil
	}
	c := *deploy
	return &c
}

// cardChecks is story's checks run while it runs (checksstate.Run.Live), the
// check that runs and the run's start, from its state in the project whose
// main checkout is root; nil when none runs, or its process died with its
// state still saying running.
func cardChecks(root, story string) *workitem.CardJob {
	run, ok := checksstate.Read(root, story)
	if !ok || !run.Live() {
		return nil
	}
	return &workitem.CardJob{Step: run.Current, Started: run.Started}
}

// warnCloseOut logs that story's close-out job or its log could not be read,
// so its card says no close-out or no tier.
func warnCloseOut(story string, err error) {
	slog.Default().Warn("the story's close-out job not read; the card's close-out or its tier left out", "component", "hostapi", "story", story, "err", err)
}

// warnRebase logs that story's job records could not be read, so its card
// says no rebase step.
func warnRebase(story string, err error) {
	slog.Default().Warn("the story's rebase and resolve job not read; the card's rebase step left out", "component", "hostapi", "story", story, "err", err)
}
