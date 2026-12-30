<script lang="ts">
	// Who is working on what (S-0042), from the narratives, and since S-0142 what each story's agent
	// is saying and doing: a card whose story has had an agent flai serve started shows its stream,
	// open while the agent runs, and an agent at work on a story with no narrative yet gets a card of
	// its own. Since S-0170 each agent that runs, or waits for an answer, has Stop, which says what
	// stopping does and has flai stop it once the operator confirms. Since S-0669 (I-0278) a story's
	// agent that failed or was stopped has Retry there instead, under the rule the story page and the
	// card's menu share, which hides once pressed for that run until flai refuses. A log path in an
	// agent's why or in flai's refusal links the log page (S-0785). Under a refused Retry's words,
	// Refusal draws what resolves it: the buttons flai names, but a start of the agent, which Retry is,
	// and, for a step kept to a shell, the operators guide's reason and Why (I-0562).
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import { age } from '$lib/age';
	import { localTime } from '$lib/localtime';
	import { activityLine, retryable, stoppable, type StoryActivity } from '$lib/activity';
	import type { Flow } from '$lib/lanes';
	import type { RunEnd } from '$lib/actions';
	import { refusalParts, startsAgentOf, withoutSteps, type RefusalParts } from '$lib/refusal';
	import { SHELL_ONLY } from './Actions.svelte';
	import AgentDot from './AgentDot.svelte';
	import AgentStopConfirm from './AgentStopConfirm.svelte';
	import AgentStream from './AgentStream.svelte';
	import LogText from './LogText.svelte';
	import Refusal from './Refusal.svelte';

	type Stream = {
		stream: string;
		title: string;
		agent: string;
		session: string;
		updated: string;
		age_seconds: number;
		status: string;
		blocked: boolean;
		task?: { id: string; title: string };
		last_log?: { at: string; text: string };
		path: string;
	};
	let {
		streams,
		flow,
		agents = {},
		canStop = false,
		writable = false,
		onstopped,
		onretried
	}: {
		streams: Stream[];
		/** The board's lanes and moves (S-0758): which stories' states Retry is offered in. */
		flow: Flow;
		agents?: Record<string, StoryActivity>;
		/** Whether the operator may stop an agent here: the agent host action is on. */
		canStop?: boolean;
		/** Whether the operator may write, as /api/board says. */
		writable?: boolean;
		/** Told the story whose agent flai stopped. */
		onstopped?: (story: string) => void;
		/** Told the story whose agent Retry asked flai to start again, whatever flai answered. */
		onretried?: (story: string) => void;
	} = $props();

	// The run Retry was pressed for, per story: its button stays hidden while flai has it.
	let retried = $state<Record<string, string>>({});
	let retryErrors = $state<Record<string, RefusalParts>>({});
	const canRetry = (s: Stream, a: StoryActivity) =>
		retryable(a, canStop, s.status, writable, flow) && retried[s.stream] !== a.run.started;

	async function retry(id: string, started: string) {
		retried[id] = started;
		delete retryErrors[id];
		let error: RefusalParts | null = null;
		try {
			const r = await api(`/api/items/${id}/agent`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ action: 'restart' })
			});
			if (!r.ok) {
				const body: unknown = await r.json().catch(() => null);
				error = refusalParts(body, `the agent could not be restarted (${r.status})`, SHELL_ONLY);
			}
		} catch (e) {
			error = { message: e instanceof Error ? e.message : String(e) };
		}
		if (error) {
			retryErrors[id] = error;
			delete retried[id];
		}
		onretried?.(id);
	}

	/** What a refused Retry of id's draws under its words: no start of the agent, Retry's own step. */
	const refusedRest = (id: string) =>
		withoutSteps(retryErrors[id]?.rest, (a) => startsAgentOf(a, id), SHELL_ONLY);

	/** An action of id's refusal ended: one that passed may have changed its agent, so read them. */
	function resolved(id: string, end: RunEnd) {
		if (end.state === 'passed') onretried?.(id);
	}

	// The story whose agent the operator asked to stop, while the confirmation is open.
	let stopping = $state<string | null>(null);
	let stopError = $state<string | null>(null);
	const stopActivity = $derived(stopping ? agents[stopping] : undefined);

	function askStop(id: string) {
		stopping = id;
		stopError = null;
	}
	async function stop() {
		const id = stopping;
		if (!id) return;
		try {
			const r = await api(`/api/items/${id}/agent`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ action: 'stop' })
			});
			if (!r.ok) {
				const body = (await r.json().catch(() => ({}))) as { error?: string };
				stopError = body.error ?? `the agent could not be stopped (${r.status})`;
				return;
			}
		} catch (e) {
			stopError = e instanceof Error ? e.message : String(e);
			return;
		}
		stopping = null;
		onstopped?.(id);
	}

	const live = (a: StoryActivity | undefined) => a?.state === 'working' || a?.state === 'waiting';
	// An agent that has started, which a held story's stand-in run has not.
	const ran = (a: StoryActivity | undefined): a is StoryActivity => !!a?.run.started;
	const unnarrated = $derived(
		Object.entries(agents)
			.filter(([id, a]) => ran(a) && live(a) && !streams.some((s) => s.stream === id))
			.sort(([a], [b]) => a.localeCompare(b))
	);
