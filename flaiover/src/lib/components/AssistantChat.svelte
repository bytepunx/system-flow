<script lang="ts">
	// The Assistant page's chat (S-0955): one conversation's messages in order, each with who wrote
	// it and when in the operator's time zone, the assistant's replies and flai's notices rendered as
	// markdown as documents are, and the reply a turn is writing shown as it grows, marked writing.
	// Below them a box sends a message: Enter sends, Shift+Enter starts a new line. While the gate
	// refuses, as while a turn runs or the assistant is off, or while a send is in flight, the box
	// keeps what is typed and Send waits, the gate's reason beside it. The list follows the newest
	// message unless the operator has scrolled up to read; the page gives the chat its height.
	import { tick } from 'svelte';
	import type { Author, Gate, ShownMessage } from '$lib/assistant';
	import { localTime } from '$lib/localtime';
	import { render } from '$lib/markdown';
	import { UNTITLED } from './ConversationTile.svelte';

	let {
		messages,
		title,
		gate,
		sending = false,
		onsend,
		empty = 'No messages yet: write one below to start the conversation.'
	}: {
		/** The conversation's messages, oldest first, the reply being written last. */
		messages: ShownMessage[];
		/** The conversation's title; empty for one not yet titled. */
		title: string;
		/** Whether the operator may send, and why not. */
		gate: Gate;
		/** Whether a send is in flight. */
		sending?: boolean;
		/** Sends the text; true when it was taken, which clears the box, false to keep it. */
		onsend: (text: string) => boolean | Promise<boolean>;
		/** What the chat says while it has no messages. */
		empty?: string;
	} = $props();

	const uid = $props.id();
	const AUTHOR: Record<Author, string> = { operator: 'You', assistant: 'Assistant', flai: 'flai' };

	let text = $state('');
	// a send this chat has handed the page and not yet heard back from
	let pending = $state(false);
	const busy = $derived(sending || pending);
	const canSend = $derived(gate.allowed && !busy && text.trim() !== '');

	async function send() {
		if (!canSend) return;
		pending = true;
		try {
			if (await onsend(text.trim())) {
				text = '';
				pinned = true;
			}
		} finally {
			pending = false;
		}
	}

	function keydown(e: KeyboardEvent) {
		if (e.key !== 'Enter' || e.shiftKey || e.isComposing) return;
		e.preventDefault();
		void send();
	}

	// Follow the newest message while the operator reads at the bottom; another conversation, whose
	// first message differs, starts at its bottom again.
	let list = $state<HTMLElement>();
	let pinned = true;
	let first: string | undefined;
	function scrolled() {
		if (!list) return;
		pinned = list.scrollHeight - list.scrollTop - list.clientHeight < 32;
	}
	$effect(() => {
		const head = messages[0] ? `${messages[0].at}\n${messages[0].text}` : undefined;
		void messages.at(-1)?.text;
		void messages.length;
		if (head !== first) {
			first = head;
			pinned = true;
		}
		if (!pinned) return;
		void tick().then(() => {
			if (list) list.scrollTop = list.scrollHeight;
		});
	});
</script>

<section class="flex h-full min-h-0 flex-col gap-3" data-testid="assistant-chat">
	<h2 class="truncate text-lg font-medium text-ink" data-testid="chat-title">
		{title.trim() || UNTITLED}
	</h2>

	<div
		bind:this={list}
		class="min-h-0 flex-1 overflow-y-auto rounded border border-line bg-surface p-3"
		onscroll={scrolled}
		data-testid="chat-messages"
	>
		{#if messages.length === 0}
			<p class="text-sm text-muted" data-testid="chat-empty">{empty}</p>
		{:else}
			<ol class="space-y-3">
				{#each messages as m, i (i)}
					<li
						class="flex flex-col {m.author === 'operator' ? 'items-end' : 'items-start'}"
						data-testid="chat-message"
						data-author={m.author}
						data-provisional={m.provisional ? 'true' : undefined}
					>
						<div class="flex items-baseline gap-2 text-xs text-muted">
							<span class="font-medium text-ink-soft" data-testid="chat-author"
								>{AUTHOR[m.author]}</span
							>
							{#if m.provisional}
								<span class="motion-safe:animate-pulse" data-testid="chat-writing">writing…</span>
							{:else}
								<time class="tabular-nums" datetime={m.at} data-testid="chat-time"
									>{localTime(m.at)}</time
								>
							{/if}
						</div>
						{#if m.author === 'operator'}
							<p
								class="mt-0.5 max-w-prose rounded-lg bg-primary-soft px-3 py-2 text-sm whitespace-pre-wrap text-ink"
								data-testid="chat-text"
							>
								{m.text}
							</p>
						{:else}
							<!-- Replies and flai's notices are markdown; raw HTML in them shows as text. -->
							<div
								class="prose prose-sm mt-0.5 max-w-prose rounded-lg border px-3 py-2 break-words *:first:mt-0 *:last:mb-0 {m.author ===
								'flai'
									? 'border-danger bg-danger-soft'
									: 'border-line bg-raised'}"
								role={m.author === 'flai' ? 'note' : undefined}
								data-testid="chat-text"
							>
								<!-- eslint-disable-next-line svelte/no-at-html-tags -- the assistant's markdown, rendered client side as every document is -->
								{@html render(m.text, '')}
							</div>
						{/if}
					</li>
				{/each}
			</ol>
		{/if}
	</div>

	<form
		class="flex flex-col gap-2"
		onsubmit={(e) => {
			e.preventDefault();
			void send();
		}}
		data-testid="chat-composer"
	>
		<label class="sr-only" for="{uid}-message">Message to the assistant</label>
		<textarea
			id="{uid}-message"
			class="w-full resize-y rounded border border-line-strong bg-surface px-2 py-1 text-sm text-ink"
			rows="3"
			placeholder="Ask the assistant"
			bind:value={text}
			onkeydown={keydown}
			aria-describedby="{uid}-hint"
			data-testid="chat-input"></textarea>
		<div class="flex flex-wrap items-center gap-3">
			<button
				type="submit"
				class="rounded bg-primary px-3 py-1 text-sm text-on-primary disabled:opacity-50"
				disabled={!canSend}
				data-testid="chat-send">{busy ? 'Sending…' : 'Send'}</button
			>
			<span id="{uid}-hint" class="text-xs text-muted" data-testid="chat-hint">
				{#if !gate.allowed}
					<span class="text-warn" data-testid="chat-refused">{gate.why}</span>
				{:else}
					Enter sends, Shift+Enter starts a new line.
				{/if}
			</span>
		</div>
	</form>
</section>
