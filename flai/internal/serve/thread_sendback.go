package serve

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// sendBackOnReplies sends each story in a state of the waiting kind, review
// or the validating lane, back to its agent on the operator's reply on an
// open thread on it or on one of its tasks, on their overrule of a decision
// there, which opens a resolved thread again (ADR-0433 § 10), or on the
// delegate's decision of one, which answers in their place (§ 5), since it
// began waiting (waitingSince, S-1061): the first such thread, in ID order,
// names the send back. A waiver or an acceptance writes no such reply, nor does
// a resolve, save one that ended the wait for the act of a decision, and a
// story in another state is left as it is. It holds no state of its own: a
// send back the workflow refuses or heldBack holds is tried again at each
// look, even once the story has moved from review into the lane, and once a
// send back has taken the story to in-progress and it waits again, the reply
// is not found again.
func (l *launcher) sendBackOnReplies(repo *workitem.Repo) {
	items, err := repo.List(false)
	if err != nil {
		l.warn("stories not read for the operator's replies on their threads", "err", err.Error())
		return
	}
	flow := repo.Flow()
	for _, it := range items {
		if it.Type != workitem.Story || !isWaiting(flow, it.Status) {
			continue
		}
		replies, err := threads.OperatorReplies(repo, it.ID, waitingSince(flow, it))
		if err != nil {
			l.warn("the operator's replies on the story's threads not read", "story", it.ID, "err", err.Error())
			continue
		}
		if len(replies) > 0 {
			l.sendBackOnReply(repo, it, replies[0])
		}
	}
}

// waitingSince is when it began its current stretch of states of the waiting
// kind in the workflow w, as review and then the validating lane (S-1061):
// the time of the earliest transition in the unbroken run of its newest
// transitions into such states, so that a reply held while it waited in
// review is found again once it is in the lane. It is it.EnteredAt() when it
// has no transitions or its newest one is not into such a state. An accepted
// story has no open thread, and a send back moves it to a state of the
// active kind, which ends the stretch, so a reply that sent it back is not
// found again.
func waitingSince(w workflow.Workflow, it *workitem.Item) time.Time {
	since := it.EnteredAt()
	for i := len(it.Transitions) - 1; i >= 0 && isWaiting(w, it.Transitions[i].To); i-- {
		at, err := time.Parse(workitem.TimeFormat, it.Transitions[i].At)
		if err != nil {
			break
		}
		since = at
	}
	return since
}

// sendBackOnReply moves it to the state the workflow's send back takes it to,
// as storygit.SentBackAuthor, withdraws the story's approval, so that what the
// agent changes lands only once it is approved again (ADR-0394 §4), and commits
// what the move wrote to the main checkout on the main branch (S-0922). sendback.ReplyReason words the reason
// for the reply r, sendback.OverruleReason for the operator's overrule of a
// decision, which quotes their answer and none of flai's own paragraphs, and
// sendback.DecisionReason for a decision of the delegate's, which names no
// operator. A move the workflow refuses, or that heldBack holds, such as that
// of a blocked story, moves nothing: flai says why on r's thread, which stays
// open, unless it has written there since the reply already.
func (l *launcher) sendBackOnReply(repo *workitem.Repo, it *workitem.Item, r threads.OperatorReply) {
	from, back := it.Status, sendback.Target(repo.Flow(), it)
	refusal := heldBack(repo.Flow(), it, back)
	on, whose, reason := "the operator's reply", r.Entry.Author+"'s reply", sendback.ReplyReason(r.Thread, r.Entry.Author, r.Entry.Text)
	if d := r.Entry.Decision; d != nil {
		on, whose, reason = "the delegate's decision", "the delegate's decision", sendback.DecisionReason(r.Thread, d.Verdict)
	} else if o := r.Entry.Overrule; o != nil {
		on, whose, reason = "the operator's overrule", r.Entry.Author+"'s overrule of the delegate's decision", sendback.OverruleReason(r.Thread, r.Entry.Author, o.Answer)
	}
	if refusal == "" {
		writes := sendback.Begin(l.git, repo, it.ID)
		_, err := repo.Transition(it, back, storygit.SentBackAuthor, reason, l.now())
		if err == nil {
			withdrawn := withdrawApproval(Options{Logger: l.logger}, l.entry, repo, it.ID, l.now().UTC())
			l.log("story sent back on "+on, "story", it.ID, "thread", r.Thread, "from", from, "to", back, "approved_by", withdrawn)
			writes.Commit(l.logger, it.Path)
			return
		}
		var refused bool
		if refusal, refused = strings.CutPrefix(err.Error(), "rule: "); !refused {
			l.warn("story not sent back on "+on, "story", it.ID, "thread", r.Thread, "to", back, "err", err.Error())
			return
		}
	}
	if r.FlaiAfter {
		return
	}
	if _, err := threads.Reply(repo, r.Thread, storygit.SentBackAuthor, refusedText(it.ID, from, back, whose, refusal), l.now()); err != nil {
		l.warn("why the story was not sent back not written on its thread", "story", it.ID, "thread", r.Thread, "err", err.Error())
		return
	}
	l.log("story not sent back on "+on, "story", it.ID, "thread", r.Thread, "to", back, "refusal", refusal)
}

// heldBack is why flai's own send back of it to the state back waits: it is
// blocked while the move's transition lists the not-blocked rule. The rule
// warns at its default severity and lets a person's move go, but flai does
// not move a blocked story by itself, whatever severity the workflow gives
// the rule. It is "" when nothing holds the send back.
func heldBack(w workflow.Workflow, it *workitem.Item, back string) string {
	t, ok := w.Find(it.Type, it.Status, back)
	if !ok || !slices.ContainsFunc(w.MoveRules(it.Type, t), func(r workflow.RuleRef) bool { return r.Rule == workflow.RuleNotBlocked }) {
		return ""
	}
	for _, b := range it.Blocked {
		if b.Until == "" {
			return fmt.Sprintf("%s is blocked (%s), and flai sends no blocked story back by itself", it.ID, b.Reason)
		}
	}
	return ""
}

// refusedReplyStart and refusedReplyEnd begin and end what refusedText words,
// for isRefusedText to know it by.
const (
	refusedReplyStart = "flai could not send "
	refusedReplyEnd   = "flai serve sends it back once nothing stops the move, and this thread stays open until then."
)

// isRefusedText reports whether text is an entry refusedText worded, and
// nothing written after it in the same second, which joins its entry.
func isRefusedText(text string) bool {
	return strings.HasPrefix(text, refusedReplyStart) && strings.HasSuffix(text, refusedReplyEnd)
}

// refusedText is what flai writes on the thread of whose, such as "alex's
// reply", "alex's overrule of the delegate's decision", or "the delegate's
// decision", when story's send back on it from the state from to the state to
// was refused or held, for the reason refusal: that flai serve sends the story
// back once nothing stops the move, and that the thread stays open meanwhile.
func refusedText(story, from, to, whose, refusal string) string {
	return fmt.Sprintf("%s%s back from %s to %s on %s here: %s.\n\n%s",
		refusedReplyStart, story, from, to, whose, strings.TrimSuffix(refusal, "."), refusedReplyEnd)
}
