package storygit

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Refs is one word and the tracked files that name it.
type Refs struct {
	Word  string   `json:"word"`
	Files []string `json:"files"`
}

// FilesNaming is, for each word in the order given, the tracked files of the
// project's main checkout that name it as a whole word, sorted, with the
// folders flai writes left out (FlaiFolders, ADR-0284). It finds a removal's
// callers, which name what is removed but need not have changed with it, so
// co-change misses them (I-0469). Paths are relative to the project's root.
// A word no file names has an empty list; it fails when git cannot be run or
// the checkout cannot be searched.
func FilesNaming(r execx.Runner, repo *workitem.Repo, words []string) ([]Refs, error) {
	root := repo.MainRoot
	if root == "" {
		root = repo.Root
	}
	if _, err := r.LookPath("git"); err != nil {
		return nil, fmt.Errorf("cannot search the project's files: git is not on PATH (%w); install git to list the files that name a word", err)
	}
	// "." keeps the search to the project's folder of a larger repository;
	// each exclude leaves out one of flai's folders.
	spec := []string{"."}
	for _, f := range FlaiFolders(repo.Manifest) {
		spec = append(spec, ":(exclude)"+f)
	}
	out := make([]Refs, 0, len(words))
	for _, w := range words {
		if strings.TrimSpace(w) == "" {
			return nil, fmt.Errorf("cannot list the files that name an empty word; give the name a story removes or renames, such as --refs providers")
		}
		args := append([]string{"-c", "core.quotePath=false", "grep", "-l", "-w", "-F", "-e", w, "--"}, spec...)
		res, err := r.Run(root, "git", args...)
		files := []string{}
		if err != nil {
			var exit *exec.ExitError
			// git grep exits 1, saying nothing, when no file matches
			if !errors.As(err, &exit) || exit.ExitCode() != 1 || res != "" {
				return nil, fmt.Errorf("cannot list the files that name %q in %s: %w; run git grep -l -w -F -e %q there to see why", w, root, err, w)
			}
		} else {
			for _, f := range strings.Split(res, "\n") {
				if f != "" {
					files = append(files, f)
				}
			}
			slices.Sort(files)
		}
		out = append(out, Refs{Word: w, Files: files})
	}
	return out, nil
}
