package mcpserver

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// primeInstructions tells an agent to prime with its story's pack, which
// story_start answers (S-0274), and to fetch what the pack briefs (ADR-0049,
// S-0148).
const primeInstructions = "When you start a story with story_start, its answer holds the story's prime pack, or its first part; when you take up a story of yours again, call prime with it. The pack holds the conventions that apply and what the story names, whole, briefs the design and ADRs its topics and links select, and loads the digest entries that bear on the story, what past stories decided and the operator answered, within a size budget, in parts: read every part, calling prime with the story and part, up to parts. A brief is not the document: when one bears on the story, read it, or its section that does, with doc_get and its heading before relying on it or changing what it describes, and find sections by their words with doc_search."

const inboxDescription = "What needs this agent: unresolved threads awaiting you (ADR-0181), awaiting 'you' when you take part in the thread or it is on your own story or a task of it and the last entry is not yours, but not on a thread you opened while a recommendation on it awaits the operator's confirmation; else 'operator' when it awaits the operator, else 'other'; awaiting_you counts 'you' only, all lists the rest too, and the orchestrator's role lists the 'operator' ones without it; a decision by the delegate on a thread is the answer, as the operator's is (ADR-0433); the stories ready to pull in pull order with can_pull, false while the in-progress limit is full or review is full, and pull_hold saying which (one whose touches overlap a story in progress where a trial merge of that story's branch at its base conflicts or cannot run, or that names in after a story not yet done, carries held with the reason and what clears it: it is not offered), and the changes others made to work items since this agent last looked, reported once: at most 50, newest kept, with changes_omitted counting the older ones left out. " + eventKindsDescription + " A first look covers 24 hours of stories and epics only. Filter by story to see only threads on a story and its tasks. awaiting_operator lists each story in progress that awaits the operator on a thread, whoever opened it, with its id, title, and thread, as the reason of the block flai serve wrote on it names it (ADR-0205, ADR-0410); absent when none does. messages lists the open conversations of this session's own story (FLAI_STORY, else agent-S-nnnn in the agent's name, else the story branch checked out) with the agents of other open stories (ADR-0120), in ID order, each with id, title, with (the other story), about (the paths it is about), updated, entries, last (the newest entry: at, author, story, text, and settled), and awaiting: 'you' when it awaits your story, so answer it with message_reply before you go on, empty while its newest entry from a story is settled, a reply that asks nothing, so that it awaits neither story and no reply is owed (ADR-0154), else 'other'. It is absent when there are none or the session has no story; a conversation that reads as closed is left out, and none counts in awaiting_you, which counts threads only."

// projects is what the tools are served for: one project, or every project
// in a folder (S-0101).
type projects interface {
	all() []*server
	// pick is the project a tool call names: by key or folder, or none when
	// there is only one.
	pick(name string) (*server, error)
	// permissionHold is how long permission_prompt holds a write for an
	// answer (ADR-0215).
	permissionHold() time.Duration
}

type single struct{ s *server }

func (o single) all() []*server { return []*server{o.s} }

func (o single) permissionHold() time.Duration { return o.s.permissionHold }

func (o single) pick(name string) (*server, error) {
	if name == "" || name == o.s.key || name == projectRoot(o.s.repo) {
		return o.s, nil
	}
	return nil, fmt.Errorf("this server serves only %s (%s), not %q", o.s.key, projectRoot(o.s.repo), name)
}

// scoped is a tool input that can name its project.
type scoped interface{ project() string }

// route serves a per-project tool for the project the call names.
func route[In scoped, Out any](p projects, h func(*server, context.Context, *mcp.CallToolRequest, In) (*mcp.CallToolResult, Out, error)) mcp.ToolHandlerFor[In, Out] {
	return func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		s, err := p.pick(in.project())
		if err != nil {
			var zero Out
			return nil, zero, err
		}
		return h(s, ctx, req, in)
	}
}

