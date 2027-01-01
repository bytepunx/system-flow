package guard

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// waitsOnSubAgents ends the refusal of a story's agent's wait_for_events: why
// it would not return, and how to wait instead.
const waitsOnSubAgents = "wait_for_events reports work items and threads, not sub-agents, so it would run to its timeout. Wait for a sub-agent by launching it with the Agent tool's run_in_background set to false, so that its result comes back as the tool's result; launch a layer's sub-agents in one message, each so. Use wait_for_events only for a thread awaiting the designer or the verified event of the story's close-out job (delegation.md)."

// wait says why a story's agent's own call is refused, or "" when it is not
// (S-0285): wait_for_events while a sub-agent of its session runs, unless a
// thread on its story or one of its tasks is open, so that it waits on the
// designer, whose answer the call returns on.
func (g Guard) wait(c Call) string {
	if c.Story == "" || c.Kind != FlaiTool || c.Tool != "wait_for_events" || g.Running == nil {
		return ""
	}
	running, err := g.Running()
	if err != nil || len(running) == 0 {
		return ""
	}
	if g.ThreadOpen != nil {
		if open, err := g.ThreadOpen(); err != nil || open {
			return ""
		}
	}
	names := make([]string, len(running))
	for i, s := range running {
		who := s.Type
		if who == "" {
			who = "unnamed"
		}
		names[i] = fmt.Sprintf("%s %s", who, s.ID)
	}
	return fmt.Sprintf("the story's agent cannot call wait_for_events while its sub-agents run (%s) and no thread on %s awaits the designer: %s", strings.Join(names, ", "), c.Story, waitsOnSubAgents)
}

// orchestrate words the refusal of the orchestrator's own call that its role
// file refuses as the orchestrator was refused under its permissions before
// the file held it, naming the call and the permission that would allow it,
// or is the zero Verdict when that rule allows the call.
func (g Guard) orchestrate(c Call) Verdict {
	switch c.Kind {
	case FileWrite:
		call := strings.TrimSpace(c.Name + " " + c.Path)
		return refusedOrchestrator(call, "use "+c.Name, nevers("it acts through flai and never edits a file"), "")
	case FlaiTool:
		tool, in := c.Tool, c.Args
		call, what := strings.Join(strings.Fields(tool+" "+in.ID+" "+in.To), " "), "call "+tool
		var needs, never string
		switch {
		case slices.Contains(MCPReads, tool), slices.Contains(MCPOrchestrates, tool):
			return Verdict{}
		case tool == "thread_reply", tool == "thread_resolve":
			tc := threadCall{verb: strings.TrimPrefix(tool, "thread_"), id: in.ID, recommendation: in.Recommendation, sourced: cites(in.Source)}
			why, permit := g.thread(tc)
			if why == "" {
				return Verdict{}
			}
			if tc.recommendation {
				call += " recommendation"
			}
			if tc.sourced {
				call += " source " + strings.TrimSpace(in.Source)
			}
			return refusedOrchestrator(call, threadDoes(tc), why, permit)
		case tool == "plan":
			what = "plan " + in.ID
			switch {
			case isEpic(in.ID):
				needs = manifest.PermitPlanBacklogEpics
			case isStory(in.ID):
				needs = manifest.PermitPlanBacklogStories
			default:
				never = plansCandidates
			}
		case tool == "item_edit":
			what = "edit " + in.ID
			switch {
			case finalizesDraft(in):
				what, needs = "finalize "+in.ID, manifest.PermitFinalizeDrafts
			case setsCostInputs(in):
				what, needs = "give "+in.ID+" cost of delay inputs", costNeeds(in.ID, g.Permissions)
			default:
				never = editsMCP
			}
		case tool == "item_move":
			what = fmt.Sprintf("move %s to %s", in.ID, in.To)
			switch w := g.flow(); {
			case commits(w, in.To):
				needs = manifest.PermitPromoteToReady
			case w.Kind(in.To) == workflow.KindAccepted:
				never = acceptsWithFlai
			default:
				never = "it moves an item to ready and no further"
			}
		case tool == ReleasePublish:
			what, needs = "publish a release", manifest.PermitPublish
		case tool == QueueAdd:
			call = strings.TrimSpace(tool + " " + in.Story)
			what, needs = strings.TrimSpace("enqueue "+in.Story), manifest.PermitAcceptReviews
		case tool == Accept:
			call = strings.TrimSpace(tool + " " + in.Story)
			what, needs = strings.TrimSpace("accept "+in.Story), manifest.PermitAcceptReviews
		case tool == Resolve:
			call = strings.TrimSpace(tool + " " + in.Story)
			what, needs = strings.TrimSpace("ask for the rebase and resolve of "+in.Story), manifest.PermitAcceptReviews
		case tool == SubprojectEdit:
			// it uses flai subproject --autocommit instead, which commits
			// the change on main; the tool is held to the same permission
			// all the same (ADR-0195)
			what, needs = "edit sub-projects", manifest.PermitEditSubprojects
		default:
			never = "of flai's tools that write, it calls only thread_open and activity_log, thread_reply and thread_resolve as the thread allows, and those its permissions allow"
		}
		switch {
		case never != "":
			return refusedOrchestrator(call, what, nevers(never), "")
		case !g.Permissions.Allows(needs):
			return refusedOrchestrator(call, what, off(needs), needs)
		}
	case Shell:
		r := g.orchestration()
		for _, words := range arguments(c.Command) {
			if why, needs := g.refuse(words, r); why != "" {
				call := strings.Join(words, " ")
				return refusedOrchestrator(call, fmt.Sprintf("run %q", call), why, needs)
			}
		}
	}
	return Verdict{}
}

