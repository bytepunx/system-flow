// The dashboard's end of the channel to flai on the host (ADR-0029). flai
// opens a WebSocket to /agent and the two speak JSON-RPC 2.0; the dashboard
// never connects to the host. The agent credential is never sent: each side
// proves it holds it over two nonces. Until the second proof arrives nothing
// is served, and afterwards everything the dashboard can ask for is a method
// flai chose to offer.
//
// One dashboard serves every project the host flai serves (S-0080): every
// project's flai proves itself with the same shared credential, so the proof
// is done once, at the registry, before either side knows which project a
// connection is for. Only once hello names a project does a connection join
// (or replace) that project's own AgentHub: "one connection per credential"
// becomes "one connection per project", which is what a dashboard with more
// than one project connected needs.
import { AsyncLocalStorage } from 'node:async_hooks';
import { createHmac, randomBytes, timingSafeEqual } from 'node:crypto';
import { EventEmitter } from 'node:events';
import { readFileSync } from 'node:fs';
import type { IncomingMessage } from 'node:http';
import type { Duplex } from 'node:stream';
import { WebSocketServer, type WebSocket } from 'ws';
import { log } from './log';
import { commit, version } from './metrics';
import {
	admitsPeerStamp,
	allowsUnsigned,
	checkReleaseStamp,
	helloStamp,
	PEER_COMPONENT,
	RELEASE_PUBLIC_KEY,
	unsignedSides,
	verifyPeerStamp,
	type HelloStamp,
	type PeerStampCheck,
	type UnsignedSide
} from './release';
import type { PlanRun } from '$lib/activity';
import { needWords, type FlaiNeed } from '$lib/flaineed';
import type { BudgetHold } from '$lib/hostflai.svelte';
import type { RoleState } from '$lib/roles';
import type { AnalyzerRun, OrchestratorRun } from '$lib/strategic';

export const AGENT_PATH = '/agent';
/** Protocol 2 carries each side's release stamp in hello (S-0237). */
export const PROTOCOL = 2;
/** A flai from before the release stamp: its hello is read far enough to refuse it as unsigned. */
const UNSTAMPED_PROTOCOL = 1;
/** What an 'agent' event names in place of a story when the project's orchestrator started or ended. */
export const ORCHESTRATOR = 'orchestrator';
/** What an 'agent' event names in place of a story when the project's analyzer started or ended. */
export const ANALYZER = 'analyzer';
/** What an 'agent' event names in place of a story when the project's curator started or ended. */
export const CURATOR = 'curator';
/**
 * What an 'agent' event names in place of a story when the project's delegate started or ended
 * (S-1141): flai serve sends it with its name, as a run of a role the project defines.
 */
export const DELEGATE = 'delegate';
/** What an 'agent' event names in place of a story when a turn of the operator's assistant started or ended. */
export const ASSISTANT = 'assistant';
/** Where a flai command's output was capped (flai.ts maxBuffer). */
export const MAX_MESSAGE = 16 * 1024 * 1024;

export class AgentError extends Error {
	constructor(
		public status: number,
		message: string,
		public code?: number,
		/** What flai sent with the error: a conflict's current version, a refusal's findings. */
		public data?: Record<string, unknown>
	) {
		super(message);
	}
}

/**
 * Every method this dashboard asks of flai, with the flai release that brings it, or an empty string
 * for one whose release was not kept, as for each offered before 1.122.0. The image carries no flai
 * of its own (S-0075), so the flai on the host can be older than the dashboard: it says what it
 * offers when it connects, and what is missing here is told to the designer at once, not discovered
 * a page at a time.
 *
 * To add a method, give it a line of its own in name order, with the release that brings it, and
 * touch no other line, so that two stories that each add one rebase without a conflict (ADR-0422).
 * A comment is about the method below it and any other it names. Prettier leaves the table alone, or
 * it would take the comma off the last line, which a method added after it would then change.
 */
