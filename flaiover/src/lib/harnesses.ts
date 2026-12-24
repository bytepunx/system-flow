// The Harnesses page's model (S-0948): the project's named harnesses as tiles with the agents that
// use them, the tabs of settings each harness's type takes, the change each action sends to
// /api/settings, and a probe's checks laid beside the fields they name. Pure: no I/O.
import {
	DEFAULT_HARNESS,
	HARNESS_TYPES,
	PROVIDER_APIS,
	allowed,
	argv,
	harnessProviderChange,
	harnessProviderForm,
	lines,
	type AgentCommandChange,
	type AgentUse,
	type HarnessCheck,
	type HarnessChange,
	type HarnessProbe,
	type HarnessProviderForm,
	type HarnessTestAsk,
	type NamedHarness,
	type Refusal,
	type SettingsView
} from '$lib/settings';
import { configText } from '$lib/agent';
import type { Refusal as HostRefusal } from '$lib/refusal';

/** The search parameter of the page's address that holds the selected harness. */
export const HARNESS_PARAM = 'harness';

/** The search parameter that holds the selected tab, the Tabs component's default. */
export const TAB_PARAM = 'tab';

/** The most characters a harness's name has (config.MaxHarnessName). */
export const MAX_HARNESS_NAME = 64;

/** A harness as its rail tile shows it: its name, type, whether it is on, and who uses it. */
export type HarnessTile = {
	name: string;
	type: string;
	enabled: boolean;
	/** Whether it is Claude Code (Default), which every project lists and never removes. */
	isDefault: boolean;
	/** How many of the project's agents use it, and how many agents the project has. */
	used: number;
	total: number;
	/** used/total, such as 3/5. */
	count: string;
	/** The keys of the agents that use it, as used_by lists them. */
	agents: string[];
	/** The tooltip over the count, naming those agents. */
	tooltip: string;
};

/** What an agent's key reads as on the page: its role, or the role a project defines. */
export function agentLabel(key: string): string {
	const builtIn: Record<string, string> = {
		agent: 'story agent',
		'planning.agent': 'planner',
		'orchestration.agent': 'orchestrator',
		'analysis.agent': 'analyzer',
		'digest.agent': 'curator'
	};
	if (Object.hasOwn(builtIn, key)) return builtIn[key];
	const storyRole = /^agent\.roles\.(.+)$/.exec(key);
	if (storyRole) return storyRole[1];
	const defined = /^roles\.(.+)\.agent$/.exec(key);
	return defined ? defined[1] : key;
}

/** The names of the agents with these keys, a disabled one marked off, for a sentence. */
export function agentNames(keys: string[], agents: AgentUse[] = []): string {
	return keys
		.map((k) => {
			const off = agents.find((a) => a.key === k)?.enabled === false;
			return off ? `${agentLabel(k)} (off)` : agentLabel(k);
		})
		.join(', ');
}

/** The project's harnesses from settings.get, Claude Code (Default) first; none from older flai. */
export function namedHarnesses(view: SettingsView | null | undefined): NamedHarness[] {
	return view?.host?.agent.named_harnesses ?? [];
}

/** The rail's tiles, in the project's order, each with its used/total and the agents using it. */
export function harnessTiles(view: SettingsView | null | undefined): HarnessTile[] {
	const agent = view?.host?.agent;
	const agents = agent?.agents ?? [];
	const total = agent?.agents_count ?? agents.length;
	const unknown = agent?.agents_error;
	return namedHarnesses(view).map((h) => {
		const keys = h.used_by ?? [];
		let tooltip = keys.length ? `Used by ${agentNames(keys, agents)}` : 'No agent uses it';
		if (unknown) tooltip = `Which agents use it cannot be read: ${unknown}`;
		return {
			name: h.name,
			type: h.type,
			enabled: h.enabled,
			isDefault: h.default || h.name === DEFAULT_HARNESS,
			used: keys.length,
			total,
			count: `${keys.length}/${total}`,
			agents: keys,
			tooltip
		};
	});
}

/** The tabs of a harness's settings, in the order the pane shows them. */
export type HarnessGroupId = 'general' | 'program' | 'permissions' | 'container' | 'provider';

