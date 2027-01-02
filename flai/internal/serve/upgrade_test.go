package serve

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// upgradeLab is flai serve's upgrader with every dependency in hand: a
// clock, each project's newest release in its history, its auto-upgrade
// action, the host, the writes in flight, and the threads opened.
type upgradeLab struct {
	t        *testing.T
	dir      Dir
	at       time.Time
	running  string
	newest   map[string]string // root → newest release in its history
	auto     map[string]bool
	refuse   error // what the host answers an ask with
	writes   int
	asked    []string           // the releases the host was asked for
	threads  []string           // root: title, then text, of each thread opened
	acts     [][]actions.Action // the actions each thread opened carries
	journal  []hostapi.Entry
	logs     syncBuffer
	underNo  bool // flai serve runs under no host
	upgrader *upgrader
	public   map[string]bool // the releases published; nil when flai serve does not look
	unlisted error           // what listing the published releases answers instead
	checked  int             // the times the published releases were listed
	drain    *jobDrain       // the verify passes' jobs and the assistant's turns, begun and ended by the test
	asking   func()          // runs while the host is asked, when set
	repos    bool            // the upgrader lists and resolves the projects' real threads
}

func newUpgradeLab(t *testing.T) *upgradeLab {
	lab := &upgradeLab{t: t, dir: DirFor(filepath.Join(t.TempDir(), "config.json")), at: time.Date(2026, 10, 15, 9, 0, 0, 0, time.UTC),
		running: "1.48.0", newest: map[string]string{}, auto: map[string]bool{}}
	lab.restart()
	return lab
}

// restart is a new flai serve on the same serve directory: it keeps nothing
// in memory, only what it recorded.
func (lab *upgradeLab) restart() {
	lab.drain = &jobDrain{}
	u := &upgrader{hold: lab.drain.hold, asking: lab.drain.ask, lift: lab.drain.lift, now: func() time.Time { return lab.at }, log: slog.New(slog.NewTextHandler(&lab.logs, nil)), dir: lab.dir,
		running: lab.running,
		outdated: func(root string) *release.Outdated {
			if n := lab.newest[root]; n != "" && n != lab.running {
				return &release.Outdated{Running: lab.running, Newest: n}
			}
			return nil
		},
		auto:    func(root string) bool { return lab.auto[root] },
		writing: func() int { return lab.writes },
		tell: func(e Entry, title, text string, acts []actions.Action) (string, error) {
			lab.threads = append(lab.threads, e.Root+": "+title+"\n"+text)
			lab.acts = append(lab.acts, acts)
			return "TH-0001", nil
		},
		journal: func(e hostapi.Entry) { lab.journal = append(lab.journal, e) },
	}
	if !lab.underNo {
		u.upgrade = func(_ context.Context, version string) (bool, error) {
			lab.asked = append(lab.asked, version)
			if lab.asking != nil {
				lab.asking()
			}
			return lab.refuse == nil, lab.refuse
		}
	}
	if lab.public != nil {
		u.published = func(context.Context) ([]string, error) {
			lab.checked++
			return slices.Collect(maps.Keys(lab.public)), lab.unlisted
		}
	}
	if lab.repos {
		u.threadsOf, u.resolve = upgradeThreadsOn, resolveUpgradeThread(u.now)
	}
	lab.upgrader = u
}

