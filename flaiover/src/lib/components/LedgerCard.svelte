<script module lang="ts">
	import { projectState } from '$lib/project.svelte';
	import { restoreDraft } from '$lib/formdraft';
	import type { Overruled } from '$lib/ledger';
	import type { Refusal as Refused } from '$lib/refusal';

	type Fields = { answer: string; preference: string; applies: string };
	type Finding = { level: string; rule: string; path: string; line: number; message: string };
	/** Why an overrule did not go through: flai's refusal, or no answer, so that it may have. */
	type Failure =
		| { lost: true; message: string }
		// stopped is true where flai failed at the work, which may have written a part of it
		| { lost: false; stopped: boolean; refusal: Refused; findings: Finding[] };

	const BLANK: Fields = { answer: '', preference: '', applies: '' };

	/** The overrule of one decision, as far as the operator has got with it. */
	class Overrule {
		fields = $state<Fields>({ ...BLANK });
		open = $state(false);
		busy = $state(false);
		/** It was sent with no answer typed. */
		unanswered = $state(false);
		failure = $state.raw<Failure | null>(null);
		done = $state.raw<Overruled | null>(null);

		constructor(kept: Fields | undefined) {
			if (!kept) return;
			this.fields = kept;
			this.open = true;
		}
		/** Whether any field holds text. */
		get typed(): boolean {
			return Object.values(this.fields).some((v) => v.trim() !== '');
		}
		clear() {
			this.fields = { ...BLANK };
			this.open = this.unanswered = false;
			this.failure = null;
		}
	}

	// Kept beside the component, by project and decision: when the ledger is read again the line may
	// move to another list, which mounts its card anew, also while an overrule is being carried out.
	const overrules: Record<string, Overrule> = {};

	/** The overrule whose draft is kept under key, begun from that draft when the page has none yet. */
	function overruleOf(key: string): Overrule {
		const id = `${projectState.current ?? ''}:${key}`;
		return (overrules[id] ??= new Overrule(restoreDraft(key, BLANK)?.fields));
	}
</script>

