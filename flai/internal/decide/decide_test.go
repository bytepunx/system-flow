package decide

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const (
	agent     = "agent-S-0001"
	manifestY = "version: 1\nname: t\nkey: t\nowner: alex\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
)

var t0 = time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC)

// asked is a project whose story's agent asks to waive criteria 2 and 3 on
// TH-0001.
func asked(t *testing.T) *workitem.Repo {
	t.Helper()
	root := t.TempDir()
	for _, d := range []string{"design", "docs", "wip/kanban/epics", "wip/kanban/stories", "wip/kanban/tasks", "wip/agents"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "system-flow.yaml"), []byte(manifestY), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "S", Owner: "alex", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	change(t, repo, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [x] it is built\n- [ ] it runs on the host\n- [ ] it is seen by hand\n")
	if _, err := threads.New(repo, threads.NewOptions{Title: "Waive them?", On: it.ID, Author: agent, Text: "Only the host shows them.", AskWaiver: []int{2, 3}, Now: t0}); err != nil {
		t.Fatal(err)
	}
	return repo
}

// change replaces a text of the story's file.
func change(t *testing.T, repo *workitem.Repo, was, is string) {
	t.Helper()
	it := story(t, repo)
	data, err := os.ReadFile(it.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), was) {
		t.Fatalf("the story lacks %q:\n%s", was, data)
	}
	if err := os.WriteFile(it.Path, []byte(strings.Replace(string(data), was, is, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func story(t *testing.T, repo *workitem.Repo) *workitem.Item {
	t.Helper()
	it, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	return it
}

// files is every file below the project's wip folder.
func files(t *testing.T, repo *workitem.Repo) map[string]string {
	t.Helper()
	out := map[string]string{}
	if err := filepath.WalkDir(filepath.Join(repo.Root, "wip"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		out[path] = string(data)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func why() threads.DecideOptions {
	return threads.DecideOptions{Verdict: "They are waived.", Reason: "Only the host shows them."}
}

// decision is the thread's newest entry as a decision.
func decision(t *testing.T, repo *workitem.Repo) *threads.Decision {
	t.Helper()
	th, err := threads.Get(repo, "TH-0001")
	if err != nil {
		t.Fatal(err)
	}
	es := th.Entries()
	return es[len(es)-1].Decision
}

// One call takes one form, and an agreement and its commit go together. What
// is refused writes nothing, and the words name the arguments as they were
// given.
func TestACallTakesOneForm(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		form   Form
		change func(*threads.DecideOptions)
		want   []string
	}{
		"a waiver and a confirmation":    {Form{Waive: []int{2}}, func(o *threads.DecideOptions) { o.Confirm = true }, []string{"--waive and --confirm do not go together", "give --waive alone", "in --reason"}},
		"a waiver and an answer":         {Form{Waive: []int{2}}, func(o *threads.DecideOptions) { o.Answer = "Do the third." }, []string{"--waive and --answer do not go together", "give --waive alone"}},
		"an allow and a deny":            {Form{Allow: true, Deny: true}, nil, []string{"--allow and --deny do not go together"}},
		"an allow and an answer":         {Form{Allow: true}, func(o *threads.DecideOptions) { o.Answer = "Go on." }, []string{"--answer and --allow do not go together"}},
		"a deny and a confirmation":      {Form{Deny: true}, func(o *threads.DecideOptions) { o.Confirm = true }, []string{"--confirm and --deny do not go together"}},
		"a waiver and an allow":          {Form{Waive: []int{2}, Allow: true}, nil, []string{"--waive and --allow do not go together"}},
		"an agreement and a waiver":      {Form{Waive: []int{2}, Accept: true, Commit: "4f1c2d9"}, nil, []string{"--waive and --accept do not go together"}},
		"an agreement and an answer":     {Form{Accept: true, Commit: "4f1c2d9"}, func(o *threads.DecideOptions) { o.Answer = "Yes." }, []string{"--answer and --accept do not go together"}},
		"an agreement with no commit":    {Form{Accept: true, Commit: " "}, nil, []string{"--accept needs --commit"}},
		"a commit with no agreement":     {Form{Waive: []int{2}, Commit: "4f1c2d9"}, nil, []string{"--commit goes with --accept alone"}},
		"a commit with an answer":        {Form{Commit: "4f1c2d9"}, func(o *threads.DecideOptions) { o.Answer = "Yes." }, []string{"--commit goes with --accept alone"}},
		"no form":                        {Form{}, nil, []string{"it has no choice"}},
		"a confirmation and an answer":   {Form{}, func(o *threads.DecideOptions) { o.Confirm, o.Answer = true, "Yes." }, []string{"do one of the two"}},
		"an allow on a waiver ask":       {Form{Allow: true}, nil, []string{"is no permission prompt"}},
		"an agreement on a waiver ask":   {Form{Accept: true, Commit: "4f1c2d9"}, nil, []string{"does not ask for the acceptance"}},
		"a ticked criterion":             {Form{Waive: []int{1}}, nil, []string{"does not ask about criterion 1"}},
		"a criterion there is not":       {Form{Waive: []int{2, 9}}, nil, []string{"does not ask about criterion 9"}},
		"a class of another kind":        {Form{Waive: []int{2}}, func(o *threads.DecideOptions) { o.Classes = []string{"routine"} }, []string{"whose class is waivers"}},
		"a waiver with no reason":        {Form{Waive: []int{2}}, func(o *threads.DecideOptions) { o.Reason = " " }, []string{"it has no reason"}},
		"a waiver's reason in two lines": {Form{Waive: []int{2}}, func(o *threads.DecideOptions) { o.Reason = "Only the host shows it.\nAnd it is late." }, []string{"say why in one line", "Nothing was written"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			repo := asked(t)
			was := files(t, repo)
			opt := why()
			if c.change != nil {
				c.change(&opt)
			}
			c.form.Spell = func(name string) string { return "--" + name }
			_, err := Decide(execx.System{}, repo, "TH-0001", c.form, opt, t0.Add(time.Minute))
			for _, w := range c.want {
				if err == nil || !strings.Contains(err.Error(), w) {
					t.Errorf("answered %v, want %q", err, w)
				}
			}
			if is := files(t, repo); !reflect.DeepEqual(was, is) {
				t.Errorf("a refused decision wrote:\n%v", is)
			}
		})
	}
	if _, err := Decide(execx.System{}, asked(t), "TH-0099", Form{Waive: []int{2}}, why(), t0); err == nil || !strings.Contains(err.Error(), "TH-0099") {
		t.Errorf("a thread there is not: %v", err)
	}
}

// A waiver is on the story by the delegate, whatever order and however often
// its number is given, and a criterion left open is in the decision.
func TestAWaiverIsWrittenOnTheStoryAndTheThread(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		given, waived, open []int
	}{
		"one":  {[]int{3}, []int{3}, []int{2}},
		"both": {[]int{3, 2, 3}, []int{2, 3}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			repo := asked(t)
			if _, err := Decide(execx.System{}, repo, "TH-0001", Form{Waive: c.given}, why(), t0.Add(time.Minute)); err != nil {
				t.Fatal(err)
			}
			words := map[int]string{2: "it runs on the host", 3: "it is seen by hand"}
			var want []workitem.Waiver
			for _, n := range c.waived {
				want = append(want, workitem.Waiver{Criterion: words[n], Reason: why().Reason, By: "delegate", At: "2027-01-01T08:01:00Z", Thread: "TH-0001"})
			}
			if got := story(t, repo).Waivers; !reflect.DeepEqual(got, want) {
				t.Errorf("the story's waivers are\n%+v\nwant\n%+v", got, want)
			}
			if d := decision(t, repo); d == nil || !reflect.DeepEqual(d.Waives, c.waived) || !reflect.DeepEqual(d.LeavesOpen, c.open) {
				t.Errorf("the decision: %+v", d)
			}
		})
	}
}

// A story changed after it was judged keeps the change: nothing is waived, and
// the thread is as it was.
func TestAStoryChangedMeanwhileIsNotWaivedOver(t *testing.T) {
	t.Parallel()
	repo := asked(t)
	opt := why()
	opt.Waive = []int{2}
	w, err := judgeWaiver(repo, "TH-0001", opt)
	if err != nil {
		t.Fatal(err)
	}
	change(t, repo, "- [ ] it runs on the host\n", "- [ ] it runs on two hosts\n")
	was := files(t, repo)
	if _, err := w.write(execx.System{}, repo, t0.Add(time.Minute)); err == nil || !strings.Contains(err.Error(), "S-0001 changed while the decision on TH-0001 was made, so nothing is waived") {
		t.Errorf("answered %v", err)
	}
	if is := files(t, repo); !reflect.DeepEqual(was, is) {
		t.Errorf("a refused waiver wrote:\n%v", is)
	}
	// Made again, the call reads the story as it is, whose criterion the
	// thread does not ask about.
	if _, err := Decide(execx.System{}, repo, "TH-0001", Form{Waive: []int{2}}, why(), t0.Add(time.Minute)); err == nil || !strings.Contains(err.Error(), "does not ask about criterion 2 of S-0001 as it is worded now") {
		t.Errorf("made again: %v", err)
	}
}

// When the thread cannot be written after the waiver was, the error says what
// was written, and the same call made again writes the decision and keeps the
// waiver as it was.
func TestTheSameCallFinishesADecisionWhoseThreadWasNotWritten(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes to a folder of any mode")
	}
	repo := asked(t)
	dir := threads.Dir(repo)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	call := func(m int) error {
		_, err := Decide(execx.System{}, repo, "TH-0001", Form{Waive: []int{2, 3}}, why(), t0.Add(time.Duration(m)*time.Minute))
		return err
	}
	for m := 1; m <= 2; m++ { // it fails the same way until the thread can be written
		err := call(m)
		for _, want := range []string{"the waiver of criteria 2, 3 of S-0001 is written, by delegate", "the decision on TH-0001 is not", "make the same call again"} {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("call %d answered %v, want %q", m, err, want)
			}
		}
		if d := decision(t, repo); d != nil {
			t.Errorf("call %d decided the thread: %+v", m, d)
		}
	}
	waived := story(t, repo).Waivers
	if len(waived) != 2 || waived[0].At != "2027-01-01T08:01:00Z" {
		t.Fatalf("the story's waivers: %+v", waived)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := call(3); err != nil {
		t.Fatalf("the same call again: %v", err)
	}
	if d := decision(t, repo); d == nil || !reflect.DeepEqual(d.Waives, []int{2, 3}) {
		t.Errorf("the decision: %+v", d)
	}
	if got := story(t, repo).Waivers; !reflect.DeepEqual(got, waived) {
		t.Errorf("the waivers were written again:\n%+v\nwere\n%+v", got, waived)
	}
}
