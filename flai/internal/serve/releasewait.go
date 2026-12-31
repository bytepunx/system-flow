package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/buildinfo"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/selfupgrade"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A tagged release that is never published (S-1098, ADR-0421, I-0587). The
// upgrader waits for a release to be published before it asks for it or
// names it, and a release whose workflow failed never is. So at each look it
// keeps, for each served project, auto-upgrade on or off, the newest release
// of its history that is not published, with the look that first found it so,
// each keeping its own wait after a newer one arrives. One that has waited an
// hour is told to the operator on one thread on the project's
// system-flow.yaml, with the workflow run its tag started; a further one adds
// an entry to that thread while it is open. A release published, or run by
// flai serve, at or above a waiting one ends its wait, and the thread is
// resolved when none is left. Which releases were told of is read from the
// threads themselves, so that neither a restart nor a lost record tells twice.

// releaseTellAfter is how long a tagged release may stay not published
// before the operator is told on a thread.
const releaseTellAfter = time.Hour

// PublishedReleases answers the versions of the flai releases that are
// published, which are those the host can install.
type PublishedReleases func(ctx context.Context) ([]string, error)

// ReleaseRun answers the workflow run the tag of the flai release version
// started.
type ReleaseRun func(ctx context.Context, version string) (selfupgrade.WorkflowRun, error)

// releaseWaits is what release-waits.json keeps: by project root, by release,
// when a look first found it not published.
type releaseWaits map[string]map[string]time.Time

func (d Dir) releaseWaitsFile() string { return filepath.Join(string(d), "release-waits.json") }

// releaseWaits reads release-waits.json; none kept is none waiting.
func (d Dir) releaseWaits() (releaseWaits, error) {
	out := releaseWaits{}
	data, err := os.ReadFile(d.releaseWaitsFile())
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("%s: %w", d.releaseWaitsFile(), err)
	}
	return out, nil
}

// releaseThreads is what the threads on one project's manifest say of its
// unpublished releases.
type releaseThreads struct {
	open []*threads.Thread    // the open threads, the lowest ID first
	told map[string]time.Time // each release an open or resolved one names, and when it was named
}

// releaseWatch is what the upgrader keeps of the waits between its looks.
type releaseWatch struct {
	waits   releaseWaits // nil until the record is read
	changed bool         // waits holds what the record does not
	threads map[string]*releaseThreads
	// unlisted is when the published releases last could not be listed; the
	// waits ask for no list of their own for upgradeRetry after it.
	unlisted time.Time
}

// watchReleases judges the unpublished releases of every served project;
// outs holds, by root, what release.FlaiOutdated answered at this look. A
// development build judges none, as it compares with no release, and nothing
// is done while serve stops.
func (u *upgrader) watchReleases(ctx context.Context, now time.Time, served []Entry, outs map[string]*release.Outdated) {
	if u.published == nil || u.threadsOf == nil || !u.runsRelease() || ctx.Err() != nil {
		return
	}
	w := &u.watch
	if w.waits == nil {
		waits, err := u.dir.releaseWaits()
		if err != nil {
			// the waits begin again; the threads say what was told
			u.log.Warn("flai release waits unreadable", "component", "serve", "file", u.dir.releaseWaitsFile(), "err", err.Error())
			waits = nil
		}
		if waits == nil {
			waits = releaseWaits{}
		}
		w.waits, w.threads = waits, map[string]*releaseThreads{}
	}
	for _, e := range served {
		newest := ""
		if out := outs[e.Root]; out != nil {
			newest = out.Newest
		}
		u.watchProject(ctx, now, e, newest)
		if ctx.Err() != nil {
			break
		}
	}
	if !w.changed {
		return
	}
	if err := u.dir.write(u.dir.releaseWaitsFile(), w.waits); err != nil {
		u.log.Warn("flai release waits not recorded", "component", "serve", "file", u.dir.releaseWaitsFile(), "err", err.Error())
		return
	}
	w.changed = false
}

