// S-1141 (ADR-0433 § 9 and 10): a preference the delegate inferred opens to its rule, when it applies,
// its day, and the threads it came from, and the operator strikes it there. The question is asked
// once more in place; a failure keeps the reason typed and says whether the rule may have been struck.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { readLedger, type LedgerLine } from '$lib/ledger';
import { projectState, resetForTests } from '$lib/project.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

import LedgerPreference from './LedgerPreference.svelte';

const entry = {
	id: 'P-03',
	rule: 'Add no dependency for one function.',
	applies: 'An option would add a dependency.',
	since: '2027-01-02',
	threads: ['TH-0012', 'TH-0015']
};
const card = { options: [], missing: [] };
/** The line as the page has it, from what flai and the route answer. */
const lineOf = (over: object = {}, rest: object = {}): LedgerLine =>
	readLedger({
		decided: [
			{
				kind: 'preference',
				verdict: entry.rule,
				about: 'Which library',
				when: entry.since,
				thread: 'TH-0012',
				title: 'Which library',
				href: '/items/S-0009?thread=TH-0012',
				preference: { ...entry, ...over },
				card,
				...rest
			}
		]
	}).decided[0];

const answer = (body: unknown, status = 200, statusText = '') => ({
	ok: status < 400,
	status,
	statusText,
	json: async () => body
});
const struck = { id: 'P-03', struck: true, committed: true, commit: '3f2a1b9', warnings: [] };

const q = <T extends HTMLElement>(id: string) => document.querySelector<T>(`[data-testid="${id}"]`);
const words = (id: string) => q(id)?.textContent?.replace(/\s+/g, ' ').trim();
const button = (label: string) =>
	[...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === label);
