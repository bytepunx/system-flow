// Behaviour tests for how the strategic agents' pages read an activity log and runs (S-0228), on
// the orchestrator's and the analyzer's runs; planner.test.ts covers the planner's.

import { describe, expect, it, vi } from 'vitest';
import {
	ACTIVITY_PAGE_SIZE_KEY,
	activityCount,
	activityDocument,
	activityPageAsked,
	activityPages,
	activityQuery,
	costRuns,
	currentRun,
	keepPageSize,
	keepRunsPageSize,
	keptPageSize,
	keptRunsPageSize,
	newestFirst,
	outcomeWord,
	overruleRows,
	pageActivity,
	pageList,
	pageRuns,
	pastRuns,
	RUNS_PAGE_SIZE,
	RUNS_PAGE_SIZE_KEY,
	RUNS_PAGE_SIZES,
	runCost,
	runsCount,
	runsNewestFirst,
	streamRole,
	type ActivityDocument,
	type ActivityEntry,
	type AnalyzerRun,
	type OrchestratorRun,
	type RoleRun
} from './strategic';

const entry = (at: string, cost: number, seconds: number, estimated = false): ActivityEntry => ({
	at,
	summary: `promoted S-0252 at ${at}: cost of delay 60.81 USD a week, first under policy cod`,
	items: ['S-0252'],
	seconds,
	cost,
	estimated
});

const orchestrator = (started: string, more: Partial<OrchestratorRun> = {}): OrchestratorRun => ({
	story: '',
	agent: 'orchestrator',
	command: 'claude',
	started,
	...more
});

const analyzer = (started: string, more: Partial<AnalyzerRun> = {}): AnalyzerRun => ({
	story: '',
	agent: 'analyzer',
	command: 'claude',
	focus: 'risk',
	started,
	...more
});

