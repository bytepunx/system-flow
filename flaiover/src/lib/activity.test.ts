import { describe, expect, it } from 'vitest';
import {
	activityLine,
	agentAction,
	anyRunning,
	askedLine,
	askedTitle,
	elsewhereLine,
	holdLine,
	holdWaitsFor,
	orchestratorLine,
	orchestratorRunning,
	reasonParts,
	retryable,
	shareLine,
	shareTitle,
	startable,
	startableHere,
	stoppable,
	storyActivity,
	waitingReason,
	waitingReasons,
	type HostAgent,
	type StoryActivity
} from './activity';
import { addedStateFlow, baselineFlow, testingFlow } from './lanes.fixture';

const run = {
	story: 'S-0104',
	harness: 'claude-code',
	model: 'claude-haiku-4-5',
	command: 'claude',
	agent: 'agent-S-0104',
	started: '2026-09-23T18:00:00Z'
};

describe('agent activity (S-0104)', () => {
	it('says what the agent is doing, with which harness and model, and why', () => {
		const a: StoryActivity = {
			state: 'waiting',
			why: 'waiting for an answer to TH-0001: Which port?',
			run
		};
		expect(activityLine(a)).toBe(
			'agent waiting (claude-code, claude-haiku-4-5): waiting for an answer to TH-0001: Which port?'
		);
		expect(
			activityLine({ state: 'working', run: { ...run, harness: undefined, model: undefined } })
		).toBe('agent working (claude)');
		expect(
			activityLine({ state: 'failed', why: 'ended (exit 1) with S-0104 in ready', run })
		).toContain('agent failed (claude-code, claude-haiku-4-5): ended (exit 1)');
	});
	it('knows whether any agent still runs', () => {
		expect(anyRunning(null)).toBe(false);
		expect(
			anyRunning({
				enabled: true,
				state: { command: '', stories: { 'S-0104': { state: 'failed', run } } }
			})
		).toBe(false);
		expect(
			anyRunning({
				enabled: true,
				state: { command: '', stories: { 'S-0104': { state: 'waiting', run } } }
			})
		).toBe(true);
	});
	// S-0874: a role's run under way shows on its item only when its role names an indicator
	it('counts a run under way of a role that names an indicator', () => {
		const role = {
			name: 'planner',
			role: 'plan',
			path: 'design/workflows/roles/planner.md',
			action: { name: 'plan', enabled: true },
			running: [{ ...run, item: 'E-0001' }],
			held: false
		};
		const status = (indicator: { hue: string; icon: string; label: string } | null) => ({
			enabled: true,
			state: { command: '', roles: { planner: { ...role, indicator } } }
		});
		expect(anyRunning(status({ hue: 'blue', icon: 'brain', label: 'planning' }))).toBe(true);
		expect(anyRunning(status(null))).toBe(false);
	});
});

