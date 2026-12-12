// The pages of the agents that work stories over the channel (S-0950), scripted as the analyzer
// route's test is: what flai answers is flai's, tested there; here it is what the route asks for
// and how it answers.

import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import { AgentError } from '$lib/server/agent';

type Handler = (event: never) => Promise<Response>;

let asked: { method: string; params: Record<string, unknown> }[] = [];
/** What flai answers each method: an answer, an answer by the params asked, or an error. */
let script: Record<
	string,
	{ answer?: unknown; by?: (params: Record<string, unknown>) => unknown; error?: AgentError }
> = {};
const channel = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	const s = script[method] ?? {};
	if (s.error) throw s.error;
	return s.by ? s.by(params) : s.answer;
}) as Ask;

const worked = {
	story: 'S-0001',
	agent: 'claude-S-0001',
	harness: 'claude-code',
	model: 'opus',
	command: 'claude',
	pid: 42,
	log: '/home/op/.flai/serve/agents/S-0001.log',
	started: '2026-12-01T10:00:00Z',
	ended: '2026-12-01T10:30:00Z',
	outcome: 'worked',
	why: 'moved to review'
};
const working = {
	...worked,
	story: 'S-0002',
	agent: 'claude-S-0002',
	pid: 43,
	started: '2026-12-02T09:00:00Z',
	ended: undefined,
	outcome: undefined,
	why: undefined
};

const info = {
	host_actions: { settings: true, analyze: false },
	agent: {
		harness: 'claude-code',
		model: 'opus',
		roles: { explore: { model: 'haiku' }, verify: { harness: 'claude-code', model: 'sonnet' } }
	},
	agent_restarts: { limit: 4, source: 'project' }
};

/** n (up to 60) story runs that ended, each a minute after the last started, from 2026-12-03. */
const runsOf = (n: number) =>
	Object.fromEntries(
		Array.from({ length: n }, (_, i) => {
			const story = `S-${String(i + 1).padStart(4, '0')}`;
			const minute = String(i).padStart(2, '0');
			return [
				story,
				{
					state: 'worked',
					run: {
						...worked,
						story,
						started: `2026-12-03T10:${minute}:00Z`,
						ended: `2026-12-03T10:${minute}:30Z`,
						why: undefined
					}
				}
			];
		})
	);
const summaries = (body: { activity: { entries: { summary: string }[] } }) =>
	body.activity.entries.map((e) => e.summary);

