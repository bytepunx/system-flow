<script lang="ts">
	// The assistant's settings on its own page (S-0956): the one key flai manifest set holds for it
	// alone, assistant.agent.enabled, turned on or off here through settings.manifest as the Agents
	// settings page turns an agent on or off, true removing the key (ADR-0372 § 4), and turning on the
	// assistant host action first when that is off (S-0963), so that the switch shows whether the
	// assistant takes turns, its block and the host action both on; and its harness
	// and model, read-only, as the Agents settings page shows them, with a link to its tile there,
	// which sets them. Below them is a switch for each of the assistant's permissions (S-0970), off
	// until the operator turns it on, with what it lets the assistant do and what can go wrong; a
	// flai before S-0970 lists none, and no heading shows. A refusal is said beside the switch, which
	// goes back to what the manifest holds; one for a host action is drawn by Refusal, with the
	// actions that resolve it, its Turn on reading the settings again once it passes. While the
	// settings host action is off every switch is disabled and the page says so, and Refusal that it
	// is turned on only in a shell, with no command (S-1036). What flai answers or refuses is drawn by
	// LogText, each ID in it a link that opens in a new tab (S-1084).
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import { permissionLabel } from '$lib/assistant';
	import { agentTiles, enablementRequests, harnessText, modelText } from '$lib/agents';
	import type { RunEnd } from '$lib/actions';
	import { refusalOf, type Refusal as HostRefusal } from '$lib/refusal';
	import {
		allowed,
		ofHostAction,
		type Refusal as FieldRefusal,
		type SettingsView,
		type StrategicSetting
	} from '$lib/settings';
	import LogText from './LogText.svelte';
	import Refusal from './Refusal.svelte';

	let {
		view,
		onsaved
	}: {
		/** What settings.get answered. */
		view: SettingsView;
		/** Called after a change flai took, so that the page reads the settings again. */
		onsaved?: () => void;
	} = $props();

	/** The assistant's tile on the Agents settings page, which every project has. */
	const tiles = $derived(agentTiles(view.host));
	const tile = $derived(tiles.find((t) => t.name === 'assistant'));
	/** What flai says the enabled key does, when it lists it. */
	const meaning = $derived(
		view.host?.strategic?.settings.find((s) => s.key === tile?.enabledKey)?.meaning ??
			'Whether the assistant is on: off, it takes no turns and keeps its settings for turning it on again; on, its default, writes nothing.'
	);
	const gate = $derived(allowed(view, 'manifest'));

	/** Where the assistant's permissions are in the manifest, each key its name after this. */
	const PERMISSIONS = 'roles.assistant.permissions.';
	const permissions = $derived(
		(view.host?.strategic?.settings ?? []).filter((s) => s.key.startsWith(PERMISSIONS))
	);

	/** The switch last turned, by its key, and to what, until the settings are read again. */
	let chosen = $state<{ key: string; to: boolean } | null>(null);
	/** What flai answered it with, shown beside that switch, its refusal for a host action whole. */
	let said = $state<{ key: string; ok: boolean; text: string; refusal?: HostRefusal } | null>(null);
	let busy = $state(false);
	$effect(() => {
		void view;
		chosen = null;
	});
	const ENABLED = 'enabled';
	const at = (key: string, read: boolean) => (chosen?.key === key ? chosen.to : read);

	function enable(to: boolean) {
		if (tile) void turn(ENABLED, to, enablementRequests(tile, to, tiles));
	}
	function permit(s: StrategicSetting, to: boolean) {
		void turn(s.key, to, [{ kind: 'manifest', set: { [s.key]: to } }]);
	}

	/** Turns a switch on or off: each request in order, stopping at the first flai refuses. */
	async function turn(key: string, to: boolean, requests: readonly object[]) {
		chosen = { key, to };
		busy = true;
		said = null;
		let wrote = false;
		try {
			let commit = '';
			for (const req of requests) {
				const r = await api('/api/settings', {
					method: 'POST',
					headers: { 'content-type': 'application/json' },
					body: JSON.stringify(req)
				});
				const body: Record<string, unknown> = await r.json().catch(() => ({}));
				if (!r.ok) {
					const refused = Array.isArray(body.refused) ? (body.refused as FieldRefusal[]) : [];
					const why = refused.length
						? refused.map((x) => x.reason).join('; ')
						: typeof body.error === 'string'
							? body.error
							: r.statusText;
					chosen = null;
					const text = `Not saved: ${why}`;
					said = {
						key,
						ok: false,
						text,
						refusal: ofHostAction(refusalOf({ ...body, error: text }))
					};
					return;
				}
				wrote = true;
				if (typeof body.commit === 'string') commit = body.commit;
			}
			const done = to ? 'Turned on' : 'Turned off';
			said = { key, ok: true, text: commit ? `${done}, saved in ${commit.slice(0, 7)}` : done };
		} catch (e) {
			chosen = null;
			said = { key, ok: false, text: e instanceof Error ? e.message : String(e) };
		} finally {
			busy = false;
			if (wrote) onsaved?.();
		}
	}

	/** A refusal's action ended: once it passes, as a Turn on does, the settings are read again. */
	function turnedOn(_action: unknown, end: RunEnd) {
		if (end.state !== 'passed') return;
		said = null;
		onsaved?.();
	}
