<script module lang="ts">
	import type { MergeSides, UpgradeFileStatus } from '$lib/upgrade';

	type Folder = { kind: 'dir'; name: string; path: string; children: Entry[]; pending: number };
	type Leaf = { kind: 'file'; name: string; path: string; file: UpgradeFileStatus };
	type Entry = Folder | Leaf;

	// The files as a tree by their paths: in each folder its folders first, then its files, each by
	// name, and each folder with the number of pending files below it.
	function tree(files: readonly UpgradeFileStatus[]): Entry[] {
		const root: Folder = { kind: 'dir', name: '', path: '', children: [], pending: 0 };
		for (const file of files) {
			const parts = file.path.split('/');
			const name = parts.pop() ?? '';
			let parent = root;
			for (const [i, part] of parts.entries()) {
				const path = parts.slice(0, i + 1).join('/');
				let folder = parent.children.find((e): e is Folder => e.kind === 'dir' && e.name === part);
				if (!folder) {
					folder = { kind: 'dir', name: part, path, children: [], pending: 0 };
					parent.children.push(folder);
				}
				parent = folder;
			}
			parent.children.push({ kind: 'file', name, path: file.path, file });
		}
		const order = (a: Entry, b: Entry) => {
			if (a.kind !== b.kind) return a.kind === 'dir' ? -1 : 1;
			return a.name < b.name ? -1 : a.name > b.name ? 1 : 0;
		};
		const settle = (f: Folder): number => {
			f.children.sort(order);
			f.pending = f.children.reduce(
				(n, e) => n + (e.kind === 'dir' ? settle(e) : e.file.status === 'pending' ? 1 : 0),
				0
			);
			return f.pending;
		};
		settle(root);
		return root.children;
	}
</script>

<script lang="ts">
	// The Template upgrade page's rail (S-1020, S-1022, ADR-0398 §3, §5): the session's files as a
	// file explorer shows them, folders collapsible, each file with its approval, pending or approved,
	// in words and an icon, and an icon per class of line it holds, each named by its class's label so
	// colour is never the only signal. A file whose blocks are all settled says so under its name, in
	// words and the settled icon. The file in view is current; choosing a file calls onselect. Its
	// words name the merge's sides as sides does: a template upgrade's by default, or a story's
	// rebase merge's (S-1028).
	import type { LucideIcon } from '@lucide/svelte';
	import CheckCheckIcon from '@lucide/svelte/icons/check-check';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import CircleDashedIcon from '@lucide/svelte/icons/circle-dashed';
	import {
		CLASS_LOOK,
		TEMPLATE_SIDES,
		allSettled,
		approvalCounts,
		fileClasses,
		type FileApproval
	} from '$lib/upgrade';

	let {
		files,
		selected,
		onselect,
		sides = TEMPLATE_SIDES
	}: {
		/** The session's files with their approvals and counts, as upgrade.status lists them. */
		files: UpgradeFileStatus[];
		/** The path of the file in view. */
		selected?: string;
		/** Called with a file's path when the operator chooses it. */
		onselect?: (path: string) => void;
		/** The words that name the merge's two sides. */
		sides?: MergeSides;
	} = $props();

	const entries = $derived(tree(files));
	const counts = $derived(approvalCounts(files));

	// every folder starts open, so that no pending file is hidden until the operator folds it away
	let folded = $state<Record<string, boolean>>({});

	const APPROVALS: readonly FileApproval[] = ['pending', 'approved'];
	const STATUS: Record<FileApproval, { icon: LucideIcon; label: string; text: string }> = {
		pending: { icon: CircleDashedIcon, label: 'Pending', text: 'text-warn' },
		approved: { icon: CircleCheckIcon, label: 'Approved', text: 'text-good' }
	};
</script>

<nav class="flex flex-col gap-2 text-sm" aria-label={sides.files} data-testid="upgrade-rail">
	<p class="flex flex-wrap gap-x-3 text-xs text-muted" data-testid="upgrade-rail-counts">
		{#each APPROVALS as s (s)}
			{@const Icon = STATUS[s].icon}
			<span class="inline-flex items-center gap-1" data-count={s}>
				<Icon class="size-3.5 shrink-0 {STATUS[s].text}" aria-hidden="true" />
				<span class="font-medium text-ink">{counts[s]}</span>
				{STATUS[s].label.toLowerCase()}
			</span>
		{/each}
	</p>
	{#if entries.length}
		{@render branch(entries, 0)}
	{:else}
		<p class="text-xs text-muted" data-testid="upgrade-rail-empty">The session has no files.</p>
	{/if}
</nav>

{#snippet branch(nodes: Entry[], depth: number)}
	<ul class={depth === 0 ? '' : 'ml-3 border-l border-line pl-2'}>
		{#each nodes as n (n.path)}
			<li class="py-0.5">
				{#if n.kind === 'dir'}
					{@const open = !folded[n.path]}
					<button
						type="button"
						class="flex w-full items-center gap-1 text-left font-medium text-ink-soft hover:text-ink"
						aria-expanded={open}
						onclick={() => (folded[n.path] = open)}
						data-upgrade-folder={n.path}
					>
						<ChevronRightIcon
							class="size-3.5 shrink-0 text-muted {open ? 'rotate-90' : ''}"
							aria-hidden="true"
						/>
						<span class="min-w-0 truncate">{n.name}</span>
						{#if n.pending}
							<span class="ml-auto shrink-0 text-xs font-normal text-muted" data-folder-pending
								>{n.pending} pending</span
							>
						{/if}
					</button>
					{#if open}
						{@render branch(n.children, depth + 1)}
					{/if}
				{:else}
					{@const status = STATUS[n.file.status]}
					{@const current = n.path === selected}
					<button
						type="button"
						class="flex w-full flex-wrap items-center gap-x-1.5 rounded px-1 text-left {current
							? 'bg-raised font-medium text-ink'
							: 'text-ink-soft hover:text-ink'}"
						aria-current={current ? 'true' : undefined}
						title={n.path}
						onclick={() => onselect?.(n.path)}
						data-upgrade-file={n.path}
						data-status={n.file.status}
					>
						<status.icon class="size-3.5 shrink-0 {status.text}" aria-hidden="true" />
						<span class="min-w-0 flex-1 truncate">{n.name}</span>
						<span class="flex shrink-0 items-center gap-0.5">
							{#each fileClasses(n.file) as c (c)}
								{@const look = CLASS_LOOK[c]}
								<span
									class="inline-flex {look.text}"
									role="img"
									aria-label={sides.classes[c]}
									title={sides.classes[c]}
									data-class={c}><look.icon class="size-3.5" aria-hidden="true" /></span
								>
							{/each}
						</span>
						<span class="shrink-0 text-xs text-muted" data-status-label>{status.label}</span>
						{#if allSettled(n.file)}
							<!-- on a line of its own, under the name -->
							<span
								class="flex basis-full items-center gap-1 pl-5 text-xs text-muted"
								data-all-settled
							>
								<CheckCheckIcon
									class="size-3.5 shrink-0 {CLASS_LOOK.settled.text}"
									aria-hidden="true"
								/>
								All blocks settled
							</span>
						{/if}
					</button>
				{/if}
			</li>
		{/each}
	</ul>
{/snippet}
