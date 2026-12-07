// The designer's inbox in the browser (S-0042): one fetch shared by the
// navigation badge and the inbox page, refreshed on repository change events,
// with optional desktop notifications for entries that appear while open.
import { goto } from '$app/navigation';
import { api } from '$lib/api';
import { projectState, type Project } from './project.svelte';
import { projectHref } from './projectlinks';
import { follow } from './events';

export type InboxEntry = {
	key: string;
	kind: 'thread' | 'question' | 'review' | 'blocked' | 'overlap';
	title: string;
	detail?: string;
	href: string;
	at?: string;
	item?: string;
	/** On a thread, the recommendation awaiting the designer's confirmation (ADR-0090). */
	recommendation?: {
		author: string;
		at: string;
		text: string;
		source?: { path: string; heading?: string };
	};
};
export type Inbox = {
	total: number;
	counts: Record<InboxEntry['kind'], number>;
	entries: InboxEntry[];
	notes: string[];
};

/** Entries whose key was not known before; nothing is new on the first look (known is null). */
export function newEntries(known: Set<string> | null, entries: InboxEntry[]): InboxEntry[] {
	return known === null ? [] : entries.filter((e) => !known.has(e.key));
}

/** A desktop notification's title (S-0880): the project's name first, else its key, since the
 * browser names only the dashboard's address and one dashboard serves every project. */
export function notificationTitle(
	project: Pick<Project, 'key' | 'name'> | undefined,
	key: string | null,
	title: string
): string {
	return `${project?.name || project?.key || key || 'flaiover'}: ${title}`;
}

/** Raise an entry's desktop notification; a click brings this tab forward and opens the entry's
 * page in the project it was raised for, which the tab may have switched away from meanwhile. */
function raise(e: InboxEntry): void {
	const key = projectState.current;
	const n = new Notification(notificationTitle(projectState.project, key, e.title), {
		body: e.detail ?? e.kind,
		tag: e.key
	});
	n.onclick = () => {
		window.focus();
		n.close();
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- the server gave the href (hrefFor), a page path no resolve() here can name
		void goto(projectHref(e.href, key));
	};
}

const NOTIFY_KEY = 'flaiover.inbox.notify';

class InboxState {
	data = $state<Inbox | null>(null);
	error = $state<string | null>(null);
	/** The designer's choice in this browser; off by default. */
	notify = $state(false);
	/** "granted", "denied", "default", or "unsupported". */
	permission = $state<string>('default');
	#known: Set<string> | null = null;
	#unlisten: (() => void) | null = null;

	start(): void {
		if (this.#unlisten || typeof window === 'undefined') return;
		this.permission = 'Notification' in window ? Notification.permission : 'unsupported';
		this.notify = localStorage.getItem(NOTIFY_KEY) === 'on' && this.permission === 'granted';
		void this.refresh();
		// what the inbox is read from; a save touches several files, one refresh after they settle
		this.#unlisten = follow(['item', 'thread', 'narrative'], () => void this.refresh());
	}

	stop(): void {
		this.#unlisten?.();
		this.#unlisten = null;
	}

	/** Another project was picked (S-0095): forget this one's entries, so none of the next project's
	 * is announced as new, and listen to the new project's events instead. */
	restart(): void {
		if (!this.#unlisten) return;
		this.stop();
		this.#known = null;
		this.data = null;
		this.start();
	}

	async refresh(): Promise<void> {
		// a repository offered for import has no inbox yet (S-0098)
		if (projectState.project?.candidate) {
			this.data = null;
			this.error = null;
			return;
		}
		try {
			const r = await api('/api/inbox');
			if (!r.ok) throw new Error((await r.json().catch(() => ({}))).error ?? r.statusText);
			const next = (await r.json()) as Inbox;
			const fresh = newEntries(this.#known, next.entries);
			this.#known = new Set(next.entries.map((e) => e.key));
			this.data = next;
			this.error = null;
			if (this.notify && this.permission === 'granted') for (const e of fresh) raise(e);
		} catch (e) {
			this.error = e instanceof Error ? e.message : String(e);
		}
	}

	/** Turn desktop notifications on or off; asking the browser for permission when needed. */
	async setNotify(on: boolean): Promise<void> {
		if (on && this.permission === 'default' && 'Notification' in window)
			this.permission = await Notification.requestPermission();
		this.notify = on && this.permission === 'granted';
		localStorage.setItem(NOTIFY_KEY, this.notify ? 'on' : 'off');
	}
}

export const inboxState = new InboxState();
