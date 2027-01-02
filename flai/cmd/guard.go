package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/bytepunx/system-flow/flai/internal/analysis"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// exitGuardRefused is the exit status with which a Claude Code hook refuses
// a tool call; the hook's standard error goes back to the caller.
const exitGuardRefused = guard.ClaudeCodeRefuses

func newGuardCmd(a *app) *cobra.Command {
	var harness string
	c := &cobra.Command{
		Use:   "guard",
		Short: "Refuse a sub-agent's writes, hold every strategic role, the planner, the orchestrator, the analyzer, the curator, the delegate, and any a project defines, to its role file, and keep a story's agent from waiting on its sub-agents with wait_for_events, as a Claude Code hook",
		Long: `Reads a Claude Code PreToolUse hook's input on standard input and refuses
the call when a sub-agent makes it (the input carries an agent_id) and it
would change a work item, a
thread, a narrative, or the repository's history (ADR-0059, ADR-0060): any
of flai's MCP tools but board, doc_get, doc_search, item_get,
order_by_policy, prime, promote_candidates, release_evaluate, shared_paths,
thread_get, and who_touches; a flai command other than one that reads
(board, check, cod, components list or alone, doc lint, search, and show,
file show, forecast, help, issue list, order
--by without --apply and without a story to place, plan --candidates,
prime, promote --candidates or --drafts, release --evaluate, role list,
show, and definition without --write or role alone, shared list
and check, show, stats, stream diff,
thread list and show, touches suggest, version, or any given -h or --help
as a flag, not as a flag's value); and a
git
command other than one that reads (blame, cat-file, describe, diff, grep, log, ls-files,
ls-tree, merge-base, rev-list, rev-parse, shortlog, show, status, and tag,
branch, and worktree in the forms that only list: git tag and git branch
with no tag or branch named, or with -l, --list, --contains, --merged, or
--points-at, and with no flag that writes, and git worktree list; S-0623).
A
refusal prints why on standard error and exits 2, which Claude Code hands
back to the sub-agent. Every word of a command line is looked at, so a
command run through env, sudo, timeout, xargs, find -exec, or a shell's -c
is found too. A heredoc's text (cat <<EOF, python3 - <<'EOF') is input, not
commands, and is not looked at, unless a shell on its line reads it (bash
<<EOF, cat <<EOF | sh). The story's agent's own calls carry no agent_id and pass, save
one that names another author or session and the wait below, as does anything it cannot read: the guard fails open. An
input whose hook_event_name is neither SubagentStart nor SubagentStop is a
PreToolUse's, named or not. It is not a shell, but it reads a command
substitution inside double quotes, removes a backslash as the shell does,
substitutes a variable the line gives a literal value, and reads a script
piped from echo, printf, or cat, redirected, or named to a shell, source,
or . (ADR-0361). Under a sub-agent's or a strategic role's rules it refuses
a program held in a variable it cannot read and a script it cannot read,
such as another program's output; a script git tracks under scripts/
passes.

The hooks in .claude/settings.json judge the guard's exit code: 0 and any
exit but 2, 126, and 127 pass the call; 2 refuses it with the guard's
output; 126 and 127, the guard not found or not executable, refuse it with
"flai guard did not run (exit N)", so a host or an image without flai on
PATH is not left unguarded (ADR-0235).

--harness names the harness whose hook runs it, and so the reader of the
hook's input and of the answer it expects (S-0353). claude-code, the
default, reads a Claude Code hook's input, as this help says, and answers a
refusal with exit 2 and why on standard error.

opencode reads what the plugin .opencode/plugins/flai-guard.js hands it
(S-0407): one JSON object with event (tool.execute.before, the default,
session.created, or tool.execute.after), tool, sessionID, callID, args, and
session, the session the event is about, with its id, parentID, and agent.
A call from a session with a parentID is a sub-agent's, named by its agent:
OpenCode's Task tool runs a sub-agent in a child session of its caller's.
bash is a shell command line, edit, write, and multiedit write their
filePath, apply_patch writes each file its patchText names, each decided
on and the first refusal answered, and flai_<tool> is flai's MCP tool
<tool>. A session.created with a parentID records the sub-agent starting in
its parent's session, and a task's tool.execute.after records it stopping,
as SubagentStart and SubagentStop do. It answers a refusal with exit 2 and
why on standard error, which the plugin throws with, and passes every other
call with exit 0; a write this guard would put to the story's owner passes
on to OpenCode's own permission rules.

Each reader turns the input into a call that names no harness, which the
rules below decide on. A harness with no reader passes the call, with a
warning on standard error naming the readers there are: the guard fails
open (ADR-0060).

A sub-agent's Edit, MultiEdit, Write, or NotebookEdit of a file in a
.claude/ folder, one with a folder named .claude along its path, is refused
unless the operator enabled the project's auto-approve host action (flai
serve enable auto-approve) (S-0299): Claude Code asks a person before each
such write, and flai's MCP tool permission_prompt asks the operator on a
thread, which would hold the call, and the sub-agent's layer with it, until
they answer. The refusal names the sub-agent and the file and tells it to
put the file's whole new content in its final message, for the story's
agent to write. A configuration or project it cannot read counts
auto-approve as off. The story's agent's own writes, and every write
outside a .claude/ folder, pass.

A read-only sub-agent's shell command that writes a file outside the
temporary folder is refused (S-0368, ADR-0141). A sub-agent is read-only
when its definition in the project, .claude/agents/<agent_type>.md, has a
tools line naming none of Edit, MultiEdit, NotebookEdit, and Write, as the
explorer's and the verifier's do, or when it is Claude Code's Explore or
Plan; the definition is read on each call. A command writes through a
redirection (>, >>, >|, &>, N>), tee, sed -i, perl -i, cp, mv, rm, touch,
mkdir, rmdir, truncate, ln, install, patch, dd of=, gofmt -w, goimports -w,
go fmt, prettier --write, eslint --fix, or golangci-lint --fix, through the
flags and operands by which curl, wget, tar, unzip, zip, gzip, rsync, scp,
split, sort, uniq, yq, sed's w, a text editor, and git diff --output write,
or through the code it runs, as below, and passes when each file it writes
is a path written out that leads under /tmp, /dev/shm, or the system
temporary folder, its symbolic links followed, or is a device such as
/dev/null, or the
redirection duplicates a descriptor (2>&1). A relative path, or one held in
a variable, is refused. The refusal names the command and the file and tells
the sub-agent to put the correction in its final message. Every other sub-agent, a task sub-agent
and general-purpose among them, writes through the shell as before, as it
does when the definition or the project cannot be read.

A strategic role's own shell command that writes a file is held to the
folders its role file's files names, as its Edit and Write are (S-0920,
ADR-0351): the planner's, the orchestrator's, the analyzer's, the
curator's, the delegate's, and a defined role's. Every file a simple command
writes, by the forms above, passes only when it leads under /tmp, /dev/shm, or the system
temporary folder, is a device such as /dev/null, or is under such a folder; a
descriptor duplication (2>&1) writes none. A relative path is taken from the
project's root; one held in a variable is refused. The analyzer may write under the design folder's
analysis/; the planner, the orchestrator, the curator, and the delegate, whose
files name no folder, write nowhere else. The refusal names the command, the file, and
the folders the role may edit.

Under either rule the guard reads the code the command runs (S-1087,
ADR-0414): what a line gives python, node, bun, deno, perl, ruby, php, lua,
Rscript, tclsh, or awk with a flag such as -c, in a heredoc or a
here-string, or through a pipe from echo, printf, or cat, the script file it
names, and a shell's. A write whose path the code gives as a literal is
judged as any other. It refuses a write whose path the code computes, code
that starts a program or runs text as code, as subprocess, child_process,
system, and eval do, and code it cannot read: another program's output, a
file that is missing or over 64 KB, and one the line itself writes first. The
refusal says what to write instead. A link made with ln, or cp's -s or -l, is
judged for what it leads to. make is refused with a makefile git does not
track, named by -f or -C, and with --eval, and passes otherwise. It reads text and is no sandbox: it does not see what a
module, a library, python -m, a package script, a make target, or a compiled
program writes, a program on no list, a command given to a program's own
flag, code that hides what it calls, a variable or a command substitution
within a name past /tmp, as in /tmp/$x, nor a hard link made earlier or a
link the line unpacks or moves, or another process makes meanwhile. The words
after a command substitution are read as a command of their own.

Every sub-agent may run flai components list, and a sub-agent that is not
read-only, a story's task sub-agent among them, may run flai components
serve, with or without --story (S-0477, ADR-0186). A read-only sub-agent is
refused serve, since it writes a Vite config under .flai-cache and with
--story may install the worktree's dependencies; the refusal tells it to ask
the story's agent, or a task sub-agent, to run it. flai components config,
which rewrites system-flow.yaml, is refused to every sub-agent. The
planner's, the orchestrator's, the analyzer's, and the curator's own calls
list the component library but are refused serve and config.

A story's agent, the planner, the analyzer, the curator, and a role a
project defines, sessions flai serve starts (FLAI_STORY,
FLAI_STARTED_BY=flai-serve, or FLAI_ROLE set to any role but orchestrate),
write only as themselves (S-0369, ADR-0143, ADR-0210): their own Bash call
is refused when a flai command's --by or --placed-by names another (--by on
order, a policy, on stats, a grouping, and on digest absorb, a document,
names no author; an empty one falls back to FLAI_AGENT), or when it sets
FLAI_AGENT or FLAI_SESSION to anything but its own, the empty value and one held in a variable included,
before a command, after export, declare, typeset, local, readonly, or env,
or unsets either with unset or env -u, or clears both with env -i, in a
shell's -c script, an eval, or a heredoc a shell reads as well. Its own name is the hook's
FLAI_AGENT, or the name flai serve gives the run: agent-S-nnnn,
planner-<FLAI_ITEM>, analyzer, curator, or a defined role's <name> or
<name>-<FLAI_ITEM>, its role file's name; its own session is the hook's
FLAI_SESSION. A call its role refuses anyway is refused for the role's
reason. The orchestrator, which writes to a thread only as itself under
its own rule, and the operator's own session are not held to a name.

No sub-agent, and no session flai serve starts (FLAI_STARTED_BY=flai-serve,
FLAI_ROLE, or FLAI_STORY set), changes the manifest's shared paths: the MCP
tool shared_paths_edit and flai shared add and remove are refused, because
claims.shared decides which overlaps hold a story (ADR-0096). Only the
operator's own session changes them.

Nor does any of them run a flai serve sub-command that writes the host
configuration or turns a host action on or off: flai serve enable and
disable, agent set and clear, agent harness with a setting, its provider
among them, a lifecycle flag, or --reset, checks set, timeout, and clear,
components idle and max-servers, forge with a setting or --reset, notify set
and clear, and import add and remove are refused, as are flai config set and flai template
use, which write the same file, because the agent's flai reads the
operator's ~/.flai/config.json (S-0511, ADR-0220). The reading forms stay
open. Only the operator's own session changes the host configuration.

Nor does any of them change one of the delegate's classes of decision, the
settings under roles.delegate.permissions, whatever its role, its role file, or
its permissions, the delegate and the assistant included: they say which
threads the delegate decides in the operator's place (S-1135, ADR-0433). Three
ways are refused. flai manifest set is, with a key there, to set it or with
--unset, and with a word the shell makes, by a variable, a substitution, a
brace, or a glob in the subcommand, a key, or a value that is not in one pair
of quotes, or by xargs, since the guard cannot read which key it is. flai
hostapi settings.manifest is, whatever it carries, and so are a method the shell
makes and any flai hostapi that xargs gives words. And an edit, a patch,
or a whole write of system-flow.yaml, in the main checkout or a story's
worktree, by Edit, MultiEdit, or Write, or OpenCode's edit, multiedit, write,
patch, or apply_patch, is when a class would read otherwise after it, as when it
removes the whole roles block where a class is off. When the file cannot be
read as YAML before the edit or after it, the edit is refused when it changes
the roles block, and when the file cannot be opened, when the edit mentions the
delegate's settings. An edit whose old text does not stand in the file is
refused too, since OpenCode then changes text that is like it. The template's
Claude Code hook runs the guard before an edit only in a session with FLAI_ROLE
or FLAI_STORY set, so there a sub-agent of the operator's own session is held to
this in its commands and not in its edits. Every other setting and every other edit of the file is
left to the other rules. The refusal names the keys and says where the operator
changes them: the delegate's settings page on the dashboard, or flai manifest
set in their own shell, which no rule here holds.

The guard reads the command line and the edit, and not what a program then
writes. So a shell command that writes system-flow.yaml itself, such as sed -i,
a redirection, a script, or git checkout, passes this rule, and a story's agent
or its task sub-agent can still change a class on its branch that way. A
strategic role and a read-only sub-agent are refused such a write by the rules
on their shell commands above, as far as those read it, but for a role whose
file lets it edit system-flow.yaml, as the merger's does in a template upgrade
and where a story's rebase left that file in conflict.

Nor does any of them end a thread's wait in the operator's place, but the
delegate by a decision (S-1136, ADR-0433). flai thread decide and the MCP tool
thread_decide are refused to every one but the delegate's own session, to its
sub-agents too. flai thread confirm, which makes a recommendation the operator's
answer, and flai hostapi thread.confirm, which does so in the operator's name,
are refused to all of them, the delegate and a story's agent included
(ADR-0090). So is a flai thread command whose subcommand the shell or xargs
makes, since the guard cannot tell it from decide, confirm, or overrule, below.
The role is the session's, whatever FLAI_ROLE the line sets. The refusal says to
recommend an answer on the thread or to ask there. The operator's own session
confirms, and flai itself refuses it a decision.

Nor does any of them reverse a decision of the delegate's (S-1140, ADR-0433):
an overrule is the operator's answer. flai thread overrule, with --dry-run too,
and flai hostapi thread.overrule are refused to all of them, the delegate
included. The refusal says that the command is the operator's to run, and to ask
them on a thread, saying what is wrong with the decision. The delegate, which
opens no thread, is told to say it in its log, and a sub-agent in its final
message. The operator's own session overrules. flai ledger and flai hostapi
ledger.get, which show each decision and what an overrule of it would do, are
reads, open to all.

Nor does any of them write the record of the operator's standing preferences,
operator-preferences.md in the design folder's system folder, but the delegate by
flai preference add in its own session (S-1139, ADR-0433): the delegate decides by
it in the operator's place. These are refused to every other one, and to the
delegate's sub-agents. flai preference add and strike are, and so is one whose
subcommand the shell or xargs makes; the delegate may not strike either, by
command or with flai hostapi preference.strike (S-1140), which is refused to all
of them. flai doc save and flai file save of the record are, on the main
checkout or with --story, and with a path the shell makes, as are flai hostapi
doc.save and file.save, whatever they carry. An edit of it is, by any of the
harness's tools. And a shell command that writes it is, as far as the guard
reads one: a redirection, sed -i, cp, mv, rm, a patch, git checkout, restore,
rm, and mv, and a script the line gives a shell or an interpreter, and a command
whose files the shell, xargs, or find makes when the line names the record. The
path decides, in the main checkout and in every worktree, with .., in full, or
through a link, whether or not the file is there yet and the manifest reads. The
guard reads the line and not what a program then writes, so a script of the
project's own, a formatter, or a command given a wider folder passes this rule.
flai preference list is a read, open to all. The refusal says that the record is
the operator's, who changes it with flai preference or as a document on the
dashboard, and to ask for a change on a thread. The operator's own session is
not held, but for its sub-agents, and under the template's Claude Code hook
those are held in their commands and not in their edits, as with the classes
above.

Nor does any of them waive an acceptance criterion: flai criteria waive and
unwaive, which give and end the operator's approval that a story goes to
review and is accepted with a criterion unticked, are refused, the
orchestrator's included (S-0969, ADR-0379, ADR-0406). flai criteria list
stays open.

Nor does a sub-agent, or a session with FLAI_ROLE set, take the bearer of
the project's HTTP MCP server on a shell line, whatever its role file or
permissions allow (S-1086, ADR-0413): a call the shell sends with it passes
no hook. A line is refused that expands FLAI_MCP_TOKEN, names it to a
program that may read it, as printenv FLAI_MCP_TOKEN or a python3 -c does,
or names .flai-cache/mcp.token to a program that reads files, in a shell's
-c script, an eval, a script file, or a heredoc as well; and, while the
session holds a bearer, one that prints the whole environment, as env or
printenv does with no name. A search for either name with grep, rg, or git
grep passes, without the $. The refusal tells it to call the flai tool
itself or to ask. It knows the usual ways to write such a line, not every
one, and does not see code that reads the variable in an
interpreter's heredoc, a search or a copy of a folder that holds the file,
or a read with the harness's Read tool.

With FLAI_ROLE set, the session's own calls, which carry no agent_id, are
held to its role's file under the design folder's workflows/roles/, the
one whose role is FLAI_ROLE (S-0416, ADR-0207): the planner's, the
orchestrator's, the analyzer's, the curator's, the delegate's, and any role a
project defines. The reads a sub-agent has pass. Each flai MCP tool, flai command,
and file edit (files, a folder it may edit under) the file lists passes,
under the condition an entry names; one inside a permissions entry passes
only while its setting is on in the system-flow.yaml of the project the
hook runs in, read at each call: orchestration.permissions.<p> for the
orchestrator, roles.<name>.permissions.<p> for any other role. An entry
flai check reports as roles.grant is never granted. Everything else is
refused, naming the role, the rule, and the file, and telling it to ask the
operator with thread_open on the item, or the delegate, which opens no thread,
to leave the thread to them. A shell command that writes a file
is held to its files as an edit is, as above. A built-in role with no file
in the project is held to flai's baseline copy of it. A defined role with no file
or whose project cannot be read, and any role whose own file does not
parse, fail closed: reads pass, and every write is refused, naming the file
and flai check. A thread condition passes only a --by naming the role
itself. A refusal of a built-in role's is worded as before the files held
it. The role's sub-agents are held as any sub-agent is. The paragraphs
below are what the baseline files list.

In a planner session, one flai serve starts with FLAI_ROLE=plan, the
session's own calls are held to planning (planner.md, strategic-agents.md):
besides what a sub-agent may do, the MCP tools inbox, item_new, item_edit,
thread_open, thread_reply, activity_log, wait_for_events, and item_move to
backlog; the commands story new, epic new, task new, edit, touches, thread
new and reply, issue new and bump, and move to backlog. item_edit and edit
may not finalize a draft (draft false, --no-draft) nor set or clear a cost
of delay input (--revenue-per-week, --penalty-per-week,
--time-lost-per-cycle, --clear-cost-of-delay), which are the operator's; a
value passes. A story the planner creates is a draft for the operator to
finalize: item_new of a story needs draft true, and story new needs
--draft. It refuses the planner every other flai tool and command, git's
writes, and the Edit, Write, and NotebookEdit tools. The planner's
sub-agents are held as any sub-agent is.

In an orchestrator session, one flai serve starts with
FLAI_ROLE=orchestrate, the session's own calls are held to orchestrator.md,
whose permissions entries name orchestration.permissions in the
system-flow.yaml of the project the hook runs in (S-0218), each off when
unset or when the manifest is unreadable.
Whatever its permissions it may do what a sub-agent may, call inbox,
activity_log, wait_for_events, and thread_open, and run thread new and
issue new and bump. Each permission allows more: plan_backlog_epics the
MCP tool plan and flai plan on an epic; plan_backlog_stories the MCP tool
plan and flai plan on a story, item_edit of a story with cost_of_delay's
revenue_per_week, penalty_per_week, and time_lost_per_cycle, none empty,
and flai edit of a story with --revenue-per-week, --penalty-per-week, and
--time-lost-per-cycle, none empty, each with nothing else to change (no
value, no clear), and every reply and resolve on a thread a story's planner
opened (planner-S-nnnn), where without it answer_threads holds and a
refusal names plan_backlog_stories (S-0328, ADR-0119); finalize_drafts
item_edit with draft false and flai edit --no-draft, each with nothing else
to change;
promote_to_ready item_move and flai move of a story to ready; order_ready
flai order --by <policy> --apply; answer_threads a reply on a thread
another opened, with thread_reply or flai thread reply, as a recommendation
(recommendation true, --recommend) while it is recommend, and also as an
answer citing a source (source, --source) while it is autonomous, so that an
answer it cannot source goes to the operator as a recommendation (S-0220);
accept_reviews flai accept and flai move <story> done, each only with --by
orchestrator, so that it accepts as itself and as nobody else (S-0221,
ADR-0093), and the MCP tool queue_add and flai queue add with --by
orchestrator, which enqueue a story for the merge queue to land, while flai
queue remove, hold, and resume and flai accept --batch are refused whatever
its permissions, so that it never lands, bisects, holds, or dequeues by hand
(S-0403); publish the MCP tool release_publish alone, while flai
release other than --evaluate, flai push, git push, and git tag that makes
or deletes a tag are refused whatever its permissions (S-0222, ADR-0094).
On a thread it opened it follows up and resolves, but never recommends or
answers; it never resolves another's thread but a story's planner's, never
confirms a recommendation, and never names another author with --by. A call
a permission would allow is refused while it is off, naming it (it needs
orchestration.permissions.<name>); anything else that writes is refused
as what the orchestrator never does: plan for anything but an epic or a
story, an edit other than
those above, flai order placing a story by hand, item_move to done, whose
refusal names flai accept --by orchestrator, other flai tools and
commands, git's writes, and the
Edit, Write, and NotebookEdit tools. Whether a story it promotes is held,
a draft, or over the ready limit is flai's to check as it moves it, not
the guard's: the guard reads the call, not the board. Each
refusal is logged under ## Refusals in wip/agents/orchestrator.md, with
its time, the call, and the permission it needs; a refusal that cannot be
logged is warned of and refused all the same. The orchestrator's
sub-agents are held as any sub-agent is.

In an analyzer session, one flai serve starts with FLAI_ROLE=analyze, the
session's own calls are held to reads and its report (S-0223, analyzer.md,
whose files entry is {design}/analysis/): besides what
a sub-agent may do, flai stats among it, the MCP tools inbox, activity_log,
thread_open, thread_reply, and wait_for_events; and Edit, Write, and
NotebookEdit on a file under the manifest's design folder's analysis/ (its
report and the folder's README.md), resolved from the project's root with
.. and symbolic links followed, so that neither leads out of the folder.
An edit anywhere else is refused naming the folder, as is every edit when
the project is unreadable. It may also file and bump the issues its
findings call for (S-0224): flai issue new and bump, and the MCP tools
issue_new and issue_bump. item_new, item_edit, item_move, issue_story, and
flai issue story, story, epic, and task are refused as the analyzer authors
no stories; every other flai tool and command that writes, flai issue close
among them, and git's writes are refused too. The analyzer's sub-agents are
held as any sub-agent is.

In a curator session, one flai serve starts with FLAI_ROLE=curate, the
session's own calls are held to the digest (S-0431, ADR-0196, curator.md):
besides what
a sub-agent may do, the MCP tools inbox, activity_log, thread_open,
thread_reply, and wait_for_events, and flai digest harvest, new, and edit,
and absorb, cited, and compact (S-0432, ADR-0199), which mark an entry
absorbed, record each entry's citers, and compact the entries no one cited
within digest.compact_after. Edit, MultiEdit, Write, and NotebookEdit are
refused on every file, as are flai digest seed, item_new, item_edit,
item_move, issue_new, issue_bump, and every other flai tool and command
that writes, curate, analyze, and plan among them, and git's writes; each
refusal says that the curator writes digest entries only with flai digest
new, edit, absorb, cited, and compact. The curator's sub-agents are held
as any sub-agent is.

In a delegate session, one flai serve starts with FLAI_ROLE=decide, the
session's own calls are held to delegate.md (ADR-0433): besides what a
sub-agent may do, the MCP tools thread_decide, activity_log, issue_new,
issue_bump, and issue_story, and flai thread decide, which answers a thread in
the operator's place, and flai issue new, bump, and story, the last of which
makes a draft story of an issue. It is refused every other flai tool and command
that writes, on a thread, a work item, a criterion, an acceptance, a release, or a
setting, git's writes, and Edit, MultiEdit, Write, and NotebookEdit on every
file, whatever the project's settings. A refusal of its role file's tells it to
leave the thread to the operator and say so with activity_log. Its decisions and
its issue calls work in the main checkout alone: for an issue story and commit, and --story, --commit,
--autocommit, and --upstream, are refused, and so is either command on a line
that may run it in another folder than the project's root. What the guard takes for a
read and writes is refused too: flai check --fix and --record-issues, flai
verify without --last, the MCP tool test and flai test without --manual, a
command that reads only with one of its flags, such as flai release --evaluate,
where another flag may take it for its value, or after -- or with a word the
shell expands, and every flai command with --config or on a line that sets or
clears HOME or a FLAI_ variable. So are a line that substitutes a command's
output, a program whose name the shell makes as it runs, a word a brace
expansion may make a flag of, a git word that begins with a variable outside
quotes or holds one in a flag's name, a $' quote, and a flai command with a word
the shell makes or with words from xargs; a title or a note in one pair of
quotes passes, one that holds a backtick in single quotes. So is every script
file but the project's scripts/flai.sh. Its role file is the main checkout's,
whichever worktree the session stands in. The delegate's sub-agents only read:
they write no file but under the temporary folder, and no ADR.

In an assistant turn, one flai starts with FLAI_ROLE=assist, the session's
own calls are held to assistant.md (ADR-0373, S-0970): besides what a
sub-agent may do, it writes draft stories, epics, tasks, edits, threads, and
issues, blocks and unblocks an item, sets touches, and moves an item to
backlog. Each permission under roles.assistant.permissions in
system-flow.yaml allows more, while it is on or while the operator allowed
it for the message the turn answers: use_kluster flai kluster up, down, env,
exec, and log; manage_deployments flai kluster deploy, promote, and
teardown, flai checks run, and the MCP tools kluster_deploy, kluster_checks,
and kluster_teardown; run_scripts a script run from a file, by a shell or by
another interpreter such as python3, node, perl, or ruby, or by its own path
when its first line names one, but the project's scripts/flai.sh, which
needs none, while code the line itself gives, as python3 -c does, is no
file; run_commands a shell command that writes files outside the temporary
folder, in any folder; import_projects git clone into, and flai import of, a folder
below one of the host's import folders, which only the operator adds, with
flai serve import add; publish_repos flai release --pending, which the push
host action still holds, the MCP tool release_publish, and git push and git
remote add in another repository than this project's (S-0974, ADR-0383);
commit_repos git add, git commit, and git tag in another repository than this
project's (S-0976, ADR-0386), and there git fetch, git ls-remote, git switch,
git checkout of a new or detached branch, and git merge and git pull with
--ff-only, to bring its clone up to date (S-0981, ADR-0388); publish_packages npm publish, pnpm publish, and yarn
publish of a package in a folder outside this project;
edit_documents flai doc save and flai file save of a file under the design or
docs folder, and flai adr new, accept, and topics (S-1131, ADR-0434);
plan_backlog_epics and
plan_backlog_stories the planner on an epic or a story;
set_cost_of_delay cost of delay inputs; finalize_drafts finalizing a draft
and creating a story that is not one; promote_to_ready a move to ready; and
order_ready flai order --by <policy> --apply. What the operator allowed for
one message is in FLAI_ALLOW, names joined by commas, which flai sets on the
turn's process and the guard reads in the hook's own environment, so that
the assistant cannot allow itself anything; the host's import folders are in
FLAI_IMPORT_ROOTS, set and read the same way. A clone or an import passes only
as git clone <repository> <folder> or flai import <folder>, the folder by its
full path, with .. and symbolic links followed, and the flags the refusal of
another lists. A push passes only as git -C <folder> push <remote>
<refspec>, and a remote as git -C <folder> remote add <name> <url>, each a
command of its own with the folder's full path. What a commit stages, the
commit, and a tag pass in the same way, as git -C <folder> add <path>, git -C
<folder> commit -m <message>, and git -C <folder> tag <name>, the message in
quotes, without a $, a backtick, or a backslash. A clone is brought up to
date in the same way, as git -C <folder> fetch <remote> [<refspec>...] or
fetch --all, ls-remote <remote> [<pattern>...], switch <branch>, switch
--detach <commit>, switch -c <new> [<start>], checkout -b <new> [<start>],
checkout --detach <commit>, merge --ff-only <commit>, or pull --ff-only
[<remote> [<branch>]], with the flags the refusal of another lists; git
checkout <name> is refused, naming git -C <folder> switch <name>, since git
reads a name no branch has as a path. A package's publish passes
only as npm publish <folder>, pnpm publish <folder>, or yarn publish <folder>,
a command of its own with the folder's full path; npm --prefix is refused,
since npm publishes the working directory under it. A save passes only as
flai doc save <path> or flai file save <path>, a command of its own with the
path from the project's root, each word written out, no flag but --hash,
--json, --message, --trailer, --verbose, and --yes, and no other
file written on the line but a temporary one, such as the content's. The path
must lie under the manifest's design or docs folder as written and with ..
and symbolic links followed. The content, from a file or a heredoc whose
delimiter is in quotes, is not judged. flai adr new, accept, and topics pass
with --autocommit, and without --commit, --story, and --config. Each runs at the root of the main
checkout, on a line that changes no folder but begins with cd <the project's
root> &&. It writes through flai in its
own project alone, the one Claude Code names to the hook in CLAUDE_PROJECT_DIR
or else the working directory's (S-0978): every flai write its file lists but
flai import, which names its folder, is refused on a line that changes to a
folder of no checkout of this project, with cd, pushd, env -C, sudo -D, or
find -execdir, in a script the guard reads too, or in a session that stands in
one, until the line begins with cd <the project's root> &&. The refusal names
flai issue new and bump --upstream, which file in the system-flow project from
this one, under no permission. A refusal for want of a
permission tells it to ask the operator for it in its answer. Whatever its
permissions, a push that forces (--force, -f, --force-with-lease, --mirror,
or a + refspec) or deletes a ref (--delete, --prune, or a :<ref> refspec),
git push in this project's main checkout or a story's worktree, a commit or a
new tag there, a commit that amends the last one (--amend) or skips the
repository's hooks (--no-verify, -n, or -c core.hooksPath=<path>), a tag
moved (-f, --force) or deleted (-d, --delete), git fetch, ls-remote,
switch, checkout, merge, or pull in this project's main checkout or a story's
worktree, a fetch or a pull that forces (--force, -f, or a + refspec) or
prunes (--prune, -p, --prune-tags, -P), any of them with --upload-pack or
--exec, a switch or a checkout that throws away or merges local changes
(--force, -f, --discard-changes, --merge, -m, --conflict), resets a branch
(-B, -C, --force-create), makes an orphan (--orphan), or checks out paths
(--, --patch, -p, --ours, --theirs, --pathspec-from-file), a merge or a pull
that is not a fast-forward (--no-ff, --ff, --squash, --rebase, -r, -s,
--strategy, -X) or that aborts, quits, or continues a merge, each read in
git's abbreviations and clusters of flags, a publish of one of this
project's folders, npm, pnpm, and yarn unpublish, deprecate, dist-tag, owner,
access, team, org, profile, token, login, logout, and adduser, which take back
what is published or change the operator's npm account, and version, which
commits and tags by itself, a save of a file under the design folder's
workflows, which holds the role files, the board, and the formulas and which a
story changes, under the wip folder, in a .git or .claude folder, of a
.mcp.json, or outside the design and docs folders, a document written in a
story's worktree, the kluster
program, the cluster's own kubeconfig, a file edit, git's other writes, an
acceptance, a release in any other form, flai push, and the host
configuration are refused it, and so is a shell command that writes, or
changes to, a .git, .claude, .flai, or workflows/roles folder,
system-flow.yaml, .mcp.json, .claude.json, or .gitconfig outside the
temporary folder.

No sub-agent, and no session flai serve starts, runs flai assistant or asks
flai hostapi for an assistant method (S-0970): the conversations are the
operator's, and a message in one has the assistant act for them.

No sub-agent, planner, orchestrator, analyzer, or curator starts the
analyzer or the curator: the MCP tools analyze and curate and flai analyze
and curate are refused to each, as the MCP tool plan is.

Given a SubagentStart or SubagentStop hook's input, as hook_event_name
says, it records the sub-agent (its agent_id and agent_type, and when it
started) as running in the hook's session, or no longer, in
.flai-cache/guard/<session_id>.json in the project's main checkout, under a
lock, since a layer's sub-agents start at once. It refuses neither and says
nothing; a record it cannot write is warned of. In a story's agent's
session, one flai serve starts with FLAI_STORY and no FLAI_ROLE, it refuses
the agent's own wait_for_events while the session's record lists a
sub-agent running and no unresolved thread is on the story or one of its
tasks (S-0285): wait_for_events reports work items and threads, not
sub-agents, so it would run to its timeout. The refusal names the running
sub-agents and says to wait for one by launching it with the Agent tool's
run_in_background set to false, which returns its result as the tool's
result. With a thread on the story open, the agent waits on the designer,
and the call passes and returns on the answer. A project, record, or
threads it cannot read let the call through.

The template's .claude/settings.json runs it before Bash and flai's MCP
tools, on SubagentStart and SubagentStop, and, in a strategic role's or a
story's agent's session alone, before Edit, MultiEdit, Write, and
NotebookEdit as well, behind the condition

  [ -n "$FLAI_ROLE" ] || [ -n "$FLAI_STORY" ] || exit 0;

so that a role's file edits, a defined role's among them (S-0416), are held
to its role file, and a story's sub-agent's write in a .claude/ folder
meets the refusal above (S-0299). In the operator's own session, where
neither is set, a file edit does not run it.`,
		Example: `  flai guard < hook-input.json`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			reader, ok := guard.ReaderFor(harness)
			if !ok {
				a.logger().Warn("no reader for the harness, the call passes", "component", "guard", "harness", harness, "readers", strings.Join(guard.Harnesses(), ", "))
				return nil
			}
			data, err := io.ReadAll(cmd.InOrStdin())
			if err != nil {
				a.logger().Warn("hook input unreadable", "component", "guard", "err", err.Error())
				return nil
			}
			g := guardFor(cmd.Root())
			a.guardReads(&g)
			h, err := reader.Read(data, g)
			if err != nil {
				a.logger().Warn("hook input is not a tool call", "component", "guard", "err", err.Error())
				return nil
			}
			if h.SubAgent != nil {
				a.recordSubAgent(*h.SubAgent)
				return nil
			}
			// every call of one tool call shares its caller, its session, and
			// its kind; an OpenCode patch makes one per file it writes
			calls := h.Calls()
			call := h.Call
			// the orchestrator's permissions, and the activity document its
			// refusals are logged in; guardRole gives it its role file
			var repo *workitem.Repo
			if g.Role == guard.RoleOrchestrate && !call.Subagent {
				if repo, err = a.guardProject(); err != nil {
					a.logger().Warn("project unreadable, the orchestrator's permissions are taken as off", "component", "guard", "err", err.Error())
				} else {
					g.Permissions = repo.Manifest.Orchestration.Permissions
					flow := repo.Flow()
					g.Workflow = &flow
				}
			}
			if guard.HeldByFile(g.Role) && !call.Subagent {
				a.guardRole(&g, cmd.Root())
			}
			protectedWrite := slices.ContainsFunc(calls, func(c guard.Call) bool { _, ok := guard.ProtectedWrite(c); return ok })
			if protectedWrite && (call.Subagent || g.Role == "" && g.Story != "") {
				g.AutoApprove = a.guardAutoApprove()
			}
			if g.Role == "" && g.Story != "" && !call.Subagent {
				a.holdWaits(&g, call.Session, call.Transcript)
			}
			if call.Subagent && call.Kind == guard.Shell {
				g.ReadOnly = a.guardReadOnly()
			}
			v := guard.DecideAll(g, calls)
			code := reader.Answer(v, a.errOut)
			if v.Outcome != guard.Allow && repo != nil && v.Call != "" {
				if _, err := repo.AppendRefusal(workitem.ActivityOrchestrator, workitem.ActivityRefusal{At: a.now(), Call: v.Call, Needs: v.Needs}); err != nil {
					a.logger().Warn("refusal not logged in the orchestrator's activity document", "component", "guard", "err", err.Error())
				}
			}
			if code != 0 {
				return &exitError{code: code}
			}
			return nil
		},
	}
	c.Flags().StringVar(&harness, "harness", guard.ClaudeCode, "the harness whose hook runs the guard, which names the reader of its input: "+strings.Join(guard.Harnesses(), ", "))
	return c
}

