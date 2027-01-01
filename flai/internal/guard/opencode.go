package guard

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

// OpenCode is the harness name of OpenCode, whose plugin flai-guard.js, in
// .opencode/plugins, runs flai guard --harness opencode on each call (S-0407).
const OpenCode = "opencode"

// OpenCodeRefuses is the exit status with which flai guard refuses an
// OpenCode call: the plugin throws with the guard's standard error, which
// OpenCode hands back to the model as the tool's error.
const OpenCodeRefuses = 2

// The events the OpenCode plugin hands the guard: a tool call before it runs,
// a session created, and a tool call after it ran. An input that names no
// event is a tool call.
const (
	OpenCodeToolBefore     = "tool.execute.before"
	OpenCodeSessionCreated = "session.created"
	OpenCodeToolAfter      = "tool.execute.after"
)

// OpenCodeMCPPrefix starts the name of each of flai's MCP tools as OpenCode
// knows them, from a server named flai: <server>_<tool>, so flai_inbox.
const OpenCodeMCPPrefix = "flai_"

// openCodeTask is OpenCode's Task tool, which runs a sub-agent in a child
// session and returns when it ends.
const openCodeTask = "task"

// openCodeFileWrites are OpenCode's tools that write the file their filePath
// names; apply_patch writes each file its patchText names.
var openCodeFileWrites = []string{"edit", "write", "multiedit"}

// openCodePatches are OpenCode's tools that write the files a patch names.
var openCodePatches = []string{"apply_patch", "patch"}

// OpenCodeInput is what the plugin hands flai guard on standard input, one
// JSON object per call: the Event, the Tool and its Args, the SessionID the
// call is made in, its CallID, and Session, the session the event is about,
// as OpenCode's client reads it: the caller's for a tool call, the session
// made for session.created, and the sub-agent's child session for a task's
// tool.execute.after. A session whose ParentID is set is a sub-agent's: the
// Task tool runs a sub-agent in a child session of its caller's
// (agent-adapters.md § Read from the source at v1.19.5).
type OpenCodeInput struct {
	Event     string          `json:"event"`
	Tool      string          `json:"tool"`
	SessionID string          `json:"sessionID"`
	CallID    string          `json:"callID"`
	Args      json.RawMessage `json:"args"`
	Session   OpenCodeSession `json:"session"`
}

// OpenCodeSession is the part of an OpenCode session the guard reads: its
// ID, its parent's, and the name of the agent it runs.
type OpenCodeSession struct {
	ID       string `json:"id"`
	ParentID string `json:"parentID"`
	Agent    string `json:"agent"`
}

// openCodeArgs is the part of an OpenCode tool's arguments the guard reads
// beside a flai tool's Args and the edits editsIn reads: bash's command, the
// file edit and write change, the content write gives its file, and
// apply_patch's patch.
type openCodeArgs struct {
	Command   string `json:"command"`
	FilePath  string `json:"filePath"`
	Content   string `json:"content"`
	PatchText string `json:"patchText"`
}

// openCodeWhole is OpenCode's tool that replaces its file whole with the
// content it gives.
const openCodeWhole = "write"

// openCode is OpenCode's Reader.
type openCode struct{}

// Read reads the OpenCode plugin's input: a session.created whose session has
// a parent is a sub-agent starting in the parent's session, a task's
// tool.execute.after the sub-agent of its child session stopping, and a
// tool.execute.before, or an input naming no event, a tool call in g's role
// and story. Any other input is a call the guard holds no rule on.
func (openCode) Read(data []byte, g Guard) (Hook, error) {
	var in OpenCodeInput
	if err := json.Unmarshal(data, &in); err != nil {
		return Hook{}, err
	}
	switch in.Event {
	case "", OpenCodeToolBefore:
		return g.openCodeCall(in)
	case OpenCodeSessionCreated:
		if in.Session.ParentID != "" {
			return Hook{SubAgent: &SubAgentChange{Session: in.Session.ParentID, ID: in.Session.ID, Type: in.Session.Agent}}, nil
		}
	case OpenCodeToolAfter:
		if in.Tool == openCodeTask && in.Session.ID != "" {
			return Hook{SubAgent: &SubAgentChange{Session: in.Session.ParentID, ID: in.Session.ID, Type: in.Session.Agent, Stopped: true}}, nil
		}
	}
	return Hook{Call: Call{Session: in.SessionID, Role: g.Role, Story: g.Story, Name: in.Tool}}, nil
}

