package autostart

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// LaunchdLabel is the label of the flai host LaunchAgent, which launchd also
// gives the host it starts as XPC_SERVICE_NAME.
const LaunchdLabel = "dev.system-flow.flai-host"

// launchd runs the service as a LaunchAgent of the user's GUI session, so it starts at login.
type launchd struct{ m *Manager }

func (l launchd) plistPath() string {
	return filepath.Join(l.m.Home, "Library", "LaunchAgents", LaunchdLabel+".plist")
}

func (l launchd) launchctl(args ...string) (string, error) {
	return l.m.Runner.Run("", "launchctl", args...)
}

// domain is the user's GUI launchd domain, gui/<uid>.
func (l launchd) domain() (string, error) {
	out, err := l.m.Runner.Run("", "id", "-u")
	if err != nil {
		return "", fmt.Errorf("finding your user ID for launchctl with id -u: %w; run flai host autostart as yourself", err)
	}
	uid := strings.TrimSpace(out)
	if uid == "" {
		return "", errors.New("finding your user ID for launchctl: id -u answered nothing; run flai host autostart as yourself")
	}
	return "gui/" + uid, nil
}

func (l launchd) enable(command []string, path string) (Status, error) {
	domain, err := l.domain()
	if err != nil {
		return Status{}, err
	}
	file := l.plistPath()
	if err := writeFile(file, plist(command, path)); err != nil {
		return Status{}, err
	}
	// bootout fails when the agent is not loaded, which is the usual case;
	// running it first has a second enable load the plist it just wrote.
	_, _ = l.launchctl("bootout", domain+"/"+LaunchdLabel)
	if _, err := l.launchctl("bootstrap", domain, file); err != nil {
		return Status{}, fmt.Errorf("flai host autostart wrote %s, but launchctl bootstrap %s failed: %w; run it by hand to see why, then enable again", file, domain, err)
	}
	return l.read(domain)
}

func (l launchd) disable() (Status, error) {
	domain, err := l.domain()
	if err != nil {
		return Status{}, err
	}
	target := domain + "/" + LaunchdLabel
	if _, err := l.launchctl("print", target); err == nil {
		if _, err := l.launchctl("bootout", target); err != nil {
			return Status{}, fmt.Errorf("flai host autostart could not stop %s with launchctl bootout: %w; run it by hand to see why, then disable again", target, err)
		}
	}
	if err := removeFile(l.plistPath()); err != nil {
		return Status{}, err
	}
	return l.read(domain)
}

func (l launchd) status() (Status, error) {
	domain, err := l.domain()
	if err != nil {
		return Status{}, err
	}
	return l.read(domain)
}

// read is the agent's state: enabled while launchd has it loaded in domain,
// running while its process runs.
func (l launchd) read(domain string) (Status, error) {
	st := Status{Platform: "darwin", Manager: "launchd", Supported: true, File: l.plistPath()}
	if err := readService(&st, plistArguments); err != nil {
		return st, err
	}
	out, err := l.launchctl("print", domain+"/"+LaunchdLabel)
	st.Enabled = err == nil
	st.Running = err == nil && strings.Contains(out, "state = running")
	return st, nil
}

// plist is the LaunchAgent that runs command with PATH set to path, at login
// and again after a crash.
func plist(command []string, path string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<!-- Written by flai host autostart enable (ADR-0390); flai host autostart disable removes it. -->
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + LaunchdLabel + `</string>
	<key>ProgramArguments</key>
	<array>
`)
	for _, w := range command {
		b.WriteString("\t\t<string>" + xmlText(w) + "</string>\n")
	}
	b.WriteString(`	</array>
	<key>EnvironmentVariables</key>
	<dict>
		<key>PATH</key>
		<string>` + xmlText(path) + `</string>
	</dict>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<dict>
		<key>SuccessfulExit</key>
		<false/>
	</dict>
</dict>
</plist>
`)
	return b.String()
}

func xmlText(s string) string {
	var b strings.Builder
	// A strings.Builder takes every write.
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// plistArguments reads the ProgramArguments array of a plist.
func plistArguments(data []byte) ([]string, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	var key, text string
	var args []string
	inArgs := false
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return nil, errors.New("it has no ProgramArguments array")
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			text = ""
			if t.Name.Local == "array" && key == "ProgramArguments" {
				inArgs = true
			}
		case xml.CharData:
			text += string(t)
		case xml.EndElement:
			switch {
			case t.Name.Local == "key":
				key = text
			case t.Name.Local == "string" && inArgs:
				args = append(args, text)
			case t.Name.Local == "array" && inArgs:
				return args, nil
			}
		}
	}
}
