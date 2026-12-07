<script lang="ts">
	// The Issues page's picker (S-0879): the open issues no open story links, each with a checkbox,
	// a select all / none toggle, and a button that makes a backlog story for each one checked, as
	// the review page's Issues section does on acceptance (S-0198).
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import { openIssues, selectLabel, toggleAll, type Issue, type IssuePick } from '$lib/issues';

	let { writable }: { writable: boolean } = $props();

	let rows = $state<IssuePick[]>([]);
	let loaded = $state(false);
	let error = $state<string | null>(null);
	let creating = $state(false);
	let made = $state<{ issue: string; id: string; title: string; note?: string }[]>([]);
	let unmade = $state<{ issue: string; error: string }[]>([]);

	const checked = $derived(rows.filter((row) => row.checked));

	async function load() {
		try {
			const r = await api('/api/issues');
			const data = await r.json();
			if (!r.ok) throw new Error(data.error ?? r.statusText);
			rows = openIssues(Array.isArray(data) ? (data as Issue[]) : []);
			error = null;
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
		loaded = true;
	}

	// One at a time: each makes a commit of its own on the main checkout.
	async function create() {
		const picked = checked.map((row) => row.id);
		creating = true;
		made = [];
		unmade = [];
		for (const issue of picked) {
			try {
				const r = await api(`/api/issues/${issue}/story`, {
					method: 'POST',
					headers: { 'content-type': 'application/json' },
					body: '{}'
				});
				const data = await r.json().catch(() => ({}));
				if (!r.ok) unmade = [...unmade, { issue, error: data.error ?? r.statusText }];
				else
					made = [
						...made,
						{
							issue,
							id: String(data.id),
							title: String(data.title),
							note: data.commit_error ? `not committed: ${data.commit_error}` : undefined
						}
					];
			} catch (e) {
				unmade = [...unmade, { issue, error: e instanceof Error ? e.message : String(e) }];
			}
		}
		await load();
		creating = false;
	}

	onMount(() => {
		void load();
	});
</script>

<section class="mb-4 rounded border border-line bg-surface p-3 text-sm" data-testid="issue-stories">
	<h2 class="mb-2 font-medium">
		Issues
		<span class="text-xs font-normal text-muted"
			>{writable
				? 'a backlog story is made for each one checked'
				: 'read-only: no story can be made here'}</span
		>
	</h2>
	{#if error}
		<p class="text-muted" data-testid="issue-stories-error">{error}</p>
	{:else if !loaded}
		<p class="text-muted">Reading the issues…</p>
	{:else if !rows.length}
		<p class="text-muted" data-testid="issue-stories-empty">No open issue without a story.</p>
	{:else}
		<p class="mb-2">
			<button
				type="button"
				class="rounded border border-line px-2 py-1 disabled:opacity-60"
				data-testid="issue-stories-toggle"
				disabled={creating || !writable}
				onclick={() => (rows = toggleAll(rows))}>{selectLabel(rows)}</button
			>
		</p>
		<ul class="space-y-1">
			{#each rows as row (row.id)}
				<li data-testid="issue-stories-row" data-issue={row.id}>
					<label class="flex items-baseline gap-2">
						<input type="checkbox" bind:checked={row.checked} disabled={creating || !writable} />
						<span>
							<a class="underline" href={resolve('/docs/[...path]', { path: row.doc })}>{row.id}</a>
							{row.title}
							<span class="text-xs text-muted">{row.class}</span>
						</span>
					</label>
				</li>
			{/each}
		</ul>
	{/if}
	<p class="mt-3">
		<button
			type="button"
			class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
			data-testid="issue-stories-create"
			disabled={!writable || creating || checked.length === 0}
			onclick={create}>Create Story for Selected Issues</button
		>
	</p>
	{#if creating}<p class="mt-2">Making stories for the checked issues…</p>{/if}
	{#each made as m (m.issue)}
		<p class="mt-2" data-testid="issue-story-made">
			Made <a class="underline" href={resolve('/items/[id]', { id: m.id })}>{m.id}</a>
			{m.title} from {m.issue}, in backlog.{#if m.note}
				{m.note}{/if}
		</p>
	{/each}
	{#if unmade.length}
		<div
			class="mt-2 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
			role="alert"
			data-testid="issue-story-failed"
		>
			<p class="font-medium">No story was made for these issues. flai said:</p>
			<ul class="mt-1 ml-4 list-disc">
				{#each unmade as u (u.issue)}<li>
						<span class="font-medium">{u.issue}</span>: {u.error}
					</li>{/each}
			</ul>
		</div>
	{/if}
</section>