// openCodeCall is the Call in makes, in g's role and story: bash runs a
// command line, edit, write, and multiedit write their filePath, edit and
// multiedit with their edits, apply_patch writes each file its patch names,
// with what the patch does to it, the first as Call and the rest in Also,
// and a tool of OpenCodeMCPPrefix is a flai tool; a call from a session with
// a parent is a sub-agent's.
func (g Guard) openCodeCall(in OpenCodeInput) (Hook, error) {
	c := Call{Session: in.SessionID, Role: g.Role, Story: g.Story, Name: in.Tool}
	if in.Session.ParentID != "" {
		c.Subagent, c.Agent = true, in.Session.Agent
	}
	args := in.Args
	if len(args) == 0 || string(args) == "null" {
		args = json.RawMessage("{}")
	}
	tool, flai := strings.CutPrefix(in.Tool, OpenCodeMCPPrefix)
	if flai {
		var input Input
		if err := json.Unmarshal(args, &input); err != nil {
			return Hook{}, fmt.Errorf("reading the arguments of %s: %w", in.Tool, err)
		}
		c.Kind, c.Tool, c.Args = FlaiTool, tool, input.Args
		return Hook{Call: c}, nil
	}
	var a openCodeArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return Hook{}, fmt.Errorf("reading the arguments of %s: %w", in.Tool, err)
	}
	switch {
	case in.Tool == "bash":
		c.Kind, c.Command = Shell, a.Command
	case slices.Contains(openCodeFileWrites, in.Tool):
		c.Kind, c.Path = FileWrite, a.FilePath
		if in.Tool == openCodeWhole {
			c.Whole, c.Content = true, a.Content
		} else {
			c.Edits = editsIn(args, "oldString", "newString", "replaceAll")
		}
	case slices.Contains(openCodePatches, in.Tool):
		c.Kind = FileWrite
		h := Hook{Call: c}
		for i, f := range patchedFiles(a.PatchText) {
			one := c
			one.Path, one.From, one.Edits = f.path, f.from, f.edits
			if i == 0 {
				h.Call = one
			} else {
				h.Also = append(h.Also, one)
			}
		}
		return h, nil
	}
	return Hook{Call: c}, nil
}

// The markers that start the lines of an OpenCode patch that name a file it
// adds, changes, deletes, or moves the changed file to.
const (
	patchAdd    = "*** Add File: "
	patchUpdate = "*** Update File: "
	patchDelete = "*** Delete File: "
	patchMove   = "*** Move to: "
)

// PatchPaths are the files an OpenCode apply_patch patch names, in the order
// it names them, each once.
func PatchPaths(patch string) []string {
	var paths []string
	for _, f := range patchedFiles(patch) {
		paths = append(paths, f.path)
	}
	return paths
}

// patchedFile is a file a patch names and what it does to it: the edits, in
// order, of its own text or, when the patch moves the file from there, of
// from's.
type patchedFile struct {
	path, from string
	edits      []TextEdit
}

// patchedFiles are the files an OpenCode patch names, in the order it names
// them, each once (S-1135). A file it adds takes its text whole, one it
// deletes, or moves away, is left with none, and each part of an update, a
// run of lines after an @@, puts its context and its + lines where its context
// and its - lines stand, or its + lines at the end when it has no others.
func patchedFiles(patch string) []patchedFile {
	var out []patchedFile
	at, adds := -1, false
	var old, next []string
	changes := false
	edit := func(e TextEdit) { out[at].edits = append(out[at].edits, e) }
	flush := func() {
		switch text := strings.Join(next, "\n"); {
		case at < 0:
		case adds:
			edit(TextEdit{New: text + "\n"})
		case changes && len(old) == 0:
			edit(TextEdit{New: text, End: true})
		case changes:
			edit(TextEdit{Old: strings.Join(old, "\n"), New: text})
		}
		old, next, changes, adds = nil, nil, false, false
	}
	// names is the file a line with the marker names, which the lines after it
	// are about
	names := func(line, marker string) bool {
		p, ok := strings.CutPrefix(line, marker)
		if p = strings.TrimSpace(p); !ok || p == "" {
			return false
		}
		flush()
		if at = slices.IndexFunc(out, func(f patchedFile) bool { return f.path == p }); at < 0 {
			at, out = len(out), append(out, patchedFile{path: p})
		}
		return true
	}
	for line := range strings.Lines(patch) {
		line = strings.TrimRight(line, "\r\n")
		moved := at
		switch {
		case names(line, patchAdd):
			adds = true
		case names(line, patchUpdate):
		case names(line, patchDelete):
			edit(TextEdit{})
		case names(line, patchMove):
			if moved >= 0 && moved != at {
				from := &out[moved]
				out[at].from, out[at].edits = from.from, slices.Clone(from.edits)
				if out[at].from == "" {
					out[at].from = from.path
				}
				from.edits = append(from.edits, TextEdit{})
			}
		case strings.HasPrefix(line, "***"), strings.HasPrefix(line, "@@"):
			flush()
		case strings.HasPrefix(line, "+"):
			next, changes = append(next, line[1:]), true
		case strings.HasPrefix(line, "-"):
			old, changes = append(old, line[1:]), true
		case !adds:
			line = strings.TrimPrefix(line, " ")
			old, next = append(old, line), append(next, line)
		}
	}
	flush()
	return out
}

// Answer refuses a denied call with OpenCodeRefuses and its reason on
// stderr, which the plugin throws with, and passes any other with exit 0 and
// nothing on stderr: an Ask goes on to OpenCode's own permission rules, the
// deny rules flai gives it (ADR-0260), since the guard does not yet hold a
// call to ask on OpenCode.
func (openCode) Answer(v Verdict, stderr io.Writer) int {
	if v.Outcome != Deny {
		return 0
	}
	fmt.Fprintln(stderr, v.Reason)
	return OpenCodeRefuses
}
