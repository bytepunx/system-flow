// S-1020: the Template upgrade page's file view shows the file in view with its path and approval,
// a legend of the six classes of line, and each line with its number, its class's icon named by
// the class's label, and its text in the class's colour; each block stands at its place in its
// class, gold once decided: the lines the merge dropped, or a conflict's template lines with the
// project's under them.
import { afterEach, describe, expect, it } from 'vitest';
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import {
	CLASS_LOOK,
	LINE_CLASSES,
	type LineClass,
	type UpgradeBlock,
	type UpgradeFile as FileAnswer
} from '$lib/upgrade';
import UpgradeFile from './UpgradeFile.svelte';

type BlockOver = Partial<UpgradeBlock> & Pick<UpgradeBlock, 'id' | 'kind'>;

const block = (over: BlockOver): UpgradeBlock => ({
	after: 0,
	base: [],
	template: [],
	project: [],
	hash: `h${over.id}`,
	decision: 'open',
	conversation: [],
	...over
});

const file = (over: Partial<FileAnswer> = {}): FileAnswer => ({
	path: 'design/conventions/git.md',
	class: 'merge',
	status: 'pending',
	counts: {},
	block_counts: { open: 0, merged: 0 },
	blocks: [],
	stale: [],
	lines: [],
	...over
});

// A file as flai upgrade start left it: a template line, a moved one, a project line, a conflict
// whose template lines stay on disk, and a run each of the project's and the template's lines
// that the merge dropped.
const MIXED = file({
	counts: { template: 3, project: 1, conflict: 2, 'project-dropped': 1, 'template-dropped': 1 },
	block_counts: { open: 3, merged: 0 },
	lines: [
		{ number: 1, text: '# Git', class: 'template' },
		{ number: 2, text: '  Commit small, often, and alone.', class: 'template', moved: true },
		{ number: 3, text: 'Sign every commit.', class: 'project' },
		{ number: 4, text: 'Branch per story.', class: 'conflict', block: 1 },
		{ number: 5, text: 'Rebase before merge.', class: 'conflict', block: 1 },
		{ text: 'Squash on merge.', class: 'project-dropped', block: 2 },
		{ number: 6, text: 'Tag releases.', class: 'template' },
		{ text: 'Push tags.', class: 'template-dropped', block: 3 }
	],
	blocks: [
		block({
			id: 1,
			kind: 'conflict',
			after: 3,
			base: ['Branch per task.'],
			template: ['Branch per story.', 'Rebase before merge.'],
			project: ['Branch per feature.']
		}),
		block({ id: 2, kind: 'project-dropped', after: 5, project: ['Squash on merge.'] }),
		block({ id: 3, kind: 'template-dropped', after: 6, template: ['Push tags.'] })
	]
});

const root = () => document.querySelector('[data-testid="upgrade-file"]') as HTMLElement;
const status = () => document.querySelector('[data-testid="upgrade-file-status"]') as HTMLElement;
const lineAt = (n: number) =>
	document.querySelector<HTMLElement>(`[data-testid="upgrade-file-lines"] [data-number="${n}"]`);
const blockOf = (id: number) => document.querySelector<HTMLElement>(`[data-block="${id}"]`);
const rowsOf = (el: HTMLElement) => [...el.querySelectorAll<HTMLElement>('[data-line-class]')];
const textOf = (row: HTMLElement) => row.querySelector('[data-text]')!.textContent;
const sidesOf = (el: HTMLElement) =>
	[...el.querySelectorAll<HTMLElement>('[data-side]')].map((s) => s.dataset.side);

/** What a line row says of itself: its class, its colours, its icon and its name, its text. */
const look = (row: HTMLElement) => {
	const cls = row.dataset.lineClass as LineClass;
	const icon = row.querySelector<HTMLElement>('[data-icon]')!;
	const text = row.querySelector<HTMLElement>('[data-text]')!;
	return {
		class: cls,
		border: row.classList.contains(CLASS_LOOK[cls].border),
		icon: icon.dataset.icon,
		iconColour: icon.classList.contains(CLASS_LOOK[cls].text),
		role: icon.getAttribute('role'),
		label: icon.getAttribute('aria-label'),
		title: icon.title,
		drawn: !!icon.querySelector('svg'),
		text: text.textContent,
		textColour: text.classList.contains(CLASS_LOOK[cls].text)
	};
};

