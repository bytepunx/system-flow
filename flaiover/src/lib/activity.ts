// What a story's agent is doing (S-0104), as flai on the host reports it in agent.status: working,
// waiting for the designer, another story's agent, or, queued by a retry, for room, failed, or
// worked, which shows no indicator ($lib/indicators.ts, S-0874). A story in ready that another's claim holds is waiting too, with the
// hold (S-0129), and so is a story in progress that this host has had no agent for, with where it was
// begun (S-0177).

import { actionsOf, type Action } from '$lib/actions';
import type { Flow } from '$lib/lanes';
import type { RawRoleState } from '$lib/roles';
import { idKind, splitIds } from '$lib/idlinks';
import { splitLogPaths } from '$lib/logs';
import { settingsPage, type SettingsPageSlug } from '$lib/settingspages';
import { isActive, isPullable } from '$lib/workflow';

export type AgentRun = {
	story: string;
	harness?: string;
	model?: string;
	command: string;
	agent: string;
	pid?: number;
	started: string;
	ended?: string;
	exit?: number;
	error?: string;
	log?: string;
	outcome?: 'worked' | 'failed' | 'asked' | 'stopped';
	why?: string;
	/** When the operator queued another agent for its story, waiting for room (S-0118). */
	queued?: string;
	/** When the operator stopped it (S-0170). */
	stopped?: string;
	/** The harness's session ID, when flai knows it. */
	session?: string;
	/** The question it ended waiting on, when it did. */
	thread?: string;
	/** The conversations with other stories' agents it ended on, when it did (S-0335). */
	conversations?: string[];
	/** The stories whose agents' replies it ended waiting on (S-0335). */
	waits_on?: string[];
	/** The image job its start asked for, or joined, to make its agent images (S-0751). */
	image_job?: string;
	/** Whether its start waits for that job: it has no process yet (S-0751). */
	image_held?: boolean;
	/** The steps a start that failed names, as flai serves them: read them with actionsOf (S-1072). */
	actions?: unknown;
};

export type ActivityState = 'working' | 'waiting' | 'failed' | 'worked';

/**
 * One thing a story's agent said or did, as flai reads it from the agent's log (S-0142): `session`
 * (it started), `text`, `thinking`, `tool` (a call, with the tool's name), `result` (what a tool
 * answered), `task` (a background task), `end` (how the session ended), or `output` (a line that is
 * not the harness's stream). `error` marks a result or an end that failed.
 */
export type AgentStreamEntry = {
	kind: 'session' | 'text' | 'thinking' | 'tool' | 'result' | 'task' | 'end' | 'output';
	tool?: string;
	text: string;
	error?: boolean;
};

/**
 * One read of a story's agent's stream (flai's agent.stream): the entries from byte `from` to
 * `next`, where the next read starts; `more` when the log goes on past it. `started` names the run:
 * another run writes another log. A planner's stream names its epic or story in `item`, and its
 * `story` is empty (S-0259).
 */
export type AgentStreamRead = {
	story: string;
	/** The epic or story a planner's run plans, on a planner's stream only. */
	item?: string;
	agent: string;
	started: string;
	ended?: string;
	running: boolean;
	outcome?: string;
	from: number;
	next: number;
	size: number;
	more?: boolean;
	skipped?: number;
	entries: AgentStreamEntry[];
};

/**
 * A holding story in progress whose agent flai asked about a hold on overlap (S-0334, S-0338): the
 * story, the conversation it was asked in, and when.
 */
export type Asked = { by: string; conversation: string; at: string };

/**
 * Why a story in ready waits for another's claim (S-0128, ADR-0046): `overlap` or `no-touches`, or
 * for a story it names in after: (`after`, S-0130), and flai's reason, which names every story that
 * holds it and says what clears it. An overlap hold names the holders whose agents were asked about
 * it in `asked` (S-0338).
 */
export type Hold = { code: string; reason: string; asked?: Asked[] };

/**
 * A share in force on a story started on it, or freed by it (S-0334, S-0338): the holding story, the
 * held one, the paths both may change, the split of who changes what, who shared them and when, and
 * the conversation it was agreed in.
 */
export type Share = {
	holder: string;
	held: string;
	paths: string[];
	split: string;
	by: string;
	at: string;
	conversation?: string;
};

