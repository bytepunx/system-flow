package kluster

// The hand-off of a story's kluster job to flai serve (ADR-0292 §1, §5): the
// files a story's agent writes to ask flai serve to deploy its story's
// namespace, run its checks against it, or tear it down, and those flai serve
// writes to answer it and to keep the job's state, as internal/closeout is
// for a close-out. On the host they are under the main checkout's
// .flai-cache/kluster/requests; in a story's container, which does not mount
// that folder, under the story's agent folder,
// .flai-cache/agents/S-nnnn/kluster-requests (ADR-0327). The asker, the MCP
// tool, flai kluster deploy --job, or flai checks run --job, writes
// S-nnnn.<kind>.request.json; flai serve takes it by renaming it to
// S-nnnn.<kind>.taken.json and answers in S-nnnn.<kind>.answer.json with the
// job's id and the jobs ahead of it, or a refusal. The job's state is
// S-nnnn.job.json, one per story. flai serve writes a request itself, marked
// again, to ask once more for an asked job its restart interrupted
// (ADR-0335 §3). While an upgrade waits for its jobs and the
// assistant's turns to end, it keeps a
// request it would queue a job for as S-nnnn.<kind>.held.json, answered held,
// and puts it back once no upgrade waits (ADR-0335 §4).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
)

// The kinds of job a story's agent asks flai serve for.
const (
	// KindDeploy builds, loads, and deploys the story at its branch's head.
	KindDeploy = "deploy"
	// KindChecks runs the project's checks against the story's namespace as
	// it is deployed, at the story branch's head.
	KindChecks = "checks"
	// KindTeardown tears the story's namespace down.
	KindTeardown = "teardown"
)

// OutcomeRefused is a job flai serve queued and then ran nothing for, as the
// kluster host action turned off while it waited. A job of the queue ends
// OutcomePassed, OutcomeFailed, OutcomeRefused, or OutcomeInterrupted.
const OutcomeRefused = "refused"

// The suffixes of a story's files in the requests folder: its request, the
// request once flai serve took it, flai serve's answer, and a request flai
// serve holds while an upgrade drains its jobs (ADR-0335 §4), each after the
// kind, and the story's job state.
const (
	RequestSuffix = ".request.json"
	TakenSuffix   = ".taken.json"
	AnswerSuffix  = ".answer.json"
	HeldSuffix    = ".held.json"
	JobSuffix     = ".job.json"
)

// ErrServeNotTaking is a kluster request no flai serve took in time.
var ErrServeNotTaking = errors.New("flai serve is not running for this project, and a story's agent cannot run a kluster job itself: the operator runs flai kluster deploy, flai checks run, or flai kluster teardown in a shell, or starts flai serve, and then you ask again")

// RequestsDir is where kluster requests, answers, and job states are kept for
// the project run from root.
func RequestsDir(root string) string { return filepath.Join(Dir(root), "requests") }

// Requests is a folder of kluster requests, answers, and job states: the main
// checkout's .flai-cache/kluster/requests, or a story's agent folder.
type Requests struct {
	// Dir is the folder.
	Dir string
	// Private writes folders 0700 and files 0600, as in a story's agent cache
	// folder (ADR-0319, ADR-0327); else 0755 and 0644.
	Private bool
}

// HostRequests is the main checkout's requests folder of the project run
// from root.
func HostRequests(root string) Requests { return Requests{Dir: RequestsDir(root)} }

// AgentRequestsDir is story's requests folder in its agent cache folder,
// .flai-cache/agents/S-nnnn/kluster-requests under root, beside its copy
// AgentCopyDir (ADR-0327 §1).
func AgentRequestsDir(root, story string) string {
	return filepath.Join(root, ".flai-cache", "agents", strings.ToUpper(story), "kluster-requests")
}

// AgentRequests is story's requests folder in its agent cache folder.
func AgentRequests(root, story string) Requests {
	return Requests{Dir: AgentRequestsDir(root, story), Private: true}
}

