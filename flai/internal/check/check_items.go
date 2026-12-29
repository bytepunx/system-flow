package check

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// workItems runs the work-item rules: indexItems, then oneItem on each item,
// or on a write's items. Run runs the two apart, oneItem on its pool (S-0677).
func (c *checker) workItems() {
	c.indexItems()
	c.oneItems(c.items)
}

// indexItems reports duplicate IDs and the item files the list left out
// (unreadable), fills byID and the children index, and picks a write's
// items: what the rules after it read.
func (c *checker) indexItems() {
	seen := map[string]string{}
	if c.children == nil {
		c.children = map[string][]*workitem.Item{}
	}
	if c.unread == nil {
		c.unread = newUnreadSet(c.repo.Unreadable())
	}
	c.unreadable()
	for _, it := range c.items {
		if prev, dup := seen[it.ID]; dup {
			c.add(Error, "item.duplicate-id", it.Path, keyLine(it.Path, "id"), "%s is also defined in %s", it.ID, prev)
		} else {
			seen[it.ID] = it.Path
			c.byID[it.ID] = it
		}
		c.children[it.Parent] = append(c.children[it.Parent], it)
	}
	if c.write != nil {
		c.write.pick(c)
	}
}

// unreadSet is the item files a list left out because they could not be
// read or did not parse (workitem.Repo.Unreadable, I-0344): the files, their
// cleaned paths, and the canonical IDs their file names give.
type unreadSet struct {
	files []workitem.Unreadable
	paths map[string]bool
	ids   map[string]bool
}

// itemFileID is the ID an item file's name starts with, E-, S-, or T- and
// its digits, for a file whose front matter cannot say.
var itemFileID = regexp.MustCompile(`^([EST]-\d{3,})(?:-.*)?\.md$`)

// fileID is the ID the file name of path gives, or "".
func fileID(path string) string {
	if m := itemFileID.FindStringSubmatch(filepath.Base(path)); m != nil {
		return m[1]
	}
	return ""
}

func newUnreadSet(files []workitem.Unreadable) *unreadSet {
	s := &unreadSet{files: files, paths: map[string]bool{}, ids: map[string]bool{}}
	for _, f := range files {
		s.paths[filepath.Clean(f.Path)] = true
		if id := fileID(f.Path); id != "" {
			s.ids[workitem.CanonicalID(id)] = true
		}
	}
	return s
}

func (s *unreadSet) empty() bool { return s == nil || len(s.files) == 0 }

// names reports whether id, in any zero padding, is the ID of a file that
// did not read: a rule that finds no item of that ID passes over it, since
// the file's own item.unreadable is what to fix (I-0344).
func (s *unreadSet) names(id string) bool {
	return s != nil && s.ids[workitem.CanonicalID(id)]
}

// unreadable reports item.unreadable, an error, once on each item file the
// list left out because it could not be read or did not parse, as a file
// written for a moment with no front matter (I-0344); a write's run reports
// only the files it names. The file is in no other rule's items.
func (c *checker) unreadable() {
	for _, u := range c.unread.files {
		if c.write != nil && !c.write.paths[filepath.Clean(u.Path)] {
			continue
		}
		var pe *fs.PathError
		if errors.As(u.Err, &pe) {
			c.add(Error, "item.unreadable", u.Path, 1, "cannot be read: %s: %v; flai leaves it out of every list of items until it reads: make it readable or remove it", pe.Op, pe.Err)
			continue
		}
		msg := strings.TrimPrefix(u.Err.Error(), u.Path+": ")
		c.add(Error, "item.unreadable", u.Path, 1, "does not parse: %s; flai leaves it out of every list of items until it parses: fix its front matter or remove it", msg)
	}
}

// oneItems runs oneItem on each of items a write checks: every one in a
// whole run.
func (c *checker) oneItems(items []*workitem.Item) {
	for _, it := range items {
		if c.write == nil || c.write.items[it.ID] {
			c.oneItem(it)
		}
	}
}

// childrenOf is workitem.Children(c.items, id), from the index once
// indexItems has built it.
func (c *checker) childrenOf(id string) []*workitem.Item {
	if c.children == nil {
		return workitem.Children(c.items, id)
	}
	return c.children[id]
}

