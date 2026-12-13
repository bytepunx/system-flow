// S-0955: the Assistant page, /assistant, in Chromium. The page's own requests are answered in the
// browser by a fake host that keeps what the page wrote, as klusters.e2e.ts's does, and the
// project's live events come from a fake /api/events socket, through which the test sends flai
// serve's assistant notices as the host would. The operator has two conversations, one with a reply
// not yet read: the page opens on the newest, the rail ordered by each one's last message, newest
// first, its time in the tile's corner. The operator starts a new conversation and sends; the
// turn's notices mark its tile running and hold Send with the reason, and grow the reply in the
// chat as it is written; deleting the conversation while its turn runs is refused with the reason.
// Once the turn ends while another conversation is shown, its tile is unread; opening it clears the
// mark and marks it read on the host; its menu deletes it after asking. No timer drives any of it:
// the page reads again only on a notice. A second case has the assistant off: the page shows
// flai's why, and the send box refuses with it.
import { expect, test, type Page, type Route, type WebSocketRoute } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

// what playwright.config.ts made for the run and gave the server
const dir = process.env.FLAIOVER_E2E_DIR ?? '';
const token = () => readFileSync(join(dir, 'token'), 'utf8').trim();

const RELEASE = 'c-20261212T090000-a1b2';
const BOARD = 'c-20261211T150000-c3d4';
const FRESH = 'c-20261212T100000-e5f6';
const FRESH_TITLE = 'What should I pull next?';
const REPLY = 'Pull **S-0960** next: it is first in the order.';
const TURN_RUNS = 'The assistant is answering in this conversation: wait for its reply.';
const TURN_RUNS_DELETE =
	'The assistant is answering in this conversation: wait for its reply, then delete it.';
const OFF_WHY =
	'the assistant is off: run flai serve enable assistant in the project on the host, and turn assistant.agent on';

type Author = 'operator' | 'assistant' | 'flai';
type Message = { author: Author; text: string; at: string };
type Conversation = {
	id: string;
	title: string;
	updated: string;
	messages: Message[];
	unread: boolean;
	running: boolean;
};

/** The fake host: the operator's conversations as flai keeps them, changed by the page's writes. */
function host(on = true) {
	const s = {
		on,
		// the order flai would never answer in, oldest first, so that the page's own order shows
		conversations: (on
			? [
					{
						id: BOARD,
						title: 'Board order',
						updated: '2026-12-11T15:00:00Z',
						messages: [
							{ author: 'operator', text: 'Why is S-0958 first?', at: '2026-12-11T14:58:00Z' },
							{
								author: 'assistant',
								text: 'Its cost of delay is the highest.',
								at: '2026-12-11T15:00:00Z'
							}
						],
						unread: true,
						running: false
					},
					{
						id: RELEASE,
						title: 'Release notes',
						updated: '2026-12-12T09:00:00Z',
						messages: [
							{
								author: 'operator',
								text: 'What went into flaiover 0.72.1?',
								at: '2026-12-12T08:59:00Z'
							},
							{
								author: 'assistant',
								text: 'The board and the **Agents** page.',
								at: '2026-12-12T09:00:00Z'
							}
						],
						unread: false,
						running: false
					}
				]
			: []) as Conversation[],
		sent: [] as { at: string; method: string; body: unknown }[],
		/** How many times the page read the list. */
		lists: 0
	};
	const find = (id: string) => s.conversations.find((c) => c.id === id);
	const summary = (c: Conversation) => {
		const last = c.messages.at(-1);
		return {
			id: c.id,
			title: c.title,
			updated: c.updated,
			last_at: last?.at ?? '0001-01-01T00:00:00Z',
			last_author: last?.author ?? '',
			unread: c.unread,
			running: c.running
		};
	};

	async function answer(route: Route) {
		const req = route.request();
		const url = new URL(req.url());
		const at = url.pathname;
		const method = req.method();
		const json = (b: unknown, code = 200) => route.fulfill({ status: code, json: b });
		if (!at.startsWith('/api/assistant')) return route.fallback();
		const body = method === 'GET' || method === 'DELETE' ? undefined : req.postDataJSON();
		if (method !== 'GET') s.sent.push({ at, method, body });
		if (at === '/api/assistant') {
			if (method === 'GET') {
				s.lists++;
				return json({
					on: s.on,
					why: s.on ? '' : OFF_WHY,
					conversations: s.on ? s.conversations.map(summary) : []
				});
			}
			if (!s.on) return json({ error: OFF_WHY }, 400);
			// a new conversation, titled from its first message; its turn starts with a notice
			s.conversations.push({
				id: FRESH,
				title: body.text,
				updated: '2026-12-12T10:00:00Z',
				messages: [{ author: 'operator', text: body.text, at: '2026-12-12T10:00:00Z' }],
				unread: false,
				running: false
			});
			return json({ id: FRESH });
		}
		const id = decodeURIComponent(at.slice('/api/assistant/'.length));
		const c = find(id);
		if (!c) return json({ error: `no conversation ${id}` }, 404);
		if (method === 'GET') {
			const offset = Number(url.searchParams.get('offset') ?? 0);
			return json({
				id: c.id,
				title: c.title,
				updated: c.updated,
				unread: c.unread,
				running: c.running,
				offset,
				total: c.messages.length,
				messages: c.messages.slice(offset)
			});
		}
		if (method === 'PUT') {
			c.unread = false;
			return json({ id, read_at: body.at, unread: false });
		}
		if (method === 'DELETE') {
			if (c.running) return json({ error: TURN_RUNS_DELETE }, 400);
			s.conversations = s.conversations.filter((x) => x !== c);
			return json({ id });
		}
		return json({ error: 'not in this test' }, 400);
	}
	return { s, find, answer };
}