// RequestsFor is the folder a command asks story's kluster jobs through: the
// main checkout's where its .flai-cache/kluster is a folder, as on the host,
// else the story's agent folder, as in its container, which agent reports
// (ADR-0327 §1).
func RequestsFor(root, story string) (r Requests, agent bool) {
	if info, err := os.Stat(Dir(root)); err == nil && info.IsDir() {
		return HostRequests(root), false
	}
	return AgentRequests(root, story), true
}

// AgentRequestFolder is a story's requests folder in its agent cache folder.
type AgentRequestFolder struct {
	// Story is the story's ID, upper case.
	Story    string
	Requests Requests
}

// AgentRequestFolders lists the requests folders of the stories under root's
// .flai-cache/agents, sorted by story; a folder not named for a story, such
// as a role's, and one with no requests folder are passed over, and no
// .flai-cache/agents is none (ADR-0327 §2).
func AgentRequestFolders(root string) ([]AgentRequestFolder, error) {
	agents := filepath.Join(root, ".flai-cache", "agents")
	entries, err := os.ReadDir(agents)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list the stories' agent folders in %s for their kluster requests: %w; check that the project's .flai-cache is readable", agents, err)
	}
	var out []AgentRequestFolder
	for _, e := range entries {
		if !e.IsDir() || !storyID.MatchString(e.Name()) {
			continue
		}
		dir := filepath.Join(agents, e.Name(), "kluster-requests")
		info, err := os.Stat(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("look for %s's kluster requests at %s: %w; check that the project's .flai-cache is readable", strings.ToUpper(e.Name()), dir, err)
		}
		if info.IsDir() {
			out = append(out, AgentRequestFolder{Story: strings.ToUpper(e.Name()), Requests: Requests{Dir: dir, Private: true}})
		}
	}
	slices.SortStableFunc(out, func(a, b AgentRequestFolder) int {
		if c := strings.Compare(a.Story, b.Story); c != 0 {
			return c
		}
		return strings.Compare(a.Requests.Dir, b.Requests.Dir)
	})
	return out, nil
}

// dirMode is the mode r's folder is made with.
func (r Requests) dirMode() os.FileMode {
	if r.Private {
		return 0o700
	}
	return 0o755
}

// fileMode is the mode r's files are written with.
func (r Requests) fileMode() os.FileMode {
	if r.Private {
		return 0o600
	}
	return 0o644
}

// write writes data at path in r's folder in one step, making the folder
// first.
func (r Requests) write(path string, data []byte) error {
	if err := os.MkdirAll(r.Dir, r.dirMode()); err != nil {
		return err
	}
	return atomicfile.WriteFile(path, data, r.fileMode())
}

// RequestFile is story's file of kind with suffix, RequestSuffix,
// TakenSuffix, or AnswerSuffix, in the requests folder of the project run
// from root.
func RequestFile(root, story, kind, suffix string) string {
	return HostRequests(root).File(story, kind, suffix)
}

// File is story's file of kind with suffix, RequestSuffix, TakenSuffix, or
// AnswerSuffix, in r.
func (r Requests) File(story, kind, suffix string) string {
	return filepath.Join(r.Dir, story+"."+kind+suffix)
}

// JobFile is the file of story's job state in the requests folder of the
// project run from root.
func JobFile(root, story string) string { return HostRequests(root).JobFile(story) }

// JobFile is the file of story's job state in r.
func (r Requests) JobFile(story string) string { return filepath.Join(r.Dir, story+JobSuffix) }

// JobID is the id of a job of kind for story queued at queued, such as
// S-0660-deploy-20261113T073353Z.
func JobID(story, kind string, queued time.Time) string {
	return story + "-" + kind + "-" + queued.UTC().Format("20060102T150405Z")
}

