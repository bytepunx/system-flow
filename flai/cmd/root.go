// Package cmd wires the flai command tree.
package cmd

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/host"
	"github.com/bytepunx/system-flow/flai/internal/logx"
	"github.com/bytepunx/system-flow/flai/internal/prompt"
	"github.com/bytepunx/system-flow/flai/internal/selfupgrade"
	"github.com/bytepunx/system-flow/flai/internal/serve"
)

// app carries state shared by all commands.
type app struct {
	configPath string // --config
	jsonOut    bool   // --json
	yes        bool   // --yes
	verbose    bool   // --verbose
	out        io.Writer
	errOut     io.Writer
	runner     execx.Runner
	log        *slog.Logger // structured events on errOut, see design/conventions/logging.md
	process    bool         // the app of the flai process, whose logger is slog's default too; see initLogger

	stdinIsTerminal *bool                             // tests override terminal detection
	prompter        *prompt.Prompter                  // tests answer prompts; the terminal otherwise
	hostStarter     func() (host.Status, bool, error) // tests do not start a process
	cwd             string                            // tests override the working directory
	clock           func() time.Time                  // tests override the clock
	healthProbe     func(url string) bool             // tests fake the dashboard upgrade's health check
	portProbe       func(publish string) bool         // tests fake whether a recorded publish's host port answers; publishAnswers when nil
	procRoot        string                            // tests give a fake process table; /proc when ""
	sleep           func(d time.Duration)             // tests skip a real poll delay (dashboard upgrade, checks cancel)
	releases        func() selfupgrade.Options        // tests point the dashboard's releases at a stand-in; see dashboardReleases
	// acceptForge makes the forge's adapter for a merge flai accept makes in
	// its own process, newForge when nil; tests put a fake forge here.
	acceptForge serve.NewForge
	// acceptWait is how long flai accept waits for flai serve to take and
	// answer a merge it hands over; zero fields are RequestMerge's defaults,
	// and tests shorten them.
	acceptWait serve.MergeWait
	// mergerCan says whether the merger can run for the project whose main
	// checkout is root, and why not (ADR-0400), serve.MergerCanRun over
	// flai serve's options on this host when nil; tests answer it here.
	mergerCan func(root string) (bool, string)
	// agentCan answers nil when flai serve can start story's agent in the
	// project whose main checkout is root, else why not (ADR-0401 §5),
	// serve.StoryAgentCanRun over flai serve's options on this host when nil;
	// tests answer it here.
	agentCan func(root, story string) error
}

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	return newProcessApp(os.Stdout, os.Stderr).execute(os.Args[1:])
}

// newProcessApp is the app of the flai process, the one app whose logger
// becomes slog's default.
func newProcessApp(out, errOut io.Writer) *app {
	return &app{out: out, errOut: errOut, process: true}
}

// run runs the CLI as Execute does, but leaves slog's default logger alone.
func run(args []string, out, errOut io.Writer) int {
	return (&app{out: out, errOut: errOut}).execute(args)
}

// execute runs args on the app's command tree and returns the exit code.
func (a *app) execute(args []string) int {
	root := newRootCmdWith(a)
	root.SetArgs(args)
	return a.exitCode(root.Execute())
}

// exitCode is the process's exit code for the command's error, whose fatal
// event it logs unless the error is an exit code with no words.
func (a *app) exitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *exitError
	if errors.As(err, &ee) {
		if ee.msg != "" {
			a.fail(err)
		}
		return ee.code
	}
	a.fail(err)
	return 1
}

// fail logs the final error once, at the boundary, as a fatal event, with the
// actions the error names for the operator, if any, as its actions field
// (ADR-0402 § 2).
func (a *app) fail(err error) {
	if a.log == nil {
		a.initLogger()
	}
	args := []any{"component", "cmd", "err", err.Error()}
	if acts := errorActions(err); len(acts) > 0 {
		args = append(args, "actions", acts)
	}
	if step := actions.ShellStepOf(err); step.Reason != "" {
		args = append(args, "reason", step.Reason, "guide", step.Guide)
	}
	logx.Fatal(a.log, "command failed", args...)
}

// initLogger builds the logger from --verbose, LOG_LEVEL, LOG_FORMAT, and
// whether stderr is a terminal.
func (a *app) initLogger() {
	opt := logx.FromEnv()
	opt.Verbose = a.verbose
	if f, ok := a.errOut.(*os.File); ok {
		opt.IsTerminal = term.IsTerminal(int(f.Fd()))
	}
	a.log = logx.New(a.errOut, opt)
	// Packages with no logger of their own warn through the default, such as
	// a listing that reads past fields this flai does not know (S-0181). Only
	// the process's app sets it: the default is one for the whole process, so
	// a test's app that set it would have the commands of the tests beside it
	// write to its stderr buffer while it reads the buffer (I-0634).
	if a.process {
		slog.SetDefault(a.log)
	}
}

func newRootCmd(out, errOut io.Writer) *cobra.Command {
	return newRootCmdWith(&app{out: out, errOut: errOut})
}

