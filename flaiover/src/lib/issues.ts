// Pure helpers for the issues the review page (S-0198) and the Issues page (S-0879, S-0881) offer
// as stories.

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
 * and its copy of an issue wins over `main`'s.
 */
export function issueRows(story: string, main: Issue[], own: Issue[]): IssueRow[] {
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
			recorded,
			checked: recorded
		}));
	return rows.sort((a, b) => Number(b.recorded) - Number(a.recorded) || num(a.id) - num(b.id));
}

/** The accept button's words: it also makes stories when any issue is checked. */
export function acceptLabel(checked: number, running: boolean): string {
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
