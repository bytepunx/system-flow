<script lang="ts">
	// A page's notice that a host action it needs is off for this project (ADR-0402 § 4): which host
	// action that is and, when the page says, what it would let the page do; then Actions' gate, the
	// same one Actions draws in an off action's place: a Turn on button, running settings.action,
	// while the settings host action is on; while it is off, the command that turns settings on in a
	// shell and the operators guide's reason; and for a host action turned on only in a shell, that
	// it is, with no Turn on. Once a Turn on passes, it says the host action is now on and tells the
	// page, which reads its state again. Whether settings is on is read of settings.get when the page
	// does not say, and only when the host action is not turned on only in a shell.
	import { SHELL_ONLY, hostActionGate, readSettingsOn } from './Actions.svelte';

	let {
		action,
		what,
		settings: given,
		onturnedon
	}: {
		/** The host action that is off, as flai names it: kluster, checks, orchestrate. */
		action: string;
		/** A sentence on what the host action would let the page do, drawn under the notice's first. */
		what?: string;
		/** Whether the settings host action is on for the project; read of settings.get when not given. */
		settings?: boolean | null;
		/** Called once a Turn on has passed, for the page to read its state again. */
		onturnedon?: () => void;
	} = $props();

	let asked = $state<boolean | null>(null);
	let turnedOn = $state(false);

	const settingsOn = $derived(given ?? asked);

	$effect(() => {
		if (given !== undefined || asked !== null || SHELL_ONLY.includes(action)) return;
		void readSettingsOn().then((v) => (asked = v));
	});
</script>

<!-- The host action's name, as code. -->
{#snippet named(h: string)}
	<code class="rounded bg-ground px-1 text-ink">{h}</code>
{/snippet}

<div class="flex flex-col items-start gap-1 text-xs" data-testid="host-action-notice">
	{#if turnedOn}
		<p class="text-good" role="status" data-testid="host-action-notice-on">
			The {@render named(action)} host action is now on for this project.
		</p>
	{:else}
		<p class="text-warn">The {@render named(action)} host action is off for this project.</p>
		{#if what}
			<p class="text-muted" data-testid="host-action-notice-what">{what}</p>
		{/if}
		{@render hostActionGate(action, settingsOn, () => {
			turnedOn = true;
			onturnedon?.();
		})}
	{/if}
</div>
