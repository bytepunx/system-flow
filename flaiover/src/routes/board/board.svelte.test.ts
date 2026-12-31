// S-0161: the board asks for its board and the Publish banner again only when a work item changes,
// once for changes that arrive together; the agents also when a thread does.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { GATHER_MS, RETRY_MS } from '$lib/events';
import { resetForTests } from '$lib/project.svelte';
import { BoardTypes, boardTypes, itemTypes } from '$lib/boardtypes.svelte';
import { BoardNatures, boardNatures, natures } from '$lib/boardnatures.svelte';
import { boardEpic } from '$lib/boardepic.svelte';
import { boardSearch, SEARCH_MS } from '$lib/boardsearch.svelte';
import { LaneCollapse, laneCollapse } from '$lib/lanecollapse.svelte';
import { baselineFlow, testingFlow } from '$lib/lanes.fixture';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({ resolve: (route: string) => route }));
const openEditor = vi.fn();
vi.mock('$lib/editor.svelte', () => ({
	openEditor: (...args: unknown[]) => openEditor(...args)
}));

import BoardPage from './+page.svelte';

/** Stands in for the browser's WebSocket, as /api/events speaks through it. */
class FakeWebSocket {
	static opened: FakeWebSocket[] = [];
	onmessage: ((e: { data: string }) => void) | null = null;
	onclose: (() => void) | null = null;
	constructor(public url: string) {
		FakeWebSocket.opened.push(this);
	}
	close() {}
	emit(type: string, data: object = {}) {
		this.onmessage?.({ data: JSON.stringify({ type, ...data }) });
	}
}

const answer = (body: unknown) => ({ ok: true, json: async () => body });
const board = { ...baselineFlow, wip_limits: {}, order: [], writable: false, columns: {} };
const laneStates = baselineFlow.lanes.map((l) => l.name);
const settle = async (ms = 0) => {
	await new Promise((r) => setTimeout(r, ms));
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
// A screen below sm. jsdom has had matchMedia since 31.1, and its window is 1024 pixels wide, so
// a test of the narrow board says the screen is narrow rather than leave it to jsdom.
const narrowScreen = () =>
	vi.stubGlobal('matchMedia', () => ({
		matches: false,
		addEventListener: () => {},
		removeEventListener: () => {}
	}));

describe('the board follows the work items (S-0161)', () => {
	let c: ReturnType<typeof mount> | undefined;
	beforeEach(() => {
		resetForTests();
		FakeWebSocket.opened = [];
		vi.stubGlobal('WebSocket', FakeWebSocket);
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board') return answer(board);
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			return answer({ enabled: false });
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
	});

	const counts = () => {
		const n = (url: string) => api.mock.calls.filter(([u]) => u === url).length;
		return {
			board: n('/api/board'),
			publish: n('/api/publish'),
			agents: n('/api/host-agent')
		};
	};
	const open = async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
		expect(counts()).toEqual({ board: 1, publish: 1, agents: 1 });
		api.mockClear();
		return FakeWebSocket.opened[0];
	};

	// S-0195, ADR-0067: publishing is the one way accepted work reaches the remote, so the board has
	// no push banner and never asks what is unpushed.
	it('shows no push banner and asks nothing about pushing', async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
		expect(document.querySelector('[data-testid="unpushed"]')).toBeNull();
		expect(document.querySelector('[data-testid="push-now"]')).toBeNull();
		expect(document.body.textContent).not.toContain('flai push');
		expect(api.mock.calls.map(([u]) => u)).not.toContain('/api/unpushed');
	});

	it('asks nothing again when a narrative or a document changes', async () => {
		const events = await open();
		events.emit('change', { path: 'wip/agents/S-0161.md', kind: 'narrative' });
		events.emit('change', { path: 'design/system/overview.md', kind: 'document' });
		events.emit('change', { path: 'design/adrs/0052-x.md', kind: 'adr' });
		await settle(GATHER_MS + 50);
		expect(counts()).toEqual({ board: 0, publish: 0, agents: 0 });
	});

	it('asks only for the agents when a thread changes', async () => {
		const events = await open();
		events.emit('change', { path: 'wip/threads/TH-0001-x.md', kind: 'thread' });
		await settle(GATHER_MS + 50);
		expect(counts()).toEqual({ board: 0, publish: 0, agents: 1 });
	});

	it('asks once for everything when work items change together', async () => {
		const events = await open();
		events.emit('change', { path: 'wip/kanban/stories/S-0001-a.md', kind: 'item' });
		events.emit('change', { path: 'wip/kanban/tasks/T-0001-a.md', kind: 'item' });
		await settle(GATHER_MS / 2);
		events.emit('change', { path: 'wip/kanban/board.md', kind: 'item' });
		events.emit('change', { path: 'wip/agents/S-0001.md', kind: 'narrative' });
		await settle(GATHER_MS / 2);
		expect(counts()).toEqual({ board: 0, publish: 0, agents: 0 });
		await settle(GATHER_MS);
		expect(counts()).toEqual({ board: 1, publish: 1, agents: 1 });
	});

	it('asks for everything when the manifest changes', async () => {
		const events = await open();
		events.emit('change', { path: 'system-flow.yaml', kind: 'project' });
		await settle(GATHER_MS + 50);
		expect(counts()).toEqual({ board: 1, publish: 1, agents: 1 });
	});

	it("asks for the agents when flai serve says a story's agent started or ended", async () => {
		const events = await open();
		events.emit('agent', { story: 'S-0161' });
		await settle(GATHER_MS + 50);
		expect(counts()).toEqual({ board: 0, publish: 0, agents: 1 });
	});

	// S-0867: a rebase and resolve job's steps change no file, so its card's step is asked for on its word
	it("asks once for the board and the queue when flai serve says a story's rebase and resolve moved", async () => {
		const events = await open();
		events.emit('resolve', { story: 'S-0867', step: 'rebase' });
		events.emit('resolve', { story: 'S-0867', step: 'close-out' });
		await settle(GATHER_MS + 50);
		const queue = api.mock.calls.filter(([u]) => u === '/api/queue').length;
		expect({ ...counts(), queue }).toEqual({ board: 1, publish: 0, agents: 0, queue: 1 });
	});

	// ADR-0357: a deploy or a checks run moving changes no project file, so the cards' dots are asked
	// for on flai serve's word
	it("asks once for the board when flai serve says a story's deploy or checks run moved", async () => {
		const events = await open();
		events.emit('kluster', { story: 'S-0921', kind: 'deploy', step: 'started' });
		events.emit('kluster', { story: 'S-0921', kind: 'deploy', step: 'build-web' });
		events.emit('checks', { story: 'S-0921', step: 'go-test' });
		await settle(GATHER_MS + 50);
		expect(counts()).toEqual({ board: 1, publish: 0, agents: 0 });
		events.emit('checks', { story: 'S-0921', step: 'ended' });
		await settle(GATHER_MS + 50);
		expect(counts()).toEqual({ board: 2, publish: 0, agents: 0 });
	});

	// S-1028: a story's rebase merge moving changes no project file, so the card's link to its merge
	// page is asked for on flai serve's word; a template upgrade's notice is no card's
	it("asks once for the board when flai serve says a story's rebase merge moved", async () => {
		const events = await open();
		events.emit('upgrade', { story: 'S-1028', step: 'started' });
		events.emit('upgrade', { story: 'S-1028', step: 'block', path: 'a.go', block: 1 });
		await settle(GATHER_MS + 50);
		expect(counts()).toEqual({ board: 1, publish: 0, agents: 0 });
		events.emit('upgrade', { to: '2.0.0', step: 'started' });
		await settle(GATHER_MS + 50);
		expect(counts()).toEqual({ board: 1, publish: 0, agents: 0 });
	});

	// ADR-0182: a socket does not resume, so what changed while it was down is asked for again.
	it('asks for everything again once the events reconnect after a drop', async () => {
		const events = await open();
		events.emit('ready');
		events.onclose?.();
		await settle(RETRY_MS);
		expect(FakeWebSocket.opened).toHaveLength(2);
		FakeWebSocket.opened[1].emit('ready');
		await settle(GATHER_MS + 50);
		expect(counts()).toMatchObject({ board: 1, publish: 1 });
		expect(counts().agents).toBeGreaterThan(0);
	});
});

