// S-0223: the documents page shows the analyzer's reports under design/analysis as it shows
// design/experiments, and opens a report with its front matter, the focus and window among it.
// S-0461: the tree heads the page's sidebar, and the open document's headings are its entries.
// S-0879: the Issues page, design/issues/summary.md, offers the open issues to make stories from.
// S-0881: it does so in the summary's own table, which gains a Create Story column.
// S-0982: above them, a Report an issue form files an issue, and the page draws the summary again;
// an issue's own document offers to record another occurrence of it or close it.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
const page = vi.hoisted(() => ({
	params: { path: '' },
	url: new URL('http://localhost/docs'),
	moved: () => {}
}));
// SvelteKit keeps the page when it opens another document: its params are read as they change.
vi.mock('$app/state', async () => {
	const { createSubscriber } = await import('svelte/reactivity');
	const follows = createSubscriber((update) => {
		page.moved = update;
		return () => {};
	});
	return {
		page: {
			get params() {
				follows();
				return page.params;
			},
			get url() {
				return page.url;
			}
		}
	};
});
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string>) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));
const enhance = vi.hoisted(() => vi.fn(async () => {}));
vi.mock('$lib/markdown', async (actual) => ({
	...(await actual<typeof import('$lib/markdown')>()),
	enhance
}));
vi.mock('$lib/events', () => ({ listen: () => () => {}, follow: () => () => {} }));

import DocsPage from './[...path]/+page.svelte';

const answer = (body: unknown) => ({ ok: true, json: async () => body });
const settle = async () => {
	for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const file = (path: string, title: string) => ({
	name: path.split('/').pop(),
	path,
	kind: 'file',
	title
});
const dir = (path: string, children: unknown[]) => ({
	name: path.split('/').pop(),
	path,
	kind: 'dir',
	children
});
const reportPath = 'design/analysis/2026-10-06-bottlenecks.md';
const tree = [
	dir('design', [
		dir('design/analysis', [
			file(reportPath, 'Bottlenecks in September'),
			file('design/analysis/README.md', 'analysis')
		]),
		dir('design/experiments', [file('design/experiments/S-0001-first.md', 'First experiment')]),
		dir('design/system', [file('design/system/overview.md', 'Overview')])
	]),
	dir('docs', []),
	dir('wip', [])
];
const report = {
	path: reportPath,
	frontMatter: {
		title: 'Bottlenecks in September',
		updated: '2026-10-06T08:00:00Z',
		status: 'active',
		focus: 'bottlenecks',
		from: '2026-09-01',
		to: '2026-09-30'
	},
	body: '\n# Bottlenecks in September\n\nReview waits longest.\n'
};
const overviewPath = 'design/system/overview.md';
const overview = {
	path: overviewPath,
	frontMatter: null,
	body: [
		'# Overview',
		'',
		'The four parts.',
		'',
		'## The `flai` CLI',
		'',
		'```sh',
		'# not a heading',
		'```',
		'',
		'### Commands',
		'',
		'## The dashboard',
		'',
		'### Commands',
		''
	].join('\n')
};
const scrollIntoView = Element.prototype.scrollIntoView;

describe('the documents page (S-0223)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		page.params = { path: '' };
		document.body.innerHTML = '';
		Element.prototype.scrollIntoView = scrollIntoView;
		history.replaceState(null, '', '/');
	});

	const serve = () =>
		api.mockImplementation(async (url: string) => {
			if (url === '/api/docs/tree') return answer(tree);
			if (url === `/api/docs/file?path=${encodeURIComponent(reportPath)}`) return answer(report);
			if (url === `/api/docs/file?path=${encodeURIComponent(overviewPath)}`)
				return answer(overview);
			if (url === '/api/board') return answer({ writable: false });
			return answer([]);
		});
	const folder = (name: string) =>
		[...document.querySelectorAll('[data-doc-tree] button')].find((b) =>
			b.textContent!.trim().endsWith(name)
		);
	const links = () =>
		[...document.querySelectorAll('[data-doc-tree] a')].map((a) => [
			a.textContent!.trim(),
			a.getAttribute('href')
		]);

	it('lists analysis under design as it lists experiments, with its reports inside', async () => {
		serve();
		c = mount(DocsPage, { target: document.body });
		await settle();
		const folders = [...document.querySelectorAll('[data-doc-tree] button')].map((b) =>
			b.textContent!.replace(/[▸▾]/g, '').trim()
		);
		expect(folders).toEqual(['design', 'analysis', 'experiments', 'system', 'docs', 'wip']);
		expect(links()).toEqual([]);

		folder('analysis')!.dispatchEvent(new MouseEvent('click', { bubbles: true }));
		folder('experiments')!.dispatchEvent(new MouseEvent('click', { bubbles: true }));
		flushSync();
		expect(links()).toEqual([
			['Bottlenecks in September', `/docs/${reportPath}`],
			['analysis', '/docs/design/analysis/README.md'],
			['First experiment', '/docs/design/experiments/S-0001-first.md']
		]);
	});

	it('opens a report with its front matter, the focus and the window among it', async () => {
		page.params = { path: reportPath };
		serve();
		c = mount(DocsPage, { target: document.body });
		await settle();
		// the report's folder starts open, with the report marked as the one shown
		const open = document.querySelector<HTMLAnchorElement>(
			`[data-doc-tree] a[href="/docs/${reportPath}"]`
		)!;
		expect(open.className).toContain('bg-raised');
		expect(document.querySelector('summary')!.textContent).toContain(reportPath);
		const fields = Object.fromEntries(
			[...document.querySelectorAll('dl dt')].map((dt) => [
				dt.textContent!.trim(),
				dt.nextElementSibling!.textContent!.trim()
			])
		);
		expect(fields).toEqual({
			title: 'Bottlenecks in September',
			updated: '2026-10-06T08:00:00Z',
			status: 'active',
			focus: 'bottlenecks',
			from: '2026-09-01',
			to: '2026-09-30'
		});
		expect(document.querySelector('article')!.textContent).toContain('Review waits longest.');
	});
});

