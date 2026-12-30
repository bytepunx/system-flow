package upgrade

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/filelock"
	"github.com/bytepunx/system-flow/flai/internal/lock"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/template"
)

// Where a template upgrade session keeps its state, relative to the main
// checkout's root (ADR-0398 §1, §5). Every name below Dir is a folder or
// file inside it.
const (
	Dir         = ".flai-cache/upgrade" // the session's state, git-ignored with the cache
	SessionFile = "session.json"        // the session itself
	WorktreeDir = "worktree"            // the upgrade branch's worktree
	BaseDir     = "base"                // each file's merge base, the old template's, at its path
	TemplateDir = "template"            // each file as the new template renders it, at its path
	ProjectDir  = "project"             // each file as main held it when the session started, at its path
	FinishedDir = "finished"            // finished sessions, kept for the record

	// ConversationsDir holds each block's conversation, one JSON line per
	// message, at <file's path>/<block number>.jsonl.
	ConversationsDir = "conversations"
)

// A file's approval status in a session (ADR-0398 §5).
const (
	StatusPending  = "pending"
	StatusApproved = "approved"
)

// A block's decision in a session (ADR-0398 §5): open until someone settles
// it, merged once the merger has, restored once the operator has put the
// dropped side back, approved once the operator has approved it as it is on
// disk.
const (
	DecisionOpen     = "open"
	DecisionMerged   = "merged"
	DecisionRestored = "restored"
	DecisionApproved = "approved"
)

// BranchPrefix begins the name of every template upgrade branch.
const BranchPrefix = "template-upgrade/"

// ErrNoSession is what Load and Abandon answer when no session is open.
var ErrNoSession = errors.New("no template upgrade session is open: start one with flai upgrade start")

// lockWait is how long Save waits for another writer of the session.
const lockWait = 10 * time.Second

// Session is a template upgrade on its own branch and worktree, as
// session.json records it (ADR-0398 §5).
type Session struct {
	From          string `json:"from"`                  // the template version the project was at
	To            string `json:"to"`                    // the template version applied
	Ref           string `json:"ref"`                   // the template ref applied
	Repo          string `json:"repo"`                  // the template repository
	Branch        string `json:"branch"`                // the upgrade branch
	Worktree      string `json:"worktree"`              // the branch's worktree, absolute
	StartCommit   string `json:"start_commit"`          // main's head commit the branch was cut from
	AppliedCommit string `json:"applied_commit"`        // the branch's first commit: the template as applied
	StartedBy     string `json:"started_by"`            // who started the session
	StartedAt     string `json:"started_at"`            // when, RFC3339 in UTC
	BaseRendered  bool   `json:"base_rendered"`         // whether a merge base was rendered for the project
	BaseReason    string `json:"base_reason,omitempty"` // why none was
	Files         []File `json:"files"`                 // each path the upgrade changed

	// Decisions records how blocks were settled, each block named by its
	// file and its number among the file's blocks as Start left it.
	Decisions []Decision `json:"decisions,omitempty"`
}

// Decision is how one block of a file, as Start left the file, was settled
// (ADR-0398 §5).
type Decision struct {
	Path     string `json:"path"`     // the file's path from the project's root
	Block    int    `json:"block"`    // the block's number among the file's blocks as Start left it, from 1
	Kind     string `json:"kind"`     // the block's kind: conflict, project-dropped, or template-dropped
	Hash     string `json:"hash"`     // BlockHash of the block decided, so that a decision never applies to another block
	Decision string `json:"decision"` // DecisionOpen, DecisionMerged, DecisionRestored, or DecisionApproved
	Note     string `json:"note"`     // how it was settled, or why it was left to the operator
	By       string `json:"by"`       // who decided
	At       string `json:"at"`       // when, RFC3339 in UTC
}

// Decision returns the session's decision on block n of path, or nil when
// none is recorded.
func (s *Session) Decision(path string, n int) *Decision {
	return findDecision(s.Decisions, path, n)
}

// Decide records d, replacing the session's decision on the same block.
func (s *Session) Decide(d Decision) { s.Decisions = decideIn(s.Decisions, d) }

