// How git stands in the project's main checkout, as flai's main.status answers it (S-1096,
// ADR-0429), for the page at Ops › Main checkout and the board's notice.
import type { Action } from '$lib/actions';

/** One commit the branch checked out has and main lacks; wip says it changes the board's files. */
export type MainCommit = { commit: string; subject: string; wip: boolean };

/** A stash Set the changes aside made, with the button that restores it. */
export type MainStash = {
	stash: string;
	commit: string;
	/** What held the changes back: dirty_main, or preflight for a hold of no story. */
	hold: string;
	story?: string;
	at: string;
	paths: string[];
	actions: Action[];
};

/** A finished story's branch as the clone last saw it on origin, with the button that deletes it. */
export type OriginBranch = {
	story: string;
	title: string;
	state: string;
	branch: string;
	commit: string;
	actions: Action[];
};

/** main.status's answer. */
export type MainStatus = {
	/** The branch checked out, "" for none. */
	checked: string;
	/** The project's main branch, "" when nothing names one. */
	main: string;
	on_main: boolean;
	rebase: boolean;
	merge: boolean;
	/** The commits checked out that main lacks, newest first; ahead_count is how many there are. */
	ahead: MainCommit[];
	ahead_count: number;
	ahead_wip: boolean;
	/** Whether a branch or a tag holds them. */
	ahead_kept: boolean;
	/** A story's branch, here or at a remote, that holds any of them, "" for none: main does not take them then. */
	ahead_story: string;
	/** Whether main can be brought to them as they are. */
	fast_forward: boolean;
	/** The ways back on main. */
	actions: Action[];
	remote: { name: string; url: string } | null;
	stashes: MainStash[];
	branches: OriginBranch[];
};

/** GET /api/checkout: main.status, with whether the push host action is on, which adding a remote needs. */
export type CheckoutView = MainStatus & { push_enabled: boolean };

/** The operator's adding of the project's origin at url: main.remote, followed through its run record. */
export function addRemote(url: string): Action {
	return {
		method: 'main.remote',
		params: { url },
		label: 'Add the remote',
		follow: { kind: 'run' },
		host_action: 'push',
		enabled: true
	};
}
