package kluster

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
)

// quick is the wait of the tests where nobody takes the request, which wait
// it out. A test that expects an answer asks with patient.
var quick = Wait{Take: 50 * time.Millisecond, Answer: 5 * time.Second, Poll: 5 * time.Millisecond}

// patient is the wait of the tests that expect an answer. It is there within
// a few polls on a fast host; the 30 seconds are for a loaded one, which may
// run the stand-in for flai serve late (I-0632).
var patient = Wait{Take: 30 * time.Second, Answer: 30 * time.Second, Poll: 5 * time.Millisecond}

// serve stands in for flai serve: it looks for pending requests in root's
// requests folder, takes the first with Take, and answers with what answer
// makes of it. The request it took arrives on the channel.
func serve(t *testing.T, root string, answer func(Request) Answer) <-chan Request {
	t.Helper()
	return serveIn(t, HostRequests(root), answer)
}

// serveIn is serve for the requests folder r.
func serveIn(t *testing.T, r Requests, answer func(Request) Answer) <-chan Request {
	t.Helper()
	return serveAfter(t, r, 0, answer)
}

// serveAfter is serveIn for a flai serve that first looks after late. It looks
// until its test ends, whose cleanup waits for it to return, so that it never
// gives up on a slow asker and its writes and errors never outlive t (D-0844).
// The channel is closed once it returns.
func serveAfter(t *testing.T, r Requests, late time.Duration, answer func(Request) Answer) <-chan Request {
	t.Helper()
	got, stop := make(chan Request, 1), make(chan struct{})
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		defer close(got)
		for wait := late; ; wait = 2 * time.Millisecond {
			select {
			case <-stop:
				return
			case <-time.After(wait):
			}
			pending, err := r.Pending()
			if err != nil {
				t.Errorf("the pending requests: %v", err)
				return
			}
			for _, p := range pending {
				req, ok, err := r.Take(p.Story, p.Kind)
				if err != nil {
					t.Errorf("take %s's %s: %v", p.Story, p.Kind, err)
					return
				}
				if !ok {
					continue
				}
				got <- req
				if err := r.WriteAnswer(answer(req)); err != nil {
					t.Errorf("the answer: %v", err)
				}
				return
			}
		}
	}()
	t.Cleanup(func() {
		close(stop)
		<-ended
	})
	return got
}

// ADR-0292 §1: a request flai serve takes is answered with the job's id and
// the jobs ahead of it, the request stamped with when it was asked, and the
// files left behind are cleared.
func TestAskAnswersTheJobFlaiServeQueues(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	queued := time.Date(2026, 11, 13, 7, 33, 53, 0, time.UTC)
	got := serve(t, root, func(r Request) Answer {
		return Answer{Job: JobID(r.Story, r.Kind, queued), Kind: r.Kind, Story: r.Story, Ahead: 2, Started: true}
	})
	a, err := Ask(context.Background(), root, Request{Story: "s-0660", Kind: KindDeploy, By: "agent-S-0660"}, patient)
	if err != nil {
		t.Fatal(err)
	}
	if a.Job != "S-0660-deploy-20261113T073353Z" || a.Ahead != 2 || !a.Started || a.Found() || a.Refused() || a.Kind != KindDeploy {
		t.Errorf("the answer: %+v", a)
	}
	req := <-got
	if req.Story != "S-0660" || req.Kind != KindDeploy || req.By != "agent-S-0660" || req.At.IsZero() {
		t.Errorf("the request flai serve took: %+v", req)
	}
	for _, suffix := range []string{RequestSuffix, TakenSuffix, AnswerSuffix} {
		if _, err := os.Stat(RequestFile(root, "S-0660", KindDeploy, suffix)); !os.IsNotExist(err) {
			t.Errorf("the %s file is left behind: %v", suffix, err)
		}
	}
}

// ADR-0292 §1: a checks request is asked as a deploy is, in its own file.
func TestAskAsksForAChecksRun(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	queued := time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC)
	got := serve(t, root, func(r Request) Answer {
		return Answer{Job: JobID(r.Story, r.Kind, queued), Kind: r.Kind, Story: r.Story, Started: true}
	})
	a, err := Ask(context.Background(), root, Request{Story: "S-0661", Kind: KindChecks, By: "agent-S-0661"}, patient)
	if err != nil {
		t.Fatal(err)
	}
	if a.Job != "S-0661-checks-20261113T090000Z" || !a.Started || a.Kind != KindChecks {
		t.Errorf("the answer: %+v", a)
	}
	if req := <-got; req.Kind != KindChecks || req.Story != "S-0661" {
		t.Errorf("the request flai serve took: %+v", req)
	}
}

