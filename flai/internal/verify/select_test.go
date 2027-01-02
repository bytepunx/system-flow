package verify

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// repoTiers are tiers like this repository's: Go's cheapest first, then
// the dashboard's, a markdown check, and a smoke test only for all.
var repoTiers = []Tier{
	{Name: "gofmt", Dir: "flai", Paths: []string{"flai/**/*.go"}, Command: []string{"gofmt", "-l", "{files}"}, Format: FormatGofmtList},
	{Name: "go-vet", Dir: "flai", Paths: []string{"flai/**/*.go", "flai/go.mod"}, Command: []string{"go", "vet", "{packages}"}},
	{Name: "go-test", Dir: "flai", Paths: []string{"flai", "!flai/**/*.md"}, Command: []string{"go", "test", "-json", "{packages}"}, Format: FormatGoTestJSON},
	{Name: "golangci", Dir: "flai", Paths: []string{"flai/**/*.go"}, Command: []string{"golangci-lint", "run", "{packages}"},
		AllCommand: []string{"golangci-lint", "run"}, Format: FormatGolangciJSON},
	{Name: "vitest", Dir: "flaiover", Paths: []string{"flaiover/src/**"}, Command: []string{"npx", "vitest", "run", "{files}"}, Format: FormatVitestJSON},
	{Name: "markdown", Paths: []string{"**/*.md"}, Command: []string{"flai", "check", "--strict"}},
	{Name: "scripts", Paths: []string{"scripts/**"}, Command: []string{"go", "vet", "{packages}"}},
	{Name: "smoke", AllOnly: true, Command: []string{"scripts/template-test.sh"}},
}

func repoFS() fstest.MapFS {
	return fstest.MapFS{
		"flai/go.mod":                                {Data: []byte("module example.com/flai\n")},
		"flai/main.go":                               {},
		"flai/README.md":                             {},
		"flai/internal/verify/verify.go":             {},
		"flai/internal/verify/select.go":             {},
		"flai/internal/verify/testdata/go-test.json": {},
		"flai/internal/verify/testdata/proj/a.go":    {},
		"flai/internal/docs/guide.txt":               {},
		"flaiover/package.json":                      {},
		"flaiover/src/lib/sum.ts":                    {},
		"flaiover/src/lib/sum.test.ts":               {},
		"design/system/x.md":                         {},
		"scripts/flai.sh":                            {},
	}
}

func TestSelectPicksTiersAndFillsTheirPlaceholders(t *testing.T) {
	cases := []struct {
		name  string
		paths []string
		all   bool
		want  map[string][]string // tier name → argv, in list order below
		order []string
	}{
		{
			name:  "a Go file selects the Go tiers with its package and file",
			paths: []string{"flai/internal/verify/select.go"},
			order: []string{"gofmt", "go-vet", "go-test", "golangci"},
			want: map[string][]string{
				"gofmt":    {"gofmt", "-l", "internal/verify/select.go"},
				"go-vet":   {"go", "vet", "./internal/verify"},
				"go-test":  {"go", "test", "-json", "./internal/verify"},
				"golangci": {"golangci-lint", "run", "./internal/verify"},
			},
		},
		{
			name:  "Go files of two packages and go.mod give each package once, sorted",
			paths: []string{"flai/internal/verify/verify.go", "flai/go.mod", "flai/internal/verify/select.go", "flai/main.go"},
			order: []string{"gofmt", "go-vet", "go-test", "golangci"},
			want: map[string][]string{
				"gofmt":    {"gofmt", "-l", "internal/verify/select.go", "internal/verify/verify.go", "main.go"},
				"go-vet":   {"go", "vet", ".", "./internal/verify"},
				"go-test":  {"go", "test", "-json", ".", "./internal/verify"},
				"golangci": {"golangci-lint", "run", ".", "./internal/verify"},
			},
		},
		{
			name:  "a fixture under testdata selects the tests of the package above it",
			paths: []string{"flai/internal/verify/testdata/go-test.json", "flai/internal/verify/testdata/proj/a.go"},
			order: []string{"gofmt", "go-vet", "go-test", "golangci"},
			want: map[string][]string{
				"gofmt":    {"gofmt", "-l", "internal/verify/testdata/proj/a.go"},
				"go-vet":   {"go", "vet", "./internal/verify"},
				"go-test":  {"go", "test", "-json", "./internal/verify"},
				"golangci": {"golangci-lint", "run", "./internal/verify"},
			},
		},
		{
			name:  "a file in a folder with no Go file belongs to the package above",
			paths: []string{"flai/internal/docs/guide.txt"},
			order: []string{"go-test"},
			want:  map[string][]string{"go-test": {"go", "test", "-json", "."}},
		},
		{
			name:  "a flaiover source file selects vitest with the file relative to flaiover",
			paths: []string{"flaiover/src/lib/sum.test.ts", "flaiover/package.json"},
			order: []string{"vitest"},
			want:  map[string][]string{"vitest": {"npx", "vitest", "run", "src/lib/sum.test.ts"}},
		},
		{
			name:  "markdown selects only the markdown check, the ! pattern keeping go-test out",
			paths: []string{"design/system/x.md", "flai/README.md"},
			order: []string{"markdown"},
			want:  map[string][]string{"markdown": {"flai", "check", "--strict"}},
		},
		{
			name:  "a placeholder that comes to nothing leaves its tier out",
			paths: []string{"scripts/flai.sh"},
		},
		{
			name: "no paths select nothing",
		},
		{
			name:  "all selects every tier, with ./... and . or its own command",
			paths: []string{"design/system/x.md"},
			all:   true,
			order: []string{"gofmt", "go-vet", "go-test", "golangci", "vitest", "markdown", "scripts", "smoke"},
			want: map[string][]string{
				"gofmt":    {"gofmt", "-l", "."},
				"go-vet":   {"go", "vet", "./..."},
				"go-test":  {"go", "test", "-json", "./..."},
				"golangci": {"golangci-lint", "run"},
				"vitest":   {"npx", "vitest", "run", "."},
				"markdown": {"flai", "check", "--strict"},
				"scripts":  {"go", "vet", "./..."},
				"smoke":    {"scripts/template-test.sh"},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Select(repoFS(), repoTiers, c.paths, c.all)
			var names []string
			for _, s := range got {
				names = append(names, s.Tier.Name)
				if !reflect.DeepEqual(s.Argv, c.want[s.Tier.Name]) {
					t.Errorf("%s argv %q, want %q", s.Tier.Name, s.Argv, c.want[s.Tier.Name])
				}
			}
			if !reflect.DeepEqual(names, c.order) {
				t.Errorf("selected %v, want %v", names, c.order)
			}
		})
	}
}

func TestSelectWithTheTierAtTheRoot(t *testing.T) {
	fsys := fstest.MapFS{"go.mod": {}, "main.go": {}, "cmd/x/x.go": {}, "cmd/x/x.txt": {}}
	tier := Tier{Name: "test", Dir: "./", Paths: []string{"**"}, Command: []string{"go", "test", "{packages}", "{files}"}}
	got := Select(fsys, []Tier{tier}, []string{"cmd/x/x.txt", "go.mod"}, false)
	want := []string{"go", "test", ".", "./cmd/x", "cmd/x/x.txt", "go.mod"}
	if len(got) != 1 || !reflect.DeepEqual(got[0].Argv, want) {
		t.Errorf("got %+v, want argv %q", got, want)
	}
}

func TestSelectStoryAddsTheAllOnlyTiersThePathsSelectOrThatHaveNone(t *testing.T) {
	tiers := []Tier{
		{Name: "go-test", Dir: "flai", Paths: []string{"flai/**/*.go"}, Command: []string{"go", "test", "{packages}"}},
		{Name: "integration", AllOnly: true, Dir: "flai", Paths: []string{"flai/**"}, Command: []string{"go", "test", "./..."}},
		{Name: "template", AllOnly: true, Paths: []string{"template/**", "!template/**/*.md"}, Command: []string{"template-test.sh"}},
		{Name: "flaiover", AllOnly: true, Paths: []string{"flaiover/**"}, Command: []string{"npm", "test"}, AllCommand: []string{"npm", "run", "check"}},
		{Name: "smoke", AllOnly: true, Command: []string{"smoke.sh"}},
	}
	fsys := fstest.MapFS{"flai/go.mod": {}, "flai/main.go": {}}
	for _, tc := range []struct {
		name  string
		paths []string
		want  []string // name and argv, joined
	}{
		{name: "a Go file selects its tests, the full run, and smoke", paths: []string{"flai/main.go"},
			want: []string{"go-test go test .", "integration go test ./...", "smoke smoke.sh"}},
		{name: "a file of a sub-project selects its whole run with its own command", paths: []string{"flaiover/src/a.ts", "template/x.sh"},
			want: []string{"template template-test.sh", "flaiover npm run check", "smoke smoke.sh"}},
		{name: "an excluded path selects nothing", paths: []string{"template/README.md"},
			want: []string{"smoke smoke.sh"}},
		{name: "no paths still run the tiers with none", want: []string{"smoke smoke.sh"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, s := range SelectStory(fsys, tiers, tc.paths) {
				got = append(got, s.Tier.Name+" "+strings.Join(s.Argv, " "))
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("selected %q, want %q", got, tc.want)
			}
			for _, s := range Select(fsys, tiers, tc.paths, false) {
				if s.Tier.AllOnly {
					t.Errorf("Select chose %s, which only all runs", s.Tier.Name)
				}
			}
		})
	}
}

// coverage is each selected tier's name, with " covered by " and the tier
// that covers it when one does.
func coverage(selected []Selected) []string {
	var out []string
	for _, s := range selected {
		if s.CoveredBy != "" {
			out = append(out, s.Tier.Name+" covered by "+s.CoveredBy)
		} else {
			out = append(out, s.Tier.Name)
		}
	}
	return out
}

