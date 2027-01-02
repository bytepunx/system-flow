import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { AgentError, withProject } from '$lib/server/agent';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import { GET } from './+server';
import { POST as overrule } from '../threads/[id]/overrule/+server';
import { POST as strike } from '../preferences/[id]/strike/+server';

// S-1141: the decision ledger and its two writes, each a method of flai's on the host (S-1140).
const at = '2027-01-02T09:30:00Z';
const line = (thread: string, rest: object = {}) => ({
	kind: 'thread',
	thread,
	title: 'Which berth',
	about: 'Which berth',
	when: at,
	anchor: { path: 'design/system/overview.md' },
	item: null,
	card: { question: { at, author: 'agent-S-0001', text: 'Which berth?' } },
	...rest
});
const ledger = (lists: object = {}) => ({
	at,
	delegate: 'on',
	needs_you_count: 0,
	to_take: 3,
	needs_you: [],
	decided: [],
	done: [],
	problems: [],
	...lists
});

let asked: { method: string; params: Record<string, unknown> }[] = [];
let answers: Record<string, unknown> = {};
const channel = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	if (method === 'project.info')
		return { name: 'Harbour', layout: { design: 'design', docs: 'docs', wip: 'wip' } };
	const got = answers[method];
	if (got instanceof Error) throw got;
	return got;
}) as Ask;

beforeEach(() => {
	asked = [];
	answers = {};
	useRepo(new Repo('/nowhere', channel));
});
afterEach(() => useRepo(null));

const calls = (method: string) => asked.filter((a) => a.method === method);
const read = async (query = '') => {
	const r = await GET({ url: new URL(`http://x/api/ledger${query}`) } as never);
	return { status: r.status, body: await r.json() };
};
const post = async (route: typeof overrule | typeof strike, id: string, body?: string) => {
	const r = await route({
		params: { id },
		request: new Request('http://x', { method: 'POST', body })
	} as never);
	return { status: r.status, body: await r.json() };
};

describe('GET /api/ledger', () => {
	it("answers flai's three lists with their cards, from a read that takes nothing", async () => {
		answers['ledger.get'] = ledger({
			needs_you: [line('TH-0001')],
			decided: [line('TH-0002', { kind: 'decision', decision: at })],
			done: [line('TH-0003', { kind: 'decision', decision: at })]
		});
		const { status, body } = await read();
		expect(status).toBe(200);
		expect(calls('ledger.get')).toEqual([{ method: 'ledger.get', params: {} }]);
		expect(body).toMatchObject({ at, delegate: 'on', to_take: 3, needs_you_count: 1 });
		expect([body.needs_you, body.decided, body.done].map((l) => l[0].thread)).toEqual([
			'TH-0001',
			'TH-0002',
			'TH-0003'
		]);
		expect(body.needs_you[0].card.question.text).toBe('Which berth?');
	});

	it('links a thread to its item, archived or not, by a narrative too, else to the threads page', async () => {
		const item = (id: string) => ({ id, type: 'story', title: 'x', standing: 'done' });
		answers['ledger.get'] = ledger({
			needs_you: [
				line('TH-0001', {
					item: item('S-0001'),
					anchor: { path: 'wip/kanban/stories/S-0001-a.md', item: 'S-0001' }
				}),
				line('TH-0002', { anchor: { path: 'wip/agents/S-0002.md' } }),
				line('TH-0003')
			],
			decided: [line('')],
			done: [
				line('TH-0004', { anchor: { path: 'wip/archive/kanban/stories/S-0004-d.md' } }),
				// an item that is no longer there has no page to open the thread on
				line('TH-0005', {
					item: { id: 'S-0005', standing: 'none', gone: true },
					anchor: { path: 'wip/kanban/stories/S-0005-e.md', item: 'S-0005' }
				})
			]
		});
		const { body } = await read();
		const hrefs = (l: { href: string | null }[]) => l.map((x) => x.href);
		expect(hrefs(body.needs_you)).toEqual([
			'/items/S-0001?thread=TH-0001',
			'/items/S-0002?thread=TH-0002',
			'/threads?thread=TH-0003'
		]);
		expect(hrefs(body.decided)).toEqual([null]);
		expect(hrefs(body.done)).toEqual(['/items/S-0004?thread=TH-0004', '/threads?thread=TH-0005']);
	});

	it("names the request's project in the links", async () => {
		answers['ledger.get'] = ledger({ needs_you: [line('TH-0001')] });
		useRepo(new Repo('/nowhere', channel), 'harbour');
		try {
			const { body } = await withProject('harbour', () => read());
			expect(body.needs_you[0].href).toBe('/threads?thread=TH-0001&project=harbour');
		} finally {
			useRepo(null, 'harbour');
		}
	});

	it('answers the count as the lines under Needs you, with no line, from the same kept answer', async () => {
		answers['ledger.get'] = ledger({
			needs_you: [line('TH-0001'), line('TH-0002')],
			needs_you_count: 2,
			decided: [line('TH-0003')]
		});
		const whole = (await read()).body;
		const { project, ...count } = (await read('?count=1')).body;
		expect(project.name).toBe('Harbour');
		expect(count).toEqual({ delegate: 'on', needs_you_count: 2, to_take: 3 });
		expect(count.needs_you_count).toBe(whole.needs_you.length);
		expect(calls('ledger.get')).toHaveLength(1);
	});

	it('answers null lists and a line with its fields missing', async () => {
		answers['ledger.get'] = { needs_you: [{}, line('TH-0001')], decided: null };
		const { status, body } = await read();
		expect(status).toBe(200);
		expect(body.needs_you.map((l: { thread: string }) => l.thread)).toEqual(['', 'TH-0001']);
		expect([body.decided, body.done, body.delegate]).toEqual([[], [], 'unknown']);
	});

	it('says why there is no ledger: no flai connected, or one too old to have it', async () => {
		answers['ledger.get'] = new AgentError(503, 'no host flai is connected');
		for (const query of ['', '?count=1']) {
			const { status, body } = await read(query);
			expect([status, body.error]).toEqual([503, 'no host flai is connected']);
		}
		answers['ledger.get'] = new AgentError(502, 'method not found: ledger.get', -32601);
		expect((await read()).status).toBe(501);
	});
});