describe('strategic (S-0228)', () => {
	it("reads the orchestrator's document with a missing log, or an entry with no items, as empty lists", () => {
		const doc = {
			kind: 'orchestrator' as const,
			accrued_cost: 0,
			accrued_seconds: 0,
			tasks_completed: 0,
			last_run: '',
			path: 'wip/agents/orchestrator.md',
			refusals: [{ at: '2026-10-03T10:00:00Z', call: 'flai push', needs: '' }]
		};
		expect(activityDocument({ ...doc, entries: null }).entries).toEqual([]);
		expect(activityDocument(doc).entries).toEqual([]);
		const read = activityDocument({
			...doc,
			entries: [{ ...entry('2026-10-03T10:00:00Z', 1, 60), items: null }]
		});
		expect(read.entries[0].items).toEqual([]);
		expect(read.entries[0].summary).toContain('first under policy cod');
		expect(read.refusals).toEqual(doc.refusals);
		expect(read.kind).toBe('orchestrator');
	});

	it('lists the log and the runs newest first, leaving what it was given as it was', () => {
		const log = [
			entry('2026-10-01T09:00:00Z', 1, 10),
			entry('2026-10-03T09:00:00Z', 3, 30),
			entry('2026-10-02T09:00:00Z', 2, 20)
		];
		expect(newestFirst(log).map((e) => e.cost)).toEqual([3, 2, 1]);
		expect(log.map((e) => e.cost)).toEqual([1, 3, 2]);
		const runs = [
			analyzer('2026-10-01T09:00:00Z', { focus: 'intent' }),
			analyzer('2026-10-03T09:00:00Z', { focus: 'risk' }),
			analyzer('2026-10-02T09:00:00Z', { focus: 'all' })
		];
		expect(runsNewestFirst(runs).map((r) => r.focus)).toEqual(['risk', 'all', 'intent']);
		expect(runs.map((r) => r.focus)).toEqual(['intent', 'risk', 'all']);
	});

	it('costs a run by the entries that ended while it ran, its first and last seconds included', () => {
		const r = analyzer('2026-10-03T10:00:00.700Z', {
			ended: '2026-10-03T10:30:12.400Z',
			outcome: 'worked',
			report: 'design/analysis/2026-10-03-risk.md'
		});
		const log = [
			entry('2026-10-03T09:59:59Z', 100, 100),
			entry('2026-10-03T10:00:00Z', 1, 10),
			entry('2026-10-03T10:30:13Z', 2.5, 20, true),
			entry('2026-10-03T10:30:14Z', 100, 100)
		];
		expect(runCost(r, log)).toEqual({ cost: 3.5, seconds: 30, estimated: true, count: 2 });
		expect(runCost(r, [])).toEqual({ cost: 0, seconds: 0, estimated: false, count: 0 });
	});

	it("costs the orchestrator's run under way up to now, and a run that could not start as nothing", () => {
		const now = new Date('2026-10-03T11:00:00Z');
		const log = [
			entry('2026-10-03T10:10:00Z', 1, 10),
			entry('2026-10-03T10:40:00Z', 2, 20),
			entry('2026-10-03T11:00:01Z', 9, 90)
		];
		expect(runCost(orchestrator('2026-10-03T10:00:00Z'), log, now)).toEqual({
			cost: 3,
			seconds: 30,
			estimated: false,
			count: 2
		});
		const failed = orchestrator('2026-10-03T10:00:00Z', { error: 'claude: not found' });
		expect(runCost(failed, log, now).count).toBe(0);
	});

	it('lists every run newest first, each with its own cost', () => {
		const runs = [
			orchestrator('2026-10-01T10:00:00Z', { ended: '2026-10-01T12:00:00Z', outcome: 'stopped' }),
			orchestrator('2026-10-03T10:00:00Z', { ended: '2026-10-03T12:00:00Z', outcome: 'failed' })
		];
		const log = [entry('2026-10-01T11:00:00Z', 1, 300), entry('2026-10-03T11:00:00Z', 2, 300)];
		const past = pastRuns(runs, log);
		expect(past.map((p) => [p.run.started, p.cost.cost])).toEqual([
			['2026-10-03T10:00:00Z', 2],
			['2026-10-01T10:00:00Z', 1]
		]);
		expect(pastRuns([], log)).toEqual([]);
	});

	it('finds the newest run under way, passing over ended runs and runs that could not start', () => {
		const ended = orchestrator('2026-10-01T10:00:00Z', {
			ended: '2026-10-01T10:05:00Z',
			held: true
		});
		const older = orchestrator('2026-10-02T10:00:00Z');
		const newer = orchestrator('2026-10-03T10:00:00Z');
		const failed = orchestrator('2026-10-04T10:00:00Z', { error: 'claude: not found' });
		expect(currentRun([ended, older, failed, newer])).toBe(newer);
		expect(currentRun([ended, failed])).toBeNull();
		expect(currentRun<AnalyzerRun>([])).toBeNull();
	});

	it('says how a run went in a word', () => {
		const at = '2026-10-03T10:00:00Z';
		const done = { ended: '2026-10-03T10:05:00Z' };
		expect(outcomeWord(analyzer(at))).toBe('running');
		expect(outcomeWord(analyzer(at, { error: 'claude: not found' }))).toBe('could not start');
		expect(outcomeWord(orchestrator(at, { ...done, outcome: 'stopped', held: true }))).toBe(
			'stopped'
		);
		expect(outcomeWord(analyzer(at, { ...done, outcome: 'worked' }))).toBe('worked');
		expect(outcomeWord(analyzer(at, done))).toBe('ended');
	});

	// S-0420: a role page reads any role's stream by its name, and its runs as any other's
	it("reads a stream by the orchestrator's or the analyzer's verb, or by any role's name", () => {
		for (const role of ['orchestrate', 'analyze', 'reviewer', 'code-reviewer', 'a1'])
			expect(streamRole(role)).toBe(true);
		for (const role of ['', 'Reviewer', '-x', 'x-', 'a b', 'a/b', 'a_b'])
			expect(streamRole(role)).toBe(false);
	});

	it("costs a role's run on an item, and finds it under way, as any other's", () => {
		const run: RoleRun = {
			item: 'S-0001',
			role: 'review',
			role_name: 'reviewer',
			agent: 'reviewer',
			command: 'claude',
			started: '2026-10-03T10:00:00Z'
		};
		const ended: RoleRun = {
			...run,
			started: '2026-10-03T09:00:00Z',
			ended: '2026-10-03T09:10:00Z'
		};
		expect(currentRun([ended, run])).toBe(run);
		expect(runCost(ended, [entry('2026-10-03T09:05:00Z', 0.5, 60)])).toEqual({
			cost: 0.5,
			seconds: 60,
			estimated: false,
			count: 1
		});
		expect(outcomeWord(ended)).toBe('ended');
	});
});

