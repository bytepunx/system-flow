// S-0595, ADR-0263: the kluster: block's components as the page edits them, a name and its build
// one argument a line, and as settings.manifest takes them, a list of {name, build}. S-0949,
// ADR-0372 § 4: an agent block written whole keeps enabled false while it is to be off.
import { describe, expect, it } from 'vitest';
import {
	DEFAULT_HARNESS,
	HARNESS_TYPES,
	HOSTWIDE,
	NOTIFY_CLEAR,
	SETTINGS_KINDS,
	SETTINGS_READS,
	HOSTWIDE_SETTLE,
	agentBlock,
	allowed,
	checksActions,
	commandText,
	componentList,
	ofHostAction,
	settingsOff,
	settingsPanel,
	componentRows,
	manifestRequest,
	notifySet,
	sameComponents,
	strategicChange,
	strategicForm,
	webhookText,
	type SettingsView,
	type StrategicSetting,
	type StrategicSettings
} from './settings';

describe('the components of the kluster: block (S-0595)', () => {
	it('reads the rows from the list the manifest has', () => {
		expect(
			componentRows([
				{ name: 'api', build: ['scripts/build.sh', 'api'] },
				{ name: 'web', build: [] }
			])
		).toEqual([
			{ name: 'api', build: 'scripts/build.sh\napi' },
			{ name: 'web', build: '' }
		]);
	});

	it('reads no rows from what is not a list of components', () => {
		expect(componentRows(undefined)).toEqual([]);
		expect(componentRows('api')).toEqual([]);
		expect(componentRows([1, null, { build: ['x'] }])).toEqual([]);
	});

	it('gives the list the rows say, names trimmed, builds as argument lists', () => {
		expect(
			componentList([
				{ name: ' api ', build: 'scripts/build.sh\n\napi\r\n' },
				{ name: '', build: '' },
				{ name: 'web', build: '' }
			])
		).toEqual([
			{ name: 'api', build: ['scripts/build.sh', 'api'] },
			{ name: 'web', build: [] }
		]);
	});

	it('tells two lists apart by name, build, and order', () => {
		const a = [
			{ name: 'api', build: ['b', 'api'] },
			{ name: 'web', build: ['b', 'web'] }
		];
		expect(
			sameComponents(
				a,
				a.map((c) => ({ ...c, build: [...c.build] }))
			)
		).toBe(true);
		expect(sameComponents(a, [a[1], a[0]])).toBe(false);
		expect(sameComponents(a, [a[0]])).toBe(false);
		expect(sameComponents(a, [a[0], { name: 'web', build: ['b'] }])).toBe(false);
		expect(sameComponents([], [])).toBe(true);
	});
});

describe('the harness change kinds (S-0948)', () => {
	const view: SettingsView = {
		here: true,
		everywhere: false,
		enable: 'flai serve action enable settings',
		enable_everywhere: 'flai serve action enable settings --all-projects'
	};

	it('sends every harness change as harness, and test as a read', () => {
		expect(SETTINGS_KINDS).toContain('harness');
		expect(SETTINGS_READS).toContain('harness_test');
		expect(SETTINGS_KINDS as readonly string[]).not.toContain('harness_test');
	});

	it("gates a harness change on the settings action, every project's when everywhere", () => {
		expect(allowed(view, 'harness')).toMatchObject({ ok: true, enable: view.enable });
		expect(allowed(view, 'harness', true)).toMatchObject({
			ok: false,
			enable: view.enable_everywhere
		});
	});

	it("names flai's harness types and the harness every project lists", () => {
		expect(HARNESS_TYPES).toEqual(['claude-code', 'command', 'container', 'opencode']);
		expect(DEFAULT_HARNESS).toBe('Claude Code (Default)');
	});
});