// S-0174: while the clone lags its remote's release tags, the done lane leaves out the archived
// stories it shows only because they look unpublished, and the banner says why.
describe('the done lane of a clone missing published tags (S-0174)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const card = (id: string, archived: boolean) => ({
		id,
		type: 'story',
		title: id,
		nature: 'feature',
		status: 'done',
		blocked: false,
		age_seconds: 0,
		archived
	});
	const withDone = {
		...board,
		columns: { done: [card('S-0001', true), card('S-0002', false)] }
	};
	const remote = {
		remote: 'origin',
		behind: [{ component: 'cli', local: 'cli/v1.0.0', remote: 'cli/v1.4.0' }],
		fix: 'git fetch --tags origin',
		message: 'missing'
	};
	const open = async (publish: unknown) => {
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board') return answer(withDone);
			if (url === '/api/publish') return answer(publish);
			return answer({ enabled: false });
		});
		c = mount(BoardPage, { target: document.body });
		await settle();
	};
	const shown = () =>
		[...document.querySelectorAll('[data-card]')].map((e) => e.getAttribute('data-card'));
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
	});

	// S-1096: the board says when the main checkout is off main, and nothing when it cannot be read.
	it('says when the main checkout is on another branch, and nothing while that is unknown', async () => {
		const notice = () => document.querySelector('[data-testid="main-checkout-notice"]');
		await open({ plans: [] });
		expect(notice()).toBeNull();
		unmount(c!);
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board') return answer(withDone);
			if (url === '/api/checkout')
				return answer({ checked: 'template-upgrade', main: 'main', on_main: false });
			return answer({ plans: [] });
		});
		c = mount(BoardPage, { target: document.body });
		await settle();
		expect(notice()!.textContent).toContain('template-upgrade');
	});

	it('leaves out the archived cards and names the tags, with no command', async () => {
		await open({ plans: [], remote, unplanned: [], push_enabled: true });
		expect(shown()).toEqual(['S-0002']);
		const banner = document.querySelector('[data-testid="publish-behind"]')!.textContent!;
		expect(banner).toContain('cli/v1.4.0');
		expect(banner).not.toContain('git ');
	});

	it('shows them while the clone is in step', async () => {
		await open({
			plans: [
				{
					component: { name: 'cli' },
					level: 'minor',
					from: '1.0.0',
					to: '1.1.0',
					items: [{ id: 'S-0001', title: 'S-0001', level: 'minor' }]
				}
			],
			remote: null,
			unplanned: [],
			push_enabled: true
		});
		expect(shown()).toEqual(['S-0001', 'S-0002']);
		expect(document.querySelector('[data-testid="publish-behind"]')).toBeNull();
		expect(document.querySelector('[data-testid="publish-pending"]')!.textContent).toContain(
			'S-0001'
		);
	});
});

// S-0256: below each lane's title, how many epics, stories, and tasks it holds, whichever types the
// board shows, and the long form on hover; the done lane counts what it shows of the archived.
describe("each lane's counts by type (S-0256)", () => {
	let c: ReturnType<typeof mount> | undefined;
	const card = (id: string, type: string, status: string, archived = false) => ({
		id,
		type,
		title: id,
		nature: 'feature',
		status,
		blocked: false,
		age_seconds: 0,
		archived
	});
	const withCards = {
		...board,
		columns: {
			ready: [
				card('E-0001', 'epic', 'ready'),
				card('S-0001', 'story', 'ready'),
				card('S-0002', 'story', 'ready'),
				...['T-0001', 'T-0002', 'T-0003', 'T-0004'].map((id) => card(id, 'task', 'ready'))
			],
			done: [card('S-0003', 'story', 'done', true), card('S-0004', 'story', 'done')]
		}
	};
	const remote = {
		remote: 'origin',
		behind: [{ component: 'cli', local: 'cli/v1.0.0', remote: 'cli/v1.4.0' }],
		fix: 'git fetch --tags origin',
		message: 'missing'
	};
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		// stories only: the epic and the tasks are counted though not shown
		boardTypes.set('epic', false);
		boardTypes.set('story', true);
		boardTypes.set('task', false);
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board') return answer(withCards);
			if (url === '/api/publish')
				return answer({ plans: [], remote, unplanned: [], push_enabled: true });
			return answer({ enabled: false });
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
		for (const t of itemTypes) boardTypes.set(t, true);
		localStorage.clear();
	});

	it('shows each count below its title, with the long form as its title and name', async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
		const lane = (state: string) => {
			const section = document.querySelector(`[data-lane="${state}"]`)!;
			const counts = section.querySelector<HTMLElement>('[data-testid="lane-counts"]')!;
			// below the lane's name, in its heading's toggle since S-0462
			expect(counts.closest('h2 > button')).not.toBeNull();
			expect(counts.previousElementSibling?.textContent).toContain(state);
			return {
				short: counts.textContent!.trim(),
				long: counts.title,
				name: counts.getAttribute('aria-label')
			};
		};
		expect(lane('ready')).toEqual({
			short: '1 | 2 | 4',
			long: '1 epic, 2 stories, 4 tasks',
			name: '1 epic, 2 stories, 4 tasks'
		});
		expect(document.querySelectorAll('[data-lane="ready"] [data-card]')).toHaveLength(2);
		expect(lane('done').long).toBe('0 epics, 1 story, 0 tasks');
		expect(lane('backlog')).toEqual({
			short: '0 | 0 | 0',
			long: '0 epics, 0 stories, 0 tasks',
			name: '0 epics, 0 stories, 0 tasks'
		});
	});
});

