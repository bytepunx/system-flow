// S-0956: the assistant's page on the shared agent page: its tabs, Overview, Settings, Prompt, and
// Activity, in that order, and no Runs; the Overview with the assistant host action and the turn
// running now; the Activity tab paging its runs twenty at a time, newest first, with the activity
// log's pager; the Settings and Prompt tabs read-only, naming the command, while the settings host
// action is off; and a reload when flai serve says a run of the assistant started or ended.
// S-0963: its Overview says how it stands as its tile on the Agents page does, read from the same
// settings as its Settings tab, so that the two agree: Off while its block is turned off there or
// the assistant host action is off, saying which, with a link to its tile. Once the assistant host
// action's Turn on passes, it reads its runs and its settings again.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { RoleView } from '$lib/roles';
import type { AgentUse, SettingsView } from '$lib/settings';
import { ACTIVITY_PAGE_SIZE_KEY, RUNS_PAGE_SIZE_KEY, type RoleRun } from '$lib/strategic';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\w+)\]/g, (_, k: string) => params[k])
}));
const at = vi.hoisted(() => ({
	url: new URL('http://localhost/workflow/assistant'),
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
// what the page listens to, to deliver agent events to as flai serve would
const events = vi.hoisted(() => ({ agents: [] as ((id: string) => void)[] }));
vi.mock('$lib/events', () => ({
	follow: () => () => {},
	listen: (l: { agent?: (id: string) => void }) => {
		if (l.agent) events.agents.push(l.agent);
		return () => {};
	},
	debounced: (f: () => void) => Object.assign(() => f(), { stop: () => {} })
}));

import AssistantPage from './+page.svelte';

const ENABLE = 'flai serve enable settings';

const settle = async () => {
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const one = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const all = (id: string) => [...document.querySelectorAll<HTMLElement>(`[data-testid="${id}"]`)];
const text = (el: Element | null) => el!.textContent!.replace(/\s+/g, ' ').trim();
const answer = (status: number, body: unknown) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});

/** The newest turn of conversation c-n, n minutes after 10:00 on 2026-10-03, ended unless running. */
const turn = (n: number, more: Partial<RoleRun> = {}): RoleRun => ({
	role: 'assist',
	agent: `assistant-c-${n}`,
	harness: 'claude-code',
	model: 'claude-opus-5-5',
	command: 'claude',
	conversation: `c-${n}`,
	started: `2026-10-03T10:${String(n).padStart(2, '0')}:00Z`,
	ended: `2026-10-03T10:${String(n).padStart(2, '0')}:30Z`,
	outcome: 'worked',
	...more
});

const view = (o: { enabled?: boolean; running?: RoleRun[]; runs?: RoleRun[] } = {}): RoleView => ({
	role: {
		name: 'assistant',
		role: 'assist',
		path: 'design/workflows/roles/assistant.md',
		item: [],
		trigger: ['asked'],
		action: { name: 'assistant', enabled: o.enabled ?? true },
		indicator: null,
		run: o.running?.[0] ?? null,
		running: o.running ?? [],
		runs: o.runs ?? [],
		held: false
	},
	activity: {
		kind: 'assistant',
		accrued_cost: 0,
		accrued_seconds: 0,
		tasks_completed: 0,
		last_run: '',
		path: '',
		entries: []
	},
	activity_page: { page: 1, size: 20, total: 0 }
});

/**
 * settings.get's answer, here the settings host action on or off, the assistant's agent as an older
 * flai lists it unless use gives more.
 */
const settingsGet = (here: boolean, use: Partial<AgentUse> = {}): SettingsView => ({
	here,
	everywhere: false,
	enable: ENABLE,
	enable_everywhere: `${ENABLE} --all-projects`,
	host: {
		actions: [],
		import_roots: [],
		checks: { commands: [], timeout_minutes: 0 },
		default_agent: { harness: 'Claude Code (Default)', model: 'claude-opus-5-5' },
		agent: {
			name: '',
			command: [],
			harnesses: {},
			agents: [
				{
					key: 'assistant.agent',
					harness: 'Claude Code (Default)',
					resolved: 'Claude Code (Default)',
					model: 'claude-opus-5-5',
					enabled: true,
					...use
				}
			]
		},
		strategic: { editable: here, enable: ENABLE, settings: [] }
	}
});

const prompt = (editable: boolean) => ({
	path: 'design/workflows/roles/assistant.md',
	frontMatter: '---\ntitle: Assistant\n---\n',
	baseline: '\n# Assistant\n\nflai’s baseline.\n\n',
	additions: '## Project additions\n',
	hash: 'abc',
	editable,
	enable: ENABLE
});

/** Answers each of the page's reads; roles may be a status to answer /api/roles/assistant with. */
function backend(o: { roles?: RoleView | number; here?: boolean; use?: Partial<AgentUse> } = {}) {
	const here = o.here ?? true;
	api.mockImplementation(async (url: string) => {
		if (url.startsWith('/api/roles/assistant'))
			return typeof o.roles === 'number'
				? answer(o.roles, { error: 'the project runs no role named assistant' })
				: answer(200, o.roles ?? view());
		if (url === '/api/settings') return answer(200, settingsGet(here, o.use));
		if (url === '/api/assistant/prompt') return answer(200, prompt(here));
		if (url === '/api/docs/lint') return answer(200, { findings: [] });
		return answer(200, { entries: [], running: true, from: 0, next: 0, size: 0 });
	});
}
const reads = () =>
	api.mock.calls.filter(([url]) => String(url).startsWith('/api/roles/assistant')).length;

describe('the assistant’s page (S-0956)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		goto.mockClear();
		events.agents = [];
		sessionStorage.clear();
		document.body.innerHTML = '';
	});
	const show = async (address = '') => {
		at.url = new URL(`http://localhost/workflow/assistant${address}`);
		c = mount(AssistantPage, { target: document.body });
		await settle();
	};
	const tabs = () =>
		[...one('assistant-tabs-list')!.querySelectorAll('[role="tab"]')].map((t) => t.textContent);

	it('has Overview, Settings, Prompt, and Activity, in that order, and no Runs', async () => {
		backend();
		await show();
		expect(text(document.querySelector('h1'))).toBe('Assistant');
		expect(tabs()).toEqual(['Overview', 'Settings', 'Prompt', 'Activity']);
		expect(text(one('assistant-intro'))).toBe(
			"Read from what flai serve knows of the assistant's runs; its file is design/workflows/roles/assistant.md."
		);
	});

	describe('its Overview', () => {
		it('says the host action is on and no turn is running', async () => {
			backend();
			await show();
			expect(text(one('assistant-action-on'))).toBe(
				'On: flai serve runs a turn of the assistant for each message the operator sends, one at a time in each conversation.'
			);
			expect(text(one('assistant-current-none'))).toBe('No assistant is running.');
			expect(text(one('assistant-state'))).toBe('Idle');
		});

		it('names the assistant host action with its notice while it is off', async () => {
			backend({ roles: view({ enabled: false }) });
			await show();
			expect(text(one('assistant-action-off'))).not.toContain('flai serve enable');
			expect(text(one('host-action-notice'))).toContain(
				'assistant host action is off for this project'
			);
			expect(text(one('assistant-state'))).toBe('Off');
		});

		it('is Off, as its Settings tab says, while its block is off though the action is on', async () => {
			backend({ use: { enabled: false, action: 'assistant', action_on: true } });
			await show();
			expect(text(one('assistant-state'))).toBe('Off');
			expect(one('assistant-action-off')).toBeNull();
			expect(text(one('assistant-block-off'))).toContain(
				'the Assistant is turned off on the Agents page'
			);
			const link = one('assistant-turn-on')!.querySelector('a')!;
			expect(link.getAttribute('href')).toBe('/settings/agents#assistant');
			one('assistant-tabs-tab-settings')!.click();
			await settle();
			expect((one('assistant-settings-enabled') as HTMLInputElement).checked).toBe(false);
		});

		it('is Off, as its Settings tab says, while its tile says the action is off', async () => {
			// the role's own read says on; the tile's, from the settings, says off
			backend({ use: { action: 'assistant' } });
			await show();
			expect(text(one('assistant-state'))).toBe('Off');
			expect(text(one('assistant-action-off'))).not.toContain('flai serve enable');
			expect(text(one('host-action-notice'))).toContain(
				'assistant host action is off for this project'
			);
			expect(text(one('assistant-turn-on'))).toBe(
				'Turn the Assistant on at its tile on the Agents page, which turns the assistant host action on too.'
			);
		});

		it('reads its runs and its settings again once the Turn on passes', async () => {
			backend({ use: { action: 'assistant' } });
			await show();
			expect(text(one('assistant-state'))).toBe('Off');
			const settingsReads = () => api.mock.calls.filter(([url]) => url === '/api/settings').length;
			const [roles, settings] = [reads(), settingsReads()];
			backend({ use: { action: 'assistant', action_on: true } });
			one('assistant-action')!
				.querySelector<HTMLButtonElement>(
					'[data-testid="host-action-notice"] [data-testid="action-button"]'
				)!
				.click();
			await settle();
			expect(api.mock.calls.find(([url]) => url === '/api/actions')).toBeDefined();
			expect(reads()).toBe(roles + 1);
			expect(settingsReads()).toBe(settings + 1);
			expect(text(one('assistant-state'))).toBe('Idle');
		});

		it('is on, as its Settings tab says, while its block and the action are', async () => {
			backend({ use: { action: 'assistant', action_on: true } });
			await show();
			expect(text(one('assistant-state'))).toBe('Idle');
			expect(one('assistant-turn-on')).toBeNull();
		});

		it('shows the turn running now with its conversation and its stream', async () => {
			backend({
				roles: view({ running: [turn(9, { ended: undefined, outcome: undefined })] })
			});
			await show();
			expect(text(one('assistant-state'))).toBe('Running');
			expect(text(one('assistant-current-conversation'))).toBe('c-9');
			expect(text(one('assistant-current'))).toContain(
				'assistant-c-9 (claude-code, claude-opus-5-5)'
			);
			expect(one('agent-stream')).not.toBeNull();
			expect(api.mock.calls.map(([url]) => String(url))).toContain(
				'/api/agent-stream/assistant?role=assistant'
			);
		});
	});

	it('shows the assistant’s settings on its Settings tab', async () => {
		backend();
		await show('?tab=settings');
		const tab = one('assistant-settings-tab')!;
		expect(tab.contains(one('assistant-settings'))).toBe(true);
		expect(one('assistant-settings-readonly')).toBeNull();
		expect(one('assistant-settings-enabled')!.hasAttribute('disabled')).toBe(false);
	});

	it('shows the prompt editor on its Prompt tab', async () => {
		backend();
		await show('?tab=prompt');
		expect(one('assistant-prompt-tab')!.contains(one('prompt-editor'))).toBe(true);
		expect(text(one('prompt-editor-baseline'))).toContain('flai’s baseline.');
		expect(one('prompt-editor-off')).toBeNull();
	});

	describe('while the settings host action is off', () => {
		it('says the settings are read-only, with no command, and disables the switch', async () => {
			backend({ here: false });
			await show('?tab=settings');
			const off = one('assistant-settings-readonly')!;
			expect(text(off.querySelector('[data-testid="refusal-shell-only"]'))).toContain(
				'turned on only in a shell'
			);
			expect(text(off)).not.toContain(ENABLE);
			expect(one('assistant-settings-enabled')!.hasAttribute('disabled')).toBe(true);
		});

		it('says the prompt is read-only, with no command, and disables the editor', async () => {
			backend({ here: false });
			await show('?tab=prompt');
			const off = one('prompt-editor-off')!;
			expect(text(off.querySelector('[data-testid="refusal-shell-only"]'))).toContain(
				'turned on only in a shell'
			);
			expect(text(off)).not.toContain(ENABLE);
			expect(one('prompt-editor-additions')!.hasAttribute('disabled')).toBe(true);
		});
	});

	describe('its Activity tab', () => {
		/** 30 turns, one running, the newest. */
		const many = () =>
			view({
				running: [turn(30, { ended: undefined, outcome: undefined })],
				runs: Array.from({ length: 29 }, (_, i) => turn(i + 1))
			});
		const conversations = () => all('assistant-activity-conversation').map(text);
		const numbered = (from: number, to: number) =>
			Array.from({ length: from - to + 1 }, (_, i) => `c-${from - i}`);

		it('pages the runs twenty-five at a time, newest first, those running among them', async () => {
			backend({ roles: many() });
			await show('?tab=activity');
			expect(conversations()).toEqual(numbered(30, 6));
			expect(text(one('assistant-activity-count'))).toBe('Runs 1–25 of 30');
			expect(all('assistant-activity-outcome').map(text).slice(0, 2)).toEqual([
				'running',
				'worked'
			]);
			expect(one('assistant-activity-prev')!.hasAttribute('disabled')).toBe(true);
			one('assistant-activity-next')!.click();
			flushSync();
			expect(conversations()).toEqual(numbered(5, 1));
			expect(text(one('assistant-activity-count'))).toBe('Runs 26–30 of 30');
			expect(one('assistant-activity-next')!.hasAttribute('disabled')).toBe(true);
			one('assistant-activity-prev')!.click();
			flushSync();
			expect(conversations()).toEqual(numbered(30, 6));
		});

		it("picks the runs' page size, kept for the session apart from the activity log's, from the first page", async () => {
			backend({ roles: many() });
			await show('?tab=activity');
			one('assistant-activity-next')!.click();
			flushSync();
			const size = one('assistant-activity-size') as HTMLSelectElement;
			expect(Array.from(size.options, (o) => o.value)).toEqual(['10', '25', '50', '100']);
			size.value = '10';
			size.dispatchEvent(new Event('change', { bubbles: true }));
			flushSync();
			expect(conversations()).toEqual(numbered(30, 21));
			expect(text(one('assistant-activity-count'))).toBe('Runs 1–10 of 30');
			expect(sessionStorage.getItem(RUNS_PAGE_SIZE_KEY)).toBe('10');
			expect(sessionStorage.getItem(ACTIVITY_PAGE_SIZE_KEY)).toBeNull();
		});

		it("starts at the runs' page size kept for the session, not the activity log's", async () => {
			sessionStorage.setItem(ACTIVITY_PAGE_SIZE_KEY, '10');
			sessionStorage.setItem(RUNS_PAGE_SIZE_KEY, '50');
			backend({ roles: many() });
			await show('?tab=activity');
			expect(conversations()).toHaveLength(30);
			expect(text(one('assistant-activity-count'))).toBe('Runs 1–30 of 30');
			expect(one('assistant-activity-next')).toBeNull();
		});

		it('shows why a turn failed, and says when there are none', async () => {
			backend({
				roles: view({ runs: [turn(1, { outcome: 'failed', why: 'the harness exited 1' })] })
			});
			await show('?tab=activity');
			expect(all('assistant-activity-why').map(text)).toEqual(['the harness exited 1']);
			expect(text(one('assistant-activity-count'))).toBe('Run 1 of 1');
			if (c) unmount(c);
			document.body.innerHTML = '';
			backend();
			await show('?tab=activity');
			expect(one('assistant-activity-none')).not.toBeNull();
			expect(text(one('assistant-activity-count'))).toBe('No runs');
			expect(one('assistant-activity')).not.toBeNull();
			expect(one('assistant-entries')).toBeNull();
		});
	});

	it('reads the runs again when flai serve says a run of the assistant started or ended', async () => {
		backend();
		await show();
		expect(reads()).toBe(1);
		for (const f of events.agents) f('S-0001');
		await settle();
		expect(reads()).toBe(1);
		for (const f of events.agents) f('assistant');
		await settle();
		expect(reads()).toBe(2);
	});

	it('says so when flai does not report the assistant', async () => {
		backend({ roles: 404 });
		await show();
		expect(text(one('assistant-not-found'))).toBe('the project runs no role named assistant');
		expect(one('assistant-tabs-list')).toBeNull();
	});
});
