package hostapi

import (
	"errors"
	"log/slog"

	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// boardMerge sets Merge on each story card in a state of kind active or
// waiting whose story has a rebase merge open (ADR-0400), to the merge's
// round, its files pending, and its blocks open, so that its card can link
// the merge page (S-1028). It lists the open merges once, and reads the
// status of a merge, as merge.status does, only for a card whose story has
// one; with none open it reads nothing more. A merge that cannot be read is
// logged and left off its card.
func boardMerge(repo *workitem.Repo, v *workitem.BoardView) {
	merges, err := upgrade.RebaseMerges(repo.Root)
	if err != nil {
		slog.Default().Warn("the rebase merges not listed; the cards' merges left out", "component", "hostapi", "err", err)
		return
	}
	if len(merges) == 0 {
		return
	}
	open := make(map[string]bool, len(merges))
	for _, m := range merges {
		open[m.Story] = true
	}
	wf := repo.Flow()
	for st, col := range v.Columns {
		if !activeOrWaiting(wf, st) {
			continue
		}
		for i := range col {
			if col[i].Type == workitem.Story && open[col[i].ID] {
				col[i].Merge = cardMerge(repo.Root, col[i].ID)
			}
		}
	}
}

// cardMerge is story's open rebase merge in the main checkout at root as its
// card shows it, from upgrade.StatusIn as merge.status reads it, or nil when
// it finished since it was listed or cannot be read.
func cardMerge(root, story string) *workitem.CardMerge {
	st, err := upgrade.StatusIn(upgrade.RebaseStore(root, story))
	switch {
	case errors.Is(err, upgrade.ErrNoRebaseMerge):
		return nil
	case err != nil:
		slog.Default().Warn("a story's rebase merge not read; its card's merge left out", "component", "hostapi", "story", story, "err", err)
		return nil
	}
	return &workitem.CardMerge{Round: st.Rebase.Round, Pending: st.Pending, Open: st.BlockCounts[upgrade.DecisionOpen]}
}
