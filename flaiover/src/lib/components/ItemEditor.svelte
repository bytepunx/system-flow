<script lang="ts">
	// Edit a story's or an epic's own words where it is read (S-0085): title, nature, tags, its topics
	// (S-0135), what it touches, the stories a story waits for (S-0130), its parent, and the body below its heading. flai on the host makes every change and
	// decides what is allowed; this form only collects it. What is the item's state, its ID, type,
	// status, owner, and dates, is shown and is not a field. A draft story says it cannot go to ready
	// until it is finalized, and is finalized here (S-0201). An epic's or story's cost of delay inputs
	// are in a closed panel (S-0204); the planner's value is not a field. What is typed and not saved
	// is kept in the browser and laid over the next read (S-0871), so leaving the pane, a reload of
	// the page, or a change on the server does not lose it. LogText draws flai's words and each
	// finding's message, each ID in them a link that opens in a new tab, so that what was typed stays
	// (S-1084). A story's sub-agent roles are shown, and buttons remove a role's options or the role
	// whole (S-1091), so that what its harness refuses of one is put right here; none is added here.
	import { untrack } from 'svelte';
	import { api } from '$lib/api';
	import { render } from '$lib/markdown';
	import {
		agentFrom,
		configText,
		parseConfig,
		roleLine,
		roleOptions,
		sameAgent,
		withoutOptions,
		type Agent
	} from '$lib/agent';
	import AgentFields from './AgentFields.svelte';
	import CostOfDelayPanel from './CostOfDelayPanel.svelte';
	import LogText from './LogText.svelte';
	import TouchesInput from './TouchesInput.svelte';
	import { costFields, costPatch, DEFAULT_CURRENCY } from '$lib/costofdelay';
	import { dropDraft, keepDraft, restoreDraft } from '$lib/formdraft';
	import type { CostOfDelay } from '$lib/planning';

	type View = {
		id: string;
		type: string;
		status: string;
		title: string;
		nature: string;
		tags: string[];
		touches: string[];
		/** what a story or epic is about beyond its components (S-0135); a flai before it does not send it */
		topics?: string[];
		/** the stories a story waits for (S-0130); a flai before it does not send it */
		after?: string[];
		parent?: string;
		agent?: Agent;
		default_agent?: Agent;
		/** a story an agent wrote that the operator has not finalized (S-0199) */
		draft?: boolean;
		/** an epic's or story's cost of delay, and the currency of its amounts (S-0204) */
		cost_of_delay?: CostOfDelay;
		currency?: string;
		body: string;
		path: string;
		hash: string;
		editable: boolean;
		reason?: string;
		natures: string[];
		parents: { id: string; title: string }[];
	};
	type Finding = { path: string; line: number; level: string; rule: string; message: string };
	// The form's fields as one plain object, as a kept draft holds them.
	type Fields = {
		title: string;
		nature: string;
		tags: string;
		touches: string;
		topics: string;
		after: string;
		parent: string;
		harness: string;
		model: string;
		agentConfig: string;
		/** each role's options as text, '' once removed */
		roleConfig: Record<string, string>;
		/** the roles removed whole, in name order */
		rolesDropped: string[];
		cost: ReturnType<typeof costFields>;
		body: string;
	};

	let {
		id,
		oncancel,
		onsaved
	}: { id: string; oncancel: () => void; onsaved: (changed: string[]) => void } = $props();

	let view = $state<View | null>(null);
	let title = $state('');
	let nature = $state('');
	let tags = $state('');
	let touches = $state('');
	let topics = $state('');
	let after = $state('');
	let parent = $state('');
	// the story's own agent (S-0103), which a save replaces
	let harness = $state('');
	let model = $state('');
	let agentConfig = $state('');
	// the options of the agent's sub-agent roles, by role; '' for those the operator removed (S-1091)
	let roleConfig = $state<Record<string, string>>({});
	let rolesDropped = $state<string[]>([]);
	let cost = $state(costFields());
	let body = $state('');
	let preview = $state(false);
	let saving = $state(false);
	let finalizing = $state(false);
	let error = $state<string | null>(null);
	let findings = $state<Finding[]>([]);
	let conflict = $state<{ hash: string } | null>(null);
	// Edits kept from earlier were laid over the read (S-0871). When the read changed a field they
	// changed too, the save carries the hash they were made on, so it meets the conflict.
	let restored = $state(false);
	let saveHash = $state<string | null>(null);

	const list = (s: string) =>
		s
			.split(',')
			.map((v) => v.trim())
			.filter(Boolean);
	const same = (a: string[], b: string[]) => a.length === b.length && a.every((v, i) => v === b[i]);

	/** The key the item's kept edits are under. */
	const draftKey = (item: string) => `item:${item}`;

	/** The fields as v fills them, the seed a draft's edits are told from. */
	function seedOf(v: View): Fields {
		return {
			title: v.title,
			nature: v.nature,
			tags: v.tags.join(', '),
			touches: v.touches.join(', '),
			topics: (v.topics ?? []).join(', '),
			after: (v.after ?? []).join(', '),
			parent: v.parent ?? '',
			harness: v.agent?.harness ?? '',
			model: v.agent?.model ?? '',
			agentConfig: configText(v.agent?.config),
			roleConfig: roleOptions(v.agent?.roles),
			rolesDropped: [],
			cost: costFields(v.cost_of_delay),
			body: v.body
		};
	}

	/** The fields as the form has them. */
	function fields(): Fields {
		return {
			title,
			nature,
			tags,
			touches,
			topics,
			after,
			parent,
			harness,
			model,
			agentConfig,
			roleConfig: $state.snapshot(roleConfig),
			rolesDropped: $state.snapshot(rolesDropped),
			cost: $state.snapshot(cost),
			body
		};
	}

	/** Set the form's fields from f. */
	function setFields(f: Fields) {
		title = f.title;
		nature = f.nature;
		tags = f.tags;
		touches = f.touches;
		topics = f.topics;
		after = f.after;
		parent = f.parent;
		harness = f.harness;
		model = f.model;
		agentConfig = f.agentConfig;
		roleConfig = f.roleConfig;
		rolesDropped = f.rolesDropped;
		cost = f.cost;
		body = f.body;
	}

	function fill(v: View) {
		view = v;
		setFields(seedOf(v));
	}

	/** The seed a draft is kept on: v's fields, or, while the save carries an older hash, nothing for
	 * each field changed, so that a later restore meets the conflict again. */
	function keptSeed(v: View, current: Fields): Record<string, unknown> {
		const seed: Record<string, unknown> = seedOf(v);
		if (!saveHash) return seed;
		for (const [k, value] of Object.entries(current))
			if (JSON.stringify(value) !== JSON.stringify(seed[k])) seed[k] = null;
		return seed;
	}

	// Each change of a field is kept for the item; with nothing changed, nothing is.
	$effect(() => {
		const current = fields();
		if (!view?.editable) return;
		const key = draftKey(view.id);
		const hash = saveHash ?? view.hash;
		const seed = keptSeed(view, current);
		untrack(() => keepDraft<Record<string, unknown>>(key, hash, seed, current));
	});

	async function load() {
		error = null;
		findings = [];
		conflict = null;
		const r = await api(`/api/items/${id}/edit`);
		const data = await r.json().catch(() => ({}));
		if (!r.ok) {
			error = data.error ?? r.statusText;
			return;
		}
		const fresh = data as View;
		fill(fresh);
		const kept = fresh.editable ? restoreDraft(draftKey(fresh.id), seedOf(fresh)) : null;
		if (kept) setFields(kept.fields);
		restored = !!kept;
		saveHash = kept?.conflict ? kept.hash : null;
	}

	/** Forget the kept edits and read the item again. */
	async function discard() {
		dropDraft(draftKey(id));
		await load();
	}

	/** Forget the kept edits and close the form. */
	function cancel() {
		dropDraft(draftKey(id));
		oncancel();
	}
	$effect(() => {
		void id;
		void load();
	});

	const roleNames = $derived(Object.keys(view?.agent?.roles ?? {}).sort());
	const optionsRead = $derived(roleOptions(view?.agent?.roles));
	const optionsRemoved = $derived(Object.keys(optionsRead).filter((r) => roleConfig[r] === ''));
	const rolesKept = $derived(withoutOptions(view?.agent?.roles, optionsRemoved, rolesDropped));

	/** Remove a role's options from what a save sends, or put them back. */
	function toggleOptions(role: string) {
		roleConfig[role] = optionsRemoved.includes(role) ? optionsRead[role] : '';
	}

	/** Remove a role whole from what a save sends, or put it back. */
	function toggleRole(role: string) {
		rolesDropped = rolesDropped.includes(role)
			? rolesDropped.filter((r) => r !== role)
			: [...rolesDropped, role].sort();
	}

	/** What a role runs as, without its options, which are shown below it. */
	function roleRuns(role: string): string {
		const r = view?.agent?.roles?.[role];
		return r ? roleLine({ harness: r.harness, model: r.model }) : '';
	}

	/** What a save does to a role that was removed, or whose options were; empty for any other. */
	function removalNote(role: string): string {
		if (rolesDropped.includes(role)) return `Saving removes ${role} from this story.`;
		if (!optionsRemoved.includes(role)) return '';
		const kept = rolesKept[role];
		if (!kept) return `Saving removes ${role} from this story: it sets nothing but these options.`;
		const line = roleLine(kept);
		return `Saving removes these options and keeps ${role}${line ? ` as ${line}` : ''}.`;
	}

	/** Only what differs from what was loaded is sent, so an untouched field is never rewritten. */
	function change(): Record<string, unknown> {
		if (!view) return {};
		const out: Record<string, unknown> = {};
		if (title.trim() !== view.title) out.title = title;
		if (nature !== view.nature) out.nature = nature;
		if (!same(list(tags), view.tags)) out.tags = list(tags);
		if (!same(list(topics), view.topics ?? [])) out.topics = list(topics);
		if (view.type !== 'epic' && !same(list(touches), view.touches)) out.touches = list(touches);
		if (view.type !== 'epic' && parent && parent !== (view.parent ?? '')) out.parent = parent;
		if (view.type === 'story' && !same(list(after), view.after ?? [])) out.after = list(after);
		if (view.type === 'story') {
			const parsed = parseConfig(agentConfig);
			// a config line that is not key=value is said at save; nothing is sent until it is
			const next =
				'error' in parsed ? view.agent : agentFrom(harness, model, parsed.config, rolesKept);
			if (!sameAgent(next, view.agent)) out.agent = next ?? null;
		}
		if (view.type !== 'task') {
			// the inputs that changed, an emptied one as "" to remove it; the planner's value is left
			const patch = costPatch(costFields(view.cost_of_delay), cost);
			if (patch) out.cost_of_delay = patch;
		}
		if (body.trim() !== view.body.trim()) out.body = body;
		return out;
	}
	const configError = $derived.by(() => {
		const parsed = parseConfig(agentConfig);
		return 'error' in parsed ? `agent config: ${parsed.error}` : null;
	});
	const dirty = $derived(Object.keys(change()).length > 0);

	async function save(hash?: string) {
		if (!view || saving) return;
		if (configError) {
			error = configError;
			return;
		}
		saving = true;
		error = null;
		findings = [];
		try {
			const r = await api(`/api/items/${id}/edit`, {
				method: 'PUT',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ ...change(), hash: hash ?? saveHash ?? view.hash })
			});
			const data = await r.json().catch(() => ({}));
			if (r.status === 409) {
				conflict = { hash: data.hash };
				return;
			}
			if (r.status === 422) {
				error = data.error ?? 'the check refused this change';
				findings = data.findings ?? [];
				return;
			}
			if (!r.ok) {
				error = data.error ?? r.statusText;
				return;
			}
			conflict = null;
			dropDraft(draftKey(id));
			onsaved(data.changed ?? []);
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			saving = false;
		}
	}

	// The item's own words as loaded, to tell whether anything but its draft flag changed.
	const WORDS = [
		'title',
		'nature',
		'tags',
		'topics',
		'touches',
		'after',
		'parent',
		'agent',
		'cost_of_delay',
		'body'
	] as const;
	const words = (v: Partial<View>) => JSON.stringify(WORDS.map((k) => v[k] ?? null));

	/** Finalize the draft story (S-0201) without leaving the form or losing what is typed in it. */
	async function finalize() {
		if (!view || finalizing) return;
		finalizing = true;
		error = null;
		findings = [];
		try {
			const r = await api(`/api/items/${id}/finalize`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({})
			});
			const data = await r.json().catch(() => ({}));
			if (!r.ok) {
				error = data.error ?? r.statusText;
				return;
			}
			// Finalizing rewrites the file, so a save needs its new hash. It is taken only when the
			// words are still those loaded; otherwise the old one stays and the save reports the conflict.
			const fresh = await api(`/api/items/${id}/edit`);
			const next = (await fresh.json().catch(() => ({}))) as Partial<View>;
			const hash = fresh.ok && next.hash && words(next) === words(view) ? next.hash : view.hash;
			view = { ...view, draft: false, hash };
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			finalizing = false;
		}
	}
