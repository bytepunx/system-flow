import { describe, expect, it } from 'vitest';
import {
	countOf,
	isUnbacked,
	lineKey,
	overruling,
	readCount,
	readLedger,
	readOverruled,
	unbackedCount
} from './ledger';

// Lines as flai's ledger.get answers them (flai/internal/ledger).
const at = '2027-01-02T09:30:00Z';
const source = { path: 'design/system/overview.md', heading: 'Delivery sequence' };
const on = {
	classes: ['code_design'],
	thread: 'TH-0012',
	title: 'Which queue library',
	about: 'Which queue library, on The harbour master sees free berths',
	anchor: { path: 'wip/kanban/stories/S-0004-berths.md', item: 'S-0004' },
	item: {
		id: 'S-0004',
		type: 'story',
		title: 'The harbour master sees free berths',
		state: 'in-progress',
		standing: 'open'
	}
};
const decision = {
	...on,
	kind: 'decision',
	verdict: 'Use the standard library.',
	when: at,
	decision: at,
	marks: [],
	overrulable: true,
	card: {
		question: { at: '2027-01-02T09:00:00Z', author: 'agent-S-0004', text: 'Which **library**?' },
		options: [
			{ text: 'The standard library', chosen: true },
			{ text: 'A dependency', chosen: false }
		],
		verdict: 'Use the standard library.',
		reason: 'It has what the story needs.',
		source,
		built: {
			story: 'S-0004',
			tasks: [{ id: 'T-0007', title: 'The queue', done: at }],
			commits: [{ hash: 'abc1234', at, subject: 'feat: the queue' }]
		},
		effects: {
			thread: 'TH-0012',
			decision: at,
			standing: 'open',
			item: 'S-0004',
			work: 'S-0004',
			state: 'in-progress',
			reopens: true,
			sends_back: false,
			does: ['Your answer is written on the thread.'],
			cannot_undo: []
		},
		missing: []
	}
};
const thread = {
	...on,
	kind: 'thread',
	verdict: '',
	when: at,
	marks: [],
	why: { kind: 'class_off', words: 'the class code design is off', classes: ['code_design'] },
	question: 'Which library?',
	overrulable: false,
	card: { question: null, options: [], source: null, built: null, effects: null, missing: [] }
};
const act = {
	...decision,
	kind: 'act',
	verdict: '',
	why: { kind: 'act', words: 'the decision left an act', act: 'Register the domain.' }
};
const preference = {
	...on,
	kind: 'preference',
	verdict: 'Add no dependency for one function.',
	classes: [],
	when: '2027-01-02',
	marks: [],
	overrulable: false,
	preference: {
		id: 'P-03',
		rule: 'Add no dependency for one function.',
		applies: 'An option would add a dependency.',
		since: '2027-01-02',
		threads: ['TH-0012', 'TH-0015']
	}
};
const overrule = { at: '2027-01-02T10:00:00Z', by: 'dana', answer: 'Use the library.' };
const overruled = { ...decision, when: overrule.at, overrulable: false, overrule };
const answer = (lists: object) => ({
	at,
	delegate: 'on',
	needs_you_count: 0,
	to_take: 0,
	needs_you: [],
	decided: [],
	done: [],
	problems: [],
	...lists
});
/** The line of a list that holds raw alone. */
const lineOf = (raw: object, list: 'needs_you' | 'decided' | 'done' = 'decided') =>
	readLedger(answer({ [list]: [raw] }))[list][0];

