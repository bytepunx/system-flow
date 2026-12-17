import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import { version } from '$lib/server/metrics';
import type { RequestHandler } from './$types';

/**
 * The docker-proxy flai found holding the dashboard's published port (ADR-0267): its PID and,
 * when its arguments name them, the container address it forwards to.
 */
export type PortHolder = {
	pid: number;
	host_ip?: string;
	host_port: number;
	container_ip?: string;
	container_port?: string;
};

/** What flai dashboard status --json reports (S-0081), asked as dashboard.status, a read. */
export type DashboardStatus = {
	container: string;
	/** True for every state but gone, so a port-held dashboard is running here too. */
	running: boolean;
	/**
	 * How the dashboard stands, as the host's watch sees it (ADR-0267); absent from a flai older
	 * than the look. port-held: another process holds its published port.
	 */
	state?: 'running' | 'not-answering' | 'port-held' | 'gone';
	/** Set with port-held when flai found the docker-proxy that holds the port. */
	port_holder?: PortHolder;
	image?: string;
	url?: string;
	serves?: string[];
};

const ACTIONS = ['check', 'versions', 'restart', 'upgrade', 'stop'] as const;
type Action = (typeof ACTIONS)[number];

/**
 * GET: what the dashboard container is running, and whether the operator has enabled the
 * dashboard host action (S-0081), which gates restart, upgrade, and stop. No flai connected reads
 * as not running, not an error: the host flai banner already says why. `version` is this
 * dashboard's own (S-0544): the one answering is the one running, whatever tag its image names.
 * `state` and `port_holder` pass through as flai gives them (ADR-0393 item 7), so the Host page
 * shows a dashboard whose port another process holds as port held, not running.
 */
export const GET: RequestHandler = () =>
	respond(async () => {
		try {
			const { data } = await repo().run<DashboardStatus>(
				'dashboard.status',
				{},
				{ timeoutMs: 15000 }
			);
			return { ...data, version, dashboard_enabled: await dashboardEnabled() };
		} catch (e) {
			if (e instanceof RepoError && e.status === 503) {
				return { container: 'flaiover', running: false, version, dashboard_enabled: false };
			}
			throw e;
		}
	});

async function dashboardEnabled(): Promise<boolean> {
	try {
		const info = await repo().ask<{ host_actions?: Record<string, boolean> }>('project.info');
		return info.host_actions?.dashboard === true;
	} catch {
		return false;
	}
}

/**
 * POST {action, tag}: check reports whether a newer image is available, changing nothing (a read
 * that pulls — S-0081), with `version`, this dashboard's own, beside flai's `release`, the one
 * available, so the page names both (S-0544); versions lists the published releases (S-0298), a read; restart,
 * upgrade, and stop are the dashboard host action, gated the same way Publish is (flai serve
 * enable dashboard). Upgrade swaps to the configured tag, or once to the one tag names, which flai
 * on the host checks is a published X.Y.Z (ADR-0117).
 * Real Docker time: restart and upgrade get generous timeouts, upgrade longest of all since it
 * pulls an image and waits for a temporary container to answer healthy before it touches anything
 * running. 403 with what enables it while the operator has not; the running container is never
 * stopped until a new one has proven itself, so a failed upgrade is an ordinary error, not a
 * partial one.
 */
export const POST: RequestHandler = ({ request }) =>
	respond(async () => {
		const body = (await request.json().catch(() => ({}))) as { action?: string; tag?: unknown };
		const action = body.action;
		if (!action || !ACTIONS.includes(action as Action)) {
			throw new RepoError(400, `action must be one of ${ACTIONS.join(', ')}`);
		}
		if (action === 'check') {
			const { data } = await repo().run('dashboard.check', {}, { timeoutMs: 120000 });
			return { ...(data as Record<string, unknown>), version };
		}
		if (action === 'versions') {
			const { data } = await repo().run('dashboard.versions', {}, { timeoutMs: 120000 });
			return data;
		}
		const tag = action === 'upgrade' ? body.tag : undefined;
		if (tag !== undefined && (typeof tag !== 'string' || !tag)) {
			throw new RepoError(
				400,
				'tag must be a release such as 1.2.3, or left out for the configured one'
			);
		}
		const timeoutMs = action === 'upgrade' ? 300000 : 60000;
		const { data, warnings } = await repo().write(
			`dashboard.${action}`,
			tag === undefined ? {} : { tag },
			{ timeoutMs }
		);
		return { ...(data as Record<string, unknown>), log: warnings };
	});
