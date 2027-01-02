// S-1141: the Ledger page, /ledger, in Chromium, as the operator walks it (ADR-0433 § 10). The
// page's requests are answered in the browser by a fake host that keeps each project's ledger and
// what the page wrote, as assistant.e2e.ts's does, and the project's live events come from a fake
// /api/events socket. A ledger is written here as flai's ledger.get answers it, and read into the
// route's answer with the route's own reader. The walk: the count in the rail, the lines with no
// source or preference, a card and what its overrule would do, an overrule, one that flai refuses, a
// strike, and a line that arrives. Then, each alone: a socket that drops while a line arrives, the
// open lines in the address, what was typed after a reload, a switch of project, the delegate off,
// and a phone's width. Nothing waits for a fixed time: each step waits for what it should lead to.
import {
	expect,
	test,
	type BrowserContext,
	type Locator,
	type Page,
	type Route,
	type WebSocketRoute
} from '@playwright/test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fakeBoard } from '../src/lib/board.fixture';
import { countOf, readLedger } from '../src/lib/ledger';

// what playwright.config.ts made for the run and gave the server
const dir = process.env.FLAIOVER_E2E_DIR ?? '';
const token = () => readFileSync(join(dir, 'token'), 'utf8').trim();

const FLEET = 'e2e-fleet';
const QUAY = 'e2e-quay';
type List = 'needs_you' | 'decided' | 'done';
type Raw = Record<string, unknown> & { thread: string; decision?: string };
type Lists = Record<List, Raw[]>;

// The story every thread of the fleet is on, and its decisions, each named by its thread and time.
const STORY = {
	id: 'S-0004',
	type: 'story',
	title: 'The harbour master sees free berths',
	state: 'in-progress',
	standing: 'open'
};
const QUEUE_AT = '2027-01-02T09:30:00Z';
const QUEUE = `TH-0207@${QUEUE_AT}`;
const AGAIN_AT = '2027-01-02T10:15:00Z';
const AGAIN = `TH-0207@${AGAIN_AT}`;
const NOTICE_AT = '2027-01-02T08:10:00Z';
const NOTICE = `TH-0204@${NOTICE_AT}`;
const DOMAIN = 'TH-0205@2027-01-01T16:00:00Z!act';
const RULE = 'Add no dependency for one function.';
const ON_THREAD = 'The overrule is written on TH-0204, which it opens again.';
const CANNOT_UNDO =
	'flai cannot undo what was done outside the repository on this decision, such as a message sent or a package published.';
const REFUSED = `the decision of ${QUEUE_AT} is no longer the newest on TH-0207: the delegate decided again at ${AGAIN_AT}, so read that decision and overrule it`;

const on = (thread: string, title: string) => ({
	thread,
	title,
	about: `${title}, on ${STORY.title}`,
	anchor: { path: 'wip/kanban/stories/S-0004-berths.md', item: STORY.id },
	item: STORY
});
const blank = { question: null, options: [], source: null, built: null, effects: null };

/** A thread that awaits the operator, for the reason in words. */
const asks = (thread: string, title: string, when: string, kind: string, words: string): Raw => ({
	...on(thread, title),
	kind: 'thread',
	verdict: '',
	classes: ['outside'],
	when,
	marks: [],
	why: { kind, words, ...(kind === 'class_off' ? { classes: ['outside'] } : {}) },
	question: `${title}?`,
	overrulable: false,
	card: {
		...blank,
		question: { at: when, author: 'agent-S-0004', text: `${title}?` },
		missing: []
	}
});

