package cmd

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/ledger"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// newLedgerCmd is flai ledger, what the operator reads in place of threads
// (S-1140, ADR-0433 § 10).
func newLedgerCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "ledger [<thread>]",
		Short: "Print what needs the operator, what the delegate decided for them, and what of that is done",
		Long: `Prints the decision ledger in three lists, each newest first (ADR-0433). It is
worked out from the threads, the items, and the operator's preferences each
time it is asked, and nothing keeps it, so it cannot disagree with them. It only
reads, and every session may run it.

  Needs you        what only the operator can decide or do, each with why: a
                   credential, a class of decision that is off, a question about
                   the delegate itself, a thread the delegate did not decide, or
                   an act a decision left them
  Decided for you  the delegate's decisions on items that are not finished, and
                   each preference it inferred in the last 30 days, with the
                   command that strikes it
  Done             the decisions whose item was done or cancelled in the last 30
                   days, or whose thread on a document was resolved then, and
                   those the operator overruled in that time

A line has the time, the class of the decision, its verdict or why it needs the
operator, what it is about, and the thread. Below the lists, flai says how many
threads the delegate is still to take, or that it is off: what awaits the
operator is then in the first list. Where the host's actions cannot be read, as
in an agent's container, it says that it does not know.

With a thread's ID it prints the card of the newest decision on that thread: the
question, the options with the one chosen, the reason, the source, what was
built on it since, what an overrule would do and what it cannot undo, and the
command that overrules it. A thread that needs the operator for what nobody has
decided has a card too, which says how to answer it, and names the decision that
was made there before, if any.

With --json, an object: at, delegate (on, off, or unknown), needs_you_count,
to_take, needs_you, decided, done, and problems, which says what could not be
read. Each line has its fields and its card. With a thread's ID, its line alone.`,
		Example: `  flai ledger
  flai ledger TH-0012
  flai ledger --json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			repo, err := a.project()
			if err == nil && repo.IsWorktree() {
				repo, err = a.openProjectAt(repo.MainRoot, workitem.Open)
			}
			if err != nil {
				return err
			}
			l, err := ledger.Open(a.runner, repo, a.now(), a.ledgerHost(repo))
			if err != nil {
				return err
			}
			if len(args) == 1 {
				return a.printLedgerCard(repo, l, args[0])
			}
			if a.jsonOut {
				l.AddCards()
				return a.printJSON(l)
			}
			a.printLedger(repo, l)
			return nil
		},
	}
}

// ledgerHost is what this host says of the delegate for repo's project.
func (a *app) ledgerHost(repo *workitem.Repo) ledger.Host {
	root := mainRootOf(repo)
	on := func(action string) func() (bool, error) {
		return func() (bool, error) {
			if _, ok := a.configInAgentCache(repo, ""); ok {
				return false, errors.New("this shell is in an agent's container, which does not have the host's settings")
			}
			return a.hostActionOn(action, root)
		}
	}
	return ledger.Host{Delegate: on(hostapi.ActionDelegate), Orchestrator: on(hostapi.ActionOrchestrate), Undecided: func() ([]ledger.Undecided, error) {
		left, err := a.serveDir().DelegateUndecided(repo, true)
		out := make([]ledger.Undecided, len(left))
		for i, u := range left {
			out[i] = ledger.Undecided(u)
		}
		return out, err
	}}
}

func (a *app) printLedger(repo *workitem.Repo, l *ledger.Ledger) {
	for _, list := range []struct {
		name, empty string
		lines       []ledger.Line
	}{
		{"Needs you", "nothing needs you", l.NeedsYou},
		{"Decided for you", "no decision is open", l.Decided},
		{"Done", "nothing in the last 30 days", l.Done},
	} {
		fmt.Fprintf(a.out, "%s (%d)\n", list.name, len(list.lines))
		if len(list.lines) == 0 {
			fmt.Fprintf(a.out, "  %s\n", list.empty)
		}
		for i := range list.lines {
			printLedgerLine(a.out, &list.lines[i])
		}
		fmt.Fprintln(a.out)
	}
	fmt.Fprintln(a.out, a.toTake(repo, l))
	if len(l.NeedsYou)+len(l.Decided)+len(l.Done) > 0 {
		fmt.Fprintln(a.out, "To read one in full, with the command that answers it or overrules it: flai ledger <thread>")
	}
	for _, p := range l.Problems {
		fmt.Fprintf(a.out, "Could not be read in full: %s\n", p)
	}
}

// toTake says how many threads the delegate is still to take, or why none is
// counted.
func (a *app) toTake(repo *workitem.Repo, l *ledger.Ledger) string {
	switch l.Delegate {
	case ledger.Off:
		return "The delegate is off, so it decides nothing, and all that awaits you is listed above. To turn it on: flai serve enable delegate"
	case ledger.Unknown:
		return "It is not known here whether the delegate is on, so all that awaits you is listed above, also what the delegate may still take."
	}
	said := fmt.Sprintf("The delegate is on, and is still to take %d threads.", l.ToTake)
	switch l.ToTake {
	case 0:
		said = "The delegate is on, and has no thread left to take."
	case 1:
		said = "The delegate is on, and is still to take 1 thread."
	}
	if _, runs := a.serves(mainRootOf(repo)); !runs {
		said += " flai serve, which starts it, does not run for this project: start it with flai host start."
	}
	return said
}

// printLedgerLine prints one line of a list, and for a preference the command
// that strikes it below.
func printLedgerLine(w io.Writer, ln *ledger.Line) {
	about := ln.About
	if ln.Preference != nil && about != "" {
		about = "from: " + about
	}
	parts := []string{ln.When, classesOf(ln), says(ln), about, ln.Thread}
	kept := parts[:0]
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	fmt.Fprintf(w, "  %s\n", strings.Join(kept, " · "))
	if ln.Preference != nil {
		fmt.Fprintf(w, "    to strike it: flai preference strike %s\n", ln.Preference.ID)
	}
}

// classesOf names the classes of the line's decision in words.
func classesOf(ln *ledger.Line) string {
	return strings.ReplaceAll(strings.Join(ln.Classes, ", "), "_", " ")
}

// says is what the line says in the place of a verdict: why it needs the
// operator, the preference, or the verdict with what lacks behind it and the
// operator's overrule.
func says(ln *ledger.Line) string {
	switch {
	case ln.Why != nil:
		return needs(ln)
	case ln.Preference != nil:
		return "Preference " + ln.Preference.ID + ", inferred: " + ln.Verdict
	}
	out := ln.Verdict
	if len(ln.Marks) > 0 {
		words := make([]string, len(ln.Marks))
		for i, m := range ln.Marks {
			words[i] = m.Words
		}
		out += " (" + strings.Join(words, ", ") + ")"
	}
	if ln.Overrule != nil {
		out += " Overruled by " + ln.Overrule.By + ": " + shortened(ln.Overrule.Answer)
	}
	return out
}

// needs is why the line needs the operator, empty when that is only that the
// delegate is off or not known to be on, which is said once below the lists.
func needs(ln *ledger.Line) string {
	why := ln.Why
	switch {
	case why.Kind == ledger.WhyDelegateOff || why.Kind == ledger.WhyDelegateUnknown:
		return ""
	case why.Act != "":
		return capital(why.Words) + ": " + shortened(why.Act)
	case why.Kind == ledger.WhyCredential && why.Credential == "":
		return capital(why.Words) + ": " + shortened(ln.Question)
	case why.Said != "":
		return capital(why.Words) + ": " + shortened(why.Said)
	}
	return capital(why.Words)
}

func capital(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

// shownMax is how many characters of a longer text a line of the ledger shows.
const shownMax = 160

// shortened is s on one line, cut at a word when it is long.
func shortened(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= shownMax {
		return s
	}
	cut := string(r[:shownMax])
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;:") + " ..."
}

// printLedgerCard prints the line of the thread id with its card.
func (a *app) printLedgerCard(repo *workitem.Repo, l *ledger.Ledger, id string) error {
	ln, err := l.Of(id)
	if err != nil {
		return err
	}
	ln.Card = l.Card(ln)
	if a.jsonOut {
		return a.printJSON(ln)
	}
	w, c := a.out, ln.Card
	fmt.Fprintf(w, "%s %s\n  on %s\n", ln.Thread, ln.Title, standsOn(ln))
	if ln.Why != nil {
		fmt.Fprintf(w, "\nNeeds you: %s\n", needsInFull(ln.Why))
	}
	if ln.Decision != "" {
		fmt.Fprintf(w, "\nDecided at %s by the delegate (%s):\n%s\n", ln.Decision, classesOf(ln), indented(c.Verdict))
	}
	if c.Question != nil {
		fmt.Fprintf(w, "\nThe question, by %s at %s:\n%s\n", c.Question.Author, c.Question.At, indented(c.Question.Text))
	}
	if r := c.Recommendation; r != nil {
		fmt.Fprintf(w, "\nRecommended by %s at %s:\n%s\n", r.Author, r.At, indented(r.Text))
	}
	if ln.Decision == "" {
		printHowToAnswer(w, ln)
		printDecidedBefore(w, l.DecidedBefore(ln))
	} else {
		printDecisionCard(w, repo, ln)
	}
	fmt.Fprintf(w, "\nThe whole thread: flai thread show %s\n", ln.Thread)
	for _, m := range append(c.Missing, l.Problems...) {
		fmt.Fprintf(w, "\nCould not be read: %s\n", m)
	}
	return nil
}

// standsOn names what the line's thread is on, an item with its title and state.
func standsOn(ln *ledger.Line) string {
	if it := ln.Item; it != nil && it.Title != "" {
		return fmt.Sprintf("%s %s, in the state %s", it.ID, it.Title, it.State)
	} else if it != nil {
		return it.ID
	}
	return describeAnchor(ln.Anchor)
}

// needsInFull is why the operator is needed, with nothing cut.
func needsInFull(why *ledger.Why) string {
	out := why.Words
	for _, more := range []string{why.Act, why.Said} {
		if more != "" {
			out += ": " + more
		}
	}
	return out
}

// printHowToAnswer prints the commands that answer a thread nobody decided.
func printHowToAnswer(w io.Writer, ln *ledger.Line) {
	fmt.Fprintf(w, "\nAnswer it with:\n")
	if ln.Card.Recommendation != nil {
		fmt.Fprintf(w, "  flai thread confirm %s\n", ln.Thread)
	}
	fmt.Fprintf(w, "  flai thread reply %s \"<answer>\"\n", ln.Thread)
}

// printDecidedBefore prints the decision on the thread that came before what it
// asks now, nil for none, and its overrule, or how to overrule it.
func printDecidedBefore(w io.Writer, ln *ledger.Line) {
	if ln == nil {
		return
	}
	fmt.Fprintf(w, "\nDecided here before, at %s by the delegate (%s):\n%s\n", ln.Decision, classesOf(ln), indented(ln.Verdict))
	if o := ln.Overrule; o != nil {
		fmt.Fprintf(w, "Overruled by %s at %s:\n%s\n", o.By, o.At, indented(o.Answer))
	} else if ln.Overrulable {
		fmt.Fprintf(w, "To overrule that one:\n  flai thread overrule %s --decision %s \"<answer>\"\n", ln.Thread, ln.Decision)
	}
}

// printDecisionCard prints what a card has for a decision alone.
func printDecisionCard(w io.Writer, repo *workitem.Repo, ln *ledger.Line) {
	c := ln.Card
	fmt.Fprintf(w, "\nThe options:\n")
	for _, o := range c.Options {
		mark := "passed over"
		if o.Chosen {
			mark = "chosen"
		}
		fmt.Fprintf(w, "%s\n", indented(mark+": "+o.Text))
	}
	source := "It rests on no source."
	if c.Source != nil {
		source = "Source: " + sourceWords(*c.Source)
	}
	fmt.Fprintf(w, "\nWhy:\n%s\n%s\n", indented(c.Reason), indented(source))
	if c.Act != "" && ln.Why == nil {
		fmt.Fprintf(w, "\nIt left you this to do:\n%s\n", indented(c.Act))
	}
	if c.Built != nil {
		printBuilt(w, repo, c)
	}
	if o := c.Overrule; o != nil {
		fmt.Fprintf(w, "\nOverruled by %s at %s:\n%s\n", o.By, o.At, indented(o.Answer))
		if o.Preference != "" {
			fmt.Fprintf(w, "  kept as the preference %s\n", o.Preference)
		}
	}
	switch {
	case c.Effects != nil:
		fmt.Fprintf(w, "\nTo overrule it:\n  flai thread overrule %s --decision %s \"<answer>\"\n", ln.Thread, ln.Decision)
		printEffects(w, "\nThat would do this:\n", c.Effects.Does)
		printEffects(w, "\nIt cannot undo this:\n", c.Effects.CannotUndo)
	case c.Overrule == nil:
		fmt.Fprintf(w, "\nIt cannot be overruled: %s\n", c.NotOverrulable)
	}
}

// printBuilt prints what the story did since the decision.
func printBuilt(w io.Writer, repo *workitem.Repo, c *ledger.Card) {
	b := c.Built
	fmt.Fprintf(w, "\nBuilt since, in %s:\n", titled(repo, b.Story))
	switch {
	case len(b.Tasks)+len(b.Commits) > 0:
	case len(c.Missing) > 0:
		fmt.Fprintln(w, "  nothing that could be read: see below")
	default:
		fmt.Fprintln(w, "  nothing")
	}
	for _, t := range b.Tasks {
		fmt.Fprintf(w, "  done %s: %s %s\n", t.Done, t.ID, t.Title)
	}
	for _, x := range b.Commits {
		fmt.Fprintf(w, "  commit %s: %s %s\n", x.At, x.Hash[:min(len(x.Hash), 10)], x.Subject)
	}
}

// printEffects prints each sentence of what an overrule does as a line below
// the heading, and nothing for none.
func printEffects(w io.Writer, heading string, sentences []string) {
	if len(sentences) == 0 {
		return
	}
	fmt.Fprint(w, heading)
	for _, s := range sentences {
		fmt.Fprintf(w, "  - %s\n", s)
	}
}

// titled is the item's ID with its title beside it, or the ID alone when the
// item cannot be read.
func titled(repo *workitem.Repo, id string) string {
	it, err := repo.Get(id)
	if err != nil {
		return id
	}
	return it.ID + " " + it.Title
}

func sourceWords(s threads.Source) string {
	if s.Heading == "" {
		return s.Path
	}
	return s.Path + " § " + s.Heading
}

// indented sets each line of text two blanks in.
func indented(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = "  " + line
		}
	}
	return strings.Join(lines, "\n")
}
