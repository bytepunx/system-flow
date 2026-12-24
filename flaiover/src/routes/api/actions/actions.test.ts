import { afterAll, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { AgentError } from '$lib/server/agent';
import { Repo, useRepo, type Ask } from '$lib/server/repo';

// /api/actions runs an action's method after checking that the connected flai offers it and that its
// host action is on, and serves the run record by the request ID the page made (ADR-0402 § 1, § 5).
// The host is stubbed: flai's own tests check what each write does and what run.status keeps.
type Handler = (event: never) => Promise<Response>;

// the methods the connected flai offered in its hello, as the project's hub keeps them; null while
// no flai is connected
const hub = vi.hoisted(() => ({ offered: null as readonly string[] | null }));
vi.mock('$lib/server/agent', async (importOriginal) => ({
	...(await importOriginal<typeof import('$lib/server/agent')>()),
	agent: () => ({ offered: () => hub.offered })
}));

const ID = '6f1d2c4b-5a69-4c1f-9a0e-0b7c4a525d7e';

let asked: { method: string; params: Record<string, unknown>; timeoutMs?: number }[] = [];
let script: Record<string, { data?: unknown; error?: unknown }> = {};
// run.status and project.info answer raw, as flai's reads do; the writes as commands do
const READS = new Set(['run.status', 'project.info']);
const host = (async (
	method: string,
	params: Record<string, unknown> = {},
	opt?: { timeoutMs?: number }
) => {
	asked.push({ method, params, timeoutMs: opt?.timeoutMs });
	const s = script[method];
	if (!s) throw new AgentError(502, `flai offers no method ${method}`, -32601);
	if (s.error) throw s.error;
	return READS.has(method) ? s.data : { data: s.data, warnings: [] };
}) as Ask;

const info = (host_actions: Record<string, boolean>) => ({
	data: { name: 'p', key: 'p', host_actions }
});

describe('/api/actions (ADR-0402)', () => {
	let GET: Handler;
	let POST: Handler;
	const post = (body: unknown) =>
		POST({
			request: new Request('http://x/api/actions', { method: 'POST', body: JSON.stringify(body) })
		} as never);
	const get = (query: string) => GET({ url: new URL(`http://x/api/actions${query}`) } as never);
	const asks = (method: string) => asked.filter((a) => a.method === method);
	const writes = () => asked.filter((a) => !READS.has(a.method));
	const move = {
		method: 'item.move',
		params: { id: 'S-0001', to: 'ready' },
		host_action: undefined
	};
	const call = (over: Record<string, unknown> = {}) => ({
		method: 'checks.run',
		params: { id: 'S-0001' },
		host_action: 'checks',
		request_id: ID,
		...over
	});

	beforeAll(async () => {
		({ GET, POST } = (await import('./+server')) as unknown as { GET: Handler; POST: Handler });
	});
	beforeEach(() => {
		asked = [];
		hub.offered = ['project.info', 'run.status', 'checks.run', 'item.move', 'host.upgrade'];
		script = {
			'project.info': info({ checks: true, settings: true }),
			'checks.run': { data: { started: true } },
			'item.move': { data: { id: 'S-0001', status: 'ready' } },
			'host.upgrade': { data: { to: '1.137.0' } }
		};
		useRepo(new Repo('/nowhere', host));
	});
	afterAll(() => useRepo(null));

	it("runs the method with its params and the page's request ID, and answers both", async () => {
		const r = await post(call());
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ request_id: ID, data: { started: true } });
		expect(asks('checks.run')).toEqual([
			{ method: 'checks.run', params: { id: 'S-0001', request_id: ID }, timeoutMs: 7200000 }
		]);
	});

	it('checks no host action when the action names none', async () => {
		script['project.info'] = info({});
		const r = await post(call(move));
		expect(r.status).toBe(200);
		expect(asks('item.move')[0].params).toEqual({ id: 'S-0001', to: 'ready', request_id: ID });
	});

	it('refuses a method the connected flai did not offer with 400, and writes nothing', async () => {
		const r = await post(call({ method: 'items.delete', host_action: undefined }));
		expect(r.status).toBe(400);
		expect((await r.json()).error).toContain('items.delete');
		expect(writes()).toEqual([]);
	});

	it('leaves a call to flai while none is connected, which answers why', async () => {
		hub.offered = null;
		script['project.info'] = {
			error: new AgentError(503, 'no host flai is connected; run flai dashboard in the project')
		};
		const r = await post(call());
		expect(r.status).toBe(503);
		expect((await r.json()).error).toContain('no host flai is connected');
		expect(writes()).toEqual([]);
	});

	it('refuses a host action that is off with 403, naming it and its Turn on action', async () => {
		script['project.info'] = info({ checks: false, settings: true });
		const r = await post(call());
		expect(r.status).toBe(403);
		const body = await r.json();
		expect(body).toMatchObject({
			action: 'checks',
			actions: [
				{
					method: 'settings.action',
					params: { action: 'checks', on: true },
					label: 'Turn on checks',
					follow: { kind: 'answer' }
				}
			]
		});
		expect(body.error).toContain('"checks" is off');
		expect(writes()).toEqual([]);
	});

	it('reads a host action project.info does not name as off', async () => {
		script['project.info'] = info({ settings: true });
		expect((await post(call())).status).toBe(403);
		expect(writes()).toEqual([]);
	});

	it('names no Turn on action for a host action turned on only in a shell (ADR-0402 § 4)', async () => {
		script['project.info'] = info({});
		for (const action of ['settings', 'auto-approve', 'auto-upgrade', 'auto-publish']) {
			const r = await post(call({ host_action: action }));
			expect(r.status, action).toBe(403);
			const body = await r.json();
			expect(body, action).toMatchObject({ action, actions: [] });
			expect(body.error, action).toContain('only in a shell on the host');
		}
		expect(writes()).toEqual([]);
	});

	it("passes flai's refusal through with its data, its own actions among them", async () => {
		const resolve = {
			method: 'accept.resolve',
			params: { id: 'S-0001' },
			label: 'Rebase and resolve',
			follow: { kind: 'resolve', story: 'S-0001' }
		};
		const refusal = 'S-0001 does not merge cleanly over main';
		script['checks.run'] = {
			error: new AgentError(502, refusal, -32010, { story: 'S-0001', actions: [resolve] })
		};
		const r = await post(call());
		expect(r.status).toBe(422);
		expect(await r.json()).toMatchObject({ error: refusal, story: 'S-0001', actions: [resolve] });
	});

	it('does not retry a write of the host on a lost connection, and retries any other once', async () => {
		const lost = () => new AgentError(502, 'the host flai went away before it answered');
		const returned = async () => true;
		useRepo(new Repo('/nowhere', host, returned));
		script['host.upgrade'] = { error: lost() };
		const upgrade = await post(
			call({ method: 'host.upgrade', params: {}, host_action: undefined })
		);
		expect(upgrade.status).toBe(502);
		expect(asks('host.upgrade')).toHaveLength(1);
		script['item.move'] = { error: lost() };
		const moved = await post(call(move));
		expect(moved.status).toBe(502);
		// the retry carries the same request ID, so flai answers it from its journal
		expect(asks('item.move').map((a) => a.params.request_id)).toEqual([ID, ID]);
	});

	it('refuses a call it cannot read with 400, and writes nothing', async () => {
		for (const body of [
			null,
			[],
			'checks.run',
			call({ request_id: undefined }),
			call({ request_id: 'not-a-uuid' }),
			call({ method: undefined }),
			call({ method: '' }),
			call({ method: 7 }),
			call({ params: undefined }),
			call({ params: ['S-0001'] }),
			call({ params: { id: 'S-0001', project: 'other' } }),
			call({ params: { id: 'S-0001', request_id: ID } }),
			call({ host_action: '' }),
			call({ host_action: true })
		]) {
			const r = await post(body);
			expect(r.status, JSON.stringify(body)).toBe(400);
			expect(typeof (await r.json()).error).toBe('string');
		}
		expect(writes()).toEqual([]);
	});

	it('answers the run record of a request ID as run.status gives it', async () => {
		const record = {
			request_id: ID,
			method: 'accept.run',
			state: 'ended',
			started: '2026-12-23T10:00:00Z',
			ended: '2026-12-23T10:02:00Z',
			outcome: 'done',
			detail: '',
			link: ''
		};
		script['run.status'] = { data: record };
		const r = await get(`?request_id=${ID}`);
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject(record);
		expect(asks('run.status')).toEqual([
			{ method: 'run.status', params: { request_id: ID }, timeoutMs: undefined }
		]);
	});

	it("answers flai's 404 for a request ID it keeps no run of, and 400 for no request ID", async () => {
		const none = `no run of request ${ID} is kept for this project`;
		script['run.status'] = { error: new AgentError(502, none, -32004) };
		const missing = await get(`?request_id=${ID}`);
		expect(missing.status).toBe(404);
		expect((await missing.json()).error).toBe(none);
		for (const q of ['', '?request_id=', '?request_id=r-1'])
			expect((await get(q)).status).toBe(400);
		expect(asks('run.status')).toHaveLength(1);
	});
});
