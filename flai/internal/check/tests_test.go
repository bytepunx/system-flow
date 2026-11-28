package check

import (
	"strings"
	"testing"
)

// S-0273: a test tier that is not valid is an error on the tests key, naming
// its index, its field, and what to write; valid tiers, and no tests key, are
// not reported.
func TestTestTiersAreChecked(t *testing.T) {
	for _, extra := range []string{
		"",
		"tests: []\n",
		"tests:\n  - name: unit\n    command: [go, test, \"{packages}\"]\n    dir: flai\n    paths: [\"flai/**\"]\n    format: go-test-json\n",
	} {
		if got := findings(t, planningProject(t, extra), "manifest.tests"); len(got) != 0 {
			t.Errorf("valid tests %q: %+v", extra, got)
		}
	}
	repo := planningProject(t, "tests:\n  - name: unit\n    command: [go, test]\n    paths: [\"flai/**\"]\n    format: junit\n")
	got := findings(t, repo, "manifest.tests")
	if len(got) != 1 {
		t.Fatalf("want one error, the format: %+v", got)
	}
	if f := got[0]; f.Level != Error || f.Path != "system-flow.yaml" || f.Line != 8 || !strings.Contains(f.Message, `tests[0].format (tier "unit") "junit" is not a format flai reads`) {
		t.Errorf("finding: %+v, want an error on line 8 naming tests[0].format", f)
	}
}

// S-0548, I-0227: a tier that runs go test with no -timeout is a warning on
// the tests key, which --strict fails on, naming the tier and saying to add
// one; a tier that names its timeout, and one that runs a script, are not.
func TestGoTestTiersWithoutATimeoutAreWarnedOf(t *testing.T) {
	for _, extra := range []string{
		"tests:\n  - name: go-test\n    command: [go, test, \"-timeout\", \"20m\", \"{packages}\"]\n    paths: [\"flai/**\"]\n",
		"tests:\n  - name: integration\n    command: [scripts/integration.sh]\n    all_only: true\n",
	} {
		if got := findings(t, planningProject(t, extra), "manifest.tests-timeout"); len(got) != 0 {
			t.Errorf("tests %q: %+v", extra, got)
		}
	}
	repo := planningProject(t, "tests:\n  - name: go-test\n    command: [go, test, \"-race\", \"{packages}\"]\n    paths: [\"flai/**\"]\n")
	got := findings(t, repo, "manifest.tests-timeout")
	if len(got) != 1 {
		t.Fatalf("want one warning: %+v", got)
	}
	if f := got[0]; f.Level != Warning || f.Path != "system-flow.yaml" || f.Line != 8 || !strings.Contains(f.Message, `tests[0].command (tier "go-test") runs go test with no -timeout`) || !strings.Contains(f.Message, `add "-timeout"`) {
		t.Errorf("finding: %+v, want a warning on line 8 naming tests[0].command and saying to add -timeout", f)
	}
	if got := findings(t, repo, "manifest.tests"); len(got) != 0 {
		t.Errorf("a tier without a timeout is valid, not an error: %+v", got)
	}
	if got[0].advisory {
		t.Errorf("the warning is advisory, so --strict passes over it: %+v", got[0])
	}
}

// S-0547: when on a tier without queue is an error on the tests key, naming
// its index and the tier; when beside queue is not reported.
func TestTestTierWhenIsChecked(t *testing.T) {
	queued := "tests:\n  - name: integration\n    command: [scripts/integration.sh]\n    all_only: true\n    queue: true\n    when: [\"flai/internal/serve/**\"]\n"
	if got := findings(t, planningProject(t, queued), "manifest.tests"); len(got) != 0 {
		t.Errorf("when beside queue: %+v", got)
	}
	repo := planningProject(t, "tests:\n  - name: integration\n    command: [scripts/integration.sh]\n    all_only: true\n    when: [\"flai/internal/serve/**\"]\n")
	got := findings(t, repo, "manifest.tests")
	if len(got) != 1 {
		t.Fatalf("want one error, the when: %+v", got)
	}
	if f := got[0]; f.Level != Error || f.Path != "system-flow.yaml" || !strings.Contains(f.Message, `tests[0].when (tier "integration") is set on a tier without queue: true`) {
		t.Errorf("finding: %+v, want an error naming tests[0].when and the tier", f)
	}
}

