// S-0949: the Agents settings page: a tile per agent, its menu that turns it on or off, and the
// chosen agent's pane, saved through flai with each refusal beside its field.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import AgentsPanel from './AgentsPanel.svelte';
import type { AgentUse, SettingsView, StrategicSetting } from '$lib/settings';
import { PRESS_MS } from '../../routes/board/longpress';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\w+)\]/g, (_, k: string) => params[k])
}));

const DEFAULT = 'Claude Code (Default)';

const settle = async () => {
	for (let i = 0; i < 8; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const q = <T extends HTMLElement = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
const tile = (name: string) => q<HTMLAnchorElement>(`agent-tile-${name}`)!;
const within = (el: Element, id: string) =>
	el.querySelector(`[data-testid="${id}"]`)?.textContent?.trim();
const answer = (status: number, body: unknown) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});

const use = (key: string, harness: string, model: string, enabled = true): AgentUse => ({
	key,
	harness,
	resolved: harness,
	model,
	enabled
});
const agentSetting = (key: string, value?: StrategicSetting['value']): StrategicSetting => ({
	key,
	kind: 'agent',
	meaning: '',
	value,
	set: value !== undefined
});

function view(on = true): SettingsView {
	return {
		here: on,
		everywhere: false,
		enable: 'flai serve enable settings',
		enable_everywhere: 'flai serve enable settings --all-projects',
		host: {
			actions: [],
			import_roots: [],
			checks: { commands: [], timeout_minutes: 0 },
			default_agent: { harness: DEFAULT, model: 'claude-opus-5-5', config: { effort: 'high' } },
			agent: {
				name: '',
				command: [],
				harnesses: {},
				named_harnesses: [
					{
						name: DEFAULT,
						type: 'claude-code',
						enabled: true,
						default: true,
						from: 'default',
						used_by: []
					},
					{
						name: 'Fast Claude',
						type: 'claude-code',
						enabled: true,
						default: false,
						from: 'project',
						used_by: []
					},
					{
						name: 'OpenCode',
						type: 'opencode',
						enabled: false,
						default: false,
						from: 'project',
						used_by: []
					}
				],
				agents: [
					use('agent', DEFAULT, 'claude-opus-5-5'),
					use('agent.roles.explore', DEFAULT, ''),
					use('agent.roles.verify', DEFAULT, ''),
					use('planning.agent', 'Fast Claude', 'claude-sonnet-5'),
					use('orchestration.agent', DEFAULT, 'claude-opus-5-5'),
					use('analysis.agent', 'OpenCode', 'claude-opus-5-5', false),
					use('digest.agent', DEFAULT, 'claude-opus-5-5'),
					use('roles.reviewer.agent', 'Fast Claude', 'claude-haiku-5')
				]
			},
			strategic: {
				editable: on,
				enable: 'flai serve enable settings',
				settings: [
					agentSetting('planning.agent', {
						harness: 'Fast Claude',
						model: 'claude-sonnet-5',
						config: { effort: 'medium' }
					}),
					agentSetting('orchestration.agent'),
					agentSetting('analysis.agent', { harness: 'OpenCode', enabled: false }),
					agentSetting('digest.agent')
				],
				roles: [
					{
						name: 'reviewer',
						title: 'Reviewer',
						path: 'design/workflows/roles/reviewer.md',
						description: '',
						action: 'reviewer',
						settings: [
							agentSetting('roles.reviewer.agent', {
								harness: 'Fast Claude',
								model: 'claude-haiku-5'
							})
						]
					}
				]
			}
		}
	};
}

type Sent = { kind: string } & Record<string, unknown>;
/** Answers each change as flai would, or as answers says for its kind; returns what was sent. */
function backend(answers: Record<string, [number, unknown]> = {}) {
	const sent: Sent[] = [];
	api.mockImplementation(async (_url: string, init?: { body?: string }) => {
		const body = JSON.parse(init!.body!) as Sent;
		sent.push(body);
		const [status, res] = answers[body.kind] ?? [200, { commit: 'abcdef1234' }];
		return answer(status, res);
	});
	return sent;
}

const type = (id: string, value: string) => {
	const el = q<HTMLInputElement | HTMLTextAreaElement>(id)!;
	el.value = value;
	el.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
};
const choose = async (name: string) => {
	tile(name).click();
	await settle();
};
const rightClick = (el: Element) => {
	el.dispatchEvent(
		new MouseEvent('contextmenu', {
			bubbles: true,
			cancelable: true,
			button: 2,
			clientX: 40,
			clientY: 50
		})
	);
	flushSync();
};
const menu = () => q('agent-menu');

