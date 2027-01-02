// The decision ledger (S-1141, ADR-0433 § 10) as the page, its cards, and the rail's count read it:
// what needs the operator, what the delegate decided for them, and what of that is done. flai works
// it out (ledger.get, flai/internal/ledger) and the field names are flai's. The readers here take
// whatever was answered: a list that is null is empty, a missing field has a value that draws, and
// what cannot be read at all is named among the problems and hides no other line.

/** Whether the delegate host action is on; unknown where flai cannot tell. */
export type DelegateState = 'on' | 'off' | 'unknown';

/** The three lists, in the order the page shows them. */
export const LEDGER_LISTS = ['needs_you', 'decided', 'done'] as const;
export type LedgerList = (typeof LEDGER_LISTS)[number];

/** What a list is called to the operator. */
export const LIST_TITLES: Record<LedgerList, string> = {
	needs_you: 'Needs you',
	decided: 'Decided for you',
	done: 'Done'
};

export type Ledger = Record<LedgerList, LedgerLine[]> & {
	/** When flai worked it out. */
	at: string;
	delegate: DelegateState;
	/** How many lines needs_you has. */
	needs_you_count: number;
	/** How many threads the delegate is still to take, which are in no list. */
	to_take: number;
	/** What could not be read, a sentence each. */
	problems: string[];
};

/** GET /api/ledger?count=1: what the rail shows, with no line. */
export type LedgerCount = Pick<Ledger, 'delegate' | 'needs_you_count' | 'to_take'>;

/** thread: awaits an answer. act: a decision left the operator an act. preference: one the delegate inferred. */
export type LineKind = 'thread' | 'act' | 'decision' | 'preference';

export type LedgerLine = {
	/** Names the line in every list: see lineKey. No two lines of a list share one. */
	key: string;
	kind: LineKind;
	/** The decision in one line, or a preference's rule; empty on a line that needs the operator. */
	verdict: string;
	classes: string[];
	/** What it is about, in words. */
	about: string;
	/** A time, or for a preference a day alone. */
	when: string;
	/** The thread's ID, for a preference the first it came from, and its title. */
	thread: string;
	title: string;
	/** The dashboard's page of the thread, opened on it; null for a line that names no thread. */
	href: string | null;
	anchor: { path: string; heading?: string; item?: string };
	/** The decision's time, which an overrule sends; absent on a line of no decision. */
	decision?: string;
	/** The item the thread is on; null for a document. */
	item: LedgerItem | null;
	marks: Mark[];
	/** Why it needs the operator and what is asked, under needs_you alone. */
	why: Why | null;
	question?: string;
	/** Whether the decision is the newest on its thread and stands. */
	overrulable: boolean;
	overrule: OperatorOverrule | null;
	preference: InferredPreference | null;
	card: Card | null;
};

/** How the item a thread is on stands; none for a document. */
export type Standing = 'none' | 'open' | 'done' | 'cancelled';

export type LedgerItem = {
	id: string;
	type?: string;
	title?: string;
	state?: string;
	standing: Standing;
	/** There is no such item any more. */
	gone: boolean;
};

/** What a decision lacks behind it, with flai's words for it. */
export type Mark = { kind: string; words: string };

export const WHY_KINDS = [
	'act',
	'credential',
	'class_off',
	'about_delegate',
	'undecided',
	'delegate_off',
	'delegate_unknown'
] as const;

/** Why a line needs the operator; words say it in full, also for a kind this dashboard does not know. */
export type Why = {
	kind: (typeof WHY_KINDS)[number] | 'other';
	words: string;
	/** Which credential is needed, where the delegate said. */
	credential?: string;
	/** The classes that are off. */
	classes: string[];
	/** What the operator is to carry out. */
	act?: string;
	/** The reason the delegate gave for leaving the thread. */
	said?: string;
};

/** The operator's overrule of a decision; preference is the number of the one given with it. */
export type OperatorOverrule = { at: string; by: string; answer: string; preference?: string };

