// S-1020, S-1022: the Template upgrade page's file view shows the file in view with its path and
// approval, a legend of the six classes of line, and each line with its number, its class's icon
// named by the class's label, and its text in the class's colour. A run of a block's lines stays in
// the file, in its kind's colour while the block is open and gold once settled, with the block
// beneath it, whose actions reach onblock; a block no run holds stands at its place.
// S-1028: it names the merge's sides as its sides prop does, a template upgrade's by default.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createRawSnippet, flushSync, mount, unmount } from 'svelte';
import {
	CLASS_LOOK,
	LINE_CLASSES,
	STORY_SIDES,
	TEMPLATE_SIDES,
	type BlockKind,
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
const blocks = () => [...document.querySelectorAll<HTMLElement>('[data-testid="upgrade-block"]')];
const blockOf = (id: number) =>
	document.querySelector<HTMLElement>(`[data-testid="upgrade-block"][data-id="${id}"]`);
/** The lines on disk of a block's matched run, in the file. */
const runOf = (id: number) => [
	...document.querySelectorAll<HTMLElement>(`[data-line-class][data-block="${id}"]`)
];
const rowsOf = (el: HTMLElement) => [...el.querySelectorAll<HTMLElement>('[data-line-class]')];
const textOf = (row: HTMLElement) => row.querySelector('[data-text]')!.textContent;
const actionOf = (id: number, a: string) =>
	blockOf(id)!.querySelector<HTMLButtonElement>(`[data-action="${a}"]`)!;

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

// A block's write buttons, which the host action being off or a write under way disables.
const WRITES = '[data-action="restore"], [data-action="approve"]';

/** What the view draws in order: L<n> for a numbered line, B<id> for a block, else its text. */
const order = () => {
	const box = document.querySelector('[data-testid="upgrade-file-lines"]')!;
	return [...box.children].flatMap((c) => {
		const e = c as HTMLElement;
		if (e.dataset.testid === 'upgrade-block') return [`B${e.dataset.id}`];
		return rowsOf(e).map((r) => (r.dataset.number ? `L${r.dataset.number}` : textOf(r)));
	});
};

// Lets an action's promise settle and the block follow it.
const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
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
			expect(i.textContent!.trim()).toBe(TEMPLATE_SIDES.classes[i.dataset.legend as LineClass]);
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
			label: TEMPLATE_SIDES.classes[cls],
			title: TEMPLATE_SIDES.classes[cls],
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
		const [dropped] = runOf(2);
		expect(dropped.dataset.number).toBeUndefined();
		expect(dropped.querySelector('[data-gutter]')!.textContent).toBe('');
	});

	it('marks a moved template line as moved, in words with a title', () => {
		show({ file: MIXED });
		const moved = lineAt(2)!.querySelector<HTMLElement>('[data-moved]')!;
		expect(moved.textContent).toBe('moved');
		expect(moved.title).toBe(
			'Moved: the project holds this template line at another place; it is shown where the new template has it'
		);
		expect(lineAt(1)!.querySelector('[data-moved]')).toBeNull();
	});

	it("names a story's sides in the legend, the lines, the moved mark, and the blocks, in the same colours", () => {
		show({ file: MIXED, sides: STORY_SIDES });
		const legend = [...document.querySelectorAll<HTMLElement>('[data-legend]')];
		expect(legend.map((i) => i.textContent!.trim())).toEqual([
			'From main, unchanged by the story',
			"The story's, kept",
			"The story's, dropped by the merge",
			"Main's, dropped by the merge",
			'A conflict no one has settled',
			'In a block that has a decision'
		]);
		for (const i of legend) {
			const l = CLASS_LOOK[i.dataset.legend as LineClass];
			expect(i.querySelector('[data-swatch]')!.classList.contains(l.bg)).toBe(true);
		}
		expect(look(lineAt(1)!)).toMatchObject({
			class: 'template',
			border: true,
			icon: 'template',
			label: 'From main, unchanged by the story',
			title: 'From main, unchanged by the story'
		});
		expect(look(lineAt(3)!).label).toBe("The story's, kept");
		expect(lineAt(2)!.querySelector<HTMLElement>('[data-moved]')!.title).toBe(STORY_SIDES.moved);
		const title = (id: number) => blockOf(id)!.querySelector('[data-kind-title]')!.textContent;
		expect(title(2)).toBe("The story's lines the merge dropped");
		expect(title(3)).toBe("Main's lines the merge dropped");
		const labels = [...blockOf(1)!.querySelectorAll('[data-version-label]')].map(
			(l) => l.textContent
		);
		expect(labels).toEqual(['Base, as main and the story last shared it', "Main's", "The story's"]);
	});

	it('draws each block beneath its run of lines, or where it was dropped', () => {
		show({ file: MIXED });
		expect(order()).toEqual([
			'L1',
			'L2',
			'L3',
			'L4',
			'L5',
			'B1',
			'Squash on merge.',
			'B2',
			'L6',
			'Push tags.',
			'B3'
		]);
	});

	it.each<[number, BlockKind]>([
		[1, 'conflict'],
		[2, 'project-dropped'],
		[3, 'template-dropped']
	])('keeps block %i’s lines in the file in its %s colour while it is open', (id, kind) => {
		show({ file: MIXED });
		const run = runOf(id);
		expect(run.length).toBeGreaterThan(0);
		for (const r of run)
			expect(look(r)).toMatchObject({ class: kind, border: true, textColour: true });
		const b = blockOf(id)!;
		expect(b.dataset.kind).toBe(kind);
		expect(b.dataset.class).toBe(kind);
		expect(b.dataset.decision).toBe('open');
		expect(b.classList.contains(CLASS_LOOK[kind].border)).toBe(true);
	});

	it('numbers a conflict’s template lines on disk; its block shows the three versions and the note', () => {
		const noted = MIXED.blocks.map((b) => (b.id === 1 ? { ...b, note: 'Both renamed it.' } : b));
		show({ file: { ...MIXED, blocks: noted } });
		expect(runOf(1).map((r) => [r.dataset.number, textOf(r)])).toEqual([
			['4', 'Branch per story.'],
			['5', 'Rebase before merge.']
		]);
		const b = blockOf(1)!;
		const versions = [...b.querySelectorAll<HTMLElement>('[data-version]')].map((v) => [
			v.dataset.version,
			[...v.querySelectorAll('[data-version-line]')].map((l) => l.textContent)
		]);
		expect(versions).toEqual([
			['base', ['Branch per task.']],
			['template', ['Branch per story.', 'Rebase before merge.']],
			['project', ['Branch per feature.']]
		]);
		expect(b.querySelector('[data-note]')!.textContent).toBe('Both renamed it.');
		// the block draws its versions, not the file's lines a second time
		expect(rowsOf(b)).toEqual([]);
	});

	it('turns a settled block and its lines gold, saying the decision and who made it', () => {
		const decide = (b: UpgradeBlock): UpgradeBlock => {
			if (b.id === 1) return { ...b, decision: 'approved', by: 'alex' };
			if (b.id === 2) return { ...b, decision: 'merged', by: 'merger', note: 'Kept as a rule.' };
			return b;
		};
		show({ file: { ...MIXED, blocks: MIXED.blocks.map(decide) } });
		for (const id of [1, 2]) {
			const b = blockOf(id)!;
			expect(b.dataset.class).toBe('settled');
			expect(b.classList.contains(CLASS_LOOK.settled.border)).toBe(true);
			const run = runOf(id);
			expect(run.length).toBeGreaterThan(0);
			for (const r of run)
				expect(look(r)).toMatchObject({ class: 'settled', icon: 'settled', textColour: true });
			// settled, it starts folded
			expect(b.querySelector('[data-toggle]')!.getAttribute('aria-expanded')).toBe('false');
		}
		const said = (id: number) => blockOf(id)!.querySelector('[data-decided]')!.textContent;
		expect(blockOf(1)!.dataset.kind).toBe('conflict');
		expect(said(1)).toBe('Approved by alex');
		expect(said(2)).toBe('Merged by merger');
		expect(blockOf(3)!.dataset.class).toBe('template-dropped');
		expect(runOf(3).map((r) => r.dataset.lineClass)).toEqual(['template-dropped']);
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
		expect(blockOf(1)!.dataset.class).toBe('settled');
		expect(runOf(1)).toEqual([]);
		expect(lineAt(2)!.dataset.lineClass).toBe('project');
	});

	it('shows a run on disk that no block holds line by line in its own class', () => {
		const lines: FileAnswer['lines'] = [
			{ number: 1, text: 'One.', class: 'template' },
			{ text: 'Gone.', class: 'template-dropped', block: 1 }
		];
		show({ file: file({ lines }) });
		expect(blocks()).toEqual([]);
		expect(order()).toEqual(['L1', 'Gone.']);
		expect(rowsOf(root())[1].dataset.lineClass).toBe('template-dropped');
	});

	it('shows a block’s conversation with the merger', () => {
		const talk = [
			{ author: 'alex', at: '2026-12-20T09:00:00Z', text: 'Why drop it?' },
			{ author: 'merger', at: '2026-12-20T09:01:00Z', text: 'The template merges instead.' }
		];
		const talked = MIXED.blocks.map((b) => (b.id === 2 ? { ...b, conversation: talk } : b));
		show({ file: { ...MIXED, blocks: talked } });
		const texts = (id: number) =>
			[...blockOf(id)!.querySelectorAll('[data-message-text]')].map((m) => m.textContent);
		expect(texts(2)).toEqual(['Why drop it?', 'The template merges instead.']);
		expect(blockOf(2)!.querySelector<HTMLElement>('[data-talk]')!.hidden).toBe(false);
		expect(texts(1)).toEqual([]);
	});

	it('gives each block’s actions to onblock with the block, and the header the file’s', async () => {
		const onblock = vi.fn(async () => {});
		const actions = createRawSnippet(() => ({ render: () => '<span data-accept>Accept</span>' }));
		show({ file: MIXED, actions, onblock });
		const header = document.querySelector('[data-testid="upgrade-file-actions"]')!;
		expect(header.querySelector('[data-accept]')).not.toBeNull();

		actionOf(2, 'restore').click();
		await settle();
		expect(onblock).toHaveBeenCalledExactlyOnceWith(MIXED.blocks[1], 'restore', undefined);
		actionOf(1, 'approve').click();
		await settle();
		expect(onblock).toHaveBeenLastCalledWith(MIXED.blocks[0], 'approve', undefined);

		actionOf(3, 'say').click();
		flushSync();
		const draft = blockOf(3)!.querySelector<HTMLTextAreaElement>('[data-talk-draft]')!;
		draft.value = 'Keep the tag push?';
		draft.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
		blockOf(3)!.querySelector<HTMLButtonElement>('[data-talk-send]')!.click();
		await settle();
		expect(onblock).toHaveBeenLastCalledWith(MIXED.blocks[2], 'say', 'Keep the tag push?');
	});

	it('shows in the block what onblock rejects with, and refuses actions with no onblock', async () => {
		show({ file: MIXED, onblock: async () => Promise.reject(new Error('no block 2')) });
		actionOf(2, 'approve').click();
		await settle();
		expect(blockOf(2)!.querySelector('[data-error]')!.textContent).toBe('no block 2');

		show({ file: MIXED });
		expect(document.querySelector('[data-testid="upgrade-file-actions"]')).toBeNull();
		actionOf(1, 'restore').click();
		await settle();
		expect(blockOf(1)!.querySelector('[data-error]')!.textContent).toBe(
			'This view takes no block actions.'
		);
	});

	it('disables every block’s writes while the host action is off, naming it, or a write runs', () => {
		const writes = () =>
			blocks().flatMap((b) => [...b.querySelectorAll<HTMLButtonElement>(WRITES)]);
		show({ file: MIXED, hostActionOn: false });
		expect(writes()).toHaveLength(6);
		expect(writes().every((w) => w.disabled)).toBe(true);
		for (const b of blocks())
			expect(b.querySelector('[data-off] code')!.textContent).toBe('template-upgrade');

		show({ file: MIXED, busy: true });
		expect(writes().every((w) => w.disabled)).toBe(true);
		expect(document.querySelector('[data-off]')).toBeNull();

		show({ file: MIXED });
		expect(writes().every((w) => !w.disabled)).toBe(true);
	});

	it('keeps each block’s fold when the file is read again, keyed by its number', () => {
		const props = $state({ file: MIXED });
		if (c) unmount(c);
		c = mount(UpgradeFile, { target: document.body, props });
		flushSync();
		const toggle = () => blockOf(2)!.querySelector<HTMLButtonElement>('[data-toggle]')!;
		toggle().click();
		flushSync();
		expect(toggle().getAttribute('aria-expanded')).toBe('false');
		// a read of the file again answers a new object with the same blocks and a new line
		props.file = {
			...MIXED,
			lines: [{ number: 1, text: '# Git, again', class: 'template' }, ...MIXED.lines.slice(1)],
			blocks: MIXED.blocks.map((b) => ({ ...b }))
		};
		flushSync();
		expect(textOf(lineAt(1)!)).toBe('# Git, again');
		expect(toggle().getAttribute('aria-expanded')).toBe('false');
		expect(blockOf(1)!.querySelector('[data-toggle]')!.getAttribute('aria-expanded')).toBe('true');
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
