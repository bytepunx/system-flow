<script lang="ts">
	// A repository the host offers for import, picked in the switcher (S-0098). It is not a
	// system-flow project yet, so there is no board or inbox to show: this asks whether to import it.
	// Declining is not remembered, so picking it again asks again. Importing runs flai import
	// --formula on the host, which commits the import untested and starts the import formula's story,
	// which checks it and runs its tests, in the project it became; then this switches to it.
	// That story links its item page in the new project once the project has connected (S-1054),
	// and is text until then.
	import { onDestroy, onMount } from 'svelte';
	import { api } from '$lib/api';
	import { idHref } from '$lib/idlinks';
	import { projectHref } from '$lib/projectlinks';
	import { projectState, type Project } from '$lib/project.svelte';
	import { readNdjson } from '$lib/review';

	let { project }: { project: Project } = $props();

	type TestCommand = { name: string; dir: string; command: string[] };
	type TestResult = TestCommand & {
		ok: boolean;
		exit_code: number;
		seconds: number;
		output: string;
	};
	type Preview = {
		analysis?: { root?: string };
		plan?: { projects?: { name: string; kind: string; path: string }[] };
		tests?: TestCommand[];
		tests_from?: string;
	};
	type Result = {
		key?: string;
		commit?: { tests?: TestResult[]; committed?: boolean; commit?: string; reason?: string };
		formula?: { story?: string };
	};

	let preview = $state<Preview | null>(null);
	let previewError = $state<string | null>(null);
	let declined = $state(false);
	let busy = $state(false);
	let steps = $state<string[]>([]);
	let result = $state<Result | null>(null);
	let committed = $state(false);
	let error = $state<string | null>(null);
	let opening = $state(false);

	onMount(async () => {
		try {
			const r = await api('/api/import');
			const body = await r.json();
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			preview = body as Preview;
		} catch (e) {
			previewError = e instanceof Error ? e.message : String(e);
		}
	});

	// what became of the import stays on the screen after flai serve stops offering the repository
	onDestroy(() => {
		if (projectState.hold?.key === project.key) projectState.hold = null;
	});

	async function importIt() {
		projectState.hold = project;
		busy = true;
		error = null;
		steps = [];
		try {
			const r = await api('/api/import', { method: 'POST' });
			await readNdjson(r, (line) => {
				if (line.event === 'progress') steps = [...steps, String(line.msg)];
				else if (line.event === 'done') {
					result = line.result as Result;
					committed = line.committed === true;
				} else if (line.event === 'error') error = String(line.error);
			});
			if (!result && !error) error = 'the import ended without an answer; look on the host';
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			busy = false;
		}
		if (result && committed) await open();
	}

	/** Whether flai serve serves the project, no longer a repository offered for import, connected. */
	function connected(key: string): boolean {
		return projectState.list.some((p) => p.key === key && !p.candidate && p.connected);
	}

	// flai serve serves the imported repository as a project within a second or two: wait for its
	// connection, then show it.
	async function open() {
		const key = result?.key;
		if (!key) return;
		opening = true;
		for (let i = 0; i < 30; i++) {
			await projectState.refresh();
			if (connected(key)) {
				projectState.pick(key);
				return;
			}
			await new Promise((r) => setTimeout(r, 500));
		}
		opening = false;
		error = `the project ${key} has not connected yet; pick it in the switcher once it does`;
	}

	const failed = $derived((result?.commit?.tests ?? []).filter((t) => !t.ok));
	// Where the import formula's story leads in the new project; undefined until that project has
	// connected, or when the import made no story.
	const storyHref = $derived.by(() => {
		const story = result?.formula?.story;
		const key = result?.key;
		const target = story && idHref(story);
		return target && key && connected(key) ? projectHref(target, key) : undefined;
	});
</script>

