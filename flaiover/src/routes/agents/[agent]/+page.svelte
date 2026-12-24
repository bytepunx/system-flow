<script lang="ts">
	// /agents/<name> (S-0950): the story's agent's, the explorer's, or the verifier's page, read from
	// /api/agents/<name>. The story agent's is asked again when flai serve says an agent started or
	// ended, which changes no file, when a work item or a thread changes, which changes how a story's
	// agent stands, and every 15 seconds while a run is under way, since an agent ends without
	// changing a file; every page is asked again when system-flow.yaml changes, which sets the
	// settings they show. A reload that fails says so above what was last shown. Its log is read a
	// page at a time, first at the page size kept for the session; every reload asks the page asked
	// last, and another agent starts again at its first page. A setting saved from the page, or a
	// passing Turn on of the agent host action, asks it again at once.
	import { untrack } from 'svelte';
	import { api } from '$lib/api';
	import { debounced, follow, listen } from '$lib/events';
	import StoryAgentsPage from '$lib/components/StoryAgentsPage.svelte';
	import { STORY_AGENT_TITLES, type StoryAgentsView } from '$lib/storyagents';
	import { activityQuery, currentRun, keptPageSize } from '$lib/strategic';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const name = $derived(data.agent);
	const title = $derived(STORY_AGENT_TITLES[name]);

	let view = $state<StoryAgentsView | null>(null);
	let error = $state<string | null>(null);
	/** The page of the log asked for, at the size kept for the session; a reload asks it again. */
	let asked = $state({ page: 1, size: keptPageSize() });

	async function load(wanted: string) {
		try {
			const r = await api(`/api/agents/${wanted}${activityQuery(asked)}`);
			const body = await r.json().catch(() => ({}));
			if (wanted !== name) return;
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			view = body as StoryAgentsView;
			error = null;
		} catch (e) {
			if (wanted === name) error = e instanceof Error ? e.message : String(e);
		}
	}

	$effect(() => {
		const wanted = name;
		return untrack(() => {
			view = null;
			error = null;
			asked = { page: 1, size: keptPageSize() };
			void load(wanted);
			const again = debounced(() => void load(wanted));
			const stops = [
				follow(['project'], () => again()),
				// a sub-agent's page shows no run: only the story agent's follows the agents
				...(wanted === 'story-agent'
					? [follow(['item', 'thread'], () => again()), listen({ agent: () => again() })]
					: [])
			];
			return () => {
				for (const stop of stops) stop();
				again.stop();
			};
		});
	});

	/** Whether a story's agent runs now, which no file says when it ends. */
	const running = $derived(view?.name === 'story-agent' && currentRun(view.runs) !== null);
	$effect(() => {
		if (!running) return;
		const wanted = untrack(() => name);
		const t = setInterval(() => void load(wanted), 15000);
		return () => clearInterval(t);
	});
</script>

<svelte:head><title>{title} · flaiover</title></svelte:head>

<!-- before the first load, the page's own heading; after it, the agent page's header -->
{#if view}
	<StoryAgentsPage
		{view}
		{error}
		onpage={(a) => {
			asked = a;
			void load(name);
		}}
		onsaved={() => void load(name)}
		onchanged={() => void load(name)}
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