// prettier-ignore
export const METHODS: Readonly<Record<string, string>> = {
	'accept.preview': '',
	// S-0788: the operator's Rebase and resolve, sending a review story back to its agent
	// (ADR-0302)
	'accept.resolve': '',
	'accept.run': '',
	'activity.document': '',
	'activity.get': '',
	'adr.accept': '',
	'adr.new': '',
	'adr.template': '',
	'adrs.list': '',
	// S-0140: an agent to commit what a story in review left uncommitted, gated by the agent host
	// action
	'agent.commit': '',
	// S-0116: a new agent for a story whose agent dropped or failed, gated by the agent host action
	'agent.restart': '',
	// S-0115: a ready story's agent now, gated by the agent host action
	'agent.start': '',
	'agent.status': '',
	// S-0170: the story's agent stopped, with what it started, gated by the agent host action
	'agent.stop': '',
	// S-0142: what a story's agent said and did, read from its log; read-only like agent.status
	'agent.stream': '',
	// S-0223: the analyzer for the project, with a focus or none, gated by the analyze host action
	'analyze.run': '',
	// S-0954: assistant.*: the operator's assistant's conversations, listed and read under no host
	// action, and sent to, marked read, and deleted behind the assistant host action (ADR-0374)
	'assistant.delete': '1.122.0',
	'assistant.get': '1.122.0',
	'assistant.list': '1.122.0',
	'assistant.read': '1.122.0',
	'assistant.send': '1.122.0',
	'board.archive': '',
	'board.get': '',
	'board.limit': '',
	// S-1039: the dashboard's Clear the hold, gated by the settings host action on every project
	'budget.clear': '1.136.3',
	'checks.cancel': '',
	'checks.run': '',
	'checks.status': '',
	'checks.tail': '',
	// S-0438: components.*: a sub-project's component dev server, started and stopped behind the
	// components host action
	'components.list': '',
	'components.start': '',
	'components.status': '',
	'components.stop': '',
	// S-0431: the curator for the project, with a since or none, gated by the curate host action
	// (ADR-0196)
	'curate.run': '',
	'dashboard.check': '',
	'dashboard.restart': '',
	'dashboard.status': '',
	'dashboard.stop': '',
	'dashboard.upgrade': '',
	// S-0298: the published releases of flai (host.versions) and of the dashboard
	// (dashboard.versions), reads
	'dashboard.versions': '',
	'design.get': '',
	// S-1045: the design system started as flai design init starts it, committed on the main
	// branch, under no host action
	'design.init': '1.136.3',
	// S-0384: the open stories whose branches change the design system
	'design.proposals': '',
	'doc.get': '',
	'doc.lint': '',
	'doc.save': '',
	'doc.show': '',
	'docs.tree': '',
	// S-0436: a text file that is not markdown, such as the design token file, read, and saved
	// (file.save) (ADR-0147)
	'file.get': '',
	'file.save': '',
	// S-1096: a story's branch deleted from origin, behind the forge host action
	'forge.branch_delete': '1.136.46',
	// S-1042: a story's branch pushed to the forge, under the forge host action
	'forge.push': '1.136.3',
	// S-0394: a story's pull request, its checks and reviews, as flai serve last read them
	// (ADR-0167)
	'forge.status': '',
	// S-0984: the project's formulas with their inputs, steps, and findings, and a formula's
	// instance made with its inputs (formula.run), both under no host action (I-0494)
	'formula.list': '',
	'formula.run': '',
	// S-0106: flai host, reached through flai serve: host.autostart, host.check, host.process,
	// host.status, host.upgrade
	'host.autostart': '',
	'host.check': '',
	'host.process': '',
	// S-0983: what flai host prune would remove, a read (host.prune_list), and its removal behind
	// the host host action (host.prune) (ADR-0393 §6)
	'host.prune': '',
	'host.prune_list': '',
	'host.status': '',
	'host.upgrade': '',
	'host.versions': '',
	// S-0757: the project's agent images and flai serve's image jobs (images.get), a job's log
	// (images.log), and a new job behind the agent host action (images.ensure)
	'images.ensure': '',
	'images.get': '',
	'images.log': '',
	'inbox.designer': '',
	// S-0275: an issue filed (issue.new), bumped, or closed (issue.close) against a story,
	// committed in the main checkout
	'issue.bump': '',
	'issue.close': '',
	// S-0198: the open issues, and a story made from one (issue.story), offered at acceptance
	'issue.list': '',
	'issue.new': '',
	'issue.story': '',
	'item.block': '',
	'item.criteria': '',
	'item.edit': '',
	'item.finalize': '',
	'item.get': '',
	'item.move': '',
	'item.move.preview': '',
	'item.new': '',
	'item.order': '',
	'item.show': '',
	'item.template': '',
	'item.unblock': '',
	'items.count': '',
	'items.list': '',
	// S-0971: the items the text typed in the board's search box matches
	'items.match': '',
	// S-0663: the checks run against a story's namespace, behind the kluster host action
	'kluster.checks': '',
	// S-0581: the namespaces deployed to the kluster (kluster.deployments), and deploy, teardown,
	// and promote (kluster.deploy, kluster.teardown, kluster.promote)
	'kluster.deploy': '',
	'kluster.deployments': '',
	// S-0580: the project's kluster, its status (kluster.status), and up and down (kluster.up,
	// kluster.down) behind the kluster host action
	'kluster.down': '',
	// S-0586: the cluster's nodes and pods (kluster.workloads), and port-forwards behind the
	// kluster host action (kluster.forward.*)
	'kluster.forward.start': '',
	'kluster.forward.stop': '',
	// S-0595: a step's log read from an offset, the Deployments page's live feed (ADR-0263)
	'kluster.log': '',
	'kluster.promote': '',
	'kluster.status': '',
	'kluster.teardown': '',
	'kluster.up': '',
	'kluster.workloads': '',
	// S-1140: the decision ledger with each line's card, read under no host action (ADR-0433)
	'ledger.get': '1.144.0',
	// S-0785: a log flai wrote for the project, read from an offset, the log viewer's feed
	'log.read': '',
	// S-1096: the project's origin added, behind the push host action
	'main.remote': '1.136.46',
	// S-1096: a stash main.stash made, restored into the main checkout, under no host action
	'main.restore': '1.136.46',
	// S-1046: the main checkout's changes a dirty-main hold names, set aside in a named stash,
	// under no host action
	'main.stash': '1.136.3',
	// S-1096: how git stands in the main checkout, read under no host action
	'main.status': '1.136.46',
	// S-1096: a main checkout left on another branch, back on main, under no host action
	'main.switch': '1.136.46',
	// S-1096: the remote's commits and release tags taken into main, behind the push host action
	'main.update': '1.136.46',
	// S-1027: merge.*: a story's rebase merge and a file's lines and blocks read under no host
	// action, and a block restored, approved, or talked about behind the rebase-merge host action
	// (ADR-0400 §8)
	'merge.block': '1.136.0',
	'merge.file': '1.136.0',
	'merge.status': '1.136.0',
	'messages.get': '',
	'messages.list': '',
	// S-0228: the orchestrator held stopped (orchestrate.stop), and let start again
	// (orchestrate.start), gated by the orchestrate host action
	'orchestrate.start': '',
	'orchestrate.stop': '',
	// S-0217: the orchestrator's arithmetic, read-only: order.by, promote.candidates,
	// release.evaluate
	'order.by': '',
	// S-0872: the paths a story's touches box offers as the user types
	'paths.complete': '',
	// S-0208: the planner for an epic or a story, gated by the plan host action
	'plan.run': '',
	// S-1140: a standing preference struck, under no host action (ADR-0433)
	'preference.strike': '1.144.0',
	'project.info': '',
	'promote.candidates': '',
	'publish.preview': '',
	'publish.run': '',
	// S-0399: queue.*: a story enqueued in the merge queue and taken out, and the queue held and
	// resumed, gated by the merge-queue host action (ADR-0173)
	'queue.add': '',
	'queue.hold': '',
	'queue.remove': '',
	'release.evaluate': '',
	// S-0804: a story's last close-out or rebase and resolve job, with its steps and log
	'resolve.status': '',
	// S-0417: a role the project defines, on an item its file takes or on none, gated by the host
	// action its file names
	'role.run': '',
	// S-1031: a write's run record by its request_id, which an action follows when its method has
	// no status of its own (ADR-0402)
	'run.status': '1.136.0',
	'search.query': '',
	// S-0105: the host's settings, gated by the settings host action: each settings.* that no other
	// comment here is about
	'settings.action': '',
	'settings.agent': '',
	'settings.check': '',
	// S-1040: the host-wide checks list moved into projects' own checks (settings.checks_move), or
	// removed (settings.checks_clear), under the settings action enabled for every project
	'settings.checks_clear': '1.136.3',
	'settings.checks_move': '1.136.3',
	'settings.checks_timeout': '',
	// S-0489: the hosts the dashboard accepts, under the settings action enabled for every project
	'settings.dashboard_hosts': '',
	'settings.dashboard_token': '',
	'settings.default_agent': '',
	'settings.get': '',
	'settings.harness': '',
	// S-0946: a harness of the project probed, a read under no host action that spends no model
	// call
	'settings.harness_test': '',
	'settings.import': '',
	// S-0229: the strategic agents' settings in the manifest, under the settings action
	'settings.manifest': '',
	'settings.mcp_token': '',
	// S-1041: the host's reminder channel, under the settings action enabled for every project
	'settings.notify': '',
	'settings.serve': '',
	// S-0295: the shared paths, changed under the settings action and checked by anyone
	// (settings.shared_check)
	'settings.shared': '',
	'settings.shared_check': '',
	// S-0491: a sub-project added, changed, or removed in the manifest, under the settings action
	'settings.subproject': '',
	'settings.unserve': '',
	'stats.get': '',
	'story.start': '',
	'stream.answer': '',
	'stream.diff': '',
	'stream.log': '',
	// S-1043: the operator opens a story's missing narrative and worktree, as flai stream open does
	'stream.open': '',
	'stream.state': '',
	'task.done': '',
	// S-0273: flai test in a story's worktree, behind the checks host action; since S-0985 a manual
	// tier by name too, behind the manual-tests host action (ADR-0391)
	'test.run': '',
	// S-0985: the manual tiers with their schedules, next times, and last runs, a read (ADR-0391)
	'tests.manual': '1.127.11',
	'thread.confirm': '',
	'thread.new': '',
	// S-1140: a decision of the delegate's reversed with the operator's answer, under no host action
	// (ADR-0433)
	'thread.overrule': '1.144.0',
	'thread.reply': '',
	'thread.resolve': '',
	'threads.list': '',
	// S-1019: upgrade.* but upgrade.block: the template upgrade session, its state and a file's
	// lines and blocks read under no host action, and started, approved, finished, and abandoned
	// behind the template-upgrade host action (ADR-0398)
	'upgrade.abandon': '1.134.0',
	'upgrade.approve': '1.134.0',
	// S-1021: a block restored, approved as it is, or talked about on its conversation, behind the
	// template-upgrade host action (ADR-0398 §5, §6)
	'upgrade.block': '1.135.0',
	'upgrade.file': '1.134.0',
	'upgrade.finish': '1.134.0',
	'upgrade.start': '1.134.0',
	'upgrade.status': '1.134.0',
	// S-1044: every story's agent usage measured from flai serve's logs and written, gated by the
	// agent host action
	'usage.measure': '1.136.3',
	// S-0958: the stories whose usage names a sub-agent type, for the Explorer and Verifier pages
	// (ADR-0370)
	'usage.subagents': '',
	// S-0270: flai verify for a story, run behind the checks host action, and its last result
	// (verify.status)
	'verify.run': '',
	'verify.status': '',
};

