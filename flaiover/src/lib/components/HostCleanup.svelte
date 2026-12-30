<script lang="ts">
	// Clean up (ADR-0393 item 6, I-0495): what flai host prune --dry-run would remove, the
	// flaiover images the dashboard does not run, the agent images no served project needs, and
	// finished stories' agent cache folders, each with what it is and its size, and their total.
	// Listing is a read under no host action; Remove runs flai host prune, under the host host
	// action, after one confirmation; while that is off, HostActionNotice offers its Turn on, and
	// the panel lists again once it passes. flai lists again and removes what is left over then,
	// so the page shows its report, what went and why anything did not, and lists again.
	// A folder's story links its item page in the project the folder belongs to (S-1054): flai names
	// that project by its root folder, whose key the served projects in GET /api/settings give, read
	// once a folder with a story to link is listed. The story stays text when flai marks it gone, or
	// when the project's key is not known, as when the settings cannot be read.
	import { api } from '$lib/api';
	import { idHref } from '$lib/idlinks';
	import { projectHref } from '$lib/projectlinks';
	import type { SettingsView } from '$lib/settings';
	import { onMount } from 'svelte';
	import HostActionNotice from './HostActionNotice.svelte';

	type Kind = 'flaiover-image' | 'agent-image' | 'cache-folder';
	type Item = {
		kind: Kind;
		id?: string;
		names?: string[];
		path?: string;
		project?: string;
		story?: string;
		story_status?: string;
		size: number;
		removed?: boolean;
		error?: string;
	};
	type Report = { items: Item[]; size: number; removed: number; failed: number };
	type View = Report & { host_enabled: boolean; reason?: string };

	const PURPOSE =
		"Flaiover images the dashboard does not run, agent images no served project needs, and finished stories' agent cache folders, as flai host prune --dry-run lists them.";
	const OFF = 'Turning it on lets this page remove them.';
	const KINDS: { kind: Kind; label: string }[] = [
		{ kind: 'flaiover-image', label: 'Flaiover images' },
		{ kind: 'agent-image', label: 'Agent images' },
		{ kind: 'cache-folder', label: 'Agent cache folders' }
	];

	let view = $state<View | null>(null);
	let loadFailed = $state<string | null>(null);
	let busy = $state(false);
	let confirming = $state(false);
	let report = $state<Report | null>(null);
	let failed = $state<string | null>(null);
	// The key of each project flai serve serves, by its root folder; empty until read, or when the
	// read fails.
	let keys = $state<Record<string, string>>({});
	let keysAsked = false;

	const groups = $derived(KINDS.map(group).filter((g) => g.items.length));
	const removed = $derived(report?.items.filter((i) => i.removed) ?? []);
	const kept = $derived(report?.items.filter((i) => i.removed === false) ?? []);

	function group(k: { kind: Kind; label: string }) {
		return { ...k, items: (view?.items ?? []).filter((i) => i.kind === k.kind) };
	}

	// n bytes in decimal units, as Docker and flai host prune show sizes.
	function bytes(n: number): string {
		if (n < 1000) return `${n} B`;
		const units = ['kB', 'MB', 'GB', 'TB'];
		let v = n / 1000;
		let i = 0;
		while (v >= 1000 && i < units.length - 1) {
			v /= 1000;
			i++;
		}
		return `${v.toFixed(1)} ${units[i]}`;
	}

	function count(n: number): string {
		return `${n} ${n === 1 ? 'item' : 'items'}`;
	}

	// An image's short ID and names, or a folder's path.
	function name(i: Item): string {
		if (i.kind === 'cache-folder') return i.path ?? '';
		const id = (i.id ?? '').replace(/^sha256:/, '').slice(0, 12);
		return i.names?.length ? `${id} ${i.names.join(', ')}` : id;
	}

	// Whether something else says what it is: an image with no name is untagged; a folder has its
	// story and status.
	function noted(i: Item): boolean {
		return i.kind === 'cache-folder' ? !!(i.story || i.story_status) : !i.names?.length;
	}

	const rootOf = (path: string) => path.replace(/\/+$/, '');

	// Whether an item is a folder whose story may link: it names its story and project, and flai
	// does not mark the story gone.
	function linkable(i: Item): boolean {
		return i.kind === 'cache-folder' && !!i.story && !!i.project && i.story_status !== 'gone';
	}

	// Where a folder's story leads in its project; undefined when it may not link, or the project's
	// key is not known.
	function storyHref(i: Item): string | undefined {
		if (!linkable(i) || !i.story || !i.project) return undefined;
		const key = keys[rootOf(i.project)];
		const target = idHref(i.story);
		return key && target ? projectHref(target, key) : undefined;
	}

	function summary(r: Report): string {
		const not = r.failed ? `; ${r.failed} not removed` : '';
		return `Removed ${r.removed} of ${count(r.items.length)}${not}.`;
	}

	function confirmText(n: number): string {
		return `Remove these ${count(n)}? flai lists again first and keeps anything that came into use since; what it removes cannot be brought back from here.`;
	}

	async function load() {
		try {
			const r = await api('/api/prune');
			const body = await r.json().catch(() => ({}));
			if (!r.ok) {
				loadFailed = body.error ?? r.statusText;
				return;
			}
			const items: Item[] = body.items ?? [];
			view = { ...body, items };
			loadFailed = null;
			void loadKeys(items);
		} catch {
			loadFailed = 'Could not reach the dashboard.';
		}
	}

	// The served projects' keys by their roots, read once a listed folder's story may link; a failed
	// read leaves every story as text.
	async function loadKeys(items: Item[]) {
		if (keysAsked || !items.some(linkable)) return;
		keysAsked = true;
		try {
			const r = await api('/api/settings');
			if (!r.ok) return;
			const body: SettingsView = await r.json();
			const served = body.host?.projects?.served ?? [];
			keys = Object.fromEntries(served.map((p) => [rootOf(p.root), p.key]));
		} catch {
			// the stories stay text
		}
	}

	// The first click asks; the confirmation's button runs the removal.
	async function remove() {
		if (busy) return;
		report = null;
		failed = null;
		if (!confirming) {
			confirming = true;
			return;
		}
		confirming = false;
		busy = true;
		try {
			const r = await api('/api/prune', { method: 'POST' });
			const body = await r.json().catch(() => ({}));
			if (!r.ok) {
				failed = body.error ?? r.statusText;
				return;
			}
			const items: Item[] = body.items ?? [];
			report = { ...body, items };
			void loadKeys(items);
			await load();
		} catch {
			failed = 'Could not reach the dashboard.';
		} finally {
			busy = false;
		}
	}

	onMount(() => {
		void load();
	});
