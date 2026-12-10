package workitem

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/filelock"
)

// itemsLockWait is how long Save waits for another writer of a work item to
// finish with the items lock, and a writer of a narrative or the narratives'
// index with the narratives lock. A holder holds it for one read, change,
// and write of one file, and the index's once more, so the wait is far
// longer than any holder needs; the lock is the operating system's, freed
// when its holder dies, and never broken for its age (I-0140).
const itemsLockWait = 30 * time.Second

// ConflictError is a Save refused because another writer saved the item
// since it was read, changing parts of it this copy changes too (I-0175).
type ConflictError struct {
	ID string
	// Keys are the parts both changed: front-matter keys, "body" for what
	// is above the body's first section, and "body section ## Heading".
	Keys []string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("save %s: another writer changed it since it was read, and both changed %s, so nothing was written: read %s again and make the change again",
		e.ID, strings.Join(e.Keys, ", "), e.ID)
}

// lockItems takes the one lock every work item write is made under, an
// operating system lock on a file in .flai-cache, so that two writers do not
// each read a file, then write it, the second over the first (I-0175).
func (r *Repo) lockItems() (unlock func(), err error) {
	return lockFile(filepath.Join(r.CacheDir(), "items.lock"), itemsLockWait)
}

// LockCheckedWrites takes the lock a checked creation holds from its write
// until it keeps or removes the item, and a checked edit from its first save
// until it keeps or restores the edit, under which a reader that must not see
// such a write, such as flai serve's look judging holds, reads (I-0301,
// I-0328). It is apart from the items lock, which Save and Restore take while
// its holder holds this.
func (r *Repo) LockCheckedWrites() (unlock func(), err error) {
	return lockFile(filepath.Join(r.CacheDir(), "items-checked.lock"), itemsLockWait)
}

// lockNarratives takes the one lock every read-then-save of a narrative under
// wip/agents, and every write of wip/agents/index.md, is made under, an
// operating system lock on .flai-cache/narratives.lock, so that two writers
// do not each read a narrative, change their copy, and save it, the second
// over the first (I-0391). A holder reads the narrative after it takes the
// lock, never before. It is apart from the board lock, the items lock, and
// the checked-write lock, and is taken last: it may be taken while one of
// them is held, as a checked edit writes the index under the checked-write
// lock, and its holder takes no other lock, nor takes it again, since it is
// not reentrant.
func (r *Repo) lockNarratives() (unlock func(), err error) {
	return lockFile(filepath.Join(r.CacheDir(), "narratives.lock"), itemsLockWait)
}

// lockFile takes an operating system lock on a file; tests count its calls.
var lockFile = filelock.Lock

// ErrItemMoved is a Save refused because the item was read as active and its
// file was archived since: writing it would make the item again where it was,
// beside where it now is (I-0323).
var ErrItemMoved = errors.New("its file was archived since it was read")

// saveLocked is Save's write of it, made while the caller holds the items
// lock.
func (r *Repo) saveLocked(it *Item) error {
	if it.Path == "" {
		it.Path = filepath.Join(r.ItemDir(it.Type, it.Archived), FileName(it.ID, it.Title))
	}
	archive := ""
	if !it.Archived {
		archive = r.ItemDir(it.Type, true)
	}
	doc, err := mergeSaved(it, archive)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(it.Path), 0o755); err != nil {
		return err
	}
	if raiseUpdated(it) {
		doc = it.Marshal()
	}
	err = atomicfile.WriteFile(it.Path, []byte(doc), 0o644)
	parsed.stale(filepath.Dir(it.Path)) // this process's own write is seen by its next list (S-0606)
	if err != nil {
		return err
	}
	it.readAs = doc
	return nil
}

// SaveAll saves each item as Save does, under one hold of the items lock.
// An item Save would refuse, such as one with a *ConflictError, is refused
// alone and keyed by its ID in errs; the others are written, and written
// lists them in the order given. A lock that cannot be taken refuses them
// all.
func (r *Repo) SaveAll(items []*Item) (written []*Item, errs map[string]error) {
	errs = map[string]error{}
	if len(items) == 0 {
		return nil, errs
	}
	unlock, err := r.lockItems()
	if err != nil {
		for _, it := range items {
			errs[it.ID] = fmt.Errorf("save %s: %w", it.ID, err)
		}
		return nil, errs
	}
	defer unlock()
	for _, it := range items {
		if err := r.saveLocked(it); err != nil {
			errs[it.ID] = err
			continue
		}
		written = append(written, it)
	}
	return written, errs
}

