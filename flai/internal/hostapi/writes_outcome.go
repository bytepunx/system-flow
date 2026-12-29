package hostapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/perf"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// writing counts the dashboard writes running in this process now, each a
// flai command, or a dev server starting (S-0438), that a restart of flai
// serve would cut (ADR-0158).
var writing atomic.Int64

// WritesRunning is how many dashboard writes run in this process now.
func WritesRunning() int { return int(writing.Load()) }

func (h Host) record(e Entry) {
	if h.Record != nil {
		h.Record(e)
	}
}

// notEnabled refuses a host action the operator has not enabled for which,
// a project, and says what enables it: the command in a shell, as enable,
// which older dashboards read, and the action that turns it on, served for
// the project at root (ADR-0402 § 2), or for a host action kept to a shell,
// the operators guide's reason instead (offerTurnOn).
func notEnabled(host Host, root, action, which string) *channel.Error {
	return servedRefusal(&channel.Error{Code: Disabled,
		Message: fmt.Sprintf("the host action %q is not enabled for %s. On the host, in the project, run: %s", action, which, EnableCommand(action)),
		Data:    offerTurnOn(action, map[string]any{"action": action, "enable": EnableCommand(action)})}, host, root)
}

// notEnabledEverywhere refuses a setting kept for every project on the host
// while the host action is not enabled for every project (S-0105), with what
// notEnabled carries and hostwide true.
func notEnabledEverywhere(host Host, root, action string) *channel.Error {
	return servedRefusal(&channel.Error{Code: Disabled,
		Message: fmt.Sprintf("this setting is kept for every project on the host, so the host action %q must be enabled for every project. On the host run: %s", action, EnableEverywhere(action)),
		Data:    offerTurnOn(action, map[string]any{"action": action, "enable": EnableEverywhere(action), "hostwide": true})}, host, root)
}

// shellGuide is the operators guide's section on the steps kept to a shell.
const shellGuide = actions.ShellGuide

// shellReasons are the host actions no dashboard turns on, settings and
// shellOnly, each with the guide's reason, word for word, under What you
// still do in a shell. A test holds them to the guide and to shellOnly.
var shellReasons = map[string]string{
	ActionSettings:    "It is your consent, given on the host, for the dashboard to change host actions and the manifest, whose commands run on your machine as you. A dashboard switch to turn it on would make the dashboard token alone worth a shell on the host, and only a shell turns it off, so that a stolen token cannot keep itself in",
	ActionAutoApprove: actions.ShellAutoApprove.Reason,
	ActionAutoUpgrade: "It replaces the flai binary on your machine without asking",
	ActionAutoPublish: "Both are kept outside the workflow. The board's Publish is how accepted work reaches the remote",
}

// offerTurnOn is data, a refusal's for the host action that is off, with
// what turns it on: the action settings.action with it, unserved, or, for a
// host action kept to a shell, no action and the guide's reason, as reason,
// with the guide's section, as guide. data is changed and returned.
func offerTurnOn(action string, data map[string]any) map[string]any {
	if reason, shell := shellReasons[action]; shell {
		data["reason"], data["guide"] = reason, shellGuide
		return data
	}
	data["actions"] = []actions.Action{actions.TurnOn(action)}
	return data
}

// publishArgs is publish.run's command line, before --json: flai release
// --pending, never forced. publishExits are its exit codes that carry a
// payload: 3 is a remote with newer release tags (S-0174) or one that moved
// (ADR-0067), a conflict; 5 is a tier of the suites verify_at.publish names
// that failed or could not be run, with nothing applied, tagged, or pushed
// (ADR-0312 §6), Refused with flai's message, which names the suite, the
// tier, and the log, and its publish_suites as data.
var (
	publishArgs  = []string{"release", "--pending"}
	publishExits = map[int]int{3: Conflict, 5: Refused}
)

