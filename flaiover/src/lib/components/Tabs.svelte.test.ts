// S-0947: the shared tabs. The selected tab is the one the page's address names in its parameter,
// the first when it names none; selecting one writes it there, keeping the rest of the address,
// and the first is the address without it. The arrows, Home, and End select and focus a tab, and
// the list, tabs, and panel carry the WAI-ARIA tabs pattern's roles and attributes.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';

const at = vi.hoisted(() => ({ url: new URL('http://localhost/runs'), moved: () => {} }));
// SvelteKit's page is reactive: the url is read again once a goto has changed it.
vi.mock('$app/state', async () => {
	const { createSubscriber } = await import('svelte/reactivity');
	const follows = createSubscriber((update) => {
		at.moved = update;
		return () => {};
	});
	return {
		page: {
			get url() {
				follows();
				return at.url;
			}
		}
	};
});
const goto = vi.hoisted(() =>
	vi.fn(async (to: string) => {
		at.url = new URL(to, at.url);
		at.moved();
	})
);
vi.mock('$app/navigation', () => ({ goto }));

import Tabs from './Tabs.svelte';

const TABS = [
	{ id: 'overview', label: 'Overview' },
	{ id: 'runs', label: 'Runs' },
	{ id: 'settings', label: 'Settings' },
	{ id: 'activity', label: 'Activity' }
];
const KEPT = { replaceState: true, keepFocus: true, noScroll: true };

// The page's panel: one element naming the tab it is given.
const panel = createRawSnippet((id: () => string) => ({
	render: () => '<p data-testid="shown"></p>',
	setup: (el: Element) => {
		$effect(() => {
			el.textContent = `the ${id()} panel`;
		});
	}
}));

const byId = (id: string) => document.querySelector(`[data-testid="${id}"]`) as HTMLElement;
const tab = (id: string) => byId(`tabs-tab-${id}`) as HTMLButtonElement;
const shown = () => byId('shown').textContent;
const selectedIds = () =>
	[...document.querySelectorAll('[role="tab"][aria-selected="true"]')].map((b) =>
		b.getAttribute('data-testid')
	);
const key = (el: HTMLElement, k: string) => {
	el.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true }));
	flushSync();
};
const settle = async () => {
	await Promise.resolve();
	flushSync();
};

