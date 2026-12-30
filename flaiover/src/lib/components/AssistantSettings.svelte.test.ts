// S-0956: the assistant's Settings tab: its enabled key turned on or off through flai, a refusal
// said, its harness and model read-only with a link to the Agents settings page, and every input
// disabled while the settings host action is off. S-1036: a refusal for a host action is drawn by
// Refusal, its Turn on a button, Upgrade flai for an older flai's, and that settings is turned on
// only in a shell; no command is shown.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import AssistantSettings from './AssistantSettings.svelte';
import type { SettingsView, StrategicSetting } from '$lib/settings';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\w+)\]/g, (_, k: string) => params[k])
}));

const DEFAULT = 'Claude Code (Default)';
const ENABLE = 'flai serve enable settings';

const settle = async () => {
	for (let i = 0; i < 8; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const q = <T extends HTMLElement = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
const text = (id: string) => q(id)?.textContent?.replace(/\s+/g, ' ').trim();
const labels = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent!.trim());
/** Each ID link inside an element: its ID, where it leads, and the tab it opens in (S-1084). */
const leads = (el: Element) =>
	[...el.querySelectorAll<HTMLAnchorElement>('a[data-id]')].map((a) => [
		a.dataset.id,
		a.getAttribute('href'),
		a.getAttribute('target')
	]);
const STORY = ['S-0042', '/items/S-0042', '_blank'];
const answer = (status: number, body: unknown) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});

function view(o: { here?: boolean; enabled?: boolean; model?: string } = {}): SettingsView {
	const here = o.here ?? true;
	const enabled = o.enabled ?? true;
	const settings: StrategicSetting[] = [
		{
			key: 'assistant.agent',
			kind: 'agent',
			meaning: "The operator's assistant's agent, over the project's.",
			value: o.model ? { model: o.model, ...(enabled ? {} : { enabled: false }) } : undefined,
			set: o.model !== undefined || !enabled
		},
		{
			key: 'assistant.agent.enabled',
			kind: 'boolean',
			values: ['true', 'false'],
			default: 'true',
			meaning: 'Whether assistant.agent is on: false turns off every turn of the assistant.',
			value: enabled ? undefined : false,
			set: !enabled
		}
	];
	return {
		here,
		everywhere: false,
		enable: ENABLE,
		enable_everywhere: `${ENABLE} --all-projects`,
		host: {
			actions: [],
			import_roots: [],
			checks: { commands: [], timeout_minutes: 0 },
			default_agent: { harness: DEFAULT, model: 'claude-opus-5-5' },
			agent: {
				name: '',
				command: [],
				harnesses: {},
				agents: [
					{
						key: 'agent',
						harness: DEFAULT,
						resolved: DEFAULT,
						model: 'claude-opus-5-5',
						enabled: true
					},
					{
						key: 'assistant.agent',
						harness: DEFAULT,
						resolved: DEFAULT,
						model: o.model ?? 'claude-opus-5-5',
						enabled
					}
				]
			},
			strategic: { editable: here, enable: ENABLE, settings }
		}
	};
}

