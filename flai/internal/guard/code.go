package guard

import (
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// wrote is what an interpreter's code writes, as judged reads it: the files
// it names in literal paths, and, when it writes one it names otherwise, or
// starts a program or runs text as code, what the guard cannot tell, as a
// refusal says it, with what to write instead.
type wrote struct {
	files  []string
	unread string
}

// The ends of a refusal of code the guard cannot judge: what to write instead.
const (
	namesLiterally = "write the path out as one literal, or print the result and send it to a file with >"
	runsOnTheLine  = "run the program on the line and pipe its output in"
	givesItsCode   = "give the code on the line, in a heredoc with a quoted delimiter such as <<'EOF', or, for a file, write it in one call and run it in the next"
)

// judged reads the script k for what it writes (ADR-0414 § 3). It reads its
// text and no syntax tree, so a call named in a comment or a string counts,
// and code that hides what it calls does not.
func judged(k code) wrote {
	if k.unread != "" {
		return wrote{unread: unreadCode(k.unread)}
	}
	switch k.lang {
	case langAwk:
		return awkWrites(k.text)
	case langTcl:
		return tclWrites(k.text)
	}
	l, ok := languages[k.lang]
	if !ok {
		return wrote{}
	}
	return l().judge(k)
}

// unreadCode is code the guard cannot read, for why.
func unreadCode(why string) string {
	return why + ", so the guard cannot read it (ADR-0414); " + givesItsCode
}

// unnamed is a write by code in lang of a file the guard cannot tell, at the
// call that begins at text.
func unnamed(lang, text string) string {
	return "its " + lang + " code writes a file it names in no literal path, at " + snippet(text) + ", so the guard cannot tell which (ADR-0414); " + namesLiterally
}

// startsProgram is code in lang that starts a program or runs text as code, at the
// call that begins at text.
func startsProgram(lang, text string) string {
	return "its " + lang + " code starts a program or runs text as code, at " + snippet(text) + ", which the guard cannot read (ADR-0414); " + runsOnTheLine
}

// snippet is the start of text, one line of at most 40 characters.
func snippet(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	if r := []rune(line); len(r) > 40 {
		line = string(r[:40]) + "…"
	}
	return strconv.Quote(line)
}

// writing is a call of a language that writes files. call matches its name,
// and paths are the arguments that name what it writes, each as its place and
// its keywords, "1,dst", or ",file" for one given by keyword alone. absent is
// what it writes when it is given none of them, "" for no file. When mode, an
// argument named so too, is not "", the call writes only if mode's value, or
// usual without one, holds one of the letters modes; one that is no literal
// writes, unless readsOnly matches it. The call counts only in a text needs
// matches, and not with arguments unless matches.
type writing struct {
	call         string
	paths        []string
	absent       string
	mode, modes  string
	usual        string
	needs        string
	unless       string
	found, seeks *regexp.Regexp
	spares       *regexp.Regexp
}

// readsOnly matches a mode that is no literal and only reads.
var readsOnly = regexp.MustCompile(`=>|\bfunction\b|^(?:\w+\.)*O_RDONLY$|^\{\s*read:\s*true\s*\}$`)

// language is how the guard finds the writes of code in one language: before
// is what may stand before a call's name, in a character class, writes are
// the calls that write, hides match writes that name no file the guard could
// judge, and runs match what starts a program or runs text as code. quoted
// matches what makes a double-quoted string more than its text, and bare says
// a call may go without parentheses.
type language struct {
	name   string
	before string
	writes []writing
	hides  []*regexp.Regexp
	runs   []*regexp.Regexp
	quoted *regexp.Regexp
	bare   bool
	// more judges what the tables cannot say
	more func(l *language, text string) wrote
}

// patterns compiles each of sources.
func patterns(sources ...string) []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(sources))
	for i, s := range sources {
		out[i] = regexp.MustCompile(s)
	}
	return out
}

