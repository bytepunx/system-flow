// S-0087: the accepted, unreleased work and its Publish; S-1052: each item it names, and each
// artifact ID in why an item is left out and in a refused publish, a link.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action } from '$lib/actions';
import PublishBanner from './PublishBanner.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const answer = (body: unknown) => ({ ok: true, json: async () => body });
const plans = [
	{
		component: { name: 'cli' },
		level: 'minor',
		from: '1.0.0',
		to: '1.1.0',
		items: [
			{ id: 'S-0101', title: 'Fix one', level: 'patch' },
			{ id: 'S-0102', title: 'Add a thing', level: 'minor' }
		]
	}
];
/** Take the remote's commits, as flai serves it with the preview. */
const TAKE: Action = {
	method: 'main.update',
	params: {},
	label: "Take the remote's commits",
	follow: { kind: 'run' },
	confirm: "Take the remote's commits and release tags into main?",
	host_action: 'push',
	enabled: true
};
const buttons = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent!.trim());
const pending = () => document.querySelector<HTMLElement>('[data-testid="publish-pending"]');
const behind = () => document.querySelector<HTMLElement>('[data-testid="publish-behind"]');
// The IDs linked under an element, in order, with where each leads.
const linked = (e: Element) =>
	[...e.querySelectorAll<HTMLAnchorElement>('a[data-testid="id-link"]')].map(
		(a) => `${a.dataset.id} ${a.getAttribute('href')}`
	);

