package hostapi

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/verifyrecord"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Why a suite the story's next moves need has not passed at its branch's
// head, as verify.status names it.
const (
	// verifySuiteNotRun says no run recorded the suite's tiers, at the head or before.
	verifySuiteNotRun = "not-run"
	// verifySuiteFailed says a tier of the suite failed or was not reached.
	verifySuiteFailed = "failed"
	// verifySuiteNotClean says its tiers passed at the head, but not in a run that
	// verified exactly it, as one begun with changes uncommitted.
	verifySuiteNotClean = "not-clean"
	// verifySuitePassedElsewhere says its tiers passed at another commit than the head.
	verifySuitePassedElsewhere = "passed-at-another-head"
	// verifySuiteHeadUnknown says the head of the story's branch could not be read.
	verifySuiteHeadUnknown = "head-unknown"
)

// verifyStatusAnswer is verify.status's answer for a story with a report:
// the report, as flai verify --last gives it, and beside it its suites
// (S-0814). An old dashboard reads the report's fields alone.
type verifyStatusAnswer struct {
	verify.Report
	verifySuites
}

// verifySuites is what the review page's verification section reads of a
// story's suites (ADR-0312 §2, §7): the report's tiers by suite, what each
// move out of the story's state needs, and the suites its close-out runs
// that have not passed at its branch's head. Each is left out when empty.
type verifySuites struct {
	SuiteTiers []verifySuiteTiers    `json:"suite_tiers,omitempty"`
	Next       []verifyMoveSuites    `json:"next,omitempty"`
	Unpassed   []verifySuiteUnpassed `json:"unpassed,omitempty"`
}

// verifySuiteTiers is one suite of the report: the tiers its last run
// selected of it, in list order, whether it passed, and the head it ran at.
type verifySuiteTiers struct {
	Name   string   `json:"name"`
	Tiers  []string `json:"tiers"`
	Passed bool     `json:"passed"`
	At     string   `json:"at,omitempty"`
}

// verifyMoveSuites is a move out of the story's state whose transition reads
// the verify record: the state it goes to, the suites it needs, all of them
// when All says its verify gives all, and the severity of its verified rule,
// empty on the acceptance, whose gates judge its suites (ADR-0312 §3). When
// are the path patterns of each suite its verify conditions, and Left those
// of them it leaves to the merge queue's batch for the story while the queue
// can batch, which Suites lacks (ADR-0359 §2).
type verifyMoveSuites struct {
	To       string              `json:"to"`
	Severity string              `json:"severity,omitempty"`
	All      bool                `json:"all,omitempty"`
	Suites   []string            `json:"suites"`
	When     map[string][]string `json:"when,omitempty"`
	Left     []string            `json:"left,omitempty"`
}

// verifySuiteUnpassed is a suite the story's close-out runs that has not
// passed at its branch's head, why, one of the verifySuite* words, and the commit
// its last entry is of, when it has one.
type verifySuiteUnpassed struct {
	Name string `json:"name"`
	Why  string `json:"why"`
	At   string `json:"at,omitempty"`
}

