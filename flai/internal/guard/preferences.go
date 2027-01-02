package guard

import (
	"cmp"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
)

// The record of the operator's standing preferences is the operator's
// (S-1139, ADR-0433 §9): the delegate decides by it in their place, so an
// agent that wrote it could say how its own question is decided. Every session
// flai serve starts and every sub-agent is refused each way to write it,
// whatever its role, role file, or permissions: flai preference add and strike,
// and flai hostapi preference.strike (S-1140); flai doc save and flai file save
// of it; the host API's methods that save a document; an edit of it; and a
// shell command that writes it, as lineReader finds what one writes. The
// delegate's own session adds, which its role file judges, and strikes none.
// flai preference list is a read, open to all, and the operator's own session
// is not held. The path decides and not what is written, so a record that is
// not there yet, one in a design folder of any name, and one beside a manifest
// that does not read are held alike. The guard reads the line and not what a
// program then writes.

// savesDocument are the host API methods that save a document for the
// dashboard, which take its path in their body, where the guard does not look.
var savesDocument = []string{"doc.save", "file.save"}

// preferenceStrike is the host API method that strikes a preference as the
// operator, for the dashboard.
const preferenceStrike = "preference.strike"

// saveValues are the flags of flai doc save and flai file save that take the
// next word as their value.
var saveValues = map[string]bool{"--config": true, "--hash": true, "--message": true, "--story": true, "--trailer": true}

// operatorsPreferences says why no agent writes the record (ADR-0433).
const operatorsPreferences = "the operator's standing preferences, " + preferences.File + " in the design folder's system folder, tell the delegate how to decide in the operator's place, so an agent that wrote one could have its own question decided; the record is the operator's, who changes it with flai preference in their own shell or as a document on the dashboard, and only the delegate adds to it, with flai preference add (ADR-0433)"

// What a caller refused does instead: a session flai serve started, the
// delegate, and a sub-agent.
const (
	askForPreference  = "Ask the operator on a thread with thread_open, naming the preference and why it should change; flai preference list is open to you."
	addsPreference    = "Add one with flai preference add when the operator's answer reversed your decision, and name an entry that is wrong in your log."
	tellPreference    = "Put the preference you would change, and why, in your final message; flai preference list is open to you."
	unreadPreference  = "so the guard cannot tell whether it changes the operator's standing preferences; write each word of it out"
	unreadRecordWrite = "and the line names the record, so the guard cannot tell whether it writes it; write out the name of each file it writes"
)

// preferenceRecord decides on a call that writes the record, or that may and
// the guard cannot tell, made by a sub-agent or in a session flai serve
// started: the zero Verdict when it writes none of it, for the delegate's own
// flai preference add, and for the operator's own session. The orchestrator's
// refusal names the call, so that its activity document logs it.
func (g Guard) preferenceRecord(c Call) Verdict {
	if !c.Subagent && !g.served(c) {
		return Verdict{}
	}
	var call, what, why string
	switch c.Kind {
	case Shell:
		call, why = g.recordCommand(c)
		what = fmt.Sprintf("run %q", call)
	case FileWrite:
		if file := cmp.Or(c.Path, c.From); g.isRecord("", c.Path) || g.isRecord("", c.From) {
			call, what, why = strings.TrimSpace(c.Name+" "+file), fmt.Sprintf("use %s on %s", c.Name, file), "it writes the record"
		}
	}
	if why == "" {
		return Verdict{}
	}
	if c.Subagent {
		return deny(fmt.Sprintf("a sub-agent (%s) cannot %s: %s; %s. %s", cmp.Or(c.Agent, "unnamed"), what, why, operatorsPreferences, tellPreference))
	}
	instead := askForPreference
	if decides(c) {
		instead = addsPreference
	}
	v := deny(fmt.Sprintf("%s cannot %s: %s; %s. %s", g.who(c), what, why, operatorsPreferences, instead))
	if c.Role == RoleOrchestrate {
		v.Call = call
	}
	return v
}

// recordLine is a command line as the rule reads it: texts are the line and
// each script it gives a shell, in the folders of which it may run, unknown
// when the guard cannot tell one. adds says whether the caller may add a
// preference, and assists whether it is the operator's assistant, whose own
// rule refuses each save of a document it cannot read whole (documents.go).
type recordLine struct {
	g       Guard
	adds    bool
	assists bool
	texts   []string
	folders []string
	unknown bool
}

