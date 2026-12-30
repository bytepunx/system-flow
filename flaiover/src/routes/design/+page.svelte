<script lang="ts">
	// /design: the project's design system (S-0382), flai's design.get through /api/design: the token
	// file's problems, its tokens laid out, its guidance rendered from the document the answer names,
	// and the tokens previewed on sample components in light and dark. A project with no token file
	// is told so, and, while the dashboard can write, offers Start the design system (S-1045):
	// design.init through Actions (ADR-0402), followed by its answer, after which the page reads the
	// design system again. Both are read again when a document changes.
	// Edit tokens (S-0383) changes the tokens in place, one TokenEditor per namespace, and the
	// preview, the token sheet, and the contrast follow the edits before anything is saved. Save
	// writes the edits into the token file's raw text, read through /api/design/tokens, and saves it
	// through flai's file.save; flai's refusal or a change made meanwhile is shown with the edits
	// kept, and a flai too old to save draws UpgradeNotice (S-1038), the edits kept too. A document change while editing refreshes only the saved tokens, and
	// leaving with unsaved changes asks first.
	// The unsaved edits are kept in this browser per project (S-0441, ADR-0151): written on each
	// change, restored over the saved tokens when the page loads again, and dropped once saved or
	// discarded. A draft another tab writes, or drops from the Components page, is taken up here.
	// Proposals (S-0384) lists the open stories whose branches change the token file or the
	// guidance, through /api/design/proposals, read again when a document or a work item changes;
	// comparing one reads its design system from its worktree and shows it beside the main branch's,
	// each token that differs marked with its two values. A proposal that leaves the list, accepted
	// or cancelled, takes its comparison with it; once accepted, its tokens are the main branch's,
	// read on the document change its merge makes. Request a change turns the operator's words into
	// a ready story with topic design under the open epic they choose; which epics are open, and the
	// lane the story is moved to, are read from the board's flow, /api/board (S-0838). Comparing
	// waits while the tokens are being edited. A flai too old to list the proposals draws
	// UpgradeNotice in their place. Each proposal's story, and the one whose design system is read,
	// links its item page (S-1054).
	import type { DesignContrast, DesignProposal, DesignSystem, DesignTheme } from '$lib/server/repo';
	import { api } from '$lib/api';
	import { onMount, tick } from 'svelte';
	import { beforeNavigate } from '$app/navigation';
	import { follow } from '$lib/events';
	import type { Flow } from '$lib/lanes';
	import { isOpen } from '$lib/workflow';
	import { enhance, render } from '$lib/markdown';
	import { themeState } from '$lib/theme.svelte';
	import { projectState } from '$lib/project.svelte';
	import { loadDraft, onDraft, saveDraft } from '$lib/design/draft';
	import {
		changed,
		composeTokenFile,
		editedThemes,
		pruneEdits,
		type Edits
	} from '$lib/design/tokens';
	import { PREVIEW_THEMES, rolePairs } from '$lib/design/preview';
	import TokenSheet from '$lib/components/design/TokenSheet.svelte';
	import PreviewFrame from '$lib/components/design/PreviewFrame.svelte';
	import TokenEditor from '$lib/components/design/TokenEditor.svelte';
	import ProposalCompare from '$lib/components/design/ProposalCompare.svelte';
	import ProposeChange from '$lib/components/design/ProposeChange.svelte';
	import DismissibleNotice from '$lib/components/DismissibleNotice.svelte';
	import LogText from '$lib/components/LogText.svelte';
	import UpgradeNotice from '$lib/components/UpgradeNotice.svelte';
	import { needOf, type FlaiNeed } from '$lib/flaineed';
	import { holdReload } from '$lib/reloadhold';
	import type { Action, RunEnd } from '$lib/actions';
	import Actions from '$lib/components/Actions.svelte';
	import IdLink from '$lib/components/IdLink.svelte';

	/** The token file as GET /api/design/tokens answers it: its raw text and its SHA-256. */
	type Raw = { path: string; content: string; hash: string };
	type Finding = { level: string; rule: string; path: string; line: number; message: string };
	type Conflict = { current: string; hash: string; diff?: string };
	type Epic = { id: string; title: string; status: string };
	/** The proposal compared: its design system once read, or flai's refusal to read it. */
	type Chosen = { id: string; design: DesignSystem | null; error: string | null };

	const CANNOT_SAVE: FlaiNeed = { what: 'save the token file' };
	const CANNOT_LIST: FlaiNeed = { what: 'list the proposals' };
	// design.init needs no host action and ends with its answer: the token file and guidance written.
	const START: Action = {
		method: 'design.init',
		params: {},
		label: 'Start the design system',
		follow: { kind: 'answer' },
		enabled: true
	};
	// The token sheet's order; any other namespace follows in the token file's order.
	const NAMESPACES = ['color', 'font', 'text', 'spacing', 'radius'];
	const HEADINGS: Record<string, string> = {
		color: 'Colours',
		font: 'Font stacks',
		text: 'Type scale',
		spacing: 'Spacing',
		radius: 'Radii',
		shadow: 'Shadows'
	};

	let design = $state<DesignSystem | null>(null);
	let error = $state<string | null>(null);
	let guidance = $state<{ html: string } | { missing: string } | { error: string } | null>(null);
	let content: HTMLElement | undefined = $state();

	let editing = $state(false);
	let edits = $state<Edits>({});
	let raw = $state<Raw | null>(null);
	let rawError = $state<string | null>(null);
	// The host's flai answered 501: it cannot read or save the token file, so nothing is saved.
	let cannotSave = $state<FlaiNeed | null>(null);
	let message = $state('');
	let saveError = $state<string | null>(null);
	let findings = $state<Finding[]>([]);
	let conflict = $state<Conflict | null>(null);
	let notice = $state<string | null>(null);
	let busy = $state(false);
	// Bumped to mount the editors afresh, dropping text they hold that made no edit.
	let generation = $state(0);
	// The layout remounts the page on a change of project, so its draft is this mount's.
	const project = projectState.current;
	// Whether the kept draft has been read back: until then, the edits are not written over it.
	let restored = $state(false);

	let proposals = $state<DesignProposal[] | null>(null);
	let proposalsError = $state<string | null>(null);
	// The host's flai answered 501: it cannot list the proposals.
	let cannotList = $state<FlaiNeed | null>(null);
	let chosen = $state<Chosen | null>(null);
	let epics = $state<Epic[]>([]);
	let epicsError = $state<string | null>(null);
	let flow = $state<Flow>({ lanes: [], transitions: [] });
	// Whether the dashboard can write, as the board answers it; read for a project with no token file.
	let writable = $state(false);

	const saved = $derived(design?.themes ?? []);
	// A plain token file's one value serves both themes, so a light edit reaches dark even before,
	// or without, its raw text; a resolver document's dark context is known only from its text.
	const rawText = $derived(raw?.content ?? (design && !design.resolver ? '{}' : null));
	const themes = $derived(editing ? editedThemes(saved, edits, rawText) : saved);
	const pairs = $derived(themes.flatMap((t) => rolePairs(t.name, t.tokens)));
	const contrast = $derived<DesignContrast[]>(
		editing
			? PREVIEW_THEMES.map((theme) => ({ theme, pairs: pairs.filter((p) => p.theme === theme) }))
			: (design?.contrast ?? [])
	);
	const dirty = $derived(changed(saved, edits).length > 0);
	const editable = $derived(!!design?.exists && saved.length > 0);
	const namespaces = $derived(namespacesOf(saved));
	const canSave = $derived(dirty && raw !== null && !cannotSave && !busy);
	const chosenTitle = $derived(proposals?.find((p) => p.id === chosen?.id)?.title ?? '');

	const tokens = (name: 'light' | 'dark') => themes.find((t) => t.name === name)?.tokens ?? [];

	const errorText = (e: unknown) => (e instanceof Error ? e.message : String(e));

	const th = 'py-2 pr-4 text-left font-medium text-muted';
	const td = 'py-2 pr-4';

	/** What a proposal's changed path is to the main branch's design system. */
	const changeOf = (path: string) =>
		path === design?.path ? 'token file' : path === design?.guidance ? 'guidance' : 'file';

	/** Each token path's first part, in the token sheet's order, the rest as the file gives them. */
	function namespacesOf(all: readonly DesignTheme[]): string[] {
		const found = [...new Set(all.flatMap((t) => t.tokens.map((k) => k.path.split('.')[0])))];
		const rank = (n: string) => {
			const i = NAMESPACES.indexOf(n);
			return i < 0 ? NAMESPACES.length : i;
		};
		return found.sort((a, b) => rank(a) - rank(b));
	}

	async function loadGuidance(path: string) {
		if (!path) {
			guidance = null;
			return;
		}
		try {
			const r = await api(`/api/docs/file?path=${encodeURIComponent(path)}`);
			const body = await r.json().catch(() => ({}));
			if (r.status === 404) guidance = { missing: path };
			else if (!r.ok) guidance = { error: body.error ?? r.statusText };
			else {
				guidance = { html: render(body.body ?? '', path) };
				await tick();
				if (content) await enhance(content, themeState.dark);
			}
		} catch (e) {
			guidance = { error: errorText(e) };
		}
	}

	// Reads the design system: while editing, only the saved themes change, and the edits stay.
	async function load() {
		try {
			const r = await api('/api/design');
			const body = await r.json().catch(() => ({}));
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			design = body as DesignSystem;
			error = null;
			await loadGuidance(design.exists ? design.guidance : '');
		} catch (e) {
			error = errorText(e);
		}
	}

	/** Reads the token file's raw text and hash, which the save writes the edits into. */
	async function loadRaw() {
		rawError = null;
		try {
			const r = await api('/api/design/tokens');
			const body = await r.json().catch(() => ({}));
			if (r.status === 501) {
				raw = null;
				cannotSave = needOf(body) ?? CANNOT_SAVE;
				return;
			}
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			raw = body as Raw;
		} catch (e) {
			raw = null;
			rawError = `Could not read the token file, so it cannot be saved: ${errorText(e)}`;
		}
	}

	/** Lists the proposals; a chosen one no longer listed, accepted or cancelled, is closed. */
	async function loadProposals() {
		try {
			const r = await api('/api/design/proposals');
			const body = await r.json().catch(() => ({}));
			if (r.status === 501) {
				cannotList = needOf(body) ?? CANNOT_LIST;
				proposals = null;
				chosen = null;
				return;
			}
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			cannotList = null;
			proposalsError = null;
			proposals = body as DesignProposal[];
			if (chosen && !proposals.some((p) => p.id === chosen!.id)) chosen = null;
		} catch (e) {
			proposalsError = `Could not list the proposals: ${errorText(e)}`;
		}
	}

	/** Reads the proposal's design system from its story's worktree, if it is still chosen. */
	async function readProposal(id: string) {
		let next: Chosen;
		try {
			const r = await api(`/api/design?story=${encodeURIComponent(id)}`);
			const body = await r.json().catch(() => ({}));
			next = r.ok
				? { id, design: body as DesignSystem, error: null }
				: { id, design: null, error: body.error ?? r.statusText };
		} catch (e) {
			next = { id, design: null, error: errorText(e) };
		}
		if (chosen?.id === id) chosen = next;
	}

	/** Compares the proposal with the main branch's tokens, or closes it if it is compared already. */
	function choose(id: string) {
		if (chosen?.id === id) {
			chosen = null;
			return;
		}
		chosen = { id, design: null, error: null };
		void readProposal(id);
	}

	/**
	 * The open epics a requested change may go under, as the new-item form offers them, and the
	 * board's flow, which says which states are closed and where the request is moved.
	 */
	async function loadEpics() {
		try {
			const [r, b] = await Promise.all([
				api('/api/items?type=epic&archived=false'),
				api('/api/board')
			]);
			const body = await r.json().catch(() => ({}));
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			const board = await b.json().catch(() => ({}));
			if (!b.ok) throw new Error(`the board answered ${board.error ?? b.statusText}`);
			const read: Flow = { lanes: board.lanes ?? [], transitions: board.transitions ?? [] };
			flow = read;
			epics = (body as Epic[]).filter((e) => isOpen(read, e.status));
			epicsError = null;
		} catch (e) {
			epicsError = `Could not read the epics: ${errorText(e)}`;
		}
	}

	/** Takes up the edits kept from before a reload, once there are saved tokens to lay them over. */
	function restore() {
		if (restored || !editable) return;
		restored = true;
		const kept = pruneEdits(saved, loadDraft(project));
		if (Object.keys(kept).length === 0) return;
		startEditing();
		edits = kept;
		notice = 'Your unsaved changes, kept in this browser, are restored: save or discard them.';
	}

	/** Reads whether the dashboard can write, as the inbox does, of the board; a failed read cannot. */
	async function loadWritable() {
		try {
			const r = await api('/api/board');
			writable = r.ok && (await r.json().catch(() => ({}))).writable === true;
		} catch {
			writable = false;
		}
	}

	// The proposals and the request form are offered only for a project with a token file; Start
	// the design system only for one without, while the dashboard can write.
	async function refresh() {
		await load();
		restore();
		if (design && !design.exists) void loadWritable();
		if (!design?.exists) return;
		void loadProposals();
		void loadEpics();
		if (chosen) void readProposal(chosen.id);
	}

	/** Once design.init passes, the design system it wrote is read and shown. */
	function started(end: RunEnd) {
		if (end.state === 'passed') void refresh();
	}

	function clearOutcome() {
		saveError = notice = null;
		findings = [];
		conflict = null;
	}

	function startEditing() {
		clearOutcome();
		// a comparison shows the saved tokens, not the edits, so it waits until editing is done
		chosen = null;
		editing = true;
		void loadRaw();
	}

	function stopEditing() {
		if (dirty) return;
		clearOutcome();
		editing = false;
		edits = {};
		raw = null;
		rawError = null;
	}

	function discard() {
		clearOutcome();
		edits = {};
		generation++;
	}

	async function save(overHash?: string) {
		if (!design || !raw || busy || !dirty || cannotSave) return;
		clearOutcome();
		let next: string;
		try {
			next = composeTokenFile(raw.content, pruneEdits(saved, edits));
		} catch (e) {
			saveError = errorText(e);
			return;
		}
		const path = design.path;
		busy = true;
		try {
			const r = await api('/api/design/tokens', {
				method: 'PUT',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({
					path,
					content: next,
					hash: overHash ?? raw.hash,
					message: message || undefined
				})
			});
			const data = await r.json().catch(() => ({}));
			if (r.status === 409) {
				conflict = { current: data.current, hash: data.hash, diff: data.diff };
				saveError = data.error ?? 'the token file changed after it was read';
			} else if (r.status === 422) {
				findings = data.findings ?? [];
				saveError = data.error ?? 'flai refused this token file';
			} else if (r.status === 501) {
				cannotSave = needOf(data) ?? CANNOT_SAVE;
			} else if (!r.ok) {
				saveError = data.error ?? r.statusText;
			} else {
				// The saved values become the new base: read them, then let the edits go.
				await load();
				await loadRaw();
				edits = {};
				message = '';
				generation++;
				notice = `Saved ${path}.`;
			}
		} catch (e) {
			saveError = errorText(e);
		} finally {
			busy = false;
		}
	}

	/** Takes the conflict's version as the base, keeping each edit that still has a place in it. */
	async function loadCurrent() {
		if (!raw || !conflict) return;
		const current = { ...raw, content: conflict.current, hash: conflict.hash };
		const kept: Edits = {};
		let dropped = 0;
		for (const [key, value] of Object.entries(edits)) {
			try {
				composeTokenFile(current.content, { [key]: value });
				kept[key] = value;
			} catch {
				dropped++;
			}
		}
		raw = current;
		clearOutcome();
		await load();
		edits = pruneEdits(saved, kept);
		generation++;
		const lost = `${dropped} had no place in it and ${dropped === 1 ? 'was' : 'were'} discarded`;
		notice = dropped
			? `Loaded the current version. Your edits are kept where its tokens still take them; ${lost}.`
			: 'Loaded the current version. Your edits are kept on it: save to write them.';
	}

	// The draft is the edits that differ from the saved tokens, so a save or a discard, which leaves
	// none, drops it.
	$effect(() => {
		if (restored) saveDraft(project, pruneEdits(saved, edits));
	});

	/** Takes up the draft another tab wrote, so that a drop on the Components page drops the edits. */
	function adopt(draft: Edits) {
		if (!restored || !editable) return;
		const kept = pruneEdits(saved, draft);
		if (Object.keys(kept).length > 0 && !editing) startEditing();
		edits = kept;
		generation++;
	}

	// Unsaved edits are kept in this browser, not saved: ask before leaving, in the app and out of it.
	beforeNavigate((nav) => {
		if (dirty && !confirm('Leave without saving your changes?')) nav.cancel();
	});

	onMount(() => {
		void refresh();
		// The token file and the guidance are documents under the design folder, and an accepted
		// proposal's merge changes them. A story moved, accepted, or cancelled, or an epic closed,
		// changes the proposals or the epics offered.
		const stops = [
			holdReload(() => dirty),
			onDraft(project, adopt),
			follow(['document'], () => void refresh()),
			follow(['item'], () => {
				if (!design?.exists) return;
				void loadProposals();
				void loadEpics();
			})
		];
		return () => {
			for (const stop of stops) stop();
		};
	});
