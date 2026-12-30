import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import DocEditor from './DocEditor.svelte';
import { addedStateFlow, baselineFlow } from '$lib/lanes.fixture';
import { projectState, resetForTests } from '$lib/project.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace('[...path]', params.path ?? '').replace('[id]', params.id ?? '')
}));
vi.mock('$lib/markdown', () => ({
	render: (md: string) => `<p>${md.length} chars</p>`,
	enhance: async () => {}
}));

const DOC = '---\ntitle: Plan\nupdated: 2026-09-01\n---\n\n# Plan\n\n## Shape\ntext\n';
const settle = async () => {
	for (let i = 0; i < 6; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const json = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: String(status),
	json: async () => body
});

type Reply = ReturnType<typeof json>;
/** Route the mocked api by URL and method; `put` answers the save, `lint` the lint of what is sent. */
function backend(
	doc: Record<string, unknown>,
	put?: () => Reply,
	items: unknown[] = [],
	lint: (content: string) => Reply = () => json({ findings: [] }),
	flow = baselineFlow
) {
	api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
		if (init?.method === 'PUT') return put ? put() : json({});
		if (url.startsWith('/api/docs/lint')) return lint(JSON.parse(init!.body!).content);
		if (url.startsWith('/api/docs/edit')) return json(doc);
		if (url.startsWith('/api/items')) return json(items);
		if (url.startsWith('/api/threads')) return json([]);
		if (url === '/api/board') return json({ ...flow, writable: true });
		return json({});
	});
}
const bodyBox = () =>
	document.querySelector('textarea[aria-label="Body (markdown)"]') as HTMLTextAreaElement;
const saveButton = () =>
	[...document.querySelectorAll('button')].find((b) => /^Sav/.test(b.textContent ?? ''))!;
function type(el: HTMLTextAreaElement, value: string) {
	el.value = value;
	el.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
}
/** Each ID link inside an element: its ID, where it leads, and the tab it opens in (S-1084). */
const leads = (el: Element) =>
	[...el.querySelectorAll<HTMLAnchorElement>('a[data-id]')].map((a) => [
		a.dataset.id,
		a.getAttribute('href'),
		a.getAttribute('target')
	]);
const STORY = ['S-0042', '/items/S-0042', '_blank'];
const sent = () =>
	JSON.parse(
		api.mock.calls.filter((c) => (c[1] as { method?: string })?.method === 'PUT').at(-1)![1].body
	);

