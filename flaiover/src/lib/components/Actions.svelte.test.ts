// ADR-0402 § 4: a message's actions, a button for each whose host action is on, and in the place
// of one whose host action is off, that host action, with a Turn on while settings is on, the shell
// command that turns settings on and the reason while it is off, and no Turn on for a host action
// turned on only in a shell.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action, RunState } from '$lib/actions';

type OnState = (s: RunState) => void;
const run = vi.fn();
vi.mock('$lib/actions', () => ({ run: (...args: unknown[]) => run(...args) }));
const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

import Actions from './Actions.svelte';

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const json = (body: unknown, ok = true) => ({
	ok,
	statusText: ok ? 'OK' : 'Bad',
	json: async () => body
});

const deploy = (enabled: boolean, host_action = 'kluster'): Action => ({
	method: 'kluster.deploy',
	params: { story: 'S-0123' },
	label: 'Deploy S-0123',
	follow: { kind: 'kluster', story: 'S-0123' },
	host_action,
	enabled
});

const q = (id: string) => document.querySelector(`[data-testid="${id}"]`);
const labels = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent);

describe('Actions', () => {
	afterEach(() => {
		run.mockReset();
		api.mockReset();
		document.body.innerHTML = '';
	});

	it('draws nothing for an empty list', () => {
		const c = mount(Actions, { target: document.body, props: { actions: [] } });
		flushSync();
		expect(q('actions')).toBeNull();
		unmount(c);
	});

	it('draws a button for an action whose host action is on, without reading settings', async () => {
		const c = mount(Actions, { target: document.body, props: { actions: [deploy(true)] } });
		await settle();
		expect(labels()).toEqual(['Deploy S-0123']);
		expect(q('action-off')).toBeNull();
		expect(api).not.toHaveBeenCalled();
		unmount(c);
	});

	it("tells onEnded each action's outcome, but not a Turn on's", async () => {
		api.mockResolvedValue(json({ here: true }));
		const tells: OnState[] = [];
		run.mockImplementation((_a: Action, f: OnState) => {
			tells.push(f);
			f({ state: 'running' });
			return () => {};
		});
		const onEnded = vi.fn();
		const c = mount(Actions, {
			target: document.body,
			props: { actions: [deploy(false)], onEnded }
		});
		await settle();
		(q('action-button') as HTMLButtonElement).click();
		flushSync();
		tells[0]({ state: 'passed' });
		flushSync();
		expect(onEnded).not.toHaveBeenCalled();
		expect(labels()).toEqual(['Deploy S-0123']);
		(q('action-button') as HTMLButtonElement).click();
		flushSync();
		tells[1]({ state: 'passed', detail: 'deployed' });
		flushSync();
		expect(onEnded).toHaveBeenCalledTimes(1);
		expect(onEnded.mock.calls[0][0]).toMatchObject({ method: 'kluster.deploy' });
		expect(onEnded.mock.calls[0][1]).toEqual({ state: 'passed', detail: 'deployed' });
		unmount(c);
	});

	it('draws a Turn on in the place of an action whose host action is off while settings is on', async () => {
		api.mockResolvedValue(json({ here: true }));
		let onState: OnState = () => {};
		run.mockImplementation((_a: Action, f: OnState) => {
			onState = f;
			f({ state: 'running' });
			return () => {};
		});
		const c = mount(Actions, { target: document.body, props: { actions: [deploy(false)] } });
		await settle();
		expect(api).toHaveBeenCalledWith('/api/settings');
		expect(q('action-off')?.textContent).toContain('kluster');
		expect(q('action-off')?.textContent).toContain('is off for this');
		expect(labels()).toEqual(['Turn on kluster']);
		expect(q('action-settings-off')).toBeNull();
		(q('action-button') as HTMLButtonElement).click();
		flushSync();
		expect(run.mock.calls[0][0]).toEqual({
			method: 'settings.action',
			params: { action: 'kluster', on: true },
			label: 'Turn on kluster',
			follow: { kind: 'answer' }
		});
		onState({ state: 'passed' });
		flushSync();
		expect(labels()).toEqual(['Deploy S-0123']);
		expect(q('action-off')).toBeNull();
		unmount(c);
	});

	it('says settings is turned on in a shell, with its command and the reason, while it is off', async () => {
		api.mockResolvedValue(json({ here: false }));
		const c = mount(Actions, { target: document.body, props: { actions: [deploy(false)] } });
		await settle();
		expect(labels()).toEqual([]);
		expect(q('action-settings-off')?.querySelector('code')?.textContent).toBe(
			'flai serve enable settings'
		);
		expect(q('action-shell-reason')?.getAttribute('href')).toBe(
			'/docs/docs/operators/index.md#what-you-still-do-in-a-shell'
		);
		unmount(c);
	});

	it('takes a settings read that fails as off', async () => {
		api.mockResolvedValue(json({ error: 'flai is not connected' }, false));
		const c = mount(Actions, { target: document.body, props: { actions: [deploy(false)] } });
		await settle();
		expect(labels()).toEqual([]);
		expect(q('action-settings-off')).not.toBeNull();
		unmount(c);
	});

	it('uses the settings it is given instead of reading them', async () => {
		const c = mount(Actions, {
			target: document.body,
			props: { actions: [deploy(false)], settings: true }
		});
		await settle();
		expect(api).not.toHaveBeenCalled();
		expect(labels()).toEqual(['Turn on kluster']);
		unmount(c);
	});

	it('draws no Turn on for a host action turned on only in a shell', async () => {
		const c = mount(Actions, {
			target: document.body,
			props: { actions: [deploy(false, 'auto-publish')], settings: true }
		});
		await settle();
		expect(labels()).toEqual([]);
		expect(q('action-shell-only')?.textContent).toContain('auto-publish');
		expect(q('action-shell-only')?.textContent).toContain('only in a shell');
		expect(api).not.toHaveBeenCalled();
		unmount(c);
	});

	it('says the connected flai does not offer a method that names no host action', async () => {
		const c = mount(Actions, {
			target: document.body,
			props: {
				actions: [
					{
						method: 'checks.run',
						params: {},
						label: 'Run the checks',
						follow: { kind: 'checks' },
						enabled: false
					}
				]
			}
		});
		await settle();
		expect(labels()).toEqual([]);
		expect(q('action-not-offered')?.textContent).toContain('does not offer');
		expect(q('action-not-offered')?.textContent).toContain('checks.run');
		unmount(c);
	});
});