/** Every method this dashboard asks of flai, in name order. */
export const REQUIRED_METHODS = Object.keys(METHODS);

/** Orders two releases by their numbers, the older first, so that 1.136.9 is before 1.136.10. */
function byRelease(a: string, b: string): number {
	return a.localeCompare(b, 'en', { numeric: true });
}

/**
 * The release that brings every one of missing: the newest that table gives any of them, since every
 * release offers what the ones before it did (S-0954); none when it gives none of them one.
 */
export function releaseBringing(
	missing: readonly string[],
	table: Readonly<Record<string, string>> = METHODS
): string | undefined {
	return missing
		.map((m) => table[m])
		.filter(Boolean)
		.sort(byRelease)
		.at(-1);
}

/**
 * What a connected flai that lacks some of REQUIRED_METHODS cannot do yet, as data (S-1038): show
 * this project, for want of the first method it lacks, with the release that brings them all when
 * METHODS gives one and the flai's version when it gave one.
 */
export function tooOldNeed(flai: string | undefined, missing: readonly string[]): FlaiNeed {
	const need: FlaiNeed = { what: 'show this project' };
	if (missing[0]) need.method = missing[0];
	const release = releaseBringing(missing);
	if (release) need.release = release;
	if (flai) need.flai = flai;
	return need;
}

/**
 * What the operator is told of a connected flai that lacks some of REQUIRED_METHODS: tooOldNeed in
 * words, with how many of the methods it lacks and the first three.
 */
export function tooOld(flai: string | undefined, missing: readonly string[]): string {
	const some = `${missing.slice(0, 3).join(', ')}${missing.length > 3 ? ', …' : ''}`;
	return needWords(
		tooOldNeed(flai, missing),
		`it lacks ${missing.length} of the methods this dashboard asks for: ${some}`
	);
}

/** The steps of an assistant turn flai serve tells the dashboard of (ADR-0374 §3). */
export const ASSISTANT_STEPS = ['started', 'text', 'ended'] as const;
export type AssistantStep = (typeof ASSISTANT_STEPS)[number];

/** The steps of a template upgrade session flai serve tells the dashboard of (ADR-0398). */
export const UPGRADE_STEPS = [
	'started',
	'file',
	'status',
	'block',
	'said',
	'finished',
	'abandoned'
] as const;
export type UpgradeStep = (typeof UPGRADE_STEPS)[number];

/** The states of a write's run record flai serve tells the dashboard of (ADR-0402 § 5). */
export const RUN_STATES = ['running', 'ended'] as const;
export type RunState = (typeof RUN_STATES)[number];

/**
 * What flai serve says of a change to a project's template upgrade session (ADR-0398), with the
 * session's template version in to, or to a story's rebase merge (S-1028, ADR-0400), with the story
 * in story and no to: the step, with the file's path for file, status, block, and said, its new status
 * for status, the block's number for block and said, and its decision for block; said is a message
 * added to the block's conversation.
 */
export interface UpgradeNotice {
	to?: string;
	story?: string;
	step: UpgradeStep;
	path?: string;
	block?: number;
	status?: string;
	decision?: string;
}

/**
 * The notice an 'upgrade' notification's params carry, or null when they cannot be read as one: one
 * that names neither a template version nor a story, or a field of the wrong type, is none.
 */
export function upgradeNotice(params: unknown): UpgradeNotice | null {
	const p = params as Record<string, unknown> | undefined;
	const step = UPGRADE_STEPS.find((s) => s === p?.step);
	if (!p || !step || (!p.to && !p.story)) return null;
	const n: UpgradeNotice = { step };
	for (const k of ['to', 'story', 'path', 'status', 'decision'] as const) {
		const v = p[k];
		if (v === undefined) continue;
		if (typeof v !== 'string') return null;
		n[k] = v;
	}
	if (p.block !== undefined) {
		if (typeof p.block !== 'number') return null;
		n.block = p.block;
	}
	return n;
}

/**
 * agent.status's answer as the strategic agents' pages read it (S-0228): each item's newest planner
 * run, and the project's newest orchestrator run, with whether the operator holds it stopped, and
 * newest analyzer run, each with the runs before it, newest first (flai keeps twenty); and every
 * role the project runs by its name, the built-in ones included (S-0420), absent from an older flai.
 */
export type StrategicStatus = {
	enabled: boolean;
	state?: {
		roles?: Record<string, RoleState> | null;
		plans?: Record<string, PlanRun>;
		orchestrator?: OrchestratorRun | null;
		analyzer?: AnalyzerRun | null;
		past_orchestrators?: OrchestratorRun[] | null;
		past_analyzers?: AnalyzerRun[] | null;
	};
};

/**
 * The providers flai serve holds every agent start on (S-0534, ADR-0209 §5), from agent.status's
 * state.budget: the host's own, the same for every project. None when it holds none, and none when
 * flai does not answer, since the budget only adds to a page that project.info already decides.
 */
export async function heldBudget(
	hub: Pick<AgentHub, 'ask'>,
	timeoutMs: number
): Promise<BudgetHold[] | undefined> {
	try {
		const status = await hub.ask<{ state?: { budget?: BudgetHold[] | null } }>(
			'agent.status',
			{},
			timeoutMs
		);
		return status.state?.budget?.length ? status.state.budget : undefined;
	} catch {
		return undefined;
	}
}

/** Why the dashboard last closed a flai for a project with CLOSE_UNSIGNED (S-0237), kept after it went. */
export type Refusal = {
	/** When, as an ISO timestamp. */
	at: string;
	/** `missing stamp`, `invalid signature`, or `wrong component <name>`. */
	reason: string;
	/** The version that flai named: its stamp's, when the statement names flai, else its hello's. */
	flai: string;
};

