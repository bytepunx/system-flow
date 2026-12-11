import { repo } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * POST { epic?, story? }: make a backlog story from an open issue (flai's issue.story on the host,
 * S-0198), as the manifest's owner, committed on its own. With story, the story that recorded the
 * issue on its branch, flai reads the issue in that story's worktree and commits it there, naming the
 * new story (I-0456); without, it is main's issue. 422 { error, findings } when the check refuses the
 * story.
 */
export const POST: RequestHandler = ({ params, request }) =>
	respond(async () => {
		const body = (await request.json().catch(() => ({}))) as {
			epic?: string;
			story?: string;
		};
		const { data, warnings } = await repo().write<Record<string, unknown>>('issue.story', {
			id: params.id,
			...(body.epic ? { epic: body.epic } : {}),
			...(body.story ? { story: body.story } : {})
		});
		return { ...data, log: warnings };
	});
