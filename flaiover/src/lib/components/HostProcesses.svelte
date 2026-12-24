<script lang="ts">
	// The processes flai host keeps (S-0107): serve, and each project's MCP server as one group, with
	// the state and version of each, Start / Stop / Restart per row, and one Check for upgrade and
	// one Upgrade for flai itself. Everything but the check is under the host host action, and while
	// it is off HostActionNotice offers its Turn on, after which the page reads /api/host again. The
	// dashboard reaches the host through serve, so stopping or restarting serve, and an
	// upgrade (which has the host start its children again from the new binary), end the very
	// connection that asked: like the Dashboard area beside it, those treat a network error or a
	// timeout as the work going ahead and poll /api/host until it answers again. Serve stopped
	// cannot be started from here; the Stop confirmation says what brings it back. Versions (S-0298)
	// lists the published releases, a read, and installs a chosen one as Upgrade does, with its
	// version; one below a served project's flai.minimum is warned about, not refused (ADR-0117).
	// A release whose signature the host's flai cannot verify (S-0233) is marked not installable,
	// with flai's reason, and offered no Deploy: flai host upgrade would refuse it anyway.
	// Start at boot (S-0986, ADR-0390) shows whether the machine starts flai host, from the per-user
	// service as /api/host reports it (what flai host status reports), running host or not, and
	// switches it on or off, under the host host action too. Turning it off stops the service's
	// host, which may be the one serve, and so this page, reaches flai through: like a serve stop,
	// a lost connection counts as going ahead. A wait for the host that gives up, after a serve
	// restart, an upgrade, or turning start at boot off, says so with Check again, which reads
	// /api/host again and drops the message once it answers (S-1037).
	import { api } from '$lib/api';
	import { onMount } from 'svelte';
	import { localDate } from '$lib/localtime';
	import HostActionNotice from './HostActionNotice.svelte';

	type Child = {
		name: string;
		root?: string;
		state: string;
		pid?: number;
		version?: string;
		restarts: number;
		last_error?: string;
	};
	/** The service that starts flai host when the machine starts, as flai host status reports it. */
	type Autostart = {
		platform: string;
		manager?: string;
		supported: boolean;
		refused?: string;
		remains?: string;
		file?: string;
		installed: boolean;
		enabled: boolean;
		running: boolean;
		command?: string[];
		linger?: boolean;
		linger_refused?: string;
		error?: string;
	};
	type View = { host_enabled: boolean; autostart?: Autostart } & (
		| { running: true; pid: number; version: string; children: Child[] }
		| { running: false; reason: string }
	);
	type Process = 'serve' | 'mcp';
	type Action = 'start' | 'stop' | 'restart';
	type Check = { current?: string; latest?: string; up_to_date?: boolean };
	/** One published flai release as host.versions lists it, newest first. */
	type Release = {
		version: string;
		tag: string;
		published?: string;
		installed: boolean;
		latest: boolean;
		below_minimum?: { project: string; minimum: string }[];
		/** Set, with signature and reason, when the host's flai cannot verify the release. */
		unverifiable?: boolean;
		signature?: 'missing' | 'bad' | 'unknown-key';
		reason?: string;
	};

	let {
		disconnectTimeoutMs = 4000,
		reconnectPollMs = 1500,
		reconnectGiveUpMs = 90_000
	}: {
		disconnectTimeoutMs?: number;
		reconnectPollMs?: number;
		reconnectGiveUpMs?: number;
	} = $props();

	let view = $state<View | null>(null);
	let loadFailed = $state(false);
	let busy = $state<string | null>(null);
	let reconnecting = $state(false);
	let confirmStopServe = $state(false);
	let message = $state<string | null>(null);
	let failed = $state<string | null>(null);
	let checkResult = $state<Check | null>(null);
	let releases = $state<Release[] | null>(null);
	let chosen = $state<Release | null>(null);
	let autostartFailed = $state<string | null>(null);
	// Set while failed, or autostartFailed, says a wait for the host gave up: Check again is offered.
	let failedGaveUp = $state(false);
	let autostartGaveUp = $state(false);
	let checking = $state<'failed' | 'autostart' | null>(null);
	let lingerRefused = $state<string | null>(null);

	const children = $derived(view?.running ? view.children : []);
	const rows = $derived([
		{
			process: 'serve' as Process,
			label: 'serve',
			kids: children.filter((c) => c.name === 'serve')
		},
		{ process: 'mcp' as Process, label: 'MCP', kids: children.filter((c) => c.name === 'mcp') }
	]);

	// Whether /api/host answered; view holds what it said.
	async function load(): Promise<boolean> {
		try {
			const r = await api('/api/host');
			if (!r.ok) return false;
			view = await r.json();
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

	type Outcome =
		{ ok: true; body: Record<string, unknown> } | { ok: false; body: unknown } | 'gone';

	function post(body: Record<string, unknown>, mayEndConnection: boolean): Promise<Outcome> {
		// The dashboard outlives serve: when serve goes down mid-request, the route answers 502 "the
		// host flai went away before it answered", which for these writes is the work going ahead.
		const attempt = api('/api/host', { method: 'POST', body: JSON.stringify(body) })
			.then(async (r) =>
				mayEndConnection && r.status === 502
					? ('gone' as const)
					: ({ ok: r.ok, body: await r.json().catch(() => ({})) } as Outcome)
			)
			.catch(() => 'gone' as const);
		if (!mayEndConnection) return attempt;
		return Promise.race([attempt, sleep(disconnectTimeoutMs).then(() => 'gone' as const)]);
	}

	type Running = View & { running: true };

	// Polls /api/host until it answers in a way `accept` takes, since what is still answering right
	// after the request may be the old process, before it went down; null once it gives up.
	async function poll(accept: (v: View) => boolean): Promise<View | null> {
		reconnecting = true;
		try {
			const deadline = Date.now() + reconnectGiveUpMs;
			while (Date.now() < deadline) {
				await sleep(reconnectPollMs);
				if ((await load()) && view && accept(view)) return view;
			}
			return null;
		} finally {
			reconnecting = false;
		}
	}

	async function waitForReconnect(
		done: (v: Running) => string,
		accept: (v: Running) => boolean = () => true,
		gaveUp = 'The host did not answer again in time.'
	) {
		const v = await poll((v) => v.running && accept(v));
		if (v?.running) message = done(v);
		else {
			failed = gaveUp;
			failedGaveUp = true;
		}
	}

	// Check again, after a wait for the host gave up: reads /api/host again, and once it answers,
	// drops that message, so the page shows what the host now says.
	async function checkAgain(which: 'failed' | 'autostart') {
		if (checking) return;
		checking = which;
		try {
			if (!(await load())) return;
			if (which === 'failed') {
				failed = null;
				failedGaveUp = false;
			} else {
				autostartFailed = null;
				autostartGaveUp = false;
			}
		} finally {
			checking = null;
		}
	}

	function refusal(body: unknown): string {
		return (body as { error?: string })?.error ?? 'the action failed';
	}

	// Starts an action: what the last one left on the page is cleared.
	function begin(what: string) {
		busy = what;
		message = failed = autostartFailed = lingerRefused = null;
		failedGaveUp = autostartGaveUp = false;
		checkResult = null;
		releases = chosen = null;
	}

	async function act(process: Process, action: Action) {
		if (busy) return;
		if (process === 'serve' && action === 'stop' && !confirmStopServe) {
			confirmStopServe = true;
			return;
		}
		confirmStopServe = false;
		begin(`${process}:${action}`);
		const endsConnection = process === 'serve' && action !== 'start';
		const servePid = children.find((k) => k.name === 'serve')?.pid;
		try {
			const outcome = await post({ action, process }, endsConnection);
			if (outcome === 'gone' && action === 'stop') {
				// the host is still there, but this page has no way left to reach it
				view = { running: false, reason: 'serve stopped', host_enabled: !!view?.host_enabled };
				message = 'serve stopped. Start it again in a shell on the host: flai host start serve';
				return;
			}
			if (outcome === 'gone') {
				await waitForReconnect(
					() => 'serve restarted; reconnected.',
					(v) => !servePid || v.children.find((k) => k.name === 'serve')?.pid !== servePid
				);
				return;
			}
			if (!outcome.ok) {
				failed = refusal(outcome.body);
				return;
			}
			await load();
			message = `${process === 'mcp' ? 'MCP' : process}: ${action === 'stop' ? 'stopped' : action === 'start' ? 'started' : 'restarted'}.`;
		} finally {
			busy = null;
		}
	}

	// The two reads: check for a newer flai, and versions, the published releases.
	async function read(action: 'check' | 'versions') {
		if (busy) return;
		begin(action);
		try {
			const outcome = await post({ action }, false);
			if (outcome === 'gone') failed = 'The host did not answer.';
			else if (!outcome.ok) failed = refusal(outcome.body);
			else if (action === 'check') checkResult = outcome.body as Check;
			else releases = Array.isArray(outcome.body) ? (outcome.body as Release[]) : [];
		} finally {
			busy = null;
		}
	}

	// version, a published release chosen from Versions, is installed in place of the newest.
	async function upgrade(version?: string) {
		if (busy) return;
		begin('upgrade');
		const before = view?.running ? view.version : undefined;
		try {
			const outcome = await post(
				version === undefined ? { action: 'upgrade' } : { action: 'upgrade', version },
				true
			);
			if (outcome !== 'gone' && !outcome.ok) {
				failed = refusal(outcome.body);
				return;
			}
			// flai host upgrade answers {upgrade, restarting}: nothing installed, nothing restarts
			if (outcome !== 'gone' && outcome.body.restarting === false) {
				const up = (outcome.body.upgrade ?? {}) as Check;
				message = `flai ${up.current ?? before ?? ''} is already the latest.`;
				return;
			}
			await waitForReconnect(
				(v) =>
					version === undefined
						? `Upgraded flai ${before ?? ''} to ${v.version}; serve and MCP restarted.`
						: `Deployed flai ${v.version} over ${before ?? ''}; serve and MCP restarted.`,
				(v) => v.version !== before,
				`The host did not come back on ${version === undefined ? 'a newer flai' : `flai ${version}`} in time.`
			);
		} finally {
			busy = null;
		}
	}

	// Turns on or off the service that starts flai host when the machine starts. Turning it off
	// stops the service's host and so may end this connection: a network error or a timeout is
	// taken as going ahead, and the page polls until a host answers with the service removed, or
	// none answers at all.
	async function setAutostart(on: boolean) {
		if (busy) return;
		begin(on ? 'autostart:on' : 'autostart:off');
		try {
			const outcome = await post({ autostart: on }, !on);
			if (outcome === 'gone') {
				const v = await poll((v) => !v.running || v.autostart?.installed === false);
				if (!v) {
					autostartFailed = 'The host did not answer again in time.';
					autostartGaveUp = true;
				} else if (!v.running) {
					message =
						'Start at boot is off, and the host the service ran stopped with it. Start one in a shell on the host with flai host start.';
				}
				return;
			}
			if (!outcome.ok) {
				autostartFailed = refusal(outcome.body);
				return;
			}
			lingerRefused = (outcome.body.linger_refused as string | undefined) ?? null;
			await load();
		} finally {
			busy = null;
		}
	}

	function stateOf(kids: Child[]): string {
		if (!kids.length) return 'none';
		const states = [...new Set(kids.map((k) => k.state))];
		return states.length === 1 ? states[0] : states.join(', ');
	}

	function versionsOf(kids: Child[]): string {
		return [...new Set(kids.map((k) => k.version).filter(Boolean))].join(', ');
	}

	function projectName(root: string | undefined): string {
		return root?.split(/[\\/]/).filter(Boolean).pop() ?? '';
	}

	onMount(() => {
		void load();
	});
</script>

<div
	class="mt-4 max-w-3xl rounded border border-line bg-surface p-4 text-sm"
	data-testid="host-processes"
>
	<h2 class="font-semibold text-ink">
		flai host
		{#if view?.running}
			<span class="font-normal text-muted" data-testid="host-processes-host"
				>{view.version}, pid {view.pid}</span
			>
		{/if}
	</h2>

	{#if !view && !loadFailed}
		<p class="mt-2 text-muted">Loading…</p>
	{:else if reconnecting}
		<p class="mt-2 text-muted" role="status" data-testid="host-processes-reconnecting">
			Reconnecting…
		</p>
	{:else if !view || !view.running}
		<p class="mt-2 text-warn" data-testid="host-processes-none">
			{#if message}{message}{:else}
				No flai host is answering{view && !view.running ? ` (${view.reason})` : ''}. Start one in a
				shell on the host with
				<code class="rounded bg-ground px-1 text-ink">flai host start</code>.
			{/if}
		</p>
		{#if failed && failedGaveUp}
			<p class="mt-2 text-warn" role="status" data-testid="host-processes-failed">{failed}</p>
			{@render checkAgainButton('failed', 'host-processes-check-again')}
		{/if}
	{:else}
		<!-- Fixed layout (S-0113): Process and the actions keep set widths, and State, Version, and
		     Restarts split the rest equally, padded apart; the MCP project list wraps under Process. -->
		<table class="mt-2 w-full table-fixed text-left" data-testid="host-processes-table">
			<thead class="text-muted">
				<tr>
					<th class="w-28 py-1 pr-4 font-normal">Process</th>
					<th class="px-4 py-1 font-normal">State</th>
					<th class="px-4 py-1 font-normal">Version</th>
					<th class="px-4 py-1 font-normal">Restarts</th>
					{#if view.host_enabled}<th class="w-52 py-1 pl-4"></th>{/if}
				</tr>
			</thead>
			<tbody>
				{#each rows as row (row.process)}
					{@const state = stateOf(row.kids)}
					<tr class="border-t border-line align-top" data-testid={`host-processes-${row.process}`}>
						<td class="py-1 pr-4">
							<span class="font-mono">{row.label}</span>
							{#if row.process === 'mcp' && row.kids.length}
								<span
									class="block text-xs break-words text-muted"
									data-testid="host-processes-mcp-projects"
									>{row.kids.map((k) => projectName(k.root)).join(', ')}</span
								>
							{/if}
						</td>
						<td
							class="px-4 py-1"
							class:text-good={state === 'running'}
							class:text-warn={state !== 'running'}
							data-testid={`host-processes-${row.process}-state`}>{state}</td
						>
						<td class="px-4 py-1 font-mono" data-testid={`host-processes-${row.process}-version`}
							>{versionsOf(row.kids)}</td
						>
						<td class="px-4 py-1" data-testid={`host-processes-${row.process}-restarts`}
							>{row.kids.reduce((n, k) => n + k.restarts, 0)}</td
						>
						{#if view.host_enabled}
							<td class="py-1 pl-4 text-right whitespace-nowrap">
								{#each ['start', 'stop', 'restart'] as const as action (action)}
									<button
										type="button"
										class="ml-1 rounded border border-line px-2 py-0.5 capitalize disabled:opacity-60"
										class:border-warn={action === 'stop'}
										class:text-warn={action === 'stop'}
										onclick={() => act(row.process, action)}
										disabled={!!busy ||
											!row.kids.length ||
											(action === 'start' && row.kids.every((k) => k.state === 'running')) ||
											(action === 'stop' && row.kids.every((k) => k.state === 'stopped'))}
										data-testid={`host-processes-${row.process}-${action}`}
										>{busy === `${row.process}:${action}` ? `${action}…` : action}</button
									>
								{/each}
							</td>
						{/if}
					</tr>
					{#each row.kids.filter((k) => k.last_error) as k (k.root ?? k.name)}
						<tr>
							<td colspan="5" class="pb-1 text-xs text-warn"
								>{k.root ? projectName(k.root) + ': ' : ''}{k.last_error}</td
							>
						</tr>
					{/each}
				{/each}
			</tbody>
		</table>

		{#if confirmStopServe}
			<p class="mt-2 text-warn" role="alert" data-testid="host-processes-confirm-stop">
				This dashboard reaches the host through serve, so it cannot start serve again: only
				<code class="rounded bg-ground px-1 text-ink">flai host start serve</code> in a shell on the
				host does.
				<button
					type="button"
					class="ml-1 rounded border border-warn px-2 py-0.5"
					onclick={() => act('serve', 'stop')}
					data-testid="host-processes-confirm-stop-yes">Stop serve</button
				>
				<button
					type="button"
					class="ml-1 rounded border border-line px-2 py-0.5 text-ink"
					onclick={() => (confirmStopServe = false)}>Cancel</button
				>
			</p>
		{/if}
		{#if message}
			<p class="mt-2 text-good" role="status" data-testid="host-processes-message">{message}</p>
		{/if}
		{#if checkResult}
			<p class="mt-2" data-testid="host-processes-check-result">
				{checkResult.up_to_date
					? `flai ${checkResult.current ?? ''} is the latest.`
					: `flai ${checkResult.latest ?? ''} is available (running ${checkResult.current ?? ''}).`}
			</p>
		{/if}
		{#if failed}
			<p class="mt-2 text-warn" role="status" data-testid="host-processes-failed">{failed}</p>
			{#if failedGaveUp}{@render checkAgainButton('failed', 'host-processes-check-again')}{/if}
		{/if}
		{#if releases}
			{#if releases.length}
				<ul class="mt-2" aria-label="Published flai releases" data-testid="host-processes-versions">
					{#each releases as r (r.version)}
						{@const marks = [r.installed && 'installed', r.latest && 'newest'].filter(Boolean)}
						<li class="flex items-center gap-2 py-0.5" data-testid="host-processes-version">
							<span class="font-mono">{r.version}</span>
							{#if r.published}<span class="text-muted">{localDate(r.published)}</span>{/if}
							{#if marks.length}<span class="text-muted">{marks.join(', ')}</span>{/if}
							{#each r.below_minimum ?? [] as m (m.project)}
								<span class="text-warn">below {m.project}'s minimum {m.minimum}</span>
							{/each}
							{#if r.unverifiable}
								<span class="text-warn" data-testid="host-processes-version-unverifiable"
									>not installable: {r.reason ?? 'its signature cannot be verified'}</span
								>
							{/if}
							{#if view.host_enabled && !r.installed && !r.unverifiable}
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
				<p class="mt-2 text-muted" data-testid="host-processes-versions-none">
					No published releases were found.
				</p>
			{/if}
		{/if}
		{#if chosen}
			<p class="mt-2 text-warn" role="alert" data-testid="host-processes-confirm-deploy">
				Install flai {chosen.version} on the host? The host restarts serve and the MCP servers on it,
				as Upgrade does.
				{#each chosen.below_minimum ?? [] as m (m.project)}
					It is below {m.project}'s
					<code class="rounded bg-ground px-1 text-ink">flai.minimum</code>,
					{m.minimum}: flai serve leaves {m.project} unserved, and flai's commands refuse it, until flai
					is at least {m.minimum} again.
				{/each}
				<button
					type="button"
					class="ml-1 rounded border border-warn px-2 py-0.5"
					onclick={() => chosen && upgrade(chosen.version)}
					data-testid="host-processes-confirm-deploy-yes">Deploy {chosen.version}</button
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
				onclick={() => read('check')}
				disabled={!!busy}
				data-testid="host-processes-check"
				>{busy === 'check' ? 'Checking…' : 'Check for upgrade'}</button
			>
			<button
				type="button"
				class="rounded border border-line px-2 py-1 disabled:opacity-60"
				onclick={() => read('versions')}
				disabled={!!busy}
				data-testid="host-processes-versions-list"
				>{busy === 'versions' ? 'Listing…' : 'Versions'}</button
			>
			{#if view.host_enabled}
				<button
					type="button"
					class="rounded border border-line px-2 py-1 disabled:opacity-60"
					onclick={() => upgrade()}
					disabled={!!busy}
					data-testid="host-processes-upgrade"
					>{busy === 'upgrade' ? 'Upgrading…' : 'Upgrade'}</button
				>
			{/if}
		</p>
	{/if}

	{#if view?.autostart && !reconnecting}
		{@const a = view.autostart}
		<div class="mt-3 border-t border-line pt-2" data-testid="host-processes-autostart">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<p>
					<span class="text-muted">Start at boot:</span>
					{#if a.error}
						<span class="text-warn" data-testid="host-processes-autostart-state"
							>not read: {a.error}</span
						>
					{:else if !a.supported}
						<span class="text-warn" data-testid="host-processes-autostart-state"
							>not available here: {a.refused}{a.remains
								? `; what remains: ${a.remains}`
								: ''}</span
						>
					{:else if a.installed && a.enabled}
						<span class="text-good" data-testid="host-processes-autostart-state">on</span>
					{:else if a.installed}
						<span class="text-warn" data-testid="host-processes-autostart-state"
							>installed but not enabled</span
						>
					{:else}
						<span data-testid="host-processes-autostart-state">off</span>
					{/if}
				</p>
				{#if view.host_enabled && a.supported}
					<label class="flex items-center gap-1 text-ink">
						<input
							type="checkbox"
							role="switch"
							checked={a.installed && a.enabled}
							disabled={!!busy}
							aria-label="Start flai host when the machine starts"
							data-testid="host-processes-autostart-switch"
							onchange={(e) => {
								const box = e.currentTarget;
								void setAutostart(box.checked).then(() => {
									box.checked = !!(view?.autostart?.installed && view.autostart.enabled);
								});
							}}
						/>
						{busy === 'autostart:on'
							? 'Turning on…'
							: busy === 'autostart:off'
								? 'Turning off…'
								: 'Start at boot'}
					</label>
				{/if}
			</div>
			{#if a.supported && !a.error && a.installed && a.linger === false && !lingerRefused}
				<p class="mt-1 text-warn" data-testid="host-processes-autostart-linger">
					It starts at your first login, not at boot.
				</p>
			{/if}
			{#if lingerRefused}
				<p class="mt-1 text-warn" data-testid="host-processes-autostart-linger-refused">
					Linger was refused, so it starts at your first login, not at boot: {lingerRefused}
				</p>
			{/if}
			{#if autostartFailed}
				<p class="mt-1 text-warn" role="status" data-testid="host-processes-autostart-failed">
					{autostartFailed}
				</p>
				{#if autostartGaveUp}
					{@render checkAgainButton('autostart', 'host-processes-autostart-check-again')}
				{/if}
			{/if}
		</div>
	{/if}

	{#if view && !view.host_enabled && !reconnecting && (view.running || view.autostart)}
		<div class="mt-2" data-testid="host-processes-off">
			<HostActionNotice
				action="host"
				what={view.running
					? 'Start, stop, restart, upgrade, deploying a release, and turning start at boot on or off from here are off.'
					: 'Turning start at boot on or off from here is off.'}
				onturnedon={() => void load()}
			/>
		</div>
	{/if}
</div>

<!-- Check again, offered while a message says a wait for the host gave up. -->
{#snippet checkAgainButton(which: 'failed' | 'autostart', testid: string)}
	<p class="mt-2">
		<button
			type="button"
			class="rounded border border-line px-2 py-1 disabled:opacity-60"
			onclick={() => checkAgain(which)}
			disabled={checking !== null}
			data-testid={testid}>{checking === which ? 'Checking…' : 'Check again'}</button
		>
	</p>
{/snippet}
