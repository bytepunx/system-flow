// Behaviour tests for how the pages of the agents that work stories (S-0950) shape what flai
// answers: the story's agent's runs and the log made of them, a sub-agent's role, the settings
// host action, and the agent host action.

import { describe, expect, it } from 'vitest';
import type { AgentRun, HostAgent, StoryActivity } from './activity';
import {
	AGENTS_SETTINGS_PAGE,
	SETTINGS_ENABLE,
	agentAction,
	agentRestarts,
	type AgentRestarts,
	emptyActivity,
	restartsLimit,
	runEntries,
	settingsAction,
	storyAgentActivity,
	storyAgentName,
	storyAgentRuns,
	storyAgentView,
	subAgentStories,
	subAgentView
} from './storyagents';

const run = (story: string, started: string, more: Partial<AgentRun> = {}): AgentRun => ({
	story,
	agent: `claude-${story}`,
	command: 'claude',
	harness: 'claude-code',
	model: 'opus',
	started,
	...more
});

const status = (stories: Record<string, Partial<StoryActivity>>): HostAgent => ({
	enabled: true,
	state: { command: 'claude', stories: stories as Record<string, StoryActivity> }
});

const worked = run('S-0001', '2026-12-01T10:00:00Z', {
	ended: '2026-12-01T10:30:00Z',
	outcome: 'worked',
	why: 'moved to review'
});
const working = run('S-0002', '2026-12-02T09:00:00Z');
const failed = run('S-0003', '2026-12-01T12:00:00Z', { error: 'no harness named codex' });

const page = { page: 1, size: 20 };

describe('storyAgentName', () => {
	it('names the three agents and nothing else', () => {
		expect(storyAgentName('story-agent')).toBe('story-agent');
		expect(storyAgentName('explorer')).toBe('explorer');
		expect(storyAgentName('verifier')).toBe('verifier');
		for (const name of ['planner', 'explore', 'Story-agent', ''])
			expect(storyAgentName(name)).toBeNull();
	});
});

describe('settingsAction', () => {
	it('is on only when project.info says the action is, with the command either way', () => {
		expect(settingsAction({ host_actions: { settings: true } })).toEqual({
			enabled: true,
			command: 'flai serve enable settings'
		});
		expect(settingsAction({ host_actions: { analyze: true } }).enabled).toBe(false);
		expect(settingsAction({ host_actions: null })).toEqual({
			enabled: false,
			command: SETTINGS_ENABLE
		});
		expect(settingsAction(null).enabled).toBe(false);
	});
});

describe('agentAction', () => {
	it('names the agent host action, not the command that turns it on (ADR-0402 § 4)', () => {
		expect(agentAction({ enabled: true })).toEqual({ enabled: true, action: 'agent' });
		expect(agentAction({ enabled: false })).toEqual({ enabled: false, action: 'agent' });
		expect(agentAction(null)).toEqual({ enabled: false, action: 'agent' });
		expect(JSON.stringify(agentAction(null))).not.toContain('flai serve enable');
	});
});

describe('storyAgentRuns', () => {
	it("gives each story's run newest first by its start, with its state and no cost", () => {
		const runs = storyAgentRuns(
			status({
				'S-0001': { state: 'worked', run: worked },
				'S-0002': { state: 'waiting', why: 'waits on TH-0001', run: working },
				'S-0003': { state: 'failed', run: failed }
			})
		);
		expect(runs.map((r) => [r.story, r.state])).toEqual([
			['S-0002', 'waiting'],
			['S-0003', 'failed'],
			['S-0001', 'worked']
		]);
		expect(runs[0]).toMatchObject({ ...working, state_why: 'waits on TH-0001' });
		expect(runs[2]).toMatchObject(worked);
		expect(runs[2].state_why).toBeUndefined();
		for (const r of runs)
			expect(r.cost).toEqual({ cost: 0, seconds: 0, estimated: false, count: 0 });
	});

	it('leaves out a story with no run, or a stand-in that never started', () => {
		const runs = storyAgentRuns(
			status({
				'S-0001': { state: 'worked', run: worked },
				'S-0004': { state: 'waiting', why: 'held', run: { story: 'S-0004' } as AgentRun },
				'S-0005': { state: 'waiting', run: null as unknown as AgentRun }
			})
		);
		expect(runs.map((r) => r.story)).toEqual(['S-0001']);
	});

	it('is none when flai has no stories or could not say', () => {
		expect(storyAgentRuns(null)).toEqual([]);
		expect(storyAgentRuns({ enabled: false })).toEqual([]);
	});
});

