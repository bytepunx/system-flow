// Whether the board's controls pane is open (S-0876): the pane that holds the legend, the epic
// filter, and the host agent notice above the lanes collapses to its heading. It is open until the
// user closes it; like the type toggles and the epic filter, the choice is a per-browser
// convenience kept in localStorage, so it lasts across reloads and navigation.

const KEY = 'flaiover-board-controls';

/** Whether a stored choice reads as open: anything but a stored close does. */
export function parseOpen(raw: string | null): boolean {
	return raw !== 'closed';
}

function stored(): string | null {
	try {
		return localStorage.getItem(KEY);
	} catch {
		return null;
	}
}

export class BoardControls {
	open = $state(parseOpen(stored()));

	/** Close an open pane or open a closed one, and remember the choice. */
	toggle(): void {
		this.open = !this.open;
		try {
			localStorage.setItem(KEY, this.open ? 'open' : 'closed');
		} catch {
			/* private windows: the choice lasts for the page */
		}
	}
}

export const boardControls = new BoardControls();