// project is a project with a repository of its own, whose threads the
// upgrader lists and resolves from now on: its root, under which it is
// served, and its repository.
func (lab *upgradeLab) project() (string, *workitem.Repo) {
	lab.t.Helper()
	root := lab.t.TempDir()
	if err := os.WriteFile(filepath.Join(root, manifest.File), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	for _, d := range []string{"wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			lab.t.Fatal(err)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		lab.t.Fatal(err)
	}
	lab.repos = true
	lab.restart()
	return root, repo
}

// thread opens a thread on repo's manifest, titled title, by author.
func (lab *upgradeLab) thread(repo *workitem.Repo, title, author string) string {
	lab.t.Helper()
	th, err := threads.New(repo, threads.NewOptions{Title: title, On: manifest.File, Author: author, Text: "Opened by the test.", Now: lab.at})
	if err != nil {
		lab.t.Fatal(err)
	}
	return th.ID
}

// upgradeThreadTitle is the title of the upgrade thread for flai newest,
// opened while flai serve ran running.
func upgradeThreadTitle(running, newest string) string {
	return upgradeTitle(&release.Outdated{Running: running, Newest: newest})
}

// threadState answers whether repo's thread id is open, and its last entry.
func (lab *upgradeLab) threadState(repo *workitem.Repo, id string) (bool, threads.Entry) {
	lab.t.Helper()
	th, err := threads.Get(repo, id)
	if err != nil {
		lab.t.Fatal(err)
	}
	entries := th.Entries()
	return th.Open(), entries[len(entries)-1]
}

// upgradeActWants fails t unless acts, a thread's actions, hold Upgrade
// flai to version alone: host.upgrade with the bare version, asked first,
// and followed through the Host page's upgrade watch (ADR-0402).
func upgradeActWants(t *testing.T, acts []actions.Action, version string) {
	t.Helper()
	if len(acts) != 1 {
		t.Fatalf("the thread carries %d actions, want Upgrade flai alone: %+v", len(acts), acts)
	}
	a := acts[0]
	if a.Method != "host.upgrade" || a.Params["version"] != version || len(a.Params) != 1 || a.Label != "Upgrade flai" || a.Follow.Kind != actions.FollowUpgrade || !strings.Contains(a.Confirm, version) {
		t.Errorf("the thread's action is %+v, want host.upgrade to %s, labelled Upgrade flai, asked first and followed as an upgrade", a, version)
	}
}

// upgradeActNoCommand fails t when text, a thread's words, tells the
// operator to type the upgrade, which its button does (ADR-0402 § 3).
func upgradeActNoCommand(t *testing.T, text string) {
	t.Helper()
	if strings.Contains(text, "flai host upgrade") || !strings.Contains(text, "**Upgrade flai**") {
		t.Errorf("the thread names a command to upgrade with, or not its button:\n%s", text)
	}
}

// publishing has flai serve look at the published releases before it opens
// a thread: none is published until the test says so.
func (lab *upgradeLab) publishing() {
	lab.public = map[string]bool{}
	lab.restart()
}

func (lab *upgradeLab) look(roots ...string) {
	served := make([]Entry, 0, len(roots))
	for _, r := range roots {
		served = append(served, Entry{Key: r, Root: r})
	}
	lab.upgrader.look(context.Background(), served)
}

func (lab *upgradeLab) after(d time.Duration) { lab.at = lab.at.Add(d) }

// draining answers the release the upgrade waits on the drain for, "" when
// none waits.
func (lab *upgradeLab) draining() string {
	version, holding := lab.drain.holding()
	if holding && version == "" {
		lab.t.Fatal("the drain holds for no release")
	}
	return version
}

// I-0141, S-0387: a flai serve already running when the project's history
// gains a newer flai release finds it on its next minute's look and, with
// auto-upgrade on, asks the host for that release once, logs it, and
// journals it as a host action.
func TestARunningServeUpgradesToAReleaseTaggedAfterItStarted(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.48.0"
	lab.look("harbour")
	if len(lab.asked) != 0 || len(lab.threads) != 0 {
		t.Fatalf("a serve as new as its project asked %v and told %v", lab.asked, lab.threads)
	}
	lab.newest["harbour"] = "1.49.0" // the release lands while it runs
	lab.after(30 * time.Second)
	lab.look("harbour")
	if len(lab.asked) != 0 {
		t.Fatalf("looked again before the minute was up: %v", lab.asked)
	}
	lab.after(30 * time.Second)
	lab.look("harbour")
	if strings.Join(lab.asked, " ") != "1.49.0" {
		t.Fatalf("the host was asked for %v, want 1.49.0", lab.asked)
	}
	logs := lab.logs.String()
	if !strings.Contains(logs, `level=INFO msg="flai upgrade asked"`) || !strings.Contains(logs, "running=1.48.0") || !strings.Contains(logs, "newest=1.49.0") {
		t.Errorf("the ask is logged with both versions:\n%s", logs)
	}
	if len(lab.journal) != 1 || lab.journal[0].Action != hostapi.ActionAutoUpgrade || lab.journal[0].Outcome != "done" || lab.journal[0].Root != "harbour" {
		t.Errorf("the ask is journalled as the auto-upgrade host action: %+v", lab.journal)
	}
	if len(lab.threads) != 0 {
		t.Errorf("an upgrade asked for also asked the operator: %v", lab.threads)
	}
}

// ADR-0158: a project flai serve starts to serve is looked at at once, not
// a minute later.
func TestANewlyServedProjectIsLookedAtAtOnce(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.auto["quay"] = true
	lab.look("harbour")
	lab.newest["quay"] = "1.49.0"
	lab.after(time.Second)
	lab.look("harbour", "quay")
	if strings.Join(lab.asked, " ") != "1.49.0" {
		t.Errorf("the host was asked for %v when quay was first served", lab.asked)
	}
}

// ADR-0158: where several projects with auto-upgrade on are behind, the host
// is asked once, for the highest of their releases; one with auto-upgrade
// off is asked about on its own thread.
func TestTheHighestReleaseIsAskedFor(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.auto["harbour"], lab.auto["quay"] = true, true
	lab.newest["harbour"], lab.newest["quay"], lab.newest["dock"] = "1.49.2", "1.50.0", "1.51.0"
	lab.look("harbour", "quay", "dock")
	if strings.Join(lab.asked, " ") != "1.50.0" {
		t.Errorf("the host was asked for %v, want the highest of the auto-upgrade projects', 1.50.0", lab.asked)
	}
	if len(lab.threads) != 1 || !strings.HasPrefix(lab.threads[0], "dock: ") {
		t.Errorf("the project with auto-upgrade off is asked about on a thread: %v", lab.threads)
	}
}

// ADR-0158: no upgrade is asked while a dashboard write runs in flai serve's
// process; the next minute's look asks once it has ended.
func TestTheUpgradeWaitsForADashboardWrite(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	lab.writes = 1
	lab.look("harbour")
	if len(lab.asked) != 0 {
		t.Fatalf("asked for %v while a write ran", lab.asked)
	}
	if !strings.Contains(lab.logs.String(), `msg="flai upgrade waits for a dashboard write"`) {
		t.Errorf("the wait is logged:\n%s", lab.logs.String())
	}
	lab.writes = 0
	lab.after(time.Minute)
	lab.look("harbour")
	if strings.Join(lab.asked, " ") != "1.49.0" {
		t.Errorf("once the write ended the host was asked for %v", lab.asked)
	}
}

// ADR-0158: a refused release, tagged but not yet published say, is logged
// at warn and asked for again no sooner than 15 minutes later; still not
// installed an hour after the first ask, the operator is asked on a thread
// naming the last refusal, once, and the asks go on every 15 minutes.
func TestARefusedUpgradeIsAskedAgainEveryQuarterHourAndToldAfterAnHour(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	lab.refuse = errors.New("flai 1.49.0 is not published; published are 1.48.0")
	lab.look("harbour")
	logs := lab.logs.String()
	if len(lab.asked) != 1 || !strings.Contains(logs, `level=WARN msg="flai upgrade refused"`) || !strings.Contains(logs, "not published") {
		t.Fatalf("the refusal is logged at warn: asked %v\n%s", lab.asked, logs)
	}
	if len(lab.journal) != 1 || lab.journal[0].Outcome != "failed" {
		t.Errorf("the refusal is journalled: %+v", lab.journal)
	}
	for range 14 {
		lab.after(time.Minute)
		lab.look("harbour")
	}
	if len(lab.asked) != 1 {
		t.Fatalf("asked again within 15 minutes: %v", lab.asked)
	}
	lab.after(time.Minute)
	lab.look("harbour")
	if len(lab.asked) != 2 {
		t.Fatalf("not asked again 15 minutes later: %v", lab.asked)
	}
	for range 44 {
		lab.after(time.Minute)
		lab.look("harbour")
	}
	if len(lab.threads) != 0 {
		t.Fatalf("told before the hour was up: %v", lab.threads)
	}
	lab.refuse = errors.New("flai 1.49.0 has no signature that verifies")
	lab.after(time.Minute)
	lab.look("harbour")
	if len(lab.asked) != 5 {
		t.Errorf("asked %d times in the hour, want at the start and every 15 minutes: %v", len(lab.asked), lab.asked)
	}
	if len(lab.threads) != 1 || !strings.Contains(lab.threads[0], "no signature that verifies") {
		t.Fatalf("an hour on, the operator is told the last refusal: %v", lab.threads)
	}
	upgradeActNoCommand(t, lab.threads[0])
	upgradeActWants(t, lab.acts[0], "1.49.0")
	for range 30 {
		lab.after(time.Minute)
		lab.look("harbour")
	}
	if len(lab.threads) != 1 || len(lab.asked) != 7 {
		t.Errorf("the thread is opened once and the asks go on every 15 minutes: %d threads, asked %v", len(lab.threads), lab.asked)
	}
}

// ADR-0158: with auto-upgrade off, the operator is asked on one thread per
// project and release, naming both versions and both ways to catch up, the
// button Upgrade flai it carries and, in a shell, auto-upgrade (ADR-0402 §
// 4); no
// later look opens it again, nor does a restart of flai serve, which reads
// the record; a newer release opens a new one.
func TestWithAutoUpgradeOffTheOperatorIsAskedOncePerRelease(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.newest["harbour"] = "1.49.0"
	lab.look("harbour")
	if len(lab.asked) != 0 {
		t.Errorf("asked the host with auto-upgrade off: %v", lab.asked)
	}
	if len(lab.threads) != 1 {
		t.Fatalf("threads: %v", lab.threads)
	}
	th := lab.threads[0]
	for _, want := range []string{"harbour: ", "1.48.0", "1.49.0", "**Upgrade flai**", "flai serve enable auto-upgrade", "in a shell"} {
		if !strings.Contains(th, want) {
			t.Errorf("the thread says %q:\n%s", want, th)
		}
	}
	upgradeActNoCommand(t, th)
	upgradeActWants(t, lab.acts[0], "1.49.0")
	for range 3 {
		lab.after(time.Minute)
		lab.look("harbour")
	}
	lab.restart()
	lab.after(time.Minute)
	lab.look("harbour")
	if len(lab.threads) != 1 {
		t.Fatalf("asked again about the same release, a restart included: %v", lab.threads)
	}
	lab.newest["harbour"] = "1.50.0"
	lab.after(time.Minute)
	lab.look("harbour")
	if len(lab.threads) != 2 || !strings.Contains(lab.threads[1], "1.50.0") {
		t.Fatalf("a newer release asks again: %v", lab.threads)
	}
	upgradeActWants(t, lab.acts[1], "1.50.0")
	if asks, err := lab.dir.upgradeAsks(); err != nil || asks["harbour"] != "1.50.0" {
		t.Errorf("the record holds the release asked about: %v %v", asks, err)
	}
}

// ADR-0158: a flai serve run outside flai host has no host to ask, so with
// auto-upgrade on it asks the operator on the thread, saying why.
func TestOutsideAHostTheOperatorIsAskedInstead(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.underNo = true
	lab.restart()
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	lab.look("harbour")
	if len(lab.threads) != 1 || !strings.Contains(lab.threads[0], "outside flai host") || strings.Contains(lab.threads[0], "flai serve enable auto-upgrade") {
		t.Fatalf("the operator is asked, told why: %v", lab.threads)
	}
	upgradeActWants(t, lab.acts[0], "1.49.0")
}

// ADR-0158: a development build is never behind, as FlaiOutdated holds, so
// it asks nothing and tells no one.
func TestADevelopmentBuildAsksNothing(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.upgrader.outdated = func(root string) *release.Outdated { return release.FlaiOutdated(nil, root, "dev") }
	lab.auto["harbour"] = true
	lab.look("harbour")
	lab.after(time.Minute)
	lab.look("harbour")
	if len(lab.asked) != 0 || len(lab.threads) != 0 {
		t.Errorf("a dev build asked %v and told %v", lab.asked, lab.threads)
	}
}

// I-0149, ADR-0161: a release is tagged minutes before it is published, and
// the host refuses one that is not, so the thread waits: no thread and no
// record while it is not published, and the next minute's look once it is
// opens it, naming the release.
func TestTheUpgradeThreadWaitsForTheReleaseToBePublished(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.publishing()
	lab.newest["harbour"] = "1.49.0"
	lab.look("harbour")
	if len(lab.threads) != 0 {
		t.Fatalf("a thread named a release not yet published: %v", lab.threads)
	}
	if asks, err := lab.dir.upgradeAsks(); err != nil || len(asks) != 0 {
		t.Fatalf("a release not yet published was recorded as asked about: %v %v", asks, err)
	}
	if logs := lab.logs.String(); !strings.Contains(logs, `level=INFO msg="flai upgrade thread waits for the release to be published"`) || !strings.Contains(logs, "newest=1.49.0") {
		t.Errorf("the wait is logged:\n%s", logs)
	}
	lab.after(time.Minute)
	lab.look("harbour")
	if len(lab.threads) != 0 {
		t.Fatalf("asked before the release was published: %v", lab.threads)
	}
	lab.public["1.49.0"] = true
	lab.after(time.Minute)
	lab.look("harbour")
	if len(lab.threads) != 1 || !strings.Contains(lab.threads[0], "**Upgrade flai** installs flai 1.49.0") {
		t.Fatalf("once published, the next look asks: %v", lab.threads)
	}
	upgradeActWants(t, lab.acts[0], "1.49.0")
	if asks, err := lab.dir.upgradeAsks(); err != nil || asks["harbour"] != "1.49.0" {
		t.Errorf("the record holds the release asked about: %v %v", asks, err)
	}
}

// ADR-0161: when the published releases cannot be listed, the thread opens
// as before, and the failure is logged at warn.
func TestTheUpgradeThreadOpensWhenThePublishedReleasesCannotBeListed(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.publishing()
	lab.unlisted = errors.New("list the flai/v releases of bytepunx/system-flow: 503")
	lab.newest["harbour"] = "1.49.0"
	lab.look("harbour")
	if len(lab.threads) != 1 {
		t.Fatalf("a failed listing kept the thread back: %v", lab.threads)
	}
	if logs := lab.logs.String(); !strings.Contains(logs, "level=WARN") || !strings.Contains(logs, "503") {
		t.Errorf("the failed listing is logged at warn:\n%s", logs)
	}
}

// ADR-0161: a release found published is not looked for again, as for a
// second project behind it.
func TestAPublishedReleaseIsNotLookedForAgain(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.publishing()
	lab.public["1.49.0"] = true
	lab.newest["harbour"] = "1.49.0"
	lab.look("harbour")
	lab.newest["quay"] = "1.49.0"
	lab.after(time.Minute)
	lab.look("harbour", "quay")
	if len(lab.threads) != 2 {
		t.Fatalf("each project is asked on its own thread: %v", lab.threads)
	}
	if lab.checked != 1 {
		t.Errorf("looked for the published release %d times, want once", lab.checked)
	}
}

// ADR-0161, ADR-0392 §4 and §5: the thread an hour of the host's refusals
// opens, with auto-upgrade on, is not held for the release to be published:
// it names the host's last refusal, which says why the release is not
// installed. Asked without knowing whether the release is published, as the
// releases cannot be listed, the host is asked every 15 minutes, each ask
// looking once and the thread not at all.
func TestTheThreadAfterAnHourOfRefusalsDoesNotWaitForPublication(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.publishing()
	lab.unlisted = errors.New("list the flai/v releases of bytepunx/system-flow: 503")
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	lab.refuse = errors.New("flai 1.49.0 is not published; published are 1.48.0")
	for range 61 {
		lab.look("harbour")
		lab.after(time.Minute)
	}
	if len(lab.threads) != 1 || !strings.Contains(lab.threads[0], "is not published") {
		t.Fatalf("an hour of refusals tells the operator the host's answer: %v", lab.threads)
	}
	if len(lab.asked) != 5 || lab.checked != len(lab.asked) {
		t.Errorf("asked %v every 15 minutes, looking for the release %d times, want once for each ask and not for the thread", lab.asked, lab.checked)
	}
	if logs := lab.logs.String(); !strings.Contains(logs, `level=WARN msg="flai upgrade asked without knowing the release is published"`) {
		t.Errorf("the ask without knowing is logged at warn:\n%s", logs)
	}
}

// I-0471, ADR-0392 §1–§3: a release is tagged minutes before it is
// published, and the host refuses one that is not; flai serve asked anyway
// and then held the next ask for 15 minutes, leaving the host a release
// behind. While the release is not published a look asks the host nothing,
// records no attempt, and holds no job; the first look once it is asks at
// once, each look having looked for the release once until then.
func TestTheUpgradeWaitsForTheReleaseToBePublished(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.publishing()
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	lab.drain.begin() // a close-out runs: the drain would hold
	for range 3 {
		lab.look("harbour")
		lab.after(time.Minute)
	}
	if len(lab.asked) != 0 {
		t.Fatalf("asked the host for %v before the release was published", lab.asked)
	}
	if att := lab.upgrader.attempts["1.49.0"]; att != nil {
		t.Errorf("an attempt was recorded for a release not yet published: %+v", att)
	}
	if got := lab.draining(); got != "" {
		t.Errorf("the drain holds for %q while the release is not published", got)
	}
	if !lab.drain.begin() {
		t.Error("a job could not start while the release was not published")
	}
	lab.drain.end()
	lab.drain.end()
	logs := lab.logs.String()
	if n := strings.Count(logs, `level=INFO msg="flai upgrade waits for the release to be published"`); n != 3 || !strings.Contains(logs, "running=1.48.0 newest=1.49.0") {
		t.Errorf("each look logs the wait with both versions (%d times):\n%s", n, logs)
	}
	if len(lab.journal) != 0 || len(lab.threads) != 0 {
		t.Errorf("a release not yet published was journalled %+v or told %v", lab.journal, lab.threads)
	}
	lab.public["1.49.0"] = true
	lab.look("harbour")
	if strings.Join(lab.asked, " ") != "1.49.0" {
		t.Fatalf("the first look once the release is published asked the host for %v, want 1.49.0 at once", lab.asked)
	}
	lab.after(time.Minute)
	lab.look("harbour")
	if lab.checked != 4 {
		t.Errorf("looked for the release %d times, want once a look until it was found published", lab.checked)
	}
}

// ADR-0392 §4: with no lookup of the published releases wired, the host is
// asked at once, as before.
func TestTheUpgradeIsAskedWithNoPublishedLookup(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	lab.look("harbour")
	if strings.Join(lab.asked, " ") != "1.49.0" {
		t.Fatalf("the host was asked for %v, want 1.49.0", lab.asked)
	}
	if strings.Contains(lab.logs.String(), "published") {
		t.Errorf("no lookup wired, yet publication was logged:\n%s", lab.logs.String())
	}
}

// ADR-0392 §4: when the published releases cannot be listed, the host is
// asked as before, the failure logged at warn.
func TestTheUpgradeIsAskedWhenThePublishedReleasesCannotBeListed(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.publishing()
	lab.unlisted = errors.New("list the flai/v releases of bytepunx/system-flow: 503")
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	lab.look("harbour")
	if strings.Join(lab.asked, " ") != "1.49.0" {
		t.Fatalf("a failed listing kept the ask back: asked %v", lab.asked)
	}
	if logs := lab.logs.String(); !strings.Contains(logs, `level=WARN msg="flai upgrade asked without knowing the release is published"`) || !strings.Contains(logs, "503") {
		t.Errorf("the failed listing is logged at warn:\n%s", logs)
	}
}

// ADR-0392: while flai serve stops, a look asks the host nothing, though
// the release is published.
func TestTheUpgradeIsNotAskedWhileServeStops(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.publishing()
	lab.public["1.49.0"] = true
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	lab.upgrader.look(ctx, []Entry{{Key: "harbour", Root: "harbour"}})
	if len(lab.asked) != 0 {
		t.Errorf("asked the host for %v while serve stopped", lab.asked)
	}
	if got := lab.draining(); got != "" {
		t.Errorf("the drain holds for %q while serve stopped", got)
	}
}

// I-0388, ADR-0320 §1: an upgrade due while a verify pass runs a job is not
// asked; the wait is logged once, the passes may start no job meanwhile, and
// the first look after the job ended asks, letting them start jobs again.
func TestTheUpgradeWaitsForTheVerifyPassJobs(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	if !lab.drain.begin() {
		t.Fatal("a job could not start before any upgrade was due")
	}
	lab.look("harbour")
	lab.after(time.Minute)
	lab.look("harbour")
	if len(lab.asked) != 0 {
		t.Fatalf("asked for %v while a close-out job ran", lab.asked)
	}
	if got := lab.draining(); got != "1.49.0" {
		t.Errorf("the drain holds for %q, want 1.49.0", got)
	}
	if lab.drain.begin() {
		t.Error("a job started while the upgrade waited on the drain")
	}
	logs := lab.logs.String()
	if n := strings.Count(logs, `level=INFO msg="flai upgrade waits for a job or an assistant turn"`); n != 1 || !strings.Contains(logs, " jobs=1 kluster_jobs=0") || !strings.Contains(logs, "newest=1.49.0") {
		t.Errorf("the wait is logged once, with the jobs running (%d times):\n%s", n, logs)
	}
	lab.drain.end()
	lab.after(time.Minute)
	lab.look("harbour")
	if strings.Join(lab.asked, " ") != "1.49.0" {
		t.Fatalf("once the job ended the host was asked for %v", lab.asked)
	}
	// the host took it and restarts flai serve, so no job starts until then
	if got := lab.draining(); got != "1.49.0" {
		t.Errorf("the drain holds for %q once the host took the ask, want 1.49.0", got)
	}
	if lab.drain.begin() {
		t.Error("a job may start between the ask the host took and its restart")
	}
}

// I-0431, ADR-0335 §4: an upgrade due while a kluster pass runs a job is not
// asked, the wait logged once with the jobs running and the kluster passes'
// share; no job of either pass starts meanwhile, and the first look after
// the job ended asks.
func TestTheUpgradeWaitsForTheKlusterPassJobs(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	if !lab.drain.beginKluster() {
		t.Fatal("a kluster job could not start before any upgrade was due")
	}
	lab.look("harbour")
	lab.after(time.Minute)
	lab.look("harbour")
	if len(lab.asked) != 0 {
		t.Fatalf("asked for %v while a kluster job ran", lab.asked)
	}
	if lab.drain.beginKluster() || lab.drain.begin() {
		t.Error("a job started while the upgrade waited on the drain")
	}
	logs := lab.logs.String()
	if n := strings.Count(logs, `level=INFO msg="flai upgrade waits for a job or an assistant turn"`); n != 1 || !strings.Contains(logs, " jobs=1 kluster_jobs=1") {
		t.Errorf("the wait is logged once, with the jobs running and the kluster passes' share (%d times):\n%s", n, logs)
	}
	lab.drain.endKluster()
	lab.after(time.Minute)
	lab.look("harbour")
	if strings.Join(lab.asked, " ") != "1.49.0" {
		t.Fatalf("once the kluster job ended the host was asked for %v", lab.asked)
	}
	if lab.drain.beginKluster() {
		t.Error("a kluster job may start between the ask the host took and its restart")
	}
}

// ADR-0320 §4, ADR-0335 §4: 45 minutes from the look that first found the
// upgrade waiting on a job, it is asked with the jobs still running, a
// close-out and a kluster job, logged at warn with both counted.
func TestTheUpgradeStopsWaitingForTheJobsAfter45Minutes(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	lab.drain.begin()
	lab.drain.beginKluster()
	lab.look("harbour")
	for range 44 {
		lab.after(time.Minute)
		lab.look("harbour")
	}
	if len(lab.asked) != 0 {
		t.Fatalf("asked for %v within 45 minutes of the wait", lab.asked)
	}
	lab.after(time.Minute)
	lab.look("harbour")
	if strings.Join(lab.asked, " ") != "1.49.0" {
		t.Fatalf("45 minutes on the host was asked for %v", lab.asked)
	}
	if logs := lab.logs.String(); !strings.Contains(logs, `level=WARN msg="flai upgrade stops waiting for jobs and assistant turns"`) || !strings.Contains(logs, " jobs=2 kluster_jobs=1") {
		t.Errorf("the end of the wait is logged at warn with the jobs running:\n%s", logs)
	}
	if got := lab.draining(); got != "1.49.0" {
		t.Errorf("the drain holds for %q once the host took the ask, want 1.49.0", got)
	}
}

// ADR-0320 §2 and §3: an upgrade the host refuses, or one no longer due,
// lifts the drain, so that the requests it held go back.
func TestTheDrainLiftsWhenTheHostRefusesOrNoUpgradeIsDue(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	lab.refuse = errors.New("flai 1.49.0 is not published; published are 1.48.0")
	lab.look("harbour")
	if len(lab.asked) != 1 {
		t.Fatalf("asked for %v", lab.asked)
	}
	if got := lab.draining(); got != "" {
		t.Errorf("the drain holds for %q after the host refused", got)
	}

	lab = newUpgradeLab(t)
	lab.auto["harbour"] = true
	lab.newest["harbour"] = "1.49.0"
	lab.drain.begin()
	lab.look("harbour")
	if got := lab.draining(); got != "1.49.0" {
		t.Fatalf("the drain holds for %q, want 1.49.0", got)
	}
	lab.running = "1.49.0" // caught up meanwhile
	lab.after(time.Minute)
	lab.look("harbour")
	if got := lab.draining(); got != "" || len(lab.asked) != 0 {
		t.Errorf("no upgrade is due, yet the drain holds for %q, asked %v", got, lab.asked)
	}
}

// I-0471, ADR-0392 §6: an upgrade thread stayed open once its release was
// installed, as TH-1272 and TH-1442 did. The first look at a project after
// flai serve starts resolves, as flai serve and naming the flai installed,
// each open upgrade thread on its system-flow.yaml by flai serve for a
// release at or below the flai it runs, answered ones among them, and leaves
// one for a newer release, one on another subject, one by someone else, and
// one the operator resolved; later looks, and a later start, resolve nothing
// more.
func TestTheUpgradeThreadIsResolvedOnceItsReleaseIsInstalled(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.running = "1.49.0"
	root, repo := lab.project()
	older := lab.thread(repo, upgradeThreadTitle("1.47.0", "1.48.0"), upgradeAuthor)
	same := lab.thread(repo, upgradeThreadTitle("1.48.0", "1.49.0"), upgradeAuthor)
	if th, err := threads.Reply(repo, same, "alex", "On it.", lab.at); err != nil || th.Status != "answered" {
		t.Fatalf("the reply to the upgrade thread: %v, %+v", err, th)
	}
	newer := lab.thread(repo, upgradeThreadTitle("1.48.0", "1.50.0"), upgradeAuthor)
	other := lab.thread(repo, "flai serve could not reach the forge", upgradeAuthor)
	byOperator := lab.thread(repo, upgradeThreadTitle("1.46.0", "1.47.0"), "alex")
	byHand := lab.thread(repo, upgradeThreadTitle("1.45.0", "1.46.0"), upgradeAuthor)
	if _, err := threads.Resolve(repo, byHand, "alex", "Upgraded by hand.", lab.at); err != nil {
		t.Fatal(err)
	}
	lab.after(time.Minute)
	lab.look(root)
	for id, version := range map[string]string{older: "1.48.0", same: "1.49.0"} {
		open, last := lab.threadState(repo, id)
		if open || last.Author != upgradeAuthor || !strings.Contains(last.Text, "flai 1.49.0 is installed, at or above flai "+version) || !strings.Contains(last.Text, "ADR-0392") {
			t.Errorf("the thread for flai %s is open %v, last written by %s: %q; want it resolved by flai serve, naming flai 1.49.0", version, open, last.Author, last.Text)
		}
	}
	for what, id := range map[string]string{"for a newer release": newer, "on another subject": other, "by the operator": byOperator} {
		if open, last := lab.threadState(repo, id); !open || last.Text != "Opened by the test." {
			t.Errorf("the thread %s is open %v, last saying %q; want it untouched", what, open, last.Text)
		}
	}
	if _, last := lab.threadState(repo, byHand); last.Author != "alex" {
		t.Errorf("the thread the operator resolved was written again by %s: %q", last.Author, last.Text)
	}
	logs := lab.logs.String()
	if n := strings.Count(logs, `level=INFO msg="flai upgrade thread resolved"`); n != 2 || !strings.Contains(logs, "thread="+older+" release=1.48.0 running=1.49.0") {
		t.Errorf("each thread resolved is logged with its release and the flai running (%d times):\n%s", n, logs)
	}
	before, err := os.ReadFile(threadPath(t, repo, newer))
	if err != nil {
		t.Fatal(err)
	}
	stray := lab.thread(repo, upgradeThreadTitle("1.47.0", "1.48.0"), upgradeAuthor)
	lab.after(time.Minute)
	lab.look(root)
	if open, _ := lab.threadState(repo, stray); !open {
		t.Error("a later look than the first resolved an upgrade thread")
	}
	lab.restart()
	lab.look(root)
	if open, _ := lab.threadState(repo, stray); open {
		t.Error("the first look after a restart left an upgrade thread for an installed release open")
	}
	after, err := os.ReadFile(threadPath(t, repo, newer))
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Errorf("the thread for a newer release was written:\n%s", after)
	}
	if n := strings.Count(lab.logs.String(), `msg="flai upgrade thread resolved"`); n != 3 {
		t.Errorf("resolved %d threads in all, want the two on the first start and the one on the second:\n%s", n, lab.logs.String())
	}
}

