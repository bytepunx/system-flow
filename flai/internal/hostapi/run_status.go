package hostapi

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
)

// RunChanged is the notification flai serve sends a dashboard as the run
// record of a write begins and as it ends (ADR-0402 § 5), with
// {project, request_id, state}: a button that started the write follows it
// by its request ID.
const RunChanged = "run"

// The states of a run record, as run.status and the run notification give
// them.
const (
	RunRunning = "running"
	RunEnded   = "ended"
)

// runStatusAnswer is run.status's answer: the run record of one write, by
// the request ID the dashboard sent with it (ADR-0402 § 5). Ended, outcome,
// and detail are empty while it runs; link names where the run shows, when
// it has a page.
type runStatusAnswer struct {
	RequestID string `json:"request_id"`
	Method    string `json:"method"`
	State     string `json:"state"`
	Started   string `json:"started"`
	Ended     string `json:"ended"`
	Outcome   string `json:"outcome"`
	Detail    string `json:"detail"`
	Link      string `json:"link"`
}

// runStatusOf is the request ID run.status asks about, checked as a write's
// request_id is.
func runStatusOf(raw json.RawMessage) (string, *channel.Error) {
	in, e := decode[struct {
		RequestID string `json:"request_id"`
	}](raw)
	if e != nil {
		return "", e
	}
	if !requestID.MatchString(in.RequestID) {
		return "", bad("request_id %q is not a request ID: give the request_id a write was sent with", in.RequestID)
	}
	return in.RequestID, nil
}

// runStatus answers run.status from the run record the host keeps for the
// write sent with the request ID, in this project (ADR-0402 § 5). It reads
// the store and changes nothing; a request ID with no record, never sent or
// forgotten since, is NotFound.
func runStatus(_ context.Context, host Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	id, e := runStatusOf(raw)
	if e != nil {
		return nil, e
	}
	requests := host.Requests
	if requests == nil {
		return nil, &channel.Error{Code: NotFound, Message: fmt.Sprintf("no run of request %s is kept here: this host keeps no run records", id)}
	}
	r, found, err := requests.runOf(runKey(p.Root, id))
	if err != nil {
		return nil, failed(fmt.Errorf("read the run record of request %s: %w", id, err))
	}
	if !found {
		return nil, &channel.Error{Code: NotFound, Message: fmt.Sprintf("no run of request %s is kept for this project: it was never sent here, or it ended more than %s ago", id, journalKeeps)}
	}
	return runAnswer(id, r), nil
}

// runAnswer is the run record r of request id as run.status gives it.
func runAnswer(id string, r Request) runStatusAnswer {
	a := runStatusAnswer{RequestID: id, Method: r.Method, State: RunRunning, Started: r.Started.UTC().Format(time.RFC3339)}
	if !r.Ended.IsZero() {
		a.State, a.Ended, a.Outcome, a.Detail = RunEnded, r.Ended.UTC().Format(time.RFC3339), r.Outcome, r.Detail
	}
	return a
}

// runOutcome is the journal's outcome for a write that journals nothing:
// done when it answered, refused when flai check or a rule said no,
// disabled when its host action is off, and failed otherwise, with the
// refusal's message as its detail.
func runOutcome(rerr *channel.Error) (outcome, detail string) {
	if rerr == nil {
		return "done", ""
	}
	switch rerr.Code {
	case Refused, Rule:
		return "refused", rerr.Message
	case Disabled:
		return "disabled", rerr.Message
	}
	return "failed", rerr.Message
}

// notifyRun tells the dashboard that the run of request id in p is now in
// state, when the host can tell it.
func (h Host) notifyRun(p channel.Project, id, state string) {
	if h.Notify != nil {
		h.Notify(RunChanged, map[string]string{"project": p.Key, "request_id": id, "state": state})
	}
}
