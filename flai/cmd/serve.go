package cmd

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/dashboard"
	"github.com/bytepunx/system-flow/flai/internal/host"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// flai serve is the process on the host that dashboards are reached through
// (ADR-0029). flai dashboard registers projects with it and starts it; this
// command runs it, and says how it is.

func (a *app) serveDir() serve.Dir {
	path := config.ResolvePath(a.configPath)
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	return serve.DirFor(path)
}

// serveMCP is how flai serve has its projects' MCP servers kept: by the host
// that started it (S-0106), and by no host when it runs outside one, or when
// the host in its environment is not the one its config names (S-0183): a
// flai serve run with another --config, by an agent of the operator's, does
// not take over the operator's MCP servers.
func (a *app) serveMCP() serve.MCP {
	c, ok := host.FromEnv()
	if !ok {
		a.logger().Info("not under flai host: no mcp server is kept", "component", "serve")
		return nil
	}
	if dir := a.hostDir(); !dir.Holds(c) {
		a.logger().Warn("the flai host in the environment is not the one this config names: no mcp server is kept",
			"component", "serve", "host", c.URL, "config", config.ResolvePath(a.configPath), "host_dir", string(dir))
		return nil
	}
	return hostMCP{c: c}
}

// serveImageLists are what flai serve judges the dashboard's image against
// before each dial (S-0238): the verified digest lists flai dashboard caches
// beside flai serve's state, and the flaiover releases it fetches a missing
// one from. Keys that cannot be read leave every image not measured, with why.
func (a *app) serveImageLists() *serve.ImageLists {
	opt := a.dashboardReleases()
	opt.Token = a.githubToken()
	cache, err := a.dashboardCache(opt)
	if err != nil {
		return &serve.ImageLists{Err: err}
	}
	return &serve.ImageLists{Cache: cache, Fetch: serve.ResolverFetcher(dashboard.Resolver{Releases: opt, Cache: cache}, signedDashboardImage)}
}

// hostAllowsUnsigned is the host configuration's dashboard.allow_unsigned,
// read again at each dial so that a changed setting takes effect at the next
// (S-0239); a configuration that does not load allows nothing.
func (a *app) hostAllowsUnsigned() bool {
	cfg, _, err := a.loadConfig()
	return err == nil && cfg.Dashboard.AllowUnsigned
}

// serveNotify is the host configuration's reminder channel, read again at
// each look so that flai serve notify set takes effect at the next
// (ADR-0205); a configuration that does not load sets none.
func (a *app) serveNotify() config.Notify {
	cfg, _, err := a.loadConfig()
	if err != nil {
		return config.Notify{}
	}
	return cfg.Notify
}

// warnReleaseStamp logs once, at start, when a build that claims a release
// version carries no valid release stamp; a development build is never
// warned about (S-0235).
func warnReleaseStamp(log *slog.Logger, s buildinfo.Stamp) {
	if s.Development || s.State == buildinfo.StampSigned {
		return
	}
	attrs := []any{"component", "serve", "state", string(s.State)}
	if s.Reason != "" {
		attrs = append(attrs, "reason", s.Reason)
	}
	log.Warn("release stamp not valid", attrs...)
}

// warnHostWideChecks says once, at start, in the log and in the journal,
// that the host configuration's checks still hold the retired host-wide list
// or timeout, which reaches no project and refuses every checks run on this
// host until the operator moves or clears it, with the advice
// config.ChecksConfig.HostWideRefusal words (ADR-0341 §4); a host that holds
// neither is told nothing.
func (a *app) warnHostWideChecks(checks config.ChecksConfig) {
	refusal := checks.HostWideRefusal()
	if refusal == "" {
		return
	}
	names := make([]string, len(checks.Commands))
	for i, nc := range checks.Commands {
		names[i] = nc.Name
	}
	a.logger().Warn("host-wide checks list held", "component", "serve", "commands", names, "timeout_minutes", checks.TimeoutMinutes, "advice", refusal)
	e := hostapi.Entry{At: a.now().UTC().Format(time.RFC3339), Action: hostapi.ActionChecks, Method: "serve.start", By: "flai serve", Outcome: "refused", Detail: refusal}
	if err := a.journal(e); err != nil {
		a.logger().Warn("host-wide checks list not journalled", "component", "serve", "err", err.Error())
	}
}

