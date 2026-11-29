// S-0815: in a project rendered from the template whose workflow file moves the slow suites out of
// review (ADR-0312), what the dashboard is given follows the file, run against the flai built from
// this tree: board.get lays out the integration column after review with what entering it runs,
// and the moves' suites, and verify.status, the review page's verification, names the suites the
// move to review and the acceptance need, those its close-out ran, and none it did not run. The
// fixture is the one flai/cmd/suites_e2e_test.go writes over the template's board; the project's
// tiers each run a stub that records its suite, as there.
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { execFile, execFileSync } from 'node:child_process';
import { existsSync } from 'node:fs';
import { mkdir, mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { promisify } from 'node:util';
import { Repo } from './repo';
import { board } from './board';
import { flaiAsk, flaiBin, haveFlai, shell } from './testing';
import { laneRuns } from '$lib/lanes';
import { verifyView, type VerifyReport, type VerifyStatus } from '$lib/review';

const template = resolve('../template');
const fixture = resolve('../flai/cmd/testdata/e2e-suites-board.md');
const haveGit = (() => {
	try {
		execFileSync('git', ['--version'], { stdio: 'ignore' });
		return true;
	} catch {
		return false;
	}
})();
const run = promisify(execFile);

/** The tree's flai in a folder, with its output as it prints it, for a command with no --json. */
async function flai(cwd: string, args: string[]): Promise<string> {
	const { stdout } = await run(flaiBin, args, { cwd, env: { ...process.env, FLAI_AGENT: '' } });
	return stdout;
}

function git(cwd: string, ...args: string[]): string {
	return execFileSync('git', args, { cwd, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] });
}

/** s with old replaced by new, failing when s does not hold old exactly once. */
function replaceOnce(s: string, old: string, by: string): string {
	expect(s.split(old).length - 1, `the template's manifest holds ${old} once`).toBe(1);
	return s.replace(old, by);
}

/** Where flai verify's report stopped, and the failing step's findings, or its output as it is. */
function stopped(out: string): string {
	try {
		const rep = JSON.parse(out) as VerifyReport;
		const step = rep.steps.find((s) => s.state === 'failed');
		return `stopped at ${rep.stopped_at}: ${JSON.stringify(step)}`;
	} catch {
		return out;
	}
}

// The script each tier runs in place of the template's: it appends its suite to the file ran beside
// it and passes.
const stub = `#!/bin/sh
echo "$1" >> "$(dirname "$0")/ran"
echo "suite $1 passed"
`;

