package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/assistant"
	"github.com/bytepunx/system-flow/flai/internal/serve"
)

// flai assistant: the operator's conversations with the project's assistant,
// from a shell (S-0953, ADR-0373).
func newAssistantCmd(a *app) *cobra.Command {
	c := &cobra.Command{
		Use:   "assistant",
		Short: "Talk to the project's assistant from a shell: list, show, send to, and delete its conversations",
		Long: `The project's assistant is an agent you talk to about the project, or about
an idea before it is an epic or a story (ADR-0373). It answers from the
project's documents, work items, and threads through the flai MCP tools,
says where each answer comes from. It does what you ask, and what a task
you gave it needs, through flai: it writes work items, threads, and issues,
and asks when it is unsure. Working with the kluster, deployments, scripts,
importing projects, publishing, committing in other repositories, publishing
npm packages, planning, promoting, and ordering need your permission, which
you give for one message with flai assistant send --allow, or always with
flai manifest set roles.assistant.permissions.<permission>=true or on the
assistant's Settings tab in the dashboard. The text below the marker of its
role file, design/workflows/roles/assistant.md, is the project's own prompt
for it.

Your conversations with it are kept in flai serve's state folder on this
host, under assistant/<project key>, outside the repository: no commit,
agent, or container sees them, and deleting one removes it from the host.

Each message you send with flai assistant send runs one turn of the
assistant on assistant.agent in system-flow.yaml, over the project's agent,
in this process, as you: it reaches flai through the project's HTTP MCP
server, which must be running (flai host runs it for every project flai
serve serves, or flai mcp start), with your permissions. A turn resumes the
conversation's harness session, so the assistant remembers what was said.
One turn runs in a conversation at a time: a message sent while one runs
waits for it.

It is the assistant host action, off until you enable it (flai serve enable
assistant). Every subcommand refuses, and says which, while the action is
off for the project or while assistant.agent has enabled: false.`,
		Example: `  flai serve enable assistant
  flai assistant send "What is in progress, and what holds it back?"
  flai assistant list
  flai assistant show c-20261212T100000Z-3fa2c1
  flai assistant send --to c-20261212T100000Z-3fa2c1 "And which story is next?"
  flai assistant delete c-20261212T100000Z-3fa2c1`,
	}
	c.AddCommand(newAssistantListCmd(a), newAssistantShowCmd(a), newAssistantSendCmd(a), newAssistantDeleteCmd(a))
	return c
}

func newAssistantListCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the project's conversations with its assistant, the newest activity first",
		Long: `Lists your conversations with the project's assistant, the newest activity
first: each with its id, when it last changed, how many messages it has,
unread when its newest message is the assistant's or flai's and came after
you last showed it, running while a turn runs in it, and its title, made
from its first message.

--json gives each conversation's id, title, created, updated, messages (how
many), unread, running, and the turn that runs, without the messages: flai
assistant show <id> --json gives them.`,
		Example: `  flai assistant list
  flai assistant list --json`,
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error { return a.assistantList() },
	}
}

func newAssistantShowCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Print a conversation with the assistant, every message with its author and time, and mark it read",
		Long: `Prints the conversation <id>, the id flai assistant list shows: its title,
then every message in order with its author (operator for you, assistant
for its replies, flai for a turn that failed) and when it was written, and
the turn that runs in it, if one does. It marks the conversation read, so
flai assistant list and the dashboard no longer mark it unread.

--json gives the conversation as it is kept: id, title, created, updated,
messages with author, text, and at, session, read_at, and turn.`,
		Example: `  flai assistant show c-20261212T100000Z-3fa2c1
  flai assistant show c-20261212T100000Z-3fa2c1 --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error { return a.assistantShow(args[0]) },
	}
}

func newAssistantSendCmd(a *app) *cobra.Command {
	var to string
	var allow []string
	c := &cobra.Command{
		Use:   "send [--to <id>] [--allow <permission>]... <message...>",
		Short: "Send a message to the assistant, in a new conversation or one you name, and print its reply",
		Long: `Sends <message>, its words joined with spaces, or standard input when it is
