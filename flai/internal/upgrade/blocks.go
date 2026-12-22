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
)

// ClassSettled is the class of a line on disk in the place of a block whose
// decision settles it, merged, restored, or approved, whatever its class
// would be otherwise (ADR-0398 §3).
const ClassSettled = "settled"

// Message is one thing said in a block's conversation.
type Message struct {
	Author string `json:"author"`
	At     string `json:"at"` // RFC3339 in UTC
	Text   string `json:"text"`
}

// settles reports whether a block's decision settles it.
func settles(decision string) bool {
	switch decision {
	case DecisionMerged, DecisionRestored, DecisionApproved:
		return true
	}
	return false
}

// located is a block of a session's file as Start left the file.
type located struct {
	path  string      // the file's path as the session holds it
	start *Provenance // the file as Start left it, classed
	block StartBlock
}

// decision is the decision on l's block, with its note, by, and now.
func (l *located) decision(decision, note, by string, now time.Time) Decision {
	return Decision{
		Path:     l.path,
		Block:    l.block.ID,
		Kind:     l.block.Kind,
		Hash:     l.block.Hash,
		Decision: decision,
		Note:     note,
		By:       by,
		At:       now.UTC().Format(time.RFC3339),
	}
}

// locate finds block n of the file at p, as the session's start left the
// file, in l, which st keeps, refusing an absolute path, a path l does not
// hold, and a block number the file does not have; verb names the action for
// the refusals.
func locate(st Store, l ledger, p string, n int, verb string) (*located, error) {
	clean, err := sessionPath(st, l, p, verb+" a block of")
	if err != nil {
		return nil, err
	}
	f := l.File(clean)
	sd, err := readSides(st, *f)
	if err != nil {
		return nil, err
	}
	start := st.start(sd)
	blocks, _, err := startBlocks(st, l, *f, start)
	if err != nil {
		return nil, err
	}
	for _, b := range blocks {
		if b.ID == n {
			return &located{path: clean, start: start, block: b}, nil
		}
	}
	w := st.words()
	if len(blocks) == 0 {
		return nil, fmt.Errorf("%s block %d of %s in %s: the file has no blocks as %s left it, so there is none to %s; %s %s shows the file", verb, n, clean, w.name, w.origin, verb, w.status, clean)
	}
	return nil, fmt.Errorf("%s block %d of %s in %s: the file has blocks 1 to %d as %s left it; %s %s lists them", verb, n, clean, w.name, len(blocks), w.origin, w.status, clean)
}

