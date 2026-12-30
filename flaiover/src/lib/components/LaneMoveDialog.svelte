<script lang="ts">
	// Move stories of one lane a column forward or back, from the lane's menu (S-0167). The
	// designer ticks which; the card the menu was opened on starts ticked. Closing changes nothing.
	// Each story's ID is a link that opens it in a new tab, so the dialog keeps its ticks, and sits
	// outside the box's label, so a click on it opens the story rather than ticking the box (S-1052).
	import { untrack } from 'svelte';
	import { idHref } from '$lib/idlinks';
	import { projectState } from '$lib/project.svelte';
	import { projectHref } from '$lib/projectlinks';

	type Story = { id: string; title: string };

	let {
		from,
		to,
		stories,
		picked = [],
		reasonRequired = false,
		onconfirm,
		oncancel
	}: {
		from: string;
		to: string;
		stories: Story[];
		picked?: string[];
		/** flai refuses the move without a reason, as the workflow's transition says ($lib/lanes). */
		reasonRequired?: boolean;
		onconfirm: (ids: string[], reason: string) => void | Promise<void>;
		oncancel: () => void;
	} = $props();

	// Ticked when the dialog opens; a board that reloads meanwhile does not undo the designer's ticks.
	let ticked = $state<string[]>(
		untrack(() => picked.filter((id) => stories.some((s) => s.id === id)))
	);
	let reason = $state('');
	let busy = $state(false);

	// Where a story leads, with the tab's project as IdLink adds it.
	const hrefOf = (id: string) => {
		const target = idHref(id);
		return target && projectHref(target, projectState.current);
	};

	const all = $derived(stories.length > 0 && ticked.length === stories.length);
	const can = $derived(!busy && ticked.length > 0 && (!reasonRequired || reason.trim() !== ''));

	async function confirm() {
		busy = true;
		try {
			// in the lane's order, whatever order they were ticked in
			await onconfirm(
				stories.filter((s) => ticked.includes(s.id)).map((s) => s.id),
				reason.trim()
			);
		} finally {
			busy = false;
		}
	}
</script>

<div
	class="fixed inset-0 z-50 flex items-start justify-center bg-ink/40 p-4 pt-24"
	role="presentation"
	onclick={(e) => {
		if (e.target === e.currentTarget && !busy) oncancel();
	}}
	onkeydown={(e) => {
		if (e.key === 'Escape' && !busy) oncancel();
	}}
>
	<div
		class="w-full max-w-lg rounded-lg border border-line bg-surface p-5 text-sm shadow-lg"
		role="dialog"
		aria-modal="true"
		aria-labelledby="lane-move-title"
		data-testid="lane-move"
	>
		<h2 id="lane-move-title" class="text-base font-semibold">Move stories from {from} to {to}</h2>
		{#if stories.length}
			<label class="mt-3 flex items-center gap-2 font-medium">
				<input
					type="checkbox"
					checked={all}
					data-testid="lane-move-all"
					onchange={(e) => (ticked = e.currentTarget.checked ? stories.map((s) => s.id) : [])}
				/>
				All {stories.length}
			</label>
			<ul class="mt-1 max-h-72 overflow-y-auto rounded border border-line p-2">
				{#each stories as s (s.id)}
					{@const href = hrefOf(s.id)}
					<li class="flex items-baseline gap-2">
						<input
							type="checkbox"
							id="lane-move-{s.id}"
							value={s.id}
							aria-label="{s.id} {s.title}"
							bind:group={ticked}
						/>
						<!-- eslint-disable svelte/no-navigation-without-resolve -- idHref resolve()s the page; only ?project= is added -->
						{#if href}<a
								class="font-mono underline"
								{href}
								target="_blank"
								rel="noopener"
								data-testid="id-link"
								data-id={s.id}>{s.id}</a
							>{:else}<span class="font-mono">{s.id}</span>{/if}
						<!-- eslint-enable svelte/no-navigation-without-resolve -->
						<label for="lane-move-{s.id}">{s.title}</label>
					</li>
				{/each}
			</ul>
			{#if reasonRequired}
				<label class="mt-3 block">
					<span class="font-medium">Reason</span>
					<textarea
						class="mt-1 w-full rounded border border-line-strong bg-surface p-2"
						rows="2"
						bind:value={reason}
						data-testid="lane-move-reason"
						placeholder="Why it goes back; recorded in each story's notes"></textarea>
				</label>
			{/if}
		{:else}
			<p class="mt-3 text-muted">No stories in {from}.</p>
		{/if}
		<div class="mt-4 flex justify-end gap-2">
			<button
				type="button"
				class="rounded border border-line-strong px-3 py-1"
				disabled={busy}
				onclick={oncancel}>Close</button
			>
			<button
				type="button"
				class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
				disabled={!can}
				data-testid="lane-move-confirm"
				onclick={confirm}
				>{busy
					? 'Moving…'
					: `Move ${ticked.length} ${ticked.length === 1 ? 'story' : 'stories'} to ${to}`}</button
			>
		</div>
	</div>
</div>
