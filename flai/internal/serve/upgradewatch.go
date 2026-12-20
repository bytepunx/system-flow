package serve

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/upgrade"
)

const (
	// UpgradeChanged is the notification flai serve sends a dashboard when a
	// project's template upgrade session changes, with the project, the
	// session's template version, and the step: started, file (a file of the
	// session written in its worktree, with its path), status (a file's
	// approval changed, with its path and status), block (a block's decision
	// recorded, with its path, block number, and decision), said (a message
	// added to a block's conversation, with its path and block number),
	// finished, or abandoned, wherever the change was made: from the
	// dashboard, in a shell, or by the merger (ADR-0398).
	UpgradeChanged = "upgrade"
	// upgradeWatchEvery is how often the upgrade watch looks.
	upgradeWatchEvery = time.Second
)

// The steps of an upgrade notification.
const (
	upgradeStarted   = "started"
	upgradeFile      = "file"
	upgradeStatus    = "status"
	upgradeBlock     = "block"
	upgradeSaid      = "said"
	upgradeFinished  = "finished"
	upgradeAbandoned = "abandoned"
)

// upgradeNote is one upgrade notification to the dashboard.
type upgradeNote struct {
	Project  string `json:"project"`
	Step     string `json:"step"`
	To       string `json:"to"`
	Path     string `json:"path,omitempty"`
	Block    int    `json:"block,omitempty"`
	Status   string `json:"status,omitempty"`
	Decision string `json:"decision,omitempty"`
}

// upgradeWatch looks every second at one served project's template upgrade
// session, its session.json, the files it holds in its worktree, and its
// blocks' conversations, compares them with its last look, and tells the
// dashboard of each change: a session started, a file written, a file's
// status changed, a block's decision recorded, a message added to a block's
// conversation, and the session finished or abandoned. It judges from the files,
// read only, so that a change made in a shell or by the merger is told as
// one made from the dashboard is.
type upgradeWatch struct {
	e     Entry
	log   *slog.Logger
	wg    *sync.WaitGroup
	every time.Duration
	// notify tells the dashboard, as the project's client's Notify; nil
	// tells nothing, and the watch does not look.
	notify func(method string, params any) bool

	// looked says the first look was made; session is the open session as
	// last seen, nil while none is; failed is the error last logged, so that
	// each is logged once. Only the watch's own loop reads and writes them.
	looked  bool
	session *sessionLook
	failed  string
}

// sessionLook is an open session as one look saw it.
type sessionLook struct {
	key      string // sessionKey
	to       string
	worktree string
	paths    []string // the session's files, in its order
	files    map[string]*sessionFile
	blocks   map[blockRef]upgrade.Decision
	talks    map[blockRef]*talkLook
}

// talkLook is a block's conversation as the watch last saw it: how many
// messages it holds, and its file's modification time and size, which say
// whether to read it again.
type talkLook struct {
	mod   time.Time
	size  int64
	count int
}

// blockRef names a block of a session's file.
type blockRef struct {
	path  string
	block int
}

// sessionFile is a session's file as the watch last saw it: its status in
// the session, and its file in the worktree, the modification time, size,
// and existence of which say whether to hash it again.
type sessionFile struct {
	status string
	mod    time.Time
	size   int64
	exists bool
	hash   string
}

func newUpgradeWatch(e Entry, log *slog.Logger, wg *sync.WaitGroup) *upgradeWatch {
	return &upgradeWatch{e: e, log: log, wg: wg, every: upgradeWatchEvery}
}

// start looks now and then every second in the background until ctx ends,
// once notify is set; with no dashboard to tell it does not look.
func (w *upgradeWatch) start(ctx context.Context) {
	if w.notify == nil {
		return
	}
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		for {
			w.look()
			select {
			case <-ctx.Done():
				return
			case <-time.After(w.every):
			}
		}
	}()
}