// guardFor is the guard flai guard holds a call to: the session's role,
// story, agent, and item from the environment, and flai's commands and the
// flags that take no value from its command tree under root.
func guardFor(root *cobra.Command) guard.Guard {
	g := guard.Guard{Role: os.Getenv("FLAI_ROLE"), Story: os.Getenv("FLAI_STORY"), Served: os.Getenv(guard.StartedByEnv) == guard.StartedByServe,
		Agent: os.Getenv("FLAI_AGENT"), Session: os.Getenv("FLAI_SESSION"), Item: os.Getenv("FLAI_ITEM"), NoValue: noValueFlags(root),
		Bearer: os.Getenv(guard.BearerEnv) != ""}
	if g.Role == guard.RoleAssist {
		// the hook's environment is the harness's, which flai set for the turn
		g.Allowed = guard.AllowedIn(os.Getenv(guard.AllowEnv))
		g.ImportRoots = guard.ImportRootsIn(os.Getenv(guard.ImportRootsEnv))
	}
	if story := os.Getenv(guard.MergeStoryEnv); g.Role == guard.RoleMerge && story != "" {
		// flai serve set it on the merger's run for a story's rebase merge;
		// guardRole reads the merge's files (ADR-0400 §3)
		g.Merge = &guard.MergeScope{Story: story, Problem: "its rebase merge was not read, since the project could not be"}
	}
	for _, sub := range root.Commands() {
		g.Commands = append(g.Commands, sub.Name())
	}
	return g
}

