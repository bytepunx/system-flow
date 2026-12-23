import { describe, expect, it } from 'vitest';
import { mergeOpen, openBlocks, waitingFiles, type MergeStatus, type RebaseStatus } from './merge';
import type { UpgradeFileStatus } from './upgrade';

// The merge page's model (S-1028): whether a story's rebase merge is open, and the blocks that wait
// for the operator across its files, from merge.status's answer.

const file = (path: string, open: number, merged = 0): UpgradeFileStatus => ({
	path,
	class: 'conflict',
	status: 'pending',
	counts: { conflict: 2 },
	block_counts: { open, merged }
});

const merge = (files: UpgradeFileStatus[]): RebaseStatus => ({
	session: null,
	rebase: {
		story: 'S-0042',
		worktree: '.flai-cache/worktrees/S-0042',
		branch: 'story/S-0042',
		main: 'aaaaaaa',
		replayed: 'bbbbbbb',
		round: 1,
		started_by: 'alex',
		started_at: '2026-12-22T10:00:00Z',
		stopped_at: '2026-12-22T10:00:00Z',
		files: files.map((f) => ({
			path: f.path,
			class: 'conflict',
			status: 'pending',
			has_base: true
		}))
	},
	files,
	pending: files.length,
	approved: 0,
	block_counts: {
		open: files.reduce((n, f) => n + f.block_counts.open, 0),
		merged: files.reduce((n, f) => n + f.block_counts.merged, 0)
	}
});

const none: MergeStatus = { story: 'S-0042', merge: null };
const open: MergeStatus = {
	story: 'S-0042',
	merge: merge([file('flai/cmd/root.go', 2), file('go.mod', 0, 1), file('README.md', 1, 1)])
};

describe('mergeOpen', () => {
	it('is true while the story has a merge open, and false with none', () => {
		expect(mergeOpen(open)).toBe(true);
		expect(mergeOpen(none)).toBe(false);
	});
});

describe('openBlocks', () => {
	it("counts the merge's open blocks across its files, 0 with no merge", () => {
		expect(openBlocks(open)).toBe(3);
		expect(openBlocks({ story: 'S-0042', merge: merge([file('go.mod', 0, 2)]) })).toBe(0);
		expect(openBlocks(none)).toBe(0);
	});
});

describe('waitingFiles', () => {
	it("lists the files with a block open in the merge's order, none with no merge", () => {
		expect(waitingFiles(open)).toEqual(['flai/cmd/root.go', 'README.md']);
		expect(waitingFiles(none)).toEqual([]);
	});
});