// addProjectTools registers the tools that act on one project.
func addProjectTools(srv *mcp.Server, p projects) {
	mcp.AddTool(srv, &mcp.Tool{Name: "thread_get", Description: "One thread with all of its dated entries. A thread that asks the operator to waive acceptance criteria carries waiver_ask, what became of each: ticked, waived, by whom, when, and why, reworded or removed since, or neither, those numbered in unsettled (ADR-0408). One that asks the delegate to agree to the acceptance of a story that changes a protected path carries acceptance_ask, what became of it: no decision yet, an agreement that stands, or one that fell and why (ADR-0433). An entry with decision is the delegate's answer in the operator's place, which counts as the operator's does (ADR-0433)."}, route(p, (*server).threadGet))
	mcp.AddTool(srv, &mcp.Tool{Name: "thread_open", Description: "Open a thread on a repository path (optionally a heading in it) or a work item ID, to ask the designer a question or record a discussion. A work item that is done, cancelled, or archived, named by its ID or its file's path, is refused (ADR-0365): open the thread on a document or an open story instead. With operator_only the thread is the operator's alone: its answer is an act only the operator can carry out, such as an operator's setting in system-flow.yaml, a settings page, or anything outside the repository, and flai serve never confirms a recommendation on it after orchestration.permissions.confirm_after (ADR-0345). With needs_credential only the operator answers the thread, and neither the delegate nor flai serve's timeout does (ADR-0433): a question needs a credential when answering it means giving, creating, renewing, revoking, or widening a key, a token, a password, or a login, and using one the project already has is no such question. To ask the operator to waive acceptance criteria of a story, name them in ask_waiver by their numbers, with on the story: the operator then gets a button that waives them, thread_get says what became of each, and the thread is not resolved in silence while one is neither ticked nor waived (ADR-0408). The orchestrator asks the delegate to agree to the acceptance of a story in review that changes a protected path with ask_acceptance, with on the story. The thread is then the delegate's to decide, and thread_get says what became of it. It is refused, naming what is off, while the delegate's host action, its class protected_paths, or accept_reviews is off: ask the operator then (ADR-0433)."}, route(p, (*server).threadOpen))
	mcp.AddTool(srv, &mcp.Tool{Name: "thread_reply", Description: "Add an entry to a thread as this agent. A reply from anyone but the opener marks the thread answered. A decision by the delegate, which thread_decide writes, is the answer, as the operator's is (ADR-0433). With recommendation true the reply is a recommendation (ADR-0090): the thread keeps its status and awaits the operator, who confirms it with flai thread confirm or on the dashboard, or answers otherwise. With orchestration.permissions.confirm_after set, flai serve confirms the orchestrator's recommendation on a thread a story's agent or a planner opened once it has waited that long with no answer from the operator; operator_only, with recommendation, marks one on money, a host change, or an act only the operator can carry out as the operator's alone, which flai serve never confirms (ADR-0206, ADR-0345); nor does it confirm one on a thread its opener marked for the operator alone. source cites what the reply rests on, <path> or <path>#<heading>, which must exist: an ADR, a design section, a convention, or a digest entry, design/digest/D-nnnn-<slug>.md, the answer the operator gave last time. The orchestrator's reply is logged in its activity document with its source. The operator's answer on a thread someone else opened becomes a digest entry at once, or is added to the entry citing the thread, named in digest with its id, path, and action, or the warning when none could be written; the answer is saved either way (S-0433)."}, route(p, (*server).threadReply))
	mcp.AddTool(srv, &mcp.Tool{Name: "thread_decide", Description: threadDecideDescription + threadLeaveDescription}, route(p, (*server).threadDecide))
	mcp.AddTool(srv, &mcp.Tool{Name: "thread_resolve", Description: "Close a thread, optionally saying what settled it. On a thread opened with ask_waiver the entry says first which criteria are waived and which are neither ticked nor waived; while one is neither and nobody has answered since the opener last wrote, the resolve is refused without a reason, to the agent that opened it too: to withdraw the ask, say why (ADR-0408). Resolving never waives: the operator does, or the delegate with thread_decide."}, route(p, (*server).threadResolve))
	mcp.AddTool(srv, &mcp.Tool{Name: "item_get", Description: "A work item by ID (any zero padding): front matter, body, and children. A story carries waivers, the operator's approvals that it goes to review and is accepted with a criterion unticked (ADR-0379, ADR-0406), each with the criterion's words, the reason, and who waived it and when: a criterion waived there needs no tick from the story's agent, nor asking for again. It carries evidence too, for each ticked criterion the commit, the files, and the test that show it met, or a formula step's task, with who ticked it and when (ADR-0404). A story under pull-request acceptance carries pull_request once flai serve has read its pull request (ADR-0167): its url, each required check's name, state, and log link, and each review's author and state, as flai serve last read them, from what it keeps and without the forge; pull_request_error says why that could not be read. A story in a project whose kluster host action is on and whose manifest's kluster: block names a deploy carries kluster, what its namespace shows at its branch's head, read live (ADR-0292 §3, §6): its last deploy and its last checks run, each with its commit and outcome, the deploy with asked_by, ended_at, and its steps' logs, the checks run with its log, and whether each passed at the head; passed, whether all that must pass there did; and the commands and MCP tools that deploy and check it; kluster_error says why that could not be read."}, route(p, (*server).itemGet))
	mcp.AddTool(srv, &mcp.Tool{Name: "item_new", Description: "Create a work item (S-0103): a story (with an epic or none), a task under its story, or an epic. A story gets the project's default agent (harness, model, config, and roles for its sub-agents) with anything given in agent winning; an agent that names a provider is refused, since a harness carries its own (ADR-0369). after names what it waits for: a story's stories, a task's tasks of the same story; an entry that does not exist, a task of another story, or a cycle is refused. When a body or after is given, flai check runs with the item in place, the markdown lint with it, and refuses it, leaving nothing, if it reports anything the item introduces, such as a section of the template the body leaves out (S-0209). draft makes a story a draft (S-0199), which cannot go to ready until the operator finalizes it: give it for a story you wrote for the operator to review. Written to the repository as flai story new writes it; nothing is committed."}, route(p, (*server).itemNew))
	mcp.AddTool(srv, &mcp.Tool{Name: "issue_new", Description: issueNewDescription}, route(p, (*server).issueNew))
	mcp.AddTool(srv, &mcp.Tool{Name: "issue_bump", Description: issueBumpDescription}, route(p, (*server).issueBump))
	mcp.AddTool(srv, &mcp.Tool{Name: "issue_close", Description: issueCloseDescription}, route(p, (*server).issueClose))
	mcp.AddTool(srv, &mcp.Tool{Name: "issue_story", Description: issueStoryDescription}, route(p, (*server).issueStory))
	mcp.AddTool(srv, &mcp.Tool{Name: "adr_new", Description: adrNewDescription}, route(p, (*server).adrNew))
	mcp.AddTool(srv, &mcp.Tool{Name: "message_send", Description: messageSendDescription}, route(p, (*server).messageSend))
	mcp.AddTool(srv, &mcp.Tool{Name: "message_reply", Description: messageReplyDescription}, route(p, (*server).messageReply))
	mcp.AddTool(srv, &mcp.Tool{Name: "message_escalate", Description: messageEscalateDescription}, route(p, (*server).messageEscalate))
	mcp.AddTool(srv, &mcp.Tool{Name: "message_get", Description: messageGetDescription}, route(p, (*server).messageGet))
	mcp.AddTool(srv, &mcp.Tool{Name: "message_share", Description: messageShareDescription}, route(p, (*server).messageShare))
	mcp.AddTool(srv, &mcp.Tool{Name: "item_edit", Description: "Change an item's own words (S-0103): title, nature, tags, touches, parent, body, a story's or epic's topics (what it is about beyond its components; an empty list removes them), a story's or a task's after (what it waits for: a story's stories, a task's tasks of the same story; an empty list removes them), and a story's agent (agent replaces it; clear_agent removes it). Planning data (S-0199): draft true makes a backlog story a draft (finalizing one is the operator's, so draft false is refused, but to the orchestrator, which finalizes a draft flai promote --drafts finds complete with draft false and nothing else, S-0219); cost_of_delay on a story or epic sets its inputs (revenue_per_week, penalty_per_week, time_lost_per_cycle) and value, the amounts in the project's currency; forecast on a story sets its duration, delivery, and basis. In both, only the keys given change and an empty string removes a text key; clear_cost_of_delay and clear_forecast remove the block, and with the block given replace it, which is how one amount is removed. A forecast records you as who set it, and when; a cost of delay records it for its inputs and its value apart, each when you change it (ADR-0080). Only what is given changes. Give the hash item_get returned so that a change made meanwhile is refused instead of overwritten. Nothing is committed."}, route(p, (*server).itemEdit))
	mcp.AddTool(srv, &mcp.Tool{Name: "criteria_tick", Description: criteriaTickDescription}, route(p, (*server).criteriaTick))
	mcp.AddTool(srv, &mcp.Tool{Name: "stream_state", Description: streamStateDescription}, route(p, (*server).streamState))
	mcp.AddTool(srv, &mcp.Tool{Name: "story_start", Description: storyStartDescription}, route(p, (*server).storyStart))
	mcp.AddTool(srv, &mcp.Tool{Name: "task_done", Description: taskDoneDescription}, route(p, (*server).taskDone))
	mcp.AddTool(srv, &mcp.Tool{Name: "item_move", Description: "Transition a work item with the workflow rules enforced. Moving an item to cancelled also cancels everything open under it, resolves the threads open on all of it (ADR-0365), and the result lists what went with it in cancelled and the threads in resolved_threads. Moving a story moves its epic with it when that changes where its stories put the epic (the first story to ready or in-progress, the last to review, or a move back), and followed says the state the epic was in and the state it reached. Refuses to move a story or epic to done: acceptance is the operator's, or the orchestrator's through flai accept --by orchestrator while orchestration.permissions.accept_reviews is on (ADR-0093), never item_move's. Refuses to move a draft story to ready: finalizing it is the operator's. The orchestrator moves to ready only a story flai promote --candidates lists, while the ready column is under its WIP limit (S-0219). Refuses to move a story to review while its worktree has uncommitted changes: commit them first."}, route(p, (*server).itemMove))
	mcp.AddTool(srv, &mcp.Tool{Name: "doc_get", Description: "A markdown document under the design, docs, or wip folders, by repository path: its front matter and its body, or, given a heading, only that section and the sections below it (ADR-0049). A heading is its text, a heading path such as Commands › flai prime, or its anchor slug; one that names no section, or more than one, is refused with the headings to choose from."}, route(p, (*server).docGet))
	mcp.AddTool(srv, &mcp.Tool{Name: "doc_search", Description: "Search the sections of the design and docs folders, the conventions among them, by BM25 against a query (ADR-0049): at most 20, best first, each with its path, the document's title, its heading path below the title, its line, its first lines, and its size. Sections are cut as the prime pack cuts them, each down to the next heading of any level. Fetch one with doc_get and its heading."}, route(p, (*server).docSearch))
	mcp.AddTool(srv, &mcp.Tool{Name: "prime", Description: "The context pack for a story (ADR-0047), fitted to a size budget (ADR-0049), as flai prime --story --json prints it, in parts of at most 40,000 bytes of JSON each (ADR-0104): every result gives part and parts, so call prime again with the same arguments and part 2, and so on up to parts, and read every part before you start. The pack holds the story's topics and where each came from; the budget, the pack's size, and exceeded naming the part that takes it over (conventions, named, or briefs; nothing is ranked then, the digest entries still load within their eighth, and briefs are never cut); each convention the story's agent reads, those whose roles are empty or list story (ADR-0068), with the sections its topics leave out taken out, and one line per section left out; the number of open issues; then items, each with its step, reason, size, and text: what the story, its epic, and its tasks name, whole (named), except a document named only by its path written out and larger than an eighth of the budget, briefed with the reason named in <ID> (ADR-0050); a brief of each design and tech file its topics select, as its first paragraph and heading outline, and of each ADR its topics or one link step reach, as its decision sentence (briefed, with whole giving the document's size); the digest entries its topics other than all or its claim select, never an absorbed one, ranked against the story, each with its id and the reason path: <claimed path> or topics: <topics>, then rank n, a compacted one with no text, while they stay within an eighth of the budget, and the pack within the budget when it was within it before the step (digest; ADR-0194): cite the D-nnnn of one you rely on; and the sections ranked highest against the story, cut at their own headings, while the budget has room (ranked); and a catalog of the documents neither loaded nor briefed. Read a briefed document, or the section of it that bears on the story, with doc_get and its heading before changing what it describes, and find sections by their words with doc_search. budget is a size such as 80KB; the default is the project's prime.budget, else 80KB. A sub-agent the story's agent hands work to gives role, explore or verify (ADR-0059), and gets a smaller pack, half the budget: the conventions whose roles are empty or list it, the story's goal and acceptance criteria (goal), and briefs, never bodies, of what the story names, what its topics and one link step select, and the digest entries the story's pack selects, while the budget has room (briefs_left_out counts the rest); no issues, nothing ranked, no catalog. A strategic agent, one that works above a story, gives role plan, orchestrate, analyze, or curate: the planner with epic or story, the orchestrator, the analyzer, and the curator with neither, for the whole project. Its pack, in the full budget, has no story but item, the planner's epic or story; its topics are the role's (planning, orchestration, analysis, or digest and planning) and the item's; it holds the conventions whose roles are empty or list the role, without the README, the open issues, for the planner what the item names (a story's with its epic and tasks, an epic's alone) and the sections ranked highest against it, briefs of the design its topics select, for the orchestrator the digest's answers and recommendations ranked against the title and first entry of each thread awaiting the operator, with the reason thread TH-nnnn; rank n, within an eighth of the budget (digest; ADR-0194), and a catalog. The orchestrator gives reasons too, those its start prompt names (ADR-0209 §3, ADR-0217), and gets in place of that pack the role's conventions once, with the sections those reasons do not need left out, and per reason, as its reason, what it needs: a thread and its item, a review's story and its last verify result, the planned item, its children, and the planner's thread, the draft, release_evaluate's figures, or the board and promote_candidates; with the digest's answers ranked against the reasons' threads, and no briefs or catalog. reasons are refused with another role and with epic or story, and an unknown reason naming the forms a reason takes. A role a project defines in a role file under design/workflows/roles (ADR-0207) is a strategic agent too, given as role: its pack takes the topics its file names and, when its file's item names epic or story, the item given as epic or story; a role file for a built-in role gives it its topics and item kinds. A role no file defines, an item kind its file does not take, and a role file that does not parse are refused, naming the defined roles or the file's finding. When an entry answers a thread's question, cite its path as the source on thread_reply and its D-nnnn in the reply."}, route(p, (*server).prime))
	mcp.AddTool(srv, &mcp.Tool{Name: "verify", Description: verifyDescription}, route(p, (*server).verify))
	mcp.AddTool(srv, &mcp.Tool{Name: "kluster_deploy", Description: klusterDeployDescription}, route(p, (*server).klusterDeploy))
	mcp.AddTool(srv, &mcp.Tool{Name: "kluster_checks", Description: klusterChecksDescription}, route(p, (*server).klusterChecks))
	mcp.AddTool(srv, &mcp.Tool{Name: "kluster_teardown", Description: klusterTeardownDescription}, route(p, (*server).klusterTeardown))
	mcp.AddTool(srv, &mcp.Tool{Name: "who_touches", Description: "In-progress and in-review items whose touches cover a path; ask before editing a path someone else is working on."}, route(p, (*server).whoTouches))
	mcp.AddTool(srv, &mcp.Tool{Name: "agent_start", Description: agentStartDescription}, route(p, (*server).agentStart))
	mcp.AddTool(srv, &mcp.Tool{Name: "agent_restart", Description: agentRestartDescription}, route(p, (*server).agentRestart))
	mcp.AddTool(srv, &mcp.Tool{Name: "plan", Description: planDescription}, route(p, (*server).plan))
	mcp.AddTool(srv, &mcp.Tool{Name: "analyze", Description: analyzeDescription}, route(p, (*server).analyze))
	mcp.AddTool(srv, &mcp.Tool{Name: "curate", Description: curateDescription}, route(p, (*server).curate))
	mcp.AddTool(srv, &mcp.Tool{Name: "role_run", Description: roleRunDescription}, route(p, (*server).roleRun))
	mcp.AddTool(srv, &mcp.Tool{Name: "activity_log", Description: activityLogDescription}, route(p, (*server).activityLog))
	srv.AddTool(&mcp.Tool{Name: "permission_prompt", Description: permissionPromptText(p.permissionHold()), InputSchema: permissionInputSchema}, permissionRoute(p))
	mcp.AddTool(srv, &mcp.Tool{Name: "board", Description: "The kanban board as flai board --json prints it: cards per column, WIP limits, the pull order, and limit breaches; a ready story whose touches overlap a story in progress where a trial merge of that story's branch at its base conflicts or cannot run, or that names in after a story not yet done, carries held with the reason and what clears it; and queue, the merge queue as flai queue --json gives it: the eligible stories in review in order, the reasons of the others, and the batch and its step, or off with the reason under pull-request acceptance. Stories only unless all is set."}, route(p, (*server).board))
	mcp.AddTool(srv, &mcp.Tool{Name: "test", Description: testDescription}, route(p, (*server).test))
	mcp.AddTool(srv, &mcp.Tool{Name: "versions", Description: versionsDescription}, route(p, (*server).versions))
	addOrchestrateTools(srv, p)
	addQueueTools(srv, p)
	addAcceptTools(srv, p)
	addResolveTools(srv, p)
	addSharedTools(srv, p)
	addSubprojectTools(srv, p)
}

