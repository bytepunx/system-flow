package preview

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/agreement"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/protected"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// What a story's branch may change that holds its acceptance for the
// operator: a path Claude Code protects, unless the delegate agreed to it
// (ADR-0106, ADR-0433 §7), the workflow file (ADR-0301 §7), and the delegate's
// settings (ADR-0433 §7, TH-1835).

// operatorsOnly is what the commit that is to land changes of these.
type operatorsOnly struct {
	protected    []string // the paths Claude Code protects
	workflowFile string   // the workflow file, "" when it stays as it is
	// settings are the keys under roles.delegate that change, and settingsErr
	// is why that cannot be told.
	settings    []string
	settingsErr error
	// agreed is the agreement to the protected paths while it stands.
	agreed *agreement.Standing
	// askable says that the delegate may be asked to agree, and lacks why no
	// agreement stands then, with what to do about it.
	askable bool
	lacks   string
	// agreedErr is why it cannot be told whether an agreement stands.
	agreedErr error
}

// any reports whether anything is left that not everyone may accept.
func (o *operatorsOnly) any() bool {
	return len(o.protected) > 0 || o.workflowFile != "" || o.holdsSettings()
}

// holdsSettings reports whether the delegate's settings hold the story: they
// change, or nobody can tell.
func (o *operatorsOnly) holdsSettings() bool { return len(o.settings) > 0 || o.settingsErr != nil }

// landingCommit is the commit an acceptance of it would land: the one the
// batch or the lane verified, as res has it, and otherwise the head of the
// story's branch, by its full name.
func landingCommit(it *workitem.Item, opts AcceptOptions, res *Acceptance) string {
	if opts.landsVerified() && res.Verified != "" {
		return res.Verified
	}
	return "refs/heads/" + storygit.Branch(it.ID)
}

// readOperatorsOnly reads what the acceptance of it changes that only the
// operator accepts, with prot and wf as the branch's diff has them, and
// whether the delegate's agreement stands for commit, the one that is to land.
// It keeps nothing: each acceptance, enqueue, and landing reads it again.
func readOperatorsOnly(r execx.Runner, repo *workitem.Repo, it *workitem.Item, opts AcceptOptions, prot []string, wf, commit string, log *slog.Logger) *operatorsOnly {
	o := &operatorsOnly{protected: prot, workflowFile: wf}
	if it.Type != workitem.Story {
		return o
	}
	o.settings, o.settingsErr = storygit.DelegateSettingsChanged(r, repo, it.ID, commit)
	if o.settingsErr != nil {
		log.Warn("the delegate's settings cannot be compared, so only the operator accepts the story", "component", "accept", "story", it.ID, "err", o.settingsErr)
	}
	if len(o.protected) > 0 {
		o.readAgreement(r, repo, it.ID, commit, opts)
		if o.agreedErr != nil {
			log.Warn("no agreement of the delegate's counts, since it cannot be read", "component", "accept", "story", it.ID, "err", o.agreedErr)
		}
	}
	return o
}

// readAgreement fills in what the delegate agreed to, and when nothing stands,
// whether it may be asked.
func (o *operatorsOnly) readAgreement(r execx.Runner, repo *workitem.Repo, story, commit string, opts AcceptOptions) {
	if opts.DelegateOn == nil {
		return
	}
	on, err := opts.DelegateOn()
	if err != nil {
		o.agreedErr = fmt.Errorf("cannot tell whether the host action %s is on, so it counts as off: %w", threads.Delegate, err)
		return
	}
	if !on {
		return
	}
	s, err := agreement.Of(r, repo, story, commit, on)
	switch {
	case err != nil:
		o.agreedErr = err
		return
	case s.Stands():
		o.agreed = s
		if o.workflowFile == "" {
			// the branch's diff has paths from the repository's root, which the
			// project may be a folder of
			o.workflowFile = s.WorkflowFile
		}
		return
	}
	off, err := agreement.RequestOff(repo, on)
	if err != nil {
		o.agreedErr = err
		return
	}
	if len(off) > 0 {
		return
	}
	switch err := agreement.Askable(r, repo, story, commit); {
	case agreement.OperatorsAlone(err):
		return
	case err != nil:
		o.agreedErr = err
		return
	}
	o.askable, o.lacks = true, s.Why+"; "+nextAfter(s)
}

// nextAfter is what to do about an agreement that does not stand.
func nextAfter(s *agreement.Standing) string {
	const ask = "with thread_open and ask_acceptance, or flai thread new --ask-acceptance"
	switch s.State {
	case agreement.Undecided:
		return "wait for its decision on " + s.Thread
	case agreement.NotAsked:
		return "ask for it on a thread on the story, " + ask
	case agreement.Declined:
		return "once the branch is changed as it says, ask again on a new thread, " + ask
	}
	return "ask again on a new thread, " + ask
}

