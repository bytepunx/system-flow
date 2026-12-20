<script module lang="ts">
	import type { BlockAction, BlockDecision, BlockKind, UpgradeBlock } from '$lib/upgrade';

	const KIND_TITLE: Record<BlockKind, string> = {
		conflict: 'Conflict: both sides changed this section',
		'project-dropped': "The project's lines the merge dropped",
		'template-dropped': "The new template's lines the merge dropped"
	};

	const DECISION_TITLE: Record<BlockDecision, string> = {
		open: 'Open',
		merged: 'Merged',
		restored: 'Restored',
		approved: 'Approved'
	};

	// What a button says while its write runs.
	const RUNNING: Record<BlockAction, string> = {
		restore: 'Restoring…',
		approve: 'Approving…',
		say: 'Sending…'
	};

	// A block's decision in words, with who made it.
	function decided(b: UpgradeBlock): string {
		return b.by ? `${DECISION_TITLE[b.decision]} by ${b.by}` : DECISION_TITLE[b.decision];
	}

	// The three versions a block came from, in the order shown, each with its label.
	function versions(b: UpgradeBlock): { key: string; label: string; lines: string[] }[] {
		return [
			{ key: 'base', label: 'Base, as the template was', lines: b.base },
			{ key: 'template', label: "The new template's", lines: b.template },
			{ key: 'project', label: "The project's", lines: b.project }
		];
	}

	// The operator's choice of fold, with the decision the block had when it was made.
	type Fold = { open: boolean; under: BlockDecision };
</script>

<script lang="ts">
	// A block of the Template upgrade page's file view with its actions (S-1022, ADR-0398 §3): a
	// header button that folds it, showing its class's icon, its number, its kind, and its decision
	// with who made it, in its class's colour, gold once settled; unfolded, the merger's note, the
	// three versions it came from, the actions blockChoices gives its kind, and its conversation
	// with the merger, which Discuss shows. It starts unfolded while open and folded once settled;
	// the operator's own toggle holds until the block goes from open to settled, which folds it.
	// The page owns the writes: an action calls onaction, every write button is disabled while one
	// runs or the host action is off, and what onaction throws is shown word for word.
	import { resolve } from '$app/paths';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import { localTime } from '$lib/localtime';
	import { CLASS_LOOK, blockChoices, blockClass } from '$lib/upgrade';

	let {
		block,
		onaction,
		hostActionOn = true,
		hostAction = 'template-upgrade',
		busy = false
	}: {
		/** The block, as upgrade.file answers it; passed again after each read of the file. */
		block: UpgradeBlock;
		/** Asks upgrade.block for an action, say with its text; rejects with what to show. */
		onaction: (action: BlockAction, text?: string) => Promise<void>;
		/** Whether the host action that lets the dashboard write a template upgrade is on. */
		hostActionOn?: boolean;
		/** The host action's name, as flai names it. */
		hostAction?: string;
		/** Whether another write of the page is under way, disabling every write button. */
		busy?: boolean;
	} = $props();

	const uid = $props.id();
	const bodyId = `${uid}-body`;
	const talkId = `${uid}-talk`;
	const draftId = `${uid}-draft`;
	const features = resolve('/settings/[page]', { page: 'features' });

	const cls = $derived(blockClass(block));
	const look = $derived(CLASS_LOOK[cls]);
	const choices = $derived(blockChoices(block.kind));

	// The fold follows the decision until the operator toggles it; a block going from open to
	// settled folds again, whatever the operator chose while it was open.
	let fold = $state<Fold | null>(null);
	const settledSince = $derived(fold?.under === 'open' && block.decision !== 'open');
	const expanded = $derived(fold && !settledSince ? fold.open : block.decision === 'open');

	// The conversation shows at once when it holds a message, until the operator toggles it.
	let talk = $state<boolean | null>(null);
	const talking = $derived(talk ?? block.conversation.length > 0);

	let draft = $state('');
	// The action whose write this block asked for and is under way.
	let running = $state<BlockAction | null>(null);
	// What the last write threw, word for word.
	let error = $state<string | null>(null);

	const locked = $derived(!hostActionOn || busy || running !== null);

	// A write button's words: what it does, or that it is doing it.
	function said(action: BlockAction, label: string): string {
		return running === action ? RUNNING[action] : label;
	}

	async function run(action: BlockAction, text?: string) {
		running = action;
		error = null;
		try {
			await onaction(action, text);
			if (action === 'say') draft = '';
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			running = null;
		}
	}
</script>

