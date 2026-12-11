// S-0947: a strategic agent's activity log, one page at a time. It shows the totals and the page of
// entries it is given in their order, each with its trigger, its items linked, its duration, and its
// cost; the count of the entries it shows; Previous and Next, disabled on the first and the last
// page and hidden for a single page, each asking for the page beside it at the same size; and a
// page size select that keeps the size for the session and asks for page 1 at it.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createRawSnippet, flushSync, mount, unmount, type Snippet } from 'svelte';
import {
	ACTIVITY_PAGE_SIZE_KEY,
	type ActivityDocument,
	type ActivityEntry,
	type ActivityPage
} from '$lib/strategic';

vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string>) => route.replace('[id]', params.id ?? '')
}));

import ActivityLog from './ActivityLog.svelte';

const one = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const all = (id: string) => [...document.querySelectorAll<HTMLElement>(`[data-testid="${id}"]`)];
const text = (el: Element | null) => el!.textContent!.replace(/\s+/g, ' ').trim();
const button = (id: string) => one(id) as HTMLButtonElement | null;

/** Entries numbered from first down, a minute apart, newest first as the server sends a page. */
const entries = (first: number, count: number): ActivityEntry[] =>
	Array.from({ length: count }, (_, i) => ({
		at: `2026-10-03T10:${String(first - i).padStart(2, '0')}:00Z`,
		summary: `entry ${first - i}`,
		items: [],
		seconds: 60,
		cost: 1,
		estimated: false
	}));

const doc = (es: ActivityEntry[]): ActivityDocument => ({
	kind: 'orchestrator',
	accrued_cost: 57,
	accrued_seconds: 3420,
	tasks_completed: 57,
	last_run: '2026-10-03T10:56:00Z',
	path: 'wip/agents/orchestrator.md',
	entries: es
});

describe('the activity log (S-0947)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let asked: { page: number; size: number }[] = [];
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		asked = [];
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
	});
	const show = (
		activity: ActivityDocument,
		page: ActivityPage,
		more: { entryExtra?: Snippet<[ActivityEntry]> } = {}
	) => {
		c = mount(ActivityLog, {
			target: document.body,
			props: { kind: 'orchestrator', activity, page, onpage: (a) => asked.push(a), ...more }
		});
		flushSync();
	};

	it('shows the totals and the entries in the order given, each with its details', () => {
		const es = entries(40, 20);
		es[0] = {
			...es[0],
			trigger: 'asked',
			items: ['S-0252', 'T-0831'],
			cost: 2.5,
			estimated: true,
			seconds: 300
		};
		const extra = createRawSnippet((e: () => ActivityEntry) => ({
			render: () => `<p data-testid="extra">more on ${e().summary}</p>`
		}));
		show(doc(es), { page: 2, size: 20, total: 57 }, { entryExtra: extra });
		expect(text(one('orchestrator-activity'))).toContain('Activity in wip/agents/orchestrator.md');
		expect(text(one('orchestrator-accrued-cost'))).toBe('$57.00');
		expect(text(one('orchestrator-activities'))).toBe('57');
		const shown = all('orchestrator-entry-summary').map(text);
		expect(shown).toHaveLength(20);
		expect(shown[0]).toBe('entry 40');
		expect(shown[19]).toBe('entry 21');
		expect(text(one('orchestrator-entry-trigger'))).toBe('trigger asked');
		const links = one('orchestrator-entry-items')!.querySelectorAll('a');
		expect([...links].map((a) => a.getAttribute('href'))).toEqual([
			'/items/S-0252',
			'/items/T-0831'
		]);
		expect(text(all('orchestrator-entry-items')[1])).toBe('none');
		expect(text(one('orchestrator-entry-cost'))).toBe('$2.50 (estimated)');
		expect(all('extra').map(text)[0]).toBe('more on entry 40');
		expect(one('orchestrator-entries-none')).toBeNull();
	});

	it('counts the entries a page shows and steps to the page beside it at the same size', () => {
		show(doc(entries(40, 20)), { page: 2, size: 20, total: 57 });
		expect(text(one('orchestrator-activity-count'))).toBe('Entries 21–40 of 57');
		expect(button('orchestrator-activity-prev')!.disabled).toBe(false);
		expect(button('orchestrator-activity-next')!.disabled).toBe(false);
		button('orchestrator-activity-prev')!.click();
		button('orchestrator-activity-next')!.click();
		expect(asked).toEqual([
			{ page: 1, size: 20 },
			{ page: 3, size: 20 }
		]);
	});

	it('disables Previous on the first page and Next on the last', () => {
		show(doc(entries(57, 20)), { page: 1, size: 20, total: 57 });
		expect(button('orchestrator-activity-prev')!.disabled).toBe(true);
		expect(button('orchestrator-activity-next')!.disabled).toBe(false);
		unmount(c!);
		document.body.innerHTML = '';
		show(doc(entries(17, 17)), { page: 3, size: 20, total: 57 });
		expect(text(one('orchestrator-activity-count'))).toBe('Entries 41–57 of 57');
		expect(button('orchestrator-activity-prev')!.disabled).toBe(false);
		expect(button('orchestrator-activity-next')!.disabled).toBe(true);
		button('orchestrator-activity-next')!.click();
		expect(asked).toEqual([]);
	});

	it('hides Previous and Next for a single page, keeping the count and the size', () => {
		show(doc(entries(5, 5)), { page: 1, size: 20, total: 5 });
		expect(text(one('orchestrator-activity-count'))).toBe('Entries 1–5 of 5');
		expect(one('orchestrator-activity-prev')).toBeNull();
		expect(one('orchestrator-activity-next')).toBeNull();
		expect((one('orchestrator-activity-size') as HTMLSelectElement).value).toBe('20');
	});

	it('keeps a size picked for the session and asks for page 1 at it', () => {
		const kept = new Map<string, string>();
		vi.stubGlobal('sessionStorage', {
			getItem: (k: string) => kept.get(k) ?? null,
			setItem: (k: string, v: string) => void kept.set(k, v)
		});
		show(doc(entries(40, 20)), { page: 2, size: 20, total: 57 });
		const select = one('orchestrator-activity-size') as HTMLSelectElement;
		expect([...select.options].map((o) => o.value)).toEqual(['10', '20', '50', '100']);
		expect(select.labels?.[0]?.textContent).toContain('Entries a page');
		select.value = '50';
		select.dispatchEvent(new Event('change', { bubbles: true }));
		expect(kept.get(ACTIVITY_PAGE_SIZE_KEY)).toBe('50');
		expect(asked).toEqual([{ page: 1, size: 50 }]);
	});

	it('says the agent has logged nothing for an empty log', () => {
		show(doc([]), { page: 1, size: 20, total: 0 });
		expect(text(one('orchestrator-entries-none'))).toBe(
			'The orchestrator has not logged an activity yet.'
		);
		expect(one('orchestrator-entries')).toBeNull();
		expect(text(one('orchestrator-activity-count'))).toBe('No entries');
		expect(one('orchestrator-activity-prev')).toBeNull();
		expect(one('orchestrator-activity-size')).not.toBeNull();
	});
});