// built is l with the patterns of its calls that write compiled, once, when it
// is first asked for, since every flai command would compile them otherwise.
func built(l *language) func() *language {
	return sync.OnceValue(func() *language {
		for i := range l.writes {
			w := &l.writes[i]
			w.found = regexp.MustCompile(`(?:^|[^` + l.before + `])(` + w.call + `)\b\s*(\()?`)
			if w.needs != "" {
				w.seeks = regexp.MustCompile(w.needs)
			}
			if w.unless != "" {
				w.spares = regexp.MustCompile(w.unless)
			}
		}
		return l
	})
}

// judge reads the script k in l, first for what it runs, then for what it
// writes.
func (l *language) judge(k code) wrote {
	for _, re := range l.runs {
		if at := re.FindStringSubmatchIndex(k.text); at != nil {
			return wrote{unread: startsProgram(l.name, k.text[at[2]:])}
		}
	}
	var out wrote
	for _, re := range l.hides {
		if at := re.FindStringSubmatchIndex(k.text); at != nil {
			return wrote{unread: unnamed(l.name, k.text[at[2]:])}
		}
	}
	for _, w := range l.writes {
		if w.seeks != nil && !w.seeks.MatchString(k.text) {
			continue
		}
		for from := 0; from < len(k.text); {
			at := w.found.FindStringSubmatchIndex(k.text[from:])
			if at == nil {
				break
			}
			name, end := from+at[2], from+at[1]
			paren := at[4] >= 0
			from = end
			if paren {
				// the parenthesis may be what stands before the next call's name
				from--
			}
			if !paren && !l.givenBare(k.text, name, end) {
				from = max(from, name+1)
				continue
			}
			args, ok := callArguments(k.text[end:], paren)
			if !ok {
				return wrote{files: out.files, unread: unnamed(l.name, k.text[name:])}
			}
			files, ok := w.judge(l, args)
			out.files = append(out.files, files...)
			if !ok {
				return wrote{files: out.files, unread: unnamed(l.name, k.text[name:])}
			}
		}
	}
	if l.more != nil {
		more := l.more(l, k.text)
		out.files, out.unread = append(out.files, more.files...), more.unread
	}
	return out
}

// statement matches the text before a word where a statement or an expression
// begins, in the languages whose calls may go without parentheses, so that the
// word is a call and not one in a text.
const statement = `(?:^|[;{(=|&\n]|=>|\b(?:and|or|not|if|unless|while|until|then|do|else|begin|return|print|puts|p)\b)\s*`

// atStatement is statement at the end of a text, and bareArgument matches what
// begins an argument that is no quote and no variable, a word, a splat, a
// list, a reference, or a glob.
var (
	atStatement  = regexp.MustCompile(statement + `$`)
	bareArgument = regexp.MustCompile(`^(?:\w|\*[\w$@]|&\w|\[|\\|<[\w$*.~/])`)
)

// givenBare says whether the call text[name:end], which no parenthesis
// follows, is given an argument: a variable, or a quote after a blank; or a
// quote with none before it, which may end a text, or a word or the like after
// one, for a call named with its module or one that begins a statement, since
// any other is a word of a text.
func (l *language) givenBare(text string, name, end int) bool {
	if !l.bare || end == len(text) {
		return false
	}
	call := strings.TrimRight(text[name:end], " \t")
	blank, quote := len(call) < end-name, strings.IndexByte("\"'", text[end]) >= 0
	switch {
	case strings.IndexByte("$@", text[end]) >= 0, quote && blank:
		return true
	case !quote && (!blank || !bareArgument.MatchString(text[end:])):
		return false
	}
	return strings.ContainsAny(call, ".:") || beginsStatement(text, name)
}

// beginsStatement says whether a statement or an expression begins at text[at].
func beginsStatement(text string, at int) bool {
	return atStatement.MatchString(text[max(0, at-40):at])
}

