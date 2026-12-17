package autostart

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// systemdUnit is the name of the flai host user unit.
const systemdUnit = "flai-host.service"

// systemd runs the service as a systemd user unit, with linger so it starts at boot.
type systemd struct{ m *Manager }

func (s systemd) unitPath() string {
	base := s.m.ConfigHome
	if !filepath.IsAbs(base) {
		base = filepath.Join(s.m.Home, ".config")
	}
	return filepath.Join(base, "systemd", "user", systemdUnit)
}

func (s systemd) systemctl(args ...string) (string, error) {
	return s.m.Runner.Run("", "systemctl", append([]string{"--user"}, args...)...)
}

// refusal says why no systemd user manager can run the unit, or is nil when one answers.
func (s systemd) refusal() *Refusal {
	_, err := s.systemctl("show-environment")
	if err == nil {
		return nil
	}
	r := &Refusal{Reason: "no systemd user manager answers (" + oneLine(err) + ")"}
	if s.m.WSL {
		r.Remains = "add systemd=true under [boot] in /etc/wsl.conf, run wsl --shutdown from Windows, and run flai host autostart enable again"
	} else {
		r.Remains = "log in to a session that starts a systemd user manager and run flai host autostart enable again, or start flai dashboard from the platform's own scheduler"
	}
	return r
}

// describe is the unit's file, whether it is installed, and what it runs.
func (s systemd) describe() (Status, error) {
	st := Status{Platform: "linux", Manager: "systemd", Supported: true, File: s.unitPath()}
	return st, readService(&st, unitCommand)
}

func (s systemd) enable(command []string, path string) (Status, error) {
	if r := s.refusal(); r != nil {
		st, err := s.describe()
		if err != nil {
			return st, err
		}
		st.refuse(r)
		return st, r
	}
	file := s.unitPath()
	if err := writeFile(file, unit(command, path)); err != nil {
		return Status{}, err
	}
	if _, err := s.systemctl("daemon-reload"); err != nil {
		return Status{}, fmt.Errorf("flai host autostart wrote %s, but systemctl --user daemon-reload failed: %w; run it by hand to see why, then enable again", file, err)
	}
	if _, err := s.systemctl("enable", "--now", systemdUnit); err != nil {
		return Status{}, fmt.Errorf("flai host autostart wrote %s, but systemctl --user enable --now %s failed: %w; see systemctl --user status %s, then enable again", file, systemdUnit, err, systemdUnit)
	}
	refused := s.enableLinger()
	st, err := s.status()
	st.LingerRefused = refused
	return st, err
}

// enableLinger turns linger on for the user, so the user manager starts at
// boot without a login, and says why when it cannot: that is no failure, as
// the unit then starts at the first login.
func (s systemd) enableLinger() string {
	user, err := s.user()
	if err == nil {
		_, err = s.m.Runner.Run("", "loginctl", "enable-linger", user)
	}
	if err != nil {
		return oneLine(err) + "; flai host starts at your first login, not at boot, until an administrator runs loginctl enable-linger for you"
	}
	return ""
}

func (s systemd) user() (string, error) {
	out, err := s.m.Runner.Run("", "id", "-un")
	if err != nil {
		return "", fmt.Errorf("finding your user name with id -un: %w", err)
	}
	user := strings.TrimSpace(out)
	if user == "" {
		return "", errors.New("id -un answered no user name")
	}
	return user, nil
}

func (s systemd) disable() (Status, error) {
	file := s.unitPath()
	if _, err := os.Stat(file); errors.Is(err, fs.ErrNotExist) {
		return s.status()
	}
	if r := s.refusal(); r != nil {
		st, err := s.describe()
		if err != nil {
			return st, err
		}
		st.refuse(r)
		return st, r
	}
	if _, err := s.systemctl("disable", "--now", systemdUnit); err != nil {
		return Status{}, fmt.Errorf("flai host autostart could not stop and disable %s with systemctl --user disable --now: %w; see systemctl --user status %s, then disable again", systemdUnit, err, systemdUnit)
	}
	if err := removeFile(file); err != nil {
		return Status{}, err
	}
	if _, err := s.systemctl("daemon-reload"); err != nil {
		return Status{}, fmt.Errorf("flai host autostart removed %s, but systemctl --user daemon-reload failed: %w; run it by hand", file, err)
	}
	return s.status()
}

