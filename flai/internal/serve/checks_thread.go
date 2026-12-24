package serve

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The operator's thread on a held host-wide checks list (ADR-0341 §4,
// I-0450). While the host configuration holds the retired host-wide checks
// list or timeout, every checks run on the host is refused; flai serve keeps
// one thread of its own open on system-flow.yaml in each project it serves
// with the checks action on, carrying the move into this project and the
// clear as the operator's actions, and journals a warning when it opens it. Each project's launcher reconciles
// at its look, which reads the host configuration again: it opens the thread
// when the list is held and none is recorded, and resolves the recorded one
// once the keys are gone or the checks action is turned off, then forgets it.
// The record is checks-threads.json in the serve folder, by project root, so
// a thread is opened once: not again at a later look, nor after a restart,
// nor after the operator resolved it by hand while the list is still held.

// checksThreadTitle is the title of the thread on a held host-wide checks
// list, fixed, so that a thread opened but not recorded is found by it rather
// than opened again.
var checksThreadTitle = workitem.CleanTitle("This host holds a host-wide checks list: every checks run is refused until it is moved or cleared")

// checksThreads is what checks-threads.json keeps: by project root, the ID of
// the thread flai serve opened in that project on the held host-wide list.
type checksThreads map[string]string

func (d Dir) checksThreadsFile() string { return filepath.Join(string(d), "checks-threads.json") }

// checksThreadsMu orders the read-modify-write of checks-threads.json by the
// launchers of one flai serve; an OS lock on the file orders it against
// another process.
var checksThreadsMu sync.Mutex

// checksThreads reads checks-threads.json; none kept is none recorded.
func (d Dir) checksThreads() (checksThreads, error) {
	out := checksThreads{}
	data, err := os.ReadFile(d.checksThreadsFile())
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("%s: %w; delete it, and flai serve keeps it afresh, finding its open threads by their title", d.checksThreadsFile(), err)
	}
	return out, nil
}

// keepChecksThread records id as the thread of the project at root, and none
// when id is empty, leaving every other project's as the file holds it; a
// file that does not parse is replaced.
func (d Dir) keepChecksThread(root, id string) error {
	checksThreadsMu.Lock()
	defer checksThreadsMu.Unlock()
	defer lockFile(d.checksThreadsFile() + ".lock")()
	all, err := d.checksThreads()
	if err != nil {
		all = checksThreads{}
	}
	if id == "" {
		delete(all, root)
	} else {
		all[root] = id
	}
	return d.write(d.checksThreadsFile(), all)
}

// noteChecksThread reconciles, at a look, the project's thread on a held
// host-wide checks list with the host configuration as it reads now: while
// the list is held and the checks action is on, it opens one when none is
// recorded, or records the open one it finds by its title, journalling and
// warning only when it opens one; once the list is gone, or the action is
// off, it resolves the recorded thread, saying why, and forgets it. A thread
// the operator resolved while the list is still held is not opened again. A
// look with nothing held and nothing recorded reads no thread. Every failure
// is warned of and the look goes on; the next look tries again.
func (l *launcher) noteChecksThread(repo *workitem.Repo) {
	if l.checks == nil {
		return
	}
	cfg, err := l.checks(repo)
	if err != nil {
		l.warn("checks thread: the host configuration could not be read, so the thread on a host-wide checks list is left as it is", "err", err)
		return
	}
	held := cfg.Enabled && cfg.Refused != ""
	all, err := l.dir.checksThreads()
	lost := err != nil
	if lost {
		l.warn("checks thread: the record of the threads on a host-wide checks list could not be read; they are found by their title", "path", l.dir.checksThreadsFile(), "err", err)
		all = checksThreads{}
	}
	id, recorded := all[l.entry.Root]
	if held == recorded && !lost {
		return
	}
	open, err := openChecksThreads(repo)
	if err != nil {
		l.warn("checks thread: the threads on system-flow.yaml could not be read, so the one on a host-wide checks list is left as it is; the next look tries again", "err", err)
		return
	}
	now := l.now()
	keep := id
	switch {
	case held:
		keep = l.openChecksThread(repo, open, cfg.Refused, now)
	case recorded || lost:
		// the lost record recorded nothing to resolve: the open thread is
		// found by its title instead
		th := open[id]
		if lost {
			th = openTitled(open, checksThreadTitle)
		}
		keep = ""
		if th != nil && !l.resolveChecksThread(repo, th, checksSettledText(cfg), now) {
			keep = th.ID
		}
	}
	if keep == id && !lost {
		return
	}
	if err := l.dir.keepChecksThread(l.entry.Root, keep); err != nil {
		l.warn("checks thread: the record of the threads on a host-wide checks list could not be kept; the next look finds the thread by its title", "path", l.dir.checksThreadsFile(), "err", err)
	}
}

