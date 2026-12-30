// S-0879: the Issues page's picker selects all or none of the open issues no open story links, and
// makes a backlog story for each one checked, one request at a time.
// S-0881: it does so in the summary's own table, drawn from markdown, which gains a Create Story
// column: a checkbox in each row whose issue no open story links, the story's ID where one does.
// S-0900 (I-0449): below it, the issues stories in progress or in review recorded on their branches,
// each with its story and state, which main's list does not hold until the story is accepted.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string>) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

import IssueStories from './IssueStories.svelte';

const settle = async () => {
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const json = (body: unknown, ok = true, statusText = 'OK') => ({
	ok,
	statusText,
	json: async () => body
});
const issue = (id: string, over: Record<string, unknown> = {}) => ({
	id,
	title: `Title of ${id}`,
	class: 'friction',
	status: 'open',
	count: 1,
	path: `/repo/design/issues/${id}-slug.md`,
	stories: [],
	story: '',
	...over
});

// The list the component asks for: main's issues, then those open stories recorded on their branches.
const ISSUES = '/api/issues?open_stories=1';
const COLUMNS = ['ID', 'Class', 'Title', 'Count', 'Avg cost', 'Total cost', 'Last reported'];
const head = `<thead><tr>${COLUMNS.map((c) => `<th>${c}</th>`).join('')}</tr></thead>`;
// A row as the page draws it: the ID a link, with an edit control beside it.
const row = (id: string) =>
	`<tr><td><a href="/docs/design/issues/${id}-slug.md">${id}</a><button data-edit>e</button></td>` +
	`<td>friction</td><td>Title of ${id}</td><td>2</td><td>48h</td><td>96h</td>` +
	'<td>2026-12-07T06:09:45Z</td></tr>';
const summary = (...ids: string[]) =>
	`<h1>Open issues</h1><table>${head}<tbody>${ids.map(row).join('')}</tbody></table>`;

const q = <T extends Element>(id: string) => document.querySelector<T>(`[data-testid="${id}"]`);
const table = () => document.querySelector('article table')!;
const boxes = () => [
	...document.querySelectorAll<HTMLInputElement>('[data-testid="issue-stories-check"]')
];
const offered = () => boxes().map((b) => b.getAttribute('data-issue'));
const box = (id: string) => boxes().find((b) => b.dataset.issue === id)!;
// The last cell of the row with the ID.
const cell = (id: string) => {
	const links = [...table().querySelectorAll('tbody td:first-child a')];
	return links.find((a) => a.textContent === id)!.closest('tr')!.lastElementChild!;
};
const create = () => q<HTMLButtonElement>('issue-stories-create')!;
const toggle = () => q<HTMLButtonElement>('issue-stories-toggle')!;
const tick = (input: HTMLInputElement) => {
	input.click();
	flushSync();
};
// The IDs linked under an element (S-1053), each with where it leads.
const idLinks = (el: Element) =>
	[...el.querySelectorAll('a[data-testid="id-link"]')].map((a) => [
		a.textContent,
		a.getAttribute('href')
	]);

describe('IssueStories', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});

	const props = $state({ writable: true, content: undefined as HTMLElement | undefined, drawn: 0 });
	const open = async (writable: boolean, ...ids: string[]) => {
		const bar = document.body.appendChild(document.createElement('div'));
		const article = document.body.appendChild(document.createElement('article'));
		article.innerHTML = summary(...ids);
		props.writable = writable;
		props.content = article;
		props.drawn = 1;
		c = mount(IssueStories, { target: bar, props });
		await settle();
	};
	const serve = (list: unknown[]) =>
		api.mockImplementation(async (url: string) => (url === ISSUES ? json(list) : json({})));

	it('adds a Create Story column to the summary table, keeping every column it had', async () => {
		serve([issue('I-0012'), issue('I-0004', { story: 'S-0800' }), issue('I-0002')]);
		await open(true, 'I-0012', 'I-0004', 'I-0002');
		expect(api).toHaveBeenCalledWith(ISSUES);
		const heads = [...table().querySelectorAll('thead th')].map((th) => th.textContent);
		expect(heads).toEqual([...COLUMNS, 'Create Story']);
		expect(table().querySelector('thead th:last-child')!.getAttribute('data-testid')).toBe(
			'issue-stories-column'
		);
		expect(table().hasAttribute('data-issue-stories')).toBe(true);
		for (const tr of table().querySelectorAll('tbody tr')) {
			expect(tr.children).toHaveLength(COLUMNS.length + 1);
			expect(tr.children[5].textContent).toBe('96h');
			expect(tr.children[6].textContent).toBe('2026-12-07T06:09:45Z');
		}
	});

	it('checks only the rows whose issue no open story links, and names the story where one does', async () => {
		serve([
			issue('I-0012'),
			issue('I-0003', { status: 'closed' }),
			issue('I-0004', { story: 'S-0800' }),
			issue('I-0002')
		]);
		// I-0009 is in the summary but not in the list read
		await open(true, 'I-0012', 'I-0004', 'I-0003', 'I-0002', 'I-0009');
		expect(offered()).toEqual(['I-0012', 'I-0002']);
		expect(boxes().every((b) => !b.checked && !b.disabled)).toBe(true);
		expect(cell('I-0012').querySelector('input')).toBe(box('I-0012'));
		const story = cell('I-0004').querySelector('a')!;
		expect(story.textContent).toBe('S-0800');
		expect(story.getAttribute('href')).toBe('/items/S-0800');
		expect(cell('I-0004').querySelector('input')).toBeNull();
		expect(cell('I-0003').childNodes).toHaveLength(0);
		expect(cell('I-0009').childNodes).toHaveLength(0);
	});

	it('adds the column once, and again when the markdown is drawn afresh', async () => {
		serve([issue('I-0001')]);
		await open(true, 'I-0001');
		tick(box('I-0001'));
		props.drawn = 2;
		flushSync();
		expect(table().querySelectorAll('thead th')).toHaveLength(COLUMNS.length + 1);
		expect(box('I-0001').checked).toBe(true);
		props.content!.innerHTML = summary('I-0001');
		props.drawn = 3;
		flushSync();
		expect(table().querySelectorAll('thead th')).toHaveLength(COLUMNS.length + 1);
		expect(offered()).toEqual(['I-0001']);
		expect(box('I-0001').checked).toBe(true);
	});

	it('enables the button only once an issue is checked', async () => {
		serve([issue('I-0001'), issue('I-0002')]);
		await open(true, 'I-0001', 'I-0002');
		expect(create().textContent!.trim()).toBe('Create Story for Selected Issues');
		expect(create().disabled).toBe(true);
		tick(box('I-0002'));
		expect(create().disabled).toBe(false);
		tick(box('I-0002'));
		expect(create().disabled).toBe(true);
	});

	it('selects all, then reads select none and clears them', async () => {
		serve([issue('I-0001'), issue('I-0002'), issue('I-0003')]);
		await open(true, 'I-0001', 'I-0002', 'I-0003');
		tick(box('I-0001'));
		expect(toggle().textContent!.trim()).toBe('Select all');
		toggle().click();
		flushSync();
		expect(boxes().map((b) => b.checked)).toEqual([true, true, true]);
		expect(toggle().textContent!.trim()).toBe('Select none');
		expect(create().disabled).toBe(false);
		toggle().click();
		flushSync();
		expect(boxes().map((b) => b.checked)).toEqual([false, false, false]);
		expect(toggle().textContent!.trim()).toBe('Select all');
		expect(create().disabled).toBe(true);
	});

	it('makes nothing when the dashboard is read-only', async () => {
		serve([issue('I-0001')]);
		await open(false, 'I-0001');
		expect(create().disabled).toBe(true);
		expect(box('I-0001').disabled).toBe(true);
		expect(toggle().disabled).toBe(true);
		expect(q('issue-stories')!.textContent).toContain('read-only');
	});

	it('posts once per checked issue, in turn, names the story made and the failure, and reads the list again', async () => {
		let list = [issue('I-0001'), issue('I-0002'), issue('I-0003')];
		const posts: string[] = [];
		api.mockImplementation(async (url: string, init?: RequestInit) => {
			if (url === ISSUES) return json(list);
			posts.push(url);
			expect(init).toMatchObject({ method: 'POST', body: '{}' });
			if (url === '/api/issues/I-0001/story') {
				list = list.map((i) => (i.id === 'I-0001' ? { ...i, story: 'S-0900' } : i));
				return json({
					id: 'S-0900',
					title: 'Fix the first',
					nature: 'remediation',
					path: 'wip/kanban/stories/S-0900-fix-the-first.md',
					issue: 'I-0001',
					committed: false,
					commit_error: 'index.lock exists'
				});
			}
			return json({ error: 'the check refused it' }, false, 'Unprocessable Entity');
		});
		await open(true, 'I-0001', 'I-0002', 'I-0003');
		tick(box('I-0001'));
		tick(box('I-0003'));
		create().click();
		await settle();
		expect(posts).toEqual(['/api/issues/I-0001/story', '/api/issues/I-0003/story']);
		const made = q('issue-story-made')!;
		expect(made.textContent).toContain('S-0900');
		expect(made.textContent).toContain('Fix the first from I-0001, in backlog.');
		expect(made.textContent).toContain('not committed: index.lock exists');
		expect(made.querySelector('a')!.getAttribute('href')).toBe('/items/S-0900');
		const failed = q('issue-story-failed')!;
		expect(failed.getAttribute('role')).toBe('alert');
		expect(failed.textContent).toContain('No story was made for these issues. flai said:');
		expect(failed.textContent).toContain('I-0003: the check refused it');
		// S-1053: the issue each was made from, or not, links; a note and a reason that name no ID
		// read as they did, with no link
		expect(idLinks(made)).toEqual([['I-0001', '/go/I-0001']]);
		expect(made.querySelector('[data-testid="log-text"]')!.textContent).toBe(
			'not committed: index.lock exists'
		);
		expect(idLinks(failed)).toEqual([['I-0003', '/go/I-0003']]);
		expect(failed.querySelector('[data-testid="log-text"]')!.textContent).toBe(
			'the check refused it'
		);
		// the list is read again: I-0001, now linked, shows its story in place of a checkbox
		expect(offered()).toEqual(['I-0002', 'I-0003']);
		expect(cell('I-0001').querySelector('a')!.textContent).toBe('S-0900');
		expect(boxes().every((b) => !b.checked && !b.disabled)).toBe(true);
	});

	it("links the IDs in flai's reason that an issue got no story (S-1053)", async () => {
		api.mockImplementation(async (url: string) =>
			url === ISSUES
				? json([issue('I-0003')])
				: json({ error: 'I-0003 is already linked by open story S-0061' }, false, 'Conflict')
		);
		await open(true, 'I-0003');
		tick(box('I-0003'));
		create().click();
		await settle();
		const failed = q('issue-story-failed')!;
		expect(failed.textContent).toContain('I-0003: I-0003 is already linked by open story S-0061');
		expect(idLinks(failed)).toEqual([
			['I-0003', '/go/I-0003'],
			['I-0003', '/go/I-0003'],
			['S-0061', '/items/S-0061']
		]);
	});

	it('says so when no open issue lacks a story', async () => {
		serve([issue('I-0001', { status: 'closed' })]);
		await open(true, 'I-0001');
		expect(q('issue-stories-empty')!.textContent).toContain('No open issue without a story.');
		expect(create().disabled).toBe(true);
		expect(toggle().disabled).toBe(true);
	});

	it('shows the error when the issues cannot be read', async () => {
		api.mockResolvedValue(json({ error: 'flai is not connected' }, false, 'Bad Gateway'));
		await open(true, 'I-0001');
		expect(q('issue-stories-error')!.textContent).toBe('flai is not connected');
		expect(boxes()).toEqual([]);
	});

	const branches = () => [
		...document.querySelectorAll<HTMLElement>('[data-testid="issue-branch"]')
	];

	const branchCheck = (tr: HTMLElement) =>
		tr.querySelector<HTMLInputElement>('[data-testid="issue-branch-check"]');

	it('lists the issues open stories recorded on their branches below, each with its story and state (I-0449)', async () => {
		serve([
			issue('I-0012'),
			issue('I-0449', {
				class: 'defect',
				title: 'The issues page lists only main’s issues',
				stories: ['S-0900'],
				recorded_by: { story: 'S-0900', state: 'in-progress' }
			}),
			// a branch may reuse an ID main holds, for another issue: it is listed apart
			issue('I-0012', {
				title: 'Another issue, on a branch',
				stories: ['S-0901'],
				recorded_by: { story: 'S-0901', state: 'review' }
			})
		]);
		await open(true, 'I-0012');
		expect(api).toHaveBeenCalledWith(ISSUES);
		// the summary's table offers main's I-0012 alone
		expect(offered()).toEqual(['I-0012']);
		const section = q('issue-branches')!;
		expect(section.querySelector('h2')!.textContent).toBe("Recorded on open stories' branches");
		expect(section.getAttribute('aria-labelledby')).toBe(section.querySelector('h2')!.id);
		expect(branches().map((tr) => [tr.dataset.issue, tr.dataset.story])).toEqual([
			['I-0449', 'S-0900'],
			['I-0012', 'S-0901']
		]);
		const [first, second] = branches();
		expect(first.textContent).toContain('I-0449');
		expect(first.textContent).toContain('The issues page lists only main’s issues');
		const recorded = first.querySelector('[data-testid="issue-branch-recorded"]')!;
		expect(recorded.textContent).toBe(
			'recorded by S-0900, in progress, on its branch until accepted'
		);
		const story = recorded.querySelector('a')!;
		expect(story.textContent).toBe('S-0900');
		expect(story.getAttribute('href')).toBe('/items/S-0900');
		expect(second.querySelector('[data-testid="issue-branch-recorded"]')!.textContent).toBe(
			'recorded by S-0901, review, on its branch until accepted'
		);
		const check = branchCheck(first)!;
		expect(check.disabled).toBe(false);
		expect(check.getAttribute('aria-label')).toBe('Create a story for I-0449, recorded by S-0900');
		// select all leaves it out, and the table's own row keeps main's issue
		toggle().click();
		flushSync();
		expect(box('I-0012').checked).toBe(true);
		expect(check.checked).toBe(false);
	});

	it('makes a story from a branch issue, posting the story that recorded it (I-0456)', async () => {
		// main's I-0012 and S-0901's are two issues: checking one checks the other not
		let list: (ReturnType<typeof issue> & { recorded_by?: { story: string } })[] = [
			issue('I-0012'),
			issue('I-0012', { recorded_by: { story: 'S-0901', state: 'review' } }),
			issue('I-0449', { recorded_by: { story: 'S-0900', state: 'in-progress' } }),
			issue('I-0450', { recorded_by: { story: 'S-0900', state: 'in-progress' } })
		];
		const posts: [string, unknown][] = [];
		api.mockImplementation(async (url: string, init?: RequestInit) => {
			if (url === ISSUES) return json(list);
			posts.push([url, JSON.parse(String(init!.body))]);
			if (url === '/api/issues/I-0450/story')
				// flai's words name the issue, as newIssueStoryCmd's do
				return json(
					{ error: 'making a story for I-0450: a rebase is unfinished, see S-0900' },
					false,
					'Bad Gateway'
				);
			const { story } = posts.at(-1)![1] as { story?: string };
			list = list.map((i) =>
				url.includes(i.id) && i.recorded_by?.story === story ? { ...i, story: 'S-0910' } : i
			);
			return json({
				id: 'S-0910',
				title: 'Fix it',
				committed: true,
				issue_commit_error: 'committing I-0449: index.lock exists'
			});
		});
		await open(true, 'I-0012');
		const [reused, first, second] = branches();
		expect(create().disabled).toBe(true);
		for (const tr of [reused, first, second]) tick(branchCheck(tr)!);
		expect(box('I-0012').checked).toBe(false);
		expect(create().disabled).toBe(false);
		tick(branchCheck(reused)!);
		create().click();
		await settle();
		expect(posts).toEqual([
			['/api/issues/I-0449/story', { story: 'S-0900' }],
			['/api/issues/I-0450/story', { story: 'S-0900' }]
		]);
		const made = q('issue-story-made')!;
		expect(made.textContent).toContain("Fix it from I-0449 on S-0900's branch, in backlog.");
		expect(made.textContent).toContain(
			"the issue not committed on S-0900's branch: committing I-0449: index.lock exists"
		);
		expect(q('issue-story-failed')!.textContent).toContain(
			"I-0450 on S-0900's branch: making a story for I-0450: a rebase is unfinished, see S-0900"
		);
		// S-1053: the story on whose branch the issue is links, in the line and in flai's words; the
		// issue a branch holds is drawn as text in both, since /go reads main
		expect(idLinks(made)).toEqual([
			['S-0900', '/items/S-0900'],
			['S-0900', '/items/S-0900']
		]);
		expect(idLinks(q('issue-story-failed')!)).toEqual([
			['S-0900', '/items/S-0900'],
			['S-0900', '/items/S-0900']
		]);
		// read again: the linked one shows its story, the others their checkboxes, unchecked
		const [, linked, unlinked] = branches();
		expect(branchCheck(linked)).toBeNull();
		expect(linked.querySelector('a[href="/items/S-0910"]')!.textContent).toBe('S-0910');
		expect(branchCheck(unlinked)!.checked).toBe(false);
		expect(create().disabled).toBe(true);
	});

	it('offers no branch issue when the dashboard is read-only', async () => {
		serve([issue('I-0449', { recorded_by: { story: 'S-0900', state: 'in-progress' } })]);
		await open(false, 'I-0001');
		expect(branchCheck(branches()[0])!.disabled).toBe(true);
	});

	it('draws no branches’ section when no open story recorded an issue', async () => {
		serve([issue('I-0001')]);
		await open(true, 'I-0001');
		expect(q('issue-branches')).toBeNull();
	});
});
