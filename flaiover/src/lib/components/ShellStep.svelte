<script lang="ts">
	// A step kept to a shell on the host, in a refusal (I-0562): that the host action is turned on
	// only there, that the step stays there, or that another way does beside a button; the operators
	// guide's reason; and Why, a link to the guide's section in this project's documents. It never
	// shows a command to type.
	import { resolve } from '$app/paths';
	import { projectState } from '$lib/project.svelte';
	import { projectHref } from '$lib/projectlinks';
	import { SHELL_GUIDE } from '$lib/shellstep';

	let {
		action,
		reason,
		guide = SHELL_GUIDE,
		another = false
	}: {
		/** The host action turned on only in a shell, when the step is one's. */
		action?: string;
		reason?: string;
		guide?: string;
		/** Whether a button here, or the page's own, is a way of its own. */
		another?: boolean;
	} = $props();

	const what = $derived(
		action
			? 'host action is turned on only in a shell on the host.'
			: another
				? 'Another way stays in a shell on the host.'
				: 'This step stays in a shell on the host.'
	);

	/** The guide's section as a link in this project: its document's page, then its heading. */
	const href = $derived.by(() => {
		const [path, heading] = guide.split('#');
		const page = projectHref(resolve('/docs/[...path]', { path }), projectState.current);
		return heading ? `${page}#${heading}` : page;
	});
</script>

<span class="text-xs text-muted" data-testid="refusal-shell-only">
	{#if action}
		The <code class="rounded bg-ground px-1 text-ink">{action}</code>
	{/if}
	{what}
	{#if reason}
		<span data-testid="refusal-reason">{reason}</span>
	{/if}
	<!-- eslint-disable svelte/no-navigation-without-resolve -- the path is resolve()d; the rule does not follow the project and hash added to it -->
	<a class="underline" {href} data-testid="refusal-why">Why</a>
	<!-- eslint-enable svelte/no-navigation-without-resolve -->
</span>
