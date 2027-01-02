import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { OverruleRequest } from '$lib/ledger';
import type { RequestHandler } from './$types';

/**
 * POST { answer, decision, preference?, applies? }: overrule the delegate's decision of the time
 * decision, as the operator (flai's thread.overrule on the host, S-1141, ADR-0433 § 10).
 */
export const POST: RequestHandler = ({ params, request }) =>
	respond(async () => {
		const body = ((await request.json().catch(() => null)) ?? {}) as Partial<OverruleRequest>;
		if (typeof body.answer !== 'string' || !body.answer.trim())
			throw new RepoError(400, 'answer is required: what holds in place of the decision');
		if (typeof body.decision !== 'string' || !body.decision.trim())
			throw new RepoError(
				400,
				'decision is required: the time of the decision you read, as GET /api/ledger gives it'
			);
		const { data, warnings } = await repo().write<Record<string, unknown>>('thread.overrule', {
			id: params.id,
			answer: body.answer,
			decision: body.decision,
			preference: body.preference,
			applies: body.applies
		});
		return { ...data, warnings };
	});
