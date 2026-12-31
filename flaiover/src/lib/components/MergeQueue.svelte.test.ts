// S-0398: the merge queue above the review lane, and each card in review's mark from it; S-0399:
// its hold switch, and the batch's step, result, and drop; S-0400: a red batch's bisection, and
// what each batched story comes to in the batch; S-0402: a story the main checkout's uncommitted
// files hold back, with its files; S-0552: the coalesce window the next batch fills in; S-0549: the landing's preflight's hold, with its files, findings, and thread;
// I-0384: a story whose close-out runs at its new head, with the job and its step; ADR-0402 § 4:
// the merge-queue host action off, named with its Turn on; S-1046: a held-back story's Set the
// changes aside, and the stash it set them aside in; S-1052: each story the panel names, and each
// artifact ID in flai's text there, a link.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import MergeQueue, {
	batchMark,
	queueMarks,
	refusalOf,
	stashOf,
	verifying,
	type MergeQueueState
} from './MergeQueue.svelte';
import type { Action, RunState } from '$lib/actions';
import { localTime } from '$lib/localtime';
import type { CloseoutProgress } from '$lib/review';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
// The action buttons' runs, which a test answers with the states it passes through.
const run = vi.fn();
vi.mock('$lib/actions', async (importOriginal) => ({
	...(await importOriginal<typeof import('$lib/actions')>()),
	run: (...args: unknown[]) => run(...args)
}));
const settle = async () => {
	for (let i = 0; i < 4; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const answer = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: String(status),
	json: async () => body
});

const entry = (story: string, title: string) => ({
	story,
	title,
	entered_review: '2026-10-18T09:00:00Z'
});
const running: MergeQueueState = {
	mode: 'local',
	eligible: [
		{ ...entry('S-0003', 'Oldest in review'), head: 'abc', enqueued: true },
		{ ...entry('S-0001', 'Next in review'), head: 'def' }
	],
	ineligible: [
		{
			...entry('S-0002', 'Unticked'),
			reasons: [{ kind: 'criteria_unticked', text: 'acceptance 2 unticked', criteria: [2] }]
		}
	],
	enqueued: [{ story: 'S-0003', by: 'alex', at: '2026-10-18T10:00:00Z' }],
	batch: { stories: ['S-0003'], step: 'verify' },
	outcomes: []
};
const off: MergeQueueState = {
	mode: 'pull-request',
	off: true,
	off_reason: 'the merge queue runs under local acceptance only',
	eligible: null,
	ineligible: null,
	enqueued: null,
	outcomes: null
};

