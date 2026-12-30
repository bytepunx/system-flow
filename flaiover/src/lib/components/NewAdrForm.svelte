<script lang="ts">
	// Record an architecture decision by writing it, in markdown, and nothing else (S-0060).
	// The number, file name, front matter, date, index row, and commit are flai's. Shaped like
	// the new item form (S-0059): the designer's choices and text go out, and what flai
	// answered is shown, with the text kept on a refusal. LogText draws the refusal and each
	// finding's message, each ID in them a link that opens in a new tab, so that what was typed stays
	// (S-1084).
	import { api } from '$lib/api';
	import { render } from '$lib/markdown';
	import { dropDraft, keepDraft, restoreDraft } from '$lib/formdraft';
	import { idHref } from '$lib/idlinks';
	import { projectHref } from '$lib/projectlinks';
	import { projectState } from '$lib/project.svelte';
	import LogText from './LogText.svelte';

	type Finding = { level: string; rule: string; path: string; line: number; message: string };
	type Adr = { id: string; title: string; status: string };

	let { oncreated }: { oncreated: (path: string, id: string) => void } = $props();

	// What the designer types is kept in the browser until flai records the ADR (S-0871), so a
	// reload or a remount loses none of it. The seed is the fields as the form filled them, the
	// template's body included; only a change from it is kept.
	const DRAFT = 'new-adr';
	type Fields = {
		title: string;
		status: 'proposed' | 'accepted';
		supersedes: string[];
		refines: string[];
		body: string;
	};
	const opened: Fields = { title: '', status: 'proposed', supersedes: [], refines: [], body: '' };
	const kept = restoreDraft(DRAFT, opened);
	const start = kept?.fields ?? opened;
	let seed = $state(structuredClone(opened));
	let restored = $state(kept !== null && JSON.stringify(start) !== JSON.stringify(opened));

	let title = $state(start.title);
	let status = $state<'proposed' | 'accepted'>(start.status);
	let supersedes = $state<string[]>(structuredClone(start.supersedes));
	let refines = $state<string[]>(structuredClone(start.refines));
	let body = $state(start.body);
	// Recorded: the ADR exists, so no draft of it is kept.
	let recorded = $state(false);
	let existing = $state<Adr[]>([]);
	let error = $state<string | null>(null);
	let findings = $state<Finding[]>([]);
	let busy = $state(false);

	const html = $derived(render(body, 'design/adrs/new.md'));
	const both = $derived(supersedes.filter((id) => refines.includes(id)));
	const ready = $derived(title.trim() !== '' && body.trim() !== '' && both.length === 0 && !busy);

	/** Where an ADR's link leads, with the project this tab views, as IdLink's do (S-1053). */
	function adrHref(id: string): string {
		return projectHref(idHref(id) ?? '', projectState.current);
	}

	/** The form's typed fields as one plain object, the shape its draft is kept in. */
	function fields(): Fields {
		return {
			title,
			status,
			supersedes: $state.snapshot(supersedes),
			refines: $state.snapshot(refines),
			body
		};
	}
	$effect(() => {
		const now = fields();
		if (!recorded) keepDraft(DRAFT, '', $state.snapshot(seed), now);
	});
	/** Forget the kept draft and put every field back as the form filled it. */
	function discard() {
		dropDraft(DRAFT);
		restored = false;
		const s = $state.snapshot(seed);
		({ title, status, supersedes, refines, body } = s);
	}

	$effect(() => {
		void (async () => {
			try {
				const r = await api('/api/adrs/template');
				if (!r.ok) return;
				// the form opened on the template; a kept draft's body is the designer's text, so the
				// template fills only an empty one
				seed.body = (await r.json()).body;
				if (body.trim() === '') body = seed.body;
			} catch {
				// the form still works from an empty body
			}
		})();
		void (async () => {
			try {
				const r = await api('/api/docs/adrs');
				if (r.ok) existing = ((await r.json()) as Adr[]).filter((a) => a.id !== 'ADR-0000');
			} catch {
				existing = [];
			}
		})();
	});

	async function create(e: Event) {
		e.preventDefault();
		if (!ready) return;
		busy = true;
		error = null;
		findings = [];
		try {
			const r = await api('/api/adrs', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ title, status, supersedes, refines, body })
			});
			const answer = await r.json();
			if (!r.ok) {
				error = answer.error ?? r.statusText;
				findings = answer.findings ?? [];
				return;
			}
			recorded = true;
			dropDraft(DRAFT);
			oncreated(answer.path, answer.id);
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
	}
</script>

