package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const resolveDescription = "The orchestrator's request that flai serve rebase and resolve a story in review, while orchestration.permissions.accept_reviews is on (ADR-0331, ADR-0313): flai accept <story> --resolve --by orchestrator --json, run by flai on the host, as accept runs flai accept (ADR-0278). The job rebases story/<story> onto the main branch and closes the story out at the rebased head, with no agent and no model. flai takes the request only while the verify is what holds the story: its last flai verify did not pass, passed at a commit other than its branch's head, or the acceptance preview lists verify_behind_main. Ask for the story's close-out once with verify first; call resolve when that close-out does not pass or the preview lists verify_behind_main, in place of a thread asking the operator to send the story back. It answers at once with the job: its id, whether this request started it or one of the story was running already, its log, and what it does, or with held when flai serve holds the request until it has restarted on a newer flai. The job ends with a verified event for the story: passed, the story stays in review, ready to accept or enqueue; stopped or failed, the job has sent the story back to its agent with a thread naming the paths or the step, and there is nothing more to do. It accepts nothing and merges nothing. It is refused, and nothing runs, to anyone but the orchestrator; while accept_reviews is off; for a story not in review or one nothing holds; for a story held only by what a rebase and resolve does not settle, such as an open thread, an unticked criterion, or a line its branch undoes on main, naming those blockers, which stay the operator's; and when flai serve does not take the request. The orchestrator's alone."

// ResolveIn names the story in review whose rebase and resolve the
// orchestrator asks for.
type ResolveIn struct {
	Project string `json:"project,omitempty" jsonschema:"the project, by key or folder: needed only when the server serves more than one"`
	Story   string `json:"story" jsonschema:"the story in review to rebase and resolve (S-nnnn, any zero padding)"`
}

func (in ResolveIn) project() string { return in.Project }

// Resolved is what flai accept --resolve --json answered: the job flai serve
// runs for the story, or that it holds the request.
type Resolved struct {
	Story   string `json:"story" jsonschema:"the story the job rebases and resolves"`
	Job     string `json:"job,omitempty" jsonschema:"the job's id, which its verified event names"`
	Started bool   `json:"started,omitempty" jsonschema:"true when this request started the job"`
	Running bool   `json:"running,omitempty" jsonschema:"true when a job of the story was running already, so nothing more started"`
	Log     string `json:"log,omitempty" jsonschema:"where the job's output is kept"`
	Reason  string `json:"reason" jsonschema:"what the job does, or why flai serve holds the request"`
	Held    bool   `json:"held,omitempty" jsonschema:"true when flai serve holds the request until it has restarted on a newer flai, which then starts the job"`
}

// resolve asks flai serve on the host for the orchestrator's rebase and
// resolve of a story in review, through the Accepter flai mcp gives the
// server (ADR-0331).
func (s *server) resolve(ctx context.Context, _ *mcp.CallToolRequest, in ResolveIn) (*mcp.CallToolResult, Resolved, error) {
	id := workitem.CanonicalID(strings.TrimSpace(in.Story))
	if !s.orchestrator() {
		return nil, Resolved{}, fmt.Errorf("resolve is the orchestrator's, while orchestration.permissions.accept_reviews is on; the operator asks for %s's rebase and resolve with flai accept %s --resolve on the host, or from the board", id, id)
	}
	if err := s.repo.OrchestratorPermits(manifest.PermitAcceptReviews, "asks for a story's rebase and resolve", id); err != nil {
		return nil, Resolved{}, err
	}
	if s.accepter == nil {
		return nil, Resolved{}, fmt.Errorf("this flai mcp cannot run flai accept on the host: on the host run flai accept %s --resolve --by %s", id, workitem.ActivityOrchestrator)
	}
	p := channel.Project{Key: s.key, Name: s.repo.Manifest.Name, Root: projectRoot(s.repo)}
	w, e := s.accepter.Resolve(ctx, p, "mcp.resolve", s.orchestratorBy(), id)
	if e != nil {
		return nil, Resolved{}, acceptRefused(e)
	}
	var said struct {
		ID      string `json:"id"`
		Job     string `json:"job"`
		Started bool   `json:"started"`
		Running bool   `json:"running"`
		Log     string `json:"log"`
		Reason  string `json:"reason"`
		Held    bool   `json:"held"`
	}
	if err := json.Unmarshal(w.Data, &said); err != nil {
		return nil, Resolved{}, fmt.Errorf("flai accept %s --resolve answered what is not its answer: %w", id, err)
	}
	if said.ID == "" {
		said.ID = id
	}
	return nil, Resolved{Story: said.ID, Job: said.Job, Started: said.Started, Running: said.Running, Log: said.Log, Reason: said.Reason, Held: said.Held}, nil
}

// addResolveTools registers the orchestrator's rebase and resolve on the
// host.
func addResolveTools(srv *mcp.Server, p projects) {
	mcp.AddTool(srv, &mcp.Tool{Name: "resolve", Description: resolveDescription}, route(p, (*server).resolve))
}