describe('readLedger', () => {
	it('reads a line of every kind, with its card', () => {
		const l = readLedger(
			answer({
				needs_you: [thread, act],
				decided: [decision, preference],
				done: [overruled],
				to_take: 2
			})
		);
		expect(l).toMatchObject({ at, delegate: 'on', needs_you_count: 2, to_take: 2, problems: [] });
		expect(l.needs_you.map((x) => [x.kind, x.why?.kind, x.question])).toEqual([
			['thread', 'class_off', 'Which library?'],
			['act', 'act', undefined]
		]);
		expect(l.needs_you[1].why?.act).toBe('Register the domain.');
		expect(l.decided[0]).toMatchObject({
			kind: 'decision',
			verdict: 'Use the standard library.',
			classes: ['code_design'],
			about: on.about,
			when: at,
			decision: at,
			item: { id: 'S-0004', standing: 'open', gone: false }
		});
		expect(l.decided[0].card).toMatchObject({
			question: { author: 'agent-S-0004', text: 'Which **library**?' },
			options: decision.card.options,
			reason: 'It has what the story needs.',
			source,
			built: decision.card.built,
			effects: { does: ['Your answer is written on the thread.'], cannot_undo: [] },
			missing: []
		});
		expect(l.decided[1].preference).toEqual(preference.preference);
		expect(l.done[0].overrule).toEqual(overrule);
	});

	it('gives the same when it reads what it returned', () => {
		const l = readLedger(
			answer({ needs_you: [thread, 7], decided: [decision, decision, {}], done: null })
		);
		expect(readLedger(JSON.parse(JSON.stringify(l)))).toEqual(l);
	});

	it('reads a null list, and one that is missing, as empty', () => {
		expect(readLedger({ at, needs_you: null, decided: null, problems: null })).toEqual({
			at,
			delegate: 'unknown',
			needs_you_count: 0,
			to_take: 0,
			needs_you: [],
			decided: [],
			done: [],
			problems: []
		});
	});

	it('draws a line with its fields missing, and hides no other', () => {
		const l = readLedger(answer({ decided: [decision, { thread: 'TH-0013', decision: at }, {}] }));
		expect(l.decided.map((x) => x.kind)).toEqual(['decision', 'decision', 'thread']);
		expect(l.decided[1]).toMatchObject({
			key: `TH-0013@${at}`,
			verdict: '',
			classes: [],
			about: 'What it is about is not known',
			marks: [],
			item: null,
			card: null
		});
		expect(l.problems).toEqual([]);
	});

	it('leaves out what is no line, counts the rest, and says so', () => {
		const l = readLedger(answer({ needs_you: [null, thread, 'x'], done: 'x', needs_you_count: 3 }));
		expect(l.needs_you.map((x) => x.thread)).toEqual(['TH-0012']);
		expect(l.needs_you_count).toBe(1);
		expect(l.problems).toEqual([
			'2 lines of the list Needs you could not be read.',
			'The list Done could not be read.'
		]);
	});

	it("keeps flai's problems, and does not take an answer that is no ledger for an empty one", () => {
		expect(readLedger(answer({ problems: ['the manifest cannot be read'] })).problems).toEqual([
			'the manifest cannot be read'
		]);
		for (const nothing of [null, undefined, [], 'x'])
			expect(readLedger(nothing).problems).toEqual([
				'The ledger could not be read: flai answered something else.'
			]);
	});

	it('reads a card without its optional fields, and one whose lists are null', () => {
		const card = { options: null, built: {}, effects: {}, missing: null };
		expect(lineOf({ ...decision, card }).card).toMatchObject({
			question: null,
			options: [],
			source: null,
			built: { story: '', tasks: [], commits: [] },
			effects: { standing: 'none', does: [], cannot_undo: [] },
			missing: []
		});
	});

	it("keeps flai's words for a reason it does not know", () => {
		const why = { kind: 'eclipse', words: 'the moon is in the way' };
		expect(lineOf({ ...thread, why }, 'needs_you').why).toMatchObject({
			kind: 'other',
			words: 'the moon is in the way',
			classes: []
		});
	});

	it('tells the kind of a line that lacks it by what the line has', () => {
		const bare = (raw: object) => ({ ...raw, kind: undefined });
		expect(lineOf(bare(preference)).kind).toBe('preference');
		expect(lineOf(bare(decision)).kind).toBe('decision');
		expect(lineOf(bare(act), 'needs_you').kind).toBe('act');
		expect(lineOf(bare(thread), 'needs_you').kind).toBe('thread');
	});
});

describe('the count', () => {
	it('is the lines under Needs you, whatever number came with them', () => {
		const l = readLedger(answer({ needs_you: [thread, act], needs_you_count: 9, to_take: 1 }));
		expect(countOf(l)).toEqual({ delegate: 'on', needs_you_count: 2, to_take: 1 });
		expect(readCount(countOf(l))).toEqual(countOf(l));
	});

	it('is none for an answer that has none', () => {
		const none = { delegate: 'unknown', needs_you_count: 0, to_take: 0 };
		expect(readCount(null)).toEqual(none);
		expect(readCount({ needs_you_count: '3', to_take: -1 })).toEqual(none);
	});
});

