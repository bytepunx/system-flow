<script lang="ts">
	// The pages of the agents that work stories (S-0950), on the shared agent page: the story's
	// agent, and its explorer and verifier sub-agents, as /api/agents/<name> answers each. Its
	// Overview says what starts the agent: flai serve starts a story's agent while the agent host
	// action is on, and the story's agent starts a sub-agent; the story agent's adds the run under
	// way with its story and stream, and every run under way. Its Runs are each story's newest run,
	// with the story and how its agent stands; a sub-agent's Stories tab lists the stories whose runs
	// used it, none while flai records no sub-agent's use. Its Settings are shown, not changed: the
	// story agent's agent.auto_restarts with the command that sets it and the project's default
	// agent, a sub-agent's role's harness and model with a link to the Agents settings page that sets
	// them; while the settings host action is off, each says every change needs it and names the
	// command that turns it on. Its Activity is the log a page at a time; the caller fetches each
	// page.
	import { resolve } from '$app/paths';
	import { localTime } from '$lib/localtime';
	import { AGENT_ACTION, type StoryAgentRun, type StoryAgentsView } from '$lib/storyagents';
	import AgentPage from './AgentPage.svelte';
	import LogText from './LogText.svelte';

	let {
		view,
		error = null,
		onpage
	}: {
		/** What /api/agents/<name> answered for the agent. */
		view: StoryAgentsView;
		/** A reload that failed, said under the header above what was last shown. */
		error?: string | null;
		/** Asks for another page or page size of the log; the caller fetches it. */
		onpage: (asked: { page: number; size: number }) => void;
	} = $props();

	/** The command that sets agent.auto_restarts, run in a shell on the host. */
	const AUTO_RESTARTS_SET = 'flai serve agent set --auto-restarts <n>';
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
			? "flai serve starts a story's agent when its story enters ready, while the agent host action is on for the project."
			: `The story's agent starts the ${lower} as a sub-agent; flai serve starts it only by starting a story's agent, while the agent host action is on for the project.`
	);
	/** agent.auto_restarts as the page says it: its value, or that flai does not report it. */
	const autoRestarts = $derived(
		!story || story.settings.auto_restarts === null
			? "flai's host API does not report it"
			: String(story.settings.auto_restarts)
	);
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
		<code>system-flow.yaml</code>. flai records no sub-agent's runs yet.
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
				<ul class="mt-1 space-y-0.5">
					{#each sub.stories as id (id)}
						<li data-testid="{kind}-story">{@render itemLink(id)}</li>
					{/each}
				</ul>
			{:else if !sub.recorded}
				<p class="mt-1 text-muted" data-testid="{kind}-stories-unrecorded">
					flai records no sub-agent use yet, so no story's runs show the {lower} here.
				</p>
			{:else}
				<p class="mt-1 text-muted" data-testid="{kind}-stories-none">
					No story's runs have used the {lower}.
				</p>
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
		<p class="mt-3 text-warn" data-testid="{kind}-settings-off">
			Every change of these settings from the dashboard needs the settings host action, which is off
			for this project. On the host, in the project, run
			<code class="rounded bg-ground px-1 text-ink">{view.settings_action.command}</code>.
		</p>
	{/if}
{/snippet}

{#snippet settings()}
	<h2 class="font-semibold text-ink">Settings</h2>
	{#if story}
		{@const agent = story.settings.agent}
		<dl class="mt-1 space-y-0.5">
			{@render row('Automatic restarts', `${kind}-auto-restarts`, autoRestarts)}
			{#if agent}
				{@render row('Harness', `${kind}-harness`, agent.harness ?? 'not set')}
				{@render row('Model', `${kind}-model`, agent.model ?? "the harness's default")}
				{#if agent.provider}
					{@render row('Provider', `${kind}-provider`, agent.provider)}
				{/if}
			{:else}
				{@render row('Default agent', `${kind}-agent-none`, NO_DEFAULT_AGENT)}
			{/if}
		</dl>
		<p class="mt-3 text-muted" data-testid="{kind}-auto-restarts-help">
			<code>agent.auto_restarts</code> is how many times in a row flai serve restarts a story's
			agent on its own after it ends with its story in progress: 2 when unset, 0 for never, the same
			for every project on the host. Set it on the host with
			<code class="rounded bg-ground px-1 text-ink">{AUTO_RESTARTS_SET}</code>.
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
/>
