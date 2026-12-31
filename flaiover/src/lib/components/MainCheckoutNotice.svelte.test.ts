// S-1096: the board's notice names the branch the main checkout is on and main while they differ, and
// a rebase or a merge that waits there, with a link to Ops › Main checkout and no command; it shows
// nothing on main, with main unknown, or with the state unreadable.
import { afterEach, describe, expect, it } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { MainStatus } from '$lib/checkout';
import examples from '../../../../design/components/flaiover/src/lib/components/MainCheckoutNotice.examples.json';
import MainCheckoutNotice from './MainCheckoutNotice.svelte';

const [OFF, MERGE] = examples.examples.map((e) => e.props.status as unknown as MainStatus);

let c: ReturnType<typeof mount> | undefined;
/** The notice's words for a state, or null when it shows nothing. */
function notice(status: MainStatus | null): string | null {
	if (c) unmount(c);
	c = mount(MainCheckoutNotice, { target: document.body, props: { status } });
	flushSync();
	const el = document.querySelector('[data-testid="main-checkout-notice"]');
	return el && el.textContent!.replace(/\s+/g, ' ').trim();
}
afterEach(() => {
	if (c) unmount(c);
	c = undefined;
	document.body.innerHTML = '';
});

describe('MainCheckoutNotice', () => {
	it('names the branch, main, and where accepted work lands, and links the page', () => {
		const text = notice(OFF);
		expect(text).toContain('The main checkout is on template-upgrade, not on main.');
		expect(text).toContain('Accepted work lands where it is until it is put back.');
		expect(text).not.toContain('git ');
		expect(document.querySelector('[data-testid="main-checkout-link"]')!.getAttribute('href')).toBe(
			'/ops/checkout'
		);
		expect(notice({ ...OFF, checked: '' })).toContain('on no branch, not on main');
	});

	it('says that a rebase or a merge waits, on main or off it', () => {
		expect(notice(MERGE)).toContain('A merge waits in the main checkout');
		expect(notice(MERGE)).not.toContain('not on main');
		expect(notice({ ...OFF, rebase: true })).toMatch(/not on main.*A rebase waits/);
	});

	it('shows nothing on main, with main unknown, or with the state unreadable', () => {
		expect(notice({ ...MERGE, merge: false })).toBeNull();
		expect(notice({ ...OFF, main: '' })).toBeNull();
		expect(notice(null)).toBeNull();
	});
});
