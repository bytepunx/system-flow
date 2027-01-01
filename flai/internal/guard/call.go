package guard

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/ask"
	"github.com/bytepunx/system-flow/flai/internal/protected"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Kind is what a call does, as far as the guard tells calls apart.
type Kind int

// The kinds of call: Other is one the guard holds no rule on, such as a read
// of a file; Shell runs a command line; FileWrite writes a file; FlaiTool
// calls one of flai's MCP tools.
const (
	Other Kind = iota
	Shell
	FileWrite
	FlaiTool
)

// Call is one tool call the guard decides on, in terms of no harness: who
// makes it, in which session, role, and story, and what it does. A harness's
// entry, such as Guard.Decide for Claude Code, reads its own hook input into
// a Call.
type Call struct {
	// Session is the harness session's ID.
	Session string
	// Transcript is the harness session's transcript, as its hook input
	// names it; empty when the harness names none.
	Transcript string
	// Subagent says a sub-agent makes the call, and Agent names its
	// definition, for refusals and the read-only lookup.
	Subagent bool
	Agent    string
	// Role and Story are the session's FLAI_ROLE and FLAI_STORY.
	Role  string
	Story string
	Kind  Kind
	// Name is the harness's own name for the tool, used only in refusals.
	Name string
	// Command is a Shell call's command line, Path the file a FileWrite
	// writes, and Tool a FlaiTool's name, without any prefix the harness
	// gives it, with Args its arguments.
	Command string
	Path    string
	Tool    string
	Args    Args
	// Whole says a FileWrite replaces its file whole, as Claude Code's Write
	// and OpenCode's write do, and Content is the file's new content as the
	// call gives it (S-0730). An edit, a patch, or a notebook edit changes
	// part of its file and carries neither.
	Whole   bool
	Content string
	// Edits are what an edit or a patch does to its file's text, in order
	// (S-1135), and From the file whose text they start from, when a patch
	// moves that file to Path; "" for Path itself. A notebook edit carries
	// neither.
	Edits []TextEdit
	From  string
}

// Args are the arguments of a flai tool the guard reads: item_move's item
// and the state it moves the item to, plan's item, and the thread of
// thread_reply and thread_resolve; item_new's type and whether it makes a
// story a draft, and item_edit's draft; whether thread_reply is a
// recommendation and the source it cites. Fields are the names of every
// argument given, whatever the guard reads of it, so that an item_edit that
// finalizes a draft is told from one that changes more, and a draft false
// given from one left out. CostOfDelay is item_edit's cost_of_delay, each key
// it gives with its value as given, so that an edit that gives a story cost
// of delay inputs is told from one that sets a value or removes one (S-0328);
// it is nil when cost_of_delay is not an object. Commit is adr_new's commit,
// which a sub-agent may not give true (S-0287, ADR-0127). Story is the story
// queue_add enqueues, which the orchestrator's refusal names (S-0403).
type Args struct {
	ID             string                     `json:"id"`
	Story          string                     `json:"story"`
	To             string                     `json:"to"`
	Type           string                     `json:"type"`
	Draft          bool                       `json:"draft"`
	Commit         bool                       `json:"commit"`
	Recommendation bool                       `json:"recommendation"`
	Source         string                     `json:"source"`
	Fields         []string                   `json:"-"`
	CostOfDelay    map[string]json.RawMessage `json:"-"`
}

// argNames are the arguments Args reads, by the names its fields' tags give.
var argNames = func() []string {
	var names []string
	t := reflect.TypeFor[Args]()
	for i := range t.NumField() {
		if name := t.Field(i).Tag.Get("json"); name != "-" {
			names = append(names, name)
		}
	}
	return names
}()

