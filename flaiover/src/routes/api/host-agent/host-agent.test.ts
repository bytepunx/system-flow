import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import { AgentError } from '$lib/server/agent';

type Handler = (event: never) => Promise<Response>;

// The channel, scripted as plan.test.ts does: the route passes agent.status on and says, from
// project.info, whether the plan host action is on, for the board's card menu (S-0263).
let script: Record<string, { answer?: unknown; error?: AgentError }> = {};
let asked: { method: string; params: Record<string, unknown> }[] = [];
const channel = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	const s = script[method] ?? {};
	if (s.error) throw s.error;
	return s.answer;
}) as Ask;

describe('host-agent route over the channel (S-0263)', () => {
	let get: (query?: string) => Promise<Response>;
	const status = { enabled: true, state: { command: 'claude', stories: {} } };

	beforeAll(async () => {
		useRepo(new Repo('/nowhere', channel));
		const mod = await import('./+server');
		get = (query = '') =>
			(mod.GET as unknown as Handler)({
				url: new URL(`http://dashboard/api/host-agent${query}`)
			} as never);
	});
	beforeEach(() => {
		script = {};
		asked = [];
	});
	afterAll(() => useRepo(null));

	it('passes agent.status on with whether the plan host action is on', async () => {
		script = {
			'agent.status': { answer: status },
			'project.info': { answer: { host_actions: { plan: true } } }
		};
		expect(await (await get()).json()).toMatchObject({ ...status, plan_enabled: true });

		script['project.info'] = { answer: { host_actions: { agent: true } } };
		expect((await (await get()).json()).plan_enabled).toBe(false);
	});

	// S-0875: the board draws a role's dot from its indicator and its running runs, so the route
	// passes both on as flai gave them
	it("passes a role's indicator and its runs under way on unchanged (S-0875)", async () => {
		const planRun = (item: string, started: string) => ({
			item,
			command: 'claude',
			agent: `planner-${item}`,
			started
		});
		const planner = {
			name: 'planner',
			role: 'plan',
			path: 'design/workflows/roles/planner.md',
			action: { name: 'plan', enabled: true },
			held: false,
			indicator: { hue: 'blue', icon: 'brain', label: 'planning' },
			running: [
				planRun('S-0001', '2026-12-06T07:00:00Z'),
				planRun('E-0001', '2026-12-06T07:01:00Z')
			]
		};
		script = {
			'agent.status': { answer: { ...status, state: { ...status.state, roles: { planner } } } },
			'project.info': { answer: {} }
		};
		expect((await (await get()).json()).state.roles.planner).toEqual(planner);
	});

	it('asks agent.status for the open and live runs alone, with no finished (S-0611)', async () => {
		// the board and the activity page ask every 15 s and show the open stories' runs alone, so
		// the route leaves finished out
		script = { 'agent.status': { answer: status }, 'project.info': { answer: {} } };
		await get();
		expect(asked.filter((a) => a.method === 'agent.status').map((a) => a.params)).toEqual([{}]);
	});

	it('asks agent.status for the runs of finished work too with finished=1 (S-0611)', async () => {
		// a done or cancelled story's agent panel shows its last run, which the default leaves out
		script = { 'agent.status': { answer: status }, 'project.info': { answer: {} } };
		await get('?finished=1');
		expect(asked.filter((a) => a.method === 'agent.status').map((a) => a.params)).toEqual([
			{ finished: true }
		]);
	});

	it('reads the plan host action as off when project.info cannot be asked', async () => {
		script = {
			'agent.status': { answer: status },
			'project.info': { error: new AgentError(500, 'project.info failed') }
		};
		const r = await get();
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ ...status, plan_enabled: false });
	});

	it('knows nothing rather than fail with no flai connected', async () => {
		script = {
			'agent.status': { error: new AgentError(503, 'no flai connected') },
			'project.info': { error: new AgentError(503, 'no flai connected') }
		};
		const r = await get();
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ enabled: false });
	});
});
