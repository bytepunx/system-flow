<script module lang="ts">
	import type { BlockKind, LineClass, UpgradeBlock, UpgradeFile, UpgradeLine } from '$lib/upgrade';
	import { blockClass } from '$lib/upgrade';

	type LineRow = { kind: 'line'; key: string; line: UpgradeLine };
	type BlockRow = { kind: 'block'; key: string; block: UpgradeBlock; disk: UpgradeLine[] };
	type Row = LineRow | BlockRow;
	type Shown = { number?: number; text: string; moved?: boolean };
	type Side = { label: string; lines: Shown[] };

	const BLOCK_KINDS: readonly string[] = ['conflict', 'project-dropped', 'template-dropped'];

	// The side of a block whose lines the file on disk stands for: the template's that stay on disk
	// in a conflict or that the merge dropped, or the project's that the merge dropped.
	function diskSide(b: UpgradeBlock): string[] {
		return b.kind === 'project-dropped' ? b.project : b.template;
	}

	// Whether the lines of want stand together, in order, among got, trailing whitespace set aside.
	function holds(got: readonly string[], want: readonly string[]): boolean {
		if (!want.length || want.length > got.length) return false;
		const g = got.map((t) => t.trimEnd());
		const w = want.map((t) => t.trimEnd());
		for (let i = 0; i + w.length <= g.length; i++) {
			if (w.every((t, k) => g[i + k] === t)) return true;
		}
		return false;
	}

	// A block's row, with the run of lines on disk that holds it, if any.
	function blockRow(b: UpgradeBlock, disk: UpgradeLine[]): BlockRow {
		return { kind: 'block', key: `b${b.id}`, block: b, disk };
	}

	// The rows the file view shows, in order. flai classes the file on disk now and places each
	// line the merge dropped where it was dropped, each run of a block's lines tagged with the
	// block's number in that reading; the blocks with their decisions are those of the file as flai
	// upgrade start left it, whose numbers never change. So each run of a block's lines on disk is
	// shown as the start block whose lines it holds, in that block's class; a start block no run
	// holds, one settled by a rewrite or whose lines are not on disk, stands after its line; and a
	// run no start block matches is shown line by line in its own class.
	function rows(file: Pick<UpgradeFile, 'lines' | 'blocks'>): Row[] {
		const used: number[] = [];
		const out: Row[] = [];
		const lines = file.lines;
		let i = 0;
		while (i < lines.length) {
			const l = lines[i];
			if (l.block === undefined || !BLOCK_KINDS.includes(l.class)) {
				out.push({ kind: 'line', key: `l${i}`, line: l });
				i++;
				continue;
			}
			let j = i;
			while (j < lines.length && lines[j].block === l.block && lines[j].class === l.class) j++;
			const run = lines.slice(i, j);
			const texts = run.map((r) => r.text);
			const fits = (s: UpgradeBlock) => s.kind === l.class && holds(texts, diskSide(s));
			const b = file.blocks.find((s) => !used.includes(s.id) && fits(s));
			if (b) {
				used.push(b.id);
				out.push(blockRow(b, run));
			} else {
				run.forEach((r, k) => out.push({ kind: 'line', key: `l${i + k}`, line: r }));
			}
			i = j;
		}
		const left = file.blocks.filter((b) => !used.includes(b.id));
		left.sort((a, b) => a.after - b.after || a.id - b.id);
		const placed: Row[] = [];
		let k = 0;
		for (const r of out) {
			const n = r.kind === 'line' ? r.line.number : r.disk.find((d) => d.number)?.number;
			for (; n !== undefined && k < left.length && left[k].after < n; k++) {
				placed.push(blockRow(left[k], []));
			}
			placed.push(r);
		}
		for (; k < left.length; k++) placed.push(blockRow(left[k], []));
		return placed;
	}

	// What a block shows, in reading order: the lines the merge dropped, or a conflict's template
	// lines with the project's under them; the lines on disk when a run there holds the block.
	function sides(b: UpgradeBlock, disk: UpgradeLine[]): Side[] {
		const plain = (ts: string[]): Shown[] => ts.map((text) => ({ text }));
		const held = (ts: string[]) => (disk.length ? disk : plain(ts));
		if (b.kind === 'project-dropped') {
			return [{ label: "The project's, dropped", lines: held(b.project) }];
		}
		if (b.kind === 'template-dropped') {
			return [{ label: "The new template's, dropped", lines: held(b.template) }];
		}
		const template = disk.length ? "The new template's, on disk" : "The new template's";
		return [
			{ label: template, lines: held(b.template) },
			{ label: "The project's, not on disk", lines: plain(b.project) }
		];
	}

	const KIND_TITLE: Record<BlockKind, string> = {
		conflict: 'Conflict: both sides changed this section',
		'project-dropped': "The project's lines the merge dropped",
		'template-dropped': "The new template's lines the merge dropped"
	};

	const DECISION_TITLE: Record<UpgradeBlock['decision'], string> = {
		open: 'Open',
		merged: 'Merged',
		restored: 'Restored',
		erased: 'Erasure approved'
	};

	// A block's decision in words, with who made it.
	function decided(b: UpgradeBlock): string {
		return b.by ? `${DECISION_TITLE[b.decision]} by ${b.by}` : DECISION_TITLE[b.decision];
	}

	// A block's accessible name: its number, its kind, and its decision.
	function blockName(b: UpgradeBlock): string {
		return `Block ${b.id}: ${KIND_TITLE[b.kind]}, ${DECISION_TITLE[b.decision].toLowerCase()}`;
	}

	// How many recorded decisions match no block, in words.
	function staleText(n: number): string {
		return n === 1
			? '1 recorded decision no longer matches a block of the file, and stands for none.'
			: `${n} recorded decisions no longer match a block of the file, and stand for none.`;
	}

	const MOVED =
		'Moved: the project holds this template line at another place; it is shown where the new template has it';
