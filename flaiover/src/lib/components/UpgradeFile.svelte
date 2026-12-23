<script module lang="ts">
	import type {
		BlockAction,
		LineClass,
		MergeSides,
		UpgradeBlock as Block,
		UpgradeFile,
		UpgradeLine
	} from '$lib/upgrade';
	import { blockClass } from '$lib/upgrade';

	type LineRow = { kind: 'line'; key: string; line: UpgradeLine };
	type BlockRow = { kind: 'block'; key: string; block: Block; disk: UpgradeLine[] };
	type Row = LineRow | BlockRow;
	type Shown = { number?: number; text: string; moved?: boolean };
	// A line as drawn: in its own class, or in its block's while a matched run holds it.
	type Drawn = { key: string; line: Shown; cls: LineClass; block?: number };
	// What the view draws, in order: a run of lines that scrolls across, or a block's own box.
	type LinesGroup = { kind: 'lines'; key: string; lines: Drawn[] };
	type BlockGroup = { kind: 'block'; key: string; block: Block };
	type Group = LinesGroup | BlockGroup;

	const BLOCK_KINDS: readonly string[] = ['conflict', 'project-dropped', 'template-dropped'];

	// The side of a block whose lines the file on disk stands for: the template's that stay on disk
	// in a conflict or that the merge dropped, or the project's that the merge dropped.
	function diskSide(b: Block): string[] {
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
	function blockRow(b: Block, disk: UpgradeLine[]): BlockRow {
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
			const fits = (s: Block) => s.kind === l.class && holds(texts, diskSide(s));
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

	// The rows as drawn: each run of lines together, a block's matched run among them in the
	// block's class, its kind's while open and gold once settled, and the block's own box beneath
	// the run that holds it, or at its place when no run does.
	function groups(rs: Row[]): Group[] {
		const out: Group[] = [];
		let run: Drawn[] = [];
		let after = 'top';
		const flush = () => {
			if (run.length) out.push({ kind: 'lines', key: `lines-${after}`, lines: run });
			run = [];
		};
		for (const r of rs) {
			if (r.kind === 'line') {
				run.push({ key: r.key, line: r.line, cls: r.line.class });
				continue;
			}
			const cls = blockClass(r.block);
			const block = r.block.id;
			r.disk.forEach((l, k) => run.push({ key: `${r.key}-${k}`, line: l, cls, block }));
			flush();
			out.push({ kind: 'block', key: r.key, block: r.block });
			after = r.key;
		}
		flush();
		return out;
	}

	// How many recorded decisions match no block, in words.
	function staleText(n: number): string {
		return n === 1
			? '1 recorded decision no longer matches a block of the file, and stands for none.'
			: `${n} recorded decisions no longer match a block of the file, and stand for none.`;
	}

	// What a block's action says when the view was given no onblock to take it.
	const UNHANDLED = 'This view takes no block actions.';
</script>

<script lang="ts">
	// The Template upgrade page's file view (S-1020, S-1022, ADR-0398 §2, §3): the file in view
	// with its path and approval, a legend of the six classes of line, and each line with its
	// number, its class's icon named by the class's label, so colour is never the only signal, and
	// its text in the class's colour. A run of a block's lines on disk stays among the lines, in its kind's
	// colour while the block is open and gold once settled, with the block's UpgradeBlock beneath
	// it: its versions, its note, its actions, and its conversation; a block no run holds stands at
	// its place. onblock takes a block's actions; actions renders the page's controls for the file,
	// such as Accept, in its header. Its words, and its blocks', name the merge's sides as sides
	// does: a template upgrade's by default, or a story's rebase merge's (S-1028).
	import type { Snippet } from 'svelte';
	import type { LucideIcon } from '@lucide/svelte';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import CircleDashedIcon from '@lucide/svelte/icons/circle-dashed';
	import UpgradeBlock from '$lib/components/UpgradeBlock.svelte';
	import { CLASS_LOOK, LINE_CLASSES, TEMPLATE_SIDES, type FileApproval } from '$lib/upgrade';

	let {
		file,
		actions,
		onblock,
		hostActionOn = true,
		hostAction = 'template-upgrade',
		busy = false,
		sides = TEMPLATE_SIDES
	}: {
		/** The file in view, as upgrade.file answers it. */
		file: UpgradeFile;
		/** The page's controls for the file, shown in its header. */
		actions?: Snippet;
		/** Asks upgrade.block for an action on a block, say with its text; rejects with the why. */
		onblock?: (block: Block, action: BlockAction, text?: string) => Promise<void>;
		/** Whether the host action that lets the dashboard write a template upgrade is on. */
		hostActionOn?: boolean;
		/** The host action's name, as flai names it. */
		hostAction?: string;
		/** Whether a write of the page is under way, disabling every block's write buttons. */
		busy?: boolean;
		/** The words that name the merge's two sides. */
		sides?: MergeSides;
	} = $props();

	const drawn = $derived(groups(rows(file)));

	// A block's actions go to onblock with the block; with none, they are refused with why.
	function act(b: Block, action: BlockAction, text?: string): Promise<void> {
		return onblock ? onblock(b, action, text) : Promise.reject(new Error(UNHANDLED));
	}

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
				{sides.classes[c]}
			</li>
		{/each}
	</ul>

	{#if file.stale.length}
		<p class="text-xs text-muted" data-testid="upgrade-file-stale">
			{staleText(file.stale.length)}
		</p>
	{/if}

	{#if drawn.length}
		<div
			class="flex flex-col gap-1 rounded border border-line bg-surface p-1 text-xs leading-snug"
			data-testid="upgrade-file-lines"
		>
			{#each drawn as g (g.key)}
				{#if g.kind === 'lines'}
					<div class="overflow-x-auto font-mono" data-lines>
						<!-- as wide as the longest line, so each line's edge and colour go across it -->
						<div class="w-max min-w-full">
							{#each g.lines as d (d.key)}
								{@render line(d)}
							{/each}
						</div>
					</div>
				{:else}
					{@const b = g.block}
					<UpgradeBlock
						block={b}
						onaction={(action, text) => act(b, action, text)}
						{hostActionOn}
						{hostAction}
						{busy}
						{sides}
					/>
				{/if}
			{/each}
		</div>
	{:else}
		<p class="text-xs text-muted" data-testid="upgrade-file-empty">
			The file has no lines on disk.
		</p>
	{/if}
</article>

{#snippet line(d: Drawn)}
	{@const look = CLASS_LOOK[d.cls]}
	{@const l = d.line}
	{@const label = sides.classes[d.cls]}
	<div
		class="flex border-l-2 {look.border}"
		data-line-class={d.cls}
		data-number={l.number}
		data-block={d.block}
	>
		<div class="w-10 shrink-0 pr-2 text-right text-muted select-none" data-gutter>
			{l.number ?? ''}
		</div>
		<div
			class="flex w-5 shrink-0 items-center justify-center {look.text}"
			role="img"
			aria-label={label}
			title={label}
			data-icon={d.cls}
		>
			<look.icon class="size-3.5" aria-hidden="true" />
		</div>
		<div class="pr-2 whitespace-pre {look.text}" data-text>{l.text || ' '}</div>
		{#if l.moved}
			<div class="shrink-0 pr-2 font-sans text-muted" title={sides.moved} data-moved>moved</div>
		{/if}
	</div>
{/snippet}
