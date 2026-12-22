package upgrade

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// FileStatus is one file of a session with its approval, its lines' counts
// per class, and its blocks' counts per decision.
type FileStatus struct {
	Path        string         `json:"path"`
	Class       string         `json:"class"`
	Status      string         `json:"status"`
	Counts      map[string]int `json:"counts"`
	BlockCounts map[string]int `json:"block_counts"` // the file's blocks as Start left it, per decision
	ApprovedBy  string         `json:"approved_by,omitempty"`
	ApprovedAt  string         `json:"approved_at,omitempty"`
}

// Status is a session with each file's status and counts: a template
// upgrade's, with Session, or a story's rebase merge, with Rebase.
type Status struct {
	Session     *Session       `json:"session"`
	Rebase      *RebaseMerge   `json:"rebase,omitempty"` // the story's rebase merge, for a status of one
	Files       []FileStatus   `json:"files"`
	Pending     int            `json:"pending"`
	Approved    int            `json:"approved"`
	BlockCounts map[string]int `json:"block_counts"` // every file's blocks as Start left them, per decision
}

// StatusOf reads the session open in the main checkout at root, sends back to
// pending each approved file changed on disk since (saving the session when
// any is), and classes each file's lines in the worktree against its base,
// the new template, and the project's file as main held it when the session
// started, from the copies Start kept (ADR-0398 §3, §5). It counts each
// file's blocks as Start left it per decision. It answers ErrNoSession when
// no session is open.
func StatusOf(root string) (*Status, error) { return StatusIn(TemplateStore(root)) }

// StatusIn is StatusOf for the session st keeps, a template upgrade's or a
// story's rebase merge.
func StatusIn(st Store) (*Status, error) {
	l, err := st.update(refreshLedger)
	if err != nil {
		return nil, err
	}
	files := l.ledgerFiles()
	out := &Status{Files: make([]FileStatus, 0, len(files)), BlockCounts: blockCounts(nil)}
	switch r := l.(type) {
	case *Session:
		out.Session = r
	case *RebaseMerge:
		out.Rebase = r
	}
	for _, f := range files {
		fb, err := inspect(st, l, f)
		if err != nil {
			return nil, err
		}
		out.Files = append(out.Files, fb.FileStatus)
		if f.Status == StatusApproved {
			out.Approved++
		} else {
			out.Pending++
		}
		for d, n := range fb.BlockCounts {
			out.BlockCounts[d] += n
		}
	}
	return out, nil
}

// refresh is an Update change that sends back to pending each approved file
// changed on disk since its approval.
func refresh(s *Session) (bool, error) { return refreshLedger(s) }

// refreshLedger is refresh for a session whichever Store keeps it.
func refreshLedger(l ledger) (bool, error) { return l.Refresh(), nil }

// sides is a session file's base, new template, and project copies, as Start
// kept them; a nil copy is one Start kept none of.
type sides struct {
	base, template, project []byte
	hasBase                 bool
}

// none reports whether Start kept no copy of the file at all.
func (sd sides) none() bool { return sd.base == nil && sd.template == nil && sd.project == nil }

// readSides reads the copies st keeps of f.
func readSides(st Store, f File) (sides, error) {
	var sd sides
	if f.HasBase {
		b, ok, err := readKept(st, st.sideFolder(sideBase), f.Path)
		if err != nil {
			return sides{}, err
		}
		sd.base, sd.hasBase = b, ok
	}
	var err error
	if sd.template, _, err = readKept(st, st.sideFolder(sideTemplate), f.Path); err != nil {
		return sides{}, err
	}
	if sd.project, _, err = readKept(st, st.sideFolder(sideProject), f.Path); err != nil {
		return sides{}, err
	}
	return sd, nil
}

// diskProvenance classes the worktree's copy of f against its sides; a file
// absent on every side has no lines.
func diskProvenance(st Store, l ledger, f File, sd sides) (*Provenance, error) {
	wt := l.ledgerWorktree()
	result, err := os.ReadFile(filepath.Join(wt, filepath.FromSlash(f.Path)))
	if errors.Is(err, fs.ErrNotExist) {
		result, err = nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s in %s %s to class its lines: %w", f.Path, st.words().worktree, wt, err)
	}
	if sd.none() && result == nil {
		return &Provenance{Lines: []Line{}, Blocks: []Block{}}, nil
	}
	return Classify(sd.base, sd.hasBase, sd.template, sd.project, result), nil
}

