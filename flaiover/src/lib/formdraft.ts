// A form's pending edits kept in the browser (S-0871): a form refilled from the server, remounted,
// or reloaded with the page loses what the user typed and had not saved. keepDraft writes the
// fields as filled and as the user has them to localStorage, per project and form, and
// restoreDraft lays those edits over the next read with rebase, saying whether the read changed a
// field the user changed too. Where localStorage is missing or blocked, nothing is kept.
import { rebase } from './form';
import { projectState } from './project.svelte';

const PREFIX = 'flaiover-draft';

type Draft = { hash: string; seed: object; current: object };

/** What restoreDraft gives back: the fields to show, the hash they were filled from, and whether
 * a field the user changed was changed by the new read too. */
export type Restored<T> = { fields: T; hash: string; conflict: boolean };

function storageKey(key: string): string {
	return `${PREFIX}:${projectState.current ?? ''}:${key}`;
}

function same(a: unknown, b: unknown): boolean {
	return JSON.stringify(a) === JSON.stringify(b);
}

function isObject(v: unknown): v is object {
	return typeof v === 'object' && v !== null;
}

function read(key: string): Draft | null {
	try {
		const raw = localStorage.getItem(storageKey(key));
		if (raw === null) return null;
		const d: unknown = JSON.parse(raw);
		if (!isObject(d)) return null;
		const { hash, seed, current } = d as Partial<Draft>;
		return typeof hash === 'string' && isObject(seed) && isObject(current)
			? { hash, seed, current }
			: null;
	} catch {
		return null;
	}
}

/** Keep the form's edits, made to the fields seed filled from the read with this hash, or forget
 * them when current is seed unchanged. */
export function keepDraft<T extends object>(key: string, hash: string, seed: T, current: T): void {
	try {
		if (same(seed, current)) localStorage.removeItem(storageKey(key));
		else localStorage.setItem(storageKey(key), JSON.stringify({ hash, seed, current }));
	} catch {
		/* private windows: the edits last for the page */
	}
}

/** The kept edits laid over fresh, a new read of the form's data, or null when none are kept. */
export function restoreDraft<T extends object>(key: string, fresh: T): Restored<T> | null {
	const d = read(key);
	if (!d) return null;
	const seed = d.seed as Record<string, unknown>;
	const current = d.current as Record<string, unknown>;
	const latest = fresh as Record<string, unknown>;
	const conflict = Object.keys(current).some(
		(k) => !same(current[k], seed[k]) && !same(seed[k], latest[k])
	);
	return { fields: rebase(d.seed as T, d.current as T, fresh), hash: d.hash, conflict };
}

/** Whether edits are kept for this form. */
export function hasDraft(key: string): boolean {
	return read(key) !== null;
}

/** Forget the form's kept edits, once saved or discarded. */
export function dropDraft(key: string): void {
	try {
		localStorage.removeItem(storageKey(key));
	} catch {
		/* private windows: nothing was kept */
	}
}
