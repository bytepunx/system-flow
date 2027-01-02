package guard

import (
	"cmp"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// A thread's wait ends in the operator's place two ways, and each is one
// caller's (S-1136, ADR-0433 §5): flai thread decide and thread_decide are the
// delegate's, in the session flai serve started it in, and flai thread confirm
// is the operator's (ADR-0090), by flai hostapi thread.confirm too, which
// writes in the operator's name. Every other session flai serve starts and
// every sub-agent, the delegate's own among them, is refused both, whatever
// its role, role file, or permissions: an agent that ended a thread could
// answer its own question. The operator's own session is not held, and flai
// itself refuses it a decision.
//
// Reversing a decision is the operator's too (S-1140, ADR-0433 §10): flai
// thread overrule, with --dry-run as well, and flai hostapi thread.overrule are
// refused to the same callers, the delegate among them, since an agent that
// overruled would write the operator's word. What was decided is open to all,
// with flai ledger and flai hostapi ledger.get (guard_tables.go).

// ThreadDecide is the MCP tool that decides a thread, the delegate's alone.
const ThreadDecide = "thread_decide"

// threadConfirm and threadOverrule are the host API methods that confirm a
// recommendation and reverse a decision as the operator, for the dashboard.
const (
	threadConfirm  = "thread.confirm"
	threadOverrule = "thread.overrule"
)

// openThreads are the subcommands of flai thread this rule leaves to the
// other rules: every one but confirm, decide, and overrule, which a test in
// flai/cmd holds to the command tree.
var openThreads = []string{"list", "new", "reply", "resolve", "show"}

// Why no session but the delegate's decides a thread, and why none flai serve
// started confirms a recommendation or overrules a decision.
const (
	delegateDecides   = "only the delegate decides a thread in the operator's place, in the session flai serve started it in, so that no agent ends the wait on its own question (ADR-0433)"
	operatorsConfirm  = "confirming a recommendation is the operator's alone (ADR-0090), and the delegate's decision is a call of its own (ADR-0433)"
	operatorsOverrule = "an overrule is the operator's answer in place of a decision of the delegate's, so flai thread overrule is theirs alone to run, and no agent's (ADR-0433)"
	unreadThreadWords = "so the guard cannot tell whether it confirms a recommendation, decides a thread, or overrules a decision; write each word of the flai thread command out"
)

// What a caller refused does instead: a session flai serve started, the
// delegate, and a sub-agent.
const (
	askOnThread    = "Recommend an answer on the thread with thread_reply and recommendation true, or ask the operator there or with thread_open."
	decidesInstead = "Call thread_decide with confirm true when you would stand behind the recommendation, and leave the thread to the operator otherwise."
	tellAnswer     = "Put the answer you would give, and what it rests on, in your final message."
)

// What each does instead of an overrule, in the same order: the delegate opens
// no thread, and decides one again once an agent asks there again.
const (
	askOverrule  = "Ask the operator, on the thread with thread_reply or on a new one with thread_open, and say what is wrong with the decision. " + ledgerIsOpen
	logOverrule  = "Say in your log, with activity_log, what is wrong with the decision, and decide the thread again once an agent asks on it again. " + ledgerIsOpen
	tellOverrule = "Say in your final message what is wrong with the decision. " + ledgerIsOpen
	ledgerIsOpen = "flai ledger with the thread's ID shows the decision and what an overrule would do, and is open to you."
)

// answerWord matches confirm, decide, or overrule, alone or as the host API's
// method.
var answerWord = regexp.MustCompile(`^(thread\.)?(confirm|decide|overrule)$`)

// decides says whether c is the delegate's own call, the one caller that
// decides a thread.
func decides(c Call) bool { return c.Role == RoleDecide && !c.Subagent }

// threadAnswers decides on a call that decides a thread, confirms a
// recommendation, or overrules a decision, or that may and the guard cannot
// tell, made by a sub-agent or in a session flai serve started: the zero
// Verdict when it does none of them, for the delegate's own decision, which its
// role file judges, and for the operator's own session. The orchestrator's
// refusal names the call, so that its activity document logs it.
func (g Guard) threadAnswers(c Call) Verdict {
	if !c.Subagent && !g.served(c) {
		return Verdict{}
	}
	var call, what, why string
	switch {
	case c.Kind == FlaiTool && c.Tool == ThreadDecide && !decides(c):
		call, what, why = strings.TrimSpace(ThreadDecide+" "+c.Args.ID), "call "+ThreadDecide, delegateDecides
	case c.Kind == Shell:
		call, why = g.answerCommand(c.Command, decides(c))
		what = fmt.Sprintf("run %q", call)
	}
	if why == "" {
		return Verdict{}
	}
	ask, own, tell := askOnThread, decidesInstead, tellAnswer
	if why == operatorsOverrule {
		ask, own, tell = askOverrule, logOverrule, tellOverrule
	}
	if c.Subagent {
		return deny(fmt.Sprintf("a sub-agent (%s) cannot %s: %s. %s", cmp.Or(c.Agent, "unnamed"), what, why, tell))
	}
	instead := ask
	if decides(c) {
		instead = own
	}
	v := deny(fmt.Sprintf("%s cannot %s: %s. %s", g.who(c), what, why, instead))
	if c.Role == RoleOrchestrate {
		v.Call = call
	}
	return v
}

// answerCommand is the first command of a line that confirms a recommendation,
// overrules a decision, or, but for the delegate's, decides a thread, or that
// may, and why it is refused; both "" when none does. The line is read with the
// variables it gives a value, and then as it is written, as classCommand reads
// one, and so is each script it gives a shell.
func (g Guard) answerCommand(line string, delegates bool) (call, why string) {
	for _, text := range []string{line, written.Replace(line)} {
		texts := []string{text}
		r := rules{
			flai:   func(cmd, sub string, rest []string) (string, string) { return endsWait(cmd, sub, rest, delegates), "" },
			enters: func(script string) { texts = append(texts, script) },
		}
		for _, s := range parse(text) {
			if why, _ := g.refuse(s.args, r); why != "" {
				return shown.Replace(strings.Join(s.words, " ")), why
			}
		}
		for _, script := range texts {
			for _, s := range parse(script) {
				if why := g.hidesAnswer(s.args); why != "" {
					return shown.Replace(strings.Join(s.words, " ")), why
				}
			}
		}
	}
	return "", ""
}

// endsWait is the rule on a flai command, with its subcommand and the words
// after flai: why it may not confirm a recommendation, overrule a decision, or
// decide a thread unless it is the delegate's. A subcommand flai thread does
// not have is one the shell, or a program such as xargs, may make.
func endsWait(cmd, sub string, rest []string, delegates bool) string {
	switch {
	case cmd == "hostapi" && hostAPIMethod(rest) == threadConfirm, cmd == "thread" && sub == "confirm":
		return operatorsConfirm
	case cmd == "hostapi" && hostAPIMethod(rest) == threadOverrule, cmd == "thread" && sub == "overrule":
		return operatorsOverrule
	case cmd == "thread" && sub == "decide":
		if delegates {
			return ""
		}
		return delegateDecides
	case cmd == "thread" && sub != "" && !slices.Contains(openThreads, sub):
		return fmt.Sprintf("%q is no subcommand of flai thread as it stands, %s", shown.Replace(sub), unreadThreadWords)
	}
	return ""
}

// hidesAnswer says why a simple command, its arguments args, may confirm a
// recommendation, decide a thread, or overrule a decision though no flai
// command on it does: its program, or flai's command, is a word the shell
// makes, and the word for one of them stands after it; a substitution cut its
// words off from their flai; or xargs gives flai thread the subcommand. "" when
// it may not, as when a program that runs no flai, such as grep, is given the
// folder flai.
func (g Guard) hidesAnswer(args []string) string {
	p := programAt(args)
	if p == len(args) {
		return ""
	}
	after := args[p+1:]
	answer := slices.ContainsFunc(after, answerWord.MatchString)
	switch {
	case answer && strings.ContainsAny(args[p], made+spreads):
		return fmt.Sprintf("the shell makes its program, %s, %s", shown.Replace(args[p]), unreadThreadWords)
	case args[p] == "thread" && len(after) > 0 && answerWord.MatchString(after[0]), args[p] == "hostapi" && answer:
		return "its words follow a substitution that may name flai, " + unreadThreadWords
	}
	for i, w := range args {
		if base := path.Base(w); base != "flai" && base != "flai.sh" || i > p && takesFolder(args[p:i]) {
			continue
		}
		cmd, sub, _ := g.flaiWords(args[i+1:])
		fed := slices.ContainsFunc(args[:i], func(w string) bool { return slices.Contains(appending, path.Base(w)) })
		switch {
		case answer && strings.ContainsAny(cmd, made+spreads):
			return fmt.Sprintf("the shell makes flai's command, %s, %s", shown.Replace(cmd), unreadThreadWords)
		case fed && cmd == "thread" && (sub == "" || slices.ContainsFunc(args[:i], func(w string) bool { return strings.HasSuffix(w, sub) })):
			return "another program gives flai thread words the line does not show, " + unreadThreadWords
		}
	}
	return ""
}

// takesFolder says whether words, a program and its arguments, take a word flai
// after them for a folder's name: the program reads text or works on files,
// and is not told to run one, as by find -exec,
// go run, git bisect run, and git submodule foreach.
func takesFolder(words []string) bool {
	program := path.Base(words[0])
	if !slices.Contains(textPrograms, program) && !slices.Contains(folderPrograms, program) {
		return false
	}
	runs := []string{"-exec", "-execdir", "-ok", "-okdir"}
	if program == "go" || program == "git" {
		runs = []string{"run", "foreach"}
	}
	return !slices.ContainsFunc(words, func(w string) bool { return slices.Contains(runs, w) })
}
