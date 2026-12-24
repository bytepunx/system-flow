// S-0948: the Harnesses page's model, read from settings.get's named harnesses, their used_by, and
// the project's agents (ADR-0367, ADR-0372 § 5), and the changes it sends to /api/settings.
import { describe, expect, it } from 'vitest';
import {
	addChange,
	agentLabel,
	checkField,
	cloneChange,
	deleteState,
	denyGivesUp,
	enableChange,
	groupOf,
	guardGivesUp,
	harnessForm,
	harnessGate,
	harnessGroups,
	harnessNameProblem,
	harnessSearch,
	harnessTiles,
	keyLine,
	refusalFields,
	removeChange,
	removeQuestion,
	resetChange,
	saveChanges,
	selectedHarness,
	selectedTab,
	shellName,
	testChange,
	testOutcome
} from './harnesses';
import type { AgentUse, HarnessProbe, NamedHarness, SettingsView } from './settings';

const use = (key: string, resolved: string, enabled = true): AgentUse => ({
	key,
	harness: '',
	resolved,
	model: '',
	enabled
});
const agents: AgentUse[] = [
	use('agent', 'Claude Code (Default)'),
	use('agent.roles.explore', 'Claude Code (Default)'),
	use('planning.agent', 'Fast'),
	use('digest.agent', 'Claude Code (Default)', false),
	use('roles.reviewer.agent', 'Fast')
];

const defaultHarness: NamedHarness = {
	name: 'Claude Code (Default)',
	type: 'claude-code',
	enabled: true,
	default: true,
	from: 'default',
	used_by: ['agent', 'agent.roles.explore', 'digest.agent']
};
const fast: NamedHarness = {
	name: 'Fast',
	type: 'claude-code',
	enabled: true,
	default: false,
	from: 'project',
	program: '/opt/claude',
	args: ['--permission-mode', 'default'],
	guard_capable: true,
	ask_capable: true,
	used_by: ['planning.agent', 'roles.reviewer.agent']
};
const sandbox: NamedHarness = {
	name: 'Sandbox',
	type: 'container',
	enabled: false,
	default: false,
	from: 'project',
	images: { 'claude-code': 'my-image:1' },
	network: 'agents',
	used_by: []
};
const runner: NamedHarness = {
	name: 'Runner',
	type: 'command',
	enabled: true,
	default: false,
	from: 'project',
	used_by: []
};

function view(over: Partial<NonNullable<SettingsView['host']>['agent']> = {}): SettingsView {
	return {
		here: true,
		everywhere: false,
		enable: 'flai serve action enable settings',
		enable_everywhere: 'flai serve action enable settings --all-projects',
		host: {
			actions: [],
			agent: {
				name: 'agent',
				command: ['run-agent', '{story}'],
				harnesses: {},
				named_harnesses: [defaultHarness, fast, sandbox, runner],
				agents,
				agents_count: 5,
				...over
			},
			checks: { commands: [], timeout_minutes: 0 },
			import_roots: []
		}
	};
}

