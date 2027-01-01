import { describe, expect, it } from 'vitest';
import { localTime } from './localtime';
import {
	CHECKS_LOG_HREF,
	acceptHolds,
	changesFor,
	criteriaEvidence,
	criteriaOf,
	elapsed,
	jobElapsed,
	jobView,
	itemOfPath,
	threadsNamed,
	blockingThreads,
	klusterView,
	klusterWaiting,
	laneStanding,
	ordinal,
	patchLines,
	patchRuns,
	readNdjson,
	resolveClears,
	runningNote,
	sectionOf,
	toggleCriterion,
	verifyView,
	whoAccepts,
	type AcceptState,
	type Evidence,
	type JobStep,
	type KlusterEvidence,
	type LaneExit,
	type LaneTurn,
	type LaneView,
	type ResolveJob,
	type StateJobStep,
	type VerifyReport
} from './review';
import { reloadHeld } from './reloadhold';

const STORY = `# S-0041 Review

## Goal
Review in one place.

## Acceptance criteria
- [x] A review page per story
- [ ] Accept runs as the designer
* [X] Failures are shown verbatim

## Tasks
- T-0185 Living design
- [ ] not a criterion, it is under Tasks

## Notes
n
`;

describe('review helpers', () => {
	it('reads the acceptance criteria and their ticks, and nothing from other sections', () => {
		expect(criteriaOf(STORY)).toEqual([
			{ checked: true, text: 'A review page per story' },
			{ checked: false, text: 'Accept runs as the designer' },
			{ checked: true, text: 'Failures are shown verbatim' }
		]);
		expect(criteriaOf('# no criteria\n')).toEqual([]);
	});
	it('returns a section up to the next heading', () => {
		expect(sectionOf(STORY, 'Goal')).toBe('Review in one place.');
		expect(sectionOf(STORY, 'goal')).toBe('Review in one place.');
		expect(sectionOf(STORY, 'Notes')).toBe('n');
		expect(sectionOf(STORY, 'Missing')).toBe('');
	});
	it('classifies patch lines', () => {
		const lines = patchLines('@@ -1,2 +1,2 @@\n one\n-two\n+2\n\\ No newline at end of file');
		expect(lines.map((l) => l.kind)).toEqual(['hunk', 'context', 'del', 'add', 'note']);
		expect(patchLines('')).toEqual([]);
	});
	it('takes the sign of an added or removed line out of its text (S-0164)', () => {
		const lines = patchLines(
			'@@ -1,3 +1,3 @@\n one\n-\ttwo\n+-2\n \n\\ No newline at end of file\n'
		);
		expect(lines).toEqual([
			{ kind: 'hunk', sign: '', text: '@@ -1,3 +1,3 @@' },
			{ kind: 'context', sign: '', text: 'one' },
			{ kind: 'del', sign: '-', text: '\ttwo' },
			{ kind: 'add', sign: '+', text: '-2' },
			{ kind: 'context', sign: '', text: '' },
			{ kind: 'note', sign: '', text: '\\ No newline at end of file' }
		]);
	});
	it('gathers consecutive added lines and removed lines into runs (S-0164)', () => {
		const runs = patchRuns(
			'@@ -1,4 +1,5 @@\n-a\n-b\n+c\n+d\n+e\n same\n+f\n@@ -9,2 +10,1 @@\n-g\n last\n'
		);
		expect(runs.map((r) => [r.kind, r.lines.map((l) => l.text)])).toEqual([
			['hunk', ['@@ -1,4 +1,5 @@']],
			['del', ['a', 'b']],
			['add', ['c', 'd', 'e']],
			['context', ['same']],
			['add', ['f']],
			['hunk', ['@@ -9,2 +10,1 @@']],
			['del', ['g']],
			['context', ['last']]
		]);
		expect(patchRuns('')).toEqual([]);
	});
	it('delivers NDJSON lines as they arrive, across chunk boundaries', async () => {
		const enc = new TextEncoder();
		const chunks = [
			'{"event":"progress","st',
			'ep":"merged"}\n{"event":"pro',
			'gress","step":"done"}\nnot json\n{"event":"done"}'
		];
		const body = new ReadableStream<Uint8Array>({
			start(c) {
				for (const ch of chunks) c.enqueue(enc.encode(ch));
				c.close();
			}
		});
		const got: Record<string, unknown>[] = [];
		await readNdjson(new Response(body), (l) => got.push(l));
		expect(got).toEqual([
			{ event: 'progress', step: 'merged' },
			{ event: 'progress', step: 'done' },
			{ event: 'done' }
		]);
	});
});

describe('readNdjson and a reload (S-0942)', () => {
	it('holds a reload back until the response ends, however it ends', async () => {
		let out!: ReadableStreamDefaultController<Uint8Array>;
		const stream = () => new ReadableStream<Uint8Array>({ start: (c) => void (out = c) });
		expect(reloadHeld()).toBe(false);
		const accepted = readNdjson(new Response(stream()), () => {});
		out.enqueue(new TextEncoder().encode('{"event":"progress"}\n'));
		await Promise.resolve();
		expect(reloadHeld()).toBe(true);
		out.close();
		await accepted;
		expect(reloadHeld()).toBe(false);

		const lost = readNdjson(new Response(stream()), () => {});
		expect(reloadHeld()).toBe(true);
		out.error(new Error('gone'));
		await expect(lost).rejects.toThrow('gone');
		expect(reloadHeld()).toBe(false);
	});
});

describe('criteriaEvidence (S-1064)', () => {
	const tick: Evidence = {
		criterion: 'A review page per story',
		commit: '0123456789abcdef0123456789abcdef01234567',
		files: ['flaiover/src/lib/review.ts'],
		test: 'review.test.ts criteriaEvidence',
		by: 'S-1064',
		at: '2026-12-28T20:00:00Z'
	};
	it('matches a ticked criterion to its evidence by its words, the commit short', () => {
		expect(criteriaEvidence(criteriaOf(STORY), [tick])).toEqual([
			{
				commit: '0123456',
				files: ['flaiover/src/lib/review.ts'],
				test: 'review.test.ts criteriaEvidence',
				task: '',
				by: 'S-1064',
				at: '2026-12-28T20:00:00Z'
			},
			null,
			null
		]);
	});
	it('shows a formula step’s task in place of the commit, files, and test', () => {
		const step: Evidence = { ...tick, commit: '', files: null, test: '', task: 'T-0042' };
		expect(criteriaEvidence(criteriaOf(STORY), [step])[0]).toEqual({
			commit: '',
			files: [],
			test: '',
			task: 'T-0042',
			by: 'S-1064',
			at: '2026-12-28T20:00:00Z'
		});
	});
	it('gives none to a criterion unticked, reworded, or ticked with none, and to a story with none', () => {
		const criteria = criteriaOf(STORY);
		const unticked = { ...tick, criterion: 'Accept runs as the designer' };
		const reworded = { ...tick, criterion: 'A review page for each story' };
		expect(criteriaEvidence(criteria, [unticked, reworded])).toEqual([null, null, null]);
		expect(criteriaEvidence(criteria, undefined)).toEqual([null, null, null]);
		expect(criteriaEvidence(criteria, null)).toEqual([null, null, null]);
		expect(criteriaEvidence([], [tick])).toEqual([]);
	});
});

describe('toggleCriterion (S-0085)', () => {
	const body = [
		'## Goal',
		'- [ ] not a criterion',
		'',
		'## Acceptance criteria',
		'- [ ] first',
		'text between',
		'* [x] second',
		'',
		'## Notes',
		'- [ ] nor this'
	].join('\n');
	it('ticks and unticks the nth criterion and nothing else', () => {
		expect(toggleCriterion(body, 0)).toBe(body.replace('- [ ] first', '- [x] first'));
		expect(toggleCriterion(body, 1)).toBe(body.replace('* [x] second', '* [ ] second'));
	});
	it('knows when there is no such criterion', () => {
		expect(toggleCriterion(body, 2)).toBeNull();
		expect(toggleCriterion(body, -1)).toBeNull();
		expect(toggleCriterion('## Goal\n- [ ] x\n', 0)).toBeNull();
	});
});