// findDecision is the decision in ds on block n of path, or nil.
func findDecision(ds []Decision, path string, n int) *Decision {
	for i := range ds {
		if d := &ds[i]; d.Path == path && d.Block == n {
			return d
		}
	}
	return nil
}

// decideIn answers ds with d recorded, replacing the decision on the same
// block.
func decideIn(ds []Decision, d Decision) []Decision {
	if old := findDecision(ds, d.Path, d.Block); old != nil {
		*old = d
		return ds
	}
	return append(ds, d)
}

// File is one path the upgrade changed, with its approval.
type File struct {
	Path         string `json:"path"`                    // the path from the project's root
	Class        string `json:"class"`                   // the plan's class at start: add, merge, replace, conflict, remove
	Status       string `json:"status"`                  // StatusPending or StatusApproved
	HasBase      bool   `json:"has_base"`                // a base copy is kept under BaseDir
	ApprovedHash string `json:"approved_hash,omitempty"` // sha256 of the file on disk when approved; empty for a file approved absent
	ApprovedBy   string `json:"approved_by,omitempty"`   // who approved it
	ApprovedAt   string `json:"approved_at,omitempty"`   // when, RFC3339 in UTC
}

// File returns the session's file at path, or nil when the upgrade did not
// change it.
func (s *Session) File(path string) *File { return findFile(s.Files, path) }

// findFile is the file in files at path, or nil.
func findFile(files []File, path string) *File {
	for i := range files {
		if files[i].Path == path {
			return &files[i]
		}
	}
	return nil
}

// Refresh sends back to pending every approved file whose content on disk in
// the worktree is no longer the content approved, or cannot be read, and
// reports whether it changed any. The caller saves the session.
func (s *Session) Refresh() bool { return refreshFiles(s.Files, s.Worktree) }

// refreshFiles sends back to pending every approved file of files whose
// content on disk in worktree is no longer the content approved, or cannot be
// read, and reports whether it changed any.
func refreshFiles(files []File, worktree string) bool {
	changed := false
	for i := range files {
		f := &files[i]
		if f.Status != StatusApproved {
			continue
		}
		if h, err := DiskHash(worktree, f.Path); err == nil && h == f.ApprovedHash {
			continue
		}
		f.Status, f.ApprovedHash, f.ApprovedBy, f.ApprovedAt = StatusPending, "", "", ""
		changed = true
	}
	return changed
}

// ledgerFiles is the session's files, to change in place.
func (s *Session) ledgerFiles() []File { return s.Files }

// ledgerDecisions is the session's decisions.
func (s *Session) ledgerDecisions() []Decision { return s.Decisions }

// ledgerWorktree is the upgrade branch's worktree.
func (s *Session) ledgerWorktree() string { return s.Worktree }

// notHeld refuses p, which the session does not hold, for what.
func (s *Session) notHeld(what, p string) error {
	return fmt.Errorf("%s %s in the template upgrade to v%s: the upgrade did not change it, so it is not among the session's files; flai upgrade status lists the files", what, p, strings.TrimPrefix(s.To, "v"))
}

// Store is where a merge session keeps its state and how its blocks are
// found: the template upgrade's (TemplateStore) or a story's rebase merge
// (RebaseStore). The block, decision, conversation, and approval calls take
// either.
type Store interface {
	// dir is the session's folder, which holds its session.json, its kept
	// copies, and its conversations.
	dir() string
	// sideFolder is the folder under dir that keeps each file's copy of side.
	sideFolder(s side) string
	// update loads the session under its lock, lets change change it, and
	// writes it when change reports a change, as Update does.
	update(change func(ledger) (bool, error)) (ledger, error)
	// start classes a file as the session's start left it from its kept
	// copies, nil when none was kept, so that a block's number never changes.
	start(sd sides) *Provenance
	// words names the session in what the calls say.
	words() storeWords
	// approvesSettled says whether a decision that settles a file's last
	// open block approves the file at once.
	approvesSettled() bool
}

