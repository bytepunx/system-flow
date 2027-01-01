package storygit

import (
	"fmt"
	"slices"
	"strings"
)

// scriptBlock is where the text of one script block of a component lies in its file.
type scriptBlock struct {
	name       string
	start, end int
}

// scriptBlocks are a Svelte component's top-level script blocks, those whose
// tag starts a line, outside HTML comments: at most one "instance" and one
// "module". A block not closed, or a second one of a name, is an error.
func scriptBlocks(src string) ([]scriptBlock, error) {
	var blocks []scriptBlock
	for i := 0; i < len(src); {
		rest := src[i:]
		switch {
		case strings.HasPrefix(rest, "<!--"):
			n := strings.Index(rest, "-->")
			if n < 0 {
				return nil, fmt.Errorf("the comment on line %d is not closed", lineAt(src, i))
			}
			i += n + len("-->")
		case strings.HasPrefix(rest, "<script") && (i == 0 || src[i-1] == '\n') && len(rest) > len("<script") && strings.ContainsRune("> \t\r\n", rune(rest[len("<script")])):
			name, start, ok := scriptTag(src, i+len("<script"))
			n := strings.Index(src[start:], "</script")
			if !ok || n < 0 {
				return nil, fmt.Errorf("the script on line %d is not closed", lineAt(src, i))
			}
			if slices.ContainsFunc(blocks, func(b scriptBlock) bool { return b.name == name }) {
				return nil, fmt.Errorf("line %d starts a second %s script", lineAt(src, i), name)
			}
			blocks = append(blocks, scriptBlock{name: name, start: start, end: start + n})
			i = start + n
		default:
			i++
		}
	}
	return blocks, nil
}

// scriptTag reads a script tag's attributes from i, past its name: the name
// of its block, "module" with the attribute module or context="module", and
// where the block's text starts; ok is false when the tag does not end.
func scriptTag(src string, i int) (name string, start int, ok bool) {
	var quote byte
	var attrs strings.Builder // a quoted value is kept as one word
	for ; i < len(src); i++ {
		switch c := src[i]; {
		case quote != 0:
			if c == quote {
				quote = 0
			} else if strings.IndexByte(" \t\r\n", c) >= 0 {
				c = '_'
			}
			attrs.WriteByte(c)
		case c == '"' || c == '\'':
			quote = c
			attrs.WriteByte(c)
		case c == '>':
			name = "instance"
			for _, attr := range strings.Fields(attrs.String()) {
				if slices.Contains([]string{"module", `context="module"`, `context='module'`, "context=module"}, attr) {
					name = "module"
				}
			}
			return name, i + 1, true
		default:
			attrs.WriteByte(c)
		}
	}
	return "", len(src), false
}

// lexer reads src[pos:end], TypeScript or JavaScript, far enough to tell its
// top-level import statements from text in comments, strings, templates, and
// regular expressions. Where a slash could start a regular expression or
// divide, it goes by the token before it; a reading that goes wrong there
// nearly always ends in a bracket, string, or template left open, which is an
// error, and an import is taken out only when four versions read alike.
type lexer struct {
	src      string
	pos, end int
	imports  []importStmt
	open     []byte // the brackets open at pos, '`' a template whose ${ is open
	prev     string // the token before pos, "" at the start: a word, or one byte
	newline  bool   // whether a line ended between prev and pos
}

// regexAfterMarks are the marks a slash after which starts a regular expression.
const regexAfterMarks = "(,=:[!&|?{;+-*%~^<>"

// regexAfter are the words a slash after which starts a regular expression.
var regexAfter = []string{"return", "typeof", "instanceof", "in", "of", "new", "delete", "void", "throw", "case", "do", "else", "yield", "await"}