describe('verifyView (S-0270)', () => {
	const failing: VerifyReport = {
		story: 'S-0270',
		commit: '0123456789abcdef0123',
		base: 'main',
		ran_at: '2026-10-06T22:00:00Z',
		duration_ms: 42100,
		duration: '42.1s',
		passed: false,
		stopped_at: 'flaiover',
		steps: [
			{ name: 'rebase', state: 'passed', duration_ms: 3, duration: '3ms' },
			{ name: 'check', state: 'passed', duration_ms: 1500 },
			{
				name: 'flaiover',
				tier: true,
				state: 'failed',
				duration_ms: 40000,
				duration: '40s',
				findings: [
					{
						name: 'Review > shows it',
						path: 'flaiover/src/lib/x.test.ts',
						line: 12,
						message: 'expected 1\nto be 2'
					},
					{ message: 'exit status 1' }
				],
				omitted: 3
			},
			{ name: 'flai', tier: true, state: 'not-reached', duration_ms: 0 }
		],
		notes: [
			{
				rule: 'stale-narrative',
				level: 'warning',
				path: 'wip/agents/S-0001.md',
				line: 4,
				message: 'not touched in a week'
			}
		]
	};

	it('makes a row per step in order, with its state, duration, and the failed step’s findings', () => {
		const v = verifyView(failing);
		expect(v.rows.map((r) => [r.name, r.tier, r.label, r.duration])).toEqual([
			['rebase', false, 'passed', '3ms'],
			['check', false, 'passed', '1.5s'],
			['flaiover', true, 'failed', '40s'],
			['flai', true, 'not reached', '']
		]);
		expect(v.rows[2].findings).toEqual([
			{ where: 'flaiover/src/lib/x.test.ts:12 Review > shows it', message: 'expected 1\nto be 2' },
			{ where: '', message: 'exit status 1' }
		]);
		expect(v.rows[2].omitted).toBe(3);
		expect(v.rows[0].findings).toEqual([]);
	});

	it('says where it stopped, the commit short, when it ran, and the notes apart', () => {
		const v = verifyView(failing);
		expect(v).toMatchObject({
			passed: false,
			outcome: 'Stopped at flaiover',
			commit: '0123456789ab',
			base: 'main',
			ranAt: '2026-10-06T22:00:00Z',
			duration: '42.1s'
		});
		expect(v.notes).toEqual([
			{ where: 'wip/agents/S-0001.md:4 stale-narrative', message: 'warning: not touched in a week' }
		]);
	});

	it('shows a covered tier as skipped, covered by the tier, with no duration (S-0342)', () => {
		const v = verifyView({
			...failing,
			passed: true,
			stopped_at: undefined,
			steps: [
				{ name: 'integration', tier: true, state: 'passed', duration_ms: 61000, duration: '1m1s' },
				{
					name: 'go-short',
					tier: true,
					state: 'skipped',
					covered_by: 'integration',
					duration_ms: 0
				},
				{ name: 'old', tier: true, state: 'skipped', duration_ms: 0 }
			]
		});
		expect(v.rows.map((r) => [r.name, r.state, r.label, r.duration])).toEqual([
			['integration', 'passed', 'passed', '1m1s'],
			['go-short', 'skipped', 'skipped: covered by integration', ''],
			['old', 'skipped', 'skipped', '']
		]);
	});

	it('shows a tier left to the merge queue as queued, with no duration (ADR-0174)', () => {
		const v = verifyView({
			...failing,
			passed: true,
			stopped_at: undefined,
			steps: [
				{ name: 'go-test', tier: true, state: 'passed', duration_ms: 12000, duration: '12s' },
				{ name: 'smoke', tier: true, state: 'queued', duration_ms: 0 }
			]
		});
		expect(v.rows.map((r) => [r.name, r.state, r.label, r.duration])).toEqual([
			['go-test', 'passed', 'passed', '12s'],
			['smoke', 'queued', 'left to the merge queue', '']
		]);
	});

	it('says a passing report passed every step, with no findings and no notes', () => {
		const v = verifyView({
			...failing,
			passed: true,
			stopped_at: undefined,
			duration: undefined,
			duration_ms: 340,
			steps: [{ name: 'rebase', state: 'passed', duration_ms: 3, findings: [{ message: 'x' }] }],
			notes: undefined
		});
		expect(v.outcome).toBe('Passed every step');
		expect(v.duration).toBe('340ms');
		expect(v.rows[0].findings).toEqual([]);
		expect(v.notes).toEqual([]);
	});

	it('shows a reused tier with the time of the run it comes from in place of its duration, and no findings (S-0341)', () => {
		const v = verifyView({
			...failing,
			passed: false,
			steps: [
				{ name: 'rebase', state: 'passed', duration_ms: 3, duration: '3ms' },
				{
					name: 'flai',
					tier: true,
					state: 'reused',
					duration_ms: 61000,
					duration: '1m1s',
					reused_from: '2026-10-08T11:41:07Z',
					findings: [{ message: 'from the earlier run' }],
					omitted: 2,
					command: ['go', 'test', './...'],
					dir: 'flai',
					exit_code: 0
				},
				{ name: 'flaiover', tier: true, state: 'failed', duration_ms: 40000, duration: '40s' }
			]
		});
		expect(v.rows.map((r) => [r.name, r.tier, r.state, r.label, r.duration])).toEqual([
			['rebase', false, 'passed', 'passed', '3ms'],
			['flai', true, 'reused', 'reused', 'from 2026-10-08 07:41 EDT'],
			['flaiover', true, 'failed', 'failed', '40s']
		]);
		expect(v.rows[1].findings).toEqual([]);
		expect(v.rows[1].omitted).toBe(0);
	});

	it('falls back to a reused tier’s duration when it does not say where it comes from', () => {
		const v = verifyView({
			...failing,
			steps: [{ name: 'flai', tier: true, state: 'reused', duration_ms: 1500 }]
		});
		expect(v.rows[0]).toMatchObject({ label: 'reused', duration: '1.5s', findings: [] });
	});

	describe('after a sync moved the head (I-0384)', () => {
		const job = {
			id: 'S-0270-j2',
			started: '2026-10-06T23:00:00Z',
			head: 'fedcba9876543210fedc',
			step: 'flai verify'
		};

		it('says a report at the head neither moved nor has a close-out running', () => {
			const v = verifyView(failing);
			expect(v).toMatchObject({ reported: true, moved: '', running: '' });
		});

		it('says a report is from before the head moved, to the head the close-out runs at', () => {
			const v = verifyView({ ...failing, moved: true, running: job });
			expect(v.outcome).toBe('Stopped at flaiover');
			expect(v.moved).toBe('This report is from before the head moved to fedcba987654.');
		});

		it('says a report is from before the head moved without naming a head it does not have', () => {
			expect(verifyView({ ...failing, moved: true }).moved).toBe(
				'This report is from before the head moved.'
			);
		});

		it('names the close-out running at the new head: its job, step, and start', () => {
			const v = verifyView({ ...failing, moved: true, running: job });
			expect(v.running).toBe(
				'Close-out running at fedcba987654: job S-0270-j2, at flai verify, since 2026-10-06 19:00 EDT.'
			);
		});

		it('leaves out the head and the step of a job that has not written them', () => {
			const v = verifyView({ ...failing, running: { id: 'job-7', started: job.started } });
			expect(v.running).toBe('Close-out running: job job-7, since 2026-10-06 19:00 EDT.');
		});

		it('says only that a close-out runs while the story has no report yet', () => {
			const v = verifyView({ story: 'S-0270', running: job });
			expect(v).toEqual({
				reported: false,
				passed: false,
				outcome: 'No flai verify result yet',
				commit: '',
				base: '',
				ranAt: '',
				duration: '',
				rows: [],
				suites: [],
				needs: [],
				notes: [],
				moved: '',
				running:
					'Close-out running at fedcba987654: job S-0270-j2, at flai verify, since 2026-10-06 19:00 EDT.'
			});
		});
	});

	describe('by suite (S-0814)', () => {
		const HEAD = 'c0ffee000000000000000000000000000000beef';
		const OLDER = '0dd000000000000000000000000000000000c0de';
		const report: VerifyReport = {
			...failing,
			commit: HEAD,
			passed: true,
			stopped_at: undefined,
			steps: [
				{ name: 'rebase', state: 'passed', duration_ms: 3, duration: '3ms' },
				{ name: 'gofmt', tier: true, state: 'passed', duration_ms: 100, duration: '100ms' },
				{ name: 'go-test', tier: true, state: 'reused', duration_ms: 9000, duration: '9s' },
				{ name: 'vet', tier: true, state: 'passed', duration_ms: 200, duration: '200ms' }
			],
			suite_tiers: [
				{ name: 'static', tiers: ['gofmt', 'vet'], passed: true, at: HEAD },
				{ name: 'behavior', tiers: ['go-test'], passed: true, at: OLDER }
			],
			next: [
				{ to: 'testing', severity: 'warn', suites: ['static', 'behavior'] },
				{ to: 'acceptance-review', all: true, suites: ['static', 'behavior', 'integration'] }
			],
			unpassed: [
				{ name: 'behavior', why: 'passed-at-another-head', at: OLDER },
				{ name: 'integration', why: 'not-run' }
			]
		};

		it('groups the tier rows by suite, in its order, each with its tiers in the order flai ran them', () => {
			const v = verifyView(report);
			expect(v.suites.map((s) => [s.name, s.passed, s.label, s.rows.map((r) => r.name)])).toEqual([
				['static', true, 'passed', ['gofmt', 'vet']],
				['behavior', true, 'passed at 0dd000000000', ['go-test']]
			]);
			expect(v.rows.map((r) => r.name)).toEqual(['rebase', 'gofmt', 'go-test', 'vet']);
		});

		it('says a suite that did not pass, and draws a tier no suite names as its own', () => {
			const v = verifyView({
				...report,
				suite_tiers: [{ name: 'static', tiers: ['gofmt'], passed: false, at: HEAD }]
			});
			expect(v.suites.map((s) => [s.name, s.label, s.rows.map((r) => r.name)])).toEqual([
				['static', 'not passed', ['gofmt']],
				['', 'reused', ['go-test']],
				['', 'passed', ['vet']]
			]);
		});

		it('draws each tier as its own of a report from an older flai, and names no next move', () => {
			const v = verifyView(failing);
			expect(v.suites.map((s) => [s.name, s.label, s.rows.map((r) => r.name)])).toEqual([
				['', 'failed', ['flaiover']],
				['', 'not reached', ['flai']]
			]);
			expect(v.needs).toEqual([]);
		});

		it('names each next move’s suites, passed at the head unless unpassed says why not', () => {
			expect(verifyView(report).needs).toEqual([
				{
					to: 'testing',
					rule: 'warns until they pass',
					all: false,
					suites: [
						{ name: 'static', passed: true, label: 'passed at the head' },
						{ name: 'behavior', passed: false, label: 'passed at 0dd000000000, not the head' }
					]
				},
				{
					to: 'acceptance-review',
					rule: '',
					all: true,
					suites: [
						{ name: 'static', passed: true, label: 'passed at the head' },
						{ name: 'behavior', passed: false, label: 'passed at 0dd000000000, not the head' },
						{ name: 'integration', passed: false, label: 'not run' }
					]
				}
			]);
		});

		it('says why in words for each reason flai gives', () => {
			const why = (u: NonNullable<VerifyReport['unpassed']>[number]) =>
				verifyView({
					...report,
					next: [{ to: 'review', severity: 'refuse', suites: [u.name] }],
					unpassed: [u]
				}).needs[0];
			expect(why({ name: 's', why: 'failed', at: HEAD })).toMatchObject({
				rule: 'refused until they pass',
				suites: [{ name: 's', passed: false, label: 'failed at c0ffee000000' }]
			});
			expect(why({ name: 's', why: 'failed' }).suites[0].label).toBe('failed');
			expect(why({ name: 's', why: 'not-clean', at: HEAD }).suites[0].label).toBe(
				'passed at the head, but not in a clean run'
			);
			expect(why({ name: 's', why: 'passed-at-another-head' }).suites[0].label).toBe(
				'passed at another head'
			);
			expect(why({ name: 's', why: 'head-unknown' }).suites[0].label).toBe(
				'the head could not be read'
			);
		});
	});
});