<script lang="ts">
	// What a line of the decision ledger opens to (S-1141, ADR-0433 § 10), for every kind of line but a
	// preference. On a decision: the question, the options with the one chosen, the reason, the
	// source, what was built on it since, the operator's overrule, and the thread. On a line that
	// needs the operator: the question, why it is theirs, and the act; they answer on the thread.
	// Where the decision can be overruled, a form takes the operator's answer under flai's own words on
	// what the overrule does and cannot undo. What is typed is kept in the browser by project, thread,
	// and decision until the overrule went through or the operator discards it. A decision that can no
	// longer be overruled keeps it to be read and copied.
	import { tick, untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import { dropDraft, keepDraft } from '$lib/formdraft';
	import {
		overruling,
		readOverruled,
		type LedgerLine,
		type OverruleRequest,
		type Source
	} from '$lib/ledger';
	import { localTime, localTimes } from '$lib/localtime';
	import { markdownInto, slug } from '$lib/markdown';
	import { refusalOf } from '$lib/refusal';
	import IdLink from './IdLink.svelte';
	import LogText from './LogText.svelte';
	import Refusal from './Refusal.svelte';

	let {
		line,
		writable,
		onchanged,
		onediting
	}: {
		line: LedgerLine;
		/** Whether the dashboard can write; without it nothing can be overruled here. */
		writable: boolean;
		/** Called once an overrule went through, so that the page reads the ledger again. */
		onchanged?: () => void;
		/**
		 * Told on mount and at each change whether the form holds typed text or an overrule is being
		 * carried out. While it does, the page keeps the line, also when it has left the ledger; false
		 * says that the operator is done with it. Closing the card tells nothing: the text is still kept.
		 */
		onediting?: (held: boolean) => void;
	} = $props();
	const uid = $props.id();

	let root = $state<HTMLElement>();
	let answerField = $state<HTMLTextAreaElement>();
	let openButton = $state<HTMLButtonElement>();
	let outcome = $state<HTMLElement>();

	const card = $derived(line.card);
	const decided = $derived(line.decision !== undefined && line.kind !== 'preference');
	const act = $derived(line.why?.act ?? card?.act);
	/** The recommendation, unless the option chosen is that very text. */
	const recommendation = $derived.by(() => {
		const r = card?.recommendation;
		return r && !card.options.some((o) => o.text.startsWith(r.text)) ? r : null;
	});

	const draftKey = $derived(`overrule:${line.thread}:${line.decision ?? ''}`);
	const form = $derived(overruleOf(draftKey));
	const verdict = $derived(overruling(line));
	/** Whether the ledger has the overrule that was typed, but flai stopped before the rest of it: the
	 * same call again does the rest. */
	const unfinished = $derived(
		!!form.failure &&
			!form.failure.lost &&
			form.failure.stopped &&
			form.fields.answer.trim() === line.overrule?.answer.trim()
	);
	const sendable = $derived(writable && (verdict.can || unfinished));
	const held = $derived(form.busy || form.typed);
	const shown = $derived(form.busy || (sendable ? form.open : form.typed));
	/** Why what was typed can no longer be sent. */
	const stuck = $derived.by(() => {
		if (form.busy || sendable) return '';
		return verdict.can ? 'The dashboard is read-only.' : verdict.words;
	});

	$effect(() => {
		const now = held;
		untrack(() => onediting?.(now));
	});

	// An overrule whose answer never came, or that another tab sent, is seen here once the ledger has
	// it: what was typed went through, and is not left behind as text that cannot be sent.
	$effect(() => {
		const made = line.overrule;
		if (!made || form.busy || (form.failure && !form.failure.lost)) return;
		const { answer, preference } = form.fields;
		if (!answer.trim() || answer.trim() !== made.answer.trim()) return;
		if (preference.trim() && !made.preference) return;
		form.clear();
		dropDraft(draftKey);
	});

	function keep() {
		form.unanswered = false;
		keepDraft(draftKey, '', BLANK, $state.snapshot(form.fields));
	}

	async function open() {
		form.open = true;
		await tick();
		answerField?.focus();
	}

	async function discard() {
		form.clear();
		dropDraft(draftKey);
		await tick();
		openButton?.focus();
	}

	function request(fields: Fields, decision: string): OverruleRequest {
		const preference = fields.preference.trim();
		const applies = fields.applies.trim();
		return {
			answer: fields.answer.trim(),
			decision,
			...(preference ? { preference } : {}),
			...(applies ? { applies } : {})
		};
	}

	async function failureOf(r: Response): Promise<Failure> {
		const body = await r.json().catch(() => null);
		// the connection to flai was lost, or flai did not answer in time
		if (r.status === 502 || r.status === 504)
			return { lost: true, message: refusalOf(body).message };
		const refusal = refusalOf(body, r.statusText || `HTTP ${r.status}`);
		return {
			lost: false,
			stopped: r.status === 500,
			refusal: { ...refusal, message: localTimes(refusal.message) },
			findings: Array.isArray(body?.findings) ? body.findings : []
		};
	}

	async function overrule(e: SubmitEvent) {
		e.preventDefault();
		// the line may change while flai works: the rest is about the one the operator sent
		const sent = form;
		const key = draftKey;
		const project = projectState.current;
		if (sent.busy || !sendable || !line.decision) return;
		sent.failure = null;
		sent.unanswered = !sent.fields.answer.trim();
		if (sent.unanswered) {
			answerField?.focus();
			return;
		}
		sent.busy = true;
		try {
			const r = await api(`/api/threads/${line.thread}/overrule`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify(request(sent.fields, line.decision))
			});
			if (r.ok) sent.done = readOverruled(await r.json());
			else sent.failure = await failureOf(r);
		} catch {
			sent.failure = { lost: true, message: '' };
		}
		if (sent.done) {
			const focused = root?.contains(document.activeElement);
			sent.clear();
			dropDraft(key, project);
			sent.busy = false;
			onchanged?.();
			await tick();
			if (focused) outcome?.focus();
		}
		sent.busy = false;
	}

	const sentence = (words: string) => words.charAt(0).toUpperCase() + words.slice(1);
	const sourceHref = (s: Source) =>
		resolve('/docs/[...path]', { path: s.path }) + (s.heading ? `#${slug(s.heading)}` : '');
	const BUTTON = 'rounded border border-line-strong px-2 py-1 text-xs hover:bg-raised';
	const FIELD = 'w-full rounded border border-line-strong bg-surface px-2 py-1 text-sm';
</script>

