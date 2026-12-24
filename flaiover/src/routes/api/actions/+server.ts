import { agent } from '$lib/server/agent';
import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/** A request ID as the page makes one for a run it follows: crypto.randomUUID()'s form. */
const REQUEST_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/**
 * The host actions turned on only in a shell on the host, for which a refusal names no Turn on action
 * (ADR-0402 § 4, ADR-0039, ADR-0086, ADR-0158, ADR-0067).
 */
const SHELL_ONLY = new Set(['settings', 'auto-approve', 'auto-upgrade', 'auto-publish']);

/**
 * How long an action's write is waited for: as long as the longest write route waits (a checks run, an
 * import), since the page follows the run by its request ID and does not wait on this answer.
 */
const WRITE_MS = 2 * 60 * 60 * 1000;

/** An action's call, as the page posts it: the action's method and params, and the run's request ID. */
type Call = {
	method: string;
	params: Record<string, unknown>;
	host_action?: string;
	request_id: string;
};

/** The action that turns a host action on, as a refusal names it beside its words (ADR-0402 § 2). */
type TurnOn = {
	method: 'settings.action';
	params: { action: string; on: true };
	label: string;
	follow: { kind: 'answer' };
};

const isObject = (v: unknown): v is Record<string, unknown> =>
	v !== null && typeof v === 'object' && !Array.isArray(v);

/** The call a posted body holds, or a 400 naming what is wrong with it. */
function callOf(body: unknown): Call {
	if (!isObject(body))
		throw new RepoError(400, 'send a JSON object: {method, params, host_action?, request_id}');
	const { method, params, host_action, request_id } = body;
	if (typeof request_id !== 'string' || !REQUEST_ID.test(request_id))
		throw new RepoError(400, 'request_id must be a UUID the page made for this run');
	if (typeof method !== 'string' || !method)
		throw new RepoError(400, 'method must name a write of the host API, such as item.move');
	if (!isObject(params)) throw new RepoError(400, `params of ${method} must be a JSON object`);
	for (const key of ['project', 'request_id'])
		if (key in params)
			throw new RepoError(400, `params of ${method} must not carry ${key}: the dashboard adds it`);
	if (host_action !== undefined && (typeof host_action !== 'string' || !host_action))
		throw new RepoError(400, 'host_action must name a host action, or be left out');
	return { method, params, request_id, ...(host_action ? { host_action } : {}) };
}

/** The Turn on action for a host action the dashboard may turn on. */
function turnOn(action: string): TurnOn {
	return {
		method: 'settings.action',
		params: { action, on: true },
		label: `Turn on ${action}`,
		follow: { kind: 'answer' }
	};
}

/**
 * Refuse with 403 a host action the project does not have on, as project.info's host_actions says,
 * asked afresh since host actions are kept in the host's configuration, not the project's files.
 */
async function requireOn(action: string): Promise<void> {
	const info = await repo().ask<{ host_actions?: Record<string, boolean> }>('project.info');
	if (info.host_actions?.[action] === true) return;
	const shell = SHELL_ONLY.has(action);
	throw new RepoError(
		403,
		shell
			? `the host action "${action}" is off for this project, and is turned on only in a shell on the host`
			: `the host action "${action}" is off for this project`,
		{ action, actions: shell ? [] : [turnOn(action)] }
	);
}

/**
 * POST {method, params, host_action?, request_id}: run an action's method (ADR-0402 § 1). The page
 * makes the request ID, so that it can follow a run-kind write by its run record while the write still
 * runs (§ 5). A method the connected flai did not offer in its hello is refused 400; a host_action the
 * project does not have on is refused 403 with {action, actions}, actions naming its Turn on action
 * unless it is turned on only in a shell. flai's write stays the authority: its refusals pass through
 * with their data, a refusal's own actions among them. A write of the host (host.*) is not retried on a
 * lost connection, as the host's own routes do not retry it. Answers {request_id, data}.
 */
export const POST: RequestHandler = ({ request }) =>
	respond(async () => {
		const call = callOf(await request.json().catch(() => null));
		const offered = agent().offered();
		if (offered && !offered.includes(call.method))
			throw new RepoError(400, `the host flai offers no method ${call.method}`);
		if (call.host_action) await requireOn(call.host_action);
		const { data } = await repo().write(call.method, call.params, {
			request_id: call.request_id,
			timeoutMs: WRITE_MS,
			retry: !call.method.startsWith('host.')
		});
		return { request_id: call.request_id, data };
	});

/**
 * GET ?request_id=…: the run record of the write sent with that request ID, as flai's run.status
 * answers it (ADR-0402 § 5); 404 when flai keeps none for it.
 */
export const GET: RequestHandler = ({ url }) =>
	respond(async () => {
		const id = url.searchParams.get('request_id') ?? '';
		if (!REQUEST_ID.test(id))
			throw new RepoError(400, 'request_id must be the UUID the run was started with');
		return repo().ask<Record<string, unknown>>('run.status', { request_id: id });
	});
