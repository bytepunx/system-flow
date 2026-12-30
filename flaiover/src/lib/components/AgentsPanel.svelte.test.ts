// S-0949: the Agents settings page: a tile per agent, its menu that turns it on or off, and the
// chosen agent's pane, saved through flai with each refusal beside its field.
// S-1036: a change refused for a host action draws Refusal, its Turn on a button or Upgrade flai for
// an older flai's refusal, and the settings host action off says it is turned on only in a shell;
// none shows a command.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import AgentsPanel from './AgentsPanel.svelte';
import type { Action, RunState } from '$lib/actions';
import type { AgentUse, SettingsView, StrategicSetting } from '$lib/settings';
import { PRESS_MS } from '../../routes/board/longpress';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/g, (_, __, k: string) => params[k] ?? '')
}));
const run = vi.fn();
vi.mock('$lib/actions', async (actual) => ({
	...(await actual<typeof import('$lib/actions')>()),
	run: (...args: unknown[]) => run(...args)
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
/** Each ID link inside an element: its ID, where it leads, and the tab it opens in (S-1084). */
const leads = (el: Element) =>
	[...el.querySelectorAll<HTMLAnchorElement>('a[data-id]')].map((a) => [
		a.dataset.id,
		a.getAttribute('href'),
		a.getAttribute('target')
	]);
const STORY = ['S-0042', '/items/S-0042', '_blank'];
const labels = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent!.trim());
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
	api.mockImplementation(async (url: string, init?: { body?: string }) => {
		if (url === '/api/host') return answer(200, { host_enabled: true });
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
		run.mockReset();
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
		expect(q('agent-said')!.querySelector('[data-testid="refusal-shell-only"]')).not.toBeNull();
		expect(document.body.textContent).not.toContain('flai serve enable');
		expect(onsaved).not.toHaveBeenCalled();
	});

	describe('a change refused for a host action (S-1036)', () => {
		const OFF =
			'the host action "assistant" is not enabled for this project. On the host, in the project, run: flai serve enable assistant';
		const turnOn = (enabled: boolean): Action => ({
			method: 'settings.action',
			params: { action: 'assistant', on: true },
			label: 'Turn on assistant',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled
		});
		/** Turns the assistant on from its tile's menu, flai refusing its host action with refusal. */
		const turnAssistantOn = async (refusal: unknown) => {
			const v = view();
			v.host!.agent.agents!.push({
				...use('assistant.agent', DEFAULT, ''),
				action: 'assistant',
				action_on: false
			});
			backend({ action: [403, refusal] });
			await show(v);
			rightClick(tile('assistant'));
			menu()!.querySelector<HTMLButtonElement>('[role="menuitem"]')!.click();
			await settle();
		};

		it('draws its Turn on as a button, and reads the settings again once it passes', async () => {
			run.mockImplementation((_a: Action, f: (s: RunState) => void) => {
				f({ state: 'passed', detail: 'turned on' });
				return () => {};
			});
			await turnAssistantOn({ error: OFF, action: 'assistant', actions: [turnOn(true)] });
			const notice = q('agents-notice')!;
			expect(notice.textContent).toContain('Not Assistant turned on.');
			expect(notice.querySelector('[data-testid="refusal-message"]')!.textContent).toBe(
				'the host action "assistant" is not enabled for this project.'
			);
			expect(labels()).toEqual(['Turn on assistant']);
			expect(document.body.textContent).not.toContain('flai serve enable');
			q<HTMLButtonElement>('action-button')!.click();
			await settle();
			expect(run).toHaveBeenCalledTimes(1);
			expect(onsaved).toHaveBeenCalledTimes(1);
			expect(q('agents-notice')).toBeNull();
		});

		it("offers Upgrade flai for an older flai's refusal with only the command", async () => {
			await turnAssistantOn({ error: OFF, enable: 'flai serve enable assistant' });
			expect(q('agents-notice')!.querySelector('[data-testid="refusal-upgrade"]')).not.toBeNull();
			expect(labels()).toEqual(['Upgrade flai']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it('draws a save refused for a host action as Refusal, not beside a field', async () => {
			backend({
				manifest: [403, { error: OFF, action: 'assistant', actions: [turnOn(true)] }]
			});
			await show(view());
			await choose('planner');
			type('agent-model', 'claude-opus-5-5');
			q<HTMLButtonElement>('agent-save')!.click();
			await settle();
			expect(q('agent-said')!.textContent).toContain('Not saved.');
			expect(labels()).toEqual(['Turn on assistant']);
			expect(document.querySelector('[data-testid^="refused-"]')).toBeNull();
			expect(document.body.textContent).not.toContain('flai serve enable');
		});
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

	it('is read-only while the settings host action is off, turned on only in a shell', async () => {
		const sent = backend();
		await show(view(false));
		expect(q('gate')!.textContent).toContain('needs the settings host action');
		const line = q('gate')!.querySelector('[data-testid="refusal-shell-only"]');
		expect(line!.textContent!.replace(/\s+/g, ' ')).toContain(
			'The settings host action is turned on only in a shell on the host.'
		);
		expect(line!.querySelector('[data-testid="refusal-why"]')).not.toBeNull();
		expect(labels()).toEqual([]);
		expect(document.body.textContent).not.toContain('flai serve enable');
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

	describe('the IDs flai names (S-1084)', () => {
		const save = async (field: string) => {
			type(field, 'claude-opus-5-6');
			q<HTMLButtonElement>('agent-save')!.click();
			await settle();
		};

		it('links them in the reason beside a refused field, in a new tab, keeping what was typed', async () => {
			const reason = 'planning.agent model is held by S-0042';
			backend({ manifest: [422, { refused: [{ field: 'planning.agent', reason }] }] });
			await show(view());
			await choose('planner');
			await save('agent-model');
			expect(q('refused-model')!.textContent!.trim()).toBe(reason);
			expect(leads(q('refused-model')!)).toEqual([STORY]);
			expect(leads(q('agent-said')!)).toEqual([]);
			expect(q<HTMLInputElement>('agent-model')!.value).toBe('claude-opus-5-6');
		});

		it('links them in why a save could not reach flai, and none in a save that passed', async () => {
			api.mockRejectedValue(new Error('no answer while S-0042 deploys'));
			await show(view());
			await choose('planner');
			await save('agent-model');
			expect(q('agent-said')!.textContent).toBe('no answer while S-0042 deploys');
			expect(leads(q('agent-said')!)).toEqual([STORY]);
			backend();
			q<HTMLButtonElement>('agent-save')!.click();
			await settle();
			expect(q('agent-said')!.textContent).toBe('saved in abcdef1');
			expect(leads(q('agent-said')!)).toEqual([]);
		});

		it('links them in what a refused turn off from the menu says', async () => {
			backend({ manifest: [409, { error: 'S-0042 is writing system-flow.yaml' }] });
			await show(view());
			rightClick(tile('planner'));
			menu()!.querySelector<HTMLElement>('[role="menuitem"]')!.click();
			await settle();
			expect(q('agents-notice')!.textContent).toBe(
				'Not Planner turned off: S-0042 is writing system-flow.yaml'
			);
			expect(leads(q('agents-notice')!)).toEqual([STORY]);
		});

		it('links them in why the agents could not be read', async () => {
			const v = view();
			v.host!.agent.agents_error = 'S-0042 broke agent.roles';
			await show(v);
			expect(q('agents-error')!.textContent).toBe('S-0042 broke agent.roles');
			expect(leads(q('agents-error')!)).toEqual([STORY]);
		});
	});
});
