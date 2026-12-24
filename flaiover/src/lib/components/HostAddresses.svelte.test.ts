import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import HostAddresses from './HostAddresses.svelte';
import type { SettingsView } from '$lib/settings';
import type { Action, RunState } from '$lib/actions';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
// The host action notice's Turn on runs settings.action through run(), answered here.
const run = vi.fn();
vi.mock('$lib/actions', async (actual) => ({
	...(await actual<typeof import('$lib/actions')>()),
	run: (...args: unknown[]) => run(...args)
}));

const settle = async () => {
	for (let i = 0; i < 8; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const q = <T extends HTMLElement = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
const answer = (status: number, body: unknown) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});

function view(everywhere: boolean, allowed_hosts: string): SettingsView {
	return {
		here: true,
		everywhere,
		enable: 'flai serve enable settings',
		enable_everywhere: 'flai serve enable settings --all-projects',
		host: {
			actions: [],
			agent: { name: '', command: [], harnesses: {} },
			checks: { commands: [], timeout_minutes: 15 },
			import_roots: [],
			allowed_hosts
		}
	};
}

/**
 * The host as the area asks it: settings.get with the configured list, which a save changes,
 * dashboard.status with the list the container runs with, and the save's answer.
 */
function host(opts: {
	everywhere?: boolean;
	configured?: string;
	running?: string;
	dashboardEnabled?: boolean;
	save?: [number, unknown];
}) {
	let configured = opts.configured ?? '';
	const state = { dashboardEnabled: opts.dashboardEnabled ?? true };
	api.mockImplementation(async (path: string, init?: RequestInit) => {
		if (path === '/api/host') return answer(200, { host_enabled: true });
		if (path === '/api/dashboard') {
			return answer(200, {
				container: 'flaiover',
				running: true,
				allowed_hosts: opts.running ?? '',
				dashboard_enabled: state.dashboardEnabled
			});
		}
		if (path === '/api/settings' && init?.method === 'POST') {
			const [status, body] = opts.save ?? [200, { warnings: [] }];
			if (status < 400) configured = JSON.parse(String(init.body)).hosts.replace(/\s/g, '');
			return answer(status, body);
		}
		return answer(200, view(opts.everywhere ?? true, configured));
	});
	return state;
}

const posts = () =>
	api.mock.calls.filter(([, init]) => (init as RequestInit | undefined)?.method === 'POST');

