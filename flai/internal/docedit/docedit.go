// Package docedit reads and saves one markdown document for an editor
// (ADR-0023): what may be edited, conflict detection by content hash,
// validation by the check, and a path-limited commit.
package docedit

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/topics"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Edit modes.
const (
	Full = "full" // body and front matter
	Body = "body" // flai owns the front matter
	None = "none" // not editable here
)

// Doc is a document as an editor loads it.
type Doc struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Hash    string `json:"hash"`
	Mode    string `json:"mode"`
	Reason  string `json:"reason,omitempty"` // why the mode is not full
}

// Result is a successful save.
type Result struct {
	Path        string          `json:"path"`
	Hash        string          `json:"hash"`
	Unchanged   bool            `json:"unchanged,omitempty"`
	Committed   bool            `json:"committed"`
	Commit      string          `json:"commit,omitempty"`
	CommitError string          `json:"commit_error,omitempty"` // saved; the commit did not happen
	Warnings    []check.Finding `json:"warnings"`
}

// ConflictError reports that the file changed after the editor loaded it.
type ConflictError struct {
	Path    string `json:"path"`
	Current string `json:"current"`
	Hash    string `json:"hash"`
	Diff    string `json:"diff,omitempty"` // current file against the submitted content
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("conflict: %s changed after it was loaded; load the current version or save over it", e.Path)
}

// RefusedError reports content flai will not save.
type RefusedError struct {
	Path     string          `json:"path"`
	Reason   string          `json:"reason"`
	Findings []check.Finding `json:"findings"`
}

func (e *RefusedError) Error() string { return "refused: " + e.Reason }

// SaveOptions parameterise a save.
type SaveOptions struct {
	Hash     string   // hash of the content the editor loaded; empty to create a file that is absent
	Message  string   // commit subject after the type prefix; default "edit <path>"
	Trailers []string // lines appended to the commit message
	NoCommit bool
	// Story, when set, edits the file in that story's worktree and commits
	// it on the story's branch there (S-0378).
	Story string
	Now   time.Time
}

// Hash is the identity of a document's content for conflict detection.
func Hash(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// Resolve maps a repository path to a markdown file inside the design,
// docs, or wip folders, preferring the tree flai runs in and falling back
// to the main checkout, where wip always lives. It returns the absolute
// path and the cleaned repository path.
func Resolve(repo *workitem.Repo, rel string) (abs, clean string, err error) {
	return resolveIn(repo, rel, "", repo.Root, repo.MainRoot)
}

// resolveIn is Resolve looking for the file under roots, in order; where
// ends the message for a file none of them has. A file whose links lead out
// of the root it was found in is refused. A file none of them has is an
// *absentError.
func resolveIn(repo *workitem.Repo, rel, where string, roots ...string) (abs, clean string, err error) {
	clean = filepath.ToSlash(filepath.Clean(strings.TrimPrefix(rel, "./")))
	if clean == "." || strings.HasPrefix(clean, "../") || filepath.IsAbs(clean) || !strings.HasSuffix(clean, ".md") {
		return "", "", fmt.Errorf("%q is not a markdown path inside the repository", rel)
	}
	allowed := false
	for _, key := range []string{"design", "docs", "wip"} {
		dir := strings.TrimSuffix(repo.Manifest.Layout[key], "/")
		if dir != "" && strings.HasPrefix(clean, dir+"/") {
			allowed = true
		}
	}
	if !allowed {
		return "", "", fmt.Errorf("%q is outside the design, docs, and wip folders", rel)
	}
	for _, root := range roots {
		if root == "" {
			continue
		}
		p := filepath.Join(root, filepath.FromSlash(clean))
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
			// A link out of the checkout is refused, not passed over for the
			// next root (I-0392).
			if err := confine(root, p, clean); err != nil {
				return "", "", err
			}
			return p, clean, nil
		}
	}
	return "", "", &absentError{clean: clean, where: where}
}

