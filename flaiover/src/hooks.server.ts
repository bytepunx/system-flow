// Server hooks: one span, one log line, and the golden-signal metrics per
// request (design/conventions/logging.md and telemetry.md). Errors are
// logged once, here, with the trace id.
import type { Handle, HandleServerError, ServerInit } from '@sveltejs/kit';
import { SpanStatusCode } from '@opentelemetry/api';
import { log } from '$lib/server/log';
import {
	inFlight,
	requestDuration,
	requestsTotal,
	routeLabel,
	statusClass,
	version,
	commit,
	recordBuildInfo
} from '$lib/server/metrics';
import { checkReleaseStamp, stampWarrantsWarning } from '$lib/server/release';
import { startTracing, traceId, withRequestSpan } from '$lib/server/otel';
import { authenticate, decide, initAuth } from '$lib/server/auth';
import { repo } from '$lib/server/repo';
import { startNotifier } from '$lib/server/notify';
import { projectIdentity, setIdentityHeaders } from '$lib/server/project';
import { agent, exposeAgentUpgrade, registry, withProject } from '$lib/server/agent';
import { EVENTS_PATH, EventsSocket } from '$lib/server/events-socket';
import { revalidateHtml } from '$lib/server/cache-control';
import { redirect, json } from '@sveltejs/kit';

export const init: ServerInit = async () => {
	// The image's own release stamp, checked once (S-0235): build_info says whether it verified, and a
	// build with a version that carries no valid stamp is warned about; a development build is not.
	const stamp = checkReleaseStamp({ version, commit });
	recordBuildInfo(stamp.state === 'signed');
	if (stampWarrantsWarning(stamp)) {
		log().warn(
			{
				component: 'server',
				state: stamp.state,
				reason: stamp.reason,
				path: stamp.path,
				err: stamp.error ?? undefined,
				version,
				commit
			},
			'release stamp not verified'
		);
	}
	const auth = initAuth();
	const tracing = await startTracing();
	// The server entry hands every upgrade to one router: /agent, the channel flai on the host dials,
	// to the hub (ADR-0029), and /api/events, the live events a page follows, to its socket (ADR-0182).
	exposeAgentUpgrade({ [EVENTS_PATH]: new EventsSocket() });
	const channel = agent().status().configured;
	// flai on the host says which files changed; the caches, /api/events, and the notifier listen (S-0073).
	const r = repo();
	await r.watch();
	// Webhook for new inbox entries, only when system-flow.yaml asks for it (S-0042). The manifest is
	// asked of flai, which may not have connected yet: try now, and again whenever one connects. The
	// registry, not agent(): before any flai has connected agent() is a placeholder that never will.
	let notifying = false;
	const startNotifying = async () => {
		if (notifying) return;
		try {
			notifying = (await startNotifier(r)) !== null;
		} catch (err) {
			log().debug({ component: 'notify', err: String(err) }, 'inbox webhook not started yet');
		}
	};
	registry().on('connected', () => void startNotifying());
	void startNotifying();
	log().info(
		{
			component: 'server',
			version,
			commit,
			release_stamp: stamp.state,
			tracing,
			auth,
			channel
		},
		'server started'
	);
};

const QUIET = new Set(['/_health', '/_ready', '/metrics']);

export const handle: Handle = async ({ event, resolve }) => {
	const method = event.request.method;
	const path = event.url.pathname;
	const route = routeLabel(event.route.id, path);
	const startedAt = process.hrtime.bigint();
	inFlight.inc();
	// Which project repo()/agent() resolve to for the length of this request (S-0080): the ?project=
	// query parameter a page or the client's api() helper sends; with none, the one project a
	// dashboard not yet told to serve several keeps working for, unchanged.
	const projectKey = event.url.searchParams.get('project');
	const run = <T>(fn: () => T): T => (projectKey ? withProject(projectKey, fn) : fn());
	try {
		return await run(() =>
			withRequestSpan(method, path, event.request.headers, async (span) => {
				const tid = traceId(span);
				const requestId = tid ? undefined : crypto.randomUUID();
				event.locals.traceId = tid ?? requestId;
				let status = 500;
				try {
					const auth = authenticate(event.request.headers);
					event.locals.auth = auth;
					// the query goes with the path into a login's next, so ?project= outlives it (S-0878)
					const decision = decide(
						path,
						method,
						auth,
						event.request.headers,
						process.env,
						event.url.search
					);
					if (decision.kind === 'unauthorized') {
						const response = json({ error: 'unauthorized' }, { status: 401 });
						status = 401;
						return response;
					}
					if (decision.kind === 'forbidden') {
						const response = json({ error: 'forbidden' }, { status: 403 });
						status = 403;
						return response;
					}
					if (decision.kind === 'login') {
						status = 303;
						redirect(303, `/login?next=${encodeURIComponent(decision.next)}`);
					}
					const response = revalidateHtml(await resolve(event));
					status = response.status;
					// Every API answer names its project (ADR-0024, kept by ADR-0030); refusals above do not,
					// so an unauthenticated caller learns nothing about what is served here.
					if (path.startsWith('/api/'))
						return setIdentityHeaders(response, await projectIdentity(repo()));
					return response;
				} finally {
					const seconds = Number(process.hrtime.bigint() - startedAt) / 1e9;
					span.setAttributes({ 'http.route': route, 'http.response.status_code': status });
					if (status >= 500) span.setStatus({ code: SpanStatusCode.ERROR });
					requestsTotal.labels(method, route, statusClass(status)).inc();
					requestDuration.labels(method, route).observe(seconds);
					if (!QUIET.has(path) && !path.startsWith('/_app/')) {
						log()[status >= 500 ? 'error' : 'info'](
							{
								component: 'http',
								trace_id: tid,
								request_id: requestId,
								method,
								route,
								path,
								status,
								duration_ms: Math.round(seconds * 1000)
							},
							'request handled'
						);
					}
				}
			})
		);
	} finally {
		inFlight.dec();
	}
};

export const handleError: HandleServerError = ({ error, event, status, message }) => {
	log().error(
		{
			component: 'http',
			trace_id: event.locals.traceId,
			route: event.route.id,
			path: event.url.pathname,
			status,
			err: error instanceof Error ? (error.stack ?? error.message) : String(error)
		},
		'request failed'
	);
	return { message };
};
