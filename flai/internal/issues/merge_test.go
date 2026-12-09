package issues

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// baseIssue is an open issue with one instance, at t0, costing 10m, as New
// writes it.
func baseIssue(t *testing.T) string {
	t.Helper()
	is, err := New(repo(t), NewOptions{Title: "Flaky sync", Class: "defect", Cost: "10m", Story: "S-0001", Note: "First occurrence.", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	return is.Marshal()
}

// version is text as an issue that saves to a file of its own, so that Bump
// and Close can change it.
func version(t *testing.T, text string) *Issue {
	t.Helper()
	is, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	is.Path = filepath.Join(t.TempDir(), "issue.md")
	return is
}

// bumped is text bumped once.
func bumped(t *testing.T, text, story, cost, note string, at time.Time) string {
	t.Helper()
	is := version(t, text)
	if err := Bump(is, story, cost, note, at); err != nil {
		t.Fatal(err)
	}
	return is.Marshal()
}

// merged merges the three versions, failing the test when they do not merge
// or the result does not read back as a valid issue unchanged.
func merged(t *testing.T, base, ours, theirs string) string {
	t.Helper()
	out, err := Merge(base, ours, theirs)
	if err != nil {
		t.Fatal(err)
	}
	is, err := Parse(out)
	if err != nil {
		t.Fatalf("the merge does not parse: %v\n%s", err, out)
	}
	if err := is.Validate(); err != nil {
		t.Errorf("the merge is not a valid issue: %v\n%s", err, out)
	}
	if is.Marshal() != out {
		t.Errorf("the merge does not round-trip:\n%s", out)
	}
	return out
}

// I-0112, second instance: two branches bumped one issue, so the rebase
// stopped on its file. The merge is the file both bumps give one after the
// other, in timestamp order.
func TestMergeKeepsTwoBumpsInTimestampOrder(t *testing.T) {
	base := baseIssue(t)
	ours := bumped(t, base, "S-0002", "20m", "Ours, later.", t0.Add(2*time.Hour))
	theirs := bumped(t, base, "S-0003", "30m", "Theirs, earlier.", t0.Add(time.Hour))
	got := merged(t, base, ours, theirs)
	want := bumped(t, bumped(t, base, "S-0003", "30m", "Theirs, earlier.", t0.Add(time.Hour)), "S-0002", "20m", "Ours, later.", t0.Add(2*time.Hour))
	if got != want {
		t.Errorf("merge:\n%s\nwant:\n%s", got, want)
	}
	is, _ := Parse(got)
	if is.Count != 3 || is.Cost != "20m" || is.LastReported != "2026-09-16T12:00:00Z" || is.Updated != "2026-09-16T12:00:00Z" {
		t.Errorf("count 3, cost (10m+30m+20m)/3, the later last_reported and updated: %+v", is)
	}
	if again := merged(t, base, theirs, ours); again != got {
		t.Errorf("the merge depends on which side is ours:\n%s", again)
	}
}

func TestMergeABumpAndACloseIsAClosedIssueHoldingTheBump(t *testing.T) {
	base := baseIssue(t)
	ours := bumped(t, base, "S-0002", "20m", "Occurred again.", t0.Add(time.Hour))
	closing := version(t, base)
	if err := Close(closing, "fixed by S-0009", t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	got := merged(t, base, ours, closing.Marshal())
	want := version(t, ours)
	if err := Close(want, "fixed by S-0009", t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got != want.Marshal() {
		t.Errorf("merge:\n%s\nwant:\n%s", got, want.Marshal())
	}
	is, _ := Parse(got)
	if is.Status != "closed" || is.Count != 2 || is.LastReported != "2026-09-16T11:00:00Z" || is.Updated != "2026-09-16T12:00:00Z" {
		t.Errorf("closed, counting the bump: %+v", is)
	}
}

func TestMergeTakesAFieldOneSideChanged(t *testing.T) {
	base := baseIssue(t)
	ours := strings.Replace(base, "class: defect", "class: efficiency", 1)
	theirs := bumped(t, base, "S-0002", "", "Occurred again.", t0.Add(time.Hour))
	is, _ := Parse(merged(t, base, ours, theirs))
	if is.Class != "efficiency" || is.Count != 2 || is.Cost != "10m" {
		t.Errorf("ours's class and theirs's bump: %+v", is)
	}
}

func TestMergeRefusesWhatBothSidesChangedDifferently(t *testing.T) {
	base := baseIssue(t)
	describe := func(text string) string {
		return strings.Replace(base, "## Description\nFlaky sync\n", "## Description\n"+text+"\n", 1)
	}
	for name, c := range map[string]struct {
		ours, theirs, names string
	}{
		"description": {describe("Ours."), describe("Theirs."), "the body before its instances"},
		"class":       {strings.Replace(base, "class: defect", "class: efficiency", 1), strings.Replace(base, "class: defect", "class: blocker", 1), "class"},
		"instance":    {strings.Replace(base, "First occurrence.", "Edited.", 1), bumped(t, base, "", "", "Again.", t0.Add(time.Hour)), "an instance the base recorded"},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := Merge(base, c.ours, c.theirs)
			if !errors.Is(err, ErrNotMerged) || !strings.Contains(err.Error(), c.names) {
				t.Errorf("want ErrNotMerged naming %s, got %v:\n%s", c.names, err, out)
			}
		})
	}
}

// remediated is text as main writes it when it makes story S-0009 from the
// issue at at: its Remediation section names the story (LinkStory).
func remediated(t *testing.T, text string, at time.Time) string {
	t.Helper()
	is := version(t, text)
	if err := LinkStory(is, "S-0009", at); err != nil {
		t.Fatal(err)
	}
	return is.Marshal()
}

// closed is text closed for reason at at.
func closed(t *testing.T, text, reason string, at time.Time) string {
	t.Helper()
	is := version(t, text)
	if err := Close(is, reason, at); err != nil {
		t.Fatal(err)
	}
	return is.Marshal()
}

// remediationLines are the lines of text's Remediation section that are not
// blank, in order.
func remediationLines(t *testing.T, text string) []string {
	t.Helper()
	is, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	start, end, ok := section(is.Body, "## Remediation")
	if !ok {
		t.Fatalf("no Remediation section:\n%s", text)
	}
	var out []string
	for _, line := range strings.Split(is.Body[start:end], "\n") {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return out
}

// I-0433, as S-0859 met it closing I-0425: main wrote the remediates line
// under ## Remediation when it made the story from the issue, and the story's
// branch closed the issue, adding its Closed line under the same heading.
// The merge keeps both lines, main's first, as the hand resolution did, the
// branch's status, and the later updated. In a rebase ours is main, the
// branch being rebased onto; a merge with the sides the other way holds both
// lines too, but may keep ours's first, so only the order with main as ours
// is asserted.
func TestMergeKeepsTheRemediatesLineMainWroteAndTheBranchsClose(t *testing.T) {
	t.Skip("I-0433: Merge takes the body after the Instances section whole, so it refuses two additions to ## Remediation")
	base := baseIssue(t)
	main := remediated(t, base, t0.Add(time.Hour))
	branch := closed(t, base, "fixed by S-0009", t0.Add(2*time.Hour))
	got := merged(t, base, main, branch)
	linked := "Story S-0009 remediates this issue, created from it at 2026-09-16T11:00:00Z."
	closing := "Closed 2026-09-16T12:00:00Z: fixed by S-0009"
	if lines := remediationLines(t, got); strings.Join(lines, "\n") != linked+"\n"+closing {
		t.Errorf("Remediation lines %q, want main's remediates line and then the branch's close:\n%s", lines, got)
	}
	is, _ := Parse(got)
	if is.Status != "closed" || is.Updated != "2026-09-16T12:00:00Z" || is.Count != 1 || is.LastReported != "2026-09-16T10:00:00Z" {
		t.Errorf("closed, the later updated, the base's one instance: %+v", is)
	}
	if made := StoriesMade(is); len(made) != 1 || made[0] != "S-0009" {
		t.Errorf("the merge no longer names the story made from it: %v", made)
	}
	swapped := remediationLines(t, merged(t, base, branch, main))
	if len(swapped) != 2 || !contains(swapped, linked) || !contains(swapped, closing) {
		t.Errorf("with the branch as ours, Remediation lines %q, want both", swapped)
	}
}

// I-0433 with a bump: the branch records an occurrence and then closes the
// issue, while main names the story made from it. The merge holds the
// branch's instance, counted, and both Remediation lines, main's first.
func TestMergeKeepsTheRemediatesLineMainWroteAndTheBranchsBumpAndClose(t *testing.T) {
	t.Skip("I-0433: Merge takes the body after the Instances section whole, so it refuses two additions to ## Remediation")
	base := baseIssue(t)
	main := remediated(t, base, t0.Add(time.Hour))
	branch := closed(t, bumped(t, base, "S-0009", "20m", "Again.", t0.Add(2*time.Hour)), "fixed by S-0009", t0.Add(3*time.Hour))
	got := merged(t, base, main, branch)
	is, _ := Parse(got)
	if is.Status != "closed" || is.Count != 2 || is.Cost != "15m" || is.LastReported != "2026-09-16T12:00:00Z" || is.Updated != "2026-09-16T13:00:00Z" {
		t.Errorf("closed, counting the branch's bump, the later updated: %+v", is)
	}
	if !strings.Contains(is.Body, "### 2026-09-16T12:00:00Z\nStory: S-0009.\nAgain.\n") {
		t.Errorf("the merge lacks the branch's instance:\n%s", got)
	}
	want := "Story S-0009 remediates this issue, created from it at 2026-09-16T11:00:00Z.\nClosed 2026-09-16T13:00:00Z: fixed by S-0009"
	if lines := remediationLines(t, got); strings.Join(lines, "\n") != want {
		t.Errorf("Remediation lines %q, want main's remediates line and then the branch's close:\n%s", lines, got)
	}
}

// A Remediation line both sides change differently, a word each, still needs
// a person's judgment, as the Description line in
// TestMergeRefusesWhatBothSidesChangedDifferently does.
func TestMergeRefusesARemediationLineBothSidesChangedDifferently(t *testing.T) {
	base := strings.Replace(baseIssue(t), "## Remediation\n", "## Remediation\n\nRetry the push.\n", 1)
	ours := strings.Replace(base, "Retry the push.", "Retry the fetch.", 1)
	theirs := strings.Replace(base, "Retry the push.", "Retry the pull.", 1)
	out, err := Merge(base, ours, theirs)
	if !errors.Is(err, ErrNotMerged) || !strings.Contains(err.Error(), "the body after its Instances section") {
		t.Errorf("want ErrNotMerged naming the body after its Instances section, got %v:\n%s", err, out)
	}
}

func TestMergeRefusesWhatIsNotAnIssue(t *testing.T) {
	base := baseIssue(t)
	for name, c := range map[string][3]string{
		"no base":       {"", base, base},
		"not an issue":  {base, "# no front matter\n", base},
		"invalid issue": {base, base, strings.Replace(base, "status: open", "status: ajar", 1)},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Merge(c[0], c[1], c[2]); !errors.Is(err, ErrNotMerged) {
				t.Errorf("want ErrNotMerged, got %v", err)
			}
		})
	}
}

func TestMergeKeepsAnInstanceBothSidesAddedOnce(t *testing.T) {
	base := baseIssue(t)
	side := bumped(t, base, "S-0002", "20m", "Occurred again.", t0.Add(time.Hour))
	got := merged(t, base, side, side)
	if got != side {
		t.Errorf("the identical bump once:\n%s", got)
	}
	ours := bumped(t, side, "S-0003", "", "Ours.", t0.Add(2*time.Hour))
	is, _ := Parse(merged(t, base, ours, side))
	if is.Count != 3 || strings.Count(is.Body, "Occurred again.") != 1 {
		t.Errorf("the shared instance once, counted once: %+v\n%s", is, is.Body)
	}
}

// Instances the two sides added in one second share a heading, as
// insertInstance writes them, since sibling headings must differ.
func TestMergeJoinsInstancesOfOneSecondUnderOneHeading(t *testing.T) {
	base := baseIssue(t)
	at := t0.Add(time.Hour)
	got := merged(t, base, bumped(t, base, "S-0002", "", "Ours.", at), bumped(t, base, "S-0002", "", "Theirs.", at))
	if want := "### 2026-09-16T11:00:00Z\nStory: S-0002.\nOurs.\n\nTheirs.\n\n## Remediation"; !strings.Contains(got, want) {
		t.Errorf("want %q in:\n%s", want, got)
	}
}

// bumpedTo is text bumped by S-0001 at cost, an hour apart from from, until
// its count is count.
func bumpedTo(t *testing.T, text string, count int, cost string, from time.Time) string {
	t.Helper()
	for at := from; version(t, text).Count < count; at = at.Add(time.Hour) {
		text = bumped(t, text, "S-0001", cost, "Again.", at)
	}
	return text
}

// backdated is text bumped by story at cost with an occurrence at occurred,
// recorded at recorded: first_reported moves to occurred when it is earlier,
// last_reported stays the later of the two, and updated is recorded.
func backdated(t *testing.T, text, story, cost, note string, occurred, recorded time.Time) string {
	t.Helper()
	is := version(t, text)
	first, last := is.FirstReported, is.LastReported
	if err := Bump(is, story, cost, note, occurred); err != nil {
		t.Fatal(err)
	}
	ts := occurred.UTC().Format(workitem.TimeFormat)
	is.FirstReported, is.LastReported = earlier(first, ts), later(last, ts)
	is.Updated = recorded.UTC().Format(workitem.TimeFormat)
	return is.Marshal()
}

// replayed is the issue a rebase leaves when it replays the branch's commits,
// each a version of the issue file, onto main's version: each commit is
// merged with the rebased version so far as ours and the commit before it,
// base first, as their base.
func replayed(t *testing.T, base, main string, commits ...string) string {
	t.Helper()
	out, parent := main, base
	for _, c := range commits {
		out, parent = merged(t, parent, out, c), c
	}
	return out
}

// I-0428: three issue files two stories bumped, each as another project's
// rebase met it. Main and the branch each add instances since their base, so
// the merge counts the base's, main's, and the branch's, and its cost is
// their total over that count; first_reported is the earlier of the two
// sides', last_reported the later.
func TestMergeCountsTheInstancesBothSidesAdded(t *testing.T) {
	at := func(h int) time.Time { return t0.Add(time.Duration(h) * time.Hour) }
	stamp := func(h int) string { return at(h).Format(workitem.TimeFormat) }
	// count 7 at 10m, then main's bump at 18m and the branch's at 2m and 90m:
	// (70m+18m+2m+90m)/10
	seven := bumpedTo(t, baseIssue(t), 7, "10m", at(1))
	sevenMain := bumped(t, seven, "S-0002", "18m", "Main's.", at(20))
	sevenFirst := bumped(t, seven, "S-0003", "2m", "The branch's first.", at(21))
	sevenSecond := bumped(t, sevenFirst, "S-0003", "90m", "The branch's second.", at(22))
	// count 9 at 10m, then main's bump at 40m and the branch's at 90m:
	// (90m+40m+90m)/11
	nine := bumpedTo(t, baseIssue(t), 9, "10m", at(1))
	// count 14 at 10m, then main's bump at 25m and the branch's at 70m:
	// (140m+25m+70m)/16, 14m41s, to the minute
	fourteen := bumpedTo(t, baseIssue(t), 14, "10m", at(1))
	fourteenMain := bumped(t, fourteen, "S-0002", "25m", "Main's.", at(20))
	earlierOnTheBranch := backdated(t, fourteen, "S-0003", "70m", "The branch's, found earlier.", at(-24), at(21))
	for name, c := range map[string]struct {
		base, main        string
		commits           []string
		count             int
		cost, first, last string
	}{
		// instance 1, the branch's two bumps in one commit
		"count 7, main's bump and the branch's two in one commit": {
			base: seven, main: sevenMain, commits: []string{sevenSecond},
			count: 10, cost: "18m", first: stamp(0), last: stamp(22),
		},
		// instance 1, the branch's two bumps in a commit each
		"count 7, main's bump and the branch's two in two commits": {
			base: seven, main: sevenMain, commits: []string{sevenFirst, sevenSecond},
			count: 10, cost: "18m", first: stamp(0), last: stamp(22),
		},
		// instance 2
		"count 9, a bump on each side to 10": {
			base: nine, main: bumped(t, nine, "S-0002", "40m", "Main's.", at(20)), commits: []string{bumped(t, nine, "S-0003", "90m", "The branch's.", at(21))},
			count: 11, cost: "20m", first: stamp(0), last: stamp(21),
		},
		// instance 3, as far as the branch alone moves first_reported
		"count 14, main's bump and the branch's earlier occurrence": {
			base: fourteen, main: fourteenMain, commits: []string{earlierOnTheBranch},
			count: 16, cost: "15m", first: stamp(-24), last: stamp(20),
		},
		// instance 3: main moved first_reported as well
		"count 14, both sides move first_reported earlier": {
			base: fourteen, main: backdated(t, fourteen, "S-0002", "25m", "Main's, found earlier.", at(-12), at(20)), commits: []string{earlierOnTheBranch},
			count: 16, cost: "15m", first: stamp(-24), last: stamp(13),
		},
	} {
		t.Run(name, func(t *testing.T) {
			is, err := Parse(replayed(t, c.base, c.main, c.commits...))
			if err != nil {
				t.Fatal(err)
			}
			if is.Count != c.count || is.Cost != c.cost || is.FirstReported != c.first || is.LastReported != c.last {
				t.Errorf("count %d cost %s first_reported %s last_reported %s, want %d %s %s %s", is.Count, is.Cost, is.FirstReported, is.LastReported, c.count, c.cost, c.first, c.last)
			}
			if n := strings.Count(is.Body, "\n### "); n != c.count {
				t.Errorf("%d instances, want %d:\n%s", n, c.count, is.Body)
			}
		})
	}
}

func TestMergedTallyWithCostsNotKnown(t *testing.T) {
	unknown := func(n int) tally { return tally{count: n} }
	cost := func(n int, avg time.Duration) tally { return tally{count: n}.at(avg) }
	for name, c := range map[string]struct {
		base, ours, theirs tally
		count              int
		cost               string
	}{
		"none known":                      {unknown(1), unknown(2), unknown(2), 3, ""},
		"all known":                       {cost(1, 10*time.Minute), cost(2, 20*time.Minute), cost(2, 25*time.Minute), 3, "27m"},
		"one side knows":                  {unknown(1), cost(2, 20*time.Minute), unknown(2), 3, "20m"},
		"a side not known takes the base": {cost(1, 10*time.Minute), unknown(2), cost(2, 40*time.Minute), 3, "30m"},
		"the base takes the sides' mean":  {unknown(1), cost(2, 20*time.Minute), cost(2, 40*time.Minute), 3, "30m"},
	} {
		t.Run(name, func(t *testing.T) {
			got := mergedTally(c.base, c.ours, c.theirs, 0)
			if got.count != c.count || got.cost() != c.cost {
				t.Errorf("count %d cost %q, want %d %q", got.count, got.cost(), c.count, c.cost)
			}
		})
	}
}

func TestAddOccurrencesFoldsOneIssueIntoAnother(t *testing.T) {
	r := repo(t)
	into, err := New(r, NewOptions{Title: "Flaky sync", Class: "defect", Cost: "10m", Story: "S-0001", Note: "Main's.", Now: t0.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	from, err := New(r, NewOptions{Title: "Flaky sync", Class: "defect", Cost: "20m", Story: "S-0002", Note: "Branch's first.", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if err := Bump(from, "S-0002", "20m", "Branch's second.", t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := addOccurrences(into, from); err != nil {
		t.Fatal(err)
	}
	if into.Count != 3 || into.Cost != "17m" || into.FirstReported != "2026-09-16T10:00:00Z" || into.LastReported != "2026-09-16T12:00:00Z" {
		t.Errorf("count 3, cost (10m+40m)/3, the earlier first and later last reported: %+v", into)
	}
	want := "## Instances\n\n### 2026-09-16T10:00:00Z\nStory: S-0002.\nBranch's first.\n\n### 2026-09-16T11:00:00Z\nStory: S-0001.\nMain's.\n\n### 2026-09-16T12:00:00Z\nStory: S-0002.\nBranch's second.\n\n## Remediation\n"
	if !strings.Contains(into.Body, want) || into.ID != "I-0001" {
		t.Errorf("every instance in timestamp order:\n%s", into.Body)
	}
	if err := into.Validate(); err != nil {
		t.Error(err)
	}
}
