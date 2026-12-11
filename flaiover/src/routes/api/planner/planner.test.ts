// The planner page's read over the channel (S-0259), scripted as the plan route's test is: what
// flai answers is flai's, tested there; here it is what the route asks for and how it answers.

import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import { AgentError } from '$lib/server/agent';

type Handler = (event: never) => Promise<Response>;

let asked: { method: string; params: Record<string, unknown> }[] = [];
let script: Record<string, { answer?: unknown; error?: AgentError }> = {};
const channel = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	const s = script[method] ?? {};
	if (s.error) throw s.error;
	return s.answer;
}) as Ask;

const planRun = (item: string, started: string) => ({
	item,
	agent: 'planner',
	harness: 'claude-code',
	command: 'claude',
	pid: 42,
	log: `/home/op/.flai/serve/plan-${item}.log`,
	started
});

const document = {
	kind: 'planner',
	accrued_cost: 3.1,
	accrued_seconds: 2400,
	tasks_completed: 3,
	last_run: '2026-10-03T10:33:19Z',
	path: 'wip/agents/planner.md',
	entries: [
		{
			at: '2026-10-01T09:00:00Z',
			summary: 'planned E-0016',
			items: null,
			seconds: 300,
			cost: 0.4,
			estimated: false
		},
		{
			at: '2026-10-03T10:33:19Z',
			summary: 'planned S-0252',
			trigger: 'asked',
			items: ['S-0252', 'T-0831'],
			seconds: 1999,
			cost: 2.436,
			estimated: true
		}
	]
};

/** n (up to 60) entries a minute apart from 10:00 on 2026-10-03, oldest first, each 1 USD. */
const logOf = (n: number) =>
	Array.from({ length: n }, (_, i) => ({
		at: `2026-10-03T10:${String(i).padStart(2, '0')}:00Z`,
		summary: `entry ${i + 1}`,
		items: ['S-0252'],
		seconds: 60,
		cost: 1,
		estimated: false
	}));
const summaries = (body: { activity: { entries: { summary: string }[] } }) =>
	body.activity.entries.map((e) => e.summary);
const entriesNumbered = (from: number, to: number) =>
	Array.from({ length: from - to + 1 }, (_, i) => `entry ${from - i}`);

describe('/api/planner', () => {
	let get: Handler;
	const doGet = (query = '') => get({ url: new URL(`http://x/api/planner${query}`) } as never);

	beforeAll(async () => {
		useRepo(new Repo('/nowhere', channel));
		get = (await import('./+server')).GET as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
		script = {
			'project.info': { answer: { host_actions: { plan: true } } },
			'activity.document': { answer: document },
			'agent.status': {
				answer: {
					enabled: false,
					state: {
						command: '',
						plans: {
							'E-0016': planRun('E-0016', '2026-10-01T08:55:00Z'),
							'S-0252': planRun('S-0252', '2026-10-03T10:00:00Z')
						}
					}
				}
			}
		};
	});
	afterAll(() => useRepo(null));

	it("answers whether the plan action is on, the planner's activity, and its runs newest first", async () => {
		const r = await doGet();
		expect(r.status).toBe(200);
		const body = await r.json();
		expect(body.plan_enabled).toBe(true);
		expect(body.activity).toMatchObject({
			kind: 'planner',
			accrued_cost: 3.1,
			path: document.path
		});
		// newest first (S-0947)
		expect(body.activity.entries.map((e: { items: string[] }) => e.items)).toEqual([
			['S-0252', 'T-0831'],
			[]
		]);
		expect(body.activity_page).toEqual({ page: 1, size: 20, total: 2 });
		expect(body.runs.map((x: { item: string }) => x.item)).toEqual(['S-0252', 'E-0016']);
		expect(asked.find((a) => a.method === 'activity.document')?.params).toEqual({
			kind: 'planner'
		});
		// it lists ended runs, so it asks for them (S-0611)
		expect(asked.find((a) => a.method === 'agent.status')?.params).toEqual({ finished: true });
	});

	it('reads as the action off with no runs when flai cannot say, or has no state', async () => {
		script['project.info'] = { answer: { host_actions: { agent: true } } };
		script['agent.status'] = { answer: { enabled: false } };
		let body = await (await doGet()).json();
		expect(body).toMatchObject({ plan_enabled: false, runs: [] });

		script['project.info'] = { error: new AgentError(503, 'no flai connected') };
		script['agent.status'] = { error: new AgentError(503, 'no flai connected') };
		script['activity.document'] = { answer: { ...document, entries: null } };
		const r = await doGet();
		expect(r.status).toBe(200);
		body = await r.json();
		expect(body).toMatchObject({ plan_enabled: false, runs: [] });
		expect(body.activity.entries).toEqual([]);
		expect(body.activity_page).toEqual({ page: 1, size: 20, total: 0 });
	});

	describe('paging its log (S-0947)', () => {
		beforeEach(() => {
			script['activity.document'] = { answer: { ...document, entries: logOf(45) } };
		});

		it('answers twenty entries by default, newest first, with the total and the totals', async () => {
			const body = await (await doGet()).json();
			expect(summaries(body)).toEqual(entriesNumbered(45, 26));
			expect(body.activity_page).toEqual({ page: 1, size: 20, total: 45 });
			expect(body.activity).toMatchObject({ accrued_cost: 3.1, path: document.path });
		});

		it('answers the page and size asked for', async () => {
			const body = await (await doGet('?page=2&size=10')).json();
			expect(summaries(body)).toEqual(entriesNumbered(35, 26));
			expect(body.activity_page).toEqual({ page: 2, size: 10, total: 45 });
		});

		it('holds a size above 100 to 100, and a page past the end to the last', async () => {
			let body = await (await doGet('?size=101')).json();
			expect(body.activity.entries).toHaveLength(45);
			expect(body.activity_page).toEqual({ page: 1, size: 100, total: 45 });
			body = await (await doGet('?page=4')).json();
			expect(summaries(body)).toEqual(entriesNumbered(5, 1));
			expect(body.activity_page).toEqual({ page: 3, size: 20, total: 45 });
		});

		it('costs every run from the whole log, not the page', async () => {
			const early = {
				...planRun('S-0252', '2026-10-03T10:00:00Z'),
				ended: '2026-10-03T10:09:30Z',
				outcome: 'worked'
			};
			script['agent.status'] = {
				answer: { enabled: false, state: { command: '', plans: { 'S-0252': early } } }
			};
			const body = await (await doGet()).json();
			expect(body.runs).toEqual([
				{ ...early, cost: { cost: 10, seconds: 600, estimated: false, count: 10 } }
			]);
		});
	});

	it("is flai's error when the activity document cannot be read", async () => {
		script['activity.document'] = { error: new AgentError(503, 'no flai connected') };
		const r = await doGet();
		expect(r.status).toBe(503);
		expect((await r.json()).error).toContain('no flai connected');
	});
});