// S-0302: the legend's nature tags filter the board. A lane shows a card only when its type and
// its nature are toggled on; hiding a nature changes no WIP count and no count by type.
describe('the nature filter (S-0302)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const card = (id: string, type: string, nature: string) => ({
		id,
		type,
		title: id,
		nature,
		status: 'in-progress',
		blocked: false,
		age_seconds: 0,
		archived: false
	});
	const withCards = {
		...board,
		wip_limits: { 'in-progress': 3 },
		columns: {
			'in-progress': [
				card('E-0001', 'epic', 'feature'),
				card('E-0002', 'epic', 'improvement'),
				card('S-0001', 'story', 'feature'),
				card('S-0002', 'story', 'remediation'),
				card('T-0001', 'task', 'feature')
			]
		}
	};
	const shown = () =>
		[...document.querySelectorAll('[data-lane="in-progress"] [data-card]')].map((e) =>
			e.getAttribute('data-card')
		);
	const heading = () =>
		document.querySelector('[data-lane="in-progress"] h2')!.textContent!.replace(/\s+/g, ' ');
	const laneCounts = () =>
		document.querySelector<HTMLElement>('[data-lane="in-progress"] [data-testid="lane-counts"]')!
			.title;
	const open = async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
	};
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		// the store as it starts from nothing stored, and every type ticked
		localStorage.clear();
		boardNatures.shown = new BoardNatures().shown;
		for (const t of ['epic', 'story', 'task'] as const) boardTypes.set(t, true);
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board') return answer(withCards);
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			return answer({ enabled: false });
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
		for (const n of natures) boardNatures.set(n, true);
		for (const t of ['epic', 'story', 'task'] as const) boardTypes.set(t, true);
		localStorage.clear();
	});

	it("shows every nature's cards when nothing is stored", async () => {
		expect(natures.every((n) => boardNatures.shown[n])).toBe(true);
		await open();
		expect(shown()).toEqual(['E-0001', 'E-0002', 'S-0001', 'S-0002', 'T-0001']);
	});

	it("hides a nature's cards and leaves the lane's WIP count and counts as they were", async () => {
		await open();
		const before = { heading: heading(), counts: laneCounts() };
		expect(before.heading).toContain('2/3');
		expect(before.counts).toBe('2 epics, 2 stories, 1 task');
		boardNatures.set('feature', false);
		flushSync();
		expect(shown()).toEqual(['E-0002', 'S-0002']);
		expect({ heading: heading(), counts: laneCounts() }).toEqual(before);
		boardNatures.set('feature', true);
		flushSync();
		expect(shown()).toEqual(['E-0001', 'E-0002', 'S-0001', 'S-0002', 'T-0001']);
	});

	it('combines with the type toggles', async () => {
		boardTypes.set('story', false);
		boardTypes.set('task', false);
		boardNatures.set('feature', false);
		await open();
		expect(shown()).toEqual(['E-0002']);
	});
});

// S-0303: the legend's type entries filter the board, every type shown until the user hides one,
// and the board has no type checkboxes of its own (they were S-0141's). Hiding a type changes no
// WIP count and no count by type.
describe('the type filter (S-0303)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const card = (id: string, type: string) => ({
		id,
		type,
		title: id,
		nature: 'feature',
		status: 'in-progress',
		blocked: false,
		age_seconds: 0,
		archived: false
	});
	const withCards = {
		...board,
		wip_limits: { 'in-progress': 3 },
		columns: {
			'in-progress': [
				card('E-0001', 'epic'),
				card('S-0001', 'story'),
				card('T-0001', 'task'),
				card('T-0002', 'task')
			]
		}
	};
	const shown = () =>
		[...document.querySelectorAll('[data-lane="in-progress"] [data-card]')].map((e) =>
			e.getAttribute('data-card')
		);
	const heading = () =>
		document.querySelector('[data-lane="in-progress"] h2')!.textContent!.replace(/\s+/g, ' ');
	const laneCounts = () =>
		document.querySelector<HTMLElement>('[data-lane="in-progress"] [data-testid="lane-counts"]')!
			.title;
	const typeButton = (type: string) =>
		document.querySelector<HTMLButtonElement>(
			`[data-testid="legend"] button[data-type="${type}"]`
		)!;
	const open = async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
	};
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		// the stores as they start from nothing stored
		localStorage.clear();
		boardTypes.shown = new BoardTypes().shown;
		boardNatures.shown = new BoardNatures().shown;
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board') return answer(withCards);
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			return answer({ enabled: false });
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
		for (const t of itemTypes) boardTypes.set(t, true);
		localStorage.clear();
	});

	it('opens with every type shown and every type pressed in the legend', async () => {
		await open();
		expect(shown()).toEqual(['E-0001', 'S-0001', 'T-0001', 'T-0002']);
		expect(itemTypes.map((t) => typeButton(t).getAttribute('aria-pressed'))).toEqual([
			'true',
			'true',
			'true'
		]);
	});

	it("hides a type's cards when it is clicked in the legend and shows them when clicked again", async () => {
		await open();
		const before = { heading: heading(), counts: laneCounts() };
		expect(before.heading).toContain('1/3');
		expect(before.counts).toBe('1 epic, 1 story, 2 tasks');
		typeButton('task').click();
		flushSync();
		expect(shown()).toEqual(['E-0001', 'S-0001']);
		expect(typeButton('task').getAttribute('aria-pressed')).toBe('false');
		expect({ heading: heading(), counts: laneCounts() }).toEqual(before);
		typeButton('task').click();
		flushSync();
		expect(shown()).toEqual(['E-0001', 'S-0001', 'T-0001', 'T-0002']);
		expect(typeButton('task').getAttribute('aria-pressed')).toBe('true');
		expect({ heading: heading(), counts: laneCounts() }).toEqual(before);
	});

	it('has no type checkboxes', async () => {
		await open();
		expect(document.querySelector('[data-testid="board-types"]')).toBeNull();
		expect(document.querySelector('input[type="checkbox"][data-type]')).toBeNull();
	});
});

// S-0869: the epic filter beside the legend shows only the chosen epic's card and the stories and
// tasks of it, None every card; it offers the board's open epics not archived, and hiding a card
// changes no WIP count and no count by type.
describe('the epic filter (S-0869)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const card = (id: string, type: string, status: string, more: object = {}) => ({
		id,
		type,
		title: `${id} title`,
		nature: 'feature',
		status,
		blocked: false,
		age_seconds: 0,
		...more
	});
	const withEpics = {
		...board,
		wip_limits: { 'in-progress': 3 },
		columns: {
			backlog: [card('E-0003', 'epic', 'backlog'), card('S-0003', 'story', 'backlog')],
			'in-progress': [
				card('E-0001', 'epic', 'in-progress'),
				card('E-0002', 'epic', 'in-progress'),
				card('E-0004', 'epic', 'in-progress', { archived: true }),
				card('S-0001', 'story', 'in-progress', { epic: 'E-0001' }),
				card('S-0002', 'story', 'in-progress', { epic: 'E-0002' }),
				card('T-0001', 'task', 'in-progress', { epic: 'E-0001' }),
				card('T-0002', 'task', 'in-progress', { epic: 'E-0002' })
			],
			done: [card('E-0005', 'epic', 'done'), card('S-0005', 'story', 'done', { epic: 'E-0005' })],
			cancelled: [card('E-0006', 'epic', 'cancelled')]
		}
	};
	const shown = () =>
		[...document.querySelectorAll('[data-lane] [data-card]')].map((e) =>
			e.getAttribute('data-card')
		);
	const heading = () =>
		document.querySelector('[data-lane="in-progress"] h2')!.textContent!.replace(/\s+/g, ' ');
	const laneCounts = () =>
		document.querySelector<HTMLElement>('[data-lane="in-progress"] [data-testid="lane-counts"]')!
			.title;
	const select = () => document.querySelector<HTMLSelectElement>('[data-testid="epic-filter"]')!;
	const choose = (value: string) => {
		select().value = value;
		select().dispatchEvent(new Event('change', { bubbles: true }));
		flushSync();
	};
	const open = async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
	};
	const every = [
		'E-0003',
		'S-0003',
		'E-0001',
		'E-0002',
		'E-0004',
		'S-0001',
		'S-0002',
		'T-0001',
		'T-0002',
		'E-0005',
		'S-0005',
		'E-0006'
	];
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		localStorage.clear();
		boardEpic.clear();
		for (const t of itemTypes) boardTypes.set(t, true);
		boardNatures.shown = new BoardNatures().shown;
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board') return answer(withEpics);
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			return answer({ enabled: false });
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
		boardEpic.clear();
		localStorage.clear();
	});

	it('offers None, then only the open epics not archived, by ID, beside the legend', async () => {
		await open();
		expect([...select().options].map((o) => [o.value, o.textContent])).toEqual([
			['', 'None'],
			['E-0001', 'E-0001 E-0001 title'],
			['E-0002', 'E-0002 E-0002 title'],
			['E-0003', 'E-0003 E-0003 title']
		]);
		expect(select().value).toBe('');
		expect(select().labels?.[0]?.textContent).toContain('epic');
		expect(shown()).toEqual(every);
	});

	it('hides every story and task not of the chosen epic, and None shows them all again', async () => {
		await open();
		const before = { heading: heading(), counts: laneCounts() };
		expect(before.heading).toContain('2/3');
		choose('E-0001');
		expect(shown()).toEqual(['E-0001', 'S-0001', 'T-0001']);
		expect(boardEpic.selected).toBe('E-0001');
		expect(localStorage.getItem('flaiover-board-epic')).toBe('E-0001');
		expect({ heading: heading(), counts: laneCounts() }).toEqual(before);
		choose('E-0002');
		expect(shown()).toEqual(['E-0002', 'S-0002', 'T-0002']);
		choose('');
		expect(boardEpic.selected).toBeNull();
		expect(localStorage.getItem('flaiover-board-epic')).toBeNull();
		expect(shown()).toEqual(every);
	});

	it('reads a kept epic no longer offered as None', async () => {
		boardEpic.set('E-0005');
		await open();
		expect(select().value).toBe('');
		expect(shown()).toEqual(every);
	});

	it('opens on the epic kept in this browser', async () => {
		boardEpic.set('E-0002');
		await open();
		expect(select().value).toBe('E-0002');
		expect(shown()).toEqual(['E-0002', 'S-0002', 'T-0002']);
	});
});