export type AgentStatus = {
	/** false when the dashboard was given no agent credential (an older flai started it). */
	configured: boolean;
	connected: boolean;
	since?: string;
	flai?: string;
	/** Whether the connected flai's release stamp verified (S-0237). */
	signed?: boolean;
	/** Which sides of the connection have no stamp (S-0239): flai when FLAIOVER_ALLOW_UNSIGNED let it
	 * through, this dashboard whenever its build has none; absent for a signed pair and while no flai
	 * is connected. */
	unsigned?: UnsignedSide[];
	/** The last flai refused for this project as unsigned, until a signed one is adopted. */
	refused?: Refusal;
	/** The project the connected flai serves. Not called project: respond() stamps that on every body. */
	serves?: { key: string; name: string };
	/** Methods this dashboard needs and the connected flai does not offer: it is older than the dashboard. */
	missing?: string[];
	/** A repository offered for import, not a project yet (S-0098): it answers only import.preview and
	 * import.run. */
	candidate?: boolean;
};

/** One project as the registry knows it, for a project list or switcher. */
export type ConnectedProject = {
	key: string;
	name: string;
	connected: boolean;
	since?: string;
	/** Offered for import, not a project yet (S-0098). */
	candidate?: boolean;
	/** Whether the connected flai's release stamp verified; set only while connected (S-0237). */
	signed?: boolean;
	/** Which sides have no stamp, as release.ts unsignedSides says; set only while connected, and
	 * only when any is (S-0239). */
	unsigned?: UnsignedSide[];
	/** The last flai refused for this project as unsigned, until a signed one is adopted. */
	refused?: Refusal;
};

type Pending = {
	resolve: (v: unknown) => void;
	reject: (e: Error) => void;
	timer: ReturnType<typeof setTimeout>;
	onProgress?: (value: unknown) => void;
};
type Message = {
	jsonrpc?: string;
	id?: number | string | null;
	method?: string;
	params?: unknown;
	result?: unknown;
	error?: { code: number; message: string; data?: Record<string, unknown> };
};
/** What a flai's hello says of itself, beyond its protocol and nonce. */
type Hello = {
	flai?: string;
	project?: { key?: string; name?: string };
	methods?: unknown;
	kind?: unknown;
	/** Its release stamp (S-0237); absent from a flai without one, or older than protocol 2. */
	release?: unknown;
};
type ConnInfo = {
	since: string;
	flai: string;
	project: { key: string; name: string };
	missing: string[];
	candidate?: boolean;
	signed: boolean;
	/** Set only when a side has no stamp, as release.ts unsignedSides says. */
	unsigned?: UnsignedSide[];
};

export type AgentOptions = {
	pingMs?: number;
	handshakeMs?: number;
	maxUnproven?: number;
	/** How long the connection a project has is given to answer a ping when another flai connects
	 * for it (S-0184): one that answers keeps the project, one that does not is replaced. */
	probeMs?: number;
};

/** The registry's options: the hubs' own, and what it is told of release stamps (S-0237). */
export type RegistryOptions = AgentOptions & {
	/** The dashboard's own stamp, answered to every hello; none for a development build. */
	stamp?: HelloStamp | null;
	/** The keys a flai's stamp must verify against: the embedded release key unless a test gives its own. */
	peerKeys?: readonly string[];
	/** Whether a flai that sent no stamp is served, marked unsigned, rather than closed with
	 * CLOSE_UNSIGNED. A stamp that does not verify or names another component is refused either way.
	 * Off unless given; `registry` gives it from FLAIOVER_ALLOW_UNSIGNED. */
	allowUnsigned?: boolean;
};

/** The close code a flai is refused with when the project it connected for is held by a flai that
 * answers (S-0184). flai backs off on it instead of dialling again at once. 4000 is the code of one
 * that is replaced because it stopped answering. */
export const CLOSE_HELD = 4409;
export const CLOSE_REPLACED = 4000;
/** The close code a flai is refused with, before the credential proof, when its release stamp is
 * missing, does not verify, or names another component (S-0237, ADR-0070). flai backs off on it as on
 * CLOSE_HELD. */
export const CLOSE_UNSIGNED = 4403;

/** How many projects a refusal alone may make known: hello names its project before the proof, so
 * anyone who can reach /agent can name one, and what they name is kept no more than this. */
const MAX_REFUSED_ONLY = 8;
/** How much of what an unproven hello names is kept or logged. */
const MAX_UNPROVEN_FIELD = 128;

/** What a refusal says of a stamp that did not verify. */
function unsignedReason(stamp: PeerStampCheck): string {
	if (stamp.state === 'missing') return 'missing stamp';
	if (stamp.reason === 'wrong-component') return `wrong component ${stamp.component}`;
	return 'invalid signature';
}

export function proof(key: string, role: string, first: string, second: string): string {
	return createHmac('sha256', key).update(`${role}|${first}|${second}`).digest('hex');
}

function same(a: string, b: string): boolean {
	const x = Buffer.from(a);
	const y = Buffer.from(b);
	return x.length === y.length && timingSafeEqual(x, y);
}

/**
 * One project's connection: at most one proven flai at a time, and the requests waiting on it.
 * Emits 'connected' when a flai has proven itself, 'gone' when it is lost, 'change' with a
 * repo-relative path when flai says a file of the project changed (S-0073), and 'agent' with a
 * story's ID when flai serve says that story's agent started or ended (S-0154), an epic's or a story's
 * for its planner (S-0208), ORCHESTRATOR for the project's orchestrator (S-0218), ANALYZER for its
 * analyzer (S-0228), CURATOR for its curator, ASSISTANT for a turn of its assistant (S-0991), DELEGATE
 * for its delegate (S-1141), or a defined role's name for its run on no item (S-0420), and 'resolve' with a story's ID and the step, rebase, close-out, ended, or state, when
 * flai serve says that story's rebase and resolve job reached it (S-0867) or its state's runs job
 * started (ADR-0355), 'kluster' with a story's ID (empty for a promotion), the job's kind, deploy,
 * teardown, or promote, and its step, started, a step's name, or ended, when flai serve says the
 * project's kluster job reached it, and 'checks' with a story's ID and the step, started, a check's
 * name, or ended, when flai serve says that story's checks run reached it (ADR-0357), and 'assistant'
 * with a conversation's ID, the step, started, text, or ended, and for text the reply so far, when
 * flai serve says a turn of the operator's assistant reached it (ADR-0374 §3), and 'upgrade' with an
 * UpgradeNotice when flai serve says the project's template upgrade session or a story's rebase merge
 * changed (ADR-0398, ADR-0400), and 'run' with a request ID and its RunState when flai serve says the
 * run record of the write sent with that ID began or ended (ADR-0402 § 5). An AgentHub never does
 * its own handshake: a registry proves the shared credential and hands it a socket already proven,
 * so "no host flai has ever named this project" (unknown) can be told apart from "flai is not
 * connected right now" (this hub exists, `status().connected` is false).
 */