// S-0342: a tier selected with one that covers it is marked covered by it,
// with all and in a story's close-out; selected alone, as Select for paths
// leaves it without the all_only tier, it runs.
func TestSelectMarksATierCoveredByASelectedTier(t *testing.T) {
	tiers := []Tier{
		{Name: "go-test", Dir: "flai", Paths: []string{"flai", "!flai/**/*.md"}, Command: []string{"go", "test", "-short", "{packages}"}},
		{Name: "integration", AllOnly: true, Dir: "flai", Paths: []string{"flai/**/*.go"}, Command: []string{"go", "test", "{packages}"}, Covers: []string{" go-test "}},
	}
	fsys := fstest.MapFS{"flai/go.mod": {}, "flai/main.go": {}}
	for _, tc := range []struct {
		name string
		got  []Selected
		want []string
	}{
		{"Select with all", Select(fsys, tiers, nil, true), []string{"go-test covered by integration", "integration"}},
		{"SelectStory with the covering tier", SelectStory(fsys, tiers, []string{"flai/main.go"}), []string{"go-test covered by integration", "integration"}},
		{"SelectStory without the covering tier", SelectStory(fsys, tiers, []string{"flai/go.mod"}), []string{"go-test"}},
		{"Select for paths, which leaves the all_only tier out", Select(fsys, tiers, []string{"flai/main.go"}, false), []string{"go-test"}},
	} {
		if got := coverage(tc.got); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: selected %q, want %q", tc.name, got, tc.want)
		}
	}
}

// S-0342: covers chain, so a covered tier names the nearest covering tier
// that runs, through tiers that were not selected too; a tier only an
// unselected tier covers runs.
func TestSelectResolvesAChainOfCoversToTheTierThatRuns(t *testing.T) {
	tiers := []Tier{
		{Name: "a", Paths: []string{"x/**"}, Command: []string{"a"}, Covers: []string{"b"}},
		{Name: "b", Paths: []string{"y/**"}, Command: []string{"b"}, Covers: []string{"c"}},
		{Name: "c", Paths: []string{"**"}, Command: []string{"c"}},
		{Name: "d", Paths: []string{"w/**"}, Command: []string{"d"}, Covers: []string{"c"}},
	}
	for _, tc := range []struct {
		name  string
		paths []string
		all   bool
		want  []string
	}{
		{name: "all three of a chain resolve to its head", paths: []string{"x/1", "y/1"}, want: []string{"a", "b covered by a", "c covered by a"}},
		{name: "a chain passes through a tier not selected", paths: []string{"x/1"}, want: []string{"a", "c covered by a"}},
		{name: "a covering tier that runs is nearer than one that is covered", all: true, want: []string{"a", "b covered by a", "c covered by d", "d"}},
		{name: "a tier only an unselected tier covers runs", paths: []string{"y/1"}, want: []string{"b", "c covered by b"}},
		{name: "alone a covered tier runs", paths: []string{"z/1"}, want: []string{"c"}},
	} {
		if got := coverage(Select(fstest.MapFS{}, tiers, tc.paths, tc.all)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: selected %q, want %q", tc.name, got, tc.want)
		}
	}
}

// ADR-0174: SelectStoryLeavingQueue answers the tiers SelectStory selects
// that are marked queue apart, in list order, and a tier that only a queue
// tier covers runs, while one a chain through a queue tier to a tier that
// runs covers stays covered; SelectStory itself leaves none out.
func TestSelectStoryLeavingQueueAnswersTheQueueTiersApart(t *testing.T) {
	tiers := []Tier{
		{Name: "go-test", Dir: "flai", Paths: []string{"flai/**/*.go"}, Command: []string{"go", "test", "{packages}"}},
		{Name: "lint", Paths: []string{"flai/**/*.go"}, Command: []string{"lint"}, Covers: []string{"integration"}},
		{Name: "integration", AllOnly: true, Queue: true, Dir: "flai", Paths: []string{"flai/**"}, Command: []string{"go", "test", "./..."}, Covers: []string{"go-test", "vet"}},
		{Name: "vet", Paths: []string{"flai/**/*.go"}, Command: []string{"vet"}},
		{Name: "smoke", AllOnly: true, Queue: true, Command: []string{"smoke.sh"}},
	}
	fsys := fstest.MapFS{"flai/go.mod": {}, "flai/main.go": {}}
	paths := []string{"flai/main.go"}
	run, queued := SelectStoryLeavingQueue(fsys, tiers, paths, nil, nil)
	if got, want := coverage(run), []string{"go-test covered by lint", "lint", "vet covered by lint"}; !reflect.DeepEqual(got, want) {
		t.Errorf("run %q, want %q", got, want)
	}
	var names []string
	for _, s := range queued {
		names = append(names, s.Tier.Name+" "+strings.Join(s.Argv, " "))
	}
	if want := []string{"integration go test ./...", "smoke smoke.sh"}; !reflect.DeepEqual(names, want) {
		t.Errorf("queued %q, want %q", names, want)
	}

	// without lint, nothing that runs covers go-test or vet
	alone := append(append([]Tier{}, tiers[0]), tiers[2:]...)
	run, _ = SelectStoryLeavingQueue(fsys, alone, paths, nil, nil)
	if got, want := coverage(run), []string{"go-test", "vet"}; !reflect.DeepEqual(got, want) {
		t.Errorf("run without lint %q, want %q", got, want)
	}
	if got, want := coverage(SelectStory(fsys, alone, paths)), []string{"go-test covered by integration", "integration", "vet covered by integration", "smoke"}; !reflect.DeepEqual(got, want) {
		t.Errorf("SelectStory %q, want %q", got, want)
	}
}

// manualTiers are a tier for paths, an all_only one, and two manual ones, one
// with paths that would select it and one that covers the tier for paths.
var manualTiers = []Tier{
	{Name: "go-test", Dir: "flai", Paths: []string{"flai/**/*.go"}, Command: []string{"go", "test", "{packages}"}},
	{Name: "smoke", AllOnly: true, Command: []string{"smoke.sh"}},
	{Name: "gateway", Manual: true, Command: []string{"gateway-smoke.sh"}},
	{Name: "deep", Manual: true, Dir: "flai", Paths: []string{"flai/**"}, Command: []string{"go", "test", "-race", "{packages}"}, Covers: []string{"go-test"}},
}

// S-0548: no run but one that names it selects a manual tier: not paths that
// match its own, not all, not a story's close-out, not the merge queue's
// batch; and a manual tier left out covers nothing, so the tier it covers
// runs.
func TestSelectLeavesTheManualTiersOut(t *testing.T) {
	fsys := fstest.MapFS{"flai/go.mod": {}, "flai/main.go": {}}
	paths := []string{"flai/main.go"}
	run, queued := SelectStoryLeavingQueue(fsys, manualTiers, paths, nil, nil)
	for _, tc := range []struct {
		name string
		got  []Selected
		want []string
	}{
		{"Select for paths", Select(fsys, manualTiers, paths, false), []string{"go-test"}},
		{"Select with all", Select(fsys, manualTiers, paths, true), []string{"go-test", "smoke"}},
		{"SelectStory", SelectStory(fsys, manualTiers, paths), []string{"go-test", "smoke"}},
		{"SelectStoryLeavingQueue's run", run, []string{"go-test", "smoke"}},
		{"SelectStoryLeavingQueue's queued", queued, nil},
	} {
		if got := coverage(tc.got); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: selected %q, want %q", tc.name, got, tc.want)
		}
	}
}

// S-0548: SelectTier chooses the tier of the name, trimmed, alone, with the
// argv it runs with all, whether it is manual, all_only, or neither, and
// answers false for a name no tier has.
func TestSelectTierChoosesOneTierByItsName(t *testing.T) {
	tiers := append(slices.Clone(manualTiers), Tier{Name: "golangci", Dir: "flai", Paths: []string{"flai/**/*.go"}, Command: []string{"golangci-lint", "run", "{packages}"}, AllCommand: []string{"golangci-lint", "run"}})
	for _, tc := range []struct{ name, want string }{
		{"gateway", "gateway-smoke.sh"},
		{" deep ", "go test -race ./..."},
		{"smoke", "smoke.sh"},
		{"go-test", "go test ./..."},
		{"golangci", "golangci-lint run"},
	} {
		s, ok := SelectTier(tiers, tc.name)
		if !ok || s.Tier.Name != strings.TrimSpace(tc.name) || strings.Join(s.Argv, " ") != tc.want || s.CoveredBy != "" {
			t.Errorf("SelectTier(%q) = %+v, %v; want tier %s running %q", tc.name, s, ok, strings.TrimSpace(tc.name), tc.want)
		}
	}
	for _, name := range []string{"nope", "", "flai/main.go"} {
		if s, ok := SelectTier(tiers, name); ok {
			t.Errorf("SelectTier(%q) chose %+v", name, s)
		}
	}
}

// suiteTiers are tiers in suites: two static ones, a behavior one that an
// all_only integration one covers, a second all_only integration one, a
// manual integration one, and one that gives no suite and so is the suite
// of its name, docs.
var suiteTiers = []Tier{
	{Name: "gofmt", Suite: "static", Dir: "flai", Paths: []string{"flai/**/*.go"}, Command: []string{"gofmt", "-l", "{files}"}},
	{Name: "go-vet", Suite: "static", Dir: "flai", Paths: []string{"flai/**/*.go"}, Command: []string{"go", "vet", "{packages}"}},
	{Name: "go-test", Suite: "behavior", Dir: "flai", Paths: []string{"flai"}, Command: []string{"go", "test", "-short", "{packages}"}},
	{Name: "integration", Suite: "integration", AllOnly: true, Dir: "flai", Paths: []string{"flai/**"}, Command: []string{"go", "test", "./..."}, Covers: []string{"go-test"}},
	{Name: "smoke", Suite: "integration", AllOnly: true, Command: []string{"smoke.sh"}},
	{Name: "race", Suite: "integration", Manual: true, Dir: "flai", Command: []string{"go", "test", "-race", "{packages}"}},
	{Name: "docs", Paths: []string{"**/*.md"}, Command: []string{"mdcheck", "{files}"}},
}

// ADR-0312: a run for one suite, trimmed, selects only the tiers of it: with
// paths those of it the paths select, all_only ones that run whole left out
// as for any paths; with all every one of it, all_only ones too, but a manual one; a
// tier with no suite is the suite of its name; and no suite is every suite.
func TestSelectSuiteRunsOnlyTheTiersOfTheSuite(t *testing.T) {
	fsys := fstest.MapFS{"flai/go.mod": {}, "flai/main.go": {}, "flai/README.md": {}}
	paths := []string{"flai/main.go", "flai/README.md"}
	for _, tc := range []struct {
		name  string
		paths []string
		all   bool
		suite string
		want  []string
	}{
		{name: "static for paths", paths: paths, suite: "static", want: []string{"gofmt: gofmt -l main.go", "go-vet: go vet ."}},
		{name: "the suite trimmed", paths: paths, suite: " static ", want: []string{"gofmt: gofmt -l main.go", "go-vet: go vet ."}},
		{name: "integration with all, but the manual tier", all: true, suite: "integration", want: []string{"integration: go test ./...", "smoke: smoke.sh"}},
		{name: "integration for paths, whose tiers are all_only", paths: paths, suite: "integration"},
		{name: "a tier with no suite is the suite of its name", paths: paths, suite: "docs", want: []string{"docs: mdcheck flai/README.md"}},
		{name: "no suite is every suite", paths: paths, want: []string{"gofmt: gofmt -l main.go", "go-vet: go vet .", "go-test: go test -short .", "docs: mdcheck flai/README.md"}},
	} {
		var got []string
		for _, s := range SelectSuite(fsys, suiteTiers, tc.paths, tc.all, tc.suite) {
			got = append(got, s.Tier.Name+": "+strings.Join(s.Argv, " "))
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: selected %q, want %q", tc.name, got, tc.want)
		}
	}
}

