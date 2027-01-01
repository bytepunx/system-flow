package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/formulas"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// newManifestCmd groups the commands that change system-flow.yaml's
// strategic agents' settings (S-0229, ADR-0039) and the project's agent
// image's layer and build arguments (S-0839).
func newManifestCmd(a *app) *cobra.Command {
	c := &cobra.Command{
		Use:   "manifest",
		Short: "Change the strategic agents' settings and the agent image in system-flow.yaml",
		Long: `The strategic agents' settings live in system-flow.yaml: what the orchestrator
may do (orchestration.permissions), how it orders the ready column and when a
release is due (orchestration.policy, orchestration.release), and the planner's
and the analyzer's agents and schedules (planning, analysis). The project's
agent image lives there too: the Dockerfile flai builds over the harness's
image (agent.image.layer) and its build arguments (agent.image.args). flai
manifest set writes them, checked as flai check checks them; the dashboard's
settings panels run it.`,
		Example: `  flai manifest set orchestration.permissions.promote_to_ready=true
  flai manifest set planning.replan=agent planning.schedule='0 6 * * 1-5'
  flai manifest set agent.image.args.GO_VERSION=1.26.0`,
	}
	c.AddCommand(newManifestSetCmd(a))
	return c
}

func newManifestSetCmd(a *app) *cobra.Command {
	var unset, trailers []string
	var autocommit bool
	c := &cobra.Command{
		Use:   "set <key>=<value>...",
		Short: "Write the strategic agents' settings and the agent image's layer and build arguments, each checked, or refuse with the field and the reason",
		Long: `Write each key=value into its block of system-flow.yaml, and remove each
--unset key so that its default applies, keeping every other key, the order,
and the comments. The keys:

` + settingsHelp() + `

A boolean is true or false; a number is written as digits, a count a whole
one; a duration is a Go duration such as 168h; a cron expression has five
fields in UTC, or is daily; an interval is how often, of a minute or more, such
as 30m, 2h, 1d, or 1w; a span is a part of every day, HH:MM-HH:MM in 24-hour
time on the host's clock, past midnight when it ends before it starts, such as
22:00-07:00; an agent is JSON, such as
{"harness":"claude-code","model":"claude-sonnet-5","config":{"effort":"medium"}},
and {} unsets it. agent.image.layer is the path of a Dockerfile from the
repository root, and agent.image.args.<NAME> the value of its ARG <NAME>, one
literal line, written as text even when it reads as a number, such as 1.20.
An argument named BASE is refused, since flai sets BASE to the harness's
image, and an argument needs the layer. Unsetting the last argument removes
args, and unsetting the layer with no argument left removes image.
A key of roles.delegate.permissions is a class of decision the delegate makes
for the operator (ADR-0433), with what it covers beside it. Each is on unless it
is false: true removes the key, as --unset does, and false leaves threads of the
class with the operator. No other role has them, and the delegate has no other
permission.
planning.currency is not among them: changing it re-denominates every amount
on the items, so it is edited by hand.

The comment on a key's own line is kept. In tests and kluster.components,
which are lists, a tier's or a component's comments stay with it as long as
its name is in the list, wherever it moves: those after a value, on a line of
their own inside it, and on a line of their own above it. Removing a tier, or
renaming it, removes its comments with it. A comment above the first tier with
a blank line after it heads the list and stays at its top, and one below the
last tier, no deeper than its dash, stays at the end.

An agent's comments stay with each key still in it, its config's and its
roles' among them, and those of a removed key stay where it was. A command of
the kluster: block keeps its layout: in a block list, an argument a line, the
comments of each argument still in it stay with it, and those of a removed
one go above the command's key; one in brackets is written on one line when
it changes, with the comments inside it above its key. A value given as it is
leaves its lines as they are.

The manifest is checked whole, as it would be after the change, as flai check
checks it. A key outside the list, a value not of its key's kind, or a problem
the result would have is refused with the field and the reason, such as
orchestration.release.value: -1 is not an amount of zero or more, and nothing
is written. So is an option or a role in an agent the change touches that the
agent's harness would refuse at a start; the exit status is 1, as for a
workflow rule's refusal. With --json a refusal is
{"refused": [{"field": ..., "reason": ...}]} on standard output, and a change
{"set": [{"key": ..., "value": ...}], "unset": [...]}, with "commit" when it was
committed.

The change is committed, system-flow.yaml alone, only with --autocommit and
unless the project sets dashboard.autocommit: false.`,
		Example: `  flai manifest set orchestration.permissions.promote_to_ready=true orchestration.policy=wsjf
  flai manifest set orchestration.release.policy=threshold orchestration.release.value=500
  flai manifest set planning.agent='{"model":"claude-sonnet-5"}' --unset planning.schedule
  flai manifest set orchestration.schedule=2h orchestration.quiet_hours=22:00-07:00
  flai manifest set analysis.schedule=daily --autocommit --json
  flai manifest set agent.image.layer=images/agent/Dockerfile agent.image.args.GO_VERSION=1.26.0
  flai manifest set --unset agent.image.args.PNPM_VERSION
  flai manifest set roles.delegate.permissions.spend=false`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && len(unset) == 0 {
				return fmt.Errorf("nothing to change: give key=value to set, or --unset key, such as flai manifest set planning.replan=agent")
			}
			var set []manifest.Assignment
			var malformed []manifest.Problem
			for _, arg := range args {
				k, v, ok := strings.Cut(arg, "=")
				if !ok {
					malformed = append(malformed, manifest.Problem{Field: strings.TrimSpace(arg), Reason: "is not key=value; write one such as planning.replan=agent, or --unset the key"})
					continue
				}
				set = append(set, manifest.Assignment{Key: strings.TrimSpace(k), Value: v})
			}
			if len(malformed) > 0 {
				return a.refusedSettings(&manifest.RefusedError{Problems: malformed})
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			if problems, err := analysisFormulaProblems(repo.Root, repo.Manifest.Layout["design"], set); err != nil {
				return err
			} else if len(problems) > 0 {
				return a.refusedSettings(&manifest.RefusedError{Problems: problems})
			}
			err = a.refusedAgents(repo, set, unset)
			if err == nil {
				err = manifest.WriteSettings(filepath.Join(repo.Root, manifest.File), set, unset)
			}
			if err != nil {
				var refused *manifest.RefusedError
				if errors.As(err, &refused) {
					return a.refusedSettings(refused)
				}
				return err
			}
			keys := make([]string, 0, len(set)+len(unset))
			for _, s := range set {
				keys = append(keys, s.Key)
			}
			keys = append(keys, unset...)
			commit := a.commitManifest(repo, autocommit, "chore: change the manifest's settings: "+strings.Join(keys, ", "), trailers)
			return a.printSettingsChange(set, unset, commit)
		},
	}
	c.Flags().StringArrayVar(&unset, "unset", nil, "remove a key, so that its default applies (repeatable)")
	c.Flags().BoolVar(&autocommit, "autocommit", false, "commit system-flow.yaml on its own, unless dashboard.autocommit is false")
	c.Flags().StringArrayVar(&trailers, "trailer", nil, "a trailer line for the commit (repeatable)")
	return c
}

