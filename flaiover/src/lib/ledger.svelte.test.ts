// S-1141: how many lines of the ledger need the operator, kept true for the whole tab.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { GATHER_MS, RETRY_MS } from './events';
import { LEDGER_EVERY_MS, ledgerState } from './ledger.svelte';
import { projectState, resetForTests } from './project.svelte';

/** Stands in for the browser's WebSocket: a test sends its messages and drops it. */
class FakeWebSocket {
	static opened: FakeWebSocket[] = [];
	closed = false;
	onmessage: ((e: { data: string }) => void) | null = null;
	onclose: (() => void) | null = null;
	constructor(public url: string) {
		FakeWebSocket.opened.push(this);
	}
	close() {
		this.closed = true;
	}
	send(m: object) {
		this.onmessage?.({ data: JSON.stringify(m) });
	}
}
const socket = () => FakeWebSocket.opened.at(-1)!;
const change = (kind: string, path = 'x.md') => ({ type: 'change', path, kind });

const count = (needs_you_count: number) =>
	new Response(JSON.stringify({ delegate: 'on', needs_you_count, to_take: 0 }));
const refusal = (status: number) => new Response(JSON.stringify({ error: 'cannot' }), { status });

describe('ledgerState (S-1141)', () => {
	const fetch = vi.fn<(url: string) => Promise<Response>>();
	const asked = () => fetch.mock.calls.map(([url]) => url);
	const settle = () => vi.advanceTimersByTimeAsync(0);
	/** Each request from here on waits for the test to answer it, in any order. */
	const hold = () => {
		const answers: ((r: Response) => void)[] = [];
		fetch.mockImplementation(() => new Promise((answer) => answers.push(answer)));
		return answers;
	};
	const begin = async (n = 3) => {
		fetch.mockImplementation(async () => count(n));
		ledgerState.start();
		await settle();
		fetch.mockClear();
	};

	beforeEach(() => {
		vi.useFakeTimers();
		resetForTests();
		projectState.pick('alpha', false);
		FakeWebSocket.opened = [];
		fetch.mockReset();
		vi.stubGlobal('WebSocket', FakeWebSocket);
		vi.stubGlobal('fetch', fetch);
	});
	afterEach(() => {
		ledgerState.stop();
		resetForTests();
		vi.unstubAllGlobals();
		vi.useRealTimers();
	});

	it('asks for the count alone, once, when it starts', async () => {
		fetch.mockImplementation(async () => count(3));
		expect(ledgerState.needsYou).toBe(0);
		ledgerState.start();
		ledgerState.start();
		await settle();
		expect(asked()).toEqual(['/api/ledger?count=1&project=alpha']);
		expect(ledgerState.needsYou).toBe(3);
		expect(FakeWebSocket.opened).toHaveLength(1);
	});

	describe('asks again', () => {
		it.each([
			['a change to a thread', change('thread')],
			['a change to an item', change('item')],
			['a change to a document', change('document')],
			['a run of the delegate', { type: 'agent', story: 'delegate' }]
		])('on %s', async (_, message) => {
			await begin(3);
			fetch.mockImplementation(async () => count(4));
			socket().send(message);
			await vi.advanceTimersByTimeAsync(GATHER_MS);
			expect(asked()).toHaveLength(1);
			expect(ledgerState.needsYou).toBe(4);
		});

		it('once for changes that arrive together', async () => {
			await begin();
			for (const kind of ['thread', 'item', 'document']) socket().send(change(kind));
			socket().send({ type: 'agent', story: 'delegate' });
			await vi.advanceTimersByTimeAsync(GATHER_MS * 4);
			expect(asked()).toHaveLength(1);
		});

		it('every five minutes', async () => {
			await begin();
			expect(LEDGER_EVERY_MS).toBe(300_000);
			await vi.advanceTimersByTimeAsync(LEDGER_EVERY_MS - 1);
			expect(asked()).toHaveLength(0);
			await vi.advanceTimersByTimeAsync(1);
			expect(asked()).toHaveLength(1);
			await vi.advanceTimersByTimeAsync(LEDGER_EVERY_MS);
			expect(asked()).toHaveLength(2);
		});

		it('once the events are back after they were away', async () => {
			await begin();
			socket().onclose!();
			await vi.advanceTimersByTimeAsync(RETRY_MS);
			socket().send({ type: 'ready' });
			await vi.advanceTimersByTimeAsync(GATHER_MS);
			expect(asked()).toHaveLength(1);
		});

		it('not on a change to anything else, nor on a run of another agent', async () => {
			await begin();
			socket().send(change('narrative'));
			socket().send({ type: 'agent', story: 'S-0001' });
			await vi.advanceTimersByTimeAsync(GATHER_MS * 4);
			expect(asked()).toHaveLength(0);
		});
	});

	describe('a count that cannot be read', () => {
		it.each([
			['is refused', async () => refusal(503)],
			['is no JSON', async () => new Response('<html>')],
			['gets no answer', async () => Promise.reject(new TypeError('Failed to fetch'))]
		])('leaves the last one when it %s, and the next one read counts', async (_, answer) => {
			await begin(3);
			fetch.mockImplementation(answer);
			await ledgerState.refresh();
			expect(ledgerState.needsYou).toBe(3);
			fetch.mockImplementation(async () => count(0));
			await vi.advanceTimersByTimeAsync(LEDGER_EVERY_MS);
			expect(ledgerState.needsYou).toBe(0);
		});

		it('is none at all with a flai too old to have the ledger', async () => {
			await begin(3);
			fetch.mockImplementation(async () => refusal(501));
			await ledgerState.refresh();
			expect(ledgerState.data).toBeNull();
			expect(ledgerState.needsYou).toBe(0);
		});
	});

	it('keeps the newest of requests that overlap', async () => {
		await begin();
		const answers = hold();
		void ledgerState.refresh();
		void ledgerState.refresh();
		answers[1](count(5));
		await settle();
		answers[0](count(9));
		await settle();
		expect(ledgerState.needsYou).toBe(5);
	});

	describe('across a project switch', () => {
		it('clears the count at once, and follows and asks the project picked', async () => {
			await begin(3);
			const answers = hold();
			projectState.pick('beta', false);
			ledgerState.restart();
			expect(ledgerState.needsYou).toBe(0);
			expect(FakeWebSocket.opened[0].closed).toBe(true);
			expect(socket().url).toMatch(/\/api\/events\?project=beta$/);
			expect(asked()).toEqual(['/api/ledger?count=1&project=beta']);
			answers[0](count(7));
			await settle();
			expect(ledgerState.needsYou).toBe(7);
			// one timer, not the former project's too
			await vi.advanceTimersByTimeAsync(LEDGER_EVERY_MS);
			expect(asked()).toHaveLength(2);
		});

		it('drops an answer for the former project, whichever comes first', async () => {
			await begin(3);
			const answers = hold();
			void ledgerState.refresh();
			projectState.pick('beta', false);
			ledgerState.restart();
			answers[0](count(9));
			await settle();
			expect(ledgerState.needsYou).toBe(0);
			answers[1](count(1));
			await settle();
			expect(ledgerState.needsYou).toBe(1);
		});

		it('drops it also when the operator is back on that project by then', async () => {
			await begin(3);
			const answers = hold();
			void ledgerState.refresh();
			for (const key of ['beta', 'alpha']) {
				projectState.pick(key, false);
				ledgerState.restart();
			}
			answers[0](count(9));
			await settle();
			expect(ledgerState.needsYou).toBe(0);
		});

		it('leaves none when the project picked cannot be read', async () => {
			await begin(3);
			fetch.mockImplementation(async () => refusal(503));
			projectState.pick('beta', false);
			ledgerState.restart();
			await settle();
			expect(ledgerState.needsYou).toBe(0);
		});
	});

	describe('a repository offered for import', () => {
		const offer = () =>
			(projectState.list = [{ key: 'alpha', name: 'Alpha', connected: true, candidate: true }]);

		it('has no count, and is not asked for one', async () => {
			offer();
			ledgerState.start();
			await settle();
			expect(asked()).toEqual([]);
			expect(ledgerState.needsYou).toBe(0);
		});

		it('has none either once the list says so after a count was read', async () => {
			await begin(3);
			offer();
			expect(ledgerState.needsYou).toBe(0);
		});
	});

	it('asks nothing once stopped, and takes no answer still on its way', async () => {
		await begin(3);
		const answers = hold();
		void ledgerState.refresh();
		socket().send(change('thread'));
		ledgerState.stop();
		expect(socket().closed).toBe(true);
		answers[0](count(9));
		await vi.advanceTimersByTimeAsync(LEDGER_EVERY_MS * 2);
		expect(asked()).toHaveLength(1);
		expect(ledgerState.needsYou).toBe(0);
	});

	it('restart does nothing before it has started (the login page)', async () => {
		ledgerState.restart();
		await vi.advanceTimersByTimeAsync(LEDGER_EVERY_MS);
		expect(asked()).toEqual([]);
		expect(FakeWebSocket.opened).toEqual([]);
	});
});