// ledger is what the block, decision, and approval calls read and change of
// a session's record, whichever Store keeps it.
type ledger interface {
	File(path string) *File
	Decision(path string, n int) *Decision
	Decide(d Decision)
	Refresh() bool
	ledgerFiles() []File
	ledgerDecisions() []Decision
	ledgerWorktree() string
	notHeld(what, p string) error
}

// side is one of the three copies a session keeps of each file.
type side int

// The three copies: the merge base, the side whose text the session starts
// from (the new template, or the rebase's upstream), and the side layered
// over it (the project, or the story's commit being replayed).
const (
	sideBase side = iota
	sideTemplate
	sideProject
)

// storeWords is how a Store's session is named in what the calls say.
type storeWords struct {
	name     string // the session, as "the template upgrade"
	origin   string // what left each file as its blocks are numbered, as "flai upgrade start"
	status   string // the command that lists the files, as "flai upgrade status"
	worktree string // the session's worktree, as "the template upgrade's worktree"
}

// upgradeStore is the template upgrade session's Store in the main checkout
// at root.
type upgradeStore struct{ root string }

// TemplateStore is the Store of the template upgrade session in the main
// checkout at root.
func TemplateStore(root string) Store { return upgradeStore{root: root} }

func (u upgradeStore) dir() string { return StatePath(u.root) }

func (upgradeStore) sideFolder(s side) string {
	return [...]string{BaseDir, TemplateDir, ProjectDir}[s]
}

func (u upgradeStore) update(change func(ledger) (bool, error)) (ledger, error) {
	s, err := Update(u.root, func(s *Session) (bool, error) { return change(s) })
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (upgradeStore) start(sd sides) *Provenance { return startProvenance(sd) }

func (upgradeStore) words() storeWords {
	return storeWords{
		name:     "the template upgrade",
		origin:   "flai upgrade start",
		status:   "flai upgrade status",
		worktree: "the template upgrade's worktree",
	}
}

func (upgradeStore) approvesSettled() bool { return false }

// BranchName is the upgrade branch for template version to.
func BranchName(to string) string {
	return BranchPrefix + "v" + strings.TrimPrefix(to, "v")
}

// StatePath is the session's state folder in the main checkout at root.
func StatePath(root string) string { return filepath.Join(root, filepath.FromSlash(Dir)) }

// WorktreePath is where the upgrade branch's worktree lies for the main
// checkout at root.
func WorktreePath(root string) string { return filepath.Join(StatePath(root), WorktreeDir) }

// lockPath is the session's own lock, beside its folder so that Clear never
// removes a file another writer holds.
func lockPath(root string) string { return StatePath(root) + ".lock" }

// BaseCopy reads the merge base Start kept for path, and false when it kept
// none.
func BaseCopy(root, path string) ([]byte, bool, error) { return readCopy(root, BaseDir, path) }

// TemplateCopy reads the new template's file Start kept for path, and false
// when the template renders none, as for a removed file.
func TemplateCopy(root, path string) ([]byte, bool, error) {
	return readCopy(root, TemplateDir, path)
}

// ProjectCopy reads the project's file Start kept for path, as main held it
// when the session started, and false when main had none, as for an added
// file.
func ProjectCopy(root, path string) ([]byte, bool, error) {
	return readCopy(root, ProjectDir, path)
}

func readCopy(root, folder, path string) ([]byte, bool, error) {
	return readKept(TemplateStore(root), folder, path)
}

// readKept reads the copy of path st keeps in folder, and false when it
// keeps none.
func readKept(st Store, folder, path string) ([]byte, bool, error) {
	b, err := os.ReadFile(filepath.Join(st.dir(), folder, filepath.FromSlash(path)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("read %s's %s copy of %s: %w", st.words().name, folder, path, err)
	}
	return b, true, nil
}

// DiskHash is the sha256 hex of the file at path in the worktree, and empty
// for an absent file, so that a removed path is approved absent.
func DiskHash(worktree, path string) (string, error) {
	h, err := lock.HashFile(filepath.Join(worktree, filepath.FromSlash(path)))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("hash %s in the template upgrade's worktree %s: %w", path, worktree, err)
	}
	return h, nil
}

// Load reads the session open in the main checkout at root, and
// ErrNoSession when none is.
func Load(root string) (*Session, error) {
	p := filepath.Join(StatePath(root), SessionFile)
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoSession
	}
	if err != nil {
		return nil, fmt.Errorf("read the template upgrade session %s: %w", p, err)
	}
	var s Session
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, fmt.Errorf("parse the template upgrade session %s: %w; repair the file, or delete it and the branch %s* to end the session", p, err, BranchPrefix)
	}
	return &s, nil
}

