<script lang="ts">
	// The project's harnesses (S-0948, ADR-0367): a rail with a tile per harness, its name, whether
	// it is on, and how many of the project's agents use it, with a tooltip naming them; and the
	// selected harness's settings in tabs, one per group its type takes, with Save, Back to the
	// defaults, and Test. The selected harness and tab are kept in the address, so a reload or a
	// shared link shows the same ones. A right click on a tile, a long press on touch, or its ⋯
	// button opens its menu: Enable or Disable, Clone, which asks for the new name, and Delete, which
	// asks before it removes the harness and is unavailable, with why, while an agent uses it. Add
	// harness takes a name and a type. A refusal, the dashboard's before sending or flai's, is said
	// beside the field it names; Test, a read, shows each check's outcome and a failed one's reason
	// beside the field that fixes it. Every change needs the settings host action; while it is off
	// the page says so, and Refusal that it is turned on only in a shell, with no command (S-1036). A
	// change flai refuses for a host action is drawn by Refusal, with the actions that resolve it,
	// its Turn on reading the settings again once it passes. What it shows and sends is
	// $lib/harnesses's; this component lays it out and posts it. What flai answers, refuses, or finds
	// in a test is drawn by LogText, each ID in it a link that opens in a new tab, so that what was
	// typed stays (S-1084).
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import type { RunEnd } from '$lib/actions';
	import { api } from '$lib/api';
	import { rebase } from '$lib/form';
	import {
		HARNESS_TYPES,
		type HarnessProbe,
		type NamedHarness,
		type NamedHarnessFrom,
		ofHostAction,
		type Refusal as FieldRefusal,
		type SettingsView
	} from '$lib/settings';
	import { refusalOf, type Refusal as HostRefusal } from '$lib/refusal';
	import {
		addChange,
		checkReason,
		cloneChange,
		deleteState,
		denyGivesUp,
		enableChange,
		guardGivesUp,
		harnessForm,
		harnessGate,
		harnessGroups,
		harnessSearch,
		harnessTiles,
		keyLine,
		namedHarnesses,
		refusalFields,
		removeChange,
		removeQuestion,
		resetChange,
		saveChanges,
		selectedHarness,
		testChange,
		testOutcome,
		type HarnessField,
		type HarnessFieldKey,
		type HarnessForm,
		type HarnessGroup
	} from '$lib/harnesses';
	import { longPress } from '../../routes/board/longpress';
	import LogText from './LogText.svelte';
	import Menu, { type MenuClose, type MenuEntry, type MenuGroup } from './Menu.svelte';
	import Refusal from './Refusal.svelte';
	import Tabs from './Tabs.svelte';

	let {
		view,
		everywhere = false,
		onsaved
	}: {
		/** settings.get's answer, with host.agent's named_harnesses, agents, and agents_count. */
		view: SettingsView;
		/** Whether Save and Back to the defaults write every project's entry rather than this one's. */
		everywhere?: boolean;
		/** Called after a change flai took, so that the page reads the settings again. */
		onsaved?: () => void | Promise<void>;
	} = $props();

	const uid = $props.id();
	const harnesses = $derived(namedHarnesses(view));
	const tiles = $derived(harnessTiles(view));
	const names = $derived(tiles.map((t) => t.name));
	const agents = $derived(view.host?.agent.agents ?? []);
	const host = $derived(
		view.host ? { name: view.host.agent.name, command: view.host.agent.command } : undefined
	);
	const selected = $derived(selectedHarness(page.url.searchParams, names));
	const current = $derived(harnesses.find((h) => h.name === selected));
	const groups = $derived(current ? harnessGroups(current) : []);
	const shownKeys = $derived(groups.flatMap((g) => g.fields.map((f) => f.key as string)));
	/** Add, clone, enable, and remove are always the project's own, whatever the scope chosen. */
	const own = $derived(harnessGate(view));
	/** Save and Back to the defaults, for every project when that is chosen. */
	const saving = $derived(harnessGate(view, everywhere));

	let busy = $state(false);
	let testing = $state(false);
	/** What the last action said, and flai's refusal when it refused for a host action. */
	let said = $state<{ ok: boolean; text: string; refusal?: HostRefusal } | null>(null);
	/** Save's refusals, each under the field it names, or beside Save when no field shown is it. */
	let saveRefused = $state<FieldRefusal[]>([]);
	/** Whether the Add harness fields are open, what they hold, and what was refused of them. */
	let adding = $state(false);
	let addName = $state('');
	let addType = $state('claude-code');
	let addRefused = $state<FieldRefusal[]>([]);
	/** The harness whose Clone is asking for a new name, the name typed, and why it was refused. */
	let cloning = $state<string | null>(null);
	let cloneName = $state('');
	let cloneRefused = $state<string[]>([]);
	/** The harness whose Delete is waiting for a yes. */
	let deleting = $state<string | null>(null);
	let tested = $state<{
		name: string;
		outcome: ReturnType<typeof testOutcome>;
		warnings: string[];
	} | null>(null);
	let menu = $state<{ name: string; x: number; y: number } | null>(null);
	const tileEls: Record<string, HTMLButtonElement> = $state({});
	const press = longPress();

	// The form of the selected harness. A read after a save, or a push, is rebased under it (S-0574):
	// a field changed keeps what was typed. Selecting another harness fills it afresh.
	let formOf = '';
	let before = $state<HarnessForm | null>(null);
	let form = $state<HarnessForm | null>(null);
	$effect(() => {
		const h = current;
		const cmd = host;
		untrack(() => {
			if (!h) {
				formOf = '';
				before = form = null;
				return;
			}
			const fresh = harnessForm(h, cmd);
			if (formOf !== h.name || !before || !form) {
				formOf = h.name;
				before = fresh;
				form = structuredClone(fresh);
				saveRefused = [];
				return;
			}
			form = rebase($state.snapshot(before), $state.snapshot(form), fresh);
			before = fresh;
		});
	});

	const change = $derived(before && form ? saveChanges(before, form, everywhere) : []);
	const dirty = $derived('refused' in change || change.length > 0);
	const outcome = $derived(tested && tested.name === selected ? tested.outcome : null);
	/** The tabs holding a field a refusal or a failed check names, marked so the reader finds it. */
	const flagged = $derived.by(() => {
		const out: string[] = [...(outcome?.failedGroups ?? [])];
		for (const r of saveRefused) {
			const g = groups.find((x) => x.fields.some((f) => f.key === r.field));
			if (g && !out.includes(g.id)) out.push(g.id);
		}
		return out;
	});
	const tabLabel = (g: HarnessGroup) => (flagged.includes(g.id) ? `${g.label} (fix)` : g.label);
	const tabs = $derived(groups.map((g) => ({ id: g.id, label: tabLabel(g) })));
	/** Save's refusals that name no field the tabs show, said beside Save. */
	const unplaced = $derived(saveRefused.filter((r) => !shownKeys.includes(r.field)));
	const reasonsOf = (list: FieldRefusal[]) => list.map((r) => r.reason);

	/** Writes a harness into the address, keeping its other parameters and its tab if it has it. */
	function select(name: string) {
		const h = harnesses.find((x) => x.name === name);
		const params = harnessSearch(page.url.searchParams, name, names, h && harnessGroups(h));
		const search = params.toString();
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- the address already shown, with only its search parameters changed
		void goto(page.url.pathname + (search ? `?${search}` : '') + page.url.hash, {
			replaceState: true,
			keepFocus: true,
			noScroll: true
		});
	}

	function choose(name: string) {
		if (name === selected) return;
		said = null;
		cloning = null;
		deleting = null;
		select(name);
	}

	type Answer =
		| { ok: true; body: Record<string, unknown> }
		| { ok: false; text: string; refusal?: HostRefusal };

	/** One POST to /api/settings: flai's answer, or its refusal, read whole when for a host action. */
	async function post(body: object): Promise<Answer> {
		try {
			const r = await api('/api/settings', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(body)
			});
			const res = await r.json().catch(() => ({}));
			if (r.ok) return { ok: true, body: res };
			const text = res.error ?? r.statusText;
			return { ok: false, text, refusal: ofHostAction(refusalOf(res, text)) };
		} catch (e) {
			return { ok: false, text: e instanceof Error ? e.message : String(e) };
		}
	}

	async function save() {
		if (!before || !form) return;
		const c = saveChanges(before, form, everywhere);
		if ('refused' in c) {
			saveRefused = c.refused;
			said = { ok: false, text: 'Not saved: correct what is marked.' };
			return;
		}
		if (!c.length) return;
		busy = true;
		let took = false;
		try {
			for (const body of c) {
				const r = await post(body);
				if (!r.ok) {
					// a refusal for a host action is drawn by Refusal; flai's beside its fields
					saveRefused = r.refusal ? [] : refusalFields(r.text);
					const marked = saveRefused.length > 0;
					const text = marked ? 'Not saved: flai refused what is marked.' : r.text;
					said = { ok: false, text, refusal: r.refusal };
					return;
				}
				took = true;
			}
			saveRefused = [];
			before = $state.snapshot(form);
			said = { ok: true, text: 'saved' };
		} finally {
			busy = false;
			if (took) await onsaved?.();
		}
	}

	/**
	 * An action from the menu or the pane: said when done, and the settings read again. refill fills
	 * the form afresh from that read, over what was typed, as Back to the defaults does.
	 */
	async function act(body: object, done: string, refill = false) {
		busy = true;
		try {
			const r = await post(body);
			if (!r.ok) {
				said = { ok: false, text: r.text, refusal: r.refusal };
				return false;
			}
			said = { ok: true, text: done };
			if (refill) formOf = '';
			await onsaved?.();
			return true;
		} finally {
			busy = false;
		}
	}

	function openAdd() {
		addRefused = [];
		addName = '';
		addType = 'claude-code';
		adding = true;
	}

	/** flai's refusal of an add: a name or type beside its field, the rest beside Add. */
	function addRefusal(text: string): FieldRefusal[] {
		const placed = (f: string) => f === 'name' || f === 'type';
		return refusalFields(text).map((x) => (placed(x.field) ? x : { field: '', reason: x.reason }));
	}

	async function add() {
		const c = addChange({ name: addName, type: addType }, names);
		if ('refused' in c) {
			addRefused = c.refused;
			return;
		}
		busy = true;
		const r = await post(c);
		busy = false;
		if (!r.ok && r.refusal) {
			addRefused = [];
			said = { ok: false, text: r.text, refusal: r.refusal };
			return;
		}
		if (!r.ok) {
			addRefused = addRefusal(r.text);
			return;
		}
		adding = false;
		addRefused = [];
		said = { ok: true, text: `added ${c.name}` };
		await onsaved?.();
		select(c.name);
	}

	async function clone() {
		if (!cloning) return;
		const c = cloneChange(cloning, cloneName, names);
		if ('refused' in c) {
			cloneRefused = c.refused.map((r) => r.reason);
			return;
		}
		busy = true;
		const r = await post(c);
		busy = false;
		if (!r.ok && r.refusal) {
			cloneRefused = [];
			said = { ok: false, text: r.text, refusal: r.refusal };
			return;
		}
		if (!r.ok) {
			cloneRefused = refusalFields(r.text).map((x) => x.reason);
			return;
		}
		cloning = null;
		cloneRefused = [];
		said = { ok: true, text: `cloned ${c.name} as ${c.clone}` };
		await onsaved?.();
		select(c.clone ?? c.name);
	}

	async function remove(name: string) {
		deleting = null;
		if (await act(removeChange(name), `removed ${name}`)) select(names[0] ?? '');
	}

	async function test() {
		const h = current;
		if (!h) return;
		testing = true;
		try {
			const r = await post(testChange(h.name));
			if (!r.ok) {
				tested = null;
				said = { ok: false, text: r.text, refusal: r.refusal };
				return;
			}
			const probe = r.body as unknown as HarnessProbe;
			const warnings = Array.isArray(r.body.warnings) ? (r.body.warnings as string[]) : [];
			tested = { name: h.name, outcome: testOutcome(probe, h), warnings };
		} finally {
			testing = false;
		}
	}

	/** The menu of a harness: Enable or Disable, Clone, and Delete, disabled with why while in use. */
	function menuGroups(name: string): MenuGroup[] {
		const h = harnesses.find((x) => x.name === name);
		if (!h) return [];
		const d = deleteState(h, agents);
		const entries: MenuEntry[] = [
			{ action: 'toggle', label: h.enabled ? 'Disable' : 'Enable' },
			{ action: 'clone', label: 'Clone…' },
			d.allowed
				? { action: 'delete', label: 'Delete…' }
				: { action: 'delete', label: 'Delete…', disabled: d.reason }
		];
		return [{ heading: name, entries }];
	}

	function below(el: Element) {
		const box = el.getBoundingClientRect();
		return { x: box.left, y: box.bottom };
	}

	function openMenu(name: string, at: { x: number; y: number }) {
		if (!own.ok) return;
		menu = { name, ...at };
	}

	function contextMenu(e: MouseEvent, name: string) {
		// while changes are off there is nothing to offer: the browser keeps its own menu
		if (!own.ok) return;
		e.preventDefault();
		// a long press that already opened it is the same press's native menu
		press.cancel();
		if (press.fired) return;
		const keyboard = e.clientX === 0 && e.clientY === 0;
		openMenu(name, keyboard ? below(e.currentTarget as Element) : { x: e.clientX, y: e.clientY });
	}

	function closeMenu(how: MenuClose) {
		const name = menu?.name;
		menu = null;
		if (how === 'escape' && name) tileEls[name]?.focus();
	}

	function pick(action: string) {
		const h = harnesses.find((x) => x.name === menu?.name);
		menu = null;
		if (!h) return;
		if (action === 'toggle') {
			const done = h.enabled ? 'disabled' : 'enabled';
			void act(enableChange(h.name, !h.enabled), `${done} ${h.name}`);
			return;
		}
		said = null;
		if (h.name !== selected) select(h.name);
		cloning = null;
		deleting = null;
		if (action === 'clone') {
			cloneRefused = [];
			cloneName = '';
			cloning = h.name;
		} else if (action === 'delete') deleting = h.name;
	}

	const FROM: Record<NamedHarnessFrom, string> = {
		project: "this project's own",
		'every project': "every project's, read here",
		default: "the host's default"
	};

	function value(key: HarnessFieldKey): string {
		return form ? String(form[key]) : '';
	}
	function set(key: HarnessFieldKey, v: string | boolean) {
		if (form) (form as Record<string, unknown>)[key] = v;
	}
	/** Whether a field can be changed now: an editable one while its change is allowed. */
	function locked(f: HarnessField): boolean {
		if (!f.editable || busy) return true;
		return f.key === 'enabled' ? !own.ok : !saving.ok;
	}
	/** Save's refusals of a field, and a failed check's reason on it. */
	const whyOf = (key: string) => saveRefused.filter((r) => r.field === key).map((r) => r.reason);
	const failedOf = (key: HarnessFieldKey) => outcome?.byField[key];
	const invalid = (key: HarnessFieldKey) => Boolean(failedOf(key) || whyOf(key).length);
	/** Add's refusals of a field, '' for those beside Add. */
	const addWhy = (key: string) => addRefused.filter((r) => r.field === key).map((r) => r.reason);
	const FIELD = 'w-full rounded border bg-surface px-2 py-1 disabled:opacity-50';
	/** A text field's look, its border marked while something is wrong with it. */
	function inputClass(bad: boolean, mono = true): string {
		const look = mono ? `${FIELD} font-mono text-xs` : FIELD;
		return `${look} ${bad ? 'border-danger' : 'border-line-strong'}`;
	}
	const TILE = 'flex min-w-0 flex-1 items-center gap-2 rounded px-2 py-1 text-left';
	/** A tile's look: the selected one stands out; a long press must not bring the touch callout. */
	function tileClass(isCurrent: boolean): string {
		const look = isCurrent ? 'bg-raised font-semibold text-accent' : 'text-ink-soft';
		const touch = own.ok ? ' [-webkit-touch-callout:none]' : '';
		return `${TILE} whitespace-nowrap hover:bg-raised hover:text-accent ${look}${touch}`;
	}
	const tone = (ok: boolean | undefined) => (ok ? 'text-good' : 'text-danger');
	const STATE_TONE: Record<string, string> = {
		passed: 'text-good',
		failed: 'text-danger',
		skipped: 'text-muted'
	};
	/** A refusal's action ended: once it passes, as a Turn on does, the settings are read again. */
	async function turnedOn(_action: unknown, end: RunEnd) {
		if (end.state !== 'passed') return;
		said = null;
		await onsaved?.();
	}
