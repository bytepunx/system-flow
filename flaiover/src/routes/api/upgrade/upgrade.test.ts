import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { AgentError } from '$lib/server/agent';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import type {
	BlockRecord,
	UpgradeFile,
	UpgradeFileStatus,
	UpgradeFinished,
	UpgradeSaid,
	UpgradeSession,
	UpgradeStatus,
	UpgradeView
} from '$lib/upgrade';

// /api/upgrade, /api/upgrade/file, and /api/upgrade/block ask flai's upgrade.status, upgrade.file,
// upgrade.start, upgrade.approve, upgrade.block, upgrade.finish, and upgrade.abandon (S-1019, S-1021,
// ADR-0398 §8) of a stubbed host: a real session renders the template and runs git, which the flai
// side's tests do.
type Handler = (event: never) => Promise<Response>;

const ENABLE = 'flai serve enable template-upgrade';

const session = (over: Partial<UpgradeSession> = {}): UpgradeSession => ({
	from: '1.1.80',
	to: '1.1.88',
	ref: 'v1.1.88',
	repo: 'https://github.com/bytepunx/system-flow-template',
	branch: 'template-upgrade/1.1.88',
	worktree: '.flai-cache/upgrade/worktree',
	start_commit: 'aaaaaaa',
	applied_commit: 'bbbbbbb',
	started_by: 'alex',
	started_at: '2026-12-19T20:00:00Z',
	base_rendered: true,
	files: [
		{ path: 'CLAUDE.md', class: 'merge', status: 'pending', has_base: true },
		{ path: 'design/conventions/git.md', class: 'conflict', status: 'pending', has_base: true }
	],
	...over
});

const fileStatus = (path: string, over: Partial<UpgradeFileStatus> = {}): UpgradeFileStatus => ({
	path,
	class: 'merge',
	status: 'pending',
	counts: { template: 40, project: 3 },
	block_counts: { open: 0, merged: 0 },
	...over
});

const status = (over: Partial<UpgradeStatus> = {}): UpgradeStatus => ({
	at: '1.1.80',
	newest: '1.1.88',
	newest_ref: 'v1.1.88',
	template: 'https://github.com/bytepunx/system-flow-template',
	session: {
		session: session(),
		files: [
			fileStatus('CLAUDE.md'),
			fileStatus('design/conventions/git.md', {
				class: 'conflict',
				counts: { template: 20, conflict: 4 },
				block_counts: { open: 1, merged: 0 }
			})
		],
		pending: 2,
		approved: 0,
		block_counts: { open: 1, merged: 0 }
	},
	...over
});

const file: UpgradeFile = {
	...fileStatus('design/conventions/git.md', {
		class: 'conflict',
		counts: { template: 1, conflict: 1 },
		block_counts: { open: 1, merged: 0 }
	}),
	blocks: [
		{
			id: 1,
			kind: 'conflict',
			after: 1,
			base: ['old'],
			template: ['new'],
			project: ['ours'],
			hash: 'cafe',
			decision: 'open',
			conversation: []
		}
	],
	stale: [],
	lines: [
		{ number: 1, text: '# Git', class: 'template' },
		{ number: 2, text: 'new', class: 'conflict', block: 1 }
	]
};

const finished: UpgradeFinished = {
	session: session(),
	commit: 'ccccccc',
	message: 'chore: upgrade the template from v1.1.80 to v1.1.88',
	record: '.flai-cache/upgrade/finished/v1.1.88.json',
	added: null,
	merged: ['CLAUDE.md'],
	replaced: null,
	removed: null,
	settled: ['design/conventions/git.md']
};

let asked: { method: string; params: Record<string, unknown> }[] = [];
let script: Record<string, { data?: unknown; error?: unknown }> = {};
// the reads answer raw, as flai's do; the writes as commands do
const WRITES = new Set([
	'upgrade.start',
	'upgrade.approve',
	'upgrade.block',
	'upgrade.finish',
	'upgrade.abandon'
]);
const host = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	const s = script[method];
	if (!s) throw new AgentError(502, `flai offers no method ${method}`, -32601);
	if (s.error) throw s.error;
	return WRITES.has(method) ? { data: s.data, warnings: [] } : s.data;
}) as Ask;

const disabled = () =>
	new AgentError(
		502,
		`the host action "template-upgrade" is not enabled for this project. On the host, in the project, run: ${ENABLE}`,
		-32012,
		{ action: 'template-upgrade', enable: ENABLE }
	);

