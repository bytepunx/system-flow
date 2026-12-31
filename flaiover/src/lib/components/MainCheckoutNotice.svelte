<script lang="ts">
	// At the top of the board: the project's main checkout is not on main, or a rebase or a merge
	// waits there (S-1096, ADR-0429), so that accepted work does not go on landing on another branch
	// unseen, as it did in I-0490's second instance. It names the branch and main, says what goes
	// where until it is put back, and links the page that puts it back, Ops › Main checkout. It shows
	// nothing while the checkout is on main with nothing waiting, while flai cannot tell which branch
	// is main, and while the state cannot be read. It holds nothing: the page's buttons act.
	import { resolve } from '$app/paths';
	import type { MainStatus } from '$lib/checkout';
	import { projectState } from '$lib/project.svelte';
	import { projectHref } from '$lib/projectlinks';
	import LogText from './LogText.svelte';

	let {
		status
	}: {
		/** main.status, or null while it could not be read. */
		status: MainStatus | null;
	} = $props();

	const off = $derived(!!status && !!status.main && !status.on_main);
	const waits = $derived(
		status?.rebase ? 'A rebase waits' : status?.merge ? 'A merge waits' : null
	);
	const href = $derived(projectHref(resolve('/ops/checkout'), projectState.current));
</script>

{#if status && (off || waits)}
	<div
		class="mb-3 rounded border border-warn bg-warn-soft p-2 text-sm text-warn"
		role="status"
		data-testid="main-checkout-notice"
	>
		{#if off}
			<p>
				The main checkout is on {#if status.checked}<b><LogText text={status.checked} /></b
					>{:else}no branch{/if}, not on <b>{status.main}</b>. Accepted work lands where it is until
				it is put back.
			</p>
		{/if}
		{#if waits}
			<p>
				{waits} in the main checkout, and nothing lands there until it is finished or abandoned.
			</p>
		{/if}
		<!-- eslint-disable svelte/no-navigation-without-resolve -- the path is resolve()d; only ?project= is added -->
		<a class="underline" {href} data-testid="main-checkout-link">Main checkout</a>
		<!-- eslint-enable svelte/no-navigation-without-resolve -->
	</div>
{/if}