</script>

{#snippet gateLine(g: { text: string; refusal: HostRefusal })}
	<div class="rounded border border-line-strong bg-raised p-2 text-xs" data-testid="harnesses-gate">
		<p>{g.text}</p>
		<Refusal refusal={g.refusal} />
	</div>
{/snippet}

{#snippet reasons(list: string[], testid: string)}
	{#if list.length}
		<div role="alert" data-testid={testid}>
			{#each list as r, i (i)}
				<p class="mt-1 text-xs text-danger"><LogText text={r} newTab /></p>
			{/each}
		</div>
	{/if}
{/snippet}

{#snippet field(h: NamedHarness, f: HarnessField)}
	{@const id = `${uid}-${f.key}`}
	{@const failed = failedOf(f.key)}
	<div data-testid="harness-field-{f.key}">
		{#if f.input === 'checkbox'}
			<label class="flex items-start gap-2">
				<input
					{id}
					type="checkbox"
					class="mt-1"
					checked={Boolean(form?.[f.key])}
					disabled={locked(f)}
					aria-invalid={invalid(f.key)}
					data-testid="harness-input-{f.key}"
					onchange={(e) => set(f.key, e.currentTarget.checked)}
				/>
				<span class="font-mono text-xs">{f.label}</span>
			</label>
		{:else}
			<label for={id} class="mb-1 block text-xs text-muted">{f.label}</label>
			{#if f.input === 'select'}
				<select
					{id}
					class={inputClass(invalid(f.key))}
					value={value(f.key)}
					disabled={locked(f)}
					aria-invalid={invalid(f.key)}
					data-testid="harness-input-{f.key}"
					onchange={(e) => set(f.key, e.currentTarget.value)}
				>
					{#each f.options ?? [] as o (o.value)}
						<option value={o.value}>{o.label}</option>
					{/each}
				</select>
			{:else if f.input === 'lines' || f.input === 'pairs'}
				<textarea
					{id}
					class="h-20 {inputClass(invalid(f.key))}"
					value={value(f.key)}
					placeholder={f.placeholder}
					disabled={locked(f)}
					aria-invalid={invalid(f.key)}
					data-testid="harness-input-{f.key}"
					oninput={(e) => set(f.key, e.currentTarget.value)}></textarea>
			{:else}
				<input
					{id}
					class={inputClass(invalid(f.key))}
					value={value(f.key)}
					placeholder={f.placeholder}
					disabled={locked(f)}
					aria-invalid={invalid(f.key)}
					data-testid="harness-input-{f.key}"
					oninput={(e) => set(f.key, e.currentTarget.value)}
				/>
			{/if}
		{/if}
		{#if f.command}
			<p class="mt-1 text-xs text-muted" data-testid="harness-command-{f.key}">
				Set on the host: <code class="rounded bg-surface px-1">{f.command}</code>
			</p>
		{/if}
		{#if f.via === 'agent'}
			<p class="mt-1 text-xs text-muted" data-testid="harness-via-{f.key}">
				The host's command for this project, saved with it.
			</p>
		{/if}
		{#if f.key === 'guard'}
			<p class="mt-1 text-xs text-muted" data-testid="harness-guard-gives-up">{guardGivesUp(h)}</p>
		{:else if f.key === 'deny_protected'}
			<p class="mt-1 text-xs text-muted" data-testid="harness-deny-gives-up">{denyGivesUp(h)}</p>
		{:else if f.key === 'key_env'}
			<p class="mt-1 text-xs text-muted">
				A key is never shown or asked for here: set its variable in flai serve's environment.
			</p>
			{#if keyLine(h, false)}
				<p class="mt-1 text-xs {tone(h.key_set)}" data-testid="harness-key">{keyLine(h, false)}</p>
			{/if}
		{:else if f.key === 'spend_key_env' && keyLine(h, true)}
			<p class="mt-1 text-xs {tone(h.spend_key_set)}" data-testid="harness-spend-key">
				{keyLine(h, true)}
			</p>
		{/if}
		{@render reasons(whyOf(f.key), `harness-refused-${f.key}`)}
		{#if failed}
			<p class="mt-1 text-xs text-danger" role="alert" data-testid="harness-failed-{f.key}">
				<LogText text={failed} newTab />
			</p>
		{/if}
	</div>
{/snippet}

{#snippet saidLine()}
	{#if said?.refusal}
		<div data-testid="harnesses-said">
			<Refusal refusal={said.refusal} settings={view.here} onEnded={turnedOn} />
		</div>
	{:else if said}
		<p
			class="text-xs {tone(said.ok)}"
			role={said.ok ? 'status' : 'alert'}
			data-testid="harnesses-said"
		>
			<LogText text={said.text} newTab />
		</p>
	{/if}
{/snippet}

{#snippet checks()}
	{#if outcome}
		<div class="rounded border border-line p-2 text-xs" role="status" data-testid="harness-checks">
			{#if outcome.passed}
				<p class="text-good">Every check passed.</p>
			{:else}
				<p class="text-danger">A check failed: its reason is beside the field that fixes it.</p>
			{/if}
			<ul class="mt-1 space-y-0.5">
				{#each outcome.checks as c, i (i)}
					<li data-testid="harness-check-{c.name}" data-state={c.state}>
						<span class="font-medium">{c.label}</span>:
						<span class={STATE_TONE[c.state]}>{c.state}</span>
						<span class="text-muted"><LogText text={checkReason(c)} newTab /></span>
					</li>
				{/each}
			</ul>
			{#each tested?.warnings ?? [] as w, i (i)}
				<p class="mt-1 text-muted"><LogText text={w} newTab /></p>
			{/each}
		</div>
	{/if}
{/snippet}

{#snippet asks(h: NamedHarness)}
	{#if cloning === h.name}
		<div class="rounded border border-line p-2 text-xs" data-testid="harness-clone">
			<label class="mb-1 block text-muted" for="{uid}-clone">
				Clone {h.name} under a new name, with its type, settings, and whether it is on
			</label>
			<input
				id="{uid}-clone"
				class={inputClass(cloneRefused.length > 0, false)}
				bind:value={cloneName}
				placeholder="{h.name} (copy)"
				aria-invalid={cloneRefused.length > 0}
				data-testid="harness-clone-name"
			/>
			{@render reasons(cloneRefused, 'harness-clone-refused')}
			<div class="mt-2 flex gap-2">
				<button
					class="rounded border border-line-strong px-2 disabled:opacity-50"
					disabled={busy || !own.ok}
					data-testid="harness-clone-yes"
					onclick={clone}>Clone</button
				>
				<button
					class="rounded border border-line-strong px-2"
					data-testid="harness-clone-no"
					onclick={() => (cloning = null)}>Cancel</button
				>
			</div>
		</div>
	{/if}
	{#if deleting === h.name}
		<div class="rounded border border-danger p-2 text-xs" data-testid="harness-delete">
			<p>{removeQuestion(h.name)}</p>
			<div class="mt-2 flex gap-2">
				<button
					class="rounded border border-danger px-2 text-danger disabled:opacity-50"
					disabled={busy || !own.ok}
					data-testid="harness-delete-yes"
					onclick={() => remove(h.name)}>Remove</button
				>
				<button
					class="rounded border border-line-strong px-2"
					data-testid="harness-delete-no"
					onclick={() => (deleting = null)}>Keep it</button
				>
			</div>
		</div>
	{/if}
{/snippet}

{#snippet pane(h: NamedHarness, list: HarnessGroup[])}
	<div class="space-y-3" data-testid="harness-pane" data-harness={h.name}>
		<div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
			<h4 class="font-medium">{h.name}</h4>
			<span class="font-mono text-xs text-muted">{h.type}</span>
			<span class="text-xs text-muted">{h.enabled ? 'on' : 'off'}, {FROM[h.from]}</span>
			<button
				class="ml-auto rounded border border-line-strong px-3 py-1 text-xs disabled:opacity-50"
				disabled={testing}
				data-testid="harness-test"
				onclick={test}>{testing ? 'Testing…' : 'Test'}</button
			>
		</div>
		{@render asks(h)}
		{@render checks()}
		{#if form}
			<Tabs {tabs} label="{h.name} settings" testid="harness-tabs">
				{#snippet panel(id: string)}
					<div class="grid grid-cols-1 gap-3">
						{#each list.find((g) => g.id === id)?.fields ?? [] as f (f.key)}
							{@render field(h, f)}
						{/each}
					</div>
				{/snippet}
			</Tabs>
		{/if}
		<div class="flex flex-wrap items-center gap-2">
			<button
				class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
				disabled={!saving.ok || busy || !dirty}
				data-testid="harness-save"
				onclick={save}>Save</button
			>
			<button
				class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
				disabled={!saving.ok || busy}
				data-testid="harness-reset"
				onclick={() => act(resetChange(h.name, everywhere), `reset ${h.name}`, true)}
				>Back to the defaults</button
			>
		</div>
		{@render reasons(reasonsOf(unplaced), 'harness-refused')}
		{@render saidLine()}
	</div>
{/snippet}

{#snippet adder()}
	<div class="rounded border border-line p-3 text-xs" data-testid="harness-add">
		<h4 class="mb-2 font-medium">Add a harness</h4>
		<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
			<div>
				<label class="mb-1 block text-muted" for="{uid}-add-name">name</label>
				<input
					id="{uid}-add-name"
					class={inputClass(addWhy('name').length > 0, false)}
					bind:value={addName}
					placeholder="Claude Code (fast)"
					data-testid="harness-add-name"
				/>
				{@render reasons(addWhy('name'), 'harness-add-refused-name')}
			</div>
			<div>
				<label class="mb-1 block text-muted" for="{uid}-add-type">type: the adapter it runs</label>
				<select
					id="{uid}-add-type"
					class={inputClass(addWhy('type').length > 0)}
					bind:value={addType}
					data-testid="harness-add-type"
				>
					{#each HARNESS_TYPES as t (t)}
						<option value={t}>{t}</option>
					{/each}
				</select>
				{@render reasons(addWhy('type'), 'harness-add-refused-type')}
			</div>
		</div>
		{@render reasons(addWhy(''), 'harness-add-refused')}
		<div class="mt-2 flex gap-2">
			<button
				class="rounded border border-line-strong px-2 py-1 disabled:opacity-50"
				disabled={busy || !own.ok}
				data-testid="harness-add-yes"
				onclick={add}>Add</button
			>
			<button
				class="rounded border border-line-strong px-2 py-1"
				data-testid="harness-add-no"
				onclick={() => (adding = false)}>Cancel</button
			>
		</div>
	</div>
{/snippet}

<div class="space-y-3 text-sm" data-testid="harnesses">
	<h3 class="font-medium">Harnesses of this project</h3>
	{#if !own.ok}
		{@render gateLine(own)}
	{:else if !saving.ok}
		{@render gateLine(saving)}
	{/if}

	{#if !harnesses.length}
		<p class="text-xs text-muted" data-testid="harnesses-none">
			flai on the host lists no harnesses for this project: it is older than this dashboard.
		</p>
	{:else}
		<div class="flex min-w-0 flex-col gap-4 md:flex-row md:items-start md:gap-6">
			<nav
				class="min-w-0 md:sticky md:top-4 md:w-60 md:shrink-0"
				aria-label="Harnesses"
				data-testid="harness-rail"
			>
				<ul class="flex gap-1 overflow-x-auto md:flex-col md:overflow-visible">
					{#each tiles as t (t.name)}
						<li class="flex shrink-0 items-center gap-1">
							<button
								bind:this={tileEls[t.name]}
								type="button"
								class={tileClass(t.name === selected)}
								aria-current={t.name === selected ? 'true' : undefined}
								data-testid="harness-tile"
								data-harness={t.name}
								onclick={() => choose(t.name)}
								oncontextmenu={(e) => contextMenu(e, t.name)}
								onpointerdown={(e) => {
									const el = e.currentTarget;
									if (own.ok) press.down(e, () => openMenu(t.name, below(el)));
								}}
								onpointermove={(e) => press.move(e)}
								onpointerup={() => press.up()}
								onpointercancel={() => press.up()}
								onclickcapture={(e) => press.click(e)}
							>
								<span class="min-w-0 truncate">{t.name}</span>
								<span class="text-xs font-normal text-muted" data-testid="harness-tile-state"
									>{t.enabled ? 'on' : 'off'}</span
								>
								<span
									class="ml-auto rounded-full bg-surface px-1.5 text-xs font-normal text-muted"
									title={t.tooltip}
									data-testid="harness-tile-count">{t.count}</span
								>
								<span class="sr-only">{t.tooltip}</span>
							</button>
							{#if own.ok}
								<button
									type="button"
									class="rounded border border-line-strong bg-surface px-1.5 text-xs leading-4 text-ink hover:bg-raised"
									aria-label="Actions for {t.name}"
									aria-haspopup="menu"
									aria-expanded={menu?.name === t.name}
									title="Actions"
									data-testid="harness-menu-button"
									data-harness={t.name}
									onclick={(e) => openMenu(t.name, below(e.currentTarget))}>⋯</button
								>
							{/if}
						</li>
					{/each}
				</ul>
				<button
					class="mt-2 rounded border border-line-strong px-3 py-1 text-xs disabled:opacity-50"
					disabled={!own.ok || busy}
					data-testid="harness-add-open"
					onclick={openAdd}>Add harness</button
				>
			</nav>

			<div class="min-w-0 flex-1 space-y-3">
				{#if adding}
					{@render adder()}
				{/if}
				{#if current}
					{@render pane(current, groups)}
				{:else}
					{@render saidLine()}
				{/if}
			</div>
		</div>
	{/if}

	{#if menu}
		<Menu
			x={menu.x}
			y={menu.y}
			label="{menu.name} actions"
			testid="harness-menu"
			groups={menuGroups(menu.name)}
			onpick={pick}
			onclose={closeMenu}
		/>
	{/if}
</div>
