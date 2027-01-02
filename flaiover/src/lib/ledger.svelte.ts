// How many lines of the decision ledger need the operator (S-1141, ADR-0433 § 10), as the nav rail
// shows it: one state for the whole tab, run by the layout as the inbox's is. It asks for the count
// alone, again on the changes the ledger page follows, and every five minutes. A count that cannot
// be read leaves the project's last one and says nothing: the ledger page says why.
import { api } from '$lib/api';
import { affects } from '$lib/changes';
import { debounced, listen } from '$lib/events';
import { readCount, type LedgerCount } from '$lib/ledger';
import { projectState } from '$lib/project.svelte';

/** How often the count is asked for when nothing changes. */
export const LEDGER_EVERY_MS = 5 * 60_000;

class LedgerState {
	/** The project's last count; null until one is read, and with a flai too old to have the ledger. */
	data = $state.raw<LedgerCount | null>(null);
	#stop: (() => void) | null = null;
	// Requests that overlap answer in any order: one asked before #taken is dropped.
	#asked = 0;
	#taken = 0;

	/** How many lines need the operator: none in a repository offered for import (S-0098). */
	get needsYou(): number {
		return projectState.project?.candidate ? 0 : (this.data?.needs_you_count ?? 0);
	}

	start(): void {
		if (this.#stop || typeof window === 'undefined') return;
		void this.refresh();
		const later = debounced(() => void this.refresh());
		const unlisten = listen({
			// '' is any agent: the events were away and are back
			agent: (who) => {
				if (who === 'delegate' || who === '') later();
			},
			change: (path, kind) => {
				if (affects([{ path, kind }], 'thread', 'item', 'document')) later();
			}
		});
		const timer = setInterval(() => void this.refresh(), LEDGER_EVERY_MS);
		this.#stop = () => {
			clearInterval(timer);
			unlisten();
			later.stop();
		};
	}

	/** Ends the following, and forgets the count and what is still to be answered. */
	stop(): void {
		this.#stop?.();
		this.#stop = null;
		this.#taken = ++this.#asked;
		this.data = null;
	}

	/** Another project was picked (S-0095): forget this one's count and follow the new project. */
	restart(): void {
		if (!this.#stop) return;
		this.stop();
		this.start();
	}

	async refresh(): Promise<void> {
		const project = projectState.current;
		const n = ++this.#asked;
		if (projectState.project?.candidate) return this.#take(n, null);
		try {
			const r = await api('/api/ledger?count=1');
			// 501: a flai too old to have the ledger, so there is nothing to count
			if (!r.ok && r.status !== 501) return;
			const next = r.ok ? readCount(await r.json()) : null;
			if (project === projectState.current) this.#take(n, next);
		} catch {
			// the last count stays; the next change, or the timer, asks again
		}
	}

	#take(n: number, next: LedgerCount | null): void {
		if (n < this.#taken) return;
		this.#taken = n;
		this.data = next;
	}
}

export const ledgerState = new LedgerState();