// ADR-0402 § 2: the upgrade thread flai serve opens on the project's
// system-flow.yaml carries Upgrade flai for the newest release, read back
// from the thread as the dashboard reads it, beside words that name the
// button and keep auto-upgrade's command, a shell step, as words.
func TestTheUpgradeThreadCarriesUpgradeFlai(t *testing.T) {
	lab := newUpgradeLab(t)
	root, repo := lab.project()
	lab.upgrader.tell = upgradeThread(lab.upgrader.now)
	lab.newest[root] = "1.49.0"
	lab.look(root)
	all, err := threads.For(repo, manifest.File)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Fatalf("%d threads on system-flow.yaml, want the upgrade thread", len(all))
	}
	th := all[0]
	opening := th.Entries()[0]
	if th.Title != upgradeThreadTitle("1.48.0", "1.49.0") || opening.Author != upgradeAuthor {
		t.Errorf("the thread is %q by %s", th.Title, opening.Author)
	}
	upgradeActWants(t, opening.Actions, "1.49.0")
	upgradeActNoCommand(t, opening.Text)
	if !strings.Contains(opening.Text, "flai serve enable auto-upgrade") || strings.Contains(opening.Text, "flai-actions") {
		t.Errorf("the thread's words lose auto-upgrade's shell command, or show the actions block:\n%s", opening.Text)
	}
}

