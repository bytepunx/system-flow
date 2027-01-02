package serve

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A story's agent asking flai serve's kluster pass to deploy its own story's
// namespace, run the project's checks against it, or tear it down, while the
// story is in progress (S-0660, S-0661, ADR-0292 §1 to §5). The agent's MCP
// tool, or flai kluster deploy --job or flai checks run --job, writes a
// request under the main checkout's .flai-cache/kluster/requests, or, from a
// story's container, which does not mount that folder, under the story's
// agent folder, .flai-cache/agents/S-nnnn/kluster-requests (package kluster,
// which both sides import; ADR-0327). Every second, beside the minute's
// looks, the pass takes each from the main checkout's folder and from each
// story's, and answers it at once in the folder it came from: refused, saying
// why and what to do, with nothing queued, as is a request in a story's
// folder for another story; with the job of the story that waits or runs
// already; from the namespace's record, for a story in review deployed at its
// head; or by queuing a job in the pass's one queue, answering its id and the
// jobs ahead of it. The job's state is written when it is queued, when it
// starts, and when it ends, in the main checkout's folder and in the story's
// agent folder while there is one, and its end appends a kluster event to the
// project's event log, which the agent waits for. A job left waiting or
// running by an earlier flai serve ends interrupted, with its event, when the
// pass starts again, and flai serve asks for it again once (ADR-0335 §3).
// While flai serve's auto-upgrade waits for the jobs and assistant turns it
// runs to end, a request the pass would queue a job for is held instead, beside it in the
// folder it came from, answered held, and put back at the first look once no
// upgrade waits, after the restart or when the upgrade was not asked after
// all (ADR-0335 §4).

// klusterRequestEvery is how often the pass looks for a story's request.
const klusterRequestEvery = time.Second

// klusterRequestRoot is the folder whose .flai-cache holds the requests: the
// served root, the project's main checkout, as for the close-out's.
func (p *klusterPass) klusterRequestRoot() string { return p.e.Root }

// takeRequests ends, at its first, the asked-for jobs an earlier flai serve
// left; while no upgrade waits on the drain, puts back the requests held in
// the main checkout's folder and in each story's agent folder, and wakes the
// worker for the jobs queued while one did; then takes each request waiting
// in those folders and answers it there; a request withdrawn first is left.
// It wakes the worker when it queued a job.
func (p *klusterPass) takeRequests(ctx context.Context) {
	root := p.klusterRequestRoot()
	if !p.swept {
		p.swept = p.sweepAsked()
	}
	folders := []kluster.AgentRequestFolder{{Requests: kluster.HostRequests(root)}}
	agents, err := kluster.AgentRequestFolders(root)
	if err != nil {
		p.o.Logger.Warn("kluster requests not taken", "component", "serve", "root", p.e.Root, "err", err.Error())
	}
	folders = append(folders, agents...)
	if _, holding := p.upgrade.holding(); !holding {
		p.putBack(folders)
		if p.hasQueued() {
			p.signal()
		}
	}
	type waiting struct {
		in      kluster.AgentRequestFolder
		pending []kluster.Request
	}
	var work []waiting
	for _, in := range folders {
		pending, err := in.Requests.Pending()
		if err != nil {
			p.o.Logger.Warn("kluster requests not taken", "component", "serve", "root", p.e.Root, "dir", in.Requests.Dir, "err", err.Error())
			continue
		}
		if len(pending) > 0 {
			work = append(work, waiting{in, pending})
		}
	}
	if len(work) == 0 {
		return
	}
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		// left where they are: the asker withdraws them and says flai serve is not taking them
		p.o.Logger.Warn("kluster requests not taken", "component", "serve", "root", p.e.Root, "err", err.Error())
		return
	}
	woke := false
	for _, w := range work {
		for _, file := range w.pending {
			if ctx.Err() != nil {
				return
			}
			woke = p.takeRequest(repo, w.in, file) || woke
		}
	}
	if woke {
		p.signal()
	}
}

// takeRequest takes the request in file from in, the main checkout's folder
// when its Story is "", else that story's agent folder, and answers it there.
// It reports whether it queued a job.
func (p *klusterPass) takeRequest(repo *workitem.Repo, in kluster.AgentRequestFolder, file kluster.Request) bool {
	req, ok, err := in.Requests.Take(file.Story, file.Kind)
	if err == nil && !ok {
		return false // withdrawn
	}
	var a kluster.Answer
	queued := false
	switch {
	case err != nil:
		a = p.refuse(file, err.Error())
	case in.Story != "" && workitem.CanonicalID(file.Story) != workitem.CanonicalID(in.Story):
		a = p.refuse(file, fmt.Sprintf("the request at %s asks for %s's %s, but the folder %s is %s's, and a story's agent asks for its own story's kluster jobs alone, so nothing is queued: ask for %s's from %s's own session", in.Requests.File(file.Story, file.Kind, kluster.TakenSuffix), file.Story, file.Kind, in.Requests.Dir, in.Story, file.Story, file.Story))
	default:
		a, queued = p.answerRequest(repo, in.Requests, file, req)
		if req.Again && a.Refused() {
			p.refusedAgain(repo, req, a.Reason, a.Actions)
		}
	}
	if err := in.Requests.WriteAnswer(a); err != nil {
		p.o.Logger.Warn("kluster answer not written", "component", "serve", "root", p.e.Root, "dir", in.Requests.Dir, "story", file.Story, "kind", file.Kind, "err", err.Error())
	}
	return queued
}

