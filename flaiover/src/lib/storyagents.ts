// The pages of the agents that work stories (S-0950): the story's agent, and its explorer and
// verifier sub-agents, each under the rail's Agents group. This shapes what /api/agents/[agent]
// answers from what flai on the host said, asking nothing itself: the story's agent's runs from
// agent.status's stories, the newest run of each story, and an activity log made of them, since no
// activity document records a story's agent; the role's harness and model the project's default
// agent names for a sub-agent, and the stories whose usage records its runs (ADR-0370); and, for
// every page, whether the settings host action is on, which every change from the dashboard needs.

import type { ActivityState, AgentRun, HostAgent } from './activity';
import type { Agent } from './agent';
import {
	costRuns,
	pageActivity,
	runsNewestFirst,
	type ActivityDocument,
	type ActivityEntry,
	type ActivityPage,
	type RunCost
} from './strategic';

/** The agents that work stories, by the name their page's path takes. */
export const STORY_AGENTS = ['story-agent', 'explorer', 'verifier'] as const;
export type StoryAgentName = (typeof STORY_AGENTS)[number];

/** The sub-agents of a story's agent: every one of them but the story's agent itself. */
export type SubAgentName = Exclude<StoryAgentName, 'story-agent'>;

/** Each agent's name as its page's heading and the rail say it. */
export const STORY_AGENT_TITLES: Readonly<Record<StoryAgentName, string>> = {
	'story-agent': 'Story agent',
	explorer: 'Explorer',
	verifier: 'Verifier'
};

/** The role under the default agent's roles that each sub-agent runs as (ADR-0059). */
export const SUB_AGENT_ROLES = { explorer: 'explore', verifier: 'verify' } as const;
export type SubAgentRole = (typeof SUB_AGENT_ROLES)[SubAgentName];

/** The Configuration page that sets the default agent and its roles. */
export const AGENTS_SETTINGS_PAGE = '/settings/agents';

/** The host action every change of a setting from the dashboard needs. */
export const SETTINGS_ACTION = 'settings';

/** The command that turns the settings host action on, run in a shell on the host in the project. */
export const SETTINGS_ENABLE = `flai serve enable ${SETTINGS_ACTION}`;

/** The host action under which flai serve starts a story's agent, and so its sub-agents. */
export const AGENT_ACTION = 'agent';

/** The name as one of the agents that work stories, or null when it names none of them. */
export function storyAgentName(name: string): StoryAgentName | null {
	return (STORY_AGENTS as readonly string[]).includes(name) ? (name as StoryAgentName) : null;
}

/** Where the restart limit in effect comes from: the project's manifest, the host, or flai. */
export type RestartsSource = 'project' | 'host' | 'default';

/**
 * The limit on a story agent's automatic restarts in effect for the project, and where it comes
 * from (ADR-0368): the manifest's agent.auto_restarts, else the host's, else flai's default of 2.
 */
export type AgentRestarts = { limit: number; source: RestartsSource };

/** The manifest key that holds the project's own restart limit (ADR-0368). */
export const AUTO_RESTARTS_KEY = 'agent.auto_restarts';

/**
 * What project.info says that these pages read: the host actions, the default agent, and the
 * restart limit in effect, which an older flai does not report.
 */
export type ProjectInfo = {
	host_actions?: Record<string, boolean> | null;
	agent?: Agent | null;
	agent_restarts?: AgentRestarts | null;
};

/** Whether the settings host action is on for the project, and the command that turns it on. */
export type SettingsAction = { enabled: boolean; command: string };

/** The settings action's state as project.info says it; off when flai could not be asked. */
export function settingsAction(info: ProjectInfo | null): SettingsAction {
	return { enabled: info?.host_actions?.[SETTINGS_ACTION] === true, command: SETTINGS_ENABLE };
}

/**
 * Whether a host action is on for the project, and which host action that is, which a page that
 * says it is off names with a Turn on (ADR-0402 § 4).
 */
export type HostActionState = { enabled: boolean; action: string };

/**
 * Whether the agent host action is on for the project, as agent.status says, and the host action;
 * off when flai could not be asked.
 */
export function agentAction(status: HostAgent | null): HostActionState {
	return { enabled: status?.enabled === true, action: AGENT_ACTION };
}

/**
 * A story's agent's run: agent.status's newest run for its story, with how its agent stands
 * (working, waiting, failed, or worked), why it stands so when flai says, and a cost of none, since
 * no activity log prices a story's agent.
 */
export type StoryAgentRun = AgentRun & {
	state: ActivityState;
	/** Why it stands so: what it waits on, or why it failed, when flai says. */
	state_why?: string;
	cost: RunCost;
};