describe('klusterView (S-0662)', () => {
	const HEAD = 'c0ffee000000000000000000000000000000beef';
	const OLDER = '0dd000000000000000000000000000000000c0de';
	const atHead = { commit: HEAD, head: HEAD, at_head: true, exact: true };
	const AT_HEAD: KlusterEvidence = {
		applies: true,
		story: 'S-0662',
		namespace: 's-0662',
		head: HEAD,
		checks_on: true,
		deploy: {
			commit: HEAD,
			outcome: 'passed',
			job: 'deploy',
			said: 'passed',
			asked_by: 'agent-S-0662',
			started_at: '2026-11-13T09:29:00Z',
			ended_at: '2026-11-13T09:30:00Z',
			steps: [
				{ name: 'build', outcome: 'passed', log: '.flai-cache/kluster/logs/s-0662/build.log' },
				{ name: 'deploy', outcome: 'passed', log: '.flai-cache/kluster/logs/s-0662/deploy.log' }
			],
			head: atHead,
			passed_at_head: true
		},
		checks: {
			commit: HEAD,
			outcome: 'passed',
			log: '.flai-cache/checks/S-0662.log',
			head: atHead,
			passed_at_head: true
		},
		passed: true
	};

	it('shows a deploy and checks run that passed at the head, each with its log', () => {
		const v = klusterView(AT_HEAD, '/ops/deployments')!;
		expect(v).toMatchObject({
			namespace: 's-0662',
			head: 'c0ffee000000',
			passed: true,
			headline: 'Its namespace is deployed and checked at the head c0ffee000000'
		});
		expect(v.deploy).toEqual({
			kind: 'deploy',
			label: 'Deploy',
			commit: 'c0ffee000000',
			outcome: 'passed',
			state: 'passed',
			tone: 'passed',
			asked: 'asked by agent-S-0662',
			endedAt: '2026-11-13T09:30:00Z',
			atHead: true,
			head: 'at the head',
			logHref: '/ops/deployments#logs',
			logLabel: "its steps' logs"
		});
		expect(v.checks).toEqual({
			kind: 'checks',
			label: 'Checks',
			commit: 'c0ffee000000',
			outcome: 'passed',
			state: 'passed',
			tone: 'passed',
			asked: 'who asked is not recorded',
			endedAt: '',
			atHead: true,
			head: 'at the head',
			logHref: CHECKS_LOG_HREF,
			logLabel: 'its log'
		});
		expect(CHECKS_LOG_HREF).toBe('#review-checks');
	});

	it('counts a commit that differs only under design, docs, and wip as at the head', () => {
		const since = { commit: OLDER, head: HEAD, at_head: true };
		const v = klusterView(
			{
				...AT_HEAD,
				deploy: { ...AT_HEAD.deploy!, commit: OLDER, head: since },
				checks: { ...AT_HEAD.checks!, commit: OLDER, head: since }
			},
			'/ops/deployments'
		)!;
		expect(v.deploy).toMatchObject({ commit: '0dd000000000', atHead: true });
		expect(v.deploy!.head).toBe(
			'at the head: from 0dd000000000, which differs only under design, docs, and wip'
		);
	});

	it('says why a deploy and checks run at an older commit are not at the head', () => {
		const why =
			'1 path outside design, docs, and wip changed from 0dd000000000 to the head c0ffee000000, such as flai/cmd/verify.go';
		const older = {
			commit: OLDER,
			head: HEAD,
			at_head: false,
			outside: ['flai/cmd/verify.go'],
			why
		};
		const v = klusterView(
			{
				...AT_HEAD,
				passed: false,
				deploy: { ...AT_HEAD.deploy!, commit: OLDER, head: older, passed_at_head: false },
				checks: { ...AT_HEAD.checks!, commit: OLDER, head: older, passed_at_head: false }
			},
			'/ops/deployments'
		)!;
		expect(v.passed).toBe(false);
		expect(v.headline).toBe('Its namespace is not deployed and checked at the head c0ffee000000');
		expect(v.deploy).toMatchObject({ commit: '0dd000000000', tone: 'passed', atHead: false });
		expect(v.deploy!.head).toBe(`not at the head: ${why}`);
		expect(v.checks!.head).toBe(`not at the head: ${why}`);
	});

	it('shows a failed deploy with the failed step’s log, and a failed or timed-out checks run', () => {
		const v = klusterView(
			{
				...AT_HEAD,
				passed: false,
				deploy: {
					...AT_HEAD.deploy!,
					outcome: 'failed',
					said: 'failed at the deploy step',
					failed_step: 'deploy',
					exit_code: 1,
					asked_by: undefined,
					passed_at_head: false
				},
				checks: undefined
			},
			'/base/ops/deployments'
		)!;
		expect(v.deploy).toMatchObject({
			outcome: 'failed at the deploy step',
			tone: 'failed',
			asked: 'who asked is not recorded',
			logHref: '/base/ops/deployments#logs',
			logLabel: "the deploy step's log"
		});
		expect(v.checks).toBeNull();
		expect(v.noChecks).toBe('No checks run against it has ended since its deploy.');
		const timedOut = klusterView(
			{
				...AT_HEAD,
				passed: false,
				checks: { ...AT_HEAD.checks!, outcome: 'timed-out', passed_at_head: false }
			},
			'/ops/deployments'
		)!;
		expect(timedOut.checks).toMatchObject({ outcome: 'timed out', tone: 'failed' });
		const failed = klusterView(
			{
				...AT_HEAD,
				passed: false,
				checks: { ...AT_HEAD.checks!, outcome: 'failed', log: undefined, passed_at_head: false }
			},
			'/ops/deployments'
		)!;
		expect(failed.checks).toMatchObject({ outcome: 'failed', tone: 'failed', logHref: '' });
	});

	it('says when nothing is deployed, the checks action is off, or the story has no branch', () => {
		const none = klusterView(
			{ ...AT_HEAD, passed: false, deploy: undefined, checks: undefined },
			'/ops/deployments'
		)!;
		expect(none.deploy).toBeNull();
		expect(none.noDeploy).toBe('No deploy of the namespace is recorded.');
		const off = klusterView(
			{ ...AT_HEAD, checks_on: false, checks: undefined },
			'/ops/deployments'
		)!;
		expect(off.headline).toBe('Its namespace is deployed at the head c0ffee000000');
		expect(off.noChecks).toBe('The checks host action is off, so no checks run is needed.');
		const branchless = klusterView(
			{ ...AT_HEAD, head: undefined, passed: false, deploy: undefined, checks: undefined },
			'/ops/deployments'
		)!;
		expect(branchless.headline).toBe(
			'S-0662 has no branch story/S-0662, so nothing is at its head'
		);
	});

	// S-0921 (ADR-0357 §4): each run is running, passed, or failed, and while it runs carries the
	// board card's job for its pulsing deploying or checking dot
	describe('running, passed, or failed (S-0921)', () => {
		const LOG = '.flai-cache/checks/S-0662-20261209T120000Z.log';
		const running = {
			...AT_HEAD.deploy!,
			outcome: 'running',
			said: 'is still running',
			ended_at: undefined,
			steps: [
				{ name: 'build', outcome: 'passed', log: '.flai-cache/kluster/logs/s-0662/build.log' },
				{ name: 'load', outcome: 'running', log: '.flai-cache/kluster/logs/s-0662/load.log' }
			],
			passed_at_head: false
		};
		const checks = {
			story: 'S-0662',
			running: true,
			current: 'api',
			started: '2026-12-09T12:00:00Z',
			log: LOG,
			asked_by: 'flai serve',
			namespace: 's-0662',
			commit: HEAD
		};

		it('shows a deploy its record says runs as running, at the step that runs, with its job', () => {
			const v = klusterView({ ...AT_HEAD, passed: false, deploy: running }, '/ops/deployments')!;
			expect(v.deploy).toMatchObject({
				outcome: 'running, at its load step',
				state: 'running',
				tone: 'running',
				job: { step: 'load', started: '2026-11-13T09:29:00Z' }
			});
			// before its first step, it runs at none
			const first = klusterView(
				{ ...AT_HEAD, passed: false, deploy: { ...running, steps: [] } },
				'/ops/deployments'
			)!;
			expect(first.deploy).toMatchObject({
				outcome: 'is still running',
				state: 'running',
				job: { step: undefined, started: '2026-11-13T09:29:00Z' }
			});
			// a teardown that runs is running, with no deploying dot
			const teardown = klusterView(
				{ ...AT_HEAD, passed: false, deploy: { ...running, job: 'teardown' } },
				'/ops/deployments'
			)!;
			expect(teardown.deploy).toMatchObject({ label: 'Teardown', state: 'running' });
			expect(teardown.deploy!.job).toBeUndefined();
		});

		it('counts a deploy interrupted, or whose record says running with no job, as failed', () => {
			const gone = klusterView(
				{
					...AT_HEAD,
					passed: false,
					deploy: { ...running, said: 'was interrupted before it recorded its outcome' }
				},
				'/ops/deployments'
			)!;
			expect(gone.deploy).toMatchObject({
				outcome: 'was interrupted before it recorded its outcome',
				state: 'failed',
				tone: 'failed',
				interrupted: true
			});
			expect(gone.deploy!.job).toBeUndefined();
			const stopped = klusterView(
				{
					...AT_HEAD,
					passed: false,
					deploy: {
						...AT_HEAD.deploy!,
						outcome: 'interrupted',
						said: 'was interrupted as flai serve stopped'
					}
				},
				'/ops/deployments'
			)!;
			expect(stopped.deploy).toMatchObject({ state: 'failed', tone: 'failed', interrupted: true });
		});

		it('counts a checks run that timed out as failed, and a cancelled one as it is', () => {
			const ended = (outcome: string) =>
				klusterView({ ...AT_HEAD, checks: { ...AT_HEAD.checks!, outcome } }, '/ops/deployments')!
					.checks;
			expect(ended('timed-out')).toMatchObject({ state: 'failed', tone: 'failed' });
			expect(ended('interrupted')).toMatchObject({ state: 'failed', interrupted: true });
			expect(ended('cancelled')).toMatchObject({ state: 'cancelled', tone: 'other' });
			expect(ended('passed')!.job).toBeUndefined();
		});

		it('shows a checks run the status says runs in place of the last that ended', () => {
			const v = klusterView(AT_HEAD, '/ops/deployments', checks)!;
			expect(v.checks).toEqual({
				kind: 'checks',
				label: 'Checks',
				commit: 'c0ffee000000',
				outcome: 'running, at its api check',
				state: 'running',
				tone: 'running',
				job: { step: 'api', started: '2026-12-09T12:00:00Z' },
				asked: 'asked by flai serve',
				endedAt: '',
				atHead: true,
				head: 'at the head',
				logHref: CHECKS_LOG_HREF,
				logLabel: 'its log'
			});
			// with no run that ended since the deploy too
			const first = klusterView({ ...AT_HEAD, checks: undefined }, '/ops/deployments', checks)!;
			expect(first.checks).toMatchObject({ state: 'running' });
			// at another commit, flai judges it against the head only once it ends
			const older = klusterView(AT_HEAD, '/ops/deployments', { ...checks, commit: OLDER })!;
			expect(older.checks).toMatchObject({
				commit: '0dd000000000',
				atHead: false,
				head: 'not the head itself: flai judges how it stands to the head once it ends'
			});
		});

		it('passes over a checks run that ended, or runs against another namespace', () => {
			const ended = { ...checks, running: false, outcome: 'passed' };
			expect(klusterView(AT_HEAD, '/ops/deployments', ended)!.checks).toMatchObject({
				state: 'passed',
				asked: 'who asked is not recorded'
			});
			const elsewhere = { ...checks, namespace: 's-9999' };
			expect(klusterView(AT_HEAD, '/ops/deployments', elsewhere)!.checks!.state).toBe('passed');
			expect(klusterView(AT_HEAD, '/ops/deployments', null)!.checks!.state).toBe('passed');
		});
	});

	it('is absent when no evidence applies or the report has none', () => {
		expect(klusterView(undefined, '/ops/deployments')).toBeNull();
		expect(klusterView(null, '/ops/deployments')).toBeNull();
		expect(
			klusterView(
				{
					applies: false,
					why: 'the kluster host action is off for this project',
					story: 'S-0662',
					checks_on: false,
					passed: false
				},
				'/ops/deployments'
			)
		).toBeNull();
	});
});

