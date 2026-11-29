package inbox

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Planned is the kind of the event that a planner's run ended having written
// items beyond the item it planned (ADR-0211): ID, Type, and Title are the
// item planned, To the IDs written, comma separated, and By the planner.
const Planned = "planned"

// ReadyEmpty is the kind of the event that the ready column fell below the
// in-progress limit's room, once per draining (ADR-0211): ID and Type are
// "board", To is the count of ready stories not held on after (ADR-0279),
// Fields hold FieldRoom and FieldLimit, and By is flai serve.
const ReadyEmpty = "ready-empty"

// ReleaseDue is the kind of the event that an acceptance changed what flai
// release --evaluate answers (ADR-0211): ID, Type, and Title are the story
// accepted, Fields hold FieldBefore and FieldAfter, and By is the acceptor.
const ReleaseDue = "release-due"

// KindVerified is the kind of the event that a story's close-out ended, as a
// job of flai serve or answered from the verify record (ADR-0229 §4): ID,
// Type, and Title are the story, To is its verdict, By is flai serve, and
// Fields hold FieldJob, FieldCommit, FieldVerdict, FieldStoppedAt,
// FieldDuration, and FieldRecorded. The inbox reports it to the agent of its
// story and to readers with no story of their own. It is not the merge
// queue's verified, which lives in the queue's own log.
const KindVerified = "verified"

// The keys of a logged event's Fields.
const (
	FieldRoom      = "room"       // ready-empty: the in-progress limit less the stories in progress
	FieldLimit     = "limit"      // ready-empty: the in-progress limit
	FieldBefore    = "before"     // release-due: what flai release --evaluate answered before the acceptance
	FieldAfter     = "after"      // release-due: what it answers after it
	FieldJob       = "job"        // verified: the close-out job's id; "" when answered from the record
	FieldCommit    = "commit"     // verified: the worktree's head the verdict is for
	FieldVerdict   = "verdict"    // verified: passed, stopped, failed, or interrupted
	FieldStoppedAt = "stopped_at" // verified: the step a stopped close-out stopped at
	FieldDuration  = "duration"   // verified: how long the job ran, a Go duration; "" when nothing was timed
	FieldRecorded  = "recorded"   // verified: "true" when answered from the record, else "false"
	// The kluster event's own; it shares FieldJob, the job's id, and
	// FieldCommit, the head it built or ran against.
	FieldKind       = "kind"        // kluster: deploy, checks, or teardown
	FieldOutcome    = "outcome"     // kluster: passed, failed, refused, or interrupted
	FieldFailedStep = "failed_step" // kluster: the step a failed job failed at
	FieldExitCode   = "exit_code"   // kluster: that step's exit code, -1 when its program gave none; "" when none failed
	FieldLog        = "log"         // kluster: where the job's log is
	FieldReason     = "reason"      // kluster: why a refused job ran nothing; "" for any other
)

// KindKluster is the kind of the event that a kluster job a story's agent
// asked flai serve for ended (ADR-0292 §5): ID, Type, and Title are the
// story, To is the job's outcome, By is flai serve, and Fields hold FieldJob,
// FieldKind, FieldCommit, FieldOutcome, FieldFailedStep, FieldExitCode,
// FieldLog, and FieldReason. The inbox reports it, as it does KindVerified, to the agent of its
// story and to readers with no story of their own.
const KindKluster = "kluster"

// KlusterOutcome is what a kluster event says of the job that ended.
type KlusterOutcome struct {
	// Job is the job's id and Kind deploy, checks, or teardown.
	Job, Kind string
	// Commit is the head the job built or ran against.
	Commit string
	// Outcome is passed, failed, refused, or interrupted.
	Outcome string
	// FailedStep and ExitCode say where a failed job failed: ExitCode is nil
	// when no step failed, and -1 when its program gave no exit code.
	FailedStep string
	ExitCode   *int
	// Log is where the job's log is.
	Log string
	// Reason is why a refused job ran nothing, saying what to do; "" for any
	// other outcome. A job flai serve asked for again after its restart has
	// no asker to read its answer, so its refusal is told here (ADR-0335 §3).
	Reason string
}

// KlusterEvent is the kluster event, told by by, of the job of the story id
// with title that ended as k says.
func KlusterEvent(id, title, by string, k KlusterOutcome) LoggedEvent {
	code := ""
	if k.ExitCode != nil {
		code = strconv.Itoa(*k.ExitCode)
	}
	return LoggedEvent{Kind: KindKluster, ID: id, Type: workitem.Story, Title: title, To: k.Outcome, By: by,
		Fields: map[string]string{FieldJob: k.Job, FieldKind: k.Kind, FieldCommit: k.Commit, FieldOutcome: k.Outcome,
			FieldFailedStep: k.FailedStep, FieldExitCode: code, FieldLog: k.Log, FieldReason: k.Reason}}
}

