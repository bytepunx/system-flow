//go:build !windows

package serve

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// agentLooks has agent, whose own story is own, "" for a planner, look at its
// inbox at at, as the MCP tool inbox and flai task done do.
func (lab *agentLab) agentLooks(agent, own string, at time.Time) {
	lab.t.Helper()
	items, err := lab.repo.List(true)
	if err != nil {
		lab.t.Fatal(err)
	}
	if _, _, err := inbox.CatchUp(lab.repo, inbox.Reader{Agent: agent, Own: own}, own, false, at, items); err != nil {
		lab.t.Fatal(err)
	}
}

// putCursor writes data as agent's cursor.
func (lab *agentLab) putCursor(agent, data string) {
	lab.t.Helper()
	dir := filepath.Join(lab.repo.CacheDir(), "mcp")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, agent+".json"), []byte(data), 0o600); err != nil {
		lab.t.Fatal(err)
	}
}

// ADR-0412 §1, §2, §3: what counts as read, case by case, for a run from
// 10:00 to 11:00 and a cursor as given.
func TestARunHasReadAReplyByItsStartItsEndAndItsLastLook(t *testing.T) {
	const start, end, reply = "2026-12-29T10:00:00Z", "2026-12-29T11:00:00Z", "2026-12-29T10:30:00Z"
	const reported = `{"seen":"` + reply + `","keys":{"TH-0001|thread|you|` + reply + `":true}}`
	seen := func(at string) string { return `{"seen":"` + at + `"}` }
	for _, c := range []struct {
		name                       string
		started, ended, at, cursor string
		want                       bool
	}{
		{"before the start, no look", start, end, "2026-12-29T09:00:00Z", "", true},
		{"before the start, a look before it", start, end, "2026-12-29T09:00:00Z", seen("2026-12-29T08:00:00Z"), true},
		{"in the start's second, no look", start, end, start, "", true},
		{"after the end, a later run's look past it", start, end, "2026-12-29T11:30:00Z", seen("2026-12-29T12:00:00Z"), false},
		{"after the end, a look in the end's second", start, end, "2026-12-29T11:00:01Z", seen(end), false},
		{"during, a look after it", start, end, reply, seen("2026-12-29T10:30:01Z"), true},
		{"during, a look in the end's second", start, end, reply, seen(end), true},
		{"during, reported in its second", start, end, reply, reported, true},
		{"during, a look in its second that did not report it", start, end, reply, seen(reply), false},
		{"during, a look in its second that reported another", start, end, reply, strings.Replace(reported, "TH-0001", "TH-0002", 1), false},
		{"during, a look before it", start, end, reply, seen("2026-12-29T10:29:59Z"), false},
		{"during, the last look a later run's", start, end, reply, seen("2026-12-29T11:00:01Z"), false},
		{"during, no cursor", start, end, reply, "", false},
		{"during, a cursor that is not JSON", start, end, reply, `{"seen":`, false},
		{"during, a cursor with an empty seen", start, end, reply, seen(""), false},
		{"during, a cursor whose seen is no time", start, end, reply, seen("yesterday"), false},
		{"in the end's second, reported", start, reply, reply, reported, true},
		{"in the end's second, not reported", start, reply, reply, seen("2026-12-29T10:29:59Z"), false},
		{"no readable end, a look after it", start, "soon", reply, seen("2026-12-29T10:45:00Z"), false},
		{"no readable end, before the start", start, "soon", "2026-12-29T09:00:00Z", "", true},
		{"no readable start, a look after it", "soon", end, reply, seen("2026-12-29T10:45:00Z"), true},
		{"no readable start, no look", "soon", end, reply, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			if c.cursor != "" {
				lab.putCursor("builder-S-0001", c.cursor)
			}
			at, err := time.Parse(time.RFC3339, c.at)
			if err != nil {
				t.Fatal(err)
			}
			if got := replyRead(lab.repo, &AgentRun{Agent: "builder-S-0001", Started: c.started, Ended: c.ended}, "TH-0001", at); got != c.want {
				t.Errorf("read = %v, want %v", got, c.want)
			}
		})
	}
}

