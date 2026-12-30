package guard

import (
	"regexp"
	"strings"
)

// sedExpansion matches an expansion of the shell's in a sed script given in
// double quotes, whose own words are no sed command.
var sedExpansion = regexp.MustCompile(`\$\{[^}]*\}|\$\(\([^)]*\)\)`)

// sedWrites reads a sed script for the files its w and W commands and its s
// commands' w flags write, and for whether it runs a command, with e or s's e
// flag (ADR-0414 § 4). Where it cannot read on, in a script sed itself would
// refuse, or one the shell completes, runs is true when what is left holds one
// of those letters.
func sedWrites(script string) (files []string, runs bool) {
	s := sedReader{text: sedExpansion.ReplaceAllString(script, "1")}
	for s.at < len(s.text) {
		if !s.command() {
			return s.files, s.runs || strings.ContainsAny(s.text[s.at:], "wWe")
		}
	}
	return s.files, s.runs
}

// sedReader reads a sed script from at on.
type sedReader struct {
	text  string
	at    int
	files []string
	runs  bool
}

// skip goes past every character of set.
func (s *sedReader) skip(set string) {
	for s.at < len(s.text) && strings.IndexByte(set, s.text[s.at]) >= 0 {
		s.at++
	}
}

// line is the rest of the line, past its end.
func (s *sedReader) line() string {
	l, _, _ := strings.Cut(s.text[s.at:], "\n")
	s.at = min(s.at+len(l)+1, len(s.text))
	return l
}

// delimited goes past the text up to delim, and it: a backslash escapes the
// character after it, and in a pattern, regex, delim within brackets is no
// end. false when delim never comes.
func (s *sedReader) delimited(delim byte, regex bool) bool {
	for s.at < len(s.text) {
		c := s.text[s.at]
		s.at++
		switch {
		case c == '\\':
			s.at = min(s.at+1, len(s.text))
		case c == delim:
			return true
		case regex && c == '[':
			s.at += endOfSet(s.text[s.at:], false)
		}
	}
	return false
}

// endOfSet is where the bracket expression ends whose [ text follows, past its
// ], and 0 when it does not end on its line. A ] that comes first, after a ^
// or not, is one of the set, as is each in a class such as [:space:]; escapes
// says a backslash escapes the character after it, as in awk.
func endOfSet(text string, escapes bool) int {
	at := len(text) - len(strings.TrimPrefix(strings.TrimPrefix(text, "^"), "]"))
	for ; at < len(text) && text[at] != '\n'; at++ {
		switch {
		case text[at] == ']':
			return at + 1
		case text[at] == '\\' && escapes:
			at++
		case text[at] == '[' && at+1 < len(text) && strings.IndexByte(":.=", text[at+1]) >= 0:
			if end := strings.Index(text[at+2:], text[at+1:at+2]+"]"); end >= 0 {
				at += end + 3
			}
		}
	}
	return 0
}

// address goes past one address, when there is one: a number, with a step, $,
// or a pattern with its flags. false when a pattern does not end.
func (s *sedReader) address() bool {
	if s.at == len(s.text) {
		return true
	}
	switch c := s.text[s.at]; {
	case c == '$':
		s.at++
	case c == '/':
		s.at++
		if !s.delimited('/', true) {
			return false
		}
		s.skip("IM")
	case c == '\\' && s.at+1 < len(s.text):
		s.at += 2
		if !s.delimited(s.text[s.at-1], true) {
			return false
		}
		s.skip("IM")
	default:
		s.skip("0123456789~+")
	}
	return true
}

// command goes past one command with its addresses, and keeps what it
// writes and runs. false when it cannot read one.
func (s *sedReader) command() bool {
	s.skip(" \t\n;")
	if !s.address() {
		return false
	}
	s.skip(" \t")
	if s.at < len(s.text) && s.text[s.at] == ',' {
		s.at++
		s.skip(" \t")
		if !s.address() {
			return false
		}
	}
	s.skip(" \t!")
	if s.at == len(s.text) {
		return true
	}
	c := s.text[s.at]
	s.at++
	switch {
	case c == 'w' || c == 'W':
		s.files = append(s.files, strings.TrimSpace(s.line()))
	case c == 'e':
		s.runs = true
		s.line()
	case c == 's':
		return s.substitute()
	case c == 'y':
		if s.at == len(s.text) {
			return false
		}
		delim := s.text[s.at]
		s.at++
		from := s.delimited(delim, false)
		return from && s.delimited(delim, false)
	case c == 'a' || c == 'i' || c == 'c':
		// text runs on past a line a backslash ends
		for strings.HasSuffix(s.line(), `\`) && s.at < len(s.text) {
		}
	case c == '#' || c == 'r' || c == 'R':
		s.line()
	case c == 'b' || c == 't' || c == 'T' || c == ':' || c == 'v':
		if end := strings.IndexAny(s.text[s.at:], ";\n}"); end >= 0 {
			s.at += end
		} else {
			s.at = len(s.text)
		}
	case c == 'q' || c == 'Q' || c == 'l' || c == 'L':
		s.skip(" \t0123456789")
	case strings.IndexByte("{}=dDgGhHnNpPxzF", c) >= 0:
	default:
		s.at--
		return false
	}
	return true
}

// substitute goes past an s command, from its delimiter on, and its flags.
func (s *sedReader) substitute() bool {
	if s.at == len(s.text) {
		return false
	}
	delim := s.text[s.at]
	s.at++
	if !s.delimited(delim, true) || !s.delimited(delim, false) {
		return false
	}
	for s.at < len(s.text) {
		switch c := s.text[s.at]; {
		case c == 'w':
			s.at++
			s.files = append(s.files, strings.TrimSpace(s.line()))
			return true
		case c == 'e':
			s.runs = true
		case strings.IndexByte("gpIiMm0123456789", c) < 0:
			return true
		}
		s.at++
	}
	return true
}
