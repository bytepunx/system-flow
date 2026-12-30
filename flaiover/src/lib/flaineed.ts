// What this flai on the host cannot do yet, as data (S-1038, E-0043 § C): a refusal of the
// server's answers it under NEEDS_FLAI beside its words (lib/server/upgrade.ts), and
// UpgradeNotice.svelte draws it with an Upgrade flai button, the action upgradeAction makes, in
// place of telling the operator to upgrade flai in a shell.

import type { Action } from '$lib/actions';

/**
 * What needs a newer flai: what the page asked for, in words that follow "cannot" ("show the agent
 * images"); the host API method the connected flai lacks, where one is known; the flai release
 * that brings it, where METHODS in lib/server/agent.ts gives one; and the connected flai's version,
 * where known.
 */
export type FlaiNeed = { what: string; method?: string; release?: string; flai?: string };

/** The field of a refusal's body that holds its FlaiNeed. */
export const NEEDS_FLAI = 'needs_flai';

/** The host action host.upgrade needs (flai serve enable host). */
export const HOST_ACTION = 'host';

const text = (v: unknown): string | undefined => (typeof v === 'string' && v ? v : undefined);

/** The FlaiNeed a response body carries under NEEDS_FLAI, or undefined when it carries none. */
export function needOf(body: unknown): FlaiNeed | undefined {
	if (body === null || typeof body !== 'object') return undefined;
	const n = (body as Record<string, unknown>)[NEEDS_FLAI];
	if (n === null || typeof n !== 'object') return undefined;
	const r = n as Record<string, unknown>;
	const what = text(r.what);
	if (!what) return undefined;
	const need: FlaiNeed = { what };
	const method = text(r.method);
	const release = text(r.release);
	const flai = text(r.flai);
	if (method) need.method = method;
	if (release) need.release = release;
	if (flai) need.flai = flai;
	return need;
}

/**
 * One sentence saying what this flai cannot do yet, with flai's cause in parentheses where one is
 * given, and the release that can where one is known.
 */
export function needWords(need: FlaiNeed, cause?: string): string {
	const who = need.flai ? `flai ${need.flai}` : 'This flai';
	const why = cause ? ` (${cause})` : '';
	const can = need.release ? `; flai ${need.release} or newer can` : '';
	return `${who} cannot ${need.what} yet${why}${can}.`;
}

/**
 * The Upgrade flai action (ADR-0402): host.upgrade to the newest published release, followed by
 * the upgrade watch until flai answers on another version, under the host host action, on as
 * enabled says.
 */
export function upgradeAction(enabled: boolean): Action {
	return {
		method: 'host.upgrade',
		params: {},
		label: 'Upgrade flai',
		follow: { kind: 'upgrade' },
		host_action: HOST_ACTION,
		enabled
	};
}
