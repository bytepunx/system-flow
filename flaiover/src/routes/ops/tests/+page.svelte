<script lang="ts">
	// /ops/tests: the project's manual tiers (S-0985, ADR-0391 §7), flai's tests.manual through
	// /api/tests, asked afresh on load and every 3 s while a tier runs. Each tier shows its suite, its
	// command, what a run spends when its name says, its schedule and next time, whether a run is
	// under way, and its last run's verdict, start, end, first findings with how many more, and log,
	// linked to the log page. Run now posts /api/tests/run, flai's test.run with the tier under the
	// manual-tests host action, which answers once the run ends; meanwhile the tier shows running and
	// the page reads the tiers again, so the run shows when it ends, whoever started it. Save and
	// Clear write the tier's schedule, test_schedules.<tier>, through /api/settings's settings.manifest
	// write, flai's refusal shown under the field, a host action's drawn by Refusal (S-1036). While
	// manual-tests is off, as project.info says or a run's 403 does, the page says that it gates the
	// runs and the schedule, links the Features page that turns it on, draws a 403's refusal with
	// Refusal, its Turn on reading the tiers again once it passes, and disables Run now. A run's
	// error is shown whole, its lines kept, such as the standard error of a flai test whose answer
	// could not be read (S-1035). A 501 draws UpgradeNotice in place of the page (S-1038).
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';
	import type { RunEnd } from '$lib/actions';
	import { api } from '$lib/api';
	import { needOf, type FlaiNeed } from '$lib/flaineed';
	import LogLink from '$lib/components/LogLink.svelte';
	import LogText from '$lib/components/LogText.svelte';
	import Refusal from '$lib/components/Refusal.svelte';
	import UpgradeNotice from '$lib/components/UpgradeNotice.svelte';
	import { localTime } from '$lib/localtime';
	import { refusalOf, type Refusal as HostRefusal } from '$lib/refusal';
	import {
		MANUAL_TESTS_ACTION,
		STRATEGIC_PLACEHOLDERS,
		testScheduleRequest,
		tierSpend,
		type ManualTier,
		type Refusal as FieldRefusal,
		type TestFinding,
		type TestsView
	} from '$lib/settings';

	// How often the page asks again while a tier runs; a run takes minutes.
	const POLL_MS = 3000;

	let data = $state<TestsView | null>(null);
	let error = $state<string | null>(null);
	// The host's flai answered 501: what it cannot do yet.
	let tooOld = $state<FlaiNeed | null>(null);
	const CANNOT: FlaiNeed = { what: 'list or run the manual tiers' };
	// A run was refused with 403: flai's refusal, with the actions that resolve it.
	let refused = $state<HostRefusal | null>(null);
	// The tiers whose Run now this page posted and has had no answer for yet.
	let starting = $state<Record<string, boolean>>({});
	// flai's refusal or error for a tier's Run now but a 403, word for word and whole.
	let runErrors = $state<Record<string, string>>({});
	// Each tier's schedule as typed, and what its Save or Clear came to.
	let drafts = $state<Record<string, string>>({});
	let saving = $state<Record<string, boolean>>({});
	// A write refused for a host action that is off, as the settings host action is, is its refusal.
	let said = $state<Record<string, { ok: boolean; text: string; refusal?: HostRefusal }>>({});

	const off = $derived(!!refused || (!!data && !data.manual_tests_enabled));
	const runs = $derived(
		!!data?.tiers.some((t) => t.running) || Object.values(starting).some(Boolean)
	);
	const spends = $derived(
		(data?.tiers ?? []).flatMap((t) => {
			const s = tierSpend(t.name);
			return s ? [{ name: t.name, spend: s }] : [];
		})
	);
	const features = resolve('/settings/[page]', { page: 'features' });

	const errorText = (e: unknown) => (e instanceof Error ? e.message : String(e));
	const running = (t: ManualTier) => t.running || !!starting[t.name];
	const verdict = (t: ManualTier) =>
		running(t) ? 'running' : !t.last ? 'not run' : t.last.passed ? 'passed' : 'failed';
	const verdictClass = (v: string) =>
		v === 'passed'
			? 'bg-good-soft text-good-strong'
			: v === 'failed'
				? 'bg-danger-soft text-danger'
				: v === 'running'
					? 'bg-warn-soft text-warn'
					: 'bg-surface text-muted';
	const where = (f: TestFinding) =>
		f.path ? (f.line ? `${f.path}:${f.line}` : f.path) : (f.name ?? '');
	const json = { 'content-type': 'application/json' };

	/** Reads the tiers; a failed read keeps what was last shown. */
	async function load() {
		try {
			const r = await api('/api/tests');
			const body = await r.json().catch(() => ({}));
			if (r.status === 501) {
				tooOld = needOf(body) ?? CANNOT;
				return;
			}
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			take(body as TestsView);
			tooOld = error = null;
		} catch (e) {
			error = `Could not read the manual tiers: ${errorText(e)}`;
		}
	}

	/** Shows the tiers, each schedule field holding the tier's schedule until the operator types. */
	function take(view: TestsView) {
		data = view;
		for (const t of view.tiers) if (!(t.name in drafts)) drafts[t.name] = t.schedule;
		if (view.manual_tests_enabled) refused = null;
	}

	/**
	 * Runs a tier now through flai and takes the tiers it answers once the run ends; flai's refusal
	 * is shown word for word, a 403's as the manual-tests host action off.
	 */
	async function runNow(tier: string) {
		starting[tier] = true;
		delete runErrors[tier];
		try {
			const r = await api('/api/tests/run', {
				method: 'POST',
				headers: json,
				body: JSON.stringify({ tier })
			});
			const body = await r.json().catch(() => ({}));
			if (r.ok) {
				take(body as TestsView);
				return;
			}
			if (r.status === 501) {
				tooOld = needOf(body) ?? CANNOT;
				return;
			}
			if (r.status === 403) {
				refused = refusalOf(body, r.statusText);
				return;
			}
			runErrors[tier] = body.error ?? r.statusText;
		} catch (e) {
			runErrors[tier] = errorText(e);
		} finally {
			delete starting[tier];
		}
	}

	/** Writes a tier's schedule, or removes it when empty, through settings.manifest. */
	async function saveSchedule(tier: string, schedule: string) {
		saving[tier] = true;
		delete said[tier];
		try {
			const r = await api('/api/settings', {
				method: 'POST',
				headers: json,
				body: JSON.stringify(testScheduleRequest(tier, schedule))
			});
			const body = await r.json().catch(() => ({}));
			if (!r.ok) {
				const why = Array.isArray(body.refused)
					? (body.refused as FieldRefusal[]).map((x) => x.reason)
					: [];
				const refusal = refusalOf(body, r.statusText);
				said[tier] = {
					ok: false,
					text: why.length ? why.join('; ') : (body.error ?? r.statusText),
					...(refusal.action || refusal.actions.length ? { refusal } : {})
				};
				return;
			}
			drafts[tier] = schedule.trim();
			const done = schedule.trim() ? 'saved' : 'cleared';
			said[tier] = {
				ok: true,
				text: body.commit ? `${done} in ${String(body.commit).slice(0, 7)}` : done
			};
			await load();
		} catch (e) {
			said[tier] = { ok: false, text: errorText(e) };
		} finally {
			delete saving[tier];
		}
	}

	/** A refusal's action ended: once it passes, as a Turn on does, the tiers are read again. */
	function turnedOn(_action: unknown, end: RunEnd) {
		if (end.state !== 'passed') return;
		refused = null;
		void load();
	}

	onMount(() => {
		void load();
		// asked again only while a tier runs: nothing else here changes without the page asking
		const timer = setInterval(() => {
			if (runs) void load();
		}, POLL_MS);
		return () => clearInterval(timer);
	});
