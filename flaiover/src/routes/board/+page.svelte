<script lang="ts">
	import { api } from '$lib/api';
	import type { Action, RunEnd } from '$lib/actions';
	import { resolve } from '$app/paths';
	import { goto } from '$app/navigation';
	import { projectState } from '$lib/project.svelte';
	import { projectHref } from '$lib/projectlinks';
	import LaneMenu, { type LaneAction } from '$lib/components/LaneMenu.svelte';
	import CardMenu from '$lib/components/CardMenu.svelte';
	import type { MenuClose } from '$lib/components/Menu.svelte';
	import type { CardEntry } from '$lib/cardmenu';
	import { longPress } from './longpress';
	import LaneMoveDialog from '$lib/components/LaneMoveDialog.svelte';
	import WipLimitDialog from '$lib/components/WipLimitDialog.svelte';
	import {
		archiveOrder,
		backOf,
		cancelMove,
		forwardOf,
		laneCounts,
		laneOf,
		laneRuns,
		laneTitle,
		longCounts,
		needsReason,
		operatorMove,
		shortCounts,
		type Flow
	} from '$lib/lanes';
	import AcceptConfirm from '$lib/components/AcceptConfirm.svelte';
	import AcceptFindings, { findingsOf, type Finding } from '$lib/components/AcceptFindings.svelte';
	import Refusal from '$lib/components/Refusal.svelte';
	import { SHELL_ONLY } from '$lib/components/Actions.svelte';
	import { refusalOf, refusalParts, type Refusal as RefusalData } from '$lib/refusal';
	import CancelConfirm from '$lib/components/CancelConfirm.svelte';
	import BoardCard, {
		type CardCloseOut,
		type CardJob,
		type StorySummary
	} from '$lib/components/BoardCard.svelte';
	import MergeQueue, {
		queueMarks,
		verifying,
		type MergeQueueState
	} from '$lib/components/MergeQueue.svelte';
	import BoardLegend from '$lib/components/BoardLegend.svelte';
	import { boardTypes, type ItemType } from '$lib/boardtypes.svelte';
	import { boardNatures } from '$lib/boardnatures.svelte';
	import { boardEpic, effectiveEpic, epicOptions, inEpic } from '$lib/boardepic.svelte';
	import EpicFilter from '$lib/components/EpicFilter.svelte';
	import { boardSearch } from '$lib/boardsearch.svelte';
	import CardSearch from '$lib/components/CardSearch.svelte';
	import BoardControls from '$lib/components/BoardControls.svelte';
	import { laneCollapse } from '$lib/lanecollapse.svelte';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import HostAgentNotice from '$lib/components/HostAgentNotice.svelte';
	import {
		anyRunning,
		storyActivity,
		type HostAgent,
		type PlanRun,
		type Share
	} from '$lib/activity';
	import MainCheckoutNotice from '$lib/components/MainCheckoutNotice.svelte';
	import PublishBanner from '$lib/components/PublishBanner.svelte';
	import type { MainStatus } from '$lib/checkout';
	import { doneLane, type RemoteTags, type Unplanned } from '$lib/publish';
	import DismissibleNotice from '$lib/components/DismissibleNotice.svelte';
	import IdLink from '$lib/components/IdLink.svelte';
	import CardReorder from '$lib/components/CardReorder.svelte';
	import {
		canReorderOnto,
		dropPlacement,
		endPlacement,
		keyStep,
		reorderable,
		stepPlacement,
		type Placement
	} from '$lib/reorder';
	import { onMount, tick } from 'svelte';
	import { debounced, follow, listen } from '$lib/events';
	import { roleKeys, roleRunsByItem } from '$lib/indicators';
	import type { TaskSummary } from '$lib/taskplan';

	type Card = {
		id: string;
		type: string;
		title: string;
		nature: string;
		parent?: string;
		parent_title?: string;
		epic?: string;
		status: string;
		blocked: boolean;
		draft?: boolean;
		age_seconds: number;
		archived?: boolean;
		tasks?: TaskSummary;
		shared?: Share[];
		stories?: StorySummary;
		closeout?: CardCloseOut;
		deploy?: CardJob;
		checks?: CardJob;
	};
	type Board = Flow & {
		wip_limits: Record<string, number>;
		order: string[];
		writable: boolean;
		columns: Record<string, Card[]>;
		/** The merge queue (S-0398); absent from an older flai or when flai could not read it. */
		queue?: MergeQueueState;
	};

	let board = $state<Board | null>(null);
	// The lanes and the moves between them are the workflow's, as board.get answers them (S-0753):
	// what the board draws, offers, and takes, by lane kind, never by a state's name.
	const flow = $derived<Flow>(board ?? { lanes: [], transitions: [] });
	const kindOf = (lane: string) => laneOf(flow, lane)?.kind;
	// story, on a refused move, is the item's whose branch the files the refusal names are fixed on;
	// findings, on a move to done refused for lint the fix left, are listed in place of the text, each
	// file opened on its own checkout (S-0465), and saved holds the key of each file saved since;
	// refusal, flai's refusal, whose actions, Accept again among them, are drawn under them (S-1036);
	// rest, on a refused write from a card's menu, is what resolves it, drawn under the text (I-0562).
	let notice = $state<{
		kind: 'error' | 'warn' | 'ok';
		text: string;
		story?: string;
		findings?: Finding[];
		refusal?: RefusalData;
		rest?: RefusalData;
	} | null>(null);
	let saved = $state<string[]>([]);
	let dragging = $state<string | null>(null);
	let over = $state<string | null>(null);

	async function load() {
		const r = await api('/api/board');
		const body = await r.json();
		// Without a flai on the host there is no board to show; the banner says why (S-0073).
		if (!r.ok) {
			if (!board) notice = { kind: 'error', text: body.error ?? r.statusText };
			return;
		}
		if (notice?.kind === 'error' && !board) notice = null;
		board = body;
		laneCollapse.setLanes(body.lanes);
	}

	// Everything accepted and unreleased since each component's last tag (S-0087), for the accepted
	// lane's Publish banner and to mark its own cards as waiting rather than published. Fetched
	// here, not inside the banner, so the two share one answer instead of asking twice (I-0033).
	type PendingItem = { id: string; title: string; level: string };
	type PendingPlan = {
		component: { name: string };
		level: string;
		from: string;
		to: string;
		items: PendingItem[];
	};
	let publishPlans = $state<PendingPlan[]>([]);
	let publishEnabled = $state(false);
	// how the clone's release tags stand against the remote's (S-0174), and what no plan covers
	// (I-0024)
	let publishRemote = $state<RemoteTags | null>(null);
	let publishUnplanned = $state<Unplanned[]>([]);
	async function loadPublish() {
		try {
			const r = await api('/api/publish');
			if (!r.ok) return;
			const body = await r.json();
			publishPlans = body.plans ?? [];
			publishEnabled = body.push_enabled === true;
			publishRemote = body.remote ?? null;
			publishUnplanned = body.unplanned ?? [];
		} catch {
			// keep what we had: a failed question is not news
		}
	}
	// How git stands in the project's main checkout, for the notice that it is off main (S-1096). A
	// flai without main.status, or one that could not read it, leaves the notice out.
	let checkout = $state<MainStatus | null>(null);
	async function loadCheckout() {
		try {
			const r = await api('/api/checkout');
			const body = r.ok ? await r.json() : null;
			checkout = typeof body?.main === 'string' ? body : null;
		} catch {
			checkout = null;
		}
	}
	// What flai on the host knows of the agents it started (S-0104): the indicators on each card and
	// the notice above the board, from one answer. An agent ends without changing a file, so while
	// one runs the board asks again now and then.
	let hostAgent = $state<HostAgent | null>(null);
	async function loadAgents() {
		try {
			const r = await api('/api/host-agent');
			if (r.ok) hostAgent = await r.json();
		} catch {
			// keep what we had
		}
	}
	const activity = $derived(storyActivity(hostAgent));
	// The role runs under way on each item, and the roles the legend names, for the roles whose files
	// name an indicator, the planner's among them (S-0874).
	const roleRuns = $derived(roleRunsByItem(hostAgent?.state?.roles));
	const roleLegend = $derived(roleKeys(hostAgent?.state?.roles));
	$effect(() => {
		if (!anyRunning(hostAgent)) return;
		const t = setInterval(() => void loadAgents(), 15000);
		return () => clearInterval(t);
	});

	// The merge queue (S-0399) as /api/queue last read it, fresh from flai, with whether the
	// merge-queue host action is on; until it answers, the board's own. The queue's state is in the
	// host's .flai-cache, which no change notice reports, so while a batch is under verification the
	// board asks for it every 10 seconds, to show its step and its result as they change; work items
	// changing ask for it at once.
	let liveQueue = $state<MergeQueueState | null | undefined>(undefined);
	let queueEnabled = $state<boolean | undefined>(undefined);
	const queue = $derived(liveQueue === undefined ? board?.queue : (liveQueue ?? undefined));
	async function loadQueue() {
		try {
			const r = await api('/api/queue');
			if (!r.ok) return;
			const body = await r.json();
			liveQueue = body.queue ?? null;
			queueEnabled = body.enabled === true;
		} catch {
			// keep what we had
		}
	}
	$effect(() => {
		if (!verifying(queue)) return;
		const t = setInterval(() => void loadQueue(), 10000);
		return () => clearInterval(t);
	});

	// Each card in review's place in the merge queue, or why it is not eligible (S-0398).
	const marks = $derived(queueMarks(queue));

	const waitingIds = $derived(
		new Set([
			...publishPlans.flatMap((p) => p.items.map((it) => it.id)),
			...publishUnplanned.map((u) => u.id)
		])
	);

	onMount(() => {
		load();
		void loadPublish();
		void loadCheckout();
		void loadAgents();
		void loadQueue();
		void boardSearch.run();
		// The board and the Publish banner are read from the work items: a narrative, a thread, or a
		// document changing asks for neither of them, and changes that arrive together ask once
		// (S-0161). The agents are read from the items and the threads, and flai serve says when one
		// starts or ends. A story's rebase and resolve job moving changes no file either, and flai serve
		// says so: its card's step and its place in the merge queue are asked for again (S-0867). Nor
		// does a story's deploy or checks run starting, moving on, or ending, and flai serve says so:
		// the board is asked for again, for the card's deploying and checking dots (ADR-0357). Nor does
		// a story's rebase merge opening, moving on, or ending: the board is asked for again, for the
		// card's link to its merge page (S-1028).
		const agents = debounced(() => void loadAgents());
		const rebase = debounced(() => {
			load();
			void loadQueue();
		});
		const jobs = debounced(() => load());
		const stops = [
			follow(['item'], () => {
				load();
				void loadPublish();
				void loadCheckout();
				void loadQueue();
				void boardSearch.run();
			}),
			follow(['item', 'thread'], () => void loadAgents()),
			listen({
				agent: () => agents(),
				resolve: () => rebase(),
				kluster: () => jobs(),
				checks: () => jobs(),
				merge: () => jobs()
			})
		];
		return () => {
			for (const stop of stops) stop();
			agents.stop();
			rebase.stop();
			jobs.stop();
			boardSearch.stop();
		};
	});

	// From sm every lane shows its cards (S-0462): there a heading reads as open and toggles nothing,
	// so the choice kept for a narrow screen is left as it was.
	let wide = $state(false);
	$effect(() => {
		if (typeof matchMedia !== 'function') return;
		const sm = matchMedia('(min-width: 40rem)');
		wide = sm.matches;
		const onchange = (e: MediaQueryListEvent) => (wide = e.matches);
		sm.addEventListener('change', onchange);
		return () => sm.removeEventListener('change', onchange);
	});

	// What a lane holds: while the clone lags its remote's release tags, the accepted lane leaves out
	// the archived cards it holds only because they look unpublished (S-0174).
	const held = (state: string) => {
		const column = board?.columns[state] ?? [];
		return kindOf(state) === 'accepted' ? doneLane(column, publishRemote) : column;
	};
	// The epics the board's epic filter offers, its open epics not archived, and the one chosen while
	// it is among them (S-0869).
	const epics = $derived(epicOptions(Object.values(board?.columns ?? {}).flat(), flow));
	const epic = $derived(effectiveEpic(boardEpic.selected, epics));
	// The types (S-0141, S-0303) and the natures (S-0302) toggled on in its legend, the epic chosen
	// beside it (S-0869), and the text searched for below that (S-0971): a lane shows a card only when
	// all four let it. None hides anything from the WIP counts or reordering, which count stories
	// regardless, nor from the lane's counts by type (S-0256), which count every card it holds.
	const cards = (state: string) =>
		held(state).filter(
			(c) =>
				boardTypes.shown[c.type as ItemType] &&
				boardNatures.isShown(c.nature) &&
				inEpic(c, epic) &&
				boardSearch.shows(c.id)
		);
	const count = (state: string) =>
		(board?.columns[state] ?? []).filter((c) => c.type === 'story').length;

	// A story dropped where the move accepts it is an acceptance: confirm with the plan first (S-0046).
	let accepting = $state<{ id: string; to: string } | null>(null);
	function cardOf(id: string): Card | undefined {
		for (const cards of Object.values(board?.columns ?? {})) {
			const c = cards.find((x) => x.id === id);
			if (c) return c;
		}
	}
	// A drop is the workflow's move a person may make from the card's lane to the lane dropped on
	// (S-0753), and only such a lane takes it; the move's effect says whether it is an acceptance or a
	// cancellation, which are confirmed first.
	function request(id: string, to: string) {
		const card = cardOf(id);
		const m = card && operatorMove(flow, card.status, to, card.type);
		if (!m) return;
		if (m.effects.includes('accept') && card.type === 'story') accepting = { id, to };
		else if (m.effects.includes('cancel')) cancelling = { id, to };
		else void move(id, to);
	}
	// A cancellation takes everything open under the item with it: show that first (S-0070).
	let cancelling = $state<{ id: string; to: string } | null>(null);

	// Reordering within backlog and ready (S-0057). `marker` is where a drop would put the
	// dragged story: above or below a card, or at the end of its column.
	let marker = $state<{ id: string; half: 'above' | 'below' } | { end: string } | null>(null);
	const stories = (state: string) =>
		(board?.columns[state] ?? []).filter((c) => c.type === 'story').map((c) => c.id);
	const writable = () => board?.writable === true;

	// A card's own link, inside its wrapper: another card's ID link to it, or a notice's, carries
	// the same data-id (S-1052).
	const cardLink = (id: string) => `[data-card="${id}"] a[data-id="${id}"]`;

	// The column's empty space is below its cards; over a card the card's own handler decides.
	const onCard = (e: DragEvent) => (e.target as HTMLElement | null)?.closest('[data-card]') != null;

	async function place(id: string, p: Placement, refocus?: string) {
		notice = null;
		const r = await api(`/api/items/${id}/order`, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify(p)
		});
		const body = await r.json();
		if (!r.ok) notice = { kind: 'error', text: body.error ?? r.statusText };
		else notice = { kind: 'ok', text: `${body.status}: ${body.sequence.join(', ')}` };
		await load();
		// A reordered card is moved in the document, which drops keyboard focus: give it back,
		// to the same control when it still exists, else to the card.
		if (refocus) {
			await tick();
			const again =
				document.querySelector<HTMLElement>(refocus) ??
				document.querySelector<HTMLElement>(cardLink(id));
			again?.focus();
		}
	}
	function step(c: Card, dir: 'up' | 'down', refocus: string) {
		if (!reorderable(c, writable(), flow.lanes)) return;
		const p = stepPlacement(stories(c.status), c.id, dir);
		if (p) void place(c.id, p, refocus);
	}

	// A lane's right-click menu (S-0167): create an item starting there, move its stories a column
	// forward or back, or change its WIP limit. A card's menu offers the same under the lane's name,
	// and a move from there starts with that story.
	let laneMenu = $state<{ lane: string; x: number; y: number } | null>(null);
	let laneMove = $state<{ from: string; to: string; picked: string[] } | null>(null);
	let laneLimit = $state<string | null>(null);
	const laneStories = (lane: string) =>
		(board?.columns[lane] ?? [])
			.filter((c) => c.type === 'story')
			.map((c) => ({ id: c.id, title: c.title }));
	// What Archive All archives (S-0343): the cards the lane shows, none already archived.
	const archivable = (lane: string) => cards(lane).filter((c) => !c.archived);

	// A card's menu (S-0202): what the item's page offers, then its lane's menu. A right click opens
	// it at the pointer; the keyboard, the card's menu button, and a long press below the card.
	let menuCard = $state<{ id: string; lane: string; x: number; y: number } | null>(null);
	const press = longPress();
	function below(el: Element) {
		const box = el.getBoundingClientRect();
		return { x: box.left, y: box.bottom };
	}
	function openCardMenu(id: string, lane: string, at: { x: number; y: number }) {
		notice = null;
		laneMenu = null;
		menuCard = { id, lane, ...at };
	}

	function openMenu(e: MouseEvent, lane: string) {
		// Shift with the mouse keeps the browser's own menu, for a card's link
		if (!board?.writable || (e.shiftKey && e.button === 2)) return;
		e.preventDefault();
		// from the keyboard there is no pointer: open beside what has focus
		const keyboard = e.clientX === 0 && e.clientY === 0;
		const card = (e.target as HTMLElement | null)?.closest<HTMLElement>('[data-card]');
		if (card) {
			// a long press that already opened it is the same press's native menu
			press.cancel();
			if (press.fired) return;
			openCardMenu(
				card.dataset.card!,
				lane,
				keyboard ? below(card) : { x: e.clientX, y: e.clientY }
			);
			return;
		}
		let { clientX: x, clientY: y } = e;
		if (keyboard) {
			const box = (e.target as HTMLElement).getBoundingClientRect();
			x = box.left + 8;
			y = box.bottom;
		}
		notice = null;
		menuCard = null;
		laneMenu = { lane, x, y };
	}
	function pickLane(action: LaneAction, lane: string, card?: string) {
		if (action === 'create') {
			// the tab's project goes along, so the page it opens is in it (S-0878)
			void goto(
				// eslint-disable-next-line svelte/no-navigation-without-resolve -- the path is resolve()d; the rule does not follow the query added to it
				projectHref(resolve('/new') + `?status=${encodeURIComponent(lane)}`, projectState.current)
			);
			return;
		}
		if (action === 'limit') {
			laneLimit = lane;
			return;
		}
		if (action === 'archive') {
			void archive(archiveOrder(archivable(lane)));
			return;
		}
		const to = action === 'forward' ? forwardOf(flow, lane) : backOf(flow, lane);
		if (!to) return;
		const picked = card && cardOf(card)?.type === 'story' ? [card] : [];
		laneMove = { from: lane, to, picked };
	}

	// A write from a card's menu, as the item's page makes it: say what came of it, from flai's
	// answer where that says more than the write's name (S-0263), and read the board again, so the
	// card shows it.
	async function write<A>(
		id: string,
		what: string,
		body: object,
		done: string | ((answer: A) => string)
	) {
		notice = null;
		const r = await api(`/api/items/${id}/${what}`, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify(body)
		});
		const answer = await r.json().catch(() => ({}));
		if (r.ok) notice = { kind: 'ok', text: typeof done === 'string' ? done : done(answer) };
		else {
			const { message, rest } = refusalParts(answer, r.statusText, SHELL_ONLY);
			notice = { kind: 'error', text: message, rest };
		}
		await load();
	}
	/** An action of a refused write's that passed may have changed the cards or their agents. */
	function onActionEnded(_: Action, end: RunEnd) {
		if (end.state !== 'passed') return;
		void load();
		void loadAgents();
	}
	async function pickCard(entry: CardEntry) {
		const id = menuCard!.id;
		menuCard = null;
		const c = cardOf(id);
		if (!c) return;
		switch (entry.action) {
			case 'open':
				// the card's own link: a story waiting in review opens on its review, in the tab's project
				// (S-0878)
				void goto(
					// eslint-disable-next-line svelte/no-navigation-without-resolve -- the path is resolve()d; only ?project= is added
					projectHref(
						c.type === 'story' && kindOf(c.status) === 'waiting'
							? resolve('/review/[id]', { id })
							: resolve('/items/[id]', { id }),
						projectState.current
					)
				);
				return;
			case 'filter':
				// the epic filter beside the legend shows it (S-0869)
				if (epic === id) boardEpic.clear();
				else boardEpic.set(id);
				return;
			case 'finalize':
				return write(id, 'finalize', {}, `${id} finalized`);
			case 'block': {
				const reason = prompt('Why is it blocked?');
				if (reason) await write(id, 'block', { reason }, `${id} blocked`);
				return;
			}
			case 'unblock':
				return write(id, 'unblock', {}, `${id} unblocked`);
			case 'agent':
				await write(
					id,
					'agent',
					{ action: entry.agent },
					`${id}: agent ${entry.label === 'Retry' ? 'restarted' : 'started'}`
				);
				return loadAgents();
			case 'plan':
				// as the item's Plan says it (S-0208): the planner's process and where its output goes
				await write(
					id,
					'plan',
					{},
					(run: Partial<PlanRun>) =>
						`planner started for ${id} (pid ${run.pid})${run.log ? `; its output: ${run.log}` : ''}`
				);
				return loadAgents();
			case 'cancel': {
				const m = cancelMove(flow, c.status, c.type);
				if (m) cancelling = { id, to: m.to };
				return;
			}
			case 'archive':
				return archive([id]);
		}
	}
	async function closeCardMenu(how: MenuClose) {
		const id = menuCard?.id;
		menuCard = null;
		// Escape gives focus back to the card it was opened on
		if (how !== 'escape' || !id) return;
		await tick();
		document.querySelector<HTMLElement>(cardLink(id))?.focus();
	}

	// One move after another, each by flai's rules; one notice says what moved and what was refused.
	async function moveStories(ids: string[], to: string, reason: string) {
		const moved: string[] = [];
		const refused: string[] = [];
		const warnings: string[] = [];
		for (const id of ids) {
			const r = await api(`/api/items/${id}/move`, {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ to, reason: reason || undefined })
			});
			const body = await r.json().catch(() => ({}));
			if (!r.ok) refused.push(`${id}: ${body.error ?? r.statusText}`);
			else {
				moved.push(id);
				warnings.push(...(body.warnings ?? []));
			}
		}
		const text = [
			moved.length ? `${moved.join(', ')} → ${to}.` : '',
			refused.length ? `Refused: ${refused.join('; ')}.` : '',
			warnings.join(' ')
		]
			.filter(Boolean)
			.join(' ');
		notice = {
			kind: !moved.length ? 'error' : refused.length || warnings.length ? 'warn' : 'ok',
			text
		};
		laneMove = null;
		await load();
	}

	// One `flai archive` after another (S-0343), so a refusal stops only its item; an ID an earlier
	// answer archived, a story's task, is not asked for again. One notice says what was archived and
	// what was refused.
	async function archive(ids: string[]) {
		notice = null;
		const archived: string[] = [];
		const refused: string[] = [];
		for (const id of ids) {
			if (archived.includes(id)) continue;
			const r = await api('/api/board/archive', {
				method: 'POST',
				headers: { 'content-type': 'application/json' },
				body: JSON.stringify({ ids: [id] })
			});
			const body = await r.json().catch(() => ({}));
			if (!r.ok) refused.push(`${id}: ${body.error ?? r.statusText}`);
			else archived.push(...(body.archived ?? []));
		}
		const text = [
			archived.length ? `Archived ${archived.join(', ')}.` : '',
			refused.length ? `Refused: ${refused.join('; ')}.` : ''
		]
			.filter(Boolean)
			.join(' ');
		notice = { kind: !archived.length ? 'error' : refused.length ? 'warn' : 'ok', text };
		await load();
	}

	async function setLimit(lane: string, limit: number) {
		const r = await api('/api/board/limit', {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ column: lane, limit })
		});
		const body = await r.json().catch(() => ({}));
		if (!r.ok) notice = { kind: 'error', text: body.error ?? r.statusText };
		else
			notice = {
				kind: 'ok',
				text: limit ? `WIP limit for ${lane}: ${limit}` : `${lane} has no WIP limit`
			};
		laneLimit = null;
		await load();
	}

	function fileSaved(key: string) {
		if (!saved.includes(key)) saved = [...saved, key];
	}

	async function move(id: string, to: string, why?: string) {
		notice = null;
		saved = [];
		let reason = why;
		const card = cardOf(id);
		// flai refuses the move without a reason where the workflow's transition says so (S-0753)
		if (!reason && card && needsReason(flow, card.status, to, card.type)) {
			reason = prompt(`Reason for moving ${id} to ${to}:`) ?? undefined;
			if (!reason) return;
		}
		const r = await api(`/api/items/${id}/move`, {
			method: 'POST',
			headers: { 'content-type': 'application/json' },
			body: JSON.stringify({ to, reason })
		});
		const body = await r.json();
		// A rebase that stopped sent the story back to its agent (ADR-0248): a notice, not an error.
		if (!r.ok && body.sent_back === true)
			notice = {
				kind: 'warn',
				text: `${id} was sent back to in-progress. ${body.reason ?? body.error ?? r.statusText}`,
				story: id
			};
		else if (!r.ok)
			notice = {
				kind: 'error',
				text: body.error ?? r.statusText,
				story: id.startsWith('S-') ? id : undefined,
				findings: findingsOf(body),
				refusal: refusalOf(body, r.statusText)
			};
		else if (body.warnings?.length)
			notice = { kind: 'warn', text: `${id} → ${to}. ${body.warnings.join(' ')}` };
		else if (body.tags?.length)
			notice = { kind: 'ok', text: `${id} accepted: released ${body.tags.join(', ')}` };
		else if (body.cancelled?.length)
			notice = {
				kind: 'ok',
				text: `${id} → ${to}, and ${body.cancelled.length} under it: ${body.cancelled.map((c: { id: string }) => c.id).join(', ')}`
			};
		else notice = { kind: 'ok', text: `${id} → ${to}` };
		await load();
	}
