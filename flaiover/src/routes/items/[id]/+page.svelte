<script lang="ts">
	import KindChips from '$lib/components/KindChips.svelte';
	import LogText from '$lib/components/LogText.svelte';
	import DismissibleNotice from '$lib/components/DismissibleNotice.svelte';
	import { themeState } from '$lib/theme.svelte';
	import { api } from '$lib/api';
	import Threads from '$lib/components/Threads.svelte';
	import Messages from '$lib/components/Messages.svelte';
	import OpenQuestions from '$lib/components/OpenQuestions.svelte';
	import AcceptConfirm from '$lib/components/AcceptConfirm.svelte';
	import AcceptFindings, { findingsOf, type Finding } from '$lib/components/AcceptFindings.svelte';
	import { refusalOf, type Refusal } from '$lib/refusal';
	import Actions from '$lib/components/Actions.svelte';
	import { openNarrative } from '$lib/actions';
	import CancelConfirm from '$lib/components/CancelConfirm.svelte';
	import ItemEditor from '$lib/components/ItemEditor.svelte';
	import StoryAgent from '$lib/components/StoryAgent.svelte';
	import PlanAction from '$lib/components/PlanAction.svelte';
	import TaskPlan from '$lib/components/TaskPlan.svelte';
	import ForgeStatus, { type PullRequestStatus } from '$lib/components/ForgeStatus.svelte';
	import PageSidebar from '$lib/components/PageSidebar.svelte';
	import type { SidebarEntry } from '$lib/pagesidebar.svelte';
	import { inboxState } from '$lib/inbox.svelte';
	import { hasDraft } from '$lib/formdraft';
	import CriterionWaiver from '$lib/components/CriterionWaiver.svelte';
	import { toggleCriterion } from '$lib/review';
	import { openCriteria, type Waiver } from '$lib/waivers';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { flushSync, onMount, tick, untrack } from 'svelte';
	import { follow } from '$lib/events';
	import { render, enhance } from '$lib/markdown';
	import { agentLine, type Agent } from '$lib/agent';
	import { localDate, localTime } from '$lib/localtime';
	import {
		expectedCostLine,
		modelLine,
		spent,
		strategicLines,
		usageLine,
		type ExpectedCost,
		type Usage
	} from '$lib/usage';
	import {
		costOfDelayLines,
		costOfDelayStale,
		forecastLines,
		type CostOfDelay,
		type Forecast
	} from '$lib/planning';
	import { startable, type Hold, type StoryActivity } from '$lib/activity';
	import type { TaskPlan as Plan } from '$lib/taskplan';
	import type { Flow } from '$lib/lanes';
	import {
		isAccepted,
		isOpen,
		isPullable,
		isUnderway,
		isWaiting,
		itemMoves,
		stateTitle,
		type ItemMove
	} from '$lib/workflow';

	type Transition = { to: string; at: string; by: string };
	type Block = { from: string; until?: string; reason: string };
	type Item = {
		id: string;
		type: string;
		nature: string;
		title: string;
		status: string;
		parent?: string;
		owner?: string;
		created: string;
		updated: string;
		transitions: Transition[];
		blocked?: Block[];
		estimate?: string;
		stream?: string;
		tags?: string[];
		touches?: string[];
		topics?: string[];
		agent?: Agent;
		usage?: Usage;
		draft?: boolean;
		cost_of_delay?: CostOfDelay;
		forecast?: Forecast;
		waivers?: Waiver[];
		path: string;
		archived: boolean;
		body: string;
	};

	let item = $state<Item | null>(null);
	let children = $state<Item[]>([]);
	// A story's task plan (S-0176): flai sends it for a story with tasks.
	let plan = $state<Plan | undefined>();
	// What the item is expected to cost from its forecast or estimate (ADR-0083), when flai sends it.
	let expectedCost = $state<ExpectedCost | undefined>();
	// A story's pull request as flai serve last read it from the forge (S-0394): null for a story
	// with none, for any other item, and when it cannot be read, and then the page shows nothing.
	let pullRequest = $state<PullRequestStatus | null>(null);
	let html = $state('');
	let error = $state<string | null>(null);
	let notice = $state<string | null>(null);
	// A move to done refused for lint the fix left (S-0465): its findings, listed in place of the
	// notice, each file opened on its own checkout, and the key of each file saved since.
	let findings = $state<Finding[]>([]);
	let saved = $state<string[]>([]);
	// flai's refusal of that move, whose actions, Accept again among them, the findings draw (S-1036).
	let refused = $state<Refusal | undefined>(undefined);
	let writable = $state(false);
	// The board's lanes and moves from board.get (S-0758), asked with writable: what the item's state
	// is, and the moves offered from it, come from them; empty until read.
	let flow = $state<Flow>({ lanes: [], transitions: [] });
	let content: HTMLElement | undefined = $state();
	let entry = $state('');

	const id = $derived(page.params.id ?? '');
	// The moves the workflow lets a person make from the item's state (S-0758): forward, then send
	// back, then cancel.
	const moves = $derived(item ? itemMoves(flow, item.status, item.type) : []);
	const blocked = $derived((item?.blocked ?? []).some((b) => !b.until));
	// The reason of the open blocked interval, the last with no end, and the thread it names when
	// flai serve blocked the story because a thread on it awaits the operator, in exactly the words
	// of flai's workitem.AwaitingOperatorReason (S-1067): the status line then says Awaiting you on
	// it, linked to the thread as the inbox links it, in place of BLOCKED.
	const blockedReason = $derived(
		[...(item?.blocked ?? [])].reverse().find((b) => !b.until)?.reason ?? ''
	);
	const awaiting = $derived(/^awaiting the operator on (TH-\d{4,})$/.exec(blockedReason)?.[1]);
	// What stands between the story and review or its acceptance, or was waived so as not to (S-0969,
	// ADR-0406): its unticked criteria once it is worked, and any waived before that.
	const unticked = $derived.by(() => {
		if (item?.type !== 'story' || item.archived) return [];
		const worked = isUnderway(flow, item.status);
		return openCriteria(item.body, item.waivers).filter((c) => worked || c.waiver);
	});
	// A story an agent wrote that the operator has not finalized (S-0199): it says so, and the
	// operator takes it as their own with Finalize (S-0201).
	const draft = $derived(item?.type === 'story' && item.draft === true);
	// The item's planning data, read only (S-0199): each block a line, then lines under it.
	const costOfDelay = $derived(costOfDelayLines(item?.cost_of_delay));
	// The inputs changed after the planner set the value (ADR-0080), so it is to be worked out again.
	const valueStale = $derived(costOfDelayStale(item?.cost_of_delay));
	const staleNote =
		"The inputs changed after the value was set, so the planner's value is out of date.";
	const forecast = $derived(forecastLines(item?.forecast));
	// Who accepted a done story and on which day, from its last transition to done (ADR-0093). The
	// orchestrator's acceptance writes its evidence under ### Accepted by the orchestrator in the
	// story's Notes, which the line links to by the heading's anchor when the body has it.
	const accepted = $derived.by(() => {
		if (item?.type !== 'story' || !isAccepted(flow, item.status)) return null;
		const t = [...item.transitions].reverse().find((t) => isAccepted(flow, t.to));
		if (!t) return null;
		const evidence =
			t.by === 'orchestrator' &&
			item.body.split('\n').some((l) => l.trim() === '### Accepted by the orchestrator');
		return { by: t.by, on: localDate(t.at), evidence };
	});
	const expected = $derived(expectedCostLine(expectedCost));
	// What strategic agents such as the planner spent on the item, apart from its agents (ADR-0083).
	const strategic = $derived(strategicLines(item?.usage));
	// The form for another item of this one's type (S-0171): the dashboard makes epics and stories,
	// and a new story starts on its own (S-0192). Tasks are the agent's to write.
	const newQuery = $derived(
		writable && (item?.type === 'story' || item?.type === 'epic') ? `?type=${item.type}` : null
	);
	// A story's epic when it is open (S-0192): the form offers only an open, unarchived epic as a
	// parent, so New sibling waits until the epic is known to be one.
	let openParent = $state<string | null>(null);
	const siblingQuery = $derived(
		writable && item?.type === 'story' && item.parent && item.parent === openParent
			? `?type=story&parent=${encodeURIComponent(item.parent)}`
			: null
	);
	// A story under this epic (S-0191): only an open epic, since the form offers no other as a parent.
	const childQuery = $derived(
		writable && item?.type === 'epic' && !item.archived && isOpen(flow, item.status)
			? `?type=story&parent=${encodeURIComponent(item.id)}`
			: null
	);
	// Another story's claim holds it in ready (S-0129): StoryAgent reads it from flai and says why.
	let hold = $state<Hold | undefined>();
	// What the story's agent is doing, for its threads to say it is working on a reply (S-0154).
	let activity = $state<StoryActivity | undefined>();
	// The story whose branch a file named in the body or a thread saves on from the editor (S-0378):
	// an open story's, while its worktree holds the branch.
	const branch = $derived(
		item?.type === 'story' && !item.archived && isUnderway(flow, item.status) ? item.id : undefined
	);
	// Whether a story in progress or in review has no narrative (S-1043): its start was cut short,
	// or the file is gone. Asked at every load; only a read flai answers not found says so.
	let narrativeMissing = $state(false);
	// Whether Open the narrative passed here, so that the page says where the narrative now is.
	let narrativeOpened = $state(false);
	const narrative = $derived(
		item?.type === 'story'
			? narrativeMissing
				? null
				: `wip/${item.archived ? 'archive/agents' : 'agents'}/${item.id}.md`
			: item?.stream
				? `wip/agents/${item.stream}.md`
				: null
	);

	// The page's sections are panes chosen from its sidebar, one at a time (S-0460). The sidebar
	// counts the item's threads, resolved ones too, and lists Messages only for a story with
	// conversations, closed ones too, so the page reads both itself.
	let threads = $state<{ status: string }[]>([]);
	let conversations = $state(0);
	// Whether flai serve's agent action is on, asked only for a story in a state agents pull from,
	// where Start agent needs it.
	let agentsOn = $state(false);
	// The pane shown, bound to the sidebar: an action above that needs the body shows its pane.
	let shown = $state<string>();
	const kind = $derived(item ? item.type[0].toUpperCase() + item.type.slice(1) : '');
	const questions = $derived(
		item?.type === 'story'
			? (inboxState.data?.entries ?? []).filter((e) => e.kind === 'question' && e.item === item!.id)
					.length
			: 0
	);
	// The inbox links a thread or a question here (S-0155, S-0173): its pane is the one opened.
	const linked = $derived(
		page.url.searchParams.has('thread') || page.url.searchParams.has('question')
	);
	// The metadata block's fields, any of which puts it on the Planning and usage pane.
	const details = $derived(
		!!item &&
			!!(
				item.tags?.length ||
				item.topics?.length ||
				item.touches?.length ||
				item.owner ||
				item.estimate ||
				item.agent ||
				costOfDelay.length ||
				forecast.length ||
				expected
			)
	);
	// The panes in order, each left out when it would show nothing for the item. Questions and
	// threads stays for a writer, who opens a thread there, and for an inbox link to it.
	const sections = $derived.by((): SidebarEntry[] => {
		if (!item) return [];
		const story = item.type === 'story';
		const open = questions + threads.filter((t) => t.status !== 'resolved').length;
		const agent =
			!!activity ||
			!!pullRequest ||
			startable(activity, agentsOn, item.status, writable && !item.archived, flow);
		const all: (SidebarEntry | false)[] = [
			{ id: 'story', label: kind, mode: 'pane' },
			children.length > 0 && {
				id: 'children',
				label: item.type === 'epic' ? 'Stories' : 'Tasks',
				mode: 'pane'
			},
			(writable || linked || threads.length > 0 || questions > 0) && {
				id: 'threads',
				label: story ? 'Questions and threads' : 'Threads',
				count: open || undefined,
				mode: 'pane'
			},
			story && conversations > 0 && { id: 'messages', label: 'Messages', mode: 'pane' },
			story && agent && { id: 'agent', label: 'Agent', mode: 'pane' },
			{ id: 'history', label: 'History', mode: 'pane' },
			{ id: 'files', label: 'Files', mode: 'pane' },
			(spent(item.usage) || strategic.length > 0 || details) && {
				id: 'usage',
				label: 'Planning and usage',
				mode: 'pane'
			}
		];
		return all.filter((e): e is SidebarEntry => !!e);
	});
	// A conversation's anchor, as a board card links it (S-0338), is on Messages; any other hash
	// that is no pane's, such as a heading's in the body, is on the body's.
	const holder = (hash: string) => (/^MS-\d+$/.test(hash) ? 'messages' : 'story');

	async function askThreads(of: Item) {
		const data = await api(`/api/threads?on=${encodeURIComponent(of.id)}&all=1`)
			.then((r) => (r.ok ? r.json() : null))
			.catch(() => null);
		if (item?.id === of.id) threads = Array.isArray(data) ? data : [];
	}
	async function askMessages(of: Item) {
		if (of.type !== 'story') {
			conversations = 0;
			return;
		}
		const data = await api(`/api/messages?story=${encodeURIComponent(of.id)}&all=1`)
			.then((r) => (r.ok ? r.json() : null))
			.catch(() => null);
		if (item?.id === of.id) conversations = Array.isArray(data) ? data.length : 0;
	}
	async function askAgents(of: Item) {
		if (of.type !== 'story' || !isPullable(flow, of.status) || !writable || of.archived) {
			agentsOn = false;
			return;
		}
		const data = await api('/api/host-agent')
			.then((r) => (r.ok ? r.json() : null))
			.catch(() => null);
		if (item?.id === of.id) agentsOn = data?.enabled === true;
	}

	// What the body was last rendered for, with whether it was editable: a live reload that changes
	// neither leaves the body alone (keep), so a change elsewhere in the project does not redraw its
	// diagrams (S-0154). Every other load draws it again, as a refused tick needs.
	let rendered = '';
	// Whether the dashboard may write is asked once per item, not at every change.
	let writableFor = '';
	// So is whether a story's epic is open (S-0192), once per item and parent; an epic that cannot
	// be read is taken as not open, and the page does not wait for the answer.
	let parentFor = '';
	// An item with edits kept from an earlier visit opens in its editor (S-0871), once per item, so
	// that Cancel closes it for good.
	let draftFor = '';
	async function askParent(of: Item) {
		const key = `${of.id}>${of.parent ?? ''}`;
		if (parentFor === key) return;
		parentFor = key;
		openParent = null;
		if (!writable || of.type !== 'story' || !of.parent) return;
		const epic = await api(`/api/items/${encodeURIComponent(of.parent)}`)
			.then((r) => (r.ok ? r.json() : null))
			.catch(() => null);
		const open = !!epic?.item && !epic.item.archived && isOpen(flow, epic.item.status);
		if (open && parentFor === key) openParent = of.parent;
	}
	// Asked at every load, and of a story in progress or in review only, as stream.open opens no
	// other's: a read that fails otherwise than not found leaves it taken as there.
	async function askNarrative(of: Item) {
		if (of.type !== 'story' || of.archived || !isUnderway(flow, of.status)) {
			narrativeMissing = narrativeOpened = false;
			return;
		}
		const path = `wip/agents/${of.id}.md`;
		const missing = await api(`/api/docs/file?path=${encodeURIComponent(path)}`)
			.then((r) => r.status === 404)
			.catch(() => false);
		if (item?.id !== of.id) return;
		narrativeMissing = missing;
		if (missing) narrativeOpened = false;
	}
	// Asked at every load, so a story flai sends back for a failed check shows it as it moves.
	async function askForge(of: Item) {
		if (of.type !== 'story') {
			pullRequest = null;
			return;
		}
		const data = await api(`/api/items/${encodeURIComponent(of.id)}/forge`)
			.then((r) => (r.ok ? r.json() : null))
			.catch(() => null);
		if (item?.id === of.id) pullRequest = data?.pull_request ?? null;
	}
	async function load(keep = false) {
		const r = await api(`/api/items/${id}`);
		if (!r.ok) {
			error = (await r.json()).error ?? r.statusText;
			return;
		}
		const data = await r.json();
		error = null;
		item = data.item;
		children = data.children;
		plan = data.plan;
		expectedCost = data.expected_cost;
		if (writableFor !== item!.id) {
			const board = await (await api('/api/board')).json();
			writable = board.writable;
			flow = { lanes: board.lanes ?? [], transitions: board.transitions ?? [] };
			writableFor = item!.id;
		}
		if (draftFor !== item!.id) {
			draftFor = item!.id;
			if (canEdit && hasDraft(`item:${item!.id}`)) editing = true;
		}
		void askParent(item!);
		void askNarrative(item!);
		void askForge(item!);
		void askThreads(item!);
		void askMessages(item!);
		void askAgents(item!);
		const next = render(item!.body, item!.path);
		if (keep && next + canEdit === rendered) return;
		// cleared first, so that the same body is drawn again rather than left as it was
		html = '';
		await tick();
		html = next;
		rendered = next + canEdit;
	}

	// The body's diagrams and links are drawn, and its criteria wired, wherever its article is: at
	// a load that changes it, and each time its pane is shown again, which draws a new article.
	$effect(() => {
		const el = content;
		if (!el || !html) return;
		untrack(() => void decorate(el));
	});
	async function decorate(el: HTMLElement) {
		await enhance(el, themeState.dark, { story: branch });
		if (canEdit) wireCriteria(el);
	}

	// Stories and epics are edited here (S-0085); tasks are the agent's to write, and their body
	// can still be opened as a document. A closed or archived item is not edited.
	let editing = $state(false);
	const canEdit = $derived(
		writable &&
			!!item &&
			!item.archived &&
			(item.type === 'story' || item.type === 'epic') &&
			isOpen(flow, item.status)
	);

	/** The rendered criteria become tickable in place: each tick is an edit of the body by flai. */
	function wireCriteria(article: HTMLElement) {
		const heading = [...article.querySelectorAll('h2')].find(
			(h) => h.textContent?.trim().toLowerCase() === 'acceptance criteria'
		);
		const boxes: HTMLInputElement[] = [];
		for (
			let el = heading?.nextElementSibling;
			el && el.tagName !== 'H2';
			el = el.nextElementSibling
		)
			boxes.push(...el.querySelectorAll<HTMLInputElement>('input[type="checkbox"]'));
		boxes.forEach((box, i) => {
			box.disabled = false;
			box.setAttribute('aria-label', `criterion ${i + 1}`);
			box.addEventListener('change', () => void tickCriterion(i));
		});
	}

	async function tickCriterion(index: number) {
		notice = null;
		const shown = await api(`/api/items/${id}/edit`);
		const view = await shown.json().catch(() => ({}));
		const body = shown.ok ? toggleCriterion(view.body ?? '', index) : null;
		if (body === null) {
			notice = `refused: ${view.error ?? 'that criterion is no longer there; the page was reloaded'}`;
			return load();
		}
		const r = await api(`/api/items/${id}/edit`, {
			method: 'PUT',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ hash: view.hash, body })
		});
		if (!r.ok) notice = `refused: ${(await r.json().catch(() => ({}))).error ?? r.statusText}`;
		await load();
	}
	$effect(() => {
		void id;
		load();
	});
	// The item, its history, its children, and its body follow the work items as they change
	// (S-0154, S-0161).
	onMount(() => follow(['item'], () => void load(true)));
	// A missing narrative is asked for again as narratives change, so one opened elsewhere shows.
	onMount(() =>
		follow(['narrative'], () => {
			if (item && narrativeMissing) void askNarrative(item);
		})
	);
	// So do the threads and conversations the sidebar counts; a conversation's file is a document.
	onMount(() =>
		follow(['thread', 'document'], () => {
			if (!item) return;
			void askThreads(item);
			void askMessages(item);
		})
	);

	function fileSaved(key: string) {
		if (!saved.includes(key)) saved = [...saved, key];
	}

	async function post(path: string, body: Record<string, unknown>) {
		notice = null;
		findings = [];
		saved = [];
		refused = undefined;
		const r = await api(path, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify(body)
		});
		const data = await r.json();
		if (!r.ok) {
			findings = findingsOf(data);
			refused = refusalOf(data, r.statusText);
			if (!findings.length) notice = `refused: ${data.error}`;
		} else if (data.tags?.length) notice = `accepted: released ${data.tags.join(', ')}`;
		else notice = `done${data.warnings?.length ? ': ' + data.warnings.join(' ') : ''}`;
		await load();
	}
	// The state a confirmed acceptance or cancellation moves the item to, while it is confirmed.
	let accepting = $state<string | null>(null);
	let cancelling = $state<string | null>(null);
	function move(m: ItemMove) {
		// A story's move that accepts it is an acceptance: confirm with the plan first (S-0046).
		if (m.effects.includes('accept') && item?.type === 'story') {
			accepting = m.to;
			return;
		}
		// A cancellation takes everything open under the item with it: show that first, and take
		// its reason there (S-0070).
		if (m.effects.includes('cancel')) {
			cancelling = m.to;
			return;
		}
		// Any other move the workflow asks a reason for, such as a send-back, asks for it here.
		let reason: string | undefined;
		if (m.reason) {
			reason = prompt(`Reason for ${m.title}:`) ?? undefined;
			if (!reason) return;
		}
		post(`/api/items/${id}/move`, { to: m.to, reason });
	}
	function block() {
		const reason = prompt('Why is it blocked?');
		if (reason) post(`/api/items/${id}/block`, { reason });
	}