describe('paging the activity log (S-0947)', () => {
	/** n entries a minute apart from 10:00 on 2026-10-03, oldest first as flai answers them. */
	const logOf = (n: number): ActivityEntry[] =>
		Array.from({ length: n }, (_, i) => ({
			...entry(`2026-10-03T10:${String(i).padStart(2, '0')}:00Z`, 1, 60),
			summary: `entry ${i + 1}`
		}));
	const doc = (entries: ActivityEntry[]): ActivityDocument<'orchestrator'> => ({
		kind: 'orchestrator',
		accrued_cost: 99,
		accrued_seconds: 9000,
		tasks_completed: 45,
		last_run: '2026-10-03T10:44:00Z',
		path: 'wip/agents/orchestrator.md',
		entries,
		refusals: [{ at: '2026-10-03T10:15:00Z', call: 'flai push', needs: '' }]
	});
	const numbered = (from: number, to: number) =>
		Array.from({ length: from - to + 1 }, (_, i) => `entry ${from - i}`);
	const asked = (query: string) => activityPageAsked(new URLSearchParams(query));

	it('reads page 1 and size 20 when the address asks for neither or for no integer', () => {
		expect(asked('')).toEqual({ page: 1, size: 20 });
		expect(asked('page=&size=')).toEqual({ page: 1, size: 20 });
		expect(asked('page=two&size=1.5')).toEqual({ page: 1, size: 20 });
		expect(asked('page=2x&size=1e2')).toEqual({ page: 1, size: 20 });
		expect(asked('page=3&size=50')).toEqual({ page: 3, size: 50 });
	});

	it('holds the size to 1..100 and the page to at least 1', () => {
		expect(asked('size=101')).toEqual({ page: 1, size: 100 });
		expect(asked('size=0')).toEqual({ page: 1, size: 1 });
		expect(asked('size=-5&page=-2')).toEqual({ page: 1, size: 1 });
		expect(asked('page=0')).toEqual({ page: 1, size: 20 });
	});

	it('answers the page asked for newest first, leaving the totals, the path, and the refusals', () => {
		const whole = doc(logOf(45));
		const { activity, activity_page } = pageActivity(whole, { page: 2, size: 20 });
		expect(activity.entries.map((e) => e.summary)).toEqual(numbered(25, 6));
		expect(activity_page).toEqual({ page: 2, size: 20, total: 45 });
		expect({ ...activity, entries: whole.entries }).toEqual(whole);
		expect(whole.entries).toHaveLength(45);
	});

	it('answers the last page for one past it, and page 1 of an empty log', () => {
		const past = pageActivity(doc(logOf(45)), { page: 7, size: 20 });
		expect(past.activity.entries.map((e) => e.summary)).toEqual(numbered(5, 1));
		expect(past.activity_page).toEqual({ page: 3, size: 20, total: 45 });
		const exact = pageActivity(doc(logOf(40)), { page: 3, size: 20 });
		expect(exact.activity_page).toEqual({ page: 2, size: 20, total: 40 });
		const empty = pageActivity(doc([]), { page: 4, size: 10 });
		expect(empty.activity.entries).toEqual([]);
		expect(empty.activity_page).toEqual({ page: 1, size: 10, total: 0 });
	});

	it('counts the pages and says which entries a page shows', () => {
		expect(activityPages({ size: 20, total: 45 })).toBe(3);
		expect(activityPages({ size: 20, total: 40 })).toBe(2);
		expect(activityPages({ size: 20, total: 0 })).toBe(1);
		expect(activityCount({ page: 2, size: 20, total: 57 })).toBe('Entries 21–40 of 57');
		expect(activityCount({ page: 3, size: 20, total: 57 })).toBe('Entries 41–57 of 57');
		expect(activityCount({ page: 1, size: 20, total: 1 })).toBe('Entry 1 of 1');
		expect(activityCount({ page: 1, size: 20, total: 0 })).toBe('No entries');
	});

	// S-0956: the assistant keeps no log, so its Activity tab pages its runs the same way.
	it('pages runs newest first, holding the size and the page as the log is held', () => {
		const runs = Array.from({ length: 45 }, (_, i) =>
			orchestrator(`2026-10-03T10:${String(i).padStart(2, '0')}:00Z`, { agent: `run ${i + 1}` })
		);
		const agents = (p: { runs: OrchestratorRun[] }) => p.runs.map((r) => r.agent);
		const named = (from: number, to: number) =>
			Array.from({ length: from - to + 1 }, (_, i) => `run ${from - i}`);
		const second = pageRuns(runs, { page: 2, size: 20 });
		expect(agents(second)).toEqual(named(25, 6));
		expect(second.page).toEqual({ page: 2, size: 20, total: 45 });
		expect(runs[0].agent).toBe('run 1');
		const past = pageRuns(runs, { page: 9, size: 20 });
		expect(agents(past)).toEqual(named(5, 1));
		expect(past.page).toEqual({ page: 3, size: 20, total: 45 });
		expect(pageRuns(runs, { page: 0, size: 500 }).page).toEqual({ page: 1, size: 100, total: 45 });
		expect(pageRuns([], { page: 4, size: 10 })).toEqual({
			runs: [],
			page: { page: 1, size: 10, total: 0 }
		});
	});

	// S-0966: every Runs pane pages its list, in the order it was given.
	it('pages any list in the order given, holding the size and the page as runs are held', () => {
		const list = Array.from({ length: 60 }, (_, i) => i + 1);
		const third = pageList(list, { page: 3, size: 25 });
		expect(third.items).toEqual(list.slice(50));
		expect(third.page).toEqual({ page: 3, size: 25, total: 60 });
		expect(pageList(list, { page: 7, size: 25 })).toEqual(third);
		expect(pageList(list, { page: -1, size: 0 })).toEqual({
			items: [1],
			page: { page: 1, size: 1, total: 60 }
		});
		expect(pageList(list, { page: 1, size: 500 }).page).toEqual({ page: 1, size: 100, total: 60 });
		expect(pageList([], { page: 2, size: 25 })).toEqual({
			items: [],
			page: { page: 1, size: 25, total: 0 }
		});
		expect(list[0]).toBe(1);
	});

	it('says which runs a page shows', () => {
		expect(runsCount({ page: 1, size: 20, total: 57 })).toBe('Runs 1–20 of 57');
		expect(runsCount({ page: 3, size: 20, total: 57 })).toBe('Runs 41–57 of 57');
		expect(runsCount({ page: 2, size: 20, total: 21 })).toBe('Run 21 of 21');
		expect(runsCount({ page: 1, size: 20, total: 0 })).toBe('No runs');
	});

	it('asks an endpoint for a page by its query', () => {
		expect(activityQuery({ page: 2, size: 50 })).toBe('?page=2&size=50');
	});

	it('costs each run from the whole log, in the order given, leaving the runs as they were', () => {
		const log = logOf(45);
		const runs = [
			orchestrator('2026-10-03T10:30:00Z', { ended: '2026-10-03T10:44:00Z' }),
			orchestrator('2026-10-03T10:00:00Z', { ended: '2026-10-03T10:09:30Z' })
		];
		const costed = costRuns(runs, log);
		expect(costed.map((r) => [r.started, r.cost.count, r.cost.cost])).toEqual([
			['2026-10-03T10:30:00Z', 15, 15],
			['2026-10-03T10:00:00Z', 10, 10]
		]);
		expect(costed[0]).toMatchObject(runs[0]);
		expect(runs[0]).not.toHaveProperty('cost');
	});

	it("prefers the cost a run carries to the page's entries, and costs one that carries none", () => {
		const log = logOf(45);
		const uncosted = (r: OrchestratorRun) => orchestrator(r.started, { ended: r.ended });
		const [early, late] = costRuns(
			[
				orchestrator('2026-10-03T10:00:00Z', { ended: '2026-10-03T10:09:30Z' }),
				orchestrator('2026-10-03T10:30:00Z', { ended: '2026-10-03T10:44:00Z' })
			],
			log
		);
		const page = pageActivity(doc(log), { page: 1, size: 20 }).activity.entries;
		const past = pastRuns([early, late], page);
		expect(past.map((p) => p.cost.count)).toEqual([15, 10]);
		const bare = uncosted(early);
		expect(pastRuns([bare], page)[0].cost.count).toBe(0);
		expect(bare).not.toHaveProperty('cost');
	});

	it('reads the size kept for the session when it is one the log offers, else 20', () => {
		const store = (v: string | null) => ({
			getItem: (k: string) => (k === ACTIVITY_PAGE_SIZE_KEY ? v : null)
		});
		expect(keptPageSize(store('50'))).toBe(50);
		expect(keptPageSize(store('100'))).toBe(100);
		expect(keptPageSize(store('37'))).toBe(20);
		expect(keptPageSize(store('lots'))).toBe(20);
		expect(keptPageSize(store(null))).toBe(20);
		expect(keptPageSize(null)).toBe(20);
		const throwing = {
			getItem: () => {
				throw new Error('denied');
			}
		};
		expect(keptPageSize(throwing)).toBe(20);
	});

	it("keeps the size in the session's store, and reads it from there by default", () => {
		const kept = new Map<string, string>();
		vi.stubGlobal('sessionStorage', {
			getItem: (k: string) => kept.get(k) ?? null,
			setItem: (k: string, v: string) => void kept.set(k, v)
		});
		try {
			expect(keptPageSize()).toBe(20);
			keepPageSize(50);
			expect(kept.get(ACTIVITY_PAGE_SIZE_KEY)).toBe('50');
			expect(keptPageSize()).toBe(50);
			// where the browser has no session storage, nothing is kept and the size is the default
			vi.stubGlobal('sessionStorage', undefined);
			expect(() => keepPageSize(10)).not.toThrow();
			expect(keptPageSize()).toBe(20);
		} finally {
			vi.unstubAllGlobals();
		}
	});

	it('keeps the size in the store given, and ignores one that throws', () => {
		const kept: [string, string][] = [];
		keepPageSize(10, { setItem: (k, v) => void kept.push([k, v]) });
		expect(kept).toEqual([[ACTIVITY_PAGE_SIZE_KEY, '10']]);
		const full = {
			setItem: () => {
				throw new Error('quota exceeded');
			}
		};
		expect(() => keepPageSize(10, full)).not.toThrow();
		expect(() => keepPageSize(10, null)).not.toThrow();
	});

	// S-0966: runs are shown 25 to a page, a size kept apart from the activity log's.
	it('reads the runs size kept for the session when it is one the runs offer, else 25', () => {
		expect(RUNS_PAGE_SIZE).toBe(25);
		expect(RUNS_PAGE_SIZES).toContain(RUNS_PAGE_SIZE);
		const store = (v: string | null) => ({
			getItem: (k: string) => (k === RUNS_PAGE_SIZE_KEY ? v : null)
		});
		expect(keptRunsPageSize(store('50'))).toBe(50);
		expect(keptRunsPageSize(store('10'))).toBe(10);
		expect(keptRunsPageSize(store('20'))).toBe(25);
		expect(keptRunsPageSize(store('lots'))).toBe(25);
		expect(keptRunsPageSize(store(null))).toBe(25);
		expect(keptRunsPageSize(null)).toBe(25);
		const throwing = {
			getItem: () => {
				throw new Error('denied');
			}
		};
		expect(keptRunsPageSize(throwing)).toBe(25);
	});

	it("keeps the runs size under its own key, apart from the log's", () => {
		const kept = new Map<string, string>();
		vi.stubGlobal('sessionStorage', {
			getItem: (k: string) => kept.get(k) ?? null,
			setItem: (k: string, v: string) => void kept.set(k, v)
		});
		try {
			expect(keptRunsPageSize()).toBe(25);
			keepRunsPageSize(100);
			expect([...kept]).toEqual([[RUNS_PAGE_SIZE_KEY, '100']]);
			expect(keptRunsPageSize()).toBe(100);
			expect(keptPageSize()).toBe(20);
			keepPageSize(50);
			expect(keptRunsPageSize()).toBe(100);
		} finally {
			vi.unstubAllGlobals();
		}
		const given: [string, string][] = [];
		keepRunsPageSize(10, { setItem: (k, v) => void given.push([k, v]) });
		expect(given).toEqual([[RUNS_PAGE_SIZE_KEY, '10']]);
		const full = {
			setItem: () => {
				throw new Error('quota exceeded');
			}
		};
		expect(() => keepRunsPageSize(10, full)).not.toThrow();
		expect(() => keepRunsPageSize(10, null)).not.toThrow();
	});
});