// look reads the project's session and the files it holds in its worktree,
// tells the dashboard what changed since the last look, and keeps what it
// read for the next. The first look tells nothing. A session that cannot be
// read is logged once and judged again at the next look, the last look kept.
// session.json is read whole at every look, as the merger's watch reads it:
// it is small, and its file's modification time could miss a write.
func (w *upgradeWatch) look() {
	if w.notify == nil {
		return
	}
	s, err := upgrade.Load(w.e.Root)
	if errors.Is(err, upgrade.ErrNoSession) {
		s, err = nil, nil
	}
	if err != nil {
		if msg := err.Error(); msg != w.failed {
			w.failed = msg
			w.log.Warn("template upgrade session not read", "component", "serve", "root", w.e.Root, "key", w.e.Key, "err", msg)
		}
		return
	}
	w.failed = ""
	notes := w.changes(s)
	if w.looked {
		for _, n := range notes {
			w.notify(UpgradeChanged, n)
		}
	}
	w.looked = true
}

// changes is what to tell given s, the session open now, nil while none is,
// and keeps what it saw. A session gone, or replaced by another, is told as
// finished or abandoned; one not seen before is told as started.
func (w *upgradeWatch) changes(s *upgrade.Session) []upgradeNote {
	prev := w.session
	var notes []upgradeNote
	if prev != nil && (s == nil || prev.key != sessionKey(s)) {
		notes = append(notes, w.ended(prev))
		prev = nil
	}
	switch {
	case s == nil:
		w.session = nil
	case prev == nil:
		w.session = w.newSessionLook(s)
		notes = append(notes, upgradeNote{Project: w.e.Key, Step: upgradeStarted, To: s.To})
	default:
		notes = append(notes, w.updated(prev, s)...)
	}
	return notes
}

// newSessionLook is s as seen for the first time, each of its files stated
// and hashed.
func (w *upgradeWatch) newSessionLook(s *upgrade.Session) *sessionLook {
	l := &sessionLook{key: sessionKey(s), to: s.To, worktree: sessionWorktree(w.e.Root, s), files: map[string]*sessionFile{}, blocks: map[blockRef]upgrade.Decision{}}
	for _, f := range s.Files {
		sf := &sessionFile{status: f.Status}
		sf.written(l.worktree, f.Path)
		l.paths = append(l.paths, f.Path)
		l.files[f.Path] = sf
	}
	for _, d := range s.Decisions {
		l.blocks[blockRef{d.Path, d.Block}] = d
	}
	l.talks, _ = w.talked(s, nil)
	return l
}

// updated is what changed in l's session, now s, file by file in the
// session's order, each written before its status, then block by block in
// the order the decisions are recorded, then each block whose conversation
// gained a message, by path and block; it brings l up to s. A file the
// session gains is told as written.
func (w *upgradeWatch) updated(l *sessionLook, s *upgrade.Session) []upgradeNote {
	var notes []upgradeNote
	note := func(n upgradeNote) {
		n.Project, n.To = w.e.Key, s.To
		notes = append(notes, n)
	}
	l.worktree = sessionWorktree(w.e.Root, s)
	files := make(map[string]*sessionFile, len(s.Files))
	l.paths = l.paths[:0]
	for _, f := range s.Files {
		sf, seen := l.files[f.Path]
		if !seen {
			sf = &sessionFile{status: f.Status}
		}
		if sf.written(l.worktree, f.Path) || !seen {
			note(upgradeNote{Step: upgradeFile, Path: f.Path})
		}
		if sf.status != f.Status {
			sf.status = f.Status
			note(upgradeNote{Step: upgradeStatus, Path: f.Path, Status: f.Status})
		}
		l.paths = append(l.paths, f.Path)
		files[f.Path] = sf
	}
	l.files = files
	blocks := make(map[blockRef]upgrade.Decision, len(s.Decisions))
	for _, d := range s.Decisions {
		ref := blockRef{d.Path, d.Block}
		if old, ok := l.blocks[ref]; !ok || old != d {
			note(upgradeNote{Step: upgradeBlock, Path: d.Path, Block: d.Block, Decision: d.Decision})
		}
		blocks[ref] = d
	}
	l.blocks = blocks
	var said []blockRef
	l.talks, said = w.talked(s, l.talks)
	for _, ref := range said {
		note(upgradeNote{Step: upgradeSaid, Path: ref.path, Block: ref.block})
	}
	return notes
}

