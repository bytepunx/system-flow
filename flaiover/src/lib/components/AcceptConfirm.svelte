<script lang="ts">
	// Moving a story to done is acceptance (S-0046): show what it will do
	// before it happens. Cancelling changes nothing; the card stays in review.
	import LogText from './LogText.svelte';
	import UnreleasedList from './UnreleasedList.svelte';
	import WorktreeUncommitted, { otherBlockers } from './WorktreeUncommitted.svelte';
	import { api } from '$lib/api';

	type Version = string | { Major: number; Minor: number; Patch: number };
	type Step = {
		component: { name: string };
		delivered: boolean;
		level: string;
		from: Version;
		to: Version;
		tag?: string;
		version?: string;
		files: string[];
	};
	type Preview = {
		id: string;
		branch?: string;
		resumed?: boolean;
		blockers?: string[];
		/** The main checkout's uncommitted files outside the shared set: the acceptance leaves them as they are (ADR-0248). */
		uncommitted?: string[];
		/** The main checkout's uncommitted files under wip, design, and the shared paths: the acceptance commits them (ADR-0248). */
		shared_uncommitted?: string[];
		/** Uncommitted paths in the story's worktree: they block acceptance (S-0140). */
		worktree_uncommitted?: string[];
		plan?: {
			level: string;
			commits: string[];
			steps: Step[];
			skipped?: string;
			/** Components a no-release story touched: code landing on main without a version (ADR-0025). */
			unreleased?: { component: string; files: string[] }[];
		} | null;
	};

	let {
		id,
		onconfirm,
		oncancel
	}: {
		id: string;
		onconfirm: () => void | Promise<void>;
		oncancel: () => void;
	} = $props();

	let preview = $state<Preview | null>(null);
	let error = $state<string | null>(null);
	let busy = $state(false);

	const blockers = $derived(preview ? otherBlockers(preview) : []);

	const v = (x: Version) => (typeof x === 'string' ? x : `${x.Major}.${x.Minor}.${x.Patch}`);

	$effect(() => {
		const target = id;
		preview = null;
		error = null;
		api(`/api/items/${target}/acceptance`)
			.then(async (r) => {
				const data = await r.json();
				if (!r.ok) error = data.error ?? r.statusText;
				else preview = data;
			})
			.catch((e) => (error = e instanceof Error ? e.message : String(e)));
	});

	async function confirm() {
		busy = true;
		try {
			await onconfirm();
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
>
	<div
		class="w-full max-w-lg rounded-lg border border-line bg-surface p-5 text-sm shadow-lg"
		role="dialog"
		aria-modal="true"
		aria-labelledby="accept-title"
	>
		<h2 id="accept-title" class="text-base font-semibold">Accept {id}?</h2>
		<p class="mt-1 text-muted">
			Moving a story to done accepts it. This cannot be undone from the dashboard.
		</p>
		{#if error}
			<p class="mt-3 rounded border border-danger bg-danger-soft p-2 text-danger" role="alert">
				<LogText text={error} />
			</p>
		{:else if !preview}
			<p class="mt-3 text-muted">Working out what acceptance will do…</p>
		{:else}
			{#if blockers.length}
				<div class="mt-3 rounded border border-danger bg-danger-soft p-2 text-danger" role="alert">
					<p class="font-medium">This cannot be accepted from here yet:</p>
					<ul class="mt-1 ml-4 list-disc">
						{#each blockers as b (b)}<li><LogText text={b} /></li>{/each}
					</ul>
				</div>
			{/if}
			{#if preview.worktree_uncommitted?.length}
				<WorktreeUncommitted
					{id}
					paths={preview.worktree_uncommitted}
					branch={preview.branch}
					disabled={busy}
				/>
			{/if}
			<!-- The main checkout's uncommitted files (ADR-0248): the shared set lands with the
			     acceptance, the rest stay as they are; neither asks the designer anything. -->
			{#if preview.shared_uncommitted?.length}
				<div class="mt-3 text-muted" data-testid="shared-uncommitted">
					<p>Committed with the acceptance:</p>
					<ul class="mt-1 ml-4 list-disc font-mono text-xs">
						{#each preview.shared_uncommitted as p (p)}<li>{p}</li>{/each}
					</ul>
				</div>
			{/if}
			{#if preview.uncommitted?.length}
				<div
					class="mt-3 rounded border border-line bg-surface p-2"
					role="status"
					data-testid="left-uncommitted"
				>
					<p class="font-medium">Left as they are:</p>
					<ul class="mt-1 ml-4 list-disc font-mono text-xs">
						{#each preview.uncommitted as p (p)}<li>{p}</li>{/each}
					</ul>
					<p class="mt-1 text-muted">
						The acceptance refuses only when the story would overwrite one of them.
					</p>
				</div>
			{/if}
			<ul class="mt-3 space-y-1">
				{#if preview.resumed}
					<li>{id} is already marked done; this completes its acceptance.</li>
				{/if}
				{#if preview.branch}
					<li>
						Rebase <code>{preview.branch}</code>, fast-forward it into the main branch, and remove
						its worktree.
					</li>
				{/if}
				<li>Archive the story, its tasks, and its narrative, and commit.</li>
				{#if preview.plan?.skipped}
					<li>
						No release: <LogText text={preview.plan.skipped} />.
						<UnreleasedList unreleased={preview.plan.unreleased} />
					</li>
				{:else if preview.plan}
					<li>
						Tag and push a {preview.plan.level} release from {preview.plan.commits.length}
						commit{preview.plan.commits.length === 1 ? '' : 's'}:
						<ul class="mt-1 ml-4 list-disc">
							{#each preview.plan.steps as s (s.component.name)}
								<li>
									<span class="font-medium">{s.component.name}</span>
									{v(s.from)} → {v(s.to)}
									<span class="text-muted"
										>({s.level}, {s.delivered ? 'delivered' : 'incidental'}, {s.files.length} files)</span
									>
								</li>
							{/each}
						</ul>
					</li>
				{:else}
					<li>No release is computed for this project.</li>
				{/if}
			</ul>
		{/if}
		<div class="mt-4 flex justify-end gap-2">
			<button
				type="button"
				class="rounded border border-line-strong px-3 py-1"
				disabled={busy}
				onclick={oncancel}>Cancel</button
			>
			<button
				type="button"
				class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
				disabled={busy ||
					!!error ||
					!preview ||
					!!preview.blockers?.length ||
					!!preview.worktree_uncommitted?.length}
				onclick={confirm}>{busy ? 'Accepting…' : 'Accept'}</button
			>
		</div>
	</div>
</div>