/** The keys of the fields the pane shows, each its form's. */
export type HarnessFieldKey =
	| 'name'
	| 'type'
	| 'enabled'
	| 'program'
	| 'args'
	| 'agent_name'
	| 'command'
	| 'guard'
	| 'deny_protected'
	| 'outside'
	| 'images'
	| 'network'
	| 'login'
	| 'api'
	| 'base_url'
	| 'key_env'
	| 'spend_key_env'
	| 'models';

/** One field of a tab: how it is typed, and whether the page can change it or only show it. */
export type HarnessField = {
	key: HarnessFieldKey;
	label: string;
	/** text, one line; lines, one value a line; pairs, one key=value a line; select; checkbox. */
	input: 'text' | 'lines' | 'pairs' | 'select' | 'checkbox';
	/** The values a select takes, the first the default. */
	options?: { value: string; label: string }[];
	placeholder?: string;
	/** Whether a save sends it; a field the host API does not set is shown with its command. */
	editable: boolean;
	/** For a field shown but not changed here, the command on the host that changes it. */
	command?: string;
	/** Saved through settings.agent, the host's command, rather than settings.harness. */
	via?: 'agent';
};

/** A tab of a harness's settings and its fields. */
export type HarnessGroup = { id: HarnessGroupId; label: string; fields: HarnessField[] };

/** The name in double quotes as a shell reads them, for a command shown on the page. */
export function shellName(name: string): string {
	return `"${name.replace(/[\\"$`]/g, (c) => `\\${c}`)}"`;
}

/** The command that sets a harness's settings on the host, its name quoted. */
export function harnessCommand(name: string): string {
	return `flai serve agent harness ${shellName(name)}`;
}

/** Whether a type is one flai has an adapter for. */
export function knownType(type: string): boolean {
	return (HARNESS_TYPES as readonly string[]).includes(type);
}

/** The Program tab of a harness that runs its own program. */
const PROGRAM_FIELDS: HarnessField[] = [
	{ key: 'program', label: "program; empty, the adapter's", input: 'text', editable: true },
	{
		key: 'args',
		label: 'arguments: what its agent may do, one a line',
		input: 'lines',
		editable: true
	}
];

/** The Program tab of a command harness: the host's agents' name and command, settings.agent's. */
const COMMAND_FIELDS: HarnessField[] = [
	{
		key: 'agent_name',
		label: 'name: agents work as name-S-0001',
		input: 'text',
		placeholder: 'agent',
		editable: true,
		via: 'agent'
	},
	{
		key: 'command',
		label: "the host's command, one argument a line; {story}, {root}, {model}, {harness} replaced",
		input: 'lines',
		editable: true,
		via: 'agent'
	}
];

/** The APIs the provider's api takes, none first. */
const API_OPTIONS = [
	{ value: '', label: 'none' },
	...PROVIDER_APIS.map((a) => ({ value: a, label: a }))
];

/**
 * The tabs a harness's type takes and the fields in each: General for every harness; Program,
 * Permissions, and Provider for each type flai has an adapter for; Container for a container
 * harness alone. A command harness's program is the host's command, saved with settings.agent.
 * The images, network, login, and outside folders settings.harness does not set are shown with
 * the command that sets them.
 */
