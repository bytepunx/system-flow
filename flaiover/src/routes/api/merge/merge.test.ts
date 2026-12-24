import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { AgentError } from '$lib/server/agent';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import type { MergeDecision, MergeFile, MergeSaid, MergeStatus, MergeView } from '$lib/merge';

// /api/merge/[id], /api/merge/[id]/file, and /api/merge/[id]/block ask flai's merge.status,
// merge.file, and merge.block (S-1027, ADR-0400 §8) of a stubbed host: a real rebase merge needs a
// rebase stopped on conflicts in a story's worktree, which the flai side's tests make.
type Handler = (event: never) => Promise<Response>;

const STORY = 'S-0042';
const PATH = 'flai/cmd/root.go';
const ENABLE = 'flai serve enable rebase-merge';

const status = (over: Partial<MergeStatus> = {}): MergeStatus => ({
	story: STORY,
	merge: {
		session: null,
		rebase: {
			story: STORY,
			worktree: '.flai-cache/worktrees/S-0042',
			branch: 'story/S-0042',
			main: 'aaaaaaa',
			replayed: 'bbbbbbb',
			round: 1,
			started_by: 'alex',
			started_at: '2026-12-22T10:00:00Z',
			stopped_at: '2026-12-22T10:00:00Z',
			files: [{ path: PATH, class: 'conflict', status: 'pending', has_base: true }]
		},
		files: [
			{
				path: PATH,
				class: 'conflict',
				status: 'pending',
				counts: { template: 30, conflict: 2 },
				block_counts: { open: 1, merged: 0 }
			}
		],
		pending: 1,
		approved: 0,
		block_counts: { open: 1, merged: 0 }
	},
	...over
});

const file: MergeFile = {
	story: STORY,
	path: PATH,
	class: 'conflict',
	status: 'pending',
	counts: { template: 1, conflict: 1 },
	block_counts: { open: 1, merged: 0 },
	blocks: [
		{
			id: 1,
			kind: 'conflict',
			after: 1,
			base: ['old'],
			template: ["main's"],
			project: ["the story's"],
			hash: 'cafe',
			decision: 'open',
			note: 'both sides renamed the flag; left to the operator',
			by: 'merger',
			conversation: []
		}
	],
	stale: [],
	lines: [
		{ number: 1, text: 'package cmd', class: 'template' },
		{ number: 2, text: "main's", class: 'conflict', block: 1 }
	]
};

let asked: { method: string; params: Record<string, unknown> }[] = [];
let script: Record<string, { data?: unknown; error?: unknown }> = {};
// the reads answer raw, as flai's do; merge.block as a command does
const host = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	const s = script[method];
	if (!s) throw new AgentError(502, `flai offers no method ${method}`, -32601);
	if (s.error) throw s.error;
	return method === 'merge.block' ? { data: s.data, warnings: [] } : s.data;
}) as Ask;
const asks = (method: string) => asked.filter((a) => a.method === method);

const disabled = () =>
	new AgentError(
		502,
		`the host action "rebase-merge" is not enabled for this project. On the host, in the project, run: ${ENABLE}`,
		-32012,
		{ action: 'rebase-merge', enable: ENABLE }
	);

beforeEach(() => {
	asked = [];
	script = {
		'project.info': { data: { name: 'p', key: 'p' } },
		'merge.status': { data: status() },
		'merge.file': { data: file }
	};
	useRepo(new Repo('/nowhere', host));
});
afterAll(() => useRepo(null));

