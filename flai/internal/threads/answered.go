package threads

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A thread a story's agent opened is answered once its newest entry is
// someone else's answer, the operator's confirmation of a recommendation, or a
// decision of the delegate's, which counts as theirs (ADR-0433 §5),
// and the agent has written nothing since (S-1062). Its agent resolves it once
// the answer is carried out; the story's move to review resolves those it did
// not, all or none. The move resolves with them each send back's thread of
// flai's on the story that does not await the operator, and the thread at
// the limit of its agent's automatic restarts (ADR-0410 §2), which
// sendback.AtReview lists beside them as an Answer that is SentBack, or
// Restarted.

// Answer is a thread Answered lists, with the entry that answers it, or a
// send back's thread that the story's move back to review resolves.
type Answer struct {
	Thread *Thread
	// Entry is the answer: a plain entry by someone other than the opener, a
	// confirmation of a recommendation, or a decision of the delegate's; for a SentBack one, flai's newest
	// entry on it, the send back's.
	Entry Entry
	// Recommendation is the recommendation Entry confirms, nil when Entry is a
	// plain answer or a decision that confirms none.
	Recommendation *Entry
	// SentBack marks a send back's thread of flai's, which asked the story's
	// agent for a fix and is settled by the agent's move of the story back to
	// review with it (ADR-0410 §2), rather than answered.
	SentBack bool
	// Head is, for a SentBack one that asked for a new commit, the commit the
	// story's branch is at, other than the one that failed; empty otherwise.
	Head string
	// Restarted marks the thread flai serve opened to the operator when the
	// story's agent ended past the limit of its automatic restarts, which the
	// story's move to review settles, as it shows that an agent went on
	// (ADR-0410 §2); Entry is flai serve's newest entry on it.
	Restarted bool
}

// Describe says in one line which entry answered the thread, or, for a
// SentBack one, when flai sent the story back on it.
func (a Answer) Describe() string {
	if a.Restarted {
		return fmt.Sprintf("opened by %s at %s on its agent's limit of automatic restarts", a.Entry.Author, a.Entry.At)
	}
	if a.SentBack {
		return fmt.Sprintf("sent back by %s at %s", a.Entry.Author, a.Entry.At)
	}
	if a.Entry.Decision != nil {
		said := fmt.Sprintf("decided by %s for the operator at %s", a.Entry.Author, a.Entry.At)
		if a.Recommendation != nil {
			said += fmt.Sprintf(", which confirms the recommendation by %s at %s", a.Recommendation.Author, a.Recommendation.At)
		}
		return said
	}
	if a.Recommendation == nil {
		return fmt.Sprintf("answered by %s at %s", a.Entry.Author, a.Entry.At)
	}
	return fmt.Sprintf("answered by %s's confirmation at %s of the recommendation by %s at %s", a.Entry.Author, a.Entry.At, a.Recommendation.Author, a.Recommendation.At)
}

// Answered returns the threads not resolved on story or one of its tasks
// (StoryOf, so its narrative and the story field count) that one of agents
// opened and that are answered, in thread ID order.
func Answered(r *workitem.Repo, story string, agents []string) ([]Answer, error) {
	if strings.TrimSpace(story) == "" || len(agents) == 0 {
		return nil, nil
	}
	all, err := List(r)
	if err != nil {
		return nil, err
	}
	story = workitem.CanonicalID(story)
	var out []Answer
	for _, th := range all {
		if !th.Open() || !slices.Contains(agents, th.Opener()) || workitem.CanonicalID(StoryOf(r, th)) != story {
			continue
		}
		if a, ok := answerOf(r, th, story); ok {
			out = append(out, a)
		}
	}
	return out, nil
}

// answerOf is the thread's answer when it is answered: walking back from the
// newest entry, past flai's own notices, the first entry is a plain answer by
// someone other than the opener, a confirmation by the operator or by flai
// serve's timeout, or a decision of the delegate's. An entry of the opener's
// first, a recommendation, a pending recommendation, or a confirmation by
// anyone else is no answer, and an entry by an author named delegate that is
// no decision is passed over as a notice is. While the act of a decision
// waits for the operator there is none, whoever wrote since (WaitingAct).
func answerOf(r *workitem.Repo, th *Thread, story string) (Answer, bool) {
	es := th.Entries()
	if len(es) < 2 || th.PendingRecommendation() != nil || th.WaitingAct(r) != nil {
		return Answer{}, false
	}
	opener := es[0].Author
	for i := len(es) - 1; i > 0; i-- {
		e := es[i]
		switch {
		case e.Author == opener:
			return Answer{}, false
		case e.Decision != nil:
			a := Answer{Thread: th, Entry: e}
			if e.Decision.Confirms != nil {
				a.Recommendation = recommendationBefore(es, i)
			}
			return a, true
		case e.Confirms():
			if !e.ConfirmsByTimeout() && !OperatorName(r, story, e.Author) {
				return Answer{}, false
			}
			return Answer{Thread: th, Entry: e, Recommendation: recommendationBefore(es, i)}, true
		case FlaiAuthor(e.Author), e.answersNothing(opener):
			continue
		case e.Recommendation:
			return Answer{}, false
		default:
			return Answer{Thread: th, Entry: e}, true
		}
	}
	return Answer{}, false
}

