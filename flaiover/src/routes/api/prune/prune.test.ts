import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { Repo, useRepo, RepoError, type Ask } from '$lib/server/repo';

type Handler = (event: never) => Promise<Response>;

let asked: { method: string; params: Record<string, unknown>; timeoutMs?: number }[] = [];
let script: Record<string, { data?: unknown; error?: unknown }> = {};
const channel = (async (
	method: string,
	params: Record<string, unknown> = {},
	opt?: { timeoutMs?: number }
) => {
	asked.push({ method, params, timeoutMs: opt?.timeoutMs });
	const s = script[method];
	if (!s) throw new Error(`unscripted method ${method}`);
	if (s.error) throw s.error;
	return method === 'project.info' ? s.data : { data: s.data, warnings: [] };
}) as Ask;

const items = [
	{
		kind: 'flaiover-image',
		id: 'sha256:0123456789abcdef0123456789abcdef',
		names: ['ghcr.io/bytepunx/flaiover:0.22.6'],
		size: 310_000_000
	},
	{ kind: 'agent-image', id: 'sha256:fedcba9876543210fedcba98', size: 1_200_000_000 },
	{
		kind: 'cache-folder',
		path: '/home/op/.flai/agents/harbour/S-0042',
		project: 'harbour',
		story: 'S-0042',
		story_status: 'done',
		size: 52_000
	}
];

const refusal =
	'the host action "host" is not enabled for harbour. On the host, in the project, run: flai serve enable host';

describe('/api/prune (ADR-0393 item 6)', () => {
	let GET: Handler;
	let POST: Handler;

	beforeAll(async () => {
		useRepo(new Repo('/nowhere', channel));
		const mod = await import('./+server');
		GET = mod.GET as unknown as Handler;
		POST = mod.POST as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
		script = {};
	});
	afterAll(() => useRepo(null));

	const post = () =>
		POST({ request: new Request('http://x/api/prune', { method: 'POST' }) } as never);

	it('passes the dry run’s list through, with whether the host action is on', async () => {
		script['host.prune_list'] = {
			data: { dry_run: true, items, size: 1_510_052_000, removed: 0, failed: 0 }
		};
		script['project.info'] = { data: { host_actions: { host: true, dashboard: false } } };
		const r = await GET({} as never);
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({
			dry_run: true,
			items,
			size: 1_510_052_000,
			host_enabled: true
		});
		expect(asked[0]).toMatchObject({ method: 'host.prune_list', params: {} });
	});

	it('reads the host action as off when project.info does not name it on', async () => {
		script['host.prune_list'] = {
			data: { dry_run: true, items: [], size: 0, removed: 0, failed: 0 }
		};
		script['project.info'] = { data: { host_actions: { dashboard: true } } };
		expect(await (await GET({} as never)).json()).toMatchObject({
			items: [],
			host_enabled: false
		});
	});

	it('treats no flai connected as an empty list with the reason, not an error', async () => {
		script['host.prune_list'] = { error: new RepoError(503, 'no host flai is connected') };
		const r = await GET({} as never);
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({
			items: [],
			host_enabled: false,
			reason: 'no host flai is connected'
		});
	});

	it('passes another failure to list on in flai’s words', async () => {
		script['host.prune_list'] = { error: new RepoError(500, 'docker: cannot connect') };
		const r = await GET({} as never);
		expect(r.status).toBe(500);
		expect((await r.json()).error).toBe('docker: cannot connect');
	});

	it('runs host.prune as a write with a request ID and the detached write’s time, and answers its report', async () => {
		const report = {
			dry_run: false,
			items: [
				{ ...items[0], removed: true },
				{ ...items[1], removed: false, error: 'image is being used by running container 4f2c' }
			],
			size: 1_510_000_000,
			removed: 1,
			failed: 1
		};
		script['host.prune'] = { data: report };
		const r = await post();
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject(report);
		expect(asked[0].method).toBe('host.prune');
		expect(Object.keys(asked[0].params)).toEqual(['request_id']);
		expect(asked[0].timeoutMs).toBeGreaterThanOrEqual(360000);
	});

	it('passes a Disabled refusal on with flai’s words', async () => {
		script['host.prune'] = { error: new RepoError(403, refusal) };
		const r = await post();
		expect(r.status).toBe(403);
		expect((await r.json()).error).toBe(refusal);
	});
});
