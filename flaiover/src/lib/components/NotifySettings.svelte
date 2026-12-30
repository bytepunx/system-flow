<script lang="ts">
	// The host's reminder channel (S-1041), where flai serve sends a reminder of a thread awaiting
	// the operator: a webhook, a shell command, or both, set here through settings.notify in place of
	// flai serve notify set in a shell. Either value may hold a secret, so the section shows only
	// whether each is set, the webhook's scheme and host and the command's program, as settings.get
	// gives them, and its fields start empty every time. Save sends only the fields typed; Clear, once
	// confirmed, removes the channel. It is kept for every project, so it is read-only until settings
	// is on everywhere, and Refusal says that settings is turned on only in a shell, with no command
	// (S-1036). A refusal for a host action is drawn by Refusal, with the actions that resolve it; any
	// other is said in its words. A flai that sends no host.notify, or answers the write 501, is too
	// old: UpgradeNotice takes the form's place. What flai answers or refuses is drawn by LogText, each
	// ID in it a link that opens in a new tab, so that what was typed stays (S-1084).
	import { api } from '$lib/api';
	import type { RunEnd } from '$lib/actions';
	import { needOf, type FlaiNeed } from '$lib/flaineed';
	import { refusalOf, type Refusal as HostRefusal } from '$lib/refusal';
	import {
		allowed,
		commandText,
		NOTIFY_CLEAR,
		notifySet,
		ofHostAction,
		webhookText,
		type NotifyRequest,
		type SettingsView
	} from '$lib/settings';
	import LogText from './LogText.svelte';
	import Refusal from './Refusal.svelte';
	import UpgradeNotice from './UpgradeNotice.svelte';

	let {
		view,
		onsaved
	}: {
		/** What settings.get answered, its host present. */
		view: SettingsView;
		/** Called after a change flai took, so that the page reads the settings again. */
		onsaved?: () => void;
	} = $props();

	/** What the page asks for that a flai without settings.notify cannot do. */
	const NEED: FlaiNeed = { what: 'set the reminder channel', method: 'settings.notify' };

	const allow = $derived(allowed(view, 'notify'));
	const shown = $derived(view.host?.notify);

	let url = $state('');
	let command = $state('');
	let busy = $state(false);
	let confirming = $state(false);
	/** What the last change said: flai's answer, or its refusal, for Refusal when for a host action. */
	let said = $state<{ ok: boolean; text: string; refusal?: HostRefusal } | null>(null);
	/** Set when the write answered 501: the flai on the host lacks settings.notify. */
	let tooOld = $state<FlaiNeed | null>(null);

	const need = $derived(tooOld ?? (shown ? null : NEED));
	const typed = $derived(notifySet(url, command));

	async function send(req: NotifyRequest, done: string): Promise<boolean> {
		busy = true;
		try {
			const r = await api('/api/settings', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(req)
			});
			const body = await r.json().catch(() => ({}));
			if (r.status === 501) {
				tooOld = needOf(body) ?? NEED;
				said = null;
				return false;
			}
			if (!r.ok) {
				const text = typeof body.error === 'string' ? body.error : r.statusText;
				said = { ok: false, text, refusal: ofHostAction(refusalOf({ ...body, error: text })) };
				return false;
			}
			said = { ok: true, text: done };
			onsaved?.();
			return true;
		} catch (e) {
			said = { ok: false, text: e instanceof Error ? e.message : String(e) };
			return false;
		} finally {
			busy = false;
		}
	}

	async function save() {
		if (!typed) return;
		const parts: string[] = [];
		if ('url' in typed) parts.push('the webhook');
		if ('command' in typed) parts.push('the command');
		const what = parts.join(' and ');
		// the values may hold a secret: the fields are emptied once flai has them
		if (await send(typed, `Saved ${what}.`)) {
			url = '';
			command = '';
		}
	}

	async function clear() {
		confirming = false;
		await send(NOTIFY_CLEAR, 'Cleared: flai serve now only logs a reminder.');
	}

	/** A refusal's action ended: once it passes, as a Turn on does, the settings are read again. */
	function ended(_action: unknown, end: RunEnd) {
		if (end.state !== 'passed') return;
		said = null;
		onsaved?.();
	}
