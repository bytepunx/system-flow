package guard

import (
	"cmp"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// builtInReaders are Claude Code's built-in sub-agents that have neither Edit
// nor Write, whatever a project's definitions say (ADR-0141).
var builtInReaders = []string{"Explore", "Plan"}

// ReadOnlyAgents says whether a sub-agent of a type is read-only, from the
// project at root (S-0368, ADR-0141): Explore and Plan are, and so is one
// whose definition, .claude/agents/<type>.md, has a tools line that names
// none of Edit, MultiEdit, NotebookEdit, Write, or *. The planner, the
// orchestrator, the analyzer, and the curator are judged by the tools of the
// definition flai generates from their role files, the project's or the
// baseline flai carries, never by .claude/agents (ADR-0236). A definition it
// cannot read, one without a tools line, which grants every tool, or a type
// that is not a file name is not read-only, and with root "" only Explore
// and Plan are. It reads the definition on each call, so that a definition
// given Edit or Write makes its sub-agent a writer at once.
func ReadOnlyAgents(root string) func(agentType string) bool {
	return func(agentType string) bool {
		if slices.Contains(builtInReaders, agentType) {
			return true
		}
		if root == "" || agentType == "" || strings.ContainsAny(agentType, `/\`) || strings.Contains(agentType, "..") {
			return false
		}
		if tools, ok := builtinRoleTools(root, agentType); ok {
			return readOnlyTools(tools)
		}
		data, err := os.ReadFile(filepath.Join(root, ".claude", "agents", agentType+".md"))
		if err != nil {
			return false
		}
		fm, _, err := workitem.SplitFrontMatter(string(data))
		if err != nil {
			return false
		}
		for line := range strings.SplitSeq(fm, "\n") {
			tools, ok := strings.CutPrefix(line, "tools:")
			if !ok {
				continue
			}
			tools = strings.Trim(strings.TrimSpace(tools), "[]")
			if tools == "" {
				return false
			}
			var list []string
			for tool := range strings.SplitSeq(tools, ",") {
				list = append(list, strings.Trim(strings.TrimSpace(tool), `"'`))
			}
			return readOnlyTools(list)
		}
		return false
	}
}

// readOnlyTools says whether a definition's tools name none of Edit,
// MultiEdit, NotebookEdit, Write, or *; an empty list grants every tool.
func readOnlyTools(tools []string) bool {
	if len(tools) == 0 {
		return false
	}
	for _, tool := range tools {
		if tool == "*" || slices.Contains(fileWrites, tool) {
			return false
		}
	}
	return true
}

// builtinRoleTools are the tools of the definition flai generates for the
// built-in role named name in the project at root, from its role file under
// the manifest's design folder or the baseline flai carries (ADR-0236), and
// whether name is a built-in role's. A role whose definition cannot be
// generated has none, so that it is not read-only.
func builtinRoleTools(root, name string) ([]string, bool) {
	design := "design"
	if m, err := manifest.Load(filepath.Join(root, manifest.File)); err == nil && m.Layout["design"] != "" {
		design = m.Layout["design"]
	}
	if !slices.ContainsFunc(roles.Baseline(design), func(r roles.Role) bool { return r.Name == name }) {
		return nil, false
	}
	f, _, err := roles.Builtin(root, design, name)
	if err != nil {
		return nil, true
	}
	g, err := roles.Generate(f)
	if err != nil {
		return nil, true
	}
	return g.Tools, true
}

// wrappers are the programs that run a command given after their own flags,
// each with its flags that take a value; wrapperOperands are the words of
// their own that some take before it.
var wrappers = map[string]map[string]bool{
	"busybox": nil,
	"chrt":    {"-T": true, "-P": true, "-D": true, "--sched-runtime": true, "--sched-period": true, "--sched-deadline": true},
	"command": nil,
	"doas":    {"-u": true, "-C": true},
	"env":     {"-u": true, "-C": true, "--unset": true, "--chdir": true},
	"exec":    {"-a": true},
	"flock":   {"-w": true, "-E": true, "--timeout": true, "--wait": true, "--conflict-exit-code": true},
	"ionice":  {"-c": true, "-n": true, "-p": true, "--class": true, "--classdata": true},
	"nice":    {"-n": true, "--adjustment": true},
	"nohup":   nil,
	"setsid":  nil,
	"stdbuf":  {"-i": true, "-o": true, "-e": true, "--input": true, "--output": true, "--error": true},
	"sudo":    {"-u": true, "-g": true, "-C": true, "-D": true, "-p": true, "-U": true},
	"taskset": nil,
	"time":    {"-f": true, "-o": true, "--format": true, "--output": true},
	"timeout": {"-s": true, "-k": true, "--signal": true, "--kill-after": true},
	"toybox":  nil,
	"xargs":   {"-I": true, "-n": true, "-P": true, "-L": true, "-d": true, "-E": true, "-s": true, "-a": true},
}

