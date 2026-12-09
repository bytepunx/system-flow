package manifest

import (
	"fmt"

	"github.com/goccy/go-yaml"
)

// checksTimeoutError says why minutes, a manifest's checks_timeout_minutes,
// cannot bound a checks run; nil when it can. Load and ReadChecks both refuse
// a manifest by it.
func checksTimeoutError(minutes int) error {
	if minutes < 0 {
		return fmt.Errorf("checks_timeout_minutes is %d; write a positive number of minutes, or remove it for the host's, else 15", minutes)
	}
	return nil
}

// ReadChecks parses the name, the checks: list, and the
// checks_timeout_minutes of the manifest data holds, as Load reads them, and
// nothing else of the manifest, so that a key another flai writes or faults
// leaves them readable: a manifest whose Checks is nil when it has no checks:
// and whose ChecksTimeoutMinutes is zero when it has no
// checks_timeout_minutes. A story's checks read them this way, from the
// manifest at the commit they check (I-0451). An error says the data does not
// parse as YAML or its checks_timeout_minutes is below zero.
func ReadChecks(data []byte) (Manifest, error) {
	var doc struct {
		Name                 string         `yaml:"name"`
		Checks               []NamedCommand `yaml:"checks"`
		ChecksTimeoutMinutes int            `yaml:"checks_timeout_minutes"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return Manifest{}, fmt.Errorf("parse the manifest: %w", err)
	}
	if err := checksTimeoutError(doc.ChecksTimeoutMinutes); err != nil {
		return Manifest{}, fmt.Errorf("the manifest's %w", err)
	}
	return Manifest{Name: doc.Name, Checks: doc.Checks, ChecksTimeoutMinutes: doc.ChecksTimeoutMinutes}, nil
}
