<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import NewAdrForm from '$lib/components/NewAdrForm.svelte';
	import { projectState } from '$lib/project.svelte';
	import { projectHref } from '$lib/projectlinks';

	// The ADR made opens in the tab's project (S-0878).
	function opened(path: string) {
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- the path is resolve()d; only ?project= is added
		void goto(projectHref(resolve('/docs/[...path]', { path }), projectState.current));
	}
</script>

<svelte:head><title>New ADR · flaiover</title></svelte:head>
<h1 class="mb-1 text-2xl font-semibold">New architecture decision</h1>
<p class="mb-4 text-sm text-muted">
	One decision per record. Write the context, the decision, its consequences, and what lost. The
	number, the file, its front matter, the row in the index, and the commit are made for you.
</p>
<NewAdrForm oncreated={opened} />
