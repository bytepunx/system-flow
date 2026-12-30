package guard

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// shells are the programs that run a script they read, so that a heredoc fed
// to one is read as commands. fish, tcsh, and csh name a command and its
// words as sh does, which is what the guard reads (ADR-0414).
var shells = []string{"sh", "bash", "zsh", "dash", "ksh", "fish", "tcsh", "csh"}

// heredoc is a here-document a line opens: the delimiter that ends its body,
// with quotes removed, whether <<- strips the body's leading tabs, whether the
// delimiter is quoted, so that the shell expands nothing in the body, and the
// body, once the line is read that far.
type heredoc struct {
	delim  string
	tabs   bool
	quoted bool
	body   string
}

// commands splits a shell command line into simple commands, each as its
// words with quotes removed: at ;, &, |, newlines, and the openings of
// subshells and command substitutions. It is not a shell; it is enough to
// find each program a line runs and the words after it. A heredoc's body is
// input, not commands, so it is left out, unless a shell is named on the
// line that opens it, as in bash <<EOF or cat <<EOF | sh, when its body is
// split as a script (S-0246). A redirection's operator stays in its word, so
// that 2>&1, &>f, and >|f split no command, and so does find's and xargs's
// {} (S-0368). A brace splits only as a group's own word, as in { a; b; }: a
// brace expansion such as dir/{a,b}.go stays one word (I-0434). A variable's
// expansion stays in its word as written, $e or ${e}, but a word wholly a
// variable the line gave a literal value before it is that value
// (ADR-0361).
func commands(line string) [][]string {
	var out [][]string
	for _, c := range parse(line) {
		out = append(out, c.words)
	}
	return out
}

// arguments splits a shell command line into simple commands as commands
// does, each as its arguments: its words without its redirections and their
// targets, so that a redirection such as 2>&1 or 2>/dev/null, wherever it
// stands, neither allows nor refuses a command a check judges (I-0230).
func arguments(line string) [][]string {
	var out [][]string
	for _, c := range parse(line) {
		if len(c.args) > 0 {
			out = append(out, c.args)
		}
	}
	return out
}

// simple is one simple command of a line, as parse splits it: its words, its
// arguments, the words without its redirections and their targets, and the
// files its output redirections write, as written (S-0368), and what it
// reads on its standard input. A descriptor duplication, such as 2>&1 or
// >&2, writes no file. cut says a command substitution where a word of its
// own is due ends the words parse gives it, as in rm $(cat list), and joined
// that one within its last argument does, as in rm "a$(cat list)".
type simple struct {
	words, args, targets []string
	in                   feed
	cut, joined          bool
}

// The kinds of standard input a simple command reads, as parse finds them.
const (
	noFeed = iota
	pipeFeed
	fileFeed
	stringFeed
	heredocFeed
	descriptorFeed
)

// feed is what a simple command reads on its standard input: none the line
// shows, a pipe from the command before it, writer, nil when that is not one
// simple command, as in { a; b; } | sh; the file a < redirection names, a
// here-string's word, or a descriptor <& duplicates, as text; or a
// here-document, doc. What a command substitution or a process substitution
// gives is a pipe with no writer. The last redirection on the command decides.
type feed struct {
	kind   int
	text   string
	writer *simple
	doc    *heredoc
}

// The kinds of word a redirection operator written apart from its target
// waits for.
const (
	noTarget = iota
	fileTarget
	dupTarget
	inputTarget
)

// substitution is a command substitution a double quote opens: whether a
// backtick closes it rather than a ), and how many parens are open inside it.
type substitution struct {
	backtick bool
	depth    int
}

// binding is an assignment a word makes, NAME=value: the name, the value with
// quotes removed, and whether the value is literal, holding no expansion and
// made by no command substitution.
type binding struct {
	name, value string
	literal     bool
}

// wholeVariable matches a word that is wholly a variable's expansion, $NAME
// or ${NAME}, its name in the first or the second group.
var wholeVariable = regexp.MustCompile(`^\$(?:([A-Za-z_][A-Za-z0-9_]*)|\{([A-Za-z_][A-Za-z0-9_]*)\})$`)