// Save writes s as the session of the main checkout at root, in one step,
// under the session's own lock.
func Save(root string, s *Session) error {
	unlock, err := lockSession(root)
	if err != nil {
		return fmt.Errorf("save the template upgrade session: %w", err)
	}
	defer unlock()
	return write(root, s)
}

// Update loads the session open in the main checkout at root, lets change
// change it, and writes it when change reports a change, all under the
// session's own lock, so that writers that each change a part of the session
// keep each other's changes. A change that fails writes nothing. It answers
// the session as change left it, and ErrNoSession when none is open.
func Update(root string, change func(*Session) (bool, error)) (*Session, error) {
	// no lock file is made for a project with no session
	if _, err := Load(root); err != nil {
		return nil, err
	}
	unlock, err := lockSession(root)
	if err != nil {
		return nil, fmt.Errorf("change the template upgrade session: %w", err)
	}
	defer unlock()
	s, err := Load(root)
	if err != nil {
		return nil, err
	}
	changed, err := change(s)
	if err != nil {
		return nil, err
	}
	if changed {
		if err := write(root, s); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// lockSession takes the session's own lock in the main checkout at root.
func lockSession(root string) (func(), error) {
	dir := StatePath(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create the template upgrade session's folder %s: %w", dir, err)
	}
	return filelock.Lock(lockPath(root), lockWait)
}

// write writes s as session.json in one step; the caller holds the lock.
func write(root string, s *Session) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encode the template upgrade session to %s: %w", s.To, err)
	}
	p := filepath.Join(StatePath(root), SessionFile)
	if err := atomicfile.WriteFile(p, append(b, '\n'), 0o644); err != nil {
		return fmt.Errorf("write the template upgrade session %s: %w", p, err)
	}
	return nil
}

// Clear removes the session's state from the main checkout at root, all but
// the finished sessions kept for the record.
func Clear(root string) error {
	dir := StatePath(root)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("list the template upgrade session's folder %s to clear it: %w", dir, err)
	}
	for _, e := range entries {
		if e.Name() == FinishedDir {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if err := os.RemoveAll(p); err != nil {
			return fmt.Errorf("remove %s from the template upgrade session's folder: %w; delete it by hand", p, err)
		}
	}
	return nil
}

// StartOptions is what Start applies and records.
type StartOptions struct {
	Runner   execx.Runner
	Root     string // the main checkout
	Manifest template.Manifest
	Source   template.Source
	Options  template.Options
	Lock     *lock.Lock        // nil without a lock
	From     string            // the template version the project is at
	Base     *Base             // the merge base, rendered by the caller with RenderBase on the main checkout
	Vars     map[string]string // the variables the new lock records

	// WriteFields writes the manifest's template fields into the manifest at
	// the path given; nil leaves the manifest as the template applied it.
	WriteFields func(manifestPath string) error
	By          string
	Now         time.Time
}

// AppliedSubject is the subject of an upgrade branch's first commit, which
// applies template version to.
func AppliedSubject(to string) string {
	return fmt.Sprintf("chore: apply template v%s as flai upgrade --replace-all applies it", strings.TrimPrefix(to, "v"))
}

