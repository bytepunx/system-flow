// The host's settings as the dashboard's settings page sees them (S-0105), flai's settings.get.
import type { Action } from '$lib/actions';
import type { Refusal as HostRefusal } from '$lib/refusal';
import { agentFrom, configText, parseConfig, type Agent, type Role } from '$lib/agent';
import { localTime } from '$lib/localtime';

export const SETTINGS_KINDS = [
	'action',
	'default_agent',
	'agent',
	'harness',
	'check',
	'checks_timeout',
	'import',
	'serve',
	'unserve',
	'mcp_token',
	'dashboard_token',
	'dashboard_hosts',
	'shared',
	'manifest',
	'subproject',
	'notify'
] as const;
export type SettingsKind = (typeof SETTINGS_KINDS)[number];

/** Settings questions that change nothing: asked of flai with no host action and no request ID. */
export const SETTINGS_READS = ['shared_check', 'harness_test'] as const;
export type SettingsRead = (typeof SETTINGS_READS)[number];

/**
 * Settings kept in the host's configuration for every project: they need settings on everywhere.
 * The agent's command, name, and harnesses are not among them: they are this project's, over a
 * host-wide fallback, and need settings on everywhere only when saved for every project (ADR-0261;
 * see PER_PROJECT). Nor are the checks: they are this project's alone (see PROJECT_CHECKS).
 */
export const HOSTWIDE: readonly SettingsKind[] = [
	'import',
	'dashboard_token',
	'dashboard_hosts',
	'notify'
];

/**
 * The host's reminder channel (S-1041), where flai serve sends a reminder of a thread awaiting the
 * operator, as settings.get and settings.notify show it: whether a webhook is set and its scheme
 * and host alone, and whether a shell command is set and the program it runs alone. Neither value
 * is ever sent, since either may hold a secret.
 */
export type NotifyShown = {
	url_set: boolean;
	url_host: string;
	command_set: boolean;
	command_program: string;
};

/** What the Reminders section says of the webhook: set, to its scheme and host, or not set. */
export function webhookText(n: NotifyShown): string {
	if (!n.url_set) return 'not set';
	return n.url_host ? `set, to ${n.url_host}` : 'set';
}

/** What the Reminders section says of the shell command: set, with the program it runs, or not set. */
export function commandText(n: NotifyShown): string {
	if (!n.command_set) return 'not set';
	return n.command_program ? `set, runs ${n.command_program}` : 'set';
}

/**
 * What /api/settings is posted to set the reminder channel (settings.notify): the webhook, the
 * command, or both; or clear alone, which removes the channel.
 */
export type NotifyRequest = { kind: 'notify'; url?: string; command?: string; clear?: true };

/**
 * The set the Reminders form asks for: only the fields typed, a field left empty left as the host
 * has it; null when neither is typed, so that nothing is sent.
 */
export function notifySet(url: string, command: string): NotifyRequest | null {
	const r: NotifyRequest = { kind: 'notify' };
	if (url.trim()) r.url = url.trim();
	if (command.trim()) r.command = command.trim();
	if (r.url === undefined && r.command === undefined) return null;
	return r;
}

/** What /api/settings is posted to remove the reminder channel, webhook and command both. */
export const NOTIFY_CLEAR: NotifyRequest = { kind: 'notify', clear: true };

/**
 * Settings of this project alone, kept for it on the host (ADR-0341 §1, §2): its checks and their
 * time limit. No other project reads them, and there is no host-wide fallback to save them as, so
 * they have no everywhere. A check is a program run on the host, so changing one needs settings on
 * everywhere, as flai's host API gates settings.check and settings.checks_timeout.
 */
export const PROJECT_CHECKS: readonly SettingsKind[] = ['check', 'checks_timeout'];

/**
 * Settings kept for this project on the host over a host-wide fallback (ADR-0261): the agent's
 * command and name, and each harness's entry. Saved with everywhere, they are every project's.
 */
export const PER_PROJECT: readonly SettingsKind[] = ['agent', 'harness'];

/**
 * Where a host agent setting that applies to the project comes from (ADR-0261): its own entry, the
 * host-wide fallback every project without one reads, or neither. Absent from a flai before it.
 */
export type AgentFrom = 'project' | 'all-projects' | '';

/** What a setting's source reads as on the page. */
export function fromLabel(from: AgentFrom | undefined): string {
	switch (from) {
		case 'project':
			return "this project's";
		case 'all-projects':
			return "every project's";
		case '':
			return 'not set';
		default:
			return '';
	}
}

export type HostAction = { name: string; means: string; here: boolean; everywhere: boolean };
/**
 * A harness on the host: its program and arguments, what the operator lifts on it (S-0355,
 * ADR-0131), and whether its adapter runs flai guard and asks before a protected write, where
 * neither lift changes anything. The last four are absent from a flai before S-0355. The
 * provider it carries (ADR-0369), where its agents' model calls go, is present when any field is.
 */
export type Harness = HarnessProvider & {
	program: string;
	args: string[];
	set: boolean;
	guard?: string;
	deny_protected?: boolean;
	guard_capable?: boolean;
	ask_capable?: boolean;
	/** Where the entry that applies to the project comes from (ADR-0261). */
	from?: AgentFrom;
};
export type NamedCommand = { name: string; command: string[] };