/** A preference the delegate inferred; since is a day, empty where the record has none. */
export type InferredPreference = {
	id: string;
	rule: string;
	applies: string;
	since: string;
	threads: string[];
};

/** An entry of a thread; its text is markdown. */
export type Said = { at: string; author: string; text: string };

export type Source = { path: string; heading?: string };

export type Card = {
	question: Said | null;
	/** The one chosen first; none on a thread with no decision. */
	options: { text: string; chosen: boolean }[];
	/** The recommendation that awaits the operator, or that the decision confirmed or replaced. */
	recommendation: Said | null;
	verdict?: string;
	reason?: string;
	/** What the decision rests on; null for nothing. */
	source: Source | null;
	/** What the decision left to the operator, carried out or not. */
	act?: string;
	/** The overrule of the decision, or of the one a preference was inferred from. */
	overrule: OperatorOverrule | null;
	/** What the story did since the decision; null where the thread is about no story. */
	built: Built | null;
	/** What an overrule would do now; null where there is none to make. */
	effects: Effects | null;
	/** Why there are no effects for a decision, in flai's words. */
	not_overrulable?: string;
	/** What could not be read, a phrase each. */
	missing: string[];
};

export type Commit = { hash: string; at: string; subject: string };

/** The tasks done and the commits written since, each newest first. */
export type Built = {
	story: string;
	tasks: { id: string; title: string; done: string }[];
	commits: Commit[];
};

/** What an overrule does and what flai cannot undo: does and cannot_undo say all of it in sentences. */
export type Effects = {
	standing: Standing;
	item?: string;
	/** The epic or story the item is or belongs to, and its state. */
	work?: string;
	state?: string;
	does: string[];
	cannot_undo: string[];
};

/** POST /api/threads/:id/overrule's body; decision is the line's, so that flai refuses a newer one. */
export type OverruleRequest = {
	answer: string;
	decision: string;
	preference?: string;
	/** When the preference applies; flai refuses it without one. */
	applies?: string;
};

/** What an overrule did, as POST /api/threads/:id/overrule answers it. */
export type Overruled = {
	thread: string;
	title: string;
	did: Effects | null;
	/** The stated preference kept with it. */
	preference: { id: string; rule: string } | null;
	/** The draft story made for the change. */
	draft: { id: string; title: string; nature: string } | null;
	/** Says that the item was finished while the overrule was made. */
	changed?: string;
	/** An earlier call had written the overrule, and this one did the rest. */
	resumed: boolean;
	/** What flai serve does next, a sentence each. */
	next: string[];
	warnings: string[];
};

type Fields = Record<string, unknown>;

const fields = (v: unknown): Fields | null =>
	typeof v === 'object' && v !== null && !Array.isArray(v) ? (v as Fields) : null;
const text = (v: unknown): string => (typeof v === 'string' ? v : '');
/** A text that is there, else undefined. */
const given = (v: unknown): string | undefined => text(v) || undefined;
const count = (v: unknown): number => (typeof v === 'number' && v > 0 ? v : 0);
const texts = (v: unknown): string[] =>
	Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : [];
/** Each object of a list as read reads it. */
const each = <T>(v: unknown, read: (f: Fields) => T): T[] =>
	Array.isArray(v) ? v.flatMap((x) => one(x, read) ?? []) : [];
/** An object as read reads it, null for none. */
const one = <T>(v: unknown, read: (f: Fields) => T): T | null => {
	const f = fields(v);
	return f && read(f);
};
const among = <T extends string, U extends string>(known: readonly T[], v: unknown, other: U) =>
	known.find((k) => k === v) ?? other;

const STANDINGS = ['none', 'open', 'done', 'cancelled'] as const;
const LINE_KINDS = ['thread', 'act', 'decision', 'preference'] as const;

