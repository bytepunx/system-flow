<script lang="ts" module>
	/** What a conversation with no title yet is called, in its tile and its chat. */
	export const UNTITLED = 'New conversation';

	/** Where a tile's menu opens: the pointer, or below the tile for the menu key and a long press. */
	export type MenuAt = { x: number; y: number };
</script>

<script lang="ts">
	// One conversation in the Assistant page's rail (S-0955): its title, the time of its last
	// message in the upper right corner, a dot while it has a reply the operator has not read, and a
	// pulsing dot, only where motion is welcome, while a turn runs in it. It links to the
	// conversation's ID as the URL's hash, as the Agents page's tiles do, so back, forward, and a
	// shared link open it, and Enter opens it. A right click, the menu key, or a long press on touch
	// asks the page for its menu at a point; the page opens the Menu, as the Agents page does.
	import { lastActivity, type Author, type ConversationSummary } from '$lib/assistant';
	import { localTime } from '$lib/localtime';
	import { longPress } from '../../routes/board/longpress';

	let {
		conversation,
		selected,
		onselect,
		onmenu
	}: {
		/** The conversation as assistant.list answers it. */
		conversation: ConversationSummary;
		/** Whether the chat shows this conversation. */
		selected: boolean;
		/** A plain click or Enter chose the conversation; the link is followed as well. */
		onselect: () => void;
		/** The operator asked for the tile's menu, to open at this point. */
		onmenu?: (at: MenuAt) => void;
	} = $props();

	const title = $derived(conversation.title.trim() || UNTITLED);
	const lastMs = $derived(lastActivity(conversation));
	const lastIso = $derived(lastMs > 0 ? new Date(lastMs).toISOString() : '');
	const BY: Record<Author, string> = { operator: 'you', assistant: 'the assistant', flai: 'flai' };
	const lastTitle = $derived(
		`Last message ${localTime(lastIso)}${conversation.last_author ? ` by ${BY[conversation.last_author]}` : ''}`
	);

	const press = longPress();
	function below(el: Element): MenuAt {
		const box = el.getBoundingClientRect();
		return { x: box.left, y: box.bottom };
	}
	function contextMenu(e: MouseEvent) {
		// Shift with the mouse keeps the browser's own menu, for the tile's link
		if (!onmenu || (e.shiftKey && e.button === 2)) return;
		e.preventDefault();
		// a long press that already asked for it is the same press's native menu
		press.cancel();
		if (press.fired) return;
		const keyboard = e.clientX === 0 && e.clientY === 0;
		onmenu(keyboard ? below(e.currentTarget as Element) : { x: e.clientX, y: e.clientY });
	}
	function pressDown(e: PointerEvent) {
		if (!onmenu) return;
		const el = e.currentTarget as Element;
		press.down(e, () => onmenu?.(below(el)));
	}
	/** A click that opens the link elsewhere, which the browser handles. */
	const elsewhere = (e: MouseEvent) =>
		e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey;
</script>

<a
	class="block w-56 rounded border px-2 py-1.5 select-none hover:bg-raised md:w-auto {selected
		? 'border-accent bg-raised'
		: 'border-line'}"
	href="#{encodeURIComponent(conversation.id)}"
	aria-current={selected ? 'true' : undefined}
	data-conversation-tile={conversation.id}
	data-testid="conversation-tile"
	onclick={(e) => {
		if (!elsewhere(e)) onselect();
	}}
	onclickcapture={(e) => press.click(e)}
	oncontextmenu={contextMenu}
	onpointerdown={pressDown}
	onpointermove={(e) => press.move(e)}
	onpointerup={() => press.up()}
	onpointercancel={() => press.up()}
>
	<span class="flex items-start gap-2">
		{#if conversation.unread || conversation.running}
			<span class="mt-1.5 flex shrink-0 items-center gap-1">
				{#if conversation.running}
					<span
						class="size-2 rounded-full bg-dot-working motion-safe:animate-pulse"
						role="img"
						aria-label="The assistant is answering"
						title="The assistant is answering"
						data-testid="conversation-running"
					></span>
				{/if}
				{#if conversation.unread}
					<span
						class="size-2 rounded-full bg-accent"
						role="img"
						aria-label="Unread reply"
						title="Unread reply"
						data-testid="conversation-unread"
					></span>
				{/if}
			</span>
		{/if}
		<span
			class="line-clamp-2 min-w-0 flex-1 text-sm break-words {conversation.unread
				? 'font-semibold text-ink'
				: selected
					? 'font-medium text-accent'
					: 'text-ink-soft'}"
			{title}
			data-testid="conversation-title">{title}</span
		>
		{#if lastIso}
			<time
				class="mt-0.5 shrink-0 text-xs whitespace-nowrap text-muted tabular-nums"
				datetime={lastIso}
				title={lastTitle}
				data-testid="conversation-time">{localTime(lastIso)}</time
			>
		{/if}
	</span>
</a>