export class AgentHub extends EventEmitter {
	private conn: WebSocket | null = null;
	private info: ConnInfo | null = null;
	/** Every method the connected flai's hello offered; read only while info is set. */
	private methods: readonly string[] = [];
	private pending = new Map<number, Pending>();
	private nextId = 1;
	private pingMs: number;
	private probeMs: number;
	/** Adoptions are settled one at a time, so two flai connecting together are judged in turn. */
	private adopting: Promise<unknown> = Promise.resolve();
	/** Whether the registry that made this hub was given a shared credential at all: false only when
	 * the dashboard was started with none, which is true for every project alike, not a per-project fact. */
	private configuredFlag: boolean;
	/** Whether the last connection this hub adopted was a candidate (S-0098); kept once it goes. */
	candidate = false;
	/** Whether its flai said the project is no longer served (S-0121): unregistered with flai serve
	 * project remove or flai dashboard stop. A new connection for the key clears it. */
	removed = false;
	/** The last flai refused for this project as unsigned (S-0237): kept after its socket closed, since
	 * a refused flai is never adopted, and cleared when a signed one is. */
	refused: Refusal | null = null;

	constructor(opt: AgentOptions & { configured?: boolean } = {}) {
		super();
		this.pingMs = opt.pingMs ?? 4000;
		this.probeMs = opt.probeMs ?? 2000;
		this.configuredFlag = opt.configured ?? true;
	}

	status(): AgentStatus {
		if (!this.configuredFlag) return { configured: false, connected: false };
		const refused = this.refused ? { refused: this.refused } : {};
		if (!this.conn || !this.info) return { configured: true, connected: false, ...refused };
		const { project, ...rest } = this.info;
		return { configured: true, connected: true, ...rest, serves: project, ...refused };
	}

	/** Every method the connected flai offered in its hello (ADR-0402 § 1); null while none is connected. */
	offered(): readonly string[] | null {
		return this.conn && this.info ? this.methods : null;
	}

	/**
	 * One connection per project (S-0184): a newer proven connection is refused with CLOSE_HELD while
	 * the one the project has answers a ping, and replaces it when it does not. Resolves true when the
	 * newer one was adopted. What it sends while it is being judged is kept and handled once it is.
	 * methods are every method its hello offered.
	 */
	adopt(ws: WebSocket, info: ConnInfo, methods: readonly string[] = []): Promise<boolean> {
		const held: Buffer[] = [];
		const hold = (data: Buffer) => held.push(data);
		ws.on('message', hold);
		const judged = this.adopting.then(async () => {
			if (this.conn && (await this.answers(this.conn))) {
				ws.off('message', hold);
				log().warn(
					{
						component: 'agent',
						flai: info.flai,
						project: info.project.key,
						holder: this.info?.flai
					},
					'host flai refused: the project is held by a flai that answers'
				);
				ws.close(CLOSE_HELD, 'the project is held by a flai that answers');
				return false;
			}
			ws.off('message', hold);
			if (ws.readyState !== ws.OPEN) return false;
			if (this.conn) {
				this.conn.close(CLOSE_REPLACED, 'replaced: it did not answer');
				this.drop(this.conn, 'replaced');
			}
			this.install(ws, info, methods);
			for (const data of held) this.settle(data);
			return true;
		});
		this.adopting = judged.catch(() => undefined);
		return judged;
	}

	/** Whether ws answers a ping within probeMs. */
	private answers(ws: WebSocket): Promise<boolean> {
		if (ws.readyState !== ws.OPEN) return Promise.resolve(false);
		return new Promise((resolve) => {
			const done = (ok: boolean) => {
				clearTimeout(timer);
				ws.off('pong', onPong);
				ws.off('close', onClose);
				resolve(ok);
			};
			const onPong = () => done(true);
			const onClose = () => done(false);
			const timer = setTimeout(() => done(false), this.probeMs);
			ws.on('pong', onPong);
			ws.on('close', onClose);
			try {
				ws.ping();
			} catch {
				done(false);
			}
		});
	}

	private install(ws: WebSocket, info: ConnInfo, methods: readonly string[]): void {
		this.conn = ws;
		this.info = info;
		this.methods = methods;
		this.candidate = info.candidate === true;
		this.removed = false;
		if (info.signed) this.refused = null;
		log().info(
			{ component: 'agent', flai: info.flai, project: info.project.key, signed: info.signed },
			'host flai connected'
		);
		if (info.unsigned)
			log().warn(
				{
					component: 'agent',
					project: info.project.key,
					flai: info.flai,
					unsigned: info.unsigned
				},
				'host flai connected unsigned'
			);
		let alive = true;
		ws.on('pong', () => (alive = true));
		const ping = setInterval(() => {
			if (!alive) return ws.terminate();
			alive = false;
			ws.ping();
		}, this.pingMs);
		ws.on('message', (data: Buffer) => this.settle(data));
		ws.on('close', () => {
			clearInterval(ping);
			this.drop(ws, 'closed');
		});
		this.emit('connected');
	}

	private drop(ws: WebSocket, why: string): void {
		if (this.conn !== ws) return;
		this.conn = null;
		this.info = null;
		for (const [id, p] of this.pending) {
			clearTimeout(p.timer);
			this.pending.delete(id);
			p.reject(new AgentError(502, 'the host flai went away before it answered'));
		}
		log().info({ component: 'agent', why }, 'host flai gone');
		this.emit('gone');
	}