// watchProject judges the unpublished releases of the project e, whose
// history's newest release above the running flai is newest, "" when git
// names none.
func (u *upgrader) watchProject(ctx context.Context, now time.Time, e Entry, newest string) {
	w := &u.watch
	if w.threads[e.Root] == nil {
		u.recallReleases(e)
	}
	waits := w.waits[e.Root]
	pending := newest != "" && !u.releaseReached(newest)
	for version := range waits {
		pending = pending || !u.releaseReached(version)
	}
	listed := pending && u.listForWaits(ctx, now, e)
	if ctx.Err() != nil {
		return
	}
	if listed && newest != "" && !u.releaseReached(newest) {
		if _, ok := waits[newest]; !ok {
			u.keepWait(e, newest, now)
			u.log.Info("flai release found not published", "component", "serve", "project", e.Key, "running", u.running, "newest", newest)
		}
	}
	waits = w.waits[e.Root]
	for _, version := range byRelease(waits) {
		if !u.releaseReached(version) {
			continue
		}
		delete(waits, version)
		w.changed = true
		u.log.Info("flai release wait ended", "component", "serve", "project", e.Key, "running", u.running, "release", version)
	}
	if len(waits) == 0 {
		delete(w.waits, e.Root)
	}
	said := w.threads[e.Root]
	if said == nil {
		return // the threads could not be read: the next look tries again
	}
	if len(waits) == 0 {
		if len(said.open) > 0 {
			u.endReleaseThreads(ctx, e)
		}
		return
	}
	if !listed {
		return
	}
	for _, version := range byRelease(waits) {
		if _, told := w.threads[e.Root].told[version]; told || now.Sub(waits[version]) < releaseTellAfter {
			continue
		}
		if ctx.Err() != nil {
			return
		}
		u.tellRelease(ctx, now, e, version, waits[version])
	}
}

// keepWait has the project e wait for version since at.
func (u *upgrader) keepWait(e Entry, version string, at time.Time) {
	if u.watch.waits[e.Root] == nil {
		u.watch.waits[e.Root] = map[string]time.Time{}
	}
	u.watch.waits[e.Root][version] = at.UTC()
	u.watch.changed = true
}

// recallReleases reads the project e's threads at flai serve's first look at
// it, and has it wait again for each release an open one names that the
// record does not hold, so that a thread whose record was lost still ends.
func (u *upgrader) recallReleases(e Entry) {
	said := u.readReleaseThreads(e)
	if said == nil {
		return
	}
	for _, th := range said.open {
		for version, at := range releasesNamed(th) {
			if _, ok := u.watch.waits[e.Root][version]; !ok {
				u.keepWait(e, version, at)
			}
		}
	}
}

// readReleaseThreads reads the project e's threads on unpublished releases
// and keeps what they say; nil, logged at warn, when they cannot be read.
func (u *upgrader) readReleaseThreads(e Entry) *releaseThreads {
	all, err := u.threadsOf(e)
	if err != nil {
		u.log.Warn("flai release threads not listed", "component", "serve", "project", e.Key, "running", u.running, "err", err.Error())
		return nil
	}
	said := &releaseThreads{told: map[string]time.Time{}}
	for _, th := range all {
		if th.Anchor.Path != manifest.File || th.Opener() != upgradeAuthor || !releaseWaitPattern.MatchString(th.Title) {
			continue
		}
		maps.Copy(said.told, releasesNamed(th))
		if th.Open() {
			said.open = append(said.open, th)
		}
	}
	slices.SortFunc(said.open, func(a, b *threads.Thread) int { return strings.Compare(a.ID, b.ID) })
	u.watch.threads[e.Root] = said
	return said
}

// releaseReached says whether version need not be waited for: a release at or
// above it runs or is known to be published.
func (u *upgrader) releaseReached(version string) bool {
	return !buildinfo.Below(u.running, version) || !buildinfo.Below(u.highestPublic(), version)
}