describe('runEntries', () => {
	it('gives an ended run an entry at its start and one at its end with how and why', () => {
		expect(runEntries(worked)).toEqual([
			{
				at: worked.started,
				summary: 'S-0001: started',
				items: ['S-0001'],
				seconds: 0,
				cost: 0,
				estimated: false
			},
			{
				at: worked.ended,
				summary: 'S-0001: worked — moved to review',
				items: ['S-0001'],
				seconds: 1800,
				cost: 0,
				estimated: false
			}
		]);
	});

	it('gives a run under way its start alone, and one that could not start its error', () => {
		expect(runEntries(working).map((e) => e.summary)).toEqual(['S-0002: started']);
		expect(runEntries(failed).map((e) => e.summary)).toEqual([
			'S-0003: could not start — no harness named codex'
		]);
	});

	it('says ended for a run flai recorded no outcome of', () => {
		const e = runEntries({ ...working, ended: '2026-12-02T09:01:00Z' });
		expect(e.map((x) => x.summary)).toEqual(['S-0002: started', 'S-0002: ended']);
	});
});

describe('storyAgentActivity', () => {
	it('logs the runs oldest first with their totals', () => {
		const doc = storyAgentActivity([working, worked, failed]);
		expect(doc).toMatchObject({
			kind: 'story-agent',
			accrued_cost: 0,
			accrued_seconds: 1800,
			tasks_completed: 1,
			last_run: working.started,
			path: ''
		});
		expect(doc.entries.map((e) => e.summary)).toEqual([
			'S-0001: started',
			'S-0001: worked — moved to review',
			'S-0003: could not start — no harness named codex',
			'S-0002: started'
		]);
	});

	it('is an empty log with no runs', () => {
		expect(storyAgentActivity([])).toEqual(emptyActivity('story-agent'));
	});
});

describe('storyAgentView', () => {
	it('answers the runs, the settings, the action, and the page of its log asked for', () => {
		const view = storyAgentView(
			status({
				'S-0001': { state: 'worked', run: worked },
				'S-0002': { state: 'working', run: working }
			}),
			{
				host_actions: { settings: true },
				agent: { harness: 'claude-code', model: 'opus', roles: { explore: { model: 'haiku' } } },
				agent_restarts: { limit: 3, source: 'project' }
			},
			{ page: 1, size: 2 }
		);
		expect(view).toMatchObject({
			name: 'story-agent',
			title: 'Story agent',
			settings_action: { enabled: true, command: SETTINGS_ENABLE },
			agent_action: { enabled: true, action: 'agent' },
			settings: {
				auto_restarts: { limit: 3, source: 'project' },
				agent: { harness: 'claude-code', model: 'opus' }
			},
			activity_page: { page: 1, size: 2, total: 3 }
		});
		expect(view.runs.map((r) => r.story)).toEqual(['S-0002', 'S-0001']);
		expect(view.activity.entries.map((e) => e.summary)).toEqual([
			'S-0002: started',
			'S-0001: worked — moved to review'
		]);
	});

	it('reads as off with no default agent when project.info could not be asked', () => {
		const view = storyAgentView(null, null, page);
		expect(view.settings).toEqual({ auto_restarts: null, agent: null });
		expect(view.settings_action.enabled).toBe(false);
		expect(view.agent_action.enabled).toBe(false);
		expect(view.runs).toEqual([]);
		expect(view.activity_page).toEqual({ page: 1, size: 20, total: 0 });
	});
});

describe('agentRestarts', () => {
	it('gives the limit in effect and its source as project.info says them', () => {
		for (const source of ['project', 'host', 'default'] as const)
			expect(agentRestarts({ agent_restarts: { limit: 0, source } })).toEqual({
				limit: 0,
				source
			});
	});

	it('is null when an older flai gives none, or one not well formed', () => {
		expect(agentRestarts(null)).toBeNull();
		expect(agentRestarts({})).toBeNull();
		expect(agentRestarts({ agent_restarts: null })).toBeNull();
		const bad = [
			{ limit: -1, source: 'host' },
			{ limit: 1.5, source: 'host' },
			{ limit: 2, source: 'story' }
		] as unknown as AgentRestarts[];
		for (const r of bad) expect(agentRestarts({ agent_restarts: r })).toBeNull();
	});
});

describe('restartsLimit', () => {
	it('reads a whole number of 0 or more, and nothing else', () => {
		expect(restartsLimit('0')).toBe(0);
		expect(restartsLimit(' 3 ')).toBe(3);
		for (const typed of ['', '-1', '1.5', '2e1', 'two', '1,000', '99999999999999999999'])
			expect(restartsLimit(typed)).toBeNull();
	});
});

