package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/bytepunx/system-flow/flai/internal/verifyrecord"
)

// newCommits is what a story's branch gained since a suite's entry in its
// last report was recorded: the paths its new commits changed, and which of
// them select each tier (ADR-0415).
type newCommits struct {
	// since is the entry's commit, which the head descends from.
	since string
	// changed are the paths changed between since and the head, a deletion and
	// both names of a rename among them, and selects those of them each tier's
	// paths match, by the tier's name; a tier none matches is not in it.
	changed []string
	selects map[string][]string
}

// newCommitsSince is what the branch gained since the entry rec, and true
// when a run may judge rec's suite by it: the entry is at another commit,
// which the head descends from, with the same main branch at the same base
// commit, neither the entry's run nor this one had anything uncommitted, the
// project's tiers are declared as they were, and git can list the paths
// between the two commits. It is never so with Fresh or AsAcceptance, or in a
// state whose entry runs something, such as a lane (ADR-0415 §1, §6). A tier
// is matched by its paths alone, so one whose placeholders come to nothing for
// the new paths is selected too, and one with no paths is by any path.
func (v *storyRun) newCommitsSince(rec verifyrecord.Suite) (*newCommits, bool) {
	if v.opts.Fresh || v.opts.AsAcceptance || v.stateRuns || !v.clean || !rec.Clean {
		return nil, false
	}
	if rec.Commit == "" || rec.Commit == v.commit || rec.Base != v.base || v.baseCommit == "" || rec.BaseCommit != v.baseCommit {
		return nil, false
	}
	if rec.Declared == "" || rec.Declared != declared(v.opts.Tiers) {
		return nil, false
	}
	// git exits with an error both when the head does not descend from the
	// commit and when it cannot tell
	if _, err := v.opts.Git.Run(v.worktree, "git", "merge-base", "--is-ancestor", rec.Commit, v.commit); err != nil {
		return nil, false
	}
	changed, err := BetweenPaths(v.opts.Git, v.worktree, rec.Commit, v.commit)
	if err != nil {
		return nil, false
	}
	n := &newCommits{since: rec.Commit, changed: changed, selects: map[string][]string{}}
	for _, t := range v.opts.Tiers {
		matched := changed
		if len(t.Paths) > 0 {
			matched = matching(t.Paths, changed)
		}
		if len(matched) > 0 {
			n.selects[t.Name] = matched
		}
	}
	return n, true
}

// selectedNote says why a tier that n's paths select ran: again, for the
// first time when again is false, or, when cover names the tier that covers it
// and was reused, by itself.
func (n *newCommits) selectedNote(tier, cover string, again bool) string {
	paths := n.selects[tier]
	why := fmt.Sprintf("%s the branch's new commits since %s changed %s it", plural(len(paths), "path"), shortHash(n.since), selectVerb(len(paths)))
	if cover != "" {
		return fmt.Sprintf("run by itself: %s and not %s, which covers it: %s", why, cover, few(paths, 3))
	}
	if !again {
		return fmt.Sprintf("run: %s: %s", why, few(paths, 3))
	}
	return fmt.Sprintf("run again: %s: %s", why, few(paths, 3))
}

// reusedNote says why the tiers reused by the entry at n.since were.
func (n *newCommits) reusedNote() string {
	if len(n.changed) == 0 {
		return fmt.Sprintf("reused from %s: the branch's new commits since changed no path", shortHash(n.since))
	}
	return fmt.Sprintf("reused from %s: the %s the branch's new commits since changed %s none of the tiers reused",
		shortHash(n.since), plural(len(n.changed), "path"), selectVerb(len(n.changed)))
}

// declared hashes the project's tiers as declared, without the commands a
// selection fills, so that a suite's entry can be compared tier by tier when
// the branch gained a file a placeholder holds (ADR-0415 §5); "" when they
// cannot be hashed, which nothing reuses.
func declared(tiers []Tier) string {
	data, err := json.Marshal(tiers)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