// wrapperOperands is how many words of its own a wrapper takes before the
// command: timeout's duration, chrt's priority, taskset's mask, and flock's
// file.
var wrapperOperands = map[string]int{"chrt": 1, "flock": 1, "taskset": 1, "timeout": 1}

// operandValues are the flags that take a value of the programs whose every
// operand is a file they write.
var operandValues = map[string]map[string]bool{
	"mkdir":    {"-m": true, "--mode": true},
	"mv":       {"-S": true, "--suffix": true},
	"rm":       nil,
	"rmdir":    nil,
	"tee":      nil,
	"touch":    {"-d": true, "-r": true, "-t": true, "--date": true, "--reference": true},
	"truncate": {"-s": true, "-r": true, "--size": true, "--reference": true},
}

// copyValues are the flags that take a value of cp, install, and ln, whose
// last operand is the file they write.
var copyValues = map[string]bool{"-S": true, "-m": true, "-o": true, "-g": true, "-t": true, "--suffix": true, "--mode": true, "--owner": true, "--group": true}

// patchValues are the flags of patch that take a value.
var patchValues = map[string]bool{"-B": true, "-D": true, "-F": true, "-V": true, "-Y": true, "-d": true, "-i": true, "-o": true, "-p": true, "-r": true, "-z": true, "--input": true, "--output": true}

// patchNames stands for what patch writes when no operand names the file.
const patchNames = "the files the patch names"

// written is the first file the simple command c writes outside the
// temporary folder (S-0368, ADR-0141), as writes finds them, "" when it
// writes none.
func (g Guard) written(c simple) string { return outside(g.writes(c)) }

// writes are every file the simple command c writes, under the temporary
// folder or not, in the order it names them (S-0920, ADR-0351): the targets
// of its redirections, and what operands finds its program writes. Its
// program is found past assignments and wrappers such as env, sudo, timeout,
// and xargs; a shell's -c script, eval's words, and find -exec's command are
// judged too. A command substitution that stands for an operand is a file the
// guard cannot tell, and so are the operands xargs gives a program.
func (g Guard) writes(c simple) []string {
	out := slices.Clone(c.targets)
	i := program(c.args)
	for j, w := range c.args[:i] {
		if path.Base(w) == "time" {
			flags, _ := getopt(c.args[j+1:i], "fo", "output=", "format=")
			out = append(out, files(flags, "-o", "--output")...)
		}
	}
	if i == len(c.args) {
		return out
	}
	name, rest := path.Base(c.args[i]), c.args[i+1:]
	switch {
	case slices.Contains(shells, name):
		script, _ := commandScript(rest)
		return append(out, g.writesOf(script)...)
	case name == "eval":
		return append(out, g.writesOf(strings.Join(rest, " "))...)
	case name == "find":
		out = append(out, findFiles(rest)...)
		for j, f := range rest {
			if f == "-exec" || f == "-execdir" || f == "-ok" || f == "-okdir" {
				return append(out, g.writes(simple{args: rest[j+1:]})...)
			}
		}
		return out
	}
	if reads := xargsReads(c.args[:i]); reads != "" {
		rest = append(slices.Clone(rest), reads)
	}
	if c.cut && (len(positionals(rest, nil)) > 0 || !slices.Contains(copies, name)) {
		rest = append(slices.Clone(rest), madeName)
	}
	return append(out, g.operands(name, rest)...)
}

// copies are the programs that write their last operand alone, so that a
// command substitution before any other is not one they write.
var copies = []string{"cp", "install", "ln", "rsync", "scp"}

// xargsReads is xargsNames when words, those before a program, have xargs run
// it with operands it reads, not in the place of a word -I names; else "".
func xargsReads(words []string) string {
	i := slices.IndexFunc(words, func(w string) bool { return path.Base(w) == "xargs" })
	if i < 0 {
		return ""
	}
	if flags, _ := getopt(words[i+1:], "InPLdEsa:ie", "replace"); has(flags, "-I", "-i", "--replace") {
		return ""
	}
	return xargsNames
}

// writesOf are every file a script writes, as writes finds them in each of
// its simple commands.
func (g Guard) writesOf(script string) []string {
	var out []string
	for _, c := range parse(script) {
		out = append(out, g.writes(c)...)
	}
	return out
}

// outside is the first of files that is not under the temporary folder.
func outside(files []string) string {
	for _, f := range files {
		if !temporary(f) {
			return f
		}
	}
	return ""
}

// program is the index in args of the program a simple command runs, past
// assignments and wrappers and their flags; len(args) when there is none.
func program(args []string) int {
	i := 0
	for i < len(args) {
		w := args[i]
		if assignment.MatchString(w) {
			i++
			continue
		}
		values, ok := wrappers[path.Base(w)]
		if !ok {
			return i
		}
		for i++; i < len(args) && strings.HasPrefix(args[i], "-"); i++ {
			if values[args[i]] {
				i++
			}
		}
		i += wrapperOperands[path.Base(w)]
	}
	return len(args)
}