// guardReads gives g the folder the session stands in and how it reads the
// manifest a file write changes (S-1135), a regular file alone, so that a pipe
// does not hold the hook. A working directory it cannot tell is warned of, and
// leaves a relative path to be taken from the project's root.
func (a *app) guardReads(g *guard.Guard) {
	dir, err := a.workingDir()
	if err != nil {
		a.logger().Warn("working directory unknown", "component", "guard", "err", err.Error())
	}
	g.Dir = dir
	g.ReadFile = func(name string) ([]byte, error) {
		info, err := os.Stat(name)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%s is not a regular file", name)
		}
		return os.ReadFile(name)
	}
}

// noValueFlags is the flags that take no value, those whose NoOptDefVal is
// set, of root, keyed "", and of each of its commands, keyed by its name, as
// cobra's Find reads them (I-0358): each command's own flags and the
// persistent ones it inherits, as --name and -shorthand. --help and -h are in
// every set, since cobra adds the help flag only to the command it runs. The
// guard reads no deeper than a command's subcommand, so the commands below
// those are not walked.
func noValueFlags(root *cobra.Command) guard.NoValue {
	nv := guard.NoValue{"": commandNoValue(root)}
	for _, c := range root.Commands() {
		nv[c.Name()] = commandNoValue(c)
	}
	return nv
}