// refusedOrchestrator is the orchestrator's refusal of call, said as what,
// for why; needs is the permission that would allow it, "" when none would.
func refusedOrchestrator(call, what, why, needs string) Verdict {
	v := Verdict{Outcome: Deny, Call: call, Reason: fmt.Sprintf("the orchestrator cannot %s: %s. %s", what, why, askOperator)}
	if needs != "" {
		v.Needs = "orchestration.permissions." + needs
	}
	return v
}

// off says the orchestrator is refused a call for want of the permission
// needs.
func off(needs string) string {
	return "it needs orchestration.permissions." + needs + ", which is off"
}

// nevers says the orchestrator never makes a call, whatever its
// permissions, for why.
func nevers(why string) string {
	return "the orchestrator never does it, whatever its permissions: " + why
}

// plan words the refusal of the planner's own call that its role file
// refuses as the planner was refused before the file held it, or is "" when
// that rule allows the call.
func (g Guard) plan(c Call) string {
	switch c.Kind {
	case FileWrite:
		return fmt.Sprintf("the planner cannot use %s: %s", c.Name, planner)
	case FlaiTool:
		switch tool, in := c.Tool, c.Args; {
		case tool == "item_new" && in.Type == "story" && !in.Draft:
			return fmt.Sprintf("the planner cannot create a story that is not a draft: %s; %s", drafts, planner)
		case slices.Contains(MCPReads, tool), slices.Contains(MCPPlans, tool):
			return ""
		case tool == "item_move" && initial(g.flow(), in.To):
			return ""
		case tool == "item_move":
			return fmt.Sprintf("the planner cannot move %s to %s: %s", in.ID, in.To, planner)
		}
		return fmt.Sprintf("the planner cannot call %s: %s", c.Tool, planner)
	case Shell:
		for _, words := range arguments(c.Command) {
			if why, _ := g.refuse(words, g.planning()); why != "" {
				return fmt.Sprintf("the planner cannot run %q: %s; %s", strings.Join(words, " "), why, planner)
			}
		}
	}
	return ""
}

