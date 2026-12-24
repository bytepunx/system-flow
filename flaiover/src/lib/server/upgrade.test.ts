import { describe, expect, it } from 'vitest';
import { NEEDS_FLAI, needOf } from '$lib/flaineed';
import { RepoError } from './repo';
import { needsNewerFlai, newerFlai } from './upgrade';

const missing = (method: string) => () =>
	Promise.reject(new RepoError(501, `method not found: ${method}`));

/** What newerFlai(what, method, fn) rejects with. */
async function refusal(what: string, method: string | undefined, fn: () => Promise<unknown>) {
	try {
		await newerFlai(what, method, fn);
	} catch (e) {
		return e as RepoError;
	}
	throw new Error('newerFlai did not reject');
}

describe('newerFlai', () => {
	it('answers a 501 with what was asked, the method, and the release that brings it', async () => {
		const e = await refusal('list the manual tiers', 'tests.manual', missing('tests.manual'));
		expect(e).toBeInstanceOf(RepoError);
		expect(e.status).toBe(501);
		expect(e.data).toEqual({
			[NEEDS_FLAI]: { what: 'list the manual tiers', method: 'tests.manual', release: '1.127.11' }
		});
		expect(e.message).toBe(
			'This flai cannot list the manual tiers yet (method not found: tests.manual); flai 1.127.11 or newer can.'
		);
	});
	it('names a release by a method prefix METHOD_RELEASES names', async () => {
		const e = await refusal("show S-0001's rebase merge", 'merge.status', missing('merge.status'));
		expect(needOf(e.data)?.release).toBe('1.136.0');
	});
	it('names no release when METHOD_RELEASES names none for the method', async () => {
		const e = await refusal('show the agent images', 'images.get', missing('images.get'));
		expect(e.data).toEqual({
			[NEEDS_FLAI]: { what: 'show the agent images', method: 'images.get' }
		});
		expect(e.message).toBe(
			'This flai cannot show the agent images yet (method not found: images.get).'
		);
	});
	it('names neither method nor release when no method is given', async () => {
		const e = await refusal('read a log', undefined, missing('log.read'));
		expect(e.data).toEqual({ [NEEDS_FLAI]: { what: 'read a log' } });
	});
	it('says no shell command', async () => {
		const e = await refusal('list the manual tiers', 'tests.manual', missing('tests.manual'));
		expect(e.message).not.toContain('self-upgrade');
		expect(e.message).not.toContain('upgrade flai on the host');
	});
	it('passes a 501 that carries its need already through as it is', async () => {
		const inner = needsNewerFlai({ what: 'show the kluster', method: 'kluster.status' });
		const e = await refusal('show the deployments', 'kluster.deployments', () =>
			Promise.reject(inner)
		);
		expect(e).toBe(inner);
	});
	it('passes other refusals, errors, and answers through as they are', async () => {
		for (const thrown of [new RepoError(403, 'the host action is off'), new Error('boom')]) {
			const e = await refusal('bring the kluster up', 'kluster.up', () => Promise.reject(thrown));
			expect(e).toBe(thrown);
		}
		expect(await newerFlai('show the kluster', 'kluster.status', async () => 'up')).toBe('up');
	});
});

describe('needsNewerFlai', () => {
	it('is the 501 with the need in its body and its words, with the cause where given', () => {
		const need = { what: 'list the examples', method: 'components.list' };
		const e = needsNewerFlai(need, 'it names no file');
		expect(e.status).toBe(501);
		expect(e.data).toEqual({ [NEEDS_FLAI]: need });
		expect(e.message).toBe('This flai cannot list the examples yet (it names no file).');
		expect(needsNewerFlai(need).message).toBe('This flai cannot list the examples yet.');
	});
});
