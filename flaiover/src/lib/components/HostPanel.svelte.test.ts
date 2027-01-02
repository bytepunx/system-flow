import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import HostPanel from './HostPanel.svelte';

const api = vi.fn();
// Clean up, which the panel holds (ADR-0393 item 6), asks /api/prune on its own: it is answered
// apart, so the dashboard's answers stay in the order each test gives them.
const prune = vi.fn();
vi.mock('$lib/api', () => ({
	api: (...args: unknown[]) => (args[0] === '/api/prune' ? prune(...args) : api(...args))
}));

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
// For a flow that itself waits on real (if short) timers: waits for the outcome, however long the
// machine takes over them, rather than a fixed time.
const eventually = (assert: () => void) =>
	vi.waitFor(
		() => {
			flushSync();
			assert();
		},
		{ timeout: 4000, interval: 5 }
	);
// an answer that takes ms to come, as a poll does on a loaded machine
const slowly = (ms: number, value: unknown) =>
	new Promise((resolve) => setTimeout(() => resolve(value), ms));
const answer = (body: unknown, ok = true) => ({
	ok,
	statusText: 'Error',
	json: async () => body
});
const status = (over: Record<string, unknown> = {}) =>
	answer({
		container: 'flaiover',
		running: true,
		image: 'ghcr.io/bytepunx/flaiover:0.22.6',
		serves: ['harbour'],
		dashboard_enabled: true,
		...over
	});