// ADR-0312: covering skips a tier only when the covering tier runs, so a
// tier of one suite that a tier of another covers runs in a run for its own
// suite, and is covered in a run for every suite; a chain of covers still
// passes through a tier of another suite to one of the suite that runs.
func TestSelectSuiteCoversATierOnlyByATierThatRuns(t *testing.T) {
	fsys := fstest.MapFS{"flai/go.mod": {}, "flai/main.go": {}}
	for _, tc := range []struct {
		name  string
		suite string
		want  []string
	}{
		{"every suite", "", []string{"gofmt", "go-vet", "go-test covered by integration", "integration", "smoke", "docs"}},
		{"the covered tier's suite", "behavior", []string{"go-test"}},
		{"the covering tier's suite", "integration", []string{"integration", "smoke"}},
	} {
		if got := coverage(SelectSuite(fsys, suiteTiers, nil, true, tc.suite)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: selected %q, want %q", tc.name, got, tc.want)
		}
	}

	chain := []Tier{
		{Name: "a", Suite: "x", Paths: []string{"**"}, Command: []string{"a"}, Covers: []string{"b"}},
		{Name: "b", Suite: "y", Paths: []string{"**"}, Command: []string{"b"}, Covers: []string{"c"}},
		{Name: "c", Suite: "x", Paths: []string{"**"}, Command: []string{"c"}},
	}
	for suite, want := range map[string][]string{"x": {"a", "c covered by a"}, "y": {"b"}} {
		if got := coverage(SelectSuite(fstest.MapFS{}, chain, []string{"z"}, false, suite)); !reflect.DeepEqual(got, want) {
			t.Errorf("a chain for suite %s: selected %q, want %q", suite, got, want)
		}
	}
}

// ADR-0312: a story's selection for a list of suites, each trimmed, keeps of
// the tiers SelectStory chooses those of the suites, before covering, so a
// tier that only a tier of a suite left out covers runs; nil is SelectStory,
// an empty list keeps none, and a manual tier is never kept.
func TestSelectStorySuitesKeepsOnlyTheTiersOfTheSuites(t *testing.T) {
	fsys := fstest.MapFS{"flai/go.mod": {}, "flai/main.go": {}, "flai/README.md": {}}
	paths := []string{"flai/main.go", "flai/README.md"}
	if got, want := SelectStorySuites(fsys, suiteTiers, paths, nil), SelectStory(fsys, suiteTiers, paths); !reflect.DeepEqual(got, want) {
		t.Errorf("nil suites selected %q, want SelectStory's %q", coverage(got), coverage(want))
	}
	for _, tc := range []struct {
		name   string
		suites []string
		want   []string
	}{
		{"every suite", nil, []string{"gofmt", "go-vet", "go-test covered by integration", "integration", "smoke", "docs"}},
		{"a covered tier whose coverer's suite is left out runs", []string{"behavior", "docs"}, []string{"go-test", "docs"}},
		{"the suites trimmed, the manual tier left out", []string{" static ", "integration "}, []string{"gofmt", "go-vet", "integration", "smoke"}},
		{"a suite of no tier", []string{"slow"}, nil},
		{"an empty list", []string{}, nil},
	} {
		if got := coverage(SelectStorySuites(fsys, suiteTiers, paths, tc.suites)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: selected %q, want %q", tc.name, got, tc.want)
		}
	}
}

// S-0812: a run for several suites, each trimmed, selects only the tiers of
// any of them, all_only ones too with all, never a manual one; nil is every
// suite and an empty list none; and a tier is covered only by a tier of the
// suites, which runs.
func TestSelectSuitesRunsOnlyTheTiersOfTheSuites(t *testing.T) {
	fsys := fstest.MapFS{"flai/go.mod": {}, "flai/main.go": {}, "flai/README.md": {}}
	paths := []string{"flai/main.go", "flai/README.md"}
	for _, tc := range []struct {
		name   string
		paths  []string
		all    bool
		suites []string
		want   []string
	}{
		{name: "static and docs for paths", paths: paths, suites: []string{"static", " docs "}, want: []string{"gofmt", "go-vet", "docs"}},
		{name: "behavior and integration with all", all: true, suites: []string{"behavior", "integration"}, want: []string{"go-test covered by integration", "integration", "smoke"}},
		{name: "behavior and static with all", all: true, suites: []string{"behavior", "static"}, want: []string{"gofmt", "go-vet", "go-test"}},
		{name: "nil is every suite", all: true, want: []string{"gofmt", "go-vet", "go-test covered by integration", "integration", "smoke", "docs"}},
		{name: "an empty list is none", all: true, suites: []string{}},
	} {
		if got := coverage(SelectSuites(fsys, suiteTiers, tc.paths, tc.all, tc.suites)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: selected %q, want %q", tc.name, got, tc.want)
		}
	}
	// SelectSuite is SelectSuites for one suite
	if got, want := coverage(SelectSuite(fsys, suiteTiers, nil, true, "behavior")), coverage(SelectSuites(fsys, suiteTiers, nil, true, []string{"behavior"})); !reflect.DeepEqual(got, want) {
		t.Errorf("SelectSuite %q, SelectSuites %q", got, want)
	}
}

// S-0812: CheckSuites refuses the first suite no tier is in, as CheckSuite
// does, and none for nil or suites the tiers have; Test runs Suites, and
// with Suite too only Suite's tiers when Suites holds it, else none.
func TestCheckSuitesAndTestWithSuites(t *testing.T) {
	if err := CheckSuites(suiteTiers, nil); err != nil {
		t.Errorf("nil refused: %v", err)
	}
	if err := CheckSuites(suiteTiers, []string{"static", " docs "}); err != nil {
		t.Errorf("suites the tiers have refused: %v", err)
	}
	if err := CheckSuites(suiteTiers, []string{"static", "slow", "slower"}); err == nil || !strings.Contains(err.Error(), "run the tiers of the suite slow: no tier") {
		t.Errorf("an unknown suite among them: %v", err)
	}
	if _, err := Test(t.Context(), Options{Root: t.TempDir(), Tiers: suiteTiers, All: true, Suites: []string{"slow"}}); err == nil || !strings.Contains(err.Error(), "suite slow") {
		t.Errorf("Test with an unknown suite among Suites: %v, want it refused", err)
	}
	for _, tc := range []struct {
		suite  string
		suites []string
		want   []string
	}{
		{"", nil, nil},
		{"", []string{"static"}, []string{"static"}},
		{" static ", nil, []string{"static"}},
		{"static", []string{"behavior", " static "}, []string{"static"}},
		{"static", []string{"behavior"}, []string{}},
	} {
		if got := runSuites(tc.suite, tc.suites); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("runSuites(%q, %q) = %#v, want %#v", tc.suite, tc.suites, got, tc.want)
		}
	}
}

// ADR-0312: the suites are each tier's, or its name, once each in list
// order; a suite no tier is in is refused naming those there are and what
// to do, and no suite, a suite by a tier's name, and a manual tier's suite
// are not refused; Test refuses the suite before it reads any path.
func TestCheckSuiteRefusesASuiteNoTierIsIn(t *testing.T) {
	if got, want := Suites(suiteTiers), []string{"static", "behavior", "integration", "docs"}; !reflect.DeepEqual(got, want) {
		t.Errorf("suites %q, want %q", got, want)
	}
	for _, suite := range []string{"", " ", "static", " docs ", "integration"} {
		if err := CheckSuite(suiteTiers, suite); err != nil {
			t.Errorf("suite %q refused: %v", suite, err)
		}
	}
	err := CheckSuite(suiteTiers, " slow ")
	if err == nil || !strings.Contains(err.Error(), "run the tiers of the suite slow: no tier of the manifest's tests is in it") ||
		!strings.Contains(err.Error(), "name one of the suites there are, static, behavior, integration, docs, or give a tier suite: slow in system-flow.yaml") {
		t.Errorf("an unknown suite: %v", err)
	}
	if err := CheckSuite(nil, "slow"); err == nil || !strings.Contains(err.Error(), "the manifest's tests declare no tier; give a tier suite: slow") {
		t.Errorf("a suite with no tiers: %v", err)
	}
	if _, err := Test(t.Context(), Options{Root: t.TempDir(), Tiers: suiteTiers, Args: []string{"not/there"}, Suite: "slow"}); err == nil || !strings.Contains(err.Error(), "suite slow") {
		t.Errorf("Test with an unknown suite: %v, want the suite refused", err)
	}
}