/**
 * An agent block as the manifest has it (ADR-0372 § 4): enabled false while it is turned off, and
 * each role under it the same; on, enabled is absent.
 */
export type ManifestAgent = Agent & {
	enabled?: boolean;
	roles?: Record<string, Role & { enabled?: boolean }>;
};

/** A list of checks and the time one run of them all may take, in minutes, 0 when it sets none. */
export type ChecksSetting = { commands: NamedCommand[]; timeout_minutes: number };

/**
 * Where a project's checks or their time limit come from (ADR-0341 §1, §2), as flai's
 * ResolveProjectChecks says: its own entry on this host, the host's legacy host-wide list, its
 * manifest, flai's default, or nowhere, when no check is named.
 */
export type ChecksFrom = 'project' | 'host-wide' | 'manifest' | 'default' | '';

/** Which checks and time limit a project's runs take, and where each came from (ADR-0341). */
export type ChecksApplies = {
	source: ChecksFrom;
	commands: NamedCommand[];
	timeout_minutes: number;
	timeout_from: ChecksFrom;
};

/** What a checks source reads as on the page. */
export function checksFromLabel(from: ChecksFrom | undefined): string {
	switch (from) {
		case 'project':
			return "this project's own on this host";
		case 'host-wide':
			return "the host's host-wide list";
		case 'manifest':
			return "the manifest's";
		case 'default':
			return "flai's default";
		case '':
			return 'none named';
		default:
			return '';
	}
}

/** What the checks section says of whose checks it shows and who may change them. */
export const CHECKS_SCOPE =
	"These are this project's checks and time limit on this host, not every project's: a change here writes this project's own in the host's configuration, and no other project's. Where it sets none, its manifest's are used. A check is a program run on the host, so changing one needs settings on for every project.";

/** The heading of the project's own checks, the list the page changes. */
export const OWN_CHECKS_TITLE =
	"This project's own on this host, which run in place of the manifest's";

/** What settles a host-wide list, the two actions below it (ADR-0341 §4). */
export const HOSTWIDE_SETTLE =
	"Move the checks makes it this project's own checks. Clear the checks removes it for good.";

/**
 * The actions that settle a host-wide list, under the settings host action for every project,
 * on as everywhere says: settings.checks_move, which moves it into this project's own checks, the
 * project the request comes through; and settings.checks_clear, asked first as flai's
 * actions.ChecksClear asks. Each shows its write's answer as its outcome.
 */
export function checksActions(everywhere: boolean): Action[] {
	return [
		{
			method: 'settings.checks_move',
			params: {},
			label: 'Move the checks',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled: everywhere
		},
		{
			method: 'settings.checks_clear',
			params: {},
			label: 'Clear the checks',
			follow: { kind: 'answer' },
			confirm:
				'Clear the host-wide checks? The list and its timeout are removed for good and moved into no project.',
			host_action: 'settings',
			enabled: everywhere
		}
	];
}

/** The names of a list of checks, for a sentence. */
function checkNames(list: NamedCommand[]): string {
	return list.map((c) => c.name).join(', ');
}

/** Which checks and time limit a project's runs take, and where each came from, as a sentence. */
export function checksAppliesText(a: ChecksApplies): string {
	const from = checksFromLabel(a.source);
	let checks = 'no check is named, so its runs are refused';
	if (a.commands.length) checks = `the checks ${checkNames(a.commands)} (${from})`;
	const limit = `a time limit of ${a.timeout_minutes} minutes (${checksFromLabel(a.timeout_from)})`;
	return `Which apply: ${checks}, and ${limit}.`;
}

/**
 * What the page says of a host-wide list the host still holds (ADR-0341 §4): its checks and time
 * limit, and whether this project's runs still take it, as source, where they come from, says.
 */
export function hostwideText(hw: ChecksSetting, source: ChecksFrom | undefined): string {
	let held = hw.commands.length ? checkNames(hw.commands) : 'no commands';
	if (hw.timeout_minutes) held += `, a time limit of ${hw.timeout_minutes} minutes`;
	let reach = 'and no run of this project reads it';
	if (source === 'host-wide') reach = "though this project's runs take it while it is there";
	return `The host still holds a host-wide list, from before each project had its own: ${held}. It is no project's own, ${reach}.`;
}

/**
 * The provider a harness carries (ADR-0369): the API its gateway speaks, its base URL, the names of
 * the variables that hold its key and the key that reads its spend, and its model aliases on it.
 * key_set and spend_key_set say whether those variables are set in flai serve's environment; a key
 * itself is never read.
 */
export type HarnessProvider = {
	api?: string;
	base_url?: string;
	key_env?: string;
	key_set?: boolean;
	spend_key_env?: string;
	spend_key_set?: boolean;
	models?: Record<string, string>;
};

/** The adapters a harness's type names, in flai's order (config.HarnessTypes). */
export const HARNESS_TYPES = ['claude-code', 'command', 'container', 'opencode'] as const;
export type HarnessType = (typeof HARNESS_TYPES)[number];

/** The harness every project lists, which is never removed (ADR-0367 § 2). */
export const DEFAULT_HARNESS = 'Claude Code (Default)';

/** Where a harness of the project's list comes from: its own entry, every project's, or the defaults. */
export type NamedHarnessFrom = 'project' | 'every project' | 'default';

