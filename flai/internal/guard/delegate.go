package guard

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// The delegate and its sub-agents run only what their lines show (S-1134).
// The guard judges a command by its words, and a word the shell makes as it
// runs, by a substitution, an expansion, or xargs, may be the command that
// writes, or a flag that has a read write or publish. The line and each script
// it gives a shell are judged, a script file's text among them.

// unset stands for a $ the line holds, so that parse leaves a variable as it
// is written rather than put the value the line gave it in its place.
const unset = "\x00"

// textPrograms are programs that take flai as text or as a file's name, and do not
// run it; find and git run a command only by a flag feeders lists or an alias,
// which the guard refuses.
var textPrograms = []string{"awk", "cat", "du", "echo", "file", "find", "git", "grep", "head", "jq", "ls", "printf", "rg", "sed", "sort", "stat", "tail", "tree", "type", "wc", "which"}

// valued matches a long flag joined to its value, the flag in its group.
var valued = regexp.MustCompile(`^(--[a-z][a-z-]*=)`)

// madeWords says why the shell may run something other than what line, or a
// script's text, shows, or "" when it may not: it holds a command or process
// substitution outside single quotes; a program's name is a word the shell
// makes; or one of flai's words is. A word of flai's in one pair of quotes
// stays one word, and passes when it begins with neither a variable nor a
// flag, as a title or a note does, alone or after --note=.
func madeWords(line string) string {
	const writeOut = "; write each word out, and a title or a note in one pair of quotes, or call the flai MCP tool"
	text := withoutBodies(line)
	if substitutes.MatchString(withoutSingles(text)) {
		return "the line substitutes a command's output, with $(, a backtick, or <(, so the guard cannot tell what it runs; run that command on a line of its own and write out what it gives, and put a note that holds a backtick in single quotes"
	}
	text = strings.ReplaceAll(text, "$", unset)
	inQuotes := func(before, w string) int {
		return strings.Count(text, before+`"`+w+`"`) + strings.Count(text, before+"'"+w+"'")
	}
	quoted := func(w string) bool {
		if flag := valued.FindString(w); flag != "" {
			return inQuotes(flag, w[len(flag):]) > 0 && !strings.Contains(text, w) && !strings.HasPrefix(w[len(flag):], unset)
		}
		n := inQuotes("", w)
		return n > 0 && n == strings.Count(text, w) && !strings.HasPrefix(w, unset) && !strings.HasPrefix(w, "-")
	}
	isFlai := func(w string) bool { return slices.Contains([]string{"flai", "flai.sh"}, path.Base(w)) }
	isVariable := func(w string) bool { return strings.Contains(w, unset) }
	for _, c := range arguments(text) {
		p := programAt(c)
		if p == len(c) {
			continue
		}
		if made := strings.ContainsAny(c[p], "{*?[") && !slices.Contains([]string{"{", "[", "[["}, c[p]); made {
			return fmt.Sprintf("its program, %s, is a word the shell makes as it runs, so the guard cannot tell what it runs; write the program out by its name or path", strings.ReplaceAll(c[p], unset, "$"))
		}
		if f := slices.IndexFunc(c, func(w string) bool { return slices.Contains(feeders, path.Base(w)) }); f >= 0 && strings.Contains(text, "flai") &&
			slices.ContainsFunc(c[f+1:], func(w string) bool { return isFlai(w) || isVariable(w) || runsShell([]string{w}) }) {
			return "the line has another program give flai words, so the guard cannot tell what flai is run with" + writeOut
		}
		if (runsShell(c) || slices.Contains(c, "eval")) && strings.Contains(text, "flai") && strings.ContainsAny(strings.Join(c[p:], " "), unset+"{") {
			return "the line gives a shell a script whose words it expands, so the guard cannot tell what flai is run with" + writeOut
		}
		at := slices.IndexFunc(c, isFlai)
		switch {
		case isVariable(c[p]):
			at = p // it may name flai
		case at < 0 || at > p && slices.Contains(textPrograms, path.Base(c[p])):
			continue
		}
		for _, w := range c[at+1:] {
			if strings.ContainsAny(w, unset+expands+globs) && !quoted(w) {
				return fmt.Sprintf("the shell may make other words of %q, so the guard cannot tell what flai is run with", strings.ReplaceAll(w, unset, "$")) + writeOut
			}
		}
	}
	return ""
}

// madeIn is the first of texts that madeWords refuses, and why.
func madeIn(texts []string) (text, why string) {
	for _, text := range texts {
		if why := madeWords(text); why != "" {
			return text, why
		}
	}
	return "", ""
}

// withoutSingles is text without what stands in single quotes, where the
// shell substitutes nothing. A $' quote, which ends elsewhere, stays.
func withoutSingles(text string) string {
	var out strings.Builder
	double := false
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == '\\' && i+1 < len(text):
			out.WriteString(text[i : i+2])
			i++
			continue
		case c == '"':
			double = !double
		case c == '\'' && !double && (i == 0 || text[i-1] != '$'):
			if end := strings.IndexByte(text[i+1:], '\''); end >= 0 {
				i += end + 1
				continue
			}
		}
		out.WriteByte(text[i])
	}
	return out.String()
}
