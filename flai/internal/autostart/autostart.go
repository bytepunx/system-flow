// Package autostart installs, removes, and reports the per-user service that
// starts flai host when the machine starts: a systemd user unit on Linux and
// a LaunchAgent on macOS, refused elsewhere (ADR-0390).
package autostart

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/execx"
)

// Manager installs, removes, and reports the flai host service of one user.
type Manager struct {
	// Runner runs systemctl, loginctl, launchctl, and id.
	Runner execx.Runner
	// Home is the user's home folder, under which the service file lives.
	Home string
	// ConfigHome is $XDG_CONFIG_HOME; empty or relative means Home/.config.
	ConfigHome string
	// GOOS picks the service manager, linux systemd and darwin launchd; empty means runtime.GOOS.
	GOOS string
	// WSL says Linux runs under WSL, where a missing user manager is turned on in /etc/wsl.conf.
	WSL bool
}

// New is the Manager for the user running flai on this machine.
func New() (*Manager, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("finding the home folder to install the flai host service under: %w; set HOME and run it again", err)
	}
	// No kernel release to read means not WSL: only Linux has the file.
	release, err := os.ReadFile("/proc/sys/kernel/osrelease")
	return &Manager{
		Runner:     execx.System{},
		Home:       home,
		ConfigHome: os.Getenv("XDG_CONFIG_HOME"),
		WSL:        err == nil && isWSL(string(release)),
	}, nil
}

// Status is the state of the flai host service on this machine.
type Status struct {
	Platform  string `json:"platform"`
	Manager   string `json:"manager,omitempty"`
	Supported bool   `json:"supported"`
	// Refused says why the service cannot run here, and Remains the step that would let it.
	Refused string `json:"refused,omitempty"`
	Remains string `json:"remains,omitempty"`
	// File is the unit or plist the service is written to.
	File      string `json:"file,omitempty"`
	Installed bool   `json:"installed"`
	Enabled   bool   `json:"enabled"`
	Running   bool   `json:"running"`
	// Command is what the installed service runs, the program first.
	Command []string `json:"command,omitempty"`
	// Linger says, on Linux, whether the user manager starts at boot without a login.
	Linger *bool `json:"linger,omitempty"`
	// LingerRefused says why enable could not turn linger on, so the service starts at the first login.
	LingerRefused string `json:"linger_refused,omitempty"`
}

func (st *Status) refuse(r *Refusal) {
	st.Supported = false
	st.Refused = r.Reason
	st.Remains = r.Remains
}

// Refusal is the error for a machine where no service manager can run the service.
type Refusal struct {
	Reason  string
	Remains string
}

// Error names why the service is refused and the step that remains.
func (r *Refusal) Error() string {
	return fmt.Sprintf("flai host autostart is refused: %s; %s", r.Reason, r.Remains)
}

type backend interface {
	enable(command []string, path string) (Status, error)
	disable() (Status, error)
	status() (Status, error)
}

func (m *Manager) backend() backend {
	goos := m.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	switch goos {
	case "linux":
		return systemd{m: m}
	case "darwin":
		return launchd{m: m}
	}
	return unsupported{goos: goos}
}

// Enable writes the service that runs exe host --config config with PATH set to path, and starts it.
func (m *Manager) Enable(exe, config, path string) (Status, error) {
	for _, v := range []struct{ name, value string }{{"flai", exe}, {"config file", config}} {
		if !filepath.IsAbs(v.value) {
			return Status{}, fmt.Errorf("flai host autostart enable needs the absolute path of the %s, not %q; give it one", v.name, v.value)
		}
	}
	for _, v := range []string{exe, config, path} {
		if strings.ContainsAny(v, "\r\n") {
			return Status{}, fmt.Errorf("flai host autostart enable cannot write %q into a service file, as it holds a line break; move it to a path without one", v)
		}
	}
	return m.backend().enable([]string{exe, "host", "--config", config}, path)
}

// Disable stops the service and removes it; with none installed it does nothing.
func (m *Manager) Disable() (Status, error) {
	return m.backend().disable()
}

// Status reports whether the service is installed, enabled, and running, and what it runs.
func (m *Manager) Status() (Status, error) {
	return m.backend().status()
}

// writeFile writes a service file, creating its folder.
func writeFile(file, content string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return fmt.Errorf("creating the folder of the flai host service %s: %w; check that you can write there", file, err)
	}
	if err := atomicfile.WriteFile(file, []byte(content), 0o644); err != nil {
		return fmt.Errorf("writing the flai host service %s: %w; check that you can write there", file, err)
	}
	return nil
}

// removeFile removes a service file, which may be gone already.
func removeFile(file string) error {
	if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("removing the flai host service %s: %w; remove it by hand", file, err)
	}
	return nil
}

// readService fills st.Installed and st.Command from st.File, which parse reads the command from.
func readService(st *Status, parse func([]byte) ([]string, error)) error {
	data, err := os.ReadFile(st.File)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading the flai host service %s: %w; check that you can read it", st.File, err)
	}
	st.Installed = true
	command, err := parse(data)
	if err != nil {
		return fmt.Errorf("reading the command of the flai host service %s: %w; run flai host autostart enable to write it again", st.File, err)
	}
	st.Command = command
	return nil
}

// oneLine is err's text on one line, for a reason in a status.
func oneLine(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}
