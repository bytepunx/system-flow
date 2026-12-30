// S-0948: the Harnesses page's rail and tabs. Each tile shows a harness's name, whether it is on,
// and its agents as used/total with a tooltip naming them; the selected harness's settings are in
// tabs, its name and tab in the address; a tile's menu enables or disables, clones under a name it
// asks for, and deletes once asked, Delete unavailable with why while an agent uses the harness;
// Add harness and Save say a refusal beside its field; Test lays a failed check beside its field;
// and while the settings host action is off nothing changes and the page says it is turned on
// only in a shell, naming no command. S-1036: a change refused for a host action draws Refusal, its
// Turn on a button, Upgrade flai for an older flai's refusal with only the command.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { AgentUse, HarnessProbe, NamedHarness, SettingsView } from '$lib/settings';

const at = vi.hoisted(() => ({
	url: new URL('http://localhost/settings/harnesses'),
	moved: () => {}
}));
// SvelteKit's page is reactive: the url is read again once a goto has changed it.
vi.mock('$app/state', async () => {
	const { createSubscriber } = await import('svelte/reactivity');
	const follows = createSubscriber((update) => {
		at.moved = update;
		return () => {};
	});
	return {
		page: {
			get url() {
				follows();
				return at.url;
			}
		}
	};
});
const goto = vi.hoisted(() =>
	vi.fn(async (to: string) => {
		at.url = new URL(to, at.url);
		at.moved();
	})
);
vi.mock('$app/navigation', () => ({ goto }));
const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

import HarnessesPanel from './HarnessesPanel.svelte';

