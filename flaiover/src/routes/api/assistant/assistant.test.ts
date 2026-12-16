import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import { AgentError } from '$lib/server/agent';

// /api/assistant and /api/assistant/[id] (S-0955): the operator's conversations with the project's
// assistant through flai's five assistant methods (ADR-0374), over a scripted host channel.

type Handler = (event: never) => Promise<Response>;

const ID = 'c-20261212T090000Z-abc123';
const READS = new Set(['assistant.list', 'assistant.get', 'project.info']);
const ENABLE = 'flai serve enable assistant';
const OFF = `the host action "assistant" is not enabled for this project. On the host, in the project, run: ${ENABLE}`;
const RUNS = `a turn runs in conversation ${ID}: wait for its reply`;

let asked: { method: string; params: Record<string, unknown> }[] = [];
let script: Record<string, { data?: unknown; error?: unknown }> = {};
const channel = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	const s = script[method];
	if (!s) throw new Error(`unscripted method ${method}`);
	if (s.error) throw s.error;
	return READS.has(method) ? s.data : { data: s.data, warnings: [] };
}) as Ask;

const sent = (method: string) => {
	const a = asked.find((x) => x.method === method);
	if (!a) return undefined;
	const rest = { ...a.params };
	delete rest.request_id;
	return rest;
};

const offAction = () => new AgentError(500, OFF, -32012, { action: 'assistant', enable: ENABLE });

