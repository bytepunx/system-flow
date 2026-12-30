// S-1028: the merge page shows a story's rebase merge as the Template upgrade page shows a session:
// a line naming the story, its round, and main's and the replayed commit; the rail beside the file
// in view, the first file with a block open chosen, each block with its base, main's, and the
// story's text and the merger's note or decision; Discuss, Restore original, and Approve posted to
// /api/merge/[id]/block; how many blocks wait for the operator; no Start, Accept, Finish, or
// Abandon; the rebase-merge host action off, as the status says or a write's 403 finds; no merge
// open; flai serve's notices for its own story read again, another story's not; and a flai too old
// for merge.status drawn as UpgradeNotice with Upgrade flai (S-1038). With no merge open, the story
// it names links its item page, and the heading's story stays text (S-1054).
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Listener, MergeNotice } from '$lib/events';
import type { RebaseMerge, RebaseStatus } from '$lib/merge';
import { STORY_SIDES, type UpgradeBlock, type UpgradeFileStatus } from '$lib/upgrade';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
// the page's address, whose [id] a test may set to something other than a story ID
const route = vi.hoisted(() => ({ page: { params: { id: 'S-0042' } } }));
vi.mock('$app/state', () => route);
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\w+)\]/g, (_, k: string) => params[k])
}));
// what the page listens to, to deliver flai serve's notices to
const events = vi.hoisted(() => ({ listeners: [] as Listener[] }));
vi.mock('$lib/events', () => ({
	listen: (l: Listener) => {
		events.listeners.push(l);
		return () => {
			events.listeners = events.listeners.filter((x) => x !== l);
		};
	}
}));

import Page from './[id]/+page.svelte';

const STORY = 'S-0042';
const ENABLE = 'flai serve enable rebase-merge';
const OFF = `the host action "rebase-merge" is not enabled for this project. On the host, in the project, run: ${ENABLE}`;
/** flai's Turn on for rebase-merge, served with whether the settings host action is on (S-1035). */
const turnOn = (enabled: boolean) => ({
	method: 'settings.action',
	params: { action: 'rebase-merge', on: true },
	label: 'Turn on rebase-merge',
	follow: { kind: 'answer' },
	host_action: 'settings',
	enabled
});
const CONFLICTED = 'flai/internal/serve/serve.go';
const MERGED = 'README.md';
const statusURL = `/api/merge/${STORY}`;
const blockURL = `${statusURL}/block`;

const settle = async () => {
	for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const one = <T extends HTMLElement = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
const railFile = (path: string) =>
	one('upgrade-rail')!.querySelector<HTMLButtonElement>(`[data-upgrade-file="${path}"]`)!;
const text = (el: Element | null) => el!.textContent!.replace(/\s+/g, ' ').trim();
const refusalLabels = () =>
	[...one('merge-refusal')!.querySelectorAll('[data-testid="action-button"]')].map(text);
const answer = (status: number, body: unknown) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});

const rebase = (files: UpgradeFileStatus[]): RebaseMerge => ({
	story: STORY,
	worktree: `.flai-cache/worktrees/${STORY}`,
	branch: `story/${STORY}`,
	main: '1234567890abcdef',
	replayed: 'fedcba0987654321',
	round: 2,
	started_by: 'flai',
	started_at: '2026-12-22T09:00:00Z',
	stopped_at: '2026-12-22T09:00:00Z',
	files: files.map((f) => ({ path: f.path, class: f.class, status: f.status, has_base: true }))
});

const fileStatus = (path: string, over: Partial<UpgradeFileStatus> = {}): UpgradeFileStatus => ({
	path,
	class: 'conflict',
	status: 'pending',
	counts: { template: 1, conflict: 1 },
	block_counts: { open: 1, merged: 0 },
	...over
});

const block = (over: Partial<UpgradeBlock> = {}): UpgradeBlock => ({
	id: 1,
	kind: 'conflict',
	after: 1,
	base: ['func serve() {}'],
	template: ['func serve(ctx context.Context) {}'],
	project: ['func serve(log *slog.Logger) {}'],
	hash: 'cafe',
	decision: 'open',
	note: 'Both sides changed the signature; which arguments does the story need?',
	conversation: [],
	...over
});

/** flai on the host: the merge's files and blocks, how it answers a write, and what it was asked. */
const host = {
	files: null as UpgradeFileStatus[] | null,
	blocks: {} as Record<string, UpgradeBlock[]>,
	enabled: true,
	refuse: null as { status: number; body: unknown } | null,
	note: ''
};
type Sent = { method: string; url: string; body: Record<string, unknown> | undefined };
let sent: Sent[] = [];

