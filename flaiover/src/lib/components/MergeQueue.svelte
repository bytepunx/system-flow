<script lang="ts" module>
	import type { Action, RunEnd } from '$lib/actions';
	import { runningNote, type CloseoutProgress } from '$lib/review';

	/** Why a story in review is not eligible for the merge queue, as flai names it. */
	export type QueueReason = {
		kind: string;
		text: string;
		criteria?: number[];
		threads?: string[];
		paths?: string[];
		/** For dirty_main (S-0402): the command that sets the uncommitted files aside, for a reader in a shell. */
		command?: string;
		/** The steps the text names, as actions the dashboard draws as buttons (ADR-0402): for dirty_main, Set the changes aside (S-1046). */
		actions?: Action[];
		/** For verify_running (I-0384): the close-out job running at the story's head. */
		job?: CloseoutProgress;
	};
	/** A story in review as the merge queue sees it. */
	export type QueueEntry = {
		story: string;
		title: string;
		entered_review: string;
		head?: string;
		enqueued?: boolean;
		reasons?: QueueReason[];
	};
	/** What the batch's verification found (S-0399): passed, or the tier it stopped at and why. */
	export type BatchResult = {
		passed: boolean;
		stopped_at?: string;
		summary?: string;
		finished_at: string;
	};
	/** One step of a red batch's bisection (S-0400, mergequeue.BisectStep): main with the batch's first stories, verified at commit; no result while it runs. */
	export type BisectStep = {
		stories: string[];
		commit: string;
		started_at: string;
		result?: BatchResult;
	};
	/** A red batch's bisection (mergequeue.Bisect): its steps in the order they ran, and, once found, the first story with which the batch fails. */
	export type QueueBisect = {
		steps: BisectStep[] | null;
		good: number;
		bad: number;
		failing?: string;
		commit?: string;
		result?: BatchResult;
	};
	/** A verified batch's landing (mergequeue.Landing): the stories it lands in order, those landed so far, and main's head the next landing must find; since S-0402, those it held back for the main checkout's uncommitted files. */
	export type QueueLanding = {
		stories: string[] | null;
		landed: string[] | null;
		head: string;
		held_back?: { story: string; paths?: string[] }[];
	};
	/** The batch under verification (mergequeue.Batch): its stories, its step, and, once it has them, its result and why it was dropped; since S-0400, each story's heads, a red batch's bisection, and the landing. */
	export type QueueBatch = {
		id?: string;
		branch?: string;
		worktree?: string;
		stories: string[];
		started_at?: string;
		step: string;
		result?: BatchResult;
		dropped?: { reason: string; by: string; at: string };
		heads?: { story: string; verified: string; rebased: string }[] | null;
		bisect?: QueueBisect;
		landing?: QueueLanding;
	};
	/** A story's last outcome in the queue (mergequeue.Outcome): landed, failing, left_out, or accepted_by_hand, among others. */
	export type QueueOutcome = {
		story: string;
		outcome: string;
		at: string;
		detail?: string;
		base?: string;
		head?: string;
	};
	/**
	 * The coalesce window the next batch fills in (S-0552, mergequeue.Window): when it ends, in UTC,
	 * the stories the batch would hold were it built now, and merge_queue.batch_max, with as many of
	 * which the batch is built at once. flai sends it only while no batch is under way and the window
	 * has not ended.
	 */
	export type QueueWindow = {
		ends: string;
		stories: string[] | null;
		batch_max: number;
	};
	/** One finding of the landing's preflight on the main checkout (verify.FileFinding): its file, line, rule, and message. */
	export type PreflightFinding = {
		tier: string;
		checkout: string;
		story?: string;
		path: string;
		line?: number;
		column?: number;
		level?: string;
		rule?: string;
		alias?: string;
		message: string;
	};
	/**
	 * The queue held by the landing's preflight (S-0549, ADR-0234, mergequeue.PreflightHold): when the
	 * hold began, main's head, what holds it, and the one thread flai serve opened to the operator for
	 * it, once it has. Apart from held: resuming the queue does not clear it; main found clean does.
	 */
	export type QueuePreflight = {
		since: string;
		main?: string;
		findings: PreflightFinding[] | null;
		thread?: string;
	};
	/** The merge queue as board.get carries it (S-0398, mergequeue.Queue), held or not (S-0399), and held by the preflight (S-0549). */
	export type MergeQueueState = {
		mode: string;
		off?: boolean;
		off_reason?: string;
		eligible: QueueEntry[] | null;
		ineligible: QueueEntry[] | null;
		enqueued?: { story: string; by: string; at: string }[] | null;
		batch?: QueueBatch;
		window?: QueueWindow;
		outcomes?: QueueOutcome[] | null;
		held?: boolean;
		held_by?: string;
		held_at?: string;
		preflight?: QueuePreflight;
	};
	/** A write to the queue refused (mergequeue.Refusal): flai's sentence, and every reason a story is not eligible. */
	export type QueueRefusal = { text: string; reasons: QueueReason[] };
	/** A card's mark in review: its place among the eligible stories, or why it is not eligible. */
	export type QueueMark = { place: number } | { reasons: QueueReason[] };

	/** Each story in review's mark, by ID; none while the queue is off or absent. */
	export function queueMarks(q: MergeQueueState | undefined): Record<string, QueueMark> {
		if (!q || q.off) return {};
		return Object.fromEntries([
			...(q.eligible ?? []).map((e, i) => [e.story, { place: i + 1 }]),
			...(q.ineligible ?? []).map((e) => [e.story, { reasons: e.reasons ?? [] }])
		]);
	}

	/**
	 * Whether a batch is under way: not dropped, so its step may change. Since S-0400 a batch with a
	 * result is still bisected or landed until flai serve removes it.
	 */
	export function verifying(q: MergeQueueState | null | undefined): boolean {
		const b = q && !q.off ? q.batch : undefined;
		return !!b && !b.dropped;
	}

	/** What a batched story comes to in its batch (S-0400), as the panel names it. */
	export type BatchMark = 'landed' | 'sent back' | 'held back' | 'to land' | 'still enqueued';

	/**
	 * What story comes to in batch: landed once the landing has landed it; sent back when the
	 * bisection found it failing, or its last outcome since the batch started is failing; held back
	 * when the landing left it for the main checkout's uncommitted files (S-0402); to land while the
	 * landing has it still to land; still enqueued when it comes after the failing story and the
	 * batch does not land it. None before the batch has come to any of these.
	 */
	export function batchMark(
		batch: QueueBatch,
		story: string,
		outcomes?: QueueOutcome[] | null
	): BatchMark | undefined {
		const since = batch.started_at ? Date.parse(batch.started_at) : -Infinity;
		const failing =
			batch.bisect?.failing ??
			batch.stories.find((s) =>
				(outcomes ?? []).some(
					(o) => o.story === s && o.outcome === 'failing' && !(Date.parse(o.at) < since)
				)
			);
		if (batch.landing?.landed?.includes(story)) return 'landed';
		if (story === failing) return 'sent back';
		if (batch.landing?.held_back?.some((h) => h.story === story)) return 'held back';
		if (batch.landing?.stories?.includes(story)) return 'to land';
		if (failing && batch.stories.indexOf(story) > batch.stories.indexOf(failing))
			return 'still enqueued';
		return undefined;
	}

	/**
	 * The stash a passed Set the changes aside put the changes in: main.stash's run record names it in
	 * its detail, "Set aside in the stash <name>" (S-1046); undefined for any other end.
	 */
	export function stashOf(end: RunEnd): string | undefined {
		if (end.state !== 'passed') return undefined;
		const prefix = 'Set aside in the stash ';
		if (!end.detail?.startsWith(prefix)) return undefined;
		return end.detail.slice(prefix.length) || undefined;
	}

	/** A failed write's answer as the page shows it: flai's sentence and reasons when it refused, else its error. */
	export function refusalOf(body: unknown, fallback: string): QueueRefusal {
		const b = (body ?? {}) as { text?: unknown; reasons?: unknown; error?: unknown };
		const text =
			typeof b.text === 'string' && b.text
				? b.text
				: typeof b.error === 'string' && b.error
					? b.error
					: fallback;
		return { text, reasons: Array.isArray(b.reasons) ? (b.reasons as QueueReason[]) : [] };
	}
