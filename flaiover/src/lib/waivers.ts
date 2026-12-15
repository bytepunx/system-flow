// A story's waivers: the operator's approvals that it goes to review with a criterion unticked
// (S-0969, ADR-0379).

import { criteriaOf } from './review';

export type Waiver = { criterion: string; reason: string; by: string; at: string };

/** An unticked criterion of a story, by its number, with its waiver when the operator waived it. */
export type OpenCriterion = { n: number; text: string; waiver?: Waiver };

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
