// S-0955: the Assistant page: its rail of conversations, newest activity first, under New
// conversation; opening on the newest, on the hash's conversation, or on an empty new one when
// there is none; opening a conversation marking it read; sending in a conversation and starting a
// new one; following flai serve's assistant notices, a tile running, the reply as it is written,
// and a tile unread once its turn ends; deleting after asking, refused while its turn runs or when
// flai refuses; and the notice of an assistant that is off, with the send box refusing.
// S-1036: a send refused for a host action that is off is drawn by Refusal and never names the
// command: its Turn on; Upgrade flai for an older flai's refusal with only the command; and that
// settings is turned on only in a shell while the Turn on's settings host action is off.
// S-1083: an artifact ID in why the assistant is off, a failed read, or a refused deletion is a
// link; a tile and its menu stay text.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action } from '$lib/actions';
import {
	TURN_RUNS,
	TURN_RUNS_DELETE,
	type AssistantMessage,
	type AssistantPermission,
	type ConversationSummary
} from '$lib/assistant';
import type { Listener } from '$lib/events';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\w+)\]/g, (_, k: string) => params[k])
}));
// what the page listens to, to deliver flai serve's notices to
const events = vi.hoisted(() => ({ listeners: [] as Listener[] }));
vi.mock('$lib/events', () => ({
	listen: (l: Listener) => {
		events.listeners.push(l);
		return () => {
			events.listeners = events.listeners.filter((x) => x !== l);
		};
	}
}));

import AssistantPage from './+page.svelte';

const WHY = 'the assistant host action is off for this project: flai serve enable assistant';
const ENABLE = 'flai serve enable assistant';
const OFF_MESSAGE = 'the host action "assistant" is not enabled for this project.';
/** The Turn on flai serves with its refusal, under the settings host action, on as enabled says. */
const turnOn = (enabled: boolean): Action => ({
	method: 'settings.action',
	params: { action: 'assistant', on: true },
	label: 'Turn on assistant',
	follow: { kind: 'answer' },
	host_action: 'settings',
	enabled
});
/** flai's 403 for the assistant host action off: with its actions, or, from an older flai, without. */
const refusedOff = (actions?: Action[]) =>
	answer(403, {
		error: `${OFF_MESSAGE} On the host, in the project, run: ${ENABLE}`,
		action: 'assistant',
		enable: ENABLE,
		...(actions ? { actions } : {})
	});

/** The ID links within an element, each as its text and where it goes. */
const idLinks = (within: ParentNode | null) =>
	[...within!.querySelectorAll('[data-testid="id-link"]')].map((a) => [
		a.textContent,
		a.getAttribute('href')
	]);
/** An ID link inside a control or another link, of which there must be none. */
const nested = () => document.querySelector('button a, a a, [role="menu"] a');
const settle = async () => {
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const one = <T extends HTMLElement = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
const all = (id: string, within: ParentNode = document) => [
	...within.querySelectorAll<HTMLElement>(`[data-testid="${id}"]`)
];
const text = (el: Element | null) => el!.textContent!.replace(/\s+/g, ' ').trim();
const answer = (status: number, body: unknown) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});

/** A time n minutes after 10:00 on 2026-12-11. */
const at = (n: number) => `2026-12-11T10:${String(n).padStart(2, '0')}:00Z`;

type Held = { summary: ConversationSummary; messages: AssistantMessage[] };

/** A conversation asked at minute n and answered at minute n, read unless unread. */
const held = (id: string, title: string, n: number, more: Partial<ConversationSummary> = {}) => ({
	summary: {
		id,
		title,
		updated: at(n),
		last_at: at(n),
		last_author: 'assistant' as const,
		unread: false,
		running: false,
		...more
	},
	messages: [
		{ author: 'operator' as const, text: `Ask ${title}`, at: at(n) },
		{ author: 'assistant' as const, text: `Answer ${title}`, at: at(n) }
	]
});