describe("the front matter's artifact IDs (S-1051)", () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		page.params = { path: '' };
		document.body.innerHTML = '';
	});

	const adrPath = 'design/adrs/ADR-0004-later.md';
	const adr = {
		path: adrPath,
		frontMatter: {
			id: 'ADR-0004',
			title: 'S-1051 plan',
			status: 'accepted',
			supersedes: ['ADR-0003'],
			topics: ['dashboard', 'flaiover'],
			refines: [],
			superseded_by: null,
			usage: { source: 'sum', seconds: 0 },
			waivers: [{ check: 'S-0001' }, ['S-0002']],
			count: 2,
			draft: false
		},
		body: '\n# ADR-0004 Later\n'
	};
	const digestPath = 'design/digest/D-0017-a-fact.md';
	const digest = {
		path: digestPath,
		frontMatter: { id: 'D-0017', sources: ['S-1073', 'TH-1653'] },
		body: '\n# A fact\n'
	};
	const open = async (path: string) => {
		page.params = { path };
		api.mockImplementation(async (url: string) => {
			if (url === '/api/docs/tree') return answer(tree);
			if (url === `/api/docs/file?path=${encodeURIComponent(adrPath)}`) return answer(adr);
			if (url === `/api/docs/file?path=${encodeURIComponent(digestPath)}`) return answer(digest);
			if (url === '/api/board') return answer({ writable: false });
			return answer([]);
		});
		c = mount(DocsPage, { target: document.body });
		await settle();
	};
	// The front matter's value for a key, as it reads, and its links, by text and href.
	const value = (key: string) =>
		[...document.querySelectorAll('dl dt')].find((dt) => dt.textContent!.trim() === key)!
			.nextElementSibling!;
	const reads = (key: string) => value(key).textContent!.trim();
	const linksIn = (key: string) =>
		[...value(key).querySelectorAll('[data-testid="id-link"]')].map((a) => [
			a.textContent,
			a.getAttribute('href')
		]);

	it('draws a linked supersedes value, and an ID inside a text as a link', async () => {
		await open(adrPath);
		expect(reads('supersedes')).toBe('ADR-0003');
		expect(linksIn('supersedes')).toEqual([['ADR-0003', '/go/ADR-0003']]);
		expect(reads('id')).toBe('ADR-0004');
		expect(linksIn('id')).toEqual([['ADR-0004', '/go/ADR-0004']]);
		expect(reads('title')).toBe('S-1051 plan');
		expect(linksIn('title')).toEqual([['S-1051', '/items/S-1051']]);
	});

	it("links each of a list's entries, joined by a comma and a space", async () => {
		await open(digestPath);
		expect(reads('sources')).toBe('S-1073, TH-1653');
		expect(linksIn('sources')).toEqual([
			['S-1073', '/items/S-1073'],
			['TH-1653', '/threads?thread=TH-1653']
		]);
	});

	it('leaves a value and a list with no ID as they read, with no link', async () => {
		await open(adrPath);
		expect(reads('status')).toBe('accepted');
		expect(reads('topics')).toBe('dashboard, flaiover');
		expect(reads('count')).toBe('2');
		expect(reads('draft')).toBe('false');
		for (const key of ['status', 'topics', 'count', 'draft']) expect(linksIn(key)).toEqual([]);
	});

	it('draws an empty list, null, a nested object, and a list entry that is one as JSON', async () => {
		await open(adrPath);
		expect(reads('refines')).toBe('[]');
		expect(reads('superseded_by')).toBe('null');
		expect(reads('usage')).toBe('{"source":"sum","seconds":0}');
		// an entry that is an object or a list is its JSON, its IDs unlinked
		expect(reads('waivers')).toBe('{"check":"S-0001"}, ["S-0002"]');
		for (const key of ['refines', 'superseded_by', 'usage', 'waivers'])
			expect(linksIn(key)).toEqual([]);
	});
});

