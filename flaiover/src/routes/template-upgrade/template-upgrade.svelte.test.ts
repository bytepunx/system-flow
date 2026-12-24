// S-1020: the Template upgrade page says the template version the project is at and the
// newest, or why the newest cannot be told; with no session, Start template upgrade, disabled at
// the newest, naming the template-upgrade host action and how to turn it on when a write is
// refused with 403;
// with a session, the rail beside the file in view, the first pending file chosen; Accept, Accept
// all, Finish, and Abandon, each disabled when it has nothing to do and every one while a write
// runs, Finish naming its merge commit and Abandon asking first; flai's refusals word for word; and
// flai serve's upgrade notices reading the status, and the file in view when it is named, again.
// S-1022: each block of the file in view posts its actions to /api/upgrade/block and shows the
// file the answer gives, disabled while the host action is off, as the status says, or another
// write runs; a said notice brings the merger's reply into the block.
// S-1038: a flai too old for a template upgrade draws UpgradeNotice with Upgrade flai.
// S-1036: a 403 draws flai's refusal with Refusal, never the command: its Turn on, which reads the
// status again once it passes; Upgrade flai for an older flai's refusal with only the command; and
// that settings is turned on only in a shell while the Turn on's settings host action is off.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action, RunState } from '$lib/actions';
import type { Listener } from '$lib/events';
import type {
	SessionStatus,
	UpgradeBlock,
	UpgradeFile,
	UpgradeFileStatus,
	UpgradeFinished,
	UpgradeSession,
	UpgradeStatus
} from '$lib/upgrade';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
// what an action's button runs, so that a test decides how a Turn on ends
const run = vi.fn();
vi.mock('$lib/actions', async (actual) => ({
	...(await actual<typeof import('$lib/actions')>()),
	run: (...args: unknown[]) => run(...args)
}));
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

import Page from './+page.svelte';

const ENABLE = 'flai serve enable template-upgrade';
const OFF_MESSAGE = 'the host action "template-upgrade" is not enabled for this project.';
const OFF = `${OFF_MESSAGE} On the host, in the project, run: ${ENABLE}`;
/** The Turn on flai serves with its refusal, under the settings host action, on as enabled says. */
const turnOn = (enabled: boolean): Action => ({
	method: 'settings.action',
	params: { action: 'template-upgrade', on: true },
	label: 'Turn on template-upgrade',
	follow: { kind: 'answer' },
	host_action: 'settings',
	enabled
});
/** flai's 403 for the host action off: with its actions, or, from an older flai, without. */
const refusedOff = (actions?: Action[]) => ({
	status: 403,
	body: { error: OFF, action: 'template-upgrade', enable: ENABLE, ...(actions ? { actions } : {}) }
});

const settle = async () => {
	for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const one = <T extends HTMLElement = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
const button = (id: string) => one<HTMLButtonElement>(id)!;
/** The rail's entry for a file. */
const railFile = (path: string) =>
	one('upgrade-rail')!.querySelector<HTMLButtonElement>(`[data-upgrade-file="${path}"]`)!;
const text = (el: Element | null) => el!.textContent!.replace(/\s+/g, ' ').trim();
/** The labels of the action buttons the refusal draws. */
const refusalLabels = () =>
	[...one('upgrade-refusal')!.querySelectorAll('[data-testid="action-button"]')].map(text);
const answer = (status: number, body: unknown) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});

const session = (over: Partial<UpgradeSession> = {}): UpgradeSession => ({
	from: '1.1.80',
	to: '1.1.88',
	ref: 'v1.1.88',
	repo: 'https://github.com/bytepunx/system-flow-template',
	branch: 'template-upgrade/v1.1.88',
	worktree: '.flai-cache/upgrade/worktree',
	start_commit: 'aaaaaaa',
	applied_commit: 'bbbbbbb',
	started_by: 'alex',
	started_at: '2026-12-19T20:00:00Z',
	base_rendered: true,
	files: [],
	...over
});

const fileStatus = (path: string, over: Partial<UpgradeFileStatus> = {}): UpgradeFileStatus => ({
	path,
	class: 'merge',
	status: 'pending',
	counts: { template: 2, project: 1 },
	block_counts: { open: 0, merged: 0 },
	...over
});