// highestPublic is the highest release found published, "0.0.0" when none is.
func (u *upgrader) highestPublic() string {
	out := "0.0.0"
	for version := range u.public {
		if buildinfo.Below(out, version) {
			out = version
		}
	}
	return out
}

// listForWaits says whether this look has the published releases listed,
// listing them when it has not yet, but for upgradeRetry after a list that
// failed.
func (u *upgrader) listForWaits(ctx context.Context, now time.Time, e Entry) bool {
	if !u.listed && !u.watch.unlisted.IsZero() && now.Sub(u.watch.unlisted) < upgradeRetry {
		return false
	}
	mine := !u.listed
	err := u.listPublished(ctx)
	if err != nil && mine && ctx.Err() == nil {
		u.log.Warn("flai release waits not judged", "component", "serve", "project", e.Key, "running", u.running, "err", err.Error())
	}
	return err == nil
}

// tellRelease tells the operator of version, not published since since, with
// the workflow run its tag started: on the project e's open thread, else on a
// new one. What fails is logged at warn and tried again at the next look.
func (u *upgrader) tellRelease(ctx context.Context, now time.Time, e Entry, version string, since time.Time) {
	run, runErr := u.runOf(ctx, version)
	if ctx.Err() != nil {
		return
	}
	if runErr != nil {
		u.log.Warn("flai release run not read", "component", "serve", "project", e.Key, "release", version, "err", runErr.Error())
	}
	said := u.readReleaseThreads(e) // the operator may have resolved it since
	if said == nil {
		return
	}
	text := releaseWaitText(u.running, version, since, now, run, runErr != nil)
	var id string
	var err error
	if len(said.open) > 0 {
		id = said.open[0].ID
		err = u.reply(e, id, text)
	} else {
		id, err = u.tell(e, fmt.Sprintf(releaseWaitTitleFormat, version), text+releaseWaitTail, nil)
	}
	if err != nil {
		u.log.Warn("flai release wait not told on a thread", "component", "serve", "project", e.Key, "running", u.running, "release", version, "err", err.Error())
		return
	}
	u.log.Info("flai release wait told on a thread", "component", "serve", "project", e.Key, "running", u.running, "release", version, "thread", id)
	if u.readReleaseThreads(e) == nil {
		said.told[version] = now // told, though the threads cannot be read back
	}
}

// runOf reads the workflow run version's tag started, bounded at
// publishedTimeout.
func (u *upgrader) runOf(ctx context.Context, version string) (selfupgrade.WorkflowRun, error) {
	if u.releaseRun == nil {
		return selfupgrade.WorkflowRun{}, errors.New("this flai serve reads no workflow runs")
	}
	rctx, cancel := context.WithTimeout(ctx, publishedTimeout)
	defer cancel()
	return u.releaseRun(rctx, version)
}

// endReleaseThreads resolves the project e's open threads on unpublished
// releases, none of which is waited for any more, naming the release that
// ended it; one that cannot be resolved is logged at warn and left for the
// next look.
func (u *upgrader) endReleaseThreads(ctx context.Context, e Entry) {
	said := u.readReleaseThreads(e)
	if said == nil {
		return
	}
	for _, th := range said.open {
		if ctx.Err() != nil {
			return
		}
		why := fmt.Sprintf("the host runs flai %s, at or above every release this thread names (ADR-0421).", u.running)
		for version := range releasesNamed(th) {
			if buildinfo.Below(u.running, version) {
				why = fmt.Sprintf("flai %s is published, at or above every release this thread names (ADR-0421).", u.highestPublic())
			}
		}
		if err := u.resolve(e, th.ID, why); err != nil {
			u.log.Warn("flai release thread not resolved", "component", "serve", "project", e.Key, "thread", th.ID, "running", u.running, "err", err.Error())
			continue
		}
		u.log.Info("flai release thread resolved", "component", "serve", "project", e.Key, "thread", th.ID, "running", u.running)
	}
	u.readReleaseThreads(e)
}

