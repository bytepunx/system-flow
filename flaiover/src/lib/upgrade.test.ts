import { describe, expect, it } from 'vitest';
import CheckCheckIcon from '@lucide/svelte/icons/check-check';
import FileMinusIcon from '@lucide/svelte/icons/file-minus';
import LayoutTemplateIcon from '@lucide/svelte/icons/layout-template';
import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';
import UserMinusIcon from '@lucide/svelte/icons/user-minus';
import UserPenIcon from '@lucide/svelte/icons/user-pen';
import {
	CLASS_LOOK,
	DECISION_TITLE,
	KIND_TITLE,
	LINE_CLASSES,
	allApproved,
	allSettled,
	decided,
	approvalCounts,
	BLOCK_ACTIONS,
	blockChoices,
	blockClass,
	fileClasses,
	type BlockKind,
	type UpgradeBlock,
	type UpgradeFileStatus
} from './upgrade';

const file = (over: Partial<UpgradeFileStatus> = {}): UpgradeFileStatus => ({
	path: 'CLAUDE.md',
	class: 'merge',
	status: 'pending',
	counts: {},
	block_counts: { open: 0, merged: 0 },
	...over
});

describe('each class of line (ADR-0398 §3)', () => {
	it('lists the six classes in the ADR order', () => {
		expect(LINE_CLASSES).toEqual([
			'template',
			'project',
			'project-dropped',
			'template-dropped',
			'conflict',
			'settled'
		]);
	});

	it('has the Lucide icon the ADR names', () => {
		expect(Object.fromEntries(LINE_CLASSES.map((c) => [c, CLASS_LOOK[c].icon]))).toEqual({
			template: LayoutTemplateIcon,
			project: UserPenIcon,
			'project-dropped': UserMinusIcon,
			'template-dropped': FileMinusIcon,
			conflict: TriangleAlertIcon,
			settled: CheckCheckIcon
		});
	});

	it('has its own colour token, written out whole as text, border, and fill classes', () => {
		for (const c of LINE_CLASSES) {
			const look = CLASS_LOOK[c];
			expect(look.token).toBe(`upgrade-${c}`);
			expect(look.text).toBe(`text-upgrade-${c}`);
			expect(look.border).toBe(`border-upgrade-${c}`);
			expect(look.bg).toBe(`bg-upgrade-${c}`);
			expect(look.label).not.toBe('');
		}
		const labels = new Set(LINE_CLASSES.map((c) => CLASS_LOOK[c].label));
		expect(labels.size).toBe(LINE_CLASSES.length);
	});
});

describe('blockClass', () => {
	it('shows an open block in its kind and a decided one as settled', () => {
		expect(blockClass({ kind: 'conflict', decision: 'open' })).toBe('conflict');
		expect(blockClass({ kind: 'project-dropped', decision: 'open' })).toBe('project-dropped');
		expect(blockClass({ kind: 'template-dropped', decision: 'open' })).toBe('template-dropped');
		for (const decision of ['merged', 'restored', 'approved'] as const)
			expect(blockClass({ kind: 'conflict', decision })).toBe('settled');
	});

	it('takes a block as upgrade.file answers it, with its conversation', () => {
		const b: UpgradeBlock = {
			id: 2,
			kind: 'project-dropped',
			after: 4,
			base: ['old'],
			template: [],
			project: ['ours'],
			hash: 'cafe',
			decision: 'approved',
			note: 'approved as it is on disk by alex',
			by: 'alex',
			at: '2026-12-20T10:00:00Z',
			conversation: [{ author: 'alex', at: '2026-12-20T09:59:00Z', text: 'why drop it?' }]
		};
		expect(blockClass(b)).toBe('settled');
	});
});