// duringRun is a lab with a story in progress whose agent's run ran from two
// hours ago to an hour ago and ended as outcome, and the time in the middle
// of it, to the second, that its replies are written at.
func duringRun(t *testing.T, outcome string) (lab *agentLab, id string, mid time.Time) {
	t.Helper()
	lab = newAgentLab(t)
	lab.claudeStub()
	lab.cfg.AutoRestarts = 0
	lab.hold()
	id = lab.replyStartEnded("Replied to while its agent runs", AgentRun{Outcome: outcome}, "earlier")
	now := time.Now().UTC().Truncate(time.Second)
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		r := *s.Stories[id]
		r.Started, r.Ended = now.Add(-2*time.Hour).Format(time.RFC3339), now.Add(-time.Hour).Format(time.RFC3339)
		s.put(&r)
	})
	return lab, id, now.Add(-90 * time.Minute)
}

// S-1081 criteria 2 and 5: a reply on a thread on a story in progress,
// written while its agent ran and not read before that run ended, starts the
// agent once, in that run's session, told the thread and who replied,
// spending no automatic restart, whether the run worked or failed, and the
// next look starts nothing more. The agent never looked, or its last look was
// before the reply or in its second without reporting it, or its cursor is
// damaged or a later look's.
func TestAReplyItsAgentsRunEndedWithoutReadingStartsItOnce(t *testing.T) {
	ctx := context.Background()
	never := func(*agentLab, string, time.Time) {}
	for _, c := range []struct {
		name, outcome string
		before, after func(lab *agentLab, agent string, reply time.Time)
	}{
		{"no look", OutcomeWorked, never, never},
		{"no look, a failed run", OutcomeFailed, never, never},
		{"a look before the reply", OutcomeWorked, func(lab *agentLab, agent string, reply time.Time) {
			lab.agentLooks(agent, strings.TrimPrefix(agent, "builder-"), reply.Add(-time.Minute))
		}, never},
		{"a look in its second, before it was written", OutcomeWorked, func(lab *agentLab, agent string, reply time.Time) {
			lab.agentLooks(agent, strings.TrimPrefix(agent, "builder-"), reply)
		}, never},
		{"a damaged cursor", OutcomeWorked, never, func(lab *agentLab, agent string, _ time.Time) { lab.putCursor(agent, `{"seen":`) }},
		{"a look after the run ended", OutcomeWorked, never, func(lab *agentLab, agent string, reply time.Time) {
			lab.agentLooks(agent, strings.TrimPrefix(agent, "builder-"), reply.Add(time.Hour))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab, id, reply := duringRun(t, c.outcome)
			c.before(lab, "builder-"+id, reply)
			th := lab.replyStartOpens(id, "alex", reply)
			c.after(lab, "builder-"+id, reply)
			lab.l.look(ctx, false)
			waitFor(t, "it runs for the reply", func() bool { r := lab.run(id); return r.live() && r.SentBack == th.ID })
			if r := lab.run(id); r.Session != "earlier" || r.AutoRestarts != 0 {
				t.Errorf("want its last session, spending no restart: %+v", r)
			}
			if got := lab.replyStartGiven(id, th.ID); !strings.Contains(got, "alex replied on thread "+th.ID+" on "+id+", and your last run ended without having read the reply.") || !strings.Contains(got, "--resume earlier") {
				t.Errorf("the agent was given\n%s", got)
			}
			lab.release(id)
			waitFor(t, "it ends", func() bool { return !lab.run(id).live() })
			started := lab.run(id).Started
			lab.l.look(ctx, false)
			if r := lab.run(id); r.live() || r.Started != started {
				t.Errorf("the next look started it again for the same reply: %+v", r)
			}
			if n := lab.logged("agent started for a reply"); n != 1 {
				t.Errorf("started %d times for the reply, want once:\n%s", n, lab.logText())
			}
		})
	}
}