// talked reads the conversations of session s's blocks, each kept in the
// main checkout as <path>/<n>.jsonl under the session's conversations
// folder, against seen, as the last look saw them, and answers them now and
// the blocks whose conversation holds more messages than seen did, sorted by
// path and block, each as talkNow judges it. One of a path s does not hold,
// or whose file is not named <n>.jsonl, is passed over, as the merger's
// watch passes it over.
func (w *upgradeWatch) talked(s *upgrade.Session, seen map[blockRef]*talkLook) (map[blockRef]*talkLook, []blockRef) {
	dir := filepath.Join(upgrade.StatePath(w.e.Root), upgrade.ConversationsDir)
	now := map[blockRef]*talkLook{}
	var said []blockRef
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n, ok := conversationBlock(d.Name())
			rel, relErr := filepath.Rel(dir, filepath.Dir(p))
			if ref := (blockRef{filepath.ToSlash(rel), n}); ok && relErr == nil && s.File(ref.path) != nil {
				talk, gained := w.talkNow(ref, d, seen[ref])
				if talk != nil {
					now[ref] = talk
				}
				if gained {
					said = append(said, ref)
				}
			}
		}
		return nil
	})
	sort.Slice(said, func(i, j int) bool {
		if said[i].path != said[j].path {
			return said[i].path < said[j].path
		}
		return said[i].block < said[j].block
	})
	return now, said
}

// talkNow is the conversation on block ref, its file d, as it is now, given
// old, as the last look saw it, nil for none, and whether it holds more
// messages than old did. It is read again only once its file's modification
// time or size changed; one that cannot be read is old, judged again at the
// next look.
func (w *upgradeWatch) talkNow(ref blockRef, d fs.DirEntry, old *talkLook) (*talkLook, bool) {
	info, err := d.Info()
	if err != nil || old != nil && info.ModTime().Equal(old.mod) && info.Size() == old.size {
		return old, false
	}
	talk, err := upgrade.Conversation(w.e.Root, ref.path, ref.block)
	if err != nil {
		return old, false
	}
	before := 0
	if old != nil {
		before = old.count
	}
	return &talkLook{mod: info.ModTime(), size: info.Size(), count: len(talk)}, len(talk) > before
}

// ended tells of l's session, no longer open: finished when the record
// flai upgrade finish keeps of its template version is this session's,
// else abandoned.
func (w *upgradeWatch) ended(l *sessionLook) upgradeNote {
	step := upgradeAbandoned
	if b, err := os.ReadFile(upgrade.FinishedPath(w.e.Root, l.to)); err == nil {
		var rec upgrade.Session
		if json.Unmarshal(b, &rec) == nil && sessionKey(&rec) == l.key {
			step = upgradeFinished
		}
	}
	return upgradeNote{Project: w.e.Key, Step: step, To: l.to}
}

// sessionWorktree is the worktree s records, or where it lies for the main
// checkout at root when s records none.
func sessionWorktree(root string, s *upgrade.Session) string {
	if s.Worktree != "" {
		return s.Worktree
	}
	return upgrade.WorktreePath(root)
}

// written reports whether the file at path in worktree holds other content
// than f last saw: it is hashed again only once its modification time, size,
// or existence changed. A file that cannot be read is judged again at the
// next look.
func (f *sessionFile) written(worktree, path string) bool {
	var mod time.Time
	var size int64
	info, err := os.Stat(filepath.Join(worktree, filepath.FromSlash(path)))
	exists := err == nil
	if exists {
		mod, size = info.ModTime(), info.Size()
	}
	if exists == f.exists && mod.Equal(f.mod) && size == f.size {
		return false
	}
	h, err := upgrade.DiskHash(worktree, path)
	if err != nil {
		return false
	}
	f.mod, f.size, f.exists = mod, size, exists
	changed := h != f.hash
	f.hash = h
	return changed
}