describe('PublishBanner', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});

	it('shows nothing when nothing is pending', () => {
		c = mount(PublishBanner, { target: document.body, props: { plans: [], enabled: true } });
		flushSync();
		expect(document.body.textContent!.trim()).toBe('');
	});

	it('shows every pending component, its bump, and the story IDs it bundles, with no button when the action is off', () => {
		c = mount(PublishBanner, { target: document.body, props: { plans, enabled: false } });
		flushSync();
		const text = pending()!.textContent!.replace(/\s+/g, ' ');
		expect(text).toContain('cli');
		expect(text).toContain('1.0.0 → 1.1.0 (minor)');
		expect(text).toContain('S-0101, S-0102');
		expect(linked(pending()!)).toEqual(['S-0101 /items/S-0101', 'S-0102 /items/S-0102']);
		expect(document.querySelectorAll('button')).toHaveLength(0);
		expect(text).toContain('Publishing from the board is off');
		expect(text).not.toContain('flai serve enable push');
		expect(behind()).toBeNull();
	});

	it('names the push host action that is off with its Turn on, and has the board read again once it passes', async () => {
		api.mockImplementation(async (url: string) =>
			url === '/api/settings' ? answer({ here: true }) : answer({ ok: true })
		);
		const onpublished = vi.fn();
		c = mount(PublishBanner, {
			target: document.body,
			props: { plans, enabled: false, onpublished }
		});
		await settle();
		const off = document.querySelector<HTMLElement>('[data-testid="publish-off"]')!;
		expect(off.querySelector('code')?.textContent).toBe('push');
		expect(off.textContent).not.toContain('flai serve enable');
		const turnOn = off.querySelector<HTMLButtonElement>('[data-testid="action-button"]')!;
		expect(turnOn.textContent).toContain('Turn on push');
		expect(document.querySelector('[data-testid="publish-now"]')).toBeNull();
		turnOn.click();
		await settle();
		expect(onpublished).toHaveBeenCalledOnce();
	});

	it('offers a Publish button when the action is enabled, and reports success', async () => {
		let release: (v: unknown) => void = () => {};
		api.mockImplementation(() => new Promise((r) => (release = r)));
		const onpublished = vi.fn();
		c = mount(PublishBanner, {
			target: document.body,
			props: { plans, enabled: true, onpublished }
		});
		flushSync();
		const button = document.querySelector<HTMLButtonElement>('[data-testid="publish-now"]')!;
		expect(button.textContent).toContain('Publish');
		button.click();
		await settle();
		expect(api).toHaveBeenCalledWith('/api/publish', { method: 'POST' });
		expect(button.disabled).toBe(true);
		expect(button.textContent).toContain('Publishing…');
		release(answer({ pushed: true, tags: ['cli/v1.1.0'], published: [] }));
		await settle();
		expect(onpublished).toHaveBeenCalledOnce();
		const done = document.querySelector('[data-testid="published"]')!.textContent!;
		expect(done).toContain('Published cli/v1.1.0, pushed.');
		// S-0151: the result is dismissed by its X, and the plan stays
		document.querySelector<HTMLButtonElement>('[data-testid="dismiss"]')!.click();
		flushSync();
		expect(document.querySelector('[data-testid="published"]')).toBeNull();
		expect(pending()).not.toBeNull();
	});

	it('shows why a publish was refused and keeps the pending plan visible', async () => {
		api.mockResolvedValue({
			ok: false,
			statusText: 'Conflict',
			json: async () => ({ error: 'main and origin/main have diverged: fetch and merge first' })
		});
		c = mount(PublishBanner, { target: document.body, props: { plans, enabled: true } });
		flushSync();
		document.querySelector<HTMLButtonElement>('[data-testid="publish-now"]')!.click();
		await settle();
		const refused = document.querySelector('[data-testid="publish-refused"]')!.textContent!;
		expect(refused).toContain('Not published:');
		expect(refused).toContain('have diverged');
		expect(linked(document.querySelector('[data-testid="publish-refused"]')!)).toEqual([]);
		expect(pending()).not.toBeNull();
	});

	it('links the IDs in flai’s refusal of a publish', async () => {
		api.mockResolvedValue({
			ok: false,
			statusText: 'Conflict',
			json: async () => ({ error: 'S-0102 is not accepted yet; see TH-0042' })
		});
		c = mount(PublishBanner, { target: document.body, props: { plans, enabled: true } });
		flushSync();
		document.querySelector<HTMLButtonElement>('[data-testid="publish-now"]')!.click();
		await settle();
		const refused = document.querySelector<HTMLElement>('[data-testid="publish-refused"]')!;
		expect(refused.textContent!.replace(/\s+/g, ' ').trim()).toBe(
			'Not published: S-0102 is not accepted yet; see TH-0042'
		);
		expect(linked(refused)).toEqual(['S-0102 /items/S-0102', 'TH-0042 /threads?thread=TH-0042']);
	});
	// S-0174: a clone missing release tags its remote has is told so, with no plan and no button.
	it('says which release tags the clone is missing, and asks an older flai to be upgraded', () => {
		const remote = {
			remote: 'origin',
			behind: [
				{ component: 'flai', local: 'flai/v1.18.0', remote: 'flai/v1.26.3' },
				{ component: 'flaiover', remote: 'flaiover/v0.32.1' }
			],
			fix: 'git fetch --tags origin',
			message: 'missing'
		};
		c = mount(PublishBanner, {
			target: document.body,
			props: { plans: [], enabled: true, remote }
		});
		flushSync();
		const text = behind()!.textContent!.replace(/\s+/g, ' ');
		expect(text).toContain('This clone is behind origin');
		expect(text).toContain('missing release tag flai/v1.26.3 (here flai/v1.18.0)');
		expect(text).toContain('flaiover/v0.32.1 (here none)');
		expect(text).not.toContain('git ');
		expect(document.querySelector('[data-testid="publish-behind-branch"]')).toBeNull();
		expect(pending()).toBeNull();
		expect(buttons()).toEqual([]);
		expect(document.querySelector('[data-testid="publish-take"]')!.textContent).toContain(
			"cannot take the remote's commits from the dashboard yet"
		);
	});

	// S-0195, S-1096: a clone behind its remote branch is told so the same way, with the button that
	// takes the remote's commits, no plan, no Publish, and no command.
	it('says the clone is behind its remote branch and takes its commits, offering no Publish', () => {
		const remote = {
			remote: 'origin',
			branch: { upstream: 'origin/main', head: '0123456789abcdef0123', fetched: false },
			fix: 'git fetch origin && git merge origin/main',
			message: 'origin/main has commits this clone lacks',
			actions: [TAKE]
		};
		c = mount(PublishBanner, {
			target: document.body,
			props: { plans: [], enabled: true, remote }
		});
		flushSync();
		const text = behind()!.textContent!.replace(/\s+/g, ' ');
		expect(text).toContain('This clone is behind origin');
		expect(text).toContain(
			'origin/main has commits this clone lacks (at 0123456789ab, not fetched here)'
		);
		expect(text).not.toContain('git ');
		expect(document.querySelector('[data-testid="publish-missing-tag"]')).toBeNull();
		expect(pending()).toBeNull();
		expect(document.querySelector('[data-testid="publish-now"]')).toBeNull();
		expect(buttons()).toEqual(["Take the remote's commits"]);
	});

	it('says when the remote head is fetched but not merged, beside missing tags', () => {
		const remote = {
			remote: 'origin',
			behind: [{ component: 'flai', local: 'flai/v1.18.0', remote: 'flai/v1.26.3' }],
			branch: { upstream: 'origin/main', head: 'fedcba9876543210', fetched: true },
			fix: 'git fetch --tags origin && git merge origin/main',
			message: 'both',
			actions: [TAKE]
		};
		c = mount(PublishBanner, {
			target: document.body,
			props: { plans: [], enabled: true, remote }
		});
		flushSync();
		const text = behind()!.textContent!.replace(/\s+/g, ' ');
		expect(text).toContain('missing release tag flai/v1.26.3');
		expect(text).toContain('fetched here but not merged');
		expect(text).not.toContain('git ');
		expect(buttons()).toEqual(["Take the remote's commits"]);
	});

	// S-1096: the button runs main.update; whatever comes of it, the board asks for the plan again,
	// and a refusal for a conflict stays beside the button with the files it names.
	it("takes the remote's commits, and has the plan asked again when it passes or is refused", async () => {
		const answers: Record<string, unknown>[] = [];
		api.mockImplementation(async (path: string, init?: { body?: string }) => {
			if (path !== '/api/actions') {
				const failed = answers.length > 1;
				return answer({
					state: 'ended',
					outcome: failed ? 'refused' : 'done',
					detail: failed
						? 'nothing was changed: the commits conflict in wip/kanban/board.md'
						: 'Took 2 commits of origin/main'
				});
			}
			answers.push(JSON.parse(init!.body!));
			return answer({ data: {} });
		});
		const onpublished = vi.fn();
		c = mount(PublishBanner, {
			target: document.body,
			props: {
				plans: [],
				enabled: true,
				onpublished,
				remote: {
					remote: 'origin',
					branch: { upstream: 'origin/main', head: '0123456789abcdef', fetched: false },
					fix: '',
					message: '',
					actions: [TAKE]
				}
			}
		});
		flushSync();
		const take = async () => {
			document.querySelector<HTMLButtonElement>('[data-testid="action-button"]')!.click();
			flushSync();
			document.querySelector<HTMLButtonElement>('[data-testid="action-confirm-yes"]')!.click();
			await settle();
			await settle();
		};
		await take();
		expect(answers[0]).toMatchObject({
			method: 'main.update',
			params: {},
			host_action: 'push'
		});
		expect(onpublished).toHaveBeenCalledTimes(1);
		expect(behind()!.textContent).toContain('Took 2 commits of origin/main');
		await take();
		expect(onpublished).toHaveBeenCalledTimes(2);
		expect(behind()!.textContent).toContain('conflict in wip/kanban/board.md');
	});

	it('names the push host action in the place of the button while it is off', async () => {
		api.mockResolvedValue(answer({ here: true }));
		c = mount(PublishBanner, {
			target: document.body,
			props: {
				plans: [],
				enabled: false,
				remote: {
					remote: 'origin',
					behind: [{ component: 'flai', remote: 'flai/v1.26.3' }],
					fix: '',
					message: '',
					actions: [{ ...TAKE, enabled: false }]
				}
			}
		});
		await settle();
		expect(document.querySelector('[data-testid="action-off"]')!.textContent).toContain('push');
		expect(buttons()).toEqual(['Turn on push']);
	});

	// S-0174: a remote that could not be asked leaves the plan in view, warned, with no button.
	it('warns over the plan when the remote could not be asked, and offers no Publish', () => {
		const remote = {
			remote: 'origin',
			unchecked: 'unable to access the remote',
			fix: 'git fetch --tags origin',
			message: 'could not ask'
		};
		c = mount(PublishBanner, { target: document.body, props: { plans, enabled: true, remote } });
		flushSync();
		expect(pending()!.textContent).toContain('S-0101, S-0102');
		const warn = document.querySelector('[data-testid="publish-unchecked"]')!.textContent!;
		expect(warn).toContain('Not checked against origin');
		expect(warn).toContain('unable to access the remote');
		expect(document.querySelector('[data-testid="publish-now"]')).toBeNull();
		expect(behind()).toBeNull();
	});

	// I-0024: what no plan covers is named with why, beside the plan.
	it('names the accepted items no plan covers, with why', () => {
		const unplanned = [
			{
				id: 'S-0103',
				title: 'Both sides',
				reason: 'S-0103 touches cli, web but no tag says which it delivers to'
			}
		];
		c = mount(PublishBanner, { target: document.body, props: { plans, enabled: true, unplanned } });
		flushSync();
		const text = document.querySelector('[data-testid="publish-unplanned"]')!.textContent!;
		expect(text).toContain('S-0103');
		expect(text).toContain('Both sides');
		expect(text).toContain('no tag says which it delivers to');
		expect(pending()).not.toBeNull();
	});

	it('links each item left out and the IDs in why, and draws a reason with none as it is', () => {
		const unplanned = [
			{ id: 'S-0103', title: 'Both sides', reason: 'S-0103 touches cli, web, as ADR-0067 forbids' },
			{ id: 'E-0004', reason: 'no component' }
		];
		c = mount(PublishBanner, {
			target: document.body,
			props: { plans: [], enabled: true, unplanned }
		});
		flushSync();
		const rows = [
			...document.querySelectorAll<HTMLElement>('[data-testid="publish-unplanned"] li')
		];
		expect(rows[0].textContent!.replace(/\s+/g, ' ').trim()).toBe(
			'S-0103 Both sides: S-0103 touches cli, web, as ADR-0067 forbids'
		);
		expect(rows[1].textContent).toMatch(/: no component\s*$/);
		expect(linked(rows[0])).toEqual([
			'S-0103 /items/S-0103',
			'S-0103 /items/S-0103',
			'ADR-0067 /go/ADR-0067'
		]);
		expect(linked(rows[1])).toEqual(['E-0004 /items/E-0004']);
	});
});