// ModeOf says how much of a file an editor may change, and why not all of it.
func ModeOf(repo *workitem.Repo, abs string) (mode, reason string) {
	under := func(dir string) bool {
		rel, err := filepath.Rel(dir, abs)
		return err == nil && rel != "." && !strings.HasPrefix(rel, "..")
	}
	switch {
	case under(repo.ArchiveDir()):
		return None, "archived items and narratives are a record and are not edited"
	case under(threads.Dir(repo)):
		return None, "threads are written with replies, not edited"
	case under(issues.Dir(repo)):
		if filepath.Base(abs) == "summary.md" {
			return None, "summary.md is generated by flai issue"
		}
		return None, "issues are recorded with flai issue, which owns their counts and summary"
	case abs == filepath.Join(repo.AgentsDir(), "index.md"):
		return None, "index.md is generated from the narratives"
	case under(repo.KanbanDir()):
		if filepath.Base(abs) == "board.md" {
			return Body, "flai owns the board's limits and pull order"
		}
		return Body, "flai owns a work item's front matter; move, block, and retitle it with flai"
	case under(repo.AgentsDir()):
		return Body, "flai owns a narrative's front matter"
	case acceptedADR(repo, abs):
		return None, "an ADR once accepted, superseded, deprecated, or rejected is immutable but for its topics (flai adr topics): to change the decision, record a new ADR that supersedes it (flai adr new --supersedes)"
	}
	return Full, ""
}

// onlyTopics reports whether two versions of a document differ in the
// topics key of their front matter and nowhere else.
func onlyTopics(old, content string) bool {
	oldFM, oldBody, err1 := workitem.SplitFrontMatter(old)
	newFM, newBody, err2 := workitem.SplitFrontMatter(content)
	return err1 == nil && err2 == nil && oldBody == newBody && topics.WithoutTopics(oldFM) == topics.WithoutTopics(newFM)
}

var (
	adrFile   = regexp.MustCompile(`^\d{4}-.+\.md$`)
	adrStatus = regexp.MustCompile(`(?m)^status: *(\w+)`)
)

// acceptedADR reports whether the file is an ADR that is no longer a draft.
// A proposed ADR is a draft and is edited like any document; once accepted,
// superseded, deprecated, or rejected, only flai adr new sets superseded_by
// on it (S-0060, settling what S-0040 left open) and only its topics may
// change (ADR-0047, ADR-0223).
func acceptedADR(repo *workitem.Repo, abs string) bool {
	if filepath.Base(filepath.Dir(abs)) != "adrs" || !adrFile.MatchString(filepath.Base(abs)) {
		return false
	}
	design := filepath.Join(repo.Root, strings.TrimSuffix(repo.Manifest.Layout["design"], "/"))
	if rel, err := filepath.Rel(design, abs); err != nil || strings.HasPrefix(rel, "..") {
		return false
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return false
	}
	fm, _, err := workitem.SplitFrontMatter(string(data))
	if err != nil {
		return false
	}
	m := adrStatus.FindStringSubmatch(fm)
	return m != nil && m[1] != "proposed" && slices.Contains(check.ADRStatuses, m[1])
}

// workflowOnMain is why an edit that names no story may not change the file
// at clean, or empty when it may: the project's workflow file is code the
// operator runs, which changes only through a story, so an editor saves it on
// a story's branch in its worktree and never on main (ADR-0301 §7, ADR-0145).
func workflowOnMain(repo *workitem.Repo, clean, story string) string {
	if story != "" || clean != workflow.Rel(repo.Manifest.Layout["design"]) {
		return ""
	}
	return "the workflow file changes only on a story's branch (ADR-0301 §7); name a story (--story S-nnnn) to save it on that story's branch in its worktree"
}

// Show loads a document for editing, from story's worktree when story is
// not empty. Without a story the workflow file is read-only.
func Show(repo *workitem.Repo, rel, story string) (*Doc, error) {
	at, err := locate(repo, rel, story)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(at.abs)
	if err != nil {
		return nil, err
	}
	mode, reason := ModeOf(at.repo, at.abs)
	if why := workflowOnMain(at.repo, at.clean, at.story); why != "" {
		mode, reason = None, why
	}
	return &Doc{Path: at.clean, Content: string(data), Hash: Hash(string(data)), Mode: mode, Reason: reason}, nil
}

var updatedLine = regexp.MustCompile(`(?m)^updated: *(\S+) *$`)
var itemID = regexp.MustCompile(`^([EST]-\d+)`)