describe('a held story (S-0129)', () => {
	const overlap = {
		code: 'overlap',
		reason:
			'held (overlap): touches flai/cmd/serve, inside flai/cmd which S-0128 (in progress) touches; starts when S-0128 is accepted, cancelled, or sent back'
	};
	const noTouches = {
		code: 'no-touches',
		reason:
			"held (no-touches): declares no touches, so it may change what S-0128 (in progress) and S-0131 (in review) change; starts when it declares touches that overlap no open story's, or when S-0128 and S-0131 are accepted, cancelled, or sent back"
	};
	// a story that never had an agent: flai gives it a run that names only the story
	const standIn = { story: 'S-0129', command: '', agent: '', started: '' };

	it('waits for the stories its reason says clear it, once each', () => {
		expect(holdWaitsFor(overlap)).toEqual(['S-0128']);
		expect(holdWaitsFor(noTouches)).toEqual(['S-0128', 'S-0131']);
		expect(holdWaitsFor({ code: 'overlap', reason: 'held (overlap)' })).toEqual([]);
	});
	// S-0130: after: names the stories to wait for; a note may name the story itself, and a story
	// held by after: and an overlap has two clauses of what clears it
	it('waits for the stories a story names in after, and for an overlap besides', () => {
		const cancelled = {
			code: 'after',
			reason:
				'held (after): waits for S-0004 (cancelled); starts when S-0004 is done; S-0004 was cancelled, so drop it from after: if S-0009 no longer needs it'
		};
		const both = {
			code: 'after',
			reason:
				'held (after): waits for S-0001 (in backlog); starts when S-0001 is done; also held (overlap): touches flai/cmd, inside flai which S-0002 (in progress) touches; starts when S-0002 is accepted, cancelled, or sent back'
		};
		expect(holdWaitsFor(cancelled)).toEqual(['S-0004']);
		expect(holdWaitsFor(both)).toEqual(['S-0001', 'S-0002']);
		expect(holdLine(both)).toEqual({ words: 'held (after)', ids: ['S-0001', 'S-0002'] });
	});
	// S-1052: the stories come beside the words, for the card to link each
	it('puts the code and the stories it waits for on the card, each story as an ID', () => {
		expect(holdLine(overlap)).toEqual({ words: 'held (overlap)', ids: ['S-0128'] });
		expect(holdLine(noTouches)).toEqual({
			words: 'held (no-touches)',
			ids: ['S-0128', 'S-0131']
		});
	});
	it('gives a hold whose reason names no story to wait for its code alone, with no IDs', () => {
		expect(holdLine({ code: 'overlap', reason: 'held (overlap)' })).toEqual({
			words: 'held (overlap)',
			ids: []
		});
		// a story named outside a starts when clause is not one it waits for
		const outside = { code: 'after', reason: 'held (after): see S-0009; starts when touched' };
		expect(holdLine(outside)).toEqual({ words: 'held (after)', ids: [] });
	});
	it('cuts the reason at each story ID so each can be a link', () => {
		expect(
			reasonParts('touches x, which S-0128 (in progress) touches; starts when S-0128 is')
		).toEqual([
			{ text: 'touches x, which ' },
			{ text: 'S-0128', id: 'S-0128' },
			{ text: ' (in progress) touches; starts when ' },
			{ text: 'S-0128', id: 'S-0128' },
			{ text: ' is' }
		]);
	});
	it('cuts out each /settings path that names a Configuration page, so it can be a link (ADR-0261)', () => {
		expect(
			reasonParts(
				"S-0042's harness is the host's command, and none is set for this project: set it on the dashboard's Harnesses page, /settings/harnesses, or with flai serve agent set"
			)
		).toEqual([
			{ text: 'S-0042', id: 'S-0042' },
			{
				text: "'s harness is the host's command, and none is set for this project: set it on the dashboard's Harnesses page, "
			},
			{ text: '/settings/harnesses', page: 'harnesses' },
			{ text: ', or with flai serve agent set' }
		]);
		expect(reasonParts('set the default agent on /settings/agents.')).toEqual([
			{ text: 'set the default agent on ' },
			{ text: '/settings/agents', page: 'agents' },
			{ text: '.' }
		]);
	});
	it("cuts out each log path whole, a story's ID in its name kept in it (S-0785)", () => {
		const log = '/home/op/.flai/serve/agents/flow-S-0042-20261003T100000Z.log';
		expect(reasonParts(`S-0042 failed; read ${log}, then /settings/agents`)).toEqual([
			{ text: 'S-0042', id: 'S-0042' },
			{ text: ' failed; read ' },
			{ text: log, log },
			{ text: ', then ' },
			{ text: '/settings/agents', page: 'agents' }
		]);
	});
	it('leaves a /settings path that names no page as text', () => {
		expect(reasonParts('see /settings/nowhere or https://host/settings/agents')).toEqual([
			{ text: 'see /settings/nowhere or https://host/settings/agents' }
		]);
	});
	it('cuts out every kind of artifact ID, beside its log paths and settings pages (S-1049)', () => {
		const log = '/home/op/.flai/serve/agents/flow-S-0042-20261003T100000Z.log';
		expect(
			reasonParts(`waits for TH-1595 under ADR-0017; read ${log}, then set it on /settings/agents`)
		).toEqual([
			{ text: 'waits for ' },
			{ text: 'TH-1595', id: 'TH-1595' },
			{ text: ' under ' },
			{ text: 'ADR-0017', id: 'ADR-0017' },
			{ text: '; read ' },
			{ text: log, log },
			{ text: ', then set it on ' },
			{ text: '/settings/agents', page: 'agents' }
		]);
	});
	it('keeps an ID inside a repository path in its text (S-1049)', () => {
		expect(reasonParts('S-0042 touches wip/threads/TH-1595-plan.md and wip/S-0042/notes')).toEqual([
			{ text: 'S-0042', id: 'S-0042' },
			{ text: ' touches wip/threads/TH-1595-plan.md and wip/S-0042/notes' }
		]);
	});
	it('gives a reason with no ID, page, or log as one text part (S-1049)', () => {
		expect(reasonParts('no agent command is set')).toEqual([{ text: 'no agent command is set' }]);
	});
	it('says the hold, not an agent with no name', () => {
		expect(
			activityLine({ state: 'waiting', why: overlap.reason, run: standIn, hold: overlap })
		).toBe(overlap.reason);
	});
	it('shows held stories while the agent action is off, and every story while it is on', () => {
		const stories: Record<string, StoryActivity> = {
			'S-0104': { state: 'working', run },
			'S-0129': { state: 'waiting', run: standIn, hold: overlap }
		};
		expect(Object.keys(storyActivity({ enabled: true, state: { command: '', stories } }))).toEqual([
			'S-0104',
			'S-0129'
		]);
		expect(Object.keys(storyActivity({ enabled: false, state: { command: '', stories } }))).toEqual(
			['S-0129']
		);
		expect(storyActivity(null)).toEqual({});
		expect(storyActivity({ enabled: false })).toEqual({});
	});
});