// ReadArgs reads a flai tool's arguments from the JSON object a call gives,
// for a harness's hook and for the HTTP MCP server alike, so that both decide
// on the same call (ADR-0413 §1): the arguments Args names, the names of all
// of them as Fields, and the keys of cost_of_delay. No arguments, or null, are
// an object with none. An argument is read by its exact name, as the tools
// read theirs, where Go's own decoder would take To for to and the guard
// would judge a call other than the one that runs. A cost_of_delay that is
// not an object is left nil rather than failing the arguments, which flai
// guard would let through unread.
func ReadArgs(data []byte) (Args, error) {
	var args Args
	if len(bytes.TrimSpace(data)) == 0 {
		data = []byte("{}")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return Args{}, err
	}
	read := map[string]json.RawMessage{}
	for _, name := range argNames {
		if raw, ok := fields[name]; ok {
			read[name] = raw
		}
	}
	exact, err := json.Marshal(read)
	if err != nil {
		return Args{}, err
	}
	if err := json.Unmarshal(exact, &args); err != nil {
		return Args{}, err
	}
	args.Fields = slices.Sorted(maps.Keys(fields))
	if raw, ok := fields["cost_of_delay"]; ok && json.Unmarshal(raw, &args.CostOfDelay) != nil {
		args.CostOfDelay = nil
	}
	return args, nil
}

// Outcome is what the guard decides on a call.
type Outcome int

// The outcomes: Allow lets the call through, Deny refuses it, and Ask puts
// it to a person: the harness's own permission tool asks, or Hold does.
const (
	Allow Outcome = iota
	Deny
	Ask
)

// Verdict is the guard's decision on a call: its Outcome, and for Deny and
// Ask the Reason. For the orchestrator's own refusals, and a role file's that
// no rule in Go words, Call is the call refused, in one line, and Needs the
// setting that would allow it, as orchestration.permissions.<name> or
// roles.<name>.permissions.<p>, or "" when none would. The zero Verdict
// allows the call.
type Verdict struct {
	Outcome Outcome
	Reason  string
	Call    string
	Needs   string
}

// deny is the Verdict that refuses a call for why, or allows it when why is
// "".
func deny(why string) Verdict {
	if why == "" {
		return Verdict{}
	}
	return Verdict{Outcome: Deny, Reason: why}
}

// Decide decides on c under g's policy: the shared paths, flai forge push,
// flai criteria waive and unwaive (S-0969), the flai kluster commands that write (S-0577) and exec and log for another
// story's namespace, the kluster program but kluster status, and a line
// naming flai's kubeconfig for the cluster (ADR-0292 §2), the commands
// that write the host configuration (ADR-0220), flai assistant (S-0970), a
// decision of a thread but the delegate's and a confirmation of a
// recommendation (S-1136, ADR-0433), a change of the delegate's classes, on a
// command line or by an edit of the manifest (S-1135), a write of the record of
// the operator's standing preferences but the delegate's flai preference add
// (S-1139), and a Write that replaces a
// work item file with content that is not that item (ADR-0298) for every
// caller, but the assistant's kluster calls, which its role file judges; a
// line that takes the HTTP MCP server's bearer for a sub-agent and a role held
// to its file (ADR-0413); then the rules of a sub-agent, or of the session's own
// role, each role's from its role file, and the author a served agent writes
// as. A session with no role, or a story's or a verifier's, never publishes.
// A story's own agent's write to a path flai protects in its worktree, which
// they would allow, is put to the story's owner (Ask) while auto-approve is
// off.
func Decide(g Guard, c Call) Verdict {
	if v := g.shared(c); v.Outcome != Allow {
		return v
	}
	if v := g.forgePush(c); v.Outcome != Allow {
		return v
	}
	if v := g.criteriaWaive(c); v.Outcome != Allow {
		return v
	}
	if v := g.klusterWrite(c); v.Outcome != Allow {
		return v
	}
	if v := g.klusterLine(c); v.Outcome != Allow {
		return v
	}
	if v := g.hostConfig(c); v.Outcome != Allow {
		return v
	}
	if v := g.converses(c); v.Outcome != Allow {
		return v
	}
	if v := g.threadAnswers(c); v.Outcome != Allow {
		return v
	}
	if v := g.delegateClasses(c); v.Outcome != Allow {
		return v
	}
	if v := g.preferenceRecord(c); v.Outcome != Allow {
		return v
	}
	if v := itemWrite(c); v.Outcome != Allow {
		return v
	}
	if v := g.bearer(c); v.Outcome != Allow {
		return v
	}
	if c.Subagent {
		return g.asSubAgent(c)
	}
	if HeldByFile(c.Role) {
		if v := g.asRole(c); v.Outcome != Allow {
			return v
		}
		return deny(g.authors(c))
	}
	if c.Kind == FlaiTool && c.Tool == ReleasePublish {
		return deny("only the orchestrator and the assistant call " + ReleasePublish + ": " + orchestratorPublishes)
	}
	if c.Kind == FlaiTool && c.Tool == Accept {
		return deny("only the orchestrator calls " + Accept + ": " + orchestratorAccepts)
	}
	if c.Kind == FlaiTool && c.Tool == Resolve {
		return deny("only the orchestrator calls " + Resolve + ": " + orchestratorResolves)
	}
	var why string
	if c.Role == "" {
		why = g.wait(c)
	}
	// a call its role refuses whoever it names is refused for the role's
	// reason, so that leaving out --by does not meet a second refusal
	if v := deny(cmp.Or(why, g.authors(c))); v.Outcome != Allow || c.Role != "" {
		return v
	}
	return g.ask(c)
}