// Save writes content to the document when the rules of ADR-0023 allow it;
// with opt.Story, in that story's worktree, checked there and committed on
// its branch. Without a story it refuses the workflow file. An empty
// opt.Hash creates a document that is absent, with its folders, which a
// refusal removes again, and is a *ConflictError on one that exists
// (ADR-0434). The error is a *ConflictError or a *RefusedError when that is
// why.
func Save(repo *workitem.Repo, r execx.Runner, rel, content string, opt SaveOptions) (*Result, error) {
	at, err := locate(repo, rel, opt.Story)
	var gone *absentError
	create := opt.Hash == "" && errors.As(err, &gone)
	if create {
		at, err = placeNew(at, gone.clean)
	}
	if err != nil {
		return nil, err
	}
	abs, clean := at.abs, at.clean
	repo, opt.Story = at.repo, at.story
	if why := workflowOnMain(repo, clean, opt.Story); why != "" {
		return nil, &RefusedError{Path: clean, Reason: clean + " cannot be edited here: " + why}
	}
	if opt.Story != "" {
		if err := onStoryBranch(r, repo.Root, opt.Story, clean); err != nil {
			return nil, err
		}
	}
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	var old string
	if !create {
		if old, content, err = revise(repo, r, abs, clean, content, opt); err != nil {
			return nil, err
		}
		if content == old {
			return &Result{Path: clean, Hash: Hash(old), Unchanged: true, Warnings: []check.Finding{}}, nil
		}
	}

	before, err := runCheck(repo, opt.Now)
	if err != nil {
		return nil, err
	}
	var restore func() error
	if create {
		restore, err = createFile(abs, clean, content)
		if errors.Is(err, fs.ErrExist) {
			// Another writer created it after it was found absent.
			return nil, conflict(r, abs, clean, content)
		}
	} else {
		err = writeAtomic(abs, content)
		restore = func() error { return writeAtomic(abs, old) }
	}
	if err != nil {
		return nil, err
	}
	after, err := runCheck(repo, opt.Now)
	if err != nil {
		_ = restore()
		return nil, err
	}
	res := &Result{Path: clean, Hash: Hash(content)}
	warnings, blocking := judge(repo, before, after, abs)
	res.Warnings = warnings
	if len(blocking) > 0 {
		if err := restore(); err != nil {
			return nil, fmt.Errorf("the check refused %s and restoring it failed: %w", clean, err)
		}
		return nil, &RefusedError{Path: clean, Reason: fmt.Sprintf("flai check has %d finding(s) with this content; nothing was saved", len(blocking)), Findings: blocking}
	}

	if opt.NoCommit || !repo.Manifest.Autocommit() {
		return res, nil
	}
	root := repo.Root
	if rel, err := filepath.Rel(root, abs); err != nil || strings.HasPrefix(rel, "..") {
		root = repo.MainRoot
	}
	inRoot, _ := filepath.Rel(root, abs)
	// A failed commit is not a failed save: the file is written and valid,
	// so the result says what happened and the caller decides.
	sha, inRepo, err := commit(r, root, commitMessage(repo, clean, opt), inRoot)
	switch {
	case !inRepo:
	case err != nil:
		res.CommitError = err.Error()
	default:
		res.Committed, res.Commit = true, sha
	}
	return res, nil
}

// revise reads the document at abs, clean in the repository, and returns it
// with the content a save over it writes: content, with today's date when
// the designer set none. What the document's mode does not allow is a
// *RefusedError, and a stale opt.Hash, as an empty one is, a *ConflictError.
func revise(repo *workitem.Repo, r execx.Runner, abs, clean, content string, opt SaveOptions) (old, revised string, err error) {
	oldData, err := os.ReadFile(abs)
	if err != nil {
		return "", "", err
	}
	old = string(oldData)
	mode, reason := ModeOf(repo, abs)
	if mode == None && acceptedADR(repo, abs) && onlyTopics(old, content) {
		mode = Full // the one change an accepted ADR takes from a save
	}
	if mode == None {
		return "", "", &RefusedError{Path: clean, Reason: clean + " cannot be edited here: " + reason}
	}
	if Hash(old) != opt.Hash {
		return "", "", &ConflictError{Path: clean, Current: old, Hash: Hash(old), Diff: diff(r, abs, clean, content)}
	}
	oldFM, _, oldErr := workitem.SplitFrontMatter(old)
	newFM, _, newErr := workitem.SplitFrontMatter(content)
	if mode == Body && (oldFM != newFM || (oldErr == nil) != (newErr == nil)) {
		return "", "", &RefusedError{Path: clean, Reason: "the front matter of " + clean + " was changed: " + reason}
	}
	if mode == Full && oldErr == nil && newErr == nil {
		// Bump the date unless the designer set one themselves.
		today := opt.Now.UTC().Format("2006-01-02")
		if o, n := updatedLine.FindStringSubmatch(oldFM), updatedLine.FindStringSubmatch(newFM); o != nil && n != nil && o[1] == n[1] && n[1] != today {
			bumped := updatedLine.ReplaceAllString(newFM, "updated: "+today)
			content = "---\n" + bumped + strings.TrimPrefix(content, "---\n"+newFM)
		}
	}
	return old, content, nil
}

