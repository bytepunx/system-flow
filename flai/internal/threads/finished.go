package threads

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// No thread is left open on a finished item, and none is opened on one
// (ADR-0365): nobody works it, so nobody reads the thread.

// FinishedError refuses to open a thread on an item that is done, cancelled,
// or archived.
type FinishedError struct {
	Item  string // the item's ID
	State string // the state it is in, and whether it is archived
}

func (e *FinishedError) Error() string {
	return fmt.Sprintf("%s is %s, and no thread is opened on a finished item: open it on a document or an open story instead", e.Item, e.State)
}

// finished is the *FinishedError for an anchor on a finished item, and nil
// for any other, one on an item that no longer exists included.
func finished(r *workitem.Repo, a Anchor) error {
	id := itemOf(r, a)
	if id == "" {
		return nil
	}
	it, err := r.Get(id)
	if err != nil || (!it.Closed() && !it.Archived) {
		return nil //nolint:nilerr // an item that cannot be read is not known to be finished
	}
	state := it.Status
	if it.Archived {
		state += " and archived"
	}
	return &FinishedError{Item: it.ID, State: state}
}

// NewByFlai opens a thread of flai's own, such as a failed teardown's or a
// send back's, where New refuses one on a finished item: there it opens on
// system-flow.yaml, saying so, and records in its story field the story the
// item is or belongs to, so that none is lost and the story's acceptance or
// cancellation resolves it (S-0965).
func NewByFlai(r *workitem.Repo, opt NewOptions) (*Thread, error) {
	th, err := New(r, opt)
	var f *FinishedError
	if !errors.As(err, &f) {
		return th, err
	}
	opt.On, opt.Heading = manifest.File, ""
	opt.Text = strings.TrimSpace(opt.Text) + fmt.Sprintf("\n\nThis thread is on `%s` because %s is %s.", manifest.File, f.Item, f.State)
	opt.story = storyOfItem(r, f.Item)
	return New(r, opt)
}

// OpenByFlai returns the open threads titled title that author, flai under
// one of its names, opened on on, an item or a path, or on system-flow.yaml
// in its place, as NewByFlai does. A thread there whose story field names
// another story than on's is not on's.
func OpenByFlai(r *workitem.Repo, on, author, title string) ([]*Thread, error) {
	title = workitem.CleanTitle(title)
	all, err := List(r)
	if err != nil {
		return nil, err
	}
	id := workitem.CanonicalID(on)
	story := workitem.CanonicalID(storyOfItem(r, on))
	var out []*Thread
	for _, th := range all {
		inPlace := th.Anchor.Path == manifest.File && (th.Story == "" || workitem.CanonicalID(th.Story) == story)
		if th.Open() && th.Opener() == author && th.Title == title &&
			(th.Anchor.Path == on || inPlace || th.Anchor.Item != "" && workitem.CanonicalID(th.Anchor.Item) == id) {
			out = append(out, th)
		}
	}
	return out, nil
}

// OnCancelled returns the threads a cancellation of id resolves, in thread
// ID order: those open or answered on it, on each item cancelled with it,
// and on each task of theirs that was done already.
func OnCancelled(r *workitem.Repo, id string, with []workitem.Cascaded) ([]*Thread, error) {
	ids, err := cancelledItems(r, id, with)
	if err != nil {
		return nil, err
	}
	return OnItems(r, ids)
}

// ResolveCancelled resolves the threads OnCancelled returns, each with an
// entry naming the cancellation, and returns their IDs.
func ResolveCancelled(r *workitem.Repo, id string, with []workitem.Cascaded, author string, now time.Time) ([]string, error) {
	ids, err := cancelledItems(r, id, with)
	if err != nil {
		return nil, err
	}
	reason := id + " was cancelled"
	if len(with) > 0 {
		reason += ", with everything open under it"
	}
	return ResolveOnItems(r, ids, author, reason, now)
}

// cancelledItems is the cancelled item, what was cancelled with it, and the
// tasks of theirs that closed before.
func cancelledItems(r *workitem.Repo, id string, with []workitem.Cascaded) ([]string, error) {
	ids := []string{id}
	for _, c := range with {
		ids = append(ids, c.ID)
	}
	cancelled := map[string]bool{}
	for _, id := range ids {
		cancelled[id] = true
	}
	items, err := r.List(false)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		if it.Type == workitem.Task && cancelled[it.Parent] && !cancelled[it.ID] {
			ids = append(ids, it.ID)
		}
	}
	return ids, nil
}

// itemOf is the canonical ID of the item an anchor is on: the one it names,
// the one whose file its path is, or the story whose narrative its path is
// (S-0965). Empty for any other.
func itemOf(r *workitem.Repo, a Anchor) string {
	if a.Item != "" {
		return workitem.CanonicalID(a.Item)
	}
	if id := itemAt(r, a.Path); id != "" {
		return id
	}
	return narrativeAt(r, a.Path)
}

// narrativeFile is a narrative's file name, the story's ID its first group.
var narrativeFile = regexp.MustCompile(`^(S-[0-9]+)\.md$`)

// narrativeAt is the canonical ID of the story a repository path is the
// narrative of, live or archived, whether or not the file is there still:
// archiving a story moves its narrative. Empty for any other path.
func narrativeAt(r *workitem.Repo, rel string) string {
	rel = path.Clean(filepath.ToSlash(strings.TrimSpace(rel)))
	m := narrativeFile.FindStringSubmatch(path.Base(rel))
	if m == nil {
		return ""
	}
	for _, dir := range []string{r.AgentsDir(), filepath.Join(r.ArchiveDir(), "agents")} {
		if d, err := filepath.Rel(r.MainRoot, dir); err == nil && path.Dir(rel) == filepath.ToSlash(d) {
			return workitem.CanonicalID(m[1])
		}
	}
	return ""
}

// itemFile is an item's file name, the ID its first group.
var itemFile = regexp.MustCompile(`^([EST]-[0-9]+)-.*\.md$`)

// itemAt is the canonical ID of the item a repository path is the file of,
// live or archived, whether or not the file is there still: archiving an
// item moves its file. Empty for any other path.
func itemAt(r *workitem.Repo, rel string) string {
	rel = path.Clean(filepath.ToSlash(strings.TrimSpace(rel)))
	m := itemFile.FindStringSubmatch(path.Base(rel))
	wip, err := filepath.Rel(r.MainRoot, r.WipDir())
	if m == nil || err != nil {
		return ""
	}
	folder := path.Dir(path.Dir(rel))
	if wip = filepath.ToSlash(wip); folder != wip+"/kanban" && folder != wip+"/archive/kanban" {
		return ""
	}
	return workitem.CanonicalID(m[1])
}
