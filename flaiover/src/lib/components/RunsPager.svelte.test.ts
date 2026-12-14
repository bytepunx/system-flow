// S-0966: the pager under every list of an agent's runs. It counts the runs the page shows; shows
// Previous and Next only while there is more than one page, each disabled at its end and asking for
// the page beside it at the same size; and offers 10, 25, 50, and 100 runs a page, keeping the size
// picked for the session apart from the activity log's and asking for page 1 at it.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { ACTIVITY_PAGE_SIZE_KEY, RUNS_PAGE_SIZE_KEY, type ActivityPage } from '$lib/strategic';
import RunsPager from './RunsPager.svelte';

const one = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const text = (el: Element | null) => el!.textContent!.replace(/\s+/g, ' ').trim();
const button = (id: string) => one(id) as HTMLButtonElement | null;

describe('the runs pager (S-0966)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let asked: { page: number; size: number }[] = [];
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		asked = [];
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
	});
	const show = (page: ActivityPage, testid = 'assistant-activity') => {
		c = mount(RunsPager, {
			target: document.body,
			props: { testid, page, onpage: (a) => asked.push(a) }
		});
		flushSync();
	};

	it('counts the runs a page shows and steps to the page beside it at the same size', () => {
		show({ page: 2, size: 25, total: 57 });
		expect(one('assistant-activity-pager')).not.toBeNull();
		expect(text(one('assistant-activity-count'))).toBe('Runs 26–50 of 57');
		expect(button('assistant-activity-prev')!.disabled).toBe(false);
		expect(button('assistant-activity-next')!.disabled).toBe(false);
		button('assistant-activity-prev')!.click();
		button('assistant-activity-next')!.click();
		expect(asked).toEqual([
			{ page: 1, size: 25 },
			{ page: 3, size: 25 }
		]);
	});

	it('disables Previous on the first page and Next on the last', () => {
		show({ page: 1, size: 25, total: 57 });
		expect(button('assistant-activity-prev')!.disabled).toBe(true);
		expect(button('assistant-activity-next')!.disabled).toBe(false);
		unmount(c!);
		document.body.innerHTML = '';
		show({ page: 3, size: 25, total: 57 });
		expect(text(one('assistant-activity-count'))).toBe('Runs 51–57 of 57');
		expect(button('assistant-activity-prev')!.disabled).toBe(false);
		expect(button('assistant-activity-next')!.disabled).toBe(true);
		button('assistant-activity-next')!.click();
		expect(asked).toEqual([]);
	});

	it('hides Previous and Next for a single page, keeping the count and the size', () => {
		show({ page: 1, size: 25, total: 1 });
		expect(text(one('assistant-activity-count'))).toBe('Run 1 of 1');
		expect(one('assistant-activity-prev')).toBeNull();
		expect(one('assistant-activity-next')).toBeNull();
		expect((one('assistant-activity-size') as HTMLSelectElement).value).toBe('25');
	});

	it('says there are no runs for an empty list, still offering the size', () => {
		show({ page: 1, size: 25, total: 0 });
		expect(text(one('assistant-activity-count'))).toBe('No runs');
		expect(one('assistant-activity-prev')).toBeNull();
		expect(one('assistant-activity-size')).not.toBeNull();
	});

	it('keeps a size picked for the session, apart from the log, and asks for page 1 at it', () => {
		const kept = new Map<string, string>();
		vi.stubGlobal('sessionStorage', {
			getItem: (k: string) => kept.get(k) ?? null,
			setItem: (k: string, v: string) => void kept.set(k, v)
		});
		show({ page: 2, size: 25, total: 57 });
		const select = one('assistant-activity-size') as HTMLSelectElement;
		expect([...select.options].map((o) => o.value)).toEqual(['10', '25', '50', '100']);
		expect(select.labels?.[0]?.textContent).toContain('Runs a page');
		select.value = '50';
		select.dispatchEvent(new Event('change', { bubbles: true }));
		expect(kept.get(RUNS_PAGE_SIZE_KEY)).toBe('50');
		expect(kept.has(ACTIVITY_PAGE_SIZE_KEY)).toBe(false);
		expect(asked).toEqual([{ page: 1, size: 50 }]);
	});

	it('prefixes its test IDs with the one given', () => {
		show({ page: 1, size: 10, total: 30 }, 'orchestrator-runs');
		expect(one('orchestrator-runs-pager')).not.toBeNull();
		expect(text(one('orchestrator-runs-count'))).toBe('Runs 1–10 of 30');
		expect(one('orchestrator-runs-prev')).not.toBeNull();
		expect(one('orchestrator-runs-next')).not.toBeNull();
		expect(one('orchestrator-runs-size')).not.toBeNull();
		expect(one('assistant-activity-pager')).toBeNull();
	});
});
