import { describe, expect, it } from 'vitest';
import { HOST_ACTION, NEEDS_FLAI, needOf, needWords, upgradeAction } from './flaineed';

describe('needOf', () => {
	it('reads the need a body carries under needs_flai', () => {
		const need = { what: 'show the agent images', method: 'images.get', release: '1.2.0' };
		expect(needOf({ error: 'words', [NEEDS_FLAI]: need })).toEqual(need);
		const known = { ...need, flai: '1.1.0' };
		expect(needOf({ [NEEDS_FLAI]: known })).toEqual(known);
		expect(needOf({ [NEEDS_FLAI]: { what: 'read a log' } })).toEqual({ what: 'read a log' });
	});
	it('reads none from a body without one, or one without what', () => {
		expect(needOf({ error: 'words' })).toBeUndefined();
		expect(needOf({ [NEEDS_FLAI]: null })).toBeUndefined();
		expect(needOf({ [NEEDS_FLAI]: { method: 'images.get' } })).toBeUndefined();
		expect(needOf({ [NEEDS_FLAI]: { what: '' } })).toBeUndefined();
		expect(needOf({ [NEEDS_FLAI]: 'show the agent images' })).toBeUndefined();
	});
	it('reads none from what is not an object', () => {
		for (const body of [null, undefined, 'needs_flai', 501, true])
			expect(needOf(body), String(body)).toBeUndefined();
	});
	it('leaves out the fields that are not words', () => {
		expect(needOf({ [NEEDS_FLAI]: { what: 3, method: 'images.get' } })).toBeUndefined();
		const odd = { what: 'read a log', method: 7, release: '', flai: ['1.0.0'] };
		expect(needOf({ [NEEDS_FLAI]: odd })).toEqual({ what: 'read a log' });
	});
});

describe('needWords', () => {
	it('says this flai cannot do it yet, without a release or a version', () => {
		expect(needWords({ what: 'read a log' })).toBe('This flai cannot read a log yet.');
	});
	it('names the release that can, and the connected flai, where known', () => {
		expect(needWords({ what: 'list the manual tiers', release: '1.127.11' })).toBe(
			'This flai cannot list the manual tiers yet; flai 1.127.11 or newer can.'
		);
		expect(needWords({ what: 'list the manual tiers', release: '1.127.11', flai: '1.127.0' })).toBe(
			'flai 1.127.0 cannot list the manual tiers yet; flai 1.127.11 or newer can.'
		);
		expect(needWords({ what: 'read a log', flai: '1.0.0' })).toBe(
			'flai 1.0.0 cannot read a log yet.'
		);
	});
	it("puts flai's cause in parentheses where one is given", () => {
		expect(needWords({ what: 'read a log' }, 'method not found')).toBe(
			'This flai cannot read a log yet (method not found).'
		);
		const need = { what: 'show the template upgrade', release: '1.134.0' };
		expect(needWords(need, 'no such method')).toBe(
			'This flai cannot show the template upgrade yet (no such method); flai 1.134.0 or newer can.'
		);
	});
	it('names no shell command', () => {
		const words = needWords({ what: 'read a log', release: '1.2.0', flai: '1.0.0' }, 'nope');
		expect(words).not.toContain('self-upgrade');
		expect(words).not.toContain('upgrade flai on the host');
	});
});

describe('upgradeAction', () => {
	it('is host.upgrade, followed as an upgrade, under the host host action', () => {
		expect(upgradeAction(true)).toEqual({
			method: 'host.upgrade',
			params: {},
			label: 'Upgrade flai',
			follow: { kind: 'upgrade' },
			host_action: HOST_ACTION,
			enabled: true
		});
		expect(HOST_ACTION).toBe('host');
	});
	it('is on as enabled says', () => {
		expect(upgradeAction(false).enabled).toBe(false);
	});
});