// Start opens a template upgrade session (ADR-0398 §1): it cuts the branch
// BranchName(o.Manifest.Version) from the main checkout's head commit, adds
// its worktree under Dir, applies the template there as flai upgrade
// --replace-all does, with the lock and the manifest's template fields,
// commits that as the branch's first commit, keeps each changed file's
// base, new template, and project copies, and saves the session with every changed
// file pending. It refuses while a session is open, while the main checkout
// is not on the project's main branch, whose head is then the checkout's,
// while a branch is in the way of the upgrade's (RequireStartable), while the
// main checkout has uncommitted files outside the folders flai writes, and
// when the branch or the worktree's folder exists. A start that fails once the
// worktree is added removes it and the branch again. The main checkout's
// files and its branch are not changed.
func Start(o StartOptions) (*Session, error) {
	if o.Base == nil {
		return nil, errors.New("start a template upgrade session: no merge base was given; render one with RenderBase")
	}
	if s, err := Load(o.Root); err == nil {
		return nil, fmt.Errorf("a template upgrade session to v%s is open since %s by %s: finish it with flai upgrade finish or end it with flai upgrade abandon", strings.TrimPrefix(s.To, "v"), s.StartedAt, s.StartedBy)
	} else if !errors.Is(err, ErrNoSession) {
		return nil, err
	}
	to := o.Manifest.Version
	if err := RequireStartable(o.Runner, o.Root, to); err != nil {
		return nil, err
	}
	if err := refuseDirty(o.Runner, o.Root); err != nil {
		return nil, err
	}
	branch := BranchName(to)
	if ok, err := branchExists(o.Runner, o.Root, branch); err != nil {
		return nil, err
	} else if ok {
		return nil, fmt.Errorf("start a template upgrade to v%s: the branch %s exists already, from a session whose state is lost; delete it with git branch -D %s and start again", strings.TrimPrefix(to, "v"), branch, branch)
	}
	wt := WorktreePath(o.Root)
	if _, err := os.Stat(wt); err == nil {
		return nil, fmt.Errorf("start a template upgrade to v%s: the folder %s exists already, from a session whose state is lost; remove it with git worktree remove --force %s and start again", strings.TrimPrefix(to, "v"), wt, wt)
	}
	head, err := o.Runner.Run(o.Root, "git", "rev-parse", "HEAD")
	if err != nil {
		return nil, fmt.Errorf("read the main checkout's head commit to cut %s from: %w; check that %s is a git repository with a commit", branch, err, o.Root)
	}
	head = strings.TrimSpace(head)
	// stale base and template copies of a session whose state is lost
	if err := Clear(o.Root); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(StatePath(o.Root), 0o755); err != nil {
		return nil, fmt.Errorf("create the template upgrade session's folder %s: %w", StatePath(o.Root), err)
	}
	if _, err := o.Runner.Run(o.Root, "git", "worktree", "prune"); err != nil {
		return nil, fmt.Errorf("prune the main checkout's stale worktrees before adding %s: %w", wt, err)
	}
	if out, err := o.Runner.Run(o.Root, "git", "worktree", "add", "-q", "-b", branch, wt, head); err != nil {
		_ = deleteBranch(o.Runner, o.Root, branch)
		return nil, fmt.Errorf("add the template upgrade's worktree %s on a new branch %s: %w: %s", wt, branch, err, strings.TrimSpace(out))
	}
	s, err := apply(o, branch, wt, head)
	if err != nil {
		if terr := teardown(o.Runner, o.Root, wt, branch); terr != nil {
			return nil, fmt.Errorf("%w; removing the worktree and branch again also failed: %w", err, terr)
		}
		if cerr := Clear(o.Root); cerr != nil {
			return nil, fmt.Errorf("%w; %w", err, cerr)
		}
		return nil, err
	}
	return s, nil
}

