import type { MergeBlockDone } from '$lib/merge';
import { mergeStoryParam, rebaseMergeWords, repo, upgradeBlockRequest } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * POST /api/merge/[id]/block { path, block, action, text? }: one block of a file of the story's
 * rebase merge acted on, flai's merge.block on the host under the rebase-merge host action (S-1028,
 * ADR-0400 §8), then the file and the status, as { action, data, file, status }, as POST
 * /api/upgrade/block does for the template upgrade: restore puts back the lines the merge dropped and approve
 * keeps the block as it is on disk, each answering the decision recorded, { story, staged, path,
 * block, kind, hash, decision, note, by, at }, staged the files staged once every one is approved;
 * say { text } adds to the block's conversation and answers { story, path, block, message,
 * conversation }. An [id] that is no story's ID, or a body that is none of these, is refused with
 * 400 before flai is asked. 403 { error, action, enable } while the action is off; 400 with flai's
 * sentence when it refuses, such as a block the file does not have; 501 when the host flai is older.
 */
export const POST: RequestHandler = ({ params, request }) =>
	respond(async (): Promise<MergeBlockDone> => {
		const story = mergeStoryParam(params.id);
		const req = upgradeBlockRequest(
			await request.json().catch(() => null),
			rebaseMergeWords(story)
		);
		const r = repo();
		const after = async () => ({
			file: await r.mergeFile(story, req.path),
			status: await r.mergeStatus(story)
		});
		if (req.action === 'say') {
			const data = await r.mergeBlock(story, req);
			return { action: req.action, data, ...(await after()) };
		}
		const data = await r.mergeBlock(story, req);
		return { action: req.action, data, ...(await after()) };
	});