// verifySuitesOf is rep's suites for the story's branch at head, "" when its
// head could not be read: the report's tiers grouped by suite, a report
// written before suites were recorded grouped by the suite the manifest
// gives each tier; the moves out of the story's state that need suites, all
// read as the manifest's suites but those whose every tier is manual; and the
// suites the story's close-out runs (verify.NeededSuites) that the verify
// record does not hold as passed at head, as the verified rule reads it.
// Under a verify's when, a move and the close-out need a suite it conditions
// only for a story whose claim or the paths rep verified match one of its
// patterns, while the queue can batch as rep's run found it
// (verifyQueueBatched); otherwise it is left to the batch (ADR-0359 §2).
func verifySuitesOf(repo *workitem.Repo, rep verify.Report, head string) (verifySuites, error) {
	suiteOf := verifySuiteOfTier(repo.Manifest.Tests)
	grouped, err := verifyReportSuites(rep, suiteOf)
	if err != nil {
		return verifySuites{}, err
	}
	out := verifySuites{}
	for _, s := range grouped {
		out.SuiteTiers = append(out.SuiteTiers, verifySuiteTiers{Name: s.Name, Tiers: s.TierNames(), Passed: s.Passed, At: s.Commit})
	}
	it, err := repo.Get(rep.Story)
	if err != nil {
		return verifySuites{}, fmt.Errorf("find the suites %s's next moves need: %w; name a story of this project", rep.Story, err)
	}
	flow, every := repo.Flow(), verifyEverySuite(repo.Manifest.Tests)
	claim, batches := verify.StoryClaim(repo, it.ID), verifyQueueBatched(rep)
	out.Next = verifyNextMoves(flow, it.Status, every, claim, rep.Paths, batches)
	needed := verify.NeededSuites(flow, it.Status)
	if needed == nil {
		needed = every
	}
	left := verify.LeftSuites(flow, it.Status, claim, rep.Paths, batches)
	needed = slices.DeleteFunc(slices.Clone(needed), func(s string) bool { return slices.Contains(left, s) })
	out.Unpassed, err = verifyUnpassed(repo.CacheDir(), it.ID, head, needed, grouped, suiteOf)
	if err != nil {
		return verifySuites{}, err
	}
	return out, nil
}

// verifySuiteOfTier gives the suite of the manifest's tier of a name, "" for
// a name no tier has, for a report written before suites were recorded.
func verifySuiteOfTier(tiers []manifest.TestTier) func(string) string {
	return func(name string) string {
		for _, t := range tiers {
			if strings.TrimSpace(t.Name) == name {
				return t.SuiteOrDefault()
			}
		}
		return ""
	}
}

// verifyReportSuites are rep's suites as the verify record reads it stored:
// its SuiteRuns, or its tier steps grouped by suiteOf.
func verifyReportSuites(rep verify.Report, suiteOf func(string) string) ([]verifyrecord.Suite, error) {
	data, err := json.Marshal(rep)
	if err != nil {
		return nil, fmt.Errorf("group the tiers of %s's last verify by suite: %w", rep.Story, err)
	}
	var rec verifyrecord.Record
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, fmt.Errorf("group the tiers of %s's last verify by suite: %w", rep.Story, err)
	}
	return rec.SuitesOf(suiteOf), nil
}

// verifyEverySuite is the suites all names: those of the manifest's tiers,
// in their order, but a suite whose every tier is manual, which runs only by
// name.
func verifyEverySuite(tiers []manifest.TestTier) []string {
	run := make([]manifest.TestTier, 0, len(tiers))
	for _, t := range tiers {
		if !t.Manual {
			run = append(run, t)
		}
	}
	return verify.Suites(verify.FromManifest(run))
}

// verifyQueueBatched reports whether rep's run found the merge queue able to
// batch: it left a tier to the queue, or ran a queue tier for its when, as a
// run does only then (ADR-0174, ADR-0233). A run that did neither, the queue
// off or every tier asked for, reads as one that could not, under which every
// suite a verify names is needed.
func verifyQueueBatched(rep verify.Report) bool {
	return slices.ContainsFunc(rep.Steps, func(s verify.Step) bool {
		return s.Tier && (s.State == verify.Queued || s.RanFor != "")
	})
}

