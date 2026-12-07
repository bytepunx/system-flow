// S-0879: the Issues page's picker lists the open issues no open story links, selects all or
// none, and makes a backlog story for each one checked, one request at a time.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string>) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

import IssueStories from './IssueStories.svelte';

const settle = async () => {
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const json = (body: unknown, ok = true, statusText = 'OK') => ({
	ok,
	statusText,
	json: async () => body
});
const issue = (id: string, over: Record<string, unknown> = {}) => ({
	id,
	title: `Title of ${id}`,
	class: 'friction',
	status: 'open',
	count: 1,
	path: `/repo/design/issues/${id}-slug.md`,
	stories: [],
	story: '',
	...over
});

const q = <T extends Element>(id: string) => document.querySelector<T>(`[data-testid="${id}"]`);
const rows = () =>
	[...document.querySelectorAll('[data-testid="issue-stories-row"]')].map((li) =>
		li.getAttribute('data-issue')
	);
const box = (id: string) =>
	document.querySelector<HTMLInputElement>(`[data-issue="${id}"] input[type="checkbox"]`)!;
const boxes = () => [
	...document.querySelectorAll<HTMLInputElement>('[data-testid="issue-stories-row"] input')
];
const create = () => q<HTMLButtonElement>('issue-stories-create')!;
const toggle = () => q<HTMLButtonElement>('issue-stories-toggle')!;
const tick = (input: HTMLInputElement) => {
	input.click();
	flushSync();
};

describe('IssueStories', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});

	const open = async (writable: boolean) => {
		c = mount(IssueStories, { target: document.body, props: { writable } });
		await settle();
	};
	const serve = (list: unknown[]) =>
		api.mockImplementation(async (url: string) => (url === '/api/issues' ? json(list) : json({})));

	it('lists only the open issues no open story links, by number, each linking its document', async () => {
		serve([
			issue('I-0012'),
			issue('I-0003', { status: 'closed' }),
			issue('I-0004', { story: 'S-0800' }),
			issue('I-0002')
		]);
		await open(true);
		expect(api).toHaveBeenCalledWith('/api/issues');
		expect(rows()).toEqual(['I-0002', 'I-0012']);
		const link = document.querySelector('[data-issue="I-0002"] a')!;
		expect(link.getAttribute('href')).toBe('/docs/design/issues/I-0002-slug.md');
		expect(document.querySelector('[data-issue="I-0002"]')!.textContent).toContain(
			'Title of I-0002'
		);
		expect(document.querySelector('[data-issue="I-0002"]')!.textContent).toContain('friction');
		expect(boxes().every((b) => !b.checked)).toBe(true);
	});

	it('enables the button only once an issue is checked', async () => {
		serve([issue('I-0001'), issue('I-0002')]);
		await open(true);
		expect(create().textContent!.trim()).toBe('Create Story for Selected Issues');
		expect(create().disabled).toBe(true);
		tick(box('I-0002'));
		expect(create().disabled).toBe(false);
		tick(box('I-0002'));
		expect(create().disabled).toBe(true);
	});

	it('selects all, then reads select none and clears them', async () => {
		serve([issue('I-0001'), issue('I-0002'), issue('I-0003')]);
		await open(true);
		tick(box('I-0001'));
		expect(toggle().textContent!.trim()).toBe('Select all');
		toggle().click();
		flushSync();
		expect(boxes().map((b) => b.checked)).toEqual([true, true, true]);
		expect(toggle().textContent!.trim()).toBe('Select none');
		expect(create().disabled).toBe(false);
		toggle().click();
		flushSync();
		expect(boxes().map((b) => b.checked)).toEqual([false, false, false]);
		expect(toggle().textContent!.trim()).toBe('Select all');
		expect(create().disabled).toBe(true);
	});

	it('makes nothing when the dashboard is read-only', async () => {
		serve([issue('I-0001')]);
		await open(false);
		expect(create().disabled).toBe(true);
		expect(box('I-0001').disabled).toBe(true);
		expect(toggle().disabled).toBe(true);
		expect(q('issue-stories')!.textContent).toContain('read-only');
	});

	it('posts once per checked issue, in turn, names the story made and the failure, and reads the list again', async () => {
		let list = [issue('I-0001'), issue('I-0002'), issue('I-0003')];
		const posts: string[] = [];
		api.mockImplementation(async (url: string, init?: RequestInit) => {
			if (url === '/api/issues') return json(list);
			posts.push(url);
			expect(init).toMatchObject({ method: 'POST', body: '{}' });
			if (url === '/api/issues/I-0001/story') {
				list = list.map((i) => (i.id === 'I-0001' ? { ...i, story: 'S-0900' } : i));
				return json({
					id: 'S-0900',
					title: 'Fix the first',
					nature: 'remediation',
					path: 'wip/kanban/stories/S-0900-fix-the-first.md',
					issue: 'I-0001',
					committed: false,
					commit_error: 'index.lock exists'
				});
			}
			return json({ error: 'the check refused it' }, false, 'Unprocessable Entity');
		});
		await open(true);
		tick(box('I-0001'));
		tick(box('I-0003'));
		create().click();
		await settle();
		expect(posts).toEqual(['/api/issues/I-0001/story', '/api/issues/I-0003/story']);
		const made = q('issue-story-made')!;
		expect(made.textContent).toContain('S-0900');
		expect(made.textContent).toContain('Fix the first from I-0001, in backlog.');
		expect(made.textContent).toContain('not committed: index.lock exists');
		expect(made.querySelector('a')!.getAttribute('href')).toBe('/items/S-0900');
		const failed = q('issue-story-failed')!;
		expect(failed.getAttribute('role')).toBe('alert');
		expect(failed.textContent).toContain('No story was made for these issues. flai said:');
		expect(failed.textContent).toContain('I-0003: the check refused it');
		// the list is read again: I-0001, now linked, drops out
		expect(rows()).toEqual(['I-0002', 'I-0003']);
	});

	it('says so when no open issue lacks a story', async () => {
		serve([issue('I-0001', { status: 'closed' })]);
		await open(true);
		expect(q('issue-stories-empty')!.textContent).toContain('No open issue without a story.');
		expect(create().disabled).toBe(true);
	});

	it('shows the error when the issues cannot be read', async () => {
		api.mockResolvedValue(json({ error: 'flai is not connected' }, false, 'Bad Gateway'));
		await open(true);
		expect(q('issue-stories-error')!.textContent).toBe('flai is not connected');
	});
});