describe('the overrule rate (S-1143)', () => {
	const rows = overruleRows({
		classes: [
			{ class: 'design', decisions: 21, overruled: 3, rate: 3 / 21 },
			{ class: 'protected_paths', decisions: 12, overruled: 0, rate: 0 },
			{ class: 'figures', decisions: 0, overruled: 0 },
			{ class: 'moon_phase', decisions: 1, overruled: 1, rate: 1 }
		],
		total: { decisions: 30, overruled: 4, rate: 4 / 30 }
	});

	it('gives each class its counts beside its rate, in the order flai sends', () => {
		expect(rows.classes.map((r) => [r.name, r.counts, r.percent])).toEqual([
			['design', '3 of 21', '14%'],
			['protected paths', '0 of 12', '0%'],
			['figures', 'no decisions', '-'],
			// a class a later flai adds
			['moon phase', '1 of 1', '100%']
		]);
	});

	it('keeps a rate of 0 apart from no rate', () => {
		expect(rows.classes[1].rate).toBe(0);
		expect(rows.classes[2].rate).toBeUndefined();
	});

	it('gives the total as flai counts it, not the sum of the classes', () => {
		expect(rows.total).toEqual({
			name: 'total',
			decisions: 30,
			overruled: 4,
			rate: 4 / 30,
			counts: '4 of 30',
			percent: '13%'
		});
		const none = overruleRows({ classes: [], total: { decisions: 0, overruled: 0 } });
		expect(none.classes).toEqual([]);
		expect(none.total).toMatchObject({ counts: 'no decisions', percent: '-' });
	});
});
