package upgrade

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/filelock"
)

// Where a story's rebase merge keeps its state, relative to the main
// checkout's root: MergeDir/<story>/ holds its SessionFile, a BaseDir,
// MainDir, and StoryDir copy of each file the current stop left unmerged, the
// current stop's ConversationsDir, and under RoundsDir/<n>/ the copies and
// conversations of each earlier stop of the same rebase. A finished merge is
// moved to MergeDir/FinishedDir/<story>/<when>/.
const (
	MergeDir  = ".flai-cache/merge" // every story's rebase merge, one folder per story, git-ignored with the cache
	MainDir   = "main"              // each file as the rebase's upstream holds it at the stop: main and the story's commits replayed so far (index stage 2)
	StoryDir  = "story"             // each file as the story's commit being replayed holds it (index stage 3)
	RoundsDir = "rounds"            // the earlier stops' copies and conversations, at rounds/<n>/
)

// How a story's rebase merge ended, as FinishRebase records it.
const (
	RebaseCompleted  = "completed"  // the rebase finished
	RebaseAborted    = "aborted"    // the rebase was aborted
	RebaseSuperseded = "superseded" // another rebase of the story stopped while it was open, or its stop went to the story's agent
)

// ErrNoRebaseMerge is what the calls on a story's rebase merge answer, wrapped
// with the story, when none is open for it.
var ErrNoRebaseMerge = errors.New("no rebase merge is open for the story: its rebase has not stopped on conflicts recorded for the merger, or that rebase has finished")

// storyID is the form of a story's ID, which names its merge's folder.
var storyID = regexp.MustCompile(`^S-[0-9]+$`)

// RebaseMerge is a story's rebase stopped on conflicts, recorded for the
// merger and the operator to settle block by block, as its SessionFile
// records it. Each stop of the same rebase is a round; the current round's
// files and decisions are Files and Decisions.
type RebaseMerge struct {
	Story     string `json:"story"`      // the story, S-nnnn
	Worktree  string `json:"worktree"`   // the story's worktree, absolute, where the rebase waits
	Branch    string `json:"branch"`     // the story's branch being rebased
	Main      string `json:"main"`       // the commit the rebase replays the story onto: main's when it started
	Replayed  string `json:"replayed"`   // the story's commit whose replay stopped, this round's
	Round     int    `json:"round"`      // this stop's number in the rebase, from 1
	StartedBy string `json:"started_by"` // who recorded the first stop
	StartedAt string `json:"started_at"` // when, RFC3339 in UTC
	StoppedAt string `json:"stopped_at"` // when this round's stop was recorded, RFC3339 in UTC
	Files     []File `json:"files"`      // each path this stop left unmerged

	// Decisions records how this round's blocks were settled, each block
	// named by its file and its number among the file's blocks as the stop
	// left it.
	Decisions []Decision `json:"decisions,omitempty"`

	Rounds     []RebaseRound `json:"rounds,omitempty"`      // the earlier stops of the rebase, oldest first
	Outcome    string        `json:"outcome,omitempty"`     // RebaseCompleted, RebaseAborted, or RebaseSuperseded, once finished
	FinishedAt string        `json:"finished_at,omitempty"` // when it finished, RFC3339 in UTC
}

// RebaseRound is an earlier stop of a story's rebase, kept for the record
// once the rebase went on past it.
type RebaseRound struct {
	Round     int        `json:"round"`
	Replayed  string     `json:"replayed"`
	StoppedAt string     `json:"stopped_at"`
	Files     []File     `json:"files"`
	Decisions []Decision `json:"decisions,omitempty"`
}

// File returns the merge's file at path in this round, or nil when the stop
// did not leave it unmerged.
func (m *RebaseMerge) File(path string) *File { return findFile(m.Files, path) }

// Decision returns this round's decision on block n of path, or nil when
// none is recorded.
func (m *RebaseMerge) Decision(path string, n int) *Decision {
	return findDecision(m.Decisions, path, n)
}

// Decide records d, replacing this round's decision on the same block.
func (m *RebaseMerge) Decide(d Decision) { m.Decisions = decideIn(m.Decisions, d) }

// Refresh sends back to pending every approved file whose content in the
// story's worktree is no longer the content approved, and reports whether it
// changed any. The caller saves the merge.
func (m *RebaseMerge) Refresh() bool { return refreshFiles(m.Files, m.Worktree) }

