import { describe, expect, it } from 'vitest';
import { resolve } from 'node:path';
import { existsSync } from 'node:fs';
import { NEEDS_FLAI } from '$lib/flaineed';
import { AgentError } from './agent';
import { Repo, RepoError, type Ask } from './repo';
import { flaiAsk } from './testing';

const fixture = resolve('../flai/internal/metrics/testdata/good');
const monorepo = resolve('..');

describe('Repo on the metrics fixture', () => {
	const r = new Repo(fixture, flaiAsk(fixture));
	it('reads the manifest', async () => {
		const m = await r.manifest();
		expect(m.name).toBe('good');
		expect(m.layout).toEqual({ design: 'design', docs: 'docs', wip: 'wip' });
	});
	it('lists items across kanban and archive, sorted, with derived fields', async () => {
		const items = await r.items({ archive: true });
		expect(items.map((i) => i.id)).toEqual([
			'E-001',
			'S-001',
			'S-002',
			'S-003',
			'S-004',
			'S-005',
			'T-001',
			'T-002',
			'T-003',
			'T-004'
		]);
		const s1 = items.find((i) => i.id === 'S-001')!;
		expect(s1.archived).toBe(true);
		expect(s1.transitions.at(-1)).toEqual({ to: 'done', at: '2026-08-03T12:00:00Z', by: 'alex' });
		expect(s1.blocked?.[0].until).toBe('2026-08-02T18:00:00Z');
		expect(s1.estimate).toBe('20h');
		for (const it of items) {
			const last = it.transitions.at(-1)?.to ?? 'backlog';
			expect(it.status, it.id).toBe(last);
		}
	});
	it('reads threads and finds them by path or item in any padding', async () => {
		const all = await r.threads();
		expect(all.map((t) => t.id)).toEqual(['TH-0001']);
		expect(all[0].entries).toHaveLength(2);
		expect(all[0].entries[1]).toMatchObject({ at: '2026-08-30T09:30:00Z', author: 'agent' });
		expect(all[0].entries[1].text).toContain('Ticked now');
		expect((await r.threadsFor('S-4')).map((t) => t.id)).toEqual(['TH-0001']);
		expect((await r.threadsFor('wip/kanban/stories/S-004-four.md')).map((t) => t.id)).toEqual([
			'TH-0001'
		]);
		expect(await r.threadsFor('S-0099')).toEqual([]);
	});
	it('returns an item with its children', async () => {
		const { item, children } = await r.itemById('E-001');
		expect(item.type).toBe('epic');
		expect(children.map((c) => c.id)).toEqual(['S-001', 'S-002', 'S-003', 'S-004', 'S-005']);
		await expect(r.itemById('S-999')).rejects.toBeInstanceOf(RepoError);
		expect((await r.itemById('e-1')).item.id).toBe('E-001');
		expect((await r.itemById('E-0001')).item.id).toBe('E-001');
		await expect(r.itemById('X-001')).rejects.toBeInstanceOf(RepoError);
	});
	it('lists the active items alone unless the archive is asked for, without bodies (S-0162)', async () => {
		const active = await r.items();
		const all = await r.items({ archive: true });
		expect(active.length).toBeGreaterThan(0);
		expect(active.every((i) => !i.archived)).toBe(true);
		expect(all.every((i) => i.body === '')).toBe(true);
		expect(await r.itemCount()).toEqual({
			active: active.length,
			archived: all.length - active.length
		});
		expect((await r.items({ type: 'epic', archive: true })).map((i) => i.id)).toEqual(['E-001']);
	});
	it('builds the documentation trees', async () => {
		const trees = await r.docsTree();
		expect(trees.map((t) => t.path)).toEqual(['design', 'docs', 'wip']);
		const design = trees[0];
		expect(design.children?.map((c) => c.name)).toContain('conventions');
		const conv = design.children!.find((c) => c.name === 'conventions')!;
		const git = conv.children!.find((c) => c.name === 'git.md')!;
		expect(git.title).toBe('Git');
	});
	it('serves one file and rejects escapes and non-markdown', async () => {
		const f = await r.docFile('design/conventions/git.md');
		expect(f.frontMatter?.order).toBe(20);
		expect(f.body).toContain('Commit at landing');
		await expect(r.docFile('../etc/passwd')).rejects.toMatchObject({ status: 400 });
		await expect(r.docFile('system-flow.yaml')).rejects.toMatchObject({ status: 400 });
		await expect(r.docFile('design/nope.md')).rejects.toMatchObject({ status: 404 });
	});
});