const status = () => {
	const files = host.files;
	if (!files) return { story: STORY, merge: null };
	const pending = files.filter((f) => f.status === 'pending').length;
	const open = files.reduce((n, f) => n + f.block_counts.open, 0);
	const merge: RebaseStatus = {
		session: null,
		rebase: rebase(files),
		files,
		pending,
		approved: files.length - pending,
		block_counts: { open, merged: 0 }
	};
	return { story: STORY, merge };
};

const fileOf = (s: UpgradeFileStatus) => {
	const blocks = host.blocks[s.path] ?? [];
	return {
		...s,
		story: STORY,
		blocks,
		stale: [],
		lines: [
			{ number: 1, text: `package serve${host.note}`, class: 'template' },
			...blocks.map((b, k) => ({
				number: k + 2,
				text: b.template[0],
				class: b.decision === 'open' ? 'conflict' : 'settled',
				block: b.id
			}))
		]
	};
};

function backend() {
	api.mockImplementation(async (url: string, init: RequestInit = {}) => {
		const method = (init.method ?? 'GET').toUpperCase();
		const body = init.body ? JSON.parse(String(init.body)) : undefined;
		sent.push({ method, url, body });
		const [route, query = ''] = url.split('?');
		if (route === `/api/merge/${STORY}/file`) {
			const path = new URLSearchParams(query).get('path');
			const f = host.files?.find((x) => x.path === path);
			if (!f) return answer(404, { error: `no file ${path}` });
			return answer(200, fileOf(f));
		}
		if (route === statusURL) return answer(200, { ...status(), enabled: host.enabled });
		if (route === blockURL) return blockAnswer(body!);
		if (route === '/api/host') return answer(200, { host_enabled: true });
		return answer(404, { error: `no route ${url}` });
	});
}

/** merge.block on the host: host.refuse, else the block acted on, its file approved once none is open. */
function blockAnswer(body: Record<string, unknown>) {
	if (host.refuse) return answer(host.refuse.status, host.refuse.body);
	const path = body.path as string;
	const b = host.blocks[path]?.find((x) => x.id === body.block);
	const f = host.files?.find((x) => x.path === path);
	if (!b || !f) return answer(400, { error: `no block ${body.block} of ${path}` });
	const at = '2026-12-22T10:00:00Z';
	if (body.action === 'say') {
		b.conversation = [...b.conversation, { author: 'alex', at, text: body.text as string }];
	} else {
		b.decision = body.action === 'restore' ? 'restored' : 'approved';
		b.by = 'alex';
		f.block_counts = { open: 0, merged: 0, [b.decision]: 1 };
		f.status = 'approved';
	}
	return answer(200, { action: body.action, data: {}, file: fileOf(f), status: status() });
}

const reads = (url: string) => sent.filter((s) => s.method === 'GET' && s.url === url).length;
const blockPosts = () =>
	sent.filter((s) => s.method === 'POST' && s.url === blockURL).map((s) => s.body);
const notify = (notice: MergeNotice) => {
	for (const l of events.listeners) l.merge?.(notice);
};

/** A merge of two files: README.md, its block merged by the merger, and the Go file, its block open. */
const twoFiles = () => {
	host.files = [
		fileStatus(MERGED, {
			class: 'conflict',
			status: 'pending',
			counts: { settled: 1 },
			block_counts: { open: 0, merged: 1 }
		}),
		fileStatus(CONFLICTED)
	];
	host.blocks[MERGED] = [block({ decision: 'merged', by: 'merger', note: 'Kept both lines.' })];
	host.blocks[CONFLICTED] = [block()];
};

