<script lang="ts">
	// Free text from flai, a status, a why, or an error, with each log path it names as a LogLink to
	// the log page and the rest as text (S-0785), so no message leaves the operator a path to open in
	// a shell; and each artifact ID in the rest as an IdLink to where it leads (S-1049). Which paths
	// are log paths is splitLogPaths', and which words are IDs is splitIds', so a log path that holds
	// an ID stays one log link. With newTab each link opens in a new tab, for text beside a form
	// (S-1084).
	import IdLink from '$lib/components/IdLink.svelte';
	import LogLink from '$lib/components/LogLink.svelte';
	import { splitIds } from '$lib/idlinks';
	import { splitLogPaths } from '$lib/logs';

	let {
		text,
		newTab = false
	}: {
		/** The text as flai gives it. */
		text: string;
		/** Whether each link opens in a new tab, so that the page it is on keeps what was typed. */
		newTab?: boolean;
	} = $props();

	const parts = $derived(splitLogPaths(text));
</script>

<span data-testid="log-text"
	>{#each parts as p, i (i)}{#if 'path' in p}<LogLink
				path={p.path}
				{newTab}
			/>{:else}{#each splitIds(p.text) as r, j (j)}{#if r.link}<IdLink
						id={r.link.id}
						{newTab}
					/>{:else}{r.text}{/if}{/each}{/if}{/each}</span
>