<div
	class="rounded-sm border bg-raised font-sans text-xs {look.border}"
	role="group"
	aria-label="Block {block.id}: {KIND_TITLE[block.kind]}, {decided(block)}"
	data-testid="upgrade-block"
	data-id={block.id}
	data-kind={block.kind}
	data-class={cls}
	data-decision={block.decision}
>
	<button
		type="button"
		class="flex w-full flex-wrap items-center gap-x-2 px-2 py-1 text-left {look.text}"
		aria-expanded={expanded}
		aria-controls={bodyId}
		data-toggle
		onclick={() => (fold = { open: !expanded, under: block.decision })}
	>
		<ChevronRightIcon class="size-3.5 shrink-0 {expanded ? 'rotate-90' : ''}" aria-hidden="true" />
		<span
			class="flex shrink-0 items-center"
			role="img"
			aria-label={look.label}
			title={look.label}
			data-icon={cls}
		>
			<look.icon class="size-3.5" aria-hidden="true" />
		</span>
		<span class="font-medium" data-number>Block {block.id}</span>
		<span data-kind-title>{KIND_TITLE[block.kind]}</span>
		<span data-decided>{decided(block)}</span>
	</button>

	<div id={bodyId} class="flex flex-col gap-2 px-2 pb-2" hidden={!expanded} data-body>
		{#if block.note}
			<p class="whitespace-pre-wrap text-ink-soft" data-note>{block.note}</p>
		{/if}

		{#each versions(block) as v (v.key)}
			<section data-version={v.key}>
				<h3 class="text-muted" data-version-label>{v.label}</h3>
				{#if v.lines.length}
					<div
						class="overflow-x-auto rounded-sm border border-line bg-surface px-2 py-1 font-mono leading-snug text-ink"
						data-version-text
					>
						{#each v.lines as l, n (n)}
							<div class="whitespace-pre" data-version-line>{l || ' '}</div>
						{/each}
					</div>
				{:else}
					<p class="font-mono text-muted" data-version-none>none</p>
				{/if}
			</section>
		{/each}

		<div class="flex flex-wrap items-center gap-2" data-actions>
			{#each choices as c (c.action)}
				{#if c.action === 'say'}
					<button
						type="button"
						class="rounded border border-line-strong px-2 py-1 text-ink hover:bg-surface"
						title={c.hint}
						aria-expanded={talking}
						aria-controls={talkId}
						data-action={c.action}
						onclick={() => (talk = !talking)}>{c.label}</button
					>
				{:else}
					<button
						type="button"
						class="rounded border border-line-strong px-2 py-1 text-ink hover:bg-surface disabled:opacity-50"
						title={c.hint}
						disabled={locked}
						data-action={c.action}
						onclick={() => run(c.action)}>{said(c.action, c.label)}</button
					>
				{/if}
			{/each}
		</div>

		{#if !hostActionOn}
			<p class="text-warn" role="status" data-off>
				The <code>{hostAction}</code> host action is off. Turn it on on the
				<a class="underline" href={features} data-features>Features</a> page.
			</p>
		{/if}
		{#if error}
			<p class="whitespace-pre-wrap text-danger" role="alert" data-error>{error}</p>
		{/if}

		<div id={talkId} class="flex flex-col gap-2" hidden={!talking} data-talk>
			{#if block.conversation.length}
				<ol class="flex flex-col gap-1">
					{#each block.conversation as m, n (n)}
						<li class="rounded-sm border border-line bg-surface px-2 py-1" data-message>
							<div class="flex flex-wrap gap-x-2 text-muted">
								<span data-message-author>{m.author}</span>
								<time class="font-mono" datetime={m.at} data-message-at>{localTime(m.at)}</time>
							</div>
							<p class="whitespace-pre-wrap text-ink" data-message-text>{m.text}</p>
						</li>
					{/each}
				</ol>
			{:else}
				<p class="text-muted" data-talk-empty>Nothing has been said about this block yet.</p>
			{/if}
			<form
				class="flex flex-col gap-1"
				onsubmit={(e) => {
					e.preventDefault();
					void run('say', draft);
				}}
			>
				<label class="text-muted" for={draftId}>Your message to the merger</label>
				<textarea
					id={draftId}
					class="w-full rounded border border-line-strong bg-surface px-2 py-1 text-ink"
					rows="2"
					bind:value={draft}
					data-talk-draft></textarea>
				<button
					type="submit"
					class="self-start rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
					disabled={locked || !draft.trim()}
					data-talk-send>{said('say', 'Send')}</button
				>
			</form>
		</div>
	</div>
</div>
