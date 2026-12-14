<script lang="ts">
	// The pager under every list of an agent's runs (S-0966), as the activity log has under its
	// entries: it says which runs the page shows, steps to the previous and the next page while there
	// is more than one, and picks how many runs a page shows, kept for the session apart from the
	// activity log's. It fetches nothing: onpage asks the caller for another page or size.
	import {
		RUNS_PAGE_SIZES,
		activityPages,
		keepRunsPageSize,
		runsCount,
		type ActivityPage
	} from '$lib/strategic';

	let {
		testid,
		page,
		onpage
	}: {
		/** The prefix of the pager's test IDs, such as assistant-activity. */
		testid: string;
		/** Which page of the runs the list shows. */
		page: ActivityPage;
		/** Asks for another page or page size; the caller fetches or pages it. */
		onpage: (asked: { page: number; size: number }) => void;
	} = $props();

	const pages = $derived(activityPages(page));
</script>

<div class="mt-3 flex flex-wrap items-center gap-2 text-xs" data-testid="{testid}-pager">
	<span class="text-muted" data-testid="{testid}-count">{runsCount(page)}</span>
	{#if pages > 1}
		<button
			type="button"
			class="rounded border border-line px-2 py-1 disabled:opacity-60"
			data-testid="{testid}-prev"
			disabled={page.page <= 1}
			onclick={() => onpage({ page: page.page - 1, size: page.size })}>Previous</button
		>
		<button
			type="button"
			class="rounded border border-line px-2 py-1 disabled:opacity-60"
			data-testid="{testid}-next"
			disabled={page.page >= pages}
			onclick={() => onpage({ page: page.page + 1, size: page.size })}>Next</button
		>
	{/if}
	<label class="ml-auto flex items-center gap-2 text-muted">
		Runs a page
		<select
			class="cursor-pointer rounded border border-line-strong bg-surface px-1.5 py-0.5 text-xs text-ink"
			data-testid="{testid}-size"
			value={page.size}
			onchange={(e) => {
				const size = Number(e.currentTarget.value);
				keepRunsPageSize(size);
				onpage({ page: 1, size });
			}}
		>
			{#each RUNS_PAGE_SIZES as size (size)}
				<option value={size}>{size}</option>
			{/each}
		</select>
	</label>
</div>