describe('MergeQueue', () => {
	let component: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (component) unmount(component);
		component = undefined;
		document.body.innerHTML = '';
	});
	const render = (
		queue: MergeQueueState | undefined,
		more: { enabled?: boolean; writable?: boolean; onchanged?: () => void } = {}
	) => {
		component = mount(MergeQueue, { target: document.body, props: { queue, ...more } });
		flushSync();
	};
	const el = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
	const text = (id: string) => el(id)?.textContent?.replace(/\s+/g, ' ').trim();

	it('lists the eligible stories in queue order, and the batch with its step', () => {
		render(running);
		const items = [...el('merge-queue-order')!.querySelectorAll('li')];
		expect(items.map((li) => li.dataset.story)).toEqual(['S-0003', 'S-0001']);
		expect(items[0].textContent!.replace(/\s+/g, ' ').trim()).toBe(
			'1. S-0003 Oldest in review, enqueued'
		);
		expect(items[1].textContent!.replace(/\s+/g, ' ').trim()).toBe('2. S-0001 Next in review');
		expect(text('merge-queue-batch')).toBe('Batch S-0003 at step verify');
		expect(text('merge-queue-ineligible')).toBe('1 not eligible: the reasons are on its card.');
		expect(el('merge-queue-empty')).toBeNull();
		expect(el('merge-queue')!.getAttribute('aria-label')).toBe('Merge queue');
	});

	it('says the queue is empty and there is no batch', () => {
		render({ ...running, eligible: [], ineligible: [], batch: undefined });
		expect(text('merge-queue-empty')).toBe('Empty: no story in review is eligible.');
		expect(text('merge-queue-batch')).toBe('No batch.');
		expect(el('merge-queue-order')).toBeNull();
		expect(el('merge-queue-ineligible')).toBeNull();
	});

	it('says when the next batch’s window ends and how full it is, in place of no batch (S-0552)', () => {
		render({
			...running,
			batch: undefined,
			window: { ends: '2026-10-31T07:41:00Z', stories: ['S-0003'], batch_max: 4 }
		});
		expect(localTime('2026-10-31T07:41:00Z')).toMatch(/^2026-10-3\d \d\d:41 \S+$/);
		expect(text('merge-queue-window')).toBe(
			`Next batch fills until ${localTime('2026-10-31T07:41:00Z')}: 1 of 4 stories (S-0003).`
		);
		expect(el('merge-queue-batch')).toBeNull();
	});

	it('shows no window without one, nor while a batch is under way', () => {
		render({ ...running, batch: undefined });
		expect(el('merge-queue-window')).toBeNull();
		expect(text('merge-queue-batch')).toBe('No batch.');
		unmount(component!);
		render({
			...running,
			window: { ends: '2026-10-31T07:41:00Z', stories: ['S-0003'], batch_max: 4 }
		});
		expect(el('merge-queue-window')).toBeNull();
		expect(text('merge-queue-batch')).toBe('Batch S-0003 at step verify');
	});

	it('takes null lists from flai as empty', () => {
		render({ mode: 'local', eligible: null, ineligible: null, enqueued: null, outcomes: null });
		expect(text('merge-queue-empty')).toBe('Empty: no story in review is eligible.');
	});

	it('says the queue does not run under pull-request acceptance, with flai’s reason, in place of it', () => {
		render(off);
		expect(text('merge-queue-off')).toBe(
			'The merge queue does not run under pull-request acceptance. Why: the merge queue runs under local acceptance only'
		);
		expect(el('merge-queue-order')).toBeNull();
		expect(el('merge-queue-batch')).toBeNull();
		expect(el('merge-queue-empty')).toBeNull();
	});

	it('says the flai on the host sends no merge queue when the board has none', () => {
		render(undefined);
		expect(text('merge-queue-absent')).toBe(
			'No merge queue: the flai on the host sends none, being older than the queue or unable to read it.'
		);
		expect(el('merge-queue-batch')).toBeNull();
	});

	it('shows a passed batch’s result with its summary', () => {
		render({
			...running,
			batch: {
				stories: ['S-0003', 'S-0001'],
				step: 'verified',
				result: { passed: true, summary: 'every tier passed', finished_at: '2026-10-18T11:00:00Z' }
			}
		});
		expect(text('merge-queue-batch')).toMatch(
			/^Batch S-0003, S-0001 at step verified Passed, 2026-10-1\d \d\d:\d\d .+: every tier passed$/
		);
		expect(el('merge-queue-result')!.className).toContain('text-good');
		expect(el('merge-queue-dropped')).toBeNull();
	});

	it('shows a failed batch’s result: the tier it stopped at and why', () => {
		render({
			...running,
			batch: {
				stories: ['S-0003'],
				step: 'verified',
				result: {
					passed: false,
					stopped_at: 'integration',
					summary: 'TestLanding failed',
					finished_at: '2026-10-18T11:00:00Z'
				}
			}
		});
		expect(text('merge-queue-result')).toMatch(
			/^Failed at integration, 2026-10-1\d \d\d:\d\d .+: TestLanding failed$/
		);
		expect(el('merge-queue-result')!.className).toContain('text-danger');
	});

	it('shows a dropped batch’s reason, who dropped it, and when', () => {
		render({
			...running,
			batch: {
				stories: ['S-0003'],
				step: 'verify',
				dropped: {
					reason: 'S-0003 was removed from the queue by alex',
					by: 'alex',
					at: '2026-10-18T11:00:00Z'
				}
			}
		});
		expect(text('merge-queue-dropped')).toMatch(
			/^Dropped by alex, 2026-10-1\d \d\d:\d\d .+: S-0003 was removed from the queue by alex$/
		);
		expect(el('merge-queue-result')).toBeNull();
	});

	describe('a red batch’s bisection and landing (S-0400)', () => {
		const failed = {
			passed: false,
			stopped_at: 'unit',
			summary: 'TestRebase failed',
			finished_at: '2026-10-19T09:52:00Z'
		};
		const red = {
			stories: ['S-0001', 'S-0002', 'S-0003', 'S-0004'],
			started_at: '2026-10-19T09:30:00Z',
			result: failed
		};
		const marks = () =>
			[...el('merge-queue-batch')!.querySelectorAll('[data-story]')].map((s) => {
				const next = s.nextElementSibling;
				const mark = next?.getAttribute('data-testid') === 'merge-queue-mark' ? next : null;
				return `${s.textContent} ${mark?.textContent ?? ''}`.trim().replace(/,$/, '');
			});
		const steps = () =>
			[...el('merge-queue-bisect')!.querySelectorAll('li')].map((li) =>
				li.textContent!.replace(/\s+/g, ' ').trim()
			);
		const passedStep = {
			stories: ['S-0001', 'S-0002'],
			commit: '0123456789abcdef',
			started_at: '2026-10-19T09:53:00Z',
			result: { passed: true, finished_at: '2026-10-19T10:00:00Z' }
		};

		it('shows each step of a bisection under way: one passed, one running', () => {
			render({
				...running,
				batch: {
					...red,
					step: 'bisecting 2 of 4',
					bisect: {
						steps: [
							passedStep,
							{
								stories: ['S-0001', 'S-0002', 'S-0003'],
								commit: '89abcdef01234567',
								started_at: '2026-10-19T10:01:00Z'
							}
						],
						good: 2,
						bad: 4
					}
				}
			});
			expect(steps()).toEqual([
				'Bisect 1: main with S-0001, S-0002 at 0123456, passed',
				'Bisect 2: main with S-0001, S-0002, S-0003 at 89abcde, running'
			]);
			expect(el('merge-queue-bisect')!.getAttribute('aria-label')).toBe('Bisection');
			expect(el('merge-queue-failing')).toBeNull();
			expect(el('merge-queue-mark')).toBeNull();
			expect(text('merge-queue-batch')).toMatch(
				/^Batch S-0001, S-0002, S-0003, S-0004 at step bisecting 2 of 4 /
			);
		});

		it('names the story a bisection found as sent back, and the stories after it as still enqueued', () => {
			render({
				...running,
				batch: {
					...red,
					step: 'landing S-0001',
					bisect: {
						steps: [
							passedStep,
							{
								stories: ['S-0001', 'S-0002', 'S-0003'],
								commit: '89abcdef01234567',
								started_at: '2026-10-19T10:01:00Z',
								result: failed
							}
						],
						good: 2,
						bad: 3,
						failing: 'S-0003',
						commit: '89abcdef01234567',
						result: failed
					},
					landing: { stories: ['S-0001', 'S-0002'], landed: [], head: 'fedcba9876543210' }
				}
			});
			expect(steps()[1]).toBe(
				'Bisect 2: main with S-0001, S-0002, S-0003 at 89abcde, failed at unit: TestRebase failed'
			);
			expect(text('merge-queue-failing')).toBe(
				'The batch fails with S-0003 at 89abcde: sent back to in-progress.'
			);
			expect(marks()).toEqual([
				'S-0001 (to land)',
				'S-0002 (to land)',
				'S-0003 (sent back)',
				'S-0004 (still enqueued)'
			]);
			const sentBack = document.querySelectorAll('[data-testid="merge-queue-mark"]')[2];
			expect(sentBack.className).toContain('text-danger');
		});

		it('marks the stories a landing has landed and those it has still to land', () => {
			render({
				...running,
				batch: {
					stories: ['S-0001', 'S-0002'],
					started_at: '2026-10-19T09:30:00Z',
					step: 'landing S-0002',
					result: { passed: true, finished_at: '2026-10-19T09:48:00Z' },
					landing: { stories: ['S-0001', 'S-0002'], landed: ['S-0001'], head: 'fedcba98' }
				},
				outcomes: [{ story: 'S-0001', outcome: 'landed', at: '2026-10-19T09:50:00Z' }]
			});
			expect(marks()).toEqual(['S-0001 (landed)', 'S-0002 (to land)']);
			expect(text('merge-queue-batch')).toMatch(
				/^Batch S-0001 \(landed\), S-0002 \(to land\) at step landing S-0002 Passed/
			);
			expect(el('merge-queue-bisect')).toBeNull();
		});

		it('takes a failing outcome since the batch started as sent back, and none from before', () => {
			const batch = { ...red, step: 'verified' };
			const at = (t: string) => [{ story: 'S-0002', outcome: 'failing', at: t }];
			expect(batchMark(batch, 'S-0002', at('2026-10-19T10:30:00Z'))).toBe('sent back');
			expect(batchMark(batch, 'S-0003', at('2026-10-19T10:30:00Z'))).toBe('still enqueued');
			expect(batchMark(batch, 'S-0001', at('2026-10-19T10:30:00Z'))).toBeUndefined();
			expect(batchMark(batch, 'S-0002', at('2026-10-18T10:30:00Z'))).toBeUndefined();
			expect(batchMark(batch, 'S-0002', null)).toBeUndefined();
		});
	});

	describe('a story the main checkout’s uncommitted files hold back (S-0402, S-1046)', () => {
		const command = "git stash push -- a.txt 'b c.md'";
		const setAside: Action = {
			method: 'main.stash',
			params: { paths: ['a.txt', 'b c.md'], hold: 'dirty_main', story: 'S-0004' },
			label: 'Set the changes aside',
			follow: { kind: 'run' },
			confirm:
				"Set aside the main checkout's uncommitted changes to a.txt, b c.md in a stash named for this hold? They stay in the stash until you restore them."
		};
		const dirty: MergeQueueState = {
			...running,
			ineligible: [
				...running.ineligible!,
				{
					...entry('S-0004', 'Overwrites'),
					reasons: [
						{
							kind: 'dirty_main',
							text: 'S-0004’s change would overwrite a.txt, b c.md, which the main checkout has not committed',
							paths: ['a.txt', 'b c.md'],
							command,
							actions: [setAside]
						}
					]
				}
			]
		};
		const stash = 'flai: dirty_main hold for S-0004 at 2026-12-25T01:20:00Z';
		// main.stash's run passed, its run record naming the stash in its detail
		const passed = { state: 'passed' as const, detail: `Set aside in the stash ${stash}` };
		let tell: ((s: RunState) => void) | undefined;
		beforeEach(() => {
			run.mockImplementation((_a: Action, f: (s: RunState) => void) => {
				tell = f;
				f({ state: 'running' });
				return () => {};
			});
		});
		afterEach(() => {
			run.mockReset();
			tell = undefined;
		});
		const click = (id: string) => {
			const box = el('merge-queue-held-back-actions')!;
			box.querySelector<HTMLElement>(`[data-testid="${id}"]`)!.click();
			flushSync();
		};

		it('names the story and its files, with Set the changes aside in place of a command to copy', () => {
			render(dirty, { writable: true });
			const rows = document.querySelectorAll('[data-testid="merge-queue-held-back-row"]');
			expect(rows).toHaveLength(1);
			expect(el('merge-queue-held-back-row')!.dataset.story).toBe('S-0004');
			expect(text('merge-queue-held-back-row')).toBe('S-0004: a.txt, b c.md Set the changes aside');
			expect(text('merge-queue-held-back')).toMatch(
				/^Held back: .+ Commit them, or set them aside/
			);
			expect(text('merge-queue')).not.toContain('git stash push');
			expect(el('merge-queue-held-back-command')).toBeNull();
			expect(el('merge-queue-held-back-copy')).toBeNull();
			expect(text('merge-queue-ineligible')).toBe(
				'2 not eligible: the reasons are on their cards.'
			);
		});

		it('runs main.stash with the hold’s paths once its question is answered', () => {
			render(dirty, { writable: true });
			click('action-button');
			expect(run).not.toHaveBeenCalled();
			expect(text('action-confirm')).toContain(setAside.confirm);
			click('action-confirm-yes');
			expect(run).toHaveBeenCalledOnce();
			expect(run.mock.calls[0][0]).toEqual(setAside);
		});

		it('names the stash once the run passes, has the page read the queue again, and keeps the stash once the row goes', () => {
			const onchanged = vi.fn();
			const props = $state({ queue: dirty, writable: true, onchanged });
			component = mount(MergeQueue, { target: document.body, props });
			flushSync();
			click('action-button');
			click('action-confirm-yes');
			expect(el('merge-queue-set-aside')).toBeNull();
			tell!(passed);
			flushSync();
			expect(onchanged).toHaveBeenCalledOnce();
			expect(el('merge-queue-set-aside-row')!.dataset.story).toBe('S-0004');
			expect(text('merge-queue-set-aside-row')).toBe(
				`Set aside: S-0004's changes are in the stash ${stash}. To get them back once it has landed, restore them on Main checkout.`
			);
			expect(el('merge-queue-restore')!.getAttribute('href')).toBe('/ops/checkout');
			// the page read the queue again, which no longer holds S-0004 back
			props.queue = running;
			flushSync();
			expect(el('merge-queue-held-back')).toBeNull();
			expect(text('merge-queue-set-aside-row')).toContain(stash);
		});

		it('names no stash, and has nothing read again, when the run fails', () => {
			const onchanged = vi.fn();
			render(dirty, { writable: true, onchanged });
			click('action-button');
			click('action-confirm-yes');
			tell!({ state: 'failed', reason: 'nothing was set aside: the main checkout is mid-rebase' });
			flushSync();
			expect(text('action-failed')).toContain('mid-rebase');
			expect(onchanged).not.toHaveBeenCalled();
			expect(el('merge-queue-set-aside')).toBeNull();
		});

		it('offers no button while the dashboard cannot write, nor for a reason without actions', () => {
			render(dirty);
			expect(text('merge-queue-held-back-row')).toBe('S-0004: a.txt, b c.md');
			expect(el('merge-queue-held-back-actions')).toBeNull();
			unmount(component!);
			const reason = dirty.ineligible![1].reasons![0];
			const bare = { ...dirty.ineligible![1], reasons: [{ ...reason, actions: undefined }] };
			render({ ...dirty, ineligible: [bare] }, { writable: true });
			expect(el('merge-queue-held-back-actions')).toBeNull();
			expect(text('merge-queue')).not.toContain('git stash push');
		});

		it('lists none when no story is held back', () => {
			render(running);
			expect(el('merge-queue-held-back')).toBeNull();
			expect(el('merge-queue-held-back-row')).toBeNull();
			expect(el('merge-queue-set-aside')).toBeNull();
		});

		it('marks a story the landing held back as held back, not to land', () => {
			const batch = {
				stories: ['S-0001', 'S-0002'],
				step: 'landing S-0002',
				landing: {
					stories: ['S-0001', 'S-0002'],
					landed: ['S-0001'],
					head: 'fedcba98',
					held_back: [{ story: 'S-0002', paths: ['a.txt'] }]
				}
			};
			expect(batchMark(batch, 'S-0002')).toBe('held back');
			expect(batchMark(batch, 'S-0001')).toBe('landed');
			render({ ...running, batch });
			const mark = document.querySelectorAll('[data-testid="merge-queue-mark"]')[1];
			expect(mark.textContent).toBe('(held back)');
			expect(mark.className).toContain('text-warn');
		});
	});

	describe('a story whose close-out runs at its new head (I-0384)', () => {
		const closing = (job?: CloseoutProgress): MergeQueueState => ({
			...running,
			ineligible: [
				...running.ineligible!,
				{
					...entry('S-0005', 'Synced'),
					reasons: [
						{
							kind: 'verify_running',
							text: 'S-0005 has no flai verify result yet, and close-out job S-0005-j1 runs at 0123456789ab, at its step flai verify: S-0005 is eligible once it passes',
							...(job ? { job } : {})
						}
					]
				}
			]
		});

		it('names the running job, its head, step, and start, not a failure', () => {
			render(
				closing({
					id: 'S-0005-j1',
					started: '2026-10-18T11:00:00Z',
					head: '0123456789abcdef0123',
					step: 'flai verify'
				})
			);
			const rows = document.querySelectorAll('[data-testid="merge-queue-closing-out-row"]');
			expect(rows).toHaveLength(1);
			expect(el('merge-queue-closing-out-row')!.dataset.story).toBe('S-0005');
			expect(text('merge-queue-closing-out-row')).toBe(
				`S-0005: Close-out running at 0123456789ab: job S-0005-j1, at flai verify, since ${localTime('2026-10-18T11:00:00Z')}.`
			);
			const box = el('merge-queue-closing-out')!;
			expect(box.querySelector('.text-danger')).toBeNull();
			expect(text('merge-queue-closing-out')).toMatch(/^Closing out: each is eligible once/);
		});

		it('gives flai’s text for a reason without its job', () => {
			render(closing());
			expect(text('merge-queue-closing-out-row')).toBe(
				'S-0005: S-0005 has no flai verify result yet, and close-out job S-0005-j1 runs at 0123456789ab, at its step flai verify: S-0005 is eligible once it passes'
			);
		});

		it('lists none when no close-out runs', () => {
			render(running);
			expect(el('merge-queue-closing-out')).toBeNull();
		});
	});

	it('says who held the queue and when', () => {
		render({ ...running, held: true, held_by: 'alex', held_at: '2026-10-18T10:30:00Z' });
		expect(text('merge-queue-held')).toMatch(
			/^Held by alex at 2026-10-1\d \d\d:\d\d .+: no batch is built until it is resumed\.$/
		);
	});

	it('says the preflight holds the queue until main is clean, with each file, its findings, and the thread (S-0549)', () => {
		const since = '2026-11-01T08:00:00Z';
		const finding = {
			tier: 'lint',
			checkout: 'main',
			path: 'wip/kanban/tasks/T-0001-a.md',
			line: 12,
			level: 'error',
			rule: 'MD051',
			alias: 'link-fragments',
			message: 'Link fragments should be valid'
		};
		render({
			...running,
			held: true,
			held_by: 'alex',
			held_at: '2026-11-01T07:00:00Z',
			preflight: {
				since,
				main: 'abc',
				findings: [
					finding,
					{ ...finding, line: 20, rule: 'MD009', message: 'Trailing spaces' },
					{ tier: 'flai-check', checkout: 'main', path: 'design/b.md', message: 'broken link' }
				],
				thread: 'TH-0042'
			}
		});
		expect(text('merge-queue-held')).toMatch(/^Held by alex/);
		const hold = el('merge-queue-preflight')!;
		expect(hold.querySelector('p')!.className).toContain('text-warn');
		expect(hold.querySelector('p')!.textContent!.replace(/\s+/g, ' ').trim()).toBe(
			`Held by the preflight since ${localTime(since)}: the landing would fail on the main checkout's files below, so no batch is built until main is clean. The queue changes none of them; fix them, and the next look builds the batch.`
		);
		const files = [
			...document.querySelectorAll<HTMLElement>('[data-testid="merge-queue-preflight-file"]')
		];
		expect(files.map((f) => f.dataset.path)).toEqual([
			'wip/kanban/tasks/T-0001-a.md',
			'design/b.md'
		]);
		const findings = (f: HTMLElement) =>
			[...f.querySelectorAll('[data-testid="merge-queue-preflight-finding"]')].map((li) =>
				li.textContent!.replace(/\s+/g, ' ').trim()
			);
		expect(findings(files[0])).toEqual([
			'line 12: MD051 Link fragments should be valid',
			'line 20: MD009 Trailing spaces'
		]);
		expect(findings(files[1])).toEqual(['broken link']);
		expect(text('merge-queue-preflight-thread')).toBe('Thread to the operator: TH-0042.');
		const link = el('merge-queue-preflight-thread')!.querySelector('a')!;
		expect(link.getAttribute('href')).toMatch(/\/threads\?thread=TH-0042$/);
	});

	it('shows no preflight hold without one, and no thread link before flai serve opens it', () => {
		render(running);
		expect(el('merge-queue-preflight')).toBeNull();
		unmount(component!);
		render({
			...running,
			preflight: {
				since: '2026-11-01T08:00:00Z',
				findings: [{ tier: 'lint', checkout: 'main', path: 'a.md', message: 'x' }]
			}
		});
		expect(el('merge-queue-preflight')).not.toBeNull();
		expect(el('merge-queue-preflight-thread')).toBeNull();
	});

	describe('links each story it names and each ID in flai’s text (S-1052)', () => {
		afterEach(() => run.mockReset());
		// The IDs linked under an element, in order, each checked to lead to its item.
		const linked = (e: Element) =>
			[...e.querySelectorAll<HTMLAnchorElement>('a[data-testid="id-link"]')].map((a) => {
				const id = a.dataset.id!;
				if (/^[EST]-/.test(id)) expect(a.getAttribute('href')).toBe(`/items/${id}`);
				return id;
			});
		const red = {
			passed: false,
			stopped_at: 'unit',
			summary: 'TestRebase failed on S-0002’s change, see I-0384',
			finished_at: '2026-10-19T09:52:00Z'
		};

		it('links the stories in the batch, in each bisection step, the one it fails with, and in queue order', () => {
			render({
				...running,
				batch: {
					stories: ['S-0001', 'S-0002', 'S-0003'],
					started_at: '2026-10-19T09:30:00Z',
					step: 'landing S-0001',
					result: red,
					bisect: {
						steps: [
							{
								stories: ['S-0001', 'S-0002'],
								commit: '0123456789abcdef',
								started_at: '2026-10-19T09:53:00Z',
								result: red
							}
						],
						good: 1,
						bad: 2,
						failing: 'S-0002',
						commit: '0123456789abcdef'
					}
				}
			});
			const batch = el('merge-queue-batch')!;
			// the step, landing S-0001, is flai's text, so its ID is linked too
			expect(linked(batch.querySelector('p')!)).toEqual(['S-0001', 'S-0002', 'S-0003', 'S-0001']);
			expect(linked(el('merge-queue-bisect')!.querySelector('li')!)).toEqual([
				'S-0001',
				'S-0002',
				'S-0002',
				'I-0384'
			]);
			const step = el('merge-queue-bisect')!.querySelector('li')!;
			expect(step.textContent!.replace(/\s+/g, ' ').trim()).toBe(
				'Bisect 1: main with S-0001, S-0002 at 0123456, failed at unit: TestRebase failed on S-0002’s change, see I-0384'
			);
			expect(linked(el('merge-queue-failing')!)).toEqual(['S-0002']);
			expect(linked(el('merge-queue-order')!)).toEqual(['S-0003', 'S-0001']);
		});

		it('links the IDs in a failed batch’s summary, and draws a batch with no summary with none', () => {
			const batch = { stories: ['S-0003'], step: 'verified', result: red };
			render({ ...running, batch });
			expect(linked(el('merge-queue-result')!)).toEqual(['S-0002', 'I-0384']);
			expect(text('merge-queue-result')).toMatch(
				/^Failed at unit, 2026-10-1\d \d\d:\d\d .+: TestRebase failed on S-0002’s change, see I-0384$/
			);
			unmount(component!);
			render({ ...running, batch: { ...batch, result: { ...red, summary: undefined } } });
			expect(text('merge-queue-result')).toMatch(/^Failed at unit, 2026-10-1\d \d\d:\d\d \S+\.$/);
			expect(linked(el('merge-queue-result')!)).toEqual([]);
			expect(el('merge-queue-result')!.querySelector('[data-testid="log-text"]')).toBeNull();
		});

		it('links the IDs in a passed batch’s summary and a step’s, and draws a step with no summary with none', () => {
			render({
				...running,
				batch: {
					stories: ['S-0003'],
					step: 'verified',
					result: {
						passed: true,
						summary: 'passed with S-0003',
						finished_at: '2026-10-19T09:52:00Z'
					},
					bisect: {
						steps: [
							{
								stories: ['S-0003'],
								commit: '0123456789abcdef',
								started_at: '2026-10-19T09:53:00Z',
								result: { ...red, summary: undefined }
							}
						],
						good: 0,
						bad: 1
					}
				}
			});
			expect(linked(el('merge-queue-result')!)).toEqual(['S-0003']);
			const step = el('merge-queue-bisect')!.querySelector('li')!;
			expect(step.textContent!.replace(/\s+/g, ' ').trim()).toBe(
				'Bisect 1: main with S-0003 at 0123456, failed at unit'
			);
			expect(linked(step)).toEqual(['S-0003']);
		});

		it('links the IDs in why a batch was dropped, and draws a reason with none as it is', () => {
			const dropped = {
				reason: 'S-0003 left review on TH-0042',
				by: 'alex',
				at: '2026-10-18T11:00:00Z'
			};
			render({ ...running, batch: { stories: ['S-0003'], step: 'verify', dropped } });
			const box = el('merge-queue-dropped')!;
			expect(linked(box)).toEqual(['S-0003', 'TH-0042']);
			expect(box.querySelector('a[data-id="TH-0042"]')!.getAttribute('href')).toBe(
				'/threads?thread=TH-0042'
			);
			unmount(component!);
			render({
				...running,
				batch: {
					stories: ['S-0003'],
					step: 'verify',
					dropped: { ...dropped, reason: 'main moved' }
				}
			});
			expect(linked(el('merge-queue-dropped')!)).toEqual([]);
			expect(text('merge-queue-dropped')).toMatch(/: main moved$/);
		});

		it('links the stories of the batch that fills', () => {
			render({
				...running,
				batch: undefined,
				window: { ends: '2026-10-31T07:41:00Z', stories: ['S-0003', 'S-0001'], batch_max: 4 }
			});
			expect(linked(el('merge-queue-window')!)).toEqual(['S-0003', 'S-0001']);
			expect(text('merge-queue-window')).toMatch(/2 of 4 stories \(S-0003, S-0001\)\.$/);
		});

		it('links the stories held back, set aside, and closing out, and the IDs in what one waits for', () => {
			const passed = {
				state: 'passed' as const,
				detail: 'Set aside in the stash flai: dirty_main hold for S-0004'
			};
			run.mockImplementation((_a: Action, f: (s: RunState) => void) => {
				f(passed);
				return () => {};
			});
			render(
				{
					...running,
					ineligible: [
						{
							...entry('S-0004', 'Overwrites'),
							reasons: [
								{
									kind: 'dirty_main',
									text: 'S-0004 would overwrite a.txt',
									paths: ['a.txt'],
									actions: [
										{
											method: 'main.stash',
											params: { paths: ['a.txt'], hold: 'dirty_main', story: 'S-0004' },
											label: 'Set the changes aside',
											follow: { kind: 'run' }
										}
									]
								}
							]
						},
						{
							...entry('S-0005', 'Synced'),
							reasons: [{ kind: 'verify_running', text: 'S-0005 waits for S-0004 to land' }]
						}
					]
				},
				{ writable: true }
			);
			expect(linked(el('merge-queue-held-back-row')!)).toEqual(['S-0004']);
			expect(linked(el('merge-queue-closing-out-row')!)).toEqual(['S-0005', 'S-0005', 'S-0004']);
			expect(text('merge-queue-closing-out-row')).toBe('S-0005: S-0005 waits for S-0004 to land');
			document.querySelector<HTMLElement>('[data-testid="action-button"]')!.click();
			flushSync();
			expect(linked(el('merge-queue-set-aside-row')!)).toEqual(['S-0004']);
		});

		it('links the IDs in why the queue is off, in a preflight finding, and the preflight’s thread', () => {
			render({ ...off, off_reason: 'ADR-0234 runs it under local acceptance only' });
			expect(linked(el('merge-queue-off')!)).toEqual(['ADR-0234']);
			expect(el('merge-queue-off')!.querySelector('a')!.getAttribute('href')).toBe('/go/ADR-0234');
			unmount(component!);
			render({
				...running,
				held: true,
				held_by: 'alex',
				preflight: {
					since: '2026-11-01T08:00:00Z',
					findings: [
						{
							tier: 'flai-check',
							checkout: 'main',
							path: 'wip/kanban/stories/S-0007-a.md',
							rule: 'links',
							message: 'links T-0021, which is not found'
						},
						{ tier: 'lint', checkout: 'main', path: 'a.md', message: 'trailing spaces' }
					],
					thread: 'TH-0042'
				}
			});
			const findings = [
				...document.querySelectorAll('[data-testid="merge-queue-preflight-finding"]')
			].map((li) => li.textContent!.replace(/\s+/g, ' ').trim());
			expect(findings).toEqual(['links links T-0021, which is not found', 'trailing spaces']);
			const box = el('merge-queue-preflight')!;
			expect(linked(box)).toEqual(['T-0021', 'TH-0042']);
			expect(linked(el('merge-queue-held')!)).toEqual([]);
		});
	});

	describe('the hold switch', () => {
		afterEach(() => api.mockReset());
		const toggle = () => {
			const s = el('merge-queue-hold') as HTMLInputElement;
			s.click();
			flushSync();
		};

		it('holds the queue through flai, then has the page read it again', async () => {
			const onchanged = vi.fn();
			api.mockResolvedValue(answer({ action: 'hold', changed: true, by: 'alex' }));
			render(running, { enabled: true, writable: true, onchanged });
			const s = el('merge-queue-hold') as HTMLInputElement;
			expect(s.getAttribute('role')).toBe('switch');
			expect(s.checked).toBe(false);
			toggle();
			await settle();
			expect(api).toHaveBeenCalledWith('/api/queue', expect.objectContaining({ method: 'POST' }));
			expect(JSON.parse(api.mock.calls[0][1].body)).toEqual({ held: true });
			expect(onchanged).toHaveBeenCalledOnce();
			expect(el('merge-queue-hold-error')).toBeNull();
		});

		it('resumes a held queue', async () => {
			api.mockResolvedValue(answer({ action: 'resume', changed: true, by: 'alex' }));
			render({ ...running, held: true, held_by: 'alex' }, { enabled: true, writable: true });
			expect((el('merge-queue-hold') as HTMLInputElement).checked).toBe(true);
			toggle();
			await settle();
			expect(JSON.parse(api.mock.calls[0][1].body)).toEqual({ held: false });
		});

		it('shows what flai said when the hold is refused, and has nothing read again', async () => {
			const onchanged = vi.fn();
			api.mockResolvedValue(
				answer({ error: 'the host action "merge-queue" is not enabled for this project' }, 403)
			);
			render(running, { enabled: true, writable: true, onchanged });
			toggle();
			await settle();
			expect(text('merge-queue-hold-error')).toBe(
				'the host action "merge-queue" is not enabled for this project'
			);
			expect(el('merge-queue-hold-error')!.querySelector('a')).toBeNull();
			expect(onchanged).not.toHaveBeenCalled();
		});

		it('links the IDs in flai’s refusal of a hold (S-1052)', async () => {
			api.mockResolvedValue(
				answer({ error: 'the batch of S-0003 lands now; hold after it (TH-0042)' }, 409)
			);
			render(running, { enabled: true, writable: true });
			toggle();
			await settle();
			expect(text('merge-queue-hold-error')).toBe(
				'the batch of S-0003 lands now; hold after it (TH-0042)'
			);
			const links = [...el('merge-queue-hold-error')!.querySelectorAll('a')];
			expect(links.map((a) => a.getAttribute('href'))).toEqual([
				'/items/S-0003',
				'/threads?thread=TH-0042'
			]);
		});

		it('is offered only while the action is on and the dashboard can write, and offers its Turn on', async () => {
			api.mockImplementation(async (url: string) =>
				url === '/api/settings' ? answer({ here: true }) : answer({}, 404)
			);
			render(running, { enabled: false, writable: true });
			await settle();
			expect(el('merge-queue-hold')).toBeNull();
			expect(text('merge-queue-disabled')).toContain(
				'The merge-queue host action is off for this project. No batch runs until it is on.'
			);
			expect(text('merge-queue-disabled')).not.toContain('flai serve enable');
			const turnOn = el('merge-queue-disabled')!.querySelector('[data-testid="action-button"]');
			expect(turnOn?.textContent).toContain('Turn on merge-queue');
			unmount(component!);
			render(running, { enabled: true, writable: false });
			expect(el('merge-queue-hold')).toBeNull();
			expect(el('merge-queue-disabled')).toBeNull();
			unmount(component!);
			render(running);
			expect(el('merge-queue-hold')).toBeNull();
			expect(el('merge-queue-disabled')).toBeNull();
		});
	});
});

