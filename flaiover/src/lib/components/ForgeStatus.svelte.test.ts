import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action, RunState } from '$lib/actions';

const run = vi.fn();
vi.mock('$lib/actions', () => ({ run: (...args: unknown[]) => run(...args) }));
const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

import ForgeStatus, { type ForgePush, type PullRequestStatus } from './ForgeStatus.svelte';

const STATUS: PullRequestStatus = {
	story: 'S-0394',
	pull_request: 7,
	url: 'https://github.com/bytepunx/system-flow/pull/7',
	head_sha: '0123456789abcdef0123456789abcdef01234567',
	read_at: '2026-10-17T10:00:00Z',
	checks: [
		{
			name: 'flai',
			state: 'failed',
			url: 'https://github.com/bytepunx/system-flow/actions/runs/1',
			summary: 'go test failed in internal/forge',
			since: '2026-10-17T09:58:00Z'
		},
		{ name: 'flaiover', state: 'pending', since: '2026-10-17T09:57:00Z' },
		{
			name: 'template',
			state: 'passed',
			url: 'https://github.com/bytepunx/system-flow/actions/runs/2',
			since: '2026-10-17T09:56:00Z'
		}
	],
	reviews: [
		{
			author: 'alex',
			state: 'changes-requested',
			url: 'https://github.com/bytepunx/system-flow/pull/7#pullrequestreview-1',
			body: 'Name the check.',
			submitted_at: '2026-10-17T09:59:00Z'
		},
		{ author: 'sam', state: 'approved', submitted_at: '2026-10-17T09:55:00Z' }
	]
};