// judge sorts the check's findings after a save of the files at abs against
// its findings before: blocking are what the save introduces, at any level,
// and errors already on a saved file; warnings are the rest on a saved file.
func judge(repo *workitem.Repo, before, after *check.Result, abs ...string) (warnings, blocking []check.Finding) {
	saved := map[string]bool{}
	for _, a := range abs {
		p := a
		if rel, err := filepath.Rel(repo.Root, a); err == nil {
			p = rel
		}
		saved[filepath.ToSlash(p)] = true
	}
	known := map[string]bool{}
	for _, f := range before.Findings {
		known[f.Rule+"\x00"+f.Path+"\x00"+f.Message] = true
	}
	warnings = []check.Finding{}
	for _, f := range after.Findings {
		onPath := saved[filepath.ToSlash(f.Path)]
		isNew := !known[f.Rule+"\x00"+f.Path+"\x00"+f.Message]
		// Refuse what the edit introduces, at any level: the repository's
		// gate is the strict check, and every document rule is a warning.
		// An error already on the file also refuses, until the edit fixes it.
		switch {
		case isNew || (onPath && f.Level == check.Error):
			blocking = append(blocking, f)
		case onPath:
			warnings = append(warnings, f)
		}
	}
	return warnings, blocking
}

// place is where an edit is made: the repository whose tree holds the
// file, the file's absolute and clean paths, and the story whose worktree
// that tree is, if any.
type place struct {
	repo       *workitem.Repo
	abs, clean string
	story      string
}

// locate resolves rel for an edit: in the tree flai runs in, or with a
// story, in that story's worktree only, under a repository rooted there so
// that the mode, the check, and the commit are the branch's. With an
// *absentError, the place still says which repository and story.
func locate(repo *workitem.Repo, rel, story string) (place, error) {
	if story == "" {
		abs, clean, err := Resolve(repo, rel)
		return place{repo: repo, abs: abs, clean: clean}, err
	}
	id, in, err := storyRepo(repo, story)
	if err != nil {
		return place{}, err
	}
	wip := strings.TrimSuffix(repo.Manifest.Layout["wip"], "/")
	if c := filepath.ToSlash(filepath.Clean(rel)); wip != "" && (c == wip || strings.HasPrefix(c, wip+"/")) {
		return place{}, fmt.Errorf("%s is under %s/, which lives on the main checkout, not on %s (ADR-0019); edit it without a story", c, wip, storygit.Branch(id))
	}
	abs, clean, err := resolveIn(in, rel, fmt.Sprintf(" in %s's worktree; name a file on %s", id, storygit.Branch(id)), in.Root)
	return place{repo: in, abs: abs, clean: clean, story: id}, err
}

// storyRepo is story's canonical ID and the repository rooted at its
// worktree, refusing an item that is not a story and a story that has no
// worktree.
func storyRepo(repo *workitem.Repo, story string) (string, *workitem.Repo, error) {
	it, err := repo.Get(story)
	if err != nil {
		return "", nil, fmt.Errorf("edit in %s: %w; name a story of this project", story, err)
	}
	if it.Type != workitem.Story {
		return "", nil, fmt.Errorf("edit in %s: it is a %s; name a story (S-nnnn), whose worktree holds the file", it.ID, it.Type)
	}
	wt := repo.WorktreePath(it.ID)
	if st, err := os.Stat(wt); err != nil || !st.IsDir() {
		return "", nil, fmt.Errorf("edit in %s: it has no worktree at %s; open it with flai stream open %s, or edit the main checkout without a story", it.ID, wt, it.ID)
	}
	in, err := workitem.Open(wt)
	if err != nil || filepath.Clean(in.Root) != filepath.Clean(wt) {
		return "", nil, fmt.Errorf("edit in %s: its worktree %s is not a checkout of the project; open it again with flai stream open %s", it.ID, wt, it.ID)
	}
	in.TemplateDir, in.Git = repo.TemplateDir, repo.Git
	return it.ID, in, nil
}