// parse splits a shell command line into simple commands, as commands
// describes: a > or < outside quotes and arithmetic begins a redirection,
// with the descriptor number or & before it, and its target is the rest of
// its word or, when nothing follows the operator, the next word. Inside a
// double quote, $( and a backtick open a command substitution whose text is
// split as it is outside quotes, and the quote goes on after it closes; $((
// stays literal. A backslash outside quotes is removed and the character
// after it kept in the word, and before a newline it joins the two lines;
// inside a double quote it is removed only before $, a backtick, ", \, or a
// newline. One that ends the line stays. A $ outside quotes and arithmetic
// stays in its word, so that $e and ${e} read as written, but before ( it
// opens a substitution or arithmetic, and before a quote it is dropped. An
// argument that is wholly $NAME or ${NAME} is the value the line last
// assigned NAME before it, as substituted describes (ADR-0361). A # that
// begins a word outside quotes begins a comment, which runs to the line's
// end. A single | feeds the next command a pipe from the one before it, and
// a shell that reads its script on its standard input is followed by the
// commands of that script, as fed reads them (ADR-0361). The string env -S is
// given is split into its words, as spliced describes (ADR-0414). A command
// substitution where a redirection's target is due is that target, as
// madeName.
func parse(line string) []simple {
	var out []simple
	var cur simple
	var word strings.Builder
	inWord := false
	var quote rune
	var subs []substitution
	var pending []*heredoc
	start, arith, skip := 0, 0, 0
	redir, awaits, feeding := -1, noTarget, noFeed
	// from and at are where the word being read begins and ends on the line;
	// opaque says a command substitution or a ( opened inside it
	from, at, opaque := 0, 0, false
	vars := map[string]string{}
	var made []binding
	end := func() {
		if !inWord {
			opaque = false
			return
		}
		w := word.String()
		switch {
		case redir >= 0:
			cur.words = append(cur.words, w)
			if redir > 0 {
				cur.args = append(cur.args, w[:redir])
			}
			target, kind := operator(w[redir:])
			reads := feedOf(w[redir:])
			switch {
			case target == "":
				awaits, feeding = kind, reads
			case kind == fileTarget || kind == dupTarget && !descriptor(target):
				cur.targets = append(cur.targets, target)
			case reads != noFeed:
				cur.in = feed{kind: reads, text: target}
			}
		case awaits != noTarget:
			cur.words = append(cur.words, w)
			if awaits == fileTarget || awaits == dupTarget && !descriptor(w) {
				cur.targets = append(cur.targets, w)
			}
			if feeding != noFeed {
				cur.in = feed{kind: feeding, text: w}
			}
			awaits, feeding = noTarget, noFeed
		default:
			ws := substituted(line[from:at], w, vars)
			cur.words = append(cur.words, ws...)
			cur.args = append(cur.args, ws...)
			if assignment.MatchString(w) {
				name, v, _ := strings.Cut(w, "=")
				made = append(made, binding{name, v, !opaque && !strings.ContainsAny(v, "$`")})
			}
		}
		word.Reset()
		inWord, redir, opaque = false, -1, false
	}
	split := func() {
		end()
		cur.words, cur.args = spliced(cur.words), spliced(cur.args)
		bind(vars, cur.args, made)
		if len(cur.words) > 0 {
			out = append(out, cur)
			out = append(out, fed(cur)...)
		}
		cur, awaits, feeding, made = simple{}, noTarget, noFeed, nil
	}
	// substitutes ends the word before a command substitution, which is the
	// file a redirection waiting for its target writes, or else cuts the
	// command short, or is what a < or <<< waiting for its word reads
	ticked := false
	substitutes := func() {
		apart, redirects := !inWord, inWord && redir >= 0
		if inWord && (awaits == inputTarget || redirects && feedOf(word.String()[redir:]) != noFeed) {
			end()
			cur.in, awaits, feeding = feed{kind: pipeFeed}, noTarget, noFeed
			return
		}
		end()
		switch {
		case awaits == fileTarget:
			cur.targets, awaits = append(cur.targets, madeName), noTarget
		case feeding != noFeed:
			cur.in, awaits, feeding = feed{kind: pipeFeed}, noTarget, noFeed
		case awaits == noTarget && !redirects:
			cur.cut, cur.joined = apart, !apart
		}
	}
	for i, r := range line {
		if i < skip {
			continue
		}
		at = i
		if !inWord {
			from = i
		}
		if n := len(subs) - 1; quote == 0 && n >= 0 {
			switch {
			case subs[n].backtick && r == '`', !subs[n].backtick && r == ')' && subs[n].depth == 0:
				split()
				subs, quote = subs[:n], '"'
				continue
			case !subs[n].backtick && r == '(':
				subs[n].depth++
			case !subs[n].backtick && r == ')':
				subs[n].depth--
			}
		}
		switch {
		case quote == '"' && r == '\\' && i+1 < len(line) && strings.IndexByte("$`\"\\\n", line[i+1]) >= 0:
			if line[i+1] != '\n' {
				word.WriteByte(line[i+1])
				inWord = true
			}
			skip = i + 2
		case quote == '"' && (r == '`' || strings.HasPrefix(line[i:], "$(") && !strings.HasPrefix(line[i:], "$((")):
			if word.Len() == 0 {
				inWord = false
			}
			opaque = true
			substitutes()
			split()
			subs, quote = append(subs, substitution{backtick: r == '`'}), 0
			if r == '$' {
				skip = i + 2
			}
		case quote != 0:
			if r == quote {
				quote = 0
				continue
			}
			word.WriteRune(r)
			inWord = true
		case r == '\\' && i+1 < len(line):
			next, size := utf8.DecodeRuneInString(line[i+1:])
			if next != '\n' {
				word.WriteRune(next)
				inWord = true
			}
			skip = i + 1 + size
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case r == '<' && arith == 0 && strings.HasPrefix(line[i:], "<<") && !strings.HasPrefix(line[i:], "<<<") && !strings.HasSuffix(line[:i], "<"):
			end()
			h, next, ok := opens(line, i)
			if !ok {
				word.WriteString("<<")
				inWord, skip, from = true, i+2, i
				continue
			}
			pending, skip, cur.in = append(pending, h), next, feed{kind: heredocFeed, doc: h}
		case r == '\n' && len(pending) > 0:
			split()
			body, next := bodies(line, i+1, pending)
			if slices.ContainsFunc(out[start:], func(c simple) bool { return runsShell(c.words) }) {
				out = append(out, parse(body)...)
			}
			pending, start, skip = nil, len(out), next
		case r == '(' && strings.HasPrefix(line[i:], "(("):
			arith++
			split()
		case r == ')' && arith > 0 && strings.HasPrefix(line[i:], "))"):
			arith--
			split()
		case (r == '&' || r == '|') && redir >= 0 && line[i-1] == '>', r == '&' && redir >= 0 && line[i-1] == '<':
			word.WriteRune(r)
		case r == '{' && strings.HasPrefix(line[i:], "{}"):
			word.WriteString("{}")
			inWord, skip = true, i+2
		case r == '&' && strings.HasPrefix(line[i+1:], ">"):
			end()
			word.WriteRune(r)
			inWord, from = true, i
		case (r == '{' || r == '}') && (inWord || !group(line[i+1:], r)):
			word.WriteRune(r)
			inWord = true
		case r == '#' && !inWord:
			skip = len(line)
			if end := strings.IndexByte(line[i:], '\n'); end >= 0 {
				skip = i + end
			}
		case r == '|' && !strings.HasPrefix(line[i+1:], "|") && !strings.HasSuffix(line[:i], "|"):
			end()
			var writer *simple
			if len(cur.words) > 0 {
				w := cur
				w.words, w.args = spliced(w.words), spliced(w.args)
				writer = &w
			}
			split()
			cur.in = feed{kind: pipeFeed, writer: writer}
			if strings.HasPrefix(line[i+1:], "&") {
				skip = i + 2
			}
		case r == ';' || r == '&' || r == '|' || r == '\n' || r == '(' || r == ')' || r == '`' || r == '{' || r == '}':
			opaque = r == '(' || r == '`'
			if r == '`' {
				if ticked = !ticked; ticked {
					substitutes()
				}
			}
			if r == '(' {
				end()
				if feeding == fileFeed {
					cur.in, awaits, feeding = feed{kind: pipeFeed}, noTarget, noFeed
				}
			}
			split()
			if r == '\n' {
				start = len(out)
			}
		case r == '$' && strings.HasPrefix(line[i+1:], "("):
			opaque = true
			substitutes()
		case r == '$' && arith > 0:
			// arithmetic's words are no command's, so $ ends a word there
			end()
		case r == '$' && (strings.HasPrefix(line[i+1:], "'") || strings.HasPrefix(line[i+1:], `"`)):
			// $'...' and $"..." quote as ' and " do
		case r == ' ' || r == '\t':
			end()
		default:
			if (r == '>' || r == '<') && arith == 0 && redir < 0 {
				redir = word.Len()
				if strings.Trim(word.String(), "0123456789&") == "" {
					redir = 0
				}
			}
			word.WriteRune(r)
			inWord = true
		}
	}
	at = len(line)
	split()
	return out
}

