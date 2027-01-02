// Package ask is the guard's hold-and-ask of ADR-0130, which ADR-0086,
// ADR-0097, ADR-0124, ADR-0215, and ADR-0420 describe for permission_prompt:
// it holds a write to a protected path, asks the story's owner or the
// project's owner on a thread on the story, and answers allow or deny within
// the caller's bound. The delegate's decision there answers in the owners'
// place (ADR-0433 §5), until the operator overrules it there (§ 10).
// Any harness's permission handling, or the guard's own hold, calls it.
package ask

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Request is a write held for an answer.
type Request struct {
	// Story is the in-progress story whose worktree the write is in, and
	// Owner its owner.
	Story string
	Owner string
	// Agent is who asks: its own entries on the thread are never an answer.
	Agent string
	// Tool is the harness's name for the tool that writes, and Path the path
	// it writes, relative to the story's worktree.
	Tool string
	Path string
	// Why says why a person must answer, as the harness has it.
	Why string
	// Change shows what the write would change, under the question.
	Change string
}

// Text is the thread's first entry for r when the project's owner is
// projectOwner: who asks, why a person must answer, who may and how, and the
// change itself.
func (r Request) Text(projectOwner string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s asks to %s `%s` in %s's worktree. %s\n\n", r.Agent, r.Tool, r.Path, r.Story, r.Why)
	if who := answeredBy(r.Owner, projectOwner); who != "" {
		fmt.Fprintf(&b, "Reply `allow`, as %s, to let it write. Any other reply refuses it, and your words go back to the agent as the reason; a reply by anyone else is not an answer.\n\n", who)
	} else {
		b.WriteString("Reply `allow` to let it write. Any other reply refuses it, and your words go back to the agent as the reason.\n\n")
	}
	b.WriteString("A recommendation on this thread begins with `allow` or `refuse`, and your confirmation of it answers the same way.\n\n")
	b.WriteString(r.Change)
	return b.String()
}

// answeredBy names who may answer, as the request says it: the story's owner,
// and the project's owner too when the two differ; empty when neither is named.
func answeredBy(owner, projectOwner string) string {
	switch {
	case owner != "" && projectOwner != "" && owner != projectOwner:
		return fmt.Sprintf("%s, the story's owner, or %s, the project's owner", owner, projectOwner)
	case owner != "":
		return owner + ", the story's owner"
	case projectOwner != "":
		return projectOwner + ", the project's owner"
	}
	return ""
}

// Answerers are who may answer a request: the story's owner and the
// project's owner, those named, each once (I-0081). None means anyone.
func Answerers(owner, projectOwner string) []string {
	var who []string
	for _, name := range []string{owner, projectOwner} {
		if name != "" && !slices.Contains(who, name) {
			who = append(who, name)
		}
	}
	return who
}

// Asker holds requests on the threads of one repository.
type Asker struct {
	Repo *workitem.Repo
	// Now stamps the thread's entries; nil is time.Now.
	Now func() time.Time
	// Poll is how often a held request reads its thread; zero is a second.
	Poll time.Duration
	// Closing, when it closes, ends every wait as the bound does; nil never
	// does.
	Closing <-chan struct{}
	// Logger records a thread it could not resolve; nil logs nothing.
	Logger *slog.Logger
}