/**
 * A harness of the project's list as settings.get gives it (ADR-0367, ADR-0372 § 5): its name, type,
 * whether it is on and is Claude Code (Default), where its entry comes from, the settings it sets,
 * absent where it sets none and its adapter's default stands, and used_by, the keys of the project's
 * agents whose harness resolves to it, a disabled agent's too.
 */
export type NamedHarness = HarnessProvider & {
	name: string;
	type: string;
	enabled: boolean;
	default: boolean;
	from: NamedHarnessFrom;
	program?: string;
	args?: string[];
	guard?: string;
	deny_protected?: boolean;
	/** The container harness's image for each inner harness, by its name. */
	images?: Record<string, string>;
	network?: string;
	login?: string;
	/** Folders outside the project its agents may read and write (ADR-0289). */
	outside?: string[];
	guard_capable?: boolean;
	ask_capable?: boolean;
	used_by: string[];
};

/**
 * One of the project's agents (ADR-0372 § 5): its key, such as planning.agent, the harness it names
 * or falls back to, the harness that resolves to, empty for none, its model, and whether its block
 * is on. action is the host action flai serve also needs on to start it, absent for an agent no
 * host action gates, and action_on whether that action is on for the project; an older flai sends
 * neither.
 */
export type AgentUse = {
	key: string;
	harness: string;
	resolved: string;
	model: string;
	enabled: boolean;
	action?: string;
	action_on?: boolean;
};

/** One check of a harness's probe (S-0946): passed, failed with its fix, or skipped with why. */
export type HarnessCheck = {
	name: string;
	state: 'passed' | 'failed' | 'skipped';
	detail: string;
	fix?: string;
};

/** What settings.harness_test answers: the harness, its type, whether no check failed, each check. */
export type HarnessProbe = {
	harness: string;
	type: string;
	passed: boolean;
	checks: HarnessCheck[];
};

/**
 * What settings.harness is asked (ADR-0367 § 4): add with type, clone, enabled, remove, and reset
 * each alone; or the settings to change, a field left out left as it is. everywhere saves every
 * project's entry, and is refused with add, clone, enabled, and remove.
 */
export type HarnessChange = HarnessProviderChange & {
	kind: 'harness';
	name: string;
	add?: true;
	type?: string;
	clone?: string;
	enabled?: boolean;
	remove?: true;
	reset?: true;
	program?: string;
	args?: string[];
	guard?: string;
	deny_protected?: boolean;
	everywhere?: true;
};

/** What settings.agent is asked for a command harness: the agents' name, and the command or null. */
export type AgentCommandChange = {
	kind: 'agent';
	name?: string;
	command?: string[] | null;
	everywhere?: true;
};

/** What settings.harness_test is asked: the harness of the project to probe. */
export type HarnessTestAsk = { kind: 'harness_test'; name: string };

/** The APIs a harness's provider may speak, in flai's order (manifest.ProviderAPIs). */
export const PROVIDER_APIS = ['anthropic-messages', 'openai-chat', 'openai-responses'] as const;

/** A harness's provider as its fields are typed: models one alias=name a line. */
export type HarnessProviderForm = {
	api: string;
	base_url: string;
	key_env: string;
	spend_key_env: string;
	models: string;
};

/** The form as the host has the harness's provider, every field empty where it carries none. */
export function harnessProviderForm(h?: HarnessProvider): HarnessProviderForm {
	return {
		api: h?.api ?? '',
		base_url: h?.base_url ?? '',
		key_env: h?.key_env ?? '',
		spend_key_env: h?.spend_key_env ?? '',
		models: configText(h?.models)
	};
}

/** Whether the host's harness carries any provider field, which Back to the defaults clears. */
export function carriesProvider(h?: HarnessProvider): boolean {
	return Boolean(
		h?.api || h?.base_url || h?.key_env || h?.spend_key_env || Object.keys(h?.models ?? {}).length
	);
}

/** What settings.harness is asked to set of the provider: a field left out leaves it as it is. */
export type HarnessProviderChange = {
	api?: string;
	base_url?: string;
	key_env?: string;
	spend_key_env?: string;
	models?: Record<string, string>;
};

/**
 * The provider fields the form changed from before, the host's: each one changed trimmed, an
 * emptied one "" and emptied models {}, which clear it; or, when a models line is not alias=name,
 * why.
 */
export function harnessProviderChange(
	before: HarnessProviderForm,
	now: HarnessProviderForm
): HarnessProviderChange | { error: string } {
	const change: HarnessProviderChange = {};
	for (const k of ['api', 'base_url', 'key_env', 'spend_key_env'] as const) {
		const typed = now[k].trim();
		if (typed !== before[k].trim()) change[k] = typed;
	}
	const parsed = parseConfig(now.models);
	if ('error' in parsed) return { error: `models: ${parsed.error}` };
	if (configText(parsed.config) !== before.models) change.models = parsed.config;
	return change;
}

/**
 * A project flai serve serves, or one below a folder named for import that it does not (S-0122):
 * from is registry, folder, or import; state is connected, connecting, not-connected,
 * unavailable, or not-running.
 */