// ask puts to the story's owner a write by a story's own agent to a path flai
// protects, other than one in .git, inside the story's worktree, while
// auto-approve is off (ADR-0086, ADR-0130); it allows every other call.
func (g Guard) ask(c Call) Verdict {
	if c.Kind != FileWrite || c.Story == "" || g.AutoApprove {
		return Verdict{}
	}
	rel, ok := inWorktree(c)
	if !ok || !protected.Path(rel) || protected.Git(rel) {
		return Verdict{}
	}
	story := workitem.CanonicalID(c.Story)
	return Verdict{Outcome: Ask, Reason: fmt.Sprintf("%s of %s waits on the story's owner: a path flai protects is written only with the owner's approval on a thread on %s (ADR-0086, ADR-0130)", c.Name, rel, story)}
}

// inWorktree is the path c writes relative to its story's worktree, slash
// separated, and whether it lies inside it: below the segment
// .flai-cache/worktrees/<story>/ of the cleaned path, where
// workitem.Repo.WorktreePath puts the worktree in any project.
func inWorktree(c Call) (string, bool) {
	if c.Story == "" || c.Path == "" {
		return "", false
	}
	segment := "/.flai-cache/worktrees/" + workitem.CanonicalID(c.Story) + "/"
	clean := filepath.ToSlash(filepath.Clean(c.Path))
	_, rel, ok := strings.Cut(clean, segment)
	return rel, ok && rel != ""
}

// askedWhy is why a person must answer a write the guard holds itself, in no
// harness's terms.
const askedWhy = "flai protects the path and does not let an agent write it without a person's approval (ADR-0086, ADR-0130)."

// askedChange is what the thread shows under the question: a Call carries
// the path it writes, not the content.
const askedChange = "The harness gave flai the path alone, not what the call would write."

// Hold decides on c under g's policy as Decide does and, when the verdict is
// Ask, holds the call: it asks the story's owner through a, within bound, the
// harness's, and allows the call or denies it with ask's reason. A reader
// whose harness calls no permission tool of flai's holds through it; any
// other verdict comes back as Decide gives it.
func Hold(ctx context.Context, g Guard, a ask.Asker, c Call, bound time.Duration) Verdict {
	v := Decide(g, c)
	if v.Outcome != Ask {
		return v
	}
	rel, _ := inWorktree(c)
	story, err := a.Repo.Get(c.Story)
	if err != nil {
		return deny(fmt.Sprintf("could not read %s for its owner, so %s was not written: %v", c.Story, rel, err))
	}
	if a.Repo.Flow().Kind(story.Status) != workflow.KindActive {
		return deny(fmt.Sprintf("%s is %s, not in progress, so %s was not written: a path flai protects is asked for only in an in-progress story's worktree", story.ID, story.Status, rel))
	}
	req := ask.Request{Story: story.ID, Owner: story.Owner, Agent: g.selves(c)[0], Tool: c.Name, Path: rel, Why: askedWhy, Change: askedChange}
	if ok, why := a.Hold(ctx, req, bound); !ok {
		return deny(why)
	}
	return Verdict{}
}

