package guard

import (
	"cmp"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A role a project defines in a role file under the design folder's
// workflows/roles is held to that file (S-0416, ADR-0207 §5): the reads every
// sub-agent has, and each MCP tool, flai command, and file edit its file
// lists, under the condition an entry names and, for an entry under a
// permissions entry, while the operator's setting is on. An entry flai check
// reports as roles.grant, such as one that reaches a call no setting allows,
// is never granted. A role whose file is missing or does not parse reads and
// is refused the rest.
//
// The planner, the orchestrator, the analyzer, the curator, and the
// assistant are held to their role files the same way, or, when the project
// has none, to flai's baseline copy of it; the first four's rules in Go only
// word a refusal as before the files held them, and the assistant, held to
// its file from the start, has none (ADR-0373 § 5). Nor have the merger and
// the delegate, held to their files in the same way.

// RoleAssist is the assistant's role, as what runs its turn sets it in
// FLAI_ROLE (ADR-0373 § 5).
const RoleAssist = "assist"

// RoleMerge is the merger's role, as flai serve sets it in FLAI_ROLE when a
// template upgrade session starts (ADR-0398 §4), or a story's rebase stops
// on conflicts (ADR-0400 §3). Its role file holds it to edits under the
// session's worktree and to flai upgrade status and resolve, and every
// refusal tells it how to record a block instead.
const RoleMerge = "merge"

// RoleDecide is the delegate's role, as flai serve sets it in FLAI_ROLE when
// threads that await the operator, or its schedule, start it (ADR-0433 §2).
// Its role file lets it read, decide a thread, log what it found, file or
// count an issue, and make a draft story of one, and every refusal leaves the
// thread to the operator.
const RoleDecide = "decide"

// MergeStoryEnv names the story whose rebase merge the merger's run
// settles, as flai serve sets it beside FLAI_ROLE=merge (ADR-0400 §3); unset
// for its run on a template upgrade session. With it set, the guard holds
// the run to the conflicting paths of that story's current round in its
// worktree, read from the merge in the main checkout, and to --story with
// that story on flai upgrade resolve and block.
const MergeStoryEnv = "FLAI_MERGE_STORY"

// StoryWorktrees is the folder below the main checkout that holds the
// stories' worktrees, one <story>/ each, which the merger's role file names
// among its files: the guard narrows it to the conflicting paths of the
// story its run was started for, and refuses it all to its run on a
// template upgrade session (ADR-0400 §3).
const StoryWorktrees = ".flai-cache/worktrees"

// DefinedRole says whether role is one a project's role file defines, which
// the guard holds to the file: neither "", nor the planner's, the
// orchestrator's, the analyzer's, or the curator's, nor the verb of the
// story's agent or its sub-agents, which no role file takes. The assistant's,
// the merger's, and the delegate's are, as well as built-in roles
// (BuiltInFromFile), so that each is held to its own name and named by its
// file's name, as a defined role is, while flai's baseline file holds it when
// the project has none of its own.
func DefinedRole(role string) bool {
	switch role {
	case "", RolePlan, RoleOrchestrate, RoleAnalyze, RoleCurate:
		return false
	}
	return !slices.Contains(roles.ReservedRoles, role)
}

// explains are the built-in roles held to their role file, each with the
// rule in Go that words a refusal of the file's as the role was refused
// before the file held it, the zero Verdict when that rule would allow the
// call. The orchestrator's names the call and the permission that would
// allow it, which flai guard logs in its activity document. The assistant's,
// the merger's, and the delegate's allow every call, so that their files word
// each of their refusals (ADR-0373 § 5, ADR-0398 §4, ADR-0433 §3).
var explains = map[string]func(Guard, Call) Verdict{
	RolePlan:        worded(Guard.plan),
	RoleOrchestrate: Guard.orchestrate,
	RoleAnalyze:     worded(Guard.analyze),
	RoleCurate:      worded(Guard.curate),
	RoleAssist:      func(Guard, Call) Verdict { return Verdict{} },
	RoleMerge:       func(Guard, Call) Verdict { return Verdict{} },
	RoleDecide:      func(Guard, Call) Verdict { return Verdict{} },
}

// worded is a rule that words a refusal as a plain one, a Verdict that names
// no call.
func worded(rule func(Guard, Call) string) func(Guard, Call) Verdict {
	return func(g Guard, c Call) Verdict { return deny(rule(g, c)) }
}

// BuiltInFromFile says whether role is a built-in role the guard holds to its
// role file: the planner's, the orchestrator's, the analyzer's, the
// curator's, the assistant's, the merger's, or the delegate's.
func BuiltInFromFile(role string) bool {
	_, ok := explains[role]
	return ok
}

// HeldByFile says whether the guard holds role's own calls to a role file:
// a defined role's or a built-in one's.
func HeldByFile(role string) bool { return DefinedRole(role) || BuiltInFromFile(role) }

// costFlags are the flags of flai edit that set or clear a cost of delay
// input, which ungated-edit leaves out; a value it lets through.
var costFlags = append(slices.Clone(costInputFlags), "--clear-cost-of-delay")

// askOperatorOnRole ends a defined role's refusal, tellOperator the
// assistant's, whose operator reads its answer, leaveOpen the merger's, which
// opens no thread and leaves to the operator what it cannot settle, and
// leaveThread the delegate's, which opens none either and logs what it left;
// fixesRoleFile ends any while its file cannot hold it.
const (
	askOperatorOnRole = "Ask the operator with thread_open on the item if it needs doing"
	tellOperator      = "Tell the operator in your answer what you could not do, and do not work around it"
	leaveOpen         = "Edit only files in the upgrade session's worktree, never under .claude/ or .mcp.json, and record each block with flai upgrade resolve <path> <block> --note \"<how>\", or, when only the operator can settle it, with --open --note \"<why>\"; answer a block's conversation with flai upgrade block <path> <block> --say \"<reply>\"; restoring and approving a block, and committing, approving, finishing, and abandoning the session, are the operator's, so do not work around it"
	leaveOpenStory    = "Edit only the round's conflicting paths in %[1]s's worktree, never under .claude/ or .mcp.json, and record each block with flai upgrade resolve --story %[1]s <path> <block> --note \"<how>\", or, when only the operator can settle it, with --open --note \"<why>\"; answer a block's conversation with flai upgrade block --story %[1]s <path> <block> --say \"<reply>\"; restoring and approving a block are the operator's, and flai stages the files and the story's sync continues the rebase, so stage, commit, continue, and abort nothing, and do not work around it"
	leaveThread       = "Leave the thread to the operator, say so with activity_log, and do not work around it"
	fixesRoleFile     = "Say so in your final summary, for the operator to fix the role file"
)

// held is a defined role as the guard holds it: its file, the lines of the
// entries flai check reports as roles.grant, and why the file cannot hold
// it, "" when it can.
type held struct {
	g       Guard
	file    roles.Role
	banned  map[int]bool
	problem string
	// line is the command line a Shell call runs, "" for any other
	line string
	// texts are the line and each script it gives a shell, as the rules meet
	// them, for the delegate's line and nil for any other
	texts *[]string
	// away is where the assistant's or the delegate's line runs flai, nil for
	// any other role
	away *elsewhere
}

// baselineRoles are flai's baseline role files by their verb, parsed once,
// since flai embeds their text. They hold nothing of a project: baselineFor
// gives each the path it has under a project's design folder. Every call
// shares their lists, so nothing may write to one.
var baselineRoles = sync.OnceValue(func() map[string]roles.Role {
	out := map[string]roles.Role{}
	for _, r := range roles.Baseline("") {
		out[r.Role] = r
	}
	return out
})

// baselineFor is flai's baseline file of the role whose verb is role, as
// roles.BaselineFor gives it under the design folder design, without parsing
// it again; its lists are baselineRoles' own, to read only.
func baselineFor(design, role string) (roles.Role, bool) {
	r, ok := baselineRoles()[role]
	if ok {
		r.Path = path.Join(roles.Dir(design), path.Base(r.Path))
	}
	return r, ok
}

// roleHeld is the role, by its verb, as g holds it: from RoleFile, else, for
// a built-in role, from flai's baseline file of it, or, while RoleProblem is
// set or there is no file, a file that lists nothing, named after the role.
func (g Guard) roleHeld(role string) held {
	g.Design = g.designFolder()
	file := g.RoleFile
	h := held{g: g, file: roles.Role{Name: role, Role: role}, problem: g.RoleProblem}
	if BuiltInFromFile(role) {
		base, _ := baselineFor(g.Design, role)
		h.file.Name = base.Name
		if file == nil {
			file = &base
		}
	}
	switch {
	case h.problem != "":
	case file == nil:
		h.problem = fmt.Sprintf("no role file defines the role %s; run flai check", role)
	default:
		h.file, h.banned = *file, map[int]bool{}
		for _, p := range roles.Validate([]roles.Role{h.file}, g.Design, roles.Vocabulary{Workflow: g.Workflow}) {
			if p.Code == roles.CodeGrant {
				h.banned[p.Line] = true
			}
		}
	}
	return h
}

// designFolder is the design folder, for {design} in a role file's files:
// Design, else the parent of Reports, the analyzer's reports folder, the
// design folder's analysis/, when it is given; "" when neither is.
func (g Guard) designFolder() string {
	if g.Design != "" || g.Reports == "" {
		return g.Design
	}
	return path.Dir(strings.TrimSuffix(g.Reports, "/"))
}

// asRole decides on the own call of a session whose role a role file
// defines, or of a built-in role's, held to its file: a refusal of the
// file's is worded by the built-in role's rule in Go when that rule refuses
// the call too, and by the file otherwise or for a flai formula run, naming
// the call and the setting that would allow it. A command line whose flai and
// git commands pass is held to the folders the file lets the role edit, as
// its Edit and Write are (S-0920, ADR-0351), or, for the assistant, to its
// permission to run commands that write (S-0972).
func (g Guard) asRole(c Call) Verdict {
	h := g.roleHeld(c.Role)
	var call, what, why, needs string
	// formula says the refused command is a flai formula run, which a
	// built-in role's rule in Go knows nothing of (S-0423), and wrote that it
	// writes a file the role's file refuses it, which none of those rules
	// judges (S-0920)
	formula, wrote := false, false
	switch c.Kind {
	case FlaiTool:
		if slices.Contains(MCPReads, c.Tool) && (c.Role != RoleDecide || c.Tool != testTool) {
			return Verdict{}
		}
		call, what = toolCall(c), toolDoes(c)
		why, needs = h.tool(c.Tool, c.Args)
	case Shell:
		h.line = c.Command
		if h.file.Role == RoleAssist || h.file.Role == RoleDecide {
			h.away, h.texts = &elsewhere{g: g}, &[]string{c.Command}
			h.away.enter(c.Command)
		}
		r := h.rules()
		judged := r.flai
		r.flai = func(cmd, sub string, rest []string) (string, string) {
			why, needs := judged(cmd, sub, rest)
			formula = why != "" && cmd == "formula" && sub == "run"
			return why, needs
		}
		for _, words := range arguments(c.Command) {
			if why, needs = g.refuse(words, r); why != "" {
				call = strings.Join(words, " ")
				what = fmt.Sprintf("run %q", call)
				break
			}
		}
		if why == "" && h.file.Role == RoleDecide {
			if _, why = g.madeIn(*h.texts); why != "" {
				call = c.Command
				what = fmt.Sprintf("run %q", call)
			}
		}
		if why == "" {
			call, what, why, needs = h.shellWrite(c.Command)
			wrote = why != ""
		}
	case FileWrite:
		call, what = strings.TrimSpace(c.Name+" "+c.Path), fmt.Sprintf("use %s on %s", c.Name, cmp.Or(c.Path, "no file"))
		why = h.edit(c.Path)
	}
	if why == "" {
		return Verdict{}
	}
	// S-0423: the file words a refusal of a formula run, naming the formulas
	// it lets the role run or the setting that would allow it, as the
	// orchestrator's publish under orchestration.permissions.publish
	if explain, ok := explains[c.Role]; ok && h.problem == "" && !formula && !wrote {
		if v := explain(g, c); v.Outcome != Allow {
			return v
		}
	}
	return h.refused(call, what, why, needs)
}

// shellWrite is the first simple command of a command line that writes a file
// the role's file refuses it, as edit judges a file a file tool writes, said
// as the call and what it does, with why (S-0920, ADR-0351). Every file it
// writes but those under the temporary folder is judged, as lineReader finds
// them, a relative one from the project's root; and code the guard cannot
// read, or cannot tell what it writes or starts, is refused (ADR-0414). All
// are "" when the file refuses none. A permissions entry with writes: true opens every file while
// its setting is on, but those closed names, and needs is its setting while
// it is off (S-0972).
func (h held) shellWrite(line string) (call, what, why, needs string) {
	on, setting := h.granted(func(p roles.Permission) bool { return p.Writes })
	links := false
	reader := lineReader{g: h.g, scripts: h.file.Role != RoleAssist}
	for _, s := range parse(line) {
		call = strings.Join(s.words, " ")
		what = fmt.Sprintf("run %q", call)
		e := reader.read(s)
		if on {
			links = links || makesLink(s)
			if file := h.g.closed(s, e, links); file != "" {
				return call, what, "this writes, or changes to, " + leads(file) + ", and " + closedToShell, ""
			}
			continue
		}
		for _, file := range e.files {
			if temporary(file) {
				continue
			}
			switch why := h.edit(file); {
			case why == "":
			case setting != "":
				return call, what, "this writes " + leads(file) + ", which needs " + setting + ", " + h.isOff(setting), setting
			default:
				return call, what, "this writes " + leads(file) + ", and " + why, ""
			}
		}
		switch {
		case e.unread == "":
		case setting != "":
			return call, what, e.unread + "; as it stands it needs " + setting + ", " + h.isOff(setting), setting
		default:
			return call, what, e.unread, ""
		}
	}
	return "", "", "", ""
}

// refused is the role's refusal of call, said as what, for why; needs is the
// setting that would allow it, "" when none would. While the file cannot
// hold the role, why is the file's problem.
func (h held) refused(call, what, why, needs string) Verdict {
	end, source := askOperatorOnRole, "ADR-0207"
	switch h.file.Role {
	case RoleAssist:
		end, source = tellOperator, "ADR-0373"
		if needs != "" {
			end = asksAssistant(needs)
		}
	case RoleMerge:
		end, source = leaveOpen, "ADR-0398"
		if m := h.g.Merge; m != nil {
			end, source = fmt.Sprintf(leaveOpenStory, m.Story), "ADR-0400"
		}
	case RoleDecide:
		end, source = leaveThread, "ADR-0433"
	}
	if h.file.Path != "" {
		source = h.file.Path + ", " + source
	}
	if h.problem != "" {
		why, needs, end = h.problem, "", fixesRoleFile
	}
	return Verdict{Outcome: Deny, Call: call, Needs: needs, Reason: fmt.Sprintf("the role %s cannot %s: %s. %s (%s).", h.file.Name, what, why, end, source)}
}

// toolCall is a flai tool's call in one line, as the orchestrator's
// refusals write it.
func toolCall(c Call) string {
	in := c.Args
	call := strings.Join(strings.Fields(strings.Join([]string{c.Tool, in.ID, in.Story, in.To}, " ")), " ")
	if in.Recommendation {
		call += " recommendation"
	}
	if cites(in.Source) {
		call += " source " + strings.TrimSpace(in.Source)
	}
	return call
}

// toolDoes is what a flai tool's call does, said after "cannot".
func toolDoes(c Call) string {
	if c.Tool == "item_move" {
		return fmt.Sprintf("move %s to %s", c.Args.ID, c.Args.To)
	}
	return "call " + c.Tool
}

// entry is a call entry of a role file, with the setting of the permissions
// entry it stands under, "" for one under none.
type entry struct {
	call    roles.Call
	setting string
}

// entries are the file's call entries in tools, or in commands, its
// permissions' among them, but those it never grants: one flai check reports
// as roles.grant, or one that reaches a call no setting allows.
func (h held) entries(commands bool) []entry {
	var out []entry
	add := func(es []roles.Call, setting string) {
		for _, e := range es {
			if _, never := roles.Forbids(e.Call, e.When, h.file); !never && !h.banned[e.Line] {
				out = append(out, entry{e, setting})
			}
		}
	}
	pick := func(tools, cmds []roles.Call) []roles.Call {
		if commands {
			return cmds
		}
		return tools
	}
	add(pick(h.file.Tools, h.file.Commands), "")
	for _, p := range h.file.Permissions {
		if !h.banned[p.Line] {
			add(pick(p.Tools, p.Commands), p.Setting)
		}
	}
	return out
}

// setting is the permissions a setting names and whether it is on: "" is
// none, and on; one is on only while it is the role's own and the operator
// has it on, the orchestrator's in Permissions and another role's in
// RolePermissions, or allowed the assistant its permission for the message.
func (h held) setting(s string) (manifest.Permissions, bool) {
	if s == "" {
		return manifest.Permissions{}, true
	}
	perm, owner, ok := roles.ParseSetting(s)
	switch {
	case !ok || owner == "" || owner != h.file.Name:
		return manifest.Permissions{}, false
	case owner == roles.Orchestrator:
		return h.g.Permissions, h.g.Permissions.Allows(perm)
	}
	return h.g.RolePermissions, h.g.RolePermissions.Allows(perm) || h.allowed(perm)
}

// judge says why the entries refuse a call, and the setting that would allow
// it; both "" when one allows it. An entry that names the call, as names
// says, allows it while its setting is on and its condition, if it names
// one, qualifies the entry and holds, as holds says of the entry under the
// setting's permission, perm, "" for an entry under none, and its
// permissions.
func (h held) judge(es []entry, names func(string) bool, holds func(e roles.Call, perm string, p manifest.Permissions) bool) (why, needs string) {
	var offs, unmet []string
	for _, e := range es {
		if !names(e.call.Call) {
			continue
		}
		cond, known := roles.Condition(e.call.When)
		if e.call.When != "" && (!known || !cond.Qualifies(e.call.Call)) {
			continue
		}
		p, on := h.setting(e.setting)
		perm, _, _ := roles.ParseSetting(e.setting)
		met := e.call.When == "" || holds(e.call, perm, p)
		switch {
		case met && on:
			return "", ""
		case met:
			offs = append(offs, e.setting)
		case !slices.Contains(unmet, underText(e.call, cond)):
			unmet = append(unmet, underText(e.call, cond))
		}
	}
	switch {
	case len(offs) > 0:
		return "it needs " + offs[0] + ", " + h.isOff(offs[0]), offs[0]
	case len(unmet) > 0:
		return "it may make it only under " + strings.Join(unmet, ", or "), ""
	}
	return noSuchCall, ""
}

// isOff says that setting, one that would allow a call, is off. A role's own,
// roles.<name>.permissions.<p>, it says is off in the manifest the guard read
// it from, or off as the project's manifest could not be read while the
// guard has no root, so that a refusal shows at once a manifest other than
// the one the operator turned it on in (I-0500); the orchestrator's
// orchestration.permissions it says as before.
func (h held) isOff(setting string) string {
	switch _, owner, _ := roles.ParseSetting(setting); {
	case owner == "" || owner == roles.Orchestrator:
		return "which is off"
	case h.g.Root == "":
		return "which is off, as the project's manifest could not be read"
	}
	return "which is off in " + filepath.Join(h.g.Root, manifest.File)
}

// underText is the condition cond of the call entry e as a refusal names it:
// its when as the file writes it and what it allows, a move into the state a
// to condition names for that one (ADR-0304 §4).
func underText(e roles.Call, cond roles.Cond) string {
	allows := cond.Allows
	if cond.Name == roles.CondTo {
		allows = "a move to " + e.To + " and nowhere else"
	}
	return fmt.Sprintf("%s (%s)", e.WhenText(), allows)
}

// tool says why the role's file refuses a flai tool with its arguments, and
// the setting that would allow it; both "" when it allows it. The delegate's
// issue tools are allowed only without story and commit (mainIssues).
func (h held) tool(tool string, in Args) (why, needs string) {
	why, needs = h.judge(h.entries(false),
		func(call string) bool { return call == tool },
		func(e roles.Call, perm string, p manifest.Permissions) bool { return h.toolHolds(e, perm, p, tool, in) })
	if why == "" && h.file.Role == RoleDecide && strings.HasPrefix(tool, "issue_") && (in.Story != "" || in.Commit) {
		return mainIssues + "; call it without story and commit", ""
	}
	return why, needs
}

// delegatesRead is why a sub-agent of the delegate's writes no file and no
// ADR, which another session's sub-agent may.
const delegatesRead = "the delegate's sub-agents read and write nothing, since the delegate edits no file (ADR-0433)"

// mainIssues is why the delegate's issue calls name no story, commit nothing,
// and stay in this project: with a story they commit on its branch and widen
// its touches, which are its agent's (ADR-0433 §3).
const mainIssues = "it files and counts issues, and drafts a story of one, in this project's main checkout alone, and commits nothing and touches no story's branch"

// issueFlags are the flags of flai issue new, bump, and story that reach past
// that, and which the delegate's commands leave out.
var issueFlags = []string{"--story", "--commit", "--autocommit", "--upstream"}

// offMainIssue says why the delegate may not run flai issue new, bump, or
// story with the words after flai, rest, or "" when it may: it gives none of
// issueFlags, and the line changes to no other folder than the main
// checkout's root, since flai writes in the project of the folder it runs in.
func (h held) offMainIssue(rest []string) string {
	if slices.ContainsFunc(issueFlags, func(f string) bool { return named(rest, f) }) {
		return mainIssues + "; run it without " + strings.Join(issueFlags[:3], ", ") + ", and " + issueFlags[3]
	}
	return h.inMain(mainIssues, "tools issue_new, issue_bump, and issue_story")
}

// ownThreads is why the delegate's flai thread decide runs in the main
// checkout's root: in another folder it would decide a thread of the project
// that folder lies in.
const ownThreads = "it decides the threads of this project alone"

// ownPreferences is why the delegate's flai preference add runs there too.
const ownPreferences = "it adds to the preferences of this project's operator alone"

// inMain says why the delegate's line may not run flai where the rule why
// holds it to the main checkout's root, or "" when it runs there; tools names
// the flai MCP tools that do the same, "" for none.
func (h held) inMain(why, tools string) string {
	switch {
	case h.g.Root == "" && tools == "":
		return why + ", and the guard cannot read this project, and so not where the line runs; leave it, and say in your log what you would add"
	case h.g.Root == "":
		return why + ", and the guard cannot read this project, and so not where the line runs; use the flai MCP " + tools
	case h.leavesRoot():
		return fmt.Sprintf("%s, and the line may run in another folder, such as a story's worktree; run it on a line that changes no folder but begins with cd %s &&", why, h.g.Root)
	}
	return ""
}

// delegateForm is why the delegate and its sub-agents may not run a flai
// command in a form that writes, although the guard takes the command for a
// read.
const delegateForm = "this form of it writes, and the delegate writes nothing but its decisions, its log, its issues, and their drafts (ADR-0433); run flai check without --fix and --record-issues, flai verify as flai verify S-nnnn --last, and flai test as flai test --manual, each with --json or no other flag, and put the flag that has a command only read, such as --evaluate, right after the command, with no word the shell expands"

// delegateConfig is why they give flai no configuration or identity of their
// own: flai makes the file --config or FLAI_CONFIG names when there is none,
// and writes as the agent FLAI_AGENT names.
const delegateConfig = "the line has flai run on another configuration, or as somebody else, than the session it was started in; leave out --config, every FLAI_ variable it sets or clears, HOME, and env -i, from a title or a note too"

// setsFlai matches a line that sets or clears one of flai's variables, that
// names HOME other than to read it, or that has env clear it: flai finds its
// configuration below HOME, and in the working folder without one.
var setsFlai = regexp.MustCompile(`\bFLAI_\w+\+?=|\s-\w*u(HOME|FLAI_)|\b(unset|env)\b[^;&|\n]*\bFLAI_|(^|[^$\w{])HOME\b|\benv\b[^;&|\n]*\s(-\w*i\w*|-|--ign\S*)\s`)

// hidesFlag says whether one of flags in the words after flai, rest, may be
// the value of the flag before it, or an argument after --, as the --evaluate
// of flai release --pending --deliver --evaluate is, which flai then does not
// read as the flag. A word the shell expands may leave the line or become
// several, as an unset variable and {--pending,--deliver} do, so it may hide
// one too. noValue are the flags that take none.
func hidesFlag(rest, flags, noValue []string) bool {
	for i, w := range rest {
		name, _, _ := strings.Cut(w, "=")
		if w == "--" || strings.ContainsAny(w, expands) || i > 0 && slices.Contains(flags, name) && takesNext(rest[i-1], noValue) {
			return true
		}
	}
	return false
}

// testTool is flai's MCP tool that runs the project's tests, a read for every
// session but the delegate's and its sub-agents' (writesAsRead).
const testTool = "test"

// writesAsRead says why the delegate and its sub-agents may not run the flai
// command cmd with the words after flai, rest, which reads may take for a read
// though it writes, or "". texts are the line that runs it and the scripts the
// line gives a shell. flai check --fix rewrites the generated files, its
// --record-issues files issues, and flai verify but with --last and flai test
// but with --manual run what the project's suites run, and keep a record of
// it, whatever flag stands beside them but --json. A command that reads only
// with one of its flags writes when another hides it (hidesFlag).
func (g Guard) writesAsRead(texts []string, cmd string, rest []string) string {
	if named(rest, "--config") || slices.ContainsFunc(texts, setsFlai.MatchString) {
		return delegateConfig
	}
	only := func(flag string) bool {
		return given(rest, flag) && !slices.ContainsFunc(rest, func(w string) bool {
			return strings.HasPrefix(w, "-") && w != flag && w != "--json"
		})
	}
	with := flagReads[cmd].with
	writes := len(with) > 0 && hidesFlag(rest, with, slices.Concat(g.noValue()[""], g.noValue()[cmd]))
	switch cmd {
	case "check":
		writes = named(rest, "--fix") || named(rest, "--record-issues")
	case "verify":
		writes = !only("--last")
	case "test":
		writes = !only("--manual")
	}
	if writes {
		return delegateForm
	}
	return ""
}

// toolHolds says whether the condition of the call entry e holds for a flai
// tool with its arguments, under perm, the permission of the setting the
// entry stands under, and p, that setting's permissions. {to: <state>} holds
// for a move into the state it names (ADR-0304 §4).
func (h held) toolHolds(e roles.Call, perm string, p manifest.Permissions, tool string, in Args) bool {
	cond := e.When
	tc := threadCall{verb: strings.TrimPrefix(tool, "thread_"), id: in.ID, recommendation: in.Recommendation, sourced: cites(in.Source)}
	switch cond {
	case "draft-only":
		return in.Type != "story" || in.Draft
	case roles.CondTo:
		return in.To == e.To
	case "to-ready":
		return in.To == Ready
	case "ungated-edit":
		// draft false given finalizes a draft; a cost of delay value is
		// not an input
		finalizing := slices.Contains(in.Fields, "draft") && !in.Draft
		inputs := slices.ContainsFunc(costInputs, func(k string) bool { _, ok := in.CostOfDelay[k]; return ok })
		return !finalizing && !inputs && !slices.Contains(in.Fields, "clear_cost_of_delay")
	case "own-thread", "planner-thread", "answer-threads":
		return h.threadHolds(cond, p, tc)
	case "plan-epic":
		return isEpic(in.ID)
	case "plan-story":
		return isStory(in.ID)
	case "cost-inputs":
		// an epic's only under set_cost_of_delay (S-0523, ADR-0224)
		return setsCostInputs(in) && (isStory(in.ID) || perm == roles.SetCostOfDelay)
	case "finalize-draft":
		return finalizesDraft(in)
	}
	return false
}

// rules are the role's rules on a command line: flai's reads and the
// commands its file lists, and git's reads and the git commands the
// assistant's lists, each clone and import held to the host's import folders
// (S-0973) and each push (S-0974), commit, and tag (S-0976) to repositories
// other than this project's, as is each package it publishes (S-0976), and
// each flai command that writes to this project (S-0978), or a document in it
// (S-1131).
func (h held) rules() rules {
	es := h.entries(true)
	var script func() (string, string)
	var npm func(string, []string, int) (string, string)
	var enters func(string)
	if h.away != nil {
		enters = func(text string) {
			*h.texts = append(*h.texts, text)
			h.away.enter(text)
		}
	}
	if h.file.Role == RoleDecide {
		script = delegatesScript
	}
	if h.file.Role == RoleAssist {
		script = h.script
		npm = func(manager string, words []string, at int) (string, string) { return h.npmRun(es, manager, words, at) }
	}
	return rules{
		script: script,
		npm:    npm,
		enters: enters,
		flai: func(cmd, sub string, rest []string) (string, string) {
			if h.file.Role == RoleDecide {
				if why := h.g.writesAsRead(*h.texts, cmd, rest); why != "" {
					return why, ""
				}
			}
			if reads(cmd, sub, rest) {
				return "", ""
			}
			names := func(call string) bool { return h.names(call, cmd, sub, rest) }
			if cmd == "import" && slices.ContainsFunc(es, func(e entry) bool { return names(e.call.Call) }) {
				return h.placed(es, names, roles.CondUnderImportRoot, h.g.imports(rest))
			}
			if h.away != nil && h.file.Role == RoleAssist && slices.ContainsFunc(es, func(e entry) bool { return names(e.call.Call) }) {
				if why := h.away.refuses(); why != "" {
					return why, ""
				}
			}
			// any other role names these plainly, and its entry alone holds it
			if h.away != nil && documentCondition(cmd, sub) != "" && slices.ContainsFunc(es, func(e entry) bool { return names(e.call.Call) }) {
				return h.documents(es, names, cmd, sub, rest)
			}
			why, needs := h.judge(es, names,
				func(e roles.Call, perm string, p manifest.Permissions) bool {
					return h.commandHolds(e, perm, p, cmd, sub, rest)
				})
			if why == "" && h.file.Role == RoleMerge && cmd == "upgrade" && sub == "block" && !saysOnly(rest) {
				return sayOnly, ""
			}
			if why == "" && h.file.Role == RoleMerge && cmd == "upgrade" && (sub == "resolve" || sub == "block") {
				if why := h.mergeStory(sub, rest); why != "" {
					return why, ""
				}
			}
			if why == "" && h.file.Role == RoleDecide && cmd == "issue" {
				if why := h.offMainIssue(rest); why != "" {
					return why, ""
				}
			}
			if why == "" && h.file.Role == RoleDecide && cmd == "thread" {
				if why := h.inMain(ownThreads, "tool "+ThreadDecide); why != "" {
					return why, ""
				}
			}
			if why == "" && h.file.Role == RoleDecide && cmd == "preference" {
				if why := h.inMain(ownPreferences, ""); why != "" {
					return why, ""
				}
			}
			if why == noSuchCall && cmd == "formula" && sub == "run" {
				why = h.formulasOnly(es)
			}
			return why, needs
		},
		git: func(cmd string, words []string, at int) (string, string) {
			return h.gitWrite(es, cmd, words, at)
		},
		role:     true,
		gitWords: h.file.Role == RoleAssist || h.file.Role == RoleDecide,
	}
}

// noSuchCall is judge's reason when no entry names the call.
const noSuchCall = "its role file lists no such call"

// sayOnly is the merger's refusal of a flai upgrade block its role file names
// but that does more than talk on a block's conversation (ADR-0398 §4).
const sayOnly = "it may run flai upgrade block only with --say \"<reply>\", and --json, since restoring and approving a block are the operator's"

// saysOnly says whether the words after flai, rest, of a flai upgrade block
// give --say and no other flag but --json: ADR-0398 §4's say-only, which
// holds the merger to talking on a block's conversation. It is held here,
// beside the merger's other rules, rather than as a condition its role file
// names, since roles.Conditions has none that qualifies flai upgrade block and
// the merger is the one role that runs it. --story and its story, which
// select a story's rebase merge (ADR-0400 §8), count as no other flag:
// mergeStory holds which story they name.
func saysOnly(rest []string) bool {
	said := false
	for i := 0; i < len(rest); i++ {
		flag, _, valued := strings.Cut(rest[i], "=")
		switch {
		case !strings.HasPrefix(flag, "-"), flag == "--json":
		case flag == "--story":
			if !valued {
				i++ // its value is the next word
			}
		case flag == "--say":
			if !valued {
				i++ // its value is the next word
			}
			said = valued || i < len(rest)
		default:
			return false
		}
	}
	return said
}

// mergeStory says why the merger may not run flai upgrade sub, resolve or
// block, with the words after flai, rest, or "" when it may (ADR-0400 §3):
// its run on a story's rebase merge names that story with --story, and no
// other, and its run on a template upgrade session names none.
func (h held) mergeStory(sub string, rest []string) string {
	named := storyFlag(rest)
	switch m := h.g.Merge; {
	case m == nil && named != "":
		return fmt.Sprintf("its run merges the template upgrade session, and was not started for %s's rebase merge, so it runs flai upgrade %s without --story", named, sub)
	case m != nil && workitem.CanonicalID(named) != workitem.CanonicalID(m.Story):
		return fmt.Sprintf("its run settles %[1]s's rebase merge, so it runs flai upgrade %[2]s with --story %[1]s, and on no other merge", m.Story, sub)
	}
	return ""
}

// storyFlag is the story the words after flai, rest, give --story, as
// --story <id> or --story=<id>, the last when given twice; "" when they give
// none.
func storyFlag(rest []string) string {
	story := ""
	for i := 0; i < len(rest); i++ {
		flag, value, valued := strings.Cut(rest[i], "=")
		if flag != "--story" {
			continue
		}
		if !valued {
			if i+1 >= len(rest) {
				return ""
			}
			i++
			value = rest[i]
		}
		story = value
	}
	return story
}

// formulaRunFlags are the flags a role's flai formula run <name> entry lets
// the run give (S-0422): --ready, --input, --autocommit, and flai's --json
// and --config, each true for one that takes a value as the next word.
var formulaRunFlags = map[string]bool{"--autocommit": false, "--config": true, "--input": true, "--json": false, "--ready": false}

// formulaEntry is the formula a command entry flai formula run <name> names,
// and whether the entry is one (S-0422).
func formulaEntry(call string) (string, bool) {
	w := strings.Fields(call)
	if len(w) != 4 || w[0] != "flai" || w[1] != "formula" || w[2] != "run" || w[3] == "*" {
		return "", false
	}
	return w[3], true
}

// names says whether a command entry names flai's command cmd run with sub
// and the words after flai, rest: an entry flai formula run <name> names a
// run of that formula alone, given no flag but formulaRunFlags (S-0422), and
// every other entry names what matches says.
func (h held) names(call, cmd, sub string, rest []string) bool {
	if name, ok := formulaEntry(call); ok {
		return cmd == "formula" && sub == "run" && runsFormula(rest, name)
	}
	return h.matches(call, cmd, sub)
}

// runsFormula says whether the words after flai, rest, run flai formula run
// name and nothing else, with no flag but formulaRunFlags.
func runsFormula(rest []string, name string) bool {
	var args []string
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		if !strings.HasPrefix(w, "-") {
			args = append(args, w)
			continue
		}
		flag, _, valued := strings.Cut(w, "=")
		takes, ok := formulaRunFlags[flag]
		if !ok {
			return false
		}
		if takes && !valued {
			i++
		}
	}
	return slices.Equal(args, []string{"formula", "run", name})
}

