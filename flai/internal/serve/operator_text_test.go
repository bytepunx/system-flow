package serve

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The guard of S-1047 (ADR-0402 § 3, § 4): a message flai writes for the
// operator names no flai, git, or sudo command for them to type, unless the
// code that writes it attaches the step as an action, or the step is one the
// operators guide's shell list keeps in a shell. It reads the non-test Go
// files of flai/cmd, flai/internal/serve, and flai/internal/hostapi with
// go/parser, and the rule it holds them to is this.
//
// Text for the operator is a string literal (or a package-level constant a
// writer names) that reaches one of the writers whose words the dashboard
// shows:
//
//   - a refusal: a channel.Error, flai/cmd's exitError, or a value of a type
//     of the package whose name says it is a refusal (Refused, storyRefused,
//     imageMakeRefusal); an argument of a call to a function of the package
//     that returns a *channel.Error (hostapi's bad and its kin) or whose name
//     says it refuses (refused, refusalWith, p.refuse); and any literal that
//     starts "rule: ", the refusal by rule flai's commands give;
//   - a thread entry flai authors, a send-back among them: an argument of
//     threads.New, NewByFlai, OpenByFlai, Reply, or ReplyWith, or of
//     sendback.Thread; every literal of a function that calls one of them;
//     every literal of a function of the package called inside such a call's
//     arguments; and every literal of a function whose name ends in Text, the
//     name the packages give a thread's words;
//   - the reason a run cannot start: every literal of a function whose name
//     ends in CanRun, such as StoryAgentCanRun and MergerCanRun, whose answer
//     a send-back's thread shows (S-1073).
//
// A flai command's other errors, printed output (fmt.Print*, or Fprint* to
// a stream such as a.out or os.Stderr), help text (cobra's Use, Short, Long,
// Example, and Deprecated, and flag usages), and log lines (a call of Debug,
// Info, Warn, or Error, or their Context forms) are not operator text: they
// meet whoever typed the command or reads the log, and inside a writer they
// are left out too. A literal that is a command alone, such as
// RequireMain("flai verify"), is a name the words around it fill in. The
// writers whose words are not the operator's to act on, text for a story's
// agent or the orchestrator that keeps its commands (ADR-0402 § 3) among
// them, are named, each with its reason, in notForTheOperator.
//
// A command is named when the text holds "flai" followed by one of flai's
// commands as docs/users/flai-reference.md lists them, one heading per
// command, generated from the cobra tree and kept current by flai/cmd's
// reference test; "git" followed by one of git's subcommands; or "sudo"
// followed by a word. A flai command that has subcommands of its own, such
// as flai serve or flai upgrade, counts only in backticks or when a flag, a
// format verb, a placeholder, or an item's ID follows it: otherwise it is
// the program's name in prose, as in "flai serve starts the agent".
//
// The code attaches an action when the function the literal is in names a
// constructor of flai/internal/actions (actions.Deploy, actions.TurnOn, and
// the rest); when the literal is inside a call of a function of the package
// that names one itself (such as flai/cmd's acceptAgain); when it is inside
// a call that hands actions on, to actions.WithActions or to a function of
// the package with an actions parameter, giving it at least one; or when it
// is inside a composite literal with an Actions field.
//
// A command is a step the shell list names when a backticked span in the
// first column of the table under "What you still do in a shell" in
// docs/operators/index.md names the same command (the same flai command,
// git subcommand, or sudo program), and each further word and flag the span
// gives follows in the text's clause, in order, a <placeholder> standing for
// any word: `flai serve enable settings` covers "flai serve enable settings
// --all-projects" but not "flai serve enable %s". A span that is a flag
// alone, such as `--without-queue-tiers`, covers any command given it.

const (
	opRepoRoot       = "../../.."
	opActionsPath    = "github.com/bytepunx/system-flow/flai/internal/actions"
	opChannelPath    = "github.com/bytepunx/system-flow/flai/internal/channel"
	opThreadsPath    = "github.com/bytepunx/system-flow/flai/internal/threads"
	opSendbackPath   = "github.com/bytepunx/system-flow/flai/internal/sendback"
	opCobraPath      = "github.com/spf13/cobra"
	opOperatorsGuide = "docs/operators/index.md"
	opShellHeading   = "## What you still do in a shell"
	opCLIReference   = "docs/users/flai-reference.md"
)

// opScanned are the folders the guard reads, relative to the repository.
var opScanned = []string{"flai/cmd", "flai/internal/serve", "flai/internal/hostapi"}

