// Package conventions loads design/conventions: the agent norms every
// session primes with. See design/system/conventions.md and ADR-0013.
package conventions

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/goccy/go-yaml"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Folder is the fixed subfolder name under layout.design.
const Folder = "conventions"

// Marker separates the template baseline from project additions.
const Marker = "<!-- system-flow:end-of-baseline -->"

// MaxLines is the length limit from conventions.md.
const MaxLines = 120

// The roles of the agents that read conventions (ADR-0068, refining
// ADR-0059): the agent working a story, the sub-agents it hands work to,
// and the strategic agents, the planner, the orchestrator, the analyzer, and
// the curator (ADR-0196); the operator's assistant (ADR-0373); the
// template upgrade's merger (ADR-0398 §4); and the delegate (ADR-0433).
const (
	RoleStory       = "story"
	RoleExplore     = "explore"
	RoleVerify      = "verify"
	RolePlan        = "plan"
	RoleOrchestrate = "orchestrate"
	RoleAnalyze     = "analyze"
	RoleCurate      = "curate"
	// RoleAssist is the assistant's verb, the fifth built-in role, which flai
	// starts for one turn of the operator's conversation (ADR-0373). It is not
	// in Roles or StrategicRoles: no convention names it, flai starts it with
	// the operator's message and no start prompt, and flai prime --role takes
	// it only from the project's role file of it, as it takes a defined
	// role's.
	RoleAssist = "assist"
	// RoleMerge is the merger's verb, the sixth built-in role, which flai
	// serve starts on a template upgrade session's worktree (ADR-0398 §4).
	// Like RoleAssist it is not in Roles or StrategicRoles: no convention
	// names it, and flai prime --role takes it from the role file of it.
	RoleMerge = "merge"
	// RoleDecide is the verb of the delegate, the seventh built-in role,
	// which acts for the operator on the threads that await them (ADR-0433).
	// Like RoleMerge it is not in Roles or StrategicRoles, since no
	// convention names it. flai prime --role takes it from the role file of
	// it, or from the baseline flai carries when the project has none.
	RoleDecide = "decide"
)

// Roles are the roles a convention may list in any project; flai check
// warns about any other but those the project's role files define
// (ADR-0068, ADR-0207).
var Roles = []string{RoleStory, RoleExplore, RoleVerify, RolePlan, RoleOrchestrate, RoleAnalyze, RoleCurate}

// SubAgentRoles are the roles flai prime --role takes with --story: the
// sub-agents a story's agent hands work to (ADR-0059).
var SubAgentRoles = []string{RoleExplore, RoleVerify}

// StrategicRoles are the roles flai prime --role takes for the agents that
// work above a story: the planner, for an epic or a story, and the
// orchestrator, the analyzer, and the curator, for the whole project
// (E-0016, ADR-0196).
var StrategicRoles = []string{RolePlan, RoleOrchestrate, RoleAnalyze, RoleCurate}

// File is one convention file.
type File struct {
	Path     string `json:"path"` // relative to the repo root
	Name     string `json:"name"` // file name
	Title    string `json:"title"`
	Updated  string `json:"updated"`
	Audience string `json:"audience"`
	Order    int    `json:"order"`
	Status   string `json:"status"`
	// Roles are every agent that reads the file, the story's agent
	// included (ADR-0068); none means every agent reads it.
	Roles   []string `json:"roles,omitempty"`
	Lines   int      `json:"lines"`
	Markers int      `json:"-"`
	HasAdds bool     `json:"-"` // "## Project additions" after the marker
	Body    string   `json:"-"`
	Raw     string   `json:"-"`
}

// ReadBy reports whether the agent in role reads the file: its roles are
// empty or list role (ADR-0068).
func (f File) ReadBy(role string) bool {
	return len(f.Roles) == 0 || slices.Contains(f.Roles, role)
}

// Set is the loaded folder.
type Set struct {
	Dir     string // absolute folder path
	Files   []File // sorted by Order, then name
	README  string // README.md content, empty if missing
	Missing bool   // folder does not exist
}

// DesignSystemFile is the name of the baseline convention on building UI
// from the design system, which only the agents a project's design system
// reaches read (ADR-0152).
const DesignSystemFile = "design-system.md"

// WithoutDesignSystem is the set without the design-system convention, for
// an agent the project's design system does not reach (ADR-0152).
func (s *Set) WithoutDesignSystem() *Set {
	out := *s
	out.Files = slices.DeleteFunc(slices.Clone(s.Files), func(f File) bool { return f.Name == DesignSystemFile })
	return &out
}

type front struct {
	Title    string   `yaml:"title"`
	Updated  string   `yaml:"updated"`
	Audience string   `yaml:"audience"`
	Order    *int     `yaml:"order"`
	Status   string   `yaml:"status"`
	Roles    []string `yaml:"roles"`
}

// Dir returns <layout.design>/conventions for the repo.
func Dir(r *workitem.Repo) string {
	return filepath.Join(r.Manifest.Dir(r.Root, "design"), Folder)
}

