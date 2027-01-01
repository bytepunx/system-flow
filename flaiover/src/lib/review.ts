// Pure helpers for the review page (S-0041).

import { localTime } from './localtime';
import { holdReload } from './reloadhold';
import type { QueueEntry, QueueReason } from './components/MergeQueue.svelte';
import type { Change } from './changes';
import type { OpenCriterion } from './waivers';

export type Criterion = { text: string; checked: boolean };

/** The checkboxes under "## Acceptance criteria" in a story body. */
export function criteriaOf(body: string): Criterion[] {
	const section = sectionOf(body, 'Acceptance criteria');
	const out: Criterion[] = [];
	for (const line of section.split('\n')) {
		const m = /^\s*[-*]\s+\[( |x|X)\]\s+(.*\S)\s*$/.exec(line);
		if (m) out.push({ checked: m[1] !== ' ', text: m[2] });
	}
	return out;
}

/**
 * What showed a ticked criterion met, as the story's front matter keeps it (workitem.Evidence,
 * ADR-0404): its words, the commit, the files, and the test or check, or a formula step's task in
 * their place, and who ticked it and when.
 */
export type Evidence = {
	criterion: string;
	commit: string;
	files: string[] | null;
	test: string;
	task?: string;
	by: string;
	at: string;
};
/** A ticked criterion's evidence as the review page shows it: the commit short, or the task. */
export type EvidenceView = {
	commit: string;
	files: string[];
	test: string;
	task: string;
	by: string;
	at: string;
};

/**
 * Each criterion's evidence, in criteriaOf's order: a ticked criterion's is the entry with its
 * exact words, so a reworded criterion has none; an unticked one, or one the operator ticked with
 * none, has null. An entry whose words no ticked criterion has is not shown.
 */
export function criteriaEvidence(
	criteria: Criterion[],
	evidence: Evidence[] | null | undefined
): (EvidenceView | null)[] {
	return criteria.map((c) => {
		const e = c.checked ? (evidence ?? []).find((x) => x.criterion === c.text) : undefined;
		if (!e) return null;
		const task = e.task ?? '';
		return {
			commit: task ? '' : (e.commit ?? '').slice(0, 7),
			files: task ? [] : (e.files ?? []),
			test: task ? '' : (e.test ?? ''),
			task,
			by: e.by ?? '',
			at: e.at ?? ''
		};
	});
}

