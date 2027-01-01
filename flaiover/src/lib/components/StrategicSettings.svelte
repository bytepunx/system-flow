<script lang="ts">
	// A strategic agent's settings in system-flow.yaml (S-0229, S-0420): one block's, the
	// orchestrator's, the planner's, the analyzer's, or the curator's, or a role's by name, a built-in
	// one's being its block's and a defined one's those settings.get's strategic block lists under
	// roles: its agent, its schedule, and the permissions its file declares, each with the calls it
	// allows. Each key shows what it does, and a permission what can go wrong while it is on, with an
	// input by its kind, how to write it where that needs saying, and its default while it is unset. Save writes only the keys that changed
	// through settings.manifest, an emptied one as an unset; flai's refusal keeps what was typed and
	// says each reason under its field; one for a host action is drawn by Refusal, with the actions
	// that resolve it. While the settings host action is off every input is disabled and the panel
	// says why, and Refusal that it is turned on only in a shell, with no command (S-1036). A role
	// with no settings listed says so in a line. The delegate's classes of decision (ADR-0433 § 4) are
	// under a heading that says what they are, each named in words with its key beside it, and while
	// the role's host action is off HostActionNotice says so above them, with its Turn on. What flai answers or refuses is drawn by LogText, each
	// ID in it a link that opens in a new tab, so that what was typed stays (S-1084).
	import { untrack } from 'svelte';
	import { api } from '$lib/api';
	import type { RunEnd } from '$lib/actions';
	import { rebase } from '$lib/form';
	import { permissionLabel } from '$lib/assistant';
	import { refusalOf, type Refusal as HostRefusal } from '$lib/refusal';
	import type { RoleAction } from '$lib/roles';
	import {
		ofHostAction,
		settingsOff,
		settingsPanel,
		STRATEGIC_HINTS,
		STRATEGIC_PLACEHOLDERS,
		strategicChange,
		strategicForm,
		unchanged,
		type Refusal as FieldRefusal,
		type StrategicBlock,
		type StrategicForm,
		type StrategicSetting,
		type StrategicSettings
	} from '$lib/settings';
	import HostActionNotice from './HostActionNotice.svelte';
	import LogText from './LogText.svelte';
	import Refusal from './Refusal.svelte';

	let {
		block,
		role,
		strategic,
		action,
		onsaved,
		onactionon
	}: {
		/** The block whose settings these are; give it or role. */
		block?: StrategicBlock;
		/** The role, by name, whose settings these are, when no block is given. */
		role?: string;
		/** settings.get's host.strategic. */
		strategic: StrategicSettings;
		/** The role's host action, which the delegate's classes say is off while it is. */
		action?: RoleAction;
		/** Called after a save that flai took, so that the page reads the settings again. */
		onsaved?: () => void;
		/** Called once the host action's Turn on passes, so that the page reads its state again. */
		onactionon?: () => void;
	} = $props();

	const uid = $props.id();
	const panel = $derived(settingsPanel(strategic, block ? { block } : { role: role ?? '' }));
	const rows = $derived(panel.rows);
	const shown = $derived(new Set(rows.map((s) => s.key)));

	let before = $state<StrategicForm>(untrack(() => strategicForm(rows)));
	let form = $state<StrategicForm>(untrack(() => strategicForm(rows)));
	let refused = $state<FieldRefusal[]>([]);
	let said = $state<{ ok: boolean; text: string; refusal?: HostRefusal } | null>(null);
	let busy = $state(false);

	// The settings read again, on a change to system-flow.yaml, a reconnect, or after a save, are
	// rebased under the form (S-0574): a field the operator changed keeps what they typed, the rest
	// shows the read, and a refusal stays while an edit it was about may still be there.
	$effect(() => {
		const read = rows;
		untrack(() => {
			const fresh = strategicForm(read);
			form = rebase($state.snapshot(before), $state.snapshot(form), fresh);
			before = fresh;
			const left = strategicChange(read, before, form);
			if (!('refused' in left) && unchanged(left)) refused = [];
		});
	});

	const change = $derived(strategicChange(rows, before, form));
	const dirty = $derived('refused' in change || !unchanged(change));
	const off = $derived(!strategic.editable);
	/** Reasons whose field is not one of the inputs here, said at the top. */
	const elsewhere = $derived(refused.filter((r) => !shown.has(r.field)));

	/** What the key of each of the delegate's classes of decision begins with. */
	const CLASSES = 'roles.delegate.permissions.';
	const isClass = (key: string) => key.startsWith(CLASSES);

	const name = (key: string) => key.split('.').at(-1) ?? key;
	/** The group a key is under after the panel's prefix: permissions, or release. */
	const group = (key: string) => {
		const parts = key.startsWith(panel.prefix)
			? key.slice(panel.prefix.length).split('.')
			: key.split('.').slice(1);
		return parts.length > 1 ? parts[0] : '';
	};
	const id = (key: string) => `${uid}-${key}`;
	const reasons = (key: string) => refused.filter((r) => r.field === key);
	const described = (s: StrategicSetting) =>
		[
			`${id(s.key)}-meaning`,
			STRATEGIC_HINTS[s.kind] ? `${id(s.key)}-hint` : '',
			s.risk ? `${id(s.key)}-risk` : '',
			s.allows?.length ? `${id(s.key)}-allows` : '',
			reasons(s.key).length ? `${id(s.key)}-refused` : ''
		]
			.filter(Boolean)
			.join(' ');

	async function save() {
		if ('refused' in change) {
			refused = change.refused;
			said = { ok: false, text: 'Not saved: correct what is marked below.' };
			return;
		}
		if (unchanged(change)) return;
		const params: Record<string, unknown> = { kind: 'manifest' };
		if (Object.keys(change.set).length) params.set = change.set;
		if (change.unset.length) params.unset = change.unset;
		busy = true;
		try {
			const r = await api('/api/settings', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(params)
			});
			const body = await r.json().catch(() => ({}));
			if (!r.ok) {
				refused = Array.isArray(body.refused) ? body.refused : [];
				const text = refused.length
					? 'Not saved: flai refused what is marked.'
					: (body.error ?? r.statusText);
				said = { ok: false, text, refusal: ofHostAction(refusalOf({ ...body, error: text })) };
				return;
			}
			refused = [];
			before = $state.snapshot(form);
			said = {
				ok: true,
				text: body.commit ? `saved in ${String(body.commit).slice(0, 7)}` : 'saved'
			};
			onsaved?.();
		} catch (e) {
			said = { ok: false, text: e instanceof Error ? e.message : String(e) };
		} finally {
			busy = false;
		}
	}

	/** A refusal's action ended: once it passes, as a Turn on does, the settings are read again. */
	function turnedOn(_action: unknown, end: RunEnd) {
		if (end.state !== 'passed') return;
		said = null;
		onsaved?.();
	}
