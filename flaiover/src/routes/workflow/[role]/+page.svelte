<script lang="ts">
	// /workflow/<name> (S-0420): any role agent.status reports, the built-in ones and those the
	// project defines, on the role page, read from /api/roles/<name>; a role flai does not report says
	// so in its place. It is asked again when the role's activity document changes, when flai serve
	// says a run of the role started or ended, which changes no file, and when the path names
	// another role. A reload that fails says so above what was last shown. Its settings panel's
	// settings (S-0229) are read apart, on arrival, after a save, and when system-flow.yaml changes,
	// so that a reload of the role does not refill the form while the operator types. Its log is read
	// a page at a time (S-0947), first at the page size kept for the session; every reload asks the
	// page asked last, and another role starts again at its first page.
	// The tiles of the Agents page come with the settings, and the role, the curator's among them,
	// is on only while its tile is (S-0963). The settings panel is told the role's host action, which
	// the delegate's says is off while it is, and a Turn on there reads the role and the settings again.
	import { page } from '$app/state';
	import { onMount, untrack } from 'svelte';
	import { api } from '$lib/api';
	import { debounced, follow, listen } from '$lib/events';
	import RolePage from '$lib/components/RolePage.svelte';
	import StrategicSettings from '$lib/components/StrategicSettings.svelte';
	import { concernsRole, type RoleView } from '$lib/roles';
	import { activityQuery, keptPageSize } from '$lib/strategic';
	import { settingsTiles, type AgentTile } from '$lib/agents';
	import type { SettingsView, StrategicSettings as Strategic } from '$lib/settings';

	const name = $derived(page.params.role ?? '');
	/** The role in the page's words: its name with its hyphens as spaces, its first letter capital. */
	const title = $derived(
		name ? `${name[0].toUpperCase()}${name.slice(1).replaceAll('-', ' ')}` : 'Role'
	);

	let view = $state<RoleView | null>(null);
	let error = $state<string | null>(null);
	let missing = $state(false);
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

	onMount(() => {
		void loadSettings();
		return follow(['project'], (changes) => {
			if (changes.some((c) => c.kind === 'project')) void loadSettings();
		});
	});

	async function load(wanted: string) {
		try {
			const r = await api(`/api/roles/${encodeURIComponent(wanted)}${activityQuery(asked)}`);
			const body = await r.json().catch(() => ({}));
			if (wanted !== name) return;
			if (r.status === 404) {
				view = null;
				missing = true;
				error = body.error ?? `the project runs no role named ${wanted}`;
				return;
			}
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			view = body as RoleView;
			missing = false;
			error = null;
		} catch (e) {
			if (wanted === name) error = e instanceof Error ? e.message : String(e);
		}
	}

	/** Reads the role and the settings again, after a control or a Turn on passed. */
	function reload() {
		void load(name);
		void loadSettings();
	}

	$effect(() => {
		const wanted = name;
		return untrack(() => {
			view = null;
			missing = false;
			error = null;
			asked = { page: 1, size: keptPageSize() };
			void load(wanted);
			const again = debounced(() => void load(wanted));
			const stops = [
				// of the narratives, only the role's own activity document is this page's
				follow(['narrative'], (changes) => {
					if (
						!view ||
						changes.some((c) => c.kind !== 'narrative' || c.path === view!.activity.path)
					)
						again();
				}),
				listen({
					agent: (id) => {
						if (!view || concernsRole(view.role, id)) again();
					}
				})
			];
			return () => {
				for (const stop of stops) stop();
				again.stop();
			};
		});
	});
</script>

<svelte:head><title>{title} · flaiover</title></svelte:head>

<!-- its settings, the Settings tab (S-0533) -->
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
		<StrategicSettings
			role={name}
			{strategic}
			action={view?.role.action}
			onsaved={() => void loadSettings()}
			onactionon={reload}
		/>
	{:else if settingsRead}
		<p class="text-sm text-muted" data-testid="strategic-absent">
			flai on the host gave no settings for the {name}: the project may not be open, or flai may be
			older than this dashboard.
		</p>
	{/if}
{/snippet}

{#snippet intro()}
	{#if view}
		Read from <code>{view.activity.path}</code> and from what flai serve knows of the {name}'s runs;
		its file is <code>{view.role.path}</code>.
	{/if}
{/snippet}

<!-- a role flai does not report, and before the first load, have the page's own heading; a loaded
	role has the agent page's header -->
{#if missing}
	<h1 class="mb-4 text-2xl font-semibold">{title}</h1>
	<!-- flai's words name the roles the project does run -->
	<p class="text-sm text-muted" data-testid="role-not-found">{error}</p>
{:else if view}
	<RolePage
		role={view.role}
		activity={view.activity}
		{title}
		{intro}
		page={view.activity_page}
		onpage={(a) => {
			asked = a;
			void load(name);
		}}
		{error}
		onchanged={reload}
		{settings}
		{tiles}
	/>
{:else}
	<h1 class="mb-4 text-2xl font-semibold">{title}</h1>
	{#if error}
		<p
			class="mb-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
			role="alert"
		>
			{error}
		</p>
	{:else}
		<p class="text-sm text-muted">Loading…</p>
	{/if}
{/if}
