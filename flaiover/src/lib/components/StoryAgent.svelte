<script lang="ts">
	// What the agent flai started for this story is doing (S-0104): the card's indicators, with the
	// harness, the model, when it started, and why it waits or failed. It asks flai again when the
	// project's files change, when flai serve says the story's agent started or ended (S-0154), and,
	// while the agent runs, now and then, for a flai that does not say so. Nothing shows for a story no agent was started for. For a story in ready or
	// in progress whose agent dropped or failed, Retry, at the top right, has flai start a new one
	// (S-0116), and hides once pressed until flai refuses or that one fails too (S-0118). For a story
	// in ready that has had no agent, Start agent has flai start it now, and the panel says why flai
	// serve has not (S-0115). For a story in ready that another's claim holds, it gives flai's reason
	// with each story it names linked, whether or not the agent action is on, and hands the hold to
	// the page for its header (S-0129). Start agent and Retry override a hold, as on the host. For a
	// story in progress that this host has had no agent for, begun on another host or outside flai
	// serve, it says by whom, where, and when, and Start agent has flai restart it here (S-0177). An agent
	// that waits on other stories' agents' replies rather than the operator names those stories, linked
	// (S-0335). Once the agent has started, its stream, as the Activity page shows it, is below, open
	// while the agent runs (S-0541). A refusal or a waiting reason that names a Configuration page by
	// its /settings path links it, so the operator goes to the setting it lacks (ADR-0261). An agent
	// whose start waits for the image job that makes its agent images says it waits for its image,
	// not that it failed, and one whose start failed after that job gives flai's cause, each with the
	// job linked on the Agent images page (S-0757). Each log path flai names, the failed run's
	// output among them, links the log page, so the operator reads it here (S-0785). The steps a
	// waiting reason or a failed start names are buttons under its words, to a writer; a failed or
	// finished agent's story gives its waiting reason too, under the agent's line. One step has one
	// button, so Retry and Start agent stand in for the actions that do the same (S-1072). Under the
	// words of a refused Start agent or Retry, Refusal draws what else resolves it: the steps flai names
	// that no button here does yet, and, for a step kept to a shell, the operators guide's reason and
	// Why (I-0562). A refusal stays when flai no longer shows the story's agent, as when the agent host
	// action was turned off after the page loaded, and goes once flai says the action is on again
	// (S-1159). The thread a waiting agent asked in and each conversation it waits in link where
	// they lead, as the stories it waits on do (S-1053).
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { follow, listen } from '$lib/events';
	import { localTime } from '$lib/localtime';
	import { resolve } from '$app/paths';
	import {
		activityLine,
		anyRunning,
		reasonParts,
		retryable,
		startable,
		startableHere,
		storyActivity,
		waitingReason,
		type Hold,
		type HostAgent,
		type StoryActivity
	} from '$lib/activity';
	import { actionsOf, type Action, type RunEnd } from '$lib/actions';
	import type { Flow } from '$lib/lanes';
	import { isClosed } from '$lib/workflow';
	import { roleRunsByItem } from '$lib/indicators';
	import { refusalParts, startsAgentOf, withoutSteps, type RefusalParts } from '$lib/refusal';
	import Actions, { SHELL_ONLY } from './Actions.svelte';
	import AgentDot from './AgentDot.svelte';
	import AgentStream from './AgentStream.svelte';
	import { imageJobAnchor } from './ImageJob.svelte';
	import IdLink from './IdLink.svelte';
	import LogLink from './LogLink.svelte';
	import Refusal from './Refusal.svelte';

	let {
		story,
		flow,
		status: storyStatus = '',
		writable = false,
		onhold,
		onactivity
	}: {
		story: string;
		/** The board's lanes and moves (S-0758): which states the agent may be started or retried in,
		 * and which are closed. */
		flow: Flow;
		status?: string;
		writable?: boolean;
		/** Told the story's hold each time it changes, undefined once it clears. */
		onhold?: (hold: Hold | undefined) => void;
		/** Told what the story's agent is doing each time it changes, for its threads (S-0154). */
		onactivity?: (activity: StoryActivity | undefined) => void;
	} = $props();
	let status = $state<HostAgent | null>(null);
	let acting = $state<'start' | 'restart' | null>(null);
	let refused = $state<({ story: string; action: 'start' | 'restart' } & RefusalParts) | null>(
		null
	);
	// the page keeps this pane from one story to the next: a refusal is not another story's
	const actError = $derived(refused?.story === story ? refused : null);
	// The failed run Retry was pressed for: the button stays hidden while flai has it.
	let retried = $state<string | null>(null);

	// flai leaves a finished story's runs out unless asked for them (S-0611); an archived story is
	// closed too
	const finished = $derived(isClosed(flow, storyStatus));

	async function ask(closed = finished) {
		try {
			const r = await api(closed ? '/api/host-agent?finished=1' : '/api/host-agent');
			if (!r.ok) return;
			const next: HostAgent = await r.json();
			// the action is on again, which is what a refusal with it off asked for (S-1159)
			if (status?.enabled === false && next.enabled) refused = null;
			status = next;
		} catch {
			// keep what we had
		}
	}
	// first, and again whenever the story's state closes or reopens, as when the page's flow
	// arrives after the panel
	$effect(() => {
		void ask(finished);
	});
	onMount(() => {
		// flai serve says when this story's agent starts or ends, which changes no file (S-0154); what
		// it is doing is read from the work items and the threads it asks in (S-0161)
		const stopItems = follow(['item', 'thread'], () => void ask());
		const stopAgent = listen({
			agent: (s) => {
				if (s === story) void ask();
			}
		});
		return () => {
			stopItems();
			stopAgent();
		};
	});
	$effect(() => {
		if (!anyRunning(status)) return;
		const t = setInterval(() => void ask(), 15000);
		return () => clearInterval(t);
	});

	const activity = $derived(storyActivity(status)[story]);
	// The role runs under way on the story, such as the planner's, beside its agent's (S-0874).
	const roles = $derived(roleRunsByItem(status?.state?.roles)[story]);
	$effect(() => {
		onhold?.(activity?.hold);
	});
	$effect(() => {
		onactivity?.(activity);
	});
	// The image job a start waits for, with no process yet, and one whose start failed after it,
	// the job's cause or another's (S-0757): each is said with a link to the job.
	const imageHeld = $derived(
		activity?.state === 'waiting' && activity.run.image_held ? activity.run.image_job : undefined
	);
	const imageFailed = $derived(
		activity?.state === 'failed' && activity.run.error ? activity.run.image_job : undefined
	);
	// A held story's run is flai's stand-in when it never had an agent, and one held on its image
	// job has no process yet: neither has started.
	const started = $derived(!!activity?.run.started && !imageHeld);
	const live = $derived(activity?.state === 'working' || activity?.state === 'waiting');
	// The rules are the card menu's too (S-0202); Retry hides once pressed for that run.
	const mayRetry = $derived(retryable(activity, !!status?.enabled, storyStatus, writable, flow));
	const canRetry = $derived(mayRetry && activity?.run.started !== retried);
	// A ready story no agent was started for; flai says why not when it refuses.
	const canStart = $derived(startable(activity, !!status?.enabled, storyStatus, writable, flow));
	// A story in progress begun with no agent of this host's: flai serve agent restart starts one.
	const canStartHere = $derived(
		startableHere(activity, !!status?.enabled, storyStatus, writable, flow)
	);
	// Why flai serve has not started it, or not another after one that failed or finished.
	const reason = $derived(waitingReason(status, story));
	const ended = $derived(activity?.state === 'failed' || activity?.state === 'worked');

	const startsAgent = (a: Action) => startsAgentOf(a, story);
	/** What an action does, the same for two that do one thing: either start of the story's agent is. */
	const stepOf = (a: Action) =>
		startsAgent(a) ? 'agent' : `${a.method} ${JSON.stringify(a.params)}`;
	// The page's own button starts the agent, so no action does: Retry counts while it is hidden for
	// having been pressed, or the same step would take its place.
	const ownStart = $derived(mayRetry || canStart || canStartHere);
	const besideOwn = (actions: Action[]) => actions.filter((a) => !(ownStart && startsAgent(a)));

	const runActions = $derived(
		activity?.state === 'failed' ? besideOwn(actionsOf(activity.run.actions)) : []
	);
	const reasonActions = $derived.by(() => {
		const drawn = runActions.map(stepOf);
		return besideOwn(reason?.actions ?? []).filter((a) => !drawn.includes(stepOf(a)));
	});
	// A failed run's line says what a reason does whose every step has its button already.
	const repeated = $derived(
		activity?.state === 'failed' && !!reason?.actions.length && !reasonActions.length
	);
	// A held story's reason is its hold's, so the waiting reason and its buttons are not drawn.
	const reasonDrawn = $derived(!activity || (ended && !repeated));

	// What a refused start draws under its words: the refusal without the steps that have a button
	// here already, a failed run's own among them; nothing when no more is left.
	const refusedRest = $derived.by(() => {
		const drawn = [...runActions, ...(reasonDrawn ? reasonActions : [])].map(stepOf);
		const has = (a: Action) => (ownStart && startsAgent(a)) || drawn.includes(stepOf(a));
		return withoutSteps(actError?.rest, has, SHELL_ONLY);
	});

	/** An action that passed may have changed what the agent does or why the story waits. */
	function onActionEnded(_: Action, end: RunEnd) {
		if (end.state === 'passed') void ask();
	}

	async function act(action: 'start' | 'restart') {
		if (acting) return;
		acting = action;
		refused = null;
		const asked = story;
		if (action === 'restart') retried = activity?.run.started ?? null;
		try {
			const r = await api(`/api/items/${asked}/agent`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ action })
			});
			if (!r.ok) {
				const body: unknown = await r.json().catch(() => null);
				refused = {
					story: asked,
					action,
					...refusalParts(body, `the agent could not be ${action}ed`, SHELL_ONLY)
				};
			}
		} catch (e) {
			refused = { story: asked, action, message: e instanceof Error ? e.message : String(e) };
		}
		if (refused) retried = null;
		acting = null;
		await ask();
	}