// recordCommand is the first command of a line that writes the record, or may,
// and why it is refused; both "" when none does. flai's commands are read with
// the variables the line gives a value and then as it is written, as
// answerCommand reads them, and what the other programs write with them alone.
func (g Guard) recordCommand(c Call) (call, why string) {
	line := c.Command
	for _, text := range []string{line, written.Replace(line)} {
		l := &recordLine{g: g, adds: decides(c), assists: c.Role == RoleAssist && !c.Subagent, texts: []string{text}}
		r := rules{flai: l.changes, enters: func(script string) { l.texts = append(l.texts, script) }}
		l.stands(text)
		for _, s := range parse(text) {
			if why, _ := g.refuse(s.args, r); why != "" {
				return shown.Replace(strings.Join(s.words, " ")), why
			}
		}
		l.stands(l.texts[1:]...)
		reader := lineReader{g: g, scripts: true}
		for _, script := range l.texts {
			for _, s := range parse(script) {
				why := l.hides(s.args)
				if why == "" && text == line {
					why = l.writes(s, reader.read(s))
				}
				if why != "" {
					return shown.Replace(strings.Join(s.words, " ")), why
				}
			}
		}
	}
	return "", ""
}

// changes is the rule on a flai command, with its subcommand and the words
// after flai: why it may write the record.
func (l *recordLine) changes(cmd, sub string, rest []string) (why, needs string) {
	switch {
	case cmd == "hostapi" && slices.Contains(savesDocument, hostAPIMethod(rest)):
		return hostAPIMethod(rest) + " is the dashboard's way to save any document, the record among them, and its body names which; save another document with flai doc save or flai file save", ""
	case cmd == "hostapi" && hostAPIMethod(rest) == preferenceStrike, cmd == "preference" && (sub == "add" && !l.adds || sub == "strike"):
		return "it changes the record", ""
	case cmd == "preference" && !slices.Contains([]string{"", "add", "list"}, sub):
		return fmt.Sprintf("%q is no subcommand of flai preference as it stands, %s", shown.Replace(sub), unreadPreference), ""
	case cmd != "doc" && cmd != "file":
		return "", ""
	}
	files := positionals(rest, saveValues)
	files = files[min(2, len(files)):]
	open := strings.ContainsAny(sub, made+spreads)
	if sub != "save" && !open {
		return "", ""
	}
	for _, f := range files {
		switch {
		case l.names(f):
			return "it saves the record", ""
		case !open && !l.assists && strings.ContainsAny(f, made):
			return fmt.Sprintf("the shell may make another path of %q, %s", shown.Replace(f), unreadPreference), ""
		}
	}
	return "", ""
}

// changesRecord says whether words hold one that flai preference add or strike,
// or the host API's strike, is known by, or a file's name that is the record's.
func (l *recordLine) changesRecord(words []string) bool {
	return slices.ContainsFunc(words, func(w string) bool {
		return w == "preference" || w == "strike" || w == preferenceStrike || w == "--applies" || l.names(w)
	})
}

// hides says why a simple command, its arguments args, may write the record
// through flai though no flai command on it does, as hidesAnswer finds a
// decision: its program, or flai's command, is a word the shell makes; a
// substitution cut its words off from their flai; or another program gives
// flai words the line does not show.
func (l *recordLine) hides(args []string) string {
	p := programAt(args)
	if p == len(args) {
		return ""
	}
	after := args[p+1:]
	switch {
	case strings.ContainsAny(args[p], made+spreads) && l.changesRecord(after):
		return fmt.Sprintf("the shell makes its program, %s, %s", shown.Replace(args[p]), unreadPreference)
	case (args[p] == "preference" || args[p] == "hostapi") && l.changesRecord(after):
		return "its words follow a substitution that may name flai, " + unreadPreference
	}
	for i, w := range args {
		if base := path.Base(w); base != "flai" && base != "flai.sh" || i > p && takesFolder(args[p:i]) {
			continue
		}
		cmd, sub, _ := l.g.flaiWords(args[i+1:])
		if strings.ContainsAny(cmd, made+spreads) && l.changesRecord(after) {
			return fmt.Sprintf("the shell makes flai's command, %s, %s", shown.Replace(cmd), unreadPreference)
		}
		before := args[:i]
		if !slices.ContainsFunc(before, func(w string) bool { return slices.Contains(appending, path.Base(w)) }) {
			continue
		}
		// xargs -I may put its input in the place of any word
		replaced := slices.ContainsFunc(before, func(w string) bool { return sub != "" && strings.HasSuffix(w, sub) })
		saves := !l.assists && (cmd == "doc" || cmd == "file") && (sub == "save" || sub == "" || replaced)
		if saves || cmd == "preference" && (sub == "" || replaced) {
			return "another program gives flai " + cmd + " words the line does not show, " + unreadPreference
		}
	}
	return ""
}

