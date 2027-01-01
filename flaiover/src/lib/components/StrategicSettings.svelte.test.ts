import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import StrategicSettings from './StrategicSettings.svelte';
import type {
	StrategicBlock,
	StrategicSetting,
	StrategicSettings as Strategic
} from '$lib/settings';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

const settle = async () => {
	for (let i = 0; i < 8; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const q = <T extends HTMLElement = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
const labels = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent!.trim());
/** Each ID link inside an element: its ID, where it leads, and the tab it opens in (S-1084). */
const leads = (el: Element) =>
	[...el.querySelectorAll<HTMLAnchorElement>('a[data-id]')].map((a) => [
		a.dataset.id,
		a.getAttribute('href'),
		a.getAttribute('target')
	]);
const STORY = ['S-0042', '/items/S-0042', '_blank'];
const answer = (status: number, body: unknown) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});
function type(el: HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement, value: string) {
	el.value = value;
	el.dispatchEvent(
		new Event(el instanceof HTMLSelectElement ? 'change' : 'input', { bubbles: true })
	);
	flushSync();
}

function strategic(editable: boolean): Strategic {
	return {
		editable,
		enable: 'flai serve enable settings',
		settings: [
			{
				key: 'orchestration.permissions.promote_to_ready',
				kind: 'boolean',
				values: ['true', 'false'],
				default: 'false',
				meaning: 'Lets the orchestrator move a story to ready.',
				risk: 'Agents may pull, work, and spend on a story you have not chosen to start.',
				value: true,
				set: true
			},
			{
				key: 'orchestration.permissions.answer_threads',
				kind: 'choice',
				values: ['off', 'recommend', 'autonomous'],
				default: 'off',
				meaning: 'How the orchestrator answers threads.',
				risk: 'With autonomous, agents act on answers you did not give.',
				set: false
			},
			{
				key: 'orchestration.policy',
				kind: 'choice',
				values: ['cod', 'wsjf', 'throughput', 'fifo'],
				default: 'fifo',
				meaning: 'How the ready column is ordered.',
				value: 'cod',
				set: true
			},
			{
				key: 'orchestration.release.count',
				kind: 'number',
				whole: true,
				meaning: 'The number of accepted stories at which a release is due.',
				value: 3,
				set: true
			},
			{
				key: 'planning.agent',
				kind: 'agent',
				meaning: "The planner's agent, over the project's.",
				value: { model: 'claude-sonnet-5', config: { effort: 'medium' } },
				set: true
			},
			{
				key: 'planning.schedule',
				kind: 'cron',
				meaning: 'When flai serve runs the planner over the ready column.',
				value: 'daily',
				set: true
			},
			{
				key: 'planning.cycle',
				kind: 'duration',
				default: '168h',
				meaning: "The period a cost of delay's time lost is counted over.",
				set: false
			},
			{
				key: 'analysis.schedule',
				kind: 'cron',
				meaning: 'When flai serve runs the analyzer.',
				set: false
			}
		]
	};
}

/** The strategic block with a role the project defines, reviewer, as settings.get lists it (S-0420). */
function withReviewer(editable: boolean): Strategic {
	return {
		...strategic(editable),
		roles: [
			{
				name: 'reviewer',
				title: 'Reviewer',
				path: 'design/workflows/roles/reviewer.md',
				description: 'Reviews a story against the conventions, for flai serve.',
				action: 'review',
				settings: [
					{
						key: 'roles.reviewer.agent',
						kind: 'agent',
						meaning: 'The agent of the role reviewer, over the project agent.',
						set: false
					},
					{
						key: 'roles.reviewer.schedule',
						kind: 'cron',
						meaning: 'When the role reviewer runs on its schedule.',
						value: 'daily',
						set: true
					},
					{
						key: 'roles.reviewer.permissions.publish',
						kind: 'boolean',
						values: ['true', 'false'],
						default: 'false',
						meaning: 'Lets the role reviewer publish a release.',
						value: true,
						set: true,
						allows: ['release_publish', 'flai release when own-thread']
					}
				]
			}
		]
	};
}