// refuse is the answer to the request in file, which queues nothing, for why,
// carrying acts, the operator's steps why names (ADR-0402 § 2).
func (p *klusterPass) refuse(file kluster.Request, why string, acts ...actions.Action) kluster.Answer {
	p.o.Logger.Info("kluster request refused", "component", "serve", "root", p.e.Root, "story", file.Story, "kind", file.Kind, "by", file.By, "reason", why)
	return kluster.Answer{Story: file.Story, Kind: file.Kind, Reason: why, Actions: acts}
}

// answerRequest answers req, taken from the file in the folder in named by
// file's story and kind, and reports whether it queued a job; a job it would
// queue while an upgrade waits on the drain is held instead (hold). The
// story's agent reads a refusal, so its words keep the agent's commands, and
// name the operator's buttons the answer carries beside them (ADR-0402 § 3):
// Turn on kluster while the kluster host action is off or the manifest has
// no kluster: block, which turning it on writes (ADR-0259); Turn on checks
// while the checks host action is off; and Deploy then Run the checks while
// the namespace is not deployed at the story branch's head; and Open the
// narrative while the story has no worktree. Naming checks carries none.
func (p *klusterPass) answerRequest(repo *workitem.Repo, in kluster.Requests, file, req kluster.Request) (kluster.Answer, bool) {
	refuse := func(format string, args ...any) (kluster.Answer, bool) {
		return p.refuse(file, fmt.Sprintf(format, args...)), false
	}
	refuseWith := func(acts []actions.Action, format string, args ...any) (kluster.Answer, bool) {
		return p.refuse(file, fmt.Sprintf(format, args...), acts...), false
	}
	turnOnKluster := []actions.Action{actions.TurnOn(hostapi.ActionKluster)}
	if workitem.CanonicalID(req.Story) != file.Story || req.Kind != file.Kind {
		return refuse("the request at %s names %s's %s, not %s's %s, so nothing is queued: ask again with the MCP tool or flai kluster %s %s --job", in.File(file.Story, file.Kind, kluster.TakenSuffix), req.Story, req.Kind, file.Story, file.Kind, file.Kind, file.Story)
	}
	story, kind, m := file.Story, file.Kind, repo.Manifest
	if req.By == "" {
		return refuse("the request for %s's %s names no agent that asks, so nothing is queued: ask again from the story's session, whose FLAI_AGENT names you", story, kind)
	}
	switch {
	case m.Kluster == nil:
		return refuseWith(turnOnKluster, "the manifest has no kluster: block, so flai serve runs no kluster job for %s: turning the kluster host action on is the operator's, with **Turn on kluster** or flai serve enable kluster, which writes one. Say in %s's Notes which criteria you could not verify against a running system, and why", story, story)
	case !p.on(m):
		return refuseWith(turnOnKluster, "the kluster host action is off for this project, so flai serve runs no kluster job for %s: turning it on is the operator's, with **Turn on kluster** or flai serve enable kluster. Say in %s's Notes which criteria you could not verify against a running system, and why", story, story)
	case kind != kluster.KindDeploy && kind != kluster.KindChecks && kind != kluster.KindTeardown:
		return refuse("flai serve does not run a kluster %s job for a story's agent; ask for %s, %s, or %s", kind, kluster.KindDeploy, kluster.KindChecks, kluster.KindTeardown)
	case kind != kluster.KindTeardown && !klusterDeployable(m):
		return refuse("deploys are not set up yet for this project: its kluster: block names no deploy command, so flai serve deploys no story and runs no checks against a namespace. Setting kluster.deploy is the operator's; say in %s's Notes which criteria you could not verify against a running system, and why", story)
	}
	if kind == kluster.KindChecks {
		// read at the head of the story's worktree: no run has a commit yet
		// (ADR-0353 §1, §4)
		if _, why, acts := checksConfigFor(p.o, repo, story, ""); why != "" {
			return refuseWith(acts, "%s, so flai serve runs no checks against %s's namespace. Say in %s's Notes which criteria you could not verify against a running system, and why", why, story, story)
		}
	}
	it, err := repo.Get(story)
	if err != nil || it.Type != workitem.Story {
		return refuse("%s is not a story of this project that flai serve could read, so nothing is queued: ask for your own story's namespace", story)
	}
	root := mainCheckout(repo)
	ns, _ := kluster.StoryNamespace(story)
	record, recorded, err := kluster.ReadRecord(root, ns)
	if err != nil {
		return refuse("flai serve could not read %s's namespace's record (%v), so nothing is queued: ask again, and say so on a thread on %s if it goes on", story, err, story)
	}
	// a state whose runs name a cluster step, review in the baseline, is
	// deployed by the looks themselves (ADR-0312 §4)
	flow := repo.Flow()
	review := klusterIn(flow, it.Status)
	switch {
	case it.Archived || !flow.Underway(it.Status):
		return refuse("%s is %s, and a story's agent asks for its namespace only while the story is in progress: move it to %s first", story, it.Status, activeState(flow))
	case review && kind == kluster.KindTeardown:
		return refuse("%s is in %s, and its namespace is the review's evidence for its acceptance: flai serve tears it down once the story is accepted, cancelled, or moved back to ready or backlog", story, it.Status)
	case review:
		return p.answerReview(repo, file, it.Status, record, recorded), false
	case kind == kluster.KindDeploy && m.KlusterAgentNamespaces() == 0:
		return refuse("deploys before review are off for this project (kluster.agent_namespaces is 0), so flai serve deploys %s only once it is in review. Say in its Notes which criteria you could not verify against a running system, and why: the review's deploy checks them", story)
	}
	worktree := repo.WorktreePath(story)
	if !isDir(worktree) {
		return refuseWith([]actions.Action{actions.OpenNarrative(story)}, "%s has no worktree at %s for flai serve to build in, so nothing is queued: open it with flai stream open %s, and ask again", story, worktree, story)
	}
	head := ""
	if kind != kluster.KindTeardown {
		if head, err = kluster.StoryHead(gitOf(p.o), root, story); err != nil {
			return refuse("flai serve could not resolve %s's head for its %s (%v), so nothing is queued", story, kind, err)
		}
	}
	// one job per story: the one that runs is answered, and the one that
	// waits when an agent asked for it and it answers the request
	// (answeredWith); else the job queued takes the waiting one's place, as
	// it takes a look's, which would not run for a story in progress (I-0481)
	waiting, ahead, running, found := p.jobOf(story)
	if found && (running || answeredWith(kind, head, waiting)) {
		return p.found(file, waiting, ahead), false
	}
	dirty, err := dirtyFiles(gitOf(p.o), worktree)
	switch {
	case err != nil:
		return refuse("flai serve could not read whether %s's worktree %s has uncommitted changes (%v), so nothing is queued: ask again", story, worktree, err)
	case len(dirty) > 0:
		return refuse("%s's worktree has uncommitted changes to tracked files, and a kluster job builds the committed head only: %s. Commit them, then ask again", story, namedFiles(dirty))
	case kind == kluster.KindTeardown && !recorded:
		return refuse("%s's namespace %s has no record, so there is nothing to tear down", story, ns)
	}
	if kind == kluster.KindChecks {
		// not counted against kluster.agent_namespaces: it needs a record
		// that passed, which a namespace held already has
		_, env, why, err := klusterEnvWhy(repo, story, gitOf(p.o), p.o.Host.Enabled, false)
		switch {
		case err != nil:
			return refuse("flai serve could not read whether %s's namespace is deployed at its head (%v), so nothing is queued: ask again, and say so on a thread on %s if it goes on", story, err, story)
		case env == nil:
			return refuseWith(deployFirstActions(story), "%s, so %s's checks have nothing deployed at its head to run against and nothing is queued: %s", why, story, deployFirst(story))
		}
	}
	if kind == kluster.KindDeploy && !recorded {
		limit := m.KlusterAgentNamespaces()
		if holders := p.holders(repo, flow, root, story); len(holders) >= limit {
			asker := file
			asker.By = req.By
			return p.refuseOverLimit(asker, limit, "%s has no namespace yet, and %s in progress hold one already, the most kluster.agent_namespaces allows (%d): %s. A namespace frees only when its story is accepted, cancelled, moved back to ready or backlog, or torn down, so nothing is queued: go on with the work that needs no namespace and ask again later, or say in %s's Notes which criteria you could not verify against a running system and why; the review's deploy checks them",
				story, countStories(len(holders)), limit, strings.Join(holders, "; "), story)
		}
	}
	if version, holding := p.upgrade.holding(); holding {
		return p.hold(in, file, req, version)
	}
	j := klusterJob{kind: kind, story: story, head: head, by: req.By}
	j, ahead = p.queueAsked(j)
	s := askedState(j)
	s.Again = req.Again
	if err := p.writeAskedState(s); err != nil {
		p.o.Logger.Warn("kluster job's state not written", "component", "serve", "root", p.e.Root, "story", story, "job_id", j.id, "err", err.Error())
	}
	p.o.Logger.Info("kluster job queued for a story's agent", "component", "serve", "root", p.e.Root, "story", story, "kind", kind, "job_id", j.id, "by", j.by, "commit", head, "ahead", ahead, "again", req.Again)
	return kluster.Answer{Job: j.id, JobKind: kind, Kind: kind, Story: story, Ahead: ahead, Started: true, Log: logOf(kind, root, ns)}, true
}

