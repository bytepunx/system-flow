package guard

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// code is a script an interpreter other than a shell runs, or part of one
// (ADR-0414 § 3): its text and the language it is in, the file it is read
// from, "" when the line gives it, and, when the guard cannot read it, why, as
// a refusal says it.
type code struct {
	text, lang, file string
	unread           string
}

// codeOf are the scripts the simple command c has an interpreter other than a
// shell run, as interpreter.read finds them: what its flags or its operand
// give, or what its standard input does, the text the line shows there or a
// file's. A script the project tracks under its scripts/ folder is not read,
// and is none; neither is a module, nor is an interpreter with no script and
// no input the line shows.
func (g Guard) codeOf(c simple) []code {
	i := programAt(c.args)
	if i == len(c.args) {
		return nil
	}
	in, ok := interpreterOf(c.args[i])
	if !ok {
		return nil
	}
	r := in.read(c.args[i+1:])
	var out []code
	for j, text := range r.codes {
		k := code{text: text, lang: in.lang}
		if wholeVariable.MatchString(text) || c.joined && r.last && j == len(r.codes)-1 {
			k.unread = "its code is made as the shell runs the line"
		}
		out = append(out, k)
	}
	for _, f := range r.files {
		out = append(out, g.scriptCode(f, in.lang)...)
	}
	switch {
	case len(out) > 0:
	case c.cut && (r.due || r.stdin || in.inline):
		out = append(out, code{lang: in.lang, unread: "its code is made as the shell runs the line"})
	case r.stdin && slices.ContainsFunc(c.args[:i], func(w string) bool { return path.Base(w) == "xargs" }):
		out = append(out, code{lang: in.lang, unread: "xargs gives it its script"})
	case r.stdin:
		out = g.codeFed(c.in, in.lang)
	}
	return out
}

// codeFed are the scripts in lang that a program reads from in on its
// standard input, as feeds reads a shell's.
func (g Guard) codeFed(in feed, lang string) []code {
	text := func(text string) []code {
		if wholeVariable.MatchString(strings.TrimSpace(text)) {
			return []code{{text: text, lang: lang, unread: "its code is made as the shell runs the line"}}
		}
		return []code{{text: text, lang: lang}}
	}
	switch in.kind {
	case stringFeed:
		return text(in.text)
	case heredocFeed:
		if !in.doc.quoted && (strings.Contains(in.doc.body, "$(") || strings.Contains(in.doc.body, "`")) {
			return []code{{text: in.doc.body, lang: lang, unread: "the shell runs a command in its heredoc, whose delimiter is not quoted"}}
		}
		return text(in.doc.body)
	case fileFeed:
		return g.scriptCode(in.text, lang)
	case descriptorFeed:
		return []code{{lang: lang, unread: "its script comes from a descriptor"}}
	case pipeFeed:
		other := []code{{lang: lang, unread: "its script is another program's output"}}
		if in.writer == nil {
			return other
		}
		args := in.writer.args
		i := programAt(args)
		if i == len(args) || in.writer.cut || in.writer.joined {
			return other
		}
		switch path.Base(args[i]) {
		case "echo":
			return text(echoed(args[i+1:]))
		case "printf":
			return text(printed(args[i+1:]))
		case "cat":
			var out []code
			names := positionals(args[i+1:], nil)
			for _, f := range names {
				if f != "-" {
					out = append(out, g.scriptCode(f, lang)...)
				}
			}
			if len(names) == 0 || slices.Contains(names, "-") {
				out = append(out, g.codeFed(in.writer.in, lang)...)
			}
			return out
		}
		return other
	}
	return nil
}

// scriptCode is the script file name in lang, read under the limits of
// judgeScript; none when the project tracks it under its scripts/ folder.
func (g Guard) scriptCode(name, lang string) []code {
	if g.projectScript(name) {
		return nil
	}
	data, err := g.readScript(name)
	k := code{text: string(data), lang: lang, file: name}
	if reason := unreadable(data, err); reason != "" {
		k.text, k.unread = "", "its script, "+name+", "+reason
	}
	return []code{k}
}

// unreadable says why the guard cannot read a script file, given what
// readScript gave; "" when it can.
func unreadable(data []byte, err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "does not exist"
	case errors.Is(err, errNotRegular):
		return errNotRegular.Error()
	case err != nil:
		return "cannot be read (" + err.Error() + ")"
	case len(data) > scriptLimit:
		return fmt.Sprintf("is over %d KB", scriptLimit>>10)
	}
	return ""
}
