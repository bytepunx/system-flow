// S-0534: while flai serve holds every agent start on a provider out of budget, every page names
// the provider, the limit, and until when, one line each, and says when a probe is running.
// S-0855: a hold on the harness's failed login says the login failed, until the next probe or that
// one runs, and how to renew the login, in place of the usage limit's words.
// S-1039: each hold carries Clear the hold, budget.clear with the hold's provider key through
// Actions, in place of the command that clears it by hand; gated on the settings host action for
// every project, read of settings.get; once the clear passes, the banner reads the host's status
// again and goes with the hold.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';

type Reply = { status?: number; body?: unknown } | Promise<{ status?: number; body?: unknown }>;
const routes = new Map<string, () => Reply>();
const posted: Record<string, unknown>[] = [];
const api = vi.fn(async (path: string, init: RequestInit = {}) => {
	const method = init.method ?? 'GET';
	if (init.body) posted.push(JSON.parse(String(init.body)) as Record<string, unknown>);
	const h = routes.get(`${method} ${path}`);
	const r = h ? await h() : { status: 404, body: { error: 'no route' } };
	const status = r.status ?? 200;
	return { ok: status >= 200 && status < 300, status, json: async () => r.body ?? {} };
});
vi.mock('$lib/api', () => ({ api: (path: string, init?: RequestInit) => api(path, init) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

import BudgetBanner from './BudgetBanner.svelte';
import { hostFlai } from '$lib/hostflai.svelte';
import { localTime } from '$lib/localtime';

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};

const CONNECTED = { configured: true, connected: true, flai: '1.60.0' };
const CLAUDE = {
	provider: 'claude-code',
	limit: 'usage_limit_reached',
	status: 429,
	since: '2026-10-28T05:30:00Z',
	until: '2026-10-28T09:00:00Z'
};
const CODEX = {
	provider: 'codex',
	since: '2026-10-28T07:55:00Z',
	until: '2026-10-28T08:00:00Z',
	probing: true
};
const MECLOD = {
	provider: 'claude-code meclod',
	since: '2026-10-28T07:55:00Z',
	until: '2026-10-28T08:00:00Z'
};
// S-0855 (ADR-0332): the harness's login failed, with no status and no reset time; until is the
// next probe.
const LOGIN = {
	provider: 'claude-code',
	limit: 'authentication_failed',
	since: '2026-11-17T17:24:00Z',
	until: '2026-11-17T17:29:00Z'
};
const ENABLE_EVERYWHERE = 'flai serve enable settings --all-projects';
const settingsView = (everywhere: boolean) => ({
	here: true,
	everywhere,
	enable: 'flai serve enable settings',
	enable_everywhere: ENABLE_EVERYWHERE
});

describe('BudgetBanner', () => {
	beforeEach(() => {
		routes.set('GET /api/settings', () => ({ body: settingsView(true) }));
	});
	afterEach(() => {
		hostFlai.status = null;
		routes.clear();
		posted.length = 0;
		api.mockClear();
		document.body.innerHTML = '';
	});
	const banner = () => document.querySelector('[data-budget-banner]');
	const line = (provider: string) =>
		document
			.querySelector(`[data-budget-provider="${provider}"] [data-budget-line]`)
			?.textContent?.replace(/\s+/g, ' ')
			.trim();
	const within = (provider: string, testid: string) =>
		document.querySelector(`[data-budget-provider="${provider}"] [data-testid="${testid}"]`);
	const enableLine = () => document.querySelector('[data-budget-enable]');
	const buttons = (provider: string) => [
		...document.querySelectorAll<HTMLButtonElement>(
			`[data-budget-provider="${provider}"] [data-testid="action-button"]`
		)
	];

	it('says nothing until the status is known, nor while no provider is held', async () => {
		const c = mount(BudgetBanner, { target: document.body });
		expect(banner()).toBeNull();
		hostFlai.status = CONNECTED;
		flushSync();
		expect(banner()).toBeNull();
		hostFlai.status = { ...CONNECTED, budget: [] };
		await settle();
		expect(banner()).toBeNull();
		expect(api).not.toHaveBeenCalled();
		unmount(c);
	});

	it('names each provider held, its limit, and until when in the viewer’s zone', () => {
		const c = mount(BudgetBanner, { target: document.body });
		hostFlai.status = { ...CONNECTED, budget: [CLAUDE] };
		flushSync();
		expect(banner()?.getAttribute('role')).toBe('status');
		expect(line('claude-code')).toBe(
			`claude-code is out of budget (usage_limit_reached) until ${localTime(CLAUDE.until)}; flai serve holds every agent start on it until then.`
		);
		expect(banner()?.textContent).not.toContain('probe');
		unmount(c);
	});

	it('says a probe is running, and leaves out a limit the provider did not name', () => {
		const c = mount(BudgetBanner, { target: document.body });
		hostFlai.status = { ...CONNECTED, budget: [CLAUDE, CODEX] };
		flushSync();
		expect(document.querySelectorAll('[data-budget-provider]')).toHaveLength(2);
		expect(line('codex')).toBe(
			`codex is out of budget until ${localTime(CODEX.until)}; flai serve holds every agent start on it until then. A probe is running to learn whether the limit has reset.`
		);
		expect(line('claude-code')).not.toContain('probe');
		unmount(c);
	});

	it('says a failed login is held until the next probe and how to renew it, not a usage limit', async () => {
		const c = mount(BudgetBanner, { target: document.body });
		hostFlai.status = { ...CONNECTED, budget: [LOGIN] };
		await settle();
		expect(line('claude-code')).toBe(
			`claude-code login failed (authentication_failed); flai serve holds every agent start on it until ${localTime(LOGIN.until)}, when a probe tries the login again. Renew the harness’s login on the host, such as with claude /login for Claude Code, and the next probe clears the hold.`
		);
		const codes = [...document.querySelectorAll('[data-budget-provider="claude-code"] code')];
		expect(codes.map((code) => code.textContent)).toEqual(['claude /login']);
		expect(buttons('claude-code').map((b) => b.textContent)).toEqual(['Clear the hold']);
		expect(banner()?.textContent).not.toMatch(/usage limit|out of budget|probe is running/);
		unmount(c);
	});

	it('says the probe runs on a failed login while it does', () => {
		const c = mount(BudgetBanner, { target: document.body });
		hostFlai.status = { ...CONNECTED, budget: [{ ...LOGIN, probing: true }] };
		flushSync();
		expect(line('claude-code')).toBe(
			`claude-code login failed (authentication_failed); flai serve holds every agent start on it while a probe runs to learn whether the login works again. Renew the harness’s login on the host, such as with claude /login for Claude Code, and the next probe clears the hold.`
		);
		expect(banner()?.textContent).not.toContain(localTime(LOGIN.until));
		unmount(c);
	});

	it('draws Clear the hold for each hold and names no command that clears it by hand', async () => {
		const c = mount(BudgetBanner, { target: document.body });
		hostFlai.status = { ...CONNECTED, budget: [CLAUDE, MECLOD] };
		await settle();
		for (const p of ['claude-code', 'claude-code meclod'])
			expect(buttons(p).map((b) => b.textContent)).toEqual(['Clear the hold']);
		expect(banner()?.textContent).not.toContain('flai serve budget clear');
		expect(banner()?.textContent).not.toContain('by hand');
		expect(enableLine()).toBeNull();
		expect(api.mock.calls.filter(([path]) => path === '/api/settings')).toHaveLength(1);
		unmount(c);
	});

	it('posts budget.clear with the hold’s provider key, behind settings, and runs until answered', async () => {
		let answer: (r: { body: unknown }) => void = () => {};
		routes.set('POST /api/actions', () => new Promise((done) => (answer = done)));
		const c = mount(BudgetBanner, { target: document.body });
		hostFlai.status = { ...CONNECTED, budget: [CLAUDE, MECLOD] };
		await settle();
		buttons('claude-code meclod')[0].click();
		await settle();
		expect(posted).toEqual([
			{
				method: 'budget.clear',
				params: { provider: 'claude-code meclod' },
				host_action: 'settings',
				request_id: expect.any(String)
			}
		]);
		const busy = buttons('claude-code meclod')[0];
		expect(busy.disabled).toBe(true);
		expect(busy.getAttribute('aria-busy')).toBe('true');
		expect(busy.textContent).toBe('Clear the hold…');
		expect(within('claude-code meclod', 'action-running')).not.toBeNull();
		expect(buttons('claude-code')[0].disabled).toBe(false);
		answer({ body: { data: {} } });
		await settle();
		unmount(c);
	});

	it('reads the host’s status again once the clear passes, and goes with the hold', async () => {
		routes.set('POST /api/actions', () => ({ body: { data: {} } }));
		routes.set('GET /api/agent', () => ({ body: CONNECTED }));
		const c = mount(BudgetBanner, { target: document.body });
		hostFlai.status = { ...CONNECTED, budget: [CLAUDE] };
		await settle();
		buttons('claude-code')[0].click();
		await settle();
		expect(api.mock.calls.map(([path]) => path)).toContain('/api/agent');
		expect(banner()).toBeNull();
		unmount(c);
	});

	it('keeps the hold after a refused clear, with flai’s reason, and reads no status', async () => {
		routes.set('POST /api/actions', () => ({
			status: 422,
			body: { error: 'no budget state for "codex"' }
		}));
		const c = mount(BudgetBanner, { target: document.body });
		hostFlai.status = { ...CONNECTED, budget: [CLAUDE] };
		await settle();
		buttons('claude-code')[0].click();
		await settle();
		expect(document.querySelector('[data-testid="action-failed"]')?.textContent).toContain(
			'no budget state for "codex"'
		);
		expect(api.mock.calls.map(([path]) => path)).not.toContain('/api/agent');
		expect(banner()).not.toBeNull();
		unmount(c);
	});

	it('says settings must be on for every project, and how in a shell, while it is not', async () => {
		routes.set('GET /api/settings', () => ({ body: settingsView(false) }));
		const c = mount(BudgetBanner, { target: document.body });
		hostFlai.status = { ...CONNECTED, budget: [CLAUDE] };
		await settle();
		expect(buttons('claude-code')).toEqual([]);
		const off = within('claude-code', 'action-off')?.textContent;
		expect(off).toContain('Clear the hold needs the');
		expect(off).toContain('settings');
		expect(enableLine()?.querySelector('code')?.textContent).toBe(ENABLE_EVERYWHERE);
		expect(enableLine()?.textContent).toContain('for every project');
		unmount(c);
	});

	it('takes settings as off when settings.get cannot be read', async () => {
		routes.set('GET /api/settings', () => ({ status: 502, body: { error: 'not connected' } }));
		const c = mount(BudgetBanner, { target: document.body });
		hostFlai.status = { ...CONNECTED, budget: [CLAUDE] };
		await settle();
		expect(buttons('claude-code')).toEqual([]);
		expect(document.querySelector('[data-testid="action-off"]')).not.toBeNull();
		unmount(c);
	});

	it('goes once the hold clears', () => {
		const c = mount(BudgetBanner, { target: document.body });
		hostFlai.status = { ...CONNECTED, budget: [CLAUDE] };
		flushSync();
		expect(banner()).not.toBeNull();
		hostFlai.status = CONNECTED;
		flushSync();
		expect(banner()).toBeNull();
		unmount(c);
	});
});