const fileOf = (s: UpgradeFileStatus, note = ''): UpgradeFile => ({
	...s,
	blocks: [],
	stale: [],
	lines: [
		{ number: 1, text: `# ${s.path}${note}`, class: 'template' },
		{ number: 2, text: 'ours', class: 'project' }
	],
	...host.view[s.path]
});

// A file with one open conflict, its template line on disk.
const CONFLICTED = 'design/conventions/git.md';
const conflict = (over: Partial<UpgradeBlock> = {}): UpgradeBlock => ({
	id: 1,
	kind: 'conflict',
	after: 1,
	base: ['Branch per task.'],
	template: ['Branch per story.'],
	project: ['Branch per feature.'],
	hash: 'cafe',
	decision: 'open',
	conversation: [],
	...over
});
const conflicted = (): Partial<UpgradeFile> => ({
	lines: [
		{ number: 1, text: '# Git', class: 'template' },
		{ number: 2, text: 'Branch per story.', class: 'conflict', block: 1 }
	],
	blocks: [conflict()]
});

/** flai on the host: the status it answers, how it answers each write, and what it was asked. */
const host = {
	at: '1.1.80',
	newest: '1.1.88',
	newestWhy: '',
	files: null as UpgradeFileStatus[] | null,
	note: '',
	refuse: {} as Record<string, { status: number; body: unknown }>,
	hold: null as Promise<void> | null,
	/** Whether the template-upgrade host action is on, as GET /api/upgrade says. */
	enabled: true,
	/** What upgrade.file answers for a file beyond its two plain lines: its blocks and their lines. */
	view: {} as Record<string, Partial<UpgradeFile>>
};
type Sent = { method: string; url: string; body: Record<string, unknown> | undefined };
let sent: Sent[] = [];

/** The open session as upgrade.status answers it, from the files flai holds. */
const sessionOf = (files: UpgradeFileStatus[]): SessionStatus => {
	const pending = files.filter((f) => f.status === 'pending').length;
	const held = files.map((f) => ({
		path: f.path,
		class: f.class,
		status: f.status,
		has_base: true
	}));
	return {
		session: session({ files: held }),
		files,
		pending,
		approved: files.length - pending,
		block_counts: { open: 0, merged: 0 }
	};
};

const status = (): UpgradeStatus => ({
	at: host.at,
	newest: host.newest,
	newest_ref: host.newest ? `v${host.newest}` : '',
	newest_why: host.newestWhy || undefined,
	template: 'https://github.com/bytepunx/system-flow-template',
	session: host.files ? sessionOf(host.files) : null
});

const finished: UpgradeFinished = {
	session: session(),
	commit: 'c0ffee1234567890',
	message: 'chore: upgrade the template from v1.1.80 to v1.1.88\n\nmerged: 2',
	record: '.flai-cache/upgrade/finished/v1.1.88.json',
	added: null,
	merged: ['CLAUDE.md', 'design/conventions/git.md'],
	replaced: null,
	removed: null,
	settled: null
};

function backend() {
	api.mockImplementation(async (url: string, init: RequestInit = {}) => {
		const method = (init.method ?? 'GET').toUpperCase();
		const body = init.body ? JSON.parse(String(init.body)) : undefined;
		sent.push({ method, url, body });
		const [route, query = ''] = url.split('?');
		if (route === '/api/host') return answer(200, { host_enabled: true });
		if (route === '/api/upgrade/file') {
			const path = new URLSearchParams(query).get('path');
			const f = host.files?.find((x) => x.path === path);
			if (!f) return answer(404, { error: `no file ${path}` });
			return answer(200, fileOf(f, host.note));
		}
		if (method === 'GET') return answer(200, { ...status(), enabled: host.enabled });
		if (host.hold) await host.hold;
		if (route === '/api/upgrade/block') return blockAnswer(body);
		const refusal = host.refuse[body.action];
		if (refusal) return answer(refusal.status, refusal.body);
		switch (body.action) {
			case 'start':
				host.files = [
					fileStatus('CLAUDE.md'),
					fileStatus('design/conventions/git.md', { class: 'conflict' })
				];
				return answer(200, { action: 'start', data: session(), status: status() });
			case 'approve': {
				const paths: string[] = body.all
					? (host.files ?? []).filter((f) => f.status === 'pending').map((f) => f.path)
					: body.paths;
				for (const f of host.files ?? []) if (paths.includes(f.path)) f.status = 'approved';
				return answer(200, { action: 'approve', data: { approved: paths }, status: status() });
			}
			case 'finish':
				host.files = null;
				host.at = host.newest;
				return answer(200, { action: 'finish', data: finished, status: status() });
			case 'abandon':
				host.files = null;
				return answer(200, { action: 'abandon', data: session(), status: status() });
		}
		return answer(400, { error: 'unknown action' });
	});
}

