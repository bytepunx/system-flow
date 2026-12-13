package serve

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// goneTurnPID is a process that is not running.
const goneTurnPID = 999999999

// assistantWatchLab is a serve dir with one project, whose assistant's
// turns a test records and whose watch's notifications it keeps, each as a
// line.
type assistantWatchLab struct {
	t     *testing.T
	dir   Dir
	root  string
	w     *assistantWatch
	notes []string
}

func newAssistantWatchLab(t *testing.T) *assistantWatchLab {
	t.Helper()
	lab := &assistantWatchLab{t: t, dir: Dir(t.TempDir()), root: filepath.Join(t.TempDir(), "p")}
	lab.w = newAssistantWatch(lab.dir, Entry{Key: "p", Name: "p", Root: lab.root}, &sync.WaitGroup{})
	lab.w.notify = func(method string, params any) bool {
		n, ok := params.(assistantNote)
		if method != AssistantChanged || !ok {
			t.Errorf("told %s with %#v, want %s with an assistantNote", method, params, AssistantChanged)
			return true
		}
		if n.Project != "p" {
			t.Errorf("told %+v naming the project %q, want p", n, n.Project)
		}
		line := n.Conversation + " " + n.Step
		if n.Text != "" {
			line += " " + n.Text
		}
		lab.notes = append(lab.notes, line)
		return true
	}
	return lab
}

// turn records conversation's newest turn, started at started, with pid,
// ended when ended, and its log.
func (lab *assistantWatchLab) turn(conversation, started string, pid int, ended bool, log string) {
	lab.dir.updateAgent(lab.root, func(s *AgentState) {
		if s.Assistant == nil {
			s.Assistant = map[string]*AgentRun{}
		}
		r := &AgentRun{Agent: assistantName + "-" + conversation, Conversation: conversation, PID: pid, Started: started, Log: log}
		if ended {
			r.Ended = started
		}
		s.Assistant[conversation] = r
	})
}

// forget removes conversation's turn, as deleting the conversation does.
func (lab *assistantWatchLab) forget(conversation string) {
	lab.dir.updateAgent(lab.root, func(s *AgentState) { delete(s.Assistant, conversation) })
}

// log writes lines as the log name, its modification time moved on so the
// watch sees it change whatever the clock's granularity, and gives its path.
// A log grows as the harness appends to it: each write of the same log
// repeats the lines written before.
func (lab *assistantWatchLab) log(name string, lines ...string) string {
	lab.t.Helper()
	path := filepath.Join(string(lab.dir), name)
	data := strings.Join(lines, "\n")
	if len(lines) > 0 {
		data += "\n"
	}
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		lab.t.Fatal(err)
	}
	at := time.Now().Add(time.Duration(len(data)) * time.Second)
	if err := os.Chtimes(path, at, at); err != nil {
		lab.t.Fatal(err)
	}
	return path
}

// look looks and gives what the look told.
func (lab *assistantWatchLab) look() []string {
	lab.notes = nil
	lab.w.look()
	return lab.notes
}

// said is a stream-json line of the assistant's message with texts as its
// text blocks and a tool use between them.
func said(t *testing.T, texts ...string) string {
	t.Helper()
	content := []map[string]any{}
	for i, text := range texts {
		if i > 0 {
			content = append(content, map[string]any{"type": "tool_use", "id": "t", "name": "Read", "input": map[string]any{}})
		}
		content = append(content, map[string]any{"type": "text", "text": text})
	}
	data, err := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{"role": "assistant", "content": content}})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const turnInit = `{"type":"system","subtype":"init","session_id":"s-1"}`

// ADR-0374 § 3: a turn is told as it starts, its reply each time its log
// holds more of it, and its end; a look at a log that did not grow tells
// nothing.
func TestTheAssistantWatchTellsATurnsStartItsGrowingReplyAndItsEnd(t *testing.T) {
	t.Parallel()
	lab := newAssistantWatchLab(t)
	sameLines(t, lab.look(), nil)
	log := lab.log("c1.log", turnInit)
	lab.turn("c1", "2026-12-12T10:00:00Z", os.Getpid(), false, log)
	sameLines(t, lab.look(), []string{"c1 started"})
	lab.log("c1.log", turnInit, said(t, "Looking."))
	sameLines(t, lab.look(), []string{"c1 text Looking."})
	sameLines(t, lab.look(), nil)
	lab.log("c1.log", turnInit, said(t, "Looking."), `{"type":"user","message":{"content":[{"type":"tool_result","content":"x"}]}}`)
	sameLines(t, lab.look(), nil)
	lab.log("c1.log", turnInit, said(t, "Looking."), `{"type":"user","message":{"content":[{"type":"tool_result","content":"x"}]}}`, said(t, "Found it.", "Done."))
	sameLines(t, lab.look(), []string{"c1 text Looking.\n\nFound it.\n\nDone."})
	lab.turn("c1", "2026-12-12T10:00:00Z", os.Getpid(), true, log)
	sameLines(t, lab.look(), []string{"c1 ended"})
	sameLines(t, lab.look(), nil)
}

