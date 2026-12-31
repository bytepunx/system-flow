<script lang="ts">
	// How git stands in the project's main checkout, a section for each part of main.status (S-1096,
	// ADR-0429): the branch checked out and, off main, the commits main lacks with the ways back; the
	// remote, or the form that adds it; the stashes Set the changes aside made, each with Restore the
	// changes; and the finished stories' branches left on origin, each with its deletion. Which ways
	// back there are is flai's to say, in the actions it serves. Each button is Actions', which follows
	// the run and shows a refusal with its own actions; the remote's runs main.remote the same way
	// with the URL typed. A host action that is off has HostActionNotice in its buttons' place, once.
	// The page is told when a run ends, passed or not, to read the state again; what a passed run did
	// is said at the top when the section it was in goes away with it.
	import type { Action, RunEnd } from '$lib/actions';
	import { addRemote, type CheckoutView } from '$lib/checkout';
	import { localTime } from '$lib/localtime';
	import ActionButton from './ActionButton.svelte';
	import Actions from './Actions.svelte';
	import HostActionNotice from './HostActionNotice.svelte';
	import IdLink from './IdLink.svelte';
	import LogText from './LogText.svelte';

	let {
		status,
		settings,
		onchanged
	}: {
		status: CheckoutView;
		/** Whether the settings host action is on, passed to the notices; read by them when not given. */
		settings?: boolean | null;
		/** Called when a run ended or a host action was turned on, to read the state again. */
		onchanged?: () => void;
	} = $props();

	let url = $state('');
	let said = $state<string | null>(null);

	const waits = $derived(
		status.rebase && status.merge
			? 'A rebase and a merge wait'
			: status.rebase
				? 'A rebase waits'
				: status.merge
					? 'A merge waits'
					: null
	);
	const more = $derived(status.ahead_count - status.ahead.length);
	const held = $derived(
		status.ahead_count === 1
			? 'it'
			: status.ahead_story === status.checked
				? 'them'
				: 'at least one of them'
	);
	/** Whether a branch's deletion is not on: the forge host action is off. */
	const forgeOff = $derived(
		status.branches.some((b) => b.actions.some((a) => a.host_action && a.enabled === false))
	);
	const plural = (n: number, one: string) => `${n} ${one}${n === 1 ? '' : 's'}`;
	const holdText = (hold: string) =>
		hold === 'dirty_main' ? 'held back' : "held back by the merge queue's check of main";

	/** A run ended: the state is read again; keep says its outcome stays beside its button. */
	function ended(end: RunEnd, keep = false) {
		said = end.state === 'passed' && !keep ? (end.detail ?? 'Done') : null;
		if (end.state === 'passed' && !keep) url = '';
		onchanged?.();
	}
	const gone = (_: Action, end: RunEnd) => ended(end);
	const kept = (_: Action, end: RunEnd) => ended(end, true);
</script>

