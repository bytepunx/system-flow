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
		expect(text()).not.toContain('UTC');
	});

	it('says why a ready story waits when no agent has run', async () => {
		await show({ enabled: true, state: { command: 'claude', waiting: 'S-0150 waits for room' } });
		expect(text()).toContain('A ready story is waiting: S-0150 waits for room.');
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