func (s systemd) status() (Status, error) {
	st, err := s.describe()
	if err != nil {
		return st, err
	}
	if r := s.refusal(); r != nil {
		st.refuse(r)
		return st, nil
	}
	// is-enabled and is-active exit non-zero for every state but the one
	// asked about, and print the state either way.
	out, _ := s.systemctl("is-enabled", systemdUnit)
	st.Enabled = strings.TrimSpace(out) == "enabled"
	out, _ = s.systemctl("is-active", systemdUnit)
	st.Running = strings.TrimSpace(out) == "active"
	linger := s.lingerOn()
	st.Linger = &linger
	return st, nil
}

// lingerOn says whether logind starts the user's manager at boot; a user
// logind does not know, or one id cannot name, has it off.
func (s systemd) lingerOn() bool {
	user, err := s.user()
	if err != nil {
		return false
	}
	out, err := s.m.Runner.Run("", "loginctl", "show-user", user, "--property=Linger")
	return err == nil && strings.TrimPrefix(strings.TrimSpace(out), "Linger=") == "yes"
}

// unit is the systemd user unit that runs command with PATH set to path.
func unit(command []string, path string) string {
	words := make([]string, len(command))
	for i, w := range command {
		words[i] = execWord(w)
	}
	return "# Written by flai host autostart enable (ADR-0390); flai host autostart disable removes it.\n" +
		"[Unit]\n" +
		"Description=flai host: keeps flai serve, the MCP servers, and the dashboard running\n" +
		"\n" +
		"[Service]\n" +
		"ExecStart=" + strings.Join(words, " ") + "\n" +
		"Environment=" + unitQuote("PATH="+strings.ReplaceAll(path, "%", "%%")) + "\n" +
		"Restart=on-failure\n" +
		"RestartSec=5\n" +
		"\n" +
		"[Install]\n" +
		"WantedBy=default.target\n"
}

// execWord is s as one word of ExecStart: specifiers and variables escaped,
// and quoted when it holds a space, a quote, or a backslash.
func execWord(s string) string {
	s = strings.NewReplacer("%", "%%", "$", "$$").Replace(s)
	if s != "" && !strings.ContainsAny(s, " \t\"'\\") {
		return s
	}
	return unitQuote(s)
}

func unitQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// unitCommand reads the command of a unit's ExecStart, as execWord writes it.
func unitCommand(data []byte) ([]string, error) {
	for _, line := range strings.Split(string(data), "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "ExecStart=")
		if !ok {
			continue
		}
		words := splitUnitWords(rest)
		unescape := strings.NewReplacer("%%", "%", "$$", "$")
		for i, w := range words {
			words[i] = unescape.Replace(w)
		}
		return words, nil
	}
	return nil, errors.New("it has no ExecStart line")
}

// splitUnitWords splits a unit's command line into words at unquoted blanks,
// taking double quotes and backslash escapes away.
func splitUnitWords(line string) []string {
	var words []string
	var word strings.Builder
	inWord, quoted, escaped := false, false, false
	for _, r := range line {
		switch {
		case escaped:
			word.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped, inWord = true, true
		case r == '"':
			quoted, inWord = !quoted, true
		case !quoted && (r == ' ' || r == '\t'):
			if inWord {
				words = append(words, word.String())
				word.Reset()
				inWord = false
			}
		default:
			word.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		words = append(words, word.String())
	}
	return words
}

// isWSL says whether a kernel release, /proc/sys/kernel/osrelease, is WSL's.
func isWSL(release string) bool {
	return strings.Contains(strings.ToLower(release), "microsoft")
}