// formulasOnly says why the role's file refuses a flai formula run that no
// entry names: the formulas its entries name, with the flags they allow, or
// that it lists no such call when they name none.
func (h held) formulasOnly(es []entry) string {
	var names []string
	for _, e := range es {
		if name, ok := formulaEntry(e.call.Call); ok && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return noSuchCall
	}
	return fmt.Sprintf("its role file lets it run only the formula %s, with no flag but --ready, --input, --autocommit, and --json", strings.Join(names, " or "))
}

// matches says whether a command entry names flai's command cmd run with
// sub, the word after it (ADR-0207 §5): flai X names X with none of its
// subcommands, or in any form when it has none; flai X Y names its
// subcommand Y; and flai X * names X in any form.
func (h held) matches(call, cmd, sub string) bool {
	rest, ok := strings.CutPrefix(call, "flai ")
	words := strings.Fields(rest)
	if !ok || len(words) == 0 || words[0] != cmd {
		return false
	}
	switch {
	case len(words) == 1:
		return !slices.Contains(h.subcommandsOf(cmd), sub)
	case len(words) == 2 && words[1] == "*":
		return true
	case len(words) == 2:
		return words[1] == sub
	}
	return false
}

// subcommandsOf are the subcommands of flai's command cmd: from Subcommands
// when it is given, else those cliReads, the role's file, the calls no
// setting allows, and the gated calls name.
func (h held) subcommandsOf(cmd string) []string {
	if h.g.Subcommands != nil {
		return h.g.Subcommands[cmd]
	}
	var out []string
	add := func(call string) {
		// flai formula run <name> names run as well (S-0422)
		if w := strings.Fields(call); len(w) >= 3 && w[0] == "flai" && w[1] == cmd && w[2] != "*" {
			out = append(out, w[2])
		}
	}
	for _, s := range cliReads[cmd] {
		if s != "" {
			out = append(out, s)
		}
	}
	for _, e := range h.file.Commands {
		add(e.Call)
	}
	for _, p := range h.file.Permissions {
		for _, e := range p.Commands {
			add(e.Call)
		}
	}
	for _, f := range roles.Never {
		add(f.Call)
	}
	for _, gt := range roles.Gated {
		add(gt.Call)
	}
	return out
}