export function harnessGroups(h: Pick<NamedHarness, 'name' | 'type'>): HarnessGroup[] {
	const cmd = harnessCommand(h.name);
	const general: HarnessGroup = {
		id: 'general',
		label: 'General',
		fields: [
			{ key: 'name', label: 'name', input: 'text', editable: false },
			{
				key: 'type',
				label: 'type: the adapter it runs, which does not change once it is added',
				input: 'text',
				editable: false
			},
			{
				key: 'enabled',
				label: 'enabled: agents on it may start',
				input: 'checkbox',
				editable: true
			}
		]
	};
	if (!knownType(h.type)) return [general];
	const program: HarnessGroup = {
		id: 'program',
		label: 'Program',
		fields: h.type === 'command' ? COMMAND_FIELDS : PROGRAM_FIELDS
	};
	const permissions: HarnessGroup = {
		id: 'permissions',
		label: 'Permissions',
		fields: [
			{
				key: 'guard',
				label: 'guard',
				input: 'select',
				options: [
					{ value: '', label: 'flai guard (default)' },
					{ value: 'none', label: 'none' }
				],
				editable: true
			},
			{ key: 'deny_protected', label: 'deny_protected', input: 'checkbox', editable: true },
			{
				key: 'outside',
				label: 'folders outside the project its agents may read and write, one a line',
				input: 'lines',
				editable: false,
				command: `${cmd} --outside <folder>`
			}
		]
	};
	const groups = [general, program, permissions];
	if (h.type === 'container')
		groups.push({
			id: 'container',
			label: 'Container',
			fields: [
				{
					key: 'images',
					label: 'images, one inner harness=image a line',
					input: 'pairs',
					editable: false,
					command: `${cmd} --image <inner>=<image>`
				},
				{
					key: 'network',
					label: "network: the Docker network its agents join; empty, Docker's bridge",
					input: 'text',
					editable: false,
					command: `${cmd} --network <name>`
				},
				{
					key: 'login',
					label: 'login: the folder holding your Claude login, mounted read-only',
					input: 'text',
					editable: false,
					command: `${cmd} --login <folder>`
				}
			]
		});
	groups.push({
		id: 'provider',
		label: 'Provider',
		fields: [
			{
				key: 'api',
				label: 'api',
				input: 'select',
				options: API_OPTIONS,
				editable: true
			},
			{
				key: 'base_url',
				label: 'base URL',
				input: 'text',
				placeholder: 'http://127.0.0.1:4000',
				editable: true
			},
			{
				key: 'key_env',
				label: 'key_env: the variable that holds its key',
				input: 'text',
				placeholder: 'LITELLM_API_KEY',
				editable: true
			},
			{
				key: 'spend_key_env',
				label: "spend_key_env: its spend key's variable",
				input: 'text',
				placeholder: 'LITELLM_MASTER_KEY',
				editable: true
			},
			{
				key: 'models',
				label: 'models, one alias=name a line; emptied, the aliases are cleared',
				input: 'pairs',
				placeholder: 'opus=anthropic/claude-opus-5-5',
				editable: true
			}
		]
	});
	return groups;
}

/** The tab that holds a field, or undefined when the harness's tabs do not show it. */
export function groupOf(
	h: Pick<NamedHarness, 'name' | 'type'>,
	field: string
): HarnessGroupId | undefined {
	return harnessGroups(h).find((g) => g.fields.some((f) => f.key === field))?.id;
}

/** A harness's fields as typed: lists one value a line, maps one key=value a line. */
export type HarnessForm = HarnessProviderForm & {
	name: string;
	type: string;
	enabled: boolean;
	program: string;
	args: string;
	agent_name: string;
	command: string;
	guard: string;
	deny_protected: boolean;
	outside: string;
	images: string;
	network: string;
	login: string;
};

/** The host's command and agents' name, which a command harness's Program tab shows. */
export type HostCommand = { name: string; command: string[] };

/** The form as the host has the harness, a field it does not set empty, so its default stands. */
export function harnessForm(h: NamedHarness, host?: HostCommand): HarnessForm {
	return {
		name: h.name,
		type: h.type,
		enabled: h.enabled,
		program: h.program ?? '',
		args: lines(h.args),
		agent_name: host?.name ?? '',
		command: lines(host?.command),
		guard: h.guard ?? '',
		deny_protected: h.deny_protected ?? false,
		outside: lines(h.outside),
		images: configText(h.images),
		network: h.network ?? '',
		login: h.login ?? '',
		...harnessProviderForm(h)
	};
}

/** What a save sends, in order: each body is one POST to /api/settings. */
export type HarnessSave = (HarnessChange | AgentCommandChange)[];

/**
 * What Save sends for the form changed from before, the host's: the settings changed, as one
 * settings.harness change; the host's name or command changed, for a command harness, as one
 * settings.agent change, an emptied command null, which removes it; and enabled changed, as its own
 * settings.harness change, since flai takes it alone. An empty list when nothing changed; or, for a
 * models line that is not alias=name, the field and why.
 */
