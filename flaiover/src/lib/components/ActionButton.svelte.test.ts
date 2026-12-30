// ADR-0402 § 5, The button: an action's button through its running state, with a link to where
// the run shows, to its outcome, done, or failed with the refusal's message and its own actions;
// a click while it runs starts nothing, and a confirm answered no starts nothing.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action, RunState } from '$lib/actions';

type OnState = (s: RunState) => void;
const run = vi.fn();
vi.mock('$lib/actions', () => ({ run: (...args: unknown[]) => run(...args) }));

vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace('[...path]', params.path ?? '').replace('[id]', params.id ?? '')
}));

import ActionButton from './ActionButton.svelte';

const deploy: Action = {
	method: 'kluster.deploy',
	params: { story: 'S-0123' },
	label: 'Deploy S-0123',
	follow: { kind: 'kluster', story: 'S-0123' }
};

const q = (id: string) => document.querySelector(`[data-testid="${id}"]`);
const all = (id: string) => [...document.querySelectorAll(`[data-testid="${id}"]`)];
const button = () => q('action-button') as HTMLButtonElement;

/** Each artifact ID drawn as a link within an element, with where it leads (S-1083). */
const idLinks = (within: ParentNode | null) =>
	[...within!.querySelectorAll('[data-testid="id-link"]')].map((a) => [
		a.textContent,
		a.getAttribute('href')
	]);

/** Mounts the button with run held, and gives the onState of the last run started. */
function setup(action: Action = deploy, onEnded?: () => void) {
	const stop = vi.fn();
	let onState: OnState = () => {};
	run.mockImplementation((_a: Action, f: OnState) => {
		onState = f;
		f({ state: 'running' });
		return stop;
	});
	const c = mount(ActionButton, { target: document.body, props: { action, onEnded } });
	flushSync();
	return {
		c,
		stop,
		tell(s: RunState) {
			onState(s);
			flushSync();
		}
	};
}

