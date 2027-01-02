package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/decide"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// newThreadDecideCmd is the delegate's answer on a thread. It marks no flag
// required, since cobra would then name what is missing to a session that may
// not decide at all.
func newThreadDecideCmd(a *app) *cobra.Command {
	var opt threads.DecideOptions
	var forms mcpserver.DecideForms
	var source, credential string
	form := &forms.Decides
	form.Spell = func(name string) string { return "--" + name }
	c := &cobra.Command{
		Use:   "decide <id>",
		Short: "Answer a thread in the operator's place, or leave it to them, as the delegate flai serve started and no other",
		Long: `Answers a thread in the operator's place (ADR-0433). Only the delegate runs it, in a session flai serve started as the delegate: FLAI_ROLE is decide and FLAI_STARTED_BY is flai-serve. Every other session is refused before the thread is read, and so is a decision while the delegate host action is off. The operator answers with flai thread reply or flai thread confirm, and an agent asks or recommends on the thread.

Give --confirm to make the pending recommendation the answer, or --answer to give one, which overrules the pending recommendation if there is one. Either way the thread is answered, as the operator's own answer makes it, unless --act names what is left for them.

The entry is written as "delegate (decision)", whoever FLAI_AGENT names, with the verdict, the classes, the choice, the recommendation it overrules, the options passed over, the reason, and the source, or that it rests on none. With --json each entry carries them as decision. A decision writes no digest entry.

--class names every class the decision is of: ` + strings.Join(manifest.DelegateClassNames(), ", ") + `. On a permission prompt, a waiver ask, and a request for an acceptance flai sets the class itself. A class that is off under roles.delegate.permissions in system-flow.yaml, read at each decision, refuses it.

Three kinds of thread take a form of their own. A call takes one form, with --verdict and --reason.

On a permission prompt, --allow or --deny answers the agent that waits, for the one path and call it asks about.

On a thread that asks for a waiver, --waive 2 waives criterion 2 of the story, and is given once for each criterion, or as 2,3. flai writes each waiver on the story, by the delegate, with the reason, which is then one line, and the thread. Say in the reason what the agent is to do about a criterion you leave open. If the waivers were written and the thread could not be, the error says so, and the same call made again finishes the decision.

On the orchestrator's request for the acceptance of a story, --accept --commit <hash> agrees to it, for the protected files the story's branch changes as they are at that commit. Give the commit you read, which is the head of the branch. Give --answer to say no, or what is to be done first. flai refuses to agree for a branch that only the operator accepts, which changes the board's workflow file, what defines the delegate, or its settings.

` + fmt.Sprintf("The operator reads the verdict as one line of a list, without the thread. It has at most %d words and no ID, such as TH-0012 or ADR-0001, and the reason has at most %d words.", threads.VerdictWords, threads.ReasonWords) + ` A decision that breaks one of these is refused with every one it breaks: shorten it and give it again. An ID elsewhere stands beside words that say what it is, which flai check reports as threads.decision-summary and nothing refuses.

--act says what a decision leaves the operator to carry out, because only they can: a purchase, a login, a settings page, or an install on the host. The thread then stays open and awaits them, and the agent that asked is not answered until they write on it. --no-act says that the decision leaves them nothing. Either goes with --confirm or --answer, and one of the two is needed on a thread whose opener or pending recommendation is marked for the operator alone, unless it asks for a waiver.

--needs-credential leaves the thread to the operator and marks it as one that needs a credential. A question needs a credential when answering it means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login, and using one the project already has is no such question. Say in words what is needed, and nothing more: the credential itself is never written on a thread.

--leave leaves the thread to the operator for another reason. Give --reason alone when it is about the delegate itself: its role file, its settings, or its powers. Give --class, for every class that fits, and --reason when one of those classes is off; with all of them on, the leave is refused, since the delegate decides the thread. On a permission prompt, a waiver ask, and a request for an acceptance flai sets the class itself, so --leave alone is enough when it is off.

A thread that is left is not answered. It stays as it was and awaits the operator, no agent is woken, and no digest entry is written. The entry is headed "delegate (left)", and with --json it carries why as leave. One call takes one form: a decision, --needs-credential, or --leave.

Nothing is written when a decision is refused. That is so as well on a resolved thread, one the operator answered since the agent that asked last wrote on it, and one the delegate opened, recommended on, or decided already; on a permission prompt for a path that defines the delegate; for a source that does not exist, a preference that is unknown, struck, or broken among them; and for a text with the shape of a secret.`,
		Example: `  flai thread decide TH-0012 --confirm --verdict "Build the CLI first." --class scope --reason "The dashboard reads what it writes." --source "design/system/overview.md#Delivery sequence"
  flai thread decide TH-0013 --answer "Retry once, then file an issue." --verdict "One retry." --class routine --passed-over "Retry until it passes" --reason "A second failure is no longer chance."
  flai thread decide TH-0014 --answer "Buy the second host." --verdict "Buy it." --class spend --reason "One host is full." --act "Order the host in the provider's shop."
  flai thread decide TH-0015 --needs-credential "A token that may push images to the registry."
  flai thread decide TH-0016 --leave --class host --reason "It installs a package on the host."
  flai thread decide TH-0017 --leave --reason "It asks to widen the delegate's own role file."
  flai thread decide TH-0018 --allow --verdict "The agent may write the setting." --reason "The story asks for it."
  flai thread decide TH-0019 --waive 2 --waive 3 --verdict "Both are waived." --reason "Only a real cluster shows them."
  flai thread decide TH-0020 --accept --commit 4f1c2d9a7b30 --verdict "The new allow rule may land." --reason "It only adds a read to the allow list."`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := mcpserver.RefuseDecision(mcpserver.SessionFromEnv(), args[0]); err != nil {
				return err
			}
			if cmd.Flags().Changed("needs-credential") {
				forms.NeedsCredential = &credential
			}
			if cmd.Flags().Changed("act") {
				forms.Act = &opt.Act
			}
			leave, err := forms.Leaves(opt, source, func(flag string) string { return "--" + flag })
			if err != nil {
				return err
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			if leave != nil {
				return a.leaveThread(repo, args[0], *leave)
			}
			if err := decide.RefuseOff(a.delegateOn(repo), args[0]); err != nil {
				return err
			}
			if opt.Source, err = threads.ParseSource(source); err != nil {
				return err
			}
			th, err := decide.Decide(a.runner, repo, args[0], *form, opt, a.now())
			if err != nil {
				return err
			}
			if err := a.afterThread(repo, th); err != nil {
				return err
			}
			if err := a.printAnswered(repo, th, nil); err != nil {
				return err
			}
			if a.jsonOut {
				return nil
			}
			a.printWaiverAsk(repo, th)
			a.printAcceptanceAsk(repo, th)
			if th.WaitingAct(repo) != nil {
				fmt.Fprintln(a.out, "  its act waits for the operator, and the agent that asked is not answered until they write on the thread")
			}
			return nil
		},
	}
	c.Flags().BoolVar(&opt.Confirm, "confirm", false, "make the pending recommendation the answer; give this or --answer")
	c.Flags().StringVar(&opt.Answer, "answer", "", "the delegate's own answer, in place of the pending recommendation if there is one; give this or --confirm")
	c.Flags().StringVar(&opt.Act, "act", "", "with --confirm or --answer: what the decision leaves the operator to carry out, because only they can, such as a purchase, a login, a settings page, or an install on the host; the thread stays open and awaits them (ADR-0433)")
	c.Flags().BoolVar(&opt.NoAct, "no-act", false, "with --confirm or --answer: the decision leaves the operator nothing to carry out; this or --act is needed on a thread marked for the operator alone (ADR-0433)")
	c.Flags().StringVar(&credential, "needs-credential", "", "leave the thread to the operator and decide nothing, because answering it means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login: what is needed, in words and never the credential itself; using one the project already has is no such question (ADR-0433)")
	c.Flags().BoolVar(&forms.Leave, "leave", false, "leave the thread to the operator and decide nothing: with --reason alone when it is about the delegate itself, its role file, its settings, or its powers, and with --class and --reason when one of its classes is off (ADR-0433)")
	c.Flags().BoolVar(&form.Allow, "allow", false, "on a permission prompt: allow the write, for the one path and call it asks about")
	c.Flags().BoolVar(&form.Deny, "deny", false, "on a permission prompt: deny the write")
	c.Flags().IntSliceVar(&form.Waive, "waive", nil, "on a thread that asks for a waiver: the number of a criterion to waive; give it once for each")
	c.Flags().BoolVar(&form.Accept, "accept", false, "on a thread that asks for the acceptance of a story: agree to it, at --commit")
	c.Flags().StringVar(&form.Commit, "commit", "", "with --accept: the hash of the commit whose protected files you read, the head of the story's branch, at least 7 characters of it")
	c.Flags().StringVar(&opt.Verdict, "verdict", "", fmt.Sprintf("what was decided, in one line of at most %d words and with no ID in it", threads.VerdictWords))
	c.Flags().StringArrayVar(&opt.Classes, "class", nil, "a class the decision is of, or with --leave the thread; give it once for each that fits")
	c.Flags().StringArrayVar(&opt.PassedOver, "passed-over", nil, "an option not taken; give it once for each")
	c.Flags().StringVar(&opt.Reason, "reason", "", fmt.Sprintf("why this and not another option, in at most %d words, or with --leave why the thread is the operator's", threads.ReasonWords))
	c.Flags().StringVar(&source, "source", "", "what the decision rests on: <path>[#<heading>], a file in the repository and a heading in it, or the number of one of the operator's standing preferences that applies, such as P-03")
	return c
}

// leaveThread leaves the thread id to the operator as the delegate. It prints
// that the thread is left, since it is not answered, and writes no digest
// entry, which is for an answer.
func (a *app) leaveThread(repo *workitem.Repo, id string, opt threads.LeaveOptions) error {
	th, err := threads.LeaveToOperator(repo, id, opt, a.now())
	if err != nil {
		return err
	}
	if err := a.afterThread(repo, th); err != nil {
		return err
	}
	if a.jsonOut {
		return a.printJSON(threadJSON(repo, th))
	}
	fmt.Fprintf(a.out, "%s is left to the operator and stays %s (%d entries)\n", th.ID, th.Status, len(th.Entries()))
	return nil
}