export type ServedProject = {
	key: string;
	name: string;
	root: string;
	from?: 'registry' | 'folder' | 'import';
	/** The folder flai serve serves from that it is below, if any: removing it lists it as removed. */
	below?: string;
	state?: 'connected' | 'connecting' | 'not-connected' | 'unavailable' | 'not-running';
	since?: string;
	/** Why its last connection ended; `the dashboard refused this flai: unsigned peer: <why>` after a
	 * refusal as unsigned (S-0237), which health() says as the connection list does. */
	last_error?: string;
	/** Why it is unavailable, or why it is not served. */
	reason?: string;
	/** Not served because the operator removed it from below a folder; Serve brings it back (S-0123). */
	removed?: boolean;
	/** Whether the settings action is on for it, so that the dashboard may serve or remove it. */
	settings: boolean;
};

export type ProjectsView = {
	running: boolean;
	served: ServedProject[];
	unserved: ServedProject[];
	error?: string;
};

export type SettingsView = {
	/** Whether the dashboard may change this project's own settings. */
	here: boolean;
	/** Whether it may change the settings kept for every project. */
	everywhere: boolean;
	enable: string;
	enable_everywhere: string;
	host?: {
		actions: HostAction[];
		default_agent?: ManifestAgent | null;
		agent: {
			name: string;
			command: string[];
			harnesses: Record<string, Harness>;
			/** Where the name and the command that apply to the project come from (ADR-0261). */
			name_from?: AgentFrom;
			command_from?: AgentFrom;
			/** The host-wide fallback, every project's, that a project with no entry reads (ADR-0261). */
			everywhere?: { name: string; command: string[]; harnesses: Record<string, Harness> };
			/** The project's harnesses by name, Claude Code (Default) first (ADR-0367); absent before it. */
			named_harnesses?: NamedHarness[];
			/** The project's agents, each with the harness it resolves to (ADR-0372 § 5). */
			agents?: AgentUse[];
			/** How many agents the project has, the denominator of a harness's 3/5. */
			agents_count?: number;
			/** Why the agents could not be read, when the project's manifest cannot be. */
			agents_error?: string;
		};
		/**
		 * This project's own checks on this host, as settings.check and settings.checks_timeout write
		 * them (ADR-0341 §1, §2): no other project's, the time limit 0 while it sets none.
		 */
		checks: ChecksSetting;
		/**
		 * The host-wide list and time limit, present only while the host still holds either: no
		 * project's own, settled on the host by flai serve checks move or clear (ADR-0341 §4).
		 */
		checks_hostwide?: ChecksSetting;
		/** The manifest's checks:, null when it names none. */
		manifest_checks?: NamedCommand[] | null;
		/** The manifest's checks_timeout_minutes, 0 when it sets none. */
		manifest_checks_timeout_minutes?: number;
		/** Which checks and time limit this project's runs take, and where each came from. */
		checks_applies?: ChecksApplies;
		import_roots: string[];
		projects?: ProjectsView;
		mcp?: { running: boolean; url?: string; pid?: number };
		/** The project's shared paths, claims.shared in its manifest (S-0295, ADR-0096), as globs. */
		shared?: string[];
		/** The strategic agents' settings in the manifest (S-0229), present when the project opens. */
		strategic?: StrategicSettings;
		/**
		 * The hosts the dashboard accepts besides its own address (S-0489, ADR-0193), the host's
		 * dashboard.allowed_hosts, normalized and comma-separated; "" for none, absent from an older flai.
		 */
		allowed_hosts?: string;
		/** The host's reminder channel with no secret in it (S-1041); absent from an older flai. */
		notify?: NotifyShown;
		error?: string;
	};
};

/** The blocks of the manifest that hold the strategic agents' settings, a key's first segment. */
export type StrategicBlock = 'orchestration' | 'planning' | 'analysis' | 'digest';

/** The block of each built-in role's settings; a role a project defines has its own under roles. */
export const ROLE_BLOCKS: Readonly<Record<string, StrategicBlock>> = {
	orchestrator: 'orchestration',
	planner: 'planning',
	analyzer: 'analysis',
	curator: 'digest'
};

/**
 * What a strategic setting's value is, and so how it is edited. An interval is how often something
 * comes round, such as 2h or 1d, and a span a part of every day, such as 22:00-07:00 (ADR-0378).
 */
export type StrategicKind =
	'boolean' | 'choice' | 'number' | 'duration' | 'cron' | 'interval' | 'span' | 'agent' | 'text';

/** What a text input shows while it is empty, by the kind of the setting it edits. */
export const STRATEGIC_PLACEHOLDERS: Partial<Record<StrategicKind, string>> = {
	cron: '0 6 * * 1, or daily',
	duration: '168h',
	interval: '2h',
	span: '22:00-07:00'
};

/** How to write a value, for the kinds whose form a placeholder alone does not tell. */
export const STRATEGIC_HINTS: Partial<Record<StrategicKind, string>> = {
	interval: 'Minutes, hours, days, or weeks: 30m, 2h, 1d, or 1w.',
	span: 'From and to, in 24-hour time on the clock of the host flai runs on. A span that ends before it starts runs past midnight.'
};

/** One key flai manifest set writes, with its value in the manifest (settings.get, S-0229). */
export type StrategicSetting = {
	key: string;
	kind: StrategicKind;
	/** The values a choice or a boolean takes, in order. */
	values?: string[];
	/** The value in effect when the key is unset, as it would be written. */
	default?: string;
	/** A sentence on what the setting does. */
	meaning: string;
	/** For a permission of the orchestrator's, what can go wrong while it is on. */
	risk?: string;
	/** A number that is a count, a whole number. */
	whole?: boolean;
	/** The value as the manifest has it; absent when unset. */
	value?: boolean | string | number | ManifestAgent;
	set: boolean;
	/**
	 * For a permission of a role a project defines (S-0420), the calls its file lists under it, each
	 * tool or command as the file names it, one under a condition as "<call> when <condition>".
	 */
	allows?: string[];
};