// asSubAgent decides on a sub-agent's call: it reads, writes an ADR without
// committing it, writes a protected path only while auto-approve is on, and,
// when read-only, writes no file through the shell but under the temporary
// folder. The delegate's reads alone, whatever its definition: it writes no
// file and no ADR, since the delegate may write neither (ADR-0433 §3).
func (g Guard) asSubAgent(c Call) Verdict {
	who := cmp.Or(c.Agent, "unnamed")
	delegates := c.Role == RoleDecide
	switch c.Kind {
	case FileWrite:
		if delegates {
			return deny(fmt.Sprintf("a sub-agent (%s) cannot use %s: %s. Put what you found in your final message.", who, c.Name, delegatesRead))
		}
		if file, ok := protectedWrite(c); ok && !g.AutoApprove {
			return deny(fmt.Sprintf("a sub-agent (%s) cannot use %s on %s: a path flai protects, such as a file in a .claude/ folder or .mcp.json, is written only with the operator's approval on a thread, which would hold this call, and the layer with it, until they answer (ADR-0086, ADR-0106). Put the file's whole new content in your final message; the story's agent writes it.", who, c.Name, file))
		}
	case FlaiTool:
		switch {
		case (c.Tool == ADRNew || c.Tool == testTool) && delegates:
			return deny(fmt.Sprintf("a sub-agent (%s) cannot call %s: %s. Put what you found in your final message.", who, c.Tool, delegatesRead))
		case c.Tool == ADRNew && c.Args.Commit:
			return deny(fmt.Sprintf("a sub-agent (%s) cannot call %s with commit true: %s; call it without commit %s. Put what you need done in your final message; the story's agent does it.", who, c.Tool, commitsADR, leavesADRToIt))
		case slices.Contains(MCPReads, c.Tool), slices.Contains(MCPStoryReads, c.Tool), c.Tool == ADRNew:
			return Verdict{}
		}
		return deny(fmt.Sprintf("a sub-agent (%s) cannot call %s: it reads, and only the story's agent changes work items, threads, and conversations with other stories or reads the inbox (ADR-0059). Put what you need done, or the question for the designer, in your final message.", who, c.Tool))
	case Shell:
		readOnly := delegates || g.ReadOnly != nil && g.ReadOnly(c.Agent)
		// flai kluster exec and log reach here only for the sub-agent's own
		// story's namespace (klusterWrite)
		r := reachOpen(subAgent(readOnly))
		texts := []string{c.Command}
		if delegates {
			all := r.flai
			r.gitWords, r.script = true, delegatesScript
			r.enters = func(text string) { texts = append(texts, text) }
			r.flai = func(cmd, sub string, rest []string) (string, string) {
				if cmd == "adr" && !reads(cmd, sub, rest) {
					return delegatesRead, ""
				}
				if why := g.writesAsRead(texts, cmd, rest); why != "" {
					return why, ""
				}
				return all(cmd, sub, rest)
			}
		}
		if c.Role == RoleAssist {
			// with no entries of a role file, the rule refuses every publish
			r.npm = func(manager string, words []string, at int) (string, string) {
				return held{g: g, line: c.Command}.npmRun(nil, manager, words, at)
			}
		}
		reader := lineReader{g: g, scripts: true}
		for _, s := range parse(c.Command) {
			run := strings.Join(s.words, " ")
			if why, _ := g.refuse(s.args, r); why != "" {
				return deny(fmt.Sprintf("a sub-agent (%s) cannot run %q: %s. Put what you need done in your final message; the story's agent does it.", who, run, why))
			}
			if !readOnly {
				continue
			}
			e := reader.read(s)
			writes := e.unread
			if file := outside(e.files); file != "" {
				writes = "this writes " + leads(file)
			}
			if writes != "" {
				return deny(fmt.Sprintf("a sub-agent (%s) cannot run %q: it reads, and it writes no file but under the temporary folder (ADR-0141); %s. Put the correction in your final message; the story's agent makes it.", who, run, writes))
			}
		}
		if text, why := g.madeIn(texts); delegates && why != "" {
			return deny(fmt.Sprintf("a sub-agent (%s) cannot run %q: %s. Put what you need done in your final message; the story's agent does it.", who, text, why))
		}
	}
	return Verdict{}
}

// protectedWrite says whether c writes a protected path other than one in
// .git, and which file, as ProtectedWrite describes. A path in the story's
// worktree is read from the worktree's root too, so that the paths protected
// from the repository's root, such as flai/images, match there (S-0508).
func protectedWrite(c Call) (string, bool) {
	if c.Kind != FileWrite || c.Path == "" {
		return "", false
	}
	if rel, ok := inWorktree(c); ok && protected.Path(rel) && !protected.Git(rel) {
		return c.Path, true
	}
	clean := filepath.Clean(c.Path)
	return c.Path, protected.Path(clean) && !protected.Git(clean)
}