// run reads the whole text, and sets l.imports.
func (l *lexer) run() error {
	l.newline = true
	if strings.HasPrefix(l.src[l.pos:l.end], "\ufeff") {
		l.pos += len("\ufeff")
	}
	if strings.HasPrefix(l.src[l.pos:l.end], "#!") {
		l.line()
	}
	for {
		if err := l.space(); err != nil {
			return err
		}
		if l.pos >= l.end {
			break
		}
		if err := l.token(); err != nil {
			return err
		}
	}
	if len(l.open) > 0 {
		return fmt.Errorf("a %q is open at the end of the script", string(l.open[len(l.open)-1]))
	}
	return nil
}

// token reads the token at pos.
func (l *lexer) token() error {
	c, prev, newline := l.src[l.pos], l.prev, l.newline
	l.prev, l.newline = string(c), false
	switch {
	case isWordByte(c):
		start := l.pos
		l.prev = l.word()
		starts := prev == "" || prev == ";" || prev == "}" || newline && prev != "."
		if l.prev == "import" && len(l.open) == 0 && starts {
			return l.importAt(start)
		}
		return nil
	case c == '"' || c == '\'':
		return l.str()
	case c == '`':
		l.pos++
		return l.template()
	case c == '/' && (prev == "" || slices.Contains(regexAfter, prev) || strings.Contains(regexAfterMarks, prev)):
		return l.regex()
	case strings.IndexByte("([{", c) >= 0:
		l.open = append(l.open, c)
	case strings.IndexByte(")]}", c) >= 0:
		return l.close(c)
	}
	l.pos++
	return nil
}

// close reads the closing bracket c at pos; one that closes a template's ${
// goes on reading the template.
func (l *lexer) close(c byte) error {
	n := len(l.open)
	if n == 0 {
		return fmt.Errorf("the %q on line %d closes nothing", string(c), l.at(l.pos))
	}
	open := l.open[n-1]
	if want := map[byte]byte{'(': ')', '[': ']', '{': '}', '`': '}'}[open]; c != want {
		return fmt.Errorf("the %q on line %d closes a %q", string(c), l.at(l.pos), string(open))
	}
	l.open = l.open[:n-1]
	l.pos++
	if open == '`' {
		return l.template()
	}
	return nil
}

// importAt reads the import statement whose word import starts at start and
// ends at pos, and adds it to l.imports. import(), import.meta, and a
// TypeScript import x = are not one, and are read on as any other code.
func (l *lexer) importAt(start int) error {
	open := false
	for {
		if err := l.space(); err != nil {
			return err
		}
		if l.pos >= l.end {
			return fmt.Errorf("the import on line %d does not end", l.at(start))
		}
		switch c := l.src[l.pos]; {
		case c == '"' || c == '\'':
			if err := l.str(); err != nil {
				return err
			}
			if !open {
				return l.importEnd(start)
			}
		case open && c == '}':
			open = false
			l.pos++
		case !open && c == '{':
			open = true
			l.pos++
		case c == '*' || c == ',' || isWordByte(c):
			l.pos++
		case !open && strings.IndexByte("(.=", c) >= 0:
			return nil
		default:
			return fmt.Errorf("the import on line %d holds a %q where none goes", l.at(start), string(c))
		}
	}
}

// importEnd reads what may follow an import's module on its line, its
// attributes, with { type: 'json' }, and its semicolon, and adds the import
// that starts at start.
func (l *lexer) importEnd(start int) error {
	end := l.pos
	l.blanks()
	for _, word := range []string{"with", "assert"} {
		rest := l.src[l.pos:l.end]
		if !strings.HasPrefix(rest, word) || !strings.HasPrefix(strings.TrimSpace(rest[len(word):]), "{") {
			continue
		}
		n := strings.IndexByte(rest, '}')
		if n < 0 {
			return fmt.Errorf("the import on line %d does not end", l.at(start))
		}
		l.pos += n + 1
		end = l.pos
		l.blanks()
		break
	}
	if l.pos < l.end && l.src[l.pos] == ';' {
		l.pos++
		end = l.pos
	}
	l.pos = end
	l.prev, l.newline = ";", false
	l.imports = append(l.imports, importStmt{start: start, end: end, text: l.src[start:end]})
	return nil
}