// commandNoValue is the flags of c that take no value, its local and its
// inherited ones, sorted, --help and -h among them.
func commandNoValue(c *cobra.Command) []string {
	names := []string{"--help", "-h"}
	add := func(f *pflag.Flag) {
		if f.NoOptDefVal == "" {
			return
		}
		names = append(names, "--"+f.Name)
		if f.Shorthand != "" {
			names = append(names, "-"+f.Shorthand)
		}
	}
	c.LocalFlags().VisitAll(add)
	c.InheritedFlags().VisitAll(add)
	slices.Sort(names)
	return slices.Compact(names)
}

// guardProject is the project the hook runs in, from the working directory,
// for its manifest and the orchestrator's activity document.
func (a *app) guardProject() (*workitem.Repo, error) {
	start := a.cwd
	if start == "" {
		var err error
		if start, err = os.Getwd(); err != nil {
			return nil, err
		}
	}
	return workitem.Open(start)
}

// assistantsProject is the project the assistant's turn was started in, with
// g's Dir the working directory. Claude Code names the project to its hooks
// in CLAUDE_PROJECT_DIR; a harness that names none has the working
// directory's. The two differ once the assistant changed to a folder of
// another project the operator lets it reach, whose role file and settings
// are not the ones that hold it (S-0978).
func (a *app) assistantsProject(g *guard.Guard) (*workitem.Repo, error) {
	dir, err := a.workingDir()
	if err != nil {
		return nil, err
	}
	g.Dir = dir
	if root := os.Getenv("CLAUDE_PROJECT_DIR"); root != "" {
		return workitem.Open(root)
	}
	return a.guardProject()
}

