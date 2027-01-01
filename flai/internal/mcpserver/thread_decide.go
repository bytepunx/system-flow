package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/decide"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
)

var threadDecideDescription = "The delegate's decision on a thread, in the operator's place (ADR-0433): confirm makes the pending recommendation the answer, and answer gives one, overruling the pending recommendation if there is one. Three kinds of thread take a form of their own. On a permission prompt, allow or deny answers the agent that waits, for the one path and call it asks about. On a thread that asks for a waiver, waive names the criteria to waive by their numbers: flai writes each waiver on the story as the delegate's, with the reason, which is then one line, and the thread. On the orchestrator's request for the acceptance of a story, accept with commit agrees to it for the protected files as they are at that commit, the head of the story's branch that was read. A call takes one of these forms, always with verdict and reason. The entry is the delegate's, headed delegate (decision), and the thread is answered, as the operator's answer makes it. classes names every class the decision is of, among " + strings.Join(manifest.DelegateClassNames(), ", ") + ", and flai sets it itself on those three kinds of thread; one that is off under roles.delegate.permissions in system-flow.yaml, as it stands at the call, refuses the decision. " +
	fmt.Sprintf("verdict is one line of at most %d words with no ID in it, such as TH-0012 or ADR-0001, and reason has at most %d words: a decision that breaks one of these is refused with every one it breaks, so shorten it and call again. An ID elsewhere stands beside words that say what it is. ", threads.VerdictWords, threads.ReasonWords) +
	"Nothing is written when it is refused: on a thread the operator answered since the agent that asked last wrote on it, one the delegate opened, recommended on, or decided already, a permission prompt for a path that defines the delegate, a source that does not exist, a preference that is unknown or struck, or a text with a secret's shape. When the waivers were written and the thread could not be, the error says so, and the same call made again finishes the decision. The delegate's alone, in a run flai serve started: any other agent asks with thread_open or recommends with thread_reply, and the operator answers with flai thread reply or flai thread confirm. flai thread decide does the same."

// threadLeaveDescription is the rest of thread_decide's description: the acts
// of a decision, and the forms that leave the thread.
const threadLeaveDescription = " act, beside confirm or answer, says what the decision leaves the operator to carry out, because only they can: a purchase, a login, a settings page, or an install on the host. The thread then stays open and awaits them, and the agent that asked is not answered until they write on it. no_act says that it leaves them nothing; one of the two is needed on a thread whose opener or pending recommendation is marked for the operator alone, unless it asks for a waiver. Two forms decide nothing and leave the thread to the operator, unanswered and as it was. needs_credential, given alone, says in words what credential is needed, never the credential itself, and marks the thread. A question needs a credential when answering it means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login, and using one the project already has is no such question. leave is for a thread about the delegate itself, its role file, its settings, or its powers, with reason alone, and for one with a class that is off, with classes, every one that fits, and reason; on a permission prompt, a waiver ask, and a request for an acceptance, whose class flai sets itself, leave alone is enough when it is off. One call takes one form: a decision, needs_credential, or leave."

