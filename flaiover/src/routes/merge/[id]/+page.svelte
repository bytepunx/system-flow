<script lang="ts">
	// /merge/<id>: a story's rebase merge (S-1028, ADR-0400), flai's merge.status through GET
	// /api/merge/[id], shown as the Template upgrade page shows a session. A line names the story,
	// linking its item and review pages, the round, main's commit the rebase replays onto, and the
	// story's commit whose replay stopped. The merge's conflicting files are in UpgradeRail beside the
	// file in view, UpgradeFile, read from GET /api/merge/[id]/file on choosing it, the first file with
	// a block open chosen on arrival, else the first pending, else the first; all three name the sides
	// as main and the story (STORY_SIDES). Each block takes Discuss, Restore original, and Approve
	// through POST /api/merge/[id]/block, whose answer is the file and the status after it, and the
	// page says how many blocks wait for the operator. There is no Start, Accept, Finish, or Abandon:
	// flai starts a merge, approves a file once none of its blocks is open, and continues the rebase
	// once every file is (ADR-0400 §4). While no merge is open the page says so, the story it names
	// a link (S-1054); the heading's story stays text, as it names this page. With the rebase-merge
	// host action off, as the status says or a write's 403 finds, the blocks' writes are disabled and
	// a notice names the action and links the Features page, with a 403's refusal drawn by Refusal,
	// its Turn on reading the status again once it passes (S-1036); a 501 draws UpgradeNotice (S-1038).
	// The page follows flai serve's upgrade notices for its own story only, the merge listener of
	// listen(): each reads the status again, and the file in view again when the notice names it or
	// names no file. A reconnection, which the events stream tells as a change of the project, reads
	// both again.
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { onMount, untrack } from 'svelte';
	import type { RunEnd } from '$lib/actions';
	import { api } from '$lib/api';
	import { listen } from '$lib/events';
	import { needOf, type FlaiNeed } from '$lib/flaineed';
	import IdLink from '$lib/components/IdLink.svelte';
	import LogText from '$lib/components/LogText.svelte';
	import Refusal from '$lib/components/Refusal.svelte';
	import UpgradeNotice from '$lib/components/UpgradeNotice.svelte';
	import UpgradeFile from '$lib/components/UpgradeFile.svelte';
	import UpgradeRail from '$lib/components/UpgradeRail.svelte';
	import {
		MERGE_ACTION,
		openBlocks,
		waitingFiles,
		type MergeBlockDone,
		type MergeFile,
		type MergeStatus,
		type MergeView
	} from '$lib/merge';
	import { refusalOf, type Refusal as HostRefusal } from '$lib/refusal';
	import { STORY_SIDES, type BlockAction, type UpgradeBlock } from '$lib/upgrade';

	const id = $derived(page.params.id ?? '');

	let data = $state<MergeStatus | null>(null);
	let error = $state<string | null>(null);
	// The host's flai answered 501: what it cannot do yet.
	let tooOld = $state<FlaiNeed | null>(null);
	const CANNOT: FlaiNeed = { what: "show a story's rebase merge" };
	// A write was refused with 403: flai's refusal, with the actions that resolve it.
	let refused = $state<HostRefusal | null>(null);
	// Whether a block's write is under way, disabling every other block's.
	let busy = $state(false);
	// Whether the rebase-merge host action is on, as the status read last said, or a write found.
	let hostOn = $state(true);

	// The file in view: its path, chosen in the rail, and what merge.file answered for it.
	let selected = $state<string | undefined>(undefined);
	let file = $state<MergeFile | null>(null);
	let fileError = $state<string | null>(null);

	// Each read's number, so that an answer to an older read never replaces a newer one's.
	let statusRead = 0;
	let fileRead = 0;

	const merge = $derived(data?.merge ?? null);
	const waiting = $derived(data ? openBlocks(data) : 0);
	const waitingIn = $derived(data ? waitingFiles(data).length : 0);
	const features = resolve('/settings/[page]', { page: 'features' });
	const itemPage = $derived(resolve('/items/[id]', { id }));
	const reviewPage = $derived(resolve('/review/[id]', { id }));
	const json = { 'content-type': 'application/json' };

	const errorText = (e: unknown) => (e instanceof Error ? e.message : String(e));
	const short = (commit: string) => commit.slice(0, 7);
	const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

	/** Reads the story's merge status; a failed read keeps what was last shown. */
	async function loadStatus() {
		const n = ++statusRead;
		try {
			const r = await api(`/api/merge/${encodeURIComponent(id)}`);
			const body = await r.json().catch(() => ({}));
			if (n !== statusRead) return;
			if (r.status === 501) {
				tooOld = needOf(body) ?? CANNOT;
				return;
			}
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			tooOld = error = null;
			hostOn = (body as MergeView).enabled !== false;
			take(body as MergeStatus);
		} catch (e) {
			if (n === statusRead) error = `Could not read the rebase merge of ${id}: ${errorText(e)}`;
		}
	}

	/**
	 * Shows a status: with a merge, the file in view stays in view while the merge holds it, else the
	 * first file with a block open, else the first pending, else the first, is chosen and read; with
	 * none, no file is in view.
	 */
	function take(status: MergeStatus) {
		statusRead++;
		data = status;
		const files = status.merge?.files ?? [];
		if (selected && files.some((f) => f.path === selected)) return;
		const next =
			waitingFiles(status)[0] ?? (files.find((f) => f.status === 'pending') ?? files[0])?.path;
		if (next) choose(next);
		else {
			fileRead++;
			selected = undefined;
			file = fileError = null;
		}
	}

	/** Puts a file in view and reads it. */
	function choose(path: string) {
		if (path !== selected) file = null;
		selected = path;
		void loadFile(path);
	}

	/** Reads the file in view; a failed read says why in its place. */
	async function loadFile(path: string) {
		const n = ++fileRead;
		try {
			const r = await api(
				`/api/merge/${encodeURIComponent(id)}/file?path=${encodeURIComponent(path)}`
			);
			const body = await r.json().catch(() => ({}));
			if (n !== fileRead) return;
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			file = body as MergeFile;
			fileError = null;
		} catch (e) {
			if (n === fileRead) fileError = `Could not read ${path}: ${errorText(e)}`;
		}
	}

	/**
	 * Asks merge.block for an action on a block of a file, say with its text. Its answer's file and
	 * status are shown unless a newer read of either began meanwhile. A 403 shows the host action off
	 * and resolves, the block then saying so; another refusal rejects with flai's words, which the
	 * block shows.
	 */
	async function blockAction(
		path: string,
		block: UpgradeBlock,
		action: BlockAction,
		text?: string
	) {
		const [sn, fn] = [statusRead, fileRead];
		busy = true;
		try {
			const body = { path, block: block.id, action, ...(text === undefined ? {} : { text }) };
			const r = await api(`/api/merge/${encodeURIComponent(id)}/block`, {
				method: 'POST',
				headers: json,
				body: JSON.stringify(body)
			});
			const got = await r.json().catch(() => ({}));
			if (r.ok) {
				const done = got as MergeBlockDone;
				refused = null;
				hostOn = true;
				if (fn === fileRead && selected === path) {
					fileRead++;
					file = done.file;
					fileError = null;
				}
				if (sn === statusRead) take(done.status);
				return;
			}
			if (r.status === 501) {
				tooOld = needOf(got) ?? CANNOT;
				return;
			}
			if (r.status === 403) {
				refused = refusalOf(got, r.statusText);
				hostOn = false;
				return;
			}
			throw new Error(got.error ?? r.statusText);
		} finally {
			busy = false;
		}
	}

	/** A refusal's action ended: once it passes, as a Turn on does, the status is read again. */
	function turnedOn(_action: unknown, end: RunEnd) {
		if (end.state !== 'passed') return;
		refused = null;
		hostOn = true;
		void loadStatus();
	}

	// Another story's merge: forget what this page showed and read the new story's.
	$effect(() => {
		void id;
		untrack(() => {
			statusRead++;
			fileRead++;
			data = file = error = fileError = tooOld = refused = null;
			selected = undefined;
			hostOn = true;
			void loadStatus();
		});
	});

	onMount(() =>
		listen({
			// the story's merge started, a file was written, approved, or had a block decided, or it ended
			merge: (notice) => {
				if (notice.story !== id) return;
				void loadStatus();
				if (selected && (!notice.path || notice.path === selected)) void loadFile(selected);
			},
			// a reconnection, which may have missed notices
			change: (_path, kind) => {
				if (kind !== 'project') return;
				void loadStatus();
				if (selected) void loadFile(selected);
			}
		})
	);