// Request is a story's agent asking flai serve for a kluster job.
type Request struct {
	// Story is the story's ID, zero padded and upper case.
	Story string `json:"story"`
	// Kind is KindDeploy, KindChecks, or KindTeardown.
	Kind string `json:"kind"`
	// By is the agent that asks, FLAI_AGENT of the session.
	By string `json:"by"`
	// At is when it was asked; Ask stamps it when zero.
	At time.Time `json:"at"`
	// Again is a request flai serve wrote itself, asking again for By's job
	// that its restart interrupted (ADR-0335 §3); an older flai ignores it.
	Again bool `json:"again,omitempty"`
}

// Answer is flai serve's answer to a kluster request.
type Answer struct {
	// Job is the job's id; "" when none is queued or found for the request.
	Job string `json:"job,omitempty"`
	// JobKind is the kind of the job Job names, KindDeploy, KindChecks, or
	// KindTeardown, which differs from Kind when a job of the story that
	// waits or runs answers a request of another kind, such as a deploy,
	// whose checks run as its tail, answering a checks request; "" when no
	// job answers, as for a record, a refusal, or a held request.
	JobKind string `json:"job_kind,omitempty"`
	Kind    string `json:"kind"`
	Story   string `json:"story"`
	// Ahead is how many jobs of the queue wait or run before it.
	Ahead int `json:"ahead"`
	// Started is whether this request queued the job; false when a job of the
	// story was waiting or running already and its id is answered.
	Started bool `json:"started"`
	// Recorded is an answer from the namespace's record for a story in review
	// whose deploy passed at its head, its checks too while they are on:
	// Commit and Outcome are the record's deploy's, or its checks run's for a
	// KindChecks request, and nothing is queued.
	Recorded bool   `json:"recorded,omitempty"`
	Commit   string `json:"commit,omitempty"`
	Outcome  string `json:"outcome,omitempty"`
	// Log is where the request's output is, or the record's logs: the
	// checks runs' log folder for a KindChecks request answered with a job,
	// even a deploy whose checks run as its tail, and its checks run's log
	// for one answered from the record.
	Log string `json:"log,omitempty"`
	// Reason is why flai serve queued nothing for the request, saying what to
	// do; "" when it queued a job, found one, or answered from the record.
	// For a held request it says until when it is held.
	Reason string `json:"reason,omitempty"`
	// Held is a request flai serve keeps, queuing nothing, until it has
	// restarted on the newer flai release an upgrade waits for its jobs and
	// assistant turns to end to install, and then queues (ADR-0335 §4); an older flai ignores
	// it.
	Held bool `json:"held,omitempty"`
	// Actions are the operator's steps a refusal's Reason names, such as
	// turning a host action on or deploying the story first, as the
	// dashboard draws them (ADR-0402 § 2); none for most answers, and an
	// older flai ignores them.
	Actions []actions.Action `json:"actions,omitempty"`
}

// Refused reports whether flai serve queued nothing for the request and
// keeps nothing of it: a held request is not refused.
func (a Answer) Refused() bool { return a.Reason != "" && !a.Held }

// Found reports whether the answer names a job of the story that was waiting
// or running already, which the request did not queue.
func (a Answer) Found() bool { return a.Job != "" && !a.Started }