// hold keeps req, taken from the folder in for file's story and kind, as
// that story's held request of the kind there, for the first look once no
// upgrade waits on the drain to put back, and answers that it is held, saying
// until when; the upgrade waits for version, "" when it is not known. A
// request it cannot keep is refused (ADR-0335 §4).
func (p *klusterPass) hold(in kluster.Requests, file, req kluster.Request, version string) (kluster.Answer, bool) {
	story, kind := file.Story, file.Kind
	req.Story, req.Kind = story, kind
	if err := in.Hold(req); err != nil {
		return p.refuse(file, fmt.Sprintf("flai serve waits to upgrade flai until the jobs and assistant turns it runs end, so it queues no kluster %s for %s now, and could not keep the request to queue it after the restart (%v): ask again once flai serve has restarted", kind, story, err)), false
	}
	release := "a newer flai release"
	if version != "" {
		release = "flai " + version
	}
	p.o.Logger.Info("kluster request held", "component", "serve", "root", p.e.Root, "dir", in.Dir, "story", story, "kind", kind, "by", req.By, "again", req.Again, "newest", version)
	return kluster.Answer{Kind: kind, Story: story, Held: true, Reason: fmt.Sprintf("flai serve upgrades to %s once the jobs and assistant turns it runs end, at most 45 minutes from now, so it holds %s's kluster %s and queues it once it has restarted on it, ending with a kluster event as any job does: do the work that needs no namespace and hold wait_for_events until it reports kluster for %s", release, story, kind, story)}, false
}