</script>

{#if !streams.length && !unnarrated.length}
	<p class="text-sm text-muted">No active streams: no story has an open narrative.</p>
{/if}
<ul class="space-y-3">
	{#each streams as s (s.stream)}
		<li class="rounded border border-line bg-surface p-3 text-sm">
			<div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
				<a class="font-mono font-medium underline" href={resolve('/items/[id]', { id: s.stream })}
					>{s.stream}</a
				>
				<span class="min-w-0 flex-1">{s.title}</span>
				<span class="rounded border border-line px-2 py-0.5 text-xs">{s.status}</span>
				{#if s.blocked}<span class="text-xs font-semibold text-danger">BLOCKED</span>{/if}
			</div>
			<dl class="mt-2 grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1 text-xs">
				<dt class="text-muted">agent</dt>
				<dd>
					{s.agent || 'unknown'}{#if s.session}<span class="text-muted"
							>&nbsp;· session {s.session}</span
						>{/if}
				</dd>
				<dt class="text-muted">last wrote</dt>
				<dd title={localTime(s.updated)}>{age(s.age_seconds)} ago</dd>
				<dt class="text-muted">task</dt>
				<dd>
					{#if s.task}<a class="underline" href={resolve('/items/[id]', { id: s.task.id })}
							>{s.task.id}</a
						>
						{s.task.title}{:else}<span class="text-muted">none in progress</span>{/if}
				</dd>
				<dt class="text-muted">last log</dt>
				<dd class="whitespace-pre-wrap">
					{#if s.last_log}<span class="text-muted">{localTime(s.last_log.at)}</span>
						<LogText text={s.last_log.text} />{:else}<span class="text-muted">nothing logged</span
						>{/if}
				</dd>
			</dl>
			<p class="mt-2 text-xs">
				<a class="underline" href={resolve('/docs/[...path]', { path: s.path })}>narrative</a>
			</p>
			{#if ran(agents[s.stream])}
				{@const a = agents[s.stream]}
				<p class="mt-2 flex items-center gap-2 text-xs">
					<AgentDot activity={a} />
					<span class="text-muted"><LogText text={activityLine(a)} /></span>
					{#if canStop && stoppable(a)}{@render stopButton(
							s.stream
						)}{:else if canRetry(s, a)}<button
							type="button"
							class="ml-auto rounded border border-line px-2 py-0.5 text-xs"
							onclick={() => retry(s.stream, a.run.started)}
							data-testid="agent-retry">Retry</button
						>{/if}
				</p>
				{#if retryErrors[s.stream]}
					{@const rest = refusedRest(s.stream)}
					<p class="mt-1 text-xs text-warn" data-testid="agent-retry-error">
						<LogText text={retryErrors[s.stream].message} />
					</p>
					{#if rest}
						<div class="mt-1">
							<Refusal refusal={rest} onEnded={(_, end) => resolved(s.stream, end)} />
						</div>
					{/if}
				{/if}
				<AgentStream story={s.stream} started={a.run.started} open={live(a)} log={a.run.log} />
			{/if}
		</li>
	{/each}
	{#each unnarrated as [id, a] (id)}
		<li class="rounded border border-line bg-surface p-3 text-sm" data-testid="unnarrated">
			<div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
				<a class="font-mono font-medium underline" href={resolve('/items/[id]', { id })}>{id}</a>
				<span class="min-w-0 flex-1 text-muted">no narrative yet</span>
			</div>
			<p class="mt-2 flex items-center gap-2 text-xs">
				<AgentDot activity={a} />
				<span class="text-muted"><LogText text={activityLine(a)} /> · {a.run.agent}</span>
				{#if canStop && stoppable(a)}{@render stopButton(id)}{/if}
			</p>
			<AgentStream story={id} started={a.run.started} log={a.run.log} />
		</li>
	{/each}
</ul>

{#snippet stopButton(id: string)}
	<button
		type="button"
		class="ml-auto rounded border border-danger px-2 py-0.5 text-xs text-danger"
		onclick={() => askStop(id)}
		data-testid="agent-stop">Stop</button
	>
{/snippet}

{#if stopping && stopActivity}
	<AgentStopConfirm
		story={stopping}
		activity={stopActivity}
		status={streams.find((s) => s.stream === stopping)?.status}
		error={stopError}
		onconfirm={stop}
		oncancel={() => (stopping = null)}
	/>
{/if}
