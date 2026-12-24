import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import HostProcesses from './HostProcesses.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const settleThrough = async (ms: number) => {
	await new Promise((r) => setTimeout(r, ms));
	flushSync();
};
const answer = (body: unknown, ok = true, status = ok ? 200 : 400) => ({
	ok,
	status,
	statusText: 'Error',
	json: async () => body
});
const host = (over: Record<string, unknown> = {}) =>
	answer({
		running: true,
		pid: 4100,
		version: '1.9.0',
		host_enabled: true,
		children: [
			{ name: 'serve', state: 'running', pid: 4101, version: '1.9.0', restarts: 0 },
			{ name: 'mcp', root: '/src/harbour', state: 'running', version: '1.9.0', restarts: 1 },
			{ name: 'mcp', root: '/src/quay', state: 'running', version: '1.9.0', restarts: 0 }
		],
		...over
	});
const q = (testid: string) =>
	document.querySelector<HTMLButtonElement>(`[data-testid="${testid}"]`);
const text = (testid: string) => q(testid)?.textContent?.replace(/\s+/g, ' ').trim();
const lastPost = () => JSON.parse(api.mock.calls.at(-1)![1].body);
// Real timers, cut short. Under machine load a 5 ms timer can take far longer, so the give-up is
// seconds away and the tests wait for their outcome rather than a fixed time (I-0053).
const fast = { disconnectTimeoutMs: 5, reconnectPollMs: 5, reconnectGiveUpMs: 3000 };
const eventually = (assert: () => void) =>
	vi.waitFor(
		() => {
			flushSync();
			assert();
		},
		{ timeout: 4000, interval: 5 }
	);
// a give-up short enough to reach in a test
const short = { disconnectTimeoutMs: 5, reconnectPollMs: 5, reconnectGiveUpMs: 60 };
// the settings host action on, so the host action notice offers its Turn on
const settingsOn = () =>
	api.mockImplementation(async (url: string) =>
		url === '/api/settings' ? answer({ here: true }) : answer({}, false)
	);
const turnOn = () =>
	q('host-processes-off')?.querySelector('[data-testid="action-button"]') ?? null;
// an answer that takes ms to come, as a poll does on a loaded machine
const slowly = (ms: number, value: unknown) =>
	new Promise((resolve) => setTimeout(() => resolve(value), ms));