// ADR-0312: a suite that is not kebab-case is an error on the tests key,
// naming its index and the tier; a kebab-case suite, and a tier that gives
// none, are not reported.
func TestTestTierSuiteIsChecked(t *testing.T) {
	for _, extra := range []string{
		"tests:\n  - name: unit\n    command: [scripts/test.sh]\n    paths: [\"**\"]\n    suite: static\n",
		"tests:\n  - name: Unit_Tests\n    command: [scripts/test.sh]\n    paths: [\"**\"]\n",
	} {
		if got := findings(t, planningProject(t, extra), "manifest.tests"); len(got) != 0 {
			t.Errorf("valid tests %q: %+v", extra, got)
		}
	}
	repo := planningProject(t, "tests:\n  - name: unit\n    command: [scripts/test.sh]\n    paths: [\"**\"]\n    suite: Static\n")
	got := findings(t, repo, "manifest.tests")
	if len(got) != 1 {
		t.Fatalf("want one error, the suite: %+v", got)
	}
	if f := got[0]; f.Level != Error || f.Path != "system-flow.yaml" || !strings.Contains(f.Message, `tests[0].suite (tier "unit") "Static" is not kebab-case`) {
		t.Errorf("finding: %+v, want an error naming tests[0].suite and the tier", f)
	}
}

// retiredFindings are the manifest.tests-retired findings of the project
// planningProject makes with tests, after board, when it is not empty, is
// written as its workflow file.
func retiredFindings(t *testing.T, tests, board string) []Finding {
	t.Helper()
	repo := planningProject(t, tests)
	if board != "" {
		repo = writeBoard(t, repo, board)
	}
	return findings(t, repo, codeTestsRetired)
}

// wantRetired fails unless got is one advisory warning per line of lines,
// on system-flow.yaml, each message holding every part of its parts.
func wantRetired(t *testing.T, got []Finding, lines []int, parts ...[]string) {
	t.Helper()
	if len(got) != len(lines) {
		t.Fatalf("want %d findings, got %+v", len(lines), got)
	}
	for i, f := range got {
		if f.Level != Warning || !f.advisory || f.Path != "system-flow.yaml" || f.Line != lines[i] {
			t.Errorf("finding %d: %+v, want an advisory warning on system-flow.yaml:%d, which --strict passes over", i, f, lines[i])
		}
		for _, part := range parts[i] {
			if !strings.Contains(f.Message, part) {
				t.Errorf("finding %d: %q lacks %q", i, f.Message, part)
			}
		}
	}
}

// keylessBoard is the baseline's workflow file with none of ADR-0312's
// keys, as one flai upgrade added before S-0806.
func keylessBoard(t *testing.T) string {
	t.Helper()
	text := baselineText(t)
	for _, cut := range []string{"    verify: {suites: all, severity: warn}\n", ", verify: all", ", runs: {kluster: [deploy, checks]}", "verify_at: {batch: all, ci: all}\n"} {
		if !strings.Contains(text, cut) {
			t.Fatalf("the baseline lacks %q", cut)
		}
		text = strings.Replace(text, cut, "", 1)
	}
	return text
}

// The baseline's suite lines after the move to review's verify.
const retiredRest = "; on the transition from review to done by acceptance, verify: all; on the state review, runs: {kluster: [deploy, checks]}; at the top level, verify_at: {batch: all, ci: all}"

// S-0813 (ADR-0323 §3): a queue tier without when, in a project with no
// workflow file, is advised on its queue line to have flai upgrade add the
// file with the lines that leave its suite out of the move to review, then
// to remove queue; --strict passes over it.
func TestAQueueTierIsAdvisedOfTheLinesInItsPlace(t *testing.T) {
	tests := "tests:\n  - name: unit\n    command: [scripts/test.sh]\n    paths: [\"**\"]\n  - name: integration\n    command: [scripts/integration.sh]\n    all_only: true\n    queue: true\n"
	repo := planningProject(t, tests)
	res, err := Run(repo, now)
	if err != nil {
		t.Fatal(err)
	}
	var got []Finding
	for _, f := range res.Findings {
		if f.Rule == codeTestsRetired {
			got = append(got, f)
		}
	}
	wantRetired(t, got, []int{15}, []string{
		`tests[1] (tier "integration") sets queue, which ADR-0323 retires: in its place, run flai upgrade, which adds design/workflows/board.md with these lines: ` +
			"on the transition from in-progress to review, verify: {suites: [unit], severity: warn}" + retiredRest + ". Then remove queue from the tier",
	})
	if res.Advisory == 0 {
		t.Errorf("the advice is not counted advisory: %+v", res)
	}
}