/** The text under a level-two heading, up to the next one; empty when the heading is missing. */
export function sectionOf(markdown: string, heading: string): string {
	const lines = markdown.split('\n');
	const start = lines.findIndex((l) => l.trim().toLowerCase() === `## ${heading}`.toLowerCase());
	if (start < 0) return '';
	const rest = lines.slice(start + 1);
	const end = rest.findIndex((l) => /^##\s/.test(l));
	return (end < 0 ? rest : rest.slice(0, end)).join('\n').trim();
}

export type PatchKind = 'hunk' | 'add' | 'del' | 'context' | 'note';
/** One line of a patch: `sign` is its + or -, empty for the rest, and `text` is the line without it. */
export type PatchLine = { kind: PatchKind; sign: '+' | '-' | ''; text: string };

/**
 * A unified patch as lines with their kind, the sign of an added or removed line apart from its
 * text, so a view can put it in a margin. A hunk header and a "no newline" note keep their whole
 * text; the empty line the patch's last newline leaves is not a line.
 */
export function patchLines(patch: string): PatchLine[] {
	if (!patch) return [];
	const lines = patch.split('\n');
	if (lines[lines.length - 1] === '') lines.pop();
	return lines.map((raw): PatchLine => {
		if (raw.startsWith('@@')) return { kind: 'hunk', sign: '', text: raw };
		if (raw.startsWith('\\')) return { kind: 'note', sign: '', text: raw };
		if (raw.startsWith('+')) return { kind: 'add', sign: '+', text: raw.slice(1) };
		if (raw.startsWith('-')) return { kind: 'del', sign: '-', text: raw.slice(1) };
		// a context line begins with the space that stands where a sign would
		return { kind: 'context', sign: '', text: raw.startsWith(' ') ? raw.slice(1) : raw };
	});
}

/** Consecutive lines of one kind: a view outlines a run of added or of removed lines as one block. */
export type PatchRun = { kind: PatchKind; lines: PatchLine[] };

/** A unified patch as runs: every line beside its neighbours of the same kind, in the patch's order. */
export function patchRuns(patch: string): PatchRun[] {
	const runs: PatchRun[] = [];
	for (const line of patchLines(patch)) {
		const last = runs[runs.length - 1];
		if (last && last.kind === line.kind) last.lines.push(line);
		else runs.push({ kind: line.kind, lines: [line] });
	}
	return runs;
}

/**
 * Read a newline-delimited JSON response as it arrives, calling `each` for every complete line.
 * Lines that are not JSON are skipped; a last line without a newline is still delivered. The page
 * does not reload by itself until the response ends: what it tells, such as an acceptance, is told once.
 */
export async function readNdjson(
	response: Response,
	each: (line: Record<string, unknown>) => void
): Promise<void> {
	const emit = (raw: string) => {
		const text = raw.trim();
		if (!text) return;
		try {
			each(JSON.parse(text));
		} catch {
			// not a JSON line
		}
	};
	const release = holdReload(() => true);
	try {
		if (!response.body) {
			for (const l of (await response.text()).split('\n')) emit(l);
			return;
		}
		const reader = response.body.getReader();
		const decoder = new TextDecoder();
		let pending = '';
		for (;;) {
			const { value, done } = await reader.read();
			if (done) break;
			pending += decoder.decode(value, { stream: true });
			const lines = pending.split('\n');
			pending = lines.pop() ?? '';
			lines.forEach(emit);
		}
		emit(pending + decoder.decode());
	} finally {
		release();
	}
}

/** Where a step of flai verify got to (S-0270); a reused tier passed in an earlier run of the same head (S-0341), a tier another selected tier covers is skipped (S-0342), and a tier left to the merge queue's batch is queued (ADR-0174). */
export type VerifyState = 'passed' | 'failed' | 'not-reached' | 'reused' | 'skipped' | 'queued';
/** What a failed step found: a test, a check, or a linter's complaint, where it is, and what it says. */
export type VerifyFinding = { name?: string; path?: string; line?: number; message?: string };
/** One step of flai verify: one of its own, or a test or lint tier when `tier` is set. */
export type VerifyStep = {
	name: string;
	tier?: boolean;
	state: VerifyState;
	/** The tier that covers a skipped one. */
	covered_by?: string;
	duration_ms: number;
	duration?: string;
	findings?: VerifyFinding[];
	omitted?: number;
	command?: string[];
	dir?: string;
	exit_code?: number;
	/** When the run that ran a reused tier began, in UTC. */
	reused_from?: string;
};
/** A finding of flai check outside the story: it does not fail the story (S-0249). */
export type VerifyNote = {
	rule: string;
	level: string;
	path?: string;
	line?: number;
	message: string;
};
/** How a record's commit stands to the story branch's head (ADR-0292 §3), as flai judges it. */
export type KlusterHeadJudgement = {
	commit: string;
	head: string;
	/** The commit counts as the head: it is the head, or only design, docs, and wip changed since. */
	at_head: boolean;
	/** The commit is the head itself. */
	exact?: boolean;
	/** Paths outside design, docs, and wip that changed since, when that is why it is not at the head. */
	outside?: string[];
	/** Why it is not at the head; absent when it is. */
	why?: string;
};
/** One step of a namespace's last job, with its log in the main checkout. */
export type KlusterEvidenceStep = {
	name: string;
	started_at?: string;
	ended_at?: string;
	outcome: string;
	exit_code?: number;
	log?: string;
};
/** A story's namespace's last deploy, or teardown, as its record keeps it. */
export type KlusterDeployEvidence = {
	commit: string;
	/** running, passed, or failed. */
	outcome: string;
	failed_step?: string;
	exit_code?: number;
	error?: string;
	/** deploy or teardown. */
	job: string;
	/** The outcome in words: "passed", "failed at the build step", "is still running". */
	said: string;
	/** Who asked for it: a story's agent or flai serve; absent for one run in a shell. */
	asked_by?: string;
	started_at?: string;
	ended_at?: string;
	steps?: KlusterEvidenceStep[];
	head: KlusterHeadJudgement;
	passed_at_head: boolean;
};
/** The last checks run against a story's namespace since its deploy. */
export type KlusterChecksEvidence = {
	commit: string;
	/** passed, failed, timed-out, or cancelled. */
	outcome: string;
	log?: string;
	head: KlusterHeadJudgement;
	passed_at_head: boolean;
};
/**
 * What a story's kluster namespace shows of its change (ADR-0292 §6): its last deploy and checks
 * run, and whether each passed at the head of its branch. verify.status reads it on the host and
 * leaves it out while none applies: the action off, or a block with no deploy.
 */
export type KlusterEvidence = {
	applies: boolean;
	why?: string;
	story: string;
	namespace?: string;
	/** The story branch's head; absent when the branch cannot be resolved. */
	head?: string;
	/** The checks host action is on, so the checks must pass at the head too. */
	checks_on: boolean;
	deploy?: KlusterDeployEvidence;
	checks?: KlusterChecksEvidence;
	passed: boolean;
	commands?: { deploy: string; deploy_tool: string; checks: string; checks_tool: string };
};
/** One suite of the report (ADR-0312): the tiers its last run selected of it, whether it passed, and the head it ran at. */
export type VerifySuiteTiers = { name: string; tiers: string[]; passed: boolean; at?: string };
/**
 * A move out of the story's state whose transition reads the verify record: the state it goes to,
 * its verified rule's severity, none on the acceptance, whose gates judge its suites, and the
 * suites it needs, every one when `all`.
 */
export type VerifyMoveSuites = { to: string; severity?: string; all?: boolean; suites: string[] };
/** Why a suite the story's next moves need has not passed at its branch's head, as verify.status names it. */
export type VerifyUnpassedWhy =
	'not-run' | 'failed' | 'not-clean' | 'passed-at-another-head' | 'head-unknown';
/** A suite the story's close-out runs that has not passed at its head, why, and the commit its last entry is of. */
export type VerifySuiteUnpassed = { name: string; why: VerifyUnpassedWhy; at?: string };
/** flai verify's report for a story, as it stores the last one and verify.status answers it. */
export type VerifyReport = {
	story: string;
	commit: string;
	base: string;
	ran_at: string;
	duration_ms: number;
	duration?: string;
	passed: boolean;
	stopped_at?: string;
	paths?: string[];
	steps: VerifyStep[];
	notes?: VerifyNote[];
	/** The story's kluster namespace, read on the host as the page asks (S-0662). */
	kluster?: KlusterEvidence;
	/** The report's commit is not the head of the story's branch: the head moved since it ran (I-0384). */
	moved?: boolean;
	/** The close-out job running at another commit than the report's (I-0384). */
	running?: CloseoutProgress;
	/** The report's tiers by suite (S-0814); absent from an older flai. */
	suite_tiers?: VerifySuiteTiers[];
	/** The moves out of the story's state and the suites each needs (S-0814). */
	next?: VerifyMoveSuites[];
	/** The suites the close-out runs that have not passed at the head; absent when every one has. */
	unpassed?: VerifySuiteUnpassed[];
};
/**
 * A close-out job as flai answers it (closeout.Progress): its ID, when it started, the head it runs
 * at, its step, and, past its first round, the round it is on and the most it may run (ADR-0330).
 */
export type CloseoutProgress = {
	id: string;
	started: string;
	head?: string;
	step?: string;
	round?: number;
	rounds?: number;
};
/** What verify.status answers while a close-out job runs for a story that has no report yet (I-0384). */
export type VerifyRunning = { story: string; running: CloseoutProgress };
/** What verify.status answers for a story with a report or a running close-out job: the report, or the job alone. */
export type VerifyStatus = VerifyReport | VerifyRunning;

/** A finding or a note as a page shows it: where, as path:line and a name, and what it says. */
export type VerifyLine = { where: string; message: string };
/** A step as a row: its state in words, its duration or a reused tier's origin, and the findings when it failed. */
export type VerifyRow = {
	name: string;
	tier: boolean;
	state: VerifyState;
	label: string;
	duration: string;
	findings: VerifyLine[];
	/** How many findings flai left out past its cap. */
	omitted: number;
};
/**
 * A suite as the verification section draws it: its name, empty for a tier the report gives no
 * suite, which is drawn alone as before suites were recorded; its state in words, with the commit
 * it ran at when that is not the report's; and its tiers' rows in the order flai ran them.
 */
export type VerifySuiteGroup = { name: string; passed: boolean; label: string; rows: VerifyRow[] };
/** A suite a next move needs, and how it stands at the story's head: passed, or why not, in words. */
export type VerifyNeededSuite = { name: string; passed: boolean; label: string };
/**
 * A next move as the section names it: the state it goes to, what its rule does while a suite
 * has not passed, empty on the acceptance, whether it needs every suite, and the suites it needs.
 */
export type VerifyNeed = { to: string; rule: string; all: boolean; suites: VerifyNeededSuite[] };
/** A report as a page shows it: the outcome, the commit and when, a row per step, the notes apart. */
export type VerifyView = {
	/** Whether there is a report; false while a close-out runs before the story's first, and then only running is said. */
	reported: boolean;
	passed: boolean;
	outcome: string;
	commit: string;
	base: string;
	ranAt: string;
	duration: string;
	rows: VerifyRow[];
	/** The tier rows grouped by suite (S-0814); each tier a group of its own when the report gives no suites. */
	suites: VerifySuiteGroup[];
	/** The story's next moves and the suites each needs; empty when the report does not say. */
	needs: VerifyNeed[];
	notes: VerifyLine[];
	/** That the report is from before the branch's head moved; empty when it is at the head. */
	moved: string;
	/** The close-out job running at another commit, its head, step, and start; empty when none runs. */
	running: string;
};

const STATE_LABEL: Record<VerifyState, string> = {
	passed: 'passed',
	failed: 'failed',
	'not-reached': 'not reached',
	reused: 'reused',
	skipped: 'skipped',
	queued: 'left to the merge queue'
};

/** A step's state in words: a skipped step names the tier that covers it, when the report does. */
function label(s: VerifyStep): string {
	if (s.state === 'skipped' && s.covered_by) return `skipped: covered by ${s.covered_by}`;
	return STATE_LABEL[s.state] ?? s.state;
}

/** A step not reached, skipped, or left to the merge queue ran nothing, so it has no duration. */
const RAN_NOTHING: VerifyState[] = ['not-reached', 'skipped', 'queued'];

/** A duration in milliseconds as flai writes one when the report carries none: 340ms, 5.1s. */
function took(ms: number): string {
	return ms < 1000 ? `${Math.round(ms)}ms` : `${(ms / 1000).toFixed(1)}s`;
}

/** Where a finding or note is, as flai verify prints it: path:line, then its name. */
function where(path?: string, line?: number, name?: string): string {
	const loc = path ? (line ? `${path}:${line}` : path) : '';
	return [loc, name ?? ''].filter((s) => s).join(' ');
}

/** A step's duration as its row shows it: none when not reached, skipped, or queued, and for a reused tier the run it comes from. */
function rowDuration(s: VerifyStep): string {
	if (RAN_NOTHING.includes(s.state)) return '';
	if (s.state === 'reused' && s.reused_from) return `from ${localTime(s.reused_from)}`;
	return s.duration ?? took(s.duration_ms);
}

/**
 * The tier rows grouped by the report's suites (S-0814), in the report's order of suites, each
 * suite's rows in the order flai ran them; a tier no suite names, as every tier of a report from
 * an older flai, is a group of its own with no name, after them.
 */
function suiteGroups(report: VerifyReport, rows: VerifyRow[]): VerifySuiteGroup[] {
	const suites = report.suite_tiers ?? [];
	const suiteOf = (r: VerifyRow) => suites.find((s) => s.tiers.includes(r.name));
	const tiers = rows.filter((r) => r.tier);
	const named = suites.map((s): VerifySuiteGroup => {
		const at = s.at && s.at !== report.commit ? ` at ${s.at.slice(0, 12)}` : '';
		return {
			name: s.name,
			passed: s.passed,
			label: `${s.passed ? 'passed' : 'not passed'}${at}`,
			rows: tiers.filter((r) => suiteOf(r) === s)
		};
	});
	return [...named, ...tiers.filter((r) => !suiteOf(r)).map(aloneGroup)];
}

/** A tier no suite names as a group of its own, with no name, drawn as its row alone. */
function aloneGroup(r: VerifyRow): VerifySuiteGroup {
	return { name: '', passed: r.state === 'passed', label: r.label, rows: [r] };
}

const UNPASSED_LABEL: Record<VerifyUnpassedWhy, string> = {
	'not-run': 'not run',
	failed: 'failed',
	'not-clean': 'passed at the head, but not in a clean run',
	'passed-at-another-head': 'passed at another head',
	'head-unknown': 'the head could not be read'
};

/** Why a suite has not passed at the head, in words, with the commit it failed or passed at when flai gives it. */
function unpassedLabel(u: VerifySuiteUnpassed): string {
	const at = u.at?.slice(0, 12);
	if (at && u.why === 'passed-at-another-head') return `passed at ${at}, not the head`;
	if (at && u.why === 'failed') return `failed at ${at}`;
	return UNPASSED_LABEL[u.why] ?? u.why;
}

const RULE_LABEL: Record<string, string> = {
	refuse: 'refused until they pass',
	warn: 'warns until they pass'
};

/**
 * The story's next moves and the suites each needs (S-0814), each suite passed at the head unless
 * the report's unpassed names it, and then why, in words.
 */
function nextNeeds(report: VerifyReport): VerifyNeed[] {
	const unpassed = report.unpassed ?? [];
	return (report.next ?? []).map((m) => ({
		to: m.to,
		rule: m.severity ? (RULE_LABEL[m.severity] ?? m.severity) : '',
		all: m.all === true,
		suites: m.suites.map((name): VerifyNeededSuite => {
			const u = unpassed.find((x) => x.name === name);
			if (!u) return { name, passed: true, label: 'passed at the head' };
			return { name, passed: false, label: unpassedLabel(u) };
		})
	}));
}

/**
 * A report as rows for the review page (S-0270): a row per step in the order flai ran them, with
 * the findings under the step that failed only; a step not reached or skipped has no duration, and
 * a reused tier shows, in its place, when the run it comes from began (S-0341). The notes from
 * outside the story are apart, since they do not fail it. A report from before the head moved
 * says so, and a close-out running at another commit is named with its job, step, and start; while
 * one runs before the story's first report, the view says only that (I-0384). The tier rows are
 * grouped by suite too, and the story's next moves name the suites they need and how each stands
 * at the head (S-0814).
 */
export function verifyView(status: VerifyStatus): VerifyView {
	const running = status.running ? runningNote(status.running) : '';
	if (!('steps' in status)) {
		return {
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
			running
		};
	}
	const report = status;
	const head = report.running?.head;
	const rows = report.steps.map((s): VerifyRow => ({
		name: s.name,
		tier: s.tier === true,
		state: s.state,
		label: label(s),
		duration: rowDuration(s),
		findings:
			s.state === 'failed'
				? (s.findings ?? []).map((f) => ({
						where: where(f.path, f.line, f.name),
						message: f.message ?? ''
					}))
				: [],
		omitted: s.state === 'failed' ? (s.omitted ?? 0) : 0
	}));
	return {
		reported: true,
		passed: report.passed,
		outcome: report.passed
			? 'Passed every step'
			: report.stopped_at
				? `Stopped at ${report.stopped_at}`
				: 'Failed',
		commit: report.commit.slice(0, 12),
		base: report.base,
		ranAt: report.ran_at,
		duration: report.duration ?? took(report.duration_ms),
		rows,
		suites: suiteGroups(report, rows),
		needs: nextNeeds(report),
		notes: (report.notes ?? []).map((n) => ({
			where: where(n.path, n.line, n.rule),
			message: `${n.level}: ${n.message}`
		})),
		moved: report.moved
			? `This report is from before the head moved${head ? ` to ${head.slice(0, 12)}` : ''}.`
			: '',
		running
	};
}

/**
 * A running close-out job in words (I-0384): the head it runs at, short, its ID, its step, past its
 * first round the round it is on (ADR-0330), and when it started; each part left out when flai
 * gives none.
 */
export function runningNote(job: CloseoutProgress): string {
	const at = job.head ? ` at ${job.head.slice(0, 12)}` : '';
	const step = job.step ? `, at ${job.step}` : '';
	const round = laterRound(job) ? `, in ${roundOf(job)}` : '';
	const since = job.started ? `, since ${localTime(job.started)}` : '';
	return `Close-out running${at}: job ${job.id}${step}${round}${since}.`;
}

/** Whether a job is past its first round: flai names no round for a job of one (ADR-0330 §6). */
function laterRound(job: { round?: number }): boolean {
	return (job.round ?? 0) > 1;
}

/**
 * The round a job is on, or ended on, in words, led by word: round 2 of 3, or round 2 when flai
 * gives no most.
 */
function roundOf(job: { round?: number; rounds?: number }, word = 'round'): string {
	return `${word} ${job.round}${job.rounds ? ` of ${job.rounds}` : ''}`;
}

/**
 * What accept.resolve answers once flai serve took the request (S-0804): the story, the job's ID,
 * whether this request started it or one of the story ran already, where its output is, and what
 * it does, in a sentence.
 */
export type ResolveStarted = {
	id: string;
	job: string;
	started: boolean;
	running: boolean;
	log: string;
	reason: string;
};
/** A step or tier of a job as its log's progress lines show it (closeout.StepProgress). */
export type JobStep = {
	name: string;
	kind: 'step' | 'tier';
	/** Who ran it: flai verify, the resolve job itself, or a state job itself. */
	source: 'verify' | 'resolve' | 'state';
	/** Absent for a tier that ended without running, as one reused or skipped. */
	started?: string;
	/** Absent, with outcome, while it runs. */
	ended?: string;
	outcome?: string;
};
/**
 * A step of a job a state's runs started (closeout.StateStep, S-0810): the rebase, a suite, or a
 * cluster step, with when it started and ended, how, and why it was skipped or failed, or what it
 * ran. One skipped has no start; one not yet started has neither a start nor an outcome.
 */
export type StateJobStep = {
	kind: 'rebase' | 'suite' | 'kluster';
	/** rebase, the suite's name or all, or the cluster step's, deploy or checks. */
	name: string;
	started?: string;
	ended?: string;
	/** passed, failed, or skipped, once it ended. */
	outcome?: string;
	reason?: string;
};
/**
 * A story's last close-out, Rebase and resolve, or state job as resolve.status answers it
 * (closeout.JobStatus and whether it runs): when it started and ended, its verdict and the step it
 * stopped at, how a resolve or state job ended and why, the step and tier it is on, its steps, and
 * where its log is; a state job's state, when the story entered it, and its own steps too.
 */
export type ResolveJob = {
	id: string;
	story: string;
	/** resolve for a Rebase and resolve, state for a job a state's runs started; absent for a close-out. */
	kind?: string;
	by: string;
	started: string;
	head?: string;
	ended?: string;
	exit_code?: number;
	/** passed, stopped, failed, or interrupted, when flai serve's restart cut the job short. */
	verdict?: string;
	stopped_at?: string;
	commit?: string;
	duration_ms?: number;
	/**
	 * Once a resolve job ended, stayed in review, sent back, or left review (ADR-0325), when its
	 * story was moved out of review while it ran; once a state job ended, stayed in its
	 * state, sent back, not sent back, or head moved (ADR-0358), when its story's branch moved off
	 * the head it waited at, or, in a validating lane, main moved, when flai serve restarts it over
	 * main's new head with the approval kept (ADR-0397 §4); absent for one interrupted.
	 */
	outcome?: string;
	thread?: string;
	conflicts?: string[];
	reason?: string;
	step?: string;
	tier?: string;
	steps?: JobStep[];
	log: string;
	running: boolean;
	/** The state a state job runs for, and when the story entered it. */
	state?: string;
	entry?: string;
	/** A state job's steps in the order they run, each as it stands. */
	state_steps?: StateJobStep[];
	/**
	 * The round of its close-out the job is on, or ended on, and the most it may run (ADR-0330 §6);
	 * absent for a job of one round.
	 */
	round?: number;
	rounds?: number;
	/** Why each round after the first started, in the order they ran; absent for a job of one round. */
	round_reasons?: JobRoundReason[];
	/** What a running state job's cluster step waits on (ADR-0358 §1); absent while it waits on nothing. */
	waits_on?: JobWait;
};
/**
 * What a running job waits on (closeout.JobWait): the story's deploy or checks run to be recorded at
 * a commit, since when, and the flai release whose upgrade holds it, when one does.
 */
export type JobWait = {
	/** kluster deploy or kluster checks. */
	kind: string;
	story: string;
	commit: string;
	since: string;
	held?: string;
};
/** Why a close-out started a round after its first (closeout.RoundReason). */
export type JobRoundReason = { round: number; why: string };
/** What resolve.status answers: the story, and its last job, absent when it has had none. */
export type ResolveStatus = { id: string; job?: ResolveJob };

/**
 * How a job ended, as the review page says it: held is a job whose rebase stopped on conflicts that
 * the merger or the story's agent took, with the story kept in review, or returned there from the
 * validating lane with its approval kept (ADR-0401 §3, §5); not-sent-back is a state job a step of
 * which failed that moved nothing; left-review is a resolve job whose story was moved out of review while it ran
 * (ADR-0325); head-moved is a state job whose story's branch moved off the head it waited at, no
 * step of which failed (ADR-0358); main-moved is a validating lane's job flai serve stopped and
 * starts again because main moved by paths that overlap the story's change (ADR-0397 §4).
 */
export type JobEndKind =
	| 'stayed'
	| 'held'
	| 'sent-back'
	| 'not-sent-back'
	| 'left-review'
	| 'head-moved'
	| 'main-moved'
	| 'interrupted'
	| 'closed-out';
/** A job's end as the review page shows it: what came of it, why, and what it names. */
export type JobEnd = {
	kind: JobEndKind;
	headline: string;
	reason: string;
	/** The send-back thread, when the job opened one. */
	thread: string;
	/** The paths the rebase stopped on, which the job aborted, or left to the merger or the agent. */
	conflicts: string[];
	/** The step a close-out stopped at; empty when none. */
	stoppedAt: string;
};
/**
 * A state job's step as its activity stream lists it: its name as flai's log names it, how it
 * stands (passed, failed, skipped, running, pending, interrupted, or not run), why it was skipped
 * or failed, or what it ran, and when it started and ended; empty when the job does not say.
 */
export type JobStepRow = {
	label: string;
	outcome: string;
	reason: string;
	startedAt: string;
	endedAt: string;
};
/** A job as the review page shows it while it runs and once it ended. */
export type JobView = {
	/** Rebase and resolve, Close-out, or, for a job a state's runs started, Runs on entering <state>. */
	label: string;
	running: boolean;
	/** The steps it is on, outermost first, such as close-out › flai verify › check; empty when its log cannot say. */
	step: string;
	/** The tiers running, comma-separated; empty when none does. */
	tiers: string;
	/**
	 * While it runs, what it waits on: what, of which story, at which head, since when, and the
	 * upgrade that holds it, if one does (ADR-0358 §1); empty when its record names none.
	 */
	waits: string;
	/** The state a state job runs for; empty for any other job. */
	state: string;
	/** A state job's steps in the order they run; empty for any other job. */
	steps: JobStepRow[];
	/**
	 * Past its first round, the round it is on with why it started while it runs, or the round it
	 * ended on once it ended; empty for a job of one round.
	 */
	round: string;
	/**
	 * Why each round after the first started: while it runs, those before the one it is on; once
	 * it ended, every one. Empty for a job of one round.
	 */
	roundReasons: string[];
	/** Null while it runs. */
	end: JobEnd | null;
};

/** A span of milliseconds as the review page counts it up: 7s, 1m 05s, 1h 02m. */
export function elapsed(ms: number): string {
	const s = Math.max(0, Math.floor(ms / 1000));
	const m = Math.floor(s / 60);
	const h = Math.floor(m / 60);
	const two = (n: number) => String(n).padStart(2, '0');
	if (h) return `${h}h ${two(m % 60)}m`;
	return m ? `${m}m ${two(s % 60)}s` : `${s}s`;
}

/**
 * How long a job has run at now, in milliseconds since the epoch, while it runs; once it ended,
 * how long it ran, from its duration or its start and end. Empty when its start cannot be read.
 */
export function jobElapsed(job: ResolveJob, now: number): string {
	if (!job.running && job.duration_ms !== undefined) return elapsed(job.duration_ms);
	const from = Date.parse(job.started);
	const to = !job.running && job.ended ? Date.parse(job.ended) : now;
	return Number.isFinite(from) && Number.isFinite(to) ? elapsed(to - from) : '';
}

/** The send back's words for a close-out that did not pass: the step it stopped at, or failed. */
function stopped(job: ResolveJob): string {
	return job.stopped_at ? `stopped at ${job.stopped_at}` : 'failed';
}

/** What a state job that did not pass stopped on, in words: the step it stopped at, or a step. */
function failedStep(job: ResolveJob): string {
	return `${job.stopped_at || 'a step'} failed`;
}

/** What a running job waits on, in words, as flai's JobWait.Describe words it. */
function waitOf(w: JobWait): string {
	const held = w.held ? `, held for the upgrade to flai ${w.held}` : '';
	return `the ${w.kind} of ${w.story} at ${short(w.commit)} since ${localTime(w.since)}${held}`;
}

/**
 * How an ended state job came out (S-0810): returned to review from the validating lane on a
 * rebase's conflicts the merger or the agent took (ADR-0401 §5), interrupted at the step it was on, sent back by its
 * state's send-back move with what failed, its branch moved off the head it waited at, restarted
 * in a validating lane as main moved (ADR-0397 §4), a step failed and nothing was sent back, or
 * every step that ran passed and the story stayed in the state.
 */
function stateEndOf(job: ResolveJob, base: Omit<JobEnd, 'kind' | 'headline'>): JobEnd {
	const state = job.state ?? '';
	if (job.outcome === 'stayed in review' && job.verdict !== 'interrupted')
		return {
			...base,
			kind: 'held',
			headline: `Returned to review from ${state}: the rebase stopped on conflicts, which the merger or the story’s agent settles; the approval is kept`
		};
	if (job.verdict === 'interrupted')
		return {
			...base,
			kind: 'interrupted',
			headline: `Interrupted${job.step ? ` at ${job.step}` : ''}: flai serve restarted while job ${job.id} ran; nothing was sent back`
		};
	if (job.outcome === 'sent back')
		return {
			...base,
			kind: 'sent-back',
			headline: base.conflicts.length
				? `Sent back from ${state}: the rebase stopped on conflicts`
				: `Sent back from ${state}: ${failedStep(job)}`
		};
	if (job.outcome === 'head moved')
		return {
			...base,
			kind: 'head-moved',
			headline:
				'Ended as the branch’s head moved: nothing failed, and flai serve starts the job again at the new head'
		};
	if (job.outcome === 'main moved')
		return {
			...base,
			kind: 'main-moved',
			headline: `Restarted in ${state} as main moved by paths that overlap the story’s change: nothing was sent back, the approval is kept, and flai serve starts the job again over main’s new head`
		};
	if (job.verdict !== 'passed' || job.outcome === 'not sent back')
		return { ...base, kind: 'not-sent-back', headline: `Not sent back: ${failedStep(job)}` };
	return { ...base, kind: 'stayed', headline: `Stayed in ${state}: every step that ran passed` };
}

/**
 * How a resolve job whose story left review while it ran came out (ADR-0325): its close-out passed,
 * or it stopped or failed, whether flai serve stopped it when the story left review or a step did,
 * and, the story being out of review, nothing was kept in review or sent back. Its reason names
 * the state, who moved it, and when, why it stopped, and after a passed close-out how to move it
 * back.
 */
function leftReviewOf(job: ResolveJob, base: Omit<JobEnd, 'kind' | 'headline'>): JobEnd {
	const kind = 'left-review';
	if (job.verdict === 'passed')
		return {
			...base,
			kind,
			headline: `Left review while the job ran: the close-out passed, but ${job.story} is no longer in review`
		};
	return {
		...base,
		kind,
		headline: `Left review while the job ran: the job ${stopped(job)}; nothing was sent back`
	};
}

/** How an ended job came out, from its outcome, else its verdict. */
function endOf(job: ResolveJob): JobEnd {
	const base = {
		reason: job.reason ?? '',
		thread: job.thread ?? '',
		conflicts: job.conflicts ?? [],
		stoppedAt: job.stopped_at ?? ''
	};
	if (job.kind === 'state') return stateEndOf(job, base);
	if (job.verdict === 'interrupted')
		return {
			...base,
			kind: 'interrupted',
			headline: `Interrupted: flai serve restarted while job ${job.id} ran; nothing was sent back`
		};
	if (job.outcome === 'left review') return leftReviewOf(job, base);
	if (job.outcome === 'stayed in review' && job.verdict !== 'passed')
		return {
			...base,
			kind: 'held',
			headline: `Stayed in review: the rebase stopped on conflicts, which the merger or the story’s agent settles before ${job.story} can be accepted`
		};
	if (job.outcome === 'stayed in review')
		return {
			...base,
			kind: 'stayed',
			headline: `Stayed in review: ${job.story} is ready to accept`
		};
	if (job.outcome === 'sent back')
		return {
			...base,
			kind: 'sent-back',
			headline: base.conflicts.length
				? 'Sent back to in-progress: the rebase stopped on conflicts'
				: job.stopped_at === 'rebase'
					? 'Sent back to in-progress: the rebase did not end clean'
					: `Sent back to in-progress: the close-out ${stopped(job)}`
		};
	return {
		...base,
		kind: 'closed-out',
		headline:
			job.verdict === 'passed'
				? 'The close-out passed; no Rebase and resolve ran'
				: `The close-out ${stopped(job)}; no Rebase and resolve ran`
	};
}

/**
 * A job's rounds as the review page says them (ADR-0330 §6): while it runs, the round it is on and
 * why it started, with each earlier round's why; once it ended, the round it ended on, with every
 * later round's why. Nothing for a job of one round.
 */
function roundsOf(job: ResolveJob): Pick<JobView, 'round' | 'roundReasons'> {
	if (!laterRound(job)) return { round: '', roundReasons: [] };
	const reasons = job.round_reasons ?? [];
	const said = (r: JobRoundReason) => `Round ${r.round}: ${r.why}`;
	if (!job.running) return { round: `Ended in ${roundOf(job)}`, roundReasons: reasons.map(said) };
	const why = reasons.find((r) => r.round === job.round)?.why;
	return {
		round: `${roundOf(job, 'Round')}${why ? `: ${why}` : ''}`,
		roundReasons: reasons.filter((r) => r.round < (job.round ?? 0)).map(said)
	};
}

/** A state job's step as flai's log and threads name it (closeout.StateStep.Label). */
function stateStepLabel(s: StateJobStep): string {
	if (s.kind === 'suite' && s.name === 'all') return 'every suite';
	return s.kind === 'suite' || s.kind === 'kluster' ? `${s.kind} ${s.name}` : s.name;
}

/**
 * A state job's step as its stream lists it: its outcome once it ended; else, while the job runs,
 * running once started and pending before, and once the job ended, interrupted once started and
 * not run before.
 */
function stateStepRow(s: StateJobStep, running: boolean): JobStepRow {
	const begun = running ? 'running' : 'interrupted';
	const unbegun = running ? 'pending' : 'not run';
	return {
		label: stateStepLabel(s),
		outcome: s.outcome || (s.started ? begun : unbegun),
		reason: s.reason ?? '',
		startedAt: s.started ?? '',
		endedAt: s.ended ?? ''
	};
}

/**
 * A close-out, Rebase and resolve, or state job as the review page shows it (S-0804, S-0814).
 * While it runs, the steps it is on: the resolve or state job's own (the rebase, the close-out, a
 * suite, or a cluster step), then the close-out's step as flai serve names it, then flai verify's,
 * and the tiers running. Once it ended, how: a resolve job that stayed in review, one sent back
 * with its thread and the paths in conflict or the step, one whose story left review while it ran,
 * one interrupted, or a close-out's verdict;
 * a state job that stayed in its state, one sent back with its thread, one a step of which failed
 * that sent nothing back, one whose branch moved off its head, or one interrupted at its step.
 * While its cluster step waits, it says on what (ADR-0358). A state job names its state, and lists
 * each of its steps with its outcome and why, a skipped cluster step's among them. Past its first
 * round, the job names its rounds and why each after the first started (ADR-0330 §6).
 */
export function jobView(job: ResolveJob): JobView {
	const isState = job.kind === 'state';
	const state = isState ? (job.state ?? '') : '';
	const label =
		job.kind === 'resolve'
			? 'Rebase and resolve'
			: isState
				? `Runs on entering ${state}`
				: 'Close-out';
	const steps = (job.state_steps ?? []).map((s) => stateStepRow(s, job.running));
	const rounds = roundsOf(job);
	if (!job.running)
		return {
			label,
			running: false,
			step: '',
			tiers: '',
			waits: '',
			state,
			steps,
			...rounds,
			end: endOf(job)
		};
	const own = isState ? 'state' : 'resolve';
	const on = (job.steps ?? []).filter((s) => s.started && !s.ended);
	const names = on.filter((s) => s.kind === 'step' && s.source === own).map((s) => s.name);
	if (job.step && !names.includes(job.step)) names.push(job.step);
	names.push(...on.filter((s) => s.kind === 'step' && s.source === 'verify').map((s) => s.name));
	const tiers = on.filter((s) => s.kind === 'tier').map((s) => s.name);
	if (job.tier && !tiers.includes(job.tier)) tiers.push(job.tier);
	return {
		label,
		running: true,
		step: names.join(' › '),
		tiers: tiers.join(', '),
		waits: job.waits_on ? waitOf(job.waits_on) : '',
		state,
		steps,
		...rounds,
		end: null
	};
}

/** A deploy or a checks run of the story's namespace as the review page shows it (S-0662). */
export type KlusterRunView = {
	/** A deploy's or teardown's, or a checks run's: their logs are shown in different places. */
	kind: 'deploy' | 'checks';
	/** Deploy, Teardown, or Checks. */
	label: string;
	/** Its commit, short. */
	commit: string;
	/** Its outcome in words. */
	outcome: string;
	/**
	 * Its state (ADR-0357 §4): running, passed, or failed, a run that timed out or was interrupted
	 * counting as failed; another outcome, such as a cancelled checks run, as it is.
	 */
	state: string;
	/** Its outcome's colour: a run that failed or timed out failed. */
	tone: 'running' | 'passed' | 'failed' | 'other';
	/** It was interrupted, which counts as failed, and flai serve tries it again; absent otherwise. */
	interrupted?: boolean;
	/**
	 * While it runs, the board card's job (ADR-0357 §3): the step or the check that runs and when it
	 * started, for the pulsing deploying or checking dot; absent once it ended, and for a teardown.
	 */
	job?: { step?: string; started: string };
	/** Who asked for it, in words. */
	asked: string;
	/** When it ended, in UTC; empty when it has not or the record does not say. */
	endedAt: string;
	atHead: boolean;
	/** How it stands to the head, in words: at the head, or why not. */
	head: string;
	/** Where its log is shown; empty when it has none. */
	logHref: string;
	/** What the log link opens. */
	logLabel: string;
};
/** A story's kluster evidence as the review page shows it beside the criteria (S-0662). */
export type KlusterView = {
	namespace: string;
	/** The story branch's head, short; empty when the branch cannot be resolved. */
	head: string;
	passed: boolean;
	/** The checks host action is on, so the checks must pass at the head too. */
	checksOn: boolean;
	/** Whether the namespace passed at the head, in a sentence. */
	headline: string;
	deploy: KlusterRunView | null;
	checks: KlusterRunView | null;
	/** What the page says in place of a deploy the record lacks. */
	noDeploy: string;
	/** What the page says in place of a checks run the record lacks. */
	noChecks: string;
};

/** Where the review page shows a checks run's log: its Checks section. */
export const CHECKS_LOG_HREF = '#review-checks';

const short = (commit: string | undefined) => (commit ?? '').slice(0, 12);

/** How a record's commit stands to the head, in words. */
function headWords(j: KlusterHeadJudgement): string {
	if (!j.at_head) return `not at the head: ${j.why ?? 'its commit is not the head'}`;
	if (j.exact) return 'at the head';
	return `at the head: from ${short(j.commit)}, which differs only under design, docs, and wip`;
}

const asked = (by: string | undefined) => (by ? `asked by ${by}` : 'who asked is not recorded');

/**
 * A deploy's or a checks run's state (ADR-0357 §4): running, passed, or failed, a run that timed out
 * or was interrupted counting as failed; another outcome, such as a cancelled checks run, as it is.
 */
export function runState(outcome: string | undefined): string {
	if (outcome === 'running') return 'running';
	if (outcome === 'passed' || outcome === 'done') return 'passed';
	if (outcome === 'failed' || outcome === 'interrupted' || outcome === 'timed-out') return 'failed';
	return outcome ?? '';
}

const toneOf = (state: string): KlusterRunView['tone'] =>
	state === 'running' || state === 'passed' || state === 'failed' ? state : 'other';

/**
 * A story's checks run as flai's checks.status answers it through GET /api/items/:id/checks (Go's
 * checksstate.Run), as much of it as the review page reads: whether it runs, the check that runs,
 * its steps, its outcome once it ended, when it started and ended, its log, who asked, and the
 * namespace and commit it runs against.
 */
export type ChecksStatus = {
	story?: string;
	running?: boolean;
	/** The check that runs. */
	current?: string;
	steps?: {
		name: string;
		command?: string;
		started?: string;
		ended?: string;
		exit?: number | null;
	}[];
	/** passed, failed, timed-out, cancelled, or interrupted, once it ended. */
	outcome?: string;
	started?: string;
	ended?: string;
	/** The run's log, from the project's root: .flai-cache/checks/<story>-<stamp>.log. */
	log?: string;
	asked_by?: string;
	namespace?: string;
	commit?: string;
};

/**
 * A deploy's view: its log is the Deployments page's Logs pane, deploymentsHref#logs. It runs while
 * its record says running and flai does not say it was interrupted, which flai says of a record
 * still saying running once kluster's lock no longer names its job (lastJob); its job, for the
 * deploying dot, names the step its record says runs. A running teardown has no dot (ADR-0357 §1).
 */
function deployRun(d: KlusterDeployEvidence, deploymentsHref: string): KlusterRunView {
	const interrupted = d.outcome === 'running' && (d.said ?? '').startsWith('was interrupted');
	const state = runState(interrupted ? 'interrupted' : d.outcome);
	const step = d.steps?.find((s) => s.outcome === 'running')?.name;
	return {
		kind: 'deploy',
		label: d.job === 'teardown' ? 'Teardown' : 'Deploy',
		commit: short(d.commit),
		outcome: state === 'running' && step ? `running, at its ${step} step` : d.said || d.outcome,
		state,
		tone: toneOf(state),
		interrupted: d.outcome === 'interrupted' || interrupted || undefined,
		job:
			state === 'running' && d.job !== 'teardown'
				? { step, started: d.started_at ?? '' }
				: undefined,
		asked: asked(d.asked_by),
		endedAt: d.ended_at ?? '',
		atHead: d.head.at_head,
		head: headWords(d.head),
		logHref: d.steps?.length ? `${deploymentsHref}#logs` : '',
		logLabel: d.failed_step ? `the ${d.failed_step} step's log` : "its steps' logs"
	};
}

/** A checks run's view: its log is where the review page shows checks logs. */
function checksRun(c: KlusterChecksEvidence): KlusterRunView {
	const state = runState(c.outcome);
	return {
		kind: 'checks',
		label: 'Checks',
		commit: short(c.commit),
		outcome: c.outcome === 'timed-out' ? 'timed out' : c.outcome,
		state,
		tone: toneOf(state),
		interrupted: c.outcome === 'interrupted' || undefined,
		asked: asked(undefined),
		endedAt: '',
		atHead: c.head.at_head,
		head: headWords(c.head),
		logHref: c.log ? CHECKS_LOG_HREF : '',
		logLabel: 'its log'
	};
}

/**
 * A checks run that runs, as checks.status says (ADR-0357 §4): the namespace's record names a run
 * only once it ended, so the page's read of the story's checks status says one runs. flai judges how
 * a commit stands to the head only once the run ended, so until then the run is at the head only
 * when its commit is the head itself.
 */
function checksRunning(c: ChecksStatus, head: string | undefined): KlusterRunView {
	const exact = !!c.commit && c.commit === head;
	return {
		kind: 'checks',
		label: 'Checks',
		commit: short(c.commit),
		outcome: c.current ? `running, at its ${c.current} check` : 'running',
		state: 'running',
		tone: 'running',
		job: { step: c.current, started: c.started ?? '' },
		asked: asked(c.asked_by),
		endedAt: '',
		atHead: exact,
		head: exact
			? 'at the head'
			: 'not the head itself: flai judges how it stands to the head once it ends',
		logHref: c.log ? CHECKS_LOG_HREF : '',
		logLabel: 'its log'
	};
}

/**
 * A story's kluster evidence as the review page shows it beside the criteria (S-0662): the
 * namespace's last deploy and checks run, each with its commit, outcome, who asked, when it ended,
 * whether it is at the head and why not, and where its log is. A deploy's log opens the Deployments
 * page, at deploymentsHref, on its Logs pane; a checks run's opens the page's Checks section. Each
 * is running, passed, or failed (ADR-0357 §4, S-0921): a deploy runs while its record says so, and a
 * checks run while checks, the story's checks status as the page last read it, says so, in place of
 * the last run that ended. Null when no evidence applies, and the page shows nothing.
 */
export function klusterView(
	e: KlusterEvidence | undefined | null,
	deploymentsHref: string,
	checks?: ChecksStatus | null
): KlusterView | null {
	if (!e?.applies) return null;
	const head = short(e.head);
	const what = e.checks_on ? 'deployed and checked' : 'deployed';
	let headline: string;
	if (!head) headline = `${e.story} has no branch story/${e.story}, so nothing is at its head`;
	else if (e.passed) headline = `Its namespace is ${what} at the head ${head}`;
	else headline = `Its namespace is not ${what} at the head ${head}`;
	// a checks run that runs against the namespace, or names none, stands in for the last that ended
	const running =
		checks?.running && (!checks.namespace || !e.namespace || checks.namespace === e.namespace)
			? checks
			: null;
	return {
		namespace: e.namespace ?? '',
		head,
		passed: e.passed,
		checksOn: e.checks_on,
		headline,
		deploy: e.deploy ? deployRun(e.deploy, deploymentsHref) : null,
		checks: running ? checksRunning(running, e.head) : e.checks ? checksRun(e.checks) : null,
		noDeploy: 'No deploy of the namespace is recorded.',
		noChecks: e.checks_on
			? 'No checks run against it has ended since its deploy.'
			: 'The checks host action is off, so no checks run is needed.'
	};
}

/**
 * The body with its nth acceptance criterion ticked or unticked (S-0085). Only lines of the
 * "Acceptance criteria" section count, in order, as criteriaOf lists them; null when there is no
 * such criterion. Everything else in the body is left exactly as it was.
 */
export function toggleCriterion(body: string, index: number): string | null {
	const lines = body.split('\n');
	const start = lines.findIndex((l) => l.trim().toLowerCase() === '## acceptance criteria');
	if (start < 0 || index < 0) return null;
	let n = -1;
	for (let i = start + 1; i < lines.length && !/^##\s/.test(lines[i]); i++) {
		const m = /^(\s*[-*]\s+\[)( |x|X)(\]\s+.*\S\s*)$/.exec(lines[i]);
		if (!m) continue;
		if (++n === index) {
			lines[i] = m[1] + (m[2] === ' ' ? 'x' : ' ') + m[3];
			return lines.join('\n');
		}
	}
	return null;
}

/** What the review page knows of what holds Accept (S-0866), as it derives each part. */
export type AcceptState = {
	story: string;
	writable: boolean;
	inReview: boolean;
	/** An acceptance is running. */
	accepting: boolean;
	/** The acceptance is the story's approval for the validating lane, which tests it later (ADR-0399). */
	approving?: boolean;
	/** A Rebase and resolve, or a job a state's runs started, of the story is running. */
	jobRunning: boolean;
	accepted: boolean;
	/** The preview is read, and no newer one is being read. */
	previewed: boolean;
	/** The preview's blockers, less those the worktree's and forge's cards show. */
	blockers: string[];
	/** The pull request's blockers' messages, under pull-request acceptance (ADR-0169). */
	forge: string[];
	/** Uncommitted paths in the story's worktree (S-0140). */
	worktreeUncommitted: string[];
	/** Files a lint refusal names that are not saved since (S-0378). */
	unsaved: string[];
	/** The story's unticked criteria, each with its waiver, to name those flai's rule counts. */
	open: OpenCriterion[];
};

/**
 * What holds the review page's Accept, each in words, in the order the page shows them; none when
 * Accept is on. flai's rule on a story's criteria is named by each criterion neither ticked nor
 * waived (ADR-0406), and keeps flai's words when the page reads none.
 * An approval waits for no job of the story: the lane pulls it once its tests passed (ADR-0399).
 */
export function acceptHolds(s: AcceptState): string[] {
	const holds: string[] = [];
	if (!s.writable) holds.push('flai is not available to this dashboard');
	if (!s.inReview) holds.push(`${s.story} is not in review`);
	if (s.accepting) holds.push(`the ${s.approving ? 'approval' : 'acceptance'} is running`);
	if (s.jobRunning && !s.approving) holds.push(`a job of ${s.story} is running`);
	if (s.accepted) holds.push(`${s.story} is accepted`);
	if (!s.previewed)
		holds.push(`what ${s.approving ? 'approving' : 'accepting'} would do is not worked out yet`);
	const unsatisfied = s.open
		.filter((c) => !c.waiver)
		.map((c) => `criterion ${c.n} is unticked: ${c.text}`);
	// as flai's acceptRuleBlocker words the criteria-ticked rule
	const criteriaRule = `${s.story} has unchecked acceptance criteria`;
	for (const b of s.blockers) {
		if (b === criteriaRule && unsatisfied.length) holds.push(...unsatisfied);
		else holds.push(b);
	}
	holds.push(...s.forge);
	if (s.worktreeUncommitted.length)
		holds.push(`the worktree has uncommitted changes: ${s.worktreeUncommitted.join(', ')}`);
	if (s.unsaved.length)
		holds.push(`files the lint refusal names are not saved: ${s.unsaved.join(', ')}`);
	return holds;
}

/**
 * What the acceptance preview says of who may accept the story, as flai's preview.Acceptance has it.
 * An older flai sends neither agreement nor delegate_settings.
 */
export type WhoAccepts = {
	/** Files the branch changes on a path Claude Code protects (ADR-0106). */
	protected?: string[] | null;
	/** The project's workflow file, when the branch changes it (ADR-0301 §7). */
	workflow_file?: string;
	/** The keys under roles.delegate the branch changes in system-flow.yaml (ADR-0433 §7). */
	delegate_settings?: string[] | null;
	/** Who accepts the story and why, absent when the orchestrator may too as it stands. */
	operator_only?: string;
	/** The delegate's agreement to the protected files, present only while it stands (ADR-0433 §7). */
	agreement?: { state: string; by?: string; at?: string; thread?: string };
};

/** A box of the review page: a sentence, and the files or keys listed under it. */
export type ListedNote = { text: string; list: string[] };

/**
 * The review page's two boxes on who accepts the story: agreed, a note of the agreement that stands
 * over its protected files, and warning, flai's sentence over the rest, the workflow file, the
 * delegate's settings, and the protected files nobody agreed to. Each is null when there is none.
 */
export function whoAccepts(p: WhoAccepts): {
	agreed: ListedNote | null;
	warning: ListedNote | null;
} {
	const files = p.protected ?? [];
	const agreement = p.agreement?.state === 'stands' ? p.agreement : undefined;
	let agreed: ListedNote | null = null;
	if (agreement) {
		const { by, at, thread } = agreement;
		const who = !by || by === 'delegate' ? 'The delegate' : by;
		const given = [at && localTime(at), thread].filter(Boolean).map((x) => `, on ${x}`);
		agreed = {
			text: `${who} agreed to this story's change of paths Claude Code protects${given.join('')}`,
			list: files
		};
	}
	const warning = p.operator_only
		? {
				text: p.operator_only,
				list: [
					...(p.workflow_file ? [p.workflow_file] : []),
					...(p.delegate_settings ?? []),
					...(agreement ? [] : files)
				]
			}
		: null;
	return { agreed, warning };
}

/** What each code of the preview's resolves clears, in words (I-0438). */
const RESOLVE_CLEARS: Record<string, string> = {
	unverified: "its last verify did not pass at the branch's head",
	verify_behind_main: 'its verify does not cover main',
	verify_suites: 'a suite the move needs did not run'
};

/**
 * What a Rebase and resolve clears of what holds the story, each in words, from the codes of the
 * acceptance preview's resolves in their order; a code this page does not know is named as it is.
 */
export function resolveClears(codes: string[] | undefined): string[] {
	return (codes ?? []).map((c) => RESOLVE_CLEARS[c] ?? c);
}

/** What the review page knows of a story held by its kluster namespace alone (I-0438). */
export type KlusterWait = {
	story: string;
	/** What holds Accept, as acceptHolds gives it. */
	holds: string[];
	/** The preview's kluster blocker, while the kluster host action holds it (ADR-0254 §5a). */
	blocker?: { message: string } | null;
	/** The namespace's last deploy and checks run, as klusterView gives them; null when unread. */
	kluster: KlusterView | null;
};

/**
 * Why a story whose only hold on Accept is its kluster namespace waits, in a sentence: for its
 * namespace's deploy, and checks while the checks host action is on, at its head. Empty when
 * anything else holds Accept, when no kluster blocker does, or when a deploy or checks run at the
 * head failed, which the namespace's evidence shows.
 */
export function klusterWaiting(w: KlusterWait): string {
	if (!w.blocker || w.holds.length !== 1 || w.holds[0] !== w.blocker.message) return '';
	const k = w.kluster;
	// a run interrupted counts as failed, but flai serve tries it again, so the story still waits
	const failedAtHead = [k?.deploy, k?.checks].some(
		(r) => r?.atHead && r.tone === 'failed' && !r.interrupted
	);
	if (failedAtHead) return '';
	const checks = k?.checksOn ?? true;
	const ns = k?.namespace ? ` ${k.namespace}` : '';
	const at = k?.head ? `the head ${k.head}` : 'its head';
	const what = checks ? 'deployed and checked' : 'deployed';
	const once = checks ? 'its deploy and checks pass' : 'its deploy passes';
	return `${w.story} is not stuck: it waits for its namespace${ns} to be ${what} at ${at}. flai serve deploys and checks one story at a time, and Accept turns on here once ${once} there, with no reload.`;
}

/** The thread IDs a sentence names, such as one of the preview's blockers, in its order and once each. */
export function threadsNamed(text: string): string[] {
	return [...new Set(text.match(/\bTH-\d+\b/g) ?? [])];
}

/**
 * The open threads on the story or its tasks that a blocker names, in the blocker's order (S-1066),
 * which the review page draws Reply and Resolve for. A thread it names that is not among them, such
 * as one of flai's own on the lane, or one resolved since, draws nothing.
 */
export function blockingThreads<T extends { id: string }>(blocker: string, open: T[]): T[] {
	return threadsNamed(blocker).flatMap((id) => open.filter((t) => t.id === id));
}

/** The work item a repo-relative path names by its file's name, such as S-0041 or T-0042; empty for none. */
export function itemOfPath(path: string): string {
	return /^([A-Z]+-\d+)(?:-|\.md$)/.exec(path.split('/').pop() ?? '')?.[1] ?? '';
}

/**
 * What a burst of the project's changes asks the review page of a story to read again (S-1066):
 * all, for the manifest or a file the server could not tell apart (a socket that reconnected sends
 * the manifest); story, for the story's item, one of its tasks', or a thread known to be on one of
 * them; and threads, the IDs of the other threads that changed, whose file's path does not say
 * what they are on, so the page reads the threads on the story and its tasks to tell.
 */
export function changesFor(
	changes: Change[],
	story: string,
	tasks: string[],
	known: string[]
): { all: boolean; story: boolean; threads: string[] } {
	const out = { all: false, story: false, threads: [] as string[] };
	for (const c of changes) {
		if (c.kind === 'project' || c.kind === 'other') out.all = true;
		const of = itemOfPath(c.path);
		if (!of) continue;
		if (c.kind === 'item' && (of === story || tasks.includes(of))) out.story = true;
		if (c.kind !== 'thread') continue;
		if (known.includes(of)) out.story = true;
		else if (!out.threads.includes(of)) out.threads.push(of);
	}
	return out;
}

/** Who approved a story for the validating lane, and when (mergequeue.Enqueued, ADR-0394 choice 3). */
export type LaneApproval = {
	story: string;
	by: string;
	at: string;
	/** The head the orchestrator's verifier passed; absent for anyone else. */
	verified?: string;
	/** The orchestrator's evidence; absent for anyone else. */
	evidence?: string;
};
/**
 * An approved story in the lane's line (hostapi.LaneTurn, ADR-0394 choice 9): the merge queue's
 * entry for it, its approval, its place from 1, and whether the lane takes it at its turn; one
 * that is not eligible carries the queue's reasons and keeps its place.
 */
export type LaneTurn = QueueEntry & { approved: LaneApproval; place: number; eligible: boolean };
/**
 * A hold on the lane's pull (hostapi.LaneHold): flai queue hold's, with who and since when, or the
 * landing preflight's, with the main checkout's files and its thread; text is flai's sentence.
 */
export type LaneHold = {
	kind: 'hold' | 'preflight' | string;
	by?: string;
	since?: string;
	thread?: string;
	paths?: string[];
	text: string;
};
/**
 * A story's last send-back or return out of the lane, as flai serve journalled it (hostapi.LaneExit,
 * ADR-0397 §7): the job, the cause and step of a send-back, the states, the thread, whose approval
 * it withdrew, why a return's landing was refused, when, and the failed step's log as log.read
 * takes it.
 */
export type LaneExit = {
	story: string;
	kind: 'sent_back' | 'returned' | string;
	job: string;
	/** conflict, suite, or kluster, for a send-back. */
	cause?: string;
	/** rebase, suite:<name>, or kluster:<step>, for a send-back. */
	step?: string;
	from: string;
	to: string;
	thread?: string;
	withdrawn?: string;
	/** Who approved a story whose return kept its approval: a conflicted rebase the merger or its agent took (ADR-0401 §5). */
	kept?: string;
	reason?: string;
	at: string;
	log?: string;
	detail: string;
};
/**
 * The validating lane as board.get carries it (hostapi.LaneView, S-1013): its state, the state
 * approved stories wait in, its limit, the stories in it, the holds on its pull, the line, and the
 * send-backs and returns out of it of the stories still open. Absent where the workflow has none.
 */
export type LaneView = {
	state: string;
	approve: string;
	limit: number;
	stories: string[];
	held: boolean;
	holds: LaneHold[];
	line: LaneTurn[];
	sent_back: LaneExit[];
};

/** A send-back or return out of the lane as the review page says it. */
export type LaneExitView = {
	kind: string;
	/** What happened, from where to where, when, and, for a send-back, why and at which step. */
	headline: string;
	/** Whose approval it withdrew, or that it had none, in a sentence. */
	approval: string;
	/** Why a return's landing was refused, in flai's words; empty for a send-back. */
	reason: string;
	job: string;
	thread: string;
	/** The failed step's log as log.read takes it; empty when the journal names none. */
	log: string;
};

/**
 * Where a story stands with the validating lane, as the review page says it: line, approved and
 * waiting in the state before the lane; unapproved, waiting there without an approval; lane, in
 * the lane; out, sent back out of it to another state.
 */
export type LaneStanding = {
	lane: string;
	where: 'line' | 'unapproved' | 'lane' | 'out';
	/** Who approved it and when, or that it is not approved and how it is; empty in the lane or out of it. */
	approval: string;
	/** Its place in the line, such as 2nd in line for validating; empty when it is not in the line. */
	place: string;
	/** How full the lane is against its limit. */
	room: string;
	/** Why the lane passes over an approved story at its turn, the merge queue's reasons. */
	passedOver: QueueReason[];
	/** What holds the lane's pull, in flai's words, for a story waiting for it. */
	holds: LaneHold[];
	/** In the lane, the step its job is on, in a sentence; empty otherwise. */
	step: string;
	/** Its last send-back or return out of the lane, since it last entered it. */
	exit: LaneExitView | null;
};

/** 1st, 2nd, 3rd, 4th, 11th, 21st. */
export function ordinal(n: number): string {
	const teen = n % 100 >= 11 && n % 100 <= 13;
	const suffix = teen ? 'th' : ({ 1: 'st', 2: 'nd', 3: 'rd' } as Record<number, string>)[n % 10];
	return `${n}${suffix ?? 'th'}`;
}

/** A send-back's cause in words (ADR-0397 §7); one this page does not know is named as it is. */
const LANE_CAUSE: Record<string, string> = {
	conflict: 'its rebase onto main stopped on conflicts',
	suite: 'a suite failed',
	kluster: 'the cluster’s deploy or checks failed'
};

function laneExitView(e: LaneExit): LaneExitView {
	const when = localTime(e.at);
	const cause = e.cause ? (LANE_CAUSE[e.cause] ?? e.cause) : '';
	const headline =
		e.kind === 'returned'
			? e.kept
				? `Returned from ${e.from} to ${e.to} at ${when}: ${LANE_CAUSE.conflict}, which the merger or its agent settles while it waits there`
				: `Returned from ${e.from} to ${e.to} at ${when}: its landing was refused for its own reason`
			: `Sent back from ${e.from} to ${e.to} at ${when}: ${cause || 'a step failed'}${e.step ? `, at the step ${e.step}` : ''}`;
	return {
		kind: e.kind,
		headline,
		approval: e.kept
			? `The approval by ${e.kept} was kept.`
			: e.withdrawn
				? `The approval by ${e.withdrawn} was withdrawn.`
				: 'It had no approval to withdraw.',
		reason: e.reason ?? '',
		job: e.job,
		thread: e.thread ?? '',
		log: e.log ?? ''
	};
}

/** The step a running job of the lane is on, in a sentence; empty when none runs. */
function laneStep(lane: LaneView, job: ResolveJob | null | undefined): string {
	if (!job || job.kind !== 'state' || job.state !== lane.state || !job.running)
		return `No job of it is running in ${lane.state}.`;
	const on = (job.state_steps ?? []).find((s) => s.started && !s.ended);
	const step = on ? stateStepLabel(on) : job.step;
	return step ? `Its job ${job.id} is at ${step}.` : `Its job ${job.id} is running.`;
}

/**
 * Where story, in status, stands with lane (S-1013): approved, by whom and when, and its place in
 * the line, with why the lane passes it over at its turn, or not approved, and what holds the
 * lane's pull; in the lane, the step of its job, job being the story's last job as resolve.status
 * answers it; and its last send-back or return out of the lane with its cause, step, thread, and
 * log. Null with no lane, or for a story in neither state that has not left the lane.
 */
export function laneStanding(
	lane: LaneView | null | undefined,
	story: string,
	status: string,
	job?: ResolveJob | null
): LaneStanding | null {
	if (!lane) return null;
	const exit = lane.sent_back.find((e) => e.story === story);
	const waiting = status === lane.approve;
	const inLane = status === lane.state;
	if (!waiting && !inLane && !exit) return null;
	const base: LaneStanding = {
		lane: lane.state,
		where: 'out',
		approval: '',
		place: '',
		room: `The lane holds ${lane.stories.length} of its limit of ${lane.limit}.`,
		passedOver: [],
		holds: [],
		step: '',
		exit: exit ? laneExitView(exit) : null
	};
	if (inLane) return { ...base, where: 'lane', step: laneStep(lane, job) };
	if (!waiting) return base;
	const turn = lane.line.find((t) => t.story === story);
	if (!turn)
		return {
			...base,
			where: 'unapproved',
			approval: `Not approved for ${lane.state}: approving it puts it in line, and flai serve takes approved stories into ${lane.state} in the order they were approved.`,
			holds: lane.holds
		};
	return {
		...base,
		where: 'line',
		approval: `Approved by ${turn.approved.by} at ${localTime(turn.approved.at)}.`,
		place: `${ordinal(turn.place)} in line for ${lane.state}`,
		passedOver: turn.eligible ? [] : (turn.reasons ?? []),
		holds: lane.holds
	};
}
