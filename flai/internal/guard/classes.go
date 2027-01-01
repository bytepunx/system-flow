package guard

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// The delegate's classes are the operator's (S-1135, ADR-0433 §4, §7):
// roles.delegate.permissions in the manifest says which threads the delegate
// decides in the operator's place, each class on unless it is false, so an
// agent that changed one could have its own question decided. Every session
// flai serve starts and every sub-agent is refused a change of one, whatever
// its role or permissions: flai manifest set with a key there, or with a word
// the shell makes and the guard cannot read; flai hostapi settings.manifest,
// the dashboard's way to the same command; and an edit of system-flow.yaml
// after which a class reads otherwise than before. Every other setting, and
// every other edit of the file, is left to the other rules, and the operator's
// own session is not held. The guard reads the line and the edit, not what a
// program then writes.

// classesKey is the manifest key the classes stand under.
const classesKey = "roles." + manifest.DelegateRole + ".permissions"

// settingsManifest is the host API method that runs flai manifest set for the
// dashboard.
const settingsManifest = "settings.manifest"

// operatorsClasses says why no agent changes a class (ADR-0433).
const operatorsClasses = "the classes of decision the delegate makes, " + classesKey + " in system-flow.yaml, say which threads it decides in the operator's place, so an agent that changed one could have its own question decided; only the operator changes them, on the delegate's settings page on the dashboard or with flai manifest set in their own shell (ADR-0433)"

// askForClass ends the refusal of a session's own call, and tellClass a
// sub-agent's: what it does instead.
const (
	askForClass = "Ask the operator on a thread with thread_open, naming the class and why it should change."
	tellClass   = "Put the class you need changed, and why, in your final message."
)

// delegateClasses decides on a call that changes one of the delegate's
// classes, or that may and the guard cannot tell, made by a sub-agent or in a
// session flai serve started: the zero Verdict when it changes none or the
// operator's own session makes it. The orchestrator's refusal names the call,
// so that its activity document logs it.
func (g Guard) delegateClasses(c Call) Verdict {
	if !c.Subagent && !g.served(c) {
		return Verdict{}
	}
	var call, what, why string
	switch c.Kind {
	case Shell:
		call, why = g.classCommand(c.Command)
		what = fmt.Sprintf("run %q", call)
	case FileWrite:
		call, what = strings.TrimSpace(c.Name+" "+c.Path), fmt.Sprintf("use %s on %s", c.Name, c.Path)
		why = g.classEdit(c)
	}
	if why == "" {
		return Verdict{}
	}
	if c.Subagent {
		return deny(fmt.Sprintf("a sub-agent (%s) cannot %s: %s; %s. %s", cmp.Or(c.Agent, "unnamed"), what, why, operatorsClasses, tellClass))
	}
	v := deny(fmt.Sprintf("%s cannot %s: %s; %s. %s", g.who(c), what, why, operatorsClasses, askForClass))
	if c.Role == RoleOrchestrate {
		v.Call = call
	}
	return v
}

// isClassKey says whether a manifest key is the classes' own or one of them.
func isClassKey(key string) bool {
	return key == classesKey || strings.HasPrefix(key, classesKey+".")
}

// classKeys are the keys under classesKey that words set, as key=value, or
// unset, as --unset key or --unset=key, each once.
func classKeys(words []string) []string {
	var out []string
	for i, w := range words {
		key, _, sets := strings.Cut(w, "=")
		if key == "--unset" && sets {
			key = w[len("--unset="):]
		}
		sets = sets || i > 0 && words[i-1] == "--unset"
		// flai trims a key's blanks
		if key = strings.TrimSpace(key); sets && isClassKey(key) && !slices.Contains(out, key) {
			out = append(out, key)
		}
	}
	return out
}

// The marks that stand for what the shell expands when a line is read as it
// is written: a $, a backtick, and the < or > of a process substitution.
// parse gives none of them a meaning, so a variable keeps its name though the
// line gave it a value, and a substitution inside double quotes stays in its
// word. written gives the line its marks and shown takes them out again.
const marks = "\x00\x01\x02\x03"

var (
	written = strings.NewReplacer("$", "\x00", "`", "\x01", "<(", "\x02(", ">(", "\x03(")
	shown   = strings.NewReplacer("\x00", "$", "\x01", "`", "\x02", "<", "\x03", ">")
	// unescaped is a line with the backslashes double quotes take out, so
	// that a quoted word of it is found as parse gives it.
	unescaped = strings.NewReplacer(`\"`, `"`, `\$`, `$`, "\\`", "`")
)

