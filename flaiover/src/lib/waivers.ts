// A story's waivers: the operator's approvals of it with a criterion unticked, which then holds
// neither its move to review nor its acceptance (S-0969, ADR-0379, ADR-0406).

import { criteriaOf } from './review';

export type Waiver = { criterion: string; reason: string; by: string; at: string };

/** An unticked criterion of a story, by its number, with its waiver when the operator waived it. */
export type OpenCriterion = { n: number; text: string; waiver?: Waiver };

/**
 * What a thread asks the operator to waive, as threads.list serves it (S-1075, ADR-0408): each
 * criterion as the story has it now, n 0 for one reworded or removed since; the numbers of those
 * neither ticked nor waived; whether resolving the thread needs a reason for them; the action that
 * waives them, while the thread is not resolved; and why the story could not be read, if it could not.
 */
export type WaiverAsk = {
	story: string;
	criteria: { n: number; text: string; ticked: boolean; waived?: Waiver }[];
	unsettled: number[];
	needs_reason: boolean;
	error?: string;
	/** Decoded before drawing, as an entry's are. */
	actions?: unknown;
};

/** The criteria of a story's body left unticked; a waiver holds for its criterion's exact words. */
export function openCriteria(body: string, waivers: Waiver[] | undefined): OpenCriterion[] {
	return criteriaOf(body)
		.map((c, i) => ({ ...c, n: i + 1 }))
		.filter((c) => !c.checked)
		.map(({ n, text }) => ({
			n,
			text,
			waiver: (waivers ?? []).find((w) => w.criterion === text)
		}));
}
