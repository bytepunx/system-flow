import { describe, expect, expectTypeOf, it } from 'vitest';
import {
	ISSUE_CLASSES,
	acceptLabel,
	allChecked,
	branchIssues,
	branchKey,
	issueDocPath,
	issueRows,
	mainIssues,
	selectLabel,
	stateWords,
	storyless,
	toggleAll,
	type Issue,
	type IssueClass,
	type IssueWritten
} from './issues';

const issue = (id: string, over: Partial<Issue> = {}): Issue => ({
	id,
	title: `Title of ${id}`,
	class: 'efficiency',
	status: 'open',
	count: 1,
	path: `/repo/design/issues/${id}-slug.md`,
	stories: [],
	story: '',
	...over
});

describe('issueRows', () => {
	it('lists the story’s own issues first, checked, then the other open ones, unchecked', () => {
		const main = [issue('I-0002'), issue('I-0010'), issue('I-0003')];
		const own = [
			issue('I-0012', { stories: ['S-0198'] }),
			issue('I-0004', { stories: ['S-0198'] })
		];
		expect(issueRows('S-0198', main, own).map((r) => [r.id, r.recorded, r.checked])).toEqual([
			['I-0004', true, true],
			['I-0012', true, true],
			['I-0002', false, false],
			['I-0003', false, false],
			['I-0010', false, false]
		]);
	});

	it('gives an issue in both lists once, as the story’s own copy says it is', () => {
		const main = [issue('I-0005', { count: 2, title: 'old' })];
		const own = [issue('I-0005', { count: 3, title: 'bumped', stories: ['S-0198'] })];
		expect(issueRows('S-0198', main, own)).toEqual([
			{
				id: 'I-0005',
				title: 'bumped',
				class: 'efficiency',
				count: 3,
				doc: 'design/issues/I-0005-slug.md',
				onMain: true,
				recorded: true,
				checked: true
			}
		]);
	});

	it('says main holds an issue only when main has its document (S-1053)', () => {
		const main = [issue('I-0002'), issue('I-0005')];
		const own = [
			// only on the branch
			issue('I-0012', { path: '/repo/wt/design/issues/I-0012-slug.md', stories: ['S-0198'] }),
			// main's issue, bumped on the branch: the same document
			issue('I-0005', { path: '/repo/wt/design/issues/I-0005-slug.md', stories: ['S-0198'] })
		];
		expect(issueRows('S-0198', main, own).map((r) => [r.id, r.onMain])).toEqual([
			['I-0005', true],
			['I-0012', false],
			['I-0002', true]
		]);
	});

	it('says main does not hold an issue whose ID the branch reused for another document', () => {
		const main = [issue('I-0009')];
		const own = [
			issue('I-0009', { path: '/repo/wt/design/issues/I-0009-other.md', stories: ['S-0198'] })
		];
		expect(issueRows('S-0198', main, own)).toMatchObject([
			{ id: 'I-0009', doc: 'design/issues/I-0009-other.md', onMain: false }
		]);
	});

	it('counts an issue main says the story bumped as recorded', () => {
		const rows = issueRows('S-0198', [issue('I-0006', { stories: ['S-0100', 'S-0198'] })], []);
		expect(rows[0]).toMatchObject({ id: 'I-0006', recorded: true, checked: true });
	});

	it('leaves out closed issues and those an open story links, wherever they come from', () => {
		const main = [
			issue('I-0001', { status: 'closed' }),
			issue('I-0002', { story: 'S-0150' }),
			issue('I-0007')
		];
		const own = [
			issue('I-0008', { status: 'closed', stories: ['S-0198'] }),
			issue('I-0009', { story: 'S-0151', stories: ['S-0198'] }),
			// main has it open and unlinked; the story's copy, linked, wins
			issue('I-0007', { story: 'S-0152', stories: ['S-0198'] })
		];
		expect(issueRows('S-0198', main, own)).toEqual([]);
	});

	it('is empty when there are no issues', () => {
		expect(issueRows('S-0198', [], [])).toEqual([]);
	});
});

describe('acceptLabel', () => {
	it('says Accept with no issue checked, and that stories are made with one', () => {
		expect(acceptLabel(0, false)).toBe('Accept');
		expect(acceptLabel(1, false)).toBe('Accept and Create Stories');
		expect(acceptLabel(3, false)).toBe('Accept and Create Stories');
	});
	it('says it is accepting while it runs', () => {
		expect(acceptLabel(2, true)).toBe('Accepting…');
		expect(acceptLabel(0, true)).toBe('Accepting…');
	});
	// ADR-0399: with the validating lane the acceptance is an approval, which makes no story
	it('says Approve while accepting is the story’s approval', () => {
		expect(acceptLabel(0, false, true)).toBe('Approve');
		expect(acceptLabel(2, false, true)).toBe('Approve');
		expect(acceptLabel(0, true, true)).toBe('Approving…');
	});
});

