import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import SettingsPanel from './SettingsPanel.svelte';
import type { SettingsView, SubProject } from '$lib/settings';
import { SETTINGS_PAGES, type SettingsPageSlug } from '$lib/settingspages';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\w+)\]/g, (_, k: string) => params[k])
}));
// The Harnesses page keeps its selected harness and tab in the address (S-0948).
const where = vi.hoisted(() => ({ url: new URL('http://localhost/settings/harnesses') }));
vi.mock('$app/state', () => ({ page: where }));
vi.mock('$app/navigation', () => ({ goto: async () => {} }));

// The switcher's list, which Serve asks again until the new project is in it (S-0122).
const switcher = vi.hoisted(() => ({
	list: [] as { key: string; name: string; connected: boolean; candidate?: boolean }[],
	refresh: async () => {}
}));
vi.mock('$lib/project.svelte', () => ({ projectState: switcher }));

const settle = async () => {
	for (let i = 0; i < 8; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const q = <T extends HTMLElement = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
const labels = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent!.trim());
/** That an element says settings is turned on only in a shell, with Why, and names no command. */
function shellOnly(el: Element) {
	const line = el.querySelector('[data-testid="refusal-shell-only"]');
	expect(line, 'the shell-only line').not.toBeNull();
	expect(line!.textContent!.replace(/\s+/g, ' ')).toContain(
		'The settings host action is turned on only in a shell on the host.'
	);
	expect(line!.querySelector('[data-testid="refusal-why"]')).not.toBeNull();
	expect(el.textContent).not.toContain('flai serve enable');
}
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

function view(here: boolean, everywhere: boolean): SettingsView {
	return {
		here,
		everywhere,
		enable: 'flai serve enable settings',
		enable_everywhere: 'flai serve enable settings --all-projects',
		host: {
			actions: [
				{ name: 'push', means: 'push accepted work', here: false, everywhere: false },
				{ name: 'settings', means: 'change settings', here, everywhere }
			],
			default_agent: { harness: 'claude-code', model: 'claude-haiku-4-5' },
			agent: {
				name: 'builder',
				command: ['run-agent', '{story}'],
				harnesses: {
					'claude-code': {
						program: 'claude',
						args: ['--permission-mode', 'acceptEdits'],
						set: false
					}
				}
			},
			checks: { commands: [], timeout_minutes: 15 },
			manifest_checks: [{ name: 'unit', command: ['make', 'test'] }],
			import_roots: ['/home/me/git'],
			mcp: { running: true, url: 'http://127.0.0.1:4243/mcp' },
			notify: {
				url_set: true,
				url_host: 'https://ntfy.sh',
				command_set: false,
				command_program: ''
			}
		}
	};
}

type Sent = { kind: string } & Record<string, unknown>;
/** Answers the panel as flai would: v for the settings, subprojects as project.info's projects. */
function backend(
	v: SettingsView,
	answers: Record<string, [number, unknown]> = {},
	subprojects: SubProject[] = []
) {
	const sent: Sent[] = [];
	api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
		if (init?.method === 'POST') {
			const body = JSON.parse(init.body!) as Sent;
			sent.push(body);
			const [status, res] = answers[body.kind] ?? [200, { ok: true }];
			return answer(status, res);
		}
		if (url === '/api/manifest') return answer(200, { name: 'Flow', projects: subprojects });
		if (url === '/api/host') return answer(200, { host_enabled: true });
		return answer(200, v);
	});
	return sent;
}

/** The view with the project's named harnesses: Claude Code (Default) alone (ADR-0367). */
function named(v: SettingsView): SettingsView {
	v.host!.agent.named_harnesses = [
		{
			name: 'Claude Code (Default)',
			type: 'claude-code',
			enabled: true,
			default: true,
			from: 'default',
			program: 'claude',
			args: ['--permission-mode', 'acceptEdits'],
			used_by: ['agent']
		}
	];
	v.host!.agent.agents = [
		{ key: 'agent', harness: '', resolved: 'Claude Code (Default)', model: '', enabled: true }
	];
	v.host!.agent.agents_count = 1;
	return v;
}
/** An element of the selected harness's pane, by its test ID. */
const pane = <T extends HTMLElement>(id: string) =>
	q('harness-pane')!.querySelector<T>(`[data-testid="${id}"]`)!;