// mergeSaved is the document Save writes for it, under the items lock: it as
// it is when it was made in memory, its file does not parse or is still what
// it was read as, or its file is missing and was not archived; otherwise it
// merged, part by part, with what another writer saved since, and it is then
// made the merged item. A part both changed differently, save updated, is a
// *ConflictError, and an active item whose file is now in archive, the
// archive folder of its type, is ErrItemMoved; archive is "" for an archived
// item.
func mergeSaved(it *Item, archive string) (string, error) {
	mine := it.Marshal()
	if it.readAs == "" {
		return mine, nil
	}
	data, err := os.ReadFile(it.Path)
	if os.IsNotExist(err) {
		if err := refuseMoved(it, archive); err != nil {
			return "", err
		}
		return mine, nil
	}
	if err != nil {
		return "", fmt.Errorf("save %s: read %s for what another writer saved since: %w", it.ID, it.Path, err)
	}
	// a file that does not parse holds no change to keep, and is written
	// over as before
	theirs, ok := canonical(string(data))
	if !ok || theirs == it.readAs || theirs == mine {
		return mine, nil
	}
	doc, both, err := merge3(it.readAs, mine, theirs)
	if err != nil {
		return "", fmt.Errorf("save %s: merge with what another writer saved: %w", it.ID, err)
	}
	if len(both) > 0 {
		return "", &ConflictError{ID: it.ID, Keys: both}
	}
	merged, err := ParseItem(doc)
	if err != nil {
		return "", fmt.Errorf("save %s: the merge with what another writer saved does not parse, so nothing was written (%w): read %s again and make the change again", it.ID, err, it.ID)
	}
	merged.Path, merged.Archived = it.Path, it.Archived
	*it = *merged
	return it.Marshal(), nil
}

// refuseMoved is ErrItemMoved for it, read from a file and missing at its
// path, when no file of it is left in its folder, so that no title change
// renamed it there, and one is in archive, its archive folder; nil when it
// was not archived, and Save writes it as before.
func refuseMoved(it *Item, archive string) error {
	if archive == "" {
		return nil
	}
	dir := filepath.Dir(it.Path)
	left, err := hasFileOf(dir, it.ID)
	if err != nil {
		return fmt.Errorf("save %s: %w", it.ID, err)
	}
	if left {
		return nil
	}
	archived, err := hasFileOf(archive, it.ID)
	if err != nil {
		return fmt.Errorf("save %s: %w", it.ID, err)
	}
	if !archived {
		return nil
	}
	return fmt.Errorf("save %s: %w: it is gone from %s and is in %s, so nothing was written: read %s again where it now is and make the change there, if it is still to make",
		it.ID, ErrItemMoved, dir, archive, it.ID)
}

// hasFileOf reports whether dir holds a work item file of id, named as
// FileName names it under any title; a dir that is gone holds none.
func hasFileOf(dir, id string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("look in %s for a file of %s: %w", dir, id, err)
	}
	for _, e := range entries {
		name := e.Name()
		if name == id+".md" || strings.HasPrefix(name, id+"-") && strings.HasSuffix(name, ".md") {
			return true, nil
		}
	}
	return false, nil
}

// raiseUpdated sets its updated to the later of its created and its last
// transition's at when it is before either, so that what Save writes keeps
// flai check's item.chronology however stale the writer's clock (I-0183), and
// reports whether it did. A stamp that does not parse is left for Validate.
func raiseUpdated(it *Item) bool {
	updated, err := time.Parse(TimeFormat, it.Updated)
	if err != nil {
		return false
	}
	floor := []string{it.Created}
	if n := len(it.Transitions); n > 0 {
		floor = append(floor, it.Transitions[n-1].At)
	}
	raised := updated
	for _, s := range floor {
		if at, err := time.Parse(TimeFormat, s); err == nil && at.After(raised) {
			raised = at
		}
	}
	if raised.Equal(updated) {
		return false
	}
	it.Updated = raised.UTC().Format(TimeFormat)
	return true
}