// recommendationBefore is the newest recommendation before es[i], the one a
// confirmation there confirms, or nil.
func recommendationBefore(es []Entry, i int) *Entry {
	for j := i - 1; j > 0; j-- {
		if es[j].Recommendation {
			e := es[j]
			return &e
		}
	}
	return nil
}

// StoryAgents returns the names a story's agent writes under: agent-<ID>,
// and who last moved the story to an active state, unless that is the
// operator, a planner, the orchestrator, or flai.
func StoryAgents(r *workitem.Repo, it *workitem.Item) []string {
	id := workitem.CanonicalID(it.ID)
	out := []string{"agent-" + id}
	if it.ID != id {
		// a story kept under a shorter ID, such as S-004, has its agent named
		// by that ID as flai serve names it
		out = append(out, "agent-"+it.ID)
	}
	flow := r.Flow()
	for i := len(it.Transitions) - 1; i >= 0; i-- {
		tr := it.Transitions[i]
		if flow.Kind(tr.To) != workflow.KindActive {
			continue
		}
		by := strings.TrimSpace(tr.By)
		if by != "" && !slices.Contains(out, by) && !OperatorName(r, id, by) &&
			!workitem.IsPlanner("", by) && !workitem.IsOrchestrator(by) && !FlaiAuthor(by) {
			out = append(out, by)
		}
		break
	}
	return out
}

// keptFile is a thread file's content before ResolveAnswered resolved it.
type keptFile struct {
	id, path string
	data     []byte
}

// settled is the reason a's thread is resolved with, before the cause: its
// answer carried out; for a SentBack one, its story moved back to review
// with the fix, at its Head when it has one; and for a Restarted one, an
// agent of its story gone on to move it to review (ADR-0410 §2).
func (a Answer) settled(r *workitem.Repo) string {
	if !a.SentBack && !a.Restarted {
		return a.Describe() + " and carried out"
	}
	story := workitem.CanonicalID(StoryOf(r, a.Thread))
	if a.Restarted {
		return fmt.Sprintf("%s, and an agent of %s went on and moved %s to review", a.Describe(), story, story)
	}
	if a.Head != "" {
		return fmt.Sprintf("%s, and %s's agent moved %s back to review with the fix at %s, a new commit", a.Describe(), story, story, shortCommit(a.Head))
	}
	return fmt.Sprintf("%s, and %s's agent moved %s back to review with the fix", a.Describe(), story, story)
}

// shortCommit is the first twelve characters of a commit's name.
func shortCommit(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// ResolveAnswered resolves every thread of list, each with the reason its
// answer's Describe, what settled it, and cause give, or none: when one
// fails, it writes back those it resolved and names the thread. It mirrors
// the narratives of their stories once after, and returns the resolved threads' IDs and an undo that
// restores every one of them. A failed mirror leaves the threads resolved.
func ResolveAnswered(r *workitem.Repo, list []Answer, author, cause string, now time.Time) ([]string, func() error, error) {
	cause = strings.Join(strings.Fields(cause), " ")
	resolved := []string{}
	var was []keptFile
	stories := map[string]bool{}
	for _, a := range list {
		th := a.Thread
		data, err := os.ReadFile(th.Path)
		if err == nil {
			reason := a.settled(r)
			if cause != "" {
				reason += "; " + cause
			}
			_, err = Resolve(r, th.ID, author, reason, now)
		}
		if err != nil {
			if rerr := restore(was); rerr != nil {
				return nil, nil, fmt.Errorf("resolve %s, %s: %w; and the threads resolved before it could not all be written back: %w", th.ID, a.Describe(), err, rerr)
			}
			return nil, nil, fmt.Errorf("resolve %s, %s: %w; no thread was resolved: resolve it with flai thread resolve %s, or reply on it, and try again", th.ID, a.Describe(), err, th.ID)
		}
		was = append(was, keptFile{id: th.ID, path: th.Path, data: data})
		resolved = append(resolved, th.ID)
		if s := StoryOf(r, th); s != "" {
			stories[workitem.CanonicalID(s)] = true
		}
	}
	ss := make([]string, 0, len(stories))
	for s := range stories {
		ss = append(ss, s)
	}
	sort.Strings(ss)
	mirror := func() error {
		var errs []error
		for _, s := range ss {
			if err := MirrorNarrative(r, s); err != nil {
				errs = append(errs, fmt.Errorf("mirror the threads into the narrative of %s: %w", s, err))
			}
		}
		return errors.Join(errs...)
	}
	undo := func() error {
		if err := restore(was); err != nil {
			return err
		}
		return mirror()
	}
	return resolved, undo, mirror()
}

// restore writes back each kept thread file, naming those it could not.
func restore(was []keptFile) error {
	var errs []error
	for _, k := range was {
		if err := atomicfile.WriteFile(k.path, k.data, 0o644); err != nil {
			errs = append(errs, fmt.Errorf("write back %s as it was before its resolve: %w; see it with flai thread show %s and reply on it to open it again", k.id, err, k.id))
		}
	}
	return errors.Join(errs...)
}