// S-0338: a held story's holders whose agents were asked about the hold, and a story started on a
// share
describe('a hold asked about, and a share', () => {
	const asked = [
		{ by: 'S-0232', conversation: 'MS-0012', at: '2026-10-08T09:00:00Z' },
		{ by: 'S-0240', conversation: 'MS-0013', at: '2026-10-08T09:05:00Z' }
	];
	const share = {
		holder: 'S-0232',
		held: 'S-0338',
		paths: ['flaiover/src/lib/activity.ts', 'flai/cmd/serve.go'],
		split: 'S-0338 changes the hold types; S-0232 leaves them alone',
		by: 'agent-S-0232',
		at: '2026-10-08T09:10:00Z',
		conversation: 'MS-0012'
	};

	// S-1052: the holder comes beside the words, for the card to link it
	it('names the holder asked on the card, as an ID', () => {
		expect(askedLine(asked[0])).toEqual({ words: 'asked', ids: ['S-0232'] });
		expect(askedLine(asked[1])).toEqual({ words: 'asked', ids: ['S-0240'] });
	});
	it('keeps a holder that is no artifact ID in the words, with no IDs', () => {
		expect(askedLine({ ...asked[0], by: 'agent-S-0232' })).toEqual({
			words: 'asked agent-S-0232',
			ids: []
		});
		expect(askedLine({ ...asked[0], by: 'S-12' })).toEqual({ words: 'asked S-12', ids: [] });
	});
	it('says in the title whose agent was asked, where, and when', () => {
		expect(askedTitle(asked[0])).toBe(
			'the agent of S-0232 was asked about the hold in MS-0012 at 2026-10-08T09:00:00Z'
		);
	});
	it('names the shared paths and the holder on the card, the holder as an ID', () => {
		expect(shareLine(share)).toEqual({
			words: 'shares flaiover/src/lib/activity.ts, flai/cmd/serve.go with',
			ids: ['S-0232']
		});
	});
	it('keeps an ID inside a shared path in the words, and a holder that is no ID too', () => {
		expect(shareLine({ ...share, paths: ['wip/agents/S-0232.md'] })).toEqual({
			words: 'shares wip/agents/S-0232.md with',
			ids: ['S-0232']
		});
		expect(shareLine({ ...share, holder: 'someone' })).toEqual({
			words: 'shares flaiover/src/lib/activity.ts, flai/cmd/serve.go with someone',
			ids: []
		});
	});
	it('says in the title who shared, when, in which conversation, and the split', () => {
		expect(shareTitle(share)).toBe(
			'S-0232 shares flaiover/src/lib/activity.ts, flai/cmd/serve.go with S-0338, by agent-S-0232 at 2026-10-08T09:10:00Z in MS-0012: S-0338 changes the hold types; S-0232 leaves them alone'
		);
		expect(shareTitle({ ...share, conversation: undefined })).toBe(
			'S-0232 shares flaiover/src/lib/activity.ts, flai/cmd/serve.go with S-0338, by agent-S-0232 at 2026-10-08T09:10:00Z: S-0338 changes the hold types; S-0232 leaves them alone'
		);
	});
});

