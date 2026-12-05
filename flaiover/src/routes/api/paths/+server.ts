import { repo } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * GET /api/paths?prefix=flai/c&limit=20: the repository's folders and files one level below the
 * prefix's folder that complete it, flai's paths.complete on the host (S-0872): { prefix, entries:
 * [{ path, dir }], truncated }, folders first, each ending in /. Asked afresh each time. 400 for a
 * prefix flai refuses (absolute, a .. segment, a backslash); 501 when the host flai is older.
 */
export const GET: RequestHandler = ({ url }) =>
	respond(() => {
		const limit = Number(url.searchParams.get('limit')) || undefined;
		return repo().pathsComplete(url.searchParams.get('prefix') ?? '', limit);
	});
