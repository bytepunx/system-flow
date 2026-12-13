// S-0955: a conversation's tile in the Assistant page's rail: its title, or a fallback, the time
// of its last message in the operator's zone, the unread mark and the running pulse, the selected
// state, choosing it, and asking the page for its menu.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import ConversationTile, { UNTITLED, type MenuAt } from './ConversationTile.svelte';
import type { ConversationSummary } from '$lib/assistant';

const ZERO = '0001-01-01T00:00:00Z';

function summary(o: Partial<ConversationSummary> = {}): ConversationSummary {
	return {
		id: 'c1',
		title: 'Why is the board slow?',
		updated: '2026-12-01T10:00:00Z',
		last_at: '2026-12-11T19:05:00Z',
		last_author: 'assistant',
		unread: false,
		running: false,
		...o
	};
}

const q = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const tile = () => q('conversation-tile') as HTMLAnchorElement;

describe('ConversationTile (S-0955)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const onselect = vi.fn();
	const onmenu = vi.fn<(at: MenuAt) => void>();
	const show = (
		conversation: ConversationSummary,
		o: { selected?: boolean; menu?: boolean } = {}
	) => {
		c = mount(ConversationTile, {
			target: document.body,
			props: {
				conversation,
				selected: o.selected ?? false,
				onselect,
				onmenu: o.menu === false ? undefined : onmenu
			}
		});
		flushSync();
	};
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		onselect.mockReset();
		onmenu.mockReset();
		document.body.innerHTML = '';
	});

	it('shows the title, and a fallback for an untitled conversation', () => {
		show(summary());
		expect(q('conversation-title')?.textContent).toBe('Why is the board slow?');
		unmount(c!);
		show(summary({ title: '  ' }));
		expect(q('conversation-title')?.textContent).toBe(UNTITLED);
	});

	it("shows its last message's time in the operator's zone, with its datetime", () => {
		show(summary());
		const time = q('conversation-time')!;
		expect(time.tagName).toBe('TIME');
		expect(time.getAttribute('datetime')).toBe('2026-12-11T19:05:00.000Z');
		expect(time.textContent).toBe('2026-12-11 14:05 EST');
		expect(time.title).toBe('Last message 2026-12-11 14:05 EST by the assistant');
	});

	it('falls back to its updated time when it has no message yet', () => {
		show(summary({ last_at: ZERO, last_author: '' }));
		const time = q('conversation-time')!;
		expect(time.getAttribute('datetime')).toBe('2026-12-01T10:00:00.000Z');
		expect(time.title).toBe('Last message 2026-12-01 05:00 EST');
	});

	it('marks an unread reply, and only then', () => {
		show(summary());
		expect(q('conversation-unread')).toBeNull();
		unmount(c!);
		show(summary({ unread: true }));
		expect(q('conversation-unread')?.getAttribute('aria-label')).toBe('Unread reply');
		expect(q('conversation-title')?.className).toContain('font-semibold');
	});

	it('pulses while a turn runs, where motion is welcome, and only then', () => {
		show(summary());
		expect(q('conversation-running')).toBeNull();
		unmount(c!);
		show(summary({ running: true }));
		const dot = q('conversation-running')!;
		expect(dot.getAttribute('aria-label')).toBe('The assistant is answering');
		expect(dot.className).toContain('motion-safe:animate-pulse');
	});

	it('is current when selected', () => {
		show(summary());
		expect(tile().getAttribute('aria-current')).toBeNull();
		unmount(c!);
		show(summary(), { selected: true });
		expect(tile().getAttribute('aria-current')).toBe('true');
		expect(tile().className).toContain('border-accent');
	});

	it('is a link, so Enter opens it, and a plain click chooses it', () => {
		show(summary());
		expect(tile().tagName).toBe('A');
		expect(tile().getAttribute('href')).toBe('#c1');
		tile().click();
		expect(onselect).toHaveBeenCalledOnce();
	});

	it('leaves a click that opens the link elsewhere to the browser', () => {
		show(summary());
		tile().dispatchEvent(
			new MouseEvent('click', { bubbles: true, cancelable: true, ctrlKey: true })
		);
		expect(onselect).not.toHaveBeenCalled();
	});

	it('asks for its menu at the pointer on a right click', () => {
		show(summary());
		const e = new MouseEvent('contextmenu', {
			bubbles: true,
			cancelable: true,
			button: 2,
			clientX: 40,
			clientY: 50
		});
		tile().dispatchEvent(e);
		expect(onmenu).toHaveBeenCalledWith({ x: 40, y: 50 });
		expect(e.defaultPrevented).toBe(true);
	});

	it('asks for its menu below itself from the menu key', () => {
		show(summary());
		tile().dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true }));
		expect(onmenu).toHaveBeenCalledWith({ x: 0, y: 0 });
	});

	it("keeps the browser's own menu with Shift, or when it has no menu", () => {
		show(summary());
		const shifted = new MouseEvent('contextmenu', {
			bubbles: true,
			cancelable: true,
			button: 2,
			shiftKey: true,
			clientX: 40,
			clientY: 50
		});
		tile().dispatchEvent(shifted);
		expect(onmenu).not.toHaveBeenCalled();
		expect(shifted.defaultPrevented).toBe(false);
		unmount(c!);
		show(summary(), { menu: false });
		const plain = new MouseEvent('contextmenu', { bubbles: true, cancelable: true, button: 2 });
		tile().dispatchEvent(plain);
		expect(plain.defaultPrevented).toBe(false);
	});

	it('asks for its menu on a long press on touch', () => {
		vi.useFakeTimers();
		try {
			show(summary());
			const down = new MouseEvent('pointerdown', { bubbles: true, clientX: 5, clientY: 5 });
			Object.defineProperty(down, 'pointerType', { value: 'touch' });
			tile().dispatchEvent(down);
			vi.advanceTimersByTime(600);
			expect(onmenu).toHaveBeenCalledWith({ x: 0, y: 0 });
		} finally {
			vi.useRealTimers();
		}
	});
});
