<script lang="ts">
	// A box of paths, separated by commas or spaces, that lists below it the repository's folders
	// and files completing the path under the caret (S-0872), as GET /api/paths answers them: the
	// arrow keys move through the list, Enter, Tab, or a click takes an entry, a folder taken lists
	// its contents next, and Escape or leaving the box closes it.
	import { onDestroy } from 'svelte';
	import { api } from '$lib/api';

	type Entry = { path: string; dir: boolean };

	let {
		value = $bindable(''),
		placeholder,
		id,
		testid,
		class: inputClass = ''
	}: {
		value?: string;
		placeholder?: string;
		/** The input's id, for a label's for. */
		id?: string;
		/** The input's data-testid. */
		testid?: string;
		/** The input's classes. */
		class?: string;
	} = $props();

	/** How long typing must pause before the paths are asked for. */
	const DEBOUNCE_MS = 150;
	const SEPARATOR = /[\s,]/;
	const uid = $props.id();
	const listId = `${uid}-paths`;

	let input: HTMLInputElement;
	let entries = $state<Entry[]>([]);
	let truncated = $state(false);
	let highlight = $state(-1);
	const open = $derived(entries.length > 0);
	let timer: ReturnType<typeof setTimeout> | undefined;
	// Each ask is numbered; an answer to any but the latest is dropped.
	let asked = 0;

	/** The bounds of the word around the caret: the run of characters that are no separator. */
	function wordAt(text: string, caret: number): { start: number; end: number } {
		let start = caret;
		while (start > 0 && !SEPARATOR.test(text[start - 1])) start--;
		let end = caret;
		while (end < text.length && !SEPARATOR.test(text[end])) end++;
		return { start, end };
	}

	function close() {
		clearTimeout(timer);
		asked++;
		entries = [];
		truncated = false;
		highlight = -1;
	}

	/** Ask for the paths completing what is typed of the word before the caret. */
	async function lookup() {
		const caret = input.selectionStart ?? input.value.length;
		const { start } = wordAt(input.value, caret);
		const prefix = input.value.slice(start, caret);
		if (!prefix) return close();
		const mine = ++asked;
		try {
			const r = await api(`/api/paths?${new URLSearchParams({ prefix })}`);
			const answer = r.ok ? await r.json() : null;
			if (mine !== asked) return;
			entries = Array.isArray(answer?.entries) ? answer.entries : [];
			truncated = answer?.truncated === true;
			highlight = -1;
		} catch {
			// a failed ask shows no list; the box still takes what is typed
			if (mine === asked) entries = [];
		}
	}

	function schedule() {
		clearTimeout(timer);
		timer = setTimeout(() => void lookup(), DEBOUNCE_MS);
	}

	/** Put the entry in place of the word under the caret, the caret after it; a folder lists next. */
	function take(entry: Entry) {
		const caret = input.selectionStart ?? input.value.length;
		const { start, end } = wordAt(input.value, caret);
		const next = input.value.slice(0, start) + entry.path + input.value.slice(end);
		const at = start + entry.path.length;
		input.value = next;
		input.setSelectionRange(at, at);
		value = next;
		if (entry.dir) {
			clearTimeout(timer);
			void lookup();
		} else close();
	}

	function keydown(e: KeyboardEvent) {
		if (!open) return;
		if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
			e.preventDefault();
			const n = entries.length;
			// from none, down is the first and up the last; both wrap round
			if (e.key === 'ArrowDown') highlight = (highlight + 1) % n;
			else highlight = highlight <= 0 ? n - 1 : highlight - 1;
		} else if ((e.key === 'Enter' || e.key === 'Tab') && highlight >= 0) {
			e.preventDefault();
			take(entries[highlight]);
		} else if (e.key === 'Escape') {
			e.preventDefault();
			// the list closes, not the dialog the form may be in
			e.stopPropagation();
			close();
		}
	}

	onDestroy(() => clearTimeout(timer));
</script>

<div class="relative">
	<input
		bind:this={input}
		bind:value
		class={inputClass}
		{id}
		{placeholder}
		autocomplete="off"
		spellcheck="false"
		role="combobox"
		aria-expanded={open}
		aria-controls={listId}
		aria-autocomplete="list"
		aria-activedescendant={open && highlight >= 0 ? `${listId}-${highlight}` : undefined}
		data-testid={testid}
		oninput={schedule}
		onkeydown={keydown}
		onblur={close}
	/>
	{#if open}
		<div
			class="absolute top-full right-0 left-0 z-50 mt-1 rounded border border-line bg-surface py-1 text-sm shadow-lg"
		>
			<ul class="max-h-64 overflow-auto" id={listId} role="listbox" data-testid="touches-paths">
				{#each entries as entry, i (entry.path)}
					<!-- Taken on mousedown, whose default is stopped, so the box keeps focus and its blur
					     does not close the list before the entry is taken. -->
					<li
						id={`${listId}-${i}`}
						role="option"
						tabindex="-1"
						aria-selected={i === highlight}
						class={[
							'cursor-pointer px-3 py-1 font-mono text-xs text-ink hover:bg-raised',
							i === highlight && 'bg-raised',
							entry.dir && 'font-medium'
						]}
						onmousedown={(e) => {
							e.preventDefault();
							if (e.button === 0) take(entry);
						}}
					>
						{entry.path}
					</li>
				{/each}
			</ul>
			{#if truncated}
				<p class="px-3 pt-1 text-xs text-muted">More match: type more of the path.</p>
			{/if}
		</div>
	{/if}
</div>