</script>

<script lang="ts">
	// The merge queue above the review lane (S-0398): the eligible stories in the order the queue
	// takes them, and the batch under verification with its step and, once verified, its result
	// (S-0399). Under pull-request acceptance the queue does not run, and flai says why; a flai on the
	// host too old to send the queue sends none. Each card in review carries its own mark, so the
	// reasons of the stories not eligible are there. The hold switch holds and resumes the queue
	// through flai's queue.hold, offered while the merge-queue host action is on; while it is off,
	// the panel names it with a Turn on (ADR-0402 § 4) and has the page read the queue again once
	// it passes. A red batch's bisection shows each step and the story it found failing, and each
	// batched story is marked with what it comes to in the batch: landed, sent back, to land, or
	// still enqueued (S-0400). A
	// story whose change would overwrite the main checkout's uncommitted files is held back until they
	// are clean, and the panel names it and its files (S-0402) with Set the changes aside, which sets
	// them aside in a stash named for the hold; once it passes, the panel names the stash, links the
	// page that restores it, Ops › Main checkout (S-1096), and has the page read the queue again,
	// which batches the story (S-1046). While
	// no batch is under way and the next one waits out merge_queue.coalesce, the panel says when that
	// window ends and how full the batch is, in place of No batch (S-0552). While the landing's
	// preflight holds the queue, the panel says since when, each file with its findings, and the
	// thread to the operator (S-0549). Each story the panel names is a link to it, and so is each
	// artifact ID in flai's text there, drawn with LogText (S-1052).
	import { resolve } from '$app/paths';
	import { actionsOf } from '$lib/actions';
	import { api } from '$lib/api';
	import { localTime } from '$lib/localtime';
	import { projectState } from '$lib/project.svelte';
	import { projectHref } from '$lib/projectlinks';
	import Actions from './Actions.svelte';
	import HostActionNotice from './HostActionNotice.svelte';
	import IdLink from './IdLink.svelte';
	import LogText from './LogText.svelte';

	type Props = {
		/** The queue from board.get, or undefined when the flai on the host sent none. */
		queue?: MergeQueueState;
		/** Whether the merge-queue host action is on; undefined while unknown, and then nothing is offered. */
		enabled?: boolean;
		/** Whether the dashboard can write through flai. */
		writable?: boolean;
		/** Called once a hold, a resume, or a Set the changes aside is written, so that the page reads the queue again. */
		onchanged?: () => void;
	};
	let { queue, enabled, writable = false, onchanged }: Props = $props();

	const checkoutHref = $derived(projectHref(resolve('/ops/checkout'), projectState.current));

	const eligible = $derived(queue?.eligible ?? []);
	const ineligible = $derived(queue?.ineligible ?? []);
	const batch = $derived(queue?.batch);
	// The preflight's findings by file, in the order flai gives them.
	const preflightFiles = $derived.by(() => {
		const files: { path: string; findings: PreflightFinding[] }[] = [];
		for (const f of queue?.preflight?.findings ?? []) {
			const file = files.find((g) => g.path === f.path);
			if (file) file.findings.push(f);
			else files.push({ path: f.path, findings: [f] });
		}
		return files;
	});

	// Each mark's colour; its words carry its meaning.
	const markTone: Record<BatchMark, string> = {
		landed: 'text-good',
		'sent back': 'text-danger',
		'held back': 'text-warn',
		'to land': 'text-ink',
		'still enqueued': 'text-warn'
	};

	// Each batched story with the comma before it, and its mark in words and colour after a space.
	const marked = $derived(
		(batch?.stories ?? []).map((story, i) => {
			const mark = batch ? batchMark(batch, story, queue?.outcomes) : undefined;
			return {
				story,
				mark,
				sep: i > 0 ? ', ' : '',
				gap: mark ? ' ' : '',
				tone: mark ? markTone[mark] : ''
			};
		})
	);
	// Each story the main checkout's uncommitted files hold back, with the files and the actions that
	// set them aside; flai computes the reason live, so the row goes once they are clean.
	const heldBack = $derived(
		ineligible.flatMap((e) =>
			(e.reasons ?? [])
				.filter((r) => r.kind === 'dirty_main')
				.map((r) => ({ story: e.story, paths: r.paths ?? [], actions: actionsOf(r.actions) }))
		)
	);
	// The stash each story's changes were set aside in from here, kept once its row has gone.
	let setAside = $state<{ story: string; stash: string }[]>([]);

	// A held-back story's Set the changes aside passed: the panel names the stash, and the page reads
	// the queue again, in which the story is no longer held back.
	function heldBackEnded(story: string, end: RunEnd) {
		if (end.state !== 'passed') return;
		const stash = stashOf(end);
		if (stash) setAside = [...setAside.filter((s) => s.story !== story), { story, stash }];
		onchanged?.();
	}
	// Each story whose close-out runs at its head, not yet verified there: its job and step, in place
	// of a failure, since it is eligible once the job passes (I-0384).
	const closingOut = $derived(
		ineligible.flatMap((e) =>
			(e.reasons ?? [])
				.filter((r) => r.kind === 'verify_running')
				.map((r) => ({ story: e.story, text: r.job ? runningNote(r.job) : r.text }))
		)
	);
	const failingAt = $derived(batch?.bisect?.commit ? ` at ${batch.bisect.commit.slice(0, 7)}` : '');

	// A bisection step's result in a word and its colour, and, when it failed, where and why.
	function stepResult(r: BatchResult | undefined) {
		if (!r) return { word: 'running', tone: 'text-ink', at: '', why: '' };
		if (r.passed) return { word: 'passed', tone: 'text-good', at: '', why: '' };
		return {
			word: 'failed',
			tone: 'text-danger',
			at: r.stopped_at ? ` at ${r.stopped_at}` : '',
			why: r.summary ?? ''
		};
	}

	let holding = $state(false);
	let holdError = $state<string | null>(null);

	async function hold(held: boolean) {
		holding = true;
		holdError = null;
		try {
			const r = await api('/api/queue', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ held })
			});
			const body = await r.json().catch(() => ({}));
			if (!r.ok) {
				holdError = refusalOf(body, r.statusText).text;
				return;
			}
			onchanged?.();
		} catch (e) {
			holdError = e instanceof Error ? e.message : String(e);
		} finally {
			holding = false;
		}
	}