// The programs that take a folder away whole, those that read names from
// another's output, and the git commands that write the files they name.
var (
	removers   = []string{"mv", "rm", "rmdir"}
	gitTakes   = []string{"checkout", "mv", "restore", "rm"}
	gitPatches = []string{"am", "apply"}
	// patched matches a line of a patch that names the record.
	patched = regexp.MustCompile(`(?im)^(?:(?:---|\+\+\+|rename (?:from|to)|\*\*\* \w+ file:) |diff --git ).*\bsystem/` + regexp.QuoteMeta(preferences.File))
	// literal matches a string in a program's code that is the record's path
	// whole, as text that only speaks of it is not.
	literal = regexp.MustCompile(`(?i)["'](?:[^"'\s]*/)?` + regexp.QuoteMeta(preferences.File) + `["']`)
)

// writes says why the simple command s, which does e, writes the record, or
// may: it names the record as a file it writes, by its name, a glob, or a
// link; it puts a file of its name into the folder; it takes the folder away;
// git writes it; or the guard cannot tell which files it writes, by a word the
// shell makes, names another program gives, a patch, or code, and the line, the
// patch, or the code names the record.
func (l *recordLine) writes(s simple, e effect) string {
	p := programAt(s.args)
	name, rest := "", []string(nil)
	if p < len(s.args) {
		name, rest = path.Base(s.args[p]), s.args[p+1:]
	}
	const writes = "it writes the record"
	if name == "git" {
		cmd, args := gitSubcommand(rest)
		switch {
		case slices.Contains(gitTakes, cmd) && (slices.ContainsFunc(args, l.names) || slices.ContainsFunc(gitFolders(cmd, args), l.holds)):
			return writes
		case slices.Contains(gitPatches, cmd) && slices.ContainsFunc(l.texts, patched.MatchString):
			return writes
		}
	}
	// what mv moves goes, and its last operand is where
	gone := e.files
	if name == "mv" && len(gone) > 0 {
		gone = gone[:len(gone)-1]
	}
	if slices.Contains(removers, name) && (name != "rm" || recursive(rest)) && slices.ContainsFunc(gone, l.holds) {
		return "it takes away the folder that holds the record"
	}
	for _, f := range e.files {
		switch {
		case l.names(f), name != "rm" && l.receives(f, s.args):
			return writes
		case name == "find" && slices.Contains(rest, "-delete") && l.holds(f) && finds(rest):
			return writes
		case f == patchNames && slices.ContainsFunc(l.texts, patched.MatchString):
			return writes
		case strings.HasPrefix(f, "the files "), f == madeName, strings.Contains(f, "{}"):
			if (name != "find" || finds(rest)) && l.mentions(l.feeds) {
				return "it writes files the line does not name, " + unreadRecordWrite
			}
		case strings.ContainsAny(f, made) && l.mentions(l.names):
			return fmt.Sprintf("the shell makes the name of a file it writes, %q, %s", f, unreadRecordWrite)
		}
	}
	if e.unread != "" && slices.ContainsFunc(append(slices.Clone(e.codes), l.texts...), literal.MatchString) {
		return "the guard cannot tell which files its code writes, and the code names the record; change any other file with your file tools"
	}
	return ""
}

// recursive says whether rm, given rest, takes folders, or may: a flag the
// shell makes counts.
func recursive(rest []string) bool {
	return slices.ContainsFunc(rest, func(w string) bool {
		return strings.ContainsAny(w, made) || w == "--recursive" || strings.HasPrefix(w, "-") && !strings.HasPrefix(w, "--") && strings.ContainsAny(w, "rR")
	})
}

// gitFolders are the words of args, those after git's command cmd, one of
// gitTakes, that may name a folder it writes: checkout's after its --, since one
// before it may be a branch, and mv's but the last, where it moves the others.
func gitFolders(cmd string, args []string) []string {
	switch cmd {
	case "checkout":
		return args[slices.Index(append(slices.Clone(args), "--"), "--"):]
	case "mv":
		return args[:max(0, len(args)-1)]
	}
	return args
}

// finds says whether find, given rest, may find the record by its name: no
// -name or -iname among rest, or one that matches it.
func finds(rest []string) bool {
	named := false
	for i, w := range rest {
		if (w == "-name" || w == "-iname") && i+1 < len(rest) {
			if matches(rest[i+1], preferences.File) {
				return true
			}
			named = true
		}
	}
	return !named
}

