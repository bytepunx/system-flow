package serve

import (
	"context"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/checksstate"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
)

const (
	// KlusterChanged is the notification flai serve sends a dashboard when
	// a project's kluster job starts, starts a step, or ends, with the
	// project, the job's kind, its story (empty for a promotion), its
	// namespace, and the step: started, the step's name, or ended, which
	// carries the namespace record's outcome while a record remains.
	KlusterChanged = "kluster"
	// ChecksChanged is the notification flai serve sends a dashboard when a
	// story's checks run starts, starts a check, or ends, with the project,
	// the story, and the step: started, the check's name, or ended, which
	// carries the run's outcome unless its process died with its state
	// still running.
	ChecksChanged = "checks"
	// jobStarted is the step of the notification of a job's start.
	jobStarted = "started"
	// jobEnded is the step of the notification of a job's end.
	jobEnded = "ended"
	// jobWatchEvery is how often the job watch looks.
	jobWatchEvery = time.Second
)

// jobWatch looks every second at one served project's kluster job and its
// stories' checks runs, compares what runs with what ran at its last look,
// and tells the dashboard of each start, each step, and each end, wherever
// the job started: in flai serve, from the dashboard, or in a shell
// (ADR-0357 §2).
type jobWatch struct {
	e     Entry
	wg    *sync.WaitGroup
	every time.Duration
	// notify tells the dashboard, as the project's client's Notify; nil
	// tells nothing, and the watch does not look.
	notify func(method string, params any) bool

	// last is the watch's last look, nil before its first; files is each
	// story's checks state as last read, so that a state is read again only
	// once its file changed. Only the watch's own loop reads and writes them.
	last  *jobLook
	files map[string]checksFile
}

// checksFile is a story's checks state as the watch last read it, with the
// modification time and size of its file then.
type checksFile struct {
	mod  time.Time
	size int64
	run  checksstate.Run
}

// jobLook is what one look saw run in a project.
type jobLook struct {
	// kluster is the kluster job running, nil when none runs.
	kluster *klusterLook
	// ended is the outcome of the job the previous look saw run, once it no
	// longer runs: the outcome its namespace's record keeps, empty when no
	// record of it remains.
	ended string
	// checks is each story's checks run by its story's ID.
	checks map[string]checksLook
}

// klusterLook is a kluster job that runs, and the step its record says
// runs, empty before its first.
type klusterLook struct {
	job  kluster.Job
	step string
}

// checksLook is a story's checks run as its state tells it.
type checksLook struct {
	live    bool
	started string
	current string
	// outcome is the run's outcome once its state no longer says running.
	outcome string
}

// jobNote is one notification to the dashboard.
type jobNote struct {
	method string
	params map[string]string
}

func newJobWatch(e Entry, wg *sync.WaitGroup) *jobWatch {
	return &jobWatch{e: e, wg: wg, every: jobWatchEvery, files: map[string]checksFile{}}
}

// start looks now and then every second in the background until ctx ends,
// once notify is set; with no dashboard to tell it does not look.
func (w *jobWatch) start(ctx context.Context) {
	if w.notify == nil {
		return
	}
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		for {
			w.look()
			select {
			case <-ctx.Done():
				return
			case <-time.After(w.every):
			}
		}
	}()
}

// look reads what runs, tells the dashboard what changed since the last
// look, and keeps what it read for the next. The first look tells nothing.
func (w *jobWatch) look() {
	if w.notify == nil {
		return
	}
	next := w.read(w.last)
	if w.last != nil {
		for _, n := range jobChanges(w.e.Key, *w.last, next) {
			w.notify(n.method, n.params)
		}
	}
	w.last = &next
}

// read reads the project's kluster job, the record of its namespace, and
// the checks states, and the record of the job prev saw run once it no
// longer runs.
func (w *jobWatch) read(prev *jobLook) jobLook {
	root := w.e.Root
	var l jobLook
	if j, ok := kluster.Running(root); ok {
		// a record that cannot be read tells no step; the dashboard reads
		// it, and says what is wrong with it
		rec, had, _ := kluster.ReadRecord(root, j.Namespace)
		l.kluster = &klusterLook{job: j, step: runningStep(j, rec, had)}
	}
	if prev != nil && prev.kluster != nil && !sameJob(prev.kluster.job, l.kluster) {
		rec, had, _ := kluster.ReadRecord(root, prev.kluster.job.Namespace)
		l.ended = endedOutcome(prev.kluster.job, rec, had)
	}
	l.checks = w.readChecks()
	return l
}

// readChecks reads each story's checks state, a file whose modification
// time or size changed since the last read, or that is new; a file left
// alone is not read again, and only whether its run is live is asked again.
// A state that cannot be read keeps what was last read of it, and is read
// again at the next look.
func (w *jobWatch) readChecks() map[string]checksLook {
	looks := map[string]checksLook{}
	entries, err := os.ReadDir(checksstate.Dir(w.e.Root))
	if err != nil {
		// no checks run has run in the project yet
		clear(w.files)
		return looks
	}
	seen := map[string]bool{}
	for _, d := range entries {
		story, ok := strings.CutSuffix(d.Name(), ".json")
		if !ok || d.IsDir() {
			continue
		}
		info, err := d.Info()
		if err != nil {
			continue
		}
		seen[story] = true
		f, had := w.files[story]
		if !had || !f.mod.Equal(info.ModTime()) || f.size != info.Size() {
			if run, ok := checksstate.Read(w.e.Root, story); ok {
				f = checksFile{mod: info.ModTime(), size: info.Size(), run: run}
				w.files[story], had = f, true
			}
		}
		if had {
			looks[story] = checksLookOf(f.run)
		}
	}
	for story := range w.files {
		if !seen[story] {
			delete(w.files, story)
		}
	}
	return looks
}

