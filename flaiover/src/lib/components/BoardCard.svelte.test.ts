import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount, type ComponentProps } from 'svelte';
import BoardCard from './BoardCard.svelte';
import { addedStateFlow, baselineFlow } from '$lib/lanes.fixture';
import { localTime } from '$lib/localtime';
import type { Flow } from '$lib/lanes';

vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string>) =>
		route.replace('[id]', params?.id ?? '')
}));

const base = {
	id: 'S-0048',
	type: 'story',
	title: 'Parent epic indicator on story cards on the board',
	nature: 'improvement',
	blocked: false,
	age_seconds: 3600
};

type Props = ComponentProps<typeof BoardCard>;

/** The baseline with the validating lane, of the waiting kind, between review and done (S-1013). */
const validatingFlow: Flow = {
	lanes: [
		...baselineFlow.lanes.slice(0, 4),
		{ name: 'validating', title: 'Validating', kind: 'waiting', wip_limit: 1, takes_limit: true },
		...baselineFlow.lanes.slice(4)
	],
	transitions: baselineFlow.transitions
};

function render(card: Props['card'], props: Partial<Props> = {}) {
	const component = mount(BoardCard, {
		target: document.body,
		props: { card, flow: baselineFlow, ...props }
	});
	flushSync();
	return component;
}
const parent = () => document.querySelector<HTMLElement>('[data-testid="parent"]');
const details = () => document.querySelector<HTMLElement>('[data-testid="details"]');
// the card's face, which carries its tint, stripe, and ring, and its own link (S-1052)
const face = () => document.querySelector<HTMLElement>('[data-testid="face"]')!;
const cardLink = () => document.querySelector<HTMLAnchorElement>('a[data-id="S-0048"]')!;
// a font size utility, not a colour: text-[11px], text-xs, text-sm
const sizeClass = /(^|\s)text-(\[\d+px\]|xs|sm|base)(\s|$)/;