func newServeCmd(a *app) *cobra.Command {
	var exitWith int
	c := &cobra.Command{
		Use:   "serve",
		Short: "Run flai on the host for the dashboards: it dials each registered project's dashboard and answers it",
		Long: `One flai serve per user serves every project registered with it. For each it
opens a WebSocket to that project's dashboard and keeps it open; the
dashboard asks, flai answers (ADR-0029). The dashboard never connects to the
host, and can ask only for the methods flai offers.

flai host runs it (S-0106): flai dashboard registers the project and starts
flai host when it is not running, and the host starts flai serve and starts
it again if it ends. flai serve tells the host which projects it serves, and
the host keeps each one's MCP server; flai serve starts no process of MCP
itself, and run by hand, outside a host, keeps none; nor does it under a
host that does not run from its config, and it says so. This command is for
watching it work in a terminal, and for start, stop, and status, which go
through the host. Its registry, state, and log live in a folder named serve
beside flai's config file.

Started in a folder that is not a project, ~/git say, it also serves every
system-flow project below the folder, for as long as it runs, and offers the
folder's other git repositories for import on the board, as flai dashboard
there does.`,
		Example: `  flai serve            # in the foreground, without a host; Ctrl-C stops it
  flai serve start      # start flai host, which runs it
  flai serve status
  flai serve stop       # the host stops it until flai serve start`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			// the host starts it with its own PID: a host that was killed
			// never stops its children, so each goes by itself (S-0106)
			if exitWith > 0 {
				ctx = exitWithProcess(ctx, exitWith)
			}
			mcp := a.serveMCP()
			// Started in a folder that is not a project (S-0102), it serves the
			// projects below it and offers the folder's other repositories for
			// import, as flai dashboard there does (ADR-0036).
			// The flai it runs for a dashboard reads and writes the configuration
			// this one does, --config included (S-0105): a setting changed from
			// the dashboard lands where flai serve reads it.
			// A configuration that does not load is the zero one, which holds
			// no host-wide checks list to warn of.
			cfg, path, cfgErr := a.loadConfig()
			if cfgErr == nil && path != "" {
				_ = os.Setenv(config.EnvVar, path)
			}
			folder := ""
			if repo, err := a.projectOrNone(); err == nil && repo == nil {
				folder, _ = a.workingDir()
			}
			servePprof(ctx, a.logger())
			warnReleaseStamp(a.logger(), buildinfo.OwnStamp())
			a.warnHostWideChecks(cfg.Checks)
			// the component dev servers stop when it does (S-0438)
			host, stopComponents := a.serveHost(ctx)
			defer stopComponents()
			return serve.Run(ctx, serve.Options{Folder: folder, Dir: a.serveDir(), Version: buildinfo.Version, Logger: a.logger(), Now: a.now, Host: host, Agent: a.agentConfig, MCP: mcp, Upgrade: hostUpgrade(mcp), Published: publishedReleases(a.runner), ReleaseRun: releaseRun(a.runner), ImportRoots: a.importRoots,
				Images: a.serveImageLists(), Docker: a.runner, AllowUnsigned: a.hostAllowsUnsigned, ForgeToken: a.serveForgeToken, Notify: a.serveNotify, Checks: a.checksConfig,
				ImageEnsure: a.imageEnsure})
		},
	}
	c.Flags().IntVar(&exitWith, "exit-with", 0, "stop when the process with this PID is gone")
	_ = c.Flags().MarkHidden("exit-with")
	c.AddCommand(
		&cobra.Command{
			Use:   "start",
			Short: "Start flai serve under flai host, starting the host if it is not running",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				st, started, err := a.ensureServeUnderHost(cmd.Context())
				if err != nil {
					return err
				}
				if a.jsonOut {
					return a.printJSON(map[string]any{"started": started, "pid": st.PID, "log": a.serveDir().Log()})
				}
				if started {
					fmt.Fprintf(a.out, "flai serve started by flai host (pid %d); log: %s\n", st.PID, a.serveDir().Log())
				} else {
					fmt.Fprintf(a.out, "flai serve is already running (pid %d, since %s)\n", st.PID, st.Started)
				}
				return nil
			},
		},
		&cobra.Command{
			Use:   "stop",
			Short: "Stop flai serve: the host stops it and keeps it stopped until flai serve start",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				st, alive := a.serveDir().ReadStatus(time.Now())
				if !alive {
					fmt.Fprintln(a.out, "flai serve is not running")
					return nil
				}
				if c, _, err := a.hostDir().Client(time.Now()); err == nil {
					if _, err := c.Act(cmd.Context(), host.Serve, "stop"); err != nil {
						return err
					}
				}
				// one the host did not start (flai serve in a terminal, or an older flai's)
				if _, alive := a.serveDir().ReadStatus(time.Now()); alive {
					if err := serve.Terminate(st.PID); err != nil {
						return err
					}
				}
				fmt.Fprintf(a.out, "flai serve stopped (pid %d)\n", st.PID)
				return nil
			},
		},
		newServeEnableCmd(a, true), newServeEnableCmd(a, false), newServeActionsCmd(a), newServeImportCmd(a), newServeProjectCmd(a), newServeJournalCmd(a), newServeAgentCmd(a), newServeOrchestrateCmd(a), newServeChecksCmd(a), newServeComponentsCmd(a), newServeForgeCmd(a), newServeNotifyCmd(a), newServeBudgetCmd(a), newServeMCPCmd(a), newServeSettingsCmd(a),
		&cobra.Command{
			Use:   "status",
			Short: "Whether flai serve runs, which projects it serves, and which dashboards have it connected",
			Args:  cobra.NoArgs,
			RunE: func(*cobra.Command, []string) error {
				return a.printServeStatus()
			},
		},
	)
	return c
}

