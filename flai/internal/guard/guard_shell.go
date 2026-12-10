package guard

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// shells are the programs that run a script they read, so that a heredoc fed
// to one is read as commands.
var shells = []string{"sh", "bash", "zsh", "dash", "ksh"}

// heredoc is a here-document a line opens: the delimiter that ends its body,
// with quotes removed, and whether <<- strips the body's leading tabs.
type heredoc struct {
	delim string
	tabs  bool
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
// files its output redirections write, as written (S-0368). A descriptor
// duplication, such as 2>&1 or >&2, writes no file.
type simple struct {
	words, args, targets []string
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
// assigned NAME before it, as substituted describes (ADR-0361).
func parse(line string) []simple {
	var out []simple
	var cur simple
	var word strings.Builder
	inWord := false
	var quote rune
	var subs []substitution
	var pending []heredoc
	start, arith, skip := 0, 0, 0
	redir, awaits := -1, noTarget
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
			if target == "" {
				awaits = kind
			} else if kind == fileTarget || kind == dupTarget && !descriptor(target) {
				cur.targets = append(cur.targets, target)
			}
		case awaits != noTarget:
			cur.words = append(cur.words, w)
			if awaits == fileTarget || awaits == dupTarget && !descriptor(w) {
				cur.targets = append(cur.targets, w)
			}
			awaits = noTarget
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
		bind(vars, cur.args, made)
		if len(cur.words) > 0 {
			out = append(out, cur)
		}
		cur, awaits, made = simple{}, noTarget, nil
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
			pending, skip = append(pending, h), next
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
		case r == ';' || r == '&' || r == '|' || r == '\n' || r == '(' || r == ')' || r == '`' || r == '{' || r == '}':
			opaque = r == '(' || r == '`'
			split()
			if r == '\n' {
				start = len(out)
			}
		case r == '$' && strings.HasPrefix(line[i+1:], "("):
			opaque = true
			end()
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

// descriptor says whether a duplication's target is a descriptor, as in
// >&2, 2>&1-, or >&-, rather than a file, as in >&out.txt.
func descriptor(target string) bool {
	return strings.Trim(strings.TrimSuffix(target, "-"), "0123456789") == ""
}

// opens reads the heredoc operator at line[i:], << or <<-, and the delimiter
// word after it: the heredoc, and where the line goes on after the word. It
// is not one when no word follows.
func opens(line string, i int) (h heredoc, next int, ok bool) {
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
			quote = c
		case c == '\\' && j+1 < len(line):
			j++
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
// on: their text, and where the line goes on after the last one's delimiter.
// A body with no delimiter runs to the end, as in bash.
func bodies(line string, from int, pending []heredoc) (string, int) {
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