// AskedJob is the state of a story's kluster job in flai serve's queue,
// S-nnnn.job.json: the last one asked for the story, by its agent or by the
// review pass. It is not Job, the job that holds the project's kluster lock
// while it runs.
type AskedJob struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Story string `json:"story"`
	// By is who asked: the story's agent, or flai serve for the review pass.
	By string `json:"by"`
	// Namespace is the story's namespace the job runs against.
	Namespace string    `json:"namespace,omitempty"`
	QueuedAt  time.Time `json:"queued_at"`
	// StartedAt is when it started, once the jobs ahead of it ended.
	StartedAt time.Time `json:"started_at,omitzero"`
	// EndedAt and the rest are set once the job ended: Commit is the head it
	// built or the record's; Outcome is OutcomePassed, OutcomeFailed,
	// OutcomeRefused, or OutcomeInterrupted; FailedStep, ExitCode, and Error
	// say why one failed, ExitCode -1 when its program gave none; Steps are
	// each step's name, outcome, exit code, and log.
	EndedAt    time.Time `json:"ended_at,omitzero"`
	Commit     string    `json:"commit,omitempty"`
	Outcome    string    `json:"outcome,omitempty"`
	FailedStep string    `json:"failed_step,omitempty"`
	ExitCode   *int      `json:"exit_code,omitempty"`
	Error      string    `json:"error,omitempty"`
	Steps      []Step    `json:"steps,omitempty"`
	// Log is where the job's output is: the log of the step it failed at, or
	// the folder of its steps' logs; for a KindChecks job, its run's log.
	Log string `json:"log,omitempty"`
	// Checks is the checks run against the namespace that the job ran: a
	// KindChecks job's, or a deploy's once it passed while the checks host
	// action is on; nil when none ran. A KindChecks job that failed names
	// the check it failed at as its FailedStep, with that check's ExitCode.
	Checks *ChecksResult `json:"checks,omitempty"`
	// Again is a job queued by a request flai serve wrote itself after its
	// restart interrupted the last, which is not asked again when it is
	// interrupted too (ADR-0335 §3); an older flai ignores it.
	Again bool `json:"again,omitempty"`
	// Actions are the operator's steps the Error of a job that ended refused
	// names, such as starting the cluster or deploying the story first, as
	// the dashboard draws them (ADR-0402 § 2); none for most jobs, and an
	// older flai ignores them.
	Actions []actions.Action `json:"actions,omitempty"`
}

// ChecksResult is a checks run against a story's namespace, as its job's
// state keeps it.
type ChecksResult struct {
	// Outcome is OutcomePassed, OutcomeFailed, timed-out, or cancelled.
	Outcome string `json:"outcome"`
	// Commit is the head the namespace was deployed at, the one checked.
	Commit string `json:"commit,omitempty"`
	// Log is the run's log, every check's output in order.
	Log string `json:"log,omitempty"`
	// Checks are the checks that ran, in order: a run stops at the first
	// that does not pass.
	Checks []Check `json:"checks,omitempty"`
}

// Check is one check of a checks run against a story's namespace.
type Check struct {
	Name string `json:"name"`
	// Outcome is OutcomePassed, or how the run ended at this check: failed,
	// timed-out, or cancelled.
	Outcome string `json:"outcome"`
	// ExitCode is the check's exit code, -1 when its program gave none; nil
	// when it never started.
	ExitCode *int `json:"exit_code,omitempty"`
	// Log is the file its output is in, the run's log.
	Log string `json:"log,omitempty"`
}

// Waiting reports whether the job is queued and has not started.
func (j AskedJob) Waiting() bool { return j.StartedAt.IsZero() && j.EndedAt.IsZero() }

// Running reports whether the job started and has not ended.
func (j AskedJob) Running() bool { return !j.StartedAt.IsZero() && j.EndedAt.IsZero() }

// Ended reports whether the job ended, whatever its outcome.
func (j AskedJob) Ended() bool { return !j.EndedAt.IsZero() }

// Wait is how long Ask waits for flai serve.
type Wait struct {
	// Take is how long flai serve has to take the request: 10s.
	Take time.Duration
	// Answer is how long it has to answer once it took it: 10s.
	Answer time.Duration
	// Poll is how often the files are looked at: 250ms.
	Poll time.Duration
}

func (w Wait) orDefaults() Wait {
	if w.Take <= 0 {
		w.Take = 10 * time.Second
	}
	if w.Answer <= 0 {
		w.Answer = 10 * time.Second
	}
	if w.Poll <= 0 {
		w.Poll = 250 * time.Millisecond
	}
	return w
}

