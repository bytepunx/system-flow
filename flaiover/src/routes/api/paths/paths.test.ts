import { afterAll, afterEach, beforeAll, describe, expect, it } from 'vitest';
import { execFileSync } from 'node:child_process';
import { cp, mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { AgentError } from '$lib/server/agent';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import { flaiAsk, haveFlai } from '$lib/server/testing';

// GET /api/paths answers flai's paths.complete on the host (S-0872): the folders and files that
// complete a typed path, through the flai built from this tree, against a copy of the fixture made
// a git repository, whose files are untracked, and one git ignores.
const fixture = resolve('../flai/internal/metrics/testdata/good');

type Handler = (event: never) => Promise<Response>;

describe.skipIf(!haveFlai)('paths endpoint', () => {
	let dir: string;
	let GET: Handler;
	const get = (query: string) => GET({ url: new URL(`http://x/api/paths?${query}`) } as never);

	beforeAll(async () => {
		dir = await mkdtemp(join(tmpdir(), 'flaiover-paths-'));
		await cp(fixture, dir, { recursive: true });
		await mkdir(join(dir, 'flai/cmd'), { recursive: true });
		for (const f of ['flai/cmd/hostapi.go', 'flai/Config.txt', 'flai/core.go', 'flai/main.go'])
			await writeFile(join(dir, f), 'x\n');
		await writeFile(join(dir, 'flai/cache.log'), 'ignored\n');
		await writeFile(join(dir, '.gitignore'), '*.log\n');
		execFileSync('git', ['init', '-q'], { cwd: dir });
		GET = (await import('./+server')).GET as unknown as Handler;
	});
	afterEach(() => useRepo(null));
	afterAll(async () => {
		await rm(dir, { recursive: true, force: true });
	});

	it('answers the folders, then the files, below the prefix that complete it, ignoring case', async () => {
		useRepo(new Repo(dir, flaiAsk(dir)));
		const r = await get('prefix=flai/c');
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({
			prefix: 'flai/c',
			entries: [
				{ path: 'flai/cmd/', dir: true },
				{ path: 'flai/Config.txt', dir: false },
				{ path: 'flai/core.go', dir: false }
			],
			truncated: false
		});
	});

	it('answers no more than the limit, and says more matched', async () => {
		useRepo(new Repo(dir, flaiAsk(dir)));
		const body = await (await get('prefix=flai/c&limit=1')).json();
		expect(body.entries).toEqual([{ path: 'flai/cmd/', dir: true }]);
		expect(body.truncated).toBe(true);
	});

	it('asks afresh each time, so a file added since is offered', async () => {
		useRepo(new Repo(dir, flaiAsk(dir)));
		await get('prefix=flai/m');
		await writeFile(join(dir, 'flai/mcp.go'), 'x\n');
		const body = await (await get('prefix=flai/m')).json();
		expect(body.entries.map((e: { path: string }) => e.path)).toEqual([
			'flai/main.go',
			'flai/mcp.go'
		]);
	});

	it('answers 400 for a prefix outside the repository', async () => {
		useRepo(new Repo(dir, flaiAsk(dir)));
		for (const prefix of ['../x', '/etc/p', 'flai\\cmd']) {
			const r = await get(new URLSearchParams({ prefix }).toString());
			expect(r.status).toBe(400);
			expect((await r.json()).error).toBeTruthy();
		}
	});

	it('answers 501 when the host flai is older than paths.complete', async () => {
		const flai = flaiAsk(dir);
		const older = (async (method: string, params?: Record<string, unknown>) => {
			if (method === 'paths.complete')
				throw new AgentError(502, 'flai offers no method paths.complete', -32601);
			return flai(method, params);
		}) as unknown as Ask;
		useRepo(new Repo(dir, older));
		const r = await get('prefix=flai/c');
		expect(r.status).toBe(501);
		expect((await r.json()).error).toContain('paths.complete');
	});
});