describe.skipIf(!haveFlai || !haveGit || !existsSync(join(template, 'template.yaml')))(
	"the slow suites moved out of review, through the board and the review page's data",
	() => {
		let base: string;
		let dir: string;
		let stubs: string;
		const saved: Record<string, string | undefined> = {};
		const repo = () => new Repo(dir, flaiAsk(dir));
		/** The story's last verification as the review page reads it, through the route's method. */
		const verification = async (id: string) =>
			(await repo().run<VerifyStatus | null>('verify.status', { id })).data as VerifyReport;
		/** The suites the stub tiers ran since the last call, in order, emptying the record. */
		const ran = async () => {
			const file = join(stubs, 'ran');
			if (!existsSync(file)) return [];
			const got = (await readFile(file, 'utf8')).split(/\s+/).filter(Boolean);
			await rm(file);
			return got;
		};

		beforeAll(async () => {
			base = await mkdtemp(join(tmpdir(), 'flaiover-suites-'));
			dir = join(base, 'suites');
			stubs = join(base, 'stubs');
			// a configuration of the test's own, and none of the session's story or role
			for (const k of ['FLAI_CONFIG', 'FLAI_STORY', 'FLAI_ROLE', 'FLAI_STARTED_BY']) {
				saved[k] = process.env[k];
				delete process.env[k];
			}
			process.env.FLAI_CONFIG = join(base, 'config.json');
			await flai(base, [
				'new',
				dir,
				'--template',
				template,
				'--defaults',
				'--no-git',
				'--var',
				'description=Suites end to end',
				'--var',
				'owner=olive'
			]);
			await writeFile(join(dir, 'design/workflows/board.md'), await readFile(fixture, 'utf8'));
			await mkdir(stubs);
			const script = join(stubs, 'stub.sh');
			await writeFile(script, stub, { mode: 0o755 });
			// the template's tiers, each running the stub with its suite
			const manifest = join(dir, 'system-flow.yaml');
			let m = await readFile(manifest, 'utf8');
			for (const [name, suite] of [
				['lint-md', 'static'],
				['test', 'behavior'],
				['integration', 'integration'],
				['smoke', 'smoke']
			])
				m = replaceOnce(
					m,
					`command: [scripts/${name}.sh]`,
					`command: [sh, ${JSON.stringify(script)}, ${suite}]`
				);
			await writeFile(manifest, m);
			await flai(dir, ['config', 'set', 'author', 'olive']);
			git(dir, 'init', '-q', '-b', 'main');
			git(dir, 'config', 'user.email', 't@t');
			git(dir, 'config', 'user.name', 't');
			git(dir, 'add', '-A');
			git(dir, 'commit', '-q', '-m', 'chore: render the template with integration added');
		}, 60000);
		afterAll(async () => {
			for (const [k, v] of Object.entries(saved)) {
				if (v === undefined) delete process.env[k];
				else process.env[k] = v;
			}
			if (base) await rm(base, { recursive: true, force: true });
		});

		it('board.get lays integration out after review, waiting, with the suites and cluster steps entering it runs, and the moves with the suites they need (criterion 2)', async () => {
			const b = await board(repo());
			const names = b.lanes.map((l) => l.name);
			const at = names.indexOf('integration');
			expect(names.slice(at - 1, at + 2)).toEqual(['review', 'integration', 'done']);
			const integration = b.lanes[at];
			expect(integration).toMatchObject({
				name: 'integration',
				title: 'Integration',
				kind: 'waiting'
			});
			expect(integration.runs).toEqual({
				suites: { names: ['integration', 'smoke'] },
				kluster: ['deploy', 'checks']
			});
			expect(b.columns.integration).toEqual([]);
			// the lane says under its title what entering it runs; review runs nothing now
			expect(laneRuns(integration)?.short).toBe('runs integration, smoke · deploy, checks');
			const review = b.lanes.find((l) => l.name === 'review')!;
			expect(review.runs).toBeUndefined();
			expect(laneRuns(review)).toBeNull();
			// the move to review needs the fast suites, refused until they pass
			const toReview = b.transitions.find(
				(m) => m.from.includes('in-progress') && m.to === 'review'
			);
			expect(toReview?.verify).toEqual({
				suites: { names: ['static', 'behavior'] },
				severity: 'refuse'
			});
			// the move on to integration needs the fast suites too, so that a close-out asked for in
			// review runs no slow one, and the acceptance leaves from integration alone, needing them
			const toIntegration = b.transitions.find(
				(m) => m.from.includes('review') && m.to === 'integration'
			);
			expect(toIntegration).toBeDefined();
			expect(toIntegration!.verify).toEqual({
				suites: { names: ['static', 'behavior'] },
				severity: 'refuse'
			});
			const accepts = b.transitions.filter((m) => m.effects.includes('accept'));
			expect(accepts).toHaveLength(1);
			expect(accepts[0]).toMatchObject({ from: ['integration'], to: 'done' });
			expect(accepts[0].verify?.suites).toEqual({ names: ['static', 'behavior'] });
		}, 30000);

		it("verify.status names the suites the close-out ran, the fast ones alone, and the move to review's (criterion 2)", async () => {
			await shell(dir, ['story', 'new', 'Suites', '--nature', 'feature']);
			const stories = join(dir, 'wip/kanban/stories');
			const name = (await readdir(stories)).find((f) => f.startsWith('S-0001-'))!;
			const body = await readFile(join(stories, name), 'utf8');
			expect(body).toContain('- [ ]');
			await writeFile(join(stories, name), body.replace(/- \[ \][^\n]*/, '- [x] it works'));
			await shell(dir, ['move', 'S-0001', 'ready']);
			await shell(dir, ['move', 'S-0001', 'in-progress']);
			await flai(dir, ['stream', 'open', 'S-0001']);
			await shell(dir, ['task', 'new', '--story', 'S-0001', 'Step']);
			for (const to of ['ready', 'in-progress', 'done']) await shell(dir, ['move', 'T-0001', to]);
			// the close-out's narrative step reads these
			await flai(dir, [
				'stream',
				'state',
				'S-0001',
				'--current',
				'T-0001 is done.',
				'--next',
				'1. Move S-0001 to review.'
			]);
			git(dir, 'add', '-A');
			git(dir, 'commit', '-q', '-m', 'chore: S-0001 in progress');
			const wt = join(dir, '.flai-cache/worktrees/S-0001');
			await writeFile(
				join(wt, 'design/feature.md'),
				'---\ntitle: Feature\nupdated: 2026-11-28\n---\n\n# Feature\n'
			);
			git(wt, 'add', '-A');
			git(wt, 'commit', '-q', '-m', 'docs: [S-0001] the feature');
			const head = git(wt, 'rev-parse', 'HEAD').trim();
			await ran();

			// flai verify prints its report, and a failing step's findings, on stdout
			const closeout = await run(flaiBin, ['verify', 'S-0001', '--json'], {
				cwd: dir,
				env: { ...process.env, FLAI_AGENT: '' }
			}).catch((e: { stdout?: string; stderr?: string }) => ({
				stdout: `${e.stdout ?? ''}${e.stderr ?? ''}`,
				failed: true
			}));
			expect('failed' in closeout, `flai verify S-0001: ${stopped(closeout.stdout)}`).toBe(false);
			expect(await ran()).toEqual(['static', 'behavior']);

			const rep = await verification('S-0001');
			expect(rep).toMatchObject({ story: 'S-0001', commit: head, passed: true });
			// the suites that ran, each with its tier, at the head; integration and smoke did not
			expect(rep.suite_tiers).toEqual([
				{ name: 'static', tiers: ['markdown'], passed: true, at: head },
				{ name: 'behavior', tiers: ['test'], passed: true, at: head }
			]);
			// the move out of in-progress that needs suites is review's, refused until they pass
			expect(rep.next).toEqual([
				{ to: 'review', severity: 'refuse', suites: ['static', 'behavior'] }
			]);
			expect(rep.unpassed).toBeUndefined();
			// as the review page lays it out
			const view = verifyView(rep);
			expect(view.needs).toEqual([
				{
					to: 'review',
					rule: 'refused until they pass',
					all: false,
					suites: [
						{ name: 'static', passed: true, label: 'passed at the head' },
						{ name: 'behavior', passed: true, label: 'passed at the head' }
					]
				}
			]);
			expect(view.suites.map((s) => [s.name, s.label])).toEqual([
				['static', 'passed'],
				['behavior', 'passed']
			]);
		}, 180000);

		it('the story moves to review with the fast suites passed, and verify.status there names the fast suites the move to integration needs (criterion 2)', async () => {
			await shell(dir, ['move', 'S-0001', 'review']);
			expect((await board(repo())).columns.review.map((c) => c.id)).toEqual(['S-0001']);
			expect(await ran()).toEqual([]);
			const rep = await verification('S-0001');
			// the move on to integration needs the fast suites, passed at the head already
			expect(rep.next).toEqual([
				{ to: 'integration', severity: 'refuse', suites: ['static', 'behavior'] }
			]);
			expect(rep.unpassed).toBeUndefined();
			expect(rep.suite_tiers?.map((s) => s.name)).toEqual(['static', 'behavior']);
		}, 60000);

		it("on to integration, the board's integration column holds it and verify.status names the acceptance's suites, the fast ones, passed (criterion 3)", async () => {
			await shell(dir, ['move', 'S-0001', 'integration']);
			// the move runs no suite: flai serve's state job runs integration's
			expect(await ran()).toEqual([]);
			const b = await board(repo());
			expect(b.columns.review).toEqual([]);
			expect(b.columns.integration.map((c) => [c.id, c.status])).toEqual([
				['S-0001', 'integration']
			]);
			const rep = await verification('S-0001');
			// the acceptance from integration needs the fast suites; its gates judge them, so no
			// severity, and integration and smoke, which the state runs, are not among them
			expect(rep.next).toEqual([{ to: 'done', suites: ['static', 'behavior'] }]);
			expect(rep.unpassed).toBeUndefined();
			expect(rep.suite_tiers?.map((s) => s.name)).toEqual(['static', 'behavior']);
			expect(verifyView(rep).needs).toEqual([
				{
					to: 'done',
					rule: '',
					all: false,
					suites: [
						{ name: 'static', passed: true, label: 'passed at the head' },
						{ name: 'behavior', passed: true, label: 'passed at the head' }
					]
				}
			]);
			// what entering the state runs is the lane's, beside the story
			const lane = b.lanes.find((l) => l.name === 'integration')!;
			expect(lane.runs?.suites?.names).toEqual(['integration', 'smoke']);
		}, 60000);
	}
);
