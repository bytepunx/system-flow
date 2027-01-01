package manifest

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/goccy/go-yaml"
)

// The strategic agents' settings that flai manifest set writes (S-0229,
// ADR-0039): what the orchestrator may do, how it orders and releases, and
// when flai serve starts and stops its runs (ADR-0209), the planner's and
// the analyzer's agents and schedules, the analyzer's formula (S-0692), and
// the curator's agent (ADR-0196), schedule, and compaction window (ADR-0199);
// the assistant's agent (ADR-0373); when the
// operator is reminded of a thread that awaits them (ADR-0205); the
// project's test tiers (S-0273); how a story is accepted (S-0392); and the
// most stories a batch of the merge queue holds (S-0399) and how long it
// waits for a batch to fill (S-0552); the kluster: block's keys (S-0586),
// among them how many stories in progress may hold a namespace (ADR-0292);
// and the project's agent image's layer and build arguments (S-0839);
// and how many times in a row flai serve restarts a story's agent on its own
// (ADR-0368); and whether each agent block is on, its enabled (ADR-0372 § 4);
// and each manual tier's schedule (ADR-0391 § 1).
// The catalog says
// of each its kind, its values, its default, and what it does; whether a value is allowed is always the manifest's own
// validation (Planning.Errors, Orchestration.Errors, Analysis.Errors,
// Digest.Errors, Threads.Errors, Acceptance.Errors, MergeQueue.Errors,
// TestErrors, KlusterErrors) on the manifest as it would be, so flai manifest set and flai
// check cannot disagree.

// Kind is what a setting's value is, and so how it is written and edited.
type Kind string

// The kinds of setting.
const (
	// KindBoolean is true or false.
	KindBoolean Kind = "boolean"
	// KindChoice is one of the setting's Values.
	KindChoice Kind = "choice"
	// KindNumber is a number of zero or more; a count is a whole one.
	KindNumber Kind = "number"
	// KindDuration is a Go duration such as 168h or 90m.
	KindDuration Kind = "duration"
	// KindCron is a five-field cron expression in UTC, or daily.
	KindCron Kind = "cron"
	// KindInterval is how often something comes round, a duration of a
	// minute or more such as 30m, 2h, 1d, or 1w (ADR-0378).
	KindInterval Kind = "interval"
	// KindSpan is a span of the day, HH:MM-HH:MM in 24-hour time, such as
	// 22:00-07:00 (ADR-0378).
	KindSpan Kind = "span"
	// KindAgent is an agent, the shape of the project's agent, given as JSON
	// such as {"model":"claude-sonnet-5","config":{"effort":"medium"}}.
	KindAgent Kind = "agent"
	// KindText is one line of text, such as an epic ID or a tag.
	KindText Kind = "text"
	// KindTests is a list of test tiers, given as JSON such as
	// [{"name":"test","command":["scripts/test.sh"],"paths":["**"]}].
	KindTests Kind = "tests"
	// KindCommand is an argument list, the program then its arguments, run
	// as it stands, never through a shell, given as JSON such as
	// ["scripts/kluster-deploy.sh","--wait"]; [] unsets it.
	KindCommand Kind = "command"
	// KindComponents is a list of the kluster: block's components, given as
	// JSON such as [{"name":"api","build":["scripts/build.sh","api"]}]; []
	// unsets it (ADR-0263).
	KindComponents Kind = "components"
)

// Setting is one key flai manifest set may write.
type Setting struct {
	// Key is the setting's dotted path in system-flow.yaml, such as
	// orchestration.release.policy.
	Key string `json:"key"`
	// Kind is what its value is.
	Kind Kind `json:"kind"`
	// Values are the values a choice or a boolean takes, in the order they
	// are listed to the operator.
	Values []string `json:"values,omitempty"`
	// Default is the value in effect when the key is unset, as it would be
	// written; empty when unset means none, or, for an agent, the project's
	// agent.
	Default string `json:"default,omitempty"`
	// Meaning is a sentence on what the setting does.
	Meaning string `json:"meaning"`
	// Risk is, for a permission of the orchestrator's, a sentence on what
	// can go wrong when it is on.
	Risk string `json:"risk,omitempty"`
	// Whole is set for a number that is a count, a whole number.
	Whole bool `json:"whole,omitempty"`

	// get is the setting's value in a manifest, and whether it is set.
	get func(Manifest) (any, bool)
	// prune is how many of the blocks right above the key an unset removes
	// with it when it leaves them empty.
	prune int
	// trueUnsets marks a boolean whose true is what the key absent says, an
	// agent block's enabled (ADR-0372 § 4): setting it true removes the key,
	// so nothing is written for on.
	trueUnsets bool
	// emptyUnsets marks a key an empty value removes, a manual tier's
	// schedule (ADR-0391 § 1), rather than one an empty value is refused for.
	emptyUnsets bool
}

// SettingValue is a setting with its value in a manifest.
type SettingValue struct {
	Setting
	// Value is the setting's value as the manifest has it: a bool, a string,
	// a float64, an int, an *Agent, a []TestTier, a command's []string, or a
	// []KlusterComponent;
	// nil when it is unset.
	Value any `json:"value,omitempty"`
	// Set reports whether the manifest sets the key to something other than
	// its zero: a permission written false reads as unset, as it acts.
	Set bool `json:"set"`
}

// withheld are keys of the strategic blocks that flai manifest set refuses
// for a reason of their own, with the reason.
var withheld = map[string]string{
	"planning.currency": "is not a setting flai writes: changing it re-denominates every amount on the items, which flai does not convert; edit it by hand in system-flow.yaml",
}

// permissionText is what each permission lets the orchestrator do, and its
// risk, by its name in PermissionNames.
var permissionText = map[string][2]string{
	PermitPlanBacklogEpics: {
		"Has flai serve start the planner, for the orchestrator, to draft stories for each epic in the backlog that has none, while the plan and orchestrate host actions are on.",
		"The planner runs, and spends, on an epic you may not mean to start yet, and its drafts fill the backlog.",
	},
	PermitPlanBacklogStories: {
		"Has flai serve start the planner, for the orchestrator, on each story in the backlog that lacks touches, a forecast, a cost of delay value, or tasks, while the plan and orchestrate host actions are on; lets the orchestrator answer and resolve the threads that planner opens, and give such a story its first cost of delay inputs when neither it nor its epic has any.",
		"The planner runs, and spends, on every unplanned backlog story, and the orchestrator answers its questions and sets cost of delay inputs, money decisions, without you.",
	},
	PermitSetCostOfDelay: {
		"Lets the orchestrator add or change the cost of delay inputs, revenue per week, penalty per week, and time lost per cycle, of any epic or story that is not done, cancelled, or archived, whether or not it or its epic has inputs already, and nothing else: no value, no removal.",
		"It changes money figures you set without you: the inputs an epic's or a story's cost of delay is worked out from.",
	},
	PermitFinalizeDrafts: {
		"Lets the orchestrator finalize a draft story, as flai edit --no-draft does.",
		"A story the planner drafted becomes one that can be promoted without your having read it.",
	},
	PermitPromoteToReady: {
		"Lets the orchestrator move a story to ready.",
		"Agents may pull, work, and spend on a story you have not chosen to start.",
	},
	PermitOrderReady: {
		"Lets the orchestrator write the order of the ready column by orchestration.policy.",
		"It replaces the order you set on the board, so the next story pulled is the policy's choice, not yours.",
	},
	PermitAnswerThreads: {
		"How the orchestrator answers threads: off leaves them to you, recommend replies with a recommendation for you, and autonomous answers them itself.",
		"With autonomous, agents act on answers you did not give; with recommend, the decision stays yours.",
	},
	PermitConfirmAfter: {
		"How long a recommendation of the orchestrator's on a story's agent's or a planner's thread may await your answer before flai serve confirms it for you; unset or 0, it never does, and it never confirms one marked for you alone. While the delegate host action is on it confirms nothing, since the delegate answers instead.",
		"An agent acts on a recommendation you did not read, and you overrule it afterwards by answering on the thread.",
	},
	PermitAcceptReviews: {
		"Lets the orchestrator accept a story in review, as flai accept does.",
		"Work is merged to the main branch without your review, and a story accepted wrongly has to be undone by hand.",
	},
	PermitPublish: {
		"Lets the orchestrator release and push accepted work, as flai release --pending and flai push do.",
		"A release reaches everyone who pulls or installs the project, and a published release cannot be taken back.",
	},
	PermitEditSubprojects: {
		"Lets the orchestrator add, change, and remove the project's sub-projects, as flai subproject add, set, and remove do, when a story or a thread asks for it.",
		"It changes the list of sub-projects that flai reads for releases, touches, and checks, and adding one creates its folder on the main branch, without your review.",
	},
}