describe('SettingsPanel (S-0105)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});
	/** Shows the panel on one Configuration page, in place of any shown before. */
	const show = async (page: SettingsPageSlug) => {
		if (c) unmount(c);
		document.body.innerHTML = '';
		c = mount(SettingsPanel, { target: document.body, props: { page } });
		await settle();
	};
	/** Every section of every page flai can say: the shared paths included. */
	const full = () => {
		const v = view(false, false);
		v.host!.shared = [];
		return v;
	};

	describe.each(SETTINGS_PAGES.map((p) => [p.slug, p] as const))('on %s (S-0459)', (slug, page) => {
		it('shows exactly its own sections, in its order, and no anchors', async () => {
			backend(full());
			await show(slug);
			const shown = [...document.querySelectorAll('[data-testid^="section-"]')].map((s) =>
				s.getAttribute('data-testid')
			);
			expect(shown).toEqual(page.sections.map((s) => `section-${s}`));
			expect(document.querySelectorAll('section[id]')).toHaveLength(0);
		});

		it('says settings are read-only, turned on only in a shell, and gates its sections while settings is off', async () => {
			backend(full());
			await show(slug);
			expect(q('settings-state')!.textContent).toContain('Settings are read-only');
			shellOnly(q('settings-state')!);
			expect(labels()).toEqual([]);
			const gate = q('gate');
			expect(gate, 'a gate on the page').not.toBeNull();
			shellOnly(gate!);
		});

		it('says what is changed here and what needs settings on everywhere, while it is on here', async () => {
			backend(view(true, false));
			await show(slug);
			expect(q('settings-state')!.textContent).toContain("This project's settings can be changed");
			expect(q('settings-state')!.textContent!.replace(/\s+/g, ' ')).toContain(
				'need the settings host action on for every project'
			);
			shellOnly(q('settings-state')!);
		});

		it('says when flai on the host keeps no settings, or fails to answer', async () => {
			backend({ ...view(false, false), host: undefined });
			await show(slug);
			expect(document.body.textContent).toContain(
				'flai on the host keeps no settings for this project.'
			);
			expect(q('settings')).toBeNull();
			api.mockImplementation(async () => answer(500, { error: 'flai: no project here' }));
			await show(slug);
			expect(document.querySelector('[role="alert"]')!.textContent).toContain(
				'flai: no project here'
			);
			expect(q('settings')).toBeNull();
		});
	});

	it('shows everything read-only, saying settings is turned on only in a shell, while it is off', async () => {
		backend(view(false, false));
		await show('features');
		shellOnly(q('settings-state')!);
		expect(document.body.textContent).not.toContain('flai serve enable');
		expect(q<HTMLInputElement>('action-push')!.disabled).toBe(true);
		expect(q('section-checks')!.textContent).toContain("the manifest's are used (unit)");
		await show('agents');
		expect(q<HTMLButtonElement>('agent-save')!.disabled).toBe(true);
		expect(q<HTMLSelectElement>('agent-harness')!.disabled).toBe(true);
		await show('harnesses');
		expect(q<HTMLButtonElement>('save-agent')!.disabled).toBe(true);
		expect(q<HTMLTextAreaElement>('agent-command')!.value).toBe('run-agent\n{story}');
		await show('file-system');
		expect(q('section-import')!.textContent).toContain('/home/me/git');
		await show('projects');
		expect(q('section-tokens')!.textContent).toContain('http://127.0.0.1:4243/mcp');
	});

	it('changes this project’s own settings when settings is on here, and not the host-wide ones', async () => {
		const sent = backend(view(true, false));
		await show('harnesses');
		// the agent's command and harnesses are this project's (ADR-0261); every project's need more
		expect(q<HTMLButtonElement>('save-agent')!.disabled).toBe(false);
		const every = q<HTMLInputElement>('agent-everywhere')!;
		every.checked = true;
		every.dispatchEvent(new Event('change', { bubbles: true }));
		await settle();
		expect(q<HTMLButtonElement>('save-agent')!.disabled).toBe(true);
		expect(q('section-agent')!.textContent).toContain(
			'needs the settings host action on for every project'
		);
		shellOnly(q('section-agent')!.querySelector('[data-testid="gate"]')!);
		await show('features');
		expect(q<HTMLInputElement>('action-settings')!.disabled).toBe(true);
		const push = q<HTMLInputElement>('action-push')!;
		push.checked = true;
		push.dispatchEvent(new Event('change', { bubbles: true }));
		await settle();
		expect(sent[0]).toEqual({ kind: 'action', action: 'push', on: true });
		// S-0949: the Agents page's pane saves the story agent's fields as the default agent
		await show('agents');
		q<HTMLInputElement>('agent-model')!.value = 'claude-sonnet-5';
		q<HTMLInputElement>('agent-model')!.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
		q<HTMLButtonElement>('agent-save')!.click();
		await settle();
		expect(sent[1]).toEqual({
			kind: 'default_agent',
			agent: { harness: 'claude-code', model: 'claude-sonnet-5' }
		});
		expect(q('agent-said')!.textContent).toContain('saved');
	});

	it('puts a toggle flai refuses back to the state flai holds at once, with its sentence beside that row (S-0586)', async () => {
		const refusal = 'kluster: the project has no kluster: block';
		const v = view(true, false);
		v.host!.actions.splice(1, 0, {
			name: 'kluster',
			means: 'run the project kluster',
			here: false,
			everywhere: false
		});
		const sent = backend(v, { action: [400, { error: refusal }] });
		await show('features');
		const box = q<HTMLInputElement>('action-kluster')!;
		box.checked = true;
		box.dispatchEvent(new Event('change', { bubbles: true }));
		await settle();
		expect(sent[0]).toEqual({ kind: 'action', action: 'kluster', on: true });
		// no refresh: the box shows what flai holds, off, as soon as flai refused
		expect(q<HTMLInputElement>('action-kluster')!.checked).toBe(false);
		const beside = q('action-kluster-said')!;
		expect(beside.textContent!.trim()).toBe(refusal);
		expect(beside.closest('li')!.contains(q('action-kluster'))).toBe(true);
		// not at the bottom of the section
		expect(q('said-actions')).toBeNull();
		// the other rows say nothing
		expect(q('action-push-said')).toBeNull();
		// a later toggle flai takes clears the refusal beside the row
		backend(v);
		const push = q<HTMLInputElement>('action-push')!;
		push.checked = true;
		push.dispatchEvent(new Event('change', { bubbles: true }));
		await settle();
		expect(q('action-kluster-said')).toBeNull();
	});

	it('leaves out of the Features page the host actions that start an agent, naming the Agents page (S-0963)', async () => {
		const v = view(true, false);
		v.host!.actions.push(
			{ name: 'assistant', means: 'run the assistant', here: false, everywhere: false },
			{ name: 'plan', means: 'run the planner', here: true, everywhere: false }
		);
		v.host!.agent.agents = [
			{
				key: 'assistant.agent',
				harness: '',
				resolved: '',
				model: '',
				enabled: true,
				action: 'assistant',
				action_on: false
			},
			{
				key: 'planning.agent',
				harness: '',
				resolved: '',
				model: '',
				enabled: true,
				action: 'plan',
				action_on: true
			},
			{ key: 'agent.roles.explore', harness: '', resolved: '', model: '', enabled: true }
		];
		backend(v);
		await show('features');
		expect(q('action-assistant')).toBeNull();
		expect(q('action-plan')).toBeNull();
		expect(q('action-push')).not.toBeNull();
		expect(q('action-settings')).not.toBeNull();
		expect(q('actions-agents')!.textContent).toContain('assistant, plan');
		expect(q('actions-agents-link')!.getAttribute('href')).toBe('/settings/agents');
		// a flai that names no host action on its agents leaves every action on the page
		const older = view(true, false);
		older.host!.actions.push({
			name: 'assistant',
			means: 'run the assistant',
			here: false,
			everywhere: false
		});
		backend(older);
		await show('features');
		expect(q('action-assistant')).not.toBeNull();
		expect(q('actions-agents')).toBeNull();
	});

	it('saves the Harnesses page for this project, and for every project only when chosen (ADR-0261)', async () => {
		const v = view(true, true);
		v.host!.agent.name_from = 'project';
		v.host!.agent.command_from = 'all-projects';
		v.host!.agent.harnesses['claude-code'].from = '';
		const sent = backend(v);
		await show('harnesses');
		expect(q('agent-name-from')!.textContent).toContain("this project's");
		expect(q('agent-command-from')!.textContent).toContain("every project's");
		expect(q<HTMLInputElement>('agent-everywhere')!.checked).toBe(false);

		q<HTMLButtonElement>('save-agent')!.click();
		await settle();
		expect(sent[0]).toEqual({ kind: 'agent', name: 'builder', command: ['run-agent', '{story}'] });

		const every = q<HTMLInputElement>('agent-everywhere')!;
		every.checked = true;
		every.dispatchEvent(new Event('change', { bubbles: true }));
		await settle();
		q<HTMLButtonElement>('clear-agent-command')!.click();
		await settle();
		expect(sent[1]).toEqual({ kind: 'agent', command: null, everywhere: true });
	});

	it('changes the host-wide settings when settings is on everywhere, and says a refusal', async () => {
		const sent = backend(view(true, true), {
			import: [400, { error: '"relative" is not an absolute, clean path' }],
			dashboard_token: [200, { login_url: 'http://x/login#token=abc' }]
		});
		await show('harnesses');
		const cmd = q<HTMLTextAreaElement>('agent-command')!;
		cmd.value = 'claude\n-p\nwork on {story}; echo $HOME\n';
		cmd.dispatchEvent(new Event('input', { bubbles: true }));
		q<HTMLButtonElement>('save-agent')!.click();
		await settle();
		// one argument a line: nothing split, nothing quoted
		expect(sent[0]).toEqual({
			kind: 'agent',
			name: 'builder',
			command: ['claude', '-p', 'work on {story}; echo $HOME']
		});

		await show('features');
		q<HTMLInputElement>('new-check-name')!.value = 'unit';
		q<HTMLInputElement>('new-check-name')!.dispatchEvent(new Event('input', { bubbles: true }));
		q<HTMLTextAreaElement>('new-check-command')!.value = 'go\ntest\n./...';
		q<HTMLTextAreaElement>('new-check-command')!.dispatchEvent(
			new Event('input', { bubbles: true })
		);
		await settle();
		q<HTMLButtonElement>('add-check')!.click();
		await settle();
		expect(sent[1]).toEqual({ kind: 'check', name: 'unit', command: ['go', 'test', './...'] });

		await show('file-system');
		q<HTMLInputElement>('new-folder')!.value = 'relative';
		q<HTMLInputElement>('new-folder')!.dispatchEvent(new Event('input', { bubbles: true }));
		await settle();
		q<HTMLButtonElement>('add-folder')!.click();
		await settle();
		expect(sent[2]).toEqual({ kind: 'import', folder: 'relative', add: true });
		expect(q('said-import')!.textContent).toContain('is not an absolute, clean path');
		expect(q<HTMLInputElement>('new-folder')!.value).toBe('relative');

		await show('projects');
		q<HTMLButtonElement>('rotate-dashboard')!.click();
		await settle();
		expect(q('once-dashboard')!.textContent).toContain('http://x/login#token=abc');
	});

	describe('a change refused for a host action (S-1036)', () => {
		const OFF =
			'the host action "push" is not enabled for this project. On the host, in the project, run: flai serve enable push';
		const turnOn = (enabled: boolean) => ({
			method: 'settings.action',
			params: { action: 'push', on: true },
			label: 'Turn on push',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled
		});
		const addFolder = async (refusal: unknown) => {
			backend(view(true, true), { import: [403, refusal] });
			await show('file-system');
			q<HTMLInputElement>('new-folder')!.value = '/srv/git';
			q<HTMLInputElement>('new-folder')!.dispatchEvent(new Event('input', { bubbles: true }));
			await settle();
			q<HTMLButtonElement>('add-folder')!.click();
			await settle();
		};

		it('draws its Turn on as a button while settings is on', async () => {
			await addFolder({ error: OFF, action: 'push', actions: [turnOn(true)] });
			const said = q('said-import')!;
			expect(said.querySelector('[data-testid="refusal-message"]')!.textContent).toBe(
				'the host action "push" is not enabled for this project.'
			);
			expect(labels()).toEqual(['Turn on push']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it("offers Upgrade flai for an older flai's refusal with only the command", async () => {
			await addFolder({ error: OFF, enable: 'flai serve enable push' });
			expect(q('said-import')!.querySelector('[data-testid="refusal-upgrade"]')).not.toBeNull();
			expect(labels()).toEqual(['Upgrade flai']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it('draws no Turn on while settings is off, but that it is turned on only in a shell', async () => {
			await addFolder({
				error:
					'the host action "settings" is not enabled for every project. On the host, run: flai serve enable settings --all-projects',
				action: 'settings',
				enable: 'flai serve enable settings --all-projects'
			});
			expect(labels()).toEqual([]);
			shellOnly(q('said-import')!);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it("draws a host action toggle's refusal beside its row", async () => {
			backend(view(true, false), {
				action: [403, { error: OFF, action: 'push', actions: [turnOn(true)] }]
			});
			await show('features');
			const push = q<HTMLInputElement>('action-push')!;
			push.checked = true;
			push.dispatchEvent(new Event('change', { bubbles: true }));
			await settle();
			const beside = q('action-push-said')!;
			expect(beside.closest('li')!.contains(q('action-push'))).toBe(true);
			expect(
				[...beside.querySelectorAll('[data-testid="action-button"]')].map((b) =>
					b.textContent!.trim()
				)
			).toEqual(['Turn on push']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});
	});

	// S-0887, ADR-0341: the checks are the project's own on the host, beside its manifest's.
	describe("the project's own checks (S-0887, ADR-0341)", () => {
		/** A project with a check and a time limit of its own, and its manifest's beside them. */
		const own = (here: boolean, everywhere: boolean): SettingsView => {
			const v = view(here, everywhere);
			v.host!.checks = {
				commands: [{ name: 'e2e', command: ['scripts/e2e.sh', '{story}'] }],
				timeout_minutes: 30
			};
			v.host!.manifest_checks_timeout_minutes = 20;
			v.host!.checks_applies = {
				source: 'project',
				commands: [{ name: 'e2e', command: ['scripts/e2e.sh', '{story}'] }],
				timeout_minutes: 30,
				timeout_from: 'project'
			};
			return v;
		};
		const text = (id: string) => q(id)!.textContent!.replace(/\s+/g, ' ');

		it("lists the project's own checks, the manifest's, and which apply, and says they are the project's", async () => {
			backend(own(false, false));
			await show('features');
			expect(text('checks-scope')).toContain("this project's checks and time limit on this host");
			expect(text('checks-scope')).toContain("not every project's");
			expect(q('check-e2e')).not.toBeNull();
			expect(q<HTMLInputElement>('checks-timeout')!.value).toBe('30');
			expect(text('checks-manifest')).toContain('a time limit of 20 minutes');
			expect(text('checks-manifest')).toContain('make test');
			expect(q('checks-manifest')!.querySelector('[data-testid="listed-unit"]')).not.toBeNull();
			expect(text('checks-applies')).toContain(
				"the checks e2e (this project's own on this host), and a time limit of 30 minutes (this project's own on this host)"
			);
			expect(q('checks-own-none')).toBeNull();
			expect(q('checks-hostwide')).toBeNull();
		});

		it("says the manifest's apply while the project sets none, and the time limit's own source", async () => {
			const v = view(false, false);
			v.host!.checks = { commands: [], timeout_minutes: 0 };
			v.host!.checks_applies = {
				source: 'manifest',
				commands: [{ name: 'unit', command: ['make', 'test'] }],
				timeout_minutes: 15,
				timeout_from: 'default'
			};
			backend(v);
			await show('features');
			expect(text('checks-own-none')).toContain(
				"None set for this project on this host: the manifest's are used (unit)"
			);
			expect(text('checks-applies')).toContain(
				"the checks unit (the manifest's), and a time limit of 15 minutes (flai's default)"
			);
			// no time limit of its own: the field is empty, showing the one that applies
			const field = q<HTMLInputElement>('checks-timeout')!;
			expect(field.value).toBe('');
			expect(field.placeholder).toBe('15');
		});

		/** The view with a host-wide list the host still holds. */
		const hostwide = (here: boolean, everywhere: boolean): SettingsView => {
			const v = own(here, everywhere);
			v.host!.checks_hostwide = {
				commands: [{ name: 'golden', command: ['integration/scripts/scenario-golden-path.sh'] }],
				timeout_minutes: 45
			};
			return v;
		};
		/** The notice's button with this label. */
		const button = (label: string) =>
			[...q('checks-hostwide')!.querySelectorAll<HTMLButtonElement>('button')].find(
				(b) => b.textContent === label
			);
		/** How many times the page has read the settings. */
		const reads = () =>
			api.mock.calls.filter(([url, init]) => url === '/api/settings' && !init).length;

		it('says the host still holds a host-wide list, and the actions that settle it', async () => {
			const v = hostwide(true, true);
			backend(v);
			await show('features');
			const notice = text('checks-hostwide');
			expect(notice).toContain('The host still holds a host-wide list');
			expect(notice).toContain('golden, a time limit of 45 minutes');
			expect(notice).toContain('no run of this project reads it');
			expect(button('Move the checks')).toBeDefined();
			expect(button('Clear the checks')).toBeDefined();
			expect(notice).not.toContain('flai serve checks');
			// a flai whose runs still take it says so
			v.host!.checks_applies = { ...v.host!.checks_applies!, source: 'host-wide' };
			backend(v);
			await show('features');
			expect(text('checks-hostwide')).toContain("this project's runs take it while it is there");
			expect(text('checks-applies')).toContain("(the host's host-wide list)");
		});

		it('moves the list into this project, and reads flai again once the move passes (S-1040)', async () => {
			const v = hostwide(true, true);
			const sent = backend(v);
			const answers = api.getMockImplementation()!;
			api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
				if (url === '/api/actions') delete v.host!.checks_hostwide;
				return answers(url, init);
			});
			await show('features');
			const before = reads();
			button('Move the checks')!.click();
			await settle();
			expect(sent).toContainEqual(
				expect.objectContaining({
					method: 'settings.checks_move',
					params: {},
					host_action: 'settings'
				})
			);
			expect(reads()).toBe(before + 1);
			expect(q('checks-hostwide')).toBeNull();
		});

		it('asks before it clears the list, then clears it and reads flai again (S-1040)', async () => {
			const v = hostwide(true, true);
			const sent = backend(v);
			await show('features');
			button('Clear the checks')!.click();
			await settle();
			expect(sent).toHaveLength(0);
			expect(text('checks-hostwide')).toContain(
				'Clear the host-wide checks? The list and its timeout are removed for good and moved into no project.'
			);
			const before = reads();
			q<HTMLButtonElement>('action-confirm-yes')!.click();
			await settle();
			expect(sent).toContainEqual(
				expect.objectContaining({ method: 'settings.checks_clear', params: {} })
			);
			expect(reads()).toBe(before + 1);
			// the list the read still names keeps the notice, and the button shows the outcome
			expect(text('checks-hostwide')).toContain('Done.');
		});

		it('draws no button while settings is not on for every project, and says it is turned on in a shell', async () => {
			backend(hostwide(true, false));
			await show('features');
			expect(button('Move the checks')).toBeUndefined();
			expect(button('Clear the checks')).toBeUndefined();
			expect(q('checks-hostwide')!.querySelectorAll('[data-testid="action-off"]')).toHaveLength(2);
			expect(text('checks-hostwide')).toContain('is turned on only in a shell on the host');
		});

		it('says a refused move beside its button, and reads nothing again (S-1040)', async () => {
			const v = hostwide(true, true);
			backend(v);
			const answers = api.getMockImplementation()!;
			api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) =>
				url === '/api/actions'
					? answer(403, { error: 'settings is off for every project' })
					: answers(url, init)
			);
			await show('features');
			const before = reads();
			button('Move the checks')!.click();
			await settle();
			expect(text('checks-hostwide')).toContain('settings is off for every project');
			expect(reads()).toBe(before);
		});

		it('is read-only until settings is on for every project, though it changes this project alone', async () => {
			backend(own(true, false));
			await show('features');
			expect(q<HTMLButtonElement>('save-checks-timeout')!.disabled).toBe(true);
			expect(text('section-checks')).toContain(
				'needs the settings host action on for every project'
			);
			shellOnly(q('section-checks')!.querySelector('[data-testid="gate"]')!);
		});

		it('posts an add, a removal, and a time limit as check and checks_timeout', async () => {
			const sent = backend(own(true, true));
			await show('features');
			q<HTMLInputElement>('new-check-name')!.value = 'unit';
			q<HTMLInputElement>('new-check-name')!.dispatchEvent(new Event('input', { bubbles: true }));
			q<HTMLTextAreaElement>('new-check-command')!.value = 'make\ntest';
			q<HTMLTextAreaElement>('new-check-command')!.dispatchEvent(
				new Event('input', { bubbles: true })
			);
			await settle();
			q<HTMLButtonElement>('add-check')!.click();
			await settle();
			const remove = [...q('check-e2e')!.querySelectorAll('button')].find(
				(b) => b.textContent === 'Remove'
			)!;
			remove.click();
			await settle();
			const field = q<HTMLInputElement>('checks-timeout')!;
			field.value = '40';
			field.dispatchEvent(new Event('input', { bubbles: true }));
			await settle();
			q<HTMLButtonElement>('save-checks-timeout')!.click();
			await settle();
			expect(sent).toEqual([
				{ kind: 'check', name: 'unit', command: ['make', 'test'] },
				{ kind: 'check', name: 'e2e', command: null },
				{ kind: 'checks_timeout', minutes: 40 }
			]);
			expect(text('said-checks')).toContain('saved');
		});
	});

	describe('the reminder channel (S-1041)', () => {
		const text = (id: string) => q(id)!.textContent!.replace(/\s+/g, ' ');

		it('shows it on Features after the checks, read-only until settings is on everywhere', async () => {
			backend(view(true, false));
			await show('features');
			const section = q('section-notify')!;
			expect(section.previousElementSibling?.getAttribute('data-testid')).toBe('section-checks');
			expect(text('notify-webhook')).toBe('set, to https://ntfy.sh');
			expect(text('notify-command')).toBe('not set');
			const gate = section.querySelector('[data-testid="gate"]')!;
			expect(gate.querySelector('[data-testid="refusal-shell-only"]')).not.toBeNull();
			expect(section.textContent).not.toContain('flai serve enable');
			expect(q('notify-save')).toBeNull();
		});

		it('saves through settings and reads the settings again', async () => {
			const v = view(true, true);
			const sent = backend(v);
			await show('features');
			const reads = () => api.mock.calls.filter(([u, i]) => u === '/api/settings' && !i).length;
			const before = reads();
			v.host!.notify = {
				url_set: true,
				url_host: 'https://ntfy.sh',
				command_set: true,
				command_program: 'curl'
			};
			const field = q<HTMLInputElement>('notify-command-field')!;
			field.value = 'curl -d @- https://hook.example/x';
			field.dispatchEvent(new Event('input', { bubbles: true }));
			await settle();
			q<HTMLButtonElement>('notify-save')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'notify', command: 'curl -d @- https://hook.example/x' }]);
			expect(reads()).toBe(before + 1);
			expect(text('notify-command')).toBe('set, runs curl');
			expect(text('said-notify')).toContain('Saved the command');
		});
	});

	describe('projects (S-0122)', () => {
		const projects = (): SettingsView => {
			const v = view(true, false);
			v.host!.projects = {
				running: true,
				served: [
					{
						key: 'sf',
						name: 'system-flow',
						root: '/home/me/git/sf',
						from: 'registry',
						state: 'connected',
						since: '2026-09-26T06:00:00Z',
						settings: true
					},
					{
						key: 'blog',
						name: 'Blog',
						root: '/home/me/git/blog',
						from: 'registry',
						state: 'not-connected',
						last_error: 'dial: connection refused',
						settings: false
					},
					{
						key: 'notes',
						name: 'Notes',
						root: '/home/me/git/notes',
						from: 'import',
						below: '/home/me/git',
						state: 'connected',
						settings: true
					}
				],
				unserved: [
					{
						key: 'shop',
						name: 'Shop',
						root: '/home/me/git/shop',
						reason: 'no dashboard is known to serve it on',
						settings: true
					},
					{
						key: '',
						name: '',
						root: '/home/me/git/odd',
						reason: 'its system-flow.yaml does not load',
						settings: false
					},
					{
						key: 'diary',
						name: 'Diary',
						root: '/home/me/git/diary',
						reason: 'removed from the dashboard; flai serve project add /home/me/git/diary',
						removed: true,
						settings: true
					}
				]
			};
			return v;
		};

		it('lists each served project with its health, and the ones not served with why', async () => {
			backend(projects());
			await show('projects');
			expect(q('served-sf')!.textContent).toContain('/home/me/git/sf');
			expect(q('served-sf')!.textContent).toContain('connected since 2026-09-26 02:00 EDT');
			expect(q('served-blog')!.textContent).toContain('not connected: dial: connection refused');
			expect(
				q('served-blog')!.querySelector<HTMLButtonElement>('[data-testid="remove-project"]')!
					.disabled
			).toBe(true);
			const blogGate = q('served-blog')!.querySelector('[data-testid="gate"]')!;
			expect(blogGate.textContent).toContain(
				'To remove it here, the settings host action must be on'
			);
			shellOnly(blogGate);
			// served from below an import folder: where it comes from, and Remove (S-0123)
			expect(q('served-notes')!.textContent).toContain('below /home/me/git');
			expect(
				q('served-notes')!.querySelector<HTMLButtonElement>('[data-testid="remove-project"]')!
					.disabled
			).toBe(false);
			// removed from below a folder: said so, and Serve brings it back
			expect(q('unserved-diary')!.textContent).toContain(
				'Removed from the dashboard; Serve brings it back.'
			);
			expect(
				q('unserved-diary')!.querySelector<HTMLButtonElement>('[data-testid="serve-project"]')!
					.disabled
			).toBe(false);
			expect(q('unserved-shop')!.textContent).toContain('no dashboard is known to serve it on');
			expect(
				q('unserved-shop')!.querySelector<HTMLButtonElement>('[data-testid="serve-project"]')!
					.disabled
			).toBe(false);
			expect(
				q('unserved-/home/me/git/odd')!.querySelector<HTMLButtonElement>(
					'[data-testid="serve-project"]'
				)!.disabled
			).toBe(true);
		});

		it('removes a project only once it is confirmed, and says how to add it back', async () => {
			const sent = backend(projects());
			const refresh = vi.spyOn(switcher, 'refresh');
			await show('projects');
			q('served-sf')!.querySelector<HTMLButtonElement>('[data-testid="remove-project"]')!.click();
			flushSync();
			expect(q('confirm-remove')!.textContent).toContain('None of its files is touched');
			q<HTMLButtonElement>('confirm-remove-no')!.click();
			flushSync();
			expect(q('confirm-remove')).toBeNull();
			expect(sent).toEqual([]);

			q('served-sf')!.querySelector<HTMLButtonElement>('[data-testid="remove-project"]')!.click();
			flushSync();
			q<HTMLButtonElement>('confirm-remove-yes')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'unserve', root: '/home/me/git/sf', key: 'sf' }]);
			expect(q('said-projects')!.textContent).toContain('flai serve project add /home/me/git/sf');
			expect(refresh).toHaveBeenCalled();
			refresh.mockRestore();
		});

		it('removes a project served from below a folder, waits for the switcher to drop it, and says Serve brings it back (S-0123)', async () => {
			const sent = backend(projects(), {
				unserve: [200, { removed: { key: 'notes' }, listed_below: '/home/me/git' }]
			});
			switcher.list = [{ key: 'notes', name: 'Notes', connected: true }];
			let asked = 0;
			const refresh = vi.spyOn(switcher, 'refresh').mockImplementation(async () => {
				if (++asked === 2) switcher.list = [];
			});
			await show('projects');
			q('served-notes')!
				.querySelector<HTMLButtonElement>('[data-testid="remove-project"]')!
				.click();
			flushSync();
			expect(q('confirm-remove')!.textContent!.replace(/\s+/g, ' ')).toContain(
				'It is below /home/me/git, so it is listed below as removed, and Serve there brings it back'
			);
			q<HTMLButtonElement>('confirm-remove-yes')!.click();
			for (let i = 0; i < 20 && asked < 2; i++) {
				await new Promise((r) => setTimeout(r, 100));
				flushSync();
			}
			await settle();
			expect(sent).toEqual([{ kind: 'unserve', root: '/home/me/git/notes', key: 'notes' }]);
			expect(q('said-projects')!.textContent).toContain(
				'It is listed below as removed, and Serve there brings it back.'
			);
			expect(asked).toBe(2);
			refresh.mockRestore();
			switcher.list = [];
		});

		it('serves a removed project again and waits for the switcher to have it (S-0123)', async () => {
			const sent = backend(projects(), {
				serve: [200, { project: { key: 'diary' }, served_below: '/home/me/git', restored: true }]
			});
			const refresh = vi.spyOn(switcher, 'refresh').mockImplementation(async () => {
				switcher.list = [{ key: 'diary', name: 'Diary', connected: true }];
			});
			await show('projects');
			q('unserved-diary')!
				.querySelector<HTMLButtonElement>('[data-testid="serve-project"]')!
				.click();
			for (let i = 0; i < 20 && !q('said-projects')?.textContent?.includes('switcher'); i++) {
				await new Promise((r) => setTimeout(r, 100));
				flushSync();
			}
			expect(sent).toEqual([{ kind: 'serve', root: '/home/me/git/diary', key: 'diary' }]);
			expect(q('said-projects')!.textContent).toContain('diary is served, and in the switcher');
			refresh.mockRestore();
			switcher.list = [];
		});

		it('serves a project and waits for the switcher to have it', async () => {
			const sent = backend(projects());
			let asked = 0;
			const refresh = vi.spyOn(switcher, 'refresh').mockImplementation(async () => {
				if (++asked === 2) switcher.list = [{ key: 'shop', name: 'Shop', connected: true }];
			});
			await show('projects');
			q('unserved-shop')!
				.querySelector<HTMLButtonElement>('[data-testid="serve-project"]')!
				.click();
			for (let i = 0; i < 20 && !q('said-projects')?.textContent?.includes('switcher'); i++) {
				await new Promise((r) => setTimeout(r, 100));
				flushSync();
			}
			expect(sent).toEqual([{ kind: 'serve', root: '/home/me/git/shop', key: 'shop' }]);
			expect(q('said-projects')!.textContent).toContain('shop is served, and in the switcher');
			expect(asked).toBe(2);
			refresh.mockRestore();
			switcher.list = [];
		});

		it('says flai’s refusal', async () => {
			backend(projects(), {
				unserve: [403, { error: 'the host action "settings" is not enabled for /home/me/git/sf' }]
			});
			await show('projects');
			q('served-sf')!.querySelector<HTMLButtonElement>('[data-testid="remove-project"]')!.click();
			flushSync();
			q<HTMLButtonElement>('confirm-remove-yes')!.click();
			await settle();
			expect(q('said-projects')!.textContent).toContain('not enabled for /home/me/git/sf');
		});
	});

	// S-0295, ADR-0096: the shared paths, changed under the settings action and checked by anyone.
	describe('shared paths', () => {
		const shared = (here: boolean, patterns = ['docs/users/*.md', 'design/adrs']) => {
			const v = view(here, false);
			v.host!.shared = patterns;
			return v;
		};
		const type = (id: string, value: string) => {
			q<HTMLInputElement>(id)!.value = value;
			q<HTMLInputElement>(id)!.dispatchEvent(new Event('input', { bubbles: true }));
			flushSync();
		};
		const removeOf = (pattern: string) =>
			q(`shared-${pattern}`)!.querySelector<HTMLButtonElement>('[data-testid="remove-shared"]');

		it('lists the patterns read-only while settings is off, with no add field or remove button', async () => {
			backend(shared(false));
			await show('file-system');
			expect(q('shared-docs/users/*.md')!.textContent).toContain('docs/users/*.md');
			expect(q('shared-design/adrs')!.textContent).toContain('design/adrs');
			expect(removeOf('design/adrs')).toBeNull();
			expect(q('new-shared')).toBeNull();
			expect(q('add-shared')).toBeNull();
			shellOnly(q('section-shared')!.querySelector('[data-testid="gate"]')!);
			expect(q('section-shared')!.textContent).toContain(
				'An overlap inside a shared path holds no ready story'
			);
			// the check changes nothing, so it stays
			expect(q('shared-check-text')).not.toBeNull();
		});

		it('says when there are none, and leaves the section out when flai does not say', async () => {
			backend(shared(true, []));
			await show('file-system');
			expect(q('shared-none')!.textContent).toContain('None');
			backend(view(true, false));
			await show('file-system');
			expect(q('section-shared')).toBeNull();
		});

		it('adds a pattern, explaining the glob dialect beside the field, and clears the field', async () => {
			const sent = backend(shared(true), {
				shared: [200, { added: ['flai/cmd/**/*.go'], shared: [], warnings: [] }]
			});
			await show('file-system');
			expect(q('section-shared')!.textContent!.replace(/\s+/g, ' ')).toContain(
				'* within a folder, ** across folders, and a plain path covers everything under it'
			);
			type('new-shared', ' flai/cmd/**/*.go ');
			q<HTMLButtonElement>('add-shared')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'shared', action: 'add', pattern: 'flai/cmd/**/*.go' }]);
			expect(q('said-shared')!.textContent).toContain('added flai/cmd/**/*.go');
			expect(q<HTMLInputElement>('new-shared')!.value).toBe('');
		});

		it('removes a pattern', async () => {
			const sent = backend(shared(true), {
				shared: [200, { removed: ['design/adrs'], shared: ['docs/users/*.md'], warnings: [] }]
			});
			await show('file-system');
			expect(removeOf('design/adrs')!.getAttribute('aria-label')).toBe('Remove design/adrs');
			removeOf('design/adrs')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'shared', action: 'remove', pattern: 'design/adrs' }]);
			expect(q('said-shared')!.textContent).toContain('removed design/adrs');
		});

		it('shows flai’s refusal of a pattern inline, without the manifest’s path, and keeps the field', async () => {
			backend(shared(true), {
				shared: [
					400,
					{
						error:
							'/home/me/git/sf/system-flow.yaml: cannot add "design/adrs" to claims.shared: it is in the list already; nothing to add'
					}
				]
			});
			await show('file-system');
			type('new-shared', 'design/adrs');
			q<HTMLButtonElement>('add-shared')!.click();
			await settle();
			const said = q('said-shared')!;
			expect(said.getAttribute('role')).toBe('alert');
			expect(said.textContent!.trim()).toBe(
				'cannot add "design/adrs" to claims.shared: it is in the list already; nothing to add'
			);
			expect(q<HTMLInputElement>('new-shared')!.value).toBe('design/adrs');
		});

		it('checks a typed path, with settings off, and says which pattern matched or that none did', async () => {
			const sent = backend(shared(false), {
				shared_check: [
					200,
					{
						entries: [
							{
								entry: 'docs/users/flai.md',
								path: 'docs/users/flai.md',
								shared: true,
								pattern: 'docs/users/*.md'
							}
						],
						warnings: []
					}
				]
			});
			await show('file-system');
			type('shared-check-text', ' docs/users/flai.md ');
			q<HTMLButtonElement>('shared-check')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'shared_check', paths: ['docs/users/flai.md'] }]);
			expect(q('checked-docs/users/flai.md')!.textContent!.replace(/\s+/g, ' ')).toContain(
				'docs/users/flai.md: shared, inside docs/users/*.md'
			);

			backend(shared(false), {
				shared_check: [
					200,
					{
						entries: [{ entry: 'flai/cmd/', path: 'flai/cmd', shared: false }],
						warnings: []
					}
				]
			});
			type('shared-check-text', 'flai/cmd/');
			q<HTMLButtonElement>('shared-check')!.click();
			await settle();
			expect(q('checked-flai/cmd/')!.textContent!.replace(/\s+/g, ' ')).toContain(
				'flai/cmd/ (as flai/cmd): not shared: no pattern matches it'
			);
		});

		it('checks a story’s claim entry by entry, and says flai’s refusal of one it cannot find', async () => {
			const sent = backend(shared(true), {
				shared_check: [
					200,
					{
						entries: [
							{
								entry: 'design/adrs',
								path: 'design/adrs',
								shared: true,
								pattern: 'design/adrs',
								story: 'S-0001'
							},
							{ entry: 'flai/cmd', path: 'flai/cmd', shared: false, story: 'S-0001' }
						],
						warnings: []
					}
				]
			});
			await show('file-system');
			type('shared-check-text', 'S-0001');
			q<HTMLButtonElement>('shared-check')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'shared_check', story: 'S-0001' }]);
			expect(q('shared-checked')!.textContent).toContain("S-0001's claim:");
			// S-1054: the story whose claim was checked links its item page
			const story = q('shared-checked')!.querySelector('[data-testid="id-link"]')!;
			expect([story.textContent, story.getAttribute('href')]).toEqual(['S-0001', '/items/S-0001']);
			expect(q('checked-design/adrs')!.textContent!.replace(/\s+/g, ' ')).toContain(
				'shared, inside design/adrs'
			);
			expect(q('checked-flai/cmd')!.textContent).toContain('not shared');

			backend(shared(true), { shared_check: [404, { error: 'no story S-0999' }] });
			type('shared-check-text', 'S-0999');
			q<HTMLButtonElement>('shared-check')!.click();
			await settle();
			expect(q('shared-checked')!.getAttribute('role')).toBe('alert');
			expect(q('shared-checked')!.textContent).toContain('no story S-0999');
		});
	});

	// S-0491: the manifest's projects, the sub-projects of this project, read from project.info and
	// changed through settings.subproject while the settings action is on for the project.
	describe('sub-projects (S-0491)', () => {
		const subs = (): SubProject[] => [
			{ name: 'web', path: 'apps/web', kind: 'sveltekit', tags: ['ui', 'app'] },
			{ name: 'api', path: 'api', kind: 'go' }
		];
		const type = (id: string, value: string, within: ParentNode = document) => {
			const input = within.querySelector<HTMLInputElement>(`[data-testid="${id}"]`)!;
			input.value = value;
			input.dispatchEvent(new Event('input', { bubbles: true }));
			flushSync();
		};
		const button = (row: string, id: string) =>
			q(`subproject-${row}`)!.querySelector<HTMLButtonElement>(`[data-testid="${id}"]`);
		const manifestReads = () => api.mock.calls.filter(([url]) => url === '/api/manifest').length;

		it('lists each with its name, path, kind, and tags, read-only and saying why while settings is off', async () => {
			backend(view(false, false), {}, subs());
			await show('projects');
			const section = q('section-sub-projects')!;
			expect(section.querySelector('h2')!.textContent).toBe('Sub-projects of this project');
			const web = q('subproject-web')!.textContent!.replace(/\s+/g, ' ');
			expect(web).toContain('web');
			expect(web).toContain('apps/web');
			expect(web).toContain('sveltekit');
			expect(web).toContain('tags: ui, app');
			expect(q('subproject-api')!.textContent).toContain('go');
			expect(q('subproject-api')!.textContent).not.toContain('tags:');
			shellOnly(section.querySelector('[data-testid="gate"]')!);
			expect(section.querySelector('[data-testid="gate"]')!.textContent).not.toContain(
				'for every project'
			);
			expect(button('web', 'edit-subproject')).toBeNull();
			expect(button('web', 'remove-subproject')).toBeNull();
			expect(q('new-subproject')).toBeNull();
			expect(q('add-subproject')).toBeNull();
		});

		it('says when there are none, and what stops it reading them', async () => {
			backend(view(true, false));
			await show('projects');
			expect(q('subprojects-none')!.textContent).toContain('lists no sub-project');
			api.mockImplementation(async (url: string) =>
				url === '/api/manifest'
					? answer(500, { error: 'system-flow.yaml is missing layout.design' })
					: answer(200, view(true, false))
			);
			await show('projects');
			expect(q('subprojects-error')!.getAttribute('role')).toBe('alert');
			expect(q('subprojects-error')!.textContent).toContain('missing layout.design');
		});

		it('adds one with the kinds flai knows suggested, its path the name when left empty, says the folder it created, and reads the list again', async () => {
			const sent = backend(
				view(true, false),
				{
					subproject: [
						200,
						{
							action: 'add',
							subproject: { name: 'docs', path: 'docs', kind: 'node', tags: ['site', 'ui'] },
							created: 'docs',
							written: ['system-flow.yaml', 'docs/README.md']
						}
					]
				},
				subs()
			);
			await show('projects');
			expect(q('section-sub-projects')!.textContent!.replace(/\s+/g, ' ')).toContain(
				'A folder the project lacks is created'
			);
			const kinds = [...document.querySelectorAll('#subproject-kinds option')].map((o) =>
				o.getAttribute('value')
			);
			expect(kinds).toEqual(['go', 'node', 'python', 'rust', 'sveltekit', 'svelte', 'template']);
			expect(q('new-subproject-kind')!.getAttribute('list')).toBe('subproject-kinds');
			expect(q<HTMLButtonElement>('add-subproject')!.disabled).toBe(true);
			type('new-subproject-name', ' docs ');
			expect(q('new-subproject-path')!.getAttribute('placeholder')).toBe('docs');
			type('new-subproject-kind', 'node');
			type('new-subproject-tags', 'site, ui,');
			const reads = manifestReads();
			q<HTMLButtonElement>('add-subproject')!.click();
			await settle();
			expect(sent).toEqual([
				{
					kind: 'subproject',
					op: 'add',
					name: 'docs',
					subproject_kind: 'node',
					tags: ['site', 'ui']
				}
			]);
			expect(q('said-sub-projects')!.textContent).toContain(
				'added docs, and created its folder docs with a README.md'
			);
			expect(q<HTMLInputElement>('new-subproject-name')!.value).toBe('');
			expect(manifestReads()).toBeGreaterThan(reads);
		});

		it('edits one, sending only the keys that changed, tags as the whole list', async () => {
			const sent = backend(
				view(true, false),
				{
					subproject: [
						200,
						{
							action: 'set',
							subproject: { name: 'site', path: 'apps/site', kind: 'sveltekit', tags: [] },
							from: 'web',
							written: ['system-flow.yaml']
						}
					]
				},
				subs()
			);
			await show('projects');
			button('web', 'edit-subproject')!.click();
			flushSync();
			const row = q('subproject-web')!;
			expect(
				row.querySelector<HTMLInputElement>('[data-testid="edit-subproject-tags"]')!.value
			).toBe('ui, app');
			expect(button('web', 'save-subproject')!.disabled).toBe(true);
			type('edit-subproject-name', 'site', row);
			type('edit-subproject-path', 'apps/site', row);
			type('edit-subproject-tags', '', row);
			button('web', 'save-subproject')!.click();
			await settle();
			expect(sent).toEqual([
				{
					kind: 'subproject',
					op: 'set',
					name: 'web',
					new_name: 'site',
					path: 'apps/site',
					tags: []
				}
			]);
			expect(q('said-sub-projects')!.textContent).toContain('changed site');
		});

		it('removes one only once it is confirmed, and says its folder is left', async () => {
			const sent = backend(
				view(true, false),
				{
					subproject: [
						200,
						{ action: 'remove', subproject: subs()[1], written: ['system-flow.yaml'] }
					]
				},
				subs()
			);
			await show('projects');
			expect(button('api', 'remove-subproject')!.getAttribute('aria-label')).toBe('Remove api');
			button('api', 'remove-subproject')!.click();
			flushSync();
			expect(q('confirm-remove-subproject')!.textContent!.replace(/\s+/g, ' ')).toContain(
				'Its folder, api, and the files in it are left as they are'
			);
			q<HTMLButtonElement>('confirm-remove-subproject-no')!.click();
			flushSync();
			expect(q('confirm-remove-subproject')).toBeNull();
			expect(sent).toEqual([]);
			button('api', 'remove-subproject')!.click();
			flushSync();
			q<HTMLButtonElement>('confirm-remove-subproject-yes')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'subproject', op: 'remove', name: 'api' }]);
			expect(q('said-sub-projects')!.textContent).toContain(
				'removed api; its folder is left as it is'
			);
		});

		it('shows flai’s refusal as flai words it, and keeps the form', async () => {
			const why =
				'system-flow.yaml has a sub-project "web" already; give the new one another name, or set that one';
			backend(view(true, false), { subproject: [422, { error: why }] }, subs());
			await show('projects');
			type('new-subproject-name', 'web');
			type('new-subproject-kind', 'go');
			q<HTMLButtonElement>('add-subproject')!.click();
			await settle();
			const said = q('said-sub-projects')!;
			expect(said.getAttribute('role')).toBe('alert');
			expect(said.textContent!.trim()).toBe(why);
			expect(q<HTMLInputElement>('new-subproject-name')!.value).toBe('web');
		});
	});

	// S-0949: the Agents page is the agents' tiles and the chosen one's pane; the default agent's
	// section and the planning triggers' section are gone from it.
	it('shows the agents on the Agents page, and neither the default agent nor planning again', async () => {
		backend(view(true, false));
		await show('agents');
		expect(q('section-agents')!.contains(q('agent-tile-story-agent'))).toBe(true);
		expect(q('agent-tile-planner')).not.toBeNull();
		expect(q('section-default-agent')).toBeNull();
		expect(q('section-planning')).toBeNull();
		expect(q('save-default-agent')).toBeNull();
		expect(document.body.textContent).not.toContain('Planning again');
	});

	// S-0948: the Harnesses page is the project's named harnesses, in HarnessesPanel, beside the
	// host's command; its every-project box goes with each save.
	describe('the Harnesses page (S-0948)', () => {
		afterEach(() => {
			where.url = new URL('http://localhost/settings/harnesses');
		});

		it('shows the rail of harnesses and the host command in the one section', async () => {
			const v = named(view(true, true));
			backend(v);
			await show('harnesses');
			const section = q('section-agent')!;
			const tiles = [...section.querySelectorAll('[data-testid="harness-tile"]')];
			expect(tiles.map((t) => t.getAttribute('data-harness'))).toEqual(['Claude Code (Default)']);
			expect(section.contains(q('agent-host-command'))).toBe(true);
			expect(q<HTMLTextAreaElement>('agent-command')!.value).toBe('run-agent\n{story}');
		});

		it('saves a harness for every project only when the box is ticked (ADR-0261)', async () => {
			where.url = new URL('http://localhost/settings/harnesses?tab=permissions');
			const sent = backend(named(view(true, true)));
			await show('harnesses');
			const deny = pane<HTMLInputElement>('harness-input-deny_protected');
			deny.checked = true;
			deny.dispatchEvent(new Event('change', { bubbles: true }));
			await settle();
			pane<HTMLButtonElement>('harness-save').click();
			await settle();
			expect(sent[0]).toEqual({
				kind: 'harness',
				name: 'Claude Code (Default)',
				deny_protected: true
			});
			const every = q<HTMLInputElement>('agent-everywhere')!;
			every.checked = true;
			every.dispatchEvent(new Event('change', { bubbles: true }));
			await settle();
			pane<HTMLButtonElement>('harness-reset').click();
			await settle();
			expect(sent[1]).toEqual({
				kind: 'harness',
				name: 'Claude Code (Default)',
				reset: true,
				everywhere: true
			});
		});
	});

	// S-0574: a save reads the settings again; what was typed and not saved elsewhere stays.
	describe('a read after a save', () => {
		afterEach(() => {
			where.url = new URL('http://localhost/settings/harnesses');
		});
		/** The backend, with flai's own answer to a harness save written into what it reads next. */
		const answering = (v: SettingsView, onHarness: (sent: Sent) => void) => {
			const sent = backend(v);
			const plain = api.getMockImplementation()!;
			api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
				if (init?.method === 'POST') {
					const body = JSON.parse(init.body!) as Sent;
					if (body.kind === 'harness') onHarness(body);
				}
				return plain(url, init);
			});
			return sent;
		};
		const type = (el: HTMLInputElement | HTMLTextAreaElement, value: string) => {
			el.value = value;
			el.dispatchEvent(new Event('input', { bubbles: true }));
		};
		const args = () => pane<HTMLTextAreaElement>('harness-input-args');
		const onProgram = async (v: SettingsView) => {
			where.url = new URL('http://localhost/settings/harnesses?tab=program');
			await show('harnesses');
			return v;
		};

		it('keeps an unsaved edit in another section as typed', async () => {
			const v = named(view(true, true));
			const sent = answering(v, () => {});
			await onProgram(v);
			type(q<HTMLTextAreaElement>('agent-command')!, 'claude\n-p\nnew');
			type(q<HTMLInputElement>('agent-name')!, 'renamed');
			type(args(), '--verbose');
			await settle();
			pane<HTMLButtonElement>('harness-save').click();
			await settle();
			expect(sent[0]).toMatchObject({ kind: 'harness', name: 'Claude Code (Default)' });
			expect(api.mock.calls.filter(([, init]) => !init?.method).length).toBeGreaterThan(1);
			expect(q<HTMLTextAreaElement>('agent-command')!.value).toBe('claude\n-p\nnew');
			expect(q<HTMLInputElement>('agent-name')!.value).toBe('renamed');
		});

		it('shows what flai answered in the harness saved', async () => {
			const v = named(view(true, true));
			answering(v, () => {
				v.host!.agent.named_harnesses![0] = {
					...v.host!.agent.named_harnesses![0],
					args: ['--verbose', '--as-flai-wrote-it']
				};
			});
			await onProgram(v);
			type(args(), '--verbose');
			await settle();
			pane<HTMLButtonElement>('harness-save').click();
			await settle();
			expect(args().value).toBe('--verbose\n--as-flai-wrote-it');
		});

		it('shows the defaults after Back to the defaults, over what was typed', async () => {
			const v = named(view(true, true));
			v.host!.agent.named_harnesses![0].args = ['--set-by-the-host'];
			answering(v, (body) => {
				if (body.reset)
					v.host!.agent.named_harnesses![0] = {
						...v.host!.agent.named_harnesses![0],
						args: undefined
					};
			});
			await onProgram(v);
			type(args(), '--typed');
			await settle();
			pane<HTMLButtonElement>('harness-reset').click();
			await settle();
			expect(args().value).toBe('');
		});
	});

	describe('the IDs flai names (S-1084)', () => {
		const type = (id: string, value: string) => {
			q<HTMLInputElement>(id)!.value = value;
			q<HTMLInputElement>(id)!.dispatchEvent(new Event('input', { bubbles: true }));
			flushSync();
		};
		const press = async (id: string) => {
			q<HTMLButtonElement>(id)!.click();
			await settle();
		};
		const shared = () => {
			const v = view(true, true);
			v.host!.shared = ['design/adrs'];
			return v;
		};

		it('links them in a refused save, in a new tab, and keeps what was typed', async () => {
			const why = 'S-0042 holds /home/me/git: see TH-0007';
			backend(view(true, true), { import: [400, { error: why }] });
			await show('file-system');
			type('new-folder', '/home/me/git');
			await press('add-folder');
			const said = q('said-import')!;
			expect(said.textContent).toBe(why);
			expect(leads(said)).toEqual([STORY, ['TH-0007', '/threads?thread=TH-0007', '_blank']]);
			expect(q<HTMLInputElement>('new-folder')!.value).toBe('/home/me/git');
		});

		it('reads a save that passed as before, with no link', async () => {
			backend(view(true, true));
			await show('file-system');
			type('new-folder', '/home/me/src');
			await press('add-folder');
			expect(q('said-import')!.textContent).toBe('saved');
			expect(leads(q('said-import')!)).toEqual([]);
		});

		it('links them in a refused host action, beside its row', async () => {
			backend(view(true, false), { action: [400, { error: 'S-0042 is pushing' }] });
			await show('features');
			const box = q<HTMLInputElement>('action-push')!;
			box.checked = true;
			box.dispatchEvent(new Event('change', { bubbles: true }));
			await settle();
			expect(q('action-push-said')!.textContent).toBe('S-0042 is pushing');
			expect(leads(q('action-push-said')!)).toEqual([STORY]);
		});

		it('links them in why the settings and the sub-projects could not be read', async () => {
			api.mockImplementation(async () => answer(500, { error: 'S-0042 broke system-flow.yaml' }));
			await show('features');
			expect(leads(document.querySelector('[role="alert"]')!)).toEqual([STORY]);
			api.mockImplementation(async (url: string) =>
				url === '/api/manifest'
					? answer(500, { error: 'S-0042 broke projects' })
					: answer(200, view(true, false))
			);
			await show('projects');
			expect(q('subprojects-error')!.textContent).toBe('S-0042 broke projects');
			expect(leads(q('subprojects-error')!)).toEqual([STORY]);
		});

		it('links them in why flai could not be reached for the settings', async () => {
			api.mockRejectedValue(new Error('no answer while S-0042 deploys'));
			await show('features');
			expect(leads(document.querySelector('[role="alert"]')!)).toEqual([STORY]);
		});

		it("links them in a shared path check's error and warnings", async () => {
			backend(shared(), { shared_check: [404, { error: 'no claim on S-0042' }] });
			await show('file-system');
			type('shared-check-text', 'S-0042');
			await press('shared-check');
			expect(q('shared-checked')!.textContent).toBe('no claim on S-0042');
			expect(leads(q('shared-checked')!)).toEqual([STORY]);
			backend(shared(), {
				shared_check: [200, { entries: [], warnings: ['S-0042 claims nothing', 'none matched'] }]
			});
			type('shared-check-text', 'docs');
			await press('shared-check');
			const [named, plain] = [...q('shared-checked')!.querySelectorAll('p')].slice(-2);
			expect(named.textContent).toBe('S-0042 claims nothing');
			expect(leads(named)).toEqual([STORY]);
			expect(plain.textContent).toBe('none matched');
			expect(leads(plain)).toEqual([]);
		});

		it('keeps them text in the Projects section, which is about other projects', async () => {
			const v = view(true, true);
			v.host!.projects = {
				running: true,
				served: [
					{
						key: 'sf',
						name: 'system-flow',
						root: '/home/me/git/sf',
						from: 'registry',
						state: 'connected',
						settings: true
					}
				],
				unserved: []
			};
			backend(v, { unserve: [400, { error: 'S-0042 is in progress there' }] });
			await show('projects');
			q('served-sf')!.querySelector<HTMLButtonElement>('[data-testid="remove-project"]')!.click();
			flushSync();
			await press('confirm-remove-yes');
			expect(q('said-projects')!.textContent!.trim()).toBe('S-0042 is in progress there');
			expect(leads(q('section-projects')!)).toEqual([]);

			v.host!.projects = { running: true, served: [], unserved: [], error: 'S-0042 broke it' };
			backend(v);
			await show('projects');
			const alert = q('section-projects')!.querySelector('[role="alert"]')!;
			expect(alert.textContent).toBe('S-0042 broke it');
			expect(leads(q('section-projects')!)).toEqual([]);
		});
	});
});