func (c *checker) oneItem(it *workitem.Item) {
	p := it.Path
	var problems workitem.Problems
	if err := it.ValidateIn(c.repo.Flow()); errors.As(err, &problems) {
		for _, msg := range problems {
			key := strings.Fields(msg)[0]
			// transitions[0].at and cost_of_delay.value are on their block's key
			key = strings.SplitN(strings.SplitN(key, "[", 2)[0], ".", 2)[0]
			c.add(Error, "item.front-matter", p, keyLine(p, key), "%s", msg)
		}
	}
	c.unknownFields("item.unknown-field", p, it.Unknown)
	c.itemProvider(it)
	base := filepath.Base(p)
	if !strings.HasPrefix(base, it.ID+"-") && base != it.ID+".md" {
		c.add(Error, "item.filename", p, 1, "file name should start with %s-", it.ID)
	}
	if it.Parent != "" {
		parent, ok := c.byID[it.Parent]
		switch {
		case !ok && c.unread.names(it.Parent):
			// the parent's file does not parse: its item.unreadable is the finding
		case !ok:
			c.add(Error, "item.parent-missing", p, keyLine(p, "parent"), "parent %s does not exist", it.Parent)
		case parent.Type != map[string]string{workitem.Story: workitem.Epic, workitem.Task: workitem.Story}[it.Type]:
			c.add(Error, "item.parent-type", p, keyLine(p, "parent"), "parent %s is a %s", it.Parent, parent.Type)
		default:
			// Cancelling a parent cancels what is open under it (ADR-0028); a tree
			// cancelled by an older flai, or edited by hand, is caught here.
			if !c.flowRefused() && c.inKind(parent.Status, workflow.KindCancelled) && !it.Closed() {
				c.add(Error, "item.parent-cancelled", p, keyLine(p, "status"), "%s is %s under %s, which is %s; cancel it (flai move %s %s --reason \"%s cancelled\") or give it another parent", it.ID, it.Status, parent.ID, parent.Status, it.ID, workitem.CancelledState(c.repo.Flow()), parent.ID)
			}
			if !strings.Contains(parent.Body, "- "+it.ID+" ") && !strings.Contains(parent.Body, it.ID+"\n") {
				c.add(Warning, "item.parent-list", parent.Path, headingLine(parent.Path, map[string]string{workitem.Story: "## Stories", workitem.Task: "## Tasks"}[it.Type]), "%s does not list child %s", parent.ID, it.ID)
			}
		}
	}
	if it.Type == workitem.Task && it.Stream != "" && it.Stream != it.Parent {
		c.add(Warning, "item.stream", p, keyLine(p, "stream"), "stream %s differs from parent %s", it.Stream, it.Parent)
	}
	if it.Archived && !it.Closed() {
		c.add(Error, "item.archived-open", p, keyLine(p, "status"), "archived item is %s; only done or cancelled items belong in archive", it.Status)
	}
	if !it.Archived && it.Closed() && it.Type != workitem.Task {
		c.add(Warning, "item.archive", p, keyLine(p, "status"), "%s is %s; run flai archive", it.ID, it.Status)
	}
	c.history(it)
	c.itemStates(it)
	children := c.childrenOf(it.ID)
	if !c.flowRefused() {
		c.itemByState(it, children)
	}
	if it.Closed() && it.IsBlocked() {
		c.add(Warning, "item.blocked-closed", p, keyLine(p, "blocked"), "%s item still has an open blocked interval; close it at the item's close with flai unblock %s", it.Status, it.ID)
	}
	for _, h := range requiredHeadings[it.Type] {
		if !strings.Contains(it.Body, "\n"+h+"\n") && !strings.Contains(it.Body, "\n"+h+" ") {
			c.add(Warning, "item.heading", p, 1, "body is missing the %q section", h)
		}
	}
}

// itemByState runs the judgments of item it, whose children are children,
// that its state's kind, or the commit effect's place on the board, decides:
// story.tasks, story.criteria, story.draft, item.done-children, and
// story.unchecked. oneItem leaves them out while the project's workflow file
// is refused (flowRefused).
func (c *checker) itemByState(it *workitem.Item, children []*workitem.Item) {
	p := it.Path
	// Tasks are written by the agent that pulls the story, once it is in
	// progress, and are required once it waits, in review on the baseline,
	// onwards (ADR-0021).
	if it.Type == workitem.Story && c.inKind(it.Status, workflow.KindWaiting, workflow.KindAccepted) && len(children) == 0 {
		c.add(Error, "story.tasks", p, keyLine(p, "status"), "a %s story needs at least one task", it.Status)
	}
	committed := !c.beforeCommit(it.Status) && !c.inKind(it.Status, workflow.KindCancelled)
	if it.Type == workitem.Story && committed && !hasCriteria(it.Body) {
		c.add(Error, "story.criteria", p, headingLine(p, "## Acceptance criteria"), "a %s story needs acceptance criteria with at least one checkbox", it.Status)
	}
	// A draft is finalized before it is committed, ready on the baseline
	// (S-0199); one past backlog was moved by an older flai or edited by hand.
	// The archive is not edited and is not reported.
	if it.Type == workitem.Story && it.Draft && !it.Archived && committed {
		initial, _ := c.repo.Flow().Initial()
		c.add(Warning, "story.draft", p, keyLine(p, "draft"), "%s is a draft in %s; finalize it (flai edit %s --no-draft) or move it back to %s", it.ID, it.Status, it.ID, initial.Name)
	}
	if c.inKind(it.Status, workflow.KindAccepted) {
		for _, ch := range children {
			if !ch.Closed() {
				c.add(Error, "item.done-children", p, keyLine(p, "status"), "%s is %s but %s is %s", it.ID, it.Status, ch.ID, ch.Status)
			}
		}
		if it.Type == workitem.Story && len(workitem.Unsatisfied(it.Body, it.Waivers)) > 0 {
			c.add(Error, "story.unchecked", p, headingLine(p, "## Acceptance criteria"), "%s story has unchecked acceptance criteria", it.Status)
		}
	}
}

