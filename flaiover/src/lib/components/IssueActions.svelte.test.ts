// S-0982 (I-0496): an issue's own page records another occurrence of it, or closes it, through flai's
// issue.bump and issue.close on the host, so the operator does neither only in a shell. It names the
// new count, or says the issue is closed, and the commit or why there was none; it refuses to close
// without a reason; a closed issue offers neither action; it shows flai's refusal and keeps what was
// typed; read-only, it says so and posts nothing.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

import IssueActions from './IssueActions.svelte';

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
	id: 'I-0496',
	title: 'The operator records an issue only in a shell',
	class: 'efficiency',
	status: 'open',
	count: 3,
	cost: '20m',
	first_reported: '2026-12-10T10:00:00Z',
	last_reported: '2026-12-17T10:00:00Z',
	updated: '2026-12-17T10:00:00Z',
	path: '/repo/design/issues/I-0496-the-operator-records-an-issue-only-in-a-shell.md',
	committed: true,
	commit: '3f2a1b9c0d4e',
	log: [],
	...over
});

const q = <T extends HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`)!;
const has = (id: string) => document.querySelector(`[data-testid="${id}"]`) !== null;
const type = (id: string, value: string) => {
	const el = q<HTMLInputElement>(id);
	el.value = value;
	el.dispatchEvent(new Event('input'));
	flushSync();
};
const fillBump = () => {
	type('issue-actions-story', 'S-0982');
	type('issue-actions-cost', '20m');
	type('issue-actions-note', 'seen again on the Issues page');
};
const submit = async (form: string) => {
	q(form).dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
	await settle();
};
const posts = () => api.mock.calls.filter(([, init]) => init?.method === 'POST');

describe('IssueActions', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});

	const show = (writable: boolean, status = 'open', onwritten = vi.fn()) => {
		c = mount(IssueActions, {
			target: document.body,
			props: { id: 'I-0496', status, writable, onwritten }
		});
		flushSync();
		return onwritten;
	};

	it('offers both actions on an open issue, the occurrence fields optional and the reason required', () => {
		show(true);
		expect(has('issue-actions-bump')).toBe(true);
		expect(has('issue-actions-close')).toBe(true);
		expect(has('issue-actions-closed')).toBe(false);
		expect(q<HTMLInputElement>('issue-actions-story').required).toBe(false);
		expect(q<HTMLInputElement>('issue-actions-cost').required).toBe(false);
		expect(q<HTMLInputElement>('issue-actions-note').required).toBe(false);
		expect(q<HTMLInputElement>('issue-actions-reason').required).toBe(true);
		expect(q<HTMLButtonElement>('issue-actions-bump-submit').disabled).toBe(false);
	});

	it('records another occurrence: posts what was typed to bump, names the new count and commit, and tells the page', async () => {
		api.mockResolvedValue(json(written()));
		const onwritten = show(true);
		fillBump();
		await submit('issue-actions-bump');
		expect(posts()).toHaveLength(1);
		const [url, init] = posts()[0];
		expect(url).toBe('/api/issues/I-0496/bump');
		expect(init.headers).toEqual({ 'content-type': 'application/json' });
		expect(JSON.parse(init.body)).toEqual({
			story: 'S-0982',
			cost: '20m',
			note: 'seen again on the Issues page'
		});
		expect(q('issue-actions-done').textContent).toContain('Recorded another occurrence of I-0496');
		expect(q('issue-actions-count').textContent).toBe('3');
		expect(q('issue-actions-commit').textContent).toBe('3f2a1b9c0d4e');
		expect(has('issue-actions-uncommitted')).toBe(false);
		expect(has('issue-actions-refusal')).toBe(false);
		expect(onwritten).toHaveBeenCalledWith(expect.objectContaining({ id: 'I-0496', count: 3 }));
		// the next occurrence starts from blank fields
		expect(q<HTMLInputElement>('issue-actions-story').value).toBe('');
		expect(q<HTMLInputElement>('issue-actions-note').value).toBe('');
	});

	it('records an occurrence with nothing typed as an empty body', async () => {
		api.mockResolvedValue(json(written({ count: 2 })));
		show(true);
		type('issue-actions-story', '  ');
		await submit('issue-actions-bump');
		expect(JSON.parse(posts()[0][1].body)).toEqual({});
		expect(q('issue-actions-count').textContent).toBe('2');
	});

	it('closes the issue with its reason, says it is closed and why nothing was committed', async () => {
		api.mockResolvedValue(
			json(
				written({
					status: 'closed',
					committed: false,
					commit: undefined,
					commit_error: 'the main checkout has staged changes',
					log: ['the summary was rewritten']
				})
			)
		);
		const onwritten = show(true);
		type('issue-actions-reason', 'S-0982 files and bumps issues from the dashboard');
		await submit('issue-actions-close');
		const [url, init] = posts()[0];
		expect(url).toBe('/api/issues/I-0496/close');
		expect(JSON.parse(init.body)).toEqual({
			reason: 'S-0982 files and bumps issues from the dashboard'
		});
		expect(q('issue-actions-done').textContent).toContain('Closed I-0496.');
		expect(has('issue-actions-commit')).toBe(false);
		expect(q('issue-actions-uncommitted').textContent).toContain(
			'the main checkout has staged changes'
		);
		expect(document.body.textContent).toContain('the summary was rewritten');
		expect(onwritten).toHaveBeenCalledWith(expect.objectContaining({ status: 'closed' }));
		expect(q<HTMLInputElement>('issue-actions-reason').value).toBe('');
	});

	it('keeps the issue closed once the page draws it again, and still says what flai did', async () => {
		api.mockResolvedValue(json(written({ status: 'closed' })));
		const props = $state({ id: 'I-0496', status: 'open', writable: true });
		c = mount(IssueActions, { target: document.body, props });
		flushSync();
		type('issue-actions-reason', 'fixed');
		await submit('issue-actions-close');
		props.status = 'closed';
		flushSync();
		expect(has('issue-actions-closed')).toBe(true);
		expect(has('issue-actions-close')).toBe(false);
		expect(q('issue-actions-done').textContent).toContain('Closed I-0496.');
	});

	it('refuses to close without a reason: the button stays disabled and nothing is posted', async () => {
		show(true);
		const button = q<HTMLButtonElement>('issue-actions-close-submit');
		expect(button.disabled).toBe(true);
		type('issue-actions-reason', '   ');
		expect(button.disabled).toBe(true);
		await submit('issue-actions-close');
		expect(api).not.toHaveBeenCalled();
		type('issue-actions-reason', 'fixed');
		expect(button.disabled).toBe(false);
	});

	it('offers neither action on a closed issue, and says it is closed', async () => {
		show(true, 'closed');
		expect(q('issue-actions-closed').textContent).toContain('I-0496 is closed');
		expect(has('issue-actions-bump')).toBe(false);
		expect(has('issue-actions-close')).toBe(false);
		expect(has('issue-actions-bump-submit')).toBe(false);
		expect(has('issue-actions-close-submit')).toBe(false);
		expect(api).not.toHaveBeenCalled();
	});

	it("shows flai's refusal in its words and keeps what was typed", async () => {
		api.mockResolvedValue(
			json({ error: 'cost "soon" is not a duration like 20m' }, false, 'Bad Request')
		);
		const onwritten = show(true);
		fillBump();
		type('issue-actions-reason', 'fixed by S-0982');
		await submit('issue-actions-bump');
		expect(q('issue-actions-refusal').textContent).toContain(
			'cost "soon" is not a duration like 20m'
		);
		expect(q('issue-actions-refusal').textContent).toContain('Your text is still here.');
		expect(has('issue-actions-done')).toBe(false);
		expect(onwritten).not.toHaveBeenCalled();
		expect(q<HTMLInputElement>('issue-actions-story').value).toBe('S-0982');
		expect(q<HTMLInputElement>('issue-actions-cost').value).toBe('20m');
		expect(q<HTMLInputElement>('issue-actions-note').value).toBe('seen again on the Issues page');
		expect(q<HTMLInputElement>('issue-actions-reason').value).toBe('fixed by S-0982');
	});

	it('read-only, says so and posts nothing', async () => {
		const onwritten = show(false);
		expect(q('issue-actions-readonly').textContent).toContain('read-only');
		expect(q<HTMLInputElement>('issue-actions-story').disabled).toBe(true);
		expect(q<HTMLInputElement>('issue-actions-reason').disabled).toBe(true);
		expect(q<HTMLButtonElement>('issue-actions-bump-submit').disabled).toBe(true);
		expect(q<HTMLButtonElement>('issue-actions-close-submit').disabled).toBe(true);
		await submit('issue-actions-bump');
		await submit('issue-actions-close');
		expect(api).not.toHaveBeenCalled();
		expect(onwritten).not.toHaveBeenCalled();
	});
});