describe('a close-out or Rebase and resolve job (S-0804)', () => {
	const at = (s: number) => new Date(Date.UTC(2026, 10, 16, 22, 30, s)).toISOString();
	const running: ResolveJob = {
		id: 'S-0041-20261116T223000Z',
		story: 'S-0041',
		kind: 'resolve',
		by: 'alex',
		started: at(0),
		log: '/repo/.flai-cache/verify/jobs/S-0041.log',
		running: true
	};
	const step = (
		name: string,
		kind: JobStep['kind'],
		source: JobStep['source'],
		started: number,
		end?: number,
		outcome?: string
	): JobStep => ({
		name,
		kind,
		source,
		started: at(started),
		...(end === undefined ? {} : { ended: at(end), outcome })
	});
	const ended = (over: Partial<ResolveJob>): ResolveJob => ({
		...running,
		running: false,
		ended: at(40),
		duration_ms: 40000,
		...over
	});

	it('counts the time up in seconds, minutes, and hours', () => {
		expect(elapsed(-5)).toBe('0s');
		expect(elapsed(7400)).toBe('7s');
		expect(elapsed(65000)).toBe('1m 05s');
		expect(elapsed(3720000)).toBe('1h 02m');
	});

	it('times a running job to now, and an ended one by its duration or its end', () => {
		expect(jobElapsed(running, Date.parse(at(12)))).toBe('12s');
		expect(jobElapsed(ended({}), Date.parse(at(59)))).toBe('40s');
		expect(jobElapsed(ended({ duration_ms: undefined }), Date.parse(at(59)))).toBe('40s');
		expect(jobElapsed({ ...running, started: 'not a time' }, 0)).toBe('');
	});

	it('names the rebase while it runs, and nothing when the log cannot say', () => {
		expect(jobView(running)).toEqual({
			label: 'Rebase and resolve',
			running: true,
			step: '',
			tiers: '',
			waits: '',
			state: '',
			steps: [],
			round: '',
			roundReasons: [],
			end: null
		});
		const rebasing = jobView({
			...running,
			step: 'rebase',
			steps: [step('rebase', 'step', 'resolve', 0)]
		});
		expect(rebasing.step).toBe('rebase');
	});

	it('names the close-out, its step, flai verify’s step, and the tiers running, outermost first', () => {
		const v = jobView({
			...running,
			step: 'flai verify',
			tier: 'go-test',
			steps: [
				step('rebase', 'step', 'resolve', 0, 1, 'passed'),
				step('close-out', 'step', 'resolve', 2),
				step('check', 'step', 'verify', 3, 4, 'passed'),
				step('tiers', 'step', 'verify', 5),
				{ name: 'markdown', kind: 'tier', source: 'verify', ended: at(5), outcome: 'reused' },
				step('go-test', 'tier', 'verify', 6),
				step('lint', 'tier', 'verify', 7)
			]
		});
		expect(v.step).toBe('close-out › flai verify › tiers');
		expect(v.tiers).toBe('go-test, lint');
		expect(v.end).toBeNull();
	});

	it('says a job that stayed in review stayed, with why', () => {
		const reason =
			'the rebase of story/S-0041 onto main was clean and its close-out passed at 0123456789ab, so S-0041 stays in review, ready to accept';
		const v = jobView(ended({ verdict: 'passed', outcome: 'stayed in review', reason }));
		expect(v.running).toBe(false);
		expect(v.end).toEqual({
			kind: 'stayed',
			headline: 'Stayed in review: S-0041 is ready to accept',
			reason,
			thread: '',
			conflicts: [],
			stoppedAt: ''
		});
	});

	it('says a job whose conflicts the merger or the agent took kept the story in review, held', () => {
		const reason =
			'the rebase of story/S-0041 onto main stopped on conflicts in docs/a.md, so S-0041 stays in review, held from the validating lane until its agent has continued the rebase and a close-out has passed at its head; it is not sent back (ADR-0401 §3)';
		const v = jobView(
			ended({
				verdict: 'stopped',
				stopped_at: 'rebase',
				outcome: 'stayed in review',
				thread: 'TH-0043',
				conflicts: ['docs/a.md'],
				reason
			})
		);
		expect(v.end).toEqual({
			kind: 'held',
			headline:
				'Stayed in review: the rebase stopped on conflicts, which the merger or the story’s agent settles before S-0041 can be accepted',
			reason,
			thread: 'TH-0043',
			conflicts: ['docs/a.md'],
			stoppedAt: 'rebase'
		});
	});

	it('says a lane job whose rebase stopped returned the story to review with its approval kept', () => {
		const v = jobView(
			ended({
				kind: 'state',
				state: 'validate',
				verdict: 'stopped',
				stopped_at: 'rebase',
				outcome: 'stayed in review',
				conflicts: ['docs/a.md']
			})
		);
		expect(v.end).toMatchObject({
			kind: 'held',
			headline:
				'Returned to review from validate: the rebase stopped on conflicts, which the merger or the story’s agent settles; the approval is kept',
			conflicts: ['docs/a.md']
		});
	});

	it('says a job sent back on conflicts names the paths and the thread', () => {
		const v = jobView(
			ended({
				verdict: 'stopped',
				stopped_at: 'rebase',
				outcome: 'sent back',
				thread: 'TH-0042',
				conflicts: ['docs/a.md', 'docs/b.md'],
				reason: 'the rebase stopped on conflicts in docs/a.md and docs/b.md'
			})
		);
		expect(v.end).toMatchObject({
			kind: 'sent-back',
			headline: 'Sent back to in-progress: the rebase stopped on conflicts',
			thread: 'TH-0042',
			conflicts: ['docs/a.md', 'docs/b.md']
		});
		const unclean = jobView(
			ended({ verdict: 'stopped', stopped_at: 'rebase', outcome: 'sent back', thread: 'TH-0042' })
		);
		expect(unclean.end?.headline).toBe('Sent back to in-progress: the rebase did not end clean');
	});

	it('says a job sent back after its close-out names the step it stopped at, or that it failed', () => {
		const stoppedAt = jobView(
			ended({ verdict: 'stopped', stopped_at: 'go-test', outcome: 'sent back', thread: 'TH-0042' })
		);
		expect(stoppedAt.end).toMatchObject({
			kind: 'sent-back',
			headline: 'Sent back to in-progress: the close-out stopped at go-test',
			stoppedAt: 'go-test'
		});
		const failed = jobView(ended({ verdict: 'failed', outcome: 'sent back', thread: 'TH-0042' }));
		expect(failed.end?.headline).toBe('Sent back to in-progress: the close-out failed');
	});

	// I-0396, ADR-0325: a story moved out of review while its job ran never reads as stayed in
	// review, nor as a close-out with no Rebase and resolve.
	it('says a job whose close-out passed after its story left review left review, with why', () => {
		const reason =
			'S-0041 left review while rebase and resolve job S-0041-20261116T223000Z ran: alex moved it to in-progress at 2026-11-16T22:30:20Z; its close-out passed at 0123456789ab, so to accept it, move it back with flai move S-0041 review';
		const v = jobView(ended({ verdict: 'passed', outcome: 'left review', reason }));
		expect(v.label).toBe('Rebase and resolve');
		expect(v.end).toEqual({
			kind: 'left-review',
			headline:
				'Left review while the job ran: the close-out passed, but S-0041 is no longer in review',
			reason,
			thread: '',
			conflicts: [],
			stoppedAt: ''
		});
	});

	it('says a job that stopped after its story left review names the step it was at', () => {
		const reason =
			'S-0041 left review while rebase and resolve job S-0041-20261116T223000Z ran: alex moved it to in-progress at 2026-11-16T22:30:20Z, so flai serve stopped the job';
		const atCloseOut = jobView(
			ended({ verdict: 'stopped', stopped_at: 'close-out', outcome: 'left review', reason })
		);
		expect(atCloseOut.end).toEqual({
			kind: 'left-review',
			headline:
				'Left review while the job ran: the job stopped at close-out; nothing was sent back',
			reason,
			thread: '',
			conflicts: [],
			stoppedAt: 'close-out'
		});
		const atRebase = jobView(
			ended({ verdict: 'stopped', stopped_at: 'rebase', outcome: 'left review', reason })
		);
		expect(atRebase.end?.headline).toBe(
			'Left review while the job ran: the job stopped at rebase; nothing was sent back'
		);
		const failed = jobView(
			ended({ verdict: 'stopped', stopped_at: 'go-test', outcome: 'left review', reason })
		);
		expect(failed.end).toMatchObject({
			kind: 'left-review',
			headline: 'Left review while the job ran: the job stopped at go-test; nothing was sent back'
		});
		const failedEnd = jobView(ended({ verdict: 'failed', outcome: 'left review', reason }));
		expect(failedEnd.end?.headline).toBe(
			'Left review while the job ran: the job failed; nothing was sent back'
		);
	});

	it('says a job flai serve’s restart interrupted sent nothing back', () => {
		const v = jobView(ended({ verdict: 'interrupted', exit_code: -1 }));
		expect(v.end).toMatchObject({
			kind: 'interrupted',
			headline:
				'Interrupted: flai serve restarted while job S-0041-20261116T223000Z ran; nothing was sent back'
		});
	});

	it('says how a close-out that was not a Rebase and resolve ended', () => {
		const passed = jobView(ended({ kind: undefined, verdict: 'passed' }));
		expect(passed.label).toBe('Close-out');
		expect(passed.end).toMatchObject({
			kind: 'closed-out',
			headline: 'The close-out passed; no Rebase and resolve ran'
		});
		const stopped = jobView(ended({ kind: undefined, verdict: 'stopped', stopped_at: 'lint' }));
		expect(stopped.end?.headline).toBe('The close-out stopped at lint; no Rebase and resolve ran');
	});

	// ADR-0330 §6, I-0398: a close-out that ran more than one round says which it is on and why it
	// started each round after the first.
	describe('past its first round (ADR-0330)', () => {
		const behind = { round: 2, why: 'the branch is behind main' };
		const moved = {
			round: 3,
			why: 'main moved during the run and sends back integration for flai/internal/verify/story.go'
		};

		it('says the round a running job is on and why it started', () => {
			const v = jobView({
				...running,
				step: 'sync',
				round: 2,
				rounds: 3,
				round_reasons: [behind]
			});
			expect(v.round).toBe('Round 2 of 3: the branch is behind main');
			expect(v.roundReasons).toEqual([]);
			const third = jobView({ ...running, round: 3, rounds: 3, round_reasons: [behind, moved] });
			expect(third.round).toBe(
				'Round 3 of 3: main moved during the run and sends back integration for flai/internal/verify/story.go'
			);
			expect(third.roundReasons).toEqual(['Round 2: the branch is behind main']);
		});

		it('says the round an ended job ended on and why each round after the first started', () => {
			const v = jobView(
				ended({
					verdict: 'stopped',
					stopped_at: 'unit',
					round: 3,
					rounds: 3,
					round_reasons: [behind, moved]
				})
			);
			expect(v.round).toBe('Ended in round 3 of 3');
			expect(v.roundReasons).toEqual([
				'Round 2: the branch is behind main',
				'Round 3: main moved during the run and sends back integration for flai/internal/verify/story.go'
			]);
		});

		it('names no round for a job of one round, running or ended', () => {
			for (const v of [jobView(running), jobView(ended({ verdict: 'passed' }))]) {
				expect(v.round).toBe('');
				expect(v.roundReasons).toEqual([]);
			}
		});

		it('says the round in a running close-out’s note, and none for a job of one round', () => {
			const job = { id: 'S-0041-j2', started: '', head: 'fedcba9876543210', step: 'sync' };
			expect(runningNote({ ...job, round: 2, rounds: 3 })).toBe(
				'Close-out running at fedcba987654: job S-0041-j2, at sync, in round 2 of 3.'
			);
			expect(runningNote(job)).toBe('Close-out running at fedcba987654: job S-0041-j2, at sync.');
		});
	});
});