</script>

<svelte:head><title>Merge {id} · flaiover</title></svelte:head>

<h1 class="text-2xl font-semibold">Rebase merge of {id}</h1>
<p class="mt-1 text-sm text-muted">
	The story's rebase onto main stopped on conflicts, and the merger merges each conflicting file:
	settle or discuss each block it leaves open. A file is approved once none of its blocks is open,
	and once every file is, flai continues the rebase.
</p>

{#if error}
	<p class="mt-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger" role="alert">
		<LogText text={error} />
	</p>
{/if}
{#if tooOld}
	<div class="mt-4" data-testid="merge-too-old">
		<UpgradeNotice need={tooOld} />
	</div>
{:else if data === null}
	{#if !error}
		<p class="mt-4 text-sm text-muted">Loading…</p>
	{/if}
{:else if merge}
	{@const m = merge.rebase}
	<p class="mt-4 text-sm" data-testid="merge-rebase">
		<a class="font-mono underline" href={itemPage} data-testid="merge-story">{m.story}</a>
		(<a class="underline" href={reviewPage} data-testid="merge-review">review</a>), round {m.round}:
		replaying <code>{short(m.replayed)}</code> onto main at <code>{short(m.main)}</code> on
		<code>{m.branch}</code>, started by {m.started_by}.
	</p>
	{#if waiting}
		<p class="mt-2 text-sm text-warn" role="status" data-testid="merge-waiting">
			{plural(waiting, 'block waits', 'blocks wait')} for you, in {plural(
				waitingIn,
				'file',
				'files'
			)}.
		</p>
	{:else if merge.pending === 0}
		<p class="mt-2 text-sm text-good" role="status" data-testid="merge-approved">
			Every file is approved; flai continues the rebase.
		</p>
	{/if}

	{#if !hostOn}
		<div
			class="mt-4 rounded border border-warn bg-warn-soft p-3 text-sm text-warn"
			role="status"
			data-testid="merge-off"
		>
			<p>
				The <code>{refused?.action || MERGE_ACTION}</code> host action is off, so the dashboard
				cannot settle or discuss the merge's blocks. Turn it on on the
				<a class="underline" href={features} data-testid="merge-features">Features</a> page.
			</p>
			{#if refused}
				<div class="mt-2" data-testid="merge-refusal">
					<Refusal refusal={refused} onEnded={turnedOn} />
				</div>
			{/if}
		</div>
	{/if}

	<div class="mt-4 flex flex-col gap-4 md:flex-row">
		<div class="md:w-72 md:shrink-0">
			<UpgradeRail files={merge.files} {selected} onselect={choose} sides={STORY_SIDES} />
		</div>
		<div class="min-w-0 flex-1">
			{#if fileError}
				<p
					class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
					role="alert"
					data-testid="merge-file-error"
				>
					<LogText text={fileError} />
				</p>
			{:else if file}
				{@const shown = file}
				<UpgradeFile
					file={shown}
					onblock={(b, action, text) => blockAction(shown.path, b, action, text)}
					hostActionOn={hostOn}
					hostAction={MERGE_ACTION}
					{busy}
					sides={STORY_SIDES}
				/>
			{:else if selected}
				<p class="text-sm text-muted">Reading {selected}…</p>
			{/if}
		</div>
	</div>
{:else}
	<p class="mt-4 text-sm" data-testid="merge-none">
		No rebase merge of <IdLink id={data.story || id} /> is open. See its
		<a class="underline" href={itemPage} data-testid="merge-story">item page</a>
		or its
		<a class="underline" href={reviewPage} data-testid="merge-review">review page</a>.
	</p>
{/if}