</script>

<svelte:window
	onbeforeunload={(e) => {
		if (dirty) e.preventDefault();
	}}
/>
<svelte:head><title>Design system · flaiover</title></svelte:head>

<h1 class="text-2xl font-semibold">Design system</h1>
<!-- a reload that fails says so above what was last shown rather than in its place; LogText draws
     flai's words on this page and each finding's message, each ID in them a link that opens in a new
     tab, so that the edits and the request typed here stay (S-1084) -->
{#if error}
	<p class="mt-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger" role="alert">
		<LogText text={error} newTab />
	</p>
{/if}
{#if design === null}
	{#if !error}<p class="mt-4 text-sm text-muted">Loading…</p>{/if}
{:else if !design.exists}
	<div
		class="mt-4 rounded border border-line bg-surface p-4 text-sm"
		data-testid="no-design-system"
	>
		<p>This project has no design system: <code>{design.path}</code> is missing.</p>
		{#if writable}
			<div class="mt-2" data-testid="design-start">
				<Actions actions={[START]} onEnded={(_, end) => started(end)} />
			</div>
		{/if}
	</div>
{:else}
	<div class="mt-1 flex flex-wrap items-baseline gap-3">
		<p class="text-sm text-muted">
			The tokens in <code>{design.path}</code>{#if design.guidance}
				and the guidance in <code>{design.guidance}</code>{/if}, previewed on sample components in
			light and dark.
		</p>
		{#if editable && !editing}
			<button
				type="button"
				class="rounded border border-line-strong px-3 py-1 text-sm"
				onclick={startEditing}>Edit tokens</button
			>
		{/if}
	</div>
	{#if design.problems.length}
		<div
			class="mt-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
			data-testid="design-problems"
		>
			<p class="font-medium">The token file has problems:</p>
			<ul class="mt-1 list-disc pl-5">
				{#each design.problems as p, i (i)}
					<li>
						line {p.line}{#if p.path}&nbsp;· <code>{p.path}</code>{/if}: <LogText
							text={p.message}
							newTab
						/>
					</li>
				{/each}
			</ul>
		</div>
	{/if}
	{#if design.themes.length}
		<div class={['mt-6', editing && 'grid grid-cols-1 gap-6 xl:grid-cols-2']}>
			<section
				class={[editing && 'self-start xl:sticky xl:top-4 xl:max-h-screen xl:overflow-auto']}
				aria-labelledby="design-preview-heading"
			>
				<h2 id="design-preview-heading" class="mb-3 text-lg font-semibold">Preview</h2>
				<PreviewFrame light={tokens('light')} dark={tokens('dark')} />
			</section>
			{#if editing}
				<section class="min-w-0" aria-labelledby="design-edit-heading" data-testid="design-edit">
					<div class="flex flex-wrap items-baseline gap-3">
						<h2 id="design-edit-heading" class="text-lg font-semibold">Edit tokens</h2>
						{#if dirty}<span class="text-xs text-warn">unsaved changes</span>{/if}
					</div>
					<p class="mt-1 text-sm text-muted">
						The preview and the token sheet follow each change; nothing is written until you save.
					</p>
					{#if cannotSave}
						<div class="mt-3" data-testid="design-cannot-save">
							<UpgradeNotice need={cannotSave} />
						</div>
					{/if}
					{#if rawError}
						<p class="mt-3 rounded border border-danger bg-danger-soft p-2 text-sm text-danger">
							<LogText text={rawError} newTab />
						</p>
					{/if}
					{#if notice}
						<DismissibleNotice
							class="mt-3 rounded border border-good bg-good-soft p-2 text-sm text-good"
							testid="design-notice"
							text={notice}
							ondismiss={() => (notice = null)}
						/>
					{/if}
					{#if saveError}
						<div
							class="mt-3 rounded border border-danger bg-danger-soft p-2 text-sm text-danger"
							role="alert"
							data-testid="design-save-error"
						>
							<p><LogText text={saveError} newTab /></p>
							{#if findings.length}
								<ul class="mt-1 ml-4 list-disc font-mono text-xs">
									{#each findings as f, i (i)}
										<li>
											{f.path}:{f.line}: {f.level}: {f.rule}: <LogText text={f.message} newTab />
										</li>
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
							disabled={!canSave}
							onclick={() => save()}>{busy ? 'Saving…' : 'Save'}</button
						>
						<button
							type="button"
							class="rounded border border-line-strong px-3 py-1 text-sm disabled:opacity-50"
							disabled={!dirty || busy}
							onclick={discard}>Discard changes</button
						>
						<button
							type="button"
							class="rounded border border-line px-3 py-1 text-sm disabled:opacity-50"
							disabled={dirty}
							title={dirty ? 'Save or discard your changes first' : undefined}
							onclick={stopEditing}>Done</button
						>
					</div>
					{#key generation}
						{#each namespaces as namespace (namespace)}
							<section class="mt-5" aria-labelledby="design-edit-{namespace}">
								<h3 id="design-edit-{namespace}" class="mb-1 font-semibold">
									{HEADINGS[namespace] ?? namespace}
								</h3>
								<TokenEditor {namespace} {saved} edited={themes} bind:edits {pairs} />
							</section>
						{/each}
					{/key}
				</section>
			{/if}
		</div>
		<div class="mt-8">
			<TokenSheet {themes} {contrast} />
		</div>
	{:else}
		<p class="mt-6 text-sm text-muted">
			The token file does not parse, so there are no tokens to show.
		</p>
	{/if}
	<section class="mt-8" aria-labelledby="design-guidance" data-testid="design-guidance">
		<h2 id="design-guidance" class="text-lg font-semibold">Guidance</h2>
		{#if guidance && 'missing' in guidance}
			<p class="mt-2 text-sm text-warn">
				The guidance document <code>{guidance.missing}</code> is missing.
			</p>
		{:else if guidance && 'error' in guidance}
			<p class="mt-2 rounded border border-danger bg-danger-soft p-3 text-sm text-danger">
				<LogText text={guidance.error} newTab />
			</p>
		{:else if guidance}
			<article bind:this={content} class="prose mt-2 max-w-none">
				<!-- eslint-disable-next-line svelte/no-at-html-tags -- markdown from the project's guidance document, rendered client side -->
				{@html guidance.html}
			</article>
		{/if}
	</section>
	<section class="mt-8" aria-labelledby="design-proposals" data-testid="design-proposals">
		<h2 id="design-proposals" class="text-lg font-semibold">Proposals</h2>
		<p class="mt-1 text-sm text-muted">
			The open stories whose branches change the token file or the guidance. Compare one to see its
			tokens beside the main branch's.
		</p>
		{#if proposalsError}
			<p class="mt-2 rounded border border-danger bg-danger-soft p-3 text-sm text-danger">
				<LogText text={proposalsError} newTab />
			</p>
		{/if}
		{#if cannotList}
			<div class="mt-2" data-testid="proposals-cannot-list">
				<UpgradeNotice need={cannotList} />
			</div>
		{:else if proposals === null}
			{#if !proposalsError}<p class="mt-2 text-sm text-muted">Loading…</p>{/if}
		{:else if !proposals.length}
			<p class="mt-2 text-sm text-muted" data-testid="proposals-none">
				No open story proposes a change to the design system. Request one below.
			</p>
		{:else}
			<table class="mt-3 w-full text-sm">
				<thead>
					<tr>
						<th class={th}>Story</th>
						<th class={th}>Title</th>
						<th class={th}>State</th>
						<th class={th}>Changes</th>
						<th class="py-2"><span class="sr-only">Compare</span></th>
					</tr>
				</thead>
				<tbody>
					{#each proposals as p (p.id)}
						<tr class="border-t border-line align-top" data-testid="proposal-{p.id}">
							<td class={td}><IdLink id={p.id} /></td>
							<td class={td}>{p.title}</td>
							<td class="py-2 pr-4 whitespace-nowrap">{p.status}</td>
							<td class={td}>
								<ul>
									{#each p.paths as path (path)}
										<li data-testid="proposal-path">
											{changeOf(path)} <code class="text-xs">{path}</code>
										</li>
									{/each}
								</ul>
							</td>
							<td class="py-2 text-right">
								<button
									type="button"
									class="rounded border border-line-strong px-3 py-1 text-sm disabled:opacity-50"
									aria-pressed={chosen?.id === p.id}
									disabled={editing}
									title={editing ? 'Finish editing the tokens first' : undefined}
									onclick={() => choose(p.id)}>Compare</button
								>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		{/if}
		{#if chosen}
			<div class="mt-6 rounded border border-line p-4" data-testid="proposal-chosen">
				<div class="mb-2 flex justify-end">
					<button
						type="button"
						class="rounded border border-line px-3 py-1 text-sm"
						onclick={() => (chosen = null)}>Close comparison</button
					>
				</div>
				{#if chosen.error}
					<p
						class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
						role="alert"
						data-testid="proposal-error"
					>
						Could not read <IdLink id={chosen.id} newTab />'s design system: <LogText
							text={chosen.error}
							newTab
						/>
					</p>
				{:else if chosen.design}
					<ProposalCompare
						main={design}
						proposal={chosen.design}
						story={chosen.id}
						title={chosenTitle}
					/>
				{:else}
					<p class="text-sm text-muted">Reading <IdLink id={chosen.id} />'s design system…</p>
				{/if}
			</div>
		{/if}
	</section>
	<section class="mt-8" aria-labelledby="design-request" data-testid="design-request">
		<h2 id="design-request" class="mb-2 text-lg font-semibold">Request a change</h2>
		{#if epicsError}
			<p class="mb-3 rounded border border-danger bg-danger-soft p-3 text-sm text-danger">
				<LogText text={epicsError} newTab />
			</p>
		{/if}
		<ProposeChange {epics} {flow} tokens={design.path} stylesheet={design.stylesheet} />
	</section>
{/if}