describe('Tabs (S-0947)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		goto.mockClear();
		document.body.innerHTML = '';
	});
	const show = (
		address: string,
		props: { param?: string; testid?: string; onselect?: (id: string) => void } = {}
	) => {
		at.url = new URL(`http://localhost${address}`);
		c = mount(Tabs, {
			target: document.body,
			props: { tabs: TABS, label: 'Run views', panel, ...props }
		});
		flushSync();
	};

	it('selects the first tab when the address names none', () => {
		show('/runs');
		expect(selectedIds()).toEqual(['tabs-tab-overview']);
		expect(shown()).toBe('the overview panel');
	});

	it('selects the tab the parameter names', () => {
		show('/runs?tab=settings');
		expect(selectedIds()).toEqual(['tabs-tab-settings']);
		expect(shown()).toBe('the settings panel');
	});

	it('falls back to the first tab when the parameter names no tab', () => {
		show('/runs?tab=nope');
		expect(selectedIds()).toEqual(['tabs-tab-overview']);
		expect(shown()).toBe('the overview panel');
	});

	it('writes a clicked tab into the address, keeping the other parameters and the hash', async () => {
		const onselect = vi.fn();
		show('/runs?project=harbour#top', { onselect });
		tab('runs').click();
		expect(goto).toHaveBeenCalledExactlyOnceWith('/runs?project=harbour&tab=runs#top', KEPT);
		expect(onselect).toHaveBeenCalledExactlyOnceWith('runs');
		await settle();
		expect(selectedIds()).toEqual(['tabs-tab-runs']);
		expect(shown()).toBe('the runs panel');
	});

	it('removes the parameter when the first tab is selected', () => {
		show('/runs?tab=activity&project=harbour');
		tab('overview').click();
		expect(goto).toHaveBeenCalledExactlyOnceWith('/runs?project=harbour', KEPT);
	});

	it('does nothing when the selected tab is clicked', () => {
		const onselect = vi.fn();
		show('/runs?tab=runs', { onselect });
		tab('runs').click();
		expect(goto).not.toHaveBeenCalled();
		expect(onselect).not.toHaveBeenCalled();
	});

	it('selects a focused tab on Enter and on Space', () => {
		show('/runs');
		key(tab('runs'), 'Enter');
		expect(goto).toHaveBeenLastCalledWith('/runs?tab=runs', KEPT);
		key(tab('settings'), ' ');
		expect(goto).toHaveBeenLastCalledWith('/runs?tab=settings', KEPT);
	});

	it('moves to the next tab on ArrowRight, wrapping from the last to the first', async () => {
		show('/runs?tab=settings');
		tab('settings').focus();
		key(tab('settings'), 'ArrowRight');
		expect(goto).toHaveBeenLastCalledWith('/runs?tab=activity', KEPT);
		expect(document.activeElement).toBe(tab('activity'));
		await settle();
		expect(selectedIds()).toEqual(['tabs-tab-activity']);
		key(tab('activity'), 'ArrowRight');
		expect(goto).toHaveBeenLastCalledWith('/runs', KEPT);
		expect(document.activeElement).toBe(tab('overview'));
		await settle();
		expect(selectedIds()).toEqual(['tabs-tab-overview']);
	});

	it('moves to the previous tab on ArrowLeft, wrapping from the first to the last', async () => {
		show('/runs?tab=runs');
		tab('runs').focus();
		key(tab('runs'), 'ArrowLeft');
		expect(goto).toHaveBeenLastCalledWith('/runs', KEPT);
		expect(document.activeElement).toBe(tab('overview'));
		await settle();
		key(tab('overview'), 'ArrowLeft');
		expect(goto).toHaveBeenLastCalledWith('/runs?tab=activity', KEPT);
		expect(document.activeElement).toBe(tab('activity'));
		await settle();
		expect(selectedIds()).toEqual(['tabs-tab-activity']);
		expect(shown()).toBe('the activity panel');
	});

	it('goes to the last tab on End and the first on Home', async () => {
		show('/runs?tab=runs');
		key(tab('runs'), 'End');
		expect(goto).toHaveBeenLastCalledWith('/runs?tab=activity', KEPT);
		expect(document.activeElement).toBe(tab('activity'));
		await settle();
		key(tab('activity'), 'Home');
		expect(goto).toHaveBeenLastCalledWith('/runs', KEPT);
		expect(document.activeElement).toBe(tab('overview'));
		await settle();
		expect(selectedIds()).toEqual(['tabs-tab-overview']);
	});

	it('gives the list, the tabs, and the panel their roles and attributes', () => {
		show('/runs?tab=runs');
		const list = byId('tabs-list');
		expect(list.getAttribute('role')).toBe('tablist');
		expect(list.getAttribute('aria-label')).toBe('Run views');
		const tabs = [...list.querySelectorAll<HTMLButtonElement>('[role="tab"]')];
		expect(tabs.map((b) => b.textContent)).toEqual(['Overview', 'Runs', 'Settings', 'Activity']);
		const p = byId('tabs-panel');
		expect(p.getAttribute('role')).toBe('tabpanel');
		expect(p.getAttribute('tabindex')).toBe('0');
		for (const b of tabs) {
			expect(b.tagName).toBe('BUTTON');
			expect(b.getAttribute('type')).toBe('button');
			expect(b.getAttribute('aria-controls')).toBe(p.id);
			const on = b === tab('runs');
			expect(b.getAttribute('aria-selected')).toBe(String(on));
			expect(b.getAttribute('tabindex')).toBe(on ? '0' : '-1');
		}
		expect(p.getAttribute('aria-labelledby')).toBe(tab('runs').id);
		expect(new Set(tabs.map((b) => b.id)).size).toBe(tabs.length);
	});

	it('gives two instances on one page ids of their own', () => {
		show('/runs');
		const other = mount(Tabs, {
			target: document.body,
			props: { tabs: TABS, label: 'Other', testid: 'other', panel }
		});
		flushSync();
		expect(tab('overview').id).not.toBe(byId('other-tab-overview').id);
		expect(byId('tabs-panel').id).not.toBe(byId('other-panel').id);
		unmount(other);
	});

	it('keeps the selection in the parameter it is given', () => {
		show('/runs?tab=runs&view=settings', { param: 'view' });
		expect(selectedIds()).toEqual(['tabs-tab-settings']);
		tab('activity').click();
		expect(goto).toHaveBeenCalledExactlyOnceWith('/runs?tab=runs&view=activity', KEPT);
	});

	it('takes a tab’s own test ID and the prefix given', () => {
		at.url = new URL('http://localhost/runs');
		c = mount(Tabs, {
			target: document.body,
			props: {
				tabs: [
					{ id: 'a', label: 'A', testid: 'first' },
					{ id: 'b', label: 'B' }
				],
				label: 'Two',
				testid: 'pair',
				panel
			}
		});
		flushSync();
		expect(byId('pair-list')).not.toBeNull();
		expect(byId('first').textContent).toBe('A');
		expect(byId('pair-tab-b').textContent).toBe('B');
		expect(byId('pair-panel')).not.toBeNull();
	});
});