// Load reads every convention file. Parse problems are returned inside
// File.Title as empty with the error collected in errs so check can report
// per file; prime ignores errs.
func Load(r *workitem.Repo) (*Set, map[string]error, error) {
	dir := Dir(r)
	set := &Set{Dir: dir}
	errs := map[string]error{}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		set.Missing = true
		return set, errs, nil
	}
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, err
		}
		rel, _ := filepath.Rel(r.Root, path)
		if e.Name() == "README.md" {
			set.README = string(data)
			continue
		}
		f := File{Path: rel, Name: e.Name(), Raw: string(data), Lines: strings.Count(string(data), "\n")}
		fm, body, err := workitem.SplitFrontMatter(string(data))
		if err != nil {
			errs[rel] = err
		} else {
			var fr front
			if err := yaml.Unmarshal([]byte(fm), &fr); err != nil {
				errs[rel] = err
			} else {
				f.Title, f.Updated, f.Audience, f.Status, f.Roles = fr.Title, fr.Updated, fr.Audience, fr.Status, fr.Roles
				if fr.Order != nil {
					f.Order = *fr.Order
				} else {
					f.Order = -1
				}
			}
			f.Body = body
		}
		f.Markers = strings.Count(string(data), Marker)
		if i := strings.Index(string(data), Marker); i >= 0 {
			f.HasAdds = strings.Contains(string(data)[i:], "## Project additions")
		}
		set.Files = append(set.Files, f)
	}
	sort.Slice(set.Files, func(i, j int) bool {
		if set.Files[i].Order != set.Files[j].Order {
			return set.Files[i].Order < set.Files[j].Order
		}
		return set.Files[i].Name < set.Files[j].Name
	})
	return set, errs, nil
}

var linkPattern = regexp.MustCompile(`\]\(([^)#]+\.md)\)`)

// IndexedNames returns the file names README.md links to, with counts.
func (s *Set) IndexedNames() map[string]int {
	out := map[string]int{}
	for _, m := range linkPattern.FindAllStringSubmatch(s.README, -1) {
		out[filepath.Base(m[1])]++
	}
	return out
}

// Finding is one rule breach: level, rule name, repo-relative path, message.
type Finding struct {
	Level, Rule, Path, Message string
}

// Validate checks the set against conventions.md. defined are the roles the
// project's role files define (ADR-0207), which a convention's roles may
// list beside Roles.
func (s *Set) Validate(errs map[string]error, defined ...string) []Finding {
	known := slices.Clone(Roles)
	for _, r := range defined {
		if !slices.Contains(known, r) {
			known = append(known, r)
		}
	}
	var out []Finding
	add := func(level, rule, path, msg string, args ...any) {
		out = append(out, Finding{level, rule, path, fmt.Sprintf(msg, args...)})
	}
	dirRel := filepath.Base(filepath.Dir(s.Dir)) + "/" + Folder
	if s.Missing {
		add("warning", "conventions.missing", dirRel, "no %s folder; render it from the template or run flai upgrade", dirRel)
		return out
	}
	if s.README == "" {
		add("error", "conventions.index", dirRel+"/README.md", "README.md is missing; it lists every convention file in read order")
	}
	indexed := s.IndexedNames()
	orders := map[int]string{}
	for _, f := range s.Files {
		if err, ok := errs[f.Path]; ok {
			add("error", "conventions.front-matter", f.Path, "%v", err)
			continue
		}
		if f.Title == "" || f.Updated == "" || f.Status == "" {
			add("error", "conventions.front-matter", f.Path, "front matter needs title, updated, audience, order, status")
		}
		if f.Audience != "agent" {
			add("error", "conventions.front-matter", f.Path, "audience must be \"agent\", got %q", f.Audience)
		}
		if f.Order < 0 {
			add("error", "conventions.front-matter", f.Path, "order is required and governs read order")
		} else if prev, dup := orders[f.Order]; dup {
			add("error", "conventions.order", f.Path, "order %d is also used by %s", f.Order, prev)
		} else {
			orders[f.Order] = f.Name
		}
		switch f.Markers {
		case 0:
			add("error", "conventions.marker", f.Path, "missing the baseline marker %s", Marker)
		case 1:
			if !f.HasAdds {
				add("warning", "conventions.marker", f.Path, "no \"## Project additions\" section after the marker")
			}
		default:
			add("error", "conventions.marker", f.Path, "marker appears %d times; exactly one", f.Markers)
		}
		for _, r := range f.Roles {
			if !slices.Contains(known, r) {
				add("warning", "conventions.roles", f.Path, "role %q is not one flai knows; roles are %s", r, strings.Join(known, ", "))
			}
		}
		if f.Lines > MaxLines {
			add("warning", "conventions.length", f.Path, "%d lines; conventions stay under %d so they are read at every session start", f.Lines, MaxLines)
		}
		if s.README != "" {
			switch indexed[f.Name] {
			case 0:
				add("error", "conventions.index", dirRel+"/README.md", "README.md does not list %s", f.Name)
			case 1:
			default:
				add("warning", "conventions.index", dirRel+"/README.md", "README.md lists %s %d times", f.Name, indexed[f.Name])
			}
		}
	}
	names := map[string]bool{}
	for _, f := range s.Files {
		names[f.Name] = true
	}
	for name := range indexed {
		if !names[name] && name != "README.md" {
			add("error", "conventions.index", dirRel+"/README.md", "README.md links to %s which does not exist", name)
		}
	}
	return out
}