describe('StrategicSettings (S-0229)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});

	function show(block: StrategicBlock, s: Strategic, onsaved?: () => void) {
		c = mount(StrategicSettings, {
			target: document.body,
			props: { block, strategic: s, onsaved }
		});
		flushSync();
	}
	function posts(status = 200, body: unknown = { set: [], unset: [], warnings: [] }) {
		const sent: Record<string, unknown>[] = [];
		api.mockImplementation(async (url: string, init?: { body?: string }) => {
			if (url === '/api/host') return answer(200, { host_enabled: true });
			sent.push(JSON.parse(init!.body!));
			return answer(status, body);
		});
		return sent;
	}

	it("shows only its block's keys, each with its meaning, a permission's risk, and an unset key's default", () => {
		show('orchestration', strategic(true));
		expect(q('row-orchestration.policy')).not.toBeNull();
		expect(q('row-planning.agent')).toBeNull();
		expect(q('row-orchestration.permissions.promote_to_ready')?.textContent).toContain(
			'Lets the orchestrator move a story to ready.'
		);
		expect(q('risk-orchestration.permissions.promote_to_ready')?.textContent).toContain(
			'Agents may pull'
		);
		expect(q('risk-orchestration.policy')).toBeNull();
		expect(q('default-orchestration.permissions.answer_threads')?.textContent).toContain('off');
		expect(q('default-orchestration.policy')).toBeNull();
		const toggle = q<HTMLInputElement>('input-orchestration.permissions.promote_to_ready')!;
		expect(toggle.getAttribute('role')).toBe('switch');
		expect(toggle.checked).toBe(true);
		const label = document.querySelector(`label[for="${toggle.id}"]`);
		expect(label?.textContent).toBe('promote_to_ready');
		expect(q<HTMLInputElement>('input-orchestration.release.count')!.step).toBe('1');
	});

	it('saves a changed key and posts only that key, then says so and calls onsaved', async () => {
		const sent = posts(200, { set: [], unset: [], commit: 'abcdef123456', warnings: [] });
		const onsaved = vi.fn();
		show('orchestration', strategic(true), onsaved);
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(true);
		type(q<HTMLSelectElement>('input-orchestration.policy')!, 'wsjf');
		q<HTMLButtonElement>('strategic-save')!.click();
		await settle();
		expect(api).toHaveBeenCalledWith('/api/settings', expect.objectContaining({ method: 'POST' }));
		expect(sent).toEqual([{ kind: 'manifest', set: { 'orchestration.policy': 'wsjf' } }]);
		expect(onsaved).toHaveBeenCalledOnce();
		expect(q('strategic-said')?.textContent).toContain('saved in abcdef1');
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(true);
	});

	// S-0968: the orchestrator's frequency and quiet hours, each with how to write it
	describe('a frequency and a span of the day', () => {
		const schedule = 'orchestration.schedule';
		const quiet = 'orchestration.quiet_hours';
		const withTimes = (value?: { schedule: string; quiet: string }): Strategic => ({
			...strategic(true),
			settings: [
				{
					key: schedule,
					kind: 'interval',
					meaning: 'How often flai serve starts an orchestrator run.',
					value: value?.schedule,
					set: !!value
				},
				{
					key: quiet,
					kind: 'span',
					meaning: 'The span of each day in which nothing starts it.',
					value: value?.quiet,
					set: !!value
				}
			]
		});

		it('says how to write each, with no cron example, and ties it to its input', () => {
			show('orchestration', withTimes());
			const often = q<HTMLInputElement>(`input-${schedule}`)!;
			const span = q<HTMLInputElement>(`input-${quiet}`)!;
			expect(often.placeholder).toBe('2h');
			expect(span.placeholder).toBe('22:00-07:00');
			expect(q(`hint-${schedule}`)!.textContent).toContain('30m, 2h, 1d, or 1w');
			expect(q(`hint-${quiet}`)!.textContent).toContain('the host flai runs on');
			expect(q(`hint-${quiet}`)!.textContent).toContain('past midnight');
			expect(document.body.textContent).not.toMatch(/cron|\* \*/);
			for (const [input, key] of [
				[often, schedule],
				[span, quiet]
			] as const)
				expect(input.getAttribute('aria-describedby')!.split(' ')).toContain(q(`hint-${key}`)!.id);
		});

		it('sends each as typed', async () => {
			const sent = posts();
			show('orchestration', withTimes());
			type(q<HTMLInputElement>(`input-${schedule}`)!, '1d');
			type(q<HTMLInputElement>(`input-${quiet}`)!, '22:00-07:00');
			q<HTMLButtonElement>('strategic-save')!.click();
			await settle();
			expect(sent).toEqual([
				{ kind: 'manifest', set: { [schedule]: '1d', [quiet]: '22:00-07:00' } }
			]);
		});

		it('shows what is set and unsets each when cleared', async () => {
			const sent = posts();
			show('orchestration', withTimes({ schedule: '2h', quiet: '23:30-06:15' }));
			expect(q<HTMLInputElement>(`input-${schedule}`)!.value).toBe('2h');
			expect(q<HTMLInputElement>(`input-${quiet}`)!.value).toBe('23:30-06:15');
			type(q<HTMLInputElement>(`input-${schedule}`)!, '');
			type(q<HTMLInputElement>(`input-${quiet}`)!, '');
			q<HTMLButtonElement>('strategic-save')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'manifest', unset: [schedule, quiet] }]);
		});

		it("shows flai's refusal in its words and keeps what was typed", async () => {
			const reason =
				'"10pm-7am" is not a span of the day; write one such as 22:00-07:00, HH:MM-HH:MM in 24-hour time';
			posts(400, { error: 'refused', refused: [{ field: quiet, reason }] });
			show('orchestration', withTimes());
			type(q<HTMLInputElement>(`input-${quiet}`)!, '10pm-7am');
			q<HTMLButtonElement>('strategic-save')!.click();
			await settle();
			expect(q(`refused-${quiet}`)!.textContent).toContain(reason);
			expect(q<HTMLInputElement>(`input-${quiet}`)!.value).toBe('10pm-7am');
		});
	});

	it('posts an emptied field as an unset, a switch as a boolean, and an agent as an object', async () => {
		const sent = posts();
		show('planning', strategic(true));
		type(q<HTMLInputElement>('input-planning.schedule')!, '  ');
		type(q<HTMLInputElement>('input-planning.agent-harness')!, 'claude-code');
		q<HTMLButtonElement>('strategic-save')!.click();
		await settle();
		expect(sent).toEqual([
			{
				kind: 'manifest',
				set: {
					'planning.agent': {
						harness: 'claude-code',
						model: 'claude-sonnet-5',
						config: { effort: 'medium' }
					}
				},
				unset: ['planning.schedule']
			}
		]);

		unmount(c!);
		document.body.innerHTML = '';
		show('orchestration', strategic(true));
		const toggle = q<HTMLInputElement>('input-orchestration.permissions.promote_to_ready')!;
		toggle.click();
		flushSync();
		type(q<HTMLInputElement>('input-orchestration.release.count')!, '5');
		q<HTMLButtonElement>('strategic-save')!.click();
		await settle();
		expect(sent[1]).toEqual({
			kind: 'manifest',
			set: {
				'orchestration.permissions.promote_to_ready': false,
				'orchestration.release.count': 5
			}
		});
	});

	it("shows a refusal's reason under its field, keeps what was typed, and a field not shown at the top", async () => {
		const sent = posts(422, {
			error: 'orchestration.release.count: must be a whole number; orchestration.release: x',
			refused: [
				{ field: 'orchestration.release.count', reason: 'must be a whole number' },
				{ field: 'orchestration.release', reason: 'theme needs an epic or a tag' }
			]
		});
		const onsaved = vi.fn();
		show('orchestration', strategic(true), onsaved);
		type(q<HTMLInputElement>('input-orchestration.release.count')!, '2.5');
		q<HTMLButtonElement>('strategic-save')!.click();
		await settle();
		expect(sent).toEqual([{ kind: 'manifest', set: { 'orchestration.release.count': 2.5 } }]);
		const under = q('refused-orchestration.release.count')!;
		expect(under.textContent).toContain('must be a whole number');
		expect(q('row-orchestration.release.count')!.contains(under)).toBe(true);
		const input = q<HTMLInputElement>('input-orchestration.release.count')!;
		expect(input.value).toBe('2.5');
		expect(input.getAttribute('aria-invalid')).toBe('true');
		expect(input.getAttribute('aria-describedby')).toContain(under.id);
		expect(q('strategic-refused')?.textContent).toContain('theme needs an epic or a tag');
		expect(q('strategic-said')?.getAttribute('role')).toBe('alert');
		expect(onsaved).not.toHaveBeenCalled();
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(false);
	});

	it('refuses a config line that is not key=value under its field without posting', async () => {
		posts();
		show('planning', strategic(true));
		type(q<HTMLTextAreaElement>('input-planning.agent-config')!, 'effort');
		q<HTMLButtonElement>('strategic-save')!.click();
		await settle();
		expect(api).not.toHaveBeenCalled();
		expect(q('refused-planning.agent')?.textContent).toContain('config: "effort" is not key=value');
		expect(q<HTMLTextAreaElement>('input-planning.agent-config')!.value).toBe('effort');
	});

	it('is read-only, with the reason and that settings is turned on only in a shell, while it is off', () => {
		show('analysis', strategic(false));
		const note = q('strategic-readonly')!;
		expect(note.textContent).toContain('settings host action is off');
		expect(note.querySelector('[data-testid="refusal-shell-only"]')!.textContent).toContain(
			'turned on only in a shell on the host'
		);
		expect(note.querySelector('[data-testid="refusal-why"]')).not.toBeNull();
		expect(labels()).toEqual([]);
		expect(document.body.textContent).not.toContain('flai serve enable');
		const inputs = document.querySelectorAll<HTMLInputElement>('[data-testid^="input-"]');
		expect(inputs.length).toBeGreaterThan(0);
		for (const el of inputs) expect(el.disabled).toBe(true);
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(true);
	});

	it('says settings is turned on only in a shell, naming no command, when the host answers Disabled', async () => {
		posts(403, {
			error: 'the settings host action is off',
			action: 'settings',
			enable: 'flai serve enable settings'
		});
		show('planning', strategic(true));
		type(q<HTMLInputElement>('input-planning.cycle')!, '72h');
		q<HTMLButtonElement>('strategic-save')!.click();
		await settle();
		const said = q('strategic-said')!;
		expect(said.textContent).toContain('the settings host action is off');
		expect(said.querySelector('[data-testid="refusal-shell-only"]')).not.toBeNull();
		expect(labels()).toEqual([]);
		expect(document.body.textContent).not.toContain('flai serve enable');
	});

	describe('a save refused for a host action (S-1036)', () => {
		const OFF =
			'the host action "plan" is not enabled for this project. On the host, in the project, run: flai serve enable plan';
		const turnOn = (enabled: boolean) => ({
			method: 'settings.action',
			params: { action: 'plan', on: true },
			label: 'Turn on plan',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled
		});
		const save = async (body: unknown) => {
			posts(403, body);
			show('planning', strategic(true));
			type(q<HTMLInputElement>('input-planning.cycle')!, '72h');
			q<HTMLButtonElement>('strategic-save')!.click();
			await settle();
		};

		it('draws its Turn on as a button while settings is on', async () => {
			await save({ error: OFF, action: 'plan', actions: [turnOn(true)] });
			expect(q('refusal-message')!.textContent).toBe(
				'the host action "plan" is not enabled for this project.'
			);
			expect(labels()).toEqual(['Turn on plan']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it("offers Upgrade flai for an older flai's refusal with only the command", async () => {
			await save({ error: OFF, enable: 'flai serve enable plan' });
			expect(q('refusal-upgrade')).not.toBeNull();
			expect(labels()).toEqual(['Upgrade flai']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it('draws no Turn on while settings is off, but that it is turned on only in a shell', async () => {
			await save({ error: OFF, action: 'plan', actions: [turnOn(false)] });
			expect(labels()).toEqual([]);
			expect(q('action-shell-only')!.textContent).toContain(
				'settings is turned on only in a shell'
			);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});
	});

	describe('the IDs flai names (S-1084)', () => {
		const COUNT = 'orchestration.release.count';
		const save = async () => {
			type(q<HTMLInputElement>(`input-${COUNT}`)!, '2');
			q<HTMLButtonElement>('strategic-save')!.click();
			await settle();
		};

		it('links them in the reason under a refused field and in one at the top, in a new tab', async () => {
			posts(422, {
				refused: [
					{ field: COUNT, reason: 'S-0042 holds it' },
					{ field: 'orchestration.release', reason: 'S-0042 holds the release' }
				]
			});
			show('orchestration', strategic(true));
			await save();
			expect(q(`refused-${COUNT}`)!.textContent!.trim()).toBe('S-0042 holds it');
			expect(leads(q(`refused-${COUNT}`)!)).toEqual([STORY]);
			expect(q('strategic-refused')!.textContent!.trim()).toBe(
				'orchestration.release: S-0042 holds the release'
			);
			expect(leads(q('strategic-refused')!)).toEqual([STORY]);
			expect(leads(q('strategic-said')!)).toEqual([]);
		});

		it('links them in a refusal with only an error, and in why flai could not be reached', async () => {
			posts(409, { error: 'S-0042 is writing system-flow.yaml' });
			show('orchestration', strategic(true));
			await save();
			expect(q('strategic-said')!.textContent).toBe('S-0042 is writing system-flow.yaml');
			expect(leads(q('strategic-said')!)).toEqual([STORY]);
			api.mockRejectedValue(new Error('no answer while S-0042 deploys'));
			await save();
			expect(q('strategic-said')!.textContent).toBe('no answer while S-0042 deploys');
			expect(leads(q('strategic-said')!)).toEqual([STORY]);
		});

		it('reads a save that passed as before, with no link', async () => {
			posts(200, { commit: 'abcdef1234' });
			show('orchestration', strategic(true));
			await save();
			expect(q('strategic-said')!.textContent).toBe('saved in abcdef1');
			expect(leads(q('strategic-said')!)).toEqual([]);
		});
	});
});

describe('StrategicSettings for a role (S-0420)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});

	function show(role: string, s: Strategic, onsaved?: () => void) {
		c = mount(StrategicSettings, { target: document.body, props: { role, strategic: s, onsaved } });
		flushSync();
	}

	it("lists a defined role's agent, schedule, and permissions, each permission with what it allows", () => {
		show('reviewer', withReviewer(true));
		const panel = q('strategic-reviewer')!;
		expect(panel.querySelector('h2')?.textContent).toBe("The reviewer's settings");
		for (const key of [
			'roles.reviewer.agent',
			'roles.reviewer.schedule',
			'roles.reviewer.permissions.publish'
		])
			expect(q(`row-${key}`)).not.toBeNull();
		expect(q('row-planning.agent')).toBeNull();
		expect(q('row-orchestration.policy')).toBeNull();
		expect(q('default-roles.reviewer.agent')?.textContent).toContain("the project's agent");
		expect(q<HTMLInputElement>('input-roles.reviewer.agent-harness')).not.toBeNull();
		expect(q<HTMLInputElement>('input-roles.reviewer.schedule')!.value).toBe('daily');
		const toggle = q<HTMLInputElement>('input-roles.reviewer.permissions.publish')!;
		expect(toggle.getAttribute('role')).toBe('switch');
		expect(toggle.checked).toBe(true);
		expect(document.querySelector(`label[for="${toggle.id}"]`)?.textContent).toBe('publish');
		const allows = q('allows-roles.reviewer.permissions.publish')!;
		expect(allows.textContent).toContain('release_publish');
		expect(allows.textContent).toContain('flai release when own-thread');
		expect(toggle.getAttribute('aria-describedby')).toContain(allows.id);
		expect(q('row-roles.reviewer.permissions.publish')!.contains(allows)).toBe(true);
		expect(panel.querySelector('h3')?.textContent).toBe('permissions');
	});

	it("saves a defined role's changed keys through settings.manifest while settings is on", async () => {
		const sent: Record<string, unknown>[] = [];
		api.mockImplementation(async (_url: string, init?: { body?: string }) => {
			sent.push(JSON.parse(init!.body!));
			return answer(200, { set: [], unset: [], commit: 'abcdef123456', warnings: [] });
		});
		const onsaved = vi.fn();
		show('reviewer', withReviewer(true), onsaved);
		expect(q('strategic-readonly')).toBeNull();
		type(q<HTMLInputElement>('input-roles.reviewer.schedule')!, '0 6 * * 1');
		q<HTMLInputElement>('input-roles.reviewer.permissions.publish')!.click();
		type(q<HTMLInputElement>('input-roles.reviewer.agent-model')!, 'claude-sonnet-5');
		q<HTMLButtonElement>('strategic-save')!.click();
		await settle();
		expect(api).toHaveBeenCalledWith('/api/settings', expect.objectContaining({ method: 'POST' }));
		expect(sent).toEqual([
			{
				kind: 'manifest',
				set: {
					'roles.reviewer.agent': { model: 'claude-sonnet-5' },
					'roles.reviewer.schedule': '0 6 * * 1',
					'roles.reviewer.permissions.publish': false
				}
			}
		]);
		expect(onsaved).toHaveBeenCalledOnce();
		expect(q('strategic-said')?.textContent).toContain('saved in abcdef1');
	});

	it("shows a defined role's settings read-only while settings is off", () => {
		show('reviewer', withReviewer(false));
		expect(q('strategic-readonly')?.textContent).toContain('settings host action is off');
		expect(q('refusal-shell-only')).not.toBeNull();
		expect(document.body.textContent).not.toContain('flai serve enable');
		const inputs = document.querySelectorAll<HTMLInputElement>('[data-testid^="input-"]');
		expect(inputs.length).toBe(5);
		for (const el of inputs) expect(el.disabled).toBe(true);
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(true);
		expect(q('allows-roles.reviewer.permissions.publish')).not.toBeNull();
	});

	it("shows a built-in role's block, and a line for a role flai lists no settings for", () => {
		show('planner', withReviewer(true));
		expect(q('strategic-planning')?.querySelector('h2')?.textContent).toBe(
			"The planner's settings"
		);
		expect(q('row-planning.agent')).not.toBeNull();
		expect(q('row-roles.reviewer.agent')).toBeNull();
		unmount(c!);
		document.body.innerHTML = '';

		show('reviewer', strategic(true));
		expect(q('strategic-none')?.textContent).toContain('no settings for this role');
		expect(q('strategic-save')).toBeNull();
		expect(document.querySelectorAll('[data-testid^="input-"]').length).toBe(0);
	});
});

describe("the delegate's settings (S-1134)", () => {
	const AGENT = 'roles.delegate.agent';
	const SCHEDULE = 'roles.delegate.schedule';
	const AFTER = 'roles.delegate.after';
	const KEYS = [AGENT, SCHEDULE, AFTER];
	/** settings.get's strategic block with the delegate as flai lists it, nothing set. */
	const withDelegate = (editable: boolean): Strategic => ({
		...strategic(editable),
		roles: [
			{
				name: 'delegate',
				title: 'Delegate',
				path: 'design/workflows/roles/delegate.md',
				description: 'Acts on behalf of the operator.',
				action: 'delegate',
				settings: [
					{
						key: AGENT,
						kind: 'agent',
						meaning: "The agent of the role delegate, over the project's.",
						set: false
					},
					{
						key: SCHEDULE,
						kind: 'cron',
						default: '0 * * * *',
						meaning: 'When the delegate is started on its schedule.',
						set: false
					},
					{
						key: AFTER,
						kind: 'duration',
						default: '30m',
						meaning: 'How long a thread that awaits you waits before the delegate takes it.',
						set: false
					}
				]
			}
		]
	});
	const input = (id: string) => q<HTMLInputElement>(`input-${id}`)!;
	const save = async () => {
		q<HTMLButtonElement>('strategic-save')!.click();
		await settle();
	};
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});
	function show(editable = true, onsaved?: () => void) {
		c = mount(StrategicSettings, {
			target: document.body,
			props: { role: 'delegate', strategic: withDelegate(editable), onsaved }
		});
		flushSync();
	}

	it('shows its agent, its schedule, and its wait, each with its meaning and its default', () => {
		show();
		expect(q('strategic-delegate')!.querySelector('h2')!.textContent).toBe(
			"The delegate's settings"
		);
		expect(
			[...document.querySelectorAll<HTMLElement>('[data-testid^="row-"]')].map(
				(r) => r.dataset.testid
			)
		).toEqual(KEYS.map((k) => `row-${k}`));
		for (const s of withDelegate(true).roles![0].settings)
			expect(q(`row-${s.key}`)!.textContent).toContain(s.meaning);
		expect(q(`default-${AGENT}`)!.textContent).toContain("the project's agent");
		expect(q(`default-${SCHEDULE}`)!.querySelector('code')!.textContent).toBe('0 * * * *');
		expect(q(`default-${AFTER}`)!.querySelector('code')!.textContent).toBe('30m');
		expect([input(SCHEDULE).value, input(SCHEDULE).placeholder]).toEqual(['', '0 * * * *']);
		expect([input(AFTER).value, input(AFTER).placeholder]).toEqual(['', '30m']);
	});

	it('saves a changed harness and model alone, through settings.manifest', async () => {
		const onsaved = vi.fn();
		api.mockResolvedValue(answer(200, { set: [], unset: [], commit: 'abcdef1234', warnings: [] }));
		show(true, onsaved);
		type(input(`${AGENT}-harness`), 'Fast Claude');
		type(input(`${AGENT}-model`), 'claude-sonnet-5');
		await save();
		expect(api).toHaveBeenCalledOnce();
		const [url, init] = api.mock.calls[0];
		expect([url, init.method]).toEqual(['/api/settings', 'POST']);
		expect(JSON.parse(init.body)).toEqual({
			kind: 'manifest',
			set: { [AGENT]: { harness: 'Fast Claude', model: 'claude-sonnet-5' } }
		});
		expect(q('strategic-said')!.textContent).toContain('saved in abcdef1');
		expect(onsaved).toHaveBeenCalledOnce();
	});

	it('saves a changed wait and schedule as typed', async () => {
		api.mockResolvedValue(answer(200, { commit: 'abcdef1234' }));
		show();
		type(input(AFTER), '0');
		type(input(SCHEDULE), '0 */4 * * *');
		await save();
		expect(JSON.parse(api.mock.calls[0][1].body)).toEqual({
			kind: 'manifest',
			set: { [SCHEDULE]: '0 */4 * * *', [AFTER]: '0' }
		});
	});

	it('keeps what was typed when flai refuses it, with the reason under the field', async () => {
		const reason =
			'"soon" is not a duration; write one such as 30m or 2h, 0 for no wait, or unset it for 30m';
		const onsaved = vi.fn();
		api.mockResolvedValue(
			answer(422, { error: `${AFTER} ${reason}`, refused: [{ field: AFTER, reason }] })
		);
		show(true, onsaved);
		type(input(AFTER), 'soon');
		await save();
		const under = q(`refused-${AFTER}`)!;
		expect(under.textContent).toContain(reason);
		expect(q(`row-${AFTER}`)!.contains(under)).toBe(true);
		expect(input(AFTER).value).toBe('soon');
		expect(input(AFTER).getAttribute('aria-invalid')).toBe('true');
		expect(q(`refused-${SCHEDULE}`)).toBeNull();
		expect(onsaved).not.toHaveBeenCalled();
	});

	it('disables every input, saying why, while the settings host action is off', () => {
		show(false);
		expect(q('strategic-readonly')!.textContent).toContain('settings host action is off');
		const inputs = [...document.querySelectorAll<HTMLInputElement>('[data-testid^="input-"]')];
		expect(inputs.map((el) => el.dataset.testid)).toEqual([
			`input-${AGENT}-harness`,
			`input-${AGENT}-model`,
			`input-${AGENT}-config`,
			`input-${SCHEDULE}`,
			`input-${AFTER}`
		]);
		for (const el of inputs) expect(el.disabled).toBe(true);
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(true);
	});
});

describe("the delegate's classes of decision (ADR-0433 § 4)", () => {
	const PREFIX = 'roles.delegate.permissions.';
	const OFF = '. Off, the delegate leaves such a thread to you.';
	/** Each class as flai lists it: its key's last part, its name on the page, and what it covers. */
	const CLASSES = [
		['design', 'Design', 'A choice in an ADR, a plan, or a design document'],
		['scope', 'Scope', 'What a story covers, and what is left to another'],
		['waivers', 'Waivers', 'A criterion that goes to review unticked'],
		[
			'protected_paths',
			'Protected paths',
			'A permission prompt for a path Claude Code protects, and the acceptance of a story that changes one'
		],
		['figures', 'Figures', 'A cost of delay input, an estimate, or a limit'],
		['spend', 'Spend', 'Money: a paid service, a price, or a budget'],
		['host', 'Host', 'Software or configuration on your machine, and your settings'],
		[
			'outside',
			'Outside',
			'An act outside the repository: a message, a publish, or a change in another service'
		],
		['routine', 'Routine', 'Anything else, such as an order of steps, a retry, or a sync']
	] as const;
	const AFTER: StrategicSetting = {
		key: 'roles.delegate.after',
		kind: 'duration',
		default: '30m',
		meaning: 'How long a thread that awaits you waits before the delegate takes it.',
		set: false
	};
	/** settings.get's strategic block with the delegate's wait and its classes, those of off turned off. */
	const listing = (off: string[] = [], editable = true, classes = true): Strategic => ({
		...strategic(editable),
		roles: [
			{
				name: 'delegate',
				title: 'Delegate',
				path: 'design/workflows/roles/delegate.md',
				description: 'Acts on behalf of the operator.',
				action: 'delegate',
				settings: [
					AFTER,
					...(classes ? CLASSES : []).map(([name, , covers]): StrategicSetting => ({
						key: PREFIX + name,
						kind: 'boolean',
						values: ['true', 'false'],
						default: 'true',
						meaning: covers + OFF,
						...(off.includes(name) ? { value: false, set: true } : { set: false })
					}))
				]
			}
		]
	});
	const toggle = (name: string) => q<HTMLInputElement>(`input-${PREFIX}${name}`)!;
	const switches = () => [...document.querySelectorAll<HTMLInputElement>('[role="switch"]')];
	const headings = () => [...document.querySelectorAll('h3')].map((h) => h.textContent);
	const posted = () =>
		api.mock.calls
			.filter(([, init]) => init?.method === 'POST')
			.map(([, init]) => JSON.parse(init.body));
	const flip = (name: string) => {
		toggle(name).click();
		flushSync();
	};
	const save = async () => {
		q<HTMLButtonElement>('strategic-save')!.click();
		await settle();
	};
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});
	/** Mounts the delegate's panel with props a test changes, as the page does when it reads again. */
	function show(s: Strategic, on = true) {
		const props = $state({
			role: 'delegate',
			strategic: s,
			action: { name: 'delegate', enabled: on }
		});
		c = mount(StrategicSettings, { target: document.body, props });
		flushSync();
		return props;
	}

	it('shows the nine on while unset, each in words with its key and what it covers, under one heading', () => {
		show(listing());
		expect(headings()).toEqual(['Decisions the delegate may make for you']);
		const head = document.querySelector('h3')!.parentElement!;
		expect(head.textContent).toContain('on until you turn it off');
		expect(head.textContent).toContain('a kind that is off stay with you');
		expect(switches().map((s) => s.dataset.testid)).toEqual(
			CLASSES.map(([name]) => `input-${PREFIX}${name}`)
		);
		for (const [name, words, covers] of CLASSES) {
			const input = toggle(name);
			expect(input.checked).toBe(true);
			expect([...input.labels!].map((l) => l.textContent)).toEqual([words]);
			const row = q(`row-${PREFIX}${name}`)!;
			expect(row.querySelector('code')!.textContent).toBe(PREFIX + name);
			const about = input.getAttribute('aria-describedby')!.split(' ');
			expect(about.map((i) => document.getElementById(i)!.textContent)).toEqual([covers + OFF]);
		}
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(true);
	});

	it('shows one that is off as off, and the rest on', () => {
		show(listing(['spend', 'design']));
		expect(
			switches()
				.filter((s) => !s.checked)
				.map((s) => s.dataset.testid)
		).toEqual([`input-${PREFIX}design`, `input-${PREFIX}spend`]);
		expect(q(`default-${PREFIX}spend`)).toBeNull();
	});

	it('sends false for one turned off, and true, which has flai remove the key, once it is on again', async () => {
		api.mockResolvedValue(answer(200, { set: [], unset: [], commit: 'abcdef1234', warnings: [] }));
		const props = show(listing());
		flip('protected_paths');
		await save();
		expect(posted()).toEqual([{ kind: 'manifest', set: { [`${PREFIX}protected_paths`]: false } }]);
		expect(q('strategic-said')!.textContent).toBe('saved in abcdef1');
		props.strategic = listing(['protected_paths']);
		flushSync();
		expect(toggle('protected_paths').checked).toBe(false);
		flip('protected_paths');
		await save();
		expect(posted()[1]).toEqual({
			kind: 'manifest',
			set: { [`${PREFIX}protected_paths`]: true }
		});
		props.strategic = listing();
		flushSync();
		expect(toggle('protected_paths').checked).toBe(true);
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(true);
	});

	it('has nothing to save when one is turned off and on again before a save', () => {
		show(listing());
		flip('host');
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(false);
		flip('host');
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(true);
	});

	it('keeps what was chosen when flai refuses the save, with the reason under the switch', async () => {
		const reason = 'only the operator changes a class of decision';
		api.mockResolvedValue(
			answer(422, { error: reason, refused: [{ field: `${PREFIX}figures`, reason }] })
		);
		show(listing());
		flip('figures');
		await save();
		expect(toggle('figures').checked).toBe(false);
		expect(toggle('figures').getAttribute('aria-invalid')).toBe('true');
		const under = q(`refused-${PREFIX}figures`)!;
		expect(under.textContent).toContain(reason);
		expect(q(`row-${PREFIX}figures`)!.contains(under)).toBe(true);
		expect(toggle('figures').getAttribute('aria-describedby')!.split(' ')).toContain(under.id);
		expect(q(`refused-${PREFIX}design`)).toBeNull();
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(false);
	});

	it('disables the nine, saying why, while the settings host action is off', () => {
		show(listing([], false));
		expect(q('strategic-readonly')!.textContent).toContain('settings host action is off');
		expect(switches()).toHaveLength(9);
		for (const s of switches()) expect(s.disabled).toBe(true);
		expect(q('host-action-notice')).toBeNull();
	});

	it('says over the switches that the delegate host action is off, and they still save', async () => {
		api.mockResolvedValue(answer(200, { commit: 'abcdef1234' }));
		const props = show(listing(), false);
		const notice = q('host-action-notice')!;
		expect(notice.textContent).toContain('host action is off for this project');
		expect(q('host-action-notice-what')!.textContent).toContain(
			'The delegate decides nothing until it is on.'
		);
		expect(labels()).toEqual(['Turn on delegate']);
		expect(
			notice.compareDocumentPosition(toggle('design')) & Node.DOCUMENT_POSITION_FOLLOWING
		).toBeTruthy();
		for (const s of switches()) expect(s.disabled).toBe(false);
		flip('spend');
		await save();
		expect(posted()).toEqual([{ kind: 'manifest', set: { [`${PREFIX}spend`]: false } }]);
		props.action = { name: 'delegate', enabled: true };
		flushSync();
		expect(q('host-action-notice')).toBeNull();
		expect(switches()).toHaveLength(9);
	});

	it('shows no heading and no notice with an older flai that lists no classes', () => {
		show(listing([], true, false), false);
		expect(q(`row-${AFTER.key}`)).not.toBeNull();
		expect(headings()).toEqual([]);
		expect(switches()).toEqual([]);
		expect(q('host-action-notice')).toBeNull();
	});

	it("leaves another role's permissions as they were, its host action off or on", () => {
		c = mount(StrategicSettings, {
			target: document.body,
			props: {
				role: 'reviewer',
				strategic: withReviewer(true),
				action: { name: 'review', enabled: false }
			}
		});
		flushSync();
		expect(headings()).toEqual(['permissions']);
		const input = q<HTMLInputElement>('input-roles.reviewer.permissions.publish')!;
		expect([...input.labels!].map((l) => [l.textContent, l.className])).toEqual([
			['publish', 'font-mono']
		]);
		expect(q('host-action-notice')).toBeNull();
		expect(document.body.textContent).not.toContain('Decisions the delegate');
	});
});