// checkRequest refuses a request whose story is not a story's ID or whose
// kind flai serve does not run, and gives its story upper case.
func checkRequest(req Request) (Request, error) {
	if !storyID.MatchString(req.Story) {
		return req, fmt.Errorf("%q is not a story's ID, so no kluster job is asked for it; give one such as S-0578", req.Story)
	}
	req.Story = strings.ToUpper(req.Story)
	switch req.Kind {
	case KindDeploy, KindChecks, KindTeardown:
		return req, nil
	}
	return req, fmt.Errorf("%q is not a kind of kluster job flai serve runs for %s; ask for %s, %s, or %s", req.Kind, req.Story, KindDeploy, KindChecks, KindTeardown)
}

// Ask asks flai serve for req's kluster job and waits for its answer: the
// job's id and the jobs ahead of it, the record's outcome, or a refusal. A
// request flai serve does not take within w.Take is withdrawn and the error
// wraps ErrServeNotTaking; one it took but did not answer within w.Answer is
// an error saying where to look.
func Ask(ctx context.Context, root string, req Request, w Wait) (Answer, error) {
	return HostRequests(root).Ask(ctx, req, w)
}

// Ask asks flai serve for req's kluster job through r and waits for its
// answer there, as the root-based Ask does.
func (r Requests) Ask(ctx context.Context, req Request, w Wait) (Answer, error) {
	req, err := checkRequest(req)
	if err != nil {
		return Answer{}, err
	}
	w = w.orDefaults()
	if req.At.IsZero() {
		req.At = time.Now().UTC()
	}
	what := req.Story + "'s " + req.Kind
	request, taken, answer := r.File(req.Story, req.Kind, RequestSuffix), r.File(req.Story, req.Kind, TakenSuffix), r.File(req.Story, req.Kind, AnswerSuffix)
	for _, stale := range []string{answer, taken} {
		if err := os.Remove(stale); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return Answer{}, fmt.Errorf("remove the stale %s before asking flai serve for %s: %w; check that the project's .flai-cache is writable", stale, what, err)
		}
	}
	data, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		return Answer{}, fmt.Errorf("write the request for %s: %w", what, err)
	}
	if err := r.write(request, append(data, '\n')); err != nil {
		return Answer{}, fmt.Errorf("write the request for %s at %s: %w; check that the project's .flai-cache is writable", what, request, err)
	}
	asked := time.Now()
	var tookAt time.Time
	tick := time.NewTicker(w.Poll)
	defer tick.Stop()
	for {
		if a, ok, err := readAnswer(answer, what); err != nil || ok {
			_ = os.Remove(answer)
			_ = os.Remove(taken)
			return a, err
		}
		switch {
		case tookAt.IsZero() && !exists(request):
			tookAt = time.Now()
		case tookAt.IsZero() && time.Since(asked) >= w.Take:
			if err := os.Remove(request); err == nil {
				return Answer{}, fmt.Errorf("flai serve did not take the request for %s within %s, so nothing is queued: %w", what, w.Take, ErrServeNotTaking)
			}
			tookAt = time.Now() // taken as the wait ran out
		case !tookAt.IsZero() && time.Since(tookAt) >= w.Answer:
			return Answer{}, fmt.Errorf("flai serve took the request for %s but did not answer within %s; its log says why, and a job it queued ends with a kluster event", what, w.Answer)
		}
		select {
		case <-ctx.Done():
			if tookAt.IsZero() && os.Remove(request) == nil {
				return Answer{}, fmt.Errorf("stopped waiting for flai serve to take the request for %s, and withdrew it: %w", what, ctx.Err())
			}
			return Answer{}, fmt.Errorf("stopped waiting for flai serve's answer to the request for %s, which it took: %w; a job it queued ends with a kluster event", what, ctx.Err())
		case <-tick.C:
		}
	}
}

// exists reports whether path names a file or folder that can be seen.
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// readAnswer is the answer at path to the request for what, and false with
// no error while there is none.
func readAnswer(path, what string) (Answer, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Answer{}, false, nil
	}
	if err != nil {
		return Answer{}, false, fmt.Errorf("read flai serve's answer to the request for %s at %s: %w; check that the project's .flai-cache is readable", what, path, err)
	}
	var a Answer
	if err := json.Unmarshal(data, &a); err != nil {
		return Answer{}, false, fmt.Errorf("read flai serve's answer to the request for %s at %s: %w; ask again, and a job waiting or running is answered, not queued twice", what, path, err)
	}
	return a, true, nil
}