// I-0632: a request is answered though flai serve first looks for it 200ms
// after it is asked, as a stand-in a loaded host runs late does.
func TestAskIsAnsweredByAFlaiServeThatLooksLate(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	serveAfter(t, HostRequests(root), 200*time.Millisecond, func(r Request) Answer {
		return Answer{Job: "S-0661-checks-20261113T090000Z", Kind: r.Kind, Story: r.Story, Started: true}
	})
	a, err := Ask(context.Background(), root, Request{Story: "S-0661", Kind: KindChecks, By: "agent-S-0661"}, patient)
	if err != nil {
		t.Fatal(err)
	}
	if a.Job != "S-0661-checks-20261113T090000Z" || !a.Started {
		t.Errorf("the answer: %+v", a)
	}
}

// I-0632: a stand-in for flai serve that nobody asks stops when its test ends.
func TestAServeNobodyAsksStopsWithItsTest(t *testing.T) {
	t.Parallel()
	var got <-chan Request
	t.Run("nobody asks", func(t *testing.T) {
		got = serve(t, t.TempDir(), func(r Request) Answer { return Answer{Story: r.Story} })
	})
	select {
	case req, took := <-got:
		if took {
			t.Errorf("the stand-in took %+v, which nobody asked", req)
		}
	default:
		t.Error("the stand-in still looks for a request after its test ended")
	}
}

// ADR-0292 §1: a request while a job of the story waits or runs is answered
// with that job, which it did not queue.
func TestAskAnswersAJobAlreadyQueued(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	serve(t, root, func(r Request) Answer {
		return Answer{Job: "S-0660-deploy-20261113T070000Z", Kind: r.Kind, Story: r.Story, Ahead: 1}
	})
	a, err := Ask(context.Background(), root, Request{Story: "S-0660", Kind: KindTeardown, By: "agent-S-0660"}, patient)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Found() || a.Started || a.Refused() || a.Job != "S-0660-deploy-20261113T070000Z" || a.Ahead != 1 {
		t.Errorf("an answer naming the job waiting: %+v", a)
	}
}

// ADR-0292 §1: a refusal queues nothing and says why and what to do.
func TestAskAnswersARefusal(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	reason := "the kluster host action is off; the operator turns it on with flai serve enable kluster"
	serve(t, root, func(r Request) Answer { return Answer{Kind: r.Kind, Story: r.Story, Reason: reason} })
	a, err := Ask(context.Background(), root, Request{Story: "S-0660", Kind: KindDeploy, By: "agent-S-0660"}, patient)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Refused() || a.Found() || a.Job != "" || a.Reason != reason {
		t.Errorf("a refusal: %+v", a)
	}
}

// S-1033 (ADR-0402 § 2): a refusal carries the operator's steps its reason
// names, and the asker reads them back with the method and params as flai
// serve wrote them; an answer with none writes no actions key.
func TestKlusterRefActARefusalCarriesItsActionsToTheAsker(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	reason := "the kluster host action is off for this project: turning it on is the operator's, with **Turn on kluster** or flai serve enable kluster"
	want := []actions.Action{actions.TurnOn("kluster")}
	serve(t, root, func(r Request) Answer { return Answer{Kind: r.Kind, Story: r.Story, Reason: reason, Actions: want} })
	a, err := Ask(context.Background(), root, Request{Story: "S-0660", Kind: KindDeploy, By: "agent-S-0660"}, patient)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Refused() || a.Reason != reason {
		t.Errorf("a refusal: %+v", a)
	}
	klusterRefActSame(t, "the refusal", a.Actions, want)
	if a := a.Actions; len(a) == 1 && (a[0].Method != "settings.action" || a[0].Params["action"] != "kluster" || a[0].Params["on"] != true) {
		t.Errorf("the refusal's action is %s %v, want settings.action turning kluster on", a[0].Method, a[0].Params)
	}
	data, err := json.Marshal(Answer{Kind: KindDeploy, Story: "S-0661", Reason: "no"})
	if err != nil || strings.Contains(string(data), "actions") {
		t.Errorf("an answer with no actions writes the key: %s %v", data, err)
	}
}

