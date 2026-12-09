// Package storystart starts a ready story in one call for flai story start, story_start, and story.start.
package storystart

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	ctxpack "github.com/bytepunx/system-flow/flai/internal/context"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The steps after the move, in the order Start takes them, as StepError
// names them.
const (
	StepStream = "stream"
	StepPrime  = "prime"
	StepInbox  = "inbox"
)

// Options say which story to start, in which project, as whom.
type Options struct {
	Repo   *workitem.Repo
	Runner execx.Runner
	Story  string // the story's ID, in any zero padding
	// Agent is who starts the story: the move's actor, the narrative's
	// agent, and whose inbox is read; "agent" when empty.
	Agent   string
	Session string
	// Host is the host the narrative records; workitem.ThisHost when empty.
	Host string
	// Budget is the prime pack's size, such as 80KB; empty takes the
	// manifest's prime.budget, else flai's default.
	Budget  string
	Now     func() time.Time // time.Now when nil
	Version string           // the running flai's, for the inbox
	// HostBudget reads the host's budget state for the inbox (S-0534); nil
	// leaves it out.
	HostBudget func() []inbox.Budget
	// RelativePaths reports whether to link a new worktree with relative
	// paths, as storygit.OpenOptions has it; nil links an ordinary one.
	RelativePaths func() bool
	Log           *slog.Logger // nil discards
}

// Result is what a start did. After a failed step it holds what the steps
// before it did.
type Result struct {
	Story    Moved              `json:"story"`
	Followed *workitem.Followed `json:"followed"`
	Worktree string             `json:"worktree"`
	Branch   string             `json:"branch"`
	// From is where the branch came from, as storygit.Opened.From says it.
	From  string        `json:"from"`
	Pack  *ctxpack.Pack `json:"pack"`
	Inbox *inbox.Inbox  `json:"inbox"`
}

// Moved is the started story after its move, with the move's warnings.
type Moved struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Status   string   `json:"status"`
	Warnings []string `json:"warnings"`
}

// Refused is Begin's refusal, made before anything changed: the story is not
// ready, or the board holds it.
type Refused struct {
	Story  string
	Status string
	// Hold is the board's hold on the story, nil when it was refused for its
	// state.
	Hold *workitem.Hold
	// Started says the story sits in a state of kind active already: another
	// agent pulled it, or its own agent did before.
	Started bool
	Reason  string // why, and what clears it
}

func (e *Refused) Error() string { return e.Reason }

// StepError is a step after the move that failed: the story stays in
// progress, and Finish is the command that does what the step did not.
type StepError struct {
	Story  string
	Step   string
	Finish string
	Err    error
}

func (e *StepError) Error() string {
	return fmt.Sprintf("%s is in progress, but its %s step failed: %v; finish it with %s", e.Story, e.Step, e.Err, e.Finish)
}

func (e *StepError) Unwrap() error { return e.Err }

