import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Listener } from '$lib/events';
import {
	actionsOf,
	BASELINE_WAIT_MS,
	DISCONNECT_MS,
	FALLBACK_MS,
	HOST_BACK_MS,
	openNarrative,
	POLL_MS,
	requestID,
	RESOLVE_EVERY,
	run,
	type Action,
	type RunState
} from './actions';

// The host as the dashboard's API answers it: each route a handler of the request's body, giving a
// status and a JSON body, an error to throw, or a promise that never settles for a request that
// hangs. A route with no handler answers 404.
type Reply = { status?: number; body?: unknown };
type Handler = (body?: Record<string, unknown>) => Reply | Error | Promise<never>;
const routes = new Map<string, Handler>();
const asked: string[] = [];
const posted: Record<string, unknown>[] = [];

const api = vi.fn(async (path: string, init: RequestInit = {}) => {
	const method = init.method ?? 'GET';
	const body = init.body ? (JSON.parse(String(init.body)) as Record<string, unknown>) : undefined;
	asked.push(`${method} ${path}`);
	if (body) posted.push(body);
	const h = routes.get(`${method} ${path}`);
	const r = h ? await h(body) : { status: 404, body: { error: 'no route' } };
	if (r instanceof Error) throw r;
	const status = r.status ?? 200;
	return { ok: status >= 200 && status < 300, status, json: async () => r.body ?? {} };
});
vi.mock('$lib/api', () => ({ api: (path: string, init?: RequestInit) => api(path, init) }));

// The live events: the listeners and reconnection callbacks the module holds, told what the test
// says flai serve sent. debounced is the real one.
const listeners = new Set<Listener>();
const reconnects = new Set<() => void>();
vi.mock('$lib/events', async (importActual) => ({
	...(await importActual<typeof import('$lib/events')>()),
	listen: (l: Listener) => {
		listeners.add(l);
		return () => void listeners.delete(l);
	},
	onReconnect: (f: () => void) => {
		reconnects.add(f);
		return () => void reconnects.delete(f);
	}
}));
const emit = (f: (l: Listener) => void) => [...listeners].forEach(f);

const on = (route: string, h: Handler) => routes.set(route, h);
const answer =
	(body: unknown, status = 200) =>
	() => ({ status, body });
/** Answers each read in turn, the last one again after. */
const inTurn = (...bodies: unknown[]) => {
	let i = 0;
	return () => ({ body: bodies[Math.min(i++, bodies.length - 1)] });
};
const hang = () => new Promise<never>(() => {});
const settle = () => vi.advanceTimersByTimeAsync(0);
const reads = (route: string) => asked.filter((a) => a === route).length;

function action(method: string, kind: Action['follow']['kind'], story?: string, params = {}) {
	return {
		method,
		params,
		label: 'Do it',
		follow: story ? { kind, story } : { kind },
		host_action: 'x',
		enabled: true
	} as Action;
}

/** Runs the action and keeps every state it reports. */
function start(a: Action) {
	const states: RunState[] = [];
	const stop = run(a, (s) => states.push(s));
	return { states, stop, last: () => states[states.length - 1] };
}

/** Routes POST /api/actions to the write's answer. */
const writes = (data: unknown = {}) =>
	on('POST /api/actions', (b) => ({ body: { request_id: b?.request_id, data } }));

const runPath = () => `GET /api/actions?request_id=${posted[0]?.request_id}`;

beforeEach(() => {
	vi.useFakeTimers();
	routes.clear();
	asked.length = 0;
	posted.length = 0;
	listeners.clear();
	reconnects.clear();
});
afterEach(() => {
	vi.useRealTimers();
	vi.unstubAllGlobals();
});

