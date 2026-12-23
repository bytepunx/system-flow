package hostapi

// The validating lane on the board (S-1013): board.get carries, beside the
// merge queue's queue, the lane of a project whose workflow has one, read by
// its role (workflow.Lane, ADR-0394 choice 10), as lane. It gives the lane's
// state and WIP limit and the stories in it; whether its pull is held, by
// flai queue hold or by the landing's preflight with its thread (ADR-0394
// choice 5, ADR-0397 §2); the line, the approved stories waiting in the state
// before it in the order the lane takes them (choice 9), each as the merge
// queue's Approvals give it, so that who approved it and when, and every
// reason an approved story is passed over at its turn, are the queue's own
// (choice 3); and, per story still open, the last send-back or return out of
// the lane, as flai serve journals it under lane.sent_back and lane.returned
// (ADR-0397 §7), with its cause, step, thread, and log, the log as log.read
// takes it (ADR-0300). A project whose workflow has no lane has no lane key,
// so its answer is as before.

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/perf"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const (
	// serveJournalName is flai serve's host journal in its state folder, as
	// serve.Dir.Journal names it.
	serveJournalName = "journal.jsonl"
	// laneLimitDefault is the WIP limit of a lane wip/kanban/board.md gives
	// none, as flai serve's pull reads it (ADR-0394 choice 2).
	laneLimitDefault = 1
	// The journal methods of a send-back and a return out of the lane, as
	// flai serve writes them (ADR-0397 §7).
	laneSentBackMethod = "lane.sent_back"
	laneReturnedMethod = "lane.returned"
	// laneJournalMark is in every line of the journal a lane.* entry is on:
	// only those lines are decoded, since the journal holds every host
	// action of every project.
	laneJournalMark = `"lane.`
	// laneUnknownLog is what a send-back's detail names for a log flai
	// serve did not know.
	laneUnknownLog = "unknown"
)

// The kinds of a hold on the lane's pull, LaneHold.Kind, and of an exit
// from the lane, LaneExit.Kind.
const (
	LaneHoldQueue     = "hold"
	LaneHoldPreflight = "preflight"
	LaneExitSentBack  = "sent_back"
	LaneExitReturned  = "returned"
)

var (
	// laneSentBackDetail is a lane.sent_back entry's detail: "<story> job
	// <job> cause=<cause> step=<step>: sent back from <from> to <to>[ on
	// <thread>], <approval>; log <log>".
	laneSentBackDetail = regexp.MustCompile(`^(\S+) job (\S+) cause=(\S+) step=(\S+): sent back from ([^\s,]+) to ([^\s,]+)(?: on ([^\s,]+))?, (no approval to withdraw|approval by (.+?) withdrawn); log (.*)$`)
	// laneReturnedDetail is a lane.returned entry's detail: "<story> job
	// <job> returned from <from> to <to>, <approval>: <reason>", where the
	// approval is withdrawn for a refused landing, or kept for a conflicted
	// rebase the merger or the story's agent took (ADR-0401 §5).
	laneReturnedDetail = regexp.MustCompile(`^(\S+) job (\S+) returned from ([^\s,]+) to ([^\s,]+), (no approval to withdraw|approval by (.+?) withdrawn|approval by (.+?) kept): (.*)$`)
)

// LaneBoard is board.get's answer: the board with the merge queue beside it,
// and the validating lane, left out where the workflow has none.
type LaneBoard struct {
	mergequeue.Board
	Lane *LaneView `json:"lane,omitempty"`
}

// LaneView is the validating lane as board.get carries it.
type LaneView struct {
	// State is the lane's state, validating on the template, and Approve the
	// state before it, where approved stories wait for their turn.
	State   string `json:"state"`
	Approve string `json:"approve"`
	// Limit is its WIP limit: wip/kanban/board.md's, or 1 where it gives
	// none (ADR-0394 choice 2).
	Limit int `json:"limit"`
	// Stories are the stories in the lane, by ID.
	Stories []string `json:"stories"`
	// Held says the lane pulls no approved story, and Holds why, each hold
	// in force: flai queue hold's, the preflight's, or both.
	Held  bool       `json:"held"`
	Holds []LaneHold `json:"holds"`
	// Line is the approved stories waiting in Approve, in the order the lane
	// takes them.
	Line []LaneTurn `json:"line"`
	// SentBack is, per story still open, the last send-back or return out
	// of the lane since it last entered the lane, newest first.
	SentBack []LaneExit `json:"sent_back"`
}

