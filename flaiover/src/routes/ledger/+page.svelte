<script lang="ts" module>
	import { LEDGER_LISTS, type Ledger, type LedgerLine, type LedgerList } from '$lib/ledger';

	/** A line of a list as the page keeps it. */
	type Row = {
		/** Names the line in the address. */
		id: string;
		line: LedgerLine;
		/** The ledger has the line no more, and the operator is not done with it. */
		left?: boolean;
	};
	type Rows = Record<LedgerList, Row[]>;

	/** The search parameters that keep the open lines, one each, and the switch. */
	const OPEN = 'open';
	const UNBACKED = 'unbacked';
	/** Ends the ID of an act's line, whose key the line of the decision that left it has too. */
	const ACT = '!act';

	const NO_ROWS: Rows = { needs_you: [], decided: [], done: [] };
	const allOf = (rows: Rows): Row[] => LEDGER_LISTS.flatMap((list) => rows[list]);

	function rowsOf(ledger: Ledger): Rows {
		const row = (line: LedgerLine): Row => ({
			id: line.kind === 'act' ? line.key + ACT : line.key,
			line
		});
		return {
			needs_you: ledger.needs_you.map(row),
			decided: ledger.decided.map(row),
			done: ledger.done.map(row)
		};
	}

	/**
	 * The row that takes the place of one that left: for an act, the decision that left it; for a
	 * thread that awaited an answer, the decision made on it since.
	 */
	function successor({ id, line }: Row, now: Row[]): string | undefined {
		if (line.kind === 'act') return now.find((r) => r.id === line.key)?.id;
		if (line.kind !== 'thread') return undefined;
		return now.find((r) => r.id !== id && r.line.thread === line.thread && decidedSince(r, line))
			?.id;
	}
	const decidedSince = ({ line }: Row, asked: LedgerLine) =>
		line.kind !== 'preference' && !!line.decision && line.decision >= asked.when;

	/**
	 * now, with each row of before that it lacks and that kept picks. Such a row stays in its list,
	 * after the nearest row above it that is still there, so that its card is not mounted anew.
	 */
	function withKept(before: Rows, now: Rows, kept: (id: string) => boolean): Rows {
		const listed = allOf(now).map((r) => r.id);
		const merged = (list: LedgerList) => {
			const rows = [...now[list]];
			before[list].forEach((row, i) => {
				if (listed.includes(row.id) || !kept(row.id)) return;
				const above = before[list].slice(0, i).map((r) => r.id);
				const at = rows.findLastIndex((r) => above.includes(r.id));
				rows.splice(at + 1, 0, { ...row, left: true });
			});
			return rows;
		};
		return { needs_you: merged('needs_you'), decided: merged('decided'), done: merged('done') };
	}

	/**
	 * The project the page was last shown for, and its address. A project picked in the switcher mounts
	 * the page anew without a navigation, and the address then still has the former project's open lines.
	 */
	let last: { project: string; href: string } | null = null;
</script>