describe('AgentsPanel (S-0949)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const onsaved = vi.fn();
	const show = async (v: SettingsView) => {
		c = mount(AgentsPanel, { target: document.body, props: { view: v, onsaved } });
		await settle();
	};
	beforeEach(() => history.replaceState(null, '', '/settings/agents'));
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		onsaved.mockReset();
		vi.useRealTimers();
		document.body.innerHTML = '';
	});

	it('has a tile per agent, a role included, each with whether it is on, its model, and its harness', async () => {
		await show(view());
		const shown = document.querySelectorAll<HTMLElement>('[data-agent-tile]');
		const names = [...shown].map((t) => t.dataset.agentTile);
		expect(names).toEqual([
			'story-agent',
			'explorer',
			'verifier',
			'planner',
			'orchestrator',
			'analyzer',
			'curator',
			'assistant',
			'reviewer'
		]);
		const reviewer = tile('reviewer');
		expect(reviewer.textContent).toContain('Reviewer');
		expect(within(reviewer, 'agent-tile-enabled')).toBe('on');
		expect(within(reviewer, 'agent-tile-model')).toBe('claude-haiku-5');
		expect(within(reviewer, 'agent-tile-harness')).toBe('Fast Claude');
		expect(within(tile('analyzer'), 'agent-tile-enabled')).toBe('off');
		// one that names neither uses the project's default
		const orchestrator = tile('orchestrator');
		expect(within(orchestrator, 'agent-tile-model')).toBe("project's default: claude-opus-5-5");
		expect(within(orchestrator, 'agent-tile-harness')).toBe(`project's default: ${DEFAULT}`);
	});

	it('shows the first agent at first, the one the hash names, and the one chosen, in the hash', async () => {
		history.replaceState(null, '', '#reviewer');
		await show(view());
		expect(q('agent-pane-title')!.textContent).toBe('Reviewer');
		expect(tile('reviewer').getAttribute('aria-current')).toBe('true');
		await choose('planner');
		expect(q('agent-pane-title')!.textContent).toBe('Planner');
		expect(location.hash).toBe('#planner');
	});

	it('turns an agent off from its menu, on a right click, through its enabled key', async () => {
		const sent = backend();
		await show(view());
		rightClick(tile('planner'));
		const items = [...menu()!.querySelectorAll<HTMLButtonElement>('[role="menuitem"]')];
		expect(items.map((b) => b.textContent)).toEqual(['Turn off']);
		items[0].click();
		await settle();
		expect(menu()).toBeNull();
		expect(sent).toEqual([{ kind: 'manifest', set: { 'planning.agent.enabled': false } }]);
		expect(q('agents-notice')!.textContent).toContain('Planner turned off');
		expect(onsaved).toHaveBeenCalledTimes(1);
	});

	it('offers to turn a turned-off agent on, on a long press on touch', async () => {
		const sent = backend();
		await show(view());
		vi.useFakeTimers();
		const e = new MouseEvent('pointerdown', { bubbles: true, cancelable: true });
		Object.defineProperty(e, 'pointerType', { value: 'touch' });
		tile('analyzer').dispatchEvent(e);
		vi.advanceTimersByTime(PRESS_MS + 100);
		flushSync();
		const item = menu()!.querySelector<HTMLButtonElement>('[role="menuitem"]')!;
		expect(item.textContent).toBe('Turn on');
		vi.useRealTimers();
		item.click();
		await settle();
		expect(sent).toEqual([{ kind: 'manifest', set: { 'analysis.agent.enabled': true } }]);
	});

	it('turns an agent on with its host action first, while that action is off (S-0963)', async () => {
		const v = view();
		v.host!.agent.agents!.push({
			...use('assistant.agent', DEFAULT, ''),
			action: 'assistant',
			action_on: false
		});
		const sent = backend();
		await show(v);
		expect(within(tile('assistant'), 'agent-tile-enabled')).toBe('off');
		rightClick(tile('assistant'));
		const item = menu()!.querySelector<HTMLButtonElement>('[role="menuitem"]')!;
		expect(item.textContent).toBe('Turn on');
		item.click();
		await settle();
		expect(sent).toEqual([
			{ kind: 'action', action: 'assistant', on: true },
			{ kind: 'manifest', set: { 'assistant.agent.enabled': true } }
		]);
		expect(q('agents-notice')!.textContent).toContain('Assistant turned on');
		expect(onsaved).toHaveBeenCalledTimes(1);
	});

	it('stops at the host action flai refuses, and says why (S-0963)', async () => {
		const v = view();
		v.host!.agent.agents!.push({
			...use('assistant.agent', DEFAULT, ''),
			action: 'assistant',
			action_on: false
		});
		const sent = backend({ action: [403, { error: 'no', enable: 'flai serve enable settings' }] });
		await show(v);
		await choose('assistant');
		expect(q('agent-action')!.textContent).toContain('assistant');
		q<HTMLInputElement>('agent-enabled')!.click();
		flushSync();
		q<HTMLButtonElement>('agent-save')!.click();
		await settle();
		expect(sent).toEqual([{ kind: 'action', action: 'assistant', on: true }]);
		expect(q('agent-said')!.textContent).toContain('Not saved');
		expect(onsaved).not.toHaveBeenCalled();
	});

	it("saves a strategic agent's block whole through flai manifest set", async () => {
		const sent = backend();
		await show(view());
		await choose('planner');
		expect(q<HTMLButtonElement>('agent-save')!.disabled).toBe(true);
		type('agent-model', 'claude-opus-5-5');
		q<HTMLButtonElement>('agent-save')!.click();
		await settle();
		expect(sent).toEqual([
			{
				kind: 'manifest',
				set: {
					'planning.agent': {
						harness: 'Fast Claude',
						model: 'claude-opus-5-5',
						config: { effort: 'medium' }
					}
				}
			}
		]);
		expect(q('agent-said')!.textContent).toContain('saved in abcdef1');
		expect(onsaved).toHaveBeenCalledTimes(1);
	});

	it("saves the story agent's fields as the default agent, then its enabled key", async () => {
		const sent = backend();
		await show(view());
		type('agent-options', 'effort=low');
		const box = q<HTMLInputElement>('agent-enabled')!;
		box.click();
		flushSync();
		q<HTMLButtonElement>('agent-save')!.click();
		await settle();
		expect(sent).toEqual([
			{
				kind: 'default_agent',
				agent: { harness: DEFAULT, model: 'claude-opus-5-5', config: { effort: 'low' } }
			},
			{ kind: 'manifest', set: { 'agent.enabled': false } }
		]);
	});

	it('says each refusal beside its field, and stops at the first refused request', async () => {
		const reason = 'planning.agent harness "Nope" is not one of the project\'s harnesses';
		const sent = backend({
			manifest: [422, { error: 'refused', refused: [{ field: 'planning.agent', reason }] }]
		});
		await show(view());
		await choose('planner');
		type('agent-model', 'claude-opus-5-5');
		q<HTMLButtonElement>('agent-save')!.click();
		await settle();
		expect(sent).toHaveLength(1);
		expect(q('refused-harness')!.textContent).toContain(reason);
		expect(q('refused-harness')!.closest('label')!.contains(q('agent-harness'))).toBe(true);
		expect(q('agent-said')!.textContent).toContain('Not saved');
		expect(onsaved).not.toHaveBeenCalled();
	});

	it("says a default agent's refusal, which has only its error, beside its field", async () => {
		backend({ default_agent: [400, { error: 'agent model "" is not allowed here' }] });
		await show(view());
		type('agent-model', 'x');
		q<HTMLButtonElement>('agent-save')!.click();
		await settle();
		expect(q('refused-model')!.textContent).toContain('is not allowed here');
	});

	it('says an options line that is not key=value beside the options, sending nothing', async () => {
		const sent = backend();
		await show(view());
		type('agent-options', 'effort');
		q<HTMLButtonElement>('agent-save')!.click();
		await settle();
		expect(sent).toEqual([]);
		expect(q('refused-options')).not.toBeNull();
	});

	it("lists the project's harnesses by name, one turned off marked so", async () => {
		await show(view());
		await choose('analyzer');
		const select = q<HTMLSelectElement>('agent-harness')!;
		const opts = [...select.options].map((o) => [o.value, o.textContent, o.dataset.enabled]);
		expect(opts).toEqual([
			['', `The project's default (${DEFAULT})`, 'true'],
			[DEFAULT, DEFAULT, 'true'],
			['Fast Claude', 'Fast Claude', 'true'],
			['OpenCode', 'OpenCode (turned off)', 'false']
		]);
		expect(select.value).toBe('OpenCode');
		expect(select.options[3].className).toContain('text-muted');
	});

	it("links to the agent's own page", async () => {
		await show(view());
		expect(q('agent-page-link')!.getAttribute('href')).toBe('/agents/story-agent');
		await choose('planner');
		expect(q('agent-page-link')!.getAttribute('href')).toBe('/workflow/planner');
		await choose('reviewer');
		expect(q('agent-page-link')!.getAttribute('href')).toBe('/workflow/reviewer');
	});

	it('is read-only while the settings host action is off, and names the command', async () => {
		const sent = backend();
		await show(view(false));
		expect(q('gate')!.textContent).toContain('needs the settings host action');
		expect(q('gate')!.textContent).toContain('flai serve enable settings');
		const controls = [
			'agent-enabled',
			'agent-harness',
			'agent-model',
			'agent-options',
			'agent-save'
		];
		for (const id of controls) expect(q<HTMLInputElement>(id)!.disabled, id).toBe(true);
		rightClick(tile('planner'));
		expect(menu()).toBeNull();
		expect(sent).toEqual([]);
	});
});