describe('the rail of harness tiles (S-0948)', () => {
	it('gives a tile per harness, Claude Code (Default) first, with used/total and who', () => {
		const tiles = harnessTiles(view());
		expect(tiles.map((t) => t.name)).toEqual([
			'Claude Code (Default)',
			'Fast',
			'Sandbox',
			'Runner'
		]);
		expect(tiles[0]).toEqual({
			name: 'Claude Code (Default)',
			type: 'claude-code',
			enabled: true,
			isDefault: true,
			used: 3,
			total: 5,
			count: '3/5',
			agents: ['agent', 'agent.roles.explore', 'digest.agent'],
			tooltip: 'Used by story agent, explore, curator (off)'
		});
		expect(tiles[1].count).toBe('2/5');
		expect(tiles[1].tooltip).toBe('Used by planner, reviewer');
		expect(tiles[2]).toMatchObject({ enabled: false, count: '0/5', tooltip: 'No agent uses it' });
	});

	it('says why the agents are not known when the manifest cannot be read', () => {
		const tiles = harnessTiles(
			view({ agents: [], agents_count: 0, agents_error: 'read the manifest: bad YAML' })
		);
		expect(tiles[0].count).toBe('3/0');
		expect(tiles[0].tooltip).toBe(
			'Which agents use it cannot be read: read the manifest: bad YAML'
		);
	});

	it('gives no tile from a flai before named harnesses, or before a read', () => {
		expect(harnessTiles(view({ named_harnesses: undefined }))).toEqual([]);
		expect(harnessTiles(null)).toEqual([]);
	});

	it('names an agent by its role', () => {
		const keys = [
			'agent',
			'agent.roles.verify',
			'planning.agent',
			'orchestration.agent',
			'analysis.agent',
			'digest.agent',
			'roles.release-manager.agent',
			'something'
		];
		expect(keys.map(agentLabel)).toEqual([
			'story agent',
			'verify',
			'planner',
			'orchestrator',
			'analyzer',
			'curator',
			'release-manager',
			'something'
		]);
	});
});

describe('the tabs each type takes (S-0948)', () => {
	const ids = (h: NamedHarness) => harnessGroups(h).map((g) => g.id);
	function keys(h: NamedHarness, id: string) {
		const group = harnessGroups(h).find((g) => g.id === id);
		return group?.fields.map((f) => f.key);
	}

	it('gives claude-code and opencode General, Program, Permissions, and Provider', () => {
		expect(ids(fast)).toEqual(['general', 'program', 'permissions', 'provider']);
		expect(ids({ ...fast, type: 'opencode' })).toEqual([
			'general',
			'program',
			'permissions',
			'provider'
		]);
		expect(harnessGroups(fast).map((g) => g.label)).toEqual([
			'General',
			'Program',
			'Permissions',
			'Provider'
		]);
	});

	it('gives a container harness a Container tab of its images, network, and login', () => {
		expect(ids(sandbox)).toEqual(['general', 'program', 'permissions', 'container', 'provider']);
		expect(keys(sandbox, 'container')).toEqual(['images', 'network', 'login']);
		const images = harnessGroups(sandbox)[3].fields[0];
		expect(images.editable).toBe(false);
		expect(images.command).toBe('flai serve agent harness "Sandbox" --image <inner>=<image>');
	});

	it("keeps every field today's page edits", () => {
		expect(keys(fast, 'general')).toEqual(['name', 'type', 'enabled']);
		expect(keys(fast, 'program')).toEqual(['program', 'args']);
		expect(keys(fast, 'permissions')).toEqual(['guard', 'deny_protected', 'outside']);
		expect(keys(fast, 'provider')).toEqual([
			'api',
			'base_url',
			'key_env',
			'spend_key_env',
			'models'
		]);
		const editable = harnessGroups(fast)
			.flatMap((g) => g.fields)
			.filter((f) => f.editable)
			.map((f) => f.key);
		expect(editable).toEqual([
			'enabled',
			'program',
			'args',
			'guard',
			'deny_protected',
			'api',
			'base_url',
			'key_env',
			'spend_key_env',
			'models'
		]);
		expect(harnessGroups(fast)[3].fields[0].options?.map((o) => o.value)).toEqual([
			'',
			'anthropic-messages',
			'openai-chat',
			'openai-responses'
		]);
	});

	it("gives a command harness the host's name and command, saved with settings.agent", () => {
		const program = harnessGroups(runner).find((g) => g.id === 'program')!;
		expect(program.fields.map((f) => [f.key, f.via])).toEqual([
			['agent_name', 'agent'],
			['command', 'agent']
		]);
	});

	it('gives a type flai has no adapter for General alone', () => {
		expect(ids({ ...fast, type: 'gemini' })).toEqual(['general']);
	});

	it('finds the tab of a field', () => {
		expect(groupOf(fast, 'key_env')).toBe('provider');
		expect(groupOf(fast, 'images')).toBeUndefined();
		expect(groupOf(sandbox, 'images')).toBe('container');
	});

	it('quotes a name in a command as a shell reads it', () => {
		expect(shellName('Claude Code (fast)')).toBe('"Claude Code (fast)"');
		expect(shellName('a"b$c`d\\e')).toBe('"a\\"b\\$c\\`d\\\\e"');
	});
});