// verifyNextMoves are the moves a story in state may take whose transition
// reads the verify record, in file order: those whose verify flow gives, as
// VerifyOf reads it, and those that list verified with none, which need every
// suite; all is read as every. While batches says the merge queue can batch,
// a suite its verify's when conditions that neither claim nor a path of
// changed matches is left to the batch, named in Left and not in Suites
// (ADR-0359 §2).
func verifyNextMoves(flow workflow.Workflow, state string, every, claim, changed []string, batches bool) []verifyMoveSuites {
	var moves []verifyMoveSuites
	for _, t := range flow.From(workitem.Story, state) {
		v, refs := flow.VerifyOf(workitem.Story, t), flow.MoveRules(workitem.Story, t)
		rule := slices.IndexFunc(refs, func(r workflow.RuleRef) bool { return r.Rule == workflow.RuleVerified })
		if v == nil && rule < 0 {
			continue
		}
		suites := workflow.Suites{All: true}
		if v != nil {
			suites = v.Suites
		}
		m := verifyMoveSuites{To: t.To, All: suites.All, Suites: slices.Clone(suites.Names)}
		if suites.All {
			m.Suites = slices.Clone(every)
		}
		m.When = v.WhenOf()
		if batches {
			_, m.Left = v.Split(claim, changed)
			m.Suites = slices.DeleteFunc(m.Suites, func(s string) bool { return slices.Contains(m.Left, s) })
		}
		if rule >= 0 {
			m.Severity = refs[rule].SeverityOf()
		}
		moves = append(moves, m)
	}
	return moves
}

// verifyUnpassed are the suites of needed that the record of story in the
// project's cache folder cacheDir does not hold as passed at head, in
// needed's order, as the verified rule reads the record: a suite passes when
// its verdict at head passed, or its tiers each passed, were reused, or were
// left to the merge queue in a clean run there, or when the record's run at
// head passed clean without it, having selected none of its tiers. Where
// the record at head does not settle a suite, its entry in the last report,
// grouped, says why.
func verifyUnpassed(cacheDir, story, head string, needed []string, grouped []verifyrecord.Suite, suiteOf func(string) string) ([]verifySuiteUnpassed, error) {
	var out []verifySuiteUnpassed
	if head == "" {
		for _, name := range needed {
			out = append(out, verifySuiteUnpassed{Name: name, Why: verifySuiteHeadUnknown})
		}
		return out, nil
	}
	verdicts, atHead, err := verifyrecord.AtHead(cacheDir, story, head, suiteOf)
	if err != nil {
		return nil, err
	}
	ran := false
	if atHead {
		rec, _, err := verifyrecord.Read(verifyrecord.CommitPath(cacheDir, story, head))
		if err != nil {
			return nil, err
		}
		ran = rec.Passed && rec.Clean && rec.Commit == head
	}
	for _, name := range needed {
		i := slices.IndexFunc(verdicts, func(v verifyrecord.Verdict) bool { return v.Suite == name })
		if i >= 0 {
			switch v := verdicts[i]; {
			case v.Passed, v.AtHead && len(v.Held)+len(v.Queued) == len(v.Tiers):
			case len(v.Held) == len(v.Tiers):
				out = append(out, verifySuiteUnpassed{Name: name, Why: verifySuiteNotClean, At: head})
			default:
				out = append(out, verifySuiteUnpassed{Name: name, Why: verifySuiteFailed, At: head})
			}
			continue
		}
		if ran {
			continue
		}
		out = append(out, verifyLastEntry(grouped, name, head))
	}
	return out, nil
}

// verifyLastEntry is why the suite of that name has not passed at head, as
// the last report's entry for it, among grouped, says.
func verifyLastEntry(grouped []verifyrecord.Suite, name, head string) verifySuiteUnpassed {
	i := slices.IndexFunc(grouped, func(s verifyrecord.Suite) bool { return s.Name == name })
	if i < 0 {
		return verifySuiteUnpassed{Name: name, Why: verifySuiteNotRun}
	}
	s := grouped[i]
	switch {
	case !s.Passed:
		return verifySuiteUnpassed{Name: name, Why: verifySuiteFailed, At: s.Commit}
	case s.Commit == head:
		return verifySuiteUnpassed{Name: name, Why: verifySuiteNotClean, At: head}
	}
	return verifySuiteUnpassed{Name: name, Why: verifySuitePassedElsewhere, At: s.Commit}
}
