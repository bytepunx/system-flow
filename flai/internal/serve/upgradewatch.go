package serve

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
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
	// dashboard, in a shell, or by the merger (ADR-0398). It is sent too when
	// a story's rebase merge changes (ADR-0400, S-1028), with the project and
	// the story in place of the version, and the same steps: started as the
	// merge opens and as each later stop of its rebase opens its next round,
	// finished once its rebase completed, and abandoned once it was aborted,
	// superseded by another rebase of the story, or its merge removed.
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

// upgradeNote is one upgrade notification to the dashboard: of the template
// upgrade session, with its version in To and no Story, or of a story's
// rebase merge, with the story in Story and no To.
type upgradeNote struct {
	Project  string `json:"project"`
	Story    string `json:"story,omitempty"`
	Step     string `json:"step"`
	To       string `json:"to,omitempty"`
	Path     string `json:"path,omitempty"`
	Block    int    `json:"block,omitempty"`
	Status   string `json:"status,omitempty"`
	Decision string `json:"decision,omitempty"`
}

// upgradeWatch looks every second at one served project's template upgrade
// session and at each story's open rebase merge: its session.json, the files
// it holds in its worktree, and its blocks' conversations. It compares them
// with its last look, and tells the dashboard of each change: a session or
// merge started, a file written, a file's status changed, a block's decision
// recorded, a message added to a block's conversation, and the session or
// merge finished or abandoned. It judges from the files, read only, so that
// a change made in a shell or by the merger is told as one made from the
// dashboard is.
type upgradeWatch struct {
	e     Entry
	log   *slog.Logger
	wg    *sync.WaitGroup
	every time.Duration
	// notify tells the dashboard, as the project's client's Notify; nil
	// tells nothing, and the watch does not look.
	notify func(method string, params any) bool

	// looked says the first look at the session was made; session is the
	// open session as last seen, nil while none is; failed is the error last
	// logged, so that each is logged once. mergesLooked, merges, by story,
	// and mergesFailed are the same of the stories' rebase merges. Only the
	// watch's own loop reads and writes them.
	looked       bool
	session      *sessionLook
	failed       string
	mergesLooked bool
	merges       map[string]*sessionLook
	mergesFailed string
}

// ledgerNow is a template upgrade session or a story's rebase merge as one
// look read it: what the watch compares with its last look.
type ledgerNow struct {
	key       string      // tells one session, or one rebase's merge, from another
	round     int         // the merge's round; 0 for a session
	note      upgradeNote // the project and the version or story each note of it carries
	worktree  string
	files     []upgrade.File
	decisions []upgrade.Decision
	talkDir   string // where its blocks' conversations are kept, as <path>/<n>.jsonl
	talk      func(path string, n int) ([]upgrade.Message, error)
}

// holds reports whether path is among n's files.
func (n *ledgerNow) holds(path string) bool {
	return slices.ContainsFunc(n.files, func(f upgrade.File) bool { return f.Path == path })
}

