package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
)

var threadDecideDescription = "The delegate's decision on a thread, in the operator's place (ADR-0433): confirm makes the pending recommendation the answer, and answer gives one, overruling the pending recommendation if there is one; give one of the two. The entry is the delegate's, headed delegate (decision), and the thread is answered, as the operator's answer makes it. classes names every class the decision is of, among " + strings.Join(manifest.DelegateClassNames(), ", ") + "; one that is off under roles.delegate.permissions in system-flow.yaml, as it stands at the call, refuses the decision. Nothing is written when it is refused: on a thread the operator answered since the agent that asked last wrote on it, one the delegate opened, recommended on, or decided already, a permission prompt, a source that does not exist, or a text with a secret's shape. The delegate's alone, in a run flai serve started: any other agent asks with thread_open or recommends with thread_reply, and the operator answers with flai thread reply or flai thread confirm. flai thread decide does the same."

// ThreadDecideIn is the delegate's decision on a thread.
type ThreadDecideIn struct {
	Project    string   `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	ID         string   `json:"id" jsonschema:"thread ID such as TH-0001"`
	Confirm    bool     `json:"confirm,omitempty" jsonschema:"make the pending recommendation the answer; in place of answer"`
	Answer     string   `json:"answer,omitempty" jsonschema:"the delegate's own answer: what is to be done; in place of confirm"`
	Verdict    string   `json:"verdict" jsonschema:"what was decided, in one line"`
	Classes    []string `json:"classes,omitempty" jsonschema:"every class the decision is of; needed but on a waiver ask, whose class flai sets itself"`
	PassedOver []string `json:"passed_over,omitempty" jsonschema:"each option not taken, one line each; leave it out when there was no other"`
	Reason     string   `json:"reason" jsonschema:"why this and not another option"`
	Source     string   `json:"source,omitempty" jsonschema:"what the decision rests on: a repository path, such as an ADR, a design document, or a digest entry, or <path>#<heading> for a heading in it; both must exist. Without one the entry says that the decision rests on none"`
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

// threadDecide answers a thread as the delegate, and refuses any other caller
// before it reads the thread. The session's role and mark are the server's,
// from its own environment over stdio and from the run's credential over HTTP,
// never from the call. It writes no digest entry: that is for the operator's
// own answers.
func (s *server) threadDecide(_ context.Context, _ *mcp.CallToolRequest, in ThreadDecideIn) (*mcp.CallToolResult, ThreadDetail, error) {
	if err := RefuseDecision(SessionEnv{Role: s.role, Story: s.story, StartedBy: s.startedBy}, in.ID); err != nil {
		return nil, ThreadDetail{}, err
	}
	source, err := threads.ParseSource(in.Source)
	if err != nil {
		return nil, ThreadDetail{}, err
	}
	th, err := threads.Decide(s.repo, in.ID, threads.DecideOptions{Confirm: in.Confirm, Answer: in.Answer, Verdict: in.Verdict, Classes: in.Classes, PassedOver: in.PassedOver, Reason: in.Reason, Source: source}, s.now())
	if err != nil {
		return nil, ThreadDetail{}, err
	}
	return nil, s.detail(th), s.mirror(th)
}
