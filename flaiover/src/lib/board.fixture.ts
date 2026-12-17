// Test support, never imported by the application: an /api/board answer for the Playwright tests
// in flaiover/e2e, board-layout.e2e.ts and project-switcher.e2e.ts, which answer the page's own
// request for the board in the browser. Each answer is the baseline workflow's board (baselineFlow)
// with the cards a test gives, and is declared a Board, so svelte-check, which reads flaiover/src
// and not flaiover/e2e, fails here when the board's answer gains a field these fakes lack, as it
// gained lanes and transitions in S-0753 while the e2e files' own literals went stale (I-0480).
// Its imports are relative, since Playwright does not resolve SvelteKit's $lib alias.
import { baselineFlow } from './lanes.fixture';
import type { Board, Card } from './server/board';

/** The baseline workflow's states, in the order of its lanes. */
export const boardStates: string[] = baselineFlow.lanes.map((lane) => lane.name);

/** A story card in a state, an hour after it entered it, unless more says otherwise. */
export function boardCard(id: string, status: string, more: Partial<Card> = {}): Card {
	return {
		id,
		type: 'story',
		title: `A story in ${status}`,
		nature: 'feature',
		status,
		blocked: false,
		entered_at: '2026-12-17T09:00:00Z',
		age_seconds: 3600,
		...more
	};
}

/**
 * The baseline workflow's board with each card in the column of its status and every other column
 * empty, the WIP limits its lanes give, writable, and more laid over it.
 */
export function fakeBoard(cards: Card[] = [], more: Partial<Board> = {}): Board {
	return {
		...baselineFlow,
		wip_limits: Object.fromEntries(
			baselineFlow.lanes.flatMap((lane) =>
				lane.wip_limit === undefined ? [] : [[lane.name, lane.wip_limit]]
			)
		),
		order: [],
		writable: true,
		columns: Object.fromEntries(
			boardStates.map((state) => [state, cards.filter((card) => card.status === state)])
		),
		...more
	};
}