describe('POST /api/threads/:id/overrule', () => {
	const did = { thread: 'TH-0012', did: { does: ['x'] }, draft: { id: 'S-0009' }, next: [] };
	const full = {
		answer: 'Use the standard library.',
		decision: at,
		preference: 'Add no dependency for one function.',
		applies: 'An option would add a dependency.'
	};
	const send = (body: unknown) => post(overrule, 'TH-0012', JSON.stringify(body));

	it('asks flai with the answer, the decision, and the preference, and answers what it did', async () => {
		answers['thread.overrule'] = { data: did, warnings: ['not committed'] };
		const { status, body } = await send(full);
		expect(status).toBe(200);
		expect(body).toMatchObject({ ...did, warnings: ['not committed'] });
		expect(calls('thread.overrule')[0].params).toEqual({
			id: 'TH-0012',
			...full,
			request_id: expect.any(String)
		});
	});

	it('sends no preference when none was given, and the ledger is asked for again afterwards', async () => {
		answers['ledger.get'] = ledger();
		answers['thread.overrule'] = { data: did, warnings: [] };
		await read('?count=1');
		await send({ answer: 'No.', decision: at });
		expect(calls('thread.overrule')[0].params).toEqual({
			id: 'TH-0012',
			answer: 'No.',
			decision: at,
			request_id: expect.any(String)
		});
		await read('?count=1');
		expect(calls('ledger.get')).toHaveLength(2);
	});

	it('refuses a missing answer or time before flai is asked', async () => {
		for (const [body, missing] of [
			[{ decision: at }, 'answer'],
			[{ answer: '  ', decision: at }, 'answer'],
			[{ answer: 7, decision: at }, 'answer'],
			[null, 'answer'],
			[{ answer: 'No.' }, 'decision'],
			[{ answer: 'No.', decision: ' ' }, 'decision']
		] as const) {
			const got = await send(body);
			expect(got.status).toBe(400);
			expect(got.body.error).toMatch(new RegExp(`^${missing} is required`));
		}
		expect((await post(overrule, 'TH-0012', 'not JSON')).status).toBe(400);
		expect(calls('thread.overrule')).toEqual([]);
	});

	it("keeps flai's words and status: a newer decision stands, no such thread, a refused draft", async () => {
		const newer = 'the newest decision on TH-0012 is of 2027-01-02T11:00:00Z';
		answers['thread.overrule'] = new AgentError(502, newer, -32011);
		expect(await send(full)).toMatchObject({ status: 400, body: { error: newer } });

		answers['thread.overrule'] = new AgentError(502, 'TH-0012 not found', -32004);
		expect(await send(full)).toMatchObject({ status: 404, body: { error: 'TH-0012 not found' } });

		const findings = [{ path: 'x.md', line: 3, rule: 'md', message: 'bad' }];
		answers['thread.overrule'] = new AgentError(502, 'the draft is refused', -32010, { findings });
		expect(await send(full)).toMatchObject({
			status: 422,
			body: { error: 'the draft is refused', findings }
		});
	});

	it('says that no flai is connected, or that it went away before it answered', async () => {
		answers['thread.overrule'] = new AgentError(503, 'no host flai is connected');
		expect((await send(full)).status).toBe(503);
		const lost = 'the host flai went away before it answered';
		answers['thread.overrule'] = new AgentError(502, lost);
		expect(await send(full)).toMatchObject({ status: 502, body: { error: lost } });
	});
});

describe('POST /api/preferences/:id/strike', () => {
	it('strikes with a reason, and with none', async () => {
		answers['preference.strike'] = { data: { id: 'P-03', struck: true }, warnings: [] };
		const got = await post(strike, 'P-03', JSON.stringify({ reason: 'No longer so.' }));
		expect(got).toMatchObject({ status: 200, body: { id: 'P-03', struck: true, warnings: [] } });
		expect((await post(strike, 'P-03')).status).toBe(200);
		expect(calls('preference.strike').map((c) => c.params)).toEqual([
			{ id: 'P-03', reason: 'No longer so.', request_id: expect.any(String) },
			{ id: 'P-03', request_id: expect.any(String) }
		]);
	});

	it("keeps flai's words for one that is struck already", async () => {
		const words = 'P-03 was struck already, on 2027-01-02 by dana';
		answers['preference.strike'] = new AgentError(502, words, -32011);
		expect(await post(strike, 'P-03', '{}')).toMatchObject({ status: 400, body: { error: words } });
	});

	it('says that no flai is connected', async () => {
		answers['preference.strike'] = new AgentError(503, 'no host flai is connected');
		expect((await post(strike, 'P-03', '{}')).status).toBe(503);
	});
});
