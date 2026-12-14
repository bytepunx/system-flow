// The Agents settings page's model (S-0949): a tile for each agent of the project, built from what
// settings.get answers, and what a change to one writes. The agents are the story's agent, the
// project's default agent block; the explorer and the verifier, its explore and verify roles; the
// planner, the orchestrator, the analyzer, the curator, and the operator's assistant (ADR-0373), each
// its own block; and each role a role file defines, roles.<name>.agent (ADR-0372 § 4). Each names one of the project's harnesses by its
// name, or none and so runs on the project's default (ADR-0372 § 2). An agent is on when its block
// is on and, for one a host action gates, that action is on too (S-0963): turning one on writes its
// enabled key through flai manifest set, after turning its host action on when that is off; turning
// one off writes its enabled key alone. Its harness, model, and options are its block, written
// whole: a strategic one's through flai manifest set, the story agent's and its roles' through
// settings.default_agent, as flai manifest set has no key for the default agent's fields.
import { resolve } from '$app/paths';
import { configText, parseConfig, type Role } from '$lib/agent';
import {
	agentBlock,
	manifestRequest,
	type ActionRequest,
	type AgentSettingsRequest,
	type ManifestAgent,
	type NamedHarness,
	type Refusal,
	type SettingsView
} from '$lib/settings';

/** What an agent is: the story's agent, one of its sub-agents, a built-in strategic one, or a role. */
export type AgentKind = 'story' | 'sub-agent' | 'strategic' | 'role';

/** What the agent runs on when its block names no harness or model, "" where it is not known. */
export type AgentFallback = { harness: string; resolved: string; model: string };

/**
 * One agent of the project as its tile and pane show it. key, its block's manifest key, is unique;
 * harness, model, and config are what its own block names, "" or {} for none, and fallback what it
 * runs on then. resolved is the project's harness its harness resolves to, "" for none or unknown.
 */
export type AgentTile = {
	key: string;
	/** Its name as its page's path takes it: story-agent, explorer, ..., or the role's name. */
	name: string;
	label: string;
	kind: AgentKind;
	/** Whether flai serve starts it: its block is on and so is its host action, when it has one. */
	enabled: boolean;
	/** Whether its own block is on, whatever its host action. */
	blockEnabled: boolean;
	/** The host action that gates it, "" for none or when flai does not say (before S-0963). */
	action: string;
	/** Whether that host action is on for the project; true when it has none. */
	actionOn: boolean;
	harness: string;
	model: string;
	config: Record<string, string>;
	fallback: AgentFallback;
	resolved: string;
	/** Its own page's path, without the base path, or null where it has none. */
	page: string | null;
	/** The manifest key flai manifest set turns it on or off with. */
	enabledKey: string;
	/** How its harness, model, and options are written: its key, or the default agent whole. */
	through: 'manifest' | 'default_agent';
	/** Its block as the manifest has it, null when the manifest names none. */
	block: ManifestAgent | null;
};

/** What the page says of a harness or a model an agent's block leaves to the project's default. */
export const PROJECT_DEFAULT = "project's default";

type BuiltIn = { key: string; name: string; label: string; kind: AgentKind };

/** The agents every project has, in the rail's order. */
const BUILT_IN: readonly BuiltIn[] = [
	{ key: 'agent', name: 'story-agent', label: 'Story agent', kind: 'story' },
	{ key: 'agent.roles.explore', name: 'explorer', label: 'Explorer', kind: 'sub-agent' },
	{ key: 'agent.roles.verify', name: 'verifier', label: 'Verifier', kind: 'sub-agent' },
	{ key: 'planning.agent', name: 'planner', label: 'Planner', kind: 'strategic' },
	{ key: 'orchestration.agent', name: 'orchestrator', label: 'Orchestrator', kind: 'strategic' },
	{ key: 'analysis.agent', name: 'analyzer', label: 'Analyzer', kind: 'strategic' },
	{ key: 'digest.agent', name: 'curator', label: 'Curator', kind: 'strategic' },
	{ key: 'assistant.agent', name: 'assistant', label: 'Assistant', kind: 'strategic' }
];

const ROLE_AGENT_KEY = /^roles\.([a-z0-9-]+)\.agent$/;

/** The role under the default agent's roles that a sub-agent's key names: explore or verify. */
function subRole(key: string): string {
	return key.slice('agent.roles.'.length);
}

/** A role's label: its file's title, else its name in words. */
function roleLabel(name: string, title?: string): string {
	if (title?.trim()) return title.trim();
	return `${name[0].toUpperCase()}${name.slice(1).replaceAll('-', ' ')}`;
}

