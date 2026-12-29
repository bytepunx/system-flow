import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { cp, mkdtemp, readdir, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { AgentError } from './agent';
import { Repo, storyParam, type Ask } from './repo';
import { flaiAsk, haveFlai, shell } from './testing';
import { board } from './board';
import { baselineFlow } from '$lib/lanes.fixture';

// The dashboard's writes are flai's methods on the host (S-0075). Here they run through `flai
// hostapi` from this tree: the same method table flai serve offers, the same validation, the same
// commands, against a copy of the fixture.
const fixture = resolve('../flai/internal/metrics/testdata/good');

describe('board reader', () => {
	it('groups active items by state with ages and limits', async () => {
		const b = await board(new Repo(fixture, flaiAsk(fixture)), new Date('2026-09-01T12:00:00Z'));
		expect(b.wip_limits).toEqual({ ready: 5, 'in-progress': 2, review: 3 });
		expect(b.columns['in-progress'].map((c) => c.id)).toEqual(['S-004', 'T-003']);
		const s4 = b.columns['in-progress'][0];
		expect(s4.age_seconds).toBe(93600);
		expect(s4.blocked).toBe(false);
		expect(b.columns.done).toEqual([]); // done items in the fixture are archived
		// the baseline workflow's lanes and moves, as the shared fixture holds them (S-0753)
		expect({ lanes: b.lanes, transitions: b.transitions }).toEqual(baselineFlow);
	});
	it('names the parent of every card that has one', async () => {
		const b = await board(new Repo(fixture, flaiAsk(fixture)), new Date('2026-09-01T12:00:00Z'));
		const [story, task] = b.columns['in-progress'];
		expect(story).toMatchObject({ id: 'S-004', parent: 'E-001', parent_title: 'Epic' });
		expect(task).toMatchObject({ id: 'T-003', parent: 'S-004', parent_title: 'Four' });
		const epic = b.columns.backlog.find((c) => c.id === 'E-001')!;
		expect(epic.parent).toBeUndefined();
		expect(epic.parent_title).toBeUndefined();
	});
});

describe.skipIf(!haveFlai)('writes through flai on a temp project', () => {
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

	it('performs a valid move as the designer and reports the new status', async () => {
		const { data } = await r.write<{ id: string; status: string }>('item.move', {
			id: 'T-003',
			to: 'done'
		});
		expect(data).toMatchObject({ id: 'T-003', status: 'done' });
		const file = await readFile(join(dir, 'wip/kanban/tasks/T-003-t3.md'), 'utf8');
		expect(file).toContain('status: done');
		// the fixture names no owner, so flai records the designer; the dashboard names nobody
		expect(file).toMatch(
			/- to: done\n\s+at: \d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z\n\s+by: designer/
		);
	});
	it('refuses an invalid move with the rule text as a 400, and an argument that is not one', async () => {
		await expect(r.write('item.move', { id: 'S-004', to: 'done' })).rejects.toMatchObject({
			status: 400,
			message: expect.stringContaining('cannot go from in-progress to done')
		});
		await expect(r.write('item.move', { id: 'S-004', to: 'cancelled' })).rejects.toMatchObject({
			status: 400,
			message: expect.stringContaining('needs --reason')
		});
		await expect(r.write('item.move', { id: '--help', to: 'ready' })).rejects.toMatchObject({
			status: 400,
			message: expect.stringContaining('not an item ID')
		});
	});
	it('gives each of many writes made at once its own answer, and keeps its record (I-0543)', async () => {
		// Each is a process that records its run in the one serve folder before it acts. When they
		// took no turns there, one could write over another's record, unseen, or fail to write its
		// own, and answer that the run could not be recorded instead of the rule.
		const refusal = () =>
			r.write('item.move', { id: 'S-004', to: 'done' }).then(
				() => 'moved',
				(e: { status?: number; message: string }) => `${e.status} ${e.message}`
			);
		const recorded = async () => {
			const file = join(dirname(process.env.FLAI_CONFIG!), 'serve', 'requests.json');
			return Object.keys(JSON.parse(await readFile(file, 'utf8'))).length;
		};
		const answers = [await refusal()];
		const before = await recorded();
		const writer = async () => {
			for (let i = 0; i < 8; i++) answers.push(await refusal());
		};
		await Promise.all(Array.from({ length: 8 }, writer));
		const refused = expect.stringMatching(/^400 .*cannot go from in-progress to done/);
		expect(answers).toEqual(answers.map(() => refused));
		expect((await recorded()) - before).toBe(8 * 8);
	}, 60_000);
	it('moves a story with no tasks to ready and in-progress, and is refused at review (ADR-0021)', async () => {
		const made = await shell<{ id: string }>(dir, [
			'story',
			'new',
			'No tasks yet',
			'--epic',
			'E-001'
		]);
		const stories = join(dir, 'wip/kanban/stories');
		const name = (await readdir(stories)).find((f) => f.startsWith(made.id + '-'))!;
		const path = join(stories, name);
		const body = await readFile(path, 'utf8');
		await writeFile(path, body.replace('- [ ]\n', '- [ ] works\n'));
		for (const to of ['ready', 'in-progress']) {
			const { data } = await r.write<{ status: string }>('item.move', { id: made.id, to });
			expect(data.status).toBe(to);
		}
		await expect(r.write('item.move', { id: made.id, to: 'review' })).rejects.toMatchObject({
			status: 400,
			message: expect.stringContaining('needs at least one task before it goes to review')
		});
	});
	it('places a story in the pull order, and the board reads the column in that order (S-0057)', async () => {
		const ids: string[] = [];
		for (const title of ['Order one', 'Order two', 'Order three'])
			ids.push((await shell<{ id: string }>(dir, ['story', 'new', title, '--epic', 'E-001'])).id);
		const [one, two, three] = ids;
		const backlog = async () =>
			(await board(new Repo(dir, flaiAsk(dir)))).columns.backlog
				.filter((c) => ids.includes(c.id))
				.map((c) => c.id);
		expect(await backlog()).toEqual([one, two, three]);
		const { data } = await r.write<{ status: string; sequence: string[] }>('item.order', {
			id: three,
			before: one
		});
		expect(data.status).toBe('backlog');
		expect(data.sequence.filter((id) => ids.includes(id))).toEqual([three, one, two]);
		expect(await backlog()).toEqual([three, one, two]);
		// an epic sharing the column keeps its place
		const column = (await board(new Repo(dir, flaiAsk(dir)))).columns.backlog;
		expect(column.findIndex((c) => c.id === 'E-001')).toBe(
			column.findIndex((c) => c.type !== 'story')
		);
		await expect(r.write('item.order', { id: three, before: 'S-004' })).rejects.toMatchObject({
			status: 400,
			message: expect.stringContaining('within one column')
		});
		await expect(r.write('item.order', { id: 'E-001', top: true })).rejects.toMatchObject({
			status: 400,
			message: expect.stringContaining('only stories are in the pull order')
		});
	});
	it("sets a column's WIP limit, and the board reads it (S-0167)", async () => {
		const { data } = await r.write<{ column: string; limit: number }>('board.limit', {
			column: 'in-progress',
			limit: 4
		});
		expect(data).toMatchObject({ column: 'in-progress', limit: 4 });
		expect((await board(new Repo(dir, flaiAsk(dir)))).wip_limits['in-progress']).toBe(4);
		expect(await readFile(join(dir, 'wip/kanban/board.md'), 'utf8')).toContain(
			'  in-progress: 4\n'
		);
		await expect(r.write('board.limit', { column: 'backlog', limit: 1 })).rejects.toMatchObject({
			status: 400,
			message: expect.stringContaining('has no WIP limit')
		});
		await expect(r.write('board.limit', { column: 'ready', limit: -1 })).rejects.toMatchObject({
			status: 400
		});
	});
	it('archives a closed item, and refuses an open one and none (S-0343)', async () => {
		await expect(r.write('board.archive', { ids: [] })).rejects.toMatchObject({ status: 400 });
		await expect(r.write('board.archive', { ids: ['S-004'] })).rejects.toMatchObject({
			message: expect.stringContaining('only done or cancelled items can be archived')
		});
		// T-003 is done since the first write of this suite
		const { data } = await r.write<{ archived: string[] }>('board.archive', { ids: ['T-003'] });
		expect(data.archived).toEqual(['T-003']);
		expect(await readdir(join(dir, 'wip/archive/kanban/tasks'))).toContain('T-003-t3.md');
		const columns = (await board(new Repo(dir, flaiAsk(dir)))).columns;
		expect(
			Object.values(columns)
				.flat()
				.map((c) => c.id)
		).not.toContain('T-003');
	});
	it('moves a story back a column (S-0167, ADR-0055)', async () => {
		const { data } = await r.write<{ id: string; status: string }>('item.move', {
			id: 'S-004',
			to: 'ready'
		});
		expect(data).toMatchObject({ id: 'S-004', status: 'ready' });
		const back = await r.write<{ status: string }>('item.move', { id: 'S-004', to: 'backlog' });
		expect(back.data.status).toBe('backlog');
	});
	it('is told what a clone behind its remote branch must run before it publishes (S-0195)', async () => {
		const { execFileSync } = await import('node:child_process');
		const base = await mkdtemp(join(tmpdir(), 'flaiover-behind-'));
		const git = (cwd: string, ...args: string[]) =>
			execFileSync('git', args, {
				cwd,
				env: {
					...process.env,
					GIT_AUTHOR_NAME: 't',
					GIT_AUTHOR_EMAIL: 't@t',
					GIT_COMMITTER_NAME: 't',
					GIT_COMMITTER_EMAIL: 't@t'
				}
			}).toString();
		try {
			const clone = join(base, 'clone');
			await cp(fixture, clone, { recursive: true });
			git(base, 'init', '-q', '--bare', '-b', 'main', 'origin.git');
			git(clone, 'init', '-q', '-b', 'main');
			git(clone, 'add', '-A');
			git(clone, 'commit', '-q', '-m', 'init');
			git(clone, 'remote', 'add', 'origin', join(base, 'origin.git'));
			git(clone, 'push', '-q', '-u', 'origin', 'main');
			// another clone publishes first: the remote branch moves on
			git(base, 'clone', '-q', 'origin.git', 'other');
			git(join(base, 'other'), 'commit', '-q', '--allow-empty', '-m', 'chore: elsewhere');
			git(join(base, 'other'), 'push', '-q', 'origin', 'main');
			const ask = () =>
				new Repo(clone, flaiAsk(clone)).run<{
					plans?: unknown[];
					remote?: {
						branch?: { upstream: string; head: string; fetched: boolean };
						fix: string;
					};
				}>('publish.preview');
			const before = (await ask()).data;
			expect(before.plans ?? []).toEqual([]);
			expect(before.remote?.branch).toMatchObject({ upstream: 'origin/main', fetched: false });
			expect(before.remote?.fix).toBe('git fetch origin && git merge origin/main');
			git(clone, 'fetch', '-q', 'origin');
			const fetched = (await ask()).data;
			expect(fetched.remote?.branch).toMatchObject({ upstream: 'origin/main', fetched: true });
			expect(fetched.remote?.fix).toBe('git merge origin/main');
		} finally {
			await rm(base, { recursive: true, force: true });
		}
	});
	it('is refused a publish while the operator has not enabled it, and told what enables it (S-0078)', async () => {
		// a configuration of its own: the refusal is journalled beside it, and that is not the operator's
		const was = process.env.FLAI_CONFIG;
		const host = await mkdtemp(join(tmpdir(), 'flaiover-host-'));
		process.env.FLAI_CONFIG = join(host, 'config.json');
		try {
			const info = await r.ask<{ host_actions: Record<string, boolean> }>('project.info');
			// every host action there is is named, and none is on: the list grows (settings in S-0105,
			// host in S-0106), so it is not pinned here (S-0108)
			expect(info.host_actions).toMatchObject({
				push: false,
				agent: false,
				dashboard: false,
				checks: false
			});
			expect(Object.values(info.host_actions).every((on) => on === false)).toBe(true);
			await expect(r.write('publish.run')).rejects.toMatchObject({
				status: 403,
				message: expect.stringContaining('flai serve enable push'),
				data: { action: 'push', enable: 'flai serve enable push' }
			});
			const journal = await readFile(join(host, 'serve', 'journal.jsonl'), 'utf8');
			expect(JSON.parse(journal.trim())).toMatchObject({
				action: 'push',
				method: 'publish.run',
				outcome: 'disabled'
			});
		} finally {
			if (was === undefined) delete process.env.FLAI_CONFIG;
			else process.env.FLAI_CONFIG = was;
			await rm(host, { recursive: true, force: true });
		}
	});
	it('blocks, unblocks, and logs to a stream', async () => {
		await r.write('item.block', { id: 'S-004', reason: 'waiting' });
		let file = await readFile(join(dir, 'wip/kanban/stories/S-004-four.md'), 'utf8');
		expect(file).toContain('reason: waiting');
		await r.write('item.unblock', { id: 'S-004' });
		file = await readFile(join(dir, 'wip/kanban/stories/S-004-four.md'), 'utf8');
		expect(file).toMatch(/until: \d{4}/);
		await r.write('stream.log', { id: 'S-004', entry: '--from the dashboard' });
		const narrative = await readFile(join(dir, 'wip/agents/S-004.md'), 'utf8');
		expect(narrative).toContain('--from the dashboard');
	});
	it('answers an open question in a narrative, moving it to Decisions (S-0090)', async () => {
		const path = join(dir, 'wip/agents/S-004.md');
		const before = await readFile(path, 'utf8');
		await writeFile(
			path,
			before.replace('## Open questions\n', '## Open questions\n- Which port should it use?\n')
		);
		await r.write('stream.answer', {
			id: 'S-004',
			question: 'Which port should it use?',
			answer: 'Nine.'
		});
		const after = await readFile(path, 'utf8');
		expect(after).not.toContain('- Which port should it use?\n');
		const decisions = after.slice(
			after.indexOf('## Decisions'),
			after.indexOf('## Open questions')
		);
		expect(decisions).toContain('Which port should it use?');
		expect(decisions).toContain('Nine.');
	});
	it('creates a story with a body in one step, and is refused by the check with nothing left (S-0059)', async () => {
		const { data: template } = await r.run<{ body: string }>('item.template', { type: 'story' });
		expect(template.body).toContain('## Goal');
		expect(template.body).not.toContain('---');
		const make = (title: string, body: string) =>
			r.write<{ item: { id: string; owner: string }; path: string }>('item.new', {
				type: 'story',
				title,
				nature: 'improvement',
				parent: 'E-001',
				body
			});
		const { data } = await make(
			'--json is a title here',
			'## Goal\nFrom the board.\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n'
		);
		expect(data.item.owner).toBe('designer');
		const file = await readFile(join(dir, data.path), 'utf8');
		expect(file).toContain(`# ${data.item.id} --json is a title here\n\n## Goal\nFrom the board.`);
		const before = await readdir(join(dir, 'wip/kanban/stories'));
		await expect(
			make(
				'Refused',
				'## Goal\nNo notes section, which flai check reports.\n\n## Acceptance criteria\n- [ ] x\n\n## Tasks\n'
			)
		).rejects.toMatchObject({ status: 422, data: { findings: expect.any(Array) } });
		expect(await readdir(join(dir, 'wip/kanban/stories'))).toEqual(before);
	});
	it('creates a story with no epic (S-0092)', async () => {
		const { data } = await r.write<{ item: { id: string; parent?: string }; path: string }>(
			'item.new',
			{
				type: 'story',
				title: 'Standalone work',
				nature: 'improvement',
				body: '## Goal\nNo epic needed.\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n'
			}
		);
		expect(data.item.parent ?? '').toBe('');
		const file = await readFile(join(dir, data.path), 'utf8');
		expect(file).not.toMatch(/parent: E-/);
	});
	it('reads what changes nothing without a request ID: a cancellation preview, a diff of nothing, stats', async () => {
		const { data } = await r.run<{ dry_run: boolean; cancelled: unknown[] }>('item.move.preview', {
			id: 'E-001'
		});
		expect(data.dry_run).toBe(true);
		expect(Array.isArray(data.cancelled)).toBe(true);
	});
});

// S-0085: an item's own words are changed by flai on the host, in one checked step.
describe.skipIf(!haveFlai)('editing an item through flai', () => {
	let dir: string;
	let r: Repo;
	type View = { title: string; body: string; hash: string; editable: boolean; parents: unknown[] };
	beforeAll(async () => {
		dir = await mkdtemp(join(tmpdir(), 'flaiover-edit-'));
		await cp(fixture, dir, { recursive: true });
		// ignored as a project made from the template ignores it: flai locks the items there (S-0479)
		await writeFile(join(dir, '.gitignore'), '.flai-cache/\n');
		r = new Repo(dir, flaiAsk(dir));
	});
	afterAll(async () => {
		await rm(dir, { recursive: true, force: true });
	});

	it('shows what an editor needs, retitles everywhere, and refuses a stale hash', async () => {
		const { data: v } = await r.run<View>('item.show', { id: 'S-004' });
		expect(v).toMatchObject({ title: 'Four', editable: true });
		expect(v.body).not.toMatch(/^# /);
		expect(v.hash).toMatch(/^[0-9a-f]{64}$/);
		expect(v.parents.length).toBeGreaterThan(0);

		const { data } = await r.write<{ changed: string[]; renamed_from?: string; path: string }>(
			'item.edit',
			{ id: 'S-004', hash: v.hash, title: 'Four, renamed', tags: ['dashboard'] }
		);
		expect(data.changed).toEqual(['title', 'tags']);
		expect(data.renamed_from).toBe('wip/kanban/stories/S-004-four.md');
		const file = await readFile(join(dir, data.path), 'utf8');
		expect(file).toContain('title: Four, renamed');
		expect(file).toContain('# S-004 Four, renamed');
		expect(file).toContain('tags: [dashboard]');

		// the hash is of the file as it was read: it no longer is
		await expect(
			r.write('item.edit', { id: 'S-004', hash: v.hash, title: 'Too late' })
		).rejects.toMatchObject({
			status: 409,
			data: { hash: expect.stringMatching(/^[0-9a-f]{64}$/) }
		});
	});

	it('is refused by the check with nothing changed, and by flai for what is not a value', async () => {
		const { data: v } = await r.run<View>('item.show', { id: 'S-004' });
		await expect(
			r.write('item.edit', { id: 'S-004', hash: v.hash, body: '## Goal\nNo criteria left.\n' })
		).rejects.toMatchObject({ status: 422, data: { findings: expect.any(Array) } });
		expect((await r.run<View>('item.show', { id: 'S-004' })).data.hash).toBe(v.hash);
		await expect(
			r.write('item.edit', { id: 'S-004', hash: v.hash, tags: ['--by=eve'] })
		).rejects.toMatchObject({ status: 400 });
		await expect(r.write('item.edit', { id: 'S-004', hash: v.hash })).rejects.toMatchObject({
			status: 400
		});
		// what flai itself refuses as not allowed is the caller's mistake too: 400, never 500
		const { data: epic } = await r.run<View>('item.show', { id: 'E-001' });
		await expect(
			r.write('item.edit', { id: 'E-001', hash: epic.hash, touches: ['flai'] })
		).rejects.toMatchObject({
			status: 400,
			message: expect.stringContaining('touches belong to stories and tasks')
		});
		await expect(
			r.write('item.edit', { id: 'S-004', hash: v.hash, parent: 'S-004' })
		).rejects.toMatchObject({ status: 400 });
		await expect(
			r.write('item.edit', { id: 'S-004', hash: v.hash, parent: 'E-999' })
		).rejects.toMatchObject({ status: 404 });
	});

	// S-0103: a story's agent is set when it is created, shown, replaced, and removed
	it("carries a story's agent through create, show, edit, and clear", async () => {
		const { data } = await r.write<{ item: { id: string }; path: string }>('item.new', {
			type: 'story',
			title: 'Worked by a named agent',
			nature: 'feature',
			agent: { harness: 'claude-code', model: 'claude-opus-5-5', config: { effort: 'high' } },
			body: '## Goal\nG.\n\n## Acceptance criteria\n- [ ] works\n\n## Tasks\n\n## Notes\n'
		});
		const created = await readFile(join(dir, data.path), 'utf8');
		expect(created).toContain(
			'agent:\n  harness: claude-code\n  model: claude-opus-5-5\n  config:\n    effort: high\n'
		);
		type Shown = View & { agent?: { model?: string; config?: Record<string, string> } };
		const { data: v } = await r.run<Shown>('item.show', { id: data.item.id });
		expect(v.agent).toEqual({
			harness: 'claude-code',
			model: 'claude-opus-5-5',
			config: { effort: 'high' }
		});

		const { data: edited } = await r.write<{ changed: string[] }>('item.edit', {
			id: data.item.id,
			hash: v.hash,
			agent: { model: 'claude-sonnet-5' }
		});
		expect(edited.changed).toEqual(['agent']);
		const { data: v2 } = await r.run<Shown>('item.show', { id: data.item.id });
		// the agent given replaces the story's whole agent
		expect(v2.agent).toEqual({ model: 'claude-sonnet-5' });

		await r.write('item.edit', { id: data.item.id, hash: v2.hash, agent: null });
		const { data: v3 } = await r.run<Shown>('item.show', { id: data.item.id });
		expect(v3.agent).toBeUndefined();
		expect(await readFile(join(dir, data.path), 'utf8')).not.toContain('agent:');

		// a harness that is not a name is refused before flai runs
		await expect(
			r.write('item.edit', { id: data.item.id, hash: v3.hash, agent: { harness: '--by=eve' } })
		).rejects.toMatchObject({ status: 400 });
	});
});

// S-0240: S-0231 was made from the dashboard with its goal's list indented one space, which
// markdownlint reports as MD007. With the project's markdownlint configuration in place, a new
// item and a saved document carrying that list are refused, naming the rule and each line.
describe.skipIf(!haveFlai)('the markdown lint through flai', () => {
	let dir: string;
	let r: Repo;
	type Refusal = { status: number; data: { findings: unknown[] } };
	// S-0231's file as it was made, kept beside the MD007 tests that agree with markdownlint-cli2
	const s0231 = resolve('../flai/internal/mdlint/testdata/cases/license-story.md');
	const refusal = (p: Promise<unknown>) =>
		p.then(
			() => expect.fail('want a refusal'),
			(e: Refusal) => e
		);
	// the 1-based lines of content that start with prefix
	const linesStarting = (content: string, prefix: string) =>
		content.split('\n').flatMap((l, i) => (l.startsWith(prefix) ? [i + 1] : []));
	const md007 = (path: string, lines: number[]) =>
		lines.map((line) => ({
			level: 'warning',
			rule: 'markdown.MD007',
			path,
			line,
			message: expect.stringContaining('[Expected: 0; Actual: 1]')
		}));
	beforeAll(async () => {
		dir = await mkdtemp(join(tmpdir(), 'flaiover-lint-'));
		await cp(fixture, dir, { recursive: true });
		await writeFile(join(dir, '.gitignore'), '.flai-cache/\n');
		await cp(resolve('../.markdownlint.yaml'), join(dir, '.markdownlint.yaml'));
		r = new Repo(dir, flaiAsk(dir));
	});
	afterAll(async () => {
		await rm(dir, { recursive: true, force: true });
	});

	it("refuses a new story with S-0231's body, naming MD007 on each line of the list", async () => {
		const file = await readFile(s0231, 'utf8');
		const body = file.slice(file.indexOf('## Goal'));
		const make = (b: string) =>
			r.write<{ path: string }>('item.new', {
				type: 'story',
				title: 'Author LICENSE.md file',
				nature: 'feature',
				parent: 'E-001',
				body: b
			});
		const before = await readdir(join(dir, 'wip/kanban/stories'));
		const e = await refusal(make(body));
		expect(e.status).toBe(422);
		expect(await readdir(join(dir, 'wip/kanban/stories'))).toEqual(before);

		// the same story with its list unindented is kept, its items on the lines the refusal named
		const { data } = await make(body.replaceAll('\n - ', '\n- '));
		const kept = await readFile(join(dir, data.path), 'utf8');
		const lines = linesStarting(kept, '- ').filter(
			(n) => !kept.split('\n')[n - 1].startsWith('- [')
		);
		expect(lines).toHaveLength(4);
		expect(e.data.findings).toEqual(md007(data.path, lines));
	});

	it("refuses a saved story whose goal is edited to S-0231's list, and leaves it as it was", async () => {
		const path = 'wip/kanban/stories/S-004-four.md';
		const file = await readFile(s0231, 'utf8');
		const goal = file.slice(file.indexOf('## Goal'), file.indexOf('## Acceptance criteria'));
		const { data: doc } = await r.run<{ content: string; hash: string }>('doc.show', { path });
		const content = doc.content.replace('## Goal\ng\n\n', goal);
		expect(content).not.toBe(doc.content);
		const e = await refusal(r.write('doc.save', { path, content, hash: doc.hash }));
		expect(e.status).toBe(422);
		expect(e.data.findings).toEqual(md007(path, linesStarting(content, ' - ')));
		expect(await readFile(join(dir, path), 'utf8')).toBe(doc.content);
	});
});

// S-0105: the host's settings, changed through the flai built from this tree, as flai serve runs
// it for the dashboard, against a configuration of the test's own.
describe.skipIf(!haveFlai)('host settings through flai', () => {
	let dir: string;
	let r: Repo;
	let cfgDir: string;
	const was = process.env.FLAI_CONFIG;
	type Settings = {
		here: boolean;
		everywhere: boolean;
		host: {
			actions: { name: string; here: boolean }[];
			default_agent?: { harness?: string; model?: string };
			agent: {
				name: string;
				command: string[];
				harnesses: Record<string, { program: string; args: string[] }>;
			};
			checks: { commands: { name: string; command: string[] }[]; timeout_minutes: number };
			import_roots: string[];
		};
	};
	beforeAll(async () => {
		dir = await mkdtemp(join(tmpdir(), 'flaiover-settings-'));
		cfgDir = await mkdtemp(join(tmpdir(), 'flaiover-settings-cfg-'));
		await cp(fixture, dir, { recursive: true });
		process.env.FLAI_CONFIG = join(cfgDir, 'config.json');
		r = new Repo(dir, flaiAsk(dir));
	});
	afterAll(async () => {
		if (was === undefined) delete process.env.FLAI_CONFIG;
		else process.env.FLAI_CONFIG = was;
		await rm(dir, { recursive: true, force: true });
		await rm(cfgDir, { recursive: true, force: true });
	});

	it('changes nothing until the shell turns settings on, then only what it allows', async () => {
		const get = () => r.ask<Settings>('settings.get');
		expect(await get()).toMatchObject({ here: false, everywhere: false });
		await expect(r.write('settings.action', { action: 'push', on: true })).rejects.toMatchObject({
			status: 403,
			message: expect.stringContaining('flai serve enable settings')
		});

		await shell(dir, ['serve', 'enable', 'settings']);
		await r.write('settings.action', { action: 'push', on: true });
		let s = await get();
		expect(s.here).toBe(true);
		expect(s.host.actions.find((a) => a.name === 'push')?.here).toBe(true);
		// settings itself is the shell's alone
		await expect(
			r.write('settings.action', { action: 'settings', on: false })
		).rejects.toMatchObject({ status: 400 });
		// the agent's settings are this project's with settings on here, and every
		// project's only with settings on for every project (ADR-0261)
		await expect(
			r.write('settings.agent', { name: 'builder', everywhere: true })
		).rejects.toMatchObject({
			status: 403,
			message: expect.stringContaining('--all-projects')
		});
		await r.write('settings.agent', { name: 'builder' });
		expect((await get()).host.agent).toMatchObject({ name: 'builder', name_from: 'project' });

		await r.write('settings.default_agent', {
			agent: { harness: 'claude-code', model: 'claude-haiku-4-5', config: { effort: 'low' } }
		});
		expect(await readFile(join(dir, 'system-flow.yaml'), 'utf8')).toContain(
			'agent:\n  harness: claude-code\n  model: claude-haiku-4-5\n  config:\n    effort: low\n'
		);

		await shell(dir, ['serve', 'enable', 'settings', '--all-projects']);
		const folder = await mkdtemp(join(tmpdir(), 'flaiover-import-'));
		await r.write('settings.agent', {
			name: 'builder',
			command: ['run-agent', 'work on {story}; echo $HOME']
		});
		await r.write('settings.harness', {
			name: 'claude-code',
			program: '/opt/claude',
			args: ['--permission-mode', 'bypassPermissions']
		});
		await r.write('settings.check', { name: 'unit', command: ['go', 'test', './...'] });
		await r.write('settings.checks_timeout', { minutes: 20 });
		await r.write('settings.import', { folder, add: true });
		s = await get();
		expect(s.everywhere).toBe(true);
		expect(s.host.agent).toMatchObject({
			name: 'builder',
			command: ['run-agent', 'work on {story}; echo $HOME']
		});
		expect(s.host.agent.harnesses['claude-code']).toMatchObject({
			program: '/opt/claude',
			args: ['--permission-mode', 'bypassPermissions']
		});
		expect(s.host.checks).toEqual({
			commands: [{ name: 'unit', command: ['go', 'test', './...'] }],
			timeout_minutes: 20
		});
		expect(s.host.import_roots).toContain(folder);
		expect(s.host.default_agent).toMatchObject({ model: 'claude-haiku-4-5' });

		await r.write('settings.harness', { name: 'claude-code', reset: true });
		await r.write('settings.check', { name: 'unit', command: null });
		await r.write('settings.import', { folder, add: false });
		s = await get();
		expect(s.host.agent.harnesses['claude-code'].program).toBe('claude');
		expect(s.host.checks.commands).toEqual([]);
		expect(s.host.import_roots).not.toContain(folder);
		await rm(folder, { recursive: true, force: true });
	}, 30000); // about twenty flai processes: 4.6 to 5.1 s on a loaded host, over the 5 s default (S-0116)
});

// S-0887, ADR-0341: a project's checks are its own. A check and a time limit written through one
// project change that project's entry on the host alone; another project on the same host keeps its
// own and its manifest's.
describe.skipIf(!haveFlai)("a project's own checks through flai", () => {
	let a: string;
	let b: string;
	let cfgDir: string;
	const was = process.env.FLAI_CONFIG;
	type Checks = { commands: { name: string; command: string[] }[]; timeout_minutes: number };
	type Settings = {
		host: {
			checks: Checks;
			checks_hostwide?: Checks;
			manifest_checks?: { name: string; command: string[] }[] | null;
			manifest_checks_timeout_minutes?: number;
			checks_applies?: Checks & { source: string; timeout_from: string };
		};
	};
	const get = (root: string) => new Repo(root, flaiAsk(root)).ask<Settings>('settings.get');
	const write = (root: string, method: string, params: Record<string, unknown>) =>
		new Repo(root, flaiAsk(root)).write(method, params);
	beforeAll(async () => {
		cfgDir = await mkdtemp(join(tmpdir(), 'flaiover-checks-cfg-'));
		process.env.FLAI_CONFIG = join(cfgDir, 'config.json');
		a = await mkdtemp(join(tmpdir(), 'flaiover-checks-a-'));
		b = await mkdtemp(join(tmpdir(), 'flaiover-checks-b-'));
		for (const dir of [a, b]) {
			await cp(fixture, dir, { recursive: true });
			// ignored as a project made from the template ignores it (D-0402)
			await writeFile(join(dir, '.gitignore'), '.flai-cache/\n');
		}
		// B's manifest names checks of its own, which its runs take while it sets none on the host
		const manifest = join(b, 'system-flow.yaml');
		await writeFile(
			manifest,
			(await readFile(manifest, 'utf8')) +
				'checks:\n  - name: unit\n    command: [make, test]\nchecks_timeout_minutes: 25\n'
		);
	});
	afterAll(async () => {
		if (was === undefined) delete process.env.FLAI_CONFIG;
		else process.env.FLAI_CONFIG = was;
		for (const dir of [a, b, cfgDir]) await rm(dir, { recursive: true, force: true });
	});

	it("writes the project's checks and time limit alone, and the other project keeps its own", async () => {
		await shell(a, ['serve', 'enable', 'settings', '--all-projects']);
		// B has a check and a time limit of its own before A changes anything
		await write(b, 'settings.check', { name: 'lint', command: ['make', 'lint'] });
		await write(b, 'settings.checks_timeout', { minutes: 10 });
		const bBefore = (await get(b)).host;

		await write(a, 'settings.check', { name: 'e2e', command: ['scripts/e2e.sh', '{story}'] });
		await write(a, 'settings.checks_timeout', { minutes: 30 });
		const sa = (await get(a)).host;
		expect(sa.checks).toEqual({
			commands: [{ name: 'e2e', command: ['scripts/e2e.sh', '{story}'] }],
			timeout_minutes: 30
		});
		expect(sa.checks_hostwide).toBeUndefined();
		expect(sa.checks_applies).toEqual({
			source: 'project',
			commands: [{ name: 'e2e', command: ['scripts/e2e.sh', '{story}'] }],
			timeout_minutes: 30,
			timeout_from: 'project'
		});

		// B is as it was: its own check and time limit, none of A's, beside its manifest's
		const sb = (await get(b)).host;
		expect({ checks: sb.checks, applies: sb.checks_applies }).toEqual({
			checks: bBefore.checks,
			applies: bBefore.checks_applies
		});
		expect(sb.checks).toEqual({
			commands: [{ name: 'lint', command: ['make', 'lint'] }],
			timeout_minutes: 10
		});
		expect(sb.manifest_checks).toEqual([{ name: 'unit', command: ['make', 'test'] }]);
		expect(sb.manifest_checks_timeout_minutes).toBe(25);
		expect(sb.checks_applies).toMatchObject({ source: 'project', timeout_from: 'project' });

		// clearing B's check alone leaves A's, and B's runs take its manifest's again
		await write(b, 'settings.check', { name: 'lint', command: null });
		const after = (await get(b)).host;
		expect(after.checks.commands).toEqual([]);
		expect(after.checks_applies).toEqual({
			source: 'manifest',
			commands: [{ name: 'unit', command: ['make', 'test'] }],
			timeout_minutes: 10,
			timeout_from: 'project'
		});
		expect((await get(a)).host.checks.commands).toEqual([
			{ name: 'e2e', command: ['scripts/e2e.sh', '{story}'] }
		]);
	}, 60000); // about a dozen flai processes, each reading the host configuration (D-0073)
});

describe('documents edited from the dashboard (S-0378)', () => {
	it("passes a story's ID through, leaves none out, and refuses anything else with 400", () => {
		expect(storyParam('S-0042')).toBe('S-0042');
		expect(storyParam('S-004')).toBe('S-004');
		for (const none of [undefined, null, '']) expect(storyParam(none)).toBeUndefined();
		for (const bad of ['T-0001', 'E-001', 'S-', 's-0042', 'S-1 --no-commit', '--help', 42, {}])
			expect(() => storyParam(bad)).toThrow(
				expect.objectContaining({ status: 400, message: expect.stringContaining('story must be') })
			);
	});
	it('answers a method the host flai does not offer with 501, a read or a write', async () => {
		const older = (async (method: string) => {
			throw new AgentError(502, `flai offers no method ${method}`, -32601);
		}) as unknown as Ask;
		const r = new Repo('/nowhere', older);
		await expect(r.docLint('design/x.md', '# X\n')).rejects.toMatchObject({
			status: 501,
			message: 'flai offers no method doc.lint'
		});
		await expect(r.write('doc.save', {})).rejects.toMatchObject({ status: 501 });
	});
});
