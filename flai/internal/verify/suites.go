package verify

import (
	"fmt"
	"slices"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// NeededSuites are the suites a story in state needs its close-out to run:
// those the verify of each transition w lets a story take out of state
// lists, each once, in file order (ADR-0312 §2). Nil is every suite: when
// one of those transitions gives verify: all, and when none gives verify,
// so that a workflow that names no suite for them runs what it runs today.
// A workflow file that gives none of ADR-0312's keys reads as the
// baseline's (Workflow.UsesSuiteKeys, D-0669), whose move to review gives
// verify: all.
func NeededSuites(w workflow.Workflow, state string) []string {
	if !w.UsesSuiteKeys() {
		w = workflow.Baseline()
	}
	var names []string
	for _, t := range w.From(workitem.Story, state) {
		if t.Verify == nil {
			continue
		}
		if t.Verify.Suites.All {
			return nil
		}
		for _, name := range t.Verify.Suites.Names {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

// StorySuites are the suites the close-out of story runs: NeededSuites of
// the project's workflow at the state the story is in; nil is every suite.
// It refuses an ID that names no story of the project.
func StorySuites(project *workitem.Repo, story string) ([]string, error) {
	it, err := project.Get(story)
	if err != nil {
		return nil, fmt.Errorf("find the suites %s's close-out runs: %w; name a story of this project", story, err)
	}
	if it.Type != workitem.Story {
		return nil, fmt.Errorf("find the suites %s's close-out runs: it is a %s; name a story (S-nnnn)", it.ID, it.Type)
	}
	return NeededSuites(project.Flow(), it.Status), nil
}

// LeftSuites are the suites a story in state needs that its close-out leaves
// to the merge queue's batch for a claim and changed paths these, while
// batches says the queue can batch (ADR-0359 §2): those the when of the verify
// of the transitions out of state conditions (Workflow.WhenFrom) and that
// neither the claim nor a changed path matches a pattern of, sorted by name.
// The close-out records their tiers queued, as it records a queue tier's
// (WithWhen). Nil while the queue cannot batch, when every suite the verify
// names is needed, and for a workflow that gives no when.
func LeftSuites(w workflow.Workflow, state string, claim, changed []string, batches bool) []string {
	if !batches {
		return nil
	}
	_, left := workflow.SplitWhen(w.WhenFrom(workitem.Story, state), claim, changed)
	return left
}

// StoryClaim is the claim of the story id, as Holds.Claim reads it from the
// project's items (ADR-0096): its touches, each folder narrowed to its tasks'
// touches inside it, and its open tasks' touches, which a verify's when and
// a queue tier's match with the paths its branch changed (ADR-0233,
// ADR-0359 §2). It is none when the items cannot be read or do not hold the
// story, so that the changed paths alone decide.
func StoryClaim(project *workitem.Repo, id string) []string {
	items, err := project.List(false)
	if err != nil {
		return nil
	}
	for _, it := range items {
		if it.Type == workitem.Story && it.ID == id {
			return workitem.NewHoldsIn(project.Flow(), items, project.Manifest.Projects).Claim(it)
		}
	}
	return nil
}
