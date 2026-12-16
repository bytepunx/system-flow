import { repo } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * GET /api/board/search?q=crane+berth: the work items the board's search box shows for a text,
 * flai's items.match on the host (S-0971): { query, ids }, every item whose markdown holds each
 * word, ignoring case. 400 for a text flai refuses as too long; 501 when the host flai is older.
 */
export const GET: RequestHandler = ({ url }) =>
	respond(() => repo().itemsMatch(url.searchParams.get('q') ?? ''));
