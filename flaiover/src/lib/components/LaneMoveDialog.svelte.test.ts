// S-0167: the lane menu's dialog moves the stories ticked, in the lane's order; S-1052: each
// story's ID is a link that opens it in a new tab, and a click on it leaves the box as it was.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { projectState, resetForTests } from '$lib/project.svelte';
import LaneMoveDialog from './LaneMoveDialog.svelte';

const stories = [
	{ id: 'S-0001', title: 'First' },
	{ id: 'S-0002', title: 'Second' }
];
const box = (id: string) => document.querySelector<HTMLInputElement>(`input[value="${id}"]`)!;
const link = (id: string) => document.querySelector<HTMLAnchorElement>(`a[data-id="${id}"]`)!;
const confirm = () =>
	document.querySelector<HTMLButtonElement>('[data-testid="lane-move-confirm"]')!;

let c: ReturnType<typeof mount> | undefined;
function open(props: { picked?: string[]; onconfirm?: (ids: string[], reason: string) => void }) {
	c = mount(LaneMoveDialog, {
		target: document.body,
		props: {
			from: 'ready',
			to: 'in-progress',
			stories,
			oncancel: vi.fn(),
			onconfirm: vi.fn(),
			...props
		}
	});
	flushSync();
}

describe('LaneMoveDialog', () => {
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		document.body.innerHTML = '';
		resetForTests();
	});

	it('links each story to its item page, opening in a new tab', () => {
		open({});
		const ids = [...document.querySelectorAll<HTMLAnchorElement>('li a')].map((a) => a.dataset.id);
		expect(ids).toEqual(['S-0001', 'S-0002']);
		const a = link('S-0002');
		expect(a.getAttribute('href')).toBe('/items/S-0002');
		expect(a.target).toBe('_blank');
		expect(a.rel).toBe('noopener');
		expect(a.className).toContain('font-mono');
		expect(a.className).toContain('underline');
	});

	it('keeps the tab project in a story link', () => {
		projectState.pick('acme', false);
		open({});
		expect(link('S-0001').getAttribute('href')).toBe('/items/S-0001?project=acme');
	});

	it('keeps the box as it was when its link is clicked, and ticks it from its title', () => {
		open({ picked: ['S-0001'] });
		expect(box('S-0001').checked).toBe(true);
		expect(box('S-0002').checked).toBe(false);
		// the link is outside the box's label, so no browser passes its click on to the box
		expect(link('S-0001').closest('label')).toBeNull();
		for (const id of ['S-0001', 'S-0002']) {
			const click = new MouseEvent('click', { bubbles: true, cancelable: true });
			// stop the navigation, which jsdom does not implement, not the click
			link(id).addEventListener('click', (e) => e.preventDefault());
			link(id).dispatchEvent(click);
		}
		flushSync();
		expect(box('S-0001').checked).toBe(true);
		expect(box('S-0002').checked).toBe(false);
		expect(confirm().textContent).toContain('Move 1 story');

		document.querySelector<HTMLLabelElement>('label[for="lane-move-S-0002"]')!.click();
		flushSync();
		expect(box('S-0002').checked).toBe(true);
		expect(confirm().textContent).toContain('Move 2 stories');
	});

	it("names each box by its story's ID and title", () => {
		open({});
		expect(box('S-0001').getAttribute('aria-label')).toBe('S-0001 First');
	});

	it('moves the ticked stories in the lane order', async () => {
		const onconfirm = vi.fn();
		open({ picked: ['S-0002'], onconfirm });
		box('S-0001').click();
		flushSync();
		confirm().click();
		await Promise.resolve();
		expect(onconfirm).toHaveBeenCalledWith(['S-0001', 'S-0002'], '');
	});
});
