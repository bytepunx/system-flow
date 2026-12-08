<script lang="ts">
	// The host's settings for this project (S-0105), changed through flai once the operator has
	// turned on the settings host action in a shell. Until then, and for the settings kept for every
	// project until it is on everywhere, each section shows what is set and the command that allows
	// changing it. Commands are written one argument a line: they are run as they stand, never
	// through a shell, so nothing is quoted or split. It shows the sections of one Configuration page
	// (S-0459, TH-0553), and the state of the settings host action on every one.
	import { resolve } from '$app/paths';
	import { api } from '$lib/api';
	import { agentFrom, configText, parseConfig } from '$lib/agent';
	import { rebase } from '$lib/form';
	import { localTime } from '$lib/localtime';
	import { projectState } from '$lib/project.svelte';
	import {
		allowed,
		argv,
		CHECKS_CLEAR,
		CHECKS_MOVE,
		CHECKS_SCOPE,
		checksAppliesText,
		fromLabel,
		health,
		HOSTWIDE_SETTLE,
		hostwideText,
		lines,
		manifestChecksTitle,
		OWN_CHECKS_TITLE,
		ownChecksNone,
		PER_PROJECT,
		PROVIDER_APIS,
		providerChange,
		providerForm,
		replanMeans,
		sharedQuery,
		sharedRefusal,
		subprojectAdd,
		subprojectForm,
		subprojectSet,
		SUBPROJECT_KINDS,
		type AgentFrom,
		type Harness,
		type NamedCommand,
		type ProviderForm,
		type ServedProject,
		type SettingsKind,
		type SettingsView,
		type SharedCheck,
		type SubProject,
		type SubProjectChange,
		type SubProjectForm
	} from '$lib/settings';
	import { settingsPage, type SettingsPageSlug, type SettingsSection } from '$lib/settingspages';
	import AgentFields from './AgentFields.svelte';

	/** page: the Configuration page whose sections are shown. */
	let { page }: { page: SettingsPageSlug } = $props();
	const sections = $derived(settingsPage(page)?.sections ?? []);
	const shows = (section: SettingsSection) => sections.includes(section);

	let view = $state<SettingsView | null>(null);
	let error = $state<string | null>(null);
	let busy = $state<string | null>(null);
	/** What the last change in each section said, by section. */
	let said = $state<Record<string, { ok: boolean; text: string }>>({});
	/**
	 * Whether the Harnesses page saves for every project on the host, the host-wide fallback, in place
	 * of this project's own entry (ADR-0261): off until the operator chooses it.
	 */
	let allProjects = $state(false);
	/** A rotated token's login link or MCP token, shown once. */
	let once = $state<Record<string, string>>({});

	// the forms, filled from what flai said; a read after a save keeps what was typed and not saved
	// in the other sections (S-0574)
	let dHarness = $state('');
	let dModel = $state('');
	let dProvider = $state('');
	let dConfig = $state('');
	let aName = $state('');
	let aCommand = $state('');
	type HarnessForm = { program: string; args: string; guard: string; deny_protected: boolean };
	let harnessForm = $state<Record<string, HarnessForm>>({});
	let providerForms = $state<Record<string, ProviderForm>>({});
	let newProviderName = $state('');
	let newProvider = $state<ProviderForm>(providerForm());
	let checkForm = $state<Record<string, string>>({});
	let newCheckName = $state('');
	let newCheckCommand = $state('');
	let timeout = $state('');
	let newFolder = $state('');
	/** The root of the project whose Remove is waiting for a yes. */
	let confirming = $state<string | null>(null);
	let newShared = $state('');
	let checkText = $state('');
	let checking = $state(false);
	/** What the last check of the shared paths answered, for the story or path it asked about. */
	let checked = $state<{
		story?: string;
		entries?: SharedCheck[];
		warnings?: string[];
		error?: string;
	} | null>(null);
	/** The sub-projects of this project, project.info's projects (S-0491); null until read. */
	let subprojects = $state<SubProject[] | null>(null);
	let subprojectsError = $state<string | null>(null);
	let newSubproject = $state<SubProjectForm>(subprojectForm());
	/** The sub-project whose fields are open, by its name as the manifest has it, and the fields. */
	let editing = $state<{ name: string; form: SubProjectForm } | null>(null);
	/** The name of the sub-project whose Remove is waiting for a yes. */
	let confirmingSub = $state<string | null>(null);

	/** Every field fill writes, as one value, so that a read can be laid under what was typed. */
	type Filled = {
		dHarness: string;
		dModel: string;
		dProvider: string;
		dConfig: string;
		aName: string;
		aCommand: string;
		harnessForm: Record<string, HarnessForm>;
		providerForms: Record<string, ProviderForm>;
		checkForm: Record<string, string>;
		timeout: string;
	};
	/** What fill last wrote: a field that differs from it now was typed and not yet saved. */
	let seed: Filled | null = null;

	function filled(h: NonNullable<SettingsView['host']>): Filled {
		return {
			dHarness: h.default_agent?.harness ?? '',
			dModel: h.default_agent?.model ?? '',
			dProvider: h.default_agent?.provider ?? '',
			dConfig: configText(h.default_agent?.config),
			aName: h.agent.name ?? '',
			aCommand: lines(h.agent.command),
			harnessForm: Object.fromEntries(
				Object.entries(h.agent.harnesses).map(([n, x]) => [
					n,
					{
						program: x.program,
						args: lines(x.args),
						guard: x.guard ?? '',
						deny_protected: x.deny_protected ?? false
					}
				])
			),
			providerForms: Object.fromEntries(
				Object.entries(h.agent.providers ?? {}).map(([n, p]) => [n, providerForm(p)])
			),
			checkForm: Object.fromEntries(h.checks.commands.map((c) => [c.name, lines(c.command)])),
			// this project's own time limit, empty while it sets none and another applies
			timeout: h.checks.timeout_minutes ? String(h.checks.timeout_minutes) : ''
		};
	}

	function current(): Filled {
		return $state.snapshot({
			dHarness,
			dModel,
			dProvider,
			dConfig,
			aName,
			aCommand,
			harnessForm,
			providerForms,
			checkForm,
			timeout
		});
	}

	/** The saved section's own fields take what flai answered, a reset's defaults included. */
	function takeSaved(out: Filled, fresh: Filled, section: string) {
		fresh = structuredClone(fresh);
		if (section === 'default') {
			out.dHarness = fresh.dHarness;
			out.dModel = fresh.dModel;
			out.dProvider = fresh.dProvider;
			out.dConfig = fresh.dConfig;
		} else if (section === 'agent') {
			out.aName = fresh.aName;
			out.aCommand = fresh.aCommand;
		} else if (section === 'checks') {
			out.checkForm = fresh.checkForm;
			out.timeout = fresh.timeout;
		} else if (section.startsWith('harness-')) {
			const name = section.slice('harness-'.length);
			if (name in fresh.harnessForm) out.harnessForm[name] = fresh.harnessForm[name];
		} else if (section.startsWith('provider-')) {
			const name = section.slice('provider-'.length);
			if (name in fresh.providerForms) out.providerForms[name] = fresh.providerForms[name];
		}
	}

	/** Fills the forms from a read, keeping what was typed and not saved outside saved, the section
	 * whose save led to the read (S-0574). */
	function fill(v: SettingsView, saved?: string) {
		const h = v.host;
		if (!h) return;
		const fresh = filled(h);
		const out = seed ? rebase(seed, current(), fresh) : structuredClone(fresh);
		if (saved) takeSaved(out, fresh, saved);
		seed = fresh;
		dHarness = out.dHarness;
		dModel = out.dModel;
		dProvider = out.dProvider;
		dConfig = out.dConfig;
		aName = out.aName;
		aCommand = out.aCommand;
		harnessForm = out.harnessForm;
		providerForms = out.providerForms;
		checkForm = out.checkForm;
		timeout = out.timeout;
	}

	async function load(saved?: string) {
		try {
			const r = await api('/api/settings');
			const body = await r.json();
			if (!r.ok) {
				error = body.error ?? r.statusText;
				return;
			}
			error = null;
			view = body;
			fill(body, saved);
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		}
	}
	$effect(() => {
		void load();
	});

	/** One change through flai; the section says what came of it, and the page reads flai again. */
	async function change(section: string, kind: SettingsKind, params: Record<string, unknown>) {
		busy = section;
		try {
			const r = await api('/api/settings', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ kind, ...params })
			});
			const body = await r.json().catch(() => ({}));
			if (!r.ok) {
				said[section] = { ok: false, text: body.error ?? r.statusText };
				return null;
			}
			said[section] = { ok: true, text: 'saved' };
			await load(section);
			return body;
		} finally {
			busy = null;
		}
	}

	const can = (kind: SettingsKind) =>
		view
			? allowed(view, kind, allProjects && PER_PROJECT.includes(kind))
			: { ok: false, enable: '' };
	/** The scope a save on the Harnesses page sends: nothing for this project, everywhere for all. */
	const scope = (): Record<string, unknown> => (allProjects ? { everywhere: true } : {});

	/** flai's refusal of the last toggle of a host action, said beside that action's row (S-0586). */
	let actionRefused = $state<{ name: string; text: string } | null>(null);
	/** Whether flai holds the host action on for this project, as it last said. */
	const actionOn = (name: string) => {
		const a = view?.host?.actions.find((x) => x.name === name);
		return !!a && (a.here || a.everywhere);
	};
	/** Turns a host action on or off through flai. A refusal puts the box back at once to the state
	 * flai holds, read again, with flai's sentence beside the row rather than below the section. */
	async function toggleAction(name: string, box: HTMLInputElement) {
		const body = await change('actions', 'action', { action: name, on: box.checked });
		if (body) {
			actionRefused = null;
			return;
		}
		actionRefused = { name, text: said.actions?.text ?? '' };
		delete said.actions;
		box.checked = actionOn(name);
		await load();
		box.checked = actionOn(name);
	}

	function saveDefaultAgent() {
		const parsed = parseConfig(dConfig);
		if ('error' in parsed) {
			said.default = { ok: false, text: `config: ${parsed.error}` };
			return;
		}
		const roles = view?.host?.default_agent?.roles;
		void change('default', 'default_agent', {
			agent: agentFrom(dHarness, dModel, parsed.config, roles, dProvider) ?? null
		});
	}
	// A provider set through flai serve agent provider (S-0359): the fields typed, a models line
	// that is not alias=name said before anything is sent. A new one needs api, base_url, and
	// key_env, which flai says when one is missing.
	async function saveProvider(section: string, name: string, form: ProviderForm) {
		const c = providerChange(name, form);
		if ('error' in c) {
			said[section] = { ok: false, text: c.error };
			return false;
		}
		return (await change(section, 'provider', c)) !== null;
	}
	/** Whether a provider's key is in flai serve's environment, in words; never the key. */
	function keyLine(name: string): string {
		const p = view?.host?.agent.providers?.[name];
		if (p?.key_set) return 'key set';
		return `${p?.key_env} is not set in flai serve's environment: an agent that names ${name} is refused at start`;
	}
	function harnessOf(name: string): Harness | undefined {
		return view?.host?.agent.harnesses[name];
	}
	/** What a harness's heading adds: the command's program is the command above. */
	function harnessNote(name: string): string {
		if (name === 'command') return ': the command above';
		return harnessOf(name)?.set ? '' : ' (defaults)';
	}
	/** Whether the host sets anything on a harness, which Back to the defaults clears. */
	function harnessSet(name: string): boolean {
		const x = harnessOf(name);
		return Boolean(x?.set || x?.guard || x?.deny_protected);
	}
	/** What guard none gives up, and that it changes nothing on a harness that runs flai guard. */
	function guardGivesUp(name: string): string {
		const means =
			"none: a story's sub-agents run without flai guard, so one could move items, write threads, or commit.";
		return harnessOf(name)?.guard_capable
			? `${means} ${name} runs flai guard, so this changes nothing here.`
			: means;
	}
	/** What deny_protected takes on trust, and that it changes nothing on a harness that asks. */
	function denyGivesUp(name: string): string {
		const means = 'you say its arguments deny the protected paths; flai cannot check them.';
		return harnessOf(name)?.ask_capable
			? `${means} ${name} asks before a protected write, so this changes nothing here.`
			: means;
	}
	// A harness saved through flai serve agent harness: its program, arguments, guard, and
	// deny_protected as the form holds them. The command's program and arguments are the command
	// above, saved with the agent, so its box sends only what is lifted on it.
	function saveHarness(name: string) {
		const { program, args, guard, deny_protected } = harnessForm[name];
		const params: Record<string, unknown> = { name, guard, deny_protected };
		if (name !== 'command') {
			params.program = program.trim();
			params.args = argv(args);
		}
		void change('harness-' + name, 'harness', { ...params, ...scope() });
	}
	function saveAgent() {
		const params: Record<string, unknown> = { ...scope() };
		if (aName.trim()) params.name = aName.trim();
		const cmd = argv(aCommand);
		if (cmd.length) params.command = cmd;
		void change('agent', 'agent', params);
	}
	// A project served or removed through flai serve (S-0122). A served one connects within a second
	// or two, and a removed one is dropped as soon: the switcher is asked again until it agrees, so
	// it changes without a reload, and then the list is read again. A project served from below a
	// folder is not registered: removing it puts it on flai serve's list of removed projects, and
	// Serve takes it off (S-0123).
	const inSwitcher = (key: string) =>
		projectState.list.some((x) => x.key === key && !x.candidate && x.connected);
	async function until(done: () => boolean) {
		for (let i = 0; i < 30; i++) {
			await projectState.refresh();
			if (done()) return true;
			await new Promise((r) => setTimeout(r, 500));
		}
		return false;
	}
	async function serveProject(p: ServedProject) {
		if (!(await change('projects', 'serve', { root: p.root, key: p.key || undefined }))) return;
		said.projects = { ok: true, text: `${p.key || p.root} is served; waiting for it to connect…` };
		const joined = await until(() => inSwitcher(p.key));
		said.projects = joined
			? { ok: true, text: `${p.key} is served, and in the switcher` }
			: {
					ok: true,
					text: `${p.key || p.root} is served but has not connected yet; its state below says why`
				};
		// flai serve writes what it serves once a second: read it until it agrees with the switcher
		for (let i = 0; i < (joined ? 6 : 1); i++) {
			if (i) await new Promise((r) => setTimeout(r, 500));
			await load();
			const now = view?.host?.projects?.served.find((x) => x.root === p.root);
			if (!joined || now?.state === 'connected') break;
		}
	}
	async function unserveProject(p: ServedProject) {
		confirming = null;
		const body = await change('projects', 'unserve', { root: p.root, key: p.key || undefined });
		if (!body) return;
		said.projects = {
			ok: true,
			text: body.listed_below
				? `${p.key} is no longer served, and none of its files was touched. It is listed below as removed, and Serve there brings it back.`
				: `${p.key} is no longer served, and none of its files was touched. Serve it again with flai serve project add ${p.root}, on the host.`
		};
		await until(() => !inSwitcher(p.key));
		await load();
	}

	// The shared paths (S-0295, ADR-0096): one pattern added or removed through flai shared, which
	// commits it; flai's refusal is said without the manifest's path it begins with.
	async function editShared(action: 'add' | 'remove', pattern: string) {
		const body = await change('shared', 'shared', { action, pattern });
		if (!body) {
			said.shared = { ok: false, text: sharedRefusal(said.shared?.text ?? '') };
			return false;
		}
		const done = (action === 'add' ? body.added : body.removed) ?? [pattern];
		said.shared = {
			ok: true,
			text: `${action === 'add' ? 'added' : 'removed'} ${done.join(', ')}`
		};
		return true;
	}
	// A check changes nothing, so it needs no host action: it is offered with settings off too.
	async function checkShared() {
		const query = sharedQuery(checkText);
		const story = 'story' in query ? query.story : undefined;
		checking = true;
		try {
			const r = await api('/api/settings', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ kind: 'shared_check', ...query })
			});
			const body = await r.json().catch(() => ({}));
			checked = r.ok
				? { story, entries: body.entries ?? [], warnings: body.warnings ?? [] }
				: { story, error: body.error ?? r.statusText };
		} finally {
			checking = false;
		}
	}

	// The sub-projects (S-0491) are project.info's projects, read through /api/manifest, which a
	// write leaves fresh: read when the page shows them and again after each change of one.
	async function loadSubprojects() {
		try {
			const r = await api('/api/manifest');
			const body = await r.json();
			if (!r.ok) {
				subprojectsError = body.error ?? r.statusText;
				return;
			}
			subprojectsError = null;
			subprojects = body.projects ?? [];
		} catch (e) {
			subprojectsError = e instanceof Error ? e.message : String(e);
		}
	}
	$effect(() => {
		if (shows('sub-projects')) void loadSubprojects();
	});
	// A sub-project added, changed, or removed through flai subproject, which commits the manifest
	// and, for a folder the project lacks, the folder with a README.md; flai's refusal is said as
	// flai words it, each field it refused with why.
	async function editSubproject(c: SubProjectChange) {
		const body = await change('sub-projects', 'subproject', c);
		if (!body) return false;
		const name = body.subproject?.name ?? c.new_name ?? c.name;
		const done = { add: 'added', set: 'changed', remove: 'removed' }[c.op];
		const after = body.created
			? `, and created its folder ${body.created} with a README.md`
			: c.op === 'remove'
				? '; its folder is left as it is'
				: '';
		said['sub-projects'] = { ok: true, text: `${done} ${name}${after}` };
		await loadSubprojects();
		return true;
	}
	async function saveSubproject(p: SubProject, form: SubProjectForm) {
		const c = subprojectSet(p, form);
		if (c && (await editSubproject(c))) editing = null;
	}
	async function removeSubproject(name: string) {
		confirmingSub = null;
		await editSubproject({ op: 'remove', name });
	}

	async function rotate(section: string, kind: 'mcp_token' | 'dashboard_token') {
		const body = await change(section, kind, {});
		if (!body) return;
		once[section] = kind === 'dashboard_token' ? (body.login_url ?? '') : (body.token ?? '');
	}
