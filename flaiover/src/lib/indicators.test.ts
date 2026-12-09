import { describe, expect, it } from 'vitest';
import BotIcon from '@lucide/svelte/icons/bot';
import BrainIcon from '@lucide/svelte/icons/brain';
import ShipWheelIcon from '@lucide/svelte/icons/ship-wheel';
import {
	BUILT_IN,
	HUES,
	ICONS,
	hueClass,
	iconOf,
	itemIndicators,
	legendIndicators,
	roleKeys,
	roleRunsByItem,
	type IndicatorSource
} from './indicators';
import type { RawRoleState } from './roles';
import type { StoryActivity } from './activity';

const run = {
	story: 'S-0104',
	harness: 'claude-code',
	model: 'claude-haiku-4-5',
	command: 'claude',
	agent: 'agent-S-0104',
	started: '2026-12-05T18:00:00Z'
};
const keys = (src: IndicatorSource) => itemIndicators(src).map((i) => i.key);

describe('the built-in indicators (S-0874)', () => {
	it('gives each its hue, its icon, and whether it pulses, from one table', () => {
		expect(BUILT_IN.map((i) => [i.key, i.hue, i.icon, i.pulses])).toEqual([
			['implementing', 'green', 'pencil', true],
			['closing-out', 'green', 'test-tube', true],
			['deploying', 'blue', 'helm', true],
			['checking', 'blue', 'checklist', true],
			['collaborating', 'green', 'conversation', true],
			['asking', 'orange', 'question', false],
			['held', 'yellow', 'hourglass', false],
			['failed', 'red', 'cross', false]
		]);
		for (const i of BUILT_IN) {
			expect(HUES).toContain(i.hue);
			expect(ICONS[i.icon], i.icon).toBeDefined();
			expect(i.label).not.toBe('');
			expect(i.meaning).not.toBe('');
		}
	});

	it('draws every icon flai names, and an unknown hue or icon grey with the bot', () => {
		// flai/internal/roles IndicatorIcons
		const flaiIcons = [
			'brain',
			'pencil',
			'hourglass',
			'question',
			'conversation',
			'test-tube',
			'cross',
			'search',
			'eye',
			'wrench',
			'shield',
			'sparkles',
			'bot',
			'book',
			'merge',
			'rocket',
			'bug',
			'checklist',
			'helm'
		];
		expect(Object.keys(ICONS).sort()).toEqual(flaiIcons.sort());
		expect(iconOf('brain')).toBe(BrainIcon);
		// a ship's wheel, not the Helm project's logo (ADR-0357 §3)
		expect(iconOf('helm')).toBe(ShipWheelIcon);
		expect(iconOf('telescope')).toBe(BotIcon);
		expect(hueClass('blue')).toBe('bg-dot-blue text-on-dot-blue');
		expect(hueClass('teal')).toBe('bg-dot-grey text-on-dot-grey');
	});
});

