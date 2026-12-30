<script lang="ts">
	// One action a message carries, as a button (ADR-0402 § 5, The button): its label; after the
	// click, and the action's confirm question answered yes when it has one, its running state with
	// a link to where the run shows; then its outcome, done, or failed with the refusal's message,
	// the refusal's own actions, each a button of its own, such as a Turn on, and any step it names as
	// kept to a shell, with the guide's reason and Why (I-0562). A click while the run runs starts
	// nothing; after its outcome the button runs the action again. Leaving the page stops
	// following the run, which goes on. The question, the detail, and the reason link the artifact IDs
	// they name, through LogText (S-1083); a label, inside its button, stays text.
	import { onDestroy } from 'svelte';
	import { run, type Action, type RunEnd, type RunState } from '$lib/actions';
	import ActionButton from './ActionButton.svelte';
	import LogText from './LogText.svelte';
	import ShellStep from './ShellStep.svelte';

	let {
		action,
		onEnded
	}: {
		action: Action;
		/** Told the run's outcome, as when a Turn on passed and the action it turned on may show. */
		onEnded?: (end: RunEnd) => void;
	} = $props();

	let runState = $state<RunState>({ state: 'idle' });
	let asking = $state(false);
	let stop = () => {};

	const running = $derived(runState.state === 'running');

	function start() {
		asking = false;
		if (runState.state === 'running') return;
		stop();
		stop = run(action, (s) => {
			runState = s;
			if (s.state === 'passed' || s.state === 'failed') onEnded?.(s);
		});
	}

	function click() {
		if (runState.state === 'running') return;
		if (action.confirm) asking = true;
		else start();
	}

	onDestroy(() => stop());
</script>

<!-- Where the run shows, as lib/actions.ts names it. -->
{#snippet linkTo(link: string | undefined, text: string)}
	{#if link}
		<!-- eslint-disable svelte/no-navigation-without-resolve -- the link is lib/actions.ts's resolve()d path, or the page flai's run record names -->
		<a class="underline" href={link} data-testid="action-link">{text}</a>
		<!-- eslint-enable svelte/no-navigation-without-resolve -->
	{/if}
{/snippet}

<span class="inline-flex flex-col items-start gap-1" data-testid="action">
	{#if asking}
		<span class="flex flex-wrap items-center gap-2" data-testid="action-confirm">
			<LogText text={action.confirm ?? ''} />
			<button
				type="button"
				class="rounded border border-line-strong bg-surface px-2 py-0.5 text-ink"
				data-testid="action-confirm-yes"
				onclick={start}>{action.label}</button
			>
			<button
				type="button"
				class="rounded border border-line px-2 py-0.5 text-muted"
				data-testid="action-confirm-no"
				onclick={() => (asking = false)}>Cancel</button
			>
		</span>
	{:else}
		<button
			type="button"
			class="rounded border border-line-strong bg-surface px-2 py-0.5 text-ink disabled:opacity-50"
			data-testid="action-button"
			disabled={running}
			aria-busy={running}
			onclick={click}>{running ? `${action.label}…` : action.label}</button
		>
	{/if}
	{#if runState.state === 'running'}
		<span class="text-xs text-muted" role="status" data-testid="action-running">
			Running{#if runState.detail}: <LogText text={runState.detail} />{/if}.
			{@render linkTo(runState.link, 'Follow it')}
		</span>
	{:else if runState.state === 'passed'}
		<span class="text-xs text-good" role="status" data-testid="action-passed">
			Done{#if runState.detail}: <LogText text={runState.detail} />{/if}.
			{@render linkTo(runState.link, 'See it')}
		</span>
	{:else if runState.state === 'failed'}
		<span class="text-xs text-danger" role="alert" data-testid="action-failed">
			Failed: <LogText text={runState.reason} />
			{@render linkTo(runState.link, 'See it')}
		</span>
		{#if runState.actions?.length}
			<span class="flex flex-wrap gap-2" data-testid="action-refusal-actions">
				{#each runState.actions as a, i (`${i}:${a.method}:${a.label}`)}
					<ActionButton action={a} />
				{/each}
			</span>
		{/if}
		{#if runState.shell}
			<ShellStep {...runState.shell} another={!!runState.actions?.length} />
		{/if}
	{/if}
</span>