// analysisFormulaProblems are the ways an analysis.formula among set falls
// short of the formula files under the design folder design, as flai check's
// manifest.analysis reports them (S-0692): none when set does not name the
// key, or names it with a value the manifest's own validation refuses.
func analysisFormulaProblems(root, design string, set []manifest.Assignment) ([]manifest.Problem, error) {
	const key = "analysis.formula"
	name := ""
	for _, s := range set {
		if s.Key == key {
			name = strings.TrimSpace(s.Value)
		}
	}
	if name == "" || len((manifest.Analysis{Formula: name}).Errors()) > 0 {
		return nil, nil // WriteSettings refuses what the manifest's validation does, with its reason
	}
	list, parsed, err := formulas.Load(root, design)
	if err != nil {
		return nil, err
	}
	var out []manifest.Problem
	for _, msg := range formulas.AnalysisFormulaErrors(list, parsed, design, name) {
		reason := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(msg, key), ":"))
		out = append(out, manifest.Problem{Field: key, Reason: reason})
	}
	return out, nil
}

// refusedAgents refuses the edit of set and unset for what its harness
// refuses of each agent block it touches, by the block's key or one below it
// such as agent.enabled, in the manifest as it would be (ADR-0417 § 2): a
// *manifest.RefusedError with the block's key as each field, and a reason that
// begins with the key of what is refused. An edit WriteSettings would refuse
// is refused with its reason.
func (a *app) refusedAgents(repo *workitem.Repo, set []manifest.Assignment, unset []string) error {
	data, err := os.ReadFile(filepath.Join(repo.Root, manifest.File))
	if err != nil {
		return err
	}
	next, err := manifest.EditSettings(data, set, unset)
	if err != nil {
		return err
	}
	var m manifest.Manifest
	if err := yaml.Unmarshal(next, &m); err != nil {
		return fmt.Errorf("read %s as it would be after the change: %w", manifest.File, err)
	}
	touched := slices.Clone(unset)
	for _, s := range set {
		if strings.HasSuffix(s.Key, ".enabled") && s.Value == "false" {
			continue // an agent that cannot start can always be turned off
		}
		touched = append(touched, s.Key)
	}
	types := a.adapterTypes(repo)
	var problems []manifest.Problem
	for _, k := range m.KeyedAgents() {
		goOn := "leave it out"
		if !slices.Contains(touched, k.Key) {
			if !slices.ContainsFunc(touched, func(key string) bool { return strings.HasPrefix(key, k.Key+".") }) {
				continue
			}
			goOn = "the agent holds it already: remove it there first"
		}
		for _, r := range harness.RefusedIn(m, k.Key, types) {
			problems = append(problems, manifest.Problem{Field: k.Key, Reason: fmt.Sprintf("%s (%s)", r.In(k.Key), goOn)})
		}
	}
	if len(problems) > 0 {
		return &manifest.RefusedError{Problems: problems}
	}
	return nil
}