<!-- Text from a thread is markdown, as the threads' view draws it. -->
{#snippet markdown(text: string)}
	{@const source = text}
	<div
		class="prose prose-sm max-w-none wrap-anywhere [&>:first-child]:mt-0 [&>:last-child]:mb-0"
		{@attach markdownInto(source, '')}
	></div>
{/snippet}

{#snippet by(at: string, author: string)}
	<p class="text-xs text-muted">{author} <span class="font-mono">{localTime(at)}</span></p>
{/snippet}

{#snippet sentences(list: string[])}
	<ul class="list-disc space-y-1 pl-5">
		{#each list as s, i (i)}<li>{@render markdown(s)}</li>{/each}
	</ul>
{/snippet}

<div
	bind:this={root}
	class="space-y-3 text-sm wrap-anywhere"
	data-testid="ledger-card"
	data-line={line.key}
>
	<dl class="space-y-3">
		<div data-field="question">
			<dt class="text-xs text-muted">Question</dt>
			<dd>
				{#if card?.question}
					{@render by(card.question.at, card.question.author)}
					{@render markdown(card.question.text)}
				{:else if line.question}
					{@render markdown(line.question)}
				{:else}
					The question could not be read. The thread has it.
				{/if}
			</dd>
		</div>
		{#if line.why}
			<div data-field="why">
				<dt class="text-xs text-muted">Why it needs you</dt>
				<dd>
					<p><LogText text={sentence(line.why.words)} /></p>
					{#if line.why.said}{@render markdown(line.why.said)}{/if}
					{#if line.why.kind === 'credential'}
						<p class="text-warn">Never write the credential itself on the thread.</p>
					{/if}
				</dd>
			</div>
		{/if}
		{#if act}
			<div data-field="act">
				<dt class="text-xs text-muted">{line.why ? 'Yours to do' : 'What it left to you'}</dt>
				<dd class={line.why ? 'rounded border border-warn bg-warn-soft p-2' : ''}>
					{@render markdown(act)}
					{#if line.why}
						<p class="mt-1 text-xs text-warn">Once it is done, say so on the thread.</p>
					{/if}
				</dd>
			</div>
		{/if}
		{#if decided && card}
			{#if card.verdict}
				<div data-field="verdict">
					<dt class="text-xs text-muted">Decision</dt>
					<dd class="font-medium"><LogText text={card.verdict} /></dd>
				</div>
			{/if}
			{#if card.options.length}
				<div data-field="options">
					<dt class="text-xs text-muted">Options</dt>
					<dd>
						<ul class="mt-1 space-y-1">
							{#each card.options as o, i (i)}
								<li
									class="rounded border px-2 py-1 {o.chosen
										? 'border-primary bg-primary-soft'
										: 'border-line'}"
									data-chosen={o.chosen}
								>
									{#if o.chosen}<span class="text-xs font-medium">Chosen</span>{/if}
									{@render markdown(o.text)}
								</li>
							{/each}
						</ul>
					</dd>
				</div>
			{/if}
		{/if}
		{#if recommendation}
			<div data-field="recommendation">
				<dt class="text-xs text-muted">
					{decided ? 'Recommended before the decision' : 'Recommended to you'}
				</dt>
				<dd>
					{@render by(recommendation.at, recommendation.author)}
					{@render markdown(recommendation.text)}
				</dd>
			</div>
		{/if}
		{#if decided && card}
			<div data-field="reason">
				<dt class="text-xs text-muted">Reason</dt>
				<dd>
					{#if card.reason}{@render markdown(card.reason)}{:else}None was given.{/if}
				</dd>
			</div>
			<div data-field="source">
				<dt class="text-xs text-muted">Source</dt>
				<dd>
					{#if card.source}
						<!-- eslint-disable svelte/no-navigation-without-resolve -- the path is resolve()d; the rule does not follow the heading added to it -->
						<a class="underline" href={sourceHref(card.source)}
							>{card.source.path}{card.source.heading ? ` § ${card.source.heading}` : ''}</a
						>
						<!-- eslint-enable svelte/no-navigation-without-resolve -->
					{:else}
						None.
					{/if}
				</dd>
			</div>
			<div data-field="built">
				<dt class="text-xs text-muted">Built on it since</dt>
				<dd>
					{#if !card.built}
						Nothing: the thread is about no story.
					{:else if !card.built.tasks.length && !card.built.commits.length}
						{card.missing.length ? 'Nothing that flai could read.' : 'Nothing.'}
					{:else}
						{#if card.built.tasks.length}
							<p class="text-xs">Tasks done</p>
							<ul class="list-disc pl-5" data-built="tasks">
								{#each card.built.tasks as t (t.id)}
									<li>
										<IdLink id={t.id} />
										{t.title}
										<span class="font-mono text-xs text-muted">{localTime(t.done)}</span>
									</li>
								{/each}
							</ul>
						{/if}
						{#if card.built.commits.length}
							<p class="text-xs">Commits</p>
							<ul class="list-disc pl-5" data-built="commits">
								{#each card.built.commits as c, i (i)}
									<li>
										<span class="font-mono text-xs">{c.hash.slice(0, 10)}</span>
										<LogText text={c.subject} />
										<span class="font-mono text-xs text-muted">{localTime(c.at)}</span>
									</li>
								{/each}
							</ul>
						{/if}
					{/if}
				</dd>
			</div>
		{/if}
		{#if line.overrule}
			<div data-field="overrule">
				<dt class="text-xs text-muted">Overruled, with this answer</dt>
				<dd>
					{@render by(line.overrule.at, line.overrule.by || 'the operator')}
					{@render markdown(line.overrule.answer)}
					{#if line.overrule.preference}
						<p class="text-xs text-muted">
							A preference was given with it, {line.overrule.preference}.
						</p>
					{/if}
				</dd>
			</div>
		{/if}
		{#if line.thread}
			<div data-field="thread">
				<dt class="text-xs text-muted">{line.why ? 'Answer on the thread' : 'Thread'}</dt>
				<dd>
					{#if line.href}
						<!-- eslint-disable svelte/no-navigation-without-resolve -- the server gives the page's address, project included -->
						<a class="underline" href={line.href} data-testid="ledger-thread"
							>{line.title || 'The thread'}</a
						>
						<!-- eslint-enable svelte/no-navigation-without-resolve -->
						<span class="font-mono text-xs text-muted">{line.thread}</span>
					{:else}
						{line.title} <IdLink id={line.thread} />
					{/if}
				</dd>
			</div>
		{/if}
	</dl>

	{#if !card}
		<p class="text-xs text-danger" data-testid="ledger-missing">
			Could not be read: the details of this line.
		</p>
	{:else if card.missing.length}
		<ul class="text-xs text-danger" data-testid="ledger-missing">
			{#each card.missing as m, i (i)}<li>Could not be read: <LogText text={m} /></li>{/each}
		</ul>
	{/if}

	{#if form.done}
		{@const done = form.done}
		<div
			bind:this={outcome}
			class="space-y-2 rounded border border-line bg-info-soft p-3"
			role="status"
			tabindex="-1"
			data-testid="ledger-done"
		>
			<p class="font-medium">
				{done.resumed
					? 'An earlier attempt had overruled this decision, and the rest is done now.'
					: 'You overruled this decision.'}
			</p>
			{#if done.changed}<p><LogText text={done.changed} /></p>{/if}
			{#if done.did?.does.length}{@render sentences(done.did.does)}{/if}
			{#if done.preference}<p>Preference kept: {done.preference.rule}</p>{/if}
			{#if done.draft}
				<p>Draft story: <IdLink id={done.draft.id} /> {done.draft.title}</p>
			{/if}
			{#if done.did?.cannot_undo.length}
				<p class="text-xs text-muted">Left for you, since flai cannot undo it</p>
				{@render sentences(done.did.cannot_undo)}
			{/if}
			{#if done.next.length}
				<p class="text-xs text-muted">What happens next</p>
				{@render sentences(done.next)}
			{/if}
			{#each done.warnings as w, i (i)}
				<p class="text-warn">Warning: <LogText text={w} /></p>
			{/each}
		</div>
	{/if}

	{#if shown}
		<form
			class="space-y-3 rounded border border-line bg-surface p-3"
			aria-labelledby="{uid}-heading"
			novalidate
			onsubmit={overrule}
			oninput={keep}
			data-testid="ledger-form"
		>
			<p id="{uid}-heading" class="font-medium">Overrule this decision</p>
			{#if stuck}
				<p class="text-danger" role="alert" data-testid="ledger-stuck">
					{stuck} What you typed cannot be sent any more. Copy what you need, then discard it.
				</p>
			{:else}
				<div class="space-y-2" id="{uid}-effects" data-testid="ledger-effects">
					{#if unfinished}
						<p>
							The overrule is on the thread, but flai stopped before it was done. Where its message
							says to make the same call again, send the same answer again.
						</p>
					{:else if card?.effects}
						<p class="text-xs text-muted">What it does now</p>
						{@render sentences(card.effects.does)}
						{#if card.effects.cannot_undo.length}
							<div
								class="rounded border border-warn bg-warn-soft p-2"
								data-testid="ledger-cannot-undo"
							>
								<p class="text-xs text-warn">What flai cannot undo</p>
								{@render sentences(card.effects.cannot_undo)}
							</div>
						{/if}
					{:else}
						<p class="text-warn">
							What an overrule would do here is not known{#if card?.not_overrulable}:
								<LogText text={localTimes(card.not_overrulable)} />{:else}.{/if}
						</p>
					{/if}
				</div>
			{/if}
			<div>
				<label class="mb-1 block text-xs" for="{uid}-answer">Your answer</label>
				<textarea
					bind:this={answerField}
					id="{uid}-answer"
					class={FIELD}
					rows="3"
					bind:value={form.fields.answer}
					readonly={form.busy || !!stuck || unfinished}
					aria-required="true"
					aria-invalid={form.unanswered}
					aria-describedby={form.unanswered ? `${uid}-unanswered` : undefined}
					data-testid="ledger-answer"></textarea>
				{#if form.unanswered}
					<p
						id="{uid}-unanswered"
						class="mt-1 text-xs text-danger"
						role="alert"
						data-testid="ledger-unanswered"
					>
						Write your answer first. Nothing was sent.
					</p>
				{/if}
			</div>
			<div>
				<label class="mb-1 block text-xs" for="{uid}-preference"
					>Remember this as a preference, optional</label
				>
				<input
					id="{uid}-preference"
					class={FIELD}
					bind:value={form.fields.preference}
					readonly={form.busy || !!stuck || unfinished}
					aria-describedby="{uid}-preference-hint"
					data-testid="ledger-preference"
				/>
				<p id="{uid}-preference-hint" class="mt-1 text-xs text-muted">
					One sentence. Left empty, the delegate may work out a rule from your answer, while it is
					on.
				</p>
			</div>
			{#if form.fields.preference.trim() || form.fields.applies.trim()}
				<div>
					<label class="mb-1 block text-xs" for="{uid}-applies">When it applies, optional</label>
					<input
						id="{uid}-applies"
						class={FIELD}
						bind:value={form.fields.applies}
						readonly={form.busy || !!stuck || unfinished}
						aria-describedby="{uid}-applies-hint"
						data-testid="ledger-applies"
					/>
					<p id="{uid}-applies-hint" class="mt-1 text-xs text-muted">
						Left empty, it applies to decisions of the same class.
					</p>
				</div>
			{/if}
			{#if form.failure?.lost}
				<div
					class="rounded border border-danger bg-danger-soft p-2 text-danger"
					role="alert"
					data-testid="ledger-lost"
				>
					{#if form.failure.message}<p><LogText text={form.failure.message} /></p>{/if}
					<p>
						No answer came, so the overrule may have been carried out. Look at the thread before you
						send it again. Your text is still here.
					</p>
				</div>
			{:else if form.failure}
				<div
					class="rounded border border-danger bg-danger-soft p-2 text-danger"
					data-testid="ledger-refused"
				>
					<Refusal refusal={form.failure.refusal} />
					{#if form.failure.findings.length}
						<ul class="mt-1 list-disc pl-5 text-xs">
							{#each form.failure.findings as f, i (i)}
								<li>
									<span class="font-mono">{f.path}:{f.line}: {f.rule}</span>:
									<LogText text={f.message} />
								</li>
							{/each}
						</ul>
					{/if}
					<p class="mt-1 text-xs">Your text is still here.</p>
				</div>
			{/if}
			<div class="flex flex-wrap items-center gap-2">
				{#if !stuck}
					<!-- Not disabled while it runs, which would take the focus from it. -->
					<button
						type="submit"
						class="rounded bg-primary px-3 py-1 text-xs text-on-primary aria-disabled:opacity-50"
						aria-disabled={form.busy}
						aria-describedby="{uid}-effects"
						data-testid="ledger-submit"
						>{form.busy ? 'Overruling…' : unfinished ? 'Send again' : 'Overrule'}</button
					>
				{/if}
				{#if !form.busy}
					<button type="button" class={BUTTON} onclick={discard} data-testid="ledger-discard"
						>{form.typed ? 'Discard what you typed' : 'Cancel'}</button
					>
				{/if}
			</div>
		</form>
	{:else if sendable && !form.done}
		<button
			bind:this={openButton}
			type="button"
			class={BUTTON}
			onclick={open}
			data-testid="ledger-overrule">Overrule…</button
		>
	{:else if !verdict.can && verdict.why === 'replaced'}
		<p class="text-xs text-muted" data-testid="ledger-closed">{verdict.words}</p>
	{/if}
</div>
