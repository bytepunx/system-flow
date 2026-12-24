import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import HostCleanup from './HostCleanup.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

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
	project: 'harbour',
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

const q = (testid: string) => document.querySelector(`[data-testid="${testid}"]`);
const text = (el: Element | null) => el!.textContent!.replace(/\s+/g, ' ').trim();
const click = (testid: string) => (q(testid) as HTMLButtonElement).click();

describe('HostCleanup (ADR-0393 item 6)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});

	async function show(first: ReturnType<typeof answer>) {
		api.mockResolvedValueOnce(first);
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
		expect(api).toHaveBeenCalledTimes(1);
		expect(text(q('host-cleanup-confirm'))).toContain('Remove these 3 items?');

		api.mockResolvedValueOnce(
			answer({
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
			})
		);
		api.mockResolvedValueOnce(list({ items: [agent], size: agent.size }));
		click('host-cleanup-confirm-yes');
		await settle();

		expect(api).toHaveBeenNthCalledWith(2, '/api/prune', { method: 'POST' });
		expect(api).toHaveBeenNthCalledWith(3, '/api/prune');
		expect(text(q('host-cleanup-report'))).toContain('Removed 2 of 3 items; 1 not removed.');
		const removed = text(q('host-cleanup-removed'));
		expect(removed).toContain('0123456789ab ghcr.io/bytepunx/flaiover:0.22.6 removed');
		expect(removed).toContain('/home/op/.flai/agents/harbour/S-0042 (S-0042, done) removed');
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
		expect(api).toHaveBeenCalledTimes(1);
	});

	it('shows flai’s refusal in its words when the removal fails', async () => {
		await show(list());
		click('host-cleanup-remove');
		flushSync();
		api.mockResolvedValueOnce(answer({ error: refusal }, false));
		click('host-cleanup-confirm-yes');
		await settle();
		expect(text(q('host-cleanup-failed'))).toBe(refusal);
		expect(q('host-cleanup-report')).toBeNull();
	});

	it('lists but offers no Remove while the host action is off, and offers its Turn on', async () => {
		api.mockImplementation(async (url: string) =>
			url === '/api/settings' ? answer({ here: true }) : answer({}, false)
		);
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

	it('shows a failure to list in flai’s words', async () => {
		await show(answer({ error: 'unknown method host.prune_list' }, false));
		expect(text(q('host-cleanup-unreachable'))).toBe('unknown method host.prune_list');
	});
});
