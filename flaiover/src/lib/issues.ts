// Pure helpers for the issues the review page (S-0198) and the Issues page (S-0879, S-0881) offer
// as stories.

import type { Usage } from './usage';

/** The classes an issue may have, in the order flai's issues.Classes names them. */
export const ISSUE_CLASSES = ['defect', 'blocker', 'efficiency', 'impression'] as const;

/** One of the classes an issue may have. */
export type IssueClass = (typeof ISSUE_CLASSES)[number];

/**
 * An issue filed, bumped, or closed from the dashboard (S-0982): the issue as flai's issue new, bump,
 * or close --autocommit --json gives it, whether flai committed it, and its warnings as `log`.
 */
export type IssueWritten = {
	id: string;
	title: string;
	class: string;
	status: string;
	count: number;
	/** The average cost per occurrence, a Go duration such as 20m. */
	cost?: string;
	first_reported: string;
	last_reported: string;
	updated: string;
	/** What strategic agents spent on the issue. */
	usage?: Usage;
	path: string;
	committed: boolean;
	commit?: string;
	/** Why nothing was committed, when committed is false. */
	commit_error?: string;
	log: string[];
};

/** An issue as flai's issue.list gives it. */
export type Issue = {
	id: string;
	title: string;
	class: string;
	status: string;
	count: number;
	cost?: string;
	path: string;
	/** The stories its occurrences name. */
	stories: string[];
	/** The open story that links it, or "" when none does. */
	story: string;
	/**
	 * Only for issue.list with open_stories (S-0900): the story in progress or in review that recorded
	 * the issue on its branch, which main does not hold until the story is accepted, and the story's
	 * state as the item carries it, such as in-progress. Main's own issues have none.
	 */
	recorded_by?: Recorder;
};

/** The open story that recorded an issue on its branch, and its state. */
export type Recorder = { story: string; state: string };

/** An issue an open story recorded on its branch. */
export type BranchIssue = Issue & { recorded_by: Recorder };

/** Main's own issues, those the summary's table lists: every one without `recorded_by`. */
export function mainIssues(issues: Issue[]): Issue[] {
	return issues.filter((issue) => !issue.recorded_by);
}

/** The issues open stories recorded on their branches: every one with `recorded_by`. */
export function branchIssues(issues: Issue[]): BranchIssue[] {
	return issues.filter((issue): issue is BranchIssue => !!issue.recorded_by);
}

/** A branch issue's key: its ID and its story, since a branch may reuse an ID main holds. */
export function branchKey(issue: BranchIssue): string {
	return `${issue.id}@${issue.recorded_by.story}`;
}

/** A state's words, as the page shows them: in-progress reads "in progress". */
export function stateWords(state: string): string {
	return state.replaceAll('-', ' ');
}

/** One issue offered on a story's review page. */
export type IssueRow = {
	id: string;
	title: string;
	class: string;
	count: number;
	/** Its document, for a link: design/issues and its file name. */
	doc: string;
	/**
	 * Main holds its document, so its ID links (S-1053). One only the story's branch holds, or whose
	 * ID the branch reused for another document, has no page main can show yet.
	 */
	onMain: boolean;
	/** The story under review recorded or bumped it. */
	recorded: boolean;
	/** Ticked when the page opens: a story is made for it on acceptance. */
	checked: boolean;
};

const num = (id: string) => Number(id.replace(/^I-/, '')) || 0;

/**
 * The issues a story's review page offers: first every open issue the story recorded or bumped,
 * checked, then every other open issue, unchecked. An issue an open story already links, or a closed
 * one, is left out. `own` is the story's own list (issue.list with its story), read from its worktree,
 * and its copy of an issue wins over `main`'s. Whether main holds a row's issue is judged by its
 * document, not its ID alone, since a branch may reuse an ID main holds for another issue.
 */
export function issueRows(story: string, main: Issue[], own: Issue[]): IssueRow[] {
	const mainDocs = new Set(main.map((issue) => issueDocPath(issue.path)));
	const byId = new Map<string, { issue: Issue; recorded: boolean }>();
	for (const issue of main)
		byId.set(issue.id, { issue, recorded: (issue.stories ?? []).includes(story) });
	for (const issue of own) byId.set(issue.id, { issue, recorded: true });
	const rows = [...byId.values()]
		.filter(({ issue }) => storyless(issue))
		.map(({ issue, recorded }) => ({
			id: issue.id,
			title: issue.title,
			class: issue.class,
			count: issue.count,
			doc: issueDocPath(issue.path),
			onMain: mainDocs.has(issueDocPath(issue.path)),
			recorded,
			checked: recorded
		}));
	return rows.sort((a, b) => Number(b.recorded) - Number(a.recorded) || num(a.id) - num(b.id));
}

/**
 * The accept button's words: it also makes stories when any issue is checked. With approving, the
 * acceptance is the story's approval for the validating lane, which makes none (ADR-0399).
 */
export function acceptLabel(checked: number, running: boolean, approving = false): string {
	if (approving) return running ? 'Approving…' : 'Approve';
	if (running) return 'Accepting…';
	return checked > 0 ? 'Accept and Create Stories' : 'Accept';
}

/** The path of an issue's document, for a link to it: design/issues and its file name. */
export function issueDocPath(path: string): string {
	return `design/issues/${path.split('/').pop()}`;
}

/** Whether an issue is offered as a story: it is open, and no open story links it. */
export function storyless(issue: Issue): boolean {
	return issue.status === 'open' && !issue.story;
}

/** Whether there are issues offered and every one is checked. */
export function allChecked(offered: string[], checked: string[]): boolean {
	return offered.length > 0 && offered.every((id) => checked.includes(id));
}

/** The select toggle's words: it selects none once every issue offered is checked, and all otherwise. */
export function selectLabel(offered: string[], checked: string[]): string {
	return allChecked(offered, checked) ? 'Select none' : 'Select all';
}

/** The issues checked after the select toggle: none when every one offered was, else all offered. */
export function toggleAll(offered: string[], checked: string[]): string[] {
	return allChecked(offered, checked) ? [] : [...offered];
}
