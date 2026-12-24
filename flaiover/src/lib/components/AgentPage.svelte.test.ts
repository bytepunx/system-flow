// S-0947: the shared page of a strategic agent. Its header holds the agent's name, its state in a
// word (Off, Held, Running, or Idle) with what that means in a title, the operator's controls, and
// the intro; a failed reload shows under it. Its sections are tabs, kept in the address's ?tab=:
// Overview, the default, with the host action and the run under way; Runs, each costed with what the
// run carries; the tabs a page adds; Settings, only when the page has settings; and Activity, the
// paged log.
// S-0956: a page may leave out Runs and give its own Activity panel in place of the log, as the
// assistant's does with its runs.
// S-0963: given its gate, the page is on only while the agent's tile on the Agents page is: Off
// while its block is turned off there or its host action is off, saying which, with a link to the
// tile that turns it on. Once the host action's Turn on passes, the page is told to read its state
// again.
// S-0966: Runs lists a page of the past runs at a time, newest first, 25 unless the operator picks
// another size, which is kept for the session, with the runs' pager under them.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createRawSnippet, flushSync, mount, unmount, type Snippet } from 'svelte';
import { RUNS_PAGE_SIZE_KEY, type ActivityDocument, type ActivityPage } from '$lib/strategic';
import { agentGate, agentTiles } from '$lib/agents';
import type { AgentUse, SettingsView } from '$lib/settings';
import type { StrategicRun } from './AgentPage.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\w+)\]/, (_, k: string) => params[k] ?? '')
}));
const at = vi.hoisted(() => ({
	url: new URL('http://localhost/workflow/planner'),
	moved: () => {}
}));
// SvelteKit's page is reactive: the url is read again once a goto has changed it.
vi.mock('$app/state', async () => {
	const { createSubscriber } = await import('svelte/reactivity');
	const follows = createSubscriber((update) => {
		at.moved = update;
		return () => {};
	});
	return {
		page: {
			get url() {
				follows();
				return at.url;
			}
		}
	};
});
const goto = vi.hoisted(() =>
	vi.fn(async (to: string) => {
		at.url = new URL(to, at.url);
		at.moved();
	})
);
vi.mock('$app/navigation', () => ({ goto }));

import AgentPage from './AgentPage.svelte';