// S-0971: the search box below the epic filter hides every card flai does not match to what is
// typed, once typing pauses, and the epic, type, and nature filters still hold over what it matches.
describe('the search box (S-0971)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const card = (id: string, type: string, nature: string, epic?: string) => ({
		id,
		type,
		title: `${id} title`,
		nature,
		status: 'in-progress',
		blocked: false,
		age_seconds: 0,
		...(epic ? { epic } : {})
	});
	const held = {
		...board,
		wip_limits: { 'in-progress': 9 },
		columns: {
			'in-progress': [
				card('E-0001', 'epic', 'feature'),
				card('S-0001', 'story', 'feature', 'E-0001'),
				card('S-0002', 'story', 'research', 'E-0001'),
				card('S-0003', 'story', 'feature'),
				card('T-0001', 'task', 'feature', 'E-0001')
			]
		}
	};
	const every = ['E-0001', 'S-0001', 'S-0002', 'S-0003', 'T-0001'];
	// what flai matches to each text; S-0900 is archived and on no lane
	const matches: Record<string, string[]> = {
		crane: ['S-0001', 'S-0002', 'S-0003', 'T-0001', 'S-0900'],
		lamp: ['S-0003'],
		nothing: []
	};
	const shown = () =>
		[...document.querySelectorAll('[data-lane] [data-card]')].map((e) =>
			e.getAttribute('data-card')
		);
	const box = () => document.querySelector<HTMLInputElement>('[data-testid="card-search"]')!;
	const type = (text: string) => {
		box().value = text;
		box().dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
	};
	const search = async (text: string) => {
		type(text);
		await settle(SEARCH_MS + 20);
	};
	const asked = () =>
		api.mock.calls.map(([u]) => String(u)).filter((u) => u.startsWith('/api/board/search'));
	const open = async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
	};
	const reset = () => {
		boardSearch.type('');
		boardEpic.clear();
		for (const t of itemTypes) boardTypes.set(t, true);
		boardNatures.shown = new BoardNatures().shown;
	};
	beforeEach(() => {
		resetForTests();
		FakeWebSocket.opened = [];
		vi.stubGlobal('WebSocket', FakeWebSocket);
		localStorage.clear();
		reset();
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board') return answer(held);
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			if (url.startsWith('/api/board/search')) {
				const query = new URL(url, 'http://x').searchParams.get('q')!;
				return answer({ query, ids: matches[query] });
			}
			return answer({ enabled: false });
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		reset();
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
		localStorage.clear();
	});

	it('is after the epic filter in the controls pane, empty, and hides nothing', async () => {
		await open();
		const epic = document.querySelector('[data-testid="epic-filter"]')!;
		expect(epic.compareDocumentPosition(box())).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
		expect(document.querySelector('[data-testid="board-controls"]')!.contains(box())).toBe(true);
		expect(box().labels?.[0]?.textContent).toContain('search');
		expect(box().value).toBe('');
		expect(shown()).toEqual(every);
		expect(asked()).toEqual([]);
	});

	it('asks once typing pauses, shows only the cards matched, and all again once emptied', async () => {
		await open();
		const heading = () => document.querySelector('[data-lane="in-progress"] h2')!.textContent;
		const before = heading();
		type('l');
		type('la');
		type('lamp');
		expect(shown()).toEqual(every);
		await settle(SEARCH_MS + 20);
		expect(asked()).toEqual(['/api/board/search?q=lamp']);
		expect(shown()).toEqual(['S-0003']);
		expect(heading()).toBe(before);
		await search('nothing');
		expect(shown()).toEqual([]);
		type('');
		expect(shown()).toEqual(every);
	});

	it('keeps the epic, type, and nature filters in effect over what it matches', async () => {
		await open();
		await search('crane');
		expect(shown()).toEqual(['S-0001', 'S-0002', 'S-0003', 'T-0001']);
		boardEpic.set('E-0001');
		flushSync();
		expect(shown()).toEqual(['S-0001', 'S-0002', 'T-0001']);
		boardTypes.set('task', false);
		flushSync();
		expect(shown()).toEqual(['S-0001', 'S-0002']);
		boardNatures.toggle('research');
		flushSync();
		expect(shown()).toEqual(['S-0001']);
		type('');
		expect(shown()).toEqual(['E-0001', 'S-0001']);
	});

	it('searches again when a work item changes, and when the board opens with a text kept', async () => {
		await open();
		await search('lamp');
		matches.lamp = ['S-0001', 'S-0003'];
		FakeWebSocket.opened[0].emit('change', { path: 'wip/kanban/stories/S-0001.md', kind: 'item' });
		await settle(GATHER_MS + 50);
		expect(shown()).toEqual(['S-0001', 'S-0003']);
		unmount(c!);
		matches.lamp = ['S-0003'];
		await open();
		expect(box().value).toBe('lamp');
		expect(shown()).toEqual(['S-0003']);
	});
});

