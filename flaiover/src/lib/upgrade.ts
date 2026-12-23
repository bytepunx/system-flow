// The Template upgrade page's model (S-1020): a template upgrade session as flai's upgrade.status
// and upgrade.file answer it (S-1019, ADR-0398 §5, §8), what its writes answer, each class of line
// with its colour token and its Lucide icon (ADR-0398 §3), and what the page derives from them:
// whether Finish may be pressed, the counts of pending and approved files, the classes a file holds
// and whether its blocks are all settled for the rail, and a block's kind and decision in words.
// The words that name the merge's two sides are the caller's (S-1028): a template upgrade's, the new
// template and the project, by default, or a story's rebase merge's, main and the story (ADR-0400 §2).
// flai's Go types in flai/internal/upgrade and flai/internal/hostapi/upgrade.go
// are the reference. Nothing here reads or writes.
//
// The colour classes are written out whole, as cardcolour.ts's are, because Tailwind only generates
// the classes it finds as whole strings; their tokens, --color-upgrade-<class>, are in
// routes/layout.css.

import type { LucideIcon } from '@lucide/svelte';
import CheckCheckIcon from '@lucide/svelte/icons/check-check';
import FileMinusIcon from '@lucide/svelte/icons/file-minus';
import LayoutTemplateIcon from '@lucide/svelte/icons/layout-template';
import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';
import UserMinusIcon from '@lucide/svelte/icons/user-minus';
import UserPenIcon from '@lucide/svelte/icons/user-pen';

/** The six classes of line, in the order ADR-0398 §3 lists them, which is the order shown. */
export const LINE_CLASSES = [
	'template',
	'project',
	'project-dropped',
	'template-dropped',
	'conflict',
	'settled'
] as const;
export type LineClass = (typeof LINE_CLASSES)[number];

/** A block's kind: a section both sides changed, or a run of lines the merge dropped. */
export type BlockKind = 'conflict' | 'project-dropped' | 'template-dropped';

/**
 * A block's decision (Go's upgrade.Decision* constants): open until settled; merged by the merger;
 * restored, its dropped lines put back, or approved as it is on disk, accepting the erasure or the
 * merge it holds, by the operator.
 */
export type BlockDecision = 'open' | 'merged' | 'restored' | 'approved';

/** A file's approval in the session. */
export type FileApproval = 'pending' | 'approved';

/** What flai upgrade start planned for a file: the plan's class at start. */
export type StartClass = 'add' | 'merge' | 'replace' | 'conflict' | 'remove';

/** One file of a session as session.json holds it (Go's upgrade.File). */
export type SessionFile = {
	path: string;
	class: StartClass;
	status: FileApproval;
	/** Whether a merge base copy of it is kept. */
	has_base: boolean;
	/** The sha256 of the file on disk when approved; absent while pending or approved absent. */
	approved_hash?: string;
	approved_by?: string;
	approved_at?: string;
};

/** A block's recorded decision (Go's upgrade.Decision), its block numbered within its file. */
export type BlockRecord = {
	path: string;
	block: number;
	kind: BlockKind;
	hash: string;
	decision: BlockDecision;
	note: string;
	by: string;
	at: string;
};

/** A template upgrade session (Go's upgrade.Session); times are RFC 3339 in UTC. */
export type UpgradeSession = {
	/** The template version the project was at, and the one applied. */
	from: string;
	to: string;
	ref: string;
	repo: string;
	branch: string;
	/** The branch's worktree, from the project's root. */
	worktree: string;
	start_commit: string;
	applied_commit: string;
	started_by: string;
	started_at: string;
	/** Whether a merge base was rendered; base_reason says why not. */
	base_rendered: boolean;
	base_reason?: string;
	files: SessionFile[];
	decisions?: BlockRecord[];
};

/** Counts of a file's lines per class on disk, as flai counts them; a class it holds none of is absent. */
export type LineCounts = Partial<Record<LineClass, number>>;

/** Counts of blocks per decision; open and merged are always present. */
export type BlockCounts = Partial<Record<BlockDecision, number>> & { open: number; merged: number };

/** One file of the session with its approval and counts, as upgrade.status lists it (Go's upgrade.FileStatus). */
export type UpgradeFileStatus = {
	path: string;
	class: StartClass;
	status: FileApproval;
	counts: LineCounts;
	block_counts: BlockCounts;
	approved_by?: string;
	approved_at?: string;
};

