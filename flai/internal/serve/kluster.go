package serve

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/metrics"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Deploying the stories in a state whose runs name the cluster's deploy,
// review in the baseline, into the project's kluster (S-0579, ADR-0254 §5,
// ADR-0312 §4). Once a minute, and at once when a project is first served,
// for each served project whose manifest has a kluster: block while its
// kluster host action is on, flai serve queues a deploy of each story in
// such a state whose namespace was not deployed, or tried there, at its
// branch's head: once when the story enters the state, and again at each new
// head; in a state whose runs name the checks and no deploy, it queues a
// checks run against a namespace deployed at the head instead. A story whose
// state job (statejob.go) for its entry has not reached its cluster steps is
// left for a later look, so that the deploy is of the head the job rebased.
// A state whose runs name no cluster step deploys nothing. With the action
// off or no block, it runs no kluster command at all.
//
// The jobs of a project run one at a time, in the order their causes came,
// on one worker of the project's own, so that a look never waits for a job.
// flai serve's auto-upgrade waits for the job that runs, for at most 45
// minutes, as for a close-out, and meanwhile the worker starts none: the
// jobs queued wait, and a look may still queue more (ADR-0335 §4).
// A deploy that finds the cluster absent brings it up first. A job refused
// because another holds the project's kluster lock, a flai kluster run from a
// shell say, is no failure: the next look queues it again. Nor is a job
// flai serve's own stop cuts: it ends interrupted, opens no thread, sends
// nothing back, and keeps no head in what the pass tried, so the next serve's
// first look queues it again, and a promotion it cuts is kept owed for that
// look (ADR-0335 §2). A deploy that
// fails, or a checks run against the namespace that does not pass, opens one
// thread on the story naming the job, the step, its exit code, the commit,
// and the log, or adds an entry to the one open, and sends the story back
// by the send-back transition out of its state, review to in-progress in the
// baseline, as flai, with a reason naming the job, the step, and the commit
// (ADR-0254 §5a), as a failing required check does (ADR-0167): unless the
// action went off meanwhile, or the story is no longer in a state whose runs
// name a cluster step at that head. The state job's cluster steps wait for
// what this pass records and send nothing back themselves. The send back is kept with what the pass tried, naming the
// thread, so that the story's agent is started on it once
// (startKlusterSentBack), and the story keeps its namespace while it stands
// in progress where the send back put it. The story's move back to review
// resolves either thread, at a new head or the same one (ADR-0410 §2). Back
// in review, it is deployed again in place; a deploy that passes resolves
// the deploy's thread still open, and a checks run that passes the
// checks', and one already resolved is left so. A head tried
// once, passed or failed, is not tried again until the story returns to
// review after a send back, so a failure is not retried every minute.
//
// A story's agent asks the pass, too, to deploy its own story's namespace,
// run the project's checks against it as deployed, or tear it down, while
// the story is in progress (ADR-0292, kluster_requests.go): those jobs wait
// in the same queue, run whatever the tried-once rule says, and end with a
// kluster event rather than a thread. A checks run an agent asks for is the
// review's, through the same code, and keeps its outcome in the namespace's
// record as the review's does. A story in review whose
// namespace's record passed at its branch's head, its checks too while the
// checks host action is on, is not deployed again, whoever asked for it.
//
// A namespace stays while its story is in progress, whoever moved it there
// (ADR-0292 §3). A story that moves to ready or backlog is torn down when its
// namespace has a record: teardown, then its namespace deleted (ADR-0254 §5);
// cancelled or accepted, it is torn down all the same, and its failure
// threads resolved. A story accepted while the
// pass looks is torn down too, and main is
// then promoted into the default namespace; the acceptances seen at one look,
// or while a promotion waits, promote once, at main's newest head. An
// acceptance from before the pass started, or while the action was off,
// promotes nothing. A teardown that fails is not tried again until the story
// moves again, and a promotion that fails is not tried again until the next
// acceptance. A failed teardown opens one thread on the story, or on the
// manifest once the story is archived; a failed promotion opens one on the
// manifest, since it has no one story. Neither moves anything: neither has a
// story in review to send back.

// klusterEvery is how often the pass looks at the stories in review.
const klusterEvery = time.Minute

// klusterMethod is the method the pass's entries in the host's journal name.
const klusterMethod = "serve.kluster"

// The kinds of job the pass runs.
const (
	klusterDeploy   = "deploy"
	klusterChecks   = "checks"
	klusterTeardown = "teardown"
	klusterPromote  = "promote"
)

// KlusterRunner runs a project's kluster jobs for flai serve's kluster pass,
// from root, the project's main checkout, with the cluster m's kluster: block
// names. SystemKluster is the real one; tests give their own.
type KlusterRunner interface {
	// Absent says whether the cluster must be brought up before a deploy.
	Absent(ctx context.Context, root string, m manifest.Manifest) (bool, error)
	// Up brings the cluster up and keeps its kubeconfig, its output to out.
	Up(ctx context.Context, root string, m manifest.Manifest, out io.Writer) error
	// Deploy deploys story, whose status is status, in progress or in review,
	// from its worktree dir at commit into its namespace, for by, who asked
	// for it, and answers the namespace's record.
	Deploy(ctx context.Context, root string, m manifest.Manifest, by, story, status, dir, commit string) (kluster.Record, error)
	// Teardown tears story's namespace down from dir, its worktree, or root
	// when dir is empty, for by, who asked for it, and answers the record it
	// removed, or kept marked failed; kluster.ErrNotDeployed when it has none.
	Teardown(ctx context.Context, root string, m manifest.Manifest, by, story, dir string) (kluster.Record, error)
	// Promote deploys the head of the main branch branch into the default
	// namespace, and answers its record.
	Promote(ctx context.Context, root string, m manifest.Manifest, branch string) (kluster.Record, error)
	// Heal writes the cluster's kept kubeconfig again when it no longer
	// reaches the cluster, which runs, and says whether it did.
	Heal(ctx context.Context, root string, m manifest.Manifest) (bool, error)
}

// SystemKluster is the KlusterRunner with this host's kluster, docker, and
// kubectl, through flai/internal/kluster, as flai kluster runs them. Its
// deploys judge a story's state by Workflow, else by the project's workflow
// file, else by the baseline (ADR-0307).
type SystemKluster struct {
	Workflow *workflow.Workflow
}

// Absent is true when the cluster has no kubeconfig at
// kluster.KubeconfigPath, or kluster status does not list it running.
func (SystemKluster) Absent(ctx context.Context, root string, m manifest.Manifest) (bool, error) {
	if _, err := os.Stat(kluster.KubeconfigPath(root)); errors.Is(err, os.ErrNotExist) {
		return true, nil
	} else if err != nil {
		return false, fmt.Errorf("read the kubeconfig %s: %w", kluster.KubeconfigPath(root), err)
	}
	c, err := kluster.New(root, m, kluster.System{})
	if err != nil {
		return false, err
	}
	st, err := c.Status(ctx)
	if err != nil {
		return false, err
	}
	return !st.Exists || !st.Running, nil
}

// Up brings the cluster up as flai kluster up does.
func (SystemKluster) Up(ctx context.Context, root string, m manifest.Manifest, out io.Writer) error {
	c, err := kluster.New(root, m, kluster.System{})
	if err != nil {
		return err
	}
	return c.Up(ctx, out)
}

// Deploy deploys story as flai kluster deploy does, its progress lines left
// out: each step's output is in its log. A workflow file flai cannot run
// refuses the deploy with its finding.
func (s SystemKluster) Deploy(ctx context.Context, root string, m manifest.Manifest, by, story, status, dir, commit string) (kluster.Record, error) {
	c, err := kluster.New(root, m, kluster.System{})
	if err != nil {
		return kluster.Record{}, err
	}
	c.Workflow = s.Workflow
	if c.Workflow == nil {
		if c.Workflow, err = workflow.Load(root, m.Layout["design"]); err != nil {
			return kluster.Record{}, fmt.Errorf("deploy %s: the project's workflow file cannot be run: %w", story, err)
		}
	}
	return c.DeployBy(ctx, m, by, story, status, dir, commit, io.Discard)
}

// Teardown tears story down as flai kluster teardown does.
func (SystemKluster) Teardown(ctx context.Context, root string, m manifest.Manifest, by, story, dir string) (kluster.Record, error) {
	c, err := kluster.New(root, m, kluster.System{})
	if err != nil {
		return kluster.Record{}, err
	}
	return c.TeardownBy(ctx, m, by, story, dir, io.Discard)
}

// Promote promotes main as flai kluster promote does.
func (SystemKluster) Promote(ctx context.Context, root string, m manifest.Manifest, branch string) (kluster.Record, error) {
	c, err := kluster.New(root, m, kluster.System{})
	if err != nil {
		return kluster.Record{}, err
	}
	return c.Promote(ctx, m, branch, io.Discard)
}

// Heal heals the kept kubeconfig as each flai kluster job does before its
// first step, kluster's output left out.
func (SystemKluster) Heal(ctx context.Context, root string, m manifest.Manifest) (bool, error) {
	c, err := kluster.New(root, m, kluster.System{})
	if err != nil {
		return false, err
	}
	return c.Heal(ctx, io.Discard)
}

// klusterOf is the runner the options name, SystemKluster with their
// workflow when none.
func klusterOf(o Options) KlusterRunner {
	if o.Kluster == nil {
		return SystemKluster{Workflow: o.Workflow}
	}
	return o.Kluster
}

// klusterUpLog is the file a bring-up's output goes to, the one the
// dashboard's kluster up writes, so that the Klusters page's log is the last
// bring-up's whoever ran it.
func klusterUpLog(root string) string { return filepath.Join(kluster.Dir(root), "up.log") }

// klusterJob is one job of the pass's queue: what it does, to which story
// (none for a promotion), at which head (a deploy's only). id names a story's
// job to a request that finds it waiting or running; by is the agent that
// asked for it, empty for a job the looks queued; queued is when it was.
type klusterJob struct {
	kind   string
	story  string
	head   string
	id     string
	by     string
	queued time.Time
}

// asked reports whether a story's agent asked for j (ADR-0292 §1), rather
// than a look queuing it.
func (j klusterJob) asked() bool { return j.by != "" }

// asker is who asked for j, as the record's AskedBy and the journal name it:
// the agent, or flai serve for a job the looks queued.
func (j klusterJob) asker() string {
	if j.asked() {
		return j.by
	}
	return forgeAuthor
}

// refuseOverLimit refuses the deploy request in file for kluster.agent_namespaces,
// limit, with the reason format and args make, as refuse does, and keeps the
// refusal under the project's .flai-cache/kluster, so that flai kluster
// deployments and the Deployments page list it (S-0663). A refusal it cannot
// keep is logged, and refused all the same.
func (p *klusterPass) refuseOverLimit(file kluster.Request, limit int, format string, args ...any) (kluster.Answer, bool) {
	why := fmt.Sprintf(format, args...)
	r := kluster.Refusal{Story: file.Story, By: file.By, At: p.o.Now().UTC(), Limit: limit, Reason: why}
	if err := kluster.KeepRefusal(p.klusterRequestRoot(), r); err != nil {
		p.o.Logger.Warn("kluster refusal for the limit not kept", "component", "serve", "root", p.e.Root, "story", file.Story, "by", file.By, "err", err.Error())
	}
	return p.refuse(file, why), false
}

// klusterTried is what the pass last did for a story's namespace, kept in
// klusterTriedPath, so that a head is tried once in a state, State, whether
// a record was written or the deploy was refused before it, and a failed
// teardown is tried again only once the story has moved to another column
// than Teardown names. Outcome is the deploy's, passed or failed; for a checks
// run alone it is running until the run ends and passed after, the run's own
// outcome being in the namespace's record, or refused when no check ran. It keeps too the send back a
// failure at Head made of the story, if one did. A file from before State was
// kept has none, and stands for every state.
type klusterTried struct {
	Story    string           `json:"story"`
	Head     string           `json:"head,omitempty"`
	State    string           `json:"state,omitempty"`
	Outcome  string           `json:"outcome,omitempty"`
	Teardown string           `json:"teardown,omitempty"` // the story's column when a teardown failed
	SentBack *klusterSentBack `json:"sent_back,omitempty"`
	At       time.Time        `json:"at"`
}

