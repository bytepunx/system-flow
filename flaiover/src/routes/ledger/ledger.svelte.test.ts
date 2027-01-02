// S-1141 (ADR-0433 § 10): the Ledger page. Three lists of lines, each opening its card in place, with
// the open lines in the address; the mark on a decision with nothing behind it and the switch that
// leaves only those; reading again on changes without moving what the operator has open or typed; the
// delegate off or not known; and what the page says when the ledger cannot be read.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { ChangeKind } from '$lib/changes';
import type { Listener } from '$lib/events';
import { localTime } from '$lib/localtime';
import { projectState, resetForTests } from '$lib/project.svelte';
import { reloadHeld } from '$lib/reloadhold';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

// what the page listens to, to send it changes; the gathering of changes is the real one
const events = vi.hoisted(() => ({ listeners: [] as Listener[] }));
vi.mock('$lib/events', async (original) => ({
	...(await original<typeof import('$lib/events')>()),
	listen: (l: Listener) => {
		events.listeners.push(l);
		return () => {
			events.listeners = events.listeners.filter((x) => x !== l);
		};
	}
}));

// SvelteKit's page, whose url follows a navigation alone: a switch of project rewrites the address
// without one. back() is the browser's back button.
const at = vi.hoisted(() => ({ url: new URL('http://localhost/'), moved: () => {} }));
vi.mock('$app/state', async () => {
	const { createSubscriber } = await import('svelte/reactivity');
	const follows = createSubscriber((update) => {
		at.moved = update;
		return () => {};
	});
	return {
		page: {
			get url() {
				follows();
				return at.url;
			}
		}
	};
});
let stack: string[] = [];
const arrive = (url: string) => {
	history.replaceState(null, '', url);
	at.url = new URL(location.href);
	at.moved();
};
const goto = vi.hoisted(() => vi.fn());
vi.mock('$app/navigation', () => ({ goto }));
const back = async () => {
	stack.pop();
	arrive(stack.at(-1)!);
	await settle();
};

import LedgerPage from './+page.svelte';

type Raw = Record<string, unknown>;
const AT = '2027-01-02T09:30:00Z';
const card = (over: Raw = {}) => ({
	question: { at: '2027-01-02T09:00:00Z', author: 'agent-S-0004', text: 'Which one?' },
	options: [],
	effects: { standing: 'open', does: ['The thread opens again.'], cannot_undo: [] },
	missing: [],
	...over
});
const decision = (thread: string, over: Raw = {}): Raw => ({
	kind: 'decision',
	verdict: `Verdict of ${thread}`,
	classes: ['code_design'],
	about: `About ${thread} in words`,
	when: AT,
	thread,
	title: `Title of ${thread}`,
	anchor: { path: 'design/system/overview.md' },
	decision: AT,
	marks: [],
	overrulable: true,
	card: card(),
	...over
});
const waiting = (thread: string, over: Raw = {}): Raw =>
	decision(thread, {
		kind: 'thread',
		verdict: '',
		classes: [],
		decision: undefined,
		overrulable: false,
		when: '2027-01-02T09:00:00Z',
		why: { kind: 'undecided', words: `the delegate did not decide it: late at ${AT}` },
		...over
	});
const act = (thread: string, over: Raw = {}) =>
	decision(thread, {
		kind: 'act',
		why: { kind: 'act', words: 'the decision left an act', act: 'Buy it.' },
		...over
	});
const preference = (id: string): Raw => ({
	kind: 'preference',
	verdict: `Rule ${id}`,
	classes: [],
	about: `About ${id} in words`,
	when: '2027-01-02',
	thread: 'TH-0900',
	title: 'Which library',
	marks: [],
	preference: { id, rule: `Rule ${id}`, applies: 'Always.', since: '2027-01-02', threads: [] },
	card: { options: [], missing: [] }
});
const UNBACKED = [{ kind: 'no_source', words: 'rests on no source' }];
const ledger = (over: Raw = {}): Raw => ({
	at: '2027-01-02T12:00:00Z',
	delegate: 'on',
	to_take: 0,
	needs_you: [],
	decided: [],
	done: [],
	problems: [],
	...over
});

const answer = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: 'status text',
	json: async () => body
});
/** What flai answers, by route: a body, or a function that gives the response. */
let host: Record<string, unknown>;
const serve = (next: Raw) => (host['/api/ledger'] = next);