// assistantPermissionText is what each permission lets the operator's
// assistant do when the operator asks for it or a task they gave it needs
// it, and its risk, by its name in AssistantPermissions (S-0970).
var assistantPermissionText = map[string][2]string{
	PermitUseKluster: {
		"Lets the assistant bring the project's kluster up and down, and read and run commands against the namespaces deployed in it, as flai kluster up, down, env, exec, and log do, without asking you each time.",
		"It changes shared infrastructure on this machine: taking the kluster down ends every deployment in it, and a command it runs in a namespace can change or delete what is there.",
	},
	PermitManageDeployments: {
		"Lets the assistant deploy a story or main, run the checks against a deployment, and tear one down, as flai kluster deploy, promote, and teardown and flai checks run do, without asking you each time.",
		"It replaces what is deployed, main's included, and a teardown removes a story's namespace with everything in it.",
	},
	PermitRunScripts: {
		"Lets the assistant run scripts from a file, with a shell or another interpreter such as python3 or node, the project's own and those it writes under the temporary folder, without asking you each time.",
		"A script runs as you, on this machine: flai guard reads the flai and git commands in a shell script, but not what its other commands change, nor any other script.",
	},
	PermitRunCommands: {
		"Lets the assistant run shell commands that change files in any folder on this machine, as installing dependencies, building, and making a folder need, without asking you each time.",
		"A command runs as you: it can overwrite or delete any file you can, in this project or outside it, and no commit keeps what was there.",
	},
	PermitImportProjects: {
		"Lets the assistant clone a repository into a folder below one of this host's import folders, and import a repository there as a flai project, which flai serve then serves, as git clone and flai import do, without asking you each time.",
		"It downloads what the repository holds and writes in it, and an import that commits, with --commit or --formula, runs the repository's own tests as you, on this machine.",
	},
	PermitPublishRepos: {
		"Lets the assistant release and push this project's accepted work, as flai release --pending does while the push host action is on, and push any other repository on this host and add a remote to it, as git push and git remote add do, without asking you each time. It never forces a push or deletes a branch or a tag.",
		"What it publishes reaches any remote your git credentials reach, and everyone who pulls from there, and cannot be taken back. The other repository's own pre-push hook runs as you, on this machine.",
	},
	PermitCommitRepos: {
		"Lets the assistant bring any other repository on this host up to date, and stage, commit, and tag in it, as git fetch, git ls-remote, git switch, a fast-forward git merge or git pull, git add, git commit, and git tag do, without asking you each time. It never does any of them in this project or a story's worktree, forces or prunes a fetch, discards local changes, resets a branch, makes a merge that is not a fast-forward, amends a commit, skips a repository's hooks, or moves or deletes a tag.",
		"A commit runs the other repository's own hooks as you, on this machine, though run_scripts is off, and so do a switch or a checkout, its post-checkout hook, and a merge or a pull, its post-merge hook. A fetch reaches any remote your git credentials reach. What it commits and tags stays on this host until it is pushed, which publish_repos governs.",
	},
	PermitPublishPackages: {
		"Lets the assistant publish the npm package in a folder outside this project, as npm publish does, or the same through pnpm or yarn, without asking you each time. It never takes back or deprecates a published version, changes your npm account or login, or runs npm version.",
		"A published version cannot be used again and reaches everyone who installs the package. It goes out under your npm login. The package's own scripts, such as prepublishOnly, run as you, on this machine, though run_scripts is off.",
	},
	PermitEditDocuments: {
		"Lets the assistant write and create documents under the design and docs folders, and record, accept, and set the topics of decisions, as flai doc save, flai file save, and flai adr do, without asking you each time. It never writes a file under the design folder's workflows, which hold its own permissions and the board, nor the words of a decision already accepted.",
		"flai checks each save and commits it on the main branch at once, where every agent reads it at its next sync and nobody has reviewed it. The conventions every agent works by are among them, and a decision it accepts cannot be edited afterwards.",
	},
	PermitPlanBacklogEpics: {
		"Lets the assistant start the planner on an epic, as flai plan does, without asking you each time.",
		"The planner runs, and spends, on an epic, and its drafts fill the backlog.",
	},
	PermitPlanBacklogStories: {
		"Lets the assistant start the planner on a story, and give a story cost of delay inputs, without asking you each time.",
		"The planner runs, and spends, on a story, and cost of delay inputs are money figures.",
	},
	PermitSetCostOfDelay: {
		"Lets the assistant add or change the cost of delay inputs of an epic or a story, and nothing else of the cost of delay, without asking you each time.",
		"It changes money figures the pull order may be worked out from.",
	},
	PermitFinalizeDrafts: {
		"Lets the assistant finalize a draft story, and create a story that is not a draft, without asking you each time.",
		"A story you have not read in full can then be promoted.",
	},
	PermitPromoteToReady: {
		"Lets the assistant move a story to ready without asking you each time.",
		"Agents may pull, work, and spend on it at once.",
	},
	PermitOrderReady: {
		"Lets the assistant write the order of the ready column by a policy, as flai order --by <policy> --apply does, without asking you each time.",
		"It replaces the order you set on the board.",
	},
}

// assistantPermissionSettings are the settings of the assistant's
// permissions, roles.assistant.permissions.<p> for each of
// AssistantPermissions.
func assistantPermissionSettings() []Setting {
	var out []Setting
	for _, name := range AssistantPermissions {
		out = append(out, Setting{Key: AssistantPermissionKey(name), Kind: KindBoolean, Values: []string{"true", "false"}, Default: "false",
			Meaning: assistantPermissionText[name][0], Risk: assistantPermissionText[name][1],
			get: func(m Manifest) (any, bool) {
				on := m.Roles["assistant"].Permissions.Allows(name)
				return on, on
			}})
	}
	return out
}

// catalog is every setting in the order it is listed to the operator.
var catalog = append(buildCatalog(), assistantPermissionSettings()...)

