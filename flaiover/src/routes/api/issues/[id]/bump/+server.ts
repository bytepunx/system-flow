import { repo } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { IssueWritten } from '$lib/issues';
import type { RequestHandler } from './$types';

/**
 * POST { story?, cost?, note? }: record another occurrence of an issue (flai's issue.bump on the host,
 * S-0982), in the main checkout and committed there on its own. Answers the issue with committed,
 * commit, and commit_error, and flai's warnings as log; flai's refusals pass through with its words.
 */
export const POST: RequestHandler = ({ params, request }) =>
	respond(async () => {
		const body = (await request.json().catch(() => ({}))) as {
			story?: string;
			cost?: string;
			note?: string;
		};
		const { data, warnings } = await repo().write<Omit<IssueWritten, 'log'>>('issue.bump', {
			id: params.id,
			...(body.story ? { story: body.story } : {}),
			...(body.cost ? { cost: body.cost } : {}),
			...(body.note ? { note: body.note } : {})
		});
		return { ...data, log: warnings } satisfies IssueWritten;
	});
