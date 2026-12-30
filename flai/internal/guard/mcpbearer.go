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
var bearerExpanded = regexp.MustCompile(`(?:^|[^\\])(?:\\\\)*\$(?:\{[^}]*)?` + BearerEnv + `(?:[^A-Za-z0-9_]|$)`)

// bearerNamed matches BearerEnv as a whole name.
var bearerNamed = regexp.MustCompile(`(?:^|[^A-Za-z0-9_])` + BearerEnv + `(?:[^A-Za-z0-9_]|$)`)

// environFile matches the environment of a process as Linux shows it, or a
// pattern of it.
var environFile = regexp.MustCompile(`^/proc/[^/]+/(?:task/[^/]+/)?(?:environ|e[a-z]*[*?\[][^/]*)$`)

// bearerHanded matches a command substitution that hands the name of the
// bearer's file on, from a program that only looks at it.
var bearerHanded = regexp.MustCompile("(?:\\$\\(|`)\\s*(?:echo|find|ls|printf|stat)\\s[^)`]*mcp\\.token")

// bearerBehind matches the bearer's file, or a pattern in its folder, behind a
// command substitution, as in "$(pwd)/.flai-cache/mcp.token", which parse
// splits from the command that reads it.
var bearerBehind = regexp.MustCompile("[)`][\"']?/(?:[^\\s;|&]*/)?(?:mcp\\.token|\\.flai-cache/[\"']?(?:mcp\\.)?\\*)")

// expansion matches a variable's expansion within a word.
var expansion = regexp.MustCompile(`\$(?:\{[^}]*\}|[A-Za-z_][A-Za-z0-9_]*)`)

// bearerFileNamed matches a word whose last part is bearerFile, alone or in a
// brace expansion.
var bearerFileNamed = regexp.MustCompile(`(?:^|[/{,])mcp\.token(?:$|[},])`)

// psFlags matches a word of ps's flags.
var psFlags = regexp.MustCompile(`^[A-Za-z]+$`)

