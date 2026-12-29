// A step kept to a shell on the host, as a refusal of flai's names it (I-0562): the operators guide's
// reason for it and the guide's section. refusal.ts reads it for the pages, and actions.ts for an
// action's button; ShellStep.svelte draws it.

/** The operators guide's section on each step kept to a shell on the host, and why (ADR-0385). */
export const SHELL_GUIDE = 'docs/operators/index.md#what-you-still-do-in-a-shell';

/**
 * A step kept to a shell: the guide's section, its reason, ending in its full stop, and the host
 * action it turns on, when it turns one on.
 */
export type ShellStep = { guide: string; reason?: string; action?: string };

export const text = (v: unknown): string | undefined =>
	typeof v === 'string' && v ? v : undefined;

/** s ending in its full stop; '' for nothing. */
export const ended = (s: string): string => (!s || /[.!?]$/.test(s) ? s : `${s}.`);

/** The step kept to a shell a refusal's JSON body names, or undefined when it names no guide. */
export function shellStepOf(body: Record<string, unknown>): ShellStep | undefined {
	const guide = text(body.guide);
	if (!guide) return undefined;
	const reason = ended(text(body.reason)?.trim() ?? '');
	const action = text(body.action);
	return { guide, ...(reason ? { reason } : {}), ...(action ? { action } : {}) };
}
