package guard

import (
	"bytes"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// effect is what a simple command writes, as lineReader finds it: files,
// under the temporary folder or not, in the order it names them; unread, when
// it runs code the guard cannot read, or that writes a file or starts a
// program the guard cannot tell, that code, as a refusal says it, with what to
// write instead; and codes, the text of the code that writes.
type effect struct {
	files  []string
	unread string
	codes  []string
}

// add joins what another command does to e, whose first unread code stands.
func (e *effect) add(o effect) {
	e.files = append(e.files, o.files...)
	e.codes = append(e.codes, o.codes...)
	if e.unread == "" {
		e.unread = o.unread
	}
}

// lineReader reads the simple commands of a line, in their order, for what
// they write (S-0920, ADR-0351, ADR-0414). scripts says it reads the script
// files they run; the assistant's are its run_scripts's to allow and are not
// read. made are the files the commands before wrote, which are not there yet
// as the guard reads the line, or not as they will be, and depth how many
// script files deep it reads.
type lineReader struct {
	g       Guard
	scripts bool
	made    []string
	depth   int
}

// read is what the simple command c does: the targets of its redirections,
// and what its program writes. The program is found past assignments and
// wrappers such as env, sudo, timeout, and xargs; a shell's script, on the
// line or in a file, eval's words, find -exec's command, and the one flai
// kluster exec runs are read command by command, and another interpreter's
// code as judged reads it. A command substitution that stands for an operand
// is a file the guard cannot tell, and so are the operands xargs gives a
// program.
func (r *lineReader) read(c simple) effect {
	e := effect{files: slices.Clone(c.targets)}
	i := programAt(c.args)
	for j, w := range c.args[:i] {
		if path.Base(w) == "time" {
			flags, _ := getopt(c.args[j+1:i], "fo", "output=", "format=")
			e.files = append(e.files, files(flags, "-o", "--output")...)
		}
	}
	name := ""
	if i < len(c.args) && !describes(c.args[:i]) {
		name = path.Base(c.args[i])
		e.add(r.program(c, i))
	}
	if name != "mkdir" {
		// a folder mkdir makes holds no script
		r.made = append(r.made, e.files...)
	}
	return e
}

// describes says whether words, those before a program, have command say
// what the program is, with -v or -V, and not run it.
func describes(words []string) bool {
	i := slices.IndexFunc(words, func(w string) bool { return path.Base(w) == "command" })
	return i >= 0 && slices.ContainsFunc(words[i:], func(w string) bool { return w == "-v" || w == "-V" })
}

// program is what the program of c, its argument i, writes given the
// arguments after it.
func (r *lineReader) program(c simple, i int) effect {
	word, rest := c.args[i], c.args[i+1:]
	name := path.Base(word)
	switch {
	case slices.Contains(shells, name):
		if text, ok := commandScript(rest); ok {
			return r.script(text)
		}
		if at, _ := shellScript(rest); at >= 0 {
			return r.file(rest[at])
		}
		if c.cut {
			return effect{unread: unreadCode("its script is made as the shell runs the line")}
		}
		return effect{}
	case name == "eval":
		if c.cut {
			return effect{unread: unreadCode("its script is made as the shell runs the line")}
		}
		return r.script(strings.Join(rest, " "))
	case word == "source" || word == ".":
		if len(rest) > 0 {
			return r.file(rest[0])
		}
		return effect{}
	case name == "find":
		e := effect{files: findFiles(rest)}
		for j, f := range rest {
			if f == "-exec" || f == "-execdir" || f == "-ok" || f == "-okdir" {
				e.add(r.read(simple{args: rest[j+1:]}))
				break
			}
		}
		return e
	}
	if ran, ok := klusterExecCommand(c.args[i:]); ok {
		return r.read(simple{args: ran})
	}
	if reads := xargsReads(c.args[:i]); reads != "" {
		rest = append(slices.Clone(rest), reads)
	}
	if c.cut && (len(positionals(rest, nil)) > 0 || !slices.Contains(copies, name)) {
		rest = append(slices.Clone(rest), madeName)
	}
	e := effect{files: r.g.operands(name, rest)}
	if name == "sed" || name == "gsed" {
		_, from, _ := sedScripts(rest)
		for _, f := range from {
			if r.makes(f) {
				return effect{unread: unreadCode(madeScript(f))}
			}
		}
	}
	for _, k := range r.g.codeOf(c) {
		if k.file == "" || r.scripts {
			e.add(r.code(k))
		}
	}
	if r.scripts && strings.Contains(word, "/") && temporary(word) {
		e.add(r.run(word))
	}
	return e
}

// script is what the commands of a shell's script do.
func (r *lineReader) script(text string) effect {
	var e effect
	for _, c := range parse(text) {
		e.add(r.read(c))
	}
	return e
}

// code is what another interpreter's code writes.
func (r *lineReader) code(k code) effect {
	if k.file != "" && r.makes(k.file) {
		k.unread = madeScript(k.file)
	}
	w := judged(k)
	e := effect{files: w.files, unread: w.unread}
	if len(w.files) > 0 || w.unread != "" {
		e.codes = []string{k.text}
	}
	return e
}

// file is what the script file name, which a shell runs, does; nothing for
// one the project tracks under its scripts/ folder (ADR-0361).
func (r *lineReader) file(name string) effect {
	switch {
	case !r.scripts:
		return effect{}
	case strings.HasPrefix(name, "<("):
		return effect{unread: unreadCode("its script is another program's output")}
	case r.g.projectScript(name):
		return effect{}
	case r.makes(name):
		return effect{unread: unreadCode(madeScript(name))}
	}
	data, err := r.g.readScript(name)
	return r.text(name, data, err)
}

// text is what the shell script in the file name does, given what reading it
// gave.
func (r *lineReader) text(name string, data []byte, err error) effect {
	reason := unreadable(data, err)
	if reason == "" && r.depth >= scriptDepth {
		reason = tooDeep()
	}
	if reason != "" {
		return effect{unread: unreadCode("its script, " + name + ", " + reason)}
	}
	r.depth++
	defer func() { r.depth-- }()
	return r.script(string(data))
}

// run is what the program at the path name, under the temporary folder, does:
// a script by its #! line, a text with none as the shell reads it, and
// nothing the guard can see for a compiled one.
func (r *lineReader) run(name string) effect {
	if r.makes(name) {
		return effect{unread: unreadCode(madeScript(name))}
	}
	data, err := r.g.readScript(name)
	program := shebang(data)
	in, known := interpreterOf(program)
	switch {
	case errors.Is(err, fs.ErrNotExist), err == nil && (slices.Contains(shells, path.Base(program)) || program == "" && !bytes.ContainsRune(data, 0)):
		return r.text(name, data, err)
	case err != nil || !known:
		return effect{}
	}
	k := code{text: string(data), lang: in.lang, file: name}
	if reason := unreadable(data, nil); reason != "" {
		k.unread = "its script, " + name + ", " + reason
	}
	return r.code(k)
}

// makes says whether a command before wrote the file name, or a folder that
// holds it.
func (r *lineReader) makes(name string) bool {
	name = path.Clean(name)
	return slices.ContainsFunc(r.made, func(f string) bool {
		f = path.Clean(f)
		return f == name || strings.HasPrefix(name, strings.TrimSuffix(f, "/")+"/") || f == "." && !path.IsAbs(name)
	})
}

// madeScript says why the guard cannot read a script an earlier command on
// the line writes.
func madeScript(name string) string {
	return "its script, " + name + ", is written by the line itself"
}
