package upgrade

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
)

// SyncMerger is the storygit.Merger through which a sync of story's branch,
// in its worktree, hands a stop on conflicts to the merger and continues the
// rebase once every file of story's rebase merge in the main checkout at
// root is approved (ADR-0400). canRun says whether the merger can run now,
// and why not; nil cannot, so every stop stays the agent's. by records who
// recorded a stop, and now dates it.
func SyncMerger(r execx.Runner, root, story, worktree, by string, now func() time.Time, canRun func() (bool, string)) *storygit.Merger {
	if now == nil {
		now = time.Now
	}
	if canRun == nil {
		canRun = func() (bool, string) {
			return false, "nothing here can tell whether the merger can run, so the agent resolves the stop"
		}
	}
	return &storygit.Merger{
		CanRun: canRun,
		Record: func() (storygit.MergeState, error) {
			m, err := RecordRebase(RebaseOptions{Runner: r, Root: root, Story: story, Worktree: worktree, By: by, Now: now()})
			if err != nil {
				return storygit.MergeState{}, err
			}
			return mergeState(m), nil
		},
		Open: func() (storygit.MergeState, bool, error) {
			// read without the lock first, so that a sync of a story with no
			// merge leaves no lock file behind
			if _, err := LoadRebase(root, story); errors.Is(err, ErrNoRebaseMerge) {
				return storygit.MergeState{}, false, nil
			} else if err != nil {
				return storygit.MergeState{}, false, err
			}
			if _, _, err := AllApproved(RebaseStore(root, story)); errors.Is(err, ErrNoRebaseMerge) {
				return storygit.MergeState{}, false, nil
			} else if err != nil {
				return storygit.MergeState{}, false, err
			}
			m, err := LoadRebase(root, story)
			if errors.Is(err, ErrNoRebaseMerge) {
				return storygit.MergeState{}, false, nil
			}
			if err != nil {
				return storygit.MergeState{}, false, err
			}
			return mergeState(m), true, nil
		},
		Stage: func() error {
			_, err := StageRebase(r, root, story)
			return err
		},
		Finish: func(outcome string) error {
			_, err := FinishRebase(root, story, outcome, now())
			if errors.Is(err, ErrNoRebaseMerge) {
				return nil
			}
			return err
		},
	}
}

// mergeState is what a sync reads of m.
func mergeState(m *RebaseMerge) storygit.MergeState {
	st := storygit.MergeState{Round: m.Round, Main: m.Main, Pending: m.Pending()}
	for _, f := range m.Files {
		st.Files = append(st.Files, f.Path)
	}
	return st
}

// Report is m as a sync's result and a send back name it (ADR-0400 §5);
// recorded says whether the caller recorded the stop, rather than found the
// merge open.
func (m *RebaseMerge) Report(recorded bool) *storygit.MergeReport {
	st := mergeState(m)
	files, pending := st.Files, st.Pending
	if files == nil {
		files = []string{}
	}
	if pending == nil {
		pending = []string{}
	}
	return &storygit.MergeReport{Story: m.Story, Round: m.Round, Recorded: recorded, Files: files, Pending: pending, Status: storygit.MergeStatus(m.Story)}
}

// Waits says what of m waits: its round, its files not approved yet out of
// all of them, and the command that shows them, as the send backs of the
// places that hand a stop to the merger name it (ADR-0400 §5).
func (m *RebaseMerge) Waits() string {
	pending := m.Pending()
	waits := "every file is approved"
	if len(pending) > 0 {
		waits = fmt.Sprintf("%d of %d files wait: %s", len(pending), len(m.Files), strings.Join(pending, ", "))
	}
	return fmt.Sprintf("%s's rebase merge, round %d, %s; %s shows them", m.Story, m.Round, waits, storygit.MergeStatus(m.Story))
}