// blanks passes over spaces and tabs.
func (l *lexer) blanks() {
	for l.pos < l.end && (l.src[l.pos] == ' ' || l.src[l.pos] == '\t') {
		l.pos++
	}
}

// space passes over white space and comments.
func (l *lexer) space() error {
	for l.pos < l.end {
		rest := l.src[l.pos:l.end]
		switch {
		case rest[0] == '\n':
			l.newline = true
			l.pos++
		case strings.IndexByte(" \t\r\f\v", rest[0]) >= 0:
			l.pos++
		case strings.HasPrefix(rest, "//"):
			l.line()
		case strings.HasPrefix(rest, "/*"):
			n := strings.Index(rest[2:], "*/")
			if n < 0 {
				return fmt.Errorf("the comment on line %d is not closed", l.at(l.pos))
			}
			l.newline = l.newline || strings.Contains(rest[:n+2], "\n")
			l.pos += n + 4
		default:
			return nil
		}
	}
	return nil
}

// line passes over the rest of the line, its newline left.
func (l *lexer) line() {
	n := strings.IndexByte(l.src[l.pos:l.end], '\n')
	if n < 0 {
		l.pos = l.end
		return
	}
	l.pos += n
}

// word reads the word at pos.
func (l *lexer) word() string {
	start := l.pos
	for l.pos < l.end && isWordByte(l.src[l.pos]) {
		l.pos++
	}
	return l.src[start:l.pos]
}

// str reads the quoted string at pos.
func (l *lexer) str() error {
	start, quote := l.pos, l.src[l.pos]
	for l.pos++; l.pos < l.end; l.pos++ {
		switch l.src[l.pos] {
		case '\\':
			l.pos++
		case quote:
			l.pos++
			return nil
		case '\n':
			return fmt.Errorf("the string on line %d is not closed", l.at(start))
		}
	}
	return fmt.Errorf("the string on line %d is not closed", l.at(start))
}

// template reads a template's text from pos, past its backquote or the } of
// a ${, to its end or to its next ${, which it leaves open.
func (l *lexer) template() error {
	start := l.pos
	for ; l.pos < l.end; l.pos++ {
		switch l.src[l.pos] {
		case '\\':
			l.pos++
		case '`':
			l.pos++
			l.prev = "`"
			return nil
		case '$':
			if l.pos+1 < l.end && l.src[l.pos+1] == '{' {
				l.pos += 2
				l.open = append(l.open, '`')
				l.prev = "{"
				return nil
			}
		}
	}
	return fmt.Errorf("the template on line %d is not closed", l.at(start))
}

// regex reads the regular expression at pos; its flags are read as a word.
func (l *lexer) regex() error {
	start, class := l.pos, false
	for l.pos++; l.pos < l.end; l.pos++ {
		switch c := l.src[l.pos]; {
		case c == '\\':
			l.pos++
		case c == '\n':
			return fmt.Errorf("the regular expression on line %d is not closed", l.at(start))
		case c == '[':
			class = true
		case c == ']':
			class = false
		case c == '/' && !class:
			l.pos++
			l.prev = "/"
			return nil
		}
	}
	return fmt.Errorf("the regular expression on line %d is not closed", l.at(start))
}

// at is the line of the file that the byte i is on.
func (l *lexer) at(i int) int { return lineAt(l.src, i) }

// lineAt is the line of src that the byte i is on, from 1.
func lineAt(src string, i int) int { return strings.Count(src[:i], "\n") + 1 }

// isWordByte reports whether c is part of an identifier, a keyword, or a number.
func isWordByte(c byte) bool {
	return c == '_' || c == '$' || c >= 0x80 || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}
