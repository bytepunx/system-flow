package upgrade

import (
	"fmt"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/lock"
)

// StartBlock is a block of a file as Start left the file, with its decision
// and its conversation.
type StartBlock struct {
	Block
	Hash         string    `json:"hash"`     // BlockHash of the block
	Decision     string    `json:"decision"` // DecisionOpen when none is recorded
	Note         string    `json:"note,omitempty"`
	By           string    `json:"by,omitempty"`
	At           string    `json:"at,omitempty"`
	Conversation []Message `json:"conversation"` // what was said about the block, oldest first
}

// FileBlocks is one file of a session: its status, its blocks as Start left
// it with their decisions, the recorded decisions that match none of those
// blocks, and its lines as the worktree holds it now.
type FileBlocks struct {
	FileStatus
	Blocks []StartBlock `json:"blocks"` // as Start left the file, numbered from 1; the numbers never change in a session
	Stale  []Decision   `json:"stale"`  // decisions whose block no longer matches, applied to no block
	Lines  []Line       `json:"lines"`  // the worktree's file now, classed
}

// BlockHash is the sha256 hex of a block's base, template, and project
// lines, by which a decision is tied to the block it was made on.
func BlockHash(b Block) string {
	var sb strings.Builder
	for _, side := range [][]string{b.Base, b.Template, b.Project} {
		fmt.Fprintf(&sb, "%d\n", len(side))
		for _, l := range side {
			sb.WriteString(l)
			sb.WriteByte('\n')
		}
	}
	return lock.Hash([]byte(sb.String()))
}

// startProvenance classes the file as Start left it, the new template's
// text, or no text for a file the template removes, against the sides Start
// kept, and answers nil when Start kept no copy at all.
func startProvenance(sd sides) *Provenance {
	if sd.none() {
		return nil
	}
	return Classify(sd.base, sd.hasBase, sd.template, sd.project, sd.template)
}

// startBlocks answers the blocks of start, f as Start left it, with their
// decisions from s and their conversations from the main checkout at root,
// and the decisions on f whose block number start lacks or whose block's
// hash is not theirs. Since start is classed from the kept copies alone, a
// block's number never changes during a session, however the worktree's
// file is rewritten.
func startBlocks(root string, s *Session, f File, start *Provenance) ([]StartBlock, []Decision, error) {
	blocks := []StartBlock{}
	matched := map[int]bool{}
	if start != nil {
		for _, b := range start.Blocks {
			talk, err := Conversation(root, f.Path, b.ID)
			if err != nil {
				return nil, nil, err
			}
			sb := StartBlock{Block: b, Hash: BlockHash(b), Decision: DecisionOpen, Conversation: talk}
			if d := s.Decision(f.Path, b.ID); d != nil && d.Hash == sb.Hash {
				sb.Decision, sb.Note, sb.By, sb.At = d.Decision, d.Note, d.By, d.At
				matched[b.ID] = true
			}
			blocks = append(blocks, sb)
		}
	}
	stale := []Decision{}
	for _, d := range s.Decisions {
		if d.Path == f.Path && !matched[d.Block] {
			stale = append(stale, d)
		}
	}
	return blocks, stale, nil
}

// blockCounts counts blocks per decision, open and merged always present,
// restored and approved only when a block has that decision.
func blockCounts(blocks []StartBlock) map[string]int {
	n := map[string]int{DecisionOpen: 0, DecisionMerged: 0}
	for _, b := range blocks {
		n[b.Decision]++
	}
	return n
}

// StartBlocks reads the file at path of the session open in the main
// checkout at root: its status, its blocks as Start left it, each with its
// decision and note (open when none is recorded), the decisions that no
// longer match a block, and its lines on disk in the worktree, classed. Like
// StatusOf, it first sends back to pending each approved file changed on
// disk. It refuses a path the session does not hold, and answers
// ErrNoSession when no session is open.
func StartBlocks(root, path string) (*FileBlocks, error) {
	s, err := Update(root, refresh)
	if err != nil {
		return nil, err
	}
	clean, err := sessionPath(s, path, "show")
	if err != nil {
		return nil, err
	}
	return inspect(root, s, *s.File(clean))
}

// Resolve records the decision on block n of the file at path, as Start left
// the file, in the session open in the main checkout at root (ADR-0398 §4,
// §5): merged, with the note saying how it was settled, or with open kept
// open, with the note saying why it was left to the operator; by and now are
// who decided and when. Resolving a block again replaces its decision. It
// refuses an empty note, a path the session does not hold, and a block
// number the file does not have, writing nothing, and answers the decision
// recorded, or ErrNoSession when no session is open.
func Resolve(root, path string, n int, note string, open bool, by string, now time.Time) (*Decision, error) {
	note = strings.TrimSpace(note)
	if note == "" {
		return nil, fmt.Errorf("resolve block %d of %s in the template upgrade: the note is empty; say with --note how the block was settled, or, with --open, why it is left to the operator", n, path)
	}
	decision := DecisionMerged
	if open {
		decision = DecisionOpen
	}
	return decide(root, path, n, "resolve", func(_ *Session, l *located) (Decision, error) {
		return l.decision(decision, note, by, now), nil
	})
}
