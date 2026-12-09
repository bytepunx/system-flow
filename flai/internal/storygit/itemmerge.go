package storygit

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// ErrWorkItemNotSettled marks a work item file that MergeWorkItem cannot merge.
var ErrWorkItemNotSettled = errors.New("the work item file is not settled by flai's move notes; resolve the stop by hand")

// moveNote is a line a move with a reason appends at the end of an item's
// body, as workitem's Repo.Move writes it: "- <UTC time>: moved to <state>:
// <reason>". A move without a reason appends none.
var moveNote = regexp.MustCompile(`^- \d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z: moved to [^\s:]+: .+$`)

// notesHeading opens the section a move's note goes under; a body without
// one gets it with the first note.
const notesHeading = "## Notes"

// MergeWorkItem merges a work item file from a stopped rebase's three versions
// when one side changes its body only by flai's move notes (S-0922).
//
// One side's body must be base's with only move notes appended at its end, as
// a move with a reason appends them, the Notes heading included when base has
// none; the other side's body may change in any way. The bodies merge by
// lines, the notes kept where they were appended, and at one place ours' lines
// go first, then theirs'. The front matter merges key by key, as
// MergeMarkdown's does: a key one side changes takes that side's value,
// updated changed by both takes the later time, and any other key both change
// differently is not settled. ours is the branch being rebased onto and
// theirs the commit being replayed, as Stages names them. A file it cannot
// settle, as when both sides change the body beyond move notes or the merged
// file is not a work item, is an error wrapping ErrWorkItemNotSettled that
// says why.
func MergeWorkItem(base, ours, theirs string) (string, error) {
	b, err := cutItem("base", base)
	if err != nil {
		return "", err
	}
	o, err := cutItem("ours", ours)
	if err != nil {
		return "", err
	}
	t, err := cutItem("theirs", theirs)
	if err != nil {
		return "", err
	}
	oNotes, tNotes := onlyMoveNotes(b.body, o.body), onlyMoveNotes(b.body, t.body)
	switch {
	case !oNotes && !tNotes:
		return "", itemNotSettled("both sides change the body beyond flai's move notes")
	case oNotes && opensNotes(b.body, o.body) && t.body != b.body,
		tNotes && opensNotes(b.body, t.body) && o.body != b.body:
		return "", itemNotSettled("one side's move notes open the Notes section while the other side changes the body")
	}
	bl, _ := splitLines(b.body)
	ol, oNewline := splitLines(o.body)
	tl, tNewline := splitLines(t.body)
	body, ok := merge3(bl, ol, tl, false, nil)
	if !ok {
		return "", itemNotSettled("both sides change the body at one place")
	}
	front, unsettled := mergeFrontMatter(b.front, o.front, t.front)
	if len(unsettled) > 0 {
		return "", itemNotSettled("%s", strings.Join(unsettled, "; "))
	}
	text := renderItem(front, body, oNewline || tNewline)
	it, err := workitem.ParseItem(text)
	switch {
	case err != nil:
		return "", itemNotSettled("the merged file is not a work item: %v", err)
	case it.ID == "":
		return "", itemNotSettled("the merged file's front matter has no id")
	}
	return text, nil
}

// WorkItemFiles says whether a path, as git names it, is a work item file of
// the checkout at dir, which MergeWorkItem merges at a stop: a markdown file
// directly in the epics, stories, or tasks folder of the kanban folder under
// its manifest's wip folder. A checkout whose manifest cannot be read has
// none.
func WorkItemFiles(dir string) func(path string) bool {
	m, err := manifest.Load(filepath.Join(dir, manifest.File))
	if err != nil {
		return func(string) bool { return false }
	}
	wip := strings.Trim(path.Clean(filepath.ToSlash(m.Layout["wip"])), "/")
	folders := make([]string, 0, len(workitem.Types))
	for _, typ := range workitem.Types {
		folders = append(folders, path.Join(wip, "kanban", workitem.Folder(typ)))
	}
	return func(p string) bool { return strings.HasSuffix(p, ".md") && slices.Contains(folders, path.Dir(p)) }
}

// workItemMerge is the merge of the work item files of the checkout at dir,
// whose stop it reads with r: each written there merged with MergeWorkItem.
func workItemMerge(r execx.Runner, dir string) MergedFiles {
	return MergedFiles{
		Match: WorkItemFiles(dir),
		Merge: func(p string) error {
			base, ours, theirs, err := Stages(r, dir, p)
			if err != nil {
				return err
			}
			merged, err := MergeWorkItem(base, ours, theirs)
			if err != nil {
				return fmt.Errorf("merge %s: %w", p, err)
			}
			if err := atomicfile.WriteFile(filepath.Join(dir, filepath.FromSlash(p)), []byte(merged), 0o644); err != nil {
				return fmt.Errorf("write %s merged in %s: %w; check that it is writable and sync again", p, dir, err)
			}
			return nil
		},
	}
}

// cutItemFile is one version of a work item file: its front matter cut by its
// top-level keys, and its body.
type cutItemFile struct {
	front *frontMatter
	body  string
}

// cutItem cuts one version of a work item file, named side in errors, into
// its front matter by top-level keys and its body.
func cutItem(side, text string) (cutItemFile, error) {
	fm, body, err := workitem.SplitFrontMatter(text)
	if err != nil {
		return cutItemFile{}, itemNotSettled("%s has no front matter a work item has: %v", side, err)
	}
	lines, _ := splitLines(fm)
	return cutItemFile{front: &frontMatter{open: "---", close: "---", entries: frontEntries(lines)}, body: body}, nil
}

// onlyMoveNotes says whether side is base, or base with only move notes
// appended at its end as a move with a reason appends them: after base's
// trailing newlines are cut to one, and after a Notes heading when base has
// none.
func onlyMoveNotes(base, side string) bool {
	if side == base {
		return true
	}
	head := strings.TrimRight(base, "\n") + "\n"
	rest, ok := strings.CutPrefix(side, head)
	if !ok {
		return false
	}
	if !hasNotes(head) {
		if rest, ok = strings.CutPrefix(rest, "\n"+notesHeading+"\n"); !ok {
			return false
		}
	}
	if rest == "" || !strings.HasSuffix(rest, "\n") {
		return false
	}
	for _, l := range strings.Split(strings.TrimSuffix(rest, "\n"), "\n") {
		if !moveNote.MatchString(l) {
			return false
		}
	}
	return true
}

// opensNotes says whether side, base with only move notes appended, added the
// Notes heading base lacks.
func opensNotes(base, side string) bool {
	return side != base && !hasNotes(strings.TrimRight(base, "\n")+"\n")
}

// hasNotes says whether body has a Notes heading, as a move judges it before
// appending its note.
func hasNotes(body string) bool {
	return strings.Contains(body, "\n"+notesHeading) || strings.HasPrefix(body, notesHeading)
}

// renderItem writes the merged work item file: its front matter, then its
// body's lines, ending in a newline when a side's body did.
func renderItem(front *frontMatter, body []string, newline bool) string {
	var sb strings.Builder
	sb.WriteString(front.open + "\n")
	for _, e := range front.entries {
		for _, l := range e.lines {
			sb.WriteString(l + "\n")
		}
	}
	sb.WriteString(front.close + "\n")
	sb.WriteString(strings.Join(body, "\n"))
	if newline && len(body) > 0 {
		sb.WriteString("\n")
	}
	return sb.String()
}

// itemNotSettled is an error wrapping ErrWorkItemNotSettled that says why.
func itemNotSettled(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrWorkItemNotSettled, fmt.Sprintf(format, args...))
}