describe('an agent block written whole (S-0949, ADR-0372 § 4)', () => {
	it('gives the fields with the roles it had, enabled false only while it is to be off', () => {
		const roles = { explore: { model: 'claude-sonnet-5' } };
		expect(agentBlock(' Fast Claude ', '', { effort: 'low' }, roles, true)).toEqual({
			harness: 'Fast Claude',
			config: { effort: 'low' },
			roles
		});
		expect(agentBlock('Fast Claude', '', {}, undefined, false)).toEqual({
			harness: 'Fast Claude',
			enabled: false
		});
		expect(agentBlock('', '', {}, undefined, true)).toBeUndefined();
		expect(agentBlock('', '', {}, undefined, false)).toEqual({ enabled: false });
	});

	it("keeps a strategic agent turned off when its page saves the agent's fields", () => {
		const settings: StrategicSetting[] = [
			{
				key: 'planning.agent',
				kind: 'agent',
				meaning: '',
				set: true,
				value: { harness: 'Fast Claude', enabled: false }
			}
		];
		const before = strategicForm(settings);
		const now = strategicForm(settings);
		now.agents['planning.agent'].model = 'claude-sonnet-5';
		expect(strategicChange(settings, before, now)).toEqual({
			set: {
				'planning.agent': { harness: 'Fast Claude', model: 'claude-sonnet-5', enabled: false }
			},
			unset: []
		});
	});

	it('sends a frequency and a span of the day as typed, and an emptied one as an unset (S-0968)', () => {
		const settings: StrategicSetting[] = [
			{
				key: 'orchestration.schedule',
				kind: 'interval',
				meaning: '',
				set: true,
				value: '2h'
			},
			{ key: 'orchestration.quiet_hours', kind: 'span', meaning: '', set: false }
		];
		const before = strategicForm(settings);
		expect(before.values).toEqual({
			'orchestration.schedule': '2h',
			'orchestration.quiet_hours': ''
		});
		const now = strategicForm(settings);
		now.values['orchestration.schedule'] = '';
		now.values['orchestration.quiet_hours'] = '22:00-07:00';
		expect(strategicChange(settings, before, now)).toEqual({
			set: { 'orchestration.quiet_hours': '22:00-07:00' },
			unset: ['orchestration.schedule']
		});
	});

	it('asks settings.manifest for a change with an empty set or unset left out', () => {
		expect(manifestRequest({ set: { 'agent.enabled': false }, unset: [] })).toEqual({
			kind: 'manifest',
			set: { 'agent.enabled': false }
		});
		expect(manifestRequest({ set: {}, unset: ['planning.agent'] })).toEqual({
			kind: 'manifest',
			unset: ['planning.agent']
		});
	});
});

describe('the actions that settle a host-wide list (S-1040, ADR-0341 § 4)', () => {
	it('moves it into this project and clears it, each followed to its answer', () => {
		const [move, clear] = checksActions(true);
		expect(move).toEqual({
			method: 'settings.checks_move',
			params: {},
			label: 'Move the checks',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled: true
		});
		expect(clear).toEqual({
			method: 'settings.checks_clear',
			params: {},
			label: 'Clear the checks',
			follow: { kind: 'answer' },
			confirm:
				'Clear the host-wide checks? The list and its timeout are removed for good and moved into no project.',
			host_action: 'settings',
			enabled: true
		});
	});

	it('is off while settings is not on for every project', () => {
		expect(checksActions(false).map((a) => a.enabled)).toEqual([false, false]);
	});

	it('names the two actions and no command', () => {
		expect(HOSTWIDE_SETTLE).toContain('Move the checks');
		expect(HOSTWIDE_SETTLE).toContain('Clear the checks');
		expect(HOSTWIDE_SETTLE).not.toContain('flai serve checks');
	});
});

describe('the settings host action off, as a refusal (S-1036)', () => {
	const view: SettingsView = {
		here: false,
		everywhere: false,
		enable: 'flai serve enable settings',
		enable_everywhere: 'flai serve enable settings --all-projects'
	};

	it('gives the refusal of settings, turned on only in a shell, with the command kept unshown', () => {
		expect(allowed(view, 'manifest').refusal).toEqual({
			message: '',
			actions: [],
			action: 'settings',
			enable: view.enable
		});
		expect(allowed(view, 'dashboard_hosts').refusal).toEqual({
			message: '',
			actions: [],
			action: 'settings',
			enable: view.enable_everywhere,
			hostwide: true
		});
		expect(allowed(null, 'manifest')).toEqual({
			ok: false,
			enable: '',
			refusal: { message: '', actions: [], action: 'settings' }
		});
	});

	it("words it with the page's sentence", () => {
		expect(settingsOff('Read-only.', view.enable)).toEqual({
			message: 'Read-only.',
			actions: [],
			action: 'settings',
			enable: view.enable
		});
	});

	it('keeps a refusal for a host action for Refusal, and leaves one in words alone', () => {
		const off = { message: 'off.', actions: [], action: 'kluster' };
		expect(ofHostAction(off)).toBe(off);
		expect(ofHostAction({ message: 'no such key.', actions: [] })).toBeUndefined();
	});
});

