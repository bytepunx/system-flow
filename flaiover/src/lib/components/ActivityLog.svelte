<script lang="ts">
	// A strategic agent's activity log, one page at a time (S-0947): the activity document's totals,
	// the page of its entries the server sent, newest first, each with its trigger, its items linked,
	// its duration, and its cost, and a pager under them that says which entries it shows, steps to
	// the previous and the next page, and picks the page size, kept for the session. It fetches
	// nothing: onpage asks the caller for another page or size.
	import type { Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import { localTime } from '$lib/localtime';
	import { dollars, duration } from '$lib/usage';
	import {
		ACTIVITY_PAGE_SIZES,
		activityCount,
		activityPages,
		keepPageSize,
		type ActivityDocument,
		type ActivityEntry,
		type ActivityPage,
		type StrategicKind
	} from '$lib/strategic';
	import LogText from './LogText.svelte';

	let {
		kind,
		activity,
		page,
		onpage,
		entryExtra
	}: {
		/** The agent, in the log's words and as the prefix of its test IDs. */
		kind: StrategicKind;
		/** The document with one page of its entries, newest first, as the server sent it. */
		activity: ActivityDocument;
		/** Which page of the log the document holds. */
		page: ActivityPage;
		/** Asks for another page or page size; the caller fetches it. */
		onpage: (asked: { page: number; size: number }) => void;
		/** What an entry shows after its items, duration, and cost. */
		entryExtra?: Snippet<[ActivityEntry]>;
	} = $props();

	const pages = $derived(activityPages(page));
	const cost = (c: number, estimated: boolean) => `${dollars(c)}${estimated ? ' (estimated)' : ''}`;
</script>

{#snippet itemLink(item: string)}
	<a class="underline" href={resolve('/items/[id]', { id: item })}>{item}</a>
{/snippet}

<section class="rounded border border-line bg-surface p-4" data-testid="{kind}-activity">
	<h2 class="font-semibold text-ink">
		Activity
		<!-- an agent with no activity document, such as a story's agent, has no path (S-0950) -->
		{#if activity.path}<span class="font-normal text-muted">in <code>{activity.path}</code></span
			>{/if}
	</h2>
	<dl class="mt-1 grid grid-cols-[max-content_1fr] gap-x-4 gap-y-0.5" data-testid="{kind}-totals">
		<dt class="text-muted">Accrued cost</dt>
		<dd data-testid="{kind}-accrued-cost">{dollars(activity.accrued_cost)}</dd>
		<dt class="text-muted">Accrued time</dt>
		<dd data-testid="{kind}-accrued-time">{duration(activity.accrued_seconds)}</dd>
		<dt class="text-muted">Activities</dt>
		<dd data-testid="{kind}-activities">{activity.tasks_completed}</dd>
		<dt class="text-muted">Last run</dt>
		<dd data-testid="{kind}-last-run">
			{activity.last_run ? localTime(activity.last_run) : 'never'}
		</dd>
	</dl>
	{#if activity.entries.length}
		<ol class="mt-3 space-y-2" data-testid="{kind}-entries">
			{#each activity.entries as e (e.at + e.summary)}
				<li class="rounded border border-line p-2" data-testid="{kind}-entry">
					<p>
						<span class="font-mono text-xs text-muted">{localTime(e.at)}</span>
						<span data-testid="{kind}-entry-summary"><LogText text={e.summary} /></span>
					</p>
					<p class="text-xs text-muted" data-testid="{kind}-entry-details">
						{#if e.trigger}<span data-testid="{kind}-entry-trigger">trigger {e.trigger}</span>;
							items{:else}items{/if}
						<span data-testid="{kind}-entry-items"
							>{#each e.items as item, i (item)}{i ? ', ' : ''}{@render itemLink(
									item
								)}{:else}none{/each}</span
						>; took <span data-testid="{kind}-entry-duration">{duration(e.seconds)}</span>; cost
						<span data-testid="{kind}-entry-cost">{cost(e.cost, e.estimated)}</span>
					</p>
					{@render entryExtra?.(e)}
				</li>
			{/each}
		</ol>
	{:else}
		<p class="mt-3 text-muted" data-testid="{kind}-entries-none">
			The {kind} has not logged an activity yet.
		</p>
	{/if}
	<div class="mt-3 flex flex-wrap items-center gap-2 text-xs" data-testid="{kind}-activity-pager">
		<span class="text-muted" data-testid="{kind}-activity-count">{activityCount(page)}</span>
		{#if pages > 1}
			<button
				type="button"
				class="rounded border border-line px-2 py-1 disabled:opacity-60"
				data-testid="{kind}-activity-prev"
				disabled={page.page <= 1}
				onclick={() => onpage({ page: page.page - 1, size: page.size })}>Previous</button
			>
			<button
				type="button"
				class="rounded border border-line px-2 py-1 disabled:opacity-60"
				data-testid="{kind}-activity-next"
				disabled={page.page >= pages}
				onclick={() => onpage({ page: page.page + 1, size: page.size })}>Next</button
			>
		{/if}
		<label class="ml-auto flex items-center gap-2 text-muted">
			Entries a page
			<select
				class="cursor-pointer rounded border border-line-strong bg-surface px-1.5 py-0.5 text-xs text-ink"
				data-testid="{kind}-activity-size"
				value={page.size}
				onchange={(e) => {
					const size = Number(e.currentTarget.value);
					keepPageSize(size);
					onpage({ page: 1, size });
				}}
			>
				{#each ACTIVITY_PAGE_SIZES as size (size)}
					<option value={size}>{size}</option>
				{/each}
			</select>
		</label>
	</div>
</section>