// madeName stands for a file or a word whose name a command substitution makes.
const madeName = "$(…)"

// spliced is the words of a simple command with the string env -S is given
// split into the words env makes of it, in its place, and with the script
// flock -c is given named to the shell flock runs it in (ADR-0414): env and
// flock count wherever they stand, as refuse finds a program.
func spliced(words []string) []string {
	for i := 0; i < len(words); i++ {
		switch path.Base(words[i]) {
		case "env":
			words = splitEnv(words, i+1)
		case "flock":
			at := i + 1
			for at < len(words) && strings.HasPrefix(words[at], "-") {
				if wrappers["flock"][words[at]] {
					at++
				}
				at++
			}
			if at+2 < len(words) && (words[at+1] == "-c" || words[at+1] == "--command") {
				words = slices.Concat(words[:at+1], []string{"sh", "-c"}, words[at+2:])
			}
		}
	}
	return words
}

// splitEnv is words with each string env's flags from words[at] on give -S,
// or --split-string, or a shorter form of it, split in its place; the flags
// written before S in one word, as in -iS, stay a word of their own. A flag
// with no string after it stays as it is.
func splitEnv(words []string, at int) []string {
	for at < len(words) && len(words[at]) > 1 && words[at][0] == '-' && words[at] != "--" {
		w := words[at]
		before, text, found := "", "", false
		after := at + 1
		if flag, value, valued := strings.Cut(w, "="); strings.HasPrefix(w, "--") {
			found, text = shortens(flag, "--split-string"), value
			if !valued && (found || wrappers["env"][flag]) {
				found = found && after < len(words)
				if found {
					text = words[after]
				}
				after++
			}
		} else if j := strings.IndexAny(w, "SuC"); j > 0 {
			text = w[j+1:]
			if text == "" {
				if after < len(words) {
					text, found = words[after], w[j] == 'S'
				}
				after++
			} else {
				found = w[j] == 'S'
			}
			if j > 1 {
				before = w[:j]
			}
		}
		if !found {
			at = after
			continue
		}
		made := envWords(text)
		if before != "" {
			made = append([]string{before}, made...)
		}
		words = slices.Concat(words[:at], made, words[after:])
		if before != "" {
			at++
		}
	}
	return words
}