describe('blockChoices (S-1022)', () => {
	const KINDS: BlockKind[] = ['project-dropped', 'template-dropped', 'conflict'];

	it("offers each kind upgrade.block's three actions, as it takes them, in the order shown", () => {
		expect(BLOCK_ACTIONS).toEqual(['restore', 'approve', 'say']);
		for (const k of KINDS) expect(blockChoices(k).map((c) => c.action)).toEqual(BLOCK_ACTIONS);
	});

	it('names Approve merge for a conflict and Approve erasure for a dropped block', () => {
		const labels = (k: BlockKind) => blockChoices(k).map((c) => c.label);
		expect(labels('project-dropped')).toEqual(['Restore original', 'Approve erasure', 'Discuss']);
		expect(labels('template-dropped')).toEqual(['Restore original', 'Approve erasure', 'Discuss']);
		expect(labels('conflict')).toEqual(['Restore original', 'Approve merge', 'Discuss']);
	});

	it("says whose lines Restore original puts back: the template's for a template-dropped block", () => {
		const restore = (k: BlockKind) => blockChoices(k)[0].hint;
		expect(restore('template-dropped')).toContain("the new template's");
		expect(restore('project-dropped')).toContain("the project's");
		expect(restore('conflict')).toContain("the project's");
		for (const k of KINDS) for (const c of blockChoices(k)) expect(c.hint).not.toBe('');
	});
});

describe('approvalCounts and allApproved', () => {
	it('counts pending and approved files', () => {
		expect(approvalCounts([])).toEqual({ pending: 0, approved: 0 });
		expect(
			approvalCounts([
				file(),
				file({ path: 'a', status: 'approved' }),
				file({ path: 'b', status: 'approved' })
			])
		).toEqual({ pending: 1, approved: 2 });
	});

	it('enables Finish only once every file is approved, never with no session', () => {
		expect(allApproved(null)).toBe(false);
		expect(allApproved({ files: [file({ status: 'approved' }), file()] })).toBe(false);
		const done = [file({ status: 'approved' }), file({ status: 'approved' })];
		expect(allApproved({ files: done })).toBe(true);
	});
});

describe('fileClasses', () => {
	it('names each class flai counts a line of, in the ADR order', () => {
		expect(fileClasses(file({ counts: { conflict: 2, template: 10, project: 0 } }))).toEqual([
			'template',
			'conflict'
		]);
		expect(fileClasses(file())).toEqual([]);
	});

	it('adds settled when a block has a decision, and not for open blocks alone', () => {
		const open = file({ counts: { project: 1 }, block_counts: { open: 2, merged: 0 } });
		expect(fileClasses(open)).toEqual(['project']);
		const merged = file({ counts: { project: 1 }, block_counts: { open: 1, merged: 1 } });
		expect(fileClasses(merged)).toEqual(['project', 'settled']);
		const approved = file({ block_counts: { open: 0, merged: 0, approved: 1 } });
		expect(fileClasses(approved)).toEqual(['settled']);
		const restored = file({ block_counts: { open: 0, merged: 0, restored: 1 } });
		expect(fileClasses(restored)).toEqual(['settled']);
		expect(fileClasses(file({ counts: { settled: 3 } }))).toEqual(['settled']);
	});
});

describe('allSettled (S-1022)', () => {
	it('says a file with blocks, none of them open, is all settled', () => {
		const counts = (block_counts: UpgradeFileStatus['block_counts']) =>
			allSettled(file({ block_counts }));
		expect(counts({ open: 0, merged: 2 })).toBe(true);
		expect(counts({ open: 0, merged: 0, restored: 1, approved: 1 })).toBe(true);
	});

	it('says no file with an open block, nor one with no blocks, is all settled', () => {
		const counts = (block_counts: UpgradeFileStatus['block_counts']) =>
			allSettled(file({ block_counts }));
		expect(counts({ open: 1, merged: 3, approved: 2 })).toBe(false);
		expect(counts({ open: 0, merged: 0 })).toBe(false);
		expect(counts({ open: 0, merged: 0, approved: 0 })).toBe(false);
	});
});

describe('a block in words (S-1022)', () => {
	it('names each kind and each decision', () => {
		expect(Object.keys(KIND_TITLE).sort()).toEqual([
			'conflict',
			'project-dropped',
			'template-dropped'
		]);
		expect(DECISION_TITLE).toEqual({
			open: 'Open',
			merged: 'Merged',
			restored: 'Restored',
			approved: 'Approved'
		});
	});

	it('says who made a decision when the block says', () => {
		expect(decided({ decision: 'open' })).toBe('Open');
		expect(decided({ decision: 'merged', by: 'merger' })).toBe('Merged by merger');
		expect(decided({ decision: 'approved', by: 'alex' })).toBe('Approved by alex');
	});
});
