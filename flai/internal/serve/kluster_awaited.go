package serve

import (
	"path/filepath"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
)

// The kluster jobs an upgrade's drain starts while a running state job waits
// on them (S-0923).

// awaited is the first of queued that the running state job of its story
// waits on, by the job's state under the project's .flai-cache, and that
// state job's id; false when none is. A state job's cluster step waits on a
// deploy or a checks run of its story at a head (closeout.JobWait): a deploy
// at that head is awaited by either, as its checks run follows it, and a
// checks run alone at that head by a wait on the checks. A state job that
// cannot be read awaits nothing.
func (p *klusterPass) awaited(queued []klusterJob) (klusterJob, string, bool) {
	cache := filepath.Join(p.e.Root, ".flai-cache")
	for _, j := range queued {
		if j.kind != klusterDeploy && j.kind != klusterChecks {
			continue
		}
		sj, ok, err := closeout.ReadStateJob(cache, j.story)
		if err != nil {
			p.o.Logger.Debug("state job not read for the kluster job it may wait on", "component", "serve", "root", p.e.Root, "story", j.story, "err", err.Error())
			continue
		}
		if ok && sj.Running() && awaits(sj.WaitsOn, j) {
			return j, sj.ID, true
		}
	}
	return klusterJob{}, "", false
}

// awaits reports whether a job waiting on w waits on kluster job j: of j's
// story, at j's head, a deploy for a wait on the deploy, and a deploy or a
// checks run alone for a wait on the checks.
func awaits(w *closeout.JobWait, j klusterJob) bool {
	if w == nil || w.Story != j.story || w.Commit != j.head {
		return false
	}
	switch w.Kind {
	case closeout.WaitKlusterDeploy:
		return j.kind == klusterDeploy
	case closeout.WaitKlusterChecks:
		return j.kind == klusterDeploy || j.kind == klusterChecks
	}
	return false
}
