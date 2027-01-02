package ledger

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const (
	agent     = "agent-S-0001"
	document  = "design/system/plan.md"
	manifestY = "version: 1\nname: t\nkey: t\nowner: alex\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	day       = 24 * time.Hour
)

// gitLog answers git log for the ledger's reader, and counts the calls.
type gitLog struct {
	out   string
	err   error
	calls []string
}

func (g *gitLog) Run(_, name string, args ...string) (string, error) {
	g.calls = append(g.calls, name+" "+strings.Join(args, " "))
	return g.out, g.err
}

func (g *gitLog) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (g *gitLog) LookPath(name string) (string, error) { return name, nil }

// lab is a project with a story in progress, S-0001, its task, and a second
// story.
type lab struct {
	t                  *testing.T
	repo               *workitem.Repo
	git                *gitLog
	at                 time.Time
	story, task, other string
}

func newLab(t *testing.T) *lab {
	t.Helper()
	root := t.TempDir()
	l := &lab{t: t, git: &gitLog{}, at: time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC)}
	for rel, text := range map[string]string{
		manifest.File: manifestY, document: "---\ntitle: Plan\n---\n\n# Plan\n\nIt is planned.\n",
		"wip/kanban/epics/.keep": "", "wip/kanban/stories/.keep": "", "wip/kanban/tasks/.keep": "", "wip/agents/.keep": "", "docs/.keep": "",
	} {
		put(t, root, rel, text)
	}
	var err error
	if l.repo, err = workitem.Open(root); err != nil {
		t.Fatal(err)
	}
	body := "## Goal\n\nIt is there.\n\n## Acceptance criteria\n- [ ] it is built\n- [ ] it runs on the host\n"
	l.story = l.create(workitem.NewOptions{Type: workitem.Story, Title: "Build it", Body: body})
	l.task = l.create(workitem.NewOptions{Type: workitem.Task, Title: "Start", Parent: l.story})
	l.other = l.create(workitem.NewOptions{Type: workitem.Story, Title: "Ship it", Body: body})
	l.move(l.story, "in-progress")
	return l
}

