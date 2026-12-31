<script lang="ts">
	// At the top of the done column: everything accepted and unreleased since each component's
	// last tag (S-0087), and a button to publish it — apply, tag, and push together, as the
	// operator, when the push host action is on (S-0078; the same gate the old automatic push used);
	// while it is off, the banner names it with a Turn on (ADR-0402 § 4). The plan is shown before
	// it runs, same as an acceptance's preview; what happened after, success or flai's error
	// verbatim, same as the review page.
	// Publishing is the one way accepted work reaches the remote (ADR-0067). A clone missing
	// release tags its remote has (S-0174), or behind its remote branch (S-0195), offers nothing to
	// publish and draws flai's Take the remote's commits, main.update, which brings it in step
	// (S-1096, ADR-0429); once that run ends the board asks for the plan again, so that Publish comes
	// back. A flai that sends no such action has UpgradeNotice in its place. A remote that could not
	// be asked is a warning over the plan (S-0174). Accepted items no plan covers are named with why
	// (I-0024).
	// Each item the banner names is a link to it, and so is each artifact ID in flai's text, why an
	// item is left out and a refusal, drawn with LogText (S-1052).
	import { actionsOf } from '$lib/actions';
	import { api } from '$lib/api';
	import Actions from '$lib/components/Actions.svelte';
	import DismissibleNotice from '$lib/components/DismissibleNotice.svelte';
	import HostActionNotice from '$lib/components/HostActionNotice.svelte';
	import IdLink from '$lib/components/IdLink.svelte';
	import LogText from '$lib/components/LogText.svelte';
	import UpgradeNotice from '$lib/components/UpgradeNotice.svelte';
	import { lagging, type RemoteTags, type Unplanned } from '$lib/publish';

	type PendingItem = { id: string; title: string; level: string };
	type PendingPlan = {
		component: { name: string };
		level: string;
		from: string;
		to: string;
		items: PendingItem[];
	};

	let {
		plans,
		enabled,
		remote = null,
		unplanned = [],
		onpublished
	}: {
		plans: PendingPlan[];
		enabled: boolean;
		remote?: RemoteTags | null;
		unplanned?: Unplanned[];
		/** Told after a publish attempt or a take of the remote's commits, success or not, and once the
		 * push host action is turned on here, so the board and the plan can be asked again. */
		onpublished?: () => void;
	} = $props();

	const takes = $derived(actionsOf(remote?.actions));

	let publishing = $state(false);
	let result = $state<string | null>(null);
	let failed = $state<string | null>(null);

	async function publish() {
		if (publishing) return;
		publishing = true;
		result = failed = null;
		try {
			const r = await api('/api/publish', { method: 'POST' });
			const body = await r.json().catch(() => ({}));
			if (!r.ok) {
				failed = body.error ?? r.statusText;
				return;
			}
			const tags: string[] = body.tags ?? [];
			const published: string[] = body.published ?? [];
			result = body.pushed
				? `Published${tags.length ? ` ${tags.join(', ')}` : ''}, pushed.${published.length ? ` Published ${published.join(', ')}.` : ''}`
				: `Applied and tagged locally; not pushed.`;
		} catch (e) {
			failed = e instanceof Error ? e.message : String(e);
		} finally {
			publishing = false;
			onpublished?.();
		}
	}
</script>

{#snippet ids(items: PendingItem[])}
	{#each items as it, i (i)}{i ? ', ' : ''}<IdLink id={it.id} />{/each}
{/snippet}

{#if result}
	<DismissibleNotice
		class="mb-2 rounded border border-good bg-good-soft p-2 text-xs text-good"
		testid="published"
		text={result}
		ondismiss={() => (result = null)}
	/>
{/if}
{#if remote && lagging(remote)}
	<div
		class="mb-2 rounded border border-warn bg-warn-soft p-2 text-xs text-warn"
		role="status"
		data-testid="publish-behind"
	>
		<p class="font-semibold">This clone is behind {remote.remote}:</p>
		<ul class="mt-1 space-y-1">
			{#each remote.behind ?? [] as b (b.component)}
				<li data-testid="publish-missing-tag">
					missing release tag <span class="font-mono">{b.remote}</span> (here {b.local ?? 'none'})
				</li>
			{/each}
			{#if remote.branch}
				<li data-testid="publish-behind-branch">
					<span class="font-mono">{remote.branch.upstream}</span> has commits this clone lacks (at
					<span class="font-mono">{remote.branch.head.slice(0, 12)}</span>, {remote.branch.fetched
						? 'fetched here but not merged'
						: 'not fetched here'})
				</li>
			{/if}
		</ul>
		<p class="mt-1">
			What was accepted since may already be published, so nothing is offered to publish until this
			clone has them.
		</p>
		<div class="mt-1" data-testid="publish-take">
			{#if takes.length}
				<Actions actions={takes} onEnded={() => onpublished?.()} />
			{:else}
				<UpgradeNotice need={{ what: "take the remote's commits from the dashboard" }} />
			{/if}
		</div>
	</div>
{/if}
{#if unplanned.length > 0}
	<div
		class="mb-2 rounded border border-warn bg-warn-soft p-2 text-xs text-warn"
		role="status"
		data-testid="publish-unplanned"
	>
		<p class="font-semibold">Left out of any release:</p>
		<ul class="mt-1 space-y-1">
			{#each unplanned as u (u.id)}
				<li><IdLink id={u.id} /> {u.title ?? ''}: <LogText text={u.reason} /></li>
			{/each}
		</ul>
	</div>
{/if}
{#if plans.length > 0}
	<div
		class="mb-2 rounded border border-warn bg-warn-soft p-2 text-xs text-warn"
		role="status"
		data-testid="publish-pending"
	>
		<p class="font-semibold">Ready to publish:</p>
		<ul class="mt-1 space-y-1">
			{#each plans as p (p.component.name)}
				<li>
					<span class="font-mono">{p.component.name}</span>
					{p.from} → {p.to} ({p.level}): {@render ids(p.items)}
				</li>
			{/each}
		</ul>
		{#if remote?.unchecked}
			<p class="mt-1" data-testid="publish-unchecked">
				<span class="font-semibold">Not checked against {remote.remote}:</span>
				{remote.unchecked}. These may already be published; publishing waits until {remote.remote}
				can be reached.
			</p>
		{:else if enabled}
			<p class="mt-1">
				<button
					type="button"
					class="rounded border border-warn px-2 py-0.5 font-medium disabled:opacity-60"
					onclick={publish}
					disabled={publishing}
					data-testid="publish-now">{publishing ? 'Publishing…' : 'Publish'}</button
				>
			</p>
		{:else}
			<div class="mt-1" data-testid="publish-off">
				<HostActionNotice
					action="push"
					what="Publishing from the board is off until it is on."
					onturnedon={onpublished}
				/>
			</div>
		{/if}
		{#if failed}
			<p class="mt-1" data-testid="publish-refused">
				<span class="font-semibold">Not published:</span>
				<LogText text={failed} />
			</p>
		{/if}
	</div>
{/if}