{#snippet branch(name: string)}
	{@const story = /^story\/(S-\d+)$/.exec(name)?.[1]}
	<code class="rounded bg-ground px-1 text-ink"
		>{#if story}story/<IdLink id={story} />{:else}{name}{/if}</code
	>
{/snippet}

<div data-testid="main-checkout">
	{#if said}
		<p class="mt-4 text-sm text-good" role="status" data-testid="checkout-said">
			<LogText text={said} />
		</p>
	{/if}
	{#if waits}
		<p
			class="mt-4 rounded border border-warn bg-warn-soft p-3 text-sm text-warn"
			role="status"
			data-testid="checkout-waits"
		>
			{waits} in the main checkout to be finished or abandoned there. Until then nothing is restored and
			the branch is not changed.
		</p>
	{/if}

	<section class="mt-6" aria-label="Branch" data-testid="checkout-branch">
		<h2 class="text-lg font-semibold">Branch</h2>
		{#if !status.main}
			<p class="mt-1 text-sm text-warn">
				{#if status.checked}It is on {@render branch(status.checked)}.{:else}It is on no branch.{/if}
				flai cannot tell which branch is the project's main one.
			</p>
		{:else if status.on_main}
			<p class="mt-1 text-sm text-muted">
				It is on {@render branch(status.main)}, the main branch.
			</p>
		{:else}
			<p class="mt-1 text-sm text-warn" data-testid="checkout-off-main">
				{#if status.checked}It is on {@render branch(status.checked)}, and{:else}It is on no branch,
					and{/if}
				the main branch is {@render branch(status.main)}. Accepted work lands where it is until it
				is put back.
			</p>
			{#if status.ahead_count}
				<p class="mt-2 text-sm">
					It has {plural(status.ahead_count, 'commit')} that {@render branch(status.main)} lacks{#if status.ahead_wip},
						some of the board's files among them{/if}:
				</p>
				<ul class="mt-1 space-y-0.5 text-sm" data-testid="checkout-ahead">
					{#each status.ahead as c (c.commit)}
						<li>
							<code class="text-xs text-muted">{c.commit.slice(0, 12)}</code>
							<LogText text={c.subject} />
						</li>
					{/each}
					{#if more > 0}<li class="text-muted">and {more} more</li>{/if}
				</ul>
				{#if !status.fast_forward}
					<p class="mt-1 text-sm text-muted" data-testid="checkout-diverged">
						{@render branch(status.main)} has commits of its own since, so it cannot be brought to them
						as they are.
					</p>
				{/if}
				{#if status.ahead_story}
					<p class="mt-1 text-sm text-muted" data-testid="checkout-story">
						{@render branch(status.ahead_story)}, a story's branch, holds {held}, and a story's
						commits reach {@render branch(status.main)} only when you accept the story.
					</p>
				{/if}
				{#if !status.ahead_kept}
					<p class="mt-1 text-sm text-warn" data-testid="checkout-unkept">
						No branch or tag holds them, so leaving them would lose them.
					</p>
				{/if}
			{/if}
			<div class="mt-2"><Actions actions={status.actions} {settings} onEnded={gone} /></div>
		{/if}
	</section>

	<section class="mt-6" aria-label="Remote" data-testid="checkout-remote">
		<h2 class="text-lg font-semibold">Remote</h2>
		{#if status.remote}
			<p class="mt-1 text-sm text-muted">
				Publishing pushes to {status.remote.name},
				<span class="font-mono text-ink">{status.remote.url}</span>.
			</p>
		{:else}
			<p class="mt-1 text-sm text-muted">
				The project has no remote, so nothing can be published. Give the URL of its repository on
				your forge, without a password or a token: the host's git credentials sign in.
			</p>
			{#if status.push_enabled}
				<div class="mt-2 flex flex-wrap items-start gap-2">
					<label class="sr-only" for="checkout-url">URL of the repository</label>
					<input
						id="checkout-url"
						type="text"
						class="w-96 max-w-full rounded border border-line bg-surface px-2 py-0.5 text-sm"
						placeholder="https://example.com/owner/repository.git"
						autocomplete="off"
						spellcheck="false"
						bind:value={url}
						data-testid="checkout-url"
					/>
					<ActionButton action={addRemote(url)} onEnded={(end) => ended(end)} />
				</div>
			{:else}
				<div class="mt-2">
					<HostActionNotice
						action="push"
						what="Turning it on lets this page add the remote, and lets the board publish to it."
						{settings}
						onturnedon={onchanged}
					/>
				</div>
			{/if}
		{/if}
	</section>

	<section class="mt-6" aria-label="Changes set aside" data-testid="checkout-stashes">
		<h2 class="text-lg font-semibold">Changes set aside</h2>
		{#if status.stashes.length}
			<p class="mt-1 text-sm text-muted">
				Uncommitted changes that <b>Set the changes aside</b> kept. Restoring one keeps its stash.
			</p>
			<ul class="mt-2 space-y-3">
				{#each status.stashes as s (s.commit)}
					<li class="text-sm" data-testid="checkout-stash">
						<p>
							{#if s.story}<IdLink id={s.story} />{:else}The merge queue{/if}
							{holdText(s.hold)}, set aside <time datetime={s.at}>{localTime(s.at)}</time>
						</p>
						<ul class="my-1 text-xs text-muted">
							{#each s.paths as path (path)}<li class="font-mono">
									<LogText text={path} />
								</li>{/each}
						</ul>
						<Actions actions={s.actions} {settings} onEnded={kept} />
					</li>
				{/each}
			</ul>
		{:else}
			<p class="mt-1 text-sm text-muted">flai holds no changes set aside.</p>
		{/if}
	</section>

	<section class="mt-6" aria-label="Branches left on origin" data-testid="checkout-branches">
		<h2 class="text-lg font-semibold">Branches left on origin</h2>
		{#if status.branches.length}
			<p class="mt-1 text-sm text-muted">
				Branches of finished stories, as the last fetch saw them on origin.
			</p>
			{#if forgeOff}
				<div class="mt-2">
					<HostActionNotice
						action="forge"
						what="Turning it on lets this page delete a story's branch from origin."
						{settings}
						onturnedon={onchanged}
					/>
				</div>
			{/if}
			<ul class="mt-2 space-y-3">
				{#each status.branches as b (b.branch)}
					<li class="text-sm" data-testid="checkout-origin-branch">
						<p>
							<IdLink id={b.story} />
							<LogText text={b.title} />, {b.state}, at
							<code class="text-xs text-muted">{b.commit.slice(0, 12)}</code>
						</p>
						{#if !forgeOff}
							<div class="mt-1"><Actions actions={b.actions} {settings} onEnded={gone} /></div>
						{/if}
					</li>
				{/each}
			</ul>
		{:else}
			<p class="mt-1 text-sm text-muted">No finished story has a branch left on origin.</p>
		{/if}
	</section>
</div>