describe('the documents page sidebar (S-0461)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		page.params = { path: '' };
		document.body.innerHTML = '';
		Element.prototype.scrollIntoView = scrollIntoView;
		history.replaceState(null, '', '/');
	});

	const serve = () =>
		api.mockImplementation(async (url: string) => {
			if (url === '/api/docs/tree') return answer(tree);
			if (url === `/api/docs/file?path=${encodeURIComponent(reportPath)}`) return answer(report);
			if (url === `/api/docs/file?path=${encodeURIComponent(overviewPath)}`)
				return answer(overview);
			if (url === '/api/board') return answer({ writable: true });
			return answer([]);
		});
	const open = async (path: string) => {
		page.params = { path };
		serve();
		c = mount(DocsPage, { target: document.body });
		await settle();
	};
	// The heading entries, by id and label, each with the ids of the entries listed under it.
	const entries = (list: Element | null): unknown[] =>
		[...(list?.querySelectorAll(':scope > li') ?? [])].map((li) => {
			const a = li.querySelector(':scope > a')!;
			const under = entries(li.querySelector(':scope > ul'));
			return under.length
				? [a.getAttribute('data-sidebar-entry'), a.textContent!.trim(), under]
				: [a.getAttribute('data-sidebar-entry'), a.textContent!.trim()];
		});
	const headings = () =>
		entries(document.querySelector('[data-sidebar-entry="On this page"] + ul'));
	// Record what is scrolled into view.
	const scrolls = () => {
		const into: Element[] = [];
		Element.prototype.scrollIntoView = function (this: Element) {
			into.push(this);
		};
		return into;
	};

	it('puts the tree in the sidebar, above the entries, with the document beside them', async () => {
		await open(overviewPath);
		const nav = document.querySelector('nav[aria-label="Documents"]')!;
		const header = nav.querySelector('[data-sidebar-header]')!;
		expect(header.querySelector('[data-doc-tree]')).not.toBeNull();
		expect(
			header.compareDocumentPosition(nav.querySelector('[data-sidebar-list="top"]')!) &
				Node.DOCUMENT_POSITION_FOLLOWING
		).toBeTruthy();
		// the open document is marked in the tree, and the document is the sidebar's content
		const shown = header.querySelector<HTMLAnchorElement>(`a[href="/docs/${overviewPath}"]`)!;
		expect(shown.className).toContain('bg-raised');
		const content = document.querySelector('[data-sidebar-content]')!;
		expect(content.querySelector('article')!.textContent).toContain('The four parts.');
		expect(content.querySelector('a[href="/edit/design/system/overview.md"]')).not.toBeNull();
	});

	it("lists the open document's headings in order, each under the one it sits in", async () => {
		await open(overviewPath);
		// a fenced comment is no heading, and a repeated heading gets the renderer's unique id
		expect(headings()).toEqual([
			[
				'overview',
				'Overview',
				[
					['the-flai-cli', 'The flai CLI', [['commands', 'Commands']]],
					['the-dashboard', 'The dashboard', [['commands-1', 'Commands']]]
				]
			]
		]);
		// each entry names a heading drawn in the document
		const article = document.querySelector('article')!;
		for (const id of ['overview', 'the-flai-cli', 'commands', 'the-dashboard', 'commands-1'])
			expect(article.querySelector(`[id="${id}"]`)?.tagName).toMatch(/^H[1-6]$/);
		for (const a of document.querySelectorAll('[data-sidebar-list="nested"] a'))
			expect(a.getAttribute('data-mode')).toBe('scroll');
	});

	it('scrolls to the heading chosen, writes its hash, and marks it current', async () => {
		await open(overviewPath);
		const into = scrolls();
		const entry = document.querySelector<HTMLAnchorElement>(
			'[data-sidebar-entry="the-dashboard"]'
		)!;
		entry.click();
		await settle();
		expect(into).toEqual([document.getElementById('the-dashboard')]);
		expect(into[0].tagName).toBe('H2');
		expect(location.hash).toBe('#the-dashboard');
		expect(entry.getAttribute('aria-current')).toBe('true');
		// the second Commands, not the first
		document.querySelector<HTMLAnchorElement>('[data-sidebar-entry="commands-1"]')!.click();
		await settle();
		expect(into[1]).toBe(document.querySelector('article h3:last-of-type'));
		expect(into[1].id).toBe('commands-1');
		expect(location.hash).toBe('#commands-1');
	});

	it('arriving with a heading in the hash lands on it once the document is drawn', async () => {
		history.replaceState(null, '', `/docs/${overviewPath}#the-flai-cli`);
		const into = scrolls();
		await open(overviewPath);
		expect(into.map((e) => e.id)).toContain('the-flai-cli');
		expect(
			document.querySelector('[data-sidebar-entry="the-flai-cli"]')!.getAttribute('aria-current')
		).toBe('true');
	});

	it('follows the document opened: its headings replace the last one', async () => {
		await open(overviewPath);
		expect(headings()).toHaveLength(1);
		page.params = { path: reportPath };
		page.moved();
		await settle();
		expect(headings()).toEqual([['bottlenecks-in-september', 'Bottlenecks in September']]);
		expect(document.querySelector('[data-sidebar-entry="the-flai-cli"]')).toBeNull();
	});

	it('lists no headings and no label before a document is open', async () => {
		serve();
		c = mount(DocsPage, { target: document.body });
		await settle();
		expect(document.querySelector('[data-sidebar-header] [data-doc-tree]')).not.toBeNull();
		expect(document.querySelector('[data-sidebar-list="top"]')!.children).toHaveLength(0);
		expect(document.querySelector('[data-sidebar-content]')!.textContent).toContain(
			'Pick a document from the tree.'
		);
	});
});

