// S-0949: the Agents settings page's tiles, one per agent of the project, built from settings.get,
// and what a change in an agent's pane writes through settings.manifest and settings.default_agent.
import { describe, expect, it } from 'vitest';
import {
	agentPaneForm,
	agentSave,
	agentTiles,
	enablementRequest,
	harnessOptions,
	harnessText,
	modelText,
	paneRefusals,
	type AgentPaneForm,
	type AgentTile
} from './agents';
import type { AgentUse, NamedHarness, SettingsView, StrategicSetting } from './settings';

const DEFAULT = 'Claude Code (Default)';

const harnesses: NamedHarness[] = [
	{
		name: DEFAULT,
		type: 'claude-code',
		enabled: true,
		default: true,
		from: 'default',
		used_by: []
	},
	{
		name: 'Fast Claude',
		type: 'claude-code',
		enabled: true,
		default: false,
		from: 'project',
		used_by: []
	},
	{
		name: 'OpenCode',
		type: 'opencode',
		enabled: false,
		default: false,
		from: 'project',
		used_by: []
	}
];

const use = (key: string, harness: string, model: string, enabled = true): AgentUse => ({
	key,
	harness,
	resolved: harness === 'claude-code' ? DEFAULT : harness,
	model,
	enabled
});

const agentSetting = (key: string, value?: StrategicSetting['value']): StrategicSetting => ({
	key,
	kind: 'agent',
	meaning: '',
	value,
	set: value !== undefined
});

type Host = NonNullable<SettingsView['host']>;

function host(over: Partial<Host> = {}): Host {
	return {
		actions: [],
		import_roots: [],
		checks: { commands: [], timeout_minutes: 0 },
		default_agent: {
			harness: DEFAULT,
			model: 'claude-opus-5-5',
			config: { effort: 'high' },
			roles: { verify: { model: 'claude-sonnet-5', enabled: false } }
		},
		agent: {
			name: '',
			command: [],
			harnesses: {},
			named_harnesses: harnesses,
			agents: [
				use('agent', DEFAULT, 'claude-opus-5-5'),
				use('agent.roles.explore', DEFAULT, ''),
				use('agent.roles.verify', DEFAULT, 'claude-sonnet-5', false),
				use('planning.agent', 'Fast Claude', 'claude-sonnet-5'),
				use('orchestration.agent', DEFAULT, 'claude-opus-5-5'),
				use('analysis.agent', 'OpenCode', 'claude-opus-5-5', false),
				use('digest.agent', DEFAULT, 'claude-opus-5-5'),
				use('assistant.agent', DEFAULT, 'claude-sonnet-5'),
				use('roles.reviewer.agent', 'claude-code', 'claude-haiku-5')
			]
		},
		strategic: {
			editable: true,
			enable: 'flai serve enable settings',
			settings: [
				agentSetting('planning.agent', {
					harness: 'Fast Claude',
					model: 'claude-sonnet-5',
					config: { effort: 'medium' }
				}),
				agentSetting('orchestration.agent'),
				agentSetting('analysis.agent', { harness: 'OpenCode', enabled: false }),
				agentSetting('digest.agent'),
				agentSetting('assistant.agent', { model: 'claude-sonnet-5' }),
				{ key: 'planning.replan', kind: 'choice', meaning: '', set: false }
			],
			roles: [
				{
					name: 'reviewer',
					title: 'Reviewer',
					path: 'design/workflows/roles/reviewer.md',
					description: '',
					action: 'reviewer',
					settings: [
						agentSetting('roles.reviewer.agent', {
							harness: 'claude-code',
							model: 'claude-haiku-5'
						})
					]
				}
			]
		},
		...over
	};
}

/** A tile's key, name, label, page, enabled key, and how its fields are written, in a line. */
function row(t: AgentTile): string {
	return [t.key, t.name, t.label, t.page, t.enabledKey, t.through].join(' | ');
}

function tileOf(tiles: AgentTile[], key: string): AgentTile {
	const t = tiles.find((x) => x.key === key);
	if (!t) throw new Error(`no tile ${key}`);
	return t;
}

