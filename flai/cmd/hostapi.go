package cmd

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/perf"
)

// flai hostapi calls one method of the table flai serve offers dashboards
// (ADR-0029), for the project in the working directory, without a
// connection: what a dashboard would be answered, on a terminal. It is how
// the table is looked at and debugged, and how flaiover's tests read a
// fixture through the same code the dashboard will be served by.
func newHostAPICmd(a *app) *cobra.Command {
	var timing bool
	c := &cobra.Command{
		Use:   "hostapi [method] [params-json]",
		Short: "Answer one method of the dashboard's API for this project, as flai serve would",
		Long: `Without arguments, list the methods flai serve offers a dashboard. With a
method, and optionally its params as a JSON object, print the result as
JSON. An error is printed as {"error": {"code", "message", "data"}} with
exit 2, data left out when it has none.

threads.list serves each action a thread entry of flai's own carries, the
steps it offers the operator, with host_action, the host action its method
needs, and enabled, whether that is on for the project (ADR-0402). A
thread that asks the operator to waive acceptance criteria carries
waiver_ask, what became of each, and while the thread is not resolved and
one is neither ticked nor waived, the action that waives those (ADR-0408).
A thread that asks the delegate to agree to the acceptance of a story
carries acceptance_ask, what became of it, in state (ADR-0433).
Every write keeps a run record by its request_id, which run.status answers: its
method, state (running or ended), started, ended, outcome (done, failed,
refused, or disabled), and detail; flai serve also sends a run notification
as each run begins and ends.

A refusal's data carries the steps it names as actions, each served as
threads.list serves an entry's, with host_action and enabled: those the
flai command it ran emitted, in its fatal event or its refused object,
and the host API's own. A refusal for a host action that is off keeps
action and enable, the command in a shell, for older dashboards, and adds
Turn on <action> (settings.action); for settings, auto-approve,
auto-upgrade, and auto-publish it carries no action, but reason, the
operators guide's words, and guide, its section. When test.run,
verify.run, or verify.status reads no result in the command's output, its
refusal holds the command's standard error, its last 4000 bytes.

With --timing, the request is timed as flai serve times it (S-0152), with
no connection at all, and its "request answered" event, with the phases
the time went to, is logged on stderr at info whatever it took.`,
		Example: `  flai hostapi
  flai hostapi board.get '{"all":true}'
  flai hostapi item.get '{"id":"S-0042"}'
  flai hostapi --timing inbox.designer 2>&1 >/dev/null`,
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			methods := hostapi.MethodsFor(buildinfo.Version, a.now, a.host())
			if len(args) == 0 {
				names := make([]string, 0, len(methods))
				for name := range methods {
					names = append(names, name)
				}
				sort.Strings(names)
				if a.jsonOut {
					return a.printJSON(names)
				}
				fmt.Fprintln(a.out, strings.Join(names, "\n"))
				return nil
			}
			repo, err := a.project()
			if err != nil {
				return err
			}
			method, ok := methods[args[0]]
			if !ok {
				return fmt.Errorf("flai offers no method %s; flai hostapi lists them", args[0])
			}
			params := json.RawMessage(`{}`)
			if len(args) == 2 {
				if !json.Valid([]byte(args[1])) {
					return fmt.Errorf("params must be a JSON object")
				}
				params = json.RawMessage(args[1])
			}
			p := channel.Project{Key: repo.Manifest.Key, Name: repo.Manifest.Name, Root: repo.MainRoot}
			ctx, rec := cmd.Context(), (*perf.Recorder)(nil)
			if timing {
				ctx, rec = perf.Start(ctx)
			}
			res, rerr := method(ctx, p, params)
			answer, err := json.Marshal(map[string]any{"error": rerr})
			if rerr == nil {
				done := perf.Track(ctx, "encode")
				answer, err = json.Marshal(res)
				done()
			}
			if err != nil {
				return err
			}
			if rec != nil {
				answered := perf.Answered{Transport: "none", Method: args[0], Project: p.Key, Bytes: len(answer)}
				if rerr != nil {
					answered.Err = rerr.Message
				}
				rec.Log(a.logger(), answered, 0)
			}
			fmt.Fprintln(a.out, string(answer))
			if rerr != nil {
				return &exitError{code: 2}
			}
			return nil
		},
	}
	c.Flags().BoolVar(&timing, "timing", false, "log the request's duration and phases on stderr, as flai serve times it")
	return c
}