// Pending is the paths of this round's files not approved, in the merge's
// order.
func (m *RebaseMerge) Pending() []string {
	var out []string
	for _, f := range m.Files {
		if f.Status != StatusApproved {
			out = append(out, f.Path)
		}
	}
	return out
}

func (m *RebaseMerge) ledgerFiles() []File         { return m.Files }
func (m *RebaseMerge) ledgerDecisions() []Decision { return m.Decisions }
func (m *RebaseMerge) ledgerWorktree() string      { return m.Worktree }

func (m *RebaseMerge) notHeld(what, p string) error {
	return fmt.Errorf("%s %s in %s's rebase merge: the rebase's stop did not leave it unmerged, so it is not among the merge's files; flai upgrade status --story %s lists the files", what, p, m.Story, m.Story)
}

// rebaseStore is the Store of story's rebase merge in the main checkout at
// root.
type rebaseStore struct{ root, story string }

// RebaseStore is the Store of story's rebase merge in the main checkout at
// root.
func RebaseStore(root, story string) Store { return rebaseStore{root: root, story: story} }

// RebasePath is the folder of story's rebase merge in the main checkout at
// root.
func RebasePath(root, story string) string {
	// Base keeps a malformed story inside MergeDir; the calls that write refuse it
	return filepath.Join(root, filepath.FromSlash(MergeDir), filepath.Base(filepath.Clean("/"+story)))
}

func (r rebaseStore) dir() string { return RebasePath(r.root, r.story) }

func (rebaseStore) sideFolder(s side) string { return [...]string{BaseDir, MainDir, StoryDir}[s] }

// lock takes the merge's own lock, beside its folder so that a finish that
// moves the folder never moves a file another writer holds.
func (r rebaseStore) lock() (func(), error) {
	if !storyID.MatchString(r.story) {
		return nil, fmt.Errorf("open the rebase merge of %q: it is not a story's ID; give one as S-nnnn", r.story)
	}
	return filelock.Lock(r.dir()+".lock", lockWait)
}

// load reads the merge; the caller holds the lock or only reads.
func (r rebaseStore) load() (*RebaseMerge, error) {
	p := filepath.Join(r.dir(), SessionFile)
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s: %w", r.story, ErrNoRebaseMerge)
	}
	if err != nil {
		return nil, fmt.Errorf("read %s's rebase merge %s: %w", r.story, p, err)
	}
	var m RebaseMerge
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("parse %s's rebase merge %s: %w; repair the file, or remove %s and let the next stop of the rebase record it again", r.story, p, err, r.dir())
	}
	return &m, nil
}

// write writes m as the merge's SessionFile in one step; the caller holds the
// lock.
func (r rebaseStore) write(m *RebaseMerge) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s's rebase merge: %w", r.story, err)
	}
	p := filepath.Join(r.dir(), SessionFile)
	if err := os.MkdirAll(r.dir(), 0o755); err != nil {
		return fmt.Errorf("create the folder of %s's rebase merge %s: %w", r.story, r.dir(), err)
	}
	if err := atomicfile.WriteFile(p, append(b, '\n'), 0o644); err != nil {
		return fmt.Errorf("write %s's rebase merge %s: %w", r.story, p, err)
	}
	return nil
}

func (r rebaseStore) update(change func(ledger) (bool, error)) (ledger, error) {
	m, err := r.change(func(m *RebaseMerge) (bool, error) { return change(m) })
	if err != nil {
		return nil, err
	}
	return m, nil
}