/** An agent's own page: the story agents' under /agents (S-0950), the others' under /workflow. */
function pageOf(b: BuiltIn): string {
	const story = b.kind === 'story' || b.kind === 'sub-agent';
	return story ? `/agents/${b.name}` : `/workflow/${b.name}`;
}

/** Each agent block the manifest names, by its key, as settings.get gives them. */
function manifestBlocks(host: SettingsView['host']): Map<string, ManifestAgent | null> {
	const da = host?.default_agent ?? null;
	const blocks = new Map<string, ManifestAgent | null>([['agent', da]]);
	for (const b of BUILT_IN) {
		if (b.kind === 'sub-agent') blocks.set(b.key, da?.roles?.[subRole(b.key)] ?? null);
	}
	const strategic = host?.strategic;
	const agents = [
		...(strategic?.settings ?? []),
		...(strategic?.roles ?? []).flatMap((r) => r.settings)
	];
	for (const s of agents) {
		if (s.kind === 'agent') blocks.set(s.key, (s.value as ManifestAgent | undefined) ?? null);
	}
	return blocks;
}

/**
 * The project's agents as tiles, in the rail's order: the story's agent, the explorer, the verifier,
 * the planner, the orchestrator, the analyzer, the curator, the assistant, then each role a role file
 * defines, by name, as settings.get's agents and strategic roles list them.
 */
export function agentTiles(host: SettingsView['host']): AgentTile[] {
	const da = host?.default_agent ?? null;
	const uses = new Map((host?.agent.agents ?? []).map((u) => [u.key, u]));
	const blocks = manifestBlocks(host);
	const titles = new Map((host?.strategic?.roles ?? []).map((r) => [r.name, r.title]));
	const roleNames = new Set(titles.keys());
	for (const k of uses.keys()) {
		const m = ROLE_AGENT_KEY.exec(k);
		if (m) roleNames.add(m[1]);
	}

	const tile = (b: BuiltIn, page: string, fallback: AgentFallback): AgentTile => {
		const block = blocks.get(b.key) ?? null;
		const use = uses.get(b.key);
		const blockEnabled = use ? use.enabled : block?.enabled !== false;
		const action = use?.action ?? '';
		// flai leaves action_on out while the action is off
		const actionOn = !action || use?.action_on === true;
		return {
			...b,
			enabled: blockEnabled && actionOn,
			blockEnabled,
			action,
			actionOn,
			harness: block?.harness ?? '',
			model: block?.model ?? '',
			config: { ...block?.config },
			fallback,
			resolved: use?.resolved ?? '',
			page,
			enabledKey: `${b.key}.enabled`,
			through: b.kind === 'story' || b.kind === 'sub-agent' ? 'default_agent' : 'manifest',
			block
		};
	};
	// The story's agent falls back to the host's command or Claude Code (Default), which flai names
	// only while the block names no harness. Every other agent falls back to the story agent's
	// harness and model: a sub-agent runs in the story's session, and a strategic block is merged
	// over the default agent.
	const story = uses.get('agent');
	const own: AgentFallback = { harness: '', resolved: '', model: '' };
	if (!da?.harness && story) {
		own.harness = story.harness;
		own.resolved = story.resolved;
	}
	const below: AgentFallback = {
		harness: story?.harness ?? da?.harness ?? '',
		resolved: story?.resolved ?? '',
		model: da?.model ?? ''
	};
	const tiles = BUILT_IN.map((b) => tile(b, pageOf(b), b.kind === 'story' ? own : below));
	for (const name of [...roleNames].sort((a, b) => a.localeCompare(b))) {
		const b: BuiltIn = {
			key: `roles.${name}.agent`,
			name,
			label: roleLabel(name, titles.get(name)),
			kind: 'role'
		};
		tiles.push(tile(b, `/workflow/${name}`, below));
	}
	return tiles;
}

/** The harness a tile shows: the name its block gives, or that it uses the project's default. */
export function harnessText(t: AgentTile): string {
	if (t.harness) return t.harness;
	return t.fallback.harness ? `${PROJECT_DEFAULT}: ${t.fallback.harness}` : PROJECT_DEFAULT;
}

/** The model a tile shows: the one its block gives, or that it uses the project's default. */
export function modelText(t: AgentTile): string {
	if (t.model) return t.model;
	return t.fallback.model ? `${PROJECT_DEFAULT}: ${t.fallback.model}` : PROJECT_DEFAULT;
}

/**
 * One choice of the pane's harness select: value is what the agent's block is to name, "" for the
 * project's default; enabled false marks a harness that is turned off, listed but not hidden; listed
 * false marks the name the block gives that the project's list does not hold.
 */
export type HarnessOption = { value: string; label: string; enabled: boolean; listed: boolean };