</script>

<svelte:head><title>{id} · flaiover</title></svelte:head>

{#if accepting && item}
	<AcceptConfirm
		id={item.id}
		oncancel={() => (accepting = null)}
		onconfirm={async () => {
			await post(`/api/items/${item!.id}/move`, { to: accepting });
			accepting = null;
		}}
	/>
{/if}

{#if cancelling && item}
	<CancelConfirm
		id={item.id}
		{flow}
		oncancel={() => (cancelling = null)}
		onconfirm={async (reason) => {
			await post(`/api/items/${item!.id}/move`, { to: cancelling, reason });
			cancelling = null;
		}}
	/>
{/if}

{#if error}
	<p class="rounded border border-danger bg-danger-soft p-3 text-sm text-danger">{error}</p>
{:else if item}
	<div class="space-y-6">
		<div class="min-w-0">
			<div class="flex items-start justify-between gap-4">
				<h1 class="text-2xl font-semibold">
					<span class="font-mono">{item.id}</span>
					{item.title}
					{#if draft}<span
							class="ml-1 align-middle text-sm font-semibold text-warn"
							data-testid="item-draft">[Draft]</span
						>{/if}
				</h1>
				{#if newQuery}
					<div class="flex shrink-0 gap-2">
						<!-- Another of the same type, without going back to the board (S-0171), on a story
						     whose epic is open another under it (S-0192), and on an open epic a story under
						     it (S-0191). -->
						<!-- eslint-disable svelte/no-navigation-without-resolve -- the path is resolve()d; the rule does not follow the query added to it -->
						<a
							class="rounded border border-line-strong bg-surface px-2 py-1 text-sm whitespace-nowrap hover:bg-raised"
							href={resolve('/new') + newQuery}
							data-testid="new-same-type">New {item.type}</a
						>
						{#if siblingQuery}
							<a
								class="rounded border border-line-strong bg-surface px-2 py-1 text-sm whitespace-nowrap hover:bg-raised"
								href={resolve('/new') + siblingQuery}
								data-testid="new-sibling-story">New sibling</a
							>
						{/if}
						{#if childQuery}
							<a
								class="rounded border border-line-strong bg-surface px-2 py-1 text-sm whitespace-nowrap hover:bg-raised"
								href={resolve('/new') + childQuery}
								data-testid="new-child-story">Create story</a
							>
						{/if}
						<!-- eslint-enable svelte/no-navigation-without-resolve -->
					</div>
				{/if}
			</div>
			<p class="mt-1 text-sm text-muted" data-testid="item-line">
				<KindChips type={item.type} nature={item.nature} /> ·
				<span class="font-medium">{stateTitle(flow, item.status)}</span>
				<!-- eslint-disable svelte/no-navigation-without-resolve -- the path is resolve()d; the rule does not follow the query added to it -->
				{#if blocked && awaiting}<a
						class="ml-1 font-semibold text-danger underline"
						href={resolve('/items/[id]', { id: item.id }) +
							`?thread=${encodeURIComponent(awaiting)}`}
						data-testid="awaiting"
						data-thread={awaiting}
						title={blockedReason}>Awaiting you on {awaiting}</a
					>{:else if blocked}<span
						class="ml-1 font-semibold text-danger"
						data-testid="blocked"
						title={blockedReason || undefined}>BLOCKED</span
					>{/if}
				<!-- eslint-enable svelte/no-navigation-without-resolve -->
				{#if hold && item.type === 'story'}<span
						class="ml-1 font-semibold text-warn"
						title={hold.reason}
						data-testid="held">HELD</span
					>{/if}
				{#if item.archived}· archived{/if}
				{#if item.parent}· parent <a
						class="underline"
						href={resolve('/items/[id]', { id: item.parent })}>{item.parent}</a
					>{/if}
			</p>
			{#if accepted}
				<!-- Its evidence link draws the body's pane before the browser follows it, so it lands. -->
				<p class="mt-1 text-sm text-muted" data-testid="item-accepted">
					Accepted by {accepted.by} on {accepted.on}{#if accepted.evidence}, with
						<a
							class="underline"
							href="#accepted-by-the-orchestrator"
							onclick={() => {
								shown = 'story';
								flushSync();
							}}
							data-testid="item-accepted-evidence">its evidence</a
						> in the Notes{/if}.
				</p>
			{/if}
			{#if notice}<DismissibleNotice
					class="mt-2 rounded border border-line-strong bg-raised p-2 text-sm"
					testid="item-notice"
					text={notice}
					links={{ story: branch }}
					ondismiss={() => (notice = null)}
				/>{/if}
			{#if findings.length}
				<AcceptFindings
					id={item.id}
					status={item.status}
					{findings}
					{saved}
					onsaved={fileSaved}
					refusal={refused}
					onEnded={() => load()}
				/>
			{/if}
			{#if narrativeMissing}
				<!-- Open the narrative (S-1043): stream.open, as flai stream open does; once it passes the
				     page reads the item again, and the narrative shows in place of this notice. -->
				<section
					class="mt-2 rounded border border-warn bg-warn-soft p-2 text-sm"
					data-testid="item-no-narrative"
				>
					<p>
						{item.id} has no narrative: its start was cut short, or the narrative is missing. It cannot
						be closed out or rebased until the narrative is open.
					</p>
					{#if writable}
						<div class="mt-2">
							<Actions
								actions={[openNarrative(item.id)]}
								onEnded={(_, end) => {
									if (end.state !== 'passed') return;
									narrativeOpened = true;
									void load();
								}}
							/>
						</div>
					{/if}
				</section>
			{:else if narrativeOpened && narrative}
				<p class="mt-2 text-sm text-muted" data-testid="item-narrative-opened">
					The narrative is open: <a
						class="underline"
						href={resolve('/docs/[...path]', { path: narrative })}>{narrative}</a
					>
				</p>
			{/if}
			{#if writable && !item.archived}
				<div class="mt-3 flex flex-wrap gap-2">
					{#each moves as m (m.to)}
						<button
							type="button"
							class="rounded border border-line-strong px-2 py-1 text-xs hover:bg-raised"
							onclick={() => move(m)}>→ {m.title}</button
						>
					{/each}
					{#if canEdit && !editing}
						<!-- The editor is on the body's pane, which it shows. -->
						<button
							type="button"
							class="rounded border border-line-strong px-2 py-1 text-xs hover:bg-raised"
							onclick={() => {
								editing = true;
								shown = 'story';
							}}
							data-testid="edit-item">edit…</button
						>
					{/if}
					{#if canEdit}
						<!-- flai plans an epic or a story that is open, as it is edited here (S-0208). -->
						<PlanAction id={item.id} onresult={(text) => (notice = text)} />
					{/if}
					{#if draft}
						<button
							type="button"
							class="rounded border border-line-strong px-2 py-1 text-xs hover:bg-raised"
							onclick={() => post(`/api/items/${id}/finalize`, {})}
							data-testid="item-finalize">Finalize</button
						>
					{/if}
					{#if blocked}
						<button
							type="button"
							class="rounded border border-line-strong px-2 py-1 text-xs"
							onclick={() => post(`/api/items/${id}/unblock`, {})}>unblock</button
						>
					{:else if isOpen(flow, item.status)}
						<button
							type="button"
							class="rounded border border-line-strong px-2 py-1 text-xs"
							onclick={block}>block…</button
						>
					{/if}
				</div>
			{/if}
		</div>
		<!-- One section at a time, chosen from the sidebar (S-0460): the body on arrival, and
		     Questions and threads for the inbox's link to a thread or a question there. -->
		<PageSidebar
			label="{kind} sections"
			entries={sections}
			fallback={linked ? 'threads' : 'story'}
			match={holder}
			bind:current={shown}
		>
			{#snippet pane(id: string)}
				{#if item}
					{#if id === 'story'}
						<div class="space-y-4">
							{#if item.type === 'story' && isWaiting(flow, item.status)}
								<p class="text-sm">
									<a
										class="rounded border border-line-strong px-2 py-1 hover:bg-raised"
										href={resolve('/review/[id]', { id: item.id })}>Review this story</a
									>
									<span class="ml-2 text-xs text-muted"
										>criteria, narrative, threads, the branch's diff, and what accepting does</span
									>
								</p>
							{/if}
							{#if unticked.length && !editing}
								<section
									class="rounded border border-line bg-surface p-3 text-sm"
									data-testid="unticked-criteria"
								>
									<h2 class="font-medium">Unticked criteria</h2>
									<p class="mb-2 text-xs text-muted">
										The story goes to review, and is accepted, only once each is ticked below or
										waived by you.
									</p>
									<ol class="space-y-2">
										{#each unticked as c (c.n)}
											<li>
												<p>{c.n}. <LogText text={c.text} /></p>
												<CriterionWaiver
													story={item.id}
													criterion={c}
													writable={canEdit}
													onchange={() => load(true)}
												/>
											</li>
										{/each}
									</ol>
								</section>
							{/if}
							{#if editing}
								<ItemEditor
									id={item.id}
									oncancel={() => {
										// the body may have changed while it was edited: draw it with its criteria wired
										editing = false;
										void load();
									}}
									onsaved={async (changed) => {
										editing = false;
										notice = changed.length ? `saved: ${changed.join(', ')}` : 'nothing changed';
										await load();
									}}
								/>
							{:else}
								<article bind:this={content} class="prose max-w-none">
									<!-- eslint-disable-next-line svelte/no-at-html-tags -- markdown of the project, asked of flai on the host, rendered client side -->
									{@html html}
								</article>
							{/if}
						</div>
					{:else if id === 'children'}
						<div class="space-y-4 text-sm">
							<section class="rounded border border-line bg-surface p-3">
								<h2 class="mb-2 font-medium">Children</h2>
								<ul class="space-y-1 text-xs">
									{#each children as c (c.id)}
										<li>
											<a class="font-mono underline" href={resolve('/items/[id]', { id: c.id })}
												>{c.id}</a
											> <span class="text-muted">{c.status}</span>
											{#if c.type === 'story' && c.draft}<span
													class="font-semibold text-warn"
													data-testid="child-draft">Draft</span
												>{/if}
											{c.title}
										</li>
									{/each}
								</ul>
							</section>
							{#if item.type === 'story' && plan}
								<TaskPlan
									{plan}
									titles={Object.fromEntries(children.map((c) => [c.id, c.title]))}
								/>
							{/if}
						</div>
					{:else if id === 'threads'}
						{#if item.type === 'story'}
							<!-- Its narrative's open questions, answered here: the inbox leads to them (S-0173). -->
							<OpenQuestions
								story={item.id}
								writable={writable && !item.archived}
								select={page.url.searchParams.get('question') ?? undefined}
							/>
						{/if}
						<Threads
							on={item.id}
							story={branch}
							{writable}
							select={page.url.searchParams.get('thread') ?? undefined}
							agent={item.type === 'story' ? activity : undefined}
						/>
					{:else if id === 'messages'}
						<!-- Its conversations with other stories' agents, read only (S-0336). -->
						<Messages story={item.id} />
					{:else if id === 'history'}
						<section class="rounded border border-line bg-surface p-3 text-sm">
							<h2 class="mb-2 font-medium">History</h2>
							<ol class="space-y-1 text-xs">
								<li><span class="font-mono text-muted">{localTime(item.created)}</span> created</li>
								{#each item.transitions as t (t.at + t.to)}
									<li>
										<span class="font-mono text-muted">{localTime(t.at)}</span>
										{t.to} <span class="text-muted">by {t.by}</span>
									</li>
								{/each}
							</ol>
							{#if item.blocked?.length}
								<h3 class="mt-3 mb-1 font-medium">Blocked</h3>
								<ul class="space-y-1 text-xs">
									{#each item.blocked as b (b.from)}
										<li>
											<span class="font-mono text-muted">{localTime(b.from)}</span> →
											{b.until ? localTime(b.until) : 'open'}: <LogText text={b.reason} />
										</li>
									{/each}
								</ul>
							{/if}
						</section>
					{:else if id === 'files'}
						<div class="space-y-4 text-sm">
							<section class="rounded border border-line bg-surface p-3">
								<h2 class="mb-2 font-medium">Files</h2>
								<p class="text-xs">
									<a class="underline" href={resolve('/docs/[...path]', { path: item.path })}
										>{item.path}</a
									>
									{#if writable && !item.archived && item.type === 'task'}
										· <a class="underline" href={resolve('/edit/[...path]', { path: item.path })}
											>edit the body</a
										>
									{/if}
								</p>
								{#if narrative}
									<p class="mt-1 text-xs">
										narrative: <a
											class="underline"
											href={resolve('/docs/[...path]', { path: narrative })}>{narrative}</a
										>
									</p>
									{#if writable && item.type === 'story' && !item.archived}
										<form
											class="mt-2 flex gap-2"
											onsubmit={(e) => {
												e.preventDefault();
												if (entry.trim()) {
													post(`/api/streams/${item!.id}/log`, { entry });
													entry = '';
												}
											}}
										>
											<input
												class="min-w-0 flex-1 rounded border border-line-strong px-2 py-1 text-xs"
												placeholder="log entry"
												bind:value={entry}
											/>
											<button
												type="submit"
												class="rounded border border-line-strong px-2 py-1 text-xs">log</button
											>
										</form>
									{/if}
								{/if}
							</section>
							{#if item.type === 'task' && writable && !item.archived}
								<p class="text-xs text-muted">
									Tasks are the agent's to write. Their title and fields are not edited here; the
									body can be opened as a document.
								</p>
							{/if}
						</div>
					{:else if id === 'usage'}
						<div class="space-y-4 text-sm">
							{#if spent(item.usage) || strategic.length}
								<section
									class="rounded border border-line bg-surface p-3 text-xs"
									data-testid="item-usage"
								>
									<div class="mb-1 font-medium">usage</div>
									{#if spent(item.usage)}<div>{usageLine(item.usage)}</div>
										{#each item.usage.models as m (m.model)}<div class="text-muted">
												{modelLine(m)}
											</div>{/each}{/if}
									{#each strategic as line, i (i)}<div data-testid="item-strategic">
											{line}
										</div>{/each}
								</section>
							{/if}
							{#if details}
								<section class="rounded border border-line bg-surface p-3 text-xs">
									{#if item.owner}<div>owner: {item.owner}</div>{/if}
									{#if item.estimate}<div>estimate: {item.estimate}</div>{/if}
									{#if costOfDelay.length}<div data-testid="item-cost-of-delay">
											<div>{costOfDelay[0]}</div>
											{#each costOfDelay.slice(1) as line, i (i)}<div class="text-muted">
													{line}
												</div>{/each}
											{#if valueStale}<div
													class="font-semibold text-warn"
													data-testid="item-cost-of-delay-stale"
												>
													{staleNote}
												</div>{/if}
										</div>{/if}
									{#if forecast.length}<div data-testid="item-forecast">
											<div>{forecast[0]}</div>
											{#each forecast.slice(1) as line, i (i)}<div class="text-muted">
													{line}
												</div>{/each}
										</div>{/if}
									{#if expected}<div data-testid="item-expected-cost">{expected}</div>{/if}
									{#if item.tags?.length}<div>tags: {item.tags.join(', ')}</div>{/if}
									{#if item.topics?.length}<div data-testid="item-topics">
											topics: {item.topics.join(', ')}
										</div>{/if}
									{#if item.touches?.length}<div>touches: {item.touches.join(', ')}</div>{/if}
									{#if item.agent}<div data-testid="item-agent">
											agent: {agentLine(item.agent)}
										</div>{/if}
								</section>
							{/if}
						</div>
					{/if}
				{/if}
			{/snippet}
			<!-- The Agent pane's content stays drawn on every pane, hidden on the others: the story's
			     hold marks the header HELD (S-0129), and what its agent is doing tells the threads it
			     is at work on a reply (S-0154). -->
			{#if item.type === 'story'}
				<div class="space-y-4 text-sm" hidden={shown !== 'agent'} data-testid="item-agent-pane">
					<StoryAgent
						story={item.id}
						{flow}
						status={item.status}
						writable={writable && !item.archived}
						onhold={(h) => (hold = h)}
						onactivity={(a) => (activity = a)}
					/>
					<ForgeStatus status={pullRequest} />
				</div>
			{/if}
		</PageSidebar>
	</div>
{:else}
	<p class="text-sm text-muted">Loading…</p>
{/if}