describe('issueDocPath', () => {
	it('is the issue’s file under design/issues, wherever flai read it', () => {
		expect(issueDocPath('/repo/.flai-cache/worktrees/S-0198/design/issues/I-0012-x.md')).toBe(
			'design/issues/I-0012-x.md'
		);
	});
});

describe('storyless', () => {
	it('offers an open issue no open story links, and no other', () => {
		expect(storyless(issue('I-0003', { stories: ['S-0100'] }))).toBe(true);
		expect(storyless(issue('I-0001', { status: 'closed' }))).toBe(false);
		expect(storyless(issue('I-0002', { story: 'S-0150' }))).toBe(false);
	});
});

describe('the select toggle', () => {
	const offered = ['I-0001', 'I-0002'];

	it('counts every issue offered checked only when some are offered', () => {
		expect(allChecked(offered, ['I-0002', 'I-0001'])).toBe(true);
		expect(allChecked(offered, ['I-0001'])).toBe(false);
		expect(allChecked([], [])).toBe(false);
	});

	it('offers to select all until every issue offered is checked, then to select none', () => {
		expect(selectLabel(offered, [])).toBe('Select all');
		expect(selectLabel(offered, ['I-0001'])).toBe('Select all');
		expect(selectLabel(offered, ['I-0001', 'I-0002'])).toBe('Select none');
		expect(selectLabel([], [])).toBe('Select all');
	});

	it('checks every issue offered unless all are checked, and then clears them', () => {
		expect(toggleAll(offered, ['I-0001'])).toEqual(offered);
		expect(toggleAll(offered, [])).toEqual(offered);
		expect(toggleAll(offered, ['I-0002', 'I-0001'])).toEqual([]);
	});
});

describe('branch issues (S-0900)', () => {
	const list = [
		issue('I-0001'),
		issue('I-0449', { recorded_by: { story: 'S-0900', state: 'in-progress' } }),
		// a branch may reuse an ID main holds for another issue
		issue('I-0001', { title: 'Another', recorded_by: { story: 'S-0901', state: 'review' } })
	];

	it('keeps main’s issues apart from those open stories recorded on their branches', () => {
		expect(mainIssues(list).map((i) => i.id)).toEqual(['I-0001']);
		expect(branchIssues(list).map((i) => [i.id, i.recorded_by.story])).toEqual([
			['I-0449', 'S-0900'],
			['I-0001', 'S-0901']
		]);
	});

	it('keys a branch issue by its ID and its story', () => {
		expect(branchIssues(list).map(branchKey)).toEqual(['I-0449@S-0900', 'I-0001@S-0901']);
	});

	it('reads a state’s hyphens as spaces', () => {
		expect(stateWords('in-progress')).toBe('in progress');
		expect(stateWords('review')).toBe('review');
	});
});

describe('issue classes (S-0982)', () => {
	it('are the four flai accepts, in the order its issues.Classes names them', () => {
		expect(ISSUE_CLASSES).toEqual(['defect', 'blocker', 'efficiency', 'impression']);
		expectTypeOf<IssueClass>().toEqualTypeOf<'defect' | 'blocker' | 'efficiency' | 'impression'>();
	});
});

describe('IssueWritten (S-0982)', () => {
	it('holds the issue as flai’s issue --autocommit --json gives it, what was committed, and the log', () => {
		const answer: IssueWritten = {
			id: 'I-0496',
			title: 'The dashboard cannot file an issue',
			class: 'defect',
			status: 'open',
			count: 1,
			cost: '20m',
			first_reported: '2026-12-17T10:00:00Z',
			last_reported: '2026-12-17T10:00:00Z',
			updated: '2026-12-17T10:00:00Z',
			path: '/repo/design/issues/I-0496-x.md',
			committed: false,
			commit_error: 'nothing to commit',
			log: []
		};
		expect(answer.committed).toBe(false);
		expectTypeOf<IssueWritten['committed']>().toEqualTypeOf<boolean>();
		expectTypeOf<IssueWritten['commit']>().toEqualTypeOf<string | undefined>();
		expectTypeOf<IssueWritten['commit_error']>().toEqualTypeOf<string | undefined>();
		expectTypeOf<IssueWritten['log']>().toEqualTypeOf<string[]>();
	});
});