describe('ForgeStatus', () => {
	let component: ReturnType<typeof mount> | undefined;
	const render = (status: PullRequestStatus | null) => {
		component = mount(ForgeStatus, { target: document.body, props: { status } });
		flushSync();
	};
	afterEach(() => {
		if (component) unmount(component);
		component = undefined;
		run.mockReset();
		api.mockReset();
		document.body.innerHTML = '';
	});
	const text = (el: Element) => (el.textContent ?? '').replace(/\s+/g, ' ').trim();

	it('renders nothing when the story has no pull request', () => {
		render(null);
		expect(document.querySelector('[data-testid="forge-status"]')).toBeNull();
		expect(document.body.textContent).toBe('');
	});

	it('links to the pull request on the forge, with its head commit and when it was read', () => {
		render(STATUS);
		const link = document.querySelector<HTMLAnchorElement>('h2 a')!;
		expect(text(link)).toBe('Pull request #7');
		expect(link.getAttribute('href')).toBe(STATUS.url);
		expect(link.getAttribute('target')).toBe('_blank');
		const line = text(document.querySelector('[data-testid="forge-status"] p')!);
		expect(line).toContain('0123456789ab');
		expect(line).not.toContain('0123456789abc');
		// in the local zone (S-0329): the tests run in New York
		expect(line).toContain('2026-10-17 06:00 EDT');
	});

	it("lists each required check's name and state, its log link when it has one, and its summary", () => {
		render(STATUS);
		const rows = [...document.querySelectorAll('[data-check]')];
		expect(rows.map(text)).toEqual([
			'failed flai log go test failed in internal/forge',
			'pending flaiover',
			'passed template log'
		]);
		const failed = rows[0].querySelector('[data-state]')!;
		expect(failed.getAttribute('data-state')).toBe('failed');
		expect(failed.className).toContain('text-danger');
		expect(rows[1].querySelector('[data-state]')!.className).toContain('text-warn');
		expect(rows[2].querySelector('[data-state]')!.className).toContain('text-good');
		const log = rows[0].querySelector<HTMLAnchorElement>('a')!;
		expect(log.getAttribute('href')).toBe(STATUS.checks[0].url);
		expect(log.getAttribute('aria-label')).toBe('flai log');
		expect(rows[1].querySelector('a')).toBeNull();
		expect(rows[0].closest('ul')).not.toBeNull();
	});

	// S-1082
	const linked = (el: Element) =>
		[...el.querySelectorAll<HTMLElement>('[data-testid="id-link"]')].map((a) => a.dataset.id);

	it('links the IDs a check’s summary names, and draws none for a check with no summary', () => {
		const [failed, pending, passed] = STATUS.checks;
		const summary = 'S-0777 waits on TH-0777';
		render({ ...STATUS, checks: [{ ...failed, summary }, pending, { ...passed, summary: 'ok' }] });
		const rows = [...document.querySelectorAll('[data-check]')];
		expect(text(rows[0].querySelector('p')!)).toBe(summary);
		expect(rows.map(linked)).toEqual([['S-0777', 'TH-0777'], [], []]);
		expect(rows[1].querySelector('p')).toBeNull();
		expect(text(rows[2].querySelector('p')!)).toBe('ok');
	});

	it("lists each review's author and state, and its link when it has one", () => {
		render(STATUS);
		const rows = [...document.querySelectorAll('[data-review]')];
		expect(rows.map(text)).toEqual(['changes requested alex review', 'approved sam']);
		expect(rows[0].querySelector('[data-state]')!.className).toContain('text-danger');
		expect(rows[1].querySelector('[data-state]')!.className).toContain('text-good');
		expect(rows[0].querySelector('a')!.getAttribute('href')).toBe(STATUS.reviews[0].url);
		expect(rows[1].querySelector('a')).toBeNull();
	});

	it('says so when there are no required checks and no reviews', () => {
		render({ ...STATUS, checks: [], reviews: [] });
		const body = text(document.querySelector('[data-testid="forge-status"]')!);
		expect(body).toContain('Required checks None required.');
		expect(body).toContain('Reviews None yet.');
	});

	// S-1042: what the last push did, and while a push is due, Push to the forge above the pull
	// request; once its run ends, the page is asked to read the pull request again.
	describe('the push', () => {
		const PUSH: Action = {
			method: 'forge.push',
			params: { id: 'S-0394' },
			label: 'Push to the forge',
			follow: { kind: 'run' },
			host_action: 'forge',
			enabled: true
		};
		const labels = () =>
			[...document.querySelectorAll('[data-testid="action-button"]')].map((b) =>
				(b.textContent ?? '').trim()
			);
		const mountWith = (props: Record<string, unknown>) => {
			component = mount(ForgeStatus, { target: document.body, props: props as never });
			flushSync();
		};

		it('draws Push to the forge above the pull request where actions are given', () => {
			mountWith({ status: STATUS, actions: [PUSH] });
			expect(labels()).toEqual(['Push to the forge']);
			const box = document.querySelector('[data-testid="forge-push-actions"]')!;
			const heading = document.querySelector('[data-testid="forge-status"] h2')!;
			const after = box.compareDocumentPosition(heading) & Node.DOCUMENT_POSITION_FOLLOWING;
			expect(after).toBeTruthy();
		});

		it('draws no button where no actions are given', () => {
			mountWith({ status: STATUS });
			expect(labels()).toEqual([]);
			expect(document.querySelector('[data-testid="forge-push-actions"]')).toBeNull();
			unmount(component!);
			mountWith({ status: STATUS, actions: [] });
			expect(labels()).toEqual([]);
		});

		it('shows the button while a push is due, even with no pull request read yet', () => {
			mountWith({ status: null, actions: [PUSH] });
			expect(labels()).toEqual(['Push to the forge']);
			expect(document.querySelector('[data-testid="forge-no-pull-request"]')).not.toBeNull();
			expect(document.querySelector('h2')).toBeNull();
		});

		it('asks the page to read the pull request again once the run ends', () => {
			let tell: (s: RunState) => void = () => {};
			run.mockImplementation((_a: Action, f: (s: RunState) => void) => {
				tell = f;
				f({ state: 'running' });
				return () => {};
			});
			const onrefresh = vi.fn();
			mountWith({ status: null, actions: [PUSH], onrefresh });
			(document.querySelector('[data-testid="action-button"]') as HTMLButtonElement).click();
			flushSync();
			expect(run.mock.calls[0][0]).toMatchObject({ method: 'forge.push' });
			expect(onrefresh).not.toHaveBeenCalled();
			tell({ state: 'passed', detail: 'pushed' });
			flushSync();
			expect(onrefresh).toHaveBeenCalledTimes(1);
		});

		it('says in one line what the last push did', () => {
			const line = (push: ForgePush) => {
				mountWith({ status: null, push });
				const p = document.querySelector('[data-testid="forge-push"]')!;
				const said = text(p);
				unmount(component!);
				component = undefined;
				document.body.innerHTML = '';
				return { said, tone: p.className };
			};
			const failed = line({
				outcome: 'failed',
				reason: 'the forge refused the token',
				at: '2026-10-17T10:00:00Z'
			});
			expect(failed.said).toBe(
				'The last push failed 2026-10-17 06:00 EDT: the forge refused the token'
			);
			expect(failed.tone).toContain('text-danger');
			const skipped = line({
				outcome: 'skipped',
				reason: 'no token for the forge',
				at: '2026-10-17T10:00:00Z'
			});
			expect(skipped.said).toBe(
				'The last push was skipped 2026-10-17 06:00 EDT: no token for the forge'
			);
			expect(skipped.tone).toContain('text-warn');
			const pushed = line({
				outcome: 'pushed',
				at: '2026-10-17T10:05:00Z',
				last_pushed: '0123456789abcdef0123456789abcdef01234567',
				pushed_at: '2026-10-17T10:00:00Z'
			});
			expect(pushed.said).toBe('Pushed 0123456789ab to the forge 2026-10-17 06:00 EDT.');
			const forced = line({ outcome: 'pushed', at: '2026-10-17T10:00:00Z', forced: true });
			expect(forced.said).toBe('Force-pushed to the forge 2026-10-17 06:00 EDT.');
		});

		it('links the IDs the push’s reason names, and says no reason where there is none', () => {
			const at = '2026-10-17T10:00:00Z';
			const push = { outcome: 'failed', reason: 'S-0777 waits on TH-0777', at };
			mountWith({ status: null, push });
			const line = () => document.querySelector('[data-testid="forge-push"]')!;
			const failed = 'The last push failed 2026-10-17 06:00 EDT';
			expect(text(line())).toBe(`${failed}: S-0777 waits on TH-0777`);
			expect(linked(line())).toEqual(['S-0777', 'TH-0777']);
			unmount(component!);
			mountWith({ status: null, push: { outcome: 'failed', at } });
			expect(text(line())).toBe(`${failed}.`);
			expect(linked(line())).toEqual([]);
		});

		it('says nothing of a push where none is given', () => {
			mountWith({ status: STATUS });
			expect(document.querySelector('[data-testid="forge-push"]')).toBeNull();
		});
	});
});