// S-0177, ADR-0064: a story in progress that this host has had no agent for
describe('a story begun elsewhere', () => {
	const elsewhere = { by: 'alex', at: '2026-10-01T07:40:00Z', agent: 'agent-S-0173' };
	const begun: StoryActivity = {
		state: 'waiting',
		why: 'begun by agent-S-0173 on another host at 2026-10-01T07:40:00Z; no agent here',
		run: { story: 'S-0173', command: '', agent: 'agent-S-0173', started: '' },
		elsewhere
	};
	it('says by whom and where, flai’s why with when', () => {
		expect(elsewhereLine(elsewhere)).toBe('begun by agent-S-0173 on another host; no agent here');
		expect(elsewhereLine({ ...elsewhere, host: 'far-away' })).toBe(
			'begun by agent-S-0173 on far-away; no agent here'
		);
		expect(elsewhereLine({ ...elsewhere, host: 'here', here: true })).toBe(
			'begun by agent-S-0173 on this host, outside flai serve; no agent here'
		);
		expect(elsewhereLine({ by: 'alex', at: '' })).toBe(
			'begun by alex on another host; no agent here'
		);
		expect(activityLine(begun)).toBe(begun.why);
	});
	it('is shown while the agent action is off, and is no agent to ask about again', () => {
		const h = { enabled: false, state: { command: '', stories: { 'S-0173': begun } } };
		expect(Object.keys(storyActivity(h))).toEqual(['S-0173']);
		expect(anyRunning(h)).toBe(false);
		expect(stoppable(begun)).toBe(false);
	});
});

describe('stopping an agent (S-0170)', () => {
	const run = { story: 'S-0170', command: 'claude', agent: 'agent-S-0170', started: 't', pid: 7 };
	it('can stop an agent that runs, or that ended waiting for an answer', () => {
		expect(stoppable({ state: 'working', run })).toBe(true);
		expect(stoppable({ state: 'waiting', run, thread: 'TH-0001' })).toBe(true);
		expect(
			stoppable({
				state: 'waiting',
				run: { ...run, ended: 'e', outcome: 'asked', thread: 'TH-0001' },
				thread: 'TH-0001'
			})
		).toBe(true);
	});
	it('cannot stop what has no process and no answer to wait for', () => {
		expect(stoppable(undefined)).toBe(false);
		expect(stoppable({ state: 'worked', run: { ...run, ended: 'e', outcome: 'worked' } })).toBe(
			false
		);
		expect(stoppable({ state: 'failed', run: { ...run, ended: 'e', outcome: 'failed' } })).toBe(
			false
		);
		// a retry queued for room
		expect(
			stoppable({ state: 'waiting', run: { ...run, ended: 'e', outcome: 'failed', queued: 'q' } })
		).toBe(false);
		// a held story's stand-in
		expect(
			stoppable({
				state: 'waiting',
				run: { ...run, started: '' },
				hold: { code: 'overlap', reason: 'held' }
			})
		).toBe(false);
		// already stopped
		expect(stoppable({ state: 'working', run: { ...run, stopped: 's' } })).toBe(false);
	});
	it('says the operator stopped it', () => {
		const stopped: StoryActivity = {
			state: 'failed',
			why: 'stopped by the operator at s',
			run: { ...run, harness: 'claude-code', ended: 'e', outcome: 'stopped', stopped: 's' }
		};
		expect(activityLine(stopped)).toBe('agent stopped by the operator (claude-code)');
	});
});