/**
 * A role a project defines, as settings.get lists it (S-0420): its file's title, path, description,
 * and host action, and each key flai manifest set writes for it, roles.<name>.agent, the schedule its
 * trigger names, and roles.<name>.permissions.<p> for each permission its file declares.
 */
export type RoleSettings = {
	name: string;
	title: string;
	path: string;
	description: string;
	action: string;
	settings: StrategicSetting[];
};

/** settings.get's strategic block: each setting, and whether the dashboard may change them. */
export type StrategicSettings = {
	/** Whether the settings host action is on for this project. */
	editable: boolean;
	/** The command, run on the host in the project, that makes them editable. */
	enable: string;
	settings: StrategicSetting[];
	/** The roles the project defines, built-in ones left out; absent from a flai before S-0420. */
	roles?: RoleSettings[];
};

/** One field flai refused, and why. */
export type Refusal = { field: string; reason: string };

/** An agent setting as its fields are typed: harness, model, and config one key=value a line. */
export type AgentForm = { harness: string; model: string; config: string };

/** A block's settings as typed: a boolean as true or false, an agent by its fields, the rest as text. */
export type StrategicForm = { values: Record<string, string>; agents: Record<string, AgentForm> };

/**
 * What settings.manifest is asked: the keys to write with their values, a command as its argument
 * list (S-0586), and the keys to remove.
 */
export type ManifestChange = {
	set: Record<string, boolean | number | string | string[] | Agent | BuildComponent[]>;
	unset: string[];
};

/**
 * One of the kluster: block's components (ADR-0263): its name, a DNS label, and the argument list
 * that builds its images, run as the deploy's step build-<name>.
 */
export type BuildComponent = { name: string; build: string[] };

/** A component as the page edits it: its name, and its build one argument a line. */
export type ComponentRow = { name: string; build: string };

/** The rows of the components the manifest has; none when the value is not a list of them. */
export function componentRows(value: unknown): ComponentRow[] {
	if (!Array.isArray(value)) return [];
	return value
		.filter(
			(c): c is BuildComponent =>
				!!c && typeof c === 'object' && typeof (c as BuildComponent).name === 'string'
		)
		.map((c) => ({ name: c.name, build: lines(Array.isArray(c.build) ? c.build : []) }));
}

/**
 * The components the rows say, as settings.manifest takes them: each name trimmed, each build an
 * argument list, a row left wholly empty dropped. A row with only a name or only a build is kept,
 * for flai to refuse with its reason.
 */
export function componentList(rows: ComponentRow[]): BuildComponent[] {
	return rows
		.map((r) => ({ name: r.name.trim(), build: argv(r.build) }))
		.filter((c) => c.name !== '' || c.build.length > 0);
}

/** Whether two lists of components say the same, in the same order. */
export function sameComponents(a: BuildComponent[], b: BuildComponent[]): boolean {
	return (
		a.length === b.length &&
		a.every(
			(c, i) =>
				c.name === b[i].name &&
				c.build.length === b[i].build.length &&
				c.build.every((x, j) => x === b[i].build[j])
		)
	);
}

/** The settings of one block, in catalog order. */
export function inBlock(s: StrategicSettings, block: StrategicBlock): StrategicSetting[] {
	return s.settings.filter((x) => x.key.split('.')[0] === block);
}

/**
 * The settings panel of a block, or of a role by name: a built-in role's is its block's, and a role
 * the project defines has the settings its roles entry lists, none when flai lists it not. id names
 * the panel, prefix is what every key of it begins with, and title is its heading.
 */
export type SettingsPanel = {
	id: string;
	title: string;
	prefix: string;
	rows: StrategicSetting[];
};

const BLOCK_TITLES: Record<StrategicBlock, string> = {
	orchestration: "The orchestrator's settings",
	planning: "The planner's settings",
	analysis: "The analyzer's settings",
	digest: "The curator's settings"
};

export function settingsPanel(
	s: StrategicSettings,
	of: { block: StrategicBlock } | { role: string }
): SettingsPanel {
	const role = 'role' in of ? of.role : '';
	const block =
		'block' in of ? of.block : Object.hasOwn(ROLE_BLOCKS, role) ? ROLE_BLOCKS[role] : undefined;
	if (block)
		return { id: block, title: BLOCK_TITLES[block], prefix: `${block}.`, rows: inBlock(s, block) };
	return {
		id: role,
		title: `The ${role.replaceAll('-', ' ')}'s settings`,
		prefix: `roles.${role}.`,
		rows: s.roles?.find((r) => r.name === role)?.settings ?? []
	};
}

/** The form as the manifest has the settings: an unset key is empty, so that its default shows. */
export function strategicForm(settings: StrategicSetting[]): StrategicForm {
	const form: StrategicForm = { values: {}, agents: {} };
	for (const s of settings) {
		if (s.kind === 'agent') {
			const a = (s.value ?? {}) as Agent;
			form.agents[s.key] = {
				harness: a.harness ?? '',
				model: a.model ?? '',
				config: configText(a.config)
			};
		} else if (s.kind === 'boolean') {
			form.values[s.key] = String(s.value ?? s.default === 'true');
		} else {
			form.values[s.key] = s.value === undefined || s.value === null ? '' : String(s.value);
		}
	}
	return form;
}

