<script lang="ts">
	// The Issues page's picker (S-0879, S-0881): the summary's own table, drawn from markdown, gains
	// a Create Story column, a checkbox in each row whose issue is open with no open story linking it
	// and the story's ID in each row an open story links; above the table, a select all / none toggle
	// and a button that makes a backlog story for each one checked, as the review page's Issues
	// section does on acceptance (S-0198). The column is added in the DOM once the page has drawn the
	// markdown, because issue.list has neither the last report nor the total cost the table shows.
	// S-0900: below the table, which is main's, a section lists the issues each story in progress or
	// in review recorded on its branch (issue.list with open_stories), each with its story and state.
	// Its Create Story checkbox makes a story from it as the table's do, naming the story that recorded
	// it, on whose branch flai then commits the issue (I-0456). Select all leaves these out, so that a
	// commit on another story's branch is one the designer picked.
	import { onMount, type Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import IdLink from '$lib/components/IdLink.svelte';
	import LogText from '$lib/components/LogText.svelte';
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
	// The branches' issues checked, by branchKey: a branch may reuse an ID main holds.
	let checkedBranch = $state<string[]>([]);
	// Each made or not by the issue's ID and, for a branch's issue, the story on whose branch it is;
	// key is the two as one string, since a branch may reuse an ID main holds.
	type Pick = { key: string; issue: string; story?: string };
	let made = $state<(Pick & { id: string; title: string; note?: string })[]>([]);
	let unmade = $state<(Pick & { error: string })[]>([]);

	const offered = $derived(boxes.map((box) => box.dataset.issue!));
	const picked = $derived(checked.filter((id) => offered.includes(id)));
	// The summary's table is main's; the branches' issues are listed apart, below it.
	const main = $derived(mainIssues(issues));
	const branch = $derived(branchIssues(issues));
	const offeredBranch = $derived(branch.filter(storyless));
	const pickedBranch = $derived(
		offeredBranch.filter((issue) => checkedBranch.includes(branchKey(issue)))
	);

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

	// What of it flai did not commit: the new story on main, the issue on its story's branch.
	function uncommitted(data: Record<string, unknown>, story?: string): string | undefined {
		const notes = [];
		if (data.commit_error) notes.push(`not committed: ${data.commit_error}`);
		if (data.issue_commit_error)
			notes.push(`the issue not committed on ${story}'s branch: ${data.issue_commit_error}`);
		return notes.length ? notes.join('; ') : undefined;
	}

	// flai's reason and note around each mention of an issue only a story's branch holds, which /go,
	// reading main, cannot show (S-1053): the issue stays text there and the other IDs link.
	function around(text: string, issue: string): string[] {
		return text.split(new RegExp(`(?<![\\w-])${issue}(?![\\w-])`));
	}

	// One at a time: each makes a commit of its own on the main checkout, and a branch's issue another
	// on that branch.
	async function create() {
		const picks: { id: string; story?: string }[] = [
			...picked.map((id) => ({ id })),
			...pickedBranch.map((issue) => ({ id: issue.id, story: issue.recorded_by.story }))
		];
		creating = true;
		made = [];
		unmade = [];
		for (const { id, story } of picks) {
			const pick: Pick = { key: story ? `${id} on ${story}'s branch` : id, issue: id, story };
			try {
				const r = await api(`/api/issues/${id}/story`, {
					method: 'POST',
					headers: { 'content-type': 'application/json' },
					body: JSON.stringify(story ? { story } : {})
				});
				const data = await r.json().catch(() => ({}));
				if (!r.ok) unmade = [...unmade, { ...pick, error: data.error ?? r.statusText }];
				else
					made = [
						...made,
						{
							...pick,
							id: String(data.id),
							title: String(data.title),
							note: uncommitted(data, story)
						}
					];
			} catch (e) {
				unmade = [...unmade, { ...pick, error: e instanceof Error ? e.message : String(e) }];
			}
		}
		checked = [];
		checkedBranch = [];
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

<!-- An issue made or not: main's links; for one on a story's branch the story links and the issue
	stays text, as before. -->
{#snippet issueName(p: Pick)}{#if p.story}{p.issue} on <IdLink id={p.story} />'s branch{:else}<IdLink
			id={p.issue}
		/>{/if}{/snippet}
<!-- flai's words about an issue: the IDs in them link, but a branch's issue, as above. -->
{#snippet said(p: Pick, text: string)}{#if p.story}{#each around(text, p.issue) as part, i (i)}{i
				? p.issue
				: ''}{#if part}<LogText text={part} />{/if}{/each}{:else}<LogText {text} />{/if}{/snippet}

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
			disabled={!writable || creating || picked.length + pickedBranch.length === 0}
			onclick={create}>Create Story for Selected Issues</button
		>
		{#if !writable}
			<span class="text-xs text-muted">The dashboard is read-only: no story can be made here.</span>
		{:else if loaded && !error && offered.length + offeredBranch.length === 0}
			<span class="text-xs text-muted" data-testid="issue-stories-empty"
				>No open issue without a story.</span
			>
		{/if}
		{#if creating}<span>Making stories for the checked issues…</span>{/if}
	</p>
	{#if error}
		<p class="mt-2 text-muted" data-testid="issue-stories-error">{error}</p>
	{/if}
	{#each made as m (m.key)}
		<p class="mt-2" data-testid="issue-story-made">
			Made <a class="underline" href={resolve('/items/[id]', { id: m.id })}>{m.id}</a>
			{m.title} from {@render issueName(m)}, in backlog.{#if m.note}
				{@render said(m, m.note)}{/if}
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
				{#each unmade as u (u.key)}<li>
						<span class="font-medium">{@render issueName(u)}</span>: {@render said(u, u.error)}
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
			Main holds each once its story is accepted, so the table above does not list them yet. Making
			a story from one commits the issue, which then names it, on that story's branch; a story in
			review may need its checks run again after.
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
					{#each branch as issue (branchKey(issue))}
						{@const by = issue.recorded_by.story}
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
								{#if storyless(issue)}
									<input
										type="checkbox"
										bind:group={checkedBranch}
										value={branchKey(issue)}
										disabled={!writable || creating}
										data-testid="issue-branch-check"
										aria-label="Create a story for {issue.id}, recorded by {by}"
									/>
								{:else if issue.story}
									<a class="underline" href={resolve('/items/[id]', { id: issue.story })}
										>{issue.story}</a
									>
								{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</section>
{/if}