// serveStatus is flai serve status as data; flai dashboard status shows
// the part about its own project.
type serveStatus struct {
	Running  bool          `json:"running"`
	Status   *serve.Status `json:"status,omitempty"`
	Projects []serve.Entry `json:"projects"`
	Dir      string        `json:"dir"`
	// MCP is each project's HTTP MCP server that is running, by root: the
	// one flai serve keeps (S-0096, ADR-0034), or one started by hand.
	MCP map[string]mcpState `json:"mcp,omitempty"`
	// Unserved are the projects below the folders named for import that are
	// not served, and why, worked out when flai serve does not run; when it
	// runs they are in its status (S-0120).
	Unserved []serve.Found `json:"unserved,omitempty"`
	// Unavailable are the registered projects that cannot be served, by
	// root, and why (S-0121).
	Unavailable map[string]string `json:"unavailable,omitempty"`
	// Budget is each provider the host holds out of budget, as agent.status
	// carries it (S-0534, ADR-0209 §5).
	Budget []hostapi.Budget `json:"budget,omitempty"`
}

func (a *app) readServeStatus() (serveStatus, error) {
	dir := a.serveDir()
	projects, err := dir.Projects()
	if err != nil {
		return serveStatus{}, err
	}
	if projects == nil {
		projects = []serve.Entry{}
	}
	out := serveStatus{Projects: projects, Dir: string(dir), Budget: a.hostBudget()}
	if st, alive := dir.ReadStatus(time.Now()); alive {
		out.Running, out.Status = true, &st
	}
	for _, p := range projects {
		if why := p.Unavailable(); why != "" {
			if out.Unavailable == nil {
				out.Unavailable = map[string]string{}
			}
			out.Unavailable[p.Root] = why
		}
		repo, err := workitem.Open(p.Root)
		if err != nil {
			continue
		}
		if st, alive := readMCPState(repo, time.Now()); alive {
			if out.MCP == nil {
				out.MCP = map[string]mcpState{}
			}
			out.MCP[p.Root] = st
		}
	}
	return out, nil
}

