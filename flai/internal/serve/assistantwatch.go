package serve

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	// AssistantChanged is the notification flai serve sends a dashboard when
	// a turn of the operator's assistant starts, adds text to its reply, or
	// ends, with the project, the conversation, and the step: started, text,
	// which carries the assistant's text the turn's log holds so far, or
	// ended (ADR-0374 § 3).
	AssistantChanged = "assistant"
	// turnText is the step of the notification of a turn's reply grown.
	turnText = "text"
	// assistantWatchEvery is how often the assistant's watch looks.
	assistantWatchEvery = time.Second
)

// assistantWatch looks every second at one served project's assistant's
// turns in agents.json and at the log of each that runs, compares them with
// its last look, and tells the dashboard of each turn's start, of its reply
// as it grows, and of its end, wherever the turn was started: in flai serve
// or in a shell (ADR-0374 § 3).
type assistantWatch struct {
	e     Entry
	dir   Dir
	wg    *sync.WaitGroup
	every time.Duration
	// notify tells the dashboard, as the project's client's Notify; nil
	// tells nothing, and the watch does not look.
	notify func(method string, params any) bool

	// last is each conversation's newest turn as the last look saw it, nil
	// before the first look; logs is each running turn's log as last read,
	// by its path, so that a log is read again only once it changed, and
	// then only what was added. Only the watch's own loop reads and writes
	// them.
	last map[string]turnLook
	logs map[string]*turnLog
}

// turnLook is a conversation's newest turn as one look saw it.
type turnLook struct {
	started string
	pid     int
	// runs says the turn had not ended and its process was alive.
	runs bool
	log  string
	// text is the reply last told of the turn, or read of it at the first
	// look.
	text string
}

// turnLog is a turn's log as the watch last read it: the modification time
// and size of its file then, how far its lines were taken, and the
// assistant's text blocks in them, in order.
type turnLog struct {
	mod    time.Time
	size   int64
	off    int64
	blocks []string
}

// assistantNote is one assistant notification to the dashboard.
type assistantNote struct {
	Project      string `json:"project"`
	Conversation string `json:"conversation"`
	Step         string `json:"step"`
	Text         string `json:"text,omitempty"`
}

func newAssistantWatch(d Dir, e Entry, wg *sync.WaitGroup) *assistantWatch {
	return &assistantWatch{e: e, dir: d, wg: wg, every: assistantWatchEvery, logs: map[string]*turnLog{}}
}

// start looks now and then every second in the background until ctx ends,
// once notify is set; with no dashboard to tell it does not look.
func (w *assistantWatch) start(ctx context.Context) {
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

// look reads the project's assistant's turns and the logs of those that
// run, tells the dashboard what changed since the last look, conversation
// by conversation in the order of their ids, and keeps what it read for the
// next. The first look tells nothing.
func (w *assistantWatch) look() {
	if w.notify == nil {
		return
	}
	runs := w.dir.AgentStates()[w.e.Root].Assistant
	ids := slices.Collect(maps.Keys(runs))
	for id := range w.last {
		if _, ok := runs[id]; !ok {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	next := make(map[string]turnLook, len(runs))
	for _, id := range ids {
		prev, seen := w.last[id]
		turn, notes := w.turnChanges(id, prev, seen, runs[id])
		if w.last != nil {
			for _, n := range notes {
				w.notify(AssistantChanged, n)
			}
		}
		if runs[id] != nil {
			next[id] = turn
		}
	}
	running := map[string]bool{}
	for _, t := range next {
		running[t.log] = t.runs
	}
	maps.DeleteFunc(w.logs, func(path string, _ *turnLog) bool { return !running[path] })
	w.last = next
}

// turnChanges is conversation id's newest turn as run records it now, nil
// once its record is gone, and what to tell of it given prev, the turn the
// last look saw, when seen. A turn that ran is told as ended once it no
// longer runs, or another turn or none replaced it, after its reply when its
// log holds more than was told. A turn not seen before is told as started,
// with its reply so far when it has one, and, when it no longer runs, as
// ended too: a turn that failed at once ended between two looks, and the tab
// that sent its message waits to hear so.
func (w *assistantWatch) turnChanges(id string, prev turnLook, seen bool, run *AgentRun) (turnLook, []assistantNote) {
	var turn turnLook
	if run != nil {
		turn = turnLook{started: run.Started, pid: run.PID, runs: run.live() && Alive(run.PID), log: run.Log}
	}
	same := seen && run != nil && prev.started == turn.started && prev.pid == turn.pid
	var notes []assistantNote
	note := func(step, text string) {
		notes = append(notes, assistantNote{Project: w.e.Key, Conversation: id, Step: step, Text: text})
	}
	if prev.runs && (!same || !turn.runs) {
		if text := w.text(prev.log); text != "" && text != prev.text {
			note(turnText, text)
		}
		note(jobEnded, "")
	}
	switch {
	case run == nil:
	case w.last == nil || (same && !turn.runs):
		if turn.runs {
			turn.text = w.text(turn.log)
		}
	case same:
		turn.text = prev.text
		if text := w.text(turn.log); text != "" && text != prev.text {
			turn.text = text
			note(turnText, text)
		}
	default:
		note(jobStarted, "")
		if turn.text = w.text(turn.log); turn.text != "" {
			note(turnText, turn.text)
		}
		if !turn.runs {
			note(jobEnded, "")
		}
	}
	return turn, notes
}

// text is the assistant's text the log at path holds, its text blocks in
// order joined by a blank line: read only as far as it grew since its last
// read, and not again while its modification time and size are as they
// were. A log that cannot be read holds what was last read of it.
func (w *assistantWatch) text(path string) string {
	if path == "" {
		return ""
	}
	l := w.logs[path]
	if l == nil {
		l = &turnLog{}
		w.logs[path] = l
	}
	info, err := os.Stat(path)
	if err != nil || (info.ModTime().Equal(l.mod) && info.Size() == l.size) {
		return strings.Join(l.blocks, "\n\n")
	}
	if info.Size() < l.off {
		// a log written anew: read it from its start
		*l = turnLog{}
	}
	if err := l.read(path); err == nil {
		l.mod, l.size = info.ModTime(), info.Size()
	}
	return strings.Join(l.blocks, "\n\n")
}

// read takes the lines of the log at path beyond l.off, each line whole: a
// last line with no newline is taken only once it parses, else left to the
// next read, as the harness may still be writing it.
func (l *turnLog) read(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Seek(l.off, io.SeekStart); err != nil {
		return err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	for len(data) > 0 {
		line, rest, whole := bytes.Cut(data, []byte("\n"))
		blocks, parsed := assistantTextBlocks(line)
		if !whole && !parsed {
			return nil
		}
		l.blocks = append(l.blocks, blocks...)
		l.off += int64(len(data) - len(rest))
		data = rest
	}
	return nil
}

// assistantTextBlocks are the text blocks of line, a line of a stream-json
// log, when it is the assistant's message, in order; parsed says line is a
// JSON object. A line that is not JSON, and content that is not text, give
// none.
func assistantTextBlocks(line []byte) (blocks []string, parsed bool) {
	line = bytes.TrimSpace(line)
	if len(line) == 0 || line[0] != '{' {
		return nil, false
	}
	var e struct {
		Type    string `json:"type"`
		Message struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &e) != nil {
		return nil, false
	}
	if e.Type != "assistant" {
		return nil, true
	}
	for _, c := range e.Message.Content {
		if c.Type == "text" && c.Text != "" {
			blocks = append(blocks, c.Text)
		}
	}
	return blocks, true
}
