<script lang="ts">
	// The pages of the agents that work stories (S-0950), on the shared agent page: the story's
	// agent, and its explorer and verifier sub-agents, as /api/agents/<name> answers each. Its
	// Overview says what starts the agent: flai serve starts a story's agent while the agent host
	// action is on, and the story's agent starts a sub-agent; the story agent's adds the run under
	// way with its story and stream, and every run under way. Each is on only while its tile on the
	// Agents page is (S-0963): its block is on there and so is the agent host action, and a
	// sub-agent's needs the story agent's tile on too; it reads the tiles from /api/settings, on
	// arrival and when system-flow.yaml changes, and says which is off and names the tile that turns
	// it on; once the agent host action's Turn on passes, it reads the tiles again and asks the caller
	// to read the view again. Its Runs are each story's newest run,
	// with the story and how its agent stands; a sub-agent's Stories tab lists the stories whose
	// usage records its runs (ADR-0370), newest first, with their title, status, runs, calls, cost,
	// and newest run, or says none does yet, or that the flai on the host records none. The story
	// agent's Settings show the restart limit in effect and where it comes from (ADR-0368), and,
	// while the settings host action is on, set the project's agent.auto_restarts, or unset it to use
	// the host's, through settings.manifest, which runs flai manifest set; they show the project's
	// default agent too. A sub-agent's show its role's harness and model with a link to the Agents
	// settings page that sets them. While the settings host action is off, each says every change
	// needs it, and Refusal that it is turned on only in a shell, with Why and no command (S-1036); a
	// save flai refuses for a host action is drawn by Refusal, with the actions that resolve it, such
	// as a Turn on, or Upgrade flai for an older flai's refusal, and once one passes the caller reads
	// the view again. What a save says, its reasons included, is drawn by LogText, each ID in it a
	// link that opens in a new tab, so that what was typed stays (S-1084). Its Activity is the log a
	// page at a time; the caller fetches each page.
	import { onMount, untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import { agentGate, settingsTiles, type AgentTile } from '$lib/agents';
	import { api } from '$lib/api';
	import { follow } from '$lib/events';
	import { localTime } from '$lib/localtime';
	import { refusalOf, type Refusal as HostRefusal } from '$lib/refusal';
	import {
		ofHostAction,
		settingsOff as settingsOffRefusal,
		type SettingsView
	} from '$lib/settings';
	import { dollars } from '$lib/usage';
	import {
		AGENT_ACTION,
		AUTO_RESTARTS_KEY,
		restartsLimit,
		STORY_AGENT_TITLES,
		type RestartsSource,
		type StoryAgentRun,
		type StoryAgentsView
	} from '$lib/storyagents';
	import AgentPage from './AgentPage.svelte';
	import LogText from './LogText.svelte';
	import Refusal from './Refusal.svelte';

	let {
		view,
		error = null,
		onpage,
		onsaved,
		onchanged
	}: {
		/** What /api/agents/<name> answered for the agent. */
		view: StoryAgentsView;
		/** A reload that failed, said under the header above what was last shown. */
		error?: string | null;
		/** Asks for another page or page size of the log; the caller fetches it. */
		onpage: (asked: { page: number; size: number }) => void;
		/** Called after a save that flai took, so that the caller reads the view again. */
		onsaved?: () => void;
		/** Called once the agent host action's Turn on passes, so that the caller reads the view again. */
		onchanged?: () => void;
	} = $props();

	/** The command that sets the host's agent.auto_restarts, the fallback, run on the host. */
	const HOST_RESTARTS_SET = 'flai serve agent set --auto-restarts';
	const HOST_RESTARTS_SET_N = `${HOST_RESTARTS_SET} <n>`;
	/** The command that sets the project's agent.auto_restarts, run on the host in the project. */
	const PROJECT_RESTARTS_SET = `flai manifest set ${AUTO_RESTARTS_KEY}=<n>`;
	/** Where the restart limit in effect comes from, as the page says it. */
	const FROM: Readonly<Record<RestartsSource, string>> = {
		project: "this project's manifest",
		host: "the host's fallback",
		default: "flai's default"
	};
	/** A sub-agent's harness or model when its role sets none. */
	const AS_STORY_AGENT = "as the story's agent";
	/** What the story agent's Settings say when the project names no default agent. */
	const NO_DEFAULT_AGENT = 'system-flow.yaml names none, or flai could not be asked';
	/** The Configuration page that sets the default agent and its roles. */
	const agentsPage = resolve('/settings/[page]', { page: 'agents' });

	const kind = $derived(view.name);
	const story = $derived(view.name === 'story-agent' ? view : null);
	const sub = $derived(view.name === 'story-agent' ? null : view);
	const runs = $derived<StoryAgentRun[]>(story?.runs ?? []);
	/** Every run that has neither ended nor failed to start, newest first as the view lists them. */
	const underway = $derived(runs.filter((r) => !r.ended && !r.error));
	const lower = $derived(view.title.toLowerCase());
	const starts = $derived(
		story
			? "flai serve starts a story's agent when its story enters ready, while the agent host action is on for the project and the Agents page has the story agent turned on."
			: `The story's agent starts the ${lower} as a sub-agent while the Agents page has both turned on; flai serve starts it only by starting a story's agent, while the agent host action is on for the project.`
	);

	/** The project's agents as the Agents page shows them, null until settings.get answers. */
	let tiles = $state<AgentTile[] | null>(null);

	/** Reads the tiles again; one that cannot be read leaves the host action alone to decide. */
	async function loadTiles() {
		try {
			const r = await api('/api/settings');
			if (!r.ok) return;
			tiles = settingsTiles((await r.json().catch(() => null)) as SettingsView | null);
		} catch {
			// the page says what the agent host action says until a read answers
		}
	}

	onMount(() => {
		void loadTiles();
		return follow(['project'], () => void loadTiles());
	});

	/** How the agent stands as its tile on the Agents page says; a sub-agent's, within the story agent's. */
	const gate = $derived(
		story
			? agentGate(tiles, view.agent_action.enabled, { name: view.name, label: view.title })
			: agentGate(
					tiles,
					view.agent_action.enabled,
					{ name: view.name, label: view.title },
					{ name: 'story-agent', label: STORY_AGENT_TITLES['story-agent'] }
				)
	);
	/** The restart limit in effect and its source, or null when flai did not report it. */
	const restarts = $derived(story?.settings.auto_restarts ?? null);
	/** The limit alone, so that a reload that leaves it as it was keeps what was typed. */
	const limit = $derived(restarts?.limit ?? null);
	const settingsOn = $derived(view.settings_action.enabled);

	let typed = $state(untrack(() => (limit === null ? '' : String(limit))));
	let busy = $state(false);
	/** What the last save said, and flai's refusal whole when it refused it for a host action. */
	let said = $state<{ ok: boolean; text: string; refusal?: HostRefusal } | null>(null);

	// the limit read again after a save, or changed elsewhere, shows in the input
	$effect(() => {
		const read = limit;
		untrack(() => (typed = read === null ? '' : String(read)));
	});

	const wanted = $derived(restartsLimit(typed));
	const invalid = $derived(typed.trim() !== '' && wanted === null);

	/** Writes the project's agent.auto_restarts, or removes it, through settings.manifest. */
	async function write(change: { set: Record<string, number> } | { unset: string[] }) {
		busy = true;
		said = null;
		try {
			const r = await api('/api/settings', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ kind: 'manifest', ...change })
			});
			const body = await r.json().catch(() => ({}));
			if (!r.ok) {
				const refused: { field?: string; reason?: string }[] = Array.isArray(body.refused)
					? body.refused
					: [];
				const text = refused.length
					? `Not saved: ${refused.map((x) => x.reason ?? '').join('; ')}`
					: (body.error ?? r.statusText);
				said = {
					ok: false,
					text,
					refusal: refused.length ? undefined : ofHostAction(refusalOf(body, text))
				};
				return;
			}
			said = {
				ok: true,
				text: body.commit ? `saved in ${String(body.commit).slice(0, 7)}` : 'saved'
			};
			onsaved?.();
		} catch (e) {
			said = { ok: false, text: e instanceof Error ? e.message : String(e) };
		} finally {
			busy = false;
		}
	}

	function save() {
		if (wanted === null) {
			said = { ok: false, text: 'Not saved: give a whole number of 0 or more.' };
			return;
		}
		void write({ set: { [AUTO_RESTARTS_KEY]: wanted } });
	}