</script>

<h2 class="mb-2 font-medium">Reminders, on this host</h2>
<p class="text-xs text-muted">
	Where flai serve sends a reminder of a thread awaiting you, for every project it serves: a
	webhook, a shell command, or both.
</p>
{#if need}
	<div class="mt-2" data-testid="notify-upgrade">
		<UpgradeNotice {need} />
	</div>
{:else if shown}
	<dl class="mt-2 grid grid-cols-[auto_1fr] gap-x-3 gap-y-1" data-testid="notify-channel">
		<dt class="text-muted">Webhook</dt>
		<dd data-testid="notify-webhook">{webhookText(shown)}</dd>
		<dt class="text-muted">Command</dt>
		<dd data-testid="notify-command">{commandText(shown)}</dd>
	</dl>
	{#if !shown.url_set && !shown.command_set}
		<p class="mt-1 text-xs text-muted" data-testid="notify-none">
			With neither set, flai serve only logs a reminder.
		</p>
	{/if}
	<p class="mt-1 text-xs text-muted">
		The webhook and the command are not shown, since either may hold a secret.
	</p>
	{#if !allow.ok}
		<div class="mt-2 text-xs text-muted" data-testid="gate">
			<p>
				Read-only here: changing it from the dashboard needs the settings host action on for every
				project.
			</p>
			<Refusal refusal={allow.refusal} />
		</div>
	{:else}
		<div class="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2">
			<label class="block">
				<span class="mb-1 block text-xs text-muted">webhook URL, http or https</span>
				<input
					class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
					type="url"
					autocomplete="off"
					bind:value={url}
					placeholder="https://ntfy.sh/your-topic"
					data-testid="notify-url"
				/>
			</label>
			<label class="block">
				<span class="mb-1 block text-xs text-muted">shell command, on one line</span>
				<input
					class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
					autocomplete="off"
					bind:value={command}
					placeholder="curl -d @- https://example.com/hook"
					data-testid="notify-command-field"
				/>
			</label>
		</div>
		<p class="mt-1 text-xs text-muted">
			The command runs through sh -c, with the reminder's JSON on its standard input. A field left
			empty is left as the host has it.
		</p>
		{#if confirming}
			<div class="mt-2 text-xs" data-testid="notify-confirm-clear">
				<p>Clear the reminder channel? flai serve will only log a reminder until one is set.</p>
				<div class="mt-1 flex gap-2">
					<button
						class="rounded border border-danger px-2 text-danger disabled:opacity-50"
						disabled={busy}
						data-testid="notify-confirm-clear-yes"
						onclick={clear}>Clear</button
					>
					<button
						class="rounded border border-line-strong px-2"
						data-testid="notify-confirm-clear-no"
						onclick={() => (confirming = false)}>Keep it</button
					>
				</div>
			</div>
		{:else}
			<div class="mt-2 flex gap-2">
				<button
					class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
					disabled={busy || !typed}
					data-testid="notify-save"
					onclick={save}>Save</button
				>
				<button
					class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
					disabled={busy || (!shown.url_set && !shown.command_set)}
					data-testid="notify-clear"
					onclick={() => (confirming = true)}>Clear</button
				>
			</div>
		{/if}
	{/if}
{/if}
{#if said?.refusal}
	<div class="mt-1" data-testid="said-notify">
		<Refusal refusal={said.refusal} settings={view.here} onEnded={ended} />
	</div>
{:else if said}
	<p
		class="mt-1 text-xs {said.ok ? 'text-good' : 'text-danger'}"
		role={said.ok ? 'status' : 'alert'}
		data-testid="said-notify"
	>
		<LogText text={said.text} newTab />
	</p>
{/if}