// mainProject is the main checkout of the project, for a role held to it
// whichever linked worktree, with a manifest of its own, its session changed
// to. It is the merger's, where flai serve starts it: the session's worktree
// (ADR-0398 §4) and that of the story whose rebase merge it settles (ADR-0400
// §3) hold copies of its role file it may edit, so its files entries, the
// merge, and its role file are read from the main checkout.
func (a *app) mainProject() (*workitem.Repo, error) {
	repo, err := a.guardProject()
	if err != nil || !repo.IsWorktree() {
		return repo, err
	}
	return workitem.Open(repo.MainRoot)
}

// delegatesProject is the main checkout of the project the delegate was
// started in, with g's Dir the working directory, as the assistant's are
// told apart (assistantsProject): a story's branch does not change what it
// may do before the story is accepted, and a folder of another project it
// changed to does not hold it (ADR-0433 §7).
func (a *app) delegatesProject(g *guard.Guard) (*workitem.Repo, error) {
	repo, err := a.assistantsProject(g)
	if err != nil || !repo.IsWorktree() {
		return repo, err
	}
	return workitem.Open(repo.MainRoot)
}

// guardRole gives g what it needs to hold a session to its role file
// (S-0416, ADR-0207): flai's subcommands from root's tree and, from the
// project the hook runs in, the merger's and the delegate's main checkout of
// it (mainProject, delegatesProject), what holdToRole reads. For a role a
// project defines, a project it cannot read sets RoleProblem, and the guard
// fails closed. A built-in role is held to flai's baseline file of it, with no root, when the
// project cannot be read, so that it edits no file.
func (a *app) guardRole(g *guard.Guard, root *cobra.Command) {
	g.Subcommands = map[string][]string{}
	for _, c := range root.Commands() {
		for _, sub := range c.Commands() {
			g.Subcommands[c.Name()] = append(g.Subcommands[c.Name()], sub.Name())
		}
	}
	builtIn := guard.BuiltInFromFile(g.Role)
	var repo *workitem.Repo
	var err error
	switch g.Role {
	case guard.RoleAssist:
		repo, err = a.assistantsProject(g)
	case guard.RoleMerge:
		repo, err = a.mainProject()
	case guard.RoleDecide:
		repo, err = a.delegatesProject(g)
	default:
		repo, err = a.guardProject()
	}
	if err != nil {
		switch {
		case g.Role == guard.RoleAnalyze:
			// the one built-in role that edits a file is told it may not
			a.logger().Warn("project unreadable, the analyzer may edit no file", "component", "guard", "err", err.Error())
			return
		case builtIn && g.Role == guard.RoleAssist:
			// every setting the operator turned on reads as off: say why (I-0500)
			a.logger().Warn("project unreadable, the assistant is held to flai's baseline file with its settings off", "component", "guard", "role", g.Role, "err", err.Error())
			return
		case builtIn:
			a.logger().Debug("project unreadable, the role is held to flai's baseline file", "component", "guard", "role", g.Role, "err", err.Error())
			return
		}
		g.RoleProblem = fmt.Sprintf("the project could not be read for the role file of %s (%v); run flai check in it", g.Role, err)
		a.logger().Warn("project unreadable, the role is refused every write", "component", "guard", "role", g.Role, "err", err.Error())
		return
	}
	holdToRole(g, repo)
}

