// The Formulas page's read and its Run (S-0984, I-0494): the project's formulas, each with its
// inputs, its steps, and what flai check finds in it, and a run of one, each asked of flai on the
// host.

import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import { newerFlai } from '$lib/server/upgrade';
import type { RequestHandler } from './$types';

/**
 * GET: flai's formula.list, a read under no host action, as it answers it: { formulas, unloaded },
 * each formula with its name, title, description, nature, path, inputs, steps, and findings, any
 * one of which keeps it from running, and each formula file that does not load with why. 501
 * { error, needs_flai } when the host flai is older than formula.list (S-1038).
 */
export const GET: RequestHandler = () =>
	respond(() => newerFlai('list the formulas', 'formula.list', () => repo().ask('formula.list')));

/** A run's input as the form gives it: the input's name and the value typed for it. */
type RunInput = { name: string; value: string };

/** The run the body asks for, or 400 naming the field that is not what formula.run takes. */
function runParams(body: unknown): Record<string, unknown> {
	const b = (body ?? {}) as { name?: unknown; inputs?: unknown; epic?: unknown; ready?: unknown };
	if (typeof b.name !== 'string' || b.name.trim() === '')
		throw new RepoError(
			400,
			`name must be a formula's name, not ${JSON.stringify(b.name ?? null)}`
		);
	const inputs = b.inputs ?? [];
	const isInput = (i: unknown): i is RunInput =>
		typeof (i as RunInput)?.name === 'string' && typeof (i as RunInput)?.value === 'string';
	if (!Array.isArray(inputs) || !inputs.every(isInput))
		throw new RepoError(
			400,
			`inputs must be a list of { name, value }, each a string, not ${JSON.stringify(inputs)}`
		);
	const epic = b.epic ?? '';
	if (typeof epic !== 'string')
		throw new RepoError(400, `epic must be an epic's ID or empty, not ${JSON.stringify(epic)}`);
	const ready = b.ready ?? false;
	if (typeof ready !== 'boolean')
		throw new RepoError(400, `ready must be true or false, not ${JSON.stringify(ready)}`);
	return {
		name: b.name.trim(),
		inputs: inputs.map(({ name, value }) => ({ name, value })),
		...(epic.trim() ? { epic: epic.trim() } : {}),
		...(ready ? { ready } : {})
	};
}

/**
 * POST { name, inputs?, epic?, ready? }: flai's formula.run, a write under no host action, which
 * runs flai formula run with the formula's name, each input given, the epic when one is given, and
 * --ready when asked, and answers its result: the story it made, its path and status, a task per
 * step, the inputs taken, and the commit. A body that is not that shape is 400 before flai is
 * asked; flai's refusal comes back in its words (ADR-0016): 400 for a rule, such as a formula with
 * a finding or a required input left out, and 422 with the findings for an item flai check
 * refuses; 501 { error, needs_flai } when the host flai is older than formula.run (S-1038).
 */
export const POST: RequestHandler = ({ request }) =>
	respond(async () => {
		const params = runParams(await request.json().catch(() => null));
		const { data } = await newerFlai('run a formula', 'formula.run', () =>
			repo().write('formula.run', params)
		);
		return data;
	});