// openChecksThread is the ID of the open thread on the held host-wide list,
// found among open by its title, or opened with the move into this project
// and the clear as its actions, journalled and warned of with refused; ""
// when it could not be opened, which is warned of.
func (l *launcher) openChecksThread(repo *workitem.Repo, open map[string]*threads.Thread, refused string, now time.Time) string {
	if th := openTitled(open, checksThreadTitle); th != nil {
		return th.ID
	}
	th, err := threads.New(repo, threads.NewOptions{Title: checksThreadTitle, On: manifest.File, Author: readyEmptyAuthor, Text: l.checksThreadText(), Now: now,
		Actions: []actions.Action{actions.ChecksMove(l.entry.Root), actions.ChecksClear()}})
	if err != nil {
		l.warn("checks thread: the thread on a host-wide checks list could not be opened, so the operator is not told here; the next look tries again", "err", err)
		return ""
	}
	if l.record != nil {
		l.record(hostapi.Entry{At: now.UTC().Format(time.RFC3339), Action: hostapi.ActionChecks, Method: "serve.look", Project: l.entry.Key, Root: l.entry.Root, By: readyEmptyAuthor,
			Outcome: "refused", Detail: refused})
	}
	l.warn("host-wide checks list held: every checks run is refused; a thread to the operator is opened", "thread", th.ID, "advice", refused)
	return th.ID
}

// resolveChecksThread resolves th, the thread on the host-wide list, saying
// why, and says whether it did; a failure is warned of.
func (l *launcher) resolveChecksThread(repo *workitem.Repo, th *threads.Thread, why string, now time.Time) bool {
	if _, err := threads.Resolve(repo, th.ID, readyEmptyAuthor, why, now); err != nil {
		l.warn("checks thread: the thread on a host-wide checks list could not be resolved; the next look tries again", "thread", th.ID, "err", err)
		return false
	}
	l.log("checks thread resolved", "thread", th.ID)
	return true
}

// openChecksThreads are the open threads flai serve opened on the project's
// system-flow.yaml on a held host-wide checks list, by ID.
func openChecksThreads(repo *workitem.Repo) (map[string]*threads.Thread, error) {
	all, err := threads.For(repo, manifest.File)
	if err != nil {
		return nil, fmt.Errorf("read the threads on %s: %w; fix the thread file it names", manifest.File, err)
	}
	out := map[string]*threads.Thread{}
	for _, th := range all {
		if th.Open() && th.Opener() == readyEmptyAuthor && th.Title == checksThreadTitle {
			out[th.ID] = th
		}
	}
	return out, nil
}

// checksThreadText is the text of the thread on a held host-wide list: that
// it reaches no project and every checks run here is refused, the host's
// refusal in the thread's own words, what its two actions do, the move naming
// this project's main checkout, and that flai serve resolves the thread once
// the keys are gone. It names no command: the actions carry them.
func (l *launcher) checksThreadText() string {
	return fmt.Sprintf("This host's configuration holds a host-wide checks list, which reaches no project since ADR-0341: every checks run on this host, "+
		"in this project too, is refused until the list is moved into the projects it was written for, or removed.\n\n"+
		"**Move the checks** makes the list this project's own checks, in its main checkout `%s`, and removes it from the host. "+
		"It moves the list into this project alone. **Clear the checks** removes the list for good, moving it into no project. "+
		"Once the host-wide keys are gone, each project runs its own checks, and flai serve resolves this thread.",
		l.entry.Root)
}

// checksSettledText is the resolving entry of the thread on the host-wide
// list, once cfg no longer holds it for the project: that the keys are gone,
// or that the checks action is off here.
func checksSettledText(cfg ChecksConfig) string {
	if cfg.Refused == "" {
		return "The host-wide checks list is gone from this host's configuration: each project runs its own checks, its override, else its manifest's `checks:`."
	}
	return "The checks action is off for this project, so no checks run here to be refused; flai serve opens this thread again if it is turned on while the host still holds the host-wide list."
}
