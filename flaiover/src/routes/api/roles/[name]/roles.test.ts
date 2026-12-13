// A role page's read and its Run, Stop, and Start over the channel (S-0420), scripted as the
// orchestrator route's test is, from a fixture agent.status whose roles hold a defined role,
// reviewer, beside the built-in ones: what flai answers is flai's, tested there; here it is what the
// route asks for and how it answers.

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

const reviewing = {
	story: '',
	item: 'S-0001',
	role: 'review',
	role_name: 'reviewer',
	agent: 'reviewer',
	command: 'claude',
	pid: 42,
	started: '2026-10-28T10:00:00Z'
};
const reviewed = {
	...reviewing,
	item: 'S-0002',
	pid: 41,
	started: '2026-10-27T10:00:00Z',
	ended: '2026-10-27T10:20:00Z',
	outcome: 'worked'
};

const builtin = (name: string, role: string, action: string, held = false) => ({
	name,
	role,
	path: `design/workflows/roles/${name}.md`,
	item: name === 'planner' ? ['epic', 'story'] : null,
	trigger: ['asked'],
	action: { name: action, enabled: true },
	run: null,
	running: null,
	runs: null,
	held
});

/** agent.status as flai answers it since S-0420, with the reviewer reviewing S-0001. */
const status = () => ({
	enabled: true,
	state: {
		command: 'claude',
		roles: {
			planner: builtin('planner', 'plan', 'plan'),
			orchestrator: builtin('orchestrator', 'orchestrate', 'orchestrate'),
			analyzer: builtin('analyzer', 'analyze', 'analyze'),
			curator: builtin('curator', 'curate', 'curate'),
			reviewer: {
				name: 'reviewer',
				role: 'review',
				path: 'design/workflows/roles/reviewer.md',
				item: ['story'],
				trigger: ['asked', 'schedule'],
				action: { name: 'review', enabled: true },
				indicator: null,
				run: reviewing,
				running: [reviewing],
				runs: [reviewed],
				held: false
			}
		}
	}
});

const document = {
	kind: 'reviewer',
	accrued_cost: 0.9,
	accrued_seconds: 1200,
	tasks_completed: 1,
	last_run: '2026-10-27T10:20:00Z',
	path: 'wip/agents/reviewer.md',
	entries: [
		{
			at: '2026-10-27T10:20:00Z',
			summary: 'reviewed S-0002: two findings',
			items: null,
			seconds: 1200,
			cost: 0.9,
			estimated: false
		}
	]
};

const off = new AgentError(
	403,
	'the host action "review" is not enabled for this project. On the host, in the project, run: flai serve enable review',
	-32012
);

/** n (up to 60) entries a minute apart from 10:00 on 2026-10-03, oldest first, each 1 USD. */
const logOf = (n: number) =>
	Array.from({ length: n }, (_, i) => ({
		at: `2026-10-03T10:${String(i).padStart(2, '0')}:00Z`,
		summary: `entry ${i + 1}`,
		items: ['S-0002'],
		seconds: 60,
		cost: 1,
		estimated: false
	}));
const summaries = (body: { activity: { entries: { summary: string }[] } }) =>
	body.activity.entries.map((e) => e.summary);
const entriesNumbered = (from: number, to: number) =>
	Array.from({ length: from - to + 1 }, (_, i) => `entry ${from - i}`);
/** A run as flai answered it: the answer's run without the cost the route added (S-0947). */
const uncosted = (r: Record<string, unknown>) =>
	Object.fromEntries(Object.entries(r).filter(([k]) => k !== 'cost'));

