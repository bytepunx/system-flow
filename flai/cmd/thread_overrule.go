package cmd

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/digest"
	"github.com/bytepunx/system-flow/flai/internal/docedit"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/overrule"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// newThreadOverruleCmd is the operator's answer in place of a decision of the
// delegate's (S-1140, ADR-0433 § 10). What it needs is asked for only once the
// session may overrule at all.
func newThreadOverruleCmd(a *app) *cobra.Command {
	var opt overrule.Options
	var dryRun bool
	c := &cobra.Command{
		Use:   "overrule <id> \"<answer>\"",
		Short: "Reverse the delegate's newest decision on a thread with your answer (the operator's)",
		Long: `Reverses the newest decision of the delegate's on a thread with your answer
(ADR-0433). flai ledger lists the decisions, and flai ledger <id> shows what was
built on one since, what an overrule of it would do, and what it cannot undo.
Overruling is the operator's alone: every session flai serve started is refused
before the thread is read.

The answer is written on the thread as an entry headed (overrule), which names
the decision. What else follows goes by the work the thread is on:

  waiting or in progress   the thread is opened again, and flai serve starts the
                           agent of a story in progress again, which undoes what
                           it built on the decision
  in review or validating  the same, and flai serve sends the story back
  done                     the thread stays resolved, and a draft remediation
                           story quotes the decision and your answer
  cancelled                the thread stays resolved, and nothing more follows
  a document               the thread is opened again, and a draft story is made
                           for the change

A waiver the decision gave is taken back, unless the item is done or cancelled.
For a write it allowed, the file and the commits that changed it since are
named, for the agent to revert. An agreement to an acceptance ends. Your answer
becomes a digest entry at once, save on a permission prompt. A draft story and
a preference are each committed alone, unless the project sets
dashboard.autocommit: false.

With --preference the rule is kept among your standing preferences, as stated.
Without one the delegate, while it is on, works a preference out from your
answer, and flai ledger lists it with the command that strikes it.

--dry-run prints what the overrule would do and what it cannot undo, and writes
nothing. When the overrule stops after it wrote a part, the error says what was
written. The same command run again then does the rest and writes nothing twice,
unless the error says that the overrule stands.

With --json, an object: thread, title, dry_run, serve_runs, and next, what flai
serve does next in sentences. A dry run has would, the effects as the card of
flai ledger --json has them. An overrule has did, the same of what was done, with
thread_status, preference, draft, waivers_removed, and digest, where there are
any, and stopped when it did not finish. A draft story that flai check refuses
exits 4 with refused, which has its findings.`,
		Example: `  flai thread overrule TH-0012 "Use the standard library."
  flai thread overrule TH-0012 --decision 2027-01-02T09:30:00Z "Use the standard library." --preference "Add no dependency for one function." --applies "An option would add a dependency"
  flai thread overrule TH-0012 --dry-run "Use the standard library."`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := operatorOverrules(args); err != nil {
				return err
			}
			if len(args) != 2 {
				return errors.New("rule: an overrule needs two things, the ID of the thread and your answer in quotes")
			}
			for _, f := range []struct{ name, value string }{{"decision", opt.Decision}, {"preference", opt.Preference}, {"applies", opt.Applies}} {
				if cmd.Flags().Changed(f.name) && strings.TrimSpace(f.value) == "" {
					return fmt.Errorf("rule: --%s is empty: give it a value, or leave it out", f.name)
				}
			}
			if opt.Applies != "" && opt.Preference == "" {
				return errors.New("rule: --applies says when a preference applies: give the rule too, with --preference \"<rule>\"")
			}
			repo, err := a.recordProject("flai thread overrule")
			if err != nil {
				return err
			}
			opt.By, opt.Answer = a.overruler(repo, opt.By), args[1]
			return a.overruleThread(repo, args[0], opt, dryRun)
		},
	}
	c.Flags().StringVar(&opt.By, "by", "", "the operator, by the name the project or the story has as its owner (default: FLAI_AGENT, then the config author, then the project's owner)")
	c.Flags().StringVar(&opt.Decision, "decision", "", "the time of the decision you read, such as 2027-01-02T09:30:00Z: the overrule is refused when the delegate decided again since")
	c.Flags().StringVar(&opt.Preference, "preference", "", "a rule in one sentence to keep as your stated preference, which the delegate then decides by")
	c.Flags().StringVar(&opt.Applies, "applies", "", "with --preference: when it applies, on one line (default: decisions of the same classes, with the thread as the example)")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "print what the overrule would do and what it cannot undo, and write nothing")
	return c
}