describe('verifying', () => {
	it('is true for a batch not dropped, in a queue that runs, being bisected or landed too (S-0400)', () => {
		const batch = { stories: ['S-0003'], step: 'verify' };
		expect(verifying({ ...running, batch })).toBe(true);
		expect(
			verifying({ ...running, batch: { ...batch, result: { passed: true, finished_at: 'x' } } })
		).toBe(true);
		expect(
			verifying({ ...running, batch: { ...batch, dropped: { reason: 'r', by: 'a', at: 'x' } } })
		).toBe(false);
		expect(verifying({ ...running, batch: undefined })).toBe(false);
		expect(verifying({ ...off, batch })).toBe(false);
		expect(verifying(undefined)).toBe(false);
		expect(verifying(null)).toBe(false);
	});
});

describe('refusalOf', () => {
	it('takes flai’s sentence and reasons, else its error, else the status', () => {
		const reasons = [{ kind: 'verify_missing', text: 'no result' }];
		expect(refusalOf({ text: 'not enqueued', reasons, error: 'x' }, '422')).toEqual({
			text: 'not enqueued',
			reasons
		});
		expect(refusalOf({ error: 'disabled' }, '403')).toEqual({ text: 'disabled', reasons: [] });
		expect(refusalOf(null, 'Bad Gateway')).toEqual({ text: 'Bad Gateway', reasons: [] });
	});
});

describe('queueMarks', () => {
	it('gives each eligible story its place and each other story its reasons', () => {
		expect(queueMarks(running)).toEqual({
			'S-0003': { place: 1 },
			'S-0001': { place: 2 },
			'S-0002': {
				reasons: [{ kind: 'criteria_unticked', text: 'acceptance 2 unticked', criteria: [2] }]
			}
		});
	});

	it('marks no story while the queue is off or absent', () => {
		expect(queueMarks(off)).toEqual({});
		expect(queueMarks(undefined)).toEqual({});
	});
});

describe('stashOf', () => {
	it('takes the stash’s name of a passed run’s detail, and none of any other end', () => {
		const stash = 'flai: dirty_main hold at 2026-12-25T01:20:00Z';
		const passed = { state: 'passed' as const, detail: `Set aside in the stash ${stash}` };
		expect(stashOf(passed)).toBe(stash);
		expect(stashOf({ state: 'passed' })).toBeUndefined();
		expect(stashOf({ state: 'passed', detail: 'Set aside in the stash ' })).toBeUndefined();
		expect(stashOf({ state: 'passed', detail: 'Deployed abc' })).toBeUndefined();
		expect(stashOf({ state: 'failed', reason: 'refused' })).toBeUndefined();
	});
});