<section class="max-w-2xl" data-testid="import-prompt">
	<h1 class="text-2xl font-semibold">{project.name}</h1>
	<p class="mt-2 text-ink-soft">
		{result
			? 'Imported into system-flow'
			: 'This repository is not a system-flow project yet'}{preview?.analysis?.root
			? ` (${preview.analysis.root})`
			: ''}.
	</p>

	{#if result}
		{#if committed}
			<p class="mt-4" data-testid="import-done">
				Imported and committed as <code>{result.commit?.commit}</code>.
				{#if result.formula?.story}
					<!-- eslint-disable svelte/no-navigation-without-resolve -- idHref resolve()s the page; only ?project= is added -->
					<code
						>{#if storyHref}<a
								class="font-mono underline"
								href={storyHref}
								data-testid="id-link"
								data-id={result.formula.story}>{result.formula.story}</a
							>{:else}{result.formula.story}{/if}</code
					>
					<!-- eslint-enable svelte/no-navigation-without-resolve -->
					checks it and runs its tests.
				{/if}
				{opening ? 'Opening it…' : ''}
			</p>
		{:else}
			<div
				class="mt-4 rounded border border-warn bg-warn-soft p-3"
				data-testid="import-not-committed"
			>
				<p class="font-medium">Imported, but not committed: a test failed.</p>
				<p class="mt-1 text-sm">
					The standard's files are in the repository, uncommitted. Fix what failed, then commit them
					there. The repository is a project from now on either way.
				</p>
			</div>
			{#each failed as t (t.name)}
				<h2 class="mt-4 font-medium">{t.name} failed (exit {t.exit_code})</h2>
				<pre class="mt-1 max-h-72 overflow-auto rounded bg-surface p-2 text-xs">{t.output}</pre>
			{/each}
			<button
				type="button"
				class="mt-4 rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
				disabled={opening}
				onclick={open}>{opening ? 'Opening…' : 'Open the project'}</button
			>
		{/if}
	{:else if declined}
		<p class="mt-4" data-testid="import-declined">
			Not imported. There is nothing to show for it until it is: select a different project in the
			switcher above.
		</p>
		<button
			type="button"
			class="mt-3 rounded border border-line-strong px-3 py-1"
			onclick={() => (declined = false)}>Import it after all</button
		>
	{:else}
		<p class="mt-4">Import it into system-flow? flai on the host will:</p>
		<ul class="mt-2 list-disc pl-6 text-sm">
			<li>add the standard's folders and files to it, overwriting nothing that is there;</li>
			<li>commit the import, before any test runs;</li>
			<li>
				start a story in the new project that runs <code>flai check --strict</code> and
				{#if previewError}
					the tests it finds (it could not say which: {previewError}).
				{:else if !preview}
					the tests it finds…
				{:else if (preview.tests ?? []).length === 0}
					its tests: none were found, so it runs the check alone.
				{:else}
					{preview.tests_from === 'host' ? 'the checks this host names' : 'its tests'}:
					{#each preview.tests ?? [] as t, i (t.name)}{i > 0 ? ', ' : ''}<code>{t.name}</code
						>{/each}.
				{/if}
			</li>
		</ul>
		<p class="mt-2 text-sm text-muted">
			The repository must have no uncommitted changes; the commit holds the import and nothing else.
		</p>
		{#if steps.length}
			<ul class="mt-4 text-sm" data-testid="import-steps">
				{#each steps as s, i (i)}<li>{s}</li>{/each}
			</ul>
		{/if}
		<div class="mt-4 flex gap-2">
			<button
				type="button"
				class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
				disabled={busy}
				onclick={importIt}>{busy ? 'Importing…' : 'Import'}</button
			>
			<button
				type="button"
				class="rounded border border-line-strong px-3 py-1"
				disabled={busy}
				onclick={() => (declined = true)}>Not now</button
			>
		</div>
	{/if}
	{#if error}
		<p class="mt-4 text-danger" role="alert">{error}</p>
	{/if}
</section>
