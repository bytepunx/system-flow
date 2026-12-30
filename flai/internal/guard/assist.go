package guard

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// The operator's assistant acts for the operator (S-0970): its role file
// lists what it does when asked, and, under its permissions entries, what it
// does only while the operator's setting, roles.assistant.permissions.<p>,
// is on, or while they allowed <p> for the message its turn answers. Guard's
// Allowed are those, read from AllowEnv in the hook's own environment, which
// flai sets on the turn's process: a command the assistant runs has an
// environment of its own, so it cannot give itself one.

// AllowEnv is the variable that names the permissions the operator allowed
// the assistant for one message, joined by commas.
const AllowEnv = "FLAI_ALLOW"

// AllowedIn are the permissions value, AllowEnv's, names.
func AllowedIn(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' })
}

// assists says whether c is the assistant's own call, and not one of a
// sub-agent of its session.
func assists(c Call) bool { return c.Role == RoleAssist && !c.Subagent }

// allowed says whether the operator allowed the role's permission perm for
// the message its turn answers: the assistant's alone.
func (h held) allowed(perm string) bool {
	return h.file.Role == RoleAssist && slices.Contains(h.g.Allowed, perm)
}

// script says why the assistant's role file refuses it a script file, and
// the setting that would allow it; both "" while its permissions entry with
// scripts: true has its setting on, or allowed for the message.
func (h held) script() (why, needs string) {
	switch on, needs := h.granted(func(p roles.Permission) bool { return p.Scripts }); {
	case on:
		return "", ""
	case needs == "":
		return "it runs a script from a file, and its role file lets it run none", ""
	default:
		return "it runs a script from a file, which needs " + needs + ", " + h.isOff(needs), needs
	}
}

// granted says whether a permissions entry of the role's file that gives
// something, as gives says of it, has its setting on, or allowed for the
// message, and, when none has, the setting that would grant it, "" when no
// entry gives it.
func (h held) granted(gives func(roles.Permission) bool) (on bool, needs string) {
	for _, p := range h.file.Permissions {
		if !gives(p) || h.banned[p.Line] {
			continue
		}
		if _, on := h.setting(p.Setting); on {
			return true, ""
		}
		needs = p.Setting
	}
	return false, needs
}

// closedToShell says why run_commands does not open a file closed names.
const closedToShell = "no permission opens the files that hold its permissions, the host's and the harness's settings, or git's records to a shell command; only the operator changes them"

// closedFolders and closedFiles are the folders and files no permission of
// the assistant's opens to its shell commands, wherever they lie but under
// the temporary folder (S-0972): git's records, the harness's settings, the
// host configuration's folder, the role files, and the manifest, which holds
// its permissions. Each folder is one name or two in order.
var (
	closedFolders = []string{".git", ".claude", ".flai", "workflows/roles"}
	closedFiles   = []string{manifest.File, ".mcp.json", ".claude.json", ".gitconfig"}
)

// closed is the first file the simple command c writes, or folder it makes
// the working directory, so that a later write there names neither, that
// closedFolders or closedFiles hold, "" when there is none. What cp, mv,
// install, and ln take is judged by its own name too, which it keeps in the
// folder they put it in, and a shell's -c script and eval's words command by
// command. A file under the temporary folder counts only when it leads out of
// it, by where it leads, or, by its own name, when the line made a link
// before, links, that it may be written through (ADR-0414 § 6). e is what c
// does: code of its that writes counts when its text names one of them.
func (g Guard) closed(c simple, e effect, links bool) string {
	files := slices.Clone(e.files)
	for _, text := range e.codes {
		if name := closedIn(text); name != "" {
			return name
		}
	}
	if i := programAt(c.args); i < len(c.args) {
		rest := c.args[i+1:]
		script := ""
		switch name := path.Base(c.args[i]); {
		case slices.Contains(shells, name):
			script, _ = commandScript(rest)
		case name == "eval":
			script = strings.Join(rest, " ")
		case name == "cd" || name == "pushd":
			files = append(files, positionals(rest, nil)...)
		case slices.Contains([]string{"cp", "mv", "install", "ln"}, name):
			if outside(files) != "" {
				for _, f := range positionals(rest, copyValues) {
					files = append(files, path.Base(f))
				}
			}
		}
		for _, inner := range parse(script) {
			links = links || makesLink(inner)
			reader := lineReader{g: g}
			if f := g.closed(inner, reader.read(inner), links); f != "" {
				return f
			}
		}
	}
	for _, f := range files {
		if temporary(f) && !links {
			continue
		}
		if closedName(f) || path.IsAbs(f) && closedName(filepath.ToSlash(resolved(filepath.FromSlash(f)))) {
			return f
		}
	}
	return ""
}

// closedName says whether the path file is one of closedFiles, or in one of
// closedFolders, by its own words.
func closedName(file string) bool {
	clean := path.Clean(file)
	return slices.Contains(closedFiles, path.Base(clean)) || slices.ContainsFunc(closedFolders, func(dir string) bool { return strings.Contains("/"+clean+"/", "/"+dir+"/") })
}

// makesLink says whether the simple command c makes links: ln, or cp with a
// flag for one.
func makesLink(c simple) bool {
	i := programAt(c.args)
	if i == len(c.args) {
		return false
	}
	name, rest := path.Base(c.args[i]), c.args[i+1:]
	return name == "ln" || name == "cp" && (flagged(rest, 's', "--symbolic-link") || flagged(rest, 'l', "--link"))
}

// asksAssistant ends a refusal of the assistant's for want of the setting
// needs: how the operator allows it.
func asksAssistant(needs string) string {
	perm, _, _ := roles.ParseSetting(needs)
	return "Ask the operator for " + perm + " in your answer, saying what you want to do and why: they allow it for their next message, or always in your settings. Do not work around it"
}

// flaiScript says whether name is the project's own scripts/flai.sh, which
// builds flai and runs it: the words after it are judged as flai's, so it is
// no script of its own.
func (g Guard) flaiScript(name string) bool {
	return path.Base(name) == "flai.sh" && g.projectScript(name)
}

// operatorsConversations says why no agent sends to the assistant or reads
// its conversations (ADR-0373 § 3, S-0970): what it does is what the operator
// asked, with what they allowed it.
const operatorsConversations = "the conversations with the project's assistant are the operator's, and a message to it has it act as they asked, so no agent reads or sends one"

// askAssistant ends the refusal of a session's own flai assistant.
const askAssistant = "Ask the operator on a thread with thread_open for what you need."

// conversing are the rules that find flai assistant, and the host API's
// assistant methods, on a command line, and no git command.
var conversing = rules{
	flai: func(cmd, _ string, rest []string) (string, string) {
		if cmd == "assistant" || cmd == "hostapi" && strings.HasPrefix(hostAPIMethod(rest), "assistant.") {
			return operatorsConversations, ""
		}
		return "", ""
	},
}

// converses decides on a command line that runs flai assistant or asks the
// host API for one of its methods, by a sub-agent or in a session flai serve
// started, as forgePush does on flai forge push.
func (g Guard) converses(c Call) Verdict {
	return g.operatorsOnly(c, conversing, operatorsConversations, askAssistant, "Put what you need in your final message.")
}