// notForTheOperator names each writer, by its folder and declaration (a
// method after its receiver's type), whose commands are not steps for the
// operator to take, with the reason, the inventory row of
// design/system/flaiover-dashboard.md § "Actions a message carries (E-0043)"
// where it has one. They are of five kinds: text for a story's agent, the
// merger, or the orchestrator, which keeps the commands it runs while the
// operator's steps ride beside it as actions or pages (ADR-0402 § 3); a
// refusal of a step only a shell gives, which reaches someone who typed it
// there; a command's usage error, which names its own arguments to whoever
// typed it, since the dashboard builds the command lines it runs; a
// shell-list step the guard cannot read whole, behind a format verb; and the
// name of a command that ran, said as what answered, not as a step. An
// entry that names no declaration, or whose declaration writes no command
// the guard would report, fails the test, so the list stays true.
var notForTheOperator = opReasons(
	"flai/cmd.sentBackText", "A1: the send-back of a rebase the acceptance could not settle, for the story's agent; the operator's Rebase and resolve rides beside it as an action",
	"flai/cmd.sentBackMergerText", "A2: the merger's and the story's agent's steps; the operator settles a block on the /merge page",
	"flai/cmd.app.acceptance", "B3, B4: refusals of the orchestrator's acceptance, which run its own commands, and of --without-queue-tiers and --without-kluster, which only a shell gives (ADR-0221, ADR-0385 § 4)",
	"flai/cmd.app.enqueuedEvidence", "B4: refuses the orchestrator's enqueue, naming its own commands",
	"flai/cmd.notOrchestratorsToResume", "B4: refuses the orchestrator an acceptance it did not make; the operator's is Accept",
	"flai/cmd.operatorWaives", "refuses a waiver to a session flai serve started, since a waiver is the operator's (ADR-0379)",
	"flai/cmd.operatorOverrules", "refuses an overrule to a session flai serve started, since an overrule is the operator's (ADR-0433); the operator's is Overrule on the Ledger page",
	"flai/cmd.closeOutAnswerText", "the answer flai verify --job gives the story's agent that asked for its close-out",
	"flai/cmd.app.formulaStop", "refuses flai formula stop, which the agent of a formula's instance runs (ADR-0271)",
	"flai/cmd.criterionNumbers", "usage: the criterion numbers flai criteria tick and waive were given; the dashboard gives them itself",
	"flai/cmd.newDocLintCmd", "usage: flai doc lint given a file in place of --stdin",
	"flai/cmd.newVerifyCmd", "usage: flai verify given no story",
	"flai/internal/serve.checksFailureText", "A9: the agent reads the run with flai checks status; the operator reads it on the review page",
	"flai/internal/serve.klusterFailureText", "A9: the agent reads the record with flai kluster deployments; the operator reads it on Ops › Deployments",
	"flai/internal/serve.heldText", "A8: the story's agent may ask for a deploy with flai kluster deploy; the operator's Deploy rides beside it as an action",
	"flai/internal/serve.RebaseStoppedText", "A3: the steps of a rebase that stopped, for the story's agent",
	"flai/internal/serve.resolveJob.conflictText", "A3: the rebase and resolve job's send-back, for the story's agent",
	"flai/internal/serve.resolveJob.stepText", "A3: the rebase and resolve job's send-back, for the story's agent",
	"flai/internal/serve.branchRebase.mergerText", "A3: the merger's and the story's agent's steps; the operator settles a block on the /merge page",
	"flai/internal/serve.stateJob.threadText", "A5: the validating lane's send-back, for the story's agent",
	"flai/internal/serve.klusterPass.answerReview", "B72, B73: answers a kluster request, which a story's agent makes",
	"flai/internal/serve.upgradeText", "A15, A16: names flai task done as what refuses on an older flai, and flai serve enable auto-upgrade, which the shell list keeps in a shell (Turn on auto-upgrade); the upgrade rides beside it as actions.UpgradeFlai",
	"flai/internal/hostapi.testResult", "B26: names flai test, which the host API ran, as what answered without its result",
	"flai/internal/hostapi.verifyResult", "B26: names flai verify, which the host API ran, as what answered without its report",
	"flai/internal/hostapi.verifyStored", "B26: names flai verify --last, which the host API ran, as what answered without its report",
	"flai/internal/hostapi.toggleAction", "B25: names flai serve enable and disable for settings and the operator's shell tools, each a row of the shell list, with the host action a format verb",
)