describe('/api/roles/[name]', () => {
	let get: Handler;
	let post: Handler;
	const doGet = (name: string, query = '') =>
		get({ params: { name }, url: new URL(`http://x/api/roles/${name}${query}`) } as never);
	const doPost = (name: string, body: unknown) =>
		post({
			params: { name },
			request: new Request('http://x', {
				method: 'POST',
				body: typeof body === 'string' ? body : JSON.stringify(body)
			})
		} as never);
	const writes = () =>
		asked.filter((a) => a.method.endsWith('.run') || a.method.startsWith('orchestrate.'));

	beforeAll(async () => {
		useRepo(new Repo('/nowhere', channel));
		const mod = await import('./+server');
		get = mod.GET as unknown as Handler;
		post = mod.POST as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
		script = {
			'agent.status': { answer: status() },
			'activity.document': { answer: document }
		};
	});
	afterAll(() => useRepo(null));

	describe('GET', () => {
		it('answers the role agent.status reports by the name, with its activity document', async () => {
			const r = await doGet('reviewer');
			expect(r.status).toBe(200);
			const body = await r.json();
			const { run, running, runs, ...rest } = body.role;
			const { run: was, running: wereRunning, runs: past, ...want } = status().state.roles.reviewer;
			expect(rest).toEqual(want);
			expect([run, ...running, ...runs].map(uncosted)).toEqual([was, ...wereRunning, ...past]);
			expect(body.activity).toMatchObject({ kind: 'reviewer', path: 'wip/agents/reviewer.md' });
			expect(body.activity.entries[0].items).toEqual([]);
			expect(body.activity_page).toEqual({ page: 1, size: 20, total: 1 });
			expect(asked.find((a) => a.method === 'activity.document')?.params).toEqual({
				kind: 'reviewer'
			});
			// the page lists the role's ended runs, so it asks for them (S-0611)
			expect(asked.find((a) => a.method === 'agent.status')?.params).toEqual({ finished: true });
		});

		describe('paging its log (S-0947)', () => {
			beforeEach(() => {
				script['activity.document'] = { answer: { ...document, entries: logOf(45) } };
			});

			it('answers twenty entries by default, newest first, with the total and the totals', async () => {
				const body = await (await doGet('reviewer')).json();
				expect(summaries(body)).toEqual(entriesNumbered(45, 26));
				expect(body.activity_page).toEqual({ page: 1, size: 20, total: 45 });
				expect(body.activity).toMatchObject({ accrued_cost: 0.9, path: document.path });
			});

			it('answers the page and size asked for', async () => {
				const body = await (await doGet('reviewer', '?page=2&size=10')).json();
				expect(summaries(body)).toEqual(entriesNumbered(35, 26));
				expect(body.activity_page).toEqual({ page: 2, size: 10, total: 45 });
			});

			it('holds a size above 100 to 100, and a page past the end to the last', async () => {
				let body = await (await doGet('reviewer', '?size=200')).json();
				expect(body.activity.entries).toHaveLength(45);
				expect(body.activity_page).toEqual({ page: 1, size: 100, total: 45 });
				body = await (await doGet('reviewer', '?page=50')).json();
				expect(summaries(body)).toEqual(entriesNumbered(5, 1));
				expect(body.activity_page).toEqual({ page: 3, size: 20, total: 45 });
			});

			it('costs every run, those under way too, from the whole log, not the page', async () => {
				const under = { ...reviewing, started: '2026-10-03T10:00:00Z' };
				const early = {
					...reviewed,
					started: '2026-10-03T10:00:00Z',
					ended: '2026-10-03T10:09:30Z'
				};
				const answer = status();
				const reviewer = { ...answer.state.roles.reviewer, run: under, running: [under] };
				answer.state.roles.reviewer = { ...reviewer, runs: [early] };
				script['agent.status'] = { answer };
				const body = await (await doGet('reviewer')).json();
				const all = { cost: 45, seconds: 2700, estimated: false, count: 45 };
				expect(body.role.run.cost).toEqual(all);
				expect(body.role.running.map((x: { cost: unknown }) => x.cost)).toEqual([all]);
				expect(body.role.runs.map((x: { cost: unknown }) => x.cost)).toEqual([
					{ cost: 10, seconds: 600, estimated: false, count: 10 }
				]);
			});
		});

		// S-0956: flai refuses activity.document for the assistant, which keeps none (workitem.NoActivity)
		it('answers the assistant with an empty activity document, asking flai for none', async () => {
			const turn = (conversation: string, started: string, ended?: string) => ({
				story: '',
				role: 'assist',
				agent: `assistant-${conversation}`,
				command: 'claude',
				conversation,
				started,
				...(ended ? { ended, outcome: 'worked' } : {})
			});
			const answer = status();
			const roles: Record<string, unknown> = answer.state.roles;
			roles.assistant = {
				...builtin('assistant', 'assist', 'assistant'),
				running: [turn('c-2', '2026-10-03T11:00:00Z')],
				runs: [turn('c-1', '2026-10-03T10:00:00Z', '2026-10-03T10:05:00Z')]
			};
			script['agent.status'] = { answer };
			script['activity.document'] = {
				error: new AgentError(400, 'the assistant keeps no activity document')
			};
			const r = await doGet('assistant', '?page=3&size=10');
			expect(r.status).toBe(200);
			const body = await r.json();
			expect(asked.map((a) => a.method)).not.toContain('activity.document');
			expect(body.activity).toEqual({
				kind: 'assistant',
				accrued_cost: 0,
				accrued_seconds: 0,
				tasks_completed: 0,
				last_run: '',
				path: '',
				entries: []
			});
			expect(body.activity_page).toEqual({ page: 1, size: 10, total: 0 });
			expect(body.role.running.map((x: { conversation: string }) => x.conversation)).toEqual([
				'c-2'
			]);
			expect(body.role.runs).toEqual([
				{
					...turn('c-1', '2026-10-03T10:00:00Z', '2026-10-03T10:05:00Z'),
					cost: { cost: 0, seconds: 0, estimated: false, count: 0 }
				}
			]);
		});

		it("reads a role's lists flai answered null as empty", async () => {
			script['activity.document'] = { answer: { ...document, kind: 'curator' } };
			const body = await (await doGet('curator')).json();
			expect(body.role).toMatchObject({ item: [], running: [], runs: [], run: null });
		});

		it('is 404 naming the roles the project runs for a role it does not', async () => {
			const r = await doGet('auditor');
			expect(r.status).toBe(404);
			expect((await r.json()).error).toBe(
				'the project runs no role named auditor; it runs analyzer, curator, orchestrator, planner, reviewer'
			);
		});

		it('is 404 saying flai may be older when agent.status carries no roles', async () => {
			script['agent.status'] = { answer: { enabled: true, state: { command: 'claude' } } };
			const r = await doGet('reviewer');
			expect(r.status).toBe(404);
			expect((await r.json()).error).toContain('older than this dashboard');
		});

		it("is flai's error when agent.status or the activity document cannot be read", async () => {
			script['agent.status'] = { error: new AgentError(503, 'no flai connected') };
			let r = await doGet('reviewer');
			expect(r.status).toBe(503);
			script['agent.status'] = { answer: status() };
			script['activity.document'] = { error: new AgentError(503, 'no flai connected') };
			r = await doGet('reviewer');
			expect(r.status).toBe(503);
			expect((await r.json()).error).toContain('no flai connected');
		});

		it("refuses a name that is not a role's, asking flai nothing", async () => {
			for (const name of ['Reviewer', '../x', 'a b', '']) {
				const r = await doGet(name);
				expect(r.status).toBe(400);
				expect((await r.json()).error).toContain("is not a role's name");
			}
			expect(asked.filter((a) => a.method !== 'project.info')).toEqual([]);
		});
	});

	describe('POST', () => {
		it("runs the reviewer through role.run on the item given and answers flai's run", async () => {
			const started = {
				role: 'review',
				item: 'S-0003',
				agent: 'reviewer',
				command: 'claude',
				pid: 43
			};
			script['role.run'] = { answer: { data: started, warnings: [] } };
			const r = await doPost('reviewer', { action: 'run', item: ' S-0003 ' });
			expect(r.status).toBe(200);
			expect(await r.json()).toMatchObject(started);
			const [w] = writes();
			expect(w.method).toBe('role.run');
			expect(w.params).toMatchObject({ name: 'reviewer', item: 'S-0003' });
			expect(typeof w.params.request_id).toBe('string');
		});

		it('runs a built-in by its own method', async () => {
			script['plan.run'] = { answer: { data: { item: 'E-0016' }, warnings: [] } };
			script['analyze.run'] = { answer: { data: { focus: 'all' }, warnings: [] } };
			script['curate.run'] = { answer: { data: {}, warnings: [] } };
			expect((await doPost('planner', { action: 'run', item: 'E-0016' })).status).toBe(200);
			expect((await doPost('analyzer', { action: 'run' })).status).toBe(200);
			expect((await doPost('curator', { action: 'run' })).status).toBe(200);
			expect(writes().map((w) => [w.method, Object.keys(w.params).sort()])).toEqual([
				['plan.run', ['id', 'request_id']],
				['analyze.run', ['request_id']],
				['curate.run', ['request_id']]
			]);
		});

		it("stops and starts the orchestrator's hold", async () => {
			script['orchestrate.stop'] = { answer: { data: { held: true, pid: 42 }, warnings: [] } };
			script['orchestrate.start'] = { answer: { data: { held: false }, warnings: [] } };
			let r = await doPost('orchestrator', { action: 'stop' });
			expect(r.status).toBe(200);
			expect(await r.json()).toMatchObject({ held: true, pid: 42 });
			r = await doPost('orchestrator', { action: 'start' });
			expect(r.status).toBe(200);
			expect(writes().map((w) => w.method)).toEqual(['orchestrate.stop', 'orchestrate.start']);
		});

		it('is 400 for Stop or Start of a role with no hold, asking flai to write nothing', async () => {
			for (const action of ['stop', 'start']) {
				const r = await doPost('reviewer', { action });
				expect(r.status).toBe(400);
				expect((await r.json()).error).toBe(
					`only the orchestrator has a hold to ${action}; the reviewer has none`
				);
			}
			expect(writes()).toEqual([]);
		});

		it("says why when the role's host action is off", async () => {
			script['role.run'] = { error: off };
			const r = await doPost('reviewer', { action: 'run', item: 'S-0003' });
			expect(r.status).toBe(403);
			expect((await r.json()).error).toContain('flai serve enable review');
		});

		it('is 404 for a role flai does not report', async () => {
			const r = await doPost('auditor', { action: 'run' });
			expect(r.status).toBe(404);
			expect(writes()).toEqual([]);
		});

		it('refuses an action that is none of run, stop, and start, or an item that is not text', async () => {
			for (const body of [{ action: 'restart' }, {}, { action: 7 }, 'run', null, 'not json']) {
				const r = await doPost('reviewer', body);
				expect(r.status).toBe(400);
				expect((await r.json()).error).toContain('action must be one of run, stop, start');
			}
			const r = await doPost('reviewer', { action: 'run', item: 3 });
			expect(r.status).toBe(400);
			expect((await r.json()).error).toContain('item must be');
			expect(writes()).toEqual([]);
		});
	});
});