// ADR-0233: SelectStoryLeavingQueue runs a queue tier whose when matches an
// entry of the story's claim, or else a changed path, naming the first
// pattern and the claim entry, then path, it matches; it leaves to the queue
// one whose when matches neither and one with no when; and a queue tier that
// runs covers what it covers.
func TestSelectStoryLeavingQueueRunsAQueueTierWhoseWhenMatches(t *testing.T) {
	t.Parallel()
	queueTier := func(name string, when ...string) Tier {
		return Tier{Name: name, AllOnly: true, Queue: true, Command: []string{name + ".sh"}, When: when}
	}
	tiers := []Tier{
		{Name: "go-test", Dir: "flai", Paths: []string{"flai/**/*.go"}, Command: []string{"go", "test", "{packages}"}},
		{Name: "integration", AllOnly: true, Queue: true, Dir: "flai", Paths: []string{"flai/**"}, Command: []string{"go", "test", "{packages}"}, Covers: []string{"go-test"}, When: []string{"docs/**", "flai/**"}},
		queueTier("by-path", "!flai/internal/x/x_test.go", "flai/internal/x/*.go"),
		queueTier("by-neither", "template/**", "!flai/**"),
		queueTier("by-none"),
	}
	fsys := fstest.MapFS{"flai/go.mod": {}, "flai/internal/x/x.go": {}}
	paths := []string{"flai/internal/x/x.go"}
	claim := []string{"README.md", "flai/internal/check"}
	run, queued := SelectStoryLeavingQueue(fsys, tiers, paths, claim, nil)
	var got []string
	for _, s := range run {
		got = append(got, s.Tier.Name+" covered by "+s.CoveredBy+", ran for "+s.RanFor)
	}
	want := []string{
		"go-test covered by integration, ran for ",
		"integration covered by , ran for its when flai/** matches flai/internal/check",
		"by-path covered by , ran for its when flai/internal/x/*.go matches flai/internal/x/x.go",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("run\n%q\nwant\n%q", got, want)
	}
	var names []string
	for _, s := range queued {
		names = append(names, s.Tier.Name+" ran for "+s.RanFor)
	}
	if want := []string{"by-neither ran for ", "by-none ran for "}; !reflect.DeepEqual(names, want) {
		t.Errorf("queued %q, want %q", names, want)
	}

	// with no claim, integration runs for the changed path, and with a when
	// that matches nothing it is left to the queue and covers nothing
	run, _ = SelectStoryLeavingQueue(fsys, tiers, paths, nil, nil)
	if run[1].RanFor != "its when flai/** matches flai/internal/x/x.go" {
		t.Errorf("integration ran for %q with no claim", run[1].RanFor)
	}
	tiers[1].When = []string{"docs/**"}
	run, queued = SelectStoryLeavingQueue(fsys, tiers, paths, nil, nil)
	if got, want := coverage(run), []string{"go-test", "by-path"}; !reflect.DeepEqual(got, want) {
		t.Errorf("run with integration's when matching nothing %q, want %q", got, want)
	}
	if len(queued) != 3 || queued[0].Tier.Name != "integration" {
		t.Errorf("queued %+v, want integration first of three", queued)
	}
}

// ADR-0233: a when pattern such as flai/** matches a claim entry that is a
// folder below the sub-project and one that is the sub-project's own path,
// as Holds.Claim reads a sub-project's name; a narrower pattern does not
// match a wider folder.
func TestFirstMatchingReadsAClaimsFoldersAndSubProjects(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		patterns []string
		entry    string
		want     string
	}{
		{[]string{"flai/**"}, "flai/internal/check", "flai/**"},
		{[]string{"flai/**"}, "flai", "flai/**"},
		{[]string{"flai"}, "flai/internal/check", "flai"},
		{[]string{"docs/**", "flai/**"}, "flai/cmd/verify.go", "flai/**"},
		{[]string{"flai/**", "!flai/internal/**"}, "flai/internal/check", ""},
		{[]string{"flai/internal/verify/**"}, "flai", ""},
	} {
		pattern, entry, ok := workflow.FirstMatch(tc.patterns, []string{tc.entry})
		if pattern != tc.want || ok != (tc.want != "") || (ok && entry != tc.entry) {
			t.Errorf("workflow.FirstMatch(%q, %q) = %q, %q, %v, want %q", tc.patterns, tc.entry, pattern, entry, ok, tc.want)
		}
	}
}

// ADR-0323 §2, ADR-0359 §5: a checkout with no workflow file, one whose
// file gives none of ADR-0312's keys, or one whose file flai cannot run
// honours its tiers' queue and when, so a close-out leaves the queue tiers
// its when does not match to the batch and QueueTiersNotRun names them; once
// its file gives any of the keys, a tier's queue without when reads as none,
// while a queue tier that gives when keeps both; and once any transition's
// verify gives when, every tier reads as giving neither: the close-out leaves
// none to the batch, when chooses nothing, and QueueTiersNotRun names none,
// until the file's when is given back to them with WithWhen.
func TestCheckoutTiersIgnoreQueueWithoutWhenOnceTheWorkflowFileNamesSuites(t *testing.T) {
	baseline, err := os.ReadFile(filepath.Join("..", "workflow", "baseline", "board.md"))
	if err != nil {
		t.Fatal(err)
	}
	keyless := strings.NewReplacer(
		", runs: {kluster: [deploy, checks]}", "",
		"    verify: {suites: all, severity: warn}\n", "",
		", verify: all}", "}",
		"verify_at: {batch: all, ci: all}\n", "",
	).Replace(string(baseline))
	when := strings.Replace(string(baseline), "    verify: {suites: all, severity: warn}\n",
		"    verify: {suites: all, severity: warn, when: {smoke: [\"docs/**\"]}}\n", 1)
	if when == string(baseline) {
		t.Fatal("the baseline's move to review no longer gives verify: {suites: all, severity: warn}")
	}
	tests := "tests:\n" +
		"  - name: unit\n    command: [go, test]\n    paths: [\"flai/**\"]\n" +
		"  - name: integration\n    command: [scripts/integration.sh]\n    paths: [\"flai/**\"]\n    queue: true\n    when: [\"flai/internal/serve/**\"]\n" +
		"  - name: smoke\n    command: [scripts/smoke.sh]\n    paths: [\"flai/**\"]\n    queue: true\n"
	const head = "0123abcdef0123abcdef"
	const (
		honoured = iota // queue and when
		withWhen        // queue beside when only
		ignored         // neither
	)
	for _, tc := range []struct {
		name   string
		file   string
		broken bool
		step   int
	}{
		{"no workflow file", "", false, honoured},
		{"a file that gives none of the keys", keyless, false, honoured},
		{"a file flai cannot run", "---\nstates: [\n", true, honoured},
		{"a file that names suites", string(baseline), false, withWhen},
		{"a file that gives verify.when", when, false, ignored},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := checkout(t, tests, "scripts/integration.sh", "scripts/smoke.sh", "flai/main.go")
			if tc.file != "" {
				p := filepath.Join(root, "design", "workflows", "board.md")
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(tc.file), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := workflow.Load(root, "design"); (err != nil) != tc.broken {
				t.Fatalf("the workflow file loads with %v", err)
			}
			if got := QueueKeysHonoured(root); got != (tc.step == honoured) {
				t.Errorf("QueueKeysHonoured = %v, want %v", got, tc.step == honoured)
			}
			tiers, err := CheckoutTiers(root)
			if err != nil {
				t.Fatal(err)
			}
			// integration's when keeps its queue honoured until the file
			// gives verify.when (ADR-0323 §1, ADR-0359 §5); smoke's queue
			// only while the file names no suites
			integration, _ := SelectTier(tiers, "integration")
			if kept := tc.step != ignored; integration.Tier.Queue != kept || (len(integration.Tier.When) > 0) != kept {
				t.Errorf("integration gives queue %v, when %q; want both kept %v", integration.Tier.Queue, integration.Tier.When, kept)
			}
			if smoke, _ := SelectTier(tiers, "smoke"); smoke.Tier.Queue != (tc.step == honoured) || smoke.Tier.When != nil {
				t.Errorf("smoke gives queue %v, when %q, want queue %v and no when", smoke.Tier.Queue, smoke.Tier.When, tc.step == honoured)
			}

			ran, left, names, why := closeOut(root, tiers, head)
			wantRan := []string{"unit ", "integration its when flai/internal/serve/** matches flai/internal/serve/x.go", "smoke "}
			wantLeft := []string(nil)
			wantNames, wantWhy := []string(nil), ""
			switch tc.step {
			case honoured:
				wantRan = wantRan[:2]
				wantLeft = []string{"smoke"}
				wantNames, wantWhy = []string{"smoke"}, "its last flai verify did not run tier smoke, marked queue"
			case ignored:
				wantRan[1] = "integration "
			}
			if !reflect.DeepEqual(ran, wantRan) || !reflect.DeepEqual(left, wantLeft) {
				t.Errorf("the close-out runs %q and leaves %q; want %q and %q", ran, left, wantRan, wantLeft)
			}
			if !reflect.DeepEqual(names, wantNames) || why != wantWhy {
				t.Errorf("QueueTiersNotRun answers %q, %q; want %q, %q", names, why, wantNames, wantWhy)
			}
			if tc.step != ignored {
				return
			}
			// the file's when, given back, leaves smoke, which docs/** does
			// not match, to the batch, and integration, which it does not
			// name, runs
			w, err := workflow.Load(root, "design")
			if err != nil {
				t.Fatal(err)
			}
			ran, left, names, why = closeOut(root, WithWhen(tiers, w.WhenFrom(workflow.TypeStory, "in-progress")), head)
			if want := []string{"unit ", "integration "}; !reflect.DeepEqual(ran, want) || !reflect.DeepEqual(left, []string{"smoke"}) {
				t.Errorf("with the file's when the close-out runs %q and leaves %q; want %q and [smoke]", ran, left, want)
			}
			if !reflect.DeepEqual(names, []string{"smoke"}) || why != "its last flai verify did not run tier smoke, marked queue" {
				t.Errorf("with the file's when QueueTiersNotRun answers %q, %q; want smoke", names, why)
			}
		})
	}
}

// closeOut is what a close-out of a story that changed
// flai/internal/serve/x.go runs of tiers in the checkout at root, as
// "<tier> <ran for>", what it leaves to the merge queue, and what
// QueueTiersNotRun answers of its report at head.
func closeOut(root string, tiers []Tier, head string) (ran, left, names []string, why string) {
	run, queued := SelectStoryLeavingQueue(os.DirFS(root), tiers, []string{"flai/internal/serve/x.go"}, nil, nil)
	rep := Report{Commit: head, Passed: true, Steps: []Step{{Name: StepCheck, State: Passed}}}
	for _, s := range run {
		ran = append(ran, s.Tier.Name+" "+s.RanFor)
		rep.Steps = append(rep.Steps, Step{Name: s.Tier.Name, Tier: true, State: Passed})
	}
	for _, s := range queued {
		left = append(left, s.Tier.Name)
		rep.Steps = append(rep.Steps, Step{Name: s.Tier.Name, Tier: true, State: Queued})
	}
	names, why = QueueTiersNotRun(rep, true, head, tiers)
	return ran, left, names, why
}

// I-0105: this repository's manifest has flai test check a changed flaiover
// file's format and lint with flaiover-lint, outside --all and before vitest,
// rather than leaving prettier and eslint to the close-out's flaiover tier.
// S-0548: this repository's gateway tier runs only by name, never for a
// path, a story, or --all, so no close-out or batch spends on the paid
// gateway checks.
func TestRepositoryManifestRunsTheGatewayChecksOnlyByName(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	s, ok := SelectTier(tiers, "gateway")
	if !ok || !s.Tier.Manual || s.Tier.Queue || strings.Join(s.Argv, " ") != "scripts/gateway-smoke.sh" {
		t.Fatalf("the gateway tier: %+v %v", s, ok)
	}
	paths := []string{"scripts/gateway-smoke.sh", "scripts/smoke.sh"}
	runs := map[string][]Selected{
		"paths": Select(os.DirFS(root), tiers, paths, false),
		"all":   Select(os.DirFS(root), tiers, nil, true),
		"story": SelectStory(os.DirFS(root), tiers, paths),
	}
	for name, run := range runs {
		for _, sel := range run {
			if sel.Tier.Name == "gateway" {
				t.Errorf("a %s run selects the gateway tier", name)
			}
		}
	}
}

