<script lang="ts">
	// What a page cannot show because the flai on the host is too old (S-1038, E-0043 § C), in place
	// of telling the operator to upgrade flai in a shell: one sentence saying what this flai cannot do
	// yet and the release that can, then the Upgrade flai action, host.upgrade followed by the upgrade
	// watch to its end as the Host page shows it, and a Reload once it passes. While the host host
	// action is off, S-1032's gate says so in the button's place (Actions.svelte): a Turn on while
	// settings is on, the shell command while it is off. Whether host is on is read of /api/host when
	// the page does not say; a read that fails takes it as off.
	import { api } from '$lib/api';
	import type { RunEnd } from '$lib/actions';
	import { needWords, upgradeAction, type FlaiNeed } from '$lib/flaineed';
	import Actions from './Actions.svelte';

	let {
		need,
		host: given,
		settings,
		onReload = () => location.reload()
	}: {
		need: FlaiNeed;
		/** Whether the host host action is on for the project; read of /api/host when not given. */
		host?: boolean | null;
		/** Whether the settings host action is on, passed to the gate; read by it when not given. */
		settings?: boolean | null;
		/** Reloads the page once the upgrade passed, so it asks the new flai. */
		onReload?: () => void;
	} = $props();

	let asked = $state<boolean | null>(null);
	let upgraded = $state(false);

	const hostOn = $derived(given ?? asked);

	$effect(() => {
		if (given !== undefined || asked !== null) return;
		void (async () => {
			try {
				const r = await api('/api/host');
				const body = (await r.json().catch(() => null)) as { host_enabled?: unknown } | null;
				asked = r.ok && body?.host_enabled === true;
			} catch {
				asked = false;
			}
		})();
	});

	function ended(end: RunEnd) {
		upgraded = end.state === 'passed';
	}
</script>

<div
	class="flex flex-col items-start gap-2 rounded border border-warn bg-warn-soft px-3 py-2 text-sm"
	role="status"
	data-upgrade-notice
>
	<p data-testid="upgrade-need">{needWords(need)}</p>
	{#if hostOn !== null}
		<Actions actions={[upgradeAction(hostOn)]} {settings} onEnded={(_, end) => ended(end)} />
		{#if upgraded}
			<button
				type="button"
				class="rounded border border-line-strong bg-surface px-2 py-0.5 text-ink"
				data-testid="upgrade-reload"
				onclick={() => onReload()}>Reload</button
			>
		{/if}
	{/if}
</div>
