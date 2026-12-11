<script lang="ts">
	// /edit/<path>?line=&story=: the editor for one document (ADR-0023, S-0040), at a line and on a
	// story's branch when the link names them (S-0378).
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { beforeNavigate } from '$app/navigation';
	import DocEditor from '$lib/components/DocEditor.svelte';
	import { docDraftKey } from '$lib/edit';
	import { dropDraft } from '$lib/formdraft';
	import { holdReload } from '$lib/reloadhold';

	const path = $derived(page.params.path ?? '');
	const line = $derived(Number(page.url.searchParams.get('line')) || undefined);
	const story = $derived(page.url.searchParams.get('story') || undefined);
	let dirty = $state(false);
	onMount(() => holdReload(() => dirty));

	// Ask before leaving unsaved text, inside the app and out of it. Leaving the app, as a reload
	// does, asks through the browser and keeps the draft (S-0871); leaving inside it discards it.
	beforeNavigate((nav) => {
		if (!dirty) return;
		if (nav.type === 'leave') nav.cancel();
		else if (confirm('Leave without saving your changes?')) dropDraft(docDraftKey(path, story));
		else nav.cancel();
	});
</script>

<svelte:window
	onbeforeunload={(e) => {
		if (dirty) e.preventDefault();
	}}
/>
<svelte:head><title>Edit {path.split('/').pop()} · flaiover</title></svelte:head>

{#if path}
	<DocEditor {path} {line} {story} ondirty={(d) => (dirty = d)} />
{:else}
	<p class="text-sm text-muted">No document given.</p>
{/if}