// opReasons is the map of the pairs given, each a writer and its reason.
func opReasons(pairs ...string) map[string]string {
	m := map[string]string{}
	for i := 0; i+1 < len(pairs); i += 2 {
		m[pairs[i]] = pairs[i+1]
	}
	return m
}

// opPlumbing are the names of flai/internal/actions that carry actions made
// elsewhere rather than make one.
var opPlumbing = map[string]bool{"Action": true, "Follow": true, "WithActions": true, "Union": true, "Examples": true, "RefusalExamples": true}

// opThreadWriters are the functions that write a thread entry flai authors.
var opThreadWriters = map[string]map[string]bool{
	opThreadsPath:  {"New": true, "NewByFlai": true, "OpenByFlai": true, "Reply": true, "ReplyWith": true},
	opSendbackPath: {"Thread": true},
}

var (
	opCobraFields = map[string]bool{"Use": true, "Short": true, "Long": true, "Example": true, "Deprecated": true}
	opPrintCalls  = map[string]bool{"Print": true, "Printf": true, "Println": true, "Fprint": true, "Fprintf": true, "Fprintln": true}
	opLogCalls    = map[string]bool{"Debug": true, "Info": true, "Warn": true, "Error": true, "DebugContext": true, "InfoContext": true, "WarnContext": true, "ErrorContext": true}
	opFlagCall    = regexp.MustCompile(`^(Mark[A-Z]\w*|(Bool|String|Int|Int64|Uint|Duration|Float64|StringSlice|StringArray|StringToString|IntSlice|Count)(Var)?P?|VarP?)$`)
	opRefusalName = regexp.MustCompile(`(?i)refus`)
	opItemID      = regexp.MustCompile(`^[A-Z]+-[0-9]+$`)
	opWord        = regexp.MustCompile(`^[a-z][a-z-]*$`)
	opField       = regexp.MustCompile(`\S+`)
	opVerbPrefix  = regexp.MustCompile(`^(?:%(?:\[[0-9]+\])?[a-z])+([a-z])`)
	opHeading     = regexp.MustCompile(`^#+ flai((?: [a-z][a-z0-9-]*)*)$`)
	opCodeSpan    = regexp.MustCompile("`([^`]+)`")
)

// opGit are git's subcommands the guard knows.
var opGit = map[string]bool{}

func init() {
	for _, w := range strings.Fields("add am apply bisect blame branch checkout cherry-pick clean clone commit config diff fetch fsck gc grep init log ls-files ls-remote merge merge-base mv pull push rebase reflog remote reset restore rev-parse revert rm show stash status switch tag worktree") {
		opGit[w] = true
	}
}

// TestOperatorTextNamesNoCommandWithoutActionOrShellRow holds flai's
// operator text to ADR-0402 § 3 and § 4: each command it names is attached
// as an action or kept in a shell by the operators guide's list.
func TestOperatorTextNamesNoCommandWithoutActionOrShellRow(t *testing.T) {
	g := opGuard{tree: opLoadTree(t), steps: opLoadSteps(t), fset: token.NewFileSet(), leftOut: notForTheOperator}
	var findings []string
	declared := map[string]bool{}
	suppressed := map[string]bool{}
	for _, dir := range opScanned {
		r := g.check(dir, opParseDir(t, g.fset, dir))
		findings = append(findings, r.findings...)
		for k := range r.declared {
			declared[k] = true
		}
		for k := range r.suppressed {
			suppressed[k] = true
		}
	}
	for _, f := range findings {
		t.Error(f)
	}
	var stale []string
	for k := range notForTheOperator {
		switch {
		case !declared[k]:
			stale = append(stale, k+": no such declaration")
		case !suppressed[k]:
			stale = append(stale, k+": writes no command the guard would report")
		}
	}
	sort.Strings(stale)
	for _, s := range stale {
		t.Errorf("notForTheOperator in operator_text_test.go is stale: %s; remove the entry", s)
	}
}

