import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import { allowOf, messageText, sendParams, type AssistantList } from '$lib/assistant';
import type { RequestHandler } from './$types';

/**
 * GET: the operator's conversations with the project's assistant (S-0955), flai's assistant.list as
 * it answers it (ADR-0374 §1): { on, why, conversations, permissions }, each conversation { id, title,
 * updated, last_at, last_author, unread, running }, newest activity first, and each of the
 * assistant's permissions { name, key, on, meaning, risk } (S-0970); none of either while the
 * assistant is off, when why says which is off and how to turn it on. It needs no host action.
 */
export const GET: RequestHandler = () => respond(() => repo().ask<AssistantList>('assistant.list'));

/**
 * POST { text, allow? }: start a new conversation with the operator's message through flai's assistant.send
 * with no id, answering { id } once the message is in it, before the assistant's turn ends. allow
 * names the permissions allowed for that turn alone (S-0970). A text with no words, or an allow
 * that is not a list of names, is a 400; flai's refusals pass through with its message, among them 403 with
 * { action, enable } while the assistant host action is off, and 400 while assistant.agent is off.
 */
export const POST: RequestHandler = ({ request }) =>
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
		const { data } = await repo().write<{ id: string }>('assistant.send', sendParams(text, allow));
		return { id: data.id };
	});
