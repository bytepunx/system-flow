// S-0950: /agents/<name> loads /api/agents/<name> a page of its log at a time, first at the size
// kept for the session, and shows the story agent's, the explorer's, or the verifier's page; an
// unknown name is a 404 naming the pages there are. The story agent's loads again when flai serve
// says an agent started or ended, when an item or a thread changes, and every 15 seconds while a
// run is under way; every page loads again when system-flow.yaml changes, and the story agent's
// once a setting is saved from it. A reload that fails says so above what was last shown; a first
// load that fails says so under the page's heading.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { isHttpError } from '@sveltejs/kit';
import { ACTIVITY_PAGE_SIZE_KEY } from '$lib/strategic';
import type { StoryAgentName, StoryAgentView, SubAgentView } from '$lib/storyagents';
import type { Change, ChangeKind } from '$lib/changes';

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
// what the page follows, to deliver change and agent events to as flai serve would
const events = vi.hoisted(() => ({
	followed: [] as { kinds: string[]; f: (changes: Change[]) => void }[],
	agents: [] as ((id: string) => void)[]
}));
vi.mock('$lib/events', () => ({
	follow: (kinds: string[], f: (changes: Change[]) => void) => {
		const x = { kinds, f };
		events.followed.push(x);
		return () => events.followed.splice(events.followed.indexOf(x), 1);
	},
	listen: (l: { agent?: (id: string) => void }) => {
		const agent = l.agent;
		if (agent) events.agents.push(agent);
		return () => {
			if (agent) events.agents.splice(events.agents.indexOf(agent), 1);
		};
	},
	debounced: (f: () => void) => Object.assign(() => f(), { stop: () => {} })
}));

import AgentsPage from './+page.svelte';
import { load } from './+page';

const settle = async () => {
	for (let i = 0; i < 8; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const q = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const answer = (status: number, body: unknown) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});
const changed = (path: string, kind: ChangeKind) => {
	for (const x of [...events.followed]) if (x.kinds.includes(kind)) x.f([{ path, kind }]);
};
const loaded = (agent: string) =>
	(load as (e: { params: { agent: string } }) => { agent: StoryAgentName })({ params: { agent } });

const empty = <K extends StoryAgentName>(kind: K) => ({
	kind,
	accrued_cost: 0,
	accrued_seconds: 0,
	tasks_completed: 0,
	last_run: '',
	path: '',
	entries: []
});
const storyAgent = (over: Partial<StoryAgentView> = {}): StoryAgentView => ({
	name: 'story-agent',
	title: 'Story agent',
	settings_action: { enabled: true, command: 'flai serve enable settings' },
	agent_action: { enabled: true, action: 'agent' },
	activity: empty('story-agent'),
	activity_page: { page: 1, size: 20, total: 45 },
	runs: [],
	settings: { auto_restarts: null, agent: null },
	...over
});
const explorer = (): SubAgentView => ({
	name: 'explorer',
	title: 'Explorer',
	settings_action: { enabled: false, command: 'flai serve enable settings' },
	agent_action: { enabled: true, action: 'agent' },
	activity: empty('explorer'),
	activity_page: { page: 1, size: 20, total: 0 },
	role: 'explore',
	settings: { harness: null, model: null, page: '/settings/agents' },
	stories: [],
	recorded: false
});
const running = {
	story: 'S-0950',
	agent: 'agent-S-0950',
	command: 'claude',
	started: '2026-12-11T21:42:00Z',
	state: 'working' as const,
	cost: { cost: 0, seconds: 0, estimated: false, count: 0 }
};
/** The reads of the agent's page, each with the page of its log it asked for. */
const reads = (name: string) =>
	api.mock.calls.map(([url]) => String(url)).filter((u) => u.startsWith(`/api/agents/${name}`));
/** Answers each agent's page with its view, and any stream with nothing. */
const backend = (views: Partial<Record<StoryAgentName, StoryAgentView | SubAgentView>>) =>
	api.mockImplementation(async (url: string) => {
		const name = url.match(/^\/api\/agents\/([\w-]+)/)?.[1] as StoryAgentName | undefined;
		if (name && views[name]) return answer(200, views[name]);
		return answer(200, { entries: [], running: true, from: 0, next: 0, size: 0 });
	});