// settingsHelp lists the catalog's keys for the command's help, each with
// its kind, its values, and its default, then the agent image's keys and the
// delegate's two times and its classes, each with what it covers.
func settingsHelp() string {
	var b strings.Builder
	for i, s := range manifest.Settings() {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "  %s (%s", s.Key, s.Kind)
		if s.Whole {
			b.WriteString(", whole")
		}
		if s.Kind == manifest.KindChoice {
			fmt.Fprintf(&b, ": %s", strings.Join(s.Values, ", "))
		}
		if s.Default != "" {
			fmt.Fprintf(&b, "; default %s", s.Default)
		}
		b.WriteString(")")
	}
	b.WriteString("\n  agent.image.layer (text: a Dockerfile's path, such as images/agent/Dockerfile)")
	b.WriteString("\n  agent.image.args.<NAME> (text: the layer's ARG <NAME>, such as GO_VERSION; not BASE)")
	for _, leaf := range []string{"schedule", "after"} {
		if s, ok := manifest.SettingFor("roles." + manifest.DelegateRole + "." + leaf); ok {
			fmt.Fprintf(&b, "\n  %s (%s; default %s)", s.Key, s.Kind, s.Default)
		}
	}
	for _, c := range manifest.DelegateClasses {
		fmt.Fprintf(&b, "\n  %s (boolean; default true: %s)", manifest.DelegateClassKey(c.Name), c.Covers)
	}
	return b.String()
}

// refusedSettings prints a refusal of flai manifest set, with --json as
// {"refused": [{field, reason}]}, and exits 1 as a workflow rule's refusal
// does, its message beginning rule:.
func (a *app) refusedSettings(r *manifest.RefusedError) error {
	if a.jsonOut {
		_ = a.printJSON(map[string]any{"refused": r.Problems})
	} else {
		for _, p := range r.Problems {
			fmt.Fprintln(a.out, p.String())
		}
	}
	return &exitError{code: 1, msg: "rule: " + r.Error()}
}

// printSettingsChange says what flai manifest set wrote, and the commit
// when there is one.
func (a *app) printSettingsChange(set []manifest.Assignment, unset []string, commit string) error {
	if a.jsonOut {
		if set == nil {
			set = []manifest.Assignment{}
		}
		out := map[string]any{"set": set, "unset": nonNil(unset)}
		if commit != "" {
			out["commit"] = commit
		}
		return a.printJSON(out)
	}
	for _, s := range set {
		fmt.Fprintf(a.out, "set %s = %s\n", s.Key, s.Value)
	}
	for _, k := range unset {
		fmt.Fprintf(a.out, "unset %s\n", k)
	}
	if commit != "" {
		fmt.Fprintf(a.out, "committed %s\n", commit)
	}
	return nil
}
