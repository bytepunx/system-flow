// The Assistant page's model (S-0955): the operator's conversations with the project's assistant as
// flai's assistant.list and assistant.get answer them (ADR-0374), and how the page follows flai
// serve's assistant notices with no timer: the rail newest activity first, each tile's unread mark
// and running state, the reply as it is written, which conversation the page opens on, whether the
// operator may send or delete, and the checks of what the page's requests carry. Nothing here
// reads or writes: the page holds an AssistantState and replaces it with what these answer.

import type { AssistantStep } from './events';

/** Who wrote a message: the operator, the assistant, or flai saying that a turn failed. */
export type Author = 'operator' | 'assistant' | 'flai';

/** One conversation as assistant.list answers it; times are RFC 3339, a Go zero time for none. */
export type ConversationSummary = {
	id: string;
	title: string;
	updated: string;
	/** Its last message's time and author. */
	last_at: string;
	last_author: Author | '';
	/** Whether its newest message is a reply the operator has not read. */
	unread: boolean;
	/** Whether a turn runs in it. */
	running: boolean;
};

/** assistant.list's answer: whether the assistant may run, why not, and its conversations. */
export type AssistantList = {
	on: boolean;
	/** Which of the assistant host action and assistant.agent is off, and how to turn it on. */
	why: string;
	/** Newest activity first; empty while the assistant is off. */
	conversations: ConversationSummary[];
};

/** One message of a conversation. */
export type AssistantMessage = { author: Author; text: string; at: string };

/** assistant.get's answer: a conversation's messages from offset, newest last, of total. */
export type AssistantConversation = {
	id: string;
	title: string;
	updated: string;
	unread: boolean;
	running: boolean;
	offset: number;
	total: number;
	messages: AssistantMessage[];
};

/** A message as the chat shows it: provisional, with no at, for the reply a turn is writing. */
export type ShownMessage = AssistantMessage & { provisional?: boolean };

/** What the page holds of the conversations, and of the replies being written. */
export type AssistantState = {
	on: boolean;
	why: string;
	/** The rail's tiles, newest activity first. */
	conversations: ConversationSummary[];
	/** The reply each turn has written so far, by conversation, until it is read again. */
	replies: Record<string, string>;
	/** Whether a read of the list was asked for, for a notice of a conversation the list lacks. */
	stale: boolean;
};

/** What a notice changes, and what the page reads again for it. */
export type NoticeEffect = {
	state: AssistantState;
	/** Read assistant.list again: a turn started or ended, or a conversation the rail lacks moved. */
	readList: boolean;
	/** Read the open conversation again: its turn ended, so its reply is in it. */
	readOpen: boolean;
};

/** Whether the operator may do something, and why not. */
export type Gate = { allowed: boolean; why: string };

/** The state before the first list is read: off, with nothing to say yet. */
export function emptyState(): AssistantState {
	return { on: false, why: '', conversations: [], replies: {}, stale: false };
}

/** A conversation's last activity in milliseconds: its last message's time, else its updated. */
export function lastActivity(c: Pick<ConversationSummary, 'last_at' | 'updated'>): number {
	const last = Date.parse(c.last_at);
	// a conversation with no message has Go's zero time, year 1, as last_at
	if (Number.isFinite(last) && last > 0) return last;
	const updated = Date.parse(c.updated);
	return Number.isFinite(updated) ? updated : 0;
}

/** The conversations newest activity first, those at the same time in the order given. */
export function orderConversations(list: readonly ConversationSummary[]): ConversationSummary[] {
	return [...list].sort((a, b) => lastActivity(b) - lastActivity(a));
}

/**
 * The state assistant.list's answer gives: the rail in order, the replies of the turns that still
 * run, and the open conversation read, since the page marks read whatever it shows.
 */
export function fromList(
	list: AssistantList,
	prev: AssistantState,
	open: string | null
): AssistantState {
	const ordered = orderConversations(list.conversations);
	const conversations = ordered.map((c) => (c.id === open ? { ...c, unread: false } : c));
	const running = new Set(conversations.filter((c) => c.running).map((c) => c.id));
	const replies = Object.fromEntries(
		Object.entries(prev.replies).filter(([id]) => running.has(id))
	);
	return { on: list.on, why: list.why, conversations, replies, stale: false };
}

/** The state with one tile changed, or as it was when the rail lacks the conversation. */
function withTile(
	state: AssistantState,
	id: string,
	change: Partial<ConversationSummary>
): AssistantState {
	return {
		...state,
		conversations: state.conversations.map((c) => (c.id === id ? { ...c, ...change } : c))
	};
}