describe('the changes each action sends (S-0948)', () => {
	it('adds a harness by name and type, the name trimmed', () => {
		expect(addChange({ name: ' Fast 2 ', type: 'claude-code' })).toEqual({
			kind: 'harness',
			name: 'Fast 2',
			add: true,
			type: 'claude-code'
		});
	});

	it('refuses beside its field a name or type flai would refuse, before sending', () => {
		const types = 'claude-code, command, container, opencode';
		expect(addChange({ name: '', type: '' }, [])).toEqual({
			refused: [
				{ field: 'name', reason: expect.stringContaining('is empty') },
				{ field: 'type', reason: expect.stringContaining(types) }
			]
		});
		expect(addChange({ name: 'Fast', type: 'claude-code' }, ['Fast'])).toEqual({
			refused: [{ field: 'name', reason: 'this project lists a harness named "Fast" already' }]
		});
		const gemini = 'type "gemini" is no adapter\'s';
		expect(addChange({ name: 'x', type: 'gemini' })).toEqual({
			refused: [{ field: 'type', reason: expect.stringContaining(gemini) }]
		});
	});

	it('checks a name as flai does', () => {
		expect(harnessNameProblem('Claude Code (fast)')).toBe('');
		expect(harnessNameProblem('-x')).toMatch(/^starts with "-"/);
		expect(harnessNameProblem('a\u0007b')).toMatch(/^holds a control character/);
		expect(harnessNameProblem('x'.repeat(65))).toMatch(/^is 65 characters long/);
		expect(harnessNameProblem('x'.repeat(64))).toBe('');
	});

	it('clones under the new name, enables, disables, removes, resets, and tests', () => {
		expect(cloneChange('Fast', ' Fast (careful) ')).toEqual({
			kind: 'harness',
			name: 'Fast',
			clone: 'Fast (careful)'
		});
		expect(cloneChange('Fast', 'Sandbox', ['Fast', 'Sandbox'])).toEqual({
			refused: [{ field: 'clone', reason: 'this project lists a harness named "Sandbox" already' }]
		});
		expect(enableChange('Sandbox', true)).toEqual({
			kind: 'harness',
			name: 'Sandbox',
			enabled: true
		});
		expect(enableChange('Fast', false)).toEqual({ kind: 'harness', name: 'Fast', enabled: false });
		expect(removeChange('Fast')).toEqual({ kind: 'harness', name: 'Fast', remove: true });
		expect(resetChange('Fast')).toEqual({ kind: 'harness', name: 'Fast', reset: true });
		expect(resetChange('Claude Code (Default)', true)).toEqual({
			kind: 'harness',
			name: 'Claude Code (Default)',
			reset: true,
			everywhere: true
		});
		expect(testChange('Fast')).toEqual({ kind: 'harness_test', name: 'Fast' });
	});

	it('saves only what changed, as one settings.harness change', () => {
		const before = harnessForm(fast);
		expect(saveChanges(before, { ...before })).toEqual([]);
		const now = {
			...before,
			program: ' /usr/bin/claude ',
			args: '--permission-mode\nplan\n',
			guard: 'none',
			base_url: 'http://127.0.0.1:4000'
		};
		expect(saveChanges(before, now)).toEqual([
			{
				kind: 'harness',
				name: 'Fast',
				program: '/usr/bin/claude',
				args: ['--permission-mode', 'plan'],
				guard: 'none',
				base_url: 'http://127.0.0.1:4000'
			}
		]);
		expect(saveChanges(before, { ...before, deny_protected: true }, true)).toEqual([
			{ kind: 'harness', name: 'Fast', deny_protected: true, everywhere: true }
		]);
	});

	it('sends no arguments for a harness whose adapter defaults stand and none typed', () => {
		const before = harnessForm(sandbox);
		expect(before.args).toBe('');
		expect(saveChanges(before, { ...before, network: 'other' })).toEqual([]);
	});

	it('turns a harness on or off with its own change, since flai takes enabled alone', () => {
		const before = harnessForm(sandbox);
		expect(saveChanges(before, { ...before, enabled: true, key_env: 'KEY' }, true)).toEqual([
			{ kind: 'harness', name: 'Sandbox', key_env: 'KEY', everywhere: true },
			{ kind: 'harness', name: 'Sandbox', enabled: true }
		]);
	});

	it("saves a command harness's program as the host's command through settings.agent", () => {
		const host = { name: 'agent', command: ['run-agent', '{story}'] };
		const before = harnessForm(runner, host);
		expect(before.command).toBe('run-agent\n{story}');
		const renamed = { ...before, agent_name: 'bot', command: 'other\n{story}' };
		expect(saveChanges(before, renamed)).toEqual([
			{ kind: 'agent', name: 'bot', command: ['other', '{story}'] }
		]);
		expect(saveChanges(before, { ...before, command: '', guard: 'none' })).toEqual([
			{ kind: 'harness', name: 'Runner', guard: 'none' },
			{ kind: 'agent', command: null }
		]);
		// a command harness's own program and args are never sent: flai refuses them
		expect(saveChanges(before, { ...before, program: 'x', args: 'y' })).toEqual([]);
	});

	it('refuses a models line that is not alias=name beside models', () => {
		const before = harnessForm(fast);
		expect(saveChanges(before, { ...before, models: 'opus' })).toEqual({
			refused: [{ field: 'models', reason: expect.stringMatching(/^models: /) }]
		});
	});
});