const settle = async () => {
	for (let i = 0; i < 12; i++) await vi.advanceTimersByTimeAsync(0);
	flushSync();
};
const q = <T extends HTMLElement>(id: string, within: ParentNode = document) =>
	within.querySelector<T>(`[data-testid="${id}"]`)!;
const has = (id: string, within?: ParentNode) => q(id, within) !== null;
const words = (el: Element | null | undefined) =>
	(el?.textContent ?? '').replace(/\s+/g, ' ').trim();
const list = (name: string) => q(`ledger-list-${name}`);
const linesOf = (name: string) => [
	...list(name).querySelectorAll<HTMLButtonElement>('[data-testid="ledger-line"]')
];
const idsOf = (name: string) => linesOf(name).map((b) => b.dataset.line);
const field = (line: Element, name: string) =>
	words(line.querySelector(`[data-field="${name}"]`)) || null;
const button = (id: string) =>
	[...document.querySelectorAll<HTMLButtonElement>('[data-testid="ledger-line"]')].find(
		(b) => b.dataset.line === id
	)!;
const region = (id: string) => document.getElementById(button(id).getAttribute('aria-controls')!)!;
const opened = () =>
	[...document.querySelectorAll<HTMLElement>('[aria-expanded="true"]')].map((b) => b.dataset.line);
const press = async (id: string) => {
	button(id).focus();
	button(id).click();
	await settle();
};
const click = async (id: string, within?: ParentNode) => {
	q(id, within).click();
	await settle();
};
const type = (id: string, text: string) => {
	const el = q<HTMLInputElement>(id);
	el.value = text;
	el.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
};
const change = (kind: ChangeKind, path = 'a.md') => {
	for (const l of events.listeners) l.change?.(path, kind);
};
const agent = (who: string) => {
	for (const l of events.listeners) l.agent?.(who);
};
/** Lets the changes gather, and the read they cause answer. */
const gathered = async () => {
	await vi.advanceTimersByTimeAsync(600);
	await settle();
};
const readAgain = async () => {
	change('thread');
	await gathered();
};
const reads = () => api.mock.calls.filter(([path]) => path === '/api/ledger').length;
const openInAddress = () => new URL(location.href).searchParams.getAll('open');
/** The ID of the line of thread's decision. */
const K = (thread: string) => `${thread}@${AT}`;

