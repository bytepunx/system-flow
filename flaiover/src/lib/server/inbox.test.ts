import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { cp, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises';
import { existsSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { Repo, type Ask } from './repo';
import { flaiAsk, shell } from './testing';
import { activity } from './activity';
import { hrefFor, inbox } from './inbox';
import { defaultProjectKey, withProject } from './agent';

const fixture = resolve('../flai/internal/metrics/testdata/good');
const bin = process.env.FLAI_BIN ?? resolve('../bin/flai');

// How narratives are parsed is flai's now, and tested there (internal/hostapi); the dashboard adds
// the link each entry leads to.
describe('where an inbox entry leads', () => {
	it('sends a story in review to its review page, and an item to its page', () => {
		expect(hrefFor({ kind: 'review', item: 'S-0004' })).toBe('/review/S-0004');
		expect(hrefFor({ kind: 'blocked', item: 'T-0001' })).toBe('/items/T-0001');
		expect(hrefFor({ kind: 'overlap', item: 'S-0002' })).toBe('/items/S-0002');
	});

	// S-0173: nothing in the inbox leads to a document, where it could not be answered.
	it('sends an open question to its story page, opened on the question', () => {
		expect(
			hrefFor({
				kind: 'question',
				key: 'question:S-0001:abc',
				item: 'S-0001',
				path: 'wip/agents/S-0001.md'
			})
		).toBe('/items/S-0001?question=question%3AS-0001%3Aabc');
		// a narrative's path names its story when the item is missing
		expect(
			hrefFor({ kind: 'question', key: 'question:S-0001:abc', path: 'wip/agents/S-0001.md' })
		).toBe('/items/S-0001?question=question%3AS-0001%3Aabc');
	});

	it("sends a thread on an item's file or narrative to the item's page, opened on it", () => {
		for (const [path, item] of [
			['wip/kanban/stories/S-0001-a.md', 'S-0001'],
			['wip/kanban/tasks/T-0012-b.md', 'T-0012'],
			['wip/kanban/epics/E-0003-c.md', 'E-0003'],
			['wip/agents/S-0001.md', 'S-0001'],
			['wip/archive/agents/S-0009.md', 'S-0009'],
			['wip/archive/kanban/stories/S-0009-d.md', 'S-0009']
		])
			expect(hrefFor({ kind: 'thread', key: 'thread:TH-0007', path })).toBe(
				`/items/${item}?thread=TH-0007`
			);
	});

	it('sends a thread on any other document to the threads page, opened on it (TH-0041)', () => {
		for (const path of [
			'design/issues/I-0027-a.md',
			'design/system/overview.md',
			'wip/agents/index.md',
			'wip/kanban/board.md'
		])
			expect(hrefFor({ kind: 'thread', key: 'thread:TH-0017', path })).toBe(
				'/threads?thread=TH-0017'
			);
	});

	it('never leads to a document, whatever the entry', () => {
		const kinds = ['thread', 'question', 'review', 'blocked', 'overlap'] as const;
		const paths = [undefined, 'design/system/overview.md', 'wip/agents/S-0001.md'];
		for (const kind of kinds)
			for (const path of paths)
				for (const item of [undefined, 'S-0001'])
					expect(hrefFor({ kind, key: `${kind}:x`, item, path })).not.toMatch(/^\/docs\//);
	});

	it('sends a thread on a story to the story page, opened on that thread (S-0155)', () => {
		expect(
			hrefFor({
				kind: 'thread',
				key: 'thread:TH-0032',
				item: 'S-0149',
				path: 'wip/kanban/stories/S-0149-a.md'
			})
		).toBe('/items/S-0149?thread=TH-0032');
		expect(hrefFor({ kind: 'overlap' })).toBe('/board');
	});
});

// S-0878: a link from the inbox, or from the webhook that posts its entries, names the project the
// entry belongs to, so it opens there and not in whichever project the browser picked last.
describe('the project an inbox entry leads into', () => {
	it('names the project in the link, after any query the link has', () => {
		expect(hrefFor({ kind: 'blocked', item: 'T-0001' }, 'alpha')).toBe(
			'/items/T-0001?project=alpha'
		);
		expect(hrefFor({ kind: 'overlap' }, 'alpha')).toBe('/board?project=alpha');
		expect(
			hrefFor({ kind: 'question', key: 'question:S-0001:abc', item: 'S-0001' }, 'alpha beta')
		).toBe('/items/S-0001?question=question%3AS-0001%3Aabc&project=alpha%20beta');
		expect(hrefFor({ kind: 'thread', key: 'thread:TH-0017' }, 'alpha')).toBe(
			'/threads?thread=TH-0017&project=alpha'
		);
	});

	it('adds nothing without a project', () => {
		expect(hrefFor({ kind: 'review', item: 'S-0004' }, null)).toBe('/review/S-0004');
		expect(hrefFor({ kind: 'review', item: 'S-0004' })).toBe('/review/S-0004');
	});

	const entries = {
		total: 2,
		counts: { thread: 1, question: 0, review: 1, blocked: 0, overlap: 0 },
		notes: null,
		entries: [
			{ key: 'review:S-0004', kind: 'review', title: 'S-0004 in review', item: 'S-0004' },
			{ key: 'thread:TH-0017', kind: 'thread', title: 'A thread', path: 'wip/kanban/board.md' }
		]
	};
	const ask: Ask = async <T>(method: string) =>
		(method === 'threads.list' ? [] : structuredClone(entries)) as T;

	it("names the request's project in every entry's link", async () => {
		const box = await withProject('alpha', () => inbox(new Repo('/nowhere', ask)));
		expect(box.entries.map((e) => e.href)).toEqual([
			'/review/S-0004?project=alpha',
			'/threads?thread=TH-0017&project=alpha'
		]);
		const named = await inbox(new Repo('/nowhere', ask), 'beta');
		expect(named.entries[0].href).toBe('/review/S-0004?project=beta');
	});

	it('names none for a dashboard serving one project with no key', async () => {
		const box = await inbox(new Repo('/nowhere', ask));
		expect(box.entries.map((e) => e.href)).toEqual(['/review/S-0004', '/threads?thread=TH-0017']);
		const solo = await inbox(new Repo('/nowhere', ask), defaultProjectKey);
		expect(solo.entries[0].href).toBe('/review/S-0004');
	});
});

describe.skipIf(!existsSync(bin))('activity and inbox on a project', () => {
	let dir: string;
	let repo: Repo;
	beforeAll(async () => {
		dir = await mkdtemp(join(tmpdir(), 'flaiover-inbox-'));
		await cp(fixture, dir, { recursive: true });
		const manifest = join(dir, 'system-flow.yaml');
		await writeFile(
			manifest,
			(await readFile(manifest, 'utf8')).replace(/^owner:.*\n/m, '') + 'owner: alex\n'
		);
		// ticked, since no story goes to review with a criterion unticked (S-0969)
		const four = join(dir, 'wip/kanban/stories/S-004-four.md');
		await writeFile(four, (await readFile(four, 'utf8')).replace('- [ ] works', '- [x] works'));
		const narrative = join(dir, 'wip/agents/S-004.md');
		await writeFile(
			narrative,
			(await readFile(narrative, 'utf8'))
				.replace('## Open questions\n', '## Open questions\n- Which port should it use?\n')
				.replace(
					'Stream opened.\n',
					'Stream opened.\n\n### 2026-08-31T12:00:00Z\nT-003 half done.\n'
				)
		);
		process.env.PROJECT_DIR = dir;
		// a second story in progress that touches what S-004 touches, and a block
		await shell(dir, ['touches', 'S-004', 'flai/cmd']);
		const data = await shell<{ id: string }>(dir, [
			'story',
			'new',
			'Overlapping',
			'--epic',
			'E-001',
			'--touches',
			'flai/cmd/move.go'
		]);
		const file = join(dir, 'wip/kanban/stories');
		const { readdir } = await import('node:fs/promises');
		const name = (await readdir(file)).find((f) => f.startsWith(data.id + '-'))!;
		const body = await readFile(join(file, name), 'utf8');
		await writeFile(join(file, name), body.replace('- [ ]\n', '- [x] ok\n'));
		await shell(dir, ['move', data.id, 'ready', '--by', 'alex']);
		await shell(dir, ['move', data.id, 'in-progress', '--by', 'alex']);
		await shell(dir, ['block', 'T-003', '--reason', 'waiting on the designer']);
		repo = new Repo(dir, flaiAsk(dir));
	});
	afterAll(async () => {
		await repo?.close();
		await rm(dir, { recursive: true, force: true });
	});

	it('shows each stream with its agent, task in progress, blocked flag, and last log entry', async () => {
		const { streams } = await activity(repo, new Date('2026-09-01T12:00:00Z'));
		expect(streams).toHaveLength(1);
		expect(streams[0]).toMatchObject({
			stream: 'S-004',
			title: 'Four',
			agent: 'bot',
			status: 'in-progress',
			blocked: true,
			task: { id: 'T-003' },
			last_log: { at: '2026-08-31T12:00:00Z', text: 'T-003 half done.' },
			path: 'wip/agents/S-004.md'
		});
		expect(streams[0].age_seconds).toBe(26 * 3600);
	});

	it('lists what needs a human, each with a stable key and a link', async () => {
		const box = await inbox(repo);
		const byKind = (k: string) => box.entries.filter((e) => e.kind === k);
		expect(byKind('question')).toMatchObject([
			{
				title: 'Which port should it use?',
				href: expect.stringMatching(/^\/items\/S-004\?question=question%3AS-004%3A/)
			}
		]);
		expect(byKind('blocked')).toMatchObject([
			{
				title: expect.stringContaining('T-003'),
				detail: 'blocked: waiting on the designer',
				href: '/items/T-003'
			}
		]);
		expect(byKind('overlap')).toHaveLength(1);
		expect(byKind('overlap')[0].title).toContain('flai/cmd');
		expect(byKind('overlap')[0].href).toMatch(/^\/items\/S-/);
		expect(box.total).toBe(box.entries.length);
		expect(box.counts.question + box.counts.blocked + box.counts.overlap).toBeGreaterThanOrEqual(3);
		expect(box.notes).toEqual([]);
		// the same repository gives the same keys, so "new" means something
		repo.forget();
		expect((await inbox(repo)).entries.map((e) => e.key)).toEqual(box.entries.map((e) => e.key));
	});

	it('counts a thread only while the last word is not the designer’s', async () => {
		const threads = (await inbox(repo)).entries.filter((e) => e.kind === 'thread');
		const all = await repo.threads();
		const expected = all.filter(
			(t) => t.status !== 'resolved' && t.entries.at(-1) && t.entries.at(-1)!.author !== 'alex'
		);
		expect(threads.map((t) => t.key)).toEqual(expected.map((t) => `thread:${t.id}`));
	});

	// S-0089: an unresolved open question in a story's narrative refuses the
	// move to review, naming which question, rather than letting the story go
	// to review while the agent still cannot complete the work.
	it('refuses to move a story to review while its narrative has an open question', async () => {
		await expect(shell(dir, ['move', 'S-004', 'review', '--by', 'bot'])).rejects.toThrow(
			'Which port should it use?'
		);
	});

	it('lists a story in review with a link to its review page, and leaves out its answered question', async () => {
		await shell(dir, ['move', 'T-003', 'done', '--by', 'bot']).catch(() => undefined);
		await shell(dir, ['unblock', 'T-003']).catch(() => undefined);
		// Answer it (remove the bullet, as the convention has an agent do by
		// hand) before this move, the same as any story genuinely would.
		const narrative = join(dir, 'wip/agents/S-004.md');
		await writeFile(
			narrative,
			(await readFile(narrative, 'utf8')).replace('- Which port should it use?\n', '')
		);
		// and settle the thread on it, since no story goes to review with one
		// open (ADR-0410)
		await shell(dir, ['thread', 'resolve', 'TH-0001', '--by', 'alex', '--reason', 'Settled.']);
		await shell(dir, ['move', 'S-004', 'review', '--by', 'bot']);
		const fresh = new Repo(dir, flaiAsk(dir));
		const box = await inbox(fresh);
		await fresh.close();
		expect(box.entries.filter((e) => e.kind === 'review')).toMatchObject([
			{ key: 'review:S-004', href: '/review/S-004' }
		]);
		// S-004's own open question is answered and gone; a story in review
		// leaving one out regardless is flai's own guarantee (internal/workitem,
		// internal/hostapi), not retested here through the real binary.
		expect(box.entries.filter((e) => e.kind === 'question')).toEqual([]);
	});
});

// ADR-0090: a thread whose recommendation awaits the designer carries it, to confirm in place.
describe('a pending recommendation in the inbox', () => {
	const entry = {
		key: 'thread:TH-0009',
		kind: 'thread',
		title: 'Which port?',
		detail: 'orchestrator recommends an answer to confirm, on S-0042',
		item: 'S-0042',
		path: 'wip/kanban/stories/S-0042-a.md',
		at: '2026-10-01T09:00:00Z'
	};
	const asking = (entries: unknown[]): Ask => {
		const box = { total: entries.length, counts: { thread: entries.length }, entries, notes: [] };
		return async (method) => (method === 'threads.list' ? [] : box) as never;
	};

	it('carries its author, time, text without the source line, and source', async () => {
		const box = await inbox(
			new Repo(
				'/nowhere',
				asking([
					{
						...entry,
						pending_recommendation: {
							at: '2026-10-01T09:00:00Z',
							author: 'orchestrator',
							text: 'Use 8080.\n\nSource: design/system/overview.md § Ports',
							recommendation: true,
							source: { path: 'design/system/overview.md', heading: 'Ports' }
						}
					}
				])
			)
		);
		expect(box.entries[0]).toMatchObject({
			href: '/items/S-0042?thread=TH-0009',
			recommendation: {
				author: 'orchestrator',
				at: '2026-10-01T09:00:00Z',
				text: 'Use 8080.',
				source: { path: 'design/system/overview.md', heading: 'Ports' }
			}
		});
		expect(box.entries[0]).not.toHaveProperty('pending_recommendation');
	});

	it('is absent from a thread with none, and a recommendation without a source has none', async () => {
		const box = await inbox(
			new Repo(
				'/nowhere',
				asking([
					entry,
					{
						...entry,
						key: 'thread:TH-0010',
						pending_recommendation: { at: 'x', author: 'a', text: 'Yes.', source: null }
					}
				])
			)
		);
		expect(box.entries[0]).not.toHaveProperty('recommendation');
		expect(box.entries[1].recommendation).toEqual({ author: 'a', at: 'x', text: 'Yes.' });
	});
});

// ADR-0402 § 2, S-1032: a thread's entry carries the steps its newest entry with actions offers, so
// the inbox draws them as buttons, such as a send-back's Rebase and resolve.
describe('the actions a thread in the inbox carries', () => {
	const rebase = {
		method: 'accept.resolve',
		params: { id: 'S-0042' },
		label: 'Rebase and resolve',
		follow: { kind: 'resolve', story: 'S-0042' },
		enabled: true
	};
	const box = {
		total: 3,
		counts: { thread: 2, question: 0, review: 1, blocked: 0, overlap: 0 },
		notes: [],
		entries: [
			{ key: 'review:S-0041', kind: 'review', title: 'S-0041 in review', item: 'S-0041' },
			{
				key: 'thread:TH-0042',
				kind: 'thread',
				title: 'Sent back: the rebase of story/S-0042 onto main stopped on conflicts',
				item: 'S-0042'
			},
			{ key: 'thread:TH-0043', kind: 'thread', title: 'Which port?', item: 'S-0043' }
		]
	};
	const thread = (id: string, entries: unknown[]) => ({ id, title: id, entries });
	const asked: string[] = [];
	const asking =
		(threads: unknown, designer: unknown = box): Ask =>
		async (method) => {
			asked.push(method);
			return structuredClone(method === 'threads.list' ? threads : designer) as never;
		};

	it("gives a thread its newest entry's actions, read once for every thread", async () => {
		asked.length = 0;
		const got = await inbox(
			new Repo(
				'/nowhere',
				asking([
					thread('TH-0042', [
						{ at: '1', author: 'flai', text: 'Sent back.', actions: [rebase] },
						// a later reply by its agent leaves flai's step offered
						{ at: '2', author: 'agent-S-0042', text: 'Rebased and back in review.' }
					]),
					thread('TH-0043', [{ at: '1', author: 'agent-S-0043', text: 'Which port?' }])
				])
			)
		);
		expect(got.entries.map((e) => e.actions)).toEqual([undefined, [rebase], undefined]);
		expect(got.entries[2]).not.toHaveProperty('actions');
		expect(asked.filter((m) => m === 'threads.list')).toHaveLength(1);
	});

	it("takes flai's newest step when it wrote more than one, and none from an empty list", async () => {
		const older = { ...rebase, label: 'Rebase again' };
		const got = await inbox(
			new Repo(
				'/nowhere',
				asking([
					thread('TH-0042', [
						{ at: '1', author: 'flai', text: 'Sent back.', actions: [older] },
						{ at: '2', author: 'flai', text: 'Sent back again.', actions: [rebase] }
					]),
					thread('TH-0043', [{ at: '1', author: 'flai', text: 'Nothing to do.', actions: [] }])
				])
			)
		);
		expect(got.entries[1].actions).toEqual([rebase]);
		expect(got.entries[2]).not.toHaveProperty('actions');
	});

	it('reads no threads when no thread awaits the operator', async () => {
		asked.length = 0;
		const reviewOnly = { ...box, entries: [box.entries[0]] };
		const got = await inbox(new Repo('/nowhere', asking([], reviewOnly)));
		expect(got.entries).toHaveLength(1);
		expect(asked).not.toContain('threads.list');
	});
});
