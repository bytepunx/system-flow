<script lang="ts">
	// /ops/checkout: how git stands in the project's main checkout (S-1096, ADR-0429), flai's
	// main.status through /api/checkout, drawn by MainCheckout with a button for each step that puts
	// it right. It is read on load and again when a run of one of them ends, and a failed read keeps
	// what was last shown. A 501 draws UpgradeNotice in place of the page.
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import type { CheckoutView } from '$lib/checkout';
	import { needOf, type FlaiNeed } from '$lib/flaineed';
	import LogText from '$lib/components/LogText.svelte';
	import MainCheckout from '$lib/components/MainCheckout.svelte';
	import UpgradeNotice from '$lib/components/UpgradeNotice.svelte';

	const CANNOT: FlaiNeed = { what: 'show how git stands in the main checkout' };

	let data = $state<CheckoutView | null>(null);
	let error = $state<string | null>(null);
	let tooOld = $state<FlaiNeed | null>(null);

	async function load() {
		try {
			const r = await api('/api/checkout');
			const body = await r.json().catch(() => ({}));
			if (r.status === 501) {
				tooOld = needOf(body) ?? CANNOT;
				return;
			}
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			data = body as CheckoutView;
			tooOld = error = null;
		} catch (e) {
			error = `Could not read the main checkout: ${e instanceof Error ? e.message : String(e)}`;
		}
	}

	onMount(() => void load());
</script>

<svelte:head><title>Main checkout · flaiover</title></svelte:head>

<h1 class="text-2xl font-semibold">Main checkout</h1>
<p class="mt-1 text-sm text-muted">
	How git stands in the project's own checkout on the host, where accepted work lands and from where
	it is published.
</p>

{#if error}
	<p class="mt-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger" role="alert">
		<LogText text={error} />
	</p>
{/if}
{#if tooOld}
	<div class="mt-4" data-testid="checkout-too-old">
		<UpgradeNotice need={tooOld} />
	</div>
{:else if data}
	<MainCheckout status={data} onchanged={load} />
{:else if !error}
	<p class="mt-4 text-sm text-muted">Loading…</p>
{/if}
