<script lang="ts">
	// The board's controls pane (S-0876): one framed section above the lanes that holds the legend,
	// the epic filter, the search box, and the host agent notice, and collapses to its heading by the caret beside
	// it. Open by default; the choice is kept per browser by $lib/boardcontrols.svelte.
	import type { Snippet } from 'svelte';
	import { boardControls, type BoardControls } from '$lib/boardcontrols.svelte';

	let { children, store = boardControls }: { children: Snippet; store?: BoardControls } = $props();

	const body = 'board-controls-body';
</script>

<section class="mb-3 rounded border border-line bg-surface p-2" data-testid="board-controls">
	<h2 class="text-sm">
		<button
			type="button"
			class="cursor-pointer font-semibold"
			aria-expanded={store.open}
			aria-controls={body}
			data-testid="board-controls-toggle"
			onclick={() => store.toggle()}
			><span aria-hidden="true" class="inline-block w-3 text-xs text-muted"
				>{store.open ? '▾' : '▸'}</span
			>Legend, filters, and agent activity</button
		>
	</h2>
	{#if store.open}
		<div id={body} class="mt-2">
			{@render children()}
		</div>
	{/if}
</section>
