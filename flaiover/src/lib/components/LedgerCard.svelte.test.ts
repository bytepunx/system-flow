// S-1141 (ADR-0433 § 10): what a line of the decision ledger opens to. It shows the decision with its
// options, reason, source, and what was built on it, or why a line needs the operator; it says in
// flai's words what an overrule would do, and takes one without losing what was typed.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { projectState, resetForTests } from '$lib/project.svelte';
import { readLedger, type LedgerLine } from '$lib/ledger';
import { localTime } from '$lib/localtime';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

import LedgerCard from './LedgerCard.svelte';

type Raw = Record<string, unknown>;
type Props = {
	line: LedgerLine;
	writable: boolean;
	onchanged?: () => void;
	onediting?: (held: boolean) => void;
};

const AT = '2027-01-02T09:30:00Z';
const PLAIN = 'The overrule is written on TH-0012, which it opens again.';
// each test has a thread of its own, as the page keeps an overrule by thread and decision
let n = 100;
let thread = '';
const effects = (over: Raw = {}) => ({
	standing: 'open',
	item: 'S-0004',
	work: 'S-0004',
	state: 'in-progress',
	does: [PLAIN],
	cannot_undo: [],
	...over
});
const card = (over: Raw = {}) => ({
	question: { at: '2027-01-02T09:00:00Z', author: 'agent-S-0004', text: 'Which **library**?' },
	options: [
		{ text: 'The `standard` library', chosen: true },
		{ text: 'A dependency, see S-0009', chosen: false }
	],
	verdict: 'Use the standard library.',
	reason: 'It has *all* the story needs.',
	source: { path: 'design/system/overview.md', heading: 'Delivery sequence' },
	built: {
		story: 'S-0004',
		tasks: [{ id: 'T-0007', title: 'The queue', done: '2027-01-02T10:00:00Z' }],
		commits: [{ hash: 'abc1234def5678', at: '2027-01-02T10:05:00Z', subject: 'feat: the queue' }]
	},
	effects: effects(),
	missing: [],
	...over
});
const raw = (over: Raw = {}): Raw => ({
	kind: 'decision',
	verdict: 'Use the standard library.',
	classes: ['code_design'],
	about: 'Which queue library',
	when: AT,
	thread,
	title: 'Which queue library',
	href: `/items/S-0004?thread=${thread}`,
	anchor: { path: 'wip/kanban/stories/S-0004-berths.md', item: 'S-0004' },
	decision: AT,
	marks: [],
	overrulable: true,
	card: card(),
	...over
});
const read = (r: Raw, list: 'needs_you' | 'decided' = 'decided') =>
	readLedger({ [list]: [r] })[list][0];
const decision = (over: Raw = {}) => read(raw(over));
const waiting = (why: Raw, over: Raw = {}) =>
	read(
		raw({
			kind: 'thread',
			verdict: '',
			decision: undefined,
			overrulable: false,
			why,
			card: card({
				options: [],
				verdict: undefined,
				reason: undefined,
				source: null,
				built: null,
				effects: null
			}),
			...over
		}),
		'needs_you'
	);
const byOperator = { at: '2027-01-02T11:00:00Z', by: 'dana', answer: 'Use the **library**.' };
const done = (over: Raw = {}) => ({
	thread,
	title: 'Which queue library',
	did: effects({ does: ['The overrule is written.'] }),
	preference: null,
	draft: null,
	next: [],
	warnings: [],
	...over
});
const answers = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: 'status text',
	json: async () => body
});