// S-0338: the board hands a card the shares it was started on, from the board, and its hold with
// the holders asked about it, from the agents' activity.
describe('a card started on a share, and a hold asked about (S-0338)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const card = (id: string, status: string, shared?: unknown[]) => ({
		id,
		type: 'story',
		title: id,
		nature: 'feature',
		status,
		blocked: false,
		age_seconds: 0,
		...(shared ? { shared } : {})
	});
	const share = {
		holder: 'S-0232',
		held: 'S-0338',
		paths: ['flaiover/src/lib/activity.ts'],
		split: 'S-0338 changes the hold types',
		by: 'agent-S-0232',
		at: '2026-10-08T09:10:00Z',
		conversation: 'MS-0012'
	};
	const hold = {
		code: 'overlap',
		reason: 'held (overlap): starts when S-0232 is accepted, cancelled, or sent back',
		asked: [{ by: 'S-0232', conversation: 'MS-0013', at: '2026-10-08T09:00:00Z' }]
	};
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board')
				return answer({
					...board,
					columns: {
						ready: [card('S-0340', 'ready')],
						'in-progress': [card('S-0232', 'in-progress'), card('S-0338', 'in-progress', [share])]
					}
				});
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			return answer({
				enabled: false,
				state: {
					command: '',
					stories: {
						'S-0340': {
							state: 'waiting',
							why: hold.reason,
							run: { story: 'S-0340', command: '', agent: '', started: '' },
							hold
						}
					}
				}
			});
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
	});

	it('names the shared paths on the card started on them, and the holder asked on the held card', async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
		const line = (id: string, hook: string) =>
			document
				.querySelector(`[data-card="${id}"] [data-testid="${hook}"]`)
				?.textContent?.replace(/\s+/g, ' ')
				.trim();
		expect(line('S-0338', 'shared')).toBe(
			'shares flaiover/src/lib/activity.ts with S-0232 in MS-0012'
		);
		expect(line('S-0232', 'shared')).toBeUndefined();
		expect(line('S-0340', 'asked')).toBe('asked S-0232 in MS-0013');
		expect(line('S-0338', 'asked')).toBeUndefined();
	});
});

// S-0465, I-0145: a story dropped on done and refused for lint the fix left lists the refusal's
// findings, each file opened on the checkout flai names, never on one read from flai's words.
describe('a move to done refused for lint the fix left (S-0465)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const finding = (over: Record<string, unknown>) => ({
		tier: 'markdown',
		checkout: 'story',
		story: 'S-0041',
		path: 'docs/bad.md',
		line: 2,
		rule: 'MD009',
		message: 'Trailing spaces',
		...over
	});
	const refuse = (body: Record<string, unknown>) => {
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board')
				return answer({
					...board,
					writable: true,
					columns: {
						review: [
							{
								id: 'S-0041',
								type: 'story',
								title: 'S-0041',
								nature: 'feature',
								status: 'review',
								blocked: false,
								age_seconds: 0
							}
						]
					}
				});
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			if (url === '/api/items/S-0041/acceptance')
				return answer({ id: 'S-0041', blockers: [], plan: null });
			if (url === '/api/items/S-0041/move')
				return { ok: false, status: 422, statusText: 'Unprocessable', json: async () => body };
			return answer({ enabled: false });
		});
	};
	const accept = async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
		document
			.querySelector('[data-card="S-0041"] a[data-id="S-0041"]')!
			.dispatchEvent(new Event('dragstart', { bubbles: true }));
		document
			.querySelector('section[data-lane="done"]')!
			.dispatchEvent(new Event('drop', { bubbles: true, cancelable: true }));
		await settle();
		[...document.querySelectorAll('button')].find((b) => b.textContent === 'Accept')!.click();
		await settle();
	};
	const link = (label: string) =>
		document.querySelector<HTMLButtonElement>(`button[aria-label="${label}"]`)!;
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		openEditor.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
	});

	it("lists the findings and opens each file on its own checkout, whatever the refusal's words say", async () => {
		refuse({
			error: "rule: S-0041 cannot be accepted: the main checkout's uncommitted files hold lint",
			id: 'S-0041',
			reason: 'S-0041 cannot be accepted',
			findings: [
				finding({}),
				finding({ checkout: 'main', story: undefined, path: 'design/notes.md', line: 7 })
			]
		});
		await accept();
		const rows = [...document.querySelectorAll('[data-testid="accept-finding"]')].map(
			(e) => e.textContent ?? ''
		);
		expect(rows).toHaveLength(2);
		expect(rows[0]).toContain('docs/bad.md:2');
		expect(rows[1]).toContain('design/notes.md:7');
		expect(document.querySelector('[data-testid="board-notice"]')).toBeNull();
		link('Edit docs/bad.md at line 2').click();
		expect(openEditor).toHaveBeenLastCalledWith(
			expect.objectContaining({ path: 'docs/bad.md', line: 2, story: 'S-0041' })
		);
		link('Edit design/notes.md at line 7').click();
		const main = openEditor.mock.calls.at(-1)![0];
		expect(main).toMatchObject({ path: 'design/notes.md', line: 7 });
		expect(main.story).toBeUndefined();
	});

	it('keeps the text notice for a refusal without findings', async () => {
		refuse({ error: 'rule: S-0041 has an open blocker' });
		await accept();
		expect(document.querySelector('[data-testid="accept-findings"]')).toBeNull();
		expect(document.querySelector('[data-testid="board-notice"]')!.textContent).toBe(
			'rule: S-0041 has an open blocker'
		);
	});
});