/**
 * Each story's newest run that has started, newest first by its start, with its agent's state. A
 * story agent.status lists with no run, or with a stand-in that names only the agent it would
 * start (a held story, or one begun elsewhere), has had no run here and is left out.
 */
export function storyAgentRuns(status: HostAgent | null): StoryAgentRun[] {
	const runs = Object.values(status?.state?.stories ?? {}).flatMap((a) =>
		a?.run?.started ? [{ ...a.run, state: a.state, ...(a.why ? { state_why: a.why } : {}) }] : []
	);
	return costRuns(runsNewestFirst(runs), []);
}

/** An activity document with no entries, for an agent whose activity flai does not record. */
export function emptyActivity<K extends StoryAgentName>(kind: K): ActivityDocument<K> {
	return {
		kind,
		accrued_cost: 0,
		accrued_seconds: 0,
		tasks_completed: 0,
		last_run: '',
		path: '',
		entries: []
	};
}

const time = (at: string) => new Date(at).getTime();
const seconds = (from: string, to: string) =>
	Math.max(0, Math.round((time(to) - time(from)) / 1000));

/**
 * The log entries of one run: one at its start, and one at its end once it has ended, saying how
 * it went and why; a run that could not start has one, at its start, with its error. Each names
 * its story; the end's seconds are the run's length; none has a cost.
 */
export function runEntries(run: AgentRun): ActivityEntry[] {
	const entry = (at: string, summary: string, length = 0): ActivityEntry => ({
		at,
		summary: `${run.story}: ${summary}`,
		items: [run.story],
		seconds: length,
		cost: 0,
		estimated: false
	});
	if (run.error && !run.ended) return [entry(run.started, `could not start — ${run.error}`)];
	const started = entry(run.started, 'started');
	if (!run.ended) return [started];
	const how = run.outcome ?? 'ended';
	const ended = entry(
		run.ended,
		run.why ? `${how} — ${run.why}` : how,
		seconds(run.started, run.ended)
	);
	return [started, ended];
}

/**
 * The story's agent's activity document, made of its runs since no file records it: an entry at
 * each run's start and end, oldest first, as a document's log is; the seconds of the ended runs
 * summed, the runs that ended counted as its activities, and its newest entry as its last run.
 */
export function storyAgentActivity(runs: AgentRun[]): ActivityDocument<'story-agent'> {
	const entries = runs.flatMap(runEntries).sort((a, b) => time(a.at) - time(b.at));
	return {
		...emptyActivity('story-agent'),
		accrued_seconds: entries.reduce((s, e) => s + e.seconds, 0),
		tasks_completed: runs.filter((r) => r.ended).length,
		last_run: entries.at(-1)?.at ?? '',
		entries
	};
}

/** What every agent's page is answered: its name and title, the settings action, and its log. */
type AgentViewBase<K extends StoryAgentName> = {
	name: K;
	title: string;
	settings_action: SettingsAction;
	/** Whether flai serve starts story agents, and so their sub-agents, for the project. */
	agent_action: HostActionState;
	/** One page of its log, newest first, with the totals of the whole log. */
	activity: ActivityDocument<K>;
	/** Which page of the log the activity holds. */
	activity_page: ActivityPage;
};

/** The default agent's own harness and model, which a story's agent starts with. */
export type DefaultAgent = Pick<Agent, 'harness' | 'model'>;

/**
 * The /api/agents/story-agent answer: every story's newest run, newest first, and its settings:
 * the restart limit in effect and where it comes from, null when project.info gives none (an older
 * flai, or flai could not be asked), and the project's default agent, null when the manifest names
 * none or flai could not be asked.
 */
export type StoryAgentView = AgentViewBase<'story-agent'> & {
	runs: StoryAgentRun[];
	settings: { auto_restarts: AgentRestarts | null; agent: DefaultAgent | null };
};

/**
 * A story whose usage records runs of a sub-agent, as usage.subagents answers it (ADR-0370): its
 * ID, title, and status, how many runs of the sub-agent its agents made, the model calls in them,
 * their share of their sessions' cost in US dollars, and when the newest run began, empty when
 * flai gives no time.
 */
export type SubAgentStory = {
	id: string;
	title: string;
	status: string;
	runs: number;
	calls: number;
	cost: number;
	last: string;
};

/** What usage.subagents answers for a sub-agent type: the stories whose usage names it. */
export type SubAgentUsage = { type?: string; stories?: unknown[] | null };

/**
 * The /api/agents/explorer and /api/agents/verifier answer: the role it runs as, the harness and
 * model the default agent names for that role, each null when unset (the sub-agent then runs in
 * the story's agent's session, on its harness), the page that sets them, the stories whose usage
 * records its runs, newest first, and whether flai answered usage.subagents: false from an older
 * flai that does not know it, so that stories is empty without saying no story used it.
 */