// orchestratorHeld are the blockers of the orchestrator's acceptance of it for
// what only the operator accepts. An agreement that stands lifts the one on
// protected paths and no other.
func (o *operatorsOnly) orchestratorHeld(repo *workitem.Repo, it *workitem.Item) []Blocker {
	branch, who := storygit.Branch(it.ID), operatorsOf(repo, it)
	var out []Blocker
	add := func(code, format string, args ...any) {
		out = append(out, Blocker{Code: code, Message: fmt.Sprintf(format, args...)})
	}
	prot := strings.Join(o.protected, ", ")
	switch {
	case len(o.protected) == 0 || o.agreed != nil:
	case o.askable:
		add(BlockProtectedPaths, "%s changes paths Claude Code protects, %s, so the operator (%s) accepts %s, or the orchestrator once the delegate agreed, and no agreement stands: %s (ADR-0433 §7)", branch, prot, who, it.ID, o.lacks)
	default:
		unread := ""
		if o.agreedErr != nil {
			unread = "; " + o.agreedErr.Error()
		}
		add(BlockProtectedPaths, "%s changes paths Claude Code protects, %s, so only the operator (%s) accepts %s, whatever the orchestrator judges (ADR-0106)%s", branch, prot, who, it.ID, unread)
	}
	if o.workflowFile != "" {
		add(BlockWorkflowFile, "%s changes the workflow file %s, which is code the operator runs, so only the operator (%s) accepts %s, never the orchestrator or the merge queue, whatever the orchestrator judges (ADR-0301 §7)", branch, o.workflowFile, who, it.ID)
	}
	if o.settingsErr != nil {
		add(BlockDelegateSettings, "only the operator (%s) accepts %s until it can be told whether %s changes the delegate's settings: %v (ADR-0433 §7)", who, it.ID, branch, o.settingsErr)
	} else if len(o.settings) > 0 {
		add(BlockDelegateSettings, "%s changes the delegate's settings in %s, %s, so only the operator (%s) accepts %s, whatever the orchestrator judges and the delegate agreed to (ADR-0433 §7)", branch, manifest.File, strings.Join(o.settings, ", "), who, it.ID)
	}
	return out
}

// fill sets in res what the preview says of o, and adds to res.Blockers the
// refusal of by, for each, when they are not the operator of it: an agreement
// is for the orchestrator's acceptance alone, which has blockers of its own.
func (o *operatorsOnly) fill(repo *workitem.Repo, it *workitem.Item, by string, opts AcceptOptions, res *Acceptance) {
	res.Agreement, res.DelegateSettings, res.WorkflowFile = o.agreed, o.settings, o.workflowFile
	if !o.any() {
		return
	}
	who := operatorsOf(repo, it)
	res.OperatorOnly = o.sentence(who, it.ID)
	if opts.Orchestrator || isOperator(repo, it, by) {
		return
	}
	if len(o.protected) > 0 {
		res.Blockers = append(res.Blockers, fmt.Sprintf("only the operator (%s) accepts %s, not %s: its branch changes paths Claude Code protects, %s; the operator reads them in the diff and accepts it (ADR-0106)", who, it.ID, by, strings.Join(o.protected, ", ")))
	}
	if o.workflowFile != "" {
		res.Blockers = append(res.Blockers, fmt.Sprintf("only the operator (%s) accepts %s, not %s: its branch changes the workflow file %s, which is code the operator runs; the operator reads it in the diff and accepts it, never the orchestrator or the merge queue (ADR-0301 §7)", who, it.ID, by, o.workflowFile))
	}
	if o.settingsErr != nil {
		res.Blockers = append(res.Blockers, fmt.Sprintf("only the operator (%s) accepts %s, not %s, until it can be told whether its branch changes the delegate's settings: %v (ADR-0433 §7)", who, it.ID, by, o.settingsErr))
	} else if len(o.settings) > 0 {
		res.Blockers = append(res.Blockers, fmt.Sprintf("only the operator (%s) accepts %s, not %s: its branch changes the delegate's settings in %s, %s; the operator reads them in the diff and accepts it (ADR-0433 §7)", who, it.ID, by, manifest.File, strings.Join(o.settings, ", ")))
	}
}

