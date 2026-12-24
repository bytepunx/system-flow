import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { Repo, useRepo, type Ask } from '$lib/server/repo';

type Handler = (event: never) => Promise<Response>;

// The channel, scripted as finalize.test.ts does (S-1038): what a forecast changes in the story is
// flai's, tested there; here it is what the route passes to item.edit and what it refuses first.
const HASH = 'a'.repeat(64);
let asked: { method: string; params: Record<string, unknown> }[] = [];
const channel = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	if (method === 'item.edit') return { data: { id: params.id, hash: HASH }, warnings: [] };
	return undefined;
}) as Ask;

describe("the edit route passes a story's forecast to item.edit (S-1038)", () => {
	let put: Handler;
	const edit = (body: unknown) =>
		put({
			params: { id: 'S-0042' },
			request: new Request('http://x', { method: 'PUT', body: JSON.stringify(body) })
		} as never);
	const edits = () => asked.filter((a) => a.method === 'item.edit');

	beforeAll(async () => {
		useRepo(new Repo('/nowhere', channel));
		put = (await import('./+server')).PUT as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
	});
	afterAll(() => useRepo(null));

	it('passes a forecast with the keys given and nothing else', async () => {
		const forecast = { duration: '6h', delivery: '2026-10-09T17:00:00Z' };
		const r = await edit({ hash: HASH, forecast });
		expect(r.status).toBe(200);
		const [w] = edits();
		expect(w.params).toMatchObject({ id: 'S-0042', hash: HASH, forecast });
		expect(w.params).not.toHaveProperty('clear_forecast');
	});

	it('passes a duration alone, leaving the delivery to flai', async () => {
		expect((await edit({ hash: HASH, forecast: { duration: '2h' } })).status).toBe(200);
		expect(edits()[0].params.forecast).toEqual({ duration: '2h' });
	});

	it('passes clear_forecast when it is true', async () => {
		expect((await edit({ hash: HASH, clear_forecast: true })).status).toBe(200);
		expect(edits()[0].params).toMatchObject({ id: 'S-0042', clear_forecast: true });
	});

	for (const [name, body] of [
		['a forecast that is text', { forecast: '6h' }],
		['a forecast that is a list', { forecast: ['6h'] }],
		['a forecast that is null', { forecast: null }],
		['a duration that is a number', { forecast: { duration: 6 } }],
		['a delivery that is not text', { forecast: { duration: '6h', delivery: true } }],
		['a basis that is an object', { forecast: { basis: {} } }],
		['a clear_forecast that is text', { clear_forecast: 'yes' }],
		['a clear_forecast that is a number', { clear_forecast: 1 }]
	] as const) {
		it(`answers 400 for ${name} and asks flai nothing`, async () => {
			const r = await edit({ hash: HASH, ...body });
			expect(r.status).toBe(400);
			expect((await r.json()).error).toMatch(/forecast/);
			expect(edits()).toEqual([]);
		});
	}

	it('answers 400 for a clear_forecast of false and nothing else, as nothing to change', async () => {
		const r = await edit({ hash: HASH, clear_forecast: false });
		expect(r.status).toBe(400);
		expect((await r.json()).error).toBe('nothing to change');
		expect(edits()).toEqual([]);
	});
});
