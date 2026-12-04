import { describe, expect, it } from 'vitest';
import { cardMenu } from './cardmenu';
import type { StoryActivity } from './activity';
import { addedStateFlow, baselineFlow, renamedFlow, testingFlow } from './lanes.fixture';

// S-0202: a board card's menu offers what the item's page does, to a writer
describe('a card’s menu', () => {
	const story = { id: 'S-0202', type: 'story', status: 'backlog', blocked: false };
	const writer = { flow: baselineFlow, writable: true, agentEnabled: true, planEnabled: false };
	const labels = (...args: Parameters<typeof cardMenu>) => cardMenu(...args).map((e) => e.label);
	const failed: StoryActivity = {
		state: 'failed',
		run: {
			story: 'S-0202',
			command: 'claude',
			agent: 'agent-S-0202',
			started: '2026-10-03T08:00:00Z',
			ended: '2026-10-03T08:30:00Z',
			outcome: 'failed'
		}
	};

	it('offers Finalize on a writable draft story only', () => {
		expect(labels({ ...story, draft: true }, writer)).toContain('Finalize');
		expect(labels({ ...story, draft: false }, writer)).not.toContain('Finalize');
		expect(labels(story, writer)).not.toContain('Finalize');
		expect(labels({ ...story, type: 'task', draft: true }, writer)).not.toContain('Finalize');
		expect(labels({ ...story, type: 'epic', draft: true }, writer)).not.toContain('Finalize');
		expect(labels({ ...story, draft: true, archived: true }, writer)).not.toContain('Finalize');
		expect(labels({ ...story, draft: true }, { ...writer, writable: false })).not.toContain(
			'Finalize'
		);
	});
	it('offers only Open on a read-only board', () => {
		const reader = { flow: baselineFlow, writable: false, agentEnabled: true, planEnabled: true };
		expect(cardMenu({ ...story, status: 'ready', draft: true }, reader)).toEqual([
			{ action: 'open', label: 'Open' }
		]);
		expect(labels({ ...story, status: 'in-progress', blocked: true }, reader)).toEqual(['Open']);
	});
	it('offers Unblock on a blocked item, else Block…', () => {
		expect(labels(story, writer)).toContain('Block…');
		expect(labels(story, writer)).not.toContain('Unblock');
		expect(labels({ ...story, blocked: true }, writer)).toContain('Unblock');
		expect(labels({ ...story, blocked: true }, writer)).not.toContain('Block…');
	});
	it('offers no Block… or Cancel… on a done or cancelled item, nor anything on an archived one', () => {
		expect(labels({ ...story, status: 'done' }, writer)).toEqual(['Open']);
		expect(labels({ ...story, status: 'cancelled' }, writer)).toEqual(['Open', 'Archive']);
		expect(labels({ ...story, archived: true, blocked: true }, writer)).toEqual(['Open']);
	});
	// S-0343: a cancelled card stays on the board until it is archived
	it('offers Archive, last, on a writable cancelled item not archived, of any type', () => {
		for (const type of ['story', 'task', 'epic'])
			expect(cardMenu({ ...story, type, status: 'cancelled' }, writer).at(-1)).toEqual({
				action: 'archive',
				label: 'Archive'
			});
		expect(labels({ ...story, status: 'cancelled', blocked: true }, writer)).toEqual([
			'Open',
			'Unblock',
			'Archive'
		]);
		for (const status of ['backlog', 'ready', 'in-progress', 'review', 'done'])
			expect(labels({ ...story, status }, writer)).not.toContain('Archive');
		expect(labels({ ...story, status: 'cancelled', archived: true }, writer)).not.toContain(
			'Archive'
		);
		expect(labels({ ...story, status: 'cancelled' }, { ...writer, writable: false })).toEqual([
			'Open'
		]);
	});
	it('offers the story page’s agent action, with the agent action on', () => {
		expect(cardMenu({ ...story, status: 'ready' }, writer)).toContainEqual({
			action: 'agent',
			label: 'Start agent',
			agent: 'start'
		});
		expect(
			cardMenu({ ...story, status: 'in-progress' }, { ...writer, activity: failed })
		).toContainEqual({ action: 'agent', label: 'Retry', agent: 'restart' });
		expect(
			cardMenu({ ...story, status: 'ready' }, { ...writer, agentEnabled: false }).map(
				(e) => e.action
			)
		).not.toContain('agent');
		expect(
			cardMenu({ ...story, type: 'task', status: 'ready' }, writer).map((e) => e.action)
		).not.toContain('agent');
	});
	// S-0263: Plan, as an epic's or a story's page offers it while the plan host action is on
	it('offers Plan on an open epic or story with the plan host action on', () => {
		const planner = { ...writer, planEnabled: true };
		expect(cardMenu(story, planner)).toContainEqual({ action: 'plan', label: 'Plan' });
		expect(labels({ ...story, type: 'epic', id: 'E-0016' }, planner)).toContain('Plan');
		expect(labels({ ...story, status: 'in-progress', blocked: true }, planner)).toContain('Plan');
		expect(labels({ ...story, type: 'task', id: 'T-0834' }, planner)).not.toContain('Plan');
		expect(labels(story, writer)).not.toContain('Plan');
		for (const status of ['done', 'cancelled']) {
			expect(labels({ ...story, status }, planner)).not.toContain('Plan');
			expect(labels({ ...story, type: 'epic', status }, planner)).not.toContain('Plan');
		}
		expect(labels({ ...story, archived: true }, planner)).not.toContain('Plan');
		expect(labels(story, { ...planner, writable: false })).not.toContain('Plan');
	});
	it('lists Open, Finalize, the agent, Plan, Block… or Unblock, then Cancel…', () => {
		expect(cardMenu({ ...story, status: 'ready', draft: true }, writer)).toEqual([
			{ action: 'open', label: 'Open' },
			{ action: 'finalize', label: 'Finalize' },
			{ action: 'agent', label: 'Start agent', agent: 'start' },
			{ action: 'block', label: 'Block…' },
			{ action: 'cancel', label: 'Cancel…' }
		]);
		expect(labels({ ...story, status: 'ready' }, { ...writer, planEnabled: true })).toEqual([
			'Open',
			'Start agent',
			'Plan',
			'Block…',
			'Cancel…'
		]);
		expect(labels({ ...story, status: 'in-progress', blocked: true }, writer)).toEqual([
			'Open',
			'Unblock',
			'Cancel…'
		]);
	});
	// S-0869: an open epic's card filters the board by it, or clears that filter, read-only or not
	it('offers Filter by this epic after Open on an open epic not archived, writable or not', () => {
		const epic = { ...story, id: 'E-0016', type: 'epic', status: 'in-progress' };
		const planner = { ...writer, planEnabled: true };
		expect(cardMenu(epic, planner).slice(0, 3)).toEqual([
			{ action: 'open', label: 'Open' },
			{ action: 'filter', label: 'Filter by this epic' },
			{ action: 'plan', label: 'Plan' }
		]);
		expect(labels(epic, { ...writer, writable: false })).toEqual(['Open', 'Filter by this epic']);
		for (const status of ['backlog', 'ready', 'review'])
			expect(labels({ ...epic, status }, writer)).toContain('Filter by this epic');
	});
	it('offers Clear epic filter on the epic the board is filtered by', () => {
		const epic = { ...story, id: 'E-0016', type: 'epic', status: 'ready' };
		expect(cardMenu(epic, { ...writer, epic: 'E-0016' })[1]).toEqual({
			action: 'filter',
			label: 'Clear epic filter'
		});
		expect(labels(epic, { ...writer, epic: 'E-0017' })).toContain('Filter by this epic');
		expect(labels(epic, { ...writer, epic: null })).toContain('Filter by this epic');
	});
	it('offers no epic filter on a closed or archived epic, nor on a story or task', () => {
		const epic = { ...story, id: 'E-0016', type: 'epic' };
		const filters = (...args: Parameters<typeof cardMenu>) =>
			cardMenu(...args).filter((e) => e.action === 'filter');
		expect(filters({ ...epic, status: 'done' }, writer)).toEqual([]);
		expect(filters({ ...epic, status: 'cancelled' }, writer)).toEqual([]);
		expect(filters({ ...epic, archived: true }, writer)).toEqual([]);
		expect(filters({ ...epic, status: 'dropped' }, { ...writer, flow: renamedFlow })).toEqual([]);
		expect(filters(story, writer)).toEqual([]);
		expect(filters({ ...story, type: 'task', id: 'T-0001' }, writer)).toEqual([]);
	});
	// S-0758: open, cancelled, and the agent's action are the kinds of the card's state, not its name
	it("reads the card's state from the flow's lanes and moves", () => {
		const added = { ...writer, flow: addedStateFlow };
		expect(labels({ ...story, status: 'testing' }, added)).toEqual(['Open', 'Block…', 'Cancel…']);
		expect(labels({ ...story, status: 'testing' }, { ...added, activity: failed })).toContain(
			'Retry'
		);
		expect(
			labels({ ...story, status: 'doing' }, { ...writer, flow: testingFlow, activity: failed })
		).toContain('Retry');
		const dropped = {
			...writer,
			flow: {
				...baselineFlow,
				lanes: baselineFlow.lanes.map((l) =>
					l.kind === 'cancelled' ? { ...l, name: 'dropped', title: 'dropped' } : l
				)
			}
		};
		expect(labels({ ...story, status: 'dropped' }, dropped)).toEqual(['Open', 'Archive']);
		expect(labels({ ...story, status: 'cancelled' }, dropped)).toEqual([
			'Open',
			'Block…',
			'Cancel…'
		]);
	});
});
