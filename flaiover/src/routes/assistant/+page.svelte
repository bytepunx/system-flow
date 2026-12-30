<script lang="ts" module>
	import type { Refusal as HostRefusal } from '$lib/refusal';

	/** A request refused for a host action that is off: flai's refusal, its message the error's. */
	class Refused extends Error {
		refusal: HostRefusal;
		constructor(refusal: HostRefusal) {
			super(refusal.message);
			this.refusal = refusal;
		}
	}
</script>

<script lang="ts">
	// /assistant (S-0955): the operator's conversations with the project's assistant. The rail,
	// PageSidebar's header, lists each conversation as a ConversationTile, newest activity first,
	// under New conversation; the chat beside it, AssistantChat, shows the one chosen. The choice is
	// kept in the URL's hash, as the Agents page keeps its tile's: a conversation's id, or new for an
	// empty new conversation; with none the page opens on the newest, or on a new one when there is
	// none, and writes that into the hash. Opening a conversation reads it and marks it read. The
	// page follows flai serve's assistant notices, and asks again on a reconnection or a change of
	// system-flow.yaml, with no timer: a tile's running and unread marks, and the reply as it is
	// written. A tile's menu, by right click, the menu key, or a long press, deletes its
	// conversation after asking, and says why not while its turn runs. While the assistant is off the
	// page says which is off and how to turn it on, as flai's why gives it, and the chat refuses. A
	// request refused for a host action that is off is drawn by Refusal, with the actions that resolve
	// it and no command; its message alone where the page says it in a sentence (S-1036). LogText
	// draws flai's words the page says itself, why the assistant is off, a failed read, and a refused
	// deletion, so that an artifact ID in them is a link (S-1083); a tile, a control, stays text.
	import { onMount, untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import {
		applyNotice,
		deleteGate,
		emptyState,
		fromList,
		initialSelection,
		mergeConversation,
		opened,
		readAt,
		sendGate,
		sendParams,
		shownMessages,
		type AssistantConversation,
		type AssistantList,
		type AssistantState,
		type ConversationSummary
	} from '$lib/assistant';
	import { listen } from '$lib/events';
	import { hashId } from '$lib/pagesidebar.svelte';
	import { refusalOf } from '$lib/refusal';
	import AssistantChat from '$lib/components/AssistantChat.svelte';
	import LogText from '$lib/components/LogText.svelte';
	import ConversationTile, { UNTITLED, type MenuAt } from '$lib/components/ConversationTile.svelte';
	import Menu, { type MenuClose } from '$lib/components/Menu.svelte';
	import PageSidebar from '$lib/components/PageSidebar.svelte';
	import Refusal from '$lib/components/Refusal.svelte';

	/** The hash of an empty new conversation; flai's ids are c-<time>-<hex>, never this. */
	const NEW = 'new';

	let model = $state<AssistantState>(emptyState());
	/** Whether assistant.list has answered once. */
	let loaded = $state(false);
	let listError = $state<string | null>(null);
	/** The hash's choice as given: a conversation's id, NEW, or "" for none. */
	let chosen = $state(typeof location === 'undefined' ? '' : hashId(location.hash));
	/** The conversation shown, as read. */
	let conversation = $state<AssistantConversation | null>(null);
	let conversationError = $state<string | null>(null);
	/** What a send or a mark read was refused with. */
	let actionError = $state<HostRefusal | null>(null);

	/**
	 * The conversation shown: undefined before the list is read, null for an empty new one, else the
	 * one chosen while the rail has it, else the newest.
	 */
	const shownId = $derived.by((): string | null | undefined => {
		if (!loaded) return undefined;
		if (chosen === NEW) return null;
		if (model.conversations.some((c) => c.id === chosen)) return chosen;
		return initialSelection(model);
	});
	const shownTitle = $derived(
		(shownId ? model.conversations.find((c) => c.id === shownId)?.title : '')?.trim() || UNTITLED
	);
	const gate = $derived(sendGate(model, shownId ?? null));
	/** New conversation's look: marked while the chat shows a new conversation. */
	const newLook = $derived(
		shownId === null ? 'border-accent font-medium text-accent' : 'border-line-strong text-ink-soft'
	);
	const messages = $derived(
		conversation && conversation.id === shownId ? shownMessages(model, conversation) : []
	);

	const path = (id: string) => `/api/assistant/${encodeURIComponent(id)}`;

	/**
	 * Asks the host API and answers the body; a refusal naming a host action or the actions that
	 * resolve it throws as Refused, any other as flai's error word for word.
	 */
	async function ask(url: string, init?: RequestInit) {
		const r = await api(url, init);
		const body: Record<string, unknown> = await r.json().catch(() => ({}));
		if (r.ok) return body;
		const error = typeof body.error === 'string' ? body.error : r.statusText || `HTTP ${r.status}`;
		const refusal = refusalOf(body, error);
		if (refusal.action || refusal.actions.length) throw new Refused(refusal);
		throw new Error(error);
	}

	const message = (e: unknown) => (e instanceof Error ? e.message : String(e));
	/** What a request that failed says, led by what was not done: a Refused one's refusal. */
	const failure = (lead: string, e: unknown): HostRefusal => {
		const r = e instanceof Refused ? e.refusal : { message: message(e), actions: [] };
		return { ...r, message: r.message ? `${lead}: ${r.message}` : `${lead}.` };
	};
	const json = (body: unknown): RequestInit => ({
		headers: { 'content-type': 'application/json' },
		body: JSON.stringify(body)
	});

	// Reads that overlap answer in any order: only the newest asked is taken.
	let listAsked = 0;
	async function loadList() {
		const n = ++listAsked;
		try {
			const body = await ask('/api/assistant');
			if (n !== listAsked) return;
			model = fromList(body as AssistantList, model, shownId ?? null);
			loaded = true;
			listError = null;
		} catch (e) {
			if (n === listAsked) listError = `Could not read the conversations: ${message(e)}`;
		}
	}

	let conversationAsked = 0;
	/** Reads the conversation shown, from the end of what is held of it, and marks it read. */
	async function loadConversation(id: string) {
		const n = ++conversationAsked;
		const prev = conversation?.id === id ? conversation : null;
		const offset = prev ? prev.offset + prev.messages.length : 0;
		try {
			const body = await ask(offset ? `${path(id)}?offset=${offset}` : path(id));
			if (n !== conversationAsked) return;
			const next = mergeConversation(prev, body as AssistantConversation);
			conversation = next;
			conversationError = null;
			model = opened(model, next);
			if (next.unread) void markRead(next);
		} catch (e) {
			if (n === conversationAsked)
				conversationError = `Could not read the conversation ${id}: ${message(e)}`;
		}
	}

	async function markRead(c: AssistantConversation) {
		try {
			await ask(path(c.id), { method: 'PUT', ...json({ at: readAt(c) }) });
		} catch (e) {
			actionError = failure(`Could not mark “${c.title.trim() || UNTITLED}” read`, e);
		}
	}

	/** Shows a conversation, or NEW, writing it to the hash without a history entry. */
	function show(id: string) {
		chosen = id;
		const hash = id ? `#${encodeURIComponent(id)}` : '';
		history.replaceState(history.state, '', `${location.pathname}${location.search}${hash}`);
	}

	// The conversation shown changing reads it; the page's choice is written to the hash, so that a
	// reload, a shared link, or a newer conversation arriving leaves the same one shown.
	$effect(() => {
		const id = shownId;
		untrack(() => {
			if (id === undefined) return;
			if (conversation?.id !== id) conversation = null;
			conversationError = null;
			if (id === null) {
				conversationAsked++;
				return;
			}
			if (chosen !== id) show(id);
			void loadConversation(id);
		});
	});

	onMount(() => {
		void loadList();
		const follow = () => (chosen = hashId(location.hash));
		window.addEventListener('hashchange', follow);
		window.addEventListener('popstate', follow);
		const stop = listen({
			assistant: (id, step, text) => {
				const open = shownId ?? null;
				const noticed = applyNotice(model, id, step, text, open);
				model = noticed.state;
				if (noticed.readList) void loadList();
				if (noticed.readOpen && open) void loadConversation(open);
			},
			// a reconnection, or system-flow.yaml changing, which may turn assistant.agent on or off
			change: (_path, kind) => {
				if (kind !== 'project') return;
				void loadList();
				if (shownId) void loadConversation(shownId);
			}
		});
		return () => {
			window.removeEventListener('hashchange', follow);
			window.removeEventListener('popstate', follow);
			stop();
		};
	});

	/** Sends in the conversation shown, or starts a new one and shows it; allow is for its turn alone. */
	async function send(text: string, allow: string[]): Promise<boolean> {
		const id = shownId ?? null;
		actionError = null;
		try {
			const body = await ask(id ? path(id) : '/api/assistant', {
				method: 'POST',
				...json(sendParams(text, allow))
			});
			// the list first, so that a new conversation is in the rail once it is chosen
			await loadList();
			if (id) void loadConversation(id);
			else if (typeof body.id === 'string') show(body.id);
			return true;
		} catch (e) {
			actionError = failure('Not sent', e);
			return false;
		}
	}

	// A tile's menu, at the point the tile asked for it.
	let menu = $state<{ id: string; x: number; y: number } | null>(null);
	const menuTile = $derived(menu ? model.conversations.find((c) => c.id === menu!.id) : undefined);
	const menuGate = $derived(menuTile ? deleteGate(model, menuTile.id) : null);
	function openMenu(c: ConversationSummary, at: MenuAt) {
		menu = { id: c.id, ...at };
	}
	function closeMenu(how: MenuClose) {
		const id = menu?.id;
		menu = null;
		if (how === 'escape' && id)
			document.querySelector<HTMLElement>(`[data-conversation-tile="${id}"]`)?.focus();
	}

	// Deleting asks first; flai's refusal, or the turn that started meanwhile, is said in the dialog.
	let deleting = $state<ConversationSummary | null>(null);
	let deleteBusy = $state(false);
	let deleteError = $state<string | null>(null);
	let keep = $state<HTMLButtonElement>();
	$effect(() => {
		if (deleting) keep?.focus();
	});
	function pick() {
		const c = menuTile;
		menu = null;
		if (!c) return;
		deleteError = null;
		deleting = c;
	}
	function cancelDelete() {
		if (deleteBusy) return;
		const id = deleting?.id;
		deleting = null;
		if (id) document.querySelector<HTMLElement>(`[data-conversation-tile="${id}"]`)?.focus();
	}
	async function confirmDelete() {
		const c = deleting;
		if (!c) return;
		const g = deleteGate(model, c.id);
		if (!g.allowed) {
			deleteError = g.why;
			return;
		}
		deleteBusy = true;
		deleteError = null;
		try {
			await ask(path(c.id), { method: 'DELETE' });
			deleting = null;
			if (shownId === c.id) {
				conversation = null;
				show('');
			}
			await loadList();
		} catch (e) {
			deleteError = message(e);
		} finally {
			deleteBusy = false;
		}
	}
</script>

<svelte:head><title>{shownTitle} · Assistant · flaiover</title></svelte:head>

{#snippet failed(error: string, testid: string)}
	<p
		class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
		role="alert"
		data-testid={testid}
	>
		<LogText text={error} />
	</p>
{/snippet}

{#snippet rail()}
	<div class="flex flex-col gap-2">
		<a
			class="block rounded border border-dashed px-2 py-1.5 text-sm hover:bg-raised {newLook}"
			href="#{NEW}"
			aria-current={shownId === null ? 'true' : undefined}
			data-testid="assistant-new"
			onclick={() => (chosen = NEW)}>New conversation</a
		>
		{#if model.conversations.length}
			<ul
				class="flex gap-2 overflow-x-auto md:flex-col md:overflow-visible"
				data-testid="conversations"
			>
				{#each model.conversations as c (c.id)}
					<li class="shrink-0">
						<ConversationTile
							conversation={c}
							selected={c.id === shownId}
							onselect={() => (chosen = c.id)}
							onmenu={(at) => openMenu(c, at)}
						/>
					</li>
				{/each}
			</ul>
		{:else if loaded}
			<p class="px-2 text-xs text-muted" data-testid="conversations-none">No conversations yet.</p>
		{/if}
	</div>
{/snippet}

<div class="space-y-3" data-testid="assistant">
	<h1 class="text-2xl font-semibold">Assistant</h1>

	{#if loaded && !model.on}
		<div
			class="rounded border border-warn bg-warn-soft p-3 text-sm"
			role="status"
			data-testid="assistant-off"
		>
			<p class="font-medium">The assistant is off, so nothing can be sent to it.</p>
			<p class="mt-1" data-testid="assistant-off-why"><LogText text={model.why} /></p>
			<p class="mt-1 text-xs">
				Enabled on
				<a class="underline" href="{resolve('/workflow/assistant')}?tab=settings"
					>its page's Settings tab</a
				>, or on
				<a class="underline" href="{resolve('/settings/[page]', { page: 'agents' })}#assistant"
					>its tile on the Agents page</a
				>, turns the assistant on, its host action included; its harness and model are set on that
				tile.
			</p>
		</div>
	{/if}

	{#if listError}{@render failed(listError, 'assistant-list-error')}{/if}
	{#if actionError}
		<div
			class="rounded border border-danger bg-danger-soft p-3 text-sm"
			data-testid="assistant-error"
		>
			<Refusal refusal={actionError} />
		</div>
	{/if}

	{#if loaded}
		<PageSidebar label="Conversations" entries={[]} header={rail}>
			<div class="flex h-[calc(100dvh-12rem)] min-h-96 flex-col gap-2">
				{#if conversationError}
					{@render failed(conversationError, 'assistant-conversation-error')}
				{/if}
				<div class="min-h-0 flex-1">
					<AssistantChat
						{messages}
						title={shownId ? shownTitle : ''}
						{gate}
						allowable={model.allowable}
						onsend={send}
						empty={shownId && !conversation
							? 'Reading the conversation…'
							: 'No messages yet: write one below to start the conversation.'}
					/>
				</div>
			</div>
		</PageSidebar>
	{:else if !listError}
		<p class="text-sm text-muted">Loading…</p>
	{/if}
</div>

{#if menu && menuTile && menuGate}
	<Menu
		x={menu.x}
		y={menu.y}
		label="Conversation {menuTile.title.trim() || UNTITLED}"
		testid="conversation-menu"
		groups={[
			{
				heading: menuTile.title.trim() || UNTITLED,
				entries: [
					{
						action: 'delete',
						label: 'Delete',
						disabled: menuGate.allowed ? undefined : menuGate.why
					}
				]
			}
		]}
		onpick={pick}
		onclose={closeMenu}
	/>
{/if}

{#if deleting}
	<div
		class="fixed inset-0 z-50 flex items-start justify-center bg-ink/40 p-4 pt-24"
		role="presentation"
		onclick={(e) => {
			if (e.target === e.currentTarget) cancelDelete();
		}}
	>
		<div
			class="w-full max-w-lg rounded-lg border border-line bg-surface p-5 text-sm shadow-lg"
			role="dialog"
			aria-modal="true"
			aria-labelledby="conversation-delete-title"
			tabindex="-1"
			data-testid="conversation-delete"
			onkeydown={(e) => {
				if (e.key === 'Escape') {
					e.preventDefault();
					cancelDelete();
				}
			}}
		>
			<h2 id="conversation-delete-title" class="text-base font-semibold">
				Delete “{deleting.title.trim() || UNTITLED}”?
			</h2>
			<p class="mt-3 rounded border border-warn bg-warn-soft p-2" role="note">
				Its messages, and what flai serve keeps of its turns on the host, are deleted, and cannot be
				brought back.
			</p>
			{#if deleteError}
				<p
					class="mt-3 rounded border border-danger bg-danger-soft p-2 text-danger"
					role="alert"
					data-testid="conversation-delete-error"
				>
					<LogText text={deleteError} />
				</p>
			{/if}
			<div class="mt-4 flex justify-end gap-2">
				<button
					bind:this={keep}
					type="button"
					class="rounded border border-line-strong px-3 py-1"
					disabled={deleteBusy}
					onclick={cancelDelete}
					data-testid="conversation-delete-cancel">Keep it</button
				>
				<button
					type="button"
					class="rounded bg-danger px-3 py-1 text-on-primary disabled:opacity-50"
					disabled={deleteBusy}
					onclick={confirmDelete}
					data-testid="conversation-delete-confirm"
					>{deleteBusy ? 'Deleting…' : 'Delete the conversation'}</button
				>
			</div>
		</div>
	</div>
{/if}
