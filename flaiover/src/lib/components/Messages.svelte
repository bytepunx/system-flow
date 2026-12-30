<script lang="ts">
	// Conversations between the agents of two stories (S-0336, ADR-0120): read from wip/messages
	// through /api/messages, open before closed, and read-only, since only the two stories' agents
	// write them. `story` narrows them to that story's and names the other side of each; without it,
	// every conversation of the project, each with both its stories (the messages page).
	import { api } from '$lib/api';
	import { render } from '$lib/markdown';
	import { resolve } from '$app/paths';
	import { onMount, tick } from 'svelte';
	import { follow } from '$lib/events';
	import { localTime } from '$lib/localtime';
	import { age } from '$lib/age';
	import { idKind } from '$lib/idlinks';
	import IdLink from './IdLink.svelte';
	import LogText from './LogText.svelte';

	type Entry = { at: string; author: string; story: string; text: string };
	/** Paths the holding story shared with the ready story it held on overlap (S-0334), and the split. */
	type Share = {
		holder: string;
		held: string;
		paths: string[];
		/** Who changes what, markdown. */
		split: string;
		by: string;
		at: string;
	};
	type Conversation = {
		id: string;
		title: string;
		from: string;
		to: string;
		about: string[];
		status: 'open' | 'closed';
		closed: boolean;
		closed_reason: string;
		/** The story whose reply it waits for while open, '' once closed. */
		awaiting: string;
		participants: string[];
		created: string;
		updated: string;
		path: string;
		entries: Entry[];
		/** Absent from a flai older than S-0334's: none. */
		shares?: Share[];
	};

	let {
		story
	}: {
		/** A story's ID: only its conversations, each labelled by the other story (a story's page). */
		story?: string;
	} = $props();

	let conversations = $state<Conversation[]>([]);
	let showClosed = $state(false);
	let notice = $state<string | null>(null);
	let loaded = $state(false);
	let now = $state(Date.now());
	/** The conversation the address names, whose entries are shown even when it is closed (S-1053). */
	let target = $state('');

	/** The conversations, the closed ones too when all is set, or the refusal when the read fails. */
	async function read(all: boolean): Promise<Conversation[] | { error: string }> {
		const query = [story && `story=${encodeURIComponent(story)}`, all && 'all=1'].filter(Boolean);
		const r = await api(`/api/messages${query.length ? '?' + query.join('&') : ''}`);
		if (r.ok) return await r.json();
		const data = await r.json().catch(() => ({}));
		return { error: data.error ?? r.statusText };
	}
	async function load() {
		const list = await read(showClosed);
		if (!Array.isArray(list)) {
			notice = `could not read the conversations: ${list.error}`;
			return;
		}
		notice = null;
		conversations = list;
		now = Date.now();
		const first = !loaded;
		loaded = true;
		// A board card links a conversation by its ID (S-0338): the list arrives after the page, so
		// the browser's own jump to the anchor finds nothing, and the first load makes it.
		if (first) await seek();
	}
	// The conversation the address names is brought into view, on the first load and when a link on
	// the page changes the hash (S-1053). One that is not among the open ones may be closed: the same
	// read with the closed ones looks for it once, and only when it is there is show closed turned on
	// and the list read so shown. An ID that names none, or a read that fails, leaves the list as it is.
	let sought: string | undefined;
	async function seek() {
		const id = decodeURIComponent(location.hash.slice(1));
		if (!id) return;
		const absent = !conversations.some((c) => c.id === id);
		if (absent && idKind(id) === 'conversation' && !showClosed && id !== sought) {
			sought = id;
			const all = await read(true);
			if (!Array.isArray(all) || !all.some((c) => c.id === id)) return;
			conversations = all;
			showClosed = true;
		}
		target = id;
		await tick();
		document.getElementById(id)?.scrollIntoView();
	}
	$effect(() => {
		void story;
		void showClosed;
		void load();
	});
	// A conversation's file is under the wip folder, so a document to $lib/changes; its stories'
	// states, which close it, are items.
	onMount(() => follow(['document', 'item'], () => void load()));
	onMount(() => {
		const changed = () => void seek();
		addEventListener('hashchange', changed);
		return () => removeEventListener('hashchange', changed);
	});

	/**
	 * The thread an escalation opened, as flai's escalatedText words the entry it adds, and the
	 * escalating story, whose thread it is; the last such entry wins.
	 */
	function escalation(c: Conversation): { thread: string; story: string } | null {
		for (const e of [...c.entries].reverse()) {
			const m = /^Asked the operator on (TH-\d+)/.exec(e.text);
			if (m) return { thread: m[1], story: e.story };
		}
		return null;
	}
	const since = (at: string) => age(Math.max(0, (now - Date.parse(at)) / 1000));
	const item = (id: string) => resolve('/items/[id]', { id });
	// A conversation reads as closed when either story is done, not only when its file says so.
	const badge = (c: Conversation) =>
		c.closed ? 'bg-raised text-ink-soft' : 'bg-warn-soft text-warn';
</script>