describe('ActionButton', () => {
	afterEach(() => {
		run.mockReset();
		document.body.innerHTML = '';
	});

	it('draws the label while idle and starts nothing', () => {
		const { c } = setup();
		expect(button().textContent).toBe('Deploy S-0123');
		expect(button().disabled).toBe(false);
		expect(q('action-running')).toBeNull();
		expect(run).not.toHaveBeenCalled();
		unmount(c);
	});

	it('runs on a click and shows the running state with a link to where the run shows', () => {
		const { c, tell } = setup();
		button().click();
		flushSync();
		expect(run).toHaveBeenCalledTimes(1);
		expect(run.mock.calls[0][0]).toEqual(deploy);
		expect(button().disabled).toBe(true);
		expect(button().textContent).toBe('Deploy S-0123…');
		tell({ state: 'running', link: '/ops/deployments', detail: 'kluster deploy running' });
		expect(q('action-running')?.textContent).toContain('kluster deploy running');
		expect((q('action-link') as HTMLAnchorElement).getAttribute('href')).toBe('/ops/deployments');
		unmount(c);
	});

	it('starts nothing on a second click while the run runs', () => {
		const { c } = setup();
		button().click();
		flushSync();
		button().click();
		button().dispatchEvent(new MouseEvent('click'));
		flushSync();
		expect(run).toHaveBeenCalledTimes(1);
		unmount(c);
	});

	it('shows done with its detail and link, tells onEnded, and runs again on a click', () => {
		const onEnded = vi.fn();
		const { c, tell, stop } = setup(deploy, onEnded);
		button().click();
		flushSync();
		tell({ state: 'passed', link: '/ops/deployments', detail: 'Deployed abc123' });
		expect(q('action-passed')?.textContent).toContain('Done: Deployed abc123');
		expect(q('action-link')?.getAttribute('href')).toBe('/ops/deployments');
		expect(onEnded).toHaveBeenCalledWith({
			state: 'passed',
			link: '/ops/deployments',
			detail: 'Deployed abc123'
		});
		expect(button().disabled).toBe(false);
		button().click();
		flushSync();
		expect(stop).toHaveBeenCalled();
		expect(run).toHaveBeenCalledTimes(2);
		unmount(c);
	});

	it('shows a failure with its reason and draws the refusal actions as buttons', () => {
		const { c, tell } = setup();
		button().click();
		flushSync();
		tell({
			state: 'failed',
			reason: 'the host action "kluster" is off for this project',
			actions: [
				{
					method: 'settings.action',
					params: { action: 'kluster', on: true },
					label: 'Turn on kluster',
					follow: { kind: 'answer' }
				}
			]
		});
		expect(q('action-failed')?.textContent).toContain(
			'Failed: the host action "kluster" is off for this project'
		);
		const buttons = all('action-button') as HTMLButtonElement[];
		expect(buttons.map((b) => b.textContent)).toEqual(['Deploy S-0123', 'Turn on kluster']);
		buttons[1].click();
		flushSync();
		expect(run).toHaveBeenCalledTimes(2);
		expect((run.mock.calls[1][0] as Action).method).toBe('settings.action');
		unmount(c);
	});

	// I-0562: what a refused start names as kept to a shell shows on the button that asked for it
	it('draws the reason and Why of a step kept to a shell, alone or beside the refusal actions', () => {
		const { c, tell } = setup();
		const shell = {
			reason: 'flai keeps the name of the variable and never the key.',
			guide: 'docs/operators/index.md#what-you-still-do-in-a-shell'
		};
		button().click();
		flushSync();
		tell({ state: 'failed', reason: 'ROUTER_KEY is unset', actions: [], shell });
		expect(q('action-failed')?.textContent).toContain('Failed: ROUTER_KEY is unset');
		expect(q('refusal-shell-only')?.textContent).toContain(
			'This step stays in a shell on the host.'
		);
		expect(q('refusal-reason')?.textContent).toBe(shell.reason);
		expect(q('refusal-why')?.getAttribute('href')).toBe(`/docs/${shell.guide}`);

		tell({ state: 'failed', reason: 'opencode cannot ask', actions: [deploy], shell });
		expect(all('action-button')).toHaveLength(2);
		expect(q('refusal-shell-only')?.textContent).toContain('Another way stays in a shell');

		tell({ state: 'failed', reason: 'no room', actions: [] });
		expect(q('refusal-shell-only')).toBeNull();
		unmount(c);
	});

	it('asks the confirm question and starts nothing when it is declined', () => {
		const accept: Action = {
			method: 'accept.run',
			params: { id: 'S-0123' },
			label: 'Accept S-0123',
			follow: { kind: 'run', story: 'S-0123' },
			confirm: 'Accept S-0123? This cannot be undone from the dashboard.'
		};
		const { c } = setup(accept);
		button().click();
		flushSync();
		expect(q('action-confirm')?.textContent).toContain('Accept S-0123? This cannot be undone');
		(q('action-confirm-no') as HTMLButtonElement).click();
		flushSync();
		expect(run).not.toHaveBeenCalled();
		expect(q('action-confirm')).toBeNull();
		button().click();
		flushSync();
		(q('action-confirm-yes') as HTMLButtonElement).click();
		flushSync();
		expect(run).toHaveBeenCalledTimes(1);
		expect(button().disabled).toBe(true);
		unmount(c);
	});

	it('links the IDs in the confirm question, the detail, and the reason, and none in a label (S-1083)', () => {
		const { c, tell } = setup({ ...deploy, confirm: 'Deploy S-0123, as TH-0009 asked?' });
		const nested = () => document.querySelector('button a, a a');
		expect(idLinks(document.body)).toEqual([]);
		button().click();
		flushSync();
		expect(q('action-confirm')?.textContent).toContain('Deploy S-0123, as TH-0009 asked?');
		expect(idLinks(q('action-confirm'))).toEqual([
			['S-0123', '/items/S-0123'],
			['TH-0009', '/threads?thread=TH-0009']
		]);
		expect(nested()).toBeNull();
		(q('action-confirm-yes') as HTMLButtonElement).click();
		flushSync();

		tell({ state: 'running', link: '/ops/deployments', detail: 'waiting on S-0007' });
		expect(q('action-running')?.textContent).toContain('Running: waiting on S-0007. Follow it');
		expect(idLinks(q('action-running'))).toEqual([['S-0007', '/items/S-0007']]);
		expect(q('action-link')?.textContent).toBe('Follow it');

		tell({ state: 'passed', link: '/ops/deployments', detail: 'made I-0042' });
		expect(q('action-passed')?.textContent).toContain('Done: made I-0042. See it');
		expect(idLinks(q('action-passed'))).toEqual([['I-0042', '/go/I-0042']]);

		tell({
			state: 'failed',
			reason: 'S-0123 is held by S-0007: see .flai-cache/kluster/logs/s-0123/S-0123.log',
			link: '/ops/deployments',
			actions: [deploy]
		});
		expect(q('action-failed')?.textContent).toContain(
			'Failed: S-0123 is held by S-0007: see .flai-cache/kluster/logs/s-0123/S-0123.log See it'
		);
		expect(idLinks(q('action-failed'))).toEqual([
			['S-0123', '/items/S-0123'],
			['S-0007', '/items/S-0007']
		]);
		expect(q('log-link')?.textContent).toBe('.flai-cache/kluster/logs/s-0123/S-0123.log');
		expect(all('action-button').map((b) => b.textContent)).toEqual([
			'Deploy S-0123',
			'Deploy S-0123'
		]);
		expect(nested()).toBeNull();
		unmount(c);
	});

	it('says a run or an outcome with no detail as it did (S-1083)', () => {
		const { c, tell } = setup();
		button().click();
		flushSync();
		expect(q('action-running')?.textContent?.trim()).toBe('Running.');
		tell({ state: 'passed' });
		expect(q('action-passed')?.textContent?.trim()).toBe('Done.');
		tell({ state: 'failed', reason: 'no room' });
		expect(q('action-failed')?.textContent?.trim()).toBe('Failed: no room');
		expect(idLinks(document.body)).toEqual([]);
		unmount(c);
	});

	it('stops following the run when it goes away', () => {
		const { c, stop } = setup();
		button().click();
		flushSync();
		unmount(c);
		expect(stop).toHaveBeenCalled();
	});
});
