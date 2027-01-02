<script module lang="ts">
	import type { FlaiNeed } from '$lib/flaineed';
	import { restoreDraft } from '$lib/formdraft';
	import { projectState } from '$lib/project.svelte';

	/** Why a strike failed: flai's words or what this flai lacks, and whether it may have been carried out. */
	type Failure = { words: string; need?: FlaiNeed; unsure: boolean };

	const EMPTY = { reason: '' };
	const draftOf = (id: string) => `strike:${id}`;

	/** The strike of one preference, as far as the operator has got with it. */
	class Strike {
		reason = $state('');
		asking = $state(false);
		busy = $state(false);
		failure = $state.raw<Failure | null>(null);
		/** What flai said beside the strike, once it has struck the preference. */
		struck = $state.raw<string[] | null>(null);

		constructor(id: string) {
			this.reason = restoreDraft(draftOf(id), EMPTY)?.fields.reason ?? '';
			// a reason typed before the page was drawn again is shown where it was typed
			this.asking = this.reason !== '';
		}
	}

	// Kept beside the component, by project and preference, while flai works: a line closed meanwhile
	// and opened again shows that the strike runs, or what became of it.
	const strikes: Record<string, Strike> = {};
</script>

<script lang="ts">
	// What a ledger line of kind preference opens to (S-1141, ADR-0433 § 9 and 10): a rule the delegate
	// inferred, when it applies, its day, the threads, the question, and the answer it came from, and its entry in the
	// operator's record. Strike asks once more in place, says what a strike does, and takes an optional
	// reason, which is kept in the browser until flai has struck the rule or the question is cancelled.
	// A failure says whether the rule may have been struck all the same. Mount one for each line, keyed
	// by the line's key.
	import { onDestroy, tick, untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import { DEFAULT_LAYOUT } from '$lib/filelinks';
	import { needOf } from '$lib/flaineed';
	import { dropDraft, keepDraft } from '$lib/formdraft';
	import type { LedgerLine } from '$lib/ledger';
	import { localTime } from '$lib/localtime';
	import { markdownInto, slug } from '$lib/markdown';
	import { projectHref } from '$lib/projectlinks';
	import IdLink from './IdLink.svelte';
	import LogText from './LogText.svelte';
	import UpgradeNotice from './UpgradeNotice.svelte';

	let {
		line,
		writable,
		onchanged,
		onediting
	}: {
		/** The line; one without a preference draws nothing. */
		line: LedgerLine;
		/** Whether the dashboard can write: only then is there a Strike button. */
		writable: boolean;
		/** Called once flai has struck the preference, so that the page reads the ledger again. */
		onchanged?: () => void | Promise<void>;
		/** Told whether a reason is typed and not sent, or a strike awaits its answer: now, and on each change. */
		onediting?: (editing: boolean) => void;
	} = $props();
	const uid = $props.id();

	const RECORD = 'operator-preferences.md';
	const BUTTON = 'rounded border border-line-strong px-3 py-1 aria-disabled:opacity-50';
	const NOT_SAID = 'The record does not say.';
	const project = projectState.current;
	const key = untrack(() => draftOf(line.preference?.id ?? ''));
	const at = `${project ?? ''}:${key}`;
	const progress = (strikes[at] ??= untrack(() => new Strike(line.preference?.id ?? '')));
	onDestroy(() => {
		if (!progress.busy) delete strikes[at];
	});

	let root = $state<HTMLElement>();
	let opener = $state<HTMLButtonElement>();
	let field = $state<HTMLInputElement>();
	let outcome = $state<HTMLElement>();

	const preference = $derived(line.preference);
	const recordHref = $derived(
		projectHref(
			resolve('/docs/[...path]', { path: `${DEFAULT_LAYOUT.design}/system/${RECORD}` }) +
				(preference?.id ? `#${slug(preference.id)}` : ''),
			projectState.current
		)
	);
	const editing = $derived(
		writable && progress.asking && (progress.busy || progress.reason.trim() !== '')
	);
	$effect(() => {
		const now = editing;
		untrack(() => onediting?.(now));
	});

	function type(value: string) {
		progress.reason = value;
		keepDraft(key, '', EMPTY, { reason: value });
	}
	async function ask() {
		progress.asking = true;
		await tick();
		field?.focus();
	}
	async function cancel() {
		if (progress.busy) return;
		dropDraft(key);
		progress.reason = '';
		progress.failure = null;
		progress.asking = false;
		await tick();
		opener?.focus();
	}

	/** What flai said beside a strike: why the record is not committed, and each other warning. */
	function asides(answer: Record<string, unknown>): string[] {
		const uncommitted = typeof answer.commit_error === 'string' ? answer.commit_error : '';
		const warnings = Array.isArray(answer.warnings) ? answer.warnings.map(String) : [];
		if (!uncommitted) return warnings;
		return [
			`The record is changed but not committed: ${uncommitted}`,
			...warnings.filter((w) => !w.includes(uncommitted))
		];
	}

	/** Asks flai to strike the preference: what it said beside it, or why it failed. */
	async function send(id: string): Promise<string[] | Failure> {
		const given = progress.reason.trim();
		let r: Response;
		try {
			r = await api(`/api/preferences/${encodeURIComponent(id)}/strike`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(given ? { reason: given } : {})
			});
		} catch {
			return { words: 'The connection was lost before the answer came.', unsure: true };
		}
		const answer = ((await r.json().catch(() => null)) ?? {}) as Record<string, unknown>;
		if (r.ok) return asides(answer);
		if (r.status === 501)
			return {
				words: '',
				need: needOf(answer) ?? { what: 'strike a preference from the dashboard' },
				unsure: false
			};
		const words =
			typeof answer.error === 'string' && answer.error
				? answer.error
				: r.statusText || `HTTP ${r.status}`;
		// with no flai connected nothing was sent; any other failure past flai's own refusals leaves it open
		return { words, unsure: r.status >= 500 && r.status !== 503 };
	}

	async function strike(event: SubmitEvent) {
		event.preventDefault();
		if (progress.busy || !preference) return;
		progress.busy = true;
		progress.failure = null;
		const got = await send(preference.id);
		progress.busy = false;
		if (!Array.isArray(got)) {
			progress.failure = got;
			return;
		}
		dropDraft(key, project);
		const here = root?.contains(document.activeElement);
		progress.reason = '';
		progress.asking = false;
		progress.struck = got;
		await tick();
		// the form had the focus and is gone
		if (here) outcome?.focus();
		await onchanged?.();
	}
