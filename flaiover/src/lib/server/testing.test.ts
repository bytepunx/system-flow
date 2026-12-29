import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';
import { existsSync, mkdtempSync } from 'node:fs';
import { cp, mkdtemp, readFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { Repo } from './repo';

// testing.ts is loaded below, not by a static import, so that it finds FLAI_CONFIG naming a stand-in
// for what scripts/env.sh or flai serve's environment gives: a configuration real runs share.
const callers = process.env.FLAI_CONFIG;
const shared = mkdtempSync(join(tmpdir(), 'flaiover-shared-'));
process.env.FLAI_CONFIG = join(shared, 'config.json');
let own = '';
// Registered before testing.ts registers its own, so vitest runs it after: last hook in, first out.
afterAll(async () => {
	const restored = process.env.FLAI_CONFIG;
	if (callers === undefined) delete process.env.FLAI_CONFIG;
	else process.env.FLAI_CONFIG = callers;
	await rm(shared, { recursive: true, force: true });
	expect(existsSync(own), `${own} is left behind`).toBe(false);
	expect(restored).toBe(join(shared, 'config.json'));
});
const { flaiAsk, haveFlai, shell } = await import('./testing');
own = dirname(process.env.FLAI_CONFIG);

const fixture = resolve('../flai/internal/metrics/testdata/good');

/** What the flai configured in folder recorded of the writes it ran, by method and outcome. */
async function recorded(folder: string): Promise<string[]> {
	const all = JSON.parse(await readFile(join(folder, 'serve', 'requests.json'), 'utf8')) as Record<
		string,
		{ method: string; outcome: string }
	>;
	return Object.values(all)
		.map((r) => `${r.method} ${r.outcome}`)
		.sort();
}

describe('without a built flai (S-1079)', () => {
	it('leaves the configuration as it is, for no hook would put it back', async () => {
		const was = process.env.FLAI_CONFIG;
		vi.stubEnv('FLAI_BIN', join(shared, 'no-flai'));
		vi.resetModules();
		try {
			const without = await import('./testing');
			expect(without.haveFlai).toBe(false);
			expect(process.env.FLAI_CONFIG).toBe(was);
		} finally {
			vi.unstubAllEnvs();
			vi.resetModules();
		}
	});
});

describe.skipIf(!haveFlai)('the flai a test file runs (S-1079, I-0539)', () => {
	let dir: string;
	let r: Repo;
	beforeAll(async () => {
		dir = await mkdtemp(join(tmpdir(), 'flaiover-'));
		await cp(fixture, dir, { recursive: true });
		r = new Repo(dir, flaiAsk(dir));
	});
	afterAll(async () => {
		await rm(dir, { recursive: true, force: true });
	});

	it('records its writes, done and refused, beside a configuration of the file’s own', async () => {
		await r.write('item.move', { id: 'T-003', to: 'done' });
		await expect(r.write('item.move', { id: 'S-004', to: 'done' })).rejects.toMatchObject({
			status: 400
		});
		await shell(dir, ['story', 'new', 'Made in a shell', '--epic', 'E-001']);
		expect(existsSync(join(shared, 'serve'))).toBe(false);
		expect(own).not.toBe(shared);
		expect(await recorded(own)).toEqual(['item.move done', 'item.move refused']);
	});
	it('uses the configuration a test names for itself', async () => {
		const was = process.env.FLAI_CONFIG;
		const host = await mkdtemp(join(tmpdir(), 'flaiover-host-'));
		const before = await recorded(own);
		process.env.FLAI_CONFIG = join(host, 'config.json');
		try {
			await r.write('item.block', { id: 'S-004', reason: 'waiting' });
			expect(await recorded(host)).toEqual(['item.block done']);
			expect(await recorded(own)).toEqual(before);
		} finally {
			process.env.FLAI_CONFIG = was;
			await rm(host, { recursive: true, force: true });
		}
	});
});