// I-0327: this repository's manifest has flai test lint, unit-test, and
// type-check a changed flaiover file. It reads only system-flow.yaml and the
// file tree, so it is not gated under -short: make test and flai test catch a
// tier it must list, rather than the close-out's integration tier.
func TestRepositoryManifestLintsChangedFlaioverFiles(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range Select(os.DirFS(root), tiers, []string{"flaiover/src/routes/+page.svelte", "flaiover/package.json"}, false) {
		got = append(got, s.Tier.Name+" "+strings.Join(s.Argv, " "))
	}
	want := []string{
		"flaiover-lint ../scripts/flaiover-lint.sh package.json src/routes/+page.svelte",
		"vitest ../scripts/flaiover-unit.sh related --run --reporter=json src/routes/+page.svelte",
		"design-routes ../scripts/flaiover-unit.sh run --reporter=json src/lib/server/design-routes.test.ts",
		"no-host-commands ../scripts/flaiover-unit.sh run --reporter=json src/lib/no-host-commands.test.ts",
		"svelte-check ../scripts/flaiover-check.sh",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("selected %q, want %q", got, want)
	}
}

// I-0206: this repository's manifest has flai test type-check flaiover with
// svelte-check, outside --all, when a script, component, or configuration
// changes, and not for a change svelte-check cannot see, such as the README.
// svelte-check takes no file list, so it ran only in the --all flaiover tier,
// and a type error the flaiover-lint and vitest tiers passed over first showed
// in the close-out. Not gated under -short, so that make test catches a
// manifest that drops the tier.
func TestRepositoryManifestTypeChecksChangedFlaioverFiles(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	const changed = "flaiover/src/lib/age.ts"
	if _, err := os.Stat(filepath.Join(root, changed)); err != nil {
		t.Fatalf("%s: %v; name another flaiover/src/lib file", changed, err)
	}
	argv := func(path string) ([]string, bool) {
		for _, s := range Select(os.DirFS(root), tiers, []string{path}, false) {
			if s.Tier.Name == "svelte-check" {
				return s.Argv, true
			}
		}
		return nil, false
	}
	got, ok := argv(changed)
	if want := []string{"../scripts/flaiover-check.sh"}; !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("%s: svelte-check runs %q (selected %v), want %q", changed, got, ok, want)
	}
	if got, ok := argv("flaiover/README.md"); ok {
		t.Errorf("flaiover/README.md selects svelte-check, running %q; want no svelte-check tier", got)
	}
}

// I-0304: this repository's manifest has flai test run flaiover's tests of
// the built flai, every test file that imports src/lib/server/testing.ts, when
// flai's host API changes. The vitest tier picks tests by the TypeScript
// import graph and keeps only paths under flaiover, so S-0587's change to a
// gate in flai/internal/hostapi/writes.go ran none of them, and
// writes.test.ts first failed in the close-out. Under --all the flaiover tier
// covers it, so those tests run once. Not gated under -short, so that make
// test catches a manifest that drops the tier.
func TestRepositoryManifestRunsFlaioverTestsOfTheBuiltFlaiForHostAPIChanges(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	const changed = "flai/internal/hostapi/writes.go"
	if _, err := os.Stat(filepath.Join(root, changed)); err != nil {
		t.Fatalf("%s: %v; name another flai/internal/hostapi file", changed, err)
	}
	var got []string
	ok := false
	for _, s := range Select(os.DirFS(root), tiers, []string{changed}, false) {
		if s.Tier.Name == "flaiover-flai" {
			got, ok = s.Argv, true
		}
	}
	want := []string{"../scripts/flaiover-unit.sh", "related", "--run", "--reporter=json", "src/lib/server/testing.ts"}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("%s: flaiover-flai runs %q (selected %v), want %q", changed, got, ok, want)
	}
	covered := ""
	for _, s := range Select(os.DirFS(root), tiers, nil, true) {
		if s.Tier.Name == "flaiover-flai" {
			covered = s.CoveredBy
		}
	}
	if covered != "flaiover" {
		t.Errorf("under --all flaiover-flai is covered by %q, want the flaiover tier, which runs every flaiover test", covered)
	}
}

// I-0304: this repository's manifest has flai test check the settings index
// against the configuration and the manifest when the index changes. A
// change to docs/operators/settings.md alone selected only the markdown tier,
// so a row named wrongly first failed in the close-out's integration tier.
// The settings-index tier runs TestSettingsIndexHasEveryKey under -short, and
// under --all the integration tier covers it, running the whole test. Not
// gated under -short, so that make test catches a manifest that drops it.
//
// I-0308: a change to the manifest's settings catalog passed flai test while
// docs/users/flai-reference.md went stale, because TestReferenceIsCurrent and
// TestFlagIndexIsCurrent skipped under -short. They no longer do, so
// settings-index runs them for a change to flai/internal/manifest/settings.go,
// and for a hand edit of either generated page. go-test does not, for the
// first: it runs no package that only imports a changed one (ADR-0411).
func TestRepositoryManifestChecksTheSettingsIndexWhenItChanges(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	// on two cores, as every Go test of a close-out (S-1085)
	want := []string{"env", "GOMAXPROCS=2", "go", "test", "-json", "-p", "1", "-short", "-count=1", "-timeout", "5m", "-run", "^(TestSettingsIndex|TestReferenceIsCurrent$|TestFlagIndexIsCurrent$)", "./cmd"}
	for _, changed := range []string{"docs/operators/settings.md", "docs/users/flai-reference.md", "flai/internal/manifest/settings.go"} {
		var got []string
		ok := false
		for _, s := range Select(os.DirFS(root), tiers, []string{changed}, false) {
			if s.Tier.Name == "settings-index" {
				got, ok = s.Argv, true
			}
		}
		if !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: settings-index runs %q (selected %v), want %q", changed, got, ok, want)
		}
	}
	covered := ""
	for _, s := range Select(os.DirFS(root), tiers, nil, true) {
		if s.Tier.Name == "settings-index" {
			covered = s.CoveredBy
		}
	}
	if covered != "integration" {
		t.Errorf("under --all settings-index is covered by %q, want the integration tier, which runs the whole test", covered)
	}
}

// I-0498: this repository's manifest has flai test check the settings index
// when a source whose environment variables it names changes: install.sh,
// flaiover's sources, and every Go source, flai/pilot's among them, which
// flai/cmd does not import. Before, only a change to the index itself or to
// the reference selected the tier, and a Go change reached the check only
// through go-test, after every other package's tests. So the tier comes before
// go-test. A test file, which the check passes over, does not select it.
func TestRepositoryManifestChecksTheSettingsIndexWhenAVariablesSourceChanges(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	for changed, want := range map[string]bool{
		"install.sh":                          true,
		"flai/internal/guard/guard.go":        true,
		"flai/pilot/main.go":                  true,
		"flaiover/src/lib/server/log.ts":      true,
		"flaiover/server.js":                  true,
		"flaiover/scheme.js":                  true,
		"flai/internal/guard/guard_test.go":   false,
		"flaiover/src/lib/server/log.test.ts": false,
		"flaiover/src/lib/server/testing.ts":  false,
		"flaiover/src/routes/+layout.svelte":  false,
		"docs/operators/runbooks/install.md":  false,
	} {
		if _, err := os.Stat(filepath.Join(root, changed)); err != nil {
			t.Fatalf("%s: %v; name another file of its kind", changed, err)
		}
		index, goTest := -1, -1
		for i, s := range Select(os.DirFS(root), tiers, []string{changed}, false) {
			switch s.Tier.Name {
			case "settings-index":
				index = i
			case "go-test":
				goTest = i
			}
		}
		if got := index >= 0; got != want {
			t.Errorf("%s: selects settings-index %v, want %v", changed, got, want)
		}
		if want && goTest >= 0 && goTest < index {
			t.Errorf("%s: settings-index runs after go-test, want it before, so that a variable with no row is reported first", changed)
		}
	}
}

// I-0598: this repository's close-out, in progress and in review, runs the
// guard of the 2,000 lines a source file may hold, TestNoSourceFileIsOver2000Lines,
// for a Go file in any package, and before go-test, so that a file over the
// limit is reported first. The guard reads every Go file under flai/, but
// go-test runs the changed packages alone (ADR-0411), so a branch that took
// flai/internal/verify/story.go to 2,032 lines never ran it, and the
// validating lane sent the story back. A file the guard passes over, a test or
// one under testdata, does not select the tier, nor does a document. Not gated
// under -short, so that make test catches a manifest that drops the tier.
func TestRepositoryCloseOutRunsTheSourceSizeGuardForAnyGoSource(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	w, err := workflow.Load(root, "design")
	if err != nil {
		t.Fatal(err)
	}
	// on two cores, as every Go test of a close-out (S-1085)
	want := []string{"env", "GOMAXPROCS=2", "go", "test", "-json", "-p", "1", "-short", "-count=1", "-timeout", "5m", "-run", "^TestNoSourceFileIsOver2000Lines$", "./internal/check"}
	for changed, selects := range map[string]bool{
		"flai/internal/verify/story.go":                     true,
		"flai/cmd/accept.go":                                true,
		"flai/pilot/main.go":                                true,
		"flai/internal/verify/select_test.go":               false,
		"flai/internal/components/testdata/web/skeleton.go": false,
		"design/system/flai-cli.md":                         false,
	} {
		// no testdata folder holds a Go file today
		if _, err := os.Stat(filepath.Join(root, changed)); err != nil && !strings.Contains(changed, "/testdata/") {
			t.Fatalf("%s: %v; name another file of its kind", changed, err)
		}
		for _, state := range []string{"in-progress", "review"} {
			size, goTest := -1, -1
			var got []string
			for i, s := range SelectStorySuites(os.DirFS(root), tiers, []string{changed}, NeededSuites(*w, state)) {
				switch s.Tier.Name {
				case "source-size":
					size, got = i, s.Argv
				case "go-test":
					goTest = i
				}
			}
			if !selects {
				if size >= 0 {
					t.Errorf("%s: the close-out in %s runs source-size, want it left out: the guard does not read the file", changed, state)
				}
				continue
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s: the close-out in %s runs source-size as %q, want %q", changed, state, got, want)
			}
			if goTest < 0 || size > goTest {
				t.Errorf("%s: the close-out in %s has source-size at %d and go-test at %d, want source-size first", changed, state, size, goTest)
			}
		}
	}
	covered := ""
	for _, s := range Select(os.DirFS(root), tiers, nil, true) {
		if s.Tier.Name == "source-size" {
			covered = s.CoveredBy
		}
	}
	if covered != "integration" {
		t.Errorf("under --all source-size is covered by %q, want the integration tier, which runs the guard too", covered)
	}
}