// RefuseLanding refuses the acceptance of story it by by with opts for what
// commit, the head its branch was rebased to and the one about to land,
// changes that only the operator accepts, or nil. The preview judged the
// branch before the rebase, which can take in main's change of the same file,
// and a commit may have been added since (ADR-0433 §7). The operator accepts
// whatever it changes, so nothing is read for them.
func RefuseLanding(r execx.Runner, repo *workitem.Repo, it *workitem.Item, by string, opts AcceptOptions, commit string, log *slog.Logger) error {
	if it.Type != workitem.Story || !opts.Orchestrator && isOperator(repo, it, by) {
		return nil
	}
	res := &Acceptance{ID: it.ID}
	diff, err := storygit.StoryDiff(r, repo, it.ID)
	if err != nil {
		return fmt.Errorf("%s is not merged: cannot read what its rebased branch changes to check it for paths Claude Code protects: %w", it.ID, err)
	}
	changed := changedPaths(diff)
	wf := workflow.Rel(repo.Manifest.Layout["design"])
	if !slices.Contains(changed, wf) {
		wf = ""
	}
	held := readOperatorsOnly(r, repo, it, opts, protected.Changed(changed), wf, commit, log)
	held.fill(repo, it, by, opts, res)
	if opts.Orchestrator {
		for _, b := range held.orchestratorHeld(repo, it) {
			res.Blockers = append(res.Blockers, b.Message)
		}
	}
	if len(res.Blockers) > 0 {
		return fmt.Errorf("%s is not merged, and its branch is rebased onto the main branch: %s", it.ID, strings.Join(res.Blockers, "; "))
	}
	return nil
}

// sentence says who accepts story, whose operator is who, and why not
// everyone, "" when the orchestrator may accept it as it stands.
func (o *operatorsOnly) sentence(who, story string) string {
	var why []string
	if o.workflowFile != "" {
		why = append(why, fmt.Sprintf("the workflow file %s (ADR-0301 §7)", o.workflowFile))
	}
	if len(o.settings) > 0 {
		why = append(why, fmt.Sprintf("the delegate's settings %s in %s (ADR-0433 §7)", strings.Join(o.settings, ", "), manifest.File))
	}
	alone := len(why) > 0 || o.settingsErr != nil
	if len(o.protected) > 0 && o.agreed == nil {
		// last, since flai accept --dry-run lists the files after it
		why = append(why, "paths Claude Code protects")
	}
	if len(why) == 0 && !alone {
		return ""
	}
	said := ""
	if len(why) > 0 {
		said = "its branch changes " + listed(why)
	}
	if o.settingsErr != nil {
		unread := "flai cannot tell whether its branch changes the delegate's settings (ADR-0433 §7)"
		if said != "" {
			unread += ", and " + said
		}
		said = unread
	}
	if o.askable && !alone {
		return fmt.Sprintf("the operator (%s) accepts %s, or the orchestrator once the delegate agreed: %s", who, story, said)
	}
	return fmt.Sprintf("only the operator (%s) accepts %s: %s", who, story, said)
}

// listed joins parts for a sentence.
func listed(parts []string) string {
	if n := len(parts); n > 2 {
		return strings.Join(parts[:n-1], ", ") + ", and " + parts[n-1]
	}
	return strings.Join(parts, " and ")
}

// operators are who accept a story whose branch changes a path Claude Code
// protects (ADR-0106), the workflow file (ADR-0301 §7), or the delegate's
// settings (ADR-0433 §7): its owner and the project's owner, those named, each
// once, as ADR-0097 names who answers a permission thread. None means anyone
// but the orchestrator and the delegate.
func operators(repo *workitem.Repo, it *workitem.Item) []string {
	var who []string
	for _, name := range []string{it.Owner, repo.Manifest.Owner} {
		if name != "" && !slices.Contains(who, name) {
			who = append(who, name)
		}
	}
	return who
}

// isOperator says whether by is the operator of it: never the orchestrator,
// nor the delegate, which decides and accepts nothing itself (ADR-0433).
func isOperator(repo *workitem.Repo, it *workitem.Item, by string) bool {
	who := operators(repo, it)
	return !workitem.IsOrchestrator(by) && by != threads.Delegate && (len(who) == 0 || slices.Contains(who, by))
}

// operatorsOf names the operator of it for a sentence: the names, or who
// may accept when it and the project name no owner.
func operatorsOf(repo *workitem.Repo, it *workitem.Item) string {
	if who := operators(repo, it); len(who) > 0 {
		return strings.Join(who, " or ")
	}
	return fmt.Sprintf("anyone but the orchestrator, as neither %s nor the project names an owner", it.ID)
}

// ChangesWorkflowFile reports whether story id's branch changes the
// project's workflow file, which only the operator accepts and the merge
// queue never lands (ADR-0301 §7). A branch whose diff cannot be read
// reports false: the acceptance's own read of it blocks then.
func ChangesWorkflowFile(r execx.Runner, repo *workitem.Repo, id string) bool {
	diff, err := storygit.StoryDiff(r, repo, id)
	if err != nil {
		return false
	}
	return slices.Contains(changedPaths(diff), workflow.Rel(repo.Manifest.Layout["design"]))
}