// analyze words the refusal of the analyzer's own call that its role file
// refuses as the analyzer was refused before the file held it (S-0223), or
// is "" when that rule allows the call.
func (g Guard) analyze(c Call) string {
	switch c.Kind {
	case FileWrite:
		if g.inReports(c.Path) {
			return ""
		}
		folder := "the design folder's analysis/"
		if g.Reports != "" {
			folder = strings.TrimSuffix(g.Reports, "/") + "/"
		}
		return fmt.Sprintf("the analyzer cannot use %s on %s: it edits only its report and the index, under %s; %s", c.Name, cmp.Or(c.Path, "no file"), folder, analyzer)
	case FlaiTool:
		switch {
		case slices.Contains(MCPReads, c.Tool), slices.Contains(MCPAnalyzes, c.Tool):
			return ""
		case slices.Contains(itemWrites, c.Tool):
			return fmt.Sprintf("the analyzer cannot call %s: %s; %s", c.Tool, authorsNoStories, analyzer)
		}
		return fmt.Sprintf("the analyzer cannot call %s: %s", c.Tool, analyzer)
	case Shell:
		for _, words := range arguments(c.Command) {
			if why, _ := g.refuse(words, analyzing); why != "" {
				return fmt.Sprintf("the analyzer cannot run %q: %s; %s", strings.Join(words, " "), why, analyzer)
			}
		}
	}
	return ""
}

// curate words the refusal of the curator's own call that its role file
// refuses as the curator was refused before the file held it (S-0431,
// ADR-0196), or is "" when that rule allows the call.
func (g Guard) curate(c Call) string {
	switch c.Kind {
	case FileWrite:
		return fmt.Sprintf("the curator cannot use %s on %s: %s", c.Name, cmp.Or(c.Path, "no file"), curator)
	case FlaiTool:
		if slices.Contains(MCPReads, c.Tool) || slices.Contains(MCPCurates, c.Tool) {
			return ""
		}
		return fmt.Sprintf("the curator cannot call %s: %s", c.Tool, curator)
	case Shell:
		for _, words := range arguments(c.Command) {
			if why, _ := g.refuse(words, curating); why != "" {
				return fmt.Sprintf("the curator cannot run %q: %s; %s", strings.Join(words, " "), why, curator)
			}
		}
	}
	return ""
}

// inReports says whether file, as a FileWrite call names it, is under the
// reports folder, as under says.
func (g Guard) inReports(file string) bool { return g.under(g.Reports, file) }

// under says whether file, as a FileWrite call names it, is under dir, a
// folder relative to Root and slash separated: taken from Root when it is
// relative, cleaned, and with the symbolic links along the part of it that
// exists resolved, as the folder's are, so that neither .. nor a link leads
// out of it. The folder itself is not under it, and with Root, dir, or file
// "" nothing is.
func (g Guard) under(dir, file string) bool {
	if g.Root == "" || dir == "" || file == "" {
		return false
	}
	if !filepath.IsAbs(file) {
		file = filepath.Join(g.Root, file)
	}
	return inside(resolved(filepath.Join(g.Root, filepath.FromSlash(dir))), resolved(filepath.Clean(file)))
}