// Start refuses a story that is not ready or that the board holds, and
// otherwise moves it to in-progress as flai move does, its epic following,
// then opens its narrative and its branch in a worktree as flai stream open
// does, builds its prime pack within the budget, and reads the agent's
// inbox. A refusal is a *Refused; a step that fails after the move is a
// *StepError, returned with what the steps before it did.
func Start(ctx context.Context, o Options) (Result, error) {
	if o.Repo == nil || o.Runner == nil {
		return Result{}, errors.New("storystart needs a project and a runner")
	}
	if o.Agent == "" {
		o.Agent = "agent"
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Host == "" {
		o.Host = workitem.ThisHost()
	}
	if o.Log == nil {
		o.Log = slog.New(slog.DiscardHandler)
	}
	story, err := o.Repo.Get(o.Story)
	if err != nil {
		return Result{}, fmt.Errorf("start %s: %w; give the ID of a ready story", o.Story, err)
	}
	now := o.Now()
	moved, err := Begin(o.Repo, story, o.Agent, now, o.Log)
	if err != nil {
		return Result{}, err
	}
	warnings := moved.Warnings
	if warnings == nil {
		warnings = []string{}
	}
	res := Result{Story: Moved{ID: story.ID, Title: story.Title, Status: story.Status, Warnings: warnings}, Followed: moved.Followed}

	if err := openStream(o, story, now, &res); err != nil {
		return res, &StepError{Story: story.ID, Step: StepStream, Finish: "flai stream open " + story.ID + ", then flai prime --story " + story.ID, Err: err}
	}
	if res.Pack, err = ctxpack.ForStory(o.Repo, story.ID, o.Budget); err != nil {
		return res, &StepError{Story: story.ID, Step: StepPrime, Finish: "flai prime --story " + story.ID, Err: err}
	}
	// the story's threads listed, the others counted (ADR-0179)
	in, err := inbox.Read(ctx, inbox.Options{Repo: o.Repo, Agent: o.Agent, Story: story.ID, Own: story.ID, Now: o.Now, Runner: o.Runner, Version: o.Version, Budget: o.HostBudget})
	if err != nil {
		return res, &StepError{Story: story.ID, Step: StepInbox, Finish: "the MCP tool inbox", Err: fmt.Errorf("read %s's inbox: %w", o.Agent, err)}
	}
	res.Inbox = &in
	return res, nil
}

// Fit is res cut to ctxpack.PartLimit bytes of JSON, the answer story_start
// and flai story start --json give (ADR-0104, ADR-0179).
//
// The pack is part 1 as prime cuts it, so that prime's parts 2 on follow,
// with the inbox whole when the answer fits with it, else with its oldest
// changes left out, counted in changes_omitted. When part 1 does not fit
// even with no changes, the pack is its header alone, without a part number,
// and every part is read with prime; the inbox is whole again, its oldest
// changes left out and then its threads' last entries shortened, counted in
// entries_shortened, as far as the answer needs.
func Fit(res Result) Result {
	res.Pack = res.Pack.Parts(ctxpack.PartLimit)[0]
	whole := res.Inbox
	if fitInbox(&res, whole) && (whole == nil || res.Inbox.EntriesShortened == whole.EntriesShortened) {
		return res
	}
	head := *res.Pack
	head.PartNumber, head.README = 0, nil
	head.Conventions, head.Omitted, head.Items = []ctxpack.Convention{}, []string{}, []ctxpack.Item{}
	head.Catalog = ctxpack.Catalog{NotLoaded: []ctxpack.Entry{}, InPart: []ctxpack.Entry{}}
	res.Pack = &head
	fitInbox(&res, whole)
	return res
}

// fitInbox cuts a copy of whole in res, as inbox.Fit does, until res fits
// ctxpack.PartLimit bytes, and reports whether it does; whole stays whole.
func fitInbox(res *Result, whole *inbox.Inbox) bool {
	size := func() int { return encodedSize(*res) }
	if whole == nil {
		return size() <= ctxpack.PartLimit
	}
	in := *whole
	res.Inbox = &in
	return inbox.Fit(&in, ctxpack.PartLimit, size)
}

// encodedSize is how many bytes v encodes to as JSON as flai story start
// --json prints it, indented, which is never fewer than the MCP tool
// story_start's compact answer (ADR-0179).
func encodedSize(v any) int {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err) // a start's result holds strings, numbers, and lists, which always encode
	}
	return len(b) + 1 // the encoder's newline
}

// Begin makes story's pull transition as agent, the transition with the pull
// effect out of the queue state the workflow names, to in-progress on the
// baseline, its epic following, or refuses it with a *Refused when it is not
// in that state or the board holds it (ADR-0153, ADR-0301 §3).
func Begin(repo *workitem.Repo, story *workitem.Item, agent string, now time.Time, log *slog.Logger) (*workitem.MoveResult, error) {
	pull, err := pullOf(repo.Flow())
	if err != nil {
		return nil, fmt.Errorf("start %s: %w", story.ID, err)
	}
	if err := refuse(repo, story, pull); err != nil {
		return nil, err
	}
	moved, err := repo.TransitionAll(story, pull.To, agent, "", now, false)
	if err != nil {
		return nil, fmt.Errorf("move %s to %s: %w", story.ID, pull.To, err)
	}
	for _, w := range moved.Warnings {
		log.Warn("workflow policy warning", "component", "workitem", "item", story.ID, "detail", w)
	}
	log.Info("story started", "component", "storystart", "story", story.ID, "agent", agent)
	return moved, nil
}