// klusterSentBack is the pass's send back of a story from a state whose runs
// name a cluster step, review in the baseline, along the workflow's
// transition with the send-back effect out of it, to in-progress in the
// baseline, after its deploy or its checks run failed (ADR-0254 §5a,
// ADR-0301, ADR-0312 §4): the head it failed at, the thread it opened or
// added to, the move's reason, the state it moved the story to, and the
// move's time, to the second, as the story's transition keeps it. The next
// deploy the story's return to the state queues writes what the pass tried
// afresh, without it.
type klusterSentBack struct {
	Head   string    `json:"head"`
	Thread string    `json:"thread"`
	Reason string    `json:"reason"`
	To     string    `json:"to,omitempty"`
	At     time.Time `json:"at"`
}

// klusterKept is whether it stands where the send back t records put it:
// not archived, its newest move by flai at or after the send back, to the
// state the send back moved it to. Such a story's agent is started on the
// send back's thread; once it moves on, to review, cancelled, or anywhere
// else, or someone else moves it back, it is not. Its namespace stays either
// way while it is underway (ADR-0292 §3). A send back kept before its state
// was, by a flai serve that ran only the baseline, is judged by the baseline:
// its newest move a move with the send-back effect.
func klusterKept(it *workitem.Item, t klusterTried) bool {
	n := len(it.Transitions)
	if t.SentBack == nil || it.Archived || n == 0 {
		return false
	}
	last := it.Transitions[n-1]
	at, err := time.Parse(workitem.TimeFormat, last.At)
	if err != nil || last.By != sendBackBy || at.Before(t.SentBack.At) || last.To != it.Status {
		return false
	}
	if t.SentBack.To != "" {
		return it.Status == t.SentBack.To
	}
	return n > 1 && baselineFlow.Gives(it.Type, it.Transitions[n-2].To, last.To, workflow.EffectSendBack)
}

// triedIn reports whether t's head was tried in state: t names state, or
// no state, as a file from before State was kept.
func (t klusterTried) triedIn(state string) bool {
	return t.State == "" || t.State == state
}

// klusterTriedPath is where the pass keeps what it last did for namespace ns.
func klusterTriedPath(root, ns string) string {
	return filepath.Join(kluster.Dir(root), "serve", ns+".json")
}

func readKlusterTried(root, ns string) (klusterTried, bool) {
	data, err := os.ReadFile(klusterTriedPath(root, ns))
	if err != nil {
		return klusterTried{}, false
	}
	var t klusterTried
	if json.Unmarshal(data, &t) != nil {
		return klusterTried{}, false
	}
	return t, true
}

func writeKlusterTried(root, ns string, t klusterTried) error {
	path := klusterTriedPath(root, ns)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("make the folder of flai serve's kluster jobs: %w", err)
	}
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return fmt.Errorf("encode what flai serve did for %s: %w", ns, err)
	}
	if err := atomicfile.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write what flai serve did for %s: %w", ns, err)
	}
	return nil
}

// klusterTriedNamespaces are the story namespaces the pass has tried, by
// their tried files, with the story each names.
func klusterTriedNamespaces(root string) map[string]string {
	files, _ := filepath.Glob(filepath.Join(kluster.Dir(root), "serve", "*.json"))
	out := map[string]string{}
	for _, f := range files {
		ns := strings.TrimSuffix(filepath.Base(f), ".json")
		if t, ok := readKlusterTried(root, ns); ok && t.Story != "" {
			out[ns] = t.Story
		}
	}
	return out
}

// klusterPass deploys the stories of one served project in a state whose
// runs name the cluster's deploy into its kluster, tears down those that
// left, and promotes main on acceptance: the
// looks queue jobs, and one worker runs them one at a time.
type klusterPass struct {
	o    Options
	e    Entry
	wg   *sync.WaitGroup
	jobs KlusterRunner

	mu        sync.Mutex
	queue     []klusterJob
	running   *klusterJob
	repromote bool // a promotion found the lock held: the next look queues it again
	wake      chan struct{}

	// lookMu keeps one look at a time; since and seen are the acceptances
	// already seen, as the curate scheduler keeps them, and said the
	// namespaces whose story was not found, logged once. owedRead is whether
	// a look has read the promotion an earlier serve owed (ADR-0335 §2).
	lookMu   sync.Mutex
	since    time.Time
	seen     map[string]time.Time
	said     map[string]bool
	owedRead bool

	// swept is whether the asked-for jobs an earlier flai serve left waiting
	// or running were ended; only the requests' loop reads and writes it.
	swept bool

	// upgrade is flai serve's drain, shared with its upgrader and every
	// verify pass: the worker counts each job in it from its start to its
	// end, and while an upgrade waits on it starts none, and the requests
	// that would queue one are held (ADR-0335 §4); nil counts nothing and
	// never holds.
	upgrade *jobDrain
}

// newKlusterPass is the pass for project e. Acceptances before now promote
// nothing.
func newKlusterPass(o Options, e Entry, wg *sync.WaitGroup) *klusterPass {
	return &klusterPass{o: o, e: e, wg: wg, jobs: klusterOf(o), wake: make(chan struct{}, 1),
		since: o.Now().UTC().Truncate(time.Second), seen: map[string]time.Time{}, said: map[string]bool{}}
}

// start looks now and then every minute, takes the story agents' requests
// every second, and runs the jobs the looks and the requests queue on a
// worker of its own, all until parent ends: a deploy takes minutes, and
// neither the project's other looks nor this pass's must wait for it. The
// pass's own context ends with kluster.ErrServeStopped as its cause once
// parent ends, as flai serve stops or stops serving the project, so that a
// job it cuts tells the stop from its own timeout and from an operator's
// cancel, and ends interrupted (ADR-0335 §1). Once every loop has ended, a
// promotion still owed is kept for the next serve (keepOwedPromotion).
func (p *klusterPass) start(parent context.Context) {
	ctx, stop := context.WithCancelCause(context.WithoutCancel(parent))
	context.AfterFunc(parent, func() { stop(kluster.ErrServeStopped) })
	loops := &sync.WaitGroup{}
	loops.Add(3)
	go func() {
		defer loops.Done()
		for {
			p.takeRequests(ctx)
			select {
			case <-ctx.Done():
				return
			case <-time.After(klusterRequestEvery):
			}
		}
	}()
	go func() {
		defer loops.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case <-p.wake:
				p.drain(ctx)
			}
		}
	}()
	go func() {
		defer loops.Done()
		for {
			p.look(ctx)
			select {
			case <-ctx.Done():
				return
			case <-time.After(klusterEvery):
			}
		}
	}()
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		loops.Wait()
		p.keepOwedPromotion()
	}()
}

// on is whether the pass may run anything for the project: its kluster host
// action is on and its manifest m has a kluster: block.
func (p *klusterPass) on(m manifest.Manifest) bool {
	return m.Kluster != nil && p.o.Host.Enabled != nil && p.o.Host.Enabled(hostapi.ActionKluster, p.e.Root)
}

// klusterDeployable is whether manifest m's kluster: block names a deploy
// command. A block with none, as enabling the action writes it (S-0586), is a
// cluster whose deploys are not set up yet: the pass deploys and promotes
// nothing for it, and still tears down what was deployed.
func klusterDeployable(m manifest.Manifest) bool {
	return m.Kluster != nil && len(m.Kluster.Deploy) > 0 && strings.TrimSpace(m.Kluster.Deploy[0]) != ""
}

// klusterRuns says which of the cluster's steps flow's state runs when a
// story enters it (ADR-0312 §4): the deploy and the checks on review in the
// baseline, neither on a state whose runs name no kluster: step.
func klusterRuns(flow workflow.Workflow, state string) (deploy, checks bool) {
	r := flow.StateRuns(state)
	return r.RunsStep(workflow.KlusterDeploy), r.RunsStep(workflow.KlusterChecks)
}

// klusterIn reports whether flow's state runs a cluster step: where the
// pass deploys a story, or runs its checks, itself.
func klusterIn(flow workflow.Workflow, state string) bool {
	deploy, checks := klusterRuns(flow, state)
	return deploy || checks
}

// klusterSkip is why flai serve's kluster pass runs nothing of step,
// workflow.KlusterDeploy or workflow.KlusterChecks, for story it in its
// state, in the project repo served from root, with o's host actions, or
// empty when it runs it (ADR-0312 §5): no kluster: block, a block that names
// no deploy, the kluster host action off, no agent namespace available
// (namespaceUnavailable) for a deploy, or, for the checks, the checks host
// action off or no checks named at the head of the story's worktree
// (ADR-0353 §4). A manifest there that cannot be read skips nothing: the
// run is refused, naming the commit. The operator reads it, on the state
// job's step, so it names the buttons klusterSkipped gives and no command
// (ADR-0402 § 3).
func klusterSkip(o Options, root string, repo *workitem.Repo, it *workitem.Item, step string) string {
	why, _ := klusterSkipped(o, root, repo, it, step)
	return why
}

// klusterSkipped is klusterSkip's why, with the operator's steps it names,
// as actions (ADR-0402): turning on the kluster host action, or the checks
// host action, while it is off; none for the rest.
func klusterSkipped(o Options, root string, repo *workitem.Repo, it *workitem.Item, step string) (string, []actions.Action) {
	m := repo.Manifest
	switch {
	case m.Kluster == nil:
		return "the manifest has no kluster: block, so flai serve's kluster pass deploys nothing and runs no checks", nil
	case !klusterDeployable(m):
		return "the manifest's kluster: block names no deploy command, so deploys are not set up yet and flai serve's kluster pass deploys nothing", nil
	case o.Host.Enabled == nil || !o.Host.Enabled(hostapi.ActionKluster, root):
		return "the kluster host action is off for this project, so flai serve's kluster pass deploys nothing: turning it on is the operator's, with **Turn on kluster** or the kluster toggle on the Features page",
			[]actions.Action{actions.TurnOn(hostapi.ActionKluster)}
	case step == workflow.KlusterChecks:
		cfg, why, acts := checksHostOf(o, repo, operatorReads)
		if why != "" {
			return why, acts
		}
		if _, why, unread := checksAt(o, repo, cfg, it.ID, "", operatorReads); !unread {
			return why, nil
		}
		return "", nil
	}
	flow := repo.Flow()
	if flow.Kind(it.Status) != workflow.KindActive {
		return "", nil
	}
	items, err := repo.List(false)
	if err != nil {
		o.Logger.Warn("stories holding a kluster namespace not counted", "component", "serve", "root", root, "story", it.ID, "err", err.Error())
		return "", nil
	}
	return namespaceUnavailable(m, items, flow, mainCheckout(repo), it), nil
}

// namespaceUnavailable says why no agent namespace is available for story it
// in its state, or is empty when one is, items being the project's. Only a
// state of flow's active kind bounds its stories' namespaces, by m's
// kluster.agent_namespaces (ADR-0292 §4): a story there with no namespace
// record, while the limit is 0, or other stories in states of the active
// kind hold as many namespaces that count, has none; a namespace kept from
// review does not count (namespaceHolders, ADR-0349 §3). A story in any other
// state, review in the baseline, always has one, and so does one whose
// namespace has a record, kept from review or not.
func namespaceUnavailable(m manifest.Manifest, items []*workitem.Item, flow workflow.Workflow, root string, it *workitem.Item) string {
	if flow.Kind(it.Status) != workflow.KindActive {
		return ""
	}
	ns, err := kluster.StoryNamespace(it.ID)
	if err != nil {
		return ""
	}
	if _, recorded, _ := kluster.ReadRecord(root, ns); recorded {
		return ""
	}
	limit := m.KlusterAgentNamespaces()
	if limit == 0 {
		return fmt.Sprintf("%s is in %s, a state of the active kind, with no namespace, and kluster.agent_namespaces is 0, so no story there holds one", it.ID, it.Status)
	}
	holders := namespaceHolders(items, flow, root, it.ID, nil)
	if len(holders) < limit {
		return ""
	}
	return fmt.Sprintf("%s is in %s, a state of the active kind, with no namespace, and %s in such states hold one already, the most kluster.agent_namespaces allows (%d): %s",
		it.ID, it.Status, countStories(len(holders)), limit, strings.Join(holders, "; "))
}

