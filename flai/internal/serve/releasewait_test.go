package serve

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/selfupgrade"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const failedRunURL = "https://github.com/bytepunx/system-flow/actions/runs/41"

// waitLab is upgradeLab on one project with a repository of its own, whose
// threads the upgrader opens, adds to, and resolves for real, with the
// workflow runs and the failures the test gives it.
type waitLab struct {
	*upgradeLab
	root    string
	repo    *workitem.Repo
	runs    map[string]selfupgrade.WorkflowRun
	runErr  error
	runRead []string // the releases whose run was read
	noTell  error    // what opening a thread answers instead
	noReply error    // what adding an entry answers instead
	noEnd   error    // what resolving a thread answers instead
	noList  error    // what listing the threads answers instead
	noGit   bool     // git names no newer release, though there is one
}

// newWaitLab is a project whose history holds flai 1.49.0, tagged but not
// published, its workflow run failed.
func newWaitLab(t *testing.T) *waitLab {
	t.Helper()
	lab := &waitLab{upgradeLab: newUpgradeLab(t), runs: map[string]selfupgrade.WorkflowRun{
		"1.49.0": {Found: true, Ended: true, Conclusion: "failure", URL: failedRunURL},
	}}
	lab.root, lab.repo = lab.project()
	lab.public = map[string]bool{}
	lab.newest[lab.root] = "1.49.0"
	lab.restart()
	return lab
}

func (lab *waitLab) restart() {
	lab.upgradeLab.restart()
	u := lab.upgrader
	outdated, open, reply, resolve := u.outdated, upgradeThread(u.now), replyUpgradeThread(u.now), u.resolve
	u.outdated = func(root string) *release.Outdated {
		if lab.noGit {
			return nil
		}
		return outdated(root)
	}
	u.tell = func(e Entry, title, text string, acts []actions.Action) (string, error) {
		if lab.noTell != nil {
			return "", lab.noTell
		}
		return open(e, title, text, acts)
	}
	u.reply = func(e Entry, id, text string) error {
		if lab.noReply != nil {
			return lab.noReply
		}
		return reply(e, id, text)
	}
	u.resolve = func(e Entry, id, why string) error {
		if lab.noEnd != nil {
			return lab.noEnd
		}
		return resolve(e, id, why)
	}
	u.threadsOf = func(e Entry) ([]*threads.Thread, error) {
		if lab.noList != nil {
			return nil, lab.noList
		}
		return upgradeThreadsOn(e)
	}
	u.releaseRun = func(_ context.Context, version string) (selfupgrade.WorkflowRun, error) {
		lab.runRead = append(lab.runRead, version)
		return lab.runs[version], lab.runErr
	}
}

// looks looks now and each minute after until d has passed.
func (lab *waitLab) looks(d time.Duration) {
	lab.look(lab.root)
	for range int(d / time.Minute) {
		lab.after(time.Minute)
		lab.look(lab.root)
	}
}

// waitThreads are the project's threads on unpublished releases, open or
// not, the lowest ID first.
func (lab *waitLab) waitThreads() []*threads.Thread {
	lab.t.Helper()
	all, err := threads.List(lab.repo)
	if err != nil {
		lab.t.Fatal(err)
	}
	var out []*threads.Thread
	for _, th := range all {
		if releaseWaitPattern.MatchString(th.Title) {
			out = append(out, th)
		}
	}
	return out
}

// only is the one thread there is on unpublished releases, with n entries.
func (lab *waitLab) only(n int) *threads.Thread {
	lab.t.Helper()
	all := lab.waitThreads()
	if len(all) != 1 {
		lab.t.Fatalf("%d threads on unpublished releases, want 1; flai serve logged:\n%s", len(all), lab.logs.String())
	}
	if got := len(all[0].Entries()); got != n {
		lab.t.Fatalf("the thread has %d entries, want %d:\n%s", got, n, all[0].Body)
	}
	return all[0]
}