// ---- a folder of projects (S-0101) ----

// folder serves every project in a folder, found again every Rescan, so that
// one created or imported while the agent works joins without a restart.
type folder struct {
	root   string
	opt    Options
	rescan time.Duration

	mu      sync.Mutex
	byRoot  map[string]*server
	list    []*server
	scanned time.Time
	refused map[string]string // why a project was left out, as last logged

	// when wait_for_work last answered, across every project
	workMu    sync.Mutex
	workSince time.Time
}

func (f *folder) permissionHold() time.Duration { return permissionHoldOf(f.opt) }

func (f *folder) all() []*server {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.scanned.IsZero() && time.Since(f.scanned) < f.rescan {
		return f.list
	}
	f.scanned = time.Now()
	byRoot := map[string]*server{}
	var list []*server
	for _, root := range workitem.FindProjects(f.root) {
		s := f.byRoot[root]
		if s == nil {
			// A workflow file flai cannot run leaves the project served:
			// followFlow refuses each of its calls with the finding until the
			// file is fixed (ADR-0307 §3).
			repo, err := workitem.OpenUnchecked(root)
			if err == nil {
				err = tooOld(repo, f.opt.Version)
			}
			if err != nil {
				f.leaveOut(root, err)
				continue
			}
			s = newServer(f.opt, repo)
		}
		byRoot[root] = s
		list = append(list, s)
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].key < list[j].key })
	f.byRoot, f.list = byRoot, list
	return list
}