func buildCatalog() []Setting {
	var out []Setting
	for _, name := range PermissionNames {
		s := Setting{Key: "orchestration.permissions." + name, Kind: KindBoolean, Values: []string{"true", "false"}, Default: "false",
			Meaning: permissionText[name][0], Risk: permissionText[name][1]}
		s.get = func(m Manifest) (any, bool) { on := m.Orchestration.Permissions.Allows(name); return on, on }
		if name == PermitAnswerThreads {
			s.Kind, s.Values, s.Default = KindChoice, AnswerModes, AnswerOff
			s.get = func(m Manifest) (any, bool) { return text(m.Orchestration.Permissions.AnswerThreads) }
		}
		if name == PermitConfirmAfter {
			s.Kind, s.Values, s.Default = KindDuration, nil, ""
			s.get = func(m Manifest) (any, bool) { return text(m.Orchestration.Permissions.ConfirmAfter) }
		}
		out = append(out, s)
	}
	rel := func(m Manifest) Release { return m.Orchestration.Release }
	return append(out,
		Setting{Key: "orchestration.policy", Kind: KindChoice, Values: OrderPolicies, Default: OrderFIFO,
			Meaning: "How the ready column is ordered: cod by cost of delay, wsjf by cost of delay over forecast duration, throughput shortest first, and fifo leaves your order alone.",
			get:     func(m Manifest) (any, bool) { return text(m.Orchestration.Policy) }},
		Setting{Key: "orchestration.release.policy", Kind: KindChoice, Values: ReleasePolicies, Default: ReleaseJudgement,
			Meaning: "When accepted stories not yet released are due a release: judgement leaves it to you, threshold at a value or a count of unreleased work, and theme when every story of an epic or a tag is accepted.",
			get:     func(m Manifest) (any, bool) { return text(rel(m).Policy) }},
		Setting{Key: "orchestration.release.value", Kind: KindNumber,
			Meaning: "Under threshold, the unreleased cost of delay per week, in the project's currency, at which a release is due.",
			get:     func(m Manifest) (any, bool) { return number(rel(m).Value) }},
		Setting{Key: "orchestration.release.count", Kind: KindNumber, Whole: true,
			Meaning: "Under threshold, the number of accepted stories not yet released at which a release is due.",
			get:     func(m Manifest) (any, bool) { return count(rel(m).Count) }},
		Setting{Key: "orchestration.release.epic", Kind: KindText,
			Meaning: "Under theme, the epic, such as E-0001, whose stories, every one accepted, make a release due.",
			get:     func(m Manifest) (any, bool) { return text(rel(m).Epic) }},
		Setting{Key: "orchestration.release.tag", Kind: KindText,
			Meaning: "Under theme, the tag whose stories, every one accepted, make a release due.",
			get:     func(m Manifest) (any, bool) { return text(rel(m).Tag) }},
		Setting{Key: "orchestration.release.whole_epics", Kind: KindBoolean, Values: []string{"true", "false"}, Default: "false",
			Meaning: "Under every policy, holds a release back while a story accepted and not yet released belongs to an epic in neither review nor done.",
			get:     func(m Manifest) (any, bool) { on := rel(m).WholeEpics; return on, on }},
		Setting{Key: "orchestration.coalesce", Kind: KindDuration, Default: durationText(DefaultCoalesce),
			Meaning: "How long after the first event it can act on flai serve starts an orchestrator run, with every event seen meanwhile; more than zero.",
			get:     func(m Manifest) (any, bool) { return text(m.Orchestration.Coalesce) }},
		Setting{Key: "orchestration.run_timeout", Kind: KindDuration, Default: durationText(DefaultRunTimeout),
			Meaning: "How long an orchestrator run may hold before flai serve stops it and logs that it did; more than zero.",
			get:     func(m Manifest) (any, bool) { return text(m.Orchestration.RunTimeout) }},
		Setting{Key: "orchestration.schedule", Kind: KindInterval,
			Meaning: "How often flai serve starts an orchestrator run for a periodic look: minutes, hours, days, or weeks, such as 30m, 2h, 1d, or 1w; unset, it runs only for the events it can act on.",
			get:     func(m Manifest) (any, bool) { return text(m.Orchestration.Schedule) }},
		Setting{Key: "orchestration.quiet_hours", Kind: KindSpan,
			Meaning: "The span of each day, in 24-hour time on the clock of the host flai serve runs on, in which no event and no schedule starts the orchestrator, such as 22:00-07:00; what comes meanwhile waits and starts one run when the span ends, and you may still start it yourself; unset, it runs at any hour.",
			get:     func(m Manifest) (any, bool) { return text(m.Orchestration.QuietHours) }},
		agentEnabledSetting("orchestration.agent", "every run of the orchestrator", func(m Manifest) *Agent { return m.Orchestration.Agent }),
		Setting{Key: "planning.agent", Kind: KindAgent,
			Meaning: "The planner's agent, over the project's: what it sets wins, and what it leaves out is the project's agent's.",
			get:     func(m Manifest) (any, bool) { return agent(m.Planning.Agent) }},
		agentEnabledSetting("planning.agent", "every run of the planner", func(m Manifest) *Agent { return m.Planning.Agent }),
		Setting{Key: "planning.replan", Kind: KindChoice, Values: []string{ReplanNever, ReplanDeterministic, ReplanAgent}, Default: ReplanDeterministic,
			Meaning: "What flai serve does when a story is accepted or cancelled or the pull order changes: never nothing, deterministic plays the board out again and moves forecast deliveries, and agent does that and queues the planner for each story whose delivery moved.",
			get:     func(m Manifest) (any, bool) { return text(m.Planning.Replan) }},
		Setting{Key: "planning.schedule", Kind: KindCron,
			Meaning: "When flai serve runs the planner over the ready column, a five-field cron expression in UTC or daily; unset, there is no schedule.",
			get:     func(m Manifest) (any, bool) { return text(m.Planning.Schedule) }},
		Setting{Key: "planning.hour_rate", Kind: KindNumber,
			Meaning: "What an hour of work costs, in the project's currency, which prices a cost of delay's time lost; unset means unknown, not free.",
			get:     func(m Manifest) (any, bool) { return number(m.Planning.HourRate) }},
		Setting{Key: "planning.cycle", Kind: KindDuration, Default: durationText(DefaultCycle),
			Meaning: "The period a cost of delay's time lost is counted over.",
			get:     func(m Manifest) (any, bool) { return text(m.Planning.Cycle) }},
		Setting{Key: "planning.default_duration", Kind: KindDuration, Default: durationText(DefaultDuration),
			Meaning: "The work a story is forecast to take when there is too little history to forecast it from.",
			get:     func(m Manifest) (any, bool) { return text(m.Planning.DefaultDuration) }},
		Setting{Key: "analysis.agent", Kind: KindAgent,
			Meaning: "The analyzer's agent, over the project's: what it sets wins, and what it leaves out is the project's agent's.",
			get:     func(m Manifest) (any, bool) { return agent(m.Analysis.Agent) }},
		agentEnabledSetting("analysis.agent", "every run of the analyzer", func(m Manifest) *Agent { return m.Analysis.Agent }),
		Setting{Key: "analysis.schedule", Kind: KindCron,
			Meaning: "When flai serve runs the analyzer, a five-field cron expression in UTC or daily; unset, it runs only when you ask.",
			get:     func(m Manifest) (any, bool) { return text(m.Analysis.Schedule) }},
		Setting{Key: "analysis.formula", Kind: KindText,
			Meaning: "The formula, by its name in kebab-case, whose instance flai serve makes each time analysis.schedule comes round, in place of starting the analyzer; one a file under design/workflows/formulas defines, every input with a default; unset, the schedule starts the analyzer.",
			get:     func(m Manifest) (any, bool) { return text(m.Analysis.Formula) }},
		Setting{Key: "digest.agent", Kind: KindAgent,
			Meaning: "The curator's agent, over the project's: what it sets wins, and what it leaves out is the project's agent's.",
			get:     func(m Manifest) (any, bool) { return agent(m.Digest.Agent) }},
		agentEnabledSetting("digest.agent", "every run of the curator", func(m Manifest) *Agent { return m.Digest.Agent }),
		Setting{Key: "digest.schedule", Kind: KindCron,
			Meaning: "When flai serve runs the curator, a five-field cron expression in UTC or daily; unset, it runs only after acceptances and when you ask.",
			get:     func(m Manifest) (any, bool) { return text(m.Digest.Schedule) }},
		Setting{Key: "digest.compact_after", Kind: KindDuration, Default: durationText(DefaultCompactAfter),
			Meaning: "How long an active digest entry may go with no work item, narrative, or thread citing it before the curator compacts it to its title; 0 turns compaction off.",
			get:     func(m Manifest) (any, bool) { return text(m.Digest.CompactAfter) }},
		Setting{Key: "assistant.agent", Kind: KindAgent,
			Meaning: "The operator's assistant's agent, over the project's: what it sets wins, and what it leaves out is the project's agent's.",
			get:     func(m Manifest) (any, bool) { return agent(m.Assistant.Agent) }},
		agentEnabledSetting("assistant.agent", "every turn of the assistant", func(m Manifest) *Agent { return m.Assistant.Agent }),
		Setting{Key: "threads.remind_after", Kind: KindDuration,
			Meaning: "How long a thread may await you before flai serve reminds you of it through the host's channel; unset or 0, there are no reminders.",
			get:     func(m Manifest) (any, bool) { return text(m.Threads.RemindAfter) }},
		Setting{Key: "threads.remind_every", Kind: KindDuration, Default: durationText(DefaultRemindEvery),
			Meaning: "How often flai serve reminds you again of a thread that still awaits you, once threads.remind_after has passed; more than zero.",
			get:     func(m Manifest) (any, bool) { return text(m.Threads.RemindEvery) }},
		Setting{Key: "acceptance.mode", Kind: KindChoice, Values: AcceptanceModes, Default: AcceptLocal,
			Meaning: "How a story in review is accepted: local merges its branch on this machine, as flai accept does, and pull-request merges it through a pull request on the project's forge.",
			get:     func(m Manifest) (any, bool) { return text(m.Acceptance.Mode) }},
		Setting{Key: "acceptance.forge", Kind: KindChoice, Values: Forges, Default: ForgeGitHub,
			Meaning: "The forge pull-request acceptance goes through, reached at the origin remote with the token the host names; unused under local.",
			get:     func(m Manifest) (any, bool) { return text(m.Acceptance.Forge) }},
		Setting{Key: "acceptance.merge_method", Kind: KindChoice, Values: MergeMethods, Default: MergeMerge,
			Meaning: "How the forge merges an accepted pull request: merge with a merge commit, squash into one commit, or rebase the commits onto the base; unused under local.",
			get:     func(m Manifest) (any, bool) { return text(m.Acceptance.MergeMethod) }},
		Setting{Key: "merge_queue.batch_max", Kind: KindNumber, Whole: true, Default: strconv.Itoa(DefaultBatchMax),
			Meaning: "The most enqueued stories flai serve's merge queue takes into one batch, verified together once, a whole number of one or more; the queue runs behind the merge-queue host action, while orchestration.permissions.accept_reviews is on, under local acceptance only.",
			get:     func(m Manifest) (any, bool) { return count(m.MergeQueue.BatchMax) }},
		Setting{Key: "merge_queue.coalesce", Kind: KindDuration, Default: durationText(DefaultMergeQueueCoalesce),
			Meaning: "How long after the first of a batch's stories was enqueued flai serve's merge queue waits for more before it builds a batch of fewer than merge_queue.batch_max, so that stories enqueued close together are verified together; a batch of merge_queue.batch_max starts at once, and 0 builds each batch at once.",
			get:     func(m Manifest) (any, bool) { return text(m.MergeQueue.Coalesce) }},
		Setting{Key: "kluster.config", Kind: KindText,
			Meaning: "The kluster config file, from the repository root, that names the project's local Kubernetes cluster, its provider, and the profile of shared services it installs; setting it adds the kluster: block, and enabling the kluster host action writes kluster.yaml for a project with none.",
			get:     func(m Manifest) (any, bool) { return klusterText(m, func(k *Kluster) string { return k.Config }) }},
		Setting{Key: "kluster.namespace", Kind: KindText,
			Meaning: "The default namespace main deploys into, a DNS label not of a story namespace's form; unset, the manifest's name as a DNS label.",
			get:     func(m Manifest) (any, bool) { return klusterText(m, func(k *Kluster) string { return k.Namespace }) }},
		Setting{Key: "kluster.build", Kind: KindCommand,
			Meaning: "The command that builds the project's images and lists their references in the file FLAI_KLUSTER_IMAGES names, which flai loads into the cluster; unset, nothing is loaded.",
			get:     func(m Manifest) (any, bool) { return klusterCommand(m, func(k *Kluster) []string { return k.Build }) }},
		Setting{Key: "kluster.components", Kind: KindComponents,
			Meaning: "The project's components, in place of kluster.build: each a name, a DNS label, and the command that builds its images and lists their references in the file FLAI_KLUSTER_IMAGES names, run one at a time as the deploy's steps build-<name>, each with its own log; unset, kluster.build builds, or nothing is loaded.",
			get: func(m Manifest) (any, bool) {
				if m.Kluster == nil || len(m.Kluster.Components) == 0 {
					return nil, false
				}
				return m.Kluster.Components, true
			}},
		Setting{Key: "kluster.deploy", Kind: KindCommand,
			Meaning: "The command that deploys a build into the namespace FLAI_KLUSTER_NAMESPACE names; unset, the cluster can come up and go down, and flai deploys nothing.",
			get:     func(m Manifest) (any, bool) { return klusterCommand(m, func(k *Kluster) []string { return k.Deploy }) }},
		Setting{Key: "kluster.teardown", Kind: KindCommand,
			Meaning: "The command that removes what deploy made outside a namespace before flai deletes the namespace; unset, flai deletes only the namespace.",
			get: func(m Manifest) (any, bool) {
				return klusterCommand(m, func(k *Kluster) []string { return k.Teardown })
			}},
		Setting{Key: "kluster.timeout", Kind: KindDuration, Default: durationText(DefaultKlusterTimeout),
			Meaning: "The most one kluster job, a deploy, a teardown, or a promotion, may take; more than zero.",
			get:     func(m Manifest) (any, bool) { return klusterText(m, func(k *Kluster) string { return k.Timeout }) }},
		Setting{Key: "kluster.agent_namespaces", Kind: KindNumber, Whole: true, Default: strconv.Itoa(DefaultKlusterAgentNamespaces),
			Meaning: "The most stories in progress that hold a kluster namespace at once from deploys their agents asked for, a whole number of 0 or more; a request over it is refused naming the stories that hold one, stories in review do not count, and 0 turns deploys before review off.",
			get: func(m Manifest) (any, bool) {
				if m.Kluster == nil {
					return nil, false
				}
				return count(m.Kluster.AgentNamespaces)
			}},
		Setting{Key: "tests", Kind: KindTests,
			Meaning: "The project's test tiers, cheapest first, that flai test runs for the paths each selects: each a name, a command, the paths that select it, the format of its output, and the suite it belongs to, which defaults to its name; unset, one plain tier runs scripts/test.sh when it exists, and [] means none.",
			get: func(m Manifest) (any, bool) {
				if m.Tests == nil {
					return nil, false
				}
				return m.Tests, true
			}},
		Setting{Key: AutoRestartsKey, Kind: KindNumber, Whole: true, prune: 1,
			Meaning: "How many times in a row flai serve restarts a story's agent that ended with its story in progress, on its own, a whole number of 0 or more; 0 turns the restarts off, and unset, the host's agent.auto_restarts applies, else 2 (ADR-0368).",
			get: func(m Manifest) (any, bool) {
				if m.Agent == nil {
					return nil, false
				}
				return count(m.Agent.AutoRestarts)
			}},
		agentEnabledSetting("agent", "every story's agent in the project: flai serve starts none, a ready story stays ready, and a restart from the dashboard is refused", func(m Manifest) *Agent { return m.Agent }),
		roleEnabledSetting(RoleExplore),
		roleEnabledSetting(RoleVerify),
	)
}