/**
 * Where a story in progress that this host has had no agent for was begun (S-0177, ADR-0064): who
 * last moved it to in-progress and when, the agent and host its narrative names, and `here` when that
 * host is this one, outside flai serve.
 */
export type Elsewhere = { by: string; at: string; agent?: string; host?: string; here?: boolean };

export type StoryActivity = {
	state: ActivityState;
	why?: string;
	run: AgentRun;
	thread?: string;
	/** The stories whose agents' replies it waits on, rather than the operator's (S-0335). */
	waits_on?: string[];
	/** The conversations it waits on them in (S-0335). */
	conversations?: string[];
	/** Set for a held story in ready, whether or not it has had an agent (S-0129). */
	hold?: Hold;
	/** Set for a story in progress begun with no agent of this host's (S-0177). */
	elsewhere?: Elsewhere;
};

/**
 * One reason ready stories wait for an agent, as flai serves it (S-1072): its words, the stories it
 * is about, and the steps its words name, which waitingReasons reads.
 */
export type Wait = { why: string; stories: string[]; actions?: unknown };

/** A waiting reason as the pages draw it: its actions read, [] when it names no step (S-1072). */
export type WaitingReason = { why: string; stories: string[]; actions: Action[] };

export type HostAgent = {
	enabled: boolean;
	/** Whether the plan host action is on for the project (S-0263). */
	plan_enabled?: boolean;
	state?: {
		command: string;
		running?: AgentRun | null;
		last?: AgentRun | null;
		waiting?: string;
		/** The reasons `waiting` joins, in its order (S-1072); absent from an older flai. */
		waits?: Wait[] | null;
		stories?: Record<string, StoryActivity>;
		/** The newest planner run for each epic or story it planned, by the item's ID (S-0208). */
		plans?: Record<string, PlanRun>;
		/**
		 * The project's newest orchestrator run, null before the first (S-0218): the long-running
		 * agent behind the orchestrate host action, which is no story's (its `story` is empty) and
		 * plans no item.
		 */
		orchestrator?: AgentRun | null;
		/**
		 * Every role the project runs, by its name (S-0420), each with its runs under way and the
		 * indicator its file names (S-0874); absent from an older flai.
		 */
		roles?: Record<string, RawRoleState> | null;
	};
};

/** Whether the orchestrator's run is under way: it has neither ended nor failed to start. */
export function orchestratorRunning(run: AgentRun | null | undefined): boolean {
	return !!run && !run.ended && !run.error;
}

/** One line for the orchestrator's run: working, or how it ended and why. */
export function orchestratorLine(run: AgentRun): string {
	const who = [run.harness, run.model].filter(Boolean).join(', ') || run.command;
	if (orchestratorRunning(run)) return `orchestrator working (${who})`;
	switch (run.outcome) {
		case 'stopped':
			return `orchestrator stopped by the operator (${who})`;
		case 'worked':
			return `orchestrator ended (${who})`;
		default:
			return `orchestrator failed (${who})${run.why ? `: ${run.why}` : ''}`;
	}
}

/**
 * A planner run (S-0208): an agent's run for the epic or story it plans, which is no story's, and
 * what started it (ADR-0084): asked, or the replanner's triggers separated by semicolons (S-0259).
 */
export type PlanRun = Omit<AgentRun, 'story'> & { item: string; trigger?: string };

/**
 * What each story's agent is doing, for the dots: every story while the `agent` action is on, and
 * otherwise only the held ones and those begun elsewhere, since flai reports both whether or not it
 * starts agents (S-0129, S-0177).
 */
export function storyActivity(h: HostAgent | null): Record<string, StoryActivity> {
	const stories = h?.state?.stories ?? {};
	if (h?.enabled) return stories;
	return Object.fromEntries(Object.entries(stories).filter(([, a]) => a.hold || a.elsewhere));
}

/** The card's short line for a story begun elsewhere: by whom and where, not when. */
export function elsewhereLine(e: Elsewhere): string {
	const who = e.agent || e.by || 'someone';
	const where = e.here
		? 'on this host, outside flai serve'
		: e.host
			? `on ${e.host}`
			: 'on another host';
	return `begun by ${who} ${where}; no agent here`;
}

const storyID = /\bS-\d+\b/g;

/**
 * The stories a hold waits for: those its reason names in each `starts when` clause, up to the next
 * semicolon, in order, once each. A hold that is `after` and `overlap` too has two such clauses, and
 * a note after one may name the story itself, which it does not wait for (S-0130).
 */