// commandHolds says whether the condition of the call entry e holds for
// flai's command cmd, with its subcommand sub and the words after flai, under
// perm, the permission of the setting the entry stands under, and p, that
// setting's permissions. {to: <state>} holds for a move into the state it
// names (ADR-0304 §4).
func (h held) commandHolds(e roles.Call, perm string, p manifest.Permissions, cmd, sub string, rest []string) bool {
	cond := e.When
	moves := positionals(rest, moveValues)
	moveTo := ""
	if cmd == "move" && len(moves) > 2 {
		moveTo = moves[2]
	}
	plans := positionals(rest, flaiValues)
	switch cond {
	case "draft-only":
		return drafted(rest)
	case roles.CondTo:
		return moveTo == e.To
	case "to-ready":
		return moveTo == Ready
	case "ungated-edit":
		return !slices.ContainsFunc(rest, finalizes) && !slices.ContainsFunc(costFlags, func(f string) bool { return named(rest, f) })
	case "own-thread", "planner-thread", "answer-threads":
		return h.threadHolds(cond, p, cliThread(sub, rest))
	case "plan-epic":
		return len(plans) > 1 && isEpic(plans[1])
	case "plan-story":
		return len(plans) > 1 && isStory(plans[1])
	case "cost-inputs":
		// an epic's only under set_cost_of_delay (S-0523, ADR-0224)
		return setsCostInputsOnly(rest) && (isStory(positionals(rest, editValues)[1]) || perm == roles.SetCostOfDelay)
	case "finalize-draft":
		return finalizesOnly(rest)
	case "by-policy":
		return ordersByPolicy(rest)
	case "accept-as-self":
		accepts := cmd == "accept" && !named(rest, "--batch") || moveTo == workitem.Done && isStory(moves[1])
		return accepts && h.self(value(rest, "--by"))
	case roles.CondPendingOnly:
		return cmd == "release" && h.releasesPending(rest)
	case "enqueue-as-self":
		return cmd == "queue" && sub == "add" && h.self(value(rest, "--by"))
	}
	return false
}

