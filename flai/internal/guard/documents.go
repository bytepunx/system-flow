package guard

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// The operator's assistant writes documents while edit_documents is on, or
// allowed for the message (S-1131, ADR-0434): flai doc save and flai file
// save of one file under the design or docs folder, and flai adr new, accept,
// and topics, each on the main checkout. Whatever its permissions, it saves
// nothing under the design folder's workflows, which holds what it may do and
// what flai runs, under the wip folder, in a story's worktree, or outside the
// two folders. As with a push (push.go), each passes only in a form the guard
// can read whole. The content comes on standard input and is not judged: what
// it names is text.

// saveFlags are the flags the assistant may give flai doc save and flai file
// save, each true for one that takes a value. Those left out, --story and
// --config, have flai save somewhere else or read another configuration, and
// --no-commit leaves what it saves for somebody else to commit.
var saveFlags = map[string]bool{"--hash": true, "--json": false, "--message": true, "--trailer": true, "--verbose": false, "-v": false, "--yes": false, "-y": false}

// The forms of a save and of a decision's command the guard reads, as a
// refusal says them, given doc or file, and the subcommand.
const (
	saveForm = "write it as flai %s save <path> --hash <hash> --message <message> < <a file under /tmp>, a command of its own, each word written out, the path from the project's root, and no flag but --hash, --json, --message, --trailer, --verbose, and --yes"
	adrForm  = "write it as flai adr %s with --autocommit, a command of its own, each word written out"
)

// adrValues are the flags of flai adr new, accept, and topics that take the
// next word as their value.
var adrValues = []string{"--refines", "--status", "--supersedes", "--trailer"}

// elsewhereFlags are the flags that have flai write a document other than on
// the main checkout, leave it uncommitted there, or read another
// configuration, each with why the assistant may not give it.
var elsewhereFlags = map[string]string{
	"--commit":    "--commit commits the decision on a story's branch, which is its agent's; leave it out, and give --autocommit to commit on the main branch",
	"--config":    "--config has flai read another host configuration than the operator's; leave it out",
	"--no-commit": "--no-commit leaves the document on the main checkout uncommitted, for somebody else to find; leave it out, and flai commits it",
	"--story":     "--story writes in a story's worktree, which is its agent's; leave it out to write on the main checkout",
}

// documentSettings matches the variables that tell flai who runs it and on
// which configuration, and those commitSettings does, since flai commits what
// it saves.
var documentSettings = regexp.MustCompile(flaiSettings.String() + "|" + commitSettings.String())

// documentCondition is the condition a role file grants flai's command cmd
// with its subcommand sub under when it writes a document, "" for any other.
func documentCondition(cmd, sub string) string {
	switch {
	case (cmd == "doc" || cmd == "file") && sub == "save":
		return roles.CondUnderDocuments
	case cmd == "adr" && slices.Contains(adrWrites, sub):
		return roles.CondOnMain
	}
	return ""
}

// documents says why the role's file refuses flai's command cmd, which
// writes a document and which names finds among es, with its subcommand sub
// and the words after flai, and the setting that would allow it. What is
// wrong with the command itself no setting opens, so a refusal for that names
// none, whether the setting is on or off.
func (h held) documents(es []entry, names func(string) bool, cmd, sub string, rest []string) (why, needs string) {
	when := documentCondition(cmd, sub)
	why, needs = h.judge(es, names, func(e roles.Call, _ string, _ manifest.Permissions) bool { return e.When == when })
	if why != "" && needs == "" {
		return why, ""
	}
	if wrong := h.writesDocument(cmd, sub, rest); wrong != "" {
		return wrong, ""
	}
	return why, needs
}