</script>

{#if !view}
	{#if error}
		<p class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger" role="alert">
			<LogText text={error} newTab />
		</p>
	{:else}
		<p class="text-sm text-muted">Loading…</p>
	{/if}
{:else if !view.editable}
	<p class="rounded border border-line-strong bg-raised p-3 text-sm" role="status">
		<LogText text={view.reason ?? ''} newTab />
		<button type="button" class="ml-2 underline" onclick={cancel}>back</button>
	</p>
{:else}
	<form
		class="space-y-3"
		data-testid="item-editor"
		onsubmit={(e) => {
			e.preventDefault();
			void save();
		}}
	>
		<p class="text-xs text-muted">
			<span class="font-mono">{view.id}</span> · {view.type} · {view.status} ·
			<span class="font-mono">{view.path}</span>. These are flai's: the status changes by moving the
			card, the rest does not change.
		</p>
		{#if view.type === 'story' && view.draft}
			<div
				class="flex flex-wrap items-center justify-between gap-2 rounded border border-warn bg-warn-soft p-3 text-sm text-warn"
				role="status"
				data-testid="editor-draft"
			>
				<p>
					{view.id} is a draft an agent wrote: it cannot be moved to ready until you finalize it.
				</p>
				<button
					type="button"
					class="rounded border border-warn px-2 py-1 disabled:opacity-50"
					disabled={finalizing}
					onclick={finalize}
					data-testid="editor-finalize">{finalizing ? 'Finalizing…' : 'Finalize'}</button
				>
			</div>
		{/if}
		<label class="block text-sm">
			<span class="mb-1 block font-medium">Title</span>
			<input
				class="w-full rounded border border-line-strong px-2 py-1"
				bind:value={title}
				maxlength="200"
				required
				data-testid="edit-title"
			/>
		</label>
		<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
			<label class="block text-sm">
				<span class="mb-1 block font-medium">Nature</span>
				<select class="w-full rounded border border-line-strong px-2 py-1" bind:value={nature}>
					{#each view.natures as n (n)}<option value={n}>{n}</option>{/each}
				</select>
			</label>
			{#if view.type !== 'epic'}
				<label class="block text-sm">
					<span class="mb-1 block font-medium">Parent</span>
					<select class="w-full rounded border border-line-strong px-2 py-1" bind:value={parent}>
						{#each view.parents as p (p.id)}<option value={p.id}>{p.id} {p.title}</option>{/each}
					</select>
				</label>
			{/if}
			<label class="block text-sm">
				<span class="mb-1 block font-medium">Tags</span>
				<input
					class="w-full rounded border border-line-strong px-2 py-1"
					bind:value={tags}
					placeholder="comma separated"
				/>
			</label>
			<label class="block text-sm">
				<span class="mb-1 block font-medium">Topics</span>
				<input
					class="w-full rounded border border-line-strong px-2 py-1"
					bind:value={topics}
					placeholder="such as logging, release; comma separated"
					data-testid="edit-topics"
				/>
				<span class="mt-1 block text-xs text-muted"
					>What it is about beyond the components its tags and touches reach.</span
				>
			</label>
			{#if view.type !== 'epic'}
				<!-- not a wrapping label: the list of paths below the box is no part of its name -->
				<div class="block text-sm">
					<label class="mb-1 block font-medium" for="edit-touches">Touches</label>
					<TouchesInput
						class="w-full rounded border border-line-strong px-2 py-1 font-mono text-xs"
						bind:value={touches}
						placeholder="paths or components, comma separated"
						id="edit-touches"
						testid="edit-touches"
					/>
				</div>
			{/if}
			{#if view.type === 'story'}
				<label class="block text-sm">
					<span class="mb-1 block font-medium">Waits for</span>
					<input
						class="w-full rounded border border-line-strong px-2 py-1 font-mono text-xs"
						bind:value={after}
						placeholder="stories, such as S-0012, comma separated"
						data-testid="edit-after"
					/>
					<span class="mt-1 block text-xs text-muted"
						>It stays in ready, held, until each of these is done.</span
					>
				</label>
			{/if}
		</div>
		{#if view.type === 'story'}
			<AgentFields
				bind:harness
				bind:model
				bind:config={agentConfig}
				defaults={view.default_agent}
				note="Empty fields leave this story without them; the default applies only to new stories"
			/>
			{#if roleNames.length}
				<fieldset class="rounded border border-line p-3 text-sm" data-testid="agent-roles">
					<legend class="px-1 text-xs text-muted">this story's sub-agents</legend>
					<ul class="space-y-3">
						{#each roleNames as role (role)}
							{@const dropped = rolesDropped.includes(role)}
							{@const removed = optionsRemoved.includes(role)}
							{@const runs = roleRuns(role)}
							<li data-role={role}>
								<div class="flex flex-wrap items-start justify-between gap-2">
									<div class="min-w-0">
										<span class:line-through={dropped}>
											<span class="font-medium">{role}</span>
											{#if runs}<span class="text-muted">{runs}</span>{/if}
										</span>
										{#if optionsRead[role]}
											<p
												class="font-mono text-xs break-words whitespace-pre-wrap"
												class:line-through={removed || dropped}
											>
												{optionsRead[role]}
											</p>
										{/if}
									</div>
									<!-- each button both removes and undoes, so that the focus stays on it -->
									<div class="flex flex-wrap gap-2">
										{#if optionsRead[role] && !dropped}
											<button
												type="button"
												class="rounded border border-line-strong px-2 py-1"
												data-remove="options"
												onclick={() => toggleOptions(role)}
												>{removed ? 'Undo removing' : 'Remove'} {role}'s options</button
											>
										{/if}
										<button
											type="button"
											class="rounded border border-line-strong px-2 py-1"
											data-remove="role"
											onclick={() => toggleRole(role)}
											>{dropped ? 'Undo removing' : 'Remove'} {role}</button
										>
									</div>
								</div>
								<p class="text-xs text-muted" role="status">{removalNote(role)}</p>
							</li>
						{/each}
					</ul>
				</fieldset>
			{/if}
		{/if}
		{#if view.type !== 'task'}
			<CostOfDelayPanel bind:fields={cost} currency={view.currency || DEFAULT_CURRENCY} />
		{/if}
		<div>
			<div class="mb-1 flex items-center justify-between text-sm">
				<span class="font-medium">Body</span>
				<button type="button" class="text-xs underline" onclick={() => (preview = !preview)}
					>{preview ? 'write' : 'preview'}</button
				>
			</div>
			{#if preview}
				<article class="prose max-w-none rounded border border-line bg-surface p-3">
					<!-- eslint-disable-next-line svelte/no-at-html-tags -- the designer's own markdown, rendered client side as every document is -->
					{@html render(body, view.path)}
				</article>
			{:else}
				<textarea
					class="h-96 w-full rounded border border-line-strong p-2 font-mono text-sm"
					bind:value={body}
					spellcheck="true"
					data-testid="edit-body"></textarea>
			{/if}
			<p class="mt-1 text-xs text-muted">
				Below the heading: the heading is the ID and the title, and flai writes it.
			</p>
		</div>

		{#if conflict}
			<div
				class="rounded border border-warn bg-warn-soft p-3 text-sm text-warn"
				role="alert"
				data-testid="edit-conflict"
			>
				<p>
					{view.id} changed after you opened it, an agent or someone else edited it. Nothing was saved.
				</p>
				<p class="mt-2 flex flex-wrap gap-2">
					<button type="button" class="rounded border border-warn px-2 py-1" onclick={discard}
						>Load the current version (discards your edits)</button
					>
					<button
						type="button"
						class="rounded border border-warn px-2 py-1"
						onclick={() => save(conflict!.hash)}>Save mine over it</button
					>
				</p>
			</div>
		{/if}
		{#if error}
			<div
				class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
				role="alert"
				data-testid="edit-error"
			>
				<p><LogText text={error} newTab /></p>
				{#if findings.length}
					<ul class="mt-1 list-disc pl-5 text-xs">
						{#each findings as f (f.rule + f.path + f.line + f.message)}
							<li class="font-mono">
								{f.path}:{f.line}: {f.level}: {f.rule}: <LogText text={f.message} newTab />
							</li>
						{/each}
					</ul>
					<p class="mt-1 text-xs">Nothing was changed; your text is still here.</p>
				{/if}
			</div>
		{/if}
		{#if restored}
			<p
				class="flex flex-wrap items-center gap-2 rounded border border-line-strong bg-raised p-2 text-sm"
				role="status"
				data-testid="edit-restored"
			>
				Unsaved edits from earlier are restored.
				<button type="button" class="underline" onclick={discard} data-testid="edit-discard"
					>Discard them</button
				>
			</p>
		{/if}
		<div class="flex gap-2">
			<button
				type="submit"
				class="rounded bg-primary px-3 py-1.5 text-sm text-on-primary disabled:opacity-50"
				disabled={!dirty || saving}
				data-testid="edit-save">{saving ? 'Saving…' : 'Save'}</button
			>
			<button
				type="button"
				class="rounded border border-line-strong px-3 py-1.5 text-sm"
				onclick={cancel}>Cancel</button
			>
		</div>
	</form>
{/if}
