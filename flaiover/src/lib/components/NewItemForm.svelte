<script lang="ts">
	// Create an epic or a story by writing what it is for, in markdown, and nothing else
	// (S-0059). The ID, file name, front matter, parent link, and commit are flai's: this form
	// sends the text and the few choices that are the designer's to make, and shows what flai
	// answered. No front matter is shown, because none of it is the designer's to write.
	import { untrack } from 'svelte';
	import { api } from '$lib/api';
	import { resolve } from '$app/paths';
	import { NATURES } from '$lib/natures';
	import { render } from '$lib/markdown';
	import { agentFrom, parseConfig, type Agent } from '$lib/agent';
	import AgentFields from './AgentFields.svelte';
	import CostOfDelayPanel from './CostOfDelayPanel.svelte';
	import TouchesInput from './TouchesInput.svelte';
	import { costFields, costInputs, DEFAULT_CURRENCY } from '$lib/costofdelay';
	import { movesTo, startLane, startLanes, type Flow } from '$lib/lanes';
	import { isOpen } from '$lib/workflow';
	import { dropDraft, keepDraft, restoreDraft } from '$lib/formdraft';

	type Finding = { level: string; rule: string; path: string; line: number; message: string };
	type Epic = { id: string; title: string; status: string; archived: boolean };

	let {
		oncreated,
		initialType = 'story',
		initialLane = '',
		initialParent = ''
	}: {
		oncreated: (id: string) => void;
		initialType?: 'epic' | 'story';
		/** The lane the board's menu was opened on; one an item cannot start in starts it initial. */
		initialLane?: string;
		initialParent?: string;
	} = $props();

	// What the designer types is kept in the browser until flai makes the item (S-0871), so a reload
	// or a remount loses none of it. The seed is the fields as the form filled them: the URL's type
	// and epic, the template's body, and the epic it settled on; only a change from it is kept. A
	// URL value the designer left alone gives way to a new link's; one they changed stays theirs.
	const DRAFT = 'new-item';
	type Fields = {
		type: 'epic' | 'story';
		chosen: string | null;
		title: string;
		nature: string;
		parent: string;
		tags: string;
		topics: string;
		touches: string;
		body: string;
		harness: string;
		model: string;
		provider: string;
		agentConfig: string;
		cost: ReturnType<typeof costFields>;
	};
	const opened: Fields = untrack(() => ({
		type: initialType,
		chosen: null,
		title: '',
		nature: 'feature',
		// A story made from another story's page starts under that story's epic (S-0171).
		parent: initialParent,
		tags: '',
		topics: '',
		touches: '',
		body: '',
		harness: '',
		model: '',
		provider: '',
		agentConfig: '',
		cost: costFields()
	}));
	const kept = restoreDraft(DRAFT, opened);
	const start = kept?.fields ?? opened;
	let seed = $state(structuredClone(opened));
	let restored = $state(kept !== null && JSON.stringify(start) !== JSON.stringify(opened));

	// The props say where the form starts; from there the choices are the designer's.
	let type = $state<'epic' | 'story'>(start.type);
	// The lane it starts in (S-0167): flai makes every item in the workflow's initial lane, and the
	// form moves it on by the moves a person may make (S-0753), which the board's answer gives.
	let flow = $state<Flow>({ lanes: [], transitions: [] });
	let chosen = $state<string | null>(start.chosen);
	const lanes = $derived(startLanes(flow, type));
	const lane = $derived(
		chosen !== null && lanes.includes(chosen) ? chosen : startLane(flow, initialLane, type)
	);
	// Made, but not moved as far as asked: it exists, so the form must not make it again.
	let created = $state<string | null>(null);
	// Made at all: flai has it, so no draft of it is kept.
	let made = false;
	let title = $state(start.title);
	let nature = $state(start.nature);
	let parent = $state(start.parent);
	let tags = $state(start.tags);
	let topics = $state(start.topics);
	let touches = $state(start.touches);
	let body = $state(start.body);
	let templateBody = $state('');
	let epics = $state<Epic[]>([]);
	// a story's agent over the project's default (S-0103): only what is typed is sent
	let harness = $state(start.harness);
	let model = $state(start.model);
	let provider = $state(start.provider);
	let agentConfig = $state(start.agentConfig);
	let defaultAgent = $state<Agent | undefined>(undefined);
	// the cost of delay inputs (S-0204), in the manifest's currency; only those given are sent
	let cost = $state(structuredClone(start.cost));

	/** The form's typed fields as one plain object, the shape its draft is kept in. */
	function fields(): Fields {
		return {
			type,
			chosen,
			title,
			nature,
			parent,
			tags,
			topics,
			touches,
			body,
			harness,
			model,
			provider,
			agentConfig,
			cost: $state.snapshot(cost)
		};
	}
	$effect(() => {
		const now = fields();
		if (!made) keepDraft(DRAFT, '', $state.snapshot(seed), now);
	});
	/** Forget the kept draft and put every field back as the form filled it. */
	function discard() {
		dropDraft(DRAFT);
		restored = false;
		({ type, chosen, title, nature, parent, tags, topics, touches, body } = seed);
		({ harness, model, provider, agentConfig } = seed);
		cost = $state.snapshot(seed.cost);
	}
	let currency = $state(DEFAULT_CURRENCY);
	let error = $state<string | null>(null);
	let findings = $state<Finding[]>([]);
	let busy = $state(false);
	// A refusal is drawn below the body and its preview, under the fold of a long body, so each one
	// is scrolled to and focused (I-0263): `shown` counts them, so the same words again move too.
	let refusalEl = $state<HTMLElement | undefined>(undefined);
	let shown = $state(0);
	// The title and body a refusal answered: the Create button says it was refused until they change.
	let refusedText = $state<string | null>(null);
	const wasRefused = $derived(
		error !== null && created === null && refusedText === `${title}\u0000${body}`
	);
	function refuse(message: string, found: Finding[] = []) {
		error = message;
		findings = found;
		refusedText = `${title}\u0000${body}`;
		shown++;
	}
	$effect(() => {
		if (shown === 0 || !refusalEl) return;
		refusalEl.scrollIntoView({ block: 'center' });
		refusalEl.focus({ preventScroll: true });
	});

	const meaning = $derived(NATURES.find((n) => n.name === nature)?.meaning ?? '');
	const html = $derived(render(body, 'wip/kanban/new.md'));
	const list = (s: string) =>
		s
			.split(/[\s,]+/)
			.map((v) => v.trim())
			.filter(Boolean);
	// A story need not belong to an epic (S-0092): "No epic" (parent === '') is a real choice, not
	// a placeholder to fill in.
	const ready = $derived(title.trim() !== '' && body.trim() !== '' && !busy && !created);

	// The sections come from the project's item template, through flai. Text the designer has
	// already written is never replaced: a change of type swaps the body only while it is still
	// the template's. A kept draft's body is written text too, so the template fills only a draft
	// that holds none; the body the form opened on is the template of the type it opened as.
	async function loadTemplate(t: 'epic' | 'story') {
		try {
			const r = await api(`/api/items/template?type=${t}`);
			if (!r.ok) return;
			const next = (await r.json()).body as string;
			if (body.trim() === '' || body === templateBody) body = next;
			if (t === seed.type) seed.body = next;
			templateBody = next;
		} catch {
			// the form still works from an empty body
		}
	}
	async function loadEpics() {
		try {
			const r = await api('/api/items?type=epic&archived=false');
			if (!r.ok) return;
			// open by the kind of its state's lane, whatever the workflow names it (I-0399)
			epics = ((await r.json()) as Epic[]).filter((e) => isOpen(flow, e.status));
			const untouched = parent === seed.parent;
			// an epic it was started under that has since closed is not offered, so it is not chosen
			if (parent && !epics.some((e) => e.id === parent)) parent = '';
			if (!parent && epics.length === 1) parent = epics[0].id;
			// the epic the form settled on is not the designer's change, so it is no draft
			if (untouched) seed.parent = parent;
		} catch {
			epics = [];
		}
	}
	$effect(() => {
		void loadTemplate(type);
	});
	async function loadManifest() {
		try {
			const r = await api('/api/manifest');
			if (!r.ok) return;
			const m = (await r.json()) as { agent?: Agent; planning?: { currency?: string } };
			defaultAgent = m.agent;
			currency = m.planning?.currency || DEFAULT_CURRENCY;
		} catch {
			// no default shown and amounts labelled in the default currency; flai still applies both
		}
	}
	$effect(() => {
		void loadManifest();
	});
	async function loadFlow() {
		try {
			const r = await api('/api/board');
			if (!r.ok) return;
			const b = (await r.json()) as Partial<Flow>;
			flow = { lanes: b.lanes ?? [], transitions: b.transitions ?? [] };
		} catch {
			// made where flai makes it, and moved nowhere
		}
	}
	// The epics wait for the flow, which says which of them are open.
	$effect(() => {
		void loadFlow().then(loadEpics);
	});

	async function create(e: Event) {
		e.preventDefault();
		if (!ready) return;
		error = null;
		findings = [];
		refusedText = null;
		let agent: Agent | undefined;
		if (type === 'story') {
			const parsed = parseConfig(agentConfig);
			if ('error' in parsed) {
				refuse(`agent config: ${parsed.error}`);
				return;
			}
			agent = agentFrom(harness, model, parsed.config, undefined, provider);
		}
		busy = true;
		try {
			const r = await api('/api/items', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({
					type,
					title,
					nature,
					parent: type === 'story' ? parent : undefined,
					tags: list(tags),
					topics: list(topics),
					touches: list(touches),
					agent,
					cost_of_delay: costInputs(cost),
					body
				})
			});
			const answer = await r.json();
			if (!r.ok) {
				// The text stays: a refusal is something to fix, not to retype.
				refuse(answer.error ?? r.statusText, answer.findings ?? []);
				return;
			}
			const id = answer.item.id as string;
			made = true;
			dropDraft(DRAFT);
			// Each move is one of flai's, with its rules: a story needs acceptance criteria to be ready.
			for (const to of movesTo(flow, lane, type)) {
				const m = await api(`/api/items/${id}/move`, {
					method: 'POST',
					headers: { 'content-type': 'application/json' },
					body: JSON.stringify({ to })
				});
				if (!m.ok) {
					const refused = await m.json().catch(() => ({}));
					created = id;
					refuse(
						`${id} was created, but moving it to ${to} was refused: ${refused.error ?? m.statusText}`
					);
					return;
				}
			}
			oncreated(id);
		} catch (err) {
			refuse(err instanceof Error ? err.message : String(err));
		} finally {
			busy = false;
		}
	}