/** The ledger as flai or GET /api/ledger answers it. Reading what this returned gives the same. */
export function readLedger(answer: unknown): Ledger {
	const f = fields(answer);
	const problems = texts(f?.problems);
	if (!f) problems.push('The ledger could not be read: flai answered something else.');
	const list = (name: LedgerList): LedgerLine[] => {
		const raw = f?.[name] ?? [];
		if (!Array.isArray(raw)) {
			problems.push(`The list ${LIST_TITLES[name]} could not be read.`);
			return [];
		}
		const lost = raw.filter((x) => !fields(x)).length;
		if (lost)
			problems.push(
				`${lost} ${lost === 1 ? 'line' : 'lines'} of the list ${LIST_TITLES[name]} could not be read.`
			);
		return distinct(each(raw, (x) => readLine(x, name)));
	};
	const needs_you = list('needs_you');
	return {
		at: text(f?.at),
		delegate: among(['on', 'off'], f?.delegate, 'unknown'),
		needs_you_count: needs_you.length,
		to_take: count(f?.to_take),
		needs_you,
		decided: list('decided'),
		done: list('done'),
		problems
	};
}

/** What the rail shows of a ledger. */
export function countOf(l: Ledger): LedgerCount {
	return { delegate: l.delegate, needs_you_count: l.needs_you_count, to_take: l.to_take };
}

/** GET /api/ledger?count=1's answer. */
export function readCount(answer: unknown): LedgerCount {
	const f = fields(answer);
	return {
		delegate: among(['on', 'off'], f?.delegate, 'unknown'),
		needs_you_count: count(f?.needs_you_count),
		to_take: count(f?.to_take)
	};
}

/**
 * Names a line, the same in every list, so that what is open stays open when the line moves: a
 * preference's number, or the thread with the decision's time, or the thread alone where nobody
 * decided yet. An act that waits and the decision that left it are one decision, and share a key.
 */
export function lineKey(line: Pick<LedgerLine, 'thread' | 'decision' | 'preference'>): string {
	if (line.preference?.id) return line.preference.id;
	return line.decision ? `${line.thread}@${line.decision}` : line.thread;
}

/** Tells apart the lines of one list that lack what names them, which a keyed list must not repeat. */
function distinct(lines: LedgerLine[]): LedgerLine[] {
	const seen = new Map<string, number>();
	return lines.map((line) => {
		const n = (seen.get(line.key) ?? 0) + 1;
		seen.set(line.key, n);
		return n > 1 || !line.key ? { ...line, key: `${line.key}~${n}` } : line;
	});
}

/** Whether nothing stands behind the decision, no source or no preference, so the operator looks at it first. */
export function isUnbacked(line: Pick<LedgerLine, 'marks'>): boolean {
	return line.marks.length > 0;
}

/** How many of the lines have nothing behind them. */
export function unbackedCount(lines: Pick<LedgerLine, 'marks'>[]): number {
	return lines.filter(isUnbacked).length;
}

/**
 * Whether the line's decision can be overruled, and if not, why: there is no decision, the operator
 * overruled it already, or the delegate decided again since.
 */
export type Overruling =
	{ can: true } | { can: false; why: 'no-decision' | 'overruled' | 'replaced'; words: string };

export function overruling(
	line: Pick<LedgerLine, 'kind' | 'decision' | 'overrule' | 'overrulable'>
): Overruling {
	if (line.kind === 'preference' || !line.decision)
		return { can: false, why: 'no-decision', words: 'There is no decision here to overrule.' };
	if (line.overrule)
		return {
			can: false,
			why: 'overruled',
			words: `${line.overrule.by || 'The operator'} overruled this decision already.`
		};
	if (!line.overrulable)
		return {
			can: false,
			why: 'replaced',
			words:
				'The delegate decided again on this thread since, and only its newest decision can be overruled.'
		};
	return { can: true };
}