// I-0598: go test passes when -run matches no test, so a guard renamed or moved
// to another package would leave the source-size tier passing and checking
// nothing. The tier's -run names exactly one test of the guard's file, in the
// package the tier runs.
func TestTheSourceSizeTierNamesTheGuard(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	guard := filepath.Join("internal", "check", "sourcesize_test.go")
	if named := testsATierNames(t, root, tiers, "source-size", guard); len(named) != 1 {
		t.Errorf("source-size's -run matches %q in %s, want one test: go test passes when it matches none", named, guard)
	}
}

// testsATierNames are the tests of file, a path in the folder the tier called
// name runs in, that the tier's -run matches. It fails the test when the tier
// does not end with -run, a pattern, and the one package that holds file.
func testsATierNames(t *testing.T, root string, tiers []Tier, name, file string) []string {
	t.Helper()
	s, ok := SelectTier(tiers, name)
	if !ok {
		t.Fatalf("the manifest has no %s tier", name)
	}
	at := slices.Index(s.Argv, "-run")
	if at < 0 || at+2 != len(s.Argv)-1 {
		t.Fatalf("%s runs %q, want it to end with -run, a pattern, and one package", name, s.Argv)
	}
	run, err := regexp.Compile(s.Argv[at+1])
	if err != nil {
		t.Fatal(err)
	}
	if got := filepath.Clean(s.Argv[at+2]); got != filepath.Dir(file) {
		t.Fatalf("%s runs the package %s, want %s, which holds %s", name, got, filepath.Dir(file), file)
	}
	data, err := os.ReadFile(filepath.Join(root, s.Tier.Dir, file))
	if err != nil {
		t.Fatal(err)
	}
	var named []string
	for _, m := range regexp.MustCompile(`(?m)^func (Test\w+)\(`).FindAllStringSubmatch(string(data), -1) {
		if run.MatchString(m[1]) {
			named = append(named, m[1])
		}
	}
	return named
}

// operatorTextDocuments are the two documents both operator-text guards read:
// the shell list, and the commands flai has.
var operatorTextDocuments = []string{"docs/operators/index.md", "docs/users/flai-reference.md"}

// I-0555: this repository's close-out, in progress and in review, runs the
// guard of flai's operator text, TestOperatorTextNamesNoCommandWithoutActionOrShellRow,
// when a file it reads changes, and before go-test, so that a command with no
// action and no row is reported first. The guard is a test of
// flai/internal/serve, and go-test runs the changed packages alone (ADR-0411),
// so a file added to flai/cmd passed four close-outs and the validating lane
// sent the story back; a change to the shell list ran no Go test at all. A file
// the guard passes over does not select the tier. Not gated under -short, so
// that make test catches a manifest that drops the tier.
func TestRepositoryCloseOutRunsTheOperatorTextGuardWhenAFileItReadsChanges(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	w, err := workflow.Load(root, "design")
	if err != nil {
		t.Fatal(err)
	}
	// on two cores, as every Go test of a close-out (S-1085)
	want := []string{"env", "GOMAXPROCS=2", "go", "test", "-json", "-p", "1", "-short", "-count=1", "-timeout", "5m", "-run", "^TestOperatorText", "./internal/serve"}
	selects := map[string]bool{
		"flai/cmd/preference.go":                      true,
		"flai/internal/serve/serve.go":                true,
		"flai/internal/hostapi/hostapi.go":            true,
		"flai/cmd/suites_e2e_test.go":                 false,
		"flai/internal/serve/operator_text_test.go":   false,
		"flai/internal/verify/story.go":               false,
		"flaiover/src/routes/+page.svelte":            false,
		"docs/users/flai.md":                          false,
		"docs/operators/runbooks/change-the-board.md": false,
	}
	for _, doc := range operatorTextDocuments {
		selects[doc] = true
	}
	for changed, selected := range selects {
		if _, err := os.Stat(filepath.Join(root, changed)); err != nil {
			t.Fatalf("%s: %v; name another file of its kind", changed, err)
		}
		for _, state := range []string{"in-progress", "review"} {
			text, goTest := -1, -1
			var got []string
			for i, s := range SelectStorySuites(os.DirFS(root), tiers, []string{changed}, NeededSuites(*w, state)) {
				switch s.Tier.Name {
				case "operator-text":
					text, got = i, s.Argv
				case "go-test":
					goTest = i
				}
			}
			if !selected {
				if text >= 0 {
					t.Errorf("%s: the close-out in %s runs operator-text, want it left out: the guard does not read the file", changed, state)
				}
				continue
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s: the close-out in %s runs operator-text as %q, want %q", changed, state, got, want)
			}
			if isGo := strings.HasSuffix(changed, ".go"); isGo != (goTest >= 0) || isGo && text > goTest {
				t.Errorf("%s: the close-out in %s has operator-text at %d and go-test at %d, want go-test for a Go file alone, and after", changed, state, text, goTest)
			}
		}
	}
}

// I-0555: go test passes when -run matches no test, so the guard renamed or
// moved to another package would leave the operator-text tier passing and
// checking nothing.
func TestTheOperatorTextTierNamesTheGuard(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	const guard = "TestOperatorTextNamesNoCommandWithoutActionOrShellRow"
	file := filepath.Join("internal", "serve", "operator_text_test.go")
	if named := testsATierNames(t, root, tiers, "operator-text", file); !slices.Contains(named, guard) {
		t.Errorf("operator-text's -run matches %q in %s, want %s among them: go test passes when it matches none", named, file, guard)
	}
}

// I-0555: this repository's manifest has flai test run the guard of the
// dashboard's text, no-host-commands.test.ts, when a page, a source, the shell
// list, or the flai reference changes. The test reads them from disk and
// imports none, so the vitest tier, which runs vitest related on the changed
// files, never selected it. A file the guard passes over does not select the
// tier. Not gated under -short, so that make test catches a manifest that
// drops the tier.
func TestRepositoryManifestRunsTheDashboardTextGuardWhenAFileItReadsChanges(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"../scripts/flaiover-unit.sh", "run", "--reporter=json", "src/lib/no-host-commands.test.ts"}
	selects := map[string]bool{
		"flaiover/src/lib/no-host-commands.test.ts": false,
		"flaiover/src/routes/+page.svelte":          true,
		"flaiover/src/lib/age.ts":                   true,
		"flaiover/src/lib/board.fixture.ts":         false,
		"flaiover/src/lib/server/testing.ts":        false,
		"flaiover/package.json":                     false,
		"flai/cmd/preference.go":                    false,
		"docs/users/flai.md":                        false,
	}
	for _, doc := range operatorTextDocuments {
		selects[doc] = true
	}
	for changed, selected := range selects {
		if _, err := os.Stat(filepath.Join(root, changed)); err != nil {
			t.Fatalf("%s: %v; name another file of its kind", changed, err)
		}
		var got []string
		for _, s := range Select(os.DirFS(root), tiers, []string{changed}, false) {
			if s.Tier.Name == "no-host-commands" {
				got = s.Argv
			}
		}
		if !selected {
			if got != nil {
				t.Errorf("%s: selects no-host-commands, running %q; want it left out: the guard does not read the file", changed, got)
			}
			continue
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: no-host-commands runs %q, want %q", changed, got, want)
		}
	}
}

// I-0555: under --all each guard runs once, in the tier that runs every test
// of its sub-project.
func TestTheWholeSuitesCoverTheOperatorTextGuards(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, s := range Select(os.DirFS(root), tiers, nil, true) {
		if s.Tier.Name == "operator-text" || s.Tier.Name == "no-host-commands" {
			got[s.Tier.Name] = s.CoveredBy
		}
	}
	if want := map[string]string{"operator-text": "integration", "no-host-commands": "flaiover"}; !reflect.DeepEqual(got, want) {
		t.Errorf("under --all the guards are covered as %v, want %v", got, want)
	}
}

// I-0322: this repository's manifest has flai test run design-routes.test.ts
// when the dashboard's design or a route changes. The test reads
// design/system/flaiover-dashboard.md and the routes folder from disk and
// imports neither, so the vitest tier, which runs vitest related on the
// changed files, never selected it: a change to the design alone selected only
// the markdown tier, and a row naming a route flaiover lacks first failed
// under --all or in the merge queue's batch. Under --all the flaiover tier
// covers it. Not gated under -short, so that make test catches a manifest that
// drops the tier.
func TestRepositoryManifestChecksTheDashboardDesignsRoutesWhenEitherChanges(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"../scripts/flaiover-unit.sh", "run", "--reporter=json", "src/lib/server/design-routes.test.ts"}
	for _, changed := range []string{"design/system/flaiover-dashboard.md", "flaiover/src/routes/+layout.svelte"} {
		if _, err := os.Stat(filepath.Join(root, changed)); err != nil {
			t.Fatalf("%s: %v; name another file the tier selects", changed, err)
		}
		var got []string
		ok := false
		for _, s := range Select(os.DirFS(root), tiers, []string{changed}, false) {
			if s.Tier.Name == "design-routes" {
				got, ok = s.Argv, true
			}
		}
		if !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: design-routes runs %q (selected %v), want %q", changed, got, ok, want)
		}
	}
	covered := ""
	for _, s := range Select(os.DirFS(root), tiers, nil, true) {
		if s.Tier.Name == "design-routes" {
			covered = s.CoveredBy
		}
	}
	if covered != "flaiover" {
		t.Errorf("under --all design-routes is covered by %q, want the flaiover tier, which runs every flaiover test", covered)
	}
}

