import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action } from '$lib/actions';
import StoryAgent from './StoryAgent.svelte';
import { GATHER_MS } from '$lib/events';
import type { Flow } from '$lib/lanes';
import { addedStateFlow, baselineFlow } from '$lib/lanes.fixture';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string>) =>
		route.replace(/\[(?:\.\.\.)?(\w+)\]/g, (_, k: string) => params[k])
}));

/** Stands in for the browser's WebSocket, as /api/events speaks through it. */
class FakeWebSocket {
	static opened: FakeWebSocket[] = [];
	onmessage: ((e: { data: string }) => void) | null = null;
	constructor(public url: string) {
		FakeWebSocket.opened.push(this);
	}
	close() {}
	emit(message: object) {
		this.onmessage?.({ data: JSON.stringify(message) });
	}
}

/** A file of the project changing, as /api/events says it, once the page has gathered it (S-0161). */
const changed = async (path = 'wip/threads/TH-0009-port.md', kind = 'thread') => {
	FakeWebSocket.opened[0].emit({ type: 'change', path, kind });
	await new Promise((r) => setTimeout(r, GATHER_MS));
};
const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const answer = (body: unknown) => ({ ok: true, json: async () => body });
const section = () => document.querySelector<HTMLElement>('[data-testid="story-agent"]');
const text = () => section()!.textContent!.replace(/\s+/g, ' ');
const run = {
	story: 'S-0104',
	harness: 'claude-code',
	model: 'claude-haiku-4-5',
	command: 'claude',
	agent: 'agent-S-0104',
	started: '2026-09-23T18:00:00Z'
};

/** What flai sends for a step kept to a shell on the host, as the operators guide says it (I-0562). */
const shellStep = {
	reason: 'flai keeps the name of the variable and never the key',
	guide: 'docs/operators/index.md#what-you-still-do-in-a-shell'
};
const why = '/docs/docs/operators/index.md#what-you-still-do-in-a-shell';
const q = (id: string) => document.querySelector(`[data-testid="${id}"]`);
const labels = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent);

