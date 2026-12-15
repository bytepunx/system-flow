import { describe, expect, it } from 'vitest';
import { openCriteria } from './waivers';

const body =
	'# S-1\n\n## Acceptance criteria\n\n- [x] one\n- [ ] two\n- [ ] three, reworded\n\n## Notes\n- [ ] no\n';
const waiver = (criterion: string) => ({
	criterion,
	reason: 'r',
	by: 'alex',
	at: '2026-12-15T20:00:00Z'
});

describe('openCriteria (S-0969)', () => {
	it('lists the unticked criteria by number, each with the waiver of its exact words', () => {
		expect(openCriteria(body, [waiver('one'), waiver('two'), waiver('three')])).toEqual([
			{ n: 2, text: 'two', waiver: waiver('two') },
			{ n: 3, text: 'three, reworded', waiver: undefined }
		]);
		expect(openCriteria(body, undefined).map((c) => c.waiver)).toEqual([undefined, undefined]);
	});
});