// S-0202: one rule for what a writer may have flai do for a story's agent, on its page and its card
describe("a story's agent action", () => {
	const failed: StoryActivity = {
		state: 'failed',
		run: { ...run, ended: '2026-09-23T18:30:00Z', outcome: 'failed' }
	};
	const hold = { code: 'overlap', reason: 'held (overlap)' };
	const standIn = { story: 'S-0104', command: '', agent: '', started: '' };
	const held: StoryActivity = { state: 'waiting', run: standIn, hold };
	const heldFailed: StoryActivity = { ...held, run: failed.run };
	const working: StoryActivity = { state: 'working', run };
	const begun: StoryActivity = {
		state: 'waiting',
		run: { ...standIn, agent: 'agent-S-0104' },
		elsewhere: { by: 'alex', at: '2026-10-01T07:40:00Z' }
	};
	const retry = { action: 'restart', label: 'Retry' };
	const start = { action: 'start', label: 'Start agent' };
	const startHere = { action: 'restart', label: 'Start agent' };

	it('retries a failed agent of a story in ready or in progress, held or not', () => {
		expect(agentAction(failed, true, 'ready', true, baselineFlow)).toEqual(retry);
		expect(agentAction(failed, true, 'in-progress', true, baselineFlow)).toEqual(retry);
		expect(agentAction(heldFailed, true, 'ready', true, baselineFlow)).toEqual(retry);
		expect(retryable(failed, true, 'review', true, baselineFlow)).toBe(false);
		expect(retryable(working, true, 'in-progress', true, baselineFlow)).toBe(false);
	});
	it('retries an agent the operator stopped, for a story in progress (I-0278)', () => {
		const stopped: StoryActivity = {
			state: 'failed',
			why: 'stopped by the operator at 2026-11-07T06:24:57Z',
			run: {
				...run,
				ended: '2026-11-07T06:25:00Z',
				exit: 143,
				outcome: 'stopped',
				stopped: '2026-11-07T06:24:57Z'
			}
		};
		expect(retryable(stopped, true, 'in-progress', true, baselineFlow)).toBe(true);
		expect(agentAction(stopped, true, 'in-progress', true, baselineFlow)).toEqual(retry);
	});
	it('starts the agent of a story in ready that has had none, held or not', () => {
		expect(agentAction(undefined, true, 'ready', true, baselineFlow)).toEqual(start);
		expect(agentAction(held, true, 'ready', true, baselineFlow)).toEqual(start);
		expect(startable(undefined, true, 'backlog', true, baselineFlow)).toBe(false);
		expect(startable(undefined, true, 'in-progress', true, baselineFlow)).toBe(false);
		expect(startable(working, true, 'ready', true, baselineFlow)).toBe(false);
		expect(startable(heldFailed, true, 'ready', true, baselineFlow)).toBe(false);
	});
	it('starts one here for a story in progress begun elsewhere', () => {
		expect(agentAction(begun, true, 'in-progress', true, baselineFlow)).toEqual(startHere);
		expect(startableHere(begun, true, 'ready', true, baselineFlow)).toBe(false);
		expect(startableHere(undefined, true, 'in-progress', true, baselineFlow)).toBe(false);
	});
	it('offers nothing to a reader, with the action off, or for a story in another status', () => {
		for (const [a, status] of [
			[failed, 'in-progress'],
			[undefined, 'ready'],
			[begun, 'in-progress']
		] as const) {
			expect(agentAction(a, true, status, false, baselineFlow)).toBeNull();
			expect(agentAction(a, false, status, true, baselineFlow)).toBeNull();
		}
		expect(agentAction(failed, true, 'done', true, baselineFlow)).toBeNull();
		expect(agentAction(undefined, true, 'backlog', true, baselineFlow)).toBeNull();
		expect(agentAction(working, true, 'in-progress', true, baselineFlow)).toBeNull();
	});
	it("reads the status's kind and moves from the flow, not its name (S-0758)", () => {
		expect(agentAction(failed, true, 'testing', true, addedStateFlow)).toEqual(retry);
		expect(agentAction(begun, true, 'testing', true, addedStateFlow)).toEqual(startHere);
		expect(startable(undefined, true, 'testing', true, addedStateFlow)).toBe(false);
		expect(agentAction(undefined, true, 'ready', true, addedStateFlow)).toEqual(start);
		expect(agentAction(begun, true, 'doing', true, testingFlow)).toEqual(startHere);
		expect(agentAction(failed, true, 'review', true, addedStateFlow)).toBeNull();
	});
});

