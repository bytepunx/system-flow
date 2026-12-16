import { describe, expect, it } from 'vitest';
import {
	allowOf,
	applyNotice,
	deleteGate,
	emptyState,
	fromList,
	initialSelection,
	lastActivity,
	mergeConversation,
	messageText,
	offsetOf,
	opened,
	orderConversations,
	permissionLabel,
	readAt,
	readAtOf,
	sendGate,
	sendParams,
	shownMessages,
	TURN_RUNS,
	type AssistantConversation,
	type AssistantList,
	type AssistantMessage,
	type AssistantState,
	type ConversationSummary
} from './assistant';

// The Assistant page's model (S-0955): the rail's order, unread marks, and running state from
// assistant.list and flai serve's assistant notices (ADR-0374), with no timer.

const ZERO = '0001-01-01T00:00:00Z';

function tile(
	id: string,
	last_at: string,
	more: Partial<ConversationSummary> = {}
): ConversationSummary {
	return {
		id,
		title: `About ${id}`,
		updated: last_at === ZERO ? '2026-12-01T00:00:00Z' : last_at,
		last_at,
		last_author: 'assistant',
		unread: false,
		running: false,
		...more
	};
}

function list(conversations: ConversationSummary[], on = true, why = ''): AssistantList {
	return { on, why, conversations };
}

const A = 'c-20261210T090000Z-aaaaaa';
const B = 'c-20261211T090000Z-bbbbbb';
const C = 'c-20261212T090000Z-cccccc';

function state(conversations: ConversationSummary[]): AssistantState {
	return fromList(list(conversations), emptyState(), null);
}

function conversation(
	id: string,
	more: Partial<AssistantConversation> = {}
): AssistantConversation {
	const messages: AssistantMessage[] = [
		{ author: 'operator', text: 'What is ready?', at: '2026-12-12T09:00:00Z' },
		{ author: 'assistant', text: 'S-0955.', at: '2026-12-12T09:01:00Z' }
	];
	return {
		id,
		title: 'What is ready?',
		updated: '2026-12-12T09:01:00Z',
		unread: false,
		running: false,
		offset: 0,
		total: messages.length,
		messages,
		...more
	};
}

describe('the rail order', () => {
	it("orders by the last message's time, newest first, whoever wrote it", () => {
		const ordered = orderConversations([
			tile(A, '2026-12-12T08:00:00Z', { last_author: 'operator' }),
			tile(B, '2026-12-12T10:00:00Z'),
			tile(C, '2026-12-12T09:00:00Z', { last_author: 'flai' })
		]);
		expect(ordered.map((c) => c.id)).toEqual([B, C, A]);
	});

	it('falls back to updated for a conversation with no message, and keeps ties in order', () => {
		const empty = tile(A, ZERO, { updated: '2026-12-12T09:30:00Z', last_author: '' });
		expect(lastActivity(empty)).toBe(Date.parse('2026-12-12T09:30:00Z'));
		const ordered = orderConversations([
			tile(B, '2026-12-12T09:00:00Z'),
			tile(C, '2026-12-12T09:00:00Z'),
			empty
		]);
		expect(ordered.map((c) => c.id)).toEqual([A, B, C]);
	});

	it('orders the list it is given and leaves the answer as it was', () => {
		const answer = list([tile(A, '2026-12-12T08:00:00Z'), tile(B, '2026-12-12T10:00:00Z')]);
		const s = fromList(answer, emptyState(), null);
		expect(s.conversations.map((c) => c.id)).toEqual([B, A]);
		expect(answer.conversations.map((c) => c.id)).toEqual([A, B]);
	});
});

describe('the running state', () => {
	it('runs from started, through text, until ended', () => {
		let s = state([tile(A, '2026-12-12T08:00:00Z'), tile(B, '2026-12-12T09:00:00Z')]);
		const started = applyNotice(s, A, 'started', undefined, null);
		s = started.state;
		expect(s.conversations.find((c) => c.id === A)!.running).toBe(true);
		expect(s.conversations.find((c) => c.id === B)!.running).toBe(false);
		expect(started.readList).toBe(true);
		s = applyNotice(s, A, 'text', 'Hel', null).state;
		expect(s.conversations.find((c) => c.id === A)!.running).toBe(true);
		const ended = applyNotice(s, A, 'ended', undefined, null);
		expect(ended.state.conversations.find((c) => c.id === A)!.running).toBe(false);
		expect(ended.readList).toBe(true);
		expect(ended.readOpen).toBe(false);
	});

	it('reads the open conversation again when its turn ends', () => {
		const s = state([tile(A, '2026-12-12T08:00:00Z', { running: true })]);
		expect(applyNotice(s, A, 'ended', undefined, A).readOpen).toBe(true);
	});

	it('asks for the list once for a conversation the rail lacks, until the list is read', () => {
		let s = state([tile(A, '2026-12-12T08:00:00Z')]);
		const first = applyNotice(s, C, 'text', 'Hi', null);
		expect(first.readList).toBe(true);
		expect(first.state.stale).toBe(true);
		expect(first.state.conversations.map((c) => c.id)).toEqual([A]);
		expect(first.state.replies[C]).toBe('Hi');
		s = first.state;
		const again = applyNotice(s, C, 'text', 'Hi there', null);
		expect(again.readList).toBe(false);
		const runs = tile(C, '2026-12-12T09:00:00Z', { running: true });
		s = fromList(list([tile(A, '2026-12-12T08:00:00Z'), runs]), again.state, null);
		expect(s.stale).toBe(false);
		expect(s.conversations.map((c) => c.id)).toEqual([C, A]);
		expect(s.replies[C]).toBe('Hi there');
	});

	it('takes running and the reply from a list read after a missed notice', () => {
		let s = state([tile(A, '2026-12-12T08:00:00Z')]);
		s = applyNotice(s, A, 'text', 'Half a reply', null).state;
		s = fromList(list([tile(A, '2026-12-12T08:05:00Z', { unread: true })]), s, null);
		expect(s.conversations[0].running).toBe(false);
		expect(s.replies).toEqual({});
	});
});

