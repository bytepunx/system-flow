import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import AgentStream from './AgentStream.svelte';
import type { AgentStreamRead } from '$lib/activity';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

// Microtask turns only: the tests that fake setTimeout step the stream's own timers themselves.
const settle = async () => {
	for (let i = 0; i < 20; i++) await Promise.resolve();
	flushSync();
};
const answer = (body: unknown) => ({ ok: true, status: 200, json: async () => body });
const refusal = (status: number, error: string) => ({
	ok: false,
	status,
	statusText: 'x',
	json: async () => ({ error })
});
const read = (over: Partial<AgentStreamRead>): AgentStreamRead => ({
	story: 'S-0142',
	agent: 'agent-S-0142',
	started: '2026-09-29T05:42:53Z',
	running: true,
	from: 0,
	next: 100,
	size: 100,
	entries: [],
	...over
});
const box = () => document.querySelector<HTMLDetailsElement>('[data-testid="agent-stream"]')!;
const lines = () =>
	[...box().querySelectorAll('li')].map((li) => li.textContent!.replace(/\s+/g, ' ').trim());

/** Each artifact ID drawn as a link within an element, with where it leads (S-1083). */
const idLinks = (within: ParentNode | null) =>
	[...within!.querySelectorAll('[data-testid="id-link"]')].map((a) => [
		a.textContent,
		a.getAttribute('href')
	]);

