// S-0942: an open tab reloads itself from a new build of the dashboard, and loses nothing by it.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync } from 'svelte';

// SvelteKit's word on the build deployed: `deployed` is what its check finds, and `current` turns
// true, and stays so, once a check has found it.
let deployed = false;
let current = $state(false);
const check = vi.fn(async () => {
	if (deployed) current = true;
	return deployed;
});
const updated = {
	get current() {
		return current;
	},
	check
};
vi.mock('$app/state', () => ({
	get updated() {
		return updated;
	}
}));
vi.mock('$app/environment', async (real) => ({ ...(await real<object>()), version: 'build-1' }));
const socket = vi.hoisted(() => ({ reconnect: [] as (() => void)[] }));
vi.mock('$lib/events', () => ({
	onReconnect: (f: () => void) => {
		socket.reconnect.push(f);
		return () => void (socket.reconnect = socket.reconnect.filter((x) => x !== f));
	}
}));

import { Deployment, NOTICE_MS } from './reload.svelte';
import { holdReload } from './reloadhold';

let hidden = false;
const KEY = 'flaiover-reloaded-from';

describe('a new build deployed under an open tab (S-0942)', () => {
	const reload = vi.fn();
	let tab: Deployment;
	let stop = () => {};
	/** Lets what a check answered be acted on. */
	const settle = async () => {
		await vi.advanceTimersByTimeAsync(0);
		flushSync();
		await vi.advanceTimersByTimeAsync(0);
	};
	const visibility = (h: boolean) => {
		hidden = h;
		document.dispatchEvent(new Event('visibilitychange'));
	};
	const begin = () => {
		tab = new Deployment(reload);
		stop = tab.start();
		flushSync();
	};
	/** The container is replaced by another build, and the tab finds out. */
	const find = async () => {
		deployed = true;
		await check();
		await settle();
	};
	const preloadError = async () => {
		window.dispatchEvent(new Event('vite:preloadError', { cancelable: true }));
		await settle();
	};

	beforeEach(() => {
		vi.useFakeTimers();
		vi.spyOn(document, 'hidden', 'get').mockImplementation(() => hidden);
		deployed = current = hidden = false;
		sessionStorage.clear();
		check.mockClear();
		reload.mockClear();
		begin();
	});
	afterEach(() => {
		stop();
		vi.useRealTimers();
		vi.restoreAllMocks();
		document.body.innerHTML = '';
	});

	it('reloads nothing while the build deployed is the one it runs', async () => {
		socket.reconnect.forEach((f) => f());
		visibility(true);
		visibility(false);
		window.dispatchEvent(new Event('focus'));
		await preloadError();
		await tab.attempt();
		await vi.advanceTimersByTimeAsync(NOTICE_MS * 3);
		expect(tab.found).toBe(false);
		expect(reload).not.toHaveBeenCalled();
	});

	it('asks when the live events reconnect, the tab is shown, and the window is focused', async () => {
		const asks = [
			() => socket.reconnect.forEach((f) => f()),
			() => visibility(false),
			() => window.dispatchEvent(new Event('focus'))
		];
		for (const [i, ask] of asks.entries()) {
			ask();
			expect(check).toHaveBeenCalledTimes(i + 1);
		}
		visibility(true);
		expect(check).toHaveBeenCalledTimes(asks.length);
		await settle();
	});

	it('gives a tab being looked at notice, then reloads', async () => {
		deployed = true;
		socket.reconnect.forEach((f) => f());
		await settle();
		expect(tab.found).toBe(true);
		await vi.advanceTimersByTimeAsync(NOTICE_MS - 1);
		expect(reload).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(1);
		expect(reload).toHaveBeenCalledOnce();
	});

	it('reloads a hidden tab at once', async () => {
		hidden = true;
		await find();
		expect(reload).toHaveBeenCalledOnce();
	});

	it('reloads a tab hidden during the notice', async () => {
		await find();
		expect(reload).not.toHaveBeenCalled();
		visibility(true);
		await settle();
		expect(reload).toHaveBeenCalledOnce();
	});

	it('reloads at the end of a navigation during the notice', async () => {
		await find();
		await tab.attempt();
		expect(reload).toHaveBeenCalledOnce();
	});

	it('reloads when a file of the old build is gone, and not when the server is', async () => {
		await preloadError();
		expect(reload).not.toHaveBeenCalled();
		deployed = true;
		await preloadError();
		expect(reload).toHaveBeenCalledOnce();
		await preloadError();
		await preloadError();
		expect(reload).toHaveBeenCalledOnce();
	});

	it('does not reload again a page that got the old build once more', async () => {
		await find();
		await tab.attempt();
		expect(reload).toHaveBeenCalledOnce();
		// the page it loaded is build-1 still
		stop();
		current = false;
		begin();
		hidden = true;
		await find();
		await preloadError();
		await tab.attempt();
		await vi.advanceTimersByTimeAsync(NOTICE_MS * 3);
		expect(tab.found && tab.stuck).toBe(true);
		expect(reload).toHaveBeenCalledOnce();
		// the user still can
		tab.now();
		expect(reload).toHaveBeenCalledTimes(2);
	});

	it('forgets the build it reloaded from once it runs another', () => {
		sessionStorage.setItem(KEY, 'build-0');
		stop();
		begin();
		expect(sessionStorage.getItem(KEY)).toBeNull();
	});

	it('does not reload by itself where it could not tell that it had', async () => {
		vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
			throw new Error('blocked');
		});
		hidden = true;
		await find();
		await vi.advanceTimersByTimeAsync(NOTICE_MS * 3);
		expect(tab.found).toBe(true);
		expect(reload).not.toHaveBeenCalled();
	});

	it('waits for a server that does not answer', async () => {
		await find();
		deployed = false;
		await vi.advanceTimersByTimeAsync(NOTICE_MS);
		expect(reload).not.toHaveBeenCalled();
		deployed = true;
		await vi.advanceTimersByTimeAsync(NOTICE_MS);
		expect(reload).toHaveBeenCalledOnce();
	});

	it('does nothing once it stops', async () => {
		await find();
		stop();
		expect(tab.found).toBe(false);
		await vi.advanceTimersByTimeAsync(NOTICE_MS);
		visibility(true);
		await preloadError();
		expect(reload).not.toHaveBeenCalled();
	});

	// TH-1456: what the page alone holds is not lost to a reload the user did not ask for.
	describe.each([
		[
			'unsaved input',
			() => {
				document.body.innerHTML = '<textarea></textarea>';
				const el = document.querySelector('textarea')!;
				el.focus();
				el.value = 'half a reply';
				el.dispatchEvent(new Event('input', { bubbles: true }));
				return () => void (el.value = '');
			}
		],
		['a stream it is reading', () => holdReload(() => true)]
	])('while the page holds %s', (_, hold) => {
		it.each([
			['while hidden', () => visibility(true)],
			['after the notice', () => vi.advanceTimersByTimeAsync(NOTICE_MS)],
			['when a file is gone', preloadError],
			['at the end of a navigation', () => tab.attempt()]
		])('does not reload %s, until it no longer does', async (_when, trigger) => {
			const release = hold();
			await find();
			await trigger();
			await settle();
			expect(reload).not.toHaveBeenCalled();
			expect(tab.found && tab.held).toBe(true);
			release();
			await vi.advanceTimersByTimeAsync(NOTICE_MS);
			expect(reload).toHaveBeenCalledOnce();
		});
	});
});