export function saveChanges(
	before: HarnessForm,
	now: HarnessForm,
	everywhere = false
): HarnessSave | { refused: Refusal[] } {
	const name = before.name;
	const scope: { everywhere?: true } = everywhere ? { everywhere: true } : {};
	const out: HarnessSave = [];
	const provider = harnessProviderChange(before, now);
	if ('error' in provider) return { refused: [{ field: 'models', reason: provider.error }] };
	const settings: HarnessChange = { kind: 'harness', name, ...provider };
	if (before.type !== 'command') {
		if (now.program.trim() !== before.program.trim()) settings.program = now.program.trim();
		const args = argv(now.args);
		if (args.join('\n') !== argv(before.args).join('\n')) settings.args = args;
	}
	if (now.guard !== before.guard) settings.guard = now.guard;
	if (now.deny_protected !== before.deny_protected) settings.deny_protected = now.deny_protected;
	if (Object.keys(settings).length > 2) out.push({ ...settings, ...scope });
	if (before.type === 'command') {
		const agent: AgentCommandChange = { kind: 'agent' };
		if (now.agent_name.trim() && now.agent_name.trim() !== before.agent_name.trim())
			agent.name = now.agent_name.trim();
		const command = argv(now.command);
		if (command.join('\n') !== argv(before.command).join('\n'))
			agent.command = command.length ? command : null;
		if (Object.keys(agent).length > 1) out.push({ ...agent, ...scope });
	}
	if (now.enabled !== before.enabled) out.push(enableChange(name, now.enabled));
	return out;
}

/** A control character, as Go's unicode.IsControl has them: C0, DEL, and C1. */
// eslint-disable-next-line no-control-regex -- a control character is what is refused
const CONTROL = /[\u0000-\u001f\u007f-\u009f]/;

/**
 * Why a harness name is refused, as config.CheckHarnessName refuses it, or '' when it is taken:
 * 1 to 64 characters, no control character, no leading or trailing space, no leading "-".
 */
export function harnessNameProblem(name: string): string {
	const n = [...name].length;
	let problem = '';
	if (name === '') problem = 'is empty';
	else if (n > MAX_HARNESS_NAME) problem = `is ${n} characters long`;
	else if (CONTROL.test(name)) problem = 'holds a control character';
	else if (name.trim() !== name) problem = 'starts or ends with a space';
	else if (name.startsWith('-')) problem = 'starts with "-", which reads as a flag';
	if (!problem) return '';
	return `${problem}: name a harness with 1 to ${MAX_HARNESS_NAME} characters, no control character, no leading or trailing space, and no leading "-", such as "Claude Code (fast)"`;
}

/** Why a new harness's name is refused, a name the project lists already among them, or ''. */
function newNameProblem(name: string, taken: string[]): string {
	const problem = harnessNameProblem(name);
	if (problem) return problem;
	return taken.includes(name) ? `this project lists a harness named "${name}" already` : '';
}

/**
 * What Add harness sends for the name and type typed, the name trimmed; or each field refused and
 * why, before anything is sent: a name flai refuses or the project lists, a type no adapter has.
 */
export function addChange(
	form: { name: string; type: string },
	taken: string[] = []
): HarnessChange | { refused: Refusal[] } {
	const name = form.name.trim();
	const refused: Refusal[] = [];
	const problem = newNameProblem(name, taken);
	if (problem) refused.push({ field: 'name', reason: problem });
	if (!knownType(form.type))
		refused.push({
			field: 'type',
			reason: form.type
				? `type "${form.type}" is no adapter's: give one of ${HARNESS_TYPES.join(', ')}`
				: `give the adapter the harness runs: one of ${HARNESS_TYPES.join(', ')}`
		});
	if (refused.length) return { refused };
	return { kind: 'harness', name, add: true, type: form.type };
}

/** What Clone sends to copy a harness under the new name typed, trimmed; or why it is refused. */
export function cloneChange(
	name: string,
	newName: string,
	taken: string[] = []
): HarnessChange | { refused: Refusal[] } {
	const clone = newName.trim();
	const problem = newNameProblem(clone, taken);
	if (problem) return { refused: [{ field: 'clone', reason: problem }] };
	return { kind: 'harness', name, clone };
}

/** What Enable or Disable sends. */
export function enableChange(name: string, on: boolean): HarnessChange {
	return { kind: 'harness', name, enabled: on };
}

/** What Delete sends, once the operator has said yes. */
export function removeChange(name: string): HarnessChange {
	return { kind: 'harness', name, remove: true };
}