// enabledValues are the values an agent block's enabled is listed with.
var enabledValues = []string{"true", "false"}

// agentEnabledSetting is the setting <block>.enabled of the agent block
// whose key is block, as get gives it from a manifest, which turns off what
// off says (ADR-0372 § 4): true, or unset, writes nothing, and false is set.
func agentEnabledSetting(block, off string, get func(Manifest) *Agent) Setting {
	return Setting{Key: block + ".enabled", Kind: KindBoolean, Values: enabledValues, Default: "true", prune: 1, trueUnsets: true,
		Meaning: "Whether " + block + " is on: false turns off " + off + ", keeping its settings for turning it on again; true, or unset, is on, and writes nothing.",
		get:     func(m Manifest) (any, bool) { return enabledOf(get(m).IsEnabled()) }}
}

// roleEnabledSetting is the setting agent.roles.<role>.enabled of the
// project's agent's role (ADR-0372 § 4); an unset that leaves the role, its
// roles, and the agent empty removes them.
func roleEnabledSetting(role string) Setting {
	return Setting{Key: "agent.roles." + role + ".enabled", Kind: KindBoolean, Values: enabledValues, Default: "true", prune: 3, trueUnsets: true,
		Meaning: "Whether the " + role + " sub-agent is on in each story's session: false keeps it from the session, as claude-code denies the session the role's definition, and an adapter without sub-agents has nothing to deny; true, or unset, is on, and writes nothing.",
		get: func(m Manifest) (any, bool) {
			if m.Agent == nil {
				return nil, false
			}
			return enabledOf(m.Agent.Roles[role].IsEnabled())
		}}
}

// enabledOf is an enabled key's value as a setting gives it: false, set,
// for off, and unset for on.
func enabledOf(on bool) (any, bool) {
	if on {
		return nil, false
	}
	return false, true
}

func text(s string) (any, bool) {
	if s == "" {
		return nil, false
	}
	return s, true
}

func number(f *float64) (any, bool) {
	if f == nil {
		return nil, false
	}
	return *f, true
}

func count(c *int) (any, bool) {
	if c == nil {
		return nil, false
	}
	return *c, true
}

// klusterText is a text key of the kluster: block, unset when the manifest
// has no block.
func klusterText(m Manifest, key func(*Kluster) string) (any, bool) {
	if m.Kluster == nil {
		return nil, false
	}
	return text(key(m.Kluster))
}

// klusterCommand is a command of the kluster: block, unset when the
// manifest has no block or the command is empty.
func klusterCommand(m Manifest, key func(*Kluster) []string) (any, bool) {
	if m.Kluster == nil || len(key(m.Kluster)) == 0 {
		return nil, false
	}
	return key(m.Kluster), true
}

func agent(a *Agent) (any, bool) {
	if a.IsZero() {
		return nil, false
	}
	return a, true
}

// durationText is a duration as a manifest writes it: 168h, not 168h0m0s.
func durationText(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}

// Settings are the keys flai manifest set writes, in the order they are
// listed to the operator.
func Settings() []Setting {
	return slices.Clone(catalog)
}

// SettingFor is the setting key names, and whether flai manifest set writes
// it: a key in the catalog, agent.image.layer or agent.image.args.<NAME>
// (S-0839), test_schedules.<tier> (ADR-0391 § 1), roles.<name>.agent for a
// role's kebab-case name (S-0417) and roles.<name>.agent.enabled (ADR-0372
// § 4), roles.<name>.schedule (S-0418), roles.delegate.after and
// roles.delegate.permissions.<class> (ADR-0433), or
// roles.<name>.permissions.<p> (S-0420).
func SettingFor(key string) (Setting, bool) {
	i := slices.IndexFunc(catalog, func(s Setting) bool { return s.Key == key })
	if i >= 0 {
		return catalog[i], true
	}
	if s, ok := agentImageSetting(key); ok {
		return s, true
	}
	if s, ok := testScheduleSetting(key); ok {
		return s, true
	}
	if s, ok := roleAgentSetting(key); ok {
		return s, true
	}
	if s, ok := roleAgentEnabledSetting(key); ok {
		return s, true
	}
	if s, ok := rolePermissionSetting(key); ok {
		return s, true
	}
	if key == delegateAfterKey {
		return delegateAfterSetting(), true
	}
	return roleScheduleSetting(key)
}

// BuiltinRole reports whether name is a built-in role's, the planner's, the
// orchestrator's, the analyzer's, the curator's, or the assistant's, whose
// agent and schedule are its own block's rather than roles.<name>.agent and
// roles.<name>.schedule; the assistant has no schedule.
func BuiltinRole(name string) bool {
	_, ok := builtinAgents[name]
	return ok
}

// The keys of the project's agent image flai manifest set writes, as it
// lists them: the layer, and the pattern of a build argument's.
const (
	agentImageLayerKey = "agent.image.layer"
	agentImageArgsKey  = "agent.image.args.<NAME>"
)

// agentImageSetting is the setting agent.image.layer, or
// agent.image.args.<NAME> for a name of letters, digits, _, and -, and
// whether key is one. Whether the name is a Dockerfile ARG name other than
// BASE, and the value a clean path or one line, is AgentImage's validation's
// to say, after the write; a name with other characters is no setting, since
// it could not be written as one key of agent.image.args.
func agentImageSetting(key string) (Setting, bool) {
	image := func(m Manifest) *AgentImage {
		if m.Agent == nil {
			return nil
		}
		return m.Agent.Image
	}
	if key == agentImageLayerKey {
		return Setting{Key: key, Kind: KindText, prune: 1,
			Meaning: "The Dockerfile, a clean path from the repository root such as " + exampleLayer + ", that flai builds over the harness's image for the project's agents, with the tools its test tiers need; agent.image.args need it, and unset, the agents run in the harness's image.",
			get: func(m Manifest) (any, bool) {
				if i := image(m); i != nil {
					return text(i.Layer)
				}
				return nil, false
			}}, true
	}
	name, ok := strings.CutPrefix(key, "agent.image.args.")
	if !ok || name == "" || strings.Trim(name, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-") != "" {
		return Setting{}, false
	}
	return Setting{Key: key, Kind: KindText, prune: 2,
		Meaning: "The value of the layer's build argument " + name + ", one literal line over the default its ARG gives in the Dockerfile; flai sets " + BaseArg + " itself, and an argument needs agent.image.layer.",
		get: func(m Manifest) (any, bool) {
			if i := image(m); i != nil {
				return text(i.Args[name])
			}
			return nil, false
		}}, true
}

// testScheduleKey is the pattern of the key a manual tier's schedule is set
// under, as flai manifest set lists it.
const testScheduleKey = "test_schedules.<tier>"

// testScheduleSetting is the setting test_schedules.<tier>, for a tier's name
// of letters, digits, _, and -, and whether key is one. Whether the tier is a
// manual one of tests, and the schedule one cron.Parse reads, is TestErrors'
// to say, after the write; a name with other characters is no setting, since
// it could not be written as one key of test_schedules.
func testScheduleSetting(key string) (Setting, bool) {
	name, ok := strings.CutPrefix(key, "test_schedules.")
	if !ok || name == "" || strings.Trim(name, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-") != "" {
		return Setting{}, false
	}
	return Setting{Key: key, Kind: KindCron, prune: 1, emptyUnsets: true,
		Meaning: "When flai serve runs the manual tier " + name + ", flai test " + name + ", while the manual-tests host action is on, as a five-field cron expression in UTC or daily; empty for no schedule, so the tier runs only when it is asked for.",
		get:     func(m Manifest) (any, bool) { v := m.TestSchedules[name]; return v, v != "" }}, true
}

// rolePermissionKey is the pattern of the key a role's permission is set
// under, as flai manifest set lists it.
const rolePermissionKey = "roles.<name>.permissions.<p>"

// rolePermissionText is what each permission lets a role a role file defines
// do, by its name: the calls its file lists under the setting, and what they
// are for. confirm_after is no role's: nothing reads it but the
// orchestrator's (withheldReason).
var rolePermissionText = map[string]string{
	PermitPlanBacklogEpics:   "such as starting the planner on an epic in the backlog",
	PermitPlanBacklogStories: "such as starting the planner on a story, giving a story cost of delay inputs, and settling the threads a story's planner opens",
	PermitSetCostOfDelay:     "such as giving an epic or a story cost of delay inputs",
	PermitFinalizeDrafts:     "such as finalizing a draft, or creating a story that is not one",
	PermitPromoteToReady:     "such as moving an item to ready",
	PermitOrderReady:         "such as writing the order of the ready column by a policy",
	PermitAcceptReviews:      "such as accepting a story in review, or enqueuing it for the merge queue, as itself",
	PermitPublish:            "such as publishing a release",
	PermitEditSubprojects:    "such as changing the manifest's sub-projects",
}