// change loads the merge under its lock, lets fn change it, and writes it
// when fn reports a change; a failing fn writes nothing.
func (r rebaseStore) change(fn func(*RebaseMerge) (bool, error)) (*RebaseMerge, error) {
	unlock, err := r.lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	m, err := r.load()
	if err != nil {
		return nil, err
	}
	changed, err := fn(m)
	if err != nil {
		return nil, err
	}
	if changed {
		if err := r.write(m); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// start is the three-way merge of the stop's copies, as ADR-0398 §2 merges
// a file: what flai's merge settles is the story's and the upstream's lines
// layered, and each section both changed apart is a conflict block over the
// upstream's text. A binary file has no blocks.
func (rebaseStore) start(sd sides) *Provenance {
	if sd.none() || sd.binary() {
		return nil
	}
	return MergeFile(sd.base, sd.hasBase, sd.template, sd.project)
}

func (r rebaseStore) words() storeWords {
	return storeWords{
		name:     r.story + "'s rebase merge",
		origin:   "the rebase's stop",
		status:   "flai upgrade status --story " + r.story,
		worktree: r.story + "'s worktree",
	}
}

func (rebaseStore) approvesSettled() bool { return true }

// binary reports whether a copy holds a NUL byte, as git takes a file for
// binary.
func (sd sides) binary() bool {
	return slices.ContainsFunc([][]byte{sd.base, sd.template, sd.project}, func(b []byte) bool { return bytes.IndexByte(b, 0) >= 0 })
}

// LoadRebase reads story's rebase merge in the main checkout at root, and
// ErrNoRebaseMerge, wrapped, when none is open.
func LoadRebase(root, story string) (*RebaseMerge, error) {
	return rebaseStore{root: root, story: story}.load()
}

// RebaseMerges reads every story's open rebase merge in the main checkout at
// root, in the order of the stories' folders.
func RebaseMerges(root string) ([]*RebaseMerge, error) {
	dir := filepath.Join(root, filepath.FromSlash(MergeDir))
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list the rebase merges in %s: %w", dir, err)
	}
	var out []*RebaseMerge
	for _, e := range entries {
		if !e.IsDir() || !storyID.MatchString(e.Name()) {
			continue
		}
		m, err := LoadRebase(root, e.Name())
		if errors.Is(err, ErrNoRebaseMerge) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// RebaseOptions is what RecordRebase reads a story's stopped rebase with.
type RebaseOptions struct {
	Runner   execx.Runner
	Root     string // the main checkout
	Story    string // the story, S-nnnn
	Worktree string // the story's worktree, where its rebase stopped
	By       string // who records the stop
	Now      time.Time
}

// rebaseStop is what a stopped rebase's worktree says of the stop.
type rebaseStop struct {
	branch   string         // the branch being rebased
	onto     string         // the commit it is rebased onto
	replayed string         // the commit whose replay stopped
	paths    []string       // the unmerged paths, in git's order
	stages   map[string]int // per path, its index stages present as bits 1<<stage
}

// RecordRebase records the stop of story's rebase, waiting in its worktree
// on unmerged paths, as story's rebase merge in the main checkout (S-1027).
// It keeps each unmerged path's base, upstream, and story copies from the
// index's stages 1, 2, and 3; writes into the worktree, in place of git's
// conflict markers, the three-way merge of each text file as ADR-0398 §2
// merges it, so that a section both sides changed apart holds the upstream's
// text and opens a conflict block; approves at once each file that merge
// settles whole; and leaves the rest pending for the merger. A later stop of
// the same rebase opens the merge's next round, keeping the earlier round's
// copies and conversations under RoundsDir; the same stop recorded again
// changes nothing; a merge left open by another rebase of the story is
// finished as superseded first. It refuses a worktree where no rebase
// waits or none of whose paths is unmerged, writing nothing.
func RecordRebase(o RebaseOptions) (*RebaseMerge, error) {
	st := rebaseStore{root: o.Root, story: o.Story}
	stop, err := readStop(o.Runner, o.Worktree)
	if err != nil {
		return nil, fmt.Errorf("record %s's stopped rebase: %w", o.Story, err)
	}
	unlock, err := st.lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	old, err := st.load()
	if err != nil && !errors.Is(err, ErrNoRebaseMerge) {
		return nil, err
	}
	sameRebase := old != nil && old.Branch == stop.branch && old.Main == stop.onto && old.Worktree == o.Worktree
	if sameRebase && old.Replayed == stop.replayed {
		return old, nil
	}
	staged, err := stageCopies(o, stop)
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(staged) }()
	now := o.Now.UTC().Format(time.RFC3339)
	var m *RebaseMerge
	switch {
	case sameRebase:
		if err := st.archiveRound(old); err != nil {
			return nil, err
		}
		m = old
		m.Rounds = append(m.Rounds, RebaseRound{Round: old.Round, Replayed: old.Replayed, StoppedAt: old.StoppedAt, Files: old.Files, Decisions: old.Decisions})
		m.Round++
	default:
		if old != nil {
			if _, err := st.finish(old, RebaseSuperseded, o.Now); err != nil {
				return nil, err
			}
		}
		// what a merge whose SessionFile is lost left behind
		if err := os.RemoveAll(st.dir()); err != nil {
			return nil, fmt.Errorf("clear the folder of %s's rebase merge %s before recording its stop: %w; delete it by hand", o.Story, st.dir(), err)
		}
		m = &RebaseMerge{Story: o.Story, Worktree: o.Worktree, Branch: stop.branch, Main: stop.onto, Round: 1, StartedBy: o.By, StartedAt: now}
	}
	m.Replayed, m.StoppedAt, m.Files, m.Decisions = stop.replayed, now, []File{}, nil
	if err := st.placeCopies(staged); err != nil {
		return nil, err
	}
	for _, p := range stop.paths {
		f, err := st.mergeStopped(m, p, stop.stages[p]&(1<<1) != 0, o.By, now)
		if err != nil {
			return nil, err
		}
		m.Files = append(m.Files, f)
	}
	if err := st.write(m); err != nil {
		return nil, err
	}
	return m, nil
}

// readStop reads the rebase waiting in the worktree at wt: the branch it
// rebases, the commit it rebases onto, the commit whose replay stopped, and
// each unmerged path with its stages.
func readStop(r execx.Runner, wt string) (rebaseStop, error) {
	state, ok := rebaseStateDir(r, wt)
	if !ok {
		return rebaseStop{}, fmt.Errorf("no rebase waits in %s; record a rebase only once it stops on conflicts", wt)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(state, name))
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(b))
	}
	stop := rebaseStop{branch: strings.TrimPrefix(read("head-name"), "refs/heads/"), onto: read("onto"), stages: map[string]int{}}
	if stop.branch == "" || stop.onto == "" {
		return rebaseStop{}, fmt.Errorf("the rebase waiting in %s does not record the branch it rebases or the commit it rebases onto in %s; finish or abort it there with git rebase --continue or --abort", wt, state)
	}
	replayed, err := r.Run(wt, "git", "rev-parse", "--verify", "--quiet", "REBASE_HEAD")
	if err != nil {
		return rebaseStop{}, fmt.Errorf("read the commit whose replay stopped the rebase in %s, REBASE_HEAD: %w", wt, err)
	}
	stop.replayed = strings.TrimSpace(replayed)
	out, err := r.Run(wt, "git", "ls-files", "--unmerged", "-z")
	if err != nil {
		return rebaseStop{}, fmt.Errorf("list the unmerged paths of the rebase stopped in %s: %w", wt, err)
	}
	for _, rec := range strings.Split(out, "\x00") {
		meta, p, ok := strings.Cut(strings.TrimSpace(rec), "\t")
		if !ok {
			continue
		}
		fields := strings.Fields(meta)
		if len(fields) != 3 {
			return rebaseStop{}, fmt.Errorf("read the unmerged paths of the rebase stopped in %s: git ls-files printed %q, not a mode, an object, and a stage", wt, meta)
		}
		n, err := strconv.Atoi(fields[2])
		if err != nil || n < 1 || n > 3 {
			return rebaseStop{}, fmt.Errorf("read the unmerged paths of the rebase stopped in %s: git ls-files printed stage %q for %s, not 1, 2, or 3", wt, fields[2], p)
		}
		if _, seen := stop.stages[p]; !seen {
			stop.paths = append(stop.paths, p)
		}
		stop.stages[p] |= 1 << n
	}
	if len(stop.paths) == 0 {
		return rebaseStop{}, fmt.Errorf("the rebase stopped in %s leaves no path unmerged, so there is nothing for the merger; continue it with flai stream sync", wt)
	}
	return stop, nil
}

