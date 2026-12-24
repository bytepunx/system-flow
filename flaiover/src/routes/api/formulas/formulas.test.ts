// The Formulas page's read and its Run over the channel (S-0984, I-0494), scripted as the analyzer
// route's test is: what flai answers is flai's, tested there; here it is what the route asks for
// and how it answers.

import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import { AgentError } from '$lib/server/agent';

type Handler = (event: never) => Promise<Response>;

let asked: { method: string; params: Record<string, unknown> }[] = [];
let script: Record<string, { answer?: unknown; error?: AgentError }> = {};
const channel = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	const s = script[method];
	if (!s) throw new AgentError(502, `flai offers no method ${method}`, -32601);
	if (s.error) throw s.error;
	return s.answer;
}) as Ask;

const listing = {
	formulas: [
		{
			name: 'release-check',
			title: 'Release check',
			description: 'Check a release before it is published.',
			nature: 'improvement',
			path: 'design/workflows/formulas/release-check.md',
			inputs: [
				{ name: 'version', description: 'The version to check.', required: true },
				{ name: 'channel', description: 'Where it goes.', default: 'stable', required: false }
			],
			steps: [{ id: 'smoke', title: 'Run the smoke tier', kind: 'flai' }],
			findings: []
		}
	],
	unloaded: [
		{
			path: 'design/workflows/formulas/broken.md',
			line: 1,
			code: 'formula.parse',
			message: 'no front matter'
		}
	]
};

const made = {
	story: 'S-0990',
	path: 'wip/kanban/stories/S-0990-release-check-1-2-0.md',
	status: 'backlog',
	tasks: [{ id: 'T-5000', step: 'smoke' }],
	formula: 'release-check',
	inputs: { version: '1.2.0', channel: 'stable' },
	commit: 'abc1234'
};

describe('/api/formulas (S-0984)', () => {
	let GET: Handler;
	let POST: Handler;
	const get = () => GET({} as never);
	const post = (body: unknown) =>
		POST({
			request: new Request('http://x/api/formulas', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(body)
			})
		} as never);
	const runs = () => asked.filter((a) => a.method === 'formula.run');
	const withoutId = ({ request_id, ...rest }: Record<string, unknown>) => {
		expect(typeof request_id).toBe('string');
		return rest;
	};

	beforeAll(async () => {
		const route = await import('./+server');
		GET = route.GET as unknown as Handler;
		POST = route.POST as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
		// formula.list answers raw, as flai's reads do; formula.run as a command does
		script = {
			'project.info': { answer: { name: 'p', key: 'p' } },
			'formula.list': { answer: listing },
			'formula.run': { answer: { data: made, warnings: [] } }
		};
		useRepo(new Repo('/nowhere', channel));
	});
	afterAll(() => useRepo(null));

	it('answers the formulas and the files that do not load as formula.list gives them', async () => {
		const r = await get();
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject(listing);
		expect(asked.filter((a) => a.method === 'formula.list')).toEqual([
			{ method: 'formula.list', params: {} }
		]);
		expect(runs()).toEqual([]);
	});

	it('writes formula.run with the name, the inputs, the epic, and ready the form gave', async () => {
		const r = await post({
			name: 'release-check',
			inputs: [
				{ name: 'version', value: '1.2.0' },
				{ name: 'channel', value: 'beta' }
			],
			epic: ' E-0007 ',
			ready: true
		});
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject(made);
		expect(runs()).toHaveLength(1);
		expect(withoutId(runs()[0].params)).toEqual({
			name: 'release-check',
			inputs: [
				{ name: 'version', value: '1.2.0' },
				{ name: 'channel', value: 'beta' }
			],
			epic: 'E-0007',
			ready: true
		});
	});

	it('leaves the epic and ready out when the form gave none, and sends no inputs as none', async () => {
		await post({ name: 'release-check' });
		await post({ name: 'release-check', inputs: [], epic: '', ready: false });
		expect(runs().map((a) => withoutId(a.params))).toEqual([
			{ name: 'release-check', inputs: [] },
			{ name: 'release-check', inputs: [] }
		]);
	});

	it('refuses a body formula.run does not take with 400 before asking flai', async () => {
		for (const body of [
			null,
			{},
			{ name: '' },
			{ name: 7 },
			{ name: 'release-check', inputs: 'version=1' },
			{ name: 'release-check', inputs: [{ name: 'version', value: 1 }] },
			{ name: 'release-check', epic: 7 },
			{ name: 'release-check', ready: 'yes' }
		]) {
			const r = await post(body);
			expect(r.status, JSON.stringify(body)).toBe(400);
			expect((await r.json()).error).toMatch(/^(name|inputs|epic|ready) must be/);
		}
		expect(runs()).toEqual([]);
	});

	it("answers flai's refusal of a run in flai's words", async () => {
		const rule = 'release-check needs input version: give it with --input version=<value>';
		script['formula.run'] = { error: new AgentError(502, rule, -32011) };
		const r = await post({ name: 'release-check', inputs: [] });
		expect(r.status).toBe(400);
		expect((await r.json()).error).toBe(rule);

		const findings = [
			{ path: 'wip/kanban/stories/S-0990.md', line: 3, level: 'error', rule: 'r', message: 'm' }
		];
		script['formula.run'] = {
			error: new AgentError(502, 'the story is refused by flai check', -32010, { findings })
		};
		const refused = await post({
			name: 'release-check',
			inputs: [{ name: 'version', value: '1' }]
		});
		expect(refused.status).toBe(422);
		expect(await refused.json()).toMatchObject({
			error: 'the story is refused by flai check',
			findings
		});
	});

	it('answers 501 when the host flai is older than formula.list and formula.run', async () => {
		script = { 'project.info': { answer: { name: 'p', key: 'p' } } };
		const answers = [
			[await get(), 'list the formulas', 'formula.list'],
			[await post({ name: 'release-check' }), 'run a formula', 'formula.run']
		] as const;
		for (const [r, what, method] of answers) {
			expect(r.status).toBe(501);
			const body = await r.json();
			expect(body.error).toContain('flai offers no method formula.');
			// the need the page draws Upgrade flai from (S-1038)
			expect(body.needs_flai).toMatchObject({ what, method });
		}
	});
});
