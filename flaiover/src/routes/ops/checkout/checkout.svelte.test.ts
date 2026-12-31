// S-1096: the Main checkout page reads /api/checkout on load and again once a run ends, says why a
// read failed keeping what was shown, and draws UpgradeNotice for a flai too old for main.status.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action, RunState } from '$lib/actions';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$lib/actions', async (actual) => ({
	...(await actual<typeof import('$lib/actions')>()),
	run: (_: Action, on: (s: RunState) => void) => {
		on({ state: 'passed' });
		return () => {};
	}
}));

import examples from '../../../../../design/components/flaiover/src/lib/components/MainCheckout.examples.json';
import CheckoutPage from './+page.svelte';

const [ON, OFF] = examples.examples.map((e) => e.props.status);
const answer = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});
const settle = async () => {
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const q = (id: string) => document.querySelector(`[data-testid="${id}"]`);
const reads = () => api.mock.calls.filter(([path]) => path === '/api/checkout').length;

let page: ReturnType<typeof mount>;
async function open(...answers: ReturnType<typeof answer>[]) {
	for (const a of answers) api.mockResolvedValueOnce(a);
	api.mockResolvedValue(answer({}, 404));
	page = mount(CheckoutPage, { target: document.body });
	await settle();
}
afterEach(() => {
	unmount(page);
	document.body.innerHTML = '';
	api.mockReset();
});

describe('/ops/checkout', () => {
	it('shows the state, and reads it again once a run ends', async () => {
		await open(answer(OFF), answer(ON));
		expect(q('checkout-off-main')).not.toBeNull();
		for (let i = 0; i < 2; i++) {
			const b = [...document.querySelectorAll<HTMLButtonElement>('button')];
			b.find((x) => x.textContent!.trim() === 'Take them to main')!.click();
			flushSync();
		}
		await settle();
		expect(reads()).toBe(2);
		expect(q('checkout-off-main')).toBeNull();
		expect(q('checkout-said')).not.toBeNull();
	});

	it('says why it could not read the state', async () => {
		await open(answer({ error: 'flai serve on the host is not connected' }, 503));
		expect(document.querySelector('[role="alert"]')?.textContent).toContain('not connected');
		expect(q('main-checkout')).toBeNull();
	});

	it('asks for a newer flai when this one has no main.status', async () => {
		await open(answer({ error: 'too old' }, 501));
		expect(q('checkout-too-old')?.textContent).toContain(
			'show how git stands in the main checkout'
		);
		expect(document.querySelector('[role="alert"]')).toBeNull();
	});
});