/**
 * The pane's harness choices: the project's default, then each of the project's harnesses by name,
 * one turned off marked so, then the name the agent's block gives when the list does not hold it.
 */
export function harnessOptions(
	harnesses: NamedHarness[] | undefined,
	t: AgentTile
): HarnessOption[] {
	const fallback = t.fallback.harness ? ` (${t.fallback.harness})` : '';
	const out: HarnessOption[] = [
		{ value: '', label: `The ${PROJECT_DEFAULT}${fallback}`, enabled: true, listed: true }
	];
	for (const h of harnesses ?? []) {
		const label = h.enabled ? h.name : `${h.name} (turned off)`;
		out.push({ value: h.name, label, enabled: h.enabled, listed: true });
	}
	if (t.harness && !out.some((o) => o.value === t.harness)) {
		const why = t.resolved ? `resolves to ${t.resolved}` : "not one of the project's harnesses";
		out.push({ value: t.harness, label: `${t.harness} (${why})`, enabled: true, listed: false });
	}
	return out;
}

/** The pane's fields: enabled, the harness by name, "" for the default, the model, the options. */
export type AgentPaneForm = { enabled: boolean; harness: string; model: string; config: string };

/** The pane's fields as the manifest has the agent, the options one key=value a line. */
export function agentPaneForm(t: AgentTile): AgentPaneForm {
	return { enabled: t.enabled, harness: t.harness, model: t.model, config: configText(t.config) };
}

/** A field of the pane a refusal is said beside, agent for the pane as a whole. */
export type PaneField = 'enabled' | 'harness' | 'model' | 'options' | 'agent';

/** A refusal said beside a field of the pane. */
export type PaneRefusal = { field: PaneField; reason: string };

/** Whether turning the agent to on needs its host action turned on first: the action is off. */
function wakes(t: AgentTile, on: boolean): boolean {
	return on && !!t.action && !t.actionOn;
}

/**
 * The enabled keys turned off of the other agents the same host action gates whose own blocks are
 * on: turning that action on would otherwise start them too, which were off until then.
 */
function siblingsOff(t: AgentTile, tiles: readonly AgentTile[]): Record<string, false> {
	const off: Record<string, false> = {};
	for (const o of tiles) {
		if (o.key !== t.key && o.action === t.action && o.blockEnabled) off[o.enabledKey] = false;
	}
	return off;
}

/** settings.action's request that turns the agent's host action on for the project. */
function actionOnRequest(t: AgentTile): ActionRequest {
	return { kind: 'action', action: t.action, on: true };
}

/**
 * The requests that turn the agent on or off, in the order to post them. Off writes its enabled
 * key false alone, and never turns its host action off. On writes its enabled key true, which flai
 * writes as removing the key (ADR-0372 § 4); when the agent's host action is off it first turns
 * that action on, and turns off in the same write every other agent the action gates whose block is
 * on, so that only this agent starts.
 */
export function enablementRequests(
	t: AgentTile,
	on: boolean,
	tiles: readonly AgentTile[]
): AgentSettingsRequest[] {
	if (!wakes(t, on)) return [manifestRequest({ set: { [t.enabledKey]: on }, unset: [] })];
	const set = { [t.enabledKey]: true, ...siblingsOff(t, tiles) };
	return [actionOnRequest(t), manifestRequest({ set, unset: [] })];
}

/**
 * The requests that save the pane, in the order to post them, none when nothing changed; or, when
 * an options line is not key=value, why, beside the options. Enabled alone changed writes what
 * enablementRequests does. A changed harness, model, or options writes the agent's block whole, an
 * option left out removed: a strategic one's key through settings.manifest, enabled false in it
 * while the pane is off, or the key unset when it says nothing; the story agent's or a sub-agent's
 * through settings.default_agent, the default agent's other fields and roles kept, then its enabled
 * key when that changed too. Turned on while its host action is off, the action's request comes
 * first, and the enabled keys of the other agents that action gates are turned off in the manifest
 * write, as enablementRequests does.
 */
