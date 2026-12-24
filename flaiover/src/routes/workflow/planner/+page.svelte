<script lang="ts">
	// /workflow/planner (S-0259): what the planner is doing and has done, read from its activity
	// document and from what flai serve knows of its runs. It is asked again when the planner's
	// document or a work item changes, when flai serve says a run started or ended, and every 15
	// seconds while a run is under way, since a run's stream and its end change no file. Its settings
	// (S-0229) are read apart, on arrival, after a save, and when system-flow.yaml changes, never on
	// the timer, so that a read does not refill the form while the operator types. Its log is read a
	// page at a time (S-0947), first at the page size kept for the session, and every reload asks the
	// page asked last.
	// The tiles of the Agents page come with the settings, and the page is on only while the planner's
	// tile is (S-0963).
	import { api } from '$lib/api';
	import { onMount } from 'svelte';
	import { debounced, follow, listen } from '$lib/events';
	import PlannerPanel from '$lib/components/PlannerPanel.svelte';
	import StrategicSettings from '$lib/components/StrategicSettings.svelte';
	import { currentRun, type PlannerView } from '$lib/planner';
	import { activityQuery, keptPageSize } from '$lib/strategic';
	import { settingsTiles, type AgentTile } from '$lib/agents';
	import type { SettingsView, StrategicSettings as Strategic } from '$lib/settings';

	let view = $state<PlannerView | null>(null);
	let error = $state<string | null>(null);
	/** The page of the log asked for, at the size kept for the session; a reload asks it again. */
	let asked = $state({ page: 1, size: keptPageSize() });
	let strategic = $state<Strategic | null>(null);
	/** The project's agents as the Agents page shows them, for the page's state (S-0963). */
	let tiles = $state<AgentTile[] | null>(null);
	let settingsRead = $state(false);
	let settingsError = $state<string | null>(null);

	async function loadSettings() {
		try {
			const r = await api('/api/settings');
			const body = await r.json().catch(() => ({}));
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			strategic = (body as SettingsView).host?.strategic ?? null;
			tiles = settingsTiles(body as SettingsView);
			settingsRead = true;
			settingsError = null;
		} catch (e) {
			settingsError = e instanceof Error ? e.message : String(e);
		}
	}

	async function load() {
		try {
			const r = await api(`/api/planner${activityQuery(asked)}`);
			if (!r.ok) throw new Error((await r.json().catch(() => ({}))).error ?? r.statusText);
			view = await r.json();
			error = null;
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
	}
	onMount(() => {
		void load();
		void loadSettings();
		const again = debounced(() => void load());
		const stops = [
			follow(['project'], (changes) => {
				if (changes.some((c) => c.kind === 'project')) void loadSettings();
			}),
			// of the narratives, only the planner's own document is this page's
			follow(['narrative'], (changes) => {
				if (!view || changes.some((c) => c.kind !== 'narrative' || c.path === view!.activity.path))
					void load();
			}),
			// the planner writes the items it plans
			follow(['item'], () => void load()),
			listen({ agent: () => again() })
		];
		return () => {
			for (const stop of stops) stop();
			again.stop();
		};
	});
	$effect(() => {
		if (!view || !currentRun(view.runs)) return;
		const t = setInterval(() => void load(), 15000);
		return () => clearInterval(t);
	});
</script>

<svelte:head><title>Planner · flaiover</title></svelte:head>

<!-- its settings, the Settings tab once it has loaded, and under the error until then (S-0533) -->
{#snippet settings()}
	{#if settingsError}
		<p
			class="mb-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
			role="alert"
		>
			{settingsError}
		</p>
	{/if}
	{#if strategic}
		<StrategicSettings block="planning" {strategic} onsaved={() => void loadSettings()} />
	{:else if settingsRead}
		<p class="text-sm text-muted" data-testid="strategic-absent">
			flai on the host gave no settings for the planner: the project may not be open, or flai may be
			older than this dashboard.
		</p>
	{/if}
{/snippet}

<!-- before the first load, the page's own heading; after it, the agent page's header -->
{#if view === null}
	<h1 class="mb-4 text-2xl font-semibold">Planner</h1>
	{#if error}
		<p
			class="mb-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
			role="alert"
		>
			{error}
		</p>
		{@render settings()}
	{:else}
		<p class="text-sm text-muted">Loading…</p>
	{/if}
{:else}
	<PlannerPanel
		{view}
		{error}
		onplanned={() => {
			void load();
			void loadSettings();
		}}
		onpage={(a) => {
			asked = a;
			void load();
		}}
		{settings}
		{tiles}
	/>
{/if}
