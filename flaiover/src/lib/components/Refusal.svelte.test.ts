// S-1036: a refusal drawn in place of the command a page showed: flai's message without the
// sentence that gives the enable command, then its actions through Actions; for an older flai's
// refusal with only enable, that this flai cannot turn the host action on, and Upgrade flai; for a
// host action turned on only in a shell, that it is, the reason, and Why; else the message alone.
// No case shows a command to type.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action, RunState } from '$lib/actions';
import { refusalOf } from '$lib/refusal';

type OnState = (s: RunState) => void;
const run = vi.fn();
vi.mock('$lib/actions', async (actual) => ({
	...(await actual<typeof import('$lib/actions')>()),
	run: (...args: unknown[]) => run(...args)
}));
const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

import Refusal from './Refusal.svelte';

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};

const q = (id: string) => document.querySelector(`[data-testid="${id}"]`);
const labels = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent);
const shown = () => document.body.textContent ?? '';

/** Each artifact ID drawn as a link within an element, with where it leads (S-1083). */
const idLinks = (within: ParentNode | null) =>
	[...within!.querySelectorAll('[data-testid="id-link"]')].map((a) => [
		a.textContent,
		a.getAttribute('href')
	]);

/** flai's refusal of the kluster host action, off for the project (hostapi notEnabled). */
const off = {
	error:
		'the host action "kluster" is not enabled for this project. On the host, in the project, run: flai serve enable kluster',
	action: 'kluster',
	enable: 'flai serve enable kluster'
};
/** The Turn on flai serves with it, under the settings host action, on as enabled says. */
const turnOn = (enabled: boolean): Action => ({
	method: 'settings.action',
	params: { action: 'kluster', on: true },
	label: 'Turn on kluster',
	follow: { kind: 'answer' },
	host_action: 'settings',
	enabled
});