/** What Back to the defaults sends: the entry's settings cleared, its provider among them. */
export function resetChange(name: string, everywhere = false): HarnessChange {
	const change: HarnessChange = { kind: 'harness', name, reset: true };
	return everywhere ? { ...change, everywhere: true } : change;
}

/** What Test sends. */
export function testChange(name: string): HarnessTestAsk {
	return { kind: 'harness_test', name };
}

/** Whether Delete may remove a harness, and if not why, as flai would refuse it. */
export function deleteState(
	h: NamedHarness,
	agents: AgentUse[] = []
): { allowed: boolean; reason: string } {
	if (h.default || h.name === DEFAULT_HARNESS)
		return {
			allowed: false,
			reason: `${DEFAULT_HARNESS} is every project's and is not removed: disable it instead`
		};
	if (h.from !== 'project')
		return {
			allowed: false,
			reason:
				"This project reads it from every project's settings and has no entry of its own to remove: disable it here instead"
		};
	if (h.used_by?.length)
		return {
			allowed: false,
			reason: `Used by ${agentNames(h.used_by, agents)}: point each at another harness on the Agents page first`
		};
	return { allowed: true, reason: '' };
}

/** What Delete asks before it removes a harness. */
export function removeQuestion(name: string): string {
	return `Remove the harness ${name} from this project? Its settings are lost.`;
}

/**
 * Whether the page may change harnesses, and if not what it says, naming no command, and the
 * refusal Refusal.svelte draws: the settings host action off, turned on only in a shell (S-1036).
 */
export function harnessGate(
	view: SettingsView | null | undefined,
	everywhere = false
): { ok: boolean; text: string; refusal: HostRefusal } {
	const { ok, refusal } = allowed(view, 'harness', everywhere);
	if (!view) return { ok, text: '', refusal };
	const whose = everywhere ? 'for every project' : 'for this project';
	const text = ok ? '' : `Changing a harness needs the settings host action ${whose}.`;
	return { ok, text, refusal };
}

/** The field a check of a probe names, the one whose setting fixes it, by the harness's type. */
export function checkField(check: string, type: string): HarnessFieldKey | undefined {
	switch (check) {
		case 'program':
		case 'version':
			return type === 'command' ? 'command' : 'program';
		case 'args':
			return 'args';
		case 'guard':
			return 'guard';
		case 'image':
			return 'images';
		case 'provider_key':
			return 'key_env';
		case 'base_url':
			return 'base_url';
		case 'type':
			return 'type';
		default:
			return undefined;
	}
}

/** What each check of a probe reads as in the list of outcomes. */
export const CHECK_LABELS: Readonly<Record<string, string>> = {
	program: 'program',
	version: 'version',
	args: 'arguments',
	guard: 'guard',
	image: 'image',
	provider_key: "provider's key",
	base_url: "provider's base URL",
	type: 'type'
};

/** A failed check's reason as the page says it: what is wrong, then its fix. */
export function checkReason(c: HarnessCheck): string {
	return c.fix ? `${c.detail}; ${c.fix}` : c.detail;
}

/** A check of a probe with its label, the field it names, and the tab that holds that field. */
export type TestCheck = HarnessCheck & {
	label: string;
	field?: HarnessFieldKey;
	group?: HarnessGroupId;
};

/**
 * A probe laid on the pane: each check with its field and tab; byField, each failed check's reason
 * by the field it names, two on one field joined; and failedGroups, the tabs those fields are in.
 */
export function testOutcome(
	probe: HarnessProbe,
	h: Pick<NamedHarness, 'name' | 'type'>
): {
	passed: boolean;
	checks: TestCheck[];
	byField: Partial<Record<HarnessFieldKey, string>>;
	failedGroups: HarnessGroupId[];
} {
	const byField: Partial<Record<HarnessFieldKey, string>> = {};
	const failedGroups: HarnessGroupId[] = [];
	const checks = (probe.checks ?? []).map((c): TestCheck => {
		const field = checkField(c.name, h.type);
		const group = field ? groupOf(h, field) : undefined;
		if (c.state === 'failed' && field) {
			const reason = checkReason(c);
			byField[field] = byField[field] ? `${byField[field]}; ${reason}` : reason;
			if (group && !failedGroups.includes(group)) failedGroups.push(group);
		}
		return { ...c, label: CHECK_LABELS[c.name] ?? c.name, field, group };
	});
	return { passed: probe.passed, checks, byField, failedGroups };
}