</script>

<svelte:head><title>Board · flaiover</title></svelte:head>

{#if accepting}
	<AcceptConfirm
		id={accepting.id}
		oncancel={() => (accepting = null)}
		onconfirm={async () => {
			const { id, to } = accepting!;
			await move(id, to);
			accepting = null;
		}}
	/>
{/if}

{#if laneMenu}
	<LaneMenu
		{flow}
		lane={laneMenu.lane}
		count={archivable(laneMenu.lane).length}
		x={laneMenu.x}
		y={laneMenu.y}
		onpick={(action) => {
			const { lane } = laneMenu!;
			laneMenu = null;
			pickLane(action, lane);
		}}
		onclose={() => (laneMenu = null)}
	/>
{/if}

{#if menuCard}
	{@const card = cardOf(menuCard.id)}
	{#if card}
		<CardMenu
			{flow}
			{card}
			lane={menuCard.lane}
			laneCount={archivable(menuCard.lane).length}
			writable={board?.writable === true}
			activity={activity[card.id]}
			agentEnabled={hostAgent?.enabled === true}
			planEnabled={hostAgent?.plan_enabled === true}
			{epic}
			x={menuCard.x}
			y={menuCard.y}
			oncard={pickCard}
			onlane={(action) => {
				const { id, lane } = menuCard!;
				menuCard = null;
				pickLane(action, lane, id);
			}}
			onclose={closeCardMenu}
		/>
	{/if}
{/if}

{#if laneMove}
	<LaneMoveDialog
		from={laneMove.from}
		to={laneMove.to}
		stories={laneStories(laneMove.from)}
		picked={laneMove.picked}
		reasonRequired={needsReason(flow, laneMove.from, laneMove.to)}
		oncancel={() => (laneMove = null)}
		onconfirm={(ids, reason) => moveStories(ids, laneMove!.to, reason)}
	/>
{/if}

{#if laneLimit && board}
	<WipLimitDialog
		lane={laneLimit}
		limit={board.wip_limits[laneLimit]}
		count={count(laneLimit)}
		oncancel={() => (laneLimit = null)}
		onconfirm={(n) => setLimit(laneLimit!, n)}
	/>
{/if}

{#if cancelling}
	<CancelConfirm
		id={cancelling.id}
		{flow}
		oncancel={() => (cancelling = null)}
		onconfirm={async (reason) => {
			const { id, to } = cancelling!;
			await move(id, to, reason);
			cancelling = null;
		}}
	/>
{/if}

<div class="mb-3 flex flex-wrap items-center gap-4">
	<h1 class="text-2xl font-semibold">Board</h1>
	{#if board?.writable}
		<!-- Creating is a write through flai (S-0059): no flai, no action. -->
		<a
			class="rounded border border-line-strong bg-surface px-2 py-1 text-sm hover:bg-raised"
			href={resolve('/new')}
			data-testid="new-item-link">+ new</a
		>
	{/if}
	{#if board && !board.writable}
		<span class="rounded bg-warn-soft px-2 py-1 text-xs text-warn"
			>read-only: flai is not available to the dashboard</span
		>
	{/if}
	{#if board?.order.length}
		<span class="text-xs text-muted" data-testid="pull-order"
			>pull order: {#each board.order as id, i (id)}{i ? ', ' : ''}<IdLink {id} />{/each}</span
		>
	{/if}
</div>
<MainCheckoutNotice status={checkout} />
<BoardControls>
	<!-- the notice keeps its own bottom margin elsewhere; in the pane the column's gap spaces it -->
	<div class="flex flex-col gap-2 [&>[data-testid=host-agent]]:mb-0">
		<div class="flex flex-wrap items-start gap-x-4 gap-y-2">
			<BoardLegend roles={roleLegend} />
			<div class="flex min-w-0 flex-col gap-2">
				<EpicFilter options={epics} />
				<CardSearch />
			</div>
		</div>
		<HostAgentNotice status={hostAgent} />
	</div>
</BoardControls>
{#if notice?.story && notice.findings?.length}
	<div class="mb-3">
		<AcceptFindings
			id={notice.story}
			findings={notice.findings}
			{saved}
			onsaved={fileSaved}
			refusal={notice.refusal}
			onEnded={() => load()}
		/>
	</div>
{:else if notice}
	<DismissibleNotice
		class="mb-3 rounded border p-2 text-sm {notice.kind === 'error'
			? 'border-danger bg-danger-soft text-danger'
			: notice.kind === 'warn'
				? 'border-warn bg-warn-soft text-warn'
				: 'border-good bg-good-soft text-good'}"
		role={notice.kind === 'error' ? 'alert' : 'status'}
		testid="board-notice"
		text={notice.text}
		links={{ story: notice.story }}
		ondismiss={() => (notice = null)}
	/>
	{#if notice.rest}
		<div class="mb-3"><Refusal refusal={notice.rest} onEnded={onActionEnded} /></div>
	{/if}
{/if}
{#if board}
	<!-- The lanes (S-0462): from sm one row as wide as the main area, each lane at least min-w-56,
	     never wrapping; when they do not fit, the row scrolls sideways inside the board, never the
	     page, and each lane scrolls its own cards under its sticky heading. Below sm they stack, and
	     each collapses to its heading, a button that opens or closes its cards. -->
	<div class="flex flex-col gap-3 sm:flex-row sm:overflow-x-auto sm:pb-2" data-testid="lanes">
		{#each board.lanes as lane (lane.name)}
			{@const state = lane.name}
			{@const counts = laneCounts(held(state))}
			{@const runs = laneRuns(lane)}
			{@const open = laneCollapse.isOpen(state)}
			<section
				class="rounded border bg-surface px-2 pt-2 sm:max-h-dvh sm:min-h-40 sm:min-w-56 sm:flex-1 sm:overflow-y-auto {over ===
				state
					? 'border-accent'
					: 'border-line '}"
				role="group"
				aria-label={laneTitle(lane)}
				data-lane={state}
				oncontextmenu={(e) => openMenu(e, state)}
				ondragover={(e) => {
					if (!board?.writable || !dragging) return;
					const from = cardOf(dragging);
					if (!from) return;
					if (from.status !== state) {
						// another lane takes the card only by a move a person may make (S-0753)
						if (!operatorMove(flow, from.status, state, from.type)) return;
						e.preventDefault();
						over = state;
						marker = null;
					} else if (
						!onCard(e) &&
						reorderable(from, true, flow.lanes) &&
						endPlacement(stories(state), from.id)
					) {
						// its own column, below the last card: a drop here sends it to the end
						e.preventDefault();
						marker = { end: state };
					}
					// Otherwise its own column with nowhere to go, or a lane no move takes it to: not a
					// drop target, so the pointer says no and nothing looks as if it worked.
				}}
				ondragleave={() => {
					over = null;
					marker = null;
				}}
				ondrop={(e) => {
					e.preventDefault();
					const id = dragging;
					dragging = null;
					over = null;
					marker = null;
					const from = id ? cardOf(id) : undefined;
					if (!id || !from) return;
					if (from.status !== state) return request(id, state);
					const p =
						!onCard(e) && reorderable(from, writable(), flow.lanes)
							? endPlacement(stories(state), id)
							: null;
					if (p) void place(id, p);
				}}
			>
				<!-- The heading stays in view while the lane's cards scroll (S-0462). Below sm it is the
				     lane's toggle; from sm every lane shows its cards, so only its chevron is hidden. -->
				<h2 class="sticky top-0 z-20 bg-surface pb-2 text-sm font-medium">
					<button
						type="button"
						class="flex w-full cursor-pointer flex-col text-left sm:cursor-default"
						aria-expanded={open || wide}
						aria-controls="lane-cards-{state}"
						data-testid="lane-toggle"
						onclick={() => wide || laneCollapse.toggle(state)}
					>
						<span class="flex items-baseline justify-between gap-2">
							<span class="flex items-center gap-1">
								<ChevronRightIcon
									class="size-4 shrink-0 text-muted sm:hidden {open ? 'rotate-90' : ''}"
									aria-hidden="true"
								/>
								{laneTitle(lane)}
							</span>
							{#if board.wip_limits[state]}
								<span
									class="text-xs {count(state) > board.wip_limits[state]
										? 'text-danger'
										: 'text-muted'}">{count(state)}/{board.wip_limits[state]}</span
								>
							{/if}
						</span>
						<span
							class="text-xs font-normal text-muted"
							data-testid="lane-counts"
							title={longCounts(counts)}
							aria-label={longCounts(counts)}
						>
							{shortCounts(counts)}
						</span>
						{#if runs}
							<!-- what entering the state runs, from its runs: (S-0814) -->
							<span
								class="text-xs font-normal text-muted"
								data-testid="lane-runs"
								title={runs.long}
								aria-label={runs.long}
							>
								{runs.short}
							</span>
						{/if}
					</button>
				</h2>
				{#if lane.kind === 'waiting'}
					<MergeQueue
						{queue}
						enabled={queueEnabled}
						writable={board.writable}
						onchanged={() => void loadQueue()}
					/>
				{/if}
				{#if lane.kind === 'accepted'}
					<PublishBanner
						plans={publishPlans}
						enabled={publishEnabled}
						remote={publishRemote}
						unplanned={publishUnplanned}
						onpublished={() => {
							void loadPublish();
							load();
						}}
					/>
				{/if}
				<!-- A closed lane hides its cards below sm only (S-0462); they stay in the document, and
				     the lane, its heading, still takes a dropped card. -->
				<div id="lane-cards-{state}" class={open ? undefined : 'hidden sm:block'}>
					{#each cards(state) as c (c.id)}
						<!-- The wrapper is the drop target for reordering and holds the controls beside the
						     card's link. A drop on a card of another column falls through to the column. -->
						<!-- On touch a long press opens the card's menu (S-0202); the browser's own callout
						     would cover it. -->
						<div
							class="group relative {board.writable ? '[-webkit-touch-callout:none]' : ''}"
							role="presentation"
							data-card={c.id}
							onpointerdown={(e) => {
								if (!board?.writable) return;
								const card = e.currentTarget;
								press.down(e, () => openCardMenu(c.id, state, below(card)));
							}}
							onpointermove={(e) => press.move(e)}
							onpointerup={() => press.up()}
							onpointercancel={() => press.up()}
							onclickcapture={(e) => press.click(e)}
							ondragover={(e) => {
								const from = dragging ? cardOf(dragging) : undefined;
								if (!canReorderOnto(from, c, writable(), flow.lanes)) {
									// not a place to reorder to: no marker left over from the last card
									marker = null;
									return;
								}
								e.preventDefault();
								e.stopPropagation();
								const box = e.currentTarget.getBoundingClientRect();
								const half = e.clientY < box.top + box.height / 2 ? 'above' : 'below';
								marker = dropPlacement(stories(state), from!.id, c.id, half)
									? { id: c.id, half }
									: null;
							}}
							ondrop={(e) => {
								const from = dragging ? cardOf(dragging) : undefined;
								if (!canReorderOnto(from, c, writable(), flow.lanes)) return;
								e.preventDefault();
								e.stopPropagation();
								const half = marker && 'id' in marker && marker.id === c.id ? marker.half : null;
								const p = half ? dropPlacement(stories(state), from!.id, c.id, half) : null;
								dragging = null;
								over = null;
								marker = null;
								if (p) void place(from!.id, p);
							}}
						>
							{#if marker && 'id' in marker && marker.id === c.id}
								<div
									class="pointer-events-none absolute inset-x-0 h-0.5 rounded bg-accent {marker.half ===
									'above'
										? '-top-[5px]'
										: '-bottom-[5px]'}"
									data-testid="drop-marker"
								></div>
							{/if}
							<BoardCard
								card={c}
								{flow}
								draggable={board.writable}
								dragging={dragging === c.id}
								waiting={lane.kind === 'accepted' && waitingIds.has(c.id)}
								activity={activity[c.id]}
								roles={roleRuns[c.id]}
								queue={marks[c.id]}
								ondragstart={() => {
									dragging = c.id;
									// the last action's notice must not read as this drag's result
									notice = null;
								}}
								ondragend={() => {
									dragging = null;
									marker = null;
								}}
								onkeydown={(e) => {
									const dir = keyStep(e);
									if (!dir || !reorderable(c, writable(), flow.lanes)) return;
									e.preventDefault();
									step(c, dir, cardLink(c.id));
								}}
							/>
							{#if reorderable(c, board.writable, flow.lanes) && !dragging}
								<CardReorder
									id={c.id}
									up={stepPlacement(stories(state), c.id, 'up')}
									down={stepPlacement(stories(state), c.id, 'down')}
									onplace={(p, dir) =>
										place(c.id, p, `button[data-step="${dir}"][data-for="${c.id}"]`)}
								/>
							{/if}
							{#if board.writable && !dragging}
								<!-- The card's menu from the keyboard (S-0202): beside the link, never in it, at the
								     top right, clear of the reorder controls. -->
								<button
									type="button"
									class="absolute top-1.5 right-1.5 z-10 rounded border border-line-strong bg-surface px-1.5 text-xs leading-4 text-ink hover:bg-raised {menuCard?.id ===
									c.id
										? 'block'
										: 'hidden group-focus-within:block group-hover:block'}"
									aria-label="Actions for {c.id}"
									aria-haspopup="menu"
									aria-expanded={menuCard?.id === c.id}
									title="Actions"
									data-testid="card-menu-button"
									data-for={c.id}
									onclick={(e) => openCardMenu(c.id, state, below(e.currentTarget.parentElement!))}
									>⋯</button
								>
							{/if}
						</div>
					{/each}
					{#if marker && 'end' in marker && marker.end === state}
						<div
							class="pointer-events-none h-0.5 rounded bg-accent"
							data-testid="drop-marker"
						></div>
					{/if}
				</div>
			</section>
		{/each}
	</div>
{:else}
	<p class="text-sm text-muted">Loading…</p>
{/if}
