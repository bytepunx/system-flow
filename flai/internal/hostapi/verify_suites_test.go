package hostapi

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/verifyrecord"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The heads verify_suites' tests verify a story at: the branch's head, and
// a commit before it.
const (
	verifySuitesHead  = "c0ffee000000000000000000000000000000beef"
	verifySuitesOlder = "0dd000000000000000000000000000000000c0de"
)

// verifySuitesTests are the manifest's tiers the tests run: gofmt and vet in
// the suite static, go-test in behavior, integration, which gives no suite,
// in its own, and race, manual, in its own too, which all leaves out.
const verifySuitesTests = `tests:
  - {name: gofmt, command: [scripts/gofmt.sh], paths: ["**/*.go"], suite: static}
  - {name: vet, command: [scripts/vet.sh], paths: ["**/*.go"], suite: static}
  - {name: go-test, command: [scripts/go-test.sh], paths: ["**/*.go"], suite: behavior}
  - {name: integration, command: [scripts/integration.sh], paths: ["**"]}
  - {name: race, command: [scripts/race.sh], manual: true}
`

// verifySuitesFlow is testingWorkflow with suites on its moves: the move to
// testing needs static and behavior at warn, the move on to acceptance-review
// every suite, and the acceptance behavior.
var verifySuitesFlow = strings.NewReplacer(
	"{from: in-progress, to: testing}", "{from: in-progress, to: testing, verify: {suites: [static, behavior], severity: warn}}",
	"{from: testing, to: acceptance-review, by: [agent]}", "{from: testing, to: acceptance-review, by: [agent], verify: all}",
	"effects: [accept]}", "effects: [accept], verify: [behavior]}",
).Replace(testingWorkflow)

