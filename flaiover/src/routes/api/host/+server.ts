import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/** One process flai host keeps (S-0106): serve, or a project's MCP server with its root. */
export type HostChild = {
	name: string;
	root?: string;
	state: string;
	pid?: number;
	since?: string;
	version?: string;
	restarts: number;
	last_exit?: string;
	last_error?: string;
};

/** The running host: internal/host.Status (S-0106). */
export type HostStatus = {
	pid: number;
	version: string;
	started: string;
	updated?: string;
	addr?: string;
	children: HostChild[];
};

/**
 * The per-user service that starts flai host when the machine starts (S-0986, ADR-0390): what
 * flai host status --json reports as autostart, and what flai host autostart enable or disable
 * answers. refused and remains are set when the platform cannot run it; error, when flai could
 * not read it; linger, on Linux, says whether it starts at boot rather than at the first login.
 */
export type HostAutostart = {
	platform: string;
	manager?: string;
	supported: boolean;
	refused?: string;
	remains?: string;
	file?: string;
	installed: boolean;
	enabled: boolean;
	running: boolean;
	command?: string[];
	linger?: boolean;
	linger_refused?: string;
	error?: string;
};

/** What flai host status --json reports (S-0106), asked as host.status, a read. */
export type HostReport = {
	running: boolean;
	status?: HostStatus;
	/** A host that holds the machine's address for another config file. */
	elsewhere?: { pid: number; version: string; config?: string };
	/** Absent from a flai older than S-0986. */
	autostart?: HostAutostart;
};

/**
 * What GET answers: the host as it stands, or why there is none to show, and, whenever flai
 * reports it, whether the machine starts the host, which matters most when none is running.
 */
export type HostView = { host_enabled: boolean; autostart?: HostAutostart } & (
	(HostStatus & { running: true }) | { running: false; reason: string }
);

const ACTIONS = ['check', 'versions', 'start', 'stop', 'restart', 'upgrade'] as const;
type Action = (typeof ACTIONS)[number];
const PROCESSES = ['serve', 'mcp', 'all'] as const;

/**
 * GET: the host and the processes it keeps, and whether the operator has enabled the host action
 * (S-0107), which gates start, stop, restart, and upgrade. No flai connected, or no host running
 * for flai serve's config, reads as not running with the reason, not an error: the panel says
 * how to start one.
 */
export const GET: RequestHandler = () =>
	respond(async (): Promise<HostView> => {
		let report: HostReport;
		try {
			({ data: report } = await repo().run<HostReport>('host.status', {}, { timeoutMs: 15000 }));
		} catch (e) {
			if (e instanceof RepoError && e.status === 503) {
				return { running: false, reason: 'no host flai is connected', host_enabled: false };
			}
			throw e;
		}
		const host_enabled = await hostEnabled();
		const autostart = report.autostart ? { autostart: report.autostart } : {};
		if (report.running && report.status) {
			return { ...report.status, running: true, host_enabled, ...autostart };
		}
		const reason = report.elsewhere
			? `the machine's flai host (pid ${report.elsewhere.pid}) runs for another config, ${report.elsewhere.config ?? 'unnamed'}`
			: 'flai host is not running';
		return { running: false, reason, host_enabled, ...autostart };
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
 * POST {action, process, version}: check asks whether a newer flai is released, changing nothing,
 * and versions lists the published releases (S-0298), both reads; start, stop, and restart of
 * serve, the MCP servers, or all (host.process), and upgrade, are the host action, gated the way
 * the dashboard action is (flai serve enable host). Upgrade installs the newest release, or the
 * one version names, which flai on the host checks is a published X.Y.Z (ADR-0117). Stopping or
 * restarting serve, and an upgrade, end the very connection this request came on: the page expects
 * that and polls GET until it answers again. Upgrade gets the longest timeout, since it downloads
 * a release.
 *
 * POST {autostart: true|false}, with no action, turns on or off the service that starts flai host
 * when the machine starts (host.autostart, S-0986, ADR-0390 §9), the host action too, and answers
 * the service's state as flai reports it. Turning it off stops the service's host, which may be
 * the one whose serve this request came through, so it is not retried either.
 */
export const POST: RequestHandler = ({ request }) =>
	respond(async () => {
		const body = (await request.json().catch(() => ({}))) as {
			action?: string;
			process?: string;
			version?: unknown;
			autostart?: unknown;
		};
		if (body.autostart !== undefined && body.action === undefined) {
			if (typeof body.autostart !== 'boolean') {
				throw new RepoError(400, 'autostart must be true or false');
			}
			const { data, warnings } = await repo().write(
				'host.autostart',
				{ enabled: body.autostart },
				{ timeoutMs: 60000, retry: false }
			);
			return { ...(data as Record<string, unknown>), log: warnings };
		}
		const action = body.action;
		if (!action || !ACTIONS.includes(action as Action)) {
			throw new RepoError(400, `action must be one of ${ACTIONS.join(', ')}`);
		}
		if (action === 'check') {
			const { data } = await repo().run('host.check', {}, { timeoutMs: 120000 });
			return data as Record<string, unknown>;
		}
		if (action === 'versions') {
			const { data } = await repo().run('host.versions', {}, { timeoutMs: 120000 });
			return data;
		}
		// A write that ends the connection it came on is not retried when the connection is lost:
		// the serve that answers the retry has no record of it, and a serve restart ran twice.
		if (action === 'upgrade') {
			const version = body.version;
			if (version !== undefined && (typeof version !== 'string' || !version)) {
				throw new RepoError(
					400,
					'version must be a release such as 1.2.3, or left out for the newest'
				);
			}
			const { data, warnings } = await repo().write(
				'host.upgrade',
				version === undefined ? {} : { version },
				{ timeoutMs: 360000, retry: false }
			);
			return { ...(data as Record<string, unknown>), log: warnings };
		}
		const process = body.process;
		if (!process || !PROCESSES.includes(process as (typeof PROCESSES)[number])) {
			throw new RepoError(400, `process must be one of ${PROCESSES.join(', ')}`);
		}
		const { data, warnings } = await repo().write(
			'host.process',
			{ process, action },
			{ timeoutMs: 60000, retry: process === 'mcp' }
		);
		return { ...(data as Record<string, unknown>), log: warnings };
	});
