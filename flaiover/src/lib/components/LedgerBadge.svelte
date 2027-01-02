<script lang="ts">
	// How many lines of the decision ledger need the operator, beside the Ledger link (S-1141).
	import { ledgerState } from '$lib/ledger.svelte';

	const n = $derived(ledgerState.needsYou);
	const says = $derived(
		n === 1 ? '1 line in the ledger needs you' : `${n} lines in the ledger need you`
	);
</script>

{#if n}
	<span
		class="ml-1 rounded-full bg-primary px-1.5 text-xs text-on-primary"
		data-testid="ledger-nav-count"
		title={says}
		aria-label={says}>{n}</span
	>
{/if}