// apply applies the template in the worktree wt of branch, cut from head,
// commits it, keeps the copies, and saves the session.
func apply(o StartOptions, branch, wt, head string) (*Session, error) {
	to := o.Manifest.Version
	plan, err := Compute(wt, o.Manifest, o.Source, o.Options, o.Lock, o.From)
	if err != nil {
		return nil, fmt.Errorf("plan the template upgrade to v%s in %s: %w", to, wt, err)
	}
	// the worktree holds main's files until Apply writes over them
	project := map[string]rawFile{}
	for _, c := range plan.Changes {
		if c.Class == Same || c.Class == Keep || c.Class == Retain {
			continue
		}
		p := filepath.Join(wt, filepath.FromSlash(c.Path))
		b, err := os.ReadFile(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read the project's %s in %s to keep it beside the session: %w", c.Path, wt, err)
		}
		mode := fs.FileMode(0o644)
		if info, err := os.Stat(p); err == nil {
			mode = info.Mode().Perm()
		}
		project[c.Path] = rawFile{content: b, mode: mode}
	}
	policy := Policy{}
	for _, p := range plan.Conflicts() {
		policy[p] = "replace"
	}
	if _, err := Apply(wt, plan, policy); err != nil {
		return nil, fmt.Errorf("apply template v%s in %s: %w", to, wt, err)
	}
	nl := NewLock(plan, o.Source, to, o.Now)
	nl.Vars = o.Vars
	if err := lock.Save(wt, nl); err != nil {
		return nil, fmt.Errorf("write %s in %s: %w", lock.File, wt, err)
	}
	if o.WriteFields != nil {
		if err := o.WriteFields(filepath.Join(wt, manifest.File)); err != nil {
			return nil, fmt.Errorf("write the template fields of %s in %s: %w", manifest.File, wt, err)
		}
	}
	if out, err := o.Runner.Run(wt, "git", "add", "-A"); err != nil {
		return nil, fmt.Errorf("stage template v%s in %s: %w: %s", to, wt, err, strings.TrimSpace(out))
	}
	// --allow-empty: a --var that renders nothing new still opens a session
	if out, err := o.Runner.Run(wt, "git", "commit", "-q", "--allow-empty", "-m", AppliedSubject(to)); err != nil {
		return nil, fmt.Errorf("commit template v%s on %s: %w: %s; check that git has a user.name and user.email for this repository", to, branch, err, strings.TrimSpace(out))
	}
	applied, err := o.Runner.Run(wt, "git", "rev-parse", "HEAD")
	if err != nil {
		return nil, fmt.Errorf("read the commit that applied template v%s on %s: %w", to, branch, err)
	}
	s := &Session{
		From:          o.From,
		To:            to,
		Ref:           o.Source.Ref,
		Repo:          o.Source.Repo,
		Branch:        branch,
		Worktree:      wt,
		StartCommit:   head,
		AppliedCommit: strings.TrimSpace(applied),
		StartedBy:     o.By,
		StartedAt:     o.Now.UTC().Format(time.RFC3339),
		BaseRendered:  o.Base.Rendered(),
		BaseReason:    o.Base.Reason,
		Files:         []File{},
	}
	rendered, err := renderRaw(o, wt)
	if err != nil {
		return nil, err
	}
	for _, c := range plan.Changes {
		switch c.Class {
		case Same, Keep, Retain:
			continue
		}
		f := File{Path: c.Path, Class: c.Class, Status: StatusPending}
		if r, ok := rendered[c.Path]; ok && c.Class != Remove {
			if err := writeCopy(o.Root, TemplateDir, c.Path, r.content, r.mode); err != nil {
				return nil, err
			}
		}
		if p, ok := project[c.Path]; ok {
			if err := writeCopy(o.Root, ProjectDir, c.Path, p.content, p.mode); err != nil {
				return nil, err
			}
		}
		if b, ok := o.Base.File(c.Path); ok {
			if err := writeCopy(o.Root, BaseDir, c.Path, b, 0o644); err != nil {
				return nil, err
			}
			f.HasBase = true
		}
		s.Files = append(s.Files, f)
	}
	if err := Save(o.Root, s); err != nil {
		return nil, err
	}
	return s, nil
}

// rawFile is one file as the template renders it.
type rawFile struct {
	content []byte
	mode    fs.FileMode
}

// renderRaw renders the template once more, in memory, for each file as the
// template writes it: neither merged, as a marker file's plan content is,
// nor migrated, as an added workflow file's is.
func renderRaw(o StartOptions, wt string) (map[string]rawFile, error) {
	out := map[string]rawFile{}
	opt := o.Options
	opt.Collect = func(rel string, content []byte, mode fs.FileMode) {
		out[rel] = rawFile{content: content, mode: mode}
	}
	if _, err := template.Render(o.Manifest, o.Source.Dir, wt, opt); err != nil {
		return nil, fmt.Errorf("render template v%s to keep its files beside the session: %w", o.Manifest.Version, err)
	}
	return out, nil
}