describe('/api/merge/[id] and /api/merge/[id]/file (S-1028)', () => {
	let GET: Handler;
	let FILE: Handler;
	const get = (id = STORY) =>
		GET({ params: { id }, url: new URL(`http://x/api/merge/${id}`) } as never);
	const getFile = (query: string, id = STORY) =>
		FILE({ params: { id }, url: new URL(`http://x/api/merge/${id}/file${query}`) } as never);

	beforeAll(async () => {
		GET = (await import('./[id]/+server')).GET as unknown as Handler;
		FILE = (await import('./[id]/file/+server')).GET as unknown as Handler;
	});

	it("answers the story's merge, asking flai with the story afresh each time", async () => {
		const r = await get();
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ ...status(), enabled: false });
		await get();
		expect(asks('merge.status')).toEqual([
			{ method: 'merge.status', params: { story: STORY } },
			{ method: 'merge.status', params: { story: STORY } }
		]);
	});

	it('answers merge null while no merge is open for the story', async () => {
		script['merge.status'] = { data: { story: STORY, merge: null } };
		const r = await get();
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ story: STORY, merge: null });
	});

	it('answers whether the rebase-merge host action is on, from project.info', async () => {
		const enabled = async () => ((await (await get()).json()) as MergeView).enabled;
		expect(await enabled()).toBe(false);
		script['project.info'] = {
			data: {
				name: 'p',
				key: 'p',
				host_actions: { 'rebase-merge': true, 'template-upgrade': false }
			}
		};
		expect(await enabled()).toBe(true);
		script['project.info'] = {
			data: {
				name: 'p',
				key: 'p',
				host_actions: { 'rebase-merge': false, 'template-upgrade': true }
			}
		};
		expect(await enabled()).toBe(false);
		script['project.info'] = { error: new AgentError(502, 'flai went away') };
		const r = await get();
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ ...status(), enabled: false });
	});

	it("answers a file's lines and blocks, asking flai with the story and its path", async () => {
		const r = await getFile(`?path=${PATH}`);
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject(file);
		expect(asks('merge.file')).toEqual([
			{ method: 'merge.file', params: { story: STORY, path: PATH } }
		]);
	});

	it("refuses an [id] that is no story's ID, and a file with no path, with 400 before flai is asked", async () => {
		for (const r of [
			await get('T-0042'),
			await get('S-'),
			await getFile(`?path=${PATH}`, 'nope'),
			await getFile(''),
			await getFile('?path=')
		]) {
			expect(r.status).toBe(400);
			expect(typeof (await r.json()).error).toBe('string');
		}
		expect(asks('merge.status')).toEqual([]);
		expect(asks('merge.file')).toEqual([]);
	});

	it("answers flai's refusals of a file word for word: no merge as 400, a stranger as 404", async () => {
		const none = `no rebase merge is open for the story: its rebase has not stopped on conflicts recorded for the merger, or that rebase has finished`;
		script['merge.file'] = { error: new AgentError(502, none, -32011) };
		const r = await getFile(`?path=${PATH}`);
		expect(r.status).toBe(400);
		expect((await r.json()).error).toBe(none);
		const stranger = `${STORY}'s rebase merge, round 1, holds no go.mod: its rebase's stop did not leave it unmerged; give a path merge.status lists`;
		script['merge.file'] = { error: new AgentError(502, stranger, -32004) };
		const missing = await getFile('?path=go.mod');
		expect(missing.status).toBe(404);
		expect((await missing.json()).error).toBe(stranger);
	});

	it('answers 501 telling to upgrade a host flai without the methods', async () => {
		script = { 'project.info': { data: { name: 'p', key: 'p' } } };
		const needs = [
			{ what: `show ${STORY}'s rebase merge`, method: 'merge.status' },
			{ what: `show ${PATH} of ${STORY}'s rebase merge`, method: 'merge.file' }
		];
		const responses = [await get(), await getFile(`?path=${PATH}`)];
		for (const [i, r] of responses.entries()) {
			expect(r.status).toBe(501);
			const body = await r.json();
			expect(body.needs_flai).toMatchObject(needs[i]);
			expect(body.error).not.toMatch(/self-upgrade|upgrade flai on the host/);
		}
	});
});

