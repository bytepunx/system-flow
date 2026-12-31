import type { CheckoutView, MainStatus } from '$lib/checkout';
import { repo } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import { newerFlai } from '$lib/server/upgrade';
import type { RequestHandler } from './$types';

/**
 * GET /api/checkout: how git stands in the project's main checkout, flai's main.status on the host
 * (S-1096, ADR-0429), asked afresh each time since git changes there without flai, with
 * push_enabled, whether the push host action is on, from project.info. It needs no host action. 501
 * when the host flai is older than main.status. The page's writes go through /api/actions.
 */
export const GET: RequestHandler = () =>
	respond(async (): Promise<CheckoutView> => {
		const [status, push_enabled] = await Promise.all([
			newerFlai('show how git stands in the main checkout', 'main.status', () =>
				repo().ask<MainStatus>('main.status')
			),
			pushEnabled()
		]);
		return { ...status, push_enabled };
	});

// Whether the push host action is on; false when flai cannot say.
async function pushEnabled(): Promise<boolean> {
	try {
		const info = await repo().ask<{ host_actions?: Record<string, boolean> }>('project.info');
		return info.host_actions?.push === true;
	} catch {
		return false;
	}
}
