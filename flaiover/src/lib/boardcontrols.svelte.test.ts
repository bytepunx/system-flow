// S-0876: whether the board's controls pane is open, open by default, remembered per browser.
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { BoardControls, parseOpen } from './boardcontrols.svelte';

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

describe('parseOpen', () => {
	it('reads only a stored close as closed', () => {
		expect(parseOpen(null)).toBe(true);
		expect(parseOpen('open')).toBe(true);
		expect(parseOpen('closed')).toBe(false);
		expect(parseOpen('sideways')).toBe(true);
	});
});

describe('BoardControls', () => {
	beforeEach(() => vi.stubGlobal('localStorage', fakeStorage()));

	it('is open in a fresh browser', () => {
		expect(new BoardControls().open).toBe(true);
	});

	it('stores each toggle at once, and a new page reads it back', () => {
		const first = new BoardControls();
		first.toggle();
		expect(first.open).toBe(false);
		expect(localStorage.getItem(KEY)).toBe('closed');
		expect(new BoardControls().open).toBe(false);
		first.toggle();
		expect(first.open).toBe(true);
		expect(localStorage.getItem(KEY)).toBe('open');
		expect(new BoardControls().open).toBe(true);
	});

	it('reads a stored value it does not know as open', () => {
		localStorage.setItem(KEY, 'false');
		expect(new BoardControls().open).toBe(true);
	});

	it('keeps the choice for the page when storage refuses it', () => {
		const denied = () => {
			throw new Error('denied');
		};
		vi.stubGlobal('localStorage', { getItem: denied, setItem: denied, removeItem: denied });
		const c = new BoardControls();
		expect(c.open).toBe(true);
		c.toggle();
		expect(c.open).toBe(false);
	});
});
