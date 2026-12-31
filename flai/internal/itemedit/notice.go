package itemedit

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/filelock"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A Notice says that someone edited an item, and what of it. It is how an
// agent hears of an edit the designer made (S-0085). The notices are a log
// under .flai-cache, outside git, like an agent's cursor: tooling never owns
// state, and losing them loses only the telling, never the edit, which is in
// the files and in git.
//
// They are not a front matter key, on purpose. Items are parsed strictly, so
// a flai that does not know a key refuses the whole item, and two flai of
// different versions do serve one repository: the installed one runs the MCP
// server and may run flai serve while a newer one is used from the tree.
type Notice struct {
	At      string   `json:"at"`
	By      string   `json:"by"`
	ID      string   `json:"id"`
	Type    string   `json:"type"`
	Title   string   `json:"title"`
	Changed []string `json:"changed"`
}

// keep is how many notices are kept; older ones are dropped when it doubles.
const keep = 500

// NoticesPath is where the notices of a repository are.
func NoticesPath(repo *workitem.Repo) string { return filepath.Join(repo.CacheDir(), "edits.jsonl") }

// note records an edit that was just made.
func note(repo *workitem.Repo, n Notice) {
	// The notice is stamped when it is written, not when the edit began: an
	// agent woken by the item's file may have looked, and moved its cursor,
	// in the second between the two.
	if at := time.Now().UTC().Format(workitem.TimeFormat); at > n.At {
		n.At = at
	}
	Record(repo, n)
}

// Record appends a notice as it is. A failure is not the edit's, so it does
// not fail it: it is logged at warn, and the edit stands.
func Record(repo *workitem.Repo, n Notice) {
	path := NoticesPath(repo)
	warnUnwritten(path, appendKept(path, n, validNotice))
}

// lockWait is how long a writer waits for another to finish with a log: a
// write holds it to count the lines of a log of at most 2*keep and append
// one, and parses them only at a cut, once in keep appends.
const lockWait = 5 * time.Second

// lockPath is the lock beside the log at path, which every write to the log
// holds: edits.lock for edits.jsonl, overlaps.lock for overlaps.jsonl.
func lockPath(path string) string { return strings.TrimSuffix(path, filepath.Ext(path)) + ".lock" }

// appendKept appends v as one JSON line to the log at path, first cutting the
// log to its newest keep entries, of those that parse and ok accepts, when it
// holds twice that many lines. It holds the log's lock across the read, the cut, and the
// append, so that no writer's append falls between another's read and its
// cut (I-0391), and the cut replaces the file in one step, so a reader never
// finds it empty or half written. The append opens the log after the cut, so
// it lands in the new file. An append that cuts nothing parses nothing: every
// writer of the log waits for the lock, so the parse, the costly part, is left
// to the one append in keep that needs it (S-0928). A failed read or cut still
// appends, and is returned with whatever else failed.
func appendKept[T any](path string, v T, ok func(T) bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("record a notice in %s: create its folder: %w; check that the project's .flai-cache is writable", path, err)
	}
	line, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("record a notice in %s: encode it: %w", path, err)
	}
	unlock, err := filelock.Lock(lockPath(path), lockWait)
	if err != nil {
		return fmt.Errorf("record a notice in %s: %w", path, err)
	}
	defer unlock()
	lines, err := countLines(path)
	if err == nil && lines >= 2*keep {
		var all []T
		if all, err = readKept(path, ok); err == nil {
			err = cut(path, all[max(0, len(all)-keep):])
		}
	}
	return errors.Join(err, appendLine(path, line))
}

// countLines returns how many lines the log at path holds, parsing none; a
// missing log holds none.
func countLines(path string) (int, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("count the lines of the log %s: %w; check that it is readable", path, err)
	}
	return bytes.Count(data, []byte{'\n'}), nil
}

