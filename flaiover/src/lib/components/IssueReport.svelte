<script lang="ts">
	// The Issues page's Report an issue form (S-0982, I-0496): the operator files an issue from the
	// dashboard rather than only in a shell. It posts the title, class, and the occurrence's optional
	// story, cost, and note to /api/issues, which runs flai's issue.new on the host and commits the
	// issue on the main checkout. Once flai answers, the form names the new issue, linked to its
	// document, and the commit, or why nothing was committed; on a refusal it shows flai's words and
	// keeps what was typed. Read-only, it says so and posts nothing, as the Create Story bar does.
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import { ISSUE_CLASSES, issueDocPath, type IssueWritten } from '$lib/issues';

	let {
		writable,
		onreported
	}: {
		writable: boolean;
		/** Called with the issue once flai has filed it, so the page can draw the summary again. */
		onreported?: (issue: IssueWritten) => void;
	} = $props();
	const uid = $props.id();

	let title = $state('');
	let issueClass = $state('');
	let story = $state('');
	let cost = $state('');
	let note = $state('');
	let busy = $state(false);
	let error = $state<string | null>(null);
	let reported = $state<IssueWritten | null>(null);

	const ready = $derived(writable && !busy && title.trim() !== '' && issueClass !== '');

	// The request's body: the title and class, and each optional field only when it was given.
	function body() {
		const optional = { story: story.trim(), cost: cost.trim(), note: note.trim() };
		return {
			title: title.trim(),
			class: issueClass,
			...Object.fromEntries(Object.entries(optional).filter(([, v]) => v !== ''))
		};
	}

	async function report(e: Event) {
		e.preventDefault();
		if (!ready) return;
		busy = true;
		error = null;
		reported = null;
		try {
			const r = await api('/api/issues', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(body())
			});
			const data = await r.json().catch(() => ({}));
			if (!r.ok) {
				error = data.error ?? r.statusText;
				return;
			}
			reported = data as IssueWritten;
			// filed: the next report starts from a blank form
			title = '';
			issueClass = '';
			story = '';
			cost = '';
			note = '';
			onreported?.(reported);
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
	}
</script>

<form
	class="mb-4 rounded border border-line bg-surface p-3 text-sm"
	onsubmit={report}
	aria-labelledby="{uid}-heading"
	data-testid="issue-report"
>
	<h2 id="{uid}-heading" class="mb-2 font-medium">Report an issue</h2>
	{#if !writable}
		<p class="mb-2 text-xs text-muted" data-testid="issue-report-readonly">
			The dashboard is read-only: no issue can be reported here.
		</p>
	{/if}
	<div class="grid grid-cols-1 gap-2 sm:grid-cols-[1fr_max-content]">
		<label class="block">
			<span class="mb-1 block text-xs text-muted">title: the problem, as a sentence</span>
			<input
				class="w-full rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50"
				bind:value={title}
				required
				maxlength="200"
				disabled={!writable || busy}
				data-testid="issue-report-title"
			/>
		</label>
		<label class="block">
			<span class="mb-1 block text-xs text-muted">class</span>
			<select
				class="rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50"
				bind:value={issueClass}
				required
				disabled={!writable || busy}
				data-testid="issue-report-class"
			>
				<option value="" disabled>choose…</option>
				{#each ISSUE_CLASSES as c (c)}<option value={c}>{c}</option>{/each}
			</select>
		</label>
	</div>
	<div class="mt-2 grid grid-cols-1 gap-2 sm:grid-cols-[max-content_max-content_1fr]">
		<label class="block">
			<span class="mb-1 block text-xs text-muted">story, optional</span>
			<input
				class="w-28 rounded border border-line-strong bg-surface px-2 py-1 font-mono disabled:opacity-50"
				bind:value={story}
				placeholder="S-nnnn"
				disabled={!writable || busy}
				data-testid="issue-report-story"
			/>
		</label>
		<label class="block">
			<span class="mb-1 block text-xs text-muted">cost, optional</span>
			<input
				class="w-24 rounded border border-line-strong bg-surface px-2 py-1 font-mono disabled:opacity-50"
				bind:value={cost}
				placeholder="20m"
				disabled={!writable || busy}
				data-testid="issue-report-cost"
			/>
		</label>
		<label class="block">
			<span class="mb-1 block text-xs text-muted">note, optional</span>
			<input
				class="w-full rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50"
				bind:value={note}
				disabled={!writable || busy}
				data-testid="issue-report-note"
			/>
		</label>
	</div>
	<p class="mt-2 flex flex-wrap items-center gap-2">
		<button
			class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
			disabled={!ready}
			data-testid="issue-report-submit">{busy ? 'Reporting…' : 'Report'}</button
		>
	</p>
	{#if reported}
		<p class="mt-2" data-testid="issue-report-done">
			Reported <a
				class="underline"
				href={resolve('/docs/[...path]', { path: issueDocPath(reported.path) })}>{reported.id}</a
			>
			{reported.title}.
			{#if reported.committed}
				Committed as <span class="font-mono" data-testid="issue-report-commit"
					>{reported.commit}</span
				>.
			{:else}
				<span class="text-danger" data-testid="issue-report-uncommitted"
					>Not committed: {reported.commit_error}</span
				>
			{/if}
		</p>
		{#each reported.log as line, i (i)}
			<p class="mt-1 text-xs text-muted">{line}</p>
		{/each}
	{/if}
	{#if error}
		<div
			class="mt-2 rounded border border-danger bg-danger-soft p-3 text-danger"
			role="alert"
			data-testid="issue-report-refusal"
		>
			<p>{error}</p>
			<p class="mt-1 text-xs">Nothing was reported. Your text is still here.</p>
		</div>
	{/if}
</form>