// A turn whose process died with no end recorded has ended; the reply its
// log gained since the last look is told before its end.
func TestTheAssistantWatchTellsATurnWhoseProcessDiedAsEndedAfterItsLastText(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("the turn's stand-in is sleep")
	}
	// a session of its own, as the launcher gives a turn, so that no other
	// test that stops a process group stops it
	cmd := exec.Command("sleep", "60")
	Detach(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	lab := newAssistantWatchLab(t)
	log := lab.log("c1.log", turnInit)
	lab.turn("c1", "2026-12-12T10:00:00Z", cmd.Process.Pid, false, log)
	lab.look()
	lab.log("c1.log", turnInit, said(t, "First."))
	sameLines(t, lab.look(), []string{"c1 text First."})
	lab.log("c1.log", turnInit, said(t, "First."), said(t, "Last words."))
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	sameLines(t, lab.look(), []string{"c1 text First.\n\nLast words.", "c1 ended"})
	sameLines(t, lab.look(), nil)
}

// A turn seen ended at the first look is told nothing of; one that started
// and ended between two looks, as a turn that failed at once, is told as
// started, its reply, and ended, so that the tab that sent its message
// hears it ended; a new turn after an ended one is a new start.
func TestTheAssistantWatchTellsATurnSeenOnlyEndedOnlyWhenItIsNew(t *testing.T) {
	t.Parallel()
	lab := newAssistantWatchLab(t)
	lab.turn("c1", "2026-12-12T09:00:00Z", goneTurnPID, true, lab.log("c1-a.log", turnInit, said(t, "Old.")))
	sameLines(t, lab.look(), nil)
	sameLines(t, lab.look(), nil)
	lab.turn("c1", "2026-12-12T10:00:00Z", goneTurnPID, true, lab.log("c1-b.log", turnInit, said(t, "Quick.")))
	lab.turn("c2", "2026-12-12T10:00:00Z", 0, true, "")
	sameLines(t, lab.look(), []string{"c1 started", "c1 text Quick.", "c1 ended", "c2 started", "c2 ended"})
	lab.turn("c1", "2026-12-12T10:01:00Z", os.Getpid(), false, lab.log("c1-c.log", turnInit))
	sameLines(t, lab.look(), []string{"c1 started"})
	lab.forget("c1")
	sameLines(t, lab.look(), []string{"c1 ended"})
	sameLines(t, lab.look(), nil)
}

// A line of the log that is not JSON is skipped, and so is a last line the
// harness is still writing, until it is whole.
func TestTheAssistantWatchSkipsALogLineThatIsNotJSON(t *testing.T) {
	t.Parallel()
	lab := newAssistantWatchLab(t)
	lab.look()
	log := lab.log("c1.log", "the harness says hello", turnInit, said(t, "One."), "{not json")
	lab.turn("c1", "2026-12-12T10:00:00Z", os.Getpid(), false, log)
	sameLines(t, lab.look(), []string{"c1 started", "c1 text One."})
	partial := said(t, "Two.")
	data := "the harness says hello\n" + turnInit + "\n" + said(t, "One.") + "\n{not json\n" + partial[:len(partial)/2]
	if err := os.WriteFile(log, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	sameLines(t, lab.look(), nil)
	lab.log("c1.log", "the harness says hello", turnInit, said(t, "One."), "{not json", partial)
	sameLines(t, lab.look(), []string{"c1 text One.\n\nTwo."})
}

// With no dashboard to tell the watch does not look.
func TestTheAssistantWatchDoesNotLookWithNoDashboard(t *testing.T) {
	t.Parallel()
	lab := newAssistantWatchLab(t)
	lab.w.notify = nil
	lab.turn("c1", "2026-12-12T10:00:00Z", os.Getpid(), false, "")
	lab.w.look()
	if lab.w.last != nil {
		t.Errorf("the watch looked with no dashboard: %v", lab.w.last)
	}
}
