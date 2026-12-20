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

// Status is a session with each file's status and counts.
type Status struct {
	Session     *Session       `json:"session"`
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
func StatusOf(root string) (*Status, error) {
	s, err := Update(root, refresh)
	if err != nil {
		return nil, err
	}
	st := &Status{Session: s, Files: make([]FileStatus, 0, len(s.Files)), BlockCounts: blockCounts(nil)}
	for _, f := range s.Files {
		fb, err := inspect(root, s, f)
		if err != nil {
			return nil, err
		}
		st.Files = append(st.Files, fb.FileStatus)
		if f.Status == StatusApproved {
			st.Approved++
		} else {
			st.Pending++
		}
		for d, n := range fb.BlockCounts {
			st.BlockCounts[d] += n
		}
	}
	return st, nil
}

// refresh is an Update change that sends back to pending each approved file
// changed on disk since its approval.
func refresh(s *Session) (bool, error) { return s.Refresh(), nil }

// sides is a session file's base, new template, and project copies, as Start
// kept them; a nil copy is one Start kept none of.
type sides struct {
	base, template, project []byte
	hasBase                 bool
}

// none reports whether Start kept no copy of the file at all.
func (sd sides) none() bool { return sd.base == nil && sd.template == nil && sd.project == nil }

// readSides reads the copies Start kept of f in the main checkout at root.
func readSides(root string, f File) (sides, error) {
	var sd sides
	if f.HasBase {
		b, ok, err := BaseCopy(root, f.Path)
		if err != nil {
			return sides{}, err
		}
		sd.base, sd.hasBase = b, ok
	}
	var err error
	if sd.template, _, err = TemplateCopy(root, f.Path); err != nil {
		return sides{}, err
	}
	if sd.project, _, err = ProjectCopy(root, f.Path); err != nil {
		return sides{}, err
	}
	return sd, nil
}

// diskProvenance classes the worktree's copy of f against its sides; a file
// absent on every side has no lines.
func diskProvenance(s *Session, f File, sd sides) (*Provenance, error) {
	result, err := os.ReadFile(filepath.Join(s.Worktree, filepath.FromSlash(f.Path)))
	if errors.Is(err, fs.ErrNotExist) {
		result, err = nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s in the template upgrade's worktree %s to class its lines: %w", f.Path, s.Worktree, err)
	}
	if sd.none() && result == nil {
		return &Provenance{Lines: []Line{}, Blocks: []Block{}}, nil
	}
	return Classify(sd.base, sd.hasBase, sd.template, sd.project, result), nil
}

// inspect reads f of s from the copies Start kept in the main checkout at
// root and from the worktree: its status, its blocks as Start left it with
// their decisions and conversations, the decisions that match none of them,
// and its lines on disk, those in the place of a settled block classed
// settled.
func inspect(root string, s *Session, f File) (*FileBlocks, error) {
	sd, err := readSides(root, f)
	if err != nil {
		return nil, err
	}
	disk, err := diskProvenance(s, f, sd)
	if err != nil {
		return nil, err
	}
	start := startProvenance(sd)
	blocks, stale, err := startBlocks(root, s, f, start)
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

// sessionPath answers p as the session holds it, cleaned and with forward
// slashes, refusing an absolute path or one the session does not hold; what
// names the action for the refusal.
func sessionPath(s *Session, p, what string) (string, error) {
	slash := filepath.ToSlash(p)
	if filepath.IsAbs(p) || strings.HasPrefix(slash, "/") {
		return "", fmt.Errorf("%s %s in the template upgrade: the path is absolute; give it from the project's root as flai upgrade status lists it", what, p)
	}
	clean := path.Clean(slash)
	if s.File(clean) == nil {
		return "", fmt.Errorf("%s %s in the template upgrade to v%s: the upgrade did not change it, so it is not among the session's files; flai upgrade status lists the files", what, p, strings.TrimPrefix(s.To, "v"))
	}
	return clean, nil
}

// Approve approves each path as it is on disk in the worktree of the session
// open in the main checkout at root, recording its hash, by, and now, after
// sending back to pending each approved file changed since (ADR-0398 §5). It
// refuses an absolute path or one the session does not hold before changing
// anything, and answers the paths approved in the session's order.
func Approve(root string, paths []string, by string, now time.Time) ([]string, error) {
	return approve(root, by, now, func(s *Session) (map[string]bool, error) {
		want := map[string]bool{}
		for _, p := range paths {
			clean, err := sessionPath(s, p, "approve")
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
	return approve(root, by, now, func(s *Session) (map[string]bool, error) {
		want := map[string]bool{}
		for _, f := range s.Files {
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
func approve(root, by string, now time.Time, pick func(*Session) (map[string]bool, error)) ([]string, error) {
	var approved []string
	_, err := Update(root, func(s *Session) (bool, error) {
		refreshed := s.Refresh()
		want, err := pick(s)
		if err != nil {
			return false, err
		}
		hashes := map[string]string{}
		for p := range want {
			h, err := DiskHash(s.Worktree, p)
			if err != nil {
				return false, fmt.Errorf("approve %s in the template upgrade: %w", p, err)
			}
			hashes[p] = h
		}
		at := now.UTC().Format(time.RFC3339)
		approved = []string{}
		for i := range s.Files {
			f := &s.Files[i]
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