describe('the reminder channel (S-1041)', () => {
	const view: SettingsView = {
		here: true,
		everywhere: false,
		enable: 'flai serve enable settings',
		enable_everywhere: 'flai serve enable settings --all-projects'
	};

	it('is a host-wide setting, sent as notify, that needs settings on for every project', () => {
		expect(SETTINGS_KINDS).toContain('notify');
		expect(HOSTWIDE).toContain('notify');
		expect(allowed(view, 'notify')).toEqual({
			ok: false,
			enable: view.enable_everywhere,
			refusal: settingsOff('', view.enable_everywhere, true)
		});
		expect(allowed({ ...view, everywhere: true }, 'notify').ok).toBe(true);
	});

	it('says whether each is set, with the host and the program alone', () => {
		const none = { url_set: false, url_host: '', command_set: false, command_program: '' };
		expect(webhookText(none)).toBe('not set');
		expect(commandText(none)).toBe('not set');
		const both = {
			url_set: true,
			url_host: 'https://ntfy.sh',
			command_set: true,
			command_program: 'curl'
		};
		expect(webhookText(both)).toBe('set, to https://ntfy.sh');
		expect(commandText(both)).toBe('set, runs curl');
		expect(webhookText({ ...both, url_host: '' })).toBe('set');
		expect(commandText({ ...both, command_program: '' })).toBe('set');
	});

	it('sends only the fields typed, trimmed, and nothing when neither is', () => {
		expect(notifySet(' https://ntfy.sh/t ', '')).toEqual({
			kind: 'notify',
			url: 'https://ntfy.sh/t'
		});
		expect(notifySet('', 'curl -d @- x')).toEqual({ kind: 'notify', command: 'curl -d @- x' });
		expect(notifySet('https://a.example', 'cat')).toEqual({
			kind: 'notify',
			url: 'https://a.example',
			command: 'cat'
		});
		expect(notifySet('  ', '\t')).toBeNull();
		expect(NOTIFY_CLEAR).toEqual({ kind: 'notify', clear: true });
	});
});

describe("the delegate's settings (S-1134)", () => {
	const settings: StrategicSetting[] = [
		{ key: 'roles.delegate.agent', kind: 'agent', meaning: '', set: false },
		{
			key: 'roles.delegate.schedule',
			kind: 'cron',
			default: '0 * * * *',
			meaning: '',
			set: false
		},
		{ key: 'roles.delegate.after', kind: 'duration', default: '30m', meaning: '', set: false }
	];
	const strategic: StrategicSettings = {
		editable: true,
		enable: 'flai serve enable settings',
		settings: [{ key: 'planning.agent', kind: 'agent', meaning: '', set: false }],
		roles: [
			{
				name: 'delegate',
				title: 'Delegate',
				path: 'design/workflows/roles/delegate.md',
				description: '',
				action: 'delegate',
				settings
			}
		]
	};

	it('are those flai lists for the role, and none from a flai that lists no delegate', () => {
		expect(settingsPanel(strategic, { role: 'delegate' })).toEqual({
			id: 'delegate',
			title: "The delegate's settings",
			prefix: 'roles.delegate.',
			rows: settings
		});
		expect(settingsPanel({ ...strategic, roles: [] }, { role: 'delegate' }).rows).toEqual([]);
		expect(settingsPanel({ ...strategic, roles: undefined }, { role: 'delegate' }).rows).toEqual(
			[]
		);
	});

	it('send a wait of 0 as typed, a model alone as the agent, and an emptied schedule as an unset', () => {
		const set = settings.map((s) =>
			s.key === 'roles.delegate.schedule' ? { ...s, value: 'daily', set: true } : s
		);
		const before = strategicForm(set);
		const now = strategicForm(set);
		now.values['roles.delegate.after'] = '0';
		now.values['roles.delegate.schedule'] = '';
		now.agents['roles.delegate.agent'].model = 'claude-sonnet-5';
		expect(strategicChange(set, before, now)).toEqual({
			set: { 'roles.delegate.agent': { model: 'claude-sonnet-5' }, 'roles.delegate.after': '0' },
			unset: ['roles.delegate.schedule']
		});
	});
});