// writesDocument says why flai's command cmd, with sub and the words after
// flai, is not one that writes a document as the assistant may, or "" when it
// is: it runs on the main checkout, its flags and its path are ones that
// saves or records allows, and the guard reads every word of it on the line.
func (h held) writesDocument(cmd, sub string, rest []string) string {
	if why := h.offMain(); why != "" {
		return why
	}
	whole := h.line
	h.line = withoutBodies(whole)
	if why := setsVariables(h.line); why != "" {
		return why
	}
	if substitutes.MatchString(h.line) {
		return "the line substitutes a command's output, a message holds a backtick or $(, or a heredoc that holds one has no quotes round its delimiter; write each word out, the message without them, and a heredoc as <<'EOF'"
	}
	form, why := fmt.Sprintf(adrForm, sub), ""
	if cmd == "adr" {
		why = h.records(rest)
	} else {
		form = fmt.Sprintf(saveForm, cmd)
		why = h.saves(cmd, rest, form, whole)
	}
	if why != "" {
		return why
	}
	// parse gives a word that is wholly a variable the value the line last set
	// it to, which another command may not have run to set; with no $ to read,
	// it leaves the variable, so that only words written out are found
	// while one it does set, as x=flai, may run the document's command again
	twice := again(arguments(h.line), append([]string{"flai"}, rest...))
	h.line = strings.ReplaceAll(h.line, "$", "\x00")
	if twice || !h.alone(append([]string{"flai"}, rest...), documentSettings) && !h.alone(append([]string{"flai.sh"}, rest...), documentSettings) {
		return "the guard cannot read this command whole, as one a variable, a wrapper, or a script gives words to; " + form
	}
	return ""
}

// setsVariables says why the line may have flai or git read a variable of
// documentSettings other than as the assistant's turn has it, or "" when it
// does not: it names one, as written or with its quotes removed, or runs a
// program that may set one under a name the line does not show.
func setsVariables(line string) string {
	said := []string{line}
	cmds := arguments(line)
	for _, c := range cmds {
		said = append(said, c...)
	}
	if set := documentSettings.FindString(strings.Join(said, "\n")); set != "" {
		return fmt.Sprintf("the line names %s, which may have flai or git write elsewhere, as somebody else, or without the repository's hooks; leave it out, from the message too", set)
	}
	for _, c := range cmds {
		if i := programAt(c); i < len(c) && (slices.Contains(declarers, c[i]) || slices.Contains([]string{".", "eval", "read", "source"}, c[i])) {
			return fmt.Sprintf("the line runs %s, which may set a variable flai or git reads; write the document on a line of its own", c[i])
		}
	}
	return ""
}

// offMain says why the line may run flai other than in the project's main
// checkout at its root, or "" when it does not. flai acts on the project of
// the folder it runs in, and a story's worktree, or a folder with a manifest
// of its own, is below the root, so that elsewhere takes it for this
// project's.
func (h held) offMain() string {
	g := h.g
	if g.Root == "" || g.Design == "" || g.Docs == "" {
		return "the guard cannot read this project, and so not which folders hold its documents; run flai check in it"
	}
	if g.Worktree {
		return fmt.Sprintf("the session's project, %s, is a story's worktree, which is its agent's, and the assistant writes documents on the main checkout alone", g.Root)
	}
	if h.leavesRoot() {
		return fmt.Sprintf("the line may run in another folder than the project's root, such as a story's worktree, and the assistant writes documents on the main checkout alone; run it on a line that changes no folder but begins with cd %s &&", g.Root)
	}
	return ""
}

// leavesRoot says whether the line may run a command in another folder than
// the project's root, where the guard cannot tell too.
func (h held) leavesRoot() bool {
	root := resolved(filepath.Clean(h.g.Root))
	away := func(at string) bool { return resolved(filepath.Clean(at)) != root || resolved(at) != root }
	return h.g.Root == "" || h.away == nil || h.away.away != "" || slices.ContainsFunc(h.away.at, away)
}

// givesElsewhere says why rest gives one of elsewhereFlags, "" when it gives
// none.
func givesElsewhere(rest []string) string {
	for _, flag := range []string{"--commit", "--config", "--no-commit", "--story"} {
		if named(rest, flag) {
			return elsewhereFlags[flag]
		}
	}
	return ""
}

