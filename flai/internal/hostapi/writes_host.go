package hostapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/kluster"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// hostSpecs are the writes that publish, run the dashboard and the host, and start agents and checks.
func hostSpecs() map[string]spec {
	return map[string]spec{
		// publish.run: the push host action (ADR-0031, S-0078), and the one way
		// the dashboard sends accepted work to the remote (ADR-0067): flai
		// release --pending as the operator, applying, tagging, and pushing
		// everything accepted and unreleased. Never forced; when the remote has
		// moved it refuses (exit 3) and says to fetch and merge. Publisher runs
		// the same for the orchestrator's release_publish (S-0222).
		"publish.run": {action: ActionPush, exits: publishExits, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return slices.Clone(publishArgs), "", nil
		}},

		// dashboard.status: a read of what flai dashboard status already
		// reports, so the board can show the version running and who else it
		// serves without a host action (S-0081).
		"dashboard.status": read(func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"dashboard", "status"}, "", nil
		}),

		// dashboard.check: a read that pulls the configured image and
		// compares it to what is running, changing nothing (S-0081).
		"dashboard.check": read(func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"dashboard", "check"}, "", nil
		}),

		// dashboard.versions: a read of the published dashboard releases,
		// newest first, marking the one running (S-0298).
		"dashboard.versions": read(func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"dashboard", "versions"}, "", nil
		}),

		// dashboard.restart and dashboard.upgrade: the host action (S-0081),
		// running the same commands the operator's own shell does. Both
		// stream progress: they take real Docker time, unlike a move or an
		// edit. The dashboard never names an image. dashboard.upgrade may
		// name a tag, a bare X.Y.Z, which flai deploys only when it is a
		// published dashboard release (ADR-0117 §3, --published); without
		// one it upgrades to what this host's own configuration names. A
		// chosen release keeps running through restarts until an upgrade
		// without a tag or a start after a stop (ADR-0118).
		"dashboard.restart": {action: ActionDashboard, progress: true, describe: describeDashboardRestart, detachTimeout: 90 * time.Second, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"dashboard", "restart"}, "", nil
		}},
		"dashboard.upgrade": {action: ActionDashboard, progress: true, detachTimeout: 6 * time.Minute, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			tag, e := upgradeRelease(raw, "tag")
			if e != nil {
				return nil, "", e
			}
			if tag == "" {
				return []string{"dashboard", "upgrade"}, "", nil
			}
			return []string{"dashboard", "upgrade", "--published", "--tag=" + tag}, "", nil
		}, asked: func(raw json.RawMessage) func(any, *channel.Error) (string, string) {
			tag, _ := upgradeRelease(raw, "tag")
			return describeDashboardUpgrade(tag)
		}},

		// dashboard.stop: the host action, the same command the operator's
		// own flai dashboard stop runs: unregisters this project, and stops
		// the container only when it was the last one registered.
		"dashboard.stop": {action: ActionDashboard, describe: describeDashboardStop, detachTimeout: 60 * time.Second, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"dashboard", "stop"}, "", nil
		}},

		// host.status and host.check: reads of flai host (S-0106): the host,
		// and each process it keeps; whether a newer flai is published.
		"host.status": read(func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"host", "status"}, "", nil
		}),
		"host.check": read(func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"host", "check"}, "", nil
		}),
		// host.versions: a read of the published flai releases, newest first,
		// marking the one installed and any below a project's flai.minimum
		// (S-0298).
		"host.versions": read(func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"host", "versions"}, "", nil
		}),

		// host.process and host.upgrade: the host action (S-0106). Both are
		// detached: restarting flai serve, or the host restarting on a new
		// flai, ends the connection the request came on. host.upgrade may
		// name a version, a bare X.Y.Z, which the host installs only when it
		// is a published flai release (ADR-0117 §3); without one it installs
		// the newest.
		"host.process": {action: ActionHost, describe: describeHost(""), detachTimeout: 60 * time.Second, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			in, e := decode[struct {
				Process string `json:"process"`
				Action  string `json:"action"`
			}](raw)
			if e != nil {
				return nil, "", e
			}
			if in.Process != "serve" && in.Process != "mcp" && in.Process != "all" {
				return nil, "", bad("process must be serve, mcp, or all")
			}
			if in.Action != "start" && in.Action != "stop" && in.Action != "restart" {
				return nil, "", bad("action must be start, stop, or restart")
			}
			return []string{"host", in.Action, in.Process}, "", nil
		}, say: func(raw json.RawMessage) string {
			var in struct{ Process, Action string }
			_ = json.Unmarshal(raw, &in)
			return in.Action + " " + in.Process
		}},
		// host.autostart: the host action, as host.process is (ADR-0390 §9):
		// the per-user service that starts flai host when the machine starts,
		// installed and started, or stopped and removed. Detached, as
		// host.process is: disable stops the service's host, which may be
		// the one whose flai serve the request came through.
		"host.autostart": {action: ActionHost, describe: describeHost(""), detachTimeout: 60 * time.Second, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			enabled, e := autostartEnabled(raw)
			if e != nil {
				return nil, "", e
			}
			return []string{"host", "autostart", autostartVerb(enabled)}, "", nil
		}, say: func(raw json.RawMessage) string {
			enabled, _ := autostartEnabled(raw)
			return "autostart " + autostartVerb(enabled)
		}},
		// host.prune_list and host.prune: flai host prune (ADR-0393 §6), the
		// flaiover images the dashboard does not run, the agent images no
		// served project needs, and finished stories' agent cache folders.
		// The list is a read under no host action, the dry run; the prune is
		// the host action, as host.autostart is, since it works on the host
		// as a whole. The prune lists again and removes what is prunable
		// then. Its exit 1, an item not removed, still answers its report,
		// each item with whether it went and why not. Detached, with
		// dashboard.upgrade's time, so that a page closed while docker
		// removes images does not stop it halfway.
		"host.prune_list": read(func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"host", "prune", "--dry-run"}, "", nil
		}),
		"host.prune": {action: ActionHost, answers: []int{1}, describe: describeHostPrune, detachTimeout: 6 * time.Minute, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"host", "prune"}, "", nil
		}},
		"host.upgrade": {action: ActionHost, detachTimeout: 6 * time.Minute, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			version, e := upgradeRelease(raw, "version")
			if e != nil {
				return nil, "", e
			}
			if version == "" {
				return []string{"host", "upgrade"}, "", nil
			}
			return []string{"host", "upgrade", "--version=" + version}, "", nil
		}, asked: func(raw json.RawMessage) func(any, *channel.Error) (string, string) {
			version, _ := upgradeRelease(raw, "version")
			return describeHost(version)
		}},

		// checks.status: a read of what flai checks status already reports:
		// the current or last run for a story (S-0082). Like every checks.*
		// method it runs flai in the root of the project the request names,
		// whose .flai-cache/checks keeps that project's runs, so a story ID
		// two projects share reads and writes each project's own (S-0884).
		"checks.status": read(func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			in, e := decode[struct {
				ID string `json:"id"`
			}](raw)
			if e != nil {
				return nil, "", e
			}
			if e := needID(in.ID); e != nil {
				return nil, "", e
			}
			return []string{"checks", "status", in.ID}, "", nil
		}),

		// checks.tail: a read, progress-streaming, of new lines in a run's
		// log since a byte offset, waiting a little for more while the run
		// is active (S-0082). Each line arrives as a log event, the same
		// machinery push and dashboard already stream progress with.
		"checks.tail": {reads: true, progress: true, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			in, e := decode[struct {
				ID   string `json:"id"`
				From int    `json:"from"`
			}](raw)
			if e != nil {
				return nil, "", e
			}
			if e := needID(in.ID); e != nil {
				return nil, "", e
			}
			if in.From < 0 {
				return nil, "", bad("from must not be negative")
			}
			return []string{"checks", "tail", in.ID, "--from=" + strconv.Itoa(in.From), "--wait=20"}, "", nil
		}},

		// checks.run and checks.cancel: the host action (S-0082), running the
		// same commands the operator's own shell does. run streams progress
		// and is detached generously: the real time limit is the operator's
		// own (flai serve checks timeout), enforced by flai checks run
		// itself, not by this request surviving that long.
		"checks.run": {action: ActionChecks, progress: true, describe: describeChecksRun, detachTimeout: 2 * time.Hour, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			in, e := decode[struct {
				ID string `json:"id"`
			}](raw)
			if e != nil {
				return nil, "", e
			}
			if e := needID(in.ID); e != nil {
				return nil, "", e
			}
			return []string{"checks", "run", in.ID}, "", nil
		}},
		"checks.cancel": {action: ActionChecks, describe: describeChecksRun, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			in, e := decode[struct {
				ID string `json:"id"`
			}](raw)
			if e != nil {
				return nil, "", e
			}
			if e := needID(in.ID); e != nil {
				return nil, "", e
			}
			return []string{"checks", "cancel", in.ID}, "", nil
		}},
		// test.run: flai test, the project's test and lint tiers for paths,
		// or one tier by its name (ADR-0391 §6), in a story's worktree or the
		// main checkout (S-0273), under the same host action as checks.run,
		// since it too runs the project's commands on the host; a tier the
		// checkout's manifest declares manual, which may spend on a
		// provider's keys, is under manual-tests instead (testAction). It is
		// detached and streams progress as checks.run is; flai test has no
		// time limit of its own, so the ceiling is the detach timeout. A tier
		// that failed (exit 1) is an answer; exit 2, flai test unable to
		// answer, is an error with flai's words.
		"test.run": {action: ActionChecks, actionOf: testAction, progress: true, describe: describeTestRun, detachTimeout: 2 * time.Hour,
			dir: testDir, answers: []int{1}, judge: testResult, build: testArgs},
		// tests.manual: a read of flai test --manual in the project's main
		// checkout, the manual tiers with their schedules, next times, and
		// last runs, which the Tests page lists (ADR-0391 §6). It runs
		// nothing, so, as checks.status, it is not gated.
		"tests.manual": read(func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			if _, e := decode[struct{}](raw); e != nil {
				return nil, "", e
			}
			return []string{"test", "--manual"}, "", nil
		}),
		// verify.run: flai verify, a story's close-out checks in its worktree
		// (S-0270), under the checks host action as test.run is, since it
		// runs the project's tiers on the host. flai verify finds the story's
		// worktree itself, so it runs in the project. It is detached and
		// streams progress as test.run is. A step that failed (exit 1) is an
		// answer; exit 2, flai verify unable to answer, is an error with
		// flai's words.
		"verify.run": {action: ActionChecks, progress: true, describe: describeVerifyRun, detachTimeout: 2 * time.Hour,
			answers: []int{1}, judge: verifyResult, build: verifyArgs},
		// verify.status: a read of the story's last verification, as flai
		// verify --last prints it from .flai-cache/verify: the report, or
		// null when the story has none, with its kluster part read now on
		// the host (verifyStatus). It runs nothing, so, as checks.status, it
		// is not gated.
		"verify.status": {reads: true, judge: verifyStored, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			_, e := verifyStatusOf(raw)
			return nil, "", e
		}, do: verifyStatus},
		// resolve.status: a read of the story's last close-out or rebase and
		// resolve job, running or ended, with its steps and where its log is,
		// from .flai-cache/verify/jobs (resolveStatus), which the review page
		// follows while a Rebase and resolve runs (S-0804). It runs nothing,
		// so, as verify.status, it is not gated.
		"resolve.status": {reads: true, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			_, e := verifyStatusOf(raw)
			return nil, "", e
		}, do: resolveStatus},
		// run.status: a read of the run record the host keeps for a write by
		// the request ID the dashboard sent with it, running or ended, with
		// its outcome (ADR-0402 § 5), which a button follows for a write with
		// no status of its own. It runs nothing, so it is not gated.
		"run.status": {reads: true, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			_, e := runStatusOf(raw)
			return nil, "", e
		}, do: runStatus},
		// agent.restart: a new agent for a story whose agent dropped or
		// failed (S-0116, ADR-0043); flai serve agent restart judges whether
		// it may, and says why not.
		"agent.restart": agentNow("restart", "restarted", ""),
		// agent.start: a ready story's agent now, whatever the launcher's
		// rules say about when (S-0115); flai serve agent start judges
		// whether it may, and says why not.
		"agent.start": agentNow("start", "started", ""),
		// agent.commit: an agent to commit what a story in review left
		// uncommitted in its worktree (S-0140); flai serve agent commit
		// judges whether it may, and says why not.
		"agent.commit": agentNow("commit", "started", " to commit what its worktree holds"),
		// agent.stop: the story's agent ended, on the operator's word from
		// the activity page (S-0170); flai serve agent stop judges whether
		// there is one to stop, and says why not.
		"agent.stop": {action: ActionAgent, describe: describeAgentStop, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			id, e := storyOf(raw)
			if e != nil {
				return nil, "", e
			}
			return []string{"serve", "agent", "stop", id}, "", nil
		}},
		// plan.run: the planner for an epic or a story, on the operator's
		// word from the item's page (S-0208); flai plan judges whether it
		// may, and says why not.
		"plan.run": {action: ActionPlan, describe: describePlan, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			in, e := decode[struct {
				ID string `json:"id"`
			}](raw)
			if e != nil {
				return nil, "", e
			}
			if e := needID(in.ID); e != nil {
				return nil, "", e
			}
			if strings.HasPrefix(in.ID, "T-") {
				return nil, "", bad("%s is a task; the planner plans an epic or a story", in.ID)
			}
			return []string{"plan", in.ID}, "", nil
		}},
		// analyze.run: the analyzer for the project, with a focus or none,
		// on the operator's word (S-0223); flai analyze judges whether it
		// may, and says why not.
		"analyze.run": {action: ActionAnalyze, describe: describeAnalyze, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			in, e := decode[struct {
				Focus string `json:"focus"`
			}](raw)
			if e != nil {
				return nil, "", e
			}
			if in.Focus == "" {
				return []string{"analyze"}, "", nil
			}
			if !slices.Contains(harness.Focuses, in.Focus) {
				return nil, "", bad("the analyzer takes the focus %s, or none for all of them, and %q is none of them", strings.Join(harness.Focuses, ", "), in.Focus)
			}
			return []string{"analyze", "--focus=" + in.Focus}, "", nil
		}},
		// curate.run: the curator for the project, from a since or from its
		// last run, on the operator's word (S-0431, ADR-0196); flai curate
		// judges whether it may, and says why not.
		"curate.run": {action: ActionCurate, describe: describeCurate, build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			in, e := decode[struct {
				Since string `json:"since"`
			}](raw)
			if e != nil {
				return nil, "", e
			}
			if in.Since == "" {
				return []string{"curate"}, "", nil
			}
			if !curateSinceReads(in.Since) {
				return nil, "", bad("the curator takes a since as a YYYY-MM-DD day in UTC or an RFC 3339 time, such as 2026-10-01 or 2026-10-01T09:00:00Z, and %q is neither", in.Since)
			}
			return []string{"curate", "--since=" + in.Since}, "", nil
		}},
		// role.run: a role the project defines (S-0417, ADR-0207), on an item
		// its file takes or on none, with inputs, on the operator's word,
		// behind the host action its file names; flai role run judges
		// whether it may, and says why not.
		"role.run": {actionOf: roleAction, describe: describeRole, build: roleRunArgs},
		// orchestrate.stop: the orchestrator's run ended and the orchestrator
		// held stopped, so that flai serve does not start it again while the
		// orchestrate action stays on, on the operator's word from its page
		// (S-0228); orchestrate.start lifts the hold and starts it. flai serve
		// orchestrate stop and start judge whether they may, and say why not.
		"orchestrate.stop":  orchestrateNow("stop"),
		"orchestrate.start": orchestrateNow("start"),
	}
}

