package check

import (
	"fmt"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gitver"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// RunScoped runs the check on repo as flai check does: with the findings of
// the installed git's version, of the agent image docker has or lacks, and of
// a host-wide checks list the host's configuration still holds, with an
// unknown field of a work item that the project's own flai knows advisory
// (PendingFields), and, given stories, each finding outside what every one of
// them owns or changes marked a note (ADR-0085). Given none, every finding
// counts.
func RunScoped(repo *workitem.Repo, r execx.Runner, now time.Time, stories ...string) (*Result, error) {
	res, err := Run(repo, now)
	if err != nil {
		return nil, err
	}
	// A field only main's flai or the item's own story's knows (ADR-0424).
	PendingFields(res, repo, r)
	// The clone may need a newer git than the one installed (ADR-0022).
	// No git on PATH means nothing here depends on its version.
	if v, err := gitver.Installed(r); err == nil {
		GitCompat(res, repo, v)
	}
	// The project's agent image layer, when it names one (S-0510).
	AgentImage(res, repo, DockerImage(r))
	// A host-wide checks list the host still holds (ADR-0341 §4).
	HostChecks(res, repo, HostConfig)
	if len(stories) == 0 {
		return res, nil
	}
	var changed []string
	for _, story := range stories {
		paths, err := storygit.StoryChanges(r, repo, story)
		if err != nil {
			return nil, fmt.Errorf("scope the check to %s: %w", story, err)
		}
		changed = append(changed, paths...)
	}
	if err := ScopeToStories(res, repo, stories, changed); err != nil {
		return nil, err
	}
	return res, nil
}