describe('HostProcesses', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
	});

	async function open(first = host(), props = {}) {
		api.mockResolvedValueOnce(first);
		c = mount(HostProcesses, { target: document.body, props });
		flushSync();
		await settle();
	}

	it('shows the host, serve, and the MCP servers with their state and version', async () => {
		await open();
		expect(text('host-processes-host')).toBe('1.9.0, pid 4100');
		expect(text('host-processes-serve-state')).toBe('running');
		expect(text('host-processes-serve-version')).toBe('1.9.0');
		expect(text('host-processes-mcp-state')).toBe('running');
		expect(text('host-processes-mcp-projects')).toBe('harbour, quay');
		expect(api).toHaveBeenCalledWith('/api/host');
	});

	it('keeps Process narrow and gives State, Version, and Restarts equal, padded columns', async () => {
		for (const enabled of [true, false]) {
			await open(host({ host_enabled: enabled }));
			expect(q('host-processes-table')!.classList).toContain('table-fixed');
			const [process, ...rest] = [...document.querySelectorAll('thead th')];
			expect(process.textContent).toBe('Process');
			expect(process.classList).toContain('w-28');
			const [state, version, restarts, actions] = rest;
			for (const th of [state, version, restarts]) {
				// no width of their own: a fixed table shares what is left between them equally
				expect([...th.classList].filter((c) => /^w-/.test(c))).toEqual([]);
				expect(th.classList).toContain('px-4');
			}
			expect(actions?.classList.contains('w-52') ?? false).toBe(enabled);
			if (c) unmount(c);
			c = undefined;
			document.body.innerHTML = '';
		}
	});

	it('offers start, stop, and restart per process, disabling what would do nothing', async () => {
		await open(
			host({
				children: [
					{ name: 'serve', state: 'running', version: '1.9.0', restarts: 0 },
					{ name: 'mcp', root: '/src/harbour', state: 'stopped', version: '1.9.0', restarts: 0 }
				]
			})
		);
		expect(q('host-processes-serve-start')!.disabled).toBe(true);
		expect(q('host-processes-serve-stop')!.disabled).toBe(false);
		expect(q('host-processes-serve-restart')!.disabled).toBe(false);
		expect(q('host-processes-mcp-start')!.disabled).toBe(false);
		expect(q('host-processes-mcp-stop')!.disabled).toBe(true);
		expect(text('host-processes-mcp-state')).toBe('stopped');
		expect(q('host-processes-check')).not.toBeNull();
		expect(q('host-processes-upgrade')).not.toBeNull();
	});

	it('disables the MCP controls while no project’s server is kept', async () => {
		await open(host({ children: [{ name: 'serve', state: 'running', restarts: 0 }] }));
		expect(text('host-processes-mcp-state')).toBe('none');
		for (const a of ['start', 'stop', 'restart']) {
			expect(q(`host-processes-mcp-${a}`)!.disabled).toBe(true);
		}
	});

	it('restarts the MCP servers and shows the host as it now stands', async () => {
		await open();
		api.mockResolvedValueOnce(answer({ version: '1.9.0' }));
		api.mockResolvedValueOnce(host());
		q('host-processes-mcp-restart')!.click();
		await settle();
		expect(api.mock.calls[1][0]).toBe('/api/host');
		expect(JSON.parse(api.mock.calls[1][1].body)).toEqual({ action: 'restart', process: 'mcp' });
		expect(api.mock.calls[2]).toEqual(['/api/host']);
		expect(text('host-processes-message')).toBe('MCP: restarted.');
	});

	it('shows the host action’s refusal', async () => {
		await open();
		api.mockResolvedValueOnce(answer({ error: 'the host action "host" is not enabled' }, false));
		q('host-processes-mcp-stop')!.click();
		await settle();
		expect(text('host-processes-failed')).toBe('the host action "host" is not enabled');
	});

	it('asks before stopping serve, and says how to bring it back once it is gone', async () => {
		await open(host(), fast);
		q('host-processes-serve-stop')!.click();
		flushSync();
		expect(api).toHaveBeenCalledTimes(1);
		expect(text('host-processes-confirm-stop')).toContain('flai host start serve');

		api.mockImplementationOnce(() => new Promise(() => {}));
		q('host-processes-confirm-stop-yes')!.click();
		await eventually(() => expect(text('host-processes-none')).toContain('flai host start serve'));
		expect(lastPost()).toEqual({ action: 'stop', process: 'serve' });
		expect(q('host-processes-serve-start')).toBeNull();
	});

	it('treats a serve restart that drops the connection as proceeding, and reconnects', async () => {
		await open(host(), fast);
		api.mockImplementationOnce(() => new Promise(() => {}));
		q('host-processes-serve-restart')!.click();
		await eventually(() => expect(q('host-processes-reconnecting')).not.toBeNull());
		// the old serve, still answering before it went down, is not taken for the new one
		api.mockResolvedValueOnce(host());
		const restarted = host({
			children: [{ name: 'serve', state: 'running', pid: 4200, version: '1.9.0', restarts: 0 }]
		});
		api.mockResolvedValue(restarted);
		await eventually(() =>
			expect(text('host-processes-message')).toBe('serve restarted; reconnected.')
		);
		expect(api.mock.calls.length).toBeGreaterThan(3);
	});

	it('takes the route’s 502 for serve going away as the restart going ahead', async () => {
		await open(host(), fast);
		api.mockResolvedValueOnce(
			answer({ error: 'the host flai went away before it answered' }, false, 502)
		);
		api.mockResolvedValue(
			host({ children: [{ name: 'serve', state: 'running', pid: 4300, restarts: 1 }] })
		);
		q('host-processes-serve-restart')!.click();
		await eventually(() =>
			expect(text('host-processes-message')).toBe('serve restarted; reconnected.')
		);
		expect(q('host-processes-failed')).toBeNull();
	});

	it('checks for a newer flai as a read', async () => {
		await open(host({ host_enabled: false }));
		api.mockResolvedValueOnce(answer({ current: '1.9.0', latest: '1.10.0', up_to_date: false }));
		q('host-processes-check')!.click();
		await settle();
		expect(lastPost()).toEqual({ action: 'check' });
		expect(text('host-processes-check-result')).toBe('flai 1.10.0 is available (running 1.9.0).');
	});

	it('upgrades, waits for the host to answer again, and reports the new version', async () => {
		await open(host(), fast);
		api.mockImplementationOnce(() => Promise.reject(new TypeError('network error')));
		q('host-processes-upgrade')!.click();
		await settleThrough(2);
		expect(lastPost()).toEqual({ action: 'upgrade' });
		api.mockResolvedValue(host({ version: '1.10.0' }));
		await eventually(() =>
			expect(text('host-processes-message')).toBe(
				'Upgraded flai 1.9.0 to 1.10.0; serve and MCP restarted.'
			)
		);
		expect(text('host-processes-host')).toBe('1.10.0, pid 4100');
	});

	it('waits past the old host after an upgrade that answered before restarting', async () => {
		await open(host(), fast);
		api.mockResolvedValueOnce(
			answer({ upgrade: { previous: '1.9.0', installed: '1.10.0' }, restarting: true })
		);
		api.mockResolvedValueOnce(host());
		api.mockResolvedValue(host({ version: '1.10.0' }));
		q('host-processes-upgrade')!.click();
		await eventually(() =>
			expect(text('host-processes-message')).toBe(
				'Upgraded flai 1.9.0 to 1.10.0; serve and MCP restarted.'
			)
		);
	});

	it('waits past an old host whose answer comes slowly, as on a loaded machine', async () => {
		// I-0053: the old host's answer took longer than the fixed 40 ms the test waited and the
		// 50 ms give-up, so the test read the page before the new host answered
		await open(host(), fast);
		api.mockResolvedValueOnce(
			answer({ upgrade: { previous: '1.9.0', installed: '1.10.0' }, restarting: true })
		);
		api.mockImplementationOnce(() => slowly(80, host()));
		api.mockResolvedValue(host({ version: '1.10.0' }));
		q('host-processes-upgrade')!.click();
		await eventually(() =>
			expect(text('host-processes-message')).toBe(
				'Upgraded flai 1.9.0 to 1.10.0; serve and MCP restarted.'
			)
		);
		expect(q('host-processes-failed')).toBeNull();
	});

	it('says so when the upgrade finds nothing newer, without waiting to reconnect', async () => {
		await open(host(), fast);
		api.mockResolvedValueOnce(
			answer({
				upgrade: { current: '1.9.0', latest: '1.9.0', up_to_date: true },
				restarting: false
			})
		);
		q('host-processes-upgrade')!.click();
		await settle();
		expect(text('host-processes-message')).toBe('flai 1.9.0 is already the latest.');
		expect(api).toHaveBeenCalledTimes(2);
	});

	const releases = () =>
		answer([
			{
				version: '1.10.0',
				tag: 'flai/v1.10.0',
				// just after midnight in UTC, the day before in New York, where the tests run (S-0329)
				published: '2026-10-01T02:00:00Z',
				installed: false,
				latest: true
			},
			{ version: '1.9.0', tag: 'flai/v1.9.0', installed: true, latest: false },
			{
				version: '1.8.0',
				tag: 'flai/v1.8.0',
				installed: false,
				latest: false,
				below_minimum: [{ project: 'harbour', minimum: '1.9.0' }]
			}
		]);
	const rows = () =>
		[...document.querySelectorAll('ul[aria-label="Published flai releases"] li')].map((li) =>
			li.textContent!.replace(/\s+/g, ' ').trim()
		);
	const deploy = (version: string) =>
		document.querySelector<HTMLButtonElement>(`button[aria-label="Deploy ${version}"]`);

	async function listed(first = host(), props = {}) {
		await open(first, props);
		api.mockResolvedValueOnce(releases());
		q('host-processes-versions-list')!.click();
		await settle();
	}

	it('lists the published releases newest first, marking the installed, newest, and below a minimum', async () => {
		await listed();
		expect(lastPost()).toEqual({ action: 'versions' });
		expect(rows()).toEqual([
			'1.10.0 2026-09-30 newest Deploy',
			'1.9.0 installed',
			"1.8.0 below harbour's minimum 1.9.0 Deploy"
		]);
		expect(deploy('1.9.0')).toBeNull();
	});

	it('marks a release the host’s flai cannot verify as not installable, with no deploy, and deploys a verifiable one', async () => {
		await open(host(), fast);
		api.mockResolvedValueOnce(
			answer([
				{ version: '1.10.0', tag: 'flai/v1.10.0', installed: false, latest: true },
				{ version: '1.9.0', tag: 'flai/v1.9.0', installed: true, latest: false },
				{
					version: '1.2.0',
					tag: 'flai/v1.2.0',
					installed: false,
					latest: false,
					unverifiable: true,
					signature: 'missing',
					reason: 'it publishes no checksums.txt.sig'
				}
			])
		);
		q('host-processes-versions-list')!.click();
		await settle();
		expect(rows()).toEqual([
			'1.10.0 newest Deploy',
			'1.9.0 installed',
			'1.2.0 not installable: it publishes no checksums.txt.sig'
		]);
		expect(text('host-processes-version-unverifiable')).toBe(
			'not installable: it publishes no checksums.txt.sig'
		);
		// no control of any kind on the unverifiable row could ask the host to install it
		const unverifiable = document.querySelectorAll('[data-testid="host-processes-version"]')[2];
		expect(unverifiable.querySelectorAll('button, a')).toHaveLength(0);
		expect(deploy('1.2.0')).toBeNull();

		deploy('1.10.0')!.click();
		flushSync();
		api.mockResolvedValueOnce(
			answer({ upgrade: { previous: '1.9.0', installed: '1.10.0' }, restarting: true })
		);
		api.mockResolvedValue(host({ version: '1.10.0' }));
		q('host-processes-confirm-deploy-yes')!.click();
		await eventually(() =>
			expect(text('host-processes-message')).toBe(
				'Deployed flai 1.10.0 over 1.9.0; serve and MCP restarted.'
			)
		);
		expect(JSON.parse(api.mock.calls[2][1].body)).toEqual({ action: 'upgrade', version: '1.10.0' });
	});

	it('lists the releases while the host action is off, offering no deploy', async () => {
		await listed(host({ host_enabled: false }));
		expect(rows()).toHaveLength(3);
		expect(deploy('1.10.0')).toBeNull();
		expect(deploy('1.8.0')).toBeNull();
	});

	it('deploys a chosen release once confirmed, waits for the host, and reports the version', async () => {
		await listed(host(), fast);
		deploy('1.10.0')!.click();
		flushSync();
		expect(api).toHaveBeenCalledTimes(2);
		expect(text('host-processes-confirm-deploy')).toContain('Install flai 1.10.0 on the host?');
		expect(text('host-processes-confirm-deploy')).not.toContain('flai.minimum');

		api.mockImplementationOnce(() => Promise.reject(new TypeError('network error')));
		q('host-processes-confirm-deploy-yes')!.click();
		await settleThrough(2);
		expect(lastPost()).toEqual({ action: 'upgrade', version: '1.10.0' });
		api.mockResolvedValue(host({ version: '1.10.0' }));
		await eventually(() =>
			expect(text('host-processes-message')).toBe(
				'Deployed flai 1.10.0 over 1.9.0; serve and MCP restarted.'
			)
		);
		expect(q('host-processes-confirm-deploy')).toBeNull();
	});

	it('warns before going back below a project’s flai.minimum, and deploys it when confirmed', async () => {
		await listed(host(), fast);
		deploy('1.8.0')!.click();
		flushSync();
		const said = text('host-processes-confirm-deploy')!;
		expect(said).toContain("below harbour's flai.minimum, 1.9.0");
		expect(said).toContain('flai serve leaves harbour unserved');

		api.mockResolvedValueOnce(
			answer({ upgrade: { previous: '1.9.0', installed: '1.8.0' }, restarting: true })
		);
		api.mockResolvedValue(host({ version: '1.8.0' }));
		q('host-processes-confirm-deploy-yes')!.click();
		await eventually(() =>
			expect(text('host-processes-message')).toBe(
				'Deployed flai 1.8.0 over 1.9.0; serve and MCP restarted.'
			)
		);
		expect(JSON.parse(api.mock.calls[2][1].body)).toEqual({ action: 'upgrade', version: '1.8.0' });
	});

	it('shows flai’s refusal of a release it does not list as published', async () => {
		await listed();
		deploy('1.10.0')!.click();
		flushSync();
		api.mockResolvedValueOnce(
			answer({ error: 'flai 1.10.0 is not published; published: 1.9.0, 1.8.0' }, false)
		);
		q('host-processes-confirm-deploy-yes')!.click();
		await settle();
		expect(text('host-processes-failed')).toBe(
			'flai 1.10.0 is not published; published: 1.9.0, 1.8.0'
		);
	});

	it('hides the controls but keeps the check while the host action is off, offering Turn on', async () => {
		settingsOn();
		await open(host({ host_enabled: false }));
		expect(q('host-processes-serve-restart')).toBeNull();
		expect(q('host-processes-upgrade')).toBeNull();
		expect(q('host-processes-check')).not.toBeNull();
		expect(text('host-processes-off')).toContain(
			'The host host action is off for this project. Start, stop, restart, upgrade, deploying a release, and turning start at boot on or off from here are off.'
		);
		expect(text('host-processes-off')).not.toContain('flai serve enable');
		expect(turnOn()?.textContent).toContain('Turn on host');
	});

	it('offers Check again once a serve restart gives up waiting, naming no command, and drops the message once the host answers', async () => {
		await open(host(), short);
		api.mockImplementationOnce(() => new Promise(() => {}));
		api.mockResolvedValue(answer({}, false, 502));
		q('host-processes-serve-restart')!.click();
		await eventually(() =>
			expect(text('host-processes-failed')).toBe('The host did not answer again in time.')
		);
		expect(text('host-processes-failed')).not.toContain('flai host status');
		expect(document.body.textContent).not.toContain('reload this page');
		expect(text('host-processes-check-again')).toBe('Check again');

		// still not answering: the message and Check again stay
		q('host-processes-check-again')!.click();
		await settle();
		expect(text('host-processes-failed')).toBe('The host did not answer again in time.');
		expect(text('host-processes-check-again')).toBe('Check again');
		expect(q('host-processes-check-again')!.disabled).toBe(false);

		// answering now: Check again reads /api/host, and the message goes
		api.mockResolvedValue(host({ pid: 4200 }));
		const calls = api.mock.calls.length;
		q('host-processes-check-again')!.click();
		flushSync();
		expect(text('host-processes-check-again')).toBe('Checking…');
		expect(q('host-processes-check-again')!.disabled).toBe(true);
		await settle();
		expect(api.mock.calls.length).toBe(calls + 1);
		expect(api).toHaveBeenLastCalledWith('/api/host');
		expect(q('host-processes-failed')).toBeNull();
		expect(q('host-processes-check-again')).toBeNull();
		expect(text('host-processes-host')).toBe('1.9.0, pid 4200');
	});

	it('offers Check again once an upgrade gives up waiting, naming no command', async () => {
		await open(host(), short);
		api.mockImplementationOnce(() => Promise.reject(new TypeError('network error')));
		api.mockResolvedValue(answer({}, false, 502));
		q('host-processes-upgrade')!.click();
		await eventually(() =>
			expect(text('host-processes-failed')).toBe(
				'The host did not come back on a newer flai in time.'
			)
		);
		expect(text('host-processes-failed')).not.toContain('flai host status');
		expect(text('host-processes-check-again')).toBe('Check again');
		api.mockResolvedValue(host({ version: '1.10.0' }));
		q('host-processes-check-again')!.click();
		await settle();
		expect(q('host-processes-failed')).toBeNull();
		expect(text('host-processes-host')).toBe('1.10.0, pid 4100');
	});

	it('offers no Check again for a refusal', async () => {
		await open();
		api.mockResolvedValueOnce(answer({ error: 'serve is not running' }, false));
		q('host-processes-mcp-restart')!.click();
		await settle();
		expect(text('host-processes-failed')).toBe('serve is not running');
		expect(q('host-processes-check-again')).toBeNull();
	});

	it('says how to start a host when none answers', async () => {
		await open(answer({ running: false, reason: 'flai host is not running', host_enabled: false }));
		expect(text('host-processes-none')).toContain('flai host is not running');
		expect(text('host-processes-none')).toContain('flai host start');
		expect(q('host-processes-check')).toBeNull();
	});

	describe('start at boot (S-0986, ADR-0390)', () => {
		const service = (over: Record<string, unknown> = {}) => ({
			platform: 'linux',
			manager: 'systemd',
			supported: true,
			file: '/home/op/.config/systemd/user/flai-host.service',
			installed: true,
			enabled: true,
			running: true,
			command: ['/home/op/.flai/bin/flai', 'host', '--config', '/home/op/.flai/config.json'],
			linger: true,
			...over
		});
		const off = { installed: false, enabled: false, running: false };
		const toggle = () => {
			q('host-processes-autostart-switch')!.click();
			flushSync();
		};
		const box = () => q('host-processes-autostart-switch') as unknown as HTMLInputElement;

		it('says whether the machine starts flai host: on, installed but not enabled, or off', async () => {
			for (const [over, said] of [
				[{}, 'on'],
				[{ enabled: false, running: false }, 'installed but not enabled'],
				[off, 'off']
			] as const) {
				await open(host({ autostart: service(over) }));
				expect(text('host-processes-autostart-state')).toBe(said);
				expect(box().getAttribute('role')).toBe('switch');
				expect(box().checked).toBe(said === 'on');
				expect(q('host-processes-autostart-linger')).toBeNull();
				unmount(c!);
				c = undefined;
				document.body.innerHTML = '';
			}
		});

		it('says it starts at the first login, not at boot, with linger off', async () => {
			await open(host({ autostart: service({ linger: false }) }));
			expect(text('host-processes-autostart-state')).toBe('on');
			expect(text('host-processes-autostart-linger')).toBe(
				'It starts at your first login, not at boot.'
			);
		});

		it('shows the refusal’s reason and the step that remains, with no switch', async () => {
			await open(
				host({
					autostart: {
						platform: 'linux',
						supported: false,
						refused: 'no systemd user manager answers',
						remains: 'set systemd=true under [boot] in /etc/wsl.conf',
						...off
					}
				})
			);
			expect(text('host-processes-autostart-state')).toBe(
				'not available here: no systemd user manager answers; what remains: set systemd=true under [boot] in /etc/wsl.conf'
			);
			expect(q('host-processes-autostart-switch')).toBeNull();
		});

		it('says why the service could not be read', async () => {
			await open(
				host({ autostart: { platform: 'linux', supported: true, ...off, error: 'no HOME' } })
			);
			expect(text('host-processes-autostart-state')).toBe('not read: no HOME');
		});

		it('shows nothing of it for a flai that does not report it', async () => {
			await open();
			expect(q('host-processes-autostart')).toBeNull();
		});

		it('shows it while no host runs, when it matters most', async () => {
			await open(
				answer({
					running: false,
					reason: 'flai host is not running',
					host_enabled: true,
					autostart: service(off)
				})
			);
			expect(text('host-processes-none')).toContain('flai host is not running');
			expect(text('host-processes-autostart-state')).toBe('off');
			expect(q('host-processes-autostart-switch')).not.toBeNull();
		});

		it('turns it on, then reads the host again', async () => {
			await open(host({ autostart: service(off) }));
			api.mockResolvedValueOnce(answer(service()));
			api.mockResolvedValueOnce(host({ autostart: service() }));
			toggle();
			await settle();
			expect(api.mock.calls[1][0]).toBe('/api/host');
			expect(JSON.parse(api.mock.calls[1][1].body)).toEqual({ autostart: true });
			expect(api.mock.calls[2]).toEqual(['/api/host']);
			expect(text('host-processes-autostart-state')).toBe('on');
			expect(box().checked).toBe(true);
		});

		it('says why linger was refused when it is turned on', async () => {
			await open(host({ autostart: service(off) }));
			api.mockResolvedValueOnce(
				answer(service({ linger: false, linger_refused: 'loginctl: access denied' }))
			);
			api.mockResolvedValueOnce(host({ autostart: service({ linger: false }) }));
			toggle();
			await settle();
			expect(text('host-processes-autostart-linger-refused')).toBe(
				'Linger was refused, so it starts at your first login, not at boot: loginctl: access denied'
			);
			expect(q('host-processes-autostart-linger')).toBeNull();
		});

		it('turns it off, then reads the host again', async () => {
			await open(host({ autostart: service() }), fast);
			api.mockResolvedValueOnce(answer(service(off)));
			api.mockResolvedValueOnce(host({ autostart: service(off) }));
			toggle();
			await settle();
			expect(JSON.parse(api.mock.calls[1][1].body)).toEqual({ autostart: false });
			expect(text('host-processes-autostart-state')).toBe('off');
			expect(box().checked).toBe(false);
		});

		it('takes a lost connection on turning it off as going ahead, and polls until it is off', async () => {
			await open(host({ autostart: service() }), fast);
			api.mockImplementationOnce(() => new Promise(() => {}));
			// what still answers first is the host before the service was removed
			api.mockResolvedValueOnce(host({ autostart: service() }));
			api.mockResolvedValue(host({ autostart: service(off) }));
			toggle();
			await eventually(() => expect(text('host-processes-autostart-state')).toBe('off'));
			expect(JSON.parse(api.mock.calls[1][1].body)).toEqual({ autostart: false });
			expect(api.mock.calls.length).toBeGreaterThan(3);
			expect(q('host-processes-autostart-failed')).toBeNull();
		});

		it('says how to start a host when turning it off stopped the one this page reached', async () => {
			await open(host({ autostart: service() }), fast);
			api.mockResolvedValueOnce(
				answer({ error: 'the host flai went away before it answered' }, false, 502)
			);
			api.mockResolvedValue(
				answer({ running: false, reason: 'no flai is connected', host_enabled: false })
			);
			toggle();
			await eventually(() =>
				expect(text('host-processes-none')).toBe(
					'Start at boot is off, and the host the service ran stopped with it. Start one in a shell on the host with flai host start.'
				)
			);
		});

		it('shows flai’s refusal and leaves the switch as it was', async () => {
			await open(host({ autostart: service(off) }));
			api.mockResolvedValueOnce(
				answer({ error: 'enabling the flai host service: Failed to connect to bus' }, false, 422)
			);
			toggle();
			await settle();
			expect(text('host-processes-autostart-failed')).toBe(
				'enabling the flai host service: Failed to connect to bus'
			);
			expect(text('host-processes-autostart-state')).toBe('off');
			expect(box().checked).toBe(false);
			expect(api).toHaveBeenCalledTimes(2);
		});

		it('offers Check again once turning it off gives up waiting, naming no command', async () => {
			await open(host({ autostart: service() }), short);
			api.mockImplementationOnce(() => new Promise(() => {}));
			api.mockResolvedValue(answer({}, false, 502));
			toggle();
			await eventually(() =>
				expect(text('host-processes-autostart-failed')).toBe(
					'The host did not answer again in time.'
				)
			);
			expect(text('host-processes-autostart-failed')).not.toContain('flai host autostart status');
			expect(text('host-processes-autostart-failed')).not.toContain('flai host status');
			expect(document.body.textContent).not.toContain('reload this page');
			expect(text('host-processes-autostart-check-again')).toBe('Check again');
			expect(q('host-processes-check-again')).toBeNull();

			api.mockResolvedValue(host({ autostart: service(off) }));
			q('host-processes-autostart-check-again')!.click();
			flushSync();
			expect(text('host-processes-autostart-check-again')).toBe('Checking…');
			await settle();
			expect(api).toHaveBeenLastCalledWith('/api/host');
			expect(q('host-processes-autostart-failed')).toBeNull();
			expect(q('host-processes-autostart-check-again')).toBeNull();
			expect(text('host-processes-autostart-state')).toBe('off');
		});

		it('hides the switch while the host action is off, offering its Turn on', async () => {
			settingsOn();
			await open(host({ host_enabled: false, autostart: service() }));
			expect(text('host-processes-autostart-state')).toBe('on');
			expect(q('host-processes-autostart-switch')).toBeNull();
			expect(text('host-processes-off')).toContain('turning start at boot on or off');
			expect(text('host-processes-off')).not.toContain('flai serve enable');
			expect(turnOn()?.textContent).toContain('Turn on host');
		});

		it('offers its Turn on with no host running too', async () => {
			settingsOn();
			await open(
				answer({
					running: false,
					reason: 'flai host is not running',
					host_enabled: false,
					autostart: service(off)
				})
			);
			expect(q('host-processes-autostart-switch')).toBeNull();
			expect(text('host-processes-off')).toContain(
				'The host host action is off for this project. Turning start at boot on or off from here is off.'
			);
			expect(text('host-processes-off')).not.toContain('flai serve enable');
			expect(turnOn()?.textContent).toContain('Turn on host');
		});
	});
});