// I-0587, ADR-0421: a flai release is tagged, its workflow fails, and so it
// is never published. flai serve only logged that it was not published, for
// ever, and the host stayed on the older flai. After an hour of looks the
// operator has one thread naming the tag and linking the run, with
// auto-upgrade on or off, and a second hour opens no other.
func TestAReleaseNeverPublishedIsRaisedToTheOperator(t *testing.T) {
	for name, auto := range map[string]bool{"auto-upgrade on": true, "auto-upgrade off": false} {
		t.Run(name, func(t *testing.T) {
			lab := newWaitLab(t)
			lab.auto[lab.root] = auto
			lab.looks(59 * time.Minute)
			if got := lab.waitThreads(); len(got) != 0 || len(lab.runRead) != 0 {
				t.Fatalf("told before the hour was up: %d threads, runs read %v", len(got), lab.runRead)
			}
			lab.after(time.Minute)
			lab.look(lab.root)
			th := lab.only(1)
			if !th.Open() || th.Opener() != "flai serve" || th.Anchor.Path != "system-flow.yaml" || th.Title != "The flai release 1.49.0 is tagged but not published" {
				t.Errorf("the thread is %+v", th)
			}
			said := th.Entries()[0]
			for _, want := range []string{"`flai/v1.49.0`", "published at 2026-10-15T09:00:00Z, 1h0m ago", "The host runs flai 1.48.0", "ended with `failure`", "[Open the run](" + failedRunURL + ")", "resolves this thread once"} {
				if !strings.Contains(said.Text, want) {
					t.Errorf("the thread does not say %q:\n%s", want, said.Text)
				}
			}
			if len(said.Actions) != 0 || strings.Contains(said.Text, "flai host") || strings.Contains(said.Text, "git ") {
				t.Errorf("the thread carries an action or a command to type (ADR-0402):\n%s", said.Text)
			}
			lab.looks(time.Hour)
			lab.only(1)
			if len(lab.asked) != 0 || strings.Join(lab.runRead, " ") != "1.49.0" {
				t.Errorf("asked the host for %v and read the runs of %v, want none asked and the run read once", lab.asked, lab.runRead)
			}
		})
	}
}

// ADR-0421 §1, §3: a restart of flai serve keeps the wait, and opens no
// second thread, even when the record of the waits is lost.
func TestARestartKeepsTheReleaseWait(t *testing.T) {
	lab := newWaitLab(t)
	lab.looks(40 * time.Minute)
	lab.restart()
	lab.looks(20 * time.Minute)
	lab.only(1)
	lab.restart()
	lab.looks(2 * time.Hour)
	lab.only(1)
	if err := os.Remove(lab.dir.releaseWaitsFile()); err != nil {
		t.Fatal(err)
	}
	lab.restart()
	lab.looks(2 * time.Hour)
	lab.only(1)
}

// ADR-0421 §1, §3: a second tag that arrives before the first has waited its
// hour does not restart the first's wait: the first is told of at its hour,
// and the second adds one entry to the open thread at its own.
func TestANewerTagKeepsTheOldersWaitAndAddsAnEntry(t *testing.T) {
	lab := newWaitLab(t)
	lab.looks(40 * time.Minute)
	lab.newest[lab.root] = "1.50.0"
	lab.runs["1.50.0"] = selfupgrade.WorkflowRun{Found: true, URL: "https://github.com/bytepunx/system-flow/actions/runs/42"}
	lab.after(time.Minute)
	lab.looks(19 * time.Minute)
	if th := lab.only(1); !strings.Contains(th.Entries()[0].Text, "`flai/v1.49.0`") {
		t.Fatalf("the older release is told of at its own hour:\n%s", th.Body)
	}
	lab.looks(40 * time.Minute)
	lab.only(1)
	lab.after(time.Minute)
	lab.look(lab.root)
	th := lab.only(2)
	said := th.Entries()[1]
	if said.Author != "flai serve" || !strings.Contains(said.Text, "`flai/v1.50.0`") || strings.Contains(said.Text, "1.49.0") || !strings.Contains(said.Text, "actions/runs/42") {
		t.Errorf("the newer release's entry: %+v", said)
	}
	lab.looks(2 * time.Hour)
	lab.restart()
	lab.looks(2 * time.Hour)
	lab.only(2)
}