// A one-shot flai lists every item of the monorepo, archive included: under a second alone, but
// over vitest's 5 s default while other agents' tiers load the host (I-0269), as search.test.ts's is.
describe.skipIf(!existsSync(resolve(monorepo, 'system-flow.yaml')))(
	'Repo on the monorepo',
	{ timeout: 30000 },
	() => {
		it('reads every item with a consistent status', async () => {
			const r = new Repo(monorepo, flaiAsk(monorepo));
			const items = await r.items({ archive: true });
			expect(items.length).toBeGreaterThan(50);
			for (const it of items) {
				expect(it.status, it.path).toBe(it.transitions.at(-1)?.to ?? 'backlog');
			}
		});
	}
);

// S-0336: the conversations between stories, remembered until a document or an item changes.
describe('Repo.messages', () => {
	const conversation = {
		id: 'MS-0001',
		title: 'T-0001 changed paths S-0002 claims',
		from: 'S-0001',
		to: 'S-0002',
		about: ['docs/users/guide.md'],
		status: 'open',
		closed: false,
		closed_reason: '',
		awaiting: 'S-0002',
		participants: null,
		created: '2026-10-01T09:00:00Z',
		updated: '2026-10-01T09:00:00Z',
		path: 'wip/messages/MS-0001-t-0001.md',
		entries: [{ at: '2026-10-01T09:00:00Z', author: 'agent-S-0001', story: 'S-0001', text: 'x' }]
	};
	const scripted = () => {
		const asked: { method: string; params: Record<string, unknown> }[] = [];
		const ask = (async (method: string, params: Record<string, unknown> = {}) => {
			asked.push({ method, params });
			if (method === 'project.info')
				return { layout: { design: 'design', docs: 'docs', wip: 'wip' } };
			if (method === 'messages.list') return [conversation];
			throw new Error(`unscripted method ${method}`);
		}) as Ask;
		return { r: new Repo('/nowhere', ask), asked };
	};
	const lists = (asked: { method: string; params: Record<string, unknown> }[]) =>
		asked.filter((a) => a.method === 'messages.list').map((a) => a.params);

	it("asks for the project's conversations, closed ones included, with no participants as none", async () => {
		const { r, asked } = scripted();
		const got = await r.messages();
		expect(got).toEqual([{ ...conversation, participants: [] }]);
		expect(lists(asked)).toEqual([{ all: true }]);
	});

	it("asks for one story's conversations, each story's answer kept on its own", async () => {
		const { r, asked } = scripted();
		await r.messagesFor(' S-1 ');
		await r.messagesFor('S-1');
		await r.messagesFor('S-0002');
		await r.messages();
		expect(lists(asked)).toEqual([
			{ story: 'S-1', all: true },
			{ story: 'S-0002', all: true },
			{ all: true }
		]);
	});

	it('forgets them when a conversation or an item changes, and keeps them when an ADR does', async () => {
		const { r, asked } = scripted();
		const both = () => Promise.all([r.manifest(), r.messages(), r.messagesFor('S-0001')]);
		await both();
		asked.length = 0;
		r.changed('design/adrs/0052-x.md');
		await both();
		expect(lists(asked)).toEqual([]);
		r.changed('wip/messages/MS-0001-t-0001.md');
		await both();
		expect(lists(asked)).toEqual([{ all: true }, { story: 'S-0001', all: true }]);
		asked.length = 0;
		r.changed('wip/kanban/stories/S-0002-x.md');
		await both();
		expect(lists(asked)).toHaveLength(2);
	});
});

// S-1038: a host flai without a method answers what needs a newer flai as data, no shell command.
describe('Repo on a host flai without the method', () => {
	const ask = (async (method: string) => {
		throw new AgentError(502, `method not found: ${method}`, -32601);
	}) as Ask;
	const old = new Repo('/nowhere', ask);
	async function refusal(p: Promise<unknown>) {
		try {
			await p;
		} catch (e) {
			return e as RepoError;
		}
		throw new Error('it answered');
	}

	it('refuses a read with 501 and the need under needs_flai, the release named', async () => {
		const e = await refusal(old.mergeStatus('S-0001'));
		expect(e).toBeInstanceOf(RepoError);
		expect(e.status).toBe(501);
		const need = { what: "show S-0001's rebase merge", method: 'merge.status', release: '1.136.0' };
		expect(e.data).toEqual({ [NEEDS_FLAI]: need });
		expect(e.message).not.toContain('self-upgrade');
	});
	it('refuses a write the same way, with no release where none is named', async () => {
		const e = await refusal(old.klusterUp());
		expect(e.status).toBe(501);
		const need = { what: 'bring the kluster up', method: 'kluster.up' };
		expect(e.data).toEqual({ [NEEDS_FLAI]: need });
		expect(e.message).toBe(
			'This flai cannot bring the kluster up yet (method not found: kluster.up).'
		);
	});
	it('names the need of the design proposals', async () => {
		const proposals = await refusal(old.designProposals());
		expect(proposals.data).toMatchObject({
			[NEEDS_FLAI]: { what: 'list the design proposals', method: 'design.proposals' }
		});
	});
});