/** A decision of the delegate's that stands, resting on a source, with more laid over its card. */
const decides = (thread: string, title: string, at: string, verdict: string, card = {}): Raw => ({
	...on(thread, title),
	kind: 'decision',
	verdict,
	classes: ['code_design'],
	when: at,
	decision: at,
	marks: [],
	overrulable: true,
	card: {
		question: { at, author: 'agent-S-0004', text: `${title}?` },
		options: [
			{ text: verdict, chosen: true },
			{ text: 'Leave it as it is', chosen: false }
		],
		verdict,
		reason: 'It has what the story needs.',
		source: { path: 'design/system/overview.md', heading: 'Delivery sequence' },
		built: {
			story: STORY.id,
			tasks: [{ id: 'T-0007', title: 'The queue', done: AGAIN_AT }],
			commits: [{ hash: 'abc1234def5678', at: AGAIN_AT, subject: 'feat: the queue' }]
		},
		effects: {
			thread,
			decision: at,
			standing: 'open',
			item: STORY.id,
			work: STORY.id,
			state: STORY.state,
			reopens: true,
			sends_back: false,
			does: [`The overrule is written on ${thread}, which it opens again.`],
			cannot_undo: []
		},
		missing: [],
		...card
	}
});

/** What an overrule of a decision resting on nothing does, with what it cannot undo. */
const outside = {
	source: null,
	reason: 'The crew reads mail, and no preference covers this.',
	effects: {
		thread: 'TH-0204',
		decision: NOTICE_AT,
		standing: 'open',
		does: [ON_THREAD, 'flai serve starts agent-S-0004 again.'],
		cannot_undo: [CANNOT_UNDO]
	}
};

/** The fleet's ledger: two lines that need the operator, and one decision with nothing behind it. */
const fleet = (): Lists => ({
	needs_you: [
		asks(
			'TH-0210',
			'May the notice go out on the radio',
			'2027-01-02T09:45:00Z',
			'class_off',
			'the class outside is off, so the delegate leaves it to you'
		),
		{
			...decides('TH-0205', 'Which domain', '2027-01-01T16:00:00Z', 'Use berths.example.'),
			kind: 'act',
			verdict: '',
			why: {
				kind: 'act',
				words: 'the decision left an act that is yours to carry out',
				act: 'Register the domain.'
			}
		}
	],
	decided: [
		decides('TH-0207', 'Which queue library', QUEUE_AT, 'Use the standard library.'),
		{
			...decides('TH-0204', 'How the crew is told', NOTICE_AT, 'Send the crew a mail.', outside),
			classes: ['outside'],
			marks: [
				{ kind: 'no_source', words: 'rests on no source' },
				{ kind: 'no_preference', words: 'no preference covers this' }
			]
		},
		{
			...on('TH-0190', 'A date library'),
			kind: 'preference',
			verdict: RULE,
			classes: [],
			when: '2026-12-30',
			marks: [],
			overrulable: false,
			preference: {
				id: 'P-03',
				rule: RULE,
				applies: 'An option would add a dependency.',
				since: '2026-12-30',
				threads: ['TH-0190']
			},
			card: { ...blank, missing: [] }
		}
	],
	done: []
});

