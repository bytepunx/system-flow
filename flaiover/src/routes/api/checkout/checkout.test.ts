// S-1096: GET /api/checkout answers flai's main.status with whether the push host action is on; a
// flai older than the method answers 501 with what it cannot do; no host connection, 503 or 502.
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { AgentError } from '$lib/server/agent';
import { NEEDS_FLAI } from '$lib/flaineed';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import { GET } from './+server';

const STATUS = { checked: 'template-upgrade', main: 'main', on_main: false, stashes: [] };

let script: Record<string, unknown> = {};
const host = (async (method: string) => {
	const s = script[method];
	if (s === undefined) throw new AgentError(502, `flai offers no method ${method}`, -32601);
	if (s instanceof Error) throw s;
	return s;
}) as Ask;
const get = () => (GET as unknown as () => Promise<Response>)();

beforeEach(() => {
	script = {
		'main.status': STATUS,
		'project.info': { name: 'Harbour', key: 'harbour', host_actions: { push: true } }
	};
	useRepo(new Repo('/nowhere', host));
});
afterEach(() => useRepo(null));

describe('GET /api/checkout', () => {
	it("answers main.status and whether push is on, off when flai can't say", async () => {
		const r = await get();
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ ...STATUS, push_enabled: true });
		script['project.info'] = { name: 'Harbour', key: 'harbour' };
		expect(await (await get()).json()).toMatchObject({ push_enabled: false });
		script['project.info'] = new AgentError(502, 'no project');
		expect(await (await get()).json()).toMatchObject({ ...STATUS, push_enabled: false });
	});

	it('answers 501 with what it cannot do for a flai without the method', async () => {
		delete script['main.status'];
		const r = await get();
		expect(r.status).toBe(501);
		expect((await r.json())[NEEDS_FLAI]).toMatchObject({
			what: 'show how git stands in the main checkout'
		});
	});

	it("passes on flai's failure, and no connection to the host", async () => {
		script['main.status'] = new AgentError(502, 'git could not read the stashes', -32603);
		expect((await get()).status).toBeGreaterThanOrEqual(400);
		script['main.status'] = new AgentError(503, 'flai serve on the host is not connected');
		const r = await get();
		expect(r.status).toBe(503);
		expect((await r.json()).error).toContain('not connected');
	});
});
