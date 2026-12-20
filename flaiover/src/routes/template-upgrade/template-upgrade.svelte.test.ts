// S-1020: the Template upgrade page says the template version the project is at and the
// newest, or why the newest cannot be told; with no session, Start template upgrade, disabled at
// the newest, naming the template-upgrade host action and how to turn it on when a write is
// refused with 403;
// with a session, the rail beside the file in view, the first pending file chosen; Accept, Accept
// all, Finish, and Abandon, each disabled when it has nothing to do and every one while a write
// runs, Finish naming its merge commit and Abandon asking first; flai's refusals word for word; and
// flai serve's upgrade notices reading the status, and the file in view when it is named, again.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Listener } from '$lib/events';
import type {
	SessionStatus,
	UpgradeFile,
	UpgradeFileStatus,
	UpgradeFinished,
	UpgradeSession,
	UpgradeStatus
} from '$lib/upgrade';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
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
const OFF = `the host action "template-upgrade" is not enabled for this project: ${ENABLE}`;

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
	]
});

/** flai on the host: the status it answers, how it answers each write, and what it was asked. */
const host = {
	at: '1.1.80',
	newest: '1.1.88',
	newestWhy: '',
	files: null as UpgradeFileStatus[] | null,
	note: '',
	refuse: {} as Record<string, { status: number; body: unknown }>,
	hold: null as Promise<void> | null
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
		if (route === '/api/upgrade/file') {
			const path = new URLSearchParams(query).get('path');
			const f = host.files?.find((x) => x.path === path);
			if (!f) return answer(404, { error: `no file ${path}` });
			return answer(200, fileOf(f, host.note));
		}
		if (method === 'GET') return answer(200, status());
		if (host.hold) await host.hold;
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

const posts = () => sent.filter((s) => s.method === 'POST').map((s) => s.body);
const reads = (url: string) => sent.filter((s) => s.method === 'GET' && s.url === url).length;
type Notice = { to: string; step: string; path?: string };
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
		sent = [];
		events.listeners = [];
		Object.assign(host, {
			at: '1.1.80',
			newest: '1.1.88',
			newestWhy: '',
			files: null,
			note: '',
			refuse: {},
			hold: null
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

	it('names the host action and how to turn it on when a write is refused with 403', async () => {
		host.refuse.start = {
			status: 403,
			body: { error: OFF, action: 'template-upgrade', enable: ENABLE }
		};
		await show();
		expect(one('upgrade-off')).toBeNull();
		button('upgrade-start').click();
		await settle();
		const off = text(one('upgrade-off'));
		expect(off).toContain('The template-upgrade host action is off');
		expect(off).toContain(`Or on the host, in the project, run ${ENABLE}.`);
		expect(one<HTMLAnchorElement>('upgrade-features')!.getAttribute('href')).toBe(
			'/settings/features'
		);
		expect(text(one('upgrade-error'))).toBe(OFF);
		// turned on, the next press goes through and the notice goes
		delete host.refuse.start;
		button('upgrade-start').click();
		await settle();
		expect(one('upgrade-off')).toBeNull();
		expect(one('upgrade-rail')).not.toBeNull();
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

	it('says to upgrade flai on the host when it is too old', async () => {
		api.mockImplementation(async () =>
			answer(501, { error: 'flai 1.133.0 on the host is older than this dashboard' })
		);
		await show();
		expect(text(one('upgrade-too-old'))).toContain('upgrade flai on the host');
		expect(one('upgrade-start')).toBeNull();
	});
});