/**
 * The change from before to now: only the keys whose fields changed, an emptied one as an unset; or,
 * for what cannot be sent at all (a number that is not one, a config line that is not key=value),
 * each field and why.
 */
export function strategicChange(
	settings: StrategicSetting[],
	before: StrategicForm,
	now: StrategicForm
): ManifestChange | { refused: Refusal[] } {
	const change: ManifestChange = { set: {}, unset: [] };
	const refused: Refusal[] = [];
	for (const s of settings) {
		if (s.kind === 'agent') {
			const b = before.agents[s.key];
			const n = now.agents[s.key];
			if (!n || (b && b.harness === n.harness && b.model === n.model && b.config === n.config))
				continue;
			const parsed = parseConfig(n.config);
			if ('error' in parsed) {
				refused.push({ field: s.key, reason: `config: ${parsed.error}` });
				continue;
			}
			const was = s.value as ManifestAgent | undefined;
			const on = was?.enabled !== false;
			const agent = agentBlock(n.harness, n.model, parsed.config, was?.roles, on);
			if (agent) change.set[s.key] = agent;
			else change.unset.push(s.key);
			continue;
		}
		const typed = (now.values[s.key] ?? '').trim();
		if (typed === (before.values[s.key] ?? '').trim()) continue;
		if (s.kind === 'boolean') change.set[s.key] = typed === 'true';
		else if (typed === '') change.unset.push(s.key);
		else if (s.kind === 'number') {
			const n = Number(typed);
			if (Number.isFinite(n)) change.set[s.key] = n;
			else refused.push({ field: s.key, reason: `"${typed}" is not a number` });
		} else change.set[s.key] = typed;
	}
	return refused.length ? { refused } : change;
}

/**
 * A strategic agent block as flai manifest set writes it whole: the fields, with the roles it had,
 * and enabled false while it is to be off, since a block written without it is on (ADR-0372 § 4);
 * undefined when it says nothing, which unsets the key.
 */
export function agentBlock(
	harness: string,
	model: string,
	config: Record<string, string>,
	roles: Record<string, Role> | undefined,
	on: boolean
): ManifestAgent | undefined {
	const agent: ManifestAgent | undefined = agentFrom(harness, model, config, roles);
	return on ? agent : { ...agent, enabled: false };
}

/** Whether a change changes nothing. */
export function unchanged(c: ManifestChange): boolean {
	return Object.keys(c.set).length === 0 && c.unset.length === 0;
}

/** What /api/settings is posted to write keys of the manifest, settings.manifest's change. */
export type ManifestRequest = {
	kind: 'manifest';
	set?: ManifestChange['set'];
	unset?: string[];
};

/** What /api/settings is posted to replace the project's default agent whole, null removing it. */
export type DefaultAgentRequest = { kind: 'default_agent'; agent: Agent | null };

/** What /api/settings is posted to turn a host action on or off for this project, settings.action. */
export type ActionRequest = { kind: 'action'; action: string; on: boolean };

/** One change the Agents page posts to /api/settings. */
export type AgentSettingsRequest = ManifestRequest | DefaultAgentRequest | ActionRequest;

/** settings.manifest's request for a change, an empty set or unset left out. */
export function manifestRequest(c: ManifestChange): ManifestRequest {
	const r: ManifestRequest = { kind: 'manifest' };
	if (Object.keys(c.set).length) r.set = c.set;
	if (c.unset.length) r.unset = c.unset;
	return r;
}

/**
 * The host action that gates a manual tier's runs, from flai serve's schedule and from the Tests
 * page (ADR-0391 §5); the Features page turns it on.
 */
export const MANUAL_TESTS_ACTION = 'manual-tests';

/** A finding of a test run as flai test gives it (Go's verify.Finding); each field may be absent. */
export type TestFinding = { name?: string; path?: string; line?: number; message?: string };

/** A manual tier's last run kept under .flai-cache/tests/<tier> (ADR-0391 §2). */
export type ManualRun = {
	passed: boolean;
	started_at: string;
	ended_at: string;
	/** The first findings across the run's tiers. */
	findings: TestFinding[];
	/** How many findings past those; absent for none. */
	omitted?: number;
	/** The run's last.log from the project's root; absent when the run kept none. */
	log?: string;
};

/** A manual tier as flai test --manual lists it (tests.manual, ADR-0391 §6). */
export type ManualTier = {
	name: string;
	suite: string;
	/** What a run by name runs. */
	command: string[];
	/** Its test_schedules entry, "" for none. */
	schedule: string;
	/** When the schedule next comes round; absent with none, or while test_schedules is invalid. */
	next?: string;
	/** Whether a run of the tier is under way, whoever started it. */
	running: boolean;
	/** Its last run; absent when none is kept. */
	last?: ManualRun;
};

/** tests.manual's answer: the manual tiers in the manifest's order, and what kept it from whole. */
export type ManualTiers = { tiers: ManualTier[]; problems: string[] };

/** GET /api/tests: the manual tiers, and whether the manual-tests host action is on. */
export type TestsView = ManualTiers & { manual_tests_enabled: boolean };

