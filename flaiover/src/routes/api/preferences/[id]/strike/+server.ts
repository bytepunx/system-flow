import { repo } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/** POST { reason? }: strike a standing preference, as the operator (flai's preference.strike on the host, S-1141). */
export const POST: RequestHandler = ({ params, request }) =>
	respond(async () => {
		const body = ((await request.json().catch(() => null)) ?? {}) as { reason?: string };
		const { data, warnings } = await repo().write<Record<string, unknown>>('preference.strike', {
			id: params.id,
			reason: body.reason
		});
		return { ...data, warnings };
	});