// Hold asks on a thread on the story for an answer from the story's owner or
// the project's owner (ADR-0097; anyone but the agent when neither is named)
// and resolves the thread with what was decided; it answers whether the
// write is allowed and, when not, why. The agent's own entry and another
// agent's are not answers. An owner's confirmation of a recommendation is the
// answer the recommendation's first word gives (ADR-0420). A decision of the
// delegate's that allows or denies the write answers as an owner does, and the
// first answer wins (ADR-0433 §5), save that the operator's overrule of a
// decision wins over what was written before it (§ 10): it opens the thread
// again, and the same write made again is let through or refused as it says, or
// as the operator's newest reply after it does, where that allows or refuses. It
// asks on the open thread in which the agent asked the same request before, and
// opens one only when there is none, so an answer given after an earlier call
// stopped waiting is taken (ADR-0124).
// Unanswered within bound, or when ctx or Closing ends the wait, it refuses
// the write and leaves the thread open; a bound of zero or less takes an
// answer already given and otherwise refuses at once (ADR-0215).
func (a Asker) Hold(ctx context.Context, req Request, bound time.Duration) (allowed bool, reason string) {
	text := req.Text(a.Repo.Manifest.Owner)
	th, asked, err := a.askedBefore(req.Story, req.Agent, text)
	if err != nil {
		return false, fmt.Sprintf("could not read %s's threads for an earlier ask of this write: %v", req.Story, err)
	}
	if th == nil {
		th, err = threads.New(a.Repo, threads.NewOptions{
			Title:  fmt.Sprintf("Allow %s %s?", req.Tool, req.Path),
			On:     req.Story,
			Author: req.Agent,
			Text:   text,
			Now:    a.now(),
		})
		if err != nil {
			return false, fmt.Sprintf("could not ask the operator on a thread: %v", err)
		}
		_ = a.mirror(th)
		// Only entries after the opening one can answer: the content shown may
		// itself hold lines that read as entries.
		asked = len(th.Entries())
	}
	got := a.await(ctx, th.ID, asked, req.Agent, Answerers(req.Owner, a.Repo.Manifest.Owner), bound)
	if got.answer == nil {
		held := heldFor(bound)
		if got.unclear != "" {
			held = fmt.Sprintf("%s's confirmation is no answer, since it confirms no recommendation on the thread that begins with allow or refuse, and a plain `allow` there is what lets the write through; %s", got.unclear, held)
		}
		return false, fmt.Sprintf("No answer on %s yet, so %s was not written: %s. The thread stays open, and an answer given on it is taken when you make the same write again. Go on with work that does not need this write. When nothing else is left, write your narrative's Current state and Next steps naming %s, and end: flai serve starts you again when it is answered.", th.ID, req.Path, held, th.ID)
	}
	if got.answer.allows {
		a.settle(th.ID, req.Agent, fmt.Sprintf("allowed by %s: %s may %s %s", got.answer.by, req.Agent, req.Tool, req.Path))
		return true, ""
	}
	a.settle(th.ID, req.Agent, fmt.Sprintf("refused by %s: %s was not written", got.answer.by, req.Path))
	who := "the operator"
	if got.answer.delegated {
		who = theDelegate
	}
	return false, who + " refused: " + got.answer.words
}

// theDelegate is how the agent and the thread are told that the delegate
// answered.
const theDelegate = "the delegate"

// answer is an owner's decision on a request, or the delegate's.
type answer struct {
	allows bool
	// by is who gave it, and whose recommendation an owner confirmed when they
	// gave it so.
	by string
	// delegated is true when the delegate gave it.
	delegated bool
	// words are the owner's, those of the recommendation they confirmed, or the
	// reason of the delegate's decision.
	words string
}

// reading is what a look at a request's thread finds.
type reading struct {
	// answer is the owner's or the delegate's; nil when there is none yet.
	answer *answer
	// unclear is the owner who confirmed a recommendation that is not found or
	// says neither allow nor refuse, while there is no answer.
	unclear string
	// stranded is true when the newest entry is a confirmation that is no
	// answer: it marked the thread answered, so the thread no longer awaits
	// the owner.
	stranded bool
}

// heldFor says how long a write is held for an answer, as the refusal does.
func heldFor(bound time.Duration) string {
	if bound <= 0 {
		return "a write is refused at once here, not held for one"
	}
	return "a write is held at most " + Spoken(bound) + " for one"
}

// smallNumbers are the counts Spoken writes as words.
var smallNumbers = []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}

// Spoken is a bound as a refusal or a tool's description says it, such as
// four minutes or 45 seconds; one of no whole seconds as Go prints it.
func Spoken(bound time.Duration) string {
	var n int64
	var unit string
	switch {
	case bound >= time.Minute && bound%time.Minute == 0:
		n, unit = int64(bound/time.Minute), "minute"
	case bound >= time.Second && bound%time.Second == 0:
		n, unit = int64(bound/time.Second), "second"
	default:
		return bound.String()
	}
	count := strconv.FormatInt(n, 10)
	if n < int64(len(smallNumbers)) {
		count = smallNumbers[n]
	}
	if n != 1 {
		unit += "s"
	}
	return count + " " + unit
}

