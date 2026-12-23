import { MERGE_ACTION, type MergeView } from '$lib/merge';
import { mergeStoryParam, repo } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * GET /api/merge/[id]: the story's rebase merge, flai's merge.status on the host (S-1028, S-1027,
 * ADR-0400 §8), asked afresh each time, as { story, merge, enabled }: merge the open merge's rebase
 * record with its round, each file's status, line counts per class, and block counts per decision,
 * or null while none is open, and whether the rebase-merge host action the block writes need is on,
 * from project.info's host_actions, as GET /api/upgrade says template-upgrade's. It needs no host
 * action. An [id] that is no story's ID is refused with 400 before flai is asked; a flai that cannot
 * answer project.info reads as the action off. 501 when the host flai is older than merge.status.
 */
export const GET: RequestHandler = ({ params }) =>
	respond(async (): Promise<MergeView> => {
		const story = mergeStoryParam(params.id);
		const [status, enabled] = await Promise.all([repo().mergeStatus(story), mergeEnabled()]);
		return { ...status, enabled };
	});

// Whether the rebase-merge host action is on; false when flai cannot say.
async function mergeEnabled(): Promise<boolean> {
	try {
		const info = await repo().ask<{ host_actions?: Record<string, boolean> }>('project.info');
		return info.host_actions?.[MERGE_ACTION] === true;
	} catch {
		return false;
	}
}
