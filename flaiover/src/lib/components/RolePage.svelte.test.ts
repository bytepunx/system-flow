// S-0420: the role page, from a fixture agent.status's roles with a role the project defines,
// reviewer, which reviews a story: its host action on, with what its triggers say, or off with its
// Turn on (ADR-0402 § 4); the run under way with its item and its stream read by the role's name;
// its activity document; its runs with their item, cost, and outcome; Run with an item through
// /api/roles/reviewer, saying what flai answered; Stop and Start for the orchestrator alone; and the
// page's own controls and settings in their places. Then /workflow/<name>, which shows a role flai
// reports and says so for one it does not, and loads again when a run of the role starts or ends.
// ADR-0249: the page draws the role's own cost and use per day from flai stats, in its strategic
// colour, on its Overview.
// S-0947: it is the shared agent page: the header names the role, says how it stands, and holds its
// controls; its runs, its settings, and its log a page at a time are tabs, kept in the address's
// ?tab=. /workflow/<name>, the curator's page among them, reads the log a page at a time, first at
// the size kept for the session, and starts again at the first page for another role.
// S-0963: given the project's agents as the Agents page shows them, the role is on only while its
// tile is: Off while its block is turned off there or its host action is off, saying which, its
// controls disabled, each line linking its tile on the Agents page.
// ADR-0433 § 4: the delegate's Settings tab says its host action is off over its classes of
// decision, until the Turn on there passes.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import { agentTiles } from '$lib/agents';
import type { RoleState, RoleView } from '$lib/roles';
import type { AgentUse, SettingsView } from '$lib/settings';
import {
	ACTIVITY_PAGE_SIZE_KEY,
	type ActivityDocument,
	type ActivityPage,
	type RoleRun
} from '$lib/strategic';
import type { Change } from '$lib/changes';
import { CATEGORICAL } from '$lib/viz/palette';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\w+)\]/, (_, k: string) => params[k] ?? '')
}));
// the address, reactive as SvelteKit's page is, so that the role it names can change under the page
let params = $state<Record<string, string>>({ role: 'reviewer' });
let here = $state(new URL('http://localhost/workflow/reviewer'));
vi.mock('$app/state', () => ({
	page: {
		get params() {
			return params;
		},
		get url() {
			return here;
		}
	}
}));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
/** Shows the tab the address names, or the Overview for none. */
const address = (query = '') => (here = new URL(`http://localhost/workflow/reviewer${query}`));
// what the page follows, to deliver change and agent events to as flai serve would
const events = vi.hoisted(() => ({
	followed: [] as { kinds: string[]; f: (changes: Change[]) => void }[],
	agents: [] as ((id: string) => void)[]
}));
vi.mock('$lib/events', () => ({
	follow: (kinds: string[], f: (changes: Change[]) => void) => {
		events.followed.push({ kinds, f });
		return () => {};
	},
	listen: (l: { agent?: (id: string) => void }) => {
		if (l.agent) events.agents.push(l.agent);
		return () => {};
	},
	debounced: (f: () => void) => Object.assign(() => f(), { stop: () => {} })
}));

// the role's charts draw on ECharts, whose option is what the test reads
const setOption = vi.fn();
vi.mock('echarts/core', () => ({
	use: vi.fn(),
	init: vi.fn(() => ({ setOption, resize: vi.fn(), dispose: vi.fn() }))
}));
vi.mock('echarts/charts', () => ({ ScatterChart: {}, LineChart: {}, BarChart: {} }));
vi.mock('echarts/components', () => ({
	GridComponent: {},
	TooltipComponent: {},
	LegendComponent: {},
	MarkLineComponent: {}
}));
vi.mock('echarts/renderers', () => ({ CanvasRenderer: {} }));
globalThis.ResizeObserver ??= class {
	observe() {}
	disconnect() {}
	unobserve() {}
} as unknown as typeof ResizeObserver;

import RolePage from './RolePage.svelte';
import RoleRoute from '../../routes/workflow/[role]/+page.svelte';

const settle = async () => {
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const answer = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});
const one = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const all = (id: string) => [...document.querySelectorAll<HTMLElement>(`[data-testid="${id}"]`)];
const text = (el: Element | null) => el!.textContent!.replace(/\s+/g, ' ').trim();
const button = (id: string) => one(id) as HTMLButtonElement | null;
function type(el: HTMLInputElement, value: string) {
	el.value = value;
	el.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
}

const reviewing: RoleRun = {
	story: '',
	item: 'S-0001',
	role: 'review',
	role_name: 'reviewer',
	agent: 'reviewer',
	harness: 'claude-code',
	model: 'opus',
	command: 'claude',
	pid: 42,
	started: '2026-10-28T10:00:00Z'
};
const reviewed: RoleRun = {
	...reviewing,
	item: 'S-0002',
	pid: 41,
	started: '2026-10-27T10:00:00Z',
	ended: '2026-10-27T10:20:00Z',
	outcome: 'worked'
};