describe('subAgentView', () => {
	const info = {
		host_actions: { settings: false },
		agent: {
			harness: 'claude-code',
			roles: { explore: { harness: 'claude-code', model: 'haiku' }, verify: { model: 'sonnet' } }
		}
	};

	it("answers the role's harness and model, the settings page, and no recorded stories", () => {
		expect(subAgentView('explorer', info, page)).toEqual({
			name: 'explorer',
			title: 'Explorer',
			role: 'explore',
			settings_action: { enabled: false, command: SETTINGS_ENABLE },
			agent_action: { enabled: false, action: 'agent' },
			settings: { harness: 'claude-code', model: 'haiku', page: AGENTS_SETTINGS_PAGE },
			stories: [],
			recorded: false,
			activity: emptyActivity('explorer'),
			activity_page: { page: 1, size: 20, total: 0 }
		});
		expect(subAgentView('verifier', info, page)).toMatchObject({
			name: 'verifier',
			title: 'Verifier',
			role: 'verify',
			settings: { harness: null, model: 'sonnet', page: '/settings/agents' }
		});
	});

	it('gives null for a role the default agent does not set, or with no answer', () => {
		expect(subAgentView('verifier', { agent: { harness: 'codex' } }, page).settings).toEqual({
			harness: null,
			model: null,
			page: AGENTS_SETTINGS_PAGE
		});
		expect(subAgentView('explorer', null, page).settings_action.enabled).toBe(false);
	});

	it('says whether the agent host action is on, as agent.status says', () => {
		expect(subAgentView('verifier', info, page, { enabled: true }).agent_action.enabled).toBe(true);
		expect(subAgentView('verifier', info, page, null).agent_action.enabled).toBe(false);
	});

	// S-0958: the stories whose usage records the sub-agent's runs, from usage.subagents (ADR-0370)
	const story = (id: string, last: string, more: Record<string, unknown> = {}) => ({
		id,
		title: `Story ${id}`,
		status: 'done',
		runs: 2,
		calls: 14,
		cost: 0.42,
		last,
		...more
	});

	it('lists the stories flai answers, newest first, ties by ID descending, as recorded', () => {
		const view = subAgentView('explorer', info, page, null, {
			type: 'explorer',
			stories: [
				story('S-0940', '2026-12-10T09:00:00Z'),
				story('S-0958', '2026-12-12T08:00:00Z', { status: 'in-progress', runs: 5, cost: 1.25 }),
				story('S-0941', '2026-12-10T09:00:00Z'),
				story('S-0930', '')
			]
		});
		expect(view.recorded).toBe(true);
		expect(view.stories.map((s) => s.id)).toEqual(['S-0958', 'S-0941', 'S-0940', 'S-0930']);
		expect(view.stories[0]).toEqual({
			id: 'S-0958',
			title: 'Story S-0958',
			status: 'in-progress',
			runs: 5,
			calls: 14,
			cost: 1.25,
			last: '2026-12-12T08:00:00Z'
		});
	});

	it("answers the verifier's stories as flai gives them for its type", () => {
		const view = subAgentView('verifier', info, page, null, {
			type: 'verifier',
			stories: [story('S-0950', '2026-12-11T20:00:00Z', { runs: 1, calls: 31, cost: 2.1 })]
		});
		expect(view.recorded).toBe(true);
		expect(view.stories).toEqual([
			{
				id: 'S-0950',
				title: 'Story S-0950',
				status: 'done',
				runs: 1,
				calls: 31,
				cost: 2.1,
				last: '2026-12-11T20:00:00Z'
			}
		]);
	});

	it('drops a story not well formed, and reads no title, status, or time as empty', () => {
		const stories = subAgentStories({
			stories: [
				null,
				'S-0001',
				{ title: 'no ID', runs: 1, calls: 1, cost: 0 },
				story('', '2026-12-01T00:00:00Z'),
				story('S-0002', '2026-12-01T00:00:00Z', { runs: '3' }),
				story('S-0003', '2026-12-01T00:00:00Z', { calls: -1 }),
				story('S-0004', '2026-12-01T00:00:00Z', { cost: Number.NaN }),
				{ id: 'S-0005', runs: 1, calls: 3, cost: 0.01 }
			]
		});
		expect(stories).toEqual([
			{ id: 'S-0005', title: '', status: '', runs: 1, calls: 3, cost: 0.01, last: '' }
		]);
	});

	it('is recorded with no stories when flai answers none', () => {
		const answers = [
			{ type: 'explorer', stories: [] },
			{ type: 'explorer', stories: null }
		];
		for (const usage of answers) {
			const view = subAgentView('explorer', info, page, null, usage);
			expect(view.recorded).toBe(true);
			expect(view.stories).toEqual([]);
		}
	});

	it('is not recorded, with no stories, when flai could not answer the read', () => {
		const view = subAgentView('verifier', info, page, null, null);
		expect(view.recorded).toBe(false);
		expect(view.stories).toEqual([]);
	});
});
