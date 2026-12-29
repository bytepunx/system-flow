// Test support, never imported by the application: a Repo's questions answered by the flai built
// from this tree (`flai hostapi`), the same method table flai serve offers a dashboard, read from a
// fixture folder. So the tests exercise the answers the dashboard will really get, and flaiover
// keeps no parser of its own to test against (S-0073).
import { execFile } from 'node:child_process';
import { existsSync, mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { afterAll } from 'vitest';
import { AgentError } from './agent';
import type { Ask } from './repo';

export const flaiBin = process.env.FLAI_BIN ?? resolve('../bin/flai');
export const haveFlai = existsSync(flaiBin);

// flai keeps its serve folder, where it records every write it runs, beside its configuration. The
// caller's is one that real runs share: the main checkout's, or the operator's. So each test file,
// which loads this module once, has a configuration of its own, removed when its tests end (I-0539).
// It is set for the whole process, so that a test that names another and puts this one back works,
// and one that starts flai by itself has it too. Without the built flai the tests that run it are
// skipped, and vitest runs no afterAll for a file it skips whole, so nothing is made.
if (haveFlai) {
	const callersConfig = process.env.FLAI_CONFIG;
	const configDir = mkdtempSync(join(tmpdir(), 'flaiover-flai-'));
	process.env.FLAI_CONFIG = join(configDir, 'config.json');
	afterAll(() => {
		if (callersConfig === undefined) delete process.env.FLAI_CONFIG;
		else process.env.FLAI_CONFIG = callersConfig;
		rmSync(configDir, { recursive: true, force: true });
	});
}

export function flaiAsk(root: string): Ask {
	return <T>(method: string, params: Record<string, unknown> = {}) =>
		new Promise<T>((done, fail) => {
			execFile(
				flaiBin,
				['hostapi', method, JSON.stringify(params)],
				{ cwd: root, maxBuffer: 64 * 1024 * 1024, env: { ...process.env, FLAI_AGENT: '' } },
				(err, stdout) => {
					let out: unknown;
					try {
						out = JSON.parse(stdout);
					} catch {
						return fail(err ?? new Error(`flai hostapi ${method}: no JSON`));
					}
					const e = (
						out as {
							error?: { code: number; message: string; data?: Record<string, unknown> };
						} | null
					)?.error;
					if (err && e) return fail(new AgentError(502, e.message, e.code, e.data));
					if (err) return fail(err);
					done(out as T);
				}
			);
		});
}

/** Run the tree's flai directly, for a test's setup: what an agent or a person would do in a shell. */
export function shell<T = unknown>(root: string, args: string[]): Promise<T> {
	return new Promise<T>((done, fail) => {
		execFile(
			flaiBin,
			[...args, '--json'],
			{ cwd: root, env: { ...process.env, FLAI_AGENT: '' } },
			(err, stdout, stderr) =>
				err ? fail(new Error(stderr || String(err))) : done(JSON.parse(stdout))
		);
	});
}