// rebaseStateDir is the folder in the worktree at dir's git directory where
// the rebase waiting there keeps its state, rebase-merge or rebase-apply; ok
// is false when no rebase waits.
func rebaseStateDir(r execx.Runner, dir string) (string, bool) {
	for _, state := range []string{"rebase-merge", "rebase-apply"} {
		p, err := r.Run(dir, "git", "rev-parse", "--git-path", state)
		if err != nil || p == "" {
			continue
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		if _, err := os.Stat(p); err == nil {
			return p, true
		}
	}
	return "", false
}

// stageCopies writes each unmerged path's copy of each stage it has into a
// new folder beside the merges, under BaseDir, MainDir, and StoryDir, with
// git checkout-index, which writes a stage's bytes as they are, and answers
// the folder.
func stageCopies(o RebaseOptions, stop rebaseStop) (string, error) {
	parent := filepath.Join(o.Root, filepath.FromSlash(MergeDir))
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", fmt.Errorf("create the rebase merges' folder %s: %w", parent, err)
	}
	staged, err := os.MkdirTemp(parent, "."+o.Story+"-stop-")
	if err != nil {
		return "", fmt.Errorf("create a folder in %s for the copies of %s's stopped rebase: %w", parent, o.Story, err)
	}
	folders := [...]string{BaseDir, MainDir, StoryDir}
	for i, folder := range folders {
		n := i + 1
		var paths []string
		for _, p := range stop.paths {
			if stop.stages[p]&(1<<n) != 0 {
				paths = append(paths, p)
			}
		}
		if len(paths) == 0 {
			continue
		}
		prefix := filepath.Join(staged, folder) + string(filepath.Separator)
		args := append([]string{"checkout-index", "-f", "--stage=" + strconv.Itoa(n), "--prefix=" + prefix, "--"}, paths...)
		if out, err := o.Runner.Run(o.Worktree, "git", args...); err != nil {
			_ = os.RemoveAll(staged)
			return "", fmt.Errorf("copy stage %d of %s from the rebase stopped in %s: %w: %s", n, strings.Join(paths, ", "), o.Worktree, err, strings.TrimSpace(out))
		}
	}
	return staged, nil
}