</script>

{#snippet unsetNote(s: StrategicSetting)}
	{#if !s.set}
		<span class="text-xs text-muted" data-testid="default-{s.key}">
			{#if s.kind === 'agent'}
				unset: the project's agent
			{:else if s.default}
				unset: default <code>{s.default}</code>
			{:else}
				unset
			{/if}
		</span>
	{/if}
{/snippet}

{#snippet about(s: StrategicSetting)}
	<div class="mt-1 grid grid-cols-1 gap-x-4 gap-y-1 text-xs sm:grid-cols-2">
		<p id="{id(s.key)}-meaning" class="text-muted">{s.meaning}</p>
		{#if STRATEGIC_HINTS[s.kind]}
			<p id="{id(s.key)}-hint" class="text-muted" data-testid="hint-{s.key}">
				{STRATEGIC_HINTS[s.kind]}
			</p>
		{/if}
		{#if s.risk}
			<p id="{id(s.key)}-risk" class="text-warn" data-testid="risk-{s.key}">Risk: {s.risk}</p>
		{/if}
		{#if s.allows?.length}
			<p
				id="{id(s.key)}-allows"
				class="flex flex-wrap items-baseline gap-1 text-muted"
				data-testid="allows-{s.key}"
			>
				<span>Allows:</span>
				{#each s.allows as call, i (i)}
					<code class="rounded bg-raised px-1">{call}</code>
				{/each}
			</p>
		{/if}
	</div>
	{#if reasons(s.key).length}
		<div id="{id(s.key)}-refused" role="alert" data-testid="refused-{s.key}">
			{#each reasons(s.key) as r, i (i)}
				<p class="text-xs text-danger"><LogText text={r.reason} newTab /></p>
			{/each}
		</div>
	{/if}
{/snippet}

<!-- over the delegate's classes: what they are, and that it is off while its host action is -->
{#snippet classesHead()}
	<h3 class="mt-2 font-medium">Decisions the delegate may make for you</h3>
	<p class="mt-1 text-xs text-muted">
		Each kind is on until you turn it off. The threads of a kind that is off stay with you.
	</p>
	{#if action && !action.enabled}
		<div class="mt-2 rounded border border-line-strong bg-raised p-3">
			<HostActionNotice
				action={action.name}
				what="The delegate decides nothing until it is on. What you choose below holds from then."
				settings={strategic.editable}
				onturnedon={onactionon}
			/>
		</div>
	{/if}
{/snippet}

<section class="space-y-3 text-sm" data-testid="strategic-{panel.id}">
	<h2 class="font-medium">{panel.title}</h2>
	{#if rows.length === 0}
		<p class="text-xs text-muted" data-testid="strategic-none">
			flai on the host lists no settings for this role: flai may be older than this dashboard.
		</p>
	{:else}
		{@render editor()}
	{/if}
</section>

{#snippet editor()}
	{#if off}
		<div
			class="rounded border border-line-strong bg-raised p-3 text-xs"
			data-testid="strategic-readonly"
		>
			<p>
				Read-only: the settings host action is off for this project, so the dashboard may not change
				system-flow.yaml.
			</p>
			<Refusal refusal={settingsOff('', strategic.enable)} />
		</div>
	{/if}
	{#if elsewhere.length}
		<div
			class="rounded border border-danger bg-danger-soft p-2 text-xs text-danger"
			role="alert"
			data-testid="strategic-refused"
		>
			{#each elsewhere as r, i (i)}
				<p><code>{r.field}</code>: <LogText text={r.reason} newTab /></p>
			{/each}
		</div>
	{/if}

	<ul class="space-y-3">
		{#each rows as s, i (s.key)}
			{#if group(s.key) && group(s.key) !== group(rows[i - 1]?.key ?? '')}
				<li>
					{#if isClass(s.key)}
						{@render classesHead()}
					{:else}
						<h3 class="mt-2 text-xs font-medium text-muted">{group(s.key)}</h3>
					{/if}
				</li>
			{/if}
			<li class="rounded border border-line p-2" data-testid="row-{s.key}">
				{#if s.kind === 'agent'}
					<fieldset aria-describedby={described(s)}>
						<legend class="flex flex-wrap items-baseline gap-2">
							<span class="font-mono">{name(s.key)}</span>{@render unsetNote(s)}
						</legend>
						<div class="mt-1 grid grid-cols-1 gap-3 sm:grid-cols-3">
							<label class="block">
								<span class="mb-1 block text-xs text-muted">harness</span>
								<input
									class="w-full rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50"
									bind:value={form.agents[s.key].harness}
									placeholder="the project's"
									disabled={off || busy}
									aria-invalid={reasons(s.key).length > 0}
									data-testid="input-{s.key}-harness"
								/>
							</label>
							<label class="block">
								<span class="mb-1 block text-xs text-muted">model</span>
								<input
									class="w-full rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50"
									bind:value={form.agents[s.key].model}
									placeholder="the project's"
									disabled={off || busy}
									aria-invalid={reasons(s.key).length > 0}
									data-testid="input-{s.key}-model"
								/>
							</label>
							<label class="block">
								<span class="mb-1 block text-xs text-muted">config, one key=value a line</span>
								<textarea
									class="h-16 w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs disabled:opacity-50"
									bind:value={form.agents[s.key].config}
									placeholder="effort=high"
									disabled={off || busy}
									aria-invalid={reasons(s.key).length > 0}
									data-testid="input-{s.key}-config"></textarea>
							</label>
						</div>
					</fieldset>
				{:else}
					<div class="flex flex-wrap items-center gap-3">
						{#if isClass(s.key)}
							<label for={id(s.key)}>{permissionLabel(name(s.key))}</label>
							<code class="text-xs text-muted">{s.key}</code>
						{:else}
							<label class="font-mono" for={id(s.key)}>{name(s.key)}</label>
						{/if}
						{#if s.kind === 'boolean'}
							<input
								id={id(s.key)}
								type="checkbox"
								role="switch"
								checked={form.values[s.key] === 'true'}
								disabled={off || busy}
								aria-describedby={described(s)}
								aria-invalid={reasons(s.key).length > 0}
								data-testid="input-{s.key}"
								onchange={(e) => (form.values[s.key] = String(e.currentTarget.checked))}
							/>
						{:else if s.kind === 'choice'}
							<select
								id={id(s.key)}
								class="rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50"
								bind:value={form.values[s.key]}
								disabled={off || busy}
								aria-describedby={described(s)}
								aria-invalid={reasons(s.key).length > 0}
								data-testid="input-{s.key}"
							>
								<option value="">{s.default ? `default (${s.default})` : 'unset'}</option>
								{#each s.values ?? [] as v (v)}
									<option value={v}>{v}</option>
								{/each}
							</select>
						{:else if s.kind === 'number'}
							<input
								id={id(s.key)}
								type="number"
								min="0"
								step={s.whole ? 1 : 'any'}
								inputmode={s.whole ? 'numeric' : 'decimal'}
								class="w-32 rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50"
								value={form.values[s.key]}
								placeholder={s.default ?? ''}
								disabled={off || busy}
								aria-describedby={described(s)}
								aria-invalid={reasons(s.key).length > 0}
								data-testid="input-{s.key}"
								oninput={(e) => (form.values[s.key] = e.currentTarget.value)}
							/>
						{:else}
							<input
								id={id(s.key)}
								class="min-w-48 flex-1 rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50 {s.kind ===
								'text'
									? ''
									: 'font-mono text-xs'}"
								bind:value={form.values[s.key]}
								placeholder={s.default ?? STRATEGIC_PLACEHOLDERS[s.kind] ?? ''}
								disabled={off || busy}
								aria-describedby={described(s)}
								aria-invalid={reasons(s.key).length > 0}
								data-testid="input-{s.key}"
							/>
						{/if}
						{@render unsetNote(s)}
					</div>
				{/if}
				{@render about(s)}
			</li>
		{/each}
	</ul>

	<div class="flex flex-wrap items-center gap-3">
		<button
			class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
			disabled={off || busy || !dirty}
			data-testid="strategic-save"
			onclick={save}>Save</button
		>
		<span class="text-xs text-muted">
			Saved to system-flow.yaml and committed; an emptied field is removed, so its default applies.
		</span>
	</div>
	{#if said?.refusal}
		<div data-testid="strategic-said">
			<Refusal refusal={said.refusal} settings={strategic.editable} onEnded={turnedOn} />
		</div>
	{:else if said}
		<p
			class="text-xs {said.ok ? 'text-good' : 'text-danger'}"
			role={said.ok ? 'status' : 'alert'}
			data-testid="strategic-said"
		>
			<LogText text={said.text} newTab />
		</p>
	{/if}
{/snippet}