// inspect reads f of l from the copies st keeps and from the worktree: its
// status, its blocks as the session's start left it with their decisions and
// conversations, the decisions that match none of them, and its lines on
// disk, those in the place of a settled block classed settled.
func inspect(st Store, l ledger, f File) (*FileBlocks, error) {
	sd, err := readSides(st, f)
	if err != nil {
		return nil, err
	}
	disk, err := diskProvenance(st, l, f, sd)
	if err != nil {
		return nil, err
	}
	start := st.start(sd)
	blocks, stale, err := startBlocks(st, l, f, start)
	if err != nil {
		return nil, err
	}
	settle(start, disk, blocks)
	lines := disk.Lines
	if lines == nil {
		lines = []Line{}
	}
	return &FileBlocks{
		FileStatus: FileStatus{
			Path:        f.Path,
			Class:       f.Class,
			Status:      f.Status,
			Counts:      disk.Counts(),
			BlockCounts: blockCounts(blocks),
			ApprovedBy:  f.ApprovedBy,
			ApprovedAt:  f.ApprovedAt,
		},
		Blocks: blocks,
		Stale:  stale,
		Lines:  lines,
	}, nil
}

// sessionPath answers p as l holds it, cleaned and with forward slashes,
// refusing an absolute path or one l does not hold; what names the action
// for the refusal.
func sessionPath(st Store, l ledger, p, what string) (string, error) {
	slash := filepath.ToSlash(p)
	if filepath.IsAbs(p) || strings.HasPrefix(slash, "/") {
		w := st.words()
		return "", fmt.Errorf("%s %s in %s: the path is absolute; give it from the project's root as %s lists it", what, p, w.name, w.status)
	}
	clean := path.Clean(slash)
	if l.File(clean) == nil {
		return "", l.notHeld(what, p)
	}
	return clean, nil
}

// Approve approves each path as it is on disk in the worktree of the session
// open in the main checkout at root, recording its hash, by, and now, after
// sending back to pending each approved file changed since (ADR-0398 §5). It
// refuses an absolute path or one the session does not hold before changing
// anything, and answers the paths approved in the session's order.
func Approve(root string, paths []string, by string, now time.Time) ([]string, error) {
	return ApproveIn(TemplateStore(root), paths, by, now)
}

// ApproveIn is Approve for the session st keeps.
func ApproveIn(st Store, paths []string, by string, now time.Time) ([]string, error) {
	return approve(st, by, now, func(l ledger) (map[string]bool, error) {
		want := map[string]bool{}
		for _, p := range paths {
			clean, err := sessionPath(st, l, p, "approve")
			if err != nil {
				return nil, err
			}
			want[clean] = true
		}
		return want, nil
	})
}

// ApproveAll approves every pending file of the session open in the main
// checkout at root, as Approve does, and answers the paths approved; none
// pending is no error.
func ApproveAll(root, by string, now time.Time) ([]string, error) {
	return ApproveAllIn(TemplateStore(root), by, now)
}

// ApproveAllIn is ApproveAll for the session st keeps.
func ApproveAllIn(st Store, by string, now time.Time) ([]string, error) {
	return approve(st, by, now, func(l ledger) (map[string]bool, error) {
		want := map[string]bool{}
		for _, f := range l.ledgerFiles() {
			if f.Status != StatusApproved {
				want[f.Path] = true
			}
		}
		return want, nil
	})
}

// approve refreshes the session, approves the files pick selects, and saves
// it, under the session's lock. It hashes every selected file before
// changing any, so that a failure approves none.
func approve(st Store, by string, now time.Time, pick func(ledger) (map[string]bool, error)) ([]string, error) {
	var approved []string
	_, err := st.update(func(l ledger) (bool, error) {
		refreshed := l.Refresh()
		want, err := pick(l)
		if err != nil {
			return false, err
		}
		wt := l.ledgerWorktree()
		hashes := map[string]string{}
		for p := range want {
			h, err := DiskHash(wt, p)
			if err != nil {
				return false, fmt.Errorf("approve %s in %s: %w", p, st.words().name, err)
			}
			hashes[p] = h
		}
		at := now.UTC().Format(time.RFC3339)
		approved = []string{}
		files := l.ledgerFiles()
		for i := range files {
			f := &files[i]
			h, ok := hashes[f.Path]
			if !ok {
				continue
			}
			f.Status, f.ApprovedHash, f.ApprovedBy, f.ApprovedAt = StatusApproved, h, by, at
			approved = append(approved, f.Path)
		}
		return len(approved) > 0 || refreshed, nil
	})
	if err != nil {
		return nil, err
	}
	return approved, nil
}
