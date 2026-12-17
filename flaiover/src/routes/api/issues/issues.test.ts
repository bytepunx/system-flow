import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { AgentError } from '$lib/server/agent';
import { Repo, useRepo, type Ask } from '$lib/server/repo';

type Handler = (event: never) => Promise<Response>;

// The channel, scripted (S-0198): what flai on the host would answer for issue.list, issue.story,
// and issue.new, bump, and close (S-0982), or the error it would refuse with. How the command line is built is flai's business, tested there; here it is what the
// routes ask for and what they do with the answer.
let asked: { method: string; params: Record<string, unknown> }[] = [];
let answers: Record<string, unknown> = {};
const channel = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	const answer = answers[method];
	if (answer instanceof AgentError) throw answer;
	return answer;
}) as Ask;

describe('issues routes over the channel', () => {
	let list: Handler;
	let story: Handler;
	let file: Handler;
	let bump: Handler;
	let close: Handler;

	beforeAll(async () => {
		useRepo(new Repo('/nowhere', channel));
		list = (await import('./+server')).GET as unknown as Handler;
		story = (await import('./[id]/story/+server')).POST as unknown as Handler;
		file = (await import('./+server')).POST as unknown as Handler;
		bump = (await import('./[id]/bump/+server')).POST as unknown as Handler;
		close = (await import('./[id]/close/+server')).POST as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
		answers = {};
	});
	afterAll(() => useRepo(null));

	it('lists every issue, or a story’s own with ?story', async () => {
		answers['issue.list'] = { data: [{ id: 'I-0001' }], warnings: [] };
		const all = await list({ url: new URL('http://x/api/issues') } as never);
		expect(await all.json()).toEqual([{ id: 'I-0001' }]);
		await list({ url: new URL('http://x/api/issues?story=S-0198') } as never);
		const lists = asked.filter((a) => a.method === 'issue.list').map((a) => a.params);
		expect(lists).toEqual([{}, { story: 'S-0198' }]);
	});

	it('passes open_stories on with ?open_stories=1, and answers the branch issues as flai gives them', async () => {
		const branch = { id: 'I-0449', recorded_by: { story: 'S-0900', state: 'in-progress' } };
		answers['issue.list'] = { data: [{ id: 'I-0001' }, branch], warnings: [] };
		const r = await list({ url: new URL('http://x/api/issues?open_stories=1') } as never);
		expect(await r.json()).toEqual([{ id: 'I-0001' }, branch]);
		// only 1 turns it on
		await list({ url: new URL('http://x/api/issues?open_stories=0') } as never);
		const lists = asked.filter((a) => a.method === 'issue.list').map((a) => a.params);
		expect(lists).toEqual([{ open_stories: true }, {}]);
	});

	it('refuses open_stories with story, asking flai for no list', async () => {
		const r = await list({
			url: new URL('http://x/api/issues?story=S-0198&open_stories=1')
		} as never);
		expect(r.status).toBe(400);
		expect((await r.json()).error).toContain('open_stories');
		expect(asked.filter((a) => a.method === 'issue.list')).toEqual([]);
	});

	it('makes a story from an issue, with its epic when given, and answers what flai made', async () => {
		answers['issue.story'] = {
			data: { id: 'S-0201', title: 'Fixture was ignored', issue: 'I-0012', committed: true },
			warnings: ['a warning']
		};
		const r = await story({
			params: { id: 'I-0012' },
			request: new Request('http://x', { method: 'POST', body: JSON.stringify({ epic: 'E-0002' }) })
		} as never);
		expect(await r.json()).toMatchObject({ id: 'S-0201', issue: 'I-0012', log: ['a warning'] });
		await story({
			params: { id: 'I-0013' },
			request: new Request('http://x', { method: 'POST', body: '{}' })
		} as never);
		await story({
			params: { id: 'I-0449' },
			request: new Request('http://x', {
				method: 'POST',
				body: JSON.stringify({ story: 'S-0900' })
			})
		} as never);
		const made = asked.filter((a) => a.method === 'issue.story').map((a) => a.params);
		expect(made[0]).toMatchObject({ id: 'I-0012', epic: 'E-0002' });
		expect(made[1]).toMatchObject({ id: 'I-0013' });
		expect(made[1]).not.toHaveProperty('epic');
		// I-0456: the story that recorded the issue on its branch, only when the page gives it
		expect(made[1]).not.toHaveProperty('story');
		expect(made[2]).toMatchObject({ id: 'I-0449', story: 'S-0900' });
		expect(made.every((p) => typeof p.request_id === 'string')).toBe(true);
	});

	// What flai's issue new, bump, and close --autocommit --json give, as the host passes it on.
	const written = (over: Record<string, unknown> = {}) => ({
		id: 'I-0496',
		title: 'The dashboard cannot file an issue',
		class: 'defect',
		status: 'open',
		count: 1,
		first_reported: '2026-12-17T10:00:00Z',
		last_reported: '2026-12-17T10:00:00Z',
		updated: '2026-12-17T10:00:00Z',
		path: '/repo/design/issues/I-0496-the-dashboard-cannot-file-an-issue.md',
		committed: true,
		commit: 'abc1234',
		...over
	});
	const post = (handler: Handler, body: unknown, id?: string) =>
		handler({
			...(id ? { params: { id } } : {}),
			request: new Request('http://x', { method: 'POST', body: JSON.stringify(body) })
		} as never);
	const sent = (method: string) => asked.filter((a) => a.method === method).map((a) => a.params);

	it('files an issue with issue.new, sending only the optional params given, and answers what flai wrote', async () => {
		answers['issue.new'] = { data: written(), warnings: ['a warning'] };
		const r = await post(file, {
			title: 'The dashboard cannot file an issue',
			class: 'defect',
			story: 'S-0982',
			cost: '20m',
			note: 'from the Issues page'
		});
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ ...written(), log: ['a warning'] });
		await post(file, { title: 'Another', class: 'impression', story: '', cost: '', note: '' });
		const made = sent('issue.new');
		expect(made[0]).toMatchObject({
			title: 'The dashboard cannot file an issue',
			class: 'defect',
			story: 'S-0982',
			cost: '20m',
			note: 'from the Issues page'
		});
		expect(made[1]).toMatchObject({ title: 'Another', class: 'impression' });
		for (const key of ['story', 'cost', 'note']) expect(made[1]).not.toHaveProperty(key);
		expect(made.every((p) => typeof p.request_id === 'string')).toBe(true);
	});

	it('bumps the issue the path names with issue.bump, sending only the optional params given', async () => {
		answers['issue.bump'] = {
			data: written({ count: 2, committed: false, commit: undefined, commit_error: 'dirty' }),
			warnings: []
		};
		const r = await post(bump, { story: 'S-0982', cost: '5m', note: 'again' }, 'I-0496');
		expect(await r.json()).toMatchObject({
			id: 'I-0496',
			count: 2,
			committed: false,
			commit_error: 'dirty',
			log: []
		});
		await post(bump, {}, 'I-0497');
		const bumped = sent('issue.bump');
		expect(bumped[0]).toMatchObject({ id: 'I-0496', story: 'S-0982', cost: '5m', note: 'again' });
		expect(bumped[1]).toMatchObject({ id: 'I-0497' });
		for (const key of ['story', 'cost', 'note']) expect(bumped[1]).not.toHaveProperty(key);
	});

	it('closes the issue the path names with issue.close and its reason', async () => {
		answers['issue.close'] = { data: written({ status: 'closed' }), warnings: ['w'] };
		const r = await post(close, { reason: 'fixed by S-0982' }, 'I-0496');
		expect(await r.json()).toMatchObject({ id: 'I-0496', status: 'closed', log: ['w'] });
		expect(sent('issue.close')[0]).toMatchObject({ id: 'I-0496', reason: 'fixed by S-0982' });
	});

	it('passes flai’s refusals on to the caller with its words', async () => {
		answers['issue.new'] = new AgentError(
			400,
			'class must be one of defect, blocker, efficiency, impression',
			-32602
		);
		let r = await post(file, { title: 'A problem', class: 'whim' });
		expect(r.status).toBe(400);
		expect((await r.json()).error).toBe(
			'class must be one of defect, blocker, efficiency, impression'
		);
		answers['issue.bump'] = new AgentError(404, 'issue I-0999 not found', -32004);
		r = await post(bump, {}, 'I-0999');
		expect(r.status).toBe(404);
		expect((await r.json()).error).toBe('issue I-0999 not found');
		answers['issue.close'] = new AgentError(
			400,
			'a reason is required: what closed it, a story ID, a fix, or why it no longer applies',
			-32602
		);
		r = await post(close, {}, 'I-0496');
		expect(r.status).toBe(400);
		expect((await r.json()).error).toContain('a reason is required');
		expect(sent('issue.close')[0]).toMatchObject({ id: 'I-0496', reason: '' });
	});
});