// cut replaces the log at path with kept, one JSON line each.
func cut[T any](path string, kept []T) error {
	var b bytes.Buffer
	for _, old := range kept {
		line, err := json.Marshal(old)
		if err != nil {
			return fmt.Errorf("cut the log %s to its newest %d entries: encode one: %w; the log stays as it was", path, keep, err)
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	if err := atomicfile.WriteFile(path, b.Bytes(), 0o600); err != nil {
		return fmt.Errorf("cut the log %s to its newest %d entries: %w; the log stays as it was, so check that the project's .flai-cache is writable", path, keep, err)
	}
	return nil
}

// appendLine appends line and a newline to the log at path, creating it.
func appendLine(path string, line []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("append a notice to %s: %w; check that the project's .flai-cache is writable", path, err)
	}
	_, werr := f.Write(append(line, '\n'))
	if werr != nil {
		werr = fmt.Errorf("append a notice to %s: %w; check that the disk has room", path, werr)
	}
	if cerr := f.Close(); cerr != nil {
		werr = errors.Join(werr, fmt.Errorf("append a notice to %s: close it: %w; check that the disk has room", path, cerr))
	}
	return werr
}

// warnUnwritten logs err, from a write to the log at path, at warn: the
// edit or acceptance the notice tells of stands, and only the telling is lost.
func warnUnwritten(path string, err error) {
	if err != nil {
		slog.Default().Warn("notice log not written in full", "component", "itemedit", "path", path, "err", err)
	}
}

// warnUnread logs err, from a read of the log at path, at warn: the reader
// goes on with the entries read before it.
func warnUnread(path string, err error) {
	if err != nil {
		slog.Default().Warn("notice log not read in full", "component", "itemedit", "path", path, "err", err)
	}
}

// validNotice is whether n names an item and when.
func validNotice(n Notice) bool { return n.ID != "" && n.At != "" }

// Notices returns every notice kept, oldest first.
func Notices(repo *workitem.Repo) []Notice {
	path := NoticesPath(repo)
	all, err := readKept(path, validNotice)
	warnUnread(path, err)
	return all
}

// readKept returns the entries of the log at path that parse and that ok
// accepts, oldest first; a missing log has none. A line that does not parse
// is passed over, as the end of an append still being written is. On an
// error it returns the entries read before it.
func readKept[T any](path string, ok func(T) bool) ([]T, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the log %s: %w; check that it is readable", path, err)
	}
	var out []T
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		var v T
		if json.Unmarshal(sc.Bytes(), &v) == nil && ok(v) {
			out = append(out, v)
		}
	}
	if err = sc.Err(); err != nil {
		err = fmt.Errorf("read the log %s: %w; a line over 1 MiB stops the read, so remove that line", path, err)
	}
	if cerr := f.Close(); cerr != nil {
		err = errors.Join(err, fmt.Errorf("read the log %s: close it: %w", path, cerr))
	}
	return out, err
}

// An Overlap tells an open story that an accepted story changed paths its
// claim covers (S-0132, ADR-0046), so that its agent syncs and tests against
// them before its own acceptance finds them; or that a write grew the claim of
// one story in progress into another's (I-0059), so that their agents
// coordinate before either changes the paths. A notice of the second kind
// names both stories, in Grew and Reached, and leaves Accepted empty, so a flai
// that predates it passes over it rather than report an acceptance. Overlaps
// are a log of their own beside the edit notices, not in it: a flai that
// predates them reads every line of edits.jsonl as an edit, and would tell the
// agent to reread its story instead of to sync.
type Overlap struct {
	At       string   `json:"at"`
	By       string   `json:"by"`                 // who accepted, or who wrote the touches
	ID       string   `json:"id"`                 // the open story told
	Title    string   `json:"title"`              // its title
	Accepted string   `json:"accepted,omitempty"` // the story accepted
	Grew     string   `json:"grew,omitempty"`     // the story in progress whose claim grew
	Reached  string   `json:"reached,omitempty"`  // the story in progress whose claim it grew into
	Paths    []string `json:"paths"`              // what it changed, or what the claim gained, that the open story's claim covers
}

