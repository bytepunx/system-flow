package cmd

import (
	"path"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/preview"
)

// Every acceptance lands while the main checkout has uncommitted files
// (S-0402, ADR-0189, ADR-0248): by hand, from the dashboard, --by
// orchestrator, and the merge queue's landing, flai accept --batch, alike.
// It commits the shared set, the files under wip, design, and the shared
// paths, and leaves the rest as they are, out of the lint fix over the main
// checkout's uncommitted files and out of the acceptance commit, which holds
// the acceptance and the shared set. A file of the rest the story's change
// would overwrite still stops its merge: the preview names it as the blocker
// dirty_main for every acceptance but the queue's landing, which holds the
// story back itself. --yes, by hand from the shell, includes the rest.

// leftUncommitted is what acceptance res leaves uncommitted in the main
// checkout: the rest, the files outside the shared set uncommitted before it
// began, as its preview read them, with the files its lint left (ADR-0328);
// only those when --yes includes the rest.
func leftUncommitted(res *preview.Acceptance) []string {
	if res == nil {
		return nil
	}
	if res.IncludesUncommitted {
		return res.LintLeft
	}
	return res.Uncommitted
}

// outsideFolder is the paths of paths not under folder, given with its
// trailing slash.
func outsideFolder(paths []string, folder string) []string {
	var out []string
	for _, p := range paths {
		if !strings.HasPrefix(p, folder) {
			out = append(out, p)
		}
	}
	return out
}

// stageArgs is git add -A's arguments to stage what pathspecs give but
// atomicfile's temporary files (I-0391): another process's atomic write in
// the main checkout leaves one for a moment, which git would list and then
// fail to stat once the write renames it away, refusing the whole add.
func stageArgs(pathspecs ...string) []string {
	return slices.Concat([]string{"add", "-A", "--"}, pathspecs, []string{atomicfile.ExcludeTempPathspec})
}

// addArgs is git add's arguments to stage everything the acceptance changed
// in the main checkout but the paths left.
func addArgs(left []string) []string {
	pathspecs := []string{"."}
	for _, l := range left {
		pathspecs = append(pathspecs, ":(exclude,literal)"+strings.TrimSuffix(l, "/"))
	}
	return stageArgs(pathspecs...)
}

// sharedAddArgs is git add's arguments to stage the paths of shared, each
// read literally.
func sharedAddArgs(shared []string) []string {
	pathspecs := make([]string, 0, len(shared))
	for _, p := range shared {
		pathspecs = append(pathspecs, ":(literal)"+p)
	}
	return stageArgs(pathspecs...)
}

// withoutTemporary is paths but atomicfile's temporary files, which no
// acceptance commits: git status may have listed one that a write in
// progress has renamed away since, and naming it to git add fails the add.
func withoutTemporary(paths []string) []string {
	var out []string
	for _, p := range paths {
		if ok, _ := path.Match(atomicfile.TempGlob, path.Base(p)); !ok {
			out = append(out, p)
		}
	}
	return out
}
