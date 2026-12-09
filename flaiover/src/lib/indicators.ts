// An item's agent indicators (S-0874): one table of what an agent at work on an item can show, a
// coloured dot each with an icon inside it, from which every dot the dashboard draws is taken. The
// built-in entries say what the story's own agent is doing and whether its close-out, its deploy, or
// its checks run is running (ADR-0357); a role whose file names an indicator (flai/internal/roles,
// agent.status's roles) adds its own, shown on each item one of its runs is under way on, as the
// planner's blue brain is on what it plans.
import type { LucideIcon } from '@lucide/svelte';
// Each icon by its own module, so dev and tests load the icons used and not the whole library.
import BookIcon from '@lucide/svelte/icons/book';
import BotIcon from '@lucide/svelte/icons/bot';
import BrainIcon from '@lucide/svelte/icons/brain';
import BugIcon from '@lucide/svelte/icons/bug';
import CircleQuestionMarkIcon from '@lucide/svelte/icons/circle-question-mark';
import EyeIcon from '@lucide/svelte/icons/eye';
import GitMergeIcon from '@lucide/svelte/icons/git-merge';
import HourglassIcon from '@lucide/svelte/icons/hourglass';
import ListChecksIcon from '@lucide/svelte/icons/list-checks';
import MessagesSquareIcon from '@lucide/svelte/icons/messages-square';
import PencilIcon from '@lucide/svelte/icons/pencil';
import RocketIcon from '@lucide/svelte/icons/rocket';
import SearchIcon from '@lucide/svelte/icons/search';
import ShipWheelIcon from '@lucide/svelte/icons/ship-wheel';
import ShieldIcon from '@lucide/svelte/icons/shield';
import SparklesIcon from '@lucide/svelte/icons/sparkles';
import TestTubeIcon from '@lucide/svelte/icons/test-tube';
import WrenchIcon from '@lucide/svelte/icons/wrench';
import XIcon from '@lucide/svelte/icons/x';
import { activityLine, type ActivityState, type StoryActivity } from '$lib/activity';
import type { RawRoleState, RoleIndicator } from '$lib/roles';
import type { RoleRun } from '$lib/strategic';
import type { CardCloseOut, CardJob, CardRebase } from '$lib/components/BoardCard.svelte';
import { duration } from '$lib/usage';

/** The hues an indicator may name, as flai/internal/roles IndicatorHues has them. */
export const HUES = ['blue', 'green', 'yellow', 'orange', 'red', 'purple', 'grey'] as const;
export type Hue = (typeof HUES)[number];

/** The icons an indicator may name, as flai/internal/roles IndicatorIcons has them, each drawn. */
export const ICONS: Record<string, LucideIcon> = {
	brain: BrainIcon,
	pencil: PencilIcon,
	hourglass: HourglassIcon,
	question: CircleQuestionMarkIcon,
	conversation: MessagesSquareIcon,
	'test-tube': TestTubeIcon,
	cross: XIcon,
	search: SearchIcon,
	eye: EyeIcon,
	wrench: WrenchIcon,
	shield: ShieldIcon,
	sparkles: SparklesIcon,
	bot: BotIcon,
	book: BookIcon,
	merge: GitMergeIcon,
	rocket: RocketIcon,
	bug: BugIcon,
	checklist: ListChecksIcon,
	// A ship's wheel, not the Helm project's logo (ADR-0357 §3).
	helm: ShipWheelIcon
};

/** What an indicator from a newer flai that this dashboard does not know is drawn as. */
export const FALLBACK = { hue: 'grey', icon: 'bot' } as const;

// Whole class names, so that Tailwind finds each in the source.
const HUE_CLASSES: Record<Hue, string> = {
	blue: 'bg-dot-blue text-on-dot-blue',
	green: 'bg-dot-green text-on-dot-green',
	yellow: 'bg-dot-yellow text-on-dot-yellow',
	orange: 'bg-dot-orange text-on-dot-orange',
	red: 'bg-dot-red text-on-dot-red',
	purple: 'bg-dot-purple text-on-dot-purple',
	grey: 'bg-dot-grey text-on-dot-grey'
};

/** The hue as the dashboard draws it: one it knows, or grey. */
export function knownHue(hue: string): Hue {
	return HUES.find((h) => h === hue) ?? FALLBACK.hue;
}