// writeCopy writes content as the folder's copy of path in the session's
// state of the main checkout at root.
func writeCopy(root, folder, path string, content []byte, mode fs.FileMode) error {
	p := filepath.Join(StatePath(root), folder, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return fmt.Errorf("create the folder of the template upgrade's %s copy of %s: %w", folder, path, err)
	}
	if mode == 0 {
		mode = 0o644
	}
	if err := os.WriteFile(p, content, mode); err != nil {
		return fmt.Errorf("write the template upgrade's %s copy of %s: %w", folder, path, err)
	}
	return nil
}

// RequireStartable refuses to start a template upgrade to version to while
// the main checkout at root is not on the project's main branch, or while git
// could not make the upgrade's branch for another branch in its way, naming
// both faults at once and what to do. An empty to, before the version is
// resolved, looks only for a branch in the way of every upgrade's branch, and
// only once the checkout is found off main.
func RequireStartable(r execx.Runner, root, to string) error {
	_, err := storygit.RequireOnMain(r, root)
	var off *storygit.OffMainError
	if err != nil && !errors.As(err, &off) {
		return fmt.Errorf("start a template upgrade: %w", err)
	}
	if off == nil && to == "" {
		return nil
	}
	renames, err := branchesInTheWay(r, root, to)
	if err != nil {
		return err
	}
	switch {
	case off == nil && len(renames) == 0:
		return nil
	case off == nil:
		return fmt.Errorf("start a template upgrade: git cannot make its branch %s beside %s; rename what is in the way, which keeps its commits, and start again: %s", BranchName(to), inTheWayNames(renames), inTheWayCommands(renames))
	case len(renames) == 0:
		return fmt.Errorf("start a template upgrade: %w, and start again", off)
	}
	return fmt.Errorf("start a template upgrade: %w; then rename %s, which git cannot keep beside the upgrade's branch, and start again: %s; renaming alone is not enough, since the main checkout would still be off the main branch", off, inTheWayNames(renames), inTheWayCommands(renames))
}

// rename is a branch in the way of an upgrade's, and a free name for it.
type rename struct{ from, to string }

// branchesInTheWay lists the local branches of the repository at root beside
// which git cannot make the branch of an upgrade to version to: one whose
// name is a folder of that branch's, as template-upgrade is, and one below it.
// With no version it lists only the first kind.
func branchesInTheWay(r execx.Runner, root, to string) ([]rename, error) {
	out, err := r.Run(root, "git", "for-each-ref", "--format=%(refname)", "refs/heads")
	if err != nil {
		return nil, fmt.Errorf("start a template upgrade: list the branches of %s to see whether one is in the way of the upgrade's: %w: %s", root, err, strings.TrimSpace(out))
	}
	var names []string
	for _, l := range strings.Split(out, "\n") {
		if n := strings.TrimPrefix(strings.TrimSpace(l), "refs/heads/"); n != "" {
			names = append(names, n)
		}
	}
	branch := BranchPrefix
	if to != "" {
		branch = BranchName(to)
	}
	var found []rename
	for _, n := range names {
		if strings.HasPrefix(branch, n+"/") || to != "" && strings.HasPrefix(n, branch+"/") {
			free := freeName(names, "old-"+strings.ReplaceAll(n, "/", "-"))
			names = append(names, free)
			found = append(found, rename{from: n, to: free})
		}
	}
	return found, nil
}

// freeName is name, or name with the first number from 2 that makes it a
// branch git can make beside names.
func freeName(names []string, name string) string {
	free := name
	for i := 2; slices.ContainsFunc(names, func(n string) bool { return n == free || strings.HasPrefix(n, free+"/") }); i++ {
		free = fmt.Sprintf("%s-%d", name, i)
	}
	return free
}

// inTheWayNames names the branches in the way.
func inTheWayNames(renames []rename) string {
	var out []string
	for _, b := range renames {
		out = append(out, "the branch "+b.from)
	}
	return strings.Join(out, " and ")
}

