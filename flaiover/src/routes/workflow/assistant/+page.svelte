<script lang="ts">
	// /workflow/assistant (S-0956): the operator's assistant on the shared agent page, read from
	// /api/roles/assistant, what flai serve knows of its runs. Its tabs are Overview, with the
	// assistant host action and the turn running now; Settings, the assistant's own settings; Prompt,
	// the project's text below the marker of its role file; and Activity, its runs, one per
	// conversation's newest turn, newest first, a page at a time with the activity log's pager, at
	// the page size kept for the session. The assistant keeps no activity document, so the runs are
	// its activity and the page has no Runs tab. It is asked again when flai serve says a run of the
	// assistant started or ended. Its settings are read apart, on arrival, after a save, and when
	// system-flow.yaml changes, so that a reload of the runs does not refill the form. Every change
	// needs the settings host action: the Settings and Prompt tabs say so, naming the command, while
	// it is off. Its state follows its tile on the Agents page, read from the same settings (S-0963):
	// on only while its block is on there and so is the assistant host action, as the Settings tab
	// says too. A reload that fails says so above what was last shown.
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { debounced, follow, listen } from '$lib/events';
	import { localTime } from '$lib/localtime';
	import { agentGate, settingsTiles } from '$lib/agents';
	import AgentPage from '$lib/components/AgentPage.svelte';
	import AssistantSettings from '$lib/components/AssistantSettings.svelte';
	import LogText from '$lib/components/LogText.svelte';
	import PromptEditor from '$lib/components/PromptEditor.svelte';
	import { concernsRole, roleRuns, roleStream, type RoleView } from '$lib/roles';
	import type { SettingsView } from '$lib/settings';
	import {
		ACTIVITY_PAGE_SIZES,
		activityPages,
		keepPageSize,
		keptPageSize,
		outcomeWord,
		pageRuns,
		runsCount,
		type RoleRun,
		type RunCosted
	} from '$lib/strategic';

	/** The assistant's role's name, as agent.status reports it under roles. */
	const NAME = 'assistant';

	let view = $state<RoleView | null>(null);
	let error = $state<string | null>(null);
	let missing = $state(false);
	let settings = $state<SettingsView | null>(null);
	let settingsError = $state<string | null>(null);
	/** The page of the runs asked for, at the size kept for the session. */
	let asked = $state({ page: 1, size: keptPageSize() });

	const runs = $derived(view ? roleRuns(view.role) : []);
	const shown = $derived(pageRuns(runs, asked));
	const pages = $derived(activityPages(shown.page));
	/** How the assistant stands as its tile on the Agents page says, as the Settings tab does. */
	const gate = $derived(
		agentGate(settingsTiles(settings), view?.role.action.enabled ?? false, {
			name: NAME,
			label: 'Assistant'
		})
	);

	async function loadSettings() {
		try {
			const r = await api('/api/settings');
			const body = await r.json().catch(() => ({}));
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			settings = body as SettingsView;
			settingsError = null;
		} catch (e) {
			settingsError = e instanceof Error ? e.message : String(e);
		}
	}

	async function load() {
		try {
			const r = await api(`/api/roles/${NAME}`);
			const body = await r.json().catch(() => ({}));
			if (r.status === 404) {
				view = null;
				missing = true;
				error = body.error ?? `the project runs no ${NAME}`;
				return;
			}
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			view = body as RoleView;
			missing = false;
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

	/** Shows another page of the runs, or another page size; they are all at hand. */
	const turnPage = (a: { page: number; size: number }) => (asked = a);
	const who = (r: RoleRun) => [r.harness, r.model].filter(Boolean).join(', ') || r.command;
</script>

<svelte:head><title>Assistant · flaiover</title></svelte:head>

{#snippet intro()}
	{#if view}
		Read from what flai serve knows of the assistant's runs; its file is
		<code>{view.role.path}</code>.
	{/if}
{/snippet}

{#snippet conversation(r: RoleRun & RunCosted)}
	<dt class="text-muted">Conversation</dt>
	<dd class="font-mono" data-testid="assistant-current-conversation">{r.conversation ?? '—'}</dd>
{/snippet}

<!-- the assistant's settings, the Settings tab; the component says when they are read-only -->
{#snippet settingsPanel()}
	<div class="rounded border border-line bg-surface p-4" data-testid="assistant-settings-tab">
		{#if settingsError}
			<p
				class="mb-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
				role="alert"
				data-testid="assistant-settings-error"
			>
				{settingsError}
			</p>
		{/if}
		{#if settings}
			<AssistantSettings view={settings} onsaved={() => void loadSettings()} />
		{:else if !settingsError}
			<p class="text-sm text-muted">Loading…</p>
		{/if}
	</div>
{/snippet}

<!-- the prompt editor reads the role file itself and says when it is read-only -->
{#snippet promptPanel()}
	<div class="rounded border border-line bg-surface p-4" data-testid="assistant-prompt-tab">
		<PromptEditor />
	</div>
{/snippet}

<!-- its runs, the Activity tab, paged in the browser with the activity log's pager -->
{#snippet runsPanel()}
	<section class="rounded border border-line bg-surface p-4" data-testid="assistant-activity">
		<h2 class="font-semibold text-ink">Activity</h2>
		<p class="mt-1 text-muted">
			Each conversation's newest turn, newest first. The assistant keeps no activity document.
		</p>
		{#if shown.runs.length}
			<table class="mt-2 w-full text-left" data-testid="assistant-activity-runs">
				<thead class="text-muted">
					<tr>
						<th class="py-1 pr-4 font-normal">Conversation</th>
						<th class="py-1 pr-4 font-normal">Started</th>
						<th class="py-1 pr-4 font-normal">Ended</th>
						<th class="py-1 pr-4 font-normal">Outcome</th>
						<th class="py-1 pr-4 font-normal">Harness and model</th>
						<th class="py-1 font-normal">Why</th>
					</tr>
				</thead>
				<tbody>
					<!-- a conversation has one run here, but two may lack an id, so a run is keyed by its place -->
					{#each shown.runs as run, i (i)}
						<tr class="border-t border-line" data-testid="assistant-activity-run">
							<td class="py-1 pr-4 font-mono" data-testid="assistant-activity-conversation"
								>{run.conversation ?? '—'}</td
							>
							<td class="py-1 pr-4 whitespace-nowrap">{localTime(run.started)}</td>
							<td class="py-1 pr-4 whitespace-nowrap">{run.ended ? localTime(run.ended) : '—'}</td>
							<td class="py-1 pr-4" data-testid="assistant-activity-outcome">{outcomeWord(run)}</td>
							<td class="py-1 pr-4">{who(run)}</td>
							<td class="py-1 text-danger" data-testid="assistant-activity-why"
								><LogText text={run.why || run.error || ''} /></td
							>
						</tr>
					{/each}
				</tbody>
			</table>
		{:else}
			<p class="mt-3 text-muted" data-testid="assistant-activity-none">
				flai serve has run no turn of the assistant for this project.
			</p>
		{/if}
		<div
			class="mt-3 flex flex-wrap items-center gap-2 text-xs"
			data-testid="assistant-activity-pager"
		>
			<span class="text-muted" data-testid="assistant-activity-count">{runsCount(shown.page)}</span>
			{#if pages > 1}
				<button
					type="button"
					class="rounded border border-line px-2 py-1 disabled:opacity-60"
					data-testid="assistant-activity-prev"
					disabled={shown.page.page <= 1}
					onclick={() => turnPage({ page: shown.page.page - 1, size: shown.page.size })}
					>Previous</button
				>
				<button
					type="button"
					class="rounded border border-line px-2 py-1 disabled:opacity-60"
					data-testid="assistant-activity-next"
					disabled={shown.page.page >= pages}
					onclick={() => turnPage({ page: shown.page.page + 1, size: shown.page.size })}
					>Next</button
				>
			{/if}
			<label class="ml-auto flex items-center gap-2 text-muted">
				Runs a page
				<select
					class="cursor-pointer rounded border border-line-strong bg-surface px-1.5 py-0.5 text-xs text-ink"
					data-testid="assistant-activity-size"
					value={shown.page.size}
					onchange={(e) => {
						const size = Number(e.currentTarget.value);
						keepPageSize(size);
						turnPage({ page: 1, size });
					}}
				>
					{#each ACTIVITY_PAGE_SIZES as size (size)}
						<option value={size}>{size}</option>
					{/each}
				</select>
			</label>
		</div>
	</section>
{/snippet}

<!-- an assistant flai does not report, and before the first load, have the page's own heading; a
	loaded one has the agent page's header -->
{#if missing}
	<h1 class="mb-4 text-2xl font-semibold">Assistant</h1>
	<p class="text-sm text-muted" data-testid="assistant-not-found">{error}</p>
{:else if view}
	{@const role = view.role}
	<AgentPage
		kind={NAME}
		title="Assistant"
		{intro}
		action={role.action.name}
		enabled={role.action.enabled}
		{gate}
		on="flai serve runs a turn of the assistant for each message the operator sends, one at a time in each conversation."
		activity={view.activity}
		page={view.activity_page}
		onpage={turnPage}
		{runs}
		stream={(r) => roleStream(role, r)}
		{error}
		currentFields={conversation}
		runsTab={false}
		tabs={[
			{ id: 'settings', label: 'Settings', panel: settingsPanel },
			{ id: 'prompt', label: 'Prompt', panel: promptPanel }
		]}
		activityPanel={runsPanel}
	/>
{:else}
	<h1 class="mb-4 text-2xl font-semibold">Assistant</h1>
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