/** The open session with its files' statuses (Go's upgrade.Status). */
export type SessionStatus = {
	session: UpgradeSession;
	files: UpgradeFileStatus[];
	pending: number;
	approved: number;
	block_counts: BlockCounts;
};

/** upgrade.status's answer (Go's hostapi.UpgradeStatus). */
export type UpgradeStatus = {
	/** The template version the project is at. */
	at: string;
	/** The newest the template offers; empty when it cannot be told, newest_why saying why. */
	newest: string;
	/** The tag newest is released as; empty for a local template. */
	newest_ref: string;
	newest_why?: string;
	/** The template's repository as the manifest names it. */
	template: string;
	/** The open session; null when none is open. */
	session: SessionStatus | null;
};

/**
 * What GET /api/upgrade answers: upgrade.status's answer, with whether the template-upgrade host
 * action is on (project.info's host_actions), false when flai cannot say (S-1022).
 */
export type UpgradeView = UpgradeStatus & { enabled: boolean };

/** One line of a file, or one line a block says the file dropped (Go's upgrade.Line). */
export type UpgradeLine = {
	/** Its 1-based line on disk; absent for a dropped line. */
	number?: number;
	text: string;
	class: LineClass;
	/** A template line the project or the file holds at another place. */
	moved?: boolean;
	/** The block of the file on disk it belongs to, from 1; absent for none. */
	block?: number;
};

/** One thing said in a block's conversation (Go's upgrade.Message); at is RFC 3339 in UTC. */
export type UpgradeMessage = { author: string; at: string; text: string };

/**
 * A block of a file as flai upgrade start left the file, with its decision and its conversation
 * (Go's upgrade.StartBlock).
 */
export type UpgradeBlock = {
	/** Its number among the file's blocks, from 1, fixed for the session. */
	id: number;
	kind: BlockKind;
	/** The line it stands after; 0 before the first. */
	after: number;
	base: string[];
	template: string[];
	project: string[];
	hash: string;
	decision: BlockDecision;
	note?: string;
	by?: string;
	at?: string;
	/** What was said about the block, oldest first; empty when nothing was. */
	conversation: UpgradeMessage[];
};

/** upgrade.file's answer: a file's status, its blocks, the decisions that match none, and its lines (Go's upgrade.FileBlocks). */
export type UpgradeFile = UpgradeFileStatus & {
	blocks: UpgradeBlock[];
	stale: BlockRecord[];
	lines: UpgradeLine[];
};

/** upgrade.approve's answer: the paths approved, in the session's order. */
export type UpgradeApproved = { approved: string[] };

/** upgrade.finish's answer: the session landed, its merge commit on main, and what it did (Go's upgrade.Finished). */
export type UpgradeFinished = {
	session: UpgradeSession;
	commit: string;
	message: string;
	/** The finished session's record, from the project's root. */
	record: string;
	added: string[] | null;
	merged: string[] | null;
	replaced: string[] | null;
	removed: string[] | null;
	settled: string[] | null;
};

/** The four writes the page asks for. */
export const UPGRADE_ACTIONS = ['start', 'approve', 'finish', 'abandon'] as const;
export type UpgradeAction = (typeof UPGRADE_ACTIONS)[number];

/** What POST /api/upgrade answers: the action, flai's answer to it, and the status after it. */
export type UpgradeDone =
	| { action: 'start'; data: UpgradeSession; status: UpgradeStatus }
	| { action: 'approve'; data: UpgradeApproved; status: UpgradeStatus }
	| { action: 'finish'; data: UpgradeFinished; status: UpgradeStatus }
	| { action: 'abandon'; data: UpgradeSession; status: UpgradeStatus };

/** The actions upgrade.block takes on a block, as its action param names them (S-1021). */
export const BLOCK_ACTIONS = ['restore', 'approve', 'say'] as const;
export type BlockAction = (typeof BLOCK_ACTIONS)[number];

/** upgrade.block's answer to say: the block, the message added, and its conversation, oldest first. */
export type UpgradeSaid = {
	path: string;
	block: number;
	message: UpgradeMessage;
	conversation: UpgradeMessage[];
};

/**
 * What POST /api/upgrade/block answers: the action, flai's answer to it, the decision recorded for
 * restore and approve or the message for say, and the file and the status after it.
 */