// onStoryBranch refuses an edit in story's worktree at root when that
// worktree is a git work tree not on the story's branch, as in the middle of
// a rebase: the save would land elsewhere than the branch named.
func onStoryBranch(r execx.Runner, root, story, clean string) error {
	if _, err := r.Run(root, "git", "rev-parse", "--is-inside-work-tree"); err != nil {
		return nil //nolint:nilerr // no repository means no branch to be on, by design
	}
	want := storygit.Branch(story)
	got, err := r.Run(root, "git", "symbolic-ref", "--quiet", "--short", "HEAD")
	if got = strings.TrimSpace(got); err != nil || got != want {
		if err != nil {
			got = "a detached HEAD"
		}
		return fmt.Errorf("save %s in %s: its worktree is on %s, not %s; finish or abort what is under way there (git status), then save again", clean, story, got, want)
	}
	return nil
}

// commit records paths in one commit on the current branch of the checkout
// at root. inRepo is false when root is not a git work tree, which is not an
// error.
func commit(r execx.Runner, root, msg string, paths ...string) (sha string, inRepo bool, err error) {
	if _, err := r.Run(root, "git", "rev-parse", "--is-inside-work-tree"); err != nil {
		return "", false, nil //nolint:nilerr // no repository means nothing to commit to, by design
	}
	if _, err := r.Run(root, "git", append([]string{"add", "--"}, paths...)...); err != nil {
		return "", true, err
	}
	if _, err := r.Run(root, "git", append([]string{"commit", "--quiet", "-m", msg, "--"}, paths...)...); err != nil {
		return "", true, err
	}
	sha, err = r.Run(root, "git", "rev-parse", "--short", "HEAD")
	return sha, true, err
}

// commitMessage follows design/conventions/git.md: docs for design and
// docs files, chore for wip, the item named when the file belongs to one.
func commitMessage(repo *workitem.Repo, clean string, opt SaveOptions) string {
	kind := "docs"
	wip := strings.TrimSuffix(repo.Manifest.Layout["wip"], "/") + "/"
	if strings.HasPrefix(clean, wip) {
		kind = "chore"
	}
	subject := strings.TrimSpace(opt.Message)
	if subject == "" {
		subject = "edit " + clean
	}
	switch m := itemID.FindStringSubmatch(filepath.Base(clean)); {
	case opt.Story != "":
		subject = "[" + opt.Story + "] " + subject
	case m != nil && kind == "chore":
		subject = "[" + m[1] + "] " + subject
	}
	msg := kind + ": " + subject
	if len(opt.Trailers) > 0 {
		msg += "\n\n" + strings.Join(opt.Trailers, "\n")
	}
	return msg
}

// diff is a unified diff of the current file against the submitted
// content, for the designer to see what they would overwrite. Best effort:
// empty without git.
func diff(r execx.Runner, abs, clean, submitted string) string {
	tmp, err := os.CreateTemp("", "flai-submitted-*.md")
	if err != nil {
		return ""
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.WriteString(submitted); err != nil {
		return ""
	}
	_ = tmp.Close()
	// git diff --no-index exits 1 when the files differ; the output is the point.
	out, _ := r.Run("", "git", "diff", "--no-index", "--no-color", "--", abs, tmp.Name())
	// Name the two sides for the reader, and keep host paths out of it.
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(l, "diff --git "), strings.HasPrefix(l, "index "):
			continue
		case strings.HasPrefix(l, "--- "):
			l = "--- " + clean + " (current)"
		case strings.HasPrefix(l, "+++ "):
			l = "+++ " + clean + " (yours)"
		}
		lines = append(lines, l)
	}
	return strings.Join(lines, "\n")
}

// writeAtomic replaces the existing file at path with content, keeping its
// permission bits, through atomicfile, which syncs the file and its folder so
// a crash never leaves it empty (I-0137). It refuses a file that is missing.
func writeAtomic(path, content string) error {
	st, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("save %s: only an existing file is replaced, and reading it failed: %w; reload the document and save again", path, err)
	}
	if err := atomicfile.WriteFile(path, []byte(content), st.Mode().Perm()); err != nil {
		return fmt.Errorf("save %s: %w; check that its folder is writable and has room, then save again", path, err)
	}
	return nil
}

// IsConflict and IsRefused unwrap the two expected failures.
func IsConflict(err error) (*ConflictError, bool) {
	var e *ConflictError
	return e, errors.As(err, &e)
}

// IsRefused reports whether err is a refusal and returns it.
func IsRefused(err error) (*RefusedError, bool) {
	var e *RefusedError
	return e, errors.As(err, &e)
}