export function agentSave(
	t: AgentTile,
	defaultAgent: ManifestAgent | null | undefined,
	before: AgentPaneForm,
	now: AgentPaneForm,
	tiles: readonly AgentTile[] = []
): AgentSettingsRequest[] | { refused: PaneRefusal[] } {
	const parsed = parseConfig(now.config);
	const fields =
		now.harness.trim() !== before.harness.trim() ||
		now.model.trim() !== before.model.trim() ||
		'error' in parsed ||
		configText(parsed.config) !== before.config;
	const toggled = now.enabled !== before.enabled;
	if (!fields) return toggled ? enablementRequests(t, now.enabled, tiles) : [];
	if ('error' in parsed) return { refused: [{ field: 'options', reason: parsed.error }] };
	const wake = toggled && wakes(t, now.enabled);
	const first: AgentSettingsRequest[] = wake ? [actionOnRequest(t)] : [];
	const own = agentBlock(now.harness, now.model, parsed.config, t.block?.roles, now.enabled);
	if (t.through === 'manifest') {
		const others = wake ? siblingsOff(t, tiles) : {};
		const change = own
			? { set: { [t.key]: own, ...others }, unset: [] }
			: { set: others, unset: [t.key] };
		return [...first, manifestRequest(change)];
	}
	const da = defaultAgent ?? {};
	let agent = agentBlock(now.harness, now.model, parsed.config, da.roles, true);
	if (t.kind === 'sub-agent') {
		const roles: Record<string, Role> = { ...da.roles };
		const role = agentBlock(now.harness, now.model, parsed.config, undefined, true);
		if (role) roles[subRole(t.key)] = role;
		else delete roles[subRole(t.key)];
		agent = agentBlock(da.harness ?? '', da.model ?? '', { ...da.config }, roles, true);
	}
	const out: AgentSettingsRequest[] = [...first, { kind: 'default_agent', agent: agent ?? null }];
	if (!toggled) return out;
	// the action, when it is turned on, is already first
	const enable = enablementRequests(t, now.enabled, tiles).filter((r) => r.kind !== 'action');
	return [...out, ...enable];
}

/** The field a reason of flai's validation is about, its first words: agent role explore harness. */
const REFUSED_FIELD = /^(?:[\w.-]+ )?(?:role [\w-]+ )?(harness|model|config)\b/;

/**
 * Where each of flai's refusals of a save is said in the pane: beside enabled for the agent's
 * enabled key, beside the harness, the model, or the options when its reason begins with one, as
 * flai's validation words it, else for the pane as a whole.
 */
export function paneRefusals(t: AgentTile, refused: Refusal[]): PaneRefusal[] {
	return refused.map((r) => {
		if (r.field === t.enabledKey) return { field: 'enabled', reason: r.reason };
		const m = REFUSED_FIELD.exec(r.reason);
		let field: PaneField = 'agent';
		if (m) field = m[1] === 'config' ? 'options' : (m[1] as PaneField);
		return { field, reason: r.reason };
	});
}

/** A tile of the Agents page: its name, its pane's hash there, and its label. */
export type TileRef = Pick<AgentTile, 'name' | 'label'>;

/**
 * How an agent stands as its tile on the Agents page says (S-0963). on, whether flai serve
 * starts it: no block it needs is turned off there, and its host action is on. blockOff, the
 * first of those blocks that is off, null for none; actionOn, whether its host action is on;
 * turnOn, the tile that turns it on, blockOff's or else the tile its host action gates; wakes,
 * whether turning that tile on turns the host action on too.
 */
export type AgentGate = {
	on: boolean;
	blockOff: TileRef | null;
	actionOn: boolean;
	turnOn: TileRef;
	wakes: boolean;
};

/** The project's agents as the Agents page shows them, null when settings.get gave no host. */
export function settingsTiles(view: SettingsView | null | undefined): AgentTile[] | null {
	return view?.host ? agentTiles(view.host) : null;
}

/**
 * How the agent stands, by agentTiles' rule (S-0963): own, the agent's tile, and within, for a
 * sub-agent, the tile of the story's agent it runs within, whose host action gates it, each with
 * the label said while tiles do not hold it. A block is off when its tile says so; the host
 * action is the gated tile's when flai names it there, else actionOn, the action's state as the
 * page read it. Without tiles, the host action alone decides, as before S-0963.
 */
export function agentGate(
	tiles: readonly AgentTile[] | null | undefined,
	actionOn: boolean,
	own: TileRef,
	within?: TileRef
): AgentGate {
	const refs = within ? [own, within] : [own];
	const found = refs.map((r) => tiles?.find((t) => t.name === r.name));
	const ref = (i: number): TileRef => ({
		name: refs[i].name,
		label: found[i]?.label ?? refs[i].label
	});
	const offAt = found.findIndex((t) => t && !t.blockEnabled);
	const last = refs.length - 1;
	const gated = found[last];
	const action = gated?.action ? gated.actionOn : actionOn;
	const at = offAt < 0 ? last : offAt;
	return {
		on: offAt < 0 && action,
		blockOff: offAt < 0 ? null : ref(offAt),
		actionOn: action,
		turnOn: ref(at),
		wakes: !action && at === last
	};
}

/** The address of a tile on the Agents page, where the agent is turned on or off. */
export function tileHref(name: string): string {
	return `${resolve('/settings/[page]', { page: 'agents' })}#${encodeURIComponent(name)}`;
}
