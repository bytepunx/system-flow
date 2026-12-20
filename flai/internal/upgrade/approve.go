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

// FileStatus is one file of a session with its approval and its lines' counts per class.
type FileStatus struct {
	Path       string         `json:"path"`
	Class      string         `json:"class"`
	Status     string         `json:"status"`
	Counts     map[string]int `json:"counts"`
	ApprovedBy string         `json:"approved_by,omitempty"`
	ApprovedAt string         `json:"approved_at,omitempty"`
}

// Status is a session with each file's status and counts.
type Status struct {
	Session  *Session     `json:"session"`
	Files    []FileStatus `json:"files"`
	Pending  int          `json:"pending"`
	Approved int          `json:"approved"`
}

// StatusOf reads the session open in the main checkout at root, sends back to
// pending each approved file changed on disk since (saving the session when
// any is), and classes each file's lines in the worktree against its base,
// the new template, and the project's file as main held it when the session
// started, from the copies Start kept (ADR-0398 §3, §5). It answers
// ErrNoSession when no session is open.
func StatusOf(root string) (*Status, error) {
	s, err := Load(root)
	if err != nil {
		return nil, err
	}
	if s.Refresh() {
		if err := Save(root, s); err != nil {
			return nil, err
		}
	}
	st := &Status{Session: s, Files: make([]FileStatus, 0, len(s.Files))}
	for _, f := range s.Files {
		counts, err := classCounts(root, s, f)
		if err != nil {
			return nil, err
		}
		st.Files = append(st.Files, FileStatus{
			Path:       f.Path,
			Class:      f.Class,
			Status:     f.Status,
			Counts:     counts,
			ApprovedBy: f.ApprovedBy,
			ApprovedAt: f.ApprovedAt,
		})
		if f.Status == StatusApproved {
			st.Approved++
		} else {
			st.Pending++
		}
	}
	return st, nil
}

// classCounts classes the worktree's copy of f and counts its lines per
// class; a file absent on every side has no lines.
func classCounts(root string, s *Session, f File) (map[string]int, error) {
	var base []byte
	hasBase := false
	if f.HasBase {
		b, ok, err := BaseCopy(root, f.Path)
		if err != nil {
			return nil, err
		}
		base, hasBase = b, ok
	}
	tmpl, _, err := TemplateCopy(root, f.Path)
	if err != nil {
		return nil, err
	}
	project, _, err := ProjectCopy(root, f.Path)
	if err != nil {
		return nil, err
	}
	result, err := os.ReadFile(filepath.Join(s.Worktree, filepath.FromSlash(f.Path)))
	if errors.Is(err, fs.ErrNotExist) {
		result, err = nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s in the template upgrade's worktree %s to class its lines: %w", f.Path, s.Worktree, err)
	}
	if base == nil && tmpl == nil && project == nil && result == nil {
		return map[string]int{}, nil
	}
	return Classify(base, hasBase, tmpl, project, result).Counts(), nil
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
			slash := filepath.ToSlash(p)
			if filepath.IsAbs(p) || strings.HasPrefix(slash, "/") {
				return nil, fmt.Errorf("approve %s in the template upgrade: the path is absolute; give it from the project's root as flai upgrade status lists it", p)
			}
			clean := path.Clean(slash)
			if s.File(clean) == nil {
				return nil, fmt.Errorf("approve %s in the template upgrade to v%s: the upgrade did not change it, so it is not among the session's files; flai upgrade status lists the files", p, strings.TrimPrefix(s.To, "v"))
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

// approve loads and refreshes the session, approves the files pick selects,
// and saves it. It hashes every selected file before changing any, so that a
// failure approves none.
func approve(root, by string, now time.Time, pick func(*Session) (map[string]bool, error)) ([]string, error) {
	s, err := Load(root)
	if err != nil {
		return nil, err
	}
	refreshed := s.Refresh()
	want, err := pick(s)
	if err != nil {
		return nil, err
	}
	hashes := map[string]string{}
	for p := range want {
		h, err := DiskHash(s.Worktree, p)
		if err != nil {
			return nil, fmt.Errorf("approve %s in the template upgrade: %w", p, err)
		}
		hashes[p] = h
	}
	at := now.UTC().Format(time.RFC3339)
	approved := []string{}
	for i := range s.Files {
		f := &s.Files[i]
		h, ok := hashes[f.Path]
		if !ok {
			continue
		}
		f.Status, f.ApprovedHash, f.ApprovedBy, f.ApprovedAt = StatusApproved, h, by, at
		approved = append(approved, f.Path)
	}
	if len(approved) > 0 || refreshed {
		if err := Save(root, s); err != nil {
			return nil, err
		}
	}
	return approved, nil
}