// rolePermissionSetting is the setting roles.<name>.permissions.<p>, for a
// role's name in kebab-case other than the orchestrator's and a permission a
// role file may declare, and whether key is one.
func rolePermissionSetting(key string) (Setting, bool) {
	rest, ok := strings.CutPrefix(key, "roles.")
	if !ok {
		return Setting{}, false
	}
	name, perm, ok := strings.Cut(rest, ".permissions.")
	if !ok || !roleName.MatchString(name) || name == "orchestrator" {
		return Setting{}, false
	}
	if name == DelegateRole {
		return delegateClassSetting(perm)
	}
	if perm == PermitAnswerThreads {
		return Setting{Key: key, Kind: KindChoice, Values: AnswerModes, Default: AnswerOff,
			Meaning: "How the role " + name + ", one a role file defines, may reply on a thread it did not open, with the calls its file lists under this setting: off never, recommend with a recommendation, and autonomous with a recommendation or an answer citing its source.",
			get:     func(m Manifest) (any, bool) { return text(m.Roles[name].Permissions.AnswerThreads) }}, true
	}
	what, ok := rolePermissionText[perm]
	if !ok {
		return Setting{}, false
	}
	return Setting{Key: key, Kind: KindBoolean, Values: []string{"true", "false"}, Default: "false",
		Meaning: "Lets the role " + name + ", one a role file defines, make the calls its file lists under this setting, " + what + "; flai guard reads it at each of the role's calls.",
		get:     func(m Manifest) (any, bool) { on := m.Roles[name].Permissions.Allows(perm); return on, on }}, true
}

// delegateClassSettingKey is the pattern of the key a class of the delegate's
// is set under, as flai manifest set lists it.
const delegateClassSettingKey = delegatePermissionsKey + ".<class>"

// delegateClassSetting is the setting roles.delegate.permissions.<class>, and
// whether name is one of DelegateClasses (ADR-0433 §4): true, or unset, is on
// and writes nothing, and an unset that leaves the blocks above it empty
// removes them, so that turning a class off and on again leaves the manifest
// as it was.
func delegateClassSetting(name string) (Setting, bool) {
	i := slices.IndexFunc(DelegateClasses, func(c DelegateClass) bool { return c.Name == name })
	if i < 0 {
		return Setting{}, false
	}
	covers := DelegateClasses[i].Covers
	return Setting{Key: DelegateClassKey(name), Kind: KindBoolean, Values: enabledValues, Default: "true", prune: 3, trueUnsets: true,
		Meaning: strings.ToUpper(covers[:1]) + covers[1:] + ". Off, the delegate leaves such a thread to you.",
		get:     func(m Manifest) (any, bool) { return enabledOf(m.DelegateDecides(name)) }}, true
}

// withheldReason is why flai manifest set refuses key, a key of the
// strategic blocks or the roles' it does not write for a reason of its own,
// or a provider key ADR-0369 retires, and whether it is one.
func withheldReason(key string) (string, bool) {
	if reason, ok := withheld[key]; ok {
		return reason, true
	}
	if key == "providers" || strings.HasPrefix(key, "providers.") || key == "agent.provider" || strings.HasSuffix(key, ".agent.provider") {
		return "is retired (ADR-0369): a harness carries its own provider; set the gateway on the harness with " + HarnessAdvice("", Provider{}) + ", and leave this key out", true
	}
	if perm, ok := strings.CutPrefix(key, "orchestration.permissions."); ok && isDelegateClass(perm) {
		return classElsewhere(perm), true
	}
	rest, ok := strings.CutPrefix(key, "roles.")
	if !ok {
		return "", false
	}
	if name, ok := strings.CutSuffix(rest, ".after"); ok && roleName.MatchString(name) {
		return "is not read: it is for the delegate alone; set " + delegateAfterKey + " instead", true
	}
	name, perm, ok := strings.Cut(rest, ".permissions.")
	switch {
	case ok && name == DelegateRole:
		return noDelegateClass(), true
	case ok && roleName.MatchString(name) && isDelegateClass(perm):
		return classElsewhere(perm), true
	case !ok || !slices.Contains(PermissionNames, perm):
		return "", false
	case name == "orchestrator":
		return "is not read: the orchestrator's permissions are orchestration.permissions; set orchestration.permissions." + perm + " instead", true
	case perm == PermitConfirmAfter:
		return "is not read for a role a role file defines: flai serve confirms only the orchestrator's recommendations, after orchestration.permissions.confirm_after", true
	}
	return "", false
}

// roleAgentKey is the pattern of the key a role's agent is set under, as
// flai manifest set lists it.
const roleAgentKey = "roles.<name>.agent"

// roleAgentSetting is the setting roles.<name>.agent, for a role's name in
// kebab-case, and whether key is one.
func roleAgentSetting(key string) (Setting, bool) {
	rest, ok := strings.CutPrefix(key, "roles.")
	if !ok {
		return Setting{}, false
	}
	name, ok := strings.CutSuffix(rest, ".agent")
	if !ok || !roleName.MatchString(name) {
		return Setting{}, false
	}
	return Setting{Key: key, Kind: KindAgent,
		Meaning: "The agent of the role " + name + ", one a role file defines, over the project's: what it sets wins, and what it leaves out is the project's agent's.",
		get:     func(m Manifest) (any, bool) { return agent(m.Roles[name].Agent) }}, true
}

// roleAgentEnabledKey is the pattern of the key a role's agent is turned off
// under, as flai manifest set lists it.
const roleAgentEnabledKey = roleAgentKey + ".enabled"

// roleAgentEnabledSetting is the setting roles.<name>.agent.enabled, for a
// role's name in kebab-case, and whether key is one. A built-in role's is
// refused by RoleErrors after the write, as its roles.<name>.agent is.
func roleAgentEnabledSetting(key string) (Setting, bool) {
	rest, ok := strings.CutPrefix(key, "roles.")
	if !ok {
		return Setting{}, false
	}
	name, ok := strings.CutSuffix(rest, ".agent.enabled")
	if !ok || !roleName.MatchString(name) {
		return Setting{}, false
	}
	s := agentEnabledSetting("roles."+name+".agent", "every run of the role "+name+", one a role file defines", func(m Manifest) *Agent { return m.Roles[name].Agent })
	return s, true
}

// roleScheduleKey is the pattern of the key a role's schedule is set under,
// as flai manifest set lists it.
const roleScheduleKey = "roles.<name>.schedule"

// roleScheduleSetting is the setting roles.<name>.schedule, for a role's
// name in kebab-case, and whether key is one. The delegate's has a default.
func roleScheduleSetting(key string) (Setting, bool) {
	rest, ok := strings.CutPrefix(key, "roles.")
	if !ok {
		return Setting{}, false
	}
	name, ok := strings.CutSuffix(rest, ".schedule")
	if !ok || !roleName.MatchString(name) {
		return Setting{}, false
	}
	s := Setting{Key: key, Kind: KindCron,
		Meaning: "When the role " + name + ", one a role file defines, is started on its schedule, as a five-field cron expression in UTC or daily, when its file's trigger names this setting; empty for no schedule.",
		get:     func(m Manifest) (any, bool) { v := m.Roles[name].Schedule; return v, v != "" }}
	if name == DelegateRole {
		s.Default = DefaultDelegateSchedule
		s.Meaning = "When the delegate is started on its schedule, for the threads that await you and that no event started it for, as a five-field cron expression in UTC or daily; unset, every hour, on the hour."
	}
	return s, true
}

// delegateAfterSetting is the setting roles.delegate.after.
func delegateAfterSetting() Setting {
	return Setting{Key: delegateAfterKey, Kind: KindDuration, Default: durationText(DefaultDelegateAfter),
		Meaning: "How long a thread that awaits you waits for the orchestrator's recommendation before the delegate takes it without one, while the orchestrator may answer threads; 0 means no wait.",
		get:     func(m Manifest) (any, bool) { return text(m.Roles[DelegateRole].After) }}
}

// SettingValues are the settings with their values in m, in catalog order.
func (m Manifest) SettingValues() []SettingValue {
	out := make([]SettingValue, len(catalog))
	for i, s := range catalog {
		out[i] = m.valueOf(s)
	}
	return out
}

// valueOf is s with its value in m.
func (m Manifest) valueOf(s Setting) SettingValue {
	v, set := s.get(m)
	if !set {
		v = nil
	}
	return SettingValue{Setting: s, Value: v, Set: set}
}

// RoleSettingValues are the settings flai manifest set writes for the role
// name, one a role file defines, with their values in m (S-0420):
// roles.<name>.agent; then each of schedules, the manifest settings its
// file's schedule triggers name, roles.<name>.schedule or one a built-in
// role's schedule is shared from; then, for the delegate alone,
// roles.delegate.after and each of its classes,
// roles.delegate.permissions.<class>, in the order of DelegateClasses
// (ADR-0433); then, for any other, roles.<name>.permissions.<p> for each
// of permissions, those its file declares. A key named twice is listed once,
// and one flai manifest set does not write is left out. None for a built-in
// role, whose settings are its own block's, in SettingValues.
func (m Manifest) RoleSettingValues(name string, schedules, permissions []string) []SettingValue {
	if BuiltinRole(name) || !roleName.MatchString(name) {
		return nil
	}
	keys := []string{"roles." + name + ".agent"}
	keys = append(keys, schedules...)
	if name == DelegateRole {
		keys = append(keys, delegateAfterKey)
		permissions = DelegateClassNames()
	}
	for _, p := range permissions {
		keys = append(keys, "roles."+name+".permissions."+p)
	}
	var out []SettingValue
	seen := map[string]bool{}
	for _, k := range keys {
		s, ok := SettingFor(k)
		if !ok || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, m.valueOf(s))
	}
	return out
}

