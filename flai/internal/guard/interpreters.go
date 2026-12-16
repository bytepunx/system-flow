package guard

import (
	"path"
	"slices"
	"strings"
)

// interpreter is how a program other than a shell that runs scripts is told
// which one (S-0972). The letters are those of its short flags, which it
// reads one by one from a word such as -ne; every letter or long flag named
// in none of the fields takes no value.
type interpreter struct {
	// code are the letters, and codeWords the long flags, that give the
	// program its code, or the module it runs, so that no operand is a script.
	code      string
	codeWords []string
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
	// its first operand, past run, is one only when it reads as a file.
	tool bool
}

// node is how node, and what runs TypeScript as node does, finds its script.
var node = interpreter{code: "ep", codeWords: []string{"--eval", "--print", "--run"}, next: "rC", nextWords: []string{"--require", "--import", "--loader", "--experimental-loader", "--conditions"}}

// awk is how awk finds its program: -f's file, or else its first operand.
var awk = interpreter{file: "f", fileWords: []string{"--file"}, next: "vF", inline: true}

// interpreters are the programs other than a shell that the guard knows to
// run a script file, by name without the version that may end it, as
// python3.12's does.
var interpreters = map[string]interpreter{
	"awk":     awk,
	"bun":     {code: "ep", codeWords: []string{"--eval", "--print"}, next: "r", nextWords: []string{"--preload", "--cwd"}, tool: true},
	"deno":    {next: "c", nextWords: []string{"--config", "--import-map"}, tool: true},
	"gawk":    awk,
	"lua":     {next: "el"},
	"luajit":  {next: "el"},
	"mawk":    awk,
	"node":    node,
	"nodejs":  node,
	"perl":    {code: "eE", next: "IMm", rest: "CdDFiVx"},
	"php":     {code: "rBRE", codeWords: []string{"--run"}, file: "fF", fileWords: []string{"--file"}, next: "cdSt", nextWords: []string{"--define"}},
	"python":  {code: "cm", next: "WX", nextWords: []string{"--check-hash-based-pycs"}},
	"Rscript": {code: "e"},
	"ruby":    {code: "e", next: "CEIr", rest: "FKTWix"},
	"tclsh":   {},
	"ts-node": {code: "ep", codeWords: []string{"--eval", "--print"}, next: "OPr", nextWords: []string{"--project", "--require"}},
	"tsx":     node,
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
	in, ok := interpreters[strings.TrimRight(path.Base(words[0]), "0123456789.")]
	if !ok {
		return "", false
	}
	rest := words[1:]
	after := func(i int) string {
		if i+1 < len(rest) {
			return rest[i+1]
		}
		return ""
	}
	operand := func(w string) string {
		if in.inline || in.tool && path.Ext(w) == "" && !strings.Contains(w, "/") {
			return ""
		}
		return w
	}
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		switch {
		case w == "-":
			return "", !in.inline
		case w == "--":
			return operand(after(i)), false
		case strings.HasPrefix(w, "--"):
			flag, value, valued := strings.Cut(w, "=")
			switch {
			case slices.Contains(in.codeWords, flag):
				return "", false
			case slices.Contains(in.fileWords, flag):
				if valued {
					return value, false
				}
				return after(i), false
			case slices.Contains(in.nextWords, flag) && !valued:
				i++
			}
		case strings.HasPrefix(w, "-"):
			for j, l := range w[1:] {
				left := w[1+j+len(string(l)):]
				if strings.ContainsRune(in.code, l) {
					return "", false
				}
				if strings.ContainsRune(in.file, l) {
					if left != "" {
						return left, false
					}
					return after(i), false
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
		default:
			return operand(w), false
		}
	}
	return "", !in.inline && !in.tool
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