</script>

<!-- eslint-disable svelte/no-navigation-without-resolve -- idHref resolve()s the page; only ?project= is added -->
{#snippet story(i: Item)}
	{@const href = storyHref(i)}
	{#if href}
		<a class="font-mono underline" {href} data-testid="id-link" data-id={i.story}>{i.story}</a>
	{:else}
		{i.story}
	{/if}
{/snippet}
<!-- eslint-enable svelte/no-navigation-without-resolve -->

<!-- What else says what it is: an image with no name is untagged; a folder's story and status. -->
{#snippet note(i: Item)}
	{#if i.kind !== 'cache-folder'}
		{i.names?.length ? '' : 'untagged'}
	{:else if i.story}
		{@render story(i)}{i.story_status ? `, ${i.story_status}` : ''}
	{:else}
		{i.story_status ?? ''}
	{/if}
{/snippet}

<!-- The item in one line, for the report. -->
{#snippet what(i: Item)}
	{#if !noted(i)}
		{name(i)}
	{:else if i.kind === 'cache-folder'}
		{name(i)} ({@render note(i)})
	{:else}
		{name(i)} {@render note(i)}
	{/if}
{/snippet}

<div
	class="mt-4 max-w-3xl rounded border border-line bg-surface p-4 text-sm"
	data-testid="host-cleanup"
>
	<h2 class="font-semibold text-ink">Clean up</h2>
	<p class="mt-1 text-xs text-muted">{PURPOSE}</p>

	{#if report}
		<div class="mt-2" role="status" data-testid="host-cleanup-report">
			<p class={report.failed ? 'text-warn' : 'text-good'}>{summary(report)}</p>
			{#if removed.length}
				<ul class="mt-1" aria-label="Removed" data-testid="host-cleanup-removed">
					{#each removed as i, n (n)}
						<li class="py-0.5">{@render what(i)} removed</li>
					{/each}
				</ul>
			{/if}
			{#if kept.length}
				<ul class="mt-1" aria-label="Not removed" data-testid="host-cleanup-kept">
					{#each kept as i, n (n)}
						<li class="py-0.5 text-warn">
							{@render what(i)} not removed: {i.error ?? 'no reason given'}
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	{/if}
	{#if failed}
		<p class="mt-2 text-warn" role="status" data-testid="host-cleanup-failed">{failed}</p>
	{/if}

	{#if loadFailed}
		<p class="mt-2 text-warn" data-testid="host-cleanup-unreachable">{loadFailed}</p>
	{:else if !view}
		<p class="mt-2 text-muted">Loading…</p>
	{:else if view.reason}
		<p class="mt-2 text-muted" data-testid="host-cleanup-none">
			Nothing can be listed: {view.reason}.
		</p>
	{:else if !view.items.length}
		<p class="mt-2 text-muted" data-testid="host-cleanup-empty">Nothing is left over to remove.</p>
	{:else}
		{#each groups as g (g.kind)}
			<h3 class="mt-3 text-xs text-muted">{g.label}</h3>
			<ul class="mt-1" aria-label={g.label} data-testid={`host-cleanup-${g.kind}`}>
				{#each g.items as i, n (n)}
					<li class="flex items-baseline gap-2 py-0.5" data-testid="host-cleanup-item">
						<span class="min-w-0 truncate font-mono" title={i.id ?? i.path}>{name(i)}</span>
						<span class="text-muted">{@render note(i)}</span>
						<span class="ml-auto shrink-0 tabular-nums">{bytes(i.size)}</span>
					</li>
				{/each}
			</ul>
		{/each}
		<p class="mt-2" data-testid="host-cleanup-total">
			{count(view.items.length)}, {bytes(view.size)} in all.
		</p>

		{#if confirming}
			<p class="mt-2 text-warn" role="alert" data-testid="host-cleanup-confirm">
				{confirmText(view.items.length)}
				<button
					type="button"
					class="ml-1 rounded border border-warn px-2 py-0.5"
					onclick={remove}
					data-testid="host-cleanup-confirm-yes">Remove {count(view.items.length)}</button
				>
				<button
					type="button"
					class="ml-1 rounded border border-line px-2 py-0.5 text-ink"
					onclick={() => (confirming = false)}>Cancel</button
				>
			</p>
		{/if}

		{#if view.host_enabled}
			<p class="mt-3">
				<button
					type="button"
					class="rounded border border-warn px-2 py-1 text-warn disabled:opacity-60"
					onclick={remove}
					disabled={busy || confirming}
					data-testid="host-cleanup-remove">{busy ? 'Removing…' : 'Remove'}</button
				>
			</p>
		{:else}
			<div class="mt-3" data-testid="host-cleanup-off">
				<HostActionNotice action="host" what={OFF} onturnedon={() => void load()} />
			</div>
		{/if}
	{/if}
</div>