describe('DocEditor', () => {
	let c: ReturnType<typeof mount> | undefined;
	beforeEach(() => localStorage.clear());
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
		resetForTests();
	});

	it('edits body and front matter of a design document and saves with the loaded hash', async () => {
		backend({ path: 'design/system/plan.md', content: DOC, hash: 'h1', mode: 'full' }, () =>
			json({ hash: 'h2', committed: true, commit: 'abc1234' })
		);
		const ondirty = vi.fn();
		c = mount(DocEditor, {
			target: document.body,
			props: { path: 'design/system/plan.md', ondirty }
		});
		await settle();
		expect(document.querySelector('textarea[aria-label="Front matter (YAML)"]')).not.toBeNull();
		expect(saveButton().disabled).toBe(true); // nothing to save yet
		type(bodyBox(), bodyBox().value.replace('text', 'better text'));
		expect(ondirty).toHaveBeenLastCalledWith(true);
		expect(saveButton().disabled).toBe(false);
		saveButton().click();
		await settle();
		expect(sent()).toMatchObject({
			path: 'design/system/plan.md',
			hash: 'h1',
			content: DOC.replace('text', 'better text')
		});
		expect(document.body.textContent).toContain('committed as abc1234');
		// S-0151: the saved notice is dismissed by its X
		document.querySelector<HTMLButtonElement>('[data-testid="dismiss"]')!.click();
		flushSync();
		expect(document.querySelector('[data-testid="doc-editor-notice"]')).toBeNull();
	});

	it('shows flai-owned front matter read-only and sends it back unchanged', async () => {
		const story = '---\nid: S-0001\nstatus: backlog\n---\n\n# S-0001\n\n## Goal\n';
		backend(
			{
				path: 'wip/kanban/stories/S-0001-x.md',
				content: story,
				hash: 'h1',
				mode: 'body',
				reason: 'flai owns a work item’s front matter'
			},
			() => json({ hash: 'h2', committed: false })
		);
		c = mount(DocEditor, {
			target: document.body,
			props: { path: 'wip/kanban/stories/S-0001-x.md' }
		});
		await settle();
		expect(document.querySelector('textarea[aria-label="Front matter (YAML)"]')).toBeNull();
		expect(document.querySelector('[data-testid="front-matter-readonly"]')?.textContent).toContain(
			'status: backlog'
		);
		expect(document.body.textContent).toContain('flai owns');
		type(bodyBox(), bodyBox().value + 'Edit bodies.\n');
		saveButton().click();
		await settle();
		expect(sent().content).toBe(story + 'Edit bodies.\n');
		expect(document.body.textContent).toContain('Not committed');
	});

	it('offers no editor for a document flai will not let be edited', async () => {
		backend({
			path: 'wip/agents/index.md',
			content: '# Index\n',
			hash: 'h',
			mode: 'none',
			reason: 'index.md is generated from the narratives'
		});
		c = mount(DocEditor, { target: document.body, props: { path: 'wip/agents/index.md' } });
		await settle();
		expect(document.querySelector('textarea')).toBeNull();
		expect(document.body.textContent).toContain('generated from the narratives');
	});

	it('lists the findings when flai refuses, and keeps the text', async () => {
		backend({ path: 'design/system/plan.md', content: DOC, hash: 'h1', mode: 'full' }, () =>
			json(
				{
					error: 'flai check has 1 finding(s) with this content; nothing was saved',
					findings: [
						{
							level: 'warning',
							rule: 'doc.title',
							path: 'design/system/plan.md',
							line: 1,
							message: 'front matter needs a title'
						}
					]
				},
				422
			)
		);
		c = mount(DocEditor, { target: document.body, props: { path: 'design/system/plan.md' } });
		await settle();
		type(bodyBox(), bodyBox().value + 'more\n');
		saveButton().click();
		await settle();
		const alert = document.querySelector('[role=alert]')!.textContent ?? '';
		expect(alert).toContain('nothing was saved');
		expect(alert).toContain('doc.title: front matter needs a title');
		expect(bodyBox().value).toContain('more');
	});

	it('shows a conflict with its diff, and saves over it only with the current hash', async () => {
		let saves = 0;
		backend({ path: 'design/system/plan.md', content: DOC, hash: 'h1', mode: 'full' }, () =>
			++saves === 1
				? json(
						{
							error: 'design/system/plan.md changed after it was loaded',
							current: DOC.replace('text', 'their text'),
							hash: 'h-theirs',
							diff: '-their text\n+my text'
						},
						409
					)
				: json({ hash: 'h3', committed: true, commit: 'def5678' })
		);
		c = mount(DocEditor, { target: document.body, props: { path: 'design/system/plan.md' } });
		await settle();
		type(bodyBox(), bodyBox().value.replace('text', 'my text'));
		saveButton().click();
		await settle();
		expect(document.querySelector('[role=alert]')!.textContent).toContain('+my text');
		const over = [...document.querySelectorAll('button')].find((b) =>
			b.textContent?.includes('Save mine over it')
		)!;
		over.click();
		await settle();
		expect(sent().hash).toBe('h-theirs');
		expect(document.body.textContent).toContain('committed as def5678');
	});

	it('loads the current version on a conflict when asked', async () => {
		backend({ path: 'design/system/plan.md', content: DOC, hash: 'h1', mode: 'full' }, () =>
			json({ error: 'changed', current: DOC.replace('text', 'their text'), hash: 'h-theirs' }, 409)
		);
		c = mount(DocEditor, { target: document.body, props: { path: 'design/system/plan.md' } });
		await settle();
		type(bodyBox(), bodyBox().value.replace('text', 'my text'));
		saveButton().click();
		await settle();
		[...document.querySelectorAll('button')]
			.find((b) => b.textContent?.includes('Load the current version'))!
			.click();
		await settle();
		expect(bodyBox().value).toContain('their text');
		expect(saveButton().disabled).toBe(true);
	});

	it('warns when a story touches the document and waits for the acknowledgement', async () => {
		backend(
			{ path: 'design/system/plan.md', content: DOC, hash: 'h1', mode: 'full' },
			() => json({ hash: 'h2', committed: true, commit: 'abc' }),
			[{ id: 'S-0040', title: 'Editing', status: 'in-progress', touches: ['design/system'] }]
		);
		c = mount(DocEditor, { target: document.body, props: { path: 'design/system/plan.md' } });
		await settle();
		expect(document.body.textContent).toContain('Being worked on by');
		expect(document.body.textContent).toContain('S-0040');
		type(bodyBox(), bodyBox().value + 'x\n');
		expect(saveButton().disabled).toBe(true);
		(document.querySelector('input[type=checkbox]') as HTMLInputElement).click();
		flushSync();
		expect(saveButton().disabled).toBe(false);
	});

	// S-0758: underway is the kind of the story's state, so an active lane the workflow adds counts
	it('warns of a story in a state the workflow adds, and not of one in a closed state', async () => {
		backend(
			{ path: 'design/system/plan.md', content: DOC, hash: 'h1', mode: 'full' },
			undefined,
			[
				{ id: 'S-0041', title: 'Testing', status: 'testing', touches: ['design/system'] },
				{ id: 'S-0042', title: 'Done', status: 'done', touches: ['design/system'] }
			],
			undefined,
			addedStateFlow
		);
		c = mount(DocEditor, { target: document.body, props: { path: 'design/system/plan.md' } });
		await settle();
		expect(document.body.textContent).toContain('S-0041');
		expect(document.body.textContent).not.toContain('S-0042');
	});

	it('opens a thread on the heading under the cursor', async () => {
		backend({ path: 'design/system/plan.md', content: DOC, hash: 'h1', mode: 'full' });
		c = mount(DocEditor, { target: document.body, props: { path: 'design/system/plan.md' } });
		await settle();
		const threadButton = () =>
			[...document.querySelectorAll('button')].find((b) =>
				b.textContent?.includes('Open a thread on')
			)!;
		expect(threadButton().disabled).toBe(true); // no caret yet
		const box = bodyBox();
		const at = box.value.indexOf('text');
		box.setSelectionRange(at, at);
		box.dispatchEvent(new Event('click', { bubbles: true }));
		flushSync();
		expect(threadButton().textContent).toContain('Shape');
		threadButton().click();
		await settle();
		// the Threads composer is open with that heading selected
		const select = document.querySelector('select') as HTMLSelectElement | null;
		expect(select?.value).toBe('Shape');
	});

	it('opens with the caret at the start of the line it is given', async () => {
		backend({ path: 'design/system/plan.md', content: DOC, hash: 'h1', mode: 'full' });
		c = mount(DocEditor, {
			target: document.body,
			props: { path: 'design/system/plan.md', line: 8 } // file line 8 is "## Shape"
		});
		await settle();
		const box = bodyBox();
		expect(document.activeElement).toBe(box);
		expect(box.selectionStart).toBe(box.value.indexOf('## Shape'));
		expect(box.selectionEnd).toBe(box.selectionStart);
	});

	it('lists the lint findings of the text as loaded and as edited, and goes to one on a click', async () => {
		const lints: string[] = [];
		backend(
			{ path: 'design/system/plan.md', content: DOC, hash: 'h1', mode: 'full' },
			undefined,
			[],
			(content) => {
				lints.push(content);
				return json({
					path: 'design/system/plan.md',
					findings: content.includes('better')
						? []
						: [
								{
									line: 8,
									rule: 'MD022',
									alias: 'blanks-around-headings',
									message: 'Headings should be surrounded by blank lines'
								}
							]
				});
			}
		);
		c = mount(DocEditor, { target: document.body, props: { path: 'design/system/plan.md' } });
		await settle();
		const panel = () => document.querySelector('[data-testid="doc-editor-lint"]')!;
		expect(panel().textContent).toContain('subset of the markdownlint rules');
		expect(panel().textContent).toContain('markdown tier decides at acceptance');
		expect(panel().textContent).toContain('line 8');
		expect(panel().textContent).toContain('MD022/blanks-around-headings');
		expect(panel().textContent).toContain('surrounded by blank lines');
		expect(lints).toEqual([DOC]);

		panel().querySelector('button')!.click();
		await settle();
		const box = bodyBox();
		expect(document.activeElement).toBe(box);
		expect(box.selectionStart).toBe(box.value.indexOf('## Shape'));

		type(box, box.value.replace('text', 'better text'));
		await settle();
		expect(lints).toHaveLength(1); // a pause in typing comes first
		await new Promise((r) => setTimeout(r, 450));
		await settle();
		expect(lints.at(-1)).toBe(DOC.replace('text', 'better text'));
		expect(panel().textContent).toContain('No findings');
	});

	it('shows no lint at all when the host flai has no doc.lint', async () => {
		backend(
			{ path: 'design/system/plan.md', content: DOC, hash: 'h1', mode: 'full' },
			undefined,
			[],
			() => json({ error: 'the host flai lacks doc.lint' }, 501)
		);
		c = mount(DocEditor, { target: document.body, props: { path: 'design/system/plan.md' } });
		await settle();
		expect(api.mock.calls.some((call) => String(call[0]).startsWith('/api/docs/lint'))).toBe(true);
		expect(document.querySelector('[data-testid="doc-editor-lint"]')).toBeNull();
		expect(document.body.textContent).not.toContain('lacks doc.lint');
	});

	it('reads and saves on the story branch it is given, and says so', async () => {
		backend({ path: 'docs/users/flai.md', content: DOC, hash: 'h1', mode: 'full' }, () =>
			json({ hash: 'h2', committed: true, commit: 'abc1234' })
		);
		const onsaved = vi.fn();
		c = mount(DocEditor, {
			target: document.body,
			props: { path: 'docs/users/flai.md', story: 'S-0378', onsaved }
		});
		await settle();
		const gets = () =>
			api.mock.calls.map((call) => String(call[0])).filter((u) => u.startsWith('/api/docs/edit'));
		expect(gets()).toEqual(['/api/docs/edit?path=docs%2Fusers%2Fflai.md&story=S-0378']);
		expect(document.querySelector('[data-testid="doc-editor-branch"]')?.textContent).toContain(
			'story/S-0378'
		);
		type(bodyBox(), bodyBox().value + 'fixed\n');
		saveButton().click();
		await settle();
		expect(sent()).toMatchObject({ path: 'docs/users/flai.md', hash: 'h1', story: 'S-0378' });
		expect(gets()).toHaveLength(2);
		expect(gets()[1]).toContain('&story=S-0378');
		expect(onsaved).toHaveBeenCalledWith({
			path: 'docs/users/flai.md',
			hash: 'h2',
			commit: 'abc1234',
			committed: true
		});
	});

	// S-1054: the story in the branch name links its item page, in a new tab so that the dialog's
	// page stays as it is, with the tab's project
	it('links the story in the branch name in a new tab, and the name still reads story/S-nnnn', async () => {
		backend({ path: 'docs/users/flai.md', content: DOC, hash: 'h1', mode: 'full' });
		projectState.pick('acme', false);
		c = mount(DocEditor, {
			target: document.body,
			props: { path: 'docs/users/flai.md', story: 'S-0378' }
		});
		await settle();
		const branch = document.querySelector('[data-testid="doc-editor-branch"]')!;
		expect(branch.textContent).toBe('saves on branch story/S-0378');
		const links = [...branch.querySelectorAll<HTMLAnchorElement>('a')];
		expect(links).toHaveLength(1);
		expect(links[0].textContent).toBe('S-0378');
		expect(links[0].dataset.testid).toBe('id-link');
		expect(links[0].dataset.id).toBe('S-0378');
		expect(links[0].getAttribute('href')).toBe('/items/S-0378?project=acme');
		expect(links[0].target).toBe('_blank');
		expect(links[0].rel).toBe('noopener');
	});

	it('names no branch and links no story for a document saved on main', async () => {
		backend({ path: 'docs/users/flai.md', content: DOC, hash: 'h1', mode: 'full' });
		c = mount(DocEditor, { target: document.body, props: { path: 'docs/users/flai.md' } });
		await settle();
		expect(document.querySelector('[data-testid="doc-editor-branch"]')).toBeNull();
		expect(document.querySelector('[data-testid="id-link"]')).toBeNull();
	});

	// S-0871: unsaved text is kept in the browser and laid over the next read
	describe('drafts', () => {
		const PATH = 'design/system/plan.md';
		const open = async (story?: string) => {
			c = mount(DocEditor, { target: document.body, props: { path: PATH, story } });
			await settle();
		};
		const close = () => {
			unmount(c!);
			c = undefined;
		};
		const testid = (id: string) => document.querySelector(`[data-testid="${id}"]`);
		const drafts = () =>
			Object.keys(localStorage).filter((k) => k.startsWith('flaiover-draft:')).length;
		const what = () =>
			document.querySelector('input[aria-label="What changed"]') as HTMLInputElement;

		it('keeps an edit across an unmount and a remount, per story branch', async () => {
			backend({ path: PATH, content: DOC, hash: 'h1', mode: 'full' }, () =>
				json({ hash: 'h2', committed: true, commit: 'abc' })
			);
			await open();
			type(bodyBox(), bodyBox().value.replace('text', 'my text'));
			what().value = 'Sharper shape';
			what().dispatchEvent(new Event('input', { bubbles: true }));
			await settle();
			close();

			await open();
			expect(bodyBox().value).toContain('my text');
			expect(what().value).toBe('Sharper shape');
			expect(testid('doc-draft-restored')).not.toBeNull();
			expect(testid('doc-draft-stale')).toBeNull();
			expect(saveButton().disabled).toBe(false);
			saveButton().click();
			await settle();
			expect(sent()).toMatchObject({
				hash: 'h1',
				content: DOC.replace('text', 'my text'),
				message: 'Sharper shape'
			});
			close();

			// the same path on a story's branch is another draft
			await open('S-0001');
			expect(bodyBox().value).not.toContain('my text');
			expect(testid('doc-draft-restored')).toBeNull();
		});

		it('warns when the document changed under a kept draft, and saves with the draft’s hash', async () => {
			backend({ path: PATH, content: DOC, hash: 'h1', mode: 'full' });
			await open();
			type(bodyBox(), bodyBox().value.replace('text', 'my text'));
			await settle();
			close();

			const theirs = DOC.replace('title: Plan', 'title: Their plan');
			backend({ path: PATH, content: theirs, hash: 'h-theirs', mode: 'full' }, () =>
				json({ error: 'changed', current: theirs, hash: 'h-theirs', diff: '-text\n+my text' }, 409)
			);
			await open();
			const fm = document.querySelector(
				'textarea[aria-label="Front matter (YAML)"]'
			) as HTMLTextAreaElement;
			expect(fm.value).toContain('title: Their plan'); // what they changed and I did not
			expect(bodyBox().value).toContain('my text'); // what I changed wins
			expect(testid('doc-draft-stale')).not.toBeNull();
			expect(testid('doc-draft-restored')).toBeNull();
			saveButton().click();
			await settle();
			expect(sent().hash).toBe('h1');
			expect(document.querySelector('[role=alert]')!.textContent).toContain('+my text');
		});

		it('drops the draft on a save flai accepted', async () => {
			backend({ path: PATH, content: DOC, hash: 'h1', mode: 'full' }, () =>
				json({ hash: 'h2', committed: true, commit: 'abc' })
			);
			await open();
			type(bodyBox(), bodyBox().value + 'more\n');
			await settle();
			expect(drafts()).toBe(1);
			saveButton().click();
			await settle();
			expect(drafts()).toBe(0);
			close();
			await open();
			expect(bodyBox().value).not.toContain('more');
			expect(testid('doc-draft-restored')).toBeNull();
		});

		it('drops the draft and reads the document again on discard', async () => {
			backend({ path: PATH, content: DOC, hash: 'h1', mode: 'full' });
			await open();
			type(bodyBox(), bodyBox().value + 'more\n');
			await settle();
			close();
			await open();
			expect(bodyBox().value).toContain('more');
			testid('doc-draft-restored')!.querySelector('button')!.click();
			await settle();
			expect(bodyBox().value).not.toContain('more');
			expect(testid('doc-draft-restored')).toBeNull();
			expect(saveButton().disabled).toBe(true);
			expect(drafts()).toBe(0);
		});
	});

	describe('the IDs flai names (S-1084)', () => {
		const PATH = 'design/system/plan.md';
		const READ = { path: PATH, content: DOC, hash: 'h1', mode: 'full' };
		const open = async () => {
			c = mount(DocEditor, { target: document.body, props: { path: PATH } });
			await settle();
		};
		const save = async () => {
			type(bodyBox(), bodyBox().value + 'more\n');
			saveButton().click();
			await settle();
		};
		const alert = () => document.querySelector('[role="alert"]')!;

		it("links them in a refused save and in a finding's message, in a new tab, and keeps the text", async () => {
			const finding = { level: 'warning', rule: 'story.after', line: 1 };
			backend(READ, () =>
				json(
					{
						error: 'S-0042 has 2 findings',
						findings: [
							{ ...finding, path: PATH, message: 'waits for S-0042, which is done' },
							{ ...finding, path: 'wip/kanban/stories/S-0007-x.md', message: 'quotes S-108...' }
						]
					},
					422
				)
			);
			await open();
			await save();
			expect(alert().querySelector('p')!.textContent).toBe('S-0042 has 2 findings');
			expect(leads(alert().querySelector('p')!)).toEqual([STORY]);
			const [named, plain] = [...alert().querySelectorAll('li')];
			expect(named.textContent).toBe(
				`${PATH}:1: warning: story.after: waits for S-0042, which is done`
			);
			expect(leads(named)).toEqual([STORY]);
			// neither the ID in the path nor the one the lint cut is a link
			expect(plain.textContent).toBe(
				'wip/kanban/stories/S-0007-x.md:1: warning: story.after: quotes S-108...'
			);
			expect(leads(plain)).toEqual([]);
			expect(bodyBox().value).toContain('more');
		});

		it('draws a refusal with no findings and no ID as before, with no link', async () => {
			backend(READ, () => json({ error: 'the folder is read-only' }, 400));
			await open();
			await save();
			expect(alert().textContent!.trim()).toBe('the folder is read-only');
			expect(alert().querySelector('ul')).toBeNull();
			expect(alert().querySelector('a')).toBeNull();
		});

		it('links them in why the document could not be read', async () => {
			api.mockImplementation(async (url: string) =>
				url.startsWith('/api/docs/edit')
					? json({ error: 'S-0042 has no worktree' }, 404)
					: json(url === '/api/board' ? baselineFlow : [])
			);
			await open();
			expect(alert().textContent!.trim()).toBe('S-0042 has no worktree');
			expect(leads(alert())).toEqual([STORY]);
		});

		it('links them in why the document, or its front matter, is read-only', async () => {
			backend({ ...READ, mode: 'none', reason: 'S-0042 is archived' });
			await open();
			const status = document.querySelector('[role="status"]')!;
			expect(status.textContent!.trim()).toBe(
				'This document cannot be edited here: S-0042 is archived.'
			);
			expect(leads(status)).toEqual([STORY]);
			unmount(c!);
			backend({ ...READ, mode: 'body', reason: 'flai owns it: see S-0042' });
			await open();
			const heading = document.querySelector('h2')!;
			expect(heading.textContent!.replace(/\s+/g, ' ').trim()).toBe(
				'Front matter· read-only: flai owns it: see S-0042'
			);
			expect(leads(heading)).toEqual([STORY]);
		});

		it('links them in why the document could not be linted', async () => {
			backend(READ, undefined, [], () => json({ error: 'S-0042 broke the lint' }, 500));
			await open();
			const said = document.querySelector('[data-testid="doc-editor-lint"] p')!;
			expect(said.textContent).toBe('Could not lint: S-0042 broke the lint');
			expect(leads(said)).toEqual([STORY]);
		});

		it('keeps a lint finding a button with text, since a button can hold no link', async () => {
			backend(READ, undefined, [], () =>
				json({ findings: [{ line: 8, rule: 'MD013', message: 'S-0042 is too long' }] })
			);
			await open();
			const finding = document.querySelector('[data-testid="doc-editor-lint"] li button')!;
			expect(finding.lastElementChild!.textContent).toBe('S-0042 is too long');
			expect(finding.querySelector('a')).toBeNull();
		});
	});
});
