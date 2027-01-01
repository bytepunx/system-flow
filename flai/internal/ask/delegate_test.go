package ask

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/threads"
)

// The reasons begin with the other word than the decision gives, so that a
// reader that went by the words would answer the wrong way.
var delegateReasons = map[string]string{
	threads.PermissionAllow: "refuse was recommended, but the tools are unchanged.",
	threads.PermissionDeny:  "allow was recommended, but it widens the tools.",
}

// decide allows or denies the write thread id asks about, as the delegate.
func (f *fixture) decide(t *testing.T, id, permission string, at time.Duration) {
	t.Helper()
	if _, err := threads.Decide(f.repo, id, threads.DecideOptions{Permission: permission, Verdict: "The write, decided.", Reason: delegateReasons[permission]}, t0.Add(at)); err != nil {
		t.Fatal(err)
	}
}

// unanswered makes the request, which nobody has answered, is refused, and
// answers the thread it is asked on.
func (f *fixture) unanswered(t *testing.T) *threads.Thread {
	t.Helper()
	ok, why := f.asker.Hold(context.Background(), f.req, 0)
	if ok {
		t.Fatal("a request nobody has answered is let through")
	}
	all, err := threads.List(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, th := range all {
		if strings.HasPrefix(why, "No answer on "+th.ID+" yet, so "+f.req.Path+" was not written: ") && th.Open() {
			return th
		}
	}
	t.Fatalf("the refusal names no open thread: %s", why)
	return nil
}

// decidedOn fails unless d is what the delegate's permission gives the agent
// and the thread is resolved with the delegate named and the operator not.
func (f *fixture) decidedOn(t *testing.T, id, permission string, d decision) {
	t.Helper()
	want, note := decision{allowed: true}, "Resolved: allowed by the delegate: claude may Write .claude/settings.json"
	if permission == threads.PermissionDeny {
		want, note = decision{reason: "the delegate refused: " + delegateReasons[permission]}, "Resolved: refused by the delegate: .claude/settings.json was not written"
	}
	if d != want {
		t.Errorf("the agent is told %+v, want %+v", d, want)
	}
	back, err := threads.Get(f.repo, id)
	if err != nil {
		t.Fatal(err)
	}
	es := back.Entries()
	if last := es[len(es)-1]; back.Open() || last.Author != "claude" || last.Text != note {
		t.Errorf("the thread is %s, its last entry %+v, want %q", back.Status, last, note)
	}
}

// S-1137 criterion 2, ADR-0433 §5: the delegate's allow lets the write through
// and its deny refuses it with its reason, in the call that holds the write
// and in a later one when the first ran out. The operator, alex, is named in
// neither the refusal nor the resolve.
func TestTheDelegatesDecisionAnswersTheWrite(t *testing.T) {
	for permission := range delegateReasons {
		t.Run("held "+permission, func(t *testing.T) {
			f := setup(t, "alex", "")
			got := f.hold(context.Background())
			th := f.waitForThread(t)
			held(t, got)
			f.clock.set(t0.Add(3 * time.Minute))
			f.decide(t, th.ID, permission, 2*time.Minute)
			f.decidedOn(t, th.ID, permission, decided(t, got))
		})
		t.Run("made again "+permission, func(t *testing.T) {
			f := setup(t, "alex", "")
			th := f.unanswered(t)
			f.decide(t, th.ID, permission, 2*time.Minute)
			f.clock.set(t0.Add(3 * time.Minute))
			ok, why := f.asker.Hold(context.Background(), f.req, 0)
			f.decidedOn(t, th.ID, permission, decision{ok, why})
		})
	}
}

// Only a decision flai wrote that allows or denies counts: not an entry by an
// author named delegate, in a decision's own words, and not a decision that
// says neither. The hold ends with no answer, and the owner still answers.
func TestADelegateEntryThatDecidesNoWriteIsPassedOver(t *testing.T) {
	for name, write := range map[string]func(t *testing.T, f *fixture, id string){
		"unmarked": func(t *testing.T, f *fixture, id string) {
			f.reply(t, id, threads.Delegate, "allow\n\nPermission: allow", 2*time.Minute)
		},
		"neither": func(t *testing.T, f *fixture, id string) {
			f.decide(t, id, threads.PermissionAllow, 2*time.Minute)
			th, err := threads.Get(f.repo, id)
			if err != nil {
				t.Fatal(err)
			}
			th.Body = strings.Replace(th.Body, "Permission: allow\n\n", "", 1)
			if err := th.Save(); err != nil {
				t.Fatal(err)
			}
			es := th.Entries()
			if d := es[len(es)-1].Decision; d == nil || d.Permission != "" {
				t.Fatalf("the entry is no decision without a permission: %+v", d)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := setup(t, "alex", "")
			th := f.unanswered(t)
			write(t, f, th.ID)
			if ok, why := f.asker.Hold(context.Background(), f.req, 50*time.Millisecond); ok || !strings.HasPrefix(why, "No answer on "+th.ID+" yet") || strings.Contains(why, "refused:") {
				t.Errorf("the write is not refused as unanswered: %v %q", ok, why)
			}
			f.clock.set(t0.Add(4 * time.Minute))
			f.reply(t, th.ID, "alex", "allow", 3*time.Minute)
			if ok, why := f.asker.Hold(context.Background(), f.req, 0); !ok {
				t.Errorf("the owner's allow after it is not taken: %q", why)
			}
			f.settled(t, th.ID, "allowed by alex")
		})
	}
}

// An allow is for one path and one change: it lets through no other path's
// write, no second edit of the same path, and not the same write once more
// after it was let through.
func TestTheDelegatesAllowIsForOneWrite(t *testing.T) {
	f := setup(t, "alex", "")
	asked := f.req
	first := f.unanswered(t)
	f.req.Path = ".claude/agents/verifier.md"
	other := f.unanswered(t)
	f.decide(t, first.ID, threads.PermissionAllow, 2*time.Minute)
	f.clock.set(t0.Add(3 * time.Minute))
	if again := f.unanswered(t); again.ID != other.ID {
		t.Errorf("the other path's write is asked on %s, want %s still", again.ID, other.ID)
	}
	f.req = asked
	f.req.Change = "```text\n{\"hooks\": {}}\n```\n"
	if changed := f.unanswered(t); changed.ID == first.ID || changed.ID == other.ID {
		t.Errorf("a second edit of the path is asked on %s, want a thread of its own", changed.ID)
	}
	f.req = asked
	ok, why := f.asker.Hold(context.Background(), f.req, 0)
	f.decidedOn(t, first.ID, threads.PermissionAllow, decision{ok, why})
	if again := f.unanswered(t); again.ID == first.ID {
		t.Errorf("the same write once more is asked on %s, which is resolved", again.ID)
	}
}

// A thread that cannot be read for a moment ends no hold: the decision is taken
// once it reads again.
func TestAHoldOutlastsAThreadThatCannotBeRead(t *testing.T) {
	f := setup(t, "alex", "")
	got := f.hold(context.Background())
	th := f.waitForThread(t)
	aside := filepath.Join(t.TempDir(), "aside.md")
	if err := os.Rename(th.Path, aside); err != nil {
		t.Fatal(err)
	}
	held(t, got)
	if err := os.Rename(aside, th.Path); err != nil {
		t.Fatal(err)
	}
	f.clock.set(t0.Add(3 * time.Minute))
	f.decide(t, th.ID, threads.PermissionDeny, 2*time.Minute)
	f.decidedOn(t, th.ID, threads.PermissionDeny, decided(t, got))
}

// The first answer wins, the owner's or the delegate's, as between two owners.
func TestTheFirstAnswerWinsBetweenTheOwnerAndTheDelegate(t *testing.T) {
	t.Run("the delegate first", func(t *testing.T) {
		f := setup(t, "alex", "")
		th := f.unanswered(t)
		f.decide(t, th.ID, threads.PermissionDeny, 2*time.Minute)
		f.reply(t, th.ID, "alex", "allow", 3*time.Minute)
		f.clock.set(t0.Add(4 * time.Minute))
		ok, why := f.asker.Hold(context.Background(), f.req, 0)
		f.decidedOn(t, th.ID, threads.PermissionDeny, decision{ok, why})
	})
	t.Run("the owner first", func(t *testing.T) {
		f := setup(t, "alex", "")
		th := f.unanswered(t)
		f.reply(t, th.ID, "alex", "no, wrong file", 2*time.Minute)
		// flai refuses a decision after the owner's answer, so the one that
		// came at the same time is put on the thread behind it
		decidedToo := setup(t, "alex", "")
		also := decidedToo.unanswered(t)
		decidedToo.decide(t, also.ID, threads.PermissionAllow, 3*time.Minute)
		from, err := threads.Get(decidedToo.repo, also.ID)
		if err != nil {
			t.Fatal(err)
		}
		_, entry, found := strings.Cut(from.Body, "### "+t0.Add(3*time.Minute).Format(time.RFC3339)+" delegate (decision)\n")
		if !found {
			t.Fatalf("no decision in\n%s", from.Body)
		}
		to, err := threads.Get(f.repo, th.ID)
		if err != nil {
			t.Fatal(err)
		}
		to.Body = strings.TrimRight(to.Body, "\n") + "\n\n### " + t0.Add(3*time.Minute).Format(time.RFC3339) + " delegate (decision)\n" + entry
		if err := to.Save(); err != nil {
			t.Fatal(err)
		}
		if es := to.Entries(); es[len(es)-1].Decision == nil {
			t.Fatalf("the last entry is no decision: %+v", es[len(es)-1])
		}
		f.clock.set(t0.Add(4 * time.Minute))
		if ok, why := f.asker.Hold(context.Background(), f.req, 0); ok || why != "the operator refused: no, wrong file" {
			t.Errorf("the owner's answer, given first, does not stand: %v %q", ok, why)
		}
		f.settled(t, th.ID, "refused by alex")
	})
}

// S-1137 criterion 5: with the class off flai refuses the decision, so the
// write waits for an owner, whose allow lets it through. An allow given before
// the class was turned off still lets its one write through.
func TestWithTheClassOffTheWriteWaitsForAnOwner(t *testing.T) {
	f := setup(t, "alex", "")
	first := f.unanswered(t)
	f.decide(t, first.ID, threads.PermissionAllow, 2*time.Minute)
	path := filepath.Join(f.repo.Root, "system-flow.yaml")
	was, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(was, "roles:\n  delegate:\n    permissions:\n      protected_paths: false\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	f.clock.set(t0.Add(3 * time.Minute))
	ok, why := f.asker.Hold(context.Background(), f.req, 0)
	f.decidedOn(t, first.ID, threads.PermissionAllow, decision{ok, why})

	next := f.unanswered(t)
	if _, err := threads.Decide(f.repo, next.ID, threads.DecideOptions{Permission: threads.PermissionAllow, Verdict: "v", Reason: "r"}, t0.Add(4*time.Minute)); err == nil || !strings.Contains(err.Error(), "roles.delegate.permissions.protected_paths is not on") {
		t.Fatalf("the delegate decides a class that is off: %v", err)
	}
	if again := f.unanswered(t); again.ID != next.ID {
		t.Errorf("the undecided write is asked on %s, want %s still", again.ID, next.ID)
	}
	f.reply(t, next.ID, "alex", "allow", 5*time.Minute)
	f.clock.set(t0.Add(6 * time.Minute))
	if ok, why := f.asker.Hold(context.Background(), f.req, 0); !ok {
		t.Errorf("the owner's allow is not taken: %q", why)
	}
	f.settled(t, next.ID, "allowed by alex")
}
