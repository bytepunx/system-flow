package storygit

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// objectID is the full ID of a git object, in SHA-1 or SHA-256.
var objectID = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

// DelegateSettingsChanged is the keys under roles.delegate of system-flow.yaml
// that the story id changes, as commit, which is to land, has the file, each
// written out and sorted, as manifest.DelegateSettingsChanged names them. The
// operator alone accepts a story that changes one (TH-1835).
//
// The commit is compared with its merge base with the main branch, as
// StoryDiff does, so what main changed since is no change of the story's. A
// file deleted or renamed away has no settings left. Git reads the contents
// only when the file differs. Whatever git cannot tell, and a version that
// does not parse, is an error and never "nothing changed", so that a caller
// can hold the story on it.
func DelegateSettingsChanged(r execx.Runner, repo *workitem.Repo, id, commit string) ([]string, error) {
	keys, err := delegateSettingsChanged(r, repo.MainRoot, commit)
	if err != nil {
		return nil, fmt.Errorf("cannot tell whether %s changes the delegate's settings: %w", id, err)
	}
	return keys, nil
}

func delegateSettingsChanged(r execx.Runner, root, commit string) ([]string, error) {
	if root == "" || !InWorkTree(r, root) {
		return nil, fmt.Errorf("this project is not a git repository, or git cannot read it")
	}
	// Git would take a leading dash for an option.
	if commit == "" || strings.HasPrefix(commit, "-") {
		return nil, fmt.Errorf("%q names no commit", commit)
	}
	// The ID, so that a branch that moves meanwhile changes nothing here.
	head, err := r.Run(root, "git", "rev-parse", "--verify", commit+"^{commit}")
	if err != nil {
		return nil, fmt.Errorf("git finds no commit %s: %w", commit, err)
	}
	if !objectID.MatchString(head) {
		return nil, fmt.Errorf("%s is not one commit: git rev-parse answered %q", commit, head)
	}
	main, err := MainBranch(r, root)
	if err != nil {
		return nil, fmt.Errorf("find the main branch: %w", err)
	}
	base, err := r.Run(root, "git", "merge-base", main, head)
	if err != nil {
		return nil, fmt.Errorf("find where commit %s left %s: %w", head, main, err)
	}
	if !objectID.MatchString(base) {
		return nil, fmt.Errorf("find where commit %s left %s: git merge-base answered %q", head, main, base)
	}
	before := manifestVersion{at: "merge base " + base}
	after := manifestVersion{at: "commit " + head}

	// The one cheap check: nothing when the file is the same in both, or in
	// neither, and otherwise the two blobs. Without renames, a file renamed
	// away is a deleted one.
	out, err := r.Run(root, "git", "diff-tree", "-r", "-z", "--no-renames", base, head, "--", manifest.File)
	if err != nil {
		return nil, fmt.Errorf("compare %s at %s and at %s: %w", manifest.File, before.at, after.at, err)
	}
	if out == "" {
		return nil, nil
	}
	// One record: ":<mode> <mode> <blob> <blob> <status>", NUL, path, NUL.
	record := strings.Split(out, "\x00")
	fields := strings.Fields(strings.TrimPrefix(record[0], ":"))
	if len(record) != 3 || len(fields) != 5 || !objectID.MatchString(fields[2]) || !objectID.MatchString(fields[3]) {
		return nil, fmt.Errorf("compare %s at %s and at %s: git diff-tree answered %q, which is not one changed file", manifest.File, before.at, after.at, out)
	}
	before.mode, before.blob = fields[0], fields[2]
	after.mode, after.blob = fields[1], fields[3]
	if err := readVersions(r, root, &before, &after); err != nil {
		return nil, err
	}
	keys, err := manifest.DelegateSettingsChanged(before.data, after.data)
	if err != nil {
		return nil, fmt.Errorf("compare %s before, at %s, and after, at %s: %w", manifest.File, before.at, after.at, err)
	}
	return keys, nil
}

// manifestVersion is system-flow.yaml at one commit.
type manifestVersion struct {
	at         string // the commit, in words
	mode, blob string // as git diff-tree prints them
	data       []byte // nil when the commit has no such file
}

// readVersions reads the contents of each version that exists, with one git
// cat-file.
func readVersions(r execx.Runner, root string, versions ...*manifestVersion) error {
	var input strings.Builder
	var wanted []*manifestVersion
	var where []string
	for _, v := range versions {
		switch {
		case v.mode == "000000": // the commit has no such file
		case strings.HasPrefix(v.mode, "100"):
			fmt.Fprintln(&input, v.blob)
			wanted = append(wanted, v)
			where = append(where, v.at)
		default: // a symbolic link or a submodule, whose blob is no manifest
			return fmt.Errorf("%s at %s is not a regular file (git mode %s)", manifest.File, v.at, v.mode)
		}
	}
	if len(wanted) == 0 {
		return fmt.Errorf("git says that %s changed, and that neither version exists", manifest.File)
	}
	// The runner trims the output, which would cut the end of the last file.
	// An ID no object has makes git end on a line of its own instead.
	fmt.Fprintln(&input, strings.Repeat("0", len(wanted[0].blob)))
	out, err := r.RunInput(root, "git", input.String(), "cat-file", "--batch")
	if err != nil {
		return fmt.Errorf("show %s at %s: %w", manifest.File, strings.Join(where, " and at "), err)
	}
	for _, v := range wanted {
		// "<blob> blob <size>", the contents, and a line end
		header, rest, _ := strings.Cut(out, "\n")
		size, err := strconv.Atoi(strings.TrimPrefix(header, v.blob+" blob "))
		if err != nil || size < 0 || size >= len(rest) || rest[size] != '\n' {
			return fmt.Errorf("show %s at %s: git cat-file answered %q for blob %s", manifest.File, v.at, header, v.blob)
		}
		v.data, out = []byte(rest[:size]), rest[size+1:]
	}
	return nil
}