// made are the characters by which the shell makes a word, or words, other
// than the one written, wherever they stand in it, and spreads those by which
// it makes several words that begin with what stands before them.
const (
	made    = marks + "$`"
	spreads = "{*?["
)

var (
	// plainKey matches a key, and plainFlag a flag's name, that the shell
	// leaves as written.
	plainKey  = regexp.MustCompile(`^[A-Za-z0-9_. -]*$`)
	plainFlag = regexp.MustCompile(`^-[-A-Za-z]*$`)
	// classWay matches a script that may change a class.
	classWay = regexp.MustCompile(`manifest\s[^;&|\n]*\bset\b|settings\.manifest`)
	// appending are the feeders that add words of their input to a command;
	// find's put a file's name for {} alone.
	appending = []string{"xargs", "parallel"}
	// folderPrograms are programs that, like textPrograms, are given the
	// folder flai and run no flai.
	folderPrograms = []string{"cd", "cp", "diff", "go", "gofmt", "golangci-lint", "make", "mv", "rm", "rsync", "tar"}
)

// classLine is a command line as the rule reads it, for what the words alone
// do not show: texts are the line and each script it gives a shell, in which
// the quotes around a word are found.
type classLine struct {
	g     Guard
	texts []string
}

// classCommand is the first command of a line that changes a class, or may,
// and why it is refused; both "" when none does. The line is read as the other
// rules read it, with the variables it gives a value, so that the refusal
// names the key, and then as it is written, so that a key the shell makes is
// refused whatever the line says it is.
func (g Guard) classCommand(line string) (call, why string) {
	for _, text := range []string{line, written.Replace(line)} {
		l := &classLine{g: g, texts: []string{text}}
		r := rules{flai: l.changes, enters: func(script string) { l.texts = append(l.texts, script) }}
		commands := parse(text)
		shell := slices.ContainsFunc(commands, func(s simple) bool { return runsShell(s.words) })
		for _, s := range commands {
			why, _ := g.refuse(s.args, r)
			if why == "" && shell {
				why = expandsInput(text, s)
			}
			if why == "" {
				why = l.around(text, s.args, false)
			}
			if why == "" {
				continue
			}
			if text != line {
				return line, why
			}
			return strings.Join(s.words, " "), why
		}
	}
	return "", ""
}

// changes is the rule on a flai command, with its subcommand and the words
// after flai: why flai manifest set or flai hostapi may change a class.
func (l *classLine) changes(cmd, sub string, rest []string) (why, needs string) {
	switch {
	case cmd == "hostapi":
		switch m := hostAPIMethod(rest); {
		case m == settingsManifest:
			return settingsManifest + " is the dashboard's way to write any setting of system-flow.yaml, the delegate's classes among them, and an agent that may change another setting does it with flai manifest set", ""
		case strings.ContainsAny(m, made+spreads):
			return fmt.Sprintf("the shell may make another method of %q, such as %s, so the guard cannot tell which one it asks for; write the method out", shown.Replace(m), settingsManifest), ""
		}
	case cmd == "manifest" && strings.ContainsAny(sub, made+spreads):
		return fmt.Sprintf("the shell may make another subcommand of %q, such as set, so the guard cannot tell whether it changes one of %s; write the subcommand out", shown.Replace(sub), classesKey), ""
	case cmd == "manifest":
		// with a key there, a word that is not set may be made one by xargs -I
		if keys := classKeys(rest); len(keys) > 0 {
			return changesKeys(keys), ""
		}
		if w := l.unread(rest); sub == "set" && w != "" {
			return fmt.Sprintf("the shell may make another key, or more words, of %q, so the guard cannot tell whether it changes one of %s; write each key out, and give a value the shell would expand in one pair of quotes", shown.Replace(w), classesKey), ""
		}
	}
	return "", ""
}

// changesKeys is the reason that names the classes a call changes.
func changesKeys(keys []string) string { return "it changes " + strings.Join(keys, ", ") }

// unread is the first of the words after flai, of flai manifest set, that the
// shell may make a key of, or more words, one of them a key; "" when each key
// stands as it is written. A value in one pair of quotes stays one word, and so
// does what a flag's value is: --trailer's and --config's are no keys.
func (l *classLine) unread(rest []string) string {
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		name, value, joined := strings.Cut(w, "=")
		switch {
		case !joined && (w == "--trailer" || w == "--config"):
			if i++; i < len(rest) && strings.ContainsAny(rest[i], made+spreads) && !l.quoted(rest[i]) {
				return rest[i]
			}
			continue
		case name == "--unset" && joined && !plainKey.MatchString(value),
			strings.HasPrefix(name, "-") && !plainFlag.MatchString(name),
			!strings.HasPrefix(name, "-") && !plainKey.MatchString(name):
			return w
		}
		if strings.ContainsAny(value, made) && !l.quoted(w) {
			return w
		}
	}
	return ""
}

