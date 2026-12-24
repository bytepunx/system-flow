// ADR-0402 § 4: a page's notice that a host action is off names it, says what it would let the
// page do when given, and draws Actions' gate: a Turn on while settings is on, which says the host
// action is now on and tells the page once it passes; the shell command that turns settings on and
// the reason while it is off; and no Turn on for a host action turned on only in a shell.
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

import HostActionNotice from './HostActionNotice.svelte';

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const json = (body: unknown, ok = true) => ({
	ok,
	statusText: ok ? 'OK' : 'Bad',
	json: async () => body
});

const q = (id: string) => document.querySelector(`[data-testid="${id}"]`);
const labels = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent);

describe('HostActionNotice', () => {
	afterEach(() => {
		run.mockReset();
		api.mockReset();
		document.body.innerHTML = '';
	});

	it('names the host action that is off and what it would let the page do', async () => {
		const c = mount(HostActionNotice, {
			target: document.body,
			props: { action: 'kluster', what: 'Turning it on lets this page deploy.', settings: true }
		});
		await settle();
		expect(q('host-action-notice')?.querySelector('code')?.textContent).toBe('kluster');
		expect(q('host-action-notice')?.textContent).toContain('is off for this');
		expect(q('host-action-notice-what')?.textContent).toBe('Turning it on lets this page deploy.');
		unmount(c);
	});

	it('draws a Turn on while settings is on, and says the host action is on once it passes', async () => {
		api.mockResolvedValue(json({ here: true }));
		let onState: OnState = () => {};
		run.mockImplementation((_a: Action, f: OnState) => {
			onState = f;
			f({ state: 'running' });
			return () => {};
		});
		const turnedOn = vi.fn();
		const c = mount(HostActionNotice, {
			target: document.body,
			props: { action: 'kluster', onturnedon: turnedOn }
		});
		await settle();
		expect(api).toHaveBeenCalledWith('/api/settings');
		expect(q('host-action-notice-what')).toBeNull();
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
		expect(turnedOn).not.toHaveBeenCalled();
		onState({ state: 'passed' });
		flushSync();
		expect(q('host-action-notice-on')?.textContent).toContain('kluster');
		expect(q('host-action-notice-on')?.textContent).toContain('is now on');
		expect(labels()).toEqual([]);
		expect(turnedOn).toHaveBeenCalledOnce();
		unmount(c);
	});

	it('stays off when the Turn on fails', async () => {
		let onState: OnState = () => {};
		run.mockImplementation((_a: Action, f: OnState) => {
			onState = f;
			return () => {};
		});
		const turnedOn = vi.fn();
		const c = mount(HostActionNotice, {
			target: document.body,
			props: { action: 'kluster', settings: true, onturnedon: turnedOn }
		});
		await settle();
		(q('action-button') as HTMLButtonElement).click();
		onState({ state: 'failed', reason: 'refused' });
		flushSync();
		expect(q('host-action-notice-on')).toBeNull();
		expect(turnedOn).not.toHaveBeenCalled();
		unmount(c);
	});

	it('says settings is turned on in a shell, with its command and the reason, while it is off', async () => {
		api.mockResolvedValue(json({ here: false }));
		const c = mount(HostActionNotice, { target: document.body, props: { action: 'kluster' } });
		await settle();
		expect(labels()).toEqual([]);
		expect(q('action-settings-off')?.querySelector('code')?.textContent).toBe(
			'flai serve enable settings'
		);
		expect(q('action-shell-reason')?.getAttribute('href')).toBe(
			'/docs/docs/operators/index.md#what-you-still-do-in-a-shell'
		);
		expect(document.body.textContent).not.toContain('flai serve enable kluster');
		unmount(c);
	});

	it('takes a settings read that fails as off', async () => {
		api.mockRejectedValue(new Error('offline'));
		const c = mount(HostActionNotice, { target: document.body, props: { action: 'checks' } });
		await settle();
		expect(labels()).toEqual([]);
		expect(q('action-settings-off')).not.toBeNull();
		expect(document.body.textContent).not.toContain('flai serve enable checks');
		unmount(c);
	});

	it('draws no Turn on for a host action turned on only in a shell, without reading settings', async () => {
		const c = mount(HostActionNotice, {
			target: document.body,
			props: { action: 'auto-approve' }
		});
		await settle();
		expect(labels()).toEqual([]);
		expect(q('action-shell-only')?.textContent).toContain('auto-approve');
		expect(q('action-shell-only')?.textContent).toContain('only in a shell');
		expect(q('action-settings-off')).toBeNull();
		expect(api).not.toHaveBeenCalled();
		expect(document.body.textContent).not.toContain('flai serve enable auto-approve');
		unmount(c);
	});
});