// Restore takes a write out of the work item file at path, under the items
// lock: wrote is what the write left there and before what it replaced. The
// file is given before when no other writer changed it since, or it is
// missing or one of the three does not parse; otherwise only the write's own
// change is taken out, part by part, keeping the other writers', and a part
// they changed too is a *ConflictError, with nothing written (S-0479, I-0175).
func (r *Repo) Restore(path string, wrote, before []byte) error {
	unlock, err := r.lockItems()
	if err != nil {
		return fmt.Errorf("restore %s: %w", path, err)
	}
	defer unlock()
	defer parsed.stale(filepath.Dir(path)) // this process's own write is seen by its next list (S-0606)
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("restore %s: read it for what another writer saved since: %w", path, err)
	}
	base, okBase := canonical(string(wrote))
	mine, okMine := canonical(string(before))
	cur, perr := ParseItem(string(data))
	// a file no other writer changed since, or one of the three that does
	// not parse, holds no change to keep
	if err != nil || perr != nil || !okBase || !okMine || bytes.Equal(data, wrote) || cur.Marshal() == base {
		return atomicfile.WriteFile(path, before, 0o644)
	}
	doc, both, err := merge3(base, mine, cur.Marshal())
	if err != nil {
		return fmt.Errorf("restore %s: merge with what another writer saved: %w", cur.ID, err)
	}
	if len(both) > 0 {
		return &ConflictError{ID: cur.ID, Keys: both}
	}
	merged, err := ParseItem(doc)
	if err != nil {
		return fmt.Errorf("restore %s: the merge with what another writer saved does not parse, so nothing was written (%w): read %s and take the change out by hand", cur.ID, err, cur.ID)
	}
	return atomicfile.WriteFile(path, []byte(merged.Marshal()), 0o644)
}

// canonical is doc as Marshal writes it, and whether it parses.
func canonical(doc string) (string, bool) {
	it, err := ParseItem(doc)
	if err != nil {
		return "", false
	}
	return it.Marshal(), true
}

// merge3 merges mine and theirs, two documents changed from base, part by
// part: each top-level front-matter key, and each section of the body, so
// that one writer's note and another's new child line are both kept. The
// parts both changed differently are returned by name, and the document
// then means nothing.
func merge3(base, mine, theirs string) (string, []string, error) {
	var fms, bodies [3]parts
	for i, d := range []string{base, mine, theirs} {
		fm, body, err := SplitFrontMatter(d)
		if err != nil {
			return "", nil, err
		}
		fms[i], bodies[i] = frontParts(fm), bodyParts(body)
	}
	fm, both := mergeParts(fms[0], fms[1], fms[2], func(k string) string { return k })
	body, bodyBoth := mergeParts(bodies[0], bodies[1], bodies[2], func(k string) string {
		if k == "" {
			return "body"
		}
		heading, _, _ := strings.Cut(k, "\x00")
		return "body section " + heading
	})
	return "---\n" + fm + "---\n" + body, append(both, bodyBoth...), nil
}

// mergeParts joins base's parts as mine and theirs changed them, in mine's
// order with theirs' new parts after the part they follow there, and returns
// the names of the parts both changed differently. A part one left as in
// base is the other's, and a part both changed alike is that; updated, both
// changed, is the later.
func mergeParts(base, mine, theirs parts, name func(key string) string) (string, []string) {
	order := slices.Clone(mine.order)
	for i, k := range theirs.order {
		if slices.Contains(order, k) {
			continue
		}
		at := 0
		if i > 0 {
			at = slices.Index(order, theirs.order[i-1]) + 1
		}
		order = slices.Insert(order, at, k)
	}
	var b strings.Builder
	var both []string
	for _, k := range order {
		bp, mp, tp := base.text[k], mine.text[k], theirs.text[k]
		switch {
		case mp == bp:
			b.WriteString(tp)
		case tp == bp, mp == tp:
			b.WriteString(mp)
		case k == "updated":
			// "updated: " and a TimeFormat stamp, which sorts as it reads
			b.WriteString(max(mp, tp))
		default:
			both = append(both, name(k))
		}
	}
	return b.String(), both
}

// parts is a document cut into named parts, each with its lines, in the
// order written; a part a document lacks is empty.
type parts struct {
	order []string
	text  map[string]string
}

func (p *parts) add(key, line string) {
	if p.text == nil {
		p.text = map[string]string{}
	}
	if _, seen := p.text[key]; !seen {
		p.order = append(p.order, key)
	}
	p.text[key] += line
}

// frontParts cuts front matter as UnknownFields does: a line that starts a
// top-level key starts its part, named by the key, and every other line,
// indented or not, belongs to the key above.
func frontParts(fm string) parts {
	var p parts
	key := ""
	for _, line := range strings.SplitAfter(fm, "\n") {
		if line == "" {
			continue
		}
		if m := topKey.FindStringSubmatch(line); m != nil {
			key = m[1]
		}
		p.add(key, line)
	}
	return p
}

// bodyParts cuts a body at its "## " section headings: what is above the
// first is the part named "", and each section is a part named by its
// heading and how many sections above it have that heading.
func bodyParts(body string) parts {
	var p parts
	key := ""
	seen := map[string]int{}
	for _, line := range strings.SplitAfter(body, "\n") {
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "## ") {
			heading := strings.TrimRight(line, "\n")
			key = fmt.Sprintf("%s\x00%d", heading, seen[heading])
			seen[heading]++
		}
		p.add(key, line)
	}
	return p
}
