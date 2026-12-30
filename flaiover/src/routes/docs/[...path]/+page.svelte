<script lang="ts">
	import { themeState } from '$lib/theme.svelte';
	import Threads from '$lib/components/Threads.svelte';
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import { page } from '$app/state';
	import { onMount, tick } from 'svelte';
	import DocTree from '$lib/components/DocTree.svelte';
	import { render, enhance } from '$lib/markdown';
	import { headingsOf } from '$lib/edit';
	import type { Flow } from '$lib/lanes';
	import { touching, type Worker } from '$lib/touches';
	import PageSidebar from '$lib/components/PageSidebar.svelte';
	import IssueReport from '$lib/components/IssueReport.svelte';
	import IssueStories from '$lib/components/IssueStories.svelte';
	import IssueActions from '$lib/components/IssueActions.svelte';
	import { hashId, type SidebarEntry } from '$lib/pagesidebar.svelte';
	import IdLink from '$lib/components/IdLink.svelte';
	import { splitIds } from '$lib/idlinks';

	type Node = {
		name: string;
		path: string;
		kind: 'dir' | 'file';
		title?: string;
		children?: Node[];
	};
	type Doc = { path: string; frontMatter: Record<string, unknown> | null; body: string };

	let tree = $state<Node[]>([]);
	let doc = $state<Doc | null>(null);
	let html = $state('');
	let error = $state<string | null>(null);
	let content: HTMLElement | undefined = $state();

	const current = $derived(page.params.path ?? '');
	// The rail's Issues page (S-0879, S-0881): the summary's table gains a Create Story column, with
	// its toggle and button above it, once the markdown is drawn; `drawn` counts each drawing.
	const ISSUES_SUMMARY = 'design/issues/summary.md';
	let drawn = $state(0);
	// Issues reported from the Issues page's form (S-0982): each one mounts IssueStories again.
	let reports = $state(0);
	// An issue's own document (S-0982) offers to record another occurrence of it or close it, for its
	// id and status as the front matter gives them.
	const ISSUE_DOC = /^design\/issues\/I-\d+-.+\.md$/;
	const issue = $derived(
		ISSUE_DOC.test(current) && typeof doc?.frontMatter?.id === 'string'
			? { id: doc.frontMatter.id, status: String(doc.frontMatter.status ?? '') }
			: null
	);
	let workers = $state<Worker[]>([]);
	let writable = $state(false);
	let flow = $state<Flow>({ lanes: [], transitions: [] });
	// Items being worked or waiting on review, by the board's lanes (S-0758), whose touches cover the
	// open document (ADR-0019); a story in review still owns its branch until it is accepted.
	const touchingNow = $derived(touching(current, workers, flow));
	async function loadWorkers() {
		try {
			const r = await api('/api/items?archived=false');
			if (r.ok) {
				workers = (await r.json()) as Worker[];
			}
		} catch {
			workers = [];
		}
	}

	// S-0461: the open document's headings, as the sidebar's scroll entries. Their ids are the ones
	// the renderer gave the headings (markdown-it-anchor, unique within the document), read from the
	// rendered HTML, so an entry always names its heading; their labels are the headings' text.
	type Heading = { id: string; label: string; level: number };
	function headingsIn(rendered: string): Heading[] {
		if (!rendered || typeof DOMParser === 'undefined') return [];
		const body = new DOMParser().parseFromString(rendered, 'text/html').body;
		return [...body.querySelectorAll<HTMLElement>('h1, h2, h3, h4, h5, h6')]
			.filter((h) => h.id)
			.map((h) => ({ id: h.id, label: h.textContent!.trim(), level: Number(h.tagName[1]) }));
	}
	// Each heading sits under the nearest heading above it of a higher level.
	function nest(hs: Heading[]): SidebarEntry[] {
		const top: SidebarEntry[] = [];
		const open: { level: number; entry: SidebarEntry }[] = [];
		for (const h of hs) {
			const entry: SidebarEntry = { id: h.id, label: h.label, mode: 'scroll' };
			while (open.length && open[open.length - 1].level >= h.level) open.pop();
			const parent = open[open.length - 1]?.entry;
			if (parent) (parent.children ??= []).push(entry);
			else top.push(entry);
			open.push({ level: h.level, entry });
		}
		return top;
	}
	const headings = $derived(headingsIn(html));
	// Under a label, whose id has a space and so is never a heading's slug.
	const sections = $derived<SidebarEntry[]>(
		headings.length ? [{ id: 'On this page', label: 'On this page', children: nest(headings) }] : []
	);

	onMount(async () => {
		void loadWorkers();
		api('/api/board')
			.then(async (r) => {
				const b = r.ok ? await r.json() : {};
				writable = b.writable ?? false;
				flow = { lanes: b.lanes ?? [], transitions: b.transitions ?? [] };
			})
			.catch(() => (writable = false));
		const r = await api('/api/docs/tree');
		tree = await r.json();
	});

	// Read the document and draw it: when it is opened, and again on the Issues page once an issue
	// is reported there (S-0982), so the summary's new row shows, and on an issue's own page once it
	// is bumped or closed, so its count and status show.
	function load(path: string) {
		return api(`/api/docs/file?path=${encodeURIComponent(path)}`)
			.then(async (r) => {
				if (!r.ok) throw new Error((await r.json()).error ?? r.statusText);
				doc = await r.json();
				error = null;
				html = render(doc!.body, path);
				await tick();
				if (content) await enhance(content, themeState.dark);
				drawn += 1;
				// A link to one of its headings, from another document or shared, lands on it once drawn.
				const at = hashId(location.hash);
				if (at && headings.some((h) => h.id === at))
					document.getElementById(at)?.scrollIntoView?.({ block: 'start' });
			})
			.catch((e) => {
				error = e instanceof Error ? e.message : String(e);
				doc = null;
				html = '';
			});
	}

	$effect(() => {
		const path = current;
		if (!path) {
			doc = null;
			html = '';
			return;
		}
		void load(path);
	});