describe('the merge page (S-1028)', () => {
	let page: ReturnType<typeof mount> | null = null;
	const show = async () => {
		page = mount(Page, { target: document.body });
		await settle();
	};
	const theBlock = () => one('upgrade-block')!;
	const act = (a: string) => theBlock().querySelector<HTMLButtonElement>(`[data-action="${a}"]`)!;

	beforeEach(() => {
		api.mockReset();
		sent = [];
		events.listeners = [];
		Object.assign(host, { files: null, blocks: {}, enabled: true, refuse: null, note: '' });
		route.page.params.id = STORY;
		backend();
	});
	afterEach(() => {
		if (page) unmount(page);
		page = null;
		document.body.innerHTML = '';
	});

	it('says no merge is open and links the story’s item and review pages', async () => {
		await show();
		expect(document.title).toBe(`Merge ${STORY} · flaiover`);
		expect(text(one('merge-none'))).toContain(`No rebase merge of ${STORY} is open.`);
		expect(one<HTMLAnchorElement>('merge-story')!.getAttribute('href')).toBe(`/items/${STORY}`);
		expect(one<HTMLAnchorElement>('merge-review')!.getAttribute('href')).toBe(`/review/${STORY}`);
		expect(one('upgrade-rail')).toBeNull();
		expect(sent.map((s) => s.url)).toEqual([statusURL]);
	});

	it('links the story in the words that no merge is open, and leaves the heading’s story text', async () => {
		await show();
		const links = [
			...one('merge-none')!.querySelectorAll<HTMLAnchorElement>('[data-testid="id-link"]')
		];
		expect(links).toHaveLength(1);
		expect(links[0].textContent).toBe(STORY);
		expect(links[0].dataset.id).toBe(STORY);
		expect(links[0].getAttribute('href')).toBe(`/items/${STORY}`);
		expect(links[0].target).toBe('');
		expect(document.querySelector('h1')!.textContent).toBe(`Rebase merge of ${STORY}`);
		expect(document.querySelector('h1 a')).toBeNull();
	});

	it('leaves the words text when the address holds no story ID', async () => {
		const name = 'not-a-story';
		route.page.params.id = name;
		api.mockImplementation(async (url: string) =>
			url === `/api/merge/${name}`
				? answer(200, { story: '', merge: null, enabled: true })
				: answer(404, {})
		);
		await show();
		expect(text(one('merge-none'))).toContain(`No rebase merge of ${name} is open.`);
		expect(one('merge-none')!.querySelector('[data-testid="id-link"]')).toBeNull();
	});

	it('names the story, its round, and its commits, beside the file whose block is open', async () => {
		twoFiles();
		await show();
		const line = text(one('merge-rebase'));
		expect(line).toContain(`${STORY} (review), round 2`);
		expect(line).toContain('replaying fedcba0 onto main at 1234567');
		expect(line).toContain(`on story/${STORY}, started by flai`);
		expect(one<HTMLAnchorElement>('merge-story')!.getAttribute('href')).toBe(`/items/${STORY}`);
		// the rail names the files as a merge's, and the file whose block waits is in view
		expect(one('upgrade-rail')!.getAttribute('aria-label')).toBe(STORY_SIDES.files);
		expect(one('upgrade-rail')!.querySelectorAll('[data-upgrade-file]').length).toBe(2);
		expect(one('upgrade-file')!.dataset.path).toBe(CONFLICTED);
		expect(railFile(CONFLICTED).getAttribute('aria-current')).toBe('true');
		expect(text(one('merge-waiting'))).toBe('1 block waits for you, in 1 file.');
		// no write of the session's own: flai starts the merge and continues the rebase
		const words = [...document.querySelectorAll('button')].map((b) => text(b));
		expect(words.filter((w) => /^(Start|Accept|Finish|Abandon)/.test(w))).toEqual([]);
	});

	it('shows an open block’s base, main’s, and the story’s text and the merger’s note', async () => {
		twoFiles();
		await show();
		expect(theBlock().dataset.decision).toBe('open');
		expect(theBlock().querySelector('[data-decided]')!.textContent).toBe('Open');
		expect(theBlock().querySelector('[data-note]')!.textContent).toContain(
			'which arguments does the story need?'
		);
		const part = (v: string, p: string) =>
			text(theBlock().querySelector(`[data-version="${v}"] [data-version-${p}]`));
		expect(part('base', 'label')).toBe(STORY_SIDES.versions.base);
		expect(part('base', 'text')).toBe('func serve() {}');
		expect(part('template', 'label')).toBe(STORY_SIDES.versions.template);
		expect(part('template', 'text')).toBe('func serve(ctx context.Context) {}');
		expect(part('project', 'label')).toBe(STORY_SIDES.versions.project);
		expect(part('project', 'text')).toBe('func serve(log *slog.Logger) {}');
	});

	it('shows a settled block’s decision and who made it', async () => {
		twoFiles();
		await show();
		railFile(MERGED).click();
		await settle();
		expect(one('upgrade-file')!.dataset.path).toBe(MERGED);
		expect(theBlock().dataset.class).toBe('settled');
		expect(theBlock().querySelector('[data-decided]')!.textContent).toBe('Merged by merger');
		expect(theBlock().querySelector('[data-note]')!.textContent).toBe('Kept both lines.');
	});

	it('approves a block, showing the file and the status the answer gives', async () => {
		host.files = [fileStatus(CONFLICTED)];
		host.blocks[CONFLICTED] = [block()];
		await show();
		act('approve').click();
		await settle();
		expect(blockPosts()).toEqual([{ path: CONFLICTED, block: 1, action: 'approve' }]);
		expect(theBlock().dataset.class).toBe('settled');
		expect(theBlock().querySelector('[data-decided]')!.textContent).toBe('Approved by alex');
		expect(railFile(CONFLICTED).dataset.status).toBe('approved');
		expect(one('merge-waiting')).toBeNull();
		expect(text(one('merge-approved'))).toBe('Every file is approved; flai continues the rebase.');
		expect(reads(`/api/merge/${STORY}/file?path=${encodeURIComponent(CONFLICTED)}`)).toBe(1);
	});

	it('restores a block’s original', async () => {
		host.files = [fileStatus(CONFLICTED)];
		host.blocks[CONFLICTED] = [block()];
		await show();
		act('restore').click();
		await settle();
		expect(blockPosts()).toEqual([{ path: CONFLICTED, block: 1, action: 'restore' }]);
		expect(theBlock().querySelector('[data-decided]')!.textContent).toBe('Restored by alex');
	});

	it('sends what the operator says to the merger, with its text', async () => {
		host.files = [fileStatus(CONFLICTED)];
		host.blocks[CONFLICTED] = [block()];
		await show();
		act('say').click();
		flushSync();
		const draft = theBlock().querySelector<HTMLTextAreaElement>('[data-talk-draft]')!;
		draft.value = 'Take both arguments.';
		draft.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
		theBlock().querySelector<HTMLButtonElement>('[data-talk-send]')!.click();
		await settle();
		expect(blockPosts()).toEqual([
			{ path: CONFLICTED, block: 1, action: 'say', text: 'Take both arguments.' }
		]);
		const said = [...theBlock().querySelectorAll('[data-message-text]')].map((m) => m.textContent);
		expect(said).toEqual(['Take both arguments.']);
		expect(theBlock().dataset.decision).toBe('open');
	});

	it('disables the blocks’ writes and names the host action while the status says it is off', async () => {
		host.files = [fileStatus(CONFLICTED)];
		host.blocks[CONFLICTED] = [block()];
		host.enabled = false;
		await show();
		expect(act('restore').disabled).toBe(true);
		expect(act('approve').disabled).toBe(true);
		expect(theBlock().querySelector('[data-off] code')!.textContent).toBe('rebase-merge');
		const off = text(one('merge-off'));
		expect(off).toContain('The rebase-merge host action is off');
		expect(one<HTMLAnchorElement>('merge-features')!.getAttribute('href')).toBe(
			'/settings/features'
		);
		expect(blockPosts()).toEqual([]);
	});

	it('shows the host action off when a block write is refused with 403', async () => {
		host.files = [fileStatus(CONFLICTED)];
		host.blocks[CONFLICTED] = [block()];
		host.refuse = {
			status: 403,
			body: { error: OFF, action: 'rebase-merge', enable: ENABLE, actions: [turnOn(true)] }
		};
		await show();
		expect(one('merge-off')).toBeNull();
		act('restore').click();
		await settle();
		const off = text(one('merge-off'));
		expect(off).toContain('The rebase-merge host action is off');
		expect(refusalLabels()).toEqual(['Turn on rebase-merge']);
		expect(document.body.textContent).not.toContain('flai serve enable');
		expect(act('restore').disabled).toBe(true);
		expect(theBlock().querySelector('[data-error]')).toBeNull();
	});

	it("offers Upgrade flai, and no command, for an older flai's refusal with only the command", async () => {
		host.files = [fileStatus(CONFLICTED)];
		host.blocks[CONFLICTED] = [block()];
		host.refuse = { status: 403, body: { error: OFF, action: 'rebase-merge', enable: ENABLE } };
		await show();
		act('restore').click();
		await settle();
		expect(text(one('upgrade-need'))).toBe(
			'This flai cannot turn the rebase-merge host action on from the dashboard yet.'
		);
		expect(refusalLabels()).toEqual(['Upgrade flai']);
		expect(document.body.textContent).not.toContain('flai serve enable');
	});

	it('draws no Turn on while the settings host action is off, but that it is turned on in a shell', async () => {
		host.files = [fileStatus(CONFLICTED)];
		host.blocks[CONFLICTED] = [block()];
		host.refuse = {
			status: 403,
			body: { error: OFF, action: 'rebase-merge', enable: ENABLE, actions: [turnOn(false)] }
		};
		await show();
		act('restore').click();
		await settle();
		expect(refusalLabels()).toEqual([]);
		expect(text(one('action-shell-only'))).toContain('settings is turned on only in a shell');
		expect(document.body.textContent).not.toContain('flai serve enable');
	});

	it("shows flai's refusal of a block write in the block, word for word", async () => {
		host.files = [fileStatus(CONFLICTED)];
		host.blocks[CONFLICTED] = [block()];
		const why = `approve block 1 of ${CONFLICTED}: the block changed on disk`;
		host.refuse = { status: 400, body: { error: why } };
		await show();
		act('approve').click();
		await settle();
		expect(theBlock().querySelector('[data-error]')!.textContent).toBe(why);
		expect(one('merge-off')).toBeNull();
	});

	it("follows its own story's notices, and not another story's", async () => {
		twoFiles();
		await show();
		const fileURL = `/api/merge/${STORY}/file?path=${encodeURIComponent(CONFLICTED)}`;
		expect(reads(statusURL)).toBe(1);
		expect(reads(fileURL)).toBe(1);
		expect(events.listeners.some((l) => l.upgrade)).toBe(false);

		// another story's merge changed: nothing is read again
		notify({ story: 'S-0099', step: 'file', path: CONFLICTED });
		await settle();
		expect(reads(statusURL)).toBe(1);
		expect(reads(fileURL)).toBe(1);

		// the merger settled README.md: the status is read again, the file in view is not
		host.files![0].status = 'approved';
		notify({ story: STORY, step: 'status', path: MERGED, status: 'approved' });
		await settle();
		expect(reads(statusURL)).toBe(2);
		expect(reads(fileURL)).toBe(1);
		expect(railFile(MERGED).dataset.status).toBe('approved');

		// the merger answered on the file in view: both are read again, and the reply shown
		const reply = { author: 'merger', at: '2026-12-22T10:01:00Z', text: 'Both, then.' };
		host.blocks[CONFLICTED][0].conversation = [reply];
		notify({ story: STORY, step: 'said', path: CONFLICTED, block: 1 });
		await settle();
		expect(reads(statusURL)).toBe(3);
		expect(reads(fileURL)).toBe(2);
		const said = [...theBlock().querySelectorAll('[data-message-text]')].map((m) => m.textContent);
		expect(said).toEqual(['Both, then.']);

		// a notice naming no file reads the file in view again too
		host.note = ' // rewritten';
		notify({ story: STORY, step: 'started' });
		await settle();
		expect(reads(fileURL)).toBe(3);
		expect(text(one('upgrade-file-lines'))).toContain('package serve // rewritten');

		// the rebase went on and the merge ended: the page says none is open
		host.files = null;
		notify({ story: STORY, step: 'finished' });
		await settle();
		expect(one('upgrade-rail')).toBeNull();
		expect(one('merge-none')).not.toBeNull();
	});

	it('reads both again on a reconnection', async () => {
		twoFiles();
		await show();
		for (const l of events.listeners) l.change?.('system-flow.yaml', 'project');
		await settle();
		expect(reads(statusURL)).toBe(2);
		expect(reads(`/api/merge/${STORY}/file?path=${encodeURIComponent(CONFLICTED)}`)).toBe(2);
	});

	it('offers Upgrade flai when it is too old', async () => {
		api.mockImplementation(async (url: string) =>
			url === '/api/host'
				? answer(200, { host_enabled: true })
				: answer(501, {
						error: "This flai cannot show a story's rebase merge yet.",
						needs_flai: {
							what: "show a story's rebase merge",
							method: 'merge.status',
							release: '1.136.0'
						}
					})
		);
		await show();
		const notice = one('merge-too-old')!.querySelector('[data-upgrade-notice]');
		expect(text(notice!.querySelector('[data-testid="upgrade-need"]'))).toBe(
			"This flai cannot show a story's rebase merge yet; flai 1.136.0 or newer can."
		);
		expect(text(notice!.querySelector('[data-testid="action-button"]'))).toBe('Upgrade flai');
		expect(document.body.textContent).not.toContain('upgrade flai on the host');
		expect(one('merge-none')).toBeNull();
	});

	it('says what it cannot do in its own words when the 501 names no need', async () => {
		api.mockImplementation(async (url: string) =>
			url === '/api/host'
				? answer(200, { host_enabled: true })
				: answer(501, { error: 'flai 1.135.0 on the host is older than this dashboard' })
		);
		await show();
		expect(text(one('upgrade-need'))).toBe("This flai cannot show a story's rebase merge yet.");
	});
});