// ThreadDecideIn is the delegate's decision on a thread, or its leave of one.
type ThreadDecideIn struct {
	Project    string   `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	ID         string   `json:"id" jsonschema:"thread ID such as TH-0001"`
	Confirm    bool     `json:"confirm,omitempty" jsonschema:"make the pending recommendation the answer; in place of answer"`
	Answer     string   `json:"answer,omitempty" jsonschema:"the delegate's own answer: what is to be done; in place of confirm"`
	Verdict    string   `json:"verdict,omitempty" jsonschema:"what was decided, in one line, with no ID in it and no more words than the tool's description allows; needed for a decision"`
	Classes    []string `json:"classes,omitempty" jsonschema:"every class the decision is of, or with leave the thread; needed for a decision but on a permission prompt, a waiver ask, and a request for an acceptance, whose class flai sets itself"`
	PassedOver []string `json:"passed_over,omitempty" jsonschema:"each option not taken, one line each; leave it out when there was no other"`
	Reason     string   `json:"reason,omitempty" jsonschema:"why this and not another option, in no more words than the tool's description allows, needed for a decision; with leave, why the thread is the operator's"`
	Source     string   `json:"source,omitempty" jsonschema:"what the decision rests on: a repository path, such as an ADR, a design document, or a digest entry, or <path>#<heading> for a heading in it; both must exist. Or the number of one of the operator's standing preferences that applies, such as P-03, which flai writes as the record's path and the entry's heading. Without one the entry says that the decision rests on none"`

	Allow  bool   `json:"allow,omitempty" jsonschema:"on a permission prompt: allow the write, for the one path and call it asks about"`
	Deny   bool   `json:"deny,omitempty" jsonschema:"on a permission prompt: deny the write"`
	Waive  []int  `json:"waive,omitempty" jsonschema:"on a thread that asks for a waiver: the numbers of the criteria to waive, of those waiver_ask names"`
	Accept bool   `json:"accept,omitempty" jsonschema:"on a thread that asks for the acceptance of a story: agree to it, for the protected files the story's branch changes as they are at commit"`
	Commit string `json:"commit,omitempty" jsonschema:"with accept: the hash of the commit whose protected files were read, the head of the story's branch, at least 7 characters of it"`

	Act             *string `json:"act,omitempty" jsonschema:"beside confirm or answer: what the decision leaves the operator to carry out, because only they can, such as a purchase, a login, a settings page, or an install on the host; the thread stays open and awaits them"`
	NoAct           bool    `json:"no_act,omitempty" jsonschema:"beside confirm or answer: the decision leaves the operator nothing to carry out; this or act is needed on a thread marked for the operator alone"`
	NeedsCredential *string `json:"needs_credential,omitempty" jsonschema:"in place of a decision, and alone: what is needed when answering the thread means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login, in words and never the credential itself; leave it out when the project already has the one to use"`
	Leave           bool    `json:"leave,omitempty" jsonschema:"in place of a decision: leave the thread to the operator, with reason alone when it is about the delegate itself, its role file, its settings, or its powers, and with classes and reason when one of its classes is off"`
}

func (in ThreadDecideIn) project() string { return in.Project }

// RefuseDecision says why the session e may not decide the thread id for the
// operator, and what to do instead, or nil when flai serve started it as the
// delegate (ADR-0433 §5): its role and flai serve's mark say so together, and
// neither does alone. A session with no role, story, or mark is the
// operator's own, as servedSession reads it, and any other is an agent's.
func RefuseDecision(e SessionEnv, id string) error {
	if e.Role == guard.RoleDecide && e.StartedBy == guard.StartedByServe {
		return nil
	}
	const only = "only the delegate, in a session flai serve started as it, decides a thread in the operator's place (ADR-0433)"
	if servedSession(e.Role, e.Story, e.StartedBy) {
		return fmt.Errorf("%s: ask on %s, or recommend an answer with flai thread reply %s --recommend (the MCP tool thread_reply with recommendation), and leave the decision to the operator or the delegate", only, id, id)
	}
	return fmt.Errorf("%s: answer %s yourself with flai thread reply %s, or make the recommendation on it the answer with flai thread confirm %s", only, id, id, id)
}

// DecideForms is what flai thread decide and thread_decide take beside what a
// decision says. NeedsCredential and Act are nil when they are not given,
// which a blank one is not.
type DecideForms struct {
	Leave           bool
	NeedsCredential *string
	Act             *string
	// Decides is the form of a decision that neither confirms nor answers.
	Decides decide.Form
}

// Leaves is the leave a call asks for, nil when it asks for a decision, or
// why what it gives, in f, opt, and source, does not go together: one call
// takes one form, and an act goes with a decision. The command and the tool
// both ask it, and spell makes an argument's name, given as the command's flag
// without its dashes, theirs.
func (f DecideForms) Leaves(opt threads.DecideOptions, source string, spell func(flag string) string) (*threads.LeaveOptions, error) {
	given := func(s string) bool { return strings.TrimSpace(s) != "" }
	form := ""
	switch {
	case f.Leave && f.NeedsCredential != nil:
		return nil, fmt.Errorf("%[1]s and %[2]s do not go together: give %[2]s alone when answering the thread needs a credential, and %[1]s when the thread is about the delegate itself or a class of it is off", spell("leave"), spell("needs-credential"))
	case f.Leave:
		form = spell("leave")
	case f.NeedsCredential != nil:
		form = spell("needs-credential")
	}
	if form != "" {
		if given := f.Decides.Given(); len(given) > 0 {
			return nil, apart(form, spell(given[0]))
		}
		for _, d := range []struct {
			flag  string
			given bool
		}{{"confirm", opt.Confirm}, {"answer", given(opt.Answer)}, {"verdict", given(opt.Verdict)}, {"passed-over", len(opt.PassedOver) > 0}, {"source", given(source)}, {"act", f.Act != nil}, {"no-act", opt.NoAct}} {
			if d.given {
				return nil, apart(form, spell(d.flag))
			}
		}
	}
	decides := opt.Confirm || given(opt.Answer)
	act := "act"
	if f.Act == nil {
		act = "no-act"
	}
	switch {
	case f.Leave:
		return &threads.LeaveOptions{Classes: opt.Classes, Reason: opt.Reason}, nil
	case f.NeedsCredential != nil && !given(*f.NeedsCredential):
		return nil, fmt.Errorf("%s is blank: say in words what is needed, such as a token that may push images, and never the credential itself", form)
	case f.NeedsCredential != nil:
		return &threads.LeaveOptions{Credential: *f.NeedsCredential, Classes: opt.Classes, Reason: opt.Reason}, nil
	case f.Act != nil && opt.NoAct:
		return nil, fmt.Errorf("%[1]s and %[2]s do not go together: give %[1]s when the decision leaves the operator something to carry out, and %[2]s when it leaves them nothing", spell("act"), spell("no-act"))
	case (f.Act != nil || opt.NoAct) && len(f.Decides.Given()) > 0:
		return nil, fmt.Errorf("%s and %s do not go together, since an act goes with %s or %s alone: on this thread, say what is the operator's to do in %s", spell(act), spell(f.Decides.Given()[0]), spell("confirm"), spell("answer"), spell("reason"))
	case (f.Act != nil || opt.NoAct) && !decides:
		return nil, fmt.Errorf("%s goes with a decision, and this call makes none: give %s or %s with it", spell(act), spell("confirm"), spell("answer"))
	case f.Act != nil && !given(*f.Act):
		return nil, fmt.Errorf("%s is blank: say what only the operator can carry out, or give %s when the decision leaves them nothing", spell("act"), spell("no-act"))
	}
	return nil, nil
}

// apart says that form, which leaves a thread, and the argument flag, which
// decides it, exclude each other.
func apart(form, flag string) error {
	return fmt.Errorf("%[1]s and %[2]s do not go together, since a thread that is left is not decided: give %[1]s without %[2]s to leave it, or decide it without %[1]s", form, flag)
}

// argument spells a flag of flai thread decide as thread_decide's argument.
func argument(flag string) string { return strings.ReplaceAll(flag, "-", "_") }

// threadDecide answers a thread as the delegate, or leaves it, and refuses any other caller
// before it reads the thread. The session's role and mark are the server's,
// from its own environment over stdio and from the run's credential over HTTP,
// never from the call. It refuses a
// decision, and no leave, while the delegate's host action is off. It writes
// no digest entry: that is for the operator's own answers.
func (s *server) threadDecide(_ context.Context, _ *mcp.CallToolRequest, in ThreadDecideIn) (*mcp.CallToolResult, ThreadDetail, error) {
	if err := RefuseDecision(s.sessionEnv(), in.ID); err != nil {
		return nil, ThreadDetail{}, err
	}
	opt := threads.DecideOptions{Confirm: in.Confirm, Answer: in.Answer, NoAct: in.NoAct, Verdict: in.Verdict, Classes: in.Classes, PassedOver: in.PassedOver, Reason: in.Reason}
	if in.Act != nil {
		opt.Act = *in.Act
	}
	form := decide.Form{Allow: in.Allow, Deny: in.Deny, Waive: in.Waive, Accept: in.Accept, Commit: in.Commit}
	leave, err := DecideForms{Leave: in.Leave, NeedsCredential: in.NeedsCredential, Act: in.Act, Decides: form}.Leaves(opt, in.Source, argument)
	if err != nil {
		return nil, ThreadDetail{}, err
	}
	if leave != nil {
		th, err := threads.LeaveToOperator(s.repo, in.ID, *leave, s.now())
		if err != nil {
			return nil, ThreadDetail{}, err
		}
		return nil, s.detail(th), s.mirror(th)
	}
	if err := decide.RefuseOff(s.delegateOn, in.ID); err != nil {
		return nil, ThreadDetail{}, err
	}
	opt.Source, err = threads.ParseSource(in.Source)
	if err != nil {
		return nil, ThreadDetail{}, err
	}
	th, err := decide.Decide(s.gitRunner(), s.repo, in.ID, form, opt, s.now())
	if err != nil {
		return nil, ThreadDetail{}, err
	}
	return nil, s.detail(th), s.mirror(th)
}