// sessionLook is an open session or rebase merge as one look saw it.
type sessionLook struct {
	key      string // ledgerNow.key
	round    int
	note     upgradeNote
	worktree string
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

// look tells the dashboard what changed since the last look in the
// project's session, then in the stories' rebase merges, in the order of
// the stories, and keeps what it read for the next.
func (w *upgradeWatch) look() {
	if w.notify == nil {
		return
	}
	notes := w.lookSession()
	notes = append(notes, w.lookMerges()...)
	for _, n := range notes {
		w.notify(UpgradeChanged, n)
	}
}

// lookSession reads the project's session and the files it holds in its
// worktree and answers what to tell of it. The first look tells nothing. A
// session that cannot be read is logged once and judged again at the next
// look, the last look kept. session.json is read whole at every look, as the
// merger's watch reads it: it is small, and its file's modification time
// could miss a write.
func (w *upgradeWatch) lookSession() []upgradeNote {
	s, err := upgrade.Load(w.e.Root)
	if errors.Is(err, upgrade.ErrNoSession) {
		s, err = nil, nil
	}
	if err != nil {
		if msg := err.Error(); msg != w.failed {
			w.failed = msg
			w.log.Warn("template upgrade session not read", "component", "serve", "root", w.e.Root, "key", w.e.Key, "err", msg)
		}
		return nil
	}
	w.failed = ""
	var now *ledgerNow
	if s != nil {
		now = w.sessionNow(s)
	}
	var notes []upgradeNote
	w.session, notes = changed(w.session, now, w.ended)
	if !w.looked {
		w.looked = true
		return nil
	}
	return notes
}

// lookMerges reads every story's open rebase merge and the files each holds
// in its story's worktree, and answers what to tell of them, story by story
// in order; a merge gone since the last look is told ended. The first look
// tells nothing. Merges that cannot be listed are logged once and judged
// again at the next look, the last look kept.
func (w *upgradeWatch) lookMerges() []upgradeNote {
	merges, err := upgrade.RebaseMerges(w.e.Root)
	if err != nil {
		if msg := err.Error(); msg != w.mergesFailed {
			w.mergesFailed = msg
			w.log.Warn("rebase merges not read", "component", "serve", "root", w.e.Root, "key", w.e.Key, "err", msg)
		}
		return nil
	}
	w.mergesFailed = ""
	open := make(map[string]*upgrade.RebaseMerge, len(merges))
	stories := make([]string, 0, len(merges)+len(w.merges))
	for _, m := range merges {
		open[m.Story] = m
		stories = append(stories, m.Story)
	}
	for story := range w.merges {
		if open[story] == nil {
			stories = append(stories, story)
		}
	}
	sort.Strings(stories)
	looks := make(map[string]*sessionLook, len(merges))
	var notes []upgradeNote
	for _, story := range stories {
		var now *ledgerNow
		if m := open[story]; m != nil {
			now = w.mergeNow(m)
		}
		l, told := changed(w.merges[story], now, w.mergeEnded)
		if l != nil {
			looks[story] = l
		}
		notes = append(notes, told...)
	}
	w.merges = looks
	if !w.mergesLooked {
		w.mergesLooked = true
		return nil
	}
	return notes
}

// sessionNow is session s as the watch compares it.
func (w *upgradeWatch) sessionNow(s *upgrade.Session) *ledgerNow {
	root := w.e.Root
	return &ledgerNow{
		key:       sessionKey(s),
		note:      upgradeNote{Project: w.e.Key, To: s.To},
		worktree:  sessionWorktree(root, s),
		files:     s.Files,
		decisions: s.Decisions,
		talkDir:   filepath.Join(upgrade.StatePath(root), upgrade.ConversationsDir),
		talk:      func(path string, n int) ([]upgrade.Message, error) { return upgrade.Conversation(root, path, n) },
	}
}

// mergeNow is story's rebase merge m as the watch compares it.
func (w *upgradeWatch) mergeNow(m *upgrade.RebaseMerge) *ledgerNow {
	store := upgrade.RebaseStore(w.e.Root, m.Story)
	return &ledgerNow{
		key:       rebaseKey(m),
		round:     m.Round,
		note:      upgradeNote{Project: w.e.Key, Story: m.Story},
		worktree:  m.Worktree,
		files:     m.Files,
		decisions: m.Decisions,
		talkDir:   filepath.Join(upgrade.RebasePath(w.e.Root, m.Story), upgrade.ConversationsDir),
		talk:      func(path string, n int) ([]upgrade.Message, error) { return upgrade.ConversationIn(store, path, n) },
	}
}

// rebaseKey tells one rebase's merge of a story from another: the story and
// when its merge started; the rounds of one rebase share it.
func rebaseKey(m *upgrade.RebaseMerge) string { return m.Story + " " + m.StartedAt }

// changed is what to tell given prev, a session or merge as the last look
// saw it, and now, as this look read it, either nil while none is open, and
// the look to keep. One gone, or replaced by another, is told as ended
// says; one not seen before, or on a round prev was not, is told as
// started.
func changed(prev *sessionLook, now *ledgerNow, ended func(*sessionLook) upgradeNote) (*sessionLook, []upgradeNote) {
	var notes []upgradeNote
	if prev != nil && (now == nil || prev.key != now.key) {
		notes = append(notes, ended(prev))
		prev = nil
	}
	switch {
	case now == nil:
		return nil, notes
	case prev == nil || prev.round != now.round:
		started := now.note
		started.Step = upgradeStarted
		return newLook(now), append(notes, started)
	default:
		return prev, append(notes, updated(prev, now)...)
	}
}

// newLook is n as seen for the first time, each of its files stated and
// hashed.
func newLook(n *ledgerNow) *sessionLook {
	l := &sessionLook{key: n.key, round: n.round, note: n.note, worktree: n.worktree, files: map[string]*sessionFile{}, blocks: map[blockRef]upgrade.Decision{}}
	for _, f := range n.files {
		sf := &sessionFile{status: f.Status}
		sf.written(l.worktree, f.Path)
		l.files[f.Path] = sf
	}
	for _, d := range n.decisions {
		l.blocks[blockRef{d.Path, d.Block}] = d
	}
	l.talks, _ = talked(n, nil)
	return l
}

// updated is what changed in l's session or merge, now n, file by file in
// its order, each written before its status, then block by block in the
// order the decisions are recorded, then each block whose conversation
// gained a message, by path and block; it brings l up to n. A file it gains
// is told as written.
func updated(l *sessionLook, n *ledgerNow) []upgradeNote {
	var notes []upgradeNote
	note := func(c upgradeNote) {
		c.Project, c.To, c.Story = n.note.Project, n.note.To, n.note.Story
		notes = append(notes, c)
	}
	l.note, l.worktree = n.note, n.worktree
	files := make(map[string]*sessionFile, len(n.files))
	for _, f := range n.files {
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
		files[f.Path] = sf
	}
	l.files = files
	blocks := make(map[blockRef]upgrade.Decision, len(n.decisions))
	for _, d := range n.decisions {
		ref := blockRef{d.Path, d.Block}
		if old, ok := l.blocks[ref]; !ok || old != d {
			note(upgradeNote{Step: upgradeBlock, Path: d.Path, Block: d.Block, Decision: d.Decision})
		}
		blocks[ref] = d
	}
	l.blocks = blocks
	var said []blockRef
	l.talks, said = talked(n, l.talks)
	for _, ref := range said {
		note(upgradeNote{Step: upgradeSaid, Path: ref.path, Block: ref.block})
	}
	return notes
}

// talked reads the conversations of n's blocks, each kept as <path>/<n>.jsonl
// under its conversations folder, against seen, as the last look saw them,
// and answers them now and the blocks whose conversation holds more messages
// than seen did, sorted by path and block, each as talkNow judges it. One of
// a path n does not hold, or whose file is not named <n>.jsonl, is passed
// over, as the merger's watch passes it over.
func talked(n *ledgerNow, seen map[blockRef]*talkLook) (map[blockRef]*talkLook, []blockRef) {
	now := map[blockRef]*talkLook{}
	var said []blockRef
	_ = filepath.WalkDir(n.talkDir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			block, ok := conversationBlock(d.Name())
			rel, relErr := filepath.Rel(n.talkDir, filepath.Dir(p))
			if ref := (blockRef{filepath.ToSlash(rel), block}); ok && relErr == nil && n.holds(ref.path) {
				talk, gained := talkNow(ref, d, seen[ref], n.talk)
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

// talkNow is the conversation on block ref, its file d, as it is now, read
// with read, given old, as the last look saw it, nil for none, and whether
// it holds more messages than old did. It is read again only once its
// file's modification time or size changed; one that cannot be read is old,
// judged again at the next look.
func talkNow(ref blockRef, d fs.DirEntry, old *talkLook, read func(path string, n int) ([]upgrade.Message, error)) (*talkLook, bool) {
	info, err := d.Info()
	if err != nil || old != nil && info.ModTime().Equal(old.mod) && info.Size() == old.size {
		return old, false
	}
	talk, err := read(ref.path, ref.block)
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
	if b, err := os.ReadFile(upgrade.FinishedPath(w.e.Root, l.note.To)); err == nil {
		var rec upgrade.Session
		if json.Unmarshal(b, &rec) == nil && sessionKey(&rec) == l.key {
			step = upgradeFinished
		}
	}
	return upgradeNote{Project: w.e.Key, Step: step, To: l.note.To}
}

// mergeEnded tells of l's rebase merge, no longer open: finished when the
// newest record upgrade.FinishRebase kept of its rebase, under
// MergeDir/FinishedDir/<story>/, says the rebase completed, else abandoned:
// aborted, superseded, or removed with no record.
func (w *upgradeWatch) mergeEnded(l *sessionLook) upgradeNote {
	story := l.note.Story
	step := upgradeAbandoned
	dir := filepath.Join(w.e.Root, filepath.FromSlash(upgrade.MergeDir), upgrade.FinishedDir, story)
	entries, _ := os.ReadDir(dir)
	for i := len(entries) - 1; i >= 0; i-- {
		b, err := os.ReadFile(filepath.Join(dir, entries[i].Name(), upgrade.SessionFile))
		var rec upgrade.RebaseMerge
		if err != nil || json.Unmarshal(b, &rec) != nil || rebaseKey(&rec) != l.key {
			continue
		}
		if rec.Outcome == upgrade.RebaseCompleted {
			step = upgradeFinished
		}
		break
	}
	return upgradeNote{Project: w.e.Key, Story: story, Step: step}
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
