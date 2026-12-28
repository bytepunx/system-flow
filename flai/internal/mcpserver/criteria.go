package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/itemedit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const criteriaTickDescription = "Tick, or untick, a story's acceptance criteria by number once you have verified each (work-management.md, ADR-0404): tick and untick name them, numbered from 1 in the order of the boxes under ## Acceptance criteria, as item_get's body and flai criteria list show them. Every criterion you tick needs its evidence, an entry in evidence with its number, the commit that meets it, the changed files that meet it, and the test or check that shows it, or, for a formula's instance (a story with formula:), task, the step's task, done or cancelled, in place of those three; a tick without one is refused, naming the criteria, and so is an entry for a criterion tick does not name. The commit is resolved to its full hash in the story's worktree, and one its git does not know is refused; a task is refused on a story with no formula:, and so is one that is not the story's or not done or cancelled. Ticking a ticked criterion again with evidence replaces its evidence: do so at the branch's head after the close-out, since its sync renames the commits. Untick needs no evidence, and unticking a criterion drops its evidence. Only those boxes and the evidence change, every other byte of the item stays as it was, and nothing is committed. A number with no box, or one both to tick and to untick, is refused and nothing is written. Give the hash item_get returned so that a change made meanwhile is refused rather than ticking the wrong box. Returns the criteria after the write, each ticked one with its evidence, and the new hash. The CLI's flai criteria and the dashboard do the same, but there the operator's tick needs no evidence."

// CriteriaTickIn ticks and unticks a story's acceptance criteria by number
// (S-0282).
type CriteriaTickIn struct {
	Project string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	ID      string `json:"id"`
	Tick    []int  `json:"tick,omitempty" jsonschema:"the numbers of the criteria to tick, from 1, in the order of the boxes under ## Acceptance criteria"`
	Untick  []int  `json:"untick,omitempty" jsonschema:"the numbers of the criteria to untick, from 1, in the order of the boxes under ## Acceptance criteria"`
	Hash    string `json:"hash,omitempty" jsonschema:"the hash item_get gave; a change made meanwhile is then refused rather than ticking the wrong box"`
	// Evidence is what showed each criterion in Tick met (S-1064, ADR-0404).
	Evidence []CriterionEvidenceIn `json:"evidence,omitempty" jsonschema:"one entry for each criterion in tick, and none for another: what shows it met"`
}

// CriterionEvidenceIn is the evidence of one criterion ticked.
type CriterionEvidenceIn struct {
	N      int      `json:"n" jsonschema:"the number of the criterion in tick that this shows met"`
	Commit string   `json:"commit,omitempty" jsonschema:"the commit that meets it, on the story's branch: its hash, or a revision such as HEAD, resolved to its full hash in the story's worktree"`
	Files  []string `json:"files,omitempty" jsonschema:"the changed files that meet it, as paths from the repository root"`
	Test   string   `json:"test,omitempty" jsonschema:"the test or check that shows it met, one line, such as a test's name or the flai test run"`
	Task   string   `json:"task,omitempty" jsonschema:"for a formula's instance alone: the task of the criterion's step, done or cancelled, such as T-0042, in place of commit, files, and test"`
}

func (in CriteriaTickIn) project() string { return in.Project }

// CriteriaTickOut is the item after the write and its criteria.
type CriteriaTickOut struct {
	ID        string               `json:"id"`
	Path      string               `json:"path"`
	Hash      string               `json:"hash"`
	Changed   []string             `json:"changed" jsonschema:"criteria when a box changed and evidence when the evidence did, otherwise empty"`
	Unchanged bool                 `json:"unchanged,omitempty" jsonschema:"every box named was already as asked"`
	Criteria  []itemedit.Criterion `json:"criteria" jsonschema:"the acceptance criteria after the write, each with its number, its words, whether it is ticked, and a ticked one's evidence"`
}