// operatorOverrules refuses an overrule to every session flai serve started, as
// operatorWaives does a waiver. flai guard refuses it too, and this holds where
// the harness runs no guard.
func operatorOverrules(args []string) error {
	if mover() == workflow.MoverOperator {
		return nil
	}
	id := "TH-nnnn"
	if len(args) > 0 {
		id = args[0]
	}
	return fmt.Errorf("rule: overruling a decision of the delegate's is the operator's alone, and no session flai serve started does it (ADR-0433): ask the operator on a thread, and say what you find wrong with the decision; they can run flai thread overrule %s \"<answer>\"", id)
}

// overruler is who overrules: by, else the name this session or the
// configuration gives, else the project's owner. Whether it is one of the
// operator's names is judged with the thread.
func (a *app) overruler(repo *workitem.Repo, by string) string {
	if by = cmp.Or(by, os.Getenv("FLAI_AGENT")); by != "" {
		return by
	}
	if author := a.author(); author != "agent" {
		return author
	}
	return cmp.Or(repo.Manifest.Owner, "designer")
}

// overruled is what flai thread overrule answers with --json.
type overruled struct {
	Thread string `json:"thread"`
	Title  string `json:"title"`
	DryRun bool   `json:"dry_run"`
	// Would is what a dry run found, and Result what an overrule did.
	Would *overrule.Effects `json:"would,omitempty"`
	*overrule.Result
	Digest *digest.AnswerEntry `json:"digest,omitempty"`
	// ServeRuns is whether flai serve runs for the project, and Next what it
	// does now, beside what the effects say.
	ServeRuns bool                  `json:"serve_runs"`
	Next      []string              `json:"next"`
	Stopped   *overruleStopped      `json:"stopped,omitempty"`
	Refused   *docedit.RefusedError `json:"refused,omitempty"`

	// on is the thread's anchor, for a thread on no item.
	on string
}

// overruleStopped is an overrule of which a part was written.
type overruleStopped struct {
	Written []string `json:"written"`
	// Final is whether the same call would be refused.
	Final bool   `json:"final"`
	Error string `json:"error"`
}

// overruleThread overrules the newest decision on the thread id, or says what
// that would do, and prints it.
func (a *app) overruleThread(repo *workitem.Repo, id string, opt overrule.Options, dryRun bool) error {
	out := overruled{DryRun: dryRun}
	var err error
	if dryRun {
		out.Would, err = overrule.Check(a.runner, repo, id, opt, a.now())
	} else {
		out.Result, err = overrule.Overrule(a.runner, repo, id, opt, a.now())
	}
	if out.Result != nil && out.Result.Thread != nil {
		// The digest reads the thread's newest entry, so it comes first.
		out.Digest = a.digestAnswer(repo, out.Result.Thread)
		err = errors.Join(err, a.afterThread(repo, out.Result.Thread))
	}
	err = a.overruleFailed(&out, err)
	if effects := out.effects(); effects != nil {
		out.Thread = effects.Thread
		if th, err := threads.Get(repo, effects.Thread); err == nil {
			out.Title, out.on = th.Title, describeAnchor(th.Anchor)
		}
		out.ServeRuns, out.Next = a.afterOverrule(repo, effects, opt.Preference != "")
		if !a.jsonOut {
			a.printOverrule(repo, &out)
		}
	}
	if a.jsonOut && (out.effects() != nil || out.Refused != nil) {
		if perr := a.printJSON(out); err == nil {
			return perr
		}
	}
	return err
}

// effects are what the overrule did or would do, nil when it was refused.
func (o *overruled) effects() *overrule.Effects {
	if o.Result != nil {
		return o.Did
	}
	return o.Would
}

// overruleFailed is err as the command gives it, with what out says of it: a
// draft story that flai check refuses, with its findings, an overrule that
// stopped after a part was written, or a rule's refusal, which wrote nothing.
func (a *app) overruleFailed(out *overruled, err error) error {
	var stopped *overrule.StoppedError
	if errors.As(err, &stopped) {
		out.Stopped = &overruleStopped{Written: stopped.Written, Final: stopped.Final, Error: stopped.Err.Error()}
	}
	if r, ok := docedit.IsRefused(err); ok {
		out.Refused = r
		if !a.jsonOut {
			for _, f := range r.Findings {
				fmt.Fprintf(a.out, "%s:%d: %s: %s: %s\n", f.Path, f.Line, f.Level, f.Rule, f.Message)
			}
		}
		return &exitError{code: exitDocRefused, msg: err.Error()}
	}
	var refused *overrule.RefusedError
	var rule *preferences.RefusedError
	if stopped == nil && (errors.As(err, &refused) || errors.As(err, &rule)) {
		return fmt.Errorf("rule: %w", err)
	}
	return err
}