const settle = async () => {
	for (let i = 0; i < 8; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const q = <T extends HTMLElement = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
const tile = (name: string) =>
	document.querySelector<HTMLButtonElement>(`[data-testid=harness-tile][data-harness="${name}"]`)!;
const within = (el: Element, id: string) => el.querySelector<HTMLElement>(`[data-testid="${id}"]`)!;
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
function type(el: HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement, value: string) {
	el.value = value;
	el.dispatchEvent(
		new Event(el instanceof HTMLSelectElement ? 'change' : 'input', { bubbles: true })
	);
	flushSync();
}

const use = (key: string, resolved: string, enabled = true): AgentUse => ({
	key,
	harness: '',
	resolved,
	model: '',
	enabled
});
const defaultHarness: NamedHarness = {
	name: 'Claude Code (Default)',
	type: 'claude-code',
	enabled: true,
	default: true,
	from: 'default',
	used_by: ['agent', 'agent.roles.explore', 'digest.agent']
};
const fast: NamedHarness = {
	name: 'Fast',
	type: 'claude-code',
	enabled: true,
	default: false,
	from: 'project',
	program: '/opt/claude',
	args: ['--permission-mode', 'default'],
	guard_capable: true,
	ask_capable: true,
	key_env: 'LITELLM_API_KEY',
	key_set: false,
	used_by: ['planning.agent', 'roles.reviewer.agent']
};
const sandbox: NamedHarness = {
	name: 'Sandbox',
	type: 'container',
	enabled: false,
	default: false,
	from: 'project',
	images: { 'claude-code': 'my-image:1' },
	network: 'agents',
	used_by: []
};

function view(here = true): SettingsView {
	return {
		here,
		everywhere: false,
		enable: 'flai serve enable settings',
		enable_everywhere: 'flai serve enable settings --all-projects',
		host: {
			actions: [],
			agent: {
				name: 'agent',
				command: [],
				harnesses: {},
				named_harnesses: [defaultHarness, fast, sandbox],
				agents: [
					use('agent', 'Claude Code (Default)'),
					use('agent.roles.explore', 'Claude Code (Default)'),
					use('planning.agent', 'Fast'),
					use('digest.agent', 'Claude Code (Default)', false),
					use('roles.reviewer.agent', 'Fast')
				],
				agents_count: 5
			},
			checks: { commands: [], timeout_minutes: 0 },
			import_roots: []
		}
	};
}

type Sent = { kind: string } & Record<string, unknown>;
/** Answers each POST, by its kind, with answers[kind] or 200; records what was sent. */
function backend(answers: Record<string, [number, unknown]> = {}) {
	const sent: Sent[] = [];
	api.mockImplementation(async (url: string, init?: { body?: string }) => {
		if (url === '/api/host') return answer(200, { host_enabled: true });
		const body = JSON.parse(init!.body!) as Sent;
		sent.push(body);
		const [status, res] = answers[body.kind] ?? [200, { ok: true }];
		return answer(status, res);
	});
	return sent;
}

describe('HarnessesPanel (S-0948)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const onsaved = vi.fn();
	beforeEach(() => {
		at.url = new URL('http://localhost/settings/harnesses');
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		goto.mockClear();
		onsaved.mockReset();
		document.body.innerHTML = '';
	});
	const show = async (v: SettingsView = view(), everywhere = false) => {
		c = mount(HarnessesPanel, { target: document.body, props: { view: v, everywhere, onsaved } });
		await settle();
	};
	const openMenu = async (name: string) => {
		tile(name).dispatchEvent(
			new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 40, clientY: 40 })
		);
		await settle();
		return q('harness-menu');
	};
	const pick = async (action: string) => {
		q('harness-menu')!.querySelector<HTMLButtonElement>(`[data-action="${action}"]`)!.click();
		await settle();
	};

	describe('the rail', () => {
		it('lists every harness with whether it is on and its agents as used/total, named in a tooltip', async () => {
			await show();
			const tiles = [...document.querySelectorAll('[data-testid="harness-tile"]')];
			expect(tiles.map((t) => t.getAttribute('data-harness'))).toEqual([
				'Claude Code (Default)',
				'Fast',
				'Sandbox'
			]);
			const count = within(tile('Claude Code (Default)'), 'harness-tile-count');
			expect(count.textContent).toBe('3/5');
			expect(count.title).toBe('Used by story agent, explore, curator (off)');
			expect(within(tile('Fast'), 'harness-tile-count').title).toBe('Used by planner, reviewer');
			expect(within(tile('Sandbox'), 'harness-tile-count').textContent).toBe('0/5');
			expect(within(tile('Sandbox'), 'harness-tile-count').title).toBe('No agent uses it');
			expect(within(tile('Fast'), 'harness-tile-state').textContent).toBe('on');
			expect(within(tile('Sandbox'), 'harness-tile-state').textContent).toBe('off');
			// the first is selected while the address names none
			expect(tile('Claude Code (Default)').getAttribute('aria-current')).toBe('true');
		});

		it('says so when flai lists no harnesses', async () => {
			const v = view();
			v.host!.agent.named_harnesses = undefined;
			await show(v);
			expect(q('harnesses-none')!.textContent).toContain('older than this dashboard');
			expect(q('harness-rail')).toBeNull();
		});
	});

	describe('the tabs', () => {
		it("shows the selected harness's settings in its type's tabs, the harness and tab in the address", async () => {
			await show();
			tile('Sandbox').click();
			await settle();
			expect(goto).toHaveBeenLastCalledWith('/settings/harnesses?harness=Sandbox', {
				replaceState: true,
				keepFocus: true,
				noScroll: true
			});
			expect(q('harness-pane')!.getAttribute('data-harness')).toBe('Sandbox');
			const tabs = [...document.querySelectorAll('[role="tab"]')].map((t) => t.textContent);
			expect(tabs).toEqual(['General', 'Program', 'Permissions', 'Container', 'Provider']);
			q<HTMLButtonElement>('harness-tabs-tab-container')!.click();
			await settle();
			expect(at.url.search).toBe('?harness=Sandbox&tab=container');
			expect(q<HTMLTextAreaElement>('harness-input-images')!.value).toBe('claude-code=my-image:1');
			expect(q<HTMLTextAreaElement>('harness-input-images')!.disabled).toBe(true);
			expect(q('harness-command-images')!.textContent).toContain(
				'flai serve agent harness "Sandbox" --image <inner>=<image>'
			);
			// a harness without a Container tab drops it from the address, and shows its first
			tile('Fast').click();
			await settle();
			expect(at.url.search).toBe('?harness=Fast');
			expect(q('harness-tabs-tab-general')!.getAttribute('aria-selected')).toBe('true');
		});

		it('opens the harness and tab the address names', async () => {
			at.url = new URL('http://localhost/settings/harnesses?harness=Fast&tab=permissions');
			await show();
			expect(tile('Fast').getAttribute('aria-current')).toBe('true');
			expect(q<HTMLSelectElement>('harness-input-guard')!.value).toBe('');
			expect(q('harness-guard-gives-up')!.textContent).toContain(
				'Fast runs flai guard, so this changes nothing here.'
			);
			expect(q('harness-deny-gives-up')!.textContent).toContain(
				'Fast asks before a protected write'
			);
		});

		it('saves only what changed, and says the key variable is not set, never a key', async () => {
			at.url = new URL('http://localhost/settings/harnesses?harness=Fast&tab=provider');
			const sent = backend();
			await show();
			expect(q('harness-key')!.textContent).toContain(
				"LITELLM_API_KEY is not set in flai serve's environment"
			);
			expect(q<HTMLButtonElement>('harness-save')!.disabled).toBe(true);
			type(q<HTMLInputElement>('harness-input-base_url')!, ' http://127.0.0.1:4000 ');
			q<HTMLButtonElement>('harness-save')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'harness', name: 'Fast', base_url: 'http://127.0.0.1:4000' }]);
			expect(q('harnesses-said')!.textContent).toContain('saved');
			expect(onsaved).toHaveBeenCalledOnce();
		});

		it('saves for every project when that is chosen', async () => {
			at.url = new URL('http://localhost/settings/harnesses?harness=Fast&tab=permissions');
			const sent = backend();
			const v = view();
			v.everywhere = true;
			await show(v, true);
			const deny = q<HTMLInputElement>('harness-input-deny_protected')!;
			deny.checked = true;
			deny.dispatchEvent(new Event('change', { bubbles: true }));
			flushSync();
			q<HTMLButtonElement>('harness-save')!.click();
			await settle();
			expect(sent).toEqual([
				{ kind: 'harness', name: 'Fast', deny_protected: true, everywhere: true }
			]);
		});
	});

	describe('the menu', () => {
		it('disables a harness that is on, and enables one that is off', async () => {
			const sent = backend();
			await show();
			const menu = await openMenu('Fast');
			const items = [...menu!.querySelectorAll('[role="menuitem"]')].map((b) => b.textContent);
			expect(items[0]).toBe('Disable');
			expect(items[1]).toBe('Clone…');
			expect(items[2]).toContain('Delete…');
			await pick('toggle');
			expect(sent).toEqual([{ kind: 'harness', name: 'Fast', enabled: false }]);
			expect(q('harness-menu')).toBeNull();
			expect(q('harnesses-said')!.textContent).toContain('disabled Fast');
			expect(onsaved).toHaveBeenCalledOnce();
			await openMenu('Sandbox');
			await pick('toggle');
			expect(sent[1]).toEqual({ kind: 'harness', name: 'Sandbox', enabled: true });
		});

		it('disables Delete while an agent uses the harness, and says why', async () => {
			await show();
			const menu = await openMenu('Fast');
			const del = menu!.querySelector<HTMLButtonElement>('[data-action="delete"]')!;
			expect(del.disabled).toBe(true);
			const why =
				'Used by planner, reviewer: point each at another harness on the Agents page first';
			expect(del.title).toBe(why);
			expect(del.textContent).toContain(why);
			await pick('clone');
			const def = await openMenu('Claude Code (Default)');
			const defDel = def!.querySelector<HTMLButtonElement>('[data-action="delete"]')!;
			expect(defDel.disabled).toBe(true);
			expect(defDel.textContent).toContain('is not removed: disable it instead');
		});

		it('deletes a harness no agent uses only once asked', async () => {
			const sent = backend();
			await show();
			await openMenu('Sandbox');
			await pick('delete');
			expect(at.url.searchParams.get('harness')).toBe('Sandbox');
			expect(q('harness-delete')!.textContent).toContain(
				'Remove the harness Sandbox from this project? Its settings are lost.'
			);
			q<HTMLButtonElement>('harness-delete-no')!.click();
			await settle();
			expect(q('harness-delete')).toBeNull();
			expect(sent).toEqual([]);
			await openMenu('Sandbox');
			await pick('delete');
			q<HTMLButtonElement>('harness-delete-yes')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'harness', name: 'Sandbox', remove: true }]);
			expect(q('harnesses-said')!.textContent).toContain('removed Sandbox');
			expect(at.url.searchParams.get('harness')).toBeNull();
		});

		it('clones under the name it asks for, refusing a taken one beside the field', async () => {
			const sent = backend();
			await show();
			await openMenu('Fast');
			await pick('clone');
			const name = q<HTMLInputElement>('harness-clone-name')!;
			type(name, 'Sandbox');
			q<HTMLButtonElement>('harness-clone-yes')!.click();
			await settle();
			expect(sent).toEqual([]);
			expect(q('harness-clone-refused')!.textContent).toContain(
				'this project lists a harness named "Sandbox" already'
			);
			expect(name.getAttribute('aria-invalid')).toBe('true');
			type(name, ' Fast (careful) ');
			q<HTMLButtonElement>('harness-clone-yes')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'harness', name: 'Fast', clone: 'Fast (careful)' }]);
			expect(q('harnesses-said')!.textContent).toContain('cloned Fast as Fast (careful)');
			expect(at.url.searchParams.get('harness')).toBe('Fast (careful)');
		});

		it('opens on a long press on touch', async () => {
			await show();
			vi.useFakeTimers();
			try {
				const down = new MouseEvent('pointerdown', { bubbles: true, clientX: 5, clientY: 5 });
				Object.defineProperty(down, 'pointerType', { value: 'touch' });
				tile('Sandbox').dispatchEvent(down);
				vi.advanceTimersByTime(499);
				flushSync();
				expect(q('harness-menu')).toBeNull();
				vi.advanceTimersByTime(1);
				flushSync();
				expect(q('harness-menu')!.getAttribute('aria-label')).toBe('Sandbox actions');
			} finally {
				vi.useRealTimers();
			}
		});
	});

	describe('refusals beside their fields', () => {
		it('refuses a taken name before sending, and says flai’s refusal beside its field', async () => {
			const sent = backend({
				harness: [400, { error: 'type "gemini" is no adapter\'s: give one of claude-code' }]
			});
			await show();
			q<HTMLButtonElement>('harness-add-open')!.click();
			await settle();
			type(q<HTMLInputElement>('harness-add-name')!, 'Fast');
			q<HTMLButtonElement>('harness-add-yes')!.click();
			await settle();
			expect(sent).toEqual([]);
			expect(q('harness-add-refused-name')!.textContent).toContain(
				'this project lists a harness named "Fast" already'
			);
			type(q<HTMLInputElement>('harness-add-name')!, 'New one');
			type(q<HTMLSelectElement>('harness-add-type')!, 'opencode');
			q<HTMLButtonElement>('harness-add-yes')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'harness', name: 'New one', add: true, type: 'opencode' }]);
			expect(q('harness-add-refused-name')).toBeNull();
			expect(q('harness-add-refused-type')!.textContent).toContain('is no adapter');
		});

		it('adds a harness and selects it', async () => {
			const sent = backend();
			await show();
			q<HTMLButtonElement>('harness-add-open')!.click();
			await settle();
			type(q<HTMLInputElement>('harness-add-name')!, ' Gateway ');
			q<HTMLButtonElement>('harness-add-yes')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'harness', name: 'Gateway', add: true, type: 'claude-code' }]);
			expect(q('harness-add')).toBeNull();
			expect(onsaved).toHaveBeenCalledOnce();
			expect(at.url.searchParams.get('harness')).toBe('Gateway');
		});

		it("says flai's refusal of a setting beside its field, and marks its tab", async () => {
			at.url = new URL('http://localhost/settings/harnesses?harness=Fast&tab=provider');
			const url = 'agent.harnesses.Fast.base_url "x" is not an absolute URL';
			const fix = 'write one such as https://litellm.example.com';
			backend({ harness: [400, { error: `${url}; ${fix}` }] });
			await show();
			type(q<HTMLInputElement>('harness-input-base_url')!, 'x');
			q<HTMLButtonElement>('harness-save')!.click();
			await settle();
			expect(q('harness-refused-base_url')!.textContent).toContain(`${url}; ${fix}`);
			expect(q('harness-input-base_url')!.getAttribute('aria-invalid')).toBe('true');
			expect(q('harness-tabs-tab-provider')!.textContent).toBe('Provider (fix)');
			expect(q('harnesses-said')!.textContent).toContain('flai refused what is marked');
			expect(onsaved).not.toHaveBeenCalled();
		});
	});

	describe('Test', () => {
		const probe: HarnessProbe & { warnings: string[] } = {
			harness: 'Sandbox',
			type: 'container',
			passed: false,
			checks: [
				{ name: 'program', state: 'passed', detail: 'docker is /usr/bin/docker' },
				{ name: 'guard', state: 'skipped', detail: "in a container the guard is the image's own" },
				{
					name: 'image',
					state: 'failed',
					detail: "claude-code's image my-image:1 is not on this host",
					fix: 'pull or build my-image:1'
				}
			],
			warnings: ['flai serve was started without docker on its PATH']
		};

		it("runs settings.harness_test and shows each check's outcome, a failed one beside its field", async () => {
			at.url = new URL('http://localhost/settings/harnesses?harness=Sandbox');
			const sent = backend({ harness_test: [200, probe] });
			await show();
			q<HTMLButtonElement>('harness-test')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'harness_test', name: 'Sandbox' }]);
			expect(q('harness-check-program')!.getAttribute('data-state')).toBe('passed');
			expect(q('harness-check-guard')!.getAttribute('data-state')).toBe('skipped');
			expect(q('harness-check-image')!.textContent).toContain('failed');
			expect(q('harness-checks')!.textContent).toContain(
				'flai serve was started without docker on its PATH'
			);
			expect(q('harness-tabs-tab-container')!.textContent).toBe('Container (fix)');
			q<HTMLButtonElement>('harness-tabs-tab-container')!.click();
			await settle();
			expect(q('harness-failed-images')!.textContent).toContain(
				"claude-code's image my-image:1 is not on this host; pull or build my-image:1"
			);
			expect(onsaved).not.toHaveBeenCalled();
		});
	});

	describe('while the settings host action is off', () => {
		const probe = (): HarnessProbe => ({
			harness: 'Fast',
			type: 'claude-code',
			passed: true,
			checks: []
		});

		it('changes nothing, and says settings is turned on only in a shell, naming no command', async () => {
			at.url = new URL('http://localhost/settings/harnesses?harness=Fast&tab=provider');
			const sent = backend({ harness_test: [200, probe()] });
			await show(view(false));
			expect(q('harnesses-gate')!.textContent).toContain(
				'Changing a harness needs the settings host action for this project.'
			);
			expect(within(q('harnesses-gate')!, 'refusal-shell-only').textContent).toContain(
				'host action is turned on only in a shell on the host.'
			);
			expect(within(q('harnesses-gate')!, 'refusal-why')).not.toBeNull();
			expect(document.querySelectorAll('[data-testid="action-button"]')).toHaveLength(0);
			expect(document.body.textContent).not.toContain('flai serve enable');
			expect(q<HTMLButtonElement>('harness-add-open')!.disabled).toBe(true);
			expect(q<HTMLInputElement>('harness-input-base_url')!.disabled).toBe(true);
			expect(q<HTMLButtonElement>('harness-save')!.disabled).toBe(true);
			expect(q<HTMLButtonElement>('harness-reset')!.disabled).toBe(true);
			expect(q('harness-menu-button')).toBeNull();
			expect(await openMenu('Fast')).toBeNull();
			// Test reads and changes nothing, so it stays
			expect(q<HTMLButtonElement>('harness-test')!.disabled).toBe(false);
			q<HTMLButtonElement>('harness-test')!.click();
			await settle();
			expect(sent).toEqual([{ kind: 'harness_test', name: 'Fast' }]);
		});
	});

	describe('a change refused for a host action (S-1036)', () => {
		const OFF =
			'the host action "kluster" is not enabled for this project. On the host, in the project, run: flai serve enable kluster';
		const turnOn = (enabled: boolean) => ({
			method: 'settings.action',
			params: { action: 'kluster', on: true },
			label: 'Turn on kluster',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled
		});
		const labels = () =>
			[...document.querySelectorAll('[data-testid="action-button"]')].map((b) =>
				b.textContent!.trim()
			);
		const saveRefused = async (refusal: Record<string, unknown>) => {
			at.url = new URL('http://localhost/settings/harnesses?harness=Fast&tab=provider');
			backend({ harness: [403, refusal] });
			await show();
			type(q<HTMLInputElement>('harness-input-base_url')!, 'https://litellm.example.com');
			q<HTMLButtonElement>('harness-save')!.click();
			await settle();
		};

		it('draws its Turn on as a button while settings is on', async () => {
			await saveRefused({
				error: OFF,
				action: 'kluster',
				enable: 'flai serve enable kluster',
				actions: [turnOn(true)]
			});
			expect(within(q('harnesses-said')!, 'refusal-message').textContent).toBe(
				'the host action "kluster" is not enabled for this project.'
			);
			expect(labels()).toEqual(['Turn on kluster']);
			expect(q('harness-refused-base_url')).toBeNull();
			expect(document.body.textContent).not.toContain('flai serve enable');
			expect(onsaved).not.toHaveBeenCalled();
		});

		it("offers Upgrade flai for an older flai's refusal with only the command", async () => {
			await saveRefused({ error: OFF, enable: 'flai serve enable kluster' });
			expect(within(q('harnesses-said')!, 'refusal-upgrade')).not.toBeNull();
			expect(labels()).toEqual(['Upgrade flai']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it('draws no Turn on while settings is off, but that it is turned on only in a shell', async () => {
			await saveRefused({
				error:
					'the host action "settings" is not enabled for this project. On the host, in the project, run: flai serve enable settings',
				action: 'settings',
				enable: 'flai serve enable settings'
			});
			expect(labels()).toEqual([]);
			expect(within(q('harnesses-said')!, 'refusal-shell-only').textContent).toContain(
				'turned on only in a shell on the host.'
			);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it('says a refusal of an add for a host action beside the change, not under its fields', async () => {
			backend({ harness: [403, { error: OFF, action: 'kluster', actions: [turnOn(true)] }] });
			await show();
			q<HTMLButtonElement>('harness-add-open')!.click();
			await settle();
			type(q<HTMLInputElement>('harness-add-name')!, 'Gateway');
			q<HTMLButtonElement>('harness-add-yes')!.click();
			await settle();
			expect(q('harness-add-refused')).toBeNull();
			expect(labels()).toEqual(['Turn on kluster']);
		});
	});

	describe('the IDs flai names (S-1084)', () => {
		const press = async (id: string) => {
			q<HTMLButtonElement>(id)!.click();
			await settle();
		};
		const provider = async () => {
			at.url = new URL('http://localhost/settings/harnesses?harness=Fast&tab=provider');
			await show();
			type(q<HTMLInputElement>('harness-input-base_url')!, 'x');
		};

		it('links them in the reason beside a refused field, in a new tab, keeping what was typed', async () => {
			const why = 'agent.harnesses.Fast.base_url is held by S-0042';
			backend({ harness: [400, { error: why }] });
			await provider();
			await press('harness-save');
			expect(q('harness-refused-base_url')!.textContent!.trim()).toBe(why);
			expect(leads(q('harness-refused-base_url')!)).toEqual([STORY]);
			expect(leads(q('harnesses-said')!)).toEqual([]);
			expect(q<HTMLInputElement>('harness-input-base_url')!.value).toBe('x');
		});

		it('links them in why flai could not be reached, and none in a save that passed', async () => {
			api.mockRejectedValue(new Error('no answer while S-0042 deploys'));
			await provider();
			await press('harness-test');
			expect(q('harnesses-said')!.textContent).toBe('no answer while S-0042 deploys');
			expect(leads(q('harnesses-said')!)).toEqual([STORY]);
			backend();
			await press('harness-save');
			expect(q('harnesses-said')!.textContent).toBe('saved');
			expect(leads(q('harnesses-said')!)).toEqual([]);
		});

		it("links them in a check's detail and fix, its reason beside the field, and a test's warnings", async () => {
			at.url = new URL('http://localhost/settings/harnesses?harness=Sandbox&tab=container');
			const probe: HarnessProbe & { warnings: string[] } = {
				harness: 'Sandbox',
				type: 'container',
				passed: false,
				checks: [
					{ name: 'program', state: 'passed', detail: 'docker is /usr/bin/docker' },
					{ name: 'image', state: 'failed', detail: 'S-0042 removed it', fix: 'answer TH-0007' }
				],
				warnings: ['S-0042 is changing this harness']
			};
			const THREAD = ['TH-0007', '/threads?thread=TH-0007', '_blank'];
			backend({ harness_test: [200, probe] });
			await show();
			await press('harness-test');
			const image = q('harness-check-image')!;
			expect(image.textContent!.replace(/\s+/g, ' ').trim()).toMatch(
				/: failed S-0042 removed it; answer TH-0007$/
			);
			expect(leads(image)).toEqual([STORY, THREAD]);
			const program = q('harness-check-program')!;
			expect(program.textContent).toContain('docker is /usr/bin/docker');
			expect(leads(program)).toEqual([]);
			const beside = q('harness-failed-images')!;
			expect(beside.textContent).toBe('S-0042 removed it; answer TH-0007');
			expect(leads(beside)).toEqual([STORY, THREAD]);
			const warning = q('harness-checks')!.querySelector(':scope > p:last-child')!;
			expect(warning.textContent).toBe('S-0042 is changing this harness');
			expect(leads(warning)).toEqual([STORY]);
		});
	});
});