describe('an item’s indicators (S-0874)', () => {
	it('shows implementing while the story’s agent works, with its activity line', () => {
		const [i] = itemIndicators({ activity: { state: 'working', run } });
		expect(i).toMatchObject({ key: 'implementing', hue: 'green', icon: 'pencil', pulses: true });
		expect(i.state).toBe('working');
		expect(i.title).toBe('agent working (claude-code, claude-haiku-4-5)');
	});

	it('shows asking while the agent waits on the operator', () => {
		const activity: StoryActivity = {
			state: 'waiting',
			why: 'waiting for an answer to TH-0001',
			thread: 'TH-0001',
			run
		};
		const shown = itemIndicators({ activity });
		expect(shown.map((i) => [i.key, i.hue, i.pulses])).toEqual([['asking', 'orange', false]]);
		expect(shown[0].title).toBe(
			'agent waiting (claude-code, claude-haiku-4-5): waiting for an answer to TH-0001'
		);
	});

	it('shows collaborating while it waits on another story’s agent, asking too when both', () => {
		const waits: StoryActivity = {
			state: 'waiting',
			why: 'waits on S-0004',
			waits_on: ['S-0004'],
			conversations: ['MS-0002'],
			run
		};
		expect(keys({ activity: waits })).toEqual(['collaborating']);
		expect(keys({ activity: { ...waits, waits_on: undefined } })).toEqual(['collaborating']);
		const both = itemIndicators({ activity: { ...waits, thread: 'TH-0001' } });
		expect(both.map((i) => i.key)).toEqual(['collaborating', 'asking']);
		expect(both[0].title).toBe('collaborating with the agents of S-0004 in MS-0002');
		expect(both.every((i) => i.state === 'waiting')).toBe(true);
	});

	it('shows held for a hold and for any other wait', () => {
		const hold = { code: 'overlap', reason: 'held (overlap): starts when S-0133 is accepted' };
		const held = itemIndicators({ activity: { state: 'waiting', why: hold.reason, run, hold } });
		expect(held.map((i) => [i.key, i.hue, i.icon])).toEqual([['held', 'yellow', 'hourglass']]);
		expect(held[0].title).toBe(hold.reason);
		// queued for room, blocked, held on its image, or begun elsewhere
		expect(keys({ activity: { state: 'waiting', why: 'queued for room', run } })).toEqual(['held']);
		const elsewhere = { by: 'agent-S-0104', at: '2026-12-05T18:00:00Z' };
		expect(keys({ activity: { state: 'waiting', run, elsewhere } })).toEqual(['held']);
	});

	it('shows failed for an agent that failed or was stopped, nothing for one that finished', () => {
		expect(keys({ activity: { state: 'failed', why: 'exit 1', run } })).toEqual(['failed']);
		const stopped = { ...run, outcome: 'stopped' as const };
		const [i] = itemIndicators({ activity: { state: 'failed', run: stopped } });
		expect(i.title).toBe('agent stopped by the operator (claude-code, claude-haiku-4-5)');
		expect(keys({ activity: { state: 'worked', run } })).toEqual([]);
		expect(keys({})).toEqual([]);
	});

	it('shows closing-out in place of implementing while the close-out runs', () => {
		const working: StoryActivity = { state: 'working', run };
		const closeout = { job: 'J-0007', tier: 'go-test' };
		const shown = itemIndicators({ activity: working, closeout });
		expect(shown.map((i) => [i.key, i.icon, i.state])).toEqual([
			['closing-out', 'test-tube', 'working']
		]);
		expect(shown[0].title).toBe('closing out go-test (job J-0007)');
		const [untiered] = itemIndicators({ closeout: { job: 'J-0007' } });
		expect(untiered.title).toBe('closing out (job J-0007)');
		// rebase and resolve's close-out, and not its other steps
		const rebase = { step: 'closing out', tier: 'vitest', round: 2, rounds: 3, job: 'J-0008' };
		const [rebasing] = itemIndicators({ activity: working, rebase });
		expect([rebasing.key, rebasing.title]).toEqual([
			'closing-out',
			'rebase and resolve closing out vitest (job J-0008)'
		]);
		expect(keys({ activity: working, rebase: { step: 'rebasing' } })).toEqual(['implementing']);
		// the agent waits on its close-out: no held beside it, but a question still shows
		const waiting: StoryActivity = { state: 'waiting', run };
		expect(keys({ activity: waiting, closeout })).toEqual(['closing-out']);
		expect(keys({ activity: { ...waiting, thread: 'TH-0001' }, closeout })).toEqual([
			'closing-out',
			'asking'
		]);
	});

	// ADR-0357 §3: a story's deploy and its checks run, each a pulsing blue dot while it runs
	it('shows deploying and checking while the story’s deploy and checks run run', () => {
		const now = Date.parse('2026-12-09T10:02:30Z');
		const deploy = { step: 'build-web', started: '2026-12-09T10:00:00Z' };
		const checks = { step: 'go-test', started: '2026-12-09T10:02:15Z' };
		const working: StoryActivity = { state: 'working', run };
		const shown = itemIndicators({ activity: working, deploy, checks, now });
		expect(shown.map((i) => [i.key, i.hue, i.icon, i.pulses, i.state])).toEqual([
			['implementing', 'green', 'pencil', true, 'working'],
			['deploying', 'blue', 'helm', true, undefined],
			['checking', 'blue', 'checklist', true, undefined]
		]);
		expect(shown[1].title).toBe('deploying: build-web, 2m');
		expect(shown[2].title).toBe('running checks: go-test, 15s');
		// before its first step, and with a start that cannot be read
		const [first] = itemIndicators({ deploy: { started: '2026-12-09T10:00:00Z' }, now });
		expect(first.title).toBe('deploying, 2m');
		const [unread] = itemIndicators({ checks: { step: 'vitest', started: 'soon' }, now });
		expect(unread.title).toBe('running checks: vitest');
		expect(keys({})).toEqual([]);
	});

	it('shows each role run under way with its role’s indicator, pulsing, after the agent', () => {
		const planner = {
			name: 'planner',
			indicator: { hue: 'blue', icon: 'brain', label: 'planning' },
			run: { ...run, agent: 'planner-S-0104', item: 'S-0104' }
		};
		const reviewer = {
			name: 'reviewer',
			indicator: { hue: 'teal', icon: 'telescope', label: 'reviewing' },
			run: { ...run, harness: undefined, model: undefined, item: 'S-0104' }
		};
		const roles = [planner, reviewer];
		const shown = itemIndicators({ activity: { state: 'working', run }, roles });
		expect(shown.map((i) => [i.key, i.hue, i.icon, i.pulses])).toEqual([
			['implementing', 'green', 'pencil', true],
			['role:planner', 'blue', 'brain', true],
			['role:reviewer', 'grey', 'bot', true]
		]);
		expect(shown[1].title).toBe('planning: the planner (claude-code, claude-haiku-4-5)');
		expect(shown[1].state).toBeUndefined();
		expect(shown[2].title).toBe('reviewing: the reviewer (claude)');
	});
});