// threadHolds says whether the thread condition named cond holds for a call
// on a thread, under p: the call names no author with --by but the role
// itself, and own-thread is on a thread it opened, a follow-up or a resolve;
// planner-thread on one a story's planner opened; and answer-threads a reply
// on another's that the setting's answer mode allows.
func (h held) threadHolds(cond string, p manifest.Permissions, tc threadCall) bool {
	if tc.by != "" && !h.self(tc.by) {
		return false
	}
	switch cond {
	case "own-thread":
		return h.ownThread(tc)
	case "planner-thread":
		return storyPlanner(h.g.opener(tc.id))
	case "answer-threads":
		return tc.verb == "reply" && h.answers(tc, p)
	}
	return false
}

// ownThread says whether a thread call is on a thread the role opened and,
// for a reply, is neither a recommendation nor sourced: a follow-up.
func (h held) ownThread(tc threadCall) bool {
	return h.self(h.g.opener(tc.id)) && !tc.recommendation && !tc.sourced
}

// answers says whether a reply on a thread the role did not open is one the
// setting's answer mode, in p, allows: a recommendation, or while it is
// autonomous an answer citing its source too.
func (h held) answers(tc threadCall, p manifest.Permissions) bool {
	return !h.self(h.g.opener(tc.id)) && (tc.recommendation || tc.sourced && p.AnswerMode() == manifest.AnswerAutonomous)
}