// orchestratorPublishArgs is the Publisher's command line, before --json:
// publish.run's with --require-pending (ADR-0316 §2), so that a publish
// another publish outran says which release covers each component, in
// covered_by, with the exit publishCovered. publish.run's own is unchanged
// (ADR-0316 §6).
var orchestratorPublishArgs = append(slices.Clone(publishArgs), "--require-pending")

// publishCovered is flai release --pending --require-pending's exit when it
// found nothing pending, another publish having released it: it changed
// nothing and its answer names covered_by, so the Publisher reads it as an
// answer, not a refusal.
const publishCovered = 2

// Publisher publishes as publish.run does, for a caller that is not a
// dashboard: the orchestrator's MCP tool release_publish (S-0222). It runs
// flai release --pending, with --require-pending (ADR-0316 §2), under the
// same push host action, reads its answer the same way, and journals the run
// as publish.run's are, with who asked as its By and why in its Detail, so
// that a release the orchestrator cut is told apart from the operator's.
type Publisher struct {
	// Run runs flai; nil runs this executable (ExecRunner).
	Run Runner
	// Now is the journal's clock; nil is time.Now.
	Now  func() time.Time
	Host Host
}

// Publish runs flai release --pending --require-pending in p's folder on
// by's word, for the reason why, and journals it under method. While the
// push host action is off it runs nothing and refuses with Disabled; when
// flai refuses with exit 3 the refusal is a Conflict, and with exit 5, a
// failed suite, Refused, each with flai's message, as publish.run's are.
// Exit 2, nothing pending because another publish released it, is no
// refusal: the answer is flai's, naming covered_by, and nothing changed.
func (pb Publisher) Publish(ctx context.Context, p channel.Project, method, by, why string) (Written, *channel.Error) {
	run, now := pb.Run, pb.Now
	if run == nil {
		run = ExecRunner
	}
	if now == nil {
		now = time.Now
	}
	entry := Entry{At: now().UTC().Format(time.RFC3339), Action: ActionPush, Method: method, Project: p.Key, Root: p.Root, By: by}
	if !pb.Host.enabled(ActionPush, p.Root) {
		entry.Outcome, entry.Detail = "disabled", why
		pb.Host.record(entry)
		return Written{}, notEnabled(pb.Host, p.Root, ActionPush, "this project")
	}
	done := perf.Track(ctx, perf.Exec("flai", orchestratorPublishArgs))
	ran, err := run(ctx, Run{Dir: p.Root, Args: withJSON(orchestratorPublishArgs)})
	itemsChanged(p.Root, p.Root)
	done()
	if err == nil && ran.Exit == publishCovered {
		ran.Exit = 0 // its answer, covered_by, is on standard output
	}
	res, e := outcome(ran, err, publishExits)
	e = servedRefusal(e, pb.Host, p.Root)
	entry.Outcome, entry.Detail = describe(res, e)
	if why != "" {
		entry.Detail = why + ": " + entry.Detail
	}
	pb.Host.record(entry)
	if e != nil {
		return Written{}, e
	}
	return res.(Written), nil
}

// Accepter accepts as accept.run accepts for the orchestrator, for a caller
// that is not a dashboard: the orchestrator's MCP tool accept (ADR-0278). It
// runs this host's flai accept --by orchestrator, so that the acceptance
// reads the host's configuration, its merge-queue and forge host actions
// among them, wherever the orchestrator runs. It builds the command line as
// accept.run builds the orchestrator's, refuses it as accept.run does while
// accept_reviews or, under pull-request acceptance, the forge host action is
// off, and journals each acceptance with who asked as its By. A dry run only
// reads, so it is not journaled. It also asks, for the orchestrator's MCP tool
// resolve, for a story's rebase and resolve with flai accept --resolve --by
// orchestrator (ADR-0331).
type Accepter struct {
	// Run runs flai; nil runs this executable (ExecRunner).
	Run Runner
	// Now is the journal's clock; nil is time.Now.
	Now  func() time.Time
	Host Host
}

