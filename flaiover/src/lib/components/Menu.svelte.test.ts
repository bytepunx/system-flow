// S-0955: a menu takes focus when it opens, its first enabled entry or, when every entry is
// disabled, the menu itself, so that Escape closes it either way.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, tick, unmount } from 'svelte';
import Menu, { type MenuClose, type MenuGroup } from './Menu.svelte';

const menu = () => document.querySelector<HTMLElement>('[data-testid="menu"]')!;

describe('Menu focus and Escape (S-0955)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const onclose = vi.fn<(how: MenuClose) => void>();

	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		onclose.mockReset();
		document.body.innerHTML = '';
	});

	async function open(groups: MenuGroup[]) {
		c = mount(Menu, {
			target: document.body,
			props: { x: 10, y: 10, label: 'Menu', testid: 'menu', groups, onpick: vi.fn(), onclose }
		});
		flushSync();
		await tick();
		await tick();
	}

	function escape() {
		document.activeElement?.dispatchEvent(
			new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })
		);
	}

	it('focuses its first enabled entry, and Escape closes it', async () => {
		await open([
			{
				entries: [
					{ action: 'a', label: 'A', disabled: 'not now' },
					{ action: 'b', label: 'B' }
				]
			}
		]);
		expect(document.activeElement?.textContent).toContain('B');
		escape();
		expect(onclose).toHaveBeenCalledWith('escape');
	});

	it('focuses itself when every entry is disabled, and Escape closes it', async () => {
		await open([{ entries: [{ action: 'delete', label: 'Delete', disabled: 'a turn runs' }] }]);
		expect(document.activeElement).toBe(menu());
		escape();
		expect(onclose).toHaveBeenCalledWith('escape');
	});
});
