import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import Threads from './Threads.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string>) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

// The page's live events, as listen() would deliver them, with no wait for changes to settle.
const events = vi.hoisted(() => ({ heard: [] as { change?: (path: string) => void }[] }));
vi.mock('$lib/events', () => ({
	listen: (l: { change?: (path: string) => void }) => {
		events.heard.push(l);
		return () => events.heard.splice(events.heard.indexOf(l), 1);
	},
	follow: (_kinds: string[], f: () => void) => {
		const l = { change: () => f() };
		events.heard.push(l);
		return () => events.heard.splice(events.heard.indexOf(l), 1);
	}
}));
const changed = (path: string) => events.heard.forEach((l) => l.change?.(path));

const settle = async () => {
	for (let i = 0; i < 6; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};

const thread = (text: string) => ({
	id: 'TH-0001',
	title: 'A question',
	anchor: { path: 'wip/kanban/stories/S-0001-x.md', item: 'S-0001' },
	status: 'open',
	participants: ['agent'],
	updated: '2026-09-26T07:00:00Z',
	entries: [{ at: '2026-09-26T07:00:00Z', author: 'agent', text }]
});

const scrollIntoView = Element.prototype.scrollIntoView;
// The link in a thread's header to what it is anchored on, not its permalink or an ID in its title.
const anchorLink = 'header a:not([data-testid="id-link"])';
const idLinks = (el: Element) => [
	...el.querySelectorAll<HTMLAnchorElement>('[data-testid="id-link"]')
];
const resolvedBox = () =>
	document.querySelector('section label input[type="checkbox"]') as HTMLInputElement;

describe('Threads', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		Element.prototype.scrollIntoView = scrollIntoView;
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});

	it('renders an entry as markdown, not as raw text (S-0126)', async () => {
		const text =
			'Pick one:\n\n1. **Hold** at pull, see `touches`.\n2. Read [the survey](design/system/agent-coordination.md).\n';
		api.mockResolvedValue({ ok: true, json: async () => [thread(text)] });
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();

		const entry = document.querySelector('article li')!;
		expect(entry.querySelectorAll('ol > li')).toHaveLength(2);
		expect(entry.querySelector('strong')?.textContent).toBe('Hold');
		expect(entry.querySelector('code')?.textContent).toBe('touches');
		expect(entry.querySelector('a')?.getAttribute('href')).toBe(
			'/docs/design/system/agent-coordination.md'
		);
		expect(entry.textContent).not.toContain('**');
	});

	it("lists the threads of the items also names after the item's own, each linking its item (S-1066)", async () => {
		const onTask = {
			...thread('On the task'),
			id: 'TH-0002',
			anchor: { path: 'wip/kanban/tasks/T-0002-x.md', item: 'T-0002' }
		};
		api.mockImplementation(async (url: string) => ({
			ok: true,
			json: async () =>
				url === '/api/threads?on=S-0001'
					? [thread('On the story')]
					: url === '/api/threads?on=T-0002'
						? [onTask, thread('read twice')]
						: []
		}));
		c = mount(Threads, { target: document.body, props: { on: 'S-0001', also: ['T-0002'] } });
		await settle();
		expect(api.mock.calls.map(([u]) => u)).toEqual([
			'/api/threads?on=S-0001',
			'/api/threads?on=T-0002'
		]);
		expect(document.body.textContent).toContain('1 of 2');
		(document.querySelector('[aria-label="next thread"]') as HTMLButtonElement).click();
		flushSync();
		const shown = document.querySelector('article')!;
		expect(shown.getAttribute('data-thread')).toBe('TH-0002');
		expect(shown.querySelector(anchorLink)?.textContent).toBe('T-0002');
	});

	it("sets the operator's entries apart from agents' by side and colour (S-0127)", async () => {
		const t = {
			...thread('A question for you.'),
			entries: [
				{
					at: '2026-09-26T07:00:00Z',
					author: 'agent-S-0001',
					text: 'A question for you.',
					operator: false
				},
				{ at: '2026-09-26T07:05:00Z', author: 'alex', text: 'Yes, do that.', operator: true }
			]
		};
		api.mockResolvedValue({ ok: true, json: async () => [t] });
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();

		const [agent, operator] = [...document.querySelectorAll('article > ol > li')] as HTMLElement[];
		expect(agent.dataset.from).toBe('agent');
		expect(agent.className).toContain('items-start');
		expect(agent.querySelector('.prose')!.className).toContain('bg-raised');
		expect(operator.dataset.from).toBe('operator');
		expect(operator.className).toContain('items-end');
		expect(operator.querySelector('.prose')!.className).toContain('bg-primary-soft');
		expect(operator.textContent).toContain('alex');
		// each entry's time in the local zone (S-0329): the tests run in New York
		expect(agent.querySelector('.font-mono')!.textContent).toBe('2026-09-26 03:00 EDT');
		expect(operator.querySelector('.font-mono')!.textContent).toBe('2026-09-26 03:05 EDT');
		expect(document.body.textContent).not.toContain('2026-09-26T07');
	});

	const numbered = (n: number) => ({
		...thread(`Question ${n}.`),
		id: `TH-000${n}`,
		title: `Q${n}`
	});
	const pagers = () => [...document.querySelectorAll('nav[data-pager]')] as HTMLElement[];
	const arrow = (pager: HTMLElement, which: 'previous' | 'next') =>
		pager.querySelector(`button[aria-label="${which} thread"]`) as HTMLButtonElement;

	it('shows a reply as soon as the project says its thread changed, and stops listening once gone (S-0154)', async () => {
		api.mockResolvedValue({ ok: true, json: async () => [thread('Which port?')] });
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();
		expect(document.querySelectorAll('article > ol > li')).toHaveLength(1);

		const answered = {
			...thread('Which port?'),
			status: 'answered',
			entries: [
				...thread('Which port?').entries,
				{ at: '2026-09-26T07:05:00Z', author: 'alex', text: 'Use port 8080.', operator: true }
			]
		};
		api.mockResolvedValue({ ok: true, json: async () => [answered] });
		changed('wip/threads/TH-0001-a-question.md');
		await settle();
		const entries = document.querySelectorAll('article > ol > li');
		expect(entries).toHaveLength(2);
		expect(entries[1].textContent).toContain('Use port 8080.');
		expect(document.querySelector('article header')!.textContent).toContain('answered');

		unmount(c);
		c = undefined;
		expect(events.heard).toHaveLength(0);
	});

	describe("the agent working on the operator's reply (S-0154)", () => {
		const replied = (status = 'answered') => ({
			...thread('Which port?'),
			status,
			entries: [
				{ at: '2026-09-26T07:00:00Z', author: 'agent-S-0001', text: 'Which port?' },
				{ at: '2026-09-26T07:05:00Z', author: 'alex', text: 'Use port 8080.', operator: true }
			]
		});
		const run = {
			story: 'S-0001',
			command: 'claude',
			agent: 'agent-S-0001',
			started: '2026-09-26T06:00:00Z'
		};
		const shown = async (t: unknown, agent?: unknown) => {
			api.mockResolvedValue({ ok: true, json: async () => [t] });
			c = mount(Threads, { target: document.body, props: { on: 'S-0001', agent } as never });
			await settle();
			return document.querySelector<HTMLElement>('[data-testid="agent-working"]');
		};

		it("shows a moving line on the agent's side while the agent works after a reply", async () => {
			const line = await shown(replied(), { state: 'working', run });
			expect(line).not.toBeNull();
			expect(line!.getAttribute('role')).toBe('status');
			expect(line!.textContent).toContain('agent-S-0001 is working on your reply');
			const dots = line!.querySelectorAll('[aria-hidden="true"] > span');
			expect(dots).toHaveLength(3);
			expect(dots[0].className).toContain('motion-safe:animate-bounce');
		});

		it('shows it while flai starts again the agent that ended asking this thread', async () => {
			const ended = { ...run, ended: '2026-09-26T07:01:00Z' };
			expect(
				await shown(replied(), { state: 'waiting', thread: 'TH-0001', run: ended })
			).not.toBeNull();
		});

		it("shows nothing after an agent's entry, on a resolved thread, or with no agent", async () => {
			expect(await shown(thread('Which port?'), { state: 'working', run })).toBeNull();
			unmount(c!);
			expect(await shown(replied('resolved'), { state: 'working', run })).toBeNull();
			unmount(c!);
			expect(await shown(replied())).toBeNull();
			unmount(c!);
			// waiting on another question, or finished: not at work on this reply
			expect(await shown(replied(), { state: 'waiting', thread: 'TH-0002', run })).toBeNull();
			unmount(c!);
			expect(await shown(replied(), { state: 'worked', run })).toBeNull();
		});
	});

	it('shows one thread at a time with its place above and below (S-0133)', async () => {
		api.mockResolvedValue({ ok: true, json: async () => [1, 2, 3].map(numbered) });
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();

		expect(document.querySelectorAll('article')).toHaveLength(1);
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0001');
		const [above, below] = pagers();
		expect(above.dataset.pager).toBe('above');
		expect(below.dataset.pager).toBe('below');
		expect(above.compareDocumentPosition(document.querySelector('article')!)).toBe(
			Node.DOCUMENT_POSITION_FOLLOWING
		);
		for (const p of [above, below]) {
			expect(p.querySelector('span')!.textContent).toBe('1 of 3');
			expect(arrow(p, 'previous').disabled).toBe(true);
			expect(arrow(p, 'next').disabled).toBe(false);
		}
	});

	it('reads previous, the count, then next, with the upper pager beside the heading (S-0153)', async () => {
		api.mockResolvedValue({ ok: true, json: async () => [1, 2, 3].map(numbered) });
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();

		const [above, below] = pagers();
		for (const p of [above, below])
			expect([...p.children].map((e) => e.getAttribute('aria-label') ?? e.textContent)).toEqual([
				'previous thread',
				'1 of 3',
				'next thread'
			]);
		expect(above.parentElement!.querySelector('h2')!.textContent).toBe('Threads');
	});

	it("pages with the left and right arrow keys on a pager's arrows, and stops at the ends (S-0153)", async () => {
		api.mockResolvedValue({ ok: true, json: async () => [1, 2, 3].map(numbered) });
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();

		const press = (p: HTMLElement, key: string) => {
			const e = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true });
			(p.querySelector('button:not(:disabled)') as HTMLButtonElement).dispatchEvent(e);
			flushSync();
			return e;
		};
		const shownId = () => document.querySelector('article')!.dataset.thread;
		expect(press(pagers()[0], 'ArrowRight').defaultPrevented).toBe(true);
		expect(shownId()).toBe('TH-0002');
		press(pagers()[1], 'ArrowRight');
		press(pagers()[1], 'ArrowRight');
		expect(shownId()).toBe('TH-0003');
		press(pagers()[0], 'ArrowLeft');
		expect(shownId()).toBe('TH-0002');
		expect(press(pagers()[0], 'Enter').defaultPrevented).toBe(false);
		expect(shownId()).toBe('TH-0002');
	});

	it('moves between threads with the arrows, above or below, and stops at the ends (S-0133)', async () => {
		api.mockResolvedValue({ ok: true, json: async () => [1, 2, 3].map(numbered) });
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();

		arrow(pagers()[0], 'next').click();
		flushSync();
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0002');
		expect(document.querySelector('article')!.textContent).toContain('Question 2.');
		arrow(pagers()[1], 'next').click();
		flushSync();
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0003');
		for (const p of pagers()) {
			expect(p.querySelector('span')!.textContent).toBe('3 of 3');
			expect(arrow(p, 'next').disabled).toBe(true);
		}
		arrow(pagers()[1], 'previous').click();
		flushSync();
		expect(pagers()[0].querySelector('span')!.textContent).toBe('2 of 3');
	});

	it('keeps the thread being read when the list reloads, and its place when it leaves (S-0133)', async () => {
		let list = [1, 2, 3].map(numbered);
		api.mockImplementation(async (path: string) => ({
			ok: true,
			json: async () => (path.startsWith('/api/threads?') ? list : {})
		}));
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();
		arrow(pagers()[0], 'next').click();
		flushSync();

		// A reply reloads the list; a new thread ahead of this one must not move the reader.
		list = [numbered(4), ...list];
		const input = document.querySelector('article input') as HTMLInputElement;
		input.value = 'ok';
		input.dispatchEvent(new Event('input'));
		(document.querySelector('article form') as HTMLFormElement).requestSubmit();
		await settle();
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0002');
		expect(pagers()[0].querySelector('span')!.textContent).toBe('3 of 4');

		// Resolving it drops it from the list: the thread now in its place is shown.
		list = list.filter((t) => t.id !== 'TH-0002');
		(
			[...document.querySelectorAll('article button')].find(
				(b) => b.textContent === 'resolve'
			) as HTMLButtonElement
		).click();
		await settle();
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0003');
		expect(pagers()[0].querySelector('span')!.textContent).toBe('3 of 3');
	});

	it('shows a thread just opened (S-0133)', async () => {
		let list = [1, 2].map(numbered);
		api.mockImplementation(async (path: string, init?: { method?: string }) => {
			if (init?.method === 'POST') {
				list = [...list, numbered(3)];
				return { ok: true, json: async () => ({ id: 'TH-0003' }) };
			}
			return { ok: true, json: async () => list };
		});
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();

		(
			[...document.querySelectorAll('button')].find(
				(b) => b.textContent === 'new thread'
			) as HTMLButtonElement
		).click();
		flushSync();
		const form = document.querySelector('section > form') as HTMLFormElement;
		for (const [sel, value] of [
			['input', 'Q3'],
			['textarea', 'Question 3.']
		]) {
			const el = form.querySelector(sel) as HTMLInputElement;
			el.value = value;
			el.dispatchEvent(new Event('input'));
		}
		form.requestSubmit();
		await settle();
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0003');
		expect(pagers()[0].querySelector('span')!.textContent).toBe('3 of 3');
	});

	const long = (n: number, entries: number) => ({
		...numbered(n),
		entries: Array.from({ length: entries }, (_, i) => ({
			at: `2026-09-26T07:0${i}:00Z`,
			author: i % 2 ? 'alex' : 'agent',
			text: `Entry ${i + 1}.`
		}))
	});
	const entryTexts = () =>
		[...document.querySelectorAll('article > ol > li .prose')].map((e) => e.textContent!.trim());
	const toggle = () => document.querySelector('article button[data-earlier]') as HTMLButtonElement;

	it('shows a long thread by its last two entries, the earlier ones behind a toggle (S-0153)', async () => {
		api.mockResolvedValue({ ok: true, json: async () => [long(1, 5), long(2, 3)] });
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();

		expect(entryTexts()).toEqual(['Entry 4.', 'Entry 5.']);
		expect(toggle().textContent).toBe('show 3 earlier entries');
		expect(toggle().getAttribute('aria-expanded')).toBe('false');
		toggle().click();
		flushSync();
		expect(entryTexts()).toEqual(['Entry 1.', 'Entry 2.', 'Entry 3.', 'Entry 4.', 'Entry 5.']);
		expect(toggle().textContent).toBe('hide earlier entries');
		expect(toggle().getAttribute('aria-expanded')).toBe('true');

		// Each thread keeps its own choice while paging.
		arrow(pagers()[0], 'next').click();
		flushSync();
		expect(entryTexts()).toEqual(['Entry 2.', 'Entry 3.']);
		expect(toggle().textContent).toBe('show 1 earlier entry');
		arrow(pagers()[0], 'previous').click();
		flushSync();
		expect(entryTexts()).toHaveLength(5);
		toggle().click();
		flushSync();
		expect(entryTexts()).toEqual(['Entry 4.', 'Entry 5.']);
	});

	it('shows every entry of a thread of two, with no toggle (S-0153)', async () => {
		api.mockResolvedValue({ ok: true, json: async () => [long(1, 2)] });
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();

		expect(entryTexts()).toEqual(['Entry 1.', 'Entry 2.']);
		expect(toggle()).toBeNull();
	});

	it('opens on the thread a link names and brings it into view (S-0155)', async () => {
		const scroll = vi.fn();
		Element.prototype.scrollIntoView = scroll;
		let list = [1, 2, 3].map(numbered);
		api.mockImplementation(async (path: string) => ({
			ok: true,
			json: async () => (path.startsWith('/api/threads?') ? list : {})
		}));
		c = mount(Threads, { target: document.body, props: { on: 'S-0001', select: 'TH-0002' } });
		await settle();

		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0002');
		for (const p of pagers()) expect(p.querySelector('span')!.textContent).toBe('2 of 3');
		expect(scroll).toHaveBeenCalledTimes(1);
		expect(scroll.mock.instances[0]).toBe(document.querySelector('section[data-threads]'));
		// S-1053: its ID in the header is its permalink, and a title with no ID reads as it did
		const header = document.querySelector('article header')!;
		const [permalink, ...more] = idLinks(header);
		expect(permalink.textContent).toBe('TH-0002');
		expect(permalink.getAttribute('href')).toBe('/threads?thread=TH-0002');
		expect(more).toEqual([]);
		expect(header.querySelector('[data-testid="log-text"]')!.textContent).toBe('Q2');
		// found among the open ones, so the resolved ones are not read
		expect(api.mock.calls.some(([u]) => String(u).includes('all=1'))).toBe(false);
		expect(resolvedBox().checked).toBe(false);

		// Paging away and a reload keep the reader where they went, not where the link pointed.
		arrow(pagers()[0], 'next').click();
		flushSync();
		list = [...list, numbered(4)];
		const input = document.querySelector('article input') as HTMLInputElement;
		input.value = 'ok';
		input.dispatchEvent(new Event('input'));
		(document.querySelector('article form') as HTMLFormElement).requestSubmit();
		await settle();
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0003');
		expect(scroll).toHaveBeenCalledTimes(1);
	});

	it('opens on the first thread when the one a link names is not there (S-0155)', async () => {
		api.mockResolvedValue({ ok: true, json: async () => [1, 2].map(numbered) });
		c = mount(Threads, { target: document.body, props: { on: 'S-0001', select: 'TH-0009' } });
		await settle();

		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0001');
		// S-1053: the resolved ones are read once to look for it, and, not there either, the page
		// stays on the open ones with show resolved off
		expect(api.mock.calls.map(([u]) => u)).toEqual([
			'/api/threads?on=S-0001',
			'/api/threads?on=S-0001&all=1'
		]);
		expect(resolvedBox().checked).toBe(false);
		expect(pagers()[0].querySelector('span')!.textContent).toBe('1 of 2');
		changed('wip/threads/TH-0001-x.md');
		await settle();
		expect(api.mock.calls.filter(([u]) => String(u).includes('all=1'))).toHaveLength(1);
	});

	// S-1053: a link to a resolved thread opens it, turning show resolved on once.
	const resolvedThread = { ...numbered(3), status: 'resolved' };
	const byQuery = (resolvedRead: () => unknown) => async (path: string) =>
		path.endsWith('all=1') ? resolvedRead() : { ok: true, json: async () => [1, 2].map(numbered) };

	it('opens a resolved thread a link names, turning show resolved on once (S-1053)', async () => {
		const scroll = vi.fn();
		Element.prototype.scrollIntoView = scroll;
		api.mockImplementation(
			byQuery(() => ({
				ok: true,
				json: async () => [...[1, 2].map(numbered), resolvedThread]
			}))
		);
		c = mount(Threads, { target: document.body, props: { on: 'S-0001', select: 'TH-0003' } });
		await settle();

		const shown = document.querySelector('article')!;
		expect(shown.dataset.thread).toBe('TH-0003');
		expect(shown.querySelector('header')!.textContent).toContain('resolved');
		expect(idLinks(shown.querySelector('header')!)[0].getAttribute('href')).toBe(
			'/threads?thread=TH-0003'
		);
		expect(resolvedBox().checked).toBe(true);
		expect(pagers()[0].querySelector('span')!.textContent).toBe('3 of 3');
		expect(scroll).toHaveBeenCalledTimes(1);

		// once: the reader turning it off again is not overruled
		resolvedBox().click();
		await settle();
		expect(resolvedBox().checked).toBe(false);
		expect(document.querySelector('article')!.dataset.thread).not.toBe('TH-0003');
	});

	it('looks for a link’s resolved thread again when the item it is on changes (S-1053)', async () => {
		// the item page keeps this component from item to item, and the link's ID with it
		api.mockImplementation(async (path: string) => ({
			ok: true,
			json: async () =>
				path.includes('on=S-0002') && path.endsWith('all=1')
					? [numbered(4), resolvedThread]
					: path.includes('on=S-0002')
						? [numbered(4)]
						: [1, 2].map(numbered)
		}));
		const props = $state({ on: 'S-0001', select: 'TH-0003' });
		c = mount(Threads, { target: document.body, props });
		await settle();
		// not on S-0001, open or resolved
		expect(api).toHaveBeenCalledWith('/api/threads?on=S-0001&all=1');
		expect(resolvedBox().checked).toBe(false);

		props.on = 'S-0002';
		await settle();
		await settle();
		expect(api).toHaveBeenCalledWith('/api/threads?on=S-0002&all=1');
		expect(resolvedBox().checked).toBe(true);
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0003');
	});

	it('passes over a read for the item it was on that answers after the item changed (S-1053)', async () => {
		let release: (v: unknown) => void = () => {};
		const late = new Promise((r) => (release = r));
		api.mockImplementation(async (path: string) =>
			path.includes('on=S-0002')
				? { ok: true, json: async () => [numbered(4)] }
				: (late as Promise<unknown>)
		);
		const props = $state({ on: 'S-0001' });
		c = mount(Threads, { target: document.body, props });
		await settle();
		props.on = 'S-0002';
		await settle();
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0004');

		// S-0001's read answers now: the list stays S-0002's
		release({ ok: true, json: async () => [1, 2].map(numbered) });
		await settle();
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0004');
		expect(pagers()).toEqual([]);
	});

	it('passes over a look for a resolved thread that answers after the item changed (S-1053)', async () => {
		let release: (v: unknown) => void = () => {};
		const late = new Promise((r) => (release = r));
		api.mockImplementation(async (path: string) =>
			path === '/api/threads?on=S-0001&all=1'
				? (late as Promise<unknown>)
				: {
						ok: true,
						json: async () => (path.includes('S-0002') ? [numbered(4)] : [1, 2].map(numbered))
					}
		);
		const props = $state({ on: 'S-0001', select: 'TH-0003' });
		c = mount(Threads, { target: document.body, props });
		await settle();
		expect(api).toHaveBeenCalledWith('/api/threads?on=S-0001&all=1');
		props.on = 'S-0002';
		await settle();

		// S-0001's look answers now, with the thread: S-0002 has no TH-0003, so nothing turns on
		release({ ok: true, json: async () => [...[1, 2].map(numbered), resolvedThread] });
		await settle();
		expect(resolvedBox().checked).toBe(false);
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0004');
	});

	it('keeps the open threads listed when the read of the resolved ones fails (S-1053)', async () => {
		api.mockImplementation(byQuery(() => ({ ok: false, json: async () => ({}) })));
		c = mount(Threads, { target: document.body, props: { on: 'S-0001', select: 'TH-0003' } });
		await settle();

		expect(api).toHaveBeenCalledWith('/api/threads?on=S-0001&all=1');
		expect(document.querySelector('article')!.dataset.thread).toBe('TH-0001');
		expect(pagers()[0].querySelector('span')!.textContent).toBe('1 of 2');
		expect(resolvedBox().checked).toBe(false);
	});

	it('links an ID its title names, beside its permalink (S-1053)', async () => {
		api.mockResolvedValue({
			ok: true,
			json: async () => [{ ...numbered(1), title: 'Plan for E-0044' }]
		});
		c = mount(Threads, { target: document.body });
		await settle();

		const header = document.querySelector('article header')!;
		expect(idLinks(header).map((a) => [a.textContent, a.getAttribute('href')])).toEqual([
			['TH-0001', '/threads?thread=TH-0001'],
			['E-0044', '/items/E-0044']
		]);
		expect(header.querySelector('[data-testid="log-text"]')!.textContent).toBe('Plan for E-0044');
	});

	it('shows no pager for a single thread (S-0133)', async () => {
		api.mockResolvedValue({ ok: true, json: async () => [numbered(1)] });
		c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
		await settle();

		expect(document.querySelectorAll('article')).toHaveLength(1);
		expect(pagers()).toHaveLength(0);
	});

	// S-0173: the threads page shows every thread, each linking to what it is anchored on.
	it('without an anchor, lists every thread, links each to its anchor, and starts none', async () => {
		api.mockResolvedValue({
			ok: true,
			json: async () => [
				thread('on a story'),
				{
					...numbered(2),
					anchor: { path: 'design/issues/I-0027-a.md', heading: 'Instances' }
				}
			]
		});
		c = mount(Threads, { target: document.body, props: { writable: true } });
		await settle();

		expect(api).toHaveBeenCalledWith('/api/threads');
		expect(document.querySelector('section')!.dataset.threads).toBe('all');
		expect([...document.querySelectorAll('button')].map((b) => b.textContent)).not.toContain(
			'new thread'
		);
		expect(document.querySelector(`article ${anchorLink}`)!.getAttribute('href')).toBe(
			'/items/S-0001'
		);
		arrow(pagers()[0], 'next').click();
		flushSync();
		expect(document.querySelector(`article ${anchorLink}`)!.getAttribute('href')).toBe(
			'/docs/design/issues/I-0027-a.md'
		);
		// still answerable here
		expect(document.querySelector('article form input')).not.toBeNull();
	});
	// ADR-0090: a recommendation is marked, names its source, and is the answer once confirmed.
	describe('a pending recommendation', () => {
		const rec = {
			at: '2026-09-26T07:05:00Z',
			author: 'orchestrator',
			text: 'Use port 8080.\n\nSource: design/system/overview.md § Delivery sequence',
			recommendation: true,
			source: { path: 'design/system/overview.md', heading: 'Delivery sequence' }
		};
		const pending = {
			...thread('Which port?'),
			entries: [...thread('Which port?').entries, rec],
			pending_recommendation: rec
		};
		const confirmButton = () => document.querySelector<HTMLButtonElement>('button[data-confirm]');

		it('marks the entry, links its source to the document and heading, and offers Confirm', async () => {
			api.mockResolvedValue({ ok: true, json: async () => [pending] });
			c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
			await settle();

			const [question, recommended] = [
				...document.querySelectorAll('article > ol > li')
			] as HTMLElement[];
			expect(question.querySelector('[data-recommendation]')).toBeNull();
			expect(recommended.querySelector('[data-recommendation]')!.textContent).toBe(
				'recommendation'
			);
			expect(recommended.querySelector('.prose')!.textContent!.trim()).toBe('Use port 8080.');
			const source = recommended.querySelector('[data-source] a')!;
			expect(source.getAttribute('href')).toBe('/docs/design/system/overview.md#delivery-sequence');
			expect(source.textContent).toBe('design/system/overview.md § Delivery sequence');
			expect(document.querySelector('[data-pending]')!.textContent).toContain(
				"orchestrator's recommendation awaits your confirmation"
			);
			expect(confirmButton()!.textContent).toBe('Confirm');
		});

		it('confirms with one action, and the thread shows answered without a reload', async () => {
			let list: unknown[] = [pending];
			api.mockImplementation(async (path: string, init?: { method?: string }) => {
				if (init?.method === 'POST') {
					list = [
						{
							...pending,
							status: 'answered',
							pending_recommendation: null,
							entries: [
								...pending.entries,
								{
									at: '2026-09-26T07:10:00Z',
									author: 'alex',
									text: 'Confirmed the recommendation of 2026-09-26T07:05:00Z orchestrator.',
									operator: true
								}
							]
						}
					];
					return { ok: true, json: async () => ({ id: 'TH-0001', status: 'answered' }) };
				}
				return { ok: true, json: async () => list };
			});
			c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
			await settle();
			confirmButton()!.click();
			await settle();

			expect(api).toHaveBeenCalledWith(
				'/api/threads/TH-0001/confirm',
				expect.objectContaining({ method: 'POST' })
			);
			expect(document.querySelector('article header')!.textContent).toContain('answered');
			expect(document.querySelector('[data-pending]')).toBeNull();
			expect(confirmButton()).toBeNull();
		});

		it('offers no Confirm on a read-only dashboard, and still marks the recommendation', async () => {
			api.mockResolvedValue({ ok: true, json: async () => [pending] });
			c = mount(Threads, { target: document.body, props: { on: 'S-0001', writable: false } });
			await settle();

			expect(confirmButton()).toBeNull();
			expect(document.querySelector('[data-recommendation]')).not.toBeNull();
			expect(document.querySelector('[data-source] a')).not.toBeNull();
		});

		it('says why flai refused a confirmation', async () => {
			api.mockImplementation(async (_path: string, init?: { method?: string }) =>
				init?.method === 'POST'
					? {
							ok: false,
							statusText: 'Bad Request',
							json: async () => ({ error: 'TH-0001 has no recommendation awaiting confirmation' })
						}
					: { ok: true, json: async () => [pending] }
			);
			c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
			await settle();
			confirmButton()!.click();
			await settle();

			expect(document.querySelector('section')!.textContent).toContain(
				'refused: TH-0001 has no recommendation awaiting confirmation'
			);
		});
	});

	// ADR-0433: an answer the delegate gave in the operator's place is marked as a decision.
	describe("a decision of the delegate's", () => {
		const at = '2026-09-26T07:05:00Z';
		const recommended = {
			at,
			author: 'orchestrator',
			text: 'Use port 8080.',
			recommendation: true
		};
		const words =
			'Verdict: Port 8080.\n\nClass: design, scope\n\n' +
			`Choice: the recommendation of ${at} orchestrator, confirmed.\n\n` +
			'Passed over:\n\n- Port 9090\n\nReason: Nothing else listens on it.';
		const fields = {
			verdict: 'Port 8080.',
			classes: ['design', 'scope'],
			choice: `the recommendation of ${at} orchestrator, confirmed.`,
			confirms: { at, author: 'orchestrator' },
			passed_over: ['Port 9090'],
			reason: 'Nothing else listens on it.'
		};
		const source = { path: 'design/system/overview.md', heading: 'Delivery sequence' };
		const unsourced = {
			at: '2026-09-26T07:10:00Z',
			author: 'delegate',
			text: `${words}\n\nNo source: this decision rests on none.`,
			recommendation: false,
			operator: false,
			decision: fields
		};
		const sourced = {
			...unsourced,
			text: `${words}\n\nSource: design/system/overview.md § Delivery sequence`,
			source,
			decision: { ...fields, source }
		};
		/** Draws an answered thread of the entries, each of them shown, and answers their elements. */
		async function draw(...entries: object[]) {
			const t = { ...thread(''), status: 'answered', entries, pending_recommendation: null };
			api.mockResolvedValue({ ok: true, json: async () => [t] });
			const run = { agent: 'agent-S-0001' };
			const agent = { state: 'working', run };
			c = mount(Threads, { target: document.body, props: { on: 'S-0001', agent } as never });
			await settle();
			document.querySelector<HTMLButtonElement>('[data-earlier]')?.click();
			flushSync();
			return [...document.querySelectorAll<HTMLElement>('article > ol > li')];
		}

		it("marks the decision on the agents' side, and no other entry", async () => {
			const drawn = await draw(
				...thread('Which port?').entries,
				recommended,
				{ at: '2026-09-26T07:07:00Z', author: 'delegate', text: 'I read this thread.' },
				sourced,
				{ at: '2026-09-26T07:15:00Z', author: 'alex', text: 'Thanks.', operator: true }
			);

			expect(drawn.map((e) => e.querySelector('[data-decision]')?.textContent)).toEqual([
				undefined,
				undefined,
				undefined,
				'decision',
				undefined
			]);
			expect(drawn[3].querySelector('[data-recommendation]')).toBeNull();
			expect(drawn[3].textContent).toContain('delegate');
			expect(drawn[3].dataset.from).toBe('agent');
		});

		it('says the agent works on a decision, and not on a word of the delegate that is none', async () => {
			const line = () => document.querySelector('[data-testid="agent-working"]');
			await draw(recommended, sourced);
			expect(line()!.textContent).toContain("agent-S-0001 is working on the delegate's decision");
			unmount(c!);
			await draw(recommended, { ...sourced, decision: undefined });
			expect(line()).toBeNull();
		});

		it('offers no Confirm on a thread whose recommendation was decided', async () => {
			await draw(recommended, sourced);

			expect(document.querySelector('[data-decision]')).not.toBeNull();
			expect(document.querySelector('[data-pending]')).toBeNull();
			expect(document.querySelector('button[data-confirm]')).toBeNull();
		});

		it('draws what it says, its source as the link any entry has', async () => {
			const [e] = await draw(sourced);

			const text = e.querySelector('.prose')!.textContent!;
			expect(text).toContain('Class: design, scope');
			expect(text).toContain('Reason: Nothing else listens on it.');
			expect(text).not.toContain('Source:');
			const link = e.querySelector('[data-source] a')!;
			expect(link.getAttribute('href')).toBe('/docs/design/system/overview.md#delivery-sequence');
			expect(link.textContent).toBe('design/system/overview.md § Delivery sequence');
		});

		it('draws one with no source in its own words, with no link', async () => {
			const [e] = await draw(unsourced);

			expect(e.querySelector('[data-decision]')).not.toBeNull();
			expect(e.querySelector('.prose')!.textContent).toContain(
				'No source: this decision rests on none.'
			);
			expect(e.querySelector('[data-source]')).toBeNull();
		});

		it('draws the entries of a flai that serves no decision as before', async () => {
			const [asked, answered] = await draw(recommended, { ...sourced, decision: undefined });

			expect(document.querySelector('[data-decision]')).toBeNull();
			expect(asked.querySelector('[data-recommendation]')).not.toBeNull();
			expect(answered.querySelector('.prose')!.textContent).toContain('Verdict: Port 8080.');
			expect(answered.querySelector('[data-source] a')).not.toBeNull();
		});
	});

	// ADR-0433 §§ 6, 7: what only the operator can do is said above the entries.
	describe('what a thread leaves to the operator (S-1138)', () => {
		const what = 'a registry token that may push <b>flai-agent</b> images';
		const act = 'Turn on the `publish` host action.\nThen publish flai 2.4.0.';
		const asked = {
			at: '2026-09-26T07:00:00Z',
			author: 'agent-S-0001',
			text: 'How do I push the image?',
			operator: false
		};
		const recommended = {
			at: '2026-09-26T07:02:00Z',
			author: 'orchestrator',
			text: 'Use the token the release job has.',
			recommendation: true
		};
		const leaves = {
			credential: { kind: 'credential', credential: what },
			delegate: { kind: 'delegate', reason: 'It asks to change the role file.' },
			class: { kind: 'class', classes: ['spend'], reason: 'It doubles the cost.' }
		};
		const left = (kind: keyof typeof leaves) => ({
			at: '2026-09-26T07:08:00Z',
			author: 'delegate',
			text: 'Left to the operator: as said.',
			operator: false,
			leave: leaves[kind]
		});
		const decided = {
			at: '2026-09-26T07:05:00Z',
			author: 'delegate',
			text: `Verdict: Publish it.\n\nAct: ${act}`,
			operator: false,
			decision: { verdict: 'Publish it.', act }
		};
		const wrote = { at: '2026-09-26T07:20:00Z', author: 'alex', text: 'Done.', operator: true };
		const on = (entries: object[], fields: object = {}) => ({ ...thread(''), entries, ...fields });
		const needing = (fields: object = {}) =>
			on([asked, left('credential')], {
				needs_credential: true,
				awaits_credential: true,
				left: left('credential'),
				...fields
			});
		const waiting = (fields: object = {}) =>
			on([asked, decided], { waiting_act: decided, ...fields });

		let list: unknown[];
		async function draw(t: object, props: object = {}, post: object = { ok: true }) {
			list = [t];
			api.mockImplementation(async (_url: string, init?: { method?: string }) =>
				init?.method === 'POST'
					? { json: async () => ({ id: 'TH-0001' }), ...post }
					: { ok: true, json: async () => list }
			);
			c = mount(Threads, { target: document.body, props: { on: 'S-0001', ...props } as never });
			await settle();
		}
		const rereads = async (t: object) => {
			list = [t];
			changed('wip/threads/TH-0001-x.md');
			await settle();
		};
		const line = (name: 'needs-credential' | 'waiting-act') =>
			document.querySelector<HTMLElement>(`[data-${name}]`);
		const words = (e: HTMLElement | null) =>
			[...(e?.querySelectorAll('p') ?? [])].map((p) => p.textContent!.trim());
		const confirmButton = () => document.querySelector('button[data-confirm]');
		const entries = () => [...document.querySelectorAll<HTMLElement>('article > ol > li')];

		it.each(['credential', 'delegate', 'class'] as const)(
			"marks a leave of the kind %s on the agents' side, and no other entry",
			async (kind) => {
				const plain = { ...left(kind), at: '2026-09-26T07:10:00Z', leave: undefined };
				await draw(on([asked, recommended, decided, left(kind), plain, wrote]));
				document.querySelector<HTMLButtonElement>('[data-earlier]')!.click();
				flushSync();

				expect(entries().map((e) => e.querySelector('[data-leave]')?.textContent)).toEqual([
					undefined,
					undefined,
					undefined,
					'left to you',
					undefined,
					undefined
				]);
				expect(entries()[3].dataset.from).toBe('agent');
				expect(entries()[3].querySelector('[data-decision]')).toBeNull();
			}
		);

		it('says above the entries what credential is needed, as text', async () => {
			await draw(needing());

			expect(words(line('needs-credential'))).toEqual([
				'This thread needs a credential from you:',
				what,
				'Never write the credential itself on the thread.'
			]);
			expect(line('needs-credential')!.querySelector('b')).toBeNull();
			const follows = line('needs-credential')!.compareDocumentPosition(
				document.querySelector('article > ol')!
			);
			expect(follows & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
			expect(line('waiting-act')).toBeNull();
		});

		it('points at the first entry when the opener marked the thread', async () => {
			await draw(on([asked], { needs_credential: true, awaits_credential: true }));

			expect(words(line('needs-credential'))).toEqual([
				'This thread needs a credential from you. Its first entry says what is needed.',
				'Never write the credential itself on the thread.'
			]);
		});

		it('still names the credential when the delegate left the thread for its class after', async () => {
			const later = { ...left('class'), at: '2026-09-26T07:09:00Z' };
			await draw(
				on([asked, left('credential'), later], {
					needs_credential: true,
					awaits_credential: true,
					left: later
				})
			);

			expect(words(line('needs-credential'))[1]).toBe(what);
		});

		it('draws no line on a thread left for its class or about the delegate', async () => {
			for (const kind of ['class', 'delegate'] as const) {
				await draw(on([asked, left(kind)], { left: left(kind) }));
				expect(document.querySelector('[data-leave]')).not.toBeNull();
				expect(line('needs-credential')).toBeNull();
				expect(line('waiting-act')).toBeNull();
				unmount(c!);
				c = undefined;
			}
		});

		it('keeps the line while flai says the credential is awaited, whatever the status', async () => {
			await draw(needing({ status: 'answered' }));
			expect(line('needs-credential')).not.toBeNull();
		});

		it('drops the line for a credential once the thread is answered or resolved', async () => {
			await draw(needing());
			expect(line('needs-credential')).not.toBeNull();
			await rereads(needing({ status: 'answered', awaits_credential: undefined }));
			expect(line('needs-credential')).toBeNull();
			await rereads(needing({ status: 'resolved' }));
			expect(line('needs-credential')).toBeNull();
		});

		it('says which act is theirs, line by line, and how to say it is done', async () => {
			await draw(waiting());

			expect(words(line('waiting-act'))).toEqual([
				'The delegate decided this thread, and this act is yours to do:',
				act,
				'Once it is done, say so: reply, or resolve the thread.'
			]);
			expect(line('waiting-act')!.querySelectorAll('p')[1].className).toContain(
				'whitespace-pre-line'
			);
			expect(line('needs-credential')).toBeNull();
		});

		it('drops the line for an act once it is done or the thread is resolved', async () => {
			await draw(waiting());
			expect(line('waiting-act')).not.toBeNull();
			await rereads(waiting({ status: 'resolved' }));
			expect(line('waiting-act')).toBeNull();
			await rereads(waiting());
			expect(line('waiting-act')).not.toBeNull();
			await rereads(on([asked, decided, wrote], { status: 'answered' }));
			expect(line('waiting-act')).toBeNull();
			expect(document.querySelector('[data-decision]')).not.toBeNull();
		});

		it('draws no line for a decision that names no act', async () => {
			const none = { ...decided, decision: { verdict: 'Publish it.', no_act: true } };
			await draw(on([asked, none], { status: 'answered' }));

			expect(document.querySelector('[data-decision]')).not.toBeNull();
			expect(line('waiting-act')).toBeNull();
		});

		it('keeps Confirm on a left thread whose recommendation is pending', async () => {
			await draw(
				on([asked, recommended, left('class')], {
					left: left('class'),
					pending_recommendation: recommended
				})
			);

			expect(document.querySelector('[data-leave]')).not.toBeNull();
			expect(confirmButton()).not.toBeNull();
		});

		it('offers no Confirm on a decision whose act waits', async () => {
			await draw(waiting({ entries: [asked, recommended, decided], pending_recommendation: null }));

			expect(line('waiting-act')).not.toBeNull();
			expect(confirmButton()).toBeNull();
		});

		it('does not say the agent works on a decision whose act waits', async () => {
			const agent = { state: 'working', run: { agent: 'agent-S-0001' } };
			const working = () => document.querySelector('[data-testid="agent-working"]');
			await draw(waiting(), { agent });
			expect(working()).toBeNull();
			await rereads(on([asked, decided, wrote], { status: 'answered' }));
			expect(working()!.textContent).toContain('agent-S-0001 is working on your reply');
		});

		it.each([
			['needs-credential', needing],
			['waiting-act', waiting]
		] as const)('keeps the line %s when flai refuses the reply, with why', async (name, make) => {
			const error = 'the reply looks like it holds a token';
			await draw(
				make(),
				{},
				{ ok: false, statusText: 'Bad Request', json: async () => ({ error }) }
			);
			const before = words(line(name));
			const field = document.querySelector<HTMLInputElement>('article form input')!;
			field.value = 'Done.';
			field.dispatchEvent(new Event('input', { bubbles: true }));
			field.form!.dispatchEvent(new SubmitEvent('submit', { bubbles: true, cancelable: true }));
			await settle();

			expect(api).toHaveBeenCalledWith(
				'/api/threads/TH-0001/reply',
				expect.objectContaining({ method: 'POST' })
			);
			expect(document.querySelector('section')!.textContent).toContain(`refused: ${error}`);
			expect(words(line(name))).toEqual(before);
			expect(before).toHaveLength(3);
			expect(field.value).toBe('Done.');
		});

		it('draws the threads of a flai that serves none of the fields as before', async () => {
			const leave = { ...left('credential'), leave: undefined };
			await draw(on([asked, recommended, leave], { pending_recommendation: recommended }));

			expect(document.querySelector('[data-leave]')).toBeNull();
			expect(line('needs-credential')).toBeNull();
			expect(line('waiting-act')).toBeNull();
			expect(confirmButton()).not.toBeNull();
			expect(entries().at(-1)!.querySelector('.prose')!.textContent).toContain(
				'Left to the operator: as said.'
			);
		});
	});

	describe("an entry's actions (S-1032)", () => {
		// flai's Rebase and resolve as threads.list serves it: no host action gates accept.resolve.
		const rebase = {
			method: 'accept.resolve',
			params: { id: 'S-0001' },
			label: 'Rebase and resolve',
			follow: { kind: 'resolve', story: 'S-0001' },
			host_action: '',
			enabled: true
		};
		const sentBack = {
			...thread('S-0001 needs a rebase.'),
			entries: [
				{ at: '2026-09-26T07:00:00Z', author: 'agent-S-0001', text: 'A question.' },
				{
					at: '2026-09-26T07:05:00Z',
					author: 'flai',
					text: 'S-0001 needs a rebase.',
					actions: [rebase]
				}
			]
		};
		const entries = () => [...document.querySelectorAll('article > ol > li')] as HTMLElement[];
		const buttons = (li: HTMLElement) =>
			[...li.querySelectorAll('[data-testid="action-button"]')] as HTMLButtonElement[];

		it('draws the button under the entry that carries the action, and none under one without', async () => {
			api.mockResolvedValue({ ok: true, json: async () => [sentBack] });
			c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
			await settle();

			const [question, flai] = entries();
			expect(buttons(question)).toHaveLength(0);
			expect(question.querySelector('[data-entry-actions]')).toBeNull();
			expect(buttons(flai).map((b) => b.textContent?.trim())).toEqual(['Rebase and resolve']);
		});

		it('draws nothing for actions that do not read as actions', async () => {
			const malformed = {
				...sentBack,
				entries: [{ ...sentBack.entries[1], actions: [{ label: 'no method' }, 'text'] }]
			};
			api.mockResolvedValue({ ok: true, json: async () => [malformed] });
			c = mount(Threads, { target: document.body, props: { on: 'S-0001' } });
			await settle();

			expect(document.querySelector('[data-entry-actions]')).toBeNull();
			expect(document.querySelector('[data-testid="action-button"]')).toBeNull();
		});
	});

	// I-0556: a thread that asked for a waiver was resolved in silence, and the story stayed held.
	describe('a thread that asks for a waiver (S-1075, ADR-0408)', () => {
		const waive = (ns: number[]) => ({
			method: 'item.criteria',
			params: { id: 'S-0001', hash: 'h1', waive: ns, reason: 'As asked on TH-0001' },
			label: `Waive criteria ${ns.join(', ')}`,
			follow: { kind: 'answer' },
			confirm: 'Waive them?',
			host_action: '',
			enabled: true
		});
		const by = (criterion: string) => ({
			criterion,
			reason: 'r',
			by: 'alex',
			at: '2026-09-26T08:00:00Z'
		});
		const asking = (left: number[]) => ({
			...thread('No button can carry them.'),
			waiver_ask: {
				story: 'S-0001',
				criteria: [2, 3].map((n) => ({
					n,
					text: `criterion ${n}`,
					ticked: false,
					...(left.includes(n) ? {} : { waived: by(`criterion ${n}`) })
				})),
				unsettled: left,
				needs_reason: left.length > 0,
				...(left.length ? { actions: [waive(left)] } : {})
			}
		});
		/** Answers GETs with the list as it is then, and POSTs with post. */
		let list: unknown[];
		const serve = (
			post: unknown = { ok: true, status: 200, json: async () => ({ id: 'TH-0001' }) }
		) =>
			api.mockImplementation(async (_url: string, init?: { method?: string }) =>
				init?.method === 'POST' ? post : { ok: true, json: async () => list }
			);
		const show = async (props: Record<string, unknown> = {}) => {
			c = mount(Threads, { target: document.body, props: { on: 'S-0001', ...props } });
			await settle();
		};
		const button = (label: string) =>
			[...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === label);
		const press = async (label: string) => {
			button(label)!.click();
			await settle();
		};
		const posts = () =>
			api.mock.calls
				.filter((x) => x[1]?.method === 'POST')
				.map((x) => [x[0], JSON.parse(x[1].body as string)]);
		const field = () => document.querySelector<HTMLInputElement>('[data-resolve-reason] input');

		it('asks for a reason before it resolves with nothing waived', async () => {
			list = [asking([2, 3])];
			serve();
			await show();
			expect(button('Waive criteria 2, 3')).toBeTruthy();
			expect(field()).toBeNull();

			await press('resolve');
			expect(posts()).toEqual([]);
			expect(document.querySelector('[data-resolve-reason]')?.textContent).toContain(
				'S-0001 stays out of review'
			);
			// S-1053: the story the ask holds out of review links to its page
			const held = idLinks(document.querySelector('[data-resolve-reason] label')!);
			expect(held.map((a) => [a.textContent, a.getAttribute('href')])).toEqual([
				['S-0001', '/items/S-0001']
			]);
			expect(button('Resolve without waiving')!.disabled).toBe(true);
			field()!.value = '   ';
			field()!.dispatchEvent(new Event('input', { bubbles: true }));
			field()!.form!.dispatchEvent(new SubmitEvent('submit', { bubbles: true, cancelable: true }));
			await settle();
			expect(posts()).toEqual([]);

			field()!.value = ' Do them as worded. ';
			field()!.dispatchEvent(new Event('input', { bubbles: true }));
			flushSync();
			await press('Resolve without waiving');
			expect(posts()).toEqual([['/api/threads/TH-0001/resolve', { reason: 'Do them as worded.' }]]);
			expect(field()).toBeNull();
		});

		it('shows each waiver as it is given, and resolves at once when both are', async () => {
			list = [asking([3])];
			serve();
			await show();
			expect(button('Waive criteria 3')).toBeTruthy();
			expect(document.querySelector('[data-criterion="2"]')?.textContent).toContain('Waived');

			list = [asking([])];
			changed('wip/kanban/stories/S-0001-x.md');
			await settle();
			expect(document.querySelector('[data-testid="waiver-ask"] button')).toBeNull();
			await press('resolve');
			expect(posts()).toEqual([['/api/threads/TH-0001/resolve', {}]]);
		});

		it('shows the step of a refused resolve when the page was behind', async () => {
			const error = 'TH-0001 asks the operator to waive acceptance criteria of S-0001';
			list = [asking([])];
			serve({
				ok: false,
				status: 422,
				statusText: '',
				json: async () => ({ error, actions: [waive([2, 3])] })
			});
			await show();
			list = [thread('read by a flai that serves no ask')];
			await press('resolve');
			expect(document.body.textContent).toContain(`refused: ${error}`);
			expect(document.querySelector('[data-refusal-actions]')?.textContent).toContain(
				'Waive criteria 2, 3'
			);
		});

		it('asks for the reason once a refused resolve has read the thread again', async () => {
			const behind = asking([]);
			list = [behind];
			serve({
				ok: false,
				status: 422,
				statusText: '',
				json: async () => ({ error: 'not settled', actions: [waive([2, 3])] })
			});
			await show();
			list = [asking([2, 3])];
			await press('resolve');
			expect(field()).not.toBeNull();
			// the step is drawn once, with what the thread asks to waive
			expect(document.querySelector('[data-refusal-actions]')).toBeNull();
			expect(button('Waive criteria 2, 3')).toBeTruthy();

			list = [asking([])];
			changed('wip/kanban/stories/S-0001-x.md');
			await settle();
			expect(document.body.textContent).not.toContain('refused:');
			expect(field()).toBeNull();
		});

		it('draws the ask with no button where the page cannot write', async () => {
			list = [asking([2, 3])];
			serve();
			await show({ writable: false });
			expect(document.querySelector('[data-testid="waiver-ask"]')).not.toBeNull();
			expect(document.querySelector('[data-testid="waiver-ask"] button')).toBeNull();
			expect(button('resolve')).toBeUndefined();
		});

		it('resolves a thread that asks no waiver at once, as before', async () => {
			list = [thread('Which way?')];
			serve();
			await show();
			expect(document.querySelector('[data-testid="waiver-ask"]')).toBeNull();
			await press('resolve');
			expect(posts()).toEqual([['/api/threads/TH-0001/resolve', {}]]);
		});
	});
});
