// S-0982 (I-0496): the Issues page's Report an issue form files an issue through flai's issue.new on
// the host, so the operator records one without a shell. It names the issue it filed, linked to its
// document, and the commit or why there was none; it shows flai's refusal and keeps what was typed;
// read-only, it says so and posts nothing.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string>) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

import IssueReport from './IssueReport.svelte';

const settle = async () => {
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const json = (body: unknown, ok = true, statusText = 'OK') => ({
	ok,
	statusText,
	json: async () => body
});
const written = (over: Record<string, unknown> = {}) => ({
	id: 'I-0497',
	title: 'The operator records an issue only in a shell',
	class: 'efficiency',
	status: 'open',
	count: 1,
	cost: '20m',
	first_reported: '2026-12-17T10:00:00Z',
	last_reported: '2026-12-17T10:00:00Z',
	updated: '2026-12-17T10:00:00Z',
	path: '/repo/design/issues/I-0497-the-operator-records-an-issue-only-in-a-shell.md',
	committed: true,
	commit: '3f2a1b9c0d4e',
	log: [],
	...over
});

const q = <T extends HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`)!;
const has = (id: string) => document.querySelector(`[data-testid="${id}"]`) !== null;
const type = (id: string, value: string) => {
	const el = q<HTMLInputElement | HTMLSelectElement>(id);
	el.value = value;
	el.dispatchEvent(new Event(el instanceof HTMLSelectElement ? 'change' : 'input'));
	flushSync();
};
const fill = () => {
	type('issue-report-title', 'The operator records an issue only in a shell');
	type('issue-report-class', 'efficiency');
	type('issue-report-story', 'S-0982');
	type('issue-report-cost', '20m');
	type('issue-report-note', 'seen on the Issues page');
};
const submit = async () => {
	q('issue-report').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
	await settle();
};
const posts = () => api.mock.calls.filter(([, init]) => init?.method === 'POST');

describe('IssueReport', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});

	const open = (writable: boolean, onreported = vi.fn()) => {
		c = mount(IssueReport, { target: document.body, props: { writable, onreported } });
		flushSync();
		return onreported;
	};

	it('offers a title of at most 200 characters, the four classes, and the optional fields', () => {
		open(true);
		const title = q<HTMLInputElement>('issue-report-title');
		expect(title.required).toBe(true);
		expect(title.maxLength).toBe(200);
		const classes = [...q<HTMLSelectElement>('issue-report-class').options]
			.filter((o) => o.value)
			.map((o) => o.value);
		expect(classes).toEqual(['defect', 'blocker', 'efficiency', 'impression']);
		expect(q<HTMLInputElement>('issue-report-story').required).toBe(false);
		expect(q<HTMLInputElement>('issue-report-cost').required).toBe(false);
		expect(q<HTMLInputElement>('issue-report-note').required).toBe(false);
		// nothing to post until a title and a class are given
		expect(q<HTMLButtonElement>('issue-report-submit').disabled).toBe(true);
		type('issue-report-title', 'A title');
		expect(q<HTMLButtonElement>('issue-report-submit').disabled).toBe(true);
		type('issue-report-class', 'defect');
		expect(q<HTMLButtonElement>('issue-report-submit').disabled).toBe(false);
	});

	it('posts what was typed to /api/issues, names the issue filed and its commit, and tells the page', async () => {
		api.mockResolvedValue(json(written()));
		const onreported = open(true);
		fill();
		await submit();
		expect(posts()).toHaveLength(1);
		const [url, init] = posts()[0];
		expect(url).toBe('/api/issues');
		expect(init.headers).toEqual({ 'content-type': 'application/json' });
		expect(JSON.parse(init.body)).toEqual({
			title: 'The operator records an issue only in a shell',
			class: 'efficiency',
			story: 'S-0982',
			cost: '20m',
			note: 'seen on the Issues page'
		});
		const done = q('issue-report-done');
		const link = done.querySelector('a')!;
		expect(link.textContent).toBe('I-0497');
		expect(link.getAttribute('href')).toBe(
			'/docs/design/issues/I-0497-the-operator-records-an-issue-only-in-a-shell.md'
		);
		expect(done.textContent).toContain('The operator records an issue only in a shell');
		expect(q('issue-report-commit').textContent).toBe('3f2a1b9c0d4e');
		expect(has('issue-report-uncommitted')).toBe(false);
		expect(has('issue-report-refusal')).toBe(false);
		expect(onreported).toHaveBeenCalledWith(expect.objectContaining({ id: 'I-0497' }));
		// the next report starts from a blank form
		expect(q<HTMLInputElement>('issue-report-title').value).toBe('');
	});

	it('leaves the optional fields out of the request when they are blank', async () => {
		api.mockResolvedValue(json(written()));
		open(true);
		type('issue-report-title', '  A defect  ');
		type('issue-report-class', 'defect');
		type('issue-report-story', '  ');
		await submit();
		expect(JSON.parse(posts()[0][1].body)).toEqual({ title: 'A defect', class: 'defect' });
	});

	it('says why nothing was committed when the commit failed', async () => {
		api.mockResolvedValue(
			json(
				written({
					committed: false,
					commit: undefined,
					commit_error: 'the main checkout has staged changes'
				})
			)
		);
		const onreported = open(true);
		fill();
		await submit();
		expect(q('issue-report-done').querySelector('a')!.textContent).toBe('I-0497');
		expect(has('issue-report-commit')).toBe(false);
		expect(q('issue-report-uncommitted').textContent).toContain(
			'the main checkout has staged changes'
		);
		expect(onreported).toHaveBeenCalledOnce();
	});

	it("shows flai's refusal in its words and keeps what was typed", async () => {
		api.mockResolvedValue(
			json({ error: 'cost "soon" is not a duration like 20m' }, false, 'Bad Request')
		);
		const onreported = open(true);
		fill();
		await submit();
		expect(q('issue-report-refusal').textContent).toContain(
			'cost "soon" is not a duration like 20m'
		);
		expect(has('issue-report-done')).toBe(false);
		expect(onreported).not.toHaveBeenCalled();
		expect(q<HTMLInputElement>('issue-report-title').value).toBe(
			'The operator records an issue only in a shell'
		);
		expect(q<HTMLSelectElement>('issue-report-class').value).toBe('efficiency');
		expect(q<HTMLInputElement>('issue-report-story').value).toBe('S-0982');
		expect(q<HTMLInputElement>('issue-report-cost').value).toBe('20m');
		expect(q<HTMLInputElement>('issue-report-note').value).toBe('seen on the Issues page');
	});

	it('read-only, says so and posts nothing', async () => {
		const onreported = open(false);
		expect(q('issue-report-readonly').textContent).toContain('read-only');
		expect(q<HTMLInputElement>('issue-report-title').disabled).toBe(true);
		expect(q<HTMLSelectElement>('issue-report-class').disabled).toBe(true);
		expect(q<HTMLButtonElement>('issue-report-submit').disabled).toBe(true);
		await submit();
		expect(api).not.toHaveBeenCalled();
		expect(onreported).not.toHaveBeenCalled();
	});
});
