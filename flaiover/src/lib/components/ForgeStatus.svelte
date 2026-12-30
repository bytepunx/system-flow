<script lang="ts" module>
	import type { Action } from '$lib/actions';

	/** One required check on the pull request's head commit, as flai serve last read it. */
	export type ForgeCheck = {
		name: string;
		state: 'pending' | 'passed' | 'failed';
		url?: string;
		summary?: string;
		since: string;
	};
	/** One review of the pull request, as flai serve last read it. */
	export type ForgeReview = {
		author: string;
		state: 'approved' | 'changes-requested' | 'commented' | 'dismissed' | 'pending';
		url?: string;
		body?: string;
		submitted_at?: string;
	};
	/** A failure flai sent the story back to in-progress for. */
	export type ForgeSendBack = {
		key: string;
		kind: 'check' | 'review';
		name: string;
		commit: string;
		url?: string;
		thread?: string;
		at: string;
	};
	/** A story's pull request as flai serve last read it from the forge (ADR-0167). */
	export type PullRequestStatus = {
		story: string;
		pull_request: number;
		url: string;
		head_sha: string;
		read_at: string;
		checks: ForgeCheck[];
		reviews: ForgeReview[];
		sent_back?: ForgeSendBack[];
	};
	/**
	 * What flai last did for the story's branch under pull-request acceptance (S-1042), as
	 * forge.status answers it: what the push did, why when it failed or was skipped, when it ran,
	 * and the head it last pushed and when.
	 */
	export type ForgePush = {
		outcome: 'pushed' | 'up-to-date' | 'failed' | 'skipped' | 'merged' | (string & {});
		reason?: string;
		at: string;
		last_pushed?: string;
		pushed_at?: string;
		forced?: boolean;
		pull_request?: number;
		url?: string;
		thread?: string;
	};
</script>

<script lang="ts">
	// A story's pull request, its required checks and its reviews (S-0394), as flai serve last read
	// them into kept state: the page never asks the forge. Each state is a word on its tone: passed
	// and approved good, failed and changes requested danger, pending warn, the rest plain.
	// Where the page gives them (S-1042), what the last push did, in one line, and while a push is
	// due, Push to the forge as a served action above the pull request; once its run ends, the page
	// is asked to read the pull request again, so that its status follows the push.
	import { localTime } from '$lib/localtime';
	import Actions from './Actions.svelte';
	import LogText from './LogText.svelte';

	type Props = {
		/** The story's pull request, or null when flai serve has read none. */
		status: PullRequestStatus | null;
		/** What flai last did for the story's branch, or null when it has pushed nothing. */
		push?: ForgePush | null;
		/** The served actions while a push is due, Push to the forge; none otherwise. */
		actions?: Action[];
		/** Asked once an action's run ends, to read the pull request and the push again. */
		onrefresh?: () => void;
		/** Classes for the section's place on the page, such as its margin. */
		class?: string;
	};
	let { status, push = null, actions = [], onrefresh, class: className = '' }: Props = $props();

	const tones: Record<string, string> = {
		passed: 'border-good bg-good-soft text-good',
		approved: 'border-good bg-good-soft text-good',
		failed: 'border-danger bg-danger-soft text-danger',
		'changes-requested': 'border-danger bg-danger-soft text-danger',
		pending: 'border-warn bg-warn-soft text-warn'
	};
	const tone = (state: string) => tones[state] ?? 'border-line text-muted';
	const word = (state: string) => state.replace(/-/g, ' ');
	const head = $derived(status?.head_sha.slice(0, 12) ?? '');
	const readAt = $derived(status ? localTime(status.read_at) : '');

	// What the last push did, in the operator's words: when it pushed, or why it did not.
	const pushLine = $derived.by(() => {
		if (!push) return '';
		const when = localTime(push.at);
		const why = push.reason ? `: ${push.reason}` : '.';
		switch (push.outcome) {
			case 'pushed': {
				const head = push.last_pushed ? ` ${push.last_pushed.slice(0, 12)}` : '';
				const verb = push.forced ? 'Force-pushed' : 'Pushed';
				return `${verb}${head} to the forge ${localTime(push.pushed_at || push.at)}.`;
			}
			case 'up-to-date':
				return `The forge already had the branch at the last push, ${when}.`;
			case 'failed':
				return `The last push failed ${when}${why}`;
			case 'skipped':
				return `The last push was skipped ${when}${why}`;
			case 'merged':
				return `The pull request is merged, so nothing was pushed ${when}${why}`;
			default:
				return `The last push, ${when}: ${push.outcome}${why}`;
		}
	});
	const pushTone = $derived(
		push?.outcome === 'failed'
			? 'text-danger'
			: push?.outcome === 'skipped'
				? 'text-warn'
				: 'text-muted'
	);
</script>

{#if status || push || actions.length}
	<section
		class="rounded border border-line bg-surface p-3 text-sm {className}"
		data-testid="forge-status"
	>
		{#if actions.length}
			<div class="mb-2" data-testid="forge-push-actions">
				<Actions {actions} onEnded={() => onrefresh?.()} />
			</div>
		{/if}
		{#if push}
			<p class="mb-2 text-xs {pushTone}" data-testid="forge-push" data-outcome={push.outcome}>
				<LogText text={pushLine} />
			</p>
		{/if}
		{#if status}
			<h2 class="mb-1 font-medium">
				<a class="underline" href={status.url} target="_blank" rel="external noopener noreferrer"
					>Pull request #{status.pull_request}</a
				>
			</h2>
			<p class="text-xs text-muted">
				Head <code class="rounded bg-ground px-1 text-ink">{head}</code>, read {readAt}.
			</p>

			<h3 class="mt-3 mb-1 font-medium">Required checks</h3>
			{#if status.checks.length}
				<ul class="space-y-1">
					{#each status.checks as check (check.name)}
						<li data-check={check.name}>
							<span class="flex flex-wrap items-baseline gap-2">
								<span
									class="rounded border px-1.5 text-xs {tone(check.state)}"
									data-state={check.state}>{word(check.state)}</span
								>
								<span class="font-medium">{check.name}</span>
								{#if check.url}<a
										class="text-xs underline"
										href={check.url}
										target="_blank"
										rel="external noopener noreferrer"
										aria-label="{check.name} log">log</a
									>{/if}
							</span>
							{#if check.summary}<p class="text-xs text-muted">
									<LogText text={check.summary} />
								</p>{/if}
						</li>
					{/each}
				</ul>
			{:else}
				<p class="text-xs text-muted">None required.</p>
			{/if}

			<h3 class="mt-3 mb-1 font-medium">Reviews</h3>
			{#if status.reviews.length}
				<ul class="space-y-1">
					{#each status.reviews as review, i (i)}
						<li class="flex flex-wrap items-baseline gap-2" data-review={review.author}>
							<span
								class="rounded border px-1.5 text-xs {tone(review.state)}"
								data-state={review.state}>{word(review.state)}</span
							>
							<span class="font-medium">{review.author}</span>
							{#if review.url}<a
									class="text-xs underline"
									href={review.url}
									target="_blank"
									rel="external noopener noreferrer"
									aria-label="{review.author}'s review">review</a
								>{/if}
						</li>
					{/each}
				</ul>
			{:else}
				<p class="text-xs text-muted">None yet.</p>
			{/if}
		{:else}
			<p class="text-xs text-muted" data-testid="forge-no-pull-request">
				No pull request read from the forge yet.
			</p>
		{/if}
	</section>
{/if}
