<script lang="ts" module>
	import { localTime } from '$lib/localtime';
	import { ordinal } from '$lib/review';
	import type { QueueReason } from './MergeQueue.svelte';

	/** The step of rebase and resolve a story is on, as flai's board.get gives its card (S-0867). */
	export type CardRebase = {
		/** rebasing, closing out, resolving conflicts, or fixing. */
		step: string;
		/** While closing out, the tier running; while fixing, the tier or step the job stopped at. */
		tier?: string;
		/** The round of its close-out the job is on, and the most it may run; from the second only. */
		round?: number;
		rounds?: number;
		/** The job the step is of. */
		job?: string;
	};

	/** A story's own close-out job while it runs, as flai's board.get gives its card (S-0874). */
	export type CardCloseOut = {
		job: string;
		/** The tier it runs; absent before its first and when its log cannot say. */
		tier?: string;
	};

	/** A story's running deploy or checks run, as flai's board.get gives its card (ADR-0357 §1). */
	export type CardJob = {
		/** The step that runs: a deploy's build, build-<component>, load, or deploy, or the check a
		 * checks run runs; absent before the first starts. */
		step?: string;
		/** When the job or the run started, in RFC 3339. */
		started: string;
	};

	/** The card's line for a rebase step: rebasing, or rebasing: the step, its tier, and its round. */
	export function rebaseLine(r: CardRebase): string {
		if (r.step === 'rebasing') return 'rebasing';
		const tier = r.tier ? ` ${r.tier}` : '';
		const round = r.round ? ` (round ${r.round}${r.rounds ? ` of ${r.rounds}` : ''})` : '';
		return `rebasing: ${r.step}${tier}${round}`;
	}

	/** A story's open rebase merge, as flai's board.get gives its card (S-1028, workitem.CardMerge). */
	export type CardMerge = {
		/** The stop of the story's rebase the merge is on, from 1. */
		round: number;
		/** How many of the round's files are not yet approved. */
		pending: number;
		/** How many of the round's blocks are open, waiting for the operator. */
		open: number;
	};

	/** The card's line for an open merge: the blocks that wait for the operator, or that the merger works. */
	export function mergeLine(m: CardMerge): string {
		if (m.open === 0) return 'merging, as the merger works';
		return `merging: ${m.open} ${m.open === 1 ? 'block waits' : 'blocks wait'} for you`;
	}

	/** The merge line's tooltip: the rebase's round, the files not yet approved, and where it leads. */
	export function mergeTitle(m: CardMerge): string {
		const files = `${m.pending} ${m.pending === 1 ? 'file' : 'files'} not yet approved`;
		return `round ${m.round} of the rebase stopped on conflicts, ${files}; opens the merge page`;
	}

	/** An epic's stories counted for its card, by where each is, as flai's board.get gives them (S-0870). */
	export type StorySummary = {
		/** Every story of the epic but a cancelled one, those in the backlog included. */
		total: number;
		ready: number;
		/** Started and not yet accepted: in progress or in review. */
		in_progress: number;
		done: number;
	};

	/** The card's line for an epic's stories: the total, then ready, in progress, and done. */
	export function storiesLine(s: StorySummary): string {
		return `${s.total}: ${s.ready}|${s.in_progress}|${s.done}`;
	}

	/** The same line in words, for the card's tooltip and accessible name. */
	export function storiesTitle(s: StorySummary): string {
		const stories = s.total === 1 ? 'story' : 'stories';
		return `${s.total} ${stories}: ${s.ready} ready, ${s.in_progress} in progress, ${s.done} done`;
	}

	/** Whether the step is the story's agent's, which rebase and resolve sent it back for. */
	export function rebaseSentBack(r: CardRebase): boolean {
		return r.step === 'resolving conflicts' || r.step === 'fixing';
	}

	/** The step of its validating lane's state job a story in the lane is on, as flai's board.get
	 * gives its card (S-1013, workitem.CardLaneStep). */
	export type CardLaneStep = {
		/** rebase, suites, cluster, landing, or restarting. */
		step: string;
		/** For suites, the suite's name, or all for every suite; for cluster, deploy or checks. */
		name?: string;
		/** The state job the step is of. */
		job: string;
		/** When the step started, in RFC 3339; for landing and restarting, when the job ended. */
		started?: string;
	};

	/** The card's line for a lane step: what the story's state job is doing, in words. */
	export function laneStepLine(s: CardLaneStep): string {
		switch (s.step) {
			case 'rebase':
				return 'rebasing over main';
			case 'suites':
				if (!s.name) return 'running suites';
				return s.name === 'all' ? 'running every suite' : `running ${s.name}`;
			case 'cluster':
				return s.name ? `cluster: ${s.name}` : 'cluster';
			case 'landing':
				return 'landing';
			case 'restarting':
				return 'restarting: main moved';
			default:
				return s.step;
		}
	}

	/** The lane step's tooltip: its state job, and when the step started or the job ended. */
	export function laneStepTitle(s: CardLaneStep): string {
		const job = `state job ${s.job}`;
		if (!s.started) return job;
		const at = localTime(s.started);
		if (s.step === 'landing') return `${job} passed at ${at}`;
		if (s.step === 'restarting') return `${job} ended at ${at}: main moved, the approval kept`;
		return `${job}, since ${at}`;
	}

	/** An approved story's turn in the validating lane's line, from board.get's lane (S-1013,
	 * hostapi.LaneTurn), as board.ts puts it on the story's card in the state before the lane. */
	export type CardApproval = {
		/** The lane's state the story waits for. */
		lane: string;
		/** Who approved it, and when, in RFC 3339. */
		by: string;
		at: string;
		/** Its place in the line, from 1. */
		place: number;
		/** Whether the lane takes it at its turn; one that is not keeps its place, with reasons. */
		eligible: boolean;
		reasons?: QueueReason[];
	};

	/** The card's line for an approval: who approved it and its place in the line. */
	export function approvalLine(a: CardApproval): string {
		return `approved by ${a.by}, ${ordinal(a.place)} in line`;
	}

	/** The approval's tooltip: who approved it and when, its place, and, when the lane passes it
	 * over at its turn, every reason, one a line. */
	export function approvalTitle(a: CardApproval): string {
		const head = `approved by ${a.by} at ${localTime(a.at)}; ${ordinal(a.place)} in line for ${a.lane}`;
		if (a.eligible) return head;
		return [`${head}, not eligible:`, ...(a.reasons ?? []).map((r) => r.text)].join('\n');
	}