/** The view's rows in order: L<n> for a numbered line, B<id> for a block, else a line's text. */
const order = () => {
	const shown = document.querySelector('[data-testid="upgrade-file-lines"] > div')!;
	return [...shown.children].map((c) => {
		const e = c as HTMLElement;
		if (e.dataset.block) return `B${e.dataset.block}`;
		return e.dataset.number ? `L${e.dataset.number}` : textOf(e);
	});
};

describe('UpgradeFile (S-1020)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		document.body.innerHTML = '';
	});
	const show = (props: Record<string, unknown>) => {
		if (c) unmount(c);
		c = mount(UpgradeFile, { target: document.body, props: props as never });
		flushSync();
	};

	it('heads the view with the path and the approval, pending or approved by whom and when', () => {
		show({ file: MIXED });
		const path = document.querySelector('[data-testid="upgrade-file-path"]')!;
		expect(root().dataset.path).toBe('design/conventions/git.md');
		expect(path.textContent!.trim()).toBe('design/conventions/git.md');
		expect(status().dataset.status).toBe('pending');
		expect(status().textContent!.trim()).toBe('Pending');
		expect(status().querySelector('svg')!.classList.contains('text-warn')).toBe(true);

		const at = '2026-12-19T20:14:02Z';
		show({ file: file({ status: 'approved', approved_by: 'alex', approved_at: at }) });
		expect(status().dataset.status).toBe('approved');
		expect(status().textContent!.trim()).toBe(`Approved by alex at ${at}`);
		expect(status().querySelector('svg')!.classList.contains('text-good')).toBe(true);
	});

	it('lists the six classes in a legend with each one’s swatch, icon, and label', () => {
		show({ file: MIXED });
		const legend = document.querySelector('[data-testid="upgrade-legend"]')!;
		const items = [...legend.querySelectorAll<HTMLElement>('[data-legend]')];
		expect(items.map((i) => i.dataset.legend)).toEqual([...LINE_CLASSES]);
		for (const i of items) {
			const l = CLASS_LOOK[i.dataset.legend as LineClass];
			expect(i.querySelector('[data-swatch]')!.classList.contains(l.bg)).toBe(true);
			expect(i.querySelector('svg')!.classList.contains(l.text)).toBe(true);
			expect(i.textContent!.trim()).toBe(l.label);
		}
	});

	it.each([...LINE_CLASSES])('shows a %s line in its colour with its icon', (cls) => {
		// a settled line is one in a decided block: the lines on disk never carry the class
		const kind = cls === 'settled' ? 'conflict' : cls;
		const inBlock = kind !== 'template' && kind !== 'project';
		const dropped = kind === 'project-dropped' || kind === 'template-dropped';
		const theirs = kind === 'project-dropped';
		const b = block({
			id: 1,
			kind: kind as UpgradeBlock['kind'],
			template: theirs ? [] : ['a line'],
			project: theirs ? ['a line'] : ['the project’s'],
			decision: cls === 'settled' ? 'approved' : 'open'
		});
		const line = {
			number: dropped ? undefined : 1,
			text: 'a line',
			class: kind as LineClass,
			block: inBlock ? 1 : undefined
		};
		show({ file: file({ lines: [line], blocks: inBlock ? [b] : [] }) });
		const row = rowsOf(root()).find((r) => textOf(r) === 'a line')!;
		expect(look(row)).toEqual({
			class: cls,
			border: true,
			icon: cls,
			iconColour: true,
			role: 'img',
			label: CLASS_LOOK[cls].label,
			title: CLASS_LOOK[cls].label,
			drawn: true,
			text: 'a line',
			textColour: true
		});
		expect(row.dataset.number).toBe(dropped ? undefined : '1');
	});

	it('numbers the lines on disk, keeps their whitespace, and leaves a dropped one blank', () => {
		show({ file: MIXED });
		const text = lineAt(2)!.querySelector('[data-text]')!;
		expect(lineAt(2)!.querySelector('[data-gutter]')!.textContent).toBe('2');
		expect(text.textContent).toBe('  Commit small, often, and alone.');
		expect(text.classList.contains('whitespace-pre')).toBe(true);
		const dropped = rowsOf(blockOf(2)!)[0];
		expect(dropped.dataset.number).toBeUndefined();
		expect(dropped.querySelector('[data-gutter]')!.textContent).toBe('');
	});

	it('marks a moved template line as moved, in words with a title', () => {
		show({ file: MIXED });
		const moved = lineAt(2)!.querySelector<HTMLElement>('[data-moved]')!;
		expect(moved.textContent).toBe('moved');
		expect(moved.title).toMatch(/^Moved: /);
		expect(lineAt(1)!.querySelector('[data-moved]')).toBeNull();
	});

	it('shows each block at its place: a conflict at its lines, a run where it was dropped', () => {
		show({ file: MIXED });
		expect(order()).toEqual(['L1', 'L2', 'L3', 'B1', 'B2', 'L6', 'B3']);
	});

	it('shows a conflict’s template lines on disk, numbered, and the project’s below', () => {
		show({ file: MIXED });
		const b = blockOf(1)!;
		expect(b.dataset.blockKind).toBe('conflict');
		expect(b.dataset.blockClass).toBe('conflict');
		expect(b.dataset.decision).toBe('open');
		expect(b.classList.contains(CLASS_LOOK.conflict.border)).toBe(true);
		expect(b.getAttribute('role')).toBe('group');
		expect(b.getAttribute('aria-label')).toBe(
			'Block 1: Conflict: both sides changed this section, open'
		);
		expect(sidesOf(b)).toEqual(["The new template's, on disk", "The project's, not on disk"]);
		const shown = rowsOf(b).map((r) => [r.dataset.number, textOf(r), r.dataset.lineClass]);
		expect(shown).toEqual([
			['4', 'Branch per story.', 'conflict'],
			['5', 'Rebase before merge.', 'conflict'],
			[undefined, 'Branch per feature.', 'conflict']
		]);
		const head = b.querySelector('[data-block-head] [role="img"]')!;
		expect(head.getAttribute('aria-label')).toBe(CLASS_LOOK.conflict.label);
	});

	it('shows the dropped project lines in deep pink and the dropped template lines in red', () => {
		show({ file: MIXED });
		const pink = blockOf(2)!;
		expect(pink.dataset.blockClass).toBe('project-dropped');
		expect(pink.classList.contains(CLASS_LOOK['project-dropped'].border)).toBe(true);
		expect(sidesOf(pink)).toEqual(["The project's, dropped"]);
		expect(rowsOf(pink).map((r) => [textOf(r), r.dataset.lineClass])).toEqual([
			['Squash on merge.', 'project-dropped']
		]);
		const red = blockOf(3)!;
		expect(red.dataset.blockClass).toBe('template-dropped');
		expect(red.classList.contains(CLASS_LOOK['template-dropped'].border)).toBe(true);
		expect(sidesOf(red)).toEqual(["The new template's, dropped"]);
		expect(rowsOf(red).map((r) => [textOf(r), r.dataset.lineClass])).toEqual([
			['Push tags.', 'template-dropped']
		]);
	});

	it('turns a decided block gold, saying the decision, who made it, and the note', () => {
		const decide = (b: UpgradeBlock): UpgradeBlock => {
			if (b.id === 1) return { ...b, decision: 'approved', by: 'alex' };
			if (b.id === 2) return { ...b, decision: 'merged', by: 'merger', note: 'Kept as a rule.' };
			return b;
		};
		show({ file: { ...MIXED, blocks: MIXED.blocks.map(decide) } });
		for (const id of [1, 2]) {
			const b = blockOf(id)!;
			const head = b.querySelector('[data-block-head] [role="img"]')!;
			expect(b.dataset.blockClass).toBe('settled');
			expect(b.classList.contains(CLASS_LOOK.settled.border)).toBe(true);
			expect(head.getAttribute('aria-label')).toBe(CLASS_LOOK.settled.label);
			expect(rowsOf(b).every((r) => r.dataset.lineClass === 'settled')).toBe(true);
		}
		const said = (id: number, what: string) => blockOf(id)!.querySelector(what)!.textContent;
		expect(blockOf(1)!.dataset.blockKind).toBe('conflict');
		expect(said(1, '[data-decision-label]')).toBe('Approved by alex');
		expect(said(2, '[data-decision-label]')).toBe('Merged by merger');
		expect(said(2, '[data-block-note]')!.trim()).toBe('Kept as a rule.');
		expect(blockOf(3)!.dataset.blockClass).toBe('template-dropped');
	});

	it('stands a block no run on disk holds after its line, as flai upgrade start left it', () => {
		// the merger rewrote the conflict, so the disk holds a project line where it stood
		const merged = block({
			id: 1,
			kind: 'conflict',
			after: 1,
			template: ['Branch per story.'],
			project: ['Branch per feature.'],
			decision: 'merged',
			by: 'merger',
			note: 'Joined both.'
		});
		const lines: FileAnswer['lines'] = [
			{ number: 1, text: '# Git', class: 'template' },
			{ number: 2, text: 'Branch per feature and story.', class: 'project' },
			{ number: 3, text: 'Tag releases.', class: 'template' }
		];
		show({ file: file({ lines, blocks: [merged] }) });
		expect(order()).toEqual(['L1', 'B1', 'L2', 'L3']);
		const b = blockOf(1)!;
		expect(b.dataset.blockClass).toBe('settled');
		expect(sidesOf(b)).toEqual(["The new template's", "The project's, not on disk"]);
		expect(rowsOf(b).map(textOf)).toEqual(['Branch per story.', 'Branch per feature.']);
		expect(lineAt(2)!.dataset.lineClass).toBe('project');
	});

	it('shows a run on disk that no block holds line by line in its own class', () => {
		const lines: FileAnswer['lines'] = [
			{ number: 1, text: 'One.', class: 'template' },
			{ text: 'Gone.', class: 'template-dropped', block: 1 }
		];
		show({ file: file({ lines }) });
		expect(document.querySelector('[data-block]')).toBeNull();
		expect(order()).toEqual(['L1', 'Gone.']);
		expect(rowsOf(root())[1].dataset.lineClass).toBe('template-dropped');
	});

	it('leaves each block a place for its actions and the header one for the file’s', () => {
		show({ file: MIXED });
		expect(document.querySelector('[data-block-actions]')).toBeNull();
		expect(document.querySelector('[data-testid="upgrade-file-actions"]')).toBeNull();
		expect(document.querySelector('button')).toBeNull();

		const actions = createRawSnippet(() => ({ render: () => '<span data-accept>Accept</span>' }));
		const blockActions = createRawSnippet((b: () => UpgradeBlock) => ({
			render: () => `<span data-for>${b().id}</span>`
		}));
		show({ file: MIXED, actions, blockActions });
		const header = document.querySelector('[data-testid="upgrade-file-actions"]')!;
		expect(header.querySelector('[data-accept]')).not.toBeNull();
		const each = [...document.querySelectorAll('[data-block-actions] [data-for]')];
		expect(each.map((e) => e.textContent)).toEqual(['1', '2', '3']);
	});

	it('says when the file has no lines on disk, and how many decisions match no block', () => {
		const stale = {
			path: 'design/conventions/git.md',
			block: 4,
			kind: 'conflict' as const,
			hash: 'h',
			decision: 'merged' as const,
			note: 'n',
			by: 'merger',
			at: '2026-12-19T20:20:00Z'
		};
		const said = () => document.querySelector('[data-testid="upgrade-file-stale"]')!.textContent;
		const one = '1 recorded decision no longer matches a block of the file, and stands for none.';
		const two = '2 recorded decisions no longer match a block of the file, and stand for none.';
		show({ file: file({ stale: [stale] }) });
		expect(document.querySelector('[data-testid="upgrade-file-empty"]')).not.toBeNull();
		expect(said()!.trim()).toBe(one);
		show({ file: file({ stale: [stale, { ...stale, block: 5 }] }) });
		expect(said()!.trim()).toBe(two);
	});
});