// stateJobBeforeKluster reports whether story it's state job for its entry
// into its state, under cache, the project's .flai-cache, runs and has not
// reached its cluster steps: it is rebasing the story's branch, or running
// the state's suites, and the deploy waits for the head it leaves.
func stateJobBeforeKluster(cache string, it *workitem.Item) bool {
	j, ok, err := closeout.ReadStateJob(cache, it.ID)
	if err != nil || !ok || !j.Running() || j.State != it.Status || !j.Entry.Equal(it.EnteredAt().UTC()) {
		return false
	}
	return !slices.ContainsFunc(j.StateSteps, func(s closeout.StateStep) bool {
		return s.Kind == closeout.StateStepKluster && (!s.Started.IsZero() || s.Outcome != "")
	})
}

// look queues a deploy of each story in a state whose runs name the
// cluster's deploy whose namespace was neither deployed nor tried there at
// its branch's head (lookReview), a teardown of each deployed story that is
// no longer underway, and one promotion when stories were accepted since the
// last look, or, at the pass's first look that may promote, when an earlier
// serve's stop left one owed, and wakes the worker, as it does too for the
// jobs that wait while an upgrade waits on the drain. With the action off it
// queues nothing, and the acceptances meanwhile promote nothing. With a
// block that names no deploy it queues only teardowns, and the acceptances
// meanwhile promote nothing; it reads the block again at every look, so a
// deploy set later is picked up at the next.
func (p *klusterPass) look(ctx context.Context) {
	p.lookMu.Lock()
	defer p.lookMu.Unlock()
	now := p.o.Now().UTC()
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		return
	}
	if !p.on(repo.Manifest) {
		p.since, p.seen = now.Truncate(time.Second), map[string]time.Time{}
		return
	}
	items, err := repo.List(true)
	if err != nil {
		p.o.Logger.Warn("stories not deployed or torn down", "component", "serve", "root", p.e.Root, "err", err.Error())
		return
	}
	var changes []workitem.Change
	changes, _, p.since, p.seen = news(repo.Flow(), items, nil, p.since, p.seen, now)
	root, flow := mainCheckout(repo), repo.Flow()
	deployable := klusterDeployable(repo.Manifest)
	var queued []string
	if deployable {
		queued = p.lookReview(ctx, repo, flow, items, root)
	}
	if ctx.Err() != nil {
		return
	}
	queued = append(queued, p.lookLeft(flow, items, root)...)
	if !deployable {
		p.o.Logger.Debug("kluster block names no deploy, so no story is deployed and main is not promoted", "component", "serve", "root", p.e.Root)
	} else if owed := p.takeOwedPromotion(); klusterAccepted(flow, changes) || p.takeRepromote() || owed {
		if p.enqueue(klusterJob{kind: klusterPromote}) {
			queued = append(queued, klusterPromote)
		}
	}
	if len(queued) > 0 {
		p.o.Logger.Info("kluster jobs queued", "component", "serve", "root", p.e.Root, "jobs", strings.Join(queued, ","))
	}
	// while an upgrade waits on the drain, the worker looks at the jobs that
	// wait at every look, so that one a state job has come to wait on since
	// starts (S-0923)
	if _, holding := p.upgrade.holding(); len(queued) > 0 || holding && p.hasQueued() {
		p.signal()
	}
}

// klusterAccepted reports whether changes move a story into a state of
// flow's accepted kind, done in the baseline: an acceptance, which promotes
// main.
func klusterAccepted(flow workflow.Workflow, changes []workitem.Change) bool {
	return slices.ContainsFunc(changes, func(c workitem.Change) bool {
		return c.Type == workitem.Story && c.Kind == workitem.Moved && flow.Kind(c.To) == workflow.KindAccepted
	})
}

// checksOn is whether a passing deploy of story at commit is followed by a
// checks run against its namespace: the checks host action is on and checks
// are named, by the host's override or the manifest at commit (ADR-0353 §4).
// A manifest at commit that cannot be read counts as checks named, so that
// the run is refused naming the commit rather than passed over.
func (p *klusterPass) checksOn(repo *workitem.Repo, story, commit string) bool {
	cfg, why, _ := checksHostOf(p.o, repo, agentReads)
	if why != "" {
		return false
	}
	_, why, unread := checksAt(p.o, repo, cfg, story, commit, agentReads)
	return why == "" || unread
}

// passedAt reports whether record r says its namespace was deployed at head
// and passed, and, while checksOn, that a checks run against it passed there
// too, at head exactly: what a request for a story in review is answered
// from the record for (ADR-0292 §1).
func passedAt(r kluster.Record, head string, checksOn bool) bool {
	if r.Commit != head || r.Outcome != kluster.OutcomePassed {
		return false
	}
	return !checksOn || r.ChecksCommit == head && r.ChecksOutcome == kluster.OutcomePassed
}

// lookReview queues a deploy of each story in a state whose runs name the
// cluster's deploy, review in the baseline, whose namespace's record did not
// pass at its branch's head, its checks too while checksOn says they run at
// that head and the state's runs name them, and that the pass did not try at
// that head in that state, or that is back in it after a send back, at
// whatever head; and names them.
// When the namespace's deploy passed at the head and only its checks have
// not, and in a state whose runs name the checks and no deploy, it queues a
// checks run alone in place of the deploy, only against a namespace whose
// deploy passed at the head (kluster.ReviewNeeds). A deploy the agent asked
// for that passed at the head stands as the state's. At the head is as the
// acceptance gate judges it with m's layout (ADR-0292 §3, ADR-0423): the
// head, or a commit that differs from it only under the design, docs, and wip
// folders, so neither the issues a close-out commits nor a rebase over such
// changes deploys the story again. A record or a diff that cannot be read is
// not at the head: it is logged, and the story deployed. A story whose state
// job has not reached its cluster steps, or for which no agent namespace is
// available (namespaceUnavailable), is passed over. flow is the project's
// workflow, and repo the project's.
func (p *klusterPass) lookReview(ctx context.Context, repo *workitem.Repo, flow workflow.Workflow, items []*workitem.Item, root string) []string {
	git, m := gitOf(p.o), repo.Manifest
	cache := filepath.Join(p.e.Root, ".flai-cache")
	var queued []string
	for _, it := range items {
		if ctx.Err() != nil {
			return queued
		}
		deploys, checks := klusterRuns(flow, it.Status)
		if it.Type != workitem.Story || !deploys && !checks || it.Archived {
			continue
		}
		ns, err := kluster.StoryNamespace(it.ID)
		if err != nil {
			continue
		}
		if stateJobBeforeKluster(cache, it) {
			p.o.Logger.Debug("story's state job has not reached its cluster steps, so it is deployed at a later look", "component", "serve", "root", p.e.Root, "story", it.ID, "state", it.Status)
			continue
		}
		if why := namespaceUnavailable(m, items, flow, root, it); deploys && why != "" {
			p.o.Logger.Debug("story not deployed, no agent namespace being available", "component", "serve", "root", p.e.Root, "story", it.ID, "why", why)
			continue
		}
		head, err := kluster.StoryHead(git, root, it.ID)
		if err != nil {
			p.o.Logger.Debug("story has no branch to deploy", "component", "serve", "root", p.e.Root, "story", it.ID, "state", it.Status)
			continue
		}
		need, _, err := kluster.ReviewNeeds(git, root, m, it.ID, head, checks && p.checksOn(repo, it.ID, head))
		if err != nil {
			p.o.Logger.Warn("kluster record not judged at the story's head, so it is deployed again", "component", "serve", "root", p.e.Root, "story", it.ID, "head", head, "err", err.Error())
		}
		if need == kluster.NeedNothing {
			continue
		}
		// back from a send back, it is deployed again in place, at a new head or
		// the same one: its deploy writes what was tried afresh. A checks run
		// alone still said to be running either is, and enqueue passes it over,
		// or was killed with flai serve, and runs again
		if t, tried := readKlusterTried(root, ns); tried && t.SentBack == nil && t.Outcome != kluster.OutcomeRunning && t.Head == head && t.triedIn(it.Status) {
			continue
		}
		kind := klusterDeploy
		switch {
		case need == kluster.NeedChecks:
			// the deploy passed at the head and only its checks have not: they
			// run alone against the namespace as deployed (ADR-0292 §3, I-0362)
			kind = klusterChecks
		case !deploys:
			continue // nothing deployed at the head to run the checks against
		}
		if p.enqueue(klusterJob{kind: kind, story: it.ID, head: head}) {
			queued = append(queued, kind+" "+it.ID)
		}
	}
	return queued
}

// lookLeft queues a teardown of each story namespace with a record whose
// story is neither in review nor in progress, whoever moved it there, unless
// a teardown already failed while the story stood where it stands, and
// forgets what the pass tried for one with no record whose story is neither;
// it names the teardowns queued. flow is the project's workflow.
func (p *klusterPass) lookLeft(flow workflow.Workflow, items []*workitem.Item, root string) []string {
	byID := map[string]*workitem.Item{}
	for _, it := range items {
		if it.Type == workitem.Story {
			byID[it.ID] = it
		}
	}
	namespaces := klusterTriedNamespaces(root)
	if list, err := kluster.Deployments(root, ""); err == nil {
		for _, d := range list {
			if d.Story != "" {
				namespaces[d.Namespace] = d.Story
			}
		}
	} else {
		p.o.Logger.Warn("kluster deployments not read", "component", "serve", "root", p.e.Root, "err", err.Error())
	}
	var queued []string
	for _, ns := range slices.Sorted(maps.Keys(namespaces)) {
		story := namespaces[ns]
		it, ok := byID[workitem.CanonicalID(story)]
		if !ok {
			if !p.said[ns] {
				p.said[ns] = true
				p.o.Logger.Debug("kluster namespace's story not found, left as it is", "component", "serve", "root", p.e.Root, "namespace", ns, "story", story)
			}
			continue
		}
		t, tried := readKlusterTried(root, ns)
		if klusterHolds(flow, it) {
			if tried && t.Teardown != "" {
				// back in review or in progress: a teardown that failed before is
				// tried again once it leaves
				t.Teardown = ""
				if err := writeKlusterTried(root, ns, t); err != nil {
					p.o.Logger.Warn("kluster teardown not recorded", "component", "serve", "root", p.e.Root, "story", it.ID, "err", err.Error())
				}
			}
			continue
		}
		_, deployed, _ := kluster.ReadRecord(root, ns)
		if !deployed {
			if tried {
				p.forget(root, ns) // nothing deployed, so nothing to tear down
			}
			continue
		}
		if tried && t.Teardown == it.Status {
			continue // failed while the story stood here: tried again once it moves
		}
		if p.enqueue(klusterJob{kind: klusterTeardown, story: it.ID}) {
			queued = append(queued, klusterTeardown+" "+it.ID)
		}
	}
	return queued
}

// klusterHolds is whether story it keeps its namespace: it is underway, in
// a state of flow's active or waiting kind, in progress or in review in the
// baseline, or in a state whose runs name a cluster step, and not archived
// (ADR-0292 §3, ADR-0301, ADR-0312 §4).
func klusterHolds(flow workflow.Workflow, it *workitem.Item) bool {
	return !it.Archived && (flow.Underway(it.Status) || klusterIn(flow, it.Status))
}