// putBack renames each request held in folders back to its request, for this
// look to take, unless a request of its story and kind waits already, which
// is newer and wins: the held one is removed (ADR-0335 §4).
func (p *klusterPass) putBack(folders []kluster.AgentRequestFolder) {
	for _, f := range folders {
		held, err := f.Requests.Held()
		if err != nil {
			p.o.Logger.Warn("held kluster requests not put back", "component", "serve", "root", p.e.Root, "dir", f.Requests.Dir, "err", err.Error())
			continue
		}
		for _, h := range held {
			back, err := f.Requests.PutBack(h.Story, h.Kind)
			switch {
			case err != nil:
				p.o.Logger.Warn("held kluster request not put back", "component", "serve", "root", p.e.Root, "dir", f.Requests.Dir, "story", h.Story, "kind", h.Kind, "err", err.Error())
			case back:
				p.o.Logger.Info("held kluster request put back", "component", "serve", "root", p.e.Root, "dir", f.Requests.Dir, "story", h.Story, "kind", h.Kind)
			default:
				p.o.Logger.Info("held kluster request dropped for a newer one", "component", "serve", "root", p.e.Root, "dir", f.Requests.Dir, "story", h.Story, "kind", h.Kind)
			}
		}
	}
}

// logOf is where a job of kind for namespace ns writes its output: the
// folder of the checks runs' logs of the project in root for a checks run,
// the namespace's log folder in root for the rest.
func logOf(kind, root, ns string) string {
	if kind == kluster.KindChecks {
		return ChecksOf(root).Dir()
	}
	return kluster.LogDir(root, ns)
}

// answerReview answers the deploy or checks request in file for a story in
// status, a state whose runs name a cluster step, review in the baseline:
// with the job of the story that waits or runs, from record when its deploy
// passed at its branch's head, its checks too while they are on, or saying
// that the state deploys it; it queues nothing (ADR-0292 §1, ADR-0312 §4). A
// checks request answered from the record has its checks run's commit,
// outcome, and log.
func (p *klusterPass) answerReview(repo *workitem.Repo, file kluster.Request, status string, record kluster.Record, recorded bool) kluster.Answer {
	story := file.Story
	if j, ahead, _, found := p.jobOf(story); found {
		return p.found(file, j, ahead)
	}
	root := mainCheckout(repo)
	ns, _ := kluster.StoryNamespace(story)
	head, _ := kluster.StoryHead(gitOf(p.o), root, story)
	checks := file.Kind == kluster.KindChecks
	if recorded && head != "" && passedAt(record, head, checks || p.checksOn(repo, story, head)) {
		p.o.Logger.Info("kluster request answered from the record", "component", "serve", "root", p.e.Root, "story", story, "kind", file.Kind, "by", file.By, "commit", record.Commit)
		a := kluster.Answer{Kind: file.Kind, Story: story, Recorded: true, Commit: record.Commit, Outcome: record.Outcome, Log: kluster.LogDir(root, ns)}
		if checks {
			a.Commit, a.Outcome, a.Log = record.ChecksCommit, record.ChecksOutcome, record.ChecksLog
		}
		return a
	}
	return p.refuse(file, fmt.Sprintf("%s is in %s, where flai serve deploys it itself at its branch's head on its next look, and again at each new head, and runs its checks once the deploy passes where the state's runs name them, so a request for it queues nothing: flai kluster deployments shows its namespace's record, and a deploy or checks run that fails there sends it back by the state's send-back transition with a thread", story, status))
}

