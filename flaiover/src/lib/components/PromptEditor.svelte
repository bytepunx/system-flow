<script module lang="ts">
	// The split of a role file at its marker, pure, for this editor and for /api/assistant/prompt,
	// which rebuilds the file from it, so that the text linted as the operator types is the text
	// saved, byte for byte.

	/** The line that ends flai's baseline in a role file; the project's own text is below it. */
	export const PROMPT_MARKER = '<!-- system-flow:end-of-baseline -->';

	/**
	 * A role file in its three parts. frontMatter is the opening --- line through the closing ---
	 * line and its newline, '' when the file has none. baseline is everything after it up to, not
	 * including, the marker line: flai's text, never edited here. additions is everything after the
	 * marker line, the project's own text, its `## Project additions` heading included, so that the
	 * operator edits that section as the file has it; the one blank line the file keeps between the
	 * marker and the text is the file's layout, not the operator's, and is left out.
	 */
	export type PromptParts = { frontMatter: string; baseline: string; additions: string };

	/** What GET /api/assistant/prompt answers, and PUT once it saved. */
	export type Prompt = PromptParts & {
		path: string;
		/** The SHA-256 of the file as read: a save with a stale one is refused as a conflict. */
		hash: string;
		/** Whether the settings host action is on for the project. */
		editable: boolean;
		/** The command, run on the host in the project, that turns it on. */
		enable: string;
	};

	const MARKER_LINE = /^<!-- system-flow:end-of-baseline -->[ \t]*\r?$/m;

	/** The file's parts at its first marker line; null when it has none. */
	export function splitPrompt(content: string): PromptParts | null {
		const marker = MARKER_LINE.exec(content);
		if (!marker) return null;
		let frontMatter = '';
		const open = /^---\r?\n/.exec(content);
		if (open) {
			const close = /^---[ \t]*(\r?\n|$)/m.exec(content.slice(open[0].length));
			const end = close ? open[0].length + close.index + close[0].length : -1;
			if (end > 0 && end <= marker.index) frontMatter = content.slice(0, end);
		}
		const after = content.slice(marker.index + marker[0].length).replace(/^\n/, '');
		return {
			frontMatter,
			baseline: content.slice(frontMatter.length, marker.index),
			additions: after.replace(/^\r?\n/, '')
		};
	}

	/**
	 * The file with the project's text below the marker and everything above it as given: the
	 * marker, one blank line, and the text without its leading blank lines and with one trailing
	 * newline; the marker alone when the text is empty.
	 */
	export function joinPrompt(
		parts: Pick<PromptParts, 'frontMatter' | 'baseline'>,
		additions: string
	): string {
		const text = additions.replace(/^(?:[ \t]*\r?\n)+/, '').replace(/\s+$/, '');
		return `${parts.frontMatter}${parts.baseline}${PROMPT_MARKER}\n${text ? `\n${text}\n` : ''}`;
	}

	/**
	 * The line of the operator's text a line of the joined file is, from 1, or null when the line is
	 * above the text: what a lint finding of the whole file says beside the editor.
	 */
	export function additionsLine(
		parts: Pick<PromptParts, 'frontMatter' | 'baseline'>,
		additions: string,
		fileLine: number
	): number | null {
		const above = `${parts.frontMatter}${parts.baseline}${PROMPT_MARKER}\n\n`.split('\n').length;
		const dropped = (/^(?:[ \t]*\r?\n)*/.exec(additions)?.[0].match(/\n/g) ?? []).length;
		return fileLine >= above ? fileLine - above + 1 + dropped : null;
	}
</script>