// Cause is the story the notice is about besides the one told: the story
// accepted, or the other of the two whose claims grew to overlap.
func (o Overlap) Cause() string {
	switch {
	case o.Accepted != "":
		return o.Accepted
	case o.ID == o.Grew:
		return o.Reached
	}
	return o.Grew
}

// OverlapsPath is where the overlap notices of a repository are.
func OverlapsPath(repo *workitem.Repo) string {
	return filepath.Join(repo.CacheDir(), "overlaps.jsonl")
}

// RecordOverlap appends an overlap notice. A failure is logged at warn, as for
// edits: the acceptance or the write happened, and git or the item has what
// changed.
func RecordOverlap(repo *workitem.Repo, o Overlap) {
	path := OverlapsPath(repo)
	warnUnwritten(path, appendKept(path, o, validOverlap))
}

// validOverlap is whether o names a story, when, and its cause.
func validOverlap(o Overlap) bool {
	return o.ID != "" && o.At != "" && (o.Accepted != "" || (o.Grew != "" && o.Reached != ""))
}

// Overlaps returns every overlap notice kept, oldest first.
func Overlaps(repo *workitem.Repo) []Overlap {
	path := OverlapsPath(repo)
	all, err := readKept(path, validOverlap)
	warnUnread(path, err)
	return all
}

// A SyncNotice tells a story in progress that the main branch's head moved
// by paths its branch changes, and what flai serve's sync of its branch did
// about it (ADR-0401 §4): rebased it cleanly onto a commit, stopped on
// conflicts, or as git stopped it with no path in conflict, and aborted it,
// so that no rebase waits under the working agent, or did not run, and why.
// It is a log of its own beside the overlap notices, not in it: a cut of a
// log keeps only the lines its own kind accepts, so a cut of overlaps.jsonl
// would drop it, and one of its own the overlaps.
type SyncNotice struct {
	At    string `json:"at"`
	By    string `json:"by"`    // who synced: flai, for flai serve
	ID    string `json:"id"`    // the story in progress told
	Title string `json:"title"` // its title
	Main  string `json:"main"`  // the main branch
	Head  string `json:"head"`  // the commit main's head moved to
	// Landed are the stories that the commits main brought in name, as their
	// subjects' [S-nnnn] tags do, in main's order, newest first.
	Landed []string `json:"landed,omitempty"`
	// Paths are what main brought in that the story's branch changes too, or,
	// with a passing flai verify, that overlap its change set.
	Paths   []string `json:"paths"`
	Outcome string   `json:"outcome"`        // SyncClean, SyncStopped, or SyncNotRun
	Onto    string   `json:"onto,omitempty"` // with SyncClean, the commit of main the branch is now on
	// Conflicts are, with SyncStopped, the paths the rebase stopped on.
	Conflicts []string `json:"conflicts,omitempty"`
	// GitSaid is, with SyncStopped, set when git stopped the rebase with no
	// path in conflict, to what git said, "" when git gave no reason. A
	// notice written before it has none, and says only that the sync stopped.
	GitSaid *string `json:"git_said,omitempty"`
	// Why is, with SyncNotRun, why the sync did not run or what refused it;
	// with SyncStopped, set only when the rebase could not be aborted, or
	// when the agent edited the worktree meanwhile, and then says so and what
	// became of the edits (ADR-0428 §5).
	Why string `json:"why,omitempty"`
	// Aborted is, with SyncStopped, whether the rebase was aborted, so that
	// nothing waits in the worktree. A notice written before it has none, and
	// an empty Why says the same.
	Aborted bool `json:"aborted,omitempty"`
}

// The outcomes of a SyncNotice.
const (
	// SyncClean: the branch was rebased cleanly onto main.
	SyncClean = "synced"
	// SyncStopped: the rebase stopped, on conflicts or as git stopped it
	// with none, and was aborted, unless Why says it could not be.
	SyncStopped = "stopped"
	// SyncNotRun: the sync did not run, or refused, and the story is synced
	// at its agent's next task_done or flai stream sync.
	SyncNotRun = "not-run"
)