// S-0548: this repository's go-test tier runs the changed packages' tests
// with -short, reversing I-0201's choice. The tests that skip under -short,
// those that need real git or the monorepo, are the integration tier's own;
// among them the four that check, lint, and prime the whole monorepo
// (TestMonorepoIsClean, TestRepositoryLintsClean, TestPrimeOnThisRepository,
// TestPrimeComesInPartsOnThisRepository) took minutes under -race in every
// close-out that touched their packages and test the repository, not the
// change. The integration tier runs scripts/integration.sh, without -short,
// so they all still run in the validating lane. go-test skips the paid
// gateway tests, as integration.sh does, and names its timeout. It runs the
// changed packages alone, not those that import them, whose tests the lane
// runs (S-1085, ADR-0411). Not gated under -short, so that make test catches a
// manifest that changes either.
func TestRepositoryManifestRunsChangedGoPackagesShortAndIntegrationWhole(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range Select(os.DirFS(root), tiers, []string{"flai/internal/verify/select.go"}, false) {
		if s.Tier.Name == "go-test" {
			got = s.Argv
		}
	}
	// one package at a time, every go process on two threads of Go code, and
	// no race detector, so that close-outs at once do not saturate the host:
	// two cores (S-0722, S-1085); and none of the host's git identity, as a CI runner has none (I-0558)
	flags := []string{"../scripts/no-git-identity.sh", "env", "GOMAXPROCS=2", "go", "test", "-json", "-p", "1", "-short", "-count=1", "-timeout", "10m", "-skip", "^TestGateway"}
	// verify alone: the tests of cmd, which imports it, run in the lane
	if want := slices.Concat(flags, []string{"./internal/verify"}); !reflect.DeepEqual(got, want) {
		t.Fatalf("go-test runs %q, want %q", got, want)
	}
	var integration []string
	for _, s := range Select(os.DirFS(root), tiers, []string{"flai/internal/verify/select.go"}, true) {
		if s.Tier.Name == "integration" {
			integration = s.Argv
		}
	}
	if want := []string{"../scripts/integration.sh", "-json"}; !reflect.DeepEqual(integration, want) {
		t.Errorf("integration runs %q, want %q, which runs go test without -short", integration, want)
	}
}

// goTestLine is a script's line that runs go test, the word go then test, and
// throughGuard one that runs it through no-git-identity.sh.
var (
	goTestLine   = regexp.MustCompile(`(^|[\s"'/])go\s+test(\s|$)`)
	throughGuard = regexp.MustCompile(`/scripts/no-git-identity\.sh"?\s+go\s+test(\s|$)`)
)

// I-0558: three tests committed in scratch repositories with no git identity
// of their own and passed on the host, whose ~/.gitconfig names a user, while
// every CI run failed on them, as a runner has none. So each place the host
// runs the Go tests runs go test through scripts/no-git-identity.sh, which
// gives git none of the host's identity: the go-test tier in
// system-flow.yaml, which calls go test itself, and each go test of
// integration.sh, which the integration-changed, integration, and race tiers
// and flai-test.sh run,
// and of test.sh, which make test runs. Not gated under -short, so that make
// test catches a tier or a script that runs go test with the host's identity
// again.
func TestTheHostsGoTestsRunWithNoGitIdentity(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	var goTest []string
	for _, tier := range tiers {
		switch tier.Name {
		case "go-test":
			goTest = tier.Command
		case "integration-changed", "integration", "race":
			if tier.Command[0] != "../scripts/integration.sh" {
				t.Errorf("the %s tier runs %q, want go test through ../scripts/integration.sh, whose runs all drop the host's identity", tier.Name, tier.Command)
			}
		}
	}
	if len(goTest) == 0 || goTest[0] != "../scripts/no-git-identity.sh" || !slices.Contains(goTest, "test") {
		t.Errorf("the go-test tier runs %q, want go test through ../scripts/no-git-identity.sh", goTest)
	}
	for _, script := range []string{"integration.sh", "test.sh"} {
		data, err := os.ReadFile(filepath.Join(root, "scripts", script))
		if err != nil {
			t.Fatal(err)
		}
		runs := 0
		for n, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "echo ") || !goTestLine.MatchString(line) {
				continue
			}
			runs++
			if !throughGuard.MatchString(line) {
				t.Errorf("scripts/%s:%d runs %q, want go test through \"$ROOT/scripts/no-git-identity.sh\"", script, n+1, line)
			}
		}
		if runs == 0 {
			t.Errorf("scripts/%s runs no go test; want each of its go test runs through no-git-identity.sh", script)
		}
	}
}

// S-1078, S-1085: which Go and smoke tiers this repository's manifest and
// workflow file run for a story. Its close-out, in progress and in review,
// runs go-test, under -short, for the changed Go packages alone, a package
// whose embedded file changed included, and no importer, nor any integration tier:
// neither the scoped integration-changed nor integration, nor smoke. The
// validating lane's runs name integration and smoke, each whole, for a story
// that changes flai/ or template/ (I-0270) or a script they run. A story that
// changes only documents runs none of them in either. Not gated under -short,
// so that make test catches a manifest or a board that changes it.
func TestRepositoryRunsIntegrationAndSmokeWholeInTheLaneAlone(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	w, err := workflow.Load(root, "design")
	if err != nil {
		t.Fatal(err)
	}
	lane, ok := w.Lane(workflow.TypeStory)
	if !ok {
		t.Fatal("this repository's workflow file has no validating lane")
	}
	runs := w.StateRuns(lane.State)
	if runs == nil || runs.Suites == nil {
		t.Fatalf("the lane %s runs no suites", lane.State)
	}
	watched := []string{"go-test", "integration-changed", "integration", "smoke"}
	const whole = "../scripts/integration.sh -json"
	for _, tc := range []struct {
		changed string
		// pkg is the package the close-out's go-test runs, "" when it does not
		// run; cmd imports each
		pkg  string
		lane []string
	}{
		{"flai/internal/verify/select.go", "./internal/verify", []string{whole, "scripts/smoke.sh"}},
		{"flai/internal/workflow/baseline/board.md", "./internal/workflow", []string{whole, "scripts/smoke.sh"}},
		{"template/root/design/conventions/code-quality.md", "", []string{whole, "scripts/smoke.sh"}},
		{"scripts/integration.sh", "", []string{whole, "scripts/smoke.sh"}},
		{"docs/users/flai.md", "", nil},
	} {
		if _, err := os.Stat(filepath.Join(root, tc.changed)); err != nil {
			t.Fatalf("%s: %v; name another file there", tc.changed, err)
		}
		paths := []string{tc.changed}
		for _, state := range []string{"in-progress", lane.Approve} {
			var got []string
			for _, s := range SelectStorySuites(os.DirFS(root), tiers, paths, NeededSuites(*w, state)) {
				switch {
				case !slices.Contains(watched, s.Tier.Name):
				case s.Tier.Name == "go-test" && s.CoveredBy == "" && tc.pkg != "":
					got = s.Argv
				default:
					t.Errorf("%s: the close-out in %s runs %s, %q", tc.changed, state, s.Tier.Name, s.Argv)
				}
			}
			if tc.pkg == "" {
				continue
			}
			pkgs := slices.DeleteFunc(slices.Clone(got), func(arg string) bool { return !strings.HasPrefix(arg, "./") })
			if !slices.Contains(got, "-short") || !slices.Equal(pkgs, []string{tc.pkg}) {
				t.Errorf("%s: the close-out in %s runs go-test as %q, want it under -short for %s alone", tc.changed, state, got, tc.pkg)
			}
		}
		var inLane []string
		for _, s := range SelectStorySuites(os.DirFS(root), tiers, paths, runs.Suites.Names) {
			inLane = append(inLane, strings.Join(s.Argv, " "))
		}
		if !slices.Equal(inLane, tc.lane) {
			t.Errorf("%s: the lane runs %q, want %q", tc.changed, inLane, tc.lane)
		}
	}
}

// S-1078: flai test on this repository's Go paths runs the scoped tier only
// when its suite is named, for those packages, and --all runs the whole
// integration tier in its place.
func TestRepositoryRunsAPackagesRealGitTestsWhenTheScopedSuiteIsNamed(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{"flai/internal/taskdone"}
	fsys := os.DirFS(root)
	files, err := Resolve(fsys, paths)
	if err != nil {
		t.Fatal(err)
	}
	got := SelectSuite(fsys, tiers, files, false, "integration-changed")
	if len(got) != 1 || strings.Join(got[0].Argv[:3], " ") != "../scripts/integration.sh --packages -json" || !slices.Contains(got[0].Argv, "./internal/taskdone") {
		t.Errorf("the suite integration-changed on %s runs %+v, want its packages through integration.sh --packages", paths, got)
	}
	for _, s := range Select(fsys, tiers, files, false) {
		if s.Tier.Name == "integration-changed" {
			t.Errorf("flai test %s runs integration-changed with no suite named", paths)
		}
	}
	for _, s := range Select(fsys, tiers, nil, true) {
		if s.Tier.Name == "integration-changed" && s.CoveredBy != "integration" {
			t.Errorf("--all runs integration-changed beside the whole suite, covered by %q", s.CoveredBy)
		}
	}
}

// S-0722: the race detector runs in this repository's race tier alone, the
// full suite under -race on every core, and only by name, flai test race, as
// the gateway tier does: no close-out, --all run, or batch runs it unasked.
// Not gated under -short, so that make test catches a manifest that changes it.
func TestRepositoryManifestRunsTheRaceDetectorOnlyByName(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	s, ok := SelectTier(tiers, "race")
	if !ok || !s.Tier.Manual || s.Tier.Queue || strings.Join(s.Argv, " ") != "../scripts/integration.sh --race -json" {
		t.Fatalf("the race tier: %+v %v", s, ok)
	}
	paths := []string{"scripts/integration.sh", "flai/internal/verify/select.go"}
	runs := map[string][]Selected{
		"paths": Select(os.DirFS(root), tiers, paths, false),
		"all":   Select(os.DirFS(root), tiers, nil, true),
		"story": SelectStory(os.DirFS(root), tiers, paths),
	}
	for name, run := range runs {
		for _, sel := range run {
			if sel.Tier.Name == "race" {
				t.Errorf("a %s run selects the race tier", name)
			}
			if slices.Contains(sel.Argv, "-race") || slices.Contains(sel.Argv, "--race") {
				t.Errorf("a %s run's tier %s runs %q, with the race detector", name, sel.Tier.Name, sel.Argv)
			}
		}
	}
}

