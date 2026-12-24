package serve

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// The operator's thread on a failed login (ADR-0332 §4, I-0412). While the
// host's budget state holds a key on the harness's failed login, flai serve
// keeps one thread of its own open on system-flow.yaml in each project it
// serves, saying the login failed, when and by which run, how to renew it,
// and that Clear the hold, its action (ADR-0402), lifts the hold. Each
// project's launcher reconciles at its look: it opens a thread for each
// failed-login key its project has none recorded for, and resolves each
// recorded thread whose key no longer holds a failed-login state, then
// forgets it. Reconciling at each look, rather than at the change, catches a
// clear made in another process, by hand or from the dashboard. The record
// is budget-threads.json in the serve folder, by project root and key, so a
// thread is opened once: not again on an extension, nor after a restart. A
// usage limit opens no thread: it resets on its own.

// loginThreadPrefix begins the title of every thread on a failed login, so
// that a project whose record was lost finds its threads by it.
const loginThreadPrefix = "The harness's login failed on "

// loginThreadTitle is the title of the thread on key's failed login, fixed
// for the key, so that a thread opened but not recorded is found by it rather
// than opened again.
func loginThreadTitle(key string) string {
	return workitem.CleanTitle(loginThreadPrefix + key + ": every start on it is held until the login is renewed")
}

// budgetThreads is what budget-threads.json keeps: by project root, by
// budget key, the ID of the thread flai serve opened in that project on that
// key's failed login.
type budgetThreads map[string]map[string]string

func (d Dir) budgetThreadsFile() string { return filepath.Join(string(d), "budget-threads.json") }

// budgetThreadsMu orders the read-modify-write of budget-threads.json by the
// launchers of one flai serve; an OS lock on the file orders it against
// another process.
var budgetThreadsMu sync.Mutex

// loginThreads reads budget-threads.json; none kept is none recorded.
func (d Dir) loginThreads() (budgetThreads, error) {
	out := budgetThreads{}
	data, err := os.ReadFile(d.budgetThreadsFile())
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("%s: %w; delete it, and flai serve keeps it afresh, finding its open threads by their titles", d.budgetThreadsFile(), err)
	}
	return out, nil
}

// keepLoginThreads records kept as the threads of the project at root, and
// none when kept is empty, leaving every other project's as the file holds
// them; a file that does not parse is replaced.
func (d Dir) keepLoginThreads(root string, kept map[string]string) error {
	budgetThreadsMu.Lock()
	defer budgetThreadsMu.Unlock()
	defer lockFile(d.budgetThreadsFile() + ".lock")()
	all, err := d.loginThreads()
	if err != nil {
		all = budgetThreads{}
	}
	if len(kept) == 0 {
		delete(all, root)
	} else {
		all[root] = kept
	}
	return d.write(d.budgetThreadsFile(), all)
}

// loginClears are why each failed-login state this process cleared was
// cleared, by serve folder and key, kept from the clear until the key is set
// again, so that every project's resolve says how it cleared. A clear by
// another process, the dashboard's Clear the hold, flai serve budget clear on
// the host, or a change of the harness, is not in it.
var (
	loginClearsMu sync.Mutex
	loginClears   = map[Dir]map[string]string{}
)

// noteLoginClear keeps why ch cleared a failed-login state, and forgets it
// when ch sets the key again.
func (d Dir) noteLoginClear(ch budgetChange) {
	loginClearsMu.Lock()
	defer loginClearsMu.Unlock()
	switch {
	case ch.Kind == budgetCleared && ch.State.login():
		if loginClears[d] == nil {
			loginClears[d] = map[string]string{}
		}
		loginClears[d][ch.State.Provider] = ch.Why
	case ch.Kind == budgetSet:
		delete(loginClears[d], ch.State.Provider)
	}
}

// loginClearWhy is why this process cleared key's failed-login state, and
// whether it did.
func (d Dir) loginClearWhy(key string) (string, bool) {
	loginClearsMu.Lock()
	defer loginClearsMu.Unlock()
	why, ok := loginClears[d][key]
	return why, ok
}