function readLine(f: Fields, list: LedgerList): LedgerLine {
	const decision = given(f.decision);
	const preference = one(f.preference, readPreference);
	const overrule = one(f.overrule, readOverrule);
	const why = one(f.why, readWhy);
	const anchor = fields(f.anchor);
	// a line whose kind is missing is told by what it has
	const guess = preference
		? 'preference'
		: !decision
			? 'thread'
			: list === 'needs_you'
				? 'act'
				: 'decision';
	const line = {
		kind: among(LINE_KINDS, f.kind, guess),
		verdict: text(f.verdict),
		classes: texts(f.classes),
		about: text(f.about) || text(f.title) || 'What it is about is not known',
		when: text(f.when),
		thread: text(f.thread),
		title: text(f.title),
		href: given(f.href) ?? null,
		anchor: {
			path: text(anchor?.path),
			heading: given(anchor?.heading),
			item: given(anchor?.item)
		},
		decision,
		item: one(f.item, readItem),
		marks: each(f.marks, (m) => ({
			kind: text(m.kind),
			words: text(m.words) || 'rests on nothing'
		})),
		why,
		question: given(f.question),
		// a line that does not say is offered: flai judges the overrule by the decision's time
		overrulable:
			typeof f.overrulable === 'boolean' ? f.overrulable : decision !== undefined && !overrule,
		overrule,
		preference,
		card: one(f.card, readCard)
	};
	return { key: lineKey(line), ...line };
}

const readItem = (f: Fields): LedgerItem => ({
	id: text(f.id),
	type: given(f.type),
	title: given(f.title),
	state: given(f.state),
	standing: among(STANDINGS, f.standing, 'none'),
	gone: f.gone === true
});

const readWhy = (f: Fields): Why => ({
	kind: among(WHY_KINDS, f.kind, 'other'),
	words: text(f.words) || 'it needs you, and flai did not say why',
	credential: given(f.credential),
	classes: texts(f.classes),
	act: given(f.act),
	said: given(f.said)
});

const readOverrule = (f: Fields): OperatorOverrule => ({
	at: text(f.at),
	by: text(f.by),
	answer: text(f.answer),
	preference: given(f.preference)
});

const readPreference = (f: Fields): InferredPreference => ({
	id: text(f.id),
	rule: text(f.rule),
	applies: text(f.applies),
	since: text(f.since),
	threads: texts(f.threads)
});

const readSaid = (f: Fields): Said => ({
	at: text(f.at),
	author: text(f.author),
	text: text(f.text)
});

function readCard(f: Fields): Card {
	const source = fields(f.source);
	return {
		question: one(f.question, readSaid),
		options: each(f.options, (o) => ({ text: text(o.text), chosen: o.chosen === true })),
		recommendation: one(f.recommendation, readSaid),
		verdict: given(f.verdict),
		reason: given(f.reason),
		source:
			source && text(source.path)
				? { path: text(source.path), heading: given(source.heading) }
				: null,
		act: given(f.act),
		overrule: one(f.overrule, readOverrule),
		built: one(f.built, (b) => ({
			story: text(b.story),
			tasks: each(b.tasks, (t) => ({ id: text(t.id), title: text(t.title), done: text(t.done) })),
			commits: each(b.commits, (c) => ({
				hash: text(c.hash),
				at: text(c.at),
				subject: text(c.subject)
			}))
		})),
		effects: one(f.effects, readEffects),
		not_overrulable: given(f.not_overrulable),
		missing: texts(f.missing)
	};
}

const readEffects = (f: Fields): Effects => ({
	standing: among(STANDINGS, f.standing, 'none'),
	item: given(f.item),
	work: given(f.work),
	state: given(f.state),
	does: texts(f.does),
	cannot_undo: texts(f.cannot_undo)
});

/** What POST /api/threads/:id/overrule answers. */
export function readOverruled(answer: unknown): Overruled {
	const f = fields(answer) ?? {};
	return {
		thread: text(f.thread),
		title: text(f.title),
		did: one(f.did, readEffects),
		preference: one(f.preference, (p) => ({ id: text(p.id), rule: text(p.rule) })),
		draft: one(f.draft, (d) => ({ id: text(d.id), title: text(d.title), nature: text(d.nature) })),
		changed: given(f.changed),
		resumed: f.resumed === true,
		next: texts(f.next),
		warnings: texts(f.warnings)
	};
}
