<script lang="ts">
	// /formulas: the project's formulas (S-0984, I-0494), flai's formula.list through /api/formulas,
	// read on load. Each formula shows its title, description, nature, and steps, and a form with a
	// field per input, its description, its default as the field's placeholder, and whether a run
	// must give it; an optional epic; and Make it ready, off by default. Run posts /api/formulas,
	// flai's formula.run, with the inputs typed, leaving an empty field out so that flai takes its
	// default or refuses the run for a required one, and links the story and the tasks it made. A
	// formula with a finding shows it and cannot be run; a formula file that does not load is listed
	// with why. flai's refusal of a run shows word for word under its Run, with the findings of a
	// story flai check refuses. A 501 draws UpgradeNotice in place of the page (S-1038): what this
	// flai cannot do yet, with an Upgrade flai button.
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { needOf, type FlaiNeed } from '$lib/flaineed';
	import LogText from '$lib/components/LogText.svelte';
	import UpgradeNotice from '$lib/components/UpgradeNotice.svelte';

	/** A problem flai check finds in a formula file, formulas.Problem. */
	type FormulaProblem = { path: string; line: number; code: string; message: string };
	/** One input of a formula: what it is, its default if any, and whether a run must give it. */
	type FormulaInput = { name: string; description: string; default?: string; required: boolean };
	/** One step of a formula: its id, its title, and what it runs, flai, script, or role. */
	type FormulaStep = { id: string; title: string; kind: string };
	/** One formula as formula.list answers it. */
	type Formula = {
		name: string;
		title: string;
		description: string;
		nature: string;
		path: string;
		inputs: FormulaInput[];
		steps: FormulaStep[];
		findings: FormulaProblem[];
	};
	/** formula.list's answer: the formulas that load, and the formula files that do not. */
	type FormulaList = { formulas: Formula[]; unloaded: FormulaProblem[] };
	/** What a run made: flai formula run's result. */
	type FormulaRun = {
		story: string;
		path: string;
		status: string;
		tasks: { id: string; step: string }[];
		commit?: string;
		commit_error?: string;
	};
	/** A finding of flai check's in what a refused run would have written. */
	type RunFinding = { path: string; line: number; rule?: string; message: string };
	/** flai's refusal of a run, word for word, with the findings it gave. */
	type RunRefusal = { error: string; findings: RunFinding[] };

	let data = $state<FormulaList | null>(null);
	let error = $state<string | null>(null);
	// The host's flai answered 501: what it cannot do yet.
	let tooOld = $state<FlaiNeed | null>(null);
	const CANNOT: FlaiNeed = { what: 'list or run the formulas' };
	// Each formula's fields as typed: its inputs by name, its epic, and Make it ready.
	let values = $state<Record<string, Record<string, string>>>({});
	let epics = $state<Record<string, string>>({});
	let ready = $state<Record<string, boolean>>({});
	// The formulas whose Run this page posted and has had no answer for yet.
	let running = $state<Record<string, boolean>>({});
	// What each formula's last Run came to: what it made, or flai's refusal.
	let made = $state<Record<string, FormulaRun>>({});
	let refused = $state<Record<string, RunRefusal>>({});

	const errorText = (e: unknown) => (e instanceof Error ? e.message : String(e));
	const where = (p: { path: string; line: number }) => (p.line ? `${p.path}:${p.line}` : p.path);

	/** Reads the formulas, each form's fields starting empty. */
	async function load() {
		try {
			const r = await api('/api/formulas');
			const body = await r.json().catch(() => ({}));
			if (r.status === 501) {
				tooOld = needOf(body) ?? CANNOT;
				return;
			}
			if (!r.ok) throw new Error(body.error ?? r.statusText);
			const list = body as FormulaList;
			for (const f of list.formulas) {
				values[f.name] ??= {};
				for (const i of f.inputs) values[f.name][i.name] ??= '';
			}
			data = list;
			tooOld = error = null;
		} catch (e) {
			error = `Could not read the formulas: ${errorText(e)}`;
		}
	}

	/**
	 * Runs the formula through flai with the inputs typed, its epic, and Make it ready, and shows the
	 * story it made, or flai's refusal word for word.
	 */
	async function run(f: Formula) {
		running[f.name] = true;
		delete made[f.name];
		delete refused[f.name];
		try {
			const inputs = f.inputs
				.map((i) => ({ name: i.name, value: values[f.name]?.[i.name] ?? '' }))
				.filter((i) => i.value !== '');
			const r = await api('/api/formulas', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({
					name: f.name,
					inputs,
					epic: epics[f.name] ?? '',
					ready: !!ready[f.name]
				})
			});
			const body = await r.json().catch(() => ({}));
			if (r.ok) {
				made[f.name] = body as FormulaRun;
				return;
			}
			if (r.status === 501) {
				tooOld = needOf(body) ?? CANNOT;
				return;
			}
			refused[f.name] = {
				error: body.error ?? r.statusText,
				findings: Array.isArray(body.findings) ? (body.findings as RunFinding[]) : []
			};
		} catch (e) {
			refused[f.name] = { error: errorText(e), findings: [] };
		} finally {
			delete running[f.name];
		}
	}

	onMount(() => {
		void load();
	});