// found answers the request in file with j, the job of its story that waits
// with ahead jobs before it, or runs, naming j's kind, and the log folder of
// the request's kind: the checks runs' for a checks request answered with a
// deploy, whose checks run as its tail (I-0448).
func (p *klusterPass) found(file kluster.Request, j klusterJob, ahead int) kluster.Answer {
	p.o.Logger.Info("kluster request answered with the job of its story", "component", "serve", "root", p.e.Root, "story", file.Story, "kind", file.Kind, "by", file.By, "job_id", j.id, "job_kind", j.kind, "ahead", ahead)
	root := p.klusterRequestRoot()
	ns, _ := kluster.StoryNamespace(file.Story)
	return kluster.Answer{Job: j.id, JobKind: j.kind, Kind: file.Kind, Story: file.Story, Ahead: ahead, Log: logOf(file.Kind, root, ns)}
}

// jobOf is the job of story that runs, or else the first that waits, with
// the jobs ahead of it, and whether it runs; false when none does.
func (p *klusterPass) jobOf(story string) (j klusterJob, ahead int, running, found bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.running != nil && p.running.story == story {
		return *p.running, 0, true, true
	}
	for i, q := range p.queue {
		if q.story == story {
			return q, i + p.runningCount(), false, true
		}
	}
	return klusterJob{}, 0, false, false
}

// runningCount is 1 while a job runs; the caller holds mu.
func (p *klusterPass) runningCount() int {
	if p.running != nil {
		return 1
	}
	return 0
}

// answeredWith reports whether a story's agent's request of kind, at head for
// a deploy, is answered with j, the job of its story that waits, rather than
// queuing a job in its place: only when an agent asked for j, since a look's
// job is refused unrun, or runs nothing, for a story in progress (I-0481); a
// teardown request then only with a teardown, a checks request with any job,
// whose checks run as a deploy's tail, and a deploy request with a checks run
// or a teardown, or a deploy at head.
func answeredWith(kind, head string, j klusterJob) bool {
	if !j.asked() {
		return false
	}
	switch kind {
	case kluster.KindTeardown:
		return j.kind == klusterTeardown
	case kluster.KindChecks:
		return true
	}
	return j.kind != klusterDeploy || j.head == head
}

// queueAsked queues j, a job a story's agent asked for, with a new id: in the
// place of the first job of its story that waits, the others of its story
// that wait removed, or at the queue's end when none waits. answerRequest
// queues j only when no waiting job of its story answers the request
// (answeredWith), so that each is one j replaces: a look's, a deploy at an
// older head, or, for a teardown, any. It answers j and the jobs ahead of it.
func (p *klusterPass) queueAsked(j klusterJob) (klusterJob, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	j.queued = p.o.Now().UTC()
	j.id = kluster.JobID(j.story, j.kind, j.queued)
	at := -1
	kept := make([]klusterJob, 0, len(p.queue)+1)
	for _, q := range p.queue {
		switch {
		case q.story != j.story:
			kept = append(kept, q)
		case at < 0:
			at = len(kept)
			kept = append(kept, j)
		}
	}
	if at < 0 {
		at = len(kept)
		kept = append(kept, j)
	}
	p.queue = kept
	return j, at + p.runningCount()
}

// holders names each story in progress, in a state of flow's active kind,
// but story that holds a namespace that counts, not one kept from review, or
// for which a deploy its agent asked for waits or runs, which will make one,
// as namespaceHolders names them (ADR-0292 §4, ADR-0349 §1).
func (p *klusterPass) holders(repo *workitem.Repo, flow workflow.Workflow, root, story string) []string {
	items, err := repo.List(false)
	if err != nil {
		p.o.Logger.Warn("stories holding a kluster namespace not counted", "component", "serve", "root", p.e.Root, "err", err.Error())
		return nil
	}
	return namespaceHolders(items, flow, root, story, p.askedDeploys())
}