// archiveRound moves the copies and conversations of m's current round under
// RoundsDir/<round>/; the caller holds the lock.
func (r rebaseStore) archiveRound(m *RebaseMerge) error {
	to := filepath.Join(r.dir(), RoundsDir, strconv.Itoa(m.Round))
	if err := os.MkdirAll(to, 0o755); err != nil {
		return fmt.Errorf("create %s to keep round %d of %s's rebase merge: %w", to, m.Round, r.story, err)
	}
	for _, name := range []string{BaseDir, MainDir, StoryDir, ConversationsDir} {
		from := filepath.Join(r.dir(), name)
		if _, err := os.Stat(from); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := os.Rename(from, filepath.Join(to, name)); err != nil {
			return fmt.Errorf("keep round %d's %s of %s's rebase merge under %s: %w", m.Round, name, r.story, to, err)
		}
	}
	return nil
}

// placeCopies moves the copies stageCopies wrote into the merge's folder.
func (r rebaseStore) placeCopies(staged string) error {
	if err := os.MkdirAll(r.dir(), 0o755); err != nil {
		return fmt.Errorf("create the folder of %s's rebase merge %s: %w", r.story, r.dir(), err)
	}
	for _, name := range []string{BaseDir, MainDir, StoryDir} {
		from := filepath.Join(staged, name)
		if _, err := os.Stat(from); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := os.Rename(from, filepath.Join(r.dir(), name)); err != nil {
			return fmt.Errorf("move the %s copies of %s's stopped rebase into %s: %w", name, r.story, r.dir(), err)
		}
	}
	return nil
}

// mergeStopped answers the merge's file at path, whose copies are placed:
// for a text file, it writes the three-way merge of its copies into the
// worktree and approves the file, by by at at, when that merge leaves no
// block. A binary file is left as git left it, pending.
func (r rebaseStore) mergeStopped(m *RebaseMerge, path string, hasBase bool, by, at string) (File, error) {
	f := File{Path: path, Class: Conflict, Status: StatusPending, HasBase: hasBase}
	sd, err := readSides(r, f)
	if err != nil {
		return File{}, err
	}
	pv := r.start(sd)
	if pv == nil {
		return f, nil
	}
	if err := writeMerged(m.Worktree, path, pv.Text, sd.template == nil); err != nil {
		return File{}, fmt.Errorf("write the merge of %s into %s's worktree: %w", path, r.story, err)
	}
	if len(pv.Blocks) > 0 {
		return f, nil
	}
	h, err := DiskHash(m.Worktree, path)
	if err != nil {
		return File{}, err
	}
	f.Status, f.ApprovedHash, f.ApprovedBy, f.ApprovedAt = StatusApproved, h, by, at
	return f, nil
}

