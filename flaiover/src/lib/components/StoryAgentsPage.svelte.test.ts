// S-0950: the story's agent's, the explorer's, and the verifier's pages on the shared agent page.
// The story agent's shows the run under way with its story, every run under way, and its runs with
// their story and state; a sub-agent's has a Stories tab, which lists the stories whose usage
// records its runs newest first (S-0958), or says none does yet, or that the flai on the host
// records no sub-agent use. The story agent's Settings show the restart limit in effect and its
// source, or that flai did not report it, and set the project's agent.auto_restarts, or unset it,
// through POST /api/settings, refusing a value that is not a whole number of 0 or more; a
// sub-agent's show its harness and model, as the story's agent when unset, with a link to the
// Agents settings page; and, while the settings host action is off, the control is disabled and a
// line names the command that turns it on. Activity is the paged log.
// S-0963: each is on only while its tile on the Agents page is, read from GET /api/settings on
// arrival and when system-flow.yaml changes: Off while its block is turned off there, a sub-agent's
// while the story agent's is too, saying which, with a link to the tile that turns it on.
// S-1036: a save refused for a host action draws Refusal, its Turn on a button or Upgrade flai for an
// older flai's refusal, and the settings host action off says it is turned on only in a shell; none
// shows a command.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action, RunState } from '$lib/actions';
import type { AgentUse } from '$lib/settings';
import type { StoryAgentRun, StoryAgentView, SubAgentStory, SubAgentView } from '$lib/storyagents';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));
const at = vi.hoisted(() => ({ url: new URL('http://localhost/agents/story-agent') }));
vi.mock('$app/state', () => ({
	page: {
		get url() {
			return at.url;
		}
	}
}));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
// a test that gives run an implementation runs it; the others run the real one
const run = vi.fn();
vi.mock('$lib/actions', async (actual) => {
	const real = await actual<typeof import('$lib/actions')>();
	return {
		...real,
		run: (...args: Parameters<typeof real.run>) =>
			run.getMockImplementation() ? run(...args) : real.run(...args)
	};
});
const events = vi.hoisted(() => ({ followed: [] as { kinds: string[]; f: () => void }[] }));
vi.mock('$lib/events', () => ({
	follow: (kinds: string[], f: () => void) => {
		const x = { kinds, f };
		events.followed.push(x);
		return () => events.followed.splice(events.followed.indexOf(x), 1);
	}
}));

import StoryAgentsPage from './StoryAgentsPage.svelte';