// S-0814: a job a state's runs started (S-0810), as resolve.status answers it: its state, the
// step it is on, each of its steps with its outcome and why, and how it ended.
describe('a job a state’s runs started (S-0814)', () => {
	const at = (s: number) => new Date(Date.UTC(2026, 10, 27, 9, 0, s)).toISOString();
	const NO_KLUSTER =
		'the manifest has no kluster: block, so flai serve’s kluster pass deploys nothing and runs no checks';
	const rebased: StateJobStep = {
		kind: 'rebase',
		name: 'rebase',
		started: at(0),
		ended: at(2),
		outcome: 'passed',
		reason: 'rebased story/S-0001 onto main'
	};
	const suite: StateJobStep = { kind: 'suite', name: 'integration' };
	const deploy: StateJobStep = { kind: 'kluster', name: 'deploy' };
	const checks: StateJobStep = { kind: 'kluster', name: 'checks' };
	const ran = (s: StateJobStep, from: number, to: number, outcome: string, reason?: string) => ({
		...s,
		started: at(from),
		ended: at(to),
		outcome,
		...(reason ? { reason } : {})
	});
	const skipped = (s: StateJobStep, to: number, reason: string) => ({
		...s,
		ended: at(to),
		outcome: 'skipped',
		reason
	});
	const running: ResolveJob = {
		id: 'S-0001-20261127T090000Z',
		story: 'S-0001',
		kind: 'state',
		by: 'flai',
		started: at(0),
		state: 'integration',
		entry: '2026-11-27T08:59:00.000Z',
		log: '/repo/.flai-cache/verify/jobs/S-0001.state.log',
		running: true
	};
	const ended = (over: Partial<ResolveJob>): ResolveJob => ({
		...running,
		running: false,
		ended: at(12),
		...over
	});
	const rows = (job: ResolveJob) =>
		jobView(job).steps.map((s) => [s.label, s.outcome, s.reason] as const);

	it('names its state and the step it is on, a suite with flai verify’s step and tier, while it runs', () => {
		const v = jobView({
			...running,
			step: 'suite integration',
			tier: 'go-test',
			state_steps: [rebased, { ...suite, started: at(3) }, deploy, checks],
			steps: [
				{
					name: 'rebase',
					kind: 'step',
					source: 'state',
					started: at(0),
					ended: at(2),
					outcome: 'passed'
				},
				{ name: 'suite integration', kind: 'step', source: 'state', started: at(3) },
				{ name: 'tiers', kind: 'step', source: 'verify', started: at(4) },
				{ name: 'go-test', kind: 'tier', source: 'verify', started: at(4) }
			]
		});
		expect(v.label).toBe('Runs on entering integration');
		expect(v.state).toBe('integration');
		expect(v.running).toBe(true);
		expect(v.step).toBe('suite integration › tiers');
		expect(v.tiers).toBe('go-test');
		expect(v.end).toBeNull();
		expect(v.steps).toEqual([
			{
				label: 'rebase',
				outcome: 'passed',
				reason: 'rebased story/S-0001 onto main',
				startedAt: at(0),
				endedAt: at(2)
			},
			{
				label: 'suite integration',
				outcome: 'running',
				reason: '',
				startedAt: at(3),
				endedAt: ''
			},
			{ label: 'kluster deploy', outcome: 'pending', reason: '', startedAt: '', endedAt: '' },
			{ label: 'kluster checks', outcome: 'pending', reason: '', startedAt: '', endedAt: '' }
		]);
	});

	it('names every suite as flai does', () => {
		expect(rows({ ...running, state_steps: [{ kind: 'suite', name: 'all' }] })).toEqual([
			['every suite', 'pending', '']
		]);
	});

	it('says a job whose steps passed stayed in its state, with why', () => {
		const reason = 'every step of integration’s job that ran passed';
		const job = ended({
			verdict: 'passed',
			outcome: 'stayed in its state',
			reason,
			state_steps: [
				rebased,
				ran(suite, 3, 5, 'passed'),
				ran(deploy, 6, 8, 'passed', 'deployed'),
				ran(checks, 9, 11, 'passed', 'checks passed')
			]
		});
		const v = jobView(job);
		expect(v.running).toBe(false);
		expect(v.end).toEqual({
			kind: 'stayed',
			headline: 'Stayed in integration: every step that ran passed',
			reason,
			thread: '',
			conflicts: [],
			stoppedAt: ''
		});
		expect(rows(job).map(([, o]) => o)).toEqual(['passed', 'passed', 'passed', 'passed']);
	});

	it('lists its skipped cluster steps with why, and stays in its state', () => {
		const job = ended({
			verdict: 'passed',
			outcome: 'stayed in its state',
			state_steps: [
				rebased,
				ran(suite, 3, 5, 'passed'),
				skipped(deploy, 5, NO_KLUSTER),
				skipped(checks, 5, `kluster deploy is skipped before it: ${NO_KLUSTER}`)
			]
		});
		expect(rows(job).slice(2)).toEqual([
			['kluster deploy', 'skipped', NO_KLUSTER],
			['kluster checks', 'skipped', `kluster deploy is skipped before it: ${NO_KLUSTER}`]
		]);
		expect(jobView(job).steps[2]).toMatchObject({ startedAt: '', endedAt: at(5) });
		expect(jobView(job).end?.kind).toBe('stayed');
	});

	it('says a job sent back names what failed and the thread, and the steps it skipped after', () => {
		const reason =
			'state job S-0001-20261127T090000Z on entering integration: suite integration failed';
		const job = ended({
			verdict: 'stopped',
			stopped_at: 'suite integration',
			outcome: 'sent back',
			thread: 'TH-0009',
			reason,
			step: 'suite integration',
			state_steps: [
				rebased,
				ran(suite, 3, 7, 'failed', 'flai verify S-0001 --all --suite integration exited 1'),
				skipped(deploy, 7, 'suite integration failed before it'),
				skipped(checks, 7, 'suite integration failed before it')
			]
		});
		expect(jobView(job).end).toEqual({
			kind: 'sent-back',
			headline: 'Sent back from integration: suite integration failed',
			reason,
			thread: 'TH-0009',
			conflicts: [],
			stoppedAt: 'suite integration'
		});
		expect(rows(job).map(([, o, r]) => [o, r])).toEqual([
			['passed', 'rebased story/S-0001 onto main'],
			['failed', 'flai verify S-0001 --all --suite integration exited 1'],
			['skipped', 'suite integration failed before it'],
			['skipped', 'suite integration failed before it']
		]);
		const conflicts = jobView(
			ended({
				verdict: 'stopped',
				stopped_at: 'rebase',
				outcome: 'sent back',
				thread: 'TH-0009',
				conflicts: ['docs/a.md']
			})
		);
		expect(conflicts.end?.headline).toBe(
			'Sent back from integration: the rebase stopped on conflicts'
		);
	});

	it('says a step failed and nothing was sent back when the job moved nothing', () => {
		const reason = 'S-0001 left integration while the job ran, so it was not sent back';
		const v = jobView(
			ended({ verdict: 'stopped', stopped_at: 'kluster checks', outcome: 'not sent back', reason })
		);
		expect(v.end).toMatchObject({
			kind: 'not-sent-back',
			headline: 'Not sent back: kluster checks failed',
			reason,
			thread: ''
		});
	});

	it('says a job whose branch’s head moved ended as it moved, with no step failed (I-0459)', () => {
		const moved = 'story/S-0001 moved from 90fea69aaaaa to 77498debbbbb';
		const reason = `state job S-0001-20261127T090000Z on entering integration ended at its kluster deploy: ${moved}; flai moved nothing, so S-0001 stays in integration`;
		const job = ended({
			verdict: 'stopped',
			stopped_at: 'kluster deploy',
			outcome: 'head moved',
			reason,
			step: 'kluster deploy',
			state_steps: [
				rebased,
				ran(suite, 3, 5, 'passed'),
				ran(deploy, 6, 12, 'skipped', moved),
				checks
			]
		});
		expect(jobView(job).end).toEqual({
			kind: 'head-moved',
			headline:
				'Ended as the branch’s head moved: nothing failed, and flai serve starts the job again at the new head',
			reason,
			thread: '',
			conflicts: [],
			stoppedAt: 'kluster deploy'
		});
		expect(rows(job).map(([, o]) => o)).toEqual(['passed', 'passed', 'skipped', 'not run']);
	});

	it('says what a running job waits on, and the upgrade that holds it (I-0459)', () => {
		const wait = {
			kind: 'kluster deploy',
			story: 'S-0001',
			commit: '90fea69aaaaabbbbbccccc',
			since: at(6)
		};
		const said = `the kluster deploy of S-0001 at 90fea69aaaaa since ${localTime(at(6))}`;
		expect(jobView({ ...running, waits_on: wait }).waits).toBe(said);
		expect(jobView({ ...running, waits_on: { ...wait, held: '1.168.0' } }).waits).toBe(
			`${said}, held for the upgrade to flai 1.168.0`
		);
		expect(jobView(running).waits).toBe('');
		expect(jobView(ended({ verdict: 'passed', waits_on: wait })).waits).toBe('');
	});

	it('says a job flai serve’s restart interrupted names the step it was on, which shows interrupted', () => {
		const job = ended({
			verdict: 'interrupted',
			exit_code: -1,
			step: 'kluster deploy',
			state_steps: [rebased, ran(suite, 3, 5, 'passed'), { ...deploy, started: at(6) }, checks]
		});
		expect(jobView(job).end).toMatchObject({
			kind: 'interrupted',
			headline:
				'Interrupted at kluster deploy: flai serve restarted while job S-0001-20261127T090000Z ran; nothing was sent back',
			thread: ''
		});
		expect(rows(job).map(([, o]) => o)).toEqual(['passed', 'passed', 'interrupted', 'not run']);
	});
});