// AcceptArgs is the command line and standard input of the orchestrator's
// acceptance of id in p, before --json: with dryRun, flai accept id --by
// orchestrator --dry-run, with verified and evidence when given, which only
// previews; otherwise accept.run's for by orchestrator, verified, and
// evidence. It refuses, before flai runs, an ID that is not an item's, a
// verified that is not a commit's name, and an acceptance while p's
// accept_reviews is off.
func AcceptArgs(p channel.Project, id, verified, evidence string, dryRun bool) ([]string, string, *channel.Error) {
	if !dryRun {
		raw, err := json.Marshal(map[string]string{"id": id, "by": workitem.ActivityOrchestrator, "verified": verified, "evidence": evidence})
		if err != nil {
			return nil, "", failed(err)
		}
		return itemWriteSpecs()["accept.run"].build(p, raw)
	}
	if e := needID(id); e != nil {
		return nil, "", e
	}
	args, stdin := []string{"accept", id, "--by=" + workitem.ActivityOrchestrator, "--dry-run"}, ""
	if verified != "" {
		if !commitName.MatchString(verified) {
			return nil, "", bad("verified is the commit the orchestrator's verifier passed, in hex: %q is not one", verified)
		}
		args = append(args, "--verified="+verified)
	}
	if strings.TrimSpace(evidence) != "" {
		args, stdin = append(args, "--evidence=-"), evidence
	}
	return args, stdin, nil
}

// Accept runs the orchestrator's acceptance of id in p's folder, or with
// dryRun its preview, on by's word, and journals an acceptance under method.
// Under pull-request acceptance, while the forge host action is off, it runs
// nothing and refuses with Disabled, as accept.run does. flai's refusal for
// lint the fix left or a rebase it sent back (exit 4) is Refused with its
// data; any other refusal is flai's message.
func (ac Accepter) Accept(ctx context.Context, p channel.Project, method, by, id, verified, evidence string, dryRun bool) (Written, *channel.Error) {
	run, now := ac.Run, ac.Now
	if run == nil {
		run = ExecRunner
	}
	if now == nil {
		now = time.Now
	}
	args, stdin, e := AcceptArgs(p, id, verified, evidence, dryRun)
	if e != nil {
		return Written{}, e
	}
	entry := Entry{At: now().UTC().Format(time.RFC3339), Action: ActionOrchestrate, Method: method, Project: p.Key, Root: p.Root, By: by}
	if action := forgeAcceptance(p); action != "" && !dryRun {
		entry.Action = action
		if !ac.Host.enabled(action, p.Root) {
			entry.Outcome, entry.Detail = "disabled", "accept "+id
			ac.Host.record(entry)
			return Written{}, notEnabled(ac.Host, p.Root, action, "this project")
		}
	}
	done := perf.Track(ctx, perf.Exec("flai", args))
	ran, err := run(ctx, Run{Dir: p.Root, Args: withJSON(args), Stdin: stdin})
	if !dryRun {
		itemsChanged(p.Root, p.Root)
	}
	done()
	res, e := outcome(ran, err, map[int]int{4: Refused})
	e = servedRefusal(e, ac.Host, p.Root)
	if !dryRun {
		entry.Outcome, entry.Detail = "done", "accepted "+id
		if e != nil {
			entry.Outcome, entry.Detail = "failed", e.Message
		}
		ac.Host.record(entry)
	}
	if e != nil {
		return Written{}, e
	}
	return res.(Written), nil
}

// ResolveArgs is the command line of the orchestrator's request that flai
// serve rebase and resolve story id in p, before --json: flai accept id
// --resolve --by orchestrator (ADR-0331). It refuses, before flai runs, an ID
// that is not an item's, and the request while p's accept_reviews is off.
func ResolveArgs(p channel.Project, id string) ([]string, *channel.Error) {
	if e := needID(id); e != nil {
		return nil, e
	}
	if e := orchestratorResolves(p, id); e != nil {
		return nil, e
	}
	return []string{"accept", id, "--resolve", "--by=" + workitem.ActivityOrchestrator}, nil
}

