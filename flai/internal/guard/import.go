package guard

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// The operator's assistant clones a repository and imports one as a flai
// project while import_projects is on, or allowed for the message (S-0973):
// git clone and flai import alone, each into or of a folder below one of the
// host's import folders, which only the operator names, with flai serve
// import add (ADR-0035, ADR-0220). Guard's ImportRoots are those, read from
// ImportRootsEnv in the hook's own environment, which flai sets on the turn's
// process beside AllowEnv: an agent's environment does not say which host
// configuration flai serve runs on, so the guard does not look for one. Each
// passes only in a form the guard can read whole: the folder by its full
// path, the flags of a list, and no word the shell could make another.

// ImportRootsEnv is the variable that names the host's import folders to the
// assistant's turn, joined as PATH is.
const ImportRootsEnv = "FLAI_IMPORT_ROOTS"

// ImportRootsIn are the folders value, ImportRootsEnv's, names.
func ImportRootsIn(value string) []string {
	return slices.DeleteFunc(filepath.SplitList(value), func(d string) bool { return d == "" })
}

// cloneFlags and importFlags are the flags the assistant may give git clone
// and flai import, each true for one that takes a value. Those left out name
// a program, a template, a configuration, or a folder of their own, or have
// flai import a project again.
var (
	cloneFlags = map[string]bool{"--branch": true, "-b": true, "--depth": true, "--filter": true, "--no-tags": false, "--origin": true, "-o": true,
		"--progress": false, "--quiet": false, "-q": false, "--recurse-submodules": false, "--single-branch": false, "--no-single-branch": false, "--verbose": false, "-v": false}
	importFlags = map[string]bool{"--commit": false, "--dry-run": false, "--formula": false, "--json": false, "--ref": true, "--trailer": true, "--var": true, "--verbose": false, "-v": false, "--yes": false, "-y": false}
)

// The forms of a clone and an import the guard reads, as a refusal says them.
const (
	cloneForm  = "write it as git clone <repository> <folder>, a command of its own, with the folder's full path and no flag but --branch, --depth, --filter, --no-tags, --origin, --progress, --quiet, --recurse-submodules, --single-branch, --no-single-branch, and --verbose"
	importForm = "write it as flai import <folder> --yes, with the folder's full path and no flag but --commit, --dry-run, --formula, --json, --ref, --trailer, --var, and --verbose"
)

// expands are the characters in a word the shell may make another word of,
// and globs those in a path; the guard does not know which were quoted.
const (
	expands = "$`{\\"
	globs   = "*?["
)

// helperURL matches a repository git reads through a helper program, such as
// ext::<command>.
var helperURL = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9+.-]*::`)

// clones says why git clone, the word at i of words, is not one the
// assistant's import_projects allows, or "" when it is.
func (g Guard) clones(words []string, i int) string {
	if i != 0 || words[0] != "git" || len(words) < 2 || words[1] != "clone" {
		return "the guard cannot read this clone; " + cloneForm
	}
	ops, odd := importOperands(words[2:], cloneFlags)
	switch {
	case odd != "":
		return odd + "; " + cloneForm
	case len(ops) != 2:
		return "it does not name one repository and one folder; " + cloneForm
	case helperURL.MatchString(ops[0]) || strings.ContainsAny(ops[0], globs):
		return fmt.Sprintf("the guard cannot tell what git reads %s with; give the repository's URL or its path", ops[0])
	}
	return g.importPlace(ops[1])
}

// imports says why flai import, with the words after flai, is not one the
// assistant's import_projects allows, or "" when it is.
func (g Guard) imports(rest []string) string {
	if len(rest) == 0 || rest[0] != "import" {
		return "the guard cannot read this import; " + importForm
	}
	ops, odd := importOperands(rest[1:], importFlags)
	switch {
	case odd != "":
		return odd + "; " + importForm
	case len(ops) != 1:
		return "it does not name one folder; " + importForm
	}
	return g.importPlace(ops[0])
}

// importOperands are the words of args that are neither flags nor their values,
// and why they cannot be read, "" when they can: a flag that is not in flags
// or is given without its value, or a word the shell may expand.
func importOperands(args []string, flags map[string]bool) (ops []string, odd string) {
	for i := 0; i < len(args); i++ {
		w := args[i]
		if strings.ContainsAny(w, expands) {
			return nil, fmt.Sprintf("the shell may make another word of %s", w)
		}
		if w == "--" {
			rest := args[i+1:]
			if j := slices.IndexFunc(rest, func(w string) bool { return strings.ContainsAny(w, expands) }); j >= 0 {
				return nil, fmt.Sprintf("the shell may make another word of %s", rest[j])
			}
			return append(ops, rest...), ""
		}
		if !strings.HasPrefix(w, "-") {
			ops = append(ops, w)
			continue
		}
		flag, _, valued := strings.Cut(w, "=")
		takes, ok := flags[flag]
		switch {
		case !ok || valued && !takes:
			return nil, "it may not give " + w
		case takes && !valued:
			if i++; i == len(args) || strings.ContainsAny(args[i], expands) {
				return nil, "the guard cannot read the value of " + w
			}
		}
	}
	return ops, ""
}

// importPlace says why the folder is not one a repository may be cloned into
// or imported from, or "" when it is below one of the host's import folders.
func (g Guard) importPlace(folder string) string {
	if !filepath.IsAbs(folder) || strings.ContainsAny(folder, globs) {
		return fmt.Sprintf("the guard cannot tell which folder %s is; give the folder's full path", folder)
	}
	if g.belowImportRoot(resolved(filepath.Clean(folder))) && g.belowImportRoot(followed(folder)) {
		return ""
	}
	roots := "the host's import folders, " + strings.Join(g.ImportRoots, ", ")
	if len(g.ImportRoots) == 0 {
		roots = "the host's import folders, and it has none"
	}
	return fmt.Sprintf("its folder, %s, is below none of %s; only the operator adds one, with flai serve import add <folder>", folder, roots)
}

// belowImportRoot says whether folder, with its links resolved, is below one
// of the host's import folders, and not one itself.
func (g Guard) belowImportRoot(folder string) bool {
	return slices.ContainsFunc(g.ImportRoots, func(r string) bool {
		return filepath.IsAbs(r) && inside(resolved(filepath.Clean(r)), folder)
	})
}

// followed is the absolute path p as the file system follows it, each .. from
// where the links before it lead, which is not where filepath.Clean, and so
// flai import, takes it when the part before a .. is a link.
func followed(p string) string {
	at := string(filepath.Separator)
	for part := range strings.SplitSeq(p, string(filepath.Separator)) {
		if part == ".." {
			at = filepath.Dir(at)
			continue
		}
		at = resolved(filepath.Join(at, part))
	}
	return at
}

// importing says why the role's file refuses a clone or an import that names
// matches, and the setting that would allow it; both "" when an entry under
// under-import-root names it, its setting is on, and place, why the call
// itself is not one the condition allows, is "". With the setting off and
// the place wrong too, it says both.
func (h held) importing(es []entry, names func(string) bool, place string) (why, needs string) {
	why, needs = h.judge(es, names, func(e roles.Call, _ string, _ manifest.Permissions) bool { return e.When == roles.CondUnderImportRoot })
	switch {
	case place == "":
	case why == "":
		return place, ""
	case needs != "":
		return why + ", and " + place, needs
	}
	return why, needs
}
