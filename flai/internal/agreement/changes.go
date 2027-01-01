package agreement

import (
	"errors"
	"fmt"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/protected"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

var (
	// objectID is the full ID of a git object, in SHA-1 or SHA-256.
	objectID = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	// givenHash is a commit's hash as the delegate may give it, whole or cut
	// short. A branch's name is none: it would name what was pushed since.
	givenHash = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
	// rawChange is what git diff-tree writes before a changed path.
	rawChange = regexp.MustCompile(`^:[0-7]{6} ([0-7]{6}) [0-9a-f]+ ([0-9a-f]+) [ADMT]$`)
)

// noFile is the mode git gives a file that is not there.
const noFile = "000000"

// changes is what a commit of a story's branch changes against its merge base
// with the main branch, so that what main changed since is none of it.
type changes struct {
	commit string // its full hash
	// guarded are the changed paths some harness protects, sorted, each with
	// the fingerprint of its content at the commit.
	guarded []threads.AgreedFile
	// workflowFile is the board's workflow file when the commit changes it.
	workflowFile string
	// defining are the changed paths that define the delegate, protected or
	// not, as its role file is not.
	defining []string
}

// readChanges reads what rev, a commit or a branch's full name, changes.
// Whatever git cannot tell is an error, never "nothing changed".
func readChanges(r execx.Runner, repo *workitem.Repo, rev string) (*changes, error) {
	root := repo.MainRoot
	commit, err := commitOf(r, root, rev)
	if err != nil {
		return nil, err
	}
	main, err := storygit.MainBranch(r, root)
	if err != nil {
		return nil, fmt.Errorf("find the main branch: %w", err)
	}
	base, err := r.Run(root, "git", "merge-base", main, commit)
	if err != nil {
		return nil, fmt.Errorf("find where commit %s left %s: %w", commit, main, err)
	}
	if !objectID.MatchString(base) {
		return nil, fmt.Errorf("find where commit %s left %s: git merge-base answered %q", commit, main, base)
	}
	// Paths are from the repository's root, which the project may be a folder
	// of, and the workflow file is the project's own.
	folder, err := r.Run(root, "git", "rev-parse", "--show-prefix")
	if err != nil {
		return nil, fmt.Errorf("find the project's folder in the repository: %w", err)
	}
	// Without renames, a renamed file is one deleted and one added, so both
	// names are judged.
	out, err := r.Run(root, "git", "diff-tree", "-r", "-z", "--no-renames", "--ignore-submodules=none", base, commit)
	if err != nil {
		return nil, fmt.Errorf("read what commit %s changes since %s: %w", commit, base, err)
	}
	files, err := changedFiles(out)
	if err != nil {
		return nil, fmt.Errorf("read what commit %s changes since %s: %w", commit, base, err)
	}
	design := repo.Manifest.Layout["design"]
	if design == "" {
		design = "design"
	}
	c := &changes{commit: commit}
	paths := make([]string, len(files))
	for i, f := range files {
		paths[i] = f.Path
		if protected.Path(f.Path) {
			c.guarded = append(c.guarded, f)
		}
		if f.Path == path.Join(folder, workflow.Rel(design)) {
			c.workflowFile = f.Path
		}
	}
	c.defining = protected.DefinesRole(threads.Delegate, design, paths)
	return c, nil
}

// changedFiles reads git diff-tree's output: for each file what rawChange
// reads, NUL, its path as it is, and NUL.
func changedFiles(out string) ([]threads.AgreedFile, error) {
	if out == "" {
		return nil, nil
	}
	fields := strings.Split(out, "\x00")
	if len(fields)%2 != 1 || fields[len(fields)-1] != "" {
		return nil, fmt.Errorf("git diff-tree answered %q, which does not end as a list of files", out)
	}
	var files []threads.AgreedFile
	for i := 0; i+1 < len(fields); i += 2 {
		m := rawChange.FindStringSubmatch(fields[i])
		if m == nil || !objectID.MatchString(m[2]) || fields[i+1] == "" {
			return nil, fmt.Errorf("git diff-tree answered %q for the file %q, which flai does not understand", fields[i], fields[i+1])
		}
		f := threads.AgreedFile{Path: fields[i+1], Mode: m[1], Blob: m[2]}
		if f.Mode == noFile {
			f = threads.AgreedFile{Path: f.Path, Deleted: true}
		}
		files = append(files, f)
	}
	slices.SortFunc(files, func(a, b threads.AgreedFile) int { return strings.Compare(a.Path, b.Path) })
	return files, nil
}

// commitOf is the full hash of the commit rev names.
func commitOf(r execx.Runner, root, rev string) (string, error) {
	if root == "" || !storygit.InWorkTree(r, root) {
		return "", errors.New("this project is not a git repository, or git cannot read it")
	}
	// Git would take a leading dash for an option.
	if rev == "" || strings.HasPrefix(rev, "-") {
		return "", errors.New("no commit is named: give its hash")
	}
	commit, err := r.Run(root, "git", "rev-parse", "--verify", rev+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("git finds no commit %s: %w", rev, err)
	}
	if !objectID.MatchString(commit) {
		return "", fmt.Errorf("%s is not one commit: git rev-parse answered %q", rev, commit)
	}
	return commit, nil
}

// headOf is the commit the story's branch is at.
func headOf(r execx.Runner, repo *workitem.Repo, story string) (string, error) {
	if repo.MainRoot == "" || !storygit.InWorkTree(r, repo.MainRoot) {
		return "", errors.New("this project is not a git repository, or git cannot read it")
	}
	branch := storygit.Branch(story)
	if !storygit.BranchExists(r, repo.MainRoot, branch) {
		return "", fmt.Errorf("%s has no branch %s: it was never opened, or it was merged and removed", story, branch)
	}
	// The full name, so that a tag of the same name is not taken for it.
	return commitOf(r, repo.MainRoot, "refs/heads/"+branch)
}

// readOn is the full hash of the commit the delegate says it read, which must
// be one of the story's branch, whose head is head. What is given is not
// quoted until it is known to be a hash: nothing looked for a secret in it.
func readOn(r execx.Runner, repo *workitem.Repo, story, given, head string) (string, error) {
	given = strings.ToLower(strings.TrimSpace(given))
	if !givenHash.MatchString(given) {
		return "", fmt.Errorf("an agreement names the commit of %s that you read by its hash, at least 7 characters of it, and not by a branch: give the hash", storygit.Branch(story))
	}
	commit, err := commitOf(r, repo.MainRoot, given)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(commit, given) {
		return "", fmt.Errorf("%s names commit %s and is not its hash: give the hash of the commit you read", given, commit)
	}
	if _, err := r.Run(repo.MainRoot, "git", "merge-base", "--is-ancestor", commit, head); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return "", fmt.Errorf("commit %s is not on %s, which is at %s: read what the branch changes now, and decide on that commit", commit, storygit.Branch(story), head)
		}
		return "", fmt.Errorf("tell whether commit %s is on %s: %w", commit, storygit.Branch(story), err)
	}
	return commit, nil
}
