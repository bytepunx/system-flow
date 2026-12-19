// S-1013: the validating lane through the dashboard's board, run against the flai built from this
// tree, in a project rendered from the template with S-1011's validating board, whose lane takes a
// WIP limit (S-1012): board.get lays validating out after review with the limit flai board limit
// gave it, carries the lane, which board() passes on to /api/board, gives the card in the lane the
// step its state job is on, and board() puts an approved story's turn in the line on its card in
// review. The state job and the approval are written where flai serve and flai accept keep them,
// .flai-cache/verify/jobs and .flai-cache/merge-queue, since no flai serve runs here.
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { execFile, execFileSync } from 'node:child_process';
import { existsSync } from 'node:fs';
import { mkdir, mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { promisify } from 'node:util';
import { Repo } from './repo';
import { board, type Card } from './board';
import { flaiAsk, flaiBin, haveFlai, shell } from './testing';

const template = resolve('../template');
const fixture = resolve('../flai/internal/workflow/testdata/validating-board.md');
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

describe.skipIf(!haveFlai || !haveGit || !existsSync(join(template, 'template.yaml')))(
	'the validating lane on the board, through the dashboard (S-1013)',
	() => {
		let base: string;
		let dir: string;
		const saved: Record<string, string | undefined> = {};
		const repo = () => new Repo(dir, flaiAsk(dir));
		const cardOf = (cards: Card[] | undefined, id: string) => cards?.find((c) => c.id === id);
		/** Writes S-0001's state job for its entry into validating, as flai serve keeps it. */
		const stateJob = async (job: Record<string, unknown>) => {
			const jobs = join(dir, '.flai-cache/verify/jobs');
			await mkdir(jobs, { recursive: true });
			await writeFile(join(jobs, 'S-0001.state.json'), JSON.stringify(job, null, 2) + '\n');
		};

		beforeAll(async () => {
			base = await mkdtemp(join(tmpdir(), 'flaiover-lane-'));
			dir = join(base, 'lane');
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
				'description=Validating lane',
				'--var',
				'owner=olive'
			]);
			await writeFile(join(dir, 'design/workflows/board.md'), await readFile(fixture, 'utf8'));
			await flai(dir, ['config', 'set', 'author', 'olive']);
			await flai(dir, ['agent', 'set', '--harness', 'command']);
			await flai(dir, ['board', 'limit', 'validating', '2']);
			git(dir, 'init', '-q', '-b', 'main');
			git(dir, 'config', 'user.email', 't@t');
			git(dir, 'config', 'user.name', 't');
			git(dir, 'add', '-A');
			git(dir, 'commit', '-q', '-m', 'chore: render the template with the validating lane');

			// S-0001 goes on into the lane; S-0002 waits in review, approved
			await flai(dir, ['epic', 'new', 'Epic']);
			for (const title of ['Into the lane', 'Approved in review'])
				await flai(dir, ['story', 'new', title, '--epic', 'E-0001']);
			const stories = join(dir, 'wip/kanban/stories');
			for (const id of ['S-0001', 'S-0002']) {
				const name = (await readdir(stories)).find((f) => f.startsWith(id + '-'))!;
				const body = await readFile(join(stories, name), 'utf8');
				await writeFile(join(stories, name), body.replace(/- \[ \][^\n]*/, '- [x] it works'));
			}
			const r = repo();
			const move = (id: string, to: string) => r.write('item.move', { id, to });
			for (const id of ['S-0001', 'S-0002']) {
				await move(id, 'ready');
				await move(id, 'in-progress');
				await shell(dir, ['task', 'new', '--story', id, 'Step']);
				await flai(dir, ['stream', 'open', id]);
				await move(id, 'review');
			}
			for (const to of ['ready', 'in-progress', 'done']) await flai(dir, ['move', 'T-0001', to]);
			await move('S-0001', 'validating');

			const approved = { story: 'S-0002', by: 'olive', at: '2026-12-18T09:00:00Z' };
			await mkdir(join(dir, '.flai-cache/merge-queue'), { recursive: true });
			await writeFile(
				join(dir, '.flai-cache/merge-queue/state.json'),
				JSON.stringify({ enqueued: [approved], outcomes: [] }, null, 2) + '\n'
			);
		}, 120000);
		afterAll(async () => {
			for (const [k, v] of Object.entries(saved)) {
				if (v === undefined) delete process.env[k];
				else process.env[k] = v;
			}
			if (base) await rm(base, { recursive: true, force: true });
		});

		it('lays validating out after review, waiting and with the limit 2, and passes the lane on', async () => {
			const b = await board(repo());
			const names = b.lanes.map((l) => l.name);
			const at = names.indexOf('validating');
			expect(names.slice(at - 1, at + 2)).toEqual(['review', 'validating', 'done']);
			expect(b.lanes[at]).toMatchObject({
				name: 'validating',
				title: 'Validating',
				kind: 'waiting',
				wip_limit: 2,
				takes_limit: true
			});
			expect(b.wip_limits.validating).toBe(2);
			expect(b.columns.validating.map((c) => c.id)).toEqual(['S-0001']);
			expect(b.lane).toMatchObject({
				state: 'validating',
				approve: 'review',
				limit: 2,
				stories: ['S-0001'],
				held: false
			});
			expect(b.lane!.line).toEqual([
				expect.objectContaining({
					story: 'S-0002',
					place: 1,
					approved: expect.objectContaining({ by: 'olive', at: '2026-12-18T09:00:00Z' })
				})
			]);
		}, 30000);

		it("puts the approved story's turn on its card in review, and none on another card", async () => {
			const b = await board(repo());
			const turn = b.lane!.line[0];
			const card = cardOf(b.columns.review, 'S-0002')!;
			expect(card.approval).toEqual({
				lane: 'validating',
				by: 'olive',
				at: '2026-12-18T09:00:00Z',
				place: 1,
				eligible: turn.eligible,
				...(turn.reasons?.length ? { reasons: turn.reasons } : {})
			});
			// one the lane passes over carries the queue's reasons
			if (!turn.eligible) expect(card.approval!.reasons!.length).toBeGreaterThan(0);
			expect(cardOf(b.columns.validating, 'S-0001')!.approval).toBeUndefined();
		}, 30000);

		it("gives the card in the lane its state job's step, as it runs and once it passed", async () => {
			const entry = cardOf((await board(repo())).columns.validating, 'S-0001')!.entered_at;
			// no state job yet: no step
			expect(cardOf((await board(repo())).columns.validating, 'S-0001')!.lane_step).toBeUndefined();
			const job = {
				id: 'st-20261218-1',
				story: 'S-0001',
				kind: 'state',
				by: 'flai serve',
				started: '2026-12-18T10:00:00Z',
				state: 'validating',
				entry,
				state_steps: [
					{
						kind: 'rebase',
						name: 'rebase',
						started: '2026-12-18T10:00:00Z',
						ended: '2026-12-18T10:00:05Z'
					},
					{ kind: 'suite', name: 'integration', started: '2026-12-18T10:00:06Z' },
					{ kind: 'kluster', name: 'deploy' }
				]
			};
			await stateJob(job);
			const running = cardOf((await board(repo())).columns.validating, 'S-0001')!;
			expect(running.lane_step).toEqual({
				step: 'suites',
				name: 'integration',
				job: 'st-20261218-1',
				started: '2026-12-18T10:00:06Z'
			});

			await stateJob({
				...job,
				ended: '2026-12-18T10:09:00Z',
				exit_code: 0,
				verdict: 'passed',
				outcome: 'stayed in its state'
			});
			const passed = cardOf((await board(repo())).columns.validating, 'S-0001')!;
			expect(passed.lane_step).toEqual({
				step: 'landing',
				job: 'st-20261218-1',
				started: '2026-12-18T10:09:00Z'
			});
			// a story outside the lane has none
			expect(cardOf((await board(repo())).columns.review, 'S-0002')!.lane_step).toBeUndefined();
		}, 30000);
	}
);