describe("the orchestrator's run (S-0218)", () => {
	const o = { ...run, story: '', agent: 'orchestrator', model: 'claude-opus-5-5' };
	it('runs until it ends or fails to start, and says how it ended', () => {
		expect(orchestratorRunning(null)).toBe(false);
		expect(orchestratorRunning(o)).toBe(true);
		expect(orchestratorLine(o)).toBe('orchestrator working (claude-code, claude-opus-5-5)');
		const ended = { ...o, ended: '2026-09-23T19:00:00Z' };
		expect(orchestratorRunning(ended)).toBe(false);
		expect(orchestratorLine({ ...ended, outcome: 'worked' })).toBe(
			'orchestrator ended (claude-code, claude-opus-5-5)'
		);
		expect(orchestratorLine({ ...ended, outcome: 'stopped' })).toBe(
			'orchestrator stopped by the operator (claude-code, claude-opus-5-5)'
		);
		expect(orchestratorLine({ ...ended, outcome: 'failed', why: 'exit status 1' })).toBe(
			'orchestrator failed (claude-code, claude-opus-5-5): exit status 1'
		);
		expect(orchestratorRunning({ ...o, error: 'not found' })).toBe(false);
	});
});

describe('why ready stories wait for an agent (S-1072)', () => {
	const clear = {
		method: 'budget.clear',
		params: { provider: 'claude-code me' },
		label: 'Clear the hold',
		follow: { kind: 'answer' },
		host_action: 'agent',
		enabled: true
	};
	const room = 'the in-progress limit leaves no room for S-0104, S-0105';
	const held = 'S-100 waits: claude-code is held for its budget; clear the hold';
	const state = (s: object): HostAgent => ({ enabled: true, state: { command: '', ...s } });
	const served = state({
		waiting: `${room}; ${held}`,
		waits: [
			{ why: room, stories: ['S-0104', 'S-0105'] },
			{ why: held, stories: ['S-100'], actions: [clear, { label: 'no method' }] }
		]
	});

	it("finds a story's reason among several, its words whole and its actions read", () => {
		// the words hold a "; ", which the split of waiting would cut, and an action that is not one
		expect(waitingReason(served, 'S-100')).toEqual({
			why: held,
			stories: ['S-100'],
			actions: [clear]
		});
	});
	it('gives one reason to each of the stories it is about', () => {
		const both = { why: room, stories: ['S-0104', 'S-0105'], actions: [] };
		expect(waitingReason(served, 'S-0104')).toEqual(both);
		expect(waitingReason(served, 'S-0105')).toEqual(both);
	});
	it("does not take one story's ID that begins another's, nor a story the words only name", () => {
		expect(waitingReason(served, 'S-10')).toBeUndefined();
		const named = state({ waits: [{ why: 'S-0104 waits for S-0133', stories: ['S-0104'] }] });
		expect(waitingReason(named, 'S-0133')).toBeUndefined();
	});
	it('gives every reason in order', () => {
		expect(waitingReasons(served).map((w) => w.why)).toEqual([room, held]);
		expect(waitingReasons(state({}))).toEqual([]);
		expect(waitingReasons(null)).toEqual([]);
	});
	it('splits the waiting of an older flai, which sends no waits, with no actions', () => {
		const older = state({ waiting: `S-100 names no harness; ${room}` });
		expect(waitingReasons(older)).toEqual([
			{ why: 'S-100 names no harness', stories: ['S-100'], actions: [] },
			{ why: room, stories: ['S-0104', 'S-0105'], actions: [] }
		]);
		expect(waitingReason(older, 'S-0105')?.why).toBe(room);
		expect(waitingReason(older, 'S-10')).toBeUndefined();
	});
});