// S-1033 (ADR-0402 § 2): a job that ended refused keeps the operator's steps
// its error names in its state, read back as written.
func TestKlusterRefActAnEndedJobKeepsItsActions(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	queued := time.Date(2026, 12, 24, 7, 0, 0, 0, time.UTC)
	want := []actions.Action{actions.Deploy("S-0662"), actions.RunChecks("S-0662")}
	j := AskedJob{ID: JobID("S-0662", KindChecks, queued), Kind: KindChecks, Story: "S-0662", By: "agent-S-0662", QueuedAt: queued,
		EndedAt: queued.Add(time.Minute), Outcome: OutcomeRefused, Error: "deploy it first", Actions: want}
	if err := WriteAskedJob(root, j); err != nil {
		t.Fatal(err)
	}
	got, ok, err := ReadAskedJob(root, "S-0662")
	if err != nil || !ok {
		t.Fatalf("the job: %v %v", ok, err)
	}
	klusterRefActSame(t, "the ended job's state", got.Actions, want)
}

// klusterRefActSame fails the test unless got is want, action for action.
func klusterRefActSame(t *testing.T, what string, got, want []actions.Action) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s carries %+v, want %+v", what, got, want)
	}
}

// ADR-0292 §1: a request no flai serve takes in time is withdrawn, and the
// error is ErrServeNotTaking, saying the operator runs the job in a shell.
func TestAskNotTakenIsWithdrawn(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	_, err := Ask(context.Background(), root, Request{Story: "S-0660", Kind: KindDeploy, By: "agent-S-0660"}, quick)
	if !errors.Is(err, ErrServeNotTaking) || !strings.Contains(err.Error(), "the operator runs flai kluster deploy") {
		t.Fatalf("a request no one took: %v", err)
	}
	if _, err := os.Stat(RequestFile(root, "S-0660", KindDeploy, RequestSuffix)); !os.IsNotExist(err) {
		t.Errorf("the request was not withdrawn: %v", err)
	}
	if pending, err := Pending(root); err != nil || len(pending) != 0 {
		t.Errorf("nothing is pending once it is withdrawn: %v %v", pending, err)
	}
}

// A request for no story, or for a kind flai serve does not run, writes
// nothing.
func TestAskRefusesARequestItCannotName(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, req := range []Request{{Story: "T-0001", Kind: KindDeploy}, {Story: "S-0660", Kind: "promote"}, {Story: "S-0660/../x", Kind: KindDeploy}} {
		if _, err := Ask(context.Background(), root, req, quick); err == nil || errors.Is(err, ErrServeNotTaking) {
			t.Errorf("%+v: %v", req, err)
		}
	}
	if _, err := os.Stat(RequestsDir(root)); !os.IsNotExist(err) {
		t.Errorf("nothing is written: %v", err)
	}
}

