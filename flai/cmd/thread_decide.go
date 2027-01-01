package cmd

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/threads"
)

// newThreadDecideCmd is the delegate's answer on a thread. It marks no flag
// required, since cobra would then name what is missing to a session that may
// not decide at all.
func newThreadDecideCmd(a *app) *cobra.Command {
	var opt threads.DecideOptions
	var source string
	c := &cobra.Command{
		Use:   "decide <id>",
		Short: "Answer a thread in the operator's place, as the delegate flai serve started and no other",
		Long: `Answers a thread in the operator's place (ADR-0433). Only the delegate runs it, in a session flai serve started as the delegate: FLAI_ROLE is decide and FLAI_STARTED_BY is flai-serve. Every other session is refused before the thread is read. The operator answers with flai thread reply or flai thread confirm, and an agent asks or recommends on the thread.

Give --confirm to make the pending recommendation the answer, or --answer to give one, which overrules the pending recommendation if there is one. Either way the thread is answered, as the operator's own answer makes it.

The entry is written as "delegate (decision)", whoever FLAI_AGENT names, with the verdict, the classes, the choice, the recommendation it overrules, the options passed over, the reason, and the source, or that it rests on none. With --json each entry carries them as decision. A decision writes no digest entry.

--class names every class the decision is of: ` + strings.Join(manifest.DelegateClassNames(), ", ") + `. On a waiver ask flai sets the class itself. A class that is off under roles.delegate.permissions in system-flow.yaml, read at each decision, refuses it.

Nothing is written when a decision is refused. That is so as well on a resolved thread, one the operator answered since the agent that asked last wrote on it, one the delegate opened, recommended on, or decided already, and a permission prompt, whose agent waits for a write to be allowed; for a source that does not exist; and for a text with the shape of a secret.`,
		Example: `  flai thread decide TH-0012 --confirm --verdict "Build the CLI first." --class scope --reason "The dashboard reads what it writes." --source "design/system/overview.md#Delivery sequence"
  flai thread decide TH-0013 --answer "Retry once, then file an issue." --verdict "One retry." --class routine --passed-over "Retry until it passes" --reason "A second failure is no longer chance."`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := mcpserver.RefuseDecision(mcpserver.SessionFromEnv(), args[0]); err != nil {
				return err
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			if opt.Source, err = threads.ParseSource(source); err != nil {
				return err
			}
			th, err := threads.Decide(repo, args[0], opt, a.now())
			if err != nil {
				return err
			}
			if err := a.afterThread(repo, th); err != nil {
				return err
			}
			return a.printAnswered(repo, th, nil)
		},
	}
	c.Flags().BoolVar(&opt.Confirm, "confirm", false, "make the pending recommendation the answer; give this or --answer")
	c.Flags().StringVar(&opt.Answer, "answer", "", "the delegate's own answer, in place of the pending recommendation if there is one; give this or --confirm")
	c.Flags().StringVar(&opt.Verdict, "verdict", "", "what was decided, in one line")
	c.Flags().StringArrayVar(&opt.Classes, "class", nil, "a class the decision is of; give it once for each that fits")
	c.Flags().StringArrayVar(&opt.PassedOver, "passed-over", nil, "an option not taken; give it once for each")
	c.Flags().StringVar(&opt.Reason, "reason", "", "why this and not another option")
	c.Flags().StringVar(&source, "source", "", "what the decision rests on, <path>[#<heading>]: a file in the repository and a heading in it")
	return c
}
