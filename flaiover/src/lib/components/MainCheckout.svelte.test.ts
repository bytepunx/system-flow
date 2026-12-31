// S-1096: the Main checkout page's component draws each part of main.status with something to show
// and with nothing, each button runs the action flai served, the state is read again once a run
// ends, a refusal shows its own actions, a host action that is off has its notice in the button's
// place, every artifact ID is a link, and no command to type is shown.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount, type ComponentProps } from 'svelte';
import type { Action, RunState } from '$lib/actions';

const run = vi.fn();
vi.mock('$lib/actions', async (actual) => ({
	...(await actual<typeof import('$lib/actions')>()),
	run: (...args: unknown[]) => run(...args)
}));

import examples from '../../../../design/components/flaiover/src/lib/components/MainCheckout.examples.json';
import MainCheckout from './MainCheckout.svelte';

type Props = ComponentProps<typeof MainCheckout>;
type Status = Props['status'];
const [ON, OFF, NONE] = examples.examples.map((e) => e.props.status as unknown as Status);

const q = (id: string) => document.querySelector(`[data-testid="${id}"]`);
const text = (id: string) => q(id)?.textContent?.replace(/\s+/g, ' ').trim() ?? '';
const labels = (within = 'main-checkout') =>
	[...(q(within)?.querySelectorAll('[data-testid="action-button"]') ?? [])].map((b) =>
		b.textContent!.trim()
	);
function press(label: string) {
	const b = [...document.querySelectorAll<HTMLButtonElement>('button')].find(
		(x) => x.textContent!.trim() === label
	);
	if (!b) throw new Error(`no button ${label}`);
	b.click();
	flushSync();
}

const onchanged = vi.fn();
let shown: ReturnType<typeof mount> | null = null;
function show(status: Status, props: Partial<Props> = {}) {
	shown = mount(MainCheckout, {
		target: document.body,
		props: { status, settings: true, onchanged, ...props }
	});
	flushSync();
}
/** Ends the runs asked for from now on as s. */
const ends = (s: RunState) =>
	run.mockImplementation((_: Action, on: (s: RunState) => void) => {
		on(s);
		return () => {};
	});

beforeEach(() => {
	ends({ state: 'passed', detail: 'It is done' });
});
afterEach(() => {
	if (shown) unmount(shown);
	shown = null;
	document.body.innerHTML = '';
	run.mockReset();
	onchanged.mockReset();
});

