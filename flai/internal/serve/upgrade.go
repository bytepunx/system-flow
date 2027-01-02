package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// Catching up with the projects it serves (S-0387, ADR-0158, I-0141). Every
// minute, and as soon as it serves a project it had not, flai serve asks
// release.FlaiOutdated whether its flai is older than the newest flai/vX.Y.Z
// tag in each served project's history. For a project behind it with the
// shell-only host action auto-upgrade on, it asks the host it runs under to
// install that release, the highest where several are behind, and restart
// on it; never while a dashboard write runs in its process, which the
// restart would cut, and only once the release is published (ADR-0392,
// I-0471): a release is tagged minutes before its binaries are, and the host
// refuses one that is not, so while it is not each look asks the host
// nothing and holds no job, and the first look after it is asks at once.
// When the published releases cannot be listed it asks as before. For a
// published release the host refused, or one asked for without knowing it
// is published, it asks again no sooner than 15 minutes after the last ask.
// A project behind it with auto-upgrade off, or
// with it on while flai serve runs under no host, or whose release is still
// not installed an hour after the first ask, gets one thread on its
// system-flow.yaml, carrying the operator's Upgrade flai (ADR-0402), once per
// release, recorded under the serve directory so that no later look and no
// restart opens it again. The thread waits until
// the release is published (ADR-0161): a release is tagged minutes before
// its binaries are, and the host refuses one that is not, so each look asks
// again until it is.
//
// The ask waits too for the jobs the served projects' verify passes run,
// close-outs, rebase and resolves, and state jobs, and for those their
// kluster passes run, deploys, checks runs, teardowns, and promotions, which
// the restart would cut, for at most 45 minutes, and meanwhile the passes
// start none, holding the requests that would start one until after the
// restart (ADR-0320, ADR-0335 §4), but for a kluster job a running state job
// waits on, which starts and is waited for too (S-0923).
//
// It waits in the same way, within the same 45 minutes, for the turns of
// the operator's assistant that flai serve runs for the dashboard. A turn
// starts meanwhile and is waited for too; none starts from the ask until the
// host refuses it or restarts flai serve (ADR-0441).
//
// The flai flai serve runs changes only at a restart, so on its first look
// at each served project it resolves the open upgrade threads it opened on
// the project's system-flow.yaml for a release at or below that flai, found
// by their title, and leaves one for a newer release open; a development
// build resolves none, and one that cannot be resolved waits for the next
// start (ADR-0392 §6, I-0471).
//
// A release that stays not published for an hour, as one whose workflow
// failed does, is told to the operator on a thread of its own
// (releasewait.go, ADR-0421).

const (
	// upgradeEvery is how often the served projects are looked at again.
	upgradeEvery = time.Minute
	// upgradeRetry is the least time between two asks for one release: one
	// published that the host refused, or one asked for without knowing
	// whether it is published (ADR-0392). A release not yet published is not
	// asked for at all, so it never waits this long once it is.
	upgradeRetry = 15 * time.Minute
	// upgradeTellAfter is how long a release asked for may stay not
	// installed before the operator is told on a thread.
	upgradeTellAfter = time.Hour
	// upgradeAuthor opens the thread the operator is asked on.
	upgradeAuthor = "flai serve"
	// upgradeTimeout bounds one ask of the host: it downloads and verifies
	// the release before it answers.
	upgradeTimeout = 6 * time.Minute
	// publishedTimeout bounds one look at the published releases.
	publishedTimeout = 30 * time.Second
	// upgradeDrainLimit is the longest an upgrade waits for the verify and
	// kluster passes' jobs and the assistant's turns to end before it is
	// asked for with them running.
	upgradeDrainLimit = 45 * time.Minute
)

// jobDrain is shared by flai serve's upgrader and the verify and kluster
// passes of every project it serves (ADR-0320, ADR-0335 §4): it counts the
// jobs the passes run, and says whether an upgrade waits for them to end,
// while which no pass starts one. It counts the assistant's turns flai serve
// runs too, which start until the host is asked (ADR-0441). A nil jobDrain
// counts nothing and never holds.
type jobDrain struct {
	mu          sync.Mutex
	jobs        int // every pass's, the kluster passes' among them
	klusterJobs int // the kluster passes' share of jobs
	draining    bool
	version     string // the release the upgrade waits to ask for
	turns       int    // the assistant's turns flai serve runs
	// asked is the release the host is asked for, from the ask until the
	// host refuses it; "" when none is. No turn starts while it is set.
	asked string
}