describe('StrategicSettings read again (S-0574)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});

	/** Mounts the panel with props a test changes, as a page does when it reads the settings again. */
	function show(block: StrategicBlock, s: Strategic, onsaved?: () => void) {
		const props = $state({ block, strategic: s, onsaved });
		c = mount(StrategicSettings, { target: document.body, props });
		flushSync();
		return props;
	}
	/** The settings as read again after a push: one key's value changed. */
	function readAgain(s: Strategic, key: string, value: StrategicSetting['value']): Strategic {
		return {
			...s,
			settings: s.settings.map((x) => (x.key === key ? { ...x, value, set: true } : x))
		};
	}

	it('keeps what the operator typed when the settings are read again, and shows the rest as read', () => {
		const props = show('planning', strategic(true));
		type(q<HTMLInputElement>('input-planning.schedule')!, '0 6 * * 1');
		type(q<HTMLInputElement>('input-planning.agent-model')!, 'claude-opus-5');
		props.strategic = readAgain(strategic(true), 'planning.cycle', '72h');
		flushSync();
		expect(q<HTMLInputElement>('input-planning.schedule')!.value).toBe('0 6 * * 1');
		expect(q<HTMLInputElement>('input-planning.agent-model')!.value).toBe('claude-opus-5');
		expect(q<HTMLInputElement>('input-planning.cycle')!.value).toBe('72h');
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(false);
	});

	it('shows a new read whole while nothing was typed', () => {
		const props = show('planning', strategic(true));
		props.strategic = readAgain(strategic(true), 'planning.schedule', 'weekly');
		flushSync();
		expect(q<HTMLInputElement>('input-planning.schedule')!.value).toBe('weekly');
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(true);
	});

	it('keeps a refusal while the edit it was about is still there', async () => {
		api.mockResolvedValue(
			answer(422, {
				refused: [{ field: 'orchestration.release.count', reason: 'must be a whole number' }]
			})
		);
		const props = show('orchestration', strategic(true));
		type(q<HTMLInputElement>('input-orchestration.release.count')!, '2.5');
		q<HTMLButtonElement>('strategic-save')!.click();
		await settle();
		props.strategic = readAgain(strategic(true), 'orchestration.policy', 'wsjf');
		flushSync();
		expect(q<HTMLInputElement>('input-orchestration.release.count')!.value).toBe('2.5');
		expect(q('refused-orchestration.release.count')?.textContent).toContain(
			'must be a whole number'
		);
		expect(q<HTMLSelectElement>('input-orchestration.policy')!.value).toBe('wsjf');
	});

	it('shows the read that follows a save, with nothing left to save', async () => {
		api.mockResolvedValue(answer(200, { set: [], unset: [], commit: 'abc1234', warnings: [] }));
		const page: { props?: ReturnType<typeof show> } = {};
		const onsaved = () => {
			page.props!.strategic = readAgain(strategic(true), 'planning.schedule', '0 6 * * 1');
		};
		page.props = show('planning', strategic(true), onsaved);
		type(q<HTMLInputElement>('input-planning.schedule')!, '0 6 * * 1');
		q<HTMLButtonElement>('strategic-save')!.click();
		await settle();
		expect(q<HTMLInputElement>('input-planning.schedule')!.value).toBe('0 6 * * 1');
		expect(q<HTMLButtonElement>('strategic-save')!.disabled).toBe(true);
	});
});
