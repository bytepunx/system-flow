// S-0228: the orchestrator's panel shows the orchestrate host action on, off with its Turn on
// (ADR-0402 § 4), or held after a Stop; the run under way with its stream read by role; its last
// decisions with their reasons above its whole log; its runs with their cost and outcome; and Stop
// and Start through /api/orchestrator, each saying what flai answered, both disabled while the
// action is off. S-0533: the settings it is given are reached without scrolling.
// S-0947: on the shared agent page, its header names it, says how it stands, and holds Stop and
// Start; its runs, its settings, and its log a page at a time are tabs, kept in ?tab=; its last
// decisions are the five the endpoint answers, the newest of the whole log, whichever page is shown.
// S-0963: given the project's agents as the Agents page shows them, it is on only while its tile
// is: Off while its block is turned off there, though the host action is on, its controls disabled
// saying so and linking its tile; Off while the tile says the host action is off.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import type { ActivityEntry, OrchestratorRun, OrchestratorView } from '$lib/strategic';
import { agentTiles } from '$lib/agents';
import type { AgentUse, SettingsView } from '$lib/settings';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace('[id]', params.id ?? '').replace('[page]', params.page ?? '')
}));
const at = vi.hoisted(() => ({ url: new URL('http://localhost/workflow/orchestrator') }));
vi.mock('$app/state', () => ({
	page: {
		get url() {
			return at.url;
		}
	}
}));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

import OrchestratorPanel from './OrchestratorPanel.svelte';

/** The tiles of settings.get's agents with the orchestrator's block on or off, its host action on or off. */
const tiles = (enabled: boolean, actionOn: boolean) => {
	const own: AgentUse = {
		key: 'orchestration.agent',
		harness: '',
		resolved: '',
		model: '',
		enabled,
		action: 'orchestrate',
		...(actionOn ? { action_on: true } : {})
	};
	const host = { agent: { name: '', command: [], harnesses: {}, agents: [own] } };
	return agentTiles(host as unknown as SettingsView['host']);
};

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

const running: OrchestratorRun = {
	story: '',
	agent: 'orchestrator',
	harness: 'claude-code',
	model: 'opus',
	command: 'claude',
	pid: 42,
	started: '2026-10-03T10:00:00Z'
};
const stopped: OrchestratorRun = {
	story: '',
	agent: 'orchestrator',
	command: 'claude',
	started: '2026-10-02T09:00:00Z',
	ended: '2026-10-02T09:30:00Z',
	outcome: 'stopped'
};
const failed: OrchestratorRun = {
	story: '',
	agent: 'orchestrator',
	command: 'claude',
	started: '2026-10-01T08:00:00Z',
	ended: '2026-10-01T08:01:00Z',
	outcome: 'failed',
	why: 'the harness exited 1'
};
/** n decisions a minute apart from 10:00 on 2026-10-02, oldest first as flai answers them. */
const decided = (n: number): ActivityEntry[] =>
	Array.from({ length: n }, (_, i) => ({
		at: `2026-10-02T09:${String(10 + i).padStart(2, '0')}:00Z`,
		summary: `decision ${i + 1}: because ${i + 1}`,
		items: i % 2 ? [] : ['S-0252'],
		seconds: 60,
		cost: 1.5,
		estimated: false
	}));
const view = (over: Partial<OrchestratorView> = {}): OrchestratorView => ({
	activity_page: { page: 1, size: 20, total: 0 },
	enabled: true,
	held: false,
	activity: {
		kind: 'orchestrator',
		accrued_cost: 1.2,
		accrued_seconds: 900,
		tasks_completed: 2,
		last_run: '2026-10-02T09:30:00Z',
		path: 'wip/agents/orchestrator.md',
		entries: [
			{
				at: '2026-10-02T09:10:00Z',
				summary: 'promoted S-0252: cost of delay 60.81 USD a week, first under policy cod',
				items: ['S-0252'],
				seconds: 300,
				cost: 0.4,
				estimated: false
			},
			{
				at: '2026-10-02T09:20:00Z',
				summary: 'answered TH-0107: the design names the split',
				items: [],
				seconds: 600,
				cost: 0.8,
				estimated: true
			}
		]
	},
	decisions: [],
	run: null,
	runs: [],
	...over
});