// shortens says whether flag is the long flag long, or a shorter form of it,
// as getopt takes one.
func shortens(flag, long string) bool {
	return len(flag) > 2 && strings.HasPrefix(long, flag)
}

// envEscapes are what a backslash and a character stand for in env -S's
// string where it is not the character itself.
var envEscapes = map[byte]string{'f': "\f", 'n': "\n", 'r': "\r", 't': "\t", 'v': "\v"}

// envWords splits the string env -S is given as env does: at blanks outside
// quotes, with quotes removed, a backslash's character kept or read as
// envEscapes says, \_ a blank that splits outside double quotes, and \c, or a
// # that begins a word, ending it. Within single quotes a backslash escapes
// only \ and '. A variable, ${NAME}, stays as written.
func envWords(text string) []string {
	var out []string
	var word strings.Builder
	in := false
	var quote byte
	end := func() {
		if in {
			out = append(out, word.String())
		}
		word.Reset()
		in = false
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		next := byte(0)
		if i+1 < len(text) {
			next = text[i+1]
		}
		switch {
		case c == '\\' && next != 0 && (quote != '\'' || next == '\\' || next == '\''):
			i++
			switch made, escapes := envEscapes[next]; {
			case next == 'c' && quote == 0:
				end()
				return out
			case next == '_' && quote == 0, escapes && quote == 0:
				end()
				continue
			case next == '_':
				word.WriteByte(' ')
			case escapes:
				word.WriteString(made)
			default:
				word.WriteByte(next)
			}
			in = true
		case quote != 0 && c == quote:
			quote = 0
		case quote == 0 && (c == '\'' || c == '"'):
			quote, in = c, true
		case quote == 0 && strings.IndexByte(" \t\n\r\f\v", c) >= 0:
			end()
		case quote == 0 && c == '#' && !in:
			return out
		default:
			word.WriteByte(c)
			in = true
		}
	}
	end()
	return out
}

