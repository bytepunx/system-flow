import { repo } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * GET: a story's pull request, its required checks and its reviews (S-0394, ADR-0167), flai's
 * forge.status, a read of what flai serve last read from the forge and kept: `{ story,
 * pull_request, push, push_due, actions? }`, the pull request null when flai serve has read none;
 * push what flai last did for the story's branch (its outcome, its reason, when it ran, the head it
 * last pushed and when), null when it has pushed nothing; push_due whether a push is due; and,
 * only while one is, actions, Push to the forge as a served action (S-1042). Nothing here calls the
 * forge. A refusal, such as an ID that is not a story's, is answered with flai's status and words.
 */
export const GET: RequestHandler = ({ params }) =>
	respond(async () => (await repo().run('forge.status', { id: params.id })).data);
