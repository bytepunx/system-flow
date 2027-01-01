package guard

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// The delegate and its sub-agents run flai only with words the line shows
// (S-1134). The guard judges a command by its words, and a word the shell
// makes as it runs, by a substitution, an expansion, or xargs, may be a flag
// that has a read write or publish. The line and each script it gives a shell
// are judged, a script file's text among them.

// unset stands for a $ the line holds, so that parse leaves a variable as it
// is written rather than put the value the line gave it in its place.
const unset = "\x00"

// shellWords says why the shell may give flai other words than line, or a
// script's text, shows, or "" when it may not. A word in one pair of quotes stays one word, and
// passes when it begins with neither a variable nor a flag, as a title or a
// note does.
func shellWords(line string) string {
	const writeOut = "; write each of flai's words out, and a title or a note in one pair of quotes, or call the flai MCP tool"
	text := withoutBodies(line)
	if substitutes.MatchString(text) {
		return "the line substitutes a command's output, or holds a backtick or $(, so the guard cannot tell what flai is run with" + writeOut
	}
	text = strings.ReplaceAll(text, "$", unset)
	quoted := func(w string) bool {
		n := strings.Count(text, `"`+w+`"`) + strings.Count(text, "'"+w+"'")
		return n > 0 && n == strings.Count(text, w) && !strings.HasPrefix(w, unset) && !strings.HasPrefix(w, "-")
	}
	for _, c := range arguments(text) {
		named := slices.ContainsFunc(c, func(w string) bool { return strings.Contains(w, "flai") })
		if named && slices.ContainsFunc(c, func(w string) bool { return slices.Contains(feeders, w) }) {
			return "the line has another program give flai words, so the guard cannot tell what flai is run with" + writeOut
		}
		if named && (runsShell(c) || slices.Contains(c, "eval")) && strings.ContainsAny(strings.Join(c, " "), unset+expands+globs) {
			return "the line gives a shell a script whose words it expands, so the guard cannot tell what flai is run with" + writeOut
		}
		at := slices.IndexFunc(c, func(w string) bool { return slices.Contains([]string{"flai", "flai.sh"}, path.Base(w)) })
		if p := programAt(c); at < 0 && p < len(c) && strings.Contains(c[p], unset) {
			at = p // a variable that may name flai
		}
		if at < 0 {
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