export type UpgradeBlockDone =
	| { action: 'restore' | 'approve'; data: BlockRecord; file: UpgradeFile; status: UpgradeStatus }
	| { action: 'say'; data: UpgradeSaid; file: UpgradeFile; status: UpgradeStatus };

/** One action a block offers: what upgrade.block is asked, its button's words, and what it does. */
export type BlockActionChoice = { action: BlockAction; label: string; hint: string };

/**
 * The actions a block of a kind offers, in the order shown: Restore original, which puts back the
 * project's lines of a conflict or a project-dropped block and the template's of a template-dropped
 * one, each side named as sides names it; Approve erasure, or Approve merge for a conflict, which
 * keeps the block as it is on disk; and Discuss, which adds to its conversation with the merger.
 * flai's upgrade.block takes all three on every kind, and on a settled block again, so a decision
 * can be changed.
 */
export function blockChoices(
	kind: BlockKind,
	sides: MergeSides = TEMPLATE_SIDES
): BlockActionChoice[] {
	const whose = kind === 'template-dropped' ? sides.whose.template : sides.whose.project;
	const kept = kind === 'conflict' ? 'merge' : 'erasure';
	return [
		{
			action: 'restore',
			label: 'Restore original',
			hint: `Put ${whose} lines back in the file, settling the block`
		},
		{
			action: 'approve',
			label: kind === 'conflict' ? 'Approve merge' : 'Approve erasure',
			hint: `Keep the block as it is on disk, accepting the ${kept}, settling the block`
		},
		{ action: 'say', label: 'Discuss', hint: 'Talk about the block with the merger' }
	];
}

/** The three versions a block came from, by their keys in the block. */
export type BlockVersion = 'base' | 'template' | 'project';

/**
 * The words that name a three-way merge's two sides wherever the views say them: the template side,
 * laid down first, and the project side, whose intent is carried over (ADR-0398 §2, ADR-0400 §2).
 * Only words: each class keeps the colour and the icon CLASS_LOOK gives it.
 */
export type MergeSides = {
	/** Each class of line in words, for its icon's accessible name and the legend. */
	classes: Readonly<Record<LineClass, string>>;
	/** Each block kind in words, as a block's heading and accessible name say it. */
	kinds: Readonly<Record<BlockKind, string>>;
	/** Each version a block came from, as its heading says it. */
	versions: Readonly<Record<BlockVersion, string>>;
	/** Whose lines each side's are, as Restore original's hint says it. */
	whose: Readonly<Record<'template' | 'project', string>>;
	/** What the rail's files are, as its accessible name says it. */
	files: string;
	/** What a moved line's mark says it is. */
	moved: string;
};

/** A template upgrade's sides, the views' default: the new template and the project (ADR-0398). */
export const TEMPLATE_SIDES: MergeSides = {
	classes: {
		template: 'From the new template, unchanged by the project',
		project: "The project's, kept",
		'project-dropped': "The project's, dropped by the merge",
		'template-dropped': "The new template's, dropped by the merge",
		conflict: 'A conflict no one has settled',
		settled: 'In a block that has a decision'
	},
	kinds: {
		conflict: 'Conflict: both sides changed this section',
		'project-dropped': "The project's lines the merge dropped",
		'template-dropped': "The new template's lines the merge dropped"
	},
	versions: {
		base: 'Base, as the template was',
		template: "The new template's",
		project: "The project's"
	},
	whose: { template: "the new template's", project: "the project's" },
	files: "The upgrade's files",
	moved:
		'Moved: the project holds this template line at another place; it is shown where the new template has it'
};

/**
 * A story's rebase merge's sides (ADR-0400 §2): main, index stage 2, on the template side, and the
 * story, stage 3, on the project side; the base is the common ancestor, stage 1.
 */
export const STORY_SIDES: MergeSides = {
	classes: {
		template: 'From main, unchanged by the story',
		project: "The story's, kept",
		'project-dropped': "The story's, dropped by the merge",
		'template-dropped': "Main's, dropped by the merge",
		conflict: 'A conflict no one has settled',
		settled: 'In a block that has a decision'
	},
	kinds: {
		conflict: 'Conflict: both sides changed this section',
		'project-dropped': "The story's lines the merge dropped",
		'template-dropped': "Main's lines the merge dropped"
	},
	versions: {
		base: 'Base, as main and the story last shared it',
		template: "Main's",
		project: "The story's"
	},
	whose: { template: "main's", project: "the story's" },
	files: "The merge's files",
	moved:
		"Moved: the story holds this line of main's at another place; it is shown where main has it"
};