/** The fake /api/events: every socket the tab opens, each told ready at once. */
function events() {
	const sockets = new Set<WebSocketRoute>();
	return {
		route(ws: WebSocketRoute) {
			sockets.add(ws);
			ws.onClose(() => sockets.delete(ws));
			ws.send(JSON.stringify({ type: 'ready' }));
		},
		send(m: object) {
			expect(sockets.size, 'the page follows the project’s events').toBeGreaterThan(0);
			for (const ws of sockets) ws.send(JSON.stringify(m));
		}
	};
}

const id = (page: Page, testid: string) => page.getByTestId(testid);
const tile = (page: Page, conversation: string) =>
	page.locator(`[data-conversation-tile="${conversation}"]`);
const order = (page: Page) =>
	id(page, 'conversation-tile').evaluateAll((tiles) =>
		tiles.map((t) => t.getAttribute('data-conversation-tile'))
	);
const menu = (page: Page) => id(page, 'conversation-menu');
const deleteEntry = (page: Page) => menu(page).locator('[data-action="delete"]');
const hash = (page: Page) => decodeURIComponent(new URL(page.url()).hash.slice(1));

test.use({ viewport: { width: 1280, height: 900 }, timezoneId: 'UTC' });

test.beforeEach(async ({ context, baseURL }) => {
	await context.addCookies([{ name: 'flaiover_session', value: token(), url: baseURL! }]);
});