// I-0199: a change to a script runs ShellCheck on it, and each script test
// under scripts/ is run, in flai verify and the merge queue's batch, by a tier
// that both selects it and runs it from its command, directly or through the
// scripts that command runs. S-0481 changed scripts/flaiover-install.sh and
// added scripts/flaiover-install-test.sh, and no tier ran the test. Not gated
// under -short, so that make test catches a manifest, or a script test added
// later, that opens the gap again.
func TestRepositoryManifestRunsScriptTestsForScriptChanges(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "system-flow.yaml")); err != nil {
		t.Skip("monorepo not present")
	}
	tiers, err := CheckoutTiers(root)
	if err != nil {
		t.Fatal(err)
	}
	fsys := os.DirFS(root)
	got := map[string][]string{}
	for _, s := range SelectStory(fsys, tiers, []string{"scripts/flaiover-install.sh", "scripts/flaiover-install-test.sh"}) {
		got[s.Tier.Name] = s.Argv
	}
	if want := []string{"scripts/shellcheck.sh", "scripts/flaiover-install-test.sh", "scripts/flaiover-install.sh"}; !reflect.DeepEqual(got["shellcheck"], want) {
		t.Errorf("shellcheck runs %q, want %q", got["shellcheck"], want)
	}
	if _, ok := got["flaiover"]; !ok {
		t.Errorf("S-0481's change selects %v, want the flaiover tier, which runs scripts/flaiover-install-test.sh", slices.Sorted(maps.Keys(got)))
	}

	// The scripts named *-test.sh that no tier runs, each with its reason.
	notRun := map[string]string{
		"scripts/install-published-test.sh": "needs the network and a token; CI's install-published.yml runs it",
		"scripts/flai-test.sh":              "runs every tier, as make flai-test; it tests no script",
	}
	tests, err := filepath.Glob(filepath.Join(root, "scripts", "*-test.sh"))
	if err != nil || len(tests) == 0 {
		t.Fatalf("no scripts/*-test.sh under %s: %v", root, err)
	}
	for _, abs := range tests {
		p := "scripts/" + filepath.Base(abs)
		if _, ok := notRun[p]; ok {
			continue
		}
		var by []string
		for _, s := range SelectStory(fsys, tiers, []string{p}) {
			if s.Tier.Name != "shellcheck" && scriptsRun(t, root, s.Argv)[p] {
				by = append(by, s.Tier.Name)
			}
		}
		if len(by) == 0 {
			t.Errorf("%s: no tier both selects it and runs it; add it to the paths of the tier whose command runs it in system-flow.yaml (I-0199)", p)
		}
	}
}

// scriptName finds the scripts a command or a script names, by base name.
var scriptName = regexp.MustCompile(`[A-Za-z0-9_.-]+\.sh\b`)

// scriptsRun are the scripts/*.sh that argv runs: those it names, and those
// each of them names outside a comment, followed in turn.
func scriptsRun(t *testing.T, root string, argv []string) map[string]bool {
	t.Helper()
	seen := map[string]bool{}
	var queue []string
	add := func(text string) {
		for _, name := range scriptName.FindAllString(text, -1) {
			p := "scripts/" + name
			if _, err := os.Stat(filepath.Join(root, p)); err == nil && !seen[p] {
				seen[p] = true
				queue = append(queue, p)
			}
		}
	}
	add(strings.Join(argv, " "))
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		data, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.Lines(string(data)) {
			if !strings.HasPrefix(strings.TrimSpace(line), "#") {
				add(line)
			}
		}
	}
	return seen
}

// scopedTiers are a tier for paths, all_only ones whose command holds a
// placeholder, with paths and with none, and all_only ones that hold none,
// the first of which covers the scoped one.
var scopedTiers = []Tier{
	{Name: "go-test", Suite: "behavior", Dir: "mod", Paths: []string{"mod/**/*.go"}, Command: []string{"go", "test", "-short", "{importers}"}},
	{Name: "changed", Suite: "scoped", AllOnly: true, Dir: "mod", Paths: []string{"mod/**", "notes/**"}, Command: []string{"full.sh", "{importers}"}, Covers: []string{"go-test"}},
	{Name: "integration", Suite: "slow", AllOnly: true, Dir: "mod", Paths: []string{"mod/**"}, Command: []string{"full.sh", "./..."}, Covers: []string{"changed"}},
	{Name: "always", Suite: "slow", AllOnly: true, Dir: "mod", Command: []string{"always.sh", "{packages}"}},
	{Name: "smoke", Suite: "slow", AllOnly: true, Command: []string{"smoke.sh"}},
}

// S-1078: an all_only tier that gives paths and whose command holds a
// placeholder runs for the paths in a story's selection and in a run that
// names its suite, is left out of both when they hold no package and of a
// run for paths that names no suite, and runs whole with all and by its
// name; an all_only tier with no placeholder, or with no paths, runs whole.
func TestAnAllOnlyTierWithAPlaceholderRunsForThePaths(t *testing.T) {
	t.Parallel()
	fsys := moduleFS()
	fsys["notes/n.txt"] = &fstest.MapFile{}
	change, notes := []string{"mod/b/b.go"}, []string{"notes/n.txt"}
	byName, _ := SelectTier(scopedTiers, "changed")
	fast := []string{"behavior", "scoped"}
	for _, tc := range []struct {
		name string
		got  []Selected
		want []string // name and argv, joined, and what covers it
	}{
		{"a story's selection for the suites named", SelectStorySuites(fsys, scopedTiers, change, fast),
			[]string{"go-test go test -short ./b ./c covered by changed", "changed full.sh ./b ./c"}},
		{"a story's selection for every suite", SelectStory(fsys, scopedTiers, change),
			[]string{"go-test go test -short ./b ./c covered by integration", "changed full.sh ./b ./c covered by integration", "integration full.sh ./...", "always always.sh ./...", "smoke smoke.sh"}},
		{"a story whose paths hold no package", SelectStorySuites(fsys, scopedTiers, notes, fast), nil},
		{"the suite named, with paths", SelectSuite(fsys, scopedTiers, change, false, "scoped"), []string{"changed full.sh ./b ./c"}},
		{"the suite named, with paths that hold no package", SelectSuite(fsys, scopedTiers, notes, false, "scoped"), nil},
		{"a suite of whole tiers named, with paths", SelectSuite(fsys, scopedTiers, change, false, "slow"), nil},
		{"paths and no suite", Select(fsys, scopedTiers, change, false), []string{"go-test go test -short ./b ./c"}},
		{"the suite named, with all", SelectSuite(fsys, scopedTiers, change, true, "scoped"), []string{"changed full.sh ./..."}},
		{"all", Select(fsys, scopedTiers, change, true),
			[]string{"go-test go test -short ./... covered by integration", "changed full.sh ./... covered by integration", "integration full.sh ./...", "always always.sh ./...", "smoke smoke.sh"}},
		{"by its name", []Selected{byName}, []string{"changed full.sh ./..."}},
	} {
		var got []string
		for _, s := range tc.got {
			line := s.Tier.Name + " " + strings.Join(s.Argv, " ")
			if s.CoveredBy != "" {
				line += " covered by " + s.CoveredBy
			}
			got = append(got, line)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: selected %q, want %q", tc.name, got, tc.want)
		}
	}
}

// S-1078: the main branch's new paths send a scoped tier a report ran back
// only when they select it, as a story's own paths do: a Go package's do,
// and a path that holds none does not.
func TestStaleTiersNamesAScopedTierOnlyForPathsThatSelectIt(t *testing.T) {
	t.Parallel()
	fsys := moduleFS()
	fsys["notes/n.txt"] = &fstest.MapFile{}
	rep := Report{Steps: []Step{
		{Name: "go-test", Tier: true, State: Skipped, CoveredBy: "changed"},
		{Name: "changed", Tier: true, State: Passed},
	}}
	for _, tc := range []struct {
		main string
		want []string
	}{
		{"mod/a/a.go", []string{"changed"}},
		{"notes/n.txt", nil},
		{"docs/x.md", nil},
	} {
		if got := StaleTiers(fsys, scopedTiers, rep, []string{tc.main}); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("main's %s sends back %q, want %q", tc.main, got, tc.want)
		}
	}
}

// I-0128: a tier whose command holds {importers} runs on the changed
// packages and every package of their module that imports them, where
// {packages} names the changed ones only; with all, on ./...; with no
// go.mod, on what {packages} names.
func TestSelectFillsImportersWithTheModulesImporters(t *testing.T) {
	tiers := []Tier{
		{Name: "vet", Dir: "mod", Paths: []string{"mod/**"}, Command: []string{"go", "vet", "{importers}"}},
		{Name: "go-test", Dir: "mod", Paths: []string{"mod/**"}, Command: []string{"go", "test", "{packages}"}},
		{Name: "loose", Dir: "loose", Paths: []string{"loose/**"}, Command: []string{"go", "vet", "{importers}"}},
		{Name: "integration", AllOnly: true, Dir: "mod", Paths: []string{"mod/**"}, Command: []string{"go", "test", "{importers}"}},
	}
	fsys := moduleFS()
	fsys["loose/p/p.go"] = &fstest.MapFile{Data: []byte("package p\n")}
	fsys["loose/q/q.go"] = &fstest.MapFile{Data: []byte("package q\n\nimport \"example.com/loose/p\"\n")}
	fsys["loose/notes/n.txt"] = &fstest.MapFile{}
	for _, tc := range []struct {
		name string
		got  []Selected
		want []string // name and argv, joined
	}{
		{name: "Select for a change to a", got: Select(fsys, tiers, []string{"mod/a/a.go"}, false),
			want: []string{"vet go vet ./a ./b ./c ./d", "go-test go test ./a"}},
		{name: "Select for changes to c and the root", got: Select(fsys, tiers, []string{"mod/c/c.go", "mod/go.mod"}, false),
			want: []string{"vet go vet . ./c ./root", "go-test go test . ./c"}},
		{name: "SelectStory for a change to a", got: SelectStory(fsys, tiers, []string{"mod/a/a.go"}),
			want: []string{"vet go vet ./a ./b ./c ./d", "go-test go test ./a", "integration go test ./a ./b ./c ./d"}},
		{name: "Select with all", got: Select(fsys, tiers, nil, true),
			want: []string{"vet go vet ./...", "go-test go test ./...", "loose go vet ./...", "integration go test ./..."}},
		{name: "no go.mod gives the packages", got: Select(fsys, tiers, []string{"loose/p/p.go"}, false),
			want: []string{"loose go vet ./p"}},
		{name: "no package leaves the tier out", got: Select(fsys, tiers, []string{"loose/notes/n.txt"}, false)},
	} {
		var got []string
		for _, s := range tc.got {
			got = append(got, s.Tier.Name+" "+strings.Join(s.Argv, " "))
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: selected %q, want %q", tc.name, got, tc.want)
		}
	}
}