<script lang="ts">
	// /ledger (S-1141, ADR-0433 § 10): the decision ledger, which the operator reads in place of the
	// threads. Three lists, each line a button that opens its card in place, LedgerCard or, for a
	// preference the delegate inferred, LedgerPreference. The open lines are in the address, each
	// opening and closing a history entry, so that a reload, the back button, or a link shows the same.
	// The ledger is read on load, on changes to what it is worked out from, when a run of the delegate
	// starts or ends, after an overrule or a strike, and every five minutes. Reading again keeps the
	// page still: an open line that moves to another list stays open there, and one that left the
	// ledger while its card holds typed text, a request under way, or an outcome stays until the
	// operator is done with it. The layout mounts the page anew for each project.
	import { onMount, tick, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import { api } from '$lib/api';
	import { affects } from '$lib/changes';
	import HostActionNotice from '$lib/components/HostActionNotice.svelte';
	import LedgerCard from '$lib/components/LedgerCard.svelte';
	import LedgerPreference from '$lib/components/LedgerPreference.svelte';
	import LogText from '$lib/components/LogText.svelte';
	import UpgradeNotice from '$lib/components/UpgradeNotice.svelte';
	import { debounced, listen } from '$lib/events';
	import { needOf, type FlaiNeed } from '$lib/flaineed';
	import { isUnbacked, LIST_TITLES, readLedger, unbackedCount } from '$lib/ledger';
	import { LEDGER_EVERY_MS, ledgerState } from '$lib/ledger.svelte';
	import { localTime, localTimes } from '$lib/localtime';
	import { projectState } from '$lib/project.svelte';
	import { refusalOf } from '$lib/refusal';
	import { holdReload } from '$lib/reloadhold';

	const uid = $props.id();
	const CANNOT: FlaiNeed = { what: 'show the decision ledger' };
	const EMPTY: Record<LedgerList, string> = {
		needs_you: 'Nothing needs you.',
		decided: 'The delegate has decided nothing on work that is still open.',
		done: 'No decision was finished or overruled in the last 30 days.'
	};

	const project = projectState.current;
	/** The address left from the former project, whose open lines are not this one's. */
	const leftover =
		last && project && last.project !== project && last.href === page.url.href ? last.href : null;

	let ledger = $state.raw<Ledger | null>(null);
	let rows = $state.raw<Rows>(NO_ROWS);
	let error = $state('');
	let tooOld = $state<FlaiNeed | null>(null);
	/** Whether the dashboard can write; null until it is known. */
	let writable = $state<boolean | null>(null);

	let open = $state.raw<string[]>([]);
	let only = $state(false);
	/** The lines whose card holds typed text or a request under way, also once the card is closed. */
	const held = $state<Record<string, boolean>>({});
	/** The open lines whose card says what an overrule or a strike did. */
	const outcomes = $state<Record<string, boolean>>({});
	/** What a line that left became, by its ID. */
	const moved: Record<string, string> = {};

	const lines = $derived(ledger ? LEDGER_LISTS.flatMap((list) => ledger![list]) : []);
	const engaged = (id: string) => !!held[id] || !!outcomes[id];
	const listed = (id: string) => allOf(rows).some((r) => r.id === id);

	/** The rows with what the operator has open there, whatever the switch says. */
	const visible = (list: LedgerList) =>
		rows[list].filter(
			(r) => !only || isUnbacked(r.line) || r.left || (open.includes(r.id) && engaged(r.id))
		);

	/** ids as the lists name them now, for a line that moved since the address was written. */
	function current(ids: string[]): string[] {
		const now = ids.map((id) => {
			let at = id;
			while (!listed(at) && moved[at]) at = moved[at];
			const decision = at.endsWith(ACT) ? at.slice(0, -ACT.length) : '';
			return !listed(at) && decision && listed(decision) ? decision : at;
		});
		return now.filter((id, i) => now.indexOf(id) === i);
	}

	/** Opens the lines ids names and closes every other, whose outcome the operator has then seen. */
	function show(ids: string[]) {
		const closed = open.filter((id) => !ids.includes(id));
		open = ids;
		for (const id of closed) delete outcomes[id];
		if (allOf(rows).some((r) => r.left && closed.includes(r.id) && !held[r.id])) {
			const stays = (r: Row) => !r.left || !closed.includes(r.id) || held[r.id];
			rows = {
				needs_you: rows.needs_you.filter(stays),
				decided: rows.decided.filter(stays),
				done: rows.done.filter(stays)
			};
		}
	}

	// The address. Each write is a navigation of its own and waits for the one before it, which it
	// would cut short, so that each line opened has its history entry.
	let writing = 0;
	let writes = Promise.resolve();
	let gone = false;

	function write(replaceState: boolean) {
		const [ids, unbacked] = [open, only];
		const go = async () => {
			if (gone) return;
			const url = new URL(location.href);
			url.searchParams.delete(OPEN);
			for (const id of ids) url.searchParams.append(OPEN, id);
			if (unbacked) url.searchParams.set(UNBACKED, '1');
			else url.searchParams.delete(UNBACKED);
			if (project) url.searchParams.set('project', project);
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- the address already shown, with only its search changed
			await goto(url.pathname + url.search + url.hash, {
				replaceState,
				keepFocus: true,
				noScroll: true
			});
		};
		writing++;
		writes = writes.then(go, go).finally(() => {
			// the back button may have been used meanwhile
			if (!--writing && !gone) follow(page.url);
		});
	}

	function follow(url: URL) {
		const named = url.searchParams.get('project');
		// going back past a switch of project, which the layout follows with another page
		if (named && project && named !== project && url.href !== leftover) return;
		show(url.href === leftover ? [] : current(url.searchParams.getAll(OPEN)));
		only = url.searchParams.get(UNBACKED) === '1';
	}

	$effect(() => {
		const url = page.url;
		untrack(() => {
			const named = url.searchParams.get('project');
			if (project && (!named || named === project)) last = { project, href: url.href };
			if (!writing) follow(url);
		});
	});

	function toggle(id: string) {
		const ids = open.filter((x) => x !== id && listed(x));
		show(open.includes(id) ? ids : [...ids, id]);
		write(false);
	}

	function edited(id: string, holds: boolean) {
		if (holds) held[id] = true;
		else delete held[id];
	}

	/** An overrule or a strike went through: what the card says of it is kept while it is open. */
	function changed(id: string) {
		if (open.includes(id)) outcomes[id] = true;
		else delete held[id];
		return read();
	}

	/** Takes a ledger read, keeping what the operator has open and has not finished. */
	async function take(next: Ledger) {
		const now = rowsOf(next);
		const all = allOf(now);
		for (const row of allOf(rows)) {
			if (all.some((r) => r.id === row.id)) continue;
			const to = successor(row, all);
			if (!to) continue;
			moved[row.id] = to;
			for (const flags of [held, outcomes]) {
				if (flags[row.id]) flags[to] = true;
				delete flags[row.id];
			}
		}
		const focus = focused();
		ledger = next;
		rows = withKept(rows, now, engaged);
		const ids = current(open);
		if (ids.join() !== open.join()) {
			open = ids;
			write(true);
		}
		await tick();
		refocus(focus);
	}

	// A card that moves to another list is drawn there anew, without the focus it had.
	type Focus = { id: string; field?: string };
	let root = $state<HTMLElement>();
	function focused(): Focus | null {
		const at = document.activeElement;
		const row = at instanceof HTMLElement ? at.closest<HTMLElement>('[data-row]') : null;
		return at instanceof HTMLElement && row && root?.contains(row)
			? { id: row.dataset.row!, field: at.dataset.testid }
			: null;
	}
	function refocus(was: Focus | null) {
		if (!was || (document.activeElement && document.activeElement !== document.body)) return;
		const [id] = current([was.id]);
		const row = [...(root?.querySelectorAll<HTMLElement>('[data-row]') ?? [])].find(
			(r) => r.dataset.row === id
		);
		const field = was.field && row?.querySelector<HTMLElement>(`[data-testid="${was.field}"]`);
		(field || row?.querySelector('button'))?.focus();
	}

	// Reads that overlap answer in any order: one asked before the last one taken is dropped.
	let asked = 0;
	let taken = 0;
	async function read(): Promise<void> {
		const n = ++asked;
		if (writable === null) void readWritable();
		let next: Ledger | null = null;
		let why = '';
		let need: FlaiNeed | null = null;
		try {
			const r = await api('/api/ledger');
			const body: unknown = await r.json().catch(() => null);
			if (r.ok) next = readLedger(body);
			else if (r.status === 501) need = needOf(body) ?? CANNOT;
			else why = refusalOf(body).message || r.statusText || `HTTP ${r.status}`;
		} catch (e) {
			why = e instanceof Error ? e.message : String(e);
		}
		if (gone || n < taken) return;
		taken = n;
		error = localTimes(why);
		tooOld = need;
		if (next) await take(next);
	}

	async function readWritable() {
		try {
			const r = await api('/api/board');
			if (r.ok) writable = (await r.json()).writable === true;
		} catch {
			// asked again with the next read; until then nothing can be written here
		}
	}

	onMount(() => {
		if (leftover && page.url.searchParams.has(OPEN)) write(true);
		void read();
		const later = debounced(() => void read());
		const stops = [
			listen({
				// '' is any agent: the events were away and are back
				agent: (who) => {
					if (who === 'delegate' || who === '') later();
				},
				change: (path, kind) => {
					if (affects([{ path, kind }], 'thread', 'item', 'document')) later();
				}
			}),
			later.stop,
			holdReload(() => open.some(engaged))
		];
		const timer = setInterval(() => void read(), LEDGER_EVERY_MS);
		return () => {
			gone = true;
			clearInterval(timer);
			for (const stop of stops) stop();
		};
	});

	const sentence = (words: string) => words.charAt(0).toUpperCase() + words.slice(1);
	const verdict = (line: LedgerLine) =>
		line.why
			? sentence(localTimes(line.why.words))
			: line.verdict || 'What was decided could not be read.';
	const classes = (line: LedgerLine) =>
		line.classes.length
			? `Class: ${line.classes.map((c) => c.replaceAll('_', ' ')).join(', ')}`
			: 'No class named';
	const TAG = 'rounded border px-1.5 text-xs';
</script>

<svelte:head><title>Ledger · flaiover</title></svelte:head>

{#snippet card({ id, line }: Row)}
	{@const props = {
		line,
		writable: writable === true,
		onchanged: () => changed(id),
		onediting: (holds: boolean) => edited(id, holds)
	}}
	{#if line.kind === 'preference'}
		<LedgerPreference {...props} />
	{:else}
		<LedgerCard {...props} />
	{/if}
{/snippet}

{#snippet lineOf(list: LedgerList, row: Row)}
	{@const { id, line } = row}
	{@const isOpen = open.includes(id)}
	{@const at = `${uid}-${list}-${id}`}
	<li data-row={id} data-kind={line.kind}>
		<button
			type="button"
			id="{at}-line"
			class="flex w-full min-w-0 cursor-pointer items-start gap-2 px-3 py-2 text-left text-sm hover:bg-raised"
			aria-expanded={isOpen}
			aria-controls="{at}-card"
			data-testid="ledger-line"
			data-line={id}
			onclick={() => toggle(id)}
		>
			<ChevronRightIcon
				class="mt-0.5 size-4 shrink-0 text-muted {isOpen ? 'rotate-90' : ''}"
				aria-hidden="true"
			/>
			<span class="flex min-w-0 flex-1 flex-wrap items-baseline gap-x-3 gap-y-1 wrap-anywhere">
				<span class="w-full font-medium" data-field="verdict">{verdict(line)}</span>
				<span class="min-w-0" data-field="about">{line.about}</span>
				{#if line.kind === 'preference'}
					<span class="{TAG} border-info text-info" data-field="inferred">Inferred preference</span>
				{:else}
					<span class="text-xs text-muted" data-field="class">{classes(line)}</span>
				{/if}
				<span class="font-mono text-xs text-muted" data-field="when"
					>{line.when ? localTime(line.when) : 'Time not known'}</span
				>
				{#if line.overrule}
					<span class="{TAG} border-line-strong" data-field="overruled">Overruled</span>
				{/if}
				{#if isUnbacked(line)}
					<span class="{TAG} border-warn bg-warn-soft text-warn" data-testid="ledger-mark"
						>{sentence(line.marks.map((m) => m.words).join(', '))}</span
					>
				{/if}
				{#if row.left}
					<span class="{TAG} border-line-strong text-muted" data-field="left"
						>No longer in the ledger</span
					>
				{/if}
			</span>
		</button>
		<div
			id="{at}-card"
			role="region"
			aria-labelledby="{at}-line"
			class={isOpen ? 'border-t border-line px-3 py-3' : ''}
			hidden={!isOpen}
			data-testid="ledger-region"
		>
			{#if isOpen}
				{#if row.left}
					<p class="mb-3 text-sm text-warn" role="status" data-testid="ledger-left">
						This line is no longer in the ledger. It stays here until you
						{held[id] ? 'are done with what it holds' : 'close it'}.
					</p>
				{/if}
				{@render card(row)}
			{/if}
		</div>
	</li>
{/snippet}

<div class="space-y-4" data-testid="ledger" bind:this={root}>
	<div>
		<h1 class="text-2xl font-semibold">Ledger</h1>
		<p class="mt-1 text-sm text-muted">
			What needs you, and what the delegate decided for you. Open a line to read it in full or to
			overrule it.
		</p>
	</div>

	{#if tooOld}
		<div data-testid="ledger-too-old"><UpgradeNotice need={tooOld} /></div>
	{/if}
	{#if error}
		<div
			class="flex flex-wrap items-center gap-x-3 gap-y-2 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
			role="alert"
			data-testid="ledger-error"
		>
			<p class="min-w-0 wrap-anywhere">
				<LogText text="Could not read the ledger{ledger ? ' again' : ''}: {error}" />
				{#if ledger}
					The lists below{ledger.at ? `, read on ${localTime(ledger.at)},` : ''} may be old.
				{/if}
			</p>
			<button
				type="button"
				class="rounded border border-line-strong bg-surface px-2 py-1 text-xs text-ink"
				onclick={() => void read()}
				data-testid="ledger-read-again">Read again</button
			>
		</div>
	{/if}

	{#if ledger}
		{#if ledger.delegate === 'off'}
			<div
				class="rounded border border-line bg-surface p-3"
				role="status"
				data-testid="ledger-delegate-off"
			>
				<HostActionNotice
					action="delegate"
					what="While it is off, all that awaits you is under Needs you. What the delegate decided before stays in the other two lists."
					onturnedon={() => {
						void read();
						void ledgerState.refresh();
					}}
				/>
			</div>
		{:else if ledger.delegate === 'unknown'}
			<p
				class="rounded border border-warn bg-warn-soft p-3 text-sm"
				role="status"
				data-testid="ledger-delegate-unknown"
			>
				flai cannot tell whether the delegate is on. What awaits you is listed all the same.
			</p>
		{/if}
		{#if ledger.problems.length}
			<div
				class="rounded border border-warn bg-warn-soft p-3 text-sm"
				role="status"
				data-testid="ledger-problems"
			>
				<p>flai could not read everything, so the lists may lack a line:</p>
				<ul class="mt-1 list-disc pl-5">
					{#each ledger.problems as p, i (i)}
						<li class="wrap-anywhere"><LogText text={localTimes(p)} /></li>
					{/each}
				</ul>
			</div>
		{/if}

		<label class="flex items-start gap-2 text-sm">
			<input
				type="checkbox"
				role="switch"
				class="mt-1"
				checked={only}
				onchange={(e) => {
					only = e.currentTarget.checked;
					write(true);
				}}
				data-testid="ledger-unbacked"
			/>
			<span>Show only lines with no source or preference behind them ({unbackedCount(lines)})</span>
		</label>

		{#each LEDGER_LISTS as list (list)}
			{@const total = ledger[list].length}
			{@const shown = visible(list)}
			{@const count = only ? unbackedCount(ledger[list]) : total}
			<section aria-labelledby="{uid}-{list}" data-testid="ledger-list-{list}">
				<h2 id="{uid}-{list}" class="font-semibold">
					{LIST_TITLES[list]}
					<span class="text-sm font-normal text-muted" data-testid="ledger-count"
						>{only ? `${count} of ${total}` : count}</span
					>
				</h2>
				{#if list === 'needs_you' && ledger.to_take}
					<p class="mt-1 text-sm text-muted" data-testid="ledger-to-take">
						The delegate is still to take {ledger.to_take}
						{ledger.to_take === 1 ? 'thread' : 'threads'}.
					</p>
				{/if}
				{#if !count}
					<p class="mt-1 text-sm text-muted" data-testid="ledger-empty">
						{total ? 'No line here is marked.' : EMPTY[list]}
					</p>
				{/if}
				{#if shown.length}
					<ul class="mt-2 divide-y divide-line rounded border border-line bg-surface">
						{#each shown as row (row.id)}
							{@render lineOf(list, row)}
						{/each}
					</ul>
				{/if}
			</section>
		{/each}
	{:else if !error && !tooOld}
		<p class="text-sm text-muted">Loading…</p>
	{/if}
</div>