	private settle(data: Buffer): void {
		let m: Message;
		try {
			m = JSON.parse(data.toString());
		} catch {
			return;
		}
		if (m.method === 'change' && m.id === undefined) {
			const path = (m.params as { path?: unknown } | undefined)?.path;
			if (typeof path === 'string' && path) this.emit('change', path);
			return;
		}
		// a story's agent started or ended, which changes no file (S-0154), the planner for an epic
		// or a story, which names the item in place of the story (S-0208), or the project's
		// orchestrator, which names neither and has the role orchestrate (S-0218), or its analyzer,
		// with the role analyze (S-0228), or its curator, with the role curate, or a turn of its
		// assistant, with the role assist (S-0991); a role the project defines names its item when its
		// run is on one, and otherwise its name (S-0420)
		if (m.method === 'agent' && m.id === undefined) {
			const p = m.params as
				{ story?: unknown; item?: unknown; role?: unknown; name?: unknown } | undefined;
			const role = p?.name
				? ''
				: p?.role === 'orchestrate'
					? ORCHESTRATOR
					: p?.role === 'analyze'
						? ANALYZER
						: p?.role === 'curate'
							? CURATOR
							: p?.role === 'assist'
								? ASSISTANT
								: '';
			const id = p?.story || p?.item || role || p?.name;
			if (typeof id === 'string' && id) this.emit('agent', id);
			return;
		}
		// a story's rebase and resolve job started its rebase, started its close-out, or ended, or its
		// state's runs job started, which need change no file (S-0867, ADR-0355)
		if (m.method === 'resolve' && m.id === undefined) {
			const p = m.params as { story?: unknown; step?: unknown } | undefined;
			if (typeof p?.story === 'string' && p.story)
				this.emit('resolve', p.story, typeof p.step === 'string' ? p.step : '');
			return;
		}
		// the project's kluster job or a story's checks run started, moved on, or ended, which
		// changes no file the dashboard is told of (ADR-0357)
		if (m.method === 'kluster' && m.id === undefined) {
			const p = m.params as { story?: unknown; kind?: unknown; step?: unknown } | undefined;
			if (typeof p?.kind === 'string' && p.kind)
				this.emit(
					'kluster',
					typeof p.story === 'string' ? p.story : '',
					p.kind,
					typeof p.step === 'string' ? p.step : ''
				);
			return;
		}
		if (m.method === 'checks' && m.id === undefined) {
			const p = m.params as { story?: unknown; step?: unknown } | undefined;
			if (typeof p?.story === 'string' && p.story)
				this.emit('checks', p.story, typeof p.step === 'string' ? p.step : '');
			return;
		}
		// a turn of the operator's assistant started, wrote more of its reply, or ended, wherever it
		// was started, which changes no file the dashboard is told of (ADR-0374 §3)
		if (m.method === 'assistant' && m.id === undefined) {
			const p = m.params as { conversation?: unknown; step?: unknown; text?: unknown } | undefined;
			const step = ASSISTANT_STEPS.find((s) => s === p?.step);
			if (typeof p?.conversation !== 'string' || !p.conversation || !step) return;
			if (p.text !== undefined && typeof p.text !== 'string') return;
			this.emit('assistant', p.conversation, step, p.text);
			return;
		}
		// the project's template upgrade session, or a story's rebase merge, started, a file of it was
		// written, approved, or had a block resolved, or it was finished or abandoned, wherever that was
		// done (ADR-0398, ADR-0400)
		if (m.method === 'upgrade' && m.id === undefined) {
			const n = upgradeNotice(m.params);
			if (n) this.emit('upgrade', n);
			return;
		}
		// a write's run record began or ended, by the request ID the dashboard sent it with, which
		// changes no file the dashboard is told of (ADR-0402 § 5)
		if (m.method === 'run' && m.id === undefined) {
			const p = m.params as { request_id?: unknown; state?: unknown } | undefined;
			const state = RUN_STATES.find((s) => s === p?.state);
			if (typeof p?.request_id === 'string' && p.request_id && state)
				this.emit('run', p.request_id, state);
			return;
		}
		// flai serve no longer serves the project, and is about to close (S-0121)
		if (m.method === 'removed' && m.id === undefined) {
			this.removed = true;
			return;
		}
		// A step of a request still being answered (an acceptance), by the request's ID.
		if (m.method === '$/progress' && m.id === undefined) {
			const { id, value } = (m.params ?? {}) as { id?: unknown; value?: unknown };
			if (typeof id === 'number') this.pending.get(id)?.onProgress?.(value);
			return;
		}
		if (typeof m.id !== 'number') return;
		const p = this.pending.get(m.id);
		if (!p) return;
		clearTimeout(p.timer);
		this.pending.delete(m.id);
		if (m.error) p.reject(new AgentError(502, m.error.message, m.error.code, m.error.data));
		else p.resolve(m.result);
	}

	/** Ask the host flai for a named method. 503 when none is connected, 504 when it does not answer. */
	ask<T>(
		method: string,
		params: Record<string, unknown> = {},
		timeoutMs = 15000,
		onProgress?: (value: unknown) => void
	): Promise<T> {
		const ws = this.conn;
		const info = this.info;
		if (!ws || !info)
			return Promise.reject(
				new AgentError(
					503,
					'no host flai is connected; run flai dashboard in the project, or flai serve start'
				)
			);
		const id = this.nextId++;
		return new Promise<T>((resolve, reject) => {
			const timer = setTimeout(() => {
				this.pending.delete(id);
				ws.send(JSON.stringify({ jsonrpc: '2.0', method: '$/cancel', params: { id } }));
				reject(new AgentError(504, `the host flai did not answer ${method} in time`));
			}, timeoutMs);
			this.pending.set(id, {
				resolve: resolve as (v: unknown) => void,
				reject,
				timer,
				onProgress
			});
			// project is the channel's alone: the key of the project this connection serves goes after a
			// call's params, so none of them can overwrite it, and flai refuses a call naming another
			// (S-0448). A method that takes a sub-project names it sub_project.
			ws.send(
				JSON.stringify({
					jsonrpc: '2.0',
					id,
					method,
					params: { ...params, project: info.project.key }
				})
			);
		});
	}

	close(): void {
		this.conn?.terminate();
	}
}

/** Rejects everything at once: a project no host flai has ever named here (S-0080). Not kept in the
 * registry's map, so it never counts as a known project and is made fresh for every such request. */
class UnknownProjectHub extends AgentHub {
	constructor(private key: string) {
		super();
	}
	override status(): AgentStatus {
		return { configured: false, connected: false };
	}
	override ask<T>(): Promise<T> {
		return Promise.reject(new AgentError(404, `no project "${this.key}" is being served here`));
	}
}

/**
 * Proves the one shared credential every project's flai holds, then routes the proven connection to
 * that project's own AgentHub by the key hello names (S-0080). A dashboard with nothing configured,
 * or asked for a project it has never heard from, answers as AgentHub always has: 503 unconfigured,
 * or (new) 404 unknown.
 *
 * Every hub's 'connected', 'gone', 'change', 'agent', 'resolve', 'kluster', 'checks', 'assistant', 'upgrade', and 'run' are re-emitted here with the project's key first
 * (S-0095), so a listener can follow a project that has not connected yet, or follow "the one
 * project" before there is one, instead of binding to whichever hub it happened to resolve first.
 */
export class AgentRegistry extends EventEmitter {
	private wss = new WebSocketServer({ noServer: true, maxPayload: MAX_MESSAGE });
	private hubs = new Map<string, AgentHub>();
	private unproven = 0;
	private handshakeMs: number;
	private maxUnproven: number;
	private opt: AgentOptions;
	private stamp: HelloStamp | null;
	private peerKeys: readonly string[];
	private allowUnsigned: boolean;
	/** Projects known here only because a flai for them was refused, none adopted since (S-0237). */
	private refusedOnly = new Set<string>();

	constructor(
		private key: string | null,
		opt: RegistryOptions = {}
	) {
		super();
		this.setMaxListeners(0); // one Repo per project listens, however many projects there are
		const { stamp, peerKeys, allowUnsigned, ...hubOpt } = opt;
		this.opt = hubOpt;
		this.handshakeMs = opt.handshakeMs ?? 5000;
		this.maxUnproven = opt.maxUnproven ?? 4;
		this.stamp = stamp ?? null;
		this.peerKeys = peerKeys ?? [RELEASE_PUBLIC_KEY];
		this.allowUnsigned = allowUnsigned ?? false;
	}