// noteLoginThreads reconciles, at a look, the project's threads on a failed
// login with the host's budget state: it resolves each recorded thread whose
// key no longer holds a failed-login state, saying how it cleared, and
// forgets it; and it opens one for each failed-login key that has none
// recorded, or records the open one it finds by its title. A thread the
// operator resolved while its key still holds is not opened again. A look
// with no failed-login state and nothing recorded reads nothing more. Every
// failure is warned of and the look goes on; the next look tries again.
func (l *launcher) noteLoginThreads(repo *workitem.Repo) {
	states, err := l.dir.Budgets()
	if err != nil {
		l.warn("login thread: the budget state could not be read, so the threads on a failed login are left as they are", "err", err)
		return
	}
	held := map[string]Budget{}
	for _, b := range states {
		if b.login() {
			held[b.Provider] = b
		}
	}
	all, err := l.dir.loginThreads()
	lost := err != nil
	if lost {
		l.warn("login thread: the record of the threads on a failed login could not be read; they are found by their titles", "path", l.dir.budgetThreadsFile(), "err", err)
		all = budgetThreads{}
	}
	was := all[l.entry.Root]
	kept := maps.Clone(was)
	if kept == nil {
		kept = map[string]string{}
	}
	var gone, fresh []string
	for key := range kept {
		if _, ok := held[key]; !ok {
			gone = append(gone, key)
		}
	}
	for key := range held {
		if _, ok := kept[key]; !ok {
			fresh = append(fresh, key)
		}
	}
	if len(gone) == 0 && len(fresh) == 0 && !lost {
		return
	}
	slices.Sort(gone)
	slices.Sort(fresh)
	open, err := openLoginThreads(repo)
	if err != nil {
		l.warn("login thread: the threads on system-flow.yaml could not be read, so those on a failed login are left as they are; the next look tries again", "err", err)
		return
	}
	now := l.now()
	for _, key := range gone {
		if th := open[kept[key]]; th != nil {
			if !l.resolveLoginThread(repo, th, key, states, now) {
				continue
			}
		}
		delete(kept, key)
	}
	if lost {
		// the lost record recorded nothing to resolve: each open thread of a
		// key that no longer holds is found by its title instead
		for _, th := range open {
			if key, ok := loginThreadKey(th, held); !ok {
				l.resolveLoginThread(repo, th, key, states, now)
			}
		}
	}
	for _, key := range fresh {
		if th := openTitled(open, loginThreadTitle(key)); th != nil {
			kept[key] = th.ID
			continue
		}
		th, err := threads.New(repo, threads.NewOptions{Title: loginThreadTitle(key), On: manifest.File, Author: readyEmptyAuthor, Text: l.loginThreadText(held[key]), Actions: []actions.Action{actions.ClearHold(key)}, Now: now})
		if err != nil {
			l.warn("login thread: the thread on a failed login could not be opened, so the operator is not told here; the next look tries again", "provider", key, "err", err)
			continue
		}
		kept[key] = th.ID
		l.log("login thread opened", "thread", th.ID, "provider", key)
	}
	if maps.Equal(kept, was) && !lost {
		return
	}
	if err := l.dir.keepLoginThreads(l.entry.Root, kept); err != nil {
		l.warn("login thread: the record of the threads on a failed login could not be kept; the next look finds them by their titles", "path", l.dir.budgetThreadsFile(), "err", err)
	}
}

// resolveLoginThread resolves th, the thread on key's failed login, saying
// how the hold cleared, and says whether it did; a failure is warned of.
func (l *launcher) resolveLoginThread(repo *workitem.Repo, th *threads.Thread, key string, states []Budget, now time.Time) bool {
	if _, err := threads.Resolve(repo, th.ID, readyEmptyAuthor, l.loginClearedText(key, states), now); err != nil {
		l.warn("login thread: the thread on a cleared failed login could not be resolved; the next look tries again", "thread", th.ID, "provider", key, "err", err)
		return false
	}
	l.log("login thread resolved", "thread", th.ID, "provider", key)
	return true
}

