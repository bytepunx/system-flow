// Which epic the board shows (S-0869): none by default, so every card shows; with one chosen, only
// that epic's card and the stories and tasks of it. Like the type and nature toggles, the choice is
// a per-browser convenience kept in localStorage, so it lasts across reloads and navigation.
import type { Flow } from './lanes';
import { isOpen } from './workflow';

const KEY = 'flaiover-board-epic';

/** An epic the board can be filtered by: its ID and its title. */
export type EpicOption = { id: string; title: string };

/**
 * The epics the board can be filtered by: its epic cards, from every column, that are open (neither
 * accepted nor cancelled) and not archived, by ID.
 */
export function epicOptions(
	cards: { id: string; type: string; title: string; status: string; archived?: boolean }[],
	flow: Flow
): EpicOption[] {
	return cards
		.filter((c) => c.type === 'epic' && isOpen(flow, c.status) && !c.archived)
		.map((c) => ({ id: c.id, title: c.title }))
		.sort((a, b) => a.id.localeCompare(b.id, undefined, { numeric: true }));
}

/** The epic the board shows: the one chosen while it is among the options, else none. */
export function effectiveEpic(selected: string | null, options: EpicOption[]): string | null {
	return selected !== null && options.some((o) => o.id === selected) ? selected : null;
}

/** Whether a card shows under the epic filter: every card with none, else the epic and its own. */
export function inEpic(card: { id: string; epic?: string }, epic: string | null): boolean {
	return epic === null || card.id === epic || card.epic === epic;
}

function stored(): string | null {
	try {
		return localStorage.getItem(KEY) || null;
	} catch {
		return null;
	}
}

export class BoardEpic {
	selected = $state<string | null>(stored());

	/** Show only this epic's cards, and remember the choice. */
	set(epic: string): void {
		this.selected = epic;
		try {
			localStorage.setItem(KEY, epic);
		} catch {
			/* private windows: the choice lasts for the page */
		}
	}

	/** Show every card again, and forget the choice. */
	clear(): void {
		this.selected = null;
		try {
			localStorage.removeItem(KEY);
		} catch {
			/* private windows: the choice lasts for the page */
		}
	}
}

export const boardEpic = new BoardEpic();