export function holdWaitsFor(h: Hold): string[] {
	const clauses = [...h.reason.matchAll(/starts when ([^;]*)/g)].map((m) => m[1]);
	return [...new Set(clauses.flatMap((c) => c.match(storyID) ?? []))];
}

/**
 * A card's line as its words and the artifact IDs it names after them (S-1052), so the card draws
 * each ID as a link of its own.
 */
export type IdLine = { words: string; ids: string[] };

/** The line for words naming one story: the story as its ID, or in the words when it is none. */
function naming(words: string, story: string): IdLine {
	return idKind(story) ? { words, ids: [story] } : { words: `${words} ${story}`, ids: [] };
}

/** The card's short line for a hold: its code, and the stories it waits for. */
export function holdLine(h: Hold): IdLine {
	return { words: `held (${h.code})`, ids: holdWaitsFor(h) };
}

/** The card's short line for a holder asked about a hold, before the link to its conversation. */
export function askedLine(a: Asked): IdLine {
	return naming('asked', a.by);
}

/** The asked line's title: whose agent was asked, in which conversation, and when. */
export function askedTitle(a: Asked): string {
	return `the agent of ${a.by} was asked about the hold in ${a.conversation} at ${a.at}`;
}

/** The card's short line for a share: the paths it shares and the story it shares them with. */
export function shareLine(s: Share): IdLine {
	return naming(`shares ${s.paths.join(', ')} with`, s.holder);
}

/** The share line's title: who shared the paths, when, in which conversation, and the split. */
export function shareTitle(s: Share): string {
	const where = s.conversation ? ` in ${s.conversation}` : '';
	return `${s.holder} shares ${s.paths.join(', ')} with ${s.held}, by ${s.by} at ${s.at}${where}: ${s.split}`;
}

/**
 * Every reason ready stories wait for an agent, in flai's order, each with its actions (S-1072). For
 * an older flai, which sends no `waits`, they are the pieces of `waiting`, with the stories each
 * names and no actions.
 */
export function waitingReasons(h: HostAgent | null): WaitingReason[] {
	const { waits, waiting } = h?.state ?? {};
	if (waits) {
		return waits.map(({ why, stories, actions }) => ({
			why,
			stories,
			actions: actionsOf(actions)
		}));
	}
	if (!waiting) return [];
	return waiting
		.split('; ')
		.map((why) => ({ why, stories: [...new Set(why.match(storyID) ?? [])], actions: [] }));
}

/** Why a story waits for an agent, with the actions its reason names; undefined when none is about it. */
export function waitingReason(h: HostAgent | null, story: string): WaitingReason | undefined {
	return waitingReasons(h).find((w) => w.stories.includes(story));
}

/** A part of a reason: text, an artifact ID to link, a Configuration page's slug to link, or a log path. */
export type ReasonPart = { text: string; id?: string; page?: SettingsPageSlug; log?: string };

/**
 * A hold's reason, a refusal, or a waiting reason cut into text, the artifact IDs in it of every
 * kind (S-1049, splitIds), the /settings/<page> paths in it that name a Configuration page
 * (ADR-0261), and the log paths in it (S-0785, splitLogPaths), so each can be a link. A path naming
 * no page stays text, and a comma or full stop after a path is not part of it. Log paths are cut
 * out first, so an ID in a log's name stays in its path, and an ID inside a repository path, a URL,
 * or a file's name stays in its text, as splitIds leaves it.
 */
export function reasonParts(reason: string): ReasonPart[] {
	const parts: ReasonPart[] = [];
	for (const seg of splitLogPaths(reason)) {
		if ('path' in seg) push(parts, { text: seg.path, log: seg.path });
		else
			for (const run of splitIds(seg.text)) {
				if (run.link) push(parts, { text: run.text, id: run.link.id });
				else settingsParts(parts, run.text);
			}
	}
	return parts;
}

/** Adds the settings pages of text, which names no log and no artifact ID, to parts. */
function settingsParts(parts: ReasonPart[], text: string) {
	const pieces = text.split(/(?<![\w/.])(\/settings\/[a-z][a-z-]*[a-z])/);
	for (let i = 0; i < pieces.length; i += 2) {
		push(parts, { text: pieces[i] ?? '' });
		const path = pieces[i + 1];
		if (path) {
			const page = settingsPage(path.slice('/settings/'.length))?.slug;
			push(parts, page ? { text: path, page } : { text: path });
		}
	}
}