// self says whether name is one of the role's own: its name, the name flai
// serve gives its run on an item, <name>-<Item>, or the hook's FLAI_AGENT;
// "" never is. The orchestrator's own is its name alone, orchestrator, which
// an acceptance and its threads are told by whatever FLAI_AGENT says
// (S-0220, ADR-0093).
func (h held) self(name string) bool {
	if name == "" {
		return false
	}
	if h.file.Role == RoleOrchestrate {
		return workitem.IsOrchestrator(name)
	}
	names := []string{h.file.Name, h.g.Agent}
	if h.g.Item != "" {
		names = append(names, h.file.Name+"-"+workitem.CanonicalID(h.g.Item))
	}
	return slices.Contains(names, name)
}

// edit says why the role's file refuses an edit of file, or "" when a files
// entry holds it: a folder under which the file lies, as under resolves it,
// with {design} the design folder. An entry that is the root, leaves it, or
// reaches .git, .claude, or the role files' workflows folder holds nothing,
// so that no role widens itself, and no entry holds a file in a .git or
// .claude folder below it, nor a .mcp.json, such as those of the template
// upgrade session's worktree, which the merger edits (ADR-0398 §4).
func (h held) edit(file string) string {
	if dir, ok := h.shieldedUnder(file); ok {
		return "it edits nothing in a .git or .claude folder, nor a .mcp.json, even under " + dir + "/, which its role file names: those are the operator's"
	}
	if h.file.Role == RoleMerge {
		if why, judged := h.mergeEdit(file); judged {
			return why
		}
	}
	return h.editable(file)
}