// quoted says whether the word w, or the value it gives after its first =,
// stands in one pair of quotes wherever the line and its scripts hold it, as
// "$x", key="$x", and '{"a":"$x"}' do.
func (l *classLine) quoted(w string) bool {
	pairs := func(text, before, w string) int {
		return strings.Count(text, before+`"`+w+`"`) + strings.Count(text, before+"'"+w+"'")
	}
	name, value, joined := strings.Cut(w, "=")
	found := false
	for _, as := range l.texts {
		for _, text := range []string{as, unescaped.Replace(as)} {
			whole := pairs(text, "", w)
			if strings.Count(text, w) > whole {
				return false
			}
			if joined {
				if strings.Count(text, value) > whole+pairs(text, "", value) {
					return false
				}
				// flaiWords joins a flag before the command to its value
				found = found || pairs(text, name+"=", value)+pairs(text, name+" ", value) > 0
			}
			found = found || whole > 0
		}
	}
	return found
}

// around says why a simple command of text, with its arguments args, may
// change a class though no word flai on it, as refuse reads one, does: it
// names a class's key to a program the guard does not read, such as one the
// shell makes, or that a substitution cut off from its flai; xargs gives flai
// words the line does not show; or the shell expands the script it gives
// another. "" when it may not. The scripts a shell or eval is given on the
// line are read too, with feeds for one that xargs gives words, since -I puts
// its input in place of any part of them.
func (l *classLine) around(text string, args []string, feeds bool) string {
	known, fed, keys, p := false, false, classKeys(args), programAt(args)
	among := func(words []string, programs ...string) bool {
		return slices.ContainsFunc(words, func(w string) bool { return slices.Contains(programs, path.Base(w)) })
	}
	// runs says whether the word flai at i may be the program that runs, and
	// not a folder's name given to another
	runs := func(i int) bool {
		return i == p || among(args[:i], appending...) && !among(args[:i], textPrograms...) && !among(args[:i], folderPrograms...)
	}
	for i, w := range args {
		if base := path.Base(w); base != "flai" && base != "flai.sh" {
			continue
		}
		cmd, _, _ := l.g.flaiWords(args[i+1:])
		own := slices.Contains(l.g.Commands, cmd)
		known = known || own
		// a word that is no command of flai's may become one
		open := cmd == "manifest" || cmd == "hostapi" || len(keys) > 0 || !own && runs(i)
		fed = fed || open && (feeds || among(args[:i], appending...))
	}
	switch {
	case fed:
		return "another program gives flai words the line does not show, so the guard cannot tell whether they change one of " + classesKey + "; write the words out"
	case !known && len(keys) > 0 && p < len(args) && !slices.Contains(textPrograms, path.Base(args[p])):
		return changesKeys(keys)
	}
	for i, w := range args {
		var script string
		switch base := path.Base(w); {
		case slices.Contains(shells, base):
			script, _ = commandScript(args[i+1:])
		case base == "eval":
			script = strings.Join(args[i+1:], " ")
		}
		if script == "" {
			continue
		}
		if why := expandedFirst(text, script); why != "" {
			return why
		}
		for _, inner := range arguments(script) {
			if why := l.around(script, inner, feeds || among(args[:i], appending...)); why != "" {
				return why
			}
		}
	}
	return ""
}

// expandedFirst says why a script that text gives a shell may hold other words
// than the guard reads: the shell that runs text expands it first, as it does
// one in double quotes, and it may change a class. "" when it may not.
func expandedFirst(text, script string) string {
	if !strings.ContainsAny(script, made) || !classWay.MatchString(script) || strings.Contains(text, "'"+script+"'") {
		return ""
	}
	return "the shell expands the script before another shell runs it, so the guard cannot tell whether it changes one of " + classesKey + "; give the script in single quotes, or write its words out"
}

// expandsInput is expandedFirst on what the simple command s of text reads or
// feeds to a shell: a here-document whose delimiter is not quoted, a
// here-string, or what echo or printf writes into a pipe.
func expandsInput(text string, s simple) string {
	if s.in.doc != nil && !s.in.doc.quoted {
		if why := expandedFirst("", s.in.doc.body); why != "" {
			return why
		}
	}
	if !runsShell(s.args) {
		return ""
	}
	if s.in.kind == stringFeed {
		return expandedFirst(text, s.in.text)
	}
	if s.in.writer != nil {
		for _, w := range s.in.writer.args {
			if why := expandedFirst(text, w); why != "" {
				return why
			}
		}
	}
	return ""
}