// holdToRole gives g what holds its role to its file in repo, for the hook
// and for the HTTP MCP server's judge alike (ADR-0413): the project's root,
// folders, and workflow, the analyzer's reports folder, the threads'
// openers, the merger's rebase merge, the file whose role is g.Role, and the
// manifest's roles.<name>.permissions of it; the orchestrator's stay in
// orchestration.permissions, which the caller reads. A folder of role files it
// cannot read, or, for a role a project defines, no file that holds the role,
// sets RoleProblem, naming the file or the folder and flai check, and the
// guard fails closed. A built-in role with no file of its own in the project
// is held to flai's baseline file of it, and to the manifest's
// roles.<name>.permissions of it; its own <name>.md that does not parse fails
// it closed too.
func holdToRole(g *guard.Guard, repo *workitem.Repo) {
	builtIn := guard.BuiltInFromFile(g.Role)
	design := repo.Manifest.Layout["design"]
	// a move's target and a role file's to conditions name the project's
	// states, its own workflow file's when it has one (ADR-0307)
	flow := repo.Flow()
	g.Root, g.Design, g.Opener, g.Workflow = repo.Root, design, guard.ThreadOpener(repo), &flow
	g.Docs, g.Wip, g.Worktree = repo.Manifest.Layout["docs"], repo.Manifest.Layout["wip"], repo.IsWorktree()
	if g.Merge != nil {
		mergeScope(g.Merge, repo.Root)
	}
	if g.Role == guard.RoleAnalyze {
		g.Reports = analysis.Dir(repo.Manifest)
	}
	all, problems, err := roles.Load(repo.Root, design)
	if err != nil {
		g.RoleProblem = fmt.Sprintf("%v; run flai check", err)
		return
	}
	for _, r := range all {
		if r.Role == g.Role {
			g.RoleFile, g.RolePermissions = &r, repo.Manifest.Roles[r.Name].Permissions
			return
		}
	}
	base, _ := roles.BaselineFor(design, g.Role)
	var why []string
	for _, p := range problems {
		if !builtIn || p.Path == base.Path {
			why = append(why, fmt.Sprintf("%s does not parse: %s", p.Path, p.Message))
		}
	}
	switch {
	case len(why) > 0:
	case builtIn:
		// held to flai's baseline file, the role's settings are still the
		// manifest's, as the assistant's turn note reads them (I-0500)
		g.RolePermissions = repo.Manifest.Roles[base.Name].Permissions
		return
	default:
		why = append(why, fmt.Sprintf("no role file under %s has role %s", roles.Dir(design), g.Role))
	}
	g.RoleProblem = strings.Join(why, "; ") + "; run flai check"
}