// LaneHold is one hold on the lane's pull.
type LaneHold struct {
	// Kind is LaneHoldQueue, flai queue hold's, or LaneHoldPreflight, the
	// landing's preflight's on a main checkout that is not clean.
	Kind string `json:"kind"`
	// By is who held the pull with flai queue hold; "" for the preflight.
	By string `json:"by,omitempty"`
	// Since is when the hold began, in UTC.
	Since time.Time `json:"since,omitzero"`
	// Thread is the preflight's thread to the operator, once opened.
	Thread string `json:"thread,omitempty"`
	// Paths are the main checkout's files the preflight found, relative to
	// the project's root, each once.
	Paths []string `json:"paths,omitempty"`
	// Text says what holds the pull and what clears it.
	Text string `json:"text"`
}

// LaneTurn is an approved story in the lane's line: the merge queue's
// approval of it, with its entry's reasons when it is not eligible, its
// place in the line, from 1, and whether the lane would take it at its turn.
type LaneTurn struct {
	mergequeue.Approval
	Place    int  `json:"place"`
	Eligible bool `json:"eligible"`
}

// LaneExit is a story's last send-back or return out of the lane, as flai
// serve journalled it.
type LaneExit struct {
	Story string `json:"story"`
	// Kind is LaneExitSentBack, along the send-back transition with a
	// cause, or LaneExitReturned, to the state before the lane because its
	// landing was refused for the story's own reason.
	Kind string `json:"kind"`
	// Job is the state job of the story's entry into the lane.
	Job string `json:"job"`
	// Cause is conflict, suite, or kluster, and Step rebase, suite:<name>,
	// or kluster:<step>, for a send-back; "" for a return.
	Cause string `json:"cause,omitempty"`
	Step  string `json:"step,omitempty"`
	// From is the lane, and To the state the story went to.
	From string `json:"from"`
	To   string `json:"to"`
	// Thread is the send-back's thread, when it has one.
	Thread string `json:"thread,omitempty"`
	// Withdrawn is who approved the story, whose approval the exit
	// withdrew; "" when it had none.
	Withdrawn string `json:"withdrawn,omitempty"`
	// Kept is who approved the story, whose approval a return kept, as
	// when a conflicted rebase went back to review (ADR-0401 §5); "" else.
	Kept string `json:"kept,omitempty"`
	// Reason is why a return's landing was refused.
	Reason string `json:"reason,omitempty"`
	// At is when it left the lane, in UTC.
	At time.Time `json:"at"`
	// Log is the failed step's log, as log.read takes it: relative to the
	// project's root, ~/ for the home folder, or absolute; "" when the
	// journal names none.
	Log string `json:"log,omitempty"`
	// Detail is the journal entry's detail as flai serve wrote it, with the
	// project's root left out of the paths it names.
	Detail string `json:"detail"`
}

// laneOnBoard is b with repo's validating lane beside it, read from items,
// the board's items, b's merge queue, and the host's journal; b alone where
// the workflow has no lane. A journal that cannot be read is warned of on
// log and leaves the send-backs out, so the board is still served.
func laneOnBoard(ctx context.Context, host Host, p channel.Project, repo *workitem.Repo, items []*workitem.Item, b mergequeue.Board, log *slog.Logger) LaneBoard {
	flow := repo.Flow()
	lane, ok := flow.Lane(workflow.TypeStory)
	if !ok {
		return LaneBoard{Board: b}
	}
	done := perf.Track(ctx, "lane.journal")
	exits, err := laneJournal(host.ServeDir, p.Root)
	done()
	if err != nil {
		log.Warn("flai serve's journal not read; the validating lane's send-backs are left off the board", "component", "hostapi", "root", p.Root, "err", err.Error(),
			"detail", "make "+filepath.Join(host.ServeDir, serveJournalName)+" readable by the user flai serve runs as, or correct the line the error names")
	}
	home, _ := os.UserHomeDir()
	v := laneView(flow, lane, b.WIPLimits[lane.State], items, b.Queue, exits, p.Root, home)
	return LaneBoard{Board: b, Lane: &v}
}