// Assignment is a value to write to a setting, as given on the command
// line: a boolean, a choice, a number, a duration, or a cron expression as
// written, or an agent or a list of test tiers as JSON.
type Assignment struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Problem is a refused setting: the field and the reason.
type Problem struct {
	// Field is the dotted key the problem is with, such as
	// orchestration.release.value.
	Field string `json:"field"`
	// Reason says what is wrong and what to write instead.
	Reason string `json:"reason"`
}

// String is the problem as a refusal prints it: field: reason.
func (p Problem) String() string {
	if p.Field == "" {
		return p.Reason
	}
	return p.Field + ": " + p.Reason
}

// RefusedError is an edit of the settings refused, with each problem; the
// manifest is left as it was.
type RefusedError struct {
	Problems []Problem
}

// Error lists the problems, field: reason, separated by semicolons.
func (e *RefusedError) Error() string {
	parts := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		parts[i] = p.String()
	}
	return strings.Join(parts, "; ")
}

// WriteSettings writes the assignments and removes the unset keys in the
// manifest at path, as EditSettings does; on a refusal it writes nothing.
func WriteSettings(path string, set []Assignment, unset []string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	out, err := EditSettings(data, set, unset)
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}

// EditSettings is the manifest data with each assignment written into its
// block and each unset key removed, so that its default applies; every other
// line, the order of the keys, and the comments are kept, those of each item
// of a list it writes with that item (S-0931), and those of each key of an
// agent and each argument of a command with it (S-0939). It refuses with a
// *RefusedError, naming each field and why, a key outside the catalog, a
// value not of the key's kind, and any problem the manifest as it would be
// has, which flai check would report.
func EditSettings(data []byte, set []Assignment, unset []string) ([]byte, error) {
	if len(set) == 0 && len(unset) == 0 {
		return nil, errors.New("nothing to change: give key=value to set or a key to unset, such as planning.replan=agent")
	}
	writes, problems := parseEdits(set, unset)
	if len(problems) > 0 {
		return nil, &RefusedError{Problems: problems}
	}
	lines := strings.Split(string(data), "\n")
	for _, w := range writes {
		var p *Problem
		if w.unset {
			lines, p = removeKey(lines, strings.Split(w.setting.Key, "."), w.setting.prune, w.setting.valueEnd)
		} else {
			lines, p = setKey(lines, strings.Split(w.setting.Key, "."), w.render, w.setting.valueEnd)
		}
		if p != nil {
			problems = append(problems, *p)
		}
	}
	if len(problems) > 0 {
		return nil, &RefusedError{Problems: problems}
	}
	out := []byte(strings.Join(lines, "\n"))
	var m Manifest
	if err := yaml.Unmarshal(out, &m); err != nil {
		return nil, fmt.Errorf("cannot read system-flow.yaml as it would be after the change: %w; fix its YAML by hand, then run this again", err)
	}
	if problems := m.settingsProblems(); len(problems) > 0 {
		return nil, &RefusedError{Problems: problems}
	}
	if err := readsBack(out, m, writes); err != nil {
		return nil, err
	}
	return out, nil
}

// SetComponents writes the components key of the sub-project named project
// in the manifest at path, as EditComponents does, checking setup against
// the files of the folder the manifest is in; on a refusal it writes
// nothing.
func SetComponents(path, project string, c *Components) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	out, err := EditComponents(data, os.DirFS(filepath.Dir(path)), project, c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}

// EditComponents is the manifest data with the components key of the
// sub-project named project replaced, whole, by c, or removed when c is nil
// so that the defaults apply (S-0437); every other line, the order of the
// keys, and the comments are kept, those of each field of c with it (S-0939). It refuses a sub-project the manifest does
// not name, a c that sets nothing, and an entry laid out in a way it cannot
// edit; and, with a *RefusedError naming each field and why, any problem
// ComponentErrors finds in the manifest as it would be, checking setup
// against fsys, the repository root, unless fsys is nil.
func EditComponents(data []byte, fsys fs.FS, project string, c *Components) ([]byte, error) {
	if c != nil && len(c.Include) == 0 && len(c.Exclude) == 0 && c.Setup == "" {
		return nil, fmt.Errorf("nothing to set for sub-project %q's components: give include, exclude, or setup, or unset the key for its defaults", project)
	}
	var before Manifest
	if err := yaml.Unmarshal(data, &before); err != nil {
		return nil, fmt.Errorf("cannot read system-flow.yaml to write sub-project %q's components: %w; fix its YAML by hand, then run this again", project, err)
	}
	idx := slices.IndexFunc(before.Projects, func(p Project) bool { return p.Name == project })
	if idx < 0 {
		return nil, noProject(before, project)
	}
	lines, err := componentsLines(strings.Split(string(data), "\n"), idx, project, c)
	if err != nil {
		return nil, err
	}
	out := []byte(strings.Join(lines, "\n"))
	var after Manifest
	if err := yaml.Unmarshal(out, &after); err != nil || !componentsReadBack(before, after, idx, c) {
		return nil, fmt.Errorf("cannot write sub-project %q's components so that system-flow.yaml reads them back as given; the file is left as it was: edit the key by hand", project)
	}
	if msgs := after.ComponentErrors(fsys); len(msgs) > 0 {
		problems := make([]Problem, len(msgs))
		for i, msg := range msgs {
			problems[i] = splitProblem(msg)
		}
		return nil, &RefusedError{Problems: problems}
	}
	return out, nil
}

// componentsLines are the manifest's lines with the components key of the
// idx-th entry of projects, named project, written from c, or removed when c
// is nil: replaced where it is, keeping its comments, or added after the
// entry's last line.
func componentsLines(lines []string, idx int, project string, c *Components) ([]string, error) {
	cannot := func(why string) error {
		return fmt.Errorf("cannot write sub-project %q's components: %s; edit the key by hand, or write it that way and run this again", project, why)
	}
	e, why := locateProjects(lines).entry(lines, idx)
	if why != "" {
		return nil, cannot(why)
	}
	key, onHead := e.find(lines, "components")
	if onHead {
		return nil, cannot("its entry under projects begins with components; move name to its first line")
	}
	if c == nil {
		if key.at < 0 {
			return lines, nil
		}
		return slices.Delete(slices.Clone(lines), key.at, key.end), nil
	}
	if key.at >= 0 {
		return slices.Concat(lines[:key.at], componentsBlock(e.keyIn, lines[key.at:key.end], c), lines[key.end:]), nil
	}
	at := contentEnd(lines, e.from, e.to)
	return slices.Concat(lines[:at], componentsBlock(e.keyIn, nil, c), lines[at:]), nil
}

// componentsBlock is the lines of a components key at the indent in, keeping
// the comments of the lines old it replaces, as mapLines does.
func componentsBlock(in string, old []string, c *Components) []string {
	fields := []mapField{}
	if len(c.Include) > 0 {
		fields = append(fields, mapField{key: "include", value: flowList(c.Include)})
	}
	if len(c.Exclude) > 0 {
		fields = append(fields, mapField{key: "exclude", value: flowList(c.Exclude)})
	}
	if c.Setup != "" {
		fields = append(fields, mapField{key: "setup", value: yamlScalar(c.Setup)})
	}
	return mapLines(mapField{key: "components", fields: fields}, in, old)
}

// componentsReadBack reports whether after, the manifest as written, has
// the sub-projects before has, in the same order with the same names and
// components, but the idx-th, whose components are c.
func componentsReadBack(before, after Manifest, idx int, c *Components) bool {
	if len(after.Projects) != len(before.Projects) {
		return false
	}
	for i, p := range after.Projects {
		want := before.Projects[i].Components
		if i == idx {
			want = c
		}
		if p.Name != before.Projects[i].Name || !sameComponents(p.Components, want) {
			return false
		}
	}
	return true
}

// sameComponents reports whether two components keys say the same, a list
// absent and one empty alike.
func sameComponents(a, b *Components) bool {
	if a == nil || b == nil {
		return a == b
	}
	return slices.Equal(a.Include, b.Include) && slices.Equal(a.Exclude, b.Exclude) && a.Setup == b.Setup
}

// write is one key to set or remove.
type write struct {
	setting Setting
	unset   bool
	// want is the value the key reads back as once written.
	want any
	// render is the key's lines at an indent, given the lines it replaces.
	render func(indent string, old []string) []string
}

// parseEdits checks each key is in the catalog, given once, and each value
// of its key's kind.
func parseEdits(set []Assignment, unset []string) ([]write, []Problem) {
	var writes []write
	var problems []Problem
	seen := map[string]bool{}
	lookup := func(key string) (Setting, bool) {
		key = strings.TrimSpace(key)
		s, ok := SettingFor(key)
		switch {
		case !ok:
			reason, held := withheldReason(key)
			if !held {
				reason = "is not a setting flai manifest set writes; write one of " + strings.Join(settingKeys(), ", ")
			}
			problems = append(problems, Problem{Field: key, Reason: reason})
		case seen[key]:
			problems = append(problems, Problem{Field: key, Reason: "is given more than once; set or unset it once"})
			ok = false
		}
		seen[key] = true
		return s, ok
	}
	for _, a := range set {
		s, ok := lookup(a.Key)
		if !ok {
			continue
		}
		w, reason := s.parse(a.Value)
		if reason != "" {
			problems = append(problems, Problem{Field: s.Key, Reason: reason})
			continue
		}
		writes = append(writes, w)
	}
	for _, k := range unset {
		if s, ok := lookup(k); ok {
			writes = append(writes, write{setting: s, unset: true})
		}
	}
	return writes, problems
}