// saves says why flai cmd save, doc's or file's, with the words after flai,
// is not a save under-documents allows, or "" when it is; form is how to
// write it, and whole the line with its heredocs' bodies. A line that writes
// another file too may make a link the path leads through by the time flai
// saves, so it passes only when that file is a temporary one.
func (h held) saves(cmd string, rest []string, form, whole string) string {
	if why := givesElsewhere(rest); why != "" {
		return why
	}
	args, odd := h.messaged(rest)
	if odd != "" {
		return odd
	}
	if i := slices.IndexFunc(args, func(w string) bool { return strings.ContainsAny(w, globs) }); i >= 0 {
		return fmt.Sprintf("the shell may make another word of %s; %s", args[i], form)
	}
	ops, odd := importOperands(args, saveFlags)
	switch {
	case odd != "":
		return odd + "; " + form
	case len(ops) != 3 || ops[0] != cmd || ops[1] != "save":
		return "it does not name one file; " + form
	case strings.HasPrefix(ops[2], "~") || filepath.IsAbs(ops[2]):
		return fmt.Sprintf("%s is no path from the project's root; %s", ops[2], form)
	}
	if why := h.g.documentPlace(ops[2]); why != "" {
		return why
	}
	reader := lineReader{g: h.g, scripts: true}
	for _, s := range parse(whole) {
		e := reader.read(s)
		if file := outside(e.files); file != "" {
			return "the line also writes " + leads(file) + ", which may change where the path leads; save on a line of its own"
		}
		if e.unread != "" {
			return e.unread + "; save on a line of its own"
		}
	}
	return ""
}

// records says why flai adr new, accept, or topics, with the words after
// flai, is not one on-main allows, or "" when it is: it gives none of
// elsewhereFlags, and --autocommit unless it only prints a template. A word
// that holds a [, a ?, or a {, as a title may, passes only in quotes, as a
// commit's message does (messaged).
func (h held) records(rest []string) string {
	if why := givesElsewhere(rest); why != "" {
		return why
	}
	for _, w := range rest {
		if strings.ContainsAny(w, "$`\\") {
			return fmt.Sprintf("the guard cannot read %q; write it without a $, a backtick, or a backslash", w)
		}
		if strings.ContainsAny(w, expands+globs) && !strings.Contains(h.line, `"`+w+`"`) && !strings.Contains(h.line, "'"+w+"'") {
			return fmt.Sprintf("the shell may make other words of %q; give it whole in one pair of quotes", w)
		}
	}
	// gives says whether flag is a word of its own and no other flag's value
	gives := func(flag string) bool {
		for i, w := range rest {
			if w == flag && (i == 0 || !slices.Contains(adrValues, rest[i-1])) {
				return true
			}
		}
		return false
	}
	turnedOff := slices.ContainsFunc(rest, func(w string) bool { return strings.HasPrefix(w, "--autocommit=") })
	if (turnedOff || !gives("--autocommit")) && !gives("--print-body") {
		return "without --autocommit it leaves the decision on the main checkout uncommitted, for somebody else to find; give --autocommit"
	}
	return ""
}