describe('acceptHolds (S-0866)', () => {
	const clear: AcceptState = {
		story: 'S-0065',
		writable: true,
		inReview: true,
		accepting: false,
		jobRunning: false,
		accepted: false,
		previewed: true,
		blockers: [],
		forge: [],
		worktreeUncommitted: [],
		unsaved: [],
		open: []
	};

	it('holds nothing when Accept is on', () => {
		expect(acceptHolds(clear)).toEqual([]);
	});

	it('names each unticked criterion in place of flai’s criteria rule', () => {
		expect(
			acceptHolds({
				...clear,
				blockers: ['S-0065 has unchecked acceptance criteria', 'kluster checks have not ended'],
				open: [{ n: 2, text: 'Waits on a thread' }]
			})
		).toEqual(['criterion 2 is unticked: Waits on a thread', 'kluster checks have not ended']);
	});

	// ADR-0406, S-1070: a waived criterion is satisfied
	it('names no waived criterion, and beside one only the unwaived', () => {
		const waiver = { criterion: 'x', reason: 'r', by: 'alex', at: '2026-12-15T20:00:00Z' };
		const waived = { n: 2, text: 'Waits on a thread', waiver };
		const rule = 'S-0065 has unchecked acceptance criteria';
		expect(acceptHolds({ ...clear, open: [waived] })).toEqual([]);
		expect(
			acceptHolds({ ...clear, blockers: [rule], open: [waived, { n: 3, text: 'Is slow' }] })
		).toEqual(['criterion 3 is unticked: Is slow']);
		// an older flai still refuses it: its own words stand rather than nothing
		expect(acceptHolds({ ...clear, blockers: [rule], open: [waived] })).toEqual([rule]);
	});

	it('keeps flai’s criteria rule as it is when the page reads no unticked criterion', () => {
		expect(
			acceptHolds({ ...clear, blockers: ['S-0065 has unchecked acceptance criteria'] })
		).toEqual(['S-0065 has unchecked acceptance criteria']);
	});

	// ADR-0399, S-1026: the validating lane tests the story after its approval
	it('holds an approval on no running job, and on what flai refuses it for', () => {
		const approving = { ...clear, approving: true };
		expect(acceptHolds({ ...approving, jobRunning: true })).toEqual([]);
		const held = 'the validating lane’s pull is held (flai queue hold by alex)';
		expect(acceptHolds({ ...approving, blockers: [held] })).toEqual([held]);
		expect(acceptHolds({ ...approving, accepting: true, previewed: false })).toEqual([
			'the approval is running',
			'what approving would do is not worked out yet'
		]);
	});

	it('names every other part of what holds Accept', () => {
		expect(
			acceptHolds({
				...clear,
				writable: false,
				inReview: false,
				accepting: true,
				jobRunning: true,
				accepted: true,
				previewed: false,
				forge: ['check build is failing'],
				worktreeUncommitted: ['a.go', 'b.go'],
				unsaved: ['flai/x.go']
			})
		).toEqual([
			'flai is not available to this dashboard',
			'S-0065 is not in review',
			'the acceptance is running',
			'a job of S-0065 is running',
			'S-0065 is accepted',
			'what accepting would do is not worked out yet',
			'check build is failing',
			'the worktree has uncommitted changes: a.go, b.go',
			'files the lint refusal names are not saved: flai/x.go'
		]);
	});
});