// mergeEdit says why the merger's role file, as its run narrows it, refuses
// an edit of file, and whether it judged the file (ADR-0400 §3). Its run on
// a story's rebase merge edits only the conflicting paths of the merge's
// current round in that story's worktree, each under StoryWorktrees, and
// judges every file; its run on a template upgrade session edits no file
// under StoryWorktrees, and leaves every other file to its files.
func (h held) mergeEdit(file string) (string, bool) {
	m := h.g.Merge
	inWorktrees := h.g.under(StoryWorktrees, file)
	switch {
	case m == nil && inWorktrees:
		return "it edits a story's worktree under " + StoryWorktrees + "/ only in a run flai serve started for that story's rebase merge, and this run merges the template upgrade session", true
	case m == nil:
		return "", false
	case m.Problem != "":
		return "it edits only the conflicting paths of " + m.Story + "'s rebase merge, and " + m.Problem, true
	case len(m.Files) == 0:
		return "it edits only the conflicting paths of " + m.Story + "'s rebase merge, and no file of it could be read", true
	}
	if inWorktrees && slices.ContainsFunc(m.Files, func(f string) bool { return h.sameFile(f, file) }) {
		return "", true
	}
	var rels []string
	for _, f := range m.Files {
		rel := f
		if r, err := filepath.Rel(h.g.Root, f); err == nil && filepath.IsLocal(r) {
			rel = filepath.ToSlash(r)
		}
		rels = append(rels, rel)
	}
	if inWorktrees && !h.g.under(path.Join(StoryWorktrees, m.Story), file) {
		return "it edits no story's worktree but " + m.Story + "'s, whose rebase merge its run settles, and there only the round's conflicting paths: " + strings.Join(rels, ", "), true
	}
	return "it edits only the conflicting paths of " + m.Story + "'s rebase merge round, in its worktree: " + strings.Join(rels, ", "), true
}

