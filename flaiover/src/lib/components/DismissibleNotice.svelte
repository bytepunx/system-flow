<script lang="ts">
	// A banner an action leaves on the page until the next one (S-0151): what happened, and a
	// right-aligned X that dismisses it. The caller holds the text and clears it on ondismiss, so
	// the next action's notice shows again. Notices that show state, not an action's outcome, are
	// not dismissible and do not use this. A time flai names in its answer shows in the local zone,
	// and a log path it names is a link to the log page (S-0785). Each artifact ID in the rest is an
	// IdLink to where it leads (S-1049), split last, after the times and the files, so a log path or
	// a repository file that holds an ID keeps its own link.
	import { localTimes } from '$lib/localtime';
	import { splitIds } from '$lib/idlinks';
	import { linkSegments, type LinkOptions } from '$lib/filelinks';
	import { splitLogPaths } from '$lib/logs';
	import IdLink from './IdLink.svelte';
	import LogLink from './LogLink.svelte';

	let {
		text,
		ondismiss,
		class: classes = '',
		role = 'status',
		testid,
		links
	}: {
		text: string;
		ondismiss: () => void;
		/** The banner's border, colours, spacing, and size. */
		class?: string;
		role?: 'status' | 'alert';
		/** Set on the text, so that its textContent is the notice without the X. */
		testid?: string;
		/** Given, each repository file the text names opens in the editor at its line, on this story's branch (S-0378). */
		links?: LinkOptions;
	} = $props();
</script>

{#snippet ids(plain: string)}{#each splitIds(plain) as r, j (j)}{#if r.link}<IdLink
				id={r.link.id}
			/>{:else}{r.text}{/if}{/each}{/snippet}

<div class="flex items-start gap-2 {classes}" {role}>
	<p class="min-w-0 flex-1" data-testid={testid}>
		{#each splitLogPaths(text) as seg, l (l)}{#if 'path' in seg}<LogLink
					path={seg.path}
				/>{:else if links}{#each linkSegments(localTimes(seg.text), links) as s, i (i)}{#if s.edit}<button
							type="button"
							class="cursor-pointer underline"
							aria-label={s.edit.label}
							title={s.edit.label}
							onclick={s.edit.open}>{s.text}</button
						>{:else}{@render ids(s.text)}{/if}{/each}{:else}{@render ids(
					localTimes(seg.text)
				)}{/if}{/each}
	</p>
	<button
		type="button"
		class="shrink-0 cursor-pointer px-1 leading-none opacity-70 hover:opacity-100"
		aria-label="Dismiss"
		title="Dismiss"
		data-testid="dismiss"
		onclick={ondismiss}><span aria-hidden="true">✕</span></button
	>
</div>