// history reports item.chronology on its timestamps out of order, and
// item.sequence on each transition the workflow does not allow after the one
// before it; the sequence is left out while the project's workflow file is
// refused (flowRefused).
func (c *checker) history(it *workitem.Item) {
	p := it.Path
	refused := c.flowRefused()
	created, errC := time.Parse(workitem.TimeFormat, it.Created)
	updated, errU := time.Parse(workitem.TimeFormat, it.Updated)
	flow := c.repo.Flow()
	initial, _ := flow.Initial()
	prevState := initial.Name
	// The state an acceptance leaves, review on the baseline: what an item
	// of a type that is accepted waits in before it is.
	via := workitem.AcceptSource(flow, it.Type)
	prevAt := created
	for i, tr := range it.Transitions {
		at, err := time.Parse(workitem.TimeFormat, tr.At)
		if err != nil {
			continue // reported by Validate
		}
		if errC == nil && at.Before(prevAt) {
			c.add(Error, "item.chronology", p, keyLine(p, "transitions"), "transitions[%d] at %s is before %s", i, tr.At, prevAt.Format(workitem.TimeFormat))
		}
		prevAt = at
		if refused {
			continue // judged against the board the project runs once it runs
		}
		// The transitions the workflow allows, back moves included (ADR-0055),
		// leaving out those only a parent's cancellation makes: it takes an
		// item out of review on the baseline, and nothing else does (ADR-0028).
		t, found := flow.Find(it.Type, prevState, tr.To)
		follows := found && !slices.Equal(t.By, []string{workflow.ByCascade})
		cascaded := found && t.Allows(workflow.ByCascade) && workitem.CancelledWithIn(flow, c.byID, it, tr.At) != ""
		// An archived item's acceptance from a waiting state the acceptance
		// no longer leaves, review before the board gained the validating
		// lane (ADR-0394), was the acceptance of the board it was accepted
		// on. The archive is not edited, so it is not reported (S-1013).
		if !follows && it.Archived && flow.Kind(tr.To) == workflow.KindAccepted && flow.Kind(prevState) == workflow.KindWaiting {
			prevState = tr.To
			continue
		}
		if !follows && via != "" && flow.Kind(tr.To) == workflow.KindAccepted && flow.Kind(prevState) == workflow.KindActive {
			c.add(Error, "item.sequence", p, keyLine(p, "transitions"), "transitions[%d]: a %s must go through %s before %s", i, it.Type, via, tr.To)
		} else if !follows && !cascaded {
			c.add(Error, "item.sequence", p, keyLine(p, "transitions"), "transitions[%d]: %s cannot follow %s", i, tr.To, prevState)
		}
		prevState = tr.To
	}
	if errC == nil && errU == nil {
		if updated.Before(created) {
			c.add(Error, "item.chronology", p, keyLine(p, "updated"), "updated is before created")
		}
		if len(it.Transitions) > 0 && updated.Before(prevAt) {
			c.add(Error, "item.chronology", p, keyLine(p, "updated"), "updated is before the last transition")
		}
	}
}

// unaccepted flags stories that are done without having been accepted: still
// in kanban, or with their story branch still present (S-0046). Done means
// accepted; flai accept <id> completes them.
func (c *checker) unaccepted() {
	for _, it := range c.items {
		if it.Type != workitem.Story || !c.inKind(it.Status, workflow.KindAccepted) {
			continue
		}
		switch {
		case !it.Archived:
			c.add(Warning, "story.unaccepted", it.Path, keyLine(it.Path, "status"), "%s is %s but was never accepted (not archived, not released); run flai accept %s", it.ID, it.Status, it.ID)
		case storyBranchExists(c.repo.MainRoot, it.ID):
			c.add(Warning, "story.unaccepted", it.Path, keyLine(it.Path, "status"), "%s is %s but its branch story/%s was never merged; merge or delete it", it.ID, it.Status, it.ID)
		}
	}
}

// inKind reports whether status names, by its name or an alias, a state of
// one of kinds in the workflow the repository runs (ADR-0301 §2).
func (c *checker) inKind(status string, kinds ...string) bool {
	k := c.repo.Flow().Kind(status)
	return k != "" && slices.Contains(kinds, k)
}

// beforeCommit reports whether status names a state a story is in before it
// is committed (ADR-0301 §3): the initial state, or one the transition that
// gives stories the commit effect leaves; backlog on the baseline.
func (c *checker) beforeCommit(status string) bool {
	return c.leftBy(status, workflow.EffectCommit, true)
}

// leftBy reports whether status names a state the transition that gives
// stories effect leaves, or, with initial, the initial state.
func (c *checker) leftBy(status, effect string, initial bool) bool {
	flow := c.repo.Flow()
	s, ok := flow.State(status)
	if !ok {
		return false
	}
	if initial && s.Initial {
		return true
	}
	t, ok := flow.WithEffect(workflow.TypeStory, effect)
	return ok && slices.Contains(t.From, s.Name)
}

// rankOf orders w's states along the board, by name and alias, as their
// board order gives them; a cancelled state has no place in it.
func rankOf(w workflow.Workflow) map[string]int {
	rank := map[string]int{}
	for i, s := range w.States {
		if s.Kind == workflow.KindCancelled {
			continue
		}
		rank[s.Name] = i
		for _, a := range s.Aliases {
			rank[a] = i
		}
	}
	return rank
}