// orchestratorResolves refuses the orchestrator's rebase and resolve of id
// while p's orchestration.permissions.accept_reviews is off, as
// orchestratorAccepts refuses its acceptance (ADR-0331).
func orchestratorResolves(p channel.Project, id string) *channel.Error {
	m, err := manifest.Load(filepath.Join(p.Root, manifest.File))
	if err != nil {
		return &channel.Error{Code: Rule, Message: fmt.Sprintf("cannot read the project's manifest to check orchestration.permissions.%s, so the orchestrator asks for no rebase and resolve of %s: %v", manifest.PermitAcceptReviews, id, err)}
	}
	if err := (&workitem.Repo{Manifest: m}).OrchestratorPermits(manifest.PermitAcceptReviews, "asks for a story's rebase and resolve", id); err != nil {
		return &channel.Error{Code: Rule, Message: err.Error()}
	}
	return nil
}

// Resolve runs the orchestrator's request that flai serve rebase and resolve
// story id in p's folder, flai accept id --resolve --by orchestrator, on by's
// word, and journals it under method (ADR-0331). flai answers at once with
// the job; its refusal (exit 4), of a story not in review, one nothing or not
// its verify holds, or a request flai serve does not take, is Refused with
// its data, and any other refusal is flai's message.
func (ac Accepter) Resolve(ctx context.Context, p channel.Project, method, by, id string) (Written, *channel.Error) {
	run, now := ac.Run, ac.Now
	if run == nil {
		run = ExecRunner
	}
	if now == nil {
		now = time.Now
	}
	args, e := ResolveArgs(p, id)
	if e != nil {
		return Written{}, e
	}
	entry := Entry{At: now().UTC().Format(time.RFC3339), Action: ActionOrchestrate, Method: method, Project: p.Key, Root: p.Root, By: by}
	done := perf.Track(ctx, perf.Exec("flai", args))
	ran, err := run(ctx, Run{Dir: p.Root, Args: withJSON(args)})
	done()
	res, e := outcome(ran, err, map[int]int{4: Refused})
	e = servedRefusal(e, ac.Host, p.Root)
	entry.Outcome, entry.Detail = "done", "asked for the rebase and resolve of "+id
	if e != nil {
		entry.Outcome, entry.Detail = "failed", e.Message
	}
	ac.Host.record(entry)
	if e != nil {
		return Written{}, e
	}
	return res.(Written), nil
}

// describe says in a line what became of a host action, for the journal:
// what flai release --pending pushed and published, or why not, with the
// release covered_by names when another publish had released it. A refusal of
// flai's, such as a publish a failed suite stopped before anything was
// applied, is "refused", apart from a conflict or any other failure, which is
// "failed", and from a host action not enabled, which is "disabled".
func describe(res any, err *channel.Error) (outcome, detail string) {
	if err != nil && err.Code == Refused {
		return "refused", err.Message
	}
	if err != nil {
		return "failed", err.Message
	}
	w, _ := res.(Written)
	var said struct {
		Pushed    bool     `json:"pushed"`
		PushError string   `json:"push_error"`
		Reason    string   `json:"reason"`
		Tags      []string `json:"tags"`
		Published []string `json:"published"`
		CoveredBy []struct {
			Component string `json:"component"`
			Version   string `json:"version"`
			Tag       string `json:"tag"`
		} `json:"covered_by"`
	}
	_ = json.Unmarshal(w.Data, &said)
	switch {
	case said.PushError != "":
		return "failed", "not pushed: " + said.PushError
	case !said.Pushed:
		detail = "nothing pushed: " + orElse(said.Reason, "nothing was pending")
		var covered []string
		for _, c := range said.CoveredBy {
			switch {
			case c.Tag != "":
				covered = append(covered, c.Tag)
			case c.Version != "":
				covered = append(covered, c.Component+" "+c.Version)
			}
		}
		if len(covered) > 0 {
			detail += "; covered by " + strings.Join(covered, ", ")
		}
		return "done", detail
	}
	detail = "pushed"
	if len(said.Tags) > 0 {
		detail += " with tags " + strings.Join(said.Tags, ", ")
	}
	if len(said.Published) > 0 {
		detail += "; published " + strings.Join(said.Published, ", ")
	}
	return "done", detail
}

