// S-0985: the Tests page lists the manual tiers GET /api/tests gives, each with its suite, command,
// schedule, next time, and last run's verdict, start, end, first findings with how many more, and
// log linked to the log page; Run now posts /api/tests/run with the tier, shows the tier running
// until it answers, and takes the tiers it answers; Save and Clear write test_schedules.<tier>
// through /api/settings's settings.manifest write and show flai's refusal; while manual-tests is
// off, or a run is refused with 403, it says the action gates the runs and the schedule, links the
// Features page, names what a gateway run spends, and disables Run now; a 501 draws UpgradeNotice
// with Upgrade flai (S-1038).
// S-1036: a refusal for a host action that is off, a run's 403 or a schedule's while settings is
// off, is drawn by Refusal and never names the command: a Turn on, which reads the tiers again once
// it passes; Upgrade flai for an older flai's refusal with only the command; and that settings is
// turned on only in a shell. A run's error is shown whole, its lines kept, as flai gives a failed
// run's standard error (S-1035).
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action, RunState } from '$lib/actions';
import type { ManualTier, TestsView } from '$lib/settings';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
// what an action's button runs, so that a test decides how a Turn on ends
const runAction = vi.fn();
vi.mock('$lib/actions', async (actual) => ({
	...(await actual<typeof import('$lib/actions')>()),
	run: (...args: unknown[]) => runAction(...args)
}));

import TestsPage from './+page.svelte';

const answer = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});
const settle = async () => {
	for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};

const LOG = '.flai-cache/tests/gateway/last.log';
const ENABLE = 'flai serve enable manual-tests';
const OFF_MESSAGE = 'the host action "manual-tests" is not enabled for this project.';
/** The Turn on of a host action flai serves with its refusal, under settings, on as enabled says. */
const turnOn = (action: string, enabled: boolean): Action => ({
	method: 'settings.action',
	params: { action, on: true },
	label: `Turn on ${action}`,
	follow: { kind: 'answer' },
	host_action: 'settings',
	enabled
});
/** flai's 403 for manual-tests off: with its actions, or, from an older flai, without. */
const refusedOff = (actions?: Action[]) =>
	answer(
		{
			error: `${OFF_MESSAGE} On the host, in the project, run: ${ENABLE}`,
			action: 'manual-tests',
			enable: ENABLE,
			...(actions ? { actions } : {})
		},
		403
	);
const labels = (within: ParentNode) =>
	[...within.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent!.trim());

const gateway = (over: Partial<ManualTier> = {}): ManualTier => ({
	name: 'gateway',
	suite: 'gateway',
	command: ['scripts/gateway-smoke.sh'],
	schedule: '0 6 * * 1',
	next: '2026-12-21T06:00:00Z',
	running: false,
	last: {
		passed: false,
		started_at: '2026-12-14T06:00:00Z',
		ended_at: '2026-12-14T06:03:00Z',
		findings: [
			{
				name: 'TestGatewayOpenRouter',
				path: 'flai/tests/integration/gateway_test.go',
				line: 12,
				message: 'out of credit'
			}
		],
		omitted: 2,
		log: LOG
	},
	...over
});
const race = (over: Partial<ManualTier> = {}): ManualTier => ({
	name: 'race',
	suite: 'race',
	command: ['make', 'race'],
	schedule: '',
	running: false,
	...over
});
const view = (over: Partial<TestsView> = {}): TestsView => ({
	tiers: [gateway(), race()],
	problems: [],
	manual_tests_enabled: true,
	...over
});

const q = (id: string, within: ParentNode = document) =>
	within.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const tier = (name: string) => document.querySelector<HTMLElement>(`[data-tier="${name}"]`)!;
const button = (name: string, id: string) =>
	tier(name).querySelector<HTMLButtonElement>(`[data-testid="${id}"]`)!;
const posts = (path: string) =>
	api.mock.calls.filter(
		([p, init]) => p === path && (init as RequestInit | undefined)?.method === 'POST'
	);
const bodyOf = (call: unknown[]) => JSON.parse(String((call[1] as RequestInit).body));