</script>

<script lang="ts">
	// The Template upgrade page's file view (S-1020, ADR-0398 §2, §3): the file in view with its
	// path and approval, a legend of the six classes of line, and each line with its number, its
	// class's icon named by the class's label, so colour is never the only signal, and its text in
	// the class's colour. Each block stands at its place in its class, gold once decided: the lines
	// the merge dropped, or a conflict's template lines on disk with the project's under them. The
	// block actions are S-1022's: blockActions renders them in each block, and actions renders the
	// page's controls for the file, such as Accept, in its header.
	import type { Snippet } from 'svelte';
	import type { LucideIcon } from '@lucide/svelte';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import CircleDashedIcon from '@lucide/svelte/icons/circle-dashed';
	import { CLASS_LOOK, LINE_CLASSES, type FileApproval } from '$lib/upgrade';

	let {
		file,
		actions,
		blockActions
	}: {
		/** The file in view, as upgrade.file answers it. */
		file: UpgradeFile;
		/** The page's controls for the file, shown in its header. */
		actions?: Snippet;
		/** A block's controls, shown at the foot of each block. */
		blockActions?: Snippet<[UpgradeBlock]>;
	} = $props();

	const shown = $derived(rows(file));

	const STATUS: Record<FileApproval, { icon: LucideIcon; label: string; text: string }> = {
		pending: { icon: CircleDashedIcon, label: 'Pending', text: 'text-warn' },
		approved: { icon: CircleCheckIcon, label: 'Approved', text: 'text-good' }
	};
	const status = $derived(STATUS[file.status]);
	const approval = $derived(
		file.status === 'approved' && file.approved_by
			? `Approved by ${file.approved_by}${file.approved_at ? ` at ${file.approved_at}` : ''}`
			: status.label
	);
</script>