func orElse(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// outcome reads what flai said: JSON on standard output, warnings and the
// fatal message among the log events, and exit codes that carry a payload.
// missingItem is what flai says when an ID names nothing: workitem's
// "<ID> not found", possibly wrapped by the command that looked it up.
var missingItem = regexp.MustCompile(`(^|[ :])[EST]-\d+ not found$`)

// notADraft refuses, as a rule, what flai edit --no-draft answered
// unchanged: the story was not a draft (S-0201). flai edit leaves any edit to
// what is already there unchanged; finalizing is an act the dashboard reports.
func notADraft(w Written) *channel.Error {
	var res struct {
		ID        string `json:"id"`
		Unchanged bool   `json:"unchanged"`
	}
	_ = json.Unmarshal(w.Data, &res) // an answer that is not the edit's result is not "unchanged"
	if !res.Unchanged {
		return nil
	}
	return &channel.Error{Code: Rule, Message: fmt.Sprintf("%s is not a draft: there is nothing to finalize (someone may have finalized it meanwhile; reload the story)", res.ID)}
}

func outcome(ran Ran, err error, exits map[int]int) (any, *channel.Error) {
	if err != nil {
		return nil, failed(err)
	}
	var warnings []string
	fatal := ""
	var fatalActions any
	var fatalStep actions.ShellStep
	for _, ev := range ran.Events {
		switch ev["level"] {
		case "WARN":
			warnings = append(warnings, str(ev["detail"], str(ev["msg"], "")))
		case "FATAL":
			fatal = str(ev["err"], str(ev["msg"], ""))
			fatalActions = ev["actions"]
			fatalStep = actions.ShellStep{Reason: str(ev["reason"], ""), Guide: str(ev["guide"], "")}
		}
	}
	if warnings == nil {
		warnings = []string{}
	}
	if ran.Exit != 0 {
		if fatal == "" {
			fatal = fmt.Sprintf("flai exited with %d", ran.Exit)
		}
		if code, ok := exits[ran.Exit]; ok {
			var data map[string]any
			_ = json.Unmarshal(ran.Stdout, &data)
			// flai wraps the payload as {conflict: {...}} or {refused: {...}}; the caller gets it flat.
			for _, k := range []string{"conflict", "refused"} {
				if inner, ok := data[k].(map[string]any); ok {
					data = inner
				}
			}
			// The actions the refusal names and those of the fatal event
			// reach the caller as one list, which the host API serves (ADR-0402 § 2).
			if acts := emittedActions(data["actions"], fatalActions); len(acts) > 0 {
				if data == nil {
					data = map[string]any{}
				}
				data["actions"] = acts
			}
			data = withShellStep(data, fatalStep)
			msg := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(fatal, "conflict: "), "refused: "), "rule: ")
			return nil, &channel.Error{Code: code, Message: msg, Data: data}
		}
		data := refusalData(emittedActions(fatalActions), fatalStep)
		if strings.HasPrefix(fatal, "rule:") {
			return nil, &channel.Error{Code: Rule, Message: strings.TrimSpace(strings.TrimPrefix(fatal, "rule:")), Data: data}
		}
		// A write aimed at an item that is not there is the caller's mistake,
		// as it is for a read: 404, not a failure of flai's (S-0077; until
		// then it answered 500). The command runs as a process, so its words
		// are all there is to go by; a test holds them to workitem's.
		if missingItem.MatchString(fatal) {
			return nil, &channel.Error{Code: NotFound, Message: fatal, Data: data}
		}
		return nil, &channel.Error{Code: channel.CodeInternal, Message: fatal, Data: data}
	}
	data := json.RawMessage("null")
	if trimmed := bytes.TrimSpace(ran.Stdout); len(trimmed) > 0 {
		if !json.Valid(trimmed) {
			return nil, &channel.Error{Code: channel.CodeInternal, Message: "flai returned output that is not JSON"}
		}
		data = trimmed
	}
	return Written{Data: data, Warnings: warnings, stderr: stderrOf(ran)}, nil
}