// documentPlace says why flai may not save the file, a path from the
// project's root, for the assistant, or "" when it may: cleaned as flai
// cleans it, and then with its links followed, whether or not the file is
// there, it is under the design or the docs folder, and neither under the
// design folder's workflows or the wip folder nor in a folder shielded names.
func (g Guard) documentPlace(file string) string {
	clean := filepath.ToSlash(filepath.Clean(strings.TrimPrefix(file, "./")))
	at, ok := follow(filepath.Join(g.Root, filepath.FromSlash(clean)))
	if !ok {
		return fmt.Sprintf("the links of %s cannot be followed, so the guard cannot tell which file it is", clean)
	}
	said, led := clean, at
	if rel, err := filepath.Rel(resolved(filepath.Clean(g.Root)), at); err == nil && filepath.IsLocal(rel) {
		led = filepath.ToSlash(rel)
	}
	if led != clean {
		said += ", which leads to " + led + ","
	}
	design, docs, wip := path.Clean(g.Design), path.Clean(g.Docs), path.Clean(g.Wip)
	// reaches says whether the file is dir, a folder from the root, or is
	// below it, as written or by where both lead
	reaches := func(dir string) bool {
		return below(dir, clean) || below(filepath.ToSlash(resolved(filepath.Join(g.Root, filepath.FromSlash(dir)))), filepath.ToSlash(at))
	}
	workflows := path.Join(design, path.Dir(roles.Folder))
	inDesign := filepath.Join(resolved(filepath.Join(g.Root, filepath.FromSlash(design))), path.Dir(roles.Folder))
	switch {
	case reaches(workflows) || below(filepath.ToSlash(inDesign), filepath.ToSlash(at)):
		return fmt.Sprintf("%s is under %s/, which holds the role files, the board, and the formulas: only a story changes them, whatever the settings, so offer to draft one", said, workflows)
	case g.Wip != "" && reaches(wip):
		return fmt.Sprintf("%s is under %s/, whose work items, threads, and narratives flai has commands of their own for, such as flai edit and flai thread reply", said, wip)
	case shielded(strings.ToLower(clean)) || shielded(strings.ToLower(led)):
		return fmt.Sprintf("%s is in a .git or .claude folder, or is a .mcp.json, which are the operator's", said)
	case !strings.HasPrefix(clean, design+"/") && !strings.HasPrefix(clean, docs+"/"), !g.under(design, clean) && !g.under(docs, clean):
		return fmt.Sprintf("%s is under neither the design folder, %s/, nor the docs folder, %s/, and the assistant saves no other file", said, design, docs)
	}
	return ""
}

// below says whether the slash separated path file is folder or is below it,
// each part read without regard to case, since a file system may find a
// folder by its name in another.
func below(folder, file string) bool {
	in, parts := strings.Split(folder, "/"), strings.Split(file, "/")
	return len(parts) >= len(in) && slices.EqualFunc(in, parts[:len(in)], strings.EqualFold)
}

// withoutBodies is line without the bodies of its heredocs, which are input
// and no words of a command, so that content that names a setting or holds a
// backtick is not read as the line's. Each heredoc's delimiter stays. So does
// the body of one whose delimiter has no quotes and that holds a
// substitution, which the shell runs. The line stays whole when a shell on it
// may read a body as its script, when parse does not read the same heredocs,
// and when it holds a $' quote, which bash ends elsewhere than parse does.
func withoutBodies(line string) string {
	var docs []heredoc
	for _, s := range parse(line) {
		if runsShell(s.words) {
			return line
		}
		if s.in.doc != nil {
			docs = append(docs, *s.in.doc)
		}
	}
	var text strings.Builder
	var pending []*heredoc
	var quote byte
	for i := 0; i < len(line); {
		c, next := line[i], i+1
		switch {
		case c == '\\' && quote != '\'':
			next = min(i+2, len(line))
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '#' && (i == 0 || strings.IndexByte(" \t\n;&|()", line[i-1]) >= 0):
			next = len(line)
			if end := strings.IndexByte(line[i:], '\n'); end >= 0 {
				next = i + end
			}
		case strings.HasPrefix(line[i:], "<<<"):
			next = i + 3
		case strings.HasPrefix(line[i:], "<<"):
			if h, at, ok := opens(line, i); ok {
				pending, next = append(pending, h), at
			}
		case c == '\n' && len(pending) > 0:
			for _, h := range pending {
				_, next = bodies(line, next, []*heredoc{h})
				if !slices.Contains(docs, *h) {
					return line
				}
				text.WriteByte('\n')
				if !h.quoted && (strings.Contains(h.body, "$(") || strings.Contains(h.body, "`")) {
					text.WriteString(h.body)
				}
				text.WriteString(h.delim)
			}
			text.WriteByte('\n')
			pending, i = nil, next
			continue
		}
		text.WriteString(line[i:next])
		i = next
	}
	if strings.Contains(text.String(), "$'") {
		return line
	}
	return text.String()
}