// mergeScope reads into m the files of the current round of m.Story's
// rebase merge in the main checkout at root, each absolute in the story's
// worktree, which the merger's run may edit (ADR-0400 §3); a merge that is
// not open, or cannot be read, leaves none, with Problem saying why, so that
// the run edits no file.
func mergeScope(m *guard.MergeScope, root string) {
	rebase, err := upgrade.LoadRebase(root, m.Story)
	if err != nil {
		m.Files, m.Problem = nil, fmt.Sprintf("its rebase merge could not be read: %v", err)
		return
	}
	m.Files, m.Problem = nil, ""
	for _, f := range rebase.Files {
		m.Files = append(m.Files, filepath.Join(rebase.Worktree, filepath.FromSlash(f.Path)))
	}
}

// guardAutoApprove reports whether the operator enabled auto-approve for the
// project the hook runs in, by its main checkout's root, as flai mcp reads it
// for permission_prompt (S-0299). A project or configuration it cannot read
// is warned of and enables nothing, so a sub-agent's write in a .claude/
// folder is refused.
func (a *app) guardAutoApprove() bool {
	repo, err := a.guardProject()
	if err != nil {
		a.logger().Warn("project unreadable, auto-approve is taken as off", "component", "guard", "err", err.Error())
		return false
	}
	cfg, _, err := a.loadConfig()
	if err != nil {
		a.logger().Warn("configuration unreadable, auto-approve is taken as off", "component", "guard", "err", err.Error())
		return false
	}
	return cfg.ActionEnabled(hostapi.ActionAutoApprove, mainRootOf(repo))
}

