// Package hostmigrate holds the host settings that each project's manifest
// now holds over the host's configuration, which stays their fallback, and
// plans what copying one into the manifests of the projects the host serves
// would do on each (S-0957, ADR-0368).
package hostmigrate

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/serve"
)

// Setting is a host setting a project's manifest now holds, read on either
// side as the value flai manifest set takes.
type Setting struct {
	// Key is the dotted key, the same in config.json and system-flow.yaml.
	Key string
	// Host is the host's value and whether the host sets it.
	Host func(cfg config.Config) (value string, set bool)
	// Project is the project's value and whether its manifest sets it, or
	// why the value it sets cannot stand.
	Project func(m manifest.Manifest) (value string, set bool, err error)
}

// registry is every host setting a project now holds, in the order they
// moved; the next one is one more entry here.
var registry = []Setting{
	{
		Key: manifest.AutoRestartsKey,
		Host: func(cfg config.Config) (string, bool) {
			return count(cfg.Agent.AutoRestarts)
		},
		Project: func(m manifest.Manifest) (string, bool, error) {
			if m.Agent == nil || m.Agent.AutoRestarts == nil {
				return "", false, nil
			}
			if n := *m.Agent.AutoRestarts; n < 0 {
				return "", false, fmt.Errorf("%s %d is not a whole number of 0 or more, which flai check reports; set it with flai manifest set %s <n>, or remove it with flai manifest unset %s", manifest.AutoRestartsKey, n, manifest.AutoRestartsKey, manifest.AutoRestartsKey)
			}
			v, _ := count(m.Agent.AutoRestarts)
			return v, true, nil
		},
	},
}

// count is n as flai manifest set takes it, and whether it is set.
func count(n *int) (string, bool) {
	if n == nil {
		return "", false
	}
	return strconv.Itoa(*n), true
}

// Settings are the host settings a project now holds, in the order they moved.
func Settings() []Setting {
	return append([]Setting(nil), registry...)
}

// Keys are the dotted keys of the host settings a project now holds.
func Keys() []string {
	out := make([]string, len(registry))
	for i, s := range registry {
		out[i] = s.Key
	}
	return out
}

// Lookup is the host setting a project now holds under key.
func Lookup(key string) (Setting, error) {
	for _, s := range registry {
		if s.Key == key {
			return s, nil
		}
	}
	return Setting{}, fmt.Errorf("look up host setting %q: no project holds it over the host; give one of %s", key, strings.Join(Keys(), ", "))
}

// Project is a project the host serves, as the plan reads it: its main
// checkout and its manifest, or why the manifest could not be read.
type Project struct {
	Root     string
	Manifest manifest.Manifest
	Err      error
}

// Outcome is what migrating a setting would do on a project.
type Outcome string

// The outcomes of migrating a setting on a project.
const (
	// Write writes the host's value into the project's manifest.
	Write Outcome = "write"
	// Keep leaves the manifest as it is: the project sets its own value.
	Keep Outcome = "keep"
	// Nothing leaves the manifest as it is: the host does not set the
	// setting, so the project falls back to the same default without it.
	Nothing Outcome = "nothing"
	// Refused leaves the manifest as it is, for the reason the step gives.
	Refused Outcome = "refused"
)

// Step is what migrating one setting would do on one project.
type Step struct {
	Key     string  `json:"key"`
	Root    string  `json:"root"`
	Outcome Outcome `json:"outcome"`
	// Host is the host's value, empty while the host does not set it.
	Host string `json:"host,omitempty"`
	// Project is the project's own value, under Keep.
	Project string `json:"project,omitempty"`
	// Reason says why the step is refused and what to do, under Refused.
	Reason string `json:"reason,omitempty"`
}

// Plan is what migrating s from the host's configuration cfg would do on
// each of projects, in their order.
func Plan(s Setting, cfg config.Config, projects []Project) []Step {
	host, hostSet := s.Host(cfg)
	out := make([]Step, 0, len(projects))
	for _, p := range projects {
		step := Step{Key: s.Key, Root: p.Root, Host: host}
		switch own, set, err := projectValue(s, p); {
		case err != nil:
			step.Outcome, step.Reason = Refused, err.Error()
		case set:
			step.Outcome, step.Project = Keep, own
		case hostSet:
			step.Outcome = Write
		default:
			step.Outcome = Nothing
		}
		out = append(out, step)
	}
	return out
}

// projectValue is s as p's manifest sets it, or why it cannot be read there.
func projectValue(s Setting, p Project) (string, bool, error) {
	if p.Err != nil {
		return "", false, fmt.Errorf("read %s in %s for %s: %w; fix it so that flai check passes there, then migrate again", manifest.File, p.Root, s.Key, p.Err)
	}
	v, set, err := s.Project(p.Manifest)
	if err != nil {
		return "", false, fmt.Errorf("read %s in %s: %w", s.Key, p.Root, err)
	}
	return v, set, nil
}

// ReadProjects reads the manifest of each project root, keeping why one
// could not be read for the plan to refuse.
func ReadProjects(roots []string) []Project {
	out := make([]Project, len(roots))
	for i, root := range roots {
		m, err := manifest.Load(filepath.Join(root, manifest.File))
		out[i] = Project{Root: root, Manifest: m, Err: err}
	}
	return out
}

// ServedRoots are the main checkouts of the projects flai serve serves from
// dir and importRoots, each once, sorted: the registered projects, and the
// repositories with a manifest below the folders named for import that the
// operator has not removed.
func ServedRoots(dir serve.Dir, importRoots []string) ([]string, error) {
	registered, err := dir.Projects()
	if err != nil {
		return nil, fmt.Errorf("list the projects flai serve serves from %s: %w; fix or remove the registry, then run this again", dir, err)
	}
	removed, err := dir.RemovedSet()
	if err != nil {
		return nil, fmt.Errorf("list the projects removed from flai serve in %s: %w; fix or remove that list, then run this again", dir, err)
	}
	seen := map[string]bool{}
	var out []string
	add := func(root string) {
		root = filepath.Clean(root)
		if !seen[root] {
			seen[root] = true
			out = append(out, root)
		}
	}
	for _, e := range registered {
		add(e.Root)
	}
	for _, f := range serve.FindBelow("", importRoots) {
		if !removed[f.Root] {
			add(f.Root)
		}
	}
	sort.Strings(out)
	return out, nil
}
