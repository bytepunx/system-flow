// S-1038: what needs a newer flai, as one sentence, then Upgrade flai through host.upgrade while
// the host host action is on, followed to its end and a Reload once it passes; while host is off,
// S-1032's gate in its place; whether host is on read of /api/host when the page does not say.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action, RunState } from '$lib/actions';
import type { FlaiNeed } from '$lib/flaineed';

type OnState = (s: RunState) => void;
const run = vi.fn();
vi.mock('$lib/actions', () => ({ run: (...args: unknown[]) => run(...args) }));
const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

import UpgradeNotice from './UpgradeNotice.svelte';

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const json = (body: unknown, ok = true) => ({
	ok,
	statusText: ok ? 'OK' : 'Bad',
	json: async () => body
});

const images: FlaiNeed = { what: 'show the agent images', method: 'agent.images' };

const q = (id: string) => document.querySelector(`[data-testid="${id}"]`);
const labels = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent);

/** Holds run, and gives the onState of the last run started. */
function holdRun() {
	let onState: OnState = () => {};
	run.mockImplementation((_a: Action, f: OnState) => {
		onState = f;
		f({ state: 'running' });
		return () => {};
	});
	return (s: RunState) => {
		onState(s);
		flushSync();
	};
}

describe('UpgradeNotice', () => {
	afterEach(() => {
		run.mockReset();
		api.mockReset();
		document.body.innerHTML = '';
	});

	it('says what this flai cannot do yet, without a release', () => {
		const c = mount(UpgradeNotice, { target: document.body, props: { need: images, host: true } });
		flushSync();
		expect(document.querySelector('[data-upgrade-notice]')).not.toBeNull();
		expect(q('upgrade-need')?.textContent).toBe('This flai cannot show the agent images yet.');
		unmount(c);
	});

	it('names the release that can and the connected flai where they are known', () => {
		const c = mount(UpgradeNotice, {
			target: document.body,
			props: { need: { ...images, release: '1.9.0', flai: '1.8.2' }, host: true }
		});
		flushSync();
		expect(q('upgrade-need')?.textContent).toBe(
			'flai 1.8.2 cannot show the agent images yet; flai 1.9.0 or newer can.'
		);
		unmount(c);
	});

	it('offers Upgrade flai through host.upgrade while host is on, without reading it', async () => {
		const c = mount(UpgradeNotice, { target: document.body, props: { need: images, host: true } });
		await settle();
		expect(labels()).toEqual(['Upgrade flai']);
		expect(api).not.toHaveBeenCalled();
		expect(q('upgrade-reload')).toBeNull();
		unmount(c);
	});

	it('follows the upgrade to its end, then offers a Reload that reloads', async () => {
		const tell = holdRun();
		const onReload = vi.fn();
		const c = mount(UpgradeNotice, {
			target: document.body,
			props: { need: images, host: true, onReload }
		});
		await settle();
		(q('action-button') as HTMLButtonElement).click();
		flushSync();
		expect(run).toHaveBeenCalledTimes(1);
		const action = run.mock.calls[0][0] as Action;
		expect(action.method).toBe('host.upgrade');
		expect(action.follow).toEqual({ kind: 'upgrade' });
		tell({ state: 'running', detail: 'waiting for flai to come back' });
		expect(q('action-running')?.textContent).toContain('waiting for flai to come back');
		expect(q('upgrade-reload')).toBeNull();
		tell({ state: 'passed', detail: 'flai 1.9.0 is running' });
		expect(q('action-passed')?.textContent).toContain('flai 1.9.0 is running');
		(q('upgrade-reload') as HTMLButtonElement).click();
		expect(onReload).toHaveBeenCalledTimes(1);
		unmount(c);
	});

	it('shows a failed upgrade with its reason and no Reload', async () => {
		const tell = holdRun();
		const c = mount(UpgradeNotice, { target: document.body, props: { need: images, host: true } });
		await settle();
		(q('action-button') as HTMLButtonElement).click();
		flushSync();
		tell({ state: 'failed', reason: 'flai did not come back within 90s' });
		expect(q('action-failed')?.textContent).toContain('flai did not come back within 90s');
		expect(q('upgrade-reload')).toBeNull();
		unmount(c);
	});

	it('offers Upgrade flai once its Turn on passes, and Reload once the upgrade passes', async () => {
		const tells: OnState[] = [];
		run.mockImplementation((_a: Action, f: OnState) => {
			tells.push(f);
			f({ state: 'running' });
			return () => {};
		});
		const onReload = vi.fn();
		const c = mount(UpgradeNotice, {
			target: document.body,
			props: { need: images, host: false, settings: true, onReload }
		});
		await settle();
		(q('action-button') as HTMLButtonElement).click();
		flushSync();
		tells[0]({ state: 'passed' });
		flushSync();
		expect(labels()).toEqual(['Upgrade flai']);
		expect(q('upgrade-reload')).toBeNull();
		(q('action-button') as HTMLButtonElement).click();
		flushSync();
		expect((run.mock.calls[1][0] as Action).method).toBe('host.upgrade');
		tells[1]({ state: 'passed', detail: 'flai 1.9.0 is running' });
		flushSync();
		(q('upgrade-reload') as HTMLButtonElement).click();
		expect(onReload).toHaveBeenCalledTimes(1);
		unmount(c);
	});

	it('draws the gate with a Turn on while host is off and settings is on', async () => {
		const c = mount(UpgradeNotice, {
			target: document.body,
			props: { need: images, host: false, settings: true }
		});
		await settle();
		expect(q('action-off')?.textContent).toContain('Upgrade flai needs the');
		expect(q('action-off')?.textContent).toContain('host');
		expect(labels()).toEqual(['Turn on host']);
		expect(api).not.toHaveBeenCalled();
		unmount(c);
	});

	it('draws the gate with the shell line while host and settings are off', async () => {
		const c = mount(UpgradeNotice, {
			target: document.body,
			props: { need: images, host: false, settings: false }
		});
		await settle();
		expect(q('action-off')).not.toBeNull();
		expect(q('action-settings-off')?.textContent).toContain('flai serve enable settings');
		expect(labels()).toEqual([]);
		unmount(c);
	});

	it('reads whether host is on of /api/host when the page does not say', async () => {
		api.mockResolvedValue(json({ running: true, version: '1.8.2', host_enabled: true }));
		const c = mount(UpgradeNotice, { target: document.body, props: { need: images } });
		await settle();
		expect(api).toHaveBeenCalledWith('/api/host');
		expect(labels()).toEqual(['Upgrade flai']);
		unmount(c);
	});

	it('takes host as off when /api/host says so or cannot be read', async () => {
		api.mockImplementation(async (path: string) =>
			path === '/api/host' ? json({ error: 'no host' }, false) : json({ here: true })
		);
		const c = mount(UpgradeNotice, { target: document.body, props: { need: images } });
		await settle();
		expect(q('action-off')).not.toBeNull();
		expect(labels()).toEqual(['Turn on host']);
		unmount(c);
	});
});