// guardReadOnly says which sub-agents are read-only, from the definitions of
// the project the hook runs in (S-0368, ADR-0141). Outside a project it is
// logged at debug and holds Claude Code's built-in Explore and Plan alone
// read-only, so that every other sub-agent's shell writes pass.
func (a *app) guardReadOnly() func(string) bool {
	repo, err := a.guardProject()
	if err != nil {
		a.logger().Debug("project unreadable, only Explore and Plan are taken as read-only", "component", "guard", "err", err.Error())
		return guard.ReadOnlyAgents("")
	}
	return guard.ReadOnlyAgents(repo.Root)
}

// recordSubAgent notes in the project's .flai-cache/guard that ch's
// sub-agent started or stopped in its session. It says nothing when it
// does, and warns when it cannot: the guard fails open.
func (a *app) recordSubAgent(ch guard.SubAgentChange) {
	repo, err := a.guardProject()
	if err == nil {
		err = guard.RecordChange(filepath.Join(repo.CacheDir(), guard.RecordDir), ch, a.now())
	}
	if err != nil {
		a.logger().Warn("sub-agent not recorded", "component", "guard", "agent_id", ch.ID, "stopped", ch.Stopped, "err", err.Error())
	}
}

// holdWaits gives g what it needs to hold a story's agent's wait_for_events:
// the sub-agents session's record lists as running, once those whose
// foreground launch has its result in the session's transcript are dropped
// from it (ADR-0315), and whether a thread on the story is open, each read
// from the project only when the call is decided on. A project, a record, or
// threads it cannot read are warned of and let the call through; a
// transcript it cannot read is warned of and prunes nothing.
func (a *app) holdWaits(g *guard.Guard, session, transcript string) {
	project := sync.OnceValues(a.guardProject)
	g.Running = func() ([]guard.SubAgent, error) {
		repo, err := project()
		if err != nil {
			a.logger().Warn("project unreadable, the story's agent's wait is let through", "component", "guard", "err", err.Error())
			return nil, err
		}
		dir := filepath.Join(repo.CacheDir(), guard.RecordDir)
		running, err := guard.Running(dir, session)
		if err != nil {
			a.logger().Warn("sub-agents unreadable, the story's agent's wait is let through", "component", "guard", "err", err.Error())
			return running, err
		}
		return a.pruneEnded(dir, session, transcript, running), nil
	}
	g.ThreadOpen = func() (bool, error) {
		repo, err := project()
		if err == nil {
			var open bool
			if open, err = guard.StoryThreadOpen(repo, g.Story)(); err == nil {
				return open, nil
			}
		}
		a.logger().Warn("threads unreadable, the story's agent's wait is let through", "component", "guard", "story", g.Story, "err", err.Error())
		return false, err
	}
}

// pruneEnded drops from running, and from session's record in dir, the
// sub-agents whose foreground launch has its result in the session's
// transcript (ADR-0315): such a sub-agent has ended though no SubagentStop
// reported it, as one that ends on an API error does (I-0376). With no
// sub-agent running it reads nothing. A transcript it cannot read is warned
// of, and one it is not given, as another harness's input may name none, is
// logged at debug; running is then kept. A record it cannot write is warned
// of, and the ended sub-agents are left out of the decision all the same.
func (a *app) pruneEnded(dir, session, transcript string, running []guard.SubAgent) []guard.SubAgent {
	if len(running) == 0 {
		return running
	}
	if transcript == "" {
		a.logger().Debug("no session transcript named, the record of running sub-agents is kept", "component", "guard")
		return running
	}
	ids := make([]string, len(running))
	for i, s := range running {
		ids[i] = s.ID
	}
	ended, err := guard.EndedSubAgents(transcript, ids)
	if err != nil {
		a.logger().Warn("session transcript unreadable, the record of running sub-agents is kept", "component", "guard", "err", err.Error())
		return running
	}
	if len(ended) == 0 {
		return running
	}
	if err := guard.Forget(dir, session, ended); err != nil {
		a.logger().Warn("ended sub-agents not dropped from the record", "component", "guard", "agent_ids", ended, "err", err.Error())
	}
	return slices.DeleteFunc(running, func(s guard.SubAgent) bool { return slices.Contains(ended, s.ID) })
}
