// Package tierrun keeps the record of a manual tier's runs by name under
// .flai-cache/tests/<tier>/ of the checkout that ran it (ADR-0391 §2):
// last.json, the run's result with its start and end, and last.log, the
// whole output of the tier's command, each replaced in one step by the next
// run; and lock, held for a run's length so that one run of a tier goes at a
// time. flai test writes the record, and flai serve's scheduler and the host
// API's read read it.
package tierrun

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/filelock"
	"github.com/bytepunx/system-flow/flai/internal/verify"
)

// The names of the files and folders in a tier's folder.
const (
	recordName  = "last.json"
	logName     = "last.log"
	lockName    = "lock"
	holderName  = "running.json"
	runningName = "running"
)

// lockWait rides over a Running probe's brief hold of the lock, so that a
// run that starts during one is not refused.
const lockWait = 200 * time.Millisecond

// ErrRunning is the refusal of a run while another run of the tier holds its
// lock.
var ErrRunning = errors.New("a run of the tier is under way")

// Record is a manual tier's run by name: the result flai test --json
// answers, with the run's start and end in UTC.
type Record struct {
	verify.Result
	StartedAt time.Time `json:"started_at"`
	EndedAt   time.Time `json:"ended_at"`
}

// holder names the run that holds a tier's lock, for a run it refuses.
type holder struct {
	PID       int       `json:"pid"`
	StartedAt time.Time `json:"started_at"`
}

// unsafeInDirName is what a tier's name may not keep in its folder's name.
var unsafeInDirName = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// dirName is the name of the tier's folder: its name trimmed, each character
// outside A-Z, a-z, 0-9, dot, underscore, and hyphen a hyphen, and a leading
// dot a hyphen too, so that no name climbs out of .flai-cache/tests.
func dirName(tier string) string {
	name := unsafeInDirName.ReplaceAllString(strings.TrimSpace(tier), "-")
	if name == "" || strings.HasPrefix(name, ".") {
		name = "-" + strings.TrimPrefix(name, ".")
	}
	return name
}

// RelDir is the tier's folder relative to the checkout's root, with forward
// slashes: .flai-cache/tests/<tier>.
func RelDir(tier string) string {
	return ".flai-cache/tests/" + dirName(tier)
}

// Dir is the tier's folder in the checkout at root.
func Dir(root, tier string) string {
	return filepath.Join(root, filepath.FromSlash(RelDir(tier)))
}

// LogDir is the folder, relative to the checkout's root, that a run holding
// the tier's lock has its command's output written to while it runs, as
// verify.RunOptions.LogDir takes it; KeepLog moves the log from there.
func LogDir(tier string) string {
	return RelDir(tier) + "/" + runningName
}

// Write keeps r as the tier's last run in the checkout at root, replacing
// last.json in one step.
func Write(root, tier string, r Record) error {
	dir := Dir(root, tier)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("keep the run of the tier %s: create %s: %w", tier, dir, err)
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("keep the run of the tier %s: encode it: %w", tier, err)
	}
	path := filepath.Join(dir, recordName)
	if err := atomicfile.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("keep the run of the tier %s: write %s: %w", tier, path, err)
	}
	return nil
}

// Last is the tier's last run kept in the checkout at root; false when none
// is kept.
func Last(root, tier string) (Record, bool, error) {
	path := filepath.Join(Dir(root, tier), recordName)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, fmt.Errorf("read the last run of the tier %s: %w", tier, err)
	}
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return Record{}, false, fmt.Errorf("read the last run of the tier %s: %s is not a run's record: %w; run flai test %s again to replace it", tier, path, err, strings.TrimSpace(tier))
	}
	return r, true, nil
}

// KeepLog moves the log a run wrote, at log, relative to root or absolute,
// over the tier's last.log in one step, and answers last.log's path relative
// to root with forward slashes. An empty log removes last.log, so that it
// never holds an earlier run's output, and answers "".
func KeepLog(root, tier, log string) (string, error) {
	kept := filepath.Join(Dir(root, tier), logName)
	if log == "" {
		if err := os.Remove(kept); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("remove the tier %s's last log, %s, which this run did not replace: %w", tier, kept, err)
		}
		return "", nil
	}
	from := log
	if !filepath.IsAbs(from) {
		from = filepath.Join(root, from)
	}
	if err := os.MkdirAll(filepath.Dir(kept), 0o755); err != nil {
		return "", fmt.Errorf("keep the tier %s's log: create %s: %w", tier, filepath.Dir(kept), err)
	}
	if err := os.Rename(from, kept); err != nil {
		return "", fmt.Errorf("keep the tier %s's log: move %s to %s: %w", tier, from, kept, err)
	}
	return RelDir(tier) + "/" + logName, nil
}

// Lock takes the tier's lock in the checkout at root for a run, naming the
// run in the tier's folder while it holds it; release lets it go. A lock
// another run holds is ErrRunning, naming that run.
func Lock(root, tier string) (release func(), err error) {
	dir := Dir(root, tier)
	unlock, err := filelock.Lock(filepath.Join(dir, lockName), lockWait)
	if err != nil {
		name := strings.TrimSpace(tier)
		if h, ok := readHolder(dir); ok {
			return nil, fmt.Errorf("%w: the run of %s started %s by process %d in %s; wait for it to end, then run flai test %s again", ErrRunning, name, h.StartedAt.UTC().Format(time.RFC3339), h.PID, root, name)
		}
		return nil, fmt.Errorf("%w: a run of %s in %s holds %s (%w); wait for it to end, then run flai test %s again", ErrRunning, name, root, filepath.Join(dir, lockName), err, name)
	}
	data, err := json.Marshal(holder{PID: os.Getpid(), StartedAt: time.Now().UTC()})
	if err == nil {
		err = atomicfile.WriteFile(filepath.Join(dir, holderName), data, 0o644)
	}
	if err != nil {
		unlock()
		return nil, fmt.Errorf("name the run of the tier %s in %s: %w", tier, filepath.Join(dir, holderName), err)
	}
	return func() {
		_ = os.Remove(filepath.Join(dir, holderName))
		_ = os.RemoveAll(filepath.Join(dir, runningName))
		unlock()
	}, nil
}

// Running reports whether a run of the tier holds its lock in the checkout
// at root.
func Running(root, tier string) bool {
	path := filepath.Join(Dir(root, tier), lockName)
	if _, err := os.Stat(path); err != nil {
		return false
	}
	unlock, err := filelock.Lock(path, time.Nanosecond)
	if err != nil {
		return true
	}
	unlock()
	return false
}

// readHolder is the run named as holding the lock of the tier whose folder
// is dir, when one is.
func readHolder(dir string) (holder, bool) {
	data, err := os.ReadFile(filepath.Join(dir, holderName))
	if err != nil {
		return holder{}, false
	}
	var h holder
	if json.Unmarshal(data, &h) != nil {
		return holder{}, false
	}
	return h, true
}