// stderrMax bounds the command's standard error a Written keeps.
const stderrMax = 4000

// stderrOf is the text of ran's log events, each event's err, else its
// detail, else its message, one a line, cut to its last stderrMax bytes on a
// whole character.
func stderrOf(ran Ran) string {
	var b strings.Builder
	for _, ev := range ran.Events {
		line := str(ev["err"], str(ev["detail"], str(ev["msg"], "")))
		if line == "" {
			continue
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	s := strings.TrimRight(b.String(), "\n")
	if len(s) <= stderrMax {
		return s
	}
	cut := len(s) - stderrMax
	for cut < len(s) && !utf8.RuneStart(s[cut]) {
		cut++
	}
	return s[cut:]
}

// emittedActions are the actions in lists, each an action list as flai wrote
// it or as it decoded from JSON, in order and each once; a list that does not
// decode as actions adds none, and keys an action does not have drop.
func emittedActions(lists ...any) []actions.Action {
	var out []actions.Action
	seen := map[string]bool{}
	for _, list := range lists {
		if list == nil {
			continue
		}
		raw, err := json.Marshal(list)
		if err != nil {
			continue
		}
		var acts []actions.Action
		if json.Unmarshal(raw, &acts) != nil {
			continue
		}
		for _, a := range acts {
			key, _ := json.Marshal(a)
			if a.Method == "" || seen[string(key)] {
				continue
			}
			seen[string(key)] = true
			out = append(out, a)
		}
	}
	return out
}

// actionsData is a refusal's data holding only acts, or nil when there are none.
func actionsData(acts []actions.Action) any {
	return refusalData(acts, actions.ShellStep{})
}

// refusalData is a refusal's data holding only acts and step, or nil when
// there are neither.
func refusalData(acts []actions.Action, step actions.ShellStep) any {
	var data map[string]any
	if len(acts) > 0 {
		data = map[string]any{"actions": acts}
	}
	if data = withShellStep(data, step); data == nil {
		return nil
	}
	return data
}

// withShellStep is data, a refusal's, with step's reason and guide, as
// offerTurnOn gives them; data as it was for a step without both, and for
// data that has a reason or a guide of its own, since the dashboard reads a
// reason beside a guide as the guide's.
func withShellStep(data map[string]any, step actions.ShellStep) map[string]any {
	if step.Reason == "" || step.Guide == "" || data["reason"] != nil || data["guide"] != nil {
		return data
	}
	if data == nil {
		data = map[string]any{}
	}
	data["reason"], data["guide"] = step.Reason, step.Guide
	return data
}

// serveActions are acts as the host API serves them for the project at root
// (ADR-0402 § 1): each with the host action its method's spec names, and
// whether host has it on; a method whose spec names none but needs one in
// some projects, as accept.run needs forge under pull-request acceptance, is
// served with the one it needs at root. An action whose method is not a
// write the dashboard may call is served disabled, with no host action.
func serveActions(host Host, root string, acts []actions.Action) []ServedAction {
	out := make([]ServedAction, 0, len(acts))
	for _, a := range acts {
		sp, write := writeSpec(a.Method)
		action := sp.action
		if write && action == "" && sp.needs != nil {
			action = sp.needs(channel.Project{Root: root})
		}
		out = append(out, ServedAction{Action: a, HostAction: action,
			Enabled: write && (action == "" || host.enabled(action, root))})
	}
	return out
}

// ServeActions are acts, as flai recorded them, as the host API serves them
// for the project at root: serveActions, for what Host's own functions answer
// with, such as Agent's state (S-1072). Only h's Enabled is asked.
func (h Host) ServeActions(root string, acts []actions.Action) []ServedAction {
	return serveActions(h, root, acts)
}

// servedRefusal is e with the actions its data names, as a command emitted
// them or as another refusal served them, served for the project at root; e
// itself when its data is not an object or names no actions. Data that is a
// struct, such as a *mergequeue.Refusal, whose JSON object names actions
// becomes that object, kept key for key, as refusalWith makes it; a struct
// that names none stays as it was. e is not changed.
func servedRefusal(e *channel.Error, host Host, root string) *channel.Error {
	if e == nil || e.Data == nil {
		return e
	}
	data, ok := e.Data.(map[string]any)
	if !ok {
		raw, err := json.Marshal(e.Data)
		if err != nil || json.Unmarshal(raw, &data) != nil {
			return e
		}
	}
	if data["actions"] == nil {
		return e
	}
	served := *e
	served.Data = withServed(data, serveActions(host, root, emittedActions(data["actions"])))
	return &served
}

// refusalWith is the host API's own refusal e with acts added to the actions
// its data names, all served for the project at root (ADR-0402 § 2): its data
// becomes an object, kept key for key, created when e has none. A refusal
// whose data does not encode as an object, or no acts, is e as it was. e is
// not changed.
func refusalWith(e *channel.Error, host Host, root string, acts ...actions.Action) *channel.Error {
	if e == nil || len(acts) == 0 {
		return e
	}
	data, ok := e.Data.(map[string]any)
	if !ok && e.Data != nil {
		raw, err := json.Marshal(e.Data)
		if err != nil || json.Unmarshal(raw, &data) != nil || data == nil {
			return e
		}
	}
	all := emittedActions(data["actions"], acts)
	with := *e
	with.Data = withServed(data, serveActions(host, root, all))
	return &with
}

// withServed is a copy of data with served as its actions.
func withServed(data map[string]any, served []ServedAction) map[string]any {
	out := make(map[string]any, len(data)+1)
	for k, v := range data {
		out[k] = v
	}
	out["actions"] = served
	return out
}

// agentArgs are the flags that give a story's agent (S-0103), each value
// checked for shape first, since it becomes a command line argument; an
// agent's provider, retired (ADR-0369), is refused, and an empty one is none.
func agentArgs(a *manifest.Agent) ([]string, *channel.Error) {
	if a.IsZero() {
		return nil, nil
	}
	if err := a.Validate(); err != nil {
		return nil, bad("%s", err)
	}
	if err := manifest.RetiredProvider("agent.provider", a.Harness, a.Provider); err != nil {
		return nil, bad("%s", err)
	}
	var args []string
	if a.Harness != "" {
		args = append(args, "--harness="+a.Harness)
	}
	if a.Model != "" {
		args = append(args, "--model="+a.Model)
	}
	for _, k := range a.ConfigKeys() {
		if strings.TrimSpace(a.Config[k]) == "" {
			return nil, bad("agent config %s has no value", k)
		}
		args = append(args, "--agent-config="+k+"="+a.Config[k])
	}
	roles, e := roleArgs(a)
	return append(args, roles...), e
}

// roleArgs are the flags that give an agent's roles (S-0189), which flai
// agent set, flai story new, and flai edit take alike.
func roleArgs(a *manifest.Agent) ([]string, *channel.Error) {
	var args []string
	for _, n := range a.RoleNames() {
		r := a.Roles[n]
		if r.Harness != "" {
			args = append(args, "--role-harness="+n+"="+r.Harness)
		}
		if r.Model != "" {
			args = append(args, "--role-model="+n+"="+r.Model)
		}
		for _, k := range r.ConfigKeys() {
			if strings.TrimSpace(r.Config[k]) == "" {
				return nil, bad("agent role %s config %s has no value", n, k)
			}
			args = append(args, "--role-config="+n+"."+k+"="+r.Config[k])
		}
	}
	return args, nil
}