/** The reviewer as a fixture agent.status's roles carry it, reviewing S-0001 after S-0002. */
const reviewer = (over: Partial<RoleState> = {}): RoleState => ({
	name: 'reviewer',
	role: 'review',
	path: 'design/workflows/roles/reviewer.md',
	item: ['story'],
	trigger: ['asked', 'schedule'],
	action: { name: 'review', enabled: true },
	run: reviewing,
	running: [reviewing],
	runs: [reviewed],
	held: false,
	...over
});
const orchestrator = (held: boolean): RoleState => ({
	name: 'orchestrator',
	role: 'orchestrate',
	path: 'design/workflows/roles/orchestrator.md',
	item: [],
	trigger: ['event'],
	action: { name: 'orchestrate', enabled: true },
	run: null,
	running: [],
	runs: [],
	held
});
const activity = (over: Partial<ActivityDocument> = {}): ActivityDocument => ({
	kind: 'reviewer',
	accrued_cost: 0.9,
	accrued_seconds: 1200,
	tasks_completed: 1,
	last_run: '2026-10-27T10:20:00Z',
	path: 'wip/agents/reviewer.md',
	entries: [
		{
			at: '2026-10-27T10:20:00Z',
			summary: 'reviewed S-0002: two findings',
			items: ['S-0002'],
			seconds: 1200,
			cost: 0.9,
			estimated: false
		}
	],
	...over
});
const PAGE: ActivityPage = { page: 1, size: 20, total: 1 };
const stream = {
	story: '',
	agent: 'reviewer',
	running: true,
	from: 0,
	next: 0,
	size: 0,
	entries: []
};

