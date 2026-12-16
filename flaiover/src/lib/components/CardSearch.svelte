<script lang="ts">
	// The board's search box (S-0971), below the epic filter: as the user types, the board shows only
	// the cards that hold every word of it, anywhere in their markdown. The text and the search are
	// $lib/boardsearch's; a search that fails hides nothing and says why here.
	import { boardSearch, type BoardSearch } from '$lib/boardsearch.svelte';

	let { search = boardSearch }: { search?: BoardSearch } = $props();
</script>

<div class="flex flex-col gap-1">
	<label class="flex items-center gap-2 text-xs text-muted">
		search
		<input
			type="search"
			class="w-64 max-w-full min-w-0 rounded border border-line-strong bg-surface px-1.5 py-0.5 text-xs text-ink"
			placeholder="ID, title, or any words on the card"
			maxlength="500"
			autocomplete="off"
			data-testid="card-search"
			value={search.text}
			oninput={(e) => search.type(e.currentTarget.value)}
		/>
	</label>
	{#if search.error}
		<p class="text-xs text-danger" role="alert" data-testid="card-search-error">
			Search failed, so every card shows: {search.error}
		</p>
	{/if}
</div>