describe('the story agents’ pages (S-0950)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		events.followed.length = 0;
		events.agents.length = 0;
		sessionStorage.clear();
		vi.useRealTimers();
		document.body.innerHTML = '';
		document.head.innerHTML = '';
	});
	const show = async (agent: StoryAgentName, query = '') => {
		at.url = new URL(`http://localhost/agents/${agent}${query}`);
		const data = loaded(agent);
		c = mount(AgentsPage, { target: document.body, props: { data, params: { agent } } });
		await settle();
	};

	it('loads the story agent’s page, its log’s first page at twenty entries', async () => {
		backend({ 'story-agent': storyAgent() });
		await show('story-agent');
		expect(reads('story-agent')).toEqual(['/api/agents/story-agent?page=1&size=20']);
		expect(document.querySelectorAll('h1')).toHaveLength(1);
		expect(q('story-agent-header')!.querySelector('h1')!.textContent).toBe('Story agent');
		expect(document.title).toBe('Story agent · flaiover');
	});

	it('loads the explorer’s page, saying the settings host action is off', async () => {
		backend({ explorer: explorer() });
		await show('explorer', '?tab=settings');
		expect(reads('explorer')).toEqual(['/api/agents/explorer?page=1&size=20']);
		const off = q('explorer-settings-off')!;
		expect(off.textContent).toContain('needs the settings host action');
		expect(off.querySelector('[data-testid="refusal-shell-only"]')).not.toBeNull();
		expect(off.textContent).not.toContain('flai serve enable');
	});

	it('asks the first page at the size kept for the session, and the next at the same size', async () => {
		sessionStorage.setItem(ACTIVITY_PAGE_SIZE_KEY, '10');
		backend({ 'story-agent': storyAgent({ activity_page: { page: 1, size: 10, total: 45 } }) });
		await show('story-agent', '?tab=activity');
		q('story-agent-activity-next')!.click();
		await settle();
		expect(reads('story-agent')).toEqual([
			'/api/agents/story-agent?page=1&size=10',
			'/api/agents/story-agent?page=2&size=10'
		]);
	});

	it('says it is loading before the first answer', async () => {
		api.mockImplementation(() => new Promise(() => {}));
		await show('verifier');
		expect(document.querySelector('h1')!.textContent).toBe('Verifier');
		expect(document.body.textContent).toContain('Loading…');
	});

	it('says why under its heading when the first load fails', async () => {
		api.mockResolvedValue(answer(502, { error: 'flai is away' }));
		await show('story-agent');
		expect(document.querySelector('h1')!.textContent).toBe('Story agent');
		expect(document.querySelector('[role="alert"]')!.textContent).toContain('flai is away');
		expect(q('story-agent-header')).toBeNull();
	});

	it('keeps what it showed and says so when a reload fails', async () => {
		backend({ 'story-agent': storyAgent() });
		await show('story-agent');
		api.mockResolvedValue(answer(502, { error: 'flai is away' }));
		changed('system-flow.yaml', 'project');
		await settle();
		expect(q('story-agent-header')).not.toBeNull();
		expect(document.querySelector('[role="alert"]')!.textContent).toContain('flai is away');
	});

	it('loads the story agent’s again on an agent event, an item, a thread, and the manifest', async () => {
		backend({ 'story-agent': storyAgent() });
		await show('story-agent');
		for (const a of events.agents) a('S-0950');
		await settle();
		changed('wip/kanban/stories/S-0950-x.md', 'item');
		await settle();
		changed('wip/threads/TH-1465.md', 'thread');
		await settle();
		changed('system-flow.yaml', 'project');
		await settle();
		expect(reads('story-agent')).toHaveLength(5);
	});

	it('loads the story agent’s again once its restart limit is saved', async () => {
		const view = storyAgent({
			settings: { auto_restarts: { limit: 2, source: 'default' }, agent: null }
		});
		api.mockImplementation(async (url: string) => {
			if (url === '/api/settings') return answer(200, { commit: 'abcdef1234' });
			if (url.startsWith('/api/agents/story-agent')) return answer(200, view);
			return answer(200, { entries: [], running: true, from: 0, next: 0, size: 0 });
		});
		await show('story-agent', '?tab=settings');
		expect(reads('story-agent')).toHaveLength(1);
		q('story-agent-auto-restarts-save')!.click();
		await settle();
		expect(api.mock.calls.some(([url]) => url === '/api/settings')).toBe(true);
		expect(reads('story-agent')).toHaveLength(2);
	});

	it('loads a sub-agent’s again only when the manifest changes', async () => {
		backend({ explorer: explorer() });
		await show('explorer');
		expect(events.agents).toHaveLength(0);
		changed('wip/kanban/stories/S-0950-x.md', 'item');
		await settle();
		expect(reads('explorer')).toHaveLength(1);
		changed('system-flow.yaml', 'project');
		await settle();
		expect(reads('explorer')).toHaveLength(2);
	});

	it('loads the story agent’s again every 15 seconds while a run is under way, and not otherwise', async () => {
		vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] });
		backend({ 'story-agent': storyAgent({ runs: [running] }) });
		await show('story-agent');
		expect(reads('story-agent')).toHaveLength(1);
		vi.advanceTimersByTime(15000);
		await settle();
		expect(reads('story-agent')).toHaveLength(2);

		backend({ 'story-agent': storyAgent() });
		vi.advanceTimersByTime(15000);
		await settle();
		expect(reads('story-agent')).toHaveLength(3);
		vi.advanceTimersByTime(30000);
		await settle();
		expect(reads('story-agent')).toHaveLength(3);
	});

	it('is a 404 naming the pages for an unknown agent', () => {
		let thrown: unknown;
		try {
			loaded('reviewer');
		} catch (e) {
			thrown = e;
		}
		expect(isHttpError(thrown, 404)).toBe(true);
		expect((thrown as { body: { message: string } }).body.message).toBe(
			'No agent page "reviewer": open one of /agents/story-agent, /agents/explorer, /agents/verifier'
		);
	});

	it('loads each agent that works stories', () => {
		for (const agent of ['story-agent', 'explorer', 'verifier'])
			expect(loaded(agent)).toEqual({ agent });
	});
});
