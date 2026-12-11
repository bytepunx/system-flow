<script lang="ts">
	// The document editor in a dialog over the current page (S-0378): whatever openEditor names
	// opens here, at its line and on its story's branch, so a link in a report, a refusal, or a
	// thread is fixed without leaving the page. Mounted once, in the layout.
	import { onMount } from 'svelte';
	import DocEditor from '$lib/components/DocEditor.svelte';
	import { closeEditor, editorState } from '$lib/editor.svelte';
	import { docDraftKey, type Saved } from '$lib/edit';
	import { dropDraft } from '$lib/formdraft';
	import { holdReload } from '$lib/reloadhold';

	const target = $derived(editorState.target);
	onMount(() => holdReload(() => !!target && editorState.dirty));

	// Ask before closing over unsaved text, as the /edit page asks before leaving. Closing with them
	// discards them, kept draft included (S-0871); a reload keeps the draft.
	function close() {
		if (editorState.dirty) {
			if (!confirm('Close without saving your changes?')) return;
			if (target) dropDraft(docDraftKey(target.path, target.story));
		}
		closeEditor();
	}

	function saved(s: Saved) {
		target?.onsaved?.(s);
	}
</script>

<svelte:window
	onkeydown={(e) => {
		if (target && e.key === 'Escape') close();
	}}
	onbeforeunload={(e) => {
		if (target && editorState.dirty) e.preventDefault();
	}}
/>

{#if target}
	<div
		class="fixed inset-0 z-50 flex items-start justify-center bg-ink/40 p-4"
		role="presentation"
		onclick={(e) => {
			if (e.target === e.currentTarget) close();
		}}
	>
		<div
			class="relative max-h-[calc(100vh-2rem)] w-full max-w-6xl overflow-y-auto rounded-lg border border-line bg-ground p-5 text-ink shadow-lg"
			role="dialog"
			aria-modal="true"
			aria-label="Edit {target.path}"
		>
			<button
				type="button"
				class="absolute top-3 right-3 rounded border border-line px-2 py-1 text-xs text-muted hover:text-ink"
				onclick={close}>Close</button
			>
			{#key `${target.path}|${target.story ?? ''}`}
				<DocEditor
					path={target.path}
					line={target.line}
					story={target.story}
					ondirty={(d) => (editorState.dirty = d)}
					onsaved={saved}
				/>
			{/key}
		</div>
	</div>
{/if}