func settingKeys() []string {
	keys := make([]string, len(catalog), len(catalog)+8)
	for i, s := range catalog {
		keys[i] = s.Key
	}
	return append(keys, agentImageLayerKey, agentImageArgsKey+" (<NAME> a Dockerfile ARG name such as GO_VERSION)", testScheduleKey+" (<tier> a manual tier's name)", delegateAfterKey, delegateClassSettingKey+" (<class> one of "+strings.Join(DelegateClassNames(), ", ")+")", roleAgentEnabledKey, rolePermissionKey+" (<p> a permission the role's file declares)", roleAgentKey+" (<name> a role's name in kebab-case)", roleScheduleKey)
}

// classesToChoose ends the refusal of a value for one of the delegate's
// classes with the classes there are, and is "" for any other setting.
func (s Setting) classesToChoose() string {
	if !slices.ContainsFunc(DelegateClasses, func(c DelegateClass) bool { return DelegateClassKey(c.Name) == s.Key }) {
		return ""
	}
	return delegateClassesAre()
}

// parse reads a value given for the setting, or says why it is not one of
// its kind. Whether the value is allowed is the manifest's validation's to
// say, after the write.
func (s Setting) parse(value string) (write, string) {
	v := strings.TrimSpace(value)
	w := write{setting: s}
	if v == "" {
		if s.emptyUnsets {
			w.unset = true
			return w, ""
		}
		return w, "is empty; give a value, or unset it for its default" + s.classesToChoose()
	}
	if strings.ContainsAny(v, "\n\r\x00") {
		return w, "spans lines; a value is one line"
	}
	scalar := func(text string, want any) (write, string) {
		w.want = want
		w.render = func(indent string, old []string) []string {
			return []string{keyLine(indent, s.leaf(), text, oldLine(old))}
		}
		return w, ""
	}
	switch s.Kind {
	case KindBoolean:
		if v != "true" && v != "false" {
			return w, fmt.Sprintf("%q is not true or false", v) + s.classesToChoose()
		}
		if v == "true" && s.trueUnsets {
			w.unset = true
			return w, ""
		}
		return scalar(v, v == "true")
	case KindNumber:
		if s.Whole {
			n, err := strconv.Atoi(v)
			if err != nil {
				return w, fmt.Sprintf("%q is not a whole number; write one such as 5", v)
			}
			return scalar(strconv.Itoa(n), n)
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return w, fmt.Sprintf("%q is not a number; write one such as 500 or 95.5", v)
		}
		return scalar(strconv.FormatFloat(f, 'f', -1, 64), f)
	case KindAgent:
		var a Agent
		if err := yaml.UnmarshalWithOptions([]byte(v), &a, yaml.Strict()); err != nil {
			return w, fmt.Sprintf("is not an agent: %s; write one as JSON, such as {\"harness\":\"claude-code\",\"model\":\"claude-sonnet-5\",\"config\":{\"effort\":\"medium\"}}", firstLine(err.Error()))
		}
		if a.Provider != "" {
			return w, fmt.Sprintf("names provider %q, which ADR-0369 retires: a harness carries its own provider; set the gateway on the harness with %s, and leave provider out", a.Provider, HarnessAdvice(a.Harness, Provider{}))
		}
		if a.IsZero() {
			w.unset = true
			return w, ""
		}
		w.want = &a
		w.render = func(indent string, old []string) []string {
			return mapLines(mapField{key: s.leaf(), fields: agentFields(&a)}, indent, old)
		}
		return w, ""
	case KindTests:
		const example = `such as [{"name":"test","command":["scripts/test.sh"],"paths":["**"]}], or [] for none`
		if !strings.HasPrefix(v, "[") {
			return w, "is not a list of test tiers; write one as JSON, " + example
		}
		tiers := []TestTier{}
		if err := yaml.UnmarshalWithOptions([]byte(v), &tiers, yaml.Strict()); err != nil {
			return w, fmt.Sprintf("is not a list of test tiers: %s; write one as JSON, %s", firstLine(err.Error()), example)
		}
		if tiers == nil {
			tiers = []TestTier{}
		}
		w.want = tiers
		w.render = func(indent string, old []string) []string { return testsLines(tiers, indent, s.leaf(), old) }
		return w, ""
	case KindCommand:
		example := fmt.Sprintf(`the program, then its arguments, as JSON, such as ["scripts/kluster-%s.sh"], or [] to unset it`, s.leaf())
		if !strings.HasPrefix(v, "[") {
			return w, "is not an argument list; write " + example
		}
		var args []string
		if err := yaml.UnmarshalWithOptions([]byte(v), &args, yaml.Strict()); err != nil {
			return w, fmt.Sprintf("is not an argument list: %s; write %s", firstLine(err.Error()), example)
		}
		if len(args) == 0 {
			w.unset = true
			return w, ""
		}
		for i, a := range args {
			if strings.ContainsAny(a, "\n\r\x00") {
				return w, fmt.Sprintf("argument %d spans lines; write each argument on one line", i+1)
			}
		}
		if strings.TrimSpace(args[0]) == "" {
			return w, "has no program first; write " + example
		}
		w.want = args
		w.render = func(indent string, old []string) []string {
			return commandLines(args, indent, s.leaf(), old)
		}
		return w, ""
	case KindComponents:
		const example = `such as [{"name":"api","build":["scripts/build.sh","api"]}], or [] to unset it`
		if !strings.HasPrefix(v, "[") {
			return w, "is not a list of components; write one as JSON, " + example
		}
		var components []KlusterComponent
		if err := yaml.UnmarshalWithOptions([]byte(v), &components, yaml.Strict()); err != nil {
			return w, fmt.Sprintf("is not a list of components: %s; write one as JSON, %s", firstLine(err.Error()), example)
		}
		if len(components) == 0 {
			w.unset = true
			return w, ""
		}
		for i, c := range components {
			for j, a := range append([]string{c.Name}, c.Build...) {
				if strings.ContainsAny(a, "\n\r\x00") {
					if j == 0 {
						return w, fmt.Sprintf("component %d's name spans lines; write it on one line", i+1)
					}
					return w, fmt.Sprintf("component %d's argument %d spans lines; write each argument on one line", i+1, j)
				}
			}
		}
		w.want = components
		w.render = func(indent string, old []string) []string {
			return componentLines(components, indent, s.leaf(), old)
		}
		return w, ""
	}
	return scalar(settingScalar(v), v)
}

// componentLines are the lines of the kluster: block's components under key
// at indent, one component an item, keeping the comments of the lines they
// replace, as listLines does.
func componentLines(components []KlusterComponent, indent, key string, old []string) []string {
	entries := make([]listEntry, len(components))
	for i, c := range components {
		entries[i] = listEntry{name: c.Name, fields: []mapField{{key: "name", value: yamlScalar(c.Name)}, {key: "build", value: flowList(c.Build)}}}
	}
	return listLines(entries, indent, key, old)
}

// sameComponentList reports whether two lists of the kluster: block's
// components say the same, a list absent and one empty alike.
func sameComponentList(a, b []KlusterComponent) bool {
	return slices.EqualFunc(a, b, func(x, y KlusterComponent) bool {
		return x.Name == y.Name && slices.Equal(x.Build, y.Build)
	})
}

// testsLines are the lines of a list of test tiers under key at indent, one
// tier an item, keeping the comments of the lines they replace, as listLines
// does.
func testsLines(tiers []TestTier, indent, key string, old []string) []string {
	entries := make([]listEntry, len(tiers))
	for i, t := range tiers {
		entries[i] = listEntry{name: t.Name, fields: tierFields(t)}
	}
	return listLines(entries, indent, key, old)
}

// tierFields are the fields a test tier sets, as its item writes them.
func tierFields(t TestTier) []mapField {
	fields := []mapField{{key: "name", value: yamlScalar(t.Name)}, {key: "command", value: flowList(t.Command)}}
	text := func(key, value string) {
		if value != "" {
			fields = append(fields, mapField{key: key, value: yamlScalar(value)})
		}
	}
	list := func(key string, values []string) {
		if len(values) > 0 {
			fields = append(fields, mapField{key: key, value: flowList(values)})
		}
	}
	flag := func(key string, on bool) {
		if on {
			fields = append(fields, mapField{key: key, value: "true"})
		}
	}
	text("dir", t.Dir)
	list("paths", t.Paths)
	text("format", t.Format)
	text("suite", t.Suite)
	flag("all_only", t.AllOnly)
	list("all_command", t.AllCommand)
	list("fix_command", t.FixCommand)
	list("covers", t.Covers)
	flag("queue", t.Queue)
	flag("manual", t.Manual)
	list("when", t.When)
	flag("parallel", t.Parallel)
	return fields
}

// flowList is a list of strings on one line, each plain or double-quoted as
// yamlScalar says.
func flowList(items []string) string {
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = yamlScalar(s)
	}
	return "[" + strings.Join(out, ", ") + "]"
}

// sameTiers reports whether two lists of test tiers say the same, a list
// absent and one empty alike.
func sameTiers(a, b []TestTier) bool {
	return slices.EqualFunc(a, b, func(x, y TestTier) bool {
		return x.Name == y.Name && x.Dir == y.Dir && x.Format == y.Format && x.Suite == y.Suite && x.AllOnly == y.AllOnly && x.Queue == y.Queue && x.Manual == y.Manual && x.Parallel == y.Parallel &&
			slices.Equal(x.Command, y.Command) && slices.Equal(x.Paths, y.Paths) && slices.Equal(x.AllCommand, y.AllCommand) &&
			slices.Equal(x.FixCommand, y.FixCommand) && slices.Equal(x.Covers, y.Covers) && slices.Equal(x.When, y.When)
	})
}