/**
 * The state after flai serve's notice that a turn in a conversation started, wrote more of its
 * reply (text, the whole reply so far), or ended, with open the conversation the page shows. An
 * ended turn's conversation is unread unless it is open; its reply stays shown until the
 * conversation is read again. A notice of a conversation the rail lacks asks for the list once.
 */
export function applyNotice(
	state: AssistantState,
	conversation: string,
	step: AssistantStep,
	text: string | undefined,
	open: string | null
): NoticeEffect {
	const known = state.conversations.some((c) => c.id === conversation);
	const ended = step === 'ended';
	const tile = ended
		? { running: false, ...(conversation === open ? {} : { unread: true }) }
		: { running: true };
	let next = withTile(state, conversation, tile);
	if (step === 'text' && text !== undefined)
		next = { ...next, replies: { ...next.replies, [conversation]: text } };
	// a turn that started or ended moved its conversation's last message; text alone moves nothing
	const readList = step !== 'text' || (!known && !state.stale);
	if (readList) next = { ...next, stale: true };
	return { state: next, readList, readOpen: ended && conversation === open };
}

/**
 * The state once the page has read a conversation and shows it: its tile read and running as read,
 * and the reply being written dropped once its turn is over, since the reply is then in it.
 */
export function opened(state: AssistantState, conversation: AssistantConversation): AssistantState {
	const next = withTile(state, conversation.id, {
		unread: false,
		running: conversation.running
	});
	if (conversation.running || !(conversation.id in next.replies)) return next;
	const replies = { ...next.replies };
	delete replies[conversation.id];
	return { ...next, replies };
}

/** The at to mark a conversation read with: its newest message's, or "" (now) for none. */
export function readAt(conversation: AssistantConversation): string {
	return conversation.messages.at(-1)?.at ?? '';
}

/**
 * A conversation with what a later assistant.get of it added: the new messages after those held
 * when it was asked from the end of them, else the later answer whole.
 */
export function mergeConversation(
	prev: AssistantConversation | null,
	next: AssistantConversation
): AssistantConversation {
	if (!prev || prev.id !== next.id || next.offset !== prev.offset + prev.messages.length)
		return next;
	return { ...next, offset: prev.offset, messages: [...prev.messages, ...next.messages] };
}

/** The chat's messages: the conversation's in order, then the reply being written, if any. */
export function shownMessages(
	state: AssistantState,
	conversation: AssistantConversation | null
): ShownMessage[] {
	if (!conversation) return [];
	const reply = state.replies[conversation.id];
	if (!reply) return conversation.messages;
	const writing: ShownMessage = { author: 'assistant', text: reply, at: '', provisional: true };
	return [...conversation.messages, writing];
}

/** The conversation the page opens on: the newest, or null, an empty new one, for none. */
export function initialSelection(state: AssistantState): string | null {
	return state.conversations[0]?.id ?? null;
}

/** Whether a turn runs in a conversation, by the rail; false for null, a new conversation. */
export function isRunning(state: AssistantState, id: string | null): boolean {
	return id !== null && state.conversations.some((c) => c.id === id && c.running);
}

/** The words for a conversation whose turn runs. */
export const TURN_RUNS = 'The assistant is answering in this conversation: wait for its reply.';

/** The words for a conversation that cannot be deleted while its turn runs. */
export const TURN_RUNS_DELETE =
	'The assistant is answering in this conversation: wait for its reply, then delete it.';

/** Whether the operator may send in a conversation, null for a new one, and why not. */
export function sendGate(state: AssistantState, id: string | null): Gate {
	if (!state.on) return { allowed: false, why: state.why };
	if (isRunning(state, id)) return { allowed: false, why: TURN_RUNS };
	return { allowed: true, why: '' };
}

/** Whether the operator may delete a conversation, and why not. */
export function deleteGate(state: AssistantState, id: string): Gate {
	if (!isRunning(state, id)) return { allowed: true, why: '' };
	return { allowed: false, why: TURN_RUNS_DELETE };
}

/** A send's text from its request body, or null when it is not a string with words in it. */
export function messageText(body: unknown): string | null {
	const text = (body as { text?: unknown } | null)?.text;
	return typeof text === 'string' && text.trim() !== '' ? text : null;
}

/** A mark read's at from its request body, "" for now, or null when it is not a string. */
export function readAtOf(body: unknown): string | null {
	const at = (body as { at?: unknown } | null)?.at;
	if (at === undefined || at === null) return '';
	return typeof at === 'string' ? at : null;
}

/** An assistant.get offset from the query, 0 when absent, or null when not a whole number. */
export function offsetOf(query: string | null): number | null {
	if (query === null || query === '') return 0;
	return /^\d+$/.test(query) ? Number(query) : null;
}
