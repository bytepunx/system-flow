<script lang="ts">
	// A refusal of the host API (S-1036, ADR-0402), in place of the command a page showed: flai's
	// message without the sentence that gives the enable command, with each artifact ID and log path it
	// names as a link, through LogText (S-1083), then what resolves it. Its actions through Actions,
	// such as a Turn on while the settings host action is on. For a host action that is off, refused by
	// a flai older than S-1035 with only the command, that this flai cannot turn it on from the
	// dashboard, and Upgrade flai through UpgradeNotice. For a step kept to a shell, alone or under the
	// actions, such as a host action turned on only there or a provider's key, that it is, the guide's
	// reason, and Why, through ShellStep (I-0562). Otherwise the message alone. It never shows a
	// command to type.
	import type { Action, RunEnd } from '$lib/actions';
	import { refusalCase, type Refusal } from '$lib/refusal';
	import Actions, { SHELL_ONLY } from './Actions.svelte';
	import LogText from './LogText.svelte';
	import ShellStep from './ShellStep.svelte';
	import UpgradeNotice from './UpgradeNotice.svelte';

	let {
		refusal,
		settings,
		host,
		onEnded
	}: {
		refusal: Refusal;
		/** Whether the settings host action is on, passed to Actions; read by it when not given. */
		settings?: boolean | null;
		/** Whether the host host action is on, passed to UpgradeNotice; read by it when not given. */
		host?: boolean | null;
		/** Told each action's outcome once its run ends, a Turn on's apart. */
		onEnded?: (action: Action, end: RunEnd) => void;
	} = $props();

	const kind = $derived(refusalCase(refusal, SHELL_ONLY));
	const what = $derived(
		`turn the ${refusal.action} host action on${refusal.hostwide ? ' for every project' : ''} from the dashboard`
	);
</script>

<div class="flex flex-col items-start gap-1 text-xs" role="alert" data-testid="refusal">
	{#if refusal.message}
		<p class="text-danger" data-testid="refusal-message"><LogText text={refusal.message} /></p>
	{/if}
	{#if kind === 'actions'}
		<Actions actions={refusal.actions} {settings} {onEnded} />
	{:else if kind === 'upgrade'}
		<div data-testid="refusal-upgrade">
			<UpgradeNotice need={{ what }} {host} {settings} />
		</div>
	{/if}
	{#if kind === 'shell-only' || (kind === 'actions' && refusal.guide)}
		<ShellStep
			action={refusal.action}
			reason={refusal.reason}
			guide={refusal.guide}
			another={kind === 'actions' || refusal.another}
		/>
	{/if}
</div>
