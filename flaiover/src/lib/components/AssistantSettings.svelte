<script lang="ts">
	// The assistant's settings on its own page (S-0956): the one key flai manifest set holds for it
	// alone, assistant.agent.enabled, turned on or off here through settings.manifest as the Agents
	// settings page turns an agent on or off, true removing the key (ADR-0372 § 4), and turning on the
	// assistant host action first when that is off (S-0963), so that the switch shows whether the
	// assistant takes turns, its block and the host action both on; and its harness
	// and model, read-only, as the Agents settings page shows them, with a link to its tile there,
	// which sets them. A refusal is said beside the switch, which goes back to what the manifest
	// holds. While the settings host action is off the switch is disabled and the page names the
	// command that turns it on.
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import { agentTiles, enablementRequests, harnessText, modelText } from '$lib/agents';
	import { allowed, type Refusal, type SettingsView } from '$lib/settings';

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

	/** What the operator turned the switch to, until the settings read again say what flai holds. */
	let chosen = $state<boolean | null>(null);
	let said = $state<{ ok: boolean; text: string; enable?: string } | null>(null);
	let busy = $state(false);
	const read = $derived(tile?.enabled ?? true);
	$effect(() => {
		void read;
		chosen = null;
	});
	const on = $derived(chosen ?? read);

	/** Turns it on or off: each request in order, stopping at the first flai refuses. */
	async function turn(to: boolean) {
		if (!tile) return;
		chosen = to;
		busy = true;
		said = null;
		let wrote = false;
		try {
			let commit = '';
			for (const req of enablementRequests(tile, to, tiles)) {
				const r = await api('/api/settings', {
					method: 'POST',
					headers: { 'content-type': 'application/json' },
					body: JSON.stringify(req)
				});
				const body: Record<string, unknown> = await r.json().catch(() => ({}));
				if (!r.ok) {
					const refused = Array.isArray(body.refused) ? (body.refused as Refusal[]) : [];
					const why = refused.length
						? refused.map((x) => x.reason).join('; ')
						: typeof body.error === 'string'
							? body.error
							: r.statusText;
					chosen = null;
					said = {
						ok: false,
						text: `Not saved: ${why}`,
						enable: typeof body.enable === 'string' ? body.enable : undefined
					};
					return;
				}
				wrote = true;
				if (typeof body.commit === 'string') commit = body.commit;
			}
			const done = to ? 'Turned on' : 'Turned off';
			said = { ok: true, text: commit ? `${done}, saved in ${commit.slice(0, 7)}` : done };
		} catch (e) {
			chosen = null;
			said = { ok: false, text: e instanceof Error ? e.message : String(e) };
		} finally {
			busy = false;
			if (wrote) onsaved?.();
		}
	}
</script>

<section class="space-y-3 text-sm" data-testid="assistant-settings">
	<h2 class="font-medium">Settings</h2>
	{#if !gate.ok}
		<p
			class="rounded border border-line-strong bg-raised p-3 text-xs"
			data-testid="assistant-settings-readonly"
		>
			Read-only: the settings host action is off for this project, so the dashboard may not change
			system-flow.yaml. On the host, in the project, run
			<code class="rounded bg-surface px-1">{gate.enable}</code> to change them here.
		</p>
	{/if}

	<div class="rounded border border-line p-2">
		<div class="flex flex-wrap items-center gap-3">
			<label class="flex items-center gap-2">
				<input
					type="checkbox"
					role="switch"
					checked={on}
					disabled={!gate.ok || busy}
					aria-describedby="assistant-settings-enabled-meaning"
					aria-invalid={said?.ok === false}
					data-testid="assistant-settings-enabled"
					onchange={(e) => turn(e.currentTarget.checked)}
				/>
				<span>Enabled</span>
			</label>
			<code class="text-xs text-muted">{tile?.enabledKey}</code>
		</div>
		<p id="assistant-settings-enabled-meaning" class="mt-1 text-xs text-muted">{meaning}</p>
		{#if said}
			<p
				class="mt-1 text-xs {said.ok ? 'text-good' : 'text-danger'}"
				role={said.ok ? 'status' : 'alert'}
				data-testid="assistant-settings-said"
			>
				{said.text}
				{#if said.enable}
					On the host, in the project, run <code class="rounded bg-surface px-1">{said.enable}</code
					>.
				{/if}
			</p>
		{/if}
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
</section>