// threadPath is the file of repo's thread id.
func threadPath(t *testing.T, repo *workitem.Repo, id string) string {
	t.Helper()
	th, err := threads.Get(repo, id)
	if err != nil {
		t.Fatal(err)
	}
	return th.Path
}

// ADR-0392 §6: an upgrade thread that cannot be resolved is logged at warn
// and left open, and the next start resolves it.
func TestAnUpgradeThreadNotResolvedIsLeftForTheNextStart(t *testing.T) {
	lab := newUpgradeLab(t)
	lab.running = "1.49.0"
	root, repo := lab.project()
	id := lab.thread(repo, upgradeThreadTitle("1.48.0", "1.49.0"), upgradeAuthor)
	lab.upgrader.resolve = func(Entry, string, string) error { return errors.New("wip/threads is read-only") }
	lab.look(root)
	if open, _ := lab.threadState(repo, id); !open {
		t.Fatal("a thread that could not be resolved is resolved")
	}
	if logs := lab.logs.String(); !strings.Contains(logs, `level=WARN msg="flai upgrade thread not resolved"`) || !strings.Contains(logs, "read-only") || !strings.Contains(logs, "thread="+id) {
		t.Errorf("the failure is logged at warn with the thread:\n%s", logs)
	}
	lab.restart()
	lab.look(root)
	if open, _ := lab.threadState(repo, id); open {
		t.Error("the next start left the thread open")
	}
}