func (a *app) printServeStatus() error {
	st, err := a.readServeStatus()
	if err != nil {
		return err
	}
	if a.jsonOut {
		if !st.Running {
			_, st.Unserved = a.belowImportRoots(st)
		}
		return a.printJSON(st)
	}
	if !st.Running {
		fmt.Fprintln(a.out, "flai serve is not running (flai serve start, or flai host start, or flai dashboard in a project)")
	} else {
		fmt.Fprintf(a.out, "flai serve %s running since %s (pid %d)\n", st.Status.Version, st.Status.Started, st.Status.PID)
	}
	for _, b := range st.Budget {
		fmt.Fprintln(a.out, budgetLine(b, time.Now()))
	}
	sort.Slice(st.Projects, func(i, j int) bool { return st.Projects[i].Key < st.Projects[j].Key })
	for _, p := range st.Projects {
		line := "not connected"
		if why, ok := st.Unavailable[p.Root]; ok {
			line = "not served: " + why
		} else if st.Running {
			if c, ok := st.Status.Connections[p.Root]; ok && c.Connected {
				line = "connected since " + c.Since
			} else if why := refusal(c); why != "" {
				line = "not connected: " + why
			} else if ok && c.LastError != "" {
				line = "not connected: " + c.LastError
			}
		}
		fmt.Fprintf(a.out, "  %s  %s  %s\n    %s\n", p.Key, p.URL, line, p.Root)
		a.printUnsignedAllowed(st, p.Root)
		a.printImageVerdict(st, p.Root)
		if m, ok := st.MCP[p.Root]; ok {
			fmt.Fprintf(a.out, "    mcp: %s (pid %d); flai mcp status prints an agent's configuration\n", m.URL, m.PID)
		}
	}
	if len(st.Projects) == 0 {
		fmt.Fprintln(a.out, "  no projects registered; flai serve project add, or flai dashboard, in a project registers it")
	}
	if st.Running && st.Status.Folder != "" {
		fmt.Fprintf(a.out, "started in %s: serves the projects below it, and offers its other repositories for import\n", st.Status.Folder)
		for _, p := range st.Status.FolderProjects {
			line := "not connected"
			if c, ok := st.Status.Connections[p.Root]; ok && c.Connected {
				line = "connected since " + c.Since
			} else if why := refusal(c); why != "" {
				line = "not connected: " + why
			}
			fmt.Fprintf(a.out, "  %s  %s  %s\n    %s\n", p.Key, p.URL, line, p.Root)
			a.printUnsignedAllowed(st, p.Root)
			a.printImageVerdict(st, p.Root)
		}
	}
	a.printBelowImportRoots(st)
	if st.Running && len(st.Status.Offered) > 0 {
		fmt.Fprintln(a.out, "offered for import (flai serve import):")
		for _, c := range st.Status.Offered {
			fmt.Fprintf(a.out, "  %s  %s\n", c.Name, c.Root)
		}
	}
	return nil
}

// unsignedImagePhrase opens the reason flai serve's image gate refuses a dial
// with, and the image line of an unlisted verdict (S-0238).
const unsignedImagePhrase = "the dashboard runs an unsigned image"

// printUnsignedAllowed prints, under root's project in flai serve status,
// which sides of its open connection have no release stamp, as an allowance
// admitted them; nothing for a signed pair or no connection.
func (a *app) printUnsignedAllowed(st serveStatus, root string) {
	if !st.Running {
		return
	}
	if line := unsignedAllowedLine(allowedUnsigned(st.Status.Connections[root])); line != "" {
		fmt.Fprintf(a.out, "    %s\n", line)
	}
}

// allowedUnsigned are the sides of an open connection that have no release
// stamp (S-0239): flai whenever it has none, as the dashboard's allowance let
// it through, and the dashboard when dashboard.allow_unsigned admitted it;
// none for a signed pair, or a connection not open.
func allowedUnsigned(c channel.State) []string {
	if !c.Connected {
		return nil
	}
	return c.Unsigned
}

// unsignedAllowedLine says the sides allowed unsigned in the words of the
// dashboard's project switcher: "unsigned allowed: flai", "unsigned allowed:
// dashboard", or "unsigned allowed: flai and dashboard"; "" for none.
func unsignedAllowedLine(sides []string) string {
	if len(sides) == 0 {
		return ""
	}
	return "unsigned allowed: " + strings.Join(sides, " and ")
}

// printImageVerdict prints root's image verdict under its project in flai
// serve status; nothing when flai serve has none for it.
func (a *app) printImageVerdict(st serveStatus, root string) {
	if !st.Running {
		return
	}
	if v, ok := st.Status.Images[root]; ok {
		if line := imageVerdictLine(v); line != "" {
			fmt.Fprintf(a.out, "    %s\n", line)
		}
	}
}