// TextEdit is one change a file write makes to its file's text, in terms of
// no harness: it puts New where Old stands, everywhere with All, or at the
// file's end with End. An Old of "" stands for the whole text, so that the
// zero TextEdit empties the file, as deleting it or moving it away does.
type TextEdit struct {
	Old, New string
	All, End bool
}

// editPlaces is the most results of an edit whose Old stands in several
// places that the guard judges.
const editPlaces = 16

// results are the texts e may leave of text: one for each place Old stands,
// since a patch may say by other means which it is, and none when it stands
// nowhere. Where Old does not stand as written, its lines are looked for
// whatever blanks begin and end them, as OpenCode does first.
func (e TextEdit) results(text string) []string {
	switch {
	case e.End:
		return []string{strings.TrimRight(text, "\n") + "\n" + e.New + "\n"}
	case e.Old == "":
		return []string{e.New}
	case e.All && strings.Contains(text, e.Old):
		return []string{strings.ReplaceAll(text, e.Old, e.New)}
	}
	var out []string
	for at := 0; len(out) <= editPlaces; at++ {
		i := strings.Index(text[at:], e.Old)
		if i < 0 {
			break
		}
		at += i
		out = append(out, text[:at]+e.New+text[at+len(e.Old):])
	}
	if len(out) > 0 {
		return out
	}
	trimmed := func(lines []string) []string {
		out := make([]string, len(lines))
		for i, l := range lines {
			out[i] = strings.TrimSpace(l)
		}
		return out
	}
	lines, old := strings.Split(text, "\n"), trimmed(strings.Split(strings.Trim(e.Old, "\n"), "\n"))
	bare := trimmed(lines)
	for i := 0; i+len(old) <= len(lines) && len(out) <= editPlaces; i++ {
		if slices.Equal(bare[i:i+len(old)], old) {
			out = append(out, strings.Join(slices.Concat(lines[:i], []string{strings.Trim(e.New, "\n")}, lines[i+len(old):]), "\n"))
		}
	}
	return out
}

// errNoReader says the Guard has no function to read a file with.
var errNoReader = errors.New("the guard has nothing to read it with")

// classEdit says why a file write changes one of the delegate's classes in
// the project's manifest, or "" when it leaves each as it reads now. An edit
// that leaves text the guard cannot read, or is of such text, is refused only
// when it touches the roles block, and one of a file it cannot open only when
// the edit's own text mentions the delegate's settings. One whose old text
// does not stand in the file is refused: Claude Code would make no change, but
// OpenCode looks for text that is like it, and the guard cannot tell which.
func (g Guard) classEdit(c Call) string {
	file, ok := g.manifestAt(c.Path)
	if !ok {
		return ""
	}
	before, err := g.manifestText(file)
	start := before
	if c.From != "" && err == nil {
		from, _ := g.standing(c.From)
		start, err = g.manifestText(from)
	}
	if err != nil {
		if c.mentionsClasses() {
			return fmt.Sprintf("the guard cannot read the file (%v), and the edit mentions the delegate's settings", err)
		}
		return ""
	}
	after := []string{start}
	if c.Whole {
		after = []string{c.Content}
	}
	for _, e := range c.Edits {
		var next []string
		for _, text := range after {
			next = append(next, e.results(text)...)
		}
		if len(next) == 0 {
			return "the text it replaces does not stand in the file as the edit gives it, so the guard cannot tell what the edit changes; read the file again, and give the text as it stands"
		}
		slices.Sort(next)
		if after = slices.Compact(next); len(after) > editPlaces {
			if c.mentionsClasses() {
				return "the text it changes stands in more places than the guard follows, and the edit mentions the delegate's settings"
			}
			return ""
		}
	}
	for _, text := range after {
		if why := classesDiffer(before, text); why != "" {
			return why
		}
	}
	return ""
}

// classesDiffer says why the manifest's text after is refused in place of
// before, as classEdit describes.
func classesDiffer(before, after string) string {
	if before == after {
		return ""
	}
	was, readable := classesIn(before)
	will, reads := classesIn(after)
	if !readable || !reads {
		if rolesBlock(before) == rolesBlock(after) {
			return ""
		}
		return "it changes the roles block, where " + classesKey + " stands, and the guard cannot read the file as YAML before the edit and after it, so it cannot tell which classes it changes"
	}
	var keys []string
	for i, name := range manifest.DelegateClassNames() {
		if was[i] != will[i] {
			keys = append(keys, manifest.DelegateClassKey(name))
		}
	}
	if len(keys) == 0 {
		return ""
	}
	return changesKeys(keys)
}