describe('HostAddresses (S-0489)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		run.mockReset();
		document.body.innerHTML = '';
	});

	async function open() {
		c = mount(HostAddresses, { target: document.body });
		flushSync();
		await settle();
	}

	it('shows the list, that settings is turned on only in a shell, and no Save, while settings is off host-wide', async () => {
		host({ everywhere: false, configured: 'flow.example.com,board.example.net:8443' });
		await open();
		expect(q('host-addresses')!.querySelector('h2')!.textContent).toBe('Addresses');
		expect(q('host-addresses-list')!.textContent).toContain(
			'flow.example.com, board.example.net:8443'
		);
		const gate = q('host-addresses-gate')!;
		expect(gate.textContent!.replace(/\s+/g, ' ')).toContain(
			'needs the settings host action on for every project'
		);
		expect(gate.querySelector('[data-testid="refusal-shell-only"]')!.textContent).toContain(
			'turned on only in a shell on the host'
		);
		expect(gate.querySelector('[data-testid="refusal-why"]')).not.toBeNull();
		expect(document.body.textContent).not.toContain('flai serve enable');
		expect(q('host-addresses-field')).toBeNull();
		expect(q('host-addresses-save')).toBeNull();
		expect(document.querySelectorAll('button')).toHaveLength(0);
	});

	it('saves the list through settings.dashboard_hosts, shows it, and says a restart applies it', async () => {
		host({});
		await open();
		const field = q<HTMLInputElement>('host-addresses-field')!;
		expect(field.value).toBe('');
		field.value = 'flow.example.com';
		field.dispatchEvent(new Event('input'));
		flushSync();
		q<HTMLButtonElement>('host-addresses-save')!.click();
		await settle();
		expect(posts()).toHaveLength(1);
		const [path, init] = posts()[0] as [string, RequestInit];
		expect(path).toBe('/api/settings');
		expect(JSON.parse(String(init.body))).toEqual({
			kind: 'dashboard_hosts',
			hosts: 'flow.example.com'
		});
		expect(q<HTMLInputElement>('host-addresses-field')!.value).toBe('flow.example.com');
		const saved = q('host-addresses-saved')!.textContent!;
		expect(saved).toContain('keeps its old list until it is restarted');
		expect(saved).toContain('Restart in the Dashboard area above');
		expect(q('host-addresses-dashboard-off')).toBeNull();
		expect(q('host-addresses-refused')).toBeNull();
	});

	it('offers Turn on dashboard under the saved message while Restart is not offered above, naming no command', async () => {
		const state = host({ dashboardEnabled: false });
		let onState: (s: RunState) => void = () => {};
		run.mockImplementation((_a: Action, f: (s: RunState) => void) => {
			onState = f;
			f({ state: 'running' });
			return () => {};
		});
		await open();
		q<HTMLButtonElement>('host-addresses-save')!.click();
		await settle();
		expect(q('host-addresses-saved')!.textContent).toContain(
			'Saved. The running dashboard keeps its old list until it is restarted, with Restart in the Dashboard area above once the dashboard host action is on.'
		);
		const off = q('host-addresses-dashboard-off')!;
		expect(off.querySelector('[data-testid="host-action-notice"]')).not.toBeNull();
		const turnOn = off.querySelector<HTMLButtonElement>('[data-testid="action-button"]')!;
		expect(turnOn.textContent).toContain('Turn on dashboard');
		expect(document.body.textContent).not.toContain('flai serve enable');

		const reads = () => api.mock.calls.filter(([path]) => path === '/api/dashboard').length;
		const before = reads();
		turnOn.click();
		flushSync();
		expect(run.mock.calls[0][0]).toMatchObject({
			method: 'settings.action',
			params: { action: 'dashboard', on: true }
		});
		state.dashboardEnabled = true;
		onState({ state: 'passed' });
		await settle();
		expect(reads()).toBe(before + 1);
		expect(q('host-addresses-saved')!.textContent!.trim()).toBe(
			'Saved. The running dashboard keeps its old list until it is restarted: Restart in the Dashboard area above applies it.'
		);
		expect(q('host-addresses-dashboard-off')).toBeNull();
	});

	it("shows flai's refusal under the field and says nothing was saved", async () => {
		const why =
			'dashboard.allowed_hosts: "https://flow.example.com" is not a host name: write no scheme, path, or spaces';
		host({ configured: 'board.example.net', save: [400, { error: why }] });
		await open();
		const field = q<HTMLInputElement>('host-addresses-field')!;
		field.value = 'https://flow.example.com';
		field.dispatchEvent(new Event('input'));
		flushSync();
		q<HTMLButtonElement>('host-addresses-save')!.click();
		await settle();
		expect(q('host-addresses-refused')!.textContent).toContain(why);
		expect(q('host-addresses-saved')).toBeNull();
		expect(q<HTMLInputElement>('host-addresses-field')!.value).toBe('https://flow.example.com');
	});

	it('says when the running dashboard was started with another list', async () => {
		host({ configured: 'flow.example.com', running: '' });
		await open();
		const differs = q('host-addresses-differs')!.textContent!;
		expect(differs).toContain('started with none');
		expect(differs).toContain('a restart applies flow.example.com');
	});

	it('says nothing of the running list when it is the configured one', async () => {
		host({ configured: 'flow.example.com', running: 'flow.example.com' });
		await open();
		expect(q('host-addresses-differs')).toBeNull();
	});

	describe('a save refused for a host action (S-1036)', () => {
		const OFF =
			'the host action "settings" is not enabled for every project. On the host, run: flai serve enable settings --all-projects';
		const turnOn = (enabled: boolean) => ({
			method: 'settings.action',
			params: { action: 'dashboard', on: true },
			label: 'Turn on dashboard',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled
		});
		const labels = () =>
			[...q('host-addresses-refused')!.querySelectorAll('[data-testid="action-button"]')].map((b) =>
				b.textContent!.trim()
			);
		const save = async (body: unknown) => {
			host({ save: [403, body] });
			await open();
			q<HTMLButtonElement>('host-addresses-save')!.click();
			await settle();
		};
		const DASHBOARD_OFF =
			'the host action "dashboard" is not enabled for this project. On the host, in the project, run: flai serve enable dashboard';

		it('draws its Turn on as a button while settings is on', async () => {
			await save({ error: DASHBOARD_OFF, action: 'dashboard', actions: [turnOn(true)] });
			expect(q('refusal-message')!.textContent).toBe(
				'the host action "dashboard" is not enabled for this project.'
			);
			expect(labels()).toEqual(['Turn on dashboard']);
			expect(q('host-addresses-saved')).toBeNull();
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it("offers Upgrade flai for an older flai's refusal with only the command", async () => {
			await save({ error: DASHBOARD_OFF, enable: 'flai serve enable dashboard' });
			expect(q('refusal-upgrade')).not.toBeNull();
			expect(labels()).toEqual(['Upgrade flai']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it('draws no Turn on while settings is off, but that it is turned on only in a shell', async () => {
			await save({ error: OFF, enable: 'flai serve enable settings --all-projects' });
			expect(labels()).toEqual([]);
			expect(q('refusal-shell-only')!.textContent).toContain('turned on only in a shell');
			expect(document.body.textContent).not.toContain('flai serve enable');
		});
	});
});