/** flai on the host: the conversations it holds, and how it answers the page's requests. */
const host = {
	on: true,
	why: '',
	conversations: new Map<string, Held>(),
	permissions: undefined as AssistantPermission[] | undefined,
	deleteRefusal: '',
	listRefusal: '',
	readRefusal: ''
};
type Sent = { method: string; url: string; body: unknown };
let sent: Sent[] = [];

function backend(conversations: Held[]) {
	host.conversations = new Map(conversations.map((c) => [c.summary.id, c]));
	api.mockImplementation(async (url: string, init: RequestInit = {}) => {
		const method = (init.method ?? 'GET').toUpperCase();
		const body = init.body ? JSON.parse(String(init.body)) : undefined;
		sent.push({ method, url, body });
		const [route, query = ''] = url.split('?');
		if (route === '/api/host') return answer(200, { host_enabled: true });
		if (route === '/api/assistant') {
			if (method === 'GET') {
				if (host.listRefusal) return answer(500, { error: host.listRefusal });
				const list = host.on ? [...host.conversations.values()].map((c) => c.summary) : [];
				return answer(200, {
					on: host.on,
					why: host.why,
					conversations: list,
					permissions: host.permissions
				});
			}
			const id = 'c-new';
			const c = held(id, 'Fresh', 30, { running: true, last_author: 'operator' });
			c.messages = [{ author: 'operator', text: body.text, at: at(30) }];
			host.conversations.set(id, c);
			return answer(200, { id });
		}
		const id = decodeURIComponent(route.replace('/api/assistant/', ''));
		const c = host.conversations.get(id);
		if (!c) return answer(404, { error: `no conversation ${id}` });
		if (method === 'GET') {
			if (host.readRefusal) return answer(500, { error: host.readRefusal });
			const offset = Number(new URLSearchParams(query).get('offset') ?? 0);
			return answer(200, {
				id,
				title: c.summary.title,
				updated: c.summary.updated,
				unread: c.summary.unread,
				running: c.summary.running,
				offset,
				total: c.messages.length,
				messages: c.messages.slice(offset)
			});
		}
		if (method === 'POST') {
			c.messages.push({ author: 'operator', text: body.text, at: at(40) });
			c.summary = { ...c.summary, running: true, last_at: at(40), last_author: 'operator' };
			return answer(200, { id });
		}
		if (method === 'PUT') {
			c.summary = { ...c.summary, unread: false };
			return answer(200, { id, read_at: body.at, unread: false });
		}
		if (host.deleteRefusal) return answer(400, { error: host.deleteRefusal });
		host.conversations.delete(id);
		return answer(200, { id });
	});
}

const calls = (method: string, url: string) =>
	sent.filter((s) => s.method === method && s.url === url);
const tiles = () => all('conversation-tile');
const tile = (id: string) =>
	document.querySelector<HTMLElement>(`[data-conversation-tile="${id}"]`)!;
const titles = () => all('conversation-title').map(text);
const chatTexts = () => all('chat-text').map(text);
const notice = async (...args: Parameters<NonNullable<Listener['assistant']>>) => {
	for (const l of events.listeners) l.assistant?.(...args);
	await settle();
};
const send = async (words: string) => {
	const input = one<HTMLTextAreaElement>('chat-input')!;
	input.value = words;
	input.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
	one('chat-composer')!.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
	await settle();
};
const rightClick = async (el: Element) => {
	el.dispatchEvent(
		new MouseEvent('contextmenu', {
			bubbles: true,
			cancelable: true,
			button: 2,
			clientX: 40,
			clientY: 50
		})
	);
	await settle();
};

/** c-1 the oldest, c-3 unread between, and c-2 the newest, listed out of order. */
const three = () => [
	held('c-1', 'Board slow', 1),
	held('c-2', 'Release notes', 3),
	held('c-3', 'Flaky test', 2, { unread: true })
];