describe('Tests page (S-0985)', () => {
	let c: ReturnType<typeof mount> | undefined;
	// the answers GET /api/tests gives, in turn; the last is kept
	let reads: ReturnType<typeof answer>[] = [];
	let run: () => Promise<ReturnType<typeof answer>> = async () => answer(view());
	let settings: ReturnType<typeof answer> = answer({});

	const show = async () => {
		c = mount(TestsPage, { target: document.body });
		await settle();
	};

	beforeEach(() => {
		reads = [answer(view())];
		run = async () => answer(view());
		settings = answer({});
		api.mockReset();
		runAction.mockReset();
		api.mockImplementation(async (path: string, init?: RequestInit) => {
			if (path === '/api/tests') return reads.length > 1 ? reads.shift()! : reads[0];
			if (path === '/api/tests/run' && init?.method === 'POST') return run();
			if (path === '/api/settings' && init?.method === 'POST') return settings;
			if (path === '/api/host') return answer({ host_enabled: true });
			throw new Error(`unexpected ${path}`);
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		document.body.innerHTML = '';
	});

	it("lists each manual tier with its schedule and its last run's verdict, times, findings, and log", async () => {
		await show();
		expect(document.querySelector('h1')!.textContent).toBe('Tests');
		const g = tier('gateway');
		expect(q('tier-verdict', g)!.textContent).toBe('failed');
		expect(q('tier-command', g)!.textContent).toBe('scripts/gateway-smoke.sh');
		expect(q('tier-schedule', g)!.textContent).toContain('0 6 * * 1');
		expect(q('tier-next', g)!.textContent).toMatch(/^2026-12-2[01] /);
		expect(q('tier-last', g)!.textContent).toMatch(/failed, started 2026-12-1[34] .*, ended /);
		const finding = q('tier-finding', g)!.textContent!;
		expect(finding).toContain('flai/tests/integration/gateway_test.go:12');
		expect(finding).toContain('TestGatewayOpenRouter');
		expect(finding).toContain('out of credit');
		expect(q('tier-omitted', g)!.textContent!.trim()).toBe('2 more');
		expect(q('log-link', q('tier-log', g)!)!.getAttribute('data-path')).toBe(LOG);
		expect(q('tier-spend', g)!.textContent).toContain(
			'about 0.09 USD at OpenRouter a run, capped by FLAI_TEST_GATEWAY_BUDGET'
		);
		// a tier with no schedule and no run kept says so, and costs nothing the page knows of
		const r = tier('race');
		expect(q('tier-verdict', r)!.textContent).toBe('not run');
		expect(q('tier-schedule', r)!.textContent).toContain('runs only when asked for');
		expect(q('tier-last', r)!.textContent).toBe('none kept');
		expect(q('tier-next', r)).toBeNull();
		expect(q('tier-spend', r)).toBeNull();
		expect(button('race', 'tier-schedule-clear').disabled).toBe(true);
		expect(q('tests-off')).toBeNull();
		expect(button('gateway', 'tier-run').disabled).toBe(false);
	});

	it('runs a tier now with its name, shows it running until the run ends, then its last run', async () => {
		let end!: (a: ReturnType<typeof answer>) => void;
		run = () => new Promise((r) => (end = r));
		await show();
		button('gateway', 'tier-run').click();
		await settle();
		expect(posts('/api/tests/run').map(bodyOf)).toEqual([{ tier: 'gateway' }]);
		expect(q('tier-verdict', tier('gateway'))!.textContent).toBe('running');
		expect(button('gateway', 'tier-run').disabled).toBe(true);
		const passed = gateway({
			last: {
				passed: true,
				started_at: '2026-12-17T10:00:00Z',
				ended_at: '2026-12-17T10:02:00Z',
				findings: [],
				log: LOG
			}
		});
		end(answer({ ...view({ tiers: [passed, race()] }), ran: { passed: true, tiers: [] } }));
		await settle();
		expect(q('tier-verdict', tier('gateway'))!.textContent).toBe('passed');
		expect(q('tier-findings', tier('gateway'))).toBeNull();
		expect(button('gateway', 'tier-run').disabled).toBe(false);
	});

	it('disables Run now for a tier flai says runs', async () => {
		reads = [answer(view({ tiers: [gateway({ running: true }), race()] }))];
		await show();
		expect(q('tier-verdict', tier('gateway'))!.textContent).toBe('running');
		expect(button('gateway', 'tier-run').disabled).toBe(true);
		expect(button('race', 'tier-run').disabled).toBe(false);
	});

	it("saves a tier's schedule as test_schedules.<tier> through the settings write, and clears it", async () => {
		settings = answer({ commit: 'abc1234def', warnings: [] });
		await show();
		const input = q('tier-schedule-input', tier('race')) as HTMLInputElement;
		expect(button('race', 'tier-schedule-save').disabled).toBe(true);
		input.value = ' daily ';
		input.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
		reads = [answer(view({ tiers: [gateway(), race({ schedule: 'daily' })] }))];
		button('race', 'tier-schedule-save').click();
		await settle();
		expect(q('tier-schedule-said', tier('race'))!.textContent).toContain('saved in abc1234');
		expect(q('tier-schedule', tier('race'))!.textContent).toContain('daily');
		button('gateway', 'tier-schedule-clear').click();
		await settle();
		expect(posts('/api/settings').map(bodyOf)).toEqual([
			{ kind: 'manifest', set: { 'test_schedules.race': 'daily' } },
			{ kind: 'manifest', unset: ['test_schedules.gateway'] }
		]);
	});

	it("shows flai's refusal of a schedule under the field", async () => {
		settings = answer(
			{
				error: 'flai refused the change',
				refused: [{ field: 'test_schedules.gateway', reason: '"0 6 * *" is not a cron expression' }]
			},
			422
		);
		await show();
		const input = q('tier-schedule-input', tier('gateway')) as HTMLInputElement;
		input.value = '0 6 * *';
		input.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
		button('gateway', 'tier-schedule-save').click();
		await settle();
		const said = q('tier-schedule-said', tier('gateway'))!;
		expect(said.getAttribute('role')).toBe('alert');
		expect(said.textContent).toContain('"0 6 * *" is not a cron expression');
	});

	it('says manual-tests is off, links the Features page, names the spend, and disables Run now', async () => {
		reads = [answer(view({ manual_tests_enabled: false }))];
		await show();
		const off = q('tests-off')!;
		expect(off.textContent).toContain('manual-tests');
		expect(q('tests-features', off)!.getAttribute('href')).toBe('/settings/features');
		expect(q('tests-off-spend', off)!.textContent).toContain(
			'gateway tier spends about 0.09 USD at OpenRouter a run, capped by FLAI_TEST_GATEWAY_BUDGET'
		);
		expect(button('gateway', 'tier-run').disabled).toBe(true);
		expect(button('race', 'tier-run').disabled).toBe(true);
	});

	it('says manual-tests is off when a run is refused with 403, with its Turn on and no command', async () => {
		run = async () => refusedOff([turnOn('manual-tests', true)]);
		await show();
		button('gateway', 'tier-run').click();
		await settle();
		const refusal = q('tests-refusal', q('tests-off')!)!;
		expect(q('refusal-message', refusal)!.textContent).toBe(OFF_MESSAGE);
		expect(labels(refusal)).toEqual(['Turn on manual-tests']);
		expect(q('tier-run-error', tier('gateway'))).toBeNull();
		expect(button('gateway', 'tier-run').disabled).toBe(true);
		expect(document.body.textContent).not.toContain('flai serve enable');
	});

	it("reads the tiers again once the refusal's Turn on passes, and Run now comes back", async () => {
		runAction.mockImplementation((_a: Action, f: (s: RunState) => void) => {
			f({ state: 'passed', detail: 'turned on' });
			return () => {};
		});
		run = async () => refusedOff([turnOn('manual-tests', true)]);
		await show();
		button('gateway', 'tier-run').click();
		await settle();
		const before = api.mock.calls.filter(([p]) => p === '/api/tests').length;
		q('action-button', q('tests-refusal')!)!.click();
		await settle();
		expect(api.mock.calls.filter(([p]) => p === '/api/tests').length).toBe(before + 1);
		expect(q('tests-off')).toBeNull();
		expect(button('gateway', 'tier-run').disabled).toBe(false);
	});

	it("offers Upgrade flai, and no command, for an older flai's refusal of a run", async () => {
		run = async () => refusedOff();
		await show();
		button('gateway', 'tier-run').click();
		await settle();
		const refusal = q('tests-refusal')!;
		expect(q('upgrade-need', refusal)!.textContent).toBe(
			'This flai cannot turn the manual-tests host action on from the dashboard yet.'
		);
		expect(labels(refusal)).toEqual(['Upgrade flai']);
		expect(document.body.textContent).not.toContain('flai serve enable');
	});

	it('draws no Turn on for a refused run while settings is off, but that it is turned on in a shell', async () => {
		run = async () => refusedOff([turnOn('manual-tests', false)]);
		await show();
		button('gateway', 'tier-run').click();
		await settle();
		const refusal = q('tests-refusal')!;
		expect(labels(refusal)).toEqual([]);
		expect(q('action-shell-only', refusal)!.textContent).toContain(
			'settings is turned on only in a shell'
		);
		expect(document.body.textContent).not.toContain('flai serve enable');
	});

	it("says a schedule's save needs settings, turned on only in a shell, with no command", async () => {
		settings = answer(
			{
				error:
					'the host action "settings" is not enabled for this project. On the host, in the project, run: flai serve enable settings',
				action: 'settings',
				enable: 'flai serve enable settings',
				reason: 'It is your consent, given on the host',
				guide: 'docs/operators/index.md#what-you-still-do-in-a-shell'
			},
			403
		);
		await show();
		button('gateway', 'tier-schedule-clear').click();
		await settle();
		const said = q('tier-schedule-said', tier('gateway'))!;
		expect(q('refusal-shell-only', said)!.textContent).toContain(
			'host action is turned on only in a shell on the host.'
		);
		expect(q('refusal-why', said)).not.toBeNull();
		expect(labels(said)).toEqual([]);
		expect(document.body.textContent).not.toContain('flai serve enable');
	});

	it("shows a run's error whole, its standard error's lines kept (S-1035)", async () => {
		const why = [
			'flai test answered without its result on standard output; its standard error:',
			'panic: runtime error: index out of range',
			'goroutine 1 [running]:'
		].join('\n');
		run = async () => answer({ error: why }, 500);
		await show();
		button('gateway', 'tier-run').click();
		await settle();
		const error = q('tier-run-error', tier('gateway'))!;
		expect(error.tagName).toBe('PRE');
		expect(error.className).toContain('whitespace-pre-wrap');
		expect(error.textContent).toBe(why);
		expect(error.textContent).not.toContain('flai test --json');
		expect(button('gateway', 'tier-run').disabled).toBe(false);
	});

	it("shows the read's problems, and offers Upgrade flai to a flai without tests.manual", async () => {
		reads = [answer(view({ problems: ['test_schedules.nightly: nightly is not a manual tier'] }))];
		await show();
		expect(q('tests-problems')!.textContent).toContain('nightly is not a manual tier');
		if (c) unmount(c);
		document.body.innerHTML = '';
		reads = [
			answer(
				{
					error: 'This flai cannot list or run the manual tiers yet.',
					needs_flai: {
						what: 'list or run the manual tiers',
						method: 'tests.manual',
						release: '1.100.0'
					}
				},
				501
			)
		];
		await show();
		const notice = q('tests-too-old')!.querySelector('[data-upgrade-notice]')!;
		expect(notice.querySelector('[data-testid="upgrade-need"]')!.textContent).toBe(
			'This flai cannot list or run the manual tiers yet; flai 1.100.0 or newer can.'
		);
		expect(notice.querySelector('[data-testid="action-button"]')!.textContent).toBe('Upgrade flai');
		expect(document.body.textContent).not.toContain('upgrade flai on the host');
		expect(q('tier')).toBeNull();
	});
});