</script>

{#snippet gate(kind: SettingsKind)}
	{#if view && !can(kind).ok}
		<p class="text-xs text-muted" data-testid="gate">
			Read-only here. On the host, run <code class="rounded bg-surface px-1"
				>{can(kind).enable}</code
			>
			to change it from the dashboard.
		</p>
	{/if}
{/snippet}

{#snippet providerFields(f: ProviderForm)}
	<div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
		<label class="block">
			<span class="mb-1 block text-xs text-muted">api</span>
			<select
				class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
				bind:value={f.api}
				data-testid="provider-api"
			>
				<option value="" disabled>choose one</option>
				{#each PROVIDER_APIS as a (a)}
					<option value={a}>{a}</option>
				{/each}
			</select>
		</label>
		<label class="block">
			<span class="mb-1 block text-xs text-muted">base URL</span>
			<input
				class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
				bind:value={f.base_url}
				placeholder="http://127.0.0.1:4000"
				data-testid="provider-base-url"
			/>
		</label>
		<label class="block">
			<span class="mb-1 block text-xs text-muted">key_env: the variable that holds its key</span>
			<input
				class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
				bind:value={f.key_env}
				placeholder="LITELLM_API_KEY"
				data-testid="provider-key-env"
			/>
		</label>
	</div>
	<label class="mt-2 block">
		<span class="mb-1 block text-xs text-muted"
			>models, one alias=name a line; left empty, the aliases stay as they are, and only Remove
			clears them all</span
		>
		<textarea
			class="h-16 w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
			bind:value={f.models}
			placeholder="opus=anthropic/claude-opus-5-5"
			data-testid="provider-models"></textarea>
	</label>
{/snippet}

{#snippet subprojectFields(f: SubProjectForm, id: string, adding: boolean)}
	<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
		<label class="block">
			<span class="mb-1 block text-xs text-muted">name</span>
			<input
				class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
				bind:value={f.name}
				placeholder="web"
				data-testid="{id}-name"
			/>
		</label>
		<label class="block">
			<span class="mb-1 block text-xs text-muted"
				>path: its folder, from the repository root{adding ? '; left empty, the name' : ''}</span
			>
			<input
				class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
				bind:value={f.path}
				placeholder={f.name.trim() || 'web'}
				data-testid="{id}-path"
			/>
		</label>
		<label class="block">
			<span class="mb-1 block text-xs text-muted">kind: what it is</span>
			<input
				class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
				bind:value={f.kind}
				list="subproject-kinds"
				placeholder="sveltekit"
				data-testid="{id}-kind"
			/>
		</label>
		<label class="block">
			<span class="mb-1 block text-xs text-muted">tags, separated by commas</span>
			<input
				class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
				bind:value={f.tags}
				placeholder="ui, app"
				data-testid="{id}-tags"
			/>
		</label>
	</div>
{/snippet}

{#snippet source(from: AgentFrom | undefined, testid: string)}
	{#if fromLabel(from)}
		<span class="text-muted" data-testid={testid}> · {fromLabel(from)}</span>
	{/if}
{/snippet}

{#snippet commandList(list: NamedCommand[])}
	<ul class="mt-1 space-y-1">
		{#each list as c (c.name)}
			<li data-testid="listed-{c.name}">
				<span class="font-mono text-xs">{c.name}</span>
				<code class="ml-2 rounded bg-surface px-1 text-xs">{c.command.join(' ')}</code>
			</li>
		{/each}
	</ul>
{/snippet}

{#snippet result(section: string)}
	{#if said[section]}
		<p
			class="text-xs {said[section].ok ? 'text-good' : 'text-danger'}"
			role={said[section].ok ? 'status' : 'alert'}
			data-testid="said-{section}"
		>
			{said[section].text}
		</p>
	{/if}
{/snippet}

{#if error}
	<div class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger" role="alert">
		{error}
	</div>
{:else if !view}
	<p class="text-sm text-muted">Asking flai on the host…</p>
{:else if !view.host}
	<p class="text-sm text-muted">flai on the host keeps no settings for this project.</p>
{:else}
	{@const h = view.host}
	<div class="space-y-6 text-sm" data-testid="settings">
		<div class="rounded border border-line-strong bg-raised p-3" data-testid="settings-state">
			{#if view.everywhere}
				<p>Settings can be changed from the dashboard, for this project and every other.</p>
			{:else if view.here}
				<p>
					This project's settings can be changed here. Those kept for every project on the host need
					<code class="rounded bg-surface px-1">{view.enable_everywhere}</code>.
				</p>
			{:else}
				<p>
					Settings are read-only. On the host, in the project, run
					<code class="rounded bg-surface px-1">{view.enable}</code>, or
					<code class="rounded bg-surface px-1">{view.enable_everywhere}</code> for every project.
				</p>
			{/if}
			<p class="mt-1 text-xs text-muted">
				With settings on, whoever holds the dashboard token can change what flai runs on the host,
				as the operator. Only a shell turns it off: <code>flai serve disable settings</code>.
			</p>
		</div>

		{#if shows('actions')}
			<section data-testid="section-actions">
				<h2 class="mb-2 font-medium">Host actions, for this project</h2>
				{@render gate('action')}
				<ul class="space-y-2">
					{#each h.actions as a (a.name)}
						<li class="flex items-start gap-3">
							<input
								type="checkbox"
								class="mt-1"
								checked={a.here || a.everywhere}
								disabled={!can('action').ok ||
									a.name === 'settings' ||
									a.everywhere ||
									busy !== null}
								aria-label="{a.name} on for this project"
								data-testid="action-{a.name}"
								onchange={(e) => toggleAction(a.name, e.currentTarget)}
							/>
							<div>
								<span class="font-mono">{a.name}</span>
								{#if a.everywhere}<span class="text-xs text-muted"> on for every project</span>{/if}
								{#if a.name === 'settings'}<span class="text-xs text-muted">
										changed only in a shell</span
									>{/if}
								<p class="text-xs text-muted">{a.means}</p>
								{#if actionRefused?.name === a.name}
									<p class="text-xs text-danger" role="alert" data-testid="action-{a.name}-said">
										{actionRefused.text}
									</p>
								{/if}
							</div>
						</li>
					{/each}
				</ul>
				{@render result('actions')}
			</section>
		{/if}

		{#if shows('checks')}
			<section data-testid="section-checks">
				<h2 class="mb-2 font-medium">Checks, this project's, run on a story in review</h2>
				<p class="text-xs text-muted" data-testid="checks-scope">{CHECKS_SCOPE}</p>
				{@render gate('check')}
				{#if h.checks_hostwide}
					{@const held = hostwideText(h.checks_hostwide, h.checks_applies?.source)}
					<div
						class="mt-2 rounded border border-line-strong bg-raised p-2 text-xs"
						data-testid="checks-hostwide"
					>
						<p class="font-semibold text-warn">{held}</p>
						<p class="mt-1">{HOSTWIDE_SETTLE}</p>
						<ul class="mt-1 space-y-1">
							<li><code class="rounded bg-surface px-1">{CHECKS_MOVE}</code></li>
							<li><code class="rounded bg-surface px-1">{CHECKS_CLEAR}</code></li>
						</ul>
					</div>
				{/if}
				{#if h.checks_applies}
					<p class="mt-2" data-testid="checks-applies">{checksAppliesText(h.checks_applies)}</p>
				{/if}
				<div class="mt-2" data-testid="checks-manifest">
					<h3 class="text-xs text-muted">{manifestChecksTitle(h)}</h3>
					{#if h.manifest_checks?.length}
						{@render commandList(h.manifest_checks)}
					{:else}
						<p class="text-xs text-muted">none named in system-flow.yaml</p>
					{/if}
				</div>
				<h3 class="mt-3 text-xs text-muted" data-testid="checks-own">{OWN_CHECKS_TITLE}</h3>
				{#if h.checks.commands.length === 0}
					<p class="text-xs text-muted" data-testid="checks-own-none">{ownChecksNone(h)}</p>
				{/if}
				{#each h.checks.commands as c (c.name)}
					<div class="mt-2" data-testid="check-{c.name}">
						<span class="font-mono text-xs">{c.name}</span>
						<textarea
							class="h-16 w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
							bind:value={checkForm[c.name]}></textarea>
						<div class="flex gap-2">
							<button
								class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
								disabled={!can('check').ok || busy !== null}
								onclick={() =>
									change('checks', 'check', { name: c.name, command: argv(checkForm[c.name]) })}
								>Save</button
							>
							<button
								class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
								disabled={!can('check').ok || busy !== null}
								onclick={() => change('checks', 'check', { name: c.name, command: null })}
								>Remove</button
							>
						</div>
					</div>
				{/each}
				<div class="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-3">
					<input
						class="rounded border border-line-strong bg-surface px-2 py-1"
						bind:value={newCheckName}
						placeholder="name"
						data-testid="new-check-name"
					/>
					<textarea
						class="h-16 rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs sm:col-span-2"
						bind:value={newCheckCommand}
						placeholder="scripts/test.sh"
						data-testid="new-check-command"></textarea>
				</div>
				<button
					class="mt-2 rounded border border-line-strong px-3 py-1 disabled:opacity-50"
					disabled={!can('check').ok ||
						busy !== null ||
						!newCheckName.trim() ||
						argv(newCheckCommand).length === 0}
					data-testid="add-check"
					onclick={async () => {
						if (
							await change('checks', 'check', {
								name: newCheckName.trim(),
								command: argv(newCheckCommand)
							})
						) {
							newCheckName = '';
							newCheckCommand = '';
						}
					}}>Add check</button
				>
				<label class="mt-3 flex items-center gap-2">
					<span class="text-xs text-muted">this project's time limit on this host, minutes</span>
					<input
						class="w-20 rounded border border-line-strong bg-surface px-2 py-1"
						bind:value={timeout}
						inputmode="numeric"
						placeholder={String(h.checks_applies?.timeout_minutes ?? '')}
						data-testid="checks-timeout"
					/>
					<button
						class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
						disabled={!can('checks_timeout').ok || busy !== null || !timeout.trim()}
						data-testid="save-checks-timeout"
						onclick={() => change('checks', 'checks_timeout', { minutes: Number(timeout) })}
						>Save</button
					>
				</label>
				{@render result('checks')}
			</section>
		{/if}

		{#if shows('default-agent')}
			<section data-testid="section-default-agent">
				<h2 class="mb-2 font-medium">Default agent, for stories that name none of their own</h2>
				{@render gate('default_agent')}
				<AgentFields
					bind:harness={dHarness}
					bind:model={dModel}
					bind:provider={dProvider}
					bind:config={dConfig}
					isDefault
					note="Stored in system-flow.yaml and committed; empty fields leave it without them"
				/>
				<button
					class="mt-2 rounded border border-line-strong px-3 py-1 disabled:opacity-50"
					disabled={!can('default_agent').ok || busy !== null}
					data-testid="save-default-agent"
					onclick={saveDefaultAgent}>Save default agent</button
				>
				{@render result('default')}
			</section>
		{/if}

		{#if shows('providers')}
			<section data-testid="section-providers">
				<h2 class="mb-2 font-medium">Providers, where agents' model calls go, on this host</h2>
				{@render gate('provider')}
				<p class="text-xs text-muted">
					flai serve starts an agent that names a provider with the key from the variable key_env
					names. The key is never shown or asked for here: set the variable in flai serve's
					environment.
				</p>
				{#each Object.keys(providerForms).sort() as name (name)}
					{@const p = h.agent.providers?.[name]}
					<div class="mt-4 rounded border border-line p-3" data-testid="provider-{name}">
						<h3 class="mb-2 font-mono text-xs">provider {name}</h3>
						{@render providerFields(providerForms[name])}
						<p
							class="mt-2 text-xs {p?.key_set ? 'text-good' : 'text-danger'}"
							data-testid="provider-key"
						>
							{keyLine(name)}
						</p>
						<div class="mt-2 flex gap-2">
							<button
								class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
								disabled={!can('provider').ok || busy !== null}
								data-testid="save-provider"
								onclick={() => saveProvider('provider-' + name, name, providerForms[name])}
								>Save</button
							>
							<button
								class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
								disabled={!can('provider').ok || busy !== null}
								data-testid="reset-provider"
								onclick={() => change('provider-' + name, 'provider', { name, reset: true })}
								>Remove</button
							>
						</div>
						{@render result('provider-' + name)}
					</div>
				{/each}
				{#if Object.keys(providerForms).length === 0}
					<p class="mt-2 text-xs text-muted" data-testid="providers-none">
						None: each agent's harness calls its own default.
					</p>
				{/if}
				<div class="mt-4 rounded border border-line p-3" data-testid="new-provider">
					<h3 class="mb-2 text-xs font-medium">Add a provider</h3>
					<label class="mb-2 block">
						<span class="mb-1 block text-xs text-muted">name</span>
						<input
							class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
							bind:value={newProviderName}
							placeholder="litellm"
							data-testid="new-provider-name"
						/>
					</label>
					{@render providerFields(newProvider)}
					<button
						class="mt-2 rounded border border-line-strong px-3 py-1 disabled:opacity-50"
						disabled={!can('provider').ok || busy !== null || !newProviderName.trim()}
						data-testid="add-provider"
						onclick={async () => {
							if (await saveProvider('providers', newProviderName, newProvider)) {
								newProviderName = '';
								newProvider = providerForm();
							}
						}}>Add provider</button
					>
					{@render result('providers')}
				</div>
			</section>
		{/if}

		{#if h.planning && shows('planning')}
			{@const p = h.planning}
			<section data-testid="section-planning">
				<h2 class="mb-2 font-medium">Planning again, for this project</h2>
				<p class="text-xs text-muted">
					Read-only here: the planning keys in system-flow.yaml are edited on the
					<a class="underline" href={resolve('/workflow/planner')} data-testid="planning-edit-link"
						>Planner page</a
					>.
				</p>
				<ul class="mt-2 space-y-2">
					<li data-testid="planning-edits">
						Edits to a planned story start the planner: <span class="font-medium"
							>{p.plan ? 'on' : 'off'}</span
						>
						<p class="text-xs text-muted">
							The plan host action is {p.plan ? 'on' : 'off'} for this project; replanning and the schedule
							act only while it is on.
						</p>
					</li>
					<li data-testid="planning-replan">
						When work ahead completes or the pull order changes:
						<span class="font-mono">{p.replan}</span>
						{#if !p.replan_set}<span class="text-xs text-muted">(default)</span>{/if}
						{#if p.replan_error}
							<p class="text-xs text-danger" role="alert">{p.replan_error}</p>
						{:else}
							<p class="text-xs text-muted">{replanMeans(p.replan)}</p>
						{/if}
					</li>
					<li data-testid="planning-schedule">
						Schedule, the planner over every ready story, in UTC:
						{#if p.schedule}<code class="text-xs">{p.schedule}</code>{#if p.next}, next run {localTime(
									p.next
								)}{/if}{:else}none{/if}
						{#if p.schedule_error}
							<p class="text-xs text-danger" role="alert">{p.schedule_error}</p>
						{/if}
					</li>
				</ul>
			</section>
		{/if}

		{#if h.shared && shows('shared')}
			<section data-testid="section-shared">
				<h2 class="mb-2 font-medium">Shared paths, for this project</h2>
				{@render gate('shared')}
				<p class="text-xs text-muted">
					An overlap inside a shared path holds no ready story. Stored in system-flow.yaml, under
					claims.shared, and committed.
				</p>
				<ul class="mt-2 space-y-1">
					{#each h.shared as pattern, i (i)}
						<li class="flex items-center gap-2" data-testid="shared-{pattern}">
							<code class="text-xs">{pattern}</code>
							{#if can('shared').ok}
								<button
									class="rounded border border-line-strong px-2 text-xs disabled:opacity-50"
									disabled={busy !== null}
									aria-label="Remove {pattern}"
									data-testid="remove-shared"
									onclick={() => editShared('remove', pattern)}>Remove</button
								>
							{/if}
						</li>
					{/each}
				</ul>
				{#if h.shared.length === 0}
					<p class="text-xs text-muted" data-testid="shared-none">
						None: every overlap holds a ready story.
					</p>
				{/if}
				{#if can('shared').ok}
					<div class="mt-2 flex items-end gap-2">
						<label class="flex-1">
							<span class="mb-1 block text-xs text-muted"
								>pattern: <code>*</code> within a folder, <code>**</code> across folders, and a plain
								path covers everything under it</span
							>
							<input
								class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
								bind:value={newShared}
								placeholder="docs/users/*.md"
								data-testid="new-shared"
							/>
						</label>
						<button
							class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
							disabled={busy !== null || !newShared.trim()}
							data-testid="add-shared"
							onclick={async () => {
								if (await editShared('add', newShared.trim())) newShared = '';
							}}>Add pattern</button
						>
					</div>
				{/if}
				{@render result('shared')}
				<div class="mt-3 flex items-end gap-2">
					<label class="flex-1">
						<span class="mb-1 block text-xs text-muted"
							>check a path, or a story's ID for each entry of its claim</span
						>
						<input
							class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
							bind:value={checkText}
							placeholder="docs/users/flai.md or S-0001"
							data-testid="shared-check-text"
						/>
					</label>
					<button
						class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
						disabled={checking || !checkText.trim()}
						data-testid="shared-check"
						onclick={checkShared}>Check</button
					>
				</div>
				{#if checked?.error}
					<p class="text-xs text-danger" role="alert" data-testid="shared-checked">
						{checked.error}
					</p>
				{:else if checked}
					<div class="mt-1 text-xs" role="status" data-testid="shared-checked">
						{#if checked.story}<p>{checked.story}'s claim:</p>{/if}
						<ul class="space-y-1">
							{#each checked.entries ?? [] as e, i (i)}
								<li data-testid="checked-{e.entry}">
									<code>{e.entry}</code>{e.path !== e.entry ? ` (as ${e.path})` : ''}:
									{#if e.shared}
										<span class="text-good">shared, inside <code>{e.pattern}</code></span>
									{:else}
										<span class="text-muted">not shared: no pattern matches it</span>
									{/if}
								</li>
							{/each}
						</ul>
						{#if checked.entries?.length === 0}<p class="text-muted">Nothing to check.</p>{/if}
						{#each checked.warnings ?? [] as w, i (i)}<p class="text-muted">{w}</p>{/each}
					</div>
				{/if}
			</section>
		{/if}

		{#if shows('import')}
			<section data-testid="section-import">
				<h2 class="mb-2 font-medium">Import folders, on this host</h2>
				{@render gate('import')}
				<p class="text-xs text-muted">
					The board offers the git repositories in these folders for import.
				</p>
				<ul class="mt-2 space-y-1">
					{#each h.import_roots as folder (folder)}
						<li class="flex items-center gap-2">
							<code class="text-xs">{folder}</code>
							<button
								class="rounded border border-line-strong px-2 text-xs disabled:opacity-50"
								disabled={!can('import').ok || busy !== null}
								onclick={() => change('import', 'import', { folder, add: false })}>Remove</button
							>
						</li>
					{/each}
				</ul>
				<div class="mt-2 flex gap-2">
					<input
						class="flex-1 rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
						bind:value={newFolder}
						placeholder="/home/you/git"
						data-testid="new-folder"
					/>
					<button
						class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
						disabled={!can('import').ok || busy !== null || !newFolder.trim()}
						data-testid="add-folder"
						onclick={async () => {
							if (await change('import', 'import', { folder: newFolder.trim(), add: true }))
								newFolder = '';
						}}>Add folder</button
					>
				</div>
				{@render result('import')}
			</section>
		{/if}

		{#if shows('projects')}
			<section data-testid="section-projects">
				<h2 class="mb-2 font-medium">Projects, served by flai on this host</h2>
				{#if h.projects?.error}
					<p class="text-xs text-danger" role="alert">{h.projects.error}</p>
				{:else if h.projects}
					{#if !h.projects.running}
						<p class="text-xs text-muted">
							flai serve is not running, so no project is on the dashboard. On the host, run
							<code class="rounded bg-surface px-1">flai serve start</code>.
						</p>
					{/if}
					<ul class="space-y-2">
						{#each h.projects.served as p (p.root)}
							<li class="rounded border border-line p-2" data-testid="served-{p.key}">
								<div class="flex flex-wrap items-baseline gap-2">
									<span class="font-mono">{p.key}</span>
									<span>{p.name}</span>
									<code class="text-xs text-muted">{p.root}</code>
								</div>
								<p
									class="text-xs {p.state === 'connected' ? 'text-good' : 'text-danger'}"
									data-testid="health"
								>
									{health(p)}
								</p>
								{#if p.from !== 'registry'}
									<p class="text-xs text-muted" data-testid="served-below">
										Served because it is below <code>{p.below}</code>{p.from === 'import'
											? ', named under Import folders'
											: ', the folder flai serve was started in'}.
									</p>
								{/if}
								{#if confirming === p.root}
									<div class="mt-1 text-xs" data-testid="confirm-remove">
										<p>
											Stop serving {p.name}? None of its files is touched and the dashboard keeps
											running for the other projects.
											{#if p.below}
												It is below <code>{p.below}</code>, so it is listed below as removed, and
												Serve there brings it back.
											{:else}
												Serve it again with
												<code>flai serve project add {p.root}</code> on the host.
											{/if}
										</p>
										<div class="mt-1 flex gap-2">
											<button
												class="rounded border border-danger px-2 text-danger disabled:opacity-50"
												disabled={busy !== null}
												data-testid="confirm-remove-yes"
												onclick={() => unserveProject(p)}>Remove</button
											>
											<button
												class="rounded border border-line-strong px-2"
												data-testid="confirm-remove-no"
												onclick={() => (confirming = null)}>Keep it</button
											>
										</div>
									</div>
								{:else}
									<button
										class="mt-1 rounded border border-line-strong px-2 text-xs disabled:opacity-50"
										disabled={!p.settings || busy !== null}
										data-testid="remove-project"
										onclick={() => (confirming = p.root)}>Remove</button
									>
								{/if}
								{#if !p.settings}
									<p class="text-xs text-muted" data-testid="gate">
										To remove it here, run
										<code class="rounded bg-surface px-1">{view.enable}</code> on the host, in
										{p.root}.
									</p>
								{/if}
							</li>
						{/each}
					</ul>
					{#if h.projects.served.length === 0}
						<p class="text-xs text-muted">No project is served.</p>
					{/if}
					{#if h.projects.unserved.length}
						<h3 class="mt-3 mb-1 text-xs font-medium">
							Below the import folders or the folder flai serve was started in, not served
						</h3>
						<ul class="space-y-2">
							{#each h.projects.unserved as p (p.root)}
								<li class="rounded border border-line p-2" data-testid="unserved-{p.key || p.root}">
									<div class="flex flex-wrap items-baseline gap-2">
										{#if p.key}<span class="font-mono">{p.key}</span>{/if}
										{#if p.name}<span>{p.name}</span>{/if}
										<code class="text-xs text-muted">{p.root}</code>
									</div>
									<p
										class="text-xs {p.removed ? 'text-muted' : 'text-danger'}"
										data-testid="reason"
									>
										{p.removed ? 'Removed from the dashboard; Serve brings it back.' : p.reason}
									</p>
									<button
										class="mt-1 rounded border border-line-strong px-2 text-xs disabled:opacity-50"
										disabled={!p.settings || busy !== null}
										data-testid="serve-project"
										onclick={() => serveProject(p)}>Serve</button
									>
									{#if !p.settings}
										<p class="text-xs text-muted" data-testid="gate">
											To serve it here, run
											<code class="rounded bg-surface px-1">{view.enable}</code> on the host, in
											{p.root}.
										</p>
									{/if}
								</li>
							{/each}
						</ul>
					{/if}
				{/if}
				{@render result('projects')}
			</section>
		{/if}

		{#if shows('sub-projects')}
			<section data-testid="section-sub-projects">
				<h2 class="mb-2 font-medium">Sub-projects of this project</h2>
				{@render gate('subproject')}
				<p class="text-xs text-muted">
					The folders of this repository that are projects of their own, each with its kind and
					tags. Stored in system-flow.yaml, under projects, and committed. A folder the project
					lacks is created when a sub-project is added or moved to it, with a README.md in it.
				</p>
				{#if subprojectsError}
					<p class="text-xs text-danger" role="alert" data-testid="subprojects-error">
						{subprojectsError}
					</p>
				{:else if subprojects === null}
					<p class="text-xs text-muted">Asking flai on the host…</p>
				{:else}
					<ul class="mt-2 space-y-2">
						{#each subprojects as p (p.name)}
							<li class="rounded border border-line p-2" data-testid="subproject-{p.name}">
								{#if editing?.name === p.name}
									{@render subprojectFields(editing.form, 'edit-subproject', false)}
									<div class="mt-2 flex gap-2">
										<button
											class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
											disabled={busy !== null || !subprojectSet(p, editing.form)}
											data-testid="save-subproject"
											onclick={() => editing && saveSubproject(p, editing.form)}>Save</button
										>
										<button
											class="rounded border border-line-strong px-3 py-1"
											data-testid="cancel-subproject"
											onclick={() => (editing = null)}>Cancel</button
										>
									</div>
								{:else}
									<div class="flex flex-wrap items-baseline gap-2">
										<span class="font-mono">{p.name}</span>
										<code class="text-xs text-muted">{p.path}</code>
										<span class="text-xs">{p.kind}</span>
										{#if p.tags?.length}
											<span class="text-xs text-muted">tags: {p.tags.join(', ')}</span>
										{/if}
									</div>
									{#if confirmingSub === p.name}
										<div class="mt-1 text-xs" data-testid="confirm-remove-subproject">
											<p>
												Remove {p.name} from system-flow.yaml? Its folder, <code>{p.path}</code>,
												and the files in it are left as they are.
											</p>
											<div class="mt-1 flex gap-2">
												<button
													class="rounded border border-danger px-2 text-danger disabled:opacity-50"
													disabled={busy !== null}
													data-testid="confirm-remove-subproject-yes"
													onclick={() => removeSubproject(p.name)}>Remove</button
												>
												<button
													class="rounded border border-line-strong px-2"
													data-testid="confirm-remove-subproject-no"
													onclick={() => (confirmingSub = null)}>Keep it</button
												>
											</div>
										</div>
									{:else if can('subproject').ok}
										<div class="mt-1 flex gap-2">
											<button
												class="rounded border border-line-strong px-2 text-xs disabled:opacity-50"
												disabled={busy !== null}
												aria-label="Edit {p.name}"
												data-testid="edit-subproject"
												onclick={() => (editing = { name: p.name, form: subprojectForm(p) })}
												>Edit</button
											>
											<button
												class="rounded border border-line-strong px-2 text-xs disabled:opacity-50"
												disabled={busy !== null}
												aria-label="Remove {p.name}"
												data-testid="remove-subproject"
												onclick={() => (confirmingSub = p.name)}>Remove</button
											>
										</div>
									{/if}
								{/if}
							</li>
						{/each}
					</ul>
					{#if subprojects.length === 0}
						<p class="text-xs text-muted" data-testid="subprojects-none">
							None: system-flow.yaml lists no sub-project under projects.
						</p>
					{/if}
				{/if}
				{#if can('subproject').ok}
					<datalist id="subproject-kinds">
						{#each SUBPROJECT_KINDS as k (k)}<option value={k}></option>{/each}
					</datalist>
					<div class="mt-4 rounded border border-line p-3" data-testid="new-subproject">
						<h3 class="mb-2 text-xs font-medium">Add a sub-project</h3>
						{@render subprojectFields(newSubproject, 'new-subproject', true)}
						<button
							class="mt-2 rounded border border-line-strong px-3 py-1 disabled:opacity-50"
							disabled={busy !== null || !newSubproject.name.trim() || !newSubproject.kind.trim()}
							data-testid="add-subproject"
							onclick={async () => {
								if (await editSubproject(subprojectAdd(newSubproject)))
									newSubproject = subprojectForm();
							}}>Add sub-project</button
						>
					</div>
				{/if}
				{@render result('sub-projects')}
			</section>
		{/if}

		{#if shows('tokens')}
			<section data-testid="section-tokens">
				<h2 class="mb-2 font-medium">Tokens</h2>
				<p>
					MCP server for agents over HTTP:
					{#if h.mcp?.running}<code class="text-xs">{h.mcp.url}</code>{:else}not running{/if}
				</p>
				{@render gate('mcp_token')}
				<button
					class="mt-1 rounded border border-line-strong px-3 py-1 disabled:opacity-50"
					disabled={!can('mcp_token').ok || busy !== null}
					data-testid="rotate-mcp"
					onclick={() => rotate('mcp', 'mcp_token')}>Rotate the MCP token</button
				>
				<p class="text-xs text-muted">Every agent connected over HTTP must be given the new one.</p>
				{#if once.mcp}<p class="mt-1 text-xs" data-testid="once-mcp">
						New MCP token, shown once: <code class="break-all">{once.mcp}</code>
					</p>{/if}
				{@render result('mcp')}

				<div class="mt-4">
					{@render gate('dashboard_token')}
					<button
						class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
						disabled={!can('dashboard_token').ok || busy !== null}
						data-testid="rotate-dashboard"
						onclick={() => rotate('dashboard', 'dashboard_token')}
						>Rotate the dashboard token</button
					>
					<p class="text-xs text-muted">
						This browser stays logged in; every other session and every agent using the token must
						log in again.
					</p>
					{#if once.dashboard}<p class="mt-1 text-xs" data-testid="once-dashboard">
							New login link, shown once: <code class="break-all">{once.dashboard}</code>
						</p>{/if}
					{@render result('dashboard')}
				</div>
			</section>
		{/if}

		{#if shows('agent')}
			<section data-testid="section-agent">
				<h2 class="mb-2 font-medium">Starting agents, on this host</h2>
				<p class="mb-2 text-xs text-muted">
					Saved for this project alone unless you choose every project. A project with no setting of
					its own reads every project's.
				</p>
				<label class="mb-2 flex items-start gap-2">
					<input
						type="checkbox"
						class="mt-1"
						bind:checked={allProjects}
						data-testid="agent-everywhere"
					/>
					<span class="text-xs"
						>Save for every project on this host, the fallback each project without its own setting
						reads</span
					>
				</label>
				{@render gate('agent')}
				<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
					<label class="block">
						<span class="mb-1 block text-xs text-muted"
							>name: agents work as name-S-0001{@render source(
								h.agent.name_from,
								'agent-name-from'
							)}</span
						>
						<input
							class="w-full rounded border border-line-strong bg-surface px-2 py-1"
							bind:value={aName}
							placeholder="agent"
							data-testid="agent-name"
						/>
					</label>
				</div>
				<label class="mt-2 block">
					<span class="mb-1 block text-xs text-muted"
						>command for stories that name no harness, one argument a line; {'{story}'}, {'{root}'},
						{'{model}'}, and {'{harness}'} are replaced{@render source(
							h.agent.command_from,
							'agent-command-from'
						)}</span
					>
					<textarea
						class="h-20 w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
						bind:value={aCommand}
						data-testid="agent-command"></textarea>
				</label>
				<div class="mt-2 flex gap-2">
					<button
						class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
						disabled={!can('agent').ok || busy !== null}
						data-testid="save-agent"
						onclick={saveAgent}>Save</button
					>
					<button
						class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
						disabled={!can('agent').ok || busy !== null || h.agent.command.length === 0}
						data-testid="clear-agent-command"
						onclick={() => change('agent', 'agent', { command: null, ...scope() })}
						>Remove the command</button
					>
				</div>
				{@render result('agent')}

				{#each Object.keys(harnessForm).sort() as name (name)}
					<div class="mt-4 rounded border border-line p-3" data-testid="harness-{name}">
						<h3 class="mb-2 font-mono text-xs">
							harness {name}{harnessNote(name)}{@render source(
								h.agent.harnesses[name]?.from,
								'harness-from'
							)}
						</h3>
						{#if name !== 'command'}
							<label class="block">
								<span class="mb-1 block text-xs text-muted">program</span>
								<input
									class="w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
									bind:value={harnessForm[name].program}
									data-testid="harness-program"
								/>
							</label>
							<label class="mt-2 block">
								<span class="mb-1 block text-xs text-muted"
									>arguments: what its agent may do, one a line</span
								>
								<textarea
									class="h-20 w-full rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
									bind:value={harnessForm[name].args}
									data-testid="harness-args"></textarea>
							</label>
						{/if}
						<label class="mt-2 block">
							<span class="mb-1 block text-xs text-muted">guard</span>
							<select
								class="rounded border border-line-strong bg-surface px-2 py-1 font-mono text-xs"
								bind:value={harnessForm[name].guard}
								data-testid="harness-guard"
							>
								<option value="">flai guard (default)</option>
								<option value="none">none</option>
							</select>
						</label>
						<p class="mt-1 text-xs text-muted" data-testid="harness-guard-gives-up">
							{guardGivesUp(name)}
						</p>
						<label class="mt-2 flex items-start gap-2">
							<input
								type="checkbox"
								class="mt-1"
								bind:checked={harnessForm[name].deny_protected}
								data-testid="harness-deny-protected"
							/>
							<span class="font-mono text-xs">deny_protected</span>
						</label>
						<p class="mt-1 text-xs text-muted" data-testid="harness-deny-gives-up">
							{denyGivesUp(name)}
						</p>
						<div class="mt-2 flex gap-2">
							<button
								class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
								disabled={!can('harness').ok || busy !== null}
								data-testid="save-harness"
								onclick={() => saveHarness(name)}>Save</button
							>
							<button
								class="rounded border border-line-strong px-3 py-1 disabled:opacity-50"
								disabled={!can('harness').ok || busy !== null || !harnessSet(name)}
								data-testid="reset-harness"
								onclick={() =>
									change('harness-' + name, 'harness', { name, reset: true, ...scope() })}
								>Back to the defaults</button
							>
						</div>
						{@render result('harness-' + name)}
					</div>
				{/each}
			</section>
		{/if}
	</div>
{/if}