describe('HostPanel', () => {
	let c: ReturnType<typeof mount> | undefined;
	beforeEach(() => {
		prune.mockResolvedValue(
			answer({ dry_run: true, items: [], size: 0, removed: 0, failed: 0, host_enabled: true })
		);
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		prune.mockReset();
		document.body.innerHTML = '';
	});

	it('holds Clean up below the dashboard, listing what flai host prune would remove', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		const panel = document.querySelector('[data-testid="host-panel"]')!;
		const cleanup = document.querySelector('[data-testid="host-cleanup"]')!;
		expect(panel.compareDocumentPosition(cleanup) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
		expect(prune).toHaveBeenCalledWith('/api/prune');
		expect(cleanup.textContent).toContain('Nothing is left over to remove.');
	});

	it('shows what is running and hides the buttons but Check for updates and Versions when the action is off', async () => {
		api.mockResolvedValueOnce(status({ dashboard_enabled: false }));
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		const text = document.querySelector('[data-testid="host-panel-status"]')!.textContent!;
		expect(text).toContain('flaiover');
		expect(text).toContain('ghcr.io/bytepunx/flaiover:0.22.6');
		expect(text).toContain('harbour');
		const buttons = [...document.querySelectorAll('button')];
		expect(buttons.map((b) => b.textContent)).toEqual(['Check for updates', 'Versions']);
		const off = document.querySelector('[data-testid="host-panel-off"]')!.textContent!;
		expect(off.replace(/\s+/g, ' ')).toContain(
			'The dashboard host action is off for this project. Restart, upgrade, deploying a release, and stop from here are off.'
		);
		expect(document.body.textContent).not.toContain('flai serve enable dashboard');
	});

	it('offers Turn on dashboard while the action is off and settings is on', async () => {
		api.mockImplementation(async (url: string) =>
			url === '/api/settings' ? answer({ here: true }) : answer({}, false)
		);
		api.mockResolvedValueOnce(status({ dashboard_enabled: false }));
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		const off = document.querySelector('[data-testid="host-panel-off"]')!;
		const turnOn = off.querySelector('[data-testid="action-button"]');
		expect(turnOn?.textContent).toContain('Turn on dashboard');
		expect(off.textContent).not.toContain('flai serve enable');
	});

	it('checks for an update while the action is off', async () => {
		api.mockResolvedValueOnce(status({ dashboard_enabled: false }));
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		api.mockResolvedValueOnce(answer({ running: true, upgrade_available: false }));
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-check"]')!.click();
		await settle();
		expect(api).toHaveBeenLastCalledWith(
			'/api/dashboard',
			expect.objectContaining({ method: 'POST', body: JSON.stringify({ action: 'check' }) })
		);
		expect(document.querySelector('[data-testid="host-panel-check-result"]')).not.toBeNull();
	});

	it('offers the four actions once enabled', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		for (const testid of [
			'host-panel-check',
			'host-panel-restart',
			'host-panel-upgrade',
			'host-panel-stop'
		]) {
			expect(document.querySelector(`[data-testid="${testid}"]`)).not.toBeNull();
		}
	});

	it('checks for an update without touching the running container', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		api.mockResolvedValueOnce(answer({ running: true, upgrade_available: true }));
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-check"]')!.click();
		await settle();
		expect(api).toHaveBeenLastCalledWith(
			'/api/dashboard',
			expect.objectContaining({ method: 'POST', body: JSON.stringify({ action: 'check' }) })
		);
		expect(document.querySelector('[data-testid="host-panel-check-result"]')!.textContent).toBe(
			'An update is available.'
		);
	});

	// S-0544: the status line names the dashboard's own version, and a check names the version
	// running and the one available, the release flai resolved, or the image where it has none.
	it('shows the version of the dashboard running beside its image', async () => {
		api.mockResolvedValueOnce(
			status({ image: 'ghcr.io/bytepunx/flaiover:latest', version: '1.40.0' })
		);
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		const text = document.querySelector('[data-testid="host-panel-status"]')!.textContent!;
		expect(text).toContain('ghcr.io/bytepunx/flaiover:latest');
		expect(text).toContain('(dashboard 1.40.0)');
	});

	// ADR-0393 item 7 (I-0495): a dashboard whose port another process holds is port held, not
	// running, with the holder flai names and how to free it, which needs root.
	const shown = async (over: Record<string, unknown>) => {
		api.mockResolvedValueOnce(status(over));
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		// As a browser shows it: the markup's line breaks collapse to single spaces.
		const text = (testid: string) => {
			const el = document.querySelector(`[data-testid="${testid}"]`);
			return el ? el.textContent!.replace(/\s+/g, ' ') : null;
		};
		return { line: text('host-panel-status')!, held: text('host-panel-port-held') };
	};

	it('shows a port-held dashboard as port held, naming its holder and how to free it', async () => {
		const { line, held } = await shown({
			state: 'port-held',
			port_holder: {
				pid: 188220,
				host_ip: '0.0.0.0',
				host_port: 4242,
				container_ip: '172.17.0.2',
				container_port: '3000'
			}
		});
		expect(line).toContain('port held');
		expect(line).not.toContain('running');
		expect(held).toContain('PID 188220');
		expect(held).toContain('172.17.0.2:3000');
		expect(held).toContain('needs root');
		expect(held).toContain('sudo kill 188220');
		expect(held).toContain('containerd-shim');
		expect(held).toContain('restart the Docker daemon');
		expect(held).toContain('starts the dashboard again on its own');
		const codes = [...document.querySelectorAll('[data-testid="host-panel-port-held"] code')];
		expect(codes.map((e) => e.textContent)).toContain('sudo kill 188220');
	});

	it('says a process other than the container holds the port when flai named no holder', async () => {
		const { line, held } = await shown({ state: 'port-held' });
		expect(line).toContain('port held');
		expect(held).toContain('A process other than the dashboard');
		expect(held).toContain('ss -ltnp');
		expect(held).not.toContain('PID');
	});

	it('shows running, with no port-held note, when the state is running', async () => {
		const { line, held } = await shown({ state: 'running' });
		expect(line).toContain('running');
		expect(line).not.toContain('port held');
		expect(held).toBeNull();
	});

	const checked = async (body: Record<string, unknown>) => {
		api.mockResolvedValueOnce(status({ version: '1.40.0' }));
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		api.mockResolvedValueOnce(answer(body));
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-check"]')!.click();
		await settle();
		return document.querySelector('[data-testid="host-panel-check-result"]')!.textContent!.trim();
	};

	it('names the version running and the release available when a check finds one', async () => {
		expect(
			await checked({
				running: true,
				upgrade_available: true,
				release: '1.41.0',
				image: 'ghcr.io/bytepunx/flaiover:latest',
				version: '1.40.0'
			})
		).toBe('Dashboard 1.40.0 is running; 1.41.0 is available.');
	});

	it('names the image available when the check knows no release, and the running version from the status', async () => {
		expect(
			await checked({ running: true, upgrade_available: true, image: 'example/flaiover:edge' })
		).toBe('Dashboard 1.40.0 is running; example/flaiover:edge is available.');
	});

	it('names the version running when a check finds it the latest', async () => {
		expect(
			await checked({
				running: true,
				upgrade_available: false,
				release: '1.40.0',
				version: '1.40.0'
			})
		).toBe('Dashboard 1.40.0 is the latest.');
	});

	it('shows a plain refusal when a check fails outright', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		api.mockResolvedValueOnce(answer({ error: 'docker is required' }, false));
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-check"]')!.click();
		await settle();
		expect(document.querySelector('[data-testid="host-panel-failed"]')!.textContent).toBe(
			'docker is required'
		);
	});

	// Real timing, cut to a few milliseconds via props, rather than vi.useFakeTimers(): the
	// component races a fetch against setTimeout inside its own async flow, which fake timers do
	// not advance until the microtasks they unblock are themselves awaited, and getting that
	// interleaving right is far more fragile than just making the real waits short.
	// Under machine load a 5 ms timer can take far longer, so the give-up is seconds away: at 50 ms
	// the panel could give up before the answer a test waits for came (I-0557).
	const fast = { disconnectTimeoutMs: 5, reconnectPollMs: 5, reconnectGiveUpMs: 3000 };
	// a give-up short enough to reach in a test
	const short = { ...fast, reconnectGiveUpMs: 50 };

	it('treats a restart that drops the connection as proceeding, then reports what reconnected', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body, props: fast });
		flushSync();
		await settle();

		// the POST never resolves: the container answering it was stopped mid-request
		api.mockImplementationOnce(() => new Promise(() => {}));
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-restart"]')!.click();
		await eventually(() =>
			expect(document.querySelector('[data-testid="host-panel-reconnecting"]')).not.toBeNull()
		);

		// the new container answers once it is back
		api.mockResolvedValue(status({ image: 'ghcr.io/bytepunx/flaiover:0.22.6' }));
		await eventually(() =>
			expect(document.querySelector('[data-testid="host-panel-message"]')?.textContent).toBe(
				'Reconnected.'
			)
		);
		expect(document.querySelector('[data-testid="host-panel-reconnecting"]')).toBeNull();
	});

	it('reports what reconnected though the first poll fails slowly, as on a loaded machine', async () => {
		// I-0557: the poll took longer than the fixed 20 ms the tests waited and the 50 ms give-up,
		// so the test read the page before the message, or the panel gave up before the next poll
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body, props: fast });
		flushSync();
		await settle();
		api.mockImplementationOnce(() => new Promise(() => {}));
		api.mockImplementationOnce(() => slowly(80, answer({}, false)));
		api.mockResolvedValue(status());
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-restart"]')!.click();
		await eventually(() =>
			expect(document.querySelector('[data-testid="host-panel-message"]')?.textContent).toBe(
				'Reconnected.'
			)
		);
		expect(document.querySelector('[data-testid="host-panel-failed"]')).toBeNull();
	});

	const checkAgain = () =>
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-check-again"]');

	it('offers Check again once a restart gives up reconnecting, naming no command, and shows the status once it answers', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body, props: short });
		flushSync();
		await settle();
		api.mockImplementationOnce(() => new Promise(() => {}));
		api.mockResolvedValue(answer({}, false));
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-restart"]')!.click();
		await eventually(() =>
			expect(document.querySelector('[data-testid="host-panel-failed"]')).not.toBeNull()
		);
		const failed = document.querySelector('[data-testid="host-panel-failed"]')!.textContent;
		expect(failed).toBe('Did not reconnect within a minute.');
		expect(failed).not.toContain('flai dashboard status');
		expect(document.body.textContent).not.toContain('reload this page');
		expect(checkAgain()!.textContent).toBe('Check again');

		// still not answering: the message and Check again stay
		checkAgain()!.click();
		await settle();
		expect(document.querySelector('[data-testid="host-panel-failed"]')).not.toBeNull();
		expect(checkAgain()!.textContent).toBe('Check again');
		expect(checkAgain()!.disabled).toBe(false);

		// answering now: Check again reads the status, and the message goes
		api.mockResolvedValue(status({ image: 'ghcr.io/bytepunx/flaiover:0.22.7' }));
		const calls = api.mock.calls.length;
		checkAgain()!.click();
		flushSync();
		expect(checkAgain()!.textContent).toBe('Checking…');
		expect(checkAgain()!.disabled).toBe(true);
		await settle();
		expect(api.mock.calls.length).toBe(calls + 1);
		expect(api).toHaveBeenLastCalledWith('/api/dashboard');
		expect(document.querySelector('[data-testid="host-panel-failed"]')).toBeNull();
		expect(checkAgain()).toBeNull();
		expect(document.querySelector('[data-testid="host-panel-status"]')!.textContent).toContain(
			'ghcr.io/bytepunx/flaiover:0.22.7'
		);
	});

	it('offers Check again when the dashboard cannot be reached at all after a restart gives up', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body, props: short });
		flushSync();
		await settle();
		api.mockImplementationOnce(() => new Promise(() => {}));
		api.mockRejectedValue(new Error('network'));
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-restart"]')!.click();
		await eventually(() => expect(checkAgain()).not.toBeNull());
		expect(document.querySelector('[data-testid="host-panel-unreachable"]')).not.toBeNull();
		expect(document.querySelector('[data-testid="host-panel-failed"]')!.textContent).toBe(
			'Did not reconnect within a minute.'
		);
		api.mockResolvedValue(status());
		checkAgain()!.click();
		await settle();
		expect(document.querySelector('[data-testid="host-panel-unreachable"]')).toBeNull();
		expect(document.querySelector('[data-testid="host-panel-failed"]')).toBeNull();
		expect(document.querySelector('[data-testid="host-panel-status"]')).not.toBeNull();
	});

	it('says what changed when an upgrade reconnects to a different version', async () => {
		api.mockResolvedValueOnce(status({ image: 'ghcr.io/bytepunx/flaiover:0.22.6' }));
		c = mount(HostPanel, { target: document.body, props: fast });
		flushSync();
		await settle();

		api.mockImplementationOnce(() => new Promise(() => {}));
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-upgrade"]')!.click();
		await eventually(() =>
			expect(document.querySelector('[data-testid="host-panel-reconnecting"]')).not.toBeNull()
		);

		api.mockResolvedValue(status({ image: 'ghcr.io/bytepunx/flaiover:0.22.7' }));
		await eventually(() =>
			expect(document.querySelector('[data-testid="host-panel-message"]')?.textContent).toBe(
				'Reconnected — now running ghcr.io/bytepunx/flaiover:0.22.7.'
			)
		);
	});

	it('reports an upgrade that never became healthy as a plain failure, the previous container untouched', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		api.mockResolvedValueOnce(
			answer(
				{
					error:
						'upgrade to ghcr.io/bytepunx/flaiover:latest failed: the new image did not answer healthy in time; flaiover keeps running unchanged'
				},
				false
			)
		);
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-upgrade"]')!.click();
		await settle();
		expect(document.querySelector('[data-testid="host-panel-failed"]')!.textContent).toContain(
			'keeps running unchanged'
		);
		expect(document.querySelector('[data-testid="host-panel-reconnecting"]')).toBeNull();
	});

	it('stops and shows whether the container itself stopped or just unregistered', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		api.mockResolvedValueOnce(
			answer({ container: 'flaiover', state: 'still-running', serves: ['quay'] })
		);
		api.mockResolvedValueOnce(status({ serves: ['quay'] }));
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-stop"]')!.click();
		await settle();
		expect(document.querySelector('[data-testid="host-panel-message"]')!.textContent).toBe(
			'Unregistered; still serving quay.'
		);
	});

	// Found live (S-0081, T-0325): stopping the last project stops the very container answering
	// the request, the same self-termination a restart causes; the first version of this
	// component only raced that fetch for restart and upgrade, so a real "last project" stop
	// threw an unhandled rejection instead of reporting anything.
	it('treats a stop that drops the connection as the container genuinely gone, not a failure', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body, props: fast });
		flushSync();
		await settle();
		api.mockImplementationOnce(() => new Promise(() => {}));
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-stop"]')!.click();
		await eventually(() =>
			expect(document.querySelector('[data-testid="host-panel-message"]')?.textContent).toContain(
				'last project'
			)
		);
		expect(document.querySelector('[data-testid="host-panel-reconnecting"]')).toBeNull();
		expect(document.querySelector('[data-testid="host-panel-failed"]')).toBeNull();
	});

	const release = (version: string, over: Record<string, unknown> = {}) => ({
		version,
		tag: `flaiover/v${version}`,
		running: false,
		configured: false,
		latest: false,
		...over
	});
	const releases = () =>
		answer([
			release('0.22.7', { latest: true }),
			release('0.22.6', { running: true, configured: true }),
			release('0.22.5')
		]);
	const confirmYes = () =>
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-confirm-deploy-yes"]')!;
	const list = () => document.querySelector('ul[aria-label="Published dashboard releases"]');
	const rows = () =>
		[...list()!.querySelectorAll('li')].map((li) => li.textContent!.replace(/\s+/g, ' ').trim());
	const deploy = (version: string) =>
		document.querySelector<HTMLButtonElement>(`button[aria-label="Deploy ${version}"]`);
	const confirm = () => document.querySelector('[data-testid="host-panel-confirm-deploy"]');

	async function listed(over: Record<string, unknown> = {}, props = {}) {
		api.mockResolvedValueOnce(status(over));
		c = mount(HostPanel, { target: document.body, props });
		flushSync();
		await settle();
		api.mockResolvedValueOnce(releases());
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-versions-list"]')!.click();
		await settle();
	}

	it('lists the published releases newest first, marking the running, newest, and configured', async () => {
		await listed();
		expect(api).toHaveBeenLastCalledWith(
			'/api/dashboard',
			expect.objectContaining({ method: 'POST', body: JSON.stringify({ action: 'versions' }) })
		);
		expect(rows()).toEqual(['0.22.7 newest Deploy', '0.22.6 running, configured', '0.22.5 Deploy']);
		expect(deploy('0.22.6')).toBeNull();
	});

	it('lists the releases while the action is off, offering no deploy', async () => {
		await listed({ dashboard_enabled: false });
		expect(rows()).toHaveLength(3);
		expect(deploy('0.22.5')).toBeNull();
		expect(deploy('0.22.7')).toBeNull();
	});

	it('deploys a chosen release once confirmed, saying it lasts until the next Upgrade, and reconnects', async () => {
		await listed({}, fast);
		deploy('0.22.5')!.click();
		flushSync();
		expect(api).toHaveBeenCalledTimes(2);
		const said = confirm()!.textContent!.replace(/\s+/g, ' ');
		expect(said).toContain('applies to this container, not the configuration');
		expect(said).toContain(
			'keeps running through restarts until the next Upgrade, which goes to the configured tag, or a start after a stop'
		);
		expect(said).toContain('flai config set dashboard.tag');

		// the POST never resolves: the container answering it was swapped mid-request
		api.mockImplementationOnce(() => new Promise(() => {}));
		confirmYes().click();
		await eventually(() =>
			expect(document.querySelector('[data-testid="host-panel-reconnecting"]')).not.toBeNull()
		);
		expect(JSON.parse(api.mock.calls[2][1].body)).toEqual({ action: 'upgrade', tag: '0.22.5' });

		api.mockResolvedValue(status({ image: 'ghcr.io/bytepunx/flaiover:0.22.5' }));
		await eventually(() =>
			expect(document.querySelector('[data-testid="host-panel-message"]')).not.toBeNull()
		);
		const message = document.querySelector('[data-testid="host-panel-message"]')!.textContent!;
		expect(message).toContain('Reconnected — now running ghcr.io/bytepunx/flaiover:0.22.5.');
		expect(message).toContain('keeps running through restarts until the next Upgrade');
		expect(confirm()).toBeNull();
	});

	it('marks a release with no digest list this flai can verify as not deployable, with no deploy, and deploys a verifiable one', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		api.mockResolvedValueOnce(
			answer([
				release('0.22.7', { latest: true, unverifiable: false }),
				release('0.22.6', { running: true, configured: true }),
				release('0.22.5'),
				release('0.21.0', {
					unverifiable: true,
					signature: 'missing',
					reason: 'it publishes no signed digest list'
				}),
				release('0.20.0', { unverifiable: true, signature: 'unknown-key' })
			])
		);
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-versions-list"]')!.click();
		await settle();
		expect(rows()).toEqual([
			'0.22.7 newest Deploy',
			'0.22.6 running, configured',
			'0.22.5 Deploy',
			'0.21.0 not deployable: it publishes no signed digest list',
			'0.20.0 not deployable: no digest list this flai can verify'
		]);
		expect(
			[...document.querySelectorAll('[data-testid="host-panel-version-unverifiable"]')].map(
				(s) => s.textContent
			)
		).toEqual([
			'not deployable: it publishes no signed digest list',
			'not deployable: no digest list this flai can verify'
		]);
		// no control of any kind on an unverifiable row could ask the host to deploy it
		const items = document.querySelectorAll('[data-testid="host-panel-version"]');
		expect(items[3].querySelectorAll('button, a')).toHaveLength(0);
		expect(items[4].querySelectorAll('button, a')).toHaveLength(0);
		expect(deploy('0.21.0')).toBeNull();
		expect(deploy('0.20.0')).toBeNull();

		deploy('0.22.7')!.click();
		flushSync();
		expect(confirmYes().textContent).toBe('Deploy 0.22.7');
	});

	it('shows flai’s refusal of a release it does not list as published', async () => {
		await listed();
		deploy('0.22.5')!.click();
		flushSync();
		api.mockResolvedValueOnce(
			answer({ error: 'flaiover 0.22.5 is not published; published: 0.22.7, 0.22.6' }, false)
		);
		confirmYes().click();
		await settle();
		expect(document.querySelector('[data-testid="host-panel-failed"]')!.textContent).toBe(
			'flaiover 0.22.5 is not published; published: 0.22.7, 0.22.6'
		);
	});

	it('cancels a chosen release without asking anything', async () => {
		await listed();
		deploy('0.22.7')!.click();
		flushSync();
		[...confirm()!.querySelectorAll('button')].find((b) => b.textContent === 'Cancel')!.click();
		flushSync();
		expect(confirm()).toBeNull();
		expect(api).toHaveBeenCalledTimes(2);
	});

	// Found live: an upgrade that changed nothing (already current) still made the page say
	// "Reconnected", implying a disruption that never happened, because it always waited to
	// reconnect after any clean response.
	it('does not claim a reconnect for an upgrade that touched nothing', async () => {
		api.mockResolvedValueOnce(status());
		c = mount(HostPanel, { target: document.body });
		flushSync();
		await settle();
		api.mockResolvedValueOnce(
			answer({ container: 'flaiover-s0325-scratch', outcome: 'up-to-date', to: 'a' })
		);
		document.querySelector<HTMLButtonElement>('[data-testid="host-panel-upgrade"]')!.click();
		await settle();
		expect(document.querySelector('[data-testid="host-panel-message"]')!.textContent).toContain(
			'already running the latest'
		);
		expect(document.querySelector('[data-testid="host-panel-reconnecting"]')).toBeNull();
	});
});