// tooOld refuses a project whose minimum flai is above version, the flai
// this server says it is (Options.Version), as manifest.Load refuses one
// above the running flai; a version that is not a release refuses none.
func tooOld(repo *workitem.Repo, version string) error {
	if min := repo.Manifest.Flai.Minimum; buildinfo.Below(version, min) {
		return &manifest.TooOldError{Path: filepath.Join(repo.Root, manifest.File), Minimum: min, Running: version}
	}
	return nil
}

// leaveOut logs once why a project under the folder is not served, such as
// a minimum flai above this one (S-0181). The caller holds f.mu.
func (f *folder) leaveOut(root string, err error) {
	if f.refused == nil {
		f.refused = map[string]string{}
	}
	if f.refused[root] == err.Error() {
		return
	}
	f.refused[root] = err.Error()
	log := f.opt.Logger
	if log == nil {
		log = slog.Default()
	}
	log.Warn("project not served", "component", "mcp", "root", root, "err", err.Error())
}

func (f *folder) pick(name string) (*server, error) {
	list := f.all()
	if len(list) == 0 {
		return nil, fmt.Errorf("there is no system-flow project in %s or below it", f.root)
	}
	if name == "" {
		if len(list) == 1 {
			return list[0], nil
		}
		return nil, fmt.Errorf("this server serves %d projects; name one with project: %s", len(list), f.names(list))
	}
	for _, s := range list {
		root := projectRoot(s.repo)
		if rel, err := filepath.Rel(f.root, root); name == s.key || name == root || (err == nil && name == filepath.ToSlash(rel)) {
			return s, nil
		}
	}
	return nil, fmt.Errorf("no project %q here; the projects are: %s", name, f.names(list))
}

