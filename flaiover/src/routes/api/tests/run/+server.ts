import type { TestsRan } from '$lib/settings';
import { testRun, testsManual, tierParam } from '$lib/server/tests';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * POST /api/tests/run {tier}: a run of one manual tier by name in the main checkout, flai's test.run
 * with tier under the manual-tests host action (ADR-0391 §6), detached on the host; it answers once
 * the run ends, with the manual tiers read again, as GET /api/tests answers them, and the run as
 * ran, { passed, tiers }, a failed run included. The page reads GET /api/tests meanwhile, where the
 * tier shows running. A tier that is not a tier's name is refused with 400 before flai is asked;
 * 403 { error, action, enable } while manual-tests is off; flai's refusal word for word, such as a
 * tier the manifest does not declare or a run of it already under way; 501 when the host flai is
 * older than test.run's tier.
 */
export const POST: RequestHandler = ({ request }) =>
	respond(async (): Promise<TestsRan> => {
		const tier = tierParam(await request.json().catch(() => ({})));
		const ran = await testRun(tier);
		return { ...(await testsManual()), ran };
	});