describe('/api/assistant and /api/assistant/[id] (S-0955)', () => {
	let list: Handler;
	let create: Handler;
	let get: Handler;
	let send: Handler;
	let read: Handler;
	let remove: Handler;
	const body = (method: string, b: unknown) =>
		new Request('http://x/api/assistant', { method, body: JSON.stringify(b) });

	beforeAll(async () => {
		useRepo(new Repo('/nowhere', channel));
		const root = await import('./+server');
		const one = await import('./[id]/+server');
		list = root.GET as unknown as Handler;
		create = root.POST as unknown as Handler;
		get = one.GET as unknown as Handler;
		send = one.POST as unknown as Handler;
		read = one.PUT as unknown as Handler;
		remove = one.DELETE as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
		script = {
			'project.info': { data: { name: 'Flow', key: 'flow' } },
			'assistant.list': {
				data: {
					on: true,
					why: '',
					conversations: [
						{
							id: ID,
							title: 'What is ready?',
							updated: '2026-12-12T09:01:00Z',
							last_at: '2026-12-12T09:01:00Z',
							last_author: 'assistant',
							unread: true,
							running: false
						}
					]
				}
			},
			'assistant.get': {
				data: {
					id: ID,
					title: 'What is ready?',
					updated: '2026-12-12T09:01:00Z',
					unread: true,
					running: false,
					offset: 0,
					total: 1,
					messages: [{ author: 'operator', text: 'What is ready?', at: '2026-12-12T09:00:00Z' }]
				}
			},
			'assistant.send': { data: { id: ID } },
			'assistant.read': { data: { id: ID, read_at: '2026-12-12T09:01:00Z', unread: false } },
			'assistant.delete': { data: { id: ID } }
		};
	});
	afterAll(() => useRepo(null));

	it("lists the conversations as flai answers them, and says why while it's off", async () => {
		const r = await list({} as never);
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({
			on: true,
			conversations: [{ id: ID, last_author: 'assistant', unread: true }]
		});
		const off = { on: false, why: OFF, conversations: [] };
		script['assistant.list'] = { data: off };
		expect(await (await list({} as never)).json()).toMatchObject(off);
	});

	it('starts a new conversation with no id, and answers its id', async () => {
		const r = await create({ request: body('POST', { text: 'What is ready?' }) } as never);
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ id: ID });
		expect(sent('assistant.send')).toEqual({ text: 'What is ready?' });
	});

	it('refuses a text with no words, 400, sending nothing', async () => {
		for (const b of [{ text: '  ' }, { text: 7 }, {}]) {
			const r = await create({ request: body('POST', b) } as never);
			expect(r.status).toBe(400);
			const s = await send({ params: { id: ID }, request: body('POST', b) } as never);
			expect(s.status).toBe(400);
		}
		const garbled = await create({
			request: new Request('http://x', { method: 'POST', body: 'not json' })
		} as never);
		expect(garbled.status).toBe(400);
		expect(sent('assistant.send')).toBeUndefined();
	});

	it('passes on 403 with the command while the assistant host action is off', async () => {
		script['assistant.send'] = { error: offAction() };
		const r = await create({ request: body('POST', { text: 'Hi' }) } as never);
		expect(r.status).toBe(403);
		const b = await r.json();
		expect(b.enable).toBe(ENABLE);
		expect(b.error).toContain(ENABLE);
	});

	it('reads from an offset, 0 when none, and refuses one that is not a number', async () => {
		const at = (q: string) =>
			get({ params: { id: ID }, url: new URL(`http://x/api/assistant/${ID}${q}`) } as never);
		const r = await at('');
		expect(r.status).toBe(200);
		const answer = { id: ID, total: 1, messages: [{ author: 'operator' }] };
		expect(await r.json()).toMatchObject(answer);
		expect(sent('assistant.get')).toEqual({ id: ID, offset: 0 });
		asked = [];
		await at('?offset=3');
		expect(sent('assistant.get')).toEqual({ id: ID, offset: 3 });
		asked = [];
		expect((await at('?offset=-1')).status).toBe(400);
		expect(sent('assistant.get')).toBeUndefined();
	});

	it('answers 404 for a conversation flai has not got, with its message', async () => {
		const missing = `the project has no conversation ${ID} with its assistant`;
		script['assistant.get'] = { error: new AgentError(500, missing, -32004) };
		const r = await get({ params: { id: ID }, url: new URL('http://x') } as never);
		expect(r.status).toBe(404);
		expect((await r.json()).error).toBe(missing);
	});

	it('sends in a conversation, and passes on the refusal while its turn runs', async () => {
		const request = () => body('POST', { text: 'And?' });
		const ask = () => send({ params: { id: ID }, request: request() } as never);
		expect(await (await ask()).json()).toMatchObject({ id: ID });
		expect(sent('assistant.send')).toEqual({ id: ID, text: 'And?' });
		script['assistant.send'] = { error: new AgentError(500, RUNS, -32011) };
		const refused = await ask();
		expect(refused.status).toBe(400);
		expect((await refused.json()).error).toBe(RUNS);
	});

	it('marks read at the time given, or now for none, and refuses an at not a string', async () => {
		const at = '2026-12-12T09:01:00Z';
		const r = await read({ params: { id: ID }, request: body('PUT', { at }) } as never);
		expect(await r.json()).toMatchObject({ id: ID, read_at: at, unread: false });
		expect(sent('assistant.read')).toEqual({ id: ID, at });
		asked = [];
		const empty = new Request('http://x', { method: 'PUT' });
		await read({ params: { id: ID }, request: empty } as never);
		expect(sent('assistant.read')).toEqual({ id: ID, at: '' });
		asked = [];
		const bad = await read({ params: { id: ID }, request: body('PUT', { at: 12 }) } as never);
		expect(bad.status).toBe(400);
		expect(sent('assistant.read')).toBeUndefined();
	});

	it('deletes a conversation, and passes on the refusal while its turn runs', async () => {
		const r = await remove({ params: { id: ID } } as never);
		expect(await r.json()).toMatchObject({ id: ID });
		expect(sent('assistant.delete')).toEqual({ id: ID });
		script['assistant.delete'] = { error: new AgentError(500, RUNS, -32011) };
		const refused = await remove({ params: { id: ID } } as never);
		expect(refused.status).toBe(400);
		expect((await refused.json()).error).toBe(RUNS);
	});

	it('passes on what a message allows for its turn, and refuses an allow not a list (S-0970)', async () => {
		const b = { text: 'Deploy it', allow: ['manage_deployments'] };
		await create({ request: body('POST', b) } as never);
		expect(sent('assistant.send')).toEqual(b);
		asked = [];
		await send({ params: { id: ID }, request: body('POST', b) } as never);
		expect(sent('assistant.send')).toEqual({ id: ID, ...b });
		asked = [];
		for (const allow of ['manage_deployments', [7]]) {
			const bad = body('POST', { text: 'Hi', allow });
			expect((await create({ request: bad } as never)).status).toBe(400);
			const again = body('POST', { text: 'Hi', allow });
			expect((await send({ params: { id: ID }, request: again } as never)).status).toBe(400);
		}
		expect(sent('assistant.send')).toBeUndefined();
	});
});