<script lang="ts">
	// The assistant's prompt editor (S-0956): the role file design/workflows/roles/assistant.md, its
	// baseline above the marker shown read-only as flai's, and the project's own text below it in an
	// editor, linted as the operator types with flai's markdown subset through /api/docs/lint as the
	// document editor does (ADR-0145, S-0378). Save sends only that text, with the hash it was read
	// with; flai commits it. While the settings host action is off the editor and Save are disabled
	// and it says so, and Refusal that it is turned on only in a shell, with no command (S-1036). A
	// refusal, lint findings, a stale hash, or the gate, is said beside the editor; one for a host
	// action, the gate's included, is drawn by Refusal, with the actions that resolve it. LogText
	// draws flai's other words and each finding's message, each ID in them a link that opens in a new
	// tab, so that what was typed stays (S-1084).
	import { untrack } from 'svelte';
	import { api } from '$lib/api';
	import { refusalOf, type Refusal as HostRefusal } from '$lib/refusal';
	import { ofHostAction, settingsOff } from '$lib/settings';
	import LogText from './LogText.svelte';
	import Refusal from './Refusal.svelte';

	type LintFinding = { line: number; rule: string; alias?: string; message: string };
	/** A save refused: flai's error, its lint findings, a stale hash, or, for a host action, whole. */
	type SaveRefusal = {
		error: string;
		findings: LintFinding[];
		host?: HostRefusal;
		conflict: boolean;
	};

	let {
		prompt: given,
		onsaved
	}: {
		/** The prompt as GET /api/assistant/prompt answers it; without it the editor reads it there. */
		prompt?: Prompt;
		/** Called after flai took a save, with the prompt as saved. */
		onsaved?: (saved: Prompt) => void;
	} = $props();

	let prompt = $state<Prompt | null>(untrack(() => given ?? null));
	let text = $state(untrack(() => given?.additions ?? ''));
	let loadError = $state<string | null>(null);
	let busy = $state(false);
	let refusal = $state<SaveRefusal | null>(null);
	let notice = $state<string | null>(null);
	let lint = $state<LintFinding[]>([]);
	let lintError = $state<string | null>(null);
	// The host's flai answered 501: it has no doc.lint, so the editor shows no findings.
	let lintMissing = $state(false);
	let lintRun = 0;

	const dirty = $derived(prompt !== null && text !== prompt.additions);
	const off = $derived(prompt !== null && !prompt.editable);

	async function load() {
		loadError = null;
		try {
			const r = await api('/api/assistant/prompt');
			const data = await r.json().catch(() => ({}));
			if (!r.ok) {
				loadError = data.error ?? r.statusText;
				return;
			}
			prompt = data as Prompt;
			text = prompt.additions;
			refusal = null;
		} catch (e) {
			loadError = e instanceof Error ? e.message : String(e);
		}
	}

	$effect(() => {
		if (!untrack(() => prompt)) void load();
	});

	// flai's markdown lint of the whole file as Save would write it: at once for the text as read, and
	// a pause after typing stops otherwise. The newest answer wins.
	$effect(() => {
		const typed = text;
		const read = prompt;
		if (!read || lintMissing) return;
		const run = ++lintRun;
		const timer = setTimeout(
			async () => {
				try {
					const r = await api('/api/docs/lint', {
						method: 'POST',
						headers: { 'content-type': 'application/json' },
						body: JSON.stringify({ path: read.path, content: joinPrompt(read, typed) })
					});
					if (run !== lintRun) return;
					if (r.status === 501) {
						lintMissing = true;
						lint = [];
						return;
					}
					const data = await r.json().catch(() => ({}));
					if (run !== lintRun) return;
					if (!r.ok) {
						lintError = `Could not lint: ${data.error ?? r.statusText}`;
						return;
					}
					lint = data.findings ?? [];
					lintError = null;
				} catch (e) {
					if (run === lintRun)
						lintError = `Could not lint: ${e instanceof Error ? e.message : String(e)}`;
				}
			},
			typed === read.additions ? 0 : 400
		);
		return () => clearTimeout(timer);
	});

	/** Where a finding of the whole file is, in the operator's text when it is there. */
	function where(f: LintFinding): string {
		const at = prompt ? additionsLine(prompt, text, f.line) : null;
		return at === null ? `file line ${f.line}` : `line ${at}`;
	}

	async function save() {
		if (!prompt || off || busy) return;
		busy = true;
		refusal = null;
		notice = null;
		try {
			const r = await api('/api/assistant/prompt', {
				method: 'PUT',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ additions: text, hash: prompt.hash })
			});
			const data = await r.json().catch(() => ({}));
			if (!r.ok) {
				const error = data.error ?? r.statusText;
				refusal = {
					error,
					findings: Array.isArray(data.findings) ? data.findings : [],
					host: ofHostAction(refusalOf(data, error)),
					conflict: r.status === 409
				};
				return;
			}
			prompt = { ...prompt, ...(data as Partial<Prompt>) };
			text = prompt.additions;
			notice = data.unchanged
				? 'Nothing changed: the file already has this text.'
				: data.committed
					? `Saved and committed as ${data.commit}.`
					: `Saved${data.commit_error ? `, not committed: ${data.commit_error}` : ', not committed.'}`;
			onsaved?.(prompt);
		} catch (e) {
			refusal = {
				error: e instanceof Error ? e.message : String(e),
				findings: [],
				conflict: false
			};
		} finally {
			busy = false;
		}
	}
</script>

