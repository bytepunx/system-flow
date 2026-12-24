import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import type { ManualTier, ManualTiers, TierRun } from '$lib/settings';
import { AgentError } from '$lib/server/agent';
import { Repo, useRepo, type Ask } from '$lib/server/repo';

// /api/tests and /api/tests/run ask flai's tests.manual and test.run with a tier (ADR-0391 §6) of
// a stubbed host: a manual tier, such as the gateway checks, spends on a provider's key.
type Handler = (event: never) => Promise<Response>;

const ENABLE = 'flai serve enable manual-tests';

const tier = (over: Partial<ManualTier> = {}): ManualTier => ({
	name: 'gateway',
	suite: 'gateway',
	command: ['scripts/gateway-smoke.sh'],
	schedule: '0 6 * * 1',
	next: '2026-12-21T06:00:00Z',
	running: false,
	last: {
		passed: false,
		started_at: '2026-12-14T06:00:00Z',
		ended_at: '2026-12-14T06:03:00Z',
		findings: [{ name: 'TestGatewayOpenRouter', message: 'out of credit' }],
		omitted: 2,
		log: '.flai-cache/tests/gateway/last.log'
	},
	...over
});

const listing = (over: Partial<ManualTiers> = {}): ManualTiers => ({
	tiers: [
		tier(),
		{ name: 'race', suite: 'race', command: ['make', 'race'], schedule: '', running: false }
	],
	problems: [],
	...over
});

const passed: TierRun = { passed: true, tiers: [{ name: 'gateway', state: 'passed' }] };

let asked: { method: string; params: Record<string, unknown> }[] = [];
let script: Record<string, { data?: unknown; error?: unknown }> = {};
// project.info answers raw, as flai's reads do; tests.manual and test.run as commands do
const host = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	const s = script[method];
	if (!s) throw new AgentError(502, `flai offers no method ${method}`, -32601);
	if (s.error) throw s.error;
	return method === 'project.info' ? s.data : { data: s.data, warnings: [] };
}) as Ask;

const info = (on: boolean) => ({
	data: { name: 'p', key: 'p', host_actions: { checks: true, 'manual-tests': on } }
});

describe('/api/tests (S-0985)', () => {
	let GET: Handler;
	let RUN: Handler;
	const get = () => GET({ url: new URL('http://x/api/tests') } as never);
	const run = (body: unknown) =>
		RUN({
			request: new Request('http://x/api/tests/run', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(body)
			})
		} as never);
	const asks = (method: string) => asked.filter((a) => a.method === method);

	beforeAll(async () => {
		GET = (await import('./+server')).GET as unknown as Handler;
		RUN = (await import('./run/+server')).POST as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
		script = {
			'project.info': info(true),
			'tests.manual': { data: listing() },
			'test.run': { data: passed }
		};
		useRepo(new Repo('/nowhere', host));
	});
	afterAll(() => useRepo(null));

	it('answers the manual tiers as flai lists them, with whether manual-tests is on', async () => {
		const r = await get();
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ ...listing(), manual_tests_enabled: true });
		script['project.info'] = info(false);
		script['tests.manual'] = { data: listing({ problems: ['test_schedules: bad'] }) };
		const again = await (await get()).json();
		expect(again.manual_tests_enabled).toBe(false);
		expect(again.problems).toEqual(['test_schedules: bad']);
		expect(asks('tests.manual').map((a) => a.params)).toEqual([{}, {}]);
		expect(asks('test.run')).toEqual([]);
	});

	it('starts test.run with the tier, then answers the run and the tiers read again', async () => {
		script['test.run'] = {
			data: { passed: false, tiers: [{ name: 'gateway', state: 'failed' }] }
		};
		const r = await run({ tier: 'gateway' });
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({
			...listing(),
			manual_tests_enabled: true,
			ran: { passed: false, tiers: [{ name: 'gateway', state: 'failed' }] }
		});
		expect(asks('test.run')).toHaveLength(1);
		const { request_id, ...rest } = asks('test.run')[0].params;
		expect(typeof request_id).toBe('string');
		expect(rest).toEqual({ tier: 'gateway' });
		expect(asks('tests.manual')).toHaveLength(1);
	});

	it('refuses a body that names no tier with 400 before asking flai', async () => {
		for (const body of [{}, { tier: '' }, { tier: '../gateway' }, { tier: 7 }, { paths: ['a'] }]) {
			const r = await run(body);
			expect(r.status, JSON.stringify(body)).toBe(400);
			expect((await r.json()).error).toMatch(/^tier must be/);
		}
		expect(asks('test.run')).toEqual([]);
	});

	it('answers 403 with the command that enables manual-tests while it is off', async () => {
		script['test.run'] = {
			error: new AgentError(
				502,
				`the host action "manual-tests" is not enabled for this project. On the host, in the project, run: ${ENABLE}`,
				-32012,
				{ action: 'manual-tests', enable: ENABLE }
			)
		};
		const r = await run({ tier: 'gateway' });
		expect(r.status).toBe(403);
		const body = await r.json();
		expect(body).toMatchObject({ action: 'manual-tests', enable: ENABLE });
		expect(body.error).toContain(ENABLE);
		expect(asks('tests.manual')).toEqual([]);
	});

	it("answers flai's refusal of a tier it does not run by name word for word", async () => {
		const not = 'nightly is not a tier of tests: in system-flow.yaml; name one flai test lists';
		script['test.run'] = { error: new AgentError(502, not, -32602) };
		const r = await run({ tier: 'nightly' });
		expect(r.status).toBe(400);
		expect((await r.json()).error).toBe(not);
	});

	it('answers 501 telling to upgrade a host flai without tests.manual', async () => {
		script = { 'project.info': info(true) };
		const needs = [
			{ what: 'list the manual tiers', method: 'tests.manual' },
			{ what: 'run a tier by name', method: 'test.run' }
		];
		const responses = [await get(), await run({ tier: 'gateway' })];
		for (const [i, r] of responses.entries()) {
			expect(r.status).toBe(501);
			const body = await r.json();
			expect(body.needs_flai).toMatchObject(needs[i]);
			expect(body.error).not.toMatch(/self-upgrade|upgrade flai on the host/);
		}
	});
});
