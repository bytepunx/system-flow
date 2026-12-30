<script lang="ts">
	// Set a story's forecast where a chart says none is set (S-1038): pick one of the stories given,
	// type the duration it was expected to take and, when known, the UTC time it was expected by, and
	// Set forecast reads the story for its hash and saves the forecast through flai's item.edit. flai
	// decides what is allowed; a refusal shows its error, and the check's findings when it gives them.
	// What it says links the artifact IDs it names, through LogText (S-1083), but a finding's path,
	// line, level, and rule stay text.
	import { api } from '$lib/api';
	import LogText from './LogText.svelte';

	type Finding = { path: string; line: number; level: string; rule: string; message: string };

	let {
		stories,
		onSaved
	}: {
		/** The stories the picker offers, in order. */
		stories: { id: string; title?: string }[];
		/** Called with the story's ID once its forecast is saved. */
		onSaved?: (id: string) => void;
	} = $props();

	// the story picked; the first given until one is picked, or when the one picked is gone
	let picked = $state('');
	const id = $derived(stories.some((s) => s.id === picked) ? picked : (stories[0]?.id ?? ''));
	let duration = $state('');
	let delivery = $state('');
	let saving = $state(false);
	let error = $state<string | null>(null);
	let findings = $state<Finding[]>([]);
	let saved = $state<string | null>(null);

	async function set() {
		const story = id;
		const d = duration.trim();
		const by = delivery.trim();
		if (!story || !d || saving) return;
		saving = true;
		error = null;
		findings = [];
		saved = null;
		try {
			const read = await api(`/api/items/${story}/edit`);
			const view = await read.json().catch(() => ({}));
			if (!read.ok) {
				error = view.error ?? read.statusText;
				return;
			}
			const forecast = by ? { duration: d, delivery: by } : { duration: d };
			const r = await api(`/api/items/${story}/edit`, {
				method: 'PUT',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ hash: view.hash, forecast })
			});
			const data = await r.json().catch(() => ({}));
			if (r.status === 422) {
				error = data.error ?? 'the check refused this forecast';
				findings = data.findings ?? [];
				return;
			}
			if (!r.ok) {
				error = data.error ?? r.statusText;
				return;
			}
			saved = `${story}'s forecast is ${d}${by ? `, delivered by ${by}` : ''}.`;
			onSaved?.(story);
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			saving = false;
		}
	}
</script>

<form
	class="mt-2 flex flex-wrap items-end gap-2 text-sm"
	data-testid="forecast-edit"
	onsubmit={(e) => {
		e.preventDefault();
		void set();
	}}
>
	<label class="block">
		<span class="mb-1 block font-medium">Story</span>
		<select
			class="rounded border border-line-strong px-2 py-1"
			value={id}
			onchange={(e) => (picked = e.currentTarget.value)}
			data-testid="forecast-story"
		>
			{#each stories as s (s.id)}
				<option value={s.id}>{s.title ? `${s.id} · ${s.title}` : s.id}</option>
			{/each}
		</select>
	</label>
	<label class="block">
		<span class="mb-1 block font-medium">Duration</span>
		<input
			class="w-24 rounded border border-line-strong px-2 py-1 font-mono"
			placeholder="6h"
			bind:value={duration}
			data-testid="forecast-duration"
		/>
	</label>
	<label class="block">
		<span class="mb-1 block font-medium">Delivery (UTC, optional)</span>
		<input
			class="w-56 rounded border border-line-strong px-2 py-1 font-mono"
			placeholder="2026-10-09T17:00:00Z"
			bind:value={delivery}
			data-testid="forecast-delivery"
		/>
	</label>
	<button
		type="submit"
		class="rounded bg-primary px-3 py-1.5 text-sm text-on-primary disabled:opacity-50"
		disabled={!id || !duration.trim() || saving}
		data-testid="forecast-set">{saving ? 'Setting…' : 'Set forecast'}</button
	>
</form>
{#if saved}
	<p class="mt-2 text-sm" role="status" data-testid="forecast-saved"><LogText text={saved} /></p>
{/if}
{#if error}
	<div
		class="mt-2 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
		role="alert"
		data-testid="forecast-error"
	>
		<p><LogText text={error} /></p>
		{#if findings.length}
			<ul class="mt-1 list-disc pl-5 text-xs">
				{#each findings as f (f.rule + f.path + f.line + f.message)}
					<li class="font-mono">
						{f.path}:{f.line}: {f.level}: {f.rule}: <LogText text={f.message} />
					</li>
				{/each}
			</ul>
			<p class="mt-1 text-xs">Nothing was changed.</p>
		{/if}
	</div>
{/if}
