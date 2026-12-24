<script lang="ts" module>
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import type { Action, RunEnd } from '$lib/actions';
	import { projectState } from '$lib/project.svelte';
	import { projectHref } from '$lib/projectlinks';
	import { SETTINGS_ENABLE } from '$lib/storyagents';
	import type { SettingsView } from '$lib/settings';
	import ActionButton from './ActionButton.svelte';

	/**
	 * The host actions turned on only in a shell on the host, which never get a Turn on (ADR-0402
	 * § 4, ADR-0039, ADR-0086, ADR-0158, ADR-0067).
	 */
	export const SHELL_ONLY = ['settings', 'auto-approve', 'auto-upgrade', 'auto-publish'];

	const shellOnly = (h: string) => SHELL_ONLY.includes(h);

	/** Whether the settings host action is on for the project, of settings.get; a read that fails is off. */
	export async function readSettingsOn(): Promise<boolean> {
		try {
			const r = await api('/api/settings');
			const body = (await r.json().catch(() => null)) as SettingsView | null;
			return r.ok && body?.here === true;
		} catch {
			return false;
		}
	}

	const turnOn = (hostAction: string): Action => ({
		method: 'settings.action',
		params: { action: hostAction, on: true },
		label: `Turn on ${hostAction}`,
		follow: { kind: 'answer' }
	});

	const reasonHref = () =>
		`${projectHref(resolve('/docs/[...path]', { path: 'docs/operators/index.md' }), projectState.current)}#what-you-still-do-in-a-shell`;

	export { hostActionGate };
</script>

<script lang="ts">
	// A message's actions (ADR-0402): a button for each whose host action is on, and, in the place of
	// one whose host action is off, which host action that is (§ 4): a Turn on button, running
	// settings.action, while the settings host action is on for the project; while it is off, that
	// settings is turned on in a shell, with its command and a link to the reason (ADR-0039). A host
	// action turned on only in a shell gets no Turn on. Once a Turn on passes, its action's button
	// shows. Whether settings is on is read of settings.get when the page does not say, and only when
	// an action needs it; a read that fails takes it as off. The part under "which is off", the gate,
	// is the module's hostActionGate, which HostActionNotice draws too.
	let {
		actions,
		settings: given,
		onEnded
	}: {
		actions: Action[];
		/** Whether the settings host action is on for the project; read of settings.get when not given. */
		settings?: boolean | null;
		/** Told each action's outcome once its run ends, a Turn on's apart. */
		onEnded?: (action: Action, end: RunEnd) => void;
	} = $props();

	let asked = $state<boolean | null>(null);
	/** The host actions a Turn on here has turned on since the page read the actions. */
	let turnedOn = $state<string[]>([]);

	const settingsOn = $derived(given ?? asked);
	const on = (a: Action) =>
		a.enabled !== false || (!!a.host_action && turnedOn.includes(a.host_action));
	/** Whether an action's place needs to know if settings is on: off, and not only in a shell. */
	const needsSettings = $derived(
		actions.some((a) => !on(a) && !!a.host_action && !shellOnly(a.host_action))
	);

	$effect(() => {
		if (given !== undefined || asked !== null || !needsSettings) return;
		void readSettingsOn().then((v) => (asked = v));
	});
</script>

<!--
	What takes the place of a host action that is off: that it is turned on only in a shell; a Turn on
	while settings is on, which calls onPassed once it passes; or, while settings is off, the command
	that turns settings on in a shell and the reason. Nothing while whether settings is on is unknown.
-->
{#snippet hostActionGate(h: string, settingsOn: boolean | null | undefined, onPassed: () => void)}
	{#if shellOnly(h)}
		<p class="text-muted" data-testid="action-shell-only">
			<code class="rounded bg-ground px-1 text-ink">{h}</code> is turned on only in a shell on the host.
		</p>
	{:else if settingsOn}
		<ActionButton
			action={turnOn(h)}
			onEnded={(end) => {
				if (end.state === 'passed') onPassed();
			}}
		/>
	{:else if settingsOn === false}
		<p class="text-muted" data-testid="action-settings-off">
			Turning it on from here needs the settings host action, which is turned on in a shell on the
			host, in the project:
			<code class="rounded bg-ground px-1 text-ink">{SETTINGS_ENABLE}</code>.
			<!-- eslint-disable svelte/no-navigation-without-resolve -- the path is resolve()d; the rule does not follow the project and hash added to it -->
			<a class="underline" href={reasonHref()} data-testid="action-shell-reason">Why</a>
			<!-- eslint-enable svelte/no-navigation-without-resolve -->
		</p>
	{/if}
{/snippet}

{#if actions.length}
	<div class="flex flex-wrap items-start gap-2" data-testid="actions">
		{#each actions as a, i (`${i}:${a.method}:${a.label}`)}
			{#if on(a)}
				<ActionButton action={a} onEnded={(end) => onEnded?.(a, end)} />
			{:else if !a.host_action}
				<p class="text-xs text-muted" data-testid="action-not-offered">
					{a.label}: the connected flai does not offer
					<code class="rounded bg-ground px-1 text-ink">{a.method}</code>.
				</p>
			{:else}
				{@const h = a.host_action}
				<div class="flex flex-col items-start gap-1 text-xs" data-testid="action-off">
					<p class="text-warn">
						{a.label} needs the
						<code class="rounded bg-ground px-1 text-ink">{h}</code> host action, which is off for this
						project.
					</p>
					{@render hostActionGate(h, settingsOn, () => {
						if (!turnedOn.includes(h)) turnedOn = [...turnedOn, h];
					})}
				</div>
			{/if}
		{/each}
	</div>
{/if}