// forget removes what the pass tried for namespace ns.
func (p *klusterPass) forget(root, ns string) {
	if err := os.Remove(klusterTriedPath(root, ns)); err != nil && !errors.Is(err, os.ErrNotExist) {
		p.o.Logger.Warn("kluster job's record of what flai serve tried not removed", "component", "serve", "root", p.e.Root, "namespace", ns, "err", err.Error())
	}
}

// takeRepromote reports whether a promotion found the lock held since the
// last look, and clears it.
func (p *klusterPass) takeRepromote() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	again := p.repromote
	p.repromote = false
	return again
}

// klusterOwedPath is where the pass keeps a promotion of main that flai
// serve's stop cut, or that waited in the queue when the stop came, in the
// project run from root, so that the next serve's first look queues it
// (ADR-0335 §2). Its name is no story namespace's, so klusterTriedNamespaces
// passes over it.
func klusterOwedPath(root string) string {
	return filepath.Join(kluster.Dir(root), "serve", "promote.json")
}

// klusterOwed is a promotion of main a stop of flai serve left owed: why,
// and when.
type klusterOwed struct {
	Why string    `json:"why"`
	At  time.Time `json:"at"`
}

// owePromotion keeps a promotion of main owed for the next serve, for why;
// a failure to keep it is logged, and the next acceptance promotes all the
// same.
func (p *klusterPass) owePromotion(why string) {
	path := klusterOwedPath(p.e.Root)
	data, err := json.MarshalIndent(klusterOwed{Why: why, At: p.o.Now().UTC()}, "", "  ")
	if err == nil {
		if err = os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
			err = atomicfile.WriteFile(path, append(data, '\n'), 0o644)
		}
	}
	if err != nil {
		p.o.Logger.Warn("kluster promotion owed not kept, so the next acceptance promotes main", "component", "serve", "root", p.e.Root, "path", path, "err", err.Error())
		return
	}
	p.o.Logger.Info("kluster promotion kept owed for the next serve", "component", "serve", "root", p.e.Root, "path", path, "why", why)
}

// paidPromotion removes the promotion owed, once a promotion ended passed or
// failed for a reason of its own.
func (p *klusterPass) paidPromotion() {
	if err := os.Remove(klusterOwedPath(p.e.Root)); err != nil && !errors.Is(err, os.ErrNotExist) {
		p.o.Logger.Warn("kluster promotion owed not removed", "component", "serve", "root", p.e.Root, "path", klusterOwedPath(p.e.Root), "err", err.Error())
	}
}

// takeOwedPromotion reports, at the pass's first look that may promote only,
// whether an earlier serve's stop left a promotion owed. The file stays
// until the promotion ends, so that a stop before it runs keeps it owed.
func (p *klusterPass) takeOwedPromotion() bool {
	if p.owedRead {
		return false
	}
	p.owedRead = true
	_, err := os.Stat(klusterOwedPath(p.e.Root))
	return err == nil
}

// keepOwedPromotion keeps a promotion of main owed, once flai serve's stop
// has ended the pass's loops, when one still waits in the queue or a look
// was to queue it again after it found the lock held (ADR-0335 §2).
func (p *klusterPass) keepOwedPromotion() {
	p.mu.Lock()
	owed := p.repromote || slices.ContainsFunc(p.queue, func(j klusterJob) bool { return j.kind == klusterPromote })
	p.mu.Unlock()
	if owed {
		p.owePromotion("a promotion of main waited when flai serve stopped")
	}
}

// enqueue adds j, a job a look queues, to the queue unless the same job runs
// or waits already, whoever asked for it; a deploy waiting for the same story
// at another head takes the newer head in its place, keeping its id and who
// asked. A promotion running does not keep another from waiting, since it may
// have resolved main's head before the acceptance that queues it. A checks
// run is not queued while a deploy of its story at its head runs or waits,
// whoever asked for it, since the deploy runs the checks once it passes
// (I-0481). It reports whether the queue changed.
func (p *klusterPass) enqueue(j klusterJob) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if r := p.running; r != nil && j.kind != klusterPromote && r.kind == j.kind && r.story == j.story && r.head == j.head {
		return false
	}
	if j.kind == klusterChecks && p.deploysAt(j.story, j.head) {
		return false
	}
	for i, q := range p.queue {
		if q.kind == j.kind && q.story == j.story {
			if q.head == j.head {
				return false
			}
			p.queue[i].head = j.head
			return true
		}
	}
	j.queued = p.o.Now().UTC()
	if j.story != "" {
		j.id = kluster.JobID(j.story, j.kind, j.queued)
	}
	p.queue = append(p.queue, j)
	return true
}

// deploysAt reports whether a deploy of story at head runs or waits; p.mu is
// held.
func (p *klusterPass) deploysAt(story, head string) bool {
	at := func(q klusterJob) bool { return q.kind == klusterDeploy && q.story == story && q.head == head }
	return p.running != nil && at(*p.running) || slices.ContainsFunc(p.queue, at)
}

// signal wakes the worker without waiting for it.
func (p *klusterPass) signal() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// next takes the first job off the queue, marks it running, and counts it in
// the upgrade's drain; false when the queue is empty. While an upgrade waits
// on the drain, it takes the first job a running state job waits on
// (awaited) instead, which the upgrade then waits for as it waits for the
// state job, and logs it; false when there is none, and the queued jobs wait
// for the drain to lift (ADR-0335 §4, S-0923).
func (p *klusterPass) next() (klusterJob, bool) {
	p.mu.Lock()
	if len(p.queue) == 0 {
		p.mu.Unlock()
		return klusterJob{}, false
	}
	if p.upgrade.beginKluster() {
		defer p.mu.Unlock()
		return p.take(0), true
	}
	queued := slices.Clone(p.queue)
	p.mu.Unlock()
	want, stateJob, ok := p.awaited(queued)
	if !ok {
		return klusterJob{}, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	i := slices.IndexFunc(p.queue, func(q klusterJob) bool {
		return q.kind == want.kind && q.story == want.story && q.head == want.head
	})
	if i < 0 {
		return klusterJob{}, false // taken or moved to another head meanwhile: the next look tells
	}
	p.upgrade.beginAwaited()
	j := p.take(i)
	p.o.Logger.Info("kluster job started during the upgrade's drain", "component", "serve", "root", p.e.Root, "kind", j.kind, "story", j.story, "head", j.head, "state_job", stateJob)
	return j, true
}

// take takes the queued job at i off the queue and marks it running; p.mu is
// held.
func (p *klusterPass) take(i int) klusterJob {
	j := p.queue[i]
	p.queue = slices.Delete(p.queue, i, i+1)
	p.running = &j
	return j
}

// done marks the job running as ended, counting its end in the upgrade's
// drain; once it is, it does nothing more.
func (p *klusterPass) done() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.running != nil {
		p.running = nil
		p.upgrade.endKluster()
	}
}

// hasQueued reports whether a job waits in the queue.
func (p *klusterPass) hasQueued() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.queue) > 0
}

// drain runs the queued jobs one at a time, in order, until the queue is
// empty, an upgrade waits on the drain, or ctx ends.
func (p *klusterPass) drain(ctx context.Context) {
	for ctx.Err() == nil {
		j, ok := p.next()
		if !ok {
			return
		}
		p.run(ctx, j)
		p.done()
	}
}

// run runs one job, unless the action was turned off or the block removed
// since it was queued, or, for a deploy or a promotion, its deploy command;
// a job a story's agent asked for then ends refused, and one the looks queued
// is logged not run, with why (notRun). Its end is kept in the
// job's state, and told in a kluster event, when the agent asked for it.
func (p *klusterPass) run(ctx context.Context, j klusterJob) {
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		p.o.Logger.Warn("kluster job not run", "component", "serve", "root", p.e.Root, "kind", j.kind, "story", j.story, "err", err.Error())
		if j.asked() {
			p.endAsked(nil, j, refusedEnd(fmt.Sprintf("flai serve could not read the project to run it (%v); ask again", err)))
		}
		return
	}
	end := p.runIn(ctx, repo, j)
	if j.asked() {
		p.endAsked(repo, j, end)
	}
}

// runIn runs j in the project repo and answers how it ended. A job refused
// because the kluster host action went off, or its block was removed, while
// it waited carries the operator's Turn on kluster; the agent that asked
// reads its end, so its words keep the command beside the button (ADR-0402
// § 3).
func (p *klusterPass) runIn(ctx context.Context, repo *workitem.Repo, j klusterJob) klusterEnd {
	switch {
	case repo.Manifest.Kluster == nil:
		return p.notRun(j, "the manifest's kluster: block was removed while the job waited; asking again is refused until the operator turns the kluster host action on again, with **Turn on kluster** or flai serve enable kluster, which writes one",
			actions.TurnOn(hostapi.ActionKluster))
	case !p.on(repo.Manifest):
		return p.notRun(j, "the kluster host action was turned off while the job waited; turning it on again is the operator's, with **Turn on kluster** or flai serve enable kluster",
			actions.TurnOn(hostapi.ActionKluster))
	case j.kind != klusterTeardown && !klusterDeployable(repo.Manifest):
		return p.notRun(j, "the manifest's kluster: block names no deploy command now, so deploys are not set up yet")
	}
	switch j.kind {
	case klusterDeploy:
		it, err := repo.Get(j.story)
		if err != nil {
			return p.notRun(j, fmt.Sprintf("flai serve could not read %s to deploy it (%v)", j.story, err))
		}
		flow := repo.Flow()
		if deploys, _ := klusterRuns(flow, it.Status); !klusterHolds(flow, it) || (!j.asked() && !deploys) {
			// left the state since it was queued: the next look tears it down
			// once it is no longer underway
			return p.notRun(j, fmt.Sprintf("%s is %s now, and flai serve deploys a story only while it is in progress, at its agent's request, or in a state whose runs name the cluster's deploy", j.story, it.Status))
		}
		return p.deploy(ctx, repo, j, it.Status)
	case klusterChecks:
		it, err := repo.Get(j.story)
		if err != nil {
			return p.notRun(j, fmt.Sprintf("flai serve could not read %s to run its checks (%v)", j.story, err))
		}
		flow := repo.Flow()
		if _, checks := klusterRuns(flow, it.Status); !klusterHolds(flow, it) || (!j.asked() && !checks) {
			return p.notRun(j, fmt.Sprintf("%s is %s now, and flai serve runs a story's checks against its namespace only while it is in progress, at its agent's request, or in a state whose runs name the cluster's checks", j.story, it.Status))
		}
		if j.asked() {
			return p.checksJob(ctx, repo, j)
		}
		// a head is tried once in a state, as a deploy's is: its send back, if
		// the run fails, is kept with it; a run flai serve's stop cuts leaves
		// what was tried as it stood (ADR-0335 §2). It is running until the run
		// ends, so that a state job does not take the failure of the run before
		// it, which the record still holds, for its own (statejob's klusterSaid)
		ns, _ := kluster.StoryNamespace(j.story)
		before, had := readKlusterTried(mainCheckout(repo), ns)
		p.tried(repo, klusterTried{Story: j.story, Head: j.head, State: it.Status, Outcome: kluster.OutcomeRunning, At: p.o.Now().UTC()})
		end := p.checksJob(ctx, repo, j)
		if end.outcome == "" {
			p.untried(repo, j.story, before, had)
			return end
		}
		p.ranChecks(repo, j, end.outcome)
		return end
	case klusterTeardown:
		return p.teardown(ctx, repo, j)
	case klusterPromote:
		p.promote(ctx, repo)
	}
	return klusterEnd{}
}

// klusterFailure is why a job failed: the step, empty when the job was
// refused before its first step, its exit code (-1 for none), its log, the
// error, and the operator's steps the error names, as actions (ADR-0402),
// none for most failures.
type klusterFailure struct {
	step string
	exit int
	log  string
	err  string
	acts []actions.Action
}