// ADR-0421 §4: a release published at or above the waiting ones ends their
// waits and resolves the thread, naming it; one published below a waiting one
// ends its own wait alone.
func TestTheThreadEndsOnceANewerReleaseIsPublished(t *testing.T) {
	lab := newWaitLab(t)
	lab.looks(time.Hour)
	lab.newest[lab.root] = "1.50.0"
	lab.looks(61 * time.Minute) // the first look falls in the same minute, and finds nothing
	lab.only(2)
	lab.public["1.49.0"] = true
	lab.looks(time.Minute)
	if !lab.only(2).Open() {
		t.Fatal("resolved while 1.50.0 is still not published")
	}
	lab.public["1.51.0"] = true
	lab.looks(time.Minute)
	th := lab.only(3)
	last := th.Entries()[2]
	if th.Open() || last.Author != "flai serve" || !strings.Contains(last.Text, "flai 1.51.0 is published") {
		t.Errorf("the thread is open %v and ends with %+v", th.Open(), last)
	}
	if waits, err := lab.dir.releaseWaits(); err != nil || len(waits) != 0 {
		t.Errorf("the record still holds %v %v", waits, err)
	}
}

// ADR-0421 §4: once flai serve runs a release at or above the waiting ones,
// it resolves the thread at its first look, though the published releases
// cannot be listed, and though the record was lost.
func TestTheThreadEndsOnceTheRunningFlaiCaughtUp(t *testing.T) {
	for _, lost := range []bool{false, true} {
		lab := newWaitLab(t)
		lab.looks(time.Hour)
		if lost {
			if err := os.Remove(lab.dir.releaseWaitsFile()); err != nil {
				t.Fatal(err)
			}
		}
		lab.running, lab.unlisted = "1.49.0", errors.New("503")
		lab.after(time.Minute)
		lab.restart()
		lab.look(lab.root)
		th := lab.only(2)
		if last := th.Entries()[1]; th.Open() || !strings.Contains(last.Text, "the host runs flai 1.49.0") {
			t.Errorf("record lost %v: the thread is open %v and ends with %+v", lost, th.Open(), last)
		}
	}
}

// ADR-0421 §2: the thread says what became of the run, and opens though it
// cannot be read.
func TestTheThreadSaysWhatBecameOfTheRun(t *testing.T) {
	const at = "https://github.com/bytepunx/system-flow/actions/runs/7"
	for name, c := range map[string]struct {
		run  selfupgrade.WorkflowRun
		err  error
		want string
		link bool
	}{
		"failed":     {run: selfupgrade.WorkflowRun{Found: true, Ended: true, Conclusion: "timed_out", URL: at}, want: "ended with `timed_out`", link: true},
		"running":    {run: selfupgrade.WorkflowRun{Found: true, URL: at}, want: "has not ended", link: true},
		"passed":     {run: selfupgrade.WorkflowRun{Found: true, Ended: true, Conclusion: "success", URL: at}, want: "passed, yet the release is not there", link: true},
		"none found": {want: "started no run"},
		"unlinked":   {run: selfupgrade.WorkflowRun{Found: true, Ended: true, Conclusion: "failure"}, want: "Open the run to see why"},
		// GitHub's answer to a host out of requests names the host's address
		"error": {err: errors.New("https://api.github.com/x: 403: {\"message\":\"API rate limit exceeded for 203.0.113.7\"}"), want: "could not read the run"},
	} {
		t.Run(name, func(t *testing.T) {
			lab := newWaitLab(t)
			lab.runs["1.49.0"], lab.runErr = c.run, c.err
			lab.looks(time.Hour)
			text := lab.only(1).Entries()[0].Text
			if !strings.Contains(text, c.want) || strings.Contains(text, "[Open the run]("+at+")") != c.link {
				t.Errorf("want %q, linked %v:\n%s", c.want, c.link, text)
			}
			if c.err == nil {
				return
			}
			if !strings.Contains(lab.logs.String(), `level=WARN msg="flai release run not read"`) {
				t.Errorf("the failed read is logged at warn:\n%s", lab.logs.String())
			}
			if strings.Contains(text, "203.0.113.7") || strings.Contains(text, "rate limit") {
				t.Errorf("the thread, which is committed, quotes GitHub's answer:\n%s", text)
			}
		})
	}
}