// laneView is lane of flow, whose limit board.md gives as limit, with the
// stories of items in it, the holds and the line of q, nil when the queue
// could not be read, and the exits, read from the journal, of the stories
// still open that have not entered the lane since; each exit's log is
// written as log.read takes it for the project at root, with home the home
// folder.
func laneView(flow workflow.Workflow, lane workflow.Lane, limit int, items []*workitem.Item, q *mergequeue.Queue, exits []LaneExit, root, home string) LaneView {
	v := LaneView{State: lane.State, Approve: lane.Approve, Limit: cmp.Or(max(limit, 0), laneLimitDefault),
		Stories: []string{}, Holds: []LaneHold{}, Line: []LaneTurn{}, SentBack: []LaneExit{}}
	open := map[string]*workitem.Item{}
	for _, it := range items {
		if it.Type != workitem.Story || it.Archived || flow.Closed(it.Status) {
			continue
		}
		open[workitem.CanonicalID(it.ID)] = it
		if s, ok := flow.State(it.Status); ok && s.Name == lane.State {
			v.Stories = append(v.Stories, it.ID)
		}
	}
	slices.Sort(v.Stories)
	if q != nil {
		v.Holds = laneHolds(*q, lane)
		for i, a := range q.Approvals() {
			v.Line = append(v.Line, LaneTurn{Approval: a, Place: i + 1, Eligible: len(a.Reasons) == 0})
		}
	}
	v.Held = len(v.Holds) > 0
	for _, e := range laneLastExits(exits) {
		it, ok := open[workitem.CanonicalID(e.Story)]
		if !ok || laneEnteredSince(flow, lane, it, e.At) {
			continue
		}
		e.Log, e.Detail = laneLogAsRead(e.Log, root, home), hostRelative(root, e.Detail)
		v.SentBack = append(v.SentBack, e)
	}
	slices.SortFunc(v.SentBack, func(a, b LaneExit) int {
		return cmp.Or(b.At.Compare(a.At), strings.Compare(a.Story, b.Story))
	})
	return v
}

// laneHolds are the holds on lane's pull q's state has: flai queue hold's,
// and the landing preflight's, which may stand together.
func laneHolds(q mergequeue.Queue, lane workflow.Lane) []LaneHold {
	holds := []LaneHold{}
	if q.Held {
		holds = append(holds, LaneHold{Kind: LaneHoldQueue, By: q.HeldBy, Since: q.HeldAt.UTC(),
			Text: fmt.Sprintf("flai queue hold holds the validating lane's pull, so flai serve moves no approved story from %s into %s, and an acceptance of a story in %s is refused: the operator may move a story into %s by hand and accept it there, flai queue add still approves, and flai queue resume lets the lane pull again in approval order (ADR-0397 §2)",
				lane.Approve, lane.State, lane.Approve, lane.State)})
	}
	if pf := q.Preflight; pf != nil {
		var paths []string
		for _, f := range pf.Findings {
			if !slices.Contains(paths, f.Path) {
				paths = append(paths, f.Path)
			}
		}
		on := "flai serve opens a thread to the operator on it"
		if pf.Thread != "" {
			on = "thread " + pf.Thread
		}
		holds = append(holds, LaneHold{Kind: LaneHoldPreflight, Since: pf.Since.UTC(), Thread: pf.Thread, Paths: paths,
			Text: fmt.Sprintf("the landing's preflight found the main checkout not clean, so the validating lane pulls no story into %s until it is: %s; %s (ADR-0234)",
				lane.State, laneOrNone(strings.Join(paths, ", ")), on)})
	}
	return holds
}

// laneOrNone is s, or "no file named" when it is empty.
func laneOrNone(s string) string {
	if s == "" {
		return "no file named"
	}
	return s
}

