// S-1067, ADR-0410 §3: board() passes a card's open block's reason and the
// thread it names on to the board card, and leaves both out of a card that is
// not blocked or that an older flai sent with blocked alone.
import { describe, expect, it } from 'vitest';
import { board } from './board';
import type { Repo } from './repo';

const card = (id: string, extra: Record<string, unknown>) => ({
	id,
	type: 'story',
	title: id,
	nature: 'feature',
	status: 'in-progress',
	entered_at: '2026-12-29T10:00:00Z',
	blocked: false,
	...extra
});

const repoOf = (cards: unknown[]) =>
	({
		boardView: async () => ({
			lanes: [{ name: 'in-progress' }],
			columns: { 'in-progress': cards },
			transitions: [],
			order: []
		})
	}) as unknown as Repo;

describe('board', () => {
	it('passes on what a blocked card waits on', async () => {
		const b = await board(
			repoOf([
				card('S-0001', {
					blocked: true,
					blocked_reason: 'awaiting the operator on TH-0007',
					awaiting_thread: 'TH-0007'
				}),
				card('S-0002', { blocked: true, blocked_reason: 'waiting on the API key' }),
				card('S-0003', { blocked: true }),
				card('S-0004', {
					blocked_reason: 'awaiting the operator on TH-0008',
					awaiting_thread: 'TH-0008'
				})
			]),
			new Date('2026-12-29T11:00:00Z')
		);
		const [awaiting, other, older, unblocked] = b.columns['in-progress'];
		expect(awaiting).toMatchObject({
			blocked: true,
			blocked_reason: 'awaiting the operator on TH-0007',
			awaiting_thread: 'TH-0007'
		});
		expect(other).toMatchObject({ blocked: true, blocked_reason: 'waiting on the API key' });
		expect(other).not.toHaveProperty('awaiting_thread');
		expect(older.blocked).toBe(true);
		expect(older).not.toHaveProperty('blocked_reason');
		expect(older).not.toHaveProperty('awaiting_thread');
		expect(unblocked).not.toHaveProperty('blocked_reason');
		expect(unblocked).not.toHaveProperty('awaiting_thread');
	});
});