// begin counts a verify pass's job that starts and reports true, or reports
// false and counts nothing while an upgrade waits on the drain.
func (d *jobDrain) begin() bool { return d.start(false) }

// beginKluster counts a kluster pass's job that starts, as begin does.
func (d *jobDrain) beginKluster() bool { return d.start(true) }

// start counts a job that starts, a kluster pass's when kluster says so, and
// reports true, or reports false and counts nothing while an upgrade waits
// on the drain.
func (d *jobDrain) start(kluster bool) bool {
	if d == nil {
		return true
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.draining {
		return false
	}
	d.jobs++
	if kluster {
		d.klusterJobs++
	}
	return true
}

// beginAwaited counts a kluster pass's job that starts whether or not an
// upgrade waits on the drain: one a running state job waits on, which the
// upgrade waits for in turn, so that it ends before the upgrade is asked for
// (S-0923).
func (d *jobDrain) beginAwaited() {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.jobs++
	d.klusterJobs++
}

// end counts a verify pass's job that ended.
func (d *jobDrain) end() { d.stop(false) }

// endKluster counts a kluster pass's job that ended.
func (d *jobDrain) endKluster() { d.stop(true) }

// stop counts a job that ended, a kluster pass's when kluster says so.
func (d *jobDrain) stop(kluster bool) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.jobs--
	if kluster {
		d.klusterJobs--
	}
}

