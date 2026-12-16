// What the board's search box shows (S-0971): every card while it is empty; with text typed, only
// the cards whose markdown, or whose linked items' IDs and titles, hold each word of it. flai does
// the matching (items.match), asked once typing pauses. Unlike the epic filter the text is not kept
// in localStorage: it lasts while the dashboard is open, so a forgotten search hides no card later.
import { SvelteSet } from 'svelte/reactivity';
import { api } from './api';
import { debounced } from './events';

/** How long typing pauses before the board is searched. */
export const SEARCH_MS = 250;

export class BoardSearch {
	/** The text as typed. */
	text = $state('');
	/** Why the last search failed, for the box to say; null when it did not. */
	error = $state<string | null>(null);
	/** The IDs the last search matched; null while there is none, when every card shows. */
	#ids = $state.raw<ReadonlySet<string> | null>(null);
	/** Counts the searches asked and dropped, so that only the newest one's answer is taken. */
	#asked = 0;
	#later = debounced(() => void this.run(), SEARCH_MS, Infinity);

	/** Take the text typed: search for it once typing pauses, or show every card when it is blank. */
	type(text: string): void {
		this.text = text;
		// an answer still on its way is to an earlier text
		this.#asked++;
		if (text.trim()) this.#later();
		else this.#reset();
	}

	/** Search now for the text typed, if any: the board opened, or its items changed. */
	async run(): Promise<void> {
		const q = this.text.trim();
		if (!q) return;
		const asked = ++this.#asked;
		let ids: ReadonlySet<string> | null = null;
		let error: string | null = null;
		try {
			const r = await api(`/api/board/search?q=${encodeURIComponent(q)}`);
			const body = await r.json();
			if (r.ok) ids = new SvelteSet<string>(body.ids);
			else error = body.error ?? r.statusText;
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
		if (asked !== this.#asked) return;
		this.#ids = ids;
		this.error = error;
	}

	/** The board closes: drop what is waiting, and the IDs, which may be another project's next time. */
	stop(): void {
		this.#asked++;
		this.#reset();
	}

	/** Whether a card shows under the search: every card with none, or with one that failed. */
	shows(id: string): boolean {
		return this.#ids === null || this.#ids.has(id);
	}

	#reset(): void {
		this.#later.stop();
		this.#ids = null;
		this.error = null;
	}
}

export const boardSearch = new BoardSearch();