// classesIn is whether the delegate decides each of its classes, in their
// order, in a manifest's text, and whether the text can be read. What flai
// refuses in another block does not keep the roles from being read.
func classesIn(text string) ([]bool, bool) {
	var m manifest.Manifest
	if strings.TrimSpace(text) != "" && yaml.Unmarshal([]byte(text), &m) != nil {
		var alone struct {
			Roles map[string]manifest.RoleSettings `yaml:"roles"`
		}
		if yaml.Unmarshal([]byte(text), &alone) != nil {
			return nil, false
		}
		m = manifest.Manifest{Roles: alone.Roles}
	}
	var out []bool
	for _, name := range manifest.DelegateClassNames() {
		out = append(out, m.DelegateDecides(name))
	}
	return out, true
}

// rolesKey matches the line that begins the manifest's roles block, and
// topLine one that ends the block before it.
var (
	rolesKey = regexp.MustCompile(`^["']?roles["']?\s*:`)
	topLine  = regexp.MustCompile(`^[^\s#]`)
)

// rolesBlock is the lines of the manifest's roles block, read as text, since
// the YAML may not parse: "" when the text names no roles, and the whole text
// when it does but not as a block's key.
func rolesBlock(text string) string {
	var out strings.Builder
	in := false
	for line := range strings.Lines(text) {
		if topLine.MatchString(line) {
			in = rolesKey.MatchString(line)
		}
		if in {
			out.WriteString(line)
		}
	}
	if out.Len() == 0 && strings.Contains(text, "roles") {
		return text
	}
	return out.String()
}

// classMentioned matches text that mentions the delegate's settings: its
// name, or a line that gives a class's key below another.
var classMentioned = regexp.MustCompile(`(?m)` + manifest.DelegateRole + `|^\s+["']?(?:` + strings.Join(manifest.DelegateClassNames(), "|") + `)["']?\s*:`)

// mentionsClasses says whether the text a file write gives mentions the
// delegate's settings.
func (c Call) mentionsClasses() bool {
	return classMentioned.MatchString(c.Content) || slices.ContainsFunc(c.Edits, func(e TextEdit) bool {
		return classMentioned.MatchString(e.Old) || classMentioned.MatchString(e.New)
	})
}

// manifestText is the text of the manifest at file, "" when there is none.
func (g Guard) manifestText(file string) (string, error) {
	if g.ReadFile == nil {
		return "", errNoReader
	}
	data, err := g.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}

// standing is the file a call names, taken from the folder the session stands
// in when it is relative: where its links lead, as follow says, and as it is
// named.
func (g Guard) standing(file string) (at, named string) {
	if dir := cmp.Or(g.Dir, g.Root); !filepath.IsAbs(file) && dir != "" {
		// not filepath.Join, which would take a .. before the links are followed
		file = dir + string(filepath.Separator) + file
	}
	named = filepath.Clean(file)
	if !filepath.IsAbs(file) {
		return named, named
	}
	return resolved(file), named
}

// manifestAt is the file a file write of file changes, and whether that is a
// project's manifest: system-flow.yaml by the name the call gives it or where
// its links lead, in whatever case, in the main checkout or a story's
// worktree. One deeper in a checkout, such as a test's, is no project's,
// unless the session's project is there.
func (g Guard) manifestAt(file string) (string, bool) {
	if file == "" {
		return "", false
	}
	at, named := g.standing(file)
	return at, slices.ContainsFunc([]string{at, named}, func(p string) bool {
		return strings.EqualFold(filepath.Base(p), manifest.File) && g.projectAt(filepath.Dir(p))
	})
}

// projectAt says whether the folder dir is where a project's manifest stands:
// the root of a checkout, or the folder above the session's that holds the
// manifest it works under.
func (g Guard) projectAt(dir string) bool {
	holds := func(dir, name string) bool { _, err := os.Lstat(filepath.Join(dir, name)); return err == nil }
	// above is the first folder from dir up that holds name, "" for none
	above := func(dir, name string) string {
		for ; !holds(dir, name); dir = filepath.Dir(dir) {
			if filepath.Dir(dir) == dir {
				return ""
			}
		}
		return dir
	}
	if checkout := above(dir, ".git"); checkout == dir {
		return true
	}
	stands := cmp.Or(g.Dir, g.Root)
	return stands != "" && resolved(cmp.Or(above(stands, manifest.File), stands)) == resolved(dir)
}
