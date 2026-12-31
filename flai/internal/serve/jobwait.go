package serve

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/sendback"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A job that waits on another job past a limit, reported (S-0923). A state
// job's cluster step waits for flai serve's kluster pass to record a deploy
// or a checks run, and its record says what it waits on and since when
// (closeout.JobWait). Once a running job of the verify pass has waited past
// jobWaitLimit, the pass opens a thread on the job's story, for the operator
// alone, naming what the job waits on and what the operator can do, with
// the write whose run it waits on as a button (ADR-0402), rather than let it
// wait without a word; it resolves the thread once the job no longer waits
// on that, or ended.

const (
	// jobWaitLimit is how long a job waits on another before it is reported.
	jobWaitLimit = 15 * time.Minute
	// jobWaitEvery is how often the verify pass looks at its jobs' waits.
	jobWaitEvery = time.Minute
	// jobWaitAuthor opens and resolves the threads of the jobs' waits.
	jobWaitAuthor = "flai serve"
)

// jobWaits is what the verify pass's look at its jobs' waits keeps between
// looks; only the loop of the looks reads and writes it.
type jobWaits struct {
	every time.Duration
	at    time.Time
	// listed is whether a look read the project's threads since flai serve
	// started, which finds those an earlier flai serve left open; open is
	// how many threads of waits the last look left open. A look with no
	// job past the limit reads the threads only while one is open.
	listed bool
	open   int
}

// watchWaits opens, at now, a thread on the story of each running job of the
// pass that has waited on another job past jobWaitLimit, unless one on that
// job's wait was opened already, and resolves each open thread of a wait the
// job no longer waits on, or of a job that ended or no longer runs.
func (p *verifyPass) watchWaits(now time.Time) {
	jobs := p.runningJobs()
	over := 0
	for _, j := range jobs {
		if j.WaitsOn != nil && now.Sub(j.WaitsOn.Since) >= jobWaitLimit {
			over++
		}
	}
	if p.waits.listed && p.waits.open == 0 && over == 0 {
		return
	}
	repo, err := workitem.Open(p.e.Root)
	if err != nil {
		p.o.Logger.Warn("job waits not reported", "component", "serve", "root", p.e.Root, "err", err.Error())
		return
	}
	all, err := threads.List(repo)
	if err != nil {
		p.o.Logger.Warn("job waits not reported", "component", "serve", "root", p.e.Root, "err", err.Error())
		return
	}
	p.waits.listed = true
	open, reported := 0, map[string]bool{}
	for _, th := range all {
		story, id, ok := sendback.JobWaitOf(th.Title)
		if !ok || th.Opener() != jobWaitAuthor {
			continue
		}
		j, running := jobs[id]
		if running && j.WaitsOn != nil && onWait(th, *j.WaitsOn) {
			reported[id] = true
			if th.Open() {
				open++
			}
			continue
		}
		if !th.Open() {
			continue
		}
		why := p.waitEnded(repo, story, id, j, running)
		if _, err := threads.Resolve(repo, th.ID, jobWaitAuthor, why, now); err != nil {
			p.o.Logger.Warn("job wait report not resolved", "component", "serve", "root", p.e.Root, "story", story, "job_id", id, "thread", th.ID, "err", err.Error())
			open++
			continue
		}
		p.o.Logger.Info("job wait report resolved", "component", "serve", "root", p.e.Root, "story", story, "job_id", id, "thread", th.ID)
	}
	for id, j := range jobs {
		if j.WaitsOn == nil || now.Sub(j.WaitsOn.Since) < jobWaitLimit || reported[id] {
			continue
		}
		th, err := threads.NewByFlai(repo, threads.NewOptions{Title: sendback.JobWaitTitle(j.Story, waitingJobName(j.Kind), j.ID), On: j.Story,
			Author: jobWaitAuthor, Text: p.waitText(j, now), Now: now, OperatorOnly: true, Actions: waitActions(*j.WaitsOn)})
		if err != nil {
			p.o.Logger.Warn("job wait not reported", "component", "serve", "root", p.e.Root, "story", j.Story, "job_id", j.ID, "err", err.Error())
			continue
		}
		open++
		p.o.Logger.Info("job wait reported", "component", "serve", "root", p.e.Root, "story", j.Story, "job_id", j.ID, "thread", th.ID)
	}
	p.waits.open = open
}

// runningJobs is the record of each job the pass runs, by its id: a story's
// state job or its close-out or resolve job, whichever is the one the pass
// tracks; a record that cannot be read is left out.
func (p *verifyPass) runningJobs() map[string]closeout.Job {
	p.mu.Lock()
	ids := make(map[string]string, len(p.running))
	for story, id := range p.running {
		ids[story] = id
	}
	p.mu.Unlock()
	// the served root is the main checkout, whose .flai-cache is the
	// project's cache, as dir says
	cache := filepath.Join(p.e.Root, ".flai-cache")
	jobs := map[string]closeout.Job{}
	for story, id := range ids {
		for _, read := range []func(string, string) (closeout.Job, bool, error){closeout.ReadStateJob, closeout.ReadJob} {
			j, ok, err := read(cache, story)
			if err != nil {
				p.o.Logger.Warn("job's record not read for its wait", "component", "serve", "root", p.e.Root, "story", story, "job_id", id, "err", err.Error())
				continue
			}
			if ok && j.ID == id && j.Running() {
				jobs[id] = j
				break
			}
		}
	}
	return jobs
}

