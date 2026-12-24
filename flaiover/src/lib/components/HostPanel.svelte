<script lang="ts">
	// The dashboard managed from its own page (S-0081): what image and version the shared
	// container is running, a Check for updates that changes nothing and so is never gated
	// (S-0314), and Restart / Upgrade / Stop, gated on the dashboard host action (the same shape
	// push and agent already use), whose Turn on HostActionNotice offers while it is off, after
	// which the page reads its status again. Restart and, when it swaps to a new image, upgrade
	// stop the very container answering the request that asked for them: the fetch is expected to
	// end in a network error, not a clean response, so those two treat one as "proceeding" and
	// poll this page's own status until the container is reachable again, rather than trusting
	// the fetch to resolve cleanly; a wait that gives up says so with Check again, which reads the
	// status again (S-1037). Versions (S-0298) lists the published releases, a read, and
	// deploys a chosen one as Upgrade does, with its tag: once, on this container, not pinned
	// (ADR-0117, ADR-0118).
	// A release with no digest list the host's flai can verify is listed as not deployable, with
	// no deploy (S-0236). The status line names the dashboard's own version, and a check names the
	// version running and the one available, not only that one is (S-0544). A dashboard whose
	// published port another process holds shows as port held, not running, with the holder flai
	// names and how to free it, which needs root and so stays in a shell (ADR-0393 item 7). Below
	// it, Clean up lists the images and agent cache folders flai host prune would remove and
	// removes them behind the host action (ADR-0393 item 6).
	import { api } from '$lib/api';
	import { onMount } from 'svelte';
	import HostActionNotice from './HostActionNotice.svelte';
	import HostCleanup from './HostCleanup.svelte';

	/** The docker-proxy flai found holding the dashboard's published port (ADR-0267). */
	type PortHolder = {
		pid: number;
		host_port: number;
		container_ip?: string;
		container_port?: string;
	};
	type Status = {
		container: string;
		running: boolean;
		/** How the watch sees it; port-held: another process holds its port (ADR-0393 item 7). */
		state?: string;
		port_holder?: PortHolder;
		image?: string;
		url?: string;
		serves?: string[];
		/** This dashboard's own version, the one running. */
		version?: string;
		dashboard_enabled: boolean;
	};
	/** What dashboard.check answers, with the route's version of the dashboard running. */
	type Check = {
		running?: boolean;
		upgrade_available?: boolean;
		/** The signed release the configured tag resolves to; absent for an unsigned image. */
		release?: string;
		/** The image reference checked against. */
		image?: string;
		version?: string;
	};
	/** One published dashboard release as dashboard.versions lists it, newest first. */
	type Release = {
		version: string;
		tag: string;
		running: boolean;
		configured: boolean;
		latest: boolean;
		/** Set, with signature and reason, when the host's flai cannot verify the release's digest list. */
		unverifiable?: boolean;
		signature?: 'missing' | 'bad' | 'unknown-key';
		reason?: string;
	};

	// The wait before a stalled restart/upgrade POST is treated as "the container answering it is
	// gone, not failed", and the interval between reconnect polls after that: real values, cut to
	// milliseconds in tests, so the tests do not spend real seconds waiting on them.
	let {
		disconnectTimeoutMs = 4000,
		reconnectPollMs = 1500,
		reconnectGiveUpMs = 60_000
	}: {
		disconnectTimeoutMs?: number;
		reconnectPollMs?: number;
		reconnectGiveUpMs?: number;
	} = $props();

	let status = $state<Status | null>(null);
	let loadFailed = $state(false);
	let busy = $state<'check' | 'versions' | 'restart' | 'upgrade' | 'stop' | null>(null);
	let reconnecting = $state(false);
	let message = $state<string | null>(null);
	let checkResult = $state<Check | null>(null);
	let releases = $state<Release[] | null>(null);
	let chosen = $state<Release | null>(null);
	let failed = $state<string | null>(null);
	// Set when failed says a reconnect wait gave up, so the panel offers Check again (S-1037).
	let gaveUp = $state(false);
	let checking = $state(false);

	// ADR-0118: how long a release chosen here lasts, said with the result of deploying one.
	const LASTS =
		'It keeps running through restarts until the next Upgrade, which goes to the configured tag, or a start after a stop.';

	// What a check found, naming the version running and the one available where they are known.
	function checkText(c: Check): string {
		if (c.running === false) return 'Not running; Restart starts it.';
		const running = c.version ?? status?.version;
		const available = c.release ?? c.image;
		if (c.upgrade_available) {
			if (!available) return 'An update is available.';
			return running
				? `Dashboard ${running} is running; ${available} is available.`
				: `${available} is available.`;
		}
		return running ? `Dashboard ${running} is the latest.` : 'Already running the latest.';
	}

	// The container address a port holder forwards to, as flai names it, or "" when it named none.
	function forwardsTo(h: PortHolder): string {
		if (!h.container_ip || !h.container_port) return '';
		const ip = h.container_ip.includes(':') ? `[${h.container_ip}]` : h.container_ip;
		return `${ip}:${h.container_port}`;
	}

	async function load(): Promise<boolean> {
		try {
			const r = await api('/api/dashboard');
			if (!r.ok) return false;
			status = await r.json();
			loadFailed = false;
			return true;
		} catch {
			loadFailed = true;
			return false;
		}
	}

	function sleep(ms: number): Promise<void> {
		return new Promise((resolve) => setTimeout(resolve, ms));
	}

	// Restart always stops the container answering this very request; a swapping upgrade does on
	// success; stop does when this was the last project registered. All three fetches are raced
	// against a short client-side timeout: whichever comes first, a network error or the timeout,
	// is treated the same as "proceeding", not as a failure — found live (S-0081, T-0325): the
	// first version of this page called plain fetch for stop and always waited to reconnect after
	// upgrade, so an upgrade that changed nothing showed "Reconnected" for a container that was
	// never touched, and a stop that was genuinely the last project threw an unhandled rejection
	// instead of reporting anything.
	async function fireAndExpectMaybeNoAnswer(
		action: 'restart' | 'upgrade' | 'stop',
		tag?: string
	): Promise<{ ok: true; body: Record<string, unknown> } | { ok: false; body?: unknown } | 'gone'> {
		const attempt = api('/api/dashboard', {
			method: 'POST',
			body: JSON.stringify(tag === undefined ? { action } : { action, tag })
		})
			.then(async (r) => ({ ok: r.ok, body: await r.json().catch(() => ({})) }))
			.catch(() => 'gone' as const);
		const timeout = sleep(disconnectTimeoutMs).then(() => 'gone' as const);
		return Promise.race([attempt, timeout]);
	}

	async function waitForReconnect(previousImage: string | undefined, after = '') {
		reconnecting = true;
		const deadline = Date.now() + reconnectGiveUpMs;
		while (Date.now() < deadline) {
			await sleep(reconnectPollMs);
			if (await load()) {
				message =
					(status?.image && status.image !== previousImage
						? `Reconnected — now running ${status.image}.`
						: 'Reconnected.') + after;
				reconnecting = false;
				return;
			}
		}
		reconnecting = false;
		failed = 'Did not reconnect within a minute.';
		gaveUp = true;
	}

	// Check again, after a reconnect wait gave up: reads the status again, and once the dashboard
	// answers, drops the message so the panel shows its status as usual.
	async function checkAgain() {
		if (checking) return;
		checking = true;
		try {
			if (await load()) {
				failed = null;
				gaveUp = false;
			}
		} finally {
			checking = false;
		}
	}

	// tag, given only with upgrade, deploys that published release in place of the configured one.
	async function act(action: 'check' | 'versions' | 'restart' | 'upgrade' | 'stop', tag?: string) {
		if (busy) return;
		busy = action;
		message = failed = null;
		gaveUp = false;
		checkResult = null;
		releases = chosen = null;
		const previousImage = status?.image;
		try {
			if (action === 'check' || action === 'versions') {
				const r = await api('/api/dashboard', {
					method: 'POST',
					body: JSON.stringify({ action })
				});
				const body = await r.json().catch(() => ({}));
				if (!r.ok) {
					failed = body.error ?? r.statusText;
					return;
				}
				if (action === 'check') checkResult = body;
				else releases = Array.isArray(body) ? body : [];
				return;
			}
			if (action === 'stop') {
				const outcome = await fireAndExpectMaybeNoAnswer('stop');
				if (outcome === 'gone') {
					// This was the last project: the container is genuinely gone, and with it
					// this page's own way of reaching it again. Nothing to reconnect to.
					message = 'Stopping: this was the last project, so the container is gone.';
					return;
				}
				if (!outcome.ok) {
					failed = (outcome.body as { error?: string })?.error ?? 'the action failed';
					return;
				}
				const body = outcome.body as { container?: string; state?: string; serves?: string[] };
				message =
					body.state === 'stopped'
						? `${body.container} stopped.`
						: body.state === 'still-running'
							? `Unregistered; still serving ${(body.serves ?? []).join(', ')}.`
							: `${body.container} was not running.`;
				if (body.state !== 'stopped') await load();
				return;
			}
			const outcome = await fireAndExpectMaybeNoAnswer(action, tag);
			const after = tag === undefined ? '' : ` ${LASTS}`;
			if (outcome === 'gone') {
				await waitForReconnect(previousImage, after);
				return;
			}
			if (!outcome.ok) {
				failed = (outcome.body as { error?: string })?.error ?? 'the action failed';
				return;
			}
			// A clean response beat the container's own teardown. Restart always cycles the
			// container, so it always reconnects; upgrade only touched anything if it actually
			// swapped — "up-to-date" or "started" never stopped what was already answering.
			const done = outcome.body as { outcome?: string; to?: string };
			if (action === 'restart' || done.outcome === 'upgraded') {
				await waitForReconnect(previousImage, after);
				return;
			}
			const container = status?.container ?? 'flaiover';
			message =
				done.outcome === 'up-to-date'
					? tag === undefined
						? `${container} is already running the latest.`
						: `${container} is already running ${done.to ?? tag}.`
					: `Started.${after}`;
		} finally {
			busy = null;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<div class="max-w-3xl rounded border border-line bg-surface p-4 text-sm" data-testid="host-panel">
	<h2 class="font-semibold text-ink">Dashboard</h2>

	{#if !status && !loadFailed}
		<p class="mt-2 text-muted">Loading…</p>
	{:else if loadFailed && !reconnecting}
		<p class="mt-2 text-warn" data-testid="host-panel-unreachable">
			Could not reach the dashboard.
		</p>
		{#if gaveUp}
			<p class="mt-2 text-warn" role="status" data-testid="host-panel-failed">{failed}</p>
			{@render checkAgainButton()}
		{/if}
	{:else if status}
		<p class="mt-2" data-testid="host-panel-status">
			{#if status.state === 'port-held'}
				<span class="font-mono">{status.container}</span>
				<span class="text-warn">port held</span>: another process holds its published port, so the
				container does not answer there.
			{:else if status.running}
				<span class="font-mono">{status.container}</span> running
				{#if status.image}<span class="font-mono">{status.image}</span>{/if}
				{#if status.version}(dashboard <span
						class="font-mono"
						data-testid="host-panel-version-running">{status.version}</span
					>){/if}
				{#if status.serves?.length}, serving {status.serves.join(', ')}{/if}.
			{:else}
				<span class="font-mono">{status.container}</span> is not running.
			{/if}
		</p>
		{#if status.state === 'port-held'}
			{@const holder = status.port_holder}
			<p class="mt-2 text-warn" data-testid="host-panel-port-held">
				{#if holder}
					<code class="rounded bg-ground px-1 text-ink">docker-proxy</code> (PID {holder.pid}) holds
					port {holder.host_port}{#if forwardsTo(holder)}, forwarding to
						<code class="rounded bg-ground px-1 text-ink">{forwardsTo(holder)}</code>{/if}. Freeing
					it needs root, so it stays in a shell on the host: stop that docker-proxy and the orphan
					container's containerd-shim, the proxy with
					<code class="rounded bg-ground px-1 text-ink">sudo kill {holder.pid}</code>, or restart
					the Docker daemon.
				{:else}
					A process other than the dashboard's container holds the port;
					<code class="rounded bg-ground px-1 text-ink">sudo ss -ltnp</code> on the host finds it. Freeing
					it needs root, so it stays in a shell: stop that process, or restart the Docker daemon.
				{/if}
				Once the holder is gone, the host's watch starts the dashboard again on its own.
			</p>
		{/if}

		{#if reconnecting}
			<p class="mt-2 text-muted" role="status" data-testid="host-panel-reconnecting">
				Reconnecting…
			</p>
		{:else}
			{#if message}
				<p class="mt-2 text-good" role="status" data-testid="host-panel-message">{message}</p>
			{/if}
			{#if checkResult}
				<p class="mt-2" data-testid="host-panel-check-result">
					{checkText(checkResult)}
				</p>
			{/if}
			{#if failed}
				<p class="mt-2 text-warn" role="status" data-testid="host-panel-failed">{failed}</p>
				{#if gaveUp}{@render checkAgainButton()}{/if}
			{/if}
			{#if releases}
				{#if releases.length}
					<ul
						class="mt-2"
						aria-label="Published dashboard releases"
						data-testid="host-panel-versions"
					>
						{#each releases as r (r.version)}
							{@const marks = [
								r.running && 'running',
								r.latest && 'newest',
								r.configured && 'configured'
							].filter(Boolean)}
							<li class="flex items-center gap-2 py-0.5" data-testid="host-panel-version">
								<span class="font-mono">{r.version}</span>
								{#if marks.length}<span class="text-muted">{marks.join(', ')}</span>{/if}
								{#if r.unverifiable}
									<span class="text-warn" data-testid="host-panel-version-unverifiable"
										>not deployable: {r.reason ?? 'no digest list this flai can verify'}</span
									>
								{/if}
								{#if status.dashboard_enabled && !r.running && !r.unverifiable}
									<button
										type="button"
										class="ml-auto rounded border border-line px-2 py-0.5 disabled:opacity-60"
										onclick={() => (chosen = r)}
										disabled={!!busy}
										aria-label={`Deploy ${r.version}`}>Deploy</button
									>
								{/if}
							</li>
						{/each}
					</ul>
				{:else}
					<p class="mt-2 text-muted" data-testid="host-panel-versions-none">
						No published releases were found.
					</p>
				{/if}
			{/if}
			{#if chosen}
				<p class="mt-2 text-warn" role="alert" data-testid="host-panel-confirm-deploy">
					Deploy {status.container}
					{chosen.version}? It applies to this container, not the configuration. {LASTS} This page has
					no control to pin a release; on the host,
					<code class="rounded bg-ground px-1 text-ink">flai config set dashboard.tag</code> does.
					<button
						type="button"
						class="ml-1 rounded border border-warn px-2 py-0.5"
						onclick={() => chosen && act('upgrade', chosen.version)}
						data-testid="host-panel-confirm-deploy-yes">Deploy {chosen.version}</button
					>
					<button
						type="button"
						class="ml-1 rounded border border-line px-2 py-0.5 text-ink"
						onclick={() => (chosen = null)}>Cancel</button
					>
				</p>
			{/if}

			<p class="mt-3 flex flex-wrap gap-2">
				<button
					type="button"
					class="rounded border border-line px-2 py-1 disabled:opacity-60"
					onclick={() => act('check')}
					disabled={!!busy}
					data-testid="host-panel-check"
					>{busy === 'check' ? 'Checking…' : 'Check for updates'}</button
				>
				<button
					type="button"
					class="rounded border border-line px-2 py-1 disabled:opacity-60"
					onclick={() => act('versions')}
					disabled={!!busy}
					data-testid="host-panel-versions-list"
					>{busy === 'versions' ? 'Listing…' : 'Versions'}</button
				>
				{#if status.dashboard_enabled}
					<button
						type="button"
						class="rounded border border-line px-2 py-1 disabled:opacity-60"
						onclick={() => act('restart')}
						disabled={!!busy}
						data-testid="host-panel-restart"
						>{busy === 'restart' ? 'Restarting…' : 'Restart'}</button
					>
					<button
						type="button"
						class="rounded border border-line px-2 py-1 disabled:opacity-60"
						onclick={() => act('upgrade')}
						disabled={!!busy}
						data-testid="host-panel-upgrade">{busy === 'upgrade' ? 'Upgrading…' : 'Upgrade'}</button
					>
					<button
						type="button"
						class="rounded border border-warn px-2 py-1 text-warn disabled:opacity-60"
						onclick={() => act('stop')}
						disabled={!!busy}
						data-testid="host-panel-stop">{busy === 'stop' ? 'Stopping…' : 'Stop'}</button
					>
				{/if}
			</p>
			{#if !status.dashboard_enabled}
				<div class="mt-3" data-testid="host-panel-off">
					<HostActionNotice
						action="dashboard"
						what="Restart, upgrade, deploying a release, and stop from here are off."
						onturnedon={() => void load()}
					/>
				</div>
			{/if}
		{/if}
	{/if}
</div>

<HostCleanup />

<!-- Check again, offered while failed says a reconnect wait gave up. -->
{#snippet checkAgainButton()}
	<p class="mt-2">
		<button
			type="button"
			class="rounded border border-line px-2 py-1 disabled:opacity-60"
			onclick={checkAgain}
			disabled={checking}
			data-testid="host-panel-check-again">{checking ? 'Checking…' : 'Check again'}</button
		>
	</p>
{/snippet}