describe('the Agents page tiles (S-0949)', () => {
	it('lists every agent of the project in the rail order, each with its keys and page', () => {
		expect(agentTiles(host()).map(row)).toEqual([
			'agent | story-agent | Story agent | /agents/story-agent | agent.enabled | default_agent',
			'agent.roles.explore | explorer | Explorer | /agents/explorer | agent.roles.explore.enabled | default_agent',
			'agent.roles.verify | verifier | Verifier | /agents/verifier | agent.roles.verify.enabled | default_agent',
			'planning.agent | planner | Planner | /workflow/planner | planning.agent.enabled | manifest',
			'orchestration.agent | orchestrator | Orchestrator | /workflow/orchestrator | orchestration.agent.enabled | manifest',
			'analysis.agent | analyzer | Analyzer | /workflow/analyzer | analysis.agent.enabled | manifest',
			'digest.agent | curator | Curator | /workflow/curator | digest.agent.enabled | manifest',
			'assistant.agent | assistant | Assistant | /workflow/assistant | assistant.agent.enabled | manifest',
			'roles.reviewer.agent | reviewer | Reviewer | /workflow/reviewer | roles.reviewer.agent.enabled | manifest'
		]);
	});

	it("shows the story agent's own harness, model, and options", () => {
		const t = tileOf(agentTiles(host()), 'agent');
		expect([t.enabled, harnessText(t), modelText(t), t.config]).toEqual([
			true,
			DEFAULT,
			'claude-opus-5-5',
			{ effort: 'high' }
		]);
	});

	it("shows an agent naming no harness or model on the project's default", () => {
		const tiles = agentTiles(host());
		for (const key of ['agent.roles.explore', 'orchestration.agent', 'digest.agent']) {
			const t = tileOf(tiles, key);
			expect([t.harness, t.model, harnessText(t), modelText(t)]).toEqual([
				'',
				'',
				`project's default: ${DEFAULT}`,
				"project's default: claude-opus-5-5"
			]);
		}
	});

	it('shows a turned-off agent as off, whether settings.get or its block says so', () => {
		const tiles = agentTiles(host());
		expect(tileOf(tiles, 'agent.roles.verify').enabled).toBe(false);
		expect(tileOf(tiles, 'analysis.agent').enabled).toBe(false);
		const older = agentTiles(host({ agent: { name: '', command: [], harnesses: {} } }));
		expect(tileOf(older, 'agent.roles.verify').enabled).toBe(false);
		expect(tileOf(older, 'analysis.agent').enabled).toBe(false);
		expect(tileOf(older, 'planning.agent').enabled).toBe(true);
	});

	it('shows the own block of a strategic agent and of a defined role', () => {
		const tiles = agentTiles(host());
		const planner = tileOf(tiles, 'planning.agent');
		expect([harnessText(planner), modelText(planner), planner.config]).toEqual([
			'Fast Claude',
			'claude-sonnet-5',
			{ effort: 'medium' }
		]);
		const reviewer = tileOf(tiles, 'roles.reviewer.agent');
		expect([reviewer.kind, reviewer.harness, reviewer.resolved, reviewer.model]).toEqual([
			'role',
			'claude-code',
			DEFAULT,
			'claude-haiku-5'
		]);
	});

	it("names the story agent's fallback only while its block names no harness", () => {
		const da = { model: 'claude-opus-5-5' };
		const agents = [use('agent', 'command', 'claude-opus-5-5')];
		const tiles = agentTiles(
			host({ default_agent: da, agent: { name: '', command: ['x'], harnesses: {}, agents } })
		);
		expect(harnessText(tileOf(tiles, 'agent'))).toBe("project's default: command");
		expect(harnessText(tileOf(tiles, 'planning.agent'))).toBe('Fast Claude');
		expect(tileOf(agentTiles(host()), 'agent').fallback.harness).toBe('');
	});

	it("falls back to the default agent's harness when settings.get lists no agents", () => {
		const older = host({ agent: { name: '', command: [], harnesses: {} } });
		const t = tileOf(agentTiles(older), 'digest.agent');
		expect([harnessText(t), t.resolved]).toEqual([`project's default: ${DEFAULT}`, '']);
	});

	it("shows the assistant's own block over the project's default, and turns it on or off", () => {
		const t = tileOf(agentTiles(host()), 'assistant.agent');
		expect([t.kind, t.enabled, harnessText(t), modelText(t), t.resolved]).toEqual([
			'strategic',
			true,
			`project's default: ${DEFAULT}`,
			'claude-sonnet-5',
			DEFAULT
		]);
		expect(enablementRequest(t, false)).toEqual({
			kind: 'manifest',
			set: { 'assistant.agent.enabled': false }
		});
		const h = host({ agent: { name: '', command: [], harnesses: {} } });
		h.strategic!.settings = [agentSetting('assistant.agent', { enabled: false })];
		const off = tileOf(agentTiles(h), 'assistant.agent');
		expect([off.enabled, modelText(off)]).toEqual([false, "project's default: claude-opus-5-5"]);
	});

	it('lists a role settings.get names among the agents though strategic does not', () => {
		const h = host();
		h.agent.agents = [...(h.agent.agents ?? []), use('roles.a-team.agent', DEFAULT, '')];
		const t = tileOf(agentTiles(h), 'roles.a-team.agent');
		expect([t.label, t.page, harnessText(t)]).toEqual([
			'A team',
			'/workflow/a-team',
			`project's default: ${DEFAULT}`
		]);
	});
});