describe('MainCheckout', () => {
	it('on main, says so, and says when nothing is set aside or left on origin', () => {
		show({ ...ON, stashes: [], branches: [] });
		expect(text('checkout-branch')).toContain('It is on main, the main branch.');
		expect(q('checkout-off-main')).toBeNull();
		expect(text('checkout-remote')).toContain('origin, https://example.com/acme/harbour.git.');
		expect(text('checkout-stashes')).toContain('flai holds no changes set aside.');
		expect(text('checkout-branches')).toContain('No finished story has a branch left on origin.');
		expect(q('checkout-waits')).toBeNull();
		expect(labels()).toEqual([]);
	});

	it('off main, lists the commits main lacks and runs each way back flai serves', () => {
		show({ ...OFF, ahead_count: 52 });
		expect(text('checkout-off-main')).toContain(
			'It is on template-upgrade, and the main branch is'
		);
		expect(text('checkout-ahead')).toContain('chore: accept S-0123');
		expect(text('checkout-ahead')).toContain('and 50 more');
		expect(q('checkout-story')).toBeNull();
		expect(text('checkout-branch')).toContain("some of the board's files among them");
		expect(labels('checkout-branch')).toEqual(['Take them to main', 'Leave them on the branch']);
		press('Take them to main');
		expect(run).not.toHaveBeenCalled();
		press('Take them to main');
		expect(run.mock.calls[0][0]).toMatchObject({
			method: 'main.switch',
			params: { commits: 'take' }
		});
		expect(onchanged).toHaveBeenCalledTimes(1);
		expect(text('checkout-said')).toBe('It is done');
	});

	it("on a story's branch, draws the one way back flai serves, and says why main cannot take the commits", () => {
		show({
			...OFF,
			checked: 'story/S-0123',
			fast_forward: false,
			ahead_story: 'story/S-0123',
			actions: [OFF.actions[1]]
		});
		expect(text('checkout-story')).toBe(
			"story/S-0123, a story's branch, holds them, and a story's commits reach main only when you accept the story."
		);
		expect(labels('checkout-branch')).toEqual(['Leave them on the branch']);
		expect(text('checkout-diverged')).toContain('main has commits of its own since');
		expect(
			q('checkout-off-main')?.querySelector('[data-testid="id-link"]')?.getAttribute('data-id')
		).toBe('S-0123');
	});

	it("off a story's branch, names the story's branch that holds the commits", () => {
		show({ ...OFF, ahead_story: 'origin/story/S-0123', actions: [OFF.actions[1]] });
		expect(labels('checkout-branch')).toEqual(['Leave them on the branch']);
		expect(text('checkout-story')).toContain(
			"origin/story/S-0123, a story's branch, holds at least one of them, and"
		);
	});

	it("names a story's branch that holds the one commit main lacks", () => {
		show({ ...OFF, ahead_count: 1, ahead_story: 'story/S-0123', actions: [OFF.actions[1]] });
		expect(text('checkout-story')).toContain("story/S-0123, a story's branch, holds it, and");
	});

	it('on no branch, says that leaving commits nothing holds would lose them', () => {
		show({ ...OFF, checked: '', ahead_kept: false, actions: [] });
		expect(text('checkout-off-main')).toContain('It is on no branch, and the main branch is');
		expect(text('checkout-unkept')).toContain('would lose them');
	});

	it('says when nothing names the main branch, and when a rebase or a merge waits', () => {
		show({ ...OFF, main: '', actions: [], rebase: true, merge: true });
		expect(text('checkout-branch')).toContain('cannot tell which branch');
		expect(text('checkout-waits')).toContain('A rebase and a merge wait in the main checkout');
	});

	it('restores a stash, keeping what came of it beside the button', () => {
		show(ON);
		expect(text('checkout-stash')).toContain('S-0124 held back, set aside');
		expect(text('checkout-stash')).toContain('design/system/overview.md');
		press('Restore the changes');
		press('Restore the changes');
		expect(run.mock.calls[0][0]).toMatchObject({
			method: 'main.restore',
			params: ON.stashes[0].actions[0].params
		});
		expect(onchanged).toHaveBeenCalledTimes(1);
		expect(text('action-passed')).toContain('It is done');
		expect(q('checkout-said')).toBeNull();
	});

	it("names the merge queue's hold for a stash of no story", () => {
		show({ ...ON, stashes: [{ ...ON.stashes[0], hold: 'preflight', story: undefined }] });
		expect(text('checkout-stash')).toContain(
			"The merge queue held back by the merge queue's check"
		);
	});

	it('deletes a branch on origin, and has the forge notice in place of the buttons while it is off', () => {
		show(ON);
		expect(text('checkout-origin-branch')).toContain('S-0123 Show the berths on a map, done, at');
		press('Delete the branch on origin');
		press('Delete the branch on origin');
		expect(run.mock.calls[0][0]).toMatchObject({
			method: 'forge.branch_delete',
			params: ON.branches[0].actions[0].params
		});
		expect(onchanged).toHaveBeenCalledTimes(1);
		unmount(shown!);
		show({
			...ON,
			branches: [{ ...ON.branches[0], actions: [{ ...ON.branches[0].actions[0], enabled: false }] }]
		});
		expect(labels('checkout-branches')).toEqual(['Turn on forge']);
		expect(text('host-action-notice')).toContain('The forge host action is off');
	});

	it('adds the remote at the URL typed, and has the push notice in its place while it is off', () => {
		show(NONE);
		const url = q('checkout-url') as HTMLInputElement;
		url.value = 'https://example.com/acme/harbour.git';
		url.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
		press('Add the remote');
		expect(run.mock.calls[0][0]).toMatchObject({
			method: 'main.remote',
			params: { url: 'https://example.com/acme/harbour.git' },
			host_action: 'push',
			follow: { kind: 'run' }
		});
		expect(onchanged).toHaveBeenCalledTimes(1);
		expect(text('checkout-said')).toBe('It is done');
		unmount(shown!);
		show({ ...NONE, push_enabled: false });
		expect(q('checkout-url')).toBeNull();
		expect(labels('checkout-remote')).toEqual(['Turn on push']);
		press('Turn on push');
		expect(onchanged).toHaveBeenCalledTimes(2);
	});

	it('shows a refusal with its own actions, keeps the URL typed, and reads the state again', () => {
		const accept = {
			method: 'accept.run',
			params: { id: 'S-0123' },
			label: 'Accept S-0123',
			follow: { kind: 'run' }
		} as Action;
		ends({ state: 'failed', reason: 'nothing was added: S-0123 waits', actions: [accept] });
		show(NONE);
		const url = q('checkout-url') as HTMLInputElement;
		url.value = 'https://example.com/x.git';
		url.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
		press('Add the remote');
		expect(text('action-failed')).toContain('nothing was added: S-0123 waits');
		expect(labels('action-refusal-actions')).toEqual(['Accept S-0123']);
		expect(url.value).toBe('https://example.com/x.git');
		expect(onchanged).toHaveBeenCalledTimes(1);
		expect(q('checkout-said')).toBeNull();
	});

	it('links every artifact ID outside a button, and shows no command to type', () => {
		for (const status of [ON, OFF, NONE]) {
			show(status);
			const page = q('main-checkout')!.cloneNode(true) as HTMLElement;
			page.querySelectorAll('a, button').forEach((e) => e.remove());
			expect(page.textContent).not.toMatch(/\b[SETI]-\d{4}\b/);
			expect(page.textContent).not.toMatch(/\b(git|flai) (merge|switch|stash|push|remote|serve)\b/);
			unmount(shown!);
			shown = null;
		}
	});
});
