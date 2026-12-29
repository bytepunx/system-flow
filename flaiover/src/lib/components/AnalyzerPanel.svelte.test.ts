// S-0228: the analyzer's panel shows the analyze host action on, or off with its Turn on (ADR-0402
// § 4); the run under way with its focus and its stream read by role; its log newest first, each
// entry with the report it wrote linked on the documents page; its runs with their focus, report,
// cost, and outcome; and Run with a focus or none through /api/analyzer, saying what flai answered,
// disabled, saying why, while the action is off or a run goes.
// S-0947: on the shared agent page, its header names it, says how it stands, says where it reads
// from, and holds Run with its focus; its runs, its settings, and its log a page at a time, newest
// first as the endpoint sends it, are tabs, kept in ?tab=.
// S-0963: given the project's agents as the Agents page shows them, it is on only while its tile
// is: Off while its block is turned off there, though the host action is on, its controls disabled
// saying so and linking its tile; Off while the tile says the host action is off.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import type { AnalyzerRun, AnalyzerView } from '$lib/strategic';
import { agentTiles } from '$lib/agents';
import type { AgentUse, SettingsView } from '$lib/settings';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route
			.replace('[id]', params.id ?? '')
			.replace('[...path]', params.path ?? '')
			.replace('[page]', params.page ?? '')
}));
const at = vi.hoisted(() => ({ url: new URL('http://localhost/workflow/analyzer') }));
vi.mock('$app/state', () => ({
	page: {
		get url() {
			return at.url;
		}
	}
}));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

import AnalyzerPanel from './AnalyzerPanel.svelte';

