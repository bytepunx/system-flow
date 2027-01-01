<script lang="ts">
	// Threads anchored to a document or item (ADR-0020): read from
	// wip/threads, written through flai. `on` is a repository path or item ID;
	// without it, every thread of the project, each linking to its anchor, and no
	// new thread, which needs an anchor (the threads page, S-0173).
	import { api } from '$lib/api';
	import { markdownInto, slug } from '$lib/markdown';
	import { editLink, type EditLink } from '$lib/filelinks';
	import { resolve } from '$app/paths';
	import { onMount, tick } from 'svelte';
	import { follow } from '$lib/events';
	import { localTime } from '$lib/localtime';
	import type { StoryActivity } from '$lib/activity';
	import { actionsOf, type Action } from '$lib/actions';
	import type { WaiverAsk as Ask } from '$lib/waivers';
	import Actions from './Actions.svelte';
	import IdLink from './IdLink.svelte';
	import LogText from './LogText.svelte';
	import WaiverAsk from './WaiverAsk.svelte';

	type Source = { path: string; heading?: string };
	type Entry = {
		at: string;
		author: string;
		text: string;
		operator?: boolean;
		/** A recommendation the operator confirms to make it the answer, and what it cites (ADR-0090). */
		recommendation?: boolean;
		source?: Source | null;
		/** Set when the entry is an answer the delegate gave in the operator's place (ADR-0433); its text says the same in words. */
		decision?: { act?: string } | null;
		/** Set when the entry is the delegate leaving the thread to the operator; its text says why (ADR-0433). */
		leave?: { credential?: string } | null;
		/** The steps the entry offers as buttons, as threads.list serves them (ADR-0402); decoded before drawing. */
		actions?: unknown;
	};
	type Thread = {
		id: string;
		title: string;
		anchor: { path: string; heading?: string; item?: string };
		status: 'open' | 'answered' | 'resolved';
		participants: string[];
		updated: string;
		entries: Entry[];
		/** The recommendation awaiting the operator's confirmation, if any (ADR-0090). */
		pending_recommendation?: Entry | null;
		/** The criteria it asks the operator to waive, and what became of each (ADR-0408). */
		waiver_ask?: Ask;
		/** Its opener, or the delegate, marked it as needing a credential (ADR-0433). */
		needs_credential?: boolean;
		/** The delegate's decision whose act waits for the operator, until they write or it is resolved (ADR-0433). */
		waiting_act?: Entry | null;
	};

	let {
		on,
		headings = [],
		writable = true,
		compose,
		select,
		agent,
		story,
		also = []
	}: {
		on?: string;
		/** More items whose threads are listed beside on's, such as a story's tasks on its review page (S-1066). */
		also?: string[];
		headings?: string[];
		writable?: boolean;
		/** A heading to start a new thread on: opens the composer with it selected (the editor's "open a thread on this heading", S-0040). */
		compose?: string;
		/** A thread to open on, such as the one an inbox entry leads to (S-0155). */
		select?: string;
		/** What the story's agent is doing, on a story's page (S-0154). */
		agent?: StoryActivity;
		/** The story whose branch a file a thread names is saved on when opened in the editor from here (S-0378). */
		story?: string;
	} = $props();

	let threads = $state<Thread[]>([]);
	/** Whether the first read has listed the threads, so a select not among them is known absent. */
	let loaded = $state(false);
	let showResolved = $state(false);
	let notice = $state<string | null>(null);
	/** The steps the refusal in notice names, such as waiving what a thread asks for (ADR-0402). */
	let steps = $state<Action[]>([]);
	/** The thread whose resolve is being given a reason, and each thread's reason (ADR-0408). */
	let resolving = $state<string | null>(null);
	let reasons = $state<Record<string, string>>({});
	let composing = $state(false);
	let title = $state('');
	let text = $state('');
	let heading = $state('');
	let replies = $state<Record<string, string>>({});
	// One thread is shown at a time (S-0133). The one being read is held by ID so a reload
	// keeps it; when it drops out of the list, the thread now in its place is shown.
	let current = $state<string | null>(null);
	const index = $derived(
		Math.max(
			0,
			threads.findIndex((t) => t.id === current)
		)
	);
	const shown = $derived(threads[index]);
	// A thread longer than LATEST entries shows only its last ones until the reader asks for the
	// earlier ones, per thread and kept while paging (S-0153, TH-0035).
	const LATEST = 2;
	let earlier = $state<Record<string, boolean>>({});

	/**
	 * Whether the story's agent is at work on the operator's reply, or the delegate's decision in
	 * their place (ADR-0433), that ends this thread (S-0154):
	 * it runs, or it ended asking this thread and flai is starting it again now that it is answered.
	 * A decision whose act waits for the operator answers nobody yet.
	 */
	function working(t: Thread): boolean {
		const last = t.entries.at(-1);
		if (!agent || t.status === 'resolved' || t.waiting_act) return false;
		if (!(last?.operator || last?.decision)) return false;
		return agent.state === 'working' || (agent.state === 'waiting' && agent.thread === t.id);
	}

	/** Whether the thread needs a credential and still awaits the operator's answer. */
	const awaitsCredential = (t: Thread) =>
		!!t.needs_credential &&
		t.status !== 'resolved' &&
		(t.status !== 'answered' || !!t.pending_recommendation);
	/** What credential is needed, in the delegate's words; none when the opener marked the thread, whose first entry says it. */
	const credentialOf = (t: Thread) =>
		t.entries.findLast((e) => e.leave?.credential)?.leave?.credential;

	$effect(() => {
		if (compose && writable) {
			heading = compose;
			composing = true;
		}
	});
	/** Left and Right page while an arrow of a pager has focus (S-0153). */
	function keys(e: KeyboardEvent) {
		const step = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
		if (!step) return;
		e.preventDefault();
		go(step);
	}

	async function read(anchor: string | undefined, all = showResolved): Promise<Thread[] | null> {
		const query = [anchor && `on=${encodeURIComponent(anchor)}`, all && 'all=1'].filter(Boolean);
		const r = await api(`/api/threads${query.length ? '?' + query.join('&') : ''}`);
		return r.ok ? ((await r.json()) ?? []) : null;
	}
	/** The anchors whose threads are listed: on's, and also's beside it. */
	const anchors = () => [on, ...(on ? also : [])];
	// The anchors the list was last read for: when they change, as the item page reuses this between
	// items, the list is not known again until it is read for the new ones, and a link's thread is
	// looked for afresh; a read for the old ones that answers late is passed over.
	let anchored: string | undefined;
	async function load() {
		const key = anchored;
		const [own, ...more] = await Promise.all(anchors().map((a) => read(a)));
		if (!own || key !== anchored) return;
		loaded = true;
		const was = index;
		// a task's threads, by ID, after the item's own; one read twice is listed once
		const extra = more.flatMap((m) => m ?? []).sort((a, b) => a.id.localeCompare(b.id));
		threads = [
			...own,
			...extra.filter(
				(t, i) => !own.some((o) => o.id === t.id) && extra.findIndex((x) => x.id === t.id) === i
			)
		];
		if (!threads.some((t) => t.id === current))
			current = threads[Math.min(was, threads.length - 1)]?.id ?? null;
		// waived meanwhile, here or elsewhere: the refusal that asked for it is over
		const asks = threads.flatMap((t) => t.waiver_ask ?? []);
		if (steps.length && asks.length && !asks.some((a) => a.unsettled.length)) {
			notice = null;
			steps = [];
		}
	}
	function go(step: number) {
		const t = threads[index + step];
		if (t) current = t.id;
	}
	// The thread a link names is opened, and the section brought into view, once it is in the
	// list; a reload after the reader pages away leaves them where they are (S-0155).
	let section = $state<HTMLElement>();
	let selected: string | undefined;
	$effect(() => {
		if (!select || select === selected || !threads.some((t) => t.id === select)) return;
		selected = current = select;
		void tick().then(() => section?.scrollIntoView?.({ block: 'start' }));
	});
	// A thread a link names that is not among the open ones may be resolved (S-1053): the same read
	// with the resolved ones looks for it once, and only when it is there is show resolved turned
	// on, so the reload lists it and the effect above opens it. An ID that names none, or a read
	// that fails, leaves the list as it is.
	let sought: string | undefined;
	$effect(() => {
		if (!select || !loaded || showResolved || select === sought) return;
		if (select === selected || threads.some((t) => t.id === select)) return;
		sought = select;
		void seek(select);
	});
	async function seek(id: string) {
		const key = anchored;
		const lists = await Promise.all(anchors().map((a) => read(a, true)));
		if (key === anchored && lists.some((l) => l?.some((t) => t.id === id))) showResolved = true;
	}
	$effect(() => {
		const key = anchors().join(' ');
		void showResolved;
		if (key !== anchored) {
			anchored = key;
			loaded = false;
			sought = undefined;
		}
		void load();
	});
	// A reply, a new thread, or a resolution by anyone shows without a reload (S-0154); a thread's
	// story is read from the items, so their changes count too (S-0161).
	onMount(() => follow(['thread', 'item'], () => void load()));

	async function post(path: string, body: Record<string, unknown>) {
		notice = null;
		steps = [];
		const r = await api(path, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify(body)
		});
		const data = await r.json().catch(() => ({}));
		if (!r.ok) {
			notice = `refused: ${data.error ?? r.statusText}`;
			steps = actionsOf(data.actions);
		}
		await load();
		return r.ok ? data : null;
	}

	async function open() {
		if (!on || !title.trim() || !text.trim()) return;
		const opened = await post('/api/threads', { on, heading: heading || undefined, title, text });
		if (opened) {
			if (typeof opened.id === 'string') current = opened.id;
			title = text = heading = '';
			composing = false;
		}
	}
	async function reply(id: string) {
		const t = replies[id]?.trim();
		if (!t) return;
		if (await post(`/api/threads/${id}/reply`, { text: t })) replies[id] = '';
	}
	/** Resolves a thread at once, or asks for the reason it needs while a waiver it asks for is not settled. */
	async function resolveThread(t: Thread) {
		if (t.waiver_ask?.needs_reason) {
			resolving = t.id;
			return;
		}
		// refused with a step, the page was behind: the thread read since says it needs a reason
		if (!(await post(`/api/threads/${t.id}/resolve`, {})) && steps.length) resolving = t.id;
	}
	async function resolveWith(id: string) {
		const reason = reasons[id]?.trim();
		if (!reason) return;
		if (await post(`/api/threads/${id}/resolve`, { reason })) {
			reasons[id] = '';
			resolving = null;
		}
	}
	/** Once a waiver passed, the refusal that asked for it is over. */
	function waived() {
		notice = null;
		steps = [];
		resolving = null;
		void load();
	}
	// flai ends an entry that cites a source with a `Source: <path> § <heading>` paragraph; it is
	// shown as a link to the document and heading instead (ADR-0090).
	const body = (e: Entry) => (e.source ? e.text.replace(/\n\nSource: [^\n]*$/, '') : e.text);
	const edit = (path: string) => editLink({ path }, { story });
	const sourceHref = (s: Source) =>
		resolve('/docs/[...path]', { path: s.path }) + (s.heading ? `#${slug(s.heading)}` : '');
	const badge: Record<Thread['status'], string> = {
		open: 'bg-warn-soft text-warn  ',
		answered: 'bg-info-soft text-info  ',
		resolved: 'bg-raised text-ink-soft  '
	};
