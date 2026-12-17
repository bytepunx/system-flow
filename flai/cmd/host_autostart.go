package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/autostart"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/host"
)

// flai host autostart installs, removes, and reports the per-user service
// that starts flai host when the machine starts (ADR-0390).

// newAutostart is the autostart Manager of a's commands: this user's on this
// machine; tests answer one of their own.
var newAutostart = func(*app) (*autostart.Manager, error) { return autostart.New() }

func newHostAutostartCmd(a *app) *cobra.Command {
	c := &cobra.Command{
		Use:   "autostart",
		Short: "Have the machine start flai host when it starts: a systemd user unit on Linux, a LaunchAgent on macOS",
		Long: `flai host autostart installs a per-user service that starts flai host when
the machine starts, so the host, flai serve, the MCP servers, and the
dashboard come back after a restart with no shell (ADR-0390).

On Linux it is the systemd user unit flai-host.service, under
$XDG_CONFIG_HOME/systemd/user (~/.config by default), enabled with linger so
the user manager starts it at boot without a login; a refused linger is
reported, and the unit then starts at the first login. With no systemd user
manager answering it is refused, naming the step that remains: on WSL that
is systemd=true under [boot] in /etc/wsl.conf and wsl --shutdown. On macOS it
is the LaunchAgent dev.system-flow.flai-host, which starts at login. Other
platforms are refused.

The service runs this flai, its absolute path, as flai host --config with
this config file, and with the PATH of the shell that ran enable: run enable
again after flai moves or PATH gains a tool's folder. A host the service
starts while another holds the address exits 0, so it is not restarted.`,
		Example: `  flai host autostart enable    # write the service and start it
  flai host autostart status
  flai host autostart disable   # stop it and remove it; a host started otherwise keeps running`,
		Args: cobra.NoArgs,
	}
	enable := &cobra.Command{
		Use:   "enable",
		Short: "Write the service that starts flai host when the machine starts, and start it",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			return a.autostartEnable()
		},
	}
	disable := &cobra.Command{
		Use:   "disable",
		Short: "Stop the flai host service and remove it, leaving a host started otherwise running",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			m, err := newAutostart(a)
			if err != nil {
				return err
			}
			st, err := m.Disable()
			return a.printAutostart(st, err, "flai host autostart is off; a flai host started otherwise keeps running")
		},
	}
	status := &cobra.Command{
		Use:   "status",
		Short: "Whether the flai host service is installed, enabled, and running, and what it runs",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			m, err := newAutostart(a)
			if err != nil {
				return err
			}
			st, err := m.Status()
			return a.printAutostart(st, err, "")
		},
	}
	c.AddCommand(enable, disable, status)
	return c
}

// autostartEnable writes the service that runs this flai's host with this
// config file and the caller's PATH, and starts it.
func (a *app) autostartEnable() error {
	exe, err := executablePath()
	if err != nil {
		return fmt.Errorf("finding this flai's path for the flai host service: %w; run flai host autostart enable from an installed flai", err)
	}
	cfg, err := filepath.Abs(config.ResolvePath(a.configPath))
	if err != nil {
		return fmt.Errorf("finding the absolute path of the config file for the flai host service: %w; give --config an absolute path", err)
	}
	m, err := newAutostart(a)
	if err != nil {
		return err
	}
	st, err := m.Enable(exe, cfg, os.Getenv("PATH"))
	return a.printAutostart(st, err, "flai host autostart is on: wrote "+st.File+" and started it")
}

// printAutostart prints st after a command, headed by done when it did
// something, and returns err: a refusal exits 1 with its reason and the step
// that remains, after st is printed.
func (a *app) printAutostart(st autostart.Status, err error, done string) error {
	var refused *autostart.Refusal
	if err != nil && !errors.As(err, &refused) {
		return err
	}
	if a.jsonOut {
		if perr := a.printJSON(st); perr != nil {
			return perr
		}
	} else {
		if done != "" && err == nil {
			fmt.Fprintln(a.out, done)
		}
		writeAutostart(a.out, "", st)
	}
	if refused != nil {
		return &exitError{code: 1, msg: refused.Error()}
	}
	return nil
}

// writeAutostart writes st as lines under prefix: a line headed autostart,
// and what the service runs and whether linger is on below it.
func writeAutostart(w io.Writer, prefix string, st autostart.Status) {
	switch {
	case !st.Supported:
		fmt.Fprintf(w, "%sautostart: refused: %s; %s\n", prefix, st.Refused, st.Remains)
		return
	case !st.Installed:
		fmt.Fprintf(w, "%sautostart: off: no %s service at %s (flai host autostart enable turns it on)\n", prefix, st.Manager, st.File)
		return
	}
	fmt.Fprintf(w, "%sautostart: %s, %s (%s, %s)\n", prefix, either(st.Enabled, "enabled", "not enabled"), either(st.Running, "running", "not running"), st.Manager, st.File)
	if len(st.Command) > 0 {
		fmt.Fprintf(w, "%s  runs: %s\n", prefix, strings.Join(st.Command, " "))
	}
	if st.Linger != nil {
		line := "on: the user manager, and the service, start at boot without a login"
		if !*st.Linger {
			line = "off: the service starts at your first login, not at boot"
		}
		fmt.Fprintf(w, "%s  linger: %s\n", prefix, line)
	}
	if st.LingerRefused != "" {
		fmt.Fprintf(w, "%s  linger refused: %s\n", prefix, st.LingerRefused)
	}
}

func either(ok bool, yes, no string) string {
	if ok {
		return yes
	}
	return no
}

// hostAutostart is the service's state in flai host status: Error says why
// it could not be read, which does not fail the status.
type hostAutostart struct {
	autostart.Status
	Error string `json:"error,omitempty"`
}

// readAutostart is the service's state for flai host status.
func (a *app) readAutostart() hostAutostart {
	m, err := newAutostart(a)
	if err != nil {
		return hostAutostart{Error: err.Error()}
	}
	st, err := m.Status()
	if err != nil {
		return hostAutostart{Status: st, Error: err.Error()}
	}
	return hostAutostart{Status: st}
}

// writeHostAutostart writes the service's state as flai host status's lines.
func writeHostAutostart(w io.Writer, st hostAutostart) {
	if st.Error != "" {
		fmt.Fprintf(w, "  autostart: not read: %s\n", st.Error)
		return
	}
	writeAutostart(w, "  ", st.Status)
}

// startedByServiceManager says whether the flai host service started this
// process, by the variable each manager sets for it: systemd INVOCATION_ID
// for a unit's process, launchd XPC_SERVICE_NAME to the agent's label.
func startedByServiceManager(getenv func(string) string) bool {
	return getenv("INVOCATION_ID") != "" || getenv("XPC_SERVICE_NAME") == autostart.LaunchdLabel
}

// secondHost is runHost's answer when host.Run found another host holding the
// address: nil when the service manager started this one, which counts exit 0
// as success and does not restart it (ADR-0390 §6), held otherwise.
func (a *app) secondHost(held *host.AlreadyRunningError, getenv func(string) string) error {
	if !startedByServiceManager(getenv) {
		return held
	}
	a.logger().Info("another flai host holds the address, so the service's host exits", "component", "host", "addr", held.Addr, "pid", held.Health.PID, "config", held.Health.Config)
	return nil
}