describe('the unread mark', () => {
	it('marks a conversation unread when its turn ends while it is not open', () => {
		let s = state([tile(A, '2026-12-12T08:00:00Z'), tile(B, '2026-12-12T09:00:00Z')]);
		s = applyNotice(s, A, 'started', undefined, B).state;
		s = applyNotice(s, A, 'ended', undefined, B).state;
		expect(s.conversations.find((c) => c.id === A)!.unread).toBe(true);
		expect(s.conversations.find((c) => c.id === B)!.unread).toBe(false);
	});

	it('leaves the open conversation read when its turn ends', () => {
		let s = state([tile(A, '2026-12-12T08:00:00Z')]);
		s = applyNotice(s, A, 'started', undefined, A).state;
		s = applyNotice(s, A, 'ended', undefined, A).state;
		expect(s.conversations[0].unread).toBe(false);
	});

	it('clears the mark on open, and sends the newest message seen as at', () => {
		let s = state([tile(A, '2026-12-12T09:01:00Z', { unread: true })]);
		const c = conversation(A, { unread: true });
		s = opened(s, c);
		expect(s.conversations[0].unread).toBe(false);
		expect(readAt(c)).toBe('2026-12-12T09:01:00Z');
		expect(readAt(conversation(A, { messages: [], total: 0 }))).toBe('');
	});

	it('shows the open conversation read in a list that still says unread', () => {
		const a = tile(A, '2026-12-12T09:01:00Z', { unread: true });
		const b = tile(B, '2026-12-12T09:00:00Z', { unread: true });
		const s = fromList(list([a, b]), emptyState(), A);
		expect(s.conversations.map((c) => [c.id, c.unread])).toEqual([
			[A, false],
			[B, true]
		]);
	});
});

describe('the reply as it is written', () => {
	it('replaces the reply with each text notice, since each holds the whole reply so far', () => {
		let s = state([tile(A, '2026-12-12T09:00:00Z')]);
		const c = conversation(A, { running: true });
		s = applyNotice(s, A, 'started', undefined, A).state;
		expect(shownMessages(s, c)).toEqual(c.messages);
		s = applyNotice(s, A, 'text', 'The board', A).state;
		s = applyNotice(s, A, 'text', 'The board has two ready stories.', A).state;
		const shown = shownMessages(s, c);
		expect(shown).toHaveLength(3);
		expect(shown[2]).toEqual({
			author: 'assistant',
			text: 'The board has two ready stories.',
			at: '',
			provisional: true
		});
	});

	it('keeps the reply shown after the turn ends until the conversation is read again', () => {
		let s = state([tile(A, '2026-12-12T09:00:00Z')]);
		s = applyNotice(s, A, 'text', 'Done.', A).state;
		s = applyNotice(s, A, 'ended', undefined, A).state;
		expect(shownMessages(s, conversation(A)).at(-1)!.text).toBe('Done.');
		const read = conversation(A, {
			messages: [
				...conversation(A).messages,
				{ author: 'assistant', text: 'Done.', at: '2026-12-12T09:02:00Z' }
			],
			total: 3
		});
		s = opened(s, read);
		expect(s.replies).toEqual({});
		expect(shownMessages(s, read)).toEqual(read.messages);
	});

	it('keeps the reply while a conversation read mid-turn still runs', () => {
		let s = state([tile(A, '2026-12-12T09:00:00Z')]);
		s = applyNotice(s, A, 'text', 'Writing', A).state;
		s = opened(s, conversation(A, { running: true }));
		expect(s.replies[A]).toBe('Writing');
		expect(s.conversations[0].running).toBe(true);
	});

	it('shows nothing with no conversation open', () => {
		expect(shownMessages(emptyState(), null)).toEqual([]);
	});
});

describe('reading a conversation again from where it left off', () => {
	it('appends what a read from the end added, and takes any other read whole', () => {
		const first = conversation(A);
		const more = conversation(A, {
			offset: 2,
			total: 3,
			messages: [{ author: 'operator', text: 'Thanks', at: '2026-12-12T09:03:00Z' }]
		});
		const merged = mergeConversation(first, more);
		expect(merged.offset).toBe(0);
		expect(merged.total).toBe(3);
		expect(merged.messages.map((m) => m.text)).toEqual(['What is ready?', 'S-0955.', 'Thanks']);
		expect(mergeConversation(null, more)).toBe(more);
		expect(mergeConversation(conversation(B), more)).toBe(more);
		expect(mergeConversation(first, { ...more, offset: 1 })).toEqual({ ...more, offset: 1 });
	});
});