// Pending lists the requests oldest first; Take renames one to its taken
// file, and a request withdrawn first is not taken.
func TestPendingAndTake(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if pending, err := Pending(root); err != nil || len(pending) != 0 {
		t.Fatalf("no folder, nothing pending: %v %v", pending, err)
	}
	if err := os.MkdirAll(RequestsDir(root), 0o755); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 11, 13, 7, 0, 0, 0, time.UTC)
	for i, story := range []string{"S-0002", "S-0001"} {
		data := `{"story":"` + story + `","kind":"deploy","by":"agent-` + story + `","at":"` + at.Add(time.Duration(i)*time.Second).Format(time.RFC3339) + `"}`
		if err := os.WriteFile(RequestFile(root, story, KindDeploy, RequestSuffix), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pending, err := Pending(root)
	if err != nil || len(pending) != 2 || pending[0].Story != "S-0002" || pending[1].Story != "S-0001" || pending[0].By != "agent-S-0002" {
		t.Fatalf("pending, oldest first: %+v %v", pending, err)
	}
	req, ok, err := Take(root, "S-0002", KindDeploy)
	if err != nil || !ok || req.Story != "S-0002" || !req.At.Equal(at) {
		t.Fatalf("take: %+v %v %v", req, ok, err)
	}
	if _, err := os.Stat(RequestFile(root, "S-0002", KindDeploy, TakenSuffix)); err != nil {
		t.Errorf("the taken file: %v", err)
	}
	if _, ok, err := Take(root, "S-0002", KindDeploy); ok || err != nil {
		t.Errorf("a request taken already is not taken again: %v %v", ok, err)
	}
}

// ADR-0335 §3: again on a request, which WriteNew writes and Take reads, and
// on a job's state, round-trips through JSON; a request or a state written
// without it, as an older flai writes them, reads again false, and one with
// it false writes no again.
func TestAgainRoundTripsOnARequestAndAJobsState(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	at := time.Date(2026, 11, 29, 7, 0, 0, 0, time.UTC)
	r := HostRequests(root)
	if err := r.WriteNew(Request{Story: "s-0862", Kind: KindDeploy, By: "agent-S-0862", At: at, Again: true}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(r.File("S-0862", KindDeploy, RequestSuffix))
	if err != nil || !strings.Contains(string(data), `"again": true`) {
		t.Fatalf("the request written does not say again:\n%s %v", data, err)
	}
	if req, ok, err := r.Take("S-0862", KindDeploy); err != nil || !ok || !req.Again || req.Story != "S-0862" || req.By != "agent-S-0862" || !req.At.Equal(at) {
		t.Errorf("the request asked again taken: %+v %v %v", req, ok, err)
	}
	older := `{"story":"S-0863","kind":"checks","by":"agent-S-0863","at":"` + at.Format(time.RFC3339) + `"}`
	if err := os.WriteFile(r.File("S-0863", KindChecks, RequestSuffix), []byte(older), 0o644); err != nil {
		t.Fatal(err)
	}
	if req, ok, err := r.Take("S-0863", KindChecks); err != nil || !ok || req.Again {
		t.Errorf("a request without again: %+v %v %v", req, ok, err)
	}

	j := AskedJob{ID: JobID("S-0862", KindDeploy, at), Kind: KindDeploy, Story: "S-0862", By: "agent-S-0862", QueuedAt: at, Again: true}
	if err := WriteAskedJob(root, j); err != nil {
		t.Fatal(err)
	}
	if got, ok, err := ReadAskedJob(root, "S-0862"); err != nil || !ok || !got.Again {
		t.Errorf("a job asked again: %+v %v %v", got, ok, err)
	}
	j.Again = false
	if err := WriteAskedJob(root, j); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(JobFile(root, "S-0862")); err != nil || strings.Contains(string(data), "again") {
		t.Errorf("a job not asked again writes again:\n%s %v", data, err)
	}
	older = `{"id":"S-0863-checks-20261129T070000Z","kind":"checks","story":"S-0863","by":"agent-S-0863","queued_at":"` + at.Format(time.RFC3339) + `"}`
	if err := os.WriteFile(JobFile(root, "S-0863"), []byte(older), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, ok, err := ReadAskedJob(root, "S-0863"); err != nil || !ok || got.Again {
		t.Errorf("a job's state without again: %+v %v %v", got, ok, err)
	}
}

// ADR-0335 §3: WriteNew never writes over a request that waits, saying so
// with fs.ErrExist, leaves no file of its own behind, and refuses a request
// it cannot name.
func TestWriteNewNeverWritesOverARequest(t *testing.T) {
	t.Parallel()
	r := AgentRequests(t.TempDir(), "S-0862")
	agent := Request{Story: "S-0862", Kind: KindDeploy, By: "agent-S-0862", At: time.Now().UTC()}
	if err := r.WriteNew(agent); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(r.File("S-0862", KindDeploy, RequestSuffix)); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("a request in an agent folder is not private: %v %v", info, err)
	}
	err := r.WriteNew(Request{Story: "S-0862", Kind: KindDeploy, By: "agent-S-0862", Again: true})
	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("a second request over the first: %v, want fs.ErrExist", err)
	}
	if req, _, _ := r.Take("S-0862", KindDeploy); req.Again {
		t.Errorf("the request waiting was written over: %+v", req)
	}
	entries, _ := os.ReadDir(r.Dir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			t.Errorf("WriteNew left %s behind", e.Name())
		}
	}
	if err := r.WriteNew(Request{Story: "nope", Kind: KindDeploy}); err == nil {
		t.Errorf("a request for no story was written")
	}
}