describe('whoAccepts (S-1137)', () => {
	const at = '2027-01-01T12:00:00Z';
	const agreement = { state: 'stands', by: 'delegate', at, thread: 'TH-1901' };
	const files = ['.claude/settings.json', '.mcp.json'];
	const settings = ['roles.delegate.permissions.spend', 'roles.delegate.after'];
	const AGREED = `The delegate agreed to this story's change of paths Claude Code protects`;

	it('has no box for a story anyone may accept, or a null list', () => {
		expect(whoAccepts({})).toEqual({ agreed: null, warning: null });
		expect(whoAccepts({ protected: null, delegate_settings: null })).toEqual({
			agreed: null,
			warning: null
		});
	});

	it('warns in flai’s words while no agreement stands, as from a flai that sends none', () => {
		for (const text of [
			'the operator (alex) accepts S-0041, or the orchestrator once the delegate agreed: its branch changes paths Claude Code protects',
			'only the operator (alex) accepts S-0041: its branch changes paths Claude Code protects'
		])
			expect(whoAccepts({ protected: files, operator_only: text })).toEqual({
				agreed: null,
				warning: { text, list: files }
			});
	});

	it('notes who agreed, when, and where, over the files, with no warning', () => {
		expect(whoAccepts({ protected: files, agreement })).toEqual({
			agreed: { text: `${AGREED}, on ${localTime(at)}, on TH-1901`, list: files },
			warning: null
		});
	});

	it('warns of the workflow file, then the settings, then the files nobody agreed to', () => {
		const all = {
			protected: files,
			workflow_file: 'design/workflows/board.md',
			delegate_settings: settings,
			operator_only: 'only the operator'
		};
		expect(whoAccepts(all).warning!.list).toEqual([
			'design/workflows/board.md',
			...settings,
			...files
		]);
		const beside = whoAccepts({ ...all, agreement });
		expect(beside.warning!.list).toEqual(['design/workflows/board.md', ...settings]);
		expect(beside.agreed!.list).toEqual(files);
	});

	it('warns with no list when flai cannot read the settings', () => {
		const text = 'only the operator (alex) accepts S-0041: flai cannot tell';
		expect(whoAccepts({ operator_only: text }).warning).toEqual({ text, list: [] });
	});

	it('says what an agreement with parts missing has', () => {
		expect(whoAccepts({ agreement: { state: 'stands', thread: 'TH-1901' } }).agreed).toEqual({
			text: `${AGREED}, on TH-1901`,
			list: []
		});
		expect(whoAccepts({ agreement: { state: 'stands' } }).agreed!.text).toBe(AGREED);
	});

	it('takes no agreement that does not stand', () => {
		const text = 'only the operator';
		expect(
			whoAccepts({
				protected: files,
				operator_only: text,
				agreement: { ...agreement, state: 'fell' }
			})
		).toEqual({ agreed: null, warning: { text, list: files } });
	});
});

describe('resolveClears (I-0438)', () => {
	it('names what a rebase and resolve clears, in the preview’s order', () => {
		expect(resolveClears(['unverified', 'verify_behind_main', 'verify_suites'])).toEqual([
			"its last verify did not pass at the branch's head",
			'its verify does not cover main',
			'a suite the move needs did not run'
		]);
	});

	it('names a code it does not know as it is, and nothing when there are none', () => {
		expect(resolveClears(['conflict'])).toEqual(['conflict']);
		expect(resolveClears(undefined)).toEqual([]);
		expect(resolveClears([])).toEqual([]);
	});
});

describe('klusterWaiting (I-0438)', () => {
	const HEAD = 'c0ffee000000000000000000000000000000beef';
	const atHead = { commit: HEAD, head: HEAD, at_head: true, exact: true };
	const BLOCKER = { message: 'the kluster host action is on, so S-0066 is accepted once…' };
	const evidence = (over: Partial<KlusterEvidence> = {}): KlusterEvidence => ({
		applies: true,
		story: 'S-0066',
		namespace: 's-0066',
		head: HEAD,
		checks_on: true,
		deploy: {
			commit: HEAD,
			outcome: 'passed',
			job: 'deploy',
			said: 'passed',
			head: atHead,
			passed_at_head: true
		},
		passed: false,
		...over
	});
	const wait = (kluster: KlusterEvidence | null, holds = [BLOCKER.message]) =>
		klusterWaiting({
			story: 'S-0066',
			holds,
			blocker: BLOCKER,
			kluster: klusterView(kluster, '/ops/deployments')
		});

	it('says a story its namespace alone holds waits for its deploy and checks at its head', () => {
		expect(wait(evidence())).toBe(
			'S-0066 is not stuck: it waits for its namespace s-0066 to be deployed and checked at the head c0ffee000000. flai serve deploys and checks one story at a time, and Accept turns on here once its deploy and checks pass there, with no reload.'
		);
	});

	it('names the deploy alone while the checks host action is off, and its head when unread', () => {
		const off = wait(evidence({ checks_on: false }));
		expect(off).toContain('to be deployed at the head c0ffee000000');
		expect(off).toContain('once its deploy passes there');
		expect(wait(null)).toContain('its namespace to be deployed and checked at its head.');
	});

	it('says nothing while anything else holds Accept, or with no kluster blocker', () => {
		expect(wait(evidence(), [BLOCKER.message, 'criterion 4 is unticked: x'])).toBe('');
		expect(wait(evidence(), [])).toBe('');
		const none = klusterWaiting({
			story: 'S-0066',
			holds: [BLOCKER.message],
			blocker: null,
			kluster: null
		});
		expect(none).toBe('');
	});

	it('says nothing once a deploy or checks run at the head failed', () => {
		const failedDeploy = evidence({
			deploy: { ...evidence().deploy!, outcome: 'failed', said: 'failed at the build step' }
		});
		expect(wait(failedDeploy)).toBe('');
		const timedOut = evidence({
			checks: { commit: HEAD, outcome: 'timed-out', head: atHead, passed_at_head: false }
		});
		expect(wait(timedOut)).toBe('');
		// a deploy that failed at an older commit is not the head's: the story still waits
		const older = { commit: 'old', head: HEAD, at_head: false, why: 'not the head' };
		const failedBefore = evidence({
			deploy: { ...evidence().deploy!, outcome: 'failed', head: older }
		});
		expect(wait(failedBefore)).toContain('is not stuck');
	});

	// S-0921: an interrupted run counts as failed, but flai serve tries it again
	it('still says the story waits once a deploy or checks run at the head was interrupted', () => {
		const interrupted = evidence({
			deploy: {
				...evidence().deploy!,
				outcome: 'interrupted',
				said: 'was interrupted as flai serve stopped'
			}
		});
		expect(wait(interrupted)).toContain('is not stuck');
		const checks = evidence({
			checks: { commit: HEAD, outcome: 'interrupted', head: atHead, passed_at_head: false }
		});
		expect(wait(checks)).toContain('is not stuck');
	});
});