// epicLags warns about each open epic that its stories put further along the
// board than its status (S-0200), naming the moves that catch it up. It is
// advisory: the epic is the operator's to move, not a story's agent's, so it
// must not stop every close-out. An epic ahead of its stories is not warned.
func (c *checker) epicLags() {
	flow := c.repo.Flow()
	rank := rankOf(flow)
	for _, it := range c.items {
		if it.Type != workitem.Epic || it.Archived || it.Closed() {
			continue
		}
		follows, ok := workitem.EpicFollowsIn(flow, c.items, it.ID)
		target, known := flow.State(follows)
		if !ok || !known || rank[target.Name] <= rank[it.Status] {
			continue
		}
		why := "an epic follows its stories since S-0200, and this one was moved before that, or by hand"
		if target.Kind == workflow.KindAccepted {
			c.advise("epic.lags-stories", it.Path, keyLine(it.Path, "status"), "%s is %s but its stories are all %s; accept it with flai accept %s, which moves it to %s and archives it (%s)", it.ID, it.Status, target.Name, it.ID, target.Name, why)
			continue
		}
		var moves []string
		for i, st := range flow.States {
			if i > rank[it.Status] && i <= rank[target.Name] {
				moves = append(moves, st.Name)
			}
		}
		moves[0] = "flai move " + it.ID + " " + moves[0]
		c.advise("epic.lags-stories", it.Path, keyLine(it.Path, "status"), "%s is %s but its stories put it in %s; catch it up with %s (%s)", it.ID, it.Status, target.Name, strings.Join(moves, ", then "), why)
	}
}

// storyBranchExists looks for refs/heads/story/<id> without shelling out.
func storyBranchExists(mainRoot, id string) bool {
	if mainRoot == "" {
		return false
	}
	if _, err := os.Stat(filepath.Join(mainRoot, ".git", "refs", "heads", "story", id)); err == nil {
		return true
	}
	data, err := os.ReadFile(filepath.Join(mainRoot, ".git", "packed-refs"))
	return err == nil && strings.Contains(string(data), " refs/heads/story/"+id+"\n")
}

// overlap warns when the claims of two stories in progress cover the same
// path (ADR-0019); it is advisory, humans and agents coordinate. Each story
// is compared by its claim, as the pull hold reads it (ADR-0096 §3): its
// touches with each folder narrowed to its tasks' touches inside it, and its
// open tasks' touches outside them; a task is never compared on its own. An
// overlap that lies wholly inside a shared path is not reported (ADR-0096).
// A pair of stories is one warning, on the item file of the one with the
// lower ID, naming each overlapping entry of both claims, with both IDs in
// Stories (ADR-0115).
func (c *checker) overlap() {
	holds := workitem.NewHoldsIn(c.repo.Flow(), c.items, c.repo.Manifest.Projects).WithShared(c.repo.SharedClaims())
	type open struct {
		it    *workitem.Item
		claim []string
	}
	var stories []open
	for _, it := range c.items {
		if !it.Archived && it.Type == workitem.Story && c.inKind(it.Status, workflow.KindActive) {
			stories = append(stories, open{it, holds.Claim(it)})
		}
	}
	sort.SliceStable(stories, func(i, j int) bool { return stories[i].it.ID < stories[j].it.ID })
	for i, a := range stories {
		for _, b := range stories[i+1:] {
			mine, theirs := overlapping(holds, a.claim, b.claim), overlapping(holds, b.claim, a.claim)
			if len(mine) == 0 {
				continue
			}
			// advisory since ADR-0230: a ready story that overlaps a story in
			// progress starts on a clean trial merge, so two stories in progress
			// overlap by design, and the trial merge at sync settles what
			// conflicts between them; --strict on the main branch must not fail
			// on the state the board is in
			c.advise("wip.overlap", a.it.Path, keyLine(a.it.Path, "touches"), "%s touches %s, which %s (in progress) also touches as %s", a.it.ID, andList(mine), b.it.ID, andList(theirs))
			c.res.Findings[len(c.res.Findings)-1].Stories = []string{a.it.ID, b.it.ID}
		}
	}
}

// overlapping is the entries of claim that overlap an entry of other where it
// counts, as holds.Overlaps says, in claim's order.
func overlapping(holds *workitem.Holds, claim, other []string) []string {
	var out []string
	for _, p := range claim {
		if slices.ContainsFunc(other, func(o string) bool { return holds.Overlaps(p, o) }) {
			out = append(out, p)
		}
	}
	return out
}