</script>

{#snippet linked(reason: string)}{#each reasonParts(reason) as part, i (i)}{#if part.id}<IdLink
				id={part.id}
			/>{:else if part.page}<a
				class="underline"
				href={resolve('/settings/[page]', { page: part.page })}
				data-testid="story-agent-settings-link">{part.text}</a
			>{:else if part.log}<LogLink path={part.log} />{:else}{part.text}{/if}{/each}{/snippet}

{#snippet refusal(testid: string)}
	{#if actError}
		<p class="mt-1 text-xs text-warn" data-testid={testid}>
			{@render linked(actError.message)}
		</p>
		{#if refusedRest}
			<div class="mt-1"><Refusal refusal={refusedRest} onEnded={onActionEnded} /></div>
		{/if}
	{/if}
{/snippet}

{#snippet imageJob(id: string)}<a
		class="underline"
		href="{resolve('/ops/images')}#{imageJobAnchor(id)}"
		data-testid="story-agent-image-job">the image job {id}</a
	>{/snippet}

{#snippet steps(actions: Action[])}
	{#if writable && actions.length}
		<!-- keyed by the story and its run, as the page keeps this pane from one story to the next: a
		     button's outcome is not another story's, nor a newer run's -->
		{#key `${story} ${activity?.run.started}`}
			<div class="mt-1 text-xs"><Actions {actions} onEnded={onActionEnded} /></div>
		{/key}
	{/if}
{/snippet}

{#if activity}
	<section class="rounded border border-line bg-surface p-3" data-testid="story-agent">
		<div class="mb-2 flex items-center gap-2">
			<h2 class="flex items-center gap-2 font-medium"><AgentDot {activity} {roles} /> Agent</h2>
			{#if canRetry}
				<button
					class="ml-auto rounded border border-line px-2 py-1 text-xs disabled:opacity-60"
					onclick={() => act('restart')}
					disabled={acting !== null}
					data-testid="story-agent-retry">Retry</button
				>
			{/if}
		</div>
		{#if activity.hold}
			<p class="text-xs" data-testid="story-agent-held">
				{@render linked(activity.hold.reason)}
			</p>
		{:else if imageHeld}
			<p class="text-xs" data-testid="story-agent-image-held">
				agent waiting for its image: {@render imageJob(imageHeld)} makes its agent images, and flai serve
				starts the agent once it passes.
			</p>
		{:else if imageFailed}
			<p class="text-xs" data-testid="story-agent-image-failed">
				agent could not be started after {@render imageJob(imageFailed)}: {@render linked(
					activity.run.error ?? ''
				)}
			</p>
		{:else}
			<p class="text-xs" data-testid="story-agent-line">
				{@render linked(activityLine(activity))}
			</p>
		{/if}
		{@render steps(runActions)}
		{#if reason && reasonDrawn}
			<p class="mt-1 text-xs" data-testid="story-agent-waiting">
				flai serve has started no other agent for this story: {@render linked(reason.why)}
			</p>
			{@render steps(reasonActions)}
		{/if}
		{#if started}
			<p class="mt-1 text-xs text-muted">
				{activity.run.agent}, started {localTime(activity.run.started)}{activity.run.ended
					? `, ended ${localTime(activity.run.ended)}`
					: ''}{activity.run.exit !== undefined && activity.run.exit !== null
					? ` (exit ${activity.run.exit})`
					: ''}
			</p>
		{/if}
		{#if activity.state === 'waiting' && activity.thread}
			<p class="mt-1 text-xs" data-testid="story-agent-asked">
				It asked in <IdLink id={activity.thread} />: answer it below and it goes on.
			</p>
		{/if}
		{#if activity.state === 'waiting' && activity.waits_on?.length}
			<!-- each story and each conversation it waits in links where it leads (S-1053) -->
			<p class="mt-1 text-xs" data-testid="story-agent-waits-on">
				It waits on {activity.waits_on.length === 1 ? 'the agent of' : 'the agents of'}
				{#each activity.waits_on as id, i (id)}{i ? ', ' : ''}<IdLink
						{id}
					/>{/each}{#each activity.conversations ?? [] as id, i (id)}{i ? ', ' : ' in '}<IdLink
						{id}
					/>{/each}: it goes on when one replies or writes to this story.
			</p>
		{/if}
		{#if activity.state === 'failed'}
			<p class="mt-1 text-xs text-muted" data-testid="story-agent-failed">
				{#if activity.run.log}Its output: <LogLink path={activity.run.log} />.{/if}
				Moving the story back to ready starts another, and so does changing its agent while it is in ready.
			</p>
		{/if}
		{#if actError?.action === 'restart'}
			{@render refusal('story-agent-retry-error')}
		{/if}
		{#if canStartHere}
			<button
				class="mt-2 rounded border border-line px-2 py-1 text-xs disabled:opacity-60"
				onclick={() => act('restart')}
				disabled={acting !== null}
				data-testid="story-agent-start">{acting === 'restart' ? 'Starting…' : 'Start agent'}</button
			>
		{/if}
		{#if canStart}
			<button
				class="mt-2 rounded border border-line px-2 py-1 text-xs disabled:opacity-60"
				onclick={() => act('start')}
				disabled={acting !== null}
				data-testid="story-agent-start">{acting === 'start' ? 'Starting…' : 'Start agent'}</button
			>
		{/if}
		{#if actError?.action === 'start'}
			{@render refusal('story-agent-start-error')}
		{/if}
		{#if started}
			<AgentStream {story} started={activity.run.started} open={live} log={activity.run.log} />
		{/if}
	</section>
{:else if canStart || actError}
	<section class="rounded border border-line bg-surface p-3" data-testid="story-agent">
		<h2 class="mb-2 font-medium">Agent</h2>
		<p class="text-xs" data-testid="story-agent-line">
			flai serve has started no {actError?.action === 'restart' ? 'other ' : ''}agent for this story{#if reason}:
				{@render linked(reason.why)}{:else}.{/if}
		</p>
		{@render steps(reasonActions)}
		{#if canStart}
			<button
				class="mt-2 rounded border border-line px-2 py-1 text-xs disabled:opacity-60"
				onclick={() => act('start')}
				disabled={acting !== null}
				data-testid="story-agent-start">{acting === 'start' ? 'Starting…' : 'Start agent'}</button
			>
		{/if}
		{@render refusal(
			actError?.action === 'restart' ? 'story-agent-retry-error' : 'story-agent-start-error'
		)}
	</section>
{/if}