func (s *server) criteriaTick(_ context.Context, _ *mcp.CallToolRequest, in CriteriaTickIn) (*mcp.CallToolResult, CriteriaTickOut, error) {
	v, err := itemedit.Show(s.repo, in.ID)
	if err != nil {
		return nil, CriteriaTickOut{}, err
	}
	// the item's state and the hash come before the numbers: an archived or
	// closed item, or one changed since it was read, is refused as item_edit
	// refuses it, whatever the numbers name
	if !v.Editable {
		return nil, CriteriaTickOut{}, &docedit.RefusedError{Path: v.Path, Reason: v.Reason}
	}
	hash := in.Hash
	if hash == "" {
		hash = v.Hash
	}
	if hash != v.Hash {
		return nil, CriteriaTickOut{}, &docedit.ConflictError{Path: v.Path, Hash: v.Hash}
	}
	body, err := itemedit.Tick(v.Body, in.Tick, in.Untick)
	if err != nil {
		return nil, CriteriaTickOut{}, err
	}
	entries, err := tickEvidence(in)
	if err != nil {
		return nil, CriteriaTickOut{}, err
	}
	// every MCP caller is an agent, whose tick carries evidence (ADR-0379 §4,
	// ADR-0404 §2); checked, and its commits resolved, before anything is
	// written
	evidence, err := itemedit.TickEvidence(s.repo, s.runner, in.ID, body, entries)
	if err != nil {
		return nil, CriteriaTickOut{}, err
	}
	if err := s.taskEvidence(v.ID, entries); err != nil {
		return nil, CriteriaTickOut{}, err
	}
	res, err := itemedit.Apply(s.repo, s.runner, in.ID, itemedit.Change{Body: &body, Evidence: evidence}, itemedit.Options{Hash: hash, By: s.agent, NoCommit: true, Now: s.now()})
	if err != nil {
		return nil, CriteriaTickOut{}, refusal(err)
	}
	changed := res.Changed
	if changed == nil {
		changed = []string{}
	}
	after, err := itemedit.Show(s.repo, in.ID)
	if err != nil {
		return nil, CriteriaTickOut{}, err
	}
	return nil, CriteriaTickOut{ID: res.ID, Path: res.Path, Hash: res.Hash, Changed: changed, Unchanged: res.Unchanged, Criteria: itemedit.CriteriaOf(after.Body, after.Waivers, after.Evidence)}, nil
}

// tickEvidence is in's evidence by criterion number, refused unless every
// criterion in tick has one entry and no other criterion has any.
func tickEvidence(in CriteriaTickIn) (map[int]workitem.Evidence, error) {
	entries := map[int]workitem.Evidence{}
	for _, e := range in.Evidence {
		if !slices.Contains(in.Tick, e.N) {
			return nil, fmt.Errorf("evidence names criterion %d, which tick does not: give evidence only for the criteria you tick", e.N)
		}
		if _, twice := entries[e.N]; twice {
			return nil, fmt.Errorf("evidence names criterion %d twice: give one entry for each criterion", e.N)
		}
		entries[e.N] = workitem.Evidence{Commit: e.Commit, Files: e.Files, Test: e.Test, Task: taskID(e.Task)}
	}
	var missing []string
	for _, n := range in.Tick {
		if _, ok := entries[n]; !ok && !slices.Contains(missing, strconv.Itoa(n)) {
			missing = append(missing, strconv.Itoa(n))
		}
	}
	if len(missing) > 0 {
		which := "criterion " + missing[0] + " has"
		if len(missing) > 1 {
			which = "criteria " + strings.Join(missing, ", ") + " have"
		}
		return nil, fmt.Errorf("a tick needs its evidence, and %s none: give in evidence, for each, n, its commit, the commit that meets it, its files, the changed files that meet it, and its test, the test or check that shows it, or for a formula's instance its task, the step's task (ADR-0404)", which)
	}
	if len(entries) == 0 {
		return nil, nil
	}
	return entries, nil
}

// taskEvidence refuses the entries naming a task that is not one of story's
// or is not done or cancelled (ADR-0404 §5), reading the items only when an
// entry names one.
func (s *server) taskEvidence(story string, entries map[int]workitem.Evidence) error {
	if !workitem.NamesTask(entries) {
		return nil
	}
	all, err := s.repo.List(false)
	if err != nil {
		return err
	}
	if why := workitem.TaskEvidenceRefusal(s.repo.Flow(), all, story, entries); why != "" {
		return errors.New(why)
	}
	return nil
}

// taskID is a task's ID as given, in its canonical padding, "" for none.
func taskID(id string) string {
	if strings.TrimSpace(id) == "" {
		return ""
	}
	return workitem.CanonicalID(id)
}