// beginTurn counts an assistant's turn that starts and reports true, or
// counts nothing and answers the release the host is asked for, and false.
func (d *jobDrain) beginTurn() (release string, ok bool) {
	if d == nil {
		return "", true
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.asked != "" {
		return d.asked, false
	}
	d.turns++
	return "", true
}

// endTurn counts an assistant's turn that ended.
func (d *jobDrain) endTurn() {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.turns--
}

// hold has the passes start no job while the upgrade to version waits, and
// answers how many jobs run, how many of them are the kluster passes', and
// how many of the assistant's turns run. With none of them running it marks
// the host as asked in the same step, so that no turn starts in between.
func (d *jobDrain) hold(version string) (jobs, klusterJobs, turns int) {
	if d == nil {
		return 0, 0, 0
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.draining, d.version, d.asked = true, version, ""
	if d.jobs == 0 && d.turns == 0 {
		d.asked = version
	}
	return d.jobs, d.klusterJobs, d.turns
}

// ask marks the host as asked for version whatever still runs.
func (d *jobDrain) ask(version string) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.asked = version
}

// askedFor is the release the host is asked for, "" when none is.
func (d *jobDrain) askedFor() string {
	if d == nil {
		return ""
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.asked
}

// lift lets the passes start jobs, and the assistant turns, again.
func (d *jobDrain) lift() {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.draining, d.version, d.asked = false, "", ""
}

// holding answers the release an upgrade waits on the drain to ask for, and
// whether one does.
func (d *jobDrain) holding() (string, bool) {
	if d == nil {
		return "", false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.version, d.draining
}

// HostUpgrade asks the host flai serve runs under to install the flai
// release version, as flai host upgrade --version does, and answers whether
// it installed it and so restarts.
type HostUpgrade func(ctx context.Context, version string) (restarting bool, err error)

func (d Dir) upgradeAsksFile() string { return filepath.Join(string(d), "upgrade-asks.json") }

// upgradeAsks reads the newest flai release the operator was asked to
// upgrade to, by project root; none is an empty map.
func (d Dir) upgradeAsks() (map[string]string, error) {
	out := map[string]string{}
	data, err := os.ReadFile(d.upgradeAsksFile())
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("%s: %w", d.upgradeAsksFile(), err)
	}
	return out, nil
}

// recordUpgradeAsk records that the operator was asked to upgrade to version
// for the project at root.
func (d Dir) recordUpgradeAsk(root, version string) error {
	all, err := d.upgradeAsks()
	if err != nil {
		return err
	}
	all[root] = version
	return d.write(d.upgradeAsksFile(), all)
}

// upgradeAttempt is what became of the asks for one release.
type upgradeAttempt struct {
	first, last time.Time
	refusal     string // the host's last refusal, "" when it took the ask
}

// upgrader looks at the served projects' flai releases and catches up or
// asks; its dependencies are funcs so that it is tested without a host, git,
// or a repository.
type upgrader struct {
	now       func() time.Time
	log       *slog.Logger
	dir       Dir
	outdated  func(root string) *release.Outdated
	auto      func(root string) bool
	upgrade   HostUpgrade // nil when flai serve runs under no host
	writing   func() int
	tell      func(e Entry, title, text string, acts []actions.Action) (thread string, err error)
	journal   func(hostapi.Entry)
	published PublishedReleases // nil names a release without looking
	// releaseRun reads the workflow run of a release not published for an
	// hour, and reply adds an entry to the thread on it (ADR-0421).
	releaseRun ReleaseRun
	reply      func(e Entry, id, text string) error
	// hold has the verify and kluster passes start no job while the
	// upgrade to version waits for theirs to end, and answers how many run,
	// the kluster passes' share, and the assistant's turns that run; asking
	// has no turn start once the host is asked with some still running; lift
	// lets jobs and turns start again; nil for any holds nothing (jobDrain).
	hold   func(version string) (jobs, klusterJobs, turns int)
	asking func(version string)
	lift   func()
	// running is the flai flai serve runs, as it was built; a development
	// build's resolves no upgrade thread.
	running string
	// threadsOf answers the threads on a project's system-flow.yaml, and
	// resolve resolves one of them as flai serve, saying why; nil threadsOf
	// resolves no upgrade thread (ADR-0392 §6).
	threadsOf func(e Entry) ([]*threads.Thread, error)
	resolve   func(e Entry, id, why string) error

	busy     atomic.Bool
	wg       sync.WaitGroup
	last     time.Time
	seen     map[string]bool
	attempts map[string]*upgradeAttempt // by release
	told     map[string]string          // root → release asked about, as recorded
	public   map[string]bool            // the releases found published
	listed   bool                       // this look listed the published releases
	listErr  error                      // why it could not
	watch    releaseWatch               // the releases waited for (ADR-0421)
	// drainFrom is when the look that first found the upgrade waiting on a
	// job or a turn ran; zero while none waits.
	drainFrom time.Time
}

func newUpgrader(o Options, drain *jobDrain) *upgrader {
	git := gitOf(o)
	return &upgrader{
		now:      o.Now,
		log:      o.Logger,
		dir:      o.Dir,
		outdated: func(root string) *release.Outdated { return release.FlaiOutdated(git, root, o.Version) },
		auto: func(root string) bool {
			return o.Host.Enabled != nil && o.Host.Enabled(hostapi.ActionAutoUpgrade, root)
		},
		upgrade:    o.Upgrade,
		writing:    hostapi.WritesRunning,
		tell:       upgradeThread(o.Now),
		journal:    o.Host.Record,
		published:  o.Published,
		releaseRun: o.ReleaseRun,
		reply:      replyUpgradeThread(o.Now),
		hold:       drain.hold,
		asking:     drain.ask,
		lift:       drain.lift,
		running:    strings.TrimPrefix(o.Version, "v"),
		threadsOf:  upgradeThreadsOn,
		resolve:    resolveUpgradeThread(o.Now),
	}
}

// upgradeThreadsOn answers the threads on the project e's manifest, where
// the upgrade thread is opened.
func upgradeThreadsOn(e Entry) ([]*threads.Thread, error) {
	repo, err := workitem.Open(e.Root)
	if err != nil {
		return nil, err
	}
	return threads.For(repo, manifest.File)
}

// resolveUpgradeThread resolves a thread of the project e's as flai serve,
// with why as its reason.
func resolveUpgradeThread(now func() time.Time) func(e Entry, id, why string) error {
	return func(e Entry, id, why string) error {
		repo, err := workitem.Open(e.Root)
		if err != nil {
			return err
		}
		_, err = threads.Resolve(repo, id, upgradeAuthor, why, now())
		return err
	}
}

// replyUpgradeThread adds an entry to a thread of the project e's as flai
// serve.
func replyUpgradeThread(now func() time.Time) func(e Entry, id, text string) error {
	return func(e Entry, id, text string) error {
		repo, err := workitem.Open(e.Root)
		if err != nil {
			return err
		}
		_, err = threads.Reply(repo, id, upgradeAuthor, text, now())
		return err
	}
}

// upgradeThread opens the thread that asks the operator to upgrade, on the
// project's manifest, as flai serve, its opening entry carrying acts.
func upgradeThread(now func() time.Time) func(e Entry, title, text string, acts []actions.Action) (string, error) {
	return func(e Entry, title, text string, acts []actions.Action) (string, error) {
		repo, err := workitem.Open(e.Root)
		if err != nil {
			return "", err
		}
		th, err := threads.New(repo, threads.NewOptions{Title: title, On: manifest.File, Author: upgradeAuthor, Text: text, Now: now(), Actions: acts})
		if err != nil {
			return "", err
		}
		return th.ID, nil
	}
}

// soon looks in the background unless a look still runs: an ask waits on
// the host for minutes, and the serve loop that calls it must not.
func (u *upgrader) soon(ctx context.Context, served []Entry) {
	if !u.busy.CompareAndSwap(false, true) {
		return
	}
	u.wg.Add(1)
	go func() {
		defer u.wg.Done()
		defer u.busy.Store(false)
		u.look(ctx, served)
	}()
}

// wait waits for a look that runs.
func (u *upgrader) wait() { u.wg.Wait() }

// due says whether the projects are looked at now: a minute after the last
// look, or at once for a project not looked at before, which fresh answers.
func (u *upgrader) due(now time.Time, served []Entry) (due bool, fresh []Entry) {
	if u.seen == nil {
		u.seen = map[string]bool{}
	}
	due = u.last.IsZero() || now.Sub(u.last) >= upgradeEvery
	for _, e := range served {
		if !u.seen[e.Root] {
			u.seen[e.Root] = true
			fresh = append(fresh, e)
			due = true
		}
	}
	if due {
		u.last = now
	}
	return due, fresh
}

type behindProject struct {
	e   Entry
	out *release.Outdated
}

// look catches up with, or asks about, every served project whose history
// holds a newer flai release than the one serving it, and judges the releases
// waited for (ADR-0421), when it is due.
func (u *upgrader) look(ctx context.Context, served []Entry) {
	now := u.now()
	due, fresh := u.due(now, served)
	if !due {
		return
	}
	u.listed, u.listErr = false, nil
	for _, e := range fresh {
		u.settle(ctx, e)
	}
	outs := map[string]*release.Outdated{}
	for _, e := range served {
		outs[e.Root] = u.outdated(e.Root)
	}
	u.catchUp(ctx, now, served, outs)
	u.watchReleases(ctx, now, served, outs)
}

// catchUp asks the host for the highest release the projects with
// auto-upgrade on are behind, and the operator about the others; outs holds,
// by root, what release.FlaiOutdated answered.
func (u *upgrader) catchUp(ctx context.Context, now time.Time, served []Entry, outs map[string]*release.Outdated) {
	var auto []behindProject
	best := -1 // the one behind the highest release, of auto
	for _, e := range served {
		out := outs[e.Root]
		if out == nil {
			continue
		}
		switch {
		case !u.auto(e.Root):
			u.ask(ctx, e, out, "", true)
		case u.upgrade == nil:
			u.ask(ctx, e, out, "auto-upgrade is on for this project, but flai serve runs outside flai host, so there is no host for it to ask", true)
		default:
			auto = append(auto, behindProject{e, out})
			if best < 0 || buildinfo.Below(auto[best].out.Newest, out.Newest) {
				best = len(auto) - 1
			}
		}
	}
	if best < 0 {
		u.endDrain()
		return
	}
	target := auto[best]
	version := target.out.Newest
	att := u.attempts[version]
	switch {
	case att != nil && now.Sub(att.last) < upgradeRetry:
		// asked lately: the host restarts when it installs, or refused
	case u.writing() > 0:
		u.log.Info("flai upgrade waits for a dashboard write", "component", "serve", "running", target.out.Running, "newest", version, "writes", u.writing())
	case !u.mayAsk(ctx, target):
		// not yet published, or serve stops: nothing asked, no attempt
		// recorded, and no job held, as one held for an ask made without
		// knowing would hold it for a release the host cannot install yet;
		// a stop lifts nothing, as in drained
		if ctx.Err() == nil {
			u.endDrain()
		}
	default:
		att = u.drained(ctx, now, target)
	}
	if att == nil || now.Sub(att.first) < upgradeTellAfter {
		return
	}
	why := fmt.Sprintf("auto-upgrade is on for this project, and flai serve first asked flai host for flai %s at %s, but it is still not installed", version, att.first.UTC().Format(time.RFC3339))
	if att.refusal != "" {
		why += "; the host's last answer: " + att.refusal
	}
	for _, b := range auto {
		u.ask(ctx, b.e, b.out, why, false)
	}
}

// drained asks the host to install b's newest release once the verify and
// kluster passes run no job and flai serve runs no assistant's turn, or once
// upgradeDrainLimit has passed since the look that first found it waiting on
// one, and answers the release's attempt. Until then the passes start no
// job, nor after an ask the host took, since it restarts flai serve; after
// one it refused they may again, and the release is left to the next ask.
// A turn may start until the host is asked.
func (u *upgrader) drained(ctx context.Context, now time.Time, b behindProject) *upgradeAttempt {
	version := b.out.Newest
	jobs, klusterJobs, turns := 0, 0, 0
	if u.hold != nil {
		jobs, klusterJobs, turns = u.hold(version)
	}
	if jobs > 0 || turns > 0 {
		if u.drainFrom.IsZero() {
			u.drainFrom = now
			u.log.Info("flai upgrade waits for a job or an assistant turn", "component", "serve", "running", b.out.Running, "newest", version, "jobs", jobs, "kluster_jobs", klusterJobs, "turns", turns)
		}
		if now.Sub(u.drainFrom) < upgradeDrainLimit {
			return u.attempts[version]
		}
		u.log.Warn("flai upgrade stops waiting for jobs and assistant turns", "component", "serve", "running", b.out.Running, "newest", version, "jobs", jobs, "kluster_jobs", klusterJobs, "turns", turns, "waited", now.Sub(u.drainFrom).String())
		if u.asking != nil {
			u.asking(version)
		}
	}
	att := u.request(ctx, now, b)
	u.drainFrom = time.Time{}
	// a host that installed restarts flai serve, so the passes stay held
	// until then, and through that stop, so that a turn it cuts can name the
	// release; one that refused lets them start jobs again
	if ctx.Err() == nil && (att == nil || att.refusal != "") {
		u.endDrain()
	}
	return att
}

// endDrain lets the verify and kluster passes start jobs, and the assistant
// turns, again, and forgets when the upgrade began to wait for them.
func (u *upgrader) endDrain() {
	u.drainFrom = time.Time{}
	if u.lift != nil {
		u.lift()
	}
}

// request asks the host to install b's newest release, logs and journals
// what it answered, and keeps the ask; nil when serve is stopping and so
// nothing was asked.
func (u *upgrader) request(ctx context.Context, now time.Time, b behindProject) *upgradeAttempt {
	version := b.out.Newest
	actx, cancel := context.WithTimeout(ctx, upgradeTimeout)
	defer cancel()
	restarting, err := u.upgrade(actx, version)
	if ctx.Err() != nil {
		return u.attempts[version]
	}
	if err == nil && !restarting {
		err = fmt.Errorf("the host installed nothing for flai %s", version)
	}
	if u.attempts == nil {
		u.attempts = map[string]*upgradeAttempt{}
	}
	att := u.attempts[version]
	if att == nil {
		att = &upgradeAttempt{first: now}
		u.attempts[version] = att
	}
	att.last = now
	entry := hostapi.Entry{At: now.UTC().Format(time.RFC3339), Action: hostapi.ActionAutoUpgrade, Method: "serve.upgrade", Project: b.e.Key, Root: b.e.Root, By: upgradeAuthor}
	if err != nil {
		att.refusal = err.Error()
		u.log.Warn("flai upgrade refused", "component", "serve", "project", b.e.Key, "running", b.out.Running, "newest", version, "err", att.refusal)
		entry.Outcome, entry.Detail = "failed", fmt.Sprintf("asked flai host to upgrade flai %s to %s: %s", b.out.Running, version, att.refusal)
	} else {
		att.refusal = ""
		u.log.Info("flai upgrade asked", "component", "serve", "project", b.e.Key, "running", b.out.Running, "newest", version)
		entry.Outcome, entry.Detail = "done", fmt.Sprintf("asked flai host to upgrade flai %s to %s; it installed it and restarts", b.out.Running, version)
	}
	if u.journal != nil {
		u.journal(entry)
	}
	return att
}

// ask opens the thread that asks the operator to upgrade flai for the
// project e to out's newest release, unless one was opened for that release
// or a newer one, or, with published, the release is not yet published;
// why says why flai serve did not upgrade it itself, "" when auto-upgrade
// is off. The ask an hour of the host's refusals makes passes no published:
// its why already carries the host's answer.
func (u *upgrader) ask(ctx context.Context, e Entry, out *release.Outdated, why string, published bool) {
	if u.told == nil {
		u.told = map[string]string{}
	}
	was := u.told[e.Root]
	if was == "" {
		asked, err := u.dir.upgradeAsks()
		if err != nil {
			u.log.Warn("flai upgrade asks unreadable", "component", "serve", "project", e.Key, "err", err.Error())
			return
		}
		was = asked[e.Root]
	}
	if was != "" && !buildinfo.Below(was, out.Newest) {
		u.told[e.Root] = was
		return
	}
	if published && !u.isPublished(ctx, e, out.Newest) {
		return
	}
	id, err := u.tell(e, upgradeTitle(out), upgradeText(out, why), upgradeActions(out))
	if err != nil {
		u.log.Warn("flai upgrade not asked on a thread", "component", "serve", "project", e.Key, "running", out.Running, "newest", out.Newest, "err", err.Error())
		return
	}
	u.told[e.Root] = out.Newest
	if err := u.dir.recordUpgradeAsk(e.Root, out.Newest); err != nil {
		u.log.Warn("flai upgrade ask not recorded", "component", "serve", "project", e.Key, "newest", out.Newest, "file", u.dir.upgradeAsksFile(), "err", err.Error())
	}
	u.log.Info("flai upgrade asked on a thread", "component", "serve", "project", e.Key, "running", out.Running, "newest", out.Newest, "thread", id)
}

// mayAsk says whether the host may be asked for b's newest release: once it
// is published, which is remembered, or when flai serve cannot tell, as a
// host without a network still upgrades (ADR-0392). It says no while serve
// stops.
func (u *upgrader) mayAsk(ctx context.Context, b behindProject) bool {
	version := b.out.Newest
	ok, err := u.lookPublished(ctx, version)
	switch {
	case ctx.Err() != nil:
		return false
	case err != nil:
		u.log.Warn("flai upgrade asked without knowing the release is published", "component", "serve", "running", b.out.Running, "newest", version, "err", err.Error())
		return true
	case !ok:
		u.log.Info("flai upgrade waits for the release to be published", "component", "serve", "running", b.out.Running, "newest", version)
		return false
	}
	return true
}

// isPublished says whether the thread may name version: once it is
// published, which is remembered, or when flai serve cannot tell, as a
// thread that names a release not yet published beats none. It says no
// while serve stops.
func (u *upgrader) isPublished(ctx context.Context, e Entry, version string) bool {
	ok, err := u.lookPublished(ctx, version)
	switch {
	case ctx.Err() != nil:
		return false
	case err != nil:
		u.log.Warn("flai upgrade thread opened without knowing the release is published", "component", "serve", "project", e.Key, "newest", version, "err", err.Error())
		return true
	case !ok:
		u.log.Info("flai upgrade thread waits for the release to be published", "component", "serve", "project", e.Key, "newest", version)
		return false
	}
	return true
}

// lookPublished answers whether version is published, listing the published
// releases only until it is found so, which is remembered; err when they
// cannot be listed. With no lookup wired it answers yes without looking.
// While serve stops its answer means nothing, so the callers look at ctx
// first.
func (u *upgrader) lookPublished(ctx context.Context, version string) (bool, error) {
	if u.published == nil || u.public[version] {
		return true, nil
	}
	if err := u.listPublished(ctx); err != nil {
		return false, err
	}
	return u.public[version], nil
}

// listPublished lists the published releases, bounded at publishedTimeout,
// once a look, and remembers them; later calls of the look answer as the
// first did (ADR-0421 §6).
func (u *upgrader) listPublished(ctx context.Context) error {
	if u.listed {
		return u.listErr
	}
	pctx, cancel := context.WithTimeout(ctx, publishedTimeout)
	defer cancel()
	versions, err := u.published(pctx)
	u.listed, u.listErr = true, err
	if err != nil {
		u.watch.unlisted = u.last
		return err
	}
	u.watch.unlisted = time.Time{}
	if u.public == nil {
		u.public = map[string]bool{}
	}
	for _, version := range versions {
		u.public[version] = true
	}
	return nil
}

// runsRelease says whether flai serve runs a release, which compares with
// others, and not a development build.
func (u *upgrader) runsRelease() bool {
	_, ok := buildinfo.Semver(u.running)
	return ok && !buildinfo.Development(u.running)
}

// settle resolves the open upgrade threads flai serve opened on the project
// e's manifest for a release at or below the flai it runs, as flai serve,
// logging each; one that cannot be resolved is logged at warn and left for
// the next start (ADR-0392 §6). A development build resolves none, as it
// compares with no release, and nothing is done while serve stops.
func (u *upgrader) settle(ctx context.Context, e Entry) {
	if u.threadsOf == nil || !u.runsRelease() || ctx.Err() != nil {
		return
	}
	all, err := u.threadsOf(e)
	if err != nil {
		u.log.Warn("flai upgrade threads not listed", "component", "serve", "project", e.Key, "running", u.running, "err", err.Error())
		return
	}
	for _, th := range all {
		if ctx.Err() != nil {
			return
		}
		version, ok := upgradeTitleRelease(th.Title)
		if !ok || !th.Open() || th.Anchor.Path != manifest.File || th.Opener() != upgradeAuthor || buildinfo.Below(u.running, version) {
			continue
		}
		why := fmt.Sprintf("flai %s is installed, at or above flai %s, so flai serve resolves this thread (ADR-0392).", u.running, version)
		if err := u.resolve(e, th.ID, why); err != nil {
			u.log.Warn("flai upgrade thread not resolved", "component", "serve", "project", e.Key, "thread", th.ID, "release", version, "running", u.running, "err", err.Error())
			continue
		}
		u.log.Info("flai upgrade thread resolved", "component", "serve", "project", e.Key, "thread", th.ID, "release", version, "running", u.running)
	}
}

// upgradeTitleFormat is the upgrade thread's title: the flai flai serve
// runs, then the release in the project's history.
const upgradeTitleFormat = "The host's flai %s is older than flai %s in this project's history"

// upgradeTitlePattern matches a title upgradeTitle writes.
var upgradeTitlePattern = regexp.MustCompile("^" + strings.ReplaceAll(regexp.QuoteMeta(upgradeTitleFormat), "%s", `(\S+)`) + "$")

func upgradeTitle(out *release.Outdated) string {
	return fmt.Sprintf(upgradeTitleFormat, out.Running, out.Newest)
}

// upgradeTitleRelease answers the release an upgrade thread's title, as
// upgradeTitle writes it, asks for, and whether title is one. The title is
// how flai serve finds its upgrade threads: those an older flai serve opened
// predate any record of them (ADR-0392 §6).
func upgradeTitleRelease(title string) (string, bool) {
	m := upgradeTitlePattern.FindStringSubmatch(title)
	if m == nil {
		return "", false
	}
	if _, ok := buildinfo.Semver(m[2]); !ok {
		return "", false
	}
	return m[2], true
}

// upgradeText asks the operator to upgrade, naming the button that does it,
// Upgrade flai, which upgradeActions carries: with auto-upgrade, why says why
// flai serve did not; without, it offers auto-upgrade, which stays in a shell
// (ADR-0158 § 2, ADR-0402 § 4), so its command stays in the words.
func upgradeText(out *release.Outdated, why string) string {
	text := fmt.Sprintf("flai serve, and the MCP server it has flai host keep for this project, run flai %[1]s, older than flai %[2]s, the newest release tagged in this project's history. They may lack rules and fields the project already uses, and flai task done refuses while the minor version differs (ADR-0142).\n\n", out.Running, out.Newest)
	if why != "" {
		text += why + ".\n\n"
	}
	text += fmt.Sprintf("**Upgrade flai** installs flai %s on the host and restarts flai there; the dashboard asks first, and follows the upgrade on the Host page until flai is back", strings.TrimPrefix(out.Newest, "v"))
	if why == "" {
		text += ".\n\nOr have flai serve upgrade the host whenever this project's history gets ahead of it by turning on auto-upgrade for the project. That stays in a shell, since it lets flai serve replace flai on the host without asking (ADR-0158): run flai serve enable auto-upgrade in the project"
	}
	return text + ".\n\nflai serve asks once for each release: a newer one asks again."
}

// upgradeActions are the buttons the upgrade thread carries: Upgrade flai,
// to out's newest release (ADR-0402).
func upgradeActions(out *release.Outdated) []actions.Action {
	return []actions.Action{actions.UpgradeFlai(out.Newest)}
}