// ADR-0421 §5: while the published releases cannot be listed nothing is
// judged: no wait begins, ends, or is told of; the waits kept go on, and ask
// for a list of their own no sooner than 15 minutes after one that failed.
func TestNothingIsJudgedWhileTheReleasesCannotBeListed(t *testing.T) {
	lab := newWaitLab(t)
	lab.looks(30 * time.Minute)
	lab.unlisted = errors.New("list the flai/v releases of bytepunx/system-flow: 503")
	lab.auto[lab.root], lab.writes = true, 1 // the host is not asked, so only the wait lists
	lab.after(time.Minute)
	was := lab.checked
	lab.looks(60 * time.Minute)
	if n := lab.checked - was; n != 5 {
		t.Errorf("listed %d times in the hour the list failed, want 5, every 15 minutes", n)
	}
	if got := lab.waitThreads(); len(got) != 0 {
		t.Fatalf("told while the releases could not be listed:\n%s", got[0].Body)
	}
	if n := strings.Count(lab.logs.String(), `level=WARN msg="flai release waits not judged"`); n != 5 {
		t.Errorf("each failed list is logged at warn, %d times:\n%s", n, lab.logs.String())
	}
	lab.unlisted = nil
	lab.after(15 * time.Minute)
	lab.look(lab.root)
	if th := lab.only(1); !strings.Contains(th.Entries()[0].Text, "at 2026-10-15T09:00:00Z") {
		t.Errorf("the wait counts from the first look:\n%s", th.Body)
	}
}

// ADR-0421 §5: git naming no newer release ends no wait: the thread stays
// open, and is not opened twice.
func TestGitNamingNoReleaseEndsNoWait(t *testing.T) {
	lab := newWaitLab(t)
	lab.looks(time.Hour)
	lab.noGit = true
	lab.looks(2 * time.Hour)
	if !lab.only(1).Open() {
		t.Error("git giving no answer resolved the thread")
	}
}

