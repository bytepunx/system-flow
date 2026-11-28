package mcpserver

import (
	"context"
	"fmt"
	"log/slog"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const queueAddDescription = "The orchestrator's enqueue of a story in review in the merge queue, while orchestration.permissions.accept_reviews is on (S-0403, ADR-0093): in place of accepting a story it has verified, the orchestrator enqueues it, and the queue lands it as the orchestrator with this evidence. It records with the story who enqueued it (orchestrator) and when, verified, the commit the orchestrator's verifier checked, and evidence, the verifier's report as flai accept --by orchestrator takes it: one Verdict: line and one item \"- <n>: <files>\" per acceptance criterion, naming the changed files that meet it, with no heading. It is refused, and nothing changes, to anyone but the orchestrator; while accept_reviews is off; without verified or evidence; for evidence with a heading in it or that cannot be read so; for a story that flai queue add refuses (not in review, not eligible, naming every reason, or under acceptance.mode pull-request); and, as flai accept --by orchestrator refuses its acceptance, unless verified is the head of the story's branch, every criterion is ticked, every changed file is under the story's touches, no thread on the story or its tasks is open, the evidence names a changed file for every criterion, and the branch changes no path Claude Code protects, naming each condition that fails by its code. keep_removals, each {path, reason}, keeps the removal of main's lines at each path the story's undone record holds, as the accept tool's keep_removals does: it is refused unless orchestration.permissions.keep_removals is on beside accept_reviews, the story's narrative names the path under ## Decisions, and the record holds the path (ADR-0322). The queue records the keeps with the story, leaves each kept path out of its undone_main reason, so a story whose every recorded path is kept is eligible, and lands the story keeping them, writing each under ### Removals kept in its Notes as kept by orchestrator; a path the record gains after the enqueue is not kept. Log each keep with activity_log, naming the story, the path, and the narrative's entry. A story enqueued already keeps its place and what it was enqueued with, and changed is false. Answers the change as flai queue add --json prints it: action, story, changed, by, at, and the queue's state after it. flai queue add <story> --by orchestrator --verified <commit> --evidence <file>, with --keep-removal <path> --reason \"<why>\" for each keep, on the command line enqueues the same way."

// QueueAddIn names the story the orchestrator enqueues and what it vouches
// for it with.
type QueueAddIn struct {
	Project  string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	Story    string `json:"story" jsonschema:"the story in review to enqueue (S-nnnn, any zero padding)"`
	Verified string `json:"verified" jsonschema:"the commit the orchestrator's verifier checked: the head of the story's branch"`
	Evidence string `json:"evidence" jsonschema:"the evidence, as flai accept --by orchestrator takes it: a Verdict: line and one - <n>: <files> item per acceptance criterion, without headings"`
	// KeepRemovals are recorded with the story and passed to its landing
	// (ADR-0322 §5); their type is AcceptIn's, so acceptKeeps checks them
	KeepRemovals []struct {
		Path   string `json:"path" jsonschema:"the path as the story's undone record names it, from the repository's root, such as design/system/workflow.md"`
		Reason string `json:"reason" jsonschema:"why the removal of main's lines at the path is kept, on one line"`
	} `json:"keep_removals,omitempty" jsonschema:"the recorded paths whose removal of main's lines the orchestrator keeps, each with a one-line reason, only while orchestration.permissions.keep_removals is on and the story's narrative names the path under ## Decisions (ADR-0322); the queue lands the story keeping them"`
}

func (in QueueAddIn) project() string { return in.Project }

// queueAdd enqueues the story the call names as the orchestrator, with the
// commit its verifier checked and its evidence, as flai queue add --by
// orchestrator does.
func (s *server) queueAdd(ctx context.Context, _ *mcp.CallToolRequest, in QueueAddIn) (*mcp.CallToolResult, mergequeue.Change, error) {
	// flai guard gives the tool to the orchestrator; a session it does not
	// stand in front of is held the same, as release_publish is (S-0222)
	if !s.orchestrator() {
		return nil, mergequeue.Change{}, fmt.Errorf("queue_add is the orchestrator's, while orchestration.permissions.accept_reviews is on; anyone else enqueues a story with flai queue add %s on the host", in.Story)
	}
	// the queue's eligibility and the evidence's check read git
	if s.runner == nil {
		return nil, mergequeue.Change{}, fmt.Errorf("this flai mcp reads no git history, so it cannot check %s's branch against the evidence; on the host run flai queue add %s --by %s --verified <commit> --evidence <file>", in.Story, in.Story, workitem.ActivityOrchestrator)
	}
	keeps, err := acceptKeeps(workitem.CanonicalID(in.Story), AcceptIn{KeepRemovals: in.KeepRemovals})
	if err != nil {
		return nil, mergequeue.Change{}, err
	}
	var keep []preview.KeptRemoval
	for _, k := range keeps {
		keep = append(keep, preview.KeptRemoval(k))
	}
	ch, err := EnqueueByOrchestrator(execx.Timed(ctx, s.runner), s.repo, in.Story, in.Verified, in.Evidence, keep, s.now(), s.logger)
	if err != nil {
		return nil, mergequeue.Change{}, err
	}
	return nil, ch, nil
}

// EnqueueByOrchestrator enqueues story in repo's merge queue as the
// orchestrator at at, reading git through r, with verified, the commit its
// verifier checked, evidence, its text as given (ADR-0093, S-0403), and
// keep, the removals of main's lines it keeps (ADR-0322 §5), so that the
// queue lands the story as the orchestrator with that evidence, keeping
// them. flai queue add --by orchestrator and the MCP tool queue_add both
// enqueue through it. It is refused, changing nothing, while
// orchestration.permissions.accept_reviews is off; without verified or
// evidence; for evidence with a heading in it, or that preview.ParseEvidence
// cannot read; for a keep of a path named twice, or that
// preview.OrchestratorKeeps refuses, or of a path the story's record does
// not hold; for a story mergequeue.AddWith refuses, a path it undoes of main
// that keep does not name among its reasons; and with a *mergequeue.Refusal
// naming each condition by its code, for a story the orchestrator's
// acceptance would be refused with that commit, evidence, and keep, as flai
// accept --by orchestrator checks them. log takes the acceptance preview's
// warnings; nil logs nothing.
func EnqueueByOrchestrator(r execx.Runner, repo *workitem.Repo, story, verified, evidence string, keep []preview.KeptRemoval, at time.Time, log *slog.Logger) (mergequeue.Change, error) {
	id := workitem.CanonicalID(story)
	if err := repo.OrchestratorPermits(manifest.PermitAcceptReviews, "enqueues a story for the merge queue to land", id); err != nil {
		if len(keep) > 0 {
			return mergequeue.Change{}, fmt.Errorf("rule: %w; its keep_removals need accept_reviews beside keep_removals (ADR-0322)", err)
		}
		return mergequeue.Change{}, fmt.Errorf("rule: %w", err)
	}
	verified, evidence = strings.TrimSpace(verified), strings.TrimSpace(evidence)
	if verified == "" || evidence == "" {
		return mergequeue.Change{}, fmt.Errorf("rule: the orchestrator enqueues %s only with the commit its verifier checked, the head of story/%s, and its evidence, a Verdict: line and one - <n>: <files> item per criterion: give both, --verified and --evidence to flai queue add, verified and evidence to queue_add (ADR-0093)", id, id)
	}
	for i, line := range strings.Split(evidence, "\n") {
		if strings.HasPrefix(line, "#") {
			return mergequeue.Change{}, fmt.Errorf("rule: line %d of the orchestrator's evidence is a heading (%s): write a Verdict: line and - <n>: <files> items without headings, since the queue's landing puts the evidence under ### Accepted by the orchestrator in the story's Notes", i+1, line)
		}
	}
	ev, err := preview.ParseEvidence(evidence)
	if err != nil {
		return mergequeue.Change{}, fmt.Errorf("rule: the orchestrator's evidence for %s cannot be read as ADR-0093 asks: %w", id, err)
	}
	keep, err = distinctKeeps(keep)
	if err != nil {
		return mergequeue.Change{}, err
	}
	if err := preview.OrchestratorKeeps(repo, id, keep); err != nil {
		return mergequeue.Change{}, err
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	vouch := func(it *workitem.Item) error {
		res, err := preview.AcceptWith(r, repo, it, workitem.ActivityOrchestrator, at, log, preview.AcceptOptions{Orchestrator: true, Verified: verified, Evidence: ev, Keep: keep})
		if err != nil {
			return fmt.Errorf("check the orchestrator's evidence for %s before enqueuing it: %w", it.ID, err)
		}
		if err := preview.KeptHeld(it.ID, res.UndoesMain, keep); err != nil {
			return err
		}
		if len(res.OrchestratorBlockers) == 0 {
			return nil
		}
		reasons := make([]mergequeue.Reason, 0, len(res.OrchestratorBlockers))
		for _, b := range res.OrchestratorBlockers {
			reasons = append(reasons, mergequeue.Reason{Kind: b.Code, Text: b.Message})
		}
		return &mergequeue.Refusal{Story: it.ID, Text: fmt.Sprintf("%s is not enqueued: the orchestrator's acceptance of it with this commit and evidence would be refused, so the queue could not land it as the orchestrator (ADR-0093)", it.ID), Reasons: reasons}
	}
	var kept []mergequeue.KeptRemoval
	for _, k := range keep {
		kept = append(kept, mergequeue.KeptRemoval(k))
	}
	return mergequeue.AddWith(r, repo, story, workitem.ActivityOrchestrator, at, mergequeue.AddOptions{Verified: verified, Evidence: evidence, Keep: kept, Vouch: vouch})
}

// distinctKeeps is keep with each path in the form the undone record names
// it, refusing a path named twice, which the landing's flai accept --batch
// would refuse.
func distinctKeeps(keep []preview.KeptRemoval) ([]preview.KeptRemoval, error) {
	var out []preview.KeptRemoval
	for _, k := range keep {
		k.Path = path.Clean(filepath.ToSlash(k.Path))
		if slices.ContainsFunc(out, func(x preview.KeptRemoval) bool { return x.Path == k.Path }) {
			return nil, fmt.Errorf("rule: the keep of the removal at %s is given twice; name each path once", k.Path)
		}
		out = append(out, k)
	}
	return out, nil
}

// addQueueTools registers the orchestrator's enqueue in the merge queue.
func addQueueTools(srv *mcp.Server, p projects) {
	mcp.AddTool(srv, &mcp.Tool{Name: "queue_add", Description: queueAddDescription}, route(p, (*server).queueAdd))
}