// autostartEnabled is host.autostart's enabled, refused when it is missing or
// not a boolean.
func autostartEnabled(raw json.RawMessage) (bool, *channel.Error) {
	in, e := decode[struct {
		Enabled *bool `json:"enabled"`
	}](raw)
	if e != nil {
		return false, e
	}
	if in.Enabled == nil {
		return false, bad("say enabled: true or enabled: false")
	}
	return *in.Enabled, nil
}

// autostartVerb is the flai host autostart subcommand for enabled.
func autostartVerb(enabled bool) string {
	if enabled {
		return "enable"
	}
	return "disable"
}

// verifyGit is the git verify.status judges a namespace's record against
// the story branch's head with: this host's, timed on ctx.
var verifyGit = systemGit

// runningOnly is verify.status's answer for a story with no report while
// its close-out job runs: the story and the job (I-0384).
type runningOnly struct {
	Story   string             `json:"story"`
	Running *closeout.Progress `json:"running"`
}

// lastReportAt is verify.LastReportAt, or, while the story's close-out job
// cannot be read, verify.LastReport read against head without a job, with a
// warning, so that a job's state alone does not keep the report from the
// review page.
func lastReportAt(repo *workitem.Repo, id, head string, log *slog.Logger) (verify.Report, bool, error) {
	rep, ok, err := verify.LastReportAt(repo, id, head)
	if err == nil {
		return rep, ok, nil
	}
	// LastReportAt fails on the report or on the job; the report alone says which
	rep, ok, repErr := verify.LastReport(repo, id)
	if repErr != nil {
		return verify.Report{}, false, repErr
	}
	log.Warn(fmt.Sprintf("the review page cannot tell whether a close-out job runs for %s: %v", id, err))
	rep.Moved = ok && head != "" && rep.Commit != head
	return rep, ok, nil
}