describe('Delete (S-0948)', () => {
	it('is refused for a harness any agent uses, naming them', () => {
		expect(deleteState(fast, agents)).toEqual({
			allowed: false,
			reason: 'Used by planner, reviewer: point each at another harness on the Agents page first'
		});
	});

	it('is refused for Claude Code (Default) and for a harness every project lists', () => {
		expect(deleteState({ ...defaultHarness, used_by: [] })).toMatchObject({
			allowed: false,
			reason: expect.stringContaining('is not removed: disable it instead')
		});
		expect(deleteState({ ...sandbox, from: 'every project' })).toMatchObject({
			allowed: false,
			reason: expect.stringContaining("every project's settings")
		});
	});

	it("is allowed for the project's own harness no agent uses, and asks first", () => {
		expect(deleteState(sandbox)).toEqual({ allowed: true, reason: '' });
		expect(removeQuestion('Sandbox')).toBe(
			'Remove the harness Sandbox from this project? Its settings are lost.'
		);
	});
});

describe('the settings host action (S-0948)', () => {
	it('says it is off, naming no command, with the refusal of settings while it is off (S-1036)', () => {
		const enable = 'flai serve action enable settings';
		expect(harnessGate(view())).toMatchObject({ ok: true, text: '' });
		const off = { ...view(), here: false };
		expect(harnessGate(off).text).toBe(
			'Changing a harness needs the settings host action for this project.'
		);
		expect(harnessGate(off).refusal).toEqual({
			message: '',
			actions: [],
			action: 'settings',
			enable
		});
		const every = harnessGate(view(), true);
		expect(every.ok).toBe(false);
		expect(every.text).toBe('Changing a harness needs the settings host action for every project.');
		expect(every.refusal).toMatchObject({ action: 'settings', hostwide: true });
		expect(harnessGate(null).ok).toBe(false);
	});
});

