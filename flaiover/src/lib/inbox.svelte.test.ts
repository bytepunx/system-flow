import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { inboxState, notificationTitle, type Inbox, type InboxEntry } from './inbox.svelte';
import { projectState, resetForTests } from './project.svelte';

const goto = vi.fn();
vi.mock('$app/navigation', () => ({ goto: (...args: unknown[]) => goto(...args) }));

/** Stands in for the browser's WebSocket: records where each one connects and whether it closed. */
class FakeWebSocket {
	static opened: FakeWebSocket[] = [];
	closed = false;
	constructor(public url: string) {
		FakeWebSocket.opened.push(this);
	}
	close() {
		this.closed = true;
	}
}

/** The path and query each socket was opened on. */
const paths = () =>
	FakeWebSocket.opened.map((e) => {
		const u = new URL(e.url);
		return u.pathname + u.search;
	});

describe('inboxState across a project switch (S-0095)', () => {
	beforeEach(() => {
		resetForTests();
		FakeWebSocket.opened = [];
		vi.stubGlobal('WebSocket', FakeWebSocket);
		vi.stubGlobal(
			'fetch',
			vi.fn(
				async (url: string) =>
					new Response(
						JSON.stringify({
							total: 1,
							counts: { thread: 0, question: 0, review: 1, blocked: 0, overlap: 0 },
							entries: [{ key: `review:${url}`, kind: 'review', title: 'x', href: '/' }],
							notes: []
						})
					)
			)
		);
	});
	afterEach(() => {
		inboxState.stop();
		vi.unstubAllGlobals();
	});

	it("restart listens to the picked project's events and drops the old stream", async () => {
		projectState.pick('alpha', false);
		inboxState.start();
		await vi.waitFor(() => expect(inboxState.data).not.toBeNull());
		expect(paths()).toEqual(['/api/events?project=alpha']);

		projectState.pick('beta', false);
		inboxState.restart();
		expect(FakeWebSocket.opened[0].closed).toBe(true);
		expect(paths()).toEqual(['/api/events?project=alpha', '/api/events?project=beta']);
		// the new project's inbox is asked, not the old one's kept on show
		await vi.waitFor(() =>
			expect(inboxState.data?.entries[0].key).toBe('review:/api/inbox?project=beta')
		);
	});

	it('restart does nothing before the inbox has started (the login page)', () => {
		inboxState.restart();
		expect(FakeWebSocket.opened).toEqual([]);
	});
});

/** Stands in for the browser's Notification: records each one raised, granted from the start. */
class FakeNotification {
	static permission = 'granted';
	static raised: FakeNotification[] = [];
	onclick: (() => void) | null = null;
	closed = false;
	constructor(
		public title: string,
		public options: NotificationOptions
	) {
		FakeNotification.raised.push(this);
	}
	close() {
		this.closed = true;
	}
}

describe('desktop notifications (S-0880)', () => {
	let entries: InboxEntry[] = [];
	const inbox = (): Inbox => ({
		total: entries.length,
		counts: { thread: entries.length, question: 0, review: 0, blocked: 0, overlap: 0 },
		entries,
		notes: []
	});

	beforeEach(() => {
		resetForTests();
		goto.mockClear();
		FakeNotification.raised = [];
		entries = [{ key: 'thread:TH-0001', kind: 'thread', title: 'first', href: '/threads' }];
		vi.stubGlobal('WebSocket', FakeWebSocket);
		vi.stubGlobal('Notification', FakeNotification);
		vi.stubGlobal(
			'fetch',
			vi.fn(async () => new Response(JSON.stringify(inbox())))
		);
		localStorage.setItem('flaiover.inbox.notify', 'on');
		projectState.list = [{ key: 'harbour', name: 'Harbour Lights', connected: true }];
		projectState.pick('harbour', false);
	});
	afterEach(() => {
		inboxState.stop();
		localStorage.removeItem('flaiover.inbox.notify');
		vi.unstubAllGlobals();
	});

	it("names the project and opens the entry's page in its project on a click", async () => {
		// restart forgets what an earlier test left known, so only what appears after the first look is news
		inboxState.start();
		inboxState.restart();
		await vi.waitFor(() => expect(inboxState.data?.entries).toHaveLength(1));
		expect(FakeNotification.raised).toEqual([]);

		entries = [
			...entries,
			{
				key: 'thread:TH-0002',
				kind: 'thread',
				title: 'Plan for S-0002',
				detail: 'on S-0002',
				href: '/items/S-0002?thread=TH-0002'
			}
		];
		const focus = vi.spyOn(window, 'focus').mockImplementation(() => {});
		await inboxState.refresh();
		expect(FakeNotification.raised).toHaveLength(1);
		const n = FakeNotification.raised[0];
		expect(n.title).toBe('Harbour Lights: Plan for S-0002');
		expect(n.options).toMatchObject({ body: 'on S-0002', tag: 'thread:TH-0002' });

		// the tab switched project since: the click still opens the entry's own project
		projectState.pick('other', false);
		n.onclick?.();
		expect(focus).toHaveBeenCalled();
		expect(n.closed).toBe(true);
		expect(goto).toHaveBeenCalledWith('/items/S-0002?thread=TH-0002&project=harbour');
	});

	it('falls back to the key, then to flaiover, for a project with no name', () => {
		expect(notificationTitle({ key: 'harbour', name: '' }, 'harbour', 'x')).toBe('harbour: x');
		expect(notificationTitle(undefined, 'harbour', 'x')).toBe('harbour: x');
		expect(notificationTitle(undefined, null, 'x')).toBe('flaiover: x');
	});
});
