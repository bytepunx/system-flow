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
// *RefusedError, and one whose folder links out of the checkout is refused.
func placeNew(at place, clean string) (place, error) {
	if why := madeByCommand(at.repo, clean); why != "" {
		return place{}, &RefusedError{Path: clean, Reason: clean + " cannot be created here: " + why}
	}
	at.clean, at.abs = clean, filepath.Join(at.repo.Root, filepath.FromSlash(clean))
	if err := confine(at.repo.Root, at.abs, clean); err != nil {
		return place{}, err
	}
	return at, nil
}

// madeByCommand is why a save may not create the file at clean, naming the
// command that makes the files of its folder, or empty when it may.
func madeByCommand(repo *workitem.Repo, clean string) string {
	for _, f := range []struct{ dir, makes string }{
		{path.Clean(repo.Manifest.Layout["wip"]), "make a work item with flai epic new, flai story new, or flai task new, a thread with flai thread new, and a narrative with flai stream open"},
		{path.Dir(adrindex.Path(repo)), "record a decision with flai adr new"},
		{path.Dir(issues.SummaryPath(repo)), "record an issue with flai issue new"},
		{digest.Dir(repo.Manifest), "write a digest entry with flai digest new"},
	} {
		if strings.HasPrefix(clean, f.dir+"/") {
			return fmt.Sprintf("flai's own commands make the files under %s/; %s", f.dir, f.makes)
		}
	}
	return ""
}