describe("a test's checks beside their fields (S-0948)", () => {
	const probe: HarnessProbe = {
		harness: 'Sandbox',
		type: 'container',
		passed: false,
		checks: [
			{ name: 'program', state: 'passed', detail: 'docker is /usr/bin/docker' },
			{ name: 'version', state: 'passed', detail: 'docker --version answers 27' },
			{ name: 'args', state: 'skipped', detail: 'container cannot say' },
			{ name: 'guard', state: 'skipped', detail: "in a container the guard is the image's own" },
			{
				name: 'image',
				state: 'failed',
				detail: "claude-code's image my-image:1 is not on this host",
				fix: 'pull or build my-image:1'
			},
			{
				name: 'provider_key',
				state: 'failed',
				detail: 'KEY is not set',
				fix: "set KEY in flai serve's environment"
			},
			{ name: 'base_url', state: 'failed', detail: 'the provider has no base_url' }
		]
	};

	it('lays each failed check beside the field it names, and marks its tab', () => {
		const out = testOutcome(probe, sandbox);
		expect(out.passed).toBe(false);
		expect(out.byField).toEqual({
			images: "claude-code's image my-image:1 is not on this host; pull or build my-image:1",
			key_env: "KEY is not set; set KEY in flai serve's environment",
			base_url: 'the provider has no base_url'
		});
		expect(out.failedGroups).toEqual(['container', 'provider']);
		expect(out.checks.map((c) => [c.name, c.label, c.field, c.group])).toEqual([
			['program', 'program', 'program', 'program'],
			['version', 'version', 'program', 'program'],
			['args', 'arguments', 'args', 'program'],
			['guard', 'guard', 'guard', 'permissions'],
			['image', 'image', 'images', 'container'],
			['provider_key', "provider's key", 'key_env', 'provider'],
			['base_url', "provider's base URL", 'base_url', 'provider']
		]);
	});

	it("names a command harness's command for its program checks, an unknown type's type", () => {
		expect(checkField('program', 'command')).toBe('command');
		expect(checkField('version', 'claude-code')).toBe('program');
		expect(checkField('type', 'gemini')).toBe('type');
		expect(checkField('later', 'claude-code')).toBeUndefined();
		const out = testOutcome(
			{
				harness: 'Old',
				type: 'gemini',
				passed: false,
				checks: [{ name: 'type', state: 'failed', detail: 'no type gemini', fix: 'remove it' }]
			},
			{ name: 'Old', type: 'gemini' }
		);
		expect(out.byField).toEqual({ type: 'no type gemini; remove it' });
		expect(out.failedGroups).toEqual(['general']);
	});

	it('joins two failed checks on one field', () => {
		const out = testOutcome(
			{
				harness: 'Fast',
				type: 'claude-code',
				passed: false,
				checks: [
					{ name: 'program', state: 'failed', detail: 'a', fix: 'b' },
					{ name: 'version', state: 'failed', detail: 'c' }
				]
			},
			fast
		);
		expect(out.byField).toEqual({ program: 'a; b; c' });
	});
});