// substituted is an argument as the shell runs it, given its text on the
// line, raw, and its word with quotes removed, w: when raw is wholly $NAME or
// ${NAME}, the value vars holds for NAME split at blanks, none when it is
// empty, or within double quotes the value as one word; else w. A name vars
// does not hold leaves w as it is.
func substituted(raw, w string, vars map[string]string) []string {
	quoted := len(raw) > 1 && raw[0] == '"' && raw[len(raw)-1] == '"'
	if quoted {
		raw = raw[1 : len(raw)-1]
	}
	m := wholeVariable.FindStringSubmatch(raw)
	if m == nil {
		return []string{w}
	}
	v, ok := vars[m[1]+m[2]]
	switch {
	case !ok:
		return []string{w}
	case quoted:
		return []string{v}
	}
	return strings.Fields(v)
}

// bind keeps in vars the literal values a simple command, with its arguments
// args and the assignments made among them, gives the line's variables: one
// that is only assignments, or a declarer's, as in export e=git, sets each
// name to its value when that is literal and forgets it when not; a bare name
// after local, declare, or typeset, which may make a new, empty variable, is
// forgotten too. An assignment before a program sets nothing after the
// command, and any other command that names a variable among its arguments,
// as read e or for e in does, may set it, so the variable is forgotten.
func bind(vars map[string]string, args []string, made []binding) {
	if len(args) == 0 {
		return
	}
	declares := slices.Contains(declarers, args[0])
	if !declares && len(made) < len(args) {
		for _, a := range args {
			delete(vars, a)
		}
		return
	}
	if declares && args[0] != "export" && args[0] != "readonly" {
		for _, a := range args[1:] {
			delete(vars, a)
		}
	}
	for _, b := range made {
		if b.literal {
			vars[b.name] = b.value
		} else {
			delete(vars, b.name)
		}
	}
}

// group reports whether a { or } that begins a word, with rest the line after
// it, is a group's reserved word rather than part of a brace expansion such as
// {a,b}.go: a word of its own, { followed by a blank or the line's end, and }
// also by ;, &, |, or ) (I-0434). A brace inside a word never is.
func group(rest string, r rune) bool {
	if rest == "" {
		return true
	}
	switch rest[0] {
	case ' ', '\t', '\n':
		return true
	case ';', '&', '|', ')':
		return r == '}'
	}
	return false
}

// operator reads a redirection written from its operator on, as 2>, >>f, or
// >&2: its target, "" when the next word is, and what kind the target is.
func operator(w string) (target string, kind int) {
	w = strings.TrimLeft(w, "0123456789&")
	if rest, ok := strings.CutPrefix(w, "<"); ok {
		return strings.TrimLeft(rest, "<>&"), inputTarget
	}
	w = strings.TrimPrefix(w, ">")
	switch {
	case strings.HasPrefix(w, "&"):
		return w[1:], dupTarget
	case strings.HasPrefix(w, ">"), strings.HasPrefix(w, "|"):
		return w[1:], fileTarget
	}
	return w, fileTarget
}

// feedOf is what a redirection written from its operator on, as <f, 0<f,
// <<<word, or <&3, feeds the command's standard input: a file, a
// here-string, or a descriptor; noFeed when it is no input redirection or
// redirects another descriptor than 0, as 3<f does.
func feedOf(w string) int {
	op := strings.TrimLeft(w, "0123456789")
	if n := w[:len(w)-len(op)]; n != "" && n != "0" {
		return noFeed
	}
	switch {
	case strings.HasPrefix(op, "<<<"):
		return stringFeed
	case strings.HasPrefix(op, "<&"):
		return descriptorFeed
	case strings.HasPrefix(op, "<"):
		return fileFeed
	}
	return noFeed
}