describe('BoardCard', () => {
	let component: ReturnType<typeof render> | undefined;
	afterEach(() => {
		if (component) unmount(component);
		component = undefined;
		document.body.innerHTML = '';
	});

	it('shows a story’s parent epic at the end of the bottom row, named by its title', () => {
		component = render({
			...base,
			parent: 'E-0006',
			parent_title: 'flaiover as the designer’s workbench'
		});
		const el = parent()!;
		expect(el.textContent).toBe('E-0006');
		expect(el.getAttribute('title')).toBe('E-0006 flaiover as the designer’s workbench');
		expect(el.getAttribute('aria-label')).toBe(
			'parent E-0006 flaiover as the designer’s workbench'
		);
		// last in the row that holds the nature, pushed to the right edge
		const row = el.parentElement!;
		expect(row.lastElementChild).toBe(el);
		expect(row.firstElementChild!.textContent).toBe('improvement');
		expect(el.className).toContain('ml-auto');
	});

	it('shows nothing, and leaves no empty element, for a story without a parent', () => {
		component = render(base);
		expect(parent()).toBeNull();
		const row = face().lastElementChild!;
		expect([...row.children].map((c) => c.textContent)).toEqual(['improvement']);
	});

	it('shows a task’s parent story the same way, after its type', () => {
		component = render({
			...base,
			id: 'T-0160',
			type: 'task',
			parent: 'S-0048',
			parent_title: 'Parent epic indicator'
		});
		expect(parent()!.textContent).toBe('S-0048');
		expect(parent()!.getAttribute('title')).toBe('S-0048 Parent epic indicator');
		const row = parent()!.parentElement!;
		expect([...row.children].map((c) => c.textContent)).toEqual(['improvement', 'task', 'S-0048']);
	});

	it('shows nothing for an epic', () => {
		component = render({ ...base, id: 'E-0006', type: 'epic' });
		expect(parent()).toBeNull();
	});

	it('falls back to the ID alone when the parent’s title is unknown', () => {
		component = render({ ...base, parent: 'E-0099' });
		expect(parent()!.getAttribute('title')).toBe('E-0099');
		expect(parent()!.getAttribute('aria-label')).toBe('parent E-0099');
	});

	it('keeps the blocked flag on the left of the parent', () => {
		component = render({ ...base, blocked: true, parent: 'E-0006' });
		const row = parent()!.parentElement!;
		expect([...row.children].map((c) => c.textContent)).toEqual([
			'improvement',
			'BLOCKED',
			'E-0006'
		]);
	});

	it('puts the details under a divider, in one size for the whole row', () => {
		component = render({ ...base, id: 'T-0160', type: 'task', blocked: true, parent: 'S-0048' });
		const row = details()!;
		expect(row).toBe(face().lastElementChild);
		expect(row.className).toContain('border-t');
		// 12 px, the title's size, chosen by the operator
		expect(row.className).toMatch(/(^|\s)text-xs(\s|$)/);
		// nothing in the row sets a size of its own, the parent ID included
		expect(row.children).toHaveLength(4);
		for (const child of row.children) expect(child.className).not.toMatch(sizeClass);
	});

	it('lets a crowded row wrap instead of overflowing the card', () => {
		component = render({ ...base, blocked: true, parent: 'E-0006' });
		expect(details()!.className).toContain('flex-wrap');
		expect(parent()!.className).toContain('shrink-0');
	});

	it.each([
		['feature', 'bg-nature-feature'],
		['improvement', 'bg-nature-improvement'],
		['remediation', 'bg-nature-remediation'],
		['research', 'bg-nature-research'],
		['experiment', 'bg-nature-experiment']
	])('tints a %s card with its nature token, and still says the nature', (nature, tint) => {
		component = render({ ...base, nature });
		const card = face();
		expect(card.className.split(/\s+/)).toContain(tint);
		expect(card.className).not.toContain('bg-ground');
		expect(card.dataset.nature).toBe(nature);
		expect(details()!.firstElementChild!.textContent).toBe(nature);
	});

	it.each([
		['epic', 'E-0006', 'border-l-type-epic'],
		['story', 'S-0048', 'border-l-type-story'],
		['task', 'T-0160', 'border-l-type-task']
	])('stripes the left edge of a %s with its type token', (type, id, stripe) => {
		component = render({ ...base, id, type });
		const classes = face().className.split(/\s+/);
		expect(classes).toContain('border-l-4');
		expect(classes).toContain(stripe);
		// hovering strengthens the other three edges and leaves the stripe alone
		expect(classes).not.toContain('hover:border-line-strong');
		expect(classes).not.toContain('hover:border-l-line-strong');
	});

	it('keeps the plain card for a nature or a type it does not know', () => {
		component = render({ ...base, nature: 'chore', type: 'theme' });
		const classes = face().className.split(/\s+/);
		expect(classes).toContain('bg-ground');
		expect(classes).not.toContain('border-l-4');
		expect(classes).toContain('hover:border-l-line-strong');
		expect(classes.filter((c) => /nature-|type-/.test(c))).toEqual([]);
	});

	it('rings a blocked card on its tint, and keeps the written flag', () => {
		component = render({ ...base, nature: 'research', blocked: true });
		const card = face();
		expect(card.className).toContain('ring-danger');
		expect(card.className).toContain('bg-nature-research');
		expect(card.textContent).toContain('BLOCKED');
	});

	// S-1067: a story flai serve blocked because a thread on it awaits the operator says so under
	// the card's link, in place of BLOCKED, and leads to the thread as the inbox does.
	describe('a story awaiting the operator (S-1067)', () => {
		const awaitingLine = () =>
			document.querySelector<HTMLAnchorElement>('[data-testid="awaiting"]');
		const flag = () => document.querySelector<HTMLElement>('[data-testid="blocked"]');
		const awaitingCard = {
			...base,
			blocked: true,
			blocked_reason: 'awaiting the operator on TH-0812',
			awaiting_thread: 'TH-0812'
		};

		it('names the thread in place of BLOCKED and links it on the story’s page', () => {
			component = render(awaitingCard);
			const line = awaitingLine()!;
			expect(line.textContent).toBe('Awaiting you on TH-0812');
			expect(line.getAttribute('href')).toBe('/items/S-0048?thread=TH-0812');
			expect(line.title).toBe('awaiting the operator on TH-0812');
			// under the card's face, above its link's overlay
			expect(line.closest('[data-testid="talks"]')).not.toBeNull();
			expect(face().contains(line)).toBe(false);
			expect(line.getAttribute('draggable')).toBe('false');
			expect(flag()).toBeNull();
			expect(document.body.textContent).not.toContain('BLOCKED');
			expect(face().className).toContain('ring-danger');
		});

		it('keeps BLOCKED for a card from an older flai, with blocked alone', () => {
			component = render({ ...base, blocked: true });
			expect(flag()!.textContent).toBe('BLOCKED');
			expect(flag()!.hasAttribute('title')).toBe(false);
			expect(awaitingLine()).toBeNull();
			expect(document.querySelector('[data-testid="talks"]')).toBeNull();
		});

		it('keeps BLOCKED with the reason on hover for a block for another reason', () => {
			component = render({ ...base, blocked: true, blocked_reason: 'waiting on the cluster' });
			expect(flag()!.textContent).toBe('BLOCKED');
			expect(flag()!.title).toBe('waiting on the cluster');
			expect(awaitingLine()).toBeNull();
			expect(document.body.textContent).not.toContain('TH-');
		});

		it('shows nothing once the block is closed', () => {
			// flai leaves the reason and the thread out of an unblocked card; a stale one names none
			component = render({ ...awaitingCard, blocked: false });
			expect(flag()).toBeNull();
			expect(awaitingLine()).toBeNull();
			expect(document.body.textContent).not.toContain('BLOCKED');
		});
	});

	it('does not ring a card that is not blocked', () => {
		component = render(base);
		expect(face().className).not.toContain('ring-danger');
	});

	it('shows a "waiting to publish" flag when told the card is merged but unreleased', () => {
		component = render(base, { waiting: true });
		expect(document.querySelector('[data-testid="waiting-to-publish"]')?.textContent).toBe(
			'waiting to publish'
		);
	});

	it('shows nothing of the sort by default', () => {
		component = render(base);
		expect(document.querySelector('[data-testid="waiting-to-publish"]')).toBeNull();
	});

	it('fades and dashes the card being dragged, on its tint', () => {
		component = render({ ...base, nature: 'feature' }, { dragging: true });
		const classes = face().className.split(/\s+/);
		expect(classes).toEqual(expect.arrayContaining(['opacity-50', 'border-dashed']));
		expect(classes).toContain('bg-nature-feature');
	});

	it('hands key presses to the board and carries its ID for the board to find it again', () => {
		const onkeydown = vi.fn();
		component = render(base, { onkeydown });
		const card = cardLink();
		expect(card.dataset.id).toBe('S-0048');
		card.dispatchEvent(
			new KeyboardEvent('keydown', { key: 'ArrowUp', altKey: true, bubbles: true })
		);
		expect(onkeydown).toHaveBeenCalledOnce();
	});

	// S-1052: the card's title is its link, stretched over the card, and the parent and the stories
	// a hold waits for are links of their own above it, never inside it
	describe('its links', () => {
		const hold = {
			code: 'overlap',
			reason:
				'held (overlap): touches flaiover, which S-0133 (in progress) and S-0134 (in review) touch; starts when S-0133 and S-0134 are accepted, cancelled, or sent back'
		};
		const held = {
			state: 'waiting' as const,
			why: hold.reason,
			run: { story: 'S-0048', command: '', agent: '', started: '' },
			hold
		};
		const links = () => [...document.querySelectorAll<HTMLAnchorElement>('a')];
		const box = () => document.querySelector<HTMLElement>('[data-board-card="S-0048"]')!;
		const epicLink = () => parent()!.querySelector('a')!;
		/** Clicks el with init, and says whether the card's link was clicked, with which keys. */
		const clickReaches = (el: Element, init: MouseEventInit = {}) => {
			const reached: MouseEvent[] = [];
			const spy = (e: Event) => reached.push(e as MouseEvent);
			// jsdom does not navigate: that a link was clicked is enough
			const stay = (e: Event) => e.preventDefault();
			cardLink().addEventListener('click', spy);
			document.addEventListener('click', stay);
			el.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, ...init }));
			cardLink().removeEventListener('click', spy);
			document.removeEventListener('click', stay);
			return reached;
		};

		it('has the card’s link, the parent’s, and each held-for story’s, and no link in a link', () => {
			component = render(
				{ ...base, blocked: true, parent: 'E-0009', parent_title: 'Agents' },
				{ activity: held, draggable: true }
			);
			const card = cardLink();
			expect(card.getAttribute('href')).toBe('/items/S-0048');
			expect(card.textContent).toBe(base.title);
			expect(card.getAttribute('aria-label')).toBe(`S-0048 ${base.title}`);
			// its overlay covers the card, whose box is what it is positioned in
			expect(card.className).toMatch(/\bafter:absolute\b/);
			expect(card.className).toMatch(/\bafter:inset-0\b/);
			expect(box().className).toMatch(/\brelative\b/);
			const epic = epicLink();
			expect(epic.getAttribute('href')).toBe('/items/E-0009');
			expect(epic.textContent).toBe('E-0009');
			// above the overlay, as the held line is
			expect(parent()!.className).toMatch(/\brelative z-10\b/);
			const heldLine = document.querySelector('[data-testid="held"]')!;
			expect(heldLine.className).toMatch(/\brelative z-10\b/);
			const holders = [...heldLine.querySelectorAll<HTMLAnchorElement>('a')];
			expect(holders.map((a) => [a.textContent, a.getAttribute('href')])).toEqual([
				['S-0133', '/items/S-0133'],
				['S-0134', '/items/S-0134']
			]);
			expect(heldLine.textContent).toBe('held (overlap): S-0133, S-0134');
			// the card's link first, then each inner link in the document's order, which is Tab's
			expect(links()).toEqual([card, ...holders, epic]);
			for (const a of links()) expect(a.parentElement!.closest('a')).toBeNull();
			expect(document.querySelectorAll('a a')).toHaveLength(0);
		});

		it('has exactly one link on a card with no parent and no hold', () => {
			component = render(base, { draggable: true });
			expect(links()).toEqual([cardLink()]);
			expect(parent()).toBeNull();
			expect(document.querySelector('[data-testid="held"]')).toBeNull();
		});

		it('says a hold whose reason names no story it waits for without a link or a colon', () => {
			component = render(base, {
				activity: { ...held, hold: { code: 'no-touches', reason: 'held (no-touches)' } }
			});
			const line = document.querySelector('[data-testid="held"]')!;
			expect(line.textContent).toBe('held (no-touches)');
			expect(links()).toEqual([cardLink()]);
		});

		it('drags as a whole from its box, the card’s link and the ID links not draggable as links of their own', () => {
			const ondragstart = vi.fn();
			const ondragend = vi.fn();
			component = render(
				{ ...base, parent: 'E-0009' },
				{ activity: held, draggable: true, ondragstart, ondragend }
			);
			expect(box().getAttribute('draggable')).toBe('true');
			expect(cardLink().getAttribute('draggable')).toBe('false');
			// a drag that starts on the card's link, on an ID link, or on the box is the card's
			for (const el of [cardLink(), epicLink(), box()])
				el.dispatchEvent(new Event('dragstart', { bubbles: true }));
			expect(ondragstart).toHaveBeenCalledTimes(3);
			box().dispatchEvent(new Event('dragend', { bubbles: true }));
			expect(ondragend).toHaveBeenCalledOnce();
		});

		it('takes the whole card as the image of a drag that starts on an ID link', () => {
			component = render({ ...base, parent: 'E-0009' }, { draggable: true, ondragstart: vi.fn() });
			const setDragImage = vi.fn();
			const drag = (el: Element) => {
				const e = new Event('dragstart', { bubbles: true });
				Object.assign(e, { dataTransfer: { setDragImage }, clientX: 0, clientY: 0 });
				el.dispatchEvent(e);
			};
			drag(epicLink());
			expect(setDragImage).toHaveBeenCalledOnce();
			expect(setDragImage.mock.calls[0][0]).toBe(box());
			// the box itself is the drag's image already
			drag(box());
			expect(setDragImage).toHaveBeenCalledOnce();
		});

		it('starts no drag of the card on a board it cannot change', () => {
			const ondragstart = vi.fn();
			component = render({ ...base, parent: 'E-0009' }, { ondragstart });
			expect(box().getAttribute('draggable')).toBe('false');
			epicLink().dispatchEvent(new Event('dragstart', { bubbles: true }));
			expect(ondragstart).not.toHaveBeenCalled();
		});

		it('opens the item on a click on a mark with a tooltip, keeping the click’s keys', () => {
			component = render(
				{ ...base, blocked: true, blocked_reason: 'waiting on the cluster', parent: 'E-0009' },
				{ activity: held, draggable: true }
			);
			const flag = document.querySelector<HTMLElement>('[data-testid="blocked"]')!;
			// above the overlay, so its tooltip shows on hover
			expect(flag.title).toBe('waiting on the cluster');
			expect(flag.className).toMatch(/\brelative z-10\b/);
			const reached = clickReaches(flag, { ctrlKey: true });
			expect(reached).toHaveLength(1);
			expect(reached[0].ctrlKey).toBe(true);
			// so do the agent's dot and the face around them
			expect(clickReaches(document.querySelector('[data-testid="agent-dot"]')!)).toHaveLength(1);
			expect(clickReaches(details()!)).toHaveLength(1);
		});

		it('opens the link clicked, not the item, on a click on an inner link', () => {
			component = render({ ...base, parent: 'E-0009' }, { activity: held, draggable: true });
			expect(clickReaches(epicLink())).toHaveLength(0);
			expect(clickReaches(document.querySelector('[data-testid="held"] a')!)).toHaveLength(0);
			// and the card's own link is clicked once, not again by its box
			expect(clickReaches(cardLink())).toHaveLength(1);
		});

		it('leaves a click another handler took alone', () => {
			component = render(base);
			details()!.addEventListener('click', (e) => e.preventDefault());
			expect(clickReaches(details()!)).toHaveLength(0);
		});
	});

	// S-0104: what the story's agent is doing, as a dot beside the ID
	it('shows the story’s agent’s indicator, and none once it finished', () => {
		const run = {
			story: 'S-0048',
			harness: 'claude-code',
			model: 'claude-haiku-4-5',
			command: 'claude',
			agent: 'agent-S-0048',
			started: '2026-09-23T18:00:00Z'
		};
		const dot = () => document.querySelector<HTMLElement>('[data-testid="agent-dot"]');
		component = render(base);
		expect(dot()).toBeNull();
		for (const [state, key, colour] of [
			['working', 'implementing', 'bg-dot-green'],
			['waiting', 'held', 'bg-dot-yellow'],
			['failed', 'failed', 'bg-dot-red']
		] as const) {
			unmount(component);
			component = render(base, { activity: { state, why: 'why so', run } });
			expect(dot()!.dataset.state).toBe(state);
			expect(dot()!.dataset.indicator).toBe(key);
			expect(dot()!.className).toContain(colour);
			expect(dot()!.getAttribute('aria-label')).toContain(
				`agent ${state} (claude-code, claude-haiku-4-5)`
			);
		}
		unmount(component);
		component = render(base, { activity: { state: 'worked', run } });
		expect(dot()).toBeNull();
	});

	// S-0129: a held story in ready is yellow and says what it waits for, after BLOCKED
	it('shows a held story’s yellow hourglass and what it waits for, after BLOCKED', () => {
		const hold = {
			code: 'overlap',
			reason:
				'held (overlap): touches flaiover, which S-0133 (in progress) touches; starts when S-0133 is accepted, cancelled, or sent back'
		};
		const activity = {
			state: 'waiting' as const,
			why: hold.reason,
			run: { story: 'S-0048', command: '', agent: '', started: '' },
			hold
		};
		const held = () => document.querySelector<HTMLElement>('[data-testid="held"]');
		component = render({ ...base, blocked: true, parent: 'E-0009' }, { activity });
		const dot = document.querySelector<HTMLElement>('[data-testid="agent-dot"]')!;
		expect(dot.dataset.indicator).toBe('held');
		expect(dot.className).toContain('bg-dot-yellow');
		expect(dot.getAttribute('aria-label')).toBe(hold.reason);
		expect(held()!.textContent).toBe('held (overlap): S-0133');
		const spans = [...details()!.children].map((e) => e.textContent?.trim());
		expect(spans.indexOf('BLOCKED')).toBeLessThan(spans.indexOf('held (overlap): S-0133'));
		unmount(component);
		component = render(base, { activity: { ...activity, hold: undefined } });
		expect(held()).toBeNull();
	});

	// S-0338: a held story whose holder's agent was asked about the hold says so, under the card's
	// link, with a link to the conversation
	it('names each holder asked about a hold and links its conversation, under the card’s link', () => {
		const hold = {
			code: 'overlap',
			reason:
				'held (overlap): touches flaiover, which S-0232 (in progress) touches; starts when S-0232 is accepted, cancelled, or sent back'
		};
		const activity = {
			state: 'waiting' as const,
			why: hold.reason,
			run: { story: 'S-0338', command: '', agent: '', started: '' },
			hold: {
				...hold,
				asked: [
					{ by: 'S-0232', conversation: 'MS-0012', at: '2026-10-08T09:00:00Z' },
					{ by: 'S-0240', conversation: 'MS-0013', at: '2026-10-08T09:05:00Z' }
				]
			}
		};
		const asked = () => document.querySelectorAll<HTMLElement>('[data-testid="asked"]');
		component = render({ ...base, id: 'S-0338', parent: 'E-0018' }, { activity });
		expect([...asked()].map((e) => e.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'asked S-0232 in MS-0012',
			'asked S-0240 in MS-0013'
		]);
		expect(asked()[0].getAttribute('title')).toBe(
			'the agent of S-0232 was asked about the hold in MS-0012 at 2026-10-08T09:00:00Z'
		);
		// S-1052: the holder asked is a link to it, and the conversation one to the conversation
		const [holder, link] = asked()[0].querySelectorAll('a');
		expect(holder.getAttribute('href')).toBe('/items/S-0232');
		expect(holder.textContent).toBe('S-0232');
		expect(link.getAttribute('href')).toBe('/messages#MS-0012');
		expect(link.getAttribute('draggable')).toBe('false');
		// above the overlay, as the whole row is, for its tooltip
		const talks = document.querySelector('[data-testid="talks"]')!;
		expect(talks.className).toMatch(/\brelative z-10\b/);
		// the row is the card's, under its face and never in its link
		const card = document.querySelector('a[data-id="S-0338"]')!;
		expect(card.contains(link)).toBe(false);
		expect(card.querySelectorAll('a')).toHaveLength(0);
		expect(face().nextElementSibling).toBe(talks);
		expect(face().className).not.toMatch(/\brounded(\s|$)/);
		expect(document.querySelector('[data-testid="held"]')!.textContent).toBe(
			'held (overlap): S-0232'
		);
		// a hold whose holder was not asked says only the hold, and the card keeps its margin
		unmount(component);
		component = render(base, { activity: { ...activity, hold } });
		expect(document.querySelector('[data-testid="held"]')).not.toBeNull();
		expect(asked()).toHaveLength(0);
		expect(document.querySelector('[data-testid="talks"]')).toBeNull();
		// the card's link and the held-for story's
		expect(document.querySelectorAll('a')).toHaveLength(2);
		expect(face().className).toMatch(/\brounded(\s|$)/);
		unmount(component);
		component = render(base, { activity: { ...activity, hold: { ...hold, asked: [] } } });
		expect(document.querySelector('[data-testid="talks"]')).toBeNull();
	});

	// S-0338: a story started on a share names the shared paths and the holder, and links the
	// conversation
	it('names the shared paths and the holder of a story started on a share, and links the conversation', () => {
		const shared = [
			{
				holder: 'S-0232',
				held: 'S-0338',
				paths: ['flaiover/src/lib/activity.ts'],
				split: 'S-0338 changes the hold types',
				by: 'agent-S-0232',
				at: '2026-10-08T09:10:00Z',
				conversation: 'MS-0012'
			}
		];
		const line = () => document.querySelectorAll<HTMLElement>('[data-testid="shared"]');
		component = render({ ...base, id: 'S-0338', parent: 'E-0018', shared });
		expect(line()).toHaveLength(1);
		expect(line()[0].textContent?.replace(/\s+/g, ' ').trim()).toBe(
			'shares flaiover/src/lib/activity.ts with S-0232 in MS-0012'
		);
		expect(line()[0].getAttribute('title')).toBe(
			'S-0232 shares flaiover/src/lib/activity.ts with S-0338, by agent-S-0232 at 2026-10-08T09:10:00Z in MS-0012: S-0338 changes the hold types'
		);
		// S-1052: the holder is a link to it, and the conversation one to the conversation
		const links = [...line()[0].querySelectorAll('a')];
		expect(links.map((a) => [a.textContent, a.getAttribute('href')])).toEqual([
			['S-0232', '/items/S-0232'],
			['MS-0012', '/messages#MS-0012']
		]);
		expect(document.querySelector('a[data-id="S-0338"]')!.contains(line()[0])).toBe(false);
		expect(details()!.lastElementChild).toBe(parent());
		unmount(component);
		component = render({
			...base,
			shared: [
				...shared,
				{ ...shared[0], holder: 'S-0240', paths: ['a', 'b'], conversation: undefined }
			]
		});
		expect([...line()].map((e) => e.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
			'shares flaiover/src/lib/activity.ts with S-0232 in MS-0012',
			'shares a, b with S-0240'
		]);
		// no conversation: the holder's link alone
		expect([...line()[1].querySelectorAll('a')].map((a) => a.textContent)).toEqual(['S-0240']);
	});

	// S-0338: a card neither asked about nor started on a share shows neither line
	it('shows no asked or shared line on a card with neither', () => {
		component = render({ ...base, parent: 'E-0018' });
		expect(document.querySelector('[data-testid="talks"]')).toBeNull();
		expect(document.querySelector('[data-testid="asked"]')).toBeNull();
		expect(document.querySelector('[data-testid="shared"]')).toBeNull();
		expect([...details()!.children].map((c) => c.textContent)).toEqual(['improvement', 'E-0018']);
	});

	// S-0176: a story with tasks counts them by state, with its plan's layers
	it('shows a story’s tasks by state and its plan’s layers, in the details row', () => {
		const tasks = { ready: 1, waiting: 2, in_progress: 1, done: 3, layers: 3 };
		const line = () => document.querySelector<HTMLElement>('[data-testid="tasks"]');
		component = render({ ...base, parent: 'E-0006', tasks });
		expect(line()!.textContent).toBe('tasks 1 in progress · 1 ready · 2 waiting · 3 layers');
		expect(line()!.getAttribute('aria-label')).toBe(
			'tasks: 1 in progress, 1 ready to start, 2 waiting, 3 done; the plan has 3 layers'
		);
		expect(line()!.getAttribute('title')).toBe(line()!.getAttribute('aria-label'));
		// in the row, before the parent, in the row's own size
		expect(line()!.parentElement).toBe(details());
		expect(details()!.lastElementChild).toBe(parent());
		expect(line()!.className).not.toMatch(sizeClass);
		// the card's link and the parent's
		expect(document.querySelectorAll('a')).toHaveLength(2);
		unmount(component);
		component = render(base);
		expect(line()).toBeNull();
		unmount(component);
		component = render({ ...base, id: 'T-0160', type: 'task', tasks });
		expect(line()).toBeNull();
	});

	// S-0201: a draft story says so in words, after BLOCKED, in the warning colour
	it('marks a draft story DRAFT, after BLOCKED, and nothing else', () => {
		const draft = () => document.querySelector<HTMLElement>('[data-testid="draft"]');
		component = render({ ...base, blocked: true, draft: true, parent: 'E-0016' });
		expect(draft()!.textContent).toBe('DRAFT');
		expect(draft()!.className).toContain('text-warn');
		expect(draft()!.className).not.toMatch(sizeClass);
		expect([...details()!.children].map((c) => c.textContent)).toEqual([
			'improvement',
			'BLOCKED',
			'DRAFT',
			'E-0016'
		]);
		unmount(component);
		component = render(base);
		expect(draft()).toBeNull();
		unmount(component);
		component = render({ ...base, draft: false });
		expect(draft()).toBeNull();
		unmount(component);
		component = render({ ...base, id: 'T-0755', type: 'task', draft: true });
		expect(draft()).toBeNull();
	});

	// S-0177: a story in progress that this host has had no agent for says who began it, and where
	it('shows a story begun on another host, with no agent here', () => {
		const activity = {
			state: 'waiting' as const,
			why: 'begun by agent-S-0048 on another host at 2026-10-01T07:40:00Z; no agent here',
			run: { story: 'S-0048', command: '', agent: 'agent-S-0048', started: '' },
			elsewhere: { by: 'agent-S-0048', at: '2026-10-01T07:40:00Z', agent: 'agent-S-0048' }
		};
		const line = () => document.querySelector<HTMLElement>('[data-testid="elsewhere"]');
		component = render(base, { activity });
		expect(line()!.textContent).toBe('begun by agent-S-0048 on another host; no agent here');
		const dot = document.querySelector<HTMLElement>('[data-testid="agent-dot"]')!;
		expect(dot.getAttribute('aria-label')).toBe(activity.why);
		unmount(component);
		component = render(base, {
			activity: { ...activity, elsewhere: { ...activity.elsewhere, host: 'far-away' } }
		});
		expect(line()!.textContent).toBe('begun by agent-S-0048 on far-away; no agent here');
		unmount(component);
		component = render(base, { activity: { ...activity, elsewhere: undefined } });
		expect(line()).toBeNull();
	});

	// S-0398: a story in review says its place in the merge queue, or that it is not eligible and why
	describe('the merge queue mark', () => {
		const mark = () => document.querySelector<HTMLElement>('[data-testid="queue-mark"]');
		const inReview = { ...base, status: 'review' };

		it('gives an eligible story its place in the queue', () => {
			component = render(inReview, { queue: { place: 2 } });
			expect(mark()!.textContent).toBe('queue 2');
			expect(mark()!.getAttribute('title')).toBe('eligible: number 2 in the merge queue');
			expect(mark()!.className).toContain('text-good');
		});

		it('says a story is not eligible, with every reason on hover and for a screen reader', () => {
			const reasons = [
				{ kind: 'verify_missing', text: 'S-0048 has no flai verify result' },
				{ kind: 'thread_open', text: 'thread TH-0001 is not resolved', threads: ['TH-0001'] }
			];
			component = render(inReview, { queue: { reasons } });
			const el = mark()!;
			expect(el.firstChild!.textContent).toBe('not eligible');
			expect(el.getAttribute('title')).toBe(
				'S-0048 has no flai verify result\nthread TH-0001 is not resolved'
			);
			const hidden = el.querySelector('.sr-only')!;
			expect(hidden.textContent).toBe(
				': S-0048 has no flai verify result; thread TH-0001 is not resolved'
			);
			expect(el.textContent).toBe(
				'not eligible: S-0048 has no flai verify result; thread TH-0001 is not resolved'
			);
		});

		it('marks no card outside review, and no task', () => {
			component = render({ ...base, status: 'in-progress' }, { queue: { place: 1 } });
			expect(mark()).toBeNull();
			unmount(component);
			component = render(
				{ ...base, id: 'T-0160', type: 'task', status: 'review' },
				{ queue: { place: 1 } }
			);
			expect(mark()).toBeNull();
		});

		it('marks nothing in review without a mark from the queue', () => {
			component = render(inReview);
			expect(mark()).toBeNull();
		});
	});

	// S-0867: a story in rebase and resolve says the step it is on
	describe('the rebase step', () => {
		const line = () => document.querySelector<HTMLElement>('[data-testid="rebase"]');
		const shown = (rebase: NonNullable<Props['card']['rebase']>) => {
			component = render({ ...base, status: 'review', rebase });
			const el = line()!;
			const text = el.textContent;
			const title = el.getAttribute('title');
			const colour = el.className.includes('text-warn') ? 'warn' : 'info';
			unmount(component);
			component = undefined;
			return { text, title, colour };
		};

		it('says each step, with the tier running or stopped at and the round from the second', () => {
			expect(shown({ step: 'rebasing', job: 'rr-1' })).toEqual({
				text: 'rebasing',
				title: 'rebase and resolve job rr-1',
				colour: 'info'
			});
			expect(shown({ step: 'closing out' }).text).toBe('rebasing: closing out');
			expect(shown({ step: 'closing out', tier: 'go-test' }).text).toBe(
				'rebasing: closing out go-test'
			);
			expect(shown({ step: 'closing out', tier: 'smoke', round: 2, rounds: 3 }).text).toBe(
				'rebasing: closing out smoke (round 2 of 3)'
			);
			expect(shown({ step: 'resolving conflicts', job: 'rr-2' })).toEqual({
				text: 'rebasing: resolving conflicts',
				title: 'rebase and resolve job rr-2',
				colour: 'warn'
			});
			expect(shown({ step: 'fixing', tier: 'go-test' })).toEqual({
				text: 'rebasing: fixing go-test',
				title: null,
				colour: 'warn'
			});
			expect(shown({ step: 'fixing' }).text).toBe('rebasing: fixing');
		});

		it('sits in the details row, at the size and weight of the other marks', () => {
			component = render({ ...base, rebase: { step: 'rebasing' } });
			const el = line()!;
			expect(el.parentElement).toBe(details());
			expect(el.className).toContain('font-semibold');
			expect(el.className).not.toMatch(sizeClass);
		});

		it('says nothing on a card without a rebase step', () => {
			component = render({ ...base, status: 'review' });
			expect(line()).toBeNull();
		});
	});

	// S-1028: a story with a rebase merge open links its merge page, under the card's link
	describe('the open rebase merge', () => {
		const link = () => document.querySelector<HTMLAnchorElement>('[data-testid="merge"]');

		it('says how many blocks wait for the operator and links the merge page, beside the card’s link', () => {
			const rebase = { step: 'resolving conflicts' };
			component = render({
				...base,
				status: 'in-progress',
				rebase,
				merge: { round: 2, pending: 3, open: 2 }
			});
			const a = link()!;
			expect(a.textContent).toBe('merging: 2 blocks wait for you');
			expect(a.getAttribute('href')).toBe('/merge/S-0048');
			expect(a.getAttribute('title')).toBe(
				'round 2 of the rebase stopped on conflicts, 3 files not yet approved; opens the merge page'
			);
			expect(a.className).toContain('text-warn');
			expect(a.className).not.toMatch(sizeClass);
			// the row is the card's, under its face, and the rebase line stays
			expect(cardLink().querySelectorAll('a')).toHaveLength(0);
			expect(face().nextElementSibling).toBe(document.querySelector('[data-testid="talks"]'));
			expect(a.getAttribute('draggable')).toBe('false');
			expect(document.querySelector('[data-testid="talks"]')!.contains(a)).toBe(true);
			expect(document.querySelector('[data-testid="rebase"]')!.textContent).toBe(
				'rebasing: resolving conflicts'
			);
			unmount(component);
			component = render({ ...base, merge: { round: 1, pending: 1, open: 1 } });
			expect(link()!.textContent).toBe('merging: 1 block waits for you');
			expect(link()!.getAttribute('title')).toBe(
				'round 1 of the rebase stopped on conflicts, 1 file not yet approved; opens the merge page'
			);
		});

		it('says the merger works while no block waits for the operator', () => {
			component = render({ ...base, merge: { round: 1, pending: 2, open: 0 } });
			expect(link()!.textContent).toBe('merging, as the merger works');
			expect(link()!.className).toContain('text-info');
		});

		it('shows nothing once the merge ends, nor on a task', () => {
			component = render({ ...base, rebase: { step: 'resolving conflicts' } });
			expect(link()).toBeNull();
			expect(document.querySelector('[data-testid="talks"]')).toBeNull();
			unmount(component);
			component = render({
				...base,
				id: 'T-0001',
				type: 'task',
				merge: { round: 1, pending: 1, open: 1 }
			});
			expect(link()).toBeNull();
		});
	});

	// S-1013: a story in the validating lane says the step its state job is on
	describe('the validating lane’s step', () => {
		const line = () => document.querySelector<HTMLElement>('[data-testid="lane-step"]');
		const started = '2026-12-18T10:15:00Z';
		const shown = (lane_step: NonNullable<Props['card']['lane_step']>) => {
			component = render({ ...base, status: 'validating', lane_step }, { flow: validatingFlow });
			const el = line()!;
			const out = { text: el.textContent, title: el.getAttribute('title') };
			unmount(component);
			component = undefined;
			return out;
		};

		it('says each step in words, with its job and when it started on hover', () => {
			expect(shown({ step: 'rebase', job: 'st-1', started })).toEqual({
				text: 'rebasing over main',
				title: `state job st-1, since ${localTime(started)}`
			});
			expect(shown({ step: 'suites', name: 'integration', job: 'st-1', started }).text).toBe(
				'running integration'
			);
			expect(shown({ step: 'suites', name: 'all', job: 'st-1' })).toEqual({
				text: 'running every suite',
				title: 'state job st-1'
			});
			expect(shown({ step: 'cluster', name: 'deploy', job: 'st-1' }).text).toBe('cluster: deploy');
			expect(shown({ step: 'cluster', name: 'checks', job: 'st-1' }).text).toBe('cluster: checks');
			expect(shown({ step: 'landing', job: 'st-1', started })).toEqual({
				text: 'landing',
				title: `state job st-1 passed at ${localTime(started)}`
			});
			expect(shown({ step: 'restarting', job: 'st-1', started })).toEqual({
				text: 'restarting: main moved',
				title: `state job st-1 ended at ${localTime(started)}: main moved, the approval kept`
			});
		});

		it('sits in the details row where a rebase step would, at the size and weight of the other marks', () => {
			component = render(
				{
					...base,
					status: 'validating',
					lane_step: { step: 'suites', name: 'smoke', job: 'st-2' }
				},
				{ flow: validatingFlow }
			);
			const el = line()!;
			expect(el.parentElement).toBe(details());
			expect(el.className).toContain('font-semibold');
			expect(el.className).toContain('text-info');
			expect(el.className).not.toMatch(sizeClass);
		});

		it('says nothing on a card outside the lane, nor on a task', () => {
			component = render({ ...base, status: 'review' }, { flow: validatingFlow });
			expect(line()).toBeNull();
			unmount(component);
			component = render(
				{
					...base,
					id: 'T-0001',
					type: 'task',
					status: 'validating',
					lane_step: { step: 'rebase', job: 'st-3' }
				},
				{ flow: validatingFlow }
			);
			expect(line()).toBeNull();
		});
	});

	// S-1013: an approved story waiting in review for the validating lane says who approved it and
	// its place in the line
	describe('an approval for the validating lane', () => {
		const mark = () => document.querySelector<HTMLElement>('[data-testid="approval"]');
		const queueMark = () => document.querySelector<HTMLElement>('[data-testid="queue-mark"]');
		const at = '2026-12-18T09:00:00Z';
		const approval = { lane: 'validating', by: 'olive', at, place: 2, eligible: true };
		const inReview = { ...base, status: 'review' };

		it('says who approved it and its place, with when and the lane on hover, in place of a queue mark', () => {
			component = render({ ...inReview, approval }, { flow: validatingFlow, queue: { place: 1 } });
			const el = mark()!;
			expect(el.textContent).toBe('approved by olive, 2nd in line');
			expect(el.getAttribute('title')).toBe(
				`approved by olive at ${localTime(at)}; 2nd in line for validating`
			);
			expect(el.className).toContain('text-good');
			expect(el.parentElement).toBe(details());
			expect(el.className).not.toMatch(sizeClass);
			expect(queueMark()).toBeNull();
		});

		it('says a story the lane passes over is not eligible, with every reason on hover and for a screen reader', () => {
			const reasons = [
				{ kind: 'verify_missing', text: 'S-0048 has no flai verify result' },
				{ kind: 'thread_open', text: 'thread TH-0001 is not resolved' }
			];
			component = render(
				{ ...inReview, approval: { ...approval, place: 1, eligible: false, reasons } },
				{ flow: validatingFlow }
			);
			const el = mark()!;
			expect(el.className).toContain('text-warn');
			expect(el.getAttribute('title')).toBe(
				`approved by olive at ${localTime(at)}; 1st in line for validating, not eligible:\nS-0048 has no flai verify result\nthread TH-0001 is not resolved`
			);
			expect(el.querySelector('.sr-only')!.textContent).toBe(
				': S-0048 has no flai verify result; thread TH-0001 is not resolved'
			);
			expect(el.textContent).toBe(
				'approved by olive, 1st in line, not eligible: S-0048 has no flai verify result; thread TH-0001 is not resolved'
			);
		});

		it('leaves a review card with no approval as it was, its queue mark included', () => {
			component = render(inReview, { flow: validatingFlow, queue: { place: 1 } });
			expect(mark()).toBeNull();
			expect(queueMark()!.textContent).toBe('queue 1');
			expect(document.querySelector('[data-testid="lane-step"]')).toBeNull();
		});
	});

	// S-0870: an epic counts its stories at the right end of its bottom row
	describe('an epic’s stories', () => {
		const epic = {
			id: 'E-0003',
			type: 'epic',
			title: 'Flaiover dashboard',
			nature: 'feature',
			status: 'in-progress',
			blocked: false,
			age_seconds: 3600
		};
		const counts = () => document.querySelector<HTMLElement>('[data-testid="stories"]');

		it('shows the total, then ready, in progress, and done, in words on hover', () => {
			component = render({
				...epic,
				stories: { total: 9, ready: 2, in_progress: 3, done: 4 }
			});
			const el = counts()!;
			expect(el.textContent).toBe('9: 2|3|4');
			expect(el.getAttribute('title')).toBe('9 stories: 2 ready, 3 in progress, 4 done');
			expect(el.getAttribute('aria-label')).toBe('9 stories: 2 ready, 3 in progress, 4 done');
			// last in the details row, pushed to the right edge, at the row's size
			expect(el.parentElement).toBe(details());
			expect(details()!.lastElementChild).toBe(el);
			expect(el.className).toContain('ml-auto');
			expect(el.className).not.toMatch(sizeClass);
		});

		it('says one story in the singular', () => {
			component = render({ ...epic, stories: { total: 1, ready: 0, in_progress: 0, done: 1 } });
			expect(counts()!.textContent).toBe('1: 0|0|1');
			expect(counts()!.getAttribute('title')).toBe('1 story: 0 ready, 0 in progress, 1 done');
		});

		it('shows nothing on an epic with no stories, nor on a story', () => {
			component = render(epic);
			expect(counts()).toBeNull();
			unmount(component);
			component = render({ ...base, stories: { total: 1, ready: 1, in_progress: 0, done: 0 } });
			expect(counts()).toBeNull();
		});
	});

	// S-0758: whether a story waits on review is its lane's kind, not its state's name
	describe('a lane’s kind', () => {
		const mark = () => document.querySelector<HTMLElement>('[data-testid="queue-mark"]');
		const href = () => cardLink().getAttribute('href');

		it('links a story in review to its review page and marks its place, under the baseline', () => {
			component = render({ ...base, status: 'review' }, { queue: { place: 1 } });
			expect(href()).toBe('/review/S-0048');
			expect(mark()!.textContent).toBe('queue 1');
		});

		it('links a story in a state added before review to its item page, with no mark', () => {
			component = render(
				{ ...base, status: 'testing' },
				{ flow: addedStateFlow, queue: { place: 1 } }
			);
			expect(href()).toBe('/items/S-0048');
			expect(mark()).toBeNull();
		});

		it('links a story in review under the added state’s workflow to its review page', () => {
			component = render({ ...base, status: 'review' }, { flow: addedStateFlow });
			expect(href()).toBe('/review/S-0048');
		});
	});

	// S-0874: an item's agent indicators, beside its ID
	describe('the agent indicators', () => {
		const run = {
			harness: 'claude-code',
			model: 'claude-opus-4-5',
			command: 'claude',
			agent: 'planner-E-0009',
			started: '2026-12-05T20:00:00Z'
		};
		const planner = {
			name: 'planner',
			indicator: { hue: 'blue', icon: 'brain', label: 'planning' },
			run: { ...run, item: 'E-0009' }
		};
		const keys = () =>
			[...document.querySelectorAll<HTMLElement>('[data-testid="agent-dot"]')].map(
				(d) => d.dataset.indicator
			);

		it('shows the planner’s blue brain on an epic it plans', () => {
			component = render(
				{ ...base, id: 'E-0009', type: 'epic', title: 'Agents' },
				{ roles: [planner] }
			);
			const dot = document.querySelector<HTMLElement>('[data-testid="agent-dot"]')!;
			expect(dot.dataset.indicator).toBe('role:planner');
			expect(dot.className).toContain('bg-dot-blue');
			expect(dot.className).toContain('motion-safe:animate-pulse');
			expect(dot.getAttribute('aria-label')).toBe(
				'planning: the planner (claude-code, claude-opus-4-5)'
			);
		});

		it('shows closing-out in place of implementing while the story’s close-out runs', () => {
			const activity = {
				state: 'working' as const,
				run: { ...run, story: 'S-0048', agent: 'agent-S-0048' }
			};
			component = render({ ...base, closeout: { job: 'J-0001', tier: 'go-test' } }, { activity });
			expect(keys()).toEqual(['closing-out']);
			const dot = document.querySelector<HTMLElement>('[data-testid="agent-dot"]')!;
			expect(dot.dataset.state).toBe('working');
			expect(dot.getAttribute('aria-label')).toBe('closing out go-test (job J-0001)');
			unmount(component);
			component = render(
				{ ...base, rebase: { step: 'closing out', tier: 'vitest', job: 'J-0002' } },
				{ activity, roles: [{ ...planner, run: { ...planner.run, item: 'S-0048' } }] }
			);
			expect(keys()).toEqual(['closing-out', 'role:planner']);
		});

		// ADR-0357 §3: the card reflects its story's deploy and checks run while each runs
		it('shows a blue ship’s wheel while the story deploys and a blue checklist while its checks run', () => {
			vi.spyOn(Date, 'now').mockReturnValue(Date.parse('2026-12-09T10:02:00Z'));
			const activity = {
				state: 'working' as const,
				run: { ...run, story: 'S-0048', agent: 'agent-S-0048' }
			};
			component = render(
				{
					...base,
					deploy: { step: 'build-web', started: '2026-12-09T10:00:00Z' },
					checks: { step: 'go-test', started: '2026-12-09T10:01:30Z' }
				},
				{ activity }
			);
			vi.restoreAllMocks();
			expect(keys()).toEqual(['implementing', 'deploying', 'checking']);
			const dot = (key: string) =>
				document.querySelector<HTMLElement>(`[data-testid="agent-dot"][data-indicator="${key}"]`)!;
			for (const key of ['deploying', 'checking']) {
				expect(dot(key).className).toContain('bg-dot-blue');
				expect(dot(key).className).toContain('motion-safe:animate-pulse');
			}
			expect(dot('deploying').getAttribute('aria-label')).toBe('deploying: build-web, 2m');
			expect(dot('checking').getAttribute('aria-label')).toBe('running checks: go-test, 30s');
			unmount(component);
			// a deploy before its first step, and on no card but a story's
			component = render({ ...base, deploy: { started: '2026-12-09T10:00:00Z' } });
			expect(keys()).toEqual(['deploying']);
			unmount(component);
			component = render({
				...base,
				id: 'E-0009',
				type: 'epic',
				deploy: { started: '2026-12-09T10:00:00Z' },
				checks: { started: '2026-12-09T10:00:00Z' }
			});
			expect(keys()).toEqual([]);
		});
	});
});