</script>

<svelte:head><title>Tests · flaiover</title></svelte:head>

<h1 class="text-2xl font-semibold">Tests</h1>
<p class="mt-1 text-sm text-muted">
	The manual tiers of the project's tests, which run only by name: now, from here, or on a schedule
	flai serve keeps. Each run keeps its record and log under <code class="font-mono"
		>.flai-cache/tests</code
	>, whoever started it.
</p>

{#if error}
	<p class="mt-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger" role="alert">
		<LogText text={error} />
	</p>
{/if}
{#if tooOld}
	<div class="mt-4" data-testid="tests-too-old">
		<UpgradeNotice need={tooOld} />
	</div>
{:else if data === null}
	{#if !error}
		<p class="mt-4 text-sm text-muted">Loading…</p>
	{/if}
{:else}
	{#if off}
		<div
			class="mt-4 rounded border border-warn bg-warn-soft p-3 text-sm text-warn"
			role="status"
			data-testid="tests-off"
		>
			<p>
				The <code class="font-mono">{MANUAL_TESTS_ACTION}</code> host action is off, so no manual
				tier runs, neither by Run now nor on its schedule. Turn it on on the
				<a class="underline" href={features} data-testid="tests-features">Features</a> page.
			</p>
			{#if refused}
				<div class="mt-2" data-testid="tests-refusal">
					<Refusal refusal={refused} onEnded={turnedOn} />
				</div>
			{/if}
			{#each spends as s (s.name)}
				<p class="mt-1" data-testid="tests-off-spend">
					A run of the <code class="font-mono">{s.name}</code> tier spends {s.spend}.
				</p>
			{/each}
		</div>
	{/if}
	{#if data.problems.length}
		<ul
			class="mt-4 rounded border border-warn bg-warn-soft p-3 text-sm text-warn"
			role="status"
			data-testid="tests-problems"
		>
			{#each data.problems as problem (problem)}
				<li><LogText text={problem} /></li>
			{/each}
		</ul>
	{/if}

	{#if data.tiers.length}
		<ul class="mt-6 space-y-3" aria-label="Manual tiers">
			{#each data.tiers as tier (tier.name)}
				{@const v = verdict(tier)}
				{@const spend = tierSpend(tier.name)}
				<li class="rounded border border-line p-3" data-testid="tier" data-tier={tier.name}>
					<div class="flex flex-wrap items-center gap-2 text-sm">
						<h2 class="font-mono font-medium">{tier.name}</h2>
						<span class="text-muted">suite {tier.suite}</span>
						<span class="rounded px-2 py-0.5 text-xs {verdictClass(v)}" data-testid="tier-verdict"
							>{v}</span
						>
					</div>
					<p class="mt-1 text-sm text-muted">
						Runs <code class="font-mono" data-testid="tier-command">{tier.command.join(' ')}</code>
					</p>
					{#if spend}
						<p class="mt-1 text-sm" data-testid="tier-spend">A run spends {spend}.</p>
					{/if}

					<dl class="mt-2 space-y-1 text-sm">
						<div class="flex flex-wrap gap-2">
							<dt class="text-muted">Schedule</dt>
							<dd data-testid="tier-schedule">
								{#if tier.schedule}
									<code class="font-mono">{tier.schedule}</code> (UTC)
								{:else}
									none: it runs only when asked for
								{/if}
							</dd>
						</div>
						{#if tier.next}
							<div class="flex flex-wrap gap-2">
								<dt class="text-muted">Next</dt>
								<dd data-testid="tier-next">{localTime(tier.next)}</dd>
							</div>
						{/if}
						{#if tier.last}
							<div class="flex flex-wrap gap-2">
								<dt class="text-muted">Last run</dt>
								<dd data-testid="tier-last">
									{tier.last.passed ? 'passed' : 'failed'}, started {localTime(
										tier.last.started_at
									)}, ended {localTime(tier.last.ended_at)}
								</dd>
							</div>
							{#if tier.last.log}
								<div class="flex flex-wrap gap-2">
									<dt class="text-muted">Log</dt>
									<dd data-testid="tier-log"><LogLink path={tier.last.log} /></dd>
								</div>
							{/if}
						{:else}
							<div class="flex flex-wrap gap-2">
								<dt class="text-muted">Last run</dt>
								<dd data-testid="tier-last">none kept</dd>
							</div>
						{/if}
					</dl>
					{#if tier.last?.findings.length}
						<ul class="mt-2 space-y-1 text-sm" data-testid="tier-findings">
							{#each tier.last.findings as f, i (i)}
								<li data-testid="tier-finding">
									{#if where(f)}<code class="font-mono">{where(f)}</code>{/if}
									{#if f.path && f.name}<span class="text-muted">{f.name}</span>{/if}
									{#if f.message}<LogText text={f.message} />{/if}
								</li>
							{/each}
						</ul>
					{/if}
					{#if tier.last?.omitted}
						<p class="mt-1 text-sm text-muted" data-testid="tier-omitted">
							{tier.last.omitted} more
						</p>
					{/if}

					<div class="mt-3 flex flex-wrap items-center gap-2">
						<button
							type="button"
							class="rounded bg-primary px-3 py-1 text-sm text-on-primary disabled:opacity-50"
							disabled={running(tier) || off}
							onclick={() => runNow(tier.name)}
							data-testid="tier-run">Run now</button
						>
					</div>
					{#if runErrors[tier.name]}
						<pre
							class="mt-2 text-xs whitespace-pre-wrap text-danger"
							role="alert"
							data-testid="tier-run-error"><LogText text={runErrors[tier.name]} /></pre>
					{/if}

					<div class="mt-3 text-sm">
						<label class="block text-muted" for="schedule-{tier.name}">Schedule</label>
						<div class="mt-1 flex flex-wrap items-center gap-2">
							<input
								id="schedule-{tier.name}"
								class="rounded border border-line-strong bg-surface px-2 py-1 font-mono disabled:opacity-50"
								bind:value={drafts[tier.name]}
								placeholder={STRATEGIC_PLACEHOLDERS.cron}
								disabled={!!saving[tier.name]}
								aria-describedby="schedule-{tier.name}-hint"
								data-testid="tier-schedule-input"
							/>
							<button
								type="button"
								class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
								disabled={!!saving[tier.name] || (drafts[tier.name] ?? '').trim() === tier.schedule}
								onclick={() => saveSchedule(tier.name, drafts[tier.name] ?? '')}
								data-testid="tier-schedule-save">Save</button
							>
							<button
								type="button"
								class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
								disabled={!!saving[tier.name] || !tier.schedule}
								onclick={() => saveSchedule(tier.name, '')}
								data-testid="tier-schedule-clear">Clear</button
							>
						</div>
						<p id="schedule-{tier.name}-hint" class="mt-1 text-xs text-muted">
							A five-field cron expression in UTC, or daily. flai serve runs the tier on it while
							the <code class="font-mono">{MANUAL_TESTS_ACTION}</code> host action is on.
						</p>
						{#if said[tier.name]}
							{@const s = said[tier.name]}
							{#if s.refusal}
								<div class="mt-1" data-testid="tier-schedule-said">
									<Refusal refusal={s.refusal} />
								</div>
							{:else}
								<p
									class="mt-1 text-xs {s.ok ? 'text-good-strong' : 'text-danger'}"
									role={s.ok ? 'status' : 'alert'}
									data-testid="tier-schedule-said"
								>
									<LogText text={s.text} />
								</p>
							{/if}
						{/if}
					</div>
				</li>
			{/each}
		</ul>
	{:else}
		<p class="mt-6 text-sm text-muted" data-testid="tests-none">
			The project declares no manual tier in the <code class="font-mono">tests:</code> of its
			<code class="font-mono">system-flow.yaml</code>.
		</p>
	{/if}
{/if}