describe('the initial selection', () => {
	it('opens the newest conversation', () => {
		const s = state([tile(A, '2026-12-12T08:00:00Z'), tile(B, '2026-12-12T10:00:00Z')]);
		expect(initialSelection(s)).toBe(B);
	});

	it('opens an empty new conversation when there is none', () => {
		expect(initialSelection(state([]))).toBeNull();
		expect(initialSelection(emptyState())).toBeNull();
	});
});

describe('sending and deleting', () => {
	const why =
		'the host action "assistant" is not enabled for this project. On the host, in the project, run: flai serve enable assistant';

	it("refuses with flai's reason while the assistant is off", () => {
		const s = fromList(list([], false, why), emptyState(), null);
		expect(sendGate(s, null)).toEqual({ allowed: false, why });
	});

	it('refuses while a turn runs in the conversation, and allows another or a new one', () => {
		const s = state([
			tile(A, '2026-12-12T08:00:00Z', { running: true }),
			tile(B, '2026-12-12T09:00:00Z')
		]);
		expect(sendGate(s, A)).toEqual({ allowed: false, why: TURN_RUNS });
		expect(sendGate(s, B)).toEqual({ allowed: true, why: '' });
		expect(sendGate(s, null)).toEqual({ allowed: true, why: '' });
	});

	it('allows a send again once the turn ends', () => {
		let s = state([tile(A, '2026-12-12T08:00:00Z')]);
		s = applyNotice(s, A, 'started', undefined, A).state;
		expect(sendGate(s, A).allowed).toBe(false);
		s = applyNotice(s, A, 'ended', undefined, A).state;
		expect(sendGate(s, A).allowed).toBe(true);
	});

	it('refuses a delete with its reason while the turn runs', () => {
		const runs = tile(A, '2026-12-12T08:00:00Z', { running: true });
		const s = state([runs, tile(B, '2026-12-12T09:00:00Z')]);
		expect(deleteGate(s, A).allowed).toBe(false);
		expect(deleteGate(s, A).why).toContain('wait for its reply');
		expect(deleteGate(s, B)).toEqual({ allowed: true, why: '' });
	});
});

describe("the requests' checks", () => {
	it('takes a text with words in it, as written', () => {
		expect(messageText({ text: '  Hello\n' })).toBe('  Hello\n');
		expect(messageText({ text: ' \n' })).toBeNull();
		expect(messageText({ text: 3 })).toBeNull();
		expect(messageText({})).toBeNull();
		expect(messageText(null)).toBeNull();
	});

	it('takes an at that is a string, or none for now', () => {
		expect(readAtOf({ at: '2026-12-12T09:01:00Z' })).toBe('2026-12-12T09:01:00Z');
		expect(readAtOf({})).toBe('');
		expect(readAtOf(null)).toBe('');
		expect(readAtOf({ at: 5 })).toBeNull();
	});

	it('takes an offset that is a whole number from 0, or none for 0', () => {
		expect(offsetOf(null)).toBe(0);
		expect(offsetOf('')).toBe(0);
		expect(offsetOf('12')).toBe(12);
		expect(offsetOf('-1')).toBeNull();
		expect(offsetOf('1.5')).toBeNull();
		expect(offsetOf('x')).toBeNull();
	});
});

describe('allowing the assistant a permission for a message (S-0970)', () => {
	const permission = (name: string, on: boolean) => ({
		name,
		key: `roles.assistant.permissions.${name}`,
		on,
		meaning: `Lets it ${name}.`,
		risk: 'It may go wrong.'
	});

	it('offers those that are off, and none from a flai that lists none', () => {
		const permissions = [permission('use_kluster', true), permission('run_scripts', false)];
		const s = fromList({ ...list([]), permissions }, emptyState(), null);
		expect(s.allowable.map((p) => p.name)).toEqual(['run_scripts']);
		expect(fromList(list([]), s, null).allowable).toEqual([]);
	});

	it('reads the names a send allows, none when it has none, and refuses anything else', () => {
		expect(allowOf({ text: 'Hi', allow: ['run_scripts'] })).toEqual(['run_scripts']);
		expect(allowOf({ text: 'Hi' })).toEqual([]);
		expect(allowOf(null)).toEqual([]);
		expect(allowOf({ allow: 'run_scripts' })).toBeNull();
		expect(allowOf({ allow: ['run_scripts', 3] })).toBeNull();
	});

	it('asks with allow only when something is allowed, and names a permission in words', () => {
		expect(sendParams('Hi', [])).toEqual({ text: 'Hi' });
		expect(sendParams('Hi', ['use_kluster'])).toEqual({ text: 'Hi', allow: ['use_kluster'] });
		expect(permissionLabel('manage_deployments')).toBe('Manage deployments');
	});
});