// byRelease are the releases waits holds, the lowest first.
func byRelease(waits map[string]time.Time) []string {
	return slices.SortedFunc(maps.Keys(waits), func(a, b string) int {
		switch {
		case buildinfo.Below(a, b):
			return -1
		case buildinfo.Below(b, a):
			return 1
		}
		return 0
	})
}

// releaseWaitTitleFormat is the title of the thread on unpublished releases:
// the first release it names. It is not upgradeTitleFormat's, by which flai
// serve finds, and at its start resolves, its upgrade threads.
const releaseWaitTitleFormat = "The flai release %s is tagged but not published"

// releaseWaitPattern matches a title releaseWaitTitleFormat gives.
var releaseWaitPattern = regexp.MustCompile("^" + strings.ReplaceAll(regexp.QuoteMeta(releaseWaitTitleFormat), "%s", `\S+`) + "$")

// releaseTagNamed matches a release's tag as releaseWaitText names it.
var releaseTagNamed = regexp.MustCompile("`" + regexp.QuoteMeta(selfupgrade.TagPrefix) + `(\d+\.\d+\.\d+)` + "`")

// releasesNamed are the releases flai serve's entries on th name, each with
// when it was named.
func releasesNamed(th *threads.Thread) map[string]time.Time {
	out := map[string]time.Time{}
	for _, en := range th.Entries() {
		if en.Author != upgradeAuthor {
			continue
		}
		at, err := time.Parse(workitem.TimeFormat, en.At)
		if err != nil {
			at = time.Time{}
		}
		for _, m := range releaseTagNamed.FindAllStringSubmatch(en.Text, -1) {
			if _, ok := out[m[1]]; !ok {
				out[m[1]] = at
			}
		}
	}
	return out
}

// releaseWaitText tells the operator that version is tagged but not
// published, and what became of the workflow run its tag started, linked. It
// names version's tag, and no other, in a code span of its own, which
// releasesNamed reads back. A run that could not be read, unread, is said to
// be so without the error, which can quote GitHub's answer and in it the
// host's address: a thread is committed with the project, and the log has it.
func releaseWaitText(running, version string, since, now time.Time, run selfupgrade.WorkflowRun, unread bool) string {
	text := fmt.Sprintf("flai serve found the tag `%s%s` in this project's history with no release of it published at %s, %s ago, and still finds none. The host runs flai %s, and stays on it until this release or a later one is published.\n\n",
		selfupgrade.TagPrefix, version, since.UTC().Format(time.RFC3339), strings.TrimSuffix(now.Sub(since).Round(time.Minute).String(), "0s"), running)
	open := link("Open the run", run.URL)
	workflow := codeSpan(selfupgrade.ReleaseWorkflow)
	switch {
	case unread:
		return text + fmt.Sprintf("flai serve could not read the run of %s that the tag started, so it does not know why. Its log on the host has the error. The run is on GitHub, under the Actions of flai's repository.", workflow)
	case !run.Found:
		return text + fmt.Sprintf("The tag started no run of %s, which publishes it. GitHub starts none when more than three tags are pushed at once. The tag has to be pushed again on its own, or a later release tagged.", workflow)
	case !run.Ended:
		return text + fmt.Sprintf("The run of %s that publishes it has not ended. %s to follow it.", workflow, open)
	case run.Passed():
		return text + fmt.Sprintf("The run of %s that publishes it passed, yet the release is not there. %s to see what it did.", workflow, open)
	}
	return text + fmt.Sprintf("The run of %s that publishes it ended with %s. %s to see why. It can be repeated there; where the cause is in the code, a later release has to carry the fix.", workflow, codeSpan(run.Conclusion), open)
}

// releaseWaitTail ends the thread's first entry with what becomes of it.
const releaseWaitTail = "\n\nflai serve adds an entry here for each other release that waits an hour, and resolves this thread once a release at or above them all is published or runs on the host."