{#snippet storyLink(id: string)}
	<a class="font-mono text-xs underline" href={item(id)} data-story={id}>{id}</a>
{/snippet}

<section class="mt-6 text-sm" data-messages={story ?? 'all'}>
	<div class="flex flex-wrap items-center gap-3">
		<h2 class="font-medium">Messages</h2>
		<label class="text-xs text-muted"
			><input type="checkbox" bind:checked={showClosed} /> show closed</label
		>
	</div>
	{#if notice}<p class="mt-2 text-xs text-danger">{notice}</p>{/if}
	{#if loaded && conversations.length === 0}
		<p class="mt-2 text-xs text-muted" data-empty>
			{showClosed ? 'No conversations here.' : 'No open conversations here.'}
		</p>
	{/if}
	{#if conversations.length}
		<ul class="mt-3 space-y-3">
			{#each conversations as c (c.id)}
				{@const raised = escalation(c)}
				<li id={c.id} class="rounded border border-line bg-surface p-3" data-conversation={c.id}>
					<header class="flex flex-wrap items-center gap-2">
						<!-- Its permalink, which opens it on the messages page, closed or not (S-1053). -->
						<IdLink id={c.id} class="text-xs text-muted" />
						<span class="font-medium"><LogText text={c.title} /></span>
						<span class="rounded px-1.5 py-0.5 text-[10px] uppercase {badge(c)}"
							>{c.closed ? 'closed' : 'open'}</span
						>
						{#if raised}
							<!-- eslint-disable svelte/no-navigation-without-resolve -- the item is resolve()d; the rule does not follow the thread added to it -->
							<a
								class="rounded bg-danger-soft px-1.5 py-0.5 text-[10px] text-danger uppercase underline"
								href={item(raised.story) + `?thread=${encodeURIComponent(raised.thread)}`}
								data-escalated={raised.thread}>escalated on {raised.thread}</a
							>
							<!-- eslint-enable svelte/no-navigation-without-resolve -->
						{/if}
					</header>
					<p class="mt-1 flex flex-wrap items-center gap-x-2 text-xs text-muted">
						{#if story === c.from}
							<span data-with>to {@render storyLink(c.to)}</span>
						{:else if story === c.to}
							<span data-with>from {@render storyLink(c.from)}</span>
						{:else}
							<span data-between>{@render storyLink(c.from)} → {@render storyLink(c.to)}</span>
						{/if}
						{#if c.closed}
							<span data-closed
								>closed{#if c.closed_reason}: <LogText text={c.closed_reason} />{/if}</span
							>
						{:else if c.awaiting === story}
							<span data-awaiting={c.awaiting}>awaits this story</span>
						{:else if c.awaiting}
							<span data-awaiting={c.awaiting}>awaits {@render storyLink(c.awaiting)}</span>
						{/if}
						<span title={localTime(c.updated)} data-age>updated {since(c.updated)} ago</span>
					</p>
					{#if c.about.length}
						<ul class="mt-1 flex flex-wrap gap-1 text-xs" aria-label="about">
							{#each c.about as p (p)}<li><code data-about>{p}</code></li>{/each}
						</ul>
					{/if}
					{#each c.shares ?? [] as s, i (i)}
						<div
							class="mt-2 rounded border border-line bg-raised px-3 py-2 text-xs"
							data-share={s.holder}
						>
							<p class="flex flex-wrap items-center gap-x-1 text-muted">
								{@render storyLink(s.holder)} shared
								{#each s.paths as p (p)}<code class="text-ink" data-shared>{p}</code>{/each}
								with {@render storyLink(s.held)},
								<span title={localTime(s.at)} data-share-at>by {s.by} {since(s.at)} ago</span>
							</p>
							<!-- The split is markdown, as an entry's text is. -->
							<div
								class="prose prose-sm mt-1 max-w-none [&>:first-child]:mt-0 [&>:last-child]:mb-0"
								data-split
							>
								<!-- eslint-disable-next-line svelte/no-at-html-tags -- repository markdown, rendered client side as every document is -->
								{@html render(s.split, '')}
							</div>
						</div>
					{/each}
					<!-- An open conversation's entries are shown, a closed one's on request. -->
					<details class="mt-2" open={!c.closed || c.id === target}>
						<summary class="cursor-pointer text-xs text-muted"
							>{c.entries.length}
							{c.entries.length === 1 ? 'entry' : 'entries'}</summary
						>
						<ol class="mt-2 space-y-2">
							{#each c.entries as e, i (i)}
								<li class="flex flex-col items-start text-sm" data-entry={e.story}>
									<div class="text-xs text-muted">
										<span class="font-mono">{localTime(e.at)}</span>
										{e.author}
										<!-- The story the entry was written from, linked to its page (S-1053). -->
										{#if e.story}<IdLink id={e.story} />{/if}
									</div>
									<!-- Entries are markdown, as they are in the conversation's file; authors write
									     repository paths, so relative links resolve from the root. -->
									<div
										class="prose prose-sm mt-0.5 max-w-[85%] rounded-lg border border-line bg-raised px-3 py-2 [&>:first-child]:mt-0 [&>:last-child]:mb-0"
									>
										<!-- eslint-disable-next-line svelte/no-at-html-tags -- repository markdown, rendered client side as every document is -->
										{@html render(e.text, '')}
									</div>
								</li>
							{/each}
						</ol>
					</details>
				</li>
			{/each}
		</ul>
	{/if}
</section>