// sameFile says whether want, an absolute path, and file, as a call names
// it, from the project's root when it is relative, are the same file: the
// same clean path, or the same once their links are resolved.
func (h held) sameFile(want, file string) bool {
	if h.g.Root == "" || file == "" {
		return false
	}
	if !filepath.IsAbs(file) {
		file = filepath.Join(h.g.Root, file)
	}
	file, want = filepath.Clean(file), filepath.Clean(want)
	return file == want || resolved(file) == resolved(want)
}

// shieldedUnder is the folder of a files entry that file lies under, as
// under says, where its path below the folder passes through a .git or a
// .claude folder or names a .mcp.json, read as the call names it and with its
// links resolved; false when there is none.
func (h held) shieldedUnder(file string) (string, bool) {
	if h.g.Root == "" || file == "" {
		return "", false
	}
	abs := file
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(h.g.Root, abs)
	}
	abs = filepath.Clean(abs)
	for _, dir := range h.folders() {
		if !h.g.under(dir, file) {
			continue
		}
		folder := filepath.Join(h.g.Root, filepath.FromSlash(dir))
		for _, pair := range [][2]string{{folder, abs}, {resolved(folder), resolved(abs)}} {
			if rel, err := filepath.Rel(pair[0], pair[1]); err == nil && shielded(filepath.ToSlash(rel)) {
				return dir, true
			}
		}
	}
	return "", false
}