// laneLastExits is the last of exits per story, by when it was journalled,
// a later line winning a tie.
func laneLastExits(exits []LaneExit) []LaneExit {
	last := map[string]int{}
	var out []LaneExit
	for _, e := range exits {
		id := workitem.CanonicalID(e.Story)
		if i, ok := last[id]; ok {
			if !e.At.Before(out[i].At) {
				out[i] = e
			}
			continue
		}
		last[id] = len(out)
		out = append(out, e)
	}
	return out
}

// laneEnteredSince reports whether it entered lane, by the lane's name or
// an alias, after at: its exit then is of an earlier entry.
func laneEnteredSince(flow workflow.Workflow, lane workflow.Lane, it *workitem.Item, at time.Time) bool {
	for _, tr := range it.Transitions {
		s, ok := flow.State(tr.To)
		if !ok || s.Name != lane.State {
			continue
		}
		if t, err := time.Parse(workitem.TimeFormat, tr.At); err == nil && t.After(at) {
			return true
		}
	}
	return false
}

// laneLogAsRead is log as log.read takes it for the project at root:
// relative to root below it, ~/ below home, and as it is otherwise; "" for
// none, as the journal's unknown says.
func laneLogAsRead(log, root, home string) string {
	switch {
	case log == laneUnknownLog:
		return ""
	case !filepath.IsAbs(log):
		return log
	}
	if rel, ok := below(filepath.Clean(root), filepath.Clean(log)); ok {
		return rel
	}
	if home != "" {
		if rel, ok := below(filepath.Clean(home), filepath.Clean(log)); ok {
			return "~/" + rel
		}
	}
	return log
}

// laneJournal is every lane.sent_back and lane.returned entry of the
// project at root in the host journal of flai serve's state folder
// serveDir, as LaneExits, in the journal's order. Only the lines that carry
// a lane.* method are decoded. No state folder, or no journal in it, is
// none; a journal that cannot be opened or read is an error, with what was
// read before it. A line that is not an entry, or whose detail is not one
// flai serve writes, is skipped.
func laneJournal(serveDir, root string) ([]LaneExit, error) {
	if serveDir == "" {
		return nil, nil
	}
	path := filepath.Join(serveDir, serveJournalName)
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open flai serve's journal %s to read the validating lane's send-backs: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	root = filepath.Clean(root)
	mark := []byte(laneJournalMark)
	var out []LaneExit
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if !bytes.Contains(line, mark) {
			continue
		}
		var e Entry
		if json.Unmarshal(bytes.ReplaceAll(line, []byte{0}, nil), &e) != nil || filepath.Clean(e.Root) != root {
			continue
		}
		if x, ok := laneExitOf(e); ok {
			out = append(out, x)
		}
	}
	if err := sc.Err(); err != nil {
		return out, fmt.Errorf("read flai serve's journal %s for the validating lane's send-backs: %w", path, err)
	}
	return out, nil
}

// laneExitOf is the exit journal entry e records, when it is a lane.sent_back
// or lane.returned entry whose time and detail read as flai serve writes them.
func laneExitOf(e Entry) (LaneExit, bool) {
	at, err := time.Parse(time.RFC3339, e.At)
	if err != nil {
		return LaneExit{}, false
	}
	x := LaneExit{At: at.UTC(), Detail: e.Detail}
	switch e.Method {
	case laneSentBackMethod:
		m := laneSentBackDetail.FindStringSubmatch(e.Detail)
		if m == nil {
			return LaneExit{}, false
		}
		x.Kind, x.Story, x.Job, x.Cause, x.Step, x.From, x.To, x.Thread, x.Withdrawn, x.Log =
			LaneExitSentBack, m[1], m[2], m[3], m[4], m[5], m[6], m[7], m[9], m[10]
	case laneReturnedMethod:
		m := laneReturnedDetail.FindStringSubmatch(e.Detail)
		if m == nil {
			return LaneExit{}, false
		}
		x.Kind, x.Story, x.Job, x.From, x.To, x.Withdrawn, x.Kept, x.Reason =
			LaneExitReturned, m[1], m[2], m[3], m[4], m[6], m[7], m[8]
	default:
		return LaneExit{}, false
	}
	return x, true
}