// ADR-0392 §6: a development build compares with no release, so it resolves
// no upgrade thread.
func TestADevelopmentBuildResolvesNoUpgradeThread(t *testing.T) {
	for _, running := range []string{"dev", "", "0.0.0-SNAPSHOT-abc1234"} {
		lab := newUpgradeLab(t)
		lab.running = running
		root, repo := lab.project()
		id := lab.thread(repo, upgradeThreadTitle("1.48.0", "1.49.0"), upgradeAuthor)
		lab.look(root)
		if open, _ := lab.threadState(repo, id); !open {
			t.Errorf("flai %q resolved an upgrade thread", running)
		}
		if strings.Contains(lab.logs.String(), "upgrade thread") {
			t.Errorf("flai %q logged on upgrade threads:\n%s", running, lab.logs.String())
		}
	}
}

// ADR-0392 §6: the release an upgrade thread asks for is read back from the
// title upgradeTitle writes, and from nothing else.
func TestTheUpgradeThreadsReleaseIsReadFromItsTitle(t *testing.T) {
	if got, ok := upgradeTitleRelease(upgradeThreadTitle("1.101.4", "1.102.0")); !ok || got != "1.102.0" {
		t.Errorf("read %q, %v from the title upgradeTitle writes, want 1.102.0", got, ok)
	}
	for _, title := range []string{
		"The host's flai 1.101.4 is older than flai next in this project's history",
		"The host's flai 1.101.4 is older than flai 1.102.0 in this project's history, again",
		"flai serve could not reach the forge",
	} {
		if got, ok := upgradeTitleRelease(title); ok {
			t.Errorf("read %q from %q, which is no upgrade thread's title", got, title)
		}
	}
}