export type SubAgentView = AgentViewBase<SubAgentName> & {
	role: SubAgentRole;
	settings: { harness: string | null; model: string | null; page: string };
	stories: SubAgentStory[];
	recorded: boolean;
};

/** What /api/agents/[agent] answers, by the agent. */
export type StoryAgentsView = StoryAgentView | SubAgentView;

/** The default agent's own harness and model, or null when it names neither. */
function defaultAgent(agent: Agent | null | undefined): DefaultAgent | null {
	if (!agent?.harness && !agent?.model) return null;
	const out: DefaultAgent = {};
	if (agent.harness) out.harness = agent.harness;
	if (agent.model) out.model = agent.model;
	return out;
}

const SOURCES: readonly string[] = ['project', 'host', 'default'];

/** The restart limit project.info gives, or null when it gives none or one not well formed. */
export function agentRestarts(info: ProjectInfo | null): AgentRestarts | null {
	const r = info?.agent_restarts;
	if (!r || !Number.isInteger(r.limit) || r.limit < 0 || !SOURCES.includes(r.source)) return null;
	return { limit: r.limit, source: r.source };
}

/**
 * A restart limit as typed: the whole number of 0 or more it says, or null for anything else, a
 * negative or fractional number, or no number at all, which the page refuses before sending.
 */
export function restartsLimit(typed: string): number | null {
	const t = typed.trim();
	if (!/^\d+$/.test(t)) return null;
	const n = Number(t);
	return Number.isSafeInteger(n) ? n : null;
}

/** The story's agent's page: its runs, its settings, and the page asked for of its log. */
export function storyAgentView(
	status: HostAgent | null,
	info: ProjectInfo | null,
	asked: { page: number; size: number }
): StoryAgentView {
	const runs = storyAgentRuns(status);
	return {
		name: 'story-agent',
		title: STORY_AGENT_TITLES['story-agent'],
		settings_action: settingsAction(info),
		agent_action: agentAction(status),
		...pageActivity(storyAgentActivity(runs), asked),
		runs,
		settings: { auto_restarts: agentRestarts(info), agent: defaultAgent(info?.agent) }
	};
}

/** Whether a value is a number of 0 or more, as a count or a cost is. */
const count = (n: unknown): n is number => typeof n === 'number' && Number.isFinite(n) && n >= 0;
/** A value as a text, or empty when it is none. */
const text = (t: unknown): string => (typeof t === 'string' ? t : '');

/** One story of usage.subagents' answer, or null when it is not well formed. */
function subAgentStory(s: unknown): SubAgentStory | null {
	if (!s || typeof s !== 'object') return null;
	const r = s as Record<string, unknown>;
	if (typeof r.id !== 'string' || !r.id) return null;
	if (!count(r.runs) || !count(r.calls) || !count(r.cost)) return null;
	return {
		id: r.id,
		title: text(r.title),
		status: text(r.status),
		runs: r.runs,
		calls: r.calls,
		cost: r.cost,
		last: text(r.last)
	};
}

/** Newest run first, a story with no time after every one with a time, then by ID descending. */
const newestFirst = (a: SubAgentStory, b: SubAgentStory) =>
	a.last === b.last ? b.id.localeCompare(a.id) : a.last < b.last ? 1 : -1;

/**
 * The stories of usage.subagents' answer that are well formed, newest first by their newest run,
 * ties and those with no time by ID descending, with no time after every time. flai answers them
 * in that order; they are sorted again rather than trusted.
 */
export function subAgentStories(usage: SubAgentUsage | null): SubAgentStory[] {
	const stories = Array.isArray(usage?.stories) ? usage.stories : [];
	const formed = stories.map(subAgentStory).filter((s) => s !== null);
	return formed.sort(newestFirst);
}

/**
 * A sub-agent's page: its role's harness and model, the stories whose usage records its runs from
 * usage.subagents' answer, null when flai could not be asked or does not know the read, an empty
 * log, and whether the agent host action, under which the story's agent that starts it runs, is on.
 */
export function subAgentView(
	name: SubAgentName,
	info: ProjectInfo | null,
	asked: { page: number; size: number },
	status: HostAgent | null = null,
	usage: SubAgentUsage | null = null
): SubAgentView {
	const role = SUB_AGENT_ROLES[name];
	const set = info?.agent?.roles?.[role];
	return {
		name,
		title: STORY_AGENT_TITLES[name],
		settings_action: settingsAction(info),
		agent_action: agentAction(status),
		...pageActivity(emptyActivity(name), asked),
		role,
		settings: {
			harness: set?.harness || null,
			model: set?.model || null,
			page: AGENTS_SETTINGS_PAGE
		},
		stories: subAgentStories(usage),
		recorded: usage !== null && typeof usage === 'object'
	};
}