describe('the Assistant page (S-0955)', () => {
	let c: ReturnType<typeof mount> | undefined;
	beforeEach(() => {
		host.on = true;
		host.why = '';
		host.deleteRefusal = '';
		host.listRefusal = '';
		host.readRefusal = '';
		host.permissions = undefined;
		sent = [];
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		events.listeners = [];
		document.body.innerHTML = '';
	});
	const show = async (hash = '') => {
		history.replaceState(null, '', `/assistant${hash}`);
		c = mount(AssistantPage, { target: document.body });
		await settle();
	};

	describe('its rail and what it opens on', () => {
		it('lists them newest first and opens on the newest, kept in the hash', async () => {
			backend(three());
			await show();
			expect(titles()).toEqual(['Release notes', 'Flaky test', 'Board slow']);
			expect(text(one('assistant-new'))).toBe('New conversation');
			expect(tile('c-2').getAttribute('aria-current')).toBe('true');
			expect(text(one('chat-title'))).toBe('Release notes');
			expect(chatTexts()).toEqual(['Ask Release notes', 'Answer Release notes']);
			expect(location.hash).toBe('#c-2');
			expect(calls('GET', '/api/assistant/c-2')).toHaveLength(1);
		});

		it('opens on the conversation the hash names', async () => {
			backend(three());
			await show('#c-1');
			expect(tile('c-1').getAttribute('aria-current')).toBe('true');
			expect(text(one('chat-title'))).toBe('Board slow');
			expect(calls('GET', '/api/assistant/c-2')).toHaveLength(0);
		});

		it('opens on the newest when the hash names a conversation it does not have', async () => {
			backend(three());
			await show('#c-gone');
			expect(text(one('chat-title'))).toBe('Release notes');
			expect(location.hash).toBe('#c-2');
		});

		it('opens on an empty new conversation when there is none', async () => {
			backend([]);
			await show();
			expect(tiles()).toHaveLength(0);
			expect(one('conversations-none')).not.toBeNull();
			expect(text(one('chat-title'))).toBe('New conversation');
			expect(one('chat-empty')).not.toBeNull();
			expect(one('assistant-new')!.getAttribute('aria-current')).toBe('true');
			expect(one('assistant-off')).toBeNull();
			expect(one<HTMLButtonElement>('chat-send')!.disabled).toBe(true);
			expect(one('chat-refused')).toBeNull();
		});

		it('says inline that the conversations could not be read', async () => {
			backend(three());
			host.listRefusal = 'flai serve is not running';
			await show();
			expect(text(one('assistant-list-error'))).toBe(
				'Could not read the conversations: flai serve is not running'
			);
			expect(one('assistant-chat')).toBeNull();
		});

		it('links the IDs in why the conversations could not be read', async () => {
			backend(three());
			host.listRefusal = 'the store is held by S-1083, see I-0037';
			await show();
			expect(idLinks(one('assistant-list-error'))).toEqual([
				['S-1083', '/items/S-1083'],
				['I-0037', '/go/I-0037']
			]);
		});

		it('links the IDs in why a conversation could not be read', async () => {
			backend(three());
			host.readRefusal = 'its messages are held by T-4642';
			await show();
			expect(text(one('assistant-conversation-error'))).toBe(
				'Could not read the conversation c-2: its messages are held by T-4642'
			);
			expect(idLinks(one('assistant-conversation-error'))).toEqual([['T-4642', '/items/T-4642']]);
		});

		it('links the IDs in the chat’s title, and leaves a tile and its menu as text', async () => {
			backend([held('c-1', 'Why S-1083 waits', 1)]);
			await show();
			expect(idLinks(one('chat-title'))).toEqual([['S-1083', '/items/S-1083']]);
			expect(text(tile('c-1'))).toContain('Why S-1083 waits');
			expect(idLinks(tile('c-1'))).toEqual([]);
			await rightClick(tile('c-1'));
			expect(text(one('conversation-menu'))).toContain('Why S-1083 waits');
			expect(idLinks(one('conversation-menu'))).toEqual([]);
			expect(nested()).toBeNull();
		});
	});

	describe('opening a conversation', () => {
		it('marks an unread one read up to its newest message, and its tile read', async () => {
			backend(three());
			await show();
			expect(all('conversation-unread', tile('c-3'))).toHaveLength(1);
			expect(calls('PUT', '/api/assistant/c-2')).toHaveLength(0);
			tile('c-3').click();
			await settle();
			expect(text(one('chat-title'))).toBe('Flaky test');
			expect(calls('PUT', '/api/assistant/c-3').map((s) => s.body)).toEqual([{ at: at(2) }]);
			expect(all('conversation-unread', tile('c-3'))).toHaveLength(0);
		});

		it('starts a new conversation from New conversation', async () => {
			backend(three());
			await show();
			one('assistant-new')!.click();
			await settle();
			expect(text(one('chat-title'))).toBe('New conversation');
			expect(one('chat-empty')).not.toBeNull();
			expect(tiles().some((t) => t.getAttribute('aria-current') === 'true')).toBe(false);
		});
	});

	describe('sending', () => {
		it('sends in the conversation shown, then reads it and the list again', async () => {
			backend(three());
			await show();
			const lists = calls('GET', '/api/assistant').length;
			await send('And the changelog?');
			expect(calls('POST', '/api/assistant/c-2').map((s) => s.body)).toEqual([
				{ text: 'And the changelog?' }
			]);
			expect(calls('GET', '/api/assistant').length).toBe(lists + 1);
			expect(calls('GET', '/api/assistant/c-2?offset=2')).toHaveLength(1);
			expect(chatTexts().at(-1)).toBe('And the changelog?');
			expect(one<HTMLTextAreaElement>('chat-input')!.value).toBe('');
			expect(all('conversation-running', tile('c-2'))).toHaveLength(1);
			expect(text(one('chat-refused'))).toBe(TURN_RUNS);
		});

		it('starts a new conversation and shows it', async () => {
			backend(three());
			await show('#new');
			await send('Plan the next release');
			expect(calls('POST', '/api/assistant').map((s) => s.body)).toEqual([
				{ text: 'Plan the next release' }
			]);
			expect(location.hash).toBe('#c-new');
			expect(tile('c-new').getAttribute('aria-current')).toBe('true');
			expect(titles()[0]).toBe('Fresh');
			expect(chatTexts()).toEqual(['Plan the next release']);
		});

		it('sends what the operator allows for the message, of the permissions that are off (S-0970)', async () => {
			const permission = (name: string, on: boolean) => ({
				name,
				key: `roles.assistant.permissions.${name}`,
				on,
				meaning: 'It deploys.',
				risk: 'It replaces.'
			});
			host.permissions = [permission('use_kluster', true), permission('manage_deployments', false)];
			backend(three());
			await show();
			expect(one('chat-allow-use_kluster')).toBeNull();
			one('chat-allow-manage_deployments')!.click();
			flushSync();
			await send('Yes, deploy it');
			expect(calls('POST', '/api/assistant/c-2').map((s) => s.body)).toEqual([
				{ text: 'Yes, deploy it', allow: ['manage_deployments'] }
			]);
		});

		const refusalLabels = () =>
			all('action-button', one('assistant-error')!).map((b) => b.textContent!.trim());

		it('keeps the text and draws the refusal with its Turn on, and no command, when flai refuses', async () => {
			backend(three());
			await show();
			api.mockImplementationOnce(async () => refusedOff([turnOn(true)]));
			await send('Hello');
			expect(text(one('refusal-message'))).toBe(`Not sent: ${OFF_MESSAGE}`);
			expect(refusalLabels()).toEqual(['Turn on assistant']);
			expect(one('assistant-error')!.textContent).not.toContain('flai serve enable');
			expect(one<HTMLTextAreaElement>('chat-input')!.value).toBe('Hello');
		});

		it("offers Upgrade flai, and no command, for an older flai's refusal", async () => {
			backend(three());
			await show();
			api.mockImplementationOnce(async () => refusedOff());
			await send('Hello');
			expect(text(one('refusal-message'))).toBe(`Not sent: ${OFF_MESSAGE}`);
			expect(text(one('upgrade-need'))).toBe(
				'This flai cannot turn the assistant host action on from the dashboard yet.'
			);
			expect(refusalLabels()).toEqual(['Upgrade flai']);
			expect(one('assistant-error')!.textContent).not.toContain('flai serve enable');
		});

		it('draws no Turn on while the settings host action is off, but that it is turned on in a shell', async () => {
			backend(three());
			await show();
			api.mockImplementationOnce(async () => refusedOff([turnOn(false)]));
			await send('Hello');
			expect(refusalLabels()).toEqual([]);
			expect(text(one('action-shell-only'))).toContain('settings is turned on only in a shell');
			expect(one('assistant-error')!.textContent).not.toContain('flai serve enable');
		});

		it('says a refusal that names no host action word for word', async () => {
			backend(three());
			await show();
			const busy =
				'a turn runs in conversation c-2: wait for its reply, then send the message again';
			api.mockImplementationOnce(async () => answer(409, { error: busy }));
			await send('Hello');
			expect(text(one('assistant-error'))).toBe(`Not sent: ${busy}`);
		});
	});

	describe('following flai serve’s notices', () => {
		it('marks a tile running, shows the reply as it grows, and unread once ended', async () => {
			backend(three());
			await show();
			const lists = () => calls('GET', '/api/assistant').length;

			// another conversation's turn starts: its tile runs, and the list is read again
			const before = lists();
			host.conversations.get('c-1')!.summary.running = true;
			await notice('c-1', 'started');
			expect(all('conversation-running', tile('c-1'))).toHaveLength(1);
			expect(lists()).toBe(before + 1);

			// the open conversation's turn writes its reply: shown as it grows, reading nothing
			host.conversations.get('c-2')!.summary.running = true;
			await notice('c-2', 'started');
			const reading = lists();
			await notice('c-2', 'text', 'Draft');
			await notice('c-2', 'text', 'Draft of the notes');
			expect(lists()).toBe(reading);
			const writing = all('chat-message').at(-1)!;
			expect(writing.dataset.provisional).toBe('true');
			expect(text(writing.querySelector('[data-testid="chat-text"]'))).toBe('Draft of the notes');

			// it ends: the conversation is read again, its reply in it, and it stays read
			const c2 = host.conversations.get('c-2')!;
			c2.messages.push({ author: 'assistant', text: 'The notes', at: at(5) });
			c2.summary = { ...c2.summary, running: false, unread: true, last_at: at(5) };
			await notice('c-2', 'ended');
			expect(calls('GET', '/api/assistant/c-2?offset=2')).toHaveLength(1);
			expect(chatTexts().at(-1)).toBe('The notes');
			expect(all('chat-writing')).toHaveLength(0);
			expect(calls('PUT', '/api/assistant/c-2').map((s) => s.body)).toEqual([{ at: at(5) }]);
			expect(all('conversation-unread', tile('c-2'))).toHaveLength(0);

			// the other's ends while not open: unread, and the list is read again
			const ending = lists();
			const c1 = host.conversations.get('c-1')!;
			c1.summary = { ...c1.summary, running: false, unread: true, last_at: at(6) };
			await notice('c-1', 'ended');
			expect(lists()).toBe(ending + 1);
			expect(all('conversation-running', tile('c-1'))).toHaveLength(0);
			expect(all('conversation-unread', tile('c-1'))).toHaveLength(1);
			expect(titles()[0]).toBe('Board slow');
		});

		it('reads the list and the open conversation again on a reconnection', async () => {
			backend(three());
			await show();
			const lists = calls('GET', '/api/assistant').length;
			for (const l of events.listeners) l.change?.('system-flow.yaml', 'project');
			await settle();
			expect(calls('GET', '/api/assistant').length).toBe(lists + 1);
			expect(calls('GET', '/api/assistant/c-2?offset=2')).toHaveLength(1);
		});
	});

	describe('deleting', () => {
		const menuDelete = () =>
			one('conversation-menu')!.querySelector<HTMLButtonElement>('[data-action="delete"]')!;

		it('asks first, then deletes and shows the newest remaining when it was open', async () => {
			backend(three());
			await show();
			await rightClick(tile('c-2'));
			menuDelete().click();
			await settle();
			expect(one('conversation-menu')).toBeNull();
			expect(text(one('conversation-delete'))).toContain('Delete “Release notes”?');
			expect(calls('DELETE', '/api/assistant/c-2')).toHaveLength(0);

			one('conversation-delete-confirm')!.click();
			await settle();
			expect(calls('DELETE', '/api/assistant/c-2')).toHaveLength(1);
			expect(one('conversation-delete')).toBeNull();
			expect(titles()).toEqual(['Flaky test', 'Board slow']);
			expect(text(one('chat-title'))).toBe('Flaky test');
			expect(location.hash).toBe('#c-3');
		});

		it('deletes nothing when the operator keeps it', async () => {
			backend(three());
			await show();
			await rightClick(tile('c-1'));
			menuDelete().click();
			await settle();
			one('conversation-delete-cancel')!.click();
			await settle();
			expect(one('conversation-delete')).toBeNull();
			expect(sent.filter((s) => s.method === 'DELETE')).toHaveLength(0);
			expect(tiles()).toHaveLength(3);
		});

		it('refuses with its reason while its turn runs', async () => {
			backend([held('c-1', 'Board slow', 1, { running: true }), held('c-2', 'Release notes', 3)]);
			await show();
			await rightClick(tile('c-1'));
			const item = menuDelete();
			expect(item.disabled).toBe(true);
			expect(item.title).toBe(TURN_RUNS_DELETE);
			expect(text(item)).toContain(TURN_RUNS_DELETE);
		});

		it('refuses in the dialog when the turn started after it was asked', async () => {
			backend(three());
			await show();
			await rightClick(tile('c-1'));
			menuDelete().click();
			await settle();
			host.conversations.get('c-1')!.summary.running = true;
			await notice('c-1', 'started');
			one('conversation-delete-confirm')!.click();
			await settle();
			expect(text(one('conversation-delete-error'))).toBe(TURN_RUNS_DELETE);
			expect(sent.filter((s) => s.method === 'DELETE')).toHaveLength(0);
		});

		it('says flai’s refusal and keeps the conversation', async () => {
			backend(three());
			host.deleteRefusal = 'a turn runs in conversation c-1: wait for its reply';
			await show();
			await rightClick(tile('c-1'));
			menuDelete().click();
			await settle();
			one('conversation-delete-confirm')!.click();
			await settle();
			expect(text(one('conversation-delete-error'))).toBe(host.deleteRefusal);
			expect(tiles()).toHaveLength(3);
		});

		it('links the IDs in flai’s refusal', async () => {
			backend(three());
			host.deleteRefusal = 'S-1083 reads conversation c-1, as TH-1550 says';
			await show();
			await rightClick(tile('c-1'));
			menuDelete().click();
			await settle();
			one('conversation-delete-confirm')!.click();
			await settle();
			expect(text(one('conversation-delete-error'))).toBe(host.deleteRefusal);
			expect(idLinks(one('conversation-delete-error'))).toEqual([
				['S-1083', '/items/S-1083'],
				['TH-1550', '/threads?thread=TH-1550']
			]);
			expect(nested()).toBeNull();
		});
	});

	it('links the IDs in why the assistant is off', async () => {
		backend(three());
		host.on = false;
		host.why = 'the assistant waits for S-1083, as ADR-0181 decides';
		await show();
		expect(idLinks(one('assistant-off-why'))).toEqual([
			['S-1083', '/items/S-1083'],
			['ADR-0181', '/go/ADR-0181']
		]);
	});

	it('says the assistant is off, why, and where to turn it on, and refuses sends', async () => {
		backend(three());
		host.on = false;
		host.why = WHY;
		await show();
		expect(text(one('assistant-off-why'))).toBe(WHY);
		const links = [...one('assistant-off')!.querySelectorAll('a')].map((a) =>
			a.getAttribute('href')
		);
		expect(links).toEqual(['/workflow/assistant?tab=settings', '/settings/agents#assistant']);
		expect(text(one('assistant-off'))).toContain(
			'turns the assistant on, its host action included'
		);
		expect(tiles()).toHaveLength(0);
		expect(text(one('chat-refused'))).toBe(WHY);
		await send('Hello');
		expect(one<HTMLButtonElement>('chat-send')!.disabled).toBe(true);
		expect(sent.filter((s) => s.method === 'POST')).toHaveLength(0);
	});
});