</script>

<script lang="ts">
	// One card on the kanban board, draggable when the board is writable: its title is its link to
	// the item, stretched over the whole card, and the IDs it names are links of their own above
	// it, the parent's and those of the stories a hold, an ask, or a share names (S-1052). The
	// bottom row carries nature, type, and the blocked flag on the left and the parent's ID on the
	// right (S-0048). The background is tinted by nature and the left edge striped by type
	// (S-0055); the text stays. A held story says why it waits after BLOCKED: the hold's code and
	// the stories it waits for (S-0129). A story with tasks counts them by state, with its plan's
	// layers (S-0176). A draft story, one an agent wrote that the operator has not finalized, says
	// DRAFT after BLOCKED (S-0201). A held story whose holding stories' agents were asked about the
	// hold names each of them, and a story started on a share names the shared paths and the
	// holder, each with a link to its conversation on the messages page (S-0338). Those lines sit
	// in a row under the card's details. A story in review says its place in the merge queue, or
	// that it is not eligible, with every reason on hover and for a screen reader (S-0398). A story
	// in rebase and resolve says the step it is on, with its tier and round while it closes out,
	// and its job's ID on hover (S-0867). An epic counts its stories at the right end of the bottom
	// row, where a story names its parent: the total, then ready, in progress, and done, as
	// `N: r|p|d`, in words on hover and for a screen reader (S-0870). Beside the ID, the item's agent
	// indicators: its story's agent, its close-out while it runs, and each role run under way on
	// it, such as the planner's on an epic or a story it plans (S-0874), and its deploy and its
	// checks run while each runs (ADR-0357). A story in the validating lane says the step its state
	// job is on, beside where a rebase step would be, with the job and when the step started on
	// hover; an approved story waiting for the lane says who approved it and its place in the line
	// in place of a merge-queue mark, with when on hover and, when the lane passes it over, every
	// reason (S-1013). While a rebase merge of the story is open, a line under the card's details,
	// beside the asked and shared lines, says how many blocks wait for the operator and leads to
	// its merge page (S-1028). While flai serve blocks a story because a thread on it awaits the
	// operator, a line there, in place of BLOCKED, says Awaiting you on the thread and leads to it
	// on the item's page, as the inbox does; a block for any other reason keeps BLOCKED, with its
	// reason on hover (S-1067).
	import { resolve } from '$app/paths';
	import { age } from '$lib/age';
	import { stripeFor, tintFor } from '$lib/cardcolour';
	import {
		askedLine,
		askedTitle,
		elsewhereLine,
		holdLine,
		shareLine,
		shareTitle,
		type IdLine,
		type Share,
		type StoryActivity
	} from '$lib/activity';
	import { tasksLine, tasksTitle, type TaskSummary } from '$lib/taskplan';
	import type { Flow } from '$lib/lanes';
	import { isWaiting } from '$lib/workflow';
	import type { RoleOn } from '$lib/indicators';
	import AgentDot from './AgentDot.svelte';
	import IdLink from './IdLink.svelte';
	import type { QueueMark } from './MergeQueue.svelte';

	type Card = {
		id: string;
		type: string;
		title: string;
		nature: string;
		parent?: string;
		parent_title?: string;
		status?: string;
		blocked: boolean;
		/** The open block's reason, and the thread it says the story awaits the operator on (S-1067);
		 * both absent from an older flai, whose card has blocked alone. */
		blocked_reason?: string;
		awaiting_thread?: string;
		draft?: boolean;
		age_seconds: number;
		tasks?: TaskSummary;
		shared?: Share[];
		rebase?: CardRebase;
		merge?: CardMerge;
		stories?: StorySummary;
		closeout?: CardCloseOut;
		deploy?: CardJob;
		checks?: CardJob;
		lane_step?: CardLaneStep;
		approval?: CardApproval;
	};

	let {
		card,
		flow,
		draggable = false,
		dragging = false,
		waiting = false,
		activity,
		roles = [],
		queue,
		ondragstart,
		ondragend,
		onkeydown
	}: {
		card: Card;
		/** The board's lanes and moves (S-0758): a story in a lane of kind waiting links to its review
		 * page and carries its merge-queue mark. */
		flow: Flow;
		draggable?: boolean;
		dragging?: boolean;
		/** Merged to main but not yet published (S-0087); the done column's own state, meaningless
		 * elsewhere. */
		waiting?: boolean;
		/** What the story's agent is doing (S-0104): its indicators beside the ID (S-0874). */
		activity?: StoryActivity;
		/** The role runs under way on the item, each with its role's indicator (S-0874). */
		roles?: RoleOn[];
		/** Its place in the merge queue, or why it is not eligible (S-0398); shown in review only. */
		queue?: QueueMark;
		ondragstart?: () => void;
		ondragend?: () => void;
		/** Alt+arrow reorders a focused card on the board (S-0057); the card itself decides nothing. */
		onkeydown?: (e: KeyboardEvent) => void;
	} = $props();

	// Epics have no parent.
	const parentLabel = $derived(
		card.parent ? (card.parent_title ? `${card.parent} ${card.parent_title}` : card.parent) : ''
	);
	const asked = $derived(activity?.hold?.asked ?? []);
	const shared = $derived(card.type === 'story' ? (card.shared ?? []) : []);
	const merge = $derived(card.type === 'story' ? card.merge : undefined);
	const awaiting = $derived(card.blocked ? card.awaiting_thread : undefined);
	const talks = $derived(asked.length > 0 || shared.length > 0 || !!merge || !!awaiting);
	const inReview = $derived(card.type === 'story' && isWaiting(flow, card.status));
	const approval = $derived(inReview ? card.approval : undefined);
	const queueMark = $derived(inReview && !approval ? queue : undefined);
	const laneStep = $derived(card.type === 'story' ? card.lane_step : undefined);
	const queueReasons = $derived(
		queueMark && 'reasons' in queueMark ? queueMark.reasons.map((r) => r.text) : []
	);
	// Messages.svelte gives each conversation its ID as an anchor.
	const conversation = (id: string) => `${resolve('/messages')}#${id}`;
	const href = $derived(
		inReview ? resolve('/review/[id]', { id: card.id }) : resolve('/items/[id]', { id: card.id })
	);
	let link = $state<HTMLAnchorElement>();

	// A click on the card outside its links and buttons opens the item, as one on its link's overlay
	// does: the marks above the overlay, there to show their tooltips, pass their clicks on to the
	// link, with the click's keys, so the router and a new tab treat it as the link's own.
	function open(e: MouseEvent) {
		if (e.defaultPrevented || !link || (e.target as Element).closest('a, button')) return;
		link.dispatchEvent(new MouseEvent('click', e));
	}

	// The whole card is the drag's image, even when the drag starts on an ID link, which the browser
	// would otherwise drag as a link of its own.
	function dragstart(e: DragEvent) {
		if (!draggable) return;
		const whole = e.currentTarget as HTMLElement;
		if (e.target !== whole && e.dataTransfer) {
			const box = whole.getBoundingClientRect();
			e.dataTransfer.setDragImage(whole, e.clientX - box.left, e.clientY - box.top);
		}
		ondragstart?.();
	}
