import { NEEDS_FLAI } from '$lib/flaineed';
import { agent, heldBudget, tooOld, tooOldNeed, type Refusal } from '$lib/server/agent';
import { version } from '$lib/server/metrics';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * What the operator is told of a flai this dashboard refused as unsigned, and what to do (S-0237).
 * It names shell commands, not an Upgrade flai button: the dashboard refuses an unsigned flai's
 * calls (ADR-0070), so no button can reach it.
 */
function refusedError(r: Refusal): string {
	const who = r.flai ? `flai ${r.flai}` : 'a flai';
	return `this dashboard refused ${who} on the host: unsigned (${r.reason}); install a release of flai on the host with flai host upgrade, or with flai self-upgrade and then flai serve stop and flai dashboard; a development build of flai carries no stamp and is refused`;
}

/**
 * GET: whether a flai on the host has this dashboard connected (ADR-0029), and when it has, what it
 * says about the project: a round trip over the channel, so "connected" means it answers. Beside it,
 * `budget`, the providers flai serve holds every agent start on (S-0534), present only while it holds one.
 * Every answer carries `dashboard`, this dashboard's own version, beside `flai`, the connected flai's
 * (S-0544), so the nav rail can show both.
 */
export const GET: RequestHandler = () =>
	respond(async () => ({ ...(await hostFlai()), dashboard: version }));

/** The connection and what the connected flai says of the project, without the dashboard's version. */
async function hostFlai(): Promise<object> {
	const status = agent().status();
	// a flai refused as unsigned is never connected; the refusal is kept so the page can say why.
	// While a flai is connected the project is served, and a refused second flai is not news here.
	if (!status.connected)
		return status.refused ? { ...status, error: refusedError(status.refused) } : status;
	// a repository offered for import has no project.info to ask for; answering at all is enough
	if (status.candidate) return status;
	// a flai older than the dashboard: its need, which the host banner draws with Upgrade flai (S-1038)
	if (status.missing?.length)
		return {
			...status,
			error: tooOld(status.flai, status.missing),
			[NEEDS_FLAI]: tooOldNeed(status.flai, status.missing)
		};
	try {
		const [info, budget] = await Promise.all([
			agent().ask('project.info', {}, 2000),
			heldBudget(agent(), 2000)
		]);
		return budget ? { ...status, info, budget } : { ...status, info };
	} catch (err) {
		return { ...status, error: err instanceof Error ? err.message : String(err) };
	}
}