// judge is what the call w writes given its arguments, and false when one is
// a path the guard cannot tell.
func (w writing) judge(l *language, args []string) ([]string, bool) {
	if w.spares != nil && w.spares.MatchString(strings.Join(args, ", ")) {
		return nil, true
	}
	if w.mode != "" {
		mode, given := argument(args, w.mode)
		value, literal := l.literal(mode)
		switch {
		case !given:
			value = w.usual
		case !literal && readsOnly.MatchString(mode):
			return nil, true
		case !literal:
			value = w.modes
		}
		// tarfile's w:gz and r|gz name the compression after the mode
		if i := strings.IndexAny(value, ":|"); i >= 0 {
			value = value[:i]
		}
		if !strings.ContainsAny(value, w.modes) {
			return nil, true
		}
	}
	var out []string
	for _, p := range w.paths {
		text, given := argument(args, p)
		if !given {
			continue
		}
		file, ok := l.file(text)
		if !ok {
			return out, false
		}
		if file != "" {
			out = append(out, file)
		}
	}
	if len(out) == 0 && w.absent != "" {
		out = append(out, w.absent)
	}
	return out, true
}

// keyword matches an argument given by its name, name=value or name: value.
var keyword = regexp.MustCompile(`^([A-Za-z_]\w*)\s*(?:=|:\s)\s*([^=>~].*)$`)

// argument is the argument spec names among args, its place among those with
// no keyword and then its keywords, and whether there is one.
func argument(args []string, spec string) (string, bool) {
	place, names, _ := strings.Cut(spec, ",")
	at, err := strconv.Atoi(place)
	if err != nil {
		at = -1
	}
	n := 0
	for _, a := range args {
		if m := keyword.FindStringSubmatch(strings.ReplaceAll(a, "\n", " ")); m != nil {
			for name := range strings.SplitSeq(names, ",") {
				if name == m[1] {
					return strings.TrimSpace(m[2]), true
				}
			}
			continue
		}
		if n == at {
			return a, true
		}
		n++
	}
	return "", false
}

// noFile matches an argument that names no file: a descriptor's number, an
// output stream, or none.
var noFile = regexp.MustCompile(`^(?:\d+|(?:sys\.|process\.|Bun\.|Deno\.)?std(?:out|err)(?:\.fd|\.fileno\(\)|\(\))?|STD(?:OUT|ERR)|\$std(?:out|err)|None|null|nil|NULL|undefined|)$`)

// wrapped matches a path object made of one string.
var wrapped = regexp.MustCompile(`^(?:pathlib\.)?(?:Path|PurePath|Pathname|Pathname\.new|Bun\.file)\((.*)\)$`)

// file is the path the argument text names, "" when it names no file, and
// whether it is a literal the guard can judge.
func (l *language) file(text string) (string, bool) {
	text = strings.TrimSpace(text)
	if noFile.MatchString(text) {
		return "", true
	}
	if m := wrapped.FindStringSubmatch(text); m != nil {
		text = strings.TrimSpace(m[1])
	}
	name, ok := l.literal(text)
	if rest, found := strings.CutPrefix(name, "php://"); found {
		return "", rest != "" && !strings.HasPrefix(rest, "filter")
	}
	return name, ok && name != ""
}

// stringPrefix matches the letters Python writes before a string.
var stringPrefix = regexp.MustCompile(`^[A-Za-z]{1,2}["']`)