<section class="flex flex-col gap-3 text-sm" data-testid="prompt-editor">
	{#if loadError}
		<p
			class="rounded border border-danger bg-danger-soft p-2 text-danger"
			role="alert"
			data-testid="prompt-editor-load-error"
		>
			Could not read the assistant's prompt: <LogText text={loadError} newTab />
		</p>
	{:else if !prompt}
		<p class="text-muted">Loading the assistant's prompt…</p>
	{:else}
		<section>
			<h2 class="text-xs font-medium text-muted">
				flai's baseline, read-only: how the assistant works in every project, from
				<code class="rounded bg-surface px-1">{prompt.path}</code> above its marker.
			</h2>
			<pre
				class="mt-1 max-h-96 overflow-auto rounded border border-line bg-surface p-3 font-mono text-xs whitespace-pre-wrap text-ink"
				data-testid="prompt-editor-baseline">{prompt.baseline.trim()}</pre>
		</section>

		<section>
			<label class="text-xs font-medium text-muted" for="prompt-editor-additions">
				The project's additions: your own instructions to the assistant, which flai adds below the
				baseline.
			</label>
			{#if off}
				<div
					class="mt-1 rounded border border-line-strong bg-raised p-3 text-xs"
					data-testid="prompt-editor-off"
				>
					<p>
						Read-only: the settings host action is off for this project, so the dashboard may not
						change the assistant's prompt.
					</p>
					<Refusal refusal={settingsOff('', prompt.enable)} />
				</div>
			{/if}
			<textarea
				id="prompt-editor-additions"
				class="mt-1 h-64 w-full rounded border border-line bg-ground p-2 font-mono text-xs disabled:opacity-60"
				spellcheck="true"
				disabled={off}
				data-testid="prompt-editor-additions"
				bind:value={text}></textarea>
		</section>

		{#if !lintMissing}
			<section class="text-xs" data-testid="prompt-editor-lint" aria-live="polite">
				<h2 class="font-medium text-muted">
					Markdown lint of the file as Save would write it: flai's subset of the markdownlint rules,
					with this project's configuration.
				</h2>
				{#if lintError}
					<p class="mt-1 text-muted"><LogText text={lintError} newTab /></p>
				{:else if lint.length}
					<ul class="mt-1 max-h-40 overflow-y-auto rounded border border-line">
						{#each lint as f, i (i)}
							<li class="flex gap-2 px-2 py-0.5 font-mono">
								<span class="text-muted">{where(f)}</span><span class="text-warn"
									>{f.rule}{f.alias ? `/${f.alias}` : ''}</span
								><span class="font-sans"><LogText text={f.message} newTab /></span>
							</li>
						{/each}
					</ul>
				{:else}
					<p class="mt-1 text-muted">No findings.</p>
				{/if}
			</section>
		{/if}

		{#if refusal?.host}
			<div
				class="rounded border border-danger bg-danger-soft p-2"
				data-testid="prompt-editor-refusal"
			>
				<Refusal refusal={refusal.host} settings={prompt.editable} />
			</div>
		{:else if refusal}
			<div
				class="rounded border border-danger bg-danger-soft p-2 text-danger"
				role="alert"
				data-testid="prompt-editor-refusal"
			>
				<p><LogText text={refusal.error} newTab /></p>
				{#if refusal.findings.length}
					<ul class="mt-1 ml-4 list-disc font-mono text-xs">
						{#each refusal.findings as f, i (i)}
							<li>{where(f)}: {f.rule}: <LogText text={f.message} newTab /></li>
						{/each}
					</ul>
				{/if}
				{#if refusal.conflict}
					<p class="mt-1 text-xs">
						The file changed after it was read. Load it again to see the current text; what you
						typed is replaced.
					</p>
					<button
						type="button"
						class="mt-2 rounded border border-line-strong px-3 py-1 text-ink"
						disabled={busy}
						data-testid="prompt-editor-reload"
						onclick={load}>Load the current version</button
					>
				{/if}
			</div>
		{/if}

		{#if notice}
			<p
				class="rounded border border-good bg-good-soft p-2 text-good"
				role="status"
				data-testid="prompt-editor-notice"
			>
				<LogText text={notice} newTab />
			</p>
		{/if}

		<div class="flex items-center gap-2">
			<button
				type="button"
				class="rounded bg-primary px-3 py-1 text-on-primary disabled:opacity-50"
				disabled={off || busy || !dirty}
				data-testid="prompt-editor-save"
				onclick={save}>{busy ? 'Saving…' : 'Save'}</button
			>
			{#if dirty}
				<button
					type="button"
					class="rounded border border-line px-3 py-1"
					disabled={busy}
					onclick={() => (text = prompt?.additions ?? '')}>Discard changes</button
				>
			{/if}
		</div>
	{/if}
</section>
