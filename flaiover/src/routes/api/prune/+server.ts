import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * One leftover flai host prune lists (ADR-0393): a flaiover image the dashboard does not run, an
 * agent image no served project needs, or a finished story's agent cache folder. An image has its
 * ID and names, none when untagged; a folder its path, project, story, and the story's status.
 * size is in bytes. After a removal, removed says whether it went and error why it did not.
 */
export type PruneItem = {
	kind: 'flaiover-image' | 'agent-image' | 'cache-folder';
	id?: string;
	names?: string[];
	path?: string;
	project?: string;
	story?: string;
	story_status?: string;
	size: number;
	removed?: boolean;
	error?: string;
};

/** What flai host prune --json reports: the list, its total size, and how many went. */
export type PruneReport = {
	dry_run: boolean;
	items: PruneItem[];
	size: number;
	removed: number;
	failed: number;
};

/**
 * What GET answers: the dry run's list and whether the operator has enabled the host action,
 * which gates the removal; reason, with an empty list, when there is no flai to ask.
 */
export type PruneView = PruneReport & { host_enabled: boolean; reason?: string };

/**
 * GET: what flai host prune --dry-run would remove (host.prune_list, a read under no host
 * action, ADR-0393 item 6), and whether the host action is on. No flai connected reads as an
 * empty list with the reason, not an error: the host flai banner already says why. Listing sizes
 * every folder and asks Docker for every image, so it gets the reads' longer timeout.
 */
export const GET: RequestHandler = () =>
	respond(async (): Promise<PruneView> => {
		let list: PruneReport;
		try {
			({ data: list } = await repo().run<PruneReport>(
				'host.prune_list',
				{},
				{ timeoutMs: 120000 }
			));
		} catch (e) {
			if (e instanceof RepoError && e.status === 503) {
				return {
					dry_run: true,
					items: [],
					size: 0,
					removed: 0,
					failed: 0,
					host_enabled: false,
					reason: 'no host flai is connected'
				};
			}
			throw e;
		}
		return { ...list, items: list.items ?? [], host_enabled: await hostEnabled() };
	});

async function hostEnabled(): Promise<boolean> {
	try {
		const info = await repo().ask<{ host_actions?: Record<string, boolean> }>('project.info');
		return info.host_actions?.host === true;
	} catch {
		return false;
	}
}

/**
 * POST: runs flai host prune (host.prune, the host action, ADR-0393 item 6), which lists again
 * and removes what is left over then, and answers its report, each item with whether it went and
 * why not; an item not removed is still an answer, not an error. 403 with flai's words while the
 * operator has not enabled the host action. flai runs it detached for up to six minutes, as it
 * does host.upgrade, so the request waits as long; like the host's other writes it is not
 * retried on a lost connection: the page lists again, and the operator removes again if need be.
 */
export const POST: RequestHandler = () =>
	respond(async () => {
		const { data, warnings } = await repo().write<PruneReport>(
			'host.prune',
			{},
			{ timeoutMs: 360000, retry: false }
		);
		return { ...data, items: data.items ?? [], log: warnings };
	});