/** The tiles of settings.get's agents with the analyzer's block on or off, its host action on or off. */
const tiles = (enabled: boolean, actionOn: boolean) => {
	const own: AgentUse = {
		key: 'analysis.agent',
		harness: '',
		resolved: '',
		model: '',
		enabled,
		action: 'analyze',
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
const href = (el: Element | null) => el!.querySelector('a')!.getAttribute('href');
const choose = (value: string) => {
	const select = one('analyzer-focus') as HTMLSelectElement;
	select.value = value;
	select.dispatchEvent(new Event('change', { bubbles: true }));
	flushSync();
};
const streamed = answer({ entries: [], running: true, from: 0, next: 0, size: 0 });

const running: AnalyzerRun = {
	story: '',
	agent: 'analyzer',
	harness: 'claude-code',
	model: 'sonnet',
	command: 'claude',
	pid: 51,
	started: '2026-10-05T10:00:00Z',
	focus: 'risk',
	trigger: 'asked'
};
const worked: AnalyzerRun = {
	story: '',
	agent: 'analyzer',
	command: 'claude',
	started: '2026-10-04T09:00:00Z',
	ended: '2026-10-04T09:20:00Z',
	outcome: 'worked',
	focus: 'all',
	trigger: 'asked',
	report: 'design/analysis/2026-10-04-all.md'
};
const failed: AnalyzerRun = {
	story: '',
	agent: 'analyzer',
	command: 'claude',
	started: '2026-10-03T08:00:00Z',
	ended: '2026-10-03T08:05:00Z',
	outcome: 'failed',
	why: 'ended (exit 0) without writing a report under design/analysis',
	focus: 'bottlenecks',
	trigger: '0 6 * * 1'
};
const view = (over: Partial<AnalyzerView> = {}): AnalyzerView => ({
	activity_page: { page: 1, size: 20, total: 0 },
	enabled: true,
	activity: {
		kind: 'analyzer',
		accrued_cost: 3.5,
		accrued_seconds: 1500,
		tasks_completed: 3,
		last_run: '2026-10-04T09:20:00Z',
		path: 'wip/agents/analyzer.md',
		// newest first, as the endpoint sends a page of the log
		entries: [
			{
				at: '2026-10-04T09:20:00Z',
				summary: 'Three bottlenecks and one risk (report design/analysis/2026-10-04-all.md)',
				trigger: 'asked',
				items: ['I-0071', 'I-0072'],
				seconds: 900,
				cost: 2,
				estimated: false
			},
			{
				at: '2026-10-03T08:05:00Z',
				summary: 'Found nothing to report (no report written under design/analysis)',
				trigger: '0 6 * * 1',
				items: [],
				seconds: 300,
				cost: 1,
				estimated: true
			},
			{
				at: '2026-10-02T07:10:00Z',
				summary: 'Wrote design/analysis/2026-10-02-intent.md: two gaps between the design and flai',
				trigger: 'asked',
				items: ['I-0070'],
				seconds: 300,
				cost: 0.5,
				estimated: false
			}
		]
	},
	run: null,
	runs: [],
	...over
});

describe('the analyzer panel (S-0228)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let changed = 0;
	let paged: { page: number; size: number }[] = [];
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		changed = 0;
		paged = [];
		at.url = new URL('http://localhost/workflow/analyzer');
		document.body.innerHTML = '';
	});
	/** Shows the panel on the tab the query names, or the Overview for none. */
	const show = async (v: AnalyzerView, query = '', props: Record<string, unknown> = {}) => {
		at.url = new URL(`http://localhost/workflow/analyzer${query}`);
		c = mount(AnalyzerPanel, {
			target: document.body,
			props: {
				view: v,
				onchanged: () => changed++,
				onpage: (a: { page: number; size: number }) => paged.push(a),
				...props
			}
		});
		await settle();
	};

	describe('its header', () => {
		it('names it, says where it reads from, holds Run and the focus, and a failed reload', async () => {
			await show(view({ runs: [worked] }), '', { error: 'flai is away' });
			const header = one('analyzer-header')!;
			expect(text(header.querySelector('h1'))).toBe('Analyzer');
			expect(text(one('analyzer-intro'))).toBe(
				"Read from wip/agents/analyzer.md and from what flai serve knows of the analyzer's runs. Its reports are under design/analysis."
			);
			expect(header.contains(one('analyzer-run'))).toBe(true);
			expect(header.contains(one('analyzer-focus'))).toBe(true);
			expect(text(document.querySelector('[role="alert"]'))).toBe('flai is away');
		});

		it('says Off, Running, or Idle', async () => {
			const states: [AnalyzerView, string][] = [
				[view({ enabled: false, runs: [worked] }), 'Off'],
				[view({ run: running, runs: [running, worked] }), 'Running'],
				[view({ runs: [worked] }), 'Idle']
			];
			api.mockResolvedValue(streamed);
			for (const [v, word] of states) {
				await show(v);
				expect(text(one('analyzer-state'))).toBe(word);
				unmount(c!);
				c = undefined;
				document.body.innerHTML = '';
			}
		});
	});

	it('shows the settings it is given on the Settings tab', async () => {
		const settings = createRawSnippet(() => ({
			render: () => '<p data-testid="the-settings">analysis.schedule</p>'
		}));
		await show(view(), '', { settings });
		expect(one('analyzer-settings')).toBeNull();
		unmount(c!);
		document.body.innerHTML = '';
		await show(view(), '?tab=settings', { settings });
		expect(one('analyzer-settings')!.contains(one('the-settings'))).toBe(true);
		expect(one('analyzer-action')).toBeNull();
	});

	it('asks for another page of its log', async () => {
		await show(view({ activity_page: { page: 1, size: 20, total: 45 } }), '?tab=activity');
		expect(text(one('analyzer-activity-count'))).toBe('Entries 1–20 of 45');
		one('analyzer-activity-next')!.click();
		expect(paged).toEqual([{ page: 2, size: 20 }]);
	});

	describe('its state', () => {
		it('is on, with Run and a focus to choose', async () => {
			await show(view({ runs: [worked] }));
			expect(text(one('analyzer-action-on'))).toBe(
				'On: flai serve starts the analyzer when you Run it, and when analysis.schedule comes round.'
			);
			expect(one('analyzer-action-off')).toBeNull();
			expect(button('analyzer-run')!.disabled).toBe(false);
			const select = one('analyzer-focus') as HTMLSelectElement;
			expect(select.disabled).toBe(false);
			expect([...select.options].map((o) => [o.value, o.textContent])).toEqual([
				['', 'all three'],
				['bottlenecks', 'bottlenecks'],
				['intent', 'intent'],
				['risk', 'risk']
			]);
			expect(one('analyzer-run-off')).toBeNull();
			expect(one('analyzer-run-busy')).toBeNull();
		});

		it('is off, with its Turn on, and Run disabled saying why', async () => {
			api.mockImplementation(async (url: string) =>
				url === '/api/settings' ? answer({ here: true }) : answer({ ok: true })
			);
			await show(view({ enabled: false, runs: [worked] }));
			expect(text(one('analyzer-action-off'))).toBe(
				'Off: flai serve starts no analyzer for this project.'
			);
			expect(button('analyzer-run')!.disabled).toBe(true);
			expect((one('analyzer-focus') as HTMLSelectElement).disabled).toBe(true);
			const why = one('analyzer-run-off')!;
			expect(text(why)).toContain('The analyze host action is off for this project');
			expect(one('analyzer-action-on')).toBeNull();
			expect(document.body.textContent).not.toContain('flai serve enable');
			// the Overview's notice and the one under Run, each with its Turn on
			const notices = all('host-action-notice');
			expect(notices).toHaveLength(2);
			for (const n of notices) {
				expect(n.querySelector('code')!.textContent).toBe('analyze');
				expect(text(n.querySelector('[data-testid="action-button"]'))).toBe('Turn on analyze');
			}
			// the one under Run follows it, and has the page load again once it passes
			const underRun = notices.find((n) => !one('analyzer-action')!.contains(n))!;
			expect(why.compareDocumentPosition(underRun) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
			underRun.querySelector<HTMLButtonElement>('[data-testid="action-button"]')!.click();
			await settle();
			expect(changed).toBe(1);
		});

		it('is Off, as its tile is, while its block is off on the Agents page, Run disabled', async () => {
			const t = tiles(false, true);
			expect(t.find((x) => x.name === 'analyzer')!.enabled).toBe(false);
			await show(view({ runs: [worked] }), '', { tiles: t });
			expect(text(one('analyzer-state'))).toBe('Off');
			expect(one('analyzer-action-off')).toBeNull();
			expect(button('analyzer-run')!.disabled).toBe(true);
			expect((one('analyzer-focus') as HTMLSelectElement).disabled).toBe(true);
			const why = one('analyzer-run-off')!;
			expect(text(why)).toBe(
				'The Analyzer is turned off on the Agents page, so flai serve cannot run the analyzer here. Turn the Analyzer on at its tile on the Agents page.'
			);
			expect(why.querySelector('a')!.getAttribute('href')).toBe('/settings/agents#analyzer');
		});

		it('is Off, as its tile is, while its tile says the analyze host action is off', async () => {
			await show(view({ runs: [worked] }), '', { tiles: tiles(true, false) });
			expect(text(one('analyzer-state'))).toBe('Off');
			expect(text(one('analyzer-action-off'))).toBe(
				'Off: flai serve starts no analyzer for this project.'
			);
			expect(all('host-action-notice')).toHaveLength(2);
			expect(button('analyzer-run')!.disabled).toBe(true);
		});

		it('disables Run, saying why, while a run goes', async () => {
			api.mockResolvedValue(streamed);
			await show(view({ run: running, runs: [running, worked] }));
			expect(button('analyzer-run')!.disabled).toBe(true);
			expect((one('analyzer-focus') as HTMLSelectElement).disabled).toBe(true);
			expect(text(one('analyzer-run-busy'))).toBe(
				'An analyzer is running, focus risk; one runs at a time, so Run waits for it to end.'
			);
		});
	});

	it('shows the run under way with its focus and its stream, read by the role analyze', async () => {
		api.mockResolvedValue(
			answer({
				story: '',
				agent: 'analyzer',
				started: running.started,
				running: true,
				from: 0,
				next: 10,
				size: 10,
				entries: [{ kind: 'text', text: 'Reading the cycle times.' }]
			})
		);
		await show(view({ run: running, runs: [running, worked] }));
		const box = one('analyzer-current')!;
		expect(text(one('analyzer-current-focus'))).toBe('risk');
		expect(text(box)).toContain('analyzer (claude-code, sonnet)');
		// S-0329: started at 10:00 UTC, shown in the local zone, New York's under test
		expect(text(box)).toContain('2026-10-05 06:00 EDT');
		expect(text(box)).not.toContain('UTC');
		expect(text(one('analyzer-current-trigger'))).toBe('asked');
		expect(api).toHaveBeenCalledWith('/api/agent-stream/analyzer?role=analyze');
		expect(text(box.querySelector('[data-testid="agent-stream"]'))).toContain(
			'Reading the cycle times.'
		);
	});

	it('says no analyzer is running when none goes', async () => {
		await show(view({ runs: [worked] }));
		expect(text(one('analyzer-current-none'))).toBe('No analyzer is running.');
		// of flai it asks only for the role's cost and use per day (ADR-0249)
		expect(api.mock.calls.filter(([url]) => !String(url).startsWith('/api/stats'))).toEqual([]);
	});

	it('shows the totals of its activity document', async () => {
		await show(view(), '?tab=activity');
		expect(text(one('analyzer-accrued-cost'))).toBe('$3.50');
		expect(text(one('analyzer-accrued-time'))).toBe('25m');
		expect(text(one('analyzer-activities'))).toBe('3');
		expect(text(one('analyzer-last-run'))).toBe('2026-10-04 05:20 EDT');
		expect(text(document.querySelector('[data-testid="analyzer-activity"] h2'))).toBe(
			'Activity in wip/agents/analyzer.md'
		);
	});

	it('shows its entries newest first, each with its items, duration, cost, and the report it wrote', async () => {
		await show(view({ runs: [worked, failed] }), '?tab=activity');
		expect(all('analyzer-entry-summary').map(text)).toEqual([
			'Three bottlenecks and one risk (report design/analysis/2026-10-04-all.md)',
			'Found nothing to report (no report written under design/analysis)',
			'Wrote design/analysis/2026-10-02-intent.md: two gaps between the design and flai'
		]);
		expect(all('analyzer-entry-details').map(text)).toEqual([
			'trigger asked; items I-0071, I-0072; took 15m; cost $2.00',
			'trigger 0 6 * * 1; items none; took 5m; cost $1.00 (estimated)',
			'trigger asked; items I-0070; took 5m; cost $0.500'
		]);
		expect(all('analyzer-entry').map((e) => text(e).slice(0, 20))).toEqual([
			'2026-10-04 05:20 EDT',
			'2026-10-03 04:05 EDT',
			'2026-10-02 03:10 EDT'
		]);
		expect(text(one('analyzer-activity'))).not.toContain('UTC');
		const reports = all('analyzer-entry-report');
		expect(reports.map(text)).toEqual([
			'report design/analysis/2026-10-04-all.md',
			'no report',
			// a report of a run flai no longer keeps is read from the summary
			'report design/analysis/2026-10-02-intent.md'
		]);
		expect(href(reports[0])).toBe('/docs/design/analysis/2026-10-04-all.md');
		expect(reports[1].querySelector('a')).toBeNull();
		expect(href(reports[2])).toBe('/docs/design/analysis/2026-10-02-intent.md');
	});

	it('says when it has logged nothing', async () => {
		await show(view({ activity: { ...view().activity, entries: [] } }), '?tab=activity');
		expect(text(one('analyzer-entries-none'))).toBe('The analyzer has not logged an activity yet.');
	});

	it('lists its runs newest first with their focus, report, outcome, cost, and why one failed', async () => {
		api.mockResolvedValue(streamed);
		await show(view({ run: running, runs: [running, worked, failed] }), '?tab=runs');
		expect(all('analyzer-run-focus').map(text)).toEqual(['risk', 'all three', 'bottlenecks']);
		const reports = all('analyzer-run-report');
		expect(reports.map(text)).toEqual(['—', 'design/analysis/2026-10-04-all.md', '—']);
		expect(href(reports[1])).toBe('/docs/design/analysis/2026-10-04-all.md');
		expect(all('analyzer-run-outcome').map(text)).toEqual(['running', 'worked', 'failed']);
		expect(all('analyzer-run-cost').map(text)).toEqual(['—', '$2.00', '$1.00 (estimated)']);
		expect(all('analyzer-run-why').map(text)).toEqual([
			'',
			'',
			'ended (exit 0) without writing a report under design/analysis'
		]);
		// the Run button shares the rows' test ID
		const rows = document.querySelectorAll('tr[data-testid="analyzer-run"]');
		const cells = rows[1].querySelectorAll('td');
		expect(text(cells[2])).toBe('2026-10-04 05:00 EDT');
		expect(text(cells[3])).toBe('2026-10-04 05:20 EDT');
		expect(text(one('analyzer-runs'))).not.toContain('UTC');
	});

	it('says flai has started no analyzer when it has none', async () => {
		await show(view(), '?tab=runs');
		expect(text(one('analyzer-runs-none'))).toBe(
			'flai serve has started no analyzer for this project.'
		);
	});

	describe('Run', () => {
		const posted = () =>
			api.mock.calls
				.filter(([url]) => url === '/api/analyzer')
				.map(([, init]) => ({ method: init.method, body: JSON.parse(init.body) }));
		const started = (focus: string) =>
			answer({
				focus,
				agent: 'analyzer',
				harness: 'claude-code',
				command: 'claude',
				pid: 88,
				log: '.flai-cache/serve/sf-analyzer-1.log',
				started: '2026-10-06T10:00:00Z',
				trigger: 'asked'
			});

		it('with no focus asks flai for all of them, and says what it answered', async () => {
			await show(view());
			api.mockResolvedValue(started('all'));
			button('analyzer-run')!.click();
			await settle();
			expect(posted()).toEqual([{ method: 'POST', body: {} }]);
			expect(text(one('analyzer-said'))).toBe(
				'started claude to analyze, focus all, as analyzer (pid 88); its output: .flai-cache/serve/sf-analyzer-1.log'
			);
			// S-0785: the log is a link to the log page
			const log = one('analyzer-said')!.querySelector<HTMLElement>('[data-testid="log-link"]');
			expect(log!.dataset.path).toBe('.flai-cache/serve/sf-analyzer-1.log');
			expect(one('analyzer-said')!.getAttribute('role')).toBe('status');
			expect(changed).toBe(1);
		});

		it('with a focus asks flai for it', async () => {
			await show(view());
			choose('intent');
			api.mockResolvedValue(started('intent'));
			button('analyzer-run')!.click();
			await settle();
			expect(posted()).toEqual([{ method: 'POST', body: { focus: 'intent' } }]);
			expect(text(one('analyzer-said'))).toContain('to analyze, focus intent, as analyzer');
			expect(changed).toBe(1);
		});

		it('says why flai refused', async () => {
			await show(view());
			choose('risk');
			api.mockResolvedValue(
				answer(
					{
						error:
							'the analyze host action is off for this project: on the host, run flai serve enable analyze'
					},
					403
				)
			);
			button('analyzer-run')!.click();
			await settle();
			expect(posted()).toEqual([{ method: 'POST', body: { focus: 'risk' } }]);
			expect(text(one('analyzer-said'))).toBe(
				'refused: the analyze host action is off for this project: on the host, run flai serve enable analyze'
			);
			expect(changed).toBe(1);
			expect(button('analyzer-run')!.disabled).toBe(false);
		});

		it('draws a button under a refusal, and reads the analyzer again once it passes, not for one that failed (I-0562)', async () => {
			await show(view());
			const deny = {
				method: 'settings.harness',
				params: { name: 'opencode', deny_protected: true },
				label: 'Deny the protected paths on opencode',
				follow: { kind: 'answer' }
			};
			api.mockResolvedValue(answer({ error: 'opencode cannot ask', actions: [deny] }, 409));
			button('analyzer-run')!.click();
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
			button('analyzer-run')!.click();
			await settle();
			expect(one('refusal')).toBeNull();
			answered(answer({ error: 'opencode cannot ask', actions: [deny] }, 409));
			await settle();
			expect(text(run())).toBe(deny.label);
			expect(one('action-passed')).toBeNull();
		});

		it("draws why a step stays in a shell under flai's refusal, until the next answer (I-0562)", async () => {
			await show(view());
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
			button('analyzer-run')!.click();
			await settle();
			expect(text(one('analyzer-said'))).toBe(
				'refused: could not be started: the provider of harness command reads its key from UNSET_KEY, which is unset.'
			);
			const drawn = document.querySelector('[data-testid="refusal"]')!;
			expect(drawn.querySelector('[data-testid="refusal-reason"]')!.textContent).toBe(
				'flai keeps the name of the variable and never the key.'
			);
			expect(drawn.querySelector('[data-testid="refusal-why"]')!.getAttribute('href')).toContain(
				'docs/operators/index.md#what-you-still-do-in-a-shell'
			);
			expect(drawn.querySelector('[data-testid="refusal-message"]')).toBeNull();

			api.mockResolvedValue(answer({ command: 'claude', focus: 'all', agent: 'analyzer', pid: 7 }));
			button('analyzer-run')!.click();
			await settle();
			expect(text(one('analyzer-said'))).toContain('started claude to analyze');
			expect(document.querySelector('[data-testid="refusal"]')).toBeNull();
		});
	});

	// S-0420: the panel is the role page for the analyzer, its Run with a focus standing for the
	// role page's
	it("is the analyzer's role page, with its Run and none of the role page's", async () => {
		// with no runs, so that no row of the runs table is named analyzer-run too
		await show(view());
		expect(one('analyzer-run-now')).toBeNull();
		expect(one('analyzer-item')).toBeNull();
		expect(all('analyzer-run')).toHaveLength(1);
		expect(one('analyzer-run')!.tagName).toBe('BUTTON');
	});
});
