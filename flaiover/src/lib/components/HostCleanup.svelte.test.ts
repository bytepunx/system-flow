import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import HostCleanup from './HostCleanup.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params?: Record<string, string>) =>
		params ? route.replace(/\[(\w+)\]/g, (_, k: string) => params[k]) : route
}));

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const answer = (body: unknown, ok = true) => ({
	ok,
	statusText: 'Error',
	json: async () => body
});

const flaiover = {
	kind: 'flaiover-image',
	id: 'sha256:0123456789abcdef0123456789abcdef',
	names: ['ghcr.io/bytepunx/flaiover:0.22.6'],
	size: 310_400_000
};
const agent = { kind: 'agent-image', id: 'sha256:fedcba9876543210fedcba98', size: 1_234_000_000 };
const folder = {
	kind: 'cache-folder',
	path: '/home/op/.flai/agents/harbour/S-0042',
	project: '/home/op/git/harbour',
	story: 'S-0042',
	story_status: 'done',
	size: 52_300
};
const list = (over: Record<string, unknown> = {}) =>
	answer({
		dry_run: true,
		items: [flaiover, agent, folder],
		size: 1_544_452_300,
		removed: 0,
		failed: 0,
		host_enabled: true,
		...over
	});
const refusal =
	'the host action "host" is not enabled for harbour. On the host, in the project, run: flai serve enable host';

// S-1054: what GET /api/settings answers, the served projects by their keys and roots
const served = answer({
	here: true,
	host: {
		projects: {
			running: true,
			served: [
				{ key: 'harbour', name: 'harbour', root: '/home/op/git/harbour', settings: true },
				{ key: 'quay-7f3a', name: 'quay', root: '/home/op/git/quay/', settings: true }
			],
			unserved: []
		}
	}
});

const q = (testid: string) => document.querySelector(`[data-testid="${testid}"]`);
const text = (el: Element | null) => el!.textContent!.replace(/\s+/g, ' ').trim();
const click = (testid: string) => (q(testid) as HTMLButtonElement).click();
// the story links in an element, each as its text and its href
const idLinks = (el: Element | null) =>
	[...el!.querySelectorAll<HTMLAnchorElement>('[data-testid="id-link"]')].map((a) => [
		a.textContent,
		a.getAttribute('href')
	]);
// the calls to /api/prune, each with its init
const prunes = () => api.mock.calls.filter(([url]) => url === '/api/prune');