<!-- An ADR named in the form, as a link that opens it in a new tab, so the form keeps what was typed.
	Inside a checkbox's label a click on it opens the ADR and leaves the box as it is. -->
<!-- eslint-disable svelte/no-navigation-without-resolve -- idHref resolve()s the page; only ?project= is added -->
{#snippet adrLink(id: string)}<a
		class="font-mono underline"
		href={adrHref(id)}
		target="_blank"
		rel="noopener"
		data-testid="adr-link"
		data-id={id}>{id}</a
	>{/snippet}
<!-- eslint-enable svelte/no-navigation-without-resolve -->

{#if restored}
	<p
		class="mb-4 rounded border border-line bg-info-soft px-3 py-2 text-sm text-info"
		data-testid="adr-restored"
	>
		Your unsaved edits to this form were restored.
		<button type="button" class="ml-2 underline" onclick={discard} data-testid="adr-discard"
			>Discard them</button
		>
	</p>
{/if}
<form class="space-y-4" onsubmit={create} data-testid="new-adr">
	<label class="block text-sm">
		<span class="mb-1 block text-xs text-muted">title: the decision, as a sentence</span>
		<input
			class="w-full rounded border border-line-strong bg-surface px-3 py-2"
			bind:value={title}
			required
			maxlength="200"
			placeholder="The dashboard authenticates every request with a project token"
			data-testid="title"
		/>
	</label>

	<fieldset class="text-sm">
		<legend class="mb-1 text-xs text-muted">status</legend>
		<label class="mr-4"
			><input type="radio" bind:group={status} value="proposed" /> proposed: a draft, still editable,
			accepted later from the ADRs page</label
		>
		<label
			><input type="radio" bind:group={status} value="accepted" /> accepted: decided, and immutable from
			now on</label
		>
	</fieldset>

	{#if existing.length}
		<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
			{#each [{ label: 'supersedes: replaces these decisions, which are marked superseded', key: 'supersedes' }, { label: 'refines: narrows or extends these, which stay in force', key: 'refines' }] as group (group.key)}
				<fieldset class="text-sm" data-testid={group.key}>
					<legend class="mb-1 text-xs text-muted">{group.label}</legend>
					<div class="max-h-32 overflow-auto rounded border border-line bg-surface p-2">
						{#each existing as a (a.id)}
							<label class="block truncate text-xs" title={a.title}>
								{#if group.key === 'supersedes'}
									<input type="checkbox" bind:group={supersedes} value={a.id} />
								{:else}
									<input type="checkbox" bind:group={refines} value={a.id} />
								{/if}
								{@render adrLink(a.id)}
								{a.title}
							</label>
						{/each}
					</div>
				</fieldset>
			{/each}
		</div>
		{#if both.length}
			<p class="text-xs text-danger" data-testid="both">
				{#each both as id, i (id)}{i ? ', ' : ''}{@render adrLink(id)}{/each} cannot be both superseded
				and refined; choose one.
			</p>
		{/if}
	{/if}

	<div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
		<label class="block text-sm">
			<span class="mb-1 block text-xs text-muted"
				>the decision, in markdown, under your template's sections. The number, heading, front
				matter, and index row are added for you</span
			>
			<textarea
				class="h-[55vh] w-full rounded border border-line-strong bg-surface p-3 font-mono text-sm"
				bind:value={body}
				spellcheck="true"
				data-testid="body"></textarea>
		</label>
		<div>
			<span class="mb-1 block text-xs text-muted">preview</span>
			<div
				class="prose h-[55vh] max-w-none overflow-auto rounded border border-line bg-surface p-3"
				data-testid="preview"
			>
				<!-- eslint-disable-next-line svelte/no-at-html-tags -- markdown the designer is typing, rendered client side like the explorer and the editor -->
				{@html html}
			</div>
		</div>
	</div>

	{#if error}
		<div
			class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
			role="alert"
			data-testid="refusal"
		>
			<p><LogText text={error} newTab /></p>
			{#if findings.length}
				<ul class="mt-1 list-disc pl-5">
					{#each findings as f (f.rule + f.path + f.line + f.message)}
						<li class="font-mono text-xs">
							{f.path}:{f.line}: {f.level}: {f.rule}: <LogText text={f.message} newTab />
						</li>
					{/each}
				</ul>
			{/if}
			<p class="mt-1 text-xs">Nothing was created. Your text is still here.</p>
		</div>
	{/if}

	<button
		class="rounded bg-primary px-4 py-2 text-sm text-on-primary disabled:opacity-50"
		disabled={!ready}
	>
		{busy ? 'Recording…' : `Record as ${status}`}
	</button>
</form>