// WriteAnswer writes a in the requests folder of the project run from root,
// where the asker waits for it.
func WriteAnswer(root string, a Answer) error { return HostRequests(root).WriteAnswer(a) }

// WriteAnswer writes a in r, where the asker waits for it.
func (r Requests) WriteAnswer(a Answer) error {
	path := r.File(a.Story, a.Kind, AnswerSuffix)
	data, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return fmt.Errorf("answer the request for %s's %s: %w", a.Story, a.Kind, err)
	}
	if err := r.write(path, append(data, '\n')); err != nil {
		return fmt.Errorf("answer the request for %s's %s at %s: %w; check that the project's .flai-cache is writable", a.Story, a.Kind, path, err)
	}
	return nil
}

// Pending lists the requests waiting in the requests folder of the project
// run from root for flai serve to take them, oldest first; none when there is
// no folder. A request that does not read is passed over: Take reports it.
func Pending(root string) ([]Request, error) { return HostRequests(root).Pending() }

// Pending lists the requests waiting in r for flai serve to take them, as the
// root-based Pending does.
func (r Requests) Pending() ([]Request, error) {
	entries, err := os.ReadDir(r.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list the kluster requests in %s: %w; check that the project's .flai-cache is readable", r.Dir, err)
	}
	var out []Request
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), RequestSuffix) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(r.Dir, e.Name()))
		var req Request
		if err != nil || json.Unmarshal(data, &req) != nil {
			if story, kind, ok := strings.Cut(strings.TrimSuffix(e.Name(), RequestSuffix), "."); ok {
				out = append(out, Request{Story: story, Kind: kind})
			}
			continue
		}
		out = append(out, req)
	}
	slices.SortStableFunc(out, func(a, b Request) int {
		if c := a.At.Compare(b.At); c != 0 {
			return c
		}
		return strings.Compare(a.Story+"."+a.Kind, b.Story+"."+b.Kind)
	})
	return out, nil
}

// Take takes story's request of kind for flai serve by renaming it to its
// taken file, so that the asker knows it was taken, and reads it. A request
// withdrawn first is false with no error.
func Take(root, story, kind string) (Request, bool, error) {
	return HostRequests(root).Take(story, kind)
}

// Take takes story's request of kind in r for flai serve, as the root-based
// Take does.
func (r Requests) Take(story, kind string) (Request, bool, error) {
	taken := r.File(story, kind, TakenSuffix)
	if err := os.Rename(r.File(story, kind, RequestSuffix), taken); errors.Is(err, fs.ErrNotExist) {
		return Request{}, false, nil
	} else if err != nil {
		return Request{}, false, fmt.Errorf("take the request for %s's %s: %w; check that the project's .flai-cache is writable", story, kind, err)
	}
	data, err := os.ReadFile(taken)
	if err != nil {
		return Request{}, false, fmt.Errorf("read the request for %s's %s at %s: %w; check that the project's .flai-cache is readable", story, kind, taken, err)
	}
	var req Request
	if err := json.Unmarshal(data, &req); err != nil {
		return Request{}, false, fmt.Errorf("read the request for %s's %s at %s: %w; answer it refused, and its agent asks again", story, kind, taken, err)
	}
	return req, true, nil
}

