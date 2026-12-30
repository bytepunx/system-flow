<script lang="ts">
	// Editor for one document (ADR-0023, S-0040). flai decides what may be
	// edited and whether a save is accepted; this component shows the text,
	// a preview with the explorer's renderer, and what flai answered. It opens
	// at a line, saves on a story's branch when given one, and lists flai's
	// markdown lint findings as the text is edited (S-0378). Unsaved text is kept in the browser per
	// story branch and path, and laid over the next read of the document (S-0871). The story in the
	// branch name links its item page in a new tab, so that following it leaves the editor open
	// (S-1054).
	import { api } from '$lib/api';
	import { dropDraft, keepDraft, restoreDraft } from '$lib/formdraft';
	import { docDraftKey } from '$lib/edit';
	import LogText from '$lib/components/LogText.svelte';
	import { resolve } from '$app/paths';
	import { tick, untrack } from 'svelte';
	import { themeState } from '$lib/theme.svelte';
	import { idHref } from '$lib/idlinks';
	import { projectHref } from '$lib/projectlinks';
	import { projectState } from '$lib/project.svelte';
	import { render, enhance } from '$lib/markdown';
	import {
		compose,
		headingAt,
		headingsOf,
		locate,
		offsetOfLine,
		splitRaw,
		type Saved
	} from '$lib/edit';
	import type { Flow } from '$lib/lanes';
	import { touching, type Worker } from '$lib/touches';
	import Threads from '$lib/components/Threads.svelte';
	import DismissibleNotice from '$lib/components/DismissibleNotice.svelte';

	type Doc = {
		path: string;
		content: string;
		hash: string;
		mode: 'full' | 'body' | 'none';
		reason?: string;
	};
	type Finding = { level: string; rule: string; path: string; line: number; message: string };
	type Conflict = { current: string; hash: string; diff?: string };
	type LintFinding = { line: number; rule: string; alias?: string; message: string };
	type Fields = { frontMatter: string | null; body: string; message: string };

	let {
		path,
		line,
		story,
		ondirty,
		onsaved
	}: {
		path: string;
		/** The 1-based line of the file to put the caret on once it is loaded. */
		line?: number;
		/** The story whose branch (story/S-nnnn) the document is read from and saved on. */
		story?: string;
		ondirty?: (dirty: boolean) => void;
		/** Called after flai accepted a save. */
		onsaved?: (saved: Saved) => void;
	} = $props();

	let doc = $state<Doc | null>(null);
	let frontMatter = $state<string | null>(null);
	let body = $state('');
	let message = $state('');
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	let findings = $state<Finding[]>([]);
	let conflict = $state<Conflict | null>(null);
	let busy = $state(false);
	let workers = $state<Worker[]>([]);
	// The board's lanes, whose kinds say which of the workers are underway (S-0758).
	let flow = $state<Flow>({ lanes: [], transitions: [] });
	let acknowledged = $state(false);
	let caretHeading = $state<string | null>(null);
	let threadHeading = $state<string | undefined>(undefined);
	let html = $state('');
	let preview: HTMLElement | undefined = $state();
	let bodyBox: HTMLTextAreaElement | undefined = $state();
	let frontMatterBox: HTMLTextAreaElement | undefined = $state();
	let lint = $state<LintFinding[]>([]);
	let lintError = $state<string | null>(null);
	// The host's flai answered 501: it has no doc.lint, so the editor shows no findings.
	let lintMissing = $state(false);
	let lintRun = 0;
	// The kept draft of this document: its key, the hash a stale draft saves with so the save meets
	// the conflict view, and which notice says it was laid over the read.
	let draftKey = '';
	let draftHash = $state<string | null>(null);
	let restored = $state<'restored' | 'stale' | null>(null);
	const RESTORED = {
		restored: 'Restored your unsaved changes.',
		stale:
			'Restored your unsaved changes, but the document changed since you made them. Saving shows what changed first, so you can choose which to keep.'
	};

	const content = $derived(compose(frontMatter, body));
	const dirty = $derived(doc !== null && content !== doc.content);
	const workedOn = $derived(touching(path, workers, flow));
	// Where the story in the branch name leads, with the tab's project; undefined for no story.
	const storyHref = $derived.by(() => {
		const target = story && idHref(story);
		return target && projectHref(target, projectState.current);
	});
	const blockedByTouches = $derived(workedOn.length > 0 && !acknowledged);

	$effect(() => ondirty?.(dirty));

	// Keep the operator's edits after each change, with the hash and the text as read; none for the
	// text as read.
	$effect(() => {
		const d = doc;
		const current: Fields = { frontMatter, body, message };
		if (!d || d.mode === 'none') return;
		keepDraft(draftKey, draftHash ?? d.hash, asRead(d), current);
	});

	function adopt(d: Doc) {
		doc = d;
		const parts = splitRaw(d.content);
		frontMatter = parts.frontMatter;
		body = parts.body;
		conflict = null;
		findings = [];
		draftHash = restored = null;
	}

	/** The fields the operator edits, as the document d was read. */
	function asRead(d: Doc): Fields {
		const parts = splitRaw(d.content);
		return { frontMatter: parts.frontMatter, body: parts.body, message: '' };
	}

	/** Lay the draft kept for the document over its fresh read d: the operator's text wins, and a
	 * draft of a document changed on disk since keeps its hash, so its save meets the conflict view. */
	function restore(d: Doc) {
		if (d.mode === 'none') return;
		const fresh = asRead(d);
		const kept = restoreDraft(draftKey, fresh);
		if (!kept) return;
		const f = kept.fields;
		if (f.frontMatter === fresh.frontMatter && f.body === fresh.body && f.message === '') {
			dropDraft(draftKey);
			return;
		}
		const changed = f.frontMatter !== fresh.frontMatter || f.body !== fresh.body;
		const stale = kept.conflict || (changed && kept.hash !== d.hash);
		frontMatter = f.frontMatter;
		body = f.body;
		message = f.message;
		draftHash = stale ? kept.hash : null;
		restored = stale ? 'stale' : 'restored';
	}

	const editUrl = (target: string, on?: string) =>
		`/api/docs/edit?path=${encodeURIComponent(target)}` +
		(on ? `&story=${encodeURIComponent(on)}` : '');

	async function load(target: string, on?: string, at?: number) {
		error = notice = null;
		doc = null;
		message = '';
		draftKey = docDraftKey(target, on);
		try {
			const r = await api(editUrl(target, on));
			const data = await r.json();
			if (!r.ok) throw new Error(data.error ?? r.statusText);
			adopt(data);
			restore(data);
			if (at) await goTo(at);
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
	}

	/** Put the caret at the start of a line of the file and scroll it into view. */
	async function goTo(fileLine: number) {
		await tick();
		if (!doc) return;
		const spot = locate(frontMatter, fileLine);
		// Front matter flai owns is shown read-only, not in a box: its lines go to the body's first.
		const inFrontMatter = spot.part === 'frontMatter' && !!frontMatterBox;
		const box = inFrontMatter ? frontMatterBox : bodyBox;
		if (!box) return;
		const lineNo = spot.part === 'body' || inFrontMatter ? spot.line : 1;
		const at = offsetOfLine(inFrontMatter ? (frontMatter ?? '') : body, lineNo);
		box.focus();
		box.setSelectionRange(at, at);
		// A textarea does not scroll to a caret set from code: estimate from the line height, a third
		// of the way down. Wrapped long lines above it make this land a little short.
		const height = parseFloat(getComputedStyle(box).lineHeight) || 20;
		box.scrollTop = Math.max(0, (lineNo - 1) * height - box.clientHeight / 3);
		box.scrollIntoView?.({ block: 'nearest' });
		if (!inFrontMatter) caretHeading = headingAt(body, at);
	}

	$effect(() => {
		const target = path;
		const on = story;
		acknowledged = false;
		void load(
			target,
			on,
			untrack(() => line)
		);
		api('/api/items?archived=false')
			.then(async (r) => (workers = r.ok ? await r.json() : []))
			.catch(() => (workers = []));
		api('/api/board')
			.then(async (r) => {
				const b = r.ok ? await r.json() : {};
				flow = { lanes: b.lanes ?? [], transitions: b.transitions ?? [] };
			})
			.catch(() => (flow = { lanes: [], transitions: [] }));
	});

	// A new line for the document already open moves the caret there.
	$effect(() => {
		const at = line;
		if (at && untrack(() => doc)) void goTo(at);
	});

	// flai's markdown lint of the text as it is: at once for the text as loaded, and a pause after
	// typing stops otherwise. The newest answer wins.
	$effect(() => {
		const text = content;
		const loaded = doc;
		if (!loaded || loaded.mode === 'none' || lintMissing || !loaded.path.endsWith('.md')) return;
		const run = ++lintRun;
		const timer = setTimeout(
			async () => {
				try {
					const r = await api('/api/docs/lint', {
						method: 'POST',
						headers: { 'content-type': 'application/json' },
						body: JSON.stringify({ path: loaded.path, content: text })
					});
					if (run !== lintRun) return;
					if (r.status === 501) {
						lintMissing = true;
						lint = [];
						return;
					}
					const data = await r.json().catch(() => ({}));
					if (run !== lintRun) return;
					if (!r.ok) {
						lintError = `Could not lint: ${data.error ?? r.statusText}`;
						return;
					}
					lint = data.findings ?? [];
					lintError = null;
				} catch (e) {
					if (run === lintRun)
						lintError = `Could not lint: ${e instanceof Error ? e.message : String(e)}`;
				}
			},
			text === loaded.content ? 0 : 400
		);
		return () => clearTimeout(timer);
	});

	// Preview with the explorer's renderer, a beat after typing stops.
	$effect(() => {
		const text = body;
		const target = path;
		const timer = setTimeout(async () => {
			html = render(text, target);
			await tick();
			if (preview) await enhance(preview, themeState.dark);
		}, 200);
		return () => clearTimeout(timer);
	});

	async function save(overHash?: string) {
		if (!doc || busy) return;
		busy = true;
		error = notice = null;
		findings = [];
		try {
			const r = await api('/api/docs/file', {
				method: 'PUT',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({
					path: doc.path,
					content,
					hash: overHash ?? draftHash ?? doc.hash,
					message: message || undefined,
					story
				})
			});
			const data = await r.json().catch(() => ({}));
			if (r.status === 409) {
				conflict = { current: data.current, hash: data.hash, diff: data.diff };
				error = data.error ?? 'the document changed after it was loaded';
			} else if (r.status === 422) {
				findings = data.findings ?? [];
				error = data.error ?? 'flai refused this content';
			} else if (!r.ok) {
				error = data.error ?? r.statusText;
			} else {
				notice = data.unchanged
					? 'Nothing to save: the document is unchanged.'
					: data.committed
						? `Saved and committed as ${data.commit}.`
						: data.commit_error
							? `Saved, but not committed: ${String(data.commit_error).split('\n')[0]}`
							: 'Saved. Not committed: this project leaves dashboard edits uncommitted, or it is not a git repository.';
				message = '';
				const saved: Saved = {
					path: doc.path,
					hash: data.hash,
					commit: data.commit,
					committed: data.committed
				};
				// flai may have set the updated date; take what is on disk now, or what was saved.
				const sent = { ...doc, content, hash: data.hash ?? doc.hash };
				const fresh = await api(editUrl(doc.path, story)).catch(() => null);
				adopt(fresh?.ok ? await fresh.json() : sent);
				dropDraft(draftKey);
				onsaved?.(saved);
			}
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			busy = false;
		}
	}

	function loadCurrent() {
		if (!doc || !conflict) return;
		adopt({ ...doc, content: conflict.current, hash: conflict.hash });
		error = null;
		notice = 'Loaded the current version. Your edits were discarded.';
	}

	/** Forget the kept draft and read the document again. */
	function discardDraft() {
		dropDraft(draftKey);
		void load(path, story);
	}

	function caret(e: Event) {
		const el = e.currentTarget as HTMLTextAreaElement;
		caretHeading = headingAt(body, el.selectionStart ?? 0);
	}
</script>

<!-- LogText draws flai's words and each check finding's message, each ID in them a link that opens in
     a new tab, so that what was typed stays (S-1084). -->
{#if error && !doc}
	<p class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger" role="alert">
		<LogText text={error} newTab />
	</p>
{:else if !doc}
	<p class="text-sm text-muted">Loading…</p>
{:else}
	<div class="mb-3 flex flex-wrap items-baseline gap-3">
		<h1 class="text-xl font-semibold">Edit</h1>
		<a class="font-mono text-sm underline" href={resolve('/docs/[...path]', { path: doc.path })}
			>{doc.path}</a
		>
		<!-- eslint-disable svelte/no-navigation-without-resolve -- idHref resolve()s the page; only ?project= is added -->
		{#if story}<span class="text-xs text-muted" data-testid="doc-editor-branch"
				>saves on branch <span class="font-mono"
					>story/{#if storyHref}<a
							class="font-mono underline"
							href={storyHref}
							target="_blank"
							rel="noopener"
							data-testid="id-link"
							data-id={story}>{story}</a
						>{:else}{story}{/if}</span
				></span
			>{/if}
		<!-- eslint-enable svelte/no-navigation-without-resolve -->
		{#if dirty}<span class="text-xs text-warn">unsaved changes</span>{/if}
	</div>

	{#if workedOn.length}
		<div class="mb-3 rounded border border-warn bg-warn-soft px-3 py-2 text-xs text-warn">
			<p>
				Being worked on by
				{#each workedOn as w, i (w.id)}{i ? ', ' : ' '}<a
						class="font-medium underline"
						href={resolve('/items/[id]', { id: w.id })}>{w.id}</a
					>
					{w.title}{/each}. An edit here may collide with that story's branch.
			</p>
			{#if doc.mode !== 'none'}
				<label class="mt-1 flex items-center gap-2">
					<input type="checkbox" bind:checked={acknowledged} /> I know; let me save anyway
				</label>
			{/if}
		</div>
	{/if}

	{#if restored}
		<div
			class={[
				'mb-3 flex flex-wrap items-center gap-2 rounded border px-3 py-2 text-xs',
				restored === 'stale' ? 'border-warn bg-warn-soft text-warn' : 'border-line bg-surface'
			]}
			role="status"
			data-testid="doc-draft-{restored}"
		>
			<p class="min-w-0 flex-1">{RESTORED[restored]}</p>
			<button
				type="button"
				class="rounded border border-line-strong px-2 py-0.5"
				onclick={discardDraft}>Discard them</button
			>
		</div>
	{/if}

	{#if doc.mode === 'none'}
		<p class="rounded border border-line bg-surface p-3 text-sm" role="status">
			This document cannot be edited here: <LogText text={doc.reason ?? ''} newTab />.
		</p>
	{:else}
		{#if frontMatter !== null}
			<section class="mb-3">
				<h2 class="mb-1 text-xs font-medium text-muted">
					Front matter{#if doc.mode === 'body'}
						· read-only: <LogText text={doc.reason ?? ''} newTab />{/if}
				</h2>
				{#if doc.mode === 'body'}
					<pre
						class="overflow-auto rounded border border-line bg-surface p-2 font-mono text-xs"
						data-testid="front-matter-readonly">{frontMatter}</pre>
				{:else}
					<textarea
						class="h-28 w-full rounded border border-line bg-ground p-2 font-mono text-xs"
						aria-label="Front matter (YAML)"
						spellcheck="false"
						bind:this={frontMatterBox}
						bind:value={frontMatter}></textarea>
				{/if}
			</section>
		{/if}

		<div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
			<section class="min-w-0">
				<h2 class="mb-1 text-xs font-medium text-muted">Body (markdown)</h2>
				<textarea
					class="h-[60vh] w-full rounded border border-line bg-ground p-2 font-mono text-sm"
					aria-label="Body (markdown)"
					spellcheck="true"
					bind:this={bodyBox}
					bind:value={body}
					onkeyup={caret}
					onclick={caret}></textarea>
			</section>
			<section class="min-w-0">
				<h2 class="mb-1 text-xs font-medium text-muted">Preview</h2>
				<article
					bind:this={preview}
					class="prose h-[60vh] max-w-none overflow-auto rounded border border-line bg-surface p-3"
				>
					<!-- eslint-disable-next-line svelte/no-at-html-tags -- markdown from the editor, rendered client side like the explorer -->
					{@html html}
				</article>
			</section>
		</div>

		{#if !lintMissing && doc.path.endsWith('.md')}
			<section class="mt-3 text-xs" data-testid="doc-editor-lint" aria-live="polite">
				<h2 class="font-medium text-muted">
					Markdown lint: flai's subset of the markdownlint rules, with this project's configuration.
					The markdown tier decides at acceptance.
				</h2>
				{#if lintError}
					<p class="mt-1 text-muted"><LogText text={lintError} newTab /></p>
				{:else if lint.length}
					<!-- a finding here is a button to its line, and a button can hold no link, so its message
					     stays text (S-1084) -->
					<ul class="mt-1 max-h-40 overflow-y-auto rounded border border-line">
						{#each lint as f, i (i)}
							<li>
								<button
									type="button"
									class="flex w-full gap-2 px-2 py-0.5 text-left font-mono hover:bg-surface"
									title="Go to line {f.line}"
									onclick={() => goTo(f.line)}
									><span class="text-muted">line {f.line}</span><span class="text-warn"
										>{f.rule}{f.alias ? `/${f.alias}` : ''}</span
									><span class="font-sans">{f.message}</span></button
								>
							</li>
						{/each}
					</ul>
				{:else}
					<p class="mt-1 text-muted">No findings.</p>
				{/if}
			</section>
		{/if}

		{#if notice}
			<DismissibleNotice
				class="mt-3 rounded border border-good bg-good-soft p-2 text-sm text-good"
				testid="doc-editor-notice"
				text={notice}
				ondismiss={() => (notice = null)}
			/>
		{/if}
		{#if error}
			<div
				class="mt-3 rounded border border-danger bg-danger-soft p-2 text-sm text-danger"
				role="alert"
			>
				<p><LogText text={error} newTab /></p>
				{#if findings.length}
					<ul class="mt-1 ml-4 list-disc font-mono text-xs">
						{#each findings as f (f.rule + f.path + f.line + f.message)}
							<li>{f.path}:{f.line}: {f.level}: {f.rule}: <LogText text={f.message} newTab /></li>
						{/each}
					</ul>
				{/if}
				{#if conflict}
					{#if conflict.diff}
						<p class="mt-2 text-xs">What is there now (−) against what you are saving (+):</p>
						<pre
							class="mt-1 max-h-64 overflow-auto rounded border border-line bg-ground p-2 font-mono text-xs text-ink">{conflict.diff}</pre>
					{/if}
					<div class="mt-2 flex flex-wrap gap-2">
						<button
							type="button"
							class="rounded border border-line-strong px-3 py-1"
							disabled={busy}
							onclick={loadCurrent}>Load the current version</button
						>
						<button
							type="button"
							class="rounded border border-danger px-3 py-1"
							disabled={busy}
							onclick={() => save(conflict!.hash)}>Save mine over it</button
						>
					</div>
				{/if}
			</div>
		{/if}

		<div class="mt-3 flex flex-wrap items-center gap-2">
			<input
				class="min-w-0 flex-1 rounded border border-line bg-ground px-2 py-1 text-sm"
				placeholder="What changed (optional, becomes the commit subject)"
				aria-label="What changed"
				bind:value={message}
			/>
			<button
				type="button"
				class="rounded bg-primary px-3 py-1 text-sm text-on-primary disabled:opacity-50"
				disabled={busy || !dirty || blockedByTouches}
				onclick={() => save()}>{busy ? 'Saving…' : 'Save'}</button
			>
		</div>

		<div class="mt-4 flex flex-wrap items-center gap-2 text-xs">
			<button
				type="button"
				class="rounded border border-line px-2 py-1 disabled:opacity-50"
				disabled={!caretHeading}
				onclick={() => (threadHeading = caretHeading ?? undefined)}
				>Open a thread on {caretHeading
					? `“${caretHeading}”`
					: 'the heading under the cursor'}</button
			>
			<span class="text-muted">Click in the body to pick the heading.</span>
		</div>
	{/if}

	<Threads on={doc.path} headings={headingsOf(body)} compose={threadHeading} />
{/if}