func newRootCmdWith(a *app) *cobra.Command {
	if a.runner == nil {
		a.runner = execx.System{}
	}
	if a.healthProbe == nil {
		a.healthProbe = httpHealthProbe
	}
	if a.sleep == nil {
		a.sleep = time.Sleep
	}
	out, errOut := a.out, a.errOut
	root := &cobra.Command{
		Use:   "flai",
		Short: "Manage monorepos that follow the system-flow standard",
		Long: `flai creates and imports projects that follow the system-flow standard,
manages work items and agent narratives, validates the repository, prints
flow metrics, and runs the flaiover dashboard.

Configuration is read from ~/.flai/config.json (override with --config or
FLAI_CONFIG). Every command that prints data accepts --json.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			a.initLogger()
		},
	}
	root.SetOut(out)
	root.SetErr(errOut)
	pf := root.PersistentFlags()
	// Defining the flag sets its variable to the flag's default; a config
	// path the app was made with, as a test's own file, stays until --config
	// names another.
	configPath := a.configPath
	pf.StringVar(&a.configPath, "config", "", "path to config file (default ~/.flai/config.json, or $FLAI_CONFIG)")
	a.configPath = configPath
	pf.BoolVar(&a.jsonOut, "json", false, "print structured JSON output")
	pf.BoolVarP(&a.yes, "yes", "y", false, "answer yes to confirmations")
	pf.BoolVarP(&a.verbose, "verbose", "v", false, "debug-level log events on stderr (LOG_LEVEL, LOG_FORMAT also apply)")

	root.AddCommand(
		newVersionCmd(a), newSelfUpgradeCmd(a), newConfigCmd(a), newNewCmd(a), newImportCmd(a), newUpgradeCmd(a), newTemplateCmd(a),
		newItemCmd(a, "epic"), newItemCmd(a, "story"), newItemCmd(a, "task"), newShowCmd(a),
		newMoveCmd(a), newBlockCmd(a), newUnblockCmd(a), newTouchesCmd(a), newEditCmd(a), newCriteriaCmd(a), newBoardCmd(a), newOrderCmd(a), newPushCmd(a),
		newStreamCmd(a), newArchiveCmd(a), newMigrateCmd(a), newCheckCmd(a), newStatsCmd(a), newPrimeCmd(a), newIssueCmd(a), newThreadCmd(a), newMCPCmd(a), newReleaseCmd(a), newAcceptCmd(a), newDashboardCmd(a), newDocCmd(a), newChecksCmd(a),
	)
	// Registered apart from the list above so that stories adding commands at
	// the same time do not meet on one line.
	root.AddCommand(newAdrCmd(a))
	root.AddCommand(newAgentCmd(a))
	root.AddCommand(newImageCmd(a))
	root.AddCommand(newServeCmd(a))
	root.AddCommand(newHostCmd(a))
	root.AddCommand(newHostAPICmd(a))
	root.AddCommand(newGuardCmd(a))
	root.AddCommand(newReferenceCmd(a))
	root.AddCommand(newLicenseCmd(a))
	root.AddCommand(newPlanCmd(a))
	root.AddCommand(newAnalyzeCmd(a))
	root.AddCommand(newCurateCmd(a))
	root.AddCommand(newForecastCmd(a))
	root.AddCommand(newCodCmd(a))
	root.AddCommand(newPromoteCmd(a))
	root.AddCommand(newSharedCmd(a))
	root.AddCommand(newManifestCmd(a))
	root.AddCommand(newTestCmd(a))
	root.AddCommand(newVerifyCmd(a))
	root.AddCommand(newMessageCmd(a))
	root.AddCommand(newDesignCmd(a))
	root.AddCommand(newComponentsCmd(a))
	root.AddCommand(newSubprojectCmd(a))
	root.AddCommand(newFileCmd(a))
	root.AddCommand(newForgeCmd(a))
	root.AddCommand(newQueueCmd(a))
	root.AddCommand(newDigestCmd(a))
	root.AddCommand(newRoleCmd(a))
	root.AddCommand(newFormulaCmd(a))
	root.AddCommand(newActivityCmd(a))
	root.AddCommand(newKlusterCmd(a))
	root.AddCommand(newAssistantCmd(a))
	root.AddCommand(newPreferenceCmd(a))
	root.AddCommand(newLedgerCmd(a))
	return root
}

// loadConfig resolves the config path and loads (or creates) the file.
func (a *app) loadConfig() (config.Config, string, error) {
	path := config.ResolvePath(a.configPath)
	cfg, created, err := config.Load(path)
	if err != nil {
		return config.Config{}, path, err
	}
	if created {
		a.logger().Info("config created with defaults", "component", "config", "path", path)
	} else {
		a.logger().Debug("config loaded", "component", "config", "path", path)
	}
	return cfg, path, nil
}

// printJSON writes v as indented JSON to stdout.
func (a *app) printJSON(v any) error {
	enc := json.NewEncoder(a.out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// relPath shows a path relative to root when possible.
func relPath(root, p string) string {
	if rel, err := filepath.Rel(root, p); err == nil {
		return rel
	}
	return p
}

// logger returns the structured logger, building it if a command ran
// without the root's PersistentPreRun (tests calling helpers directly).
func (a *app) logger() *slog.Logger {
	if a.log == nil {
		a.initLogger()
	}
	return a.log
}
