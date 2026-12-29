<script lang="ts">
	// A refusal of the host API (S-1036, ADR-0402), in place of the command a page showed: flai's
	// message without the sentence that gives the enable command, then what resolves it. Its actions
	// through Actions, such as a Turn on while the settings host action is on. For a host action that
	// is off, refused by a flai older than S-1035 with only the command, that this flai cannot turn
	// it on from the dashboard, and Upgrade flai through UpgradeNotice. For a step kept to a shell,
	// alone or under the actions, such as a host action turned on only there or a provider's key, that
	// it is, the guide's reason, and Why, a link to the operators guide's section (I-0562). Otherwise
	// the message alone. It never shows a command to type.
	import { resolve } from '$app/paths';
	import type { Action, RunEnd } from '$lib/actions';
	import { projectState } from '$lib/project.svelte';
	import { projectHref } from '$lib/projectlinks';
	import { SHELL_GUIDE, refusalCase, type Refusal } from '$lib/refusal';
	import Actions, { SHELL_ONLY } from './Actions.svelte';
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

	/** What stays in a shell: the host action, another way beside a button here or the page's own, or the step itself. */
	const shellOnly = $derived(
		refusal.action
			? 'host action is turned on only in a shell on the host.'
			: kind === 'actions' || refusal.another
				? 'Another way stays in a shell on the host.'
				: 'This step stays in a shell on the host.'
	);

	/** The guide's section as a link in this project: its document's page, then its heading. */
	function guideHref(guide: string): string {
		const [path, heading] = guide.split('#');
		const page = projectHref(resolve('/docs/[...path]', { path }), projectState.current);
		return heading ? `${page}#${heading}` : page;
	}
</script>

<div class="flex flex-col items-start gap-1 text-xs" role="alert" data-testid="refusal">
	{#if refusal.message}
		<p class="text-danger" data-testid="refusal-message">{refusal.message}</p>
	{/if}
	{#if kind === 'actions'}
		<Actions actions={refusal.actions} {settings} {onEnded} />
	{:else if kind === 'upgrade'}
		<div data-testid="refusal-upgrade">
			<UpgradeNotice need={{ what }} {host} {settings} />
		</div>
	{/if}
	{#if kind === 'shell-only' || (kind === 'actions' && refusal.guide)}
		<p class="text-muted" data-testid="refusal-shell-only">
			{#if refusal.action}
				The <code class="rounded bg-ground px-1 text-ink">{refusal.action}</code>
			{/if}
			{shellOnly}
			{#if refusal.reason}
				<span data-testid="refusal-reason">{refusal.reason}</span>
			{/if}
			<!-- eslint-disable svelte/no-navigation-without-resolve -- the path is resolve()d; the rule does not follow the project and hash added to it -->
			<a class="underline" href={guideHref(refusal.guide ?? SHELL_GUIDE)} data-testid="refusal-why"
				>Why</a
			>
			<!-- eslint-enable svelte/no-navigation-without-resolve -->
		</p>
	{/if}
</div>