<article class="flex flex-col gap-2 text-sm" data-testid="upgrade-file" data-path={file.path}>
	<header class="flex flex-wrap items-center gap-x-3 gap-y-1">
		<h2 class="min-w-0 font-mono font-medium break-all text-ink" data-testid="upgrade-file-path">
			{file.path}
		</h2>
		<p
			class="flex items-center gap-1 text-xs text-ink-soft"
			data-testid="upgrade-file-status"
			data-status={file.status}
		>
			<status.icon class="size-3.5 shrink-0 {status.text}" aria-hidden="true" />
			{approval}
		</p>
		{#if actions}
			<div class="ml-auto flex items-center gap-2" data-testid="upgrade-file-actions">
				{@render actions()}
			</div>
		{/if}
	</header>

	<ul class="flex flex-wrap gap-x-3 gap-y-1 text-xs text-ink-soft" data-testid="upgrade-legend">
		{#each LINE_CLASSES as c (c)}
			{@const look = CLASS_LOOK[c]}
			<li class="flex items-center gap-1" data-legend={c}>
				<div class="size-2.5 shrink-0 rounded-sm {look.bg}" aria-hidden="true" data-swatch></div>
				<look.icon class="size-3.5 shrink-0 {look.text}" aria-hidden="true" />
				{look.label}
			</li>
		{/each}
	</ul>

	{#if file.stale.length}
		<p class="text-xs text-muted" data-testid="upgrade-file-stale">
			{staleText(file.stale.length)}
		</p>
	{/if}

	{#if shown.length}
		<div
			class="overflow-x-auto rounded border border-line bg-surface p-1 font-mono text-xs leading-snug"
			data-testid="upgrade-file-lines"
		>
			<!-- as wide as the longest line, so a block's edge goes round the whole of it -->
			<div class="w-max min-w-full">
				{#each shown as r (r.key)}
					{#if r.kind === 'line'}
						{@render line(r.line, r.line.class)}
					{:else}
						{@render block(r.block, r.disk)}
					{/if}
				{/each}
			</div>
		</div>
	{:else}
		<p class="text-xs text-muted" data-testid="upgrade-file-empty">
			The file has no lines on disk.
		</p>
	{/if}
</article>

{#snippet icon(cls: LineClass)}
	{@const look = CLASS_LOOK[cls]}
	<div
		class="flex w-5 shrink-0 items-center justify-center {look.text}"
		role="img"
		aria-label={look.label}
		title={look.label}
		data-icon={cls}
	>
		<look.icon class="size-3.5" aria-hidden="true" />
	</div>
{/snippet}

{#snippet line(l: Shown, cls: LineClass)}
	{@const look = CLASS_LOOK[cls]}
	<div class="flex border-l-2 {look.border}" data-line-class={cls} data-number={l.number}>
		<div class="w-10 shrink-0 pr-2 text-right text-muted select-none" data-gutter>
			{l.number ?? ''}
		</div>
		{@render icon(cls)}
		<div class="pr-2 whitespace-pre {look.text}" data-text>{l.text || ' '}</div>
		{#if l.moved}
			<div class="shrink-0 pr-2 font-sans text-muted" title={MOVED} data-moved>moved</div>
		{/if}
	</div>
{/snippet}

{#snippet block(b: UpgradeBlock, disk: UpgradeLine[])}
	{@const cls = blockClass(b)}
	{@const look = CLASS_LOOK[cls]}
	<div
		class="my-1 rounded-sm border bg-raised {look.border}"
		role="group"
		aria-label={blockName(b)}
		data-block={b.id}
		data-block-kind={b.kind}
		data-block-class={cls}
		data-decision={b.decision}
	>
		<div class="flex flex-wrap items-center gap-x-2 pr-2 font-sans {look.text}" data-block-head>
			{@render icon(cls)}
			<div class="font-medium">Block {b.id}</div>
			<div>{KIND_TITLE[b.kind]}</div>
			<div class="text-ink-soft" data-decision-label>{decided(b)}</div>
		</div>
		{#if b.note}
			<p class="px-2 pb-0.5 font-sans whitespace-pre-wrap text-ink-soft" data-block-note>
				{b.note}
			</p>
		{/if}
		{#each sides(b, disk) as side (side.label)}
			<p class="px-2 pt-0.5 font-sans text-muted" data-side={side.label}>{side.label}</p>
			{#each side.lines as l, n (n)}
				{@render line(l, cls)}
			{:else}
				<p class="px-2 font-sans text-muted">No lines.</p>
			{/each}
		{/each}
		{#if blockActions}
			<div class="px-2 py-1 font-sans" data-block-actions>{@render blockActions(b)}</div>
		{/if}
	</div>
{/snippet}
