import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import { AgentError } from '$lib/server/agent';

type Handler = (event: never) => Promise<Response>;

// The channel, scripted (S-0041, S-0075): what flai on the host would send while it accepts, as
// progress for the request, then its answer or its error. How the command line is built is flai's
// business and tested there; here it is what the route asks for and what it streams to the browser.
let asked: { method: string; params: Record<string, unknown> }[] = [];
let script: { progress?: unknown[]; answer?: unknown; error?: AgentError } = {};
const channel = (async (method: string, params: Record<string, unknown> = {}, opt) => {
	asked.push({ method, params });
	for (const step of script.progress ?? []) {
		opt?.onProgress?.(step);
		await new Promise((r) => setTimeout(r, 5));
	}
	if (script.error) throw script.error;
	return script.answer;
}) as Ask;

describe('acceptance and diff endpoints over the channel', () => {
	let accept: Handler;
	let diff: Handler;
	const lines = async (r: Response) =>
		(await r.text())
			.trim()
			.split('\n')
			.map((l) => JSON.parse(l));
	const post = (id: string, body: unknown) =>
		accept({
			params: { id },
			request: new Request('http://x', { method: 'POST', body: JSON.stringify(body) })
		} as never);

	beforeAll(async () => {
		useRepo(new Repo('/nowhere', channel));
		accept = (await import('./+server')).POST as unknown as Handler;
		diff = (await import('../diff/+server')).GET as unknown as Handler;
	});
	beforeEach(() => {
		asked = [];
		script = {};
	});
	afterAll(() => useRepo(null));

	it('asks flai to accept and streams each step before the result', async () => {
		script = {
			progress: [
				{ level: 'INFO', msg: 'story branch merged', branch: 'story/S-0041' },
				{
					level: 'INFO',
					msg: 'acceptance step',
					step: 'merged',
					detail: 'story/S-0041 rebased and fast-forwarded into the main branch'
				},
				{
					level: 'INFO',
					msg: 'acceptance step',
					step: 'committed',
					detail: 'chore: [S-0041] accept and archive'
				},
				{
					level: 'WARN',
					msg: 'accepted locally but not pushed',
					detail: 'run: git push origin HEAD'
				},
				{
					level: 'INFO',
					msg: 'acceptance step',
					step: 'not-pushed',
					detail: 'accepted locally; run: git push origin HEAD'
				}
			],
			answer: {
				data: { id: 'S-0041', status: 'done', merged: true, tags: ['flaiover/v0.13.0'] },
				warnings: []
			}
		};
		const r = await post('S-0041', {});
		expect(r.status).toBe(200);
		expect(r.headers.get('content-type')).toBe('application/x-ndjson');
		const out = await lines(r);
		expect(out.map((l) => l.event)).toEqual([
			'progress',
			'progress',
			'warning',
			'progress',
			'done'
		]);
		expect(out[0]).toMatchObject({
			step: 'merged',
			msg: expect.stringContaining('fast-forwarded')
		});
		expect(out.at(-1).result).toMatchObject({ status: 'done', tags: ['flaiover/v0.13.0'] });
		expect(asked).toHaveLength(1);
		expect(asked[0].method).toBe('accept.run');
		expect(asked[0].params).toMatchObject({ id: 'S-0041' });
		expect(asked[0].params).not.toHaveProperty('include_uncommitted');
		// a write: it carries a request ID, and names nobody: flai decides who the designer is
		expect(String(asked[0].params.request_id)).toMatch(/^[0-9a-f-]{36}$/);
		expect(asked[0].params).not.toHaveProperty('by');
	});

	// ADR-0248: the main checkout's uncommitted files are flai's to commit or leave; a choice an
	// older page sends is not passed on.
	it('passes no choice about uncommitted files, whatever the body says', async () => {
		script = { answer: { data: { id: 'S-0041', status: 'done' }, warnings: [] } };
		await (await post('S-0041', { include_uncommitted: true })).text();
		expect(asked[0].params).not.toHaveProperty('include_uncommitted');
		await (await post('S-0041', { include_uncommitted: 'yes' })).text();
		expect(asked[1].params).not.toHaveProperty('include_uncommitted');
	});

	// S-0868: flai no longer holds a story for the lines of main its branch removes, so the
	// removals an older page keeps are not passed on, and a body that holds no list of them is no
	// reason to refuse.
	it('passes no removals kept, whatever the body says', async () => {
		script = { answer: { data: { id: 'S-0041', status: 'done' }, warnings: [] } };
		await (await post('S-0041', { keep_removals: [{ path: 'docs/a.md', reason: 'r' }] })).text();
		expect(asked[0].params).not.toHaveProperty('keep_removals');
		const r = await post('S-0041', { keep_removals: 'docs/a.md' });
		expect(r.status).toBe(200);
		await r.text();
		expect(asked).toHaveLength(2);
		expect(asked[1].params).not.toHaveProperty('keep_removals');
	});

	it('ends with flai’s message verbatim when the acceptance fails', async () => {
		const message =
			'rebase of story/S-0041 onto main stopped with conflicts in docs/users/flai.md; resolve them in .flai-cache/worktrees/S-0041 and run flai stream sync';
		script = { error: new AgentError(502, message, -32603) };
		const out = await lines(await post('S-0041', {}));
		expect(out).toHaveLength(1);
		expect(out[0]).toEqual({ event: 'error', status: 500, error: message });
	});

	// ADR-0140, S-0378: a refusal for lint the fix left carries each finding, so the page can open
	// each file at its line; the message stays beside it.
	it('ends a refusal for unfixed lint with its findings as data', async () => {
		const finding = {
			tier: 'markdown',
			checkout: 'story',
			story: 'S-0041',
			path: 'docs/bad.md',
			line: 2,
			column: 3,
			level: 'error',
			rule: 'MD009',
			alias: 'no-trailing-spaces',
			message: 'Trailing spaces [Expected: 0; Actual: 1]'
		};
		const reason =
			'S-0041 cannot be accepted: the files story/S-0041 changes hold lint the fix of the markdown tier could not fix:';
		script = {
			error: new AgentError(502, `rule: ${reason}`, -32010, {
				id: 'S-0041',
				reason,
				findings: [finding]
			})
		};
		const out = await lines(await post('S-0041', {}));
		expect(out).toHaveLength(1);
		expect(out[0]).toEqual({
			event: 'error',
			status: 422,
			error: `rule: ${reason}`,
			data: { id: 'S-0041', reason, findings: [finding] }
		});
	});

	// ADR-0248: a rebase that stops sends the story back to its agent; the refusal carries the
	// paths and the thread, whole, so the page can show it as a send back and link the thread.
	it('ends a send back for a rebase that stopped with its data, whole', async () => {
		const reason =
			'S-0041 was sent back to in-progress: the rebase of story/S-0041 onto main stopped with conflicts in docs/a.md; TH-0042 names them for its agent';
		const data = {
			id: 'S-0041',
			reason,
			sent_back: true,
			branch: 'story/S-0041',
			base: 'main',
			conflicts: ['docs/a.md'],
			thread: 'TH-0042'
		};
		script = { error: new AgentError(502, `rule: ${reason}`, -32010, data) };
		const out = await lines(await post('S-0041', {}));
		expect(out).toEqual([{ event: 'error', status: 422, error: `rule: ${reason}`, data }]);
	});

	// S-1036: the page offers a Reload in place of the command that shows the board.
	it('says the acceptance may have completed when the connection is lost on the way, for a Reload', async () => {
		script = {
			progress: [{ level: 'INFO', msg: 'acceptance step', step: 'merged', detail: 'merged' }],
			error: new AgentError(502, 'the host flai went away before it answered')
		};
		const out = await lines(await post('S-0041', {}));
		expect(out.map((l) => l.event)).toEqual(['progress', 'error']);
		expect(out[1].status).toBe(502);
		expect(out[1].error).toContain('may have completed on the host');
		expect(out[1].error).toContain('reload to see whether it did');
		expect(out[1].error).not.toContain('flai board');
		expect(out[1].reload).toBe(true);
	});

	it('carries no reload for a refusal', async () => {
		script = { error: new AgentError(502, 'refused: no', -32010, { id: 'S-0041' }) };
		const out = await lines(await post('S-0041', {}));
		expect(out[0]).not.toHaveProperty('reload');
	});

	// S-1036, ADR-0402: a refusal's actions reach the page, flai's Accept of the item as Accept again.
	describe("a refusal's actions (S-1036)", () => {
		const accept = (id: string) => ({
			method: 'accept.run',
			params: { id },
			label: 'Accept',
			follow: { kind: 'run' },
			confirm: `Accept ${id}? Its work merges into main and the story is archived.`,
			host_action: '',
			enabled: true
		});

		it("labels flai's Accept of the item Accept again, and passes the rest as flai sent them", async () => {
			const reason = "S-0041's close-out has not passed at its branch's head";
			const upgrade = {
				method: 'host.upgrade',
				params: { version: '1.9.0' },
				label: 'Upgrade flai',
				follow: { kind: 'upgrade' },
				host_action: 'host',
				enabled: true
			};
			script = {
				error: new AgentError(502, `rule: ${reason}`, -32010, {
					id: 'S-0041',
					reason,
					actions: [accept('S-0041'), accept('S-0042'), upgrade]
				})
			};
			const out = await lines(await post('S-0041', {}));
			expect(out).toEqual([
				{
					event: 'error',
					status: 422,
					error: `rule: ${reason}`,
					data: {
						id: 'S-0041',
						reason,
						actions: [{ ...accept('S-0041'), label: 'Accept again' }, accept('S-0042'), upgrade]
					}
				}
			]);
		});

		it("passes an older flai's refusal, with only the command, as it is", async () => {
			const data = { action: 'pull-request', enable: 'flai serve enable pull-request' };
			script = { error: new AgentError(502, 'refused: off', -32010, data) };
			const out = await lines(await post('S-0041', {}));
			expect(out[0].data).toEqual(data);
		});
	});

	it('passes the branch diff through', async () => {
		script = {
			answer: {
				data: {
					story: 'S-0041',
					branch: 'story/S-0041',
					files: [{ path: 'a.md', status: 'added', additions: 1, deletions: 0, patch: '+a' }]
				},
				warnings: []
			}
		};
		const r = await diff({ params: { id: 'S-0041' } } as never);
		expect(r.status).toBe(200);
		expect((await r.json()).files[0]).toMatchObject({ path: 'a.md', status: 'added' });
		expect(asked[0]).toEqual({ method: 'stream.diff', params: { id: 'S-0041' } });
	});

	it('answers a story without a branch with flai’s reason', async () => {
		script = {
			error: new AgentError(
				502,
				'S-0002 has no branch story/S-0002: it was never opened with flai stream open, or it has been merged and removed',
				-32603
			)
		};
		const r = await diff({ params: { id: 'S-0002' } } as never);
		expect(r.status).toBe(500);
		expect((await r.json()).error).toContain('has no branch story/S-0002');
	});
});
