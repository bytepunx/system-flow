package guard

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The operator's assistant writes through flai in its own project alone
// (S-0978). flai acts on the project of the folder it runs in, so a line that
// changes to another folder, or a session whose working directory is one, is
// refused every flai command that writes there. What it files in the
// system-flow project it files from its own, with flai issue new and bump
// --upstream, which name the project the issue came from.

// elsewhere are the folders a line may run a command in, as far as the guard
// can tell, and the first of them that is not in the assistant's project, as
// the line writes it. A subshell, a list, or a loop may undo a change or
// leave it out, so every folder the line changes to counts for the whole
// line, whatever the order.
type elsewhere struct {
	g    Guard
	at   []string
	away string
	// seen is whether at holds where the line starts.
	seen bool
}

// folderLimit is the most folders a line may change among before the guard
// says it cannot tell where it runs flai.
const folderLimit = 32

// comesHome matches a line that begins by changing to a folder and goes on
// only then or after it, so that where the session stands does not matter.
var comesHome = regexp.MustCompile(`^\s*cd\s+[^;&|()<>\n]+(?:&&|;|\n)`)

// enter notes the folders a script's text, or the line, changes to.
func (e *elsewhere) enter(text string) {
	if !e.seen {
		e.seen = true
		start := e.g.Dir
		if start == "" {
			start = e.g.Root
		}
		e.at = []string{start}
		if comesHome.MatchString(text) {
			// where the line starts is left before anything else runs
			if c := arguments(text); len(c) > 0 {
				// to the root alone, since a cd that fails leaves nothing
				if to := changes(c[0]); len(to) == 1 && e.g.Root != "" && filepath.Clean(to[0]) == filepath.Clean(e.g.Root) {
					e.at = []string{to[0]}
				}
			}
		}
		if e.at[0] != "" && !e.g.ours(e.at[0]) {
			e.away = e.at[0]
		}
	}
	for _, c := range arguments(text) {
		for _, to := range changes(c) {
			e.goes(to)
		}
	}
}

// goes adds the folder to, from each folder the line may stand in, and keeps
// the first that is not the project's, or that the guard cannot read.
func (e *elsewhere) goes(to string) {
	if e.away != "" {
		return
	}
	if home, err := os.UserHomeDir(); err == nil && (to == "~" || strings.HasPrefix(to, "~/")) {
		to = home + strings.TrimPrefix(to, "~")
	}
	if strings.HasPrefix(to, "~") || to == "-" || strings.ContainsAny(to, expands+globs) || len(e.at) > folderLimit {
		e.away = to
		return
	}
	for _, from := range slices.Clone(e.at) {
		p := to
		if !filepath.IsAbs(p) {
			p = from + string(filepath.Separator) + to
		}
		if !e.g.ours(p) {
			e.away = to
			return
		}
		if !slices.Contains(e.at, p) {
			e.at = append(e.at, p)
		}
	}
}

// ours says whether the folder p is in this project: below its root, or in a
// worktree of its repository.
func (g Guard) ours(p string) bool {
	if !filepath.IsAbs(p) || g.Root == "" {
		return false
	}
	// cd takes a .. after a link as written, and cd -P from where it leads
	for _, f := range []string{filepath.Clean(p), resolved(p)} {
		if why, _ := g.outside(f); why != inProject {
			return false
		}
	}
	return true
}

// refuses says why the assistant may not write through flai where the line
// runs it, or "" when that is its own project.
func (e *elsewhere) refuses() string {
	if e.away == "" {
		return ""
	}
	return fmt.Sprintf("the line runs in %s, which is no folder of this project as far as the guard can tell, and the assistant writes through flai in this project alone. Run flai on a line of its own, without changing folder, or, when the session stands in another folder, as cd <this project's root, its full path> && flai …; to file an issue in the system-flow project, run flai issue new --upstream, or bump --upstream, from this project", e.away)
}

// The flags of env and sudo that name the folder the command runs in, and
// find's that run one in each folder it finds.
var (
	chdirFlags = map[string][]string{"env": {"-C", "--chdir"}, "sudo": {"-D", "--chdir"}}
	execInDirs = []string{"-execdir", "-okdir"}
	// folderVars are the variables that change which folder cd goes to.
	folderVars = []string{"CDPATH=", "HOME="}
)

// changes are the folders the simple command words changes to, or runs a
// command in: cd's and pushd's operand, "~" for cd with none, env's and
// sudo's folder, and the folders find -execdir starts from. "-" stands for a
// folder the guard cannot tell, cd -'s or one a variable of folderVars
// decides.
func changes(words []string) []string {
	var out []string
	at := programAt(words)
	for at < len(words) && words[at] == "builtin" {
		at += 1 + programAt(words[at+1:])
	}
	for i, w := range words {
		if slices.ContainsFunc(folderVars, func(v string) bool { return strings.HasPrefix(w, v) }) {
			out = append(out, "-")
		}
		for _, flag := range chdirFlags[path.Base(w)] {
			out = append(out, flagFolders(words[i+1:], flag)...)
		}
	}
	if at >= len(words) {
		return out
	}
	rest := words[at+1:]
	switch path.Base(words[at]) {
	case "cd", "pushd":
		to := slices.DeleteFunc(slices.Clone(rest), func(w string) bool { return w != "-" && strings.HasPrefix(w, "-") })
		if len(to) == 0 && words[at] == "cd" {
			to = []string{"~"}
		}
		out = append(out, to...)
	case "find":
		if slices.ContainsFunc(rest, func(w string) bool { return slices.Contains(execInDirs, w) }) {
			for _, w := range rest {
				if strings.HasPrefix(w, "-") && w != "-H" && w != "-L" && w != "-P" {
					break
				}
				if !strings.HasPrefix(w, "-") {
					out = append(out, w)
				}
			}
		}
	}
	return out
}

// bareFlags are the one-letter flags of env and sudo that take no value, which
// a word may join before the one that names the folder, as in env -iC.
const bareFlags = "0AbBEeHiKklnPSsVv"

// flagFolders are the values words give flag, as its next word, after an =,
// or, for a one-letter flag, joined to it, after other flags or not. A long
// flag may be cut short, as in env --chd.
func flagFolders(words []string, flag string) []string {
	var out []string
	for i, w := range words {
		if len(flag) == 2 && strings.HasPrefix(w, "-") {
			w = "-" + strings.TrimLeft(w[1:], bareFlags)
		}
		if name, _, _ := strings.Cut(w, "="); len(flag) > 2 && len(name) > 2 && strings.HasPrefix(flag, name) {
			w = flag + w[len(name):]
		}
		v, ok := strings.CutPrefix(w, flag)
		switch {
		case !ok:
		case v == "" && i+1 < len(words):
			out = append(out, words[i+1])
		case strings.HasPrefix(v, "="):
			out = append(out, v[1:])
		case v != "" && !strings.HasPrefix(flag, "--"):
			out = append(out, v)
		}
	}
	return out
}