// Verification is what a verified event says of a close-out.
type Verification struct {
	Job, Commit, Verdict, StoppedAt string
	// Duration is how long the job ran; 0 when nothing was timed, as for an
	// answer from the record or a job flai serve's stop interrupted.
	Duration time.Duration
	// Recorded is whether the verdict came from the verify record.
	Recorded bool
}

// VerifiedEvent is the verified event, told by by, of the close-out of the
// story id with title that came to v.
func VerifiedEvent(id, title, by string, v Verification) LoggedEvent {
	duration := ""
	if v.Duration > 0 {
		duration = v.Duration.Round(time.Second).String()
	}
	return LoggedEvent{Kind: KindVerified, ID: id, Type: workitem.Story, Title: title, To: v.Verdict, By: by,
		Fields: map[string]string{FieldJob: v.Job, FieldCommit: v.Commit, FieldVerdict: v.Verdict, FieldStoppedAt: v.StoppedAt,
			FieldDuration: duration, FieldRecorded: strconv.FormatBool(v.Recorded)}}
}

// A LoggedEvent is one line of the event log: something that happened in
// flai serve or flai accept and leaves no trace in a work item file
// (ADR-0211 §4). The log is under .flai-cache, outside git, as the cursors
// are: losing it loses news, never state.
type LoggedEvent struct {
	At     string            `json:"at"` // workitem.TimeFormat
	Kind   string            `json:"kind"`
	ID     string            `json:"id"`
	Type   string            `json:"type"`
	Title  string            `json:"title"`
	To     string            `json:"to,omitempty"`
	By     string            `json:"by,omitempty"`
	Cause  string            `json:"cause,omitempty"`
	Fields map[string]string `json:"fields,omitempty"` // the kind's own, under the Field keys
}

// Change is e as the inbox reports it, without its Fields.
func (e LoggedEvent) Change() workitem.Change {
	return workitem.Change{ID: e.ID, Type: e.Type, Title: e.Title, Kind: e.Kind, To: e.To, By: e.By, Cause: e.Cause, At: e.At}
}

// PlannedEvent is the planned event of a planner's run, by, on the item id of
// type typ and title, that wrote the items written.
func PlannedEvent(id, typ, title, by string, written []string) LoggedEvent {
	return LoggedEvent{Kind: Planned, ID: id, Type: typ, Title: title, To: strings.Join(written, ","), By: by}
}

// ReadyEmptyEvent is the ready-empty event of a ready column holding ready
// stories not held on after (ADR-0279), below room, the in-progress limit less
// the stories in progress, told by by.
func ReadyEmptyEvent(ready, room, limit int, by string) LoggedEvent {
	return LoggedEvent{Kind: ReadyEmpty, ID: "board", Type: "board", Title: "ready column", To: strconv.Itoa(ready), By: by,
		Fields: map[string]string{FieldRoom: strconv.Itoa(room), FieldLimit: strconv.Itoa(limit)}}
}

// ReleaseDueEvent is the release-due event of by's acceptance of the story id
// with title, which changed what flai release --evaluate answers from before
// to after, each that answer in words.
func ReleaseDueEvent(id, title, by, before, after string) LoggedEvent {
	return LoggedEvent{Kind: ReleaseDue, ID: id, Type: workitem.Story, Title: title, By: by,
		Fields: map[string]string{FieldBefore: before, FieldAfter: after}}
}

// EventsPath is where the event log of a repository is: events.jsonl in its
// main checkout's .flai-cache, beside edits.jsonl and overlaps.jsonl.
func EventsPath(repo *workitem.Repo) string {
	return filepath.Join(repo.CacheDir(), "events.jsonl")
}

// AppendEvent appends e to the event log as one JSON line, stamped now when
// its At is empty: a writer leaves it so, so that a reader whose cursor stands
// at the second of the write still hears of it. Several writers may append at
// once: each line is one write to a file opened for appending. The log is
// appended to and never rewritten (ADR-0211 §4). A failure loses the news,
// not what happened; the writer decides whether to say so.
func AppendEvent(repo *workitem.Repo, e LoggedEvent) error {
	if e.At == "" {
		e.At = time.Now().UTC().Format(workitem.TimeFormat)
	}
	path := EventsPath(repo)
	line, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("encode the %s event on %s for %s: %w", e.Kind, e.ID, path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create the folder of the event log %s: %w", path, err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open the event log %s to append the %s event on %s: %w", path, e.Kind, e.ID, err)
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		_ = f.Close()
		return fmt.Errorf("append the %s event on %s to %s: %w", e.Kind, e.ID, path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close the event log %s after the %s event on %s: %w", path, e.Kind, e.ID, err)
	}
	return nil
}