// TestOperatorTextGuardFailsOnAFixture shows the guard failing on a command
// written for the operator with no action and no row, and passing its twins
// that attach an action, name a shell-list step, write for the agent, or
// name flai serve in prose; and the same of the reason a function whose name
// ends in CanRun gives (S-1073).
func TestOperatorTextGuardFailsOnAFixture(t *testing.T) {
	const src = `package hostapi

import (
	"errors"
	"fmt"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/channel"
)

func noWorktree(id string) *channel.Error {
	return &channel.Error{Message: fmt.Sprintf("%s has no worktree; open it with ` + "`flai stream open %s`" + ` on the host", id, id)}
}

func noWorktreeWithAction(id string) *channel.Error {
	return refusalWith(&channel.Error{Message: "open it with flai stream open " + id}, actions.OpenNarrative(id))
}

func settingsOff() *channel.Error {
	return &channel.Error{Message: "turn it on in a shell with flai serve enable settings"}
}

func agentSteps(id string) *channel.Error {
	return &channel.Error{Message: "its agent syncs with flai stream sync " + id}
}

func proseOnly() *channel.Error {
	return &channel.Error{Message: "flai serve starts the agent once flai serve's look comes round"}
}

func refusalWith(e *channel.Error, acts ...actions.Action) *channel.Error { return e }

func builderCanRun(id string) (bool, string) {
	return false, "the operator stopped its agent: flai serve agent restart " + id
}

func builderWithActionCanRun(id string) error {
	return actions.WithActions(errors.New("the operator stopped its agent: flai serve agent restart "+id), actions.RestartAgent(id))
}
`
	const dir = "flai/internal/hostapi"
	leftOut := map[string]string{dir + ".agentSteps": "the fixture's text for a story's agent"}
	g := opGuard{tree: opLoadTree(t), steps: opLoadSteps(t), fset: token.NewFileSet(), leftOut: leftOut}
	f, err := parser.ParseFile(g.fset, dir+"/writes_fixture.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse the fixture: %v", err)
	}
	r := g.check(dir, []*ast.File{f})
	if len(r.findings) != 2 {
		t.Fatalf("the fixture gave %d findings, want 2, noWorktree's and builderCanRun's:\n%s", len(r.findings), strings.Join(r.findings, "\n"))
	}
	for i, at := range []struct{ line, command string }{{"12", "flai stream open"}, {"34", "flai serve agent restart"}} {
		for _, want := range []string{
			"flai/internal/hostapi/writes_fixture.go:" + at.line + ": ",
			strconv.Quote(at.command),
			"through flai/internal/actions",
			`under "What you still do in a shell" in docs/operators/index.md`,
		} {
			if !strings.Contains(r.findings[i], want) {
				t.Errorf("the finding %q does not say %q", r.findings[i], want)
			}
		}
	}
	if !r.suppressed[dir+".agentSteps"] {
		t.Errorf("agentSteps' command was not left out as the agent's: %v", r.suppressed)
	}
}

// opGuard reads packages against flai's command tree, the shell list, and
// the writers it leaves out, notForTheOperator in the test of the tree.
type opGuard struct {
	tree    *opCmd
	steps   []opStep
	fset    *token.FileSet
	leftOut map[string]string
}

// opCmd is one command of flai's command tree, by its subcommands' names.
type opCmd map[string]opCmd

// opStep is a step the shell list names: the command, and the further
// words and flags its span gives; a step with no command is a flag alone.
type opStep struct {
	command []string
	rest    []string
}

// opResult is what reading one package found: each finding's message, the
// declarations it has, and the left-out writers that held a command.
type opResult struct {
	findings   []string
	declared   map[string]bool
	suppressed map[string]bool
}

func opLoadTree(t *testing.T) *opCmd {
	t.Helper()
	root := opCmd{}
	opLines(t, opCLIReference, func(line string) bool {
		m := opHeading.FindStringSubmatch(line)
		if m == nil {
			return true
		}
		n := root
		for _, w := range strings.Fields(m[1]) {
			if n[w] == nil {
				n[w] = opCmd{}
			}
			n = n[w]
		}
		return true
	})
	if len(root) < 20 {
		t.Fatalf("read %d commands from the headings of %s: it should list flai's command tree, one heading a command; run make flai-reference", len(root), opCLIReference)
	}
	return &root
}

func opLoadSteps(t *testing.T) []opStep {
	t.Helper()
	tree := opLoadTree(t)
	var steps []opStep
	in := false
	opLines(t, opOperatorsGuide, func(line string) bool {
		switch {
		case line == opShellHeading:
			in = true
		case !in:
		case strings.HasPrefix(line, "## "):
			return false
		case strings.HasPrefix(line, "| ") && !strings.HasPrefix(line, "| Step |"):
			first, _, _ := strings.Cut(line[2:], " | ")
			for _, m := range opCodeSpan.FindAllStringSubmatch(first, -1) {
				if s, ok := opStepOf(strings.Fields(m[1]), tree); ok {
					steps = append(steps, s)
				}
			}
		}
		return true
	})
	if len(steps) < 10 {
		t.Fatalf("read %d commands from the table under %q in %s: expected the operators guide's shell list", len(steps), opShellHeading, opOperatorsGuide)
	}
	return steps
}