// namespaceHolders names each story of items in progress, in a state of
// flow's active kind, but story, that holds a namespace in the main checkout
// root, its record's commit and when its deploy started, or has a deploy its
// agent asked for in asked, by story, which will make one (ADR-0292 §4).
// Stories in any other state, review in the baseline, never count, nor do
// archived ones, nor a story whose namespace is kept from review: it last
// entered its active state from a state of the waiting kind, and its
// namespace is held since before that entry (kluster.KeptFromReview,
// ADR-0349 §1).
func namespaceHolders(items []*workitem.Item, flow workflow.Workflow, root, story string, asked map[string]klusterJob) []string {
	var out []string
	for _, it := range items {
		if it.Type != workitem.Story || flow.Kind(it.Status) != workflow.KindActive || it.Archived || it.ID == story {
			continue
		}
		ns, err := kluster.StoryNamespace(it.ID)
		if err != nil {
			continue
		}
		if r, ok, _ := kluster.ReadRecord(root, ns); ok {
			if kluster.KeptFromReview(r, it.Transitions, flow) {
				continue
			}
			out = append(out, fmt.Sprintf("%s, deployed at %s, started %s", it.ID, short(r.Commit), r.StartedAt.UTC().Format(time.RFC3339)))
		} else if j, ok := asked[it.ID]; ok {
			out = append(out, fmt.Sprintf("%s, its deploy at %s asked for by %s and queued %s", it.ID, short(j.head), j.by, j.queued.Format(time.RFC3339)))
		}
	}
	return out
}

// askedDeploys are the deploys stories' agents asked for that wait or run,
// by story.
func (p *klusterPass) askedDeploys() map[string]klusterJob {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := map[string]klusterJob{}
	jobs := p.queue
	if p.running != nil {
		jobs = append([]klusterJob{*p.running}, jobs...)
	}
	for _, j := range jobs {
		if j.asked() && j.kind == klusterDeploy {
			out[j.story] = j
		}
	}
	return out
}

// dirtyFiles are the tracked files with uncommitted changes in worktree, as
// git status --porcelain names them.
func dirtyFiles(git execx.Runner, worktree string) ([]string, error) {
	out, err := git.Run(worktree, "git", "status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return nil, err
	}
	var files []string
	for line := range strings.Lines(out) {
		line = strings.TrimRight(line, "\r\n")
		if len(line) > 3 {
			files = append(files, strings.TrimSpace(line[3:]))
		}
	}
	return files, nil
}

// namedFiles names files, at most ten of them, saying how many more there
// are.
func namedFiles(files []string) string {
	const most = 10
	if len(files) <= most {
		return strings.Join(files, ", ")
	}
	return fmt.Sprintf("%s, and %d more", strings.Join(files[:most], ", "), len(files)-most)
}

// countStories is "1 story" or "n stories".
func countStories(n int) string {
	if n == 1 {
		return "1 story"
	}
	return fmt.Sprintf("%d stories", n)
}

// isDir reports whether path names a folder.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// askedState is the state of j, a job a story's agent asked for, as it is
// queued.
func askedState(j klusterJob) kluster.AskedJob {
	ns, _ := kluster.StoryNamespace(j.story)
	return kluster.AskedJob{ID: j.id, Kind: j.kind, Story: j.story, By: j.by, Namespace: ns, QueuedAt: j.queued}
}

// writeAskedState writes s, the state of a job a story's agent asked for, in
// the main checkout's requests folder, where the review pass, flai kluster
// deployments, and the MCP tools read it, and answers that write's error. It
// writes s in the story's agent folder too while that folder is there, so
// that its container reads it, but never makes the folder; a failure there is
// logged (ADR-0327 §2).
func (p *klusterPass) writeAskedState(s kluster.AskedJob) error {
	root := p.klusterRequestRoot()
	err := kluster.WriteAskedJob(root, s)
	if isDir(kluster.AgentRequestsDir(root, s.Story)) {
		if aerr := kluster.AgentRequests(root, s.Story).WriteAskedJob(s); aerr != nil {
			p.o.Logger.Warn("kluster job's state not written in the story's agent folder", "component", "serve", "root", p.e.Root, "story", s.Story, "job_id", s.ID, "err", aerr.Error())
		}
	}
	return err
}

// keptState is the state of j, a job a story's agent asked for, as the main
// checkout's folder keeps it, so that what its queuing wrote, such as again,
// stays; askedState when that folder keeps another job's or none.
func (p *klusterPass) keptState(j klusterJob) kluster.AskedJob {
	s, ok, err := kluster.ReadAskedJob(p.klusterRequestRoot(), j.story)
	if err != nil || !ok || s.ID != j.id {
		return askedState(j)
	}
	return s
}