const press = async (label: string) => {
	button(label)!.click();
	await settle();
};
const settle = async () => {
	for (let i = 0; i < 8; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const field = () => q<HTMLInputElement>('preference-reason');
const give = (reason: string) => {
	field()!.value = reason;
	field()!.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
};
const sent = () =>
	api.mock.calls
		.filter(([, init]) => init?.method === 'POST')
		.map(([path, init]) => [path, JSON.parse(init.body)]);
const links = (id: string) =>
	[...q(id)!.querySelectorAll('a')].map((a) => [a.textContent, a.getAttribute('href')]);

describe('LedgerPreference (S-1141)', () => {
	let mounted: ReturnType<typeof mount>[] = [];
	const onchanged = vi.fn();
	const onediting = vi.fn();
	beforeEach(() => {
		localStorage.clear();
		resetForTests();
	});
	afterEach(() => {
		close();
		for (const f of [api, onchanged, onediting]) f.mockReset();
		localStorage.clear();
		resetForTests();
	});
	const close = () => {
		for (const c of mounted) unmount(c);
		mounted = [];
		document.body.innerHTML = '';
	};
	const show = (line = lineOf(), writable = true) => {
		mounted.push(
			mount(LedgerPreference, {
				target: document.body,
				props: { line, writable, onchanged, onediting }
			})
		);
		flushSync();
	};

	describe('what it shows', () => {
		it('shows the rule, when it applies, its day, and a link to each thread', () => {
			show();
			expect(q('ledger-preference')!.textContent).toContain('The delegate inferred this rule');
			expect(words('preference-rule')).toBe(entry.rule);
			expect(words('preference-applies')).toBe(entry.applies);
			expect(words('preference-since')).toBe('2027-01-02');
			expect(links('preference-threads')).toEqual([
				['TH-0012', '/items/S-0009?thread=TH-0012'],
				['TH-0015', '/threads?thread=TH-0015']
			]);
			expect(words('preference-threads')).toContain('TH-0012 Which library');
		});

		it("links the preference's entry in the record, in the document viewer", () => {
			show();
			expect(links('preference-record')).toEqual([
				['P-03 in operator-preferences.md', '/docs/design/system/operator-preferences.md#p-03']
			]);
		});

		it('names the project in every link', () => {
			projectState.current = 'harbour';
			show();
			const hrefs = [...document.querySelectorAll('a')].map((a) => a.getAttribute('href')!);
			expect(hrefs).toHaveLength(3);
			for (const href of hrefs)
				expect(new URL(href, 'http://x').searchParams.get('project')).toBe('harbour');
		});

		it('shows the question it came from', () => {
			const question = { at: '2027-01-02T09:00:00Z', author: 'agent-S-0009', text: 'Which *one*?' };
			show(lineOf({}, { card: { ...card, question } }));
			expect(words('preference-question')).toBe('The question it came from Which one?');
			expect(q('preference-question')!.querySelector('em')).not.toBeNull();
		});

		it('shows the answer the rule was inferred from, as markdown', () => {
			const overrule = { at: '2027-01-02T10:00:00Z', by: 'dana', answer: 'Use **the library**.' };
			show(lineOf({}, { card: { ...card, overrule } }));
			expect(words('preference-answer')).toContain('by dana');
			expect(q('preference-answer')!.querySelector('strong')!.textContent).toBe('the library');
		});

		it('draws one with no day, no rule, and no thread, and says what the record lacks', () => {
			show(lineOf({ since: '', rule: '', applies: '', threads: [] }, { href: null }));
			for (const id of ['rule', 'applies', 'since', 'threads'])
				expect(words(`preference-${id}`)).toBe('The record does not say.');
			expect(button('Strike P-03…')).toBeDefined();
		});

		it('links the first thread to the threads page when the line has no link', () => {
			show(lineOf({}, { href: null }));
			expect(links('preference-threads')[0]).toEqual(['TH-0012', '/threads?thread=TH-0012']);
		});

		it('says what flai could not read', () => {
			const missing = ['the thread it came from, TH-0012, is no longer there'];
			show(lineOf({}, { card: { ...card, missing } }));
			expect(words('preference-missing')).toContain(missing[0]);
		});

		it('draws nothing for a line that has no preference', () => {
			show(lineOf({}, { preference: null }));
			expect(q('ledger-preference')).toBeNull();
		});

		it('has no button where the dashboard cannot write, also with a reason kept', async () => {
			show(lineOf(), false);
			expect(document.querySelector('button')).toBeNull();
			close();
			show();
			await press('Strike P-03…');
			give('No longer so.');
			close();
			show(lineOf(), false);
			expect(document.querySelector('button, form')).toBeNull();
			expect(onediting).toHaveBeenLastCalledWith(false);
		});
	});

	describe('striking', () => {
		it('asks once more and says what a strike does before anything is sent', async () => {
			show();
			await press('Strike P-03…');
			const asked = words('preference-ask')!;
			expect(asked).toContain('Strike P-03?');
			expect(asked).toContain("The rule stops applying at the delegate's next run.");
			expect(asked).toContain('Its number stays taken.');
			expect(asked).toContain('Decisions already made stand.');
			expect(api).not.toHaveBeenCalled();
		});

		it.each([
			['with the reason given', ' That was for one story. ', { reason: 'That was for one story.' }],
			['with none', '', {}],
			['with none when it is blank', '   ', {}]
		])('strikes %s, says so, and has the page read again', async (_, reason, body) => {
			api.mockResolvedValue(answer(struck));
			show();
			await press('Strike P-03…');
			give(reason);
			await press('Strike P-03');
			expect(sent()).toEqual([['/api/preferences/P-03/strike', body]]);
			expect(q('preference-struck')!.getAttribute('role')).toBe('status');
			expect(words('preference-struck')).toContain('P-03 is struck.');
			expect(onchanged).toHaveBeenCalledOnce();
			expect(document.querySelector('button, form')).toBeNull();
			expect(localStorage.length).toBe(0);
		});

		it('says that the record is not committed, once, and any other warning', async () => {
			const why = 'the main checkout has staged changes';
			const warnings = [`not committed: ${why}`, 'the lock was old'];
			api.mockResolvedValue(
				answer({ ...struck, committed: false, commit_error: why, warnings }, 200)
			);
			show();
			await press('Strike P-03…');
			await press('Strike P-03');
			expect([...q('preference-struck')!.querySelectorAll('p')].slice(1)).toHaveLength(2);
			expect(words('preference-struck')).toContain(`changed but not committed: ${why}`);
			expect(words('preference-struck')).toContain('the lock was old');
		});

		it('sends nothing when the question is cancelled, and forgets the reason', async () => {
			show();
			await press('Strike P-03…');
			give('No longer so.');
			await press('Cancel');
			expect(api).not.toHaveBeenCalled();
			expect(onchanged).not.toHaveBeenCalled();
			expect(q('preference-ask')).toBeNull();
			expect(localStorage.length).toBe(0);
			await press('Strike P-03…');
			expect(field()!.value).toBe('');
		});

		it('sends one request however often it is pressed, and cannot be cancelled meanwhile', async () => {
			let end!: (got: unknown) => void;
			api.mockReturnValue(new Promise((r) => (end = r)));
			show();
			await press('Strike P-03…');
			await press('Strike P-03');
			await press('Striking…');
			await press('Cancel');
			expect(sent()).toHaveLength(1);
			expect(button('Striking…')!.getAttribute('aria-disabled')).toBe('true');
			expect(field()!.readOnly).toBe(true);
			end(answer(struck));
			await settle();
			expect(sent()).toHaveLength(1);
			expect(onchanged).toHaveBeenCalledOnce();
		});
	});

	describe('a strike that fails', () => {
		const fail = async (got: () => Promise<unknown>) => {
			api.mockImplementation((path: string) =>
				path.endsWith('/strike') ? got() : Promise.resolve(answer({ host_enabled: false }))
			);
			show();
			await press('Strike P-03…');
			give('No longer so.');
			await press('Strike P-03');
			expect(field()!.value).toBe('No longer so.');
			expect(onchanged).not.toHaveBeenCalled();
			expect(q('preference-struck')).toBeNull();
		};
		const error = (status: number, said: string) => async () => answer({ error: said }, status);

		it.each([
			[400, 'P-03 was struck already, on 2027-01-02 by dana'],
			[503, 'no host flai is connected']
		])("announces flai's words and that nothing changed: %i", async (status, said) => {
			await fail(error(status, said));
			expect(q('preference-refusal')!.getAttribute('role')).toBe('alert');
			expect(words('preference-refusal')).toBe(
				`${said} Nothing was changed. Your reason is still here.`
			);
		});

		it.each([
			['the answer was lost', error(502, 'the host flai went away before it answered')],
			['no answer came in time', error(504, 'the host flai did not answer in time')],
			['the connection was lost', () => Promise.reject(new TypeError('Failed to fetch'))]
		])('says that it may have been struck, and links the record: %s', async (_, got) => {
			await fail(got);
			expect(words('preference-refusal')).toContain('P-03 may have been struck all the same');
			expect(words('preference-refusal')).not.toContain('Nothing was changed');
			expect(links('preference-refusal')).toEqual([
				['the record', '/docs/design/system/operator-preferences.md#p-03']
			]);
		});

		it('says the status when an answer has no words', async () => {
			await fail(async () => answer(null, 403));
			expect(words('preference-refusal')).toContain('HTTP 403');
		});

		it('offers the upgrade when the flai on the host is too old', async () => {
			await fail(error(501, 'method not found: preference.strike'));
			expect(words('upgrade-need')).toBe(
				'This flai cannot strike a preference from the dashboard yet.'
			);
			expect(q('preference-refusal')).toBeNull();
		});

		it('is there when the line was closed while the strike ran, which opening it again shows', async () => {
			let answered = (_: unknown) => {};
			api.mockReturnValue(new Promise((r) => (answered = r)));
			show();
			await press('Strike P-03…');
			await press('Strike P-03');
			close();
			show();
			expect(button('Striking…')).toBeDefined();
			await press('Striking…');
			expect(sent()).toHaveLength(1);
			close();
			answered(answer({ error: 'the record cannot be written' }, 400));
			await settle();
			show();
			expect(words('preference-refusal')).toContain('the record cannot be written');
		});

		it('strikes when tried again, and the failure is gone', async () => {
			await fail(error(503, 'no host flai is connected'));
			api.mockResolvedValue(answer(struck));
			await press('Strike P-03');
			expect(q('preference-refusal')).toBeNull();
			expect(words('preference-struck')).toContain('P-03 is struck.');
			expect(sent().map(([, body]) => body)).toEqual([
				{ reason: 'No longer so.' },
				{ reason: 'No longer so.' }
			]);
		});
	});

	describe('the reason typed', () => {
		it('is there after the component is drawn again, for that preference alone', async () => {
			show();
			await press('Strike P-03…');
			give('No longer so.');
			close();
			show();
			expect(field()!.value).toBe('No longer so.');
			close();
			show(lineOf({ id: 'P-04' }));
			expect(field()).toBeNull();
		});

		it('is forgotten for the project it was sent in, when another was picked meanwhile', async () => {
			let answered = (_: unknown) => {};
			api.mockReturnValue(new Promise((r) => (answered = r)));
			projectState.current = 'quay';
			localStorage.setItem('flaiover-draft:fleet:strike:P-03', 'kept');
			show();
			await press('Strike P-03…');
			give('No longer so.');
			await press('Strike P-03');
			projectState.current = 'fleet';
			answered(answer(struck));
			await settle();
			expect(Object.keys(localStorage)).toEqual(['flaiover-draft:fleet:strike:P-03']);
		});

		it('is told to the page while it is typed and not sent', async () => {
			api.mockResolvedValue(answer(struck));
			show();
			expect(onediting.mock.calls).toEqual([[false]]);
			await press('Strike P-03…');
			give('No');
			give('No longer so.');
			expect(onediting.mock.calls).toEqual([[false], [true]]);
			close();
			onediting.mockClear();
			show();
			expect(onediting.mock.calls).toEqual([[true]]);
			await press('Strike P-03');
			expect(onediting).toHaveBeenLastCalledWith(false);
		});
	});

	describe('with the keyboard', () => {
		it('moves the focus to the question, back to the button, and to the outcome', async () => {
			api.mockResolvedValue(answer(struck));
			show();
			await press('Strike P-03…');
			expect(document.activeElement).toBe(field());
			await press('Cancel');
			expect(document.activeElement).toBe(button('Strike P-03…'));
			await press('Strike P-03…');
			// Enter in the field submits the form
			field()!.form!.requestSubmit();
			await settle();
			expect(sent()).toHaveLength(1);
			expect(document.activeElement).toBe(q('preference-struck'));
		});

		it('labels the field and the question, each ID once with two on the page', async () => {
			show();
			show(lineOf({ id: 'P-04' }));
			await press('Strike P-03…');
			await press('Strike P-04…');
			const ids = [...document.querySelectorAll('[id]')].map((e) => e.id);
			expect(ids).toHaveLength(4);
			expect(new Set(ids).size).toBe(4);
			const names = [...document.querySelectorAll('form')].map(
				(f) => document.getElementById(f.getAttribute('aria-labelledby')!)!.textContent
			);
			expect(names).toEqual(['Strike P-03?', 'Strike P-04?']);
			expect(field()!.labels![0].textContent).toContain('Reason, optional');
		});
	});
});
