// S-0871: a form's pending edits kept in localStorage, per project and form, and laid over the
// next read of its data.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { dropDraft, hasDraft, keepDraft, restoreDraft } from './formdraft';
import { projectState, resetForTests } from './project.svelte';

function fakeStorage() {
	const data = new Map<string, string>();
	return {
		getItem: (k: string) => data.get(k) ?? null,
		setItem: (k: string, v: string) => void data.set(k, v),
		removeItem: (k: string) => void data.delete(k),
		clear: () => data.clear()
	};
}

const seed = { title: 'Old title', goal: 'Old goal', tags: ['ui'] };

describe('form drafts', () => {
	beforeEach(() => {
		vi.stubGlobal('localStorage', fakeStorage());
		resetForTests();
		projectState.pick('sf', false);
	});
	afterEach(() => {
		resetForTests();
		vi.unstubAllGlobals();
	});

	it('stores the draft under the project and form key', () => {
		const current = { ...seed, title: 'Typed title' };
		keepDraft('item:S-0871', 'h1', seed, current);
		expect(JSON.parse(localStorage.getItem('flaiover-draft:sf:item:S-0871') ?? '')).toEqual({
			hash: 'h1',
			seed,
			current
		});
	});

	it('lays the edits over a fresh read: an untouched field takes the new value', () => {
		keepDraft('item:S-0871', 'h1', seed, { ...seed, title: 'Typed title' });
		const fresh = { title: 'Old title', goal: 'New goal', tags: ['ui', 'forms'] };
		expect(restoreDraft('item:S-0871', fresh)).toEqual({
			fields: { title: 'Typed title', goal: 'New goal', tags: ['ui', 'forms'] },
			hash: 'h1',
			conflict: false
		});
	});

	it('flags a conflict only when a field the user changed changed in the read too', () => {
		keepDraft('item:S-0871', 'h1', seed, { ...seed, title: 'Typed title' });
		const fresh = { ...seed, title: 'Their title' };
		expect(restoreDraft('item:S-0871', fresh)).toEqual({
			fields: { ...seed, title: 'Typed title' },
			hash: 'h1',
			conflict: true
		});
		expect(restoreDraft('item:S-0871', seed)?.conflict).toBe(false);
	});

	it('removes the entry when the form is back to what it was filled with', () => {
		keepDraft('item:S-0871', 'h1', seed, { ...seed, title: 'Typed title' });
		expect(hasDraft('item:S-0871')).toBe(true);
		keepDraft('item:S-0871', 'h1', seed, structuredClone(seed));
		expect(hasDraft('item:S-0871')).toBe(false);
		expect(restoreDraft('item:S-0871', seed)).toBeNull();
	});

	it('drops a draft', () => {
		keepDraft('item:S-0871', 'h1', seed, { ...seed, goal: 'Typed goal' });
		dropDraft('item:S-0871');
		expect(hasDraft('item:S-0871')).toBe(false);
		expect(localStorage.getItem('flaiover-draft:sf:item:S-0871')).toBeNull();
	});

	it('answers null for a missing or malformed entry', () => {
		expect(restoreDraft('item:S-0871', seed)).toBeNull();
		const malformed = ['not json', '"text"', '{"hash":"h1","seed":{}}', '{"seed":{},"current":{}}'];
		for (const raw of malformed) {
			localStorage.setItem('flaiover-draft:sf:item:S-0871', raw);
			expect(restoreDraft('item:S-0871', seed)).toBeNull();
			expect(hasDraft('item:S-0871')).toBe(false);
		}
	});

	it('does nothing when storage is blocked', () => {
		const denied = () => {
			throw new Error('denied');
		};
		vi.stubGlobal('localStorage', { getItem: denied, setItem: denied, removeItem: denied });
		expect(() => keepDraft('item:S-0871', 'h1', seed, { ...seed, title: 'x' })).not.toThrow();
		expect(() => dropDraft('item:S-0871')).not.toThrow();
		expect(restoreDraft('item:S-0871', seed)).toBeNull();
		expect(hasDraft('item:S-0871')).toBe(false);
	});

	it('does nothing when there is no storage at all', () => {
		vi.stubGlobal('localStorage', undefined);
		expect(() => keepDraft('item:S-0871', 'h1', seed, { ...seed, title: 'x' })).not.toThrow();
		expect(restoreDraft('item:S-0871', seed)).toBeNull();
		expect(hasDraft('item:S-0871')).toBe(false);
	});

	it('keeps two projects’ drafts of the same form apart', () => {
		keepDraft('item:S-0001', 'h1', seed, { ...seed, title: 'In sf' });
		projectState.pick('other', false);
		expect(hasDraft('item:S-0001')).toBe(false);
		keepDraft('item:S-0001', 'h2', seed, { ...seed, title: 'In other' });
		expect(restoreDraft('item:S-0001', seed)?.fields.title).toBe('In other');
		projectState.pick('sf', false);
		expect(restoreDraft('item:S-0001', seed)?.fields.title).toBe('In sf');
	});
});
