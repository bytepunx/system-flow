// Package checksstate is the state a story's checks run keeps as it moves
// from check to check (S-0082, S-0884): its type, where it is kept under a
// project's main checkout, its read, and whether the run it tells of still
// runs (ADR-0357 §1). flai serve's checks write it; the host's board.get and
// flai serve both read it, so it lives here, where both may import it.
package checksstate

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/bytepunx/system-flow/flai/internal/proc"
)

// Step is one named command's own record within a run.
type Step struct {
	Name    string `json:"name"`
	Command string `json:"command"` // argv[0]'s base name, not the full command
	Started string `json:"started,omitempty"`
	Ended   string `json:"ended,omitempty"`
	Exit    *int   `json:"exit,omitempty"`
}

// Run is one run of every configured check for one story.
type Run struct {
	Story   string `json:"story"`
	Root    string `json:"root"`
	Running bool   `json:"running"`
	// Owner is the PID of the flai process that runs the run and alone
	// writes its state: flai serve, or a flai checks run; 0 in a state an
	// older flai wrote (S-0921).
	Owner   int    `json:"owner,omitempty"`
	PID     int    `json:"pid,omitempty"`     // of the step now running
	Current string `json:"current,omitempty"` // its name
	Steps   []Step `json:"steps"`
	// Outcome is passed, failed, timed-out, cancelled, or interrupted, once
	// Running is false: interrupted when flai serve's own stop cut the run
	// (ADR-0335 §2), cancelled for an operator's cancel.
	Outcome string `json:"outcome,omitempty"`
	Started string `json:"started"`
	Ended   string `json:"ended,omitempty"`
	Log     string `json:"log,omitempty"`
	// AskedBy is who asked for the run: the story's agent that asked flai
	// serve, flai serve for the review pass, or empty for a run from a shell
	// or the dashboard (ADR-0292 §6).
	AskedBy string `json:"asked_by,omitempty"`
	// Namespace and Commit are the kluster namespace the run ran against and
	// the commit it was deployed at, as its variables name them; empty for a
	// run with no namespace.
	Namespace string `json:"namespace,omitempty"`
	Commit    string `json:"commit,omitempty"`
}

// Live reports whether the run still runs: its state says running, and a
// process it names is alive. The flai process that runs the run, Owner,
// writes the next check's PID or the run's end while it lives, so the run is
// live while it is, PID 0 or not: between checks, before the first, and
// while the run waits for its container's image, PID is 0 for as long as
// that takes. The check's own process, PID, which runs in a group of its
// own, keeps the run live while it runs on after its flai died, and is all
// a state an older flai wrote, with no Owner, names. A state that says
// running with neither alive was left by a run whose process died, and is
// not live.
func (r Run) Live() bool {
	return r.Running && (proc.Alive(r.Owner) || proc.Alive(r.PID))
}

// Dir is the folder a project's checks runs are kept in, .flai-cache/checks
// of its main checkout root: each story's state, its cancel file, and the
// log of each run.
func Dir(root string) string { return filepath.Join(root, ".flai-cache", "checks") }

// StatePath is the file of story's state in the project whose main checkout
// is root, <story>.json in Dir.
func StatePath(root, story string) string { return filepath.Join(Dir(root), story+".json") }

// Read reads the last known state of story's checks in the project whose
// main checkout is root; ok is false when no run has ever started there for
// it, or its state cannot be read.
func Read(root, story string) (run Run, ok bool) {
	data, err := os.ReadFile(StatePath(root, story))
	if err != nil {
		return Run{}, false
	}
	if json.Unmarshal(data, &run) != nil {
		return Run{}, false
	}
	return run, true
}