func (a Asker) now() time.Time {
	if a.Now == nil {
		return time.Now()
	}
	return a.Now()
}

// mirror copies the thread into its story's narrative.
func (a Asker) mirror(th *threads.Thread) error {
	if story := threads.StoryOf(a.Repo, th); story != "" {
		return threads.MirrorNarrative(a.Repo, story)
	}
	return nil
}

// askedBefore is the open thread on the story whose opening entries are the
// agent's request text, and how many entries that text reads as; nil when the
// agent has not asked it.
func (a Asker) askedBefore(story, agent, text string) (*threads.Thread, int, error) {
	all, err := threads.For(a.Repo, story)
	if err != nil {
		return nil, 0, err
	}
	for _, th := range all {
		if !th.Open() {
			continue
		}
		// the text as threads.New keeps it, then as it was kept before
		// EscapeHeadings, on a thread opened then
		for _, kept := range []string{threads.EscapeHeadings(strings.TrimSpace(text)), text} {
			opening := openingEntries(th.Created, agent, kept)
			if entries := th.Entries(); len(entries) >= len(opening) && sameEntries(entries[:len(opening)], opening) {
				return th, len(opening), nil
			}
		}
	}
	return nil, 0, nil
}

// openingEntries are the entries a thread that author opened at created with
// text, as the thread's file keeps it, reads as: one, unless the content shown
// holds lines that read as entries, on a thread of before EscapeHeadings.
func openingEntries(created, author, text string) []threads.Entry {
	body := fmt.Sprintf("### %s %s\n%s\n", created, author, strings.TrimSpace(text))
	return (&threads.Thread{Body: body}).Entries()
}

func sameEntries(x, y []threads.Entry) bool {
	return slices.EqualFunc(x, y, func(p, q threads.Entry) bool {
		return p.At == q.At && p.Author == q.Author && p.Text == q.Text && p.Recommendation == q.Recommendation
	})
}

// await reads the thread, at once and then every Poll, until answerOn finds
// an answer on it, ctx or Closing ends, or bound passes; with a bound of zero
// or less it reads it once. It answers the last reading. A thread it finds
// stranded it asks the owner on again, once.
func (a Asker) await(ctx context.Context, id string, asked int, agent string, who []string, bound time.Duration) reading {
	got, reasked := a.look(id, asked, agent, who, false)
	if got.answer != nil || bound <= 0 {
		return got
	}
	poll := a.Poll
	if poll <= 0 {
		poll = time.Second
	}
	limit := time.NewTimer(bound)
	defer limit.Stop()
	tick := time.NewTicker(poll)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return got
		case <-a.Closing: // nil, and so never ready, unless the Asker was given one
			return got
		case <-limit.C:
			return got
		case <-tick.C:
		}
		if got, reasked = a.look(id, asked, agent, who, reasked); got.answer != nil {
			return got
		}
	}
}

// look reads the thread once, as answerOn does, and asks the owner again on a
// stranded one unless reasked says that was done; it answers whether it has
// been now. An error is the thread being written, or gone for a moment: a
// held request reads it again on the next tick.
func (a Asker) look(id string, asked int, agent string, who []string, reasked bool) (reading, bool) {
	th, err := threads.Get(a.Repo, id)
	if err != nil {
		return reading{}, reasked
	}
	got := answerOn(th, asked, agent, who)
	if got.stranded && !reasked {
		a.askAgain(id, agent)
		reasked = true
	}
	return got, reasked
}