// S-0462: below sm each lane is its heading, a button that opens or closes its cards; Ready, In
// progress, and Review are open the first time, and the choice is kept per browser. jsdom has no
// layout, so these read the attributes and the classes that hide a closed lane's cards below sm.
describe("each lane's heading opens or closes it on a narrow screen (S-0462)", () => {
	let c: ReturnType<typeof mount> | undefined;
	const card = (id: string, status: string) => ({
		id,
		type: 'story',
		title: id,
		nature: 'feature',
		status,
		blocked: false,
		age_seconds: 0
	});
	let columns: Record<string, unknown[]>;
	const lane = (state: string) => document.querySelector(`section[data-lane="${state}"]`)!;
	const toggle = (state: string) => lane(state).querySelector<HTMLButtonElement>('h2 > button')!;
	const list = (state: string) => document.getElementById(`lane-cards-${state}`)!;
	const hidden = (state: string) => list(state).classList.contains('hidden');
	const stored = () => JSON.parse(localStorage.getItem('flaiover-board-lanes') ?? 'null');
	const open = async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
	};
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		narrowScreen();
		// the lanes as they start from nothing stored
		localStorage.clear();
		laneCollapse.open = new LaneCollapse(baselineFlow.lanes).open;
		for (const t of itemTypes) boardTypes.set(t, true);
		boardNatures.shown = new BoardNatures().shown;
		columns = { ready: [card('S-0001', 'ready')], backlog: [] };
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board')
				return answer({ ...board, writable: true, wip_limits: { ready: 3 }, columns });
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			if (url === '/api/items/S-0001/move') {
				columns = { ready: [], backlog: [card('S-0001', 'backlog')] };
				return answer({});
			}
			return answer({ enabled: false });
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
		localStorage.clear();
		laneCollapse.open = new LaneCollapse(baselineFlow.lanes).open;
	});

	it('makes each heading a button for its cards, with Ready, In progress, and Review open', async () => {
		await open();
		for (const state of laneStates) {
			const button = toggle(state);
			expect(button.type).toBe('button');
			expect(button.getAttribute('aria-controls')).toBe(`lane-cards-${state}`);
			expect(lane(state).querySelector(`#lane-cards-${state}`)).not.toBeNull();
			expect(button.querySelector('[data-testid="lane-counts"]')).not.toBeNull();
		}
		expect(laneStates.map((s) => toggle(s).getAttribute('aria-expanded'))).toEqual([
			'false',
			'true',
			'true',
			'true',
			'false',
			'false'
		]);
		// hidden only below sm: from sm every lane shows its cards
		expect(laneStates.filter(hidden)).toEqual(['backlog', 'done', 'cancelled']);
		expect(list('backlog').classList.contains('sm:block')).toBe(true);
		const ready = toggle('ready').textContent!.replace(/\s+/g, ' ');
		expect(ready).toContain('ready');
		expect(ready).toContain('0 | 1 | 0');
		expect(ready).toContain('1/3');
	});

	it('opens and closes a lane on a click and keeps the choice in this browser', async () => {
		await open();
		toggle('backlog').click();
		flushSync();
		expect(toggle('backlog').getAttribute('aria-expanded')).toBe('true');
		expect(hidden('backlog')).toBe(false);
		expect(stored()).toEqual(['backlog', 'ready', 'in-progress', 'review']);
		toggle('ready').click();
		flushSync();
		expect(toggle('ready').getAttribute('aria-expanded')).toBe('false');
		expect(hidden('ready')).toBe(true);
		expect(stored()).toEqual(['backlog', 'in-progress', 'review']);
		// the next page load reads it back
		expect(new LaneCollapse(baselineFlow.lanes).open).toEqual(['backlog', 'in-progress', 'review']);
	});

	it('takes a card moved into a closed lane and changes its counts at once', async () => {
		await open();
		expect(hidden('backlog')).toBe(true);
		const counts = (state: string) =>
			lane(state).querySelector('[data-testid="lane-counts"]')!.textContent!.trim();
		expect(counts('backlog')).toBe('0 | 0 | 0');
		document
			.querySelector('[data-card="S-0001"] a[data-id="S-0001"]')!
			.dispatchEvent(new Event('dragstart', { bubbles: true }));
		document
			.querySelector('section[data-lane="backlog"]')!
			.dispatchEvent(new Event('drop', { bubbles: true, cancelable: true }));
		await settle();
		expect(api.mock.calls.map(([u]) => u)).toContain('/api/items/S-0001/move');
		expect(counts('backlog')).toBe('0 | 1 | 0');
		expect(counts('ready')).toBe('0 | 0 | 0');
		// still closed, with the card in it
		expect(hidden('backlog')).toBe(true);
		expect(list('backlog').querySelector('[data-card="S-0001"]')).not.toBeNull();
	});

	it('reads every lane as open from sm, and a click there leaves the narrow choice alone', async () => {
		vi.stubGlobal('matchMedia', () => ({
			matches: true,
			addEventListener: () => {},
			removeEventListener: () => {}
		}));
		await open();
		expect(laneStates.every((s) => toggle(s).getAttribute('aria-expanded') === 'true')).toBe(true);
		toggle('ready').click();
		flushSync();
		expect(laneCollapse.open).toEqual(['ready', 'in-progress', 'review']);
		expect(stored()).toBeNull();
	});

	it("opens the lane menu from a closed lane's heading", async () => {
		await open();
		toggle('backlog').dispatchEvent(
			new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 10, clientY: 10 })
		);
		flushSync();
		expect(document.querySelector('[data-testid="lane-menu"]')).not.toBeNull();
		expect(toggle('backlog').getAttribute('aria-expanded')).toBe('false');
	});
});

// S-0753, criteria 3 and 4: the board draws the lanes and offers the moves its workflow defines, here
// in-progress renamed doing and testing, an active lane with a WIP limit, added after it; a move
// only a cascade makes is not offered, and a move flai refuses shows flai's words.
describe('a board for a workflow with a state renamed and one added (S-0753)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const card = (id: string, status: string, type = 'story') => ({
		id,
		type,
		title: id,
		nature: 'feature',
		status,
		blocked: false,
		age_seconds: 0
	});
	let posts: { url: string; body: Record<string, unknown> }[];
	let refuse: string | null;
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		narrowScreen();
		localStorage.clear();
		for (const t of itemTypes) boardTypes.set(t, true);
		boardNatures.shown = new BoardNatures().shown;
		posts = [];
		refuse = null;
		api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
			if (init?.method === 'POST') {
				const body = JSON.parse(init.body ?? '{}');
				posts.push({ url, body });
				if (refuse) return { ok: false, statusText: 'Bad', json: async () => ({ error: refuse }) };
				return answer({ id: url.split('/')[3], status: body.to, warnings: [] });
			}
			if (url === '/api/board')
				return answer({
					...testingFlow,
					wip_limits: { ready: 5, doing: 2, testing: 4, review: 3 },
					order: [],
					writable: true,
					columns: {
						backlog: [card('S-0001', 'backlog')],
						doing: [card('S-0002', 'doing')],
						testing: [card('S-0003', 'testing'), card('S-0004', 'testing')],
						review: [card('S-0005', 'review')]
					}
				});
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			return answer({ enabled: false });
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
		localStorage.clear();
		laneCollapse.setLanes(baselineFlow.lanes);
		laneCollapse.open = new LaneCollapse(baselineFlow.lanes).open;
	});
	const open = async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
	};
	const lane = (name: string) => document.querySelector<HTMLElement>(`[data-lane="${name}"]`)!;
	const rightClick = (el: Element) => {
		const init = { bubbles: true, cancelable: true, button: 2, clientX: 40, clientY: 50 };
		el.dispatchEvent(new MouseEvent('contextmenu', init));
		flushSync();
	};
	const labels = (menu: string) => {
		const items = document.querySelectorAll(`[data-testid="${menu}"] [role="menuitem"]`);
		return [...items].map((b) => b.textContent!.trim());
	};
	const escape = () => {
		const menu = document.querySelector('[role="menu"]')!;
		menu.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
		flushSync();
	};
	const drag = (id: string) => {
		const link = document.querySelector(`[data-card="${id}"] a[data-id="${id}"]`)!;
		link.dispatchEvent(new Event('dragstart', { bubbles: true }));
	};
	const takes = (name: string) => {
		const e = new Event('dragover', { bubbles: true, cancelable: true });
		lane(name).dispatchEvent(e);
		return e.defaultPrevented;
	};
	const drop = async (name: string) => {
		lane(name).dispatchEvent(new Event('drop', { bubbles: true, cancelable: true }));
		await settle();
	};

	it('draws its lanes in place, with their titles, WIP limits, and default open lanes', async () => {
		await open();
		const lanes = [...document.querySelectorAll<HTMLElement>('section[data-lane]')];
		expect(lanes.map((l) => l.dataset.lane)).toEqual([
			'backlog',
			'ready',
			'doing',
			'testing',
			'review',
			'done',
			'cancelled'
		]);
		const heading = (name: string) => {
			const text = lane(name).querySelector('h2')!.textContent!;
			return text.replace(/\s+/g, ' ');
		};
		expect(heading('testing')).toContain('testing');
		expect(heading('testing')).toContain('2/4');
		expect(heading('doing')).toContain('1/2');
		const toggles = lanes.map((l) => l.querySelector('h2 > button')!);
		const expanded = toggles.map((t) => t.getAttribute('aria-expanded'));
		expect(expanded).toEqual(['false', 'true', 'true', 'true', 'true', 'false', 'false']);
	});

	it("offers the added lane's moves and limit in its lane menu and its cards' menus", async () => {
		await open();
		rightClick(lane('testing'));
		expect(labels('lane-menu')).toEqual([
			'Create item here',
			'Move stories back to doing…',
			'Change WIP limit…'
		]);
		escape();
		rightClick(lane('review'));
		expect(labels('lane-menu')).toContain('Move stories back to doing…');
		escape();
		rightClick(lane('doing'));
		expect(labels('lane-menu')).toContain('Move stories back to ready…');
		escape();
		rightClick(document.querySelector('[data-card="S-0003"]')!);
		expect(labels('card-menu')).toEqual([
			'Open',
			'Block…',
			'Cancel…',
			'Create item here',
			'Move stories back to doing…',
			'Change WIP limit…'
		]);
		escape();
		// a story in review is cancelled only by a cascade, which is not the operator's to make
		rightClick(document.querySelector('[data-card="S-0005"]')!);
		expect(labels('card-menu')).not.toContain('Cancel…');
	});

	it('takes a card only in a lane a person may move it to, and moves it there', async () => {
		await open();
		drag('S-0002');
		const others = ['backlog', 'ready', 'testing', 'review', 'done', 'cancelled'];
		expect(others.filter(takes)).toEqual(['ready', 'testing', 'review', 'cancelled']);
		await drop('testing');
		expect(posts).toEqual([{ url: '/api/items/S-0002/move', body: { to: 'testing' } }]);
		expect(document.querySelector('[data-testid="board-notice"]')!.textContent).toContain(
			'S-0002 → testing'
		);
		drag('S-0005');
		// review's cancellation is a cascade's, its acceptance the operator's
		const lanes = ['doing', 'testing', 'done', 'cancelled'];
		expect(lanes.filter(takes)).toEqual(['doing', 'done']);
		await drop('cancelled');
		expect(posts).toHaveLength(1);
	});

	it('asks a reason where the transition needs one, and shows the words of a move flai refuses', async () => {
		const prompt = vi.fn(() => 'tests missing');
		vi.stubGlobal('prompt', prompt);
		await open();
		drag('S-0003');
		await drop('doing');
		expect(prompt).not.toHaveBeenCalled();
		expect(posts.at(-1)).toEqual({ url: '/api/items/S-0003/move', body: { to: 'doing' } });
		refuse = 'rule: S-0005 has no task after';
		drag('S-0005');
		await drop('doing');
		expect(prompt).toHaveBeenCalledTimes(1);
		expect(posts.at(-1)).toEqual({
			url: '/api/items/S-0005/move',
			body: { to: 'doing', reason: 'tests missing' }
		});
		const notice = document.querySelector('[data-testid="board-notice"]')!;
		expect(notice.textContent).toBe('rule: S-0005 has no task after');
		expect(notice.parentElement!.getAttribute('role')).toBe('alert');
	});

	it('moves stories back to the renamed lane from the lane menu, asking why from review', async () => {
		await open();
		rightClick(lane('review'));
		document.querySelector<HTMLButtonElement>('[role="menuitem"][data-action="back"]')!.click();
		await settle();
		expect(document.querySelector('[data-testid="lane-move"] h2')!.textContent).toContain(
			'from review to doing'
		);
		expect(document.querySelector('[data-testid="lane-move-reason"]')).not.toBeNull();
		document.querySelector<HTMLButtonElement>('[data-testid="lane-move"] button')!.click();
		await settle();
		rightClick(lane('testing'));
		document.querySelector<HTMLButtonElement>('[role="menuitem"][data-action="back"]')!.click();
		await settle();
		expect(document.querySelector('[data-testid="lane-move-reason"]')).toBeNull();
	});
});

