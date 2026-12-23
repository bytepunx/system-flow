import { mergeStoryParam, rebaseMergeWords, repo, upgradePathParam } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * GET /api/merge/[id]/file?path=: one file of the story's open rebase merge, flai's merge.file on
 * the host (S-1028, ADR-0400 §8), asked afresh each time, as { story, path, class, status, counts,
 * block_counts, blocks, stale, lines }: each line in the story's worktree with its class, and each
 * block as the rebase's stop left it, its base, main, and story text in base, template, and project,
 * with its decision, note, and conversation. An [id] that is no story's ID, or no path, is refused
 * with 400 before flai is asked. It needs no host action. 400 with flai's sentence with no merge open;
 * 404 for a path the merge does not hold; 501 when the host flai is older than merge.file.
 */
export const GET: RequestHandler = ({ params, url }) =>
	respond(() => {
		const story = mergeStoryParam(params.id);
		return repo().mergeFile(story, upgradePathParam(url.searchParams, rebaseMergeWords(story)));
	});
