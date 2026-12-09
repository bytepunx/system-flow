<script lang="ts">
	// An item's agents at a glance (S-0104, S-0874): a row of round dots, one per indicator of
	// $lib/indicators.ts, each in its hue with its icon centred inside it in the hue's icon colour.
	// The dot and the icon are sized in em, so they grow with the text around them and with the
	// browser's zoom, and an indicator of an agent at work pulses, only where motion is welcome. Each
	// dot is an image named by its title: the agent's activity line on the story's agent's own. An
	// item none is at work on shows nothing. A story's deploy and its checks run each show a blue dot
	// while they run, titled with the step and how long the job has run (ADR-0357). The legend draws
	// given indicators as decoration beside their words.
	import type { StoryActivity } from '$lib/activity';
	import type { CardCloseOut, CardJob, CardRebase } from './BoardCard.svelte';
	import {
		hueClass,
		iconOf,
		itemIndicators,
		knownHue,
		type Indicator,
		type RoleOn,
		type Shown
	} from '$lib/indicators';

	let {
		activity,
		closeout,
		rebase,
		deploy,
		checks,
		roles = [],
		indicators,
		decorative = false
	}: {
		/** What the story's agent is doing (S-0104). */
		activity?: StoryActivity;
		/** The story's close-out job while it runs (S-0874). */
		closeout?: CardCloseOut;
		/** The step of rebase and resolve the story is on (S-0867): closing out shows. */
		rebase?: CardRebase;
		/** The story's deploy while it runs (ADR-0357). */
		deploy?: CardJob;
		/** The story's checks run while it runs (ADR-0357). */
		checks?: CardJob;
		/** The role runs under way on the item, each with its role's indicator. */
		roles?: RoleOn[];
		/** Indicators to draw in place of the item's, as the legend does. */
		indicators?: (Indicator | Shown)[];
		/** Drawn beside words that say the same: hidden from screen readers, and still. */
		decorative?: boolean;
	} = $props();

	const shown = $derived<(Indicator | Shown)[]>(
		indicators ?? itemIndicators({ activity, closeout, rebase, deploy, checks, roles })
	);
	const title = (i: Indicator | Shown) => ('title' in i ? i.title : i.label);
</script>

{#if shown.length}
	<span class="inline-flex shrink-0 items-center gap-[0.25em]" data-testid="agent-indicators">
		{#each shown as i (i.key)}
			{@const Icon = iconOf(i.icon)}
			<span
				class="inline-flex size-[1.7em] shrink-0 items-center justify-center rounded-full {hueClass(
					i.hue
				)} {i.pulses && !decorative ? 'motion-safe:animate-pulse' : ''}"
				role={decorative ? undefined : 'img'}
				aria-label={decorative ? undefined : title(i)}
				aria-hidden={decorative ? 'true' : undefined}
				title={decorative ? undefined : title(i)}
				data-testid={decorative ? 'legend-dot' : 'agent-dot'}
				data-indicator={i.key}
				data-hue={knownHue(i.hue)}
				data-state={'state' in i ? i.state : undefined}
				><Icon class="size-[1em] shrink-0 [stroke-width:2.5]" aria-hidden="true" /></span
			>
		{/each}
	</span>
{/if}