describe('AssistantSettings (S-0956)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const onsaved = vi.fn();
	const show = async (v: SettingsView) => {
		c = mount(AssistantSettings, { target: document.body, props: { view: v, onsaved } });
		await settle();
	};
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		onsaved.mockReset();
		document.body.innerHTML = '';
	});

	it('shows whether it is on, its harness and model, and links to its tile on the Agents page', async () => {
		await show(view({ model: 'claude-sonnet-5' }));
		const box = q<HTMLInputElement>('assistant-settings-enabled')!;
		expect([box.checked, box.disabled]).toEqual([true, false]);
		expect(text('assistant-settings-harness')).toBe(`project's default: ${DEFAULT}`);
		expect(text('assistant-settings-model')).toBe('claude-sonnet-5');
		const link = q<HTMLAnchorElement>('assistant-settings-agents-link')!;
		expect(link.getAttribute('href')).toBe('/settings/agents#assistant');
		expect(link.textContent?.trim()).toBe('Set its harness and model on the Agents settings page');
		expect(q('assistant-settings-readonly')).toBeNull();
		expect(document.body.textContent).toContain('false turns off every turn of the assistant');
	});

	it('shows it off when its block says so', async () => {
		await show(view({ enabled: false }));
		expect(q<HTMLInputElement>('assistant-settings-enabled')!.checked).toBe(false);
		expect(text('assistant-settings-model')).toBe("project's default: claude-opus-5-5");
	});

	it('turns it off through settings.manifest by its enabled key, and says so', async () => {
		api.mockResolvedValue(answer(200, { commit: 'abcdef1234567' }));
		await show(view());
		const box = q<HTMLInputElement>('assistant-settings-enabled')!;
		box.click();
		await settle();
		expect(api).toHaveBeenCalledTimes(1);
		const [url, init] = api.mock.calls[0] as [string, RequestInit];
		expect([url, init.method]).toEqual(['/api/settings', 'POST']);
		expect(JSON.parse(String(init.body))).toEqual({
			kind: 'manifest',
			set: { 'assistant.agent.enabled': false }
		});
		expect(text('assistant-settings-said')).toBe('Turned off, saved in abcdef1');
		expect(q('assistant-settings-said')!.getAttribute('role')).toBe('status');
		expect(box.checked).toBe(false);
		expect(onsaved).toHaveBeenCalledTimes(1);
	});

	it('turns it on again with true, which flai writes as removing the key', async () => {
		api.mockResolvedValue(answer(200, {}));
		await show(view({ enabled: false }));
		q<HTMLInputElement>('assistant-settings-enabled')!.click();
		await settle();
		const [, init] = api.mock.calls[0] as [string, RequestInit];
		expect(JSON.parse(String(init.body))).toEqual({
			kind: 'manifest',
			set: { 'assistant.agent.enabled': true }
		});
		expect(text('assistant-settings-said')).toBe('Turned on');
	});

	it('shows it off while the assistant host action is off, and turns the action on first (S-0963)', async () => {
		api.mockResolvedValue(answer(200, { commit: 'abcdef1234567' }));
		const v = view();
		const use = v.host!.agent.agents!.find((u) => u.key === 'assistant.agent')!;
		Object.assign(use, { action: 'assistant', action_on: false });
		await show(v);
		const box = q<HTMLInputElement>('assistant-settings-enabled')!;
		expect(box.checked).toBe(false);
		box.click();
		await settle();
		const bodies = api.mock.calls.map(([, init]) => JSON.parse(String(init.body)));
		expect(bodies).toEqual([
			{ kind: 'action', action: 'assistant', on: true },
			{ kind: 'manifest', set: { 'assistant.agent.enabled': true } }
		]);
		expect(text('assistant-settings-said')).toBe('Turned on, saved in abcdef1');
		expect(onsaved).toHaveBeenCalledTimes(1);
	});

	it("says flai's refusal for the settings host action with no command, and puts the switch back", async () => {
		api.mockResolvedValue(
			answer(422, {
				refused: [{ field: 'assistant.agent.enabled', reason: 'the manifest does not parse' }],
				enable: ENABLE
			})
		);
		await show(view());
		const box = q<HTMLInputElement>('assistant-settings-enabled')!;
		box.click();
		await settle();
		expect(q('refusal')!.getAttribute('role')).toBe('alert');
		expect(text('refusal-message')).toBe('Not saved: the manifest does not parse.');
		expect(text('refusal-shell-only')).toContain(
			'The settings host action is turned on only in a shell on the host.'
		);
		expect(labels()).toEqual([]);
		expect(document.body.textContent).not.toContain('flai serve enable');
		expect(box.checked).toBe(true);
		expect(onsaved).not.toHaveBeenCalled();
	});

	it('is read-only while the settings host action is off, saying it is turned on only in a shell', async () => {
		await show(view({ here: false }));
		expect(q<HTMLInputElement>('assistant-settings-enabled')!.disabled).toBe(true);
		expect(text('assistant-settings-readonly')).toContain(
			'Read-only: the settings host action is off for this project'
		);
		expect(
			q('assistant-settings-readonly')!.querySelector('[data-testid="refusal-shell-only"]')
		).not.toBeNull();
		expect(text('refusal-shell-only')).toContain('turned on only in a shell on the host');
		expect(q('refusal-why')).not.toBeNull();
		expect(labels()).toEqual([]);
		expect(document.body.textContent).not.toContain('flai serve enable');
		expect(text('assistant-settings-harness')).toBe(`project's default: ${DEFAULT}`);
		expect(q('assistant-settings-agents-link')).not.toBeNull();
	});

	describe('a refusal for a host action (S-1036)', () => {
		const OFF =
			'the host action "assistant" is not enabled for this project. On the host, in the project, run: flai serve enable assistant';
		const turnOn = (enabled: boolean) => ({
			method: 'settings.action',
			params: { action: 'assistant', on: true },
			label: 'Turn on assistant',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled
		});
		const refuse = (body: unknown) =>
			api.mockImplementation(async (url: string) =>
				url === '/api/host' ? answer(200, { host_enabled: true }) : answer(403, body)
			);

		it('draws its Turn on as a button while settings is on', async () => {
			refuse({ error: OFF, action: 'assistant', actions: [turnOn(true)] });
			await show(view());
			q<HTMLInputElement>('assistant-settings-enabled')!.click();
			await settle();
			expect(text('refusal-message')).toBe(
				'Not saved: the host action "assistant" is not enabled for this project.'
			);
			expect(labels()).toEqual(['Turn on assistant']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it("offers Upgrade flai for an older flai's refusal with only the command", async () => {
			refuse({ error: OFF, enable: 'flai serve enable assistant' });
			await show(view());
			q<HTMLInputElement>('assistant-settings-enabled')!.click();
			await settle();
			expect(q('refusal-upgrade')).not.toBeNull();
			expect(labels()).toEqual(['Upgrade flai']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it('draws no Turn on while settings is off, but that it is turned on only in a shell', async () => {
			refuse({ error: OFF, action: 'assistant', actions: [turnOn(false)] });
			await show(view());
			q<HTMLInputElement>('assistant-settings-enabled')!.click();
			await settle();
			expect(labels()).toEqual([]);
			expect(text('action-shell-only')).toContain('settings is turned on only in a shell');
			expect(document.body.textContent).not.toContain('flai serve enable');
		});
	});

	describe("the assistant's permissions (S-0970)", () => {
		const KLUSTER = 'roles.assistant.permissions.use_kluster';
		const SCRIPTS = 'roles.assistant.permissions.run_scripts';
		const withPermissions = (o: Parameters<typeof view>[0] = {}) => {
			const v = view(o);
			const permission = (key: string, on: boolean): StrategicSetting => ({
				key,
				kind: 'boolean',
				values: ['true', 'false'],
				default: 'false',
				meaning: `Meaning of ${key}.`,
				risk: `Risk of ${key}.`,
				value: on || undefined,
				set: on
			});
			v.host!.strategic!.settings.push(permission(KLUSTER, true), permission(SCRIPTS, false));
			return v;
		};
		const input = (key: string) => q<HTMLInputElement>(`input-${key}`)!;

		it('shows a switch for each, with its meaning and its risk, and none for an older flai', async () => {
			await show(withPermissions());
			expect([input(KLUSTER).checked, input(SCRIPTS).checked]).toEqual([true, false]);
			expect(input(SCRIPTS).closest('label')!.textContent).toContain('Run scripts');
			const about = document.getElementById(input(SCRIPTS).getAttribute('aria-describedby')!)!;
			expect(about.textContent).toContain(`Meaning of ${SCRIPTS}.`);
			expect(about.textContent).toContain(`Risk: Risk of ${SCRIPTS}.`);
			unmount(c!);
			await show(view());
			expect(q('assistant-permissions')).toBeNull();
		});

		it('turns one on through settings.manifest, saying so beside it alone', async () => {
			api.mockResolvedValue(answer(200, { commit: 'abcdef1234567' }));
			await show(withPermissions());
			input(SCRIPTS).click();
			await settle();
			const [url, init] = api.mock.calls[0] as [string, RequestInit];
			expect([url, init.method]).toEqual(['/api/settings', 'POST']);
			expect(JSON.parse(String(init.body))).toEqual({ kind: 'manifest', set: { [SCRIPTS]: true } });
			expect(text(`said-${SCRIPTS}`)).toBe('Turned on, saved in abcdef1');
			expect(q(`said-${KLUSTER}`)).toBeNull();
			expect(q('assistant-settings-said')).toBeNull();
			expect(onsaved).toHaveBeenCalledTimes(1);
		});

		it("says flai's refusal beside it, and puts it back", async () => {
			api.mockResolvedValue(answer(422, { refused: [{ field: KLUSTER, reason: 'no such key' }] }));
			await show(withPermissions());
			input(KLUSTER).click();
			await settle();
			expect(text(`said-${KLUSTER}`)).toBe('Not saved: no such key');
			expect(input(KLUSTER).checked).toBe(true);
			expect(q<HTMLInputElement>('assistant-settings-enabled')!.checked).toBe(true);
		});

		it('is read-only while the settings host action is off', async () => {
			await show(withPermissions({ here: false }));
			expect([input(KLUSTER).disabled, input(SCRIPTS).disabled]).toEqual([true, true]);
		});
	});

	it('links the IDs flai names in its answer, in a new tab, and none in a save that passed (S-1084)', async () => {
		const SAID = 'assistant-settings-said';
		const turn = async () => {
			q<HTMLInputElement>('assistant-settings-enabled')!.click();
			await settle();
		};
		api.mockResolvedValue(
			answer(422, { refused: [{ field: 'assistant.agent.enabled', reason: 'S-0042 holds it' }] })
		);
		await show(view());
		await turn();
		expect(q(SAID)!.textContent).toBe('Not saved: S-0042 holds it');
		expect(leads(q(SAID)!)).toEqual([STORY]);
		api.mockRejectedValue(new Error('no answer while S-0042 deploys'));
		await turn();
		expect(q(SAID)!.textContent).toBe('no answer while S-0042 deploys');
		expect(leads(q(SAID)!)).toEqual([STORY]);
		api.mockResolvedValue(answer(200, { commit: 'abcdef1234567' }));
		await turn();
		expect(q(SAID)!.textContent).toBe('Turned off, saved in abcdef1');
		expect(leads(q(SAID)!)).toEqual([]);
	});
});