/** One tier of a run as flai test --json gives it (Go's verify.TierResult). */
export type TierRunTier = {
	name: string;
	state: string;
	findings?: TestFinding[];
	omitted?: number;
	log?: string;
};

/** A run of a tier by name, test.run's answer: whether it passed, and each tier with its state. */
export type TierRun = { passed: boolean; tiers: TierRunTier[] };

/** POST /api/tests/run: the manual tiers read again after the run, with the run as ran. */
export type TestsRan = TestsView & { ran: TierRun };

/**
 * settings.manifest's request that sets a manual tier's schedule, test_schedules.<tier>, to a
 * five-field cron expression in UTC or daily, or removes it when the schedule is empty.
 */
export function testScheduleRequest(tier: string, schedule: string): ManifestRequest {
	const key = `test_schedules.${tier}`;
	const value = schedule.trim();
	return manifestRequest(value ? { set: { [key]: value }, unset: [] } : { set: {}, unset: [key] });
}

/**
 * What a run of a manual tier spends, by its name alone, since tests.manual gives no figure: the
 * gateway tier's paid checks (scripts/gateway-smoke.sh); undefined for a tier of no known cost.
 */
export function tierSpend(tier: string): string | undefined {
	return tier === 'gateway'
		? 'about 0.09 USD at OpenRouter a run, capped by FLAI_TEST_GATEWAY_BUDGET'
		: undefined;
}

/** A command as the page edits it: one argument a line, so that nothing is quoted or split. */
export function lines(list: string[] | undefined): string {
	return (list ?? []).join('\n');
}

/** The argument list of a command written one argument a line; blank lines are dropped. */
export function argv(text: string): string[] {
	return text
		.split('\n')
		.map((l) => l.replace(/\r$/, ''))
		.filter((l) => l.trim() !== '');
}

/**
 * One entry flai shared check reports (S-0295): a path given, or an entry of a story's claim, and
 * the first shared path's pattern it lies wholly inside, if any.
 */
export type SharedCheck = {
	entry: string;
	/** The entry as it is matched: a component read as its path, without ./ or a trailing /. */
	path: string;
	shared: boolean;
	pattern?: string;
	/** The story whose claim the entry is, when a story was checked. */
	story?: string;
};

/** What settings.shared_check is asked for the text typed: a story's claim for its ID, else a path. */
export function sharedQuery(text: string): { story: string } | { paths: string[] } {
	const t = text.trim();
	return /^[Ss]-\d+$/.test(t) ? { story: t } : { paths: [t] };
}

/**
 * flai's refusal of a shared path without the manifest's absolute path it begins with, which says
 * nothing on the page: `/…/system-flow.yaml: cannot add "x" to claims.shared: …` reads from cannot.
 */
export function sharedRefusal(text: string): string {
	return text.replace(/^\S*system-flow\.yaml: /, '');
}

/**
 * A sub-project of this project (S-0491): an entry of its manifest's projects as project.info
 * answers it, its name, its folder relative to the repository root, its kind, and its tags.
 */
export type SubProject = { name: string; path: string; kind: string; tags?: string[] };

/** The kinds of sub-project flai knows, suggested beside the kind field; flai checks what is sent. */
export const SUBPROJECT_KINDS = [
	'go',
	'node',
	'python',
	'rust',
	'sveltekit',
	'svelte',
	'template'
] as const;

/** A sub-project as its fields are typed: tags separated by commas. */
export type SubProjectForm = { name: string; path: string; kind: string; tags: string };

/** The form as the manifest has the sub-project, or an empty one for a new sub-project. */
export function subprojectForm(p?: SubProject): SubProjectForm {
	return {
		name: p?.name ?? '',
		path: p?.path ?? '',
		kind: p?.kind ?? '',
		tags: (p?.tags ?? []).join(', ')
	};
}

/** The tags typed, separated by commas, each trimmed, an empty one dropped. */
export function tagList(text: string): string[] {
	return text
		.split(',')
		.map((t) => t.trim())
		.filter((t) => t !== '');
}

/**
 * What settings.subproject is asked, without the settings kind: the sub-project's kind goes as
 * subproject_kind, which /api/settings sends to flai as kind, since kind names the setting.
 */
export type SubProjectChange = {
	op: 'add' | 'set' | 'remove';
	name: string;
	new_name?: string;
	path?: string;
	subproject_kind?: string;
	tags?: string[];
};

/** The add the form asks for: a path left empty is the name's folder, flai's default. */
export function subprojectAdd(form: SubProjectForm): SubProjectChange {
	const change: SubProjectChange = {
		op: 'add',
		name: form.name.trim(),
		subproject_kind: form.kind.trim()
	};
	if (form.path.trim()) change.path = form.path.trim();
	const tags = tagList(form.tags);
	if (tags.length) change.tags = tags;
	return change;
}

/**
 * The set the form asks for of the sub-project as the manifest has it: only the keys that changed,
 * tags as the whole list, [] clearing them; null when nothing changed. A name, path, or kind
 * emptied is no change, since flai keeps each that is not sent.
 */
