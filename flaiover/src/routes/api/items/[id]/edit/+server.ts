import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';
import type { Agent } from '$lib/agent';
import type { CostOfDelay, Forecast } from '$lib/planning';

/**
 * An item's own words, changed after it was made (S-0085): title, nature, tags, touches, a story's
 * or epic's topics (S-0135), a story's after (S-0130), a story's forecast (S-1038), parent, and the body below its heading. flai does it on the host (item.show, item.edit, which are
 * `flai edit`): a retitle is kept in step in the file's name, the parent's list, the narrative, and
 * links; the repository is checked with the change in place; one commit holds every file touched.
 * What is the item's state (ID, type, status, transitions, blocks, owner, dates) is not reachable
 * from here.
 */

export type ItemView = {
	id: string;
	type: 'epic' | 'story' | 'task';
	status: string;
	title: string;
	nature: string;
	tags: string[];
	touches: string[];
	/** What a story or epic is about beyond its components (S-0135). */
	topics?: string[];
	/** The stories a story waits for until they are done (S-0130). */
	after?: string[];
	parent?: string;
	/** A story's agent, and the project's default a new story would get (S-0103). */
	agent?: Agent;
	default_agent?: Agent;
	/** An epic's or story's cost of delay, and the ISO 4217 code its amounts are in (S-0204). */
	cost_of_delay?: CostOfDelay;
	currency?: string;
	/** A story's forecast: its expected duration and delivery, and who set it and when (S-1038). */
	forecast?: Forecast;
	body: string;
	path: string;
	hash: string;
	editable: boolean;
	reason?: string;
	natures: string[];
	parents: { id: string; title: string }[];
};

/** GET: the item as an editor loads it, with the hash a save must carry. */
export const GET: RequestHandler = ({ params }) =>
	respond(async () => (await repo().run<ItemView>('item.show', { id: params.id })).data);

const FIELDS = [
	'title',
	'nature',
	'tags',
	'topics',
	'touches',
	'after',
	'parent',
	'cost_of_delay',
	'body'
] as const;

/** The keys of a forecast item.edit takes, each text when given, and what it holds (S-1038). */
const FORECAST_KEYS = {
	duration: 'a duration such as 6h',
	delivery: 'a UTC time such as 2026-10-09T17:00:00Z',
	basis: 'one sentence'
} as const;

/** Why a forecast is not what item.edit takes, or null when it is. */
function badForecast(f: unknown): string | null {
	if (typeof f !== 'object' || f === null || Array.isArray(f))
		return 'forecast is an object: { duration?, delivery?, basis? }';
	const given = f as Record<string, unknown>;
	for (const [k, what] of Object.entries(FORECAST_KEYS))
		if (given[k] !== undefined && typeof given[k] !== 'string') return `forecast.${k} is ${what}`;
	return null;
}

/**
 * PUT { hash, title?, nature?, tags?, topics?, touches?, after?, parent?, agent?, cost_of_delay?, forecast?, clear_forecast?, body? }: change what is given and leave the
 * rest. cost_of_delay is { revenue_per_week?, penalty_per_week?, time_lost_per_cycle? } as text (S-0204): a key absent is
 * left, an empty one removed, and the operator is who set them. forecast is
 * { duration?, delivery?, basis? } as text (S-1038): duration a Go duration such as 6h, delivery a
 * UTC time such as 2026-10-09T17:00:00Z; a key absent is left, an empty one removed.
 * clear_forecast true removes the story's forecast; flai refuses it beside a forecast.
 * 409 { error, current, hash } when the item changed after it was read; 422 { error, findings }
 * when flai check refuses the change, and then nothing was changed; 400 for a value that is not
 * what it should be.
 */
export const PUT: RequestHandler = ({ params, request }) =>
	respond(async () => {
		const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
		if (typeof body.hash !== 'string' || !body.hash)
			throw new RepoError(400, 'hash is required: the one the item was loaded with');
		const change: Record<string, unknown> = { id: params.id, hash: body.hash };
		for (const f of FIELDS) if (body[f] !== undefined && body[f] !== null) change[f] = body[f];
		// a story's forecast: only the keys given change (S-1038)
		if (body.forecast !== undefined) {
			const why = badForecast(body.forecast);
			if (why) throw new RepoError(400, why);
			change.forecast = body.forecast;
		}
		if (body.clear_forecast !== undefined) {
			if (typeof body.clear_forecast !== 'boolean')
				throw new RepoError(400, 'clear_forecast is true or false');
			if (body.clear_forecast) change.clear_forecast = true;
		}
		// a story's agent replaces what it has; null removes it (S-0103)
		if (body.agent !== undefined) change.agent = body.agent;
		if (Object.keys(change).length === 2) throw new RepoError(400, 'nothing to change');
		const { data, warnings } = await repo().write<Record<string, unknown>>('item.edit', change);
		return { ...data, log: warnings };
	});