// ADR-0335 §3: Waits sees a story's request or held request of any kind,
// never another story's, its taken request, or its answer.
func TestWaitsSeesARequestOrAHeldRequestOfTheStory(t *testing.T) {
	t.Parallel()
	r := HostRequests(t.TempDir())
	if r.Waits("S-0862") {
		t.Fatal("no folder, nothing waits")
	}
	if err := os.MkdirAll(r.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{r.File("S-0862", KindDeploy, TakenSuffix), r.File("S-0862", KindDeploy, AnswerSuffix), r.File("S-0863", KindDeploy, RequestSuffix), r.JobFile("S-0862")} {
		if err := os.WriteFile(f, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if r.Waits("S-0862") {
		t.Fatal("a taken request, an answer, a job's state, or another story's request waits for S-0862")
	}
	for _, suffix := range []string{RequestSuffix, HeldSuffix} {
		f := r.File("S-0862", KindTeardown, suffix)
		if err := os.WriteFile(f, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if !r.Waits("s-0862") {
			t.Errorf("%s does not wait", filepath.Base(f))
		}
		if err := os.Remove(f); err != nil {
			t.Fatal(err)
		}
	}
}

// ADR-0335 §4: a held answer, which Ask reads, says held with its reason and
// is not refused; an answer written without held, as an older flai writes
// it, reads not held, and one with held false writes no held.
func TestAskAnswersAHeldRequestWhichIsNotRefused(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	reason := "flai serve upgrades to flai 1.116.0 once the jobs it runs end"
	serve(t, root, func(r Request) Answer { return Answer{Kind: r.Kind, Story: r.Story, Held: true, Reason: reason} })
	a, err := Ask(context.Background(), root, Request{Story: "S-0862", Kind: KindDeploy, By: "agent-S-0862"}, patient)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Held || a.Refused() || a.Reason != reason || a.Job != "" || a.Started {
		t.Errorf("a held answer: %+v", a)
	}
	r := HostRequests(root)
	if err := r.WriteAnswer(Answer{Kind: KindChecks, Story: "S-0862", Reason: "refused"}); err != nil {
		t.Fatal(err)
	}
	path := r.File("S-0862", KindChecks, AnswerSuffix)
	if data, err := os.ReadFile(path); err != nil || strings.Contains(string(data), "held") {
		t.Errorf("an answer not held writes held:\n%s %v", data, err)
	}
	if a, ok, err := readAnswer(path, "S-0862's checks"); err != nil || !ok || a.Held || !a.Refused() {
		t.Errorf("an answer without held: %+v %v %v", a, ok, err)
	}
}

// ADR-0335 §4: Hold keeps a request, Held lists it by story and kind, and
// PutBack renames it back to the request, which Take reads whole; a request
// of the same story and kind that waits wins over a held one, which is
// removed.
func TestHoldAndPutBack(t *testing.T) {
	t.Parallel()
	r := AgentRequests(t.TempDir(), "S-0862")
	if held, err := r.Held(); err != nil || len(held) != 0 {
		t.Fatalf("no folder, nothing held: %v %v", held, err)
	}
	at := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	for _, kind := range []string{KindDeploy, KindChecks} {
		if err := r.Hold(Request{Story: "S-0862", Kind: kind, By: "agent-S-0862", At: at, Again: kind == KindDeploy}); err != nil {
			t.Fatal(err)
		}
	}
	if info, err := os.Stat(r.File("S-0862", KindDeploy, HeldSuffix)); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("a held request in an agent folder is not private: %v %v", info, err)
	}
	held, err := r.Held()
	if err != nil || len(held) != 2 || held[0] != (Request{Story: "S-0862", Kind: KindChecks}) || held[1] != (Request{Story: "S-0862", Kind: KindDeploy}) {
		t.Fatalf("held: %+v %v", held, err)
	}
	if pending, err := r.Pending(); err != nil || len(pending) != 0 {
		t.Errorf("a held request is pending: %+v %v", pending, err)
	}
	if back, err := r.PutBack("S-0862", KindDeploy); err != nil || !back {
		t.Fatalf("put back: %v %v", back, err)
	}
	if req, ok, err := r.Take("S-0862", KindDeploy); err != nil || !ok || !req.Again || req.By != "agent-S-0862" || !req.At.Equal(at) {
		t.Errorf("the request put back, taken: %+v %v %v", req, ok, err)
	}
	newer := Request{Story: "S-0862", Kind: KindChecks, By: "agent-S-0862", At: at.Add(time.Minute)}
	if err := r.WriteNew(newer); err != nil {
		t.Fatal(err)
	}
	if back, err := r.PutBack("S-0862", KindChecks); err != nil || back {
		t.Fatalf("a held request put back over a newer one: %v %v", back, err)
	}
	if req, ok, err := r.Take("S-0862", KindChecks); err != nil || !ok || !req.At.Equal(newer.At) {
		t.Errorf("the newer request does not win: %+v %v %v", req, ok, err)
	}
	if held, err := r.Held(); err != nil || len(held) != 0 {
		t.Errorf("held requests are left: %+v %v", held, err)
	}
}

// A job's state reads back as written, waiting, running, then ended; a story
// with none reads false, and one whose state is not JSON is an error saying
// what to do.
func TestReadAskedJobReadsWhatWriteAskedJobWrote(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if _, ok, err := ReadAskedJob(root, "S-0660"); ok || err != nil {
		t.Fatalf("no job yet: %v %v", ok, err)
	}
	queued := time.Date(2026, 11, 13, 7, 0, 0, 0, time.UTC)
	j := AskedJob{ID: JobID("S-0660", KindDeploy, queued), Kind: KindDeploy, Story: "S-0660", By: "agent-S-0660", QueuedAt: queued}
	if err := WriteAskedJob(root, j); err != nil {
		t.Fatal(err)
	}
	got, ok, err := ReadAskedJob(root, "S-0660")
	if err != nil || !ok || !got.Waiting() || got.Running() || got.Ended() || got.By != "agent-S-0660" || !got.QueuedAt.Equal(queued) {
		t.Fatalf("the job waiting: %+v %v %v", got, ok, err)
	}
	j.StartedAt = queued.Add(time.Minute)
	if err := WriteAskedJob(root, j); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := ReadAskedJob(root, "S-0660"); got.Waiting() || !got.Running() || got.Ended() {
		t.Errorf("the job running: %+v", got)
	}
	code := 3
	j.Namespace = "s-0660"
	j.EndedAt, j.Commit, j.Outcome, j.FailedStep, j.ExitCode, j.Log = queued.Add(2*time.Minute), commitA, OutcomeFailed, StepBuild, &code, LogPath(root, "s-0660", StepBuild)
	j.Steps = []Step{{Name: StepBuild, Outcome: OutcomeFailed, ExitCode: 3, Log: LogPath(root, "s-0660", StepBuild)}, {Name: StepLoad, Outcome: OutcomeSkipped}, {Name: StepDeploy, Outcome: OutcomeSkipped}}
	if err := WriteAskedJob(root, j); err != nil {
		t.Fatal(err)
	}
	got, _, err = ReadAskedJob(root, "S-0660")
	if err != nil || !got.Ended() || got.Running() || got.Outcome != OutcomeFailed || got.FailedStep != StepBuild || got.ExitCode == nil || *got.ExitCode != 3 || len(got.Steps) != 3 || got.Steps[0].Log != j.Log {
		t.Errorf("the job ended: %+v %v", got, err)
	}
	zero, two := 0, 2
	checked := AskedJob{ID: JobID("S-0662", KindChecks, queued), Kind: KindChecks, Story: "S-0662", By: "agent-S-0662", Namespace: "s-0662", QueuedAt: queued,
		EndedAt: queued.Add(time.Minute), Commit: commitA, Outcome: OutcomeFailed, FailedStep: "golden", ExitCode: &two, Log: "/l/S-0662.log",
		Checks: &ChecksResult{Outcome: OutcomeFailed, Commit: commitA, Log: "/l/S-0662.log", Checks: []Check{
			{Name: "unit", Outcome: OutcomePassed, ExitCode: &zero, Log: "/l/S-0662.log"}, {Name: "golden", Outcome: OutcomeFailed, ExitCode: &two, Log: "/l/S-0662.log"}}}}
	if err := WriteAskedJob(root, checked); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(JobFile(root, "S-0662"))
	if err != nil || !strings.Contains(string(data), `"exit_code": 0`) || !strings.Contains(string(data), `"namespace": "s-0662"`) {
		t.Errorf("a checks job's state does not keep a passing check's exit code 0 and the namespace:\n%s %v", data, err)
	}
	got, _, err = ReadAskedJob(root, "S-0662")
	if err != nil || got.Checks == nil || got.Checks.Outcome != OutcomeFailed || len(got.Checks.Checks) != 2 || got.Checks.Checks[1].Name != "golden" || *got.Checks.Checks[1].ExitCode != 2 || got.Checks.Checks[0].Log != "/l/S-0662.log" {
		t.Errorf("a checks job's state: %+v %v", got, err)
	}
	if err := os.WriteFile(JobFile(root, "S-0661"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := ReadAskedJob(root, "S-0661"); ok || err == nil || !strings.Contains(err.Error(), "delete it and ask for the job again") {
		t.Errorf("a job that does not read: %v %v", ok, err)
	}
}

// ADR-0292 §5: Await answers the job once it ends within the wait; one that
// outlasts it is answered as it stands, not ended; a wait of 0 answers at
// once; and a job another took the place of is an error naming it.
func TestAwaitWaitsForTheJobToEnd(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	queued := time.Now().UTC()
	j := AskedJob{ID: JobID("S-0660", KindDeploy, queued), Kind: KindDeploy, Story: "S-0660", By: "agent-S-0660", QueuedAt: queued, StartedAt: queued}
	if err := WriteAskedJob(root, j); err != nil {
		t.Fatal(err)
	}
	got, ended, err := Await(context.Background(), root, "S-0660", j.ID, 0, 0)
	if err != nil || ended || !got.Running() {
		t.Errorf("a wait of 0 answers the job running at once: %+v %v %v", got, ended, err)
	}
	got, ended, err = Await(context.Background(), root, "S-0660", j.ID, 30*time.Millisecond, 5*time.Millisecond)
	if err != nil || ended || !got.Running() {
		t.Errorf("a job that outlasts the wait: %+v %v %v", got, ended, err)
	}
	written := make(chan struct{})
	go func() {
		defer close(written)
		time.Sleep(20 * time.Millisecond)
		done := j
		done.EndedAt, done.Outcome, done.Commit = time.Now().UTC(), OutcomePassed, commitA
		if err := WriteAskedJob(root, done); err != nil {
			t.Errorf("end the job: %v", err)
		}
	}()
	got, ended, err = Await(context.Background(), root, "S-0660", j.ID, 5*time.Second, 5*time.Millisecond)
	// Await sees the job end once the rename lands, while the write may still
	// be syncing the folder: wait for it, so the test cannot end and remove the
	// folder under it (I-0508).
	<-written
	if err != nil || !ended || got.Outcome != OutcomePassed || got.Commit != commitA {
		t.Errorf("a job that ends within the wait: %+v %v %v", got, ended, err)
	}
	if _, _, err := Await(context.Background(), root, "S-0660", "S-0660-deploy-older", time.Second, 5*time.Millisecond); err == nil || !strings.Contains(err.Error(), "await "+j.ID) {
		t.Errorf("a job another took the place of: %v", err)
	}
	if _, _, err := Await(context.Background(), root, "S-0661", "S-0661-deploy-x", time.Second, 5*time.Millisecond); err == nil {
		t.Error("a story with no job is an error")
	}
}

func TestHasAskedJobNamesOnlyTheJobKeptForTheStory(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if HasAskedJob(root, "S-0660", "S-0660-deploy-x") {
		t.Error("a story with no job state has no asked job")
	}
	j := AskedJob{ID: "S-0660-deploy-x", Kind: KindDeploy, Story: "S-0660", By: "agent-S-0660", QueuedAt: time.Now().UTC()}
	if err := WriteAskedJob(root, j); err != nil {
		t.Fatal(err)
	}
	if !HasAskedJob(root, "S-0660", j.ID) {
		t.Error("the kept job is the asked job")
	}
	if HasAskedJob(root, "S-0660", "S-0660-deploy-review") {
		t.Error("a review job's id is not the kept asked job")
	}
}

// ADR-0327 §1: a story's container asks through its agent folder, where flai
// serve takes and answers the request, and nothing is written under the main
// checkout's .flai-cache/kluster, which the container does not mount (I-0405).
func TestAskThroughAStorysAgentFolder(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	r := AgentRequests(root, "S-0007")
	queued := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	got := serveIn(t, r, func(q Request) Answer {
		return Answer{Job: JobID(q.Story, q.Kind, queued), Kind: q.Kind, Story: q.Story, Started: true}
	})
	a, err := r.Ask(context.Background(), Request{Story: "S-0007", Kind: KindDeploy, By: "agent-S-0007"}, patient)
	if err != nil {
		t.Fatal(err)
	}
	if a.Job != "S-0007-deploy-20261128T090000Z" || !a.Started {
		t.Errorf("the answer: %+v", a)
	}
	if req := <-got; req.Story != "S-0007" || req.Kind != KindDeploy {
		t.Errorf("the request flai serve took: %+v", req)
	}
	if _, err := os.Stat(Dir(root)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the main checkout's .flai-cache/kluster is written: %v", err)
	}
}

// ADR-0327 §2: an agent folder's pending requests are its own, not the main
// checkout's.
func TestPendingInAnAgentFolderListsOnlyItsOwn(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	host, agent := HostRequests(root), AgentRequests(root, "S-0007")
	for _, w := range []struct {
		r     Requests
		story string
	}{{host, "S-0001"}, {agent, "S-0007"}} {
		if err := w.r.write(w.r.File(w.story, KindDeploy, RequestSuffix), []byte(`{"story":"`+w.story+`","kind":"deploy"}`)); err != nil {
			t.Fatal(err)
		}
	}
	pending, err := agent.Pending()
	if err != nil || len(pending) != 1 || pending[0].Story != "S-0007" {
		t.Errorf("the agent folder's pending requests: %+v %v", pending, err)
	}
	pending, err = host.Pending()
	if err != nil || len(pending) != 1 || pending[0].Story != "S-0001" {
		t.Errorf("the host folder's pending requests: %+v %v", pending, err)
	}
}

// ADR-0327 §1: the requests folder is in the story's agent cache folder,
// beside its copy and not in it, which a teardown that passes removes whole.
func TestAgentRequestsDirIsBesideTheCopy(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	dir, copyDir := AgentRequestsDir(root, "s-0007"), AgentCopyDir(root, "S-0007")
	if dir == copyDir || strings.HasPrefix(dir, copyDir+string(filepath.Separator)) {
		t.Errorf("%s is the copy %s or in it", dir, copyDir)
	}
	if filepath.Dir(dir) != filepath.Join(root, ".flai-cache", "agents", "S-0007") {
		t.Errorf("%s is not in S-0007's agent cache folder", dir)
	}
}

// ADR-0327 §1: an agent folder's files are 0600 in a folder of 0700, as the
// copy's are; the main checkout's keep 0644.
func TestAgentRequestsArePrivate(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	j := AskedJob{ID: "S-0007-deploy-x", Kind: KindDeploy, Story: "S-0007", By: "agent-S-0007", QueuedAt: time.Now().UTC()}
	agent := AgentRequests(root, "S-0007")
	if err := agent.WriteAskedJob(j); err != nil {
		t.Fatal(err)
	}
	if err := agent.WriteAnswer(Answer{Kind: KindDeploy, Story: "S-0007", Reason: "off"}); err != nil {
		t.Fatal(err)
	}
	if err := WriteAskedJob(root, j); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]os.FileMode{
		agent.Dir: 0o700, agent.JobFile("S-0007"): 0o600, agent.File("S-0007", KindDeploy, AnswerSuffix): 0o600,
		JobFile(root, "S-0007"): 0o644,
	} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: want mode %o, got %v %v", path, want, info, err)
		}
	}
}

// ADR-0327 §1: a command asks through the main checkout's folder where its
// .flai-cache/kluster is there, as on the host, else through the story's.
func TestRequestsForChoosesTheFolderThere(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if r, agent := RequestsFor(root, "s-0007"); !agent || r != AgentRequests(root, "S-0007") {
		t.Errorf("with no .flai-cache/kluster, the story's folder: %+v %v", r, agent)
	}
	if err := os.MkdirAll(Dir(root), 0o755); err != nil {
		t.Fatal(err)
	}
	if r, agent := RequestsFor(root, "S-0007"); agent || r != HostRequests(root) {
		t.Errorf("with .flai-cache/kluster, the main checkout's folder: %+v %v", r, agent)
	}
}

// ADR-0327 §2: flai serve takes from every story's requests folder, and
// passes over a role's folder, a story's with none, and anything else.
func TestAgentRequestFoldersListsTheStories(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if got, err := AgentRequestFolders(root); err != nil || len(got) != 0 {
		t.Fatalf("no .flai-cache/agents, none: %+v %v", got, err)
	}
	agents := filepath.Join(root, ".flai-cache", "agents")
	for _, dir := range []string{"S-0002/kluster-requests", "s-0001/kluster-requests", "orchestrator/kluster-requests", "S-0003/kluster", "T-0004/kluster-requests"} {
		if err := os.MkdirAll(filepath.Join(agents, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(agents, "S-0005"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := AgentRequestFolders(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []AgentRequestFolder{
		{Story: "S-0001", Requests: Requests{Dir: filepath.Join(agents, "s-0001", "kluster-requests"), Private: true}},
		{Story: "S-0002", Requests: Requests{Dir: filepath.Join(agents, "S-0002", "kluster-requests"), Private: true}},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("the stories' requests folders:\n got %+v\nwant %+v", got, want)
	}
}