</script>

<svelte:head><title>{current ? current.split('/').pop() : 'Docs'} · flaiover</title></svelte:head>

<!-- S-0461: the tree of documents heads the sidebar, and the open document's headings follow it as
     scroll entries; the document, its front matter, and its threads are the content. -->
<PageSidebar label="Documents" entries={sections}>
	{#snippet header()}
		<div class="max-h-96 overflow-y-auto rounded border border-line bg-surface p-3" data-doc-tree>
			{#if tree.length}
				<DocTree nodes={tree} {current} />
			{:else}
				<p class="text-sm text-muted">Loading tree…</p>
			{/if}
		</div>
	{/snippet}
	<section class="min-w-0">
		{#if error}
			<p class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger">{error}</p>
		{:else if !current}
			<p class="text-sm text-muted">
				Pick a document from the tree. Design, docs, and wip are all here.
			</p>
		{:else}
			{#if touchingNow.length}
				<p class="mb-3 rounded border border-warn bg-warn-soft px-3 py-2 text-xs text-warn">
					Being worked on by
					{#each touchingNow as w, i (w.id)}{i ? ', ' : ' '}<a
							class="font-medium underline"
							href={resolve('/items/[id]', { id: w.id })}>{w.id}</a
						>
						{w.title}{/each}. Edits here may collide with that story's branch.
				</p>
			{/if}
			{#if writable && doc}
				<p class="mb-3 text-right text-xs">
					<a
						class="rounded border border-line px-2 py-1 hover:border-line-strong"
						href={resolve('/edit/[...path]', { path: current })}>Edit</a
					>
				</p>
			{/if}
			{#if doc?.frontMatter}
				{#snippet value(v: unknown)}
					{#if typeof v === 'object'}
						{JSON.stringify(v)}
					{:else}
						{#each splitIds(String(v)) as run, i (i)}
							{#if run.link}<IdLink id={run.text} />{:else}{run.text}{/if}
						{/each}
					{/if}
				{/snippet}
				<details class="mb-4 rounded border border-line bg-surface p-3 text-xs">
					<summary class="cursor-pointer font-medium">Front matter · {current}</summary>
					<dl class="mt-2 grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1">
						{#each Object.entries(doc.frontMatter) as [k, v] (k)}
							<dt class="text-muted">{k}</dt>
							<!-- S-1051: a value's IDs, and each list entry's, are links; an empty list, null,
							     and a nested object or list read as their JSON. -->
							<dd class="font-mono break-all">
								{#if Array.isArray(v) && v.length}
									{#each v as entry, i (i)}{i ? ', ' : ''}{@render value(entry)}{/each}
								{:else}
									{@render value(v)}
								{/if}
							</dd>
						{/each}
					</dl>
				</details>
			{/if}
			<!-- Below an issue's front matter, its actions; once flai has bumped or closed it, the page
			     reads its document again. Mounted afresh for each issue, so one's answer stays its own. -->
			{#if issue}
				{#key issue.id}
					<IssueActions
						id={issue.id}
						status={issue.status}
						{writable}
						onwritten={() => void load(current)}
					/>
				{/key}
			{/if}
			{#snippet article()}
				<article bind:this={content} class="prose max-w-none overflow-x-auto">
					<!-- eslint-disable-next-line svelte/no-at-html-tags -- markdown from the mounted repository, rendered client side -->
					{@html html}
				</article>
			{/snippet}
			<!-- The Issues page's summary is drawn between its toggle and button and the issues open
			     stories recorded on their branches (S-0900), under the Report an issue form, which
			     draws the summary again once flai has filed one (S-0982). -->
			{#if current === ISSUES_SUMMARY}
				<IssueReport
					{writable}
					onreported={() => {
						reports += 1;
						void load(current);
					}}
				/>
				<!-- Mounted again after each report, so it reads the issues again and the new row gets
				     its Create Story cell. -->
				{#key reports}
					<IssueStories {writable} {content} {drawn}>{@render article()}</IssueStories>
				{/key}
			{:else}
				{@render article()}
			{/if}
			<Threads on={current} headings={doc ? headingsOf(doc.body) : []} />
		{/if}
	</section>
</PageSidebar>
