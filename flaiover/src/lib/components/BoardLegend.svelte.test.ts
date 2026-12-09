import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import BoardLegend from './BoardLegend.svelte';
import { natureShownTint, natureTint, typeHighlight, typeSwatch } from '$lib/cardcolour';
import { boardNatures, natures } from '$lib/boardnatures.svelte';
import { BoardTypes, itemTypes } from '$lib/boardtypes.svelte';

const KEY = 'flaiover-board-natures';

/** boardNatures is a module singleton: put every nature back on and forget the choice. */
function reset() {
	for (const n of natures) boardNatures.set(n, true);
	localStorage.clear();
}

function tag(nature: string): HTMLButtonElement {
	return document.querySelector<HTMLButtonElement>(`button[data-nature="${nature}"]`)!;
}

describe('BoardLegend', () => {
	let component: ReturnType<typeof mount> | undefined;
	beforeEach(reset);
	afterEach(() => {
		if (component) unmount(component);
		component = undefined;
		document.body.innerHTML = '';
		reset();
	});

	function legend(types: BoardTypes) {
		component = mount(BoardLegend, { target: document.body, props: { types } });
		flushSync();
	}

	const entry = (type: string) =>
		document.querySelector<HTMLButtonElement>(`button[data-type="${type}"]`)!;

	it('names every nature on its own tint and every type beside its colour', () => {
		legend(new BoardTypes());
		const tags = [...document.querySelectorAll<HTMLElement>('[data-nature]')];
		expect(tags.map((n) => n.textContent!.trim())).toEqual([
			'feature',
			'improvement',
			'remediation',
			'research',
			'experiment'
		]);
		for (const n of tags)
			expect(n.classList.contains(natureShownTint[n.dataset.nature!])).toBe(true);
		const types = [...document.querySelectorAll<HTMLElement>('[data-type]')];
		expect(types.map((t) => t.textContent!.trim())).toEqual(['epic', 'story', 'task']);
		for (const t of types)
			expect(t.querySelector('span[aria-hidden="true"]')!.className).toContain(
				typeSwatch[t.dataset.type!]
			);
	});

	it('makes every type entry a bordered button, pressed and highlighted while shown', () => {
		const types = new BoardTypes();
		for (const t of itemTypes) types.set(t, true);
		legend(types);
		for (const t of itemTypes) {
			const b = entry(t);
			expect(b.tagName).toBe('BUTTON');
			expect(b.closest('dd')).not.toBeNull();
			expect(b.className).toContain('border');
			expect(b.className).toContain('rounded');
			expect(b.getAttribute('aria-pressed')).toBe('true');
			for (const c of typeHighlight[t].split(' ')) expect(b.classList).toContain(c);
			expect(b.classList).not.toContain('border-line');
		}
		expect(entry('story').title).toBe('click to hide stories');
	});

	it('toggles its type in the store and localStorage, and its colouring with it', () => {
		const types = new BoardTypes();
		for (const t of itemTypes) types.set(t, true);
		legend(types);
		const b = entry('epic');

		b.click();
		flushSync();
		expect(types.shown.epic).toBe(false);
		expect(JSON.parse(localStorage.getItem('flaiover-board-types')!)).toMatchObject({
			epic: false,
			story: true,
			task: true
		});
		expect(b.getAttribute('aria-pressed')).toBe('false');
		expect(b.title).toBe('click to show epics');
		expect(b.classList).toContain('border-line');
		for (const c of typeHighlight.epic.split(' ')) expect(b.classList).not.toContain(c);
		expect(entry('story').getAttribute('aria-pressed')).toBe('true');

		b.click();
		flushSync();
		expect(types.shown.epic).toBe(true);
		expect(JSON.parse(localStorage.getItem('flaiover-board-types')!).epic).toBe(true);
		expect(b.getAttribute('aria-pressed')).toBe('true');
		for (const c of typeHighlight.epic.split(' ')) expect(b.classList).toContain(c);
		expect(b.classList).not.toContain('border-line');
	});

	it('shows a hidden type plain and unpressed', () => {
		const types = new BoardTypes();
		types.set('task', false);
		legend(types);
		const b = entry('task');
		expect(b.getAttribute('aria-pressed')).toBe('false');
		expect(b.classList).toContain('border-line');
		expect(b.classList).not.toContain('text-ink');
		for (const c of typeHighlight.task.split(' ')) expect(b.classList).not.toContain(c);
	});

	it('starts with every nature shown: pressed, on its brighter tint', () => {
		component = mount(BoardLegend, { target: document.body });
		flushSync();
		for (const n of natures) {
			const b = tag(n);
			expect(b.tagName).toBe('BUTTON');
			expect(b.type).toBe('button');
			expect(b.getAttribute('aria-pressed')).toBe('true');
			expect(b.classList.contains(natureShownTint[n])).toBe(true);
			expect(b.classList.contains(natureTint[n])).toBe(false);
			expect(b.title).toBe(`click to hide ${n}`);
		}
	});

	it('a click hides a nature on its default tint and remembers it; a second shows it again', () => {
		component = mount(BoardLegend, { target: document.body });
		flushSync();
		tag('feature').click();
		flushSync();
		let b = tag('feature');
		expect(b.getAttribute('aria-pressed')).toBe('false');
		expect(b.classList.contains(natureTint.feature)).toBe(true);
		expect(b.classList.contains(natureShownTint.feature)).toBe(false);
		expect(b.title).toBe('click to show feature');
		expect(boardNatures.shown.feature).toBe(false);
		expect(JSON.parse(localStorage.getItem(KEY)!)).toEqual({
			feature: false,
			improvement: true,
			remediation: true,
			research: true,
			experiment: true
		});
		expect(tag('improvement').getAttribute('aria-pressed')).toBe('true');

		tag('feature').click();
		flushSync();
		b = tag('feature');
		expect(b.getAttribute('aria-pressed')).toBe('true');
		expect(b.classList.contains(natureShownTint.feature)).toBe(true);
		expect(b.classList.contains(natureTint.feature)).toBe(false);
		expect(b.title).toBe('click to hide feature');
		expect(JSON.parse(localStorage.getItem(KEY)!).feature).toBe(true);
	});

	// S-0876: each group is a thin frame, its title first and its entries stacked below it; the
	// frames sit in one row, top-aligned, wrapping only when the width runs out
	it('frames each group, its title first and its entries stacked, the frames in one row', () => {
		legend(new BoardTypes());
		const dl = document.querySelector<HTMLElement>('[data-testid="legend"]')!;
		for (const c of ['flex', 'flex-wrap', 'items-start']) expect(dl.classList).toContain(c);
		expect(dl.classList).not.toContain('flex-col');
		const groups = [...dl.querySelectorAll<HTMLElement>(':scope > [data-legend-group]')];
		expect(groups.map((g) => g.dataset.legendGroup)).toEqual(['nature', 'type', 'agents']);
		expect(dl.children.length).toBe(3);
		const entries: Record<string, string> = {
			nature: 'dd > button[data-nature]',
			type: 'dd > button[data-type]',
			agents: 'dd[data-indicator]'
		};
		for (const g of groups) {
			for (const c of ['flex', 'flex-col', 'rounded', 'border', 'border-line'])
				expect(g.classList).toContain(c);
			const kids = [...g.children];
			expect(kids[0].tagName).toBe('DT');
			expect(kids[0].textContent!.trim()).toBe(g.dataset.legendGroup);
			expect(kids.slice(1).length).toBeGreaterThan(0);
			for (const k of kids.slice(1)) expect(k.tagName).toBe('DD');
			expect(g.querySelectorAll(entries[g.dataset.legendGroup!]).length).toBe(kids.length - 1);
		}
		// a toggle in a stack fills its line, so the stack reads as one column
		const toggles = dl.querySelectorAll<HTMLElement>('button[data-nature], button[data-type]');
		for (const b of toggles) expect(b.classList).toContain('w-full');
	});

	// S-0874: the agent indicators, the built-in ones and each role's its file names
	it('lists every built-in agent indicator and each role’s, each dot beside its words', () => {
		component = mount(BoardLegend, {
			target: document.body,
			props: {
				types: new BoardTypes(),
				roles: [
					{ name: 'planner', indicator: { hue: 'blue', icon: 'brain', label: 'planning' } },
					{ name: 'reviewer', indicator: { hue: 'teal', icon: 'telescope', label: 'reviewing' } }
				]
			}
		});
		flushSync();
		const entries = [...document.querySelectorAll<HTMLElement>('dd[data-indicator]')];
		expect(entries.map((e) => [e.dataset.indicator, e.textContent!.trim()])).toEqual([
			['implementing', 'implementing'],
			['closing-out', 'closing out'],
			['deploying', 'deploying'],
			['checking', 'running checks'],
			['collaborating', 'collaborating'],
			['asking', 'asking'],
			['held', 'held'],
			['failed', 'failed'],
			['role:planner', 'planning'],
			['role:reviewer', 'reviewing']
		]);
		const dot = (key: string) =>
			document.querySelector<HTMLElement>(
				`dd[data-indicator="${key}"] [data-testid="legend-dot"]`
			)!;
		expect(dot('role:planner').className).toContain('bg-dot-blue');
		// ADR-0357: a deploy's ship's wheel and a checks run's checklist, both blue
		expect(dot('deploying').className).toContain('bg-dot-blue');
		expect(dot('deploying').querySelector('svg')!.getAttribute('class')).toContain(
			'lucide-ship-wheel'
		);
		expect(dot('checking').className).toContain('bg-dot-blue');
		expect(dot('checking').querySelector('svg')!.getAttribute('class')).toContain(
			'lucide-list-checks'
		);
		expect(document.querySelector<HTMLElement>('dd[data-indicator="deploying"]')!.title).toBe(
			"deploying: the story's deploy is running, pulsing while at work"
		);
		// a hue or an icon this dashboard does not know is drawn grey
		expect(dot('role:reviewer').dataset.hue).toBe('grey');
		// the words say it, so the dot is hidden from a screen reader, and it does not pulse
		expect(dot('asking').getAttribute('aria-hidden')).toBe('true');
		expect(dot('implementing').className).not.toContain('animate-pulse');
		expect(document.querySelector<HTMLElement>('dd[data-indicator="asking"]')!.title).toBe(
			'asking: the agent waits on you to answer its question'
		);
		expect(document.querySelector('[data-testid="agent-dot"]')).toBeNull();
	});
});