</script>

<!-- eslint-disable svelte/no-navigation-without-resolve -- resolve()d above or by the route; only ?project= is added -->
{#snippet record(label: string)}
	<a class="underline" href={recordHref}>{label}</a>
{/snippet}

{#if preference}
	<div
		bind:this={root}
		class="space-y-3 text-sm"
		data-testid="ledger-preference"
		data-preference={preference.id}
	>
		<p class="text-muted">The delegate inferred this rule from what you answered.</p>
		<dl class="space-y-2">
			{#if line.card?.question}
				<div data-testid="preference-question">
					<dt class="text-xs text-muted">The question it came from</dt>
					<dd
						class="prose prose-sm wrap-anywhere [&>:first-child]:mt-0 [&>:last-child]:mb-0"
						{@attach markdownInto(line.card.question.text, '')}
					></dd>
				</div>
			{/if}
			<div>
				<dt class="text-xs text-muted">Rule</dt>
				<dd class="wrap-anywhere" data-testid="preference-rule">
					<LogText text={preference.rule || NOT_SAID} />
				</dd>
			</div>
			<div>
				<dt class="text-xs text-muted">When it applies</dt>
				<dd class="wrap-anywhere" data-testid="preference-applies">
					<LogText text={preference.applies || NOT_SAID} />
				</dd>
			</div>
			<div>
				<dt class="text-xs text-muted">Written on</dt>
				<dd data-testid="preference-since">{preference.since || NOT_SAID}</dd>
			</div>
			<div>
				<dt class="text-xs text-muted">
					{preference.threads.length > 1 ? 'Threads it came from' : 'Thread it came from'}
				</dt>
				<dd data-testid="preference-threads">
					{#if preference.threads.length}
						<ul class="space-y-1">
							{#each preference.threads as id, i (i)}
								<li class="wrap-anywhere">
									{#if i === 0 && line.href}
										<a
											class="font-mono underline"
											href={projectHref(line.href, projectState.current)}
											data-testid="id-link"
											data-id={id}>{id}</a
										>
									{:else}
										<IdLink {id} />
									{/if}
									{#if i === 0 && line.title}{line.title}{/if}
								</li>
							{/each}
						</ul>
					{:else}
						{NOT_SAID}
					{/if}
				</dd>
			</div>
			{#if line.card?.overrule}
				{@const said = line.card.overrule}
				<div data-testid="preference-answer">
					<dt class="text-xs text-muted">
						The answer it came from{said.by ? `, by ${said.by}` : ''}{said.at
							? `, ${localTime(said.at)}`
							: ''}
					</dt>
					<dd
						class="prose prose-sm wrap-anywhere [&>:first-child]:mt-0 [&>:last-child]:mb-0"
						{@attach markdownInto(said.answer, '')}
					></dd>
				</div>
			{/if}
			<div>
				<dt class="text-xs text-muted">Record</dt>
				<dd data-testid="preference-record">
					{@render record(preference.id ? `${preference.id} in ${RECORD}` : RECORD)}
				</dd>
			</div>
		</dl>
		{#if line.card?.missing.length}
			<div class="text-xs text-warn" data-testid="preference-missing">
				<p>What could not be read:</p>
				<ul class="list-disc pl-4">
					{#each line.card.missing as phrase, i (i)}
						<li class="wrap-anywhere"><LogText text={phrase} /></li>
					{/each}
				</ul>
			</div>
		{/if}

		{#if progress.struck}
			<div
				bind:this={outcome}
				class="rounded border border-line bg-good-soft p-2"
				role="status"
				tabindex="-1"
				data-testid="preference-struck"
			>
				<p>{preference.id} is struck. The delegate no longer uses it from its next run on.</p>
				{#each progress.struck as aside, i (i)}
					<p class="mt-1 text-xs wrap-anywhere text-warn"><LogText text={aside} /></p>
				{/each}
			</div>
		{:else if writable && preference.id}
			{#if progress.asking}
				<form
					class="space-y-2 rounded border border-warn bg-warn-soft p-3"
					aria-labelledby="{uid}-ask"
					aria-describedby="{uid}-does"
					onsubmit={strike}
					data-testid="preference-ask"
				>
					<p id="{uid}-ask" class="font-medium">Strike {preference.id}?</p>
					<ul id="{uid}-does" class="list-disc pl-4">
						<li>The rule stops applying at the delegate's next run.</li>
						<li>Its number stays taken.</li>
						<li>Decisions already made stand.</li>
					</ul>
					<label class="block">
						<span class="mb-1 block text-xs text-muted">Reason, optional</span>
						<input
							bind:this={field}
							type="text"
							class="w-full rounded border border-line-strong bg-surface px-2 py-1"
							bind:value={() => progress.reason, type}
							readonly={progress.busy}
							data-testid="preference-reason"
						/>
					</label>
					<div class="flex flex-wrap gap-2">
						<button
							type="submit"
							class="rounded bg-danger px-3 py-1 text-on-primary aria-disabled:opacity-50"
							aria-disabled={progress.busy}
							>{progress.busy ? 'Striking…' : `Strike ${preference.id}`}</button
						>
						<button type="button" class={BUTTON} aria-disabled={progress.busy} onclick={cancel}
							>Cancel</button
						>
					</div>
				</form>
				{#if progress.failure?.need}
					<UpgradeNotice need={progress.failure.need} />
				{:else if progress.failure}
					<div
						class="rounded border border-danger bg-danger-soft p-2 text-danger"
						role="alert"
						data-testid="preference-refusal"
					>
						<p class="wrap-anywhere whitespace-pre-line">
							<LogText text={progress.failure.words} />
						</p>
						<p class="mt-1 text-xs">
							{#if progress.failure.unsure}
								{preference.id} may have been struck all the same: see {@render record(
									'the record'
								)}.
							{:else}
								Nothing was changed.
							{/if}
							{#if progress.reason.trim()}Your reason is still here.{/if}
						</p>
					</div>
				{/if}
			{:else}
				<button bind:this={opener} type="button" class={BUTTON} onclick={ask}
					>Strike {preference.id}…</button
				>
			{/if}
		{/if}
	</div>
{/if}
<!-- eslint-enable svelte/no-navigation-without-resolve -->
