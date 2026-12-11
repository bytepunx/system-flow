// An open tab and a new deployment of the dashboard (S-0942). A tab keeps running the build it
// loaded after the container is replaced. Kit names each build in /_app/version.json: this asks for
// it when the live events reconnect, when the tab is returned to, and, by Kit's poll
// (vite.config.ts), once a minute, and once it names another build, reloads the page. A hidden tab
// reloads at once; one being looked at, at the end of its next navigation, or after a notice the
// layout shows. None of these reloads while the page holds something it would lose (reloadhold.ts).
import { untrack } from 'svelte';
import { version } from '$app/environment';
import { updated } from '$app/state';
import { onReconnect } from '$lib/events';
import { reloadHeld, trackInput } from '$lib/reloadhold';

/** How long the notice stands before the page reloads, and between tries while that is held back. */
export const NOTICE_MS = 10000;

/** Where a tab keeps the build it last reloaded itself from. */
const KEY = 'flaiover-reloaded-from';

/** Whether this tab reloaded itself from this build already and got it again: to reload once more
 * would loop. So it answers too where the tab cannot remember. */
function reloadedAlready(): boolean {
	try {
		return sessionStorage.getItem(KEY) === version;
	} catch {
		return true;
	}
}

/** Forgets the build a tab reloaded from once it runs another, which may be rolled back to. */
function forgetOther(): void {
	try {
		if (!reloadedAlready()) sessionStorage.removeItem(KEY);
	} catch {
		/* then it was not remembered either */
	}
}

export class Deployment {
	/** Another build of the dashboard is deployed than the one this tab runs. */
	found = $state(false);
	/** The reload waits: the page holds something it would lose. */
	held = $state(false);
	/** The page already reloaded for it and got the same build, so it does not again by itself. */
	stuck = $state(false);

	#reload: () => void;
	#timer: ReturnType<typeof setTimeout> | null = null;
	#running = false;
	#reloading = false;

	constructor(reload: () => void = () => location.reload()) {
		this.#reload = reload;
	}

	/** Follows deployments until the returned function is called. */
	start(): () => void {
		this.#running = true;
		forgetOther();
		const check = () => void updated.check();
		const onVisibility = () => {
			if (document.hidden) void this.attempt();
			else check();
		};
		const onPreloadError = async () => {
			// a file of the old build that the new container does not have; or it cannot be reached
			if (!(await updated.check())) return;
			this.#notice();
			await this.attempt();
		};
		const stops = [
			trackInput(),
			onReconnect(check),
			// Kit's poll and its own checks turn it true as well as those made here
			$effect.root(() => {
				$effect(() => {
					if (updated.current) untrack(() => this.#notice());
				});
			})
		];
		document.addEventListener('visibilitychange', onVisibility);
		window.addEventListener('focus', check);
		window.addEventListener('vite:preloadError', onPreloadError);
		return () => {
			document.removeEventListener('visibilitychange', onVisibility);
			window.removeEventListener('focus', check);
			window.removeEventListener('vite:preloadError', onPreloadError);
			for (const stop of stops) stop();
			if (this.#timer) clearTimeout(this.#timer);
			this.#timer = null;
			this.#running = this.found = this.held = this.stuck = false;
		};
	}

	/** Reloads for the build found, unless none is, or something holds the reload back; then it is
	 * tried again in a while. */
	async attempt(): Promise<void> {
		if (!this.#due()) return;
		// the server answers, and still with another build
		if (!this.#blocked() && (await updated.check()) && this.#due() && !this.#blocked()) {
			try {
				sessionStorage.setItem(KEY, version);
			} catch {
				return; // it could not tell that it had
			}
			this.#reloading = true;
			this.#reload();
		} else if (this.#due()) this.#later();
	}

	/** Reloads now, as the user asked to. */
	now(): void {
		this.#reload();
	}

	#due(): boolean {
		return this.#running && this.found && !this.#reloading;
	}

	#blocked(): boolean {
		this.stuck = reloadedAlready();
		this.held = reloadHeld();
		return this.stuck || this.held;
	}

	#notice(): void {
		if (this.found || !this.#running) return;
		this.found = true;
		this.#blocked();
		if (document.hidden) void this.attempt();
		else this.#later();
	}

	#later(): void {
		if (this.#timer) clearTimeout(this.#timer);
		this.#timer = this.stuck ? null : setTimeout(() => void this.attempt(), NOTICE_MS);
	}
}

/** This tab's. */
export const deployment = new Deployment();
