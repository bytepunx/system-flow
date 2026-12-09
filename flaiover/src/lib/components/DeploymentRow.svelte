<script module lang="ts">
	/**
	 * A story's checks run as flai's checks.status answers it through GET /api/items/:id/checks
	 * (Go's checksstate.Run), as much of it as the row reads: whether it runs, the check that runs,
	 * when it started, its outcome once it ended, its log, who asked, and the namespace and commit it
	 * ran against. A story with no run answers running false and nothing else.
	 */
	export type ChecksStatus = {
		story?: string;
		running?: boolean;
		/** The check that runs. */
		current?: string;
		/** passed, failed, timed-out, cancelled, or interrupted, once it ended. */
		outcome?: string;
		started?: string;
		ended?: string;
		/** The run's log, from the project's root: .flai-cache/checks/<story>-<stamp>.log. */
		log?: string;
		asked_by?: string;
		namespace?: string;
		commit?: string;
	};
</script>

<script lang="ts">
	// One story namespace's row on the Deployments page's Overview (S-0663): the story and its
	// title linking its item page, its column, the namespace, the commit and whether it is the
	// branch's head, the last deploy and the last checks run, each with its state, its log, and who
	// asked, and a badge per step that opens Build for a build step and Logs for the others.
	// Its actions are the page's to run, through flai behind the kluster host action: Deploy, for a
	// story deployed at a commit other than its head or whose deploy failed or was interrupted,
	// giving way to Set up deploys when the block names no deploy; Run checks, once the namespace
	// is deployed at its head with a deploy that passed, saying for a story in review that flai
	// serve runs its checks itself, so the click queues nothing (I-0448); and Teardown, which the
	// row asks the operator to confirm before it calls the page.
	// The last deploy and the last checks run are each running, passed, or failed, in words and in
	// colour (ADR-0357 §4, S-0921). The deploy runs while kluster's lock names a deploy against the
	// namespace or its record says running, and shows the board card's pulsing blue deploying dot,
	// titled with the step that runs. The checks run runs while the story's checks status, which the
	// page reads and passes in, says so, and shows the pulsing blue checking dot, titled with the
	// check that runs; once it ended, the namespace's record says how its last run since the deploy
	// went. Its log is a pane that folds, a LogFeed read through flai's log.read (/api/log,
	// ADR-0300): the running run's log, followed live and open while it runs, else the record's, folded
	// once the run ended; the reader opens or folds it at any time. A flai with no log path sends the
	// end of the log alone, which the row shows as it is. Each log file it names, the checks run's
	// and the failed step's, links the log page, and a log path in its error does too (S-0785); the
	// folder of a deploy's step logs is no file, so Its log opens Logs, which links each step's.
	// The column is named, toned, and open for a deploy by its lane's kind (S-0758).
	import type { Flow } from '$lib/lanes';
	import type { KlusterDeployment, KlusterStep } from '$lib/server/repo';
	import { isActive, isUnderway, isWaiting, kindOf, stateTitle } from '$lib/workflow';
	import { localTime } from '$lib/localtime';
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import type { LogRead } from '$lib/logs';
	import AgentDot from './AgentDot.svelte';
	import type { CardJob } from './BoardCard.svelte';
	import LogFeed, { type LogPart } from './LogFeed.svelte';
	import LogLink from './LogLink.svelte';
	import LogText from './LogText.svelte';

	let {
		deployment,
		flow,
		checks,
		deployable = true,
		busy = false,
		onDeploy,
		onChecks,
		onTeardown,
		onSetup,
		onLogs,
		onBuild
	}: {
		/** The story namespace's deployment, as kluster.deployments answers it. */
		deployment: KlusterDeployment;
		/** The board's lanes and moves, which say what the story's column is. */
		flow: Flow;
		/**
		 * The story's checks run as checks.status answers it (ADR-0357 §4): while it runs, the row
		 * shows it running, the check that runs, and its log followed live; absent, or ended, the row
		 * shows the namespace's record of the last run since the deploy.
		 */
		checks?: ChecksStatus;
		/** Whether the block names a deploy; without one, Deploy gives way to Set up deploys. */
		deployable?: boolean;
		/** Whether a job runs or the kluster host action is off: every action is disabled. */
		busy?: boolean;
		/** Deploys the story again, at its branch's head. */
		onDeploy?: (story: string) => void;
		/** Runs the story's checks against its namespace. */
		onChecks?: (story: string) => void;
		/** Tears the story's namespace down, once the operator has confirmed it here. */
		onTeardown?: (story: string) => void;
		/** Opens the page's Setup, where the block's deploy is named. */
		onSetup?: () => void;
		/** Opens Logs at the namespace, and at the step given. */
		onLogs?: (namespace: string, step?: string) => void;
		/** Opens Build at the namespace, and at the build step given. */
		onBuild?: (namespace: string, step: string) => void;
	} = $props();

	const button = 'rounded px-3 py-1 text-sm disabled:opacity-50';

	// Whether the operator is asked to confirm the namespace's teardown.
	let confirming = $state(false);

	const d = $derived(deployment);
	// the last job's log is its failed step's when it is a file, else its steps' logs' folder
	const failedLog = $derived(d.log?.endsWith('.log') ? d.log : undefined);
	const href = $derived(resolve('/items/[id]', { id: deployment.story }));
	// the story's column; a flai older than S-0663 sends the story's status alone
	const column = $derived(d.column ?? d.status);
	// named as the Deployments page names it: the board's first active lane in progress, its first
	// waiting lane in review, any other by its title; an active lane's badge as work under way
	const leadsKind = $derived(
		flow.lanes.find((l) => l.kind === kindOf(flow, column))?.name === column
	);
	const columnText = $derived(
		isActive(flow, column) && leadsKind
			? 'in progress'
			: isWaiting(flow, column) && leadsKind
				? 'in review'
				: stateTitle(flow, column)
	);
	const tone = $derived(
		isActive(flow, column)
			? 'ml-1 rounded bg-info-soft px-2 py-0.5 text-xs text-info'
			: 'ml-1 rounded bg-surface px-2 py-0.5 text-xs text-muted'
	);
	const open = $derived(isUnderway(flow, column));
	const commit = $derived(short(d.commit));
	const behind = $derived(!!d.head && d.head !== d.commit);
	const redeployable = $derived(
		open && (behind || d.outcome === 'failed' || d.outcome === 'interrupted')
	);
	const checkable = $derived(!!d.at_head && d.outcome === 'passed');
	// in review flai serve runs the checks itself, so Run checks queues nothing there
	const reviewed = $derived(checkable && isWaiting(flow, column));
	// the deploy runs while kluster's lock names a deploy against the namespace, or while its record
	// says running (ADR-0357 §4); the step that runs is the record's
	const deployRunning = $derived(d.job?.kind === 'deploy' || d.outcome === 'running');
	const runningStep = $derived(d.steps.find((s) => s.outcome === 'running')?.name);
	const deployState = $derived(stateOf(deployRunning ? 'running' : d.outcome));
	const deployOutcome = $derived(
		deployRunning
			? runningStep
				? `running, at its ${runningStep} step`
				: 'running'
			: d.failed_step
				? `${d.outcome}, at its ${d.failed_step} step`
				: d.outcome
	);
	// the board card's deploying dot, titled with the step and how long the deploy has run
	const deployJob = $derived<CardJob | undefined>(
		deployRunning ? { step: runningStep, started: d.job?.started_at ?? d.started_at } : undefined
	);
	// who asked for the last job: absent from a shell, and from a flai older than S-0663, which
	// says nothing of who asked
	const askedBy = $derived(d.asked_by || (d.column === undefined ? '—' : 'a shell'));
	const deployWhen = $derived(`${localTime(d.ended_at ?? d.started_at)}, asked by ${askedBy}`);

	// the story's checks run runs, as its checks status says, against this namespace when the status
	// names one; an ended run is the record's, the last since the deploy
	const checksRunning = $derived(
		!!checks?.running && (!checks.namespace || checks.namespace === d.namespace)
	);
	const checksOutcome = $derived(checksRunning ? 'running' : d.checks_outcome);
	const checksState = $derived(stateOf(checksOutcome));
	const checksText = $derived(
		checksRunning
			? checks?.current
				? `running, at its ${checks.current} check`
				: 'running'
			: d.checks_outcome
	);
	// the board card's checking dot, titled with the check that runs and how long the run has run
	const checksJob = $derived<CardJob | undefined>(
		checksRunning ? { step: checks?.current, started: checks?.started ?? '' } : undefined
	);
	const checksWho = $derived(
		checksRunning
			? `at ${short(checks?.commit || d.commit)}, since ${localTime(checks?.started ?? '')}, asked by ${checks?.asked_by || 'a shell or the dashboard'}`
			: `at ${short(d.checks_commit)}, asked by ${d.checks_asked_by || 'a shell or the dashboard'}`
	);
	// the running run's log, else the record's last run's
	const checksLog = $derived(checksRunning ? checks?.log : d.checks_log);
	// the log's pane is open while the run runs and folded once it ended; the reader opens or folds
	// it at any time between
	let feedOpen = $derived(checksRunning);

	function short(commit: string | undefined) {
		return commit ? commit.slice(0, 12) : '—';
	}
	// a deploy's or a checks run's state: running, passed, or failed; another outcome, such as a
	// cancelled checks run, as it is
	function stateOf(o: string | undefined): string {
		if (o === 'running') return 'running';
		if (o === 'passed' || o === 'done') return 'passed';
		if (o === 'failed' || o === 'interrupted' || o === 'timed-out') return 'failed';
		return o ?? '';
	}
	// the checks run's log from an offset, as LogViewer reads one: GET /api/log, flai's log.read
	async function readLog(path: string, offset: number): Promise<LogPart> {
		const r = await api(`/api/log?path=${encodeURIComponent(path)}&offset=${offset}`);
		const body = await r.json().catch(() => ({}));
		if (!r.ok)
			throw new Error(body.error || r.statusText || `the log could not be read (${r.status})`);
		return body as LogRead;
	}
	const isBuild = (s: KlusterStep) => s.name === 'build' || s.name.startsWith('build-');
	// a step's name as the page shows it: a component's build by the component
	const stepLabel = (s: KlusterStep) => (s.name.startsWith('build-') ? s.name.slice(6) : s.name);
	const outcomeClass = (o: string | undefined) =>
		o === 'failed' || o === 'interrupted' || o === 'timed-out'
			? 'text-danger'
			: o === 'passed' || o === 'done'
				? 'text-good-strong'
				: o === 'running'
					? 'text-info'
					: 'text-muted';
	const badgeClass = (o: string | undefined) =>
		o === 'failed' || o === 'interrupted'
			? 'bg-danger-soft text-danger'
			: o === 'passed' || o === 'done'
				? 'bg-good-soft text-good-strong'
				: o === 'running'
					? 'bg-info-soft text-info'
					: 'bg-surface text-muted';

	function openStep(s: KlusterStep) {
		if (isBuild(s)) onBuild?.(d.namespace, s.name);
		else onLogs?.(d.namespace, s.name);
	}

	function tearDown() {
		confirming = false;
		onTeardown?.(d.story);
	}
