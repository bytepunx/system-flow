// S-0869: which epic the board shows, none by default, remembered per browser; the epics offered
// are the board's open, unarchived ones.
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { BoardEpic, effectiveEpic, epicOptions, inEpic } from './boardepic.svelte';
import { baselineFlow, renamedFlow } from './lanes.fixture';

const KEY = 'flaiover-board-epic';

function fakeStorage() {
	const data = new Map<string, string>();
	return {
		getItem: (k: string) => data.get(k) ?? null,
		setItem: (k: string, v: string) => void data.set(k, v),
		removeItem: (k: string) => void data.delete(k),
		clear: () => data.clear()
	};
}

const card = (id: string, type: string, status: string, archived?: boolean) => ({
	id,
	type,
	title: `${id} title`,
	status,
	...(archived === undefined ? {} : { archived })
});

describe('epicOptions', () => {
	it('offers the open epics not archived, from every column, by ID', () => {
		const cards = [
			card('E-0010', 'epic', 'in-progress'),
			card('S-0001', 'story', 'ready'),
			card('E-0002', 'epic', 'backlog'),
			card('E-0003', 'epic', 'done'),
			card('E-0004', 'epic', 'cancelled'),
			card('E-0005', 'epic', 'in-progress', true),
			card('E-0006', 'epic', 'review', false),
			card('T-0001', 'task', 'in-progress')
		];
		expect(epicOptions(cards, baselineFlow)).toEqual([
			{ id: 'E-0002', title: 'E-0002 title' },
			{ id: 'E-0006', title: 'E-0006 title' },
			{ id: 'E-0010', title: 'E-0010 title' }
		]);
	});

	it("reads accepted and cancelled from the flow's lane kinds, not the states' names", () => {
		const cards = [
			card('E-0001', 'epic', 'shipped'),
			card('E-0002', 'epic', 'dropped'),
			card('E-0003', 'epic', 'queued')
		];
		expect(epicOptions(cards, renamedFlow).map((o) => o.id)).toEqual(['E-0003']);
	});

	it('orders a longer ID after the shorter ones', () => {
		const cards = [card('E-10000', 'epic', 'ready'), card('E-9999', 'epic', 'ready')];
		expect(epicOptions(cards, baselineFlow).map((o) => o.id)).toEqual(['E-9999', 'E-10000']);
	});
});

describe('effectiveEpic', () => {
	const options = [{ id: 'E-0001', title: 'One' }];
	it('is the choice while it is offered, else none', () => {
		expect(effectiveEpic('E-0001', options)).toBe('E-0001');
		expect(effectiveEpic('E-0002', options)).toBeNull();
		expect(effectiveEpic('E-0001', [])).toBeNull();
		expect(effectiveEpic(null, options)).toBeNull();
	});
});

describe('inEpic', () => {
	it('shows every card with no epic chosen', () => {
		expect(inEpic({ id: 'S-0001' }, null)).toBe(true);
		expect(inEpic({ id: 'E-0002' }, null)).toBe(true);
	});
	it('shows only the epic and the stories and tasks of it', () => {
		expect(inEpic({ id: 'E-0001' }, 'E-0001')).toBe(true);
		expect(inEpic({ id: 'S-0001', epic: 'E-0001' }, 'E-0001')).toBe(true);
		expect(inEpic({ id: 'T-0001', epic: 'E-0001' }, 'E-0001')).toBe(true);
		expect(inEpic({ id: 'E-0002' }, 'E-0001')).toBe(false);
		expect(inEpic({ id: 'S-0002', epic: 'E-0002' }, 'E-0001')).toBe(false);
		expect(inEpic({ id: 'S-0003' }, 'E-0001')).toBe(false);
	});
});

describe('BoardEpic', () => {
	beforeEach(() => vi.stubGlobal('localStorage', fakeStorage()));

	it('starts with no epic chosen in a fresh browser', () => {
		expect(new BoardEpic().selected).toBeNull();
	});

	it('writes a choice at once, a new page reads it back, and clearing forgets it', () => {
		const first = new BoardEpic();
		first.set('E-0007');
		expect(first.selected).toBe('E-0007');
		expect(localStorage.getItem(KEY)).toBe('E-0007');
		expect(new BoardEpic().selected).toBe('E-0007');
		first.clear();
		expect(first.selected).toBeNull();
		expect(localStorage.getItem(KEY)).toBeNull();
		expect(new BoardEpic().selected).toBeNull();
	});

	it('keeps the choice for the page when storage refuses it', () => {
		const denied = () => {
			throw new Error('denied');
		};
		vi.stubGlobal('localStorage', { getItem: denied, setItem: denied, removeItem: denied });
		const e = new BoardEpic();
		expect(e.selected).toBeNull();
		e.set('E-0001');
		expect(e.selected).toBe('E-0001');
		e.clear();
		expect(e.selected).toBeNull();
	});
});