</script>

{#snippet named(line: IdLine, lead: string)}
	{line.words}{#each line.ids as id, i (id)}{i ? ', ' : lead}<IdLink {id} />{/each}
{/snippet}

<!-- The card is a box holding its link, the title, whose overlay covers the whole card, so a click
     anywhere on it opens the item; the ID links and the marks with a tooltip sit above the overlay,
     as do the ID with the agent's dots and the lines under the face (S-1052). The box, not a link,
     is what drags. -->
<div
	class="relative mb-2"
	role="presentation"
	data-board-card={card.id}
	{draggable}
	ondragstart={dragstart}
	{ondragend}
	onclick={open}
>
	<div
		data-testid="face"
		data-nature={card.nature}
		data-type={card.type}
		class="{talks
			? 'rounded-t'
			: 'rounded'} border border-line p-2 text-xs hover:border-t-line-strong hover:border-r-line-strong hover:border-b-line-strong {tintFor(
			card.nature
		)} {stripeFor(card.type)} {card.blocked ? 'ring-1 ring-danger' : ''} {dragging
			? 'border-dashed opacity-50'
			: ''}"
	>
		<div class="flex items-center justify-between">
			<span class="relative z-10 flex items-center gap-1.5"
				><span class="font-mono font-medium">{card.id}</span><AgentDot
					{activity}
					closeout={card.type === 'story' ? card.closeout : undefined}
					rebase={card.type === 'story' ? card.rebase : undefined}
					deploy={card.type === 'story' ? card.deploy : undefined}
					checks={card.type === 'story' ? card.checks : undefined}
					{roles}
				/></span
			>
			<span class="text-muted">{age(card.age_seconds)}</span>
		</div>
		<div class="mt-1 leading-snug break-words">
			<a
				bind:this={link}
				{href}
				draggable="false"
				{onkeydown}
				data-id={card.id}
				aria-label="{card.id} {card.title}"
				class="after:absolute after:inset-0">{card.title}</a
			>
		</div>
		<!-- The details sit under a thin divider, in one size for the whole row, the title's:
		     the operator chose 12 px from a rendered comparison, and the parent ID inherits it
		     (S-0054). -->
		<div
			class="mt-2 flex flex-wrap items-baseline gap-x-2 gap-y-0.5 border-t border-line pt-2 text-xs text-muted"
			data-testid="details"
		>
			<span>{card.nature}</span>
			{#if card.type !== 'story'}<span>{card.type}</span>{/if}
			{#if card.blocked && !awaiting}<span
					class="relative z-10 font-semibold text-danger"
					data-testid="blocked"
					title={card.blocked_reason || undefined}>BLOCKED</span
				>{/if}
			{#if card.type === 'story' && card.draft}<span
					class="font-semibold text-warn"
					data-testid="draft">DRAFT</span
				>{/if}
			{#if activity?.hold}<span class="relative z-10 font-semibold text-warn" data-testid="held"
					>{@render named(holdLine(activity.hold), ': ')}</span
				>{/if}
			{#if activity?.elsewhere}<span class="font-semibold text-warn" data-testid="elsewhere"
					>{elsewhereLine(activity.elsewhere)}</span
				>{/if}
			{#if card.rebase}<span
					class="relative z-10 font-semibold {rebaseSentBack(card.rebase)
						? 'text-warn'
						: 'text-info'}"
					data-testid="rebase"
					title={card.rebase.job ? `rebase and resolve job ${card.rebase.job}` : undefined}
					>{rebaseLine(card.rebase)}</span
				>{/if}
			{#if laneStep}<span
					class="relative z-10 font-semibold text-info"
					data-testid="lane-step"
					title={laneStepTitle(laneStep)}>{laneStepLine(laneStep)}</span
				>{/if}
			{#if approval}<span
					class="relative z-10 font-semibold {approval.eligible ? 'text-good' : 'text-warn'}"
					data-testid="approval"
					title={approvalTitle(approval)}
					>{approvalLine(approval)}{#if !approval.eligible}, not eligible<span class="sr-only"
							>: {(approval.reasons ?? []).map((r) => r.text).join('; ')}</span
						>{/if}</span
				>{/if}
			{#if queueMark && 'place' in queueMark}<span
					class="relative z-10 font-semibold text-good"
					data-testid="queue-mark"
					title="eligible: number {queueMark.place} in the merge queue"
					>queue {queueMark.place}</span
				>{:else if queueMark}<span
					class="relative z-10 font-semibold text-warn"
					data-testid="queue-mark"
					title={queueReasons.join('\n')}
					>not eligible<span class="sr-only">: {queueReasons.join('; ')}</span></span
				>{/if}
			{#if card.type === 'story' && card.tasks}<span
					class="relative z-10"
					data-testid="tasks"
					title={tasksTitle(card.tasks)}
					aria-label={tasksTitle(card.tasks)}>{tasksLine(card.tasks)}</span
				>{/if}
			{#if waiting}<span class="font-semibold text-warn" data-testid="waiting-to-publish"
					>waiting to publish</span
				>{/if}
			{#if card.type === 'epic' && card.stories}<span
					class="relative z-10 ml-auto shrink-0 font-mono"
					data-testid="stories"
					title={storiesTitle(card.stories)}
					aria-label={storiesTitle(card.stories)}>{storiesLine(card.stories)}</span
				>{/if}
			{#if card.parent}
				<span
					class="relative z-10 ml-auto shrink-0 font-mono"
					data-testid="parent"
					role="group"
					title={parentLabel}
					aria-label="parent {parentLabel}"><IdLink id={card.parent} /></span
				>
			{/if}
		</div>
	</div>
	{#if talks}
		<div
			class="relative z-10 flex flex-col gap-0.5 rounded-b border border-t-0 border-line px-2 pb-2 text-xs text-muted {tintFor(
				card.nature
			)} {stripeFor(card.type)} {dragging ? 'border-dashed opacity-50' : ''}"
			data-testid="talks"
		>
			<!-- eslint-disable svelte/no-navigation-without-resolve -- conversation() resolve()s the page; the rule does not follow the anchor added to it -->
			{#each asked as a (a.by)}<span data-testid="asked" title={askedTitle(a)}
					>{@render named(askedLine(a), ' ')} in
					<a
						class="font-mono underline"
						href={conversation(a.conversation)}
						draggable="false"
						data-conversation={a.conversation}>{a.conversation}</a
					></span
				>{/each}
			{#each shared as s, i (i)}<span class="break-all" data-testid="shared" title={shareTitle(s)}
					>{@render named(shareLine(s), ' ')}{s.conversation ? ' in ' : ''}{#if s.conversation}<a
							class="font-mono underline"
							href={conversation(s.conversation)}
							draggable="false"
							data-conversation={s.conversation}>{s.conversation}</a
						>{/if}</span
				>{/each}
			{#if awaiting}<a
					class="font-semibold text-danger underline"
					href={resolve('/items/[id]', { id: card.id }) + `?thread=${encodeURIComponent(awaiting)}`}
					draggable="false"
					data-testid="awaiting"
					data-thread={awaiting}
					title={card.blocked_reason}>Awaiting you on {awaiting}</a
				>{/if}
			<!-- eslint-enable svelte/no-navigation-without-resolve -->
			{#if merge}<a
					class="font-semibold underline {merge.open ? 'text-warn' : 'text-info'}"
					href={resolve('/merge/[id]', { id: card.id })}
					draggable="false"
					data-testid="merge"
					title={mergeTitle(merge)}>{mergeLine(merge)}</a
				>{/if}
		</div>
	{/if}
</div>