// literal is the value of text when it is one string literal, with nothing in
// it the language fills in, and no escape but of a quote or a backslash.
func (l *language) literal(text string) (string, bool) {
	text = strings.TrimSpace(text)
	raw := false
	if l.name == langPython && stringPrefix.MatchString(text) {
		at := strings.IndexAny(text, `"'`)
		prefix := strings.ToLower(text[:at])
		if strings.Contains(prefix, "f") && strings.Contains(text, "{") {
			return "", false
		}
		raw, text = strings.Contains(prefix, "r"), text[at:]
	}
	if len(text) < 2 || strings.IndexByte("\"'`", text[0]) < 0 || endOfString(text) != len(text) {
		return "", false
	}
	quote, body := text[0], text[1:len(text)-1]
	if triple := strings.Repeat(text[:1], 2); len(body) >= 4 && strings.HasPrefix(body, triple) && strings.HasSuffix(body, triple) {
		body = body[2 : len(body)-2]
	}
	if quote == '`' && (l.name != langNode || strings.Contains(body, "${")) {
		return "", false
	}
	if quote == '"' && l.quoted != nil && l.quoted.MatchString(body) {
		return "", false
	}
	if raw || !strings.Contains(body, `\`) {
		return body, true
	}
	var out strings.Builder
	for i := 0; i < len(body); i++ {
		if body[i] == '\\' {
			if i++; i == len(body) || body[i] != '\\' && body[i] != quote {
				return "", false
			}
		}
		out.WriteByte(body[i])
	}
	return out.String(), true
}

// endOfString is where the string that begins text ends, past its closing
// quote, a backslash escaping the character after it; 0 when it does not.
func endOfString(text string) int {
	quote := text[:1]
	if triple := strings.Repeat(quote, 3); strings.HasPrefix(text, triple) {
		if end := strings.Index(text[3:], triple); end >= 0 {
			return end + 6
		}
	}
	for i := 1; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case quote[0]:
			return i + 1
		}
	}
	return 0
}

// bareEnd matches what ends the arguments of a call with no parentheses,
// beside ; and a line's end.
var bareEnd = regexp.MustCompile(`^(?:\s(?:or|and|if|unless|do|for|while)\b|\s*\|\||\s*&&)`)

// callArguments are the arguments that begin text, split at the commas
// between them: those up to the parenthesis that closes the call, or, with
// paren false, up to where the statement ends. false when they do not end.
func callArguments(text string, paren bool) ([]string, bool) {
	var args []string
	depth, from := 0, 0
	keep := func(to int) {
		if a := strings.TrimSpace(text[from:to]); a != "" || len(args) > 0 {
			args = append(args, a)
		}
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '"' || c == '\'' || c == '`':
			end := endOfString(text[i:])
			if end == 0 {
				return nil, false
			}
			i += end - 1
		case c == '(' || c == '[' || c == '{':
			depth++
		case depth > 0 && (c == ')' || c == ']' || c == '}'):
			depth--
		case c == ')' || !paren && depth == 0 && (c == ';' || c == '\n' || c == '}' || bareEnd.MatchString(text[i:])):
			keep(i)
			return args, true
		case c == ',' && depth == 0:
			args = append(args, strings.TrimSpace(text[from:i]))
			from = i + 1
		}
	}
	keep(len(text))
	return args, !paren
}

// pathReceiver matches a path object made of one string literal at the end
// of the text before a method's name.
var pathReceiver = regexp.MustCompile(`(?:Path|PurePath|Pathname|Pathname\.new)\(\s*("[^"\\]*"|'[^'\\]*')\s*\)\s*$`)

// received is the path of the object a method is called on, given the text
// before the method's name, and whether it is a literal.
func (l *language) received(before string) (string, bool) {
	m := pathReceiver.FindStringSubmatch(before)
	if m == nil {
		return "", false
	}
	return l.literal(m[1])
}

// closedIn is the first of closedFiles and closedFolders that text names, by
// itself or in a path, "" when there is none: what code the assistant gives
// on a line may not write, however it makes the path (ADR-0414 § 6).
func closedIn(text string) string {
	for _, name := range append(append([]string{}, closedFiles...), closedFolders...) {
		for from := 0; ; {
			at := strings.Index(text[from:], name)
			if at < 0 {
				break
			}
			at += from
			from = at + len(name)
			if (at == 0 || !nameByte(text[at-1])) && (from == len(text) || !nameByte(text[from])) {
				return name
			}
		}
	}
	return ""
}

// nameByte says whether c continues a file's name, so that .gitignore and
// .flai-cache are not .git and .flai.
func nameByte(c byte) bool {
	return c == '-' || c == '_' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}