// S-0813 (ADR-0323 §1, §3): this repository's shape, queue tiers with when
// beside a project file that gives none of ADR-0312's keys, keeps every
// suite in the move to review; the first tier's advice gives the lines, the
// next points at it.
func TestQueueTiersWithWhenAreAdvisedToVerifyAll(t *testing.T) {
	tier := func(name string) string {
		return "  - name: " + name + "\n    command: [scripts/" + name + ".sh]\n    all_only: true\n    queue: true\n    when: [\"flai/**\"]\n"
	}
	tests := "tests:\n  - name: unit\n    command: [scripts/test.sh]\n    paths: [\"**\"]\n" + tier("integration") + tier("smoke")
	wantRetired(t, retiredFindings(t, tests, keylessBoard(t)), []int{15, 20},
		[]string{`tests[1] (tier "integration") sets queue and when, which ADR-0323 retires: in their place, write into design/workflows/board.md these lines: ` +
			"on the transition from in-progress to review, verify: {suites: all, severity: warn}" + retiredRest + ". Then remove queue and when from the tier"},
		[]string{`tests[2] (tier "smoke") sets queue and when, which ADR-0323 retires: in their place, write into design/workflows/board.md the lines the advice on tests[1] (tier "integration") gives. Then remove queue and when from the tier`})
}

// S-0813 (ADR-0323 §1): a queue tier whose suite has a tier the close-out
// runs is told to take a suite of its own to be left to the batch.
func TestAQueueTierInAMixedSuiteIsAdvisedToTakeItsOwn(t *testing.T) {
	tests := "tests:\n  - name: lint\n    command: [scripts/lint.sh]\n    paths: [\"**\"]\n    suite: static\n  - name: vet\n    command: [scripts/vet.sh]\n    paths: [\"**\"]\n    suite: static\n    queue: true\n"
	wantRetired(t, retiredFindings(t, tests, ""), []int{17}, []string{
		`tests[1] (tier "vet") sets queue`,
		"verify: {suites: all, severity: warn}",
		". Its suite static also has tiers the close-out runs, so the lines keep the suite in the move to review; to leave the tier to the batch, give it a suite of its own",
	})
}

// S-0813 (ADR-0323 §2, §3): once the project's workflow file names suites,
// a tier's queue and when are advised as ignored, to be removed; a file flai
// check refuses runs the baseline, so the keys are still honoured and the
// advice gives the lines.
func TestQueueKeysBesideAFileThatNamesSuitesAreIgnored(t *testing.T) {
	tests := "tests:\n  - name: integration\n    command: [scripts/integration.sh]\n    all_only: true\n    queue: true\n    when: [\"flai/**\"]\n"
	wantRetired(t, retiredFindings(t, tests, baselineText(t)), []int{12}, []string{
		`tests[0] (tier "integration") sets queue and when, which flai ignores: design/workflows/board.md names suites, so the close-out and the batch run what its verify and verify_at say (ADR-0323 §2); remove queue and when from the tier`,
	})
	wantRetired(t, retiredFindings(t, tests, "---\nname: [broken\n---\n"), []int{12}, []string{
		"which ADR-0323 retires: in their place, write into design/workflows/board.md these lines: ",
	})
}

// S-0813: a manifest whose tiers set neither queue nor when, and one with no
// tests key, are not advised.
func TestTiersWithoutQueueKeysAreNotAdvised(t *testing.T) {
	for _, tests := range []string{
		"",
		"tests:\n  - name: unit\n    command: [scripts/test.sh]\n    paths: [\"**\"]\n  - name: e2e\n    command: [scripts/e2e.sh]\n    manual: true\n",
	} {
		if got := retiredFindings(t, tests, ""); len(got) != 0 {
			t.Errorf("tests %q: %+v", tests, got)
		}
	}
}
