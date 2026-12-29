<script lang="ts">
	// The analyzer's page (S-0228), the role page for the analyzer (S-0420) on the shared agent page
	// (S-0947): its header names it, says whether it is off, running, or idle, says where it reads
	// from, and holds its Run with a focus, which stands for the role page's: it starts the analyzer,
	// looking for the focus chosen or for all of them, through /api/analyzer, saying what flai
	// answered, and the page is asked to load again. Run is disabled, saying why, while the analyzer
	// is off or a run goes: it is on only while its tile on the Agents page is (S-0963), while its
	// block is on there and the analyze host action is on, and the line under Run says which is off
	// and links the tile that turns it on, and, while the analyze host action is off, names it with
	// a Turn on (ADR-0402 § 4). Its Overview has whether the analyze host action is on, or off with
	// its Turn on, and the run under way with its focus and its stream; its runs, each
	// with its focus and report, its settings, and its log a page at a time, each entry with the
	// report it wrote linked on the documents page, are tabs.
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import { editLink } from '$lib/filelinks';
	import {
		ANALYZER_FOCUSES,
		type ActivityEntry,
		type AnalyzerRun,
		type AnalyzerStarted,
		type AnalyzerView
	} from '$lib/strategic';
	import type { Snippet } from 'svelte';
	import LogText from './LogText.svelte';
	import type { Action, RunEnd } from '$lib/actions';
	import { refusalSaid, type Said } from '$lib/refusal';
	import { SHELL_ONLY } from './Actions.svelte';
	import Refusal from './Refusal.svelte';
	import { agentGate, type AgentTile } from '$lib/agents';
	import { turnOnWords } from './AgentPage.svelte';
	import HostActionNotice from './HostActionNotice.svelte';
	import RolePage, { roleWithRuns } from './RolePage.svelte';

	let {
		view,
		onchanged,
		onpage,
		error = null,
		settings,
		tiles = null
	}: {
		view: AnalyzerView;
		onchanged?: () => void;
		/** Asks for another page or page size of the log; the caller fetches it. */
		onpage: (asked: { page: number; size: number }) => void;
		/** A reload that failed, said under the header above what was last shown. */
		error?: string | null;
		/** The analyzer's settings, the Settings tab (S-0533). */
		settings?: Snippet;
		/**
		 * The project's agents as the Agents page shows them (settingsTiles), so that the analyzer is on
		 * only while its tile is (S-0963); null while not known, when its host action alone decides.
		 */
		tiles?: readonly AgentTile[] | null;
	} = $props();

	/** The analyzer as the role page reads a role, from its file and from what the view says. */
	const role = $derived(
		roleWithRuns(
			{
				name: 'analyzer',
				role: 'analyze',
				path: 'design/workflows/roles/analyzer.md',
				item: [],
				trigger: ['asked', 'schedule'],
				action: { name: 'analyze', enabled: view.enabled },
				held: false
			},
			view.runs
		)
	);

	/** How the analyzer stands as its tile on the Agents page says. */
	const gate = $derived(agentGate(tiles, view.enabled, { name: 'analyzer', label: 'Analyzer' }));

	/** The focus asked for; '' asks for all of them. */
	let focus = $state('');
	let running = $state(false);
	let said = $state<Said | null>(null);

	/**
	 * A report's path in a summary: flai names it there (ADR-0099), as `<design>/analysis/<UTC day>-<focus>.md`,
	 * whether the agent's last line named it or flai added `(report …)` to it.
	 */
	const REPORT = /(?:[\w.-]+\/)*analysis\/\d{4}-\d{2}-\d{2}-[\w-]+\.md/;

	/** The report an entry names: a run's report its summary holds, or a report's path in it. */
	function reportOf(e: ActivityEntry): string | null {
		const run = view.runs.find((r) => r.report && e.summary.includes(r.report));
		return run?.report ?? e.summary.match(REPORT)?.[0] ?? null;
	}

	/** A run's focus in the page's words: flai's `all` is what a run asked for no focus has. */
	const focusWord = (f: string) => (f === 'all' || !f ? 'all three' : f);

	async function run() {
		if (running) return;
		running = true;
		said = null;
		try {
			const r = await api('/api/analyzer', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(focus ? { focus } : {})
			});
			const data = (await r.json().catch(() => ({}))) as Partial<AnalyzerStarted>;
			// as flai's journal words it (hostapi describeAnalyze)
			said = r.ok
				? {
						text: `started ${data.command} to analyze, focus ${data.focus}, as ${data.agent} (pid ${data.pid})${data.log ? `; its output: ${data.log}` : ''}`
					}
				: refusalSaid(data, r.statusText, SHELL_ONLY);
		} catch (err) {
			said = { text: `refused: ${err instanceof Error ? err.message : String(err)}` };
		}
		running = false;
		onchanged?.();
	}

	/** An action of a refusal's that passed may have changed the role's state or started it. */
	function onActionEnded(_: Action, end: RunEnd) {
		if (end.state === 'passed') onchanged?.();
	}