// WriteNew writes req as its story's request of its kind in r, whole or not
// at all, and never over a request there: an error wrapping fs.ErrExist says
// one was. flai serve writes one so to ask again for a job its restart
// interrupted (ADR-0335 §3).
func (r Requests) WriteNew(req Request) error {
	req, err := checkRequest(req)
	if err != nil {
		return err
	}
	what := req.Story + "'s " + req.Kind
	data, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		return fmt.Errorf("write the request for %s: %w", what, err)
	}
	if err := os.MkdirAll(r.Dir, r.dirMode()); err != nil {
		return fmt.Errorf("write the request for %s in %s: %w; check that the project's .flai-cache is writable", what, r.Dir, err)
	}
	tmp, err := os.CreateTemp(r.Dir, "."+req.Story+"."+req.Kind+".new-*")
	if err != nil {
		return fmt.Errorf("write the request for %s in %s: %w; check that the project's .flai-cache is writable", what, r.Dir, err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.Write(append(data, '\n'))
	if err == nil {
		err = tmp.Chmod(r.fileMode())
	}
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("write the request for %s at %s: %w; check that the project's .flai-cache is writable", what, tmp.Name(), err)
	}
	// a link, unlike a rename, never writes over a request the agent wrote
	path := r.File(req.Story, req.Kind, RequestSuffix)
	if err := os.Link(tmp.Name(), path); err != nil {
		return fmt.Errorf("write the request for %s at %s: %w", what, path, err)
	}
	return nil
}

// Hold keeps req as its story's held request of its kind in r, in one step,
// for flai serve to put back once no upgrade waits for its jobs and
// assistant turns to end (ADR-0335 §4).
func (r Requests) Hold(req Request) error {
	what := req.Story + "'s " + req.Kind
	data, err := json.MarshalIndent(req, "", "  ")
	if err != nil {
		return fmt.Errorf("hold the request for %s: %w", what, err)
	}
	path := r.File(req.Story, req.Kind, HeldSuffix)
	if err := r.write(path, append(data, '\n')); err != nil {
		return fmt.Errorf("hold the request for %s at %s: %w; check that the project's .flai-cache is writable", what, path, err)
	}
	return nil
}

// Held lists the requests r holds, by their files' story and kind alone,
// sorted; none when there is no folder.
func (r Requests) Held() ([]Request, error) {
	entries, err := os.ReadDir(r.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list the held kluster requests in %s: %w; check that the project's .flai-cache is readable", r.Dir, err)
	}
	var out []Request
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), HeldSuffix) {
			continue
		}
		if story, kind, ok := strings.Cut(strings.TrimSuffix(e.Name(), HeldSuffix), "."); ok {
			out = append(out, Request{Story: story, Kind: kind})
		}
	}
	return out, nil
}

// PutBack renames story's held request of kind in r back to its request, for
// flai serve to take, and reports true; unless a request of the story and
// kind waits already, which is newer and wins: the held one is removed, and
// it reports false.
func (r Requests) PutBack(story, kind string) (bool, error) {
	held, request := r.File(story, kind, HeldSuffix), r.File(story, kind, RequestSuffix)
	// a link never writes over a request the story's agent wrote meanwhile
	err := os.Link(held, request)
	if err != nil && !errors.Is(err, fs.ErrExist) {
		if _, serr := os.Stat(request); errors.Is(serr, fs.ErrNotExist) {
			err = os.Rename(held, request)
		}
	}
	newer := errors.Is(err, fs.ErrExist)
	if err != nil && !newer {
		return false, fmt.Errorf("put the held request for %s's %s back at %s: %w; check that the project's .flai-cache is writable", story, kind, request, err)
	}
	if err := os.Remove(held); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return !newer, fmt.Errorf("remove the held request for %s's %s at %s: %w; check that the project's .flai-cache is writable", story, kind, held, err)
	}
	return !newer, nil
}

// Waits reports whether a request of story, of any kind, waits in r for
// flai serve to take it, or a request it holds (HeldSuffix) waits for its
// restart; a folder that does not read holds none.
func (r Requests) Waits(story string) bool {
	entries, _ := os.ReadDir(r.Dir)
	prefix := strings.ToUpper(story) + "."
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() && strings.HasPrefix(name, prefix) && (strings.HasSuffix(name, RequestSuffix) || strings.HasSuffix(name, HeldSuffix)) {
			return true
		}
	}
	return false
}