describe('/api/merge/[id]/block (S-1028)', () => {
	let POST: Handler;
	const post = (body: unknown, id = STORY) =>
		POST({
			params: { id },
			request: new Request(`http://x/api/merge/${id}/block`, {
				method: 'POST',
				body: JSON.stringify(body)
			})
		} as never);

	const decided = (decision: 'restored' | 'approved', staged: string[] = []): MergeDecision => ({
		story: STORY,
		staged,
		path: PATH,
		block: 1,
		kind: 'conflict',
		hash: 'cafe',
		decision,
		note: `${decision} by alex`,
		by: 'alex',
		at: '2026-12-22T11:00:00Z'
	});
	const message = { author: 'alex', at: '2026-12-22T11:00:00Z', text: 'keep both flags' };
	const said: MergeSaid = { story: STORY, path: PATH, block: 1, message, conversation: [message] };

	beforeAll(async () => {
		POST = (await import('./[id]/block/+server')).POST as unknown as Handler;
	});

	it('restores and approves a block, answering the decision, the file, and the status', async () => {
		for (const [action, decision] of [
			['restore', 'restored'],
			['approve', 'approved']
		] as const) {
			asked = [];
			script['merge.block'] = { data: decided(decision, [PATH]) };
			const r = await post({ path: PATH, block: 1, action });
			expect(r.status).toBe(200);
			expect(await r.json()).toMatchObject({
				action,
				data: decided(decision, [PATH]),
				file,
				status: status()
			});
			const [block] = asks('merge.block');
			expect(block.params).toMatchObject({ story: STORY, path: PATH, block: 1, action });
			expect(block.params).not.toHaveProperty('text');
			expect(typeof block.params.request_id).toBe('string');
			expect(asks('merge.file')).toEqual([
				{ method: 'merge.file', params: { story: STORY, path: PATH } }
			]);
			expect(asks('merge.status')).toEqual([{ method: 'merge.status', params: { story: STORY } }]);
		}
	});

	it("says on a block, answering the message and the block's conversation", async () => {
		script['merge.block'] = { data: said };
		const r = await post({ path: PATH, block: 1, action: 'say', text: message.text });
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ action: 'say', data: said, file, status: status() });
		expect(asks('merge.block')[0].params).toMatchObject({
			story: STORY,
			path: PATH,
			block: 1,
			action: 'say',
			text: message.text
		});
	});

	it("refuses an [id] that is no story's ID, or a body asking for no block action, with 400 before flai is asked", async () => {
		const bad = await post({ path: PATH, block: 1, action: 'approve' }, 'S-42x');
		expect(bad.status).toBe(400);
		for (const body of [
			null,
			{},
			{ block: 1, action: 'restore' },
			{ path: PATH, block: 0, action: 'restore' },
			{ path: PATH, block: 1, action: 'erase' },
			{ path: PATH, block: 1, action: 'approve', text: 'fine' },
			{ path: PATH, block: 1, action: 'say', text: '  ' }
		]) {
			const r = await post(body);
			expect(r.status, JSON.stringify(body)).toBe(400);
			expect(typeof (await r.json()).error).toBe('string');
		}
		expect(asks('merge.block')).toEqual([]);
	});

	it("names the story's merge and its routes in a refusal of the body", async () => {
		const r = await post({ block: 1, action: 'restore' });
		expect((await r.json()).error).toBe(
			`path must be a file of ${STORY}'s rebase merge, as GET /api/merge/${STORY} lists it`
		);
	});

	it('answers 403 with the command that enables the action while it is off', async () => {
		script['merge.block'] = { error: disabled() };
		for (const body of [
			{ path: PATH, block: 1, action: 'restore' },
			{ path: PATH, block: 1, action: 'approve' },
			{ path: PATH, block: 1, action: 'say', text: 'why?' }
		]) {
			const r = await post(body);
			expect(r.status).toBe(403);
			const got = await r.json();
			expect(got).toMatchObject({ action: 'rebase-merge', enable: ENABLE });
			expect(got.error).toContain(ENABLE);
		}
		expect(asks('merge.file')).toEqual([]);
	});

	it("answers flai's refusal word for word as 400", async () => {
		const none = `restore block 9 of ${PATH} in ${STORY}'s rebase merge: the file has blocks 1 to 1 as the rebase's stop left it; flai upgrade status --story ${STORY} ${PATH} lists them`;
		script['merge.block'] = { error: new AgentError(502, none, -32011) };
		const r = await post({ path: PATH, block: 9, action: 'restore' });
		expect(r.status).toBe(400);
		expect((await r.json()).error).toBe(none);
		expect(asks('merge.file')).toEqual([]);
		expect(asks('merge.status')).toEqual([]);
	});

	it('answers 501 telling to upgrade a host flai without merge.block', async () => {
		const r = await post({ path: PATH, block: 1, action: 'approve' });
		expect(r.status).toBe(501);
		const body = await r.json();
		expect(body.needs_flai).toMatchObject({
			what: `approve block 1 of ${PATH} in ${STORY}'s rebase merge`,
			method: 'merge.block'
		});
		expect(body.error).not.toMatch(/self-upgrade|upgrade flai on the host/);
	});
});