// checksLookOf is what run's state tells of it now.
func checksLookOf(run checksstate.Run) checksLook {
	l := checksLook{live: run.Live(), started: run.Started, current: run.Current}
	if !run.Running {
		l.outcome = run.Outcome
	}
	return l
}

// ownRecord says whether rec is j's: a deploy's and a promotion's record is
// written as the job starts, at or after its start; a teardown carries on
// the record of the namespace's deploy.
func ownRecord(j kluster.Job, rec kluster.Record) bool {
	return j.Kind == kluster.KindTeardown || !rec.StartedAt.Before(j.StartedAt)
}

// runningStep is the step rec says j runs, empty when it is not j's record
// or no step of j's runs. A teardown runs one step of its own.
func runningStep(j kluster.Job, rec kluster.Record, ok bool) string {
	if !ok || !ownRecord(j, rec) {
		return ""
	}
	for _, s := range rec.Steps {
		if s.Outcome == kluster.OutcomeRunning && (j.Kind != kluster.KindTeardown || s.Name == kluster.StepTeardown) {
			return s.Name
		}
	}
	return ""
}

// endedOutcome is the outcome rec keeps of j, which no longer runs: passed,
// failed, or interrupted, which is also a record or a teardown's step left
// running by a job that died; empty when rec is not j's or is gone, as
// after a teardown that passed.
func endedOutcome(j kluster.Job, rec kluster.Record, ok bool) string {
	if !ok || !ownRecord(j, rec) {
		return ""
	}
	if j.Kind == kluster.KindTeardown {
		if len(rec.Steps) == 0 || rec.Steps[len(rec.Steps)-1].Name != kluster.StepTeardown {
			return ""
		}
		if o := rec.Steps[len(rec.Steps)-1].Outcome; o == kluster.OutcomeRunning || o == kluster.OutcomePending {
			return kluster.OutcomeInterrupted
		}
	}
	if rec.Outcome == kluster.OutcomeRunning {
		return kluster.OutcomeInterrupted
	}
	return rec.Outcome
}

// sameJob says whether next is the job j.
func sameJob(j kluster.Job, next *klusterLook) bool {
	return next != nil && next.job.Kind == j.Kind && next.job.Namespace == j.Namespace &&
		next.job.PID == j.PID && next.job.StartedAt.Equal(j.StartedAt)
}

// jobChanges is what to tell the dashboard of project's jobs, which prev saw
// run and next sees run: the kluster job's end, then its successor's start
// and step, then each story's checks run in the order of their IDs.
func jobChanges(project string, prev, next jobLook) []jobNote {
	notes := klusterChanges(project, prev, next)
	stories := make([]string, 0, len(prev.checks)+len(next.checks))
	for s := range prev.checks {
		stories = append(stories, s)
	}
	for s := range next.checks {
		if _, ok := prev.checks[s]; !ok {
			stories = append(stories, s)
		}
	}
	slices.Sort(stories)
	for _, s := range stories {
		notes = append(notes, checksChanges(project, s, prev.checks[s], next.checks[s])...)
	}
	return notes
}

// klusterChanges is what to tell of the kluster job prev saw run and the
// one next sees run.
func klusterChanges(project string, prev, next jobLook) []jobNote {
	var notes []jobNote
	pj, nj := prev.kluster, next.kluster
	if pj != nil && !sameJob(pj.job, nj) {
		notes = append(notes, klusterNote(project, pj.job, jobEnded, next.ended))
	}
	if nj == nil {
		return notes
	}
	if pj == nil || !sameJob(pj.job, nj) {
		notes = append(notes, klusterNote(project, nj.job, jobStarted, ""))
		if nj.step != "" {
			notes = append(notes, klusterNote(project, nj.job, nj.step, ""))
		}
	} else if nj.step != "" && nj.step != pj.step {
		notes = append(notes, klusterNote(project, nj.job, nj.step, ""))
	}
	return notes
}

// klusterNote is the kluster notification of j at step, with outcome when
// it has one.
func klusterNote(project string, j kluster.Job, step, outcome string) jobNote {
	params := map[string]string{"project": project, "kind": j.Kind, "story": j.Story, "namespace": j.Namespace, "step": step}
	if outcome != "" {
		params["outcome"] = outcome
	}
	return jobNote{method: KlusterChanged, params: params}
}

// checksChanges is what to tell of story's checks run as prev saw it and as
// next sees it. A run that started and ended between two looks is told as
// its start and its end.
func checksChanges(project, story string, prev, next checksLook) []jobNote {
	var notes []jobNote
	newRun := next.started != "" && next.started != prev.started
	if prev.live && (!next.live || newRun) {
		outcome := next.outcome
		if newRun {
			// the state is the next run's; the outcome of this one is gone
			outcome = ""
		}
		notes = append(notes, checksNote(project, story, jobEnded, outcome))
	}
	switch {
	case next.live && (!prev.live || newRun):
		notes = append(notes, checksNote(project, story, jobStarted, ""))
		if next.current != "" {
			notes = append(notes, checksNote(project, story, next.current, ""))
		}
	case next.live && next.current != "" && next.current != prev.current:
		notes = append(notes, checksNote(project, story, next.current, ""))
	case !next.live && !prev.live && newRun && next.outcome != "":
		notes = append(notes, checksNote(project, story, jobStarted, ""), checksNote(project, story, jobEnded, next.outcome))
	}
	return notes
}

// checksNote is the checks notification of story's run at step, with
// outcome when it has one.
func checksNote(project, story, step, outcome string) jobNote {
	params := map[string]string{"project": project, "story": story, "step": step}
	if outcome != "" {
		params["outcome"] = outcome
	}
	return jobNote{method: ChecksChanged, params: params}
}
