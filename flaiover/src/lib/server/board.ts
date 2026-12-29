// The board, as flai on the host lays it out (S-0073).
import type { Item, Repo } from './repo';
import type { TaskSummary } from '$lib/taskplan';
import type { Share } from '$lib/activity';
import type { MergeQueueState } from '$lib/components/MergeQueue.svelte';
import type { Lane, Move } from '$lib/lanes';
import type { LaneView } from '$lib/review';
import type {
	CardApproval,
	CardCloseOut,
	CardJob,
	CardLaneStep,
	CardMerge,
	CardRebase,
	StorySummary
} from '$lib/components/BoardCard.svelte';

export type Card = {
	id: string;
	type: Item['type'];
	title: string;
	nature: string;
	parent?: string;
	/** Title of the parent item, so a card can name its epic or story without a second request. */
	parent_title?: string;
	/** The epic a story is of, or a task's story is of (S-0869); absent on an epic and with no epic. */
	epic?: string;
	status: string;
	blocked: boolean;
	/** The reason of the item's open blocked interval (S-1067); absent when it is not blocked, and
	 * from an older flai, whose card has blocked alone. */
	blocked_reason?: string;
	/** The thread a story awaits the operator on, when flai serve blocked it so (S-1067); absent
	 * otherwise, and from an older flai. */
	awaiting_thread?: string;
	/** A story an agent wrote that the operator has not yet finalized (S-0201); absent otherwise. */
	draft?: boolean;
	/** A done card flai keeps only because its release looks pending (S-0087); absent otherwise. */
	archived?: boolean;
	entered_at: string;
	age_seconds: number;
	/** A story's tasks by state and its plan's layers (S-0176); absent when it has no tasks. */
	tasks?: TaskSummary;
	/** The shares in force on a story started on or freed by them (S-0338); absent when none. */
	shared?: Share[];
	/** The step of rebase and resolve the story is on (S-0867); absent when none. */
	rebase?: CardRebase;
	/** The story's open rebase merge (S-1028); absent when none is open. */
	merge?: CardMerge;
	/** An epic's stories by where they are (S-0870); absent when it has none. */
	stories?: StorySummary;
	/** A story's own close-out job while it runs (S-0874); absent when none runs. */
	closeout?: CardCloseOut;
	/** A story's running deploy (ADR-0357 §1); absent when none runs. */
	deploy?: CardJob;
	/** A story's running checks run (ADR-0357 §1); absent when none runs. */
	checks?: CardJob;
	/** The step of its state job a story in the validating lane is on (S-1013); absent otherwise. */
	lane_step?: CardLaneStep;
	/** An approved story's turn in the validating lane's line, from the board's lane, on its card in
	 * the state before the lane (S-1013); absent otherwise. */
	approval?: CardApproval;
};

export type Board = {
	/** The columns in the workflow's order, each with its kind and limit (ADR-0301 §2). */
	lanes: Lane[];
	/** The workflow's moves in its order, with who may make each and whether it needs a reason. */
	transitions: Move[];
	wip_limits: Record<string, number>;
	order: string[];
	writable: boolean;
	columns: Record<string, Card[]>;
	/** The merge queue beside the board (S-0398); absent from an older flai or when flai could not read it. */
	queue?: MergeQueueState;
	/** The validating lane (S-1013); absent where the workflow has none, and from an older flai. */
	lane?: LaneView;
};

/** A card as flai's board.get gives it (internal/workitem BoardCard). */
type FlaiCard = Omit<
	Card,
	| 'age_seconds'
	| 'tasks'
	| 'shared'
	| 'rebase'
	| 'merge'
	| 'stories'
	| 'closeout'
	| 'deploy'
	| 'checks'
	| 'lane_step'
	| 'approval'