describe('/api/agents/[agent]', () => {
	let get: Handler;
	const doGet = (agent: string, query = '') =>
		get({ params: { agent }, url: new URL(`http://x/api/agents/${agent}${query}`) } as never);

	beforeAll(async () => {
		useRepo(new Repo('/nowhere', channel));
		get = (await import('./+server')).GET as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
		script = {
			'project.info': { answer: info },
			'agent.status': {
				answer: {
					enabled: true,
					state: {
						command: 'claude',
						stories: {
							'S-0001': { state: 'worked', run: worked },
							'S-0002': { state: 'waiting', why: 'waits on TH-0001', run: working },
							'S-0003': { state: 'waiting', why: 'held', run: { story: 'S-0003', agent: '' } }
						}
					}
				}
			}
		};
	});
	afterAll(() => useRepo(null));

	describe('the story agent', () => {
		it('answers its runs newest first, its settings, the action, and its log', async () => {
			const r = await doGet('story-agent');
			expect(r.status).toBe(200);
			const body = await r.json();
			expect(body).toMatchObject({
				name: 'story-agent',
				title: 'Story agent',
				settings_action: { enabled: true, command: 'flai serve enable settings' },
				settings: {
					auto_restarts: { limit: 4, source: 'project' },
					agent: { harness: 'claude-code', model: 'opus' }
				},
				activity_page: { page: 1, size: 20, total: 3 }
			});
			expect(body.runs.map((x: { story: string; state: string }) => [x.story, x.state])).toEqual([
				['S-0002', 'waiting'],
				['S-0001', 'worked']
			]);
			expect(body.runs[1]).toMatchObject({
				story: 'S-0001',
				harness: 'claude-code',
				model: 'opus',
				started: worked.started,
				ended: worked.ended,
				outcome: 'worked',
				why: 'moved to review',
				cost: { cost: 0, seconds: 0, estimated: false, count: 0 }
			});
			expect(body.activity).toMatchObject({ kind: 'story-agent', accrued_seconds: 1800 });
			expect(summaries(body)).toEqual([
				'S-0002: started',
				'S-0001: worked — moved to review',
				'S-0001: started'
			]);
			// it lists the runs of finished stories, so it asks for them (S-0611)
			expect(asked.find((a) => a.method === 'agent.status')?.params).toEqual({ finished: true });
		});

		it('reads as off with no default agent when project.info cannot be asked', async () => {
			script['project.info'] = { error: new AgentError(503, 'no flai connected') };
			const r = await doGet('story-agent');
			expect(r.status).toBe(200);
			const body = await r.json();
			expect(body.settings_action.enabled).toBe(false);
			expect(body.settings).toEqual({ auto_restarts: null, agent: null });
			expect(body.runs).toHaveLength(2);
		});

		it('gives the host fallback as project.info says it, and null from an older flai', async () => {
			script['project.info'] = {
				answer: { ...info, agent_restarts: { limit: 2, source: 'host' } }
			};
			let body = await (await doGet('story-agent')).json();
			expect(body.settings.auto_restarts).toEqual({ limit: 2, source: 'host' });
			script['project.info'] = { answer: { ...info, agent_restarts: undefined } };
			body = await (await doGet('story-agent')).json();
			expect(body.settings.auto_restarts).toBeNull();
		});

		it("is flai's error when agent.status cannot be read", async () => {
			script['agent.status'] = { error: new AgentError(503, 'no flai connected') };
			const r = await doGet('story-agent');
			expect(r.status).toBe(503);
			expect((await r.json()).error).toContain('no flai connected');
		});

		describe('paging its log (S-0947)', () => {
			beforeEach(() => {
				script['agent.status'] = { answer: { enabled: true, state: { stories: runsOf(25) } } };
			});

			it('answers twenty entries by default, newest first, with the total', async () => {
				const body = await (await doGet('story-agent')).json();
				expect(body.activity.entries).toHaveLength(20);
				expect(summaries(body).slice(0, 3)).toEqual([
					'S-0025: worked',
					'S-0025: started',
					'S-0024: worked'
				]);
				expect(body.activity_page).toEqual({ page: 1, size: 20, total: 50 });
				expect(body.runs).toHaveLength(25);
			});

			it('answers the page and size asked for', async () => {
				const body = await (await doGet('story-agent', '?page=2&size=10')).json();
				expect(summaries(body)[0]).toBe('S-0020: worked');
				expect(body.activity.entries).toHaveLength(10);
				expect(body.activity_page).toEqual({ page: 2, size: 10, total: 50 });
			});

			it('holds a size above 100 to 100, and a page past the end to the last', async () => {
				let body = await (await doGet('story-agent', '?size=1000')).json();
				expect(body.activity.entries).toHaveLength(50);
				expect(body.activity_page).toEqual({ page: 1, size: 100, total: 50 });
				body = await (await doGet('story-agent', '?page=9&size=20')).json();
				expect(summaries(body).at(-1)).toBe('S-0001: started');
				expect(body.activity_page).toEqual({ page: 3, size: 20, total: 50 });
			});
		});
	});

	describe('the explorer and the verifier', () => {
		/** usage.subagents' answer for each type, as flai on the host gives it (ADR-0370). */
		const usage: Record<string, unknown> = {
			explorer: {
				type: 'explorer',
				stories: [
					{
						id: 'S-0950',
						title: 'Story agents pages',
						status: 'done',
						runs: 3,
						calls: 22,
						cost: 0.61,
						last: '2026-12-11T20:00:00Z'
					},
					{
						id: 'S-0958',
						title: 'Sub-agent usage',
						status: 'in-progress',
						runs: 4,
						calls: 40,
						cost: 1.2,
						last: '2026-12-12T09:00:00Z'
					}
				]
			},
			verifier: {
				type: 'verifier',
				stories: [
					{
						id: 'S-0958',
						title: 'Sub-agent usage',
						status: 'in-progress',
						runs: 1,
						calls: 12,
						cost: 0.3,
						last: '2026-12-12T10:00:00Z'
					}
				]
			}
		};

		it('list the stories whose usage names their type, newest first, as recorded', async () => {
			script['usage.subagents'] = { by: (params) => usage[String(params.type)] };
			let body = await (await doGet('explorer')).json();
			expect(body.recorded).toBe(true);
			expect(body.stories.map((s: { id: string }) => s.id)).toEqual(['S-0958', 'S-0950']);
			expect(body.stories[1]).toEqual({
				id: 'S-0950',
				title: 'Story agents pages',
				status: 'done',
				runs: 3,
				calls: 22,
				cost: 0.61,
				last: '2026-12-11T20:00:00Z'
			});
			body = await (await doGet('verifier')).json();
			expect(body.recorded).toBe(true);
			expect(body.stories).toEqual([
				{
					id: 'S-0958',
					title: 'Sub-agent usage',
					status: 'in-progress',
					runs: 1,
					calls: 12,
					cost: 0.3,
					last: '2026-12-12T10:00:00Z'
				}
			]);
			expect(asked.filter((a) => a.method === 'usage.subagents').map((a) => a.params)).toEqual([
				{ type: 'explorer' },
				{ type: 'verifier' }
			]);
		});

		it('is recorded with no stories when flai answers none', async () => {
			script['usage.subagents'] = { answer: { type: 'verifier', stories: [] } };
			const body = await (await doGet('verifier')).json();
			expect(body).toMatchObject({ recorded: true, stories: [] });
		});

		it('is not recorded, with no stories, when an older flai does not know usage.subagents', async () => {
			script['usage.subagents'] = {
				error: new AgentError(400, 'unknown method "usage.subagents"')
			};
			const r = await doGet('explorer');
			expect(r.status).toBe(200);
			const body = await r.json();
			expect(body).toMatchObject({
				recorded: false,
				stories: [],
				settings: { harness: null, model: 'haiku', page: '/settings/agents' }
			});
		});

		it("answer the role's harness and model, the settings page, and no stories", async () => {
			let body = await (await doGet('explorer')).json();
			// every answer carries its project (ADR-0024); the rest is the page's
			delete body.project;
			expect(body).toEqual({
				name: 'explorer',
				title: 'Explorer',
				role: 'explore',
				settings_action: { enabled: true, command: 'flai serve enable settings' },
				agent_action: { enabled: true, command: 'flai serve enable agent' },
				settings: { harness: null, model: 'haiku', page: '/settings/agents' },
				stories: [],
				recorded: false,
				activity: {
					kind: 'explorer',
					accrued_cost: 0,
					accrued_seconds: 0,
					tasks_completed: 0,
					last_run: '',
					path: '',
					entries: []
				},
				activity_page: { page: 1, size: 20, total: 0 }
			});
			body = await (await doGet('verifier', '?page=2&size=5')).json();
			expect(body).toMatchObject({
				name: 'verifier',
				title: 'Verifier',
				role: 'verify',
				settings: { harness: 'claude-code', model: 'sonnet', page: '/settings/agents' },
				activity_page: { page: 1, size: 5, total: 0 }
			});
			// a sub-agent's page reads no runs: agent.status only says whether the agent action is on
			const statuses = asked.filter((a) => a.method === 'agent.status');
			expect(statuses).toHaveLength(2);
			for (const a of statuses) expect(a.params?.finished).toBeUndefined();
		});

		it('reads as off and unset when project.info or agent.status cannot be asked', async () => {
			script['project.info'] = { error: new AgentError(503, 'no flai connected') };
			script['agent.status'] = { error: new AgentError(503, 'no flai connected') };
			const r = await doGet('verifier');
			expect(r.status).toBe(200);
			expect(await r.json()).toMatchObject({
				settings_action: { enabled: false },
				agent_action: { enabled: false },
				settings: { harness: null, model: null, page: '/settings/agents' }
			});
		});
	});

	it('is 404 naming the agents there are for any other name, asking flai nothing', async () => {
		for (const name of ['planner', 'explore', 'nobody']) {
			const r = await doGet(name);
			expect(r.status).toBe(404);
			expect((await r.json()).error).toContain(
				'open one of /agents/story-agent, /agents/explorer, /agents/verifier'
			);
		}
		// none but respond's own project.info, which names the project on every answer (ADR-0024)
		expect(asked.filter((a) => a.method !== 'project.info')).toEqual([]);
	});
});
