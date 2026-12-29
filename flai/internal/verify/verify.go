// Package verify runs a project's test and lint tiers for the paths a change
// touches and answers pass or the first failures as findings (S-0273). A
// tier is one command: the paths it is for, where it runs, and the format of
// its output. The tiers that select the paths run in list order, cheapest
// first, and the run stops at the first that fails; its output is parsed
// into a few findings, never handed back whole. flai test, the MCP tool
// test, and the host method test.run share it. Verify runs a story's
// close-out checks before the tiers its branch selects, as one report
// (S-0270).
package verify

import (
	"context"
	"io/fs"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// DefaultMax is how many findings a run reports when Max is not set.
const DefaultMax = 5

// The formats a tier's output can be parsed as.
const (
	FormatGoTestJSON   = manifest.FormatGoTestJSON
	FormatVitestJSON   = manifest.FormatVitestJSON
	FormatGolangciJSON = manifest.FormatGolangciJSON
	FormatGofmtList    = manifest.FormatGofmtList
	FormatPlain        = manifest.FormatPlain
)

// Tier is one command a project runs to test or lint the paths it selects.
type Tier struct {
	// Name names the tier in the answer, such as go-test.
	Name string `json:"name"`
	// Command is the argv run; an argument that is wholly {packages},
	// {importers}, or {files} stands for the Go packages the paths select,
	// those and the packages of their module that import them, or the files.
	Command []string `json:"command"`
	// Dir is where the command runs, relative to the checkout's root, ""
	// for the root itself. The placeholders are filled relative to it.
	Dir string `json:"dir,omitempty"`
	// Paths are globs relative to the root of the files the tier is for: **
	// is zero or more whole segments, * any characters within one, and a
	// pattern with no glob character is the path and everything below it.
	// A pattern beginning with ! excludes what it matches.
	Paths []string `json:"paths,omitempty"`
	// Format says how to read the command's output when it fails: one of
	// the Format constants, "" for plain.
	Format string `json:"format,omitempty"`
	// Suite is the suite the tier gives, which a run for one suite selects
	// it by; "" is the suite of its own name, which SuiteOrName gives
	// (ADR-0312). The default is not written here, so that the fingerprint
	// of a project's tiers that give no suite stays what it was.
	Suite string `json:"suite,omitempty"`
	// AllOnly keeps the tier out of a run for paths: it runs with all the
	// tiers, by its name, and in a story's close-out. With Paths and a
	// placeholder in Command it also runs for paths when its suite is named,
	// and a close-out runs it for the story's paths rather than whole
	// (S-1078).
	AllOnly bool `json:"all_only,omitempty"`
	// AllCommand is the argv run when every tier runs; without it Command
	// runs with {packages} and {importers} as ./... and {files} as the
	// directory itself.
	AllCommand []string `json:"all_command,omitempty"`
	// FixCommand is the argv Fix runs, with the placeholders Command takes,
	// to rewrite the files the tier's paths select in place before they are
	// committed; none means the tier fixes nothing.
	FixCommand []string `json:"fix_command,omitempty"`
	// Covers names the tiers this one runs everything of: when it is
	// selected with them, they are skipped rather than run (S-0342).
	Covers []string `json:"covers,omitempty"`
	// Queue leaves the tier to the merge queue's batch while the queue runs
	// (S-0405).
	Queue bool `json:"queue,omitempty"`
	// Manual keeps the tier out of every run but one that names it, as
	// SelectTier chooses it (S-0548).
	Manual bool `json:"manual,omitempty"`
	// When are path patterns, in the language of Paths, that, while the
	// merge queue can batch, have a story's close-out run a Queue tier
	// rather than leave it to the batch (S-0547).
	When []string `json:"when,omitempty"`
	// Parallel lets the tier start once the tiers before it that are not
	// Parallel have ended, beside the Parallel ones before it (S-0610).
	Parallel bool `json:"parallel,omitempty"`
}

// Finding is one failure a tier's output names.
type Finding struct {
	// Name is the failing test's or check's name, or the linter's.
	Name string `json:"name,omitempty"`
	// Path is the file, relative to the checkout's root where the output
	// says enough to make it so.
	Path string `json:"path,omitempty"`
	// Line is the line in Path, 0 when the output gives none.
	Line int `json:"line,omitempty"`
	// Message is what the output says went wrong.
	Message string `json:"message,omitempty"`
}

// State is where a tier got to in a run.
type State string

// The states of a tier in a run. Reused is a story's tier that passed in its
// last run at the same head, base, and tiers, and was not run again (S-0341).
// Skipped is a tier that a tier selected with it covers (S-0342). Queued is
// a story's tier marked Queue that it left to the merge queue's batch, which
// runs it, while the queue can batch (ADR-0174).
const (
	Passed     State = "passed"
	Failed     State = "failed"
	NotReached State = "not-reached"
	Reused     State = "reused"
	Skipped    State = "skipped"
	Queued     State = "queued"
)

// TierResult is what one tier did in a run.
type TierResult struct {
	Name    string   `json:"name"`
	Command []string `json:"command"`
	Dir     string   `json:"dir,omitempty"`
	State   State    `json:"state"`
	// ExitCode is the command's exit status; nil when it did not run or
	// could not start.
	ExitCode   *int      `json:"exit_code,omitempty"`
	DurationMS int64     `json:"duration_ms"`
	Duration   string    `json:"duration,omitempty"`
	Findings   []Finding `json:"findings,omitempty"`
	// Omitted counts the findings past the run's cap.
	Omitted int `json:"omitted,omitempty"`
	// CoveredBy names the tier that covers a skipped one.
	CoveredBy string `json:"covered_by,omitempty"`
	// Log is the file holding the tier's whole output, as RunOptions.LogDir
	// names its folder; empty when none was written.
	Log string `json:"log,omitempty"`
}

// Result is the answer to a run: pass, or the tier that failed and why.
type Result struct {
	Passed bool `json:"passed"`
	// Paths are the root-relative files the tiers were selected for; none
	// when every tier ran.
	Paths []string     `json:"paths,omitempty"`
	Tiers []TierResult `json:"tiers"`
	// At is the point outside an item's moves the run was for, such as ci,
	// as flai test --at names it; "" for any other run (ADR-0312 §6).
	At string `json:"at,omitempty"`
	// Suites are the suites a run At ran, as the workflow names them: their
	// names, or all for every one.
	Suites []string `json:"suites,omitempty"`
}

// RunOptions are what a run needs beyond the tiers it runs.
type RunOptions struct {
	// Max caps the findings across the run; 0 or less is DefaultMax.
	Max int
	// FS is the checkout, read for go.mod; nil is the checkout on disk.
	FS fs.FS
	// Proc runs the commands; nil is OS.
	Proc Proc
	// Now is the clock that times each tier; nil is time.Now.
	Now func() time.Time
	// Env are KEY=value entries added to the environment each tier's
	// command inherits, as Verify adds CLOSE_OUT_STORY.
	Env []string
	// LogDir is the folder each tier that runs writes its whole output to,
	// as <tier>.log; relative to the run's root, or absolute. Empty writes
	// nothing.
	LogDir string
	// TierStarted is called with a tier's name as its command starts, and
	// TierEnded with its name and state as the command comes back: failed,
	// passed, or not reached for one stopped, or come back, after a tier
	// before it in the list failed. A tier that passed as it came back is
	// told passed though a tier before it fails later and the result lists
	// it not reached. Neither is called for a tier that does not run. Run
	// calls them one at a time, from the goroutine that called it, while
	// parallel tiers run; nil calls nothing.
	TierStarted func(tier string)
	TierEnded   func(tier string, state State)
}

// Options are what Test needs to answer for a checkout.
type Options struct {
	// Root is the checkout's root, a worktree or the main checkout.
	Root string
	// Tiers are the project's tiers, cheapest first.
	Tiers []Tier
	// Args are files or folders relative to Root; a folder stands for the
	// files below it. With none, the run is for what the checkout changed.
	Args []string
	// All runs every tier for the whole checkout, whatever Args says.
	All bool
	// Suite, when not "", runs only the tiers of that suite: those the paths
	// select, or with All every one of it but a Manual one (ADR-0312).
	Suite string
	// Suites, when not nil, runs only the tiers of these suites, as Suite
	// runs those of one; with Suite too, only Suite's tiers, and none when
	// Suites does not hold it. Nil is every suite.
	Suites []string
	// Base is the main branch the checkout's changes are counted against.
	Base string
	// Git runs git for the changed paths; nil is execx.System.
	Git execx.Runner
	RunOptions
}

// Test answers whether the checkout passes the tiers its paths select: the
// paths Args names, or, without them, the files the checkout changed against
// Base; with All, every tier; with Suite or Suites, only those of the
// suites. It returns an error when no tier is in Suite or in one of Suites,
// when the paths cannot be read, or, with the result so far, when ctx ends
// during the run.
func Test(ctx context.Context, opts Options) (Result, error) {
	if err := CheckSuite(opts.Tiers, opts.Suite); err != nil {
		return Result{}, err
	}
	if err := CheckSuites(opts.Tiers, opts.Suites); err != nil {
		return Result{}, err
	}
	if opts.FS == nil {
		opts.FS = os.DirFS(opts.Root)
	}
	if opts.Git == nil {
		opts.Git = execx.System{}
	}
	var paths []string
	var err error
	switch {
	case opts.All:
	case len(opts.Args) > 0:
		paths, err = Resolve(opts.FS, opts.Args)
	default:
		paths, err = ChangedPaths(opts.Git, opts.Root, opts.Base)
	}
	if err != nil {
		return Result{}, err
	}
	res, err := Run(ctx, opts.Root, SelectSuites(opts.FS, opts.Tiers, paths, opts.All, runSuites(opts.Suite, opts.Suites)), opts.RunOptions)
	res.Paths = paths
	return res, err
}

// runSuites are the suites a run for suite and suites selects, as Options
// gives them: suites when suite is "", suite alone when suites is nil or
// holds it, and none when it does not.
func runSuites(suite string, suites []string) []string {
	suite = strings.TrimSpace(suite)
	switch {
	case suite == "":
		return suites
	case suites == nil || slices.ContainsFunc(suites, func(s string) bool { return strings.TrimSpace(s) == suite }):
		return []string{suite}
	}
	return []string{}
}