describe('AgentStream (S-0142)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.useRealTimers();
		document.body.innerHTML = '';
	});
	const show = async (props: { started?: string; open?: boolean; log?: string } = {}) => {
		c = mount(AgentStream, {
			target: document.body,
			props: { story: 'S-0142', started: '2026-09-29T05:42:53Z', ...props }
		});
		await settle();
	};

	it("links the run's log for the entries it no longer keeps, and a log flai's refusal names (S-0785)", async () => {
		const log = '/home/op/.flai/serve/agents/flow-S-0142-20260929T054253Z.log';
		api.mockResolvedValueOnce(
			answer(read({ from: 4000, running: false, entries: [{ kind: 'text', text: 'Done.' }] }))
		);
		await show({ log });
		expect(lines()[0]).toBe("… earlier entries are in the agent's log");
		const link = box().querySelector<HTMLAnchorElement>(
			'[data-testid="agent-stream-earlier"] [data-testid="log-link"]'
		)!;
		expect(link.textContent).toBe("the agent's log");
		expect(new URL(link.href).pathname).toBe('/ops/log');
		expect(new URL(link.href).searchParams.get('path')).toBe(log);
		unmount(c!);
		c = undefined;
		document.body.innerHTML = '';
		api.mockResolvedValueOnce(refusal(404, `no stream: the log ${log} is gone`));
		await show({ log });
		const alert = document.querySelector<HTMLElement>('[role="alert"]')!;
		expect(alert.textContent).toBe(`no stream: the log ${log} is gone`);
		expect(alert.querySelector<HTMLAnchorElement>('[data-testid="log-link"]')!.dataset.path).toBe(
			log
		);
	});

	it('shows what the agent said and did, and reads on from where it stopped while it runs', async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
		api.mockResolvedValueOnce(
			answer(
				read({
					from: 4000,
					entries: [
						{ kind: 'text', text: 'Priming the session.' },
						{ kind: 'tool', tool: 'Bash', text: 'List files' },
						{ kind: 'result', text: 'no such file', error: true }
					]
				})
			)
		);
		await show();
		expect(api).toHaveBeenCalledWith('/api/agent-stream/S-0142');
		expect(lines()).toEqual([
			"… earlier entries are in the agent's log on the host",
			'Priming the session.',
			'▸ Bash List files',
			'↳ no such file'
		]);
		expect(box().querySelector('[data-kind="result"]')!.className).toContain('text-danger');
		expect(box().dataset.running).toBe('true');
		expect(box().textContent).toContain('live');

		// two seconds later it asks from the offset the last read gave, and appends
		api.mockResolvedValueOnce(
			answer(
				read({
					from: 100,
					next: 180,
					running: false,
					entries: [{ kind: 'end', text: 'session ended (success)' }]
				})
			)
		);
		await vi.advanceTimersByTimeAsync(2000);
		await settle();
		expect(api).toHaveBeenLastCalledWith('/api/agent-stream/S-0142?after=100');
		expect(lines().at(-1)).toBe('end session ended (success)');
		expect(lines()).toHaveLength(5);
		// the agent has ended: nothing more is asked
		await vi.advanceTimersByTimeAsync(10000);
		expect(api).toHaveBeenCalledTimes(2);
		expect(box().dataset.running).toBe('false');
	});

	it("follows a planner's run for an item with ?plan, reading on from where it stopped (S-0259)", async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
		api.mockResolvedValueOnce(
			answer(
				read({
					story: '',
					item: 'E-0016',
					agent: 'planner',
					entries: [{ kind: 'text', text: 'Reading the epic.' }]
				})
			)
		);
		c = mount(AgentStream, {
			target: document.body,
			props: { story: 'E-0016', started: '2026-09-29T05:42:53Z', plan: true }
		});
		await settle();
		expect(api).toHaveBeenCalledWith('/api/agent-stream/E-0016?plan');
		expect(lines()).toEqual(['Reading the epic.']);
		expect(box().querySelector('ol')!.getAttribute('aria-label')).toBe(
			'what the planner for E-0016 said and did'
		);

		api.mockResolvedValueOnce(
			answer(read({ story: '', item: 'E-0016', from: 100, next: 150, running: false }))
		);
		await vi.advanceTimersByTimeAsync(2000);
		await settle();
		expect(api).toHaveBeenLastCalledWith('/api/agent-stream/E-0016?plan&after=100');
	});

	it("follows a strategic role's newest run with ?role, whatever the path names (S-0228)", async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
		api.mockResolvedValueOnce(
			answer(
				read({
					story: '',
					agent: 'orchestrator',
					from: 4000,
					entries: [{ kind: 'text', text: 'Ordering the ready column.' }]
				})
			)
		);
		c = mount(AgentStream, {
			target: document.body,
			props: { story: 'orchestrator', started: '2026-09-29T05:42:53Z', role: 'orchestrate' }
		});
		await settle();
		expect(api).toHaveBeenCalledWith('/api/agent-stream/orchestrator?role=orchestrate');
		expect(lines()).toEqual([
			"… earlier entries are in the orchestrator's log on the host",
			'Ordering the ready column.'
		]);
		expect(box().querySelector('ol')!.getAttribute('aria-label')).toBe(
			'what the orchestrator said and did'
		);

		api.mockResolvedValueOnce(answer(read({ story: '', from: 100, next: 150, running: false })));
		await vi.advanceTimersByTimeAsync(2000);
		await settle();
		expect(api).toHaveBeenLastCalledWith(
			'/api/agent-stream/orchestrator?role=orchestrate&after=100'
		);
		unmount(c);

		document.body.innerHTML = '';
		api.mockResolvedValueOnce(answer(read({ story: '', agent: 'analyzer', running: false })));
		c = mount(AgentStream, {
			target: document.body,
			props: { story: 'analyzer', started: '2026-09-29T05:42:53Z', role: 'analyze' }
		});
		await settle();
		expect(api).toHaveBeenLastCalledWith('/api/agent-stream/analyzer?role=analyze');
		expect(box().querySelector('ol')!.getAttribute('aria-label')).toBe(
			'what the analyzer said and did'
		);
	});

	it('reads on at once while the log has more, and starts over for another run', async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
		api
			.mockResolvedValueOnce(answer(read({ more: true, entries: [{ kind: 'text', text: 'one' }] })))
			.mockResolvedValueOnce(
				answer(read({ from: 100, next: 200, entries: [{ kind: 'text', text: 'two' }] }))
			);
		await show();
		await vi.advanceTimersByTimeAsync(1);
		await settle();
		expect(api).toHaveBeenNthCalledWith(2, '/api/agent-stream/S-0142?after=100');
		expect(lines()).toEqual(['one', 'two']);

		// the story's agent was started again: the offset means nothing in its log
		api
			.mockResolvedValueOnce(
				answer(read({ started: '2026-09-29T06:00:00Z', from: 200, next: 200, entries: [] }))
			)
			.mockResolvedValueOnce(
				answer(
					read({
						started: '2026-09-29T06:00:00Z',
						entries: [{ kind: 'session', text: 'session started' }]
					})
				)
			);
		await vi.advanceTimersByTimeAsync(2000);
		await settle();
		await vi.advanceTimersByTimeAsync(1);
		await settle();
		expect(api).toHaveBeenNthCalledWith(4, '/api/agent-stream/S-0142');
		expect(lines()).toEqual(['session session started']);
	});

	it('links the IDs an entry names, and keeps its white space (S-1083)', async () => {
		const log = '.flai-cache/agents/S-0142/run.log';
		const entries: AgentStreamRead['entries'] = [
			{ kind: 'text', text: '  Read S-0009:\n\n    - TH-0001  asks\n\t- ADR-0402\n' },
			{ kind: 'tool', tool: 'Bash', text: `flai show T-0001 > ${log}` },
			{ kind: 'result', text: 'S-0009 not found', error: true },
			{ kind: 'text', text: 'nothing to link' }
		];
		api.mockResolvedValueOnce(answer(read({ running: false, entries })));
		await show();
		const rows = [...box().querySelectorAll('li')];
		expect(rows[0].textContent).toBe(entries[0].text);
		expect(rows[0].className).toContain('whitespace-pre-wrap');
		expect(idLinks(rows[0])).toEqual([
			['S-0009', '/items/S-0009'],
			['TH-0001', '/threads?thread=TH-0001'],
			['ADR-0402', '/go/ADR-0402']
		]);
		expect(rows[1].textContent).toBe(`▸ Bash\u00a0${entries[1].text}`);
		expect(idLinks(rows[1])).toEqual([['T-0001', '/items/T-0001']]);
		expect(rows[1].querySelector('[data-testid="log-link"]')!.textContent).toBe(log);
		expect(rows[2].className).toContain('text-danger');
		expect(rows[2].textContent).toBe('↳\u00a0S-0009 not found');
		expect(idLinks(rows[2])).toEqual([['S-0009', '/items/S-0009']]);
		expect(rows[3].textContent).toBe('nothing to link');
		expect(idLinks(rows[3])).toEqual([]);
		expect(document.querySelector('button a, a a, summary a')).toBeNull();
	});

	it('leaves an ID where flai cut the entry as text (S-1083)', async () => {
		const text = 'S-0009 waits for S-108…';
		api.mockResolvedValueOnce(answer(read({ running: false, entries: [{ kind: 'text', text }] })));
		await show();
		const row = box().querySelector('li')!;
		expect(row.textContent).toBe(text);
		expect(idLinks(row)).toEqual([['S-0009', '/items/S-0009']]);
	});

	it('shows an agent that has ended once, closed when told', async () => {
		api.mockResolvedValueOnce(
			answer(read({ running: false, entries: [{ kind: 'output', text: 'Error: no API key' }] }))
		);
		await show({ open: false });
		expect(box().open).toBe(false);
		expect(lines()).toEqual(['output Error: no API key']);
		expect(box().textContent).not.toContain('live');
		await settle();
		expect(api).toHaveBeenCalledTimes(1);
	});

	it('keeps what it shows when the page passes the same story and run again (S-0178)', async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
		// the page passes them from objects it makes anew on every reload
		const page = $state({ given: { story: 'S-0142', started: '2026-09-29T05:42:53Z' } });
		c = mount(AgentStream, {
			target: document.body,
			props: {
				get story() {
					return page.given.story;
				},
				get started() {
					return page.given.started;
				}
			}
		});
		api.mockResolvedValueOnce(answer(read({ entries: [{ kind: 'text', text: 'one' }] })));
		await settle();
		expect(lines()).toEqual(['one']);

		page.given = { ...page.given };
		await settle();
		expect(api).toHaveBeenCalledTimes(1);
		expect(lines()).toEqual(['one']);

		// another run starts over from the tail
		api.mockResolvedValueOnce(
			answer(read({ started: '2026-09-29T06:00:00Z', entries: [{ kind: 'text', text: 'again' }] }))
		);
		page.given = { ...page.given, started: '2026-09-29T06:00:00Z' };
		await settle();
		expect(api).toHaveBeenCalledTimes(2);
		expect(api).toHaveBeenLastCalledWith('/api/agent-stream/S-0142');
		expect(lines()).toEqual(['again']);
	});

	it('follows an append at the end of the box and stays where the reader scrolled away (S-0178)', async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
		api.mockResolvedValueOnce(answer(read({ entries: [{ kind: 'text', text: 'one' }] })));
		await show();
		// jsdom lays nothing out: each line is 100 high in a box 50 high, scrolled to its end
		const ol = box().querySelector('ol')!;
		Object.defineProperty(ol, 'scrollHeight', {
			configurable: true,
			get: () => 100 * ol.querySelectorAll('li').length
		});
		Object.defineProperty(ol, 'clientHeight', { configurable: true, value: 50 });
		Object.defineProperty(ol, 'scrollTop', { configurable: true, writable: true, value: 50 });

		api.mockResolvedValueOnce(
			answer(read({ from: 100, next: 200, entries: [{ kind: 'text', text: 'two' }] }))
		);
		await vi.advanceTimersByTimeAsync(2000);
		await settle();
		expect(lines()).toEqual(['one', 'two']);
		expect(ol.scrollTop).toBe(200);

		// the reader scrolls up: the next append leaves the box where it is
		ol.scrollTop = 0;
		api.mockResolvedValueOnce(
			answer(read({ from: 200, next: 300, entries: [{ kind: 'text', text: 'three' }] }))
		);
		await vi.advanceTimersByTimeAsync(2000);
		await settle();
		expect(lines()).toEqual(['one', 'two', 'three']);
		expect(ol.scrollTop).toBe(0);
	});

	it('opens when told and leaves closing to the reader (S-0178)', async () => {
		const page = $state({ given: { open: false } });
		c = mount(AgentStream, {
			target: document.body,
			props: {
				story: 'S-0142',
				started: '2026-09-29T05:42:53Z',
				get open() {
					return page.given.open;
				}
			}
		});
		api.mockResolvedValue(answer(read({ running: false })));
		await settle();
		expect(box().open).toBe(false);

		page.given.open = true;
		flushSync();
		expect(box().open).toBe(true);

		// the reader closes it, and the page passing the same again does not reopen it
		box().open = false;
		box().dispatchEvent(new Event('toggle'));
		page.given = { open: true };
		flushSync();
		expect(box().open).toBe(false);

		// the reader opens it and the agent ends: it stays open under the reader
		box().open = true;
		box().dispatchEvent(new Event('toggle'));
		page.given.open = false;
		flushSync();
		expect(box().open).toBe(true);
	});

	it('says what flai answered when it cannot read, and tries again unless there is no agent', async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
		api.mockResolvedValueOnce(refusal(500, 'method not found: agent.stream'));
		await show();
		expect(box().querySelector('[role="alert"]')!.textContent).toBe(
			'method not found: agent.stream'
		);
		expect(lines()).toEqual([]);
		api.mockResolvedValueOnce(answer(read({ entries: [{ kind: 'text', text: 'back' }] })));
		await vi.advanceTimersByTimeAsync(10000);
		await settle();
		expect(box().querySelector('[role="alert"]')).toBeNull();
		expect(lines()).toEqual(['back']);
		unmount(c!);
		c = undefined;
		document.body.innerHTML = '';

		api.mockReset();
		api.mockResolvedValueOnce(refusal(404, 'flai serve has started no agent for S-0142'));
		await show();
		expect(box().querySelector('[role="alert"]')!.textContent).toContain('no agent');
		await vi.advanceTimersByTimeAsync(30000);
		expect(api).toHaveBeenCalledTimes(1);
	});
});