func (f *folder) names(list []*server) string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = fmt.Sprintf("%s (%s)", s.key, f.rel(projectRoot(s.repo)))
	}
	return strings.Join(out, ", ")
}

// rel is a path relative to the folder, as the agent sees the projects.
func (f *folder) rel(p string) string {
	if rel, err := filepath.Rel(f.root, p); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(p)
}

func newFolderServer(opt Options) *mcp.Server {
	f := &folder{root: filepath.Clean(opt.Folder), opt: opt, rescan: opt.Rescan}
	if f.rescan <= 0 {
		f.rescan = 5 * time.Second
	}
	poll, maxWait, now := opt.Poll, opt.MaxWait, opt.Now
	if poll <= 0 {
		poll = 250 * time.Millisecond
	}
	if maxWait <= 0 {
		maxWait = LongestWait
	}
	after := opt.After
	if after == nil {
		after = time.After
	}
	beat := opt.Heartbeat
	if beat <= 0 {
		beat = heartbeat
	}
	if now == nil {
		now = time.Now
	}
	fw := &folderWaits{f: f, poll: poll, maxWait: maxWait, after: after, beat: beat, now: now, closing: opt.Closing}
	srv := mcp.NewServer(&mcp.Implementation{Name: "flai", Title: "system-flow projects in " + f.root, Version: opt.Version}, &mcp.ServerOptions{
		SchemaCache:  opt.schemas(),
		Instructions: "This server is the agent's view of every system-flow project in " + f.root + " and the folders below it (S-0101): it was started in a folder that is not itself a project. inbox, wait_for_work, and wait_for_events cover every project and say which one each thing is in; every other tool takes project, a key inbox lists (or the project's folder), and needs it whenever there is more than one project. Projects created or imported below the folder join within seconds. Call inbox at the start of every turn or session and before moving a story to review. Stories are yours to pull without being told. Whenever you have no story of your own in progress, call wait_for_work and do what it answers: pull the story it names in the project it names with story_start and that project, which moves it to in-progress, opens its narrative, branch, and worktree, primes it, and answers your inbox in that project in one call (if story_start says the story is in progress already, another agent pulled it first: call wait_for_work again), answer the threads it names, or go back to your own story. It answers as soon as a story is ready in some project whose in-progress limit leaves room and whose review is under its limit, and waits otherwise; when it times out, call it again. Reply to threads with thread_reply and ask the designer questions with thread_open. " + primeInstructions + " " + taskDoneInstructions + " Commit everything in a story's worktree before you move it to review: item_move refuses a story whose worktree has uncommitted changes, because the operator cannot accept it. Stories are accepted by the operator only: item_move refuses to move a story or epic to done. A change of kind edited means someone changed an item's own words: if it is your story, read it again with item_get before you go on. A change that says an item was cancelled with a parent means the parent was cancelled and took it along: if it is your story or one of its tasks, stop work on it, log that in the narrative, and leave its branch and worktree alone. A change of kind overlapped means a story was accepted (cause) and changed paths (to) that an open story claims: if it is your story, run flai stream sync on it and the tests before you go on. " + overlapInstructions + " " + eventKindsDescription + " Publishing is the operator's: a project's accepted work reaches its remote only when it is published (git fetch, then flai release --pending in that project's folder, or the board's Publish), and you publish only when the operator asks (ADR-0067); each project's unpublished in inbox lists what is accepted there and not yet published, for that. " + budgetInstructions,
	})
	srv.AddReceivingMiddleware(timing(opt.Logger, nil, opt.Slow), followFlow(f))
	mcp.AddTool(srv, &mcp.Tool{Name: "inbox", Description: "What needs this agent in every project here, one entry per project with its key, name, and folder: " + inboxDescription + " Name project to see only that one; story needs project when there is more than one."}, fw.inbox)
	mcp.AddTool(srv, &mcp.Tool{Name: "wait_for_work", Description: "What to do when you have nothing to work on, across every project here (S-0097, S-0101). Answers at once with reason resume and your own story still in progress, in whichever project; thread with threads awaiting you, awaiting 'you' as inbox says, never one awaiting the operator or another, written to since it last answered, each with its project; pull with the first ready story that is neither held nor blocked, in key order of projects and pull order within one, of a project whose in-progress limit leaves room and whose review is under its limit (pull it with story_start and that project, which moves it to in-progress, opens its narrative, branch, and worktree, primes it, and answers your inbox in that project in one call; if story_start says it is in progress already, another agent pulled it first: call wait_for_work again). Otherwise it waits until one of those is true, up to " + waitBound(workWait, maxWait) + "; timed_out then says whether it is waiting for room, for review (full, waiting on the operator's acceptance), for a held or blocked story to be clear (held: every ready story with room is held or blocked, and ready says which), or for a story to be ready: call it again."}, fw.work)
	mcp.AddTool(srv, &mcp.Tool{Name: "wait_for_events", Description: "Return what others changed in any project here since this agent last looked, at once when there is something already, otherwise block until a thread, work item, narrative, or conversation changes in any of them or the timeout passes: " + waitBound(eventsWait, maxWait) + ". Hold it when idle, as the orchestrator does between decisions, or to react within a second to the designer's answer on a thread awaiting them. " + messageEventDescription + " " + eventKindsDescription + " It does not see a sub-agent finish: a story's agent waits for one by launching it with the Agent tool's run_in_background set to false, which returns the sub-agent's result as the tool's result, and flai guard refuses a story's agent this call while a sub-agent of its session runs and no thread on its story is open. Each event names its project; changed paths are relative to the folder. At most 50 events per project, newest kept; events_omitted counts the rest."}, fw.events)
	addProjectTools(srv, f)
	return srv
}