// LoggedEvents returns every event in the log, oldest first, passing over a
// line that does not parse or lacks its time, kind, or ID; none when there is
// no log.
func LoggedEvents(repo *workitem.Repo) []LoggedEvent {
	f, err := os.Open(EventsPath(repo))
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	var out []LoggedEvent
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		var e LoggedEvent
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.At != "" && e.Kind != "" && e.ID != "" {
			out = append(out, e)
		}
	}
	return out
}

// letPass ends the summary of an event the orchestrator acts on and a story's
// agent does not.
const letPass = ". A story's agent may let it pass"

// describeLogged says an event of the log in words, with its kind's fields;
// without them it says what the change alone tells.
func describeLogged(c workitem.Change, fields map[string]string) string {
	who := ""
	if c.By != "" {
		who = " by " + c.By
	}
	switch c.Kind {
	case Planned:
		wrote := ""
		if c.To != "" {
			wrote = ": wrote " + strings.ReplaceAll(c.To, ",", ", ")
		}
		return c.ID + " " + c.Title + " was planned" + who + wrote + letPass
	case ReadyEmpty:
		holds := "the ready column fell below the in-progress room"
		if n, err := strconv.Atoi(c.To); err == nil {
			holds = "the ready column holds " + stories(n) + ", below the in-progress room"
		}
		if room := fields[FieldRoom]; room != "" {
			holds += " of " + room
		}
		if limit := fields[FieldLimit]; limit != "" {
			holds += " (limit " + limit + ")"
		}
		return holds + letPass
	case ReleaseDue:
		answer := ": run it to see what it answers now"
		if after := fields[FieldAfter]; after != "" {
			answer = ": it answered " + orNothing(fields[FieldBefore]) + " and now answers " + after
		}
		return c.ID + " " + c.Title + "'s acceptance" + who + " changed what flai release --evaluate answers" + answer + letPass
	case Agent:
		return describeAgent(c, fields)
	case KindVerified:
		return describeVerified(c, fields)
	case KindKluster:
		return describeKluster(c, fields)
	}
	return c.ID + " " + c.Kind
}

// describeKluster says a kluster event in one sentence: whose job of which
// kind ended how, at which step with which exit code, at which commit, its
// id, why a refused one ran nothing, and where its log is, as far as fields
// say, and where its record is.
func describeKluster(c workitem.Change, fields map[string]string) string {
	whose := c.ID
	if c.Title != "" {
		whose += " " + c.Title
	}
	kind := fields[FieldKind]
	if kind == "" {
		kind = "job"
	}
	outcome := c.To
	if outcome == "" {
		outcome = "ended"
	}
	s := whose + "'s kluster " + kind + " " + outcome
	if step := fields[FieldFailedStep]; step != "" {
		s += " at the " + step + " step"
	}
	if code := fields[FieldExitCode]; code != "" && code != "-1" {
		s += " with exit code " + code
	}
	if commit := fields[FieldCommit]; commit != "" {
		s += " at " + commit[:min(len(commit), 12)]
	}
	if job := fields[FieldJob]; job != "" {
		s += " (job " + job + ")"
	}
	if reason := strings.TrimRight(fields[FieldReason], ". "); reason != "" {
		s += ": " + reason
	}
	if log := fields[FieldLog]; log != "" {
		s += "; its log is " + log
	}
	return s + ". flai kluster deployments shows the namespace's record"
}

// describeVerified says a verified event: whose close-out, its verdict and
// the step it stopped at, how long it ran, whether the record answered it,
// its job, and the head it is for, as far as fields say.
func describeVerified(c workitem.Change, fields map[string]string) string {
	whose := c.ID
	if c.Title != "" {
		whose += " " + c.Title
	}
	verdict := c.To
	if verdict == "" {
		verdict = "ended"
	}
	s := whose + "'s close-out " + verdict
	if step := fields[FieldStoppedAt]; step != "" {
		s += " at " + step
	}
	if d := fields[FieldDuration]; d != "" {
		s += " in " + d
	}
	if fields[FieldRecorded] == "true" {
		s += ", answered from the verify record"
	}
	if job := fields[FieldJob]; job != "" {
		s += " (job " + job + ")"
	}
	if commit := fields[FieldCommit]; commit != "" {
		s += "; head " + commit[:min(len(commit), 12)]
	}
	return s
}

// stories counts n stories in words.
func stories(n int) string {
	if n == 1 {
		return "1 story"
	}
	return strconv.Itoa(n) + " stories"
}

// orNothing is s, or "nothing" when it is empty.
func orNothing(s string) string {
	if s == "" {
		return "nothing"
	}
	return s
}