// ADR-0421 §3: a record that cannot be read is logged at warn, and the waits
// begin again.
func TestAnUnreadableReleaseWaitRecordBeginsAgain(t *testing.T) {
	for _, text := range []string{"{not json", "null"} {
		lab := newWaitLab(t)
		if err := os.MkdirAll(string(lab.dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(lab.dir.releaseWaitsFile(), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		lab.looks(time.Hour)
		lab.only(1)
		if warned := strings.Contains(lab.logs.String(), `level=WARN msg="flai release waits unreadable"`); warned != (text != "null") {
			t.Errorf("%q: warned %v:\n%s", text, warned, lab.logs.String())
		}
		if waits, err := lab.dir.releaseWaits(); err != nil || len(waits[lab.root]) != 1 {
			t.Errorf("%q: the record is written again: %v %v", text, waits, err)
		}
	}
}

// ADR-0421 §1: a record that cannot be written is logged at warn and tried
// again, and the wait goes on in memory.
func TestAnUnwritableReleaseWaitRecordIsTriedAgain(t *testing.T) {
	lab := newWaitLab(t)
	if err := os.MkdirAll(lab.dir.releaseWaitsFile(), 0o755); err != nil { // a folder is in its place
		t.Fatal(err)
	}
	lab.looks(time.Hour)
	lab.only(1)
	if !strings.Contains(lab.logs.String(), `level=WARN msg="flai release waits not recorded"`) {
		t.Errorf("the failed write is logged at warn:\n%s", lab.logs.String())
	}
	if err := os.Remove(lab.dir.releaseWaitsFile()); err != nil {
		t.Fatal(err)
	}
	lab.looks(time.Minute)
	if waits, err := lab.dir.releaseWaits(); err != nil || len(waits[lab.root]) != 1 {
		t.Errorf("the next look records the wait: %v %v", waits, err)
	}
}

// ADR-0421: a thread that cannot be opened, added to, read, or resolved is
// logged at warn and tried again at the next look.
func TestAFailedReleaseThreadIsTriedAgain(t *testing.T) {
	lab := newWaitLab(t)
	warned := func(msg string) {
		t.Helper()
		if !strings.Contains(lab.logs.String(), `level=WARN msg="`+msg+`"`) {
			t.Errorf("%q is not logged at warn:\n%s", msg, lab.logs.String())
		}
	}
	lab.auto[lab.root] = true // so that the wait's thread is the only one opened
	lab.noTell = errors.New("no space left")
	lab.restart()
	lab.looks(61 * time.Minute)
	if got := lab.waitThreads(); len(got) != 0 {
		t.Fatalf("%d threads though none could be opened", len(got))
	}
	warned("flai release wait not told on a thread")
	lab.noTell = nil
	lab.looks(time.Minute)
	lab.only(1)

	lab.newest[lab.root], lab.noReply = "1.50.0", errors.New("no space left")
	lab.looks(62 * time.Minute)
	lab.only(1)
	lab.noReply = nil
	lab.looks(time.Minute)
	lab.only(2)

	lab.public["1.50.0"], lab.noEnd = true, errors.New("no space left")
	lab.looks(2 * time.Minute)
	lab.only(2)
	warned("flai release thread not resolved")
	lab.restart() // the end is owed across a restart too
	lab.looks(time.Minute)
	lab.only(2)
	lab.noEnd = nil
	lab.looks(time.Minute)
	if lab.only(3).Open() {
		t.Error("the next look did not resolve the thread")
	}

	lab.newest[lab.root], lab.noList = "1.52.0", errors.New("the threads cannot be read")
	lab.restart()
	lab.looks(2 * time.Hour)
	warned("flai release threads not listed")
	lab.only(3)
	lab.noList = nil
	lab.looks(time.Minute)
	if got := lab.waitThreads(); len(got) != 2 {
		t.Errorf("%d threads, want one more once the threads can be read", len(got))
	}
}

// ADR-0421: while flai serve stops, a look reads no run and opens nothing,
// and neither does one that stops while the run is read.
func TestNoReleaseIsToldOfWhileServeStops(t *testing.T) {
	lab := newWaitLab(t)
	lab.looks(59 * time.Minute)
	lab.after(time.Minute)
	ctx, cancel := context.WithCancel(context.Background())
	served := []Entry{{Key: lab.root, Root: lab.root}}
	read := lab.upgrader.releaseRun
	lab.upgrader.releaseRun = func(ctx context.Context, version string) (selfupgrade.WorkflowRun, error) {
		cancel()
		return read(ctx, version)
	}
	lab.upgrader.look(ctx, served)
	lab.after(time.Minute)
	lab.upgrader.look(ctx, served)
	if got := lab.waitThreads(); len(got) != 0 || len(lab.runRead) != 1 {
		t.Fatalf("%d threads and runs read %v while serve stopped", len(got), lab.runRead)
	}
	lab.restart()
	lab.look(lab.root)
	lab.only(1)
}

// ADR-0421 §3: a thread the operator resolved by hand is not opened again for
// the release it names, across a restart too; another release that waits its
// hour opens a new one.
func TestAReleaseThreadResolvedByHandStaysResolved(t *testing.T) {
	lab := newWaitLab(t)
	lab.looks(time.Hour)
	if _, err := threads.Resolve(lab.repo, lab.only(1).ID, "alex", "seen", lab.at); err != nil {
		t.Fatal(err)
	}
	lab.looks(2 * time.Hour)
	lab.restart()
	lab.looks(2 * time.Hour)
	if lab.only(2).Open() {
		t.Fatal("the thread is open again")
	}
	lab.newest[lab.root] = "1.50.0"
	lab.looks(2 * time.Hour)
	got := lab.waitThreads()
	if len(got) != 2 || got[0].Open() || !got[1].Open() || !strings.Contains(got[1].Entries()[0].Text, "`flai/v1.50.0`") {
		t.Errorf("the next release has a thread of its own: %d threads", len(got))
	}
}

// ADR-0421 §6: one look lists the published releases once at most, for the
// ask of the host, the upgrade thread, and the waits of every project.
func TestALookListsThePublishedReleasesOnce(t *testing.T) {
	lab := newWaitLab(t)
	first := lab.root
	second, _ := lab.project()
	lab.public = map[string]bool{}
	lab.restart()
	lab.newest[second] = "1.50.0"
	lab.auto[second] = true // asked for of the host; the first is asked about on a thread
	for n := 1; n <= 62; n++ {
		lab.look(first, second)
		lab.after(time.Minute)
		if lab.checked != n {
			t.Fatalf("look %d: listed %d times, want once a look", n, lab.checked)
		}
	}
	lab.only(1)
	lab.public["1.49.0"], lab.public["1.50.0"] = true, true
	lab.look(first, second)
	lab.after(time.Minute)
	lab.look(first, second)
	if lab.checked != 63 {
		t.Errorf("listed %d times, want none once every release is known to be published", lab.checked)
	}
}

// ADR-0421 §6: a list that failed answers the whole look too: the upgrade
// threads of two projects and their waits ask for no second one.
func TestAFailedListAnswersTheWholeLook(t *testing.T) {
	lab := newWaitLab(t)
	first := lab.root
	second, _ := lab.project()
	lab.public, lab.unlisted = map[string]bool{}, errors.New("503")
	lab.restart()
	lab.newest[second] = "1.50.0"
	lab.look(first, second)
	if lab.checked != 1 {
		t.Errorf("listed %d times, want once", lab.checked)
	}
	if all, err := threads.List(lab.repo); err != nil || len(all) != 1 || len(lab.waitThreads()) != 0 {
		t.Errorf("the first project has %d threads, want the upgrade's alone: %v", len(all), err)
	}
}

// ADR-0421 §5: a development build keeps no wait and opens no thread, and
// neither does a flai serve with no lookup of the published releases.
func TestADevelopmentBuildKeepsNoReleaseWait(t *testing.T) {
	for _, dev := range []bool{true, false} {
		lab := newWaitLab(t)
		if dev {
			lab.running = "dev"
		} else {
			lab.public = nil
		}
		lab.restart()
		lab.looks(2 * time.Hour)
		if got := lab.waitThreads(); len(got) != 0 {
			t.Errorf("dev %v: %d threads", dev, len(got))
		}
		if _, err := os.Stat(lab.dir.releaseWaitsFile()); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("dev %v: a record was kept: %v", dev, err)
		}
	}
}

// ADR-0421, ADR-0392 §6: flai serve resolves its upgrade threads by their
// title at its start, so the title of the thread on unpublished releases is
// not one, and the other way round.
func TestTheReleaseThreadsTitleIsNoUpgradeThreads(t *testing.T) {
	lab := newWaitLab(t)
	lab.looks(time.Hour)
	title := lab.only(1).Title
	if version, ok := upgradeTitleRelease(title); ok {
		t.Errorf("%q is taken for the upgrade thread of %s", title, version)
	}
	if up := upgradeThreadTitle("1.48.0", "1.49.0"); releaseWaitPattern.MatchString(up) {
		t.Errorf("%q is taken for the thread on unpublished releases", up)
	}
}