// folderWaits are the tools that look across every project in a folder.
type folderWaits struct {
	f       *folder
	poll    time.Duration
	maxWait time.Duration
	after   func(time.Duration) <-chan time.Time
	beat    time.Duration
	now     func() time.Time
	closing <-chan struct{}
}

// ProjectInbox is one project's inbox, in a folder of them.
type ProjectInbox struct {
	Project string `json:"project" jsonschema:"the key the other tools take as project"`
	Name    string `json:"name"`
	Folder  string `json:"folder" jsonschema:"the project's folder, relative to the one this server serves"`
	InboxOut
}

// FolderInboxOut is the agent's inbox across every project in a folder.
type FolderInboxOut struct {
	Agent       string `json:"agent"`
	Folder      string `json:"folder"`
	AwaitingYou int    `json:"awaiting_you" jsonschema:"threads with awaiting 'you', in every project"`
	// Budget is the host's budget state, once for every project, which share
	// the host (S-0534); a project's own inbox leaves it out.
	Budget   []inbox.Budget `json:"budget,omitempty" jsonschema:"the providers this host is out of budget on, for every project here, each with its limit and until, the reset time: while yours is listed, do not retry or start work that calls the model in a loop; write your narrative's state and end, and flai serve starts you again once the limit resets (ADR-0209 §5). Absent when no provider's state is set"`
	Projects []ProjectInbox `json:"projects"`
}

