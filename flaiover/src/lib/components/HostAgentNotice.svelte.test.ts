import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import HostAgentNotice from './HostAgentNotice.svelte';
import type { HostAgent } from '$lib/activity';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string>) =>
		route.replace(/\[(\w+)\]/g, (_, k: string) => params[k])
}));

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const answer = (body: unknown) => ({ ok: true, json: async () => body });
const notice = () => document.querySelector<HTMLElement>('[data-testid="host-agent"]');
const text = () => notice()!.textContent!.replace(/\s+/g, ' ');
// S-1054: the ID links the notice draws, each as its text and its href
const idLinks = () =>
	[...notice()!.querySelectorAll<HTMLAnchorElement>('[data-testid="id-link"]')].map((a) => [
		a.textContent,
		a.getAttribute('href')
	]);
const toggle = () => document.querySelector<HTMLButtonElement>('[data-testid="host-agent-toggle"]');
const run = {
	story: 'S-0079',
	command: 'claude',
	agent: 'builder',
	pid: 4242,
	started: '2026-09-20T16:00:00Z'
};

describe('HostAgentNotice (S-0079)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
		localStorage.clear();
	});
	const show = async (body: unknown) => {
		api.mockResolvedValue(answer(body));
		c = mount(HostAgentNotice, { target: document.body, props: {} });
		await settle();
	};

	it('says nothing while the operator has not enabled it, or nothing has happened', async () => {
		await show({ enabled: false, state: { command: 'claude', running: run } });
		expect(api).toHaveBeenCalledWith('/api/host-agent');
		expect(notice()).toBeNull();
		// with the agent host action off there is no notice, so no Stop the agent nor its gate either
		expect(document.querySelector('[data-testid="actions"]')).toBeNull();
		unmount(c!);
		c = undefined;
		await show({ enabled: true, state: { command: 'claude' } });
		expect(notice()).toBeNull();
	});

	it('says that an agent was started, for which story, by which command, as whom, and when', async () => {
		await show({ enabled: true, state: { command: 'claude', running: run } });
		// S-0329: started at 16:00 UTC, shown in the local zone, New York's under test
		expect(text()).toContain('Agent started for S-0079 by claude as builder, 2026-09-20 12:00 EDT');
		expect(idLinks()).toEqual([['S-0079', '/items/S-0079']]);
		expect(text()).not.toContain('UTC');
		// S-1037: it names no command for the operator; its buttons collapse it and stop the agent
		expect(text()).not.toContain('done on the host');
		expect(text()).not.toContain('flai serve');
		expect(toggle()).not.toBeNull();
		expect(
			[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent)
		).toEqual(['Stop the agent']);
		expect(document.querySelectorAll('button')).toHaveLength(2);
	});

	it('says when a command could not be started, and why a ready story waits', async () => {
		await show({
			enabled: true,
			state: {
				command: 'claude',
				last: { ...run, error: 'claude: executable file not found in $PATH' },
				waiting: 'the in-progress limit leaves no room to pull a story'
			}
		});
		expect(document.querySelector('[data-testid="host-agent-failed"]')!.textContent).toContain(
			'executable file not found'
		);
		expect(text()).toContain('not found in $PATH (2026-09-20 12:00 EDT)');
		expect(text()).toContain('No agent could be started for S-0079: claude');
		expect(idLinks()).toEqual([['S-0079', '/items/S-0079']]);
		expect(text()).not.toContain('UTC');
		// S-1037: in place of a command for the operator, the page that sets the agent's command
		expect(text()).not.toContain('flai serve agent set');
		expect(text()).not.toContain('on the host with');
		const set = document.querySelector('[data-testid="host-agent-set-command"]')!;
		expect(set.getAttribute('href')).toBe('/settings/harnesses');
		expect(text()).toContain("Set the agent's command on the Harnesses page.");
		// no agent is running, so nothing to stop
		expect(document.querySelector('[data-testid="host-agent-stop"]')).toBeNull();
		expect(document.querySelector('[data-testid="host-agent-waiting"]')!.textContent).toContain(
			'leaves no room'
		);
	});

	it('says when the last one ended', async () => {
		await show({
			enabled: true,
			state: { command: 'claude', last: { ...run, ended: '2026-09-20T16:30:00Z', exit: 2 } }
		});
		expect(text()).toContain('Agent ended');
		expect(text()).toContain(
			'by claude 2026-09-20 12:00 EDT ended 2026-09-20 12:30 EDT with exit code 2'
		);
		expect(text()).toContain('the one started for S-0079 by claude');
		expect(idLinks()).toEqual([['S-0079', '/items/S-0079']]);
		expect(text()).not.toContain('UTC');
	});

	it('says why a ready story waits when no agent has run', async () => {
		await show({ enabled: true, state: { command: 'claude', waiting: 'S-0150 waits for room' } });
		expect(text()).toContain('A ready story is waiting: S-0150 waits for room.');
	});

	it('links every kind of ID a waiting reason names where it leads (S-1049)', async () => {
		const waiting = 'S-1049 waits for an answer to TH-1595 under ADR-0017';
		await show({ enabled: true, state: { command: 'claude', waiting } });
		expect(text()).toContain(`A ready story is waiting: ${waiting}.`);
		const links = [...notice()!.querySelectorAll('[data-testid="id-link"]')].map((a) => [
			a.getAttribute('data-id'),
			a.getAttribute('href')
		]);
		expect(links).toEqual([
			['S-1049', '/items/S-1049'],
			['TH-1595', '/threads?thread=TH-1595'],
			['ADR-0017', '/go/ADR-0017']
		]);
	});

	// ADR-0261: a waiting reason or a failed start links the settings page it names, and its stories
	it('links the settings pages and the stories a waiting reason and a failed start name', async () => {
		await show({
			enabled: true,
			state: {
				command: '',
				last: {
					...run,
					error:
						"S-0079's harness is the host's command, and none is set for this project: set it on the dashboard's Harnesses page, /settings/harnesses, or with flai serve agent set -- <program> [args...]"
				},
				waiting:
					'S-0150 names harness nope, which flai cannot start: set the default agent on /settings/agents'
			}
		});
		const links = [
			...notice()!.querySelectorAll<HTMLAnchorElement>('[data-testid="host-agent-settings-link"]')
		].map((a) => [a.textContent, a.getAttribute('href')]);
		expect(links).toEqual([
			['/settings/harnesses', '/settings/harnesses'],
			['/settings/agents', '/settings/agents']
		]);
		expect(notice()!.querySelector('a[href="/items/S-0150"]')!.textContent).toBe('S-0150');
		expect(text()).toContain(
			'A ready story is waiting: S-0150 names harness nope, which flai cannot start: set the default agent on /settings/agents.'
		);
	});

	// S-1037 (ADR-0402): a running agent's Stop the agent runs agent.stop for its story, after asking
	it('stops the running agent through agent.stop once the operator says yes', async () => {
		api.mockImplementation(async (url: string) =>
			url === '/api/actions'
				? answer({ request_id: 'r', data: { stopped: true } })
				: answer({ enabled: true, state: { command: 'claude' } })
		);
		c = mount(HostAgentNotice, {
			target: document.body,
			props: { status: { enabled: true, state: { command: 'claude', running: run } } }
		});
		await settle();
		const stop = document.querySelector<HTMLButtonElement>(
			'[data-testid="host-agent-stop"] [data-testid="action-button"]'
		)!;
		expect(stop.textContent).toBe('Stop the agent');
		stop.click();
		await settle();
		// stopping cannot be undone, so it asks first and posts nothing until yes
		expect(document.querySelector('[data-testid="action-confirm"]')!.textContent).toContain(
			"Stop S-0079's agent?"
		);
		expect(api.mock.calls.some(([url]) => url === '/api/actions')).toBe(false);
		document.querySelector<HTMLButtonElement>('[data-testid="action-confirm-yes"]')!.click();
		await settle();
		const posted = api.mock.calls.find(([url]) => url === '/api/actions')!;
		const body = JSON.parse((posted[1] as { body: string }).body);
		expect(body).toMatchObject({
			method: 'agent.stop',
			params: { id: 'S-0079' },
			host_action: 'agent'
		});
		expect(typeof body.request_id).toBe('string');
	});

	it('offers no Stop the agent once the agent has ended', async () => {
		await show({
			enabled: true,
			state: { command: 'claude', last: { ...run, ended: '2026-09-20T16:30:00Z', exit: 0 } }
		});
		expect(document.querySelector('[data-testid="host-agent-stop"]')).toBeNull();
		expect(text()).not.toContain('done on the host');
	});

	// S-0104: the board asks once and shares the answer with its cards
	it('shows what it is given without asking for itself', async () => {
		c = mount(HostAgentNotice, {
			target: document.body,
			props: { status: { enabled: true, state: { command: 'claude', running: run } } }
		});
		await settle();
		expect(api).not.toHaveBeenCalled();
		expect(text()).toContain('Agent started for S-0079 by claude as builder');
	});

	// S-1072 (I-0563): each waiting reason and a failed start with the steps it names as buttons
	describe('the steps flai names', () => {
		const restart = (story = 'S-0079', enabled = true) => ({
			method: 'agent.restart',
			params: { id: story },
			label: 'Restart the agent',
			follow: { kind: 'agent', story },
			host_action: 'agent',
			enabled
		});
		const noRoom = 'the in-progress limit leaves no room for S-0150';
		const tried = (story: string) =>
			`${story} has had its agent since it entered ready; it gets another when it is restarted`;
		const wait = (story: string, why: string, actions?: unknown[]) => ({
			why,
			stories: [story],
			actions
		});
		const joined = (waits: { why: string }[]) => waits.map((w) => w.why).join('; ');
		const state = (waits: ReturnType<typeof wait>[], last?: object) => ({
			command: 'claude',
			waits,
			waiting: joined(waits),
			...(last ? { last: { ...run, ...last } } : {})
		});
		const lines = () => [
			...document.querySelectorAll<HTMLElement>('[data-testid="host-agent-waiting"] li')
		];
		const buttons = (within: ParentNode = document) =>
			[...within.querySelectorAll<HTMLButtonElement>('[data-testid="action-button"]')].map(
				(b) => b.textContent
			);
		const words = (el: Element) => el.textContent!.replace(/\s+/g, ' ').trim();

		it('lists each reason on its own line, with the button under the one that names it', async () => {
			const waits = [wait('S-0150', noRoom), wait('S-0151', tried('S-0151'), [restart('S-0151')])];
			// both where only the waiting shows and under what the last agent did
			for (const last of [undefined, { ended: '2026-09-20T16:30:00Z', exit: 0 }]) {
				await show({ enabled: true, state: state(waits, last) });
				expect(text()).toContain('A ready story is waiting:');
				expect(lines()).toHaveLength(2);
				expect(words(lines()[0])).toBe(`${noRoom}.`);
				expect(buttons(lines()[0])).toEqual([]);
				expect(words(lines()[1])).toContain(`${tried('S-0151')}.`);
				expect(buttons(lines()[1])).toEqual(['Restart the agent']);
				expect(lines()[1].querySelector('a[href="/items/S-0151"]')).not.toBeNull();
				unmount(c!);
				c = undefined;
			}
		});

		it('restarts the agent of a failed start, and asks flai again once that passed', async () => {
			await show({
				enabled: true,
				state: state([], { error: 'its flai serve stopped', actions: [restart()] })
			});
			expect(document.querySelector('[data-testid="host-agent-set-command"]')).not.toBeNull();
			expect(buttons()).toEqual(['Restart the agent']);
			const again = { ...run, started: '2026-09-20T17:00:00Z' };
			api.mockImplementation(async (url: string) => {
				if (url === '/api/actions') return answer({ request_id: 'r', data: { started: true } });
				if (url.startsWith('/api/actions?'))
					return answer({ state: 'ended', outcome: 'done', started: again.started });
				return answer({ enabled: true, state: { command: 'claude', running: again } });
			});
			document.querySelector<HTMLButtonElement>('[data-testid="action-button"]')!.click();
			await settle();
			const posted = api.mock.calls.find(([url]) => url === '/api/actions')!;
			expect(JSON.parse((posted[1] as { body: string }).body)).toMatchObject({
				method: 'agent.restart',
				params: { id: 'S-0079' },
				host_action: 'agent'
			});
			await vi.waitFor(() => expect(text()).toContain('Agent started for S-0079'));
		});

		it('draws a step once when a reason names the one the failed start draws', async () => {
			await show({
				enabled: true,
				state: state(
					[
						wait('S-0079', tried('S-0079'), [restart()]),
						wait('S-0151', tried('S-0151'), [restart('S-0151')])
					],
					{ error: 'its flai serve stopped', actions: [restart()] }
				)
			});
			expect(words(lines()[0])).toBe(`${tried('S-0079')}.`);
			expect(buttons(lines()[1])).toEqual(['Restart the agent']);
			expect(buttons()).toHaveLength(2);
		});

		it('draws the gate, not the button, for a step whose host action is off', async () => {
			await show({
				enabled: true,
				state: state([wait('S-0151', tried('S-0151'), [restart('S-0151', false)])])
			});
			expect(words(document.querySelector('[data-testid="action-off"]')!)).toContain(
				'Restart the agent needs the agent host action'
			);
			expect(buttons()).not.toContain('Restart the agent');
		});

		it('shows the joined string of an older flai as one, with no button', async () => {
			const waiting = `${noRoom}; ${tried('S-0151')}`;
			for (const last of [undefined, { ...run, ended: '2026-09-20T16:30:00Z', exit: 0 }]) {
				await show({ enabled: true, state: { command: 'claude', waiting, last } });
				expect(text()).toContain(`A ready story is waiting: ${waiting}.`);
				expect(lines()).toHaveLength(0);
				expect(buttons()).toEqual([]);
				unmount(c!);
				c = undefined;
			}
		});

		it("stays collapsed when only an action's enabled changes, and opens for a reason", async () => {
			const status = (enabled: boolean, why = tried('S-0151')): HostAgent => ({
				enabled: true,
				state: state([wait('S-0151', why, [restart('S-0151', enabled)])], {
					error: 'its flai serve stopped',
					actions: [restart('S-0079', enabled)]
				})
			});
			const props = $state({ status: status(true) });
			c = mount(HostAgentNotice, { target: document.body, props });
			await settle();
			toggle()!.click();
			await settle();
			expect(text().trim()).toBe('▸No agent could be started');
			props.status = status(false);
			await settle();
			expect(toggle()!.getAttribute('aria-expanded')).toBe('false');
			props.status = status(false, 'S-0151 waits for room');
			await settle();
			expect(toggle()!.getAttribute('aria-expanded')).toBe('true');
			expect(words(lines()[0])).toContain('S-0151 waits for room.');
		});

		it("keeps a button's outcome with its reason when the reason before it goes", async () => {
			const first = wait('S-0150', tried('S-0150'), [restart('S-0150')]);
			const second = wait('S-0151', tried('S-0151'), [restart('S-0151')]);
			const props = $state({
				status: { enabled: true, state: state([first, second]) } as HostAgent
			});
			api.mockResolvedValue({ ok: false, status: 409, json: async () => ({ error: 'no room' }) });
			c = mount(HostAgentNotice, { target: document.body, props });
			await settle();
			lines()[0].querySelector<HTMLButtonElement>('[data-testid="action-button"]')!.click();
			await vi.waitFor(() =>
				expect(lines()[0].querySelector('[data-testid="action-failed"]')).not.toBeNull()
			);
			props.status = { enabled: true, state: state([second]) };
			await settle();
			expect(lines()).toHaveLength(1);
			expect(document.querySelector('[data-testid="action-failed"]')).toBeNull();
		});
	});

	// S-0150: the caret collapses the notice to its bold title, and a new status opens it again
	describe('collapsing', () => {
		const given = (state: HostAgent['state']): HostAgent => ({ enabled: true, state });
		const mountWith = async (status: HostAgent) => {
			c = mount(HostAgentNotice, { target: document.body, props: { status } });
			await settle();
		};
		const click = async () => {
			toggle()!.click();
			await settle();
		};

		it('collapses to its title and expands again', async () => {
			await mountWith(given({ command: 'claude', running: run }));
			expect(toggle()!.getAttribute('aria-expanded')).toBe('true');
			await click();
			expect(toggle()!.getAttribute('aria-expanded')).toBe('false');
			expect(text().trim()).toBe('▸Agent started');
			await click();
			expect(toggle()!.getAttribute('aria-expanded')).toBe('true');
			expect(text()).toContain('Agent started for S-0079 by claude as builder');
		});

		it('keeps the collapse across a reload and an equal answer', async () => {
			await mountWith(given({ command: 'claude', running: run }));
			await click();
			unmount(c!);
			// the board's 15 s re-ask hands over a fresh object that says the same
			await mountWith(given({ command: 'claude', running: { ...run } }));
			expect(toggle()!.getAttribute('aria-expanded')).toBe('false');
			expect(text().trim()).toBe('▸Agent started');
		});

		it('opens again when the status changes', async () => {
			const props = $state({ status: given({ command: 'claude', running: run }) });
			c = mount(HostAgentNotice, { target: document.body, props });
			await settle();
			await click();
			expect(toggle()!.getAttribute('aria-expanded')).toBe('false');
			props.status = given({ command: 'claude', running: { ...run } });
			await settle();
			expect(toggle()!.getAttribute('aria-expanded')).toBe('false');
			props.status = given({
				command: 'claude',
				last: { ...run, ended: '2026-09-20T16:30:00Z', exit: 0 }
			});
			await settle();
			expect(toggle()!.getAttribute('aria-expanded')).toBe('true');
			expect(text()).toContain('Agent ended: the one started for S-0079');
			// and the old status coming back does not collapse it again
			props.status = given({ command: 'claude', running: run });
			await settle();
			expect(toggle()!.getAttribute('aria-expanded')).toBe('true');
		});

		it('collapses a failure to its title', async () => {
			await mountWith(given({ command: 'claude', last: { ...run, error: 'not found' } }));
			await click();
			expect(text().trim()).toBe('▸No agent could be started');
		});
	});
});