/** upgrade.block on the host: a refusal under host.refuse.block, else the block acted on. */
function blockAnswer(body: Record<string, unknown>) {
	const refusal = host.refuse.block;
	if (refusal) return answer(refusal.status, refusal.body);
	const path = body.path as string;
	const view = host.view[path];
	const b = view?.blocks?.find((x) => x.id === body.block);
	const f = host.files?.find((x) => x.path === path);
	if (!b || !f) return answer(400, { error: `no block ${body.block} of ${path}` });
	const at = '2026-12-20T10:00:00Z';
	if (body.action === 'say') {
		b.conversation = [...b.conversation, { author: 'alex', at, text: body.text as string }];
	} else {
		b.decision = body.action === 'restore' ? 'restored' : 'approved';
		b.by = 'alex';
		f.block_counts = { open: 0, merged: 0, [b.decision]: 1 };
	}
	return answer(200, { action: body.action, data: {}, file: fileOf(f), status: status() });
}

const posts = () => sent.filter((s) => s.method === 'POST').map((s) => s.body);
const reads = (url: string) => sent.filter((s) => s.method === 'GET' && s.url === url).length;
type Notice = { to: string; step: string; path?: string; block?: number };
const notify = (notice: Notice) => {
	for (const l of events.listeners) (l as { upgrade?: (n: Notice) => void }).upgrade?.(notice);
};