	/** The project's hub, made the first time it is asked for. Every project shares the credential,
	 * so any key is accepted here; a request naming one nothing has ever connected for uses `peek`
	 * instead, to tell that apart from one that is merely not connected right now. */
	hub(key: string): AgentHub {
		let h = this.hubs.get(key);
		if (!h) {
			h = new AgentHub({ ...this.opt, configured: this.key !== null });
			this.hubs.set(key, h);
			h.on('connected', () => {
				this.refusedOnly.delete(key);
				this.emit('connected', key);
			});
			h.on('gone', () => this.emit('gone', key));
			h.on('change', (path: string) => this.emit('change', key, path));
			h.on('agent', (story: string) => this.emit('agent', key, story));
			h.on('resolve', (story: string, step: string) => this.emit('resolve', key, story, step));
			h.on('kluster', (story: string, kind: string, step: string) =>
				this.emit('kluster', key, story, kind, step)
			);
			h.on('checks', (story: string, step: string) => this.emit('checks', key, story, step));
			h.on('assistant', (conversation: string, step: AssistantStep, text?: string) =>
				this.emit('assistant', key, conversation, step, text)
			);
			h.on('upgrade', (n: UpgradeNotice) => this.emit('upgrade', key, n));
			h.on('run', (requestId: string, state: RunState) => this.emit('run', key, requestId, state));
		}
		return h;
	}

	/** The project's hub if a flai has ever named it here, else undefined: never creates one. */
	peek(key: string): AgentHub | undefined {
		return this.hubs.get(key);
	}

	/** Every project a flai has named here, connected or not, for a list or a switcher. */
	list(): ConnectedProject[] {
		const out: ConnectedProject[] = [];
		for (const [key, h] of this.hubs) {
			const st = h.status();
			// a candidate that is gone was imported, or its folder is no longer named, and a project
			// flai said was removed is no longer served: neither is a project to show (S-0121)
			if ((h.candidate || h.removed) && !st.connected) continue;
			out.push({
				key,
				name: st.serves?.name ?? key,
				connected: st.connected,
				since: st.since,
				...(h.candidate ? { candidate: true } : {}),
				...(st.signed !== undefined ? { signed: st.signed } : {}),
				...(st.unsigned ? { unsigned: st.unsigned } : {}),
				...(st.refused ? { refused: st.refused } : {})
			});
		}
		return out.sort((a, b) => a.key.localeCompare(b.key));
	}

	configured(): boolean {
		return this.key !== null;
	}

	private pending: AgentHub | null = null;

	/**
	 * The one project this dashboard serves, when there is exactly one, for code with no project of
	 * its own to name (S-0080): a call with no `?project=` at all keeps working the way it always did
	 * for the overwhelmingly common single-project dashboard, with nothing to configure for it. With
	 * none known yet, or more than one, a placeholder that is never connected stands in: `configured`
	 * still reflects whether the dashboard holds a credential at all, and once a second project is
	 * seen every caller must start naming one, which the client does once it learns there are several.
	 */
	solo(): AgentHub {
		// a repository offered for import is not a project a request with no ?project= could mean
		const usable = [...this.hubs.entries()]
			.filter(([, h]) => !h.candidate && !(h.removed && !h.status().connected))
			.map(([k]) => k);
		const known = usable.filter((k) => !this.refusedOnly.has(k));
		if (known.length === 1) return this.hubs.get(known[0])!;
		// a project whose only flai so far was refused is the one project only while no other is known:
		// it was named before any proof, so it never makes a proven project ambiguous (S-0237)
		if (known.length === 0 && usable.length === 1) return this.hubs.get(usable[0])!;
		if (!this.pending) this.pending = new AgentHub({ configured: this.key !== null });
		return this.pending;
	}

	/**
	 * The HTTP server's 'upgrade' event for /agent. A browser always sends Origin on a WebSocket
	 * and flai never does, so a page in the designer's browser cannot reach this at all.
	 */
	handleUpgrade(req: IncomingMessage, socket: Duplex, head: Buffer): void {
		const refuse = (status: string) => {
			socket.write(`HTTP/1.1 ${status}\r\nConnection: close\r\n\r\n`);
			socket.destroy();
		};
		const path = (req.url ?? '').split('?')[0];
		if (path !== AGENT_PATH) return refuse('404 Not Found');
		if (!this.key) return refuse('503 Service Unavailable');
		if (req.headers.origin) return refuse('403 Forbidden');
		if (this.unproven >= this.maxUnproven) return refuse('429 Too Many Requests');
		this.wss.handleUpgrade(req, socket, head, (ws) => this.handshake(ws));
	}

	private handshake(ws: WebSocket): void {
		const key = this.key!;
		this.unproven++;
		let mine = '';
		let theirs = '';
		let hello: Hello = {};
		let signed = false;
		let unsigned: UnsignedSide[] = [];
		let done = false;
		const finish = () => {
			if (!done) {
				done = true;
				this.unproven--;
				clearTimeout(timer);
			}
		};
		const timer = setTimeout(() => ws.close(4408, 'handshake timed out'), this.handshakeMs);
		ws.on('close', finish);
		ws.on('error', () => ws.terminate());
		const onMessage = (data: Buffer) => {
			let m: Message;
			try {
				m = JSON.parse(data.toString());
			} catch {
				return ws.close(4400, 'not JSON');
			}
			if (!mine) {
				const p = (m.params ?? {}) as { protocol?: number; nonce?: string } & Hello;
				if (m.method !== 'hello' || typeof p.nonce !== 'string' || !p.nonce)
					return ws.close(4400, 'hello first');
				if (p.protocol !== PROTOCOL && p.protocol !== UNSTAMPED_PROTOCOL) {
					ws.send(
						JSON.stringify({
							jsonrpc: '2.0',
							id: m.id,
							error: {
								code: -32000,
								message: `this dashboard speaks protocol ${PROTOCOL}, flai sent ${p.protocol}`
							}
						})
					);
					return ws.close(4400, 'protocol');
				}
				// The release stamp is judged before the credential (S-0237): an unsigned flai, an older
				// one without the field among them, is closed before it is sent a nonce to prove against.
				const stamp = verifyPeerStamp(p.release, PEER_COMPONENT, this.peerKeys);
				if (!admitsPeerStamp(stamp, this.allowUnsigned)) return this.refuseUnsigned(ws, p, stamp);
				signed = stamp.state === 'signed';
				unsigned = unsignedSides(stamp, this.stamp, this.allowUnsigned);
				theirs = p.nonce;
				hello = p;
				mine = randomBytes(16).toString('hex');
				ws.send(
					JSON.stringify({
						jsonrpc: '2.0',
						id: m.id,
						result: {
							nonce: mine,
							proof: proof(key, 'dashboard', theirs, mine),
							dashboard: version,
							...(this.stamp ? { release: this.stamp } : {})
						}
					})
				);
				return;
			}
			const given = (m.params as { proof?: string } | undefined)?.proof;
			if (
				m.method !== 'hello.prove' ||
				typeof given !== 'string' ||
				!same(given, proof(key, 'flai', mine, theirs))
			) {
				log().warn({ component: 'agent' }, 'a connection to /agent did not prove the credential');
				return ws.close(4401, 'not proven');
			}
			const projectKey = String(hello.project?.key ?? '');
			if (!projectKey) {
				log().warn({ component: 'agent' }, 'a proven connection named no project');
				finish();
				return ws.close(4400, 'project key required');
			}
			finish();
			ws.off('message', onMessage);
			// A repository offered for import answers only the import methods, by design: nothing
			// of a project's is missing from it (S-0098).
			const candidate = hello.kind === 'candidate';
			const methods = Array.isArray(hello.methods)
				? hello.methods.filter((m): m is string => typeof m === 'string')
				: [];
			void this.hub(projectKey).adopt(
				ws,
				{
					since: new Date().toISOString(),
					flai: String(hello.flai ?? ''),
					project: { key: projectKey, name: String(hello.project?.name ?? '') },
					missing: candidate ? [] : REQUIRED_METHODS.filter((m) => !methods.includes(m)),
					candidate,
					signed,
					...(unsigned.length ? { unsigned } : {})
				},
				methods
			);
		};
		ws.on('message', onMessage);
	}

