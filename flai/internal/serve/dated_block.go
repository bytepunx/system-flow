package serve

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// closeDatedBlocks closes the open block of each open story of items, the
// ones the look read, that waited for a date which has come (ADR-0418 §4), at
// the look's time, and reports whether it closed any. A story in ready then
// starts in pull order as any other does. One that cannot be read or written
// is warned of, and the others go on: the next look tries it again.
func (l *launcher) closeDatedBlocks(repo *workitem.Repo, items map[string]*workitem.Item) bool {
	now, changed := l.now(), false
	for _, id := range slices.Sorted(maps.Keys(items)) {
		if !dateCame(items[id], now) {
			continue
		}
		ok, err := l.closeDatedBlock(repo, id, now)
		if err != nil {
			l.warn("story's dated block not closed", "story", id, "err", err.Error())
			continue
		}
		changed = changed || ok
	}
	return changed
}

// dateCame reports whether it is an open story whose open block waits for a
// date that has come at now.
func dateCame(it *workitem.Item, now time.Time) bool {
	at, dated := it.BlockedUntil()
	return it.Type == workitem.Story && !it.Closed() && dated && !now.Before(at)
}

// closeDatedBlock closes story's dated block at now. It reads the story again
// just before writing, as someone may have unblocked it since, and reports
// whether it closed it.
func (l *launcher) closeDatedBlock(repo *workitem.Repo, story string, now time.Time) (bool, error) {
	it, err := repo.Get(story)
	if err != nil {
		return false, err
	}
	if !dateCame(it, now) {
		return false, nil
	}
	at, _ := it.BlockedUntil()
	if err := workitem.UnblockItem(it, now); err != nil {
		return false, err
	}
	if err := repo.Save(it); err != nil {
		return false, fmt.Errorf("write %s's dated block: %w", story, err)
	}
	l.log("story unblocked: the date it waited for has come", "story", story, "until", at.Format(workitem.TimeFormat), "at", now.UTC().Format(workitem.TimeFormat), "status", it.Status)
	return true, nil
}