// inTheWayCommands is the commands that rename the branches in the way.
func inTheWayCommands(renames []rename) string {
	var out []string
	for _, b := range renames {
		out = append(out, "git branch -m "+b.from+" "+b.to)
	}
	return strings.Join(out, " && ")
}

// refuseDirty refuses a main checkout at root with uncommitted files outside
// the folders flai writes (ADR-0342) and the cache, naming them.
func refuseDirty(r execx.Runner, root string) error {
	files, err := storygit.DirtyFiles(r, root)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return nil
	}
	mf, err := manifest.Load(filepath.Join(root, manifest.File))
	if err != nil {
		return fmt.Errorf("read %s to tell the folders flai writes from the project's own: %w", manifest.File, err)
	}
	folders := append(storygit.FlaiFolders(mf), ".flai-cache")
	var rest []string
	for _, f := range files {
		if !storygit.InFolders(f, folders) {
			rest = append(rest, f)
		}
	}
	if len(rest) == 0 {
		return nil
	}
	return fmt.Errorf("start a template upgrade: the main checkout has uncommitted changes outside the folders flai writes, which the upgrade's branch, cut from main's last commit, would not hold: %s; commit or stash them and start again", strings.Join(rest, ", "))
}

// branchExists reports whether the repository at root has the local branch.
func branchExists(r execx.Runner, root, branch string) (bool, error) {
	out, err := r.Run(root, "git", "branch", "--list", branch)
	if err != nil {
		return false, fmt.Errorf("look for the branch %s in %s: %w", branch, root, err)
	}
	return strings.TrimSpace(out) != "", nil
}

// deleteBranch deletes an upgrade branch, if the repository at root has it.
// It deletes no branch outside BranchPrefix.
func deleteBranch(r execx.Runner, root, branch string) error {
	if !strings.HasPrefix(branch, BranchPrefix) {
		return fmt.Errorf("delete the template upgrade branch %q: it is not under %s, so flai leaves it; delete it by hand if it is the upgrade's", branch, BranchPrefix)
	}
	ok, err := branchExists(r, root, branch)
	if err != nil || !ok {
		return err
	}
	if out, err := r.Run(root, "git", "branch", "-D", branch); err != nil {
		return fmt.Errorf("delete the template upgrade branch %s: %w: %s; delete it with git branch -D %s", branch, err, strings.TrimSpace(out), branch)
	}
	return nil
}

// teardown removes the upgrade's worktree, the folder at WorktreePath(root)
// whatever git thinks of it, and the branch. A worktree already gone is no
// error.
func teardown(r execx.Runner, root, worktree, branch string) error {
	if worktree != "" {
		if _, err := os.Stat(worktree); err == nil {
			// a folder git no longer knows as a worktree fails here, and is removed below
			_, _ = r.Run(root, "git", "worktree", "remove", "--force", worktree)
		}
	}
	wt := WorktreePath(root)
	if err := os.RemoveAll(wt); err != nil {
		return fmt.Errorf("remove the template upgrade's worktree %s: %w; delete it by hand and run git worktree prune", wt, err)
	}
	if out, err := r.Run(root, "git", "worktree", "prune"); err != nil {
		return fmt.Errorf("prune the template upgrade's worktree %s from git: %w: %s", wt, err, strings.TrimSpace(out))
	}
	return deleteBranch(r, root, branch)
}

// Abandon ends the session open in the main checkout at root without
// landing it (ADR-0398 §7): it removes the worktree, the branch, and the
// session's state but the finished sessions, and answers the session it
// ended, or ErrNoSession. Main is as it was.
func Abandon(r execx.Runner, root string) (*Session, error) {
	s, err := Load(root)
	if err != nil {
		return nil, err
	}
	if err := teardown(r, root, s.Worktree, s.Branch); err != nil {
		return nil, fmt.Errorf("abandon the template upgrade to v%s: %w", strings.TrimPrefix(s.To, "v"), err)
	}
	if err := Clear(root); err != nil {
		return nil, fmt.Errorf("abandon the template upgrade to v%s: %w", strings.TrimPrefix(s.To, "v"), err)
	}
	return s, nil
}