const settle = async () => {
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const answer = (body: unknown) => ({
	ok: true,
	status: 200,
	statusText: '',
	json: async () => body
});
const one = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const all = (id: string) => [...document.querySelectorAll<HTMLElement>(`[data-testid="${id}"]`)];
const text = (el: Element | null) => el!.textContent!.replace(/\s+/g, ' ').trim();
const snippet = (html: string): Snippet => createRawSnippet(() => ({ render: () => html }));
const before = (a: Node, b: Node) =>
	!!(a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING);
/** The panel of a tab a page adds. */
const plans = snippet('<p data-testid="the-plans">plans</p>');

const running: StrategicRun = {
	agent: 'planner',
	harness: 'claude-code',
	model: 'opus',
	command: 'claude',
	started: '2026-10-03T10:00:00Z'
};
const worked: StrategicRun = {
	agent: 'planner',
	command: 'claude',
	started: '2026-10-02T09:00:00Z',
	ended: '2026-10-02T09:30:00Z',
	outcome: 'worked',
	cost: { cost: 4.25, seconds: 600, estimated: false, count: 3 }
};
const failed: StrategicRun = {
	agent: 'planner',
	command: 'claude',
	started: '2026-10-01T08:00:00Z',
	ended: '2026-10-01T08:01:00Z',
	outcome: 'failed',
	why: 'the harness exited 1',
	cost: { cost: 0, seconds: 0, estimated: false, count: 0 }
};
const activity: ActivityDocument = {
	kind: 'planner',
	accrued_cost: 4.25,
	accrued_seconds: 600,
	tasks_completed: 21,
	last_run: '2026-10-02T09:30:00Z',
	path: 'wip/agents/planner.md',
	entries: [
		{
			at: '2026-10-02T09:20:00Z',
			summary: 'planned S-0444',
			items: ['S-0444'],
			seconds: 300,
			cost: 0.5,
			estimated: false
		}
	]
};
const PAGE: ActivityPage = { page: 1, size: 20, total: 21 };

/** The project's agents as the Agents page shows them, from settings.get's agents. */
const tilesOf = (agents: AgentUse[]) =>
	agentTiles({
		agent: { name: '', command: [], harnesses: {}, agents }
	} as unknown as SettingsView['host']);
const use = (key: string, over: Partial<AgentUse> = {}): AgentUse => ({
	key,
	harness: '',
	resolved: '',
	model: '',
	enabled: true,
	...over
});
const PLANNER = { name: 'planner', label: 'Planner' };

/** Past runs 1 to n, oldest first, each saying which it is in its why. */
const pastOf = (n: number): StrategicRun[] =>
	Array.from({ length: n }, (_, i) => ({
		agent: 'planner',
		command: 'claude',
		started: new Date(Date.UTC(2026, 8, 1, 0, i)).toISOString(),
		ended: new Date(Date.UTC(2026, 8, 1, 0, i, 30)).toISOString(),
		outcome: 'worked',
		why: `run ${i + 1}`
	}));
/** The whys of runs to down to from, newest first. */
const whys = (to: number, from: number) =>
	Array.from({ length: to - from + 1 }, (_, i) => `run ${to - i}`);

describe('the agent page (S-0947)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let asked: { page: number; size: number }[] = [];
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		asked = [];
		api.mockReset();
		goto.mockClear();
		document.body.innerHTML = '';
		sessionStorage.clear();
	});
	const show = async (address: string, over: Record<string, unknown> = {}) => {
		at.url = new URL(`http://localhost/workflow/planner${address}`);
		// settings.get says whether the settings host action is on, for a host action's Turn on
		const { settingsOn, ...props } = over;
		api.mockImplementation(async (url: string) =>
			url === '/api/settings'
				? answer({ here: settingsOn === true })
				: answer({ entries: [], running: true, from: 0, next: 0, size: 0 })
		);
		c = mount(AgentPage, {
			target: document.body,
			props: {
				kind: 'planner',
				title: 'Planner',
				action: 'plan',
				enabled: true,
				on: 'flai serve starts the planner when you ask.',
				activity,
				page: PAGE,
				onpage: (a: { page: number; size: number }) => asked.push(a),
				runs: [worked, failed],
				stream: () => ({ story: '', plan: true }),
				...props
			}
		});
		await settle();
	};

	describe('its header', () => {
		it('names the agent and holds the controls and the intro', async () => {
			await show('', {
				actions: snippet('<button data-testid="the-controls">Run now</button>'),
				intro: snippet('<span>Read from wip/agents/planner.md</span>')
			});
			const header = one('planner-header')!;
			expect(text(header.querySelector('h1'))).toBe('Planner');
			expect(header.contains(one('the-controls'))).toBe(true);
			expect(header.contains(one('planner-state'))).toBe(true);
			expect(text(one('planner-intro'))).toBe('Read from wip/agents/planner.md');
		});

		it('says Off while its block is off on the Agents page, though its host action is on', async () => {
			const tiles = tilesOf([
				use('planning.agent', { enabled: false, action: 'plan', action_on: true })
			]);
			await show('', { gate: agentGate(tiles, true, PLANNER), runs: [running] });
			expect(text(one('planner-state'))).toBe('Off');
			expect(one('planner-state')!.title).toBe('the Planner is turned off on the Agents page');
		});

		it('says Off while the host action is off', async () => {
			await show('', { enabled: false, held: true, runs: [running] });
			expect(text(one('planner-state'))).toBe('Off');
			expect(one('planner-state')!.title).toBe('the plan host action is off');
		});

		it('says Held while the operator holds it stopped', async () => {
			await show('', { held: true, runs: [running] });
			expect(text(one('planner-state'))).toBe('Held');
			expect(one('planner-state')!.title).toBe('the operator holds the planner stopped');
		});

		it('says Running while a run is under way', async () => {
			await show('', { runs: [running, worked] });
			expect(text(one('planner-state'))).toBe('Running');
			expect(one('planner-state')!.title).toContain('a planner has run since');
		});

		it('says "an" before a kind that starts with a vowel', async () => {
			await show('', { kind: 'assistant', runs: [running] });
			expect(one('assistant-state')!.title).toContain('an assistant has run since');
		});

		it('says Idle while the action is on and nothing runs', async () => {
			await show('');
			expect(text(one('planner-state'))).toBe('Idle');
			expect(one('planner-state')!.title).toBe(
				'the plan host action is on and no planner is running'
			);
		});

		it('shows a failed reload under the header, above the tabs', async () => {
			await show('', { error: 'flai serve did not answer' });
			const alert = document.querySelector<HTMLElement>('[role="alert"]')!;
			expect(text(alert)).toBe('flai serve did not answer');
			expect(before(one('planner-header')!, alert)).toBe(true);
			expect(before(alert, one('planner-tabs-list')!)).toBe(true);
		});

		it('shows no alert without an error', async () => {
			await show('');
			expect(document.querySelector('[role="alert"]')).toBeNull();
		});
	});

	describe('its tabs', () => {
		const labels = () => all('planner-tabs-list')[0].querySelectorAll('[role="tab"]');

		it('come in order, with Settings only when the page has settings', async () => {
			await show('');
			expect([...labels()].map((t) => t.textContent)).toEqual(['Overview', 'Runs', 'Activity']);
			if (c) unmount(c);
			document.body.innerHTML = '';
			await show('', {
				settings: snippet('<p data-testid="the-settings">planning</p>'),
				tabs: [{ id: 'plans', label: 'Plans', panel: plans }]
			});
			expect([...labels()].map((t) => t.textContent)).toEqual([
				'Overview',
				'Runs',
				'Plans',
				'Settings',
				'Activity'
			]);
		});

		it('show the Overview by default, without the controls', async () => {
			await show('', {
				runs: [running],
				actions: snippet('<button data-testid="the-controls">Run now</button>'),
				beforeActivity: snippet('<section data-testid="the-before">before</section>'),
				children: snippet('<section data-testid="the-after">after</section>')
			});
			const panel = one('planner-tabs-panel')!;
			expect(text(one('planner-action-on'))).toBe(
				'On: flai serve starts the planner when you ask.'
			);
			expect(panel.contains(one('planner-action'))).toBe(true);
			expect(panel.contains(one('planner-current'))).toBe(true);
			expect(text(one('planner-current'))).toContain('planner (claude-code, opus)');
			expect(panel.contains(one('the-before'))).toBe(true);
			expect(panel.contains(one('the-after'))).toBe(true);
			expect(panel.contains(one('the-controls'))).toBe(false);
			expect(one('planner-runs')).toBeNull();
			expect(one('planner-activity')).toBeNull();
		});

		it('say the host action is off and offer its Turn on, naming no command', async () => {
			await show('', { enabled: false, settingsOn: true });
			expect(text(one('planner-action-off'))).toBe(
				'Off: flai serve starts no planner for this project.'
			);
			const notice = one('planner-action')!.querySelector('[data-testid="host-action-notice"]')!;
			expect(notice.querySelector('code')!.textContent).toBe('plan');
			expect(notice.querySelector('[data-testid="action-button"]')!.textContent).toContain(
				'Turn on plan'
			);
			expect(text(one('planner-action'))).not.toContain('flai serve enable');
			expect(text(one('planner-current-none'))).toBe('No planner is running.');
		});

		it('have the page read its state again once the Turn on passes', async () => {
			const onactionon = vi.fn();
			await show('', { enabled: false, settingsOn: true, onactionon });
			const notice = one('planner-action')!.querySelector('[data-testid="host-action-notice"]')!;
			notice.querySelector<HTMLButtonElement>('[data-testid="action-button"]')!.click();
			await settle();
			expect(api.mock.calls.find(([url]) => url === '/api/actions')).toBeDefined();
			expect(onactionon).toHaveBeenCalledOnce();
		});

		it('say the host action is off and link the tile that turns it on, host action and all', async () => {
			await show('', { enabled: false });
			const on = one('planner-turn-on')!;
			expect(text(on)).toBe(
				'Turn the Planner on at its tile on the Agents page, which turns the plan host action on too.'
			);
			expect(on.querySelector('a')!.getAttribute('href')).toBe('/settings/agents#planner');
			expect(one('planner-block-off')).toBeNull();
			expect(one('planner-action-on')).toBeNull();
		});

		it('say the block is off on the Agents page while the host action is on, and link its tile', async () => {
			const tiles = tilesOf([
				use('planning.agent', { enabled: false, action: 'plan', action_on: true })
			]);
			await show('', { gate: agentGate(tiles, true, PLANNER) });
			expect(one('planner-action-off')).toBeNull();
			expect(text(one('planner-block-off'))).toBe(
				'Off: the Planner is turned off on the Agents page, so flai serve starts no planner for this project, though the plan host action is on.'
			);
			const on = one('planner-turn-on')!;
			expect(text(on)).toBe('Turn the Planner on at its tile on the Agents page.');
			expect(on.querySelector('a')!.getAttribute('href')).toBe('/settings/agents#planner');
			expect(one('planner-action-on')).toBeNull();
		});

		it('say both when the block and the host action are off', async () => {
			const tiles = tilesOf([use('planning.agent', { enabled: false, action: 'plan' })]);
			await show('', { gate: agentGate(tiles, true, PLANNER) });
			expect(text(one('planner-action-off'))).toBe(
				'Off: flai serve starts no planner for this project.'
			);
			expect(
				one('planner-action')!.querySelector('[data-testid="host-action-notice"]')
			).not.toBeNull();
			expect(text(one('planner-block-off'))).toBe(
				'The Planner is turned off on the Agents page too.'
			);
			expect(text(one('planner-turn-on'))).toContain('which turns the plan host action on too');
		});

		it('show no turn-on line while the agent is on', async () => {
			const tiles = tilesOf([use('planning.agent', { action: 'plan', action_on: true })]);
			await show('', { gate: agentGate(tiles, true, PLANNER) });
			expect(one('planner-turn-on')).toBeNull();
			expect(one('planner-action-on')).not.toBeNull();
		});

		it('show the runs table on ?tab=runs, each run costed with what it carries', async () => {
			await show('?tab=runs');
			expect(one('planner-action')).toBeNull();
			expect(all('planner-run')).toHaveLength(2);
			expect(all('planner-run-outcome').map(text)).toEqual(['worked', 'failed']);
			expect(all('planner-run-cost').map(text)).toEqual(['$4.25', '—']);
			expect(all('planner-run-why').map(text)).toEqual(['', 'the harness exited 1']);
		});

		it('show a tab the page adds', async () => {
			await show('?tab=plans', {
				tabs: [{ id: 'plans', label: 'Plans', panel: plans }]
			});
			expect(one('planner-tabs-panel')!.contains(one('the-plans'))).toBe(true);
			expect(one('planner-action')).toBeNull();
		});

		it('show the settings on ?tab=settings', async () => {
			await show('?tab=settings', {
				settings: snippet('<p data-testid="the-settings">planning</p>')
			});
			expect(one('planner-settings')!.contains(one('the-settings'))).toBe(true);
		});

		it('fall back to the Overview on ?tab=settings without settings', async () => {
			await show('?tab=settings');
			expect(one('planner-settings')).toBeNull();
			expect(one('planner-action')).not.toBeNull();
		});

		it('show the paged log on ?tab=activity and ask for the next page', async () => {
			await show('?tab=activity');
			expect(all('planner-entry-summary').map(text)).toEqual(['planned S-0444']);
			expect(text(one('planner-activities'))).toBe('21');
			one('planner-activity-next')!.click();
			expect(asked).toEqual([{ page: 2, size: 20 }]);
		});

		// S-0956: the assistant's page lists its runs as its Activity, so it leaves out Runs
		it('leave out Runs when the page asks, falling back to the Overview on ?tab=runs', async () => {
			await show('?tab=runs', {
				runsTab: false,
				tabs: [{ id: 'plans', label: 'Plans', panel: plans }]
			});
			expect([...labels()].map((t) => t.textContent)).toEqual(['Overview', 'Plans', 'Activity']);
			expect(one('planner-runs')).toBeNull();
			expect(one('planner-action')).not.toBeNull();
		});

		it("show the page's Activity panel on ?tab=activity in place of the log", async () => {
			await show('?tab=activity', {
				activityPanel: snippet('<section data-testid="the-runs">runs</section>')
			});
			expect(one('planner-tabs-panel')!.contains(one('the-runs'))).toBe(true);
			expect(one('planner-activity')).toBeNull();
			expect(one('planner-entries')).toBeNull();
		});

		it('select a clicked tab into the address', async () => {
			await show('');
			one('planner-tabs-tab-runs')!.click();
			await settle();
			expect(goto).toHaveBeenCalledOnce();
			expect(at.url.searchParams.get('tab')).toBe('runs');
			expect(one('planner-runs')).not.toBeNull();
		});
	});

	describe('its runs, a page at a time (S-0966)', () => {
		it('lists 25 newest first with the pager under them, and the rest on Next', async () => {
			await show('?tab=runs', { runs: pastOf(30) });
			expect(all('planner-run-why').map(text)).toEqual(whys(30, 6));
			expect(before(one('planner-runs-table')!, one('planner-runs-pager')!)).toBe(true);
			expect(text(one('planner-runs-count'))).toBe('Runs 1–25 of 30');
			expect((one('planner-runs-size') as HTMLSelectElement).value).toBe('25');
			one('planner-runs-next')!.click();
			flushSync();
			expect(all('planner-run-why').map(text)).toEqual(whys(5, 1));
			expect(text(one('planner-runs-count'))).toBe('Runs 26–30 of 30');
			expect(asked).toEqual([]);
		});

		it('lists 25 or fewer whole, without Previous or Next', async () => {
			await show('?tab=runs', { runs: pastOf(25) });
			expect(all('planner-run')).toHaveLength(25);
			expect(text(one('planner-runs-count'))).toBe('Runs 1–25 of 25');
			expect(one('planner-runs-prev')).toBeNull();
			expect(one('planner-runs-next')).toBeNull();
		});

		it('lists as many as the size picked, kept for the next agent page of the session', async () => {
			await show('?tab=runs', { runs: pastOf(30) });
			const select = one('planner-runs-size') as HTMLSelectElement;
			select.value = '10';
			select.dispatchEvent(new Event('change', { bubbles: true }));
			flushSync();
			expect(all('planner-run-why').map(text)).toEqual(whys(30, 21));
			expect(sessionStorage.getItem(RUNS_PAGE_SIZE_KEY)).toBe('10');
			if (c) unmount(c);
			document.body.innerHTML = '';
			await show('?tab=runs', { kind: 'orchestrator', runs: pastOf(30) });
			expect(all('orchestrator-run')).toHaveLength(10);
			expect((one('orchestrator-runs-size') as HTMLSelectElement).value).toBe('10');
			expect(text(one('orchestrator-runs-count'))).toBe('Runs 1–10 of 30');
		});

		it('says there are none without a pager', async () => {
			await show('?tab=runs', { runs: [] });
			expect(one('planner-runs-none')).not.toBeNull();
			expect(one('planner-runs-pager')).toBeNull();
		});
	});
});
