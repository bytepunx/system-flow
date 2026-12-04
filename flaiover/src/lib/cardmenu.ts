// A board card's menu (S-0202): what the operator may do with the item from the card, as its page
// offers it, in the order the menu lists it; open, closed, and cancelled are the kinds of the item's
// state in the workflow's flow (S-0758).
// An open epic's card also filters the board by it, or clears that filter (S-0869), whether or not
// the board is writable: the filter is the browser's, not a write.
import { agentAction, type StoryActivity } from './activity';
import type { Flow } from './lanes';
import { isCancelled, isOpen } from './workflow';

/** What an entry of the card's menu does. */
export type CardAction =
	'open' | 'filter' | 'finalize' | 'agent' | 'plan' | 'block' | 'unblock' | 'cancel' | 'archive';

/** One entry of the card's menu: its action, its label, and for the agent, which flai runs. */
export type CardEntry = { action: CardAction; label: string; agent?: 'start' | 'restart' };

/** The card's menu: Open, the epic filter on an epic, then only what a writer may do, in order. */
export function cardMenu(
	card: {
		id: string;
		type: string;
		status: string;
		blocked: boolean;
		draft?: boolean;
		archived?: boolean;
	},
	ctx: {
		flow: Flow;
		writable: boolean;
		activity?: StoryActivity;
		agentEnabled: boolean;
		planEnabled: boolean;
		/** The epic the board is filtered by, if any (S-0869). */
		epic?: string | null;
	}
): CardEntry[] {
	const entries: CardEntry[] = [{ action: 'open', label: 'Open' }];
	const story = card.type === 'story';
	const changeable = ctx.writable && !card.archived;
	const open = isOpen(ctx.flow, card.status);
	// the epics the board's epic filter offers: open and not archived (S-0869)
	if (card.type === 'epic' && open && !card.archived)
		entries.push({
			action: 'filter',
			label: ctx.epic === card.id ? 'Clear epic filter' : 'Filter by this epic'
		});
	if (changeable && story && card.draft === true)
		entries.push({ action: 'finalize', label: 'Finalize' });
	const agent = story
		? agentAction(ctx.activity, ctx.agentEnabled, card.status, ctx.writable, ctx.flow)
		: null;
	if (agent) entries.push({ action: 'agent', label: agent.label, agent: agent.action });
	// the planner, as an epic's or a story's page offers it while the plan host action is on (S-0263)
	if (changeable && open && ctx.planEnabled && (story || card.type === 'epic'))
		entries.push({ action: 'plan', label: 'Plan' });
	if (changeable && card.blocked) entries.push({ action: 'unblock', label: 'Unblock' });
	else if (changeable && open) entries.push({ action: 'block', label: 'Block…' });
	if (changeable && open) entries.push({ action: 'cancel', label: 'Cancel…' });
	// where Cancel… stood before the item was cancelled: what is left to do with it (S-0343)
	if (changeable && isCancelled(ctx.flow, card.status))
		entries.push({ action: 'archive', label: 'Archive' });
	return entries;
}