</script>

<!-- Beside a file a thread names, a control that opens it in the editor (S-0378). -->
{#snippet editButton(link: EditLink | null)}
	{#if link}
		<button
			type="button"
			class="ml-1 rounded px-1 text-xs text-muted hover:text-ink"
			data-edit={link.path}
			aria-label={link.label}
			title={link.label}
			onclick={link.open}
			><svg
				viewBox="0 0 16 16"
				width="12"
				height="12"
				fill="none"
				stroke="currentColor"
				stroke-width="1.5"
				aria-hidden="true"><path d="M11 2.5 13.5 5 5 13.5H2.5V11z" /></svg
			></button
		>
	{/if}
{/snippet}

<!-- One thread at a time (S-0133). The pager reads `← n of m →` and sits beside the heading,
     with a second one under the thread for a reader who has scrolled to its end (S-0153). -->
{#snippet pager(where: 'above' | 'below')}
	{#if threads.length > 1}
		<nav
			class="flex items-center gap-1 text-xs {where === 'below' ? 'mt-3' : ''}"
			aria-label="threads {where}"
			data-pager={where}
		>
			<button
				type="button"
				class="rounded border border-line-strong px-2 py-1 hover:bg-raised disabled:opacity-40"
				aria-label="previous thread"
				onkeydown={keys}
				disabled={index === 0}
				onclick={() => go(-1)}>←</button
			>
			<span
				class="min-w-[4.5em] text-center tabular-nums"
				aria-live={where === 'above' ? 'polite' : 'off'}>{index + 1} of {threads.length}</span
			>
			<button
				type="button"
				class="rounded border border-line-strong px-2 py-1 hover:bg-raised disabled:opacity-40"
				aria-label="next thread"
				onkeydown={keys}
				disabled={index === threads.length - 1}
				onclick={() => go(1)}>→</button
			>
		</nav>
	{/if}
{/snippet}

<section bind:this={section} class="mt-6 text-sm" data-threads={on ?? 'all'}>
	<div class="flex flex-wrap items-center gap-3">
		<h2 class="font-medium">Threads</h2>
		{@render pager('above')}
		<label class="text-xs text-muted"
			><input type="checkbox" bind:checked={showResolved} /> show resolved</label
		>
		{#if writable && on}
			<button
				type="button"
				class="ml-auto rounded border border-line-strong px-2 py-1 text-xs"
				onclick={() => (composing = !composing)}>{composing ? 'cancel' : 'new thread'}</button
			>
		{/if}
	</div>
	{#if notice}<p class="mt-2 text-xs text-danger">{notice}</p>{/if}
	{#if steps.length && !actionsOf(shown?.waiver_ask?.actions).length}
		<!-- Not beside the same step drawn with what the thread asks to waive. -->
		<div class="mt-1" data-refusal-actions>
			<Actions actions={steps} onEnded={(_, end) => end.state === 'passed' && waived()} />
		</div>
	{/if}
	{#if composing}
		<form
			class="mt-3 space-y-2 rounded border border-line bg-surface p-3"
			onsubmit={(e) => {
				e.preventDefault();
				void open();
			}}
		>
			<input
				class="w-full rounded border border-line-strong px-2 py-1 text-sm"
				placeholder="title"
				bind:value={title}
			/>
			{#if headings.length}
				<select
					class="w-full rounded border border-line-strong px-2 py-1 text-xs"
					bind:value={heading}
				>
					<option value="">whole document</option>
					{#each headings as h (h)}<option value={h}>{h}</option>{/each}
				</select>
			{/if}
			<textarea
				class="w-full rounded border border-line-strong px-2 py-1 text-sm"
				rows="3"
				placeholder="what do you want to ask or say?"
				bind:value={text}></textarea>
			<button type="submit" class="rounded bg-primary px-3 py-1 text-xs text-on-primary"
				>post</button
			>
		</form>
	{/if}
	{#if threads.length === 0}
		<p class="mt-2 text-xs text-muted">No threads here.</p>
	{/if}
	{#if shown}
		{@const t = shown}
		{@const hidden = earlier[t.id] ? 0 : Math.max(0, t.entries.length - LATEST)}
		<article class="mt-3 rounded border border-line bg-surface p-3" data-thread={t.id}>
			<header class="flex flex-wrap items-center gap-2">
				<!-- Its permalink, which opens it on the threads page, resolved or not (S-1053). -->
				<IdLink id={t.id} class="text-xs text-muted" />
				<span class="font-medium"><LogText text={t.title} /></span>
				<span class="rounded px-1.5 py-0.5 text-[10px] uppercase {badge[t.status]}">{t.status}</span
				>
				{#if t.anchor.heading}<span class="text-xs text-muted">§ {t.anchor.heading}</span>{/if}
				{#if t.anchor.item && t.anchor.item !== on}
					<a class="text-xs underline" href={resolve('/items/[id]', { id: t.anchor.item })}
						>{t.anchor.item}</a
					>
				{:else if !t.anchor.item && t.anchor.path !== on}
					<a
						class="text-xs underline"
						href={resolve('/docs/[...path]', { path: t.anchor.path })}
						data-anchor={t.anchor.path}>{t.anchor.path}</a
					>{@render editButton(edit(t.anchor.path))}
				{/if}
			</header>
			<!-- What the thread wants of the operator that no agent can do, in words flai serves as
			     data and drawn as text (ADR-0433). -->
			{#if awaitsCredential(t)}
				{@const needed = credentialOf(t)}
				<div
					class="mt-2 rounded border border-warn bg-warn-soft p-2 text-xs text-warn"
					data-needs-credential={t.id}
				>
					{#if needed}
						<p>This thread needs a credential from you:</p>
						<p class="my-1 font-medium wrap-anywhere whitespace-pre-line">{needed}</p>
					{:else}
						<p>This thread needs a credential from you. Its first entry says what is needed.</p>
					{/if}
					<p>Never write the credential itself on the thread.</p>
				</div>
			{/if}
			{#if t.waiting_act?.decision?.act && t.status !== 'resolved'}
				<div
					class="mt-2 rounded border border-warn bg-warn-soft p-2 text-xs text-warn"
					data-waiting-act={t.id}
				>
					<p>The delegate decided this thread, and this act is yours to do:</p>
					<p class="my-1 font-medium wrap-anywhere whitespace-pre-line">
						{t.waiting_act.decision.act}
					</p>
					<p>Once it is done, say so: reply, or resolve the thread.</p>
				</div>
			{/if}
			<!-- A long thread shows its last entries, the earlier ones behind a toggle (S-0153). -->
			{#if t.entries.length > LATEST}
				<button
					type="button"
					class="mt-2 text-xs text-muted underline"
					data-earlier={t.id}
					aria-expanded={!hidden}
					onclick={() => (earlier[t.id] = !earlier[t.id])}
					>{hidden
						? `show ${hidden} earlier ${hidden === 1 ? 'entry' : 'entries'}`
						: 'hide earlier entries'}</button
				>
			{/if}
			<!-- The operator's entries sit on the right in the primary tint, agents' on the left in
			     the neutral one, so who said what reads at a glance (S-0127). -->
			<ol class="mt-2 space-y-2">
				{#each t.entries.slice(hidden) as e (e.at + e.author)}
					{@const actions = actionsOf(e.actions)}
					<li
						class="flex flex-col text-sm {e.operator ? 'items-end' : 'items-start'}"
						data-from={e.operator ? 'operator' : 'agent'}
					>
						<div class="text-xs text-muted">
							<span class="font-mono">{localTime(e.at)}</span>
							{e.author}
							{#if e.recommendation}<span
									class="ml-1 rounded border border-info px-1.5 py-0.5 text-[10px] text-info uppercase"
									data-recommendation>recommendation</span
								>{/if}
							{#if e.decision}<span
									class="ml-1 rounded border border-info px-1.5 py-0.5 text-[10px] text-info uppercase"
									data-decision>decision</span
								>{/if}
							{#if e.leave}<span
									class="ml-1 rounded border border-info px-1.5 py-0.5 text-[10px] text-info uppercase"
									data-leave>left to you</span
								>{/if}
						</div>
						<!-- Entries are markdown, as they are in the thread's file (S-0126). Authors write
						     repository paths, so relative links resolve from the root, and each file an
						     entry links or names in code opens in the editor (S-0378). -->
						<div
							class="prose prose-sm mt-0.5 max-w-[85%] rounded-lg border px-3 py-2 wrap-anywhere [&>:first-child]:mt-0 [&>:last-child]:mb-0 {e.operator
								? 'border-primary bg-primary-soft'
								: 'border-line bg-raised'}"
							{@attach markdownInto(body(e), '', { story })}
						></div>
						<!-- The entry's actions, under its text: each a button that runs its step and follows
						     it to its outcome, or which host action it waits for (ADR-0402, S-1032). -->
						{#if actions.length}
							<div class="mt-1" data-entry-actions>
								<Actions {actions} />
							</div>
						{/if}
						{#if e.source}
							<!-- eslint-disable svelte/no-navigation-without-resolve -- the path is resolve()d; the rule does not follow the heading added to it -->
							<p class="mt-0.5 text-xs text-muted" data-source>
								Source:
								<a class="underline" href={sourceHref(e.source)}
									>{e.source.path}{e.source.heading ? ` § ${e.source.heading}` : ''}</a
								>{@render editButton(edit(e.source.path))}
							</p>
							<!-- eslint-enable svelte/no-navigation-without-resolve -->
						{/if}
					</li>
				{/each}
			</ol>
			{#if working(t)}
				<!-- On the agent's side, where its answer will appear; still for a reader who asks for less motion. -->
				<p
					class="mt-2 flex items-center gap-2 text-xs text-muted"
					role="status"
					data-testid="agent-working"
				>
					<span class="flex gap-1" aria-hidden="true">
						{#each [0, 150, 300] as delay (delay)}
							<span
								class="h-1.5 w-1.5 rounded-full bg-dot-working motion-safe:animate-bounce"
								style="animation-delay: {delay}ms"
							></span>
						{/each}
					</span>
					{agent?.run.agent || 'the agent'} is working on {t.entries.at(-1)?.operator
						? 'your reply'
						: "the delegate's decision"}
				</p>
			{/if}
			{#if t.pending_recommendation}
				<!-- A recommendation is no answer until the operator confirms it (ADR-0090). -->
				<div class="mt-2 flex items-center gap-2 text-xs" data-pending={t.id}>
					<span class="text-muted"
						>{t.pending_recommendation.author}'s recommendation awaits your confirmation</span
					>
					{#if writable}
						<button
							type="button"
							class="rounded bg-primary px-2 py-1 text-on-primary"
							data-confirm={t.id}
							onclick={() => post(`/api/threads/${t.id}/confirm`, {})}>Confirm</button
						>
					{/if}
				</div>
			{/if}
			{#if t.waiver_ask}
				<WaiverAsk
					ask={t.waiver_ask}
					writable={writable && t.status !== 'resolved'}
					here={on === t.waiver_ask.story}
					onWaived={waived}
				/>
			{/if}
			{#if writable && resolving === t.id && t.status !== 'resolved' && t.waiver_ask?.needs_reason}
				<!-- Resolved in silence, the agent would be told nothing and the story stay held (I-0556). -->
				<form
					class="mt-2 space-y-1 text-xs"
					data-resolve-reason={t.id}
					onsubmit={(e) => {
						e.preventDefault();
						void resolveWith(t.id);
					}}
				>
					<label class="block text-muted" for="resolve-{t.id}"
						><IdLink id={t.waiver_ask.story} /> stays out of review until each criterion is ticked or
						waived. Say what its agent is to do instead.</label
					>
					<div class="flex flex-wrap gap-2">
						<input
							id="resolve-{t.id}"
							class="min-w-0 flex-1 rounded border border-line-strong px-2 py-1"
							placeholder="reason"
							bind:value={reasons[t.id]}
						/>
						<button
							type="submit"
							class="rounded border border-line-strong px-2 py-1 disabled:opacity-60"
							disabled={!reasons[t.id]?.trim()}>Resolve without waiving</button
						>
						<button
							type="button"
							class="rounded border border-line-strong px-2 py-1"
							onclick={() => (resolving = null)}>Cancel</button
						>
					</div>
				</form>
			{/if}
			{#if writable}
				<form
					class="mt-2 flex gap-2"
					onsubmit={(e) => {
						e.preventDefault();
						void reply(t.id);
					}}
				>
					<input
						class="min-w-0 flex-1 rounded border border-line-strong px-2 py-1 text-xs"
						placeholder="reply"
						bind:value={replies[t.id]}
					/>
					<button type="submit" class="rounded border border-line-strong px-2 py-1 text-xs"
						>reply</button
					>
					{#if t.status !== 'resolved'}
						<button
							type="button"
							class="rounded border border-line-strong px-2 py-1 text-xs"
							onclick={() => resolveThread(t)}>resolve</button
						>
					{/if}
				</form>
			{/if}
		</article>
	{/if}
	{@render pager('below')}
</section>
