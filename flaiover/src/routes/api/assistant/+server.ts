import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import { messageText, type AssistantList } from '$lib/assistant';
import type { RequestHandler } from './$types';

/**
 * GET: the operator's conversations with the project's assistant (S-0955), flai's assistant.list as
 * it answers it (ADR-0374 §1): { on, why, conversations }, each conversation { id, title, updated,
 * last_at, last_author, unread, running }, newest activity first, and none while the assistant is
 * off, when why says which is off and how to turn it on. It needs no host action.
 */
export const GET: RequestHandler = () => respond(() => repo().ask<AssistantList>('assistant.list'));

/**
 * POST { text }: start a new conversation with the operator's message through flai's assistant.send
 * with no id, answering { id } once the message is in it, before the assistant's turn ends. A text
 * with no words is a 400; flai's refusals pass through with its message, among them 403 with
 * { action, enable } while the assistant host action is off, and 400 while assistant.agent is off.
 */
export const POST: RequestHandler = ({ request }) =>
	respond(async () => {
		const text = messageText(await request.json().catch(() => null));
		if (text === null)
			throw new RepoError(400, 'text is the message to send the assistant: write what to ask');
		const { data } = await repo().write<{ id: string }>('assistant.send', { text });
		return { id: data.id };
	});