// answerOn finds the answer in th: the newest overrule of a decision after the
// first asked entries, by one of who, as overruled reads it (ADR-0433 § 10).
// Where there is none, it is the first entry after them that decides, by one of
// who, never the agent (by anyone but the agent when who is empty), or by the
// delegate. The delegate's decides only as a decision flai wrote that allows or
// denies the write, by that mark and never by its words (ADR-0433 §5); it
// stands for this write even if the operator has turned its class off since. An
// owner's confirmation decides as the recommendation it confirms begins, and
// one that begins with neither word, or is not found after the request, is
// passed over, as is every confirmation by flai serve's timeout and every
// recommendation (ADR-0420). Any other entry of an owner's decides by its own
// first word.
func answerOn(th *threads.Thread, asked int, agent string, who []string) reading {
	var got reading
	entries := th.Entries()
	for i := len(entries) - 1; i >= asked; i-- {
		if e := entries[i]; e.Overrule != nil && e.Author != agent && (len(who) == 0 || slices.Contains(who, e.Author)) {
			return reading{answer: overruled(entries, i, agent, who)}
		}
	}
	for i := asked; i < len(entries); i++ {
		e := entries[i]
		if e.Author == threads.Delegate {
			if d := e.Decision; d != nil && d.Permission != "" {
				return reading{answer: &answer{allows: d.Permission == threads.PermissionAllow, by: theDelegate, delegated: true, words: d.Reason}}
			}
			continue // anything else by that name answers nothing, even where nobody is named the owner
		}
		got.stranded = false
		if e.Author == agent || e.Recommendation {
			continue
		}
		mayAnswer := (len(who) == 0 || slices.Contains(who, e.Author)) && !e.ConfirmsByTimeout()
		if !e.OpensConfirming() {
			if mayAnswer {
				_, a := said(entries, asked, i)
				return reading{answer: a}
			}
			continue
		}
		if mayAnswer {
			if says, a := said(entries, asked, i); says != threads.NoPermissionAnswer {
				return reading{answer: a}
			}
			got.unclear = e.Author
		}
		got.stranded = th.Open()
	}
	return got
}

// overruled is the answer of the overrule at index at: the first word of the
// operator's own answer there, or the newest entry after it that allows or
// refuses, by who wrote the overrule or one of who. Nobody else's changes it,
// even where nobody is named the owner.
func overruled(entries []threads.Entry, at int, agent string, who []string) *answer {
	o := entries[at]
	for i := len(entries) - 1; i > at; i-- {
		e := entries[i]
		if e.Author == agent || e.Author != o.Author && !slices.Contains(who, e.Author) || e.Recommendation || e.ConfirmsByTimeout() {
			continue
		}
		if says, a := said(entries, at, i); says != threads.NoPermissionAnswer {
			return a
		}
	}
	return &answer{allows: threads.ReadPermission(o.Overrule.Answer) == threads.Allows, by: o.Author, words: o.Overrule.Answer}
}

// said is what the entry at index i says of the write by its first word, and
// the answer that makes: for a confirmation, the first word of the
// recommendation it confirms, among the entries from index from up to it.
func said(entries []threads.Entry, from, i int) (threads.PermissionAnswer, *answer) {
	by, words := entries[i].Author, entries[i].Text
	if entries[i].OpensConfirming() {
		rec, _ := threads.ConfirmedRecommendation(entries, from, i)
		by, words = fmt.Sprintf("%s, who confirmed %s's recommendation", by, rec.Author), rec.Text
	}
	says := threads.ReadPermission(words)
	return says, &answer{allows: says == threads.Allows, by: by, words: words}
}

// askAgain asks for the owner's plain answer, as the agent, on a thread whose
// newest entry is a confirmation that is no answer: the entry sets the thread
// back to open, awaiting them.
func (a Asker) askAgain(id, agent string) {
	th, err := threads.Reply(a.Repo, id, agent, "The confirmation above is no answer to this request, so the write is still held: only an owner's confirmation counts, of a recommendation that begins with `allow` or `refuse`. Reply `allow` to let it write; any other reply refuses it.", a.now())
	if err == nil {
		_ = a.mirror(th)
	} else if a.Logger != nil {
		a.Logger.Warn("permission thread not set back to awaiting the owner", "component", "ask", "agent", agent, "thread", id, "err", err.Error())
	}
}

// settle resolves the thread as the agent, unless the operator resolved it.
func (a Asker) settle(id, agent, reason string) {
	th, err := threads.Get(a.Repo, id)
	if err != nil || !th.Open() {
		return
	}
	if th, err = threads.Resolve(a.Repo, id, agent, reason, a.now()); err == nil {
		_ = a.mirror(th)
	} else if a.Logger != nil {
		a.Logger.Warn("permission thread not resolved", "component", "ask", "agent", agent, "thread", id, "err", err.Error())
	}
}
