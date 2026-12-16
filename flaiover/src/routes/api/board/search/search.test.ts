import { afterEach, describe, expect, it } from 'vitest';
import { resolve } from 'node:path';
import { AgentError } from '$lib/server/agent';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import { flaiAsk, haveFlai } from '$lib/server/testing';
import { GET as handler } from './+server';

// GET /api/board/search answers flai's items.match on the host (S-0971): the IDs of the work items
// whose markdown holds every word typed, through the flai built from this tree.
const fixture = resolve('../flai/internal/metrics/testdata/good');
const GET = handler as unknown as (event: never) => Promise<Response>;

describe.skipIf(!haveFlai)('board search endpoint', () => {
	const get = (q: string) =>
		GET({ url: new URL(`http://x/api/board/search?${new URLSearchParams({ q })}`) } as never);
	afterEach(() => useRepo(null));

	it('answers the IDs of the items that match, and none for no text', async () => {
		useRepo(new Repo(fixture, flaiAsk(fixture)));
		const r = await get(' s-001 ');
		expect(r.status).toBe(200);
		const body = await r.json();
		expect(body.query).toBe('s-001');
		expect(body.ids).toContain('S-001');
		expect((await (await get('no-such-word')).json()).ids).toEqual([]);
		expect((await (await get('')).json()).ids).toEqual([]);
	});

	it('answers 400 for a text too long', async () => {
		useRepo(new Repo(fixture, flaiAsk(fixture)));
		const r = await get('a'.repeat(501));
		expect(r.status).toBe(400);
		expect((await r.json()).error).toContain('500');
	});

	it('answers 501 when the host flai is older than items.match', async () => {
		useRepo(
			new Repo(fixture, (async () => {
				throw new AgentError(502, 'flai offers no method items.match', -32601);
			}) as unknown as Ask)
		);
		const r = await get('crane');
		expect(r.status).toBe(501);
		expect((await r.json()).error).toContain('items.match');
	});
});