describe('the orchestrator panel (S-0228)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let changed = 0;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		changed = 0;
		at.url = new URL('http://localhost/workflow/orchestrator');
		document.body.innerHTML = '';
	});
	/** Shows the panel on the tab the query names, or the Overview for none. */
	const show = async (v: OrchestratorView, query = '', props: Record<string, unknown> = {}) => {
		at.url = new URL(`http://localhost/workflow/orchestrator${query}`);
		c = mount(OrchestratorPanel, {
			target: document.body,
			props: { view: v, onchanged: () => changed++, onpage: () => {}, ...props }
		});
		await settle();
	};

	describe('its header', () => {
		it('names it, says where it reads from, holds Stop and Start, and a failed reload', async () => {
			await show(view({ runs: [stopped] }), '', { error: 'flai is away' });
			const header = one('orchestrator-header')!;
			expect(text(header.querySelector('h1'))).toBe('Orchestrator');
			expect(text(one('orchestrator-intro'))).toBe(
				"Read from wip/agents/orchestrator.md and from what flai serve knows of the orchestrator's runs."
			);
			expect(header.contains(one('orchestrator-stop'))).toBe(true);
			expect(text(document.querySelector('[role="alert"]'))).toBe('flai is away');
		});

		it('says Off, Held, Running, or Idle', async () => {
			const states: [OrchestratorView, string][] = [
				[view({ enabled: false, runs: [stopped] }), 'Off'],
				[view({ held: true, runs: [{ ...stopped, held: true }] }), 'Held'],
				[view({ run: running, runs: [running, stopped] }), 'Running'],
				[view({ runs: [stopped] }), 'Idle']
			];
			api.mockResolvedValue(answer({ entries: [], running: true, from: 0, next: 0, size: 0 }));
			for (const [v, word] of states) {
				await show(v);
				expect(text(one('orchestrator-state'))).toBe(word);
				unmount(c!);
				c = undefined;
				document.body.innerHTML = '';
			}
		});
	});

	describe('its state', () => {
		it('is on, with Stop while a run goes', async () => {
			api.mockResolvedValue(answer({ entries: [], running: true, from: 0, next: 0, size: 0 }));
			await show(view({ run: running, runs: [running, stopped] }));
			expect(text(one('orchestrator-action-on'))).toContain(
				'flai serve runs the orchestrator for as long as the action stays on'
			);
			expect(one('orchestrator-action-off')).toBeNull();
			expect(one('orchestrator-action-held')).toBeNull();
			expect(button('orchestrator-stop')!.disabled).toBe(false);
			expect(one('orchestrator-start')).toBeNull();
			expect(one('orchestrator-controls-off')).toBeNull();
		});

		it('is off, with its Turn on, and Stop and Start disabled saying why', async () => {
			api.mockImplementation(async (url: string) =>
				url === '/api/settings' ? answer({ here: true }) : answer({ ok: true })
			);
			await show(view({ enabled: false, runs: [stopped] }));
			expect(text(one('orchestrator-action-off'))).toBe(
				'Off: flai serve starts no orchestrator for this project.'
			);
			expect(button('orchestrator-stop')!.disabled).toBe(true);
			expect(button('orchestrator-start')!.disabled).toBe(true);
			const why = one('orchestrator-controls-off')!;
			expect(text(why)).toContain('The orchestrate host action is off for this project');
			expect(one('orchestrator-action-on')).toBeNull();
			expect(document.body.textContent).not.toContain('flai serve enable');
			// the Overview's notice and the one under Stop and Start, each with its Turn on
			const notices = all('host-action-notice');
			expect(notices).toHaveLength(2);
			for (const n of notices) {
				expect(n.querySelector('code')!.textContent).toBe('orchestrate');
				expect(text(n.querySelector('[data-testid="action-button"]'))).toBe('Turn on orchestrate');
			}
			// the one under the controls has the page load again once it passes
			const underControls = notices.find((n) => !one('orchestrator-action')!.contains(n))!;
			underControls.querySelector<HTMLButtonElement>('[data-testid="action-button"]')!.click();
			await settle();
			expect(changed).toBe(1);
		});

		it('is Off, as its tile is, while its block is off on the Agents page, Stop and Start disabled', async () => {
			const t = tiles(false, true);
			expect(t.find((x) => x.name === 'orchestrator')!.enabled).toBe(false);
			await show(view({ runs: [stopped] }), '', { tiles: t });
			expect(text(one('orchestrator-state'))).toBe('Off');
			expect(one('orchestrator-action-off')).toBeNull();
			expect(text(one('orchestrator-block-off'))).toContain(
				'the Orchestrator is turned off on the Agents page'
			);
			expect(button('orchestrator-stop')!.disabled).toBe(true);
			expect(button('orchestrator-start')!.disabled).toBe(true);
			const why = one('orchestrator-controls-off')!;
			expect(text(why)).toBe(
				'The Orchestrator is turned off on the Agents page, so flai serve runs no orchestrator to stop or start. Turn the Orchestrator on at its tile on the Agents page.'
			);
			expect(why.querySelector('a')!.getAttribute('href')).toBe('/settings/agents#orchestrator');
		});

		it('is Off, as its tile is, while its tile says the orchestrate host action is off', async () => {
			await show(view({ runs: [stopped] }), '', { tiles: tiles(true, false) });
			expect(text(one('orchestrator-state'))).toBe('Off');
			expect(text(one('orchestrator-controls-off'))).toContain(
				'which turns the orchestrate host action on too'
			);
			expect(button('orchestrator-stop')!.disabled).toBe(true);
		});

		it('is held after a Stop, with Start and no Stop', async () => {
			await show(view({ held: true, runs: [{ ...stopped, held: true }] }));
			expect(text(one('orchestrator-action-held'))).toBe(
				'Held: you stopped the orchestrator, and flai serve does not start it again until you Start it.'
			);
			expect(one('orchestrator-action-on')).toBeNull();
			expect(button('orchestrator-start')!.disabled).toBe(false);
			expect(one('orchestrator-stop')).toBeNull();
		});

		it('offers no Stop before flai has started an orchestrator', async () => {
			await show(view());
			expect(one('orchestrator-stop')).toBeNull();
			expect(one('orchestrator-start')).toBeNull();
		});
	});

	it('shows the run under way with its stream, read by the role orchestrate', async () => {
		api.mockResolvedValue(
			answer({
				story: '',
				agent: 'orchestrator',
				started: running.started,
				running: true,
				from: 0,
				next: 10,
				size: 10,
				entries: [{ kind: 'text', text: 'Ordering the ready column.' }]
			})
		);
		await show(view({ run: running, runs: [running, stopped] }));
		const box = one('orchestrator-current')!;
		expect(text(box)).toContain('orchestrator (claude-code, opus)');
		// S-0329: started at 10:00 UTC, shown in the local zone, New York's under test
		expect(text(box)).toContain('2026-10-03 06:00 EDT');
		expect(text(box)).not.toContain('UTC');
		expect(api).toHaveBeenCalledWith('/api/agent-stream/orchestrator?role=orchestrate');
		expect(text(box.querySelector('[data-testid="agent-stream"]'))).toContain(
			'Ordering the ready column.'
		);
		expect(one('orchestrator-current-none')).toBeNull();
	});

	it('says no orchestrator is running when none goes', async () => {
		await show(view({ runs: [stopped] }));
		expect(text(one('orchestrator-current-none'))).toBe('No orchestrator is running.');
		// of flai it asks only for the role's cost and use per day (ADR-0249)
		expect(api.mock.calls.filter(([url]) => !String(url).startsWith('/api/stats'))).toEqual([]);
	});

	// S-0947: the endpoint answers the five newest of the whole log as its decisions, so the page of
	// the log shown, here the second, does not change them
	it('shows its last decisions newest first, with their reasons, whichever page of the log is shown', async () => {
		const log = decided(7).reverse();
		const page = view({
			activity: { ...view().activity, entries: log.slice(5) },
			activity_page: { page: 2, size: 5, total: 7 },
			decisions: log.slice(0, 5)
		});
		await show(page);
		expect(all('orchestrator-decision-summary').map(text)).toEqual([
			'decision 7: because 7',
			'decision 6: because 6',
			'decision 5: because 5',
			'decision 4: because 4',
			'decision 3: because 3'
		]);
		expect(text(all('orchestrator-decision')[0])).toBe(
			'2026-10-02 05:16 EDT decision 7: because 7'
		);
		expect(text(one('orchestrator-decisions'))).not.toContain('UTC');
		expect(one('orchestrator-tabs-panel')!.contains(one('orchestrator-decisions'))).toBe(true);
		expect(one('orchestrator-activity')).toBeNull();
		// the log, on its own tab, is the page shown, every entry with its items, duration, and cost
		unmount(c!);
		document.body.innerHTML = '';
		await show(page, '?tab=activity');
		expect(all('orchestrator-entry-summary').map(text)).toEqual([
			'decision 2: because 2',
			'decision 1: because 1'
		]);
		expect(text(all('orchestrator-entry-details')[0])).toBe('items none; took 1m; cost $1.50');
		expect(one('orchestrator-decisions')).toBeNull();
	});

	// S-1050: a decision's words link the IDs they name; words that name none are drawn as they are.
	it('links the IDs its last decisions name', async () => {
		await show(view({ decisions: view().activity.entries.slice().reverse() }));
		const [answered, promoted] = all('orchestrator-decision-summary');
		expect(text(answered)).toBe('answered TH-0107: the design names the split');
		expect([...answered.querySelectorAll('a')].map((a) => a.getAttribute('href'))).toEqual([
			'/threads?thread=TH-0107'
		]);
		expect([...promoted.querySelectorAll('a')].map((a) => a.getAttribute('href'))).toEqual([
			'/items/S-0252'
		]);
		unmount(c!);
		document.body.innerHTML = '';
		await show(view({ decisions: decided(1) }));
		expect(text(one('orchestrator-decision-summary'))).toBe('decision 1: because 1');
		expect(one('orchestrator-decision-summary')!.querySelector('a')).toBeNull();
	});

	it('asks for another page of its log', async () => {
		const asked: { page: number; size: number }[] = [];
		await show(view({ activity_page: { page: 1, size: 20, total: 41 } }), '?tab=activity', {
			onpage: (a: { page: number; size: number }) => asked.push(a)
		});
		one('orchestrator-activity-next')!.click();
		expect(asked).toEqual([{ page: 2, size: 20 }]);
	});

	// S-0533: the settings are a tab of their own, reached without scrolling past the run, the
	// decisions, the log, and the runs; the Overview keeps the host action, the run, and the decisions.
	it('shows its settings on their tab, and the Overview the action, the run, and the decisions', async () => {
		const settings = createRawSnippet(() => ({
			render: () => '<p data-testid="the-settings">orchestration.permissions</p>'
		}));
		await show(view(), '', { settings });
		const order = ['orchestrator-action', 'orchestrator-current', 'orchestrator-decisions'].map(
			(id) => one(id)!
		);
		for (let i = 1; i < order.length; i++)
			expect(
				order[i - 1].compareDocumentPosition(order[i]) & Node.DOCUMENT_POSITION_FOLLOWING
			).toBeTruthy();
		expect(one('orchestrator-settings')).toBeNull();
		unmount(c!);
		document.body.innerHTML = '';
		await show(view(), '?tab=settings', { settings });
		expect(one('orchestrator-settings')!.contains(one('the-settings'))).toBe(true);
	});

	it('has no Settings tab when it is given no settings', async () => {
		await show(view(), '?tab=settings');
		expect(one('orchestrator-settings')).toBeNull();
		expect(one('orchestrator-tabs-tab-settings')).toBeNull();
	});

	it('says when it has decided nothing', async () => {
		await show(view({ activity: { ...view().activity, entries: [] } }));
		expect(text(one('orchestrator-decisions-none'))).toBe(
			'The orchestrator has decided nothing yet.'
		);
		unmount(c!);
		document.body.innerHTML = '';
		await show(view({ activity: { ...view().activity, entries: [] } }), '?tab=activity');
		expect(text(one('orchestrator-entries-none'))).toBe(
			'The orchestrator has not logged an activity yet.'
		);
	});

	it('shows the totals of its activity document', async () => {
		await show(view(), '?tab=activity');
		expect(text(one('orchestrator-accrued-cost'))).toBe('$1.20');
		expect(text(one('orchestrator-accrued-time'))).toBe('15m');
		expect(text(one('orchestrator-activities'))).toBe('2');
		expect(text(one('orchestrator-last-run'))).toBe('2026-10-02 05:30 EDT');
		expect(text(document.querySelector('[data-testid="orchestrator-activity"] h2'))).toBe(
			'Activity in wip/agents/orchestrator.md'
		);
	});

	it('lists its runs newest first with their outcome, cost, and why one failed', async () => {
		api.mockResolvedValue(answer({ entries: [], running: true, from: 0, next: 0, size: 0 }));
		await show(view({ run: running, runs: [running, failed, stopped] }), '?tab=runs');
		expect(all('orchestrator-run-outcome').map(text)).toEqual(['running', 'stopped', 'failed']);
		// the stopped run cost the two entries logged within it
		expect(all('orchestrator-run-cost').map(text)).toEqual(['—', '$1.20 (estimated)', '—']);
		expect(all('orchestrator-run-why').map(text)).toEqual(['', '', 'the harness exited 1']);
		const cells = all('orchestrator-run')[1].querySelectorAll('td');
		expect(text(cells[0])).toBe('2026-10-02 05:00 EDT');
		expect(text(cells[1])).toBe('2026-10-02 05:30 EDT');
		expect(text(one('orchestrator-runs'))).not.toContain('UTC');
	});

	it('says flai has started no orchestrator when it has none', async () => {
		await show(view(), '?tab=runs');
		expect(text(one('orchestrator-runs-none'))).toBe(
			'flai serve has started no orchestrator for this project.'
		);
	});

	describe('Stop and Start', () => {
		const posted = () =>
			api.mock.calls
				.filter(([url]) => url === '/api/orchestrator')
				.map(([, init]) => ({ method: init.method, body: JSON.parse(init.body) }));

		it('Stop asks flai to stop and hold it, and says what it answered', async () => {
			api.mockResolvedValue(answer({ entries: [], running: true, from: 0, next: 0, size: 0 }));
			await show(view({ run: running, runs: [running] }));
			api.mockResolvedValue(
				answer({ held: true, orchestrator: { ...running, held: true, ended: running.started } })
			);
			button('orchestrator-stop')!.click();
			await settle();
			expect(posted()).toEqual([{ method: 'POST', body: { action: 'stop' } }]);
			expect(text(one('orchestrator-said'))).toBe(
				'stopped the orchestrator orchestrator (pid 42) and held it stopped'
			);
			expect(one('orchestrator-said')!.getAttribute('role')).toBe('status');
			expect(changed).toBe(1);
		});

		it('Stop of a run that is not going says flai held it as it was', async () => {
			await show(view({ runs: [failed] }));
			api.mockResolvedValue(answer({ held: true, orchestrator: { ...failed, held: true } }));
			button('orchestrator-stop')!.click();
			await settle();
			expect(text(one('orchestrator-said'))).toBe('held the orchestrator orchestrator stopped');
		});

		it('Start asks flai to lift the hold, and says what it answered', async () => {
			await show(view({ held: true, runs: [{ ...stopped, held: true }] }));
			api.mockResolvedValue(answer({ held: false, orchestrator: { ...running, pid: 77 } }));
			button('orchestrator-start')!.click();
			await settle();
			expect(posted()).toEqual([{ method: 'POST', body: { action: 'start' } }]);
			expect(text(one('orchestrator-said'))).toBe(
				'lifted the hold and started claude as orchestrator (pid 77)'
			);
			expect(changed).toBe(1);
		});

		it('says why flai refused', async () => {
			await show(view({ held: true, runs: [{ ...stopped, held: true }] }));
			api.mockResolvedValue(
				answer(
					{
						error:
							'the orchestrate host action is off for this project, so flai serve runs no orchestrator to start: flai serve enable orchestrate turns it on, and starts it'
					},
					403
				)
			);
			button('orchestrator-start')!.click();
			await settle();
			expect(text(one('orchestrator-said'))).toBe(
				'refused: the orchestrate host action is off for this project, so flai serve runs no orchestrator to start: flai serve enable orchestrate turns it on, and starts it'
			);
			expect(changed).toBe(1);
			expect(button('orchestrator-start')!.disabled).toBe(false);
		});

		it('draws a button under a refusal, and reads the orchestrator again once it passes, not for one that failed (I-0562)', async () => {
			await show(view({ held: true, runs: [{ ...stopped, held: true }] }));
			const deny = {
				method: 'settings.harness',
				params: { name: 'opencode', deny_protected: true },
				label: 'Deny the protected paths on opencode',
				follow: { kind: 'answer' }
			};
			api.mockResolvedValue(answer({ error: 'opencode cannot ask', actions: [deny] }, 409));
			button('orchestrator-start')!.click();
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
			button('orchestrator-start')!.click();
			await settle();
			expect(one('refusal')).toBeNull();
			answered(answer({ error: 'opencode cannot ask', actions: [deny] }, 409));
			await settle();
			expect(text(run())).toBe(deny.label);
			expect(one('action-passed')).toBeNull();
		});

		it("draws why a step stays in a shell under flai's refusal, until the next answer (I-0562)", async () => {
			await show(view({ held: true, runs: [{ ...stopped, held: true }] }));
			api.mockResolvedValue(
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
			button('orchestrator-start')!.click();
			await settle();
			expect(text(one('orchestrator-said'))).toBe(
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

			api.mockResolvedValue(answer({ held: false, orchestrator: { ...running, pid: 77 } }));
			button('orchestrator-start')!.click();
			await settle();
			expect(text(one('orchestrator-said'))).toContain('lifted the hold and started claude');
			expect(document.querySelector('[data-testid="refusal"]')).toBeNull();
		});
	});

	// S-0420: the panel is the role page for the orchestrator, its Stop and Start standing for the
	// role page's controls
	it("is the orchestrator's role page, with its Stop and none of the role page's Run", async () => {
		api.mockResolvedValue(answer({ entries: [], running: true, from: 0, next: 0, size: 0 }));
		await show(view({ run: running, runs: [running, stopped] }), '?tab=runs');
		expect(one('orchestrator-run-now')).toBeNull();
		expect(all('orchestrator-stop')).toHaveLength(1);
		expect(one('orchestrator-current-item')).toBeNull();
		expect(all('orchestrator-run')).toHaveLength(2);
		expect(one('orchestrator-run-item')).toBeNull();
	});
});