// klusterEnd is how a story's job ended, for its state and its kluster event:
// its outcome, empty when flai serve stopped under it and the next start ends
// it interrupted; the commit it built or found; why it failed or was refused;
// the steps and log of the namespace's record; the checks run it ran, nil
// when none did; and the steps a refusal names for the operator, as actions
// (ADR-0402), none for most ends.
type klusterEnd struct {
	outcome string
	commit  string
	fail    klusterFailure
	steps   []kluster.Step
	log     string
	checks  *kluster.ChecksResult
	actions []actions.Action
}

// refusedEnd is a job that ran nothing, for why, naming acts, the steps why
// asks of the operator, if any.
func refusedEnd(why string, acts ...actions.Action) klusterEnd {
	return klusterEnd{outcome: kluster.OutcomeRefused, fail: klusterFailure{exit: -1, err: why}, actions: acts}
}

// carriedActions are the operator's steps the first error in err's chain
// that carries them names (actions.WithActions), none when no error does.
func carriedActions(err error) []actions.Action {
	var carried interface{ Actions() []actions.Action }
	if errors.As(err, &carried) {
		return carried.Actions()
	}
	return nil
}

// notRun is j refused before it ran anything, for why, naming acts, the
// operator's steps why asks, which is logged for a job the looks queued: no
// agent is told its end, so the log is its only trace (I-0481).
func (p *klusterPass) notRun(j klusterJob, why string, acts ...actions.Action) klusterEnd {
	if !j.asked() {
		p.o.Logger.Info("kluster job not run", "component", "serve", "root", p.e.Root, "story", j.story, "kind", j.kind, "job_id", j.id, "why", why)
	}
	return refusedEnd(why, acts...)
}

// tried keeps t as what the pass last did for its story's namespace in
// repo's main checkout; a failure to keep it is logged.
func (p *klusterPass) tried(repo *workitem.Repo, t klusterTried) {
	ns, _ := kluster.StoryNamespace(t.Story)
	if err := writeKlusterTried(mainCheckout(repo), ns, t); err != nil {
		p.o.Logger.Warn("kluster job not recorded", "component", "serve", "root", p.e.Root, "story", t.Story, "err", err.Error())
	}
}

// ranChecks keeps that j, a checks run alone the looks queued, has ended: what
// was tried at its head no longer says it is running, a send back the run
// made kept with it, but passed, the run's own outcome being in the
// namespace's record, or refused when outcome says that no check ran.
func (p *klusterPass) ranChecks(repo *workitem.Repo, j klusterJob, outcome string) {
	ns, _ := kluster.StoryNamespace(j.story)
	t, ok := readKlusterTried(mainCheckout(repo), ns)
	if !ok || t.Head != j.head || t.Outcome != kluster.OutcomeRunning {
		return
	}
	t.Outcome = kluster.OutcomePassed
	if outcome == kluster.OutcomeRefused {
		t.Outcome = kluster.OutcomeRefused
	}
	p.tried(repo, t)
}

// untried puts what the pass tried for story's namespace back as it stood
// before a job flai serve's stop cut: before, or nothing when had says there
// was none, so the next serve's first look queues the cut one again at the
// same head (ADR-0335 §2). What was tried keeps a head for a job that ended,
// and, as running, for a checks run alone under way, which a killed flai
// serve leaves so and lookReview counts as not tried.
func (p *klusterPass) untried(repo *workitem.Repo, story string, before klusterTried, had bool) {
	if had {
		p.tried(repo, before)
		return
	}
	ns, _ := kluster.StoryNamespace(story)
	p.forget(mainCheckout(repo), ns)
}

// deploy deploys j's story, whose status is status, at j.head, bringing the
// cluster up first when it is absent, then runs its checks, for a job the
// looks queued only when status's runs name them; it settles the story's
// failure thread for a job the looks queued, and opens none for one its
// agent asked for (ADR-0292 §5). A deploy, or its checks run, that flai
// serve's stop cuts ends with no outcome and leaves what was tried as it
// stood, so that the next serve's first look queues it again and the next
// start ends an asked-for one interrupted (ADR-0335 §2).
func (p *klusterPass) deploy(ctx context.Context, repo *workitem.Repo, j klusterJob, status string) klusterEnd {
	root := mainCheckout(repo)
	ns, _ := kluster.StoryNamespace(j.story)
	p.startAsked(j)
	p.journalJob(j, "started", fmt.Sprintf("deploy of %s into %s at %s", j.story, ns, short(j.head)))
	p.o.Logger.Info("kluster deploy started", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "commit", j.head, "by", j.asker())
	r, fail, err := p.deployOnce(ctx, repo, j, status)
	end := klusterEnd{outcome: kluster.OutcomePassed, commit: j.head, fail: klusterFailure{exit: -1}, steps: r.Steps, log: kluster.LogDir(root, ns)}
	switch {
	case err != nil && kluster.Stopped(ctx):
		// flai serve stops: the next look queues it again, and the next start
		// ends an asked-for one interrupted
		p.journalJob(j, "failed", fmt.Sprintf("deploy of %s into %s at %s interrupted %s: %s: %v", j.story, ns, short(j.head), fail.where(), kluster.ErrServeStopped, err))
		p.o.Logger.Info("kluster deploy interrupted", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "commit", j.head, "step", fail.step, "by", j.asker(), "err", err.Error())
		return klusterEnd{}
	case errors.Is(err, kluster.ErrBusy):
		// another job holds the lock: the next look queues it again, and the
		// agent asks again
		p.journalJob(j, "failed", fmt.Sprintf("deploy of %s into %s at %s not run, another job holding the lock: %v", j.story, ns, short(j.head), err))
		p.o.Logger.Info("kluster deploy not run", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "commit", j.head, "err", err.Error())
		return refusedEnd(err.Error())
	}
	before, had := readKlusterTried(root, ns)
	if !j.asked() {
		tried := klusterTried{Story: j.story, Head: j.head, State: status, Outcome: kluster.OutcomePassed, At: p.o.Now().UTC()}
		if err != nil {
			tried.Outcome = kluster.OutcomeFailed
		}
		p.tried(repo, tried)
	}
	if err != nil {
		p.journalJob(j, "failed", fmt.Sprintf("deploy of %s into %s at %s failed %s: %s", j.story, ns, short(j.head), fail.where(), fail.err))
		p.o.Logger.Warn("kluster deploy failed", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "commit", j.head, "step", fail.step, "exit_code", fail.exit, "log", fail.log, "by", j.asker())
		if !j.asked() {
			p.failed(repo, j, ns, fail)
		}
		end.outcome, end.fail, end.log, end.actions = kluster.OutcomeFailed, fail, cmp.Or(fail.log, end.log), fail.acts
		return end
	}
	p.journalJob(j, "done", fmt.Sprintf("deployed %s into %s at %s", j.story, ns, short(j.head)))
	p.o.Logger.Info("kluster deploy passed", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "commit", j.head, "by", j.asker())
	p.passed(repo, j, ns)
	if _, checks := klusterRuns(repo.Flow(), status); !j.asked() && !checks {
		return end // the state's runs name the deploy alone
	}
	run, unread := p.checks(ctx, repo, j, ns)
	if unread != "" {
		// the checks the namespace's commit names could not be read: the run
		// is refused, naming the commit, and never takes main's (ADR-0353 §3)
		end.outcome, end.fail = kluster.OutcomeFailed, klusterFailure{step: "checks", exit: -1, err: unread}
		p.journalJob(j, "failed", fmt.Sprintf("checks of %s against %s at %s not run: %s", j.story, ns, short(j.head), unread))
		if !j.asked() {
			p.failed(repo, j, ns, end.fail)
		}
		return end
	}
	if run == nil {
		return end
	}
	if run.Outcome == kluster.OutcomeInterrupted {
		if !j.asked() {
			p.untried(repo, j.story, before, had)
		}
		return klusterEnd{}
	}
	end.checks = checksResult(*run, j.head)
	if run.Outcome != kluster.OutcomePassed {
		end.outcome, end.log = kluster.OutcomeFailed, run.Log
		end.fail = klusterFailure{step: "checks", exit: failedExit(*run), log: run.Log, err: checksEnded(*run)}
	}
	return end
}

// checksJob runs the checks a story's agent asked for against j's story's
// namespace as it is deployed (ADR-0292 §1, §2): the review's checks run,
// with the namespace's variables and flai's whole kubeconfig. It runs nothing
// and ends refused when the checks host action went off, no checks are named,
// or the namespace is no longer deployed at the story branch's head with a
// deploy that passed, carrying the operator's steps the refusal names:
// Turn on checks, none for no checks named, or Deploy then Run the checks.
// Otherwise it heals the cluster's kept kubeconfig first, and ends refused
// when that fails, or when the run could not start, carrying the steps its
// error names, such as Open the narrative of a story with no worktree. A run
// that does not pass ends the job failed at the check it stopped at, with
// that check's exit code, and opens no thread.
func (p *klusterPass) checksJob(ctx context.Context, repo *workitem.Repo, j klusterJob) klusterEnd {
	ns, _ := kluster.StoryNamespace(j.story)
	cfg, env, no := p.checksReady(repo, j.story, !j.asked())
	why, unread := no.why, no.unread
	switch {
	case unread && !j.asked():
		// the review's checks alone, whose manifest or kluster: block at the
		// namespace's commit cannot be read, fail at the checks step and send
		// the story back, as after a deploy, never taking main's (ADR-0353 §3)
		end := klusterEnd{outcome: kluster.OutcomeFailed, commit: j.head, fail: klusterFailure{step: "checks", exit: -1, err: why, acts: no.acts}}
		p.journalJob(j, "failed", fmt.Sprintf("checks of %s against %s at %s not run: %s", j.story, ns, short(j.head), why))
		p.failed(repo, j, ns, end.fail)
		return end
	case unread:
		return refusedEnd(why+". So flai serve ran no checks for "+j.story, no.acts...)
	case no.deploy:
		return refusedEnd(why+", so flai serve ran no checks for "+j.story+": "+deployFirst(j.story), deployFirstActions(j.story)...)
	case why != "":
		return refusedEnd(why+", so flai serve ran no checks for "+j.story, no.acts...)
	}
	p.startAsked(j)
	if end, ok := p.healFor(ctx, repo, j); !ok {
		return end
	}
	run, err := p.runChecks(ctx, repo, j, ns, cfg, env)
	switch {
	case err != nil && kluster.Stopped(ctx), err == nil && run.Outcome == kluster.OutcomeInterrupted:
		return klusterEnd{} // flai serve stops: the next start ends it interrupted
	case err != nil:
		return refusedEnd(fmt.Sprintf("flai serve could not start the checks of %s against its namespace %s: %v. Ask again once that is put right", j.story, ns, err), carriedActions(err)...)
	}
	commit := cmp.Or(run.Commit, j.head)
	end := klusterEnd{outcome: kluster.OutcomePassed, commit: commit, fail: klusterFailure{exit: -1}, log: run.Log, checks: checksResult(*run, commit)}
	if run.Outcome != kluster.OutcomePassed {
		step := "checks"
		if n := len(run.Steps); n > 0 {
			step = run.Steps[n-1].Name
		}
		end.outcome = kluster.OutcomeFailed
		end.fail = klusterFailure{step: step, exit: failedExit(*run), log: run.Log, err: checksEnded(*run)}
	}
	return end
}