describe('Refusal', () => {
	afterEach(() => {
		run.mockReset();
		api.mockReset();
		document.body.innerHTML = '';
	});

	it('draws the message without the command, and a Turn on while settings is on', async () => {
		const c = mount(Refusal, {
			target: document.body,
			props: { refusal: refusalOf({ ...off, actions: [turnOn(true)] }) }
		});
		await settle();
		expect(q('refusal')?.getAttribute('role')).toBe('alert');
		expect(q('refusal-message')?.textContent).toBe(
			'the host action "kluster" is not enabled for this project.'
		);
		expect(labels()).toEqual(['Turn on kluster']);
		expect(q('refusal-upgrade')).toBeNull();
		expect(api).not.toHaveBeenCalled();
		expect(shown()).not.toContain('flai serve enable');
		unmount(c);
	});

	it('tells onEnded the outcome of an action it draws', async () => {
		run.mockImplementation((_a: Action, f: OnState) => {
			f({ state: 'passed', detail: 'turned on' });
			return () => {};
		});
		const onEnded = vi.fn();
		const accept: Action = {
			method: 'item.accept',
			params: { id: 'S-0123' },
			label: 'Accept again',
			follow: { kind: 'answer' }
		};
		const c = mount(Refusal, {
			target: document.body,
			props: { refusal: refusalOf({ error: 'The board moved.', actions: [accept] }), onEnded }
		});
		await settle();
		(q('action-button') as HTMLButtonElement).click();
		flushSync();
		expect(onEnded).toHaveBeenCalledWith(accept, { state: 'passed', detail: 'turned on' });
		expect(shown()).not.toContain('flai serve enable');
		unmount(c);
	});

	it('draws no Turn on while settings is off, but that settings is turned on only in a shell', async () => {
		const c = mount(Refusal, {
			target: document.body,
			props: { refusal: refusalOf({ ...off, actions: [turnOn(false)] }) }
		});
		await settle();
		expect(labels()).toEqual([]);
		expect(q('action-off')?.textContent).toContain('Turn on kluster needs the');
		expect(q('action-shell-only')?.textContent).toContain('is turned on only in a shell');
		expect(api).not.toHaveBeenCalled();
		expect(shown()).not.toContain('flai serve enable');
		unmount(c);
	});

	it("says an older flai's host action is off with no command, and offers Upgrade flai", async () => {
		const c = mount(Refusal, {
			target: document.body,
			props: { refusal: refusalOf(off), host: true }
		});
		await settle();
		expect(q('refusal-message')?.textContent).toBe(
			'the host action "kluster" is not enabled for this project.'
		);
		expect(q('upgrade-need')?.textContent).toBe(
			'This flai cannot turn the kluster host action on from the dashboard yet.'
		);
		expect(q('refusal-upgrade')).not.toBeNull();
		expect(labels()).toEqual(['Upgrade flai']);
		expect(q('refusal-shell-only')).toBeNull();
		expect(shown()).not.toContain('flai serve enable');
		unmount(c);
	});

	it("says an older flai's host action kept for every project is off for every project", async () => {
		const c = mount(Refusal, {
			target: document.body,
			props: {
				refusal: refusalOf({
					error:
						'this setting is kept for every project on the host, so the host action "assistant" must be enabled for every project. On the host run: flai serve enable assistant --all-projects',
					action: 'assistant',
					enable: 'flai serve enable assistant --all-projects',
					hostwide: true
				}),
				host: true
			}
		});
		await settle();
		expect(q('upgrade-need')?.textContent).toBe(
			'This flai cannot turn the assistant host action on for every project from the dashboard yet.'
		);
		expect(labels()).toEqual(['Upgrade flai']);
		expect(shown()).not.toContain('flai serve enable');
		unmount(c);
	});

	it('says a host action is turned on only in a shell, with the reason and Why, and no command', async () => {
		const c = mount(Refusal, {
			target: document.body,
			props: {
				refusal: refusalOf({
					error:
						'the host action "settings" is not enabled for this project. On the host, in the project, run: flai serve enable settings',
					action: 'settings',
					enable: 'flai serve enable settings',
					reason: 'It is your consent, given on the host',
					guide: 'docs/operators/index.md#what-you-still-do-in-a-shell'
				})
			}
		});
		await settle();
		expect(q('refusal-shell-only')?.textContent).toContain(
			'host action is turned on only in a shell on the host.'
		);
		expect(q('refusal-shell-only')?.textContent).toContain('settings');
		expect(q('refusal-reason')?.textContent).toBe('It is your consent, given on the host.');
		expect(q('refusal-why')?.getAttribute('href')).toBe(
			'/docs/docs/operators/index.md#what-you-still-do-in-a-shell'
		);
		expect(labels()).toEqual([]);
		expect(q('refusal-upgrade')).toBeNull();
		expect(api).not.toHaveBeenCalled();
		expect(shown()).not.toContain('flai serve enable');
		unmount(c);
	});

	const guide = 'docs/operators/index.md#what-you-still-do-in-a-shell';
	const guideLink = '/docs/docs/operators/index.md#what-you-still-do-in-a-shell';

	it('draws a step kept to a shell under the buttons, with its reason and Why', async () => {
		const c = mount(Refusal, {
			target: document.body,
			props: {
				refusal: refusalOf({
					error: 'harness opencode cannot ask before a protected write.',
					actions: [turnOn(true)],
					reason: 'With it on, an agent can change its own settings and hooks unattended',
					guide
				})
			}
		});
		await settle();
		expect(labels()).toEqual(['Turn on kluster']);
		expect(q('refusal-shell-only')?.textContent).toContain(
			'Another way stays in a shell on the host.'
		);
		expect(q('refusal-reason')?.textContent).toBe(
			'With it on, an agent can change its own settings and hooks unattended.'
		);
		expect(q('refusal-why')?.getAttribute('href')).toBe(guideLink);
		unmount(c);
	});

	it('draws a step kept to a shell that is no host action, with no words about one', async () => {
		const c = mount(Refusal, {
			target: document.body,
			props: {
				refusal: refusalOf({
					error: 'ROUTER_KEY is unset.',
					reason: 'flai keeps the name of the variable and never the key',
					guide
				})
			}
		});
		await settle();
		expect(q('refusal-shell-only')?.textContent).toContain(
			'This step stays in a shell on the host.'
		);
		expect(q('refusal-reason')?.textContent).toBe(
			'flai keeps the name of the variable and never the key.'
		);
		expect(q('refusal-why')?.getAttribute('href')).toBe(guideLink);
		expect(labels()).toEqual([]);
		expect(shown()).not.toContain('turned on');
		expect(shown()).not.toContain('host action');
		unmount(c);
	});

	it("links Why to the guide's section when an older flai gave no guide", async () => {
		const c = mount(Refusal, {
			target: document.body,
			props: {
				refusal: refusalOf({
					error: 'Not saved. Run flai serve enable settings on the host, in the project.',
					enable: 'flai serve enable settings'
				})
			}
		});
		await settle();
		expect(q('refusal-message')?.textContent).toBe('Not saved.');
		expect(q('refusal-reason')).toBeNull();
		expect(q('refusal-why')?.getAttribute('href')).toBe(
			'/docs/docs/operators/index.md#what-you-still-do-in-a-shell'
		);
		expect(shown()).not.toContain('flai serve enable');
		unmount(c);
	});

	it('draws a refusal with neither actions nor a host action as its message alone', async () => {
		const c = mount(Refusal, {
			target: document.body,
			props: { refusal: refusalOf({ error: 'Merge refused: the story is not in review.' }) }
		});
		await settle();
		expect(q('refusal-message')?.textContent).toBe('Merge refused: the story is not in review.');
		expect(q('actions')).toBeNull();
		expect(q('refusal-upgrade')).toBeNull();
		expect(q('refusal-shell-only')).toBeNull();
		expect(api).not.toHaveBeenCalled();
		expect(shown()).not.toContain('flai serve enable');
		unmount(c);
	});

	it('links each artifact ID the message names, with and without buttons (S-1083)', async () => {
		const error = 'S-0123 waits for the answer on TH-0009, as ADR-0402 says.';
		for (const actions of [[], [turnOn(true)]]) {
			const c = mount(Refusal, {
				target: document.body,
				props: { refusal: refusalOf({ error, actions }) }
			});
			await settle();
			expect(q('refusal-message')?.textContent).toBe(error);
			expect(idLinks(q('refusal-message'))).toEqual([
				['S-0123', '/items/S-0123'],
				['TH-0009', '/threads?thread=TH-0009'],
				['ADR-0402', '/go/ADR-0402']
			]);
			expect(labels()).toEqual(actions.map((a) => a.label));
			expect(document.querySelector('button a, a a, label a, summary a')).toBeNull();
			unmount(c);
		}
	});

	it('keeps a log path the message names one log link, whatever ID it holds (S-1083)', async () => {
		const log = '~/.flai/serve/agents/planner-S-0123.log';
		const error = `the planner failed: read ${log} on the host.`;
		const c = mount(Refusal, {
			target: document.body,
			props: { refusal: refusalOf({ error }) }
		});
		await settle();
		expect(q('refusal-message')?.textContent).toBe(error);
		expect(q('log-link')?.textContent).toBe(log);
		expect(idLinks(q('refusal-message'))).toEqual([]);
		unmount(c);
	});
});
