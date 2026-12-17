import { repo } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { IssueWritten } from '$lib/issues';
import type { RequestHandler } from './$types';

/**
 * POST { reason }: close an issue (flai's issue.close on the host, S-0982), in the main checkout and
 * committed there on its own. Answers the issue with committed, commit, and commit_error, and flai's
 * warnings as log; flai's refusals, such as one for a missing reason, pass through with its words.
 */
export const POST: RequestHandler = ({ params, request }) =>
	respond(async () => {
		const body = (await request.json().catch(() => ({}))) as { reason?: string };
		const { data, warnings } = await repo().write<Omit<IssueWritten, 'log'>>('issue.close', {
			id: params.id,
			reason: body.reason ?? ''
		});
		return { ...data, log: warnings } satisfies IssueWritten;
	});
