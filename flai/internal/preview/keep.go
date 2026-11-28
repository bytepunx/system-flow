package preview

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// OrchestratorKeeps refuses the orchestrator's keep of story id's removals
// of the main branch's lines (ADR-0322), as flai accept --by orchestrator,
// the MCP tool accept, flai queue add, and queue_add check it: any while
// orchestration.permissions.keep_removals is off, when ADR-0155's rule holds,
// and one of a path that the story's narrative, in the main checkout, does
// not name under ## Decisions, the story's agent's record that the removal
// is a rewrite. A narrative that is missing, or has no such section, names
// none. No keep is refused nothing.
func OrchestratorKeeps(repo *workitem.Repo, id string, keep []KeptRemoval) error {
	if len(keep) == 0 {
		return nil
	}
	if err := repo.OrchestratorPermits(manifest.PermitKeepRemovals, "keeps a removal of the main branch's lines", id); err != nil {
		return fmt.Errorf("rule: %w; while it is off ADR-0155's rule holds: a path %s undoes of main waits for the operator, who restores it with flai stream restore %s --path <path> or keeps the removal with flai accept %s --keep-removal <path> --reason \"<why>\" (ADR-0322)", err, storygit.Branch(id), id, id)
	}
	main := repo.MainRoot
	if main == "" {
		main = repo.Root
	}
	np := repo.NarrativePath(id)
	where := rel(main, np)
	decisions, names := "", "has no ## "+workitem.DecisionsSection+" section"
	n, err := workitem.ReadNarrative(np)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		names = "does not exist"
	case err != nil:
		return fmt.Errorf("read the narrative of %s, %s, for the paths it names under ## %s, which the orchestrator's --keep-removal needs (ADR-0322): %w; fix the file, or the operator keeps the removal with flai accept %s --keep-removal <path> --reason \"<why>\"", id, where, workitem.DecisionsSection, err, id)
	default:
		if s, ok := workitem.NarrativeSection(n.Body, workitem.DecisionsSection); ok {
			decisions, names = s.Text, "does not name it under ## "+workitem.DecisionsSection
		}
	}
	for _, k := range keep {
		if strings.Contains(decisions, k.Path) {
			continue
		}
		return fmt.Errorf("rule: the orchestrator keeps the removal of the main branch's lines at %s only while the narrative of %s names the path under ## %s, and %s %s: the story's agent records there, naming %s, that the removal is a deliberate rewrite, or the operator keeps it with flai accept %s --keep-removal %s --reason \"<why>\" (ADR-0322)", k.Path, id, workitem.DecisionsSection, where, names, k.Path, id, k.Path)
	}
	return nil
}

// KeptHeld refuses a keep of a path that undone, the paths story id's record
// holds, does not name, naming those it does (ADR-0155), for an acceptance
// and for the orchestrator's enqueue with keeps (ADR-0322 §5).
func KeptHeld(id string, undone []UndonePath, keep []KeptRemoval) error {
	held := make([]string, len(undone))
	for i, u := range undone {
		held[i] = u.Path
	}
	for _, k := range keep {
		if slices.Contains(held, k.Path) {
			continue
		}
		holds := "holds no path"
		if len(held) > 0 {
			holds = "holds only " + strings.Join(held, ", ")
		}
		return fmt.Errorf("rule: --keep-removal %s names a path %s does not undo of the main branch's changes: its record %s; keep only a path flai accept %s --dry-run lists under undoes_main", k.Path, storygit.Branch(id), holds, id)
	}
	return nil
}

// HeldKeeps are the keeps of keep whose path undone holds, in order: what
// the merge queue's landing keeps of the keeps a story was enqueued with,
// since a path that dropped out of the record since, as main moved, no
// longer needs keeping (ADR-0322 §5).
func HeldKeeps(undone []UndonePath, keep []KeptRemoval) []KeptRemoval {
	return slices.DeleteFunc(slices.Clone(keep), func(k KeptRemoval) bool {
		return !slices.ContainsFunc(undone, func(u UndonePath) bool { return u.Path == k.Path })
	})
}
