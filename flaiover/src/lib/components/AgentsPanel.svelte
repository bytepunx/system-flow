<script lang="ts">
	// The Agents settings page (S-0949): a tile in the rail for each agent of the project, each
	// saying whether it is on, its model, and its harness by name, or that it uses the project's
	// default. A right click on a tile, or a long press on touch, opens a menu that turns the agent
	// on or off. An agent is on when its block and the host action that gates it, if any, are both on;
	// turning one on turns its host action on too (S-0963). The tile chosen, kept in the URL's hash as
	// PageSidebar keeps a pane's, shows its pane: whether it is on, its harness from the project's
	// harnesses by name, one turned off listed but marked, its model, and its options one key=value a line, saved through flai, each
	// refusal said beside its field, and a link to the agent's own page. Every change needs the
	// settings host action; while it is off every control is disabled and Refusal says it is turned
	// on only in a shell, with Why and no command (S-1036). A change flai refuses for a host action is
	// drawn by Refusal, with the actions that resolve it, such as a Turn on, or Upgrade flai for an
	// older flai's refusal; once one passes the page reads the settings again. What flai answers,
	// refuses, or could not read is drawn by LogText, each ID in it a link that opens in a new tab, so
	// that what was typed stays (S-1084).
	import { untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import {
		agentPaneForm,
		agentSave,
		agentTiles,
		enablementRequests,
		harnessOptions,
		harnessText,
		modelText,
		paneRefusals,
		PROJECT_DEFAULT,
		type AgentKind,
		type AgentPaneForm,
		type AgentTile,
		type PaneField,
		type PaneRefusal
	} from '$lib/agents';
	import type { RunEnd } from '$lib/actions';
	import { rebase } from '$lib/form';
	import { PageSidebarState } from '$lib/pagesidebar.svelte';
	import { refusalOf, type Refusal as HostRefusal } from '$lib/refusal';
	import {
		allowed,
		ofHostAction,
		type AgentSettingsRequest,
		type Refusal,
		type SettingsView
	} from '$lib/settings';
	import { longPress } from '../../routes/board/longpress';
	import LogText from './LogText.svelte';
	import Menu, { type MenuClose, type MenuEntry } from './Menu.svelte';
	import PageSidebar from './PageSidebar.svelte';
	import RefusalNotice from './Refusal.svelte';

	let {
		view,
		onsaved
	}: {
		/** What settings.get answered, its host present. */
		view: SettingsView;
		/** Called after a change flai took, so that the page reads the settings again. */
		onsaved?: () => void;
	} = $props();

	/** What each kind of agent is, as its pane says it. */
	const KIND: Readonly<Record<AgentKind, string>> = {
		story: 'The agent flai serve starts on each story.',
		'sub-agent': "A sub-agent the story's agent starts, in the story's session.",
		strategic: 'A strategic agent flai serve starts as a session of its own.',
		role: 'A role its file under design/workflows/roles defines.'
	};
	const TURN_OFF: MenuEntry = { action: 'off', label: 'Turn off' };
	const TURN_ON: MenuEntry = { action: 'on', label: 'Turn on' };

	/** What a change said, and flai's refusal whole when it refused it for a host action. */
	type Said = { ok: boolean; text: string; refusal?: HostRefusal };

	const tiles = $derived(agentTiles(view.host));
	const manifestGate = $derived(allowed(view, 'manifest'));
	const defaultGate = $derived(allowed(view, 'default_agent'));
	/** The settings host action off, while a change here needs it, as Refusal draws it. */
	const gated = $derived([manifestGate, defaultGate].find((g) => !g.ok)?.refusal);
	/** Whether an agent can be turned on or off here: its enabled key, through flai manifest set. */
	const toggles = $derived(manifestGate.ok);
	/** Whether the agent's pane can be saved here. */
	const editable = (t: AgentTile) =>
		manifestGate.ok && (t.through !== 'default_agent' || defaultGate.ok);

	// The tile chosen is kept in the hash both ways, as PageSidebar keeps a pane: each tile is a pane
	// of the state, which the rail draws itself, as tiles, above PageSidebar's empty list of entries.
	const sidebar = new PageSidebarState(() => ({
		entries: tiles.map((t) => ({ id: t.name, label: t.label, mode: 'pane' as const }))
	}));
	$effect(() => sidebar.listen());
	const tile = $derived(tiles.find((t) => t.name === sidebar.pane));

	const empty: AgentPaneForm = { enabled: true, harness: '', model: '', config: '' };
	/** The key of the agent the form was filled for. */
	let filledFor = $state(untrack(() => tile?.key));
	let before = $state<AgentPaneForm>(untrack(() => (tile ? agentPaneForm(tile) : empty)));
	let form = $state<AgentPaneForm>(untrack(() => (tile ? agentPaneForm(tile) : empty)));
	let refused = $state<PaneRefusal[]>([]);
	let said = $state<Said | null>(null);
	let busy = $state(false);
	/** What the last turn on or off from a tile's menu said, with the agent's label. */
	let notice = $state<Said | null>(null);

	// Another agent chosen fills the form from it; the same agent read again, after a save or a
	// change to system-flow.yaml, is rebased under the form (S-0574), so that what was typed and not
	// saved stays.
	$effect(() => {
		const t = tile;
		untrack(() => {
			if (!t) return;
			const fresh = agentPaneForm(t);
			if (t.key !== filledFor) {
				filledFor = t.key;
				before = fresh;
				form = structuredClone(fresh);
				refused = [];
				said = null;
				return;
			}
			form = rebase($state.snapshot(before), $state.snapshot(form), fresh);
			before = fresh;
		});
	});

	const pending = $derived(
		tile
			? agentSave(tile, view.host?.default_agent, before, form, tiles)
			: ([] as AgentSettingsRequest[])
	);
	const dirty = $derived('refused' in pending || pending.length > 0);
	const options = $derived(tile ? harnessOptions(view.host?.agent.named_harnesses, tile) : []);
	const reasons = (field: PaneField) => refused.filter((r) => r.field === field);

	/** One change through flai: what the server answered, and its body. */
	async function post(req: AgentSettingsRequest) {
		const r = await api('/api/settings', {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify(req)
		});
		const body: Record<string, unknown> = await r.json().catch(() => ({}));
		return { r, body };
	}

	/** flai's refusals of a change: settings.manifest's list, or the one error another kind gives. */
	function refusalsOf(r: Response, body: Record<string, unknown>): Refusal[] {
		if (Array.isArray(body.refused) && body.refused.length) return body.refused as Refusal[];
		return [{ field: '', reason: typeof body.error === 'string' ? body.error : r.statusText }];
	}

	/** flai's refusal of a change for a host action, read with refusalOf, else undefined. */
	const hostRefusal = (r: Response, body: Record<string, unknown>) =>
		ofHostAction(refusalOf(body, r.statusText));

	/** A refusal's action ended: once it passes, as a Turn on does, the page reads the settings again. */
	function resolved(end: RunEnd) {
		if (end.state !== 'passed') return;
		said = null;
		notice = null;
		onsaved?.();
	}

	/** Saves the pane: each request in order, stopping at the first flai refuses. */
	async function save() {
		const t = tile;
		if (!t) return;
		if ('refused' in pending) {
			refused = pending.refused;
			said = { ok: false, text: 'Not saved: correct what is marked.' };
			return;
		}
		const requests = pending;
		if (!requests.length) return;
		busy = true;
		refused = [];
		said = null;
		let wrote = false;
		let commit = '';
		try {
			for (const req of requests) {
				const { r, body } = await post(req);
				if (!r.ok) {
					const part = wrote ? 'Saved in part' : 'Not saved';
					const refusal = hostRefusal(r, body);
					if (refusal) {
						said = { ok: false, text: `${part}.`, refusal };
						return;
					}
					refused = paneRefusals(t, refusalsOf(r, body));
					said = { ok: false, text: `${part}: flai refused what is marked.` };
					return;
				}
				wrote = true;
				if (typeof body.commit === 'string') commit = body.commit;
			}
			before = $state.snapshot(form);
			said = { ok: true, text: commit ? `saved in ${commit.slice(0, 7)}` : 'saved' };
		} catch (e) {
			said = { ok: false, text: e instanceof Error ? e.message : String(e) };
		} finally {
			busy = false;
			if (wrote) onsaved?.();
		}
	}

	/**
	 * Turns the agent on or off from its tile's menu, through its enabled key, its host action turned
	 * on first when it is off: each request in order, stopping at the first flai refuses.
	 */
	async function turn(t: AgentTile, on: boolean) {
		const done = `${t.label} turned ${on ? 'on' : 'off'}`;
		busy = true;
		notice = null;
		let wrote = false;
		try {
			for (const req of enablementRequests(t, on, tiles)) {
				const { r, body } = await post(req);
				if (!r.ok) {
					const refusal = hostRefusal(r, body);
					if (refusal) {
						notice = { ok: false, text: `Not ${done}.`, refusal };
						return;
					}
					const why = refusalsOf(r, body).map((x) => x.reason);
					notice = { ok: false, text: `Not ${done}: ${why.join('; ')}` };
					return;
				}
				wrote = true;
			}
			notice = { ok: true, text: done };
		} catch (e) {
			notice = { ok: false, text: e instanceof Error ? e.message : String(e) };
		} finally {
			busy = false;
			if (wrote) onsaved?.();
		}
	}

	// A tile's menu: a right click opens it at the pointer, the keyboard's menu key below the tile,
	// and a long press on touch below the tile.
	let menu = $state<{ name: string; x: number; y: number } | null>(null);
	const menuTile = $derived(menu ? tiles.find((t) => t.name === menu!.name) : undefined);
	const menuEntries = $derived(menuTile?.enabled ? [TURN_OFF] : [TURN_ON]);
	const press = longPress();
	function below(el: Element) {
		const box = el.getBoundingClientRect();
		return { x: box.left, y: box.bottom };
	}
	function openMenu(e: MouseEvent, t: AgentTile) {
		// Shift with the mouse keeps the browser's own menu, for the tile's link
		if (!toggles || busy || (e.shiftKey && e.button === 2)) return;
		e.preventDefault();
		// a long press that already opened it is the same press's native menu
		press.cancel();
		if (press.fired) return;
		const keyboard = e.clientX === 0 && e.clientY === 0;
		const at = keyboard ? below(e.currentTarget as Element) : { x: e.clientX, y: e.clientY };
		menu = { name: t.name, ...at };
	}
	function pressTile(e: PointerEvent, t: AgentTile) {
		if (!toggles || busy) return;
		const el = e.currentTarget as Element;
		press.down(e, () => (menu = { name: t.name, ...below(el) }));
	}
	function closeMenu(how: MenuClose) {
		const name = menu?.name;
		menu = null;
		if (how === 'escape' && name)
			document.querySelector<HTMLElement>(`[data-agent-tile="${name}"]`)?.focus();
	}
	function pick(action: string) {
		const t = menuTile;
		menu = null;
		if (t) void turn(t, action === 'on');
	}
	/** A click that opens the link elsewhere, which the browser handles. */
	const elsewhere = (e: MouseEvent) =>
		e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey;

	/** A tile's look: the one chosen marked, and on touch no callout over its menu. */
	function tileLook(chosen: boolean): string {
		const mark = chosen ? 'border-accent bg-raised' : 'border-line';
		const touch = toggles ? '[-webkit-touch-callout:none]' : '';
		return `block rounded border px-2 py-1.5 hover:bg-raised ${mark} ${touch}`;
	}
	const nameLook = (chosen: boolean) => (chosen ? 'text-accent' : 'text-ink');
	const pillLook = (on: boolean) => (on ? 'bg-good-soft text-good' : 'bg-raised text-muted');
	const field = 'w-full rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50';
</script>

{#snippet refusals(at: PaneField)}
	{#if reasons(at).length}
		<div role="alert" data-testid="refused-{at}">
			{#each reasons(at) as r, i (i)}
				<p class="text-xs text-danger"><LogText text={r.reason} newTab /></p>
			{/each}
		</div>
	{/if}
{/snippet}

{#snippet saidLine(s: Said, testid: string)}
	{#if s.refusal}
		<div class="space-y-1" data-testid={testid}>
			<p class="text-xs text-danger"><LogText text={s.text} newTab /></p>
			<RefusalNotice refusal={s.refusal} settings={view.here} onEnded={(_, end) => resolved(end)} />
		</div>
	{:else}
		<p
			class="text-xs {s.ok ? 'text-good' : 'text-danger'}"
			role={s.ok ? 'status' : 'alert'}
			data-testid={testid}
		>
			<LogText text={s.text} newTab />
		</p>
	{/if}
{/snippet}

{#snippet rail()}
	<ul class="flex gap-2 overflow-x-auto md:flex-col md:overflow-visible" data-testid="agent-tiles">
		{#each tiles as t (t.key)}
			{@const chosen = tile?.key === t.key}
			<li class="shrink-0">
				<a
					class={tileLook(chosen)}
					href="#{encodeURIComponent(t.name)}"
					aria-current={chosen ? 'true' : undefined}
					data-agent-tile={t.name}
					data-testid="agent-tile-{t.name}"
					onclick={(e) => {
						if (!elsewhere(e)) sidebar.choose(t.name);
					}}
					onclickcapture={(e) => press.click(e)}
					oncontextmenu={(e) => openMenu(e, t)}
					onpointerdown={(e) => pressTile(e, t)}
					onpointermove={(e) => press.move(e)}
					onpointerup={() => press.up()}
					onpointercancel={() => press.up()}
				>
					<span class="flex items-center gap-2">
						<span class="min-w-0 truncate font-medium {nameLook(chosen)}">{t.label}</span>
						<span
							class="ml-auto rounded-full px-1.5 text-xs {pillLook(t.enabled)}"
							data-testid="agent-tile-enabled">{t.enabled ? 'on' : 'off'}</span
						>
					</span>
					<span class="block truncate text-xs text-muted" data-testid="agent-tile-model"
						>{modelText(t)}</span
					>
					<span class="block truncate text-xs text-muted" data-testid="agent-tile-harness"
						>{harnessText(t)}</span
					>
				</a>
			</li>
		{/each}
	</ul>
{/snippet}

{#snippet pane(t: AgentTile)}
	{@const off = !editable(t) || busy}
	<section class="space-y-3 rounded border border-line bg-surface p-4" data-testid="agent-pane">
		<div class="flex flex-wrap items-baseline gap-3">
			<h2 class="font-semibold text-ink" data-testid="agent-pane-title">{t.label}</h2>
			{#if t.page}
				<a
					class="text-xs underline"
					href={t.page.startsWith('/agents/')
						? resolve('/agents/[agent]', { agent: t.name })
						: resolve('/workflow/[role]', { role: t.name })}
					data-testid="agent-page-link">Open the {t.label}'s page</a
				>
			{/if}
		</div>
		<p class="text-xs text-muted">{KIND[t.kind]}</p>
		{@render refusals('agent')}
		<form
			class="space-y-3"
			novalidate
			onsubmit={(e) => {
				e.preventDefault();
				void save();
			}}
		>
			<div>
				<label class="flex items-center gap-2">
					<input
						type="checkbox"
						role="switch"
						bind:checked={form.enabled}
						disabled={off}
						aria-invalid={reasons('enabled').length > 0}
						data-testid="agent-enabled"
					/>
					<span>Enabled</span>
					<code class="text-xs text-muted">{t.enabledKey}</code>
				</label>
				{#if t.action}
					<p class="mt-1 text-xs text-muted" data-testid="agent-action">
						flai serve starts it only while the host action <code>{t.action}</code> is on, which is
						{t.actionOn ? 'on' : 'off'}. Turning it on here turns that action on too; turning it off
						leaves the action as it is.
					</p>
				{/if}
				{@render refusals('enabled')}
			</div>
			<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
				<label class="block">
					<span class="mb-1 block text-xs text-muted">harness, one of the project's by name</span>
					<select
						class={field}
						bind:value={form.harness}
						disabled={off}
						aria-invalid={reasons('harness').length > 0}
						data-testid="agent-harness"
					>
						{#each options as o (o.value)}
							<option
								class={o.enabled && o.listed ? '' : 'text-muted'}
								value={o.value}
								data-enabled={o.enabled}>{o.label}</option
							>
						{/each}
					</select>
					{@render refusals('harness')}
				</label>
				<label class="block">
					<span class="mb-1 block text-xs text-muted">model and version</span>
					<input
						class="{field} font-mono text-xs"
						bind:value={form.model}
						placeholder={modelText({ ...t, model: '' })}
						disabled={off}
						aria-invalid={reasons('model').length > 0}
						data-testid="agent-model"
					/>
					{@render refusals('model')}
				</label>
			</div>
			<label class="block">
				<span class="mb-1 block text-xs text-muted">options, one key=value a line</span>
				<textarea
					class="{field} h-20 font-mono text-xs"
					bind:value={form.config}
					placeholder="effort=high"
					disabled={off}
					aria-invalid={reasons('options').length > 0}
					data-testid="agent-options"></textarea>
				{@render refusals('options')}
			</label>
			<div class="flex flex-wrap items-center gap-3">
				<button
					type="submit"
					class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
					disabled={off || !dirty}
					data-testid="agent-save">Save</button
				>
				<span class="text-xs text-muted">
					Saved to system-flow.yaml, under <code>{t.key}</code>, and committed; an emptied field is
					removed, so the {PROJECT_DEFAULT} applies.
				</span>
			</div>
			{#if said}{@render saidLine(said, 'agent-said')}{/if}
		</form>
	</section>
{/snippet}

<div class="space-y-3" data-testid="agents">
	{#if gated}
		<div
			class="space-y-1 rounded border border-line-strong bg-raised p-3 text-xs"
			data-testid="gate"
		>
			<p>
				Read-only: every change of an agent needs the settings host action, which is off for this
				project.
			</p>
			<RefusalNotice refusal={gated} />
		</div>
	{/if}
	{#if notice}{@render saidLine(notice, 'agents-notice')}{/if}
	{#if view.host?.agent.agents_error}
		<p class="text-xs text-danger" role="alert" data-testid="agents-error">
			<LogText text={view.host.agent.agents_error} newTab />
		</p>
	{/if}
	<PageSidebar label="Agents" entries={[]} header={rail}>
		{#if tile}{@render pane(tile)}{/if}
	</PageSidebar>
</div>

{#if menu && menuTile}
	<Menu
		x={menu.x}
		y={menu.y}
		label="{menuTile.label} agent"
		testid="agent-menu"
		groups={[{ heading: menuTile.label, entries: menuEntries }]}
		onpick={pick}
		onclose={closeMenu}
	/>
{/if}
