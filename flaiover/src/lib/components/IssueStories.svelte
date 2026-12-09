<script lang="ts">
	// The Issues page's picker (S-0879, S-0881): the summary's own table, drawn from markdown, gains
	// a Create Story column, a checkbox in each row whose issue is open with no open story linking it
	// and the story's ID in each row an open story links; above the table, a select all / none toggle
	// and a button that makes a backlog story for each one checked, as the review page's Issues
	// section does on acceptance (S-0198). The column is added in the DOM once the page has drawn the
	// markdown, because issue.list has neither the last report nor the total cost the table shows.
	// S-0900: below the table, which is main's, a section lists the issues each story in progress or
	// in review recorded on its branch (issue.list with open_stories), each with its story and state.
	// Its Create Story checkbox is disabled until the story is accepted: issue.story makes stories
	// from main's issues only (TH-1397).
	import { onMount, type Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import {
		branchIssues,
		branchKey,
		mainIssues,
		selectLabel,
		stateWords,
		storyless,
		toggleAll,
		type Issue
	} from '$lib/issues';

	let {
		writable,
		content,
		drawn = 0,
		children
	}: {
		writable: boolean;
		/** The element the page draws the summary's markdown in. */
		content?: HTMLElement;
		/** Bumped by the page each time it has drawn the markdown, so the column is added again. */
		drawn?: number;
		/** What the page draws between the toggle and button and the branches' section: the summary. */
		children?: Snippet;
	} = $props();
	const uid = $props.id();

	let issues = $state<Issue[]>([]);
	let loaded = $state(false);
	let error = $state<string | null>(null);
	let creating = $state(false);
	let checked = $state<string[]>([]);
	// The checkboxes in the table's rows, one per issue offered, as last added.
	let boxes = $state.raw<HTMLInputElement[]>([]);
	let made = $state<{ issue: string; id: string; title: string; note?: string }[]>([]);
	let unmade = $state<{ issue: string; error: string }[]>([]);

	const offered = $derived(boxes.map((box) => box.dataset.issue!));
	const picked = $derived(checked.filter((id) => offered.includes(id)));
	// The summary's table is main's; the branches' issues are listed apart, below it.
	const main = $derived(mainIssues(issues));
	const branch = $derived(branchIssues(issues));

	async function load() {
		try {
			const r = await api('/api/issues?open_stories=1');
			const data = await r.json();
			if (!r.ok) throw new Error(data.error ?? r.statusText);
			issues = Array.isArray(data) ? (data as Issue[]) : [];
			error = null;
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
		loaded = true;
	}

	// One at a time: each makes a commit of its own on the main checkout.
	async function create() {
		const ids = picked;
		creating = true;
		made = [];
		unmade = [];
		for (const issue of ids) {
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
		checked = [];
		await load();
		creating = false;
	}

	// The summary's table: the one whose first header cell reads ID.
	function summaryTable(root: HTMLElement | undefined): HTMLTableElement | undefined {
		const tables = [...(root?.querySelectorAll('table') ?? [])];
		return tables.find((table) => table.querySelector('thead th')?.textContent?.trim() === 'ID');
	}

	function toggle() {
		checked = toggleAll(offered, checked);
	}

	// Add the column once to the table drawn, then fill each row's cell from the issues as read.
	$effect(() => {
		void drawn;
		const table = summaryTable(content);
		if (!table) {
			boxes = [];
			return;
		}
		const doc = table.ownerDocument;
		const rows = [...table.querySelectorAll<HTMLTableRowElement>(':scope > tbody > tr')];
		if (!table.hasAttribute('data-issue-stories')) {
			table.setAttribute('data-issue-stories', '');
			const th = doc.createElement('th');
			th.textContent = 'Create Story';
			th.dataset.testid = 'issue-stories-column';
			table.querySelector('thead tr')?.append(th);
			for (const row of rows) {
				const td = doc.createElement('td');
				td.dataset.issueStoriesCell = '';
				row.append(td);
			}
		}
		const byId = new Map(main.map((issue) => [issue.id, issue]));
		const added: HTMLInputElement[] = [];
		for (const row of rows) {
			const cell = row.querySelector<HTMLElement>(':scope > td[data-issue-stories-cell]');
			if (!cell) continue;
			const first = row.cells[0];
			const id = (first?.querySelector('a') ?? first)?.textContent?.trim() ?? '';
			const issue = byId.get(id);
			if (issue && storyless(issue)) {
				const box = doc.createElement('input');
				box.type = 'checkbox';
				box.dataset.testid = 'issue-stories-check';
				box.dataset.issue = id;
				box.setAttribute('aria-label', `Create a story for ${id}`);
				box.addEventListener('change', () => {
					const others = checked.filter((other) => other !== id);
					checked = box.checked ? [...others, id] : others;
				});
				cell.replaceChildren(box);
				added.push(box);
			} else if (issue?.story) {
				const a = doc.createElement('a');
				a.className = 'underline';
				a.href = resolve('/items/[id]', { id: issue.story });
				a.textContent = issue.story;
				cell.replaceChildren(a);
			} else cell.replaceChildren();
		}
		boxes = added;
	});

	// Keep each checkbox as the picker's state says.
	$effect(() => {
		for (const box of boxes) {
			box.checked = checked.includes(box.dataset.issue!);
			box.disabled = !writable || creating;
		}
	});

	onMount(() => {
		void load();
	});
</script>

<div class="mb-2 text-sm" data-testid="issue-stories">
	<p class="flex flex-wrap items-center gap-2">
		<button
			type="button"
			class="rounded border border-line px-2 py-1 disabled:opacity-60"
			data-testid="issue-stories-toggle"
			disabled={creating || !writable || offered.length === 0}
			onclick={toggle}>{selectLabel(offered, checked)}</button
		>
		<button
			type="button"
			class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
			data-testid="issue-stories-create"
			disabled={!writable || creating || picked.length === 0}
			onclick={create}>Create Story for Selected Issues</button
		>
		{#if !writable}
			<span class="text-xs text-muted">The dashboard is read-only: no story can be made here.</span>
		{:else if loaded && !error && offered.length === 0}
			<span class="text-xs text-muted" data-testid="issue-stories-empty"
				>No open issue without a story.</span
			>
		{/if}
		{#if creating}<span>Making stories for the checked issues…</span>{/if}
	</p>
	{#if error}
		<p class="mt-2 text-muted" data-testid="issue-stories-error">{error}</p>
	{/if}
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
</div>
{@render children?.()}
{#if branch.length}
	<section class="mt-4 text-sm" data-testid="issue-branches" aria-labelledby="{uid}-branches">
		<h2 id="{uid}-branches" class="mb-1 font-medium">Recorded on open stories' branches</h2>
		<p class="mb-2 text-xs text-muted">
			Main holds each once its story is accepted, so the table above does not list them yet.
		</p>
		<div class="overflow-x-auto">
			<table class="w-full text-left">
				<thead class="text-xs text-muted">
					<tr class="border-b border-line">
						<th class="py-1 pr-4 font-medium">ID</th>
						<th class="py-1 pr-4 font-medium">Class</th>
						<th class="py-1 pr-4 font-medium">Title</th>
						<th class="py-1 pr-4 font-medium">Count</th>
						<th class="py-1 pr-4 font-medium">Recorded</th>
						<th class="py-1 font-medium">Create Story</th>
					</tr>
				</thead>
				<tbody>
					{#each branch as issue, i (branchKey(issue))}
						{@const by = issue.recorded_by.story}
						{@const reason = `make a story once ${by} is accepted`}
						{@const href = resolve('/items/[id]', { id: by })}
						{@const rest = `, ${stateWords(issue.recorded_by.state)}, on its branch until accepted`}
						<tr
							class="border-b border-line align-top"
							data-testid="issue-branch"
							data-issue={issue.id}
							data-story={by}
						>
							<td class="py-1 pr-4 font-mono whitespace-nowrap">{issue.id}</td>
							<td class="py-1 pr-4">{issue.class}</td>
							<td class="py-1 pr-4">{issue.title}</td>
							<td class="py-1 pr-4">{issue.count}</td>
							<td class="py-1 pr-4" data-testid="issue-branch-recorded">
								recorded by <a class="underline" {href}>{by}</a>{rest}
							</td>
							<td class="py-1">
								<label class="flex items-baseline gap-2" title={reason}>
									<input
										type="checkbox"
										disabled
										data-testid="issue-branch-check"
										aria-label="Create a story for {issue.id}"
										aria-describedby="{uid}-reason-{i}"
									/>
									<span id="{uid}-reason-{i}" class="text-xs text-muted">{reason}</span>
								</label>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</section>
{/if}