describe('/api/upgrade and /api/upgrade/file (S-1020)', () => {
	let GET: Handler;
	let POST: Handler;
	let FILE: Handler;
	const get = () => GET({ url: new URL('http://x/api/upgrade') } as never);
	const getFile = (query: string) =>
		FILE({ url: new URL(`http://x/api/upgrade/file${query}`) } as never);
	const post = (body: unknown) =>
		POST({
			request: new Request('http://x/api/upgrade', {
				method: 'POST',
				body: JSON.stringify(body)
			})
		} as never);
	const asks = (method: string) => asked.filter((a) => a.method === method);
	const writes = () => asked.filter((a) => WRITES.has(a.method));

	beforeAll(async () => {
		GET = (await import('./+server')).GET as unknown as Handler;
		POST = (await import('./+server')).POST as unknown as Handler;
		FILE = (await import('./file/+server')).GET as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
		script = {
			'project.info': { data: { name: 'p', key: 'p' } },
			'upgrade.status': { data: status() },
			'upgrade.file': { data: file }
		};
		useRepo(new Repo('/nowhere', host));
	});
	afterAll(() => useRepo(null));

	it('answers the status, asking flai afresh each time', async () => {
		const r = await get();
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject(status());
		script['upgrade.status'] = { data: status({ session: null }) };
		expect(((await (await get()).json()) as UpgradeStatus).session).toBeNull();
		expect(asks('upgrade.status')).toHaveLength(2);
	});

	it('answers whether the template-upgrade host action is on, from project.info (S-1022)', async () => {
		const enabled = async () => ((await (await get()).json()) as UpgradeView).enabled;
		// project.info names no host actions: off
		expect(await enabled()).toBe(false);
		script['project.info'] = {
			data: { name: 'p', key: 'p', host_actions: { 'template-upgrade': true, plan: false } }
		};
		expect(await enabled()).toBe(true);
		script['project.info'] = {
			data: { name: 'p', key: 'p', host_actions: { 'template-upgrade': false, plan: true } }
		};
		// asked afresh each time, so a change of the action shows at the next read
		expect(await enabled()).toBe(false);
	});

	it('reads the host action as off when flai cannot answer project.info, and answers the status', async () => {
		script['project.info'] = { error: new AgentError(502, 'flai went away') };
		const r = await get();
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ ...status(), enabled: false });
	});

	it("answers a file's lines and blocks, asking flai with its path", async () => {
		const r = await getFile('?path=design/conventions/git.md');
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject(file);
		expect(asks('upgrade.file')).toEqual([
			{ method: 'upgrade.file', params: { path: 'design/conventions/git.md' } }
		]);
	});

	it('refuses a file with no path with 400 before flai is asked', async () => {
		for (const q of ['', '?path=']) {
			const r = await getFile(q);
			expect(r.status).toBe(400);
			expect((await r.json()).error).toContain('path');
		}
		expect(asks('upgrade.file')).toEqual([]);
	});

	it("answers flai's refusals of a file word for word: no session as 400, a stranger as 404", async () => {
		const none = 'no template upgrade session is open: start one with flai upgrade start';
		script['upgrade.file'] = { error: new AgentError(502, none, -32011) };
		const r = await getFile('?path=CLAUDE.md');
		expect(r.status).toBe(400);
		expect((await r.json()).error).toBe(none);
		const stranger = 'the template upgrade from 1.1.80 to 1.1.88 did not change go.mod';
		script['upgrade.file'] = { error: new AgentError(502, stranger, -32004) };
		const missing = await getFile('?path=go.mod');
		expect(missing.status).toBe(404);
		expect((await missing.json()).error).toBe(stranger);
	});

	it('starts a session with a request ID and its ref and vars, then answers it and the status', async () => {
		script['upgrade.start'] = { data: session() };
		const r = await post({ action: 'start', ref: '1.1.88', vars: ['team=billing'] });
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ action: 'start', data: session(), status: status() });
		const [start] = asks('upgrade.start');
		expect(start.params).toMatchObject({ ref: '1.1.88', vars: ['team=billing'] });
		expect(typeof start.params.request_id).toBe('string');
		expect(asks('upgrade.status')).toHaveLength(1);
	});

	it('starts a session with nothing but its request ID when given no ref or vars', async () => {
		script['upgrade.start'] = { data: session() };
		expect((await post({ action: 'start' })).status).toBe(200);
		expect(Object.keys(asks('upgrade.start')[0].params)).toEqual(['request_id']);
	});

	it('approves the paths given, or all, and answers what flai approved', async () => {
		script['upgrade.approve'] = { data: { approved: ['CLAUDE.md'] } };
		const one = await post({ action: 'approve', paths: ['CLAUDE.md'] });
		expect(one.status).toBe(200);
		const approved = { action: 'approve', data: { approved: ['CLAUDE.md'] } };
		expect(await one.json()).toMatchObject(approved);
		expect(asks('upgrade.approve')[0].params).toMatchObject({ paths: ['CLAUDE.md'] });
		expect(asks('upgrade.approve')[0].params).not.toHaveProperty('all');
		const every = await post({ action: 'approve', all: true });
		expect(every.status).toBe(200);
		expect(asks('upgrade.approve')[1].params).toMatchObject({ all: true });
		expect(asks('upgrade.approve')[1].params).not.toHaveProperty('paths');
	});

	it('finishes the session and answers its commit on main', async () => {
		script['upgrade.finish'] = { data: finished };
		script['upgrade.status'] = { data: status({ at: '1.1.88', session: null }) };
		const r = await post({ action: 'finish' });
		expect(r.status).toBe(200);
		const body = await r.json();
		expect(body).toMatchObject({ action: 'finish', data: { commit: 'ccccccc' } });
		expect(body.status).toMatchObject({ at: '1.1.88', session: null });
		expect(asks('upgrade.finish')[0].params).not.toHaveProperty('trailers');
	});

	it('abandons the session and answers the session it ended', async () => {
		script['upgrade.abandon'] = { data: session() };
		script['upgrade.status'] = { data: status({ session: null }) };
		const r = await post({ action: 'abandon' });
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ action: 'abandon', data: { to: '1.1.88' } });
		expect(Object.keys(asks('upgrade.abandon')[0].params)).toEqual(['request_id']);
	});

	it('refuses a body that asks for no write it knows with 400 before flai is asked', async () => {
		for (const body of [
			null,
			{},
			{ action: 'restore' },
			{ action: 'start', ref: 1 },
			{ action: 'start', vars: 'team=billing' },
			{ action: 'approve' },
			{ action: 'approve', paths: [] },
			{ action: 'approve', paths: ['CLAUDE.md'], all: true },
			{ action: 'approve', paths: [1] },
			{ action: 'finish', trailers: 'Co-Authored-By: x' }
		]) {
			const r = await post(body);
			expect(r.status, JSON.stringify(body)).toBe(400);
			expect(typeof (await r.json()).error).toBe('string');
		}
		expect(writes()).toEqual([]);
	});

	it('answers 403 with the command that enables the action while it is off', async () => {
		for (const m of WRITES) script[m] = { error: disabled() };
		for (const body of [
			{ action: 'start' },
			{ action: 'approve', all: true },
			{ action: 'finish' },
			{ action: 'abandon' }
		]) {
			const r = await post(body);
			expect(r.status).toBe(403);
			const got = await r.json();
			expect(got).toMatchObject({ action: 'template-upgrade', enable: ENABLE });
			expect(got.error).toContain(ENABLE);
		}
		expect(asks('upgrade.status')).toEqual([]);
	});

	it("answers flai's refusal word for word as 400", async () => {
		const pending =
			'finish the template upgrade to v1.1.88: 1 file is pending: design/conventions/git.md; approve it first';
		script['upgrade.finish'] = { error: new AgentError(502, pending, -32011) };
		const r = await post({ action: 'finish' });
		expect(r.status).toBe(400);
		expect((await r.json()).error).toBe(pending);
		expect(asks('upgrade.status')).toEqual([]);
	});

	it('answers 501 telling to upgrade a host flai without the methods', async () => {
		script = { 'project.info': { data: { name: 'p', key: 'p' } } };
		const needs = [
			{ what: 'show the template upgrade', method: 'upgrade.status' },
			{ what: 'show CLAUDE.md of the template upgrade', method: 'upgrade.file' },
			{ what: 'start a template upgrade', method: 'upgrade.start' },
			{ what: 'abandon the template upgrade', method: 'upgrade.abandon' }
		];
		const responses = [
			await get(),
			await getFile('?path=CLAUDE.md'),
			await post({ action: 'start' }),
			await post({ action: 'abandon' })
		];
		for (const [i, r] of responses.entries()) {
			expect(r.status).toBe(501);
			const body = await r.json();
			expect(body.needs_flai).toMatchObject(needs[i]);
			expect(body.error).not.toMatch(/self-upgrade|upgrade flai on the host/);
		}
	});
});