describe('actionsOf (ADR-0402 §1)', () => {
	it('reads each action as the host API serves it, and drops what is not one', () => {
		const served = {
			method: 'settings.action',
			params: { action: 'kluster', enabled: true },
			label: 'Turn on kluster',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled: false
		};
		expect(
			actionsOf([
				served,
				{
					method: 'accept.resolve',
					params: null,
					label: 'Rebase and resolve',
					follow: { kind: 'resolve', story: 'S-0001' },
					confirm: 'Sure?'
				},
				{ method: '', label: 'x', follow: { kind: 'answer' } },
				{ method: 'a.b', label: 'x', follow: { kind: 'teleport' } },
				{ method: 'a.b', follow: { kind: 'run' } },
				null,
				'run'
			])
		).toEqual([
			served,
			{
				method: 'accept.resolve',
				params: null,
				label: 'Rebase and resolve',
				follow: { kind: 'resolve', story: 'S-0001' },
				confirm: 'Sure?'
			}
		]);
		expect(actionsOf(undefined)).toEqual([]);
		expect(actionsOf({ method: 'a.b' })).toEqual([]);
	});
});

describe('the page notices’ actions (ADR-0402 § 2)', () => {
	it('openNarrative is stream.open on the story, as Go’s actions.OpenNarrative writes it', () => {
		const a = openNarrative('S-0042');
		expect(a).toEqual({
			method: 'stream.open',
			params: { id: 'S-0042' },
			label: 'Open the narrative',
			follow: { kind: 'answer' }
		});
		// it reads back as itself, as the host API would serve it
		expect(actionsOf([a])).toEqual([a]);
	});

	it('openNarrative posts stream.open with no host action, and its answer ends it passed', async () => {
		writes({ stream: 'S-0042' });
		const r = start(openNarrative('S-0042'));
		await settle();
		expect(posted).toEqual([
			{
				method: 'stream.open',
				params: { id: 'S-0042' },
				request_id: expect.stringMatching(/^[0-9a-f-]{36}$/)
			}
		]);
		expect(r.last()).toEqual({ state: 'passed' });
		expect(asked).toEqual(['POST /api/actions']);
	});
});

describe('requestID', () => {
	const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;

	it('is a version 4 UUID, made from random bytes where the browser offers no randomUUID', () => {
		expect(requestID()).toMatch(UUID);
		const real = globalThis.crypto;
		vi.stubGlobal('crypto', {
			getRandomValues: (b: Uint8Array<ArrayBuffer>) => real.getRandomValues(b)
		});
		const a = requestID();
		expect(a).toMatch(UUID);
		expect(requestID()).not.toBe(a);
	});
});

