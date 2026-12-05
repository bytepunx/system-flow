import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import TouchesInput from './TouchesInput.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

type Entry = { path: string; dir: boolean };
// What GET /api/paths answers for each prefix, as flai's paths.complete would (S-0872).
const PATHS: Record<string, Entry[]> = {
	'flai/c': [
		{ path: 'flai/cmd/', dir: true },
		{ path: 'flai/core.go', dir: false }
	],
	'flai/cmd/': [
		{ path: 'flai/cmd/hostapi.go', dir: false },
		{ path: 'flai/cmd/root.go', dir: false }
	],
	'docs/u': [{ path: 'docs/users/', dir: true }]
};
const ok = (body: unknown) => ({ ok: true, status: 200, json: async () => body });
const prefixOf = (url: string) => new URL(url, 'http://x').searchParams.get('prefix')!;
const answering = () =>
	api.mockImplementation(async (url: string) => {
		const prefix = prefixOf(url);
		return ok({ prefix, entries: PATHS[prefix] ?? [], truncated: false });
	});
const asked = () => api.mock.calls.map((c) => prefixOf(c[0] as string));

const box = () => document.querySelector<HTMLInputElement>('[data-testid="touches"]')!;
const list = () => document.querySelector('[role="listbox"]');
const options = () => [...document.querySelectorAll<HTMLElement>('[role="option"]')];
/** Type text into the box with the caret at caret, the end by default. */
const type = (text: string, caret = text.length) => {
	const el = box();
	el.focus();
	el.value = text;
	el.setSelectionRange(caret, caret);
	el.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
};
/** Press a key in the box; whether its default went ahead. */
const press = (key: string) => {
	const went = box().dispatchEvent(
		new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true })
	);
	flushSync();
	return went;
};
/** Let the debounce pass and the answer arrive. */
const answered = async () => {
	await vi.advanceTimersByTimeAsync(150);
	for (let i = 0; i < 6; i++) await Promise.resolve();
	flushSync();
};

describe('TouchesInput (S-0872)', () => {
	let c: ReturnType<typeof mount> | undefined;
	beforeEach(() => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
		c = mount(TouchesInput, {
			target: document.body,
			props: { testid: 'touches', placeholder: 'flaiover/src flai/cmd' }
		});
		flushSync();
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.useRealTimers();
		document.body.innerHTML = '';
	});

	it('lists below the box the paths that complete the word typed, once typing pauses', async () => {
		answering();
		type('flai/c');
		await vi.advanceTimersByTimeAsync(100);
		expect(api).not.toHaveBeenCalled();
		await answered();
		expect(api).toHaveBeenCalledWith('/api/paths?prefix=flai%2Fc');
		expect(list()).not.toBeNull();
		expect(box().parentElement!.contains(list())).toBe(true);
		expect(options().map((o) => o.textContent!.trim())).toEqual(['flai/cmd/', 'flai/core.go']);
		expect(box().getAttribute('role')).toBe('combobox');
		expect(box().getAttribute('aria-expanded')).toBe('true');
		expect(box().getAttribute('aria-autocomplete')).toBe('list');
		expect(box().getAttribute('aria-controls')).toBe(list()!.id);
		expect(box().placeholder).toBe('flaiover/src flai/cmd');
	});

	it('takes the highlighted folder with ArrowDown and Enter, and lists its contents next', async () => {
		answering();
		type('flai/c');
		await answered();
		expect(press('ArrowDown')).toBe(false);
		expect(options()[0].getAttribute('aria-selected')).toBe('true');
		expect(box().getAttribute('aria-activedescendant')).toBe(options()[0].id);
		expect(press('Enter')).toBe(false);
		expect(box().value).toBe('flai/cmd/');
		expect(box().selectionStart).toBe('flai/cmd/'.length);
		await answered();
		expect(asked()).toEqual(['flai/c', 'flai/cmd/']);
		expect(options().map((o) => o.textContent!.trim())).toEqual([
			'flai/cmd/hostapi.go',
			'flai/cmd/root.go'
		]);
	});

	it('takes an entry clicked, and closes the list once a file is taken', async () => {
		answering();
		type('flai/c');
		await answered();
		options()[0].dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }));
		flushSync();
		expect(box().value).toBe('flai/cmd/');
		await answered();
		press('ArrowUp');
		expect(options()[1].getAttribute('aria-selected')).toBe('true');
		expect(press('Tab')).toBe(false);
		expect(box().value).toBe('flai/cmd/root.go');
		expect(list()).toBeNull();
		expect(box().getAttribute('aria-expanded')).toBe('false');
	});

	it('completes only the word under the caret, after a comma or in the middle', async () => {
		answering();
		type('flai/cmd, docs/u');
		await answered();
		expect(asked()).toEqual(['docs/u']);
		press('ArrowDown');
		press('Enter');
		expect(box().value).toBe('flai/cmd, docs/users/');

		type('flai/c, docs', 'flai/c'.length);
		await answered();
		expect(asked().at(-1)).toBe('flai/c');
		press('ArrowDown');
		press('ArrowDown');
		press('Enter');
		expect(box().value).toBe('flai/core.go, docs');
		expect(box().selectionStart).toBe('flai/core.go'.length);
	});

	it('closes on Escape and on leaving the box, and lets Enter through with nothing highlighted', async () => {
		answering();
		type('flai/c');
		await answered();
		expect(press('Enter')).toBe(true);
		expect(press('Escape')).toBe(false);
		expect(list()).toBeNull();
		expect(press('Escape')).toBe(true);
		type('flai/c');
		await answered();
		box().dispatchEvent(new FocusEvent('blur'));
		flushSync();
		expect(list()).toBeNull();
	});

	it('shows nothing for an empty answer or a failure, and drops an answer a newer ask superseded', async () => {
		answering();
		type('nothing/here');
		await answered();
		expect(list()).toBeNull();
		api.mockRejectedValueOnce(new Error('offline'));
		type('flai/c');
		await answered();
		expect(list()).toBeNull();

		let late: (r: unknown) => void = () => {};
		api.mockReset();
		api.mockImplementationOnce(() => new Promise((r) => (late = r)));
		answering();
		type('flai/c');
		await answered();
		type('flai/cmd/');
		await answered();
		late(ok({ prefix: 'flai/c', entries: PATHS['flai/c'], truncated: false }));
		for (let i = 0; i < 6; i++) await Promise.resolve();
		flushSync();
		expect(options().map((o) => o.textContent!.trim())).toEqual([
			'flai/cmd/hostapi.go',
			'flai/cmd/root.go'
		]);
	});
});
