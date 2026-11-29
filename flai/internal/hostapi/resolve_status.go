package hostapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// resolveStatusAnswer is resolve.status's answer: the story, and its last
// close-out, rebase and resolve, or state job, left out when it has had none.
type resolveStatusAnswer struct {
	ID  string           `json:"id"`
	Job *resolveJobState `json:"job,omitempty"`
}

// resolveJobState is a story's last job as resolve.status answers it: the
// job's fields, its step, tier, steps, and log as closeout.Status reads
// them, with the round of a close-out or resolve job, its rounds, and its
// round_reasons, why each round after the first started (ADR-0330 §6), and
// whether it is running. A state job's fields carry the state it
// runs for, its entry, and its state_steps as the job records them, each
// with its start, end, outcome, and reason, a skipped cluster step's among
// them (ADR-0312 §4, §5).
type resolveJobState struct {
	closeout.JobStatus
	Running bool `json:"running"`
}

// resolveStatus answers resolve.status in flai serve's process (S-0804):
// story's last close-out, rebase and resolve, or state job (S-0810) under
// the project's .flai-cache/verify/jobs, running or ended, as closeout.Status
// reads it with its progress from its log, which the review page follows
// while the job runs and shows once it ended; with no job, the story alone.
// A state job's step is read from its record rather than its log
// (resolveStateStepOn), so that it names its suites and cluster steps as
// well as its rebase. It runs nothing and records nothing.
func resolveStatus(ctx context.Context, _ Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	id, e := verifyStatusOf(raw)
	if e != nil {
		return nil, e
	}
	return answer(ctx, p, "resolve.status", func(_ execx.Runner, repo *workitem.Repo, _ *slog.Logger) (any, error) {
		if it, err := repo.Get(id); err == nil {
			id = it.ID
		}
		st, ok, err := closeout.Status(repo.CacheDir(), id)
		if err != nil || !ok {
			return resolveStatusAnswer{ID: id}, err
		}
		if on, ok := resolveStateStepOn(st.Job); ok {
			st.Step = on
		}
		return resolveStatusAnswer{ID: id, Job: &resolveJobState{JobStatus: st, Running: st.Running()}}, nil
	})
}

// resolveStateStepOn is the step state job j is on, as StateStep.Label
// names it, and true: the step its record says started and has not ended,
// which for a job interrupted is the one it was on when flai serve stopped,
// else the step it stopped at. It is false for a job that passed and for a
// job of any other kind, whose step its log says.
func resolveStateStepOn(j closeout.Job) (string, bool) {
	if j.Kind != closeout.KindState {
		return "", false
	}
	if i := slices.IndexFunc(j.StateSteps, func(s closeout.StateStep) bool { return !s.Started.IsZero() && s.Ended.IsZero() }); i >= 0 {
		return j.StateSteps[i].Label(), true
	}
	return j.StoppedAt, j.StoppedAt != ""
}
