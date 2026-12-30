import { afterAll, beforeEach, describe, expect, it } from 'vitest';
import { isHttpError, isRedirect } from '@sveltejs/kit';
import { AgentError } from '$lib/server/agent';
import { Repo, useRepo, type Ask, type DocNode } from '$lib/server/repo';
import { GET } from './+server';

// S-1048: /go/<id> sends an artifact ID to its page. The channel is scripted: what flai on the host
// would answer for adrs.list, issue.list, project.info, and docs.tree, or the error it fails with.
let asked: string[] = [];
let answers: Record<string, unknown> = {};
const channel = (async (method: string) => {
	asked.push(method);
	const answer = answers[method];
	if (answer instanceof AgentError) throw answer;
	return answer;
}) as Ask;

const file = (path: string): DocNode => ({
	name: path.split('/').pop() ?? path,
	path,
	kind: 'file'
});
const dir = (path: string, children: DocNode[]): DocNode => ({
	name: path.split('/').pop() ?? path,
	path,
	kind: 'dir',
	children
});

/** What GET threw for /go/<id> and the query: a redirect's status and location, or an error's. */
async function go(
	id: string,
	query = ''
): Promise<{ status: number; location?: string; message?: string }> {
	try {
		await GET({ params: { id }, url: new URL(`http://x/go/${id}${query}`) } as never);
	} catch (e) {
		if (isRedirect(e)) return { status: e.status, location: e.location };
		if (isHttpError(e)) return { status: e.status, message: e.body.message };
		throw e;
	}
	throw new Error(`GET /go/${id} neither redirected nor failed`);
}

describe('/go/[id]', () => {
	beforeEach(() => {
		asked = [];
		answers = {
			'adrs.list': [
				{ id: 'ADR-0017', path: 'design/adrs/0017-ids.md', file: '0017-ids.md', title: 'IDs' }
			],
			'issue.list': {
				data: [{ id: 'I-0037', path: '/repo/design/issues/I-0037-agent-name.md' }],
				warnings: []
			},
			'project.info': {
				version: 1,
				name: 'p',
				layout: { design: 'design', docs: 'docs', wip: 'wip' }
			},
			'docs.tree': [
				dir('design', [
					dir('design/digest', [
						file('design/digest/D-00012-a-longer-number.md'),
						file('design/digest/D-0001-path-filtered-workflow.md'),
						file('design/digest/README.md')
					])
				]),
				dir('docs', []),
				dir('wip', [])
			]
		};
		// a Repo of its own per test, so that no answer is remembered from the last
		useRepo(new Repo('/nowhere', channel));
	});
	afterAll(() => useRepo(null));

	it('redirects an ADR, an issue, and a digest entry to its document', async () => {
		expect(await go('ADR-0017')).toEqual({
			status: 307,
			location: '/docs/design/adrs/0017-ids.md'
		});
		expect(await go('I-0037')).toEqual({
			status: 307,
			location: '/docs/design/issues/I-0037-agent-name.md'
		});
		expect(await go('D-0001')).toEqual({
			status: 307,
			location: '/docs/design/digest/D-0001-path-filtered-workflow.md'
		});
	});

	it('matches a digest number exactly, never one it is the prefix of', async () => {
		expect((await go('D-00012')).location).toBe('/docs/design/digest/D-00012-a-longer-number.md');
		answers['docs.tree'] = [
			dir('design', [dir('design/digest', [file('design/digest/D-00012-a-longer-number.md')])])
		];
		useRepo(new Repo('/nowhere', channel));
		const r = await go('D-0001');
		expect(r.status).toBe(404);
		expect(r.message).toContain('D-0001');
	});

	it('finds the digest under the design folder the layout names', async () => {
		answers['project.info'] = {
			version: 1,
			name: 'p',
			layout: { design: 'spec', docs: 'docs', wip: 'wip' }
		};
		answers['docs.tree'] = [
			dir('spec', [dir('spec/digest', [file('spec/digest/D-0001-path-filtered-workflow.md')])])
		];
		expect((await go('D-0001')).location).toBe(
			'/docs/spec/digest/D-0001-path-filtered-workflow.md'
		);
	});

	it('redirects an epic, a story, a task, a thread, and a conversation to its own page, asking flai nothing', async () => {
		expect(await go('E-0045')).toEqual({ status: 307, location: '/items/E-0045' });
		expect(await go('S-1048')).toEqual({ status: 307, location: '/items/S-1048' });
		expect((await go('T-4457')).location).toBe('/items/T-4457');
		expect((await go('TH-1595')).location).toBe('/threads?thread=TH-1595');
		expect((await go('MS-0001')).location).toBe('/messages#MS-0001');
		expect(asked).toEqual([]);
	});

	it('keeps ?project= on the redirect, before a conversation’s hash', async () => {
		expect((await go('ADR-0017', '?project=other')).location).toBe(
			'/docs/design/adrs/0017-ids.md?project=other'
		);
		expect((await go('S-1048', '?project=other')).location).toBe('/items/S-1048?project=other');
		expect((await go('TH-1595', '?project=other')).location).toBe(
			'/threads?thread=TH-1595&project=other'
		);
		expect((await go('MS-0001', '?project=other')).location).toBe(
			'/messages?project=other#MS-0001'
		);
	});

	it('answers 404 naming an ID nothing matches', async () => {
		for (const id of ['ADR-0999', 'I-0999', 'D-0999']) {
			const r = await go(id);
			expect(r.status, id).toBe(404);
			expect(r.message, id).toContain(id);
		}
		// an issue only an open story's branch holds is not listed until the story is accepted
		expect((await go('I-0999')).message).toContain('accepted');
	});

	it('answers 404 naming a string that is not an artifact ID, asking flai nothing', async () => {
		for (const id of ['S-12', 'XS-1234', 'story', 'S-1048-title']) {
			const r = await go(id);
			expect(r.status, id).toBe(404);
			expect(r.message, id).toContain(`"${id}"`);
		}
		expect(asked).toEqual([]);
	});

	it('answers a failed host read with its own status and message, not 404', async () => {
		const none = 'no host flai is connected; run flai dashboard in the project';
		answers['adrs.list'] = new AgentError(503, none);
		expect(await go('ADR-0017')).toEqual({ status: 503, message: none });
		const late = 'the host flai did not answer issue.list in time';
		answers['issue.list'] = new AgentError(504, late);
		expect(await go('I-0037')).toEqual({ status: 504, message: late });
		answers['docs.tree'] = new AgentError(503, none);
		expect(await go('D-0001')).toEqual({ status: 503, message: none });
	});
});
