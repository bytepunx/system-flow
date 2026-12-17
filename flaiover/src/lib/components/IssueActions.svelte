<script lang="ts">
	// An issue's own page offers its actions (S-0982, I-0496): the operator records another occurrence
	// of the issue, with its optional story, cost, and note, or closes it with a reason, from the
	// dashboard rather than only in a shell. They post to /api/issues/:id/bump and /close, which run
	// flai's issue.bump and issue.close on the host and commit on the main checkout. Once flai answers,
	// it names the new count, or says the issue is closed, and the commit or why there was none; on a
	// refusal it shows flai's words and keeps what was typed. A closed issue offers neither action.
	// Read-only, it says so and posts nothing, as the Report an issue form does.
	import { api } from '$lib/api';
	import type { IssueWritten } from '$lib/issues';

	let {
		id,
		status,
		writable,
		onwritten
	}: {
		id: string;
		/** The issue's status as its front matter gives it: only an open issue offers the actions. */
		status: string;
		writable: boolean;
		/** Called with the issue once flai has bumped or closed it, so the page can draw it again. */
		onwritten?: (issue: IssueWritten) => void;
	} = $props();
	const uid = $props.id();

	type Action = 'bump' | 'close';

	let story = $state('');
	let cost = $state('');
	let note = $state('');
	let reason = $state('');
	let busy = $state<Action | null>(null);
	let error = $state<string | null>(null);
	let written = $state<{ action: Action; issue: IssueWritten } | null>(null);

	const open = $derived(status === 'open');
	const idle = $derived(writable && busy === null);
	const closable = $derived(idle && reason.trim() !== '');

	// The bump's body: each optional field only when it was given.
	function bumpBody() {
		const optional = { story: story.trim(), cost: cost.trim(), note: note.trim() };
		return Object.fromEntries(Object.entries(optional).filter(([, v]) => v !== ''));
	}

	async function post(action: Action, body: Record<string, string>) {
		busy = action;
		error = null;
		written = null;
		try {
			const r = await api(`/api/issues/${encodeURIComponent(id)}/${action}`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(body)
			});
			const data = await r.json().catch(() => ({}));
			if (!r.ok) {
				error = data.error ?? r.statusText;
				return;
			}
			written = { action, issue: data as IssueWritten };
			// written: the next action starts from blank fields
			if (action === 'bump') {
				story = '';
				cost = '';
				note = '';
			} else reason = '';
			onwritten?.(written.issue);
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = null;
		}
	}

	function bump(e: Event) {
		e.preventDefault();
		if (!idle || !open) return;
		void post('bump', bumpBody());
	}

	function close(e: Event) {
		e.preventDefault();
		if (!closable || !open) return;
		void post('close', { reason: reason.trim() });
	}
</script>

<section
	class="mb-4 rounded border border-line bg-surface p-3 text-sm"
	aria-labelledby="{uid}-heading"
	data-testid="issue-actions"
>
	<h2 id="{uid}-heading" class="mb-2 font-medium">Record or close {id}</h2>
	{#if !open}
		<p class="text-xs text-muted" data-testid="issue-actions-closed">
			{id} is closed: there is no occurrence to record and nothing to close.
		</p>
	{:else}
		{#if !writable}
			<p class="mb-2 text-xs text-muted" data-testid="issue-actions-readonly">
				The dashboard is read-only: no occurrence can be recorded and the issue cannot be closed
				here.
			</p>
		{/if}
		<form onsubmit={bump} data-testid="issue-actions-bump">
			<div class="grid grid-cols-1 gap-2 sm:grid-cols-[max-content_max-content_1fr]">
				<label class="block">
					<span class="mb-1 block text-xs text-muted">story, optional</span>
					<input
						class="w-28 rounded border border-line-strong bg-surface px-2 py-1 font-mono disabled:opacity-50"
						bind:value={story}
						placeholder="S-nnnn"
						disabled={!idle}
						data-testid="issue-actions-story"
					/>
				</label>
				<label class="block">
					<span class="mb-1 block text-xs text-muted">cost, optional</span>
					<input
						class="w-24 rounded border border-line-strong bg-surface px-2 py-1 font-mono disabled:opacity-50"
						bind:value={cost}
						placeholder="20m"
						disabled={!idle}
						data-testid="issue-actions-cost"
					/>
				</label>
				<label class="block">
					<span class="mb-1 block text-xs text-muted">note, optional</span>
					<input
						class="w-full rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50"
						bind:value={note}
						disabled={!idle}
						data-testid="issue-actions-note"
					/>
				</label>
			</div>
			<p class="mt-2">
				<button
					class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
					disabled={!idle}
					data-testid="issue-actions-bump-submit"
					>{busy === 'bump' ? 'Recording…' : 'Record another occurrence'}</button
				>
			</p>
		</form>
		<form class="mt-3 border-t border-line pt-3" onsubmit={close} data-testid="issue-actions-close">
			<label class="block">
				<span class="mb-1 block text-xs text-muted">reason, required to close</span>
				<input
					class="w-full rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50"
					bind:value={reason}
					required
					disabled={!idle}
					data-testid="issue-actions-reason"
				/>
			</label>
			<p class="mt-2">
				<button
					class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
					disabled={!closable}
					data-testid="issue-actions-close-submit">{busy === 'close' ? 'Closing…' : 'Close'}</button
				>
			</p>
		</form>
	{/if}
	{#if written}
		<p class="mt-2" data-testid="issue-actions-done">
			{#if written.action === 'bump'}
				Recorded another occurrence of {written.issue.id}: it has now occurred
				<span data-testid="issue-actions-count">{written.issue.count}</span>
				{written.issue.count === 1 ? 'time' : 'times'}.
			{:else}
				Closed {written.issue.id}.
			{/if}
			{#if written.issue.committed}
				Committed as <span class="font-mono" data-testid="issue-actions-commit"
					>{written.issue.commit}</span
				>.
			{:else}
				<span class="text-danger" data-testid="issue-actions-uncommitted"
					>Not committed: {written.issue.commit_error}</span
				>
			{/if}
		</p>
		{#each written.issue.log as line, i (i)}
			<p class="mt-1 text-xs text-muted">{line}</p>
		{/each}
	{/if}
	{#if error}
		<div
			class="mt-2 rounded border border-danger bg-danger-soft p-3 text-danger"
			role="alert"
			data-testid="issue-actions-refusal"
		>
			<p>{error}</p>
			<p class="mt-1 text-xs">Nothing was changed. Your text is still here.</p>
		</div>
	{/if}
</section>
