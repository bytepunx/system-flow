package guard

import (
	"path"
	"slices"
	"strings"
)

// interpreter is how a program other than a shell that runs scripts is told
// which one (S-0972), and in which language, lang. The letters are those of
// its short flags, which it reads one by one from a word such as -ne; every
// letter or long flag named in none of the fields takes no value.
type interpreter struct {
	lang string
	// code are the letters, and codeWords the long flags, that give the
	// program its code, so that no operand is a script; and module those that
	// name a module or a package script it runs instead.
	code        string
	codeWords   []string
	module      string
	moduleWords []string
	// chunk are the letters, and chunkWords the long flags, that give it code
	// beside the script an operand names.
	chunk      string
	chunkWords []string
	// file are the letters, and fileWords the long flags, whose value is the
	// script's file.
	file      string
	fileWords []string
	// next are the letters that take the rest of their word, or else the next
	// word, as a value; rest those that take the rest of their word alone;
	// and nextWords the long flags that take the next word.
	next, rest string
	nextWords  []string
	// inline says the first operand is code, not a file, as awk's is.
	inline bool
	// tool says the program has subcommands besides running a script, so that
	// its first operand, past run, is one only when it reads as a file, and
	// is code after eval.
	tool bool
}

// The languages of the scripts interpreters run, as a refusal names them.
const (
	langAwk    = "awk"
	langLua    = "Lua"
	langNode   = "JavaScript"
	langPerl   = "Perl"
	langPHP    = "PHP"
	langPython = "Python"
	langR      = "R"
	langRuby   = "Ruby"
	langTcl    = "Tcl"
)

// node is how node, and what runs TypeScript as node does, finds its script.
var node = interpreter{lang: langNode, code: "ep", codeWords: []string{"--eval", "--print"}, moduleWords: []string{"--run"}, next: "rC", nextWords: []string{"--require", "--import", "--loader", "--experimental-loader", "--conditions"}}

// awk is how awk finds its program: -f's file, gawk's -e, or else its first
// operand.
var awk = interpreter{lang: langAwk, chunk: "e", chunkWords: []string{"--source"}, file: "fE", fileWords: []string{"--file", "--exec"}, next: "vFil", nextWords: []string{"--assign", "--field-separator", "--include", "--load"}, inline: true}

// lua is how lua finds its script; -e's code runs before it.
var lua = interpreter{lang: langLua, chunk: "e", next: "l"}

// interpreters are the programs other than a shell that the guard knows to
// run a script file, by name without the version that may end it, as
// python3.12's does.
var interpreters = map[string]interpreter{
	"awk":     awk,
	"bun":     {lang: langNode, code: "ep", codeWords: []string{"--eval", "--print"}, next: "r", nextWords: []string{"--preload", "--cwd"}, tool: true},
	"deno":    {lang: langNode, next: "c", nextWords: []string{"--config", "--import-map"}, tool: true},
	"gawk":    awk,
	"lua":     lua,
	"luajit":  lua,
	"mawk":    awk,
	"nawk":    awk,
	"node":    node,
	"nodejs":  node,
	"perl":    {lang: langPerl, code: "eE", next: "IMm", rest: "CdDFiVx"},
	"php":     {lang: langPHP, code: "rBRE", codeWords: []string{"--run"}, file: "fF", fileWords: []string{"--file"}, next: "cdSt", nextWords: []string{"--define"}},
	"pypy":    python,
	"python":  python,
	"Rscript": {lang: langR, code: "e"},
	"ruby":    {lang: langRuby, code: "e", next: "CEIr", rest: "FKTWix"},
	"tclsh":   {lang: langTcl},
	"ts-node": {lang: langNode, code: "ep", codeWords: []string{"--eval", "--print"}, next: "OPr", nextWords: []string{"--project", "--require"}},
	"tsx":     node,
}

// python is how python finds its script: -c's code, which ends its flags,
// -m's module, or its first operand.
var python = interpreter{lang: langPython, code: "c", module: "m", next: "WX", nextWords: []string{"--check-hash-based-pycs"}}

// interpreterOf is how the program a word names finds its script, and whether
// it is one of interpreters, whatever version ends its name.
func interpreterOf(word string) (interpreter, bool) {
	in, ok := interpreters[strings.TrimRight(path.Base(word), "0123456789.")]
	return in, ok
}

// reading is what an interpreter's words tell it to run: the code they give,
// the files they name, and whether it reads its script on its standard input;
// none of them for a module, or when it runs no script. due says the words end
// at a flag whose code is missing, and last that the last of them is code.
type reading struct {
	codes, files []string
	stdin        bool
	due, last    bool
}

