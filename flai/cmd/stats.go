package cmd

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bytepunx/system-flow/flai/internal/metrics"
	"github.com/bytepunx/system-flow/flai/internal/statsread"
	"github.com/bytepunx/system-flow/flai/internal/usage"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

func newStatsCmd(a *app) *cobra.Command {
	var since, typ, by, bucket string
	c := &cobra.Command{
		Use:   "stats",
		Short: "Print flow metrics: throughput, cycle time, WIP, flow efficiency, time in state, tokens and cost",
		Long: `The reference implementation of design/system/metrics.md. Aggregates cover
items completed in the window (default 30d); WIP and aging are as of now.
Items that carry usage add what agents spent on those done in the window:
tokens, cost, and agent time, what that comes to per item, per minute of
agent work, and per dollar, and the same per model. --json includes per-item
values of every item of the type, throughput for each week of the window,
burn-up and cumulative flow for each day of it, aging items, and usage: items
done against time and cost, and under usage.spend what was
spent on epics, on stories, and on tasks over time, one point per --bucket
(hour, day, or week) from the first with spend to now, for dashboards and
scripts. A bucket of an hour needs a window of 31 days or less. It also
carries forecasts (forecast, delivery, and estimate error), cost_of_delay
(outstanding per column, the items without a value, and incurred, by the
day and week, and the ready column's cost projected until each story is
pulled under the pull order, by cost of delay, and by WSJF), waiting (on
threads and in review, by the week, and the story agents' empty wakes,
ADR-0105), claims (in progress and held by the day
against the limit; under claims.weeks the time held by reason and the share of
stories with exact touches, by the week; and each story's touches against the
files its commits changed, ADR-0113), concurrency (the seconds and the share of the window with
each number of items in progress at once, from 0 through the larger of the
limit and the most seen, and the mean while any was) and ready_wait (the
queue time at p50 and p85, as summary.queue_time has it, ADR-0231), strategic_days (the strategic agents' cost and time beside delivery),
and coordination (by the week, the conversations between stories opened,
agreed, escalated, and closed with a story; the conflicts a trial merge found
against those a rebase met at sync or at acceptance, from
.flai-cache/conflicts.jsonl; and the stories started on a share with the hold
each saved, ADR-0138), queue (by the week, the stories the merge queue
landed and sent back with their mean and longest queue wait, the batches it
built with their mean and largest size, and its bisections, from
.flai-cache/merge-queue/events.jsonl, with each item's queue_wait_seconds,
ADR-0177; absent without that log), and digest (by the week, the threads
opened to the operator against the stories completed, per story, and those
of them that asked what a digest entry already answered, with the digest's
entries by status, ADR-0200; with no digest folder, no repeats and no
entries), and overrules (for each class of decision and in total, the
decisions the delegate made in the window, those of them the operator has
overruled, and the rate of the two, absent with no decisions, ADR-0438). A
decision counts by its own time, whenever it was overruled. One of two classes
counts in both, and once in the total. One nobody looked at counts as not
overruled, so a low rate does not prove the decisions right. The text leaves
the section out when the window holds no decision.
It carries closeouts too (by the week, the close-outs flai serve
ran as jobs by verdict, those answered from the record, and the p50 and p85
of their durations, from the serve journal on this host, ADR-0229), absent
without that journal, and with a warning when it cannot be read. It carries
rework (by the week, the stories landed, the revalidations of stories
waiting for their acceptance by who asked and how they ended, per story
landed, the send-backs out of waiting by cause, the agent's rework time and
the jobs' time, and the stories landed with three or more revalidations;
with each item's rework, from the transitions, the serve journal, the
conflict log, and the merge queue's event log, ADR-0396), whose values a
source that cannot be read feeds are absent, with a warning.
What strategic agents spent on items is reported apart from what agents did,
under usage.strategic and each item's usage.strategic, beside the project's
usage.cost_per_agent_hour and each item's expected_cost (ADR-0083). Each
strategic agent's totals, under strategic, split into what the items carry,
what the issues carry that no story does, and the project total (ADR-0095);
strategic_issues lists each issue that carries strategic usage. An issue's
usage counts until a story made from it carries it, then counts as the
story's (S-0227). turns counts the story agents' turns in each class
(ceremony, test_runs, empty_wakes, hand_edits, work) over the window, per
day of it, and per story, from the stories' usage.turns, which flai serve
measures from its agents' logs (S-0293).
Touches drift and the exact touches need git; without it flai stats warns and
leaves them out. A conflict log it cannot read is warned of too, and
coordination.logged is false and its weeks carry no conflicts; so is a merge
queue event log it cannot read, and queue is absent; and so is a digest it
cannot read, and digest is absent.`,
		Example: `  flai stats
  flai stats --since 90d --by nature
  flai stats --type task --json
  flai stats --since 7d --bucket hour --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, err := a.project()
			if err != nil {
				return err
			}
			window, err := metrics.ParseWindow(since)
			if err != nil {
				return err
			}
			if err := metrics.CheckBucket(bucket, window); err != nil {
				return err
			}
			items, opt, err := statsread.Read(a.runner, repo, a.logger())
			if err != nil {
				return err
			}
			opt.CloseOuts = statsread.CloseOuts(a.serveDir().Journal(), repo, a.logger())
			opt.Now, opt.Since, opt.Type, opt.By, opt.Bucket = a.now(), window, typ, by, bucket
			rep := metrics.Compute(items, opt)
			if a.jsonOut {
				return a.printJSON(rep)
			}
			printSummary(a, rep, repo.Manifest.Acceptance.PullRequest())
			return nil
		},
	}
	c.Flags().StringVar(&since, "since", metrics.DefaultWindow, "window for completed items: 7d, 90d, 12w, 720h")
	c.Flags().StringVar(&typ, "type", workitem.Story, "item type: epic, story, task")
	c.Flags().StringVar(&by, "by", "", "group by nature, type, or parent")
	c.Flags().StringVar(&bucket, "bucket", metrics.DefaultBucket, "what --json lays spend over time out in: hour, day, or week")
	return c
}

// printSummary prints the report; pullRequest is whether the project accepts
// stories through pull requests, which adds the checks and reviewers waits.
func printSummary(a *app, rep *metrics.Report, pullRequest bool) {
	fmt.Fprintf(a.out, "%s completed in the last %gd (since %s)\n", workitem.Folder(rep.Type), rep.WindowDays, rep.WindowStart[:10])
	printGroup(a, rep.Summary, rep.Timers, &rep.Concurrency)
	printUsage(a, rep.Type, rep.Usage)
	for _, g := range rep.Groups {
		fmt.Fprintf(a.out, "\n[%s]\n", g.Group)
		printGroup(a, g, rep.Timers, nil)
	}
	if len(rep.Aging) > 0 {
		fmt.Fprintln(a.out, "\naging WIP (age since started, vs cycle time p85):")
		for _, ag := range rep.Aging {
			flag := ""
			if ag.OverP85 {
				flag = "  OVER P85"
			}
			if ag.Blocked {
				flag += "  BLOCKED"
			}
			fmt.Fprintf(a.out, "  %-6s %-12s %-6s %s%s\n", ag.ID, ag.Status, ag.AgeHuman, ag.Title, flag)
		}
	}
	if len(rep.Throughput) > 0 {
		fmt.Fprintln(a.out, "\nthroughput by week:")
		for _, w := range rep.Throughput {
			fmt.Fprintf(a.out, "  %s (%s)  %d\n", w.Week, w.Start, w.Done)
		}
	}
	printStrategic(a, rep.Strategic)
	printStrategicIssues(a, rep.StrategicIssues)
	printStrategicDays(a, rep)
	printForecasts(a, rep.Forecasts)
	printCostOfDelay(a, rep)
	printWaiting(a, rep.Waiting, pullRequest)
	printQueueStats(a, rep.Queue)
	printTurns(a, rep.Turns)
	printClaims(a, rep)
	printCoordination(a, rep.Coordination)
	printDigest(a, rep.Digest)
	printOverrules(a, rep.Overrules)
	printCloseOuts(a, rep.CloseOuts)
	printRework(a, rep.Rework)
}

// printRework prints, for each week of the window, the stories landed, the
// revalidations by who asked, per story landed, the send-backs by cause, and
// the rework and job time, an en dash for a value that is absent; then, for
// each week that has any, the stories landed with three or more
// revalidations (S-1009, ADR-0396). Who asked and the causes are printed
// only where they count one. It prints nothing when the section is absent
// or no week counts a landing, a revalidation, or a send-back.
func printRework(a *app, r *metrics.Rework) {
	if r == nil || !slices.ContainsFunc(r.Weeks, reworkCounts) {
		return
	}
	fmt.Fprintln(a.out, "\nrework:")
	for _, w := range r.Weeks {
		fmt.Fprintf(a.out, "  %s  %s  landed %d · revalidations %s · %s per landed · sent back %s · rework %s · jobs %s\n",
			w.Week, w.Start, w.Landed, revalidationsText(w.Revalidations), perLandedText(w.RevalidationsPerLanded),
			reworkSentBackText(w.SentBack), minutes(w.ReworkSeconds), jobsText(w.JobSeconds))
	}
	for _, w := range r.Weeks {
		if w.Repeated == nil || len(*w.Repeated) == 0 {
			continue
		}
		stories := make([]string, 0, len(*w.Repeated))
		for _, s := range *w.Repeated {
			stories = append(stories, fmt.Sprintf("%s %d", s.ID, s.Revalidations))
		}
		fmt.Fprintf(a.out, "  %s  repeated  %s\n", w.Week, strings.Join(stories, " · "))
	}
}

// reworkCounts says whether a week counts a landing, a revalidation, or a
// send-back.
func reworkCounts(w metrics.ReworkWeek) bool {
	return w.Landed > 0 || (w.Revalidations != nil && w.Revalidations.Total > 0) || (w.SentBack != nil && w.SentBack.Total > 0)
}

// revalidationsText is the total and, in brackets, who asked, each that
// counts one; an en dash when absent.
func revalidationsText(r *metrics.Revalidations) string {
	if r == nil {
		return "–"
	}
	return countsText(r.Total, []string{"flai", "orchestrator", "operator", "agent"}, []int{r.By.Flai, r.By.Orchestrator, r.By.Operator, r.By.Agent})
}

// reworkSentBackText is the total and, in brackets, the causes, each that
// counts one; an en dash when absent.
func reworkSentBackText(s *metrics.SentBackCauses) string {
	if s == nil {
		return "–"
	}
	return countsText(s.Total, []string{metrics.CauseConflict, metrics.CauseSuite, metrics.CauseKluster, metrics.CauseQueue, metrics.CauseReview, metrics.CauseHand},
		[]int{s.Conflict, s.Suite, s.Kluster, s.Queue, s.Review, s.Hand})
}

// countsText is total, then the names whose count is above 0 with their
// counts in brackets, none when every one is 0.
func countsText(total int, names []string, counts []int) string {
	var parts []string
	for i, n := range counts {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", names[i], n))
		}
	}
	if len(parts) == 0 {
		return fmt.Sprint(total)
	}
	return fmt.Sprintf("%d (%s)", total, strings.Join(parts, ", "))
}

// perLandedText is the revalidations per story landed to two places, an en
// dash when absent.
func perLandedText(v *float64) string {
	if v == nil {
		return "–"
	}
	return fmt.Sprintf("%.2f", *v)
}

// jobsText is the job time to the minute, an en dash when absent.
func jobsText(s *int64) string {
	if s == nil {
		return "–"
	}
	return minutes(*s)
}

// minutes is a number of seconds as a Go duration cut to the minute,
// without its seconds: 2h32m, 45m, 0m.
func minutes(seconds int64) string {
	d := (time.Duration(seconds) * time.Second).Truncate(time.Minute)
	if h := int(d.Hours()); h > 0 {
		return fmt.Sprintf("%dh%dm", h, int(d.Minutes())-60*h)
	}
	return fmt.Sprintf("%dm", int(d.Minutes()))
}

// printCloseOuts prints, for each week of the window, the close-outs flai
// serve ran as jobs by verdict, those answered from the record, and the p50
// and p85 of the durations of those that ran, an en dash in a week none ran
// (S-0546). It prints nothing without a serve journal, or when no week
// counts a close-out.
func printCloseOuts(a *app, c *metrics.CloseOuts) {
	if c == nil || !slices.ContainsFunc(c.Weeks, func(w metrics.CloseOutWeek) bool { return w.Passed+w.Stopped+w.Failed+w.Recorded > 0 }) {
		return
	}
	seconds := func(s *float64) string {
		if s == nil {
			return "–"
		}
		return time.Duration(*s * float64(time.Second)).Round(time.Second).String()
	}
	fmt.Fprintln(a.out, "\nclose-outs:")
	for _, w := range c.Weeks {
		fmt.Fprintf(a.out, "  %s  %s  passed %d · stopped %d · failed %d · recorded %d · p50 %s · p85 %s\n",
			w.Week, w.Start, w.Passed, w.Stopped, w.Failed, w.Recorded, seconds(w.P50), seconds(w.P85))
	}
}

// printDigest prints, for each week of the window, the threads opened to
// the operator, the stories completed, the threads per story, the repeats,
// and the curator's runs, then the digest's entries by status and the
// curator's runs over its whole log (S-0434, ADR-0200, ADR-0204). A week
// with no completed story has no rate, and a week no curator run has reached
// no repeats, each printed as an en dash. It prints nothing when the digest
// cannot be read.
func printDigest(a *app, d *metrics.Digest) {
	if d == nil {
		return
	}
	fmt.Fprintln(a.out, "\ndigest:")
	for _, w := range d.Weeks {
		rate, again := "–", "–"
		if w.PerStory != nil {
			rate = fmt.Sprintf("%.2f", *w.PerStory)
		}
		if w.AskedAgain != nil {
			again = fmt.Sprint(*w.AskedAgain)
		}
		fmt.Fprintf(a.out, "  %s  %s  threads %d · stories %d · %s per story · asked again %s · curator runs %d\n",
			w.Week, w.Start, w.ThreadsToOperator, w.StoriesCompleted, rate, again, w.CuratorRuns)
	}
	e := d.Entries
	fmt.Fprintf(a.out, "  entries  active %d · compacted %d · absorbed %d\n", e.Active, e.Compacted, e.Absorbed)
	last := "never run"
	if d.Curator.LastRun != "" {
		last = "last " + d.Curator.LastRun
	}
	fmt.Fprintf(a.out, "  curator  runs %d · %s\n", d.Curator.Runs, last)
}

// printOverrules prints, for each class of decision and for the total, the
// delegate's decisions in the window, those the operator overruled, and the
// rate in whole percent, an en dash for a class with no decisions (S-1143,
// ADR-0438). It prints nothing when the window holds no decision, as in a
// project with no delegate.
func printOverrules(a *app, o metrics.Overrules) {
	if o.Total.Decisions == 0 {
		return
	}
	line := func(name string, c metrics.OverruleCounts) {
		rate := "–"
		if c.Rate != nil {
			// a half rounds up, as on the dashboard's chart
			rate = fmt.Sprintf("%.0f%%", math.Round(*c.Rate*100))
		}
		fmt.Fprintf(a.out, "  %-15s  decisions %d · overruled %d · %s\n", name, c.Decisions, c.Overruled, rate)
	}
	fmt.Fprintln(a.out, "\noverrules:")
	for _, c := range o.Classes {
		line(c.Class, c.OverruleCounts)
	}
	line("total", o.Total)
}

// printQueueStats prints, over the window, the stories the merge queue
// landed and sent back with their longest wait, and the batches it built
// with their size, its bisections, and its verification runs per story
// landed (S-0552), then each week with any, with its mean wait (S-0404). It
// prints nothing when the queue's event log is missing or cannot be read, or
// when it counts nothing in the window.
func printQueueStats(a *app, q *metrics.Queue) {
	if q == nil {
		return
	}
	var total metrics.QueueWeek
	var busy []metrics.QueueWeek
	var sizes float64
	for _, w := range q.Weeks {
		if w == (metrics.QueueWeek{Week: w.Week, Start: w.Start}) {
			continue
		}
		busy = append(busy, w)
		total.Landed += w.Landed
		total.SentBack += w.SentBack
		total.WaitMax = max(total.WaitMax, w.WaitMax)
		total.Batches += w.Batches
		sizes += w.BatchSizeMean * float64(w.Batches)
		total.BatchSizeMax = max(total.BatchSizeMax, w.BatchSizeMax)
		total.Bisections += w.Bisections
		total.Verifications += w.Verifications
		total.Dropped += w.Dropped
	}
	if len(busy) == 0 {
		return
	}
	if total.Batches > 0 {
		total.BatchSizeMean = sizes / float64(total.Batches)
	}
	if total.Landed > 0 {
		total.VerificationsPerLanded = float64(total.Verifications) / float64(total.Landed)
	}
	fmt.Fprintln(a.out, "\nmerge queue:")
	fmt.Fprintf(a.out, "  %-14s landed %d · sent back %d · longest wait %s\n", "stories", total.Landed, total.SentBack, metrics.Human(float64(total.WaitMax)))
	fmt.Fprintf(a.out, "  %-14s %s\n", "batches", queueBatchesText(total))
	fmt.Fprintln(a.out, "  by week:")
	for _, w := range busy {
		fmt.Fprintf(a.out, "    %s (%s)  stories landed %d · sent back %d · mean wait %s · longest %s; batches %s\n",
			w.Week, w.Start, w.Landed, w.SentBack, metrics.Human(w.WaitMean), metrics.Human(float64(w.WaitMax)), queueBatchesText(w))
	}
}

// queueBatchesText is how many batches the queue built, their mean and
// largest size, its bisections, and its verification runs, with them per
// story landed when any landed, and the batches it dropped when it dropped
// any (ADR-0282).
func queueBatchesText(w metrics.QueueWeek) string {
	text := fmt.Sprintf("built %d · mean size %.1f · largest %d · bisections %d · verifications %d", w.Batches, w.BatchSizeMean, w.BatchSizeMax, w.Bisections, w.Verifications)
	if w.Landed > 0 {
		text += fmt.Sprintf(" · %.1f per story landed", w.VerificationsPerLanded)
	}
	if w.Dropped > 0 {
		text += fmt.Sprintf(" · dropped %d", w.Dropped)
	}
	return text
}

// printCoordination prints, over the window, the conflicts found against
// those met at sync and at acceptance, how the conversations between stories
// went, and the stories started on a share with the hold they saved, then
// each week with any (S-0337). It prints nothing when there is nothing to
// count and the conflict log could be read.
func printCoordination(a *app, c metrics.Coordination) {
	var total metrics.CoordinationWeek
	if c.Logged {
		total.Conflicts = &metrics.ConflictCounts{}
	}
	var busy []metrics.CoordinationWeek
	for _, w := range c.Weeks {
		if coordinationCounted(w) {
			busy = append(busy, w)
		}
		addConversations(&total.Conversations, w.Conversations)
		if total.Conflicts != nil && w.Conflicts != nil {
			addConflicts(total.Conflicts, *w.Conflicts)
		}
		total.Shares.Started += w.Shares.Started
		total.Shares.HeldSeconds += w.Shares.HeldSeconds
	}
	if len(busy) == 0 && c.Logged {
		return
	}
	fmt.Fprintln(a.out, "\ncoordination:")
	if c.Logged {
		fmt.Fprintf(a.out, "  %-14s %s\n", "conflicts", conflictsText(*total.Conflicts))
	} else {
		fmt.Fprintf(a.out, "  %-14s the conflict log could not be read; none are counted\n", "conflicts")
	}
	fmt.Fprintf(a.out, "  %-14s %s\n", "conversations", conversationsText(total.Conversations))
	fmt.Fprintf(a.out, "  %-14s %s\n", "shares", sharesText(total.Shares))
	if len(busy) == 0 {
		return
	}
	fmt.Fprintln(a.out, "  by week:")
	for _, w := range busy {
		parts := []string{"conversations " + conversationsText(w.Conversations), "shares " + sharesText(w.Shares)}
		if w.Conflicts != nil {
			parts = append([]string{"conflicts " + conflictsText(*w.Conflicts)}, parts...)
		}
		fmt.Fprintf(a.out, "    %s (%s)  %s\n", w.Week, w.Start, strings.Join(parts, "; "))
	}
}

// coordinationCounted reports whether a week of coordination counts anything.
func coordinationCounted(w metrics.CoordinationWeek) bool {
	if w.Conversations != (metrics.ConversationCounts{}) || w.Shares != (metrics.ShareCounts{}) {
		return true
	}
	return w.Conflicts != nil && *w.Conflicts != (metrics.ConflictCounts{})
}

// addConversations adds the counts of b to a.
func addConversations(a *metrics.ConversationCounts, b metrics.ConversationCounts) {
	a.Opened += b.Opened
	a.Agreed += b.Agreed
	a.Escalated += b.Escalated
	a.ClosedWithStory += b.ClosedWithStory
}

// addConflicts adds the counts of b to a.
func addConflicts(a *metrics.ConflictCounts, b metrics.ConflictCounts) {
	a.Found += b.Found
	a.FoundPaths += b.FoundPaths
	a.MetSync += b.MetSync
	a.MetSyncPaths += b.MetSyncPaths
	a.MetAccept += b.MetAccept
	a.MetAcceptPaths += b.MetAcceptPaths
}

// conflictsText is the conflicts found by a trial merge against those met at
// sync and at acceptance, each with its paths.
func conflictsText(c metrics.ConflictCounts) string {
	return fmt.Sprintf("found %d (%s) · met at sync %d (%s) · met at accept %d (%s)",
		c.Found, plural(c.FoundPaths, "path"), c.MetSync, plural(c.MetSyncPaths, "path"), c.MetAccept, plural(c.MetAcceptPaths, "path"))
}

// conversationsText is how many conversations opened, agreed, escalated,
// and closed with a story.
func conversationsText(c metrics.ConversationCounts) string {
	return fmt.Sprintf("opened %d · agreed %d · escalated %d · closed with story %d", c.Opened, c.Agreed, c.Escalated, c.ClosedWithStory)
}

// sharesText is how many stories started on a share and the hold they saved.
func sharesText(s metrics.ShareCounts) string {
	return fmt.Sprintf("started %d · hold saved %s", s.Started, metrics.Human(s.HeldSeconds))
}

// printTurns prints, when the stories' agents took any turn in the window,
// their turns in each class over it, with each class's share, then per day
// that has any and per story (S-0293).
func printTurns(a *app, t metrics.Turns) {
	if t.Total.Turns == 0 {
		return
	}
	noun := "stories"
	if len(t.Stories) == 1 {
		noun = "story"
	}
	fmt.Fprintf(a.out, "\nstory agents' turns, over %d %s in the window:\n", len(t.Stories), noun)
	shares := make([]string, 0, len(t.Classes))
	for _, c := range t.Classes {
		n := t.Total.Count(c)
		shares = append(shares, fmt.Sprintf("%s %d (%.0f%%)", turnClass(c), n, float64(n)*100/float64(t.Total.Turns)))
	}
	fmt.Fprintf(a.out, "  total %d · %s\n", t.Total.Turns, strings.Join(shares, " · "))
	fmt.Fprintln(a.out, "  by day:")
	for _, d := range t.Days {
		if d.Turns > 0 {
			fmt.Fprintf(a.out, "    %s  %s\n", d.Day, turnCounts(t.Classes, d.TurnCounts))
		}
	}
	fmt.Fprintln(a.out, "  by story:")
	for _, s := range t.Stories {
		fmt.Fprintf(a.out, "    %-6s  %s  %s\n", s.ID, turnCounts(t.Classes, s.TurnCounts), s.Title)
	}
}

// turnCounts is a count of turns and its count in each class.
func turnCounts(classes []string, c metrics.TurnCounts) string {
	parts := []string{fmt.Sprint(c.Turns)}
	for _, class := range classes {
		parts = append(parts, fmt.Sprintf("%s %d", turnClass(class), c.Count(class)))
	}
	return strings.Join(parts, " · ")
}

// turnClass is a class of turn as text names it: test_runs as test runs.
func turnClass(class string) string { return strings.ReplaceAll(class, "_", " ") }

// printForecasts prints how far forecasts and estimates were from what
// happened, for each kind of error some item has (S-0205).
func printForecasts(a *app, f metrics.Forecasts) {
	header := false
	for _, e := range []struct {
		name string
		s    metrics.ErrorStats
	}{{"forecast", f.Forecast}, {"delivery", f.Delivery}, {"estimate", f.Estimate}} {
		if e.s.Count == 0 || e.s.P50 == nil || e.s.P85 == nil {
			continue
		}
		if !header {
			fmt.Fprintln(a.out, "\nforecast and estimate error (absolute):")
			header = true
		}
		fmt.Fprintf(a.out, "  %-12s p50 %s · p85 %s (n=%d)\n", e.name, metrics.Human(*e.s.P50), metrics.Human(*e.s.P85), e.s.Count)
	}
}

// printCostOfDelay prints, when any item has a cost of delay, what is
// outstanding in each column now and what waiting cost over the window
// (S-0205), then the items without a value now and what the ready stories
// will cost until pulled under each order (S-0213). The last is printed too
// when only stories outside the report's type have a value.
func printCostOfDelay(a *app, rep *metrics.Report) {
	valued := false
	for _, m := range rep.Items {
		valued = valued || m.CostOfDelay != nil
	}
	days := rep.CostOfDelay.Days
	order := rep.CostOfDelay.Order
	placed := false
	for _, s := range order.Series {
		placed = placed || len(s.Points) > 1
	}
	if (!valued || len(days) == 0) && !placed {
		return
	}
	fmt.Fprintln(a.out, "\ncost of delay (per week of waiting):")
	if valued && len(days) > 0 {
		last := days[len(days)-1]
		parts := make([]string, 0, len(last.Outstanding))
		for _, c := range columnsByState(last.Outstanding) {
			parts = append(parts, fmt.Sprintf("%s %.2f", c, last.Outstanding[c]))
		}
		incurred := 0.0
		for _, d := range days {
			incurred += d.Incurred
		}
		fmt.Fprintf(a.out, "  outstanding now  %s\n", strings.Join(parts, " · "))
		fmt.Fprintf(a.out, "  incurred in the window %.2f\n", incurred)
	}
	if len(days) > 0 {
		without := days[len(days)-1].WithoutValue
		var parts []string
		for _, c := range columnsByState(without) {
			if without[c] > 0 {
				parts = append(parts, fmt.Sprintf("%s %d", c, without[c]))
			}
		}
		if len(parts) > 0 {
			fmt.Fprintf(a.out, "  without a value now  %s\n", strings.Join(parts, " · "))
		}
	}
	if placed || len(order.LeftOut) > 0 {
		fmt.Fprintf(a.out, "  ready until pulled  %s\n", orderLine(order, placed))
	}
}

// orderNames are the cost order series' names as flai stats prints them.
var orderNames = map[string]string{metrics.OrderCurrent: "pull order", metrics.OrderCOD: "by cost of delay", metrics.OrderWSJF: "by WSJF"}

// orderLine says what the ready stories will cost until pulled under each
// order, what the cheaper order saves, and how many were left out (S-0213).
func orderLine(o metrics.CostOrder, placed bool) string {
	var parts []string
	if placed {
		totals := make([]string, 0, len(o.Series))
		for _, s := range o.Series {
			totals = append(totals, fmt.Sprintf("%s %.2f", orderNames[s.By], s.Total))
		}
		parts = append(parts, strings.Join(totals, " · "))
		if o.Saving > 0 {
			parts = append(parts, fmt.Sprintf("%s saves %.2f", orderNames[o.Cheaper], o.Saving))
		} else {
			parts = append(parts, "the pull order is already the cheapest")
		}
	} else {
		parts = append(parts, "none placed")
	}
	if n := len(o.LeftOut); n > 0 {
		parts = append(parts, fmt.Sprintf("%d left out, without a value or a forecast duration", n))
	}
	return strings.Join(parts, "; ")
}

// columnsByState is the map's columns in board order.
func columnsByState[V any](m map[string]V) []string {
	cols := make([]string, 0, len(m))
	for c := range m {
		cols = append(cols, c)
	}
	sort.Slice(cols, func(i, j int) bool { return stateRank(cols[i]) < stateRank(cols[j]) })
	return cols
}

// printWaiting prints how long the agents of the items completed in the
// window waited on threads and in review, in all and per item (S-0205), in
// review on checks and reviewers under pull-request acceptance (ADR-0168), and
// their empty wakes (S-0272).
func printWaiting(a *app, w metrics.Waiting, pullRequest bool) {
	var items int
	var threads, review, checks, reviewers float64
	for _, wk := range w.Weeks {
		items += wk.Items
		threads += wk.Threads.Total
		review += wk.Review.Total
		checks += wk.Checks.Total
		reviewers += wk.Reviewers.Total
	}
	if items == 0 {
		return
	}
	fmt.Fprintf(a.out, "\nwaiting, over %d completed:\n", items)
	fmt.Fprintf(a.out, "  %-12s total %s · mean %s\n", "on threads", metrics.Human(threads), metrics.Human(threads/float64(items)))
	fmt.Fprintf(a.out, "  %-12s total %s · mean %s\n", "in review", metrics.Human(review), metrics.Human(review/float64(items)))
	if pullRequest {
		fmt.Fprintf(a.out, "  %-12s total %s · mean %s\n", "on checks", metrics.Human(checks), metrics.Human(checks/float64(items)))
		fmt.Fprintf(a.out, "  %-12s total %s · mean %s\n", "on reviewers", metrics.Human(reviewers), metrics.Human(reviewers/float64(items)))
	}
	// the empty wakes of their agents (S-0272, ADR-0105)
	line := fmt.Sprintf("  %-12s total %d", "empty wakes", w.EmptyWakes.Count)
	if w.EmptyWakes.Mean != nil {
		line += fmt.Sprintf(" · mean %.1f per item with usage", *w.EmptyWakes.Mean)
	}
	fmt.Fprintln(a.out, line)
}

// printClaims prints the time the stories completed in the window were held
// in ready, the items in progress now against the limit, and the touches
// drift when git could be read (S-0205); and the time held by reason over the
// window's weeks and the share of stories with exact touches (S-0214).
func printClaims(a *app, rep *metrics.Report) {
	var lines []string
	start, _ := time.Parse(workitem.TimeFormat, rep.WindowStart)
	var held float64
	var stories int
	for _, m := range rep.Items {
		done, _ := time.Parse(workitem.TimeFormat, m.Completed)
		if m.HeldSeconds == nil || m.Status != workitem.Done || done.Before(start) {
			continue
		}
		held += *m.HeldSeconds
		stories++
	}
	if stories > 0 {
		lines = append(lines, fmt.Sprintf("  held in ready  total %s · mean %s, over %d completed", metrics.Human(held), metrics.Human(held/float64(stories)), stories))
	}
	c := rep.Claims
	if line := heldByReason(c.Weeks); line != "" {
		lines = append(lines, line)
	}
	busy := false
	for _, d := range c.Days {
		busy = busy || d.InProgress > 0
	}
	if n := len(c.Days); busy {
		limit := ""
		if c.Limit > 0 {
			limit = fmt.Sprintf(" of a limit of %d", c.Limit)
		}
		lines = append(lines, fmt.Sprintf("  in progress now %d%s", c.Days[n-1].InProgress, limit))
	}
	if c.Drift != nil && len(*c.Drift) > 0 {
		var outside, unchanged int
		for _, d := range *c.Drift {
			outside += d.OutsideCount
			unchanged += d.UnchangedCount
		}
		lines = append(lines, fmt.Sprintf("  touches drift  %d stories with commits · %d files outside their touches · %d touches unchanged", len(*c.Drift), outside, unchanged))
	}
	if line := exactTouches(c.Weeks); line != "" {
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return
	}
	fmt.Fprintln(a.out, "\nclaims:")
	fmt.Fprintln(a.out, strings.Join(lines, "\n"))
}

// heldByReason says how long stories were held under each reason over the
// window's weeks, or nothing when none was held.
func heldByReason(weeks []metrics.ClaimWeek) string {
	var h metrics.HeldByCode
	for _, w := range weeks {
		h.Overlap += w.HeldSeconds.Overlap
		h.After += w.HeldSeconds.After
		h.NoTouches += w.HeldSeconds.NoTouches
	}
	if h.Overlap+h.After+h.NoTouches == 0 {
		return ""
	}
	return fmt.Sprintf("  held by reason  overlap %s · after %s · no-touches %s, every story over the window's weeks",
		metrics.Human(h.Overlap), metrics.Human(h.After), metrics.Human(h.NoTouches))
}

// exactTouches says how many of the stories with commits completed in the
// window had exact touches, or nothing when git could not be read or none was
// completed.
func exactTouches(weeks []metrics.ClaimWeek) string {
	var stories, exact int
	for _, w := range weeks {
		if w.Stories == nil || w.Exact == nil {
			continue
		}
		stories += *w.Stories
		exact += *w.Exact
	}
	if stories == 0 {
		return ""
	}
	return fmt.Sprintf("  exact touches  %d of %d completed with commits (%.0f%%)", exact, stories, float64(exact)/float64(stories)*100)
}

// printStrategicDays prints what the strategic agents spent over the window
// beside the items completed in it (S-0205).
func printStrategicDays(a *app, rep *metrics.Report) {
	var cost float64
	var seconds int64
	var completed int
	for _, d := range rep.StrategicDays {
		cost += d.Cost
		seconds += d.Seconds
		completed += d.Completed
	}
	if cost == 0 && seconds == 0 {
		return
	}
	per := ""
	if u := rep.Usage; u.Items > 0 {
		per = fmt.Sprintf(" (usage $%.2f per item)", u.Cost/float64(u.Items))
	}
	fmt.Fprintln(a.out, "\nstrategic agents in the window:")
	fmt.Fprintf(a.out, "  $%.2f · %s, beside %d completed%s\n", cost, metrics.Human(float64(seconds)), completed, per)
}

// printStrategic prints each strategic agent's totals as its activity
// document holds them, all time (ADR-0079), zeros for a role the project
// defines with no document yet (ADR-0249), with what of them the items
// carry, what the issues carry that no story does (S-0227), and the project
// strategic total (ADR-0095).
func printStrategic(a *app, agents []metrics.StrategicAgent) {
	if len(agents) == 0 {
		return
	}
	fmt.Fprintln(a.out, "\nstrategic agents (all time):")
	for _, s := range agents {
		noun := "activities"
		if s.Activities == 1 {
			noun = "activity"
		}
		last := ""
		if s.LastRun != "" {
			last = ", last " + s.LastRun
		}
		fmt.Fprintf(a.out, "  %s: %d %s, %.4f USD, %d s (on items %.4f USD, %d s; on issues %.4f USD, %d s; project %.4f USD, %d s)%s\n",
			s.Kind, s.Activities, noun, s.Cost, s.Seconds, s.Items.Cost, s.Items.Seconds, s.Issues.Cost, s.Issues.Seconds, s.Project.Cost, s.Project.Seconds, last)
	}
}

// printStrategicIssues prints what strategic agents spent on each issue that
// carries any, per kind, and whether the totals count it on the issue or on
// the story made from it (S-0227).
func printStrategicIssues(a *app, list []metrics.StrategicIssue) {
	if len(list) == 0 {
		return
	}
	fmt.Fprintln(a.out, "\nstrategic usage on issues (all time):")
	for _, is := range list {
		spent := make([]string, 0, len(is.Strategic))
		for _, s := range is.Strategic {
			spent = append(spent, fmt.Sprintf("%s %.4f USD, %d s", s.Kind, s.Cost, s.Seconds))
		}
		counted := "counted on the issue"
		if !is.Counted {
			counted = "counted on " + is.Story
		}
		fmt.Fprintf(a.out, "  %s %s: %s; %s  %s\n", is.ID, is.Status, strings.Join(spent, "; "), counted, is.Title)
	}
}

// printGroup prints a summary's aggregates; under its ready wait, each of
// the workflow's own timers the summary holds, by its title in the order
// timers gives (ADR-0317 §5), then the report's concurrency when one is
// given, as the summary's is (S-0551).
func printGroup(a *app, s metrics.Summary, timers []metrics.TimerDefinition, conc *metrics.Concurrency) {
	fmt.Fprintf(a.out, "  completed %d · cancelled %d (%.0f%%) · throughput %.1f/week · WIP now %d\n",
		s.Completed, s.Cancelled, s.CancellationRate*100, s.ThroughputWeek, s.WIP)
	dist := func(name string, d metrics.Distribution) {
		if d.Count == 0 {
			fmt.Fprintf(a.out, "  %-12s no data\n", name)
			return
		}
		fmt.Fprintf(a.out, "  %-12s p50 %s · p85 %s · max %s · mean %s (n=%d)\n", name,
			metrics.Human(d.P50), metrics.Human(d.P85), metrics.Human(d.Max), metrics.Human(d.Mean), d.Count)
	}
	dist("cycle time", s.CycleTime)
	dist("lead time", s.LeadTime)
	dist("ready wait", s.QueueTime)
	for _, t := range timers {
		if d, ok := s.Timers[t.Name]; ok {
			dist(t.Title, d)
		}
	}
	if conc != nil && len(conc.Seconds) > 0 {
		fmt.Fprintf(a.out, "  %-12s %s\n", "in progress", concurrencyText(*conc))
	}
	if s.CycleTime.Count > 0 {
		fmt.Fprintf(a.out, "  flow efficiency %.0f%%\n", s.FlowEfficiency*100)
	}
	if len(s.InStateShare) > 0 {
		var parts []string
		states := make([]string, 0, len(s.InStateShare))
		for st := range s.InStateShare {
			states = append(states, st)
		}
		sort.Slice(states, func(i, j int) bool { return stateRank(states[i]) < stateRank(states[j]) })
		for _, st := range states {
			parts = append(parts, fmt.Sprintf("%s %.0f%%", st, s.InStateShare[st]*100))
		}
		fmt.Fprintf(a.out, "  time in state: %s\n", strings.Join(parts, " · "))
	}
}

// concurrencyText is the share of the window with each n in progress as a
// whole percent, then the mean while busy to one decimal when there is one
// (ADR-0231).
func concurrencyText(c metrics.Concurrency) string {
	parts := make([]string, 0, len(c.Share)+1)
	for n, share := range c.Share {
		parts = append(parts, fmt.Sprintf("%d %.0f%%", n, share*100))
	}
	if c.MeanBusy != nil {
		parts = append(parts, fmt.Sprintf("mean %.1f while busy", *c.MeanBusy))
	}
	return strings.Join(parts, " · ")
}

// printUsage prints what agents spent on the items done in the window: in
// total, per item, per minute of agent work, and per dollar, and per model
// (S-0143, S-0163); then apart what strategic agents spent on them, and the
// project's cost per agent hour (ADR-0083).
func printUsage(a *app, typ string, u metrics.UsageReport) {
	if u.Items > 0 {
		printAgentUsage(a, typ, u)
	}
	if s := u.Strategic; s.Items > 0 {
		kinds := make([]string, 0, len(s.Kinds))
		for _, k := range s.Kinds {
			kinds = append(kinds, fmt.Sprintf("%s $%.2f", k.Kind, k.Cost))
		}
		fmt.Fprintf(a.out, "  strategic usage, apart: %s tokens · $%.2f (estimated) · %s of strategic agent work, over %d done (%s)\n",
			usage.Count(s.Tokens), s.Cost, (time.Duration(s.Seconds) * time.Second).String(), s.Items, strings.Join(kinds, " · "))
	}
	if r := u.CostPerAgentHour; r != nil {
		fmt.Fprintf(a.out, "  cost per agent hour $%.2f, over every story measured from its logs\n", *r)
	}
}

// printAgentUsage prints what agents spent on the items done in the window.
func printAgentUsage(a *app, typ string, u metrics.UsageReport) {
	fmt.Fprintf(a.out, "  usage: %s tokens · $%.2f%s · %s of agent work, over %d done\n",
		usage.Count(u.Tokens), u.Cost, costMark(u), (time.Duration(u.Seconds) * time.Second).String(), u.Items)
	if s := u.Spend[typ]; s != nil && s.Items > 0 {
		fmt.Fprintf(a.out, "    per %s %s\n", typ, strings.Join(averages(s.Spend), " · "))
	}
	for _, m := range u.Models {
		rate := ""
		if m.TokensPerMinute != nil {
			rate = fmt.Sprintf(" · %s tokens/min", usage.Count(int64(*m.TokensPerMinute)))
		}
		fmt.Fprintf(a.out, "    %s  %s tokens · $%.2f%s (%d)\n", m.Model, usage.Count(m.Tokens), m.Cost, rate, m.Items)
	}
}

// costMark is what the usage totals show beside their cost (S-0358): where
// it came from, with the cost per source when more than one source priced
// it; for items none of which names a source, "(estimated in part)" when any
// is estimated, as before.
func costMark(u metrics.UsageReport) string {
	if u.PricedBy == "" {
		if u.Estimated {
			return " (estimated in part)"
		}
		return ""
	}
	mark := usage.Mark(u.PricedBy, u.Estimated)
	var parts []string
	c := u.CostBySource
	for _, s := range []struct {
		name string
		cost float64
	}{{"gateway", c.Gateway}, {"harness", c.Harness}, {"estimated", c.Estimate}} {
		if s.cost > 0 {
			parts = append(parts, fmt.Sprintf("%s $%.2f", s.name, s.cost))
		}
	}
	if len(parts) < 2 {
		return mark
	}
	return strings.TrimSuffix(mark, ")") + "; " + strings.Join(parts, ", ") + ")"
}

// averages says what a spend comes to per item, with the agent time an item
// took, then per minute of agent work and per dollar, leaving out what has
// no divisor.
func averages(s metrics.Spend) []string {
	var parts []string
	if s.TokensPerItem != nil && s.CostPerItem != nil {
		per := fmt.Sprintf("%s tokens, $%.2f", usage.Count(int64(*s.TokensPerItem)), *s.CostPerItem)
		if s.MinutesPerItem != nil {
			per += fmt.Sprintf(", %s of agent work", metrics.Human(*s.MinutesPerItem*60))
		}
		parts = append(parts, per)
	}
	if s.TokensPerMinute != nil {
		parts = append(parts, fmt.Sprintf("per agent minute %s tokens", usage.Count(int64(*s.TokensPerMinute))))
	}
	if s.TokensPerDollar != nil {
		parts = append(parts, fmt.Sprintf("per dollar %s tokens", usage.Count(int64(*s.TokensPerDollar))))
	}
	return parts
}

func stateRank(s string) int {
	for i, st := range workitem.States {
		if st == s {
			return i
		}
	}
	return len(workitem.States)
}