</script>

<li class="rounded border border-line p-3" data-testid="deployment-row" data-story={d.story}>
	<div class="flex flex-wrap items-baseline justify-between gap-2">
		<p class="text-sm" data-testid="deployment-who">
			<a class="font-mono font-medium underline" {href}>{d.story}</a>
			{#if d.title}<span class="ml-1">{d.title}</span>{/if}
			{#if column}<span class={tone} data-testid="deployment-column">{columnText}</span>{/if}
		</p>
		<div class="flex flex-wrap gap-2">
			{#if redeployable && !deployable}
				<a
					class="{button} border border-line underline"
					href="#setup"
					data-testid="deployment-to-setup"
					onclick={() => onSetup?.()}>Set up deploys</a
				>
			{:else if redeployable}
				<button
					type="button"
					class="{button} bg-primary text-on-primary"
					disabled={busy}
					onclick={() => onDeploy?.(d.story)}>Deploy</button
				>
			{/if}
			{#if checkable}
				<button
					type="button"
					class="{button} border border-line"
					disabled={busy}
					onclick={() => onChecks?.(d.story)}>Run checks</button
				>
			{/if}
			<button
				type="button"
				class="{button} bg-danger text-on-primary"
				disabled={busy || confirming}
				onclick={() => (confirming = true)}>Teardown</button
			>
		</div>
	</div>
	{#if reviewed}
		<p class="mt-1 text-xs text-muted" data-testid="deployment-checks-review">
			In review, flai serve runs the checks itself. Run checks queues nothing: it shows the job that
			waits or runs, or the namespace's record.
		</p>
	{/if}
	<dl class="mt-2 grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1 text-sm">
		<dt class="text-muted">Namespace</dt>
		<dd><code class="font-mono">{d.namespace}</code></dd>
		<dt class="text-muted">Commit</dt>
		<dd>
			<code class="font-mono" title={d.tag} data-testid="deployment-commit">{commit}</code>
			{#if d.at_head}
				<span class="ml-1 text-good-strong" data-testid="deployment-at-head">at its head</span>
			{:else if behind}
				<span class="ml-1 text-warn" data-testid="deployment-behind"
					>behind its head, <code class="font-mono">{short(d.head)}</code></span
				>
			{/if}
			{#if d.head_error}<span class="ml-1 text-muted">{d.head_error}</span>{/if}
		</dd>
		<dt class="text-muted">Last deploy</dt>
		<dd>
			<p
				class="flex items-center gap-1.5 {outcomeClass(deployState)}"
				data-testid="deployment-outcome"
				data-state={deployState}
			>
				{#if deployJob}<AgentDot deploy={deployJob} />{/if}<span>{deployOutcome}</span>
			</p>
			<p class="text-muted" data-testid="deployment-asked-by">{deployWhen}</p>
			<p>
				<a
					class="underline"
					href="#logs"
					data-testid="deployment-logs"
					onclick={() => onLogs?.(d.namespace, d.failed_step)}>Its log</a
				>
			</p>
			{#if failedLog}
				<p data-testid="deployment-failed-log">
					Its {d.failed_step ?? 'failed'} step's log: <LogLink path={failedLog} />
				</p>
			{/if}
		</dd>
		<dt class="text-muted">Last checks</dt>
		<dd data-testid="deployment-checks">
			{#if checksOutcome}
				<p
					class="flex items-center gap-1.5 {outcomeClass(checksState)}"
					data-testid="deployment-checks-outcome"
					data-state={checksState}
				>
					{#if checksJob}<AgentDot checks={checksJob} />{/if}<span>{checksText}</span>
				</p>
				<p class="text-muted" data-testid="deployment-checks-asked-by">{checksWho}</p>
				{#if checksLog}
					{@const log = checksLog}
					<div class="mt-1" data-testid="deployment-checks-log">
						<LogFeed
							step={log}
							label="Its log"
							outcome={checksOutcome}
							follow={checksRunning}
							bind:open={feedOpen}
							read={(offset) => readLog(log, offset)}
						/>
						<p class="mt-1 text-xs text-muted"><LogLink path={log} /></p>
					</div>
				{:else if d.checks_log_tail && !checksRunning}
					<details data-testid="deployment-checks-log">
						<summary class="cursor-pointer underline">Its log</summary>
						<pre
							class="mt-1 max-h-64 overflow-auto rounded bg-surface p-2 font-mono text-xs whitespace-pre-wrap"
							data-testid="deployment-checks-tail">{d.checks_log_tail}</pre>
					</details>
				{/if}
			{:else}
				<p class="text-muted">none since this deploy</p>
			{/if}
		</dd>
	</dl>
	{#if d.error}
		<p class="mt-2 text-sm text-danger" data-testid="deployment-error">
			<LogText text={d.error} />
		</p>
	{/if}
	{#if d.job}
		<p class="mt-2 text-sm" role="status" data-testid="deployment-job">
			kluster {d.job.kind} runs against it, since {localTime(d.job.started_at)}.
		</p>
	{/if}
	{#if confirming}
		<div
			class="mt-2 rounded border border-danger bg-danger-soft p-3 text-sm text-danger"
			role="alertdialog"
			aria-label="Tear down {d.story}'s namespace"
			data-testid="deployment-confirm-teardown"
		>
			<p>
				Tear down {d.story}'s namespace {d.namespace}? The project's teardown removes what its
				deploy made, and flai deletes the namespace.
			</p>
			<div class="mt-2 flex gap-2">
				<button
					type="button"
					class="{button} bg-danger text-on-primary"
					disabled={busy}
					onclick={tearDown}>Tear it down</button
				>
				<button
					type="button"
					class="{button} border border-line"
					onclick={() => (confirming = false)}>Keep it</button
				>
			</div>
		</div>
	{/if}
	{#if d.steps.length}
		<ul
			class="mt-3 flex flex-wrap gap-1 text-xs"
			aria-label="{d.story}'s steps"
			data-testid="deployment-steps"
		>
			{#each d.steps as s, i (`${i}-${s.name}`)}
				<li>
					<a
						class="inline-flex items-center gap-1 rounded px-2 py-0.5 {badgeClass(s.outcome)}"
						href={isBuild(s) ? '#build' : '#logs'}
						data-testid="deployment-step"
						data-step={s.name}
						data-outcome={s.outcome}
						onclick={() => openStep(s)}>{stepLabel(s)} · {s.outcome}</a
					>
				</li>
			{/each}
		</ul>
	{/if}
</li>
