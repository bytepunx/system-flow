// S-0876: the board's controls pane collapses to its heading by the caret beside it, and keeps the
// choice per browser.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import BoardControls from './BoardControls.svelte';
import { BoardControls as Store } from '$lib/boardcontrols.svelte';

const KEY = 'flaiover-board-controls';

function fakeStorage() {
	const data = new Map<string, string>();
	return {
		getItem: (k: string) => data.get(k) ?? null,
		setItem: (k: string, v: string) => void data.set(k, v),
		removeItem: (k: string) => void data.delete(k),
		clear: () => data.clear()
	};
}

const children = createRawSnippet(() => ({
	render: () => '<p data-testid="pane-content">the legend</p>'
}));

describe('BoardControls', () => {
	let component: ReturnType<typeof mount> | undefined;
	beforeEach(() => vi.stubGlobal('localStorage', fakeStorage()));
	afterEach(() => {
		if (component) unmount(component);
		component = undefined;
		document.body.innerHTML = '';
	});

	function pane(store: Store) {
		component = mount(BoardControls, { target: document.body, props: { children, store } });
		flushSync();
	}

	const toggle = () =>
		document.querySelector<HTMLButtonElement>('[data-testid="board-controls-toggle"]')!;
	const content = () => document.querySelector('[data-testid="pane-content"]');

	it('heads an open pane with its title and shows what it holds', () => {
		pane(new Store());
		expect(document.querySelector('[data-testid="board-controls"]')).not.toBeNull();
		expect(toggle().textContent).toContain('Legend, filters, and agent activity');
		expect(toggle().textContent).toContain('▾');
		expect(toggle().getAttribute('aria-expanded')).toBe('true');
		const body = document.getElementById(toggle().getAttribute('aria-controls')!);
		expect(body).not.toBeNull();
		expect(body!.contains(content())).toBe(true);
	});

	it('collapses to its heading on a click, opens again on the next, and keeps each choice', () => {
		const store = new Store();
		pane(store);
		toggle().click();
		flushSync();
		expect(toggle().getAttribute('aria-expanded')).toBe('false');
		expect(toggle().textContent).toContain('▸');
		expect(toggle().textContent).toContain('Legend, filters, and agent activity');
		expect(content()).toBeNull();
		expect(store.open).toBe(false);
		expect(localStorage.getItem(KEY)).toBe('closed');
		toggle().click();
		flushSync();
		expect(toggle().getAttribute('aria-expanded')).toBe('true');
		expect(content()).not.toBeNull();
		expect(localStorage.getItem(KEY)).toBe('open');
	});

	it('starts closed when the browser kept it closed', () => {
		localStorage.setItem(KEY, 'closed');
		pane(new Store());
		expect(toggle().getAttribute('aria-expanded')).toBe('false');
		expect(content()).toBeNull();
	});
});
