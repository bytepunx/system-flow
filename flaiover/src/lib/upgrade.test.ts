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
	LINE_CLASSES,
	STORY_SIDES,
	TEMPLATE_SIDES,
	allApproved,
	allSettled,
	decided,
	approvalCounts,
	BLOCK_ACTIONS,
	blockChoices,
	blockClass,
	fileClasses,
	type BlockKind,
	type MergeSides,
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
		}
	});
});

describe('the words for the sides of a merge (S-1028)', () => {
	const BOTH: [string, MergeSides][] = [
		['a template upgrade', TEMPLATE_SIDES],
		["a story's rebase merge", STORY_SIDES]
	];
	/** Every word a side's labels hold. */
	const wordsOf = (s: MergeSides) => [
		...Object.values(s.classes),
		...Object.values(s.kinds),
		...Object.values(s.versions),
		...Object.values(s.whose),
		s.files,
		s.moved
	];

	it.each(BOTH)('names each class of line, kind, and version for %s, each its own', (_, sides) => {
		const classes = LINE_CLASSES.map((c) => sides.classes[c]);
		expect(new Set(classes).size).toBe(LINE_CLASSES.length);
		expect(Object.keys(sides.kinds).sort()).toEqual([
			'conflict',
			'project-dropped',
			'template-dropped'
		]);
		expect(Object.keys(sides.versions)).toEqual(['base', 'template', 'project']);
		for (const w of wordsOf(sides)) expect(w).not.toBe('');
	});

	it("names a template upgrade's sides the new template and the project, as the Upgrade page does", () => {
		expect(TEMPLATE_SIDES.classes).toEqual({
			template: 'From the new template, unchanged by the project',
			project: "The project's, kept",
			'project-dropped': "The project's, dropped by the merge",
			'template-dropped': "The new template's, dropped by the merge",
			conflict: 'A conflict no one has settled',
			settled: 'In a block that has a decision'
		});
		expect(TEMPLATE_SIDES.kinds).toEqual({
			conflict: 'Conflict: both sides changed this section',
			'project-dropped': "The project's lines the merge dropped",
			'template-dropped': "The new template's lines the merge dropped"
		});
		expect(TEMPLATE_SIDES.versions).toEqual({
			base: 'Base, as the template was',
			template: "The new template's",
			project: "The project's"
		});
		expect(TEMPLATE_SIDES.files).toBe("The upgrade's files");
	});

	it("names a story's sides main, on the template side, and the story, on the project side (ADR-0400 §2)", () => {
		expect(STORY_SIDES.classes).toEqual({
			template: 'From main, unchanged by the story',
			project: "The story's, kept",
			'project-dropped': "The story's, dropped by the merge",
			'template-dropped': "Main's, dropped by the merge",
			conflict: 'A conflict no one has settled',
			settled: 'In a block that has a decision'
		});
		expect(STORY_SIDES.kinds).toEqual({
			conflict: 'Conflict: both sides changed this section',
			'project-dropped': "The story's lines the merge dropped",
			'template-dropped': "Main's lines the merge dropped"
		});
		expect(STORY_SIDES.versions).toEqual({
			base: 'Base, as main and the story last shared it',
			template: "Main's",
			project: "The story's"
		});
		expect(STORY_SIDES.whose).toEqual({ template: "main's", project: "the story's" });
		expect(STORY_SIDES.files).toBe("The merge's files");
		for (const w of wordsOf(STORY_SIDES)) expect(w).not.toMatch(/template|project/i);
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

	it('names whose lines Restore original puts back as the sides given name them, the actions unchanged', () => {
		const restore = (k: BlockKind) => blockChoices(k, STORY_SIDES)[0].hint;
		expect(restore('template-dropped')).toBe(
			"Put main's lines back in the file, settling the block"
		);
		expect(restore('project-dropped')).toContain("the story's");
		expect(restore('conflict')).toContain("the story's");
		for (const k of KINDS) {
			const story = blockChoices(k, STORY_SIDES);
			expect(story.map((c) => [c.action, c.label])).toEqual(
				blockChoices(k).map((c) => [c.action, c.label])
			);
		}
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
	it('names each decision', () => {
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
