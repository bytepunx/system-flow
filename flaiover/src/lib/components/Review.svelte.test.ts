import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import Review from './Review.svelte';
import type { Flow } from '$lib/lanes';
import { addedStateFlow, baselineFlow, testingFlow } from '$lib/lanes.fixture';
import { GATHER_MS, RETRY_MS } from '$lib/events';
import { localTime } from '$lib/localtime';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
const openEditor = vi.fn();
vi.mock('$lib/editor.svelte', () => ({
	openEditor: (...args: unknown[]) => openEditor(...args)
}));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace('[...path]', params.path ?? '').replace('[id]', params.id ?? '')
}));

const settle = async () => {
	for (let i = 0; i < 8; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const json = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: String(status),
	body: null,
	json: async () => body,
	text: async () => JSON.stringify(body)
});
const ndjson = (lines: unknown[]) => ({
	ok: true,
	status: 200,
	statusText: 'OK',
	body: null,
	json: async () => ({}),
	text: async () => lines.map((l) => JSON.stringify(l)).join('\n')
});

const STORY = {
	id: 'S-0041',
	type: 'story',
	title: 'Review and acceptance',
	status: 'review',
	path: 'wip/kanban/stories/S-0041-x.md',
	body: '# S-0041\n\n## Acceptance criteria\n- [x] A review page\n- [ ] Accept as the designer\n\n## Notes\n'
};
const NARRATIVE =
	'# S-0041\n\n## Current state\nAll tasks done.\n\n## Next steps\n1. Accept.\n\n## Decisions\n';
const DIFF = {
	branch: 'story/S-0041',
	base: 'abc1234',
	commits: 1,
	additions: 2,
	deletions: 1,
	truncated: false,
	files: [
		{
			path: 'docs/a.md',
			status: 'modified',
			additions: 2,
			deletions: 1,
			binary: false,
			truncated: false,
			patch: '@@ -1,2 +1,3 @@\n one\n-two\n+2\n+three'
		}
	]
};

function backend(over: {
	item?: Record<string, unknown>;
	/** The story's tasks; none when absent. */
	children?: { id: string }[];
	/** The board's lanes and moves, GET /api/board; the baseline's when absent. */
	flow?: Flow;
	/** The acceptance preview, or a function giving it afresh on each read. */
	preview?: unknown;
	/** The whole answer to a read of the preview, in place of preview, such as a refusal. */
	acceptance?: () => unknown;
	/** A tick or a waiver, POST /api/items/[id]/criteria, given its body. */
	criteria?: (body: Record<string, unknown>) => unknown;
	accept?: () => unknown;
	/** Rebase and resolve, POST /api/items/[id]/resolve (ADR-0302). */
	resolve?: () => unknown;
	/** The story's last job, GET /api/items/[id]/resolve, resolve.status (S-0804), afresh on each read. */
	resolveStatus?: () => unknown;
	/** A log on the host, GET /api/log?path=&offset=, log.read. */
	log?: (path: string, offset: number) => unknown;
	diff?: () => unknown;
	checksStatuses?: unknown[];
	checksRun?: () => unknown;
	checksCancel?: () => unknown;
	checksTail?: () => unknown;
	narrative?: string;
	agent?: () => unknown;
	issues?: unknown[];
	ownIssues?: unknown[];
	issueStory?: (id: string) => unknown;
	verify?: () => unknown;
	/** The story's worktree catalogue, GET /api/components?story=. */
	components?: () => unknown;
	/** The story's pull request as flai serve kept it, GET /api/items/[id]/forge. */
	forge?: () => unknown;
	/** The merge queue and whether its host action is on, GET /api/queue, afresh on each read. */
	queue?: () => unknown;
	/** An enqueue (POST) or a dequeue (DELETE), /api/items/[id]/queue. */
	queueWrite?: (method: string) => unknown;
	/** The validating lane board.get carries beside the board (S-1013); none when absent. */
	lane?: unknown;
	/** The story's rebase merge, GET /api/merge/[id] (S-1028), afresh on each read; 501 when absent. */
	merge?: () => unknown;
	/** The open threads on an item, GET /api/threads?on=, given the item; none when absent. */
	threads?: (on: string) => unknown;
	/** A reply or a resolve on a thread, POST /api/threads/[id]/(reply|resolve). */
	threadWrite?: () => unknown;
	/** An action a button runs, POST /api/actions, given its body (ADR-0402). */
	actions?: (body: Record<string, unknown>) => unknown;
	/** Whether the settings host action is on, GET /api/settings's here; off when absent. */
	settings?: boolean;
}) {
	let statusIdx = 0;
	api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
		const made = /^\/api\/issues\/([^/]+)\/story$/.exec(url);
		if (made && init?.method === 'POST')
			return over.issueStory
				? over.issueStory(made[1])
				: json({ id: 'S-0099', title: 'x', issue: made[1], committed: true });
		if (/^\/api\/threads\/[^/?]+\/(reply|resolve)$/.test(url) && init?.method === 'POST')
			return over.threadWrite ? over.threadWrite() : json({});
		if (url === '/api/settings') return json({ here: over.settings === true });
		if (url === '/api/host') return json({ host_enabled: true });
		if (url === '/api/queue')
			return over.queue ? over.queue() : json({ enabled: false, queue: null });
		if (url.endsWith('/queue') && (init?.method === 'POST' || init?.method === 'DELETE'))
			return over.queueWrite ? over.queueWrite(init.method) : json({});
		if (url.startsWith('/api/issues?story=')) return json(over.ownIssues ?? []);
		if (url === '/api/issues') return json(over.issues ?? []);
		if (url.includes('/checks/tail'))
			return over.checksTail
				? over.checksTail()
				: ndjson([{ event: 'done', offset: 0, running: false }]);
		if (url.endsWith('/checks') && init?.method === 'POST') {
			const body = JSON.parse(init.body ?? '{}') as { action?: string };
			if (body.action === 'run')
				return over.checksRun ? over.checksRun() : json({ story: 'S-0041', running: false });
			return over.checksCancel ? over.checksCancel() : json({ story: 'S-0041', running: false });
		}
		if (url.endsWith('/checks')) {
			const list = over.checksStatuses ?? [
				{ story: 'S-0041', running: false, checks_enabled: false }
			];
			const v = list[Math.min(statusIdx, list.length - 1)];
			statusIdx++;
			return json(v);
		}
		if (url.startsWith('/api/components?story='))
			return over.components ? over.components() : json({ error: 'no components' }, 502);
		if (url.endsWith('/verify')) return over.verify ? over.verify() : json({ report: null });
		if (url.endsWith('/forge'))
			return over.forge ? over.forge() : json({ story: 'S-0041', pull_request: null });
		if (url.endsWith('/accept'))
			return over.accept ? over.accept() : ndjson([{ event: 'done', result: {} }]);
		if (url.endsWith('/move') && init?.method === 'POST') return json({});
		if (url.endsWith('/resolve') && init?.method === 'POST')
			return over.resolve ? over.resolve() : json({ error: 'no resolve' }, 500);
		if (url.endsWith('/resolve'))
			return over.resolveStatus ? over.resolveStatus() : json({ id: 'S-0041' });
		if (url.startsWith('/api/log?')) {
			const q = new URLSearchParams(url.slice('/api/log?'.length));
			const [path, offset] = [q.get('path') ?? '', Number(q.get('offset'))];
			return over.log
				? over.log(path, offset)
				: json({ path, exists: false, offset, next: offset, size: 0, text: '' });
		}
		if (url === '/api/threads' && init?.method === 'POST') return json({ id: 'TH-0001' });
		if (url.endsWith('/diff')) return over.diff ? over.diff() : json(DIFF);
		if (url.endsWith('/agent') && init?.method === 'POST')
			return over.agent ? over.agent() : json({ error: 'no agent' }, 400);
		if (url.endsWith('/edit'))
			return json({ hash: 'h1', body: (over.item ?? STORY).body as string });
		if (url.endsWith('/criteria') && init?.method === 'POST')
			return over.criteria ? over.criteria(JSON.parse(init.body ?? '{}')) : json({});
		if (url.endsWith('/acceptance') && over.acceptance) return over.acceptance();
		if (url.endsWith('/acceptance'))
			return json(
				(typeof over.preview === 'function' ? over.preview() : over.preview) ?? {
					branch: 'story/S-0041',
					plan: {
						level: 'minor',
						commits: ['a'],
						steps: [
							{
								component: { name: 'flaiover' },
								delivered: true,
								level: 'minor',
								from: '0.12.1',
								to: '0.13.0',
								files: ['x']
							}
						]
					}
				}
			);
		if (url.startsWith('/api/board'))
			return json({
				writable: true,
				...(over.flow ?? baselineFlow),
				...(over.lane ? { lane: over.lane } : {})
			});
		if (url.startsWith('/api/docs/file')) return json({ body: over.narrative ?? NARRATIVE });
		if (url === '/api/actions' && init?.method === 'POST')
			return over.actions
				? over.actions(JSON.parse(init.body ?? '{}'))
				: json({ error: 'no actions' }, 500);
		if (url.startsWith('/api/threads'))
			return over.threads
				? over.threads(new URLSearchParams(url.split('?')[1] ?? '').get('on') ?? '')
				: json([]);
		if (url.startsWith('/api/merge/'))
			return over.merge ? over.merge() : json({ error: 'flai is older than merge.status' }, 501);
		if (url.startsWith('/api/items/'))
			return json({ item: over.item ?? STORY, children: over.children ?? [] });
		return json({});
	});
}
const button = (label: string) =>
	[...document.querySelectorAll('button')].find((b) =>
		(b.textContent ?? '').trim().startsWith(label)
	)!;
const calls = (suffix: string) =>
	api.mock.calls.filter(
		(c) => String(c[0]).endsWith(suffix) && (c[1] as { method?: string })?.method === 'POST'
	);