> & {
	age_in_column_seconds: number;
	tasks?: TaskSummary | null;
	shared?: Share[] | null;
	rebase?: CardRebase | null;
	merge?: CardMerge | null;
	stories?: StorySummary | null;
	closeout?: CardCloseOut | null;
	deploy?: CardJob | null;
	checks?: CardJob | null;
	lane_step?: CardLaneStep | null;
};
type FlaiBoard = {
	lanes: Lane[] | null;
	transitions: Move[] | null;
	columns: Record<string, FlaiCard[] | null>;
	wip_limits: Record<string, number>;
	order: string[] | null;
	queue?: MergeQueueState | null;
	lane?: LaneView | null;
};

/**
 * The board is flai's: its lanes, the moves between them, limits, pull order, and the order of the
 * ordered lanes come from board.get over the channel (S-0073, S-0753), the same code as flai board.
 * Age is counted from entered_at here so that `now` means the same thing it always did to callers
 * and tests. The validating lane, where the workflow has one, is passed on as board.get gives it,
 * and each approved story in its line carries its turn on its card in the state before the lane, so
 * that the card can say it (S-1013).
 */
export async function board(repo: Repo, now = new Date()): Promise<Board> {
	// Kept until flai says a file changed, like everything else asked: the board's one moving part,
	// a card's age, is counted here from entered_at.
	const b = await repo.boardView<FlaiBoard>();
	const lanes = b.lanes ?? [];
	const columns: Record<string, Card[]> = Object.fromEntries(lanes.map((l) => [l.name, []]));
	const lane = b.lane ?? undefined;
	const turns = new Map((lane?.line ?? []).map((t) => [t.story, t]));
	// an approved story's turn, on its card while it waits in the state before the lane
	const approval = (c: FlaiCard): { approval?: CardApproval } => {
		const t = lane && c.type === 'story' && c.status === lane.approve ? turns.get(c.id) : undefined;
		if (!lane || !t) return {};
		const reasons = t.reasons?.length ? { reasons: t.reasons } : {};
		const { by, at } = t.approved;
		return {
			approval: { lane: lane.state, by, at, place: t.place, eligible: t.eligible, ...reasons }
		};
	};
	for (const [state, cards] of Object.entries(b.columns ?? {})) {
		columns[state] = (cards ?? []).map((c) => ({
			id: c.id,
			type: c.type,
			title: c.title,
			nature: c.nature,
			parent: c.parent || undefined,
			parent_title: c.parent_title || undefined,
			...(c.epic ? { epic: c.epic } : {}),
			status: c.status,
			blocked: c.blocked,
			...(c.blocked && c.blocked_reason ? { blocked_reason: c.blocked_reason } : {}),
			...(c.blocked && c.awaiting_thread ? { awaiting_thread: c.awaiting_thread } : {}),
			...(c.draft ? { draft: true } : {}),
			...(c.archived ? { archived: true } : {}),
			entered_at: c.entered_at,
			age_seconds: Math.max(0, Math.round((now.getTime() - Date.parse(c.entered_at)) / 1000)),
			...(c.tasks ? { tasks: c.tasks } : {}),
			...(c.shared?.length ? { shared: c.shared } : {}),
			...(c.rebase ? { rebase: c.rebase } : {}),
			...(c.merge ? { merge: c.merge } : {}),
			...(c.stories ? { stories: c.stories } : {}),
			...(c.closeout ? { closeout: c.closeout } : {}),
			...(c.deploy ? { deploy: c.deploy } : {}),
			...(c.checks ? { checks: c.checks } : {}),
			...(c.lane_step ? { lane_step: c.lane_step } : {}),
			...approval(c)
		}));
	}
	return {
		lanes,
		transitions: b.transitions ?? [],
		wip_limits: b.wip_limits,
		order: b.order ?? [],
		// flai on the host does the writing (S-0075): a board that could be read can be written.
		writable: true,
		columns,
		...(b.queue ? { queue: b.queue } : {}),
		...(lane ? { lane } : {})
	};
}