// healFor heals the cluster's kept kubeconfig before j's checks run with it,
// as each flai kluster job does before its first step, logging a heal, since
// flai serve's jobs keep no output. When the heal fails it answers how the
// job ends, ok false: refused, naming the error, or with no outcome when
// flai serve's stop cut it.
func (p *klusterPass) healFor(ctx context.Context, repo *workitem.Repo, j klusterJob) (end klusterEnd, ok bool) {
	healed, err := p.jobs.Heal(ctx, mainCheckout(repo), repo.Manifest)
	switch {
	case err != nil && kluster.Stopped(ctx):
		return klusterEnd{}, false // flai serve stops: the next start ends it interrupted
	case err != nil:
		p.o.Logger.Info("kluster checks not run", "component", "serve", "root", p.e.Root, "story", j.story, "err", err.Error())
		return refusedEnd(fmt.Sprintf("flai serve could not heal the cluster's kubeconfig before the checks of %s: %v. Run flai kluster up, or the operator's **Start the cluster**, which writes the kubeconfig again, and ask again", j.story, err), actions.StartCluster()), false
	case healed:
		p.o.Logger.Info("kluster kubeconfig healed before a checks run", "component", "serve", "root", p.e.Root, "story", j.story)
	}
	return klusterEnd{}, true
}

// deployFirst says what a story's agent does when its namespace is not
// deployed at its head with a deploy that passed, naming the operator's
// buttons deployFirstActions gives beside its commands (ADR-0402 § 3).
func deployFirst(story string) string {
	return fmt.Sprintf("deploy it first with flai kluster deploy %[1]s --job, or the tool kluster_deploy, which runs the checks once the deploy passes, and ask for a checks run again once its kluster event says it passed; the operator's **Deploy %[1]s** and **Run the checks** do the same", story)
}

// deployFirstActions are the operator's steps deployFirst names for story:
// its deploy, then its checks run against the namespace.
func deployFirstActions(story string) []actions.Action {
	return []actions.Action{actions.Deploy(story), actions.RunChecks(story)}
}

// checksEnded says how a checks run that did not pass ended, and where.
func checksEnded(run ChecksRun) string {
	return fmt.Sprintf("the checks run against the namespace ended %s, at %s", run.Outcome, failedCheck(run))
}

// failedExit is the exit code of the check a run that did not pass stopped
// at, -1 when it gave none.
func failedExit(run ChecksRun) int {
	if n := len(run.Steps); n > 0 && run.Steps[n-1].Exit != nil {
		return *run.Steps[n-1].Exit
	}
	return -1
}

// checksResult is run, a checks run against a namespace deployed at commit,
// as a job's state keeps it: each check that ran, passed but for the last of
// a run that did not pass, which ended as the run did.
func checksResult(run ChecksRun, commit string) *kluster.ChecksResult {
	out := &kluster.ChecksResult{Outcome: run.Outcome, Commit: commit, Log: run.Log}
	for i, step := range run.Steps {
		c := kluster.Check{Name: step.Name, Outcome: kluster.OutcomePassed, ExitCode: step.Exit, Log: run.Log}
		if i == len(run.Steps)-1 && run.Outcome != kluster.OutcomePassed {
			c.Outcome = run.Outcome
		}
		out.Checks = append(out.Checks, c)
	}
	return out
}

// checks runs j's story's checks against its namespace once its deploy has
// passed, in the same job, while the checks host action is on and the
// project names checks. A run that ends keeps its outcome at j.head in the
// namespace's record, which an acceptance reads (ADR-0254 §5a); one that
// does not pass opens one thread on the story and sends it back to
// in-progress, as a failed deploy does, unless its agent asked for the job
// (ADR-0292 §5), and one that passes resolves it. It answers the run, or nil
// when none ended, and unread, why none started, when the manifest, or its
// kluster: block, at the commit the namespace was deployed at could not be
// read (ADR-0353 §3).
func (p *klusterPass) checks(ctx context.Context, repo *workitem.Repo, j klusterJob, ns string) (run *ChecksRun, unread string) {
	cfg, env, no := p.checksReady(repo, j.story, false)
	switch {
	case no.unread:
		return nil, no.why
	case no.why != "":
		// the checks off or none named, or the head moved since the deploy:
		// the next look deploys it again
		p.o.Logger.Debug("kluster checks not run", "component", "serve", "root", p.e.Root, "story", j.story, "why", no.why)
		return nil, ""
	}
	run, _ = p.runChecks(ctx, repo, j, ns, cfg, env)
	return run, ""
}

// runChecks runs cfg's checks for j's story with env, its namespace ns's
// variables, for who asked for j, in the story's container when its agent
// runs in one. It keeps the outcome and the log in the namespace's record at
// the commit the variables name, resolves the story's checks thread on a
// pass, and on a failure sends the story back with a thread unless its agent
// asked for j. A run flai serve's stop cut, interrupted, is no failure: it
// opens no thread and sends nothing back (ADR-0335 §2), while an operator's
// cancel and a timeout do. It answers the run, or why it could not start
// one.
func (p *klusterPass) runChecks(ctx context.Context, repo *workitem.Repo, j klusterJob, ns string, cfg ChecksConfig, env []string) (*ChecksRun, error) {
	commit := cmp.Or(envValue(env, "FLAI_KLUSTER_COMMIT"), j.head)
	p.journalJob(j, "started", fmt.Sprintf("checks of %s against %s at %s", j.story, ns, short(commit)))
	p.o.Logger.Info("kluster checks started", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "commit", commit, "by", j.asker())
	agents := AgentConfig{}
	if p.o.Agent != nil {
		agents = p.o.Agent(p.e.Root)
	}
	in := checksContainerOf(repo, j.story, agents, dockerOf(p.o), p.o.imageJobs, p.e.Key)
	run, err := ChecksOf(mainCheckout(repo)).RunAs(ctx, j.asker(), j.story, repo.WorktreePath(j.story), cfg, env, in, p.o.Now)
	if err != nil {
		p.journalJob(j, "failed", fmt.Sprintf("checks of %s against %s at %s not run: %v", j.story, ns, short(commit), err))
		p.o.Logger.Info("kluster checks not run", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "err", err.Error())
		return nil, err
	}
	if err := kluster.RecordChecks(mainCheckout(repo), ns, commit, run.Outcome, run.Log, run.AskedBy); err != nil {
		p.o.Logger.Warn("kluster checks outcome not recorded", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "commit", commit, "outcome", run.Outcome, "err", err.Error())
	}
	if run.Outcome == kluster.OutcomePassed {
		p.journalJob(j, "done", fmt.Sprintf("checks of %s against %s at %s passed", j.story, ns, short(commit)))
		p.o.Logger.Info("kluster checks passed", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "commit", commit, "by", j.asker())
		p.clear(repo, j.story, checksFailureTitle(j.story), fmt.Sprintf("flai serve's checks of %s against its namespace %s passed at %s.", j.story, ns, short(commit)))
		return &run, nil
	}
	check := failedCheck(run)
	if run.Outcome == kluster.OutcomeInterrupted {
		p.journalJob(j, "failed", fmt.Sprintf("checks of %s against %s at %s interrupted at %s: %s", j.story, ns, short(commit), check, kluster.ErrServeStopped))
		p.o.Logger.Info("kluster checks interrupted", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "commit", commit, "check", check, "log", run.Log, "by", j.asker())
		return &run, nil
	}
	p.journalJob(j, "failed", fmt.Sprintf("checks of %s against %s at %s %s at %s", j.story, ns, short(commit), run.Outcome, check))
	p.o.Logger.Warn("kluster checks failed", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "commit", commit, "outcome", run.Outcome, "check", check, "log", run.Log, "by", j.asker())
	if !j.asked() {
		reason := fmt.Sprintf("flai serve's checks of %s against its kluster namespace ended %s, at %s, at commit %s", j.story, run.Outcome, check, short(j.head))
		p.sendBack(repo, j, ns, checksFailureTitle(j.story), reason, workflow.KlusterChecks, run.Log, func(to, unsent string) string { return checksFailureText(j, ns, run, to, unsent) }, checksFailureActions(j.story))
	}
	return &run, nil
}

// failedCheck names the check a run that did not pass ended at.
func failedCheck(run ChecksRun) string {
	if len(run.Steps) == 0 {
		return "no check"
	}
	return "the check " + run.Steps[len(run.Steps)-1].Name
}

// checksFailureTitle is the title of the checks failure thread on story,
// which the story's move back to review knows it by (sendback.KindKluster).
func checksFailureTitle(story string) string { return sendback.KlusterChecksTitle(story) }

// checksFailureText names the outcome, the check it ended at, the namespace,
// the commit, and the log, and says what flai serve did with the story, as
// heldText does for to and unsent, what happens next, what the operator's
// buttons of checksFailureActions do, and where the agent and the operator
// see the run (ADR-0402 § 3).
func checksFailureText(j klusterJob, ns string, run ChecksRun, to, unsent string) string {
	log := "no log"
	if run.Log != "" {
		log = "`" + run.Log + "`"
	}
	return fmt.Sprintf("flai serve's checks of %[1]s against its namespace `%[2]s` at %[3]s ended %[4]s, at %[5]s. Their log is %[6]s.\n\n%[7]s "+
		"The operator's **Run the checks** runs them again against the namespace as it is deployed, when the cause was outside the story. "+
		"Its agent sees the run with flai checks status %[1]s, and the operator in the Checks section of %[1]s's review page.",
		j.story, ns, j.head, run.Outcome, failedCheck(run), log, heldText(j.story, to, unsent, "a checks run against it passes"))
}

// checksFailureActions are the operator's steps on a checks failure thread
// of story: its checks run again against the namespace, and its deploy at
// its head, which runs them once it passes.
func checksFailureActions(story string) []actions.Action {
	return []actions.Action{actions.RunChecks(story), actions.Deploy(story)}
}

// heldText says what flai serve did with story after a failure in its
// namespace: sent it back to to, in-progress in the baseline, keeping its
// namespace, or, with unsent, why it did not; and when it resolves the
// thread, once what passes says passes, and that the story's move back to
// review resolves it too, at any head (ADR-0410 §2). A story sent back is
// told that its agent may ask for its deploy before review, and that the
// review deploys it again only when that has not passed at its head (ADR-0292 §1, §3). The
// agent's commands stay, and the operator's **Deploy** button, the thread's
// action, is named beside them (ADR-0402 § 3). An empty to is a send back
// the workflow names no state for.
func heldText(story, to, unsent, passes string) string {
	if unsent != "" {
		return fmt.Sprintf("flai serve did not send %[1]s %[4]s: %[2]s. It deploys again at the story's next head in review, and resolves this thread once %[3]s; a move of %[1]s to review resolves it too. The operator's **Deploy %[1]s** deploys it at its committed head before then.", story, unsent, passes, backTo(to))
	}
	return fmt.Sprintf("flai serve sent %[1]s %[3]s, and keeps its namespace as the failure left it, so that its agent and the operator can look at what failed. The agent fixes the change or, when the cause is outside the story, says so on this thread. Before the story is back in review, its agent may ask flai serve to deploy it at its committed head, with the MCP tool kluster_deploy or flai kluster deploy %[1]s --job, which runs the checks once the deploy passes while the checks host action is on; the operator's **Deploy %[1]s** does the same. Once %[1]s is back in review, at a new head or the same one, flai serve deploys it again in place only when its deploy, and its checks while the checks host action is on, have not passed at its head. flai serve resolves this thread once %[2]s at the agent's asking, and the move of %[1]s back to review resolves it, at a new head or the same one; a deploy or checks run in review that fails opens a new one. Cancelling or accepting %[1]s tears the namespace down.", story, passes, backTo(to))
}

// backTo says where a send back goes: back to to, or back when the workflow
// names no state.
func backTo(to string) string {
	if to == "" {
		return "back"
	}
	return "back to " + to
}

