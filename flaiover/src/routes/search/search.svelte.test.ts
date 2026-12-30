// S-0201: a search hit for a draft story says so in words, beside its status. S-1050: a hit's
// snippet links the IDs it names, save a word flai cut at either end of it.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';

vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

const answer = (body: unknown) => ({ ok: true, json: async () => body });
const hit = { kind: 'item', scope: 'wip', status: 'backlog', type: 'story', nature: 'feature' };

describe('the search page', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		vi.unstubAllGlobals();
		vi.useRealTimers();
		document.body.innerHTML = '';
	});

	it('marks a draft story’s hit Draft, and no other hit', async () => {
		vi.useFakeTimers();
		vi.stubGlobal(
			'fetch',
			vi.fn(async () =>
				answer({
					query: 'cranes',
					indexed: 3,
					hits: [
						{
							...hit,
							path: 'wip/kanban/stories/S-0002.md',
							itemId: 'S-0002',
							title: 'Cranes',
							draft: true
						},
						{ ...hit, path: 'wip/kanban/stories/S-0001.md', itemId: 'S-0001', title: 'Berths' },
						{
							...hit,
							path: 'wip/kanban/tasks/T-0001.md',
							itemId: 'T-0001',
							title: 'Crane',
							type: 'task',
							draft: true
						}
					].map((h) => ({ ...h, snippet: '', route: `/items/${h.itemId}` }))
				})
			)
		);
		const { default: Search } = await import('./+page.svelte');
		c = mount(Search, { target: document.body });
		const input = document.querySelector('input')!;
		input.value = 'cranes';
		input.dispatchEvent(new Event('input', { bubbles: true }));
		await vi.runAllTimersAsync();
		flushSync();
		const rows = [...document.querySelectorAll('li[data-kind="item"]')];
		expect(rows).toHaveLength(3);
		const marks = rows.map(
			(r) => r.querySelector('[data-testid="hit-draft"]')?.textContent ?? null
		);
		expect(marks).toEqual(['Draft', null, null]);
		const mark = rows[0].querySelector<HTMLElement>('[data-testid="hit-draft"]')!;
		expect(mark.className).toContain('text-warn');
		expect(mark.parentElement!.textContent!.replace(/\s+/g, ' ')).toContain('backlog·Draft');
	});

	const search = async (hits: { path: string; snippet: string }[]) => {
		vi.useFakeTimers();
		vi.stubGlobal(
			'fetch',
			vi.fn(async () =>
				answer({
					query: 'port',
					indexed: hits.length,
					hits: hits.map((h) => ({ ...hit, ...h, title: 'Ports', route: '/items/x' }))
				})
			)
		);
		const { default: Search } = await import('./+page.svelte');
		c = mount(Search, { target: document.body });
		const input = document.querySelector('input')!;
		input.value = 'port';
		input.dispatchEvent(new Event('input', { bubbles: true }));
		await vi.runAllTimersAsync();
		flushSync();
		return [...document.querySelectorAll<HTMLElement>('[data-testid="hit-snippet"]')];
	};
	const hrefs = (el: Element) => [...el.querySelectorAll('a')].map((a) => a.getAttribute('href'));

	it('links the IDs a snippet names, and keeps the hit’s title link to its result', async () => {
		const snippet = 'S-0042 asks ADR-0017 which port TH-0107 settled';
		const [shown] = await search([{ path: 'wip/kanban/stories/S-0001.md', snippet }]);
		expect(shown.textContent).toBe(snippet);
		expect(hrefs(shown)).toEqual(['/items/S-0042', '/go/ADR-0017', '/threads?thread=TH-0107']);
		const title = document.querySelector('li a')!;
		expect(title.textContent).toBe('Ports');
		expect(title.getAttribute('href')).toBe('/docs/wip/kanban/stories/S-0001.md');
		expect(shown.contains(title)).toBe(false);
	});

	it('draws a word cut at either end of a snippet as text, not a link to another item', async () => {
		const snippet = '…S-0123 asks S-0042 for the port of S-105…';
		const [shown] = await search([{ path: 'wip/kanban/stories/S-0001.md', snippet }]);
		expect(shown.textContent).toBe(snippet);
		expect(hrefs(shown)).toEqual(['/items/S-0042']);
	});

	it('draws a snippet that names no ID as it is', async () => {
		const snippet = '…the port is set in the config file…';
		const [shown] = await search([{ path: 'design/system/ports.md', snippet }]);
		expect(shown.textContent).toBe(snippet);
		expect(hrefs(shown)).toEqual([]);
	});
});