// opStepOf is the step a shell-list span names, if it names a flai, git, or
// sudo command or is a flag alone.
func opStepOf(words []string, tree *opCmd) (opStep, bool) {
	switch {
	case len(words) == 0:
		return opStep{}, false
	case strings.HasPrefix(words[0], "--"):
		return opStep{rest: words}, true
	case words[0] == "flai" && len(words) > 1:
		n, i := *tree, 1
		for ; i < len(words) && n[words[i]] != nil; i++ {
			n = n[words[i]]
		}
		if i == 1 {
			return opStep{}, false
		}
		return opStep{command: words[:i], rest: words[i:]}, true
	case (words[0] == "git" || words[0] == "sudo") && len(words) > 1:
		return opStep{command: words[:2], rest: words[2:]}, true
	}
	return opStep{}, false
}

func opLines(t *testing.T, rel string, each func(string) bool) {
	t.Helper()
	f, err := os.Open(filepath.Join(opRepoRoot, rel))
	if err != nil {
		t.Fatalf("open %s: %v", rel, err)
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<16), 1<<20)
	for sc.Scan() {
		if !each(sc.Text()) {
			return
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
}

func opParseDir(t *testing.T, fset *token.FileSet, dir string) []*ast.File {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(opRepoRoot, dir))
	if err != nil {
		t.Fatalf("list %s: %v", dir, err)
	}
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(opRepoRoot, dir, name))
		if err != nil {
			t.Fatalf("read %s/%s: %v", dir, name, err)
		}
		f, err := parser.ParseFile(fset, dir+"/"+name, src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s/%s: %v", dir, name, err)
		}
		files = append(files, f)
	}
	return files
}

// opNamed is a command a text names: its words, the words of its clause
// after it, and where it starts in the text.
type opNamed struct {
	command []string
	clause  []string
	offset  int
}

type opToken struct {
	word   string
	offset int
	code   bool // opens a code span
	stop   bool // ends a clause or a code span
}

func opTokens(text string) []opToken {
	var out []opToken
	for _, loc := range opField.FindAllStringIndex(text, -1) {
		raw := text[loc[0]:loc[1]]
		w := opVerbPrefix.ReplaceAllString(strings.TrimLeft(raw, "`\"'("), "${1}")
		trimmed := strings.TrimRight(w, "`\"'),.;:")
		out = append(out, opToken{word: trimmed, offset: loc[0], code: strings.HasPrefix(raw, "`"), stop: trimmed != w})
	}
	return out
}

func opArgLike(w string) bool {
	return strings.HasPrefix(w, "-") || strings.HasPrefix(w, "%") || strings.HasPrefix(w, "<") || opItemID.MatchString(w)
}

// commands are the commands text names, by the rule in the file's comment.
func (g opGuard) commands(text string) []opNamed {
	toks := opTokens(text)
	var out []opNamed
	for i, tk := range toks {
		if tk.stop || i+1 == len(toks) {
			continue
		}
		var j int
		switch tk.word {
		case "flai":
			n := *g.tree
			for j = i + 1; j < len(toks) && n[toks[j].word] != nil; j++ {
				n = n[toks[j].word]
				if toks[j].stop {
					j++
					break
				}
			}
			if j == i+1 {
				continue
			}
			ended := toks[j-1].stop || j == len(toks)
			if len(n) > 0 && !tk.code && (ended || !opArgLike(toks[j].word)) {
				continue
			}
		case "git":
			if !opGit[toks[i+1].word] {
				continue
			}
			j = i + 2
		case "sudo":
			if !opWord.MatchString(toks[i+1].word) {
				continue
			}
			j = i + 2
		default:
			continue
		}
		named := opNamed{offset: tk.offset}
		for _, w := range toks[i:j] {
			named.command = append(named.command, w.word)
		}
		if !toks[j-1].stop {
			for k := j; k < len(toks) && k < j+10; k++ {
				named.clause = append(named.clause, toks[k].word)
				if toks[k].stop {
					break
				}
			}
		}
		out = append(out, named)
	}
	return out
}

