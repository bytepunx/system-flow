package guard

import (
	"strings"
)

// awkWrites are the files an awk program writes, what > and >> send a print
// or a printf to, and whether it runs a command, with system or a |, as its
// words say (ADR-0414 § 3). A > in a pattern or in parentheses compares.
func awkWrites(text string) wrote {
	a := awkReader{text: text, print: -1}
	for a.at < len(a.text) {
		if a.next(); a.out.unread != "" {
			break
		}
	}
	return a.out
}

// awkReader reads an awk program from at on. depth is how many parentheses
// are open, print the depth of the print or printf being read, -1 outside
// one, and before the last character that is no blank, which tells a pattern
// from a division.
type awkReader struct {
	text         string
	at           int
	depth, print int
	before       byte
	word         string
	out          wrote
}

// next reads one word, string, pattern, comment, or character.
func (a *awkReader) next() {
	c := a.text[a.at]
	begin := a.at
	word := ""
	switch {
	case c == ' ' || c == '\t' || c == '\r':
		a.at++
		return
	case c == '#':
		if end := strings.IndexByte(a.text[a.at:], '\n'); end >= 0 {
			a.at += end
		} else {
			a.at = len(a.text)
		}
		return
	case c == '\\':
		a.at += 2
		return
	case c == '"':
		a.at += max(endOfString(a.text[a.at:]), 1)
	case c == '/' && a.pattern():
		a.skipPattern()
	case awkName(c):
		for a.at < len(a.text) && awkName(a.text[a.at]) {
			a.at++
		}
		word = a.text[begin:a.at]
		switch {
		case word == "print" || word == "printf":
			a.print = a.depth
		case word == "system" && strings.HasPrefix(strings.TrimLeft(a.text[a.at:], " \t"), "("):
			a.out.unread = startsProgram(langAwk, a.text[begin:])
		}
	default:
		a.at++
		a.sign(c, begin)
	}
	a.before, a.word = a.text[min(a.at, len(a.text))-1], word
}

// awkName says whether c is part of a word or a number.
func awkName(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// pattern says whether a / here begins a pattern: after a value it divides.
func (a *awkReader) pattern() bool {
	switch a.word {
	case "print", "printf", "return", "in", "case":
		return true
	}
	return a.before == 0 || !awkName(a.before) && strings.IndexByte(`)]$"`, a.before) < 0
}

// skipPattern goes past the pattern that begins here; a / within brackets
// does not end it.
func (a *awkReader) skipPattern() {
	set := false
	for a.at++; a.at < len(a.text); a.at++ {
		switch c := a.text[a.at]; {
		case c == '\\':
			a.at++
		case c == '[' && !set:
			set = true
			if rest := strings.TrimPrefix(a.text[a.at+1:], "^"); strings.HasPrefix(rest, "]") {
				a.at += len(a.text[a.at+1:]) - len(rest) + 1
			}
		case c == ']':
			set = false
		case c == '/' && !set, c == '\n':
			a.at++
			return
		}
	}
}

// sign reads the character c, at begin: a parenthesis, the end of a print, a
// pipe, or, in a print, where its output goes.
func (a *awkReader) sign(c byte, begin int) {
	switch {
	case c == '(' || c == '[':
		a.depth++
	case c == ')' || c == ']':
		a.depth = max(a.depth-1, 0)
	case c == '{' || c == '}' || c == ';' || c == '\n' && a.before != ',':
		a.print = -1
	case c == '|' && strings.HasPrefix(a.text[a.at:], "|"):
		a.at++
	case c == '|':
		a.out.unread = startsProgram(langAwk, a.text[lineStart(a.text, begin):])
	case c == '>' && a.print == a.depth:
		a.at += len(a.text[a.at:]) - len(strings.TrimLeft(a.text[a.at:], "> \t"))
		end := 0
		if strings.HasPrefix(a.text[a.at:], `"`) {
			end = endOfString(a.text[a.at:])
		}
		after := strings.TrimLeft(a.text[a.at+end:], " \t\r")
		file := a.text[a.at : a.at+end]
		if end == 0 || strings.Contains(file, `\`) || after != "" && strings.IndexByte(";}\n#)", after[0]) < 0 {
			a.out.unread = unnamed(langAwk, a.text[lineStart(a.text, begin):])
			return
		}
		a.out.files = append(a.out.files, file[1:len(file)-1])
		a.at += end
	}
}