</script>

{#snippet itemLink(id: string)}
	<a class="underline" href={resolve('/items/[id]', { id })}>{id}</a>
{/snippet}

{#snippet stateOf(run: StoryAgentRun)}
	<span data-testid="{kind}-run-state">{run.state}</span>
	{#if run.state_why}
		<span class="block text-xs text-muted"><LogText text={run.state_why} /></span>
	{/if}
{/snippet}

{#snippet intro()}
	{#if story}
		Read from what flai serve knows of each story's newest run. No activity document records a
		story's agent, so its log is made of those runs.
	{:else if sub}
		Read from the <code>{sub.role}</code> role of the project's default agent in
		<code>system-flow.yaml</code>, and from the usage of the stories whose agents ran the {lower}.
	{/if}
{/snippet}

{#snippet currentFields(run: StoryAgentRun)}
	<dt class="text-muted">Story</dt>
	<dd data-testid="{kind}-current-story">{@render itemLink(run.story)}</dd>
	<dt class="text-muted">State</dt>
	<dd>{@render stateOf(run)}</dd>
{/snippet}

{#snippet runHead()}
	<th class="py-1 pr-4 font-normal">Story</th>
	<th class="py-1 pr-4 font-normal">State</th>
{/snippet}

{#snippet runCells(run: StoryAgentRun)}
	<td class="py-1 pr-4 whitespace-nowrap" data-testid="{kind}-run-story">
		{@render itemLink(run.story)}
	</td>
	<td class="py-1 pr-4">{@render stateOf(run)}</td>
{/snippet}

{#snippet runsUnderway()}
	{#if story}
		<section class="rounded border border-line bg-surface p-4" data-testid="{kind}-underway">
			<h2 class="font-semibold text-ink">Runs under way</h2>
			{#if underway.length}
				<table class="mt-2 w-full text-left">
					<thead class="text-muted">
						<tr>
							<th class="py-1 pr-4 font-normal">Story</th>
							<th class="py-1 pr-4 font-normal">State</th>
							<th class="py-1 font-normal">Started</th>
						</tr>
					</thead>
					<tbody>
						{#each underway as run (run.story)}
							<tr class="border-t border-line" data-testid="{kind}-underway-run">
								<td class="py-1 pr-4 whitespace-nowrap">{@render itemLink(run.story)}</td>
								<td class="py-1 pr-4">{@render stateOf(run)}</td>
								<td class="py-1 whitespace-nowrap">{localTime(run.started)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			{:else}
				<p class="mt-1 text-muted" data-testid="{kind}-underway-none">
					No story's agent is running.
				</p>
			{/if}
		</section>
	{/if}
{/snippet}

{#snippet storiesPanel()}
	{#if sub}
		<section class="rounded border border-line bg-surface p-4" data-testid="{kind}-stories">
			<h2 class="font-semibold text-ink">Stories</h2>
			{#if sub.stories.length}
				<table class="mt-2 w-full text-left">
					<thead class="text-muted">
						<tr>
							<th class="py-1 pr-4 font-normal">Story</th>
							<th class="py-1 pr-4 font-normal">Title</th>
							<th class="py-1 pr-4 font-normal">Status</th>
							<th class="py-1 pr-4 text-right font-normal">Runs</th>
							<th class="py-1 pr-4 text-right font-normal">Calls</th>
							<th class="py-1 pr-4 text-right font-normal">Cost</th>
							<th class="py-1 font-normal">Last run</th>
						</tr>
					</thead>
					<tbody>
						{#each sub.stories as s (s.id)}
							<tr class="border-t border-line" data-testid="{kind}-story">
								<td class="py-1 pr-4 whitespace-nowrap">{@render itemLink(s.id)}</td>
								<td class="py-1 pr-4" data-testid="{kind}-story-title">{s.title}</td>
								<td class="py-1 pr-4" data-testid="{kind}-story-status">{s.status}</td>
								<td class="py-1 pr-4 text-right" data-testid="{kind}-story-runs">{s.runs}</td>
								<td class="py-1 pr-4 text-right" data-testid="{kind}-story-calls">{s.calls}</td>
								<td class="py-1 pr-4 text-right whitespace-nowrap" data-testid="{kind}-story-cost">
									{dollars(s.cost)}
								</td>
								<td class="py-1 whitespace-nowrap" data-testid="{kind}-story-last">
									{s.last ? localTime(s.last) : '—'}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
				<p class="mt-2 text-xs text-muted">
					A cost is the {lower}'s calls' share of their session's cost, an estimate.
				</p>
			{:else if !sub.recorded}
				<div class="mt-1 text-muted" data-testid="{kind}-stories-unrecorded">
					<p>The flai on the host records no sub-agent use, so no story lists the {lower}.</p>
					<p>Upgrading flai on the host brings it.</p>
				</div>
			{:else}
				<div class="mt-1 text-muted" data-testid="{kind}-stories-none">
					<p>No story's usage records the {lower} yet.</p>
					<p>A story's usage is measured when flai serve measures its agents' logs.</p>
				</div>
			{/if}
		</section>
	{/if}
{/snippet}

{#snippet row(label: string, testid: string, value: string)}
	<div class="flex gap-4">
		<dt class="w-40 shrink-0 text-muted">{label}</dt>
		<dd data-testid={testid}>{value}</dd>
	</div>
{/snippet}

{#snippet settingsOff()}
	{#if !view.settings_action.enabled}
		<div class="mt-3 space-y-1" data-testid="{kind}-settings-off">
			<p class="text-warn">
				Every change of these settings from the dashboard needs the settings host action, which is
				off for this project.
			</p>
			<Refusal refusal={settingsOffRefusal('', view.settings_action.command)} />
		</div>
	{/if}
{/snippet}

{#snippet settings()}
	<h2 class="font-semibold text-ink">Settings</h2>
	{#if story}
		{@const agent = story.settings.agent}
		<dl class="mt-1 space-y-0.5">
			<div class="flex gap-4">
				<dt class="w-40 shrink-0 text-muted">Automatic restarts</dt>
				{#if restarts}
					<dd data-testid="{kind}-auto-restarts-effect">
						<span data-testid="{kind}-auto-restarts">{restarts.limit}</span>, from
						<span data-testid="{kind}-auto-restarts-source">{FROM[restarts.source]}</span>
						{#if restarts.source === 'host'}
							(<code>{HOST_RESTARTS_SET}</code>)
						{/if}
					</dd>
				{:else}
					<dd data-testid="{kind}-auto-restarts-unreported">
						flai did not report it. On the host, in the project, set it with
						<code class="rounded bg-ground px-1 text-ink">{PROJECT_RESTARTS_SET}</code>.
					</dd>
				{/if}
			</div>
			{#if agent}
				{@render row('Harness', `${kind}-harness`, agent.harness ?? 'not set')}
				{@render row('Model', `${kind}-model`, agent.model ?? "the harness's default")}
			{:else}
				{@render row('Default agent', `${kind}-agent-none`, NO_DEFAULT_AGENT)}
			{/if}
		</dl>
		{#if restarts}
			<form
				class="mt-3 flex flex-wrap items-center gap-3"
				novalidate
				data-testid="{kind}-auto-restarts-form"
				onsubmit={(e) => {
					e.preventDefault();
					save();
				}}
			>
				<label class="text-muted" for="{kind}-auto-restarts-input">This project's limit</label>
				<input
					id="{kind}-auto-restarts-input"
					type="number"
					min="0"
					step="1"
					inputmode="numeric"
					class="w-24 rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50"
					value={typed}
					disabled={!settingsOn || busy}
					aria-invalid={invalid}
					data-testid="{kind}-auto-restarts-input"
					oninput={(e) => (typed = e.currentTarget.value)}
				/>
				<button
					type="submit"
					class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
					disabled={!settingsOn || busy}
					data-testid="{kind}-auto-restarts-save">Save</button
				>
				{#if restarts.source === 'project'}
					<button
						type="button"
						class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
						disabled={!settingsOn || busy}
						data-testid="{kind}-auto-restarts-unset"
						onclick={() => void write({ unset: [AUTO_RESTARTS_KEY] })}>Use the host's</button
					>
				{/if}
				{#if busy}
					<span class="text-xs text-muted" data-testid="{kind}-auto-restarts-pending">
						Saving…
					</span>
				{/if}
			</form>
			{#if said?.refusal}
				<div class="mt-1" data-testid="{kind}-auto-restarts-said">
					<Refusal
						refusal={said.refusal}
						settings={settingsOn}
						onEnded={(_, end) => {
							if (end.state !== 'passed') return;
							said = null;
							onsaved?.();
						}}
					/>
				</div>
			{:else if said}
				<p
					class="mt-1 text-xs {said.ok ? 'text-good' : 'text-danger'}"
					role={said.ok ? 'status' : 'alert'}
					data-testid="{kind}-auto-restarts-said"
				>
					<LogText text={said.text} newTab />
				</p>
			{/if}
		{/if}
		<p class="mt-3 text-muted" data-testid="{kind}-auto-restarts-help">
			<code>{AUTO_RESTARTS_KEY}</code> is how many times in a row flai serve restarts a story's
			agent on its own after it ends with its story in progress. 0 turns restarts off. This
			project's value in <code>system-flow.yaml</code> wins over the host's. The host's, set with
			<code class="rounded bg-ground px-1 text-ink">{HOST_RESTARTS_SET_N}</code>, is the fallback.
			With neither, it is 2. Save writes this project's value with
			<code class="rounded bg-ground px-1 text-ink">{PROJECT_RESTARTS_SET}</code> and commits it.
		</p>
		<p class="mt-1 text-muted">
			The harness and model are the project's default agent's, which the
			<a class="underline" href={agentsPage}>Agents settings page</a> sets.
		</p>
	{:else if sub}
		<dl class="mt-1 space-y-0.5">
			{@render row('Role', `${kind}-role`, sub.role)}
			{@render row('Harness', `${kind}-harness`, sub.settings.harness ?? AS_STORY_AGENT)}
			{@render row('Model', `${kind}-model`, sub.settings.model ?? AS_STORY_AGENT)}
		</dl>
		<p class="mt-3 text-muted">
			The <code>{sub.role}</code> role of the project's default agent sets them; with none set, the
			{lower} runs in the story's agent's session, on its harness and model. The
			<a class="underline" href={agentsPage}>Agents settings page</a> sets them.
		</p>
	{/if}
	{@render settingsOff()}
{/snippet}

<AgentPage
	{kind}
	title={view.title}
	{intro}
	action={AGENT_ACTION}
	enabled={view.agent_action.enabled}
	{gate}
	on={starts}
	activity={view.activity}
	page={view.activity_page}
	{onpage}
	{runs}
	stream={(run) => ({ story: run.story })}
	{error}
	{settings}
	{currentFields}
	{runHead}
	{runCells}
	beforeActivity={runsUnderway}
	tabs={sub ? [{ id: 'stories', label: 'Stories', panel: storiesPanel }] : []}
	onactionon={() => {
		void loadTiles();
		onchanged?.();
	}}
/>