// kept reports whether a shell-list step covers c.
func (g opGuard) kept(c opNamed) bool {
	for _, s := range g.steps {
		if s.command != nil && strings.Join(s.command, " ") != strings.Join(c.command, " ") {
			continue
		}
		k, ok := 0, true
		for _, w := range s.rest {
			for k < len(c.clause) && c.clause[k] != w && (!strings.HasPrefix(w, "<") || !strings.HasSuffix(w, ">")) {
				k++
			}
			if k == len(c.clause) {
				ok = false
				break
			}
			k++
		}
		if ok {
			return true
		}
	}
	return false
}

// opFile is a file's local names for the packages it imports.
type opFile struct {
	imports map[string]string
}

func (f opFile) pkg(e ast.Expr) string {
	if id, ok := e.(*ast.Ident); ok {
		return f.imports[id.Name]
	}
	return ""
}

func (f opFile) isChannelError(e ast.Expr) bool {
	if s, ok := e.(*ast.StarExpr); ok {
		e = s.X
	}
	sel, ok := e.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Error" && f.pkg(sel.X) == opChannelPath
}

func (f opFile) isAction(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Action" && f.pkg(sel.X) == opActionsPath
}

func (f opFile) isCobra(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Command" && f.pkg(sel.X) == opCobraPath
}

func (f opFile) threadWriter(c *ast.CallExpr) bool {
	sel, ok := c.Fun.(*ast.SelectorExpr)
	return ok && opThreadWriters[f.pkg(sel.X)][sel.Sel.Name]
}

// opFunc is what the guard knows of a function of the package.
type opFunc struct {
	key          string
	makesAction  bool // names a constructor of flai/internal/actions
	writesThread bool // calls a thread writer
	refuses      bool // returns a *channel.Error, or its name says it refuses
	vehicle      int  // index of its actions parameter, or -1
	vehicleSlice bool // the actions parameter is a slice, not variadic
	threadByName bool // its name ends in Text
	threadByCall bool // called inside a thread writer's arguments
	saysWhyNot   bool // its name ends in CanRun: why a run cannot start
}

// opPackage is one package as the guard reads it.
type opPackage struct {
	dir    string
	files  []*ast.File
	info   map[*ast.File]opFile
	funcs  map[string][]*opFunc // by name, the methods of every receiver together
	byDecl map[*ast.FuncDecl]*opFunc
	consts map[string]*ast.BasicLit
	// acted are the types of the package whose Actions method names a
	// constructor of flai/internal/actions, such as serve's imageMakeRefusal
	acted map[string]bool
}

// check reads one package's files, dir being its folder in the repository.
func (g opGuard) check(dir string, files []*ast.File) opResult {
	p := opPackage{dir: dir, files: files, info: map[*ast.File]opFile{}, funcs: map[string][]*opFunc{}, byDecl: map[*ast.FuncDecl]*opFunc{}, consts: map[string]*ast.BasicLit{}, acted: map[string]bool{}}
	res := opResult{declared: map[string]bool{}, suppressed: map[string]bool{}}
	for _, f := range files {
		fi := opFile{imports: map[string]string{}}
		for _, im := range f.Imports {
			path, _ := strconv.Unquote(im.Path.Value)
			name := path[strings.LastIndex(path, "/")+1:]
			if im.Name != nil {
				name = im.Name.Name
			}
			fi.imports[name] = path
		}
		p.info[f] = fi
		for _, d := range f.Decls {
			for _, k := range opDeclKeys(d) {
				res.declared[dir+"."+k] = true
			}
			switch d := d.(type) {
			case *ast.FuncDecl:
				fn := p.describe(fi, d)
				p.funcs[d.Name.Name] = append(p.funcs[d.Name.Name], fn)
				p.byDecl[d] = fn
				if recv, method, ok := strings.Cut(opFuncKey(d), "."); ok && method == "Actions" && fn.makesAction {
					p.acted[recv] = true
				}
			case *ast.GenDecl:
				p.addConsts(d)
			}
		}
	}
	p.markThreadCalls()
	seen := map[string]bool{}
	for _, f := range files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok {
				g.checkFunc(&p, f, fd, &res, seen)
			}
		}
	}
	sort.Strings(res.findings)
	return res
}

func (p *opPackage) addConsts(d *ast.GenDecl) {
	for _, s := range d.Specs {
		vs, ok := s.(*ast.ValueSpec)
		if !ok || len(vs.Names) != len(vs.Values) {
			continue
		}
		for i, v := range vs.Values {
			if lit, ok := v.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				p.consts[vs.Names[i].Name] = lit
			}
		}
	}
}