-, to the project's assistant: in the conversation --to names, the id flai
assistant list shows, or without --to in a new conversation, whose title
is the message's first line. It runs the turn that answers in this process
and waits for it, then prints the reply, and on standard error the
conversation's id to go on with --to. A message to a conversation in which
a turn runs waits for that turn to end first.

--allow lets the assistant use a permission that is off in its settings
(roles.assistant.permissions) for the turn that answers this message, and no
later one; give it once for each, or several joined by commas:
  use_kluster, manage_deployments, run_scripts, run_commands,
  import_projects, publish_repos, commit_repos, publish_packages,
  edit_documents, plan_backlog_epics, plan_backlog_stories,
  set_cost_of_delay, finalize_drafts, promote_to_ready, order_ready
The conversation records what you allowed with your message. A name that is
none of these is refused, and nothing is sent.

The turn runs on assistant.agent with your permissions through the
project's HTTP MCP server, which must be running. When it fails, flai says
so in the conversation, naming the turn's log; send prints that and exits
1. Ctrl-C stops the turn, which the conversation records as failed.

It refuses, and says why, with nothing written, while the assistant host
action is off for the project, while assistant.agent has enabled: false,
when nothing can start the assistant's agent, while the project's HTTP MCP
server is not running, and while the budget state of the agent's provider
holds its start.

--json gives the conversation as the turn left it, as flai assistant show
--json does.`,
		Example: `  flai assistant send "What is in progress, and what holds it back?"
  flai assistant send --to c-20261212T100000Z-3fa2c1 "And which story is next?"
  flai assistant send --to c-20261212T100000Z-3fa2c1 --allow manage_deployments "Yes, deploy S-0042"
  flai assistant send - < question.md
  flai assistant send --json "Summarise the open threads"`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			text := strings.Join(args, " ")
			if len(args) == 1 && args[0] == "-" {
				data, err := io.ReadAll(cmd.InOrStdin())
				if err != nil {
					return fmt.Errorf("read the message from standard input: %w", err)
				}
				text = string(data)
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return a.assistantSend(ctx, to, text, allow)
		},
	}
	c.Flags().StringVar(&to, "to", "", "the id of the conversation to send to, as flai assistant list shows it; a new conversation when not given")
	c.Flags().StringSliceVar(&allow, "allow", nil, "a permission of the assistant's to allow for this message alone, such as manage_deployments; repeatable")
	return c
}

func newAssistantDeleteCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a conversation with the assistant from this host",
		Long: `Deletes the conversation <id>, the id flai assistant list shows, from this
host: its file in flai serve's state folder, the cache folder and the logs
of its turns, and its turn's record in flai serve's agents.json. There is no
copy elsewhere, so it cannot be undone.

It refuses while a turn runs in the conversation, or a message sent to it
waits for one, saying to wait for the turn to end or to stop it, and while
the assistant host action is off or assistant.agent has enabled: false.