// fed are the commands of the script a shell reads on its standard input,
// when c runs one that does, as shellScript finds it, for the guard to check
// as the line's own (ADR-0361): a here-string's, or what echo or printf
// writes into a pipe to it, split into its commands. A file it reads, as
// sh < f or cat f | sh feed it, is a command that names it to the shell, sh
// f, which refuse reads the file of; and a pipe from any other program, or
// from more than one simple command, is a command that names the program's
// output to the shell, as the shell's process substitution does, sh <(curl
// x), which refuse cannot read. A cat that names no file passes on its own
// input. A heredoc's body is read where parse reads it, and a shell with no
// input the line shows reads none. A shell xargs runs takes its operands from
// xargs's input, which the guard does not read, so its script is named as an
// output it cannot read, sh <(…). An interpreter other than a shell that
// reads its script so is followed by a command that names each file it reads,
// as fedFiles finds them (S-0972).
func fed(c simple) []simple {
	i := programAt(c.args)
	if i == len(c.args) {
		return nil
	}
	if !slices.Contains(shells, path.Base(c.args[i])) {
		if _, stdin := interpreted(c.args[i:]); stdin {
			return fedFiles(c.args[i], c.in)
		}
		return nil
	}
	if _, stdin := shellScript(c.args[i+1:]); !stdin {
		return nil
	}
	if slices.ContainsFunc(c.args[:i], func(w string) bool { return path.Base(w) == "xargs" }) {
		return feeds(c.args[i], feed{kind: pipeFeed})
	}
	return feeds(c.args[i], c.in)
}

// feeds are the commands the script shell reads from in holds, as fed
// describes.
func feeds(shell string, in feed) []simple {
	named := func(file string) simple {
		return simple{words: []string{shell, file}, args: []string{shell, file}}
	}
	switch in.kind {
	case stringFeed:
		return parse(in.text)
	case fileFeed:
		return []simple{named(in.text)}
	case descriptorFeed:
		return []simple{named("<(…)")}
	case pipeFeed:
		if in.writer == nil {
			return []simple{named("<(…)")}
		}
		args := in.writer.args
		i := programAt(args)
		if i == len(args) {
			return nil
		}
		switch path.Base(args[i]) {
		case "echo":
			return parse(echoed(args[i+1:]))
		case "printf":
			return parse(printed(args[i+1:]))
		case "cat":
			var out []simple
			files := positionals(args[i+1:], nil)
			for _, f := range files {
				if f != "-" {
					out = append(out, named(f))
				}
			}
			if len(files) == 0 || slices.Contains(files, "-") {
				out = append(out, feeds(shell, in.writer.in)...)
			}
			return out
		}
		return []simple{named("<(" + strings.Join(args[i:], " ") + ")")}
	}
	return nil
}

// echoFlags matches a word of echo's flags, -n, -e, and -E.
var echoFlags = regexp.MustCompile(`^-[neE]+$`)

// echoed is what echo writes given args, as the guard reads it: the words
// after its flags joined by blanks, each \n in them a newline.
func echoed(args []string) string {
	for len(args) > 0 && echoFlags.MatchString(args[0]) {
		args = args[1:]
	}
	return strings.ReplaceAll(strings.Join(args, " "), `\n`, "\n")
}

// printed is what printf writes given args, as the guard reads it: its
// format as written but for each \n, a newline, then each further argument on
// a line of its own, so that every word it may print is read.
func printed(args []string) string {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return ""
	}
	return strings.Join(append([]string{strings.ReplaceAll(args[0], `\n`, "\n")}, args[1:]...), "\n")
}

// shellValues are a shell's flags that take the next word as their value.
var shellValues = map[string]bool{"-o": true, "+o": true, "-O": true, "+O": true, "--rcfile": true, "--init-file": true}

