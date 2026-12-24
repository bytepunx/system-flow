// What a host flai too old for a method answers the dashboard (S-1038, E-0043 § C): a 501 whose
// body carries the FlaiNeed under NEEDS_FLAI beside its words, so that a page draws
// UpgradeNotice.svelte with an Upgrade flai button in place of telling the operator to upgrade flai
// in a shell. The one helper every server module that asks a newer method uses.

import { NEEDS_FLAI, needOf, needWords, type FlaiNeed } from '$lib/flaineed';
import { releaseBringing } from './agent';
import { RepoError } from './repo';

/**
 * The 501 saying this flai cannot do what need names yet, with flai's cause in its words where one
 * is given, and need under NEEDS_FLAI in its body.
 */
export function needsNewerFlai(need: FlaiNeed, cause?: string): RepoError {
	return new RepoError(501, needWords(need, cause), { [NEEDS_FLAI]: need });
}

/**
 * Run fn, a 501 from a host flai without method answered as needsNewerFlai says, with what and
 * method and the release that brings method where METHOD_RELEASES names one; a 501 that carries its
 * need already, and every other outcome, passes through as it is.
 */
export async function newerFlai<T>(
	what: string,
	method: string | undefined,
	fn: () => Promise<T>
): Promise<T> {
	try {
		return await fn();
	} catch (e) {
		if (!(e instanceof RepoError) || e.status !== 501 || needOf(e.data)) throw e;
		const need: FlaiNeed = { what };
		if (method) {
			need.method = method;
			const release = releaseBringing([method]);
			if (release) need.release = release;
		}
		throw needsNewerFlai(need, e.message);
	}
}