describe('lineKey', () => {
	it('stays the same when a line moves from one list to another', () => {
		expect(lineOf(overruled, 'done').key).toBe(lineOf(decision).key);
		expect(lineOf(act, 'needs_you').key).toBe(lineOf(decision).key);
		expect(lineKey(lineOf(decision))).toBe(`TH-0012@${at}`);
	});

	it('tells two decisions on a thread, a question asked there, and a preference from it apart', () => {
		const later = { ...decision, decision: '2027-01-02T11:00:00Z' };
		const keys = [decision, later, thread, preference].map((raw) => lineOf(raw).key);
		expect(keys).toEqual([`TH-0012@${at}`, 'TH-0012@2027-01-02T11:00:00Z', 'TH-0012', 'P-03']);
	});

	it('is given to one line of a list alone, also where lines lack what names them', () => {
		const { decided } = readLedger(answer({ decided: [{}, {}, decision, decision] }));
		expect(new Set(decided.map((x) => x.key)).size).toBe(4);
		expect(decided[2].key).toBe(`TH-0012@${at}`);
	});
});

describe('a line with nothing behind it', () => {
	it('is told by its marks, and counted', () => {
		const marks = [
			{ kind: 'no_source', words: 'rests on no source' },
			{ kind: 'no_preference', words: 'no preference covers this' }
		];
		const raw = [decision, { ...decision, marks }, { ...decision, marks: [marks[1]] }, preference];
		const lines = readLedger(answer({ decided: raw })).decided;
		expect(lines.map(isUnbacked)).toEqual([false, true, true, false]);
		expect(lines[1].marks).toEqual(marks);
		expect(unbackedCount(lines)).toBe(2);
		expect(unbackedCount([])).toBe(0);
	});
});

describe('overruling', () => {
	it('can be done on a decision that stands, also one that left an act', () => {
		expect(overruling(lineOf(decision))).toEqual({ can: true });
		expect(overruling(lineOf(act, 'needs_you'))).toEqual({ can: true });
	});

	it('says that the operator overruled it already, and who', () => {
		expect(overruling(lineOf(overruled, 'done'))).toEqual({
			can: false,
			why: 'overruled',
			words: 'dana overruled this decision already.'
		});
	});

	it('says that the delegate decided again since', () => {
		expect(overruling(lineOf({ ...decision, overrulable: false }))).toMatchObject({
			can: false,
			why: 'replaced'
		});
	});

	it('has nothing to do on a thread nobody decided, or a preference', () => {
		for (const line of [lineOf(thread, 'needs_you'), lineOf(preference)])
			expect(overruling(line)).toMatchObject({ can: false, why: 'no-decision' });
	});

	it("is left to flai's judgement when the line does not say", () => {
		expect(overruling(lineOf({ ...decision, overrulable: undefined }))).toEqual({ can: true });
		expect(overruling(lineOf({ ...overruled, overrulable: undefined }))).toMatchObject({
			why: 'overruled'
		});
	});
});

describe('readOverruled', () => {
	it('reads what flai did', () => {
		const got = readOverruled({
			thread: 'TH-0012',
			title: 'Which queue library',
			dry_run: false,
			did: decision.card.effects,
			thread_status: 'answered',
			preference: { id: 'P-04', rule: 'Use the library.', applies: 'Always.', committed: true },
			draft: { id: 'S-0009', title: 'Undo it', nature: 'remediation', path: 'x', committed: true },
			next: ['flai serve starts agent-S-0004.'],
			warnings: ['not committed']
		});
		expect(got).toMatchObject({
			thread: 'TH-0012',
			did: { does: ['Your answer is written on the thread.'] },
			preference: { id: 'P-04', rule: 'Use the library.' },
			draft: { id: 'S-0009', title: 'Undo it', nature: 'remediation' },
			resumed: false,
			next: ['flai serve starts agent-S-0004.'],
			warnings: ['not committed']
		});
	});

	it('reads an answer without the optional fields', () => {
		expect(readOverruled({ thread: 'TH-0012', next: null })).toEqual({
			thread: 'TH-0012',
			title: '',
			did: null,
			preference: null,
			draft: null,
			changed: undefined,
			resumed: false,
			next: [],
			warnings: []
		});
		expect(readOverruled(null).did).toBeNull();
	});
});