// writeMerged writes text as path in worktree, keeping the file's mode, or
// removes the file when text is empty and the upstream had none.
func writeMerged(worktree, path string, text []byte, upstreamAbsent bool) error {
	p := filepath.Join(worktree, filepath.FromSlash(path))
	if len(text) == 0 && upstreamAbsent {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(p); err == nil {
		mode = info.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return atomicfile.WriteFile(p, text, mode)
}

// AllApproved reports whether every file of the session st keeps is
// approved, after sending back to pending each approved file changed on disk
// since, and answers the pending paths in the session's order.
func AllApproved(st Store) (bool, []string, error) {
	l, err := st.update(refreshLedger)
	if err != nil {
		return false, nil, err
	}
	var pending []string
	for _, f := range l.ledgerFiles() {
		if f.Status != StatusApproved {
			pending = append(pending, f.Path)
		}
	}
	return len(pending) == 0, pending, nil
}

// StageRebase stages every file of story's rebase merge in the main checkout
// at root with git add in the story's worktree, once every file is approved,
// so that flai stream sync continues the rebase (ADR-0294), and answers the
// paths staged. It first sends back to pending each approved file changed on
// disk since, and refuses while a file is pending, naming the files and
// staging none.
func StageRebase(r execx.Runner, root, story string) ([]string, error) {
	st := rebaseStore{root: root, story: story}
	var pending, staged []string
	_, err := st.change(func(m *RebaseMerge) (bool, error) {
		changed := m.Refresh()
		if pending = m.Pending(); len(pending) > 0 {
			return changed, nil
		}
		for _, f := range m.Files {
			staged = append(staged, f.Path)
		}
		args := append([]string{"add", "-A", "--"}, staged...)
		if out, err := r.Run(m.Worktree, "git", args...); err != nil {
			return changed, fmt.Errorf("stage the approved files of %s's rebase merge in %s: %w: %s; stage them there with git add", story, m.Worktree, err, strings.TrimSpace(out))
		}
		return changed, nil
	})
	if err != nil {
		return nil, err
	}
	if len(pending) > 0 {
		return nil, fmt.Errorf("stage %s's rebase merge: %d file(s) are pending: %s; the merger resolves their blocks, or the operator settles them, and each file is approved once its blocks are settled; %s shows what waits", story, len(pending), strings.Join(pending, ", "), st.words().status)
	}
	return staged, nil
}

// FinishRebase ends story's rebase merge in the main checkout at root, as
// outcome says, at now: once its rebase completed or was aborted, or, as
// RebaseSuperseded, once its stop went to the story's agent with the rebase
// still waiting (ADR-0428 §2). It records the outcome and moves the merge's folder under
// MergeDir/FinishedDir/<story>/, and answers where it now lies.
func FinishRebase(root, story, outcome string, now time.Time) (string, error) {
	switch outcome {
	case RebaseCompleted, RebaseAborted, RebaseSuperseded:
	default:
		return "", fmt.Errorf("finish %s's rebase merge: the outcome %q is none of %s, %s, and %s", story, outcome, RebaseCompleted, RebaseAborted, RebaseSuperseded)
	}
	st := rebaseStore{root: root, story: story}
	unlock, err := st.lock()
	if err != nil {
		return "", err
	}
	defer unlock()
	m, err := st.load()
	if err != nil {
		return "", err
	}
	return st.finish(m, outcome, now)
}

// finish records m's outcome and moves its folder under
// MergeDir/FinishedDir/<story>/<when>/; the caller holds the lock.
func (r rebaseStore) finish(m *RebaseMerge, outcome string, now time.Time) (string, error) {
	m.Outcome, m.FinishedAt = outcome, now.UTC().Format(time.RFC3339)
	if err := r.write(m); err != nil {
		return "", err
	}
	to := filepath.Join(r.root, filepath.FromSlash(MergeDir), FinishedDir, r.story, now.UTC().Format("20060102T150405Z"))
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return "", fmt.Errorf("create %s to keep %s's finished rebase merge: %w", filepath.Dir(to), r.story, err)
	}
	if err := os.Rename(r.dir(), to); err != nil {
		return "", fmt.Errorf("move %s's finished rebase merge from %s to %s: %w; move it by hand", r.story, r.dir(), to, err)
	}
	return to, nil
}
