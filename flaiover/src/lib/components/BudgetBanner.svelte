<script lang="ts">
	// A provider out of budget holds every agent start on it (S-0534, ADR-0209 §5): flai serve on the
	// host starts none until the limit resets, so every page names each provider held and until when.
	// Not dismissible, since it shows the host's state and goes by itself once the hold clears.
	// A hold on the harness's failed login (S-0855, ADR-0332) says so, and how to renew the login.
	// Each hold carries Clear the hold (S-1039), budget.clear through Actions (ADR-0402), in place of
	// the shell command that clears it by hand. A hold stops starts on every project the host serves,
	// so budget.clear needs the settings host action on for every project, read of settings.get once
	// a hold shows; a read that fails takes it as off. While it is off, Actions says so in the
	// button's place, and the banner names the shell command that turns it on for every project.
	// The clear ends with its answer, so once it passes the banner reads the host's status again,
	// and the hold's line goes with the hold.
	import { api } from '$lib/api';
	import type { Action, RunEnd } from '$lib/actions';
	import { hostFlai, LOGIN_FAILED, loginFailed, type BudgetHold } from '$lib/hostflai.svelte';
	import { localTime } from '$lib/localtime';
	import type { SettingsView } from '$lib/settings';
	import Actions from './Actions.svelte';

	const held = $derived(hostFlai.status?.budget ?? []);

	function outOfBudget(hold: BudgetHold): string {
		const limit = hold.limit ? ` (${hold.limit})` : '';
		return `${hold.provider} is out of budget${limit} until ${localTime(hold.until)}`;
	}

	const HOLDS = '; flai serve holds every agent start on it until then.';
	const PROBING = ' A probe is running to learn whether the limit has reset.';

	function meanwhile(hold: BudgetHold): string {
		return hold.probing ? HOLDS + PROBING : HOLDS;
	}

	// ADR-0332 §3: a failed login has no reset time, so its hold lasts a backoff that a probe ends,
	// and only renewing the login on the host makes that probe clear it.
	function loginFailedOn(hold: BudgetHold): string {
		return `${hold.provider} login failed (${LOGIN_FAILED})`;
	}

	function loginWait(hold: BudgetHold): string {
		return hold.probing
			? '; flai serve holds every agent start on it while a probe runs to learn whether the login works again.'
			: `; flai serve holds every agent start on it until ${localTime(hold.until)}, when a probe tries the login again.`;
	}

	const RENEW = ' Renew the harness’s login on the host, such as with ';
	const RENEW_CLAUDE = 'claude /login';
	const RENEWED = ' for Claude Code, and the next probe clears the hold.';

	/** Whether settings is on for every project, and the command that turns it on so. */
	type HostWide = { on: boolean; enable: string };

	/** settings.get's word on the settings host action for every project; a read that fails is off. */
	async function readHostWide(): Promise<HostWide> {
		try {
			const r = await api('/api/settings');
			const body = (await r.json().catch(() => null)) as SettingsView | null;
			return { on: r.ok && body?.everywhere === true, enable: body?.enable_everywhere ?? '' };
		} catch {
			return { on: false, enable: '' };
		}
	}

	let hostWide = $state<HostWide | null>(null);
	let reading = false;

	$effect(() => {
		if (!held.length || hostWide || reading) return;
		reading = true;
		void readHostWide().then((v) => (hostWide = v));
	});

	/** Clear the hold on the hold's provider key, as actions.ClearHold makes it on the host. */
	function clearHold(hold: BudgetHold, on: boolean): Action {
		return {
			method: 'budget.clear',
			params: { provider: hold.provider },
			label: 'Clear the hold',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled: on
		};
	}

	function cleared(end: RunEnd) {
		if (end.state === 'passed') void hostFlai.refresh();
	}
</script>

{#if held.length}
	<div class="border-b border-warn bg-warn-soft px-4 py-3 text-sm" role="status" data-budget-banner>
		<div class="mx-auto max-w-6xl">
			{#each held as hold (hold.provider)}
				<div
					class="mt-1 flex flex-col items-start gap-1 first:mt-0"
					data-budget-provider={hold.provider}
				>
					<p data-budget-line>
						{#if loginFailed(hold)}
							<span class="font-medium">{loginFailedOn(hold)}</span>{loginWait(hold)}
							{RENEW}<code>{RENEW_CLAUDE}</code>{RENEWED}
						{:else}
							<span class="font-medium">{outOfBudget(hold)}</span>{meanwhile(hold)}
						{/if}
					</p>
					{#if hostWide}
						<Actions actions={[clearHold(hold, hostWide.on)]} onEnded={(_, end) => cleared(end)} />
					{/if}
				</div>
			{/each}
			{#if hostWide && !hostWide.on && hostWide.enable}
				<p class="mt-1 text-xs" data-budget-enable>
					A hold stops starts on every project, so clearing it from here needs the settings host
					action on for every project, turned on in a shell on the host:
					<code>{hostWide.enable}</code>.
				</p>
			{/if}
		</div>
	</div>
{/if}