// S-1081 criteria 3 and 5: a reply its agent's run read before it ended, by a
// later look or by one in the reply's second that reported it, starts
// nothing; nor does one the run had not read once the operator stopped it,
// the story is blocked by hand or in review, or the thread is resolved.
func TestAReplyWrittenDuringItsAgentsRunStartsNothing(t *testing.T) {
	for _, c := range []struct {
		name string
		set  func(lab *agentLab, id string, th *threads.Thread, reply time.Time)
	}{
		{"read by a later look", func(lab *agentLab, id string, _ *threads.Thread, reply time.Time) {
			lab.agentLooks("builder-"+id, id, reply.Add(time.Minute))
		}},
		{"read by a look in its second", func(lab *agentLab, id string, _ *threads.Thread, reply time.Time) {
			lab.agentLooks("builder-"+id, id, reply)
		}},
		{"unread, its run stopped", func(lab *agentLab, id string, _ *threads.Thread, _ time.Time) {
			lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
				r := *s.Stories[id]
				r.Outcome, r.Stopped = OutcomeStopped, "alex"
				s.put(&r)
			})
		}},
		{"unread, its story blocked by hand", func(lab *agentLab, id string, _ *threads.Thread, _ time.Time) {
			it := lab.storyNow(id)
			if err := workitem.BlockItem(it, "the CI runner", time.Now()); err != nil {
				lab.t.Fatal(err)
			}
			if err := lab.repo.Save(it); err != nil {
				lab.t.Fatal(err)
			}
		}},
		{"unread, its thread resolved", func(lab *agentLab, _ string, th *threads.Thread, reply time.Time) {
			if _, err := threads.Resolve(lab.repo, th.ID, "alex", "settled", reply.Add(time.Minute)); err != nil {
				lab.t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab, id, reply := duringRun(t, OutcomeWorked)
			c.set(lab, id, lab.replyStartOpens(id, "alex", reply), reply)
			lab.l.look(context.Background(), false)
			if r := lab.run(id); r.live() || r.SentBack != "" {
				t.Errorf("started: %+v", r)
			}
			if got := replyStarts(lab.repo, lab.state()); len(got) != 0 {
				t.Errorf("%d replies wait for the agent, want none", len(got))
			}
		})
	}
	t.Run("unread, its story in review", func(t *testing.T) {
		lab, id, reply := duringRun(t, OutcomeWorked)
		lab.move(id, workitem.Review)
		lab.openFinding(id, reply)
		if got := replyStarts(lab.repo, lab.state()); len(got) != 0 {
			t.Errorf("%d replies wait for the agent of a story in review, want none", len(got))
		}
	})
}

// planReplyRan records item's newest planner run as one from started to
// ended with outcome, moving the one before it to the past runs.
func (lab *replanLab) planReplyRan(item string, started, ended time.Time, outcome string) {
	lab.t.Helper()
	lab.l.dir.updateAgent(lab.root, func(s *AgentState) {
		old := s.Plans[item]
		s.PastPlans = append(s.PastPlans, old)
		s.Plans[item] = &AgentRun{Item: item, Agent: old.Agent, Session: old.Session, Started: started.UTC().Format(time.RFC3339), Ended: ended.UTC().Format(time.RFC3339), Outcome: outcome}
	})
}