/** The icon's name as the dashboard draws it: one it knows, or the bot. */
export function knownIcon(icon: string): string {
	return icon in ICONS ? icon : FALLBACK.icon;
}

/** The dot's colour and its icon's, for a hue: the hue's tokens, or grey's for an unknown one. */
export function hueClass(hue: string): string {
	return HUE_CLASSES[knownHue(hue)];
}

/** The icon drawn for a name: its own, or the bot for one the dashboard does not know. */
export function iconOf(icon: string): LucideIcon {
	return ICONS[knownIcon(icon)];
}

/**
 * One entry of the table: its key, the words a tooltip and a screen reader give, its hue and its
 * icon by name, whether it pulses, which it does while an agent is at work, and what it means, for
 * the board's legend.
 */
export type Indicator = {
	key: string;
	label: string;
	hue: string;
	icon: string;
	pulses: boolean;
	meaning: string;
};

/** The built-in indicators, in the order an item shows them. */
export const BUILT_IN: readonly Indicator[] = [
	{
		key: 'implementing',
		label: 'implementing',
		hue: 'green',
		icon: 'pencil',
		pulses: true,
		meaning: "the story's agent is working"
	},
	{
		key: 'closing-out',
		label: 'closing out',
		hue: 'green',
		icon: 'test-tube',
		pulses: true,
		meaning: "the story's close-out is running"
	},
	{
		key: 'deploying',
		label: 'deploying',
		hue: 'blue',
		icon: 'helm',
		pulses: true,
		meaning: "the story's deploy is running"
	},
	{
		key: 'checking',
		label: 'running checks',
		hue: 'blue',
		icon: 'checklist',
		pulses: true,
		meaning: "the story's checks run is running"
	},
	{
		key: 'collaborating',
		label: 'collaborating',
		hue: 'green',
		icon: 'conversation',
		pulses: true,
		meaning: "the agent waits on another story's agent to reply"
	},
	{
		key: 'asking',
		label: 'asking',
		hue: 'orange',
		icon: 'question',
		pulses: false,
		meaning: 'the agent waits on you to answer its question'
	},
	{
		key: 'held',
		label: 'held',
		hue: 'yellow',
		icon: 'hourglass',
		pulses: false,
		meaning: 'the story is held, or its agent waits for room, its image, or another host'
	},
	{
		key: 'failed',
		label: 'failed',
		hue: 'red',
		icon: 'cross',
		pulses: false,
		meaning: 'the agent failed or was stopped'
	}
];

const builtIn = (key: string): Indicator => BUILT_IN.find((i) => i.key === key)!;

/**
 * An indicator as an item shows it: its hue and icon ones the dashboard draws, its title, what the
 * tooltip and the screen reader say, and, on the story's agent's own, the agent's state.
 */
export type Shown = Indicator & { title: string; state?: ActivityState };

/** A role's run under way on an item, with the indicator its role's file names. */
export type RoleOn = { name: string; indicator: RoleIndicator; run: RoleRun };

/** A role with the indicator its file names, for the legend. */
export type RoleKey = { name: string; indicator: RoleIndicator };

/** Each role whose file names an indicator, by name, for the board's legend. */
export function roleKeys(roles: Record<string, RawRoleState> | null | undefined): RoleKey[] {
	return Object.values(roles ?? {})
		.filter((r): r is RawRoleState & { indicator: RoleIndicator } => !!r.indicator)
		.map((r) => ({ name: r.name, indicator: r.indicator }))
		.sort((a, b) => a.name.localeCompare(b.name));
}

/**
 * The runs under way of the roles whose files name an indicator, by the item each is on, a role
 * once per item and the roles by name. A run on no item shows nowhere.
 */
export function roleRunsByItem(
	roles: Record<string, RawRoleState> | null | undefined
): Record<string, RoleOn[]> {
	const out: Record<string, RoleOn[]> = {};
	for (const { name, indicator } of roleKeys(roles)) {
		for (const run of roles?.[name]?.running ?? []) {
			if (!run.item) continue;
			const on = (out[run.item] ??= []);
			if (!on.some((r) => r.name === name)) on.push({ name, indicator, run });
		}
	}
	return out;
}

/**
 * What an item's indicators are read from: its story's agent, its close-out, its deploy, its checks
 * run, its role runs, and the time a job's run is counted to, in milliseconds since the epoch.
 */
