<script lang="ts">
	// One artifact ID as a link to where it leads in the dashboard (S-1048), with the project this
	// tab views, in the mono, underlined style of the dashboard's other ID links; a value that is no
	// artifact ID is drawn as plain text. With newTab the link opens in a new tab (S-1084).
	import { idHref } from '$lib/idlinks';
	import { projectHref } from '$lib/projectlinks';
	import { projectState } from '$lib/project.svelte';

	let {
		id,
		label = '',
		class: classes = '',
		newTab = false
	}: {
		/** The artifact ID: an epic, story, task, thread, conversation, ADR, issue, or digest entry. */
		id: string;
		/** What the link says in place of the ID. */
		label?: string;
		/** The link's classes, added to its own. */
		class?: string;
		/** Whether the link opens in a new tab, so that the page it is on keeps what was typed. */
		newTab?: boolean;
	} = $props();

	const target = $derived(idHref(id));
	const href = $derived(target && projectHref(target, projectState.current));
</script>

<!-- eslint-disable svelte/no-navigation-without-resolve -- idHref resolve()s the page; only ?project= is added -->
{#if href}<a
		class="font-mono underline {classes}"
		{href}
		target={newTab ? '_blank' : undefined}
		rel={newTab ? 'noopener' : undefined}
		data-testid="id-link"
		data-id={id}>{label || id}</a
	>{:else}{label || id}{/if}
<!-- eslint-enable svelte/no-navigation-without-resolve -->