describe('the Template upgrade page (S-1020)', () => {
	let page: ReturnType<typeof mount> | null = null;
	const show = async () => {
		page = mount(Page, { target: document.body });
		await settle();
	};

	beforeEach(() => {
		api.mockReset();
		run.mockReset();
		sent = [];
		events.listeners = [];
		Object.assign(host, {
			at: '1.1.80',
			newest: '1.1.88',
			newestWhy: '',
			files: null,
			note: '',
			refuse: {},
			hold: null,
			enabled: true,
			view: {}
		});
		backend();
	});
	afterEach(() => {
		if (page) unmount(page);
		page = null;
		document.body.innerHTML = '';
	});

	it('says the version at and the newest, and starts a session with one button', async () => {
		await show();
		expect(text(one('upgrade-at'))).toBe('template 1.1.80');
		expect(text(one('upgrade-newest'))).toBe('template 1.1.88');
		expect(document.title).toBe('Template upgrade · flaiover');
		expect(one('upgrade-session')).toBeNull();
		const start = button('upgrade-start');
		expect(text(start)).toBe('Start template upgrade');
		expect(start.disabled).toBe(false);

		start.click();
		await settle();
		expect(posts()).toEqual([{ action: 'start' }]);
		expect(one('upgrade-start')).toBeNull();
		expect(one('upgrade-rail')).not.toBeNull();
		expect(one('upgrade-file')!.dataset.path).toBe('CLAUDE.md');
	});

	it('disables Start at the newest, and says why the newest cannot be told', async () => {
		host.newest = '1.1.80';
		await show();
		expect(text(one('upgrade-newest'))).toBe('template 1.1.80, which the project is at');
		expect(button('upgrade-start').disabled).toBe(true);
		unmount(page!);
		page = null;

		host.newest = '';
		host.newestWhy = 'the template is a local folder, which holds only its current version';
		await show();
		expect(text(one('upgrade-newest'))).toBe(
			'cannot be told: the template is a local folder, which holds only its current version'
		);
		expect(button('upgrade-start').disabled).toBe(false);
	});

	it('names the host action and draws its Turn on, no command, when a write is refused with 403', async () => {
		host.refuse.start = refusedOff([turnOn(true)]);
		await show();
		expect(one('upgrade-off')).toBeNull();
		button('upgrade-start').click();
		await settle();
		const off = text(one('upgrade-off'));
		expect(off).toContain('The template-upgrade host action is off');
		expect(one<HTMLAnchorElement>('upgrade-features')!.getAttribute('href')).toBe(
			'/settings/features'
		);
		expect(text(one('refusal-message'))).toBe(OFF_MESSAGE);
		expect(refusalLabels()).toEqual(['Turn on template-upgrade']);
		expect(one('upgrade-error')).toBeNull();
		expect(document.body.textContent).not.toContain('flai serve enable');
		// turned on, the next press goes through and the notice goes
		delete host.refuse.start;
		button('upgrade-start').click();
		await settle();
		expect(one('upgrade-off')).toBeNull();
		expect(one('upgrade-rail')).not.toBeNull();
	});

	it('reads the status again once the refusal’s Turn on passes, and the notice goes', async () => {
		run.mockImplementation((_a: Action, f: (s: RunState) => void) => {
			f({ state: 'passed', detail: 'turned on' });
			return () => {};
		});
		host.refuse.start = refusedOff([turnOn(true)]);
		await show();
		button('upgrade-start').click();
		await settle();
		const before = reads('/api/upgrade');
		one('upgrade-refusal')!
			.querySelector<HTMLButtonElement>('[data-testid="action-button"]')!
			.click();
		await settle();
		expect(run.mock.calls[0][0]).toMatchObject({ method: 'settings.action' });
		expect(reads('/api/upgrade')).toBe(before + 1);
		expect(one('upgrade-off')).toBeNull();
	});

	it("offers Upgrade flai, and no command, for an older flai's refusal with only the command", async () => {
		host.refuse.start = refusedOff();
		await show();
		button('upgrade-start').click();
		await settle();
		expect(text(one('refusal-message'))).toBe(OFF_MESSAGE);
		expect(text(one('upgrade-need'))).toBe(
			'This flai cannot turn the template-upgrade host action on from the dashboard yet.'
		);
		expect(refusalLabels()).toEqual(['Upgrade flai']);
		expect(document.body.textContent).not.toContain('flai serve enable');
	});

	it('draws no Turn on while the settings host action is off, but that it is turned on in a shell', async () => {
		host.refuse.start = refusedOff([turnOn(false)]);
		await show();
		button('upgrade-start').click();
		await settle();
		expect(refusalLabels()).toEqual([]);
		expect(text(one('action-shell-only'))).toContain('settings is turned on only in a shell');
		expect(document.body.textContent).not.toContain('flai serve enable');
	});

	it('shows the rail beside the first pending file, and the file chosen in the rail', async () => {
		host.files = [
			fileStatus('CLAUDE.md', { status: 'approved' }),
			fileStatus('design/conventions/git.md')
		];
		await show();
		expect(one('upgrade-rail')!.querySelectorAll('[data-upgrade-file]').length).toBe(2);
		expect(one('upgrade-file')!.dataset.path).toBe('design/conventions/git.md');
		expect(railFile('design/conventions/git.md').getAttribute('aria-current')).toBe('true');

		railFile('CLAUDE.md').click();
		await settle();
		expect(one('upgrade-file')!.dataset.path).toBe('CLAUDE.md');
		expect(sent.some((s) => s.url === '/api/upgrade/file?path=CLAUDE.md')).toBe(true);
		expect(button('upgrade-accept').disabled).toBe(true);
	});

	it('accepts the file in view, then disables Accept; Accept all approves the rest', async () => {
		host.files = [fileStatus('CLAUDE.md'), fileStatus('README.md'), fileStatus('docs/a.md')];
		await show();
		const accept = button('upgrade-accept');
		expect(one('upgrade-file')!.dataset.path).toBe('CLAUDE.md');
		expect(accept.disabled).toBe(false);
		expect(button('upgrade-finish').disabled).toBe(true);

		accept.click();
		await settle();
		expect(posts()).toEqual([{ action: 'approve', paths: ['CLAUDE.md'] }]);
		expect(button('upgrade-accept').disabled).toBe(true);
		expect(one('upgrade-file-status')!.dataset.status).toBe('approved');
		expect(button('upgrade-accept-all').disabled).toBe(false);

		button('upgrade-accept-all').click();
		await settle();
		expect(posts()[1]).toEqual({ action: 'approve', all: true });
		expect(button('upgrade-accept-all').disabled).toBe(true);
		expect(button('upgrade-finish').disabled).toBe(false);
	});

	it('shows a write as busy and disables every other button while it runs', async () => {
		host.files = [fileStatus('CLAUDE.md')];
		let release = () => {};
		host.hold = new Promise<void>((r) => (release = r));
		await show();
		button('upgrade-accept-all').click();
		await settle();
		expect(text(button('upgrade-accept-all'))).toBe('Accepting all…');
		for (const id of ['upgrade-accept-all', 'upgrade-accept', 'upgrade-finish', 'upgrade-abandon'])
			expect(button(id).disabled, id).toBe(true);
		release();
		await settle();
		expect(text(button('upgrade-accept-all'))).toBe('Accept all');
		expect(button('upgrade-abandon').disabled).toBe(false);
		expect(button('upgrade-finish').disabled).toBe(false);
	});

	it('finishes once every file is approved and names the merge commit', async () => {
		host.files = [fileStatus('CLAUDE.md', { status: 'approved' })];
		await show();
		const finish = button('upgrade-finish');
		expect(finish.disabled).toBe(false);
		finish.click();
		await settle();
		expect(posts()).toEqual([{ action: 'finish' }]);
		const done = text(one('upgrade-finished'));
		expect(done).toContain('landed on main in c0ffee1');
		expect(done).toContain('chore: upgrade the template from v1.1.80 to v1.1.88');
		expect(one('upgrade-session')).toBeNull();
		expect(text(one('upgrade-at'))).toBe('template 1.1.88');
	});

	it('shows a refusal of Finish word for word', async () => {
		const pending =
			'finish the template upgrade to v1.1.88: 1 file changed on disk since its approval: CLAUDE.md; approve it again';
		host.files = [fileStatus('CLAUDE.md', { status: 'approved' })];
		host.refuse.finish = { status: 400, body: { error: pending } };
		await show();
		button('upgrade-finish').click();
		await settle();
		expect(text(one('upgrade-error'))).toBe(pending);
		expect(one('upgrade-finished')).toBeNull();
		expect(one('upgrade-session')).not.toBeNull();
	});

	it('abandons only after a confirmation', async () => {
		host.files = [fileStatus('CLAUDE.md')];
		await show();
		button('upgrade-abandon').click();
		await settle();
		expect(one('upgrade-abandon-confirm')).not.toBeNull();
		expect(button('upgrade-abandon').disabled).toBe(true);
		expect(posts()).toEqual([]);

		button('upgrade-abandon-keep').click();
		await settle();
		expect(one('upgrade-abandon-confirm')).toBeNull();
		expect(posts()).toEqual([]);

		button('upgrade-abandon').click();
		await settle();
		button('upgrade-abandon-yes').click();
		await settle();
		expect(posts()).toEqual([{ action: 'abandon' }]);
		expect(one('upgrade-abandon-confirm')).toBeNull();
		expect(text(one('upgrade-abandoned'))).toContain('was abandoned; main is as it was');
		expect(one('upgrade-start')).not.toBeNull();
	});

	it("follows flai serve's notices: the status, and the file in view when named", async () => {
		host.files = [fileStatus('CLAUDE.md'), fileStatus('README.md')];
		await show();
		const file = '/api/upgrade/file?path=CLAUDE.md';
		expect(reads('/api/upgrade')).toBe(1);
		expect(reads(file)).toBe(1);

		// the merger wrote another file: the status is read again, the file in view is not
		host.files[1] = fileStatus('README.md', { counts: { template: 2, settled: 3 } });
		notify({ to: '1.1.88', step: 'file', path: 'README.md' });
		await settle();
		expect(reads('/api/upgrade')).toBe(2);
		expect(reads(file)).toBe(1);
		expect(railFile('README.md').querySelector('[data-class="settled"]')).not.toBeNull();

		// the file in view changed: both are read again, and the new lines shown
		host.note = ' (merged)';
		notify({ to: '1.1.88', step: 'file', path: 'CLAUDE.md' });
		await settle();
		expect(reads('/api/upgrade')).toBe(3);
		expect(reads(file)).toBe(2);
		expect(text(one('upgrade-file-lines'))).toContain('# CLAUDE.md (merged)');

		// a notice naming no file reads the file in view again too
		notify({ to: '1.1.88', step: 'started' });
		await settle();
		expect(reads('/api/upgrade')).toBe(4);
		expect(reads(file)).toBe(3);

		// the session ended elsewhere: the page goes back to Start
		host.files = null;
		notify({ to: '1.1.88', step: 'abandoned' });
		await settle();
		expect(one('upgrade-session')).toBeNull();
		expect(one('upgrade-start')).not.toBeNull();
	});

	describe('the blocks of the file in view (S-1022)', () => {
		const block = () => one('upgrade-block')!;
		const act = (a: string) => block().querySelector<HTMLButtonElement>(`[data-action="${a}"]`)!;
		const blockPosts = () =>
			sent.filter((s) => s.method === 'POST' && s.url === '/api/upgrade/block').map((s) => s.body);
		const conflictedSession = () => {
			host.files = [
				fileStatus(CONFLICTED, {
					class: 'conflict',
					counts: { template: 1, conflict: 1 },
					block_counts: { open: 1, merged: 0 }
				})
			];
			host.view[CONFLICTED] = conflicted();
		};

		it('posts a block’s action with the file and the block, and shows the file it answers', async () => {
			conflictedSession();
			await show();
			expect(block().dataset.class).toBe('conflict');
			expect(act('restore').disabled).toBe(false);
			act('approve').click();
			await settle();
			expect(blockPosts()).toEqual([{ path: CONFLICTED, block: 1, action: 'approve' }]);
			// the answer's file is shown at once: the block gold, its line on disk gold too
			expect(block().dataset.class).toBe('settled');
			expect(block().querySelector('[data-decided]')!.textContent).toBe('Approved by alex');
			const line = one('upgrade-file-lines')!.querySelector<HTMLElement>('[data-block="1"]')!;
			expect(line.dataset.lineClass).toBe('settled');
			// and the answer's status: the rail says the file's blocks are all settled
			expect(railFile(CONFLICTED).querySelector('[data-all-settled]')).not.toBeNull();
			expect(reads(`/api/upgrade/file?path=${encodeURIComponent(CONFLICTED)}`)).toBe(1);
		});

		it('sends what the operator says to the merger, with its text', async () => {
			conflictedSession();
			await show();
			act('say').click();
			flushSync();
			const draft = block().querySelector<HTMLTextAreaElement>('[data-talk-draft]')!;
			draft.value = 'Why per story?';
			draft.dispatchEvent(new Event('input', { bubbles: true }));
			flushSync();
			block().querySelector<HTMLButtonElement>('[data-talk-send]')!.click();
			await settle();
			expect(blockPosts()).toEqual([
				{ path: CONFLICTED, block: 1, action: 'say', text: 'Why per story?' }
			]);
			const said = [...block().querySelectorAll('[data-message-text]')].map((m) => m.textContent);
			expect(said).toEqual(['Why per story?']);
		});

		it("brings the merger's reply into the block when a said notice names the file", async () => {
			conflictedSession();
			await show();
			const reread = `/api/upgrade/file?path=${encodeURIComponent(CONFLICTED)}`;
			expect(reads(reread)).toBe(1);
			const reply = { author: 'merger', at: '2026-12-20T10:01:00Z', text: 'The template asks it.' };
			host.view[CONFLICTED].blocks![0].conversation = [reply];
			notify({ to: '1.1.88', step: 'said', path: CONFLICTED, block: 1 });
			await settle();
			expect(reads(reread)).toBe(2);
			const said = [...block().querySelectorAll('[data-message-text]')].map((m) => m.textContent);
			expect(said).toEqual(['The template asks it.']);
			expect(block().querySelector<HTMLElement>('[data-talk]')!.hidden).toBe(false);

			// the merger rewrote the block and settled it: the file read again shows its new lines
			host.view[CONFLICTED] = {
				lines: [
					{ number: 1, text: '# Git', class: 'template' },
					{ number: 2, text: 'Branch per story or feature.', class: 'project' }
				],
				blocks: [conflict({ decision: 'merged', by: 'merger', conversation: [reply] })]
			};
			notify({ to: '1.1.88', step: 'file', path: CONFLICTED });
			await settle();
			expect(text(one('upgrade-file-lines'))).toContain('Branch per story or feature.');
			expect(block().dataset.class).toBe('settled');
		});

		it('disables the blocks’ writes, naming the action, while the status says it is off', async () => {
			conflictedSession();
			host.enabled = false;
			await show();
			expect(act('restore').disabled).toBe(true);
			expect(act('approve').disabled).toBe(true);
			expect(block().querySelector('[data-off] code')!.textContent).toBe('template-upgrade');
			expect(blockPosts()).toEqual([]);
		});

		it('shows the host action off when a block write is refused with 403', async () => {
			conflictedSession();
			host.refuse.block = refusedOff([turnOn(true)]);
			await show();
			act('restore').click();
			await settle();
			expect(text(one('upgrade-off'))).toContain('The template-upgrade host action is off');
			expect(refusalLabels()).toEqual(['Turn on template-upgrade']);
			expect(document.body.textContent).not.toContain('flai serve enable');
			expect(act('restore').disabled).toBe(true);
			expect(block().querySelector('[data-off]')).not.toBeNull();
			expect(block().querySelector('[data-error]')).toBeNull();
		});

		it("shows flai's refusal of a block write in the block, word for word", async () => {
			conflictedSession();
			const why = 'restore block 1 of design/conventions/git.md: the block changed on disk';
			host.refuse.block = { status: 400, body: { error: why } };
			await show();
			act('restore').click();
			await settle();
			expect(block().querySelector('[data-error]')!.textContent).toBe(why);
			expect(one('upgrade-error')).toBeNull();
			expect(act('restore').disabled).toBe(false);
		});

		it('disables the page’s buttons while a block write runs, and the blocks’ while a page write does', async () => {
			conflictedSession();
			let release = () => {};
			host.hold = new Promise<void>((r) => (release = r));
			await show();
			act('restore').click();
			await settle();
			expect(act('restore').textContent!.trim()).toBe('Restoring…');
			for (const id of ['upgrade-accept-all', 'upgrade-accept', 'upgrade-abandon'])
				expect(button(id).disabled, id).toBe(true);
			release();
			await settle();
			expect(button('upgrade-accept').disabled).toBe(false);

			host.hold = new Promise<void>((r) => (release = r));
			button('upgrade-accept').click();
			await settle();
			expect(act('restore').disabled).toBe(true);
			expect(act('approve').disabled).toBe(true);
			release();
			await settle();
			expect(act('restore').disabled).toBe(false);
		});
	});

	it('offers Upgrade flai when it is too old', async () => {
		api.mockImplementation(async (url: string) =>
			url === '/api/host'
				? answer(200, { host_enabled: true })
				: answer(501, {
						error: 'This flai cannot run a template upgrade yet.',
						needs_flai: {
							what: 'run a template upgrade',
							method: 'upgrade.status',
							release: '1.134.0'
						}
					})
		);
		await show();
		const notice = one('upgrade-too-old')!.querySelector('[data-upgrade-notice]');
		expect(text(notice!.querySelector('[data-testid="upgrade-need"]'))).toBe(
			'This flai cannot run a template upgrade yet; flai 1.134.0 or newer can.'
		);
		expect(text(notice!.querySelector('[data-testid="action-button"]'))).toBe('Upgrade flai');
		expect(document.body.textContent).not.toContain('upgrade flai on the host');
		expect(one('upgrade-start')).toBeNull();
	});

	it('draws the host action gate in place of Upgrade flai while host is off', async () => {
		api.mockImplementation(async (url: string) => {
			if (url === '/api/host') return answer(200, { host_enabled: false });
			if (url === '/api/settings') return answer(200, { here: false });
			return answer(501, { error: 'flai 1.133.0 on the host is older than this dashboard' });
		});
		await show();
		expect(text(one('upgrade-need'))).toBe('This flai cannot run a template upgrade yet.');
		expect(one('action-off')).not.toBeNull();
		expect(text(one('action-settings-off'))).toContain('flai serve enable settings');
	});
});
