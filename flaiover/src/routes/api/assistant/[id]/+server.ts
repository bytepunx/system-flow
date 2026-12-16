import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import {
	allowOf,
	messageText,
	offsetOf,
	readAtOf,
	sendParams,
	type AssistantConversation
} from '$lib/assistant';
import type { RequestHandler } from './$types';

// One conversation with the project's assistant (S-0955, ADR-0374). Its id is flai's,
// c-<time>-<hex>, so it is never prompt, the static sibling route of the assistant's prompt. flai
// checks the id and refuses one it has no conversation for with a 404; its refusals pass through
// with its message: 403 with { action, enable } for a write while the assistant host action is
// off, 400 while the assistant is off or a turn runs in the conversation.

/**
 * GET ?offset=n: the conversation's messages from offset n, 0 when absent, through flai's
 * assistant.get: { id, title, updated, unread, running, offset, total, messages }, each message
 * { author, text, at, allowed? }, newest last. An offset that is not a whole number from 0 is a 400.
 */
export const GET: RequestHandler = ({ params, url }) =>
	respond(async () => {
		const offset = offsetOf(url.searchParams.get('offset'));
		if (offset === null)
			throw new RepoError(
				400,
				`offset ${url.searchParams.get('offset')} is not a whole number: give how many messages are read, or none`
			);
		return repo().ask<AssistantConversation>('assistant.get', { id: params.id, offset });
	});

/**
 * POST { text, allow? }: send the operator's message in the conversation through flai's assistant.send,
 * answering { id } once it is in, before the turn ends. allow names the permissions
 * allowed for that turn alone (S-0970). A text with no words, or an allow that is not a list of
 * names, is a 400.
 */
export const POST: RequestHandler = ({ params, request }) =>
	respond(async () => {
		const body = await request.json().catch(() => null);
		const text = messageText(body);
		if (text === null)
			throw new RepoError(400, 'text is the message to send the assistant: write what to ask');
		const allow = allowOf(body);
		if (allow === null)
			throw new RepoError(
				400,
				'allow is the list of the permissions to allow for this message, by name, or none'
			);
		const { data } = await repo().write<{ id: string }>('assistant.send', {
			id: params.id,
			...sendParams(text, allow)
		});
		return { id: data.id };
	});

/** assistant.read's answer: when the conversation now counts as read, and whether it is unread. */
type Read = { id: string; read_at: string; unread: boolean };

/**
 * PUT { at? }: mark the conversation read up to at, the newest message the operator saw, or now
 * when at is absent or "", through flai's assistant.read, answering { id, read_at, unread }. An at that
 * is not a string is a 400; flai refuses one that is not an RFC 3339 time.
 */
export const PUT: RequestHandler = ({ params, request }) =>
	respond(async () => {
		const at = readAtOf(await request.json().catch(() => ({})));
		if (at === null)
			throw new RepoError(400, 'at is the time of the newest message seen, as a string, or none');
		const { data } = await repo().write<Read>('assistant.read', { id: params.id, at });
		return data;
	});

/** DELETE: delete the conversation from the host through flai's assistant.delete: { id }. */
export const DELETE: RequestHandler = ({ params }) =>
	respond(async () => {
		const { data } = await repo().write<{ id: string }>('assistant.delete', { id: params.id });
		return { id: data.id };
	});
