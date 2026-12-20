import { describe, expect, it } from 'vitest';
import CheckCheckIcon from '@lucide/svelte/icons/check-check';
import FileMinusIcon from '@lucide/svelte/icons/file-minus';
import LayoutTemplateIcon from '@lucide/svelte/icons/layout-template';
import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';
import UserMinusIcon from '@lucide/svelte/icons/user-minus';
import UserPenIcon from '@lucide/svelte/icons/user-pen';
import {
	CLASS_LOOK,
	LINE_CLASSES,
	allApproved,
	approvalCounts,
	blockClass,
	fileClasses,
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
		for (const decision of ['merged', 'restored', 'erased'] as const)
			expect(blockClass({ kind: 'conflict', decision })).toBe('settled');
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
		const erased = file({ block_counts: { open: 0, merged: 0, erased: 1 } });
		expect(fileClasses(erased)).toEqual(['settled']);
		expect(fileClasses(file({ counts: { settled: 3 } }))).toEqual(['settled']);
	});
});