// shellScript reads the words after a shell's name, rest, for where its
// script is: file is the index in rest of the operand that names the file
// it runs, -1 when none does, and stdin says it reads its script on its
// standard input. Neither holds when -c gives it its script. The first word
// that is not a flag, or follows - or --, names the file, unless -s says
// the script is on standard input and the operands are its arguments.
func shellScript(rest []string) (file int, stdin bool) {
	reads := false
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		switch {
		case w == "-" || w == "--":
			if i+1 < len(rest) && !reads {
				return i + 1, false
			}
			return -1, true
		case shellFlags.MatchString(w), commandFlag(w):
			return -1, false
		case shellValues[w]:
			i++
		case len(w) > 1 && (w[0] == '-' || w[0] == '+'):
			reads = reads || w[0] == '-' && w[1] != '-' && strings.ContainsRune(w, 's')
			if w[1] != '-' && strings.HasSuffix(strings.ToLower(w), "o") {
				// -euo takes the next word, as -o does
				i++
			}
		case reads:
			return -1, true
		default:
			return i, false
		}
	}
	return -1, true
}

// commandFlag says whether w is fish's long flag for -c, with its script or
// before it.
func commandFlag(w string) bool { return w == "--command" || strings.HasPrefix(w, "--command=") }

// commandScript is the script the words after a shell's name, rest, give it
// with -c, or with fish's --command, and whether they give one: the first
// word after the flag that is no flag itself, as in bash -c -e 'x'.
func commandScript(rest []string) (string, bool) {
	for i, w := range rest {
		if _, script, ok := strings.Cut(w, "="); ok && commandFlag(w) {
			return script, true
		}
		if !shellFlags.MatchString(w) && !commandFlag(w) {
			continue
		}
		for i++; i < len(rest); i++ {
			switch f := rest[i]; {
			case shellValues[f]:
				i++
			case len(f) < 2 || f[0] != '-' && f[0] != '+':
				return f, true
			}
		}
		return "", false
	}
	return "", false
}

// programAt is the index in words of a simple command's program word: past
// the reserved words of reservedWords, then as program finds it; len(words)
// when there is none.
func programAt(words []string) int {
	n := 0
	for n < len(words) && slices.Contains(reservedWords, words[n]) {
		n++
	}
	return n + program(words[n:])
}

// descriptor says whether a duplication's target is a descriptor, as in
// >&2, 2>&1-, or >&-, rather than a file, as in >&out.txt.
func descriptor(target string) bool {
	return strings.Trim(strings.TrimSuffix(target, "-"), "0123456789") == ""
}

// opens reads the heredoc operator at line[i:], << or <<-, and the delimiter
// word after it: the heredoc, and where the line goes on after the word. It
// is not one when no word follows.
func opens(line string, i int) (h *heredoc, next int, ok bool) {
	h = &heredoc{}
	j := i + 2
	if j < len(line) && line[j] == '-' {
		h.tabs = true
		j++
	}
	for j < len(line) && (line[j] == ' ' || line[j] == '\t') {
		j++
	}
	var delim strings.Builder
	var quote byte
	for ; j < len(line); j++ {
		c := line[j]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
				continue
			}
			delim.WriteByte(c)
		case c == '\'' || c == '"':
			quote, h.quoted = c, true
		case c == '\\' && j+1 < len(line):
			j++
			h.quoted = true
			delim.WriteByte(line[j])
		case strings.IndexByte(" \t\n;&|<>()`", c) >= 0:
			h.delim = delim.String()
			return h, j, h.delim != ""
		default:
			delim.WriteByte(c)
		}
	}
	h.delim = delim.String()
	return h, j, h.delim != ""
}

// bodies reads the bodies of the heredocs pending, in order, from line[from:]
// on: their text, which each keeps its own of too, and where the line goes on
// after the last one's delimiter. A body with no delimiter runs to the end, as
// in bash.
func bodies(line string, from int, pending []*heredoc) (string, int) {
	var text strings.Builder
	at := from
	for _, h := range pending {
		for at < len(line) {
			l, _, _ := strings.Cut(line[at:], "\n")
			at = min(at+len(l)+1, len(line))
			mark := strings.TrimSuffix(l, "\r")
			if h.tabs {
				mark = strings.TrimLeft(mark, "\t")
			}
			if mark == h.delim {
				break
			}
			if h.tabs {
				l = strings.TrimLeft(l, "\t")
			}
			h.body += l + "\n"
			text.WriteString(l + "\n")
		}
	}
	return text.String(), at
}

// runsShell says whether a simple command names a shell, which reads a
// heredoc fed to it, or piped to it, as a script.
func runsShell(words []string) bool {
	return slices.ContainsFunc(words, func(w string) bool {
		return slices.Contains(shells, path.Base(w))
	})
}