// matches says whether the word pattern, in which the shell's globs may
// stand, is name, whatever the case.
func matches(pattern, name string) bool {
	ok, err := path.Match(strings.ToLower(pattern), name)
	return err == nil && ok
}

// mentions says whether a word of the line, or of a script it gives a shell,
// is one that is says it is, as it stands or after a name and an =.
func (l *recordLine) mentions(is func(string) bool) bool {
	for _, text := range l.texts {
		for _, words := range arguments(text) {
			for _, w := range words {
				if _, value, ok := strings.Cut(w, "="); is(w) || ok && is(value) {
					return true
				}
			}
		}
	}
	return false
}

// feeds says whether a program given the word w may give another the record's
// name: w is the record, or the folder it is in.
func (l *recordLine) feeds(w string) bool {
	return l.names(w) || l.names(strings.TrimSuffix(w, "/")+"/"+preferences.File)
}

// receives says whether a command with the arguments args puts a file of the
// record's name in the folder f, where the record is, as cp does given one.
func (l *recordLine) receives(f string, args []string) bool {
	return l.names(strings.TrimSuffix(f, "/")+"/"+preferences.File) && slices.ContainsFunc(args, func(w string) bool {
		return matches(path.Base(w), preferences.File)
	})
}

// holds says whether the folder f, from a folder the line may stand in, has
// the record in it, or in its system folder. What a glob names depends on
// where the line stands, and cd x && rm -rf * is a common line: when a cd
// stands anywhere in the line, before the word, after it, or in a subshell, a
// relative word the shell expands is taken from the folders the line changes
// to alone, and not at all when the guard cannot tell one. So rm -rf des* &&
// cd /tmp passes, as a command given a wider folder does. So does a glob that
// expanded cannot read.
func (l *recordLine) holds(f string) bool {
	if f == "" || strings.ContainsAny(f, made) {
		return false
	}
	stands := l.folders
	if strings.ContainsAny(f, spreads) && !filepath.IsAbs(f) {
		if l.unknown {
			return false
		}
		if len(stands) > 1 {
			stands = stands[1:]
		}
	}
	for _, one := range braced(f, folderLimit) {
		for _, from := range stands {
			folders, _ := expanded(from, one)
			for _, folder := range folders {
				at, _ := l.g.from(from).standing(folder)
				for _, file := range []string{filepath.Join(at, preferences.File), filepath.Join(at, "system", preferences.File)} {
					if _, err := os.Lstat(file); err == nil && l.g.isRecord("", file) {
						return true
					}
				}
			}
		}
	}
	return false
}

// globLimit bounds the parts of a word with a glob that expanded reads folders
// for, so that one such as /*/*/*/*/* does not hold a call up.
const globLimit = 3

// expanded are the files and folders the shell makes of the word w from the
// folder from, w itself when it holds no glob, and whether the guard can tell.
// It reads * and ? alone, in at most globLimit parts of w, and not a **, which
// a shell may take for folders at any depth.
func expanded(from, w string) ([]string, bool) {
	if !strings.ContainsAny(w, spreads) {
		return []string{w}, true
	}
	w = strings.TrimRight(w, "/") // Glob finds nothing for a word that ends in one
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(w, "~/") {
		w = home + w[1:]
	}
	globs := 0
	for part := range strings.SplitSeq(w, "/") {
		if strings.ContainsAny(part, "*?") {
			globs++
		}
	}
	if !filepath.IsAbs(w) {
		if from == "" || strings.ContainsAny(from, spreads) {
			return nil, false
		}
		w = from + "/" + w
	}
	if globs > globLimit || strings.Contains(w, "**") || strings.ContainsAny(w, "{[(\\~") {
		return nil, false
	}
	found, err := filepath.Glob(w)
	return found, err == nil
}

// names says whether the word w is a name of the record from a folder the line
// may stand in: as it is written, by where its links lead, or by a glob or a
// brace expansion the shell makes it of. A word with a $ or a backtick is not.
func (l *recordLine) names(w string) bool {
	if w == "" || strings.ContainsAny(w, made) {
		return false
	}
	for _, one := range braced(w, folderLimit) {
		if !strings.ContainsAny(one, spreads) {
			if l.unknown && l.g.from("").isRecord("", one) || slices.ContainsFunc(l.folders, func(from string) bool { return l.g.isRecord(from, one) }) {
				return true
			}
			continue
		}
		in, last := path.Split(path.Clean(one))
		if matches(last, preferences.File) && (l.unknown && in != "" && l.recordIn("", in) || slices.ContainsFunc(l.folders, func(from string) bool { return l.recordIn(from, in) })) {
			return true
		}
	}
	return false
}