/** The fake host: the ledger of each project, changed by the page's writes and by the test. */
function host(ledgers: Record<string, Lists>, delegate = 'on') {
	const s = {
		ledgers,
		/** Why flai refuses an overrule, by its thread. */
		refuses: {} as Record<string, string>,
		sent: [] as { at: string; project: string | null; body: Record<string, string> }[]
	};

	/** What GET /api/ledger answers for a project (src/routes/api/ledger). */
	function ledgerOf(project: string) {
		const lists = s.ledgers[project];
		const l = readLedger({ at: AGAIN_AT, delegate, to_take: 0, problems: [], ...lists });
		const linked = (list: List) =>
			l[list].map((line) => ({
				...line,
				href: `/items/${line.item?.id}?thread=${line.thread}&project=${project}`
			}));
		return {
			...l,
			needs_you: linked('needs_you'),
			decided: linked('decided'),
			done: linked('done')
		};
	}

	function overrule(lists: Lists, thread: string, body: Record<string, string>) {
		const line = lists.decided.find((l) => l.thread === thread && l.decision === body.decision)!;
		const { effects, ...card } = line.card as Record<string, unknown>;
		const made = { at: AGAIN_AT, by: 'dana', answer: body.answer, preference: 'P-04' };
		lists.decided = lists.decided.filter((l) => l !== line);
		lists.done.unshift({
			...line,
			when: made.at,
			overrulable: false,
			overrule: made,
			card: { ...card, effects: null, overrule: made }
		});
		return {
			thread,
			title: line.title,
			dry_run: false,
			did: effects,
			thread_status: 'answered',
			preference: {
				id: 'P-04',
				rule: body.preference,
				applies: body.applies ?? '',
				committed: true
			},
			next: ['flai serve starts agent-S-0004.'],
			warnings: []
		};
	}

	async function answer(route: Route) {
		const req = route.request();
		const url = new URL(req.url());
		const at = url.pathname;
		const project = url.searchParams.get('project');
		const json = (b: unknown, status = 200) => route.fulfill({ status, json: b });
		if (at === '/api/projects')
			return json({
				projects: Object.keys(s.ledgers).map((key) => ({ key, name: key, connected: true }))
			});
		if (at === '/api/agent') return json({ configured: true, connected: true, flai: '0.0.0-e2e' });
		if (at === '/api/board') return json(fakeBoard());
		if (at === '/api/settings') return json({ here: true });
		const lists = project && s.ledgers[project];
		if (!lists) return route.fallback();
		if (at === '/api/ledger') {
			const ledger = ledgerOf(project);
			return json(url.searchParams.get('count') === '1' ? countOf(ledger) : ledger);
		}
		const [, kind, id, act] =
			/^\/api\/(threads|preferences)\/([^/]+)\/(overrule|strike)$/.exec(at) ?? [];
		if (!kind || req.method() !== 'POST') return route.fallback();
		const body = req.postDataJSON() as Record<string, string>;
		s.sent.push({ at, project, body });
		if (act === 'overrule')
			return s.refuses[id] ? json({ error: s.refuses[id] }, 400) : json(overrule(lists, id, body));
		lists.decided = lists.decided.filter((l) => (l.preference as { id: string })?.id !== id);
		return json({ id, rule: RULE, struck: '2027-01-02', committed: true, warnings: [] });
	}
	return { s, answer };
}

/** The fake /api/events: every socket the tab opens, each told ready at once. */
function events() {
	const sockets = new Set<WebSocketRoute>();
	let opened = 0;
	return {
		route(ws: WebSocketRoute) {
			opened++;
			sockets.add(ws);
			ws.onClose(() => sockets.delete(ws));
			ws.send(JSON.stringify({ type: 'ready' }));
		},
		/** How many sockets were opened so far. */
		opened: () => opened,
		send(m: object) {
			expect(sockets.size, 'the page follows the project’s events').toBeGreaterThan(0);
			for (const ws of sockets) ws.send(JSON.stringify(m));
		},
		async drop() {
			expect(sockets.size, 'there is a socket to drop').toBeGreaterThan(0);
			const open = [...sockets];
			sockets.clear();
			for (const ws of open) await ws.close({ code: 1012 });
		}
	};
}