</script>

{#snippet stories(ids: string[])}
	{#each ids as id, i (i)}{i ? ', ' : ''}<IdLink {id} />{/each}
{/snippet}

{#snippet why(text: string | undefined, end = '')}
	{#if text}: <LogText {text} />{:else}{end}{/if}
{/snippet}

<section
	class="mb-2 rounded border border-line p-2 text-xs text-muted"
	aria-label="Merge queue"
	data-testid="merge-queue"
>
	{#if !queue}
		<p data-testid="merge-queue-absent">
			No merge queue: the flai on the host sends none, being older than the queue or unable to read
			it.
		</p>
	{:else if queue.off}
		<div data-testid="merge-queue-off">
			<p class="font-semibold text-ink">
				The merge queue does not run under {queue.mode} acceptance.
			</p>
			<p class="mt-1">Why: <LogText text={queue.off_reason ?? ''} /></p>
		</div>
	{:else}
		<div class="flex flex-wrap items-center justify-between gap-2">
			<p class="font-semibold text-ink">Merge queue</p>
			{#if enabled && writable}
				<label class="flex items-center gap-1 text-ink">
					<input
						type="checkbox"
						role="switch"
						checked={queue.held === true}
						disabled={holding}
						aria-label="Hold the merge queue"
						data-testid="merge-queue-hold"
						onchange={(e) => hold(e.currentTarget.checked)}
					/>
					Hold
				</label>
			{/if}
		</div>
		{#if queue.held}
			<p class="mt-1 font-semibold text-warn" data-testid="merge-queue-held">
				Held by {queue.held_by}{queue.held_at ? ` at ${localTime(queue.held_at)}` : ''}: no batch is
				built until it is resumed.
			</p>
		{/if}
		{#if queue.preflight}
			{@const pf = queue.preflight}
			<div class="mt-1" data-testid="merge-queue-preflight">
				<p class="font-semibold text-warn">
					Held by the preflight since {localTime(pf.since)}: the landing would fail on the main
					checkout's files below, so no batch is built until main is clean. The queue changes none
					of them; fix them, and the next look builds the batch.
				</p>
				<ul class="mt-1 space-y-1">
					{#each preflightFiles as f (f.path)}
						<li data-path={f.path} data-testid="merge-queue-preflight-file">
							<span class="font-mono break-all text-ink">{f.path}</span>
							<ul class="mt-0.5 space-y-0.5 pl-2">
								{#each f.findings as x, i (i)}
									<li data-testid="merge-queue-preflight-finding">
										{x.line ? `line ${x.line}: ` : ''}{#if x.rule}<span class="font-mono text-ink"
												>{x.rule}</span
											>{/if}<LogText text={x.rule ? ` ${x.message}` : x.message} />
									</li>
								{/each}
							</ul>
						</li>
					{/each}
				</ul>
				{#if pf.thread}
					<p class="mt-1" data-testid="merge-queue-preflight-thread">
						Thread to the operator: <IdLink id={pf.thread} />.
					</p>
				{/if}
			</div>
		{/if}
		{#if enabled === false}
			<div class="mt-1" data-testid="merge-queue-disabled">
				<HostActionNotice
					action="merge-queue"
					what="No batch runs until it is on."
					onturnedon={onchanged}
				/>
			</div>
		{/if}
		{#if holdError}
			<p class="mt-1 text-danger" role="alert" data-testid="merge-queue-hold-error">
				<LogText text={holdError} />
			</p>
		{/if}
		{#if batch}
			<div class="mt-1" data-testid="merge-queue-batch">
				<p>
					Batch
					{#each marked as m (m.story)}{m.sep}<span class="font-mono text-ink" data-story={m.story}
							><IdLink id={m.story} /></span
						>{m.gap}{#if m.mark}<span class="font-semibold {m.tone}" data-testid="merge-queue-mark"
								>({m.mark})</span
							>{/if}{/each}
					at step
					<span class="font-semibold text-ink"><LogText text={batch.step} /></span>
				</p>
				{#if batch.result?.passed}
					<p class="text-good" data-testid="merge-queue-result">
						Passed, {localTime(batch.result.finished_at)}{@render why(batch.result.summary, '.')}
					</p>
				{:else if batch.result}
					<p class="text-danger" data-testid="merge-queue-result">
						Failed{batch.result.stopped_at ? ` at ${batch.result.stopped_at}` : ''},
						{localTime(batch.result.finished_at)}{@render why(batch.result.summary, '.')}
					</p>
				{/if}
				{#if batch.bisect}
					<ol class="mt-1 space-y-0.5" aria-label="Bisection" data-testid="merge-queue-bisect">
						{#each batch.bisect.steps ?? [] as st, i (i)}
							{@const r = stepResult(st.result)}
							<li data-step={i + 1}>
								Bisect {i + 1}: main with
								<span class="font-mono text-ink">{@render stories(st.stories)}</span> at
								<span class="font-mono">{st.commit.slice(0, 7)}</span>,
								<span class="font-semibold {r.tone}">{r.word}</span>{r.at}{@render why(r.why)}
							</li>
						{/each}
					</ol>
					{#if batch.bisect.failing}
						<p class="mt-1 text-danger" data-testid="merge-queue-failing">
							The batch fails with <IdLink id={batch.bisect.failing} />{failingAt}: sent back to
							in-progress.
						</p>
					{/if}
				{/if}
				{#if batch.dropped}
					<p class="text-warn" data-testid="merge-queue-dropped">
						Dropped by {batch.dropped.by}, {localTime(batch.dropped.at)}:
						<LogText text={batch.dropped.reason} />
					</p>
				{/if}
			</div>
		{:else if queue.window}
			{@const w = queue.window.stories ?? []}
			<p class="mt-1" data-testid="merge-queue-window">
				Next batch fills until <span class="text-ink">{localTime(queue.window.ends)}</span>:
				<span class="font-semibold text-ink">{w.length} of {queue.window.batch_max}</span>
				{queue.window.batch_max === 1 ? 'story' : 'stories'}{w.length ? ' (' : ''}<span
					class="font-mono text-ink">{@render stories(w)}</span
				>{w.length ? ')' : ''}.
			</p>
		{:else}
			<p class="mt-1" data-testid="merge-queue-batch">No batch.</p>
		{/if}
		{#if eligible.length}
			<ol class="mt-1 space-y-0.5" data-testid="merge-queue-order">
				{#each eligible as e, i (e.story)}
					<li data-story={e.story}>
						{i + 1}. <IdLink id={e.story} class="text-ink" />
						{e.title}{#if e.enqueued}<span class="font-semibold text-good">, enqueued</span>{/if}
					</li>
				{/each}
			</ol>
		{:else}
			<p class="mt-1" data-testid="merge-queue-empty">Empty: no story in review is eligible.</p>
		{/if}
		{#if heldBack.length}
			<div class="mt-1" data-testid="merge-queue-held-back">
				<p class="font-semibold text-warn">
					Held back: the main checkout has uncommitted files these stories would overwrite. Commit
					them, or set them aside, and each is batched once they are clean.
				</p>
				<ul class="mt-1 space-y-1">
					{#each heldBack as h (h.story)}
						<li data-story={h.story} data-testid="merge-queue-held-back-row">
							<IdLink id={h.story} class="text-ink" />:
							<span class="font-mono break-all text-ink">{h.paths.join(', ')}</span>
							{#if writable && h.actions.length}
								<div class="mt-0.5" data-testid="merge-queue-held-back-actions">
									<Actions actions={h.actions} onEnded={(_, end) => heldBackEnded(h.story, end)} />
								</div>
							{/if}
						</li>
					{/each}
				</ul>
			</div>
		{/if}
		{#if setAside.length}
			<ul class="mt-1 space-y-0.5" data-testid="merge-queue-set-aside">
				{#each setAside as s (s.story)}
					<li data-story={s.story} data-testid="merge-queue-set-aside-row">
						Set aside: <IdLink id={s.story} class="text-ink" />'s changes are in the stash
						<code class="rounded bg-ground px-1 break-all text-ink">{s.stash}</code>. To get them
						back once it has landed, restore them on
						<!-- eslint-disable svelte/no-navigation-without-resolve -- the path is resolve()d; only ?project= is added -->
						<a class="underline" href={checkoutHref} data-testid="merge-queue-restore"
							>Main checkout</a
						>.
						<!-- eslint-enable svelte/no-navigation-without-resolve -->
					</li>
				{/each}
			</ul>
		{/if}
		{#if closingOut.length}
			<div class="mt-1" data-testid="merge-queue-closing-out">
				<p class="font-semibold text-ink">
					Closing out: each is eligible once the close-out running at its head passes.
				</p>
				<ul class="mt-1 space-y-0.5">
					{#each closingOut as c (c.story)}
						<li data-story={c.story} data-testid="merge-queue-closing-out-row">
							<IdLink id={c.story} class="text-ink" />: <LogText text={c.text} />
						</li>
					{/each}
				</ul>
			</div>
		{/if}
		{#if ineligible.length}
			<p class="mt-1" data-testid="merge-queue-ineligible">
				{ineligible.length} not eligible: the reasons are on {ineligible.length === 1
					? 'its card'
					: 'their cards'}.
			</p>
		{/if}
	{/if}
</section>