/** The field a part of flai's refusal names, tried in order; the first that matches wins. */
const REFUSAL_FIELDS: [RegExp, string][] = [
	[/\.spend_key_env\b/, 'spend_key_env'],
	[/\.key_env\b|has no key_env\b/, 'key_env'],
	[/\.base_url\b|has no base_url\b/, 'base_url'],
	[/\.api\b|has no api\b/, 'api'],
	[/\.models\b|^models: /, 'models'],
	[/^clone: /, 'clone'],
	[/is not a harness to (set|test)|lists a harness named|^harness name /, 'name'],
	[/^add needs type|is no adapter's|^type is the type/, 'type'],
	[/^guard /, 'guard'],
	[/^args |^the arguments/, 'args'],
	[/^the program|command's program and arguments are set with settings\.agent/, 'program'],
	[/^command |^the command/, 'command']
];

/**
 * flai's refusal of a harness change laid beside the fields it names: split at each "; ", a part
 * that names no field joined to the part before it, as a fix follows its problem. A refusal naming
 * no field is given under the field '', said beside the action that sent it.
 */
export function refusalFields(text: string): Refusal[] {
	const out: Refusal[] = [];
	for (const part of text.split('; ')) {
		const field = REFUSAL_FIELDS.find(([re]) => re.test(part))?.[1];
		const last = out[out.length - 1];
		if (field === undefined && last) last.reason += `; ${part}`;
		else out.push({ field: field ?? '', reason: part });
	}
	return out;
}

/** The harness the address names, else the first of the list; '' for an empty list. */
export function selectedHarness(params: URLSearchParams, names: string[]): string {
	const named = params.get(HARNESS_PARAM);
	return named !== null && names.includes(named) ? named : (names[0] ?? '');
}

/** The tab the address names, when the harness's tabs have it, else the first. */
export function selectedTab(params: URLSearchParams, groups: HarnessGroup[]): HarnessGroupId {
	const named = params.get(TAB_PARAM);
	return (groups.find((g) => g.id === named) ?? groups[0])?.id ?? 'general';
}

/**
 * The address's search with the harness selected, its other parameters kept: the first harness is
 * the address without the parameter, as the first tab is; a tab the harness's groups do not have is
 * dropped, so that the first shows.
 */
export function harnessSearch(
	params: URLSearchParams,
	name: string,
	names: string[],
	groups?: HarnessGroup[]
): URLSearchParams {
	const out = new URLSearchParams(params);
	if (name === names[0]) out.delete(HARNESS_PARAM);
	else out.set(HARNESS_PARAM, name);
	const tab = out.get(TAB_PARAM);
	if (groups && tab !== null && !groups.some((g) => g.id === tab)) out.delete(TAB_PARAM);
	return out;
}

/** What guard none gives up, and that it changes nothing on a harness that runs flai guard. */
export function guardGivesUp(h: Pick<NamedHarness, 'name' | 'guard_capable'>): string {
	const means =
		"none: a story's sub-agents run without flai guard, so one could move items, write threads, or commit.";
	return h.guard_capable
		? `${means} ${h.name} runs flai guard, so this changes nothing here.`
		: means;
}

/** What deny_protected takes on trust, and that it changes nothing on a harness that asks. */
export function denyGivesUp(h: Pick<NamedHarness, 'name' | 'ask_capable'>): string {
	const means = 'you say its arguments deny the protected paths; flai cannot check them.';
	return h.ask_capable
		? `${means} ${h.name} asks before a protected write, so this changes nothing here.`
		: means;
}

/**
 * Whether the variable a harness's provider names for its key, or for the key that reads its spend,
 * is in flai serve's environment, in words; '' when it names none. Never the key.
 */
export function keyLine(h: NamedHarness, spend: boolean): string {
	if (spend) {
		if (!h.spend_key_env) return '';
		if (h.spend_key_set) return 'spend key set';
		return `${h.spend_key_env} is not set in flai serve's environment: its spend log is not read with it`;
	}
	if (!h.key_env) return '';
	if (h.key_set) return 'key set';
	return `${h.key_env} is not set in flai serve's environment: an agent on ${h.name} is refused at start`;
}
