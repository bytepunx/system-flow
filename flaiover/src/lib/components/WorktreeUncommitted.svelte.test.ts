import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { Action } from '$lib/actions';
import WorktreeUncommitted from './WorktreeUncommitted.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(?:\.\.\.)?(\w+)\]/g, (_, k: string) => params[k] ?? '')
}));

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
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

// S-0140, I-0562: the box has an agent commit the worktree's work, and a refused start draws what
// flai sends with it.
describe('WorktreeUncommitted', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});
	const press = async (answer: unknown) => {
		api.mockResolvedValue(answer);
		c = mount(WorktreeUncommitted, {
			target: document.body,
			props: { id: 'S-0104', paths: ['flai/cmd/root.go'], branch: 'story/S-0104' }
		});
		document
			.querySelector<HTMLButtonElement>('[data-testid="worktree-uncommitted"] button')!
			.click();
		await settle();
	};
	const refused = (body: unknown) =>
		press({ ok: false, status: 500, statusText: 'Internal Server Error', json: async () => body });

	it('asks flai for an agent that commits them, and says it is at work', async () => {
		await press({ ok: true, json: async () => ({ agent: 'agent-S-0104', pid: 42 }) });
		expect(api).toHaveBeenCalledWith(
			'/api/items/S-0104/agent',
			expect.objectContaining({ method: 'POST', body: JSON.stringify({ action: 'commit' }) })
		);
		expect(document.querySelector('[role="status"]')!.textContent).toContain(
			'agent-S-0104 is committing them (pid 42)'
		);
		expect(q('refusal')).toBeNull();
	});

	it('draws the reason and Why of a step kept to a shell', async () => {
		await refused({ error: 'could not be started: ROUTER_KEY is unset', ...shellStep });
		expect(q('refusal-message')!.textContent).toBe('could not be started: ROUTER_KEY is unset.');
		expect(q('refusal-reason')!.textContent).toBe(`${shellStep.reason}.`);
		expect(q('refusal-why')!.getAttribute('href')).toBe(why);
		expect(labels()).toEqual([]);
	});

	it('draws a button beside the step kept to a shell', async () => {
		const deny: Action = {
			method: 'settings.harness',
			params: { name: 'opencode', deny_protected: true },
			label: 'Deny the protected paths on opencode',
			follow: { kind: 'answer' }
		};
		await refused({ error: 'opencode cannot ask', actions: [deny], ...shellStep });
		expect(labels()).toEqual([deny.label]);
		expect(q('refusal-reason')!.textContent).toBe(`${shellStep.reason}.`);
	});

	it('draws a refusal with neither as its message alone, and a request that failed', async () => {
		await refused({ error: 'S-0104 has no worktree.' });
		expect(q('refusal')!.textContent!.trim()).toBe('S-0104 has no worktree.');
		unmount(c!);
		c = undefined;
		api.mockReset();
		api.mockRejectedValue(new Error('Failed to fetch'));
		c = mount(WorktreeUncommitted, {
			target: document.body,
			props: { id: 'S-0104', paths: ['flai/cmd/root.go'] }
		});
		document
			.querySelector<HTMLButtonElement>('[data-testid="worktree-uncommitted"] button')!
			.click();
		await settle();
		expect(q('refusal')!.textContent!.trim()).toBe('Failed to fetch');
	});
});
