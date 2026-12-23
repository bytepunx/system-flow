// S-1020: the Template upgrade page's rail lists the session's files as a file explorer does, folders
// first and collapsible, each file with its approval in words and an icon and an icon per class of
// line it holds, named by the class's label; the file in view is current, choosing a file calls
// onselect, and the counts of pending and approved files head it. S-1028: it names the merge's
// sides as its sides prop does, a template upgrade's by default.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import {
	CLASS_LOOK,
	LINE_CLASSES,
	STORY_SIDES,
	TEMPLATE_SIDES,
	type UpgradeFileStatus
} from '$lib/upgrade';
import UpgradeRail from './UpgradeRail.svelte';

const file = (path: string, over: Partial<UpgradeFileStatus> = {}): UpgradeFileStatus => ({
	path,
	class: 'merge',
	status: 'pending',
	counts: { template: 3 },
	block_counts: { open: 0, merged: 0 },
	...over
});

const FILES: UpgradeFileStatus[] = [
	file('design/conventions/git.md', { status: 'approved', counts: { template: 4, project: 2 } }),
	file('CLAUDE.md', { counts: { template: 5, conflict: 2 }, block_counts: { open: 1, merged: 0 } }),
	file('design/conventions/code-quality.md'),
	file('.github/workflows/ci.yml', { class: 'add' }),
	file('design/README.md', { status: 'approved' })
];

const rail = () => document.querySelector('[data-testid="upgrade-rail"]') as HTMLElement;
const fileButton = (path: string) =>
	document.querySelector(`[data-upgrade-file="${path}"]`) as HTMLButtonElement | null;
const folder = (path: string) =>
	document.querySelector(`[data-upgrade-folder="${path}"]`) as HTMLButtonElement | null;
/** The names of a list's entries, folders and files, in their order. */
const names = (list: Element) =>
	[...list.children].map((li) => {
		const b = li.querySelector('button')!;
		return b.dataset.upgradeFolder ?? b.dataset.upgradeFile;
	});
const classIcons = (path: string) =>
	[...fileButton(path)!.querySelectorAll<HTMLElement>('[data-class]')].map((i) => ({
		class: i.dataset.class,
		label: i.getAttribute('aria-label'),
		title: i.title,
		role: i.getAttribute('role')
	}));
const press = (el: HTMLElement) => {
	el.click();
	flushSync();
};