func (fw *folderWaits) inbox(ctx context.Context, _ *mcp.CallToolRequest, in InboxIn) (*mcp.CallToolResult, FolderInboxOut, error) {
	list := fw.f.all()
	out := FolderInboxOut{Agent: fw.agent(), Folder: fw.f.root, Projects: []ProjectInbox{}}
	if in.Project != "" {
		s, err := fw.f.pick(in.Project)
		if err != nil {
			return nil, FolderInboxOut{}, err
		}
		list = []*server{s}
	} else if in.Story != "" && len(list) > 1 {
		return nil, FolderInboxOut{}, fmt.Errorf("a story ID is one project's: name the project too (%s)", fw.f.names(list))
	}
	for _, s := range list {
		one, err := s.readInbox(ctx, in, nil)
		if err != nil {
			return nil, FolderInboxOut{}, fmt.Errorf("%s: %w", s.key, err)
		}
		for i := range one.Threads {
			one.Threads[i].Project = s.key
		}
		for i := range one.Changes {
			one.Changes[i].Project = s.key
		}
		for i := range one.Messages {
			one.Messages[i].Project = s.key
		}
		out.AwaitingYou += one.AwaitingYou
		out.Projects = append(out.Projects, ProjectInbox{Project: s.key, Name: s.repo.Manifest.Name, Folder: fw.f.rel(projectRoot(s.repo)), InboxOut: one})
	}
	if read := fw.f.opt.Budgets; read != nil {
		out.Budget = read()
	}
	return nil, out, nil
}

func (fw *folderWaits) agent() string {
	if fw.f.opt.Agent != "" {
		return fw.f.opt.Agent
	}
	return "agent"
}

// ProjectWork is one project's ready stories and room, for wait_for_work:
// a project whose in-progress limit or review is full offers no pull, and
// says which (S-0243).
type ProjectWork struct {
	Project  string               `json:"project"`
	Folder   string               `json:"folder"`
	Ready    []workitem.BoardCard `json:"ready"`
	CanPull  bool                 `json:"can_pull"`
	PullHold string               `json:"pull_hold,omitempty" jsonschema:"why no story may be pulled in this project now: the in-progress limit is full, or review is full and waits on acceptance"`
}

// FolderWorkOut is WorkOut across every project in a folder.
type FolderWorkOut struct {
	Reason     string              `json:"reason" jsonschema:"resume, thread, pull, or empty when it timed out"`
	Project    string              `json:"project,omitempty" jsonschema:"the project of the story to resume or pull"`
	Folder     string              `json:"folder,omitempty" jsonschema:"that project's folder, relative to the one this server serves"`
	Story      *workitem.BoardCard `json:"story,omitempty"`
	Threads    []ThreadSummary     `json:"threads" jsonschema:"threads awaiting you written to since wait_for_work last answered, each with its project"`
	Projects   []ProjectWork       `json:"projects" jsonschema:"every project's ready stories and whether its limits leave room to pull one"`
	WaitingFor string              `json:"waiting_for,omitempty"`
	TimedOut   bool                `json:"timed_out"`
}

// decide is what an idle agent should do across every project, if anything.
func (fw *folderWaits) decide(ctx context.Context, since time.Time) (FolderWorkOut, error) {
	out := FolderWorkOut{Threads: []ThreadSummary{}, Projects: []ProjectWork{}}
	var pull *FolderWorkOut
	anyReady, anyRoom, anyFull, anyReview := false, false, false, false
	for _, s := range fw.f.all() {
		one, err := s.work(ctx, since)
		if err != nil {
			return FolderWorkOut{}, fmt.Errorf("%s: %w", s.key, err)
		}
		folder := fw.f.rel(projectRoot(s.repo))
		out.Projects = append(out.Projects, ProjectWork{Project: s.key, Folder: folder, Ready: one.Ready, CanPull: one.CanPull, PullHold: one.PullHold})
		anyReady = anyReady || len(one.Ready) > 0
		anyRoom = anyRoom || (one.CanPull && len(one.Ready) > 0)
		anyFull = anyFull || (!one.CanPull && !one.review && len(one.Ready) > 0)
		anyReview = anyReview || (one.review && len(one.Ready) > 0)
		switch one.Reason {
		case WorkResume:
			res := out
			res.Reason, res.Project, res.Folder, res.Story = WorkResume, s.key, folder, one.Story
			return res, nil
		case WorkThread:
			for _, th := range one.Threads {
				th.Project = s.key
				out.Threads = append(out.Threads, th)
			}
		}
		// work() puts threads ahead of a pull; across projects a pull waits for
		// every project's threads to be looked at first
		if card := workitem.FirstClear(one.Ready); pull == nil && one.CanPull && card != nil {
			pull = &FolderWorkOut{Project: s.key, Folder: folder, Story: card}
		}
	}
	switch {
	case len(out.Threads) > 0:
		out.Reason = WorkThread
	case pull != nil:
		out.Reason, out.Project, out.Folder, out.Story = WorkPull, pull.Project, pull.Folder, pull.Story
	case anyRoom:
		out.WaitingFor = WaitingForHeld
	case anyFull:
		out.WaitingFor = WaitingForRoom
	case anyReview:
		out.WaitingFor = WaitingForReview
	default:
		out.WaitingFor = WaitingForReady
	}
	return out, nil
}