describe('/api/upgrade/block (S-1022)', () => {
	let POST: Handler;
	const post = (body: unknown) =>
		POST({
			request: new Request('http://x/api/upgrade/block', {
				method: 'POST',
				body: JSON.stringify(body)
			})
		} as never);
	const asks = (method: string) => asked.filter((a) => a.method === method);
	const PATH = 'design/conventions/git.md';

	const decided = (decision: 'restored' | 'approved'): BlockRecord => ({
		path: PATH,
		block: 1,
		kind: 'conflict',
		hash: 'cafe',
		decision,
		note: `${decision} by alex`,
		by: 'alex',
		at: '2026-12-20T10:00:00Z'
	});
	const message = { author: 'alex', at: '2026-12-20T10:00:00Z', text: "keep the project's line" };
	const said: UpgradeSaid = { path: PATH, block: 1, message, conversation: [message] };

	beforeAll(async () => {
		POST = (await import('./block/+server')).POST as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
		script = {
			'project.info': { data: { name: 'p', key: 'p' } },
			'upgrade.status': { data: status() },
			'upgrade.file': { data: file }
		};
		useRepo(new Repo('/nowhere', host));
	});
	afterAll(() => useRepo(null));

	it('restores and approves a block, answering the decision, the file, and the status', async () => {
		for (const [action, decision] of [
			['restore', 'restored'],
			['approve', 'approved']
		] as const) {
			asked = [];
			script['upgrade.block'] = { data: decided(decision) };
			const r = await post({ path: PATH, block: 1, action });
			expect(r.status).toBe(200);
			expect(await r.json()).toMatchObject({
				action,
				data: decided(decision),
				file,
				status: status()
			});
			const [block] = asks('upgrade.block');
			expect(block.params).toMatchObject({ path: PATH, block: 1, action });
			expect(block.params).not.toHaveProperty('text');
			expect(typeof block.params.request_id).toBe('string');
			expect(asks('upgrade.file')).toEqual([{ method: 'upgrade.file', params: { path: PATH } }]);
			expect(asks('upgrade.status')).toHaveLength(1);
		}
	});

	it("says on a block, answering the message and the block's conversation", async () => {
		script['upgrade.block'] = { data: said };
		const r = await post({ path: PATH, block: 1, action: 'say', text: message.text });
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ action: 'say', data: said, file });
		expect(asks('upgrade.block')[0].params).toMatchObject({
			path: PATH,
			block: 1,
			action: 'say',
			text: message.text
		});
	});

	it('refuses a body that asks for no block action it knows with 400 before flai is asked', async () => {
		for (const body of [
			null,
			{},
			{ block: 1, action: 'restore' },
			{ path: '', block: 1, action: 'restore' },
			{ path: PATH, action: 'restore' },
			{ path: PATH, block: 0, action: 'restore' },
			{ path: PATH, block: 1.5, action: 'restore' },
			{ path: PATH, block: '1', action: 'restore' },
			{ path: PATH, block: 1 },
			{ path: PATH, block: 1, action: 'erase' },
			{ path: PATH, block: 1, action: 'approve', text: 'fine' },
			{ path: PATH, block: 1, action: 'say' },
			{ path: PATH, block: 1, action: 'say', text: '  ' },
			{ path: PATH, block: 1, action: 'say', text: 7 }
		]) {
			const r = await post(body);
			expect(r.status, JSON.stringify(body)).toBe(400);
			expect(typeof (await r.json()).error).toBe('string');
		}
		expect(asks('upgrade.block')).toEqual([]);
	});

	it('answers 403 with the command that enables the action while it is off', async () => {
		script['upgrade.block'] = { error: disabled() };
		for (const body of [
			{ path: PATH, block: 1, action: 'restore' },
			{ path: PATH, block: 1, action: 'approve' },
			{ path: PATH, block: 1, action: 'say', text: 'why?' }
		]) {
			const r = await post(body);
			expect(r.status).toBe(403);
			const got = await r.json();
			expect(got).toMatchObject({ action: 'template-upgrade', enable: ENABLE });
			expect(got.error).toContain(ENABLE);
		}
		expect(asks('upgrade.file')).toEqual([]);
	});

	it("answers flai's refusal word for word as 400", async () => {
		const none = `restore block 9 of ${PATH} in the template upgrade: the file has blocks 1 to 1 as flai upgrade start left it; flai upgrade status ${PATH} lists them`;
		script['upgrade.block'] = { error: new AgentError(502, none, -32011) };
		const r = await post({ path: PATH, block: 9, action: 'restore' });
		expect(r.status).toBe(400);
		expect((await r.json()).error).toBe(none);
		expect(asks('upgrade.file')).toEqual([]);
		expect(asks('upgrade.status')).toEqual([]);
	});

	it('answers 501 telling to upgrade a host flai without upgrade.block', async () => {
		delete script['upgrade.block'];
		const r = await post({ path: PATH, block: 1, action: 'approve' });
		expect(r.status).toBe(501);
		const body = await r.json();
		expect(body.needs_flai).toMatchObject({
			what: `approve block 1 of ${PATH} in the template upgrade`,
			method: 'upgrade.block'
		});
		expect(body.error).not.toMatch(/self-upgrade|upgrade flai on the host/);
	});
});
