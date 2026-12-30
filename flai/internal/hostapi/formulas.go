package hostapi

// The project's formulas from the dashboard (S-0984, I-0494): formula.list,
// a read under no host action, answers each formula file under the design
// folder's workflows/formulas with its inputs, its steps, and what flai check
// finds in it; formula.run, a write under no host action, as item.new is
// (TH-1518), runs flai formula run with the inputs given, so that flai keeps
// every refusal it has. The formula host action stays the consent for the
// runs flai serve makes on a formula's schedule alone (ADR-0239 §5).

import (
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/formulas"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/perf"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// formulaName is a formula's name as flai check holds a formula file to it:
// kebab case, such as release-check.
var formulaName = regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)

// FormulaList is formula.list's answer: the formulas that load, in file
// order, and the formula files that do not, each with why.
type FormulaList struct {
	Formulas []ListedFormula    `json:"formulas"`
	Unloaded []formulas.Problem `json:"unloaded"`
}

// ListedFormula is one formula as formula.list answers it: what it is, its
// inputs and steps, and the problems flai check finds in its file, any one of
// which keeps flai formula run from making its instance.
type ListedFormula struct {
	Name        string             `json:"name"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Nature      string             `json:"nature"`
	Path        string             `json:"path"`
	Inputs      []ListedInput      `json:"inputs"`
	Steps       []ListedStep       `json:"steps"`
	Findings    []formulas.Problem `json:"findings"`
}

// ListedInput is one input of a formula: its name, what it is, and whether a
// run must give it or takes its default.
type ListedInput struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Default     *string `json:"default,omitempty"`
	Required    bool    `json:"required"`
}

// ListedStep is one step of a formula: its id, its title, and what it runs,
// flai, script, or role, "" when it names none of them alone.
type ListedStep struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Kind  string `json:"kind"`
}

// formulaMethods are the formula reads answered in flai serve's process.
func formulaMethods() map[string]channel.Method {
	return map[string]channel.Method{
		// formula.list: every formula with its inputs, steps, and findings.
		"formula.list": func(ctx context.Context, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			if e := params(raw, &struct{}{}); e != nil {
				return nil, e
			}
			defer perf.Track(ctx, "formulas.load")()
			list, err := listFormulas(p.Root)
			if err != nil {
				return nil, failed(err)
			}
			return list, nil
		},
	}
}

// listFormulas loads the formulas of the project at root and checks each as
// flai check does: a role step against the roles the role files define, a
// script step against the scripts on disk.
func listFormulas(root string) (FormulaList, error) {
	m, err := manifest.Load(filepath.Join(root, manifest.File))
	if err != nil {
		return FormulaList{}, err
	}
	design := m.Layout["design"]
	all, unloaded, err := formulas.Load(root, design)
	if err != nil {
		return FormulaList{}, err
	}
	names := formulas.Names{Script: formulas.ScriptOnDisk(root)}
	if defined, _, err := roles.Load(root, design); err == nil {
		for _, r := range defined {
			if r.Name != "" {
				names.Roles = append(names.Roles, r.Name)
			}
		}
	}
	findings := map[string][]formulas.Problem{}
	for _, pr := range formulas.Validate(all, names) {
		findings[pr.Path] = append(findings[pr.Path], pr)
	}
	out := FormulaList{Formulas: make([]ListedFormula, len(all)), Unloaded: unloaded}
	if out.Unloaded == nil {
		out.Unloaded = []formulas.Problem{}
	}
	for i, f := range all {
		lf := ListedFormula{Name: f.Name, Title: f.Title, Description: f.Description, Nature: f.Nature, Path: f.Path,
			Inputs: make([]ListedInput, len(f.Inputs)), Steps: make([]ListedStep, len(f.Steps)), Findings: findings[f.Path]}
		for j, in := range f.Inputs {
			lf.Inputs[j] = ListedInput{Name: in.Name, Description: in.Description, Default: in.Default, Required: in.Required()}
		}
		for j, s := range f.Steps {
			lf.Steps[j] = ListedStep{ID: s.ID, Title: s.Title, Kind: s.Kind()}
		}
		if lf.Findings == nil {
			lf.Findings = []formulas.Problem{}
		}
		out.Formulas[i] = lf
	}
	return out, nil
}

func init() { registerWrites(fixedTable(formulaSpecs)) }

// formulaSpecs are the formula writes: formula.run, under no host action.
// flai formula run refuses a formula with a finding and an input that is
// missing, undeclared, given twice, or holds a control character a run line
// would carry, each exit 1, a rule; and an item flai check refuses, exit 4,
// with its findings.
func formulaSpecs() map[string]spec {
	return map[string]spec{
		"formula.run": {exits: map[int]int{1: Rule, 4: Refused}, build: formulaRunArgs},
	}
}

// formulaRunArgs is formula.run's command line: flai formula run with the
// formula's name, each input as --input=name=value in the order given, the
// epic when one is given, --ready when asked, and the commit the dashboard's
// writes make. An input's name is one word; its value may be any text but
// NUL, which no command line carries, and flai refuses what its run lines
// cannot take.
func formulaRunArgs(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
	in, e := decode[struct {
		Name   string `json:"name"`
		Inputs []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"inputs"`
		Epic  string `json:"epic"`
		Ready bool   `json:"ready"`
	}](raw)
	if e != nil {
		return nil, "", e
	}
	if !formulaName.MatchString(in.Name) {
		return nil, "", bad("%q is not a formula's name: a formula file names it in kebab case, such as release-check", in.Name)
	}
	args := []string{"formula", "run", in.Name}
	for _, input := range in.Inputs {
		if !listValue.MatchString(input.Name) {
			return nil, "", bad("input %q is not an input's name: one word, such as version, without = or a leading dash", input.Name)
		}
		if strings.ContainsRune(input.Value, 0) {
			return nil, "", bad("the value of input %s holds a NUL, which no command line carries: leave it out", input.Name)
		}
		args = append(args, "--input="+input.Name+"="+input.Value)
	}
	if in.Epic != "" {
		if !anyItemID.MatchString(in.Epic) || !strings.HasPrefix(in.Epic, "E-") {
			return nil, "", bad("%q is not an epic's ID: give the epic the story belongs to, such as E-0007, or leave epic out", in.Epic)
		}
		args = append(args, "--epic="+in.Epic)
	}
	if in.Ready {
		args = append(args, "--ready")
	}
	return append(args, "--autocommit", "--trailer="+Trailer), "", nil
}