const settle = async () => {
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const one = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const all = (id: string) => [...document.querySelectorAll<HTMLElement>(`[data-testid="${id}"]`)];
const text = (el: Element | null) => el!.textContent!.replace(/\s+/g, ' ').trim();
/** Each ID link inside an element: its ID, where it leads, and the tab it opens in (S-1084). */
const leads = (el: Element) =>
	[...el.querySelectorAll<HTMLAnchorElement>('a[data-id]')].map((a) => [
		a.dataset.id,
		a.getAttribute('href'),
		a.getAttribute('target')
	]);
const STORY = ['S-0042', '/items/S-0042', '_blank'];
const labels = () => all('action-button').map((b) => b.textContent!.trim());
/** That an element says settings is turned on only in a shell, with Why, and names no command. */
function shellOnly(el: Element) {
	const line = el.querySelector('[data-testid="refusal-shell-only"]');
	expect(line, 'the shell-only line').not.toBeNull();
	expect(text(line)).toContain(
		'The settings host action is turned on only in a shell on the host.'
	);
	expect(line!.querySelector('[data-testid="refusal-why"]')).not.toBeNull();
	expect(el.textContent).not.toContain('flai serve enable');
}
const tabs = (kind: string) =>
	[...one(`${kind}-tabs-list`)!.querySelectorAll('[role="tab"]')].map((t) => t.textContent);

const NONE = { cost: 0, seconds: 0, estimated: false, count: 0 };
/** One of settings.get's agents: on, gated by no host action unless over says so. */
const use = (key: string, over: Partial<AgentUse> = {}): AgentUse => ({
	key,
	harness: '',
	resolved: '',
	model: '',
	enabled: true,
	...over
});
/** settings.get's agents with the story's agent and its sub-agents on, the agent action on. */
const ALL_ON = [
	use('agent', { action: 'agent', action_on: true }),
	use('agent.roles.explore'),
	use('agent.roles.verify')
];
const working: StoryAgentRun = {
	story: 'S-0950',
	agent: 'agent-S-0950',
	harness: 'claude-code',
	model: 'claude-opus-5-5',
	command: 'claude',
	started: '2026-12-11T21:42:00Z',
	state: 'working',
	cost: NONE
};
const waiting: StoryAgentRun = {
	story: 'S-0949',
	agent: 'agent-S-0949',
	command: 'claude',
	started: '2026-12-11T21:00:00Z',
	state: 'waiting',
	state_why: 'waits on TH-1465',
	cost: NONE
};
const worked: StoryAgentRun = {
	story: 'S-0943',
	agent: 'agent-S-0943',
	command: 'claude',
	started: '2026-12-11T18:00:00Z',
	ended: '2026-12-11T19:00:00Z',
	outcome: 'worked',
	state: 'worked',
	cost: NONE
};

const storyAgent = (over: Partial<StoryAgentView> = {}): StoryAgentView => ({
	name: 'story-agent',
	title: 'Story agent',
	settings_action: { enabled: true, command: 'flai serve enable settings' },
	agent_action: { enabled: true, action: 'agent' },
	activity: {
		kind: 'story-agent',
		accrued_cost: 0,
		accrued_seconds: 3600,
		tasks_completed: 1,
		last_run: '2026-12-11T21:42:00Z',
		path: '',
		entries: [
			{
				at: '2026-12-11T21:42:00Z',
				summary: 'S-0950: started',
				items: ['S-0950'],
				seconds: 0,
				cost: 0,
				estimated: false
			}
		]
	},
	activity_page: { page: 1, size: 20, total: 25 },
	runs: [working, waiting, worked],
	settings: {
		auto_restarts: { limit: 3, source: 'project' },
		agent: { harness: 'claude-code', model: 'claude-opus-5-5' }
	},
	...over
});

const subAgent = (
	name: SubAgentView['name'] = 'explorer',
	over: Partial<SubAgentView> = {}
): SubAgentView => ({
	name,
	title: name === 'explorer' ? 'Explorer' : 'Verifier',
	settings_action: { enabled: true, command: 'flai serve enable settings' },
	agent_action: { enabled: true, action: 'agent' },
	activity: {
		kind: name,
		accrued_cost: 0,
		accrued_seconds: 0,
		tasks_completed: 0,
		last_run: '',
		path: '',
		entries: []
	},
	activity_page: { page: 1, size: 20, total: 0 },
	role: name === 'explorer' ? 'explore' : 'verify',
	settings: { harness: null, model: null, page: '/settings/agents' },
	stories: [],
	recorded: false,
	...over
});

describe('the story agents’ pages (S-0950)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let asked: { page: number; size: number }[] = [];
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		asked = [];
		saveAnswer = { status: 200, body: { commit: 'abc1234def' } };
		agents = ALL_ON;
		api.mockReset();
		run.mockReset();
		events.followed.length = 0;
		document.body.innerHTML = '';
	});
	/** What POST /api/settings answers, and every body sent to it. */
	let saveAnswer: { status: number; body: unknown } = {
		status: 200,
		body: { commit: 'abc1234def' }
	};
	/** What GET /api/settings answers as the project's agents. */
	let agents: AgentUse[] = ALL_ON;
	let sent: unknown[] = [];
	let saved = 0;
	const show = async (view: StoryAgentView | SubAgentView, tab = '') => {
		at.url = new URL(`http://localhost/agents/${view.name}${tab ? `?tab=${tab}` : ''}`);
		sent = [];
		saved = 0;
		api.mockImplementation(async (url: string, init?: RequestInit) => {
			if (url === '/api/settings' && !init?.method) {
				const host = { agent: { name: '', command: [], harnesses: {}, agents } };
				return { ok: true, status: 200, statusText: '', json: async () => ({ host }) };
			}
			if (url === '/api/settings') {
				sent.push(JSON.parse(String(init?.body)));
				const { status, body } = saveAnswer;
				return { ok: status < 400, status, statusText: '', json: async () => body };
			}
			if (url === '/api/host')
				return {
					ok: true,
					status: 200,
					statusText: '',
					json: async () => ({ host_enabled: true })
				};
			return {
				ok: true,
				status: 200,
				statusText: '',
				json: async () => ({ entries: [], running: true, from: 0, next: 0, size: 0 })
			};
		});
		c = mount(StoryAgentsPage, {
			target: document.body,
			props: {
				view,
				onpage: (a: { page: number; size: number }) => asked.push(a),
				onsaved: () => saved++
			}
		});
		await settle();
	};
	const restarts = (limit: number, source: 'project' | 'host' | 'default') =>
		storyAgent({
			settings: {
				auto_restarts: { limit, source },
				agent: { harness: 'claude-code', model: 'claude-opus-5-5' }
			}
		});
	const type = (value: string) => {
		const input = one('story-agent-auto-restarts-input') as HTMLInputElement;
		input.value = value;
		input.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
	};

	describe('the story agent’s', () => {
		it('has Overview, Runs, Settings, and Activity', async () => {
			await show(storyAgent());
			expect(text(one('story-agent-header')!.querySelector('h1'))).toBe('Story agent');
			expect(tabs('story-agent')).toEqual(['Overview', 'Runs', 'Settings', 'Activity']);
		});

		it('says what starts it, and is Running while a run is under way', async () => {
			await show(storyAgent());
			expect(text(one('story-agent-state'))).toBe('Running');
			expect(text(one('story-agent-action-on'))).toContain(
				"flai serve starts a story's agent when its story enters ready, while the agent host action is on"
			);
		});

		it('is Off, with Turn on for the agent host action, while it is off', async () => {
			agents = [use('agent', { action: 'agent' })];
			await show(storyAgent({ agent_action: { enabled: false, action: 'agent' } }));
			expect(text(one('story-agent-state'))).toBe('Off');
			expect(text(one('story-agent-action-off'))).not.toContain('flai serve enable');
			expect(text(one('host-action-notice'))).toContain(
				'agent host action is off for this project'
			);
		});

		it('is Off, as its tile is, while its block is off on the Agents page', async () => {
			agents = [use('agent', { enabled: false, action: 'agent', action_on: true })];
			await show(storyAgent());
			expect(text(one('story-agent-state'))).toBe('Off');
			expect(one('story-agent-action-off')).toBeNull();
			expect(text(one('story-agent-block-off'))).toContain(
				'the Story agent is turned off on the Agents page'
			);
			const link = one('story-agent-turn-on')!.querySelector('a')!;
			expect(link.getAttribute('href')).toBe('/settings/agents#story-agent');
		});

		it('is Off, as its tile is, while its tile says the agent host action is off', async () => {
			agents = [use('agent', { action: 'agent' })];
			await show(storyAgent());
			expect(text(one('story-agent-state'))).toBe('Off');
			expect(text(one('story-agent-action-off'))).not.toContain('flai serve enable');
			expect(text(one('host-action-notice'))).toContain(
				'agent host action is off for this project'
			);
			expect(text(one('story-agent-turn-on'))).toBe(
				'Turn the Story agent on at its tile on the Agents page, which turns the agent host action on too.'
			);
		});

		it('reads the tiles again and asks the view again once the Turn on passes', async () => {
			at.url = new URL('http://localhost/agents/story-agent');
			agents = [use('agent', { action: 'agent' })];
			api.mockImplementation(async (url: string) => {
				const body =
					url === '/api/settings'
						? { here: true, host: { agent: { name: '', command: [], harnesses: {}, agents } } }
						: { entries: [], running: true, from: 0, next: 0, size: 0 };
				return { ok: true, status: 200, statusText: '', json: async () => body };
			});
			const onchanged = vi.fn();
			c = mount(StoryAgentsPage, {
				target: document.body,
				props: { view: storyAgent({ runs: [worked] }), onpage: () => {}, onchanged }
			});
			await settle();
			expect(text(one('story-agent-state'))).toBe('Off');
			agents = ALL_ON;
			one('story-agent-action')!
				.querySelector<HTMLButtonElement>(
					'[data-testid="host-action-notice"] [data-testid="action-button"]'
				)!
				.click();
			await settle();
			expect(api.mock.calls.find(([url]) => url === '/api/actions')).toBeDefined();
			expect(onchanged).toHaveBeenCalledOnce();
			expect(text(one('story-agent-state'))).toBe('Idle');
		});

		it('reads the tiles again when system-flow.yaml changes', async () => {
			agents = [use('agent', { enabled: false, action: 'agent', action_on: true })];
			await show(storyAgent({ runs: [worked] }));
			expect(text(one('story-agent-state'))).toBe('Off');
			agents = ALL_ON;
			for (const x of events.followed) if (x.kinds.includes('project')) x.f();
			await settle();
			expect(text(one('story-agent-state'))).toBe('Idle');
		});

		it('says what the host action says while the tiles cannot be read', async () => {
			at.url = new URL('http://localhost/agents/story-agent');
			api.mockResolvedValue({
				ok: false,
				status: 502,
				statusText: '',
				json: async () => ({ error: 'flai is away' })
			});
			c = mount(StoryAgentsPage, {
				target: document.body,
				props: { view: storyAgent({ runs: [worked] }), onpage: () => {} }
			});
			await settle();
			expect(text(one('story-agent-state'))).toBe('Idle');
		});

		it('shows the newest run under way with its story, and its stream', async () => {
			await show(storyAgent());
			const link = one('story-agent-current-story')!.querySelector('a')!;
			expect(link.textContent).toBe('S-0950');
			expect(link.getAttribute('href')).toBe('/items/S-0950');
			expect(api.mock.calls.some(([url]) => String(url).includes('S-0950'))).toBe(true);
		});

		it('lists every run under way with its story, state, and start', async () => {
			await show(storyAgent());
			const rows = all('story-agent-underway-run');
			expect(rows.map((r) => r.querySelector('a')!.textContent)).toEqual(['S-0950', 'S-0949']);
			expect(text(rows[1])).toContain('waiting');
			expect(text(rows[1])).toContain('waits on TH-1465');
		});

		it('says no story’s agent is running when none is', async () => {
			await show(storyAgent({ runs: [worked] }));
			expect(one('story-agent-underway-run')).toBeNull();
			expect(text(one('story-agent-underway-none'))).toBe("No story's agent is running.");
			expect(text(one('story-agent-state'))).toBe('Idle');
		});

		it('lists the runs with their story and state', async () => {
			await show(storyAgent(), 'runs');
			const stories = all('story-agent-run-story').map((s) => text(s));
			expect(stories).toEqual(['S-0950', 'S-0949', 'S-0943']);
			expect(all('story-agent-run-state').map((s) => text(s))).toEqual([
				'working',
				'waiting',
				'worked'
			]);
			expect(all('story-agent-run-story')[2].querySelector('a')!.getAttribute('href')).toBe(
				'/items/S-0943'
			);
		});

		it('shows the limit from this project’s manifest, the help, and the default agent', async () => {
			await show(storyAgent(), 'settings');
			expect(text(one('story-agent-auto-restarts'))).toBe('3');
			expect(text(one('story-agent-auto-restarts-source'))).toBe("this project's manifest");
			const help = text(one('story-agent-auto-restarts-help'));
			expect(help).toContain('0 turns restarts off');
			expect(help).toContain("This project's value in system-flow.yaml wins over the host's");
			expect(help).toContain('flai manifest set agent.auto_restarts=<n>');
			expect(help).not.toContain('host API');
			expect(text(one('story-agent-harness'))).toBe('claude-code');
			expect(text(one('story-agent-model'))).toBe('claude-opus-5-5');
			expect((one('story-agent-auto-restarts-input') as HTMLInputElement).value).toBe('3');
			expect(one('story-agent-auto-restarts-unset')).not.toBeNull();
			expect(one('story-agent-settings-off')).toBeNull();
		});

		it('shows the limit from the host’s fallback, naming its command, with no unset', async () => {
			await show(restarts(5, 'host'), 'settings');
			expect(text(one('story-agent-auto-restarts'))).toBe('5');
			expect(text(one('story-agent-auto-restarts-source'))).toBe("the host's fallback");
			expect(text(one('story-agent-auto-restarts-effect'))).toBe(
				"5, from the host's fallback (flai serve agent set --auto-restarts)"
			);
			expect(one('story-agent-auto-restarts-unset')).toBeNull();
		});

		it('shows the limit from flai’s default, with no unset', async () => {
			await show(restarts(2, 'default'), 'settings');
			expect(text(one('story-agent-auto-restarts-effect'))).toBe("2, from flai's default");
			expect(one('story-agent-auto-restarts-unset')).toBeNull();
		});

		it('saves the project’s limit through settings.manifest, and asks the view again', async () => {
			await show(restarts(2, 'default'), 'settings');
			type('0');
			one('story-agent-auto-restarts-save')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'manifest', set: { 'agent.auto_restarts': 0 } }]);
			const post = api.mock.calls.find(([url, init]) => url === '/api/settings' && init?.method)!;
			expect(post[1]).toMatchObject({ method: 'POST' });
			expect(text(one('story-agent-auto-restarts-said'))).toBe('saved in abc1234');
			expect(saved).toBe(1);
		});

		it('unsets the project’s limit to use the host’s', async () => {
			await show(storyAgent(), 'settings');
			one('story-agent-auto-restarts-unset')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'manifest', unset: ['agent.auto_restarts'] }]);
			expect(saved).toBe(1);
		});

		it('says it is saving while the write is pending', async () => {
			await show(storyAgent(), 'settings');
			let finish: (r: unknown) => void = () => {};
			api.mockImplementation(() => new Promise((r) => (finish = r)));
			one('story-agent-auto-restarts-save')!.click();
			await settle();
			expect(one('story-agent-auto-restarts-pending')).not.toBeNull();
			expect((one('story-agent-auto-restarts-input') as HTMLInputElement).disabled).toBe(true);
			finish({ ok: true, status: 200, statusText: '', json: async () => ({}) });
			await settle();
			expect(one('story-agent-auto-restarts-pending')).toBeNull();
			expect(text(one('story-agent-auto-restarts-said'))).toBe('saved');
		});

		it('refuses a negative, fractional, or empty value without sending it', async () => {
			await show(storyAgent(), 'settings');
			for (const value of ['-1', '1.5', '']) {
				type(value);
				one('story-agent-auto-restarts-save')!.click();
				await settle();
				expect(text(one('story-agent-auto-restarts-said'))).toBe(
					'Not saved: give a whole number of 0 or more.'
				);
			}
			expect(sent).toEqual([]);
			expect(saved).toBe(0);
		});

		it('says why flai refused for settings, turned on only in a shell, with no command', async () => {
			saveAnswer = {
				status: 403,
				body: {
					error:
						'the settings host action is off. On the host, in the project, run: flai serve enable settings',
					enable: 'flai serve enable settings'
				}
			};
			await show(storyAgent(), 'settings');
			one('story-agent-auto-restarts-save')!.click();
			await settle();
			const said = one('story-agent-auto-restarts-said')!;
			expect(said.querySelector('[role="alert"]')).not.toBeNull();
			expect(text(said.querySelector('[data-testid="refusal-message"]'))).toBe(
				'the settings host action is off.'
			);
			shellOnly(said);
			expect(labels()).toEqual([]);
			expect(saved).toBe(0);
		});

		describe('a save refused for a host action (S-1036)', () => {
			const OFF =
				'the host action "orchestrate" is not enabled for this project. On the host, in the project, run: flai serve enable orchestrate';
			const turnOn: Action = {
				method: 'settings.action',
				params: { action: 'orchestrate', on: true },
				label: 'Turn on orchestrate',
				follow: { kind: 'answer' },
				host_action: 'settings',
				enabled: true
			};

			it('draws its Turn on as a button, and asks the view again once it passes', async () => {
				run.mockImplementation((_a: Action, f: (s: RunState) => void) => {
					f({ state: 'passed', detail: 'turned on' });
					return () => {};
				});
				saveAnswer = {
					status: 403,
					body: { error: OFF, action: 'orchestrate', actions: [turnOn] }
				};
				await show(storyAgent(), 'settings');
				one('story-agent-auto-restarts-save')!.click();
				await settle();
				const said = one('story-agent-auto-restarts-said')!;
				expect(text(said.querySelector('[data-testid="refusal-message"]'))).toBe(
					'the host action "orchestrate" is not enabled for this project.'
				);
				expect(labels()).toEqual(['Turn on orchestrate']);
				expect(document.body.textContent).not.toContain('flai serve enable');
				one('action-button')!.click();
				await settle();
				expect(run).toHaveBeenCalledTimes(1);
				expect(saved).toBe(1);
				expect(one('story-agent-auto-restarts-said')).toBeNull();
			});

			it("offers Upgrade flai for an older flai's refusal with only the command", async () => {
				saveAnswer = { status: 403, body: { error: OFF, enable: 'flai serve enable orchestrate' } };
				await show(storyAgent(), 'settings');
				one('story-agent-auto-restarts-save')!.click();
				await settle();
				const said = one('story-agent-auto-restarts-said')!;
				expect(said.querySelector('[data-testid="refusal-upgrade"]')).not.toBeNull();
				expect(labels()).toEqual(['Upgrade flai']);
				expect(document.body.textContent).not.toContain('flai serve enable');
			});
		});

		it('says each reason flai refused the value for', async () => {
			saveAnswer = {
				status: 400,
				body: { refused: [{ field: 'agent.auto_restarts', reason: 'is not a whole number' }] }
			};
			await show(storyAgent(), 'settings');
			one('story-agent-auto-restarts-save')!.click();
			await settle();
			expect(text(one('story-agent-auto-restarts-said'))).toBe('Not saved: is not a whole number');
		});

		it('says flai did not report the limit, naming the command, and names no default agent', async () => {
			await show(storyAgent({ settings: { auto_restarts: null, agent: null } }), 'settings');
			const unreported = text(one('story-agent-auto-restarts-unreported'));
			expect(unreported).toContain('flai did not report it');
			expect(unreported).toContain('flai manifest set agent.auto_restarts=<n>');
			expect(one('story-agent-auto-restarts-input')).toBeNull();
			expect(text(one('story-agent-agent-none'))).toContain('system-flow.yaml names none');
		});

		it('says every change needs the settings host action while it is off, turned on only in a shell', async () => {
			await show(
				storyAgent({ settings_action: { enabled: false, command: 'flai serve enable settings' } }),
				'settings'
			);
			const off = text(one('story-agent-settings-off'));
			expect(off).toContain('needs the settings host action, which is off');
			shellOnly(one('story-agent-settings-off')!);
			expect(labels()).toEqual([]);
			for (const id of ['input', 'save', 'unset'])
				expect((one(`story-agent-auto-restarts-${id}`) as HTMLButtonElement).disabled).toBe(true);
			one('story-agent-auto-restarts-unset')!.click();
			await settle();
			expect(sent).toEqual([]);
		});

		it('pages its activity through onpage', async () => {
			await show(storyAgent(), 'activity');
			// no document holds a story agent's log, so the heading names no path
			expect(one('story-agent-activity')!.querySelector('h2 code')).toBeNull();
			expect(text(one('story-agent-activity-count'))).toBe('Entries 1–20 of 25');
			one('story-agent-activity-next')!.click();
			expect(asked).toEqual([{ page: 2, size: 20 }]);
		});
	});

	describe.each(['explorer', 'verifier'] as const)('the %s’s', (name) => {
		it('has Overview, Runs, Stories, Settings, and Activity, and says what starts it', async () => {
			await show(subAgent(name));
			expect(tabs(name)).toEqual(['Overview', 'Runs', 'Stories', 'Settings', 'Activity']);
			expect(text(one(`${name}-action-on`))).toContain(
				`The story's agent starts the ${name} as a sub-agent`
			);
			expect(text(one(`${name}-state`))).toBe('Idle');
			expect(one(`${name}-underway`)).toBeNull();
		});

		it('is Off while its own block is off on the Agents page, linking its tile', async () => {
			const key = name === 'explorer' ? 'agent.roles.explore' : 'agent.roles.verify';
			agents = ALL_ON.map((u) => (u.key === key ? { ...u, enabled: false } : u));
			await show(subAgent(name));
			expect(text(one(`${name}-state`))).toBe('Off');
			expect(one(`${name}-action-off`)).toBeNull();
			const link = one(`${name}-turn-on`)!.querySelector('a')!;
			expect(link.getAttribute('href')).toBe(`/settings/agents#${name}`);
		});

		it('is Off while the story agent’s block is off, linking the story agent’s tile', async () => {
			agents = ALL_ON.map((u) => (u.key === 'agent' ? { ...u, enabled: false } : u));
			await show(subAgent(name));
			expect(text(one(`${name}-state`))).toBe('Off');
			expect(text(one(`${name}-block-off`))).toContain(
				'the Story agent is turned off on the Agents page'
			);
			const link = one(`${name}-turn-on`)!.querySelector('a')!;
			expect(link.getAttribute('href')).toBe('/settings/agents#story-agent');
		});

		it('says the flai on the host records no sub-agent use, and upgrading brings it', async () => {
			await show(subAgent(name), 'stories');
			const said = text(one(`${name}-stories-unrecorded`));
			expect(said).toContain('The flai on the host records no sub-agent use');
			expect(said).toContain('Upgrading flai on the host brings it');
			expect(one(`${name}-stories-none`)).toBeNull();
			expect(one(`${name}-story`)).toBeNull();
		});

		it('says no story’s usage records it yet when flai answers none', async () => {
			await show(subAgent(name, { recorded: true, stories: [] }), 'stories');
			const said = text(one(`${name}-stories-none`));
			expect(said).toContain(`No story's usage records the ${name} yet`);
			expect(said).toContain(
				"A story's usage is measured when flai serve measures its agents' logs"
			);
			expect(one(`${name}-stories-unrecorded`)).toBeNull();
			expect(one(`${name}-story`)).toBeNull();
		});

		it('lists the stories whose usage records it, newest first, linking each', async () => {
			const used = (id: string, last: string, more: Partial<SubAgentStory> = {}) => ({
				id,
				title: `Story ${id}`,
				status: 'done',
				runs: 2,
				calls: 18,
				cost: 0.42,
				last,
				...more
			});
			await show(
				subAgent(name, {
					recorded: true,
					stories: [
						used('S-0958', '2026-12-12T15:30:00Z', {
							status: 'in-progress',
							runs: 4,
							cost: 1.5
						}),
						used('S-0950', '2026-12-11T20:00:00Z'),
						used('S-0930', '')
					]
				}),
				'stories'
			);
			expect(all(`${name}-story`).map((s) => s.querySelector('a')!.getAttribute('href'))).toEqual([
				'/items/S-0958',
				'/items/S-0950',
				'/items/S-0930'
			]);
			const cells = (id: string) => all(`${name}-story-${id}`).map(text);
			expect(cells('title')).toEqual(['Story S-0958', 'Story S-0950', 'Story S-0930']);
			expect(cells('status')).toEqual(['in-progress', 'done', 'done']);
			expect(cells('runs')).toEqual(['4', '2', '2']);
			expect(cells('calls')).toEqual(['18', '18', '18']);
			expect(cells('cost')).toEqual(['$1.50', '$0.420', '$0.420']);
			// shown in the browser's zone, which the tests set to America/New_York
			expect(cells('last')).toEqual(['2026-12-12 10:30 EST', '2026-12-11 15:00 EST', '—']);
			expect(one(`${name}-stories-none`)).toBeNull();
			expect(one(`${name}-stories-unrecorded`)).toBeNull();
		});

		it('shows the role’s harness and model, as the story’s agent when unset, linking the Agents settings page', async () => {
			await show(subAgent(name), 'settings');
			expect(text(one(`${name}-role`))).toBe(name === 'explorer' ? 'explore' : 'verify');
			expect(text(one(`${name}-harness`))).toBe("as the story's agent");
			expect(text(one(`${name}-model`))).toBe("as the story's agent");
			const link = one(`${name}-settings`)!.querySelector('a[href="/settings/agents"]');
			expect(link!.textContent).toBe('Agents settings page');
		});

		it('shows the harness and model its role sets', async () => {
			await show(
				subAgent(name, {
					settings: { harness: 'opencode', model: 'haiku', page: '/settings/agents' }
				}),
				'settings'
			);
			expect(text(one(`${name}-harness`))).toBe('opencode');
			expect(text(one(`${name}-model`))).toBe('haiku');
		});

		it('says settings is turned on only in a shell while it is off, naming no command', async () => {
			await show(
				subAgent(name, {
					settings_action: { enabled: false, command: 'flai serve enable settings' }
				}),
				'settings'
			);
			expect(text(one(`${name}-settings-off`))).toContain('needs the settings host action');
			shellOnly(one(`${name}-settings-off`)!);
		});

		it('says it has logged nothing', async () => {
			await show(subAgent(name), 'activity');
			expect(one(`${name}-entries-none`)).not.toBeNull();
			expect(text(one(`${name}-activity-count`))).toBe('No entries');
		});
	});

	describe('the IDs a save names (S-1084)', () => {
		const SAID = 'story-agent-auto-restarts-said';
		const save = async () => {
			one('story-agent-auto-restarts-save')!.click();
			await settle();
		};

		it('links them in each reason flai refused the value for, in a new tab', async () => {
			saveAnswer = {
				status: 400,
				body: { refused: [{ reason: 'S-0042 holds it' }, { reason: 'is not a whole number' }] }
			};
			await show(storyAgent(), 'settings');
			await save();
			expect(one(SAID)!.textContent).toBe('Not saved: S-0042 holds it; is not a whole number');
			expect(leads(one(SAID)!)).toEqual([STORY]);
		});

		it('links them in a refusal with only an error, and in why flai could not be reached', async () => {
			saveAnswer = { status: 409, body: { error: 'S-0042 is writing system-flow.yaml' } };
			await show(storyAgent(), 'settings');
			await save();
			expect(leads(one(SAID)!)).toEqual([STORY]);
			api.mockRejectedValue(new Error('no answer while S-0042 deploys'));
			await save();
			expect(one(SAID)!.textContent).toBe('no answer while S-0042 deploys');
			expect(leads(one(SAID)!)).toEqual([STORY]);
		});

		it('reads a save that passed as before, with no link', async () => {
			await show(storyAgent(), 'settings');
			await save();
			expect(one(SAID)!.textContent).toBe('saved in abc1234');
			expect(one(SAID)!.querySelector('a')).toBeNull();
		});
	});
});