func opDeclKeys(d ast.Decl) []string {
	switch d := d.(type) {
	case *ast.FuncDecl:
		return []string{opFuncKey(d)}
	case *ast.GenDecl:
		var keys []string
		for _, s := range d.Specs {
			switch s := s.(type) {
			case *ast.ValueSpec:
				for _, n := range s.Names {
					keys = append(keys, n.Name)
				}
			case *ast.TypeSpec:
				keys = append(keys, s.Name.Name)
			}
		}
		return keys
	}
	return nil
}

// opFuncKey is a function's name, after its receiver's type for a method.
func opFuncKey(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) == 0 {
		return d.Name.Name
	}
	r := d.Recv.List[0].Type
	if s, ok := r.(*ast.StarExpr); ok {
		r = s.X
	}
	if ix, ok := r.(*ast.IndexExpr); ok {
		r = ix.X
	}
	if id, ok := r.(*ast.Ident); ok {
		return id.Name + "." + d.Name.Name
	}
	return d.Name.Name
}

func (p *opPackage) describe(fi opFile, d *ast.FuncDecl) *opFunc {
	fn := &opFunc{key: p.dir + "." + opFuncKey(d), vehicle: -1}
	fn.threadByName = strings.HasSuffix(d.Name.Name, "Text")
	fn.saysWhyNot = strings.HasSuffix(d.Name.Name, "CanRun")
	fn.refuses = opRefusalName.MatchString(d.Name.Name)
	if d.Type.Results != nil {
		for _, r := range d.Type.Results.List {
			fn.refuses = fn.refuses || fi.isChannelError(r.Type)
		}
	}
	i := 0
	for _, prm := range d.Type.Params.List {
		switch t := prm.Type.(type) {
		case *ast.Ellipsis:
			if fi.isAction(t.Elt) {
				fn.vehicle = i
			}
		case *ast.ArrayType:
			if fi.isAction(t.Elt) {
				fn.vehicle, fn.vehicleSlice = i, true
			}
		}
		i += max(len(prm.Names), 1)
	}
	if d.Body == nil {
		return fn
	}
	ast.Inspect(d.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if fi.pkg(n.X) == opActionsPath && !opPlumbing[n.Sel.Name] {
				fn.makesAction = true
			}
		case *ast.CallExpr:
			fn.writesThread = fn.writesThread || fi.threadWriter(n)
		}
		return true
	})
	return fn
}

// callee are the functions of the package a call may reach: a function by
// its name, or every method of the name.
func (p *opPackage) callee(fi opFile, c *ast.CallExpr) []*opFunc {
	switch f := c.Fun.(type) {
	case *ast.Ident:
		return p.funcs[f.Name]
	case *ast.SelectorExpr:
		if fi.pkg(f.X) == "" {
			return p.funcs[f.Sel.Name]
		}
	}
	return nil
}

// markThreadCalls marks the functions called inside a thread writer's
// arguments as writers of thread text.
func (p *opPackage) markThreadCalls() {
	for _, f := range p.files {
		fi := p.info[f]
		ast.Inspect(f, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok || !fi.threadWriter(c) {
				return true
			}
			for _, a := range c.Args {
				ast.Inspect(a, func(m ast.Node) bool {
					if inner, ok := m.(*ast.CallExpr); ok {
						for _, fn := range p.callee(fi, inner) {
							fn.threadByCall = true
						}
					}
					return true
				})
			}
			return true
		})
	}
}

// opContext is what encloses a literal inside its function.
type opContext struct {
	skip     bool // help text, printed output, a struct tag, or an import
	log      bool // a log line
	operator bool // reaches a refusal or a thread entry
	attached bool // its code attaches an action
}

func (g opGuard) checkFunc(p *opPackage, f *ast.File, d *ast.FuncDecl, res *opResult, seen map[string]bool) {
	fi := p.info[f]
	fn := p.byDecl[d]
	whole := fn.writesThread || fn.threadByName || fn.threadByCall || fn.saysWhyNot
	var stack []ast.Node
	ast.Inspect(d, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		var lit *ast.BasicLit
		switch n := n.(type) {
		case *ast.BasicLit:
			lit = n
		case *ast.Ident:
			lit = p.consts[n.Name]
		}
		if lit == nil || lit.Kind != token.STRING || fn.makesAction {
			return true
		}
		text, err := strconv.Unquote(lit.Value)
		if err != nil {
			return true
		}
		ctx := p.context(fi, stack)
		if ctx.skip || ctx.log || ctx.attached || (!whole && !ctx.operator && !strings.HasPrefix(text, "rule: ")) {
			return true
		}
		for _, c := range g.commands(text) {
			if g.kept(c) || strings.TrimSpace(text) == strings.Join(c.command, " ") {
				continue
			}
			if _, ok := g.leftOut[fn.key]; ok {
				res.suppressed[fn.key] = true
				continue
			}
			if msg := g.finding(lit, text, c); !seen[msg] {
				seen[msg] = true
				res.findings = append(res.findings, msg)
			}
		}
		return true
	})
}

