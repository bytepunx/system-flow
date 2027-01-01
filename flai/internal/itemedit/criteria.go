package itemedit

import (
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Criterion is one checkbox of a body's acceptance criteria.
type Criterion struct {
	N      int    `json:"n"`    // 1-based, in the order the boxes appear
	Text   string `json:"text"` // the words after the box
	Ticked bool   `json:"ticked"`
	// Waived is the operator's approval that the story goes to review and is
	// accepted with it unticked (S-0969, ADR-0379, ADR-0406); one ticked since
	// keeps it (S-1074), so ask Ticked, not Waived, whether it is met.
	Waived *workitem.Waiver `json:"waived,omitempty"`
	// Evidence is what showed it met (S-1064, ADR-0404); only on a ticked
	// one, and none on one the operator ticked without it.
	Evidence *workitem.Evidence `json:"evidence,omitempty"`
}

// Criteria lists a body's acceptance criteria, numbered from 1; none is an
// empty list. It knows the body alone, so it gives no waiver or evidence:
// CriteriaOf does.
func Criteria(body string) []Criterion {
	return CriteriaOf(body, nil, nil)
}

// CriteriaOf is Criteria with each criterion's waiver, of waivers, ticked or
// not, and each ticked criterion's evidence, of evidence.
func CriteriaOf(body string, waivers []workitem.Waiver, evidence []workitem.Evidence) []Criterion {
	out := []Criterion{}
	for _, b := range workitem.Boxes(body) {
		c := Criterion{N: b.N, Text: b.Text, Ticked: b.Ticked, Waived: workitem.WaiverOf(waivers, b.Text)}
		if c.Ticked {
			c.Evidence = workitem.EvidenceOf(evidence, c.Text)
		}
		out = append(out, c)
	}
	return out
}

// Tick returns body with the acceptance criteria numbered in tick ticked and
// those in untick unticked, and every other byte as it was. A box already
// ticked as [X] and ticked again keeps its capital.
func Tick(body string, tick, untick []int) (string, error) {
	ms := workitem.Boxes(body)
	if len(ms) == 0 {
		return "", invalid("there are no acceptance criteria with a checkbox to tick: write them under ## Acceptance criteria as lines \"- [ ] what is true when it is done\"")
	}
	if len(tick) == 0 && len(untick) == 0 {
		return "", invalid("name the acceptance criteria to tick or untick by their numbers, which flai criteria list shows")
	}
	set := map[int]bool{}
	for _, l := range []struct {
		ns []int
		to bool
	}{{tick, true}, {untick, false}} {
		for _, n := range l.ns {
			if n < 1 || n > len(ms) {
				return "", invalid("there is no acceptance criterion %d: there are %d, numbered 1 to %d as flai criteria list shows them", n, len(ms), len(ms))
			}
			if to, ok := set[n]; ok && to != l.to {
				return "", invalid("acceptance criterion %d is both to tick and to untick: name it once", n)
			}
			set[n] = l.to
		}
	}
	b := []byte(body)
	for _, m := range ms {
		to, ok := set[m.N]
		switch {
		case !ok || to == m.Ticked:
		case to:
			b[m.At] = 'x'
		default:
			b[m.At] = ' '
		}
	}
	return string(b), nil
}

// WaiversEdit waives acceptance criteria of a story, or ends their waivers,
// by the numbers flai criteria list shows (S-0969, ADR-0379). Who may is the
// caller's to judge: only the operator waives.
type WaiversEdit struct {
	Waive  []int
	Reason string // why, one line, for each in Waive
	// Thread is the thread the waivers were decided on, empty for none.
	Thread string
	// Unwaive ends waivers; a criterion with none stays as it is.
	Unwaive []int
}

// applyWaivers makes the edit on the item and reports whether it changed the
// item's waivers. Waiving a waived criterion again for another reason or on
// another thread replaces its waiver; a write drops the waivers whose words no criterion
// has any more.
func applyWaivers(it *workitem.Item, e WaiversEdit, by, at string) (bool, error) {
	if !workitem.Carries(it.Type, "waivers") {
		return false, invalid("%s is %s %s; only a story's acceptance criteria are waived, since only a story's hold its review and its acceptance", it.ID, article(it.Type), it.Type)
	}
	boxes := workitem.Boxes(it.Body)
	if len(boxes) == 0 {
		return false, invalid("%s has no acceptance criteria with a checkbox to waive", it.ID)
	}
	if len(e.Waive) == 0 && len(e.Unwaive) == 0 {
		return false, invalid("name the acceptance criteria to waive or unwaive by their numbers, which flai criteria list shows")
	}
	reason := strings.TrimSpace(e.Reason)
	if len(e.Waive) > 0 {
		switch {
		case reason == "":
			return false, invalid("a waiver needs a reason: say why %s may go to review and be accepted with the criterion unticked", it.ID)
		case strings.ContainsAny(reason, "\r\n"):
			return false, invalid("a waiver's reason is one line")
		case e.Thread != "" && !workitem.IsThreadID(e.Thread):
			return false, invalid("a waiver names the thread it was decided on by its ID, such as TH-0001, and %q is none", e.Thread)
		}
	}
	for _, n := range slices.Concat(e.Waive, e.Unwaive) {
		if n < 1 || n > len(boxes) {
			return false, invalid("there is no acceptance criterion %d: there are %d, numbered 1 to %d as flai criteria list shows them", n, len(boxes), len(boxes))
		}
	}
	next := slices.Clone(it.Waivers)
	drop := func(words string) {
		next = slices.DeleteFunc(next, func(w workitem.Waiver) bool { return w.Criterion == words })
	}
	changed := false
	for _, n := range e.Unwaive {
		if slices.Contains(e.Waive, n) {
			return false, invalid("acceptance criterion %d is both to waive and to unwaive: name it once", n)
		}
		if words := boxes[n-1].Text; workitem.WaiverOf(next, words) != nil {
			drop(words)
			changed = true
		}
	}
	for _, n := range e.Waive {
		b := boxes[n-1]
		if b.Ticked {
			return false, invalid("acceptance criterion %d is ticked, so it needs no waiver", n)
		}
		if was := workitem.WaiverOf(next, b.Text); was != nil && was.Reason == reason && was.Thread == e.Thread {
			continue
		}
		drop(b.Text)
		next = append(next, workitem.Waiver{Criterion: b.Text, Reason: reason, By: by, At: at, Thread: e.Thread})
		changed = true
	}
	if !changed {
		return false, nil
	}
	it.Waivers = workitem.LiveWaivers(next, it.Body)
	return true, nil
}

// ApplyEvidence records, on a story whose body already has its ticks, the
// evidence of each criterion entries names by its number (S-1064, ADR-0404),
// filling in its words, by, and at, and replacing an entry the criterion had;
// then it drops the entries whose words no ticked criterion has any more. It
// reports whether the story's evidence changed. A criterion with no box, one
// not ticked, and an entry EvidenceProblems refuses are refused, and the item
// is left as it was. Who must give evidence is the caller's to judge.
func ApplyEvidence(it *workitem.Item, entries map[int]workitem.Evidence, by, at string) (bool, error) {
	if len(entries) > 0 && !workitem.Carries(it.Type, "evidence") {
		return false, invalid("%s is %s %s; only a story's acceptance criteria carry evidence, since only a story goes to review", it.ID, article(it.Type), it.Type)
	}
	boxes := workitem.Boxes(it.Body)
	ns := slices.Sorted(maps.Keys(entries))
	next := slices.Clone(it.Evidence)
	for _, n := range ns {
		if n < 1 || n > len(boxes) {
			return false, invalid("there is no acceptance criterion %d: there are %d, numbered 1 to %d as flai criteria list shows them", n, len(boxes), len(boxes))
		}
		b := boxes[n-1]
		if !b.Ticked {
			return false, invalid("acceptance criterion %d is not ticked, so it takes no evidence: tick it with its evidence", n)
		}
		e := entries[n]
		e.Criterion, e.By, e.At = b.Text, by, at
		e.Files = slices.Clone(e.Files)
		if errs := workitem.EvidenceProblems(fmt.Sprintf("criterion %d's evidence", n), e, it.Formula != ""); len(errs) > 0 {
			return false, invalid("%s", strings.Join(errs, "; "))
		}
		if i := slices.IndexFunc(next, func(was workitem.Evidence) bool { return was.Criterion == b.Text }); i >= 0 {
			next[i] = e
		} else {
			next = append(next, e)
		}
	}
	next = workitem.LiveEvidence(next, it.Body)
	if reflect.DeepEqual(next, it.Evidence) {
		return false, nil
	}
	it.Evidence = next
	return true, nil
}

// TickEvidence makes ready the evidence a tick of story id gives, by
// criterion number, for Change.Evidence, nil when entries has none (S-1064,
// ADR-0404): body is the
// story's body with the tick made, each entry is checked against it as Apply
// will check it, before git is asked anything, and then each commit is
// resolved with ResolveCommit in the story's worktree through r. What is
// wrong is refused naming it, and nothing is written.
func TickEvidence(repo *workitem.Repo, r execx.Runner, id, body string, entries map[int]workitem.Evidence) (*EvidenceEdit, error) {
	if len(entries) == 0 {
		return nil, nil
	}
	it, err := repo.Get(id)
	if err != nil {
		return nil, err
	}
	trial := &workitem.Item{ID: it.ID, Type: it.Type, Formula: it.Formula, Body: body}
	if _, err := ApplyEvidence(trial, entries, "check", time.Now().UTC().Format(workitem.TimeFormat)); err != nil {
		return nil, err
	}
	out := make(map[int]workitem.Evidence, len(entries))
	for _, n := range slices.Sorted(maps.Keys(entries)) {
		e := entries[n]
		e.Files = slices.Clone(e.Files)
		if e.Task == "" {
			if e.Commit, err = ResolveCommit(r, repo, it.ID, e.Commit); err != nil {
				return nil, fmt.Errorf("criterion %d's evidence: %w", n, err)
			}
		}
		out[n] = e
	}
	return &EvidenceEdit{Entries: out}, nil
}

// ResolveCommit is rev as the full hash of the commit it names in story's
// worktree, asked of git there through r (ADR-0404 §2). A rev that git does
// not know as a commit is refused, naming it. Without a runner, without the
// worktree's folder, or without git, rev is kept as given, since there is
// nothing to resolve it in.
func ResolveCommit(r execx.Runner, repo *workitem.Repo, story, rev string) (string, error) {
	rev = strings.TrimSpace(rev)
	if rev == "" || r == nil {
		return rev, nil
	}
	if strings.HasPrefix(rev, "-") {
		return "", invalid("commit %q is not a revision: give a commit on story/%s, such as its hash or HEAD", rev, story)
	}
	wt := repo.WorktreePath(story)
	if !isDir(wt) || !hasGit(r) {
		return rev, nil
	}
	out, err := r.Run(wt, "git", "rev-parse", "--verify", "--quiet", rev+"^{commit}")
	hash := strings.TrimSpace(out)
	if i := strings.IndexByte(hash, '\n'); i >= 0 {
		hash = hash[:i]
	}
	if err != nil || hash == "" {
		return "", invalid("commit %q is not a commit git knows in %s's worktree: give a commit on story/%s, such as its hash or HEAD", rev, story, story)
	}
	return hash, nil
}

func isDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

func hasGit(r execx.Runner) bool {
	_, err := r.LookPath("git")
	return err == nil
}

// EvidencedBy says what showed a criterion met, who ticked it, and when, for
// a person: the commit by its short hash.
func EvidencedBy(e workitem.Evidence) string {
	if e.Task != "" {
		return fmt.Sprintf("evidence by %s at %s: task %s", e.By, e.At, e.Task)
	}
	commit := e.Commit
	if len(commit) >= 40 {
		commit = commit[:12]
	}
	return fmt.Sprintf("evidence by %s at %s: commit %s, files %s, test: %s", e.By, e.At, commit, strings.Join(e.Files, ", "), e.Test)
}

func article(typ string) string {
	if typ == workitem.Epic {
		return "an"
	}
	return "a"
}

// WaivedBy says who waived a criterion, when, and why, for a person, and on
// which thread when the waiver names one.
func WaivedBy(w workitem.Waiver) string {
	said := fmt.Sprintf("waived by %s at %s: %s", w.By, w.At, w.Reason)
	if w.Thread != "" {
		said += " (" + w.Thread + ")"
	}
	return said
}