describe('the Ledger page (S-1141)', () => {
	let mounted: ReturnType<typeof mount> | undefined;
	const close = () => {
		if (mounted) unmount(mounted);
		mounted = undefined;
		document.body.innerHTML = '';
	};
	/** Mounts the page as the layout does for the project that is current. */
	const draw = async () => {
		close();
		mounted = mount(LedgerPage, { target: document.body });
		await settle();
	};
	const show = async (next: Raw, address = '/ledger') => {
		serve(next);
		stack = [address];
		arrive(address);
		await draw();
	};

	beforeEach(() => {
		vi.useFakeTimers();
		localStorage.clear();
		resetForTests();
		host = {
			'/api/board': { writable: true },
			'/api/settings': { here: true },
			'/api/host': { host_enabled: false }
		};
		api.mockImplementation(async (path: string) => {
			const got = host[path];
			return typeof got === 'function'
				? got()
				: answer(got ?? { error: 'no such' }, got ? 200 : 404);
		});
		goto.mockImplementation(async (to: string, opts: { replaceState?: boolean } = {}) => {
			await Promise.resolve();
			if (opts.replaceState) stack.pop();
			stack.push(to);
			arrive(to);
		});
	});
	afterEach(() => {
		close();
		api.mockReset();
		goto.mockReset();
		localStorage.clear();
		resetForTests();
		vi.useRealTimers();
	});

	describe('the lists', () => {
		it('stand in order, each with its heading and count', async () => {
			await show(
				ledger({
					needs_you: [waiting('TH-0001'), act('TH-0002')],
					decided: [decision('TH-0003')],
					done: []
				})
			);
			expect(words(q('ledger').querySelector('h1'))).toBe('Ledger');
			expect(document.title).toBe('Ledger · flaiover');
			expect([...document.querySelectorAll('section h2')].map(words)).toEqual([
				'Needs you 2',
				'Decided for you 1',
				'Done 0'
			]);
			const section = list('decided');
			expect(document.getElementById(section.getAttribute('aria-labelledby')!)?.tagName).toBe('H2');
		});

		it('say so in a sentence when they are empty, also all three', async () => {
			await show(ledger());
			expect(
				['needs_you', 'decided', 'done'].map((l) => words(q('ledger-empty', list(l))))
			).toEqual([
				'Nothing needs you.',
				'The delegate has decided nothing on work that is still open.',
				'No decision was finished or overruled in the last 30 days.'
			]);
			expect(has('ledger-line')).toBe(false);
			expect(has('ledger-to-take')).toBe(false);
		});

		it.each([
			[1, 'The delegate is still to take 1 thread.'],
			[3, 'The delegate is still to take 3 threads.']
		])('say under Needs you that the delegate is to take %i', async (to_take, said) => {
			await show(ledger({ to_take }));
			expect(words(q('ledger-to-take', list('needs_you')))).toBe(said);
		});

		it('name what flai could not read, with its times in local time', async () => {
			await show(ledger({ decided: null, done: 'x', problems: [`the preferences, at ${AT}`] }));
			expect(words(q('ledger-problems'))).toContain(`the preferences, at ${localTime(AT)}`);
			expect(words(q('ledger-problems'))).toContain('The list Done could not be read.');
		});
	});

	describe('a line', () => {
		it('that needs the operator has the reason in place of a verdict', async () => {
			await show(
				ledger({ needs_you: [waiting('TH-0001', { classes: ['protected_paths', 'spend'] })] })
			);
			const [line] = linesOf('needs_you');
			expect(field(line, 'verdict')).toBe(
				`The delegate did not decide it: late at ${localTime(AT)}`
			);
			expect(field(line, 'class')).toBe('Class: protected paths, spend');
			expect(field(line, 'about')).toBe('About TH-0001 in words');
			expect(field(line, 'when')).toBe(localTime('2027-01-02T09:00:00Z'));
		});

		it('of a decision has its verdict, class, what it is about, and when', async () => {
			await show(ledger({ decided: [decision('TH-0003')] }));
			const [line] = linesOf('decided');
			expect(['verdict', 'class', 'about', 'when', 'overruled'].map((f) => field(line, f))).toEqual(
				['Verdict of TH-0003', 'Class: code design', 'About TH-0003 in words', localTime(AT), null]
			);
		});

		it('says that a decision was overruled, and that a preference is one', async () => {
			const overrule = { at: AT, by: 'dana', answer: 'No.' };
			await show(
				ledger({ decided: [preference('P-03')], done: [decision('TH-0004', { overrule })] })
			);
			expect(field(linesOf('done')[0], 'overruled')).toBe('Overruled');
			const [line] = linesOf('decided');
			expect(['verdict', 'inferred', 'class', 'when'].map((f) => field(line, f))).toEqual([
				'Rule P-03',
				'Inferred preference',
				null,
				'2027-01-02'
			]);
		});

		it('draws when its verdict, class, and time are missing', async () => {
			await show(
				ledger({ decided: [decision('TH-0005', { verdict: '', classes: null, when: '' })] })
			);
			const [line] = linesOf('decided');
			expect(['verdict', 'class', 'when'].map((f) => field(line, f))).toEqual([
				'What was decided could not be read.',
				'No class named',
				'Time not known'
			]);
		});
	});

	describe('the mark', () => {
		const marked = () =>
			ledger({
				needs_you: [waiting('TH-0001'), act('TH-0002', { marks: UNBACKED })],
				decided: [
					decision('TH-0002', { marks: UNBACKED }),
					decision('TH-0003'),
					decision('TH-0006', {
						marks: [...UNBACKED, { kind: 'no_preference', words: 'no preference covers this' }]
					})
				],
				done: [decision('TH-0007')]
			});

		it('stands in words on the lines with nothing behind them, and on no other', async () => {
			await show(marked());
			const marks = Object.fromEntries(
				['needs_you', 'decided', 'done'].flatMap((l) =>
					linesOf(l).map((b) => [b.dataset.line, words(q('ledger-mark', b))])
				)
			);
			expect(marks).toEqual({
				'TH-0001': '',
				[`${K('TH-0002')}!act`]: 'Rests on no source',
				[K('TH-0002')]: 'Rests on no source',
				[K('TH-0003')]: '',
				[K('TH-0006')]: 'Rests on no source, no preference covers this',
				[K('TH-0007')]: ''
			});
		});

		it('has a switch with their number, which leaves just those and adds no history entry', async () => {
			await show(marked(), '/ledger?project=a');
			const toggle = q<HTMLInputElement>('ledger-unbacked');
			expect(words(toggle.closest('label'))).toBe(
				'Show only lines with no source or preference behind them (3)'
			);
			await click('ledger-unbacked');
			expect(idsOf('needs_you')).toEqual([`${K('TH-0002')}!act`]);
			expect(idsOf('decided')).toEqual([K('TH-0002'), K('TH-0006')]);
			expect(idsOf('done')).toEqual([]);
			expect(words(q('ledger-empty', list('done')))).toBe('No line here is marked.');
			expect(words(q('ledger-count', list('decided')))).toBe('2 of 3');
			expect(stack).toHaveLength(1);
			expect(new URL(location.href).search).toBe('?project=a&unbacked=1');
			await click('ledger-unbacked');
			expect(idsOf('decided')).toHaveLength(3);
			expect(new URL(location.href).search).toBe('?project=a');
		});

		it('is switched on by the address, and keeps a card with typed text shown', async () => {
			const over = { marks: UNBACKED };
			await show(
				ledger({ decided: [decision('TH-0002', over), decision('TH-0100')] }),
				'/ledger?unbacked=1'
			);
			expect(idsOf('decided')).toEqual([K('TH-0002')]);
			await click('ledger-unbacked');
			await press(K('TH-0100'));
			await click('ledger-overrule');
			type('ledger-answer', 'Another.');
			await settle();
			await click('ledger-unbacked');
			expect(idsOf('decided')).toEqual([K('TH-0002'), K('TH-0100')]);
		});
	});

	describe('opening', () => {
		const two = () =>
			ledger({
				needs_you: [act('TH-0002')],
				decided: [decision('TH-0002'), decision('TH-0003'), preference('P-03')]
			});

		it('a line opens its card under it, several can be open, and the back button closes them', async () => {
			await show(two(), '/ledger?project=a');
			expect(opened()).toEqual([]);
			expect(region(K('TH-0003')).hidden).toBe(true);
			await press(K('TH-0003'));
			expect(region(K('TH-0003')).hidden).toBe(false);
			expect(q('ledger-card', region(K('TH-0003'))).dataset.line).toBe(K('TH-0003'));
			await press('P-03');
			expect(q('ledger-preference', region('P-03')).dataset.preference).toBe('P-03');
			expect(opened()).toEqual([K('TH-0003'), 'P-03']);
			expect(openInAddress()).toEqual([K('TH-0003'), 'P-03']);
			expect(new URL(location.href).searchParams.get('project')).toBe('a');
			expect(document.activeElement).toBe(button('P-03'));
			await back();
			expect(opened()).toEqual([K('TH-0003')]);
			await back();
			expect(opened()).toEqual([]);
			expect(has('ledger-card')).toBe(false);
		});

		it('pressed again, a line closes, which the back button undoes', async () => {
			await show(two());
			await press('P-03');
			await press('P-03');
			expect(opened()).toEqual([]);
			expect(openInAddress()).toEqual([]);
			await back();
			expect(opened()).toEqual(['P-03']);
		});

		it('gives each of two lines pressed at once its history entry', async () => {
			await show(two());
			button(K('TH-0003')).click();
			button('P-03').click();
			await settle();
			expect(opened()).toEqual([K('TH-0003'), 'P-03']);
			expect(stack).toHaveLength(3);
			await back();
			expect(opened()).toEqual([K('TH-0003')]);
		});

		it('follows the address on load, and ignores what it does not know', async () => {
			const q1 = new URLSearchParams([
				['open', K('TH-0003')],
				['open', 'TH-9999']
			]);
			await show(two(), `/ledger?${q1}`);
			expect(opened()).toEqual([K('TH-0003')]);
			await press('P-03');
			expect(openInAddress()).toEqual([K('TH-0003'), 'P-03']);
		});

		it('tells an act from the decision that left it', async () => {
			await show(two());
			await press(`${K('TH-0002')}!act`);
			expect(opened()).toEqual([`${K('TH-0002')}!act`]);
		});

		it("opens the decision for an act's address once the act is done", async () => {
			const address = `/ledger?${new URLSearchParams({ open: `${K('TH-0002')}!act` })}`;
			await show(ledger({ done: [decision('TH-0002')] }), address);
			expect(opened()).toEqual([K('TH-0002')]);
			expect(openInAddress()).toEqual([K('TH-0002')]);
			expect(stack).toHaveLength(1);
		});

		it('offers no overrule while the dashboard cannot write, and asks again whether it can', async () => {
			host['/api/board'] = () => answer({ error: 'no flai' }, 503);
			await show(two());
			await press(K('TH-0003'));
			expect(has('ledger-overrule')).toBe(false);
			host['/api/board'] = { writable: true };
			await readAgain();
			expect(has('ledger-overrule')).toBe(true);
		});
	});

	describe('following changes', () => {
		it.each<[string, () => void]>([
			['a thread', () => change('thread')],
			['an item', () => change('item')],
			['a document', () => change('document')],
			['a run of the delegate', () => agent('delegate')],
			['the events back after they were away', () => agent('')]
		])('reads again on %s', async (_, happens) => {
			await show(ledger());
			expect(reads()).toBe(1);
			serve(ledger({ decided: [decision('TH-0003')] }));
			happens();
			await gathered();
			expect(reads()).toBe(2);
			expect(idsOf('decided')).toEqual([K('TH-0003')]);
		});

		it('reads once for changes that arrive together, and not for what it does not show', async () => {
			await show(ledger());
			change('adr');
			change('narrative');
			agent('S-0004');
			await gathered();
			expect(reads()).toBe(1);
			change('thread');
			change('item');
			agent('delegate');
			change('document');
			await gathered();
			expect(reads()).toBe(2);
		});

		it('reads every five minutes, and no more once it is left', async () => {
			await show(ledger());
			await vi.advanceTimersByTimeAsync(5 * 60_000 - 1000);
			expect(reads()).toBe(1);
			await vi.advanceTimersByTimeAsync(1000);
			expect(reads()).toBe(2);
			change('thread');
			close();
			await vi.advanceTimersByTimeAsync(10 * 60_000);
			expect(reads()).toBe(2);
			expect(events.listeners).toEqual([]);
		});

		it('drops an answer that arrives after a newer one', async () => {
			await show(ledger());
			const ends: ((got: unknown) => void)[] = [];
			host['/api/ledger'] = () => new Promise((r) => ends.push(r));
			await readAgain();
			await readAgain();
			ends[1](answer(ledger({ decided: [decision('TH-0003')] })));
			await settle();
			ends[0](answer(ledger({ decided: [decision('TH-0008')] })));
			await settle();
			expect(idsOf('decided')).toEqual([K('TH-0003')]);
		});

		it('keeps an open card open when its line moves, and the focus in it', async () => {
			await show(ledger({ decided: [decision('TH-0003'), decision('TH-0008')] }));
			await press(K('TH-0003'));
			serve(ledger({ decided: [decision('TH-0008')], done: [decision('TH-0003')] }));
			await readAgain();
			expect(idsOf('done')).toEqual([K('TH-0003')]);
			expect(opened()).toEqual([K('TH-0003')]);
			expect(document.activeElement).toBe(button(K('TH-0003')));
			expect(has('ledger-left')).toBe(false);
		});

		it('opens the decision in place of an act that was done, without a history entry', async () => {
			await show(ledger({ needs_you: [act('TH-0002')], decided: [decision('TH-0002')] }));
			await press(`${K('TH-0002')}!act`);
			serve(ledger({ decided: [decision('TH-0002')] }));
			await readAgain();
			expect(opened()).toEqual([K('TH-0002')]);
			expect(openInAddress()).toEqual([K('TH-0002')]);
			expect(stack).toHaveLength(2);
		});

		it('opens the decision made since on an open thread, and not an earlier one', async () => {
			const earlier = { decision: '2027-01-01T08:00:00Z' };
			await show(ledger({ needs_you: [waiting('TH-0001')] }));
			await press('TH-0001');
			serve(ledger({ decided: [decision('TH-0001'), decision('TH-0001', earlier)] }));
			await readAgain();
			expect(opened()).toEqual([K('TH-0001')]);

			await show(ledger({ needs_you: [waiting('TH-0010')] }));
			await press('TH-0010');
			serve(ledger({ decided: [decision('TH-0010', earlier)] }));
			await readAgain();
			expect(opened()).toEqual([]);
		});

		it('drops an open line that left and holds nothing', async () => {
			await show(ledger({ decided: [decision('TH-0003')] }));
			await press(K('TH-0003'));
			serve(ledger());
			await readAgain();
			expect(has('ledger-line')).toBe(false);
		});
	});

	describe('what was typed', () => {
		// a thread of its own for each test, as the card keeps an overrule by thread and decision
		const typed = async (thread: string) => {
			await show(ledger({ decided: [decision('TH-0003'), decision(thread), decision('TH-0008')] }));
			await press(K(thread));
			await click('ledger-overrule');
			type('ledger-answer', 'Another way.');
			await settle();
		};
		const value = () => q<HTMLTextAreaElement>('ledger-answer').value;

		it('is there after the page read again, in the same field', async () => {
			await typed('TH-0101');
			const was = q('ledger-answer');
			serve(ledger({ decided: [decision('TH-0009'), decision('TH-0101')] }));
			await readAgain();
			expect(q('ledger-answer')).toBe(was);
			expect(value()).toBe('Another way.');
		});

		it('is there after its line moved to Done, with the focus', async () => {
			await typed('TH-0102');
			q('ledger-answer').focus();
			serve(ledger({ done: [decision('TH-0102')] }));
			await readAgain();
			expect(list('done').contains(q('ledger-answer'))).toBe(true);
			expect(value()).toBe('Another way.');
			expect(document.activeElement).toBe(q('ledger-answer'));
		});

		it('keeps a line that left, in its place, which says so, until the operator is done', async () => {
			await typed('TH-0103');
			const was = q('ledger-answer');
			serve(ledger({ decided: [decision('TH-0003'), decision('TH-0008')] }));
			await readAgain();
			expect(idsOf('decided')).toEqual([K('TH-0003'), K('TH-0103'), K('TH-0008')]);
			expect(q('ledger-answer')).toBe(was);
			expect(value()).toBe('Another way.');
			expect(words(q('ledger-left'))).toContain('This line is no longer in the ledger.');
			expect(field(button(K('TH-0103')), 'left')).toBe('No longer in the ledger');
			expect(words(q('ledger-count', list('decided')))).toBe('2');
			// closed, it still holds the text
			await press(K('TH-0103'));
			await readAgain();
			await press(K('TH-0103'));
			expect(value()).toBe('Another way.');
			await click('ledger-discard');
			await press(K('TH-0103'));
			expect(idsOf('decided')).toEqual([K('TH-0003'), K('TH-0008')]);
		});

		it('is there once an act it was typed on is done', async () => {
			await show(ledger({ needs_you: [act('TH-0104')], decided: [decision('TH-0104')] }));
			await press(`${K('TH-0104')}!act`);
			await click('ledger-overrule');
			type('ledger-answer', 'Another way.');
			await settle();
			serve(ledger({ decided: [decision('TH-0104')] }));
			await readAgain();
			expect(value()).toBe('Another way.');
			serve(ledger());
			await readAgain();
			expect(value()).toBe('Another way.');
			expect(has('ledger-left')).toBe(true);
		});

		it('holds back a reload of the page while a card says what it did', async () => {
			host['/api/preferences/P-07/strike'] = { id: 'P-07', struck: true, warnings: [] };
			await show(ledger({ decided: [preference('P-07')] }));
			await press('P-07');
			expect(reloadHeld()).toBe(false);
			q('ledger-preference').querySelector('button')!.click();
			await settle();
			q('preference-ask').querySelector<HTMLElement>('[type="submit"]')!.click();
			await settle();
			expect(reloadHeld()).toBe(true);
			await press('P-07');
			expect(reloadHeld()).toBe(false);
		});
	});

	describe('after the operator acted', () => {
		it('an overrule is read at once, and its outcome stays in the card where the line went', async () => {
			host['/api/threads/TH-0201/overrule'] = { thread: 'TH-0201', next: [], warnings: [] };
			await show(ledger({ decided: [decision('TH-0201')] }));
			await press(K('TH-0201'));
			await click('ledger-overrule');
			type('ledger-answer', 'No.');
			const overrule = { at: AT, by: 'dana', answer: 'No.' };
			serve(ledger({ done: [decision('TH-0201', { overrule, overrulable: false })] }));
			await click('ledger-submit');
			expect(reads()).toBe(2);
			expect(opened()).toEqual([K('TH-0201')]);
			expect(words(q('ledger-done', list('done')))).toContain('You overruled this decision.');
		});

		it('an overrule whose line left the ledger says what it did until it is closed', async () => {
			host['/api/threads/TH-0202/overrule'] = { thread: 'TH-0202', next: [], warnings: [] };
			await show(ledger({ decided: [decision('TH-0202')] }));
			await press(K('TH-0202'));
			await click('ledger-overrule');
			type('ledger-answer', 'No.');
			serve(ledger());
			await click('ledger-submit');
			await readAgain();
			expect(words(q('ledger-done'))).toContain('You overruled this decision.');
			expect(words(q('ledger-left'))).toContain('until you close it');
			await back();
			expect(has('ledger-line')).toBe(false);
		});

		const strike = async (id: string) => {
			await show(ledger({ decided: [preference(id), decision('TH-0003')] }));
			await press(id);
			q('ledger-preference').querySelector('button')!.click();
			await settle();
			type('preference-reason', 'No longer so.');
			await settle();
			serve(ledger({ decided: [decision('TH-0003')] }));
			q('preference-ask').querySelector<HTMLElement>('[type="submit"]')!.click();
			await settle();
		};

		it('a struck preference stays, with what the strike did, until it is closed', async () => {
			host['/api/preferences/P-08/strike'] = {
				id: 'P-08',
				struck: true,
				commit_error: 'staged changes',
				warnings: []
			};
			await strike('P-08');
			expect(reads()).toBe(2);
			await readAgain();
			expect(idsOf('decided')).toEqual(['P-08', K('TH-0003')]);
			expect(words(q('preference-struck'))).toContain('P-08 is struck.');
			expect(words(q('preference-struck'))).toContain('not committed: staged changes');
			await press('P-08');
			expect(idsOf('decided')).toEqual([K('TH-0003')]);
		});

		it('a preference that leaves before the strike answers stays for the answer', async () => {
			let end!: (got: unknown) => void;
			host['/api/preferences/P-09/strike'] = () => new Promise((r) => (end = r));
			await strike('P-09');
			await readAgain();
			expect(has('preference-ask')).toBe(true);
			end(answer({ id: 'P-09', struck: true, warnings: [] }));
			await settle();
			await readAgain();
			expect(words(q('preference-struck'))).toContain('P-09 is struck.');
		});

		it('a refused strike keeps the line and the reason', async () => {
			host['/api/preferences/P-10/strike'] = () => answer({ error: 'P-10 is struck already' }, 409);
			await strike('P-10');
			await readAgain();
			expect(words(q('preference-refusal'))).toContain('P-10 is struck already');
			expect(q<HTMLInputElement>('preference-reason').value).toBe('No longer so.');
		});
	});

	describe('the delegate', () => {
		const all = { needs_you: [waiting('TH-0001')], done: [decision('TH-0003')] };

		it('on, has no notice', async () => {
			await show(ledger(all));
			expect(has('ledger-delegate-off') || has('ledger-delegate-unknown')).toBe(false);
		});

		it('off, has the notice with Turn on above the lists, and reads again after it', async () => {
			await show(ledger({ ...all, delegate: 'off' }));
			const notice = q('ledger-delegate-off');
			expect(words(notice)).toContain('The delegate host action is off for this project.');
			expect(
				notice.compareDocumentPosition(list('needs_you')) & Node.DOCUMENT_POSITION_FOLLOWING
			).toBeTruthy();
			expect(idsOf('needs_you')).toEqual(['TH-0001']);
			expect(idsOf('done')).toEqual([K('TH-0003')]);
			host['/api/actions'] = { ok: true };
			serve(ledger(all));
			expect(words(q('action-button', notice))).toBe('Turn on delegate');
			await click('action-button', notice);
			const [, sent] = api.mock.calls.find(([path]) => path === '/api/actions')!;
			expect(JSON.parse(sent.body).params).toEqual({ action: 'delegate', on: true });
			expect(reads()).toBe(2);
			// the count in the rail follows at once too
			expect(api.mock.calls.filter(([path]) => path === '/api/ledger?count=1')).toHaveLength(1);
			expect(has('ledger-delegate-off')).toBe(false);
		});

		it('not known, says that flai cannot tell', async () => {
			await show(ledger({ ...all, delegate: 'unknown' }));
			expect(words(q('ledger-delegate-unknown'))).toContain(
				'flai cannot tell whether the delegate is on.'
			);
			expect(idsOf('needs_you')).toEqual(['TH-0001']);
		});
	});

	describe('a read that fails', () => {
		it('on load says why, with no list, until flai is back', async () => {
			host['/api/ledger'] = () => answer({ error: 'no flai is connected' }, 503);
			await show(ledger());
			host['/api/ledger'] = () => answer({ error: 'no flai is connected' }, 503);
			await draw();
			expect(words(q('ledger-error'))).toContain('Could not read the ledger: no flai is connected');
			expect(words(q('ledger-error'))).not.toContain('may be old');
			expect(document.querySelector('section')).toBeNull();
			serve(ledger());
			await click('ledger-read-again');
			expect(has('ledger-error')).toBe(false);
			expect(document.querySelectorAll('section')).toHaveLength(3);
		});

		it.each([
			['a refusal', async () => answer({ error: 'flai did not answer in time' }, 504)],
			['no answer', () => Promise.reject(new Error('flai did not answer in time'))]
		])(
			'later, by %s, keeps the lists and the open card, and says they may be old',
			async (_, got) => {
				await show(ledger({ decided: [decision('TH-0003')] }));
				await press(K('TH-0003'));
				host['/api/ledger'] = got;
				await readAgain();
				expect(words(q('ledger-error'))).toContain(
					'Could not read the ledger again: flai did not answer in time'
				);
				expect(words(q('ledger-error'))).toContain(
					`The lists below, read on ${localTime('2027-01-02T12:00:00Z')}, may be old.`
				);
				expect(opened()).toEqual([K('TH-0003')]);
			}
		);

		it('for a flai too old has the upgrade notice and no list', async () => {
			const needs_flai = { what: 'show the ledger of decisions', release: '1.144.0' };
			await show(ledger());
			host['/api/ledger'] = () => answer({ error: 'too old', needs_flai }, 501);
			await draw();
			expect(words(q('ledger-too-old'))).toContain('show the ledger of decisions');
			expect(words(q('ledger-too-old'))).toContain('1.144.0');
			expect(has('ledger-error')).toBe(false);
			expect(document.querySelector('section')).toBeNull();
		});
	});

	describe('a switch to another project', () => {
		/** What the switcher and the layout do: the address is rewritten, and the page mounted anew. */
		const pick = async (key: string) => {
			projectState.pick(key);
			stack[stack.length - 1] = location.href;
			await draw();
		};

		it('shows none of the former lines, opens none, and drops a late answer', async () => {
			projectState.current = 'a';
			await show(
				ledger({ decided: [preference('P-03'), decision('TH-0003')] }),
				'/ledger?project=a'
			);
			await press('P-03');
			let end!: (got: unknown) => void;
			host['/api/ledger'] = () => new Promise((r) => (end = r));
			await readAgain();
			host['/api/ledger'] = ledger({ decided: [preference('P-03')] });
			await pick('b');
			end(answer(ledger({ decided: [decision('TH-0003')] })));
			await settle();
			expect(idsOf('decided')).toEqual(['P-03']);
			expect(opened()).toEqual([]);
			expect(new URL(location.href).search).toBe('?project=b');
		});

		it('opens what an address of that project names', async () => {
			projectState.current = 'a';
			await show(ledger({ decided: [preference('P-03')] }), '/ledger?project=a&open=P-03');
			expect(opened()).toEqual(['P-03']);
			close();
			projectState.current = 'b';
			await show(ledger({ decided: [preference('P-03')] }), '/ledger?project=b&open=P-03');
			expect(opened()).toEqual(['P-03']);
		});
	});
});