describe('run: the write (ADR-0402 § 5)', () => {
	it('posts the method, params, host action, and a request ID, and an answer ends it passed', async () => {
		writes({ moved: true });
		const r = start(action('item.move', 'answer', undefined, { id: 'S-0001', to: 'ready' }));
		expect(r.states).toEqual([{ state: 'running' }]);
		await settle();
		expect(posted).toEqual([
			{
				method: 'item.move',
				params: { id: 'S-0001', to: 'ready' },
				host_action: 'x',
				request_id: expect.stringMatching(/^[0-9a-f-]{36}$/)
			}
		]);
		expect(r.states).toEqual([{ state: 'running' }, { state: 'passed' }]);
		expect(asked).toEqual(['POST /api/actions']);
	});

	it("ends failed with the refusal's message and its own actions, and stops following", async () => {
		const turnOn = {
			method: 'settings.action',
			params: { action: 'kluster' },
			label: 'Turn on kluster',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled: true
		};
		on(
			'POST /api/actions',
			answer({ error: 'the kluster host action is off', action: 'kluster', actions: [turnOn] }, 403)
		);
		const r = start(action('kluster.deploy', 'kluster', 'S-0001'));
		await settle();
		expect(r.last()).toEqual({
			state: 'failed',
			reason: 'the kluster host action is off',
			actions: [turnOn],
			link: '/ops/deployments'
		});
		expect(listeners.size).toBe(0);
		await vi.advanceTimersByTimeAsync(FALLBACK_MS * 2);
		expect(reads('GET /api/kluster/deployments')).toBe(1); // the first read alone
	});

	it('keeps the step a refusal names as kept to a shell, its reason ending in its full stop (I-0562)', async () => {
		const step = {
			reason: 'flai keeps the name of the variable and never the key',
			guide: 'docs/operators/index.md#what-you-still-do-in-a-shell'
		};
		on('POST /api/actions', answer({ error: 'ROUTER_KEY is unset', ...step }, 500));
		const r = start(action('agent.restart', 'answer'));
		await settle();
		expect(r.last()).toEqual({
			state: 'failed',
			reason: 'ROUTER_KEY is unset',
			actions: [],
			shell: { ...step, reason: `${step.reason}.` }
		});

		// a reason with no guide is flai's own words, not the guide's
		on('POST /api/actions', answer({ error: 'no', reason: 'busy' }, 409));
		const s = start(action('agent.restart', 'answer'));
		await settle();
		expect(s.last()).toEqual({ state: 'failed', reason: 'no', actions: [] });
	});

	it('says a refusal with no words by its status, and a request that could not be made', async () => {
		on('POST /api/actions', answer({}, 500));
		const r = start(action('item.move', 'answer'));
		await settle();
		expect(r.last()).toEqual({ state: 'failed', reason: 'Do it was refused (500)', actions: [] });

		on('POST /api/actions', () => new Error('network down'));
		const s = start(action('item.move', 'answer'));
		await settle();
		expect(s.last()).toEqual({
			state: 'failed',
			reason: 'Do it could not be asked for: network down'
		});
	});

	it('posts after BASELINE_WAIT_MS when its first read does not answer', async () => {
		on('GET /api/items/S-0001/checks', hang);
		writes();
		start(action('checks.run', 'checks', 'S-0001'));
		await vi.advanceTimersByTimeAsync(BASELINE_WAIT_MS - 1);
		expect(posted).toHaveLength(0);
		await vi.advanceTimersByTimeAsync(1);
		expect(posted).toHaveLength(1);
	});

	it('stops following once stopped: no read and no state after', async () => {
		writes();
		const r = start(action('test.run', 'run'));
		await settle();
		r.stop();
		const n = asked.length;
		await vi.advanceTimersByTimeAsync(POLL_MS * 3);
		expect(asked).toHaveLength(n);
		expect(r.states).toEqual([{ state: 'running' }]);
		expect(listeners.size).toBe(0);
	});
});