// imageVerdictLine says in one line what flai serve concluded about the
// image the dashboard container runs (S-0238): signed, unsigned and not
// dialled, unsigned and dialled as allowed (S-0239), or not measured; "" for
// a kind this flai does not know.
func imageVerdictLine(v serve.ImageVerdict) string {
	switch v.Kind {
	case serve.ImageListed:
		return fmt.Sprintf("image: signed, flaiover %s, %s", v.Release, v.Digest)
	case serve.ImageUnlisted:
		if v.Allowed {
			return fmt.Sprintf("image: %s; dialled, as unsigned is allowed", unsignedImageOf(v))
		}
		return fmt.Sprintf("image: %s; flai does not dial it", unsignedImageOf(v))
	case serve.ImageNotMeasured:
		return fmt.Sprintf("image: not measured: %s; the release stamp alone is checked", v.Reason)
	}
	return ""
}

// unsignedImageOf names v, an unlisted image, and its RepoDigests:
// "the dashboard runs an unsigned image <image> (<digests>)".
func unsignedImageOf(v serve.ImageVerdict) string {
	digests := "no RepoDigests"
	if len(v.RepoDigests) > 0 {
		digests = strings.Join(v.RepoDigests, ", ")
	}
	return fmt.Sprintf("%s %s (%s)", unsignedImagePhrase, v.Image, digests)
}

// refusal says which side refused the other as unsigned at a connection's
// last attempt, with the reason and the dashboard's version where known
// (S-0237); "" when the last attempt was not refused. A refusal of the
// dashboard's image before the dial is said in the gate's own words (S-0238).
func refusal(c channel.State) string {
	line := "the dashboard refused this flai: unsigned"
	switch c.RefusedBy {
	case "":
		return ""
	case channel.RefusedByFlai:
		if strings.HasPrefix(c.RefusedReason, unsignedImagePhrase) {
			return "flai refused the dashboard: " + c.RefusedReason
		}
		line = "flai refused the dashboard: unsigned"
	}
	var detail []string
	// "unsigned" is the reason of a close that said no more
	if c.RefusedReason != "" && c.RefusedReason != "unsigned" {
		detail = append(detail, c.RefusedReason)
	}
	if c.PeerVersion != "" {
		detail = append(detail, "dashboard "+c.PeerVersion)
	}
	if len(detail) > 0 {
		line += " (" + strings.Join(detail, ", ") + ")"
	}
	return line
}

// ensureServeUnderHost has flai host run flai serve: it starts the host
// when none runs, or asks the running one to start serve, and waits for
// serve's first state. A serve already running, the host's or not, is used.
func (a *app) ensureServeUnderHost(ctx context.Context) (serve.Status, bool, error) {
	dir := a.serveDir()
	if st, alive := dir.ReadStatus(time.Now()); alive {
		return st, false, nil
	}
	if _, started, err := a.ensureHost(); err != nil {
		return serve.Status{}, false, err
	} else if !started {
		c, _, err := a.hostDir().Client(time.Now())
		if err != nil {
			return serve.Status{}, false, err
		}
		if _, err := c.Act(ctx, host.Serve, "start"); err != nil {
			return serve.Status{}, false, err
		}
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if st, alive := dir.ReadStatus(time.Now()); alive {
			return st, true, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return serve.Status{}, false, fmt.Errorf("flai host runs but flai serve did not come up; see flai host status and %s", dir.Log())
}

// serveForgeToken is how flai serve reads the forge's token: from the
// variable the configuration names at each look, so that a variable renamed
// with flai serve forge is read from the next look on.
func (a *app) serveForgeToken(name string) serve.ForgeToken {
	cfg, _, err := a.loadConfig()
	if err != nil {
		return serve.ForgeToken{Read: func() (string, error) {
			return "", fmt.Errorf("could not read flai's configuration for the variable that holds the %s token: %w", name, err)
		}}
	}
	return serve.ForgeToken{Env: cfg.ForgeTokenEnv(name), Read: cfg.ForgeTokenFunc(name, os.Getenv)}
}