// onWait reports whether th, a thread of a job's wait, was opened on the
// wait w: its opening entry names it, the upgrade that holds it aside.
func onWait(th *threads.Thread, w closeout.JobWait) bool {
	entries := th.Entries()
	w.Held = ""
	return len(entries) > 0 && strings.Contains(entries[0].Text, w.Describe())
}

// waitEnded says how the wait of story's job id ended: the job, j while it
// runs, waits on nothing now or on something else, ended as its record
// says, or no longer runs.
func (p *verifyPass) waitEnded(repo *workitem.Repo, story, id string, j closeout.Job, running bool) string {
	switch {
	case running && j.WaitsOn == nil:
		return fmt.Sprintf("the wait ended: %s's %s %s waits on no other job now.", story, waitingJobName(j.Kind), id)
	case running:
		return fmt.Sprintf("the wait ended: %s's %s %s waits on %s now.", story, waitingJobName(j.Kind), id, j.WaitsOn.Describe())
	}
	for _, read := range []func(string, string) (closeout.Job, bool, error){closeout.ReadStateJob, closeout.ReadJob} {
		ended, ok, err := read(repo.CacheDir(), story)
		if err != nil || !ok || ended.ID != id || ended.Running() {
			continue
		}
		how := ended.Verdict
		if ended.Outcome != "" {
			how += ", " + ended.Outcome
		}
		return fmt.Sprintf("the wait ended: %s's %s %s ended at %s, %s.", story, waitingJobName(ended.Kind), id, ended.Ended.UTC().Format("15:04:05Z"), how)
	}
	return fmt.Sprintf("the wait ended: %s's job %s no longer runs.", story, id)
}

// waitText is what the thread of job j's wait says at now: the job, what it
// waits on and for how long, why it may not end, and what the operator can
// do, naming the button waitActions gives, where the dashboard shows the
// kluster pass's record, and no command to type: the thread is the
// operator's alone (ADR-0402 § 3).
func (p *verifyPass) waitText(j closeout.Job, now time.Time) string {
	w := *j.WaitsOn
	job := fmt.Sprintf("%s's %s %s", j.Story, waitingJobName(j.Kind), j.ID)
	if j.State != "" {
		job += ", run for the state " + j.State + ","
	}
	why := "flai serve's kluster pass has recorded no such deploy or checks run yet."
	if w.Held != "" {
		why = "the kluster pass holds its jobs while flai serve waits to upgrade to flai " + w.Held + "."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s has waited %s on another job: %s. flai serve reports a job that waits past %s.\n\n",
		job, timeoutText(now.Sub(w.Since).Truncate(time.Minute)), w.Describe(), timeoutText(jobWaitLimit))
	fmt.Fprintf(&b, "It may not end soon: %s\n\nWhat you can do:\n\n", why)
	fmt.Fprintf(&b, "- Ops › Deployments shows what the kluster pass deployed of %s and at which commit, and the Checks section of %s's review page its last checks run.\n", w.Story, w.Story)
	if a := waitActions(w); len(a) > 0 {
		fmt.Fprintf(&b, "- **%s** deploys it at its head now, unless another kluster job holds the cluster, and the job takes the deploy's record once it passes.\n", a[0].Label)
	}
	if j.Kind == closeout.KindState {
		fmt.Fprintf(&b, "- A new commit on %s ends the job, and a state job starts at the new head.\n", storygit.Branch(j.Story))
		fmt.Fprintf(&b, "- Sending %s back out of %s, with a reason, from its card on the board ends the job.\n", j.Story, j.State)
	}
	fmt.Fprintf(&b, "- Otherwise the job ends at flai serve's limit of %s, its step failed.\n\n", timeoutText(p.limit))
	b.WriteString("flai serve resolves this thread once the job no longer waits on it.")
	return b.String()
}

// waitActions is the operator's step on the thread of the wait w: the write
// whose run it waits on, the deploy of its story at its head for a deploy,
// followed by ADR-0357's deploy indicator, whose record the job takes once
// it passes. A wait on the checks carries none: checks.run runs the checks
// in the story's worktree, and records no checks run against its namespace,
// which is what the job waits on. A wait an upgrade holds carries none
// either: the kluster pass holds every job until the upgrade, and a deploy
// the button started beside it would run through the drain. Reads, such as
// kluster.deployments, are no action (ADR-0402 § 1), and sending the story
// back needs the operator's reason, so neither is one.
func waitActions(w closeout.JobWait) []actions.Action {
	if w.Held != "" || w.Kind != closeout.WaitKlusterDeploy {
		return nil
	}
	return []actions.Action{actions.Deploy(w.Story)}
}

// waitingJobName is what a job of kind is called on its wait's thread.
func waitingJobName(kind string) string {
	if kind == closeout.KindState {
		return "state job"
	}
	return jobName(kind) + " job"
}