// S-1081 criteria 1, 3, and 5: a reply on a planner's thread, written while
// the planner ran, starts it once with the thread as its trigger when the run
// ended without reading it, whatever is wrong with its cursor, and starts
// nothing when the run read it or the thread is resolved.
func TestAReplyWrittenDuringAPlannersRunStartsItWhenUnread(t *testing.T) {
	for _, c := range []struct {
		name          string
		before, after func(lab *replanLab, agent, thread string, reply time.Time)
		starts        bool
	}{
		{name: "no look", starts: true},
		{name: "a look in its second, before it was written", starts: true, before: func(lab *replanLab, agent, _ string, reply time.Time) { lab.agentLooks(agent, "", reply) }},
		{name: "a damaged cursor", starts: true, after: func(lab *replanLab, agent, _ string, _ time.Time) { lab.putCursor(agent, "not JSON") }},
		{name: "read by a later look", after: func(lab *replanLab, agent, _ string, reply time.Time) {
			lab.agentLooks(agent, "", reply.Add(time.Second))
		}},
		{name: "read by a look in its second", after: func(lab *replanLab, agent, _ string, reply time.Time) { lab.agentLooks(agent, "", reply) }},
		{name: "its thread resolved before the run ended", after: func(lab *replanLab, _, thread string, reply time.Time) {
			if _, err := threads.Resolve(lab.repo, thread, "alex", "settled elsewhere", reply.Add(time.Second)); err != nil {
				lab.t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab, base := planReplyLab(t, "")
			base = base.Truncate(time.Second)
			epic := lab.epic.ID
			th := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-3*time.Hour))
			lab.planReplyRan(epic, base.Add(-2*time.Hour), base, OutcomeWorked)
			reply := base.Add(-time.Hour)
			if c.before != nil {
				c.before(lab, "planner-"+epic, th, reply)
			}
			lab.planReplyBy(th, "alex", reply)
			if c.after != nil {
				c.after(lab, "planner-"+epic, th, reply)
			}
			lab.planReplyLook(base.Add(time.Minute))
			if !c.starts {
				if got := lab.planReplySession(epic); got != "asked-"+epic || len(lab.r.queue) != 0 {
					t.Fatalf("started: session %q, queue %v", got, lab.queued())
				}
				return
			}
			waitFor(t, "the planner started", func() bool { return lab.planReplySession(epic) != "asked-"+epic })
			if run := lab.planRun(epic); run.Trigger != "reply "+th {
				t.Errorf("run = %+v, want the trigger reply %s", run, th)
			}
			session := lab.planReplySession(epic)
			lab.release(epic)
			lab.planEnds(epic)
			lab.planReplyLook(base.Add(2 * time.Hour))
			if got := lab.planReplySession(epic); got != session || len(lab.r.queue) != 0 {
				t.Errorf("the reply started a second run: session %q, queue %v", got, lab.queued())
			}
		})
	}
}

// S-1081 criterion 5, ADR-0412 §5: a planner run started for a reply that
// looked at its inbox and failed is no record of having read it: it holds the
// reply back for planRetry after its end, and then the planner is started for
// it again.
func TestAFailedPlannerRunThatLookedHoldsTheReplyAndThenGivesItUp(t *testing.T) {
	lab, base := planReplyLab(t, "")
	base = base.Truncate(time.Second)
	epic := lab.epic.ID
	th := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-3*time.Hour))
	lab.planReplyBy(th, "alex", base.Add(-2*time.Hour))
	lab.planReplyRan(epic, base.Add(-time.Hour), base, OutcomeFailed)
	lab.agentLooks("planner-"+epic, "", base.Add(-30*time.Minute))
	lab.planReplyLook(base.Add(planRetry - time.Second))
	if got := lab.planReplySession(epic); got != "asked-"+epic || len(lab.r.queue) != 0 {
		t.Fatalf("started within planRetry of a failed run: session %q, queue %v", got, lab.queued())
	}
	lab.planReplyLook(base.Add(planRetry))
	waitFor(t, "the planner started", func() bool { return lab.planReplySession(epic) != "asked-"+epic })
	if run := lab.planRun(epic); run.Trigger != "reply "+th {
		t.Errorf("run = %+v, want the trigger reply %s", run, th)
	}
	lab.release(epic)
	lab.planEnds(epic)
}

// S-1081 criterion 5, ADR-0407 §4: with the plan host action off, a reply
// written during the planner's run and not read starts nothing, and is logged
// once over two looks.
func TestAnUnreadReplyWithThePlanActionOffIsLoggedOnce(t *testing.T) {
	lab, base := planReplyLab(t, "")
	lab.cfg.Plan = false
	epic := lab.epic.ID
	th := lab.planReplyAsked(epic, "Cost of delay of "+epic, base.Add(-3*time.Hour))
	lab.planReplyRan(epic, base.Add(-2*time.Hour), base, OutcomeWorked)
	lab.planReplyBy(th, "alex", base.Add(-time.Hour))
	lab.planReplyLook(base.Add(time.Minute))
	lab.planReplyLook(base.Add(2 * time.Minute))
	if got := lab.planReplySession(epic); got != "asked-"+epic {
		t.Errorf("started with the plan action off: %+v", lab.planRun(epic))
	}
	if n := lab.logged("planner not started for a reply"); n != 1 || !strings.Contains(lab.logText(), "thread="+th) {
		t.Errorf("logged %d times, want once naming the thread:\n%s", n, lab.logText())
	}
}