</script>

<!-- A report, linked on the documents page, with a control beside it that opens it in the editor (S-0378). -->
{#snippet docLink(path: string)}
	{@const edit = editLink({ path })}
	<a class="underline" href={resolve('/docs/[...path]', { path })}>{path}</a>{#if edit}<button
			type="button"
			class="ml-1 rounded px-1 text-xs text-muted hover:text-ink"
			data-edit={edit.path}
			aria-label={edit.label}
			title={edit.label}
			onclick={edit.open}
			><svg
				viewBox="0 0 16 16"
				width="12"
				height="12"
				fill="none"
				stroke="currentColor"
				stroke-width="1.5"
				aria-hidden="true"><path d="M11 2.5 13.5 5 5 13.5H2.5V11z" /></svg
			></button
		>{/if}
{/snippet}

{#snippet controls()}
	<div class="mt-2 flex flex-wrap items-center gap-2">
		<label class="text-muted" for="analyzer-focus">Focus</label>
		<select
			id="analyzer-focus"
			class="rounded border border-line-strong bg-surface px-2 py-1"
			bind:value={focus}
			disabled={!gate.on || !!view.run}
			data-testid="analyzer-focus"
		>
			<option value="">all three</option>
			{#each ANALYZER_FOCUSES as f (f)}
				<option value={f}>{f}</option>
			{/each}
		</select>
		<button
			type="button"
			class="rounded border border-line-strong px-2 py-1 hover:bg-raised disabled:opacity-60"
			disabled={!gate.on || !!view.run || running}
			onclick={() => void run()}
			data-testid="analyzer-run">{running ? 'Running…' : 'Run'}</button
		>
	</div>
	{#if !gate.on}
		<p class="mt-2 text-muted" data-testid="analyzer-run-off">
			{#if !gate.actionOn}
				The analyze host action is off for this project, so flai serve cannot run the analyzer here.
			{:else if gate.blockOff}
				The {gate.blockOff.label} is turned off on the Agents page, so flai serve cannot run the analyzer
				here.
			{/if}
			{@render turnOnWords(gate, 'analyze')}
		</p>
		{#if !gate.actionOn}
			<div class="mt-1"><HostActionNotice action="analyze" onturnedon={onchanged} /></div>
		{/if}
	{:else if view.run}
		<p class="mt-2 text-muted" data-testid="analyzer-run-busy">
			An analyzer is running, focus {focusWord(view.run.focus)}; one runs at a time, so Run waits
			for it to end.
		</p>
	{/if}
	{#if said}
		<p class="mt-2" role="status" data-testid="analyzer-said"><LogText text={said.text} /></p>
		{#if said.rest}
			<div class="mt-1"><Refusal refusal={said.rest} onEnded={onActionEnded} /></div>
		{/if}
	{/if}
{/snippet}

{#snippet currentFocus(r: AnalyzerRun)}
	<dt class="text-muted">Focus</dt>
	<dd data-testid="analyzer-current-focus">{focusWord(r.focus)}</dd>
{/snippet}

{#snippet runHead()}
	<th class="py-1 pr-4 font-normal">Focus</th>
	<th class="py-1 pr-4 font-normal">Report</th>
{/snippet}

{#snippet runCells(r: AnalyzerRun)}
	<td class="py-1 pr-4" data-testid="analyzer-run-focus">{focusWord(r.focus)}</td>
	<td class="py-1 pr-4" data-testid="analyzer-run-report"
		>{#if r.report}{@render docLink(r.report)}{:else}—{/if}</td
	>
{/snippet}

{#snippet entryReport(e: ActivityEntry)}
	{@const report = reportOf(e)}
	<p class="text-xs" data-testid="analyzer-entry-report">
		{#if report}report {@render docLink(report)}{:else}<span class="text-muted">no report</span
			>{/if}
	</p>
{/snippet}

{#snippet intro()}
	Read from <code>{view.activity.path}</code> and from what flai serve knows of the analyzer's runs.
	Its reports are under <code>design/analysis</code>.
{/snippet}

<RolePage
	{role}
	activity={view.activity}
	{onchanged}
	title="Analyzer"
	{intro}
	page={view.activity_page}
	{onpage}
	{error}
	on="flai serve starts the analyzer when you Run it, and when analysis.schedule comes round."
	actions={controls}
	{settings}
	currentFields={currentFocus}
	{runHead}
	{runCells}
	entryExtra={entryReport}
	{tiles}
/>
