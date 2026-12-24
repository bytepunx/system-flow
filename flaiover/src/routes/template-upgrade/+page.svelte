<script lang="ts">
	// /template-upgrade: the project's template upgrade (S-1020, ADR-0398 §1, §5, §7, §8), flai's
	// upgrade.status through GET /api/upgrade. It says the template version the project is at and
	// the newest, or why the newest cannot be told. With no session open, Start template upgrade
	// posts start, disabled while the project is at the newest. With one open, the session's files
	// are in UpgradeRail beside the file in view, UpgradeFile, read from GET /api/upgrade/file on
	// choosing it, the first pending file chosen on arrival. Accept approves the file in view as it
	// is on disk, Accept all every pending file, Finish lands the session on main once every file is
	// approved and names its merge commit, and Abandon ends it after a confirmation. While a write
	// runs its button says so and every other is disabled. Each block of the file in view takes its
	// actions through POST /api/upgrade/block (S-1022), whose answer is the file and the status after
	// it; while a block's write runs the page's buttons are disabled, and while a page write runs the
	// blocks' are. flai's refusals are shown word for word, a block's in the block; a 403 says the
	// template-upgrade host action is off and draws flai's refusal with Refusal, its Turn on reading
	// the status again once it passes (S-1036), and a 501 draws UpgradeNotice (S-1038). Whether the action is on comes with the status, so the blocks' writes are disabled
	// before one is tried. The page follows flai serve's upgrade notices: each reads the status again, and
	// the file in view again when the notice names it or names no file, as a said notice of a block's
	// conversation does. A reconnection, which the events stream tells as a change of the project,
	// reads both again.
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';
	import type { RunEnd } from '$lib/actions';
	import { api } from '$lib/api';
	import { listen } from '$lib/events';
	import { needOf, type FlaiNeed } from '$lib/flaineed';
	import LogText from '$lib/components/LogText.svelte';
	import Refusal from '$lib/components/Refusal.svelte';
	import UpgradeNotice from '$lib/components/UpgradeNotice.svelte';
	import UpgradeFile from '$lib/components/UpgradeFile.svelte';
	import UpgradeRail from '$lib/components/UpgradeRail.svelte';
	import {
		allApproved,
		approvalCounts,
		type BlockAction,
		type UpgradeBlock,
		type UpgradeBlockDone,
		type UpgradeDone,
		type UpgradeFile as UpgradeFileView,
		type UpgradeFinished,
		type UpgradeStatus,
		type UpgradeView
	} from '$lib/upgrade';
	import { refusalOf, type Refusal as HostRefusal } from '$lib/refusal';

	/** A write the page asks for, by the button that asks for it. */
	type Write = 'start' | 'accept' | 'accept-all' | 'finish' | 'abandon';
	/** A write under way: one of the page's, or a block's, which the block itself says it runs. */
	type Busy = Write | 'block';

	const BUSY: Record<Write, string> = {
		start: 'Starting…',
		accept: 'Accepting…',
		'accept-all': 'Accepting all…',
		finish: 'Finishing…',
		abandon: 'Abandoning…'
	};

	let data = $state<UpgradeStatus | null>(null);
	let error = $state<string | null>(null);
	// The host's flai answered 501: what it cannot do yet.
	let tooOld = $state<FlaiNeed | null>(null);
	const CANNOT: FlaiNeed = { what: 'run a template upgrade' };
	// A write was refused with 403: flai's refusal, with the actions that resolve it.
	let refused = $state<HostRefusal | null>(null);
	// flai's refusal or error for the last write but a 403, word for word.
	let actionError = $state<string | null>(null);
	// The write under way, whose button says so while every other is disabled.
	let busy = $state<Busy | null>(null);
	// Whether the template-upgrade host action is on, as the status read last said, or a write found.
	let hostOn = $state(true);
	// Whether the operator is asked to confirm Abandon.
	let confirming = $state(false);
	// What the last Finish or Abandon came to, kept once the session is gone.
	let finished = $state<UpgradeFinished | null>(null);
	let abandoned = $state<string | null>(null);

	// The file in view: its path, chosen in the rail, and what upgrade.file answered for it.
	let selected = $state<string | undefined>(undefined);
	let file = $state<UpgradeFileView | null>(null);
	let fileError = $state<string | null>(null);

	// Each read's number, so that an answer to an older read never replaces a newer one's.
	let statusRead = 0;
	let fileRead = 0;

	const session = $derived(data?.session ?? null);
	const counts = $derived(approvalCounts(session?.files ?? []));
	const current = $derived(session?.files.find((f) => f.path === selected) ?? null);
	const upToDate = $derived(!!data?.newest && data.newest === data.at);
	const newestText = $derived(
		!data
			? ''
			: data.newest
				? `template ${data.newest}${upToDate ? ', which the project is at' : ''}`
				: `cannot be told${data.newest_why ? `: ${data.newest_why}` : ''}`
	);
	const features = resolve('/settings/[page]', { page: 'features' });
	const json = { 'content-type': 'application/json' };

	const errorText = (e: unknown) => (e instanceof Error ? e.message : String(e));
	const short = (commit: string) => commit.slice(0, 7);
	const subject = (message: string) => message.split('\n')[0];
	// A button's words: what it does, or what it is doing while its write runs.
	const label = (which: Write, idle: string) => (busy === which ? BUSY[which] : idle);

	/** Reads the status; a failed read keeps what was last shown. */
	async function loadStatus() {
		const n = ++statusRead;
		try {
			const r = await api('/api/upgrade');
			const body = await r.json().catch(() => ({}));
			if (n !== statusRead) return;
			if (r.status === 501) {
				tooOld = needOf(body) ?? CANNOT;
				return;
			}
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			tooOld = error = null;
			hostOn = (body as UpgradeView).enabled !== false;
			take(body as UpgradeStatus);
		} catch (e) {
			if (n === statusRead) error = `Could not read the template upgrade: ${errorText(e)}`;
		}
	}

	/**
	 * Shows a status: with a session, the file in view stays in view while the session holds it, else
	 * the first pending file, else the first, is chosen and read; with none, no file is in view.
	 */
	function take(status: UpgradeStatus) {
		statusRead++;
		data = status;
		const files = status.session?.files ?? [];
		if (selected && files.some((f) => f.path === selected)) return;
		const next = (files.find((f) => f.status === 'pending') ?? files[0])?.path;
		if (next) choose(next);
		else {
			fileRead++;
			selected = undefined;
			file = fileError = null;
		}
	}

	/** Puts a file in view and reads it. */
	function choose(path: string) {
		if (path !== selected) file = null;
		selected = path;
		void loadFile(path);
	}

	/** Reads the file in view; a failed read says why in its place. */
	async function loadFile(path: string) {
		const n = ++fileRead;
		try {
			const r = await api(`/api/upgrade/file?path=${encodeURIComponent(path)}`);
			const body = await r.json().catch(() => ({}));
			if (n !== fileRead) return;
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			file = body as UpgradeFileView;
			fileError = null;
		} catch (e) {
			if (n === fileRead) fileError = `Could not read ${path}: ${errorText(e)}`;
		}
	}

	/** Posts a write, takes the status it answers, and answers what flai did, or null if refused. */
	async function write(which: Write, body: Record<string, unknown>): Promise<UpgradeDone | null> {
		busy = which;
		actionError = null;
		try {
			const r = await api('/api/upgrade', {
				method: 'POST',
				headers: json,
				body: JSON.stringify(body)
			});
			const got = await r.json().catch(() => ({}));
			if (r.ok) {
				refused = null;
				hostOn = true;
				const done = got as UpgradeDone;
				take(done.status);
				return done;
			}
			if (r.status === 501) {
				tooOld = needOf(got) ?? CANNOT;
				return null;
			}
			if (r.status === 403) {
				refused = refusalOf(got, r.statusText);
				hostOn = false;
				return null;
			}
			actionError = got.error ?? r.statusText;
		} catch (e) {
			actionError = errorText(e);
		} finally {
			busy = null;
		}
		return null;
	}

	/**
	 * Asks upgrade.block for an action on a block of a file, say with its text. Its answer's file and
	 * status are shown unless a newer read of either began meanwhile. A 403 shows the host action off
	 * and resolves, the block then saying so; another refusal rejects with flai's words, which the
	 * block shows.
	 */
	async function blockAction(
		path: string,
		block: UpgradeBlock,
		action: BlockAction,
		text?: string
	) {
		const [sn, fn] = [statusRead, fileRead];
		busy = 'block';
		try {
			const body = { path, block: block.id, action, ...(text === undefined ? {} : { text }) };
			const r = await api('/api/upgrade/block', {
				method: 'POST',
				headers: json,
				body: JSON.stringify(body)
			});
			const got = await r.json().catch(() => ({}));
			if (r.ok) {
				const done = got as UpgradeBlockDone;
				refused = null;
				hostOn = true;
				if (fn === fileRead && selected === path) {
					fileRead++;
					file = done.file;
					fileError = null;
				}
				if (sn === statusRead) take(done.status);
				return;
			}
			if (r.status === 501) {
				tooOld = needOf(got) ?? CANNOT;
				return;
			}
			if (r.status === 403) {
				refused = refusalOf(got, r.statusText);
				hostOn = false;
				return;
			}
			throw new Error(got.error ?? r.statusText);
		} finally {
			busy = null;
		}
	}

	/** A refusal's action ended: once it passes, as a Turn on does, the status is read again. */
	function turnedOn(_action: unknown, end: RunEnd) {
		if (end.state !== 'passed') return;
		refused = null;
		hostOn = true;
		void loadStatus();
	}

	async function start() {
		finished = null;
		abandoned = null;
		await write('start', { action: 'start' });
	}

	async function accept(path: string) {
		if (await write('accept', { action: 'approve', paths: [path] })) await loadFile(path);
	}

	async function acceptAll() {
		if ((await write('accept-all', { action: 'approve', all: true })) && selected)
			await loadFile(selected);
	}

	async function finish() {
		const done = await write('finish', { action: 'finish' });
		if (done?.action === 'finish') finished = done.data;
	}

	async function abandon() {
		confirming = false;
		const done = await write('abandon', { action: 'abandon' });
		if (done?.action === 'abandon') abandoned = done.data.to;
	}

	onMount(() => {
		void loadStatus();
		return listen({
			// the session started, a file was written, approved, or had a block decided, or it ended
			upgrade: (notice: { path?: string }) => {
				void loadStatus();
				if (selected && (!notice.path || notice.path === selected)) void loadFile(selected);
			},
			// a reconnection, which may have missed notices
			change: (_path, kind) => {
				if (kind !== 'project') return;
				void loadStatus();
				if (selected) void loadFile(selected);
			}
		});
	});