// deployOnce brings the cluster up when it is absent, then deploys j's
// story, whose status is status, from its worktree for who asked, and
// answers the namespace's record; on a failure it says which step failed and
// where its log is, and a story with no worktree carries the operator's
// Open the narrative.
func (p *klusterPass) deployOnce(ctx context.Context, repo *workitem.Repo, j klusterJob, status string) (kluster.Record, klusterFailure, error) {
	root, m := mainCheckout(repo), repo.Manifest
	dir := repo.WorktreePath(j.story)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		// the words keep the agent's command; the operator's step is the
		// button beside them (ADR-0402 § 3)
		err := fmt.Errorf("%s has no worktree at %s to build and deploy from; open it with flai stream open %s", j.story, dir, j.story)
		return kluster.Record{}, klusterFailure{exit: -1, err: err.Error(), acts: []actions.Action{actions.OpenNarrative(j.story)}}, err
	}
	absent, err := p.jobs.Absent(ctx, root, m)
	if err != nil {
		return kluster.Record{}, klusterFailure{step: "up", exit: -1, err: err.Error()}, err
	}
	if absent {
		if err := p.up(ctx, root, m); err != nil {
			return kluster.Record{}, klusterFailure{step: "up", exit: kluster.ExitCode(err), log: klusterUpLog(root), err: err.Error()}, err
		}
	}
	r, err := p.jobs.Deploy(ctx, root, m, j.asker(), j.story, status, dir, j.head)
	if err == nil {
		return r, klusterFailure{exit: -1}, nil
	}
	return r, failureOf(r, err), err
}

// failureOf says where a job that answered r and err failed: the step, its
// exit code, and its log, from the step's error or else from the record.
func failureOf(r kluster.Record, err error) klusterFailure {
	f := klusterFailure{exit: -1, err: err.Error()}
	var se *kluster.StepError
	switch {
	case errors.As(err, &se):
		f.step, f.exit, f.log = se.Step, se.ExitCode, se.Log
	case r.FailedStep != "":
		f.step, f.exit = r.FailedStep, r.ExitCode
		for _, s := range r.Steps {
			if s.Name == r.FailedStep {
				f.log = s.Log
			}
		}
	}
	return f
}

// up brings the cluster up within kluster.timeout, its output to the
// bring-up log.
func (p *klusterPass) up(ctx context.Context, root string, m manifest.Manifest) error {
	if p.o.Host.Kluster != nil {
		if running, _ := p.o.Host.Kluster.State(root); running != nil {
			return fmt.Errorf("%w: the dashboard's kluster %s of the cluster %s runs since %s", kluster.ErrBusy, running.Action, running.Cluster, running.StartedAt)
		}
	}
	if err := os.MkdirAll(kluster.Dir(root), 0o755); err != nil {
		return fmt.Errorf("make the folder for the kluster's bring-up log: %w", err)
	}
	f, err := os.Create(klusterUpLog(root))
	if err != nil {
		return fmt.Errorf("open the kluster's bring-up log %s: %w", klusterUpLog(root), err)
	}
	ctx, cancel := context.WithTimeout(ctx, m.KlusterTimeout())
	defer cancel()
	p.o.Logger.Info("kluster absent, brought up before a deploy", "component", "serve", "root", p.e.Root, "log", klusterUpLog(root))
	err = p.jobs.Up(ctx, root, m, f)
	if cerr := f.Close(); err == nil && cerr != nil {
		err = fmt.Errorf("close the kluster's bring-up log %s: %w", klusterUpLog(root), cerr)
	}
	return err
}

// failed opens the story's deploy failure thread, or adds the new failure to
// the one open, and sends the story back, to in-progress in the baseline.
// The thread's entry carries the operator's steps the failure names, such as
// Open the narrative, then Deploy.
func (p *klusterPass) failed(repo *workitem.Repo, j klusterJob, ns string, f klusterFailure) {
	reason := fmt.Sprintf("flai serve's kluster %s of %s failed %s, at commit %s", j.kind, j.story, f.where(), short(j.head))
	p.sendBack(repo, j, ns, klusterFailureTitle(j.story), reason, workflow.KlusterDeploy, f.log, func(to, unsent string) string { return klusterFailureText(j, ns, f, to, unsent) },
		actions.Union(f.acts, []actions.Action{actions.Deploy(j.story)}))
}

// sendBack opens the thread titled title on j's story, or adds to the one
// open, with what text says for the state the story is sent back to and why
// it was not sent back, empty when it was; then, once the thread is open,
// moves the story along the workflow's transition with the send-back effect
// out of its state, whose runs name a cluster step, review to in-progress in
// the baseline, as flai for reason, and keeps the send back with what the
// pass tried for namespace ns (ADR-0254 §5a, ADR-0301, ADR-0312 §4). It moves
// nothing when the kluster action went off meanwhile, the story is no longer
// in such a state at j.head, or the workflow has no send back out of its
// state, and the thread says so. A story it sends back out of the
// validating lane has its approval withdrawn and the send-back journalled
// once, with the cause kluster, its step, the cluster's step, and log, the
// step's log (laneSentBack, ADR-0394 choice 7). The thread's entry carries
// acts, the operator's steps its text names (ADR-0402 § 2).
func (p *klusterPass) sendBack(repo *workitem.Repo, j klusterJob, ns, title, reason, step, log string, text func(to, unsent string) string, acts []actions.Action) {
	fresh, it, to, unsent := p.inKlusterStateAt(j)
	th := p.report(repo, j.story, title, text(to, unsent), acts...)
	if unsent != "" {
		p.o.Logger.Info("story not sent back after its kluster failure", "component", "serve", "root", p.e.Root, "story", j.story, "commit", j.head, "why", unsent)
		return
	}
	if th == nil {
		return // no thread to send it back on: report warned of it
	}
	now := p.o.Now()
	from := it.Status
	if _, err := fresh.Transition(it, to, sendBackBy, reason, now); err != nil {
		p.o.Logger.Warn("story not sent back after its kluster failure", "component", "serve", "root", p.e.Root, "story", j.story, "to", to, "thread", th.ID, "err", err.Error())
		return
	}
	if _, lane := laneOf(fresh.Flow(), from); lane {
		laneSentBack(p.o, p.e, fresh, j.story, "", metrics.CauseKluster, laneStep(closeout.StateStep{Kind: closeout.StateStepKluster, Name: step}), from, to, th.ID, log)
	}
	root := mainCheckout(fresh)
	t, _ := readKlusterTried(root, ns)
	t.Story = j.story
	t.SentBack = &klusterSentBack{Head: j.head, Thread: th.ID, Reason: reason, To: to, At: now.UTC().Truncate(time.Second)}
	if err := writeKlusterTried(root, ns, t); err != nil {
		p.o.Logger.Warn("kluster send back not recorded, so the story's namespace is not kept and its agent not started for it", "component", "serve", "root", p.e.Root, "story", j.story, "thread", th.ID, "err", err.Error())
	}
	p.journal("done", fmt.Sprintf("sent %s %s on %s: %s", j.story, backTo(to), th.ID, reason))
	p.o.Logger.Info("story sent back after its kluster failure", "component", "serve", "root", p.e.Root, "story", j.story, "to", to, "thread", th.ID, "reason", reason)
}

// inKlusterStateAt reads the project and j's story again, and answers them,
// with the state the workflow's send back out of the story's state goes to,
// and an empty why when the story may be sent back: the kluster action is
// still on, the story is still in a state whose runs name a cluster step, at
// j.head, and the workflow sends it back from there. Otherwise why says, in a
// thread's words, why it is not sent back, and to is where the workflow
// sends back a story from the first such state, empty when it names nowhere.
func (p *klusterPass) inKlusterStateAt(j klusterJob) (repo *workitem.Repo, it *workitem.Item, to, why string) {
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		return nil, nil, sentBackTo(p.o.flow()), "flai serve could not read the project again to move it (" + err.Error() + ")"
	}
	flow := repo.Flow()
	to = sentBackTo(flow)
	if !p.on(repo.Manifest) {
		return nil, nil, to, "the kluster host action was turned off meanwhile"
	}
	if it, err = repo.Get(j.story); err != nil {
		return nil, nil, to, "flai serve could not read the story again to move it (" + err.Error() + ")"
	}
	if !klusterIn(flow, it.Status) || it.Archived {
		return nil, nil, to, fmt.Sprintf("it is %s now, no longer in a state whose runs name the cluster's deploy or checks", it.Status)
	}
	back, ok := flow.SendBack(it.Type, it.Status)
	if !ok {
		return nil, nil, "", fmt.Sprintf("the workflow has no transition with the send-back effect out of %s, so flai serve has nowhere to send it", it.Status)
	}
	if head, err := kluster.StoryHead(gitOf(p.o), mainCheckout(repo), j.story); err != nil || head != j.head {
		return nil, nil, back.To, fmt.Sprintf("its branch is no longer at %s", short(j.head))
	}
	return repo, it, back.To, ""
}

// sentBackTo is the state flow sends a story back to from the first state
// whose runs name a cluster step, in-progress in the baseline; empty when it
// names none.
func sentBackTo(flow workflow.Workflow) string {
	for _, from := range flow.KlusterStates() {
		if back, ok := flow.SendBack(workflow.TypeStory, from); ok {
			return back.To
		}
	}
	return ""
}

// passed resolves the story's deploy failure thread, if one is open.
func (p *klusterPass) passed(repo *workitem.Repo, j klusterJob, ns string) {
	p.clear(repo, j.story, klusterFailureTitle(j.story), fmt.Sprintf("flai serve deployed %s into its namespace %s at %s.", j.story, ns, short(j.head)))
}

// teardown tears j's story down, from its worktree or the main checkout when
// it is gone, unless it is back in review, or back in progress for a
// teardown a look queued, and settles its teardown failure thread; a story
// done or cancelled has its deploy and checks failure threads resolved too. A
// failure is kept with the story's column, so that it is tried again only
// once the story moves; one its agent asked for opens no thread (ADR-0292
// §5).
func (p *klusterPass) teardown(ctx context.Context, repo *workitem.Repo, j klusterJob) klusterEnd {
	it, err := repo.Get(j.story)
	if err != nil {
		p.o.Logger.Warn("kluster teardown not run", "component", "serve", "root", p.e.Root, "story", j.story, "err", err.Error())
		return refusedEnd(fmt.Sprintf("flai serve could not read %s to tear it down (%v)", j.story, err))
	}
	flow := repo.Flow()
	if klusterIn(flow, it.Status) && !it.Archived {
		// back in a state that deploys it: its deploy updates the namespace in place
		return p.notRun(j, fmt.Sprintf("%s moved to %s while the teardown waited, and a namespace in a state whose runs name the cluster's deploy or checks is that state's: flai serve tears it down once the story is no longer underway, moved back to ready or backlog, cancelled, or accepted", j.story, it.Status))
	}
	if !j.asked() && klusterHolds(flow, it) {
		return klusterEnd{} // back in progress since it was queued: it keeps its namespace
	}
	root := mainCheckout(repo)
	ns, _ := kluster.StoryNamespace(j.story)
	dir := ""
	if info, err := os.Stat(repo.WorktreePath(j.story)); err == nil && info.IsDir() {
		dir = repo.WorktreePath(j.story)
	}
	p.startAsked(j)
	p.journalJob(j, "started", fmt.Sprintf("teardown of %s's namespace %s, %s", j.story, ns, it.Status))
	p.o.Logger.Info("kluster teardown started", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "status", it.Status, "by", j.asker())
	r, err := p.jobs.Teardown(ctx, root, repo.Manifest, j.asker(), j.story, dir)
	end := klusterEnd{outcome: kluster.OutcomePassed, commit: r.Commit, fail: klusterFailure{exit: -1}, steps: r.Steps}
	switch {
	case errors.Is(err, kluster.ErrNotDeployed):
		p.forget(root, ns)
		p.journalJob(j, "done", fmt.Sprintf("teardown of %s's namespace %s: nothing was deployed", j.story, ns))
		p.o.Logger.Info("kluster teardown found nothing deployed", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns)
	case err != nil && kluster.Stopped(ctx):
		// the next look queues it again, and the next start ends an asked-for
		// one interrupted (ADR-0335 §2)
		p.journalJob(j, "failed", fmt.Sprintf("teardown of %s's namespace %s interrupted: %s: %v", j.story, ns, kluster.ErrServeStopped, err))
		p.o.Logger.Info("kluster teardown interrupted", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "by", j.asker(), "err", err.Error())
		return klusterEnd{}
	case errors.Is(err, kluster.ErrBusy):
		p.journalJob(j, "failed", fmt.Sprintf("teardown of %s's namespace %s not run, another job holding the lock: %v", j.story, ns, err))
		p.o.Logger.Info("kluster teardown not run", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "err", err.Error())
		return refusedEnd(err.Error())
	case err != nil:
		f := failureOf(r, err)
		t, _ := readKlusterTried(root, ns)
		t.Story, t.Teardown, t.At = j.story, it.Status, p.o.Now().UTC()
		if werr := writeKlusterTried(root, ns, t); werr != nil {
			p.o.Logger.Warn("kluster teardown not recorded", "component", "serve", "root", p.e.Root, "story", j.story, "err", werr.Error())
		}
		p.journalJob(j, "failed", fmt.Sprintf("teardown of %s's namespace %s failed %s: %s", j.story, ns, f.where(), f.err))
		p.o.Logger.Warn("kluster teardown failed", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "step", f.step, "exit_code", f.exit, "log", f.log, "by", j.asker())
		if !j.asked() {
			p.report(repo, j.story, teardownFailureTitle(j.story), teardownFailureText(it, ns, r.Commit, f), actions.TearDown(j.story))
		}
		end.outcome, end.fail, end.log = kluster.OutcomeFailed, f, f.log
	default:
		p.forget(root, ns)
		p.journalJob(j, "done", fmt.Sprintf("tore down %s's namespace %s", j.story, ns))
		p.o.Logger.Info("kluster teardown passed", "component", "serve", "root", p.e.Root, "story", j.story, "namespace", ns, "by", j.asker())
		why := fmt.Sprintf("flai serve tore down %s's namespace %s.", j.story, ns)
		p.clear(repo, j.story, teardownFailureTitle(j.story), why)
		if flow.Closed(it.Status) {
			why = fmt.Sprintf("%s is %s, and flai serve tore down its namespace %s.", j.story, it.Status, ns)
			p.clear(repo, j.story, klusterFailureTitle(j.story), why)
			p.clear(repo, j.story, checksFailureTitle(j.story), why)
		}
	}
	return end
}