export function subprojectSet(p: SubProject, form: SubProjectForm): SubProjectChange | null {
	const change: SubProjectChange = { op: 'set', name: p.name };
	const name = form.name.trim();
	const path = form.path.trim();
	const kind = form.kind.trim();
	if (name && name !== p.name) change.new_name = name;
	if (path && path !== p.path) change.path = path;
	if (kind && kind !== p.kind) change.subproject_kind = kind;
	const tags = tagList(form.tags);
	if (tags.join(',') !== (p.tags ?? []).join(',')) change.tags = tags;
	return Object.keys(change).length > 2 ? change : null;
}

/** Why the dashboard refused a project's flai as unsigned (S-0237), as /api/projects gives it. */
export type FlaiRefusal = {
	/** When, as an ISO timestamp. */
	at: string;
	/** `missing stamp`, `invalid signature`, or `wrong component <name>`. */
	reason: string;
	/** The version that flai named, or empty when it named none. */
	flai: string;
};

/** What the connection list reads of a project's flai (S-0237), from /api/projects. */
export type FlaiTrust = {
	connected: boolean;
	/** Whether the connected flai's release stamp verified; absent while not connected. */
	signed?: boolean;
	/** The last flai the dashboard refused for the project, until a signed one connects. */
	refused?: FlaiRefusal;
};

/** The words a refused project's label carries. */
export const REFUSED_LABEL = 'refused: unsigned flai';

/**
 * A few words on whether a project's flai is signed: signed or unsigned while connected, the
 * refusal while not and the dashboard refused it, else nothing to say.
 */
export function trust(p: FlaiTrust): string {
	if (p.connected) return p.signed === undefined ? '' : p.signed ? 'signed' : 'unsigned';
	return p.refused ? REFUSED_LABEL : '';
}

/** A refusal with its reason and the version that flai named, for the list of why. */
export function refusalText(r: FlaiRefusal): string {
	return `${REFUSED_LABEL}: ${r.reason}${r.flai ? ` (flai ${r.flai})` : ''}`;
}

/** How flai words a connection the dashboard closed as unsigned, before the reason. */
const REFUSED_BY_DASHBOARD = 'the dashboard refused this flai: unsigned peer: ';

/** What a served project's state says, in a few words. */
export function health(p: ServedProject): string {
	switch (p.state) {
		case 'connected':
			return p.since ? `connected since ${localTime(p.since)}` : 'connected';
		case 'not-connected':
			if (p.last_error?.startsWith(REFUSED_BY_DASHBOARD))
				return `not connected: ${REFUSED_LABEL}: ${p.last_error.slice(REFUSED_BY_DASHBOARD.length)}`;
			return `not connected: ${p.last_error ?? 'no answer yet'}`;
		case 'unavailable':
			return `not served: ${p.reason ?? 'unavailable'}`;
		case 'not-running':
			return 'flai serve is not running';
		default:
			return 'connecting';
	}
}

/** The heading of the manifest's checks, with its checks_timeout_minutes when it sets one. */
export function manifestChecksTitle(h: NonNullable<SettingsView['host']>): string {
	const minutes = h.manifest_checks_timeout_minutes;
	return `The manifest's checks:${minutes ? `, a time limit of ${minutes} minutes` : ''}`;
}

/** What the page says while the project sets no checks of its own on the host. */
export function ownChecksNone(h: NonNullable<SettingsView['host']>): string {
	const manifest = h.manifest_checks ?? [];
	let used = '';
	if (manifest.length) used = `: the manifest's are used (${checkNames(manifest)})`;
	return `None set for this project on this host${used}.`;
}

/**
 * The settings host action off, as Refusal.svelte draws it (S-1036): that it is turned on only in
 * a shell on the host, with Why, the operators guide's reason (ADR-0039), and no command. message is
 * the page's own sentence, naming none; enable, the command, is kept for a reader of it and never
 * shown; hostwide, that it must be on for every project.
 */
export function settingsOff(message = '', enable = '', hostwide = false): HostRefusal {
	return {
		message,
		actions: [],
		action: 'settings',
		...(enable ? { enable } : {}),
		...(hostwide ? { hostwide: true } : {})
	};
}

/**
 * A failed write's refusal, read with refusalOf, when it refuses for a host action, by the actions
 * that resolve it or the host action it names, for Refusal.svelte to draw; else undefined, for a
 * refusal said in its words alone.
 */
export function ofHostAction(r: HostRefusal): HostRefusal | undefined {
	return r.action || r.actions.length ? r : undefined;
}

/**
 * Whether the page may change a setting of this kind, and if not the refusal Refusal.svelte draws,
 * the settings host action off, here or for every project, and the command that allows it, which
 * the page no longer shows (S-1036). A PER_PROJECT setting saved for every project, everywhere,
 * needs what a HOSTWIDE one does, and so does a PROJECT_CHECKS one, which changes this project's
 * alone. With no view read yet nothing may be changed.
 */
export function allowed(
	view: SettingsView | null | undefined,
	kind: SettingsKind,
	everywhere = false
): { ok: boolean; enable: string; refusal: HostRefusal } {
	if (!view) return { ok: false, enable: '', refusal: settingsOff() };
	const forEvery = everywhere && PER_PROJECT.includes(kind);
	const hostwide = HOSTWIDE.includes(kind) || PROJECT_CHECKS.includes(kind) || forEvery;
	const enable = hostwide ? view.enable_everywhere : view.enable;
	return {
		ok: hostwide ? view.everywhere : view.here,
		enable,
		refusal: settingsOff('', enable, hostwide)
	};
}