</script>

{#snippet answered(key: string, testid: string)}
	{#if said?.key === key && said.refusal}
		<div class="mt-1" data-testid={testid}>
			<Refusal refusal={said.refusal} settings={view.here} onEnded={turnedOn} />
		</div>
	{:else if said?.key === key}
		<p
			class="mt-1 text-xs {said.ok ? 'text-good' : 'text-danger'}"
			role={said.ok ? 'status' : 'alert'}
			data-testid={testid}
		>
			<LogText text={said.text} newTab />
		</p>
	{/if}
{/snippet}

<section class="space-y-3 text-sm" data-testid="assistant-settings">
	<h2 class="font-medium">Settings</h2>
	{#if !gate.ok}
		<div
			class="rounded border border-line-strong bg-raised p-3 text-xs"
			data-testid="assistant-settings-readonly"
		>
			<p>
				Read-only: the settings host action is off for this project, so the dashboard may not change
				system-flow.yaml.
			</p>
			<Refusal refusal={gate.refusal} />
		</div>
	{/if}

	<div class="rounded border border-line p-2">
		<div class="flex flex-wrap items-center gap-3">
			<label class="flex items-center gap-2">
				<input
					type="checkbox"
					role="switch"
					checked={at(ENABLED, tile?.enabled ?? true)}
					disabled={!gate.ok || busy}
					aria-describedby="assistant-settings-enabled-meaning"
					aria-invalid={said?.key === ENABLED && !said.ok}
					data-testid="assistant-settings-enabled"
					onchange={(e) => enable(e.currentTarget.checked)}
				/>
				<span>Enabled</span>
			</label>
			<code class="text-xs text-muted">{tile?.enabledKey}</code>
		</div>
		<p id="assistant-settings-enabled-meaning" class="mt-1 text-xs text-muted">{meaning}</p>
		{@render answered(ENABLED, 'assistant-settings-said')}
	</div>

	{#if tile}
		<dl class="space-y-1 rounded border border-line p-2">
			<div class="flex flex-wrap gap-x-3">
				<dt class="w-16 text-muted">Harness</dt>
				<dd data-testid="assistant-settings-harness">{harnessText(tile)}</dd>
			</div>
			<div class="flex flex-wrap gap-x-3">
				<dt class="w-16 text-muted">Model</dt>
				<dd data-testid="assistant-settings-model">{modelText(tile)}</dd>
			</div>
		</dl>
	{/if}
	<p class="text-xs text-muted">
		<a
			class="underline"
			href="{resolve('/settings/[page]', { page: 'agents' })}#assistant"
			data-testid="assistant-settings-agents-link"
			>Set its harness and model on the Agents settings page</a
		>.
	</p>

	{#if permissions.length}
		<div class="space-y-2" data-testid="assistant-permissions">
			<h3 class="font-medium">What it may always do for you</h3>
			<p class="text-xs text-muted">
				The assistant writes work items, threads, and issues for you without any of these. While one
				is off, it asks you, and you allow it for one message under the box you write in on
				<a class="underline" href={resolve('/assistant')}>the Assistant page</a>.
			</p>
			<ul class="space-y-2">
				{#each permissions as s (s.key)}
					<li class="rounded border border-line p-2">
						<div class="flex flex-wrap items-center gap-3">
							<label class="flex items-center gap-2">
								<input
									type="checkbox"
									role="switch"
									checked={at(s.key, s.value === true)}
									disabled={!gate.ok || busy}
									aria-describedby="about-{s.key}"
									aria-invalid={said?.key === s.key && !said.ok}
									data-testid="input-{s.key}"
									onchange={(e) => permit(s, e.currentTarget.checked)}
								/>
								<span>{permissionLabel(s.key.slice(PERMISSIONS.length))}</span>
							</label>
							<code class="text-xs text-muted">{s.key}</code>
						</div>
						<div id="about-{s.key}" class="mt-1 text-xs">
							<p class="text-muted">{s.meaning}</p>
							{#if s.risk}<p class="text-warn">Risk: {s.risk}</p>{/if}
						</div>
						{@render answered(s.key, `said-${s.key}`)}
					</li>
				{/each}
			</ul>
		</div>
	{/if}
</section>
