// The merge page's model (S-1028): a story's rebase merge as flai's merge.status, merge.file, and
// merge.block answer it (S-1027, ADR-0400 §8), and what the page derives from them: whether a merge
// is open, and the blocks that wait for the operator. A rebase merge is held as a template upgrade
// session is, so its files, lines, and blocks are $lib/upgrade's types; flai's Go types in
// flai/internal/upgrade/rebase.go and flai/internal/hostapi/upgrade.go are the reference. Nothing
// here reads or writes.

import type {
	BlockAction,
	BlockCounts,
	BlockRecord,
	SessionFile,
	UpgradeFile,
	UpgradeFileStatus,
	UpgradeSaid
} from '$lib/upgrade';

/** How a finished rebase merge ended (Go's upgrade.Rebase* constants). */
export type RebaseOutcome = 'completed' | 'aborted' | 'superseded';

/** An earlier stop of the story's rebase, kept for the record (Go's upgrade.RebaseRound). */
export type RebaseRound = {
	round: number;
	/** The story's commit whose replay stopped. */
	replayed: string;
	stopped_at: string;
	files: SessionFile[];
	decisions?: BlockRecord[];
};

/**
 * A story's rebase stopped on conflicts, as its merge records it (Go's upgrade.RebaseMerge): each
 * stop is a round, and files and decisions are the current round's. Times are RFC 3339 in UTC.
 */
export type RebaseMerge = {
	story: string;
	/** The story's worktree, from the project's root, where the rebase waits. */
	worktree: string;
	branch: string;
	/** The commit the rebase replays the story onto: main's when it started. */
	main: string;
	/** The story's commit whose replay stopped, this round's. */
	replayed: string;
	/** This stop's number in the rebase, from 1. */
	round: number;
	started_by: string;
	started_at: string;
	stopped_at: string;
	/** Each file this stop left unmerged; its class is conflict. */
	files: SessionFile[];
	decisions?: BlockRecord[];
	/** The earlier stops, oldest first. */
	rounds?: RebaseRound[];
	outcome?: RebaseOutcome;
	finished_at?: string;
};

/** An open rebase merge with its files' statuses (Go's upgrade.Status of a story's merge). */
export type RebaseStatus = {
	/** Always null: a rebase merge is no template upgrade session. */
	session: null;
	rebase: RebaseMerge;
	files: UpgradeFileStatus[];
	pending: number;
	approved: number;
	/** Every file's blocks per decision. */
	block_counts: BlockCounts;
};

/** merge.status's answer (Go's hostapi.MergeStatus): the story, and its open merge or null. */
export type MergeStatus = { story: string; merge: RebaseStatus | null };

/**
 * What GET /api/merge/[id] answers: merge.status's answer, with whether the rebase-merge host action,
 * which the block writes need, is on (project.info's host_actions), false when flai cannot say.
 */
export type MergeView = MergeStatus & { enabled: boolean };

/** merge.file's answer (Go's hostapi.MergeFile): the file as upgrade.file answers one, with the story. */
export type MergeFile = UpgradeFile & { story: string };

/**
 * merge.block's answer to restore and approve: the decision recorded, with the story and the files
 * staged in its worktree once every file was approved, for its next sync to continue the rebase.
 */
export type MergeDecision = BlockRecord & { story: string; staged: string[] };

/** merge.block's answer to say: the message added and the block's conversation, with the story. */
export type MergeSaid = UpgradeSaid & { story: string };

/** What POST /api/merge/[id]/block answers: the action, flai's answer, and the file and the status after it. */
export type MergeBlockDone =
	| {
			action: Exclude<BlockAction, 'say'>;
			data: MergeDecision;
			file: MergeFile;
			status: MergeStatus;
	  }
	| { action: 'say'; data: MergeSaid; file: MergeFile; status: MergeStatus };

/** The host action merge.block runs under (Go's hostapi.ActionRebaseMerge). */
export const MERGE_ACTION = 'rebase-merge';

/** Whether the story has a rebase merge open. */
export function mergeOpen<S extends MergeStatus>(s: S): s is S & { merge: RebaseStatus } {
	return s.merge !== null;
}

/** How many blocks of the open merge, across its files, are open and wait for the operator; 0 with none. */
export function openBlocks(s: MergeStatus): number {
	return s.merge?.block_counts.open ?? 0;
}

/** The paths of the merge's files with a block open, in the merge's order; none with no merge. */
export function waitingFiles(s: MergeStatus): string[] {
	return (s.merge?.files ?? []).filter((f) => f.block_counts.open > 0).map((f) => f.path);
}