// S-0875: a run of the planner under way on a backlog story or an epic draws the planner's dot,
// pulsing, on that card, from agent.status's roles as /api/host-agent passes them on
describe("the planner's dot on the items it plans (S-0875)", () => {
	let c: ReturnType<typeof mount> | undefined;
	const card = (id: string, type: string) => ({
		id,
		type,
		title: id,
		nature: 'feature',
		status: 'backlog',
		blocked: false,
		age_seconds: 0
	});
	const planRun = (item: string) => ({
		item,
		role: 'plan',
		command: 'claude',
		agent: `planner-${item}`,
		started: '2026-12-06T07:00:00Z'
	});
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		for (const t of itemTypes) boardTypes.set(t, true);
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board')
				return answer({
					...board,
					columns: {
						backlog: [card('E-0001', 'epic'), card('S-0001', 'story'), card('S-0002', 'story')]
					}
				});
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			return answer({
				enabled: true,
				state: {
					command: 'claude',
					stories: {},
					roles: {
						planner: {
							name: 'planner',
							role: 'plan',
							path: 'design/workflows/roles/planner.md',
							action: { name: 'plan', enabled: true },
							held: false,
							indicator: { hue: 'blue', icon: 'brain', label: 'planning' },
							running: [planRun('S-0001'), planRun('E-0001')]
						}
					}
				}
			});
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
	});

	it('draws it, pulsing, on the backlog story and the epic a run is on, and on no other card', async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
		const dots = (id: string) =>
			[
				...document.querySelectorAll<HTMLElement>(`[data-card="${id}"] [data-testid="agent-dot"]`)
			].map((d) => ({
				key: d.dataset.indicator,
				hue: d.dataset.hue,
				brain: !!d.querySelector('svg')?.getAttribute('class')?.includes('lucide-brain'),
				label: d.getAttribute('aria-label')?.split(':')[0],
				pulses: d.classList.contains('motion-safe:animate-pulse')
			}));
		const planner = {
			key: 'role:planner',
			hue: 'blue',
			brain: true,
			label: 'planning',
			pulses: true
		};
		expect(dots('S-0001')).toEqual([planner]);
		expect(dots('E-0001')).toEqual([planner]);
		expect(document.querySelector('[data-card="S-0002"]')).not.toBeNull();
		expect(dots('S-0002')).toEqual([]);
	});
});

// S-0814, criterion 3: a lane whose state has runs says what entering it runs, below its counts
describe("a lane's runs below its title (S-0814)", () => {
	let c: ReturnType<typeof mount> | undefined;
	let flow: typeof baselineFlow;
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board') return answer({ ...board, ...flow });
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			return answer({ enabled: false });
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
		localStorage.clear();
		laneCollapse.setLanes(baselineFlow.lanes);
		laneCollapse.open = new LaneCollapse(baselineFlow.lanes).open;
	});
	const open = async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
	};
	const runs = () =>
		Object.fromEntries(
			[...document.querySelectorAll<HTMLElement>('section[data-lane]')].map((l) => {
				const r = l.querySelector<HTMLElement>('[data-testid="lane-runs"]');
				return [l.dataset.lane, r && { short: r.textContent!.trim(), long: r.title }];
			})
		);

	it("says in the baseline's review heading that it deploys and checks", async () => {
		flow = baselineFlow;
		await open();
		expect(runs()).toEqual({
			backlog: null,
			ready: null,
			'in-progress': null,
			review: {
				short: 'runs deploy, checks',
				long: "A story entering review runs the cluster's deploy and checks."
			},
			done: null,
			cancelled: null
		});
		const review = document.querySelector('[data-lane="review"]')!;
		const r = review.querySelector<HTMLElement>('[data-testid="lane-runs"]')!;
		expect(r.closest('h2 > button')).not.toBeNull();
		expect(r.previousElementSibling?.getAttribute('data-testid')).toBe('lane-counts');
		expect(r.getAttribute('aria-label')).toBe(r.title);
	});

	it('names the suites of an added lane, and nothing for a renamed one with no runs', async () => {
		const testing = {
			...testingFlow.lanes[3],
			runs: { suites: { names: ['behavior', 'integration'] }, kluster: ['deploy', 'checks'] }
		};
		const review = { ...testingFlow.lanes[4], runs: { suites: { all: true } } };
		flow = {
			...testingFlow,
			lanes: [...testingFlow.lanes.slice(0, 3), testing, review, ...testingFlow.lanes.slice(5)]
		};
		await open();
		expect(runs()).toEqual({
			backlog: null,
			ready: null,
			doing: null,
			testing: {
				short: 'runs behavior, integration · deploy, checks',
				long: "A story entering testing runs the suites behavior and integration, and the cluster's deploy and checks."
			},
			review: { short: 'runs every suite', long: 'A story entering review runs every suite.' },
			done: null,
			cancelled: null
		});
	});
});

