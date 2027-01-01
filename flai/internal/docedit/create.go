package docedit

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/adrindex"
	"github.com/bytepunx/system-flow/flai/internal/digest"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// absentError reports that no tree flai looks in holds the document clean;
// where ends its message.
type absentError struct{ clean, where string }

func (e *absentError) Error() string { return e.clean + " does not exist" + e.where }

// placeNew is at with the absent document clean placed in its tree, for a
// save that creates it (ADR-0434). A document another command makes is a
// *RefusedError, and one whose folder links out of the checkout, or out of
// the design and docs folders, is refused.
func placeNew(at place, clean string) (place, error) {
	at.clean, at.abs = clean, filepath.Join(at.repo.Root, filepath.FromSlash(clean))
	if why := madeByCommand(at.repo, clean); why != "" {
		return place{}, &RefusedError{Path: clean, Reason: clean + " cannot be created here: " + why}
	}
	if err := confine(at.repo.Root, at.abs, clean); err != nil {
		return place{}, err
	}
	led, err := ledTo(at.repo, at.abs)
	if err != nil {
		return place{}, fmt.Errorf("resolve %s: %w", clean, err)
	}
	if led == "" {
		return place{}, fmt.Errorf("%s leads through a link to a folder outside the design and docs folders, and a save creates a document only in those", clean)
	}
	if why := madeByCommand(at.repo, led); why != "" {
		return place{}, &RefusedError{Path: clean, Reason: clean + " cannot be created here: it leads through a link to " + led + ", and " + why}
	}
	return at, nil
}

// ledTo is where abs leads with its links followed, as a path in the
// repository under the design or the docs folder the manifest names, whether
// or not that folder is a link itself; empty when it leads to neither.
func ledTo(repo *workitem.Repo, abs string) (string, error) {
	at, err := leads(abs)
	if err != nil {
		return "", err
	}
	for _, key := range []string{"design", "docs"} {
		dir := path.Clean(repo.Manifest.Layout[key])
		in, err := leads(filepath.Join(repo.Root, filepath.FromSlash(dir)))
		if err != nil {
			return "", err
		}
		if rel, err := filepath.Rel(in, at); err == nil && filepath.IsLocal(rel) {
			return path.Join(dir, filepath.ToSlash(rel)), nil
		}
	}
	return "", nil
}

// madeByCommand is why a save may not create the document at led, naming the
// command that makes the files of its folder, or empty when it may.
func madeByCommand(repo *workitem.Repo, led string) string {
	for _, f := range []struct{ dir, makes string }{
		{path.Clean(repo.Manifest.Layout["wip"]), "make a work item with flai epic new, flai story new, or flai task new, a thread with flai thread new, and a narrative with flai stream open"},
		{path.Dir(adrindex.Path(repo)), "record a decision with flai adr new"},
		{path.Dir(issues.SummaryPath(repo)), "record an issue with flai issue new"},
		{digest.Dir(repo.Manifest), "write a digest entry with flai digest new"},
	} {
		if strings.HasPrefix(led, f.dir+"/") {
			return fmt.Sprintf("flai's own commands make the files under %s/; %s", f.dir, f.makes)
		}
	}
	return ""
}
