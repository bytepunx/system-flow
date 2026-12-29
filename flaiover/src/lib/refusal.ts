// A refusal of the host API, as the dashboard's API routes answer it (S-1036, ADR-0402): respond()
// in lib/server/respond.ts returns flai's error data beside its message, { ...data, error }. flai
// from S-1035 on puts the steps that resolve a refusal in data's actions, such as a Turn on for a
// host action that is off; an older flai gives only the command that turns it on, enable, which
// the dashboard no longer shows. refusalOf reads the body into a Refusal, with flai's sentence that
// gives the command taken out of its message, and refusalCase says what Refusal.svelte draws.

import { actionsOf, type Action } from '$lib/actions';

/**
 * A refusal: its message, without the sentence that gives the enable command; the actions that
 * resolve it; for a step kept to a shell on the host, the operators guide's reason, ending in its
 * full stop, and section; and, for a host action that is off, which one, the command an older flai
 * gave, and whether it must be on for every project. A reason with no guide is flai's own words,
 * not the guide's. another says the page has a button for one of its steps already, so that a step
 * kept to a shell is another way (see withoutSteps).
 */
export type Refusal = {
	message: string;
	actions: Action[];
	action?: string;
	enable?: string;
	reason?: string;
	guide?: string;
	hostwide?: boolean;
	another?: boolean;
};

/**
 * What a refusal draws: its actions, with a step kept to a shell under them when it names the
 * guide; Upgrade flai, for a host action that is off whose refusal an older flai gave without a
 * Turn on; a step kept to a shell alone, such as a host action turned on only there, with the
 * guide's reason; or its message alone.
 */
export type RefusalCase = 'actions' | 'upgrade' | 'shell-only' | 'plain';

/** The operators guide's section on each step kept to a shell on the host, and why (ADR-0385). */
export const SHELL_GUIDE = 'docs/operators/index.md#what-you-still-do-in-a-shell';

const COMMAND = /\bflai serve enable\s+([\w-]+)/;
const RUN_SENTENCE = /^on the host\b.*\brun:/i;

const text = (v: unknown): string | undefined => (typeof v === 'string' && v ? v : undefined);
const ended = (s: string): string => (!s || /[.!?]$/.test(s) ? s : `${s}.`);

/**
 * message without each sentence that gives the command turning a host action on: one that contains
 * enable, a flai serve enable command, or "On the host … run:"; the rest trimmed, ending in its
 * full stop, or '' when nothing is left.
 */
export function withoutCommand(message: string, enable?: string): string {
	return ended(
		message
			.trim()
			.split(/(?<=[.!?])\s+/)
			.filter((s) => !((enable && s.includes(enable)) || COMMAND.test(s) || RUN_SENTENCE.test(s)))
			.join(' ')
			.trim()
	);
}

/**
 * The Refusal a failed response's JSON body gives: its error, else fallback, as the message; its
 * actions; and the host action it names, else the one its enable command turns on.
 */
export function refusalOf(body: unknown, fallback = ''): Refusal {
	const b =
		body !== null && typeof body === 'object' && !Array.isArray(body)
			? (body as Record<string, unknown>)
			: {};
	const enable = text(b.enable);
	const action = text(b.action) ?? enable?.match(COMMAND)?.[1];
	const reason = ended(text(b.reason)?.trim() ?? '');
	const guide = text(b.guide);
	return {
		message: withoutCommand(text(b.error) ?? fallback, enable),
		actions: actionsOf(b.actions),
		...(action ? { action } : {}),
		...(enable ? { enable } : {}),
		...(reason ? { reason } : {}),
		...(guide ? { guide } : {}),
		...(b.hostwide === true ? { hostwide: true } : {})
	};
}

/** The Refusal a failed fetch Response gives, its status text the message when its body has none. */
export async function refusalFrom(r: Response, fallback?: string): Promise<Refusal> {
	const body: unknown = await r.json().catch(() => null);
	return refusalOf(body, fallback ?? (r.statusText || `HTTP ${r.status}`));
}

/**
 * What r draws, shellOnly being the host actions turned on only in a shell: its actions when it has
 * any; shell-only for a host action in shellOnly or a refusal that names the guide; upgrade for
 * another host action an older flai refused with only its enable command; plain otherwise.
 */
export function refusalCase(r: Refusal, shellOnly: readonly string[]): RefusalCase {
	if (r.actions.length) return 'actions';
	if (r.guide || (r.action && shellOnly.includes(r.action))) return 'shell-only';
	if (r.action && r.enable) return 'upgrade';
	return 'plain';
}

/** A failed answer as a page with words of its own for the message draws it: see refusalParts. */
export type RefusalParts = { message: string; rest?: Refusal };

/**
 * A failed response's JSON body for a page that draws the message itself, with links in it: the
 * message, and rest, the Refusal without its message, for Refusal.svelte to draw under it. rest is
 * absent when the message is all there is, and the message is then flai's words as they came.
 */
export function refusalParts(
	body: unknown,
	fallback: string,
	shellOnly: readonly string[]
): RefusalParts {
	const refusal = refusalOf(body, fallback);
	if (refusalCase(refusal, shellOnly) === 'plain') {
		return { message: text((body as { error?: unknown } | null)?.error) ?? fallback };
	}
	return { message: refusal.message, rest: { ...refusal, message: '' } };
}

/** Whether a starts the agent of story: a start and a restart are one step (S-1072). */
export const startsAgentOf = (a: Action, story: string): boolean =>
	(a.method === 'agent.start' || a.method === 'agent.restart') && a.params?.id === story;

/**
 * rest, as refusalParts gives it, without the actions the page has a button for already, those has
 * picks out: one step has one button (S-1072). undefined when nothing more is left to draw.
 */
export function withoutSteps(
	rest: Refusal | undefined,
	has: (a: Action) => boolean,
	shellOnly: readonly string[]
): Refusal | undefined {
	if (!rest) return undefined;
	const actions = rest.actions.filter((a) => !has(a));
	if (actions.length === rest.actions.length) return rest;
	const left: Refusal = { ...rest, actions, another: true };
	// upgrade is for a flai that gave no action, and this one did
	const draws = ['actions', 'shell-only'].includes(refusalCase(left, shellOnly));
	return draws ? left : undefined;
}

/** What a page that says each answer of flai's in one line says of it, and a refusal's rest. */
export type Said = { text: string; rest?: Refusal };

/**
 * What such a page says of a failed response's JSON body: refused, with the message, and rest as
 * refusalParts gives it, for Refusal.svelte to draw under the line.
 */
export function refusalSaid(body: unknown, fallback: string, shellOnly: readonly string[]): Said {
	const { message, rest } = refusalParts(body, fallback, shellOnly);
	return { text: message ? `refused: ${message}` : 'refused', ...(rest ? { rest } : {}) };
}