// startAsked writes that j, when a story's agent asked for it, has started.
func (p *klusterPass) startAsked(j klusterJob) {
	if !j.asked() {
		return
	}
	s := p.keptState(j)
	s.StartedAt = p.o.Now().UTC()
	if err := p.writeAskedState(s); err != nil {
		p.o.Logger.Warn("kluster job's start not written", "component", "serve", "root", p.e.Root, "story", j.story, "job_id", j.id, "err", err.Error())
	}
}

// endAsked writes how j, a job a story's agent asked for and the one
// running, ended, with the operator's steps a refused end names (ADR-0402
// § 2), marks it no longer running, and then appends its kluster
// event to repo's event log, when repo is not nil: so that a request its
// reader makes on reading it queues a new job rather than being answered this
// one. A job that ended with no outcome, as flai serve stops under it, is left
// for the next start to end interrupted.
func (p *klusterPass) endAsked(repo *workitem.Repo, j klusterJob, end klusterEnd) {
	defer p.done()
	if end.outcome == "" {
		return
	}
	s := p.keptState(j)
	s.EndedAt, s.Commit, s.Outcome = p.o.Now().UTC(), cmp.Or(end.commit, j.head), end.outcome
	s.FailedStep, s.Error, s.Steps, s.Log, s.ExitCode, s.Checks, s.Actions = end.fail.step, end.fail.err, end.steps, end.log, nil, end.checks, end.actions
	if end.fail.step != "" {
		code := end.fail.exit
		s.ExitCode = &code
	}
	if err := p.writeAskedState(s); err != nil {
		p.o.Logger.Warn("kluster job's end not written", "component", "serve", "root", p.e.Root, "story", j.story, "job_id", j.id, "err", err.Error())
	}
	if end.outcome == kluster.OutcomeRefused && s.StartedAt.IsZero() {
		p.journalJob(j, "failed", fmt.Sprintf("%s of %s ran nothing: %s", j.kind, j.story, end.fail.err))
	}
	p.o.Logger.Info("kluster job asked for by a story's agent ended", "component", "serve", "root", p.e.Root, "story", j.story, "job_id", j.id, "kind", j.kind, "by", j.by, "outcome", s.Outcome, "commit", s.Commit, "failed_step", s.FailedStep, "log", s.Log)
	p.done()
	if repo != nil {
		p.announceKluster(repo, s)
	}
}

// sweepAsked ends interrupted each asked-for job an earlier flai serve left
// waiting or running, with its event, asking for it again where it may
// (askAgain), for this look to take, and reports whether it is done: false
// when there were some and the project could not be opened, to try again at
// the next look.
func (p *klusterPass) sweepAsked() bool {
	root := p.klusterRequestRoot()
	paths, _ := filepath.Glob(filepath.Join(kluster.RequestsDir(root), "*"+kluster.JobSuffix))
	var left []kluster.AskedJob
	for _, path := range paths {
		story := strings.TrimSuffix(filepath.Base(path), kluster.JobSuffix)
		j, ok, err := kluster.ReadAskedJob(root, story)
		if err != nil {
			p.o.Logger.Warn("kluster job not read", "component", "serve", "root", p.e.Root, "path", path, "err", err.Error())
			continue
		}
		if ok && !j.Ended() {
			left = append(left, j)
		}
	}
	if len(left) == 0 {
		return true
	}
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		p.o.Logger.Warn("interrupted kluster jobs not ended", "component", "serve", "root", p.e.Root, "jobs", len(left), "err", err.Error())
		return false
	}
	now := p.o.Now().UTC()
	for _, s := range left {
		again := p.askAgain(repo, s, now)
		s.EndedAt, s.Outcome = now, kluster.OutcomeInterrupted
		s.Error = "flai serve stopped while the job waited or ran; ask for it again"
		detail := fmt.Sprintf("%s of %s job %s: %s, flai serve stopped while it waited or ran, asked by %s", s.Kind, s.Story, s.ID, kluster.OutcomeInterrupted, s.By)
		if again {
			s.Error = "flai serve stopped while the job waited or ran, and asked for it again after its restart: a kluster event tells the new job's end"
			detail += "; flai serve asked for it again"
		}
		if err := p.writeAskedState(s); err != nil {
			p.o.Logger.Warn("kluster job's end not written", "component", "serve", "root", p.e.Root, "story", s.Story, "job_id", s.ID, "err", err.Error())
		}
		p.journalBy(s.By, "failed", detail)
		p.o.Logger.Warn("kluster job interrupted", "component", "serve", "root", p.e.Root, "story", s.Story, "job_id", s.ID, "kind", s.Kind, "by", s.By, "again", again)
		p.announceKluster(repo, s)
	}
	return true
}