// S-1013: the validating lane, a state of the waiting kind with a WIP limit after review, is laid out
// in place with its limit, offers its limit in its lane menu as any limited state does (S-0756), and
// its card names its state job's step; an approved story in review says who approved it and its
// place in the line, which board.ts puts on its card from board.get's lane.
describe('a board for a workflow with the validating lane (S-1013)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const story = (id: string, status: string, more: object = {}) => ({
		id,
		type: 'story',
		title: id,
		nature: 'feature',
		status,
		blocked: false,
		age_seconds: 0,
		...more
	});
	const validating = {
		name: 'validating',
		title: 'Validating',
		kind: 'waiting',
		wip_limit: 2,
		takes_limit: true,
		runs: { suites: { names: ['integration', 'smoke'] }, kluster: ['deploy', 'checks'] }
	};
	const lanes = [...baselineFlow.lanes.slice(0, 4), validating, ...baselineFlow.lanes.slice(4)];
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		localStorage.clear();
		for (const t of itemTypes) boardTypes.set(t, true);
		boardNatures.shown = new BoardNatures().shown;
		api.mockImplementation(async (url: string) => {
			if (url === '/api/board')
				return answer({
					lanes,
					transitions: baselineFlow.transitions,
					wip_limits: { ready: 5, 'in-progress': 2, review: 3, validating: 2 },
					order: [],
					writable: true,
					columns: {
						review: [
							story('S-0002', 'review', {
								approval: {
									lane: 'validating',
									by: 'olive',
									at: '2026-12-18T09:00:00Z',
									place: 1,
									eligible: true
								}
							}),
							story('S-0003', 'review')
						],
						validating: [
							story('S-0001', 'validating', {
								lane_step: { step: 'suites', name: 'integration', job: 'st-1' }
							})
						]
					}
				});
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			return answer({ enabled: false });
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
		localStorage.clear();
		laneCollapse.setLanes(baselineFlow.lanes);
		laneCollapse.open = new LaneCollapse(baselineFlow.lanes).open;
	});
	const open = async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
	};
	const lane = (name: string) => document.querySelector<HTMLElement>(`[data-lane="${name}"]`)!;
	const labels = () => {
		const items = document.querySelectorAll('[data-testid="lane-menu"] [role="menuitem"]');
		return [...items].map((b) => b.textContent!.trim());
	};

	it('lays validating out between review and done, with its WIP count against its limit', async () => {
		await open();
		const shown = [...document.querySelectorAll<HTMLElement>('section[data-lane]')];
		expect(shown.map((l) => l.dataset.lane)).toEqual([
			'backlog',
			'ready',
			'in-progress',
			'review',
			'validating',
			'done',
			'cancelled'
		]);
		const heading = lane('validating').querySelector('h2')!.textContent!.replace(/\s+/g, ' ');
		expect(heading).toContain('Validating');
		expect(heading).toContain('1/2');
	});

	it('offers the limit in its lane menu, as for any limited state', async () => {
		await open();
		lane('validating').dispatchEvent(
			new MouseEvent('contextmenu', { bubbles: true, cancelable: true, button: 2 })
		);
		flushSync();
		expect(labels()).toContain('Change WIP limit…');
	});

	it('names the step of the card in the lane, and the approval and place of the approved card in review', async () => {
		await open();
		const inLane = lane('validating').querySelector('[data-testid="lane-step"]')!;
		expect(inLane.textContent).toBe('running integration');
		// the card's wrapper: its details sit beside its link, not in it (S-1052)
		const card = (id: string) => document.querySelector(`[data-card="${id}"]`)!;
		expect(card('S-0002').querySelector('[data-testid="approval"]')!.textContent).toBe(
			'approved by olive, 1st in line'
		);
		expect(card('S-0003').querySelector('[data-testid="approval"]')).toBeNull();
		expect(card('S-0003').querySelector('[data-testid="lane-step"]')).toBeNull();
	});
});

// S-1052: the pull order line beside the heading and the answer to a reorder link each story.
describe('the pull order links each story (S-1052)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const card = (id: string) => ({
		id,
		type: 'story',
		title: id,
		nature: 'feature',
		status: 'ready',
		blocked: false,
		age_seconds: 0
	});
	beforeEach(() => {
		resetForTests();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		narrowScreen();
		localStorage.clear();
		for (const t of itemTypes) boardTypes.set(t, true);
		boardNatures.shown = new BoardNatures().shown;
		api.mockImplementation(async (url: string, init?: { method?: string }) => {
			if (init?.method === 'POST')
				return answer({ status: 'reordered', sequence: ['S-0012', 'S-0011'] });
			if (url === '/api/board')
				return answer({
					...baselineFlow,
					wip_limits: {},
					order: ['S-0011', 'S-0012'],
					writable: true,
					columns: { ready: [card('S-0011'), card('S-0012')] }
				});
			if (url === '/api/publish') return answer({ plans: [], push_enabled: false });
			return answer({ enabled: false });
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
		localStorage.clear();
	});
	// this file stands resolve() in for the route itself, so an ID link's href is its route
	const linked = (under: string) =>
		[...document.querySelectorAll<HTMLAnchorElement>(`${under} a[data-id]`)].map((a) => [
			a.dataset.id,
			a.getAttribute('href')
		]);

	it('links each story in the pull order line', async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
		const line = document.querySelector('[data-testid="pull-order"]')!;
		expect(line.textContent).toBe('pull order: S-0011, S-0012');
		expect(linked('[data-testid="pull-order"]')).toEqual([
			['S-0011', '/items/[id]'],
			['S-0012', '/items/[id]']
		]);
	});

	it('links each story in the answer to a reorder', async () => {
		c = mount(BoardPage, { target: document.body });
		await settle();
		document.querySelector<HTMLButtonElement>('button[data-step="up"][data-for="S-0012"]')!.click();
		await settle();
		expect(api).toHaveBeenCalledWith('/api/items/S-0012/order', expect.anything());
		const notice = document.querySelector('[data-testid="board-notice"]')!;
		expect(notice.textContent).toBe('reordered: S-0012, S-0011');
		expect(linked('[data-testid="board-notice"]')).toEqual([
			['S-0012', '/items/[id]'],
			['S-0011', '/items/[id]']
		]);
	});
});