// ReadAskedJob is story's job state in the project run from root and true,
// or false with no error when it has had none.
func ReadAskedJob(root, story string) (AskedJob, bool, error) {
	return HostRequests(root).ReadAskedJob(story)
}

// ReadAskedJob is story's job state in r and true, or false with no error
// when it has had none.
func (r Requests) ReadAskedJob(story string) (AskedJob, bool, error) {
	path := r.JobFile(story)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return AskedJob{}, false, nil
	}
	if err != nil {
		return AskedJob{}, false, fmt.Errorf("read %s's kluster job at %s: %w; check that the project's .flai-cache is readable", story, path, err)
	}
	var j AskedJob
	if err := json.Unmarshal(data, &j); err != nil {
		return AskedJob{}, false, fmt.Errorf("read %s's kluster job at %s: %w; delete it and ask for the job again", story, path, err)
	}
	return j, true, nil
}

// WriteAskedJob writes j's state in the requests folder of the project run
// from root, in one step.
func WriteAskedJob(root string, j AskedJob) error { return HostRequests(root).WriteAskedJob(j) }

// WriteAskedJob writes j's state in r, in one step.
func (r Requests) WriteAskedJob(j AskedJob) error {
	path := r.JobFile(j.Story)
	data, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return fmt.Errorf("write the state of kluster job %s: %w", j.ID, err)
	}
	if err := r.write(path, append(data, '\n')); err != nil {
		return fmt.Errorf("write the state of kluster job %s at %s: %w; check that the project's .flai-cache is writable", j.ID, path, err)
	}
	return nil
}

// Await waits at most d for story's job id to end, looking at its state
// every poll (250ms when not above 0), and answers its state and whether it
// ended. d of 0 or less answers the state at once. A story with no job, or
// whose job is another by now, is an error, as is a ctx that ends first.
func Await(ctx context.Context, root, story, id string, d, poll time.Duration) (AskedJob, bool, error) {
	return HostRequests(root).Await(ctx, story, id, d, poll)
}

// Await waits at most d for story's job id in r to end, as the root-based
// Await does.
func (r Requests) Await(ctx context.Context, story, id string, d, poll time.Duration) (AskedJob, bool, error) {
	if poll <= 0 {
		poll = 250 * time.Millisecond
	}
	deadline := time.Now().Add(d)
	for {
		j, ok, err := r.ReadAskedJob(story)
		switch {
		case err != nil:
			return AskedJob{}, false, err
		case !ok:
			return AskedJob{}, false, fmt.Errorf("%s has no kluster job, so job %s is not waiting or running; ask for it again", story, id)
		case j.ID != id:
			return j, false, fmt.Errorf("%s's kluster job is %s now, not %s: a later request took its place or followed it; await %s, or read the namespace's record with flai kluster deployments", story, j.ID, id, j.ID)
		case j.Ended() || !time.Now().Before(deadline):
			return j, j.Ended(), nil
		}
		wait := min(poll, time.Until(deadline))
		select {
		case <-ctx.Done():
			return j, false, fmt.Errorf("stopped waiting for %s's kluster job %s, which is still %s: %w; a kluster event says when it ends", story, id, j.state(), ctx.Err())
		case <-time.After(wait):
		}
	}
}

// state says in a word whether j waits, runs, or ended.
func (j AskedJob) state() string {
	switch {
	case j.Ended():
		return "ended"
	case j.Running():
		return "running"
	}
	return "queued"
}

// HasAskedJob reports whether story's kept job state is the job id, one its
// agent asked for, which Await can wait on; a review deploy flai serve queued
// itself keeps none.
func HasAskedJob(root, story, id string) bool { return HostRequests(root).HasAskedJob(story, id) }

// HasAskedJob reports whether story's job state kept in r is the job id.
func (r Requests) HasAskedJob(story, id string) bool {
	j, ok, err := r.ReadAskedJob(story)
	return err == nil && ok && j.ID == id
}