// inside says whether file is below folder, and not folder itself, both
// absolute and with their links resolved.
func inside(folder, file string) bool {
	rel, err := filepath.Rel(folder, file)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// resolved is where the absolute path p leads, as follow says, or p itself
// when a link in it cannot be followed, through which nothing can be written.
func resolved(p string) string {
	if at, ok := follow(p); ok {
		return at
	}
	return filepath.Clean(p)
}

var (
	assignment = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	subcommand = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	shellFlags = regexp.MustCompile(`^-[a-zA-Z]*c[a-zA-Z]*$`)
)

// refuse says why r refuses one simple command, and the permission that
// would allow it, or "" when it does not. It does not trust the first word
// to be the program: wrappers such as env, sudo, timeout, xargs, and find
// -exec put it further along, so every word is looked at. A word is git run
// with a subcommand when a plain word follows it after git's own flags, and
// flai run with one when one of its commands follows; a shell given -c, or
// eval, has its script checked too. The words after flai run with one of
// its commands are flai's arguments, not programs, so they are not looked at
// (I-0426), up to a word find -exec ends at, ; or +; but those of flai
// kluster exec, which runs the command it is given, are. A word is npm, pnpm,
// or yarn run with a command as npmCommands finds it. Rules that hold an
// agent to a role refuse a command whose program word still holds an
// expansion, as unreadProgram finds it (ADR-0361). The script of a file a
// shell runs, as given judges it, is checked too.
func (g Guard) refuse(words []string, r rules) (why, needs string) {
	return g.refuseIn(words, r, 0)
}

// refuseIn is refuse of a command depth script files deep.
func (g Guard) refuseIn(words []string, r rules, depth int) (why, needs string) {
	if r.role {
		if w := unreadProgram(words); w != "" {
			return fmt.Sprintf("its program, %s, is a word the shell expands as it runs, so the guard cannot tell what it runs (ADR-0361); write the program out by its name or path", w), ""
		}
	}
	if why, needs := g.given(words, r, depth); why != "" {
		return why, needs
	}
	for i := 0; i < len(words); i++ {
		w := words[i]
		if assignment.MatchString(w) {
			continue
		}
		rest := words[i+1:]
		switch base := path.Base(w); {
		case slices.Contains(shells, base):
			if text, ok := commandScript(rest); ok {
				if _, why, needs := g.script(text, r, depth); why != "" {
					return why, needs
				}
			}
		case base == "eval":
			if _, why, needs := g.script(strings.Join(rest, " "), r, depth); why != "" {
				return why, needs
			}
		case base == "flai", base == "flai.sh":
			cmd, sub, args := g.flaiWords(rest)
			if !slices.Contains(g.Commands, cmd) || g.asksForHelp(cmd, args) {
				continue
			}
			if why, needs := r.flai(cmd, sub, args); why != "" {
				return why, needs
			}
			if cmd != "kluster" || sub != "exec" {
				i += flaiArguments(rest)
			}
		case base == "git":
			cmd, args := gitSubcommand(rest)
			// git takes an alias of any name, which the line may make with -c
			unread := !subcommand.MatchString(cmd) && (cmd != "" || !gitAsked(words[:i], rest))
			if r.gitWords && (strings.ContainsAny(cmd, "$`") || unread && i == programAt(words)) {
				return "git's command is not a word the guard can read, so the guard cannot tell what git does; write it out", ""
			}
			if r.git == nil || !subcommand.MatchString(cmd) || slices.Contains(gitReads, cmd) || gitListsOnly(cmd, args) {
				continue
			}
			if why, needs := r.git(cmd, words, i); why != "" {
				return why, needs
			}
		default:
			manager := packageManager(w)
			if manager == "" || r.npm == nil {
				continue
			}
			if why, needs := r.npm(manager, words, i); why != "" {
				return why, needs
			}
			if len(rest) > 0 && slices.Contains(npmReads, rest[0]) {
				i += flaiArguments(rest)
			}
		}
	}
	return "", ""
}

// reservedWords are the shell's reserved words that may stand before a
// simple command's program in the words parse gives it, as do in do echo $f
// or then in then git status.
var reservedWords = []string{"!", "do", "elif", "else", "if", "then", "until", "while"}

// unreadProgram is the program word of a simple command when it holds an
// expansion, a $ or a backtick, that the line does not substitute, or "": the
// first word past the reserved words of reservedWords, assignments, and the
// programs of wrappers, which run the next word, with their flags and their
// own operands, as programAt finds it.
func unreadProgram(words []string) string {
	if i := programAt(words); i < len(words) && strings.ContainsAny(words[i], "$`") {
		return words[i]
	}
	return ""
}

// flaiArguments is the number of words after flai, or after npm and one of
// npmReads, that are its arguments:
// those before the first ; or +, which end find -exec's command, or all.
func flaiArguments(rest []string) int {
	if end := slices.IndexFunc(rest, func(w string) bool { return w == ";" || w == "+" }); end >= 0 {
		return end
	}
	return len(rest)
}

// script checks each simple command of a script a shell is given, depth
// script files deep, against r: the first it refuses, why, and the
// permission that would allow it.
func (g Guard) script(text string, r rules, depth int) (refused []string, why, needs string) {
	if r.enters != nil {
		r.enters(text)
	}
	for _, c := range arguments(text) {
		if why, needs := g.refuseIn(c, r, depth); why != "" {
			return c, why, needs
		}
	}
	return nil, "", ""
}

// scriptLimit is the size of the largest script file the guard reads, and
// scriptDepth how many script files deep it reads one that runs another
// (ADR-0361).
const (
	scriptLimit = 64 << 10
	scriptDepth = 8
)

// errNotRegular says a script file is not a regular file, such as a pipe or
// a terminal, which the guard does not open.
var errNotRegular = errors.New("is not a regular file")

// given judges the script a simple command runs from a file, depth script
// files deep, as script judges a shell's -c (ADR-0361): the file a shell's
// first operand names, as shellScript finds it, and the one source or .
// names, as fileScript reads them; and its program, when that is a path
// holding a /, as runScript reads it. The file another interpreter runs, as
// interpreted finds it, is refused while r refuses script files, and is not
// read: the guard reads a shell's commands alone (S-0972).
func (g Guard) given(words []string, r rules, depth int) (why, needs string) {
	if r.script != nil {
		// a script a command in a namespace runs is one too
		if ran, ok := klusterExecCommand(words); ok && len(ran) > 0 {
			return g.given(ran, r, depth)
		}
	}
	i := programAt(words)
	if i == len(words) {
		return "", ""
	}
	w, rest := words[i], words[i+1:]
	if file, _ := interpreted(words[i:]); file != "" {
		if why, needs := g.scriptRefused(file, r); why != "" {
			return why, needs
		}
	}
	switch {
	case slices.Contains(shells, path.Base(w)):
		if at, _ := shellScript(rest); at >= 0 {
			return g.fileScript(rest[at], r, depth)
		}
	case w == "source" || w == ".":
		if len(rest) > 0 {
			return g.fileScript(rest[0], r, depth)
		}
	case strings.Contains(w, "/"):
		return g.runScript(w, r, depth)
	}
	return "", ""
}

// fileScript judges the script file name a shell is given, read relative to
// the working directory: each of its commands against r, and, under a role's
// rules, a file it cannot read, one that does not exist, is not a regular
// file, or is over scriptLimit, or a program's output, which parse names as
// <(program). A script the project tracks under its scripts/ folder, as
// ProjectScript says, passes.
func (g Guard) fileScript(name string, r rules, depth int) (why, needs string) {
	if why, needs := g.scriptRefused(name, r); why != "" {
		return why, needs
	}
	if strings.HasPrefix(name, "<(") {
		if r.role {
			return unreadScript(name, "is another program's output"), ""
		}
		return "", ""
	}
	data, err := g.readScript(name)
	return g.judgeScript(name, data, err, r, depth)
}

// scriptRefused says why r refuses the script file name, whatever it runs,
// and the setting that would allow it; both "" when it refuses none, or for
// the project's own scripts/flai.sh, whose words are judged as flai's.
func (g Guard) scriptRefused(name string, r rules) (why, needs string) {
	if r.script == nil || g.flaiScript(name) {
		return "", ""
	}
	return r.script()
}

// runScript judges the file a command runs as its program, name, when it
// exists and its first line is a #! naming a shell, as fileScript does; any
// other file, or one that does not exist, is not read and passes, save that
// rules with a script refuse one that does not exist, and one whose #! names
// another interpreter (S-0972), too.
func (g Guard) runScript(name string, r rules, depth int) (why, needs string) {
	data, err := g.readScript(name)
	if errors.Is(err, fs.ErrNotExist) {
		// the line itself may write it before it runs it
		return g.scriptRefused(name, r)
	}
	if err != nil || !bytes.HasPrefix(data, []byte("#!")) {
		return "", ""
	}
	if why, needs := g.scriptRefused(name, r); why != "" {
		return why, needs
	}
	if !shebangShell(data) {
		return "", ""
	}
	return g.judgeScript(name, data, nil, r, depth)
}

// judgeScript judges the script file name, as fileScript describes, given
// what reading it gave: its first bytes, up to one past scriptLimit, or err.
func (g Guard) judgeScript(name string, data []byte, err error, r rules, depth int) (why, needs string) {
	if g.flaiScript(name) {
		return "", "" // the words after it are judged as flai's
	}
	reason := unreadable(data, err)
	switch {
	case reason != "":
	case depth >= scriptDepth:
		reason = tooDeep()
	default:
		if c, w, n := g.script(string(data), r, depth+1); w != "" {
			why, needs = fmt.Sprintf("its script, %s, runs %q: %s", name, strings.Join(c, " "), w), n
		}
	}
	if reason != "" && r.role {
		why = unreadScript(name, reason)
	}
	if why != "" && g.projectScript(name) {
		return "", ""
	}
	return why, needs
}

// tooDeep says why the guard reads no script file below scriptDepth others.
func tooDeep() string { return fmt.Sprintf("runs script files more than %d deep", scriptDepth) }

// unreadScript says why a role's rules refuse a shell the script file name,
// which the guard cannot read for reason (ADR-0361).
func unreadScript(name, reason string) string {
	return fmt.Sprintf("its script, %s, %s, so the guard cannot read it (ADR-0361); write the script out, for example as sh -c '…' or a heredoc", name, reason)
}

// readScript reads the script file name with ReadScript, or, while it is
// nil, from the file system as readScriptFile does.
func (g Guard) readScript(name string) ([]byte, error) {
	if g.ReadScript != nil {
		return g.ReadScript(name)
	}
	return readScriptFile(name)
}

// readScriptFile reads the file name, relative to the working directory, up
// to one byte past scriptLimit; a file that is not a regular one is not
// opened, so that a pipe or a terminal does not hold the guard.
func readScriptFile(name string) ([]byte, error) {
	info, err := os.Stat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errNotRegular
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(io.LimitReader(f, scriptLimit+1))
}

// projectScript says whether name is a script the project tracks under its
// scripts/ folder, with ProjectScript, or, while it is nil, as
// trackedScript does.
func (g Guard) projectScript(name string) bool {
	if g.ProjectScript != nil {
		return g.ProjectScript(name)
	}
	return trackedScript(name)
}

// trackedScript says whether git tracks the file name, relative to the
// working directory, under the scripts/ folder at the root of the checkout
// the working directory is in.
func trackedScript(name string) bool {
	out, err := execx.System{}.Run("", "git", "ls-files", "--full-name", "--error-unmatch", "--", name)
	return err == nil && strings.HasPrefix(out, "scripts/") && !strings.Contains(out, "\n")
}

// tracked says whether git tracks the file name, relative to the working
// directory, in the checkout that directory is in, with Tracked, or, while it
// is nil, by asking git.
func (g Guard) tracked(name string) bool {
	if g.Tracked != nil {
		return g.Tracked(name)
	}
	out, err := execx.System{}.Run("", "git", "ls-files", "--error-unmatch", "--", name)
	return err == nil && out != "" && !strings.Contains(out, "\n")
}

// shebangShell says whether a file's text begins with a #! line that names a
// shell, directly, as #!/bin/sh, or through env, as #!/usr/bin/env bash.
func shebangShell(text []byte) bool { return slices.Contains(shells, path.Base(shebang(text))) }

// shebang is the program the #! line that begins a file's text names, past
// env and its flags, "" when it has none.
func shebang(text []byte) string {
	line, _, _ := bytes.Cut(text, []byte("\n"))
	rest, ok := bytes.CutPrefix(line, []byte("#!"))
	if !ok {
		return ""
	}
	f := strings.Fields(string(rest))
	if len(f) > 0 && path.Base(f[0]) == "env" {
		f = f[1:]
		for len(f) > 0 && (strings.HasPrefix(f[0], "-") || assignment.MatchString(f[0])) {
			f = f[1:]
		}
	}
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

// subcommands is the first two words of another program's than flai that
// are not flags.
func subcommands(words []string) (cmd, sub string) {
	var found []string
	for _, w := range words {
		if !strings.HasPrefix(w, "-") {
			found = append(found, w)
		}
	}
	if len(found) > 0 {
		cmd = found[0]
	}
	if len(found) > 1 {
		sub = found[1]
	}
	return cmd, sub
}

// FlaiCommand is flai's command and its subcommand in the words after flai,
// as cobra's Command.Find finds them (I-0358): before each, a word that begins
// with - and holds no =, --x or -x, takes the next word as its value unless
// noValue lists it, -- ends the flags, and a word such as --x=v or -abc takes
// none. The command is read with noValue's flags of flai itself, "", and the
// subcommand with those and the command's, from every word but the command,
// those before it too, as cobra reads them. sub is the word read whether or
// not it names one of the command's subcommands; each is "" when the words
// name none.
func FlaiCommand(words []string, noValue NoValue) (cmd, sub string) {
	at, subAt := findFlai(words, noValue)
	if at >= 0 {
		cmd = words[at]
	}
	if subAt >= 0 {
		sub = words[subAt]
	}
	return cmd, sub
}

// findFlai is where FlaiCommand finds the command and the subcommand in words,
// -1 for each it finds none of.
func findFlai(words []string, noValue NoValue) (cmd, sub int) {
	cmd = firstCommand(words, noValue[""])
	if cmd < 0 {
		return -1, -1
	}
	rest := slices.Delete(slices.Clone(words), cmd, cmd+1)
	sub = firstCommand(rest, slices.Concat(noValue[""], noValue[words[cmd]]))
	if sub >= cmd {
		sub++
	}
	return cmd, sub
}

// firstCommand is the index of the first word of words that cobra's
// stripFlags reads as a command, with noValue the flags that take no value;
// -1 when it reads none.
func firstCommand(words, noValue []string) int {
	for i := 0; i < len(words); i++ {
		w := words[i]
		switch {
		case w == "--":
			return -1
		case takesNext(w, noValue):
			i++
		case w != "" && !strings.HasPrefix(w, "-"):
			return i
		}
	}
	return -1
}

// takesNext says whether cobra reads the word w as a flag that takes the next
// word as its value: --x or -x, with no =, that noValue does not list.
func takesNext(w string, noValue []string) bool {
	long := strings.HasPrefix(w, "--")
	short := !long && len(w) == 2 && w[0] == '-'
	return (long || short) && !strings.Contains(w, "=") && !slices.Contains(noValue, w)
}

// flaiWords reads the words after flai as FlaiCommand does, with the Guard's
// NoValue: the command and its subcommand, and the words with each flag
// before the command joined to the value it takes, --by=alex, so that a rule
// that takes the command by position, as the first of positionals, finds it
// there, and reads the flag's value where flai does.
func (g Guard) flaiWords(words []string) (cmd, sub string, joined []string) {
	nv := g.noValue()
	at, subAt := findFlai(words, nv)
	if at < 0 {
		return "", "", words
	}
	joined = make([]string, 0, len(words))
	for i := 0; i < at; i++ {
		w := words[i]
		if takesNext(w, nv[""]) && i+1 < at {
			i++
			w += "=" + words[i]
		}
		joined = append(joined, w)
	}
	joined = append(joined, words[at:]...)
	if subAt >= 0 {
		sub = words[subAt]
	}
	return words[at], sub, joined
}

// asksForHelp says whether the words after flai, as flaiWords joins them,
// ask flai's command cmd for its help: -h or --help stands among them as a
// flag, as FlaiCommand reads flags with those of flai itself and of cmd that
// take no value, and not as the value of a flag that takes one, as in
// --reason -h, nor after -- (ADR-0361).
func (g Guard) asksForHelp(cmd string, joined []string) bool {
	nv := g.noValue()
	none := slices.Concat(nv[""], nv[cmd])
	for i := 0; i < len(joined); i++ {
		switch w := joined[i]; {
		case w == "--":
			return false
		case w == "-h" || w == "--help":
			return true
		case takesNext(w, none):
			i++
		}
	}
	return false
}

// noValue is the Guard's NoValue, or flai's own, flaiNoValue, while it is nil.
func (g Guard) noValue() NoValue {
	if g.NoValue == nil {
		return flaiNoValue
	}
	return g.NoValue
}

// positionals are the words that are not flags; a flag in takesValue
// consumes the word after it, wherever it stands.
func positionals(words []string, takesValue map[string]bool) []string {
	var out []string
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "-") {
			if takesValue[words[i]] {
				i++
			}
			continue
		}
		out = append(out, words[i])
	}
	return out
}