</script>

<svelte:head><title>Formulas · flaiover</title></svelte:head>

<h1 class="text-2xl font-semibold">Formulas</h1>
<p class="mt-1 text-sm text-muted">
	The project's repeatable processes. A run makes a story from one, with a task for each step.
</p>

{#if error}
	<p class="mt-4 rounded border border-danger bg-danger-soft p-3 text-sm text-danger" role="alert">
		<LogText text={error} />
	</p>
{/if}
{#if tooOld}
	<div class="mt-4" data-testid="formulas-too-old">
		<UpgradeNotice need={tooOld} />
	</div>
{:else if data === null}
	{#if !error}
		<p class="mt-4 text-sm text-muted">Loading…</p>
	{/if}
{:else}
	{#if data.unloaded.length}
		<div
			class="mt-4 rounded border border-warn bg-warn-soft p-3 text-sm text-warn"
			role="status"
			data-testid="formulas-unloaded"
		>
			<p>These formula files do not load, so they cannot be run:</p>
			<ul class="mt-1 space-y-1">
				{#each data.unloaded as u, i (i)}
					<li data-testid="formula-unloaded">
						<code class="font-mono">{where(u)}</code>
						<LogText text={u.message} />
					</li>
				{/each}
			</ul>
		</div>
	{/if}

	{#if data.formulas.length}
		<ul class="mt-6 space-y-3" aria-label="Formulas">
			{#each data.formulas as f (f.name)}
				{@const blocked = f.findings.length > 0}
				{@const off = blocked || !!running[f.name]}
				<li class="rounded border border-line p-3" data-testid="formula" data-formula={f.name}>
					<div class="flex flex-wrap items-center gap-2 text-sm">
						<h2 class="font-medium">{f.title}</h2>
						<code class="font-mono text-muted">{f.name}</code>
						<span class="rounded bg-surface px-2 py-0.5 text-xs text-muted">{f.nature}</span>
					</div>
					{#if f.description}
						<p class="mt-1 text-sm" data-testid="formula-description">{f.description}</p>
					{/if}

					{#if f.steps.length}
						<ol class="mt-2 list-decimal space-y-1 pl-6 text-sm" data-testid="formula-steps">
							{#each f.steps as s (s.id)}
								<li data-testid="formula-step">
									{s.title}
									<code class="font-mono text-muted">{s.id}</code>
									{#if s.kind}<span class="text-muted">{s.kind}</span>{/if}
								</li>
							{/each}
						</ol>
					{/if}

					{#if blocked}
						<div
							class="mt-2 rounded border border-danger bg-danger-soft p-2 text-sm text-danger"
							role="status"
							data-testid="formula-findings"
						>
							<p>flai check finds it wrong, so it cannot run until its file is fixed:</p>
							<ul class="mt-1 space-y-1">
								{#each f.findings as p, i (i)}
									<li data-testid="formula-finding">
										<code class="font-mono">{where(p)}</code>
										<span>{p.code}:</span>
										<LogText text={p.message} />
									</li>
								{/each}
							</ul>
						</div>
					{/if}

					<form
						class="mt-3 space-y-2 text-sm"
						data-testid="formula-form"
						onsubmit={(e) => {
							e.preventDefault();
							void run(f);
						}}
					>
						{#each f.inputs as input (input.name)}
							{@const id = `input-${f.name}-${input.name}`}
							<div>
								<label class="block" for={id}>
									<code class="font-mono">{input.name}</code>
									{#if input.required}
										<span class="text-xs text-danger" data-testid="input-required">required</span>
									{/if}
								</label>
								<input
									{id}
									class="mt-1 w-full max-w-md rounded border border-line-strong bg-surface px-2 py-1 disabled:opacity-50"
									bind:value={values[f.name][input.name]}
									placeholder={input.default ?? ''}
									required={input.required}
									disabled={off}
									aria-describedby="{id}-hint"
									data-testid="formula-input"
									data-input={input.name}
								/>
								<p id="{id}-hint" class="mt-1 text-xs text-muted">
									{input.description}
									{#if input.default !== undefined}
										Left empty, it is <code class="font-mono">{input.default}</code>.
									{/if}
								</p>
							</div>
						{/each}
						<div>
							<label class="block" for="epic-{f.name}">Epic</label>
							<input
								id="epic-{f.name}"
								class="mt-1 w-40 rounded border border-line-strong bg-surface px-2 py-1 font-mono disabled:opacity-50"
								bind:value={epics[f.name]}
								placeholder="E-0007"
								disabled={off}
								aria-describedby="epic-{f.name}-hint"
								data-testid="formula-epic"
							/>
							<p id="epic-{f.name}-hint" class="mt-1 text-xs text-muted">
								The epic the story belongs to; left empty, the story has none.
							</p>
						</div>
						<div>
							<label class="flex items-center gap-2">
								<input
									type="checkbox"
									bind:checked={ready[f.name]}
									disabled={off}
									aria-describedby="ready-{f.name}-hint"
									data-testid="formula-ready"
								/>
								<span>Make it ready</span>
							</label>
							<p id="ready-{f.name}-hint" class="mt-1 text-xs text-muted">
								The story goes to ready, and flai serve then starts its story's agent.
							</p>
						</div>
						<button
							type="submit"
							class="rounded bg-primary px-3 py-1 text-sm text-on-primary disabled:opacity-50"
							disabled={off}
							data-testid="formula-run">{running[f.name] ? 'Running…' : 'Run'}</button
						>
					</form>

					{#if made[f.name]}
						{@const m = made[f.name]}
						<div class="mt-2 space-y-1 text-sm" role="status" data-testid="formula-made">
							<p>
								It made the story
								<a
									class="underline"
									href={resolve('/items/[id]', { id: m.story })}
									data-testid="formula-story">{m.story}</a
								>
							</p>
							<p class="text-muted">In {m.status}.</p>
							{#if m.commit}
								<p class="text-muted">Committed in {m.commit.slice(0, 7)}.</p>
							{/if}
							{#if m.tasks.length}
								<ul class="flex flex-wrap gap-x-3" aria-label="Its tasks">
									{#each m.tasks as t (t.id)}
										<li>
											<a
												class="underline"
												href={resolve('/items/[id]', { id: t.id })}
												data-testid="formula-task">{t.id}</a
											>
											<span class="text-muted">{t.step}</span>
										</li>
									{/each}
								</ul>
							{/if}
							{#if m.commit_error}
								<p class="text-danger" data-testid="formula-commit-error">
									<LogText text={m.commit_error} />
								</p>
							{/if}
						</div>
					{/if}
					{#if refused[f.name]}
						{@const r = refused[f.name]}
						<div class="mt-2 text-sm text-danger" role="alert" data-testid="formula-refused">
							<p><LogText text={r.error} /></p>
							{#if r.findings.length}
								<ul class="mt-1 space-y-1">
									{#each r.findings as p, i (i)}
										<li data-testid="formula-refused-finding">
											<code class="font-mono">{where(p)}</code>
											{#if p.rule}<span>{p.rule}:</span>{/if}
											<LogText text={p.message} />
										</li>
									{/each}
								</ul>
							{/if}
						</div>
					{/if}
				</li>
			{/each}
		</ul>
	{:else}
		<p class="mt-6 text-sm text-muted" data-testid="formulas-none">
			The project has no formula yet.
		</p>
	{/if}
{/if}