const settle = async () => {
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const q = <T extends HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="ledger-${id}"]`)!;
const has = (id: string) => q(id) !== null;
const field = (name: string) => document.querySelector<HTMLElement>(`[data-field="${name}"]`);
const words = (el: Element | null) => (el?.textContent ?? '').replace(/\s+/g, ' ').trim();
const value = (id: string) => q<HTMLInputElement>(id).value;
const type = (id: string, text: string) => {
	const el = q<HTMLInputElement>(id);
	el.value = text;
	el.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
};
const submit = async () => {
	q('submit').click();
	await settle();
};
const sent = () => JSON.parse(api.mock.calls.at(-1)![1].body);

describe('LedgerCard', () => {
	let mounted: ReturnType<typeof mount>[] = [];
	let props: Props;

	const show = (line: LedgerLine, over: Partial<Props> = {}) => {
		const given = $state<Props>({ line, writable: true, ...over });
		props = given;
		mounted.push(mount(LedgerCard, { target: document.body, props }));
		flushSync();
	};
	const close = () => {
		for (const c of mounted) unmount(c);
		mounted = [];
	};
	const open = async () => {
		q('overrule').click();
		await settle();
	};
	/** Opens the form and types in all three fields. */
	const fill = async () => {
		await open();
		type('answer', 'Use a dependency.');
		type('preference', 'Prefer a maintained dependency.');
		type('applies', 'A library is chosen.');
	};
	const expectTyped = () =>
		expect(['answer', 'preference', 'applies'].map(value)).toEqual([
			'Use a dependency.',
			'Prefer a maintained dependency.',
			'A library is chosen.'
		]);
	/** What was typed is there now, and when the card is closed and opened again. */
	const expectKept = () => {
		expectTyped();
		const { line, writable } = props;
		close();
		show(line, { writable });
		expectTyped();
	};

	beforeEach(() => {
		thread = `TH-${++n}`;
		localStorage.clear();
	});
	afterEach(() => {
		close();
		api.mockReset();
		resetForTests();
		document.body.innerHTML = '';
	});

	describe('on a decision', () => {
		it('shows each field with its name, and text from the thread as markdown', () => {
			show(decision());
			const names = [...document.querySelectorAll('dt')].map(words);
			expect(names).toEqual([
				'Question',
				'Decision',
				'Options',
				'Reason',
				'Source',
				'Built on it since',
				'Thread'
			]);
			expect(words(field('question'))).toContain(
				`agent-S-0004 ${localTime('2027-01-02T09:00:00Z')}`
			);
			expect(words(field('question')!.querySelector('strong'))).toBe('library');
			expect(words(field('verdict'))).toContain('Use the standard library.');
			const options = [...field('options')!.querySelectorAll('li')];
			expect(options.map((o) => o.dataset.chosen)).toEqual(['true', 'false']);
			expect(words(options[0])).toBe('Chosen The standard library');
			expect(words(options[1])).toBe('A dependency, see S-0009');
			expect(options[1].querySelector('a')?.getAttribute('href')).toContain('/items/S-0009');
			expect(words(field('reason')!.querySelector('em'))).toBe('all');
			const link = field('source')!.querySelector('a')!;
			expect(words(link)).toBe('design/system/overview.md § Delivery sequence');
			expect(link.getAttribute('href')).toBe('/docs/design/system/overview.md#delivery-sequence');
			expect(words(field('built'))).toContain('T-0007 The queue');
			expect(words(field('built'))).toContain('abc1234def feat: the queue');
			const to = q('thread');
			expect(words(to)).toBe('Which queue library');
			expect(to.getAttribute('href')).toBe(`/items/S-0004?thread=${thread}`);
			expect(has('missing')).toBe(false);
		});

		it('says that there is no source, and that nothing was built', () => {
			const built = { story: 'S-0004', tasks: [], commits: [] };
			show(decision({ card: card({ source: null, built, reason: undefined }) }));
			expect(words(field('source'))).toBe('Source None.');
			expect(words(field('reason'))).toBe('Reason None was given.');
			expect(words(field('built'))).toBe('Built on it since Nothing.');
		});

		it('links a preference as its source', () => {
			const source = { path: 'design/system/operator-preferences.md', heading: 'P-03' };
			show(decision({ card: card({ source }) }));
			const link = field('source')!.querySelector('a')!;
			expect(words(link)).toBe('design/system/operator-preferences.md § P-03');
			expect(link.getAttribute('href')).toBe('/docs/design/system/operator-preferences.md#p-03');
		});

		it('says that nothing was built on a thread about no story', () => {
			show(decision({ card: card({ built: null }) }));
			expect(words(field('built'))).toContain('Nothing: the thread is about no story.');
		});

		it('names what could not be read, and does not say then that nothing was built', () => {
			const built = { story: 'S-0004', tasks: [], commits: [] };
			const missing = ['the commits written since: git is not there'];
			show(decision({ card: card({ built, missing }) }));
			expect(words(q('missing'))).toBe(
				'Could not be read: the commits written since: git is not there'
			);
			expect(words(field('built'))).toContain('Nothing that flai could read.');
			expect(field('reason')).not.toBeNull();
		});

		it('draws a line with no card, and still offers the overrule', async () => {
			show(decision({ card: null, question: 'Which library?', href: null }));
			expect(words(field('question'))).toContain('Which library?');
			expect(words(q('missing'))).toBe('Could not be read: the details of this line.');
			expect(field('thread')!.querySelector('a')?.getAttribute('href')).toContain(thread);
			await open();
			expect(words(q('effects'))).toBe('What an overrule would do here is not known.');
		});

		it('shows a recommendation the decision replaced, and not one it confirmed', () => {
			const recommendation = { at: AT, author: 'orchestrator', text: 'Take the second.' };
			show(decision({ card: card({ recommendation }) }));
			expect(words(field('recommendation'))).toContain('Take the second.');
			close();
			const options = [{ text: 'Take the second.\n\nIt waives criterion 1.', chosen: true }];
			show(decision({ card: card({ recommendation, options }) }));
			expect(field('recommendation')).toBeNull();
		});

		it("shows the operator's overrule, and no form", () => {
			show(decision({ overrulable: false, overrule: { ...byOperator, preference: 'P-07' } }));
			const o = field('overrule')!;
			expect(words(o)).toContain(`dana ${localTime(byOperator.at)}`);
			expect(words(o.querySelector('strong'))).toBe('library');
			expect(words(o)).toContain('P-07');
			expect(has('overrule')).toBe(false);
			expect(has('form')).toBe(false);
		});

		it('says why a replaced decision cannot be overruled, in place of the button', () => {
			show(decision({ overrulable: false }));
			expect(has('overrule')).toBe(false);
			expect(words(q('closed'))).toContain('decided again on this thread since');
		});

		it('is read-only where the dashboard cannot write', () => {
			show(decision(), { writable: false });
			expect(field('reason')).not.toBeNull();
			expect(document.querySelector('button:not([data-edit])')).toBeNull();
			expect(has('form')).toBe(false);
		});
	});

	describe('on a line that needs the operator', () => {
		it.each([
			['class_off', 'the class code design is off, so the delegate leaves it to you'],
			['about_delegate', 'it is about the delegate itself'],
			['undecided', 'the delegate did not decide it: its run failed'],
			['delegate_off', 'the delegate is off'],
			['delegate_unknown', 'it awaits you, and whether the delegate is on is not known here'],
			['credential', 'it needs a credential: a key for the registry'],
			['eclipse', 'the moon is in the way']
		])('says why, for %s, and links the thread with nothing to overrule', (kind, why) => {
			show(waiting({ kind, words: why, said: 'I may **not**.' }));
			expect(words(field('question'))).toContain('Which library?');
			expect(words(field('why'))).toContain(why.slice(1));
			expect(words(field('why')!.querySelector('strong'))).toBe('not');
			expect(words(field('why')).includes('Never write the credential')).toBe(
				kind === 'credential'
			);
			expect(words(field('thread'))).toContain('Answer on the thread');
			expect(field('options')).toBeNull();
			expect(field('source')).toBeNull();
			expect(has('overrule')).toBe(false);
			expect(has('closed')).toBe(false);
		});

		it('shows the recommendation that awaits them', () => {
			const recommendation = { at: AT, author: 'orchestrator', text: 'Take the second.' };
			const c = card({ recommendation, options: [], effects: null });
			show(waiting({ kind: 'delegate_off', words: 'the delegate is off' }, { card: c }));
			expect(words(field('recommendation'))).toContain('Recommended to you');
		});

		it('shows the act a decision left, with the decision, which can be overruled', () => {
			const why = { kind: 'act', words: 'an act is yours', act: 'Register the `domain`.' };
			show(read(raw({ kind: 'act', verdict: '', why }), 'needs_you'));
			expect(words(field('act'))).toContain('Yours to do Register the domain.');
			expect(field('act')!.querySelector('code')).not.toBeNull();
			expect(words(field('verdict'))).toContain('Use the standard library.');
			expect(has('overrule')).toBe(true);
		});
	});

	describe('before an overrule', () => {
		it.each([
			['in progress', 'open', 'flai serve starts the agent of S-0004 again.', []],
			['in review', 'open', 'S-0004 is in review, and flai serve sends it back to its agent.', []],
			['done', 'done', 'A draft remediation story is made.', []],
			['cancelled', 'cancelled', 'Nothing else follows.', []],
			['a document', 'none', 'A draft story is made for the change.', []],
			['an act outside', 'open', PLAIN, ['flai cannot undo a message sent.']]
		])("says flai's words on what it does and cannot undo: %s", async (_, standing, does, not) => {
			const e = effects({ standing, does: [PLAIN, does], cannot_undo: not });
			show(decision({ card: card({ effects: e }) }));
			await open();
			expect(words(q('effects'))).toContain(does);
			expect(has('cannot-undo')).toBe(not.length > 0);
			if (not.length) expect(words(q('cannot-undo'))).toContain(not[0]);
			const above = q('effects').compareDocumentPosition(q('answer'));
			expect(above & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
			expect(api).not.toHaveBeenCalled();
		});

		it("gives flai's words where it cannot say what would follow", async () => {
			show(decision({ card: card({ effects: null, not_overrulable: 'the thread is odd' }) }));
			await open();
			expect(words(q('effects'))).toBe(
				'What an overrule would do here is not known: the thread is odd'
			);
		});

		it('labels each field, offers when it applies once there is a preference, and moves the focus', async () => {
			show(decision());
			await open();
			expect(document.activeElement).toBe(q('answer'));
			const label = (id: string) => words(q<HTMLInputElement>(id).labels![0]);
			expect(label('answer')).toBe('Your answer');
			expect(label('preference')).toContain('Remember this as a preference');
			expect(words(q('form'))).toContain(
				'the delegate may work out a rule from your answer, while it is on'
			);
			expect(has('applies')).toBe(false);
			type('preference', 'Prefer a dependency.');
			expect(label('applies')).toContain('When it applies');
			expect(q('submit').getAttribute('type')).toBe('submit');
			type('preference', '');
			q('discard').click();
			await settle();
			expect(has('form')).toBe(false);
			expect(document.activeElement).toBe(q('overrule'));
		});

		it('gives two cards on a page ids of their own', async () => {
			show(decision());
			show(decision({ decision: '2027-01-02T08:00:00Z' }));
			for (const b of document.querySelectorAll<HTMLElement>('[data-testid="ledger-overrule"]'))
				b.click();
			await settle();
			const ids = [...document.querySelectorAll('[id]')].map((e) => e.id);
			expect(ids.length).toBeGreaterThan(6);
			expect(new Set(ids).size).toBe(ids.length);
		});
	});

	describe('an overrule', () => {
		it('sends the answer and the time of the decision, says what was done, and tells the page', async () => {
			const draft = { id: 'S-0050', title: 'Put the queue right', nature: 'remediation' };
			api.mockResolvedValue(
				answers(
					done({
						draft,
						preference: { id: 'P-07', rule: 'Prefer a dependency.' },
						changed: 'S-0004 is done now.',
						next: ['The agent of S-0004 starts within a minute.'],
						warnings: ['the draft is not committed']
					})
				)
			);
			const onchanged = vi.fn();
			show(decision(), { onchanged });
			await open();
			type('answer', ' Use a dependency. ');
			await submit();
			expect(api.mock.calls[0][0]).toBe(`/api/threads/${thread}/overrule`);
			expect(api.mock.calls[0][1].method).toBe('POST');
			expect(sent()).toEqual({ answer: 'Use a dependency.', decision: AT });
			expect(onchanged).toHaveBeenCalledTimes(1);
			expect(has('form')).toBe(false);
			expect(has('overrule')).toBe(false);
			for (const said of [
				'You overruled this decision.',
				'The overrule is written.',
				'Put the queue right',
				'Prefer a dependency.',
				'S-0004 is done now.',
				'The agent of S-0004 starts within a minute.',
				'the draft is not committed'
			])
				expect(words(q('done'))).toContain(said);
			const ids = [...q('done').querySelectorAll('a')].map((a) => a.getAttribute('href'));
			expect(ids).toContain('/items/S-0050');
			expect(q('done').getAttribute('role')).toBe('status');
			expect(document.activeElement).toBe(q('done'));
			expect(localStorage.length).toBe(0);
		});

		it('sends a preference, and when it applies', async () => {
			api.mockResolvedValue(answers(done()));
			show(decision());
			await open();
			type('answer', 'Use a dependency.');
			type('preference', 'Prefer a dependency.');
			await submit();
			expect(sent()).toEqual({
				answer: 'Use a dependency.',
				decision: AT,
				preference: 'Prefer a dependency.'
			});
			close();
			show(decision({ decision: '2027-01-02T12:00:00Z' }));
			await fill();
			await submit();
			expect(sent()).toEqual({
				answer: 'Use a dependency.',
				decision: '2027-01-02T12:00:00Z',
				preference: 'Prefer a maintained dependency.',
				applies: 'A library is chosen.'
			});
		});

		it('says that an earlier attempt had written it', async () => {
			api.mockResolvedValue(answers(done({ resumed: true })));
			show(decision());
			await fill();
			await submit();
			expect(words(q('done'))).toContain('An earlier attempt had overruled this decision');
		});

		it('still says what was done when the line is mounted anew in another list', async () => {
			api.mockResolvedValue(answers(done()));
			show(decision());
			await fill();
			await submit();
			close();
			show(decision({ overrulable: false, overrule: byOperator }));
			expect(words(q('done'))).toContain('The overrule is written.');
			expect(has('form')).toBe(false);
		});
	});

	describe('keeps what was typed', () => {
		it('with an empty answer, which is not sent', async () => {
			show(decision());
			await open();
			type('preference', 'Prefer a dependency.');
			type('answer', '  ');
			q('submit').focus();
			await submit();
			expect(api).not.toHaveBeenCalled();
			expect(q('unanswered').getAttribute('role')).toBe('alert');
			expect(q('answer').getAttribute('aria-describedby')).toBe(q('unanswered').id);
			expect(document.activeElement).toBe(q('answer'));
			expect(value('preference')).toBe('Prefer a dependency.');
			close();
			show(decision());
			expect(value('preference')).toBe('Prefer a dependency.');
			type('answer', 'Use it.');
			expect(has('unanswered')).toBe(false);
		});

		it.each([
			[400, 'the newest decision is another: only the newest can be overruled'],
			[404, 'there is no such thread'],
			[500, 'the overrule stopped after it had written the preference P-07'],
			[501, 'the host flai is too old'],
			[503, 'no host flai is connected']
		])("and announces flai's reason, for a %i", async (status, error) => {
			api.mockResolvedValue(answers({ error }, status));
			const onchanged = vi.fn();
			show(decision(), { onchanged });
			await fill();
			await submit();
			expect(words(q('refused'))).toContain(error);
			expect(q('refused').querySelector('[role="alert"]')).not.toBeNull();
			expect(has('lost')).toBe(false);
			expect(onchanged).not.toHaveBeenCalled();
			expectKept();
			// and it can be sent again, which drops the reason shown
			api.mockResolvedValue(answers(done()));
			await submit();
			expect(has('refused')).toBe(false);
			expect(has('done')).toBe(true);
		});

		it('and lists what the check found in a draft story it refused', async () => {
			const findings = [
				{ level: 'error', rule: 'item.title', path: 'S-0050.md', line: 3, message: 'too long' }
			];
			api.mockResolvedValue(answers({ error: 'the draft was refused', findings }, 422));
			show(decision());
			await fill();
			await submit();
			expect(words(q('refused'))).toContain('S-0050.md:3: item.title: too long');
			expectKept();
		});

		it.each([
			['the fetch failed', () => api.mockRejectedValue(new TypeError('Failed to fetch'))],
			['502', () => api.mockResolvedValue(answers({ error: 'flai went away' }, 502))],
			['504', () => api.mockResolvedValue(answers({ error: 'no answer in time' }, 504))],
			[
				'an answer cut short',
				() =>
					api.mockResolvedValue({
						...answers(null),
						json: () => Promise.reject(new SyntaxError('end of input'))
					})
			]
		])('and says that it may have been carried out: %s', async (_, lose) => {
			lose();
			show(decision());
			await fill();
			await submit();
			expect(q('lost').getAttribute('role')).toBe('alert');
			expect(words(q('lost'))).toContain('may have been carried out. Look at the thread');
			expect(has('done')).toBe(false);
			expectKept();
		});

		it('while it runs, when a second click sends nothing, and across a move to another list', async () => {
			let finish: (answer: unknown) => void = () => {};
			api.mockReturnValue(new Promise((r) => (finish = r)));
			show(decision());
			await fill();
			await submit();
			await submit();
			expect(api).toHaveBeenCalledTimes(1);
			expect(words(q('submit'))).toBe('Overruling…');
			expect(q('submit').getAttribute('aria-disabled')).toBe('true');
			expect(q<HTMLTextAreaElement>('answer').readOnly).toBe(true);
			expect(has('discard')).toBe(false);
			// the thread's change is read before the answer comes, and the line moves
			close();
			show(decision({ overrulable: false, overrule: byOperator }));
			expectTyped();
			expect(has('stuck')).toBe(false);
			finish(answers(done()));
			await settle();
			expect(has('done')).toBe(true);
			expect(has('form')).toBe(false);
			expect(localStorage.length).toBe(0);
		});

		it('and is forgotten for the project it was sent in, when another was picked meanwhile', async () => {
			let finish: (answer: unknown) => void = () => {};
			api.mockReturnValue(new Promise((r) => (finish = r)));
			const other = `flaiover-draft:other:overrule:${thread}:${decision().decision}`;
			localStorage.setItem(other, 'kept');
			projectState.current = 'first';
			show(decision());
			await fill();
			await submit();
			close();
			projectState.current = 'other';
			finish(answers(done()));
			await settle();
			expect(Object.keys(localStorage)).toEqual([other]);
		});

		it('when the decision is replaced meanwhile, with the reason, until it is discarded', async () => {
			show(decision());
			await fill();
			const answer = q('answer');
			props.line = decision({ overrulable: false });
			flushSync();
			expect(q('answer')).toBe(answer);
			expect(q('stuck').getAttribute('role')).toBe('alert');
			expect(words(q('stuck'))).toContain('decided again on this thread since');
			expect(has('submit')).toBe(false);
			expect(q<HTMLTextAreaElement>('answer').readOnly).toBe(true);
			expectKept();
			q('discard').click();
			await settle();
			expect(has('form')).toBe(false);
			expect(has('closed')).toBe(true);
			expect(localStorage.length).toBe(0);
		});

		it('when another overrule came first, unless it is the same one', async () => {
			show(decision());
			await fill();
			const late = { ...byOperator, answer: 'Use a dependency.' };
			props.line = decision({ overrulable: false, overrule: late });
			flushSync();
			// the preference typed did not go with it
			expect(words(q('stuck'))).toContain('dana overruled this decision already.');
			expectTyped();
			props.line = decision({ overrulable: false, overrule: { ...late, preference: 'P-07' } });
			flushSync();
			expect(has('form')).toBe(false);
			expect(localStorage.length).toBe(0);
		});

		it('until the ledger shows that an overrule whose answer was lost went through', async () => {
			api.mockResolvedValue(answers({ error: 'flai went away' }, 502));
			show(decision());
			await open();
			type('answer', 'Use a dependency.');
			await submit();
			const overrule = { ...byOperator, answer: 'Use a dependency.' };
			props.line = decision({ overrulable: false, overrule });
			flushSync();
			expect(has('form')).toBe(false);
			expect(words(field('overrule'))).toContain('Use a dependency.');
			expect(localStorage.length).toBe(0);
		});

		it('and the reason of one that stopped part way, once the ledger has its overrule', async () => {
			const error = 'the overrule stopped after it had written TH-0012: the waivers stand';
			api.mockResolvedValue(answers({ error }, 500));
			show(decision());
			await open();
			type('answer', 'Use a dependency.');
			await submit();
			const overrule = { ...byOperator, answer: 'Use a dependency.' };
			props.line = decision({ overrulable: false, overrule });
			flushSync();
			expect(words(q('refused'))).toContain('the waivers stand');
			expect(value('answer')).toBe('Use a dependency.');
			// flai does the rest when the same answer is sent again, so it cannot be changed
			expect(has('stuck')).toBe(false);
			expect(q<HTMLTextAreaElement>('answer').readOnly).toBe(true);
			expect(words(q('effects'))).toContain('send the same answer again');
			api.mockResolvedValue(answers(done({ resumed: true })));
			await submit();
			expect(words(q('done'))).toContain('An earlier attempt had overruled this decision');
			expect(has('form')).toBe(false);
		});

		it('when the dashboard turns read-only', async () => {
			show(decision());
			await fill();
			props.writable = false;
			flushSync();
			expect(words(q('stuck'))).toContain('read-only');
			expectKept();
		});

		it('over a reload of the page, by decision', async () => {
			show(decision());
			await fill();
			close();
			vi.resetModules();
			const svelte = await import('svelte');
			const { default: Card } = await import('./LedgerCard.svelte');
			const mountAnew = (line: LedgerLine) => {
				const c = svelte.mount(Card, { target: document.body, props: { line, writable: true } });
				svelte.flushSync();
				return () => svelte.unmount(c);
			};
			let leave = mountAnew(decision());
			expectTyped();
			leave();
			leave = mountAnew(decision({ decision: '2027-01-02T12:00:00Z' }));
			expect(has('form')).toBe(false);
			leave();
		});
	});

	it('tells the page while it holds text or an overrule runs, and when the operator is done', async () => {
		const onediting = vi.fn();
		const told = () => onediting.mock.calls.map(([held]) => held);
		show(decision(), { onediting });
		expect(told()).toEqual([false]);
		await open();
		expect(told()).toEqual([false]);
		type('answer', 'Use');
		type('answer', 'Use a dependency.');
		expect(told()).toEqual([false, true]);
		// closing the card is not being done with it
		close();
		expect(told()).toEqual([false, true]);
		show(decision(), { onediting });
		expect(told()).toEqual([false, true, true]);
		api.mockResolvedValue(answers(done()));
		await submit();
		expect(told()).toEqual([false, true, true, false]);
	});
});
