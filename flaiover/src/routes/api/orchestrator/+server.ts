// The orchestrator page's read and its stop and start (S-0228): whether the orchestrate host action
// is on, whether the operator holds the orchestrator stopped, its activity document, and its runs,
// each asked of flai on the host.

import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { StrategicStatus } from '$lib/server/agent';
import {
	activityDocument,
	activityPageAsked,
	costRuns,
	currentRun,
	newestFirst,
	ORCHESTRATOR_ACTIONS,
	pageActivity,
	type OrchestratorAction,
	type OrchestratorView,
	type RawActivityDocument
} from '$lib/strategic';
import type { RequestHandler } from './$types';

/** An answer of flai's, or null when flai cannot be asked: the page then reads it as off and empty. */
const orNull = <T>(asked: Promise<T>): Promise<T | null> => asked.catch(() => null);

/** How many of the log's newest entries the answer gives as the orchestrator's last decisions. */
const DECISIONS = 5;

/**
 * GET ?page&size: whether the orchestrate host action is on (project.info's host_actions.orchestrate),
 * the page asked for of the orchestrator's activity document, newest first, whose entries are its
 * decisions, each summary with its reason, with which page it is (S-0947), its last five decisions,
 * the newest of the whole log whichever page is asked, and its runs from agent.status, newest first,
 * each costed from the whole log, with whether the operator holds it stopped. A flai that cannot be
 * asked reads as the action off, not held, and no runs; the activity document is the page's subject,
 * so failing to read it is the answer's error.
 */
export const GET: RequestHandler = ({ url }) =>
	respond(async (): Promise<OrchestratorView> => {
		const asked = activityPageAsked(url.searchParams);
		const [info, status, whole] = await Promise.all([
			orNull(repo().ask<{ host_actions?: Record<string, boolean> }>('project.info')),
			// with finished, since this page lists the orchestrator's past runs (S-0611)
			orNull(repo().ask<StrategicStatus>('agent.status', { finished: true })),
			repo()
				.ask<RawActivityDocument<'orchestrator'>>('activity.document', { kind: 'orchestrator' })
				.then(activityDocument)
		]);
		const newest = status?.state?.orchestrator ?? null;
		const runs = costRuns(
			[...(newest ? [newest] : []), ...(status?.state?.past_orchestrators ?? [])],
			whole.entries
		);
		return {
			enabled: info?.host_actions?.orchestrate === true,
			held: newest?.held === true,
			...pageActivity(whole, asked),
			decisions: newestFirst(whole.entries).slice(0, DECISIONS),
			run: currentRun(runs),
			runs
		};
	});

/**
 * POST { action }: stop is flai's orchestrate.stop, which ends the orchestrator's run and holds it
 * stopped while the orchestrate action stays on; start is orchestrate.start, which lifts the hold.
 * Each answers what flai answered; it is 403 with what enables it while the operator has not (flai
 * serve enable orchestrate), and 400 for an action that is neither.
 */
export const POST: RequestHandler = ({ request }) =>
	respond(async () => {
		const body = (await request.json().catch(() => null)) as { action?: unknown } | null;
		const action = body?.action;
		if (!ORCHESTRATOR_ACTIONS.includes(action as OrchestratorAction))
			throw new RepoError(
				400,
				`action must be one of ${ORCHESTRATOR_ACTIONS.join(', ')}, not ${JSON.stringify(action ?? null)}`
			);
		const { data } = await repo().write(`orchestrate.${action}`);
		return (data ?? {}) as Record<string, unknown>;
	});