describe("the pane's harness choices (S-0949)", () => {
	it('lists the default, then every harness by name, one turned off marked and kept', () => {
		const t = tileOf(agentTiles(host()), 'planning.agent');
		expect(harnessOptions(harnesses, t)).toEqual([
			{ value: '', label: `The project's default (${DEFAULT})`, enabled: true, listed: true },
			{ value: DEFAULT, label: DEFAULT, enabled: true, listed: true },
			{ value: 'Fast Claude', label: 'Fast Claude', enabled: true, listed: true },
			{ value: 'OpenCode', label: 'OpenCode (turned off)', enabled: false, listed: true }
		]);
	});

	it('adds the name the block gives when the list does not hold it', () => {
		const t = tileOf(agentTiles(host()), 'roles.reviewer.agent');
		expect(harnessOptions(harnesses, t).at(-1)).toEqual({
			value: 'claude-code',
			label: `claude-code (resolves to ${DEFAULT})`,
			enabled: true,
			listed: false
		});
		const gone = { ...t, harness: 'Gone', resolved: '' };
		expect(harnessOptions(undefined, gone).map((o) => o.label)).toEqual([
			`The project's default (${DEFAULT})`,
			"Gone (not one of the project's harnesses)"
		]);
	});
});

describe('what a change to an agent writes (S-0949)', () => {
	const h = host();
	const tiles = agentTiles(h);

	function save(key: string, change: Partial<AgentPaneForm>) {
		const t = tileOf(tiles, key);
		const before = agentPaneForm(t);
		return agentSave(t, h.default_agent, before, { ...before, ...change });
	}

	it('writes nothing when nothing changed', () => {
		expect(save('planning.agent', {})).toEqual([]);
		expect(save('planning.agent', { config: 'effort = medium\n\n' })).toEqual([]);
	});

	it("turns an agent on or off by its enabled key alone, from the pane or the tile's menu", () => {
		expect(save('planning.agent', { enabled: false })).toEqual([
			{ kind: 'manifest', set: { 'planning.agent.enabled': false } }
		]);
		expect(save('agent.roles.verify', { enabled: true })).toEqual([
			{ kind: 'manifest', set: { 'agent.roles.verify.enabled': true } }
		]);
		const reviewer = tileOf(tiles, 'roles.reviewer.agent');
		expect(enablementRequest(reviewer, false)).toEqual({
			kind: 'manifest',
			set: { 'roles.reviewer.agent.enabled': false }
		});
	});

	it("writes a strategic agent's block whole, an option left out removed", () => {
		expect(save('planning.agent', { harness: 'OpenCode', config: '' })).toEqual([
			{
				kind: 'manifest',
				set: { 'planning.agent': { harness: 'OpenCode', model: 'claude-sonnet-5' } }
			}
		]);
	});

	it('unsets a block that says nothing, and keeps enabled false in one turned off', () => {
		expect(save('planning.agent', { harness: '', model: '', config: '' })).toEqual([
			{ kind: 'manifest', unset: ['planning.agent'] }
		]);
		expect(save('analysis.agent', { model: 'claude-sonnet-5' })).toEqual([
			{
				kind: 'manifest',
				set: {
					'analysis.agent': { harness: 'OpenCode', model: 'claude-sonnet-5', enabled: false }
				}
			}
		]);
		expect(save('analysis.agent', { model: 'claude-sonnet-5', enabled: true })).toEqual([
			{
				kind: 'manifest',
				set: { 'analysis.agent': { harness: 'OpenCode', model: 'claude-sonnet-5' } }
			}
		]);
		expect(save('analysis.agent', { harness: '' })).toEqual([
			{ kind: 'manifest', set: { 'analysis.agent': { enabled: false } } }
		]);
	});

	it('writes the story agent through the default agent, its roles kept, then enabled', () => {
		expect(save('agent', { model: 'claude-sonnet-5', enabled: false })).toEqual([
			{
				kind: 'default_agent',
				agent: {
					harness: DEFAULT,
					model: 'claude-sonnet-5',
					config: { effort: 'high' },
					roles: { verify: { model: 'claude-sonnet-5', enabled: false } }
				}
			},
			{ kind: 'manifest', set: { 'agent.enabled': false } }
		]);
	});

	it('writes a sub-agent as its role in the default agent, and removes a role emptied', () => {
		const explore = { harness: 'Fast Claude', config: 'effort=low' };
		expect(save('agent.roles.explore', explore)).toEqual([
			{
				kind: 'default_agent',
				agent: {
					harness: DEFAULT,
					model: 'claude-opus-5-5',
					config: { effort: 'high' },
					roles: {
						explore: { harness: 'Fast Claude', config: { effort: 'low' } },
						verify: { model: 'claude-sonnet-5', enabled: false }
					}
				}
			}
		]);
		expect(save('agent.roles.verify', { model: '' })).toEqual([
			{
				kind: 'default_agent',
				agent: { harness: DEFAULT, model: 'claude-opus-5-5', config: { effort: 'high' } }
			}
		]);
	});

	it('removes the default agent when it is left saying nothing', () => {
		const t = tileOf(agentTiles(host({ default_agent: { harness: 'Fast Claude' } })), 'agent');
		const before = agentPaneForm(t);
		const now = { ...before, harness: '' };
		expect(agentSave(t, { harness: 'Fast Claude' }, before, now)).toEqual([
			{ kind: 'default_agent', agent: null }
		]);
	});

	it('refuses an options line that is not key=value beside the options', () => {
		expect(save('planning.agent', { config: 'effort' })).toEqual({
			refused: [{ field: 'options', reason: '"effort" is not key=value' }]
		});
	});
});

describe("where flai's refusals are said in the pane (S-0949)", () => {
	it('puts each beside the field its key or reason names, else on the pane', () => {
		const t = tileOf(agentTiles(host()), 'planning.agent');
		const refused = [
			{ field: 'planning.agent.enabled', reason: 'is not true or false' },
			{ field: 'planning.agent', reason: 'harness "-x" starts with "-"' },
			{ field: 'planning.agent', reason: 'agent model "x y" is not a model ID' },
			{ field: '', reason: 'agent role explore config key "A" is not a name' },
			{ field: 'planning.agent', reason: 'is an agent, an object' }
		];
		const fields = paneRefusals(t, refused).map((r) => r.field);
		expect(fields).toEqual(['enabled', 'harness', 'model', 'options', 'agent']);
	});
});
