import { repo, upgradePathParam } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * GET /api/upgrade/file?path=: one file of the open template upgrade, flai's upgrade.file on the host
 * (S-1019, ADR-0398 §8), asked afresh each time, as { path, class, status, counts, block_counts,
 * blocks, stale, lines }: each line on disk with its class, and each block as flai upgrade start left
 * it with its decision and note. No path is refused with 400 before flai is asked. It needs no host
 * action. 400 with flai's sentence for a path it refuses or with no session open; 404 for a path the
 * session does not hold; 501 when the host flai is older than upgrade.file.
 */
export const GET: RequestHandler = ({ url }) =>
	respond(() => repo().upgradeFile(upgradePathParam(url.searchParams)));