describe('the role page (S-0420)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let changed = 0;
	let paged: { page: number; size: number }[] = [];
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		changed = 0;
		paged = [];
		address();
		document.body.innerHTML = '';
	});
	const show = async (role: RoleState, props: Record<string, unknown> = {}, query = '') => {
		if (c) unmount(c);
		document.body.innerHTML = '';
		address(query);
		c = mount(RolePage, {
			target: document.body,
			props: {
				role,
				activity: activity(),
				page: PAGE,
				onpage: (a: { page: number; size: number }) => paged.push(a),
				onchanged: () => changed++,
				...props
			}
		});
		await settle();
	};
	/** Answers the stream's reads, and a POST to /api/roles/<name> with posted. */
	const backend = (posted: () => ReturnType<typeof answer>) =>
		api.mockImplementation(async (url: string, init?: RequestInit) =>
			init?.method === 'POST' ? posted() : answer(stream)
		);

	it("shows the reviewer's action on, its run under way with its item and stream, its log, and its runs", async () => {
		backend(() => answer({}));
		await show(reviewer());
		// the header: its name from its own, how it stands, and its Run
		const header = one('reviewer-header')!;
		expect(text(header.querySelector('h1'))).toBe('Reviewer');
		expect(text(one('reviewer-state'))).toBe('Running');
		expect(header.contains(one('reviewer-run-now'))).toBe(true);
		// the Overview
		expect(text(one('reviewer-action'))).toContain('The review host action');
		expect(text(one('reviewer-action-on'))).toBe(
			'On: flai serve starts the reviewer when you Run it and when its schedule comes round.'
		);
		expect(one('reviewer-current-item')!.querySelector('a')!.getAttribute('href')).toBe(
			'/items/S-0001'
		);
		expect(text(one('reviewer-current'))).toContain('reviewer (claude-code, opus)');
		expect(api).toHaveBeenCalledWith('/api/agent-stream/reviewer?role=reviewer');
		expect(one('reviewer-usage')).not.toBeNull();
		expect(one('reviewer-stop')).toBeNull();
		expect(one('reviewer-start')).toBeNull();
		expect(one('reviewer-activity')).toBeNull();
		expect(one('reviewer-runs')).toBeNull();
		// the Activity tab
		await show(reviewer(), {}, '?tab=activity');
		expect(text(one('reviewer-activity'))).toContain('wip/agents/reviewer.md');
		expect(text(one('reviewer-entry-summary'))).toBe('reviewed S-0002: two findings');
		// the Runs tab
		await show(reviewer(), {}, '?tab=runs');
		expect(all('reviewer-run-item').map(text)).toEqual(['S-0001', 'S-0002']);
		expect(all('reviewer-run-outcome').map(text)).toEqual(['running', 'worked']);
		expect(all('reviewer-run-cost').map(text)).toEqual(['—', '$0.900']);
	});

	it('gives the agent page the title, the intro, a failed reload, and the page of its log', async () => {
		const intro = createRawSnippet(() => ({
			render: () => '<span>Read from wip/agents/reviewer.md</span>'
		}));
		await show(
			reviewer({ run: null, running: [] }),
			{
				title: 'Code review',
				intro,
				error: 'flai is away',
				page: { page: 2, size: 20, total: 41 }
			},
			'?tab=activity'
		);
		expect(text(one('reviewer-header')!.querySelector('h1'))).toBe('Code review');
		expect(text(one('reviewer-intro'))).toBe('Read from wip/agents/reviewer.md');
		expect(text(document.querySelector('[role="alert"]'))).toBe('flai is away');
		expect(text(one('reviewer-state'))).toBe('Idle');
		one('reviewer-activity-next')!.click();
		expect(paged).toEqual([{ page: 3, size: 20 }]);
	});

	it('names a role the project defines from its name, its hyphens as spaces', async () => {
		await show(reviewer({ name: 'code-reviewer' }));
		expect(text(one('code-reviewer-header')!.querySelector('h1'))).toBe('Code reviewer');
	});

	it('runs the reviewer on the item typed, saying what flai answered, once one is typed', async () => {
		backend(() =>
			answer({ role: 'review', item: 'S-0003', agent: 'reviewer', command: 'claude', pid: 43 })
		);
		await show(reviewer());
		expect(one('reviewer-item')!.getAttribute('placeholder')).toBe('S-0001');
		expect(button('reviewer-run-now')!.disabled).toBe(true);
		type(one('reviewer-item') as HTMLInputElement, ' S-0003 ');
		expect(button('reviewer-run-now')!.disabled).toBe(false);
		button('reviewer-run-now')!.click();
		await settle();
		const post = api.mock.calls.find(([, init]) => init?.method === 'POST')!;
		expect(post[0]).toBe('/api/roles/reviewer');
		expect(JSON.parse(post[1].body)).toEqual({ action: 'run', item: 'S-0003' });
		expect(text(one('reviewer-said'))).toBe(
			'started claude to run the reviewer on S-0003 as reviewer (pid 43)'
		);
		// S-1050: the story it runs on is a link to its page
		const ids = [...one('reviewer-said')!.querySelectorAll('[data-testid="id-link"]')];
		expect(ids.map((a) => [a.textContent, a.getAttribute('href')])).toEqual([
			['S-0003', '/items/S-0003']
		]);
		expect(changed).toBe(1);
	});

	it("says flai's refusal of a Run", async () => {
		backend(() => answer({ error: 'S-0003 is done: the reviewer runs on a story not done' }, 400));
		await show(reviewer());
		type(one('reviewer-item') as HTMLInputElement, 'S-0003');
		button('reviewer-run-now')!.click();
		await settle();
		expect(text(one('reviewer-said'))).toBe(
			'refused: S-0003 is done: the reviewer runs on a story not done'
		);
	});

	it('draws a button under a refusal, and reads the role again once it passes, not for one that failed (I-0562)', async () => {
		await show(reviewer());
		const deny = {
			method: 'settings.harness',
			params: { name: 'opencode', deny_protected: true },
			label: 'Deny the protected paths on opencode',
			follow: { kind: 'answer' }
		};
		api.mockResolvedValue(answer({ error: 'opencode cannot ask', actions: [deny] }, 409));
		type(one('reviewer-item') as HTMLInputElement, 'S-0003');
		button('reviewer-run-now')!.click();
		await settle();
		const run = () => one('action-button') as HTMLButtonElement;
		expect(text(run())).toBe(deny.label);
		const before = changed;
		for (const [status, more] of [
			[409, 0],
			[200, 1]
		]) {
			api.mockResolvedValue(answer(status === 200 ? { data: {} } : { error: 'no' }, status));
			run().click();
			await settle();
			expect(api.mock.calls.filter(([url]) => url === '/api/actions')).toHaveLength(more + 1);
			expect(changed).toBe(before + more);
		}

		// asked again, the old refusal goes at once, and the same one back is a button not yet run
		expect(one('action-passed')).not.toBeNull();
		let answered: (a: unknown) => void = () => {};
		api.mockReturnValue(new Promise((done) => (answered = done)));
		button('reviewer-run-now')!.click();
		await settle();
		expect(one('refusal')).toBeNull();
		answered(answer({ error: 'opencode cannot ask', actions: [deny] }, 409));
		await settle();
		expect(text(run())).toBe(deny.label);
		expect(one('action-passed')).toBeNull();
	});

	it("draws why a step stays in a shell under flai's refusal, until the next answer (I-0562)", async () => {
		backend(() =>
			answer(
				{
					error:
						'could not be started: the provider of harness command reads its key from UNSET_KEY, which is unset',
					reason: 'flai keeps the name of the variable and never the key',
					guide: 'docs/operators/index.md#what-you-still-do-in-a-shell'
				},
				500
			)
		);
		await show(reviewer());
		type(one('reviewer-item') as HTMLInputElement, 'S-0003');
		button('reviewer-run-now')!.click();
		await settle();
		expect(text(one('reviewer-said'))).toBe(
			'refused: could not be started: the provider of harness command reads its key from UNSET_KEY, which is unset.'
		);
		const drawn = document.querySelector('[data-testid="refusal"]')!;
		expect(drawn.querySelector('[data-testid="refusal-reason"]')!.textContent).toBe(
			'flai keeps the name of the variable and never the key.'
		);
		expect(drawn.querySelector('[data-testid="refusal-why"]')!.getAttribute('href')).toContain(
			'#what-you-still-do-in-a-shell'
		);
		expect(drawn.querySelector('[data-testid="refusal-message"]')).toBeNull();

		backend(() => answer({ item: 'S-0003', agent: 'reviewer', command: 'claude', pid: 43 }));
		button('reviewer-run-now')!.click();
		await settle();
		expect(text(one('reviewer-said'))).toContain('started claude to run the reviewer');
		expect(document.querySelector('[data-testid="refusal"]')).toBeNull();
	});

	it('is off with its Turn on, and Run disabled saying why', async () => {
		api.mockImplementation(async (url: string) =>
			url === '/api/settings' ? answer({ here: true }) : answer({ ok: true })
		);
		await show(reviewer({ action: { name: 'review', enabled: false }, run: null, running: [] }));
		expect(text(one('reviewer-action-off'))).toBe(
			'Off: flai serve starts no reviewer for this project.'
		);
		expect(button('reviewer-run-now')!.disabled).toBe(true);
		expect((one('reviewer-item') as HTMLInputElement).disabled).toBe(true);
		expect(text(one('reviewer-controls-off'))).toContain(
			'The review host action is off for this project'
		);
		expect(document.body.textContent).not.toContain('flai serve enable');
		// the Overview's notice and the one under Run, each with its Turn on
		const notices = all('host-action-notice');
		expect(notices).toHaveLength(2);
		for (const n of notices) {
			expect(n.querySelector('code')!.textContent).toBe('review');
			expect(text(n.querySelector('[data-testid="action-button"]')!)).toBe('Turn on review');
		}
		// the one under Run has the page load again once it passes
		const underRun = notices.find((n) => !one('reviewer-action')!.contains(n))!;
		underRun.querySelector<HTMLButtonElement>('[data-testid="action-button"]')!.click();
		await settle();
		expect(changed).toBe(1);
		// and so does the Overview's
		one('reviewer-action')!
			.querySelector<HTMLButtonElement>(
				'[data-testid="host-action-notice"] [data-testid="action-button"]'
			)!
			.click();
		await settle();
		expect(changed).toBe(2);
	});

	describe('its state as its tile on the Agents page says (S-0963)', () => {
		/** The tiles of settings.get's agents with the reviewer's block on or off, its action on or off. */
		const tiles = (enabled: boolean, actionOn: boolean) => {
			const reviewing: AgentUse = {
				key: 'roles.reviewer.agent',
				harness: '',
				resolved: '',
				model: '',
				enabled,
				action: 'review',
				...(actionOn ? { action_on: true } : {})
			};
			const host = { agent: { name: '', command: [], harnesses: {}, agents: [reviewing] } };
			return agentTiles(host as unknown as SettingsView['host']);
		};
		const idle = () => reviewer({ run: null, running: [] });

		it('is on while its block and its host action are', async () => {
			await show(idle(), { tiles: tiles(true, true) });
			expect(text(one('reviewer-state'))).toBe('Idle');
			expect(one('reviewer-controls-off')).toBeNull();
			expect(one('reviewer-turn-on')).toBeNull();
		});

		it('is Off, as its tile is, while its block is off though its host action is on', async () => {
			const t = tiles(false, true);
			expect(t.find((x) => x.name === 'reviewer')!.enabled).toBe(false);
			await show(idle(), { tiles: t });
			expect(text(one('reviewer-state'))).toBe('Off');
			expect(one('reviewer-action-off')).toBeNull();
			expect(text(one('reviewer-block-off'))).toBe(
				'Off: the Reviewer is turned off on the Agents page, so flai serve starts no reviewer for this project, though the review host action is on.'
			);
			const link = one('reviewer-turn-on')!.querySelector('a')!;
			expect(link.getAttribute('href')).toBe('/settings/agents#reviewer');
			expect(button('reviewer-run-now')!.disabled).toBe(true);
			const why = one('reviewer-controls-off')!;
			expect(text(why)).toBe(
				'The Reviewer is turned off on the Agents page, so flai serve cannot run the reviewer here. Turn the Reviewer on at its tile on the Agents page.'
			);
			expect(why.querySelector('a')!.getAttribute('href')).toBe('/settings/agents#reviewer');
		});

		it('is Off, as its tile is, while its host action is off', async () => {
			const t = tiles(true, false);
			expect(t.find((x) => x.name === 'reviewer')!.enabled).toBe(false);
			// the tile's word wins over the role's, read apart
			await show(idle(), { tiles: t });
			expect(text(one('reviewer-state'))).toBe('Off');
			expect(text(one('reviewer-action-off'))).toBe(
				'Off: flai serve starts no reviewer for this project.'
			);
			expect(all('host-action-notice')).toHaveLength(2);
			expect(one('reviewer-block-off')).toBeNull();
			expect(text(one('reviewer-turn-on'))).toBe(
				'Turn the Reviewer on at its tile on the Agents page, which turns the review host action on too.'
			);
			expect(button('reviewer-run-now')!.disabled).toBe(true);
			expect(text(one('reviewer-controls-off'))).toContain(
				'which turns the review host action on too'
			);
		});

		it('says what its host action says without tiles', async () => {
			await show(idle(), { tiles: null });
			expect(text(one('reviewer-state'))).toBe('Idle');
		});
	});

	it('runs a role on no item once at a time, and offers no Run to a role the operator cannot ask for', async () => {
		const auditing = { ...reviewing, item: undefined, role_name: 'auditor', agent: 'auditor' };
		await show(
			reviewer({
				name: 'auditor',
				role: 'audit',
				item: [],
				action: { name: 'audit', enabled: true },
				run: auditing,
				running: [auditing],
				runs: []
			})
		);
		expect(one('auditor-item')).toBeNull();
		expect(one('auditor-current-item')).toBeNull();
		expect(button('auditor-run-now')!.disabled).toBe(true);
		expect(one('auditor-run-busy')).not.toBeNull();
		await show(reviewer({ trigger: ['event'] }));
		expect(one('reviewer-run-now')).toBeNull();
		expect(one('reviewer-item')).toBeNull();
	});

	it('offers the orchestrator Stop while it is not held, and Start while it is', async () => {
		backend(() => answer({ held: true, pid: 42 }));
		await show(orchestrator(false), { activity: activity({ kind: 'orchestrator', entries: [] }) });
		expect(text(one('orchestrator-action-on'))).toContain('for as long as the action stays on');
		expect(one('orchestrator-run-now')).toBeNull();
		expect(one('orchestrator-start')).toBeNull();
		button('orchestrator-stop')!.click();
		await settle();
		const post = api.mock.calls.find(([, init]) => init?.method === 'POST')!;
		expect(post[0]).toBe('/api/roles/orchestrator');
		expect(JSON.parse(post[1].body)).toEqual({ action: 'stop' });
		expect(text(one('orchestrator-said'))).toBe(
			'stopped the orchestrator orchestrator (pid 42) and held it stopped'
		);
		// a notice that names no ID is drawn as it is, with no link
		expect(one('orchestrator-said')!.querySelector('[data-testid="id-link"]')).toBeNull();
		expect(text(one('orchestrator-state'))).toBe('Idle');
		await show(orchestrator(true), { activity: activity({ kind: 'orchestrator', entries: [] }) });
		expect(text(one('orchestrator-state'))).toBe('Held');
		expect(text(one('orchestrator-action-held'))).toContain('until you Start it');
		expect(one('orchestrator-stop')).toBeNull();
		expect(button('orchestrator-start')!.disabled).toBe(false);
	});

	it("puts a page's own controls in place of Run in the header, and its settings in their tab", async () => {
		const actions = createRawSnippet(() => ({
			render: () => '<p data-testid="own-controls">focus</p>'
		}));
		const settings = createRawSnippet(() => ({
			render: () => '<p data-testid="the-settings">roles.reviewer.agent</p>'
		}));
		await show(reviewer(), { actions, settings });
		expect(one('reviewer-header')!.contains(one('own-controls'))).toBe(true);
		expect(one('reviewer-run-now')).toBeNull();
		expect(one('reviewer-settings')).toBeNull();
		await show(reviewer(), { actions, settings }, '?tab=settings');
		expect(one('reviewer-settings')!.contains(one('the-settings'))).toBe(true);
		expect(one('reviewer-current')).toBeNull();
	});

	it("shows a page's further tabs, and none of its controls with actions null", async () => {
		const panel = createRawSnippet(() => ({
			render: () => '<p data-testid="the-plans">plans</p>'
		}));
		const tabs = [{ id: 'plans', label: 'Plans', panel }];
		await show(reviewer(), { actions: null, tabs }, '?tab=plans');
		expect(one('reviewer-tabs-panel')!.contains(one('the-plans'))).toBe(true);
		expect(one('reviewer-run-now')).toBeNull();
	});
});