// shielded says whether rel, a slash-separated path below a folder, is or
// passes through a .git or a .claude, such as a worktree's .git file, or
// names a .mcp.json.
func shielded(rel string) bool {
	parts := strings.Split(rel, "/")
	return parts[len(parts)-1] == ".mcp.json" || slices.ContainsFunc(parts, func(p string) bool { return p == ".git" || p == ".claude" })
}

// folders are the folders the file's files entries name, as edit reads them,
// with {design} the design folder: those that are the root, leave it, or
// reach .git, .claude, or the role files' workflows folder left out, and,
// for the merger's run on a template upgrade session, StoryWorktrees, which
// only its run on a story's rebase merge edits in (ADR-0400 §3).
func (h held) folders() []string {
	guarded := []string{".git", ".claude", path.Join(h.g.Design, path.Dir(roles.Folder))}
	var out []string
	for _, f := range h.file.Files {
		if strings.Contains(f, "{design}") && h.g.Design == "" {
			continue
		}
		dir := path.Clean(strings.ReplaceAll(f, "{design}", h.g.Design))
		if dir == "." || !filepath.IsLocal(filepath.FromSlash(dir)) || slices.ContainsFunc(guarded, func(g string) bool {
			return dir == g || strings.HasPrefix(dir, g+"/") || strings.HasPrefix(g, dir+"/")
		}) {
			continue
		}
		if h.file.Role == RoleMerge && h.g.Merge == nil && dir == StoryWorktrees {
			continue
		}
		out = append(out, dir)
	}
	return out
}

// editable says why the role's file refuses an edit of file, or "" when a
// files entry's folder holds it.
func (h held) editable(file string) string {
	var folders []string
	for _, dir := range h.folders() {
		if h.g.under(dir, file) {
			return ""
		}
		folders = append(folders, dir+"/")
	}
	if len(folders) == 0 {
		return "its role file names no folder it may edit"
	}
	return "it edits only a file under " + strings.Join(folders, " or ")
}