// snapshot fingerprints every project's watched files, and the projects there are.
func (fw *folderWaits) snapshot() map[string]string {
	out := map[string]string{}
	for _, s := range fw.f.all() {
		out["project:"+projectRoot(s.repo)] = s.key
		for p, v := range s.snapshot() {
			out[p] = v
		}
	}
	return out
}

// hold waits until check says it is done, looking again whenever a watched
// file in any project changes from before, or a project comes or goes. The
// caller takes before ahead of its first look, so that a change made while
// that look runs wakes the hold rather than hiding in its fingerprint
// (I-0246); the first heartbeat follows it, so that it says the wait would
// see a change.
func (fw *folderWaits) hold(ctx context.Context, req *mcp.CallToolRequest, before map[string]string, timeout time.Duration, check func(changed []string) (bool, error)) (timedOut bool, err error) {
	deadline := fw.after(timeout)
	defer keepAlive(ctx, req, fw.beat)()
	tick := time.NewTicker(fw.poll)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-deadline:
			return true, nil
		case <-fw.closing:
			return true, nil
		case <-tick.C:
			after := fw.snapshot()
			changed := diff(before, after)
			if len(changed) == 0 {
				continue
			}
			before = after
			if done, err := check(changed); done || err != nil {
				return false, err
			}
		}
	}
}

func (fw *folderWaits) work(ctx context.Context, req *mcp.CallToolRequest, in WorkIn) (*mcp.CallToolResult, FolderWorkOut, error) {
	f := fw.f
	f.workMu.Lock()
	since := f.workSince
	f.workMu.Unlock()
	if since.IsZero() {
		since = fw.now()
	}
	answer := func(out FolderWorkOut) FolderWorkOut {
		f.workMu.Lock()
		f.workSince = fw.now()
		f.workMu.Unlock()
		return out
	}
	before := fw.snapshot()
	out, err := fw.decide(ctx, since)
	if err != nil || out.Reason != "" {
		return nil, answer(out), err
	}
	timedOut, err := fw.hold(ctx, req, before, holdFor(in.TimeoutSeconds, workWait, fw.maxWait), func([]string) (bool, error) {
		next, err := fw.decide(ctx, since)
		out = next
		return err == nil && next.Reason != "", err
	})
	if err != nil {
		return nil, out, err
	}
	out.TimedOut = timedOut
	return nil, answer(out), nil
}

func (fw *folderWaits) catchUp(ctx context.Context) ([]Event, int, error) {
	events, omitted := []Event{}, 0
	for _, s := range fw.f.all() {
		some, n, err := s.catchUp(ctx)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", s.key, err)
		}
		for _, e := range some {
			e.Project = s.key
			events = append(events, e)
		}
		omitted += n
	}
	return events, omitted, nil
}

func (fw *folderWaits) events(ctx context.Context, req *mcp.CallToolRequest, in WaitIn) (*mcp.CallToolResult, WaitOut, error) {
	before := fw.snapshot()
	events, omitted, err := fw.catchUp(ctx)
	if err != nil {
		return nil, WaitOut{}, err
	}
	if len(events) > 0 {
		return nil, WaitOut{Events: events, Omitted: omitted, Changed: []string{}}, nil
	}
	out := WaitOut{Events: []Event{}, Changed: []string{}}
	timedOut, err := fw.hold(ctx, req, before, holdFor(in.TimeoutSeconds, eventsWait, fw.maxWait), func(changed []string) (bool, error) {
		// the notices wake a waiting agent and are not a path to show it:
		// what they say arrives as events
		notices := map[string]bool{}
		for _, s := range fw.f.all() {
			for _, log := range noticeLogs(s.repo) {
				notices[log] = true
			}
		}
		projects := false
		for _, p := range changed {
			if strings.HasPrefix(p, "project:") {
				projects = true
				continue
			}
			if notices[p] {
				continue
			}
			out.Changed = append(out.Changed, fw.f.rel(p))
		}
		events, omitted, err := fw.catchUp(ctx)
		out.Events, out.Omitted = events, omitted
		// a notice log is created before its first line is written, and a
		// poll between the two sees a new empty file: a wake by the logs
		// alone that reads no event is not a change to answer with, so the
		// wait goes on for the line that follows
		return err != nil || projects || len(out.Changed) > 0 || len(events) > 0, err
	})
	out.TimedOut = timedOut
	return nil, out, err
}