// decide locates block n of the file at p in the session st keeps, lets
// choose make its decision, and records that, all under the session's lock;
// a refusal or a failure of choose writes nothing to the session. Where st
// approves settled files, a decision that leaves every block of the file
// settled approves the file as it is on disk, by the decision's maker. It
// answers the decision recorded, or the error that no session is open.
func decide(st Store, p string, n int, verb string, choose func(ledger, *located) (Decision, error)) (*Decision, error) {
	var out Decision
	_, err := st.update(func(l ledger) (bool, error) {
		loc, err := locate(st, l, p, n, verb)
		if err != nil {
			return false, err
		}
		if out, err = choose(l, loc); err != nil {
			return false, err
		}
		l.Decide(out)
		if st.approvesSettled() {
			if err := approveSettled(st, l, loc.path, out.By, out.At); err != nil {
				return false, err
			}
		}
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// approveSettled approves the file at path of l as it is on disk, by by at
// at, when it has blocks and every one is settled; an open block leaves the
// file as it is, for the operator.
func approveSettled(st Store, l ledger, path, by, at string) error {
	f := l.File(path)
	sd, err := readSides(st, *f)
	if err != nil {
		return err
	}
	blocks, _, err := startBlocks(st, l, *f, st.start(sd))
	if err != nil {
		return err
	}
	if len(blocks) == 0 || slices.ContainsFunc(blocks, func(b StartBlock) bool { return !settles(b.Decision) }) {
		return nil
	}
	h, err := DiskHash(l.ledgerWorktree(), path)
	if err != nil {
		return fmt.Errorf("approve %s in %s once its blocks are settled: %w", path, st.words().name, err)
	}
	f.Status, f.ApprovedHash, f.ApprovedBy, f.ApprovedAt = StatusApproved, h, by, at
	return nil
}

// Restore writes block n of the file at path, as Start left the file, back
// into the worktree of the session open in the main checkout at root, at the
// block's place in the file as it is on disk now, and records the block
// restored by by at now (ADR-0398 §5): the project's lines of a conflict,
// in place of what the file holds there, or of a project-dropped block,
// inserted; the template's lines of a template-dropped block, inserted. An
// approved file whose content this changes goes back to pending. It refuses
// a path the session does not hold and a block number the file does not
// have, writing nothing, and answers the decision recorded, or ErrNoSession.
func Restore(root, path string, n int, by string, now time.Time) (*Decision, error) {
	return RestoreIn(TemplateStore(root), path, n, by, now)
}

// RestoreIn is Restore for the session st keeps; in a story's rebase merge
// the project's lines are the story's and the template's are the upstream's.
func RestoreIn(st Store, path string, n int, by string, now time.Time) (*Decision, error) {
	return decide(st, path, n, "restore", func(l ledger, loc *located) (Decision, error) {
		if err := restoreOnDisk(st, l.ledgerWorktree(), loc); err != nil {
			return Decision{}, err
		}
		l.Refresh()
		return loc.decision(DecisionRestored, "restored by "+by, by, now), nil
	})
}

// ApproveBlock records block n of the file at path, as Start left the file,
// approved as it is on disk in the worktree of the session open in the main
// checkout at root, by by at now, changing nothing on disk (ADR-0398 §5): the
// operator accepts the erasure or the merge it holds. It refuses as Restore
// does, writing nothing, and answers the decision recorded, or ErrNoSession.
func ApproveBlock(root, path string, n int, by string, now time.Time) (*Decision, error) {
	return ApproveBlockIn(TemplateStore(root), path, n, by, now)
}

// ApproveBlockIn is ApproveBlock for the session st keeps.
func ApproveBlockIn(st Store, path string, n int, by string, now time.Time) (*Decision, error) {
	return decide(st, path, n, "approve", func(_ ledger, loc *located) (Decision, error) {
		return loc.decision(DecisionApproved, "approved as it is on disk by "+by, by, now), nil
	})
}

// Say adds text, by by at now, to the conversation on block n of the file at
// path, as Start left the file, in the session open in the main checkout at
// root, leaving the block's decision as it is (ADR-0398 §6). It refuses empty
// text, a path the session does not hold, and a block number the file does
// not have, writing nothing, and answers the message added, or ErrNoSession.
func Say(root, path string, n int, text, by string, now time.Time) (*Message, error) {
	return SayIn(TemplateStore(root), path, n, text, by, now)
}

// SayIn is Say for the session st keeps.
func SayIn(st Store, path string, n int, text, by string, now time.Time) (*Message, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("talk about block %d of %s in %s: the text is empty; say what you have to say about the block", n, path, st.words().name)
	}
	var out Message
	_, err := st.update(func(l ledger) (bool, error) {
		loc, err := locate(st, l, path, n, "talk about")
		if err != nil {
			return false, err
		}
		out = Message{Author: by, At: now.UTC().Format(time.RFC3339), Text: text}
		// the conversation is a file of its own: the session is not written
		return false, appendMessage(conversationPath(st, loc.path, n), out)
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Conversation reads the conversation on block n of the file at path in the
// main checkout at root, oldest first; none said is an empty conversation.
// It refuses an absolute path or one that leaves the project.
func Conversation(root, path string, n int) ([]Message, error) {
	return ConversationIn(TemplateStore(root), path, n)
}

// ConversationIn is Conversation for the session st keeps.
func ConversationIn(st Store, path string, n int) ([]Message, error) {
	clean, err := conversationFile(st, path, n)
	if err != nil {
		return nil, err
	}
	return readConversation(st, clean, n)
}

// readConversation reads the conversation on block n of the file at the
// clean path in the session st keeps, oldest first.
func readConversation(st Store, clean string, n int) ([]Message, error) {
	name := st.words().name
	p := conversationPath(st, clean, n)
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return []Message{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the conversation on block %d of %s in %s, %s: %w", n, clean, name, p, err)
	}
	out := []Message{}
	for i, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var m Message
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			return nil, fmt.Errorf("parse line %d of the conversation on block %d of %s in %s, %s: %w; repair or remove the line", i+1, n, clean, name, p, err)
		}
		out = append(out, m)
	}
	return out, nil
}

// conversationFile answers p cleaned and with forward slashes, refusing an
// absolute path or one that leaves the project.
func conversationFile(st Store, p string, n int) (string, error) {
	local := filepath.Clean(filepath.FromSlash(p))
	if !filepath.IsLocal(local) {
		w := st.words()
		return "", fmt.Errorf("read the conversation on block %d of %s in %s: the path is absolute or leaves the project; give it from the project's root as %s lists it", n, p, w.name, w.status)
	}
	return filepath.ToSlash(local), nil
}

// conversationPath is where the conversation on block n of the file at the
// clean path lies in the session st keeps.
func conversationPath(st Store, clean string, n int) string {
	return filepath.Join(st.dir(), ConversationsDir, filepath.FromSlash(clean), fmt.Sprintf("%d.jsonl", n))
}

// appendMessage appends m to the conversation file at p as one JSON line,
// creating the file and its folders.
func appendMessage(p string, m Message) error {
	b, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("encode a message for the conversation %s: %w", p, err)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return fmt.Errorf("create the folder of the conversation %s: %w", p, err)
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open the conversation %s to add a message: %w", p, err)
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		_ = f.Close()
		return fmt.Errorf("add a message to the conversation %s: %w", p, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("add a message to the conversation %s: %w", p, err)
	}
	return nil
}

// restoreOnDisk writes l's block back into its file in worktree, the
// worktree of the session st keeps, as restored answers it, creating the
// file when it is absent.
func restoreOnDisk(st Store, worktree string, l *located) error {
	in := st.words().worktree
	p := filepath.Join(worktree, filepath.FromSlash(l.path))
	disk, err := os.ReadFile(p)
	mode := fs.FileMode(0o644)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		disk = nil
	case err != nil:
		return fmt.Errorf("read %s in %s %s to restore block %d: %w", l.path, in, worktree, l.block.ID, err)
	default:
		if info, err := os.Stat(p); err == nil {
			mode = info.Mode().Perm()
		}
	}
	out, changed := restored(l.start, disk, l.block.Block)
	if !changed {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return fmt.Errorf("create the folder of %s in %s %s to restore block %d: %w", l.path, in, worktree, l.block.ID, err)
	}
	if err := atomicfile.WriteFile(p, out, mode); err != nil {
		return fmt.Errorf("write %s in %s %s to restore block %d: %w", l.path, in, worktree, l.block.ID, err)
	}
	return nil
}

// restored answers disk with block b of start, the file as Start left it,
// written back at its place: the project's lines, or the template's for a
// template-dropped block, in place of the disk's lines there when Start's
// text holds lines of the block, inserted otherwise. It keeps the disk's
// line endings and final newline, and reports false, with disk, when the
// disk holds those lines there already.
func restored(start *Provenance, disk []byte, b Block) ([]byte, bool) {
	lines := b.Project
	if b.Kind == ClassTemplateDropped {
		lines = b.Template
	}
	dl := splitLines(disk)
	put := make([]string, len(lines))
	crlf := len(dl) > 0 && strings.HasSuffix(dl[0], "\r")
	for i, l := range lines {
		if crlf {
			l += "\r"
		}
		put[i] = l
	}
	lo, hi := startRegion(start, b)
	dlo, dhi := diskRegion(linePairs(splitLines(start.Text), dl), len(dl), lo, hi)
	if slices.Equal(dl[dlo:dhi], put) {
		return disk, false
	}
	end := dhi
	if lo == hi {
		end = dlo
	}
	out := slices.Concat(dl[:dlo], put, dl[end:])
	if len(out) == 0 {
		return []byte{}, true
	}
	text := strings.Join(out, "\n")
	if len(disk) == 0 || disk[len(disk)-1] == '\n' {
		text += "\n"
	}
	return []byte(text), true
}

// settle classes settled each of disk's lines in the place of a block of
// start, the file as Start left it, whose decision settles it: each line
// on disk there, and each dropped line placed there whose text is the
// block's template's or project's.
func settle(start, disk *Provenance, blocks []StartBlock) {
	if start == nil {
		return
	}
	var pairs [][2]int
	nDisk := len(splitLines(disk.Text))
	for _, b := range blocks {
		if !settles(b.Decision) {
			continue
		}
		if pairs == nil {
			pairs = linePairs(splitLines(start.Text), splitLines(disk.Text))
		}
		lo, hi := startRegion(start, b.Block)
		dlo, dhi := diskRegion(pairs, nDisk, lo, hi)
		before := 0 // disk lines before the line looked at
		for i := range disk.Lines {
			l := &disk.Lines[i]
			if l.Number > 0 {
				before = l.Number
				if l.Number > dlo && l.Number <= dhi {
					l.Class = ClassSettled
				}
				continue
			}
			if before >= dlo && before <= dhi && (slices.Contains(b.Template, l.Text) || slices.Contains(b.Project, l.Text)) {
				l.Class = ClassSettled
			}
		}
	}
}

// startRegion answers the lines of start's text, [lo, hi) from 0, that block
// b covers: from the first to the last line of it start's text holds, or,
// for a block start's text holds no line of, none, after line After.
func startRegion(start *Provenance, b Block) (int, int) {
	lo, hi := b.After, b.After
	found := false
	for _, l := range start.Lines {
		if l.Block != b.ID || l.Number == 0 {
			continue
		}
		if !found {
			lo, found = l.Number-1, true
		}
		hi = l.Number
	}
	return lo, hi
}

// linePairs pairs the lines of start's text with the disk's lines equal to
// them, but for a CRLF line ending, by a longest common subsequence: the
// index pairs in order.
func linePairs(start, disk []string) [][2]int {
	ids := map[string]int{}
	keys := func(lines []string) []int {
		out := make([]int, len(lines))
		for i, l := range lines {
			k, ok := ids[trimCR(l)]
			if !ok {
				k = len(ids)
				ids[trimCR(l)] = k
			}
			out[i] = k
		}
		return out
	}
	return commonLines(keys(start), keys(disk))
}

// diskRegion maps the lines [lo, hi) of start's text onto the disk's nDisk
// lines through pairs: the disk lines after the one paired with the nearest
// start line before lo, and before the one paired with the nearest start
// line from hi on, the file's ends where there is none.
func diskRegion(pairs [][2]int, nDisk, lo, hi int) (int, int) {
	dlo, dhi := 0, nDisk
	for _, pr := range pairs {
		if pr[0] < lo {
			dlo = pr[1] + 1
			continue
		}
		if pr[0] >= hi {
			dhi = pr[1]
			break
		}
	}
	return dlo, dhi
}