describe('UpgradeRail (S-1020)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		document.body.innerHTML = '';
	});
	const show = (props: Record<string, unknown>) => {
		if (c) unmount(c);
		c = mount(UpgradeRail, { target: document.body, props: props as never });
		flushSync();
	};

	it('lays the files out as a tree by their paths, folders first, each by name', () => {
		show({ files: FILES });
		expect(names(rail().querySelector('ul')!)).toEqual(['.github', 'design', 'CLAUDE.md']);
		const design = folder('design')!.closest('li')!.querySelector('ul')!;
		expect(names(design)).toEqual(['design/conventions', 'design/README.md']);
		const conventions = folder('design/conventions')!.closest('li')!.querySelector('ul')!;
		expect(names(conventions)).toEqual([
			'design/conventions/code-quality.md',
			'design/conventions/git.md'
		]);
		// a folder and a file show their own names, the file its whole path as its title
		expect(folder('design/conventions')!.textContent).toContain('conventions');
		expect(folder('design/conventions')!.textContent).not.toContain('design/');
		expect(fileButton('design/conventions/git.md')!.textContent).toContain('git.md');
		expect(fileButton('design/conventions/git.md')!.title).toBe('design/conventions/git.md');
	});

	it('opens every folder at first and folds and unfolds one when pressed', () => {
		show({ files: FILES });
		const design = folder('design')!;
		expect(design.getAttribute('aria-expanded')).toBe('true');
		expect(fileButton('design/conventions/git.md')).not.toBeNull();

		press(design);
		expect(design.getAttribute('aria-expanded')).toBe('false');
		expect(fileButton('design/conventions/git.md')).toBeNull();
		expect(fileButton('design/README.md')).toBeNull();
		// the others stay as they were
		expect(fileButton('.github/workflows/ci.yml')).not.toBeNull();

		press(design);
		expect(design.getAttribute('aria-expanded')).toBe('true');
		expect(fileButton('design/conventions/git.md')).not.toBeNull();
	});

	it('says how many files below a folder are pending, so a folded one hides none unsaid', () => {
		show({ files: FILES });
		const pending = (path: string) =>
			folder(path)!.querySelector('[data-folder-pending]')?.textContent ?? null;
		expect(pending('design')).toBe('1 pending');
		expect(pending('design/conventions')).toBe('1 pending');
		expect(pending('.github')).toBe('1 pending');
		show({ files: [file('a/b.md', { status: 'approved' })] });
		expect(pending('a')).toBeNull();
	});

	it('shows each file pending or approved in words and an icon', () => {
		show({ files: FILES });
		const pending = fileButton('CLAUDE.md')!;
		expect(pending.dataset.status).toBe('pending');
		expect(pending.querySelector('[data-status-label]')!.textContent).toBe('Pending');
		expect(pending.querySelector('svg.lucide-circle-dashed')).not.toBeNull();

		const approved = fileButton('design/conventions/git.md')!;
		expect(approved.dataset.status).toBe('approved');
		expect(approved.querySelector('[data-status-label]')!.textContent).toBe('Approved');
		expect(approved.querySelector('svg.lucide-circle-check')).not.toBeNull();
	});

	it('heads the rail with the counts of pending and approved files', () => {
		show({ files: FILES });
		const count = (s: string) =>
			document.querySelector(`[data-count="${s}"]`)!.textContent!.replace(/\s+/g, ' ').trim();
		expect(count('pending')).toBe('3 pending');
		expect(count('approved')).toBe('2 approved');
	});

	it('gives a file an icon for each class of line it holds, named by its label, in order', () => {
		show({ files: FILES });
		expect(classIcons('CLAUDE.md')).toEqual([
			{
				class: 'template',
				label: 'From the new template, unchanged by the project',
				title: 'From the new template, unchanged by the project',
				role: 'img'
			},
			{
				class: 'conflict',
				label: 'A conflict no one has settled',
				title: 'A conflict no one has settled',
				role: 'img'
			}
		]);
		expect(rail().getAttribute('aria-label')).toBe("The upgrade's files");
	});

	it("names a story's files and classes in main's and the story's words, in the same colours", () => {
		show({
			files: [file('x.md', { counts: { template: 1, project: 2, 'template-dropped': 1 } })],
			sides: STORY_SIDES
		});
		expect(rail().getAttribute('aria-label')).toBe("The merge's files");
		expect(classIcons('x.md')).toEqual([
			{
				class: 'template',
				label: 'From main, unchanged by the story',
				title: 'From main, unchanged by the story',
				role: 'img'
			},
			{ class: 'project', label: "The story's, kept", title: "The story's, kept", role: 'img' },
			{
				class: 'template-dropped',
				label: "Main's, dropped by the merge",
				title: "Main's, dropped by the merge",
				role: 'img'
			}
		]);
		const icons = [...fileButton('x.md')!.querySelectorAll<HTMLElement>('[data-class]')];
		for (const i of icons)
			expect(i.classList).toContain(CLASS_LOOK[i.dataset.class as keyof typeof CLASS_LOOK].text);
	});

	it('has an icon, in its colour, for each of the six classes of line', () => {
		const all = Object.fromEntries(LINE_CLASSES.map((c) => [c, 1]));
		show({
			files: [file('every.md', { counts: all, block_counts: { open: 1, merged: 1 } })]
		});
		const icons = [...fileButton('every.md')!.querySelectorAll<HTMLElement>('[data-class]')];
		expect(icons.map((i) => i.dataset.class)).toEqual([...LINE_CLASSES]);
		for (const i of icons) {
			const look = CLASS_LOOK[i.dataset.class as keyof typeof CLASS_LOOK];
			expect(i.getAttribute('aria-label')).toBe(
				TEMPLATE_SIDES.classes[i.dataset.class as keyof typeof CLASS_LOOK]
			);
			expect(i.classList).toContain(look.text);
			expect(i.querySelector('svg')).not.toBeNull();
		}
	});

	it('shows settled for a file one of whose blocks has a decision, though no line is counted so', () => {
		show({
			files: [file('settled.md', { counts: { template: 2 }, block_counts: { open: 0, merged: 1 } })]
		});
		expect(classIcons('settled.md').map((i) => i.class)).toEqual(['template', 'settled']);
	});

	it('says in words and the settled icon when a file’s blocks are all settled (S-1022)', () => {
		show({
			files: [
				file('done.md', {
					counts: { settled: 4 },
					block_counts: { open: 0, merged: 1, approved: 1 }
				}),
				file('half.md', { counts: { conflict: 2 }, block_counts: { open: 1, merged: 1 } }),
				file('plain.md')
			]
		});
		const settled = fileButton('done.md')!.querySelector<HTMLElement>('[data-all-settled]')!;
		expect(settled.textContent!.trim()).toBe('All blocks settled');
		const icon = settled.querySelector('svg.lucide-check-check')!;
		expect(icon.classList.contains(CLASS_LOOK.settled.text)).toBe(true);
		expect(icon.getAttribute('aria-hidden')).toBe('true');
		// a file with an open block, or with no blocks, says nothing of it
		expect(fileButton('half.md')!.querySelector('[data-all-settled]')).toBeNull();
		expect(fileButton('plain.md')!.querySelector('[data-all-settled]')).toBeNull();
	});

	it('marks the file in view current and no other', () => {
		show({ files: FILES, selected: 'design/README.md' });
		const current = [...document.querySelectorAll('[aria-current]')];
		expect(current).toEqual([fileButton('design/README.md')]);
		expect(current[0].getAttribute('aria-current')).toBe('true');
	});

	it('calls onselect with the path of the file chosen', () => {
		const onselect = vi.fn();
		show({ files: FILES, onselect });
		const b = fileButton('design/conventions/code-quality.md')!;
		expect(b.type).toBe('button');
		press(b);
		expect(onselect).toHaveBeenCalledExactlyOnceWith('design/conventions/code-quality.md');
		// a folder is no file to choose
		press(folder('design')!);
		expect(onselect).toHaveBeenCalledOnce();
	});

	it('says so when the session has no files', () => {
		show({ files: [] });
		expect(document.querySelector('[data-testid="upgrade-rail-empty"]')!.textContent).toBe(
			'The session has no files.'
		);
		expect(rail().querySelector('ul')).toBeNull();
		expect(document.querySelector('[data-count="pending"]')!.textContent).toContain('0');
	});
});