// recordIn says whether a file of the record's name in the folder in, "" or a
// word that ends in a slash, is the record, from the folder from, "" for one
// the guard cannot tell. A folder written with a glob is each folder the shell
// makes of it, as they are before the line runs, so that one the line itself
// makes is not seen. Where the guard cannot tell those, one whose last part
// matches system counts, in the project that what stands before its first glob
// is in.
func (l *recordLine) recordIn(from, in string) bool {
	folders, ok := expanded(from, strings.TrimSuffix(in, "/"))
	if ok {
		return slices.ContainsFunc(folders, func(folder string) bool {
			if in == "" {
				return l.g.isRecord(from, preferences.File)
			}
			return l.g.from(from).isRecord("", folder+"/"+preferences.File)
		})
	}
	start := in[:strings.IndexAny(in, spreads)]
	return matches(path.Base(in), "system") && l.g.from(from).inProject(path.Dir(start+"x"))
}

// braced are the words the shell makes of w by its brace expansions, w alone
// when it holds none with a comma, and at most about limit of them.
func braced(w string, limit int) []string {
	open := strings.LastIndex(w, "{")
	if open < 0 || limit <= 0 {
		return []string{w}
	}
	end := strings.Index(w[open:], "}")
	if end < 0 || !strings.Contains(w[open:open+end], ",") {
		return []string{w}
	}
	var out []string
	for part := range strings.SplitSeq(w[open+1:open+end], ",") {
		out = append(out, braced(w[:open]+part+w[open+end+1:], limit/2)...)
	}
	return out
}

// stands notes the folders texts may have the line stand in: where the session
// does, and each one a cd or its like changes to, from each before it.
func (l *recordLine) stands(texts ...string) {
	if l.folders == nil {
		start := cmp.Or(l.g.Dir, l.g.Root)
		l.folders, l.unknown = []string{start}, start == ""
	}
	for _, text := range texts {
		for _, c := range arguments(text) {
			for _, to := range changes(c) {
				if home, err := os.UserHomeDir(); err == nil && (to == "~" || strings.HasPrefix(to, "~/")) {
					to = home + to[1:]
				}
				if to == "-" || strings.ContainsAny(to, made+spreads+"~") || len(l.folders) > folderLimit {
					l.unknown = true
					continue
				}
				for _, from := range slices.Clone(l.folders) {
					if at, _ := l.g.from(from).standing(to); !slices.Contains(l.folders, at) {
						l.folders = append(l.folders, at)
					}
				}
			}
		}
	}
}

// from is g in a session that stands in the folder dir, or, for "", in one
// the guard cannot tell.
func (g Guard) from(dir string) Guard {
	g.Dir = dir
	if dir == "" {
		g.Root = ""
	}
	return g
}

// isRecord says whether file, taken from the folder dir, or from where the
// session stands for "", is a project's record: operator-preferences.md in a
// folder system, by the name it is given or where its links lead, in whatever
// case, in a checkout or the session's own project. The manifest is not read,
// so that a design folder of any name counts. Where the guard cannot tell which
// folder a bare name is taken from, it is the record.
func (g Guard) isRecord(dir, file string) bool {
	if file == "" {
		return false
	}
	if dir != "" {
		g = g.from(dir)
	}
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(file, "~/") {
		file = home + file[1:]
	}
	at, named := g.standing(file)
	return slices.ContainsFunc([]string{at, named}, func(p string) bool {
		in := filepath.Base(filepath.Dir(p))
		return strings.EqualFold(filepath.Base(p), preferences.File) && (strings.EqualFold(in, "system") || in == ".") && g.inProject(filepath.Dir(p))
	})
}

// inProject says whether the folder p is in a project the rule holds: a
// checkout, whether p is there yet or not, or the project the session stands
// in. One the guard cannot tell counts as in it.
func (g Guard) inProject(p string) bool {
	stands := cmp.Or(g.Dir, g.Root)
	if !filepath.IsAbs(p) {
		if stands == "" {
			return true
		}
		p = filepath.Join(stands, p)
	}
	p = resolved(p)
	in := func(dir string) bool { return dir != "" && (resolved(dir) == p || inside(resolved(dir), p)) }
	if stands == "" || in(g.Root) {
		return true
	}
	// has says whether dir, or a folder above it, holds name, and which
	has := func(dir, name string) string {
		for ; ; dir = filepath.Dir(dir) {
			if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
				return dir
			}
			if filepath.Dir(dir) == dir {
				return ""
			}
		}
	}
	return in(has(stands, manifest.File)) || has(p, ".git") != ""
}