</script>

{#if restored}
	<p
		class="mb-4 rounded border border-line bg-info-soft px-3 py-2 text-sm text-info"
		data-testid="new-restored"
	>
		Your unsaved edits to this form were restored.
		<button type="button" class="ml-2 underline" onclick={discard} data-testid="new-discard"
			>Discard them</button
		>
	</p>
{/if}
<form class="space-y-4" onsubmit={create} data-testid="new-item">
	<div class="flex flex-wrap items-end gap-4">
		<fieldset class="text-sm">
			<legend class="mb-1 text-xs text-muted">what</legend>
			<label class="mr-3"><input type="radio" bind:group={type} value="story" /> story</label>
			<label><input type="radio" bind:group={type} value="epic" /> epic</label>
		</fieldset>
		{#if type === 'story'}
			<label class="text-sm">
				<span class="mb-1 block text-xs text-muted">parent epic</span>
				<select
					class="max-w-xs rounded border border-line-strong bg-surface px-2 py-1"
					bind:value={parent}
					data-testid="parent"
				>
					<option value="">No epic</option>
					{#each epics as e (e.id)}<option value={e.id}>{e.id} {e.title}</option>{/each}
				</select>
			</label>
		{/if}
		<label class="text-sm">
			<span class="mb-1 block text-xs text-muted">starts in</span>
			<select
				class="rounded border border-line-strong bg-surface px-2 py-1"
				onchange={(e) => (chosen = e.currentTarget.value)}
				data-testid="lane"
			>
				{#each lanes as l (l)}<option value={l} selected={l === lane}>{l}</option>{/each}
			</select>
		</label>
		<label class="text-sm">
			<span class="mb-1 block text-xs text-muted">nature</span>
			<select
				class="rounded border border-line-strong bg-surface px-2 py-1"
				bind:value={nature}
				data-testid="nature"
			>
				{#each NATURES as n (n.name)}<option value={n.name}>{n.name}</option>{/each}
			</select>
		</label>
	</div>
	<p class="text-xs text-muted" data-testid="meaning">{nature}: {meaning}</p>

	<label class="block text-sm">
		<span class="mb-1 block text-xs text-muted">title</span>
		<input
			class="w-full rounded border border-line-strong bg-surface px-3 py-2"
			bind:value={title}
			required
			maxlength="200"
			placeholder="what it delivers, as a sentence"
			data-testid="title"
		/>
	</label>

	<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
		<label class="block text-sm">
			<span class="mb-1 block text-xs text-muted"
				>tags, optional: a component name decides which release it cuts</span
			>
			<input
				class="w-full rounded border border-line-strong bg-surface px-3 py-1.5"
				bind:value={tags}
				placeholder="dashboard cli"
				data-testid="tags"
			/>
		</label>
		<label class="block text-sm">
			<span class="mb-1 block text-xs text-muted"
				>topics, optional: what it is about beyond its components</span
			>
			<input
				class="w-full rounded border border-line-strong bg-surface px-3 py-1.5"
				bind:value={topics}
				placeholder="logging release"
				data-testid="topics"
			/>
		</label>
		<!-- not a wrapping label: the list of paths below the box is no part of its name -->
		<div class="block text-sm">
			<label class="mb-1 block text-xs text-muted" for="new-item-touches"
				>touches, optional: paths this work changes</label
			>
			<TouchesInput
				class="w-full rounded border border-line-strong bg-surface px-3 py-1.5"
				bind:value={touches}
				placeholder="flaiover/src flai/cmd"
				id="new-item-touches"
				testid="touches"
			/>
		</div>
	</div>

	<CostOfDelayPanel bind:fields={cost} {currency} />

	{#if type === 'story'}
		<AgentFields
			bind:harness
			bind:model
			bind:provider
			bind:config={agentConfig}
			defaults={defaultAgent}
			note="Leave a field empty for the default; what you type is this story's"
		/>
	{/if}

	<div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
		<label class="block text-sm">
			<span class="mb-1 block text-xs text-muted"
				>what it is for, in markdown. The heading, ID, and front matter are added for you; write
				acceptance criteria as <code>- [ ]</code> lines</span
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
			id="new-item-refusal"
			tabindex="-1"
			bind:this={refusalEl}
			data-testid="refusal"
		>
			<p>{error}</p>
			{#if created}
				<p class="mt-1">
					<a class="underline" href={resolve('/items/[id]', { id: created })} data-testid="created"
						>Open {created}</a
					> to move it from there.
				</p>
			{/if}
			{#if findings.length}
				<ul class="mt-1 list-disc pl-5">
					{#each findings as f (f.rule + f.path + f.line + f.message)}
						<li class="font-mono text-xs">{f.path}:{f.line}: {f.level}: {f.rule}: {f.message}</li>
					{/each}
				</ul>
				<p class="mt-1 text-xs">Nothing was created. Your text is still here.</p>
			{/if}
		</div>
	{/if}

	<button
		class="rounded bg-primary px-4 py-2 text-sm text-on-primary disabled:opacity-50"
		class:ring-2={wasRefused}
		class:ring-danger={wasRefused}
		disabled={!ready}
		aria-describedby={wasRefused ? 'new-item-refusal' : undefined}
		data-refused={wasRefused ? 'true' : undefined}
	>
		{busy
			? 'Creating…'
			: wasRefused
				? `Refused: fix it and create ${type} again`
				: `Create ${type}`}
	</button>
</form>
