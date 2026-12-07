<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import NewItemForm from '$lib/components/NewItemForm.svelte';
	import { projectState } from '$lib/project.svelte';
	import { projectHref } from '$lib/projectlinks';

	const initialType = $derived(page.url.searchParams.get('type') === 'epic' ? 'epic' : 'story');
	// The board's lane menu opens this page with the lane it was opened on (S-0167); the form starts
	// an item there when it can start in that lane.
	const initialLane = $derived(page.url.searchParams.get('status') ?? '');
	// An item page's New link opens this page with the epic of the story it was on (S-0171).
	const initialParent = $derived(page.url.searchParams.get('parent') ?? '');

	// The item made opens in the tab's project (S-0878).
	function opened(id: string) {
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- the path is resolve()d; only ?project= is added
		void goto(projectHref(resolve('/items/[id]', { id }), projectState.current));
	}
</script>

<svelte:head><title>New · flaiover</title></svelte:head>
<h1 class="mb-1 text-2xl font-semibold">New epic or story</h1>
<p class="mb-4 text-sm text-muted">
	Write what it is for. The ID, the file, its front matter, the link in its epic, and the commit are
	made for you. Tasks are written by the agent that pulls the story.
</p>
<NewItemForm {initialType} {initialLane} {initialParent} oncreated={opened} />