// interpreted reads a simple command from its program word on for the script
// an interpreter other than a shell runs: file is the file its words name,
// "" when they name none, and stdin says it reads its script on its standard
// input, as shellScript says of a shell. Neither holds for another program,
// nor when the line itself gives the code, as python3 -c does.
func interpreted(words []string) (file string, stdin bool) {
	if len(words) == 0 {
		return "", false
	}
	in, ok := interpreterOf(words[0])
	if !ok {
		return "", false
	}
	r := in.read(words[1:])
	if len(r.files) > 0 {
		file = r.files[0]
	}
	return file, r.stdin
}

// read is what rest, the words after the interpreter's name, tell it to run.
func (in interpreter) read(rest []string) reading {
	var r reading
	takes := func(i int, value string, valued bool, to *[]string) int {
		if !valued {
			if i++; i >= len(rest) {
				r.due = true
				return i
			}
			value = rest[i]
		}
		*to = append(*to, value)
		r.last = i == len(rest)-1
		return i
	}
	eval := false
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		r.last = false
		switch {
		case w == "-":
			r.stdin = !in.inline && len(r.codes)+len(r.files) == 0
			return r
		case w == "--":
			if i+1 < len(rest) {
				in.operand(&r, rest[i+1], eval, i+1 == len(rest)-1)
			}
			return r
		case strings.HasPrefix(w, "--"):
			flag, value, valued := strings.Cut(w, "=")
			switch {
			case slices.Contains(in.moduleWords, flag):
				return r
			case slices.Contains(in.codeWords, flag), slices.Contains(in.chunkWords, flag):
				i = takes(i, value, valued, &r.codes)
			case slices.Contains(in.fileWords, flag):
				i = takes(i, value, valued, &r.files)
			case slices.Contains(in.nextWords, flag) && !valued:
				i++
			}
		case strings.HasPrefix(w, "-"):
			for j, l := range w[1:] {
				left := w[1+j+len(string(l)):]
				if strings.ContainsRune(in.module, l) {
					return r
				}
				if strings.ContainsRune(in.code+in.chunk, l) {
					// -pe gives one code, not -p the code e
					value := strings.TrimLeft(left, in.code+in.chunk)
					i = takes(i, left, value != "", &r.codes)
					if in.lang == langPython {
						return r
					}
					break
				}
				if strings.ContainsRune(in.file, l) {
					i = takes(i, left, left != "", &r.files)
					break
				}
				if strings.ContainsRune(in.next, l) {
					if left == "" {
						i++
					}
					break
				}
				if strings.ContainsRune(in.rest, l) {
					break
				}
			}
		case in.tool && w == "run":
			// its operand is the next
		case in.tool && w == "eval" && !eval:
			eval = true
		default:
			in.operand(&r, w, eval, i == len(rest)-1)
			return r
		}
	}
	r.due = r.due || eval && len(r.codes) == 0
	r.stdin = !in.inline && !in.tool && !r.due && len(r.codes)+len(r.files) == 0
	return r
}

// operand adds the first operand, w, to what r says the interpreter runs:
// awk's program, or deno eval's code, or else the script's file, unless a flag
// gave the script already. last says it is the last word.
func (in interpreter) operand(r *reading, w string, eval, last bool) {
	given := len(r.codes)+len(r.files) > 0
	switch {
	case eval, in.inline && !given:
		r.codes, r.last = append(r.codes, w), last
	case in.inline, given && in.chunk == "", in.tool && path.Ext(w) == "" && !strings.Contains(w, "/"):
	default:
		r.files = append(r.files, w)
	}
}

// fedFiles are the files an interpreter other than a shell, name, reads its
// script from on its standard input, in: the one a < names, or those a cat
// piped to it does. What the line itself gives, a heredoc, a here-string, or
// an echo, and what another program writes are no file.
func fedFiles(name string, in feed) []simple {
	if in.kind != fileFeed && (in.kind != pipeFeed || in.writer == nil || !catches(in.writer.args)) {
		return nil
	}
	return slices.DeleteFunc(feeds(name, in), func(c simple) bool {
		return len(c.args) != 2 || c.args[0] != name || strings.HasPrefix(c.args[1], "<(")
	})
}

// catches says whether a simple command's program is cat.
func catches(args []string) bool {
	i := programAt(args)
	return i < len(args) && path.Base(args[i]) == "cat"
}