describe("flai's refusal beside its fields (S-0948)", () => {
	it('names the field each part of a refusal is about, a fix kept with its problem', () => {
		const url = 'agent.harnesses.Fast.base_url "x" is not an absolute URL';
		const fix = 'write one such as https://litellm.example.com';
		const key = 'agent.harnesses.Fast.key_env is not the name of an environment variable';
		expect(refusalFields(`${url}; ${fix}; ${key}`)).toEqual([
			{ field: 'base_url', reason: `${url}; ${fix}` },
			{ field: 'key_env', reason: key }
		]);
	});

	it('knows the name, type, clone, guard, args, program, and provider refusals', () => {
		const field = (text: string) => refusalFields(text)[0].field;
		expect(field('" x" is not a harness to set: harness name " x" starts with')).toBe('name');
		expect(field('this project lists a harness named "Fast" already: change it')).toBe('name');
		expect(field('add needs type, the adapter the harness runs: one of claude-code')).toBe('type');
		expect(field('type "gemini" is no adapter\'s: give one of claude-code')).toBe('type');
		expect(field('clone: harness name "-x" starts with "-"')).toBe('clone');
		expect(field('guard "x" is not taken: give "none"')).toBe('guard');
		expect(field('args is a list of strings')).toBe('args');
		expect(field('the program needs a program')).toBe('program');
		expect(field('agent.harnesses.Fast has no api; set it with flai ... --api <api>')).toBe('api');
		expect(field('agent.harnesses.Fast.spend_key_env is not the name')).toBe('spend_key_env');
		expect(field('agent.harnesses.Fast.models alias "X" is not a name')).toBe('models');
	});

	it('gives a refusal that names no field under the empty field', () => {
		const used = 'harness "Fast" is used by planning.agent, so it is not removed; then remove it';
		expect(refusalFields(used)).toEqual([{ field: '', reason: used }]);
	});
});

describe('the selected harness and tab in the address (S-0948)', () => {
	const names = ['Claude Code (Default)', 'Fast', 'Sandbox'];

	it('reads the harness the address names, else the first', () => {
		expect(selectedHarness(new URLSearchParams('harness=Fast'), names)).toBe('Fast');
		expect(selectedHarness(new URLSearchParams('harness=Gone'), names)).toBe(names[0]);
		expect(selectedHarness(new URLSearchParams(''), names)).toBe(names[0]);
		expect(selectedHarness(new URLSearchParams(''), [])).toBe('');
	});

	it("reads the tab the address names when the harness's tabs have it, else the first", () => {
		const tab = new URLSearchParams('tab=container');
		expect(selectedTab(tab, harnessGroups(sandbox))).toBe('container');
		expect(selectedTab(tab, harnessGroups(fast))).toBe('general');
		expect(selectedTab(new URLSearchParams(''), harnessGroups(fast))).toBe('general');
	});

	it('writes the harness, the first as no parameter, and drops a tab it does not have', () => {
		const params = new URLSearchParams('tab=container&x=1');
		expect(harnessSearch(params, 'Sandbox', names, harnessGroups(sandbox)).toString()).toBe(
			'tab=container&x=1&harness=Sandbox'
		);
		expect(harnessSearch(params, 'Fast', names, harnessGroups(fast)).toString()).toBe(
			'x=1&harness=Fast'
		);
		const onFast = new URLSearchParams('harness=Fast&tab=provider');
		expect(harnessSearch(onFast, names[0], names).toString()).toBe('tab=provider');
		expect(params.toString()).toBe('tab=container&x=1');
	});
});

describe("the notes beside a harness's lifts and key (S-0948)", () => {
	it('says what guard none and deny_protected give up, and when they change nothing', () => {
		expect(guardGivesUp(fast)).toMatch(/Fast runs flai guard, so this changes nothing here\.$/);
		expect(guardGivesUp(sandbox)).toMatch(/^none: a story's sub-agents run without flai guard/);
		expect(denyGivesUp(fast)).toMatch(/Fast asks before a protected write/);
		expect(denyGivesUp(sandbox)).toBe(
			'you say its arguments deny the protected paths; flai cannot check them.'
		);
	});

	it('says whether the key variables are set, never a key', () => {
		expect(keyLine(fast, false)).toBe('');
		expect(keyLine({ ...fast, key_env: 'K', key_set: true }, false)).toBe('key set');
		expect(keyLine({ ...fast, key_env: 'K' }, false)).toBe(
			"K is not set in flai serve's environment: an agent on Fast is refused at start"
		);
		expect(keyLine({ ...fast, spend_key_env: 'S' }, true)).toMatch(/^S is not set/);
	});
});