var (
	// bearerSearches are the programs whose first operand is the text they
	// look for, unless a flag gives it.
	bearerSearches = []string{"ack", "ag", "egrep", "fgrep", "grep", "rg", "zgrep"}
	// searchNumbers and searchTexts are, by program, the letters of its flags
	// that take a number and any other text that names no file it reads, and
	// searchLongNumbers and searchLongTexts the long flags that do in every one.
	searchNumbers     = map[string]string{"ack": "ABCm", "ag": "ABCmW", "grep": "ABCm", "rg": "ABCMdjm"}
	searchTexts       = map[string]string{"ag": "G", "grep": "Dd", "rg": "ETgrt"}
	searchLongNumbers = []string{"after-context", "before-context", "context", "max-columns", "max-count", "max-depth", "threads"}
	searchLongTexts   = []string{"exclude", "exclude-dir", "glob", "iglob", "include", "type", "type-not"}
	// psLongValues are ps's long flags whose value is the next word.
	psLongValues = []string{"--Group", "--User", "--cols", "--columns", "--format", "--group", "--lines", "--pid", "--ppid", "--quick-pid", "--rows", "--sid", "--sort", "--tty", "--user", "--width"}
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
	if handed := bearerHanded.FindString(line); handed != "" {
		return handed
	}
	if bearerBehind.MatchString(line) {
		return strings.TrimSpace(line)
	}
	inFolder := false
	for _, s := range parse(line) {
		call := strings.Join(s.words, " ")
		if slices.ContainsFunc(s.words, bearerExpanded.MatchString) || slices.ContainsFunc(append(slices.Clone(s.targets), s.fileRead()), namesBearerFile) || isEnviron(s.fileRead()) {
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
			if at := gitGrep(rest); at >= 0 {
				name, rest = "grep", rest[at+1:]
			}
		}
		if name == "git" || name == "flai" || name == "flai.sh" {
			rest = notSearched(name, rest)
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
		if handedBearerFile(s, s.args[:i]) {
			return call
		}
		named := namesBearerFile
		if inFolder {
			named = func(w string) bool { return namesBearerFile(w) || matchesHere(w) }
		}
		if slices.Contains([]string{"cd", "popd", "pushd", bearerFolder}, name) {
			inFolder = entersBearerFolder(name, rest)
		}
		switch {
		case shell:
			if named(file) {
				return call
			}
		case slices.Contains(bearerSearches, name):
			if files := searched(name, rest); slices.ContainsFunc(files, named) || g.Bearer && slices.ContainsFunc(files, isEnviron) {
				return call
			}
		case !slices.Contains(bearerTexts, name) && slices.ContainsFunc(rest, namesBearer),
			!onlyLooks(name, rest) && slices.ContainsFunc(rest, named),
			g.Bearer && slices.ContainsFunc(rest, isEnviron):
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

// searched are the words of a text search by program, rest the words after it,
// that may name a file it reads: all but the text it looks for, which a flag
// gives, attached or apart, or else its first operand, and but the values of
// the flags that take one and read no file. A flag it does not know is taken
// to have no value of its own, so that what it cannot read is held as a file.
func searched(program string, rest []string) []string {
	if strings.HasSuffix(program, "grep") {
		program = "grep"
	}
	var files, operands []string
	given := false
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		if w == "--" {
			operands = append(operands, rest[i+1:]...)
			break
		}
		if len(w) < 2 || w[0] != '-' {
			operands = append(operands, w)
			continue
		}
		var flag, value string
		apart := false
		if long, ok := strings.CutPrefix(w, "--"); ok {
			flag, value, ok = strings.Cut(long, "=")
			apart = !ok
			switch { // GNU programs take a flag cut short, as --regex
			case shortens(flag, "regexp"), program == "ack" && shortens(flag, "match"):
				flag = "e"
			case shortens(flag, "file"):
				flag = "f"
			}
		} else if at := strings.IndexAny(w[1:], "ef"+searchNumbers[program]+searchTexts[program]); at >= 0 {
			flag, value = w[at+1:at+2], w[at+2:]
			apart = value == ""
		}
		next := ""
		if apart && i+1 < len(rest) {
			next = rest[i+1]
		}
		switch {
		case flag == "e" || flag == "f":
			given = true
			if apart {
				value = next
				i++
			}
			if flag == "f" {
				files = append(files, value)
			}
		case flag != "" && (strings.Contains(searchNumbers[program], flag) || slices.Contains(searchLongNumbers, flag)):
			// some take the number or leave it out
			if apart && next != "" && strings.Trim(next, "0123456789") == "" {
				i++
			}
		case flag != "" && (strings.Contains(searchTexts[program], flag) || slices.Contains(searchLongTexts, flag)):
			if apart {
				i++
			}
		default:
			files = append(files, w)
		}
	}
	if !given && len(operands) > 0 {
		operands = operands[1:]
	}
	return append(files, operands...)
}

// shortens says whether flag is the long flag whole, or its first letters.
func shortens(flag, whole string) bool {
	return flag != "" && len(flag) <= len(whole) && whole[:len(flag)] == flag
}

// showsEnvironments says whether ps, rest the words after it, is asked for
// the environment of the processes it lists, in no flag's value: its e with no
// dash, as in ps e and ps auxe; its e with a dash beside an x, as in ps -auxe,
// which ps reads as with no dash since -x is no flag of its own; or the -E of
// another system's.
func showsEnvironments(rest []string) bool {
	dashedE, dashedX := false, false
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		if strings.HasPrefix(w, "--") {
			if slices.Contains(psLongValues, w) {
				i++
			}
			continue
		}
		flags, dashed := strings.CutPrefix(w, "-")
		values := "OUkopqt"
		if dashed {
			// not u, which stands beside x in ps -aux and names no one there
			values = "CGOUgkopqst"
		}
		if at := strings.IndexAny(flags, values); at >= 0 {
			if at == len(flags)-1 {
				i++
			}
			flags = flags[:at]
		}
		if !psFlags.MatchString(flags) {
			continue
		}
		if !dashed {
			if strings.Contains(flags, "e") {
				return true
			}
			continue
		}
		if strings.Contains(flags, "E") {
			return true
		}
		dashedE, dashedX = dashedE || strings.Contains(flags, "e"), dashedX || strings.Contains(flags, "x")
		if flags == "u" {
			i++
		}
	}
	return dashedE && dashedX
}

// isEnviron says whether the word w names the environment of a process, by
// itself or as a flag's or dd's value.
func isEnviron(w string) bool {
	return environFile.MatchString(w[strings.LastIndex(w, "=")+1:])
}

// entersBearerFolder says whether a cd or a pushd to rest goes to the folder
// of the project's token. The folder itself stands for the program where parse
// splits it from a substitution before it, as in cd "$(pwd)/.flai-cache".
func entersBearerFolder(name string, rest []string) bool {
	return name == bearerFolder || (name == "cd" || name == "pushd") && slices.ContainsFunc(rest, func(w string) bool { return path.Base(w) == bearerFolder })
}

// matchesHere says whether the word w is a pattern the shell would match the
// file of the project's token with in the folder that holds it.
func matchesHere(w string) bool {
	w = path.Clean(w)
	ok, err := path.Match(w, bearerFile)
	return err == nil && ok
}

// onlyLooks says whether a program, rest the words after it, may name the
// file of the project's token, since it reads none of what a file holds.
func onlyLooks(name string, rest []string) bool {
	if name == "find" {
		return !slices.ContainsFunc(rest, func(w string) bool { return strings.HasPrefix(w, "-exec") || strings.HasPrefix(w, "-ok") })
	}
	return slices.Contains(bearerLooks, name)
}

// handedBearerFile says whether xargs, among the words before the program of
// s, is fed the name of the file of the project's token, by a here-string or
// by a command that only looks at it, or reads its words from that file or
// from a process's environment.
func handedBearerFile(s simple, before []string) bool {
	if !slices.ContainsFunc(before, func(w string) bool { return path.Base(w) == "xargs" }) {
		return false
	}
	if slices.ContainsFunc(before, func(w string) bool { return namesBearerFile(w) || isEnviron(w) }) { // xargs -a
		return true
	}
	if s.in.kind == stringFeed {
		return slices.ContainsFunc(strings.Fields(s.in.text), namesBearerFile)
	}
	if s.in.writer == nil {
		return false
	}
	args := s.in.writer.args
	i := programAt(args)
	return i < len(args) && onlyLooks(path.Base(args[i]), args[i+1:]) && slices.ContainsFunc(args[i+1:], namesBearerFile)
}

// gitGrep is where the words after git's name its grep, -1 when that is not
// the command it runs.
func gitGrep(rest []string) int {
	for i := 0; i < len(rest); i++ {
		switch {
		case rest[i] == "-C" || rest[i] == "-c":
			i++
		case !strings.HasPrefix(rest[i], "-"):
			if rest[i] == "grep" {
				return i
			}
			return -1
		}
	}
	return -1
}

// notSearched are the words after git or flai, by name, but the text of a
// search: the value of git's -S, -G, and --grep, and what flai doc search
// looks for.
func notSearched(name string, rest []string) []string {
	if name != "git" {
		if len(rest) > 1 && rest[0] == "doc" && rest[1] == "search" {
			return nil
		}
		return rest
	}
	var words []string
	for i := 0; i < len(rest); i++ {
		switch w := rest[i]; {
		case w == "-S" || w == "-G" || w == "--grep":
			i++
		case strings.HasPrefix(w, "-S") || strings.HasPrefix(w, "-G") || strings.HasPrefix(w, "--grep="):
		default:
			words = append(words, w)
		}
	}
	return words
}

// printsEnvironment says whether a simple command, its program at i of args,
// prints every variable it is given: env with no command, printenv with no
// name, set, export, or another declarer with no name, or ps with its e.
func printsEnvironment(args []string, i int) bool {
	if i == len(args) {
		return slices.ContainsFunc(args, func(w string) bool { return path.Base(w) == "env" })
	}
	rest := args[i+1:]
	switch name := path.Base(args[i]); {
	case name == "set":
		return len(rest) == 0
	case name == "ps":
		return showsEnvironments(rest)
	case slices.Contains(declarers, name) && slices.ContainsFunc(rest, func(w string) bool { return strings.HasPrefix(w, "-") && strings.ContainsAny(w, "fF") }):
		return false // the functions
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
// token, by itself or as a flag's value or curl's @file: the file's own name in
// any folder, which a relative path, a brace, or a variable may hide, or a
// pattern the shell would match it with, in .flai-cache, in a parent folder,
// or, as after a cd there, in no folder. In a word with a space, which may be
// text, it is the name in .flai-cache alone.
func namesBearerFile(w string) bool {
	if i := strings.LastIndexAny(w, "=@<"); i >= 0 && namesBearerFile(w[i+1:]) {
		return true
	}
	if !strings.ContainsAny(w, " \t\n") && bearerFileNamed.MatchString(w) {
		return true
	}
	w = path.Clean(w)
	name, dir := expansion.ReplaceAllString(path.Base(w), "*"), path.Base(path.Dir(w))
	if ok, err := path.Match(name, bearerFile); err != nil || !ok {
		return false
	}
	if !strings.Contains(w, "/") || dir == ".." {
		return strings.HasPrefix(name, "mcp")
	}
	ok, err := path.Match(dir, bearerFolder)
	return err == nil && ok && strings.HasPrefix(dir, ".")
}