</script>

<svelte:head><title>Template upgrade · flaiover</title></svelte:head>

<h1 class="text-2xl font-semibold">Template upgrade</h1>
<p class="mt-1 text-sm text-muted">
	A newer template applied on a branch of its own, with the project's changes layered over it: each
	file is approved as it is on disk, and once every file is, Finish lands the upgrade on main in one
	merge commit.
</p>

{#if error}
	<p class="mt-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger" role="alert">
		<LogText text={error} />
	</p>
{/if}
{#if tooOld}
	<div class="mt-4" data-testid="upgrade-too-old">
		<UpgradeNotice need={tooOld} />
	</div>
{:else if data === null}
	{#if !error}
		<p class="mt-4 text-sm text-muted">Loading…</p>
	{/if}
{:else}
	<dl class="mt-4 space-y-1 text-sm" data-testid="upgrade-versions">
		<div class="flex flex-wrap gap-2">
			<dt class="text-muted">At</dt>
			<dd data-testid="upgrade-at">template {data.at}</dd>
		</div>
		<div class="flex flex-wrap gap-2">
			<dt class="text-muted">Newest</dt>
			<dd data-testid="upgrade-newest"><LogText text={newestText} /></dd>
		</div>
	</dl>

	{#if refused}
		<div
			class="mt-4 rounded border border-warn bg-warn-soft p-3 text-sm text-warn"
			role="status"
			data-testid="upgrade-off"
		>
			<p>
				The <code>{refused.action || 'template-upgrade'}</code> host action is off, so the dashboard
				cannot start, approve, finish, or abandon a template upgrade, nor settle or discuss its
				blocks. Turn it on on the
				<a class="underline" href={features} data-testid="upgrade-features">Features</a> page.
			</p>
			<div class="mt-2" data-testid="upgrade-refusal">
				<Refusal refusal={refused} onEnded={turnedOn} />
			</div>
		</div>
	{/if}
	{#if actionError}
		<p
			class="mt-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
			role="alert"
			data-testid="upgrade-error"
		>
			<LogText text={actionError} />
		</p>
	{/if}
	{#if finished}
		<p
			class="mt-4 rounded border border-good bg-good-soft p-3 text-sm text-good-strong"
			role="status"
			data-testid="upgrade-finished"
		>
			The template upgrade to <code>{finished.session.to}</code> landed on main in
			<code>{short(finished.commit)}</code>, {subject(finished.message)}.
		</p>
	{/if}
	{#if abandoned}
		<p
			class="mt-4 rounded border border-line p-3 text-sm"
			role="status"
			data-testid="upgrade-abandoned"
		>
			The template upgrade to <code>{abandoned}</code> was abandoned; main is as it was.
		</p>
	{/if}

	{#if session}
		{@const s = session.session}
		{@const done = allApproved(session)}
		<div class="mt-4 flex flex-wrap items-center gap-2 text-sm" data-testid="upgrade-session">
			<p class="mr-auto">
				Upgrading from <code>{s.from}</code> to <code>{s.to}</code> on <code>{s.branch}</code>,
				started by {s.started_by}.
			</p>
			<button
				type="button"
				class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
				disabled={!!busy || counts.pending === 0}
				onclick={acceptAll}
				data-testid="upgrade-accept-all">{label('accept-all', 'Accept all')}</button
			>
			<button
				type="button"
				class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
				disabled={!!busy || !done}
				title={done ? undefined : 'Every file must be approved first'}
				onclick={finish}
				data-testid="upgrade-finish">{label('finish', 'Finish')}</button
			>
			<button
				type="button"
				class="rounded border border-danger px-3 py-1 text-danger disabled:opacity-50"
				disabled={!!busy || confirming}
				onclick={() => (confirming = true)}
				data-testid="upgrade-abandon">{label('abandon', 'Abandon')}</button
			>
		</div>
		{#if !s.base_rendered && s.base_reason}
			<p class="mt-2 text-xs text-muted" data-testid="upgrade-no-base">
				No merge base: <LogText text={s.base_reason} />
			</p>
		{/if}

		<div class="mt-4 flex flex-col gap-4 md:flex-row">
			<div class="md:w-72 md:shrink-0">
				<UpgradeRail files={session.files} {selected} onselect={choose} />
			</div>
			<div class="min-w-0 flex-1">
				{#if fileError}
					<p
						class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
						role="alert"
						data-testid="upgrade-file-error"
					>
						<LogText text={fileError} />
					</p>
				{:else if file}
					{@const shown = file}
					<UpgradeFile
						file={shown}
						onblock={(b, action, text) => blockAction(shown.path, b, action, text)}
						hostActionOn={hostOn}
						busy={!!busy}
					>
						{#snippet actions()}
							<button
								type="button"
								class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
								disabled={!!busy || (current ?? shown).status === 'approved'}
								onclick={() => accept(shown.path)}
								data-testid="upgrade-accept">{label('accept', 'Accept')}</button
							>
						{/snippet}
					</UpgradeFile>
				{:else if selected}
					<p class="text-sm text-muted">Reading {selected}…</p>
				{/if}
			</div>
		</div>
	{:else}
		<div class="mt-4">
			<button
				type="button"
				class="rounded bg-primary px-3 py-1 text-sm text-on-primary disabled:opacity-50"
				disabled={!!busy || upToDate}
				title={upToDate ? 'The project is at the newest template' : undefined}
				onclick={start}
				data-testid="upgrade-start">{label('start', 'Start template upgrade')}</button
			>
		</div>
	{/if}
{/if}

{#if confirming}
	<div
		class="fixed inset-0 z-50 flex items-start justify-center bg-ink/40 p-4 pt-24"
		role="presentation"
		onclick={(e) => {
			if (e.target === e.currentTarget) confirming = false;
		}}
	>
		<div
			class="w-full max-w-lg rounded-lg border border-line bg-surface p-5 text-sm shadow-lg"
			role="dialog"
			aria-modal="true"
			aria-labelledby="upgrade-abandon-title"
			tabindex="-1"
			data-testid="upgrade-abandon-confirm"
			onkeydown={(e) => {
				if (e.key === 'Escape') {
					e.preventDefault();
					confirming = false;
				}
			}}
		>
			<h2 id="upgrade-abandon-title" class="text-base font-semibold">
				Abandon the template upgrade{session ? ` to ${session.session.to}` : ''}?
			</h2>
			<p class="mt-3 rounded border border-warn bg-warn-soft p-2" role="note">
				flai stops the merger, removes the upgrade's branch and worktree, and forgets every approval
				and block decision. Main is as it was; nothing of the upgrade can be taken back.
			</p>
			<div class="mt-4 flex justify-end gap-2">
				<button
					type="button"
					class="rounded border border-line-strong px-3 py-1"
					onclick={() => (confirming = false)}
					data-testid="upgrade-abandon-keep">Keep it</button
				>
				<button
					type="button"
					class="rounded bg-danger px-3 py-1 text-on-primary"
					onclick={abandon}
					data-testid="upgrade-abandon-yes">Abandon it</button
				>
			</div>
		</div>
	</div>
{/if}