describe("the role's cost and use per day (ADR-0249)", () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		setOption.mockClear();
		document.body.innerHTML = '';
	});
	// three days of the window: the planner on the first two, the reviewer, a fixture role the
	// project defines, on the last two, estimated in part on the last
	const report = {
		window_start: '2026-10-25T00:00:00Z',
		generated_at: '2026-10-27T12:00:00Z',
		type: 'story',
		items: [],
		strategic_days: [
			{
				date: '2026-10-25',
				agents: { planner: { cost: 1, seconds: 600 } },
				cost: 1,
				seconds: 600,
				completed: 0
			},
			{
				date: '2026-10-26',
				agents: {
					planner: { cost: 0.5, seconds: 300 },
					reviewer: { cost: 0.4, seconds: 1800 }
				},
				cost: 0.9,
				seconds: 2100,
				completed: 1
			},
			{
				date: '2026-10-27',
				agents: { reviewer: { cost: 0.5, seconds: 1800, estimated: true } },
				cost: 0.5,
				seconds: 1800,
				completed: 0
			}
		]
	};
	const stats = (body: unknown, status = 200) =>
		api.mockImplementation(async (url: string) =>
			url.startsWith('/api/stats') ? answer(body, status) : answer(stream)
		);
	const show = async (role: RoleState = reviewer()) => {
		c = mount(RolePage, {
			target: document.body,
			props: { role, activity: activity(), page: PAGE, onpage: () => {} }
		});
		await settle();
	};
	type Drawn = {
		series: { name: string; itemStyle: { color: string }; data: { value: [number, number] }[] }[];
		yAxis: { name: string };
	};
	const drawn = () => setOption.mock.calls.map(([o]) => o as Drawn);

	it("draws the reviewer's own cost and hours per day from flai stats, on its Overview", async () => {
		stats(report);
		await show();
		expect(api).toHaveBeenCalledWith('/api/stats?since=30d&type=story&bucket=day');
		expect(text(one('reviewer-usage-summary'))).toBe(
			'Over the last 30d the reviewer spent $0.900 and worked 1h, on 2 days.'
		);
		// what it spent each day, its own series alone, though the planner spent beside it
		await vi.waitFor(() => expect(setOption).toHaveBeenCalled());
		const cost = drawn().at(-1)!;
		expect(cost.yAxis.name).toBe('US dollars');
		expect(cost.series.map((s) => s.name)).toEqual(['reviewer']);
		expect(cost.series[0].data.map((d) => d.value[1])).toEqual([0, 0.4, 0.5]);
		// in the colour Strategic Cost gives it beside the planner: the first slot after the built-ins'
		expect(cost.series[0].itemStyle.color).toBe(CATEGORICAL.light[2]);
		expect(button('reviewer-usage-cost')!.getAttribute('aria-pressed')).toBe('true');
		// and the hours it worked
		button('reviewer-usage-use')!.click();
		await settle();
		const use = drawn().at(-1)!;
		expect(use.yAxis.name).toBe('hours');
		expect(use.series.map((s) => s.name)).toEqual(['reviewer']);
		expect(use.series[0].data.map((d) => d.value[1])).toEqual([0, 0.5, 0.5]);
		expect(use.series[0].itemStyle.color).toBe(CATEGORICAL.light[2]);
		expect(button('reviewer-usage-use')!.getAttribute('aria-pressed')).toBe('true');
		expect(one('reviewer-tabs-panel')!.contains(one('reviewer-usage'))).toBe(true);
		expect(
			one('reviewer-current')!.compareDocumentPosition(one('reviewer-usage')!) &
				Node.DOCUMENT_POSITION_FOLLOWING
		).toBeTruthy();
		expect(one('reviewer-usage-error')).toBeNull();
	});

	it('says the role has no activity in the window, an older flai, or what flai stats refused', async () => {
		stats(report);
		await show(reviewer({ name: 'auditor' }));
		expect(text(one('auditor-usage-none'))).toBe(
			'No activity of the auditor ended in the last 30d.'
		);
		expect(setOption).not.toHaveBeenCalled();
		unmount(c!);
		document.body.innerHTML = '';
		// S-1038: an older flai is upgraded from here, not in a shell
		stats({ ...report, strategic_days: undefined });
		const answered = api.getMockImplementation()!;
		api.mockImplementation(async (url: string) =>
			url === '/api/host' ? answer({ host_enabled: true }) : answered(url)
		);
		await show();
		const older = one('reviewer-usage-older')!;
		expect(text(older.querySelector('[data-testid="upgrade-need"]'))).toBe(
			"This flai cannot send the reviewer's cost and use per day yet."
		);
		expect(
			[...older.querySelectorAll('[data-testid="action-button"]')].map((b) => text(b))
		).toEqual(['Upgrade flai']);
		expect(text(older)).not.toContain('self-upgrade');
		unmount(c!);
		document.body.innerHTML = '';
		stats({ error: 'flai is away' }, 502);
		await show();
		expect(text(one('reviewer-usage-error'))).toBe('flai stats could not be read: flai is away');
	});
});