func put(t *testing.T, root, rel, text string) {
	t.Helper()
	at := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(at, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (l *lab) put(rel, text string) { l.t.Helper(); put(l.t, l.repo.Root, rel, text) }

func (l *lab) next() time.Time {
	l.at = l.at.Add(time.Minute)
	return l.at
}

func (l *lab) create(opt workitem.NewOptions) string {
	l.t.Helper()
	opt.Owner, opt.Now = "alex", l.next()
	it, err := l.repo.Create(opt)
	if err != nil {
		l.t.Fatal(err)
	}
	return it.ID
}

// move writes the item in the state to, each state on the way entered at the
// next minute.
func (l *lab) move(id, to string) {
	l.t.Helper()
	it, err := l.repo.Get(id)
	if err != nil {
		l.t.Fatal(err)
	}
	path := []string{"backlog", "ready", "in-progress", "review", "done"}
	if it.Type == workitem.Task {
		path = []string{"backlog", "ready", "in-progress", "done"}
	}
	steps := []string{to}
	if to != "cancelled" {
		steps = path[slices.Index(path, it.Status)+1 : slices.Index(path, to)+1]
	}
	for _, step := range steps {
		it.Status, it.Updated = step, l.next().Format(workitem.TimeFormat)
		it.Transitions = append(it.Transitions, workitem.Transition{To: step, At: it.Updated, By: agent})
	}
	if err := l.repo.Save(it); err != nil {
		l.t.Fatal(err)
	}
}

// ask opens a thread of the story's agent, on the story unless opt says.
func (l *lab) ask(opt threads.NewOptions) string {
	l.t.Helper()
	if opt.Title == "" {
		opt.Title = "Which library?"
	}
	if opt.Text == "" {
		opt.Text = "We need\none.\n\nThere are two."
	}
	if opt.Author == "" {
		opt.Author = agent
	}
	if opt.On == "" {
		opt.On = l.story
	}
	opt.Now = l.next()
	th, err := threads.New(l.repo, opt)
	if err != nil {
		l.t.Fatal(err)
	}
	return th.ID
}

func (l *lab) decide(id string, opt threads.DecideOptions) string {
	l.t.Helper()
	at := l.next()
	if _, err := threads.Decide(l.repo, id, opt, at); err != nil {
		l.t.Fatal(err)
	}
	return at.Format(workitem.TimeFormat)
}

// decided is a thread on on with a decision on it.
func (l *lab) decided(on string) string {
	l.t.Helper()
	id := l.ask(threads.NewOptions{On: on})
	l.decide(id, choice())
	return id
}

func (l *lab) reply(id, by, text string, marks threads.Marks) string {
	l.t.Helper()
	at := l.next()
	if _, err := threads.ReplyWith(l.repo, id, by, text, at, marks); err != nil {
		l.t.Fatal(err)
	}
	return at.Format(workitem.TimeFormat)
}

func (l *lab) leave(id string, opt threads.LeaveOptions) {
	l.t.Helper()
	if _, err := threads.LeaveToOperator(l.repo, id, opt, l.next()); err != nil {
		l.t.Fatal(err)
	}
}

func (l *lab) resolve(id string) {
	l.t.Helper()
	if _, err := threads.Resolve(l.repo, id, agent, "", l.next()); err != nil {
		l.t.Fatal(err)
	}
}

func (l *lab) overrule(id string) {
	l.t.Helper()
	if _, err := threads.OverruleDecision(l.repo, id, threads.OverruleOptions{By: "alex", Answer: "No, the second.", Preference: "P-07"}, l.next()); err != nil {
		l.t.Fatal(err)
	}
}

// turnOff turns classes of decision off in the manifest.
func (l *lab) turnOff(classes ...string) {
	l.t.Helper()
	text := manifestY + "roles:\n  delegate:\n    permissions:\n"
	for _, c := range classes {
		text += "      " + c + ": false\n"
	}
	l.put(manifest.File, text)
}

// prefer writes the project's record of preferences with entries.
func (l *lab) prefer(entries ...string) {
	l.t.Helper()
	l.put(preferences.Path(l.repo.Manifest), "---\ntitle: The operator's preferences\nupdated: 2027-01-01\nstatus: active\ntopics: [threads]\n---\n\n# The operator's preferences\n\n## Entries\n\n"+strings.Join(entries, ""))
}

// preference is an entry of the record that the delegate inferred.
func preference(n int, since string) string {
	return fmt.Sprintf("### P-%02d\n\n- **Rule:** Take the smaller library.\n- **Applies:** a choice of library\n- **Threads:** TH-0001\n- **Kind:** inferred\n- **Since:** %s\n\n", n, since)
}

// on is what a caller gives with the delegate on, a minute after all else.
func (l *lab) on() Input { return Input{Now: l.at.Add(time.Minute), Delegate: On} }

func (l *lab) read(in Input) *Ledger {
	l.t.Helper()
	out, err := Read(l.git, l.repo, in)
	if err != nil {
		l.t.Fatal(err)
	}
	return out
}

func choice() threads.DecideOptions {
	return threads.DecideOptions{Answer: "Use the first.", Verdict: "The first library.", Classes: []string{"design"}, PassedOver: []string{"the second"}, Reason: "It fits.", Source: threads.Source{Path: document}}
}

// ids names the lines of a list by their threads, or preferences by number.
func ids(list []Line) []string {
	out := []string{}
	for _, line := range list {
		id := line.Thread
		if line.Preference != nil {
			id = line.Preference.ID
		}
		out = append(out, id)
	}
	return out
}

// lists holds the ledger's lists, in their order, against the lines wanted.
func (l *lab) lists(name string, got *Ledger, needs, decided, done []string) {
	l.t.Helper()
	for _, c := range []struct {
		list string
		got  []Line
		want []string
	}{{"needs_you", got.NeedsYou, needs}, {"decided", got.Decided, decided}, {"done", got.Done, done}} {
		if is := ids(c.got); !slices.Equal(is, c.want) {
			l.t.Fatalf("%s: %s has %v, want %v", name, c.list, is, c.want)
		}
	}
	if got.NeedsYouCount != len(got.NeedsYou) {
		l.t.Errorf("%s: %d lines need the operator, and the count says %d", name, len(got.NeedsYou), got.NeedsYouCount)
	}
}

func TestAThreadNeedsTheOperatorForOneReason(t *testing.T) {
	cases := []struct {
		name string
		make func(l *lab) string
		in   func(l *lab, id string) Input
		want Why
		line func(Line) bool
	}{
		{"its opener marked it as needing a credential", func(l *lab) string {
			return l.ask(threads.NewOptions{NeedsCredential: true})
		}, nil, Why{Kind: WhyCredential, Words: "it needs a credential, which the question names"}, nil},
		{"the delegate marked it as needing a credential", func(l *lab) string {
			id := l.ask(threads.NewOptions{})
			l.leave(id, threads.LeaveOptions{Credential: "a token for the registry"})
			return id
		}, nil, Why{Kind: WhyCredential, Words: "it needs a credential: a token for the registry", Credential: "a token for the registry"}, nil},
		{"one of its classes is off", func(l *lab) string {
			l.turnOff("spend")
			id := l.ask(threads.NewOptions{})
			l.leave(id, threads.LeaveOptions{Classes: []string{"design", "spend"}, Reason: "It costs money."})
			return id
		}, nil, Why{Kind: WhyClassOff, Words: "the class spend is off, so the delegate leaves it to you", Classes: []string{"spend"}, Said: "It costs money."},
			func(line Line) bool { return slices.Equal(line.Classes, []string{"design", "spend"}) }},
		{"two of its classes are off", func(l *lab) string {
			l.turnOff("spend", "protected_paths")
			id := l.ask(threads.NewOptions{})
			l.leave(id, threads.LeaveOptions{Classes: []string{"spend", "protected_paths"}, Reason: "Both."})
			return id
		}, nil, Why{Kind: WhyClassOff, Words: "the classes protected paths and spend are off, so the delegate leaves it to you", Classes: []string{"protected_paths", "spend"}, Said: "Both."}, nil},
		{"it is about the delegate", func(l *lab) string {
			id := l.ask(threads.NewOptions{})
			l.leave(id, threads.LeaveOptions{Reason: "It asks about my role file."})
			return id
		}, nil, Why{Kind: WhyAboutDelegate, Words: "it is about the delegate itself, whose own powers it does not decide on", Said: "It asks about my role file."}, nil},
		{"a run ended without deciding it", func(l *lab) string { return l.ask(threads.NewOptions{}) }, func(l *lab, id string) Input {
			in := l.on()
			in.Undecided = []Undecided{{Thread: id, At: "2027-01-01T08:30:00Z", Why: "ended with exit 1"}, {Thread: id, At: "2027-01-01T08:20:00Z", Why: "older"}}
			return in
		}, Why{Kind: WhyUndecided, Words: "the delegate did not decide it: ended with exit 1, at 2027-01-01T08:30:00Z"}, nil},
		{"the delegate asked it", func(l *lab) string { return l.ask(threads.NewOptions{Author: threads.Delegate}) }, nil,
			Why{Kind: WhyUndecided, Words: "the delegate did not decide it: it opened the thread, and does not answer itself"}, nil},
		{"the delegate is off", func(l *lab) string { return l.ask(threads.NewOptions{}) }, func(l *lab, _ string) Input {
			return Input{Now: l.at, Delegate: Off}
		}, Why{Kind: WhyDelegateOff, Words: "the delegate is off"}, nil},
		{"whether it is on is not known", func(l *lab) string { return l.ask(threads.NewOptions{}) }, func(l *lab, _ string) Input {
			return Input{Now: l.at}
		}, Why{Kind: WhyDelegateUnknown, Words: "it awaits you, and whether the delegate is on to take it is not known here"}, nil},
		{"an act is theirs", func(l *lab) string {
			id := l.ask(threads.NewOptions{})
			opt := choice()
			opt.Act = "Buy the licence."
			l.decide(id, opt)
			return id
		}, nil, Why{Kind: WhyAct, Words: "the decision left an act that is yours to carry out", Act: "Buy the licence."}, func(line Line) bool {
			return line.Kind == KindAct && line.Decision == line.When && line.Overrulable && slices.Equal(line.Classes, []string{"design"})
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := newLab(t)
			asked := l.at.Add(time.Minute).Format(workitem.TimeFormat)
			id := c.make(l)
			in := l.on()
			if c.in != nil {
				in = c.in(l, id)
			}
			got := l.read(in)
			if len(got.NeedsYou) != 1 || got.ToTake != 0 {
				t.Fatalf("%d lines need the operator and %d are to take", len(got.NeedsYou), got.ToTake)
			}
			line := got.NeedsYou[0]
			if !reflect.DeepEqual(*line.Why, c.want) {
				t.Errorf("the reason is\n%+v, want\n%+v", *line.Why, c.want)
			}
			if line.Thread != id || line.Verdict != "" || line.Question != "We need one." || line.About != "Which library?, on Build it" || line.Item == nil || line.Item.State != "in-progress" {
				t.Errorf("the line is %+v", line)
			}
			if c.line != nil && !c.line(line) {
				t.Errorf("the line is %+v", line)
			}
			if line.Kind != KindAct && (line.Kind != KindThread || line.When != asked) {
				t.Errorf("the line is a %s since %s, want since %s", line.Kind, line.When, asked)
			}
		})
	}
}

func TestAnActNeedsTheOperatorUntilItIsDone(t *testing.T) {
	l := newLab(t)
	id := l.ask(threads.NewOptions{})
	opt := choice()
	opt.Act = "Buy the licence."
	l.decide(id, opt)
	l.lists("it waits", l.read(l.on()), []string{id}, []string{id}, []string{})
	l.reply(id, "alex", "It is bought.", threads.Marks{})
	l.lists("it is done", l.read(l.on()), []string{}, []string{id}, []string{})
}

func TestAThreadTheDelegateIsStillToTakeIsCounted(t *testing.T) {
	l := newLab(t)
	id := l.ask(threads.NewOptions{})
	asked := l.at
	at := func(after time.Duration) Input { return Input{Now: asked.Add(after), Delegate: On} }

	got := l.read(at(time.Hour))
	l.lists("at the interval of the schedule", got, []string{}, []string{}, []string{})
	if got.ToTake != 1 || got.Delegate != On {
		t.Errorf("%d are to take, with the delegate %s", got.ToTake, got.Delegate)
	}
	got = l.read(at(time.Hour + time.Second))
	l.lists("past it", got, []string{id}, []string{}, []string{})
	want := "the delegate did not decide it: it could have taken the thread from " + asked.Format(workitem.TimeFormat) + ", and has not within the 1h its schedule leaves between two looks, so flai serve may be down"
	if why := got.NeedsYou[0].Why; got.ToTake != 0 || why.Kind != WhyUndecided || why.Words != want {
		t.Errorf("%d are to take, and the reason is %+v", got.ToTake, why)
	}

	// The orchestrator has its time first, where it may answer.
	l.put(manifest.File, manifestY+"orchestration:\n  permissions:\n    answer_threads: recommend\nroles:\n  delegate:\n    after: 20m\n    schedule: \"0 */2 * * *\"\n")
	in := at(2*time.Hour + 20*time.Minute)
	in.Orchestrator = true
	l.lists("behind the orchestrator", l.read(in), []string{}, []string{}, []string{})
	in.Now = in.Now.Add(time.Second)
	l.lists("long behind the orchestrator", l.read(in), []string{id}, []string{}, []string{})
	in.Orchestrator, in.Now = false, asked.Add(2*time.Hour+time.Second)
	l.lists("with the orchestrator off", l.read(in), []string{id}, []string{}, []string{})

	// Settings that do not read are taken as their defaults.
	l.put(manifest.File, manifestY+"roles:\n  delegate:\n    after: soon\n    schedule: often\n")
	l.lists("with settings that do not read", l.read(at(time.Hour+time.Second)), []string{id}, []string{}, []string{})
}

func TestAThreadThatAwaitsSomebodyElseIsInNoList(t *testing.T) {
	l := newLab(t)
	answered := l.ask(threads.NewOptions{})
	l.reply(answered, "alex", "The first.", threads.Marks{})
	l.resolve(l.ask(threads.NewOptions{}))
	l.lists("answered and resolved", l.read(Input{Now: l.at, Delegate: Off}), []string{}, []string{}, []string{})
}

func TestADecisionMovesFromDecidedToDone(t *testing.T) {
	for _, c := range []struct {
		name string
		end  func(l *lab, id string)
	}{
		{"its item is done", func(l *lab, id string) { l.resolve(id); l.move(l.story, "done") }},
		{"its item is cancelled", func(l *lab, id string) { l.resolve(id); l.move(l.story, "cancelled") }},
		{"it is overruled", func(l *lab, id string) { l.overrule(id) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := newLab(t)
			id := l.decided(l.story)
			late := Input{Now: l.at.Add(90 * day), Delegate: On}
			l.lists("while its item is open, however old", l.read(late), []string{}, []string{id}, []string{})
			c.end(l, id)
			ended := l.at
			got := l.read(Input{Now: ended.Add(30 * day), Delegate: On})
			l.lists("30 days later", got, []string{}, []string{}, []string{id})
			if when := ended.Format(workitem.TimeFormat); got.Done[0].When != when || got.Done[0].Verdict != "The first library." {
				t.Errorf("the line says %q at %s, want it at %s", got.Done[0].Verdict, got.Done[0].When, when)
			}
			l.lists("a second after that", l.read(Input{Now: ended.Add(30*day + time.Second), Delegate: On}), []string{}, []string{}, []string{})
		})
	}
}

func TestADecisionOverruledOnADoneItemIsListedForItsOverrule(t *testing.T) {
	l := newLab(t)
	id := l.decided(l.story)
	l.resolve(id)
	l.move(l.story, "done")
	l.at = l.at.Add(60 * day)
	l.lists("long done", l.read(l.on()), []string{}, []string{}, []string{})
	l.overrule(id)
	l.lists("overruled since", l.read(l.on()), []string{}, []string{}, []string{id})
}

func TestADecisionOnATaskGoesByItsStory(t *testing.T) {
	l := newLab(t)
	id := l.decided(l.task)
	l.move(l.task, "done")
	got := l.read(l.on())
	l.lists("the task is done", got, []string{}, []string{id}, []string{})
	if it := got.Decided[0].Item; it.ID != l.task || it.State != "done" || it.Standing != threads.OnOpenItem {
		t.Errorf("the item is %+v", it)
	}
	l.at = l.at.Add(60 * day)
	l.resolve(id)
	l.move(l.story, "done")
	got = l.read(l.on())
	l.lists("its story is done", got, []string{}, []string{}, []string{id})
	if when := l.at.Format(workitem.TimeFormat); got.Done[0].When != when {
		t.Errorf("it was done at %s, want the story's %s", got.Done[0].When, when)
	}
}

func TestADecisionOnADocumentIsDoneOnceItsThreadIsResolved(t *testing.T) {
	l := newLab(t)
	id := l.decided(document)
	got := l.read(Input{Now: l.at.Add(90 * day), Delegate: On})
	l.lists("open", got, []string{}, []string{id}, []string{})
	if line := got.Decided[0]; line.Item != nil || line.About != "Which library?, on "+document || line.Anchor.Path != document {
		t.Errorf("the line is %+v", line)
	}
	l.resolve(id)
	l.lists("resolved", l.read(Input{Now: l.at.Add(30 * day), Delegate: On}), []string{}, []string{}, []string{id})
	l.lists("resolved long ago", l.read(Input{Now: l.at.Add(30*day + time.Second), Delegate: On}), []string{}, []string{}, []string{})
}

func TestTwoDecisionsOfOneThreadAreTwoLines(t *testing.T) {
	l := newLab(t)
	id := l.ask(threads.NewOptions{})
	first := l.decide(id, choice())
	l.reply(id, agent, "And the version?", threads.Marks{})
	second := l.decide(id, choice())
	got := l.read(l.on())
	l.lists("two decisions", got, []string{}, []string{id, id}, []string{})
	if a, b := got.Decided[0], got.Decided[1]; a.Decision != second || !a.Overrulable || b.Decision != first || b.Overrulable {
		t.Errorf("the lines are of %s, overrulable %t, and %s, overrulable %t", a.Decision, a.Overrulable, b.Decision, b.Overrulable)
	}
	l.overrule(id)
	got = l.read(l.on())
	l.lists("the newest is overruled", got, []string{}, []string{id}, []string{id})
	want := Overrule{At: l.at.Format(workitem.TimeFormat), By: "alex", Answer: "No, the second.", Preference: "P-07"}
	if line := got.Done[0]; line.Decision != second || line.Overrulable || line.Overrule == nil || *line.Overrule != want {
		t.Errorf("the overruled line is %+v with %+v", line, line.Overrule)
	}
	if got.Decided[0].Overrulable {
		t.Error("the older decision can be overruled")
	}
}

func TestADecisionWithNothingBehindItIsMarked(t *testing.T) {
	for _, c := range []struct {
		name string
		opt  func(*threads.DecideOptions)
		want []Mark
	}{
		{"a source, and no word of a preference", func(*threads.DecideOptions) {}, []Mark{}},
		{"no source", func(o *threads.DecideOptions) { o.Source = threads.Source{} }, []Mark{{NoSource, "rests on no source"}}},
		{"no preference", func(o *threads.DecideOptions) { o.Reason = "It is the easier one, and No preference\ncovers this." }, []Mark{{NoPreference, "no preference covers this"}}},
		{"neither", func(o *threads.DecideOptions) {
			o.Source, o.Reason = threads.Source{}, "It is easy to reverse: no preference covers this."
		}, []Mark{{NoSource, "rests on no source"}, {NoPreference, "no preference covers this"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := newLab(t)
			opt := choice()
			c.opt(&opt)
			l.decide(l.ask(threads.NewOptions{}), opt)
			if got := l.read(l.on()).Decided[0].Marks; !reflect.DeepEqual(got, c.want) {
				t.Errorf("the marks are %v, want %v", got, c.want)
			}
		})
	}
}

func TestWithTheDelegateOffEverythingIsTheOperators(t *testing.T) {
	l := newLab(t)
	earlier := l.decided(l.other)
	plain := l.ask(threads.NewOptions{})
	recommended := l.ask(threads.NewOptions{})
	l.reply(recommended, "orchestrator", "The first.", threads.Marks{Recommendation: true, Source: threads.Source{Path: document}})
	credential := l.ask(threads.NewOptions{NeedsCredential: true})
	got := l.read(Input{Now: l.at, Delegate: Off, UndecidedErr: errors.New("nothing is kept")})
	l.lists("off", got, []string{credential, recommended, plain}, []string{earlier}, []string{})
	if got.Delegate != Off || got.ToTake != 0 || len(got.Problems) != 0 || got.NeedsYou[0].Why.Kind != WhyCredential || got.NeedsYou[1].Why.Kind != WhyDelegateOff {
		t.Errorf("the ledger is %+v", got)
	}
}

func TestAnInferredPreferenceIsListedFor30Days(t *testing.T) {
	l := newLab(t)
	id := l.decided(l.story)
	stated := strings.Replace(preference(3, "2027-01-20"), "inferred", "stated", 1)
	struck := "## Struck\n\n" + strings.TrimSpace(preference(5, "2027-01-20")) + "\n- **Struck by:** alex\n- **Struck on:** 2027-01-21\n- **Reason:** none given\n"
	l.prefer(preference(1, "2027-01-01"), preference(2, "2026-12-31"), stated, preference(4, "2027-01-20"), struck)
	got := l.read(Input{Now: time.Date(2027, 1, 31, 23, 0, 0, 0, time.UTC), Delegate: On})
	l.lists("30 days after the first", got, []string{}, []string{"P-04", id, "P-01"}, []string{})
	if len(got.Problems) != 0 {
		t.Errorf("the problems are %v", got.Problems)
	}
	line := got.Decided[0]
	want := Preference{ID: "P-04", Rule: "Take the smaller library.", Applies: "a choice of library", Since: "2027-01-20", Threads: []string{"TH-0001"}}
	if line.Kind != KindPreference || line.Verdict != want.Rule || line.When != want.Since || line.Thread != id || line.About != "Which library?, on Build it" || line.Overrulable || !reflect.DeepEqual(*line.Preference, want) {
		t.Errorf("the line is %+v with %+v", line, line.Preference)
	}
}

func TestABrokenPreferenceLeavesTheOthers(t *testing.T) {
	l := newLab(t)
	l.ask(threads.NewOptions{})
	l.prefer(strings.Replace(preference(1, "2027-01-01"), "- **Applies:** a choice of library\n", "", 1), preference(2, "someday"), strings.Replace(preference(3, "2027-01-02"), "TH-0001", "TH-0099", 1))
	got := l.read(l.on())
	l.lists("two entries are broken", got, []string{}, []string{"P-03", "P-01"}, []string{})
	if len(got.Problems) != 2 || !strings.Contains(got.Problems[0], "P-01 has no Applies") || !strings.Contains(got.Problems[1], `P-02's Since is "someday"`) {
		t.Errorf("the problems are %q", got.Problems)
	}
	if c := got.Card(&got.Decided[1]); len(c.Missing) != 1 || !strings.Contains(c.Missing[0], "P-01 has no Applies") {
		t.Errorf("the card of the broken one misses %q", c.Missing)
	}
	if line := got.Decided[0]; line.Thread != "TH-0099" || line.About != "TH-0099, which is no longer there" || len(got.Card(&line).Missing) != 1 {
		t.Errorf("the line of a thread that is gone is %+v", line)
	}
}

// On a host whose flai serve has given the delegate no thread yet there is no
// file of its runs, which is nothing to say to the operator.
func TestNoRunsKeptYetIsNoProblem(t *testing.T) {
	l := newLab(t)
	l.decided(l.story)
	in := l.on()
	in.UndecidedErr = fmt.Errorf("flai serve has kept nothing yet: %w", os.ErrNotExist)
	if got := l.read(in); len(got.Problems) != 0 {
		t.Errorf("the problems are %q", got.Problems)
	}
}

func TestWhatCannotBeReadIsSaid(t *testing.T) {
	l := newLab(t)
	l.turnOff("spend")
	id := l.ask(threads.NewOptions{})
	l.leave(id, threads.LeaveOptions{Classes: []string{"spend"}, Reason: "It costs money."})
	made := l.decided(l.story)
	l.put(manifest.File, "version: [\n")
	if err := os.MkdirAll(filepath.Join(l.repo.Root, filepath.FromSlash(preferences.Path(l.repo.Manifest))), 0o755); err != nil {
		t.Fatal(err)
	}
	in := l.on()
	in.UndecidedErr = errors.New("nothing is kept")
	got := l.read(in)
	l.lists("no manifest and no record", got, []string{id}, []string{made}, []string{})
	if len(got.Problems) != 3 || !strings.Contains(got.Problems[0], "system-flow.yaml cannot be read") || !strings.Contains(got.Problems[1], "nothing is kept") || !strings.Contains(got.Problems[2], "which preferences the delegate inferred") {
		t.Errorf("the problems are %q", got.Problems)
	}
	why := got.NeedsYou[0].Why
	if why.Kind != WhyClassOff || why.Words != "the delegate left it for its class spend, and whether that is still off cannot be read" || !slices.Equal(why.Classes, []string{"spend"}) {
		t.Errorf("the reason is %+v", why)
	}
	if c := got.Card(&got.NeedsYou[0]); len(c.Missing) != 1 || !strings.Contains(c.Missing[0], "system-flow.yaml cannot be read") {
		t.Errorf("the card misses %q", c.Missing)
	}
}

func TestWhatIsNoDecisionGivesNoLine(t *testing.T) {
	l := newLab(t)
	unmarked := l.ask(threads.NewOptions{})
	l.reply(unmarked, threads.Delegate, "Verdict: The first library.", threads.Marks{})
	broken := l.decided(l.story)
	th, err := threads.Get(l.repo, broken)
	if err != nil {
		t.Fatal(err)
	}
	th.Body, th.Status = strings.Replace(th.Body, "Reason: It fits.\n\n", "", 1), "open"
	if err := th.Save(); err != nil {
		t.Fatal(err)
	}
	got := l.read(l.on())
	l.lists("with the delegate on", got, []string{}, []string{}, []string{})
	if got.ToTake != 2 {
		t.Errorf("%d are to take, want both", got.ToTake)
	}
	l.lists("with it off", l.read(Input{Now: l.at, Delegate: Off}), []string{broken, unmarked}, []string{}, []string{})
}

func TestAThreadWhoseItemIsGoneStays(t *testing.T) {
	l := newLab(t)
	made, asked := l.decided(l.other), l.ask(threads.NewOptions{On: l.other})
	it, err := l.repo.Get(l.other)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(it.Path); err != nil {
		t.Fatal(err)
	}
	got := l.read(Input{Now: l.at, Delegate: Off})
	l.lists("its item is gone", got, []string{asked}, []string{made}, []string{})
	line := got.Decided[0]
	if want := (Item{ID: l.other, Standing: threads.OnNoItem, Gone: true}); *line.Item != want || line.About != "Which library?, on S-0002, which is no longer there" {
		t.Errorf("the line is %+v with %+v", line, line.Item)
	}
	if c := got.Card(&line); c.Built != nil || c.Effects == nil || c.Effects.Drafts != "improvement" {
		t.Errorf("the card is %+v", c)
	}
	l.resolve(made)
	l.lists("and its thread is resolved", l.read(Input{Now: l.at, Delegate: Off}), []string{asked}, []string{}, []string{made})
}

func TestAProjectWithNoThreadsHasAnEmptyLedger(t *testing.T) {
	l := newLab(t)
	data, err := json.Marshal(l.read(Input{Now: l.at, Delegate: On}))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"at":"2027-01-01T08:05:00Z","delegate":"on","needs_you_count":0,"to_take":0,"needs_you":[],"decided":[],"done":[],"problems":[]}`
	if string(data) != want {
		t.Errorf("the ledger is\n%s, want\n%s", data, want)
	}
}

func TestThreadsOrItemsThatCannotBeReadAreAnError(t *testing.T) {
	l := newLab(t)
	l.put("wip/threads/TH-0001-broken.md", "no front matter\n")
	if _, err := Read(l.git, l.repo, l.on()); err == nil || !strings.Contains(err.Error(), "the threads cannot be read") {
		t.Errorf("a broken thread gives %v", err)
	}
	l = newLab(t)
	was := listItems
	t.Cleanup(func() { listItems = was })
	listItems = func(*workitem.Repo) ([]*workitem.Item, error) { return nil, errors.New("no folder") }
	if _, err := Read(l.git, l.repo, l.on()); err == nil || !strings.Contains(err.Error(), "the items cannot be read: no folder") {
		t.Errorf("items that cannot be listed give %v", err)
	}
}

func TestAnItemWhoseFileIsBrokenIsSaid(t *testing.T) {
	l := newLab(t)
	l.decided(l.other)
	it, err := l.repo.Get(l.other)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(it.Path, []byte("no front matter\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := l.read(l.on())
	l.lists("its item is broken", got, []string{}, []string{"TH-0001"}, []string{})
	if len(got.Problems) != 1 || !strings.Contains(got.Problems[0], filepath.Base(it.Path)) {
		t.Errorf("the problems are %q", got.Problems)
	}
	line := got.Decided[0]
	if line.Item.Gone || line.About != "Which library?, on S-0002, which cannot be read" || len(got.Card(&line).Missing) != 1 {
		t.Errorf("the line is %+v, and its card misses %q", line, got.Card(&line).Missing)
	}
}

func TestOfFindsTheLineOfAThread(t *testing.T) {
	l := newLab(t)
	old, answered := l.decided(l.story), l.ask(threads.NewOptions{On: l.other})
	l.reply(answered, "alex", "The first.", threads.Marks{})
	l.resolve(old)
	l.move(l.story, "done")
	l.at = l.at.Add(60 * day)
	asked := l.ask(threads.NewOptions{On: l.other})
	got := l.read(Input{Now: l.at, Delegate: Off})
	l.lists("long done", got, []string{asked}, []string{}, []string{})
	if line, err := got.Of("TH-1"); err != nil || line.Thread != old || line.Kind != KindDecision || !line.Overrulable {
		t.Errorf("the decision that no list has gives %+v, %v", line, err)
	}
	if line, err := got.Of(asked); err != nil || line.Why == nil {
		t.Errorf("a thread that needs the operator gives %+v, %v", line, err)
	}
	for id, want := range map[string]string{answered: "has no decision of the delegate's", "TH-0099": "not found"} {
		if _, err := got.Of(id); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s gives %v, want %q", id, err, want)
		}
	}
}

// A thread asked on again after a decision needs the operator for the new
// question, so that is its line, and the decision is the one before it.
func TestOfAThreadAskedOnAgainIsWhatItAsksNow(t *testing.T) {
	l := newLab(t)
	id := l.decided(l.story)
	l.reply(id, agent, "And which version?", threads.Marks{})
	got := l.read(Input{Now: l.at, Delegate: Off})
	l.lists("asked again", got, []string{id}, []string{id}, []string{})
	line, err := got.Of(id)
	if err != nil || line.Kind != KindThread || line.Why == nil || line.Why.Kind != WhyDelegateOff || line.Question != "And which version?" {
		t.Fatalf("the thread gives %+v, %v", line, err)
	}
	if before := got.DecidedBefore(line); before == nil || before.Verdict != "The first library." || !before.Overrulable {
		t.Errorf("the decision before it is %+v", before)
	}

	l = newLab(t)
	id = l.decided(l.story)
	got = l.read(Input{Now: l.at, Delegate: Off})
	if line, err = got.Of(id); err != nil || line.Kind != KindDecision || got.DecidedBefore(line) != nil {
		t.Errorf("a thread that asks nothing since gives %+v, %v", line, err)
	}
}

// reads counts what Read takes from the project.
func reads(t *testing.T) map[string]int {
	t.Helper()
	n := map[string]int{}
	ths, its, prefs, m := listThreads, listItems, readPreferences, loadManifest
	t.Cleanup(func() { listThreads, listItems, readPreferences, loadManifest = ths, its, prefs, m })
	listThreads = func(r *workitem.Repo) ([]*threads.Thread, error) { n["threads"]++; return ths(r) }
	listItems = func(r *workitem.Repo) ([]*workitem.Item, error) { n["items"]++; return its(r) }
	readPreferences = func(root string, man manifest.Manifest) (preferences.Record, error) {
		n["preferences"]++
		return prefs(root, man)
	}
	loadManifest = func(path string) (manifest.Manifest, error) { n["manifest"]++; return m(path) }
	return n
}

func TestTwoThousandThreadsAreReadOnce(t *testing.T) {
	l := newLab(t)
	l.move(l.other, "in-progress")
	var texts []string
	for _, on := range []string{l.story, l.other} {
		th, err := threads.Get(l.repo, l.decided(on))
		if err != nil {
			t.Fatal(err)
		}
		texts = append(texts, th.Marshal())
	}
	for n := 3; n <= 2000; n++ {
		id := fmt.Sprintf("TH-%04d", n)
		l.put("wip/threads/"+id+"-which-library.md", strings.ReplaceAll(texts[n%2], fmt.Sprintf("TH-%04d", n%2+1), id))
	}
	n := reads(t)
	got := l.read(l.on())
	if len(got.Decided) != 2000 || len(l.git.calls) != 0 {
		t.Fatalf("%d lines and the git calls %q, want 2000 and none", len(got.Decided), l.git.calls)
	}
	got.AddCards()
	if want := map[string]int{"threads": 1, "items": 1, "preferences": 1, "manifest": 1}; !reflect.DeepEqual(n, want) {
		t.Errorf("the reads are %v, want %v", n, want)
	}
	if len(l.git.calls) != 2 {
		t.Errorf("git was called %d times for two stories:\n%s", len(l.git.calls), strings.Join(l.git.calls, "\n"))
	}
	if c := got.Decided[1999].Card; c == nil || len(c.Options) != 2 {
		t.Errorf("the last card is %+v", c)
	}
}

// Open asks the host for what the files do not say, and the rest stands where
// the host cannot tell.
func TestOpenTakesWhatTheHostSays(t *testing.T) {
	l := newLab(t)
	id := l.ask(threads.NewOptions{})
	says := func(on bool, err error) func() (bool, error) { return func() (bool, error) { return on, err } }
	left := func(err error) func() ([]Undecided, error) {
		return func() ([]Undecided, error) {
			return []Undecided{{Thread: id, At: "2027-01-01T09:00:00Z", Why: "it failed"}}, err
		}
	}
	broken := errors.New("it is\nbroken")
	for name, c := range map[string]struct {
		host     Host
		state    State
		why      WhyKind
		problems []string
	}{
		"on, and undecided":          {Host{says(true, nil), says(true, nil), left(nil)}, On, WhyUndecided, nil},
		"off":                        {Host{says(false, nil), nil, nil}, Off, WhyDelegateOff, nil},
		"not known":                  {Host{says(false, broken), nil, nil}, Unknown, WhyDelegateUnknown, []string{"whether the delegate is on is not known: it is broken"}},
		"the orchestrator not known": {Host{says(true, nil), says(false, broken), left(nil)}, On, WhyUndecided, []string{"whether the orchestrator is on is not known"}},
		"the runs not known":         {Host{says(true, nil), says(false, nil), left(broken)}, On, WhyUndecided, []string{"which threads the delegate failed to decide cannot be told"}},
	} {
		got, err := Open(l.git, l.repo, l.at, c.host)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got.Delegate != c.state || len(got.NeedsYou) != 1 || got.NeedsYou[0].Why.Kind != c.why || len(got.Problems) != len(c.problems) {
			t.Errorf("%s: %+v", name, got)
			continue
		}
		for i, want := range c.problems {
			if !strings.Contains(got.Problems[i], want) {
				t.Errorf("%s: the problem %q lacks %q", name, got.Problems[i], want)
			}
		}
	}
}