--json gives the id deleted.`,
		Example: `  flai assistant delete c-20261212T100000Z-3fa2c1`,
		Args:    cobra.ExactArgs(1),
		RunE:    func(_ *cobra.Command, args []string) error { return a.assistantDelete(args[0]) },
	}
}

// assistantOn is the serve options and the entry of the project's
// assistant, once serve.CheckAssistant allows it.
func (a *app) assistantOn() (serve.Options, serve.Entry, error) {
	repo, err := a.project()
	if err != nil {
		return serve.Options{}, serve.Entry{}, err
	}
	o, e := a.planOn(repo)
	if err := serve.CheckAssistant(o, e); err != nil {
		return serve.Options{}, serve.Entry{}, assistantRule(err)
	}
	return o, e, nil
}

// assistantRule is err, a *serve.Refused said as a rule, as flai curate says
// it, or err as it is.
func assistantRule(err error) error {
	var no *serve.Refused
	if errors.As(err, &no) {
		return fmt.Errorf("rule: %s", no.Why)
	}
	return err
}

// turnRuns reports whether a turn runs in c: one is recorded and its
// process lives.
func turnRuns(c assistant.Conversation) bool {
	return c.Turn != nil && serve.Alive(c.Turn.PID)
}

// assistantMark is word when yes holds, and - otherwise, for a column of flai
// assistant list.
func assistantMark(yes bool, word string) string {
	if yes {
		return word
	}
	return "-"
}

// assistantList prints the project's conversations, the newest activity
// first.
func (a *app) assistantList() error {
	o, e, err := a.assistantOn()
	if err != nil {
		return err
	}
	list, err := serve.AssistantStore(o, e).List()
	if err != nil {
		return err
	}
	if a.jsonOut {
		out := make([]map[string]any, 0, len(list))
		for _, c := range list {
			out = append(out, map[string]any{"id": c.ID, "title": c.Title, "created": c.Created, "updated": c.Updated, "messages": len(c.Messages), "unread": c.Unread(), "running": turnRuns(c), "turn": c.Turn})
		}
		return a.printJSON(out)
	}
	if len(list) == 0 {
		fmt.Fprintln(a.out, `no conversations with the assistant: start one with flai assistant send "<message>"`)
		return nil
	}
	tw := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tUPDATED\tMESSAGES\tUNREAD\tTURN\tTITLE")
	for _, c := range list {
		fmt.Fprintf(tw, "%s\t%s\t%d\t%s\t%s\t%s\n", c.ID, c.Updated.UTC().Format(time.RFC3339), len(c.Messages), assistantMark(c.Unread(), "unread"), assistantMark(turnRuns(c), "running"), c.Title)
	}
	return tw.Flush()
}

// assistantShow prints conversation id and marks it read.
func (a *app) assistantShow(id string) error {
	o, e, err := a.assistantOn()
	if err != nil {
		return err
	}
	c, err := serve.AssistantStore(o, e).MarkRead(id, a.now())
	if err != nil {
		return err
	}
	if a.jsonOut {
		return a.printJSON(c)
	}
	fmt.Fprintf(a.out, "%s %s\n", c.ID, c.Title)
	for _, m := range c.Messages {
		allowed := ""
		if len(m.Allowed) > 0 {
			allowed = " allowing " + strings.Join(m.Allowed, ", ")
		}
		fmt.Fprintf(a.out, "\n[%s] %s%s\n%s\n", m.Author, m.At.UTC().Format(time.RFC3339), allowed, strings.TrimRight(m.Text, "\n"))
	}
	if turnRuns(c) {
		fmt.Fprintf(a.out, "\na turn runs (pid %d, since %s): its reply is added once it ends\n", c.Turn.PID, c.Turn.Started.UTC().Format(time.RFC3339))
	}
	return nil
}

// assistantSend sends text to the assistant in conversation to, or a new
// one, runs the turn that answers it until it ends or ctx does, and prints
// the reply or flai's word that the turn failed, which exits 1.
func (a *app) assistantSend(ctx context.Context, to, text string, allow []string) error {
	repo, err := a.project()
	if err != nil {
		return err
	}
	o, e := a.planOn(repo)
	if to != "" {
		if c, err := serve.AssistantStore(o, e).Get(to); err == nil && turnRuns(c) {
			fmt.Fprintf(a.errOut, "a turn runs in conversation %s (pid %d): this message waits for it to end\n", to, c.Turn.PID)
		}
	}
	c, err := serve.Assist(ctx, o, e, to, text, allow...)
	if c.ID == "" {
		return assistantRule(err)
	}
	var last assistant.Message
	if len(c.Messages) > 0 {
		last = c.Messages[len(c.Messages)-1]
	}
	if a.jsonOut {
		if perr := a.printJSON(c); perr != nil {
			return perr
		}
	} else {
		fmt.Fprintln(a.out, strings.TrimRight(last.Text, "\n"))
		fmt.Fprintf(a.errOut, "conversation %s: go on with flai assistant send --to %s \"<message>\"\n", c.ID, c.ID)
	}
	if err != nil {
		return err
	}
	if last.Author != assistant.AuthorAssistant {
		return &exitError{code: 1}
	}
	return nil
}

// assistantDelete deletes conversation id from the host.
func (a *app) assistantDelete(id string) error {
	repo, err := a.project()
	if err != nil {
		return err
	}
	o, e := a.planOn(repo)
	if err := serve.DeleteConversation(o, e, id); err != nil {
		return assistantRule(err)
	}
	if a.jsonOut {
		return a.printJSON(map[string]any{"deleted": id})
	}
	fmt.Fprintf(a.out, "deleted conversation %s\n", id)
	return nil
}