// valueEnd is the line after the last line of the setting's value, its key at
// sp: a list of tiers or components takes in the comments below its last item.
func (s Setting) valueEnd(lines []string, sp span) int {
	if s.Kind == KindTests || s.Kind == KindComponents {
		return listEnd(lines, sp)
	}
	return sp.end
}

// leaf is the last part of the setting's key, as its block writes it.
func (s Setting) leaf() string {
	return s.Key[strings.LastIndex(s.Key, ".")+1:]
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return line
}

// settingScalar is a string written plain when it reads back as the same
// string, such as 168h or daily, and double-quoted otherwise, as a word
// another YAML reader takes for a boolean, such as off, is.
func settingScalar(s string) string {
	q := yamlScalar(s)
	if !strings.HasPrefix(q, `"`) || plainValue.MatchString(s) {
		return q
	}
	var doc map[string]any
	if !strings.ContainsAny(s, `#:"'{}[],&*!|>%@`+"`") && yaml.Unmarshal([]byte("v: "+s), &doc) == nil {
		if got, ok := doc["v"].(string); ok && got == s {
			return s
		}
	}
	return strconv.Quote(s)
}

// keyLine is key: value at indent, keeping the comment of the line it
// replaces in the column it was in when there is room.
func keyLine(indent, key, value, old string) string {
	line := indent + key + ": " + value
	if old == "" {
		return line
	}
	rest, _ := keyRest(old, key)
	_, comment := splitComment(rest)
	if comment == "" {
		return line
	}
	old = strings.TrimRight(old, " \t")
	if col := len(old) - len(comment); col > len(line) {
		return line + strings.Repeat(" ", col-len(line)) + comment
	}
	return line + " " + comment
}

// settingsProblems are what flai check reports of the manifest, as fields
// and reasons.
func (m Manifest) settingsProblems() []Problem {
	var msgs []string
	msgs = append(msgs, m.Agent.Problems()...)
	if _, err := m.Issues.StoryAfterDuration(); err != nil {
		msgs = append(msgs, err.Error())
	}
	msgs = append(msgs, m.Planning.Errors()...)
	msgs = append(msgs, m.Orchestration.Errors()...)
	msgs = append(msgs, m.RoleErrors()...)
	msgs = append(msgs, m.Analysis.Errors()...)
	msgs = append(msgs, m.Digest.Errors()...)
	msgs = append(msgs, m.Assistant.Agent.problems("assistant.agent")...)
	msgs = append(msgs, m.Threads.Errors()...)
	msgs = append(msgs, m.Acceptance.Errors()...)
	msgs = append(msgs, m.MergeQueue.Errors()...)
	msgs = append(msgs, m.TestErrors()...)
	msgs = append(msgs, m.KlusterErrors(nil)...)
	msgs = append(msgs, m.ProjectErrors(nil)...)
	msgs = append(msgs, m.ComponentErrors(nil)...)
	msgs = append(msgs, m.InstallErrors()...)
	for _, e := range m.Claims.Errors() {
		msgs = append(msgs, e.Error())
	}
	out := make([]Problem, len(msgs))
	for i, msg := range msgs {
		out[i] = splitProblem(msg)
	}
	return out
}

// splitProblem is a sentence of the manifest's validation as a field and a
// reason: each begins with the key it is about, such as planning.cycle "0s"
// is not ..., or tests[1].format "junit" is not ....
func splitProblem(msg string) Problem {
	field, reason, ok := strings.Cut(msg, " ")
	if !ok || strings.Trim(field, "abcdefghijklmnopqrstuvwxyz_.[]0123456789-") != "" {
		return Problem{Reason: msg}
	}
	return Problem{Field: field, Reason: reason}
}

// readsBack checks each key written reads back as what was meant, so that a
// manifest laid out in a way the edit does not understand is refused rather
// than written wrong.
func readsBack(data []byte, m Manifest, writes []write) error {
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("cannot read system-flow.yaml as it would be after the change: %w; fix its YAML by hand, then run this again", err)
	}
	for _, w := range writes {
		_, present := lookupPath(raw, strings.Split(w.setting.Key, "."))
		got, _ := w.setting.get(m)
		ok := present != w.unset
		switch want := w.want.(type) {
		case nil:
		case *Agent:
			a, _ := got.(*Agent)
			ok = ok && a.Same(want)
		case []TestTier:
			tiers, _ := got.([]TestTier)
			ok = ok && sameTiers(tiers, want)
		case []KlusterComponent:
			components, _ := got.([]KlusterComponent)
			ok = ok && sameComponentList(components, want)
		case []string:
			args, _ := got.([]string)
			ok = ok && slices.Equal(args, want)
		default:
			ok = ok && got == want
		}
		if !ok {
			return fmt.Errorf("cannot write %s so that system-flow.yaml reads it back as given; the file is left as it was: edit the key by hand", w.setting.Key)
		}
	}
	return nil
}

// lookupPath is the value at the dotted path in a YAML document read
// generically, and whether it is there.
func lookupPath(doc map[string]any, path []string) (any, bool) {
	var cur any = doc
	for _, k := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		if cur, ok = m[k]; !ok {
			return nil, false
		}
	}
	return cur, true
}

// span is where a key is among a manifest's lines: its key line, and the
// line after the last line of its value.
type span struct {
	at, end int
}

// findKey is where key is among the keys of the mapping in lines[from:to],
// its at -1 when it is not there, and the indent of the mapping's keys: that
// of its first content line, or none at the top of the file.
func findKey(lines []string, from, to int, key string) (span, string) {
	child := ""
	for i := from; i < to; i++ {
		if !isContent(lines[i]) {
			continue
		}
		in := indent(lines[i])
		if child == "" && from > 0 {
			child = in
		}
		if in != child {
			continue
		}
		if _, ok := keyRest(lines[i], key); ok {
			return span{at: i, end: valueEnd(lines, i, to)}, child
		}
	}
	return span{at: -1}, child
}

// valueEnd is the line after the last content line of the value of the key
// at line at: the lines below it indented deeper, and, when nothing follows
// the key on its line, the list items at its own indent, as a list under a
// top-level key is often written; up to to. Comments after that last line
// belong to what follows.
func valueEnd(lines []string, at, to int) int {
	end := at + 1
	keyIn := len(indent(lines[at]))
	t := strings.TrimSpace(lines[at])
	_, rest, _ := strings.Cut(t, ":")
	value, _ := splitComment(rest)
	items := value == "" && !strings.HasPrefix(t, "-")
	for i := at + 1; i < to; i++ {
		if !isContent(lines[i]) {
			continue
		}
		in, l := len(indent(lines[i])), strings.TrimSpace(lines[i])
		item := l == "-" || strings.HasPrefix(l, "- ")
		if in < keyIn || in == keyIn && (!items || !item) {
			break
		}
		end = i + 1
	}
	return end
}

// contentEnd is the line after the last content line in lines[from:to], or
// from when there is none.
func contentEnd(lines []string, from, to int) int {
	end := from
	for i := from; i < to; i++ {
		if isContent(lines[i]) {
			end = i + 1
		}
	}
	return end
}

// setKey is lines with the key at path written by render: its lines
// replaced where it is, up to the line end gives, or added at the end of
// its block, adding the blocks above it that are missing.
func setKey(lines []string, path []string, render func(indent string, old []string) []string, end func([]string, span) int) ([]string, *Problem) {
	from, to, parentIndent := 0, len(lines), ""
	for depth, k := range path {
		sp, child := findKey(lines, from, to, k)
		if depth > 0 && child == "" {
			child = parentIndent + "  "
		}
		if sp.at < 0 {
			at := contentEnd(lines, from, to)
			var add []string
			for _, p := range path[depth : len(path)-1] {
				add = append(add, child+p+":")
				child += "  "
			}
			add = append(add, render(child, nil)...)
			return slices.Concat(lines[:at], add, lines[at:]), nil
		}
		if depth == len(path)-1 {
			stop := end(lines, sp)
			return slices.Concat(lines[:sp.at], render(child, lines[sp.at:stop]), lines[stop:]), nil
		}
		rest, _ := keyRest(lines[sp.at], k)
		if value, _ := splitComment(rest); value != "" {
			field := strings.Join(path[:depth+1], ".")
			return nil, &Problem{Field: field, Reason: fmt.Sprintf("is written on one line (%s: %s); write it as a block, a key a line under it, then run this again", k, value)}
		}
		from, to, parentIndent = sp.at+1, sp.end, child
	}
	return lines, nil
}

// removeKey is lines without the key at path and its value, and without each
// of the prune blocks right above it that this leaves empty, deepest first;
// lines as they are when it is not there. The value ends at the line end
// gives.
func removeKey(lines []string, path []string, prune int, end func([]string, span) int) ([]string, *Problem) {
	from, to := 0, len(lines)
	var blocks []int // the key lines of the blocks above the key, outermost first
	for depth, k := range path {
		sp, _ := findKey(lines, from, to, k)
		if sp.at < 0 {
			return lines, nil
		}
		if depth == len(path)-1 {
			out := slices.Delete(slices.Clone(lines), sp.at, end(lines, sp))
			for i := len(blocks) - 1; i >= 0 && i >= len(blocks)-prune; i-- {
				if at := blocks[i]; valueEnd(out, at, len(out)) == at+1 {
					out = slices.Delete(out, at, at+1)
					continue
				}
				break
			}
			return out, nil
		}
		rest, _ := keyRest(lines[sp.at], k)
		if value, _ := splitComment(rest); value != "" {
			field := strings.Join(path[:depth+1], ".")
			return nil, &Problem{Field: field, Reason: fmt.Sprintf("is written on one line (%s: %s); write it as a block, a key a line under it, then run this again", k, value)}
		}
		blocks = append(blocks, sp.at)
		from, to = sp.at+1, sp.end
	}
	return lines, nil
}