describe('run: follow kinds (ADR-0402 § 5)', () => {
	it('run: reads run.status on its run event, polls without one, and ends with its outcome', async () => {
		writes();
		const r = start(action('publish.run', 'run'));
		await settle();
		// the record is not there yet, then runs with a link, then ended
		let turn = 0;
		on(
			runPath(),
			() =>
				[
					{ status: 404, body: { error: 'no run' } },
					{
						body: {
							request_id: 'r',
							method: 'publish.run',
							state: 'running',
							started: 't',
							link: '/activity'
						}
					},
					{
						body: {
							request_id: 'r',
							method: 'publish.run',
							state: 'ended',
							started: 't',
							outcome: 'done',
							detail: 'published 1.2.0',
							link: '/activity'
						}
					}
				][Math.min(turn++, 2)]
		);
		// the first read went before the route was set: answered 404, as a missing record is
		expect(r.states).toEqual([{ state: 'running' }]);
		await vi.advanceTimersByTimeAsync(POLL_MS);
		expect(r.last()).toEqual({ state: 'running' });
		// another request's event asks nothing; its own asks at once
		emit((l) => l.run?.('another', 'ended'));
		await settle();
		expect(turn).toBe(1);
		emit((l) => l.run?.(String(posted[0].request_id), 'running'));
		await settle();
		expect(r.last()).toEqual({ state: 'running', link: '/activity' });
		await vi.advanceTimersByTimeAsync(POLL_MS);
		expect(r.last()).toEqual({ state: 'passed', link: '/activity', detail: 'published 1.2.0' });
		expect(listeners.size).toBe(0);
	});

	it("run: a record that ended other than done fails with flai's detail", async () => {
		writes();
		on('POST /api/actions', (b) => {
			on(
				`GET /api/actions?request_id=${b?.request_id}`,
				answer({ state: 'ended', started: 't', outcome: 'refused', detail: 'nothing to publish' })
			);
			return { body: { request_id: b?.request_id, data: {} } };
		});
		const r = start(action('publish.run', 'run'));
		await settle();
		expect(r.last()).toEqual({ state: 'failed', reason: 'nothing to publish' });
	});

	it('close-out and template-upgrade follow the run record, linking their pages', async () => {
		on('POST /api/actions', (b) => {
			on(
				`GET /api/actions?request_id=${b?.request_id}`,
				inTurn(
					{ state: 'running', started: 't' },
					{ state: 'ended', started: 't', outcome: 'failed' }
				)
			);
			return { body: { data: {} } };
		});
		const c = start(action('verify.run', 'close-out', 'S-0001'));
		expect(c.states).toEqual([{ state: 'running', link: '/review/S-0001' }]);
		await settle();
		await vi.advanceTimersByTimeAsync(POLL_MS);
		expect(c.last()).toEqual({ state: 'failed', link: '/review/S-0001', reason: 'Do it failed' });

		posted.length = 0;
		const t = start(action('upgrade.start', 'template-upgrade'));
		await settle();
		expect(t.last()).toEqual({ state: 'running', link: '/template-upgrade' });
		// the session's upgrade message asks at once
		emit((l) => l.upgrade?.({ step: 'started', to: '1.2.0' }));
		await settle();
		expect(t.last()).toEqual({
			state: 'failed',
			link: '/template-upgrade',
			reason: 'Do it failed'
		});
	});

	it("agent: once the start's record is done, the story's agent as the dots read it", async () => {
		const ended = { state: 'ended', started: '2026-12-23T10:00:00Z', outcome: 'done' };
		on('POST /api/actions', (b) => {
			on(`GET /api/actions?request_id=${b?.request_id}`, answer(ended));
			return { body: { data: {} } };
		});
		const working = { state: 'working', run: { started: '2026-12-23T10:00:01Z' } };
		on(
			'GET /api/host-agent',
			answer({ enabled: true, state: { command: 'x', stories: { 'S-0001': working } } })
		);
		const r = start(action('agent.start', 'agent', 'S-0001'));
		expect(r.states).toEqual([{ state: 'running', link: '/items/S-0001' }]);
		await settle();
		expect(r.last()).toEqual({
			state: 'passed',
			link: '/items/S-0001',
			detail: "S-0001's agent is working"
		});

		// one this start began that failed fails the run with flai's why; an older failure does not
		const failed = (started: string) => ({ state: 'failed', why: 'no login', run: { started } });
		on(
			'GET /api/host-agent',
			answer({ state: { stories: { 'S-0001': failed('2026-12-23T10:00:02Z') } } })
		);
		const f = start(action('agent.restart', 'agent', 'S-0001'));
		await settle();
		expect(f.last()).toEqual({ state: 'failed', link: '/items/S-0001', reason: 'no login' });
		on(
			'GET /api/host-agent',
			answer({ state: { stories: { 'S-0001': failed('2026-12-23T09:00:00Z') } } })
		);
		const o = start(action('agent.restart', 'agent', 'S-0001'));
		await settle();
		expect(o.last()).toEqual({
			state: 'passed',
			link: '/items/S-0001',
			detail: "S-0001's agent is failed"
		});
	});

	it("agent: links the role's page, and its agent message asks for the record at once", async () => {
		on('POST /api/actions', () => ({ body: { data: {} } }));
		const links = [
			action('orchestrate.start', 'agent'),
			action('analyze.run', 'agent'),
			action('curate.run', 'agent'),
			action('role.run', 'agent', undefined, { role: 'reviewer' }),
			action('plan.run', 'agent', undefined, { id: 'E-0043' })
		].map((a) => start(a).states[0]);
		expect(links).toEqual(
			[
				'/workflow/orchestrator',
				'/workflow/analyzer',
				'/workflow/curator',
				'/workflow/reviewer',
				'/items/E-0043'
			].map((link) => ({ state: 'running', link }))
		);
		listeners.clear();
		posted.length = 0;
		const r = start(action('agent.stop', 'agent', 'S-0001'));
		await settle();
		on(runPath(), answer({ state: 'ended', started: 't', outcome: 'done' }));
		emit((l) => l.agent?.('S-0002'));
		await settle();
		expect(r.last()).toEqual({ state: 'running', link: '/items/S-0001' });
		emit((l) => l.agent?.('S-0001'));
		await settle();
		expect(r.last()).toEqual({ state: 'passed', link: '/items/S-0001' });
		expect(reads('GET /api/host-agent')).toBe(0); // a stop is done once its record is
	});

	it('resolve: the job accept.resolve answers, every RESOLVE_EVERY and on its resolve message', async () => {
		const job = (id: string, running: boolean, more = {}) => ({
			id,
			story: 'S-0001',
			kind: 'resolve',
			by: 'operator',
			started: 't',
			log: 'l',
			running,
			...more
		});
		const status = inTurn(
			{ id: 'S-0001', job: job('old', false) },
			{ id: 'S-0001', job: job('old', false) },
			{ id: 'S-0001', job: job('j2', true, { step: 'rebase' }) },
			{ id: 'S-0001', job: job('j2', false, { outcome: 'stayed in review', verdict: 'passed' }) }
		);
		on('GET /api/items/S-0001/resolve', status);
		writes({ id: 'S-0001', job: 'j2', started: true, running: true, log: 'l', reason: 'r' });
		const r = start(action('accept.resolve', 'resolve', 'S-0001', { id: 'S-0001' }));
		await settle();
		// the first read before the post, then the old job read after it is passed over
		expect(r.last()).toEqual({ state: 'running', link: '/review/S-0001' });
		emit((l) => l.resolve?.('S-0001', 'rebase'));
		await settle();
		expect(r.last()).toEqual({ state: 'running', link: '/review/S-0001', detail: 'rebase' });
		await vi.advanceTimersByTimeAsync(RESOLVE_EVERY);
		expect(r.last()).toEqual({
			state: 'passed',
			link: '/review/S-0001',
			detail: 'Stayed in review: S-0001 is ready to accept'
		});

		on(
			'GET /api/items/S-0002/resolve',
			answer({
				id: 'S-0002',
				job: {
					...job('j3', false),
					story: 'S-0002',
					outcome: 'sent back',
					stopped_at: 'flai verify',
					reason: 'a test failed'
				}
			})
		);
		writes({ job: 'j3' });
		const s = start(action('accept.resolve', 'resolve', 'S-0002'));
		await settle();
		expect(s.last()).toEqual({
			state: 'failed',
			link: '/review/S-0002',
			reason: 'Sent back to in-progress: the close-out stopped at flai verify: a test failed'
		});
	});

	it("kluster: a deploy ends with its namespace's record newer than the one before the click", async () => {
		const dep = (started_at: string, outcome: string, more = {}) => ({
			story: 'S-0001',
			namespace: 'ns',
			default: false,
			commit: '0123456789abcdef',
			started_at,
			outcome,
			steps: [],
			...more
		});
		const job = { action: 'deploy', cluster: 'c', story: 'S-0001', started_at: 't1', log: 'l' };
		on(
			'GET /api/kluster/deployments',
			inTurn(
				{ deployments: [dep('t0', 'passed')] },
				{ deployments: [dep('t0', 'passed')], running: job },
				{ deployments: [dep('t1', 'passed')], last: { ...job, ended_at: 't2', outcome: 'done' } }
			)
		);
		writes(job);
		const r = start(action('kluster.deploy', 'kluster', 'S-0001', { story: 'S-0001' }));
		await settle();
		expect(r.last()).toEqual({
			state: 'running',
			link: '/ops/deployments',
			detail: 'kluster deploy running'
		});
		// another story's message, or another kind, asks nothing
		emit((l) => l.kluster?.('S-0002', 'deploy', 'ended'));
		emit((l) => l.kluster?.('S-0001', 'teardown', 'ended'));
		await settle();
		expect(reads('GET /api/kluster/deployments')).toBe(2);
		emit((l) => l.kluster?.('S-0001', 'deploy', 'ended'));
		await settle();
		expect(r.last()).toEqual({
			state: 'passed',
			link: '/ops/deployments',
			detail: 'Deployed 0123456789ab'
		});

		on(
			'GET /api/kluster/deployments',
			inTurn(
				{ deployments: [] },
				{ deployments: [] },
				{ deployments: [dep('t3', 'failed', { failed_step: 'build' })] }
			)
		);
		const f = start(action('kluster.deploy', 'kluster', 'S-0001'));
		await settle();
		expect(f.last()).toEqual({ state: 'running', link: '/ops/deployments' });
		await vi.advanceTimersByTimeAsync(FALLBACK_MS);
		expect(f.last()).toEqual({
			state: 'failed',
			link: '/ops/deployments',
			reason: 'The deploy failed at build'
		});
	});

	it('kluster: an up, polled, and a teardown end with the last job of their kind', async () => {
		const up = {
			action: 'up',
			cluster: 'c',
			started_at: 't0',
			ended_at: 't0e',
			outcome: 'done',
			log: 'l'
		};
		on(
			'GET /api/kluster',
			inTurn({ last: up }, { last: up }, { last: { ...up, started_at: 't1' } })
		);
		writes();
		const r = start(action('kluster.up', 'kluster'));
		await settle();
		expect(r.last()).toEqual({ state: 'running', link: '/ops/klusters' });
		await vi.advanceTimersByTimeAsync(POLL_MS);
		expect(r.last()).toEqual({ state: 'passed', link: '/ops/klusters' });

		const down = { action: 'teardown', cluster: 'c', story: 'S-0001', started_at: 't5', log: 'l' };
		on(
			'GET /api/kluster/deployments',
			inTurn(
				{ deployments: [] },
				{
					deployments: [],
					last: { ...down, ended_at: 't6', outcome: 'failed', error: 'kubectl failed' }
				}
			)
		);
		const t = start(action('kluster.teardown', 'kluster', 'S-0001'));
		await settle();
		expect(t.last()).toEqual({
			state: 'failed',
			link: '/ops/deployments',
			reason: 'kubectl failed'
		});
	});

	it('checks: a run newer than the one before the click, on its checks message', async () => {
		on(
			'GET /api/items/S-0001/checks',
			inTurn(
				{ running: false, started: 'a', outcome: 'passed' },
				{ running: true, started: 'b', current: 'lint' },
				{ running: false, started: 'b', outcome: 'timed-out' }
			)
		);
		writes();
		const r = start(action('checks.run', 'checks', 'S-0001', { id: 'S-0001' }));
		await settle();
		expect(r.last()).toEqual({ state: 'running', link: '/review/S-0001', detail: 'At lint' });
		emit((l) => l.checks?.('S-0002', 'ended'));
		await settle();
		expect(reads('GET /api/items/S-0001/checks')).toBe(2);
		emit((l) => l.checks?.('S-0001', 'ended'));
		await settle();
		expect(r.last()).toEqual({
			state: 'failed',
			link: '/review/S-0001',
			reason: 'The checks timed-out'
		});

		on(
			'GET /api/items/S-0001/checks',
			inTurn({ running: false }, { running: false, started: 'c', outcome: 'passed' })
		);
		const p = start(action('checks.run', 'checks', 'S-0001'));
		await settle();
		expect(p.last()).toEqual({
			state: 'passed',
			link: '/review/S-0001',
			detail: 'The checks passed'
		});
	});

	it("image: the job images.ensure answers, polled on the Images page's read, linking its card", async () => {
		const job = (state: string, more = {}) => ({
			id: 'J1',
			images: [],
			state,
			ways: [],
			requested: 't',
			log_size: 0,
			...more
		});
		on(
			'GET /api/images',
			inTurn(
				{ running: null, queued: [job('queued')], ended: [] },
				{ running: job('running', { step: 'pull' }), queued: [], ended: [] },
				{
					running: null,
					queued: [],
					ended: [job('ended', { outcome: 'failed', cause: 'docker build failed' })]
				}
			)
		);
		writes({ ...job('queued'), ahead: 1 });
		const r = start(action('images.ensure', 'image'));
		expect(r.states).toEqual([{ state: 'running', link: '/ops/images' }]);
		await settle();
		const link = '/ops/images#image-job-J1';
		expect(r.last()).toEqual({ state: 'running', link, detail: 'Waiting its turn' });
		await vi.advanceTimersByTimeAsync(POLL_MS);
		expect(r.last()).toEqual({ state: 'running', link, detail: 'pull' });
		await vi.advanceTimersByTimeAsync(POLL_MS);
		expect(r.last()).toEqual({ state: 'failed', link, reason: 'docker build failed' });
		expect(listeners.size).toBe(0); // no event follows an image job
	});

	it('upgrade: the host restarting is not a failure; it passes once it answers on another flai', async () => {
		on(
			'GET /api/host',
			inTurn(
				{ running: true, version: '1.0.0' },
				{ running: true, version: '1.0.0' },
				{ running: true, version: '1.1.0' }
			)
		);
		on('POST /api/actions', hang);
		const r = start(action('host.upgrade', 'upgrade'));
		await settle();
		expect(r.states).toEqual([{ state: 'running', link: '/host' }]);
		await vi.advanceTimersByTimeAsync(DISCONNECT_MS);
		expect(r.last()).toEqual({
			state: 'running',
			link: '/host',
			detail: 'Waiting for the host to come back'
		});
		// the socket's ready after the drop asks at once
		[...reconnects].forEach((f) => f());
		await settle();
		expect(r.last()).toEqual({
			state: 'passed',
			link: '/host',
			detail: 'flai 1.1.0 runs on the host'
		});
		expect(reconnects.size).toBe(0);
	});

	it('upgrade: waits for the version asked for, and says when the host did not come back in time', async () => {
		on('GET /api/host', answer({ running: true, version: '1.1.0' }));
		on('POST /api/actions', answer({ error: 'serve went away' }, 502));
		const r = start(action('host.upgrade', 'upgrade', undefined, { version: '1.2.0' }));
		await settle();
		expect(r.last()).toEqual({
			state: 'running',
			link: '/host',
			detail: 'Waiting for the host to come back'
		});
		await vi.advanceTimersByTimeAsync(HOST_BACK_MS);
		expect(r.last()).toEqual({
			state: 'failed',
			link: '/host',
			reason: 'The host did not come back on flai 1.2.0 in time'
		});
	});

	it('upgrade: nothing to install passes at once, and a refusal before the restart fails', async () => {
		on('GET /api/host', answer({ running: true, version: '1.1.0' }));
		writes({ upgrade: { current: '1.1.0' }, restarting: false });
		const r = start(action('host.upgrade', 'upgrade'));
		await settle();
		expect(r.last()).toEqual({
			state: 'passed',
			link: '/host',
			detail: 'flai 1.1.0 is already the latest'
		});

		on('POST /api/actions', answer({ error: 'the host action is off' }, 403));
		const f = start(action('host.upgrade', 'upgrade'));
		await settle();
		expect(f.last()).toEqual({
			state: 'failed',
			link: '/host',
			reason: 'the host action is off',
			actions: []
		});
	});

	it('upgrade: the dashboard passes once it answers on another image, or at once when up to date', async () => {
		on(
			'GET /api/dashboard',
			inTurn({ image: 'flaiover:1' }, { image: 'flaiover:1' }, { image: 'flaiover:2' })
		);
		writes({ outcome: 'upgraded' });
		const r = start(action('dashboard.upgrade', 'upgrade'));
		await settle();
		expect(r.last()).toEqual({
			state: 'running',
			link: '/host',
			detail: 'Waiting for the host to come back'
		});
		await vi.advanceTimersByTimeAsync(1500);
		expect(r.last()).toEqual({
			state: 'passed',
			link: '/host',
			detail: 'The dashboard runs flaiover:2'
		});

		writes({ outcome: 'up-to-date' });
		const u = start(action('dashboard.upgrade', 'upgrade'));
		await settle();
		expect(u.last()).toEqual({
			state: 'passed',
			link: '/host',
			detail: 'Already running the latest'
		});
	});

	it("queue: the story's turn through board.get, read on change, to its outcome", async () => {
		const q = (more = {}) => ({ mode: 'batch', eligible: [], ineligible: [], ...more });
		const before = { story: 'S-0001', outcome: 'failing', at: 't0' };
		on(
			'GET /api/board',
			inTurn(
				{ queue: q({ outcomes: [before] }) },
				{
					queue: q({
						outcomes: [before],
						enqueued: [{ story: 'S-0001', by: 'operator', at: 't1' }]
					})
				},
				{ queue: q({ outcomes: [before], batch: { stories: ['S-0001'], step: 'verify' } }) },
				{ queue: q({ outcomes: [{ story: 'S-0001', outcome: 'landed', at: 't2' }] }) }
			)
		);
		writes();
		const r = start(action('queue.add', 'queue', 'S-0001', { id: 'S-0001' }));
		await settle();
		expect(r.last()).toEqual({ state: 'running', link: '/board', detail: 'Queued' });
		// a burst of changes asks once, once it settles
		emit((l) => l.change?.('wip/kanban/board.md', 'item'));
		emit((l) => l.change?.('wip/kanban/stories/S-0001.md', 'item'));
		await vi.advanceTimersByTimeAsync(500);
		expect(r.last()).toEqual({
			state: 'running',
			link: '/board',
			detail: 'In the batch, at verify'
		});
		await vi.advanceTimersByTimeAsync(FALLBACK_MS);
		expect(r.last()).toEqual({ state: 'passed', link: '/board', detail: 'S-0001 landed' });

		on(
			'GET /api/board',
			inTurn(
				{ queue: q() },
				{
					queue: q({
						outcomes: [{ story: 'S-0001', outcome: 'left_out', at: 't3', detail: 'main moved' }]
					})
				}
			)
		);
		const f = start(action('queue.add', 'queue', 'S-0001'));
		await settle();
		expect(f.last()).toEqual({ state: 'failed', link: '/board', reason: 'main moved' });

		const h = start(action('queue.hold', 'queue'));
		await settle();
		expect(h.last()).toEqual({ state: 'passed', link: '/board' });
	});

	it('lane: a story in the validating lane, passed once it went on, failed when sent back', async () => {
		const lane = (sent_back: unknown[] = []) => ({
			state: 'validating',
			approve: 'approved',
			limit: 1,
			stories: [],
			held: false,
			holds: [],
			line: [],
			sent_back
		});
		const board = (status: string, sent_back: unknown[] = []) => ({
			columns: { [status]: [{ id: 'S-0001', status }] },
			lane: lane(sent_back)
		});
		on(
			'GET /api/board',
			inTurn(board('review'), board('review'), board('validating'), board('done'))
		);
		writes();
		const r = start(action('item.move', 'lane', 'S-0001', { id: 'S-0001', to: 'validating' }));
		await settle();
		// still in review as read: not yet taken as gone on
		expect(r.last()).toEqual({ state: 'running', link: '/board' });
		await vi.advanceTimersByTimeAsync(FALLBACK_MS);
		expect(r.last()).toEqual({ state: 'running', link: '/board', detail: 'In validating' });
		emit((l) => l.change?.('wip/kanban/board.md', 'item'));
		await vi.advanceTimersByTimeAsync(500);
		expect(r.last()).toEqual({ state: 'passed', link: '/board', detail: 'S-0001 is in done' });

		const exit = {
			story: 'S-0001',
			kind: 'sent_back',
			job: 'j',
			cause: 'suite',
			step: 'suite:go',
			from: 'validating',
			to: 'in-progress',
			at: '2026-12-23T10:00:00Z',
			detail: 'd'
		};
		on('GET /api/board', inTurn(board('review'), board('in-progress', [exit])));
		const f = start(action('item.move', 'lane', 'S-0001'));
		await settle();
		expect(f.last()).toMatchObject({ state: 'failed', link: '/board' });
		expect((f.last() as { reason: string }).reason).toMatch(
			/^Sent back from validating to in-progress at .*: a suite failed, at the step suite:go$/
		);
	});
});
