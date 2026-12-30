<script lang="ts" module>
	import type { VerifyNeed, VerifyRow, VerifySuiteGroup } from '$lib/review';
	import LogText from './LogText.svelte';

	/** One step of flai verify as its row: its state, name, whether a tier, duration, and a failed step's findings. */
	export { verifyStep };
</script>

<script lang="ts">
	// The tiers of a story's last flai verify by suite (S-0814, ADR-0312): first the story's next
	// moves, each with the suites it needs and how each stands at the head, then one group per suite
	// with its state and its tiers' rows. A tier the report gives no suite, as every tier from an
	// older flai, is its row alone, as the section drew it before suites were recorded.
	type Props = {
		/** The tier rows by suite, as verifyView groups them. */
		suites: VerifySuiteGroup[];
		/** The story's next moves and the suites each needs; none when the report does not say. */
		needs?: VerifyNeed[];
		/** Classes for its place on the page, such as its margin. */
		class?: string;
	};
	let { suites, needs = [], class: className = '' }: Props = $props();

	/** A suite's state on its tone: passed good, else danger. */
	const tone = (passed: boolean) => (passed ? 'text-good' : 'font-medium text-danger');
</script>

{#snippet verifyStep(row: VerifyRow)}
	<li data-testid="verify-step">
		<span class="flex flex-wrap items-baseline gap-2">
			<span
				class={row.state === 'passed'
					? 'text-good'
					: row.state === 'reused'
						? 'text-good opacity-70'
						: row.state === 'failed'
							? 'font-medium text-danger'
							: 'text-muted'}>{row.label}</span
			>
			<span class="font-medium">{row.name}</span>
			{#if row.tier}<span class="text-xs text-muted">tier</span>{/if}
			{#if row.duration}<span class="text-xs text-muted">{row.duration}</span>{/if}
		</span>
		{#if row.findings.length || row.omitted}
			<ul
				class="mt-1 ml-4 space-y-1 rounded border border-danger bg-danger-soft p-2 font-mono text-xs text-danger"
				aria-label="What {row.name} found"
			>
				{#each row.findings as f, j (j)}
					<li>
						{#if f.where}<span class="font-medium">{f.where}{f.message ? ':' : ''}</span>{/if}
						<span class="whitespace-pre-wrap"><LogText text={f.message} /></span>
					</li>
				{/each}
				{#if row.omitted}<li>… {row.omitted} more findings left out</li>{/if}
			</ul>
		{/if}
	</li>
{/snippet}

<div class={className} data-testid="verify-suites">
	{#if needs.length}
		<ul class="mb-2 space-y-1" aria-label="What the next moves need">
			{#each needs as need, i (i)}
				<li class="flex flex-wrap items-baseline gap-x-2" data-testid="verify-need">
					<span class="text-muted">Moving to</span>
					<code class="rounded bg-ground px-1 text-ink">{need.to}</code>
					<span class="text-muted">{need.all ? 'needs every suite:' : 'needs:'}</span>
					{#each need.suites as s, j (s.name)}
						<div
							class={s.passed ? 'text-good' : 'font-medium text-warn'}
							data-testid="verify-need-suite"
							data-passed={s.passed}
						>
							<span class="font-medium">{s.name}</span>
							{s.label}{j < need.suites.length - 1 ? ',' : ''}
						</div>
					{/each}
					{#if need.rule}
						<span class="text-xs text-muted">({need.rule})</span>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
	<ul class="space-y-1">
		{#each suites as group, i (i)}
			{#if group.name}
				<li data-testid="verify-suite" data-suite={group.name}>
					<span class="flex flex-wrap items-baseline gap-2">
						<span class="font-medium">{group.name}</span>
						<span class="text-xs text-muted">suite</span>
						<span class={tone(group.passed)}>{group.label}</span>
					</span>
					<ul class="mt-1 ml-4 space-y-1">
						{#each group.rows as row, j (j)}
							{@render verifyStep(row)}
						{/each}
					</ul>
				</li>
			{:else}
				{#each group.rows as row, j (j)}
					{@render verifyStep(row)}
				{/each}
			{/if}
		{/each}
	</ul>
</div>