test('an operator converses with the assistant, follows its turn, and deletes a conversation', async ({
	page,
	context
}) => {
	const { s, find, answer } = host();
	const live = events();
	await context.route(/\/api\//, answer);
	await context.routeWebSocket(/\/api\/events/, (ws) => live.route(ws));
	await page.goto('/assistant');

	// the rail newest first, each tile's last message time in its corner; the newest is shown
	await expect(id(page, 'conversation-tile')).toHaveCount(2);
	expect(await order(page)).toEqual([RELEASE, BOARD]);
	await expect(tile(page, RELEASE).getByTestId('conversation-time')).toHaveText(
		'2026-12-12 09:00 UTC'
	);
	await expect(tile(page, BOARD).getByTestId('conversation-time')).toHaveText(
		'2026-12-11 15:00 UTC'
	);
	await expect(tile(page, RELEASE)).toHaveAttribute('aria-current', 'true');
	await expect(id(page, 'chat-title')).toHaveText('Release notes');
	await expect(id(page, 'chat-message')).toHaveCount(2);
	await expect(id(page, 'chat-message').nth(0)).toHaveAttribute('data-author', 'operator');
	await expect(id(page, 'chat-message').nth(1).getByTestId('chat-author')).toHaveText('Assistant');
	await expect(id(page, 'chat-message').nth(1).getByTestId('chat-time')).toHaveText(
		'2026-12-12 09:00 UTC'
	);
	// the reply as markdown
	await expect(id(page, 'chat-message').nth(1).locator('strong')).toHaveText('Agents');
	expect(hash(page)).toBe(RELEASE);
	await expect(tile(page, BOARD).getByTestId('conversation-unread')).toBeVisible();
	await expect(tile(page, RELEASE).getByTestId('conversation-unread')).toHaveCount(0);

	// a new conversation: an empty chat, then the message sent starts it and its tile leads the rail
	await id(page, 'assistant-new').click();
	await expect(id(page, 'chat-title')).toHaveText('New conversation');
	await expect(id(page, 'chat-empty')).toBeVisible();
	await id(page, 'chat-input').fill(FRESH_TITLE);
	await id(page, 'chat-send').click();
	await expect(tile(page, FRESH)).toBeVisible();
	expect(s.sent.at(-1)).toMatchObject({
		at: '/api/assistant',
		method: 'POST',
		body: { text: FRESH_TITLE }
	});
	expect(await order(page)).toEqual([FRESH, RELEASE, BOARD]);
	await expect.poll(() => hash(page)).toBe(FRESH);
	await expect(tile(page, FRESH)).toHaveAttribute('aria-current', 'true');
	await expect(id(page, 'chat-message')).toHaveCount(1);
	await expect(id(page, 'chat-input')).toHaveValue('');

	// its turn starts: the tile pulses and Send waits with the reason
	find(FRESH)!.running = true;
	live.send({ type: 'assistant', conversation: FRESH, step: 'started' });
	await expect(tile(page, FRESH).getByTestId('conversation-running')).toBeVisible();
	await id(page, 'chat-input').fill('And after that?');
	await expect(id(page, 'chat-send')).toBeDisabled();
	await expect(id(page, 'chat-refused')).toHaveText(TURN_RUNS);

	// the reply grows in the chat as it is written, with no read of the list for it
	const lists = s.lists;
	live.send({ type: 'assistant', conversation: FRESH, step: 'text', text: 'Pull **S-0960**' });
	const writing = page.locator('[data-testid="chat-message"][data-provisional]');
	await expect(writing).toContainText('Pull S-0960');
	await expect(writing.getByTestId('chat-writing')).toHaveText('writing…');
	live.send({ type: 'assistant', conversation: FRESH, step: 'text', text: REPLY });
	await expect(writing).toContainText('it is first in the order.');
	expect(s.lists).toBe(lists);

	// deleting while the turn runs is refused with the reason
	await tile(page, FRESH).click({ button: 'right' });
	await expect(menu(page)).toBeVisible();
	await expect(deleteEntry(page)).toBeDisabled();
	await expect(deleteEntry(page)).toContainText(TURN_RUNS_DELETE);
	// a click elsewhere closes it: with its one entry disabled, the menu takes no focus for Escape
	await page.getByRole('heading', { name: 'Assistant', level: 1 }).click();
	await expect(menu(page)).toHaveCount(0);

	// another conversation is shown when the turn ends: the new one's tile turns unread
	await tile(page, RELEASE).click();
	await expect(id(page, 'chat-title')).toHaveText('Release notes');
	const fresh = find(FRESH)!;
	fresh.running = false;
	fresh.unread = true;
	fresh.messages.push({ author: 'assistant', text: REPLY, at: '2026-12-12T10:01:00Z' });
	live.send({ type: 'assistant', conversation: FRESH, step: 'ended' });
	await expect(tile(page, FRESH).getByTestId('conversation-unread')).toBeVisible();
	await expect(tile(page, FRESH).getByTestId('conversation-running')).toHaveCount(0);
	await expect(tile(page, FRESH).getByTestId('conversation-time')).toHaveText(
		'2026-12-12 10:01 UTC'
	);

	// opening it clears the mark, marks it read on the host, and shows the reply as kept
	await tile(page, FRESH).click();
	await expect(tile(page, FRESH).getByTestId('conversation-unread')).toHaveCount(0);
	await expect
		.poll(() => s.sent.at(-1))
		.toMatchObject({
			at: `/api/assistant/${FRESH}`,
			method: 'PUT',
			body: { at: '2026-12-12T10:01:00Z' }
		});
	await expect(id(page, 'chat-message')).toHaveCount(2);
	await expect(writing).toHaveCount(0);
	await expect(id(page, 'chat-message').nth(1).locator('strong')).toHaveText('S-0960');
	await expect(id(page, 'chat-send')).toBeEnabled();

	// its menu deletes it after asking; the page goes back to the newest
	await tile(page, FRESH).click({ button: 'right' });
	await expect(deleteEntry(page)).toBeEnabled();
	await deleteEntry(page).click();
	await expect(id(page, 'conversation-delete')).toContainText(`Delete “${FRESH_TITLE}”?`);
	await id(page, 'conversation-delete-confirm').click();
	await expect(id(page, 'conversation-delete')).toHaveCount(0);
	await expect(tile(page, FRESH)).toHaveCount(0);
	expect(s.sent.at(-1)).toMatchObject({ at: `/api/assistant/${FRESH}`, method: 'DELETE' });
	expect(await order(page)).toEqual([RELEASE, BOARD]);
	await expect(id(page, 'chat-title')).toHaveText('Release notes');
});

test('with the assistant off, the page says why and the send box refuses', async ({
	page,
	context
}) => {
	const { s, answer } = host(false);
	const live = events();
	await context.route(/\/api\//, answer);
	await context.routeWebSocket(/\/api\/events/, (ws) => live.route(ws));
	await page.goto('/assistant');

	await expect(id(page, 'assistant-off')).toBeVisible();
	await expect(id(page, 'assistant-off-why')).toHaveText(OFF_WHY);
	await expect(id(page, 'conversations-none')).toBeVisible();
	await expect(id(page, 'chat-title')).toHaveText('New conversation');
	await id(page, 'chat-input').fill('Hello?');
	await expect(id(page, 'chat-send')).toBeDisabled();
	await expect(id(page, 'chat-refused')).toHaveText(OFF_WHY);
	await id(page, 'chat-input').press('Enter');
	await expect(id(page, 'chat-input')).toHaveValue('Hello?');
	expect(s.sent).toEqual([]);
});