// afterOverrule says whether flai serve runs for the project, and in sentences
// what it does now that the effects do not say: the agent it may not start, the
// preference the delegate works out when none was given, and that it waits
// while flai serve does not run.
func (a *app) afterOverrule(repo *workitem.Repo, e *overrule.Effects, preferred bool) (runs bool, next []string) {
	root := mainRootOf(repo)
	_, runs = a.serves(root)
	next, waits := []string{}, e.Starts != "" || e.SendsBack
	if strings.HasPrefix(e.Starts, "agent-") {
		if on, err := a.hostActionOn(hostapi.ActionAgent, root); err == nil && !on {
			next = append(next, fmt.Sprintf("flai serve may not start agents for this project, so %s goes on only once it is started: turn that on with flai serve enable agent.", e.Starts))
		}
	}
	if !preferred && e.Standing != threads.OnCancelledItem && !preferenceFrom(repo, e.Thread) {
		on, err := a.hostActionOn(hostapi.ActionDelegate, root)
		switch {
		case err != nil:
			next = append(next, "Whether the delegate works a preference out from your answer is not known: "+err.Error())
		case on:
			waits = true
			next = append(next, "You gave no preference, so flai serve starts the delegate to work one out from your answer. That preference applies at once, and flai ledger lists it with the command that strikes it.")
		default:
			next = append(next, fmt.Sprintf("You gave no preference, and the delegate, which would work one out from your answer, is off. To keep one: flai preference add \"<rule>\" --applies \"<when>\" --thread %s", e.Thread))
		}
	}
	if waits && !runs {
		next = append(next, "flai serve does not run for this project, so what it is to do waits until it runs. To start it: flai host start")
	}
	return runs, next
}

// preferenceFrom reports whether an entry of the operator's preferences, struck
// or not, names the thread, so that the delegate works out no other from it. A
// record that cannot be read names none.
func preferenceFrom(repo *workitem.Repo, thread string) bool {
	rec, err := preferences.Read(repo)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(append(rec.Entries, rec.Struck...), func(e preferences.Entry) bool {
		return slices.ContainsFunc(e.Threads, func(id string) bool { return threads.CanonicalID(id) == threads.CanonicalID(thread) })
	})
}

// printOverrule prints what an overrule did, or would do, for a person.
func (a *app) printOverrule(repo *workitem.Repo, out *overruled) {
	w, e, res := a.out, out.effects(), out.Result
	fmt.Fprintf(w, "%s %s\n", out.Thread, out.Title)
	on := out.on
	if e.Item != "" {
		on = titled(repo, e.Item)
		if e.Work != e.Item {
			on += ", of " + titled(repo, e.Work)
		}
		on += ", in the state " + e.State
	}
	fmt.Fprintf(w, "  on %s\n", on)
	heading := fmt.Sprintf("\nThe decision of %s is overruled:\n", e.Decision)
	switch {
	case out.DryRun:
		heading = fmt.Sprintf("\nNothing is written. An overrule of the decision of %s would do this:\n", e.Decision)
	case out.Stopped != nil:
		heading = fmt.Sprintf("\nThe overrule of the decision of %s did not finish. It was to do this:\n", e.Decision)
	}
	printEffects(w, heading, e.Does)
	printEffects(w, "\nflai cannot undo this:\n", e.CannotUndo)
	if res != nil {
		a.printOverruleWritten(out)
	}
	printEffects(w, "\nWhat happens next:\n", out.Next)
}

// printOverruleWritten prints what an overrule wrote beside the thread.
func (a *app) printOverruleWritten(out *overruled) {
	res := out.Result
	var lines []string
	if d := res.Draft; d != nil {
		lines = append(lines, fmt.Sprintf("the draft story %s %s, in %s%s", d.ID, d.Title, d.Path, committed(d.Written)))
	}
	if p := res.Preference; p != nil {
		lines = append(lines, fmt.Sprintf("the preference %s: %s%s", p.ID, p.Rule, committed(p.Written)))
	}
	for _, c := range res.Removed {
		lines = append(lines, fmt.Sprintf("the waiver of criterion %d taken back: %s", c.N, c.Criterion))
	}
	if d := out.Digest; d != nil && d.Warning == "" {
		lines = append(lines, fmt.Sprintf("the digest entry %s with your answer, in %s", d.ID, d.Path))
	}
	printEffects(a.out, "\nWritten beside the thread:\n", lines)
	if res.Resumed {
		fmt.Fprintln(a.out, "\nThe thread had this overrule already, and what was left of it is done now.")
	}
	if res.Changed != "" {
		fmt.Fprintf(a.out, "\n%s\n", res.Changed)
	}
}

// committed says what became of the commit of a file the overrule made.
func committed(w overrule.Written) string {
	switch {
	case w.Found:
		return " (made by an earlier call)"
	case w.CommitError != "":
		return " (not committed: " + w.CommitError + ")"
	case w.Committed:
		return " (committed " + w.Commit + ")"
	}
	return " (not committed)"
}
