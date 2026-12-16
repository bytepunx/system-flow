// S-0971: the board's search asks flai once typing pauses, takes only the newest text's answer, and
// hides no card when it is empty or a search fails.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const api = vi.fn();
vi.mock('./api', () => ({ api: (...args: unknown[]) => api(...args) }));

import { BoardSearch, SEARCH_MS } from './boardsearch.svelte';

const answer = (ids: string[]) => ({ ok: true, json: async () => ({ query: '', ids }) });

describe('BoardSearch', () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => {
		vi.useRealTimers();
		api.mockReset();
	});

	it('asks nothing and shows every card while the text is blank', async () => {
		const s = new BoardSearch();
		s.type('   ');
		await vi.advanceTimersByTimeAsync(SEARCH_MS * 2);
		await s.run();
		expect(api).not.toHaveBeenCalled();
		expect(s.shows('S-0001')).toBe(true);
	});

	it('waits for a pause however long the typing, then asks for the text trimmed and escaped', async () => {
		api.mockResolvedValue(answer(['S-0001']));
		const s = new BoardSearch();
		for (let i = 0; i < 50; i++) {
			s.type(' a&b' + 'c'.repeat(i));
			await vi.advanceTimersByTimeAsync(SEARCH_MS - 1);
		}
		s.type(' a&b ');
		expect(api).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(SEARCH_MS);
		expect(api.mock.calls).toEqual([['/api/board/search?q=a%26b']]);
		expect(s.shows('S-0001')).toBe(true);
		expect(s.shows('S-0002')).toBe(false);
	});

	it('drops the answer to an earlier text', async () => {
		const answers: ((r: unknown) => void)[] = [];
		api.mockImplementation(() => new Promise((r) => answers.push(r)));
		const s = new BoardSearch();
		s.type('one');
		await vi.advanceTimersByTimeAsync(SEARCH_MS);
		s.type('two');
		await vi.advanceTimersByTimeAsync(SEARCH_MS);
		answers[1](answer(['S-0002']));
		await vi.advanceTimersByTimeAsync(0);
		answers[0](answer(['S-0001']));
		await vi.advanceTimersByTimeAsync(0);
		expect(s.shows('S-0002')).toBe(true);
		expect(s.shows('S-0001')).toBe(false);
		s.type('three');
		await vi.advanceTimersByTimeAsync(SEARCH_MS);
		s.type('');
		answers[2](answer([]));
		await vi.advanceTimersByTimeAsync(0);
		expect(s.shows('S-0001')).toBe(true);
	});

	it('shows every card and says why when a search fails, until one works', async () => {
		api.mockResolvedValueOnce(answer([]));
		const s = new BoardSearch();
		s.type('crane');
		await s.run();
		expect(s.shows('S-0001')).toBe(false);
		api.mockResolvedValueOnce({
			ok: false,
			statusText: 'Not Implemented',
			json: async () => ({ error: 'flai offers no method items.match' })
		});
		await s.run();
		expect(s.error).toBe('flai offers no method items.match');
		expect(s.shows('S-0001')).toBe(true);
		api.mockRejectedValueOnce(new TypeError('fetch failed'));
		await s.run();
		expect(s.error).toBe('fetch failed');
		api.mockResolvedValueOnce(answer(['S-0002']));
		await s.run();
		expect(s.error).toBeNull();
		expect(s.shows('S-0001')).toBe(false);
	});

	it('keeps the text but not what it matched once the board closes', async () => {
		api.mockResolvedValue(answer([]));
		const s = new BoardSearch();
		s.type('crane');
		await s.run();
		s.stop();
		expect(s.text).toBe('crane');
		expect(s.shows('S-0001')).toBe(true);
		await vi.advanceTimersByTimeAsync(SEARCH_MS * 2);
		expect(api).toHaveBeenCalledTimes(1);
	});
});
