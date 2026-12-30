import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import CancelConfirm from './CancelConfirm.svelte';
import type { Flow } from '$lib/lanes';
import { addedStateFlow, baselineFlow } from '$lib/lanes.fixture';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const json = (body: unknown, ok = true) => ({
	ok,
	statusText: ok ? 'OK' : 'Conflict',
	json: async () => body
});
const button = (text: string) =>
	[...document.querySelectorAll('button')].find((b) => b.textContent?.includes(text))!;
/** The IDs drawn as links under a selector, in order. */
const linked = (under: string) =>
	[...document.querySelectorAll<HTMLAnchorElement>(`${under} a[data-id]`)].map((a) => a.dataset.id);

describe('CancelConfirm', () => {
	afterEach(() => {
		api.mockReset();
		document.body.innerHTML = '';
	});

	it('asks for a dry run, lists what goes with the item, and acts only on confirm with a reason', async () => {
		api.mockResolvedValue(
			json({
				id: 'E-0007',
				dry_run: true,
				cancelled: [
					{ id: 'S-0065', type: 'story', title: 'Registry', from: 'ready' },
					{ id: 'T-0301', type: 'task', title: 'Write it', from: 'backlog' },
					{ id: 'S-0068', type: 'story', title: 'Embedded', from: 'review' }
				],
				resolved_threads: ['TH-0004', 'TH-0009'],
				left_behind: [{ id: 'S-0068', narrative: 'wip/agents/S-0068.md', branch: 'story/S-0068' }]
			})
		);
		const onconfirm = vi.fn();
		const oncancel = vi.fn();
		const c = mount(CancelConfirm, {
			target: document.body,
			props: { id: 'E-0007', flow: baselineFlow, onconfirm, oncancel }
		});
		await settle();
		expect(api).toHaveBeenCalledWith(
			'/api/items/E-0007/move',
			expect.objectContaining({
				method: 'POST',
				body: JSON.stringify({ to: 'cancelled', dry_run: true })
			})
		);
		const text = document.body.textContent ?? '';
		expect(text).toContain('also cancels 3');
		expect(document.querySelectorAll('[data-cascade] li').length).toBe(3);
		expect(text).toContain('S-0068');
		expect(text).toMatch(/S-0068\s+is in review/);
		expect(text).toContain('branch story/S-0068');
		expect(document.querySelector('[data-threads]')?.textContent).toContain(
			'resolves TH-0004, TH-0009'
		);
		// S-1052: each item and thread it names is a link, opening in a new tab so the reason is kept
		expect(linked('[data-cascade]')).toEqual(['S-0065', 'T-0301', 'S-0068']);
		expect(linked('[role="note"]')).toEqual(['S-0068']);
		expect(linked('[data-threads]')).toEqual(['TH-0004', 'TH-0009']);
		expect(linked('[data-left-behind]')).toEqual(['S-0068']);
		const task = document.querySelector<HTMLAnchorElement>('[data-cascade] a[data-id="T-0301"]')!;
		expect(task.getAttribute('href')).toBe('/items/T-0301');
		expect(task.target).toBe('_blank');
		expect(task.rel).toBe('noopener');
		const thread = document.querySelector<HTMLAnchorElement>('[data-threads] a')!;
		expect(thread.getAttribute('href')).toBe('/threads?thread=TH-0004');
		expect(document.querySelector('a[data-id="E-0007"]')).toBeNull();

		const go = button('Cancel E-0007 and 3 more');
		expect(go.disabled).toBe(true);
		const reason = document.querySelector('textarea')!;
		reason.value = '  a different route ';
		reason.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
		expect(go.disabled).toBe(false);
		expect(onconfirm).not.toHaveBeenCalled();
		go.click();
		await settle();
		expect(onconfirm).toHaveBeenCalledWith('a different route');

		button('Keep it').click();
		expect(oncancel).toHaveBeenCalled();
		unmount(c);
	});

	it('says so when nothing is open under the item', async () => {
		api.mockResolvedValue(json({ id: 'T-0001', cancelled: [], left_behind: [] }));
		const c = mount(CancelConfirm, {
			target: document.body,
			props: { id: 'T-0001', flow: baselineFlow, onconfirm: vi.fn(), oncancel: vi.fn() }
		});
		await settle();
		expect(document.body.textContent).toContain('Nothing open under it');
		expect(document.querySelector('[data-threads]')).toBeNull();
		expect(button('Cancel T-0001')).toBeTruthy();
		expect(document.querySelector('a')).toBeNull();
		unmount(c);
	});

	it('keeps the item it acts on as text among the items left behind, and links the rest', async () => {
		api.mockResolvedValue(
			json({
				id: 'S-0070',
				cancelled: [{ id: 'T-0410', type: 'task', title: 'Draw it', from: 'in-progress' }],
				left_behind: [
					{
						id: 'S-0070',
						narrative: 'wip/agents/S-0070.md',
						worktree: '.flai-cache/worktrees/S-0070'
					},
					{ id: 'T-0410', branch: 'task/T-0410' }
				]
			})
		);
		const c = mount(CancelConfirm, {
			target: document.body,
			props: { id: 'S-0070', flow: baselineFlow, onconfirm: vi.fn(), oncancel: vi.fn() }
		});
		await settle();
		const left = document.querySelector('[data-left-behind]')!;
		expect(left.textContent).toMatch(/S-0070\s+\(narrative, worktree\);/);
		expect(left.textContent).toMatch(/T-0410\s+\(branch task\/T-0410\)/);
		expect(linked('[data-left-behind]')).toEqual(['T-0410']);
		expect(document.querySelector('a[data-id="S-0070"]')).toBeNull();
		unmount(c);
	});

	it('shows a refusal, linking the IDs in it, and offers no confirm', async () => {
		api.mockResolvedValue(
			json({ error: 'rule: S-0004 cannot go from review to cancelled while T-0010 is open' }, false)
		);
		const c = mount(CancelConfirm, {
			target: document.body,
			props: { id: 'S-0004', flow: baselineFlow, onconfirm: vi.fn(), oncancel: vi.fn() }
		});
		await settle();
		expect(document.querySelector('[role="alert"]')?.textContent).toContain(
			'cannot go from review'
		);
		const t = document.querySelector<HTMLAnchorElement>('[role="alert"] a[data-id="T-0010"]')!;
		expect(t.getAttribute('href')).toBe('/items/T-0010');
		expect(button('Cancel S-0004').disabled).toBe(true);
		unmount(c);
	});

	// S-0758: the lane it cancels to and the lane that waits on review are the workflow's
	it('reads the board when given no flow, and cancels to its lane of kind cancelled', async () => {
		const dropped: Flow = {
			...baselineFlow,
			lanes: baselineFlow.lanes.map((l) => (l.kind === 'cancelled' ? { ...l, name: 'dropped' } : l))
		};
		api.mockImplementation(async (path: string) =>
			path === '/api/board'
				? json({ writable: true, ...dropped })
				: json({ id: 'T-0001', cancelled: [], left_behind: [] })
		);
		const c = mount(CancelConfirm, {
			target: document.body,
			props: { id: 'T-0001', onconfirm: vi.fn(), oncancel: vi.fn() }
		});
		await settle();
		expect(api).toHaveBeenCalledWith('/api/board');
		expect(api).toHaveBeenCalledWith(
			'/api/items/T-0001/move',
			expect.objectContaining({ body: JSON.stringify({ to: 'dropped', dry_run: true }) })
		);
		expect(document.body.textContent).toContain('Nothing open under it');
		unmount(c);
	});

	it('flags only what is in a lane that waits on review, not one added before it', async () => {
		api.mockResolvedValue(
			json({
				id: 'E-0007',
				cancelled: [
					{ id: 'S-0065', type: 'story', title: 'Testing', from: 'testing' },
					{ id: 'S-0068', type: 'story', title: 'Embedded', from: 'review' }
				],
				left_behind: []
			})
		);
		const c = mount(CancelConfirm, {
			target: document.body,
			props: { id: 'E-0007', flow: addedStateFlow, onconfirm: vi.fn(), oncancel: vi.fn() }
		});
		await settle();
		const note = document.querySelector('[role="note"]')!.textContent ?? '';
		expect(note).toMatch(/S-0068\s+is in review/);
		expect(note).not.toContain('S-0065');
		unmount(c);
	});
});