// SyncNoticesPath is where the sync notices of a repository are.
func SyncNoticesPath(repo *workitem.Repo) string {
	return filepath.Join(repo.CacheDir(), "syncs.jsonl")
}

// RecordSync appends a sync notice. A failure is logged at warn, as for
// edits: the sync happened, or did not, and git has what it did.
func RecordSync(repo *workitem.Repo, s SyncNotice) {
	path := SyncNoticesPath(repo)
	warnUnwritten(path, appendKept(path, s, validSync))
}

// validSync is whether s names a story, when, main's head, and an outcome
// this flai knows.
func validSync(s SyncNotice) bool {
	switch s.Outcome {
	case SyncClean, SyncStopped, SyncNotRun:
		return s.ID != "" && s.At != "" && s.Head != ""
	}
	return false
}

// SyncNotices returns every sync notice kept, oldest first.
func SyncNotices(repo *workitem.Repo) []SyncNotice {
	path := SyncNoticesPath(repo)
	all, err := readKept(path, validSync)
	warnUnread(path, err)
	return all
}

// Summary says the notice in words, for the story's agent: what landed on
// main and what the sync did, and what is left for the agent to do.
func (s SyncNotice) Summary() string {
	head := s.Head
	if len(head) > 12 {
		head = head[:12]
	}
	main := s.Main
	if main == "" {
		main = "the main branch"
	}
	landed := ""
	if len(s.Landed) > 0 {
		landed = " with " + workitem.Shorten(s.Landed, 5)
	}
	what := fmt.Sprintf("%s moved to %s%s and changed %s, which %s %s changes too", main, head, landed, workitem.Shorten(s.Paths, 10), s.ID, s.Title)
	if len(s.Paths) == 0 {
		what = fmt.Sprintf("%s moved to %s%s, which %s %s must be rebased onto", main, head, landed, s.ID, s.Title)
	}
	switch s.Outcome {
	case SyncClean:
		onto := s.Onto
		if len(onto) > 12 {
			onto = onto[:12]
		}
		if onto == "" {
			onto = head
		}
		return fmt.Sprintf("%s: flai synced %s cleanly onto %s. Run the tests before you go on", what, s.ID, onto)
	case SyncStopped:
		return what + ": " + s.stopped()
	}
	return fmt.Sprintf("%s: flai did not sync %s, as %s. Your next task_done or flai stream sync %s syncs it", what, s.ID, s.Why, s.ID)
}

// stopped says, for Summary, what stopped the sync: conflicts, which it
// names, or git with no path in conflict, and what git said; with neither
// known, as in a notice that predates GitSaid, only that it stopped. Then
// whether flai aborted the rebase, and what the agent does next.
func (s SyncNotice) stopped() string {
	sync := "flai's sync of " + s.ID
	stop, join, said, cleared := sync+" stopped", " and", "", ""
	switch {
	case s.GitSaid != nil && *s.GitSaid != "":
		stop, join = "git stopped "+sync+" with no path in conflict", ", and"
		said, cleared = ". Git said: "+*s.GitSaid, "what git said is cleared"
	case s.GitSaid != nil:
		stop, join = "git stopped "+sync+" with no path in conflict and gave no reason", ", and"
		cleared = "what stops git is cleared"
	case len(s.Conflicts) > 0:
		stop = sync + " stopped on conflicts in " + workitem.Shorten(s.Conflicts, 10)
	}
	if s.Why == "" || s.Aborted {
		next := fmt.Sprintf("Your next task_done or flai stream sync %s meets the same stop", s.ID)
		if cleared != "" {
			next += " until " + cleared
		}
		if s.Why != "" {
			return stop + ", and " + s.Why + said + ". " + next
		}
		return stop + join + " flai aborted it, so the branch is as it was" + said + ". " + next
	}
	next := fmt.Sprintf("Settle it, then run flai stream sync %s", s.ID)
	if cleared != "" {
		next = fmt.Sprintf("Once %s, run flai stream sync %s again", cleared, s.ID)
	}
	return stop + ", and " + s.Why + said + ". " + next
}