describe('the validating lane (S-1013)', () => {
	const at = '2026-12-18T10:00:00Z';
	const lane = (over: Partial<LaneView> = {}): LaneView => ({
		state: 'validating',
		approve: 'review',
		limit: 1,
		stories: ['S-0040'],
		held: false,
		holds: [],
		line: [],
		sent_back: [],
		...over
	});
	const turn = (story: string, place: number, over: Partial<LaneTurn> = {}): LaneTurn => ({
		story,
		title: story,
		entered_review: at,
		approved: { story, by: 'alex', at },
		place,
		eligible: true,
		...over
	});
	const sentBack: LaneExit = {
		story: 'S-0041',
		kind: 'sent_back',
		job: 'S-0041-20261218T100000Z',
		cause: 'kluster',
		step: 'kluster:checks',
		from: 'validating',
		to: 'in-progress',
		thread: 'TH-0010',
		withdrawn: 'alex',
		at,
		log: '~/.flai/serve/kluster/s-0041-checks.log',
		detail: 'S-0041 job S-0041-20261218T100000Z cause=kluster step=kluster:checks: …'
	};

	it('says who approved a story in review, when, and its place in the line', () => {
		const s = laneStanding(
			lane({ line: [turn('S-0039', 1), turn('S-0041', 2)] }),
			'S-0041',
			'review'
		);
		expect(s).toEqual({
			lane: 'validating',
			where: 'line',
			approval: `Approved by alex at ${localTime(at)}.`,
			place: '2nd in line for validating',
			room: 'The lane holds 1 of its limit of 1.',
			passedOver: [],
			holds: [],
			step: '',
			exit: null
		});
	});

	it('gives what holds the lane’s pull and why the lane passes an approved story over', () => {
		const holds = [
			{
				kind: 'hold',
				by: 'alex',
				since: at,
				text: 'flai queue hold holds the validating lane’s pull'
			}
		];
		const reasons = [{ kind: 'thread_open', text: 'thread TH-0001 is not resolved' }];
		const s = laneStanding(
			lane({ held: true, holds, line: [turn('S-0041', 1, { eligible: false, reasons })] }),
			'S-0041',
			'review'
		);
		expect(s?.holds).toEqual(holds);
		expect(s?.passedOver).toEqual(reasons);
		expect(s?.place).toBe('1st in line for validating');
		const unapproved = laneStanding(lane({ held: true, holds }), 'S-0041', 'review');
		expect(unapproved?.where).toBe('unapproved');
		expect(unapproved?.approval).toMatch(
			/^Not approved for validating: approving it puts it in line, and flai serve takes/
		);
		expect(unapproved?.holds).toEqual(holds);
	});

	it('names the step a story in the lane’s job is on', () => {
		const job: ResolveJob = {
			id: 'S-0041-20261218T100000Z',
			story: 'S-0041',
			kind: 'state',
			by: 'flai',
			started: at,
			state: 'validating',
			log: '.flai-cache/verify/jobs/S-0041.state.log',
			running: true,
			state_steps: [
				{ kind: 'rebase', name: 'rebase', started: at, ended: at, outcome: 'passed' },
				{ kind: 'kluster', name: 'deploy', started: at }
			]
		};
		const l = lane({ stories: ['S-0041'] });
		const s = laneStanding(l, 'S-0041', 'validating', job);
		expect(s?.where).toBe('lane');
		expect(s?.step).toBe('Its job S-0041-20261218T100000Z is at kluster deploy.');
		expect(s?.holds).toEqual([]);
		expect(laneStanding(l, 'S-0041', 'validating', { ...job, running: false })?.step).toBe(
			'No job of it is running in validating.'
		);
	});

	it('gives a send-back out of the lane with its cause, step, thread, and log', () => {
		const s = laneStanding(lane({ sent_back: [sentBack] }), 'S-0041', 'in-progress');
		expect(s?.where).toBe('out');
		expect(s?.exit).toEqual({
			kind: 'sent_back',
			headline: `Sent back from validating to in-progress at ${localTime(at)}: the cluster’s deploy or checks failed, at the step kluster:checks`,
			approval: 'The approval by alex was withdrawn.',
			reason: '',
			job: 'S-0041-20261218T100000Z',
			thread: 'TH-0010',
			log: '~/.flai/serve/kluster/s-0041-checks.log'
		});
		const returned = laneStanding(
			lane({
				sent_back: [
					{
						story: 'S-0041',
						kind: 'returned',
						job: 'S-0041-20261218T100000Z',
						from: 'validating',
						to: 'review',
						reason: 'thread TH-0011 is open on S-0041',
						at,
						detail: ''
					}
				]
			}),
			'S-0041',
			'review'
		);
		expect(returned?.where).toBe('unapproved');
		expect(returned?.exit?.headline).toBe(
			`Returned from validating to review at ${localTime(at)}: its landing was refused for its own reason`
		);
		expect(returned?.exit?.approval).toBe('It had no approval to withdraw.');
		expect(returned?.exit?.reason).toBe('thread TH-0011 is open on S-0041');
		const kept = laneStanding(
			lane({
				sent_back: [
					{
						story: 'S-0041',
						kind: 'returned',
						job: 'S-0041-20261218T100000Z',
						from: 'validating',
						to: 'review',
						kept: 'alex',
						reason: 'cause=conflict step=rebase: the merger has its conflicts',
						at,
						detail: ''
					}
				]
			}),
			'S-0041',
			'review'
		);
		expect(kept?.exit?.headline).toBe(
			`Returned from validating to review at ${localTime(at)}: its rebase onto main stopped on conflicts, which the merger or its agent settles while it waits there`
		);
		expect(kept?.exit?.approval).toBe('The approval by alex was kept.');
	});

	it('is nothing with no lane, or for a story in neither state that did not leave the lane', () => {
		expect(laneStanding(undefined, 'S-0041', 'review')).toBeNull();
		expect(laneStanding(null, 'S-0041', 'review')).toBeNull();
		expect(laneStanding(lane(), 'S-0041', 'in-progress')).toBeNull();
	});

	it('says a job main’s move restarted kept the approval and sent nothing back (ADR-0397 §4)', () => {
		const v = jobView({
			id: 'S-0041-20261218T100000Z',
			story: 'S-0041',
			kind: 'state',
			by: 'flai',
			started: at,
			ended: at,
			state: 'validating',
			verdict: 'stopped',
			outcome: 'main moved',
			log: '.flai-cache/verify/jobs/S-0041.state.log',
			running: false
		});
		expect(v.end?.kind).toBe('main-moved');
		expect(v.end?.headline).toBe(
			'Restarted in validating as main moved by paths that overlap the story’s change: nothing was sent back, the approval is kept, and flai serve starts the job again over main’s new head'
		);
	});

	it('counts places as ordinals', () => {
		expect([1, 2, 3, 4, 11, 12, 13, 21, 22, 23, 101, 111].map(ordinal)).toEqual([
			'1st',
			'2nd',
			'3rd',
			'4th',
			'11th',
			'12th',
			'13th',
			'21st',
			'22nd',
			'23rd',
			'101st',
			'111th'
		]);
	});
});

describe('the threads a blocker names (S-1066)', () => {
	// as flai's merge queue words openThreads (mergequeue.KindThreadOpen)
	const two =
		'threads TH-0001, TH-0012 are not resolved on S-0041 or its tasks: resolve each before the queue takes it';
	const one =
		'thread TH-0003 is not resolved on S-0041 or its tasks: resolve each before the queue takes it';

	it('names each thread a sentence names, in its order and once', () => {
		expect(threadsNamed(two)).toEqual(['TH-0001', 'TH-0012']);
		expect(threadsNamed(one)).toEqual(['TH-0003']);
		expect(threadsNamed('TH-0002 and TH-0002 again, then TH-0001')).toEqual(['TH-0002', 'TH-0001']);
		expect(threadsNamed('S-0041 has unchecked acceptance criteria')).toEqual([]);
		expect(threadsNamed('PATH-0001 is no thread')).toEqual([]);
	});

	it('keeps only the open threads on the story or its tasks, in the blocker’s order', () => {
		const open = [{ id: 'TH-0012' }, { id: 'TH-0001' }, { id: 'TH-0003' }];
		expect(blockingThreads(two, open).map((t) => t.id)).toEqual(['TH-0001', 'TH-0012']);
		// a thread of flai's own on the lane, or one resolved since, is not among the open ones
		expect(blockingThreads('the lane is held on TH-0099', open)).toEqual([]);
		expect(blockingThreads(two, [{ id: 'TH-0012' }]).map((t) => t.id)).toEqual(['TH-0012']);
		expect(blockingThreads('S-0041 has unchecked acceptance criteria', open)).toEqual([]);
	});
});

describe('the changes the review page follows (S-1066)', () => {
	const item = (path: string) => ({ path, kind: 'item' as const });
	const thread = (path: string) => ({ path, kind: 'thread' as const });

	it('reads an item’s or a thread’s ID from its file’s name, and none from another file', () => {
		expect(itemOfPath('wip/kanban/stories/S-0041-review-page.md')).toBe('S-0041');
		expect(itemOfPath('wip/archive/kanban/tasks/T-0042-x.md')).toBe('T-0042');
		expect(itemOfPath('wip/threads/TH-0007-why.md')).toBe('TH-0007');
		expect(itemOfPath('wip/kanban/board.md')).toBe('');
		expect(itemOfPath('system-flow.yaml')).toBe('');
	});

	it('concerns the story for its item, a task’s, or a thread known to be on one of them', () => {
		const tasks = ['T-0042'];
		const known = ['TH-0007'];
		const of = (c: Parameters<typeof changesFor>[0]) => changesFor(c, 'S-0041', tasks, known);
		expect(of([item('wip/kanban/stories/S-0041-x.md')])).toEqual({
			all: false,
			story: true,
			threads: []
		});
		expect(of([item('wip/kanban/tasks/T-0042-x.md')]).story).toBe(true);
		expect(of([thread('wip/threads/TH-0007-x.md')]).story).toBe(true);
	});

	it('names a thread not known to be on the story, and concerns nothing for another story', () => {
		const of = (c: Parameters<typeof changesFor>[0]) => changesFor(c, 'S-0041', ['T-0042'], []);
		expect(of([item('wip/kanban/stories/S-0042-x.md')])).toEqual({
			all: false,
			story: false,
			threads: []
		});
		expect(of([thread('wip/threads/TH-0009-x.md'), thread('wip/threads/TH-0009-x.md')])).toEqual({
			all: false,
			story: false,
			threads: ['TH-0009']
		});
		// a narrative or a document of the story is not what the page reads again
		expect(of([{ path: 'wip/agents/S-0041.md', kind: 'narrative' }]).story).toBe(false);
	});

	it('reads everything again for the manifest or a file the server could not tell apart', () => {
		expect(changesFor([{ path: 'system-flow.yaml', kind: 'project' }], 'S-0041', [], []).all).toBe(
			true
		);
		expect(changesFor([{ path: 'x', kind: 'other' }], 'S-0041', [], []).all).toBe(true);
	});
});