// context reads what encloses the literal at the top of stack.
func (p *opPackage) context(fi opFile, stack []ast.Node) opContext {
	var ctx opContext
	for k := len(stack) - 2; k >= 0; k-- {
		switch n := stack[k].(type) {
		case *ast.Field, *ast.ImportSpec:
			ctx.skip = true
		case *ast.KeyValueExpr:
			if id, ok := n.Key.(*ast.Ident); ok && opCobraFields[id.Name] && k > 0 {
				if cl, ok := stack[k-1].(*ast.CompositeLit); ok && fi.isCobra(cl.Type) {
					ctx.skip = true
				}
			}
		case *ast.CompositeLit:
			name := opTypeName(n.Type)
			if fi.isChannelError(n.Type) || name == "exitError" || opRefusalName.MatchString(name) {
				ctx.operator = true
			}
			ctx.attached = ctx.attached || p.acted[name]
			for _, e := range n.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					if id, ok := kv.Key.(*ast.Ident); ok && strings.EqualFold(id.Name, "actions") {
						ctx.attached = true
					}
				}
			}
		case *ast.CallExpr:
			p.callContext(fi, n, &ctx)
		}
	}
	return ctx
}

func (p *opPackage) callContext(fi opFile, c *ast.CallExpr, ctx *opContext) {
	if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
		if opLogCalls[sel.Sel.Name] && len(c.Args) > 0 && fi.pkg(sel.X) != opChannelPath {
			ctx.log = true
		}
		if inner, ok := sel.X.(*ast.CallExpr); ok && opFlagCall.MatchString(sel.Sel.Name) {
			if is, ok := inner.Fun.(*ast.SelectorExpr); ok && (is.Sel.Name == "Flags" || is.Sel.Name == "PersistentFlags") {
				ctx.skip = true
			}
		}
		if fi.pkg(sel.X) == "fmt" && opPrintCalls[sel.Sel.Name] && opPrinted(sel.Sel.Name, c.Args) {
			ctx.skip = true
		}
		if fi.pkg(sel.X) == opActionsPath && sel.Sel.Name == "WithActions" && len(c.Args) > 1 {
			ctx.attached = true
		}
	}
	if fi.threadWriter(c) {
		ctx.operator = true
	}
	for _, fn := range p.callee(fi, c) {
		ctx.operator = ctx.operator || fn.refuses
		ctx.attached = ctx.attached || fn.makesAction
		if fn.vehicle >= 0 && len(c.Args) > fn.vehicle {
			if id, ok := c.Args[fn.vehicle].(*ast.Ident); !fn.vehicleSlice || !ok || id.Name != "nil" {
				ctx.attached = true
			}
		}
	}
}

// opPrinted reports whether a call of fmt's name prints to a stream, such
// as a command's output or os.Stderr, rather than into a builder: Print*, or
// Fprint* to a field or a call, such as a.out or cmd.OutOrStdout().
func opPrinted(name string, args []ast.Expr) bool {
	if !strings.HasPrefix(name, "F") {
		return true
	}
	if len(args) == 0 {
		return false
	}
	switch args[0].(type) {
	case *ast.SelectorExpr, *ast.CallExpr:
		return true
	}
	return false
}

func opTypeName(e ast.Expr) string {
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// finding is the message for command c in text, the literal lit holds.
func (g opGuard) finding(lit *ast.BasicLit, text string, c opNamed) string {
	pos := g.fset.Position(lit.Pos())
	line := pos.Line
	if strings.HasPrefix(lit.Value, "`") {
		line += strings.Count(text[:c.offset], "\n")
	}
	return fmt.Sprintf("%s:%d: %q is written for the operator with no action and no row in the operators guide's shell list. "+
		"Attach the step as an action through flai/internal/actions (ADR-0402), or add a row for it under %q in %s, "+
		"with the reason it stays in a shell or the issue that records it as a gap (ADR-0385).",
		pos.Filename, line, strings.Join(c.command, " "), strings.TrimPrefix(opShellHeading, "## "), opOperatorsGuide)
}
