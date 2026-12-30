// S-0259: the planner's page shows the plan host action, the run under way with its stream, the
// activity document newest first with its totals, the past runs with their outcome and cost, and a
// form that asks flai serve to plan an epic or a story.
// S-0947: on the shared agent page, its header names it, says how it stands, and holds the form; its
// runs, its settings, and its log a page at a time are tabs, kept in ?tab=.
// S-0963: given the project's agents as the Agents page shows them, it is on only while its tile
// is: Off while its block is turned off there, though the host action is on, its controls disabled
// saying so and linking its tile; Off while the tile says the host action is off.
// ADR-0402 § 4: the plan host action off is named with its Turn on, and the page loads again once
// it passes.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import type { PlanRun } from '$lib/activity';
import type { PlannerView } from '$lib/planner';
import { agentTiles } from '$lib/agents';
import type { AgentUse, SettingsView } from '$lib/settings';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace('[id]', params.id ?? '').replace('[page]', params.page ?? '')
}));
const at = vi.hoisted(() => ({ url: new URL('http://localhost/workflow/planner') }));
vi.mock('$app/state', () => ({
	page: {
		get url() {
			return at.url;
		}
	}
}));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

import PlannerPanel from './PlannerPanel.svelte';

/** The tiles of settings.get's agents with the planner's block on or off, its host action on or off. */
const tiles = (enabled: boolean, actionOn: boolean) => {
	const own: AgentUse = {
		key: 'planning.agent',
		harness: '',
		resolved: '',
		model: '',
		enabled,
		action: 'plan',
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

const running: PlanRun = {
	item: 'E-0016',
	agent: 'planner',
	harness: 'claude-code',
	model: 'opus',
	command: 'claude',
	pid: 42,
	log: '/home/op/.flai/serve/plan-E-0016.log',
	started: '2026-10-03T10:00:00Z',
	trigger: 'asked'
};
const worked: PlanRun = {
	item: 'S-0259',
	agent: 'planner',
	command: 'claude',
	started: '2026-10-02T09:00:00Z',
	ended: '2026-10-02T09:10:00Z',
	outcome: 'worked'
};
const failed: PlanRun = {
	item: 'S-0001',
	agent: 'planner',
	command: 'claude',
	started: '2026-10-01T08:00:00Z',
	ended: '2026-10-01T08:01:00Z',
	outcome: 'failed',
	why: 'the harness exited 1'
};
const view = (over: Partial<PlannerView> = {}): PlannerView => ({
	activity_page: { page: 1, size: 20, total: 0 },
	plan_enabled: true,
	activity: {
		kind: 'planner',
		accrued_cost: 3.5,
		accrued_seconds: 5400,
		tasks_completed: 2,
		last_run: '2026-10-02T09:10:00Z',
		path: 'wip/agents/planner.md',
		// one page of its log, newest first, as the endpoint answers it (S-0947)
		entries: [
			{
				at: '2026-10-02T09:10:00Z',
				summary: 'enriched the story',
				trigger: 'asked',
				items: ['S-0259', 'T-0838'],
				seconds: 1200,
				cost: 2.25,
				estimated: true
			},
			{
				at: '2026-10-01T08:00:30Z',
				summary: 'drafted tasks',
				items: [],
				seconds: 600,
				cost: 1.25,
				estimated: false
			}
		]
	},
	runs: [],
	...over
});

describe('the planner panel (S-0259)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let planned = 0;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		planned = 0;
		at.url = new URL('http://localhost/workflow/planner');
		document.body.innerHTML = '';
	});
	/** Shows the panel on the tab the query names, or the Overview for none. */
	const show = async (v: PlannerView, query = '', props: Record<string, unknown> = {}) => {
		at.url = new URL(`http://localhost/workflow/planner${query}`);
		c = mount(PlannerPanel, {
			target: document.body,
			props: { view: v, onplanned: () => planned++, onpage: () => {}, ...props }
		});
		await settle();
	};

	it('names it in its header, says where it reads from, and holds the form and a failed reload', async () => {
		await show(view(), '', { error: 'flai is away' });
		const header = one('planner-header')!;
		expect(text(header.querySelector('h1'))).toBe('Planner');
		expect(text(one('planner-intro'))).toBe(
			"Read from wip/agents/planner.md and from what flai serve knows of the planner's runs."
		);
		expect(header.contains(one('planner-form'))).toBe(true);
		expect(text(one('planner-state'))).toBe('Idle');
		expect(text(document.querySelector('[role="alert"]'))).toBe('flai is away');
	});

	it('shows its settings on their tab, not on the Overview', async () => {
		const settings = createRawSnippet(() => ({
			render: () => '<p data-testid="the-settings">planning.schedule</p>'
		}));
		await show(view(), '', { settings });
		expect(one('planner-settings')).toBeNull();
		expect(one('planner-action')).not.toBeNull();
		unmount(c!);
		document.body.innerHTML = '';
		await show(view(), '?tab=settings', { settings });
		expect(one('planner-settings')!.contains(one('the-settings'))).toBe(true);
	});

	it('asks for another page of its log', async () => {
		const asked: { page: number; size: number }[] = [];
		await show(view({ activity_page: { page: 2, size: 10, total: 41 } }), '?tab=activity', {
			onpage: (a: { page: number; size: number }) => asked.push(a)
		});
		one('planner-activity-prev')!.click();
		expect(asked).toEqual([{ page: 1, size: 10 }]);
	});

	it('says the plan host action is on, and the form can be used', async () => {
		await show(view());
		expect(text(one('planner-action-on'))).toContain('flai serve starts the planner when you ask');
		expect(one('planner-action-off')).toBeNull();
		expect(one('planner-id')).not.toBeNull();
		expect((one('planner-id') as HTMLInputElement).disabled).toBe(false);
		expect((one('planner-plan') as HTMLButtonElement).disabled).toBe(false);
		expect(one('planner-form-off')).toBeNull();
	});

	it('says the action is off with its Turn on, and disables the form saying why', async () => {
		api.mockImplementation(async (url: string) =>
			url === '/api/settings' ? answer({ here: true }) : answer({ ok: true })
		);
		await show(view({ plan_enabled: false }));
		expect(text(one('planner-state'))).toBe('Off');
		expect(text(one('planner-action-off'))).toBe(
			'Off: flai serve starts no planner for this project.'
		);
		expect((one('planner-id') as HTMLInputElement).disabled).toBe(true);
		expect((one('planner-plan') as HTMLButtonElement).disabled).toBe(true);
		const why = one('planner-form-off')!;
		expect(text(why)).toContain('The plan host action is off for this project');
		expect(text(why)).toContain('which turns the plan host action on too');
		expect(document.body.textContent).not.toContain('flai serve enable');
		// the Overview's notice and the form's, each with its Turn on; the usage section's upgrade
		// notice, for a report with no strategic use, has buttons of its own (S-1038)
		const inNotice = '[data-testid="host-action-notice"] [data-testid="action-button"]';
		const turnOns = [...document.querySelectorAll(inNotice)];
		expect(turnOns.map((b) => text(b))).toEqual(['Turn on plan', 'Turn on plan']);
		const formNotice = one('planner-ask')!.querySelectorAll('[data-testid="host-action-notice"]');
		expect(formNotice).toHaveLength(1);
		formNotice[0].querySelector<HTMLButtonElement>('[data-testid="action-button"]')!.click();
		await settle();
		expect(planned).toBe(1);
	});

	it('is Off, as its tile is, while its block is off on the Agents page, and disables the form', async () => {
		const t = tiles(false, true);
		expect(t.find((x) => x.name === 'planner')!.enabled).toBe(false);
		await show(view(), '', { tiles: t });
		expect(text(one('planner-state'))).toBe('Off');
		expect(one('planner-action-off')).toBeNull();
		expect((one('planner-id') as HTMLInputElement).disabled).toBe(true);
		expect((one('planner-plan') as HTMLButtonElement).disabled).toBe(true);
		const why = one('planner-form-off')!;
		expect(text(why)).toBe(
			'The Planner is turned off on the Agents page, so flai serve cannot plan here. Turn the Planner on at its tile on the Agents page.'
		);
		expect(why.querySelector('a')!.getAttribute('href')).toBe('/settings/agents#planner');
	});

	it('is Off, as its tile is, while its tile says the plan host action is off', async () => {
		await show(view(), '', { tiles: tiles(true, false) });
		expect(text(one('planner-state'))).toBe('Off');
		expect(text(one('planner-action-off'))).toBe(
			'Off: flai serve starts no planner for this project.'
		);
		expect(all('host-action-notice')).toHaveLength(2);
		expect((one('planner-plan') as HTMLButtonElement).disabled).toBe(true);
		expect(one('planner-turn-on')!.querySelector('a')!.getAttribute('href')).toBe(
			'/settings/agents#planner'
		);
	});

	it('is on while its tile is', async () => {
		await show(view(), '', { tiles: tiles(true, true) });
		expect(text(one('planner-state'))).toBe('Idle');
		expect((one('planner-plan') as HTMLButtonElement).disabled).toBe(false);
		expect(one('planner-form-off')).toBeNull();
	});

	it('shows the run under way, linked to its item, with its stream asked with ?plan', async () => {
		api.mockResolvedValue(
			answer({
				story: '',
				item: 'E-0016',
				agent: 'planner',
				started: running.started,
				running: true,
				from: 0,
				next: 10,
				size: 10,
				entries: [{ kind: 'text', text: 'Reading the epic.' }]
			})
		);
		await show(view({ runs: [running, worked] }));
		expect(text(one('planner-state'))).toBe('Running');
		const box = one('planner-current')!;
		expect(one('planner-current-item')!.querySelector('a')!.getAttribute('href')).toBe(
			'/items/E-0016'
		);
		expect(text(box)).toContain('planner (claude-code, opus)');
		// S-0329: started at 10:00 UTC, shown in the local zone, New York's under test
		expect(text(box)).toContain('2026-10-03 06:00 EDT');
		expect(text(box)).not.toContain('UTC');
		expect(text(one('planner-current-trigger'))).toBe('asked');
		expect(api).toHaveBeenCalledWith('/api/agent-stream/E-0016?plan');
		expect(text(box.querySelector('[data-testid="agent-stream"]'))).toContain('Reading the epic.');
		expect(one('planner-current-none')).toBeNull();
	});

	it('says no planner is running when none is under way', async () => {
		await show(view({ runs: [worked, failed] }));
		expect(text(one('planner-current-none'))).toBe('No planner is running.');
		expect(document.querySelector('[data-testid="agent-stream"]')).toBeNull();
		// of flai it asks only for the role's cost and use per day (ADR-0249)
		expect(api.mock.calls.filter(([url]) => !String(url).startsWith('/api/stats'))).toEqual([]);
	});

	it('shows the totals and the entries newest first, with items, duration, and cost', async () => {
		await show(view(), '?tab=activity');
		expect(text(one('planner-accrued-cost'))).toBe('$3.50');
		expect(text(one('planner-accrued-time'))).toBe('1h30m');
		expect(text(one('planner-activities'))).toBe('2');
		expect(text(one('planner-last-run'))).toBe('2026-10-02 05:10 EDT');
		expect(all('planner-entry-summary').map(text)).toEqual(['enriched the story', 'drafted tasks']);
		const [newest, oldest] = all('planner-entry');
		expect(text(newest)).toContain('2026-10-02 05:10 EDT enriched the story');
		expect(text(oldest)).toContain('2026-10-01 04:00 EDT drafted tasks');
		expect(text(one('planner-activity'))).not.toContain('UTC');
		expect(text(newest.querySelector('[data-testid="planner-entry-trigger"]'))).toBe(
			'trigger asked'
		);
		expect(
			[...newest.querySelectorAll('[data-testid="planner-entry-items"] a')].map((a) =>
				a.getAttribute('href')
			)
		).toEqual(['/items/S-0259', '/items/T-0838']);
		expect(text(newest.querySelector('[data-testid="planner-entry-items"]'))).toBe(
			'S-0259, T-0838'
		);
		expect(text(newest.querySelector('[data-testid="planner-entry-duration"]'))).toBe('20m');
		expect(text(newest.querySelector('[data-testid="planner-entry-cost"]'))).toBe(
			'$2.25 (estimated)'
		);
		expect(text(newest.querySelector('[data-testid="planner-entry-details"]'))).toBe(
			'trigger asked; items S-0259, T-0838; took 20m; cost $2.25 (estimated)'
		);
		expect(text(oldest.querySelector('[data-testid="planner-entry-details"]'))).toBe(
			'items none; took 10m; cost $1.25'
		);
		expect(oldest.querySelector('[data-testid="planner-entry-trigger"]')).toBeNull();
		expect(text(oldest.querySelector('[data-testid="planner-entry-items"]'))).toBe('none');
		expect(text(oldest.querySelector('[data-testid="planner-entry-cost"]'))).toBe('$1.25');
	});

	it('says when the planner has logged nothing', async () => {
		await show(view({ activity: { ...view().activity, entries: [] } }), '?tab=activity');
		expect(text(one('planner-entries-none'))).toBe('The planner has not logged an activity yet.');
		expect(one('planner-entries')).toBeNull();
	});

	it('lists the runs newest first with their outcome, cost, and why one failed', async () => {
		api.mockResolvedValue(answer({ entries: [], running: true, from: 0, next: 0, size: 0 }));
		const unstarted: PlanRun = {
			item: 'S-0002',
			agent: 'planner',
			command: 'claude',
			started: '2026-09-30T08:00:00Z',
			error: 'claude: not found'
		};
		await show(view({ runs: [failed, unstarted, worked, running] }), '?tab=runs');
		const rows = all('planner-run');
		expect(rows.map((r) => r.querySelector('a')!.textContent)).toEqual([
			'E-0016',
			'S-0259',
			'S-0001',
			'S-0002'
		]);
		expect(all('planner-run-outcome').map(text)).toEqual([
			'running',
			'worked',
			'failed',
			'could not start'
		]);
		// each ended run costs the entry logged within it; the run under way has logged none since it
		// started, and the run that could not start did no work
		expect(all('planner-run-cost').map(text)).toEqual(['—', '$2.25 (estimated)', '$1.25', '—']);
		expect(all('planner-run-why').map(text)).toEqual([
			'',
			'',
			'the harness exited 1',
			'claude: not found'
		]);
		expect(text(rows[1].querySelectorAll('td')[1])).toBe('2026-10-02 05:00 EDT');
		expect(text(rows[1].querySelectorAll('td')[2])).toBe('2026-10-02 05:10 EDT');
		expect(text(one('planner-runs'))).not.toContain('UTC');
		expect(text(rows[0].querySelectorAll('td')[2])).toBe('—');
	});

	it('asks flai serve to plan the ID given and says what it answered', async () => {
		await show(view());
		api.mockResolvedValue(answer(running));
		const input = one('planner-id') as HTMLInputElement;
		input.value = '  e-0016 ';
		input.dispatchEvent(new Event('input'));
		one('planner-plan')!.click();
		await settle();
		expect(api).toHaveBeenCalledWith('/api/items/E-0016/plan', { method: 'POST' });
		expect(text(one('planner-said'))).toBe(
			'planner started for E-0016 (pid 42); its output: /home/op/.flai/serve/plan-E-0016.log'
		);
		// S-0785: the log is a link to the log page, not a path to open on the host
		const log = one('planner-said')!.querySelector<HTMLAnchorElement>('[data-testid="log-link"]')!;
		expect(log.textContent).toBe('/home/op/.flai/serve/plan-E-0016.log');
		expect(new URL(log.href).searchParams.get('path')).toBe('/home/op/.flai/serve/plan-E-0016.log');
		expect(one('planner-said')!.getAttribute('role')).toBe('status');
		// S-1050: the epic it names is a link to its page; the one in the log path stays the log's
		const ids = [...one('planner-said')!.querySelectorAll('[data-testid="id-link"]')];
		expect(ids.map((a) => [a.textContent, a.getAttribute('href')])).toEqual([
			['E-0016', '/items/E-0016']
		]);
		expect(planned).toBe(1);
	});

	it('says why flai refused', async () => {
		await show(view());
		api.mockResolvedValue(answer({ error: 'S-0001 is done; flai plans only open items' }, 400));
		const input = one('planner-id') as HTMLInputElement;
		input.value = 'S-0001';
		input.dispatchEvent(new Event('input'));
		one('planner-plan')!.click();
		await settle();
		expect(text(one('planner-said'))).toBe('refused: S-0001 is done; flai plans only open items');
		expect(planned).toBe(1);
		expect((one('planner-plan') as HTMLButtonElement).disabled).toBe(false);
	});

	it('draws a button under a refusal, and reads the planner again once it passes, not for one that failed (I-0562)', async () => {
		await show(view());
		const deny = {
			method: 'settings.harness',
			params: { name: 'opencode', deny_protected: true },
			label: 'Deny the protected paths on opencode',
			follow: { kind: 'answer' }
		};
		api.mockResolvedValue(answer({ error: 'opencode cannot ask', actions: [deny] }, 409));
		const input = one('planner-id') as HTMLInputElement;
		input.value = 'E-0016';
		input.dispatchEvent(new Event('input'));
		one('planner-plan')!.click();
		await settle();
		const run = () => one('action-button') as HTMLButtonElement;
		expect(text(run())).toBe(deny.label);
		const before = planned;
		for (const [status, more] of [
			[409, 0],
			[200, 1]
		]) {
			api.mockResolvedValue(answer(status === 200 ? { data: {} } : { error: 'no' }, status));
			run().click();
			await settle();
			expect(api.mock.calls.filter(([url]) => url === '/api/actions')).toHaveLength(more + 1);
			expect(planned).toBe(before + more);
		}

		// asked again, the old refusal goes at once, and the same one back is a button not yet run
		expect(one('action-passed')).not.toBeNull();
		let answered: (a: unknown) => void = () => {};
		api.mockReturnValue(new Promise((done) => (answered = done)));
		one('planner-plan')!.click();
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
		const input = one('planner-id') as HTMLInputElement;
		input.value = 'E-0016';
		input.dispatchEvent(new Event('input'));
		one('planner-plan')!.click();
		await settle();
		expect(text(one('planner-said'))).toBe(
			'refused: could not be started: the provider of harness command reads its key from UNSET_KEY, which is unset.'
		);
		// a notice that names no ID is drawn as it is, with no link
		expect(one('planner-said')!.querySelector('[data-testid="id-link"]')).toBeNull();
		const drawn = document.querySelector('[data-testid="refusal"]')!;
		expect(drawn.querySelector('[data-testid="refusal-reason"]')!.textContent).toBe(
			'flai keeps the name of the variable and never the key.'
		);
		expect(drawn.querySelector('[data-testid="refusal-why"]')!.getAttribute('href')).toContain(
			'#what-you-still-do-in-a-shell'
		);
		expect(drawn.querySelector('[data-testid="refusal-message"]')).toBeNull();

		api.mockResolvedValue(answer(running));
		one('planner-plan')!.click();
		await settle();
		expect(text(one('planner-said'))).toContain('planner started for E-0016');
		expect(document.querySelector('[data-testid="refusal"]')).toBeNull();
	});

	it('refuses an ID that is not an epic’s or a story’s without asking flai', async () => {
		await show(view());
		const input = one('planner-id') as HTMLInputElement;
		input.value = 'T-0838';
		input.dispatchEvent(new Event('input'));
		one('planner-plan')!.click();
		await settle();
		// of flai it asks only for the role's cost and use per day (ADR-0249)
		expect(api.mock.calls.filter(([url]) => !String(url).startsWith('/api/stats'))).toEqual([]);
		expect(text(one('planner-said'))).toBe(
			"T-0838 is not an epic's or a story's ID; give one such as E-0001 or S-0001"
		);
		expect(planned).toBe(0);
	});

	// S-0420: the panel is the role page for the planner, its form standing for Run
	it("is the planner's role page, with its form and none of the role page's Run", async () => {
		await show(view({ runs: [worked] }), '?tab=runs');
		expect(one('planner-run-now')).toBeNull();
		expect(one('planner-item')).toBeNull();
		expect(text(one('planner-run-item'))).toBe('S-0259');
		expect(one('planner-run-item')!.querySelector('a')!.getAttribute('href')).toBe('/items/S-0259');
		expect(one('planner-ask')).not.toBeNull();
	});
});