// promote promotes the main branch's head into the default namespace, and
// settles the promotion failure thread. One that finds the lock held is
// queued again at the next look; one that fails waits for the next
// acceptance. One that flai serve's stop cuts is kept owed, and the next
// serve's first look queues it (ADR-0335 §2); one that ends passed or failed
// pays what was owed.
func (p *klusterPass) promote(ctx context.Context, repo *workitem.Repo) {
	root, m := mainCheckout(repo), repo.Manifest
	ns := m.KlusterNamespace()
	p.journal("started", fmt.Sprintf("promotion of main into %s", ns))
	p.o.Logger.Info("kluster promotion started", "component", "serve", "root", p.e.Root, "namespace", ns)
	branch, err := storygit.MainBranch(gitOf(p.o), root)
	var r kluster.Record
	if err != nil {
		err = fmt.Errorf("find the main branch of %s to promote: %w", root, err)
	} else {
		r, err = p.jobs.Promote(ctx, root, m, branch)
	}
	switch {
	case err != nil && kluster.Stopped(ctx):
		p.owePromotion("flai serve's stop cut a promotion of main")
		p.journal("failed", fmt.Sprintf("promotion of main into %s interrupted, and queued again once flai serve starts: %s: %v", ns, kluster.ErrServeStopped, err))
		p.o.Logger.Info("kluster promotion interrupted", "component", "serve", "root", p.e.Root, "namespace", ns, "err", err.Error())
	case errors.Is(err, kluster.ErrBusy):
		p.mu.Lock()
		p.repromote = true
		p.mu.Unlock()
		p.journal("failed", fmt.Sprintf("promotion of main into %s not run, and queued again at the next look: %v", ns, err))
		p.o.Logger.Info("kluster promotion not run", "component", "serve", "root", p.e.Root, "namespace", ns, "err", err.Error())
	case err != nil:
		p.paidPromotion()
		f := failureOf(r, err)
		p.journal("failed", fmt.Sprintf("promotion of main into %s at %s failed %s: %s", ns, orUnresolved(r.Commit), f.where(), f.err))
		p.o.Logger.Warn("kluster promotion failed", "component", "serve", "root", p.e.Root, "namespace", ns, "commit", r.Commit, "step", f.step, "exit_code", f.exit, "log", f.log)
		p.report(repo, manifest.File, promoteFailureTitle(), promoteFailureText(ns, r.Commit, f), actions.Promote())
	default:
		p.paidPromotion()
		p.journal("done", fmt.Sprintf("promoted main into %s at %s", ns, short(r.Commit)))
		p.o.Logger.Info("kluster promotion passed", "component", "serve", "root", p.e.Root, "namespace", ns, "commit", r.Commit)
		p.clear(repo, manifest.File, promoteFailureTitle(), fmt.Sprintf("flai serve promoted main into the default namespace %s at %s.", ns, short(r.Commit)))
	}
}

// report opens the thread titled title on on, an item or a path, or adds text
// to the one open, the entry carrying acts, the operator's steps text names
// (ADR-0402 § 2), and answers the thread; nil when none could be opened. On
// an item that is finished, as a torn down one often is, the thread is on
// system-flow.yaml (ADR-0365).
func (p *klusterPass) report(repo *workitem.Repo, on, title, text string, acts ...actions.Action) *threads.Thread {
	now := p.o.Now()
	if th := klusterThread(repo, on, title); th != nil {
		if _, err := threads.ReplyWith(repo, th.ID, forgeAuthor, text, now, threads.Marks{Actions: acts}); err != nil {
			p.o.Logger.Warn("kluster failure not written on its thread", "component", "serve", "root", p.e.Root, "on", on, "thread", th.ID, "err", err.Error())
		}
		return th
	}
	th, err := threads.NewByFlai(repo, threads.NewOptions{Title: title, On: on, Author: forgeAuthor, Text: text, Now: now, Actions: acts})
	if err != nil {
		p.o.Logger.Warn("kluster failure thread not opened", "component", "serve", "root", p.e.Root, "on", on, "err", err.Error())
		return nil
	}
	return th
}

// clear resolves the threads titled title on on, or on system-flow.yaml in
// its place, that are open, saying why.
func (p *klusterPass) clear(repo *workitem.Repo, on, title, why string) {
	open, _ := threads.OpenByFlai(repo, on, forgeAuthor, title)
	for _, th := range open {
		if _, err := threads.Resolve(repo, th.ID, forgeAuthor, why, p.o.Now()); err != nil {
			p.o.Logger.Warn("kluster failure thread not resolved", "component", "serve", "root", p.e.Root, "on", on, "thread", th.ID, "err", err.Error())
		}
	}
}

// journal keeps one entry of the pass's in the host's journal, by flai serve.
func (p *klusterPass) journal(outcome, detail string) {
	p.journalBy(forgeAuthor, outcome, detail)
}

// journalJob keeps one entry of job j's in the host's journal: by the agent
// that asked for it, its detail naming the agent, or by flai serve for a job
// a look queued.
func (p *klusterPass) journalJob(j klusterJob, outcome, detail string) {
	if j.asked() {
		detail += ", asked by " + j.by
	}
	p.journalBy(j.asker(), outcome, detail)
}

func (p *klusterPass) journalBy(by, outcome, detail string) {
	if p.o.Host.Record == nil {
		return
	}
	p.o.Host.Record(hostapi.Entry{At: p.o.Now().UTC().Format(time.RFC3339), Action: hostapi.ActionKluster, Method: klusterMethod, Project: p.e.Key, Root: p.e.Root,
		By: by, Outcome: outcome, Detail: detail})
}

// klusterThread is the open thread titled title that flai serve opened on
// on, an item or a path, or on system-flow.yaml in its place, or nil.
func klusterThread(repo *workitem.Repo, on, title string) *threads.Thread {
	open, err := threads.OpenByFlai(repo, on, forgeAuthor, title)
	if err != nil || len(open) == 0 {
		return nil
	}
	return open[0]
}

// klusterFailureTitle is the title of the deploy failure thread on story,
// which the story's move back to review knows it by (sendback.KindKluster).
func klusterFailureTitle(story string) string { return sendback.KlusterDeployTitle(story) }

// klusterFailureText names the job, the step, its exit code, the commit, the
// log, and the error, and says what flai serve did with the story, as
// heldText does for to and unsent, what happens next, and where the agent
// and the operator see the namespace's record (ADR-0402 § 3).
func klusterFailureText(j klusterJob, ns string, f klusterFailure, to, unsent string) string {
	exit, log := f.said()
	return fmt.Sprintf("flai serve's %s of %s into the namespace `%s` at %s failed %s, with %s. Its log is %s.\n\n```text\n%s\n```\n\n%s "+
		"Its agent sees the namespace's record with flai kluster deployments, and the operator on Ops › Deployments.",
		j.kind, j.story, ns, j.head, f.where(), exit, log, f.err, heldText(j.story, to, unsent, "a deploy passes"))
}

func teardownFailureTitle(story string) string {
	return fmt.Sprintf("flai serve could not tear down %s's kluster namespace", story)
}

// teardownFailureText names the story and where it stands, the namespace,
// the commit deployed there, the step, its exit code, the log, and the error,
// and says what happens next and what the operator's **Tear down** button,
// the thread's action, does: the operator reads it, so it names no command
// (ADR-0402 § 3).
func teardownFailureText(it *workitem.Item, ns, commit string, f klusterFailure) string {
	exit, log := f.said()
	return fmt.Sprintf("flai serve's teardown of %[1]s's namespace `%[2]s`, deployed at %[3]s, failed %[4]s, with %[5]s, once %[1]s was %[6]s. Its log is %[7]s.\n\n```text\n%[8]s\n```\n\n"+
		"flai serve moves nothing, keeps the namespace's record, and tries again only once %[1]s moves again. **Tear down %[1]s's namespace** tears it down now, and Ops › Deployments shows how it goes. This thread is resolved once a teardown passes.",
		it.ID, ns, orUnresolved(commit), f.where(), exit, it.Status, log, f.err)
}

func promoteFailureTitle() string {
	return "flai serve could not promote main into the kluster's default namespace"
}

// promoteFailureText names the namespace, main's commit, the step, its exit
// code, the log, and the error, and says what happens next and what the
// operator's **Promote main** button, the thread's action, does: the operator
// reads it, so it names no command (ADR-0402 § 3).
func promoteFailureText(ns, commit string, f klusterFailure) string {
	exit, log := f.said()
	return fmt.Sprintf("flai serve's promotion of main into the default namespace `%s` at %s failed %s, with %s. Its log is %s.\n\n```text\n%s\n```\n\n"+
		"The default namespace keeps what the failed promotion left, and flai serve moves nothing. The next acceptance promotes again; **Promote main** promotes main's head now, and Ops › Deployments shows how it goes. This thread is resolved once a promotion passes.",
		ns, orUnresolved(commit), f.where(), exit, log, f.err)
}

// orUnresolved is commit, or says it was not resolved.
func orUnresolved(commit string) string {
	if commit == "" {
		return "a commit not resolved"
	}
	return commit
}

// said names the failure's exit code and its log, in a thread's words.
func (f klusterFailure) said() (exit, log string) {
	exit, log = "no exit code", "no log"
	if f.exit >= 0 {
		exit = "exit code " + strconv.Itoa(f.exit)
	}
	if f.log != "" {
		log = "`" + f.log + "`"
	}
	return exit, log
}

// where says where the job failed: at its step, or before its first.
func (f klusterFailure) where() string {
	if f.step == "" {
		return "before its first step"
	}
	return "at the " + f.step + " step"
}