export type IndicatorSource = {
	activity?: StoryActivity;
	closeout?: CardCloseOut;
	rebase?: CardRebase;
	deploy?: CardJob;
	checks?: CardJob;
	roles?: RoleOn[];
	now?: number;
};

const who = (r: Pick<RoleRun, 'harness' | 'model' | 'command'>) =>
	[r.harness, r.model].filter(Boolean).join(', ') || r.command;

function closeOutLine(closeout?: CardCloseOut, rebase?: CardRebase): string | null {
	const tier = (t?: string) => (t ? ` ${t}` : '');
	if (closeout) return `closing out${tier(closeout.tier)} (job ${closeout.job})`;
	if (rebase?.step !== 'closing out') return null;
	const job = rebase.job ? ` (job ${rebase.job})` : '';
	return `rebase and resolve closing out${tier(rebase.tier)}${job}`;
}

/** A job's line: its indicator's label, the step that runs, and how long the job has run. */
export function jobLine(label: string, job: CardJob, now: number): string {
	const step = job.step ? `: ${job.step}` : '';
	const from = Date.parse(job.started);
	const ran = Number.isNaN(from) ? '' : `, ${duration(Math.max(0, (now - from) / 1000))}`;
	return `${label}${step}${ran}`;
}

function collaboratingLine(a: StoryActivity): string {
	const with_ = a.waits_on?.length ? ` with the agents of ${a.waits_on.join(', ')}` : '';
	const in_ = a.conversations?.length ? ` in ${a.conversations.join(', ')}` : '';
	return `collaborating${with_}${in_}`;
}

/**
 * An item's indicators, in the table's order, then its roles' by name. The story's agent shows
 * implementing while it works, asking while it waits on the operator's answer, collaborating while
 * it waits on another story's agent (both when it waits on both), held for a hold or any other
 * wait, and failed when it failed or was stopped; an agent that finished shows none. Closing-out
 * shows while the story's close-out runs, and takes implementing's place, and that of a wait with
 * no other cause, since the agent waits on it. Deploying shows while the story's deploy runs and
 * checking while its checks run is running, each titled with the step and how long the job has run
 * (ADR-0357 §3). Each role run under way shows its role's indicator, pulsing. The agent's own carry
 * its state, and its activity line as their title.
 */
export function itemIndicators({
	activity: a,
	closeout,
	rebase,
	deploy,
	checks,
	roles = [],
	now = Date.now()
}: IndicatorSource): Shown[] {
	const shown: Shown[] = [];
	const add = (key: string, title: string, state?: ActivityState) =>
		shown.push({ ...builtIn(key), title, ...(state ? { state } : {}) });
	const closing = closeOutLine(closeout, rebase);
	if (a?.state === 'working' && !closing) add('implementing', activityLine(a), a.state);
	if (closing) add('closing-out', closing, a?.state);
	if (deploy) add('deploying', jobLine(builtIn('deploying').label, deploy, now));
	if (checks) add('checking', jobLine(builtIn('checking').label, checks, now));
	if (a?.state === 'waiting') {
		const asking = !a.hold && !!a.thread;
		const collaborating = !a.hold && !!(a.waits_on?.length || a.conversations?.length);
		if (collaborating)
			add('collaborating', asking ? collaboratingLine(a) : activityLine(a), a.state);
		if (asking) add('asking', activityLine(a), a.state);
		if (!asking && !collaborating && (a.hold || a.elsewhere || !closing))
			add('held', activityLine(a), a.state);
	}
	if (a?.state === 'failed') add('failed', activityLine(a), a.state);
	for (const r of roles) {
		const title = `${r.indicator.label}: the ${r.name} (${who(r.run)})`;
		shown.push({ ...roleIndicator(r), title });
	}
	return shown;
}

/** A role's indicator as a table entry: its file's, in a hue and an icon the dashboard knows. */
export function roleIndicator({ name, indicator }: RoleKey): Indicator {
	return {
		key: `role:${name}`,
		label: indicator.label,
		hue: knownHue(indicator.hue),
		icon: knownIcon(indicator.icon),
		pulses: true,
		meaning: `a run of the ${name} is under way on the item`
	};
}

/** The legend's entries: the built-in indicators, then each role's, by the role's name. */
export const legendIndicators = (roles: RoleKey[]): Indicator[] => [
	...BUILT_IN,
	...roles.map(roleIndicator)
];
