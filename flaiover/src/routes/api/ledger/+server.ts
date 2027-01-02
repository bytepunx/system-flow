import { currentProjectKey, defaultProjectKey } from '$lib/server/agent';
import { hrefFor } from '$lib/server/inbox';
import { repo } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import { countOf, readLedger, type LedgerLine } from '$lib/ledger';
import type { RequestHandler } from './$types';

/**
 * Where a line's thread opens, as the inbox links it: on its item's page, else on the threads page,
 * which is also where a thread whose item is gone opens.
 */
function threadHref(line: LedgerLine, project: string | null): string | null {
	if (!line.thread) return null;
	const on = line.item?.gone
		? {}
		: { item: line.item?.id || line.anchor.item, path: line.anchor.path };
	return hrefFor({ kind: 'thread', key: `thread:${line.thread}`, ...on }, project);
}

/**
 * GET: the decision ledger (S-1141, ADR-0433 § 10), flai's ledger.get on the host, each line with a
 * link to its thread. ?count=1 answers how many lines need the operator and whether the delegate is
 * on, with no line: every open tab asks it.
 */
export const GET: RequestHandler = ({ url }) =>
	respond(async () => {
		const ledger = readLedger(await repo().ledger());
		if (url.searchParams.get('count') === '1') return countOf(ledger);
		const key = currentProjectKey();
		const project = key === defaultProjectKey ? null : key;
		const linked = (lines: LedgerLine[]) =>
			lines.map((line) => ({ ...line, href: threadHref(line, project) }));
		return {
			...ledger,
			needs_you: linked(ledger.needs_you),
			decided: linked(ledger.decided),
			done: linked(ledger.done)
		};
	});