describe('the roles’ indicators (S-0874)', () => {
	const role = (name: string, extra: Partial<RawRoleState>): RawRoleState => ({
		name,
		role: name,
		path: `design/workflows/roles/${name}.md`,
		action: { name, enabled: true },
		held: false,
		...extra
	});
	const planRun = (item: string) => ({ ...run, item, agent: `planner-${item}` });
	const roles: Record<string, RawRoleState> = {
		planner: role('planner', {
			indicator: { hue: 'blue', icon: 'brain', label: 'planning' },
			running: [planRun('E-0001'), planRun('S-0002'), { ...planRun('E-0001'), started: 'later' }]
		}),
		orchestrator: role('orchestrator', { indicator: null, running: [run] }),
		auditor: role('auditor', {
			indicator: { hue: 'purple', icon: 'shield', label: 'auditing' },
			running: [{ ...run, item: 'S-0002' }, { ...run }]
		}),
		curator: role('curator', { running: null })
	};

	it('gives the runs under way by item, once a role, of the roles that name an indicator', () => {
		const by = roleRunsByItem(roles);
		expect(Object.keys(by).sort()).toEqual(['E-0001', 'S-0002']);
		expect(by['E-0001'].map((r) => r.name)).toEqual(['planner']);
		expect(by['S-0002'].map((r) => r.name)).toEqual(['auditor', 'planner']);
		expect(by['E-0001'][0].indicator.label).toBe('planning');
		expect(roleRunsByItem(null)).toEqual({});
	});

	it('names each role with an indicator in the legend, after the built-in ones', () => {
		const ks = roleKeys(roles);
		expect(ks.map((k) => k.name)).toEqual(['auditor', 'planner']);
		expect(legendIndicators(ks).map((i) => i.key)).toEqual([
			...BUILT_IN.map((i) => i.key),
			'role:auditor',
			'role:planner'
		]);
		expect(legendIndicators(ks).at(-1)).toMatchObject({ hue: 'blue', icon: 'brain', pulses: true });
	});
});
