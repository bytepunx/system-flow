package guard

import (
	"cmp"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// The bearers of the project's HTTP MCP server (ADR-0413 §6): a run's own
// credential, in its session's environment as FLAI_MCP_TOKEN, and the
// project's token, in .flai-cache/mcp.token, whose caller the server serves
// as the operator's own session. The harness presents the first itself. A
// shell line that takes either sends the server a call no hook sees, as the
// session a sub-agent runs in or as no role at all, so a sub-agent and a
// session held to a role file are refused it, whatever a role file or a
// permission allows. The guard reads the line as it reads every other, not
// what a program does.

// BearerEnv is the variable that carries a run's credential, as
// serve.MCPTokenEnv names it, and bearerFile and bearerFolder the file that
// holds the project's token and the folder it is in.
const (
	BearerEnv    = "FLAI_MCP_TOKEN"
	bearerFile   = "mcp.token"
	bearerFolder = ".flai-cache"
)

const (
	whyBearer = "FLAI_MCP_TOKEN and .flai-cache/mcp.token hold a bearer of the project's HTTP MCP server, which your harness presents for you, and a call your shell sends with one passes neither this guard nor the rules of your own session (ADR-0413)"
	askBearer = "Call the flai tool itself; if you have none that does it, ask the operator on a thread with thread_open. To search for either name, give it to grep or rg as the pattern, without the $."
	subBearer = "Call the flai tool itself, or put what you need done in your final message. To search for either name, give it to grep or rg as the pattern, without the $."
)

// bearerExpanded matches an expansion of BearerEnv, as $NAME, ${NAME}, or
// within ${…}, that no backslash before it makes text.
var bearerExpanded = regexp.MustCompile(`(?:^|[^\\])\$(?:\{[^}]*)?` + BearerEnv + `(?:[^A-Za-z0-9_]|$)`)

// bearerNamed matches BearerEnv as a whole name.
var bearerNamed = regexp.MustCompile(`(?:^|[^A-Za-z0-9_])` + BearerEnv + `(?:[^A-Za-z0-9_]|$)`)

// environFile matches the environment of a process as Linux shows it.
var environFile = regexp.MustCompile(`^/proc/[^/]+/(?:task/[^/]+/)?environ$`)

var (
	// bearerSearches are the programs whose first operand is the text they
	// look for, unless a flag gives it.
	bearerSearches = []string{"ack", "ag", "egrep", "fgrep", "grep", "rg", "zgrep"}
	// bearerTexts are the programs that may name BearerEnv: they write or read
	// text, and read no variable by its name.
	bearerTexts = []string{"echo", "flai", "flai.sh", "git", "printf", "sed", "unset"}
	// bearerLooks are the programs that may name bearerFile: they read none of
	// what a file holds.
	bearerLooks = []string{"[", "[[", "echo", "ls", "printf", "stat", "test"}
)

// bearer decides on a shell line that takes a bearer of the project's HTTP
// MCP server, by a sub-agent or in a session held to a role file: the zero
// Verdict when it takes none, and for a story's own agent and the operator's
// session. The orchestrator's refusal names the call, so that its activity
// document logs it.
func (g Guard) bearer(c Call) Verdict {
	if c.Kind != Shell || !c.Subagent && !HeldByFile(c.Role) {
		return Verdict{}
	}
	call := g.takesBearer(c.Command, 0)
	if call == "" && bearerExpanded.MatchString(c.Command) {
		// where the line's words do not show it, as in a here-document
		var more bool
		if call, _, more = strings.Cut(strings.TrimSpace(c.Command), "\n"); more {
			call += " …"
		}
	}
	if call == "" {
		return Verdict{}
	}
	if c.Subagent {
		return deny(fmt.Sprintf("a sub-agent (%s) cannot run %q: %s. %s", cmp.Or(c.Agent, "unnamed"), call, whyBearer, subBearer))
	}
	v := deny(fmt.Sprintf("%s cannot run %q: %s. %s", g.who(c), call, whyBearer, askBearer))
	if c.Role == RoleOrchestrate {
		v.Call = call
	}
	return v
}

// takesBearer is the first simple command of line that takes a bearer, "" when
// none does, with the script a shell or eval is given on the line read as the
// line is, and a script file, depth files deep, as script reads one.
func (g Guard) takesBearer(line string, depth int) string {
	for _, s := range parse(line) {
		call := strings.Join(s.words, " ")
		if slices.ContainsFunc(s.words, bearerExpanded.MatchString) || slices.ContainsFunc(append(slices.Clone(s.targets), s.fileRead()), namesBearerFile) || environFile.MatchString(s.fileRead()) {
			return call
		}
		i := programAt(s.args)
		if g.Bearer && printsEnvironment(s.args, i) {
			return call
		}
		if i == len(s.args) {
			if assignsBearerName(s.args) {
				return call
			}
			continue
		}
		name, rest := path.Base(s.args[i]), s.args[i+1:]
		if name == "git" {
			if at := slices.Index(rest, "grep"); at >= 0 {
				name, rest = "grep", rest[at+1:]
			}
		}
		script, file, shell := shellRuns(s.args[i], rest)
		if file != "" && depth < scriptDepth {
			if data, err := g.readScript(file); err == nil && (shell || shebangShell(data)) && !g.projectScript(file) {
				script = string(data)
			}
		}
		if script != "" && g.takesBearer(script, depth+1) != "" {
			return call
		}
		switch {
		case shell:
			if namesBearerFile(file) {
				return call
			}
		case slices.Contains(bearerSearches, name):
			if slices.ContainsFunc(searched(rest), namesBearerFile) {
				return call
			}
		case !slices.Contains(bearerTexts, name) && slices.ContainsFunc(rest, namesBearer),
			!slices.Contains(bearerLooks, name) && slices.ContainsFunc(rest, namesBearerFile),
			g.Bearer && slices.ContainsFunc(rest, environFile.MatchString):
			return call
		}
		if assignsBearerName(s.args[:i]) {
			return call
		}
	}
	return ""
}

// fileRead is the file a < redirection feeds the simple command, "" when none.
func (s simple) fileRead() string {
	if s.in.kind != fileFeed {
		return ""
	}
	return s.in.text
}

// shellRuns is what a program, with rest the words after it, runs as a shell
// does: the text of its -c or of eval's words, or else the file it is given,
// and whether it is one. A shell whose words show neither, whose script parse
// follows from its input, has both empty. Any other program named by a path is
// the file itself, which may be a shell's script.
func shellRuns(program string, rest []string) (text, file string, shell bool) {
	switch {
	case program == "eval":
		return strings.Join(rest, " "), "", true
	case program == "source" || program == ".":
		if len(rest) > 0 {
			file = rest[0]
		}
		return "", file, true
	case !slices.Contains(shells, path.Base(program)):
		if strings.Contains(program, "/") {
			file = program
		}
		return "", file, false
	}
	for j, f := range rest {
		if shellFlags.MatchString(f) && j+1 < len(rest) {
			return rest[j+1], "", true
		}
	}
	if at, _ := shellScript(rest); at >= 0 {
		file = rest[at]
	}
	return "", file, true
}

// searched are the words of a text search, rest the words after its program,
// that may name a file it reads: all but the text it looks for, which is the
// value of -e or --regexp, or else its first operand.
func searched(rest []string) []string {
	var files []string
	given := slices.ContainsFunc(rest, func(w string) bool {
		return w == "-e" || w == "-f" || strings.HasPrefix(w, "--regexp") || strings.HasPrefix(w, "--file")
	})
	for i := 0; i < len(rest); i++ {
		switch w := rest[i]; {
		case w == "-e" || w == "--regexp":
			i++
		case strings.HasPrefix(w, "--regexp="):
		case strings.HasPrefix(w, "-"):
			files = append(files, w)
		case !given:
			given = true
		default:
			files = append(files, w)
		}
	}
	return files
}

// printsEnvironment says whether a simple command, its program at i of args,
// prints every variable it is given: env with no command, printenv with no
// name, or set, export, or another declarer with no name.
func printsEnvironment(args []string, i int) bool {
	if i == len(args) {
		return slices.ContainsFunc(args, func(w string) bool { return path.Base(w) == "env" })
	}
	rest := args[i+1:]
	switch name := path.Base(args[i]); {
	case name == "set":
		return len(rest) == 0
	case name == "printenv", slices.Contains(declarers, name):
		return !slices.ContainsFunc(rest, func(w string) bool { return !strings.HasPrefix(w, "-") })
	}
	return false
}

// namesBearer says whether the argument w names BearerEnv other than to give
// it a value or to take it away from a command's environment.
func namesBearer(w string) bool {
	return bearerNamed.MatchString(w) && !strings.HasPrefix(w, BearerEnv+"=") && w != "--unset="+BearerEnv
}

// assignsBearerName says whether a word of args gives a variable BearerEnv's
// name as its value, through which ${!n} would expand it.
func assignsBearerName(args []string) bool {
	return slices.ContainsFunc(args, func(w string) bool {
		_, v, _ := strings.Cut(w, "=")
		return assignment.MatchString(w) && v == BearerEnv
	})
}

// namesBearerFile says whether the word w names the file of the project's
// token, by itself or as a flag's value or curl's @file, or with a pattern the
// shell would match it with: its last part mcp.token, in .flai-cache or, as
// after a cd there, in no folder.
func namesBearerFile(w string) bool {
	if i := strings.LastIndexAny(w, "=@<"); i >= 0 && namesBearerFile(w[i+1:]) {
		return true
	}
	w = path.Clean(w)
	name, dir := path.Base(w), path.Base(path.Dir(w))
	if ok, err := path.Match(name, bearerFile); err != nil || !ok {
		return false
	}
	if !strings.Contains(w, "/") {
		return strings.HasPrefix(name, "mcp")
	}
	if strings.ContainsAny(dir, "$`") {
		return name == bearerFile
	}
	ok, err := path.Match(dir, bearerFolder)
	return err == nil && ok && strings.HasPrefix(dir, ".")
}