// askAgain writes, at now, the request in the main checkout's folder that
// asks again for s, an asked job flai serve's restart interrupted, of its
// story, kind, and asker, marked again, and reports whether it did
// (ADR-0335 §3). It writes none for a job that was itself asked again; while
// a request or a held request of the story waits, in the main checkout's
// folder or the story's agent folder, which wins; or for a story archived or
// in a state not of the active kind, where no asked job runs.
func (p *klusterPass) askAgain(repo *workitem.Repo, s kluster.AskedJob, now time.Time) bool {
	notAgain := func(why string) bool {
		p.o.Logger.Info("kluster job not asked again", "component", "serve", "root", p.e.Root, "story", s.Story, "job_id", s.ID, "kind", s.Kind, "reason", why)
		return false
	}
	root := p.klusterRequestRoot()
	switch {
	case s.Again:
		return notAgain("it was asked again itself")
	case s.By == "":
		return notAgain("it names no agent that asked")
	case kluster.HostRequests(root).Waits(s.Story) || kluster.AgentRequests(root, s.Story).Waits(s.Story):
		return notAgain("a request of the story waits")
	}
	it, err := repo.Get(s.Story)
	switch {
	case err != nil:
		return notAgain(fmt.Sprintf("the story could not be read: %v", err))
	case it.Archived || repo.Flow().Kind(it.Status) != workflow.KindActive:
		return notAgain(fmt.Sprintf("the story is %s", it.Status))
	}
	req := kluster.Request{Story: s.Story, Kind: s.Kind, By: s.By, At: now, Again: true}
	if err := kluster.HostRequests(root).WriteNew(req); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return notAgain("a request of the story waits")
		}
		p.o.Logger.Warn("kluster job not asked again", "component", "serve", "root", p.e.Root, "story", s.Story, "job_id", s.ID, "kind", s.Kind, "err", err.Error())
		return false
	}
	p.o.Logger.Info("kluster job asked again", "component", "serve", "root", p.e.Root, "story", s.Story, "job_id", s.ID, "kind", s.Kind, "by", s.By)
	return true
}

// refusedAgain ends req, a request flai serve wrote itself to ask again for
// an interrupted job, which the pass refused for why, naming acts: since no
// asker reads its answer, it keeps the refusal as the story's job state,
// ended refused with why as its error and acts as its actions, and appends
// its kluster event (ADR-0335 §3).
func (p *klusterPass) refusedAgain(repo *workitem.Repo, req kluster.Request, why string, acts []actions.Action) {
	now := p.o.Now().UTC()
	ns, _ := kluster.StoryNamespace(req.Story)
	s := kluster.AskedJob{ID: kluster.JobID(req.Story, req.Kind, now), Kind: req.Kind, Story: req.Story, By: req.By, Namespace: ns,
		QueuedAt: now, EndedAt: now, Outcome: kluster.OutcomeRefused, Error: why, Again: true, Actions: acts}
	if err := p.writeAskedState(s); err != nil {
		p.o.Logger.Warn("kluster job's end not written", "component", "serve", "root", p.e.Root, "story", s.Story, "job_id", s.ID, "err", err.Error())
	}
	p.journalBy(s.By, "failed", fmt.Sprintf("%s of %s job %s: %s, flai serve asked for it again after its restart and ran nothing: %s, asked by %s", s.Kind, s.Story, s.ID, kluster.OutcomeRefused, why, s.By))
	p.o.Logger.Info("kluster job asked again refused", "component", "serve", "root", p.e.Root, "story", s.Story, "job_id", s.ID, "kind", s.Kind, "by", s.By, "reason", why)
	p.announceKluster(repo, s)
}

// announceKluster appends the kluster event of s, a job that ended, to the
// project's event log, with its error as the reason of one refused (ADR-0335
// §3); a failure loses the news and is logged.
func (p *klusterPass) announceKluster(repo *workitem.Repo, s kluster.AskedJob) {
	title := ""
	if it, err := repo.Get(s.Story); err == nil {
		title = it.Title
	}
	reason := ""
	if s.Outcome == kluster.OutcomeRefused {
		reason = s.Error
	}
	ev := inbox.KlusterEvent(s.Story, title, forgeAuthor, inbox.KlusterOutcome{Job: s.ID, Kind: s.Kind, Commit: s.Commit, Outcome: s.Outcome,
		FailedStep: s.FailedStep, ExitCode: s.ExitCode, Log: s.Log, Reason: reason})
	if err := inbox.AppendEvent(repo, ev); err != nil {
		p.o.Logger.Warn("kluster event not logged", "component", "serve", "root", p.e.Root, "story", s.Story, "job_id", s.ID, "err", err.Error())
	}
}

// activeState names the state of flow's active kind a story's agent works
// its story in, in-progress in the baseline: the first in board order.
func activeState(flow workflow.Workflow) string {
	if states := flow.OfKind(workflow.KindActive); len(states) > 0 {
		return states[0].Name
	}
	return "a state of the active kind"
}