describe('/workflow/<name> (S-0420)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		events.followed.length = 0;
		events.agents.length = 0;
		params = { role: 'reviewer' };
		address();
		sessionStorage.clear();
		document.body.innerHTML = '';
	});
	/** The reads of a role, each with the page of its log it asked for. */
	const reading = (name = 'reviewer') =>
		api.mock.calls
			.filter(([u, init]) => String(u).startsWith(`/api/roles/${name}?`) && !init?.method)
			.map(([u]) => String(u));
	const loads = () => reading().length;
	const routes = (view: RoleView | null, status = 200) =>
		api.mockImplementation(async (url: string) =>
			url.startsWith('/api/roles/')
				? answer(
						view ?? {
							error:
								'the project runs no role named auditor; it runs analyzer, orchestrator, planner, reviewer'
						},
						status
					)
				: answer(stream)
		);
	/** Shows the page on the tab the query names, or the Overview for none. */
	const show = async (query = '') => {
		address(query);
		c = mount(RoleRoute, { target: document.body });
		await settle();
	};
	/** Answers /api/roles/<name> with the role of that name, on a log of total entries. */
	const named = (total = 0) =>
		api.mockImplementation(async (u: string) => {
			const m = u.match(/^\/api\/roles\/([\w-]+)/);
			if (!m) return answer(stream);
			const name = m[1];
			const role =
				name === 'reviewer'
					? reviewer()
					: reviewer({
							name,
							role: 'curate',
							item: [],
							trigger: ['event', 'schedule'],
							action: { name: 'curate', enabled: true },
							run: null,
							running: [],
							runs: []
						});
			return answer({
				role,
				activity: activity({ path: `wip/agents/${name}.md` }),
				activity_page: { page: 1, size: 20, total }
			});
		});

	it('shows the role agent.status reports by the name', async () => {
		routes({
			role: reviewer(),
			activity: activity(),
			activity_page: { page: 1, size: 20, total: 0 }
		});
		await show();
		expect(loads()).toBe(1);
		expect(document.querySelectorAll('h1')).toHaveLength(1);
		expect(one('reviewer-header')!.querySelector('h1')!.textContent).toBe('Reviewer');
		expect(text(one('reviewer-intro'))).toBe(
			"Read from wip/agents/reviewer.md and from what flai serve knows of the reviewer's runs; its file is design/workflows/roles/reviewer.md."
		);
		expect(one('reviewer-action-on')).not.toBeNull();
		expect(one('role-not-found')).toBeNull();
	});

	it("shows the curator's page on the agent page", async () => {
		params = { role: 'curator' };
		named();
		await show();
		expect(reading('curator')).toEqual(['/api/roles/curator?page=1&size=20']);
		expect(text(one('curator-header')!.querySelector('h1'))).toBe('Curator');
		expect(text(one('curator-state'))).toBe('Idle');
		expect(text(one('curator-intro'))).toContain('wip/agents/curator.md');
		expect(one('curator-action-on')).not.toBeNull();
		expect(one('curator-tabs-list')).not.toBeNull();
	});

	// S-0963: the curator goes through this route, and follows its tile on the Agents page
	it('shows the curator Off while its tile on the Agents page is, and on once it is', async () => {
		params = { role: 'curator' };
		named();
		const roles = api.getMockImplementation()!;
		let enabled = false;
		api.mockImplementation(async (u: string, init?: RequestInit) => {
			if (u !== '/api/settings') return roles(u, init);
			const curating: AgentUse = {
				key: 'digest.agent',
				harness: '',
				resolved: '',
				model: '',
				enabled,
				action: 'curate',
				action_on: true
			};
			return answer({
				host: { agent: { name: '', command: [], harnesses: {}, agents: [curating] } }
			});
		});
		await show();
		expect(text(one('curator-state'))).toBe('Off');
		expect(text(one('curator-block-off'))).toContain(
			'the Curator is turned off on the Agents page'
		);
		expect(one('curator-turn-on')!.querySelector('a')!.getAttribute('href')).toBe(
			'/settings/agents#curator'
		);
		enabled = true;
		for (const x of events.followed)
			if (x.kinds.includes('project')) x.f([{ path: 'system-flow.yaml', kind: 'project' }]);
		await settle();
		expect(text(one('curator-state'))).toBe('Idle');
	});

	// S-1134: the delegate, a built-in role nobody asks for, whose settings flai lists under roles
	describe("the delegate's page", () => {
		const settingsOf = (on: boolean) => ({
			here: true,
			host: {
				agent: {
					name: '',
					command: [],
					harnesses: {},
					agents: [
						{
							key: 'roles.delegate.agent',
							harness: '',
							resolved: '',
							model: '',
							enabled: true,
							action: 'delegate',
							...(on ? { action_on: true } : {})
						}
					]
				},
				strategic: {
					editable: true,
					enable: 'flai serve enable settings',
					settings: [],
					roles: [
						{
							name: 'delegate',
							title: 'Delegate',
							path: 'design/workflows/roles/delegate.md',
							description: '',
							action: 'delegate',
							settings: [
								{ key: 'roles.delegate.agent', kind: 'agent', meaning: 'Its agent.', set: false },
								{
									key: 'roles.delegate.schedule',
									kind: 'cron',
									default: '0 * * * *',
									meaning: 'Its schedule.',
									set: false
								},
								{
									key: 'roles.delegate.after',
									kind: 'duration',
									default: '30m',
									meaning: 'Its wait.',
									set: false
								},
								{
									key: 'roles.delegate.permissions.design',
									kind: 'boolean',
									values: ['true', 'false'],
									default: 'true',
									meaning: 'A choice in a design document.',
									set: false
								}
							]
						}
					]
				}
			}
		});
		/** Answers as a flai that reports the delegate, its host action on or off. */
		const reporting = (on: boolean) => {
			params = { role: 'delegate' };
			api.mockImplementation(async (url: string, init?: RequestInit) => {
				if (url === '/api/settings')
					return answer(init?.method === 'POST' ? { commit: 'abcdef1234' } : settingsOf(on));
				if (!url.startsWith('/api/roles/')) return answer(stream);
				return answer({
					role: reviewer({
						name: 'delegate',
						role: 'decide',
						path: 'design/workflows/roles/delegate.md',
						item: [],
						trigger: ['event', 'schedule'],
						action: { name: 'delegate', enabled: on },
						run: null,
						running: [],
						runs: []
					}),
					activity: activity({ kind: 'delegate', path: 'wip/agents/delegate.md', entries: [] }),
					activity_page: { page: 1, size: 20, total: 0 }
				});
			});
		};

		it('says what starts it, and offers no Run', async () => {
			reporting(true);
			await show();
			expect(text(one('delegate-header')!.querySelector('h1'))).toBe('Delegate');
			expect(text(one('delegate-state'))).toBe('Idle');
			expect(text(one('delegate-action-on'))).toBe(
				'On: flai serve starts the delegate when a thread awaits you (at once or after its wait) and when its schedule comes round (for the threads it missed). It reads each thread and decides it for you, in the classes of decision left on.'
			);
			for (const control of ['run-now', 'item', 'stop', 'start'])
				expect(one(`delegate-${control}`)).toBeNull();
		});

		it('says its host action is off, with its Turn on and its tile, and still no Run', async () => {
			reporting(false);
			await show();
			expect(text(one('delegate-state'))).toBe('Off');
			expect(text(one('delegate-action-off'))).toBe(
				'Off: flai serve starts no delegate for this project.'
			);
			expect(one('delegate-action-on')).toBeNull();
			const notice = one('host-action-notice')!;
			expect(text(notice.querySelector('[data-testid="action-button"]'))).toBe('Turn on delegate');
			expect(one('delegate-turn-on')!.querySelector('a')!.getAttribute('href')).toBe(
				'/settings/agents#delegate'
			);
			expect(one('delegate-run-now')).toBeNull();
		});

		it('has its three settings on the Settings tab, and saves a harness and a model', async () => {
			reporting(true);
			await show('?tab=settings');
			const panel = one('delegate-settings')!;
			for (const key of ['agent', 'schedule', 'after'])
				expect(panel.contains(one(`row-roles.delegate.${key}`))).toBe(true);
			type(one('input-roles.delegate.agent-harness') as HTMLInputElement, 'Fast Claude');
			type(one('input-roles.delegate.agent-model') as HTMLInputElement, 'claude-sonnet-5');
			button('strategic-save')!.click();
			await settle();
			const post = api.mock.calls.find(([, init]) => init?.method === 'POST')!;
			expect(post[0]).toBe('/api/settings');
			expect(JSON.parse(post[1].body)).toEqual({
				kind: 'manifest',
				set: { 'roles.delegate.agent': { harness: 'Fast Claude', model: 'claude-sonnet-5' } }
			});
			expect(text(one('strategic-said'))).toBe('saved in abcdef1');
		});

		it('says on the Settings tab that its host action is off, until its Turn on has passed', async () => {
			reporting(false);
			const off = api.getMockImplementation()!;
			const asked: unknown[] = [];
			api.mockImplementation(async (url: string, init?: RequestInit) => {
				if (url !== '/api/actions') return off(url, init);
				asked.push(JSON.parse(String(init!.body)));
				reporting(true);
				return answer({});
			});
			await show('?tab=settings');
			const panel = one('delegate-settings')!;
			const notice = one('host-action-notice')!;
			expect(panel.contains(notice)).toBe(true);
			expect(text(notice)).toContain('The delegate decides nothing until it is on.');
			const design = one('input-roles.delegate.permissions.design') as HTMLInputElement;
			expect([design.checked, design.disabled]).toEqual([true, false]);
			notice.querySelector<HTMLButtonElement>('[data-testid="action-button"]')!.click();
			await settle();
			expect(asked).toEqual([
				expect.objectContaining({
					method: 'settings.action',
					params: { action: 'delegate', on: true }
				})
			]);
			expect(one('host-action-notice')).toBeNull();
			expect(text(one('delegate-state'))).toBe('Idle');
			expect(panel.contains(one('input-roles.delegate.permissions.design'))).toBe(true);
		});

		it('is not there with an older flai that reports no delegate', async () => {
			params = { role: 'delegate' };
			const error =
				'the project runs no role named delegate; it runs analyzer, orchestrator, planner';
			api.mockImplementation(async (url: string) =>
				url.startsWith('/api/roles/') ? answer({ error }, 404) : answer(stream)
			);
			await show('?tab=settings');
			expect(text(one('role-not-found'))).toBe(error);
			for (const part of ['header', 'action', 'settings', 'run-now'])
				expect(one(`delegate-${part}`)).toBeNull();
		});
	});

	it('says it is loading before the first answer', async () => {
		api.mockImplementation(() => new Promise(() => {}));
		await show();
		expect(document.querySelector('h1')!.textContent).toBe('Reviewer');
		expect(document.body.textContent).toContain('Loading…');
		expect(one('reviewer-header')).toBeNull();
	});

	describe('its log, a page at a time (S-0947)', () => {
		it('asks the first page at twenty entries, and the next page at the same size', async () => {
			named(45);
			await show('?tab=activity');
			expect(reading()).toEqual(['/api/roles/reviewer?page=1&size=20']);
			button('reviewer-activity-next')!.click();
			await settle();
			expect(reading()).toEqual([
				'/api/roles/reviewer?page=1&size=20',
				'/api/roles/reviewer?page=2&size=20'
			]);
		});

		it('asks the first page at the size kept for the session', async () => {
			sessionStorage.setItem(ACTIVITY_PAGE_SIZE_KEY, '50');
			named(45);
			await show();
			expect(reading()).toEqual(['/api/roles/reviewer?page=1&size=50']);
		});

		it('asks the page asked last again on a reload', async () => {
			named(45);
			await show('?tab=activity');
			button('reviewer-activity-next')!.click();
			await settle();
			for (const agent of events.agents) agent('reviewer');
			await settle();
			expect(reading().at(-1)).toBe('/api/roles/reviewer?page=2&size=20');
		});

		it('asks the first page of another role the address names', async () => {
			named(45);
			await show('?tab=activity');
			button('reviewer-activity-next')!.click();
			await settle();
			params = { role: 'curator' };
			await settle();
			expect(reading('curator')).toEqual(['/api/roles/curator?page=1&size=20']);
			expect(text(one('curator-header')!.querySelector('h1'))).toBe('Curator');
		});
	});

	it('says so for a role flai does not report', async () => {
		params = { role: 'auditor' };
		routes(null, 404);
		await show();
		expect(text(one('role-not-found'))).toBe(
			'the project runs no role named auditor; it runs analyzer, orchestrator, planner, reviewer'
		);
		expect(one('auditor-action')).toBeNull();
	});

	it('says a failed read above what it last showed', async () => {
		routes({
			role: reviewer(),
			activity: activity(),
			activity_page: { page: 1, size: 20, total: 0 }
		});
		await show();
		routes({ error: 'flai is away' } as never, 502);
		for (const agent of events.agents) agent('reviewer');
		await settle();
		expect(document.querySelector('[role="alert"]')!.textContent).toContain('flai is away');
		expect(one('reviewer-action')).not.toBeNull();
	});

	it("loads again when a run of the role starts or ends, or its document changes, and not for another's", async () => {
		routes({
			role: reviewer(),
			activity: activity(),
			activity_page: { page: 1, size: 20, total: 0 }
		});
		await show();
		for (const agent of events.agents) agent('analyzer');
		await settle();
		expect(loads()).toBe(1);
		for (const agent of events.agents) agent('S-0003');
		await settle();
		expect(loads()).toBe(2);
		for (const x of events.followed)
			if (x.kinds.includes('narrative')) x.f([{ path: 'wip/agents/S-0001.md', kind: 'narrative' }]);
		await settle();
		expect(loads()).toBe(2);
		for (const x of events.followed)
			if (x.kinds.includes('narrative'))
				x.f([{ path: 'wip/agents/reviewer.md', kind: 'narrative' }]);
		await settle();
		expect(loads()).toBe(3);
	});
});