describe('StoryAgent (S-0104)', () => {
	let c: ReturnType<typeof mount> | undefined;
	beforeEach(() => {
		FakeWebSocket.opened = [];
		vi.stubGlobal('WebSocket', FakeWebSocket);
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
	});
	const show = async (
		stories: unknown,
		enabled = true,
		props: { status?: string; writable?: boolean; flow?: Flow } = {}
	) => {
		api.mockResolvedValue(answer({ enabled, state: { command: '', stories } }));
		c = mount(StoryAgent, {
			target: document.body,
			props: { story: 'S-0104', flow: baselineFlow, ...props }
		});
		await settle();
	};

	it('shows nothing for a story no agent was started for, or while the action is off', async () => {
		await show({ 'S-0001': { state: 'working', run } });
		expect(section()).toBeNull();
		unmount(c!);
		c = undefined;
		await show({ 'S-0104': { state: 'working', run } }, false);
		expect(section()).toBeNull();
	});

	it("asks for a finished story's runs only when the story is done or cancelled (S-0611)", async () => {
		// each read of the state, whatever else the panel asks, such as its agent's stream
		const urls = () => [
			...new Set(
				api.mock.calls.map(([url]) => String(url)).filter((u) => u.startsWith('/api/host-agent'))
			)
		];
		await show({ 'S-0104': { state: 'working', run } }, true, { status: 'in-progress' });
		expect(urls()).toEqual(['/api/host-agent']);
		for (const status of ['done', 'cancelled']) {
			unmount(c!);
			c = undefined;
			api.mockReset();
			await show({ 'S-0104': { state: 'worked', run } }, true, { status });
			expect(urls()).toEqual(['/api/host-agent?finished=1']);
		}
	});

	// S-0758: finished is a state's kind, so a closed lane of another name is finished too
	it("asks for a finished story's runs in a lane of kind accepted of any name", async () => {
		const shipped: Flow = {
			...baselineFlow,
			lanes: baselineFlow.lanes.map((l) =>
				l.kind === 'accepted' ? { ...l, name: 'shipped', title: 'shipped' } : l
			)
		};
		await show({ 'S-0104': { state: 'worked', run } }, true, { status: 'shipped', flow: shipped });
		expect(api).toHaveBeenCalledWith('/api/host-agent?finished=1');
		unmount(c!);
		c = undefined;
		api.mockReset();
		await show({ 'S-0104': { state: 'worked', run } }, true, { status: 'done', flow: shipped });
		expect(api).not.toHaveBeenCalledWith('/api/host-agent?finished=1');
	});

	it('shows the agent at work, and asks again when the project changes', async () => {
		await show({ 'S-0104': { state: 'working', run } });
		expect(text()).toContain('agent working (claude-code, claude-haiku-4-5)');
		// S-0329: started at 18:00 UTC, shown in the local zone, New York's under test
		expect(text()).toContain('agent-S-0104, started 2026-09-23 14:00 EDT');
		expect(text()).not.toContain('UTC');
		expect(document.querySelector<HTMLElement>('[data-testid="agent-dot"]')!.dataset.state).toBe(
			'working'
		);
		// the agent asks the designer: the page hears of the thread's file changing
		api.mockResolvedValue(
			answer({
				enabled: true,
				state: {
					command: '',
					stories: {
						'S-0104': {
							state: 'waiting',
							why: 'waiting for an answer to TH-0009: Which port?',
							thread: 'TH-0009',
							run
						}
					}
				}
			})
		);
		await changed();
		await settle();
		expect(text()).toContain(
			'agent waiting (claude-code, claude-haiku-4-5): waiting for an answer to TH-0009: Which port?'
		);
		expect(text()).toContain('It asked in TH-0009: answer it below and it goes on.');
		// S-1053: the thread it asked in links the threads page
		const asked = q('story-agent-asked')!;
		expect(
			[...asked.querySelectorAll('[data-testid="id-link"]')].map((a) => [
				a.getAttribute('data-id'),
				a.getAttribute('href')
			])
		).toEqual([['TH-0009', '/threads?thread=TH-0009']]);
		expect(document.querySelector('[data-testid="story-agent-waits-on"]')).toBeNull();
	});

	// S-1053: an agent that waits with no thread named says nothing of one, and links none
	it('names no thread, and links none, for an agent that waits without one', async () => {
		await show({ 'S-0104': { state: 'waiting', why: 'waiting for the merge queue', run } });
		expect(text()).toContain(
			'agent waiting (claude-code, claude-haiku-4-5): waiting for the merge queue'
		);
		expect(q('story-agent-asked')).toBeNull();
		expect(text()).not.toContain('It asked in');
		expect(section()!.querySelector('[data-testid="id-link"]')).toBeNull();
	});

	// S-0335: an agent that waits on another story's agent's reply names that story, linked, rather
	// than asking the operator to answer.
	it("says the agent waits on another story's agent, naming the story", async () => {
		await show({
			'S-0104': {
				state: 'waiting',
				why: "waiting for S-0201's agent to reply on MS-0002: May I take board.go?",
				waits_on: ['S-0201'],
				conversations: ['MS-0002'],
				run: { ...run, outcome: 'asked', ended: '2026-09-23T18:05:00Z' }
			}
		});
		const line = document.querySelector<HTMLElement>('[data-testid="story-agent-waits-on"]')!;
		expect(line.textContent!.replace(/\s+/g, ' ')).toContain(
			'It waits on the agent of S-0201 in MS-0002: it goes on when one replies or writes to this story.'
		);
		expect(line.querySelector('a')!.getAttribute('href')).toContain('/items/S-0201');
		expect(text()).not.toContain('answer it below');
	});

	// S-1053: each conversation it waits in links the messages page, one link each
	it('links each story and each conversation the agent waits in', async () => {
		await show({
			'S-0104': {
				state: 'waiting',
				why: 'waiting for the agents of S-0201 and S-0202 to reply',
				waits_on: ['S-0201', 'S-0202'],
				conversations: ['MS-0002', 'MS-0003'],
				run: { ...run, outcome: 'asked', ended: '2026-09-23T18:05:00Z' }
			}
		});
		const line = q('story-agent-waits-on')!;
		expect(line.textContent!.replace(/\s+/g, ' ')).toContain(
			'It waits on the agents of S-0201, S-0202 in MS-0002, MS-0003: it goes on when one replies or writes to this story.'
		);
		expect(
			[...line.querySelectorAll('[data-testid="id-link"]')].map((a) => [
				a.getAttribute('data-id'),
				a.getAttribute('href')
			])
		).toEqual([
			['S-0201', '/items/S-0201'],
			['S-0202', '/items/S-0202'],
			['MS-0002', '/messages#MS-0002'],
			['MS-0003', '/messages#MS-0003']
		]);
	});

	// S-0154: flai serve says when a story's agent starts or ends, which changes no file.
	it("asks again when flai serve says this story's agent started or ended, not another's", async () => {
		await show({ 'S-0104': { state: 'working', run } });
		const asked = () => api.mock.calls.filter(([url]) => url === '/api/host-agent').length;
		const before = asked();
		const agent = (story: string) => FakeWebSocket.opened[0].emit({ type: 'agent', story });
		agent('S-0001');
		await settle();
		expect(asked()).toBe(before);
		api.mockResolvedValue(
			answer({
				enabled: true,
				state: {
					command: '',
					stories: {
						'S-0104': {
							state: 'worked',
							run: { ...run, ended: '2026-09-23T18:30:00Z', outcome: 'worked' }
						}
					}
				}
			})
		);
		agent('S-0104');
		await settle();
		expect(asked()).toBe(before + 1);
		expect(text()).toContain('agent finished (claude-code, claude-haiku-4-5)');
	});

	it('says why it failed and where its output is', async () => {
		await show({
			'S-0104': {
				state: 'failed',
				why: 'ended (exit 1) with S-0104 in in-progress',
				run: {
					...run,
					ended: '2026-09-23T18:30:00Z',
					exit: 1,
					log: '/home/me/.flai/serve/agents/flow-S-0104.log'
				}
			}
		});
		expect(text()).toContain(
			'agent failed (claude-code, claude-haiku-4-5): ended (exit 1) with S-0104 in in-progress'
		);
		expect(text()).toContain('started 2026-09-23 14:00 EDT, ended 2026-09-23 14:30 EDT (exit 1)');
		expect(text()).not.toContain('UTC');
		const failed = document
			.querySelector('[data-testid="story-agent-failed"]')!
			.textContent!.replace(/\s+/g, ' ');
		// S-0785: its output is a link to the log page, not a path to open on the host
		expect(failed).toContain('Its output: /home/me/.flai/serve/agents/flow-S-0104.log.');
		expect(failed).not.toContain('on the host');
		const log = document.querySelector<HTMLAnchorElement>(
			'[data-testid="story-agent-failed"] [data-testid="log-link"]'
		)!;
		expect(log.textContent).toBe('/home/me/.flai/serve/agents/flow-S-0104.log');
		const href = new URL(log.getAttribute('href')!, 'http://x');
		expect(href.pathname).toBe('/ops/log');
		expect(href.searchParams.get('path')).toBe('/home/me/.flai/serve/agents/flow-S-0104.log');
		// S-0116: either way to have flai start another
		expect(failed).toContain(
			'Moving the story back to ready starts another, and so does changing its agent while it is in ready.'
		);
	});

	it("links a log its why names whole, a story's ID in the log's name kept in its path (S-0785)", async () => {
		const log = '/home/me/.flai/serve/agents/flow-S-0104-20260923T180000Z.log';
		await show({
			'S-0104': {
				state: 'failed',
				why: `ended (exit 1) with S-0104 in in-progress; read ${log}`,
				run: { ...run, ended: '2026-09-23T18:30:00Z', exit: 1 }
			}
		});
		const line = document.querySelector<HTMLElement>('[data-testid="story-agent-line"]')!;
		expect(line.textContent).toBe(
			`agent failed (claude-code, claude-haiku-4-5): ended (exit 1) with S-0104 in in-progress; read ${log}`
		);
		const links = [...line.querySelectorAll<HTMLAnchorElement>('[data-testid="log-link"]')];
		expect(links.map((a) => a.dataset.path)).toEqual([log]);
		// the story it names outside the path is linked, and the path holds no link of its own
		expect([...line.querySelectorAll('a')].map((a) => a.getAttribute('href'))).toEqual([
			'/items/S-0104',
			links[0].getAttribute('href')
		]);
		expect(links[0].querySelector('a')).toBeNull();
	});

	// S-0757: a start held on, or failed after, the image job that makes its agent images links the
	// job on the Agent images page
	describe('an image job', () => {
		const job = '20261113T160000Z-001';
		const link = () =>
			document.querySelector<HTMLAnchorElement>('[data-testid="story-agent-image-job"]');
		const failure = `the image job ${job}, which makes flai-agent:1.94.0 for /home/me/flow, failed at docker build: the base image is not on this host; read its log /home/me/.flai/serve/image-jobs/${job}.log, mend what it names, and run flai image ensure in the project to see it again`;

		it('says a held start waits for its image, not that it failed, and links the job', async () => {
			await show(
				{
					'S-0104': {
						state: 'waiting',
						why: `waiting for its agent image: the agent images flai-agent:1.94.0 are missing: flai serve's image job ${job} makes them`,
						run: { ...run, image_job: job, image_held: true }
					}
				},
				true,
				{ status: 'ready', writable: true }
			);
			expect(text()).toContain(
				`agent waiting for its image: the image job ${job} makes its agent images, and flai serve starts the agent once it passes.`
			);
			expect(link()!.getAttribute('href')).toBe(`/ops/images#image-job-${job}`);
			expect(text()).not.toContain('failed');
			expect(document.querySelector<HTMLElement>('[data-testid="agent-dot"]')!.dataset.state).toBe(
				'waiting'
			);
			// no process yet: no start to give, no stream to follow, and no Retry
			expect(text()).not.toContain('started 2026-09-23');
			expect(document.querySelector('[data-testid="agent-stream"]')).toBeNull();
			expect(document.querySelector('[data-testid="story-agent-retry"]')).toBeNull();
		});

		it('gives the cause of a start the job failed, and links the job', async () => {
			await show(
				{
					'S-0104': {
						state: 'failed',
						why: `could not be started: ${failure}`,
						run: {
							...run,
							ended: '2026-09-23T18:05:00Z',
							outcome: 'failed',
							error: failure,
							image_job: job
						}
					}
				},
				true,
				{ status: 'ready', writable: true }
			);
			const line = document
				.querySelector('[data-testid="story-agent-image-failed"]')!
				.textContent!.replace(/\s+/g, ' ');
			expect(line).toContain(`agent could not be started after the image job ${job}: ${failure}`);
			expect(link()!.getAttribute('href')).toBe(`/ops/images#image-job-${job}`);
			// S-0785: the job's log the cause names links the log page
			const log = document.querySelector<HTMLAnchorElement>(
				'[data-testid="story-agent-image-failed"] [data-testid="log-link"]'
			)!;
			expect(log.dataset.path).toBe(`/home/me/.flai/serve/image-jobs/${job}.log`);
			// in place of the bare refusal, and Retry still asks flai for another
			expect(document.querySelector('[data-testid="story-agent-line"]')).toBeNull();
			expect(document.querySelector('[data-testid="story-agent-retry"]')).not.toBeNull();
		});

		it('gives a run that failed with no image job its refusal as before', async () => {
			const refusal = 'the harness claude-code is not on PATH';
			await show({
				'S-0104': {
					state: 'failed',
					why: `could not be started: ${refusal}`,
					run: { ...run, ended: '2026-09-23T18:05:00Z', outcome: 'failed', error: refusal }
				}
			});
			expect(text()).toContain(
				`agent failed (claude-code, claude-haiku-4-5): could not be started: ${refusal}`
			);
			expect(link()).toBeNull();
			expect(document.querySelector('[data-testid="story-agent-image-failed"]')).toBeNull();
		});

		it('gives a run that went on after its job, and then failed, its own failure', async () => {
			await show({
				'S-0104': {
					state: 'failed',
					why: 'ended (exit 1) with S-0104 in in-progress',
					run: { ...run, ended: '2026-09-23T18:30:00Z', exit: 1, image_job: job }
				}
			});
			expect(text()).toContain(
				'agent failed (claude-code, claude-haiku-4-5): ended (exit 1) with S-0104 in in-progress'
			);
			expect(link()).toBeNull();
		});
	});

	// S-0116: a story in ready or in progress whose agent dropped or failed gets a new one; S-0118:
	// from Retry at the top right of the pane, which hides once pressed
	describe('Retry', () => {
		const failed = {
			'S-0104': {
				state: 'failed',
				why: 'ended (exit 1) with S-0104 in in-progress',
				run: { ...run, ended: '2026-09-23T18:30:00Z', exit: 1 }
			}
		};
		const button = () =>
			document.querySelector<HTMLButtonElement>('[data-testid="story-agent-retry"]');
		const posts = () =>
			api.mock.calls.filter((call) => (call[1] as RequestInit)?.method === 'POST');

		it('is offered only for a failed agent of a story in ready or in progress, to a writer', async () => {
			for (const [stories, props, offered] of [
				[failed, { status: 'in-progress', writable: true }, true],
				[failed, { status: 'ready', writable: true }, true],
				[failed, { status: 'review', writable: true }, false],
				[failed, { status: 'testing', writable: true, flow: addedStateFlow }, true],
				[failed, { status: 'in-progress', writable: false }, false],
				[{ 'S-0104': { state: 'working', run } }, { status: 'in-progress', writable: true }, false],
				[
					{ 'S-0104': { state: 'waiting', why: 'blocked: on hold', run } },
					{ status: 'in-progress', writable: true },
					false
				]
			] as const) {
				await show(stories, true, props);
				expect(button() !== null, JSON.stringify(stories) + JSON.stringify(props)).toBe(offered);
				unmount(c!);
				c = undefined;
			}
		});

		it('sits in the header, at the right of the pane', async () => {
			await show(failed, true, { status: 'in-progress', writable: true });
			const header = button()!.parentElement!;
			expect(header.querySelector('h2')!.textContent).toContain('Agent');
			expect(header.parentElement).toBe(section());
			expect(button()!.className).toContain('ml-auto');
			expect(button()!.textContent).toBe('Retry');
		});

		it('asks flai to start another, and is gone from the moment it is pressed', async () => {
			await show(failed, true, { status: 'in-progress', writable: true });
			let taken: (v: unknown) => void = () => {};
			api.mockImplementation((path: string, init?: RequestInit) =>
				init?.method === 'POST'
					? new Promise((r) => (taken = r))
					: Promise.resolve(answer({ enabled: true, state: { command: '', stories: failed } }))
			);
			button()!.click();
			flushSync();
			// pressed: hidden while flai has it, so it cannot be pressed twice
			expect(button()).toBeNull();
			const post = posts()[0];
			expect(post[0]).toBe('/api/items/S-0104/agent');
			expect(JSON.parse((post[1] as RequestInit).body as string)).toEqual({ action: 'restart' });
			// flai took it, and the state has not caught up yet: still hidden
			taken({ ok: true, json: async () => ({ story: 'S-0104' }) });
			await settle();
			expect(button()).toBeNull();
			expect(posts()).toHaveLength(1);
			// the new agent at work
			api.mockResolvedValue(
				answer({
					enabled: true,
					state: { command: '', stories: { 'S-0104': { state: 'working', run } } }
				})
			);
			await changed();
			await settle();
			expect(text()).toContain('agent working');
			expect(button()).toBeNull();
			// and when that one fails too, Retry is back
			api.mockResolvedValue(
				answer({
					enabled: true,
					state: {
						command: '',
						stories: {
							'S-0104': {
								state: 'failed',
								run: { ...run, started: '2026-09-23T19:00:00Z', ended: '2026-09-23T19:10:00Z' }
							}
						}
					}
				})
			);
			await changed();
			await settle();
			expect(button()).not.toBeNull();
		});

		// S-0118: with the in-progress limit full, flai queues the new agent; its dot is yellow
		it('is not offered once another agent is queued, and says it waits for room', async () => {
			await show(failed, true, { status: 'ready', writable: true });
			api.mockImplementation(async (path: string, init?: RequestInit) =>
				init?.method === 'POST'
					? { ok: true, json: async () => ({ story: 'S-0104', queued: '2026-09-23T18:40:00Z' }) }
					: answer({
							enabled: true,
							state: {
								command: '',
								stories: {
									'S-0104': {
										state: 'waiting',
										why: 'queued: flai serve starts another agent when the in-progress limit has room',
										run: { ...failed['S-0104'].run, queued: '2026-09-23T18:40:00Z' }
									}
								}
							}
						})
			);
			button()!.click();
			await settle();
			expect(button()).toBeNull();
			expect(text()).toContain(
				'agent waiting (claude-code, claude-haiku-4-5): queued: flai serve starts another agent when the in-progress limit has room'
			);
			expect(document.querySelector<HTMLElement>('[data-testid="agent-dot"]')!.dataset.state).toBe(
				'waiting'
			);
			// a reload: still nothing to press
			unmount(c!);
			c = mount(StoryAgent, {
				target: document.body,
				props: { story: 'S-0104', flow: baselineFlow, status: 'ready', writable: true }
			});
			await settle();
			expect(button()).toBeNull();
		});

		it("comes back, with flai's reason, when flai refuses", async () => {
			await show(failed, true, { status: 'in-progress', writable: true });
			api.mockImplementation(async (path: string, init?: RequestInit) =>
				init?.method === 'POST'
					? { ok: false, json: async () => ({ error: 'the in-progress limit leaves no room' }) }
					: answer({ enabled: true, state: { command: '', stories: failed } })
			);
			button()!.click();
			await settle();
			expect(
				document.querySelector('[data-testid="story-agent-retry-error"]')!.textContent
			).toContain('the in-progress limit leaves no room');
			expect(button()).not.toBeNull();
		});
	});

	// I-0562: a refused start or Retry draws what flai sends with it under its words
	describe('a refused start', () => {
		const failed = {
			'S-0104': {
				state: 'failed',
				why: 'ended (exit 1)',
				run: { ...run, ended: '2026-09-23T18:30:00Z' }
			}
		};
		const deny: Action = {
			method: 'settings.harness',
			params: { name: 'opencode', deny_protected: true },
			label: 'Deny the protected paths on opencode',
			follow: { kind: 'answer' }
		};
		const start: Action = {
			method: 'agent.start',
			params: { id: 'S-0104' },
			label: 'Start the agent',
			follow: { kind: 'answer' }
		};
		const refuse = (body: unknown, stories: unknown) =>
			api.mockImplementation(async (_: string, init?: RequestInit) =>
				init?.method === 'POST'
					? { ok: false, json: async () => body }
					: answer({ enabled: true, state: { command: '', stories } })
			);
		const press = async (id: string) => {
			document.querySelector<HTMLButtonElement>(`[data-testid="${id}"]`)!.click();
			await settle();
		};
		const cases = [
			// Start agent on a story with no run, and Retry on one whose agent failed
			['ready', {}, 'story-agent-start', 'story-agent-start-error'],
			['in-progress', failed, 'story-agent-retry', 'story-agent-retry-error']
		] as const;

		for (const [status, stories, button, error] of cases) {
			it(`draws the reason and Why of a step kept to a shell, from ${button}`, async () => {
				await show(stories, true, { status, writable: true });
				refuse({ error: 'could not be started: ROUTER_KEY is unset', ...shellStep }, stories);
				await press(button);
				expect(q(error)!.textContent!.trim()).toBe('could not be started: ROUTER_KEY is unset.');
				expect(q('refusal-message')).toBeNull();
				expect(q('refusal-reason')!.textContent).toBe(`${shellStep.reason}.`);
				expect(q('refusal-why')!.getAttribute('href')).toBe(why);
				expect(labels()).toEqual([]);
			});

			it(`draws a button beside the step kept to a shell, from ${button}`, async () => {
				await show(stories, true, { status, writable: true });
				refuse({ error: 'opencode cannot ask', actions: [deny], ...shellStep }, stories);
				await press(button);
				expect(labels()).toEqual([deny.label]);
				expect(q('refusal-reason')!.textContent).toBe(`${shellStep.reason}.`);
				expect(q('refusal-why')!.getAttribute('href')).toBe(why);
			});

			it(`draws a refusal with neither as its message alone, from ${button}`, async () => {
				await show(stories, true, { status, writable: true });
				refuse({ error: 'the in-progress limit leaves no room' }, stories);
				await press(button);
				expect(q(error)!.textContent!.trim()).toBe('the in-progress limit leaves no room');
				expect(q('refusal')).toBeNull();
			});
		}

		it('reads the agents again once an action passes, and not for one that failed', async () => {
			await show({}, true, { status: 'ready', writable: true });
			refuse({ error: 'opencode cannot ask', actions: [deny] }, {});
			await press('story-agent-start');
			const reads = () => api.mock.calls.filter((call) => call[0] === '/api/host-agent').length;
			for (const [ok, more] of [
				[false, 0],
				[true, 1]
			] as const) {
				api.mockImplementation(async (path: string) =>
					path === '/api/actions'
						? {
								ok,
								status: ok ? 200 : 409,
								json: async () => (ok ? { data: {} } : { error: 'no' })
							}
						: answer({ enabled: true, state: { command: '', stories: {} } })
				);
				const before = reads();
				await press('action-button');
				expect(reads()).toBe(before + more);
			}
		});

		// S-1072: one step has one button
		it('leaves out a step that has a button already, and keeps the step kept to a shell', async () => {
			const tried = {
				'S-0104': { ...failed['S-0104'], run: { ...failed['S-0104'].run, actions: [deny] } }
			};
			await show({}, true, { status: 'ready', writable: true });
			refuse({ error: 'opencode cannot ask', actions: [deny, start], ...shellStep }, tried);
			await press('story-agent-start');
			expect(labels()).toEqual([deny.label]);
			expect(q('refusal-shell-only')!.textContent).toContain(
				'Another way stays in a shell on the host.'
			);
			expect(q('refusal-reason')!.textContent).toBe(`${shellStep.reason}.`);
			unmount(c!);
			c = undefined;

			// with no step kept to a shell, nothing is left to draw under the words
			await show({}, true, { status: 'ready', writable: true });
			refuse({ error: 'opencode cannot ask', actions: [deny, start] }, tried);
			await press('story-agent-start');
			expect(q('story-agent-start-error')).not.toBeNull();
			expect(labels()).toEqual([deny.label]);
			expect(q('refusal')).toBeNull();
		});

		it('draws a step of a held story whose waiting reason, with the same step, is not drawn', async () => {
			const held = {
				'S-0104': {
					state: 'waiting',
					hold: { reason: 'held by S-0001', code: 'overlap' },
					run: { ...run, ended: '2026-09-23T18:30:00Z', outcome: 'failed' }
				}
			};
			const waits = [{ why: 'S-0104 waits', stories: ['S-0104'], actions: [deny] }];
			api.mockImplementation(async (_: string, init?: RequestInit) =>
				init?.method === 'POST'
					? { ok: false, json: async () => ({ error: 'opencode cannot ask', actions: [deny] }) }
					: answer({ enabled: true, state: { command: '', stories: held, waits } })
			);
			c = mount(StoryAgent, {
				target: document.body,
				props: { story: 'S-0104', flow: baselineFlow, status: 'ready', writable: true }
			});
			await settle();
			expect(labels()).toEqual([]);
			await press('story-agent-retry');
			expect(labels()).toEqual([deny.label]);
		});

		it("does not show a refusal on the next story's page", async () => {
			api.mockResolvedValue(answer({ enabled: true, state: { command: '', stories: {} } }));
			const props = $state({
				story: 'S-0104',
				flow: baselineFlow,
				status: 'ready',
				writable: true
			});
			c = mount(StoryAgent, { target: document.body, props });
			await settle();
			refuse({ error: 'opencode cannot ask', actions: [deny] }, {});
			await press('story-agent-start');
			expect(labels()).toEqual([deny.label]);
			props.story = 'S-0105';
			await settle();
			expect(q('story-agent-start-error')).toBeNull();
			expect(labels()).toEqual([]);
		});

		it('says why a request that could not be made failed, and draws no refusal', async () => {
			await show({}, true, { status: 'ready', writable: true });
			api.mockImplementation(async (_: string, init?: RequestInit) => {
				if (init?.method === 'POST') throw new Error('Failed to fetch');
				return answer({ enabled: true, state: { command: '', stories: {} } });
			});
			await press('story-agent-start');
			expect(q('story-agent-start-error')!.textContent!.trim()).toBe('Failed to fetch');
			expect(q('refusal')).toBeNull();
		});

		// I-0582: with the agent action off, flai leaves the failed agent out of what the page shows
		describe('of a Retry, the agent action turned off after the page loaded', () => {
			const turnOn: Action = {
				method: 'settings.action',
				params: { action: 'agent', enabled: true },
				label: 'Turn on agent',
				follow: { kind: 'answer' }
			};
			const off = { error: 'the agent host action is off', action: 'agent', actions: [turnOn] };
			const writer = { status: 'in-progress', writable: true };
			const agents = (enabled: boolean) =>
				answer({ enabled, state: { command: '', stories: failed } });
			/** Retry pressed and refused, the action off from then on. */
			const refusedRetry = async () => {
				await show(failed, true, writer);
				api.mockImplementation(async (_: string, init?: RequestInit) =>
					init?.method === 'POST' ? { ok: false, json: async () => off } : agents(false)
				);
				await press('story-agent-retry');
			};

			it("keeps the refusal's words and its Turn on agent", async () => {
				await refusedRetry();
				expect(q('story-agent-retry-error')!.textContent!.trim()).toBe(
					'the agent host action is off.'
				);
				expect(labels()).toEqual([turnOn.label]);
				expect(q('story-agent-retry')).toBeNull();
				expect(q('story-agent-start')).toBeNull();
				expect(text()).not.toContain('has started no agent');
				expect(text()).toContain('flai serve has started no other agent for this story.');
			});

			it('shows the failed agent and Retry, and no refusal, once the action is on', async () => {
				await refusedRetry();
				api.mockImplementation(async (path: string) =>
					path === '/api/actions'
						? { ok: true, status: 200, json: async () => ({ data: {} }) }
						: agents(true)
				);
				await press('action-button');
				expect(text()).toContain('agent failed');
				expect(q('story-agent-retry')).not.toBeNull();
				expect(q('story-agent-retry-error')).toBeNull();
				expect(labels()).toEqual([]);
			});

			it('stays, with why, when Turn on agent fails', async () => {
				await refusedRetry();
				api.mockImplementation(async (path: string) =>
					path === '/api/actions'
						? { ok: false, status: 409, json: async () => ({ error: 'cannot write the settings' }) }
						: agents(false)
				);
				await press('action-button');
				expect(q('story-agent-retry-error')).not.toBeNull();
				expect(q('action-failed')!.textContent).toContain('cannot write the settings');
				// nor does a later answer with the action still off take it away
				await changed();
				await settle();
				expect(q('story-agent-retry-error')).not.toBeNull();
				expect(q('action-failed')).not.toBeNull();
			});

			it('says why a Retry that could not be made failed, with no step', async () => {
				await show(failed, true, writer);
				api.mockImplementation(async (_: string, init?: RequestInit) => {
					if (init?.method === 'POST') throw new Error('Failed to fetch');
					return agents(false);
				});
				await press('story-agent-retry');
				expect(q('story-agent-retry-error')!.textContent!.trim()).toBe('Failed to fetch');
				expect(q('refusal')).toBeNull();
				expect(labels()).toEqual([]);
			});

			it('keeps what it had when the agents cannot be read again', async () => {
				for (const unread of [
					async () => ({ ok: false, status: 502, json: async () => ({ error: 'no flai' }) }),
					async () => {
						throw new Error('Failed to fetch');
					}
				]) {
					await refusedRetry();
					api.mockImplementation(unread);
					await changed();
					await settle();
					expect(q('story-agent-retry-error')).not.toBeNull();
					expect(labels()).toEqual([turnOn.label]);
					unmount(c!);
					c = undefined;
					FakeWebSocket.opened = [];
				}
			});

			it("is not drawn on the next story's page", async () => {
				api.mockResolvedValue(agents(true));
				const props = $state({ story: 'S-0104', flow: baselineFlow, ...writer });
				c = mount(StoryAgent, { target: document.body, props });
				await settle();
				api.mockImplementation(async (_: string, init?: RequestInit) =>
					init?.method === 'POST' ? { ok: false, json: async () => off } : agents(false)
				);
				await press('story-agent-retry');
				expect(labels()).toEqual([turnOn.label]);
				props.story = 'S-0105';
				await settle();
				expect(section()).toBeNull();
			});
		});
	});

	// S-0115: a ready story no agent was started for can have one started now
	describe('Start agent', () => {
		const button = () =>
			document.querySelector<HTMLButtonElement>('[data-testid="story-agent-start"]');
		const failed = {
			'S-0104': {
				state: 'failed',
				why: 'ended (exit 1)',
				run: { ...run, ended: '2026-09-23T18:30:00Z' }
			}
		};

		it('is offered only for a ready story with no agent, to a writer, with the action on', async () => {
			for (const [stories, enabled, props, offered] of [
				[{}, true, { status: 'ready', writable: true }, true],
				[{}, true, { status: 'backlog', writable: true }, false],
				[{}, true, { status: 'in-progress', writable: true }, false],
				[{}, true, { status: 'ready', writable: false }, false],
				[{}, false, { status: 'ready', writable: true }, false],
				[{ 'S-0104': { state: 'working', run } }, true, { status: 'ready', writable: true }, false],
				// Retry is the way for one whose agent failed
				[failed, true, { status: 'ready', writable: true }, false]
			] as const) {
				await show(stories, enabled, props);
				expect(button() !== null, JSON.stringify([enabled, props])).toBe(offered);
				unmount(c!);
				c = undefined;
			}
		});

		it('says why flai serve has not started it', async () => {
			api.mockResolvedValue(
				answer({
					enabled: true,
					state: {
						command: '',
						waiting:
							'S-0001 names no harness; the in-progress limit leaves no room for S-0104, S-0105',
						stories: {}
					}
				})
			);
			c = mount(StoryAgent, {
				target: document.body,
				props: { story: 'S-0104', flow: baselineFlow, status: 'ready', writable: true }
			});
			await settle();
			expect(text()).toContain(
				'flai serve has started no agent for this story: the in-progress limit leaves no room for S-0104, S-0105'
			);
		});

		it('asks flai to start it, and says why when flai refuses', async () => {
			await show({}, true, { status: 'ready', writable: true });
			api.mockImplementation(async (path: string, init?: RequestInit) =>
				init?.method === 'POST'
					? {
							ok: false,
							json: async () => ({
								error: "S-0104's harness is the host's command, and none is set for this project"
							})
						}
					: answer({ enabled: true, state: { command: '', stories: {} } })
			);
			button()!.click();
			await settle();
			const post = api.mock.calls.find((call) => (call[1] as RequestInit)?.method === 'POST')!;
			expect(post[0]).toBe('/api/items/S-0104/agent');
			expect(JSON.parse((post[1] as RequestInit).body as string)).toEqual({ action: 'start' });
			expect(
				document.querySelector('[data-testid="story-agent-start-error"]')!.textContent
			).toContain("harness is the host's command, and none is set");
			// a start that is taken: the page asks again and shows the agent at work
			api.mockImplementation(async (path: string, init?: RequestInit) =>
				init?.method === 'POST'
					? { ok: true, json: async () => ({ story: 'S-0104' }) }
					: answer({
							enabled: true,
							state: { command: '', stories: { 'S-0104': { state: 'working', run } } }
						})
			);
			button()!.click();
			await settle();
			expect(text()).toContain('agent working');
			expect(button()).toBeNull();
		});
		// ADR-0261: a refusal or a waiting reason names the settings page that fixes it, linked
		it('links the settings page a start refusal names', async () => {
			await show({}, true, { status: 'ready', writable: true });
			api.mockImplementation(async (path: string, init?: RequestInit) =>
				init?.method === 'POST'
					? {
							ok: false,
							json: async () => ({
								error:
									"S-0104's harness is the host's command, and none is set for this project: set it on the dashboard's Harnesses page, /settings/harnesses, or with flai serve agent set -- <program> [args...]"
							})
						}
					: answer({ enabled: true, state: { command: '', stories: {} } })
			);
			button()!.click();
			await settle();
			const error = document.querySelector('[data-testid="story-agent-start-error"]')!;
			expect(error.textContent!.replace(/\s+/g, ' ').trim()).toBe(
				"S-0104's harness is the host's command, and none is set for this project: set it on the dashboard's Harnesses page, /settings/harnesses, or with flai serve agent set -- <program> [args...]"
			);
			const link = error.querySelector<HTMLAnchorElement>(
				'[data-testid="story-agent-settings-link"]'
			)!;
			expect(link.textContent).toBe('/settings/harnesses');
			expect(link.getAttribute('href')).toBe('/settings/harnesses');
		});

		it('links the settings page a waiting reason names', async () => {
			api.mockResolvedValue(
				answer({
					enabled: true,
					state: {
						command: '',
						waiting:
							'S-0104 names harness nope, which flai cannot start: set the default agent on /settings/agents',
						stories: {}
					}
				})
			);
			c = mount(StoryAgent, {
				target: document.body,
				props: { story: 'S-0104', flow: baselineFlow, status: 'ready', writable: true }
			});
			await settle();
			expect(text()).toContain(
				'flai serve has started no agent for this story: S-0104 names harness nope, which flai cannot start: set the default agent on /settings/agents'
			);
			const link = section()!.querySelector<HTMLAnchorElement>(
				'[data-testid="story-agent-settings-link"]'
			)!;
			expect(link.getAttribute('href')).toBe('/settings/agents');
		});
	});

	// S-0129: a story in ready another's claim holds says why, with each story it names linked
	describe('held', () => {
		const hold = {
			code: 'overlap',
			reason:
				'held (overlap): touches flaiover, which S-0133 (in progress) touches; starts when S-0133 is accepted, cancelled, or sent back'
		};
		// flai's run for a held story that never had an agent names only the story
		const standIn = { story: 'S-0104', command: '', agent: '', started: '' };
		const held = { 'S-0104': { state: 'waiting', why: hold.reason, run: standIn, hold } };
		const reason = () => document.querySelector<HTMLElement>('[data-testid="story-agent-held"]');
		const start = () =>
			document.querySelector<HTMLButtonElement>('[data-testid="story-agent-start"]');
		const retry = () =>
			document.querySelector<HTMLButtonElement>('[data-testid="story-agent-retry"]');

		it('gives the full reason with each story linked, and no start it never had', async () => {
			await show(held, true, { status: 'ready', writable: true });
			expect(reason()!.textContent!.replace(/\s+/g, ' ').trim()).toBe(hold.reason);
			const links = [...reason()!.querySelectorAll('a')].map((a) => [
				a.textContent,
				a.getAttribute('href')
			]);
			expect(links).toEqual([
				['S-0133', '/items/S-0133'],
				['S-0133', '/items/S-0133']
			]);
			expect(text()).not.toContain('started');
			expect(document.querySelector('[data-testid="agent-dot"]')!.className).toContain(
				'bg-dot-yellow'
			);
		});

		it('links every kind of ID the reason names where it leads (S-1049)', async () => {
			const ids = {
				code: 'after',
				reason: 'held (after): waits for S-1049, which asks TH-1595 under ADR-0017'
			};
			await show(
				{ 'S-0104': { state: 'waiting', why: ids.reason, run: standIn, hold: ids } },
				true,
				{ status: 'ready', writable: true }
			);
			expect(reason()!.textContent!.replace(/\s+/g, ' ').trim()).toBe(ids.reason);
			const links = [...reason()!.querySelectorAll('[data-testid="id-link"]')].map((a) => [
				a.getAttribute('data-id'),
				a.getAttribute('href')
			]);
			expect(links).toEqual([
				['S-1049', '/items/S-1049'],
				['TH-1595', '/threads?thread=TH-1595'],
				['ADR-0017', '/go/ADR-0017']
			]);
		});

		it('shows while the agent action is off, without Start agent', async () => {
			await show(held, false, { status: 'ready', writable: true });
			expect(reason()).not.toBeNull();
			expect(start()).toBeNull();
		});

		it('offers Start agent, which overrides a hold, and Retry for one whose agent failed', async () => {
			await show(held, true, { status: 'ready', writable: true });
			expect(start()).not.toBeNull();
			expect(retry()).toBeNull();
			unmount(c!);
			c = undefined;
			const failedRun = { ...run, ended: '2026-09-23T18:30:00Z', outcome: 'failed' };
			await show({ 'S-0104': { ...held['S-0104'], run: failedRun } }, true, {
				status: 'ready',
				writable: true
			});
			expect(start()).toBeNull();
			expect(retry()).not.toBeNull();
			expect(text()).toContain('agent-S-0104, started 2026-09-23 14:00 EDT');
		});

		it('hands the hold to the page, and stops showing it once flai says it cleared', async () => {
			let got: unknown = 'unset';
			api.mockResolvedValue(answer({ enabled: true, state: { command: '', stories: held } }));
			c = mount(StoryAgent, {
				target: document.body,
				props: {
					story: 'S-0104',
					flow: baselineFlow,
					status: 'ready',
					onhold: (h) => (got = h)
				}
			});
			await settle();
			expect(got).toEqual(hold);
			api.mockResolvedValue(answer({ enabled: true, state: { command: '', stories: {} } }));
			await changed('wip/kanban/stories/S-0104-x.md', 'item');
			await settle();
			expect(reason()).toBeNull();
			expect(got).toBeUndefined();
		});
	});

	// S-0177, ADR-0064: a story in progress that this host has had no agent for
	describe('a story begun elsewhere', () => {
		const button = () =>
			document.querySelector<HTMLButtonElement>('[data-testid="story-agent-start"]');
		const begun = {
			'S-0104': {
				state: 'waiting',
				why: 'begun by agent-S-0104 on another host at 2026-10-01T07:40:00Z; no agent here',
				run: { story: 'S-0104', command: '', agent: 'agent-S-0104', started: '' },
				elsewhere: { by: 'agent-S-0104', at: '2026-10-01T07:40:00Z', agent: 'agent-S-0104' }
			}
		};

		it('says who began it, where, and when, and offers Start agent to a writer', async () => {
			for (const [enabled, props, offered] of [
				[true, { status: 'in-progress', writable: true }, true],
				[true, { status: 'in-progress', writable: false }, false],
				[false, { status: 'in-progress', writable: true }, false]
			] as const) {
				await show(begun, enabled, props);
				expect(text()).toContain(
					'begun by agent-S-0104 on another host at 2026-10-01T07:40:00Z; no agent here'
				);
				expect(text()).not.toContain('started');
				expect(button() !== null, JSON.stringify([enabled, props])).toBe(offered);
				expect(document.querySelector('[data-testid="story-agent-retry"]')).toBeNull();
				unmount(c!);
				c = undefined;
			}
		});

		it('has flai restart it here, and says why when flai refuses', async () => {
			await show(begun, true, { status: 'in-progress', writable: true });
			api.mockImplementation(async (path: string, init?: RequestInit) =>
				init?.method === 'POST'
					? { ok: false, json: async () => ({ error: "S-0104's agent is running (pid 7)" }) }
					: answer({ enabled: true, state: { command: '', stories: begun } })
			);
			button()!.click();
			await settle();
			const post = api.mock.calls.find((call) => (call[1] as RequestInit)?.method === 'POST')!;
			expect(post[0]).toBe('/api/items/S-0104/agent');
			expect(JSON.parse((post[1] as RequestInit).body as string)).toEqual({ action: 'restart' });
			expect(
				document.querySelector('[data-testid="story-agent-retry-error"]')!.textContent
			).toContain("S-0104's agent is running");
			api.mockImplementation(async (path: string, init?: RequestInit) =>
				init?.method === 'POST'
					? { ok: true, json: async () => ({ story: 'S-0104' }) }
					: answer({
							enabled: true,
							state: { command: '', stories: { 'S-0104': { state: 'working', run } } }
						})
			);
			button()!.click();
			await settle();
			expect(text()).toContain('agent working');
			expect(button()).toBeNull();
		});
	});

	describe('its stream (S-0541)', () => {
		const stream = () => document.querySelector<HTMLDetailsElement>('[data-testid="agent-stream"]');
		const serve = (stories: unknown) =>
			api.mockImplementation(async (path: string) =>
				path.startsWith('/api/agent-stream/')
					? answer({
							story: 'S-0104',
							started: run.started,
							from: 0,
							next: 1,
							running: true,
							more: false,
							entries: [{ kind: 'text', text: 'reading the story' }]
						})
					: answer({ enabled: true, state: { command: '', stories } })
			);
		const showStream = async (stories: unknown) => {
			serve(stories);
			c = mount(StoryAgent, {
				target: document.body,
				props: { story: 'S-0104', flow: baselineFlow }
			});
			await settle();
		};

		it('follows the agent below its status, open while it works', async () => {
			await showStream({ 'S-0104': { state: 'working', run } });
			expect(stream()!.open).toBe(true);
			expect(stream()!.textContent).toContain('reading the story');
			expect(api).toHaveBeenCalledWith('/api/agent-stream/S-0104');
		});

		it('leaves the stream closed for an agent that has ended, and shows none for a held story', async () => {
			await showStream({
				'S-0104': { state: 'ended', run: { ...run, ended: '2026-09-23T18:30:00Z' } }
			});
			expect(stream()!.open).toBe(false);
			unmount(c!);
			c = undefined;
			await showStream({
				'S-0104': {
					state: 'held',
					hold: { reason: 'held by S-0001', code: 'overlap' },
					run: { story: 'S-0104' }
				}
			});
			expect(stream()).toBeNull();
		});
	});

	// S-1072: the steps a waiting reason or a failed start names are buttons under its words
	describe('the steps flai names', () => {
		const served = (method: string, params: object, label: string, kind: string) => ({
			method,
			params,
			label,
			follow: { kind, story: 'S-0104' },
			host_action: 'agent',
			enabled: true
		});
		const clear = {
			...served('budget.clear', { provider: 'claude-code me' }, 'Clear the hold', 'answer'),
			host_action: 'budget'
		};
		const startMCP = {
			...served('host.process', { process: 'mcp', action: 'start' }, 'Start the MCP server', 'run'),
			host_action: 'host'
		};
		const startAgent = served('agent.start', { id: 'S-0104' }, 'Start its agent', 'agent');
		const restart = served('agent.restart', { id: 'S-0104' }, 'Restart the agent', 'agent');
		const tried =
			'S-0104 has had its agent since it entered ready (started 2026-09-23T18:00:00Z, failed: ended (exit 1)); it gets another when it is restarted';
		const wait = (actions?: unknown[], why = tried) => ({ why, stories: ['S-0104'], actions });
		const failed = (actions?: unknown[]) => ({
			state: 'failed',
			why: 'ended (exit 1)',
			run: { ...run, ended: '2026-09-23T18:30:00Z', exit: 1, actions }
		});
		const worked = {
			state: 'worked',
			run: { ...run, ended: '2026-09-23T18:30:00Z', outcome: 'worked' }
		};
		const ready = { status: 'ready', writable: true };
		const body = (activity: unknown, waits: unknown[] = []) => ({
			enabled: true,
			state: { command: '', waits, stories: activity ? { 'S-0104': activity } : {} }
		});
		const showSteps = async (
			activity: unknown,
			waits: unknown[],
			props: { status: string; writable: boolean } = ready
		) => {
			api.mockResolvedValue(answer(body(activity, waits)));
			c = mount(StoryAgent, {
				target: document.body,
				props: { story: 'S-0104', flow: baselineFlow, ...props }
			});
			await settle();
		};
		const q = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
		const buttons = () =>
			[...document.querySelectorAll<HTMLButtonElement>('[data-testid="action-button"]')].map(
				(b) => b.textContent
			);
		const asked = () => api.mock.calls.filter(([url]) => url === '/api/host-agent').length;

		it('draws the action of the reason a story with no agent waits for, and asks again once it passed', async () => {
			const why = 'claude-code is held for its budget; S-0104 starts once the hold is cleared';
			await showSteps(undefined, [
				{ why: 'the in-progress limit leaves no room for S-0105', stories: ['S-0105'] },
				wait([clear], why)
			]);
			expect(text()).toContain(`flai serve has started no agent for this story: ${why}`);
			expect(buttons()).toEqual(['Clear the hold']);
			expect(q('story-agent-start')).not.toBeNull();
			const before = asked();
			api.mockImplementation(async (path: string) =>
				path === '/api/actions' ? answer({ data: {} }) : answer(body({ state: 'working', run }))
			);
			q('action-button')!.click();
			await settle();
			const post = api.mock.calls.find(([url]) => url === '/api/actions')!;
			expect(JSON.parse((post[1] as RequestInit).body as string)).toMatchObject({
				method: 'budget.clear',
				params: { provider: 'claude-code me' },
				host_action: 'budget'
			});
			expect(asked()).toBe(before + 1);
			expect(text()).toContain('agent working');
		});

		it('does not ask again for an action that failed, whose button says why', async () => {
			await showSteps(undefined, [wait([clear])]);
			const before = asked();
			api.mockImplementation(async (path: string) =>
				path === '/api/actions'
					? { ok: false, status: 409, json: async () => ({ error: 'no hold on claude-code me' }) }
					: answer(body(undefined, [wait([clear])]))
			);
			q('action-button')!.click();
			await settle();
			expect(q('action-failed')!.textContent).toContain('no hold on claude-code me');
			expect(asked()).toBe(before);
		});

		it("does not show a button's outcome on the next story's page", async () => {
			const waits = [wait([clear]), { ...wait([clear], 'S-0105 is held'), stories: ['S-0105'] }];
			api.mockImplementation(async (path: string) =>
				path === '/api/actions'
					? { ok: false, status: 409, json: async () => ({ error: 'no hold on claude-code me' }) }
					: answer(body(undefined, waits))
			);
			const props = $state({ story: 'S-0104', flow: baselineFlow, ...ready });
			c = mount(StoryAgent, { target: document.body, props });
			await settle();
			q('action-button')!.click();
			await settle();
			expect(q('action-failed')).not.toBeNull();
			props.story = 'S-0105';
			await settle();
			expect(text()).toContain('S-0105 is held');
			expect(buttons()).toEqual(['Clear the hold']);
			expect(q('action-failed')).toBeNull();
		});

		it('leaves the start of its agent to Start agent for a story with no agent', async () => {
			await showSteps(undefined, [wait([startMCP, startAgent])]);
			expect(buttons()).toEqual(['Start the MCP server']);
			expect(q('story-agent-start')).not.toBeNull();
		});

		it("draws a failed start's steps beside Retry, but not the one Retry is", async () => {
			await showSteps(failed([startMCP, startAgent]), []);
			expect(q('story-agent-retry')).not.toBeNull();
			expect(buttons()).toEqual(['Start the MCP server']);
		});

		it('leaves out a restart and the reason that names only it while Retry shows', async () => {
			await showSteps(failed([restart]), [wait([restart])]);
			expect(q('story-agent-retry')).not.toBeNull();
			expect(buttons()).toEqual([]);
			expect(q('story-agent-waiting')).toBeNull();
		});

		it('keeps a reason on a failed run that names another step, or none', async () => {
			await showSteps(failed(), [wait([restart, clear])]);
			expect(q('story-agent-waiting')!.textContent).toContain(tried);
			expect(buttons()).toEqual(['Clear the hold']);
			unmount(c!);
			c = undefined;
			await showSteps(failed(), [wait(undefined, 'the in-progress limit leaves no room')]);
			expect(q('story-agent-waiting')!.textContent).toContain('limit leaves no room');
			expect(buttons()).toEqual([]);
		});

		it('draws Restart the agent where the page has no Retry, once for a run and a reason with it', async () => {
			// an agent that finished has no Retry: its reason, and the step, show under its line
			await showSteps(worked, [wait([restart])]);
			expect(q('story-agent-retry')).toBeNull();
			expect(text()).toContain('agent finished');
			expect(q('story-agent-waiting')!.textContent).toContain(tried);
			expect(buttons()).toEqual(['Restart the agent']);
			unmount(c!);
			c = undefined;
			// a failed one in a state Retry is not offered in
			await showSteps(failed([restart]), [wait([restart])], { status: 'review', writable: true });
			expect(q('story-agent-retry')).toBeNull();
			expect(buttons()).toEqual(['Restart the agent']);
			expect(q('story-agent-waiting')).toBeNull();
		});

		it('puts no Restart the agent in the place of a Retry just pressed', async () => {
			await showSteps(failed([restart]), [wait([restart])]);
			q('story-agent-retry')!.click();
			await settle();
			expect(q('story-agent-retry')).toBeNull();
			expect(buttons()).toEqual([]);
			expect(q('story-agent-waiting')).toBeNull();
		});

		it('gives the reason and no button to a reader', async () => {
			for (const activity of [worked, failed([startMCP])]) {
				await showSteps(activity, [wait([restart])], { status: 'ready', writable: false });
				expect(q('story-agent-waiting')!.textContent).toContain(tried);
				expect(q('actions')).toBeNull();
				unmount(c!);
				c = undefined;
			}
		});

		it('draws the gate, not a button that runs, for a step whose host action is off', async () => {
			await showSteps(failed([{ ...startMCP, enabled: false }]), []);
			expect(q('action-off')!.textContent!.replace(/\s+/g, ' ')).toContain(
				'Start the MCP server needs the host host action, which is off for this project.'
			);
			expect(buttons()).not.toContain('Start the MCP server');
		});
	});
});
