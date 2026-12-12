import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { Repo, useRepo, RepoError, type Ask } from '$lib/server/repo';
import { AgentError } from '$lib/server/agent';
import { setToken, tokenMatches } from '$lib/server/auth';

type Handler = (event: never) => Promise<Response>;

let asked: { method: string; params: Record<string, unknown> }[] = [];
let script: Record<string, { data?: unknown; error?: unknown; warnings?: string[] }> = {};
const channel = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	const s = script[method];
	if (!s) throw new Error(`unscripted method ${method}`);
	if (s.error) throw s.error;
	return method === 'settings.get' || method === 'project.info'
		? s.data
		: { data: s.data, warnings: s.warnings ?? [] };
}) as Ask;

describe('/api/settings (S-0105)', () => {
	let GET: Handler;
	let post: (body: unknown) => Promise<Response>;

	beforeAll(async () => {
		useRepo(new Repo('/nowhere', channel));
		const mod = await import('./+server');
		GET = mod.GET as unknown as Handler;
		const POST = mod.POST as unknown as Handler;
		post = (body) =>
			POST({
				request: new Request('http://x/api/settings', {
					method: 'POST',
					body: JSON.stringify(body)
				}),
				url: new URL('http://x/api/settings')
			} as never);
	});
	beforeEach(() => {
		asked = [];
		script = { 'project.info': { data: { name: 'Flow', key: 'flow' } } };
		setToken('old-token');
	});
	afterAll(() => {
		useRepo(null);
		setToken(null);
	});

	it('reads the host settings from flai', async () => {
		script['settings.get'] = {
			data: { here: true, everywhere: false, enable: 'flai serve enable settings' }
		};
		const r = await GET({} as never);
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ here: true, everywhere: false });
	});

	it('passes a change to flai as settings.<kind>, without the kind', async () => {
		script['settings.action'] = { data: { ok: true } };
		const r = await post({ kind: 'action', action: 'push', on: true });
		expect(r.status).toBe(200);
		const call = asked.find((a) => a.method === 'settings.action')!;
		expect(call.params).toMatchObject({ action: 'push', on: true });
		expect(call.params.kind).toBeUndefined();
	});

	it("passes the project's own checks and time limit to flai as writes (S-0887, ADR-0341)", async () => {
		script['settings.check'] = { data: { name: 'unit' } };
		script['settings.checks_timeout'] = { data: { timeout_minutes: 40 } };
		expect((await post({ kind: 'check', name: 'unit', command: ['make', 'test'] })).status).toBe(
			200
		);
		expect((await post({ kind: 'check', name: 'unit', command: null })).status).toBe(200);
		expect((await post({ kind: 'checks_timeout', minutes: 40 })).status).toBe(200);
		expect(asked.filter((a) => a.method.startsWith('settings.'))).toEqual([
			{
				method: 'settings.check',
				params: { name: 'unit', command: ['make', 'test'], request_id: expect.any(String) }
			},
			{
				method: 'settings.check',
				params: { name: 'unit', command: null, request_id: expect.any(String) }
			},
			{
				method: 'settings.checks_timeout',
				params: { minutes: 40, request_id: expect.any(String) }
			}
		]);
	});

	it('serves and removes a project through flai serve (S-0122)', async () => {
		script['settings.serve'] = { data: { project: { key: 'shop' } } };
		script['settings.unserve'] = { data: { removed: { key: 'blog' } } };
		expect((await post({ kind: 'serve', root: '/home/me/git/shop', key: 'shop' })).status).toBe(
			200
		);
		expect((await post({ kind: 'unserve', root: '/home/me/git/blog' })).status).toBe(200);
		expect(asked.filter((a) => a.method.startsWith('settings.'))).toMatchObject([
			{ method: 'settings.serve', params: { root: '/home/me/git/shop', key: 'shop' } },
			{ method: 'settings.unserve', params: { root: '/home/me/git/blog' } }
		]);
	});

	it('changes the shared paths as a write, and checks them as a read with no request ID (S-0295)', async () => {
		script['settings.shared'] = { data: { added: ['design/adrs'], shared: ['design/adrs'] } };
		script['settings.shared_check'] = {
			data: [{ entry: 'design/adrs', path: 'design/adrs', shared: true, pattern: 'design/adrs' }]
		};
		const added = await post({ kind: 'shared', action: 'add', pattern: 'design/adrs' });
		expect(added.status).toBe(200);
		expect(await added.json()).toMatchObject({ added: ['design/adrs'], shared: ['design/adrs'] });
		const checked = await post({ kind: 'shared_check', story: 'S-0001' });
		expect(checked.status).toBe(200);
		expect(await checked.json()).toMatchObject({
			entries: [{ entry: 'design/adrs', shared: true, pattern: 'design/adrs' }],
			warnings: []
		});
		const write = asked.find((a) => a.method === 'settings.shared')!;
		expect(write.params).toMatchObject({ action: 'add', pattern: 'design/adrs' });
		expect(write.params.request_id).toEqual(expect.any(String));
		const read = asked.find((a) => a.method === 'settings.shared_check')!;
		expect(read.params).toEqual({ story: 'S-0001' });
	});

	it('tests a harness through settings.harness_test as a read, answering the probe and its warnings (S-0948)', async () => {
		const probe = {
			harness: 'Fast',
			type: 'claude-code',
			passed: false,
			checks: [
				{ name: 'program', state: 'passed', detail: 'claude is /usr/bin/claude' },
				{
					name: 'provider_key',
					state: 'failed',
					detail: 'LITELLM_API_KEY is not set',
					fix: "set LITELLM_API_KEY in flai serve's environment"
				}
			]
		};
		script['settings.harness_test'] = {
			data: probe,
			warnings: ['the manifest names a harness the host lacks']
		};
		const r = await post({ kind: 'harness_test', name: 'Fast' });
		expect(r.status).toBe(200);
		expect(await r.json()).toEqual({
			...probe,
			warnings: ['the manifest names a harness the host lacks'],
			project: { name: expect.any(String), key: expect.any(String) }
		});
		const call = asked.find((a) => a.method === 'settings.harness_test')!;
		// a read: no request ID, so no host action is asked for
		expect(call.params).toEqual({ name: 'Fast' });
	});

	it('refuses a kind that is not a setting, and says what the host must enable', async () => {
		expect((await post({ kind: 'config', key: 'x' })).status).toBe(400);
		expect(asked.some((a) => a.method.startsWith('settings.'))).toBe(false);
		script['settings.agent'] = {
			error: new RepoError(403, 'enable it', {
				enable: 'flai serve enable settings --all-projects',
				hostwide: true
			})
		};
		const r = await post({ kind: 'agent', name: 'builder' });
		expect(r.status).toBe(403);
		expect(await r.json()).toMatchObject({
			enable: 'flai serve enable settings --all-projects',
			hostwide: true
		});
	});

	it('writes the strategic settings through settings.manifest as a write (S-0229)', async () => {
		script['settings.manifest'] = {
			data: { set: [{ key: 'orchestration.policy', value: 'wsjf' }], unset: [], commit: 'abc123' }
		};
		const r = await post({
			kind: 'manifest',
			set: { 'orchestration.policy': 'wsjf' },
			unset: ['planning.schedule']
		});
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ commit: 'abc123', warnings: [] });
		const call = asked.find((a) => a.method === 'settings.manifest')!;
		expect(call.params).toMatchObject({
			set: { 'orchestration.policy': 'wsjf' },
			unset: ['planning.schedule']
		});
		expect(call.params.request_id).toEqual(expect.any(String));
		expect(call.params.kind).toBeUndefined();
	});

	it("passes settings.manifest's refusal through with each field and reason, and Disabled as 403 (S-0229)", async () => {
		const refused = [
			{ field: 'orchestration.release.count', reason: 'must be a whole number' },
			{ field: 'planning.schedule', reason: 'is not a cron expression or daily' }
		];
		script['settings.manifest'] = {
			error: new AgentError(
				502,
				'orchestration.release.count: must be a whole number; planning.schedule: is not a cron expression or daily',
				-32010,
				{ refused }
			)
		};
		const r = await post({ kind: 'manifest', set: { 'orchestration.release.count': 2.5 } });
		expect(r.status).toBe(422);
		expect(await r.json()).toMatchObject({ refused, error: expect.stringContaining('whole') });

		script['settings.manifest'] = {
			error: new AgentError(502, 'nope: is not a setting the dashboard writes', -32602, {
				refused: [{ field: 'nope', reason: 'is not a setting the dashboard writes' }]
			})
		};
		const bad = await post({ kind: 'manifest', set: { nope: true } });
		expect(bad.status).toBe(400);
		expect(await bad.json()).toMatchObject({ refused: [{ field: 'nope' }] });

		script['settings.manifest'] = {
			error: new AgentError(
				502,
				'the settings host action is off: run flai serve enable settings',
				-32012,
				{ action: 'settings', enable: 'flai serve enable settings' }
			)
		};
		const off = await post({ kind: 'manifest', unset: ['planning.schedule'] });
		expect(off.status).toBe(403);
		expect(await off.json()).toMatchObject({
			action: 'settings',
			enable: 'flai serve enable settings'
		});
	});

	it("changes a sub-project through settings.subproject as a write, its kind sent as kind, and passes flai's refusal (S-0491)", async () => {
		const project = { name: 'web', path: 'apps/web', kind: 'sveltekit', tags: ['ui'] };
		script['settings.subproject'] = {
			data: { action: 'add', project, created: 'apps/web', written: ['system-flow.yaml'] }
		};
		const r = await post({
			kind: 'subproject',
			op: 'add',
			name: 'web',
			path: 'apps/web',
			subproject_kind: 'sveltekit',
			tags: ['ui']
		});
		expect(r.status).toBe(200);
		// flai's project, the entry written, is subproject: every answer's project is this project's
		const added = await r.json();
		expect(added).toMatchObject({ action: 'add', subproject: project, created: 'apps/web' });
		expect(added.project).toEqual({ name: expect.any(String), key: expect.any(String) });
		const call = asked.find((a) => a.method === 'settings.subproject')!;
		expect(call.params).toMatchObject({
			op: 'add',
			name: 'web',
			path: 'apps/web',
			kind: 'sveltekit',
			tags: ['ui']
		});
		expect(call.params.subproject_kind).toBeUndefined();
		expect(call.params.request_id).toEqual(expect.any(String));

		asked = [];
		await post({ kind: 'subproject', op: 'remove', name: 'web' });
		const remove = asked.find((a) => a.method === 'settings.subproject')!;
		expect(remove.params).toEqual({ op: 'remove', name: 'web', request_id: expect.any(String) });

		const refused = [{ field: 'kind', reason: 'is missing; give what the sub-project is' }];
		script['settings.subproject'] = {
			error: new AgentError(502, 'kind: is missing; give what the sub-project is', -32602, {
				refused
			})
		};
		const bad = await post({ kind: 'subproject', op: 'add', name: 'web' });
		expect(bad.status).toBe(400);
		expect(await bad.json()).toMatchObject({
			refused,
			error: 'kind: is missing; give what the sub-project is'
		});

		const why =
			'system-flow.yaml has a sub-project "web" already; give the new one another name, or set that one';
		script['settings.subproject'] = { error: new AgentError(502, why, -32010) };
		const dup = await post({ kind: 'subproject', op: 'add', name: 'web', subproject_kind: 'go' });
		expect(dup.status).toBe(422);
		expect(await dup.json()).toMatchObject({ error: why });
	});

	it("sets the hosts the dashboard accepts through settings.dashboard_hosts, passing flai's refusal (S-0489)", async () => {
		script['settings.dashboard_hosts'] = {
			data: { key: 'dashboard.allowed_hosts', value: 'flow.example.com' }
		};
		const r = await post({ kind: 'dashboard_hosts', hosts: 'flow.example.com' });
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({ value: 'flow.example.com', warnings: [] });
		const call = asked.find((a) => a.method === 'settings.dashboard_hosts')!;
		expect(call.params).toMatchObject({ hosts: 'flow.example.com' });
		expect(call.params.request_id).toEqual(expect.any(String));
		expect(call.params.kind).toBeUndefined();

		const why =
			'dashboard.allowed_hosts: "https://flow.example.com" is not a host name: write no scheme, path, or spaces';
		script['settings.dashboard_hosts'] = { error: new AgentError(502, why, -32602) };
		const bad = await post({ kind: 'dashboard_hosts', hosts: 'https://flow.example.com' });
		expect(bad.status).toBe(400);
		expect(await bad.json()).toMatchObject({ error: why });
	});

	it('takes a rotated dashboard token at once and keeps the asking session logged in', async () => {
		script['settings.dashboard_token'] = {
			data: {
				token: 'new-token',
				login_url: 'http://x/login#token=new-token',
				rotated: true,
				restarted: false
			}
		};
		const r = await post({ kind: 'dashboard_token' });
		expect(r.status).toBe(200);
		const body = await r.json();
		expect(body.login_url).toBe('http://x/login#token=new-token');
		expect(body.token).toBeUndefined();
		expect(r.headers.get('set-cookie')).toContain('flaiover_session=new-token');
		expect(tokenMatches('new-token')).toBe(true);
		expect(tokenMatches('old-token')).toBe(false);
	});
});
