// What needs a human (S-0042): threads awaiting the designer, open questions in narratives, stories
// in review, blocked items, and overlapping touches. flai on the host composes it from the files
// (S-0074, inbox.designer; not the agent's MCP inbox); the dashboard adds its own link to each
// entry, and to a thread's the steps its newest entry with actions offers as buttons (ADR-0402).
import type { Action } from '$lib/actions';
import type { Repo } from './repo';
import { currentProjectKey, defaultProjectKey } from './agent';
import { projectHref } from '$lib/projectlinks';

export type InboxKind = 'thread' | 'question' | 'review' | 'blocked' | 'overlap';
export type InboxEntry = {
	key: string; // stable: the same thing keeps the same key, so "new" means something
	kind: InboxKind;
	title: string;
	detail?: string;
	href: string; // a dashboard path
	at?: string;
	// The story or item this entry is about, when it has one: a question
	// entry needs it to answer in place (S-0090), not just to link out.
	item?: string;
	// On a thread, the recommendation awaiting the designer's confirmation, so it can be confirmed
	// in place (ADR-0090): its text without the source line, and the source apart.
	recommendation?: Recommendation;
	// On a thread, the actions of its newest entry that carries any, as threads.list serves them,
	// each with its host action and whether it is on (ADR-0402 § 2), such as a send-back's Rebase
	// and resolve; absent when none does.
	actions?: Action[];
};
export type Recommendation = {
	author: string;
	at: string;
	text: string;
	source?: { path: string; heading?: string };
};
export type Inbox = {
	total: number;
	counts: Record<InboxKind, number>;
	entries: InboxEntry[];
	notes: string[];
};

type FlaiEntry = Omit<InboxEntry, 'href' | 'recommendation'> & {
	path?: string;
	pending_recommendation?: Omit<Recommendation, 'source'> & {
		source?: Recommendation['source'] | null;
	};
};

/** An entry's text without the `Source:` paragraph flai ends it with when it cites one. */
export function withoutSource(text: string): string {
	return text.replace(/\n\nSource: [^\n]*$/, '').trim();
}

// A work item's file or a narrative, live or archived, names its item: wip/kanban/stories/S-0001-a.md, wip/agents/S-0001.md.
const itemPath =
	/^wip\/(?:archive\/)?(?:kanban\/(?:epics|stories|tasks)\/([A-Z]+-\d+)-[^/]*|agents\/([A-Z]+-\d+))\.md$/;

/** The item a repository path is the file or narrative of, if it is one. */
export function itemOf(path: string | undefined): string | undefined {
	const m = path ? itemPath.exec(path) : null;
	return m ? (m[1] ?? m[2]) : undefined;
}

/**
 * Where an entry leads, never to a document, where it could not be answered (S-0173): the review
 * page for a story in review; a question to its story's page, opened on it; a thread on an item, or
 * on an item's file or narrative, to that item's page opened on the thread (S-0155); any other
 * thread to the threads page opened on it (TH-0041); anything else to its item, else the board.
 * With a project, the link names it in its query (S-0878), so one opened from a notification or in
 * a new tab lands in the entry's project, not in whichever one the browser picked last.
 */
export function hrefFor(
	e: {
		kind: InboxKind;
		key?: string;
		item?: string;
		path?: string;
	},
	project?: string | null
): string {
	return projectHref(pageFor(e), project);
}

function pageFor(e: { kind: InboxKind; key?: string; item?: string; path?: string }): string {
	const item = e.item || itemOf(e.path);
	if (e.kind === 'review' && item) return `/review/${item}`;
	if (e.kind === 'question' && item && e.key)
		return `/items/${item}?question=${encodeURIComponent(e.key)}`;
	const thread = e.kind === 'thread' ? e.key?.replace(/^thread:/, '') : undefined;
	if (thread)
		return item
			? `/items/${item}?thread=${encodeURIComponent(thread)}`
			: `/threads?thread=${encodeURIComponent(thread)}`;
	if (item) return `/items/${item}`;
	return '/board';
}

/**
 * What needs a human in repo's project. project is the key its links name (S-0878): by default the
 * project of the request in progress; none for the default key, a dashboard serving one project with
 * no key, whose links have always been right without one.
 */
export async function inbox(repo: Repo, project: string = currentProjectKey()): Promise<Inbox> {
	const key = project === defaultProjectKey ? null : project;
	const got = await repo.remember<Omit<Inbox, 'entries'> & { entries: FlaiEntry[] | null }>(
		'inbox',
		'inbox.designer'
	);
	const entries = got.entries ?? [];
	// the threads are read only when a thread awaits the operator, once for all of them
	const actions = entries.some((e) => e.kind === 'thread')
		? await threadActions(repo)
		: new Map<string, Action[]>();
	return {
		total: got.total,
		counts: got.counts,
		notes: got.notes ?? [],
		entries: entries.map(({ path, pending_recommendation: p, ...e }) => {
			const acts = e.kind === 'thread' ? actions.get(e.key.replace(/^thread:/, '')) : undefined;
			return {
				...e,
				detail: e.detail || undefined,
				at: e.at || undefined,
				item: e.item || undefined,
				href: hrefFor({ kind: e.kind, key: e.key, item: e.item, path }, key),
				...(p && {
					recommendation: {
						author: p.author,
						at: p.at,
						text: withoutSource(p.text),
						...(p.source?.path && { source: p.source })
					}
				}),
				...(acts && { actions: acts })
			};
		})
	};
}

/**
 * The actions of each unresolved thread's newest entry that carries any, by thread ID, from one
 * threads.list read (ADR-0402 § 2): only flai's own entries carry them, so a later reply by an
 * agent or the operator leaves flai's step offered. A thread with none is left out.
 */
export async function threadActions(repo: Repo): Promise<Map<string, Action[]>> {
	const byThread = new Map<string, Action[]>();
	// threads.list serves each entry's actions (S-1031); a flai older than it serves none
	const threads: { id: string; entries?: { actions?: Action[] | null }[] | null }[] =
		await repo.threads();
	for (const t of threads) {
		const newest = (t.entries ?? []).findLast((e) => Array.isArray(e.actions) && e.actions.length);
		if (newest?.actions) byThread.set(t.id, newest.actions);
	}
	return byThread;
}