// verifySuitesProject is harbour with verifySuitesTests in its manifest,
// running workflow text, and its story S-0001 moved on from ready to the
// states given, opened through openRepo.
func verifySuitesProject(t *testing.T, text string, states ...string) *workitem.Repo {
	t.Helper()
	p := harbour(t)
	path := filepath.Join(p.Root, "system-flow.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, verifySuitesTests...), 0o644); err != nil {
		t.Fatal(err)
	}
	withWorkflow(t, text)
	repo, err := openRepo(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	verifySuitesMove(t, repo, states...)
	return repo
}

// verifySuitesMove moves S-0001 to each of states in turn.
func verifySuitesMove(t *testing.T, repo *workitem.Repo, states ...string) {
	t.Helper()
	for i, to := range states {
		it, err := repo.Get("S-0001")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Transition(it, to, "olive", "", t0.Add(time.Duration(i+1)*time.Minute)); err != nil {
			t.Fatalf("S-0001 to %s: %v", to, err)
		}
	}
}

// verifySuitesReport is a report of S-0001 at commit from a run at ranAt of
// the tiers given, each passed unless named in failed, its suites recorded
// as SuiteRuns are, by the manifest's suites.
func verifySuitesReport(commit string, ranAt time.Time, tiers []string, failed ...string) verify.Report {
	byName := map[string]string{"gofmt": "static", "vet": "static", "go-test": "behavior"}
	suiteOf := func(name string) string { return byName[name] }
	rep := verify.Report{Story: "S-0001", Commit: commit, Base: "main", RanAt: ranAt, Passed: true, Clean: true,
		Steps: []verify.Step{{Name: "rebase", State: verify.Passed}}}
	for _, name := range tiers {
		state := verify.Passed
		for _, f := range failed {
			if f == name {
				state, rep.Passed, rep.StoppedAt = verify.Failed, false, name
			}
		}
		rep.Steps = append(rep.Steps, verify.Step{Name: name, Tier: true, State: state})
	}
	data := verifyrecord.Record{Story: rep.Story, Commit: commit, Base: rep.Base, RanAt: ranAt, Passed: rep.Passed, Clean: true}
	for _, s := range rep.Steps {
		data.Steps = append(data.Steps, verifyrecord.Step{Name: s.Name, Tier: s.Tier, State: verifyrecord.State(s.State)})
	}
	rep.SuiteRuns = verifyrecord.Group(data, suiteOf)
	return rep
}

// verifySuitesKeep keeps rep as S-0001's verdict at its commit, as a
// close-out does.
func verifySuitesKeep(t *testing.T, repo *workitem.Repo, rep verify.Report) {
	t.Helper()
	if err := verify.KeepAt(repo, rep.Commit, rep); err != nil {
		t.Fatal(err)
	}
}

// verifySuitesOfS0001 is verifySuitesOf for S-0001's report rep at head,
// failing the test on an error.
func verifySuitesOfS0001(t *testing.T, repo *workitem.Repo, rep verify.Report, head string) verifySuites {
	t.Helper()
	got, err := verifySuitesOf(repo, rep, head)
	if err != nil {
		t.Fatalf("verifySuitesOf: %v", err)
	}
	return got
}

// S-0814: on a board that renames review and adds testing, a report whose
// tiers fall in two suites answers them grouped, each with its tiers and the
// head they passed at; the move out of in-progress needs the suites its
// verify lists, at its severity; and, kept at the head, neither has failed
// to pass there.
func TestVerifySuitesGroupsTheReportsTiersAndNamesTheNextMovesSuites(t *testing.T) {
	repo := verifySuitesProject(t, verifySuitesFlow, "in-progress")
	rep := verifySuitesReport(verifySuitesHead, t0, []string{"gofmt", "vet", "go-test"})
	verifySuitesKeep(t, repo, rep)

	got := verifySuitesOfS0001(t, repo, rep, verifySuitesHead)
	wantTiers := []verifySuiteTiers{
		{Name: "static", Tiers: []string{"gofmt", "vet"}, Passed: true, At: verifySuitesHead},
		{Name: "behavior", Tiers: []string{"go-test"}, Passed: true, At: verifySuitesHead},
	}
	if !reflect.DeepEqual(got.SuiteTiers, wantTiers) {
		t.Errorf("suite tiers: %+v, want %+v", got.SuiteTiers, wantTiers)
	}
	wantNext := []verifyMoveSuites{{To: "testing", Severity: "warn", Suites: []string{"static", "behavior"}}}
	if !reflect.DeepEqual(got.Next, wantNext) {
		t.Errorf("next: %+v, want %+v", got.Next, wantNext)
	}
	if len(got.Unpassed) != 0 {
		t.Errorf("unpassed: %+v, want none: both suites passed at the head", got.Unpassed)
	}
}

// S-0814: a move whose verify gives all needs every suite of the manifest
// but the one whose every tier is manual, and the acceptance names its own
// suites with no severity, its gates judging them. A run at the head that
// passed clean holds a suite it selected no tier of as passed, as the
// verified rule does; one that failed holds neither the suite that failed
// nor one it did not run.
func TestVerifySuitesReadsAllAsTheManifestsSuitesAndJudgesThemAtTheHead(t *testing.T) {
	repo := verifySuitesProject(t, verifySuitesFlow, "in-progress", "testing")
	rep := verifySuitesReport(verifySuitesHead, t0, []string{"gofmt", "vet", "go-test"})
	verifySuitesKeep(t, repo, rep)

	got := verifySuitesOfS0001(t, repo, rep, verifySuitesHead)
	wantNext := []verifyMoveSuites{{To: "acceptance-review", Severity: "refuse", All: true, Suites: []string{"static", "behavior", "integration"}}}
	if !reflect.DeepEqual(got.Next, wantNext) {
		t.Errorf("next from testing: %+v, want %+v", got.Next, wantNext)
	}
	if len(got.Unpassed) != 0 {
		t.Errorf("unpassed: %+v, want none: integration selected no tier of a run that passed clean at the head", got.Unpassed)
	}

	failed := verifySuitesReport(verifySuitesHead, t0.Add(time.Hour), []string{"gofmt", "vet", "go-test"}, "go-test")
	verifySuitesKeep(t, repo, failed)
	got = verifySuitesOfS0001(t, repo, failed, verifySuitesHead)
	wantUnpassed := []verifySuiteUnpassed{
		{Name: "behavior", Why: verifySuiteFailed, At: verifySuitesHead},
		{Name: "integration", Why: verifySuiteNotRun},
	}
	if !reflect.DeepEqual(got.Unpassed, wantUnpassed) {
		t.Errorf("a run that failed behavior at the head: %+v, want %+v", got.Unpassed, wantUnpassed)
	}

	verifySuitesMove(t, repo, "acceptance-review")
	got = verifySuitesOfS0001(t, repo, failed, verifySuitesHead)
	wantNext = []verifyMoveSuites{{To: "shipped", Suites: []string{"behavior"}}}
	if !reflect.DeepEqual(got.Next, wantNext) {
		t.Errorf("next from acceptance-review: %+v, want %+v", got.Next, wantNext)
	}
	if want := wantUnpassed[:1]; !reflect.DeepEqual(got.Unpassed, want) {
		t.Errorf("unpassed in acceptance-review: %+v, want %+v", got.Unpassed, want)
	}
}

// S-0814: a suite whose last entry passed at a commit before the head has
// not passed at the head: where the record at the head does not settle it,
// the last report's entry says it passed at another head, and names that
// commit. Once the head moves past every run, each suite the report holds
// passed at another head, and a suite it holds no entry of was not run.
func TestVerifySuitesSaysASuiteThatPassedAtAnOlderCommitHasNotPassedAtTheHead(t *testing.T) {
	repo := verifySuitesProject(t, verifySuitesFlow, "in-progress")
	older := verifySuitesReport(verifySuitesOlder, t0, []string{"gofmt", "vet", "go-test"})
	if err := verify.SaveReport(repo, older); err != nil {
		t.Fatal(err)
	}
	atHead := verifySuitesReport(verifySuitesHead, t0.Add(time.Hour), []string{"gofmt", "vet"}, "vet")
	if err := verify.SaveReport(repo, atHead); err != nil {
		t.Fatal(err)
	}
	verifySuitesKeep(t, repo, atHead)
	last, ok, err := verify.LastReport(repo, "S-0001")
	if err != nil || !ok {
		t.Fatalf("the last report: %v, %v", ok, err)
	}

	got := verifySuitesOfS0001(t, repo, last, verifySuitesHead)
	wantTiers := []verifySuiteTiers{
		{Name: "static", Tiers: []string{"gofmt", "vet"}, Passed: false, At: verifySuitesHead},
		{Name: "behavior", Tiers: []string{"go-test"}, Passed: true, At: verifySuitesOlder},
	}
	if !reflect.DeepEqual(got.SuiteTiers, wantTiers) {
		t.Errorf("suite tiers: %+v, want %+v", got.SuiteTiers, wantTiers)
	}
	wantUnpassed := []verifySuiteUnpassed{
		{Name: "static", Why: verifySuiteFailed, At: verifySuitesHead},
		{Name: "behavior", Why: verifySuitePassedElsewhere, At: verifySuitesOlder},
	}
	if !reflect.DeepEqual(got.Unpassed, wantUnpassed) {
		t.Errorf("unpassed: %+v, want %+v", got.Unpassed, wantUnpassed)
	}

	verifySuitesMove(t, repo, "testing")
	const moved = "feed000000000000000000000000000000000000"
	passed := verifySuitesReport(verifySuitesHead, t0.Add(2*time.Hour), []string{"gofmt", "vet", "go-test"})
	got = verifySuitesOfS0001(t, repo, passed, moved)
	wantUnpassed = []verifySuiteUnpassed{
		{Name: "static", Why: verifySuitePassedElsewhere, At: verifySuitesHead},
		{Name: "behavior", Why: verifySuitePassedElsewhere, At: verifySuitesHead},
		{Name: "integration", Why: verifySuiteNotRun},
	}
	if !reflect.DeepEqual(got.Unpassed, wantUnpassed) {
		t.Errorf("the head moved past every run: %+v, want %+v", got.Unpassed, wantUnpassed)
	}

	got = verifySuitesOfS0001(t, repo, passed, "")
	for _, u := range got.Unpassed {
		if u.Why != verifySuiteHeadUnknown || u.At != "" {
			t.Errorf("a head that could not be read: %+v, want every suite head-unknown", got.Unpassed)
		}
	}
	if len(got.Unpassed) != 3 {
		t.Errorf("a head that could not be read: %+v, want static, behavior, and integration", got.Unpassed)
	}
}

// S-0814: a report written before suites were recorded has its tier steps
// grouped by the suite the manifest gives each, a tier that gives none, or
// that the manifest no longer has, as the suite of its own name; its tiers'
// commit is the report's. Kept nowhere at the head and run with changes
// uncommitted, it holds static, which passed there, as not clean, and
// behavior, which it did not run, as not run.
func TestVerifySuitesGroupsAReportFromBeforeSuitesByTheManifest(t *testing.T) {
	repo := verifySuitesProject(t, verifySuitesFlow, "in-progress")
	rep := verify.Report{Story: "S-0001", Commit: verifySuitesHead, Base: "main", RanAt: t0, Passed: true, Steps: []verify.Step{
		{Name: "rebase", State: verify.Passed},
		{Name: "gofmt", Tier: true, State: verify.Passed},
		{Name: "integration", Tier: true, State: verify.Passed},
		{Name: "docs-lint", Tier: true, State: verify.Failed},
	}}
	got := verifySuitesOfS0001(t, repo, rep, verifySuitesHead)
	want := []verifySuiteTiers{
		{Name: "static", Tiers: []string{"gofmt"}, Passed: true, At: verifySuitesHead},
		{Name: "integration", Tiers: []string{"integration"}, Passed: true, At: verifySuitesHead},
		{Name: "docs-lint", Tiers: []string{"docs-lint"}, Passed: false, At: verifySuitesHead},
	}
	if !reflect.DeepEqual(got.SuiteTiers, want) {
		t.Errorf("an old report's tiers: %+v, want %+v", got.SuiteTiers, want)
	}
	wantUnpassed := []verifySuiteUnpassed{
		{Name: "static", Why: verifySuiteNotClean, At: verifySuitesHead},
		{Name: "behavior", Why: verifySuiteNotRun},
	}
	if !reflect.DeepEqual(got.Unpassed, wantUnpassed) {
		t.Errorf("an old report, kept nowhere at the head: %+v, want %+v", got.Unpassed, wantUnpassed)
	}
}

// verifyWhenFlow is testingWorkflow whose move to testing needs every suite,
// at warn, but integration only for a story that matches flai/**
// (ADR-0359 §1).
var verifyWhenFlow = strings.NewReplacer(
	"{from: in-progress, to: testing}", `{from: in-progress, to: testing, verify: {suites: all, severity: warn, when: {integration: ["flai/**"]}}}`,
).Replace(testingWorkflow)

// verifyWhenReport is a report of S-0001 at the head of a run that changed
// paths and ran gofmt, vet, and go-test, and whose integration step is the
// one given, its suites grouped as verifySuitesReport groups them.
func verifyWhenReport(paths []string, integration verify.Step) verify.Report {
	rep := verifySuitesReport(verifySuitesHead, t0, []string{"gofmt", "vet", "go-test"})
	rep.Paths = paths
	integration.Name, integration.Tier = "integration", true
	rep.Steps = append(rep.Steps, integration)
	data := verifyrecord.Record{Story: rep.Story, Commit: rep.Commit, Base: rep.Base, RanAt: rep.RanAt, Passed: true, Clean: true}
	for _, s := range rep.Steps {
		data.Steps = append(data.Steps, verifyrecord.Step{Name: s.Name, Tier: s.Tier, State: verifyrecord.State(s.State)})
	}
	byName := map[string]string{"gofmt": "static", "vet": "static", "go-test": "behavior"}
	rep.SuiteRuns = verifyrecord.Group(data, func(name string) string { return byName[name] })
	return rep
}

// ADR-0359 §2, I-0429: the review page answers the suites under a verify's
// when. While the run found the queue able to batch, a story that changed
// only scripts/integration.sh leaves integration to the batch: the move
// names it in left and not in its suites, and it is not unpassed, at the
// head or after the head moved. One that changed flai/x.go needs it. A run
// that left nothing to the queue needs it whatever the story changed.
func TestVerifySuitesAnswerTheSuitesUnderAVerifysWhen(t *testing.T) {
	repo := verifySuitesProject(t, verifyWhenFlow, "in-progress")
	when := map[string][]string{"integration": {"flai/**"}}

	left := verifyWhenReport([]string{"scripts/integration.sh"}, verify.Step{State: verify.Queued})
	verifySuitesKeep(t, repo, left)
	got := verifySuitesOfS0001(t, repo, left, verifySuitesHead)
	wantNext := []verifyMoveSuites{{To: "testing", Severity: "warn", All: true, Suites: []string{"static", "behavior"}, When: when, Left: []string{"integration"}}}
	if !reflect.DeepEqual(got.Next, wantNext) {
		t.Errorf("scripts/integration.sh: next %+v, want %+v", got.Next, wantNext)
	}
	if len(got.Unpassed) != 0 {
		t.Errorf("scripts/integration.sh: unpassed %+v, want none", got.Unpassed)
	}
	const moved = "feed000000000000000000000000000000000000"
	got = verifySuitesOfS0001(t, repo, left, moved)
	for _, u := range got.Unpassed {
		if u.Name == "integration" {
			t.Errorf("scripts/integration.sh, the head moved: unpassed %+v, want integration left out", got.Unpassed)
		}
	}

	ran := verifyWhenReport([]string{"flai/x.go"}, verify.Step{State: verify.Passed, RanFor: "its when flai/** matches flai/x.go"})
	got = verifySuitesOfS0001(t, repo, ran, moved)
	wantNext = []verifyMoveSuites{{To: "testing", Severity: "warn", All: true, Suites: []string{"static", "behavior", "integration"}, When: when}}
	if !reflect.DeepEqual(got.Next, wantNext) {
		t.Errorf("flai/x.go: next %+v, want %+v", got.Next, wantNext)
	}
	if n := len(got.Unpassed); n != 3 || got.Unpassed[2].Name != "integration" {
		t.Errorf("flai/x.go, the head moved: unpassed %+v, want static, behavior, and integration", got.Unpassed)
	}

	off := verifyWhenReport([]string{"scripts/integration.sh"}, verify.Step{State: verify.Passed})
	got = verifySuitesOfS0001(t, repo, off, moved)
	if !reflect.DeepEqual(got.Next[0].Suites, []string{"static", "behavior", "integration"}) || got.Next[0].Left != nil {
		t.Errorf("the queue off: next %+v, want every suite needed", got.Next)
	}
}
