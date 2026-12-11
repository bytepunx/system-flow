<script lang="ts">
	// A row of tabs over one panel (S-0947), the WAI-ARIA tabs pattern with automatic activation:
	// the selected tab is kept in a search parameter of the page's address, so a reload, back and
	// forward, or a shared link shows the same tab, and the plain address shows the first. A click,
	// Enter, or Space selects a tab; the arrows move to the next or previous tab and wrap, Home and
	// End to the first and last, each selecting it and focusing it. Only the selected tab is in the
	// tab order. The focus ring is the global :focus-visible outline of layout.css.
	import type { Snippet } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';

	let {
		tabs,
		param = 'tab',
		label,
		testid = 'tabs',
		panel,
		onselect
	}: {
		/** The tabs, in order. */
		tabs: { id: string; label: string; testid?: string }[];
		/** The search parameter of the page's address that holds the selected tab. */
		param?: string;
		/** The tab list's accessible name. */
		label: string;
		/** The prefix of the list's, the tabs', and the panel's test IDs. */
		testid?: string;
		/** Renders the selected tab's panel, given its id. */
		panel: Snippet<[string]>;
		/** Called with a tab's id after it is selected. */
		onselect?: (id: string) => void;
	} = $props();

	const uid = $props.id();
	const tabId = (id: string) => `${uid}-tab-${id}`;
	const panelId = `${uid}-panel`;
	const buttons: HTMLButtonElement[] = $state([]);

	// the first tab when the address names none of them
	const selected = $derived.by(() => {
		const named = page.url.searchParams.get(param);
		return (tabs.find((t) => t.id === named) ?? tabs[0])?.id;
	});

	/** Writes the tab into the address, keeping its other parameters and hash; the first tab is
	 * the address without the parameter. */
	function select(id: string) {
		if (id === selected) return;
		const url = new URL(page.url);
		if (id === tabs[0]?.id) url.searchParams.delete(param);
		else url.searchParams.set(param, id);
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- the address already shown, with only its search parameter changed
		void goto(url.pathname + url.search + url.hash, {
			replaceState: true,
			keepFocus: true,
			noScroll: true
		});
		onselect?.(id);
	}

	/** Selects and focuses the tab at index i. */
	function move(i: number) {
		select(tabs[i].id);
		buttons[i]?.focus();
	}

	function keydown(e: KeyboardEvent, i: number) {
		const last = tabs.length - 1;
		if (e.key === 'ArrowRight') move(i === last ? 0 : i + 1);
		else if (e.key === 'ArrowLeft') move(i === 0 ? last : i - 1);
		else if (e.key === 'Home') move(0);
		else if (e.key === 'End') move(last);
		else if (e.key === 'Enter' || e.key === ' ') select(tabs[i].id);
		else return;
		e.preventDefault();
	}
</script>

<div
	role="tablist"
	aria-label={label}
	class="flex gap-1 border-b border-line"
	data-testid="{testid}-list"
>
	{#each tabs as t, i (t.id)}
		<button
			bind:this={buttons[i]}
			type="button"
			role="tab"
			id={tabId(t.id)}
			aria-selected={t.id === selected}
			aria-controls={panelId}
			tabindex={t.id === selected ? 0 : -1}
			class="-mb-px border-b-2 px-3 py-2 text-sm whitespace-nowrap {t.id === selected
				? 'border-primary font-medium text-ink'
				: 'border-transparent text-muted hover:text-ink'}"
			data-testid={t.testid ?? `${testid}-tab-${t.id}`}
			onclick={() => select(t.id)}
			onkeydown={(e) => keydown(e, i)}>{t.label}</button
		>
	{/each}
</div>
{#if selected}
	<div
		role="tabpanel"
		id={panelId}
		aria-labelledby={tabId(selected)}
		tabindex="0"
		class="pt-4"
		data-testid="{testid}-panel"
	>
		{@render panel(selected)}
	</div>
{/if}