/** Each block decision in words. */
export const DECISION_TITLE: Readonly<Record<BlockDecision, string>> = {
	open: 'Open',
	merged: 'Merged',
	restored: 'Restored',
	approved: 'Approved'
};

/** A block's decision in words, with who made it when it says: "Merged by merger", or "Open". */
export function decided(b: Pick<UpgradeBlock, 'decision' | 'by'>): string {
	return b.by ? `${DECISION_TITLE[b.decision]} by ${b.by}` : DECISION_TITLE[b.decision];
}

/** How a class of line is shown: its token, its Tailwind classes, and its icon; MergeSides says what it means. */
export type ClassLook = {
	/** The colour token's name, --color-<token> in routes/layout.css. */
	token: string;
	/** The colour as text, for the line and its icon. */
	text: string;
	/** The colour as a border, for a line's or a block's edge. */
	border: string;
	/** The colour as a fill, for a swatch. */
	bg: string;
	icon: LucideIcon;
};

/** Each class of line's look, as ADR-0398 §3 fixes its colour and its icon. */
export const CLASS_LOOK: Readonly<Record<LineClass, ClassLook>> = {
	template: {
		token: 'upgrade-template',
		text: 'text-upgrade-template',
		border: 'border-upgrade-template',
		bg: 'bg-upgrade-template',
		icon: LayoutTemplateIcon
	},
	project: {
		token: 'upgrade-project',
		text: 'text-upgrade-project',
		border: 'border-upgrade-project',
		bg: 'bg-upgrade-project',
		icon: UserPenIcon
	},
	'project-dropped': {
		token: 'upgrade-project-dropped',
		text: 'text-upgrade-project-dropped',
		border: 'border-upgrade-project-dropped',
		bg: 'bg-upgrade-project-dropped',
		icon: UserMinusIcon
	},
	'template-dropped': {
		token: 'upgrade-template-dropped',
		text: 'text-upgrade-template-dropped',
		border: 'border-upgrade-template-dropped',
		bg: 'bg-upgrade-template-dropped',
		icon: FileMinusIcon
	},
	conflict: {
		token: 'upgrade-conflict',
		text: 'text-upgrade-conflict',
		border: 'border-upgrade-conflict',
		bg: 'bg-upgrade-conflict',
		icon: TriangleAlertIcon
	},
	settled: {
		token: 'upgrade-settled',
		text: 'text-upgrade-settled',
		border: 'border-upgrade-settled',
		bg: 'bg-upgrade-settled',
		icon: CheckCheckIcon
	}
};

/** The class a block is shown in: settled once it has a decision, else its kind. */
export function blockClass(b: Pick<UpgradeBlock, 'kind' | 'decision'>): LineClass {
	return b.decision === 'open' ? b.kind : 'settled';
}

/** How many of the session's files are pending and how many approved. */
export type ApprovalCounts = { pending: number; approved: number };

/** The number of the session's files pending and approved. */
export function approvalCounts(files: readonly { status: FileApproval }[]): ApprovalCounts {
	const approved = files.filter((f) => f.status === 'approved').length;
	return { pending: files.length - approved, approved };
}

/** Whether every file of the session is approved, so that Finish may be pressed; false with no session. */
export function allApproved(s: Pick<SessionStatus, 'files'> | null): boolean {
	return s !== null && s.files.every((f) => f.status === 'approved');
}

/**
 * The classes a file holds, in LINE_CLASSES' order, for the rail's icons: each class flai counts a
 * line of on disk, and settled when one of its blocks has a decision too.
 */
export function fileClasses(f: Pick<UpgradeFileStatus, 'counts' | 'block_counts'>): LineClass[] {
	const decided = Object.entries(f.block_counts).some(([d, n]) => d !== 'open' && (n ?? 0) > 0);
	return LINE_CLASSES.filter((c) => (f.counts[c] ?? 0) > 0 || (c === 'settled' && decided));
}

/**
 * Whether a file has blocks and every one of them is settled, none open, from its block_counts as
 * upgrade.status answers them (S-1022): the rail then says the file's blocks are all settled.
 */
export function allSettled(f: Pick<UpgradeFileStatus, 'block_counts'>): boolean {
	const total = Object.values(f.block_counts).reduce((n, c) => n + (c ?? 0), 0);
	return total > 0 && f.block_counts.open === 0;
}