/** Adds part to parts, joining text to the text before it. */
function push(parts: ReasonPart[], part: ReasonPart) {
	if (!part.text) return;
	const last = parts.at(-1);
	const plain = (p: ReasonPart) => !p.id && !p.page && !p.log;
	if (last && plain(last) && plain(part)) last.text += part.text;
	else parts.push(part);
}

/** One line for a tooltip or a screen reader: what the agent is doing and why. */
export function activityLine(a: StoryActivity): string {
	if (a.hold) return a.hold.reason;
	if (a.elsewhere) return a.why ?? elsewhereLine(a.elsewhere);
	const who = [a.run.harness, a.run.model].filter(Boolean).join(', ') || a.run.command;
	switch (a.state) {
		case 'working':
			return `agent working (${who})`;
		case 'waiting':
			return `agent waiting (${who})${a.why ? `: ${a.why}` : ''}`;
		case 'failed':
			if (a.run.outcome === 'stopped') return `agent stopped by the operator (${who})`;
			return `agent failed (${who})${a.why ? `: ${a.why}` : ''}`;
		default:
			return `agent finished (${who})`;
	}
}

/**
 * Whether the operator can stop a story's agent (S-0170): one flai started that runs, whether at
 * work or waiting for the designer, or that ended waiting for an answer and would be started again
 * by it. Not a held story's stand-in, nor a retry queued for room: neither has a process.
 */
export function stoppable(a: StoryActivity | undefined): a is StoryActivity {
	if (!a?.run.started || a.hold || a.run.stopped) return false;
	if (a.state === 'working') return true;
	return a.state === 'waiting' && (!a.run.ended || a.run.outcome === 'asked');
}

// What a writer may have flai do for a story's agent, with the agent action on (S-0115, S-0116,
// S-0177): one rule for the story page and the card's menu (S-0202), read from the kind of the
// story's status and the moves from it in the workflow's flow (S-0758).

/**
 * Whether a writer may retry a story whose agent failed (S-0116): one an agent may pull, or one
 * being worked.
 */
export function retryable(
	a: StoryActivity | undefined,
	enabled: boolean,
	status: string,
	writable: boolean,
	flow: Flow
): a is StoryActivity {
	return (
		writable &&
		enabled &&
		(a?.state === 'failed' || (!!a?.hold && a.run.outcome === 'failed')) &&
		(isPullable(flow, status) || isActive(flow, status))
	);
}

/** Whether a writer may start the agent of a pullable story that has had none (S-0115, S-0129). */
export function startable(
	a: StoryActivity | undefined,
	enabled: boolean,
	status: string,
	writable: boolean,
	flow: Flow
): boolean {
	return writable && enabled && isPullable(flow, status) && (!a || (!!a.hold && !a.run.started));
}

/** Whether a writer may start an agent here for a story being worked, begun elsewhere (S-0177). */
export function startableHere(
	a: StoryActivity | undefined,
	enabled: boolean,
	status: string,
	writable: boolean,
	flow: Flow
): boolean {
	return writable && enabled && isActive(flow, status) && !!a?.elsewhere;
}

/** The one thing a writer may have flai do for a story's agent, Retry first, or null. */
export function agentAction(
	activity: StoryActivity | undefined,
	enabled: boolean,
	status: string,
	writable: boolean,
	flow: Flow
): { action: 'start' | 'restart'; label: 'Start agent' | 'Retry' } | null {
	if (retryable(activity, enabled, status, writable, flow))
		return { action: 'restart', label: 'Retry' };
	if (startable(activity, enabled, status, writable, flow))
		return { action: 'start', label: 'Start agent' };
	if (startableHere(activity, enabled, status, writable, flow))
		return { action: 'restart', label: 'Start agent' };
	return null;
}

/**
 * Whether any agent is still running, so its state is worth asking for again: a story's, or a run
 * of a role whose indicator an item shows (S-0874). A story begun elsewhere has none here, and
 * changes only when its files do.
 */
export function anyRunning(h: HostAgent | null): boolean {
	const stories = Object.values(h?.state?.stories ?? {}).some(
		(a) => (a.state === 'working' || a.state === 'waiting') && !a.elsewhere
	);
	return (
		stories ||
		Object.values(h?.state?.roles ?? {}).some((r) => !!r.indicator && !!r.running?.length)
	);
}