// verifyStatusOf is the story verify.status, or resolve.status, is asked
// of.
func verifyStatusOf(raw json.RawMessage) (string, *channel.Error) {
	in, e := decode[struct {
		ID string `json:"id"`
	}](raw)
	if e != nil {
		return "", e
	}
	return in.ID, needStory(in.ID)
}

// verifyStatus answers verify.status in flai serve's process, as flai
// verify --last would: the story's stored report, or null when it has none.
// The report is read against the story branch's head, so that it carries
// moved when it is from before the head moved and running, the close-out job
// that runs at another commit than the report's (I-0384); with no report but
// a close-out job running, the answer is the story and that job alone. A
// head, or a job's state, that cannot be read is taken as none, with a
// warning while there is a report.
// Its kluster part is read now, from the namespace's record in the main
// checkout, against the story branch's head, with the kluster and checks
// host actions as the host has them (ADR-0292 §6): a close-out in a story's
// container records none, and the record moves on after a close-out. It is
// left out while no evidence applies, and, with a warning, while the record
// cannot be read.
// Beside a report it answers the report's suites at the branch's head
// (verifySuitesOf, S-0814), left out, with a warning, while the record
// cannot be read.
func verifyStatus(ctx context.Context, host Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
	id, e := verifyStatusOf(raw)
	if e != nil {
		return nil, e
	}
	return answer(ctx, p, "verify.status", func(_ execx.Runner, repo *workitem.Repo, log *slog.Logger) (any, error) {
		if err := repo.RequireMain("flai verify"); err != nil {
			return nil, err
		}
		if it, err := repo.Get(id); err == nil {
			id = it.ID
		}
		git := verifyGit(ctx)
		head, headErr := kluster.StoryHead(git, p.Root, id)
		rep, ok, err := lastReportAt(repo, id, head, log)
		if err != nil {
			return nil, err
		}
		if ok && headErr != nil {
			log.Warn(fmt.Sprintf("the review page cannot tell whether %s's last verify is from before its head moved: %v", id, headErr))
		}
		if !ok {
			if rep.Running != nil {
				return runningOnly{Story: rep.Story, Running: rep.Running}, nil
			}
			return json.RawMessage("null"), nil
		}
		rep.Kluster = nil
		klusterOn := host.enabled(ActionKluster, p.Root)
		checksOn := klusterOn && host.enabled(ActionChecks, p.Root)
		ev, err := kluster.ReadEvidence(git, p.Root, repo.Manifest, rep.Story, klusterOn, checksOn)
		switch {
		case err != nil:
			log.Warn(fmt.Sprintf("the review page shows no kluster evidence for %s: %v; run flai kluster status in the project on the host to see the namespace's record", rep.Story, err))
		case ev.Applies:
			rep.Kluster = &ev
		}
		suites, err := verifySuitesOf(repo, rep, head)
		if err != nil {
			log.Warn(fmt.Sprintf("the review page shows no suites for %s: %v", rep.Story, err))
			return rep, nil
		}
		return verifyStatusAnswer{Report: rep, verifySuites: suites}, nil
	})
}