describe('Review', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		openEditor.mockReset();
		document.body.innerHTML = '';
		localStorage.clear();
	});

	it('puts criteria, narrative, diff, and the release plan on one page', async () => {
		backend({});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		const text = document.body.textContent ?? '';
		expect(text).toContain('1 of 2 checked');
		expect(text).toContain('not checked: Accept as the designer');
		expect(text).toContain('All tasks done.');
		expect(text).toContain('Accept.');
		expect(text).toContain('story/S-0041');
		expect(text).toContain('docs/a.md');
		expect(text).toContain('0.12.1 → 0.13.0');
		// ADR-0067: accepting pushes nothing, and the page names no push command
		const local = document.querySelector('[data-testid="accept-stays-local"]')!.textContent!;
		expect(local.replace(/\s+/g, ' ')).toContain(
			'stays local until it is published, from Publish on the board.'
		);
		expect(local).not.toContain('flai release');
		expect(
			document.querySelector('[data-testid="accept-stays-local"] a')?.getAttribute('href')
		).toBe('/board');
		expect(text).not.toContain('flai push');
		// hunks on demand, with + and - kept
		expect(text).not.toContain('+three');
		[...document.querySelectorAll('button')]
			.find((b) => b.textContent?.includes('docs/a.md'))!
			.click();
		flushSync();
		expect(document.body.textContent).toContain('+three');
		expect(document.body.textContent).toContain('-two');
	});

	it('shows each unticked criterion waived or not, beside it (S-0969)', async () => {
		backend({
			item: {
				...STORY,
				waivers: [
					{
						criterion: 'Accept as the designer',
						reason: 'needs the host',
						by: 'alex',
						at: '2026-12-15T20:00:00Z'
					}
				]
			}
		});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		const shown = [...document.querySelectorAll('#review-criteria li')];
		expect(shown).toHaveLength(2);
		expect(shown[0].querySelector('[data-testid="criterion-waiver"]')).toBeNull();
		expect(shown[1].textContent).toContain('Waived by alex on');
		expect(shown[1].textContent).toContain('needs the host');
		// apart from one neither ticked nor waived, by its mark, its words, and the count (ADR-0406)
		expect(shown[1].querySelector('[aria-hidden]')!.className).toBe('text-warn');
		expect(shown[1].querySelector('.sr-only')!.textContent).toBe('not checked, waived: ');
		expect(document.querySelector('#review-criteria h2')!.textContent).toContain(
			'1 of 2 checked, 1 waived'
		);
	});

	// ADR-0406: a waived criterion holds no acceptance, and the page follows its own waivers
	describe('a waiver given or ended on the page (S-1070)', () => {
		const RULE = 'S-0041 has unchecked acceptance criteria';
		const BRANCH = { branch: 'story/S-0041' };
		const texts = ['Accept as the designer', 'Is quick'];
		/** A flai that keeps the waivers posted to it, and holds the acceptance on what is left. */
		const waiving = (waived: string[], unticked = texts.slice(0, 1)) => {
			const kept = [...waived];
			const body = `# S-0041\n\n## Acceptance criteria\n- [x] A review page\n${unticked.map((t) => `- [ ] ${t}\n`).join('')}`;
			return {
				kept,
				get item() {
					const by = { reason: 'needs the host', by: 'alex', at: '2026-12-15T20:00:00Z' };
					return { ...STORY, body, waivers: kept.map((criterion) => ({ criterion, ...by })) };
				},
				preview: (): Record<string, unknown> =>
					unticked.every((t) => kept.includes(t)) ? BRANCH : { ...BRANCH, blockers: [RULE] },
				criteria: (b: Record<string, unknown>): unknown => {
					for (const n of (b.waive as number[]) ?? [])
						if (!kept.includes(unticked[n - 2])) kept.push(unticked[n - 2]);
					for (const n of (b.unwaive as number[]) ?? [])
						kept.splice(kept.indexOf(unticked[n - 2]), 1);
					return json({});
				}
			};
		};
		const open = async (over: Parameters<typeof backend>[0]) => {
			backend(over);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
		};
		const waive = async () => {
			button('Waive…').click();
			flushSync();
			const input = document.querySelector<HTMLInputElement>('[data-testid="waiver-reason"]')!;
			input.value = 'needs the host';
			input.dispatchEvent(new Event('input', { bubbles: true }));
			flushSync();
			button('Waive').click();
			await settle();
		};
		const accept = () =>
			document.querySelector<HTMLButtonElement>('[data-testid="accept-button"]')!;
		const reads = (suffix: string) =>
			api.mock.calls.filter((a) => String(a[0]).endsWith(suffix) && !a[1]).length;
		const acceptance = () => document.querySelector('[data-testid="review-accept"]')!.textContent;

		it('turns Accept on with a waiver, and off as it ends', async () => {
			await open(waiving([]));
			expect(accept().disabled).toBe(true);
			expect(acceptance()).toContain(RULE);
			const queue = reads('/api/queue');

			await waive();
			expect(accept().disabled).toBe(false);
			expect(acceptance()).not.toContain(RULE);
			expect(document.body.textContent).toContain('1 of 2 checked, 1 waived');
			expect(reads('/api/queue')).toBe(queue + 1);

			button('End waiver').click();
			await settle();
			expect(accept().disabled).toBe(true);
			expect(acceptance()).toContain(RULE);
			expect(document.body.textContent).not.toContain('1 waived');
		});

		it('keeps Accept off while another criterion is neither ticked nor waived', async () => {
			await open(waiving([], texts));
			await waive();
			expect(document.body.textContent).toContain('1 of 3 checked, 1 waived');
			expect(document.body.textContent).toContain('Neither ticked nor waived.');
			expect(accept().disabled).toBe(true);
		});

		it('changes nothing for a refused waiver but its message', async () => {
			await open({
				...waiving([]),
				criteria: () => json({ error: 'S-0041 is archived' }, 422)
			});
			const [before, previews] = [acceptance(), reads('/acceptance')];
			await waive();
			expect(document.querySelector('#review-criteria [role="alert"]')!.textContent).toBe(
				'refused: S-0041 is archived'
			);
			expect(acceptance()).toBe(before);
			expect(accept().disabled).toBe(true);
			expect(document.body.textContent).toContain('1 of 2 checked');
			expect(document.body.textContent).toContain('Neither ticked nor waived.');
			expect(reads('/acceptance')).toBe(previews);
		});

		it('reads the preview again when a refusal finds the waiver ended elsewhere', async () => {
			const flai = waiving(texts.slice(0, 1));
			backend(flai);
			flai.criteria = () => {
				flai.kept.length = 0;
				return json({ error: 'criterion 2 has no waiver' }, 422);
			};
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(accept().disabled).toBe(false);
			button('End waiver').click();
			await settle();
			expect(accept().disabled).toBe(true);
			expect(acceptance()).toContain(RULE);
		});

		it('shows the error of a preview it cannot read again, with Accept off until one is', async () => {
			let down = false;
			const flai = waiving(texts.slice(0, 1));
			backend({
				get item() {
					return flai.item;
				},
				criteria: flai.criteria,
				acceptance: () => (down ? json({ error: 'flai went away' }, 502) : json(flai.preview()))
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(accept().disabled).toBe(false);
			down = true;
			button('End waiver').click();
			await settle();
			expect(acceptance()).toContain('flai went away');
			expect(accept().disabled).toBe(true);
			down = false;
			await waive();
			expect(acceptance()).not.toContain('flai went away');
			expect(accept().disabled).toBe(false);
		});

		it('says so when it cannot read the story after a waiver, until it can', async () => {
			let [breaks, down] = [true, false];
			const flai = waiving([]);
			backend({
				get item() {
					if (down) throw new Error('flai went away');
					return flai.item;
				},
				criteria: (b) => {
					down = breaks;
					return flai.criteria(b);
				},
				acceptance: () => json(flai.preview())
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const failed = () => document.querySelector('[data-testid="follow-error"]');
			expect(failed()).toBeNull();
			await waive();
			expect(failed()!.textContent).toContain('S-0041 could not be read again: flai went away.');
			// the story as last read, and Accept as flai's own preview says
			expect(document.body.textContent).toContain('Neither ticked nor waived.');
			expect(accept().disabled).toBe(false);

			breaks = down = false;
			await waive();
			expect(failed()).toBeNull();
			expect(document.body.textContent).toContain('1 of 2 checked, 1 waived');
		});

		it('keeps Accept off while the preview is read again, and passes over an older answer', async () => {
			const answers: ((p: unknown) => void)[] = [];
			let held = false;
			const flai = waiving(texts.slice(0, 1));
			backend({
				get item() {
					return flai.item;
				},
				criteria: flai.criteria,
				acceptance: () =>
					held ? new Promise((r) => answers.push((p) => r(json(p)))) : json(flai.preview())
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(accept().disabled).toBe(false);
			held = true;
			button('End waiver').click();
			await settle();
			expect(accept().disabled).toBe(true);
			await waive();
			button('End waiver').click();
			await settle();
			expect(answers).toHaveLength(3);
			// the waiver's own answer, late: the read after it says what holds now
			answers[1](BRANCH);
			await settle();
			expect(accept().disabled).toBe(true);
			answers[2]({ ...BRANCH, blockers: [RULE] });
			await settle();
			answers[0](BRANCH);
			await settle();
			expect(accept().disabled).toBe(true);
			expect(acceptance()).toContain(RULE);
		});
	});

	it('shows under a ticked criterion the evidence its agent gave, and none for the operator’s tick (S-1064)', async () => {
		const body =
			'# S-0041\n\n## Acceptance criteria\n- [x] A review page\n- [x] Ticked by the operator\n- [x] Met by a step\n- [ ] Accept as the designer\n\n## Notes\n';
		const by = { by: 'S-0041', at: '2026-12-28T20:00:00Z' };
		backend({
			item: {
				...STORY,
				body,
				evidence: [
					{
						criterion: 'A review page',
						commit: 'abcdef0123456789abcdef0123456789abcdef01',
						files: ['flaiover/src/lib/review.ts', 'flaiover/src/lib/components/Review.svelte'],
						test: 'vitest review.test.ts',
						...by
					},
					{ criterion: 'Met by a step', commit: '', files: null, test: '', task: 'T-0042', ...by },
					{ criterion: 'Accept as the designer', commit: 'abc', files: [], test: 'x', ...by }
				]
			}
		});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		const shown = [...document.querySelectorAll('#review-criteria > ul > li')];
		expect(shown).toHaveLength(4);
		const proof = (li: Element) => li.querySelector('[data-testid="criterion-evidence"]');
		const first = proof(shown[0])!.textContent!.replace(/\s+/g, ' ');
		expect(first).toContain('At abcdef0');
		expect(first).toContain('Shown by vitest review.test.ts');
		expect(first).not.toContain('abcdef01');
		expect(
			shown[0].querySelector('[data-testid="criterion-evidence-files"]')!.textContent!.trim()
		).toBe('flaiover/src/lib/review.ts, flaiover/src/lib/components/Review.svelte');
		expect(first).toContain(`Ticked by S-0041 on ${localTime('2026-12-28T20:00:00Z')}`);
		// the operator's tick carries none, and shows none
		expect(proof(shown[1])).toBeNull();
		const step = proof(shown[2])!.textContent!.replace(/\s+/g, ' ');
		expect(step).toContain('Met by the task T-0042');
		expect(step).not.toContain('Shown by');
		// an unticked criterion shows no evidence, even with an entry of its words
		expect(proof(shown[3])).toBeNull();
	});

	// S-0140: work left uncommitted in the story's worktree blocks acceptance, and the page offers
	// to have an agent commit it.
	it('offers to have an agent commit what the worktree holds, and keeps Accept off', async () => {
		backend({
			preview: {
				branch: 'story/S-0041',
				worktree_uncommitted: ['docs/left.md'],
				blockers: [
					'the worktree .flai-cache/worktrees/S-0041 has uncommitted changes (docs/left.md); commit them on story/S-0041, or discard them, before accepting'
				],
				plan: null
			},
			agent: () => json({ story: 'S-0041', agent: 'agent-S-0041', pid: 7 })
		});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		const box = document.querySelector('[data-testid="worktree-uncommitted"]');
		expect(box?.textContent).toContain('docs/left.md');
		expect(document.body.textContent).not.toContain('This cannot be accepted from here yet');
		expect(button('Accept').disabled).toBe(true);
		button('Have an agent commit them').click();
		await settle();
		expect(calls('/agent')).toHaveLength(1);
		expect(JSON.parse(String((calls('/agent')[0][1] as { body: string }).body))).toEqual({
			action: 'commit'
		});
		expect(box?.textContent).toContain('agent-S-0041 is committing them (pid 7)');
	});

	// ADR-0067: acceptance pushes nothing; what is accepted stays local until it is published.
	it('accepts as a stream: each step, then says it stays local until published', async () => {
		backend({
			accept: () =>
				ndjson([
					{ event: 'progress', step: 'merged', msg: 'story/S-0041 rebased and fast-forwarded' },
					{ event: 'progress', step: 'committed', msg: 'chore: [S-0041] accept and archive' },
					{ event: 'done', result: { id: 'S-0041', status: 'done', merged: true, archived: 3 } }
				])
		});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		button('Accept').click();
		await settle();
		const text = document.body.textContent ?? '';
		expect(calls('/accept')).toHaveLength(1);
		expect(text).toContain('story/S-0041 rebased and fast-forwarded');
		expect(text).toContain('chore: [S-0041] accept and archive');
		expect(text).toContain('S-0041 is accepted');
		expect(text).toContain('Nothing was released');
		const local = document.querySelector('[data-testid="accept-unpublished"]')!.textContent!;
		expect(local.replace(/\s+/g, ' ')).toContain(
			'stays local until it is published: Publish on the board.'
		);
		expect(local).not.toContain('flai release');
		expect(
			document.querySelector('[data-testid="accept-unpublished"] a')?.getAttribute('href')
		).toBe('/board');
		expect(text).not.toContain('flai push');
		expect(api.mock.calls.map(([u]) => u)).not.toContain('/api/unpushed');
		expect(button('Accept')).toBeUndefined();
	});

	// ADR-0093: the message names who accepted, from the acceptance's by, and the commit the
	// orchestrator's verifier passed; an older flai names neither, and the message stays as it was.
	it('names who accepted, and the verified commit when there is one', async () => {
		const accepted = async (result: Record<string, unknown>) => {
			backend({ accept: () => ndjson([{ event: 'done', result }]) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			button('Accept').click();
			await settle();
			const text = document.querySelector('[data-testid="accepted"]')!.textContent!;
			unmount(c);
			c = undefined;
			document.body.innerHTML = '';
			return text.replace(/\s+/g, ' ').trim();
		};
		expect(
			await accepted({
				id: 'S-0041',
				status: 'done',
				by: 'orchestrator',
				verified: '0123456789abcdef0123456789abcdef01234567'
			})
		).toBe('S-0041 is accepted by orchestrator at 0123456789ab.');
		expect(await accepted({ id: 'S-0041', status: 'done', by: 'alex' })).toBe(
			'S-0041 is accepted by alex.'
		);
		expect(await accepted({ id: 'S-0041', status: 'done' })).toBe('S-0041 is accepted.');
	});

	it('shows flai’s failure verbatim and that the story is still in review', async () => {
		const message = 'rebase of story/S-0041 onto main stopped with conflicts in docs/users/flai.md';
		backend({
			accept: () =>
				ndjson([
					{ event: 'progress', step: 'merged', msg: 'x' },
					{ event: 'error', status: 500, error: message }
				])
		});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		button('Accept').click();
		await settle();
		const alert = [...document.querySelectorAll('[role=alert]')]
			.map((a) => a.textContent)
			.join(' ');
		expect(alert).toContain(message);
		expect(alert).toContain('S-0041 is review');
		expect(document.body.textContent).not.toContain('is accepted');
	});

	// ADR-0140, S-0378: a refusal for lint the fix left lists each finding as a link that opens the
	// editor at its line, on the story's branch for the story's files; Accept is on again once each
	// listed file has been saved.
	describe('a refusal for lint the fix left', () => {
		const finding = (over: Record<string, unknown>) => ({
			tier: 'markdown',
			checkout: 'story',
			story: 'S-0041',
			path: 'docs/bad.md',
			line: 2,
			column: 3,
			level: 'error',
			rule: 'MD009',
			alias: 'no-trailing-spaces',
			message: 'Trailing spaces [Expected: 0; Actual: 1]',
			...over
		});
		// The first acceptance is refused with the findings; the next is accepted.
		const refuse = (findings: unknown[]) => {
			const refusal = ndjson([
				{
					event: 'error',
					status: 422,
					error: 'rule: S-0041 cannot be accepted: docs/bad.md:2: Trailing spaces',
					data: { id: 'S-0041', reason: 'S-0041 cannot be accepted', findings }
				}
			]);
			const accepted = ndjson([{ event: 'done', result: { id: 'S-0041', status: 'done' } }]);
			let answers = 0;
			backend({ accept: () => (++answers > 1 ? accepted : refusal) });
		};
		const link = (label: string) =>
			document.querySelector<HTMLButtonElement>(`button[aria-label="${label}"]`)!;
		const words = (e: Element) => (e.textContent ?? '').replace(/\s+/g, ' ').trim();
		const saveLast = () => {
			const target = openEditor.mock.calls.at(-1)![0] as {
				path: string;
				onsaved: (s: unknown) => void;
			};
			target.onsaved({ path: target.path, commit: 'abc1234', committed: true });
			flushSync();
		};

		it('lists each finding with its rule and message, each file a link to the editor at its line', async () => {
			refuse([
				finding({}),
				finding({
					checkout: 'main',
					story: undefined,
					path: 'design/notes.md',
					line: 7,
					rule: 'MD041',
					alias: 'first-line-heading',
					message: 'First line in a file should be a top-level heading'
				})
			]);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			button('Accept').click();
			await settle();
			const list = document.querySelector('[data-testid="accept-findings"]')!;
			const rows = [...list.querySelectorAll('[data-testid="accept-finding"]')].map(words);
			expect(rows[0]).toContain('docs/bad.md:2');
			expect(rows[0]).toContain('MD009/no-trailing-spaces');
			expect(rows[0]).toContain('Trailing spaces [Expected: 0; Actual: 1]');
			expect(rows[1]).toContain('design/notes.md:7');
			expect(rows[1]).toContain('MD041/first-line-heading');
			expect(link('Edit docs/bad.md at line 2')).toBeTruthy();
			expect(link('Edit design/notes.md at line 7')).toBeTruthy();
			// the refusal's text is not repeated beside its findings
			expect(list.textContent).not.toContain('rule: S-0041');
		});

		it('opens a story’s file on its branch, and a main-checkout file without a story', async () => {
			refuse([
				finding({}),
				finding({ checkout: 'main', story: undefined, path: 'design/notes.md', line: 7 })
			]);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			button('Accept').click();
			await settle();
			link('Edit docs/bad.md at line 2').click();
			expect(openEditor).toHaveBeenLastCalledWith(
				expect.objectContaining({ path: 'docs/bad.md', line: 2, story: 'S-0041' })
			);
			link('Edit design/notes.md at line 7').click();
			const main = openEditor.mock.calls.at(-1)![0];
			expect(main).toMatchObject({ path: 'design/notes.md', line: 7 });
			expect(main.story).toBeUndefined();
		});

		it('turns Accept on again once each listed file is saved, and accepts from the same page', async () => {
			refuse([
				finding({}),
				finding({
					line: 9,
					rule: 'MD012',
					alias: 'no-multiple-blanks',
					message: 'Multiple blanks'
				}),
				finding({ checkout: 'main', story: undefined, path: 'design/notes.md', line: 7 })
			]);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			button('Accept').click();
			await settle();
			expect(button('Accept').disabled).toBe(true);
			link('Edit docs/bad.md at line 2').click();
			saveLast();
			expect(document.querySelectorAll('[data-testid="finding-saved"]')).toHaveLength(2);
			expect(button('Accept').disabled).toBe(true);
			link('Edit design/notes.md at line 7').click();
			saveLast();
			expect(button('Accept').disabled).toBe(false);
			button('Accept').click();
			await settle();
			expect(calls('/accept')).toHaveLength(2);
			expect(document.body.textContent).toContain('S-0041 is accepted');
		});

		it('leaves Accept on for a file the editor cannot open, shown without a link', async () => {
			refuse([finding({ path: 'flaiover/README.md', line: 1 })]);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			button('Accept').click();
			await settle();
			expect(document.body.textContent).toContain('flaiover/README.md:1');
			expect(document.querySelector('button[aria-label^="Edit flaiover"]')).toBeNull();
			expect(button('Accept').disabled).toBe(false);
		});
	});

	it('links the files another refusal names to the editor on the story’s branch', async () => {
		const message =
			'rebase of story/S-0041 onto main stopped with conflicts in docs/users/flai.md:12';
		backend({ accept: () => ndjson([{ event: 'error', status: 500, error: message }]) });
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		button('Accept').click();
		await settle();
		const label = 'Edit docs/users/flai.md at line 12';
		const open = document.querySelector<HTMLButtonElement>(`button[aria-label="${label}"]`)!;
		expect(open.closest('pre')!.textContent).toContain(message);
		open.click();
		expect(openEditor).toHaveBeenCalledWith(
			expect.objectContaining({ path: 'docs/users/flai.md', line: 12, story: 'S-0041' })
		);
	});

	// S-1036, ADR-0402: a refused acceptance draws what resolves it as buttons, Accept again or
	// Upgrade flai, and a connection lost on the way a Reload; no command.
	describe("a refused acceptance's actions (S-1036)", () => {
		const again = {
			method: 'accept.run',
			params: { id: 'S-0041' },
			label: 'Accept again',
			follow: { kind: 'run' },
			host_action: '',
			enabled: true
		};
		const refuseWith = async (line: Record<string, unknown>) => {
			backend({ accept: () => ndjson([{ event: 'error', ...line }]) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			document.querySelector<HTMLButtonElement>('[data-testid="accept-button"]')!.click();
			await settle();
		};
		/** What the failure says flai said. */
		const said = () =>
			[...document.querySelectorAll('[role=alert] pre')].map((p) => p.textContent).join(' ');
		const labels = (where: string) =>
			[...document.querySelectorAll(`[data-testid="${where}"] [data-testid="action-button"]`)].map(
				(b) => b.textContent!.trim()
			);

		it('draws Accept again for a refusal flai can take again', async () => {
			const reason = "S-0041's close-out has not passed at its branch's head";
			await refuseWith({
				status: 422,
				error: `rule: ${reason}`,
				data: { id: 'S-0041', reason, actions: [again] }
			});
			expect(said()).toContain(reason);
			expect(labels('accept-refusal')).toEqual(['Accept again']);
			expect(document.querySelector('[data-testid="accept-reload"]')).toBeNull();
		});

		it("draws Upgrade flai for an older flai's refusal of a host action, naming no command", async () => {
			await refuseWith({
				status: 403,
				error:
					'the host action "pull-request" is not enabled for this project. On the host, in the project, run: flai serve enable pull-request',
				data: { action: 'pull-request', enable: 'flai serve enable pull-request' }
			});
			expect(said()).toContain('the host action "pull-request" is not enabled for this project.');
			expect(document.querySelector('[data-testid="refusal-upgrade"]')).not.toBeNull();
			expect(labels('accept-refusal')).toEqual(['Upgrade flai']);
			// the refusal names no command; another host action's notice on the page is its own
			expect(said()).not.toContain('flai serve enable');
			expect(document.querySelector('[data-testid="accept-refusal"]')!.textContent).not.toContain(
				'flai serve enable'
			);
		});

		it('draws a Reload, not a command, for a connection lost on the way', async () => {
			await refuseWith({
				status: 502,
				error:
					'the host flai went away. The acceptance may have completed on the host: reload to see whether it did before accepting again.',
				reload: true
			});
			expect(document.body.textContent).not.toContain('flai board');
			expect(document.querySelector('[data-testid="accept-refusal"]')).toBeNull();
			const reads = () => api.mock.calls.filter(([u]) => u === '/api/items/S-0041').length;
			const before = reads();
			document.querySelector<HTMLButtonElement>('[data-testid="accept-reload"]')!.click();
			await settle();
			expect(reads()).toBeGreaterThan(before);
			expect(document.querySelector('[data-testid="accept-reload"]')).toBeNull();
			expect(document.body.textContent).not.toContain('may have completed');
		});

		it('draws Accept again under the findings of a refusal for lint the fix left', async () => {
			await refuseWith({
				status: 422,
				error: 'rule: S-0041 cannot be accepted: docs/bad.md:2: Trailing spaces',
				data: {
					id: 'S-0041',
					reason: 'S-0041 cannot be accepted',
					findings: [
						{
							tier: 'markdown',
							checkout: 'story',
							story: 'S-0041',
							path: 'docs/bad.md',
							line: 2,
							message: 'Trailing spaces'
						}
					],
					actions: [again]
				}
			});
			expect(document.querySelector('[data-testid="accept-finding"]')).not.toBeNull();
			expect(labels('accept-findings-resolve')).toEqual(['Accept again']);
			expect(document.body.textContent).not.toContain('rule: S-0041');
		});
	});

	// ADR-0248: the main checkout's uncommitted files under wip, design, and the shared paths land
	// with the acceptance, the rest stay as they are, and the page asks nothing and sends no choice.
	it('shows the shared set as committed and the rest as left alone, and asks nothing', async () => {
		backend({
			preview: {
				branch: 'story/S-0041',
				plan: null,
				shared_uncommitted: ['wip/agents/S-0041.md', 'design/issues/summary.md'],
				uncommitted: ['docs/stray.md']
			}
		});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		// S-0967: the shared set is its own section, last among those the sidebar holds, not in the
		// Acceptance block, so a long list leaves Accept and what holds it in view
		const shared = document.querySelector('[data-testid="shared-uncommitted"]')!;
		const committed = shared.closest('#review-committed')!;
		expect(committed).not.toBeNull();
		expect(committed.querySelector('h2')!.textContent).toContain('Committed with the acceptance');
		// flaiover shows the sentence in every project, so it names no ADR of this one (S-1082)
		expect(committed.querySelector('p')!.textContent!.replace(/\s+/g, ' ').trim()).toBe(
			"The main checkout's uncommitted files in the shared set (wip, design, and the shared paths), which the acceptance commits with the story."
		);
		expect(document.querySelector('[data-page-sidebar]')!.contains(committed)).toBe(true);
		expect(shared.closest('[data-testid="review-accept"]')).toBeNull();
		expect(document.querySelector('[data-testid="review-accept"]')!.textContent).not.toContain(
			'wip/agents/S-0041.md'
		);
		expect([...shared.querySelectorAll('li')].map((li) => li.textContent)).toEqual([
			'wip/agents/S-0041.md',
			'design/issues/summary.md'
		]);
		const left = document.querySelector('[data-testid="left-uncommitted"]')!;
		expect(left.textContent).toContain('Left as they are:');
		expect([...left.querySelectorAll('li')].map((li) => li.textContent)).toEqual(['docs/stray.md']);
		expect(left.textContent).toContain('refuses only when the story would overwrite one');
		expect(left.className).not.toContain('warn');
		// the criteria's boxes are elsewhere on the page; the acceptance offers none
		const section = document.querySelector('[data-testid="review-accept"]')!;
		expect(section.querySelector('input[type=checkbox]')).toBeNull();
		expect(document.body.textContent).not.toContain('Include these files');
		expect(button('Accept').disabled).toBe(false);
		button('Accept').click();
		await settle();
		expect(JSON.parse(calls('/accept')[0][1].body)).toEqual({});
	});

	// ADR-0248: a rebase that stops is not the designer's to resolve; flai sends the story back to
	// its agent with a thread naming the paths, and the page says so as a notice, not a failure.
	it('shows a send back for a rebase that stopped as a notice naming the thread', async () => {
		const reason =
			'S-0041 was sent back to in-progress: the rebase of story/S-0041 onto main stopped with conflicts in docs/a.md and docs/b.md';
		const refusal = () =>
			ndjson([
				{
					event: 'error',
					status: 422,
					error: `rule: ${reason}`,
					data: {
						id: 'S-0041',
						reason,
						sent_back: true,
						branch: 'story/S-0041',
						base: 'main',
						conflicts: ['docs/a.md', 'docs/b.md'],
						thread: 'TH-0042'
					}
				}
			]);
		backend({ accept: refusal });
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		// once sent back, the story reads as in-progress
		backend({ accept: refusal, item: { ...STORY, status: 'in-progress' } });
		button('Accept').click();
		await settle();
		const notice = document.querySelector('[data-testid="accept-sent-back"]')!;
		expect(notice.getAttribute('role')).toBe('status');
		expect(notice.textContent).toContain('Sent back to in-progress');
		expect(notice.textContent).toContain(reason);
		expect([...notice.querySelectorAll('li')].map((li) => li.textContent)).toEqual([
			'docs/a.md',
			'docs/b.md'
		]);
		const link = [...notice.querySelectorAll('a')].at(-1)!;
		expect(link.textContent).toBe('TH-0042');
		expect(link.getAttribute('href')).toBe('/threads?thread=TH-0042');
		expect(document.body.textContent).not.toContain('Not accepted');
		expect(document.body.textContent).toContain('S-0041 is in-progress, not in review');
		expect(document.querySelector('[data-testid="accept-findings"]')).toBeNull();
	});

	// ADR-0302 (S-0788): a story that cannot be accepted goes back to its agent from the page, which
	// rebases it and takes each blocker's action; the answer is a send back, shown as one.
	describe('Rebase and resolve', () => {
		const BEHIND = 'story/S-0041 is 2 commits behind main: rebase it onto main';
		// flai's preview says a rebase and close-out clears it (I-0438)
		const held = {
			branch: 'story/S-0041',
			blockers: [BEHIND],
			resolvable: true,
			resolves: ['verify_behind_main'],
			plan: { level: 'none', commits: [], steps: [] }
		};
		const reason =
			'S-0041 was sent back to in-progress: alex asked its agent to rebase story/S-0041 onto main and resolve 1 blocker, on TH-0042 (ADR-0302)';
		const sentBack = () =>
			json({
				id: 'S-0041',
				reason,
				sent_back: true,
				branch: 'story/S-0041',
				base: 'main',
				conflicts: [],
				thread: 'TH-0042',
				blockers: [BEHIND]
			});
		const offer = () => document.querySelector<HTMLButtonElement>('[data-testid="resolve"]');

		it('is offered under the blockers while one holds Accept, and not when nothing blocks', async () => {
			backend({ preview: held });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(offer()?.textContent?.trim()).toBe('Rebase and resolve');
			const box = offer()!.closest('[role=alert]')!;
			expect(box.textContent).toContain('This cannot be accepted from here yet');
			expect(box.textContent?.replace(/\s+/g, ' ')).toContain(
				'Asks flai serve to rebase story/S-0041 onto main and close it out again, with no agent'
			);
			// it names what it clears, from the preview's resolves (I-0438)
			const clears = document.querySelector('[data-testid="resolve-clears"]')!;
			expect(clears.textContent?.replace(/\s+/g, ' ').trim()).toBe(
				'A rebase and close-out clears what holds S-0041 here: its verify does not cover main.'
			);
			expect(document.querySelector('[data-testid="kluster-waiting"]')).toBeNull();
			expect(button('Accept').disabled).toBe(true);
			unmount(c);
			document.body.innerHTML = '';
			backend({});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(button('Accept').disabled).toBe(false);
			expect(offer()).toBeNull();
		});

		// I-0438: authstar's S-0065 was held by an unticked criterion, which no rebase clears, and the
		// page offered Rebase and resolve beside it.
		it('is not offered when flai’s preview says no rebase clears what holds the story', async () => {
			backend({
				preview: {
					branch: 'story/S-0041',
					blockers: ['S-0041 has unchecked acceptance criteria'],
					plan: null
				}
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(document.body.textContent).toContain('This cannot be accepted from here yet');
			expect(offer()).toBeNull();
			expect(document.querySelector('[data-testid="resolve-offer"]')).toBeNull();
			expect(document.querySelector('[data-testid="kluster-waiting"]')).toBeNull();
			expect(button('Accept').disabled).toBe(true);
		});

		// I-0438: authstar's S-0066 was held by its kluster checks not ended at its head alone; the
		// page offered Rebase and resolve, and nothing said the story waited.
		describe('a story its kluster namespace alone holds', () => {
			const HEAD = 'c0ffee000000000000000000000000000000beef';
			const KLUSTER =
				'the kluster host action is on, so S-0041 is accepted only once its namespace was deployed at its head and, while the checks host action is on, the checks run against it passed there: no checks run against s-0041 has ended since its deploy; wait for flai serve to deploy it and run its checks, which flai kluster status shows, deploy it with flai kluster deploy S-0041 in a shell on the host, or, as the operator in a shell, accept it with flai accept S-0041 --without-kluster (ADR-0254)';
			const atHead = { commit: HEAD, head: HEAD, at_head: true, exact: true };
			const deploy = {
				commit: HEAD,
				outcome: 'passed',
				job: 'deploy',
				said: 'passed',
				head: atHead,
				passed_at_head: true
			};
			const report = (kluster: Record<string, unknown>) => {
				const body = {
					report: {
						story: 'S-0041',
						commit: HEAD,
						base: 'main',
						ran_at: '2026-12-02T19:00:00Z',
						duration_ms: 1000,
						passed: true,
						steps: [{ name: 'rebase', state: 'passed', duration_ms: 3 }],
						kluster: {
							applies: true,
							story: 'S-0041',
							namespace: 's-0041',
							head: HEAD,
							checks_on: true,
							deploy,
							passed: false,
							...kluster
						}
					}
				};
				return () => json(body);
			};
			const preview = {
				branch: 'story/S-0041',
				blockers: [KLUSTER],
				kluster_blocker: { code: 'kluster', message: KLUSTER },
				plan: null
			};
			const waiting = () => {
				const el = document.querySelector('[data-testid="kluster-waiting"]');
				return el?.textContent?.replace(/\s+/g, ' ').trim();
			};

			it('offers no Rebase and resolve, and says it waits for the deploy and checks at its head', async () => {
				backend({ preview, verify: report({}) });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(offer()).toBeNull();
				expect(waiting()).toBe(
					'S-0041 is not stuck: it waits for its namespace s-0041 to be deployed and checked at the head c0ffee000000. flai serve deploys and checks one story at a time, and Accept turns on here once its deploy and checks pass there, with no reload.'
				);
				// the page's own sentence: the story's ID in it is no link (S-1082)
				const line = document.querySelector('[data-testid="kluster-waiting"]')!;
				expect(line.querySelector('a')).toBeNull();
				expect(button('Accept').disabled).toBe(true);
			});

			it('says nothing of waiting once its checks failed at the head, or while anything else holds Accept', async () => {
				const failed = { commit: HEAD, outcome: 'failed', head: atHead, passed_at_head: false };
				backend({ preview, verify: report({ checks: failed }) });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(waiting()).toBeUndefined();
				unmount(c);
				document.body.innerHTML = '';
				backend({
					preview: { ...preview, blockers: [KLUSTER, 'S-0041 has unchecked acceptance criteria'] },
					verify: report({})
				});
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(waiting()).toBeUndefined();
				expect(offer()).toBeNull();
			});
		});

		// an older flai's accept.resolve sent the story back to its agent at once (ADR-0302)
		it('shows an older flai’s send back as the notice with the thread and what its agent resolves', async () => {
			backend({ preview: held, resolve: sentBack });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			// once sent back, the story reads as in-progress
			backend({ preview: held, resolve: sentBack, item: { ...STORY, status: 'in-progress' } });
			offer()!.click();
			await settle();
			expect(calls('/api/items/S-0041/resolve')).toHaveLength(1);
			const notice = document.querySelector('[data-testid="accept-sent-back"]')!;
			expect(notice.getAttribute('role')).toBe('status');
			expect(notice.textContent).toContain('Sent back to in-progress');
			expect(notice.textContent).toContain(reason);
			expect(notice.textContent).not.toContain('stopped on');
			expect(notice.textContent).toContain('Its agent resolves:');
			expect(
				[...notice.querySelectorAll('[data-testid="sent-back-blockers"] li')].map(
					(li) => li.textContent
				)
			).toEqual([BEHIND]);
			const link = [...notice.querySelectorAll('a')].at(-1)!;
			expect(link.textContent).toBe('TH-0042');
			expect(link.getAttribute('href')).toBe('/threads?thread=TH-0042');
			expect(document.body.textContent).toContain('S-0041 is in-progress, not in review');
			expect(offer()).toBeNull();
		});

		it('shows flai’s reason when it refuses, and keeps the story in review', async () => {
			const why =
				"nothing holds S-0041's acceptance, so its agent has nothing to resolve: accept it with flai accept S-0041";
			backend({
				preview: held,
				resolve: () => json({ error: why, refused: { id: 'S-0041', reason: why } }, 422)
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			offer()!.click();
			await settle();
			const error = document.querySelector('[data-testid="resolve-error"]')!;
			expect(error.textContent?.replace(/\s+/g, ' ').trim()).toBe(
				`Nothing started for S-0041. flai said: ${why}`
			);
			expect(document.querySelector('[data-testid="accept-sent-back"]')).toBeNull();
			expect(offer()?.disabled).toBe(false);
		});

		it('is offered with a refused acceptance’s text', async () => {
			const message = 'rebase of story/S-0041 onto main stopped: main has moved on';
			backend({ accept: () => ndjson([{ event: 'error', status: 422, error: message }]) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(offer()).toBeNull();
			button('Accept').click();
			await settle();
			const box = offer()!.closest('[role=alert]')!;
			expect(box.textContent).toContain('Not accepted.');
			expect(box.textContent).toContain(message);
		});

		it('is offered with the merge queue’s refusal', async () => {
			backend({
				queue: () =>
					json({
						enabled: true,
						queue: { mode: 'local', eligible: [], ineligible: [], enqueued: [], outcomes: [] }
					}),
				queueWrite: () =>
					json(
						{
							error: 'S-0041 is not enqueued: it cannot be merged',
							text: 'S-0041 is not enqueued: it cannot be merged',
							reasons: [{ kind: 'conflicts', text: 'story/S-0041 conflicts with main' }]
						},
						422
					)
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			button('Enqueue').click();
			await settle();
			const box = offer()!.closest('[data-testid="queue-refusal"]');
			expect(box).not.toBeNull();
		});

		// S-0804: flai serve rebases the branch and closes it out as a job, and the page follows it
		// to its end in a collapsible stream, then says how it ended.
		describe('the job', () => {
			const JOB = 'S-0041-20261116T223000Z';
			const LOG = '/repo/.flai-cache/verify/jobs/S-0041.log';
			const STARTED = '2026-11-16T22:30:00.000Z';
			const at = (s: number) => new Date(Date.parse(STARTED) + s * 1000).toISOString();
			const started = `rebase and resolve job ${JOB} started for S-0041: flai serve rebases story/S-0041 onto the main branch and closes it out at the rebased head; its output is in ${LOG}`;
			const answer = () =>
				json({ id: 'S-0041', job: JOB, started: true, running: false, log: LOG, reason: started });
			const job = (over: Record<string, unknown> = {}) => ({
				id: JOB,
				story: 'S-0041',
				kind: 'resolve',
				by: 'alex',
				started: STARTED,
				log: LOG,
				running: true,
				...over
			});
			const ended = (over: Record<string, unknown>) =>
				job({ running: false, ended: at(40), duration_ms: 40000, ...over });
			/** Each read of resolve.status answers the next of these, the last again and again. */
			const statuses = (...jobs: Record<string, unknown>[]) => {
				let n = 0;
				return () => json({ id: 'S-0041', job: jobs[Math.min(n++, jobs.length - 1)] });
			};
			/** The job's log as it is written so far, read from an offset as log.read reads it. */
			let written = '';
			const log = (path: string, offset: number) =>
				json({
					path,
					exists: true,
					offset,
					next: written.length,
					size: written.length,
					text: written.slice(offset)
				});
			const flush = async () => {
				for (let i = 0; i < 12; i++) await vi.advanceTimersByTimeAsync(0);
				flushSync();
			};
			const shown = (testid: string) => {
				const el = document.querySelector(`[data-testid="${testid}"]`);
				return (el?.textContent ?? '').replace(/\s+/g, ' ').trim();
			};
			beforeEach(() => {
				written = '';
			});
			afterEach(() => {
				vi.useRealTimers();
			});

			it('follows a job it started to its end without a reload, and says it stayed in review', async () => {
				let previews = 0;
				const preview = () => (previews++ ? { branch: 'story/S-0041', plan: null } : held);
				const resolveStatus = statuses(
					job({
						step: 'rebase',
						steps: [{ name: 'rebase', kind: 'step', source: 'resolve', started: at(0) }]
					}),
					job({
						step: 'flai verify',
						tier: 'go-test',
						steps: [
							{
								name: 'rebase',
								kind: 'step',
								source: 'resolve',
								started: at(0),
								ended: at(2),
								outcome: 'passed'
							},
							{ name: 'close-out', kind: 'step', source: 'resolve', started: at(3) },
							{ name: 'tiers', kind: 'step', source: 'verify', started: at(4) },
							{ name: 'go-test', kind: 'tier', source: 'verify', started: at(5) }
						]
					}),
					ended({
						verdict: 'passed',
						outcome: 'stayed in review',
						commit: '0123456789abcdef',
						reason:
							'the rebase of story/S-0041 onto main was clean and its close-out passed at 0123456789ab, so S-0041 stays in review, ready to accept'
					})
				);
				backend({ preview, resolve: answer, log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(document.querySelector('[data-testid="resolve-job"]')).toBeNull();
				backend({ preview, resolve: answer, resolveStatus, log });
				vi.useFakeTimers({
					toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date']
				});
				vi.setSystemTime(Date.parse(at(5)));
				written = 'resolve: S-0041 2026-11-16T22:30:00Z step started rebase\n';
				offer()!.click();
				await flush();
				expect(calls('/api/items/S-0041/resolve')).toHaveLength(1);
				const box = document.querySelector('[data-testid="resolve-job"]')!;
				expect(box.getAttribute('data-running')).toBe('true');
				expect(shown('resolve-answer')).toBe(started);
				expect(shown('resolve-progress')).toBe('At rebase, for 5s.');
				// the output, in a stream that opens and closes, as it is written
				const feed = box.querySelector<HTMLDetailsElement>('[data-testid="log-feed"]')!;
				expect(feed.open).toBe(true);
				expect(feed.getAttribute('data-outcome')).toBe('running');
				expect(shown('log-feed-text')).toContain('step started rebase');
				expect(offer()).toBeNull();
				expect(button('Accept').disabled).toBe(true);
				// the time counts up each second
				await vi.advanceTimersByTimeAsync(1000);
				flushSync();
				expect(shown('resolve-progress')).toBe('At rebase, for 6s.');
				written += 'resolve: S-0041 2026-11-16T22:30:03Z step started close-out\n';
				await vi.advanceTimersByTimeAsync(1000);
				await flush();
				expect(shown('resolve-progress')).toBe(
					'At close-out › flai verify › tiers, tiers go-test, for 7s.'
				);
				expect(shown('log-feed-text')).toContain('step started close-out');
				await vi.advanceTimersByTimeAsync(2000);
				await flush();
				expect(box.getAttribute('data-running')).toBe('false');
				const end = document.querySelector('[data-testid="resolve-end"]')!;
				expect(end.getAttribute('role')).toBe('status');
				expect(end.getAttribute('data-end')).toBe('stayed');
				expect(end.textContent).toContain('Stayed in review: S-0041 is ready to accept');
				expect(shown('resolve-reason')).toContain('was clean and its close-out passed');
				expect(end.textContent).toContain('Ran for 40s.');
				expect(feed.getAttribute('data-outcome')).toBe('passed');
				expect(document.querySelector('[data-testid="resolve-thread"]')).toBeNull();
				// the story and its preview read again: what the job settled no longer holds Accept
				expect(previews).toBe(2);
				expect(button('Accept').disabled).toBe(false);
			});

			// S-1032: a story sent back for a rebase has a thread by flai carrying Rebase and resolve
			// (ADR-0402 § 2); the page draws it once, in place of its own button, and the button
			// follows the job through resolve.status to its end, the job's panel showing it there.
			describe("a send-back thread's Rebase and resolve", () => {
				const rebase = {
					method: 'accept.resolve',
					params: { id: 'S-0041' },
					label: 'Rebase and resolve',
					follow: { kind: 'resolve', story: 'S-0041' },
					enabled: true
				};
				const threads = () =>
					json([
						{
							id: 'TH-0042',
							title: 'Sent back: the rebase of story/S-0041 onto main stopped on conflicts',
							anchor: { path: 'wip/kanban/stories/S-0041-x.md', item: 'S-0041' },
							status: 'open',
							participants: ['flai', 'agent-S-0041'],
							updated: at(0),
							entries: [
								{ at: at(0), author: 'flai', text: 'Sent back.', actions: [rebase] },
								{ at: at(1), author: 'agent-S-0041', text: 'Rebased; back in review.' }
							]
						}
					]);
				const actions = (body: Record<string, unknown>) =>
					json({ request_id: body.request_id, data: { id: 'S-0041', job: JOB, started: true } });
				const offerBox = () => document.querySelector('[data-testid="resolve-offer"]')!;
				const offered = () =>
					[...offerBox().querySelectorAll('button')].filter(
						(b) => b.textContent?.trim() === 'Rebase and resolve'
					);
				const running = job({
					step: 'rebase',
					steps: [{ name: 'rebase', kind: 'step', source: 'resolve', started: at(0) }]
				});

				/** Mounts the page, then clicks the thread's button with resolve.status answering jobs. */
				async function click(...jobs: Record<string, unknown>[]) {
					backend({ preview: held, threads, actions });
					c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
					await settle();
					backend({ preview: held, threads, actions, resolveStatus: statuses(...jobs), log });
					vi.useFakeTimers({
						toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date']
					});
					vi.setSystemTime(Date.parse(at(5)));
					offered()[0].click();
					await flush();
				}

				it('is drawn once, in place of the page’s own button', async () => {
					backend({ preview: held, threads });
					c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
					await settle();
					expect(offered()).toHaveLength(1);
					expect(offered()[0].closest('[data-testid="resolve-action"]')).not.toBeNull();
					expect(offer()).toBeNull();
					expect(offerBox().textContent).toContain('Asks flai serve to rebase story/S-0041');
				});

				it('posts accept.resolve to /api/actions and follows the job to passed', async () => {
					const stayed = ended({
						verdict: 'passed',
						outcome: 'stayed in review',
						commit: '0123456789abcdef',
						reason: 'the rebase of story/S-0041 onto main was clean and its close-out passed'
					});
					await click(running, running, stayed);
					const posted = api.mock.calls.filter(([url]) => url === '/api/actions');
					expect(posted).toHaveLength(1);
					expect(JSON.parse((posted[0][1] as { body: string }).body)).toMatchObject({
						method: 'accept.resolve',
						params: { id: 'S-0041' }
					});
					expect(calls('/api/items/S-0041/resolve')).toHaveLength(0);
					expect(shown('action-running')).toBe('Running: rebase. Follow it');
					await vi.advanceTimersByTimeAsync(2000);
					await flush();
					expect(shown('action-passed')).toBe(
						'Done: Stayed in review: S-0041 is ready to accept. See it'
					);
					// the job's panel shows how it ended
					const end = document.querySelector('[data-testid="resolve-end"]')!;
					expect(end.getAttribute('data-end')).toBe('stayed');
					expect(offered()).toHaveLength(1);
				});

				it('follows the job to failed when it sends the story back', async () => {
					const failed = ended({
						verdict: 'stopped',
						stopped_at: 'go-test',
						outcome: 'sent back',
						thread: 'TH-0042',
						reason: `story/S-0041's close-out stopped at go-test with 1 finding`
					});
					await click(running, running, failed);
					await vi.advanceTimersByTimeAsync(2000);
					await flush();
					expect(shown('action-failed')).toContain(
						'Failed: Sent back to in-progress: the close-out stopped at go-test'
					);
					const end = document.querySelector('[data-testid="resolve-end"]')!;
					expect(end.getAttribute('data-end')).toBe('sent-back');
					expect(end.textContent).toContain('the close-out stopped at go-test');
				});

				it('shows no job’s end when flai refuses it', async () => {
					const old = ended({ verdict: 'passed', outcome: 'stayed in review' });
					backend({ preview: held, threads, resolveStatus: statuses(old) });
					c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
					await settle();
					backend({
						preview: held,
						threads,
						resolveStatus: statuses(old),
						actions: () => json({ error: 'S-0041 is not in review' }, 422)
					});
					offered()[0].click();
					await settle();
					expect(shown('action-failed')).toBe('Failed: S-0041 is not in review See it');
					expect(document.querySelector('[data-testid="resolve-job"]')).toBeNull();
				});
			});

			it('says a job sent back on conflicts names the paths and the thread', async () => {
				const reason =
					'rebase and resolve job S-0041-20261116T223000Z: the rebase of story/S-0041 onto main stopped on conflicts in docs/a.md and docs/b.md, which flai aborted, so the branch is as it was';
				const sentBack = ended({
					verdict: 'stopped',
					stopped_at: 'rebase',
					outcome: 'sent back',
					thread: 'TH-0042',
					conflicts: ['docs/a.md', 'docs/b.md'],
					reason
				});
				backend({ preview: held, resolve: answer, log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				// once sent back, the story reads as in-progress
				backend({
					preview: held,
					resolve: answer,
					resolveStatus: statuses(sentBack),
					log,
					item: { ...STORY, status: 'in-progress' }
				});
				offer()!.click();
				await settle();
				const end = document.querySelector('[data-testid="resolve-end"]')!;
				expect(end.getAttribute('data-end')).toBe('sent-back');
				expect(end.textContent).toContain(
					'Sent back to in-progress: the rebase stopped on conflicts'
				);
				expect(shown('resolve-reason')).toBe(reason);
				expect(
					[...end.querySelectorAll('[data-testid="resolve-conflicts"] li')].map(
						(li) => li.textContent
					)
				).toEqual(['docs/a.md', 'docs/b.md']);
				const link = end.querySelector('[data-testid="resolve-thread"] a')!;
				expect(link.textContent).toBe('TH-0042');
				expect(link.getAttribute('href')).toBe('/threads?thread=TH-0042');
				expect(document.body.textContent).toContain('S-0041 is in-progress, not in review');
				expect(document.querySelector('[data-testid="accept-sent-back"]')).toBeNull();
			});

			it('says a job sent back after its close-out names the step it stopped at', async () => {
				const failed = ended({
					verdict: 'stopped',
					stopped_at: 'go-test',
					outcome: 'sent back',
					thread: 'TH-0042',
					reason: `rebase and resolve job ${JOB}: story/S-0041's close-out after its clean rebase onto main stopped at go-test with 1 finding; its output is in ${LOG}`
				});
				backend({ preview: held, resolve: answer, log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				backend({ preview: held, resolve: answer, resolveStatus: statuses(failed), log });
				offer()!.click();
				await settle();
				const end = document.querySelector('[data-testid="resolve-end"]')!;
				expect(end.textContent).toContain(
					'Sent back to in-progress: the close-out stopped at go-test'
				);
				expect(shown('resolve-reason')).toContain(`its output is in ${LOG}`);
				expect(end.querySelector('[data-testid="resolve-conflicts"]')).toBeNull();
				expect(end.querySelector('[data-testid="resolve-thread"] a')?.textContent).toBe('TH-0042');
			});

			// I-0396, ADR-0325: a story moved out of review while its job ran reads as having left
			// review, never as stayed in review.
			it('says a job whose close-out passed after its story left review left review, and how to move it back', async () => {
				const reason = `S-0041 left review while rebase and resolve job ${JOB} ran: alex moved it to in-progress at 2026-11-16T22:30:20Z; its close-out passed at 0123456789ab, so to accept it, move it back with flai move S-0041 review`;
				const left = ended({
					verdict: 'passed',
					outcome: 'left review',
					commit: '0123456789abcdef',
					reason
				});
				backend({ preview: held, resolve: answer, log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				backend({
					preview: held,
					resolve: answer,
					resolveStatus: statuses(left),
					log,
					item: { ...STORY, status: 'in-progress' }
				});
				offer()!.click();
				await settle();
				const end = document.querySelector('[data-testid="resolve-end"]')!;
				expect(end.getAttribute('data-end')).toBe('left-review');
				expect(end.textContent).toContain(
					'Left review while the job ran: the close-out passed, but S-0041 is no longer in review'
				);
				expect(end.textContent).not.toContain('Stayed in review');
				expect(end.textContent).not.toContain('no Rebase and resolve ran');
				expect(shown('resolve-reason')).toBe(reason);
				expect(end.querySelector('[data-testid="resolve-thread"]')).toBeNull();
			});

			it('says a job flai serve stopped at close-out when its story left review', async () => {
				const reason = `S-0041 left review while rebase and resolve job ${JOB} ran: alex moved it to in-progress at 2026-11-16T22:30:20Z, so flai serve stopped the job`;
				const stopped = ended({
					verdict: 'stopped',
					stopped_at: 'close-out',
					outcome: 'left review',
					reason
				});
				backend({ preview: held, resolve: answer, log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				backend({
					preview: held,
					resolve: answer,
					resolveStatus: statuses(stopped),
					log,
					item: { ...STORY, status: 'in-progress' }
				});
				offer()!.click();
				await settle();
				const end = document.querySelector('[data-testid="resolve-end"]')!;
				expect(end.getAttribute('data-end')).toBe('left-review');
				expect(end.textContent).toContain(
					'Left review while the job ran: the job stopped at close-out; nothing was sent back'
				);
				expect(shown('resolve-reason')).toBe(reason);
				expect(end.querySelector('[data-testid="resolve-conflicts"]')).toBeNull();
				expect(end.querySelector('[data-testid="resolve-thread"]')).toBeNull();
			});

			it('says a job flai serve’s restart interrupted sent nothing back', async () => {
				const interrupted = ended({ verdict: 'interrupted', exit_code: -1 });
				backend({ preview: held, resolve: answer, log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				backend({ preview: held, resolve: answer, resolveStatus: statuses(interrupted), log });
				offer()!.click();
				await settle();
				const end = document.querySelector('[data-testid="resolve-end"]')!;
				expect(end.getAttribute('data-end')).toBe('interrupted');
				expect(end.textContent).toContain(
					`Interrupted: flai serve restarted while job ${JOB} ran; nothing was sent back`
				);
				expect(end.querySelector('a')).toBeNull();
				// the story is still in review, and Rebase and resolve is offered again
				expect(offer()?.disabled).toBe(false);
			});

			it('passes over the story’s older job until the one it started is read', async () => {
				const older = { ...ended({ verdict: 'passed' }), id: 'S-0041-20261115T080000Z' };
				backend({ preview: held, resolve: answer, log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				backend({
					preview: held,
					resolve: answer,
					resolveStatus: statuses(older, ended({ verdict: 'interrupted' })),
					log
				});
				vi.useFakeTimers({
					toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date']
				});
				offer()!.click();
				await flush();
				expect(shown('resolve-progress')).toBe('Waiting for flai serve to start it…');
				expect(document.querySelector('[data-testid="resolve-end"]')).toBeNull();
				await vi.advanceTimersByTimeAsync(2000);
				await flush();
				const end = document.querySelector('[data-testid="resolve-end"]')!;
				expect(end.getAttribute('data-end')).toBe('interrupted');
			});

			it('follows a Rebase and resolve running as the page loads, and not a close-out', async () => {
				const running = job({ step: 'rebase' });
				backend({ preview: held, resolveStatus: statuses(running), log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				const box = document.querySelector('[data-testid="resolve-job"]')!;
				expect(box.getAttribute('data-running')).toBe('true');
				expect(box.textContent).toContain('Rebase and resolve');
				expect(shown('resolve-progress')).toMatch(/^At rebase, for /);
				expect(document.querySelector('[data-testid="resolve-answer"]')).toBeNull();
				// a Rebase and resolve lists no state job's steps, and stays in the Acceptance section
				expect(box.querySelector('[data-testid="log-feed-steps"]')).toBeNull();
				expect(box.closest('[data-testid="review-accept"]')).not.toBeNull();
				expect(offer()).toBeNull();
				unmount(c);
				document.body.innerHTML = '';
				backend({ preview: held, resolveStatus: statuses(job({ kind: undefined })), log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(document.querySelector('[data-testid="resolve-job"]')).toBeNull();
				expect(offer()).not.toBeNull();
			});

			// ADR-0330 §6, I-0398: the job says the round of its close-out it is on and why it started,
			// and once it ended the round it ended on with each later round's why.
			it('says the round a job is on and why it started each round after the first', async () => {
				const behind = { round: 2, why: 'the branch is behind main' };
				const moved = {
					round: 3,
					why: 'main moved during the run and sends back integration for flai/internal/verify/story.go'
				};
				const rounds = { round: 3, rounds: 3, round_reasons: [behind, moved] };
				const reasons = () =>
					[...document.querySelectorAll('[data-testid="resolve-round-reasons"] li')].map((li) =>
						(li.textContent ?? '').trim()
					);
				backend({ preview: held, resolveStatus: statuses(job({ step: 'sync', ...rounds })), log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(shown('resolve-round')).toBe(
					'Round 3 of 3: main moved during the run and sends back integration for flai/internal/verify/story.go'
				);
				expect(reasons()).toEqual(['Round 2: the branch is behind main']);
				unmount(c);
				document.body.innerHTML = '';
				backend({ preview: held, resolve: answer, log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				const failed = ended({
					verdict: 'stopped',
					stopped_at: 'unit',
					outcome: 'sent back',
					thread: 'TH-0042',
					...rounds
				});
				backend({ preview: held, resolve: answer, resolveStatus: statuses(failed), log });
				offer()!.click();
				await settle();
				expect(shown('resolve-round')).toBe('Ended in round 3 of 3');
				expect(reasons()).toEqual([
					'Round 2: the branch is behind main',
					'Round 3: main moved during the run and sends back integration for flai/internal/verify/story.go'
				]);
				unmount(c);
				document.body.innerHTML = '';
				backend({ preview: held, resolve: answer, log });
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				backend({
					preview: held,
					resolve: answer,
					resolveStatus: statuses(ended({ verdict: 'passed', outcome: 'stayed in review' })),
					log
				});
				offer()!.click();
				await settle();
				expect(document.querySelector('[data-testid="resolve-end"]')).not.toBeNull();
				expect(document.querySelector('[data-testid="resolve-round"]')).toBeNull();
			});

			// S-0814: a job a state's runs started (S-0810) is followed in the same stream, with its
			// state, its current step, each step with its outcome and why, and how it ended.
			describe('a job a state’s runs started (S-0814)', () => {
				const SJOB = 'S-0041-20261127T090000Z';
				const SLOG = '/repo/.flai-cache/verify/jobs/S-0041.state.log';
				const NO_KLUSTER =
					'the manifest has no kluster: block, so flai serve’s kluster pass deploys nothing and runs no checks';
				const AFTER = `kluster deploy is skipped before it: ${NO_KLUSTER}`;
				const testing = { ...STORY, status: 'testing' };
				const rebased = {
					kind: 'rebase',
					name: 'rebase',
					started: at(0),
					ended: at(2),
					outcome: 'passed',
					reason: 'rebased story/S-0041 onto main'
				};
				const deploy = { kind: 'kluster', name: 'deploy' };
				const checks = { kind: 'kluster', name: 'checks' };
				const suite = (over: Record<string, unknown> = {}) => ({
					kind: 'suite',
					name: 'integration',
					started: at(3),
					...over
				});
				const stateJob = (over: Record<string, unknown> = {}) => ({
					id: SJOB,
					story: 'S-0041',
					kind: 'state',
					by: 'flai',
					started: STARTED,
					state: 'testing',
					entry: at(-60),
					log: SLOG,
					running: true,
					step: 'suite integration',
					state_steps: [rebased, suite(), deploy, checks],
					...over
				});
				const stateEnded = (over: Record<string, unknown>) =>
					stateJob({ running: false, ended: at(12), duration_ms: 12000, ...over });
				const passedSkipping = stateEnded({
					step: undefined,
					verdict: 'passed',
					outcome: 'stayed in its state',
					reason: 'every step of testing’s job that ran passed',
					state_steps: [
						rebased,
						suite({ ended: at(5), outcome: 'passed' }),
						{ ...deploy, ended: at(5), outcome: 'skipped', reason: NO_KLUSTER },
						{ ...checks, ended: at(5), outcome: 'skipped', reason: AFTER }
					]
				});
				/** The stream's steps as [outcome, why], in its order. */
				const rows = () =>
					[...document.querySelectorAll('[data-testid="log-feed-step"]')].map((li) => [
						li.getAttribute('data-outcome'),
						li.querySelector('[data-testid="log-feed-step-reason"]')?.textContent ?? ''
					]);
				/** After the first read of the story, it reads as in-progress, as a send back leaves it. */
				const sentBackAfterRead = () => {
					const impl = api.getMockImplementation()!;
					let reads = 0;
					api.mockImplementation(async (url: string, init?: { method?: string }) =>
						url === '/api/items/S-0041' && reads++
							? json({ item: { ...STORY, status: 'in-progress' }, children: [] })
							: impl(url, init)
					);
				};

				it('follows one running as the page loads to its end without a reload, with its skipped cluster steps and why', async () => {
					vi.useFakeTimers({
						toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date']
					});
					vi.setSystemTime(Date.parse(at(5)));
					written = 'state: S-0041 2026-11-16T22:30:03Z step started suite integration\n';
					const runningJob = stateJob({
						tier: 'go-test',
						steps: [
							{ name: 'suite integration', kind: 'step', source: 'state', started: at(3) },
							{ name: 'go-test', kind: 'tier', source: 'verify', started: at(4) }
						]
					});
					backend({
						item: testing,
						flow: addedStateFlow,
						resolveStatus: statuses(runningJob, runningJob, passedSkipping),
						log
					});
					c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
					await flush();
					await flush();
					// not in review: the job shows on its own, with no Acceptance section
					expect(document.querySelector('[data-testid="review-accept"]')).toBeNull();
					const box = document.querySelector(
						'[data-testid="review-state-job"] [data-testid="resolve-job"]'
					)!;
					expect(box.getAttribute('data-running')).toBe('true');
					expect(box.textContent).toContain('Runs on entering testing');
					expect(shown('resolve-progress')).toBe('At suite integration, tiers go-test, for 5s.');
					const feed = box.querySelector<HTMLDetailsElement>('[data-testid="log-feed"]')!;
					expect(feed.open).toBe(true);
					expect(feed.getAttribute('data-outcome')).toBe('running');
					expect(shown('log-feed-text')).toContain('step started suite integration');
					expect(rows()).toEqual([
						['passed', 'rebased story/S-0041 onto main'],
						['running', ''],
						['pending', ''],
						['pending', '']
					]);
					await vi.advanceTimersByTimeAsync(2000);
					await flush();
					expect(box.getAttribute('data-running')).toBe('false');
					const end = document.querySelector('[data-testid="resolve-end"]')!;
					expect(end.getAttribute('data-end')).toBe('stayed');
					expect(end.textContent).toContain('Stayed in testing: every step that ran passed');
					expect(shown('resolve-reason')).toBe('every step of testing’s job that ran passed');
					expect(end.textContent).toContain('Ran for 12s.');
					expect(feed.getAttribute('data-outcome')).toBe('passed');
					expect(rows()).toEqual([
						['passed', 'rebased story/S-0041 onto main'],
						['passed', ''],
						['skipped', NO_KLUSTER],
						['skipped', AFTER]
					]);
					expect(document.querySelector('[data-testid="resolve-thread"]')).toBeNull();
				});

				it('says one sent back names what failed, links its thread, and lists the steps it skipped after', async () => {
					const reason = `state job ${SJOB} on entering testing: suite integration failed`;
					const skippedAfter = (s: Record<string, unknown>) => ({
						...s,
						ended: at(7),
						outcome: 'skipped',
						reason: 'suite integration failed before it'
					});
					const sentBack = stateEnded({
						verdict: 'stopped',
						stopped_at: 'suite integration',
						outcome: 'sent back',
						thread: 'TH-0009',
						reason,
						state_steps: [
							rebased,
							suite({
								ended: at(7),
								outcome: 'failed',
								reason: 'flai verify S-0041 --all --suite integration exited 1'
							}),
							skippedAfter(deploy),
							skippedAfter(checks)
						]
					});
					backend({
						item: testing,
						flow: addedStateFlow,
						resolveStatus: statuses(stateJob(), sentBack),
						log
					});
					sentBackAfterRead();
					c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
					await settle();
					const end = document.querySelector('[data-testid="resolve-end"]')!;
					expect(end.getAttribute('data-end')).toBe('sent-back');
					expect(end.textContent).toContain('Sent back from testing: suite integration failed');
					expect(shown('resolve-reason')).toBe(reason);
					const link = end.querySelector('[data-testid="resolve-thread"] a')!;
					expect(link.textContent).toBe('TH-0009');
					expect(link.getAttribute('href')).toBe('/threads?thread=TH-0009');
					expect(shown('resolve-thread')).toBe('TH-0009 names what failed for its agent.');
					expect(rows()).toEqual([
						['passed', 'rebased story/S-0041 onto main'],
						['failed', 'flai verify S-0041 --all --suite integration exited 1'],
						['skipped', 'suite integration failed before it'],
						['skipped', 'suite integration failed before it']
					]);
					// the story is in-progress again, and the job stays to say how it ended
					expect(document.body.textContent).toContain('S-0041 is in-progress, not in review');
					expect(document.querySelector('[data-testid="review-state-job"]')).not.toBeNull();
				});

				it('says one flai serve’s restart interrupted names the step it was on, and sent nothing back', async () => {
					const interrupted = stateEnded({
						verdict: 'interrupted',
						exit_code: -1,
						step: 'kluster deploy',
						state_steps: [
							rebased,
							suite({ ended: at(5), outcome: 'passed' }),
							{ ...deploy, started: at(6) },
							checks
						]
					});
					backend({
						item: testing,
						flow: addedStateFlow,
						resolveStatus: statuses(stateJob(), interrupted),
						log
					});
					c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
					await settle();
					const end = document.querySelector('[data-testid="resolve-end"]')!;
					expect(end.getAttribute('data-end')).toBe('interrupted');
					expect(end.textContent).toContain(
						`Interrupted at kluster deploy: flai serve restarted while job ${SJOB} ran; nothing was sent back`
					);
					expect(end.querySelector('a')).toBeNull();
					expect(rows().map(([o]) => o)).toEqual(['passed', 'passed', 'interrupted', 'not run']);
				});

				it('says what one running waits on and the upgrade that holds it, until its branch’s head moves and it ends (I-0459)', async () => {
					vi.useFakeTimers({
						toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date']
					});
					vi.setSystemTime(Date.parse(at(7)));
					const passed = suite({ ended: at(5), outcome: 'passed' });
					const deploying = (over: Record<string, unknown> = {}) =>
						stateJob({
							step: 'kluster deploy',
							state_steps: [rebased, passed, { ...deploy, started: at(6) }, checks],
							...over
						});
					const waits_on = {
						kind: 'kluster deploy',
						story: 'S-0041',
						commit: '90fea69aaaaabbbbb',
						since: at(6),
						held: '1.168.0'
					};
					const moved = 'story/S-0041 moved from 90fea69aaaaa to 77498debbbbb';
					const reason = `state job ${SJOB} on entering testing ended at its kluster deploy: ${moved}; flai moved nothing, so S-0041 stays in testing`;
					const headMoved = stateEnded({
						verdict: 'stopped',
						stopped_at: 'kluster deploy',
						outcome: 'head moved',
						reason,
						state_steps: [
							rebased,
							passed,
							{ ...deploy, started: at(6), ended: at(12), outcome: 'skipped', reason: moved },
							checks
						]
					});
					backend({
						item: testing,
						flow: addedStateFlow,
						resolveStatus: statuses(
							deploying({ waits_on }),
							deploying({ waits_on }),
							deploying(),
							headMoved
						),
						log
					});
					c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
					await flush();
					await flush();
					expect(shown('resolve-progress')).toBe('At kluster deploy, for 7s.');
					expect(shown('resolve-waits')).toBe(
						`Waits on the kluster deploy of S-0041 at 90fea69aaaaa since ${localTime(at(6))}, held for the upgrade to flai 1.168.0.`
					);
					// a job that waits on nothing says nothing of it
					await vi.advanceTimersByTimeAsync(2000);
					await flush();
					expect(document.querySelector('[data-testid="resolve-progress"]')).not.toBeNull();
					expect(document.querySelector('[data-testid="resolve-waits"]')).toBeNull();
					await vi.advanceTimersByTimeAsync(2000);
					await flush();
					const end = document.querySelector('[data-testid="resolve-end"]')!;
					expect(end.getAttribute('data-end')).toBe('head-moved');
					expect(end.textContent).toContain(
						'Ended as the branch’s head moved: nothing failed, and flai serve starts the job again at the new head'
					);
					expect(end.textContent).not.toContain('Not sent back');
					expect(end.querySelector('.text-danger')).toBeNull();
					expect(shown('resolve-reason')).toBe(reason);
					expect(document.querySelector('[data-testid="resolve-waits"]')).toBeNull();
					expect(rows().map(([o]) => o)).toEqual(['passed', 'passed', 'skipped', 'not run']);
				});

				it('shows one that ended for the story’s state on load, its log closed, and not one for another state', async () => {
					backend({
						item: testing,
						flow: addedStateFlow,
						resolveStatus: statuses(passedSkipping),
						log
					});
					c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
					await settle();
					const box = document.querySelector('[data-testid="resolve-job"]')!;
					expect(box.getAttribute('data-running')).toBe('false');
					expect(shown('resolve-end')).toContain('Stayed in testing');
					const feed = box.querySelector<HTMLDetailsElement>('[data-testid="log-feed"]')!;
					expect(feed.open).toBe(false);
					expect(feed.getAttribute('data-outcome')).toBe('passed');
					// the job was not followed: resolve.status was read once
					const reads = api.mock.calls.filter(([url]) => url === '/api/items/S-0041/resolve');
					expect(reads).toHaveLength(1);
					unmount(c);
					document.body.innerHTML = '';
					backend({
						item: { ...STORY, status: 'in-progress' },
						flow: addedStateFlow,
						resolveStatus: statuses(passedSkipping),
						log
					});
					c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
					await settle();
					expect(document.querySelector('[data-testid="resolve-job"]')).toBeNull();
				});

				// I-0421, ADR-0355: flai serve's resolve message on the live-events socket says a job of a
				// story started, and the page reads the story's job again while it follows none.
				describe('that starts while the page is open', () => {
					/** Stands in for the browser's WebSocket, as /api/events speaks through it. */
					class FakeWebSocket {
						static opened: FakeWebSocket[] = [];
						onmessage: ((e: { data: string }) => void) | null = null;
						constructor(public url: string) {
							FakeWebSocket.opened.push(this);
						}
						close() {}
						emit(message: object) {
							this.onmessage?.({ data: JSON.stringify(message) });
						}
					}
					const resolveMessage = (story: string, step: string) =>
						FakeWebSocket.opened.at(-1)!.emit({ type: 'resolve', story, step });
					const reads = () =>
						api.mock.calls.filter(([url]) => url === '/api/items/S-0041/resolve').length;
					beforeEach(() => {
						FakeWebSocket.opened = [];
						vi.stubGlobal('WebSocket', FakeWebSocket);
					});
					afterEach(() => {
						vi.unstubAllGlobals();
					});

					it('shows it on flai serve’s resolve message for the story, with no reload', async () => {
						let recorded = false;
						backend({
							item: testing,
							flow: addedStateFlow,
							resolveStatus: () => json({ id: 'S-0041', job: recorded ? stateJob() : undefined }),
							log
						});
						c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
						await settle();
						expect(document.querySelector('[data-testid="resolve-job"]')).toBeNull();
						recorded = true;
						resolveMessage('S-0041', 'state');
						await settle();
						const box = document.querySelector(
							'[data-testid="review-state-job"] [data-testid="resolve-job"]'
						)!;
						expect(box.getAttribute('data-running')).toBe('true');
						expect(box.textContent).toContain('Runs on entering testing');
						expect(shown('resolve-progress')).toMatch(/^At suite integration, for /);
					});

					it('reads nothing on a message for another story, nor while it follows a job', async () => {
						backend({ item: testing, flow: addedStateFlow, log });
						c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
						await settle();
						expect(reads()).toBe(1);
						resolveMessage('S-0042', 'state');
						await settle();
						expect(reads()).toBe(1);
						unmount(c);
						document.body.innerHTML = '';
						api.mockClear();
						backend({
							item: testing,
							flow: addedStateFlow,
							resolveStatus: statuses(stateJob()),
							log
						});
						c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
						await settle();
						// the load's read, and the first of the follow's
						expect(reads()).toBe(2);
						resolveMessage('S-0041', 'rebase');
						await settle();
						expect(reads()).toBe(2);
					});
				});

				// I-0438: a Rebase and resolve pressed while flai serve's job for the story's entry into
				// review runs is refused, and the page follows that job in place of the refusal alone.
				it('follows the entry job a Rebase and resolve is refused beside, with its step', async () => {
					const why = `flai serve runs no rebase and resolve for S-0041: flai serve's job ${SJOB} for S-0041's entry into review runs, rebasing its branch and running what review runs in its worktree, so no rebase and resolve starts beside it: ask again once it ended; its output is in ${SLOG}`;
					const refused = () => json({ error: why, refused: { id: 'S-0041', reason: why } }, 422);
					backend({ preview: held, resolve: refused, log });
					c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
					await settle();
					expect(document.querySelector('[data-testid="resolve-job"]')).toBeNull();
					// the job started after the page loaded
					const entry = stateJob({
						state: 'review',
						step: 'kluster deploy',
						state_steps: [
							rebased,
							suite({ ended: at(5), outcome: 'passed' }),
							{ ...deploy, started: at(6) },
							checks
						]
					});
					backend({ preview: held, resolve: refused, resolveStatus: statuses(entry), log });
					offer()!.click();
					await settle();
					expect(calls('/api/items/S-0041/resolve')).toHaveLength(1);
					const box = document.querySelector(
						'[data-testid="review-accept"] [data-testid="resolve-job"]'
					)!;
					expect(box.getAttribute('data-running')).toBe('true');
					expect(box.textContent).toContain('Runs on entering review');
					expect(shown('resolve-progress')).toMatch(/^At kluster deploy, for /);
					expect(shown('resolve-refused')).toBe(
						`Rebase and resolve did not start for S-0041 while this job runs. flai said: ${why}`
					);
					expect(rows().map(([o]) => o)).toEqual(['passed', 'passed', 'running', 'pending']);
					// the job is in place of the offer and its refusal
					expect(offer()).toBeNull();
					expect(document.querySelector('[data-testid="resolve-error"]')).toBeNull();
					expect(button('Accept').disabled).toBe(true);
				});

				it('shows one for the review state in the Acceptance section, and holds Accept while it runs', async () => {
					backend({ resolveStatus: statuses(stateJob({ state: 'review' })), log });
					c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
					await settle();
					const box = document.querySelector(
						'[data-testid="review-accept"] [data-testid="resolve-job"]'
					)!;
					expect(box.textContent).toContain('Runs on entering review');
					expect(shown('resolve-progress')).toMatch(/^At suite integration, for /);
					expect(document.querySelector('[data-testid="review-state-job"]')).toBeNull();
					expect(button('Accept').disabled).toBe(true);
				});
			});
		});
	});

	// ADR-0106: a branch that changes paths Claude Code protects is accepted by the operator only;
	// the page names the files and says so, and keeps the operator's Accept on.
	it('names the protected files and that only the operator accepts, and keeps Accept on', async () => {
		const sentence =
			'only the operator (alex) accepts S-0041: its branch changes paths Claude Code protects';
		backend({
			preview: {
				branch: 'story/S-0041',
				plan: null,
				protected: ['.claude/settings.json', '.mcp.json'],
				operator_only: sentence
			}
		});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		const box = document.querySelector('[data-testid="accept-protected"]')!;
		expect(box.textContent).toContain(sentence);
		expect([...box.querySelectorAll('li')].map((li) => li.textContent)).toEqual([
			'.claude/settings.json',
			'.mcp.json'
		]);
		expect(button('Accept').disabled).toBe(false);
	});

	// ADR-0301 §7, I-0420: a branch that changes the workflow file alone is accepted by the
	// operator only too; the box shows whenever operator_only is set, and names the file.
	it('names the workflow file and that only the operator accepts, with no protected path', async () => {
		const sentence =
			'only the operator (alex) accepts S-0041: its branch changes the workflow file design/workflows/board.md (ADR-0301 §7)';
		backend({
			preview: {
				branch: 'story/S-0041',
				plan: null,
				workflow_file: 'design/workflows/board.md',
				operator_only: sentence
			}
		});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		const box = document.querySelector('[data-testid="accept-protected"]')!;
		expect(box).not.toBeNull();
		expect(box.textContent).toContain(sentence);
		expect([...box.querySelectorAll('li')].map((li) => li.textContent)).toEqual([
			'design/workflows/board.md'
		]);
		expect(button('Accept').disabled).toBe(false);
	});

	it('lists the workflow file before the protected paths when the branch changes both', async () => {
		backend({
			preview: {
				branch: 'story/S-0041',
				plan: null,
				protected: ['.mcp.json'],
				workflow_file: 'design/workflows/board.md',
				operator_only:
					'only the operator (alex) accepts S-0041: its branch changes the workflow file design/workflows/board.md (ADR-0301 §7) and paths Claude Code protects'
			}
		});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		const box = document.querySelector('[data-testid="accept-protected"]')!;
		expect([...box.querySelectorAll('li')].map((li) => li.textContent)).toEqual([
			'design/workflows/board.md',
			'.mcp.json'
		]);
	});

	// ADR-0433 §7: the delegate's agreement to the protected files is a note, and its settings are
	// the operator's alone.
	describe('who may accept a story the delegate may agree to (S-1137)', () => {
		const at = '2027-01-01T12:00:00Z';
		const agreement = {
			state: 'stands',
			story: 'S-0041',
			thread: 'TH-1901',
			by: 'delegate',
			at,
			commit: 'abc',
			files: [{ path: '.mcp.json', mode: '100644', blob: 'def' }]
		};
		const files = { protected: ['.mcp.json'] };
		const KEY = 'roles.delegate.permissions.spend';
		const settingsOnly = `only the operator (alex) accepts S-0041: its branch changes the delegate's settings ${KEY} in system-flow.yaml (ADR-0433 §7)`;
		const box = (name: string) => document.querySelector(`[data-testid="${name}"]`);
		const listed = (name: string) =>
			[...box(name)!.querySelectorAll('li')].map((li) => li.textContent);
		const open = async (preview: Record<string, unknown>) => {
			backend({ preview: { branch: 'story/S-0041', plan: null, ...preview } });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			// the operator's own Accept works the same in every state
			expect(button('Accept').disabled).toBe(false);
		};

		it('notes who agreed and when, links the thread, and warns of nothing', async () => {
			await open({ ...files, agreement });
			expect(box('accept-protected')).toBeNull();
			expect(box('accept-agreed')!.querySelector('p')!.textContent).toBe(
				`The delegate agreed to this story's change of paths Claude Code protects, on ${localTime(at)}, on TH-1901`
			);
			expect(box('accept-agreed')!.querySelector('a')!.getAttribute('href')).toBe(
				'/threads?thread=TH-1901'
			);
			expect(listed('accept-agreed')).toEqual(['.mcp.json']);
			expect(box('accept-agreed')!.className).not.toContain('warn');
		});

		it('says the orchestrator accepts it too once the delegate agreed', async () => {
			const sentence =
				'the operator (alex) accepts S-0041, or the orchestrator once the delegate agreed: its branch changes paths Claude Code protects';
			await open({ ...files, operator_only: sentence });
			expect(box('accept-agreed')).toBeNull();
			expect(box('accept-protected')!.querySelector('p')!.textContent).toBe(sentence);
			expect(listed('accept-protected')).toEqual(['.mcp.json']);
		});

		it('keeps the workflow file’s warning beside the agreement, naming each file once', async () => {
			await open({
				...files,
				agreement,
				workflow_file: 'design/workflows/board.md',
				operator_only:
					'only the operator (alex) accepts S-0041: its branch changes the workflow file design/workflows/board.md (ADR-0301 §7)'
			});
			expect(listed('accept-protected')).toEqual(['design/workflows/board.md']);
			expect(listed('accept-agreed')).toEqual(['.mcp.json']);
		});

		it.each([
			['alone', {}, [KEY], null],
			['with a protected path', files, [KEY, '.mcp.json'], null],
			['with an agreement beside it', { ...files, agreement }, [KEY], ['.mcp.json']]
		])('warns of the delegate’s settings by key, %s', async (_, more, warned, agreed) => {
			await open({ ...more, delegate_settings: [KEY], operator_only: settingsOnly });
			expect(box('accept-protected')!.querySelector('p')!.textContent).toBe(settingsOnly);
			expect(listed('accept-protected')).toEqual(warned);
			if (agreed) expect(listed('accept-agreed')).toEqual(agreed);
			else expect(box('accept-agreed')).toBeNull();
		});

		it('draws no empty list for settings flai cannot read', async () => {
			await open({
				operator_only:
					"only the operator (alex) accepts S-0041: flai cannot tell whether its branch changes the delegate's settings (ADR-0433 §7)"
			});
			expect(box('accept-protected')!.textContent).toContain('flai cannot tell');
			expect(box('accept-protected')!.querySelector('ul')).toBeNull();
		});

		it('shows an agreement with a thread and no files, or with no thread, as it is', async () => {
			await open({ agreement: { state: 'stands', thread: 'TH-1901' } });
			expect(box('accept-agreed')!.querySelector('a')!.textContent).toBe('TH-1901');
			expect(box('accept-agreed')!.querySelector('ul')).toBeNull();
			unmount(c!);
			document.body.innerHTML = '';
			await open({ ...files, agreement: { state: 'stands', by: 'delegate', at } });
			expect(box('accept-agreed')!.textContent).toContain(`on ${localTime(at)}`);
			expect(box('accept-agreed')!.querySelector('a')).toBeNull();
		});
	});

	it('says nothing of protected paths when the branch changes none', async () => {
		backend({});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		expect(document.querySelector('[data-testid="accept-protected"]')).toBeNull();
		expect(document.body.textContent).not.toContain('only the operator');
		expect(button('Accept').disabled).toBe(false);
	});

	it('offers a research story for acceptance, with no release and what lands unreleased (ADR-0025)', async () => {
		backend({
			preview: {
				branch: 'story/S-0041',
				blockers: [],
				plan: {
					level: 'none',
					commits: ['a'],
					steps: [],
					skipped: 'S-0041 is research: its findings land on main and are pushed',
					unreleased: [{ component: 'flai', files: ['flai/x.go'] }]
				}
			}
		});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		const text = (document.body.textContent ?? '').replace(/\s+/g, ' ');
		expect(text).toContain('No release: S-0041 is research');
		expect(text).toContain('flai lands on main without a release (1 file)');
		expect(button('Accept').disabled).toBe(false);
	});

	it('sends a story back with a reason typed in the page', async () => {
		backend({});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		button('Send back').click();
		flushSync();
		expect(button('Send back to in-progress').disabled).toBe(true);
		const box = document.querySelector('textarea#send-back-reason') as HTMLTextAreaElement;
		box.value = 'the diff misses the docs';
		box.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
		button('Send back to in-progress').click();
		await settle();
		expect(JSON.parse(calls('/move')[0][1].body)).toEqual({
			to: 'in-progress',
			reason: 'the diff misses the docs'
		});
	});

	it('says so when the story is not in review, and offers nothing to accept', async () => {
		backend({ item: { ...STORY, status: 'in-progress' } });
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		expect(document.body.textContent).toContain('is in-progress, not in review');
		expect(button('Accept')).toBeUndefined();
	});

	// S-0758: the page reads a state's kind from the board, so a state the workflow adds is treated
	// by its kind, and the send-back goes where the workflow's send-back move goes.
	it('treats a story in a state added between in-progress and review as in progress', async () => {
		backend({ flow: addedStateFlow, item: { ...STORY, status: 'testing' } });
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		expect(document.body.textContent).toContain('is testing, not in review');
		expect(button('Accept')).toBeUndefined();
		expect(button('Send back')).toBeUndefined();
		const read = api.mock.calls.map((call) => String(call[0]));
		expect(read).toContain('/api/components?story=S-0041');
		expect(read.some((u) => u.endsWith('/acceptance'))).toBe(false);
	});

	it('sends a story back to the state the workflow’s send-back move names', async () => {
		backend({ flow: testingFlow });
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		button('Send back').click();
		flushSync();
		const box = document.querySelector('textarea#send-back-reason') as HTMLTextAreaElement;
		box.value = 'the tests miss a case';
		box.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
		button('Send back to doing').click();
		await settle();
		expect(JSON.parse(calls('/move')[0][1].body)).toEqual({
			to: 'doing',
			reason: 'the tests miss a case'
		});
	});

	it('shows why there is no diff when the story has no branch', async () => {
		backend({ diff: () => json({ error: 'S-0041 has no branch story/S-0041' }, 500) });
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		expect(document.body.textContent).toContain('has no branch story/S-0041');
	});

	// S-0442: a branch that changes one of the worktree's components offers the Components page
	// with the story picked; any other branch, or a catalogue flai cannot read, offers nothing.
	describe('Open in Components (S-0442)', () => {
		const component = (path: string, name: string) => ({
			project: 'flaiover',
			path,
			name,
			props: []
		});
		const catalogue = {
			catalogue: {
				projects: [
					{
						name: 'flaiover',
						path: 'flaiover',
						supported: true,
						components: [
							component('src/lib/components/Badge.svelte', 'Badge'),
							component('src/lib/components/Card.svelte', 'Card'),
							component('src/lib/components/Added.svelte', 'Added')
						]
					}
				]
			},
			status: { servers: [] }
		};
		const changing =
			(...paths: string[]) =>
			() =>
				json({ ...DIFF, files: paths.map((path) => ({ ...DIFF.files[0], path })) });
		const offer = () => document.querySelector('[data-testid="open-in-components"]');

		it('links to the Components page with the story picked and names the changed components', async () => {
			backend({
				diff: changing(
					'docs/a.md',
					'flaiover/src/lib/components/Card.svelte',
					'flaiover/src/lib/components/Added.svelte'
				),
				components: () => json(catalogue)
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(api.mock.calls.map((call) => call[0])).toContain('/api/components?story=S-0041');
			const link = [...(offer()?.querySelectorAll('a') ?? [])].find(
				(a) => a.textContent === 'Open in Components'
			);
			expect(link?.getAttribute('href')).toBe('/design/components?story=S-0041');
			expect(offer()?.textContent?.replace(/\s+/g, ' ')).toContain(
				'It changes the components Card, Added.'
			);
			expect(offer()?.textContent).not.toContain('Badge');
		});

		it('offers nothing when the branch changes no component', async () => {
			backend({ components: () => json(catalogue) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(api.mock.calls.map((call) => call[0])).toContain('/api/components?story=S-0041');
			expect(offer()).toBeNull();
			expect(document.body.textContent).not.toContain('Open in Components');
		});

		it('offers nothing, and shows no error, when the catalogue cannot be read', async () => {
			backend({
				diff: changing('flaiover/src/lib/components/Card.svelte'),
				components: () => json({ error: 'flai 1.55.1 cannot list the components' }, 502)
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(offer()).toBeNull();
			expect(document.body.textContent).not.toContain('cannot list the components');
			expect(document.querySelector('[role="alert"]')).toBeNull();
		});
	});

	describe('issues (S-0198)', () => {
		const issue = (id: string, over: Record<string, unknown> = {}) => ({
			id,
			title: `Title of ${id}`,
			class: 'defect',
			status: 'open',
			count: 1,
			path: `/repo/design/issues/${id}-slug.md`,
			stories: [],
			story: '',
			...over
		});
		const MAIN = [issue('I-0003'), issue('I-0004', { story: 'S-0050' })];
		const OWN = [issue('I-0012', { stories: ['S-0041'] })];
		const boxes = () =>
			[...document.querySelectorAll<HTMLInputElement>('[data-testid="issues-section"] input')].map(
				// the row's ID, a link or, for an issue only the branch holds, text (S-1053)
				(b) => [/I-\d{4}/.exec(b.closest('li')!.textContent ?? '')?.[0], b.checked]
			);
		const posted = () =>
			api.mock.calls
				.filter((c) => /\/api\/issues\/.*\/story$/.test(String(c[0])))
				.map((c) => String(c[0]));

		it('offers the story’s own issues checked, then the other open ones, and names the button for it', async () => {
			backend({ issues: MAIN, ownIssues: OWN });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(boxes()).toEqual([
				['I-0012', true],
				['I-0003', false]
			]);
			// I-0012 only the branch holds, as text (S-1053); main's I-0003 links to its document
			const link = document.querySelector('[data-testid="issues-section"] a')!;
			expect(link.textContent).toBe('I-0003');
			expect(link.getAttribute('href')).toBe('/docs/design/issues/I-0003-slug.md');
			expect(button('Accept').textContent?.trim()).toBe('Accept and Create Stories');
			expect(document.querySelector('[data-testid="accept-makes-stories"]')?.textContent).toContain(
				'I-0012'
			);
			document.querySelector<HTMLInputElement>('[data-testid="issues-section"] input')!.click();
			flushSync();
			expect(button('Accept').textContent?.trim()).toBe('Accept');
		});

		describe('links to the issues it names (S-1053)', () => {
			const idLinks = (el: Element) =>
				[...el.querySelectorAll('a[data-testid="id-link"]')].map((a) => [
					a.textContent,
					a.getAttribute('href')
				]);
			const plan = () => document.querySelector('[data-testid="accept-makes-stories"]')!;
			const inputs = () => [
				...document.querySelectorAll<HTMLInputElement>('[data-testid="issues-section"] input')
			];
			const OTHER = '/repo/wt/design/issues/I-0009-other.md';
			const MADE = {
				id: 'S-0060',
				title: 'Title of I-0012',
				issue: 'I-0012',
				committed: false,
				commit_error: 'index.lock exists'
			};

			it('links each issue main holds, in the release plan and the Issues list; one only the branch holds is text', async () => {
				// the branch's I-0009 reuses an ID main holds, for another document: main's link would
				// open the other issue
				backend({
					issues: [...MAIN, issue('I-0009')],
					ownIssues: [...OWN, issue('I-0009', { path: OTHER })]
				});
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				// the boxes: I-0009 and I-0012, the story's own, then main's I-0003
				inputs()[2].click();
				flushSync();
				expect(plan().textContent).toContain(
					'make a backlog story for each checked issue: I-0009, I-0012, I-0003.'
				);
				expect(idLinks(plan())).toEqual([['I-0003', '/go/I-0003']]);
				// the Issues list links main's I-0003 to its document; the branch's I-0009 and I-0012,
				// which main's /docs cannot show yet, are text
				const section = document.querySelector('[data-testid="issues-section"]')!;
				const rows = [...section.querySelectorAll('li')];
				expect(rows.map((li) => /I-\d{4}/.exec(li.textContent ?? '')?.[0])).toEqual([
					'I-0009',
					'I-0012',
					'I-0003'
				]);
				expect(
					rows.map((li) => {
						const a = li.querySelector('a');
						return a && [a.textContent, a.getAttribute('href')];
					})
				).toEqual([null, null, ['I-0003', '/docs/design/issues/I-0003-slug.md']]);
				expect(idLinks(section)).toEqual([]);
			});

			it('links the issue each story was made from, those none could be made for, and the IDs in flai’s reason', async () => {
				backend({
					issues: MAIN,
					ownIssues: OWN,
					issueStory: (id) =>
						id === 'I-0012'
							? json(MADE)
							: json({ error: 'I-0003 is already linked by open story S-0061' }, 400)
				});
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				inputs()[1].click();
				flushSync();
				button('Accept').click();
				await settle();
				const made = document.querySelector('[data-testid="issue-story-made"]')!;
				expect(made.textContent).toContain('Title of I-0012 from I-0012, in backlog.');
				expect(idLinks(made)).toEqual([['I-0012', '/go/I-0012']]);
				// a note that names no ID reads as it did
				expect(made.querySelector('[data-testid="log-text"]')!.textContent).toBe(
					'not committed: index.lock exists'
				);
				const failed = document.querySelector('[data-testid="issue-story-failed"]')!;
				expect(failed.textContent).toContain(
					'I-0003: I-0003 is already linked by open story S-0061'
				);
				expect(idLinks(failed)).toEqual([
					['I-0003', '/go/I-0003'],
					['I-0003', '/go/I-0003'],
					['S-0061', '/items/S-0061']
				]);
				// the reviewed story's own ID stays text
				expect(document.querySelector('[data-testid="id-link"][data-id="S-0041"]')).toBeNull();
				expect(document.body.textContent).toContain('S-0041 is accepted');
			});

			it('reads a reason that names no ID as it did', async () => {
				backend({
					issues: MAIN,
					ownIssues: OWN,
					issueStory: () => json({ error: 'the check refused it' }, 400)
				});
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				button('Accept').click();
				await settle();
				const failed = document.querySelector('[data-testid="issue-story-failed"]')!;
				const reason = failed.querySelector('li')!.textContent!.trim();
				expect(reason).toBe('I-0012: the check refused it');
				expect(idLinks(failed)).toEqual([['I-0012', '/go/I-0012']]);
			});
		});

		it('shows no issues section when there is none to offer', async () => {
			backend({ issues: [issue('I-0001', { status: 'closed' })] });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(document.querySelector('[data-testid="issues-section"]')).toBeNull();
			expect(button('Accept').textContent?.trim()).toBe('Accept');
		});

		it('accepts first, then makes a story for each checked issue, naming each that failed and why', async () => {
			backend({
				issues: MAIN,
				ownIssues: OWN,
				issueStory: (id) =>
					id === 'I-0012'
						? json({ id: 'S-0060', title: 'Title of I-0012', issue: id, committed: true })
						: json({ error: 'I-0003 is already linked by open story S-0061' }, 400)
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const second = document.querySelectorAll<HTMLInputElement>(
				'[data-testid="issues-section"] input'
			)[1];
			second.click();
			flushSync();
			button('Accept').click();
			await settle();
			const order = api.mock.calls.map((c) => String(c[0]));
			expect(order.indexOf('/api/items/S-0041/accept')).toBeLessThan(
				order.indexOf('/api/issues/I-0012/story')
			);
			expect(posted()).toEqual(['/api/issues/I-0012/story', '/api/issues/I-0003/story']);
			expect(JSON.parse(String(calls('/api/issues/I-0012/story')[0][1].body))).toEqual({});
			expect(document.querySelector('[data-testid="issue-story-made"]')?.textContent).toContain(
				'S-0060'
			);
			const failed = document.querySelector('[data-testid="issue-story-failed"]')!.textContent!;
			expect(failed).toContain('I-0003');
			expect(failed).toContain('already linked by open story S-0061');
			expect(failed).not.toContain('I-0012');
		});

		it('makes no story when the acceptance fails', async () => {
			backend({
				issues: MAIN,
				ownIssues: OWN,
				accept: () => ndjson([{ event: 'error', status: 500, error: 'rebase stopped' }])
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			button('Accept').click();
			await settle();
			expect(calls('/accept')).toHaveLength(1);
			expect(posted()).toEqual([]);
		});
	});

	describe('checks (S-0082)', () => {
		it('says checks are off, offers their Turn on and no run, and names no command', async () => {
			backend({
				settings: true,
				checksStatuses: [{ story: 'S-0041', running: false, checks_enabled: false }]
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const section = document.querySelector('[data-testid="checks-section"]')!;
			const off = section.querySelector('[data-testid="checks-off"]')!;
			expect(off.querySelector('code')?.textContent).toBe('checks');
			expect(off.textContent).toContain('is off for this project');
			const turnOn = off.querySelector<HTMLButtonElement>('[data-testid="action-button"]');
			expect(turnOn?.textContent).toContain('Turn on checks');
			expect(section.textContent).not.toContain('flai serve enable');
			expect(section.querySelector('[data-testid="checks-run"]')).toBeNull();
		});

		it('reads the checks again once their Turn on passes, and offers a run', async () => {
			backend({
				settings: true,
				checksStatuses: [
					{ story: 'S-0041', running: false, checks_enabled: false },
					{ story: 'S-0041', running: false, checks_enabled: true }
				],
				actions: () => json({ ok: true })
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const off = document.querySelector('[data-testid="checks-off"]')!;
			off.querySelector<HTMLButtonElement>('[data-testid="action-button"]')!.click();
			await settle();
			await settle();
			expect(document.querySelector('[data-testid="checks-off"]')).toBeNull();
			expect(document.querySelector('[data-testid="checks-run"]')).not.toBeNull();
		});

		it('shows a run that finished before this page was opened, not nothing', async () => {
			backend({
				checksStatuses: [
					{
						story: 'S-0041',
						running: false,
						checks_enabled: true,
						outcome: 'passed',
						started: '2026-09-22T00:00:00Z',
						ended: '2026-09-22T00:05:00Z',
						steps: [{ name: 'flai', command: 'scripts/flai-test.sh', exit: 0 }]
					}
				]
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const text = document.querySelector('[data-testid="checks-section"]')!.textContent!;
			expect(text).toContain('passed');
			expect(text).toContain('flai: ok');
			// the run's times in the local zone (S-0329): the tests run in New York, where midnight
			// in UTC is the evening before
			const summary = document.querySelector('[data-testid="checks-summary"]')!.textContent!;
			expect(summary.replace(/\s+/g, ' ')).toContain(
				'passed, started 2026-09-21 20:00 EDT, ended 2026-09-21 20:05 EDT.'
			);
		});

		// A live checksRun state, held here rather than in a fixed backend() array: watchChecks
		// polls checks.status in a loop of its own once a run is found active, at a pace this test
		// does not control, so the mock must answer from real state (flipped by the actions under
		// test) rather than a sequence indexed by call count. Everything else still goes through
		// the ordinary backend(). It answers only the story's own checks routes, so a request for
		// any other story's falls through to backend()'s answer: checks off, no run.
		function liveChecksBackend(initial: Record<string, unknown> = {}, story = 'S-0041') {
			backend({ item: { ...STORY, id: story } });
			const base = api.getMockImplementation()!;
			const route = `/api/items/${story}/checks`;
			let run: Record<string, unknown> = {
				story,
				running: false,
				checks_enabled: true,
				...initial
			};
			let tailSent = false;
			api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
				if (url.startsWith(`${route}/tail`)) {
					// A real flai checks.tail blocks server-side, for real time; a mock that answers
					// on the spot lets watchChecks's loop spin on nothing but resolved microtasks,
					// which starves the event loop before it ever runs settle()'s own timers. One
					// real tick keeps this test from hanging (found live, running this very test).
					await new Promise((r) => setTimeout(r, 0));
					if (!tailSent && run.running) {
						tailSent = true;
						return ndjson([
							{ event: 'line', text: `=== ${story} flai: scripts/flai-test.sh ===` },
							{ event: 'done', offset: 40, running: run.running }
						]);
					}
					return ndjson([{ event: 'done', offset: 40, running: run.running }]);
				}
				if (url === route && init?.method === 'POST') {
					const body = JSON.parse(init.body ?? '{}') as { action?: string };
					if (body.action === 'run') {
						run = {
							story,
							running: true,
							checks_enabled: true,
							current: 'flai',
							started: '2026-09-22T00:00:00Z'
						};
						tailSent = false;
					} else {
						run = { ...run, running: false, outcome: 'cancelled' };
					}
					return json(run);
				}
				if (url === route) return json(run);
				return base(url, init);
			});
			return {
				end: (outcome: string, steps: unknown[]) => {
					run = { ...run, running: false, outcome, ended: '2026-09-22T00:01:00Z' };
					if (steps.length) run.steps = steps;
				}
			};
		}

		it('runs checks: live output while running, the outcome once the run ends', async () => {
			const live = liveChecksBackend();
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			document.querySelector<HTMLButtonElement>('[data-testid="checks-run"]')!.click();
			await settle();
			expect(document.querySelector('[data-testid="checks-section"]')!.textContent).toContain(
				'scripts/flai-test.sh'
			);
			live.end('passed', [{ name: 'flai', command: 'scripts/flai-test.sh', exit: 0 }]);
			await settle();
			await settle();
			expect(calls('/checks')[0][1]).toMatchObject({
				method: 'POST',
				body: JSON.stringify({ action: 'run' })
			});
			const text = document.querySelector('[data-testid="checks-section"]')!.textContent!;
			expect(text).toContain('scripts/flai-test.sh');
			expect(text).toContain('passed');
		});

		it('cancels a running run', async () => {
			liveChecksBackend({ running: true, current: 'flai', started: '2026-09-22T00:00:00Z' });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(document.querySelector('[data-testid="checks-run"]')).toBeNull();
			const summary = document.querySelector('[data-testid="checks-summary"]')!.textContent!;
			expect(summary.replace(/\s+/g, ' ')).toContain(
				'running, at its flai check, started 2026-09-21 20:00 EDT.'
			);
			document.querySelector<HTMLButtonElement>('[data-testid="checks-cancel"]')!.click();
			await settle();
			expect(calls('/checks')[0][1]).toMatchObject({
				method: 'POST',
				body: JSON.stringify({ action: 'cancel' })
			});
			expect(document.querySelector('[data-testid="checks-section"]')!.textContent).toContain(
				'cancelled'
			);
		});

		// S-0887 (ADR-0341 §3): the panel reads, runs, cancels, and tails the story's own checks
		// routes, which api() tags with the open project; checks.test.ts proves a route answers
		// that project's run of the story alone.
		it("shows its story's own status and log, and runs and cancels on that story's route", async () => {
			liveChecksBackend({}, 'S-0007');
			c = mount(Review, { target: document.body, props: { id: 'S-0007' } });
			await settle();
			document.querySelector<HTMLButtonElement>('[data-testid="checks-run"]')!.click();
			await settle();
			expect(document.querySelector('[data-testid="checks-summary"]')!.textContent).toContain(
				'running, at its flai check'
			);
			expect(document.querySelector('[data-testid="checks-output"]')!.textContent).toContain(
				'=== S-0007 flai: scripts/flai-test.sh ==='
			);
			document.querySelector<HTMLButtonElement>('[data-testid="checks-cancel"]')!.click();
			await settle();
			expect(document.querySelector('[data-testid="checks-summary"]')!.textContent).toContain(
				'cancelled'
			);

			const checks = api.mock.calls
				.map((call) => String(call[0]))
				.filter((u) => u.includes('/checks'));
			expect(checks.some((u) => u.startsWith('/api/items/S-0007/checks/tail?from='))).toBe(true);
			expect(checks.every((u) => u.startsWith('/api/items/S-0007/checks'))).toBe(true);
			expect(
				calls('/checks').map((call) => [call[0], (call[1] as { body?: string }).body])
			).toEqual([
				['/api/items/S-0007/checks', JSON.stringify({ action: 'run' })],
				['/api/items/S-0007/checks', JSON.stringify({ action: 'cancel' })]
			]);
		});

		it('shows what flai said when a run could not be started', async () => {
			backend({
				checksStatuses: [{ story: 'S-0041', running: false, checks_enabled: true }],
				checksRun: () => json({ error: 'a checks run for S-0041 is already active (pid 123)' }, 409)
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			document.querySelector<HTMLButtonElement>('[data-testid="checks-run"]')!.click();
			await settle();
			expect(document.querySelector('[data-testid="checks-error"]')!.textContent).toContain(
				'already active'
			);
		});

		// S-0921 (ADR-0357 §4): a run is running, passed, or failed, in words and colour, a run that
		// timed out or was interrupted counting as failed
		it('shows a run that failed, timed out, or was interrupted as failed, in red', async () => {
			for (const outcome of ['failed', 'timed-out', 'interrupted']) {
				backend({
					checksStatuses: [
						{
							story: 'S-0041',
							running: false,
							checks_enabled: true,
							outcome,
							started: '2026-09-22T00:00:00Z',
							ended: '2026-09-22T00:05:00Z'
						}
					]
				});
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				const summary = document.querySelector<HTMLElement>('[data-testid="checks-summary"]')!;
				expect(summary.dataset.state).toBe('failed');
				expect(summary.className).toContain('text-danger');
				expect(summary.textContent!.replace(/\s+/g, ' ').trim()).toMatch(
					outcome === 'failed' ? /^failed, started / : new RegExp(`^failed: ${outcome}, started `)
				);
				expect(summary.querySelector('[data-testid="agent-dot"]')).toBeNull();
				unmount(c);
				c = undefined;
				document.body.innerHTML = '';
			}
		});

		// S-0921 (ADR-0357 §2, §4): flai serve says as a checks run or a kluster job of the story
		// starts, moves on, and ends, wherever it was asked for, and the page reads the checks status
		// and the namespace again: a run that starts after load shows, is followed, and its log's pane,
		// open while it runs, folds once it ended.
		describe('that starts while the page is open (S-0921)', () => {
			/** Stands in for the browser's WebSocket, as /api/events speaks through it. */
			class FakeWebSocket {
				static opened: FakeWebSocket[] = [];
				onmessage: ((e: { data: string }) => void) | null = null;
				constructor(public url: string) {
					FakeWebSocket.opened.push(this);
				}
				close() {}
				emit(message: object) {
					this.onmessage?.({ data: JSON.stringify(message) });
				}
			}
			const message = (m: object) => FakeWebSocket.opened.at(-1)!.emit(m);
			// the page reads again once a burst of messages settled
			const gathered = async () => {
				await new Promise((r) => setTimeout(r, GATHER_MS + 50));
				await settle();
			};
			const HEAD = 'c0ffee000000000000000000000000000000beef';
			const atHead = { commit: HEAD, head: HEAD, at_head: true, exact: true };
			const LOG = '.flai-cache/checks/S-0041-20261209T120000Z.log';
			const STARTED = '2026-12-09T12:00:00Z';
			const DEPLOYED = {
				commit: HEAD,
				outcome: 'passed',
				job: 'deploy',
				said: 'passed',
				asked_by: 'flai serve',
				started_at: '2026-12-09T11:50:00Z',
				ended_at: '2026-12-09T11:55:00Z',
				steps: [
					{ name: 'deploy', outcome: 'passed', log: '.flai-cache/kluster/logs/s-0041/deploy.log' }
				],
				head: atHead,
				passed_at_head: true
			};
			const DEPLOYING = {
				...DEPLOYED,
				outcome: 'running',
				said: 'is still running',
				ended_at: undefined,
				steps: [
					{ name: 'build', outcome: 'running', log: '.flai-cache/kluster/logs/s-0041/build.log' }
				],
				passed_at_head: false
			};
			const report = (deploy: unknown) => ({
				report: {
					story: 'S-0041',
					commit: HEAD,
					base: 'main',
					ran_at: '2026-12-09T11:00:00Z',
					duration_ms: 1000,
					passed: true,
					steps: [{ name: 'rebase', state: 'passed', duration_ms: 3 }],
					kluster: {
						applies: true,
						story: 'S-0041',
						namespace: 's-0041',
						head: HEAD,
						checks_on: true,
						deploy,
						passed: false
					}
				}
			});
			beforeEach(() => {
				FakeWebSocket.opened = [];
				vi.stubGlobal('WebSocket', FakeWebSocket);
			});
			afterEach(() => {
				vi.unstubAllGlobals();
			});

			/** The story's checks status and its namespace as the test sets them, and the run's log. */
			function elsewhere() {
				const state = {
					run: { story: 'S-0041', running: false, checks_enabled: true } as Record<string, unknown>,
					deploy: DEPLOYED as unknown
				};
				backend({ verify: () => json(report(state.deploy)) });
				const base = api.getMockImplementation()!;
				api.mockImplementation(async (url: string, init?: { method?: string }) => {
					if (url === '/api/items/S-0041/checks' && !init?.method) return json(state.run);
					if (url.startsWith('/api/log?')) {
						const q = new URLSearchParams(url.slice('/api/log?'.length));
						const [path, offset] = [q.get('path') ?? '', Number(q.get('offset'))];
						const text = path === LOG ? 'check flai running\n' : '';
						const part = offset ? '' : text;
						return json({
							path,
							exists: true,
							offset,
							next: offset + part.length,
							size: text.length,
							text: part
						});
					}
					return base(url, init);
				});
				return state;
			}
			const q = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
			const feed = () => q('checks-log')!.querySelector<HTMLDetailsElement>('details')!;
			const row = (kind: string) =>
				document.querySelector<HTMLElement>(`[data-testid="kluster-run"][data-kind="${kind}"]`)!;
			const checksReads = () =>
				api.mock.calls.filter(([url, init]) => url === '/api/items/S-0041/checks' && !init).length;

			it('shows a run that starts after load on flai serve’s checks message, running, with its log open and live', async () => {
				const state = elsewhere();
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(q('checks-summary')).toBeNull();
				expect(row('checks')).toBeNull();
				const reads = checksReads();
				// a message for another story reads nothing again
				message({ type: 'checks', story: 'S-0042', step: 'started' });
				await gathered();
				expect(checksReads()).toBe(reads);

				state.run = {
					story: 'S-0041',
					running: true,
					checks_enabled: true,
					current: 'flai',
					started: STARTED,
					log: LOG,
					asked_by: 'flai serve',
					namespace: 's-0041',
					commit: HEAD
				};
				message({ type: 'checks', story: 'S-0041', step: 'started' });
				await gathered();
				const summary = q('checks-summary')!;
				expect(summary.dataset.state).toBe('running');
				expect(summary.className).toContain('text-info');
				expect(summary.textContent!.replace(/\s+/g, ' ')).toContain('running, at its flai check');
				const dot = summary.querySelector<HTMLElement>('[data-testid="agent-dot"]')!;
				expect(dot.dataset.indicator).toBe('checking');
				expect(dot.className).toContain('animate-pulse');
				expect(q('checks-asked-by')!.textContent).toContain('Asked by flai serve.');
				expect(q('checks-cancel')).not.toBeNull();
				// its log is a LogFeed read through log.read, open and followed live
				expect(feed().open).toBe(true);
				expect(feed().textContent).toContain('· live');
				expect(q('log-feed-text')!.textContent).toContain('check flai running');
				expect(q('checks-output')).toBeNull();
				// the namespace's checks row runs too, with the checking dot
				expect(row('checks').dataset.state).toBe('running');
				expect(row('checks').textContent).toContain('running, at its flai check');
				const rowDot = row('checks').querySelector<HTMLElement>('[data-testid="agent-dot"]')!;
				expect(rowDot.dataset.indicator).toBe('checking');
			});

			it('shows the run passed once flai serve says it ended, and folds its log', async () => {
				const state = elsewhere();
				state.run = {
					story: 'S-0041',
					running: true,
					checks_enabled: true,
					current: 'flai',
					started: STARTED,
					log: LOG,
					namespace: 's-0041',
					commit: HEAD
				};
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(feed().open).toBe(true);

				state.run = {
					...state.run,
					running: false,
					current: undefined,
					outcome: 'passed',
					ended: '2026-12-09T12:05:00Z'
				};
				message({ type: 'checks', story: 'S-0041', step: 'ended' });
				await gathered();
				const summary = q('checks-summary')!;
				expect(summary.dataset.state).toBe('passed');
				expect(summary.className).toContain('text-good-strong');
				expect(summary.textContent!.replace(/\s+/g, ' ')).toContain('passed, started');
				expect(summary.querySelector('[data-testid="agent-dot"]')).toBeNull();
				expect(feed().open).toBe(false);
				expect(feed().textContent).not.toContain('· live');
				expect(q('checks-run')).not.toBeNull();
				// the reader opens it again
				feed().open = true;
				feed().dispatchEvent(new Event('toggle'));
				await settle();
				expect(q('log-feed-text')!.textContent).toContain('check flai running');
			});

			it('shows a deploy that starts after load on flai serve’s kluster message, running, with the deploying dot', async () => {
				const state = elsewhere();
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(row('deploy').dataset.state).toBe('passed');
				expect(row('deploy').querySelector('[data-testid="agent-dot"]')).toBeNull();

				state.deploy = DEPLOYING;
				message({ type: 'kluster', story: 'S-0041', kind: 'deploy', step: 'started' });
				await gathered();
				expect(row('deploy').dataset.state).toBe('running');
				const outcome = row('deploy').querySelector<HTMLElement>(
					'[data-testid="kluster-run-outcome"]'
				)!;
				expect(outcome.className).toContain('text-info');
				expect(outcome.textContent).toContain('running, at its build step');
				const dot = row('deploy').querySelector<HTMLElement>('[data-testid="agent-dot"]')!;
				expect(dot.dataset.indicator).toBe('deploying');

				state.deploy = { ...DEPLOYED, outcome: 'failed', said: 'failed at the build step' };
				message({ type: 'kluster', story: 'S-0041', kind: 'deploy', step: 'ended' });
				await gathered();
				expect(row('deploy').dataset.state).toBe('failed');
				expect(row('deploy').querySelector('[data-testid="agent-dot"]')).toBeNull();
			});
		});
	});

	describe('verification (S-0270)', () => {
		const REPORT = {
			story: 'S-0041',
			commit: '0123456789abcdef0123',
			base: 'main',
			ran_at: '2026-10-06T22:00:00Z',
			duration_ms: 42100,
			duration: '42.1s',
			passed: true,
			steps: [
				{ name: 'rebase', state: 'passed', duration_ms: 3, duration: '3ms' },
				{ name: 'check', state: 'passed', duration_ms: 1500, duration: '1.5s' },
				{ name: 'flaiover', tier: true, state: 'passed', duration_ms: 40000, duration: '40s' }
			]
		};
		const section = () => document.querySelector('[data-testid="verify-section"]');
		const steps = () =>
			[...document.querySelectorAll('[data-testid="verify-step"]')].map((li) =>
				(li.textContent ?? '').replace(/\s+/g, ' ').trim()
			);

		it('shows a stored passing result: the outcome, the commit and when, each step’s state and duration', async () => {
			backend({ verify: () => json({ report: REPORT }) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const summary = document.querySelector('[data-testid="verify-summary"]')!.textContent!;
			expect(summary).toContain('Passed every step');
			expect(summary).toContain('0123456789ab');
			expect(summary).not.toContain('0123456789abcdef');
			// when it ran, in the local zone (S-0329): the tests run in New York
			expect(summary).toContain('2026-10-06 18:00 EDT');
			expect(summary).not.toContain('2026-10-06T22:00:00Z');
			expect(steps()).toEqual([
				'passed rebase 3ms',
				'passed check 1.5s',
				'passed flaiover tier 40s'
			]);
			expect(section()!.querySelector('button')).toBeNull();
			expect(section()!.querySelector('[data-testid="verify-notes"]')).toBeNull();
		});

		it('shows where a failing result stopped, the failed step’s findings, and the notes apart', async () => {
			backend({
				verify: () =>
					json({
						report: {
							...REPORT,
							passed: false,
							stopped_at: 'flaiover',
							steps: [
								REPORT.steps[0],
								REPORT.steps[1],
								{
									name: 'flaiover',
									tier: true,
									state: 'failed',
									duration_ms: 40000,
									duration: '40s',
									findings: [
										{
											name: 'Review > shows it',
											path: 'flaiover/src/lib/x.test.ts',
											line: 12,
											message: 'expected 1 to be 2'
										}
									]
								},
								{ name: 'flai', tier: true, state: 'not-reached', duration_ms: 0 }
							],
							notes: [
								{
									rule: 'stale-narrative',
									level: 'warning',
									path: 'wip/agents/S-0001.md',
									message: 'not touched in a week'
								}
							]
						}
					})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(document.querySelector('[data-testid="verify-summary"]')!.textContent).toContain(
				'Stopped at flaiover'
			);
			const rows = steps();
			expect(rows[2]).toContain('failed flaiover tier 40s');
			expect(rows[2]).toContain(
				'flaiover/src/lib/x.test.ts:12 Review > shows it: expected 1 to be 2'
			);
			expect(rows[3]).toBe('not reached flai tier');
			expect(rows[0]).toBe('passed rebase 3ms');
			const notes = section()!.querySelector('[data-testid="verify-notes"]')!;
			expect(notes.tagName).toBe('DETAILS');
			const noteText = (notes.textContent ?? '').replace(/\s+/g, ' ');
			expect(noteText).toContain('1 note from flai check outside the story');
			expect(noteText).toContain('wip/agents/S-0001.md stale-narrative: warning: not touched');
			expect(rows.join(' ')).not.toContain('stale-narrative');
		});

		// I-0384: after a sync moved the head, the last report is from before it, and a close-out runs
		// at the new head; the row said only the old failure.
		const JOB = {
			id: 'S-0041-j2',
			started: '2026-10-06T23:00:00Z',
			head: 'fedcba9876543210fedc',
			step: 'flai verify'
		};
		const RUNNING =
			'Close-out running at fedcba987654: job S-0041-j2, at flai verify, since 2026-10-06 19:00 EDT.';
		const note = (id: string) =>
			document.querySelector(`[data-testid="${id}"]`)?.textContent?.replace(/\s+/g, ' ').trim();

		it('says a failed report is from before the head moved, beside the close-out running at the new head (I-0384)', async () => {
			backend({
				verify: () =>
					json({
						report: {
							...REPORT,
							passed: false,
							stopped_at: 'sync',
							moved: true,
							running: JOB
						}
					})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(note('verify-summary')).toContain('Stopped at sync');
			expect(note('verify-moved')).toBe(
				'This report is from before the head moved to fedcba987654.'
			);
			expect(note('verify-running')).toBe(RUNNING);
			expect(steps()).toHaveLength(3);
		});

		it('says only that a close-out runs while the story has no report yet (I-0384)', async () => {
			backend({ verify: () => json({ report: { story: 'S-0041', running: JOB } }) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(note('verify-summary')).toBe('No flai verify result yet.');
			expect(note('verify-running')).toBe(RUNNING);
			expect(note('verify-moved')).toBeUndefined();
			expect(steps()).toEqual([]);
		});

		it('notes neither at a report at the head with no close-out running', async () => {
			backend({ verify: () => json({ report: REPORT }) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(note('verify-moved')).toBeUndefined();
			expect(note('verify-running')).toBeUndefined();
		});

		it('says the preview is as of the last finished flai verify while a close-out runs, and leaves Accept to the blockers (I-0384)', async () => {
			const why =
				"close-out job job-7 runs at S-0041's head abc1234, at its step flai verify; this preview is as of S-0041's last finished flai verify, at 0123456, until the job ends (I-0384)";
			backend({
				preview: {
					branch: 'story/S-0041',
					blockers: [],
					plan: null,
					verify_running: { ...JOB, id: 'job-7', head: 'abc1234' },
					verify_running_why: why
				}
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(note('preview-verify-running')).toBe(why);
			expect(button('Accept').disabled).toBe(false);
		});

		it('groups the tiers by suite under the steps, and names what the next moves need (S-0814)', async () => {
			backend({
				verify: () =>
					json({
						report: {
							...REPORT,
							steps: [
								...REPORT.steps,
								{ name: 'vitest', tier: true, state: 'passed', duration_ms: 9000, duration: '9s' }
							],
							suite_tiers: [
								{ name: 'flaiover', tiers: ['flaiover', 'vitest'], passed: true, at: REPORT.commit }
							],
							next: [{ to: 'review', severity: 'refuse', suites: ['flaiover', 'integration'] }],
							unpassed: [{ name: 'integration', why: 'not-run' }]
						}
					})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(steps()).toEqual([
				'passed rebase 3ms',
				'passed check 1.5s',
				'passed flaiover tier 40s',
				'passed vitest tier 9s'
			]);
			const suites = [...section()!.querySelectorAll('[data-testid="verify-suite"]')];
			expect(suites.map((s) => s.getAttribute('data-suite'))).toEqual(['flaiover']);
			expect(suites[0].querySelectorAll('[data-testid="verify-step"]')).toHaveLength(2);
			// the space after a comma between the suites is the row's gap, not text
			expect(note('verify-need')?.replace(/,(?=\S)/g, ', ')).toBe(
				'Moving to review needs: flaiover passed at the head, integration not run (refused until they pass)'
			);
		});

		it('draws a report with no suites as it did before them (S-0814)', async () => {
			backend({ verify: () => json({ report: REPORT }) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(section()!.querySelector('[data-testid="verify-suite"]')).toBeNull();
			expect(note('verify-need')).toBeUndefined();
			expect(steps()).toEqual([
				'passed rebase 3ms',
				'passed check 1.5s',
				'passed flaiover tier 40s'
			]);
		});

		it('shows nothing and no error when the story has no result', async () => {
			backend({});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(api.mock.calls.map((call) => call[0])).toContain('/api/items/S-0041/verify');
			expect(section()).toBeNull();
			expect(document.body.textContent).not.toContain('Verification');
			expect(document.querySelector('[role="alert"]')).toBeNull();
		});
	});

	describe('the kluster namespace beside the criteria (S-0662)', () => {
		const HEAD = 'c0ffee000000000000000000000000000000beef';
		const OLDER = '0dd000000000000000000000000000000000c0de';
		const atHead = { commit: HEAD, head: HEAD, at_head: true, exact: true };
		const DEPLOY = {
			commit: HEAD,
			outcome: 'passed',
			job: 'deploy',
			said: 'passed',
			asked_by: 'agent-S-0041',
			started_at: '2026-11-13T09:29:00Z',
			ended_at: '2026-11-13T09:30:00Z',
			steps: [
				{ name: 'deploy', outcome: 'passed', log: '.flai-cache/kluster/logs/s-0041/deploy.log' }
			],
			head: atHead,
			passed_at_head: true
		};
		const CHECKS = {
			commit: HEAD,
			outcome: 'passed',
			log: '.flai-cache/checks/S-0041.log',
			head: atHead,
			passed_at_head: true
		};
		const KLUSTER = {
			applies: true,
			story: 'S-0041',
			namespace: 's-0041',
			head: HEAD,
			checks_on: true,
			deploy: DEPLOY,
			checks: CHECKS,
			passed: true
		};
		const REPORT = {
			story: 'S-0041',
			commit: HEAD,
			base: 'main',
			ran_at: '2026-11-13T09:00:00Z',
			duration_ms: 1000,
			passed: true,
			steps: [{ name: 'rebase', state: 'passed', duration_ms: 3 }]
		};
		const withKluster = (kluster: unknown) => () => json({ report: { ...REPORT, kluster } });
		const evidence = () =>
			document.querySelector('#review-criteria [data-testid="kluster-evidence"]');
		const runs = () =>
			[...document.querySelectorAll('[data-testid="kluster-run"]')].map((li) =>
				(li.textContent ?? '').replace(/\s+/g, ' ').trim()
			);
		const hrefOf = (a: Element) => [a.textContent, a.getAttribute('href')];
		const links = () => [...document.querySelectorAll('[data-testid="kluster-log"]')].map(hrefOf);

		it('shows the deploy and checks run that passed at the head, each linking its log', async () => {
			backend({ verify: withKluster(KLUSTER) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(evidence()!.textContent).toContain('Namespace s-0041');
			const headline = document.querySelector('[data-testid="kluster-headline"]')!;
			expect(headline.textContent!.trim()).toBe(
				'Its namespace is deployed and checked at the head c0ffee000000.'
			);
			expect(headline.className).toContain('text-good');
			// when it ended, in the local zone: the tests run in New York
			expect(runs()).toEqual([
				"Deploy c0ffee000000 passed asked by agent-S-0041, ended 2026-11-13 04:30 EST at the head its steps' logs",
				'Checks c0ffee000000 passed who asked is not recorded at the head its log'
			]);
			expect(links()).toEqual([
				["its steps' logs", '/ops/deployments#logs'],
				['its log', '#review-checks']
			]);
			expect(document.getElementById('review-checks')).not.toBeNull();
		});

		it('says why a deploy and checks run at an older commit are not at the head', async () => {
			const why =
				'1 path outside design, docs, and wip changed from 0dd000000000 to the head c0ffee000000, such as flai/cmd/verify.go';
			const older = {
				commit: OLDER,
				head: HEAD,
				at_head: false,
				outside: ['flai/cmd/verify.go'],
				why
			};
			backend({
				verify: withKluster({
					...KLUSTER,
					passed: false,
					deploy: { ...DEPLOY, commit: OLDER, head: older, passed_at_head: false },
					checks: { ...CHECKS, commit: OLDER, head: older, passed_at_head: false }
				})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const headline = document.querySelector('[data-testid="kluster-headline"]')!;
			expect(headline.textContent!.trim()).toBe(
				'Its namespace is not deployed and checked at the head c0ffee000000.'
			);
			expect(headline.className).toContain('text-danger');
			const [deploy, checks] = runs();
			expect(deploy).toContain('Deploy 0dd000000000 passed');
			expect(deploy).toContain(`not at the head: ${why}`);
			expect(checks).toContain('Checks 0dd000000000 passed');
			expect(checks).toContain(`not at the head: ${why}`);
			const paras = [...evidence()!.querySelectorAll('p')];
			const head = paras.find((p) => p.textContent?.startsWith('not at the head'))!;
			expect(head.className).toContain('text-warn');
		});

		it('shows a failed deploy with its failed step’s log, and a checks run that has not ended', async () => {
			backend({
				verify: withKluster({
					...KLUSTER,
					passed: false,
					deploy: {
						...DEPLOY,
						outcome: 'failed',
						said: 'failed at the deploy step',
						failed_step: 'deploy',
						exit_code: 1,
						asked_by: 'flai serve',
						passed_at_head: false
					},
					checks: undefined
				})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(runs()).toEqual([
				"Deploy c0ffee000000 failed at the deploy step asked by flai serve, ended 2026-11-13 04:30 EST at the head the deploy step's log"
			]);
			const spans = [...evidence()!.querySelectorAll('span')];
			const outcome = spans.find((s) => s.textContent === 'failed at the deploy step')!;
			expect(outcome.className).toContain('text-danger');
			expect(evidence()!.textContent).toContain(
				'No checks run against it has ended since its deploy.'
			);
			expect(links()).toEqual([["the deploy step's log", '/ops/deployments#logs']]);
		});

		it('links a checks log only while the page shows its Checks section', async () => {
			backend({ item: { ...STORY, status: 'in-progress' }, verify: withKluster(KLUSTER) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(document.getElementById('review-checks')).toBeNull();
			expect(runs()[1]).toContain('Checks c0ffee000000 passed');
			expect(links()).toEqual([["its steps' logs", '/ops/deployments#logs']]);
		});

		it('shows nothing of a namespace when the report has no kluster part, or there is no report', async () => {
			backend({ verify: () => json({ report: REPORT }) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(document.querySelector('[data-testid="verify-section"]')).not.toBeNull();
			expect(evidence()).toBeNull();
			expect(document.body.textContent).not.toContain('Namespace');
			unmount(c!);
			document.body.innerHTML = '';
			backend({ verify: withKluster({ ...KLUSTER, applies: false, why: 'off' }) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(evidence()).toBeNull();
			unmount(c!);
			document.body.innerHTML = '';
			backend({});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(evidence()).toBeNull();
		});
	});

	describe('the pull request (S-0394)', () => {
		const PULL_REQUEST = {
			story: 'S-0041',
			pull_request: 7,
			url: 'https://github.com/bytepunx/system-flow/pull/7',
			head_sha: '0123456789abcdef0123456789abcdef01234567',
			read_at: '2026-10-17T10:00:00Z',
			checks: [
				{
					name: 'flai',
					state: 'failed',
					url: 'https://github.com/bytepunx/system-flow/actions/runs/1',
					summary: 'go test failed',
					since: '2026-10-17T09:58:00Z'
				}
			],
			reviews: [
				{
					author: 'alex',
					state: 'changes-requested',
					url: 'https://github.com/bytepunx/system-flow/pull/7#pullrequestreview-1'
				}
			]
		};
		const section = () => document.querySelector('[data-testid="forge-status"]');

		it('shows the link to it, each required check, and each review, after the checks', async () => {
			backend({ forge: () => json({ story: 'S-0041', pull_request: PULL_REQUEST }) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(api.mock.calls.map((call) => call[0])).toContain('/api/items/S-0041/forge');
			const checks = document.querySelector('[data-testid="checks-section"]')!;
			expect(checks.nextElementSibling).toBe(section());
			const link = section()!.querySelector<HTMLAnchorElement>('h2 a')!;
			expect(link.textContent!.trim()).toBe('Pull request #7');
			expect(link.getAttribute('href')).toBe(PULL_REQUEST.url);
			const check = section()!.querySelector('[data-check="flai"]')!;
			expect(check.textContent).toContain('failed');
			expect(check.textContent).toContain('go test failed');
			expect(check.querySelector('a')!.getAttribute('href')).toBe(PULL_REQUEST.checks[0].url);
			const review = section()!.querySelector('[data-review="alex"]')!;
			expect(review.textContent).toContain('changes requested');
			expect(review.querySelector('a')!.getAttribute('href')).toBe(PULL_REQUEST.reviews[0].url);
		});

		it('shows nothing for a story with none, nor when it cannot be read', async () => {
			backend({});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(section()).toBeNull();
			unmount(c!);
			document.body.innerHTML = '';
			backend({ forge: () => json({ error: 'no flai connected' }, 503) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(section()).toBeNull();
			expect(document.querySelector('[data-testid="checks-section"]')).not.toBeNull();
		});

		// S-1042: while a push is due, Push to the forge shows in the section, even before a pull
		// request is read, with what the last push did.
		it('offers Push to the forge on a story with a push due and no pull request', async () => {
			backend({
				forge: () =>
					json({
						story: 'S-0041',
						pull_request: null,
						push: {
							outcome: 'failed',
							reason: 'the forge refused the token',
							at: '2026-10-17T10:00:00Z'
						},
						push_due: true,
						actions: [
							{
								method: 'forge.push',
								params: { id: 'S-0041' },
								label: 'Push to the forge',
								follow: { kind: 'run' },
								host_action: 'forge',
								enabled: true
							}
						]
					})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(section()).not.toBeNull();
			const buttons = [
				...section()!.querySelectorAll(
					'[data-testid="forge-push-actions"] [data-testid="action-button"]'
				)
			].map((b) => b.textContent!.trim());
			expect(buttons).toEqual(['Push to the forge']);
			expect(section()!.querySelector('[data-testid="forge-push"]')!.textContent).toContain(
				'the forge refused the token'
			);
			expect(section()!.querySelector('[data-testid="forge-no-pull-request"]')).not.toBeNull();
			expect(section()!.querySelector('h2 a')).toBeNull();
		});
	});

	// ADR-0169: under pull-request acceptance the confirmation lists what the pull request holds
	// acceptance on, by kind, from the preview's forge_blockers, each of which is in blockers too.
	describe('the pull request’s blockers (S-0395)', () => {
		const PR = 'https://github.com/bytepunx/system-flow/pull/7';
		const FORGE = [
			{
				code: 'check_failing',
				name: 'lint',
				url: 'https://ci/lint',
				message:
					"S-0041's pull request #7 has the required check lint failing at abc1234: 2 errors; fix it on story/S-0041 (ADR-0169)"
			},
			{
				code: 'check_pending',
				name: 'test',
				message:
					"S-0041's pull request #7 has the required check test pending at abc1234 (ADR-0169)"
			},
			{
				code: 'changes_requested',
				name: 'alex',
				url: `${PR}#pullrequestreview-1`,
				message: "alex requests changes on S-0041's pull request #7 (ADR-0169)"
			},
			{
				code: 'approvals_missing',
				url: PR,
				message: "S-0041's pull request #7 has 0 of the 1 approvals main requires (ADR-0169)"
			}
		];
		const OTHER = 'S-0041 has an open task T-0001; finish or cancel it before accepting';
		const box = () => document.querySelector('[data-testid="forge-blockers"]');
		const entry = (code: string) => box()!.querySelector(`[data-code="${code}"]`)!;
		const words = (e: Element) => (e.textContent ?? '').replace(/\s+/g, ' ').trim();

		it('lists each by its kind, name, and link, links the pull request, and holds Accept', async () => {
			backend({
				preview: {
					branch: 'story/S-0041',
					plan: null,
					blockers: [OTHER, ...FORGE.map((b) => b.message)],
					forge_blockers: FORGE,
					pull_request: PR
				}
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const pr = box()!.querySelector<HTMLAnchorElement>('p a')!;
			expect(pr.getAttribute('href')).toBe(PR);
			expect(pr.getAttribute('target')).toBe('_blank');
			expect(pr.getAttribute('rel')).toBe('external noopener noreferrer');
			expect(box()!.querySelectorAll('li')).toHaveLength(4);
			const failing = entry('check_failing');
			expect(words(failing)).toContain('Check failing lint log');
			expect(words(failing)).toContain(FORGE[0].message);
			expect(failing.querySelector('a')!.getAttribute('href')).toBe('https://ci/lint');
			expect(failing.querySelector('a')!.getAttribute('aria-label')).toBe('lint log');
			const pending = entry('check_pending');
			expect(words(pending)).toContain('Check pending test');
			expect(pending.querySelector('a:not([data-testid="id-link"])')).toBeNull();
			const changes = entry('changes_requested');
			expect(words(changes)).toContain('Changes requested alex review');
			expect(changes.querySelector('a')!.getAttribute('href')).toBe(FORGE[2].url);
			const approvals = entry('approvals_missing');
			expect(words(approvals)).toContain('Approvals missing pull request');
			expect(approvals.querySelector('a')!.getAttribute('href')).toBe(PR);
			// the general list keeps the other blocker and leaves out the messages listed by kind
			const general = [...document.querySelectorAll('[role="alert"]')].find((e) =>
				e.textContent?.includes('This cannot be accepted from here yet')
			)!;
			expect([...general.querySelectorAll('li')].map(words)).toEqual([OTHER]);
			const text = document.body.textContent ?? '';
			for (const b of FORGE) expect(text.split(b.message)).toHaveLength(2);
			expect(document.querySelector('[data-testid="accept-pull-request"]')).toBeNull();
			expect(button('Accept').disabled).toBe(true);
		});

		it('names a missing pull request and a stale read without a link, and holds Accept alone', async () => {
			const missing = {
				code: 'pull_request_missing',
				message: 'flai serve has kept no pull request for S-0041 (ADR-0169)'
			};
			backend({
				preview: {
					branch: 'story/S-0041',
					plan: null,
					blockers: [missing.message],
					forge_blockers: [missing]
				}
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(words(box()!)).toContain('The pull request holds this acceptance:');
			expect(box()!.querySelector('a:not([data-testid="id-link"])')).toBeNull();
			expect(words(entry('pull_request_missing'))).toContain('No pull request');
			expect(document.body.textContent).not.toContain('This cannot be accepted from here yet');
			expect(button('Accept').disabled).toBe(true);
			unmount(c!);
			document.body.innerHTML = '';
			const stale = {
				code: 'forge_stale',
				url: PR,
				message:
					"flai serve read S-0041's pull request #7 at abc1234, not at story/S-0041's head (ADR-0169)"
			};
			backend({
				preview: {
					branch: 'story/S-0041',
					plan: null,
					blockers: [stale.message],
					forge_blockers: [stale],
					pull_request: PR
				}
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(words(entry('forge_stale'))).toContain('Not read at the head pull request');
			expect(button('Accept').disabled).toBe(true);
		});

		it('links a pull request that holds nothing, and keeps Accept on', async () => {
			backend({ preview: { branch: 'story/S-0041', plan: null, pull_request: PR } });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(box()).toBeNull();
			const line = document.querySelector('[data-testid="accept-pull-request"]')!;
			expect(words(line)).toBe('Its pull request passes its required checks and reviews.');
			expect(line.querySelector('a')!.getAttribute('href')).toBe(PR);
			expect(button('Accept').disabled).toBe(false);
		});

		it('shows neither under local acceptance', async () => {
			backend({});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(box()).toBeNull();
			expect(document.querySelector('[data-testid="accept-pull-request"]')).toBeNull();
			expect(button('Accept').disabled).toBe(false);
		});
	});

	// Found live (S-0088): the narrative pane showed markdown as literal text ("1. Accept.", "**x**")
	// instead of rendering it, unlike every other place in the dashboard that shows a document body.
	// S-0399: the merge queue's button on a story in review, behind the merge-queue host action.
	describe('the merge queue', () => {
		const running = (enqueued: { story: string; by: string; at: string }[] = []) => ({
			mode: 'local',
			eligible: [],
			ineligible: [],
			enqueued,
			outcomes: []
		});
		const pullRequest = {
			mode: 'pull-request',
			off: true,
			off_reason: 'local only',
			eligible: null,
			ineligible: null
		};
		const queueMethods = () =>
			api.mock.calls
				.filter((c) => String(c[0]) === '/api/items/S-0041/queue')
				.map((c) => (c[1] as { method?: string })?.method);
		const text = (testid: string) => {
			const el = document.querySelector(`[data-testid="${testid}"]`);
			return el?.textContent?.replace(/\s+/g, ' ').trim();
		};

		it('enqueues the story, reads the queue again, and then offers to dequeue it', async () => {
			let enqueued: { story: string; by: string; at: string }[] = [];
			backend({
				queue: () => json({ enabled: true, queue: running(enqueued) }),
				queueWrite: () => {
					enqueued = [{ story: 'S-0041', by: 'alex', at: '2026-10-19T10:00:00Z' }];
					return json({ action: 'add', story: 'S-0041', changed: true, by: 'alex' });
				}
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const b = document.querySelector<HTMLButtonElement>('[data-testid="queue-button"]')!;
			expect(b.textContent?.trim()).toBe('Enqueue');
			expect(document.querySelector('[data-testid="queue-enqueued"]')).toBeNull();
			b.click();
			await settle();
			expect(queueMethods()).toEqual(['POST']);
			expect(button('Dequeue')).toBeTruthy();
			expect(text('queue-enqueued')).toMatch(/^In the merge queue, enqueued by alex at 2026-10-1/);
			expect(document.querySelector('[data-testid="queue-refusal"]')).toBeNull();
		});

		it('dequeues a story enqueued', async () => {
			let enqueued = [{ story: 'S-0041', by: 'alex', at: '2026-10-19T10:00:00Z' }];
			backend({
				queue: () => json({ enabled: true, queue: running(enqueued) }),
				queueWrite: () => {
					enqueued = [];
					return json({ action: 'remove', story: 'S-0041', changed: true, by: 'alex' });
				}
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			button('Dequeue').click();
			await settle();
			expect(queueMethods()).toEqual(['DELETE']);
			expect(button('Enqueue')).toBeTruthy();
			expect(document.querySelector('[data-testid="queue-enqueued"]')).toBeNull();
		});

		it('shows a refusal’s sentence and each reason, by kind, as flai gives them', async () => {
			backend({
				queue: () => json({ enabled: true, queue: running() }),
				queueWrite: () =>
					json(
						{
							error:
								'S-0041 is not enqueued: it is not eligible for the merge queue: verify_missing: no result; thread_open: TH-0001 open',
							story: 'S-0041',
							text: 'S-0041 is not enqueued: it is not eligible for the merge queue',
							reasons: [
								{ kind: 'verify_missing', text: 'S-0041 has no flai verify result' },
								{
									kind: 'thread_open',
									text: 'thread TH-0001 is not resolved',
									threads: ['TH-0001']
								}
							]
						},
						422
					)
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			button('Enqueue').click();
			await settle();
			expect(text('queue-refusal-text')).toBe(
				'S-0041 is not enqueued: it is not eligible for the merge queue'
			);
			const reasons = [
				...document.querySelectorAll<HTMLElement>('[data-testid="queue-refusal-reason"]')
			];
			expect(reasons.map((r) => r.dataset.kind)).toEqual(['verify_missing', 'thread_open']);
			expect(reasons.map((r) => r.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
				'verify_missing: S-0041 has no flai verify result',
				'thread_open: thread TH-0001 is not resolved'
			]);
			expect(button('Enqueue')).toBeTruthy();
		});

		it('shows flai’s error when a refusal carries no sentence of its own', async () => {
			backend({
				queue: () => json({ enabled: true, queue: running() }),
				queueWrite: () =>
					json(
						{
							error:
								'the host action "merge-queue" is not enabled for this project. On the host, in the project, run: flai serve enable merge-queue'
						},
						403
					)
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			button('Enqueue').click();
			await settle();
			expect(text('queue-refusal-text')).toContain('flai serve enable merge-queue');
			expect(document.querySelector('[data-testid="queue-refusal-reason"]')).toBeNull();
		});

		it('offers nothing while the action is off, under pull-request acceptance, or out of review', async () => {
			const cases: [Parameters<typeof backend>[0], string][] = [
				[{ queue: () => json({ enabled: false, queue: running() }) }, 'the action off'],
				[{ queue: () => json({ enabled: true, queue: pullRequest }) }, 'pull-request acceptance'],
				[{ queue: () => json({ enabled: true, queue: null }) }, 'no queue from the host'],
				[
					{
						item: { ...STORY, status: 'in-progress' },
						queue: () => json({ enabled: true, queue: running() })
					},
					'not in review'
				]
			];
			for (const [over, why] of cases) {
				backend(over);
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(document.querySelector('[data-testid="queue-button"]'), why).toBeNull();
				unmount(c);
				c = undefined;
				document.body.innerHTML = '';
			}
		});
	});

	// S-0461: what decides Accept stays on top, and below it a sidebar scrolls to each section the
	// page shows, in its order, and to each changed file, whose panel choosing it opens.
	describe('the validating lane (S-1013)', () => {
		// The baseline with validating after review: the acceptance leaves from it alone, and a
		// send-back takes a story from it to in-progress (ADR-0394 § Decision 1).
		const accept = baselineFlow.transitions.find((t) => t.effects.includes('accept'))!;
		const back = baselineFlow.transitions.find((t) => t.effects.includes('send-back'))!;
		const validatingFlow: Flow = {
			lanes: [
				...baselineFlow.lanes.slice(0, 4),
				{
					name: 'validating',
					title: 'validating',
					kind: 'waiting',
					wip_limit: 1,
					takes_limit: true
				},
				...baselineFlow.lanes.slice(4)
			],
			transitions: [
				...baselineFlow.transitions.filter((t) => t !== accept),
				{ ...accept, from: ['review'], to: 'validating', effects: [], by: ['operator'] },
				{ ...accept, from: ['validating'] },
				{ ...back, from: ['validating'] }
			]
		};
		const at = '2026-12-18T10:00:00Z';
		const lane = (over: Record<string, unknown> = {}) => ({
			state: 'validating',
			approve: 'review',
			limit: 1,
			stories: ['S-0040'],
			held: false,
			holds: [],
			line: [],
			sent_back: [],
			...over
		});
		const turn = (story: string, place: number, over: Record<string, unknown> = {}) => ({
			story,
			title: story,
			entered_review: at,
			approved: { story, by: 'alex', at },
			place,
			eligible: true,
			...over
		});
		const text = (testid: string) =>
			document.querySelector(`[data-testid="${testid}"]`)?.textContent?.replace(/\s+/g, ' ').trim();

		it('says who approved a story in review and when, and its place in the line', async () => {
			backend({
				flow: validatingFlow,
				lane: lane({ line: [turn('S-0039', 1), turn('S-0041', 2)] }),
				queue: () =>
					json({
						enabled: true,
						queue: {
							mode: 'local',
							eligible: [],
							ineligible: [],
							enqueued: [{ story: 'S-0041', by: 'alex', at }]
						}
					})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const box = document.querySelector('[data-testid="review-lane"]')!;
			expect(box.getAttribute('data-where')).toBe('line');
			expect(text('lane-approval')).toBe(`Approved by alex at ${localTime(at)}.`);
			expect(text('lane-place')).toBe('2nd in line for validating.');
			expect(text('lane-room')).toBe('The lane holds 1 of its limit of 1.');
			expect(document.querySelector('[data-testid="lane-holds"]')).toBeNull();
			// the approval is the merge queue's enqueue: the button withdraws it, and no enqueue line repeats it
			expect(button('Withdraw approval')).toBeTruthy();
			expect(document.querySelector('[data-testid="queue-enqueued"]')).toBeNull();
		});

		it('says what holds the lane’s pull, in flai’s words, with the preflight’s thread, and why the lane passes the story over', async () => {
			const preflight =
				'the landing’s preflight found the main checkout not clean, so the validating lane pulls no story into validating until it is: docs/a.md; thread TH-0009 (ADR-0234)';
			backend({
				flow: validatingFlow,
				lane: lane({
					held: true,
					holds: [
						{
							kind: 'hold',
							by: 'alex',
							since: at,
							text: 'flai queue hold holds the validating lane’s pull'
						},
						{
							kind: 'preflight',
							since: at,
							thread: 'TH-0009',
							paths: ['docs/a.md'],
							text: preflight
						}
					],
					line: [
						turn('S-0041', 1, {
							eligible: false,
							reasons: [{ kind: 'thread_open', text: 'thread TH-0001 is not resolved' }]
						})
					]
				})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const holds = [...document.querySelectorAll('[data-testid="lane-hold"]')];
			expect(holds.map((h) => h.getAttribute('data-kind'))).toEqual(['hold', 'preflight']);
			expect(holds[0].textContent).toContain('flai queue hold holds the validating lane’s pull');
			expect(holds[1].textContent).toContain(preflight);
			expect(holds[1].querySelector('a')?.getAttribute('href')).toBe('/threads?thread=TH-0009');
			expect(text('lane-passed-over')).toContain('thread TH-0001 is not resolved');
			expect(text('lane-place')).toBe('1st in line for validating.');
		});

		// S-1026, ADR-0399: accepting a story in review approves it, whatever its tests are doing
		it('approves an unapproved story, with its verify unfinished, and then offers the withdrawal', async () => {
			const waits =
				'S-0041 has no flai verify result yet, and close-out job S-0041-1 runs: S-0041 is eligible once it passes';
			let line: unknown[] = [];
			const over = {
				flow: validatingFlow,
				issues: [
					{ id: 'I-0001', title: 'A leak', class: 'defect', status: 'open', path: 'I-0001-a.md' }
				],
				get lane() {
					return lane({ line });
				},
				queue: () =>
					json({
						enabled: true,
						queue: {
							mode: 'local',
							eligible: [],
							ineligible: [],
							enqueued: line.length ? [{ story: 'S-0041', by: 'alex', at }] : []
						}
					}),
				preview: () => ({
					branch: 'story/S-0041',
					approves: 'validating',
					approval_waits: line.length ? [] : [waits]
				}),
				accept: () => {
					line = [turn('S-0041', 1)];
					return ndjson([
						{
							event: 'done',
							result: { id: 'S-0041', status: 'review', queue: { lane: 'validating' } }
						}
					]);
				}
			};
			backend(over);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(button('Accept')).toBeUndefined();
			expect(document.querySelector('[data-testid="queue-button"]')).toBeNull();
			expect(text('approval-waits')).toContain(waits);
			expect(button('Approve').disabled).toBe(false);

			button('Approve').click();
			await settle();
			expect(calls('/accept')).toHaveLength(1);
			// approved, not accepted: it stays in review for the lane to land, and makes no story
			expect(document.querySelector('[data-testid="accepted"]')).toBeNull();
			expect(text('lane-approval')).toBe(`Approved by alex at ${localTime(at)}.`);
			expect(button('Approve')).toBeUndefined();
			expect(button('Withdraw approval')).toBeTruthy();
			expect(calls('/api/issues/I-0001/story')).toHaveLength(0);
		});

		it('holds Approve on what refuses the approval, naming it', async () => {
			const held = 'the validating lane’s pull is held (flai queue hold by alex)';
			backend({
				flow: validatingFlow,
				lane: lane(),
				preview: { branch: 'story/S-0041', approves: 'validating', blockers: [held] }
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(button('Approve').disabled).toBe(true);
			expect(text('review-accept')).toContain(`This cannot be approved from here yet: ${held}`);
		});

		// ADR-0406, S-1070: the approval waits on no waived criterion
		it('turns Approve on with a waiver, reading the lane again, and off as it ends', async () => {
			const waiver = { criterion: 'Accept as the designer', reason: 'r', by: 'alex', at };
			let waivers: unknown[] = [];
			backend({
				flow: validatingFlow,
				lane: lane(),
				get item() {
					return { ...STORY, waivers };
				},
				criteria: (b) => {
					waivers = b.waive ? [waiver] : [];
					return json({});
				},
				preview: () => ({
					branch: 'story/S-0041',
					approves: 'validating',
					blockers: waivers.length ? [] : ['S-0041 has unchecked acceptance criteria']
				})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(button('Approve').disabled).toBe(true);
			const boards = () => api.mock.calls.filter((a) => a[0] === '/api/board').length;
			const before = boards();

			button('Waive…').click();
			flushSync();
			const input = document.querySelector<HTMLInputElement>('[data-testid="waiver-reason"]')!;
			input.value = 'r';
			input.dispatchEvent(new Event('input', { bubbles: true }));
			flushSync();
			button('Waive').click();
			await settle();
			expect(button('Approve').disabled).toBe(false);
			expect(boards()).toBe(before + 1);

			button('End waiver').click();
			await settle();
			expect(button('Approve').disabled).toBe(true);
		});

		it('names the step the job of a story in the lane is on', async () => {
			backend({
				flow: validatingFlow,
				item: { ...STORY, status: 'validating' },
				lane: lane({ stories: ['S-0041'] }),
				resolveStatus: () =>
					json({
						id: 'S-0041',
						job: {
							id: 'S-0041-20261218T100000Z',
							story: 'S-0041',
							kind: 'state',
							by: 'flai',
							started: at,
							state: 'validating',
							log: '.flai-cache/verify/jobs/S-0041.state.log',
							running: true,
							state_steps: [
								{ kind: 'rebase', name: 'rebase', started: at, ended: at, outcome: 'passed' },
								{ kind: 'suite', name: 'integration', started: at }
							]
						}
					})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(
				document.querySelector('[data-testid="review-lane"]')?.getAttribute('data-where')
			).toBe('lane');
			expect(text('lane-step')).toBe('Its job S-0041-20261218T100000Z is at suite integration.');
			expect(document.querySelector('[data-testid="lane-approval"]')).toBeNull();
		});

		it('shows a send-back out of the lane with its cause, step, thread, and log', async () => {
			const log = '.flai-cache/verify/jobs/S-0041.state.log';
			backend({
				flow: validatingFlow,
				item: { ...STORY, status: 'in-progress' },
				lane: lane({
					stories: [],
					sent_back: [
						{
							story: 'S-0041',
							kind: 'sent_back',
							job: 'S-0041-20261218T100000Z',
							cause: 'suite',
							step: 'suite:integration',
							from: 'validating',
							to: 'in-progress',
							thread: 'TH-0010',
							withdrawn: 'alex',
							at,
							log,
							detail: 'S-0041 job S-0041-20261218T100000Z cause=suite step=suite:integration: …'
						}
					]
				})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const exit = document.querySelector('[data-testid="lane-exit"]')!;
			expect(exit.getAttribute('data-kind')).toBe('sent_back');
			expect(exit.textContent).toContain(
				`Sent back from validating to in-progress at ${localTime(at)}: a suite failed, at the step suite:integration.`
			);
			expect(exit.textContent).toContain('The approval by alex was withdrawn.');
			expect(
				document.querySelector('[data-testid="lane-exit-thread"] a')?.getAttribute('href')
			).toBe('/threads?thread=TH-0010');
			expect(
				document
					.querySelector('[data-testid="lane-exit-log"] [data-testid="log-link"]')
					?.getAttribute('data-path')
			).toBe(log);
			expect(document.querySelector('[data-testid="lane-room"]')).toBeNull();
		});

		it('renders as before with no lane', async () => {
			backend({
				queue: () =>
					json({
						enabled: true,
						queue: { mode: 'local', eligible: [], ineligible: [], enqueued: [] }
					})
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(document.querySelector('[data-testid="review-accept"]')).toBeTruthy();
			expect(button('Accept').disabled).toBe(false);
			expect(document.querySelector('[data-testid="review-lane"]')).toBeNull();
			expect(document.querySelector('[data-testid="queue-button"]')?.textContent?.trim()).toBe(
				'Enqueue'
			);
		});
	});

	describe('the sidebar (S-0461)', () => {
		const FILES = {
			...DIFF,
			files: [
				DIFF.files[0],
				{ ...DIFF.files[0], path: 'docs/a-md', patch: '@@ -1 +1 @@\n-old\n+new' },
				{ ...DIFF.files[0], path: 'flaiover/src/lib/x y.ts' }
			]
		};
		const files = () => json(FILES);
		const top = () =>
			[...document.querySelectorAll('[data-sidebar-list="top"] > li > a')].map((a) =>
				a.getAttribute('data-sidebar-entry')
			);
		const nested = () =>
			[...document.querySelectorAll('[data-sidebar-list="nested"] > li > a')].map((a) => [
				a.getAttribute('data-sidebar-entry'),
				a.textContent!.trim()
			]);
		const entry = (id: string) =>
			document.querySelector<HTMLAnchorElement>(`[data-sidebar-entry="${id}"]`)!;
		const panel = (id: string) =>
			document.getElementById(id)?.querySelector('[data-testid="diff-panel"]');
		const before = (a: Element, b: Element) =>
			!!(a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING);
		let scrolled: string[] = [];
		const scrollIntoView = Element.prototype.scrollIntoView;
		beforeEach(() => {
			scrolled = [];
			Element.prototype.scrollIntoView = function (this: Element) {
				scrolled.push(this.id);
			};
		});
		afterEach(() => {
			Element.prototype.scrollIntoView = scrollIntoView;
			history.replaceState(null, '', '/');
		});

		it('lists the sections shown in the page’s order, and under Changes each file', async () => {
			backend({ diff: files });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const ids = top();
			expect(ids).toEqual([
				'review-criteria',
				'review-state',
				'review-threads',
				'review-changes',
				'review-release',
				'review-checks'
			]);
			const sections = ids.map((id) => document.getElementById(id!)!);
			for (let i = 1; i < sections.length; i++)
				expect(before(sections[i - 1], sections[i]), ids[i]!).toBe(true);
			expect(nested()).toEqual([
				['review-file-docs-a-md', 'a.md'],
				['review-file-docs-a-md-2', 'a-md'],
				['review-file-flaiover-src-lib-x-y-ts', 'x y.ts']
			]);
			// each file's id is on its row of the diff, and each id once on the page
			for (const [id] of nested()) {
				expect(document.getElementById(id!)!.closest('#review-changes')).not.toBeNull();
				expect(document.querySelectorAll(`[id="${id}"]`)).toHaveLength(1);
			}
			// Accept and what holds it are above the sidebar, not among its sections
			const accept = document.querySelector('[data-testid="review-accept"]')!;
			const sidebar = document.querySelector('[data-page-sidebar]')!;
			expect(accept.contains(button('Accept'))).toBe(true);
			expect(sidebar.contains(accept)).toBe(false);
			expect(before(accept, sidebar)).toBe(true);
			// a preview that lists no shared files shows no Committed with the acceptance (S-0967)
			expect(document.getElementById('review-committed')).toBeNull();
			expect(document.querySelector('[data-testid="shared-uncommitted"]')).toBeNull();
		});

		// S-0967: the files committed with the acceptance are a section of their own, the last
		it('lists what the acceptance commits last, after verification', async () => {
			backend({
				preview: {
					branch: 'story/S-0041',
					plan: null,
					shared_uncommitted: ['wip/agents/S-0041.md']
				},
				verify: () => json({ error: 'no flai connected' }, 503)
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const ids = top();
			expect(ids).toEqual([
				'review-criteria',
				'review-state',
				'review-threads',
				'review-changes',
				'review-release',
				'review-checks',
				'review-verification',
				'review-committed'
			]);
			expect(entry('review-committed').textContent!.trim()).toBe('Committed with acceptance');
			const sections = ids.map((id) => document.getElementById(id!)!);
			for (let i = 1; i < sections.length; i++)
				expect(before(sections[i - 1], sections[i]), ids[i]!).toBe(true);
			entry('review-committed').click();
			await settle();
			expect(scrolled).toEqual(['review-committed']);
		});

		it('lists issues and verification when shown, and no release plan out of review', async () => {
			backend({
				issues: [
					{
						id: 'I-0003',
						title: 'Flaky',
						class: 'defect',
						status: 'open',
						count: 1,
						path: '/repo/design/issues/I-0003-flaky.md',
						stories: [],
						story: ''
					}
				],
				verify: () => json({ error: 'no flai connected' }, 503)
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(top()).toEqual([
				'review-criteria',
				'review-state',
				'review-threads',
				'review-changes',
				'review-release',
				'review-issues',
				'review-checks',
				'review-verification'
			]);
			unmount(c!);
			document.body.innerHTML = '';
			backend({ item: { ...STORY, status: 'in-progress' } });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(top()).toEqual([
				'review-criteria',
				'review-state',
				'review-threads',
				'review-changes'
			]);
			expect(document.querySelector('[data-testid="review-accept"]')).toBeNull();
		});

		it('opens a file’s panel when its entry is chosen, and scrolls to it', async () => {
			backend({ diff: files });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(panel('review-file-docs-a-md-2')).toBeFalsy();
			entry('review-file-docs-a-md-2').click();
			await settle();
			expect(panel('review-file-docs-a-md-2')!.textContent).toContain('+new');
			expect(panel('review-file-docs-a-md')).toBeFalsy();
			expect(location.hash).toBe('#review-file-docs-a-md-2');
			expect(scrolled).toEqual(['review-file-docs-a-md-2']);
			// choosing it again leaves it open
			entry('review-file-docs-a-md-2').click();
			await settle();
			expect(panel('review-file-docs-a-md-2')).toBeTruthy();
			// a section's entry opens nothing
			entry('review-changes').click();
			await settle();
			expect(document.querySelectorAll('[data-testid="diff-panel"]')).toHaveLength(1);
			expect(scrolled.at(-1)).toBe('review-changes');
		});

		it('opens the file a link’s hash names on arrival', async () => {
			history.replaceState(null, '', '#review-file-docs-a-md');
			backend({ diff: files });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(panel('review-file-docs-a-md')!.textContent).toContain('+three');
			expect(document.querySelectorAll('[data-testid="diff-panel"]')).toHaveLength(1);
			expect(scrolled).toContain('review-file-docs-a-md');
		});
	});

	// S-1028: while a rebase merge of the story is open, the page says how many blocks wait for the
	// operator and links the merge page, read as it loads and again on flai serve's notices of it.
	describe('an open rebase merge', () => {
		/** Stands in for the browser's WebSocket, as /api/events speaks through it. */
		class FakeWebSocket {
			static opened: FakeWebSocket[] = [];
			onmessage: ((e: { data: string }) => void) | null = null;
			constructor(public url: string) {
				FakeWebSocket.opened.push(this);
			}
			close() {}
			emit(message: object) {
				this.onmessage?.({ data: JSON.stringify(message) });
			}
		}
		const notice = (m: object) => FakeWebSocket.opened.at(-1)!.emit({ type: 'upgrade', ...m });
		const gathered = async () => {
			await new Promise((r) => setTimeout(r, GATHER_MS + 50));
			await settle();
		};
		const shown = () => document.querySelector<HTMLElement>('[data-testid="review-merge"]');
		const reads = () => api.mock.calls.filter(([url]) => url === '/api/merge/S-0041').length;
		/** GET /api/merge/S-0041 with the merge open, its current round's blocks open as given. */
		const view = (open: number) => ({
			story: 'S-0041',
			enabled: true,
			merge: {
				session: null,
				rebase: { story: 'S-0041', round: 2, files: [] },
				files: [],
				pending: 1,
				approved: 0,
				block_counts: { open, merged: 3 }
			}
		});
		beforeEach(() => {
			FakeWebSocket.opened = [];
			vi.stubGlobal('WebSocket', FakeWebSocket);
		});
		afterEach(() => {
			vi.unstubAllGlobals();
		});

		it('says how many blocks wait for the operator and links the merge page', async () => {
			backend({ merge: () => json(view(2)) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const p = shown()!;
			expect(p.textContent!.replace(/\s+/g, ' ').trim()).toBe(
				'Its rebase stopped on conflicts in round 2; the merger has them. 2 blocks wait for you. Open the merge page'
			);
			expect(p.className).toContain('text-warn');
			const link = p.querySelector<HTMLAnchorElement>('[data-testid="review-merge-link"]')!;
			expect(link.getAttribute('href')).toBe('/merge/S-0041');
		});

		it('says no block waits while the merger works them', async () => {
			backend({ merge: () => json(view(0)) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(shown()!.textContent).toContain('No block waits for you yet.');
			expect(shown()!.className).not.toContain('text-warn');
		});

		it('shows nothing with no merge open, nor when the read fails', async () => {
			backend({ merge: () => json({ story: 'S-0041', enabled: true, merge: null }) });
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(reads()).toBe(1);
			expect(shown()).toBeNull();
			unmount(c);
			api.mockReset();
			// an older flai answers 501, and the rest of the page stands
			backend({});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(reads()).toBe(1);
			expect(shown()).toBeNull();
			expect(document.body.textContent).toContain('1 of 2 checked');
		});

		it('reads the merge again on its notices, and takes the notice down once it ended', async () => {
			let open: number | null = null;
			backend({
				merge: () =>
					json(open === null ? { story: 'S-0041', enabled: true, merge: null } : view(open))
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(shown()).toBeNull();
			// the rebase stops after the page loaded
			open = 1;
			notice({ story: 'S-0041', step: 'started' });
			await gathered();
			expect(shown()!.textContent).toContain('1 block waits for you.');
			// another story's merge is none of the page's
			const before = reads();
			notice({ story: 'S-0042', step: 'block', path: 'a.go', block: 1, decision: 'open' });
			await gathered();
			expect(reads()).toBe(before);
			// the template upgrade session's notice, with no story, is not the story's merge
			notice({ step: 'finished', to: '1.2.0' });
			await settle();
			expect(shown()).not.toBeNull();
			// the rebase completed: the notice goes at once
			notice({ story: 'S-0041', step: 'finished' });
			await settle();
			expect(shown()).toBeNull();
			// and an abandoned one too
			notice({ story: 'S-0041', step: 'status', path: 'a.go', status: 'approved' });
			await gathered();
			expect(shown()).not.toBeNull();
			notice({ story: 'S-0041', step: 'abandoned' });
			await settle();
			expect(shown()).toBeNull();
		});
	});

	// S-1066: the page follows the story's item, its tasks', and the threads on either as they
	// change, once for a burst, and reads again what holds the acceptance, with no reload.
	describe('following the story as it changes (S-1066)', () => {
		/** Stands in for the browser's WebSocket, as /api/events speaks through it. */
		class FakeWebSocket {
			static opened: FakeWebSocket[] = [];
			onmessage: ((e: { data: string }) => void) | null = null;
			onclose: (() => void) | null = null;
			constructor(public url: string) {
				FakeWebSocket.opened.push(this);
			}
			close() {}
			emit(message: object) {
				this.onmessage?.({ data: JSON.stringify(message) });
			}
		}
		const message = (m: object) => FakeWebSocket.opened.at(-1)!.emit(m);
		const change = (path: string, kind: string) => message({ type: 'change', path, kind });
		const gathered = async () => {
			await new Promise((r) => setTimeout(r, GATHER_MS + 50));
			await settle();
		};
		const reads = (url: string) => api.mock.calls.filter(([u]) => u === url).length;
		const ITEM = '/api/items/S-0041';
		const PREVIEW = '/api/items/S-0041/acceptance';
		const BLOCKER =
			'threads TH-0001 are not resolved on S-0041 or its tasks: resolve them, or send the story back';
		const thread = (id: string, item: string) => ({
			id,
			title: `A question on ${item}`,
			anchor: { path: `wip/kanban/stories/${item}-x.md`, item },
			status: 'open',
			participants: ['agent-S-0041'],
			updated: '2026-12-29T07:00:00Z',
			entries: [{ at: '2026-12-29T07:00:00Z', author: 'agent-S-0041', text: 'Which way?' }]
		});
		/** What the backend answers now: the test changes it, then sends the change. */
		type Now = {
			item: Record<string, unknown>;
			children: { id: string }[];
			preview: Record<string, unknown>;
			threads: Record<string, unknown[]>;
			itemFails?: boolean;
			previewFails?: boolean;
			/** Holds each preview read until the test lets it answer, in order. */
			previewHeld?: ((r: unknown) => void)[];
			/** A reply or a resolve written on a thread, POST /api/threads/[id]/(reply|resolve). */
			threadWrite?: (thread: string, what: string, body: Record<string, unknown>) => unknown;
		};
		function following(now: Now) {
			backend({
				threads: (on) => json(now.threads[on] ?? []),
				preview: () => now.preview
			});
			const base = api.getMockImplementation()!;
			api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
				const write = /^\/api\/threads\/(TH-\d+)\/(reply|resolve)$/.exec(url);
				if (write && init?.method === 'POST')
					return now.threadWrite
						? now.threadWrite(write[1], write[2], JSON.parse(init.body ?? '{}'))
						: json({});
				if (url === ITEM) {
					if (now.itemFails) return json({ error: 'flai is not connected' }, 502);
					return json({ item: now.item, children: now.children });
				}
				if (url === PREVIEW) {
					if (now.previewFails) return json({ error: 'the preview timed out' }, 504);
					if (now.previewHeld) {
						const answer = json(now.preview);
						return new Promise((r) => now.previewHeld!.push(() => r(answer)));
					}
				}
				return base(url, init);
			});
		}
		const accept = () => button('Accept');
		beforeEach(() => {
			FakeWebSocket.opened = [];
			vi.stubGlobal('WebSocket', FakeWebSocket);
		});
		afterEach(() => {
			vi.unstubAllGlobals();
		});

		it('reads the preview again when the blocking thread is resolved, and turns Accept on', async () => {
			const now: Now = {
				item: STORY,
				children: [],
				preview: { branch: 'story/S-0041', blockers: [BLOCKER], plan: null },
				threads: { 'S-0041': [thread('TH-0001', 'S-0041')] }
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(accept().disabled).toBe(true);
			expect(document.body.textContent).toContain(BLOCKER);
			now.threads = {};
			now.preview = { branch: 'story/S-0041', blockers: [], plan: null };
			change('wip/threads/TH-0001-a-question.md', 'thread');
			await gathered();
			expect(accept().disabled).toBe(false);
			expect(document.body.textContent).not.toContain(BLOCKER);
		});

		it('tells a thread on one of its tasks by reading the threads on the story and its tasks', async () => {
			const now: Now = {
				item: STORY,
				children: [{ id: 'T-0042' }],
				preview: { branch: 'story/S-0041', blockers: [], plan: null },
				threads: {}
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			// the page's read, and the Threads section's, which lists the tasks' threads too
			expect(reads('/api/threads?on=T-0042')).toBe(2);
			const before = reads(PREVIEW);
			// a thread opened on the task since the page loaded holds the acceptance
			now.threads = { 'T-0042': [thread('TH-0003', 'T-0042')] };
			now.preview = {
				branch: 'story/S-0041',
				blockers: ['threads TH-0003 are not resolved on S-0041 or its tasks'],
				plan: null
			};
			change('wip/threads/TH-0003-x.md', 'thread');
			await gathered();
			expect(reads(PREVIEW)).toBe(before + 1);
			expect(accept().disabled).toBe(true);
		});

		it('shows a tick, a waiver, an edit, and a move with no reload', async () => {
			const now: Now = {
				item: STORY,
				children: [],
				preview: { branch: 'story/S-0041', blockers: [], plan: null },
				threads: {}
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const text = () => document.body.textContent ?? '';
			expect(text()).toContain('1 of 2 checked');
			now.item = { ...STORY, body: STORY.body.replace('- [ ] Accept', '- [x] Accept') };
			change(STORY.path, 'item');
			await gathered();
			expect(text()).toContain('2 of 2 checked');
			now.item = {
				...STORY,
				waivers: [
					{
						criterion: 'Accept as the designer',
						reason: 'needs the host',
						by: 'alex',
						at: '2026-12-29T07:00:00Z'
					}
				]
			};
			change(STORY.path, 'item');
			await gathered();
			expect(text()).toContain('Waived by alex on');
			now.item = { ...STORY, title: 'Review, acceptance, and the follow' };
			change(STORY.path, 'item');
			await gathered();
			expect(text()).toContain('Review, acceptance, and the follow');
			// S-1061's send-back, or any other move out of review
			now.item = { ...STORY, status: 'in-progress' };
			change(STORY.path, 'item');
			await gathered();
			expect(text()).toContain('is in-progress, not in review');
			expect(accept()).toBeUndefined();
		});

		// S-1070, ADR-0406: beside the page's own waivers, which read the story and the preview too
		const RULE = 'S-0041 has unchecked acceptance criteria';
		const waived = {
			...STORY,
			waivers: [
				{ criterion: 'Accept as the designer', reason: 'r', by: 'alex', at: '2026-12-29T07:00:00Z' }
			]
		};

		it('turns Accept on with a waiver given in another tab, once the preview read for it answers', async () => {
			const now: Now = {
				item: STORY,
				children: [],
				preview: { branch: 'story/S-0041', blockers: [RULE], plan: null },
				threads: {}
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(accept().disabled).toBe(true);
			now.item = waived;
			now.preview = { branch: 'story/S-0041', blockers: [], plan: null };
			now.previewHeld = [];
			change(STORY.path, 'item');
			await gathered();
			expect(document.body.textContent).toContain('1 of 2 checked, 1 waived');
			expect(accept().disabled).toBe(true);
			now.previewHeld.forEach((answer) => answer(null));
			await settle();
			expect(accept().disabled).toBe(false);
		});

		it('passes over a waiver’s own read of the story when the follow read it later', async () => {
			const now: Now = {
				item: STORY,
				children: [],
				preview: { branch: 'story/S-0041', blockers: [RULE], plan: null },
				threads: {}
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const base = api.getMockImplementation()!;
			const late: (() => void)[] = [];
			api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
				if (url.endsWith('/criteria') && init?.method === 'POST') now.item = waived;
				if (url !== ITEM || late.length) return base(url, init);
				const answer = await base(url, init);
				return new Promise((r) => late.push(() => r(answer)));
			});
			button('Waive…').click();
			flushSync();
			const input = document.querySelector<HTMLInputElement>('[data-testid="waiver-reason"]')!;
			input.value = 'r';
			input.dispatchEvent(new Event('input', { bubbles: true }));
			flushSync();
			button('Waive').click();
			await settle();
			expect(late).toHaveLength(1);
			// ended in another tab before the waiver's read answers
			now.item = STORY;
			change(STORY.path, 'item');
			await gathered();
			late[0]();
			await settle();
			expect(document.body.textContent).toContain('Neither ticked nor waived.');
			expect(document.body.textContent).not.toContain('1 waived');
			expect(accept().disabled).toBe(true);
		});

		it('reads the preview, its issues, and the queue once the story enters review with the page open', async () => {
			const now: Now = {
				item: { ...STORY, status: 'in-progress' },
				children: [],
				preview: { branch: 'story/S-0041', blockers: [], plan: null },
				threads: {}
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(reads(PREVIEW)).toBe(0);
			now.item = STORY;
			change(STORY.path, 'item');
			await gathered();
			expect(reads(PREVIEW)).toBe(1);
			expect(reads('/api/issues')).toBe(1);
			expect(reads('/api/queue')).toBe(1);
			expect(accept().disabled).toBe(false);
		});

		it('reads nothing for another story’s item, and only the threads for another story’s thread', async () => {
			const now: Now = {
				item: STORY,
				children: [{ id: 'T-0042' }],
				preview: { branch: 'story/S-0041', blockers: [], plan: null },
				threads: { 'S-0041': [thread('TH-0001', 'S-0041')] }
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			// the Threads section reads its threads again on any item or thread change, on its own; the
			// page's reads are those beside it
			const counts = () => [ITEM, PREVIEW, '/api/board', '/api/queue'].map(reads);
			const before = counts();
			change('wip/kanban/stories/S-0042-another.md', 'item');
			change('wip/kanban/tasks/T-0043-another.md', 'item');
			await gathered();
			expect(counts()).toEqual(before);
			const taskThreads = reads('/api/threads?on=T-0042');
			change('wip/threads/TH-0099-on-another-story.md', 'thread');
			await gathered();
			// the one read that tells it apart, the Threads section's own, and nothing else
			expect(counts()).toEqual(before);
			expect(reads('/api/threads?on=T-0042')).toBe(taskThreads + 2);
		});

		it('reads once for a burst of changes', async () => {
			const now: Now = {
				item: STORY,
				children: [{ id: 'T-0042' }],
				preview: { branch: 'story/S-0041', blockers: [], plan: null },
				threads: { 'S-0041': [thread('TH-0001', 'S-0041')] }
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const [item, preview] = [reads(ITEM), reads(PREVIEW)];
			change(STORY.path, 'item');
			change('wip/kanban/tasks/T-0042-x.md', 'item');
			change('wip/threads/TH-0001-x.md', 'thread');
			change(STORY.path, 'item');
			await gathered();
			expect([reads(ITEM), reads(PREVIEW)]).toEqual([item + 1, preview + 1]);
		});

		it('shows a read that fails beside what the page showed, until one passes', async () => {
			const now: Now = {
				item: STORY,
				children: [],
				preview: { branch: 'story/S-0041', blockers: [BLOCKER], plan: null },
				threads: {}
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			now.itemFails = true;
			now.previewFails = true;
			change(STORY.path, 'item');
			await gathered();
			const shown = (testid: string) =>
				document.querySelector(`[data-testid="${testid}"]`)?.textContent ?? '';
			expect(shown('follow-error')).toContain('flai is not connected');
			expect(shown('preview-error')).toContain('the preview timed out');
			// what the page showed stays: the story, its criteria, and the preview's blocker
			expect(document.body.textContent).toContain('1 of 2 checked');
			expect(document.body.textContent).toContain(BLOCKER);
			expect(accept().disabled).toBe(true);
			now.itemFails = false;
			now.previewFails = false;
			now.preview = { branch: 'story/S-0041', blockers: [], plan: null };
			change(STORY.path, 'item');
			await gathered();
			expect(document.querySelector('[data-testid="follow-error"]')).toBeNull();
			expect(document.querySelector('[data-testid="preview-error"]')).toBeNull();
			expect(accept().disabled).toBe(false);
		});

		it('turns Accept off while the preview it keeps could not be read again', async () => {
			const now: Now = {
				item: STORY,
				children: [],
				preview: { branch: 'story/S-0041', blockers: [], plan: null },
				threads: {}
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			expect(accept().disabled).toBe(false);
			now.previewFails = true;
			change(STORY.path, 'item');
			await gathered();
			expect(document.querySelector('[data-testid="preview-error"]')).not.toBeNull();
			expect(accept().disabled).toBe(true);
		});

		it('keeps the newer preview when an older read answers after it', async () => {
			const now: Now = {
				item: STORY,
				children: [],
				preview: { branch: 'story/S-0041', blockers: [], plan: null },
				threads: {}
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			now.previewHeld = [];
			now.preview = { branch: 'story/S-0041', blockers: [BLOCKER], plan: null };
			change(STORY.path, 'item');
			await gathered();
			now.preview = { branch: 'story/S-0041', blockers: [], plan: null };
			change(STORY.path, 'item');
			await gathered();
			expect(now.previewHeld).toHaveLength(2);
			const [older, newer] = now.previewHeld;
			newer(undefined);
			await settle();
			older(undefined);
			await settle();
			expect(document.body.textContent).not.toContain(BLOCKER);
			expect(accept().disabled).toBe(false);
		});

		it('reads a change that comes while an acceptance runs once it ended', async () => {
			let answer: (r: unknown) => void = () => {};
			const now: Now = {
				item: STORY,
				children: [],
				preview: { branch: 'story/S-0041', blockers: [], plan: null },
				threads: {}
			};
			following(now);
			const base = api.getMockImplementation()!;
			api.mockImplementation(async (url: string, init?: { method?: string }) => {
				if (url.endsWith('/accept') && init?.method === 'POST')
					return new Promise((r) => (answer = r));
				return base(url, init);
			});
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			accept().click();
			await settle();
			const item = reads(ITEM);
			change(STORY.path, 'item');
			await gathered();
			// nothing read while it runs: the acceptance says how it went
			expect(reads(ITEM)).toBe(item);
			answer(json({ error: 'S-0041 has unresolved threads' }, 409));
			await settle();
			// its own read of the story after a failure, then the change's
			expect(reads(ITEM)).toBe(item + 2);
			expect(reads(PREVIEW)).toBeGreaterThan(1);
		});

		it('turns Accept on for a story its namespace alone held once a kluster or checks message brings a preview with no blocker', async () => {
			const KLUSTER = 'S-0041 is accepted only once its namespace was deployed at its head';
			for (const kind of ['kluster', 'checks']) {
				const now: Now = {
					item: STORY,
					children: [],
					preview: {
						branch: 'story/S-0041',
						blockers: [KLUSTER],
						kluster_blocker: { code: 'kluster', message: KLUSTER },
						plan: null
					},
					threads: {}
				};
				following(now);
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(accept().disabled).toBe(true);
				now.preview = { branch: 'story/S-0041', blockers: [], plan: null };
				message(
					kind === 'kluster'
						? { type: 'kluster', story: 'S-0041', kind: 'deploy', step: 'ended' }
						: { type: 'checks', story: 'S-0041', step: 'ended' }
				);
				await gathered();
				expect(accept().disabled).toBe(false);
				unmount(c);
				c = undefined;
				document.body.innerHTML = '';
				api.mockReset();
				FakeWebSocket.opened = [];
			}
		});

		it('reads everything again when the socket reconnects', async () => {
			const now: Now = {
				item: STORY,
				children: [],
				preview: { branch: 'story/S-0041', blockers: [BLOCKER], plan: null },
				threads: {}
			};
			following(now);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
			const counts = () =>
				[ITEM, PREVIEW, '/api/board', '/api/queue', '/api/items/S-0041/verify'].map(reads);
			const before = counts();
			now.preview = { branch: 'story/S-0041', blockers: [], plan: null };
			FakeWebSocket.opened.at(-1)!.onclose?.();
			await new Promise((r) => setTimeout(r, RETRY_MS + 50));
			expect(FakeWebSocket.opened).toHaveLength(2);
			message({ type: 'ready' });
			await gathered();
			expect(counts()).toEqual(before.map((n) => n + 1));
			expect(accept().disabled).toBe(false);
		});

		describe('Reply and Resolve in place on each thread a blocker names (S-1066)', () => {
			const TWO =
				'threads TH-0001, TH-0002 are not resolved on S-0041 or its tasks: resolve each before the queue takes it';
			const inPlace = () =>
				[...document.querySelectorAll('[data-blocking-thread]')].map((e) =>
					e.getAttribute('data-blocking-thread')
				);
			const resolveOf = (t: string) =>
				document.querySelector(`[data-thread-resolve="${t}"]`) as HTMLButtonElement;
			const writes = (suffix: string) =>
				api.mock.calls.filter(
					([u, i]) =>
						u === `/api/threads/${suffix}` && (i as { method?: string })?.method === 'POST'
				);

			it('resolves the blocking thread there, clears the blocker, and turns Accept on', async () => {
				const now: Now = {
					item: STORY,
					children: [],
					preview: { branch: 'story/S-0041', blockers: [BLOCKER], plan: null },
					threads: { 'S-0041': [thread('TH-0001', 'S-0041')] }
				};
				now.threadWrite = () => {
					now.threads = {};
					now.preview = { branch: 'story/S-0041', blockers: [], plan: null };
					return json({});
				};
				following(now);
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(inPlace()).toEqual(['TH-0001']);
				expect(accept().disabled).toBe(true);
				const preview = reads(PREVIEW);
				resolveOf('TH-0001').click();
				await settle();
				expect(writes('TH-0001/resolve')).toHaveLength(1);
				// read at once, not on the event
				expect(reads(PREVIEW)).toBe(preview + 1);
				expect(inPlace()).toEqual([]);
				expect(document.body.textContent).not.toContain(BLOCKER);
				expect(accept().disabled).toBe(false);
			});

			it('posts a reply there and shows it, saying a reply sends the story back', async () => {
				const t = thread('TH-0001', 'S-0041');
				const now: Now = {
					item: STORY,
					children: [],
					preview: { branch: 'story/S-0041', blockers: [BLOCKER], plan: null },
					threads: { 'S-0041': [t] }
				};
				now.threadWrite = (_id, _what, body) => {
					const entry = { at: '2026-12-29T08:00:00Z', author: 'alex', text: String(body.text) };
					now.threads = { 'S-0041': [{ ...t, entries: [...t.entries, entry] }] };
					return json({});
				};
				following(now);
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				const box = document.querySelector('[data-blocking-thread="TH-0001"]')!;
				expect(box.querySelector('[data-testid="blocking-thread-note"]')?.textContent).toContain(
					'A reply sends S-0041 back to its agent, to in-progress. Resolve alone clears this blocker.'
				);
				const input = box.querySelector('input')!;
				input.value = 'Take the first way.';
				input.dispatchEvent(new Event('input', { bubbles: true }));
				(box.querySelector('form') as HTMLFormElement).requestSubmit();
				await settle();
				expect(writes('TH-0001/reply')).toHaveLength(1);
				expect(
					JSON.parse(String((writes('TH-0001/reply')[0][1] as { body: string }).body))
				).toEqual({ text: 'Take the first way.' });
				expect(
					document.querySelector(
						'[data-blocking-thread="TH-0001"] [data-testid="blocking-thread-last"]'
					)?.textContent
				).toContain('alex: Take the first way.');
				expect(
					(document.querySelector('[data-blocking-thread="TH-0001"] input') as HTMLInputElement)
						.value
				).toBe('');
				// a reply resolves nothing: the blocker stays until a resolve
				expect(document.body.textContent).toContain(BLOCKER);
			});

			it('draws Reply and Resolve for each thread a blocker names, a task’s too', async () => {
				const now: Now = {
					item: STORY,
					children: [{ id: 'T-0042' }],
					preview: { branch: 'story/S-0041', blockers: [TWO], plan: null },
					threads: {
						'S-0041': [thread('TH-0001', 'S-0041')],
						'T-0042': [thread('TH-0002', 'T-0042')]
					}
				};
				following(now);
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(inPlace()).toEqual(['TH-0001', 'TH-0002']);
				expect(resolveOf('TH-0001')).toBeTruthy();
				expect(resolveOf('TH-0002')).toBeTruthy();
				expect(document.querySelector('[data-thread-reply="TH-0002"]')).toBeTruthy();
				const on = (t: string) =>
					document.querySelector(`[data-blocking-thread="${t}"] [data-testid="blocking-thread-on"]`)
						?.textContent ?? null;
				expect(on('TH-0002')).toBe('on T-0042');
				// the story's own thread names no item
				expect(on('TH-0001')).toBeNull();
			});

			it('keeps the blocker and says why when the resolve is refused', async () => {
				const now: Now = {
					item: STORY,
					children: [],
					preview: { branch: 'story/S-0041', blockers: [BLOCKER], plan: null },
					threads: { 'S-0041': [thread('TH-0001', 'S-0041')] }
				};
				now.threadWrite = () => json({ error: 'flai is not connected' }, 502);
				following(now);
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				resolveOf('TH-0001').click();
				await settle();
				expect(
					document.querySelector('[data-testid="blocking-thread-error"]')?.textContent
				).toContain('Resolve refused: flai is not connected');
				expect(inPlace()).toEqual(['TH-0001']);
				expect(document.body.textContent).toContain(BLOCKER);
				expect(accept().disabled).toBe(true);
				expect(resolveOf('TH-0001').disabled).toBe(false);
			});

			it('clears the blocker and its buttons when the thread is resolved in another tab', async () => {
				const now: Now = {
					item: STORY,
					children: [],
					preview: { branch: 'story/S-0041', blockers: [BLOCKER], plan: null },
					threads: { 'S-0041': [thread('TH-0001', 'S-0041')] }
				};
				following(now);
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(inPlace()).toEqual(['TH-0001']);
				now.threads = {};
				now.preview = { branch: 'story/S-0041', blockers: [], plan: null };
				change('wip/threads/TH-0001-a-question.md', 'thread');
				await gathered();
				expect(inPlace()).toEqual([]);
				expect(accept().disabled).toBe(false);
			});

			it('draws nothing for a blocker that is no thread, or a thread the story’s threads do not hold', async () => {
				const now: Now = {
					item: STORY,
					children: [],
					preview: {
						branch: 'story/S-0041',
						blockers: [
							'the working tree has uncommitted changes',
							'the lane is held on TH-0099, a thread of flai’s own'
						],
						plan: null
					},
					threads: { 'S-0041': [thread('TH-0001', 'S-0041')] }
				};
				following(now);
				c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
				await settle();
				expect(document.body.textContent).toContain('the working tree has uncommitted changes');
				expect(inPlace()).toEqual([]);
				expect(document.querySelector('[data-thread-resolve]')).toBeNull();
			});
		});
	});

	it('renders markdown in the narrative pane rather than showing it as literal text', async () => {
		backend({
			narrative:
				'# S-0041\n\n## Current state\n**All** tasks done.\n\n## Next steps\n1. Accept.\n2. Then archive.\n\n## Decisions\n'
		});
		c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
		await settle();
		const strong = document.querySelector('strong');
		expect(strong?.textContent).toBe('All');
		const items = [...document.querySelectorAll('ol li')].map((li) => li.textContent);
		expect(items).toEqual(['Accept.', 'Then archive.']);
		expect(document.body.textContent).not.toContain('**All**');
	});

	// S-1082 (E-0044): flai's texts on the page link each ID they name, and read as they did with none.
	describe('the IDs flai’s texts name (S-1082)', () => {
		const at = '2026-12-30T10:00:00Z';
		const PLAN = { level: 'none', commits: [], steps: [] };
		const found = (selector: string) => {
			const el = document.querySelector(selector);
			if (!el) throw new Error(`${selector} is not on the page`);
			return el;
		};
		const id = (testid: string) => `[data-testid="${testid}"]`;
		const words = (selector: string) =>
			(found(selector).textContent ?? '').replace(/\s+/g, ' ').trim();
		/** The IDs an element links, in order. */
		const linksIn = (selector: string) =>
			[...found(selector).querySelectorAll<HTMLElement>('a[data-testid="id-link"]')].map(
				(a) => a.dataset.id
			);
		const hrefsIn = (selector: string) =>
			[...found(selector).querySelectorAll('a[data-testid="id-link"]')].map((a) =>
				a.getAttribute('href')
			);
		const open = async (over: Parameters<typeof backend>[0]) => {
			backend(over);
			c = mount(Review, { target: document.body, props: { id: 'S-0041' } });
			await settle();
		};
		const lane = (over: Record<string, unknown>) => ({
			state: 'validate',
			approve: 'review',
			limit: 1,
			stories: [],
			held: false,
			holds: [],
			line: [],
			sent_back: [],
			...over
		});
		const JOB = 'S-0041-20261230T100000Z';
		const LOG = '/repo/.flai-cache/verify/jobs/S-0041.log';
		const job = (over: Record<string, unknown>) => ({
			id: JOB,
			story: 'S-0041',
			kind: 'resolve',
			by: 'alex',
			started: at,
			log: LOG,
			running: true,
			...over
		});
		const queue = () =>
			json({
				enabled: true,
				queue: { mode: 'local', eligible: [], ineligible: [], enqueued: [], outcomes: [] }
			});

		describe.each([
			{ names: 'an ID', tail: 'waits for S-0777 on TH-0777', ids: ['S-0777', 'TH-0777'] },
			{ names: 'no ID', tail: 'waits for nothing', ids: [] as string[] }
		])('a text that names $names', ({ tail, ids }) => {
			/** The element draws the text whole and links the text's IDs, then any of its own. */
			const says = (selector: string, text: string, ...own: string[]) => {
				expect(words(selector)).toContain(text);
				expect(linksIn(selector)).toEqual([...ids, ...own]);
			};

			it('in the lane’s passed-over reasons, holds, and exit reason', async () => {
				await open({
					lane: lane({
						held: true,
						holds: [{ kind: 'hold', since: at, text: `the hold ${tail}`, thread: 'TH-0009' }],
						line: [
							{
								story: 'S-0041',
								title: 'x',
								entered_review: at,
								approved: { story: 'S-0041', by: 'alex', at },
								place: 1,
								eligible: false,
								reasons: [{ kind: 'other', text: `the lane ${tail}` }]
							}
						],
						sent_back: [
							{
								story: 'S-0041',
								kind: 'returned',
								job: JOB,
								from: 'validate',
								to: 'review',
								reason: `the landing ${tail}`,
								thread: 'TH-0010',
								at,
								detail: ''
							}
						]
					})
				});
				says(`${id('lane-passed-over')} li`, `the lane ${tail}`);
				says(id('lane-hold'), `the hold ${tail}`, 'TH-0009');
				expect(hrefsIn(id('lane-hold')).at(-1)).toBe('/threads?thread=TH-0009');
				says(id('lane-exit-reason'), `the landing ${tail}`);
				expect(hrefsIn(id('lane-exit-thread'))).toEqual(['/threads?thread=TH-0010']);
				// the page's own sentences, the approval's among them, keep S-0041 as text
				const lines = [...ids, ...ids, 'TH-0009', ...ids, 'TH-0010'];
				expect(linksIn(id('review-lane'))).toEqual(lines);
			});

			it('in what holds the acceptance, by whom, and why no release is cut', async () => {
				const forge = `the check lint ${tail}`;
				await open({
					preview: {
						branch: 'story/S-0041',
						blockers: [`the acceptance ${tail}`, forge],
						forge_blockers: [{ code: 'check_failing', name: 'lint', message: forge }],
						approval_waits: [`the approval ${tail}`],
						verify_running: { id: JOB, started: at },
						verify_running_why: `the close-out ${tail}`,
						protected: ['.claude/settings.json'],
						operator_only: `Only the operator accepts it: it ${tail}`,
						plan: { ...PLAN, skipped: `the release ${tail}` }
					}
				});
				const general = '[data-testid="review-accept"] [role="alert"]:not([data-testid]) li';
				says(general, `the acceptance ${tail}`);
				says('[data-code="check_failing"]', forge);
				says(`${id('approval-waits')} li`, `the approval ${tail}`);
				says(id('preview-verify-running'), `the close-out ${tail}`);
				says(`${id('accept-protected')} p`, `Only the operator accepts it: it ${tail}`);
				says('#review-release', `No release: the release ${tail}.`);
			});

			it('in the error of a preview that cannot be read', async () => {
				await open({ acceptance: () => json({ error: `the preview ${tail}` }, 502) });
				says(id('preview-error'), `the preview ${tail}`);
			});

			it('in a send-back’s reason and blockers', async () => {
				await open({
					accept: () =>
						ndjson([
							{
								event: 'error',
								status: 422,
								error: 'sent back',
								data: {
									sent_back: true,
									reason: `the rebase ${tail}`,
									conflicts: ['docs/a.md'],
									blockers: [`its agent ${tail}`],
									thread: 'TH-0042'
								}
							}
						])
				});
				button('Accept').click();
				await settle();
				says(id('sent-back-reason'), `the rebase ${tail}`);
				says(`${id('sent-back-blockers')} li`, `its agent ${tail}`);
				const box = id('accept-sent-back');
				expect(hrefsIn(box).at(-1)).toBe('/threads?thread=TH-0042');
				expect(words(box)).toContain('moves S-0041 to review again.');
				expect(linksIn(box)).not.toContain('S-0041');
			});

			it('in the merge queue’s refusal and its reasons', async () => {
				await open({
					queue,
					queueWrite: () =>
						json(
							{
								text: `not enqueued: it ${tail}`,
								reasons: [{ kind: 'other', text: `the queue ${tail}` }]
							},
							422
						)
				});
				button('Enqueue').click();
				await settle();
				says(id('queue-refusal-text'), `not enqueued: it ${tail}`);
				says(id('queue-refusal-reason'), `other: the queue ${tail}`);
			});

			it('in the merge queue’s refusal with no reasons', async () => {
				await open({ queue, queueWrite: () => json({ error: `flai ${tail}` }, 502) });
				button('Enqueue').click();
				await settle();
				says(id('queue-refusal'), `flai ${tail}`);
				expect(document.querySelector(id('queue-refusal-reason'))).toBeNull();
			});

			it('in a criterion, its evidence’s test line, and its waiver’s reason', async () => {
				const by = { by: 'S-0041', at };
				const met = `the page ${tail}`;
				await open({
					item: {
						...STORY,
						body: `# S-0041\n\n## Acceptance criteria\n- [x] ${met}\n- [x] A step\n- [ ] Last\n`,
						evidence: [
							{ criterion: met, commit: 'abc', files: [], test: `vitest ${tail}`, ...by },
							{ criterion: 'A step', commit: '', files: null, test: '', task: 'T-0042', ...by }
						],
						waivers: [{ criterion: 'Last', reason: `the host ${tail}`, by: 'alex', at }]
					}
				});
				const li = (n: number) => `#review-criteria > ul > li:nth-child(${n})`;
				says(`${li(1)} > div > span`, `checked: the page ${tail}`);
				says(`${li(1)} ${id('criterion-evidence')}`, `Shown by vitest ${tail}`);
				expect(words(`${li(2)} ${id('criterion-evidence')}`)).toContain('Met by the task T-0042');
				expect(hrefsIn(`${li(2)} ${id('criterion-evidence')}`)).toEqual(['/items/T-0042']);
				says(`${li(3)} ${id('criterion-waiver')}`, `the host ${tail}`);
			});

			it('in a thread under a blocker, its title, last entry, and a refused reply', async () => {
				const thread = (t: string, item: string, texts: string[]) => ({
					id: t,
					title: `The question ${tail}`,
					anchor: { path: `wip/kanban/x/${item}-x.md`, item },
					status: 'open',
					participants: [],
					updated: at,
					entries: texts.map((text) => ({ at, author: 'sam', text }))
				});
				await open({
					children: [{ id: 'T-0042' }],
					preview: {
						branch: 'story/S-0041',
						blockers: ['threads TH-0001, TH-0002 are not resolved on S-0041 or its tasks'],
						plan: null
					},
					threads: (on) =>
						json(
							on === 'S-0041'
								? [thread('TH-0001', 'S-0041', [])]
								: [thread('TH-0002', 'T-0042', ['first', `\nthe entry ${tail}\nmore`])]
						),
					threadWrite: () => json({ error: `flai ${tail}` }, 422)
				});
				const own = '[data-blocking-thread="TH-0001"]';
				const task = '[data-blocking-thread="TH-0002"]';
				// the story's own thread names no item, and one with no entry shows no last line
				expect(words(`${own} p`)).toBe(`TH-0001 The question ${tail}`);
				expect(linksIn(own)).toEqual(['TH-0001', ...ids]);
				expect(document.querySelector(`${own} ${id('blocking-thread-on')}`)).toBeNull();
				expect(document.querySelector(`${own} ${id('blocking-thread-last')}`)).toBeNull();
				expect(words(`${task} p`)).toBe(`TH-0002 The question ${tail} on T-0042`);
				expect(linksIn(`${task} p`)).toEqual(['TH-0002', ...ids, 'T-0042']);
				expect(hrefsIn(`${task} p`)[0]).toBe('/threads?thread=TH-0002');
				expect(hrefsIn(`${task} ${id('blocking-thread-on')}`)).toEqual(['/items/T-0042']);
				says(`${task} ${id('blocking-thread-last')}`, `sam: the entry ${tail}`);
				const input = found(`${task} input`) as HTMLInputElement;
				input.value = 'The first.';
				input.dispatchEvent(new Event('input', { bubbles: true }));
				(found(`${task} form`) as HTMLFormElement).requestSubmit();
				await settle();
				says(`${task} ${id('blocking-thread-error')}`, `Reply refused: flai ${tail}`);
				document.querySelector<HTMLButtonElement>('[data-thread-resolve="TH-0001"]')!.click();
				await settle();
				says(`${own} ${id('blocking-thread-error')}`, `Resolve refused: flai ${tail}`);
			});

			it('in a refused acceptance beside the file it names, and its progress and warnings', async () => {
				await open({
					accept: () =>
						ndjson([
							{ event: 'progress', step: 'merged', msg: `the step ${tail}` },
							{ event: 'warning', msg: `the warning ${tail}` },
							{
								event: 'error',
								status: 500,
								error: `it ${tail}\n  see docs/users/flai.md:12, it ${tail}.`
							}
						])
				});
				button('Accept').click();
				await settle();
				const box = `${id('review-accept')} [role="alert"] pre`;
				expect(words(box)).toBe(`it ${tail} see docs/users/flai.md:12, it ${tail}.`);
				expect(linksIn(box)).toEqual([...ids, ...ids]);
				const files = [...found(box).querySelectorAll('button')];
				expect(files.map((b) => b.textContent)).toEqual(['docs/users/flai.md:12']);
				files[0].click();
				expect(openEditor).toHaveBeenCalledWith(
					expect.objectContaining({ path: 'docs/users/flai.md', line: 12, story: 'S-0041' })
				);
				// the page's own sentence over it keeps the story's ID as text
				expect(words(`${id('review-accept')} [role="alert"] p`)).toContain('S-0041 is review.');
				expect(linksIn(`${id('review-accept')} [role="alert"]`)).toEqual([...ids, ...ids]);
				says(`${id('review-accept')} ol li`, `the step ${tail}`);
				says(`${id('review-accept')} ol + p`, `the warning ${tail}`);
			});

			it('in a verify note', async () => {
				await open({
					verify: () =>
						json({
							report: {
								story: 'S-0041',
								commit: '0123456789abcdef0123',
								base: 'main',
								ran_at: at,
								duration_ms: 3,
								passed: true,
								steps: [{ name: 'rebase', state: 'passed', duration_ms: 3 }],
								notes: [
									{ rule: 'x', level: 'warning', path: 'wip/a.md', message: `the note ${tail}` }
								]
							}
						})
				});
				says(`${id('verify-notes')} li`, `the note ${tail}`);
			});

			it('in the errors of the story, its changes, and its issues when they cannot be read', async () => {
				await open({
					diff: () => json({ error: `the diff ${tail}` }, 502),
					get issues(): unknown[] {
						throw new Error(`the issues ${tail}`);
					}
				});
				says('#review-changes', `the diff ${tail}`);
				says('#review-issues', `the issues ${tail}`);
				unmount(c!);
				document.body.innerHTML = '';
				await open({
					get item(): Record<string, unknown> {
						throw new Error(`the story ${tail}`);
					}
				});
				says('[role="alert"]', `the story ${tail}`);
			});

			it('in the error of a story that cannot be read again, whose own ID stays text', async () => {
				let down = false;
				const waivers = [{ criterion: 'Accept as the designer', reason: 'r', by: 'alex', at }];
				await open({
					get item() {
						if (down) throw new Error(`flai ${tail}`);
						return { ...STORY, waivers };
					},
					criteria: () => {
						down = true;
						return json({});
					}
				});
				button('End waiver').click();
				await settle();
				says(
					id('follow-error'),
					`S-0041 could not be read again: flai ${tail}. The page shows it as it was last read.`
				);
			});

			describe('in Rebase and resolve', () => {
				const held = {
					branch: 'story/S-0041',
					blockers: ['main has moved on'],
					resolvable: true,
					resolves: ['verify_behind_main'],
					plan: PLAN
				};
				const press = async (over: Parameters<typeof backend>[0]) => {
					await open({ preview: held });
					backend({ preview: held, ...over });
					document.querySelector<HTMLButtonElement>(id('resolve'))!.click();
					await settle();
				};
				const started = () =>
					json({ id: 'S-0041', job: JOB, started: true, log: LOG, reason: `the job ${tail}` });

				it('its refusal', async () => {
					await press({ resolve: () => json({ error: `flai serve ${tail}` }, 502) });
					says(id('resolve-error'), `Nothing started for S-0041. flai said: flai serve ${tail}`);
				});

				it('its refusal beside a job that runs', async () => {
					await press({
						resolve: () => json({ error: `flai serve ${tail}` }, 422),
						resolveStatus: () => json({ id: 'S-0041', job: job({ step: 'rebase' }) })
					});
					says(
						id('resolve-refused'),
						`did not start for S-0041 while this job runs. flai said: flai serve ${tail}`
					);
				});

				it('its answer, its end reason, and its rounds', async () => {
					const round = (n: number) => ({ round: n, why: `round ${n} ${tail}` });
					await press({
						resolve: started,
						resolveStatus: () =>
							json({
								id: 'S-0041',
								job: job({
									running: false,
									ended: at,
									verdict: 'stopped',
									stopped_at: 'rebase',
									outcome: 'sent back',
									reason: `the end ${tail}`,
									thread: 'TH-0042',
									round: 2,
									rounds: 3,
									round_reasons: [round(2)]
								})
							})
					});
					says(id('resolve-answer'), `the job ${tail}`);
					says(id('resolve-reason'), `the end ${tail}`);
					says(`${id('resolve-round-reasons')} li`, `Round 2: round 2 ${tail}`);
					expect(words(id('resolve-round'))).toBe('Ended in round 2 of 3');
					expect(hrefsIn(id('resolve-thread'))).toEqual(['/threads?thread=TH-0042']);
				});

				it('the round it is on', async () => {
					await open({
						preview: held,
						resolveStatus: () =>
							json({
								id: 'S-0041',
								job: job({
									step: 'sync',
									round: 2,
									rounds: 3,
									round_reasons: [{ round: 2, why: `main ${tail}` }]
								})
							})
					});
					says(id('resolve-round'), `Round 2 of 3: main ${tail}`);
				});

				it('the error of a job that cannot be read', async () => {
					await press({
						resolve: started,
						resolveStatus: () => json({ error: `the read ${tail}` }, 502)
					});
					says(id('resolve-follow-error'), `The job could not be read: the read ${tail}`);
				});
			});
		});

		it('keeps a log path a blocker names one log link', async () => {
			const log = '.flai-cache/verify/jobs/S-0777.log';
			await open({
				preview: { branch: 'story/S-0041', blockers: [`T-0001 failed: ${log}`], plan: PLAN }
			});
			const box = '[data-testid="review-accept"] [role="alert"] li';
			expect(linksIn(box)).toEqual(['T-0001']);
			expect(
				[...found(box).querySelectorAll<HTMLElement>(id('log-link'))].map((a) => a.dataset.path)
			).toEqual([log]);
		});

		it('draws a refusal that names only a file as its button alone', async () => {
			const error = 'conflicts in docs/users/flai.md:12.';
			await open({ accept: () => ndjson([{ event: 'error', status: 500, error }]) });
			button('Accept').click();
			await settle();
			const box = `${id('review-accept')} [role="alert"] pre`;
			expect(words(box)).toBe(error);
			expect(linksIn(box)).toEqual([]);
			expect(found(box).querySelectorAll('button')).toHaveLength(1);
		});

		it('leaves the reviewed story’s ID text in the page’s own sentences', async () => {
			await open({
				preview: {
					branch: 'story/S-0041',
					blockers: ['main has moved on'],
					resolvable: true,
					resolves: ['verify_behind_main'],
					plan: PLAN
				},
				resolveStatus: () =>
					json({
						id: 'S-0041',
						job: job({
							kind: 'state',
							state: 'review',
							step: 'kluster deploy',
							waits_on: { kind: 'kluster deploy', story: 'S-0041', commit: 'abc', since: at }
						})
					})
			});
			expect(words('h1')).toBe('Review S-0041');
			expect(words(id('resolve-waits'))).toContain('S-0041');
			expect(linksIn(id('review-accept'))).toEqual([]);
			unmount(c!);
			document.body.innerHTML = '';
			await open({});
			button('Accept').click();
			await settle();
			expect(words(id('accepted'))).toBe('S-0041 is accepted.');
			expect(linksIn('body')).toEqual([]);
			unmount(c!);
			document.body.innerHTML = '';
			await open({
				preview: {
					branch: 'story/S-0041',
					blockers: ['main has moved on'],
					resolvable: true,
					resolves: ['verify_behind_main'],
					plan: PLAN
				}
			});
			expect(words(id('resolve-clears'))).toContain('what holds S-0041 here');
			expect(words(id('resolve-offer'))).toContain('story/S-0041 onto main');
			expect(linksIn('body')).toEqual([]);
		});
	});
});