describe('the Issues page (S-0879)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		page.params = { path: '' };
		document.body.innerHTML = '';
	});

	const summaryPath = 'design/issues/summary.md';
	const summary = {
		path: summaryPath,
		frontMatter: null,
		body: [
			'# Open issues',
			'',
			'The summary.',
			'',
			'| ID | Class | Title | Count | Avg cost | Total cost | Last reported |',
			'|----|-------|-------|-------|----------|------------|---------------|',
			'| [I-0007](I-0007-friction.md) | friction | A recurring friction | 2 | 48h | 96h | 2026-12-07T06:09:45Z |',
			'| [I-0008](I-0008-linked.md) | defect | A linked defect | 1 | 15m | 15m | 2026-12-06T06:09:45Z |',
			''
		].join('\n')
	};
	// The summary as flai keeps it once the form has filed I-0010.
	const newRow =
		'| [I-0010](I-0010-reported.md) | defect | Reported from the page | 1 | | | 2026-12-17T10:00:00Z |';
	const filed = { ...summary, body: summary.body.replace(/\n$/, `\n${newRow}\n`) };
	let summaryNow = summary;
	const reported = {
		id: 'I-0010',
		title: 'Reported from the page',
		class: 'defect',
		status: 'open',
		count: 1,
		first_reported: '2026-12-17T10:00:00Z',
		last_reported: '2026-12-17T10:00:00Z',
		updated: '2026-12-17T10:00:00Z',
		path: '/repo/design/issues/I-0010-reported.md',
		committed: true,
		commit: '3f2a1b9c0d4e',
		log: []
	};
	const open = async (path: string) => {
		page.params = { path };
		summaryNow = summary;
		api.mockImplementation(async (url: string, init?: { method?: string }) => {
			if (url === '/api/docs/tree') return answer(tree);
			if (url === `/api/docs/file?path=${encodeURIComponent(summaryPath)}`)
				return answer(summaryNow);
			if (url === '/api/issues' && init?.method === 'POST') {
				summaryNow = filed;
				return answer(reported);
			}
			if (url === `/api/docs/file?path=${encodeURIComponent(overviewPath)}`)
				return answer(overview);
			if (url === '/api/board') return answer({ writable: true });
			if (url === '/api/issues?open_stories=1')
				return answer([
					{
						id: 'I-0007',
						title: 'A recurring friction',
						class: 'friction',
						status: 'open',
						count: 2,
						path: '/repo/design/issues/I-0007-friction.md',
						stories: [],
						story: ''
					},
					{
						id: 'I-0008',
						title: 'A linked defect',
						class: 'defect',
						status: 'open',
						count: 1,
						path: '/repo/design/issues/I-0008-linked.md',
						stories: [],
						story: 'S-0900'
					},
					{
						id: 'I-0009',
						title: 'Recorded on a branch',
						class: 'defect',
						status: 'open',
						count: 1,
						path: '/repo/design/issues/I-0009-branch.md',
						stories: ['S-0901'],
						story: '',
						recorded_by: { story: 'S-0901', state: 'in-progress' }
					},
					// main holds I-0010 once the form has filed it
					...(summaryNow === filed ? [{ ...reported, stories: [], story: '' }] : [])
				]);
			return answer([]);
		});
		c = mount(DocsPage, { target: document.body });
		await settle();
	};

	it('adds a Create Story column to the summary table, with the toggle and button above it', async () => {
		await open(summaryPath);
		const bar = document.querySelector('[data-testid="issue-stories"]')!;
		expect(bar.querySelector('[data-testid="issue-stories-create"]')).not.toBeNull();
		const article = document.querySelector('article')!;
		expect(bar.compareDocumentPosition(article) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		expect(article.textContent).toContain('The summary.');
		const table = article.querySelector('table')!;
		expect([...table.querySelectorAll('thead th')].map((th) => th.textContent)).toEqual([
			'ID',
			'Class',
			'Title',
			'Count',
			'Avg cost',
			'Total cost',
			'Last reported',
			'Create Story'
		]);
		const rows = [...table.querySelectorAll('tbody tr')];
		expect(rows.map((tr) => tr.children.length)).toEqual([8, 8]);
		expect(rows[0].children[5].textContent).toBe('96h');
		const check = rows[0].lastElementChild!.querySelector('[data-testid="issue-stories-check"]')!;
		expect(check.getAttribute('data-issue')).toBe('I-0007');
		const story = rows[1].lastElementChild!.querySelector('a')!;
		expect(story.textContent).toBe('S-0900');
		expect(story.getAttribute('href')).toBe('/items/S-0900');
	});

	it('lists the issues open stories recorded on their branches below the summary (S-0900)', async () => {
		await open(summaryPath);
		const article = document.querySelector('article')!;
		const branches = document.querySelector('[data-testid="issue-branches"]')!;
		const position = article.compareDocumentPosition(branches);
		expect(position & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		expect(article.contains(branches)).toBe(false);
		const row = branches.querySelector('[data-testid="issue-branch"]')!;
		expect(row.textContent).toContain(
			'recorded by S-0901, in progress, on its branch until accepted'
		);
		// the summary's table does not take it in
		expect(article.textContent).not.toContain('I-0009');
	});

	it('puts the Report an issue form above the toggle and button (S-0982)', async () => {
		await open(summaryPath);
		const form = document.querySelector('[data-testid="issue-report"]')!;
		expect(form.textContent).toContain('Report an issue');
		const bar = document.querySelector('[data-testid="issue-stories"]')!;
		expect(form.compareDocumentPosition(bar) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		// the board says the dashboard is writable, so the form is too
		const title = document.querySelector<HTMLInputElement>('[data-testid="issue-report-title"]')!;
		expect(title.disabled).toBe(false);
	});

	it('draws the summary again once an issue is reported, so its new row shows (S-0982)', async () => {
		await open(summaryPath);
		const reads = () =>
			api.mock.calls.filter(([url]) => String(url).startsWith('/api/docs/file')).length;
		const before = reads();
		expect(document.querySelector('article')!.textContent).not.toContain('I-0010');
		const field = (id: string, value: string) => {
			const el = document.querySelector<HTMLInputElement | HTMLSelectElement>(
				`[data-testid="${id}"]`
			)!;
			el.value = value;
			el.dispatchEvent(new Event(el instanceof HTMLSelectElement ? 'change' : 'input'));
			flushSync();
		};
		field('issue-report-title', 'Reported from the page');
		field('issue-report-class', 'defect');
		document
			.querySelector('[data-testid="issue-report"]')!
			.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
		await settle();
		const post = api.mock.calls.find(([url, init]) => url === '/api/issues' && init?.method);
		expect(JSON.parse(post![1].body)).toEqual({ title: 'Reported from the page', class: 'defect' });
		expect(reads()).toBe(before + 1);
		const ids = [...document.querySelectorAll('article table tbody tr td:first-child')].map((td) =>
			td.textContent!.trim()
		);
		expect(ids).toEqual(['I-0007', 'I-0008', 'I-0010']);
		// the picker read the issues again, so the new row has its Create Story checkbox
		const lists = api.mock.calls.filter(([url]) => url === '/api/issues?open_stories=1').length;
		expect(lists).toBe(2);
		const last = document.querySelector('article table tbody tr:last-child')!;
		const box = last.querySelector('td[data-issue-stories-cell] input[type="checkbox"]');
		expect(box).not.toBeNull();
		const done = document.querySelector('[data-testid="issue-report-done"] a')!;
		expect(done.getAttribute('href')).toBe('/docs/design/issues/I-0010-reported.md');
	});

	it("offers no issue's actions on the summary (S-0982)", async () => {
		await open(summaryPath);
		expect(document.querySelector('[data-testid="issue-actions"]')).toBeNull();
	});

	it('leaves them out of every other document', async () => {
		await open(overviewPath);
		expect(document.querySelector('[data-testid="issue-report"]')).toBeNull();
		expect(document.querySelector('[data-testid="issue-actions"]')).toBeNull();
		expect(document.querySelector('[data-testid="issue-stories"]')).toBeNull();
		expect(document.querySelector('[data-testid="issue-stories-column"]')).toBeNull();
		expect(api.mock.calls.some(([url]) => String(url).startsWith('/api/issues'))).toBe(false);
	});
});

describe("an issue's own page (S-0982)", () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		page.params = { path: '' };
		document.body.innerHTML = '';
	});

	const issuePath = 'design/issues/I-0007-friction.md';
	const issueDoc = (count: number, status = 'open') => ({
		path: issuePath,
		frontMatter: {
			id: 'I-0007',
			title: 'A recurring friction',
			class: 'efficiency',
			status,
			count,
			cost: '48h'
		},
		body: '\n# I-0007 A recurring friction\n\n## Description\nIt recurs.\n'
	});
	// Not an issue's document, though it sits beside them and has an id.
	const lookalikePath = 'design/issues/README.md';
	const lookalike = { path: lookalikePath, frontMatter: { id: 'I-0007' }, body: '# Issues\n' };
	let issueNow = issueDoc(2);
	const bumped = {
		...issueDoc(3).frontMatter,
		first_reported: '2026-12-07T06:09:45Z',
		last_reported: '2026-12-17T10:00:00Z',
		updated: '2026-12-17T10:00:00Z',
		path: '/repo/design/issues/I-0007-friction.md',
		committed: true,
		commit: '3f2a1b9c0d4e',
		log: []
	};
	const open = async (path: string, status = 'open') => {
		page.params = { path };
		issueNow = issueDoc(2, status);
		api.mockImplementation(async (url: string, init?: { method?: string }) => {
			if (url === '/api/docs/tree') return answer(tree);
			if (url === `/api/docs/file?path=${encodeURIComponent(issuePath)}`) return answer(issueNow);
			if (url === `/api/docs/file?path=${encodeURIComponent(lookalikePath)}`)
				return answer(lookalike);
			if (url === `/api/docs/file?path=${encodeURIComponent(reportPath)}`) return answer(report);
			if (url === '/api/issues/I-0007/bump' && init?.method === 'POST') {
				issueNow = issueDoc(3);
				return answer(bumped);
			}
			if (url === '/api/board') return answer({ writable: true });
			return answer([]);
		});
		c = mount(DocsPage, { target: document.body });
		await settle();
	};
	const actions = () => document.querySelector('[data-testid="issue-actions"]');
	const count = () =>
		Object.fromEntries(
			[...document.querySelectorAll('dl dt')].map((dt) => [
				dt.textContent!.trim(),
				dt.nextElementSibling!.textContent!.trim()
			])
		).count;

	it('offers its actions below the front matter, for the id the front matter gives', async () => {
		await open(issuePath);
		const panel = actions()!;
		expect(panel.textContent).toContain('I-0007');
		const front = document.querySelector('details')!;
		expect(front.compareDocumentPosition(panel) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		const article = document.querySelector('article')!;
		expect(panel.compareDocumentPosition(article) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		// the board says the dashboard is writable, so the actions are too
		const bump = document.querySelector<HTMLButtonElement>(
			'[data-testid="issue-actions-bump-submit"]'
		)!;
		expect(bump.disabled).toBe(false);
	});

	it('reads the document again once an occurrence is recorded, so the new count shows', async () => {
		await open(issuePath);
		const reads = () =>
			api.mock.calls.filter(([url]) => String(url).startsWith('/api/docs/file')).length;
		const before = reads();
		expect(count()).toBe('2');
		document
			.querySelector('[data-testid="issue-actions-bump"]')!
			.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
		await settle();
		expect(api.mock.calls.some(([url]) => url === '/api/issues/I-0007/bump')).toBe(true);
		expect(reads()).toBe(before + 1);
		expect(count()).toBe('3');
		expect(document.querySelector('[data-testid="issue-actions-count"]')!.textContent).toBe('3');
	});

	it('offers neither action on a closed issue', async () => {
		await open(issuePath, 'closed');
		expect(actions()!.textContent).toContain('I-0007 is closed');
		expect(document.querySelector('[data-testid="issue-actions-bump"]')).toBeNull();
		expect(document.querySelector('[data-testid="issue-actions-close"]')).toBeNull();
	});

	it("offers no actions on a document that is not an issue's own", async () => {
		await open(lookalikePath);
		expect(document.querySelector('article')!.textContent).toContain('Issues');
		expect(actions()).toBeNull();
		unmount(c!);
		document.body.innerHTML = '';
		await open(reportPath);
		expect(actions()).toBeNull();
	});
});