/** The fake host and its events, answering the pages of a context. */
async function served(
	context: BrowserContext,
	ledgers: Record<string, Lists> = { [FLEET]: fleet() },
	delegate?: string
) {
	const { s, answer } = host(ledgers, delegate);
	const live = events();
	await context.route(/\/api\//, answer);
	await context.routeWebSocket(/\/api\/events/, (ws) => live.route(ws));
	return { s, live };
}

const ARRIVED = asks(
	'TH-0211',
	'May the crew list be published',
	'2027-01-02T10:20:00Z',
	'undecided',
	'the delegate did not decide it: its run ended first'
);

const id = (at: Page | Locator, testid: string) => at.getByTestId(testid);
const list = (page: Page, name: List) => id(page, `ledger-list-${name}`);
const line = (page: Page, key: string) => page.locator(`[data-line="${key}"][aria-expanded]`);
const row = (page: Page, key: string) => page.locator(`[data-row="${key}"]`);
const field = (at: Locator, name: string) => at.locator(`[data-field="${name}"]`);
const rail = (page: Page) => page.locator('[data-nav-docked]');
const lines = (at: Locator) =>
	id(at, 'ledger-line').evaluateAll((all) => all.map((l) => l.getAttribute('data-line')));
/** The lines the address says are open. */
const opened = (page: Page) => new URL(page.url()).searchParams.getAll('open');
const openLines = (page: Page) =>
	page
		.locator('[data-testid="ledger-line"][aria-expanded="true"]')
		.evaluateAll((all) => all.map((l) => l.getAttribute('data-line')));
/** Waits until these lines are open, on the page and in its address. */
async function expectOpen(page: Page, ...keys: string[]) {
	await expect.poll(() => openLines(page)).toEqual(keys);
	await expect.poll(() => opened(page).sort()).toEqual([...keys].sort());
}

test.use({ viewport: { width: 1280, height: 900 }, timezoneId: 'UTC' });

test.beforeEach(async ({ context, baseURL }) => {
	await context.addCookies([{ name: 'flaiover_session', value: token(), url: baseURL! }]);
});

test('an operator goes from the count in the rail to an overrule, a refused one, and a strike', async ({
	page,
	context
}) => {
	const { s, live } = await served(context);
	const errors: string[] = [];
	page.on('pageerror', (e) => errors.push(e.message));

	// the count, on the collapsed group and then beside the page's link
	await page.goto('/license');
	const count = id(rail(page), 'ledger-nav-count');
	const flow = rail(page).locator('[data-rail-group="flow"]');
	await expect(flow.getByTestId('ledger-nav-count')).toHaveText('2');
	await flow.click();
	const link = rail(page).locator('[data-rail-page="ledger"]');
	await expect(link.getByTestId('ledger-nav-count')).toHaveText('2');
	await expect(count).toHaveAttribute('aria-label', '2 lines in the ledger need you');
	await link.click();
	await expect(link).toHaveAttribute('aria-current', 'page');

	// the three lists, what needs the operator first
	await expect(page.locator('main h2')).toHaveText(['Needs you 2', 'Decided for you 3', 'Done 0']);
	expect(await lines(id(page, 'ledger'))).toEqual(['TH-0210', DOMAIN, QUEUE, NOTICE, 'P-03']);
	await expect(field(line(page, 'TH-0210'), 'verdict')).toHaveText(
		'The class outside is off, so the delegate leaves it to you'
	);
	await expect(field(line(page, QUEUE), 'verdict')).toHaveText('Use the standard library.');
	await expect(field(line(page, QUEUE), 'class')).toHaveText('Class: code design');
	await expect(field(line(page, QUEUE), 'about')).toHaveText(
		'Which queue library, on The harbour master sees free berths'
	);
	await expect(field(line(page, QUEUE), 'when')).toHaveText('2027-01-02 09:30 UTC');
	await page.evaluate(() => Object.assign(window, { sameDocument: true }));

	// only the line with nothing behind it, which is marked
	await expect(id(page, 'ledger-mark')).toHaveText('Rests on no source, no preference covers this');
	await id(page, 'ledger-unbacked').check();
	await expect.poll(() => lines(id(page, 'ledger'))).toEqual([NOTICE]);
	await expect(id(list(page, 'decided'), 'ledger-count')).toHaveText('1 of 3');
	await expect(id(list(page, 'needs_you'), 'ledger-empty')).toHaveText('No line here is marked.');
	await expect.poll(() => new URL(page.url()).searchParams.get('unbacked')).toBe('1');

	// its card, in place
	await line(page, NOTICE).click();
	await expectOpen(page, NOTICE);
	const notice = id(row(page, NOTICE), 'ledger-card');
	await expect(field(notice, 'question')).toContainText('How the crew is told?');
	await expect(field(notice, 'options').locator('[data-chosen="true"]')).toContainText(
		'Send the crew a mail.'
	);
	await expect(field(notice, 'options').locator('[data-chosen="false"]')).toHaveText(
		'Leave it as it is'
	);
	await expect(field(notice, 'reason')).toContainText('The crew reads mail');
	await expect(field(notice, 'source')).toContainText('None.');
	await expect(field(notice, 'built')).toContainText('T-0007');
	await expect(field(notice, 'built')).toContainText('feat: the queue');
	await expect(id(notice, 'ledger-thread')).toHaveAttribute(
		'href',
		`/items/S-0004?thread=TH-0204&project=${FLEET}`
	);

	// what an overrule does and cannot undo is there before anything is typed or sent
	await id(notice, 'ledger-overrule').click();
	await expect(id(notice, 'ledger-answer')).toBeFocused();
	await expect(id(notice, 'ledger-effects')).toContainText(ON_THREAD);
	await expect(id(notice, 'ledger-cannot-undo')).toContainText(CANNOT_UNDO);
	expect(s.sent).toEqual([]);
	await id(notice, 'ledger-answer').fill('Put it on the notice board.');
	await id(notice, 'ledger-preference').fill('Tell the crew on the notice board.');
	await id(notice, 'ledger-applies').fill('News is for the crew.');
	await id(notice, 'ledger-submit').click();

	// it is done, and its line is under Done, still open with what the overrule did
	await expect(id(list(page, 'done'), 'ledger-done')).toContainText('You overruled this decision.');
	expect(s.sent).toEqual([
		{
			at: '/api/threads/TH-0204/overrule',
			project: FLEET,
			body: {
				answer: 'Put it on the notice board.',
				decision: NOTICE_AT,
				preference: 'Tell the crew on the notice board.',
				applies: 'News is for the crew.'
			}
		}
	]);
	await expect(field(line(page, NOTICE), 'overruled')).toHaveText('Overruled');
	await expect(field(notice, 'overrule')).toContainText('Put it on the notice board.');
	await expect(id(notice, 'ledger-form')).toHaveCount(0);

	// the next one flai refuses: it says why, and what was typed is still there
	await id(page, 'ledger-unbacked').uncheck();
	await expect(id(list(page, 'decided'), 'ledger-count')).toHaveText('2');
	await line(page, QUEUE).click();
	const queue = id(row(page, QUEUE), 'ledger-card');
	await id(queue, 'ledger-overrule').click();
	await id(queue, 'ledger-answer').fill('Use the library.');
	await id(queue, 'ledger-preference').fill('Prefer a library that is kept.');
	s.refuses['TH-0207'] = REFUSED;
	await id(queue, 'ledger-submit').click();
	await expect(id(queue, 'ledger-refused')).toContainText('the delegate decided again at');
	await expect(id(queue, 'ledger-refused')).toContainText('Your text is still here.');
	await expect(id(queue, 'ledger-answer')).toHaveValue('Use the library.');
	await expect(id(queue, 'ledger-preference')).toHaveValue('Prefer a library that is kept.');
	expect(s.sent).toHaveLength(2);

	// the newer decision arrives with the end of the delegate's run; the words outlive that too
	const { decided } = s.ledgers[FLEET];
	decided.find((l) => l.decision === QUEUE_AT)!.overrulable = false;
	decided.unshift(decides('TH-0207', 'Which queue library', AGAIN_AT, 'Write the queue.'));
	live.send({ type: 'agent', story: 'delegate' });
	await expect(field(line(page, AGAIN), 'verdict')).toHaveText('Write the queue.');
	await expect(id(queue, 'ledger-stuck')).toContainText('The delegate decided again');
	await expect(id(queue, 'ledger-answer')).toHaveValue('Use the library.');
	await id(queue, 'ledger-discard').click();
	await expect(id(queue, 'ledger-form')).toHaveCount(0);

	// an inferred preference, struck with a reason
	await line(page, 'P-03').click();
	const preference = row(page, 'P-03').locator('[data-preference="P-03"]');
	await expect(id(preference, 'preference-rule')).toHaveText(RULE);
	await preference.getByRole('button', { name: 'Strike P-03…' }).click();
	await expect(id(preference, 'preference-reason')).toBeFocused();
	await id(preference, 'preference-reason').fill('It was for dates alone.');
	await id(preference, 'preference-ask').getByRole('button', { name: 'Strike P-03' }).click();
	await expect(id(preference, 'preference-struck')).toContainText('P-03 is struck.');
	expect(s.sent.slice(2)).toEqual([
		{
			at: '/api/preferences/P-03/strike',
			project: FLEET,
			body: { reason: 'It was for dates alone.' }
		}
	]);
	// the ledger has it no more; its line stays until the operator closes it
	await expect(field(line(page, 'P-03'), 'left')).toBeVisible();
	await line(page, 'P-03').click();
	await expect(row(page, 'P-03')).toHaveCount(0);

	// a line arrives under Needs you, and the count follows, in the page that was there all along
	await expect(count).toHaveText('2');
	s.ledgers[FLEET].needs_you.unshift(ARRIVED);
	live.send({ type: 'change', path: 'wip/threads/TH-0211-crew-list.md', kind: 'thread' });
	await expect(list(page, 'needs_you').locator('[data-row="TH-0211"]')).toBeVisible();
	await expect(id(list(page, 'needs_you'), 'ledger-count')).toHaveText('3');
	await expect(count).toHaveText('3');
	expect(await page.evaluate(() => 'sameDocument' in window)).toBe(true);
	expect(errors).toEqual([]);
});

test('a line that arrives while the socket is down is there once the socket is back', async ({
	page,
	context
}) => {
	const { s, live } = await served(context);
	await page.goto(`/ledger?project=${FLEET}`);
	await expect(line(page, 'TH-0210')).toBeVisible();
	const count = id(rail(page), 'ledger-nav-count');
	await expect(count).toHaveText('2');

	// no event tells the page of the line: only the socket that replaces the dropped one does
	await expect.poll(() => live.opened()).toBe(1);
	s.ledgers[FLEET].needs_you.unshift(ARRIVED);
	await live.drop();
	await expect.poll(() => live.opened()).toBe(2);
	await expect(line(page, 'TH-0211')).toBeVisible();
	await expect(count).toHaveText('3');
});

test('the back button closes the lines one at a time, and a reload opens the same', async ({
	page,
	context
}) => {
	await served(context);
	await page.goto(`/ledger?project=${FLEET}`);
	await line(page, QUEUE).click();
	await expectOpen(page, QUEUE);
	await line(page, NOTICE).click();
	await expectOpen(page, QUEUE, NOTICE);

	await page.reload();
	await expectOpen(page, QUEUE, NOTICE);
	await expect(id(page, 'ledger-card')).toHaveCount(2);

	await page.goBack();
	await expectOpen(page, QUEUE);
	await page.goBack();
	await expectOpen(page);
	await expect(id(page, 'ledger')).toBeVisible();
	await page.goForward();
	await expectOpen(page, QUEUE);
});

test('what was typed for an overrule and a strike is there after a reload', async ({
	page,
	context
}) => {
	const { s } = await served(context);
	await page.goto(`/ledger?project=${FLEET}&open=${encodeURIComponent(QUEUE)}&open=P-03`);
	const queue = id(row(page, QUEUE), 'ledger-card');
	await id(queue, 'ledger-overrule').click();
	await id(queue, 'ledger-answer').fill('Use the library.');
	await id(queue, 'ledger-preference').fill('Prefer a library that is kept.');
	await id(queue, 'ledger-applies').fill('A library does the work.');
	await row(page, 'P-03').getByRole('button', { name: 'Strike P-03…' }).click();
	await id(page, 'preference-reason').fill('It was for dates alone.');

	await page.reload();
	await expect(id(queue, 'ledger-answer')).toHaveValue('Use the library.');
	await expect(id(queue, 'ledger-preference')).toHaveValue('Prefer a library that is kept.');
	await expect(id(queue, 'ledger-applies')).toHaveValue('A library does the work.');
	await expect(id(page, 'preference-reason')).toHaveValue('It was for dates alone.');
	expect(s.sent).toEqual([]);
});

test('another project has its own lines and count, and going back returns to the first', async ({
	page,
	context
}) => {
	const quay: Lists = { needs_you: [ARRIVED], decided: [], done: [] };
	await served(context, { [FLEET]: fleet(), [QUAY]: quay });
	await page.goto(`/ledger?project=${FLEET}`);
	await line(page, QUEUE).click();
	await expectOpen(page, QUEUE);
	await line(page, NOTICE).click();
	await expectOpen(page, QUEUE, NOTICE);
	const count = id(rail(page), 'ledger-nav-count');
	await expect(count).toHaveText('2');

	const picker = page.locator('[data-testid="project-switcher"] select');
	await picker.selectOption(QUAY);
	await expect.poll(() => lines(id(page, 'ledger'))).toEqual(['TH-0211']);
	await expect(count).toHaveText('1');
	await expectOpen(page);

	// the entry before the switch is the fleet's, with the first line open
	await page.goBack();
	await expect(picker).toHaveValue(FLEET);
	await expectOpen(page, QUEUE);
	await expect(count).toHaveText('2');
});

test('with the delegate off, the page says so and lists what awaits the operator', async ({
	page,
	context
}) => {
	const waits = asks(
		'TH-0212',
		'Which berth is free',
		'2027-01-02T10:00:00Z',
		'delegate_off',
		'the delegate is off'
	);
	const lists = fleet();
	lists.needs_you.unshift(waits);
	await served(context, { [FLEET]: lists }, 'off');
	await page.goto(`/ledger?project=${FLEET}`);

	const off = id(page, 'ledger-delegate-off');
	await expect(off).toContainText('The delegate host action is off for this project.');
	await expect(off.getByRole('button', { name: 'Turn on delegate' })).toBeVisible();
	expect(await lines(list(page, 'needs_you'))).toEqual(['TH-0212', 'TH-0210', DOMAIN]);
	await expect(field(line(page, 'TH-0212'), 'verdict')).toHaveText('The delegate is off');
	await expect(id(rail(page), 'ledger-nav-count')).toHaveText('3');
	// what it decided before stays
	expect(await lines(list(page, 'decided'))).toEqual([QUEUE, NOTICE, 'P-03']);
});

test.describe('at 390px', () => {
	test.use({ viewport: { width: 390, height: 844 } });

	/** How far what an element holds reaches past it sideways. */
	const overflow = (at: Locator) => at.evaluate((e) => e.scrollWidth - e.clientWidth);

	test('the page and the rail do not scroll sideways, with a card and its form open', async ({
		page,
		context
	}) => {
		// words with no place to break, as a path or a branch has none
		const long = 'flaiover/src/lib/components/'.repeat(6);
		const lists = fleet();
		const wide = decides('TH-0213', `Where ${long} goes`, AGAIN_AT, `Keep ${long}`, {
			reason: `\`${long}\` is there already.`,
			source: { path: `${long}README.md`, heading: 'Where it goes' }
		});
		lists.decided.unshift(wide);
		await served(context, { [FLEET]: lists });
		await page.goto(`/ledger?project=${FLEET}`);
		const key = `TH-0213@${AGAIN_AT}`;
		await line(page, key).click();
		await line(page, NOTICE).click();
		await line(page, 'P-03').click();
		await expectOpen(page, key, NOTICE, 'P-03');
		for (const at of [key, NOTICE]) await id(row(page, at), 'ledger-overrule').click();
		await id(row(page, key), 'ledger-answer').fill(long);
		await id(row(page, key), 'ledger-preference').fill(long);
		await expect(id(row(page, key), 'ledger-applies')).toBeVisible();
		await row(page, 'P-03').getByRole('button', { name: 'Strike P-03…' }).click();

		const root = page.locator('html');
		expect(await overflow(root)).toBeLessThanOrEqual(0);
		for (const at of [key, NOTICE, 'P-03'])
			expect(await overflow(row(page, at)), at).toBeLessThanOrEqual(0);

		// the rail is a drawer here
		await page.locator('[data-nav-toggle]').click();
		const drawer = page.locator('[data-nav-drawer]');
		await expect(drawer).toHaveAttribute('open', '');
		const link = drawer.locator('[data-rail-page="ledger"]');
		await expect(link.getByTestId('ledger-nav-count')).toBeVisible();
		expect(await overflow(root)).toBeLessThanOrEqual(0);
		expect(await overflow(drawer)).toBeLessThanOrEqual(0);
		expect(await overflow(link)).toBeLessThanOrEqual(0);
	});
});