// andList joins xs with ", " and " and " before the last.
func andList(xs []string) string {
	if len(xs) < 2 {
		return strings.Join(xs, "")
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
}

// componentTag warns on an open story that a release could not plan: its
// claim, its touches with each folder narrowed to the touches its tasks name
// inside it, done ones included, and its open tasks' touches outside them
// (ADR-0096), reaches two or more components, and no tag of
// its own or its epic's names one of them, so nothing says which it delivers
// to (I-0024). Research and experiments cut no release (ADR-0025,
// ADR-0066), so neither is warned.
func (c *checker) componentTag() {
	projects := c.repo.Manifest.Projects
	if len(projects) < 2 {
		return
	}
	holds := workitem.NewHoldsIn(c.repo.Flow(), c.items, projects)
	for _, it := range c.items {
		if it.Archived || it.Type != workitem.Story || it.Closed() || it.Nature == "research" || it.Nature == "experiment" {
			continue
		}
		claim := holds.Claim(it)
		var reached []manifest.Project
		for _, p := range projects {
			for _, path := range claim {
				if workitem.PathsOverlap(path, p.Path) {
					reached = append(reached, p)
					break
				}
			}
		}
		if len(reached) < 2 {
			continue
		}
		tags := append([]string{}, it.Tags...)
		if parent := c.byID[it.Parent]; parent != nil {
			tags = append(tags, parent.Tags...)
		}
		named := false
		var names []string
		for _, p := range reached {
			names = append(names, p.Name)
			for _, t := range tags {
				named = named || t == p.Name || slices.Contains(p.Tags, t)
			}
		}
		if named {
			continue
		}
		// --tag replaces the tags, so the suggestion keeps the ones there
		suggest := append([]string{"<" + strings.Join(names, "|") + ">"}, it.Tags...)
		c.add(Warning, "story.component-tag", it.Path, keyLine(it.Path, "touches"), "%s touches %s, and no tag of its own or its epic's names one of them, so its release cannot tell which it delivers to; tag it with the one it delivers to: flai edit %s --tag %s", it.ID, strings.Join(names, " and "), it.ID, strings.Join(suggest, ","))
	}
}

// named is the item id names, in any zero padding, or one stored under a
// legacy three-digit ID as written; nil when there is none.
func (c *checker) named(id string) *workitem.Item {
	if it, ok := c.byID[workitem.CanonicalID(id)]; ok {
		return it
	}
	return c.byID[id]
}

// after reports an after: entry that names no story, the story itself, or
// a story that waits, through after:, for this one: each would hold the
// story until someone edits it (S-0130, ADR-0046). A task's after: names
// tasks of its own story, and is reported the same way under task.after,
// with an entry that names a task of another story (S-0176). The archive is
// not edited and is not reported. An entry whose item file does not parse is
// passed over: that file's item.unreadable is the finding (I-0344).
func (c *checker) after() {
	for _, it := range c.items {
		if it.Archived || (it.Type != workitem.Story && it.Type != workitem.Task) {
			continue
		}
		p, rule := it.Path, it.Type+".after"
		for _, e := range it.After {
			switch other := c.named(e); {
			case other == nil && c.unread.names(e):
				// its file does not parse: its item.unreadable is the finding
			case other == nil:
				c.add(Error, rule, p, keyLine(p, "after"), "after names %s, which does not exist; fix it or clear it (flai edit %s --clear-after)", e, it.ID)
			case other.ID == it.ID:
				c.add(Error, rule, p, keyLine(p, "after"), "after names %s itself; a %s cannot wait for itself", it.ID, it.Type)
			case other.Type != it.Type:
				c.add(Error, rule, p, keyLine(p, "after"), "after names %s, a %s; a %s's after names %s", e, other.Type, it.Type, plural(it.Type))
			case it.Type == workitem.Task && other.Parent != it.Parent:
				c.add(Error, rule, p, keyLine(p, "after"), "after names %s, a task of %s; a task waits only for tasks of its own story, %s", other.ID, other.Parent, it.Parent)
			}
		}
		if cycle := c.afterCycle(it, c.named); cycle != nil {
			c.add(Error, rule, p, keyLine(p, "after"), "after forms a cycle, %s, so none of them would start; drop one of the entries", strings.Join(cycle, " waits for "))
		}
	}
}

// touchesFolder gives an advisory warning on each story in progress whose
// claim, its touches narrowed by its tasks' (ADR-0096), keeps a folder touch:
// an entry FolderTouch finds a folder of the checkout holding files, outside
// the shared paths (S-0468, ADR-0188). It names the folder, its file count,
// and the ready stories the folder holds (readyHeld), with the story in
// Stories, so a run scoped to another story leaves it out. It is advisory: a
// story keeps its folder touch until its tasks name files, and a planner may
// keep one with its note, so it informs rather than stopping a close-out.
func (c *checker) touchesFolder() {
	shared := c.repo.SharedClaims()
	var holds *workitem.Holds
	var ready []readyClaim
	for _, it := range c.items {
		if it.Archived || it.Type != workitem.Story || !c.inKind(it.Status, workflow.KindActive) {
			continue
		}
		if holds == nil {
			holds = c.repo.Holds(c.items)
			ready = c.readyClaims(holds)
		}
		for _, p := range holds.Claim(it) {
			n, ok := workitem.FolderTouch(c.repo.Root, c.repo.Manifest.Projects, shared, p)
			if !ok {
				continue
			}
			held := "and holds no ready story now"
			if ids := readyHeld(holds, ready, it.ID, p); len(ids) > 0 {
				held = "and holds the ready " + oneOrMany(len(ids), "story", "stories") + " " + andList(ids) + " through it"
			}
			c.advise("touches.folder", it.Path, keyLine(it.Path, "touches"), "%s's claim keeps the folder %s, which holds %d %s, %s; name the files its tasks change with flai touches, or say under ### Planning in %s's Notes why files may be added there (ADR-0188)",
				it.ID, p, n, oneOrMany(n, "file", "files"), held, it.ID)
			c.res.Findings[len(c.res.Findings)-1].Stories = []string{it.ID}
		}
	}
}

// readyClaim is a ready story held by something, as touchesFolder reads it:
// the stories that hold it on overlap alone with the paths they hold it on,
// which no share clears, or, held otherwise, its claim.
type readyClaim struct {
	id      string
	overlap []workitem.Overlap
	claim   []string
}

// readyClaims is the ready stories, those in a state the pull leaves (ready
// on the baseline), among the checker's items that holds holds, in ID order.
func (c *checker) readyClaims(holds *workitem.Holds) []readyClaim {
	var out []readyClaim
	for _, it := range c.items {
		if it.Archived || it.Type != workitem.Story || !c.leftBy(it.Status, workflow.EffectPull, false) {
			continue
		}
		if over := holds.OverlapsBy(it); over != nil {
			out = append(out, readyClaim{id: it.ID, overlap: over})
		} else if holds.Of(it) != nil {
			out = append(out, readyClaim{id: it.ID, claim: holds.Claim(it)})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out
}

// readyHeld is the IDs of the ready stories the folder, an entry of holder's
// claim, holds: one held on overlap alone when holder holds it on a path in
// the folder, and one held otherwise, on after: or by a story with no
// touches, when its claim overlaps the folder where it counts.
func readyHeld(holds *workitem.Holds, ready []readyClaim, holder, folder string) []string {
	var out []string
	for _, r := range ready {
		in := slices.ContainsFunc(r.overlap, func(o workitem.Overlap) bool {
			return o.By == holder && slices.ContainsFunc(o.Paths, func(p string) bool { return workitem.PathsOverlap(p, folder) })
		})
		in = in || slices.ContainsFunc(r.claim, func(p string) bool { return holds.Overlaps(p, folder) })
		if in {
			out = append(out, r.id)
		}
	}
	return out
}

// oneOrMany is one when n is 1, else many.
func oneOrMany(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// afterHubAt is how many open stories must name a story in after: for it to
// be a hub (ADR-0188).
const afterHubAt = 3

// afterHub gives an advisory warning on each story not done or cancelled
// that afterHubAt or more stories in backlog, ready, or in progress name in
// after:, naming them, with the hub in Stories, so a run scoped to another
// story leaves it out (S-0468, ADR-0188). An archived story is done or
// cancelled, so it is neither a hub nor one that waits. It is advisory: only
// the stories that name the hub can drop it, which its own agent cannot.
func (c *checker) afterHub() {
	waiting := map[string][]string{}
	for _, it := range c.items {
		if it.Archived || it.Type != workitem.Story || !c.inKind(it.Status, workflow.KindQueue, workflow.KindActive) {
			continue
		}
		seen := map[string]bool{}
		for _, e := range it.After {
			hub := c.named(e)
			if hub == nil || hub.Type != workitem.Story || hub.ID == it.ID || seen[hub.ID] {
				continue
			}
			seen[hub.ID] = true
			waiting[hub.ID] = append(waiting[hub.ID], it.ID)
		}
	}
	hubs := make([]string, 0, len(waiting))
	for id, by := range waiting {
		if len(by) >= afterHubAt {
			hubs = append(hubs, id)
		}
	}
	slices.Sort(hubs)
	for _, id := range hubs {
		hub := c.byID[id]
		if hub.Archived || hub.Closed() {
			continue
		}
		by := waiting[id]
		slices.Sort(by)
		c.advise("wip.after-hub", hub.Path, 1, "%s is named in after by %d open stories, %s, and each of them waits until it is accepted; after names only a story whose accepted change the story needs on main, and the pull order sets an order of preference, so drop %s from the after of each that does not need its change (flai edit <id> --after) (ADR-0188)",
			id, len(by), andList(by), id)
		c.res.Findings[len(c.res.Findings)-1].Stories = []string{id}
	}
}

// storyIDWord is a story ID as a whole word, in any form CanonicalID
// accepts: S-42, S-0042, s42.
var storyIDWord = regexp.MustCompile(`(?i)\bS-?\d+\b`)

// afterReason gives an advisory warning on each open story for each story
// in its after: that its "## Notes" section does not name, as a whole word
// in any padding, with the story in Stories, so a run scoped to another
// story leaves it out (S-0551, the after rule). An entry other rules report,
// one naming nothing, itself, or no story, is passed over, and so is a
// task's after:. It is advisory, as wip.after-hub is.
func (c *checker) afterReason() {
	for _, it := range c.items {
		if it.Archived || it.Type != workitem.Story || it.Closed() || len(it.After) == 0 {
			continue
		}
		named := map[string]bool{}
		if notes, ok := workitem.NarrativeSection(it.Body, "Notes"); ok {
			for _, w := range storyIDWord.FindAllString(notes.Text, -1) {
				named[workitem.CanonicalID(w)] = true
			}
		}
		seen := map[string]bool{}
		for _, e := range it.After {
			other := c.named(e)
			if other == nil || other.Type != workitem.Story || other.ID == it.ID || seen[other.ID] || named[other.ID] {
				continue
			}
			seen[other.ID] = true
			c.advise("wip.after-reason", it.Path, keyLine(it.Path, "after"), "%s names %s in after with no reason in its Notes: say there what %s reads from %s, or drop it from after (the after rule)",
				it.ID, other.ID, it.ID, other.ID)
			c.res.Findings[len(c.res.Findings)-1].Stories = []string{it.ID}
		}
	}
}

// plural is an item type's plural: stories, tasks.
func plural(typ string) string {
	if typ == workitem.Story {
		return "stories"
	}
	return typ + "s"
}

// afterCycle is the path from item back to itself through after:, when
// there is one and item has the lowest ID on it, so that a cycle is
// reported once. It follows only entries that after: may name: stories from
// a story, tasks of the same story from a task.
func (c *checker) afterCycle(item *workitem.Item, named func(string) *workitem.Item) []string {
	seen := map[string]bool{}
	var walk func(it *workitem.Item, path []string) []string
	walk = func(it *workitem.Item, path []string) []string {
		for _, e := range it.After {
			next := named(e)
			if next == nil || next.Type != item.Type || (item.Type == workitem.Task && next.Parent != item.Parent) || next.ID == it.ID {
				continue
			}
			if next.ID == item.ID {
				return append(path, next.ID)
			}
			if seen[next.ID] || next.ID < item.ID {
				continue
			}
			seen[next.ID] = true
			if found := walk(next, append(path, next.ID)); found != nil {
				return found
			}
		}
		return nil
	}
	return walk(item, []string{item.ID})
}

func (c *checker) narratives() {
	dir := c.repo.AgentsDir()
	active := map[string]bool{}
	for _, it := range c.items {
		if it.Type == workitem.Story && !it.Archived && c.inKind(it.Status, workflow.KindActive, workflow.KindWaiting) && c.write.story(it.ID) {
			if _, err := os.Stat(c.repo.NarrativePath(it.ID)); err != nil {
				c.add(Error, "narrative.missing", it.Path, keyLine(it.Path, "status"), "%s is %s but has no narrative; run flai stream open %s", it.ID, it.Status, it.ID)
			}
		}
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "S-*.md"))
	for _, path := range matches {
		want := strings.TrimSuffix(filepath.Base(path), ".md")
		if !c.write.story(want) {
			// a write's run reads only its stories' narratives; the index
			// still counts this one as a stream (RunItemWrite)
			active[want] = true
			continue
		}
		n, err := workitem.ReadNarrative(path)
		if err != nil {
			// The index lists it as unreadable (I-0129), so this is its one
			// finding, not an index that lists a stream with no narrative too.
			active[want] = true
			c.add(Error, "narrative.front-matter", path, 1, "%v", err)
			continue
		}
		if n.Stream != want {
			c.add(Error, "narrative.stream", path, keyLine(path, "stream"), "stream %q does not match file name %s", n.Stream, want)
		}
		active[want] = true
		story, ok := c.byID[want]
		switch {
		case !ok && c.unread.names(want):
			// the story's file does not parse: its item.unreadable is the finding
		case !ok:
			c.add(Warning, "narrative.orphan", path, 1, "no story %s exists", want)
		case story.Archived:
			c.add(Warning, "narrative.stale", path, 1, "story %s is archived; move this narrative to archive/agents", want)
		}
		if _, err := time.Parse(workitem.TimeFormat, n.Updated); err != nil {
			c.add(Warning, "narrative.updated", path, keyLine(path, "updated"), "updated %q is not a UTC timestamp", n.Updated)
		}
		for _, sec := range workitem.NarrativeSections {
			if !strings.Contains(n.Body, "\n## "+sec+"\n") {
				c.add(Warning, "narrative.section", path, 1, "missing %q section", "## "+sec)
			}
		}
		if ok && !story.Archived && c.inKind(story.Status, workflow.KindActive, workflow.KindWaiting) {
			c.narrativeState(path, story)
		}
	}
	indexPath := filepath.Join(dir, "index.md")
	if c.write != nil && !c.write.paths[filepath.Clean(indexPath)] {
		return // a write that did not write the index brings no finding on it
	}
	data, err := os.ReadFile(indexPath)
	if err != nil {
		if len(active) > 0 {
			c.add(Warning, "narrative.index", dir, 1, "index.md is missing; any flai command that touches items regenerates it")
		}
		return
	}
	for id := range active {
		if !strings.Contains(string(data), "["+id+"]") {
			c.add(Warning, "narrative.index", indexPath, 1, "index.md does not list %s; run flai stream log or flai move to regenerate", id)
		}
	}
	for _, id := range regexp.MustCompile(`\[(S-\d+)\]\(`).FindAllStringSubmatch(string(data), -1) {
		if !active[id[1]] {
			c.add(Warning, "narrative.index", indexPath, 1, "index.md lists %s which has no narrative in agents/", id[1])
		}
	}
}

// listItem is a line that opens a list item with something in it: a bullet
// or a number such as "1.", then text.
var listItem = regexp.MustCompile(`^\s*(?:[-*]|[0-9]+\.)\s+\S`)

// narrativeState flags the narrative at path of story, in progress or in
// review, whose ## Current state or ## Next steps is not written, by the test
// the close-out's narrative step applies (Section.Written, as flai verify's
// Unwritten reads it), or whose ## Next steps is not a list. Each finding is
// on the section's heading and advisory: a narrative is unwritten from flai
// stream open until its agent first writes it, and the close-out stops a
// story that reaches it so; failing --strict too would stop flai task done
// and the main branch's check in that window. A missing section is
// narrative.section's.
func (c *checker) narrativeState(path string, story *workitem.Item) {
	data, err := os.ReadFile(path)
	if err != nil {
		return // narrative.front-matter has read it already
	}
	text := string(data)
	if s, ok := workitem.NarrativeSection(text, workitem.CurrentState); ok && !s.Written() {
		c.advise("narrative.state", path, s.Line, "%s is %s and its narrative's ## Current state is empty or the template's placeholder; write what is true now with flai stream state %s --current, or the MCP tool stream_state", story.ID, story.Status, story.ID)
	}
	s, ok := workitem.NarrativeSection(text, workitem.NextSteps)
	switch {
	case !ok:
	case !s.Written():
		c.advise("narrative.state", path, s.Line, "%s is %s and its narrative's ## Next steps is empty or the template's placeholder; write them as a list, the very next action first, with flai stream state %s --next, or the MCP tool stream_state", story.ID, story.Status, story.ID)
	case !slices.ContainsFunc(strings.Split(s.Text, "\n"), listItem.MatchString):
		c.advise("narrative.state", path, s.Line, "%s's narrative's ## Next steps is not a list; write them as one, the very next action first, with flai stream state %s --next, or the MCP tool stream_state", story.ID, story.ID)
	}
}

func (c *checker) board() {
	b, err := c.repo.LoadBoard()
	if err != nil {
		c.add(Error, "board.front-matter", filepath.Join(c.repo.KanbanDir(), workitem.BoardFile), 1, "%v", err)
		return
	}
	flow := c.repo.Flow()
	counts := map[string]int{}
	for _, it := range c.items {
		if it.Type != workitem.Story || it.Archived {
			continue
		}
		if s, ok := flow.State(it.Status); ok {
			counts[s.Name]++
		}
	}
	// The states that read in the pull order, the one nearest the pull first:
	// ready and backlog on the baseline.
	// While the project's workflow file is refused, the limits and the
	// order's states are the baseline's, not the project's (flowRefused).
	refused := c.flowRefused()
	var ordered []string
	for _, s := range flow.States {
		if s.Limit && !refused {
			c.wipLimit(b, s, counts[s.Name])
		}
		if s.Order {
			ordered = append([]string{s.Name}, ordered...)
		}
	}
	if !refused {
		c.wipStates(b, flow)
	}
	for _, id := range b.Order {
		it, ok := c.byID[id]
		if !ok && c.unread.names(id) {
			continue // its file does not parse: its item.unreadable is the finding
		}
		if !ok || it.Archived {
			c.add(Warning, "board.order", b.Path, keyLine(b.Path, "order"), "order lists %s which is not on the board", id)
		} else if s, known := flow.State(it.Status); !refused && (!known || !s.Order) {
			c.add(Warning, "board.order", b.Path, keyLine(b.Path, "order"), "order lists %s which is %s; only %s stories belong in the pull order", id, it.Status, andList(ordered))
		}
	}
}

// wipLimit reports board.wip-limit when count stories in state s, a state
// with a limit, are more than the board's wip_limits give it, by its name or
// an alias. A waiting state over its limit, review on the baseline, waits on
// the operator's acceptance, so it warns without failing --strict; the others
// do (S-0243).
func (c *checker) wipLimit(b *workitem.Board, s workflow.State, count int) {
	limit := 0
	for _, name := range append([]string{s.Name}, s.Aliases...) {
		if l, ok := b.WIPLimits[name]; ok {
			limit = l
			break
		}
	}
	if limit <= 0 || count <= limit {
		return
	}
	line := keyLine(b.Path, "wip_limits")
	if s.Kind == workflow.KindWaiting {
		c.advise("board.wip-limit", b.Path, line, "%d stories in %s, limit %d", count, s.Name, limit)
	} else {
		c.add(Warning, "board.wip-limit", b.Path, line, "%d stories in %s, limit %d", count, s.Name, limit)
	}
}

// wipStates reports board.wip-state, a warning at its line, for each key of
// the board's wip_limits that names no state of flow with limit: true, by its
// name or an alias, as wipLimit reads it: Save writes only the limits of the
// limited states, so the next write of the board drops it without a word
// (ADR-0301 §6, I-0380).
func (c *checker) wipStates(b *workitem.Board, flow workflow.Workflow) {
	file := c.workflowRel()
	for _, key := range slices.Sorted(maps.Keys(b.WIPLimits)) {
		s, ok := flow.State(key)
		var why, fix string
		switch {
		case ok && s.Limit:
			continue
		case !ok:
			why = fmt.Sprintf("the workflow has no state %s and no state lists it as an alias", key)
			fix = fmt.Sprintf("add the state to %s with limit: true", file)
		case s.Name != key:
			why = fmt.Sprintf("%s is an alias of state %s, which has no limit: true", key, s.Name)
			fix = fmt.Sprintf("give state %s limit: true in %s", s.Name, file)
		default:
			why = fmt.Sprintf("state %s has no limit: true", key)
			fix = fmt.Sprintf("give state %s limit: true in %s", key, file)
		}
		c.add(Warning, "board.wip-state", b.Path, wipLimitLine(b.Path, key), "wip_limits gives %s a limit of %d, but %s, so the next write of the board drops the limit; %s, or remove the line (ADR-0301 §6)", key, b.WIPLimits[key], why, fix)
	}
}

// wipLimitLine is the 1-based line of key under the front matter's
// wip_limits, else the line of wip_limits itself.
func wipLimitLine(path, key string) int {
	at := keyLine(path, "wip_limits")
	f, err := os.Open(path)
	if err != nil {
		return at
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		l := sc.Text()
		switch {
		case n <= at:
		case l == "---" || (!strings.HasPrefix(l, " ") && !strings.HasPrefix(l, "\t") && strings.TrimSpace(l) != ""):
			return at
		case strings.HasPrefix(strings.TrimSpace(l), key+":"):
			return n
		}
	}
	return at
}