// openLoginThreads are the open threads flai serve opened on the project's
// system-flow.yaml on a failed login, by ID.
func openLoginThreads(repo *workitem.Repo) (map[string]*threads.Thread, error) {
	all, err := threads.For(repo, manifest.File)
	if err != nil {
		return nil, fmt.Errorf("read the threads on %s: %w; fix the thread file it names", manifest.File, err)
	}
	out := map[string]*threads.Thread{}
	for _, th := range all {
		if th.Open() && th.Opener() == readyEmptyAuthor && strings.HasPrefix(th.Title, loginThreadPrefix) {
			out[th.ID] = th
		}
	}
	return out, nil
}

// openTitled is the open thread of open titled title, the lowest ID first;
// nil when none is.
func openTitled(open map[string]*threads.Thread, title string) *threads.Thread {
	var found *threads.Thread
	for _, th := range open {
		if th.Title == title && (found == nil || th.ID < found.ID) {
			found = th
		}
	}
	return found
}

// loginThreadKey is the key of held whose title th has, and whether one has
// it; else the key th's title names, as best it can be read, for the resolve.
func loginThreadKey(th *threads.Thread, held map[string]Budget) (string, bool) {
	for key := range held {
		if th.Title == loginThreadTitle(key) {
			return key, true
		}
	}
	key, _, _ := strings.Cut(strings.TrimPrefix(th.Title, loginThreadPrefix), ": every start on it is held")
	return key, false
}

// loginThreadText is the text of the thread on b's failed login: the key,
// when the state was set and by which run when it is known, how to renew the
// login and what then clears the hold, and that Clear the hold, the action
// the thread's entry carries, lifts it now.
func (l *launcher) loginThreadText(b Budget) string {
	var s strings.Builder
	fmt.Fprintf(&s, "flai serve holds every start on `%s`, in every project this host serves: a run on it ended on the harness's failed login (%s), and the hold was set at %s",
		b.Provider, b.Limit, b.Since.UTC().Format(time.RFC3339))
	if r := b.SetBy; r != nil && r.Work != "" {
		where := "in " + r.Root
		if r.Root == l.entry.Root {
			where = "in this project"
		}
		fmt.Fprintf(&s, " by %s's run started at %s %s", r.Work, r.Started, where)
	}
	fmt.Fprintf(&s, ".\n\nRenew the harness's login on the host, such as with `claude /login` for Claude Code. flai serve lets one start through as a probe each time the hold's backoff passes, from %d minutes doubling up to %d; the next probe after the login is renewed ends clean, clears the hold, and resolves this thread.\n\n",
		int(budgetBackoffFirst/time.Minute), int(budgetBackoffMax/time.Minute))
	s.WriteString("To lift the hold now, **Clear the hold**.")
	return s.String()
}

// loginClearedText is the resolving entry of the thread on key's failed
// login, once key no longer holds one: that the login hold cleared, and how,
// when this process cleared it, or that it was cleared outside it; or that
// the key is held on the usage limit instead.
func (l *launcher) loginClearedText(key string, states []Budget) string {
	if i := slices.IndexFunc(states, func(b Budget) bool { return b.Provider == key }); i >= 0 {
		return fmt.Sprintf("The login hold on `%s` cleared: a later run on it ended on the harness's usage limit instead, which holds its starts until the limit resets and opens no thread.", key)
	}
	if why, ok := l.dir.loginClearWhy(key); ok {
		return fmt.Sprintf("The login hold on `%s` cleared: %s. Starts on it go again.", key, why)
	}
	return fmt.Sprintf("The login hold on `%s` cleared outside this flai serve: by hand, from the dashboard's **Clear the hold** or on the host, or by a change of the harness's program, arguments, or login. Starts on it go again.", key)
}
