package guard

import (
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// The operator's assistant publishes an npm package from another repository
// on the host while publish_packages is on, or allowed for the message
// (S-0976, ADR-0386), with npm publish, pnpm publish, or yarn publish. Whatever its
// permissions, it publishes none of this project's folders, takes back no
// published version, changes nothing of the operator's npm account, and runs
// no npm version, which commits and tags past commit.go. A publish passes
// only with the package's folder as its operand, by its full path: npm reads
// no --prefix for it, and publishes the working directory, this project's,
// when the line names none.

// packageManagers are the programs the rule reads, by their name or their
// script's, and the manager each is.
var packageManagers = map[string]string{"npm": "npm", "npm-cli.js": "npm", "pnpm": "pnpm", "pnpm.cjs": "pnpm", "pnpm.mjs": "pnpm", "yarn": "yarn", "yarnpkg": "yarn", "yarn.js": "yarn"}

// packageManager is the manager the word w runs, "" for none; corepack and
// npx take a version after the name, as in npm@12.
func packageManager(w string) string {
	name, _, _ := strings.Cut(path.Base(w), "@")
	return packageManagers[name]
}

// npmFlags and yarnFlags are the flags the assistant may give a publish, each
// true for one that takes a value. Those left out name another registry or a
// one-time password, skip the package's scripts or pnpm's checks, publish a
// workspace's packages, or have yarn change the version, which it commits and
// tags. yarn has no dry run, and publishes when given --dry-run.
var (
	npmFlags  = map[string]bool{"--access": true, "--dry-run": false, "--json": false, "--quiet": false, "--silent": false, "--tag": true, "--verbose": false}
	yarnFlags = map[string]bool{"--access": true, "--json": false, "--non-interactive": false, "--silent": false, "--tag": true, "--verbose": false}
)

// publishForm is the form of a publish the guard reads, as a refusal says it.
func publishForm(manager string) string {
	if manager == "yarn" {
		return "write it as yarn publish <folder> --non-interactive, a command of its own, with the full path of the package's folder and no other flag but --access, --json, --silent, --tag, and --verbose"
	}
	return "write it as " + manager + " publish <folder>, a command of its own, with the full path of the package's folder and no flag but --access, --dry-run, --json, --quiet, --silent, --tag, and --verbose"
}

// npmSettings matches what a line may set to have a publish go elsewhere, as
// somebody else, or through another program than its words say.
var npmSettings = regexp.MustCompile(`(?i:\bnpm_(config_\w+|token\b))|\b(NODE_\w+|PNPM_\w+|YARN_\w+|COREPACK_\w+|(HOME|XDG_CONFIG_HOME)=)`)

// npmCredential matches a key of npm's, pnpm's, or yarn's configuration that
// holds a login.
var npmCredential = regexp.MustCompile(`(?i)_auth|_password|npmauth|:(username|certfile|keyfile)\b`)

// npmSubstitutes matches npm, pnpm, or yarn whose command, or a flag's value
// before it, holds a command's output, which the words of the line do not
// show.
var npmSubstitutes = regexp.MustCompile("\\b(npm|pnpm|yarn)\\S*(\\s+-\\S*(\\s+[^-\\s]\\S*)?)*\\s+[^\\s;&|]*(\\$\\(|`)")

// What a command no setting allows the assistant does.
const (
	takesBack = "changes or takes back what is published, which others may use already"
	account   = "changes the operator's npm account, or who may publish its packages"
)

// npmNever are the commands no setting allows the assistant, by their names
// and the aliases the managers take, and what each does. A manager that lacks
// one is refused it all the same.
var npmNever = map[string]string{
	"unpublish": takesBack, "deprecate": takesBack, "undeprecate": takesBack, "dist-tag": takesBack, "dist-tags": takesBack, "tag": takesBack,
	"access": account, "add-user": account, "adduser": account, "author": account, "hook": account, "login": account, "logout": account, "ogr": account, "org": account,
	"owner": account, "profile": account, "team": account, "token": account, "trust": account,
	"stage":   "publishes in steps the guard does not read",
	"version": changesVersion,
	"verison": changesVersion, //nolint:misspell // npm takes it as version
}

// changesVersion says what npm version does, and how the assistant changes a
// package's version instead.
const changesVersion = "commits and tags the version it writes"

// npmOthers are npm's other commands and aliases that begin as one of
// npmNever or publish does, and so are not read as its abbreviation.
var npmOthers = []string{"add", "s", "t", "u", "un", "v"}

// npmReads are the commands whose words name packages or say what to look
// for, and no command, so that npm view npm version is no npm version.
var npmReads = []string{"add", "explain", "help", "i", "info", "install", "list", "ls", "outdated", "search", "show", "v", "view", "why"}

// npmPlainFlags are the managers' flags that take no value, after which the
// next word is the command. After any other flag it may be the flag's value.
var npmPlainFlags = []string{"--", "--global", "--json", "--quiet", "--silent", "--verbose", "--yes", "-g", "-q", "-s", "-y"}

// npmCommands are the words of rest, those after manager, that may be its
// command: the first word that is no flag, and, when that may be a flag's
// value, the next one too; and the command that a command which runs another
// of the manager's, such as yarn workspace <name> or pnpm recursive, is given.
func npmCommands(manager string, rest []string) (commands []string) {
	for i, w := range rest {
		if strings.HasPrefix(w, "-") {
			continue
		}
		commands = append(commands, w)
		if i > 0 && strings.HasPrefix(rest[i-1], "-") && !strings.Contains(rest[i-1], "=") && !slices.Contains(npmPlainFlags, rest[i-1]) {
			continue
		}
		switch manager + " " + w {
		case "pnpm recursive", "pnpm multi", "pnpm m":
			return append(commands, npmCommands(manager, rest[i+1:])...)
		case "yarn workspace", "yarn workspaces":
			// the workspace's name, or run, then the command
			return append(commands, npmCommands(manager, rest[min(i+2, len(rest)):])...)
		}
		return commands
	}
	return commands
}

// npmCommand is the command w stands for when it is publish or one of
// npmNever, "" for any other. npm takes a command in camel case, and
// abbreviated; pnpm and yarn run the script of that name instead.
func npmCommand(manager, w string) string {
	var name strings.Builder
	for _, c := range w {
		if c >= 'A' && c <= 'Z' {
			name.WriteByte('-')
		}
		name.WriteRune(c)
	}
	w = strings.ToLower(name.String())
	if w == "stage" && manager != "npm" {
		return "" // a script often has this name
	}
	if _, never := npmNever[w]; never || w == "publish" {
		return w
	}
	if manager != "npm" || w == "" || slices.Contains(npmOthers, w) {
		return ""
	}
	for _, c := range slices.Sorted(maps.Keys(npmNever)) {
		if strings.HasPrefix(c, w) {
			return c
		}
	}
	if publish := "publish"; strings.HasPrefix(publish, w) {
		return publish
	}
	return ""
}

// npmRun says why the role's file refuses manager, the word at i of words,
// the command it runs, and the setting that would allow it: those of npmNever
// always, and a publish as its entries and publishes judge it. Every other
// command, such as npm install or npm test, passes.
func (h held) npmRun(es []entry, manager string, words []string, i int) (why, needs string) {
	rest := words[i+1:]
	commands := npmCommands(manager, rest)
	last := len(commands) - 1
	// xargs gives a manager with no command one the line does not show
	fed := last < 0 && slices.ContainsFunc(words[:i], func(w string) bool { return path.Base(w) == "xargs" })
	if fed || last >= 0 && strings.ContainsAny(commands[last], expands) || npmSubstitutes.MatchString(h.line) {
		return manager + "'s command is not a word the guard can read, so the guard cannot tell what it does; write it out", ""
	}
	publish := false
	for _, w := range commands {
		c := npmCommand(manager, w)
		publish = publish || c == "publish"
		does := npmNever[c]
		if does == "" && slices.Contains([]string{"config", "c", "set"}, w) && slices.ContainsFunc(rest, npmCredential.MatchString) {
			does = "reads or changes the operator's login in npm's configuration"
		}
		if does == "" {
			continue
		}
		why = fmt.Sprintf("%s %s %s, and no setting allows the assistant that", manager, w, does)
		if does == changesVersion {
			why += "; change the version in package.json, and in the lockfile where it holds it, from the shell, under run_commands, then commit and tag it under commit_repos"
		}
		return why, ""
	}
	if !publish {
		return "", ""
	}
	place := h.publishes(manager, words)
	if place == inProject {
		return "it publishes from this project's main checkout or a story's worktree, or from a folder that holds them, and the assistant publishes only another repository's package, whatever the settings", ""
	}
	return h.placed(es, func(named string) bool { return named == manager+" publish" }, roles.CondOutsideProject, place)
}

// publishes says why the simple command words is not a publish
// outside-project allows, inProject for one of this project's folders, or ""
// when it is one.
func (h held) publishes(manager string, words []string) string {
	if set := npmSettings.FindString(h.line); set != "" {
		return fmt.Sprintf("the line names %s, which may have it publish elsewhere, or as somebody else; leave it out", set)
	}
	if !h.alone(words, npmSettings) || len(words) < 2 || words[1] != "publish" {
		return "the guard cannot tell what this publishes; " + publishForm(manager)
	}
	flags := npmFlags
	if manager == "yarn" {
		flags = yarnFlags
	}
	ops, odd := importOperands(words[2:], flags)
	switch {
	case odd != "":
		return odd + "; " + publishForm(manager)
	case len(ops) != 1:
		return "it does not name one folder, and with none it publishes the working directory, this project's; " + publishForm(manager)
	}
	place, _ := h.g.outside(ops[0])
	if place != "" {
		return place
	}
	if inside(resolved(filepath.Clean(ops[0])), resolved(filepath.Clean(h.g.Root))) {
		return inProject
	}
	if !h.g.folder(ops[0]) {
		return fmt.Sprintf("%s is no folder, and the guard cannot see what is in an archive; name the package's folder", ops[0])
	}
	return ""
}

// folder says whether there is a folder at the absolute path p: Folder's
// answer, or, while it is nil, the file system's.
func (g Guard) folder(p string) bool {
	if g.Folder != nil {
		return g.Folder(p)
	}
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}