describe('HostCleanup (ADR-0393 item 6)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
		removal = undefined;
		settings = served;
	});

	// GET /api/prune answers each of lists in turn, keeping the last; POST /api/prune answers
	// removal; GET /api/settings answers settings
	let lists: ReturnType<typeof answer>[] = [];
	let removal: ReturnType<typeof answer> | undefined;
	let settings: ReturnType<typeof answer> | Error = served;

	async function show(first: ReturnType<typeof answer>) {
		lists = [first];
		api.mockImplementation(async (url: string, init?: RequestInit) => {
			if (url === '/api/settings') {
				if (settings instanceof Error) throw settings;
				return settings;
			}
			if (url === '/api/prune' && init?.method === 'POST') return removal!;
			if (url === '/api/prune') return lists.length > 1 ? lists.shift()! : lists[0];
			return answer({}, false);
		});
		c = mount(HostCleanup, { target: document.body });
		flushSync();
		await settle();
	}

	it('lists the items of each kind with what each is, its size in decimal units, and the total', async () => {
		await show(list());
		expect(api).toHaveBeenCalledWith('/api/prune');
		expect(text(q('host-cleanup-flaiover-image'))).toBe(
			'0123456789ab ghcr.io/bytepunx/flaiover:0.22.6 310.4 MB'
		);
		expect(text(q('host-cleanup-agent-image'))).toBe('fedcba987654 untagged 1.2 GB');
		expect(text(q('host-cleanup-cache-folder'))).toBe(
			'/home/op/.flai/agents/harbour/S-0042 S-0042, done 52.3 kB'
		);
		// S-1054: the folder's story links its item page in the folder's project, by its key
		expect(idLinks(q('host-cleanup-cache-folder'))).toEqual([
			['S-0042', '/items/S-0042?project=harbour']
		]);
		expect(api).toHaveBeenCalledWith('/api/settings');
		const labels = [...document.querySelectorAll('h3')].map((h) => h.textContent);
		expect(labels).toEqual(['Flaiover images', 'Agent images', 'Agent cache folders']);
		expect(text(q('host-cleanup-total'))).toBe('3 items, 1.5 GB in all.');
		expect(q('host-cleanup-remove')).not.toBeNull();
		expect(q('host-cleanup-off')).toBeNull();
	});

	it('says nothing is left over when the list is empty, and offers no Remove', async () => {
		await show(list({ items: [], size: 0 }));
		expect(text(q('host-cleanup-empty'))).toBe('Nothing is left over to remove.');
		expect(q('host-cleanup-remove')).toBeNull();
		expect(q('host-cleanup-total')).toBeNull();
	});

	it('says why nothing is listed when no flai is connected', async () => {
		const none = { items: [], size: 0, host_enabled: false, reason: 'no host flai is connected' };
		await show(list(none));
		expect(text(q('host-cleanup-none'))).toContain('no host flai is connected');
		expect(q('host-cleanup-empty')).toBeNull();
	});

	it('asks once, then removes, shows what went and why an item did not, and lists again', async () => {
		await show(list());
		click('host-cleanup-remove');
		flushSync();
		expect(prunes()).toHaveLength(1);
		expect(text(q('host-cleanup-confirm'))).toContain('Remove these 3 items?');

		removal = answer({
			dry_run: false,
			items: [
				{ ...flaiover, removed: true },
				{ ...agent, removed: false, error: 'image is being used by running container 4f2c' },
				{ ...folder, removed: true }
			],
			size: 1_544_452_300,
			removed: 2,
			failed: 1,
			log: []
		});
		lists = [list({ items: [agent], size: agent.size })];
		click('host-cleanup-confirm-yes');
		await settle();

		expect(prunes().slice(1)).toEqual([['/api/prune', { method: 'POST' }], ['/api/prune']]);
		expect(text(q('host-cleanup-report'))).toContain('Removed 2 of 3 items; 1 not removed.');
		const removed = text(q('host-cleanup-removed'));
		expect(removed).toContain('0123456789ab ghcr.io/bytepunx/flaiover:0.22.6 removed');
		expect(removed).toContain('/home/op/.flai/agents/harbour/S-0042 (S-0042, done) removed');
		expect(idLinks(q('host-cleanup-removed'))).toEqual([
			['S-0042', '/items/S-0042?project=harbour']
		]);
		expect(text(q('host-cleanup-kept'))).toBe(
			'fedcba987654 untagged not removed: image is being used by running container 4f2c'
		);
		expect(q('host-cleanup-confirm')).toBeNull();
		expect(document.querySelectorAll('[data-testid="host-cleanup-item"]')).toHaveLength(1);
		expect(text(q('host-cleanup-total'))).toBe('1 item, 1.2 GB in all.');
	});

	it('cancels without removing anything', async () => {
		await show(list());
		click('host-cleanup-remove');
		flushSync();
		const buttons = [...q('host-cleanup-confirm')!.querySelectorAll('button')];
		buttons.find((b) => b.textContent === 'Cancel')!.click();
		flushSync();
		expect(q('host-cleanup-confirm')).toBeNull();
		expect(prunes()).toHaveLength(1);
	});

	it('shows flai’s refusal in its words when the removal fails', async () => {
		await show(list());
		click('host-cleanup-remove');
		flushSync();
		removal = answer({ error: refusal }, false);
		click('host-cleanup-confirm-yes');
		await settle();
		expect(text(q('host-cleanup-failed'))).toBe(refusal);
		expect(q('host-cleanup-report')).toBeNull();
	});

	it('lists but offers no Remove while the host action is off, and offers its Turn on', async () => {
		settings = answer({ here: true });
		await show(list({ host_enabled: false }));
		expect(document.querySelectorAll('[data-testid="host-cleanup-item"]')).toHaveLength(3);
		expect(q('host-cleanup-remove')).toBeNull();
		expect(text(q('host-cleanup-off'))).toContain(
			'The host host action is off for this project. Turning it on lets this page remove them.'
		);
		expect(text(q('host-cleanup-off'))).not.toContain('flai serve enable');
		const turnOn = q('host-cleanup-off')!.querySelector('[data-testid="action-button"]');
		expect(turnOn?.textContent).toContain('Turn on host');
	});

	// S-1054: a folder of another project links in that project; a gone story, a project whose key is
	// not known, and a failed settings read leave the story as text
	const quay = {
		...folder,
		path: '/home/op/.flai/agents/quay/S-0117',
		project: '/home/op/git/quay',
		story: 'S-0117',
		story_status: 'cancelled'
	};
	const gone = {
		...quay,
		path: '/home/op/.flai/agents/quay/S-0118',
		story: 'S-0118',
		story_status: 'gone'
	};
	const stranger = {
		...folder,
		path: '/home/op/.flai/agents/dock/S-0200',
		project: '/home/op/git/dock',
		story: 'S-0200'
	};

	it("links a folder's story in the project the folder belongs to, by that project's key", async () => {
		await show(list({ items: [folder, quay] }));
		expect(idLinks(q('host-cleanup-cache-folder'))).toEqual([
			['S-0042', '/items/S-0042?project=harbour'],
			['S-0117', '/items/S-0117?project=quay-7f3a']
		]);
	});

	it('leaves the story as text when it is gone, or its project is not known', async () => {
		await show(list({ items: [gone, stranger] }));
		const items = [...document.querySelectorAll('[data-testid="host-cleanup-item"]')];
		expect(items.map(text)).toEqual([
			'/home/op/.flai/agents/quay/S-0118 S-0118, gone 52.3 kB',
			'/home/op/.flai/agents/dock/S-0200 S-0200, done 52.3 kB'
		]);
		expect(idLinks(q('host-cleanup-cache-folder'))).toEqual([]);

		click('host-cleanup-remove');
		flushSync();
		removal = answer({
			dry_run: false,
			items: [
				{ ...gone, removed: true },
				{ ...stranger, removed: false, error: 'permission denied' }
			],
			size: 104_600,
			removed: 1,
			failed: 1,
			log: []
		});
		lists = [list({ items: [] })];
		click('host-cleanup-confirm-yes');
		await settle();
		expect(text(q('host-cleanup-removed'))).toBe(
			'/home/op/.flai/agents/quay/S-0118 (S-0118, gone) removed'
		);
		expect(text(q('host-cleanup-kept'))).toBe(
			'/home/op/.flai/agents/dock/S-0200 (S-0200, done) not removed: permission denied'
		);
		expect(idLinks(q('host-cleanup-report'))).toEqual([]);
	});

	it("links a folder kept by the removal in its project, in the report's not-removed list", async () => {
		await show(list({ items: [quay] }));
		click('host-cleanup-remove');
		flushSync();
		removal = answer({
			dry_run: false,
			items: [{ ...quay, removed: false, error: 'device or resource busy' }],
			size: 52_300,
			removed: 0,
			failed: 1,
			log: []
		});
		click('host-cleanup-confirm-yes');
		await settle();
		expect(idLinks(q('host-cleanup-kept'))).toEqual([
			['S-0117', '/items/S-0117?project=quay-7f3a']
		]);
	});

	it('reads no settings while no listed folder has a story to link', async () => {
		await show(list({ items: [flaiover, agent, gone] }));
		expect(document.querySelectorAll('[data-testid="host-cleanup-item"]')).toHaveLength(3);
		expect(api).not.toHaveBeenCalledWith('/api/settings');
		unmount(c!);
		document.body.innerHTML = '';
		await show(list({ items: [], size: 0 }));
		expect(api).not.toHaveBeenCalledWith('/api/settings');
	});

	it('lists as before, each story as text, when the settings cannot be read', async () => {
		settings = answer({ error: 'no flai' }, false);
		await show(list());
		expect(text(q('host-cleanup-cache-folder'))).toBe(
			'/home/op/.flai/agents/harbour/S-0042 S-0042, done 52.3 kB'
		);
		expect(idLinks(q('host-cleanup-cache-folder'))).toEqual([]);
		unmount(c!);
		document.body.innerHTML = '';
		settings = new Error('network down');
		await show(list());
		expect(document.querySelectorAll('[data-testid="host-cleanup-item"]')).toHaveLength(3);
		expect(text(q('host-cleanup-cache-folder'))).toBe(
			'/home/op/.flai/agents/harbour/S-0042 S-0042, done 52.3 kB'
		);
		expect(idLinks(q('host-cleanup-cache-folder'))).toEqual([]);
	});

	it('shows a failure to list in flai’s words', async () => {
		await show(answer({ error: 'unknown method host.prune_list' }, false));
		expect(text(q('host-cleanup-unreachable'))).toBe('unknown method host.prune_list');
	});
});