// pullOf is the story's pull transition in flow: the first transition a
// story takes that gives the pull effect, from ready to in-progress on the
// baseline, or why there is none.
func pullOf(flow workflow.Workflow) (workflow.Transition, error) {
	t, ok := flow.WithEffect(workitem.Story, workflow.EffectPull)
	if !ok || len(t.From) == 0 {
		return workflow.Transition{}, fmt.Errorf("the workflow gives a story no transition with the %s effect, so no story starts (ADR-0301 §3)", workflow.EffectPull)
	}
	return t, nil
}

// refuse says why story may not start, or nil: it is not a story in the
// queue state the pull transition leaves, ready on the baseline, or the
// board holds it, as inbox and wait_for_work judge it (S-0128).
func refuse(repo *workitem.Repo, story *workitem.Item, pull workflow.Transition) error {
	flow := repo.Flow()
	queue := pull.From[0]
	st, _ := flow.State(story.Status)
	r := &Refused{Story: story.ID, Status: story.Status}
	switch {
	case story.Type != workitem.Story:
		r.Reason = fmt.Sprintf("%s is not a story but of type %s: flai story start starts a %s story", story.ID, story.Type, queue)
	case st.Kind == workflow.KindActive:
		r.Started = true
		r.Reason = fmt.Sprintf("%s is in progress already, so it was not moved: take it up with flai stream open %s and flai prime --story %s", story.ID, story.ID, story.ID)
	case !slices.Contains(pull.From, st.Name):
		r.Reason = fmt.Sprintf("%s is %s, not %s: only a %s story starts; pull the first %s story the inbox lists instead", story.ID, story.Status, queue, queue, queue)
	}
	if r.Reason != "" {
		return r
	}
	items, err := repo.List(true)
	if err != nil {
		return fmt.Errorf("start %s: read the work items to judge its holds: %w", story.ID, err)
	}
	holds := repo.Holds(items)
	if h := holds.Of(story); h != nil {
		r.Hold = h
		r.Reason = fmt.Sprintf("%s is %s; %s", story.ID, h.Reason, heldAdvice(story.ID, h, holds.Claim(story)))
		return r
	}
	return nil
}

// heldAdvice is what to do about hold on story, whose claim is claim: a story
// held no-touches by its own empty claim is cleared by declaring its touches,
// which its own agent does rather than pull another (I-0301); any other hold
// is waited out by pulling the next story.
func heldAdvice(id string, hold *workitem.Hold, claim []string) string {
	if hold.Code == workitem.HoldNoTouches && len(claim) == 0 {
		return fmt.Sprintf("nothing was changed; declare the paths it changes with flai touches %s --add <path>... (or item_edit with touches) and call story_start again", id)
	}
	return "nothing was changed, so pull the first ready story the inbox lists that is not held"
}

// openStream opens story's narrative, or takes up the one it has when it was
// begun before and sent back, writes the stream index again, and checks the
// story's branch out in its worktree, recording where in res.
func openStream(o Options, story *workitem.Item, now time.Time, res *Result) error {
	opt := workitem.StreamOptions{Agent: o.Agent, Session: o.Session, Host: o.Host, Now: now}
	_, err := o.Repo.OpenStream(story, opt)
	var exists *workitem.StreamExistsError
	reopen := errors.As(err, &exists)
	if reopen {
		_, err = o.Repo.ReopenStream(story, opt)
	}
	if err != nil {
		return fmt.Errorf("open %s's narrative: %w", story.ID, err)
	}
	items, err := o.Repo.List(false)
	if err != nil {
		return fmt.Errorf("list the work items for the stream index: %w", err)
	}
	if err := o.Repo.WriteIndex(items, now); err != nil {
		return fmt.Errorf("write the stream index: %w", err)
	}
	opened, err := storygit.Open(storygit.OpenOptions{Runner: o.Runner, Repo: o.Repo, Story: story.ID, FromRemote: reopen, RelativePaths: o.RelativePaths, Log: o.Log,
		BeforeNew: issues.BeforeNewBranch(o.Runner, o.Repo, story.ID, o.Log.Info, o.Log.Warn)})
	if err != nil {
		return fmt.Errorf("narrative opened but the branch was not: %w", err)
	}
	res.Worktree, res.Branch, res.From = opened.Worktree, opened.Branch, opened.From
	return nil
}