	/** Close a flai whose stamp did not verify with CLOSE_UNSIGNED, and keep why against its project. */
	private refuseUnsigned(ws: WebSocket, hello: Hello, stamp: PeerStampCheck): void {
		const reason = unsignedReason(stamp);
		const flai = (stamp.version ?? String(hello.flai ?? '')).slice(0, MAX_UNPROVEN_FIELD);
		const project = String(hello.project?.key ?? '').slice(0, MAX_UNPROVEN_FIELD);
		log().warn({ component: 'agent', project, flai, reason }, 'host flai refused: unsigned peer');
		if (project) this.keepRefusal(project, { at: new Date().toISOString(), reason, flai });
		ws.close(CLOSE_UNSIGNED, `unsigned peer: ${reason}`);
	}

	/** Keep a refusal against the project, making it known when it was not, within MAX_REFUSED_ONLY. */
	private keepRefusal(project: string, refusal: Refusal): void {
		if (!this.hubs.has(project)) {
			if (this.refusedOnly.size >= MAX_REFUSED_ONLY) return;
			this.refusedOnly.add(project);
		}
		this.hub(project).refused = refusal;
	}

	close(): void {
		for (const h of this.hubs.values()) h.close();
		this.wss.close();
	}
}

let reg: AgentRegistry | null = null;

/**
 * The process-wide registry. The shared credential comes from FLAIOVER_AGENT_KEY_FILE, read once, the
 * stamp it answers hello with from the image's own (S-0235), and whether it serves a flai with no stamp
 * from FLAIOVER_ALLOW_UNSIGNED (S-0239), each unless opt, taken by the call that makes it, gives one; a
 * test that connects its own flai gives opt its keys.
 */
export function registry(
	env: Record<string, string | undefined> = process.env,
	opt: RegistryOptions = {}
): AgentRegistry {
	if (reg) return reg;
	let key: string | null = null;
	const file = env.FLAIOVER_AGENT_KEY_FILE;
	if (file) {
		try {
			key = readFileSync(file, 'utf8').trim() || null;
		} catch (err) {
			log().warn({ component: 'agent', err: String(err) }, 'agent credential unreadable');
		}
	}
	const stamp =
		opt.stamp !== undefined ? opt.stamp : helloStamp(checkReleaseStamp({ version, commit }, env));
	const allowUnsigned = opt.allowUnsigned ?? allowsUnsigned(env);
	reg = new AgentRegistry(key, { ...opt, stamp, allowUnsigned });
	return reg;
}

/**
 * Which project the current call is for: set for the length of a request by hooks.server.ts, from
 * the URL or a project query parameter (S-0080). Code with no request of its own to draw a project
 * key from (server startup, a test that never sets it) falls back to `defaultProjectKey`, which
 * keeps one dashboard for one project working exactly as it always has.
 */
export const projectContext = new AsyncLocalStorage<{ key: string }>();
export const defaultProjectKey = '__default__';

export function currentProjectKey(): string {
	return projectContext.getStore()?.key ?? defaultProjectKey;
}

/** Run fn with key as the current project for repo()/agent() calls inside it. */
export function withProject<T>(key: string, fn: () => T): T {
	return projectContext.run({ key }, fn);
}

/**
 * The current project's hub. Called with no arguments everywhere in the app, as before S-0080: it
 * resolves the project from the request in progress (or the default, outside one). A project no
 * flai has ever connected for is refused (404) rather than silently starting to track it, unless it
 * is the default, which a single-project dashboard vivifies the way it always has.
 */
export function agent(): AgentHub {
	return agentFor(currentProjectKey());
}

/** The named project's hub, resolved now, whatever request (if any) is in progress. */
export function agentFor(key: string): AgentHub {
	if (key === defaultProjectKey) return registry().solo();
	const h = registry().peek(key);
	return h ?? new UnknownProjectHub(key);
}

/** Whether an event the registry emitted for `from` concerns the project `key` stands for: the
 * default key follows whichever project is the only one known when the event arrives. */
export function concerns(key: string, from: string): boolean {
	if (key !== defaultProjectKey) return key === from;
	const solo = registry().solo();
	return solo === registry().peek(from);
}

/** Every project a flai has named on this dashboard, for a switcher. */
export function connectedProjects(): ConnectedProject[] {
	return registry().list();
}

export function resetAgent(): void {
	reg?.close();
	reg = null;
}

/** An HTTP server's 'upgrade' event: answer the upgrade, or refuse it on the raw socket. */
export type Upgrade = (req: IncomingMessage, socket: Duplex, head: Buffer) => void;

/** One upgrade path's handler, and how to close the sockets it opened when the server stops. */
export type UpgradeRoute = {
	upgrade(req: IncomingMessage, socket: Duplex, head: Buffer): void;
	close(): void;
};

declare global {
	var __flaioverAgentUpgrade: (Upgrade & { close(): void }) | undefined;
}

/**
 * Called from the server's init hook: the custom server entry and the dev server hand every upgrade
 * here. The one router by path (ADR-0182) gives each of routes its own path, ahead of the registry,
 * which refuses any request with an Origin; every other path goes to the registry, which serves /agent
 * and refuses the rest. Its close closes what the routes opened, for a server that is stopping.
 */
export function exposeAgentUpgrade(routes: Record<string, UpgradeRoute> = {}): void {
	const byPath = new Map(Object.entries(routes));
	const router: Upgrade = (req, socket, head) => {
		const route = byPath.get((req.url ?? '').split('?')[0]);
		if (route) route.upgrade(req, socket, head);
		else registry().handleUpgrade(req, socket, head);
	};
	globalThis.__flaioverAgentUpgrade = Object.assign(router, {
		close: () => byPath.forEach((route) => route.close())
	});
}

/** Resolves when a flai is connected, or after ms with whether one is. */
export function connectedWithin(hub: AgentHub, ms: number): Promise<boolean> {
	if (hub.status().connected) return Promise.resolve(true);
	return new Promise((resolve) => {
		const done = (ok: boolean) => {
			clearTimeout(timer);
			hub.off('connected', yes);
			resolve(ok);
		};
		const yes = () => done(true);
		const timer = setTimeout(() => done(false), ms);
		hub.on('connected', yes);
	});
}
