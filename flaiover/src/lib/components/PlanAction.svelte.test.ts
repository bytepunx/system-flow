import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import PlanAction from './PlanAction.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
const events = vi.hoisted(() => ({
	heard: [] as (() => void)[],
	agents: [] as ((id: string) => void)[]
}));
vi.mock('$lib/events', () => ({
	follow: (_kinds: string[], f: () => void) => {
		events.heard.push(f);
		return () => events.heard.splice(events.heard.indexOf(f), 1);
	},
	listen: (l: { agent?: (id: string) => void }) => {
		const f = l.agent ?? (() => {});
		events.agents.push(f);
		return () => events.agents.splice(events.agents.indexOf(f), 1);
	}
}));

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const answer = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});
const button = () => document.querySelector<HTMLButtonElement>('[data-testid="item-plan"]');
const running = () => document.querySelector('[data-testid="item-plan-running"]');
const run = {
	item: 'E-0016',
	agent: 'planner',
	harness: 'claude-code',
	command: 'claude',
	pid: 42,
	log: '/home/op/.flai/serve/plan-E-0016.log',
	started: '2026-10-03T10:00:00Z'
};

describe('PlanAction (S-0208)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let said: string[] = [];
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		events.heard = [];
		events.agents = [];
		said = [];
		document.body.innerHTML = '';
	});
	const show = async (status: unknown) => {
		api.mockResolvedValue(answer(status));
		c = mount(PlanAction, {
			target: document.body,
			props: { id: 'E-0016', onresult: (t: string) => said.push(t) }
		});
		await settle();
	};

	it('shows Plan only while the plan host action is on, and follows it as the project changes', async () => {
		await show({ plan_enabled: false, run: null });
		expect(api).toHaveBeenCalledWith('/api/items/E-0016/plan');
		expect(button()).toBeNull();

		api.mockResolvedValue(answer({ plan_enabled: true, run: null }));
		events.heard.forEach((f) => f());
		await settle();
		expect(button()!.textContent).toBe('Plan');
		expect(running()).toBeNull();

		api.mockResolvedValue(answer({ plan_enabled: false, run: null }));
		events.heard.forEach((f) => f());
		await settle();
		expect(button()).toBeNull();
	});

	it('says when the item’s planner has not ended', async () => {
		await show({ plan_enabled: true, run });
		// S-0329: started at 10:00 UTC, shown in the local zone, New York's under test
		expect(running()!.textContent).toContain('planner running since 2026-10-03 06:00 EDT');
		expect(running()!.textContent).not.toContain('UTC');
		unmount(c!);
		c = undefined;
		await show({ plan_enabled: true, run: { ...run, ended: '2026-10-03T10:05:00Z' } });
		expect(button()).not.toBeNull();
		expect(running()).toBeNull();
	});

	it('asks again when flai serve says the item’s planner started or ended, and only then', async () => {
		await show({ plan_enabled: true, run });
		expect(running()).not.toBeNull();
		api.mockResolvedValue(
			answer({ plan_enabled: true, run: { ...run, ended: '2026-10-03T10:05:00Z' } })
		);
		const asked = api.mock.calls.length;
		events.agents.forEach((f) => f('S-0001'));
		await settle();
		expect(api.mock.calls.length).toBe(asked);
		events.agents.forEach((f) => f('E-0016'));
		await settle();
		expect(running()).toBeNull();
	});

	it('starts the planner and says where its output goes', async () => {
		await show({ plan_enabled: true, run: null });
		api.mockImplementation(async (_url: string, init?: RequestInit) =>
			init?.method === 'POST' ? answer(run) : answer({ plan_enabled: true, run })
		);
		button()!.click();
		await settle();
		expect(api).toHaveBeenCalledWith('/api/items/E-0016/plan', { method: 'POST' });
		expect(said).toEqual([
			'planner started for E-0016 (pid 42); its output: /home/op/.flai/serve/plan-E-0016.log'
		]);
		expect(running()).not.toBeNull();
	});

	it('says why flai refused, as the page’s other actions do', async () => {
		await show({ plan_enabled: true, run: null });
		api.mockImplementation(async (_url: string, init?: RequestInit) =>
			init?.method === 'POST'
				? answer(
						{
							error:
								'the planner is already running for E-0016 (pid 42, started 2026-10-03T10:00:00Z); one item has one planner at a time'
						},
						400
					)
				: answer({ plan_enabled: true, run })
		);
		button()!.click();
		await settle();
		expect(said).toEqual([
			'refused: the planner is already running for E-0016 (pid 42, started 2026-10-03T10:00:00Z); one item has one planner at a time'
		]);
		expect(button()!.disabled).toBe(false);
	});

	it("draws why a step stays in a shell under flai's refusal, until the next answer (I-0562)", async () => {
		await show({ plan_enabled: true, run: null });
		const refusal = {
			error:
				'could not be started: the provider of harness command reads its key from UNSET_KEY, which is unset',
			reason: 'flai keeps the name of the variable and never the key',
			guide: 'docs/operators/index.md#what-you-still-do-in-a-shell'
		};
		let planned: unknown = answer(refusal, 500);
		api.mockImplementation(async (_url: string, init?: RequestInit) =>
			init?.method === 'POST' ? planned : answer({ plan_enabled: true, run: null })
		);
		button()!.click();
		await settle();
		expect(said).toEqual([
			'refused: could not be started: the provider of harness command reads its key from UNSET_KEY, which is unset.'
		]);
		const drawn = document.querySelector('[data-testid="refusal"]')!;
		expect(drawn.querySelector('[data-testid="refusal-reason"]')!.textContent).toBe(
			'flai keeps the name of the variable and never the key.'
		);
		expect(drawn.querySelector('[data-testid="refusal-why"]')!.getAttribute('href')).toContain(
			'docs/operators/index.md#what-you-still-do-in-a-shell'
		);
		expect(drawn.querySelector('[data-testid="refusal-message"]')).toBeNull();

		planned = answer(run);
		button()!.click();
		await settle();
		expect(said).toHaveLength(2);
		expect(document.querySelector('[data-testid="refusal"]')).toBeNull();
	});

	describe('a refusal with a button (I-0562)', () => {
		const deny = {
			method: 'settings.harness',
			params: { name: 'opencode', deny_protected: true },
			label: 'Deny the protected paths on opencode',
			follow: { kind: 'answer' }
		};
		const refusal = () => answer({ error: 'opencode cannot ask', actions: [deny] }, 409);
		const action = () => document.querySelector<HTMLButtonElement>('[data-testid="action-button"]');
		const idle = () => answer({ plan_enabled: true, run: null });
		/** Shows Plan for E-0016, its POST answered by posted, and gives the props to change. */
		const refusing = async (posted: () => unknown) => {
			api.mockImplementation(async (_url: string, init?: RequestInit) =>
				init?.method === 'POST' ? posted() : idle()
			);
			const props = $state({ id: 'E-0016', onresult: (t: string) => said.push(t) });
			c = mount(PlanAction, { target: document.body, props });
			await settle();
			button()!.click();
			await settle();
			return props;
		};

		it('draws it, and asks for the planner again once it passes, not for one that failed', async () => {
			await refusing(refusal);
			expect(action()!.textContent).toBe(deny.label);
			const asked = () => api.mock.calls.filter(([url]) => url === '/api/items/E-0016/plan').length;
			for (const [status, more] of [
				[409, 0],
				[200, 1]
			]) {
				api.mockImplementation(async (url: string) =>
					url === '/api/actions'
						? answer(status === 200 ? { data: {} } : { error: 'no' }, status)
						: idle()
				);
				const before = asked();
				action()!.click();
				await settle();
				expect(asked()).toBe(before + more);
			}
		});

		it('drops it when the page shows another item', async () => {
			const props = await refusing(refusal);
			expect(action()).not.toBeNull();
			props.id = 'E-0017';
			await settle();
			expect(action()).toBeNull();
		});

		it('does not draw one that answers after the page moved to another item', async () => {
			let answered: (a: unknown) => void = () => {};
			const props = await refusing(() => new Promise((done) => (answered = done)));
			props.id = 'E-0017';
			await settle();
			answered(refusal());
			await settle();
			expect(said).toEqual(['refused: opencode cannot ask.']);
			expect(action()).toBeNull();
		});
	});
});