// operands are the files a program given rest writes, whichever it reaches.
func (g Guard) operands(name string, rest []string) []string {
	if values, ok := operandValues[name]; ok {
		return positionals(rest, values)
	}
	if reads, ok := writers[name]; ok {
		return reads(rest)
	}
	switch name {
	case "sed", "gsed":
		return g.sedFiles(rest)
	case "make", "gmake":
		return g.makeFiles(rest)
	case "awk", "gawk":
		return gawkFiles(rest)
	case "git":
		return gitFiles(rest)
	case "perl":
		return perlFiles(rest)
	case "cp", "install", "ln":
		return copied(name, rest)
	case "patch":
		if slices.Contains(rest, "--dry-run") {
			return nil
		}
		if o := cmp.Or(value(rest, "-o"), value(rest, "--output")); o != "" {
			return []string{o}
		}
		if files := positionals(rest, patchValues); len(files) > 0 {
			return files[:1]
		}
		return []string{patchNames}
	case "dd":
		var files []string
		for _, w := range rest {
			if f, ok := strings.CutPrefix(w, "of="); ok {
				files = append(files, f)
			}
		}
		return files
	case "gofmt", "goimports":
		if slices.Contains(rest, "-w") || slices.Contains(rest, "-w=true") {
			return positionals(rest, map[string]bool{"-r": true, "-local": true, "-srcdir": true})
		}
	case "go":
		if files := positionals(rest, nil); len(files) > 0 && files[0] == "fmt" {
			return orHere(files[1:])
		}
	case "prettier":
		if slices.Contains(rest, "--write") || slices.Contains(rest, "-w") {
			return orHere(positionals(rest, nil))
		}
	case "eslint":
		if slices.Contains(rest, "--fix") {
			return orHere(positionals(rest, nil))
		}
	case "golangci-lint":
		if slices.Contains(rest, "--fix") || slices.Contains(rest, "--fix=true") {
			files := positionals(rest, nil)
			if len(files) > 0 && files[0] == "run" {
				files = files[1:]
			}
			return orHere(files)
		}
	}
	return nil
}

// copied are the files cp, install, or ln writes: its last operand, or the
// folder -t names, every folder install -d makes, the working one for a ln
// given one operand, and, when it makes links, what they lead to, as linked
// says.
func copied(name string, rest []string) []string {
	files := positionals(rest, copyValues)
	if name == "install" && slices.Contains(rest, "-d") {
		return files
	}
	dest := cmp.Or(value(rest, "-t"), value(rest, "--target-directory"))
	folder := dest != ""
	switch {
	case dest != "":
	case name == "ln" && len(files) == 1:
		dest, folder = ".", true
	case len(files) == 0:
		return nil
	default:
		folder = len(files) > 2
		dest, files = files[len(files)-1], files[:len(files)-1]
	}
	symbolic := flagged(rest, 's', "--symbolic", "--symbolic-link")
	if name == "ln" || name == "cp" && (symbolic || flagged(rest, 'l', "--link")) {
		relative := name == "cp" || flagged(rest, 'r', "--relative")
		return append([]string{dest}, linked(files, dest, symbolic && !relative, folder)...)
	}
	return []string{dest}
}

// flagged says whether rest holds the short flag letter, alone or in a cluster,
// or one of long.
func flagged(rest []string, letter rune, long ...string) bool {
	return slices.ContainsFunc(rest, func(w string) bool {
		if strings.HasPrefix(w, "--") {
			return slices.Contains(long, w)
		}
		return len(w) > 1 && w[0] == '-' && strings.ContainsRune(w, letter)
	})
}

// orHere is files, or the working directory, which a formatter given no
// operand writes in, when there are none.
func orHere(files []string) []string {
	if len(files) == 0 {
		return []string{"."}
	}
	return files
}

// perlFiles are the files perl edits in place, none without -i: its
// operands but the script's file, unless -e or -E gives the script. A short
// flag's letters are read as perl reads them: i takes the rest of the word as
// a suffix, e and E the next word as code, and the others that take a value
// the rest of the word or, alone, the next.
func perlFiles(rest []string) []string {
	inPlace, script := false, false
	var files []string
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		if !strings.HasPrefix(w, "-") || w == "-" {
			files = append(files, w)
			continue
		}
		if strings.HasPrefix(w, "--") {
			continue
		}
		for j, l := range w[1:] {
			last := j == len(w)-2
			if l == 'i' {
				inPlace = true
				break
			}
			if l == 'e' || l == 'E' {
				script = true
				if last {
					i++
				}
				break
			}
			if strings.ContainsRune("CdDIMmVx", l) {
				if last && strings.ContainsRune("IMm", l) {
					i++
				}
				break
			}
		}
	}
	if !inPlace {
		return nil
	}
	if !script && len(files) > 0 {
		files = files[1:]
	}
	return files
}
