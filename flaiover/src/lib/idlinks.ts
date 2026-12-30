// Where an artifact ID leads in the dashboard (S-1048): an epic, story, or task to its item page,
// a thread to the threads page, a conversation to the messages page, and an ADR, an issue, or a
// digest entry to the /go resolver; and text cut into plain runs and the IDs in it, for a renderer
// to draw each ID as a link.
import { resolve } from '$app/paths';

/** What an artifact ID names, from its prefix. */
export type IdKind =
	'epic' | 'story' | 'task' | 'thread' | 'conversation' | 'adr' | 'issue' | 'digest';

/** An ID in text, what it names, and where it leads. */
export type IdLink = { id: string; kind: IdKind; href: string };

/** A run of plain text, or the text of an ID and its link. */
export type IdRun = { text: string; link?: IdLink };

const KINDS: Record<string, IdKind> = {
	E: 'epic',
	S: 'story',
	T: 'task',
	TH: 'thread',
	MS: 'conversation',
	ADR: 'adr',
	I: 'issue',
	D: 'digest'
};

// A prefix and three or more digits (test fixtures keep three, ADR-0017), not part of a longer
// word or ID on either side, so ADR-0017 holds no D-0017 and MS-0001 no S-0001. An ID followed by
// a hyphen and a letter or digit, or a full stop and a word character, is a file's name, as in
// S-1048-one-module.md or D-0017.md, not an ID. One directly beside … may be part of a longer one
// that flai cut at a character count, as S-108… and …S-0123 are of S-1083 and MS-0123, and would
// link another item, so it is no ID either (S-1083). Nor is one directly beside ..., with which
// flai's markdown lint cuts the line a finding quotes (S-1084); a single full stop only ends a
// sentence.
const ID = /(?<![\w…-]|\.{3})(ADR|TH|MS|E|S|T|I|D)-\d{3,}(?!\w|…|\.{3}|-[a-zA-Z\d]|\.\w)/g;
const WHOLE = new RegExp(`^(?:${ID.source})$`);
const SPACE = /\s/;

/** The kind of artifact a string names, or undefined when it is not an artifact ID. */
export function idKind(id: string): IdKind | undefined {
	const m = WHOLE.exec(id);
	return m ? KINDS[m[1]] : undefined;
}

/** Where an artifact ID leads in the dashboard, or undefined when the string is not one. */
export function idHref(id: string): string | undefined {
	const kind = idKind(id);
	return kind && hrefOf(kind, id);
}

function hrefOf(kind: IdKind, id: string): string {
	switch (kind) {
		case 'epic':
		case 'story':
		case 'task':
			return resolve('/items/[id]', { id });
		case 'thread':
			return `${resolve('/threads')}?thread=${encodeURIComponent(id)}`;
		case 'conversation':
			return `${resolve('/messages')}#${id}`;
		case 'adr':
		case 'issue':
		case 'digest':
			return resolve('/go/[id]', { id });
	}
}

// The bounds of the whitespace-delimited token around start to end, found by walking out to the
// whitespace on each side, so that a scan of long text costs its length, not its square (TH-1756).
function tokenAround(text: string, start: number, end: number): { from: number; to: number } {
	let from = start;
	while (from > 0 && !SPACE.test(text[from - 1])) from--;
	let to = end;
	while (to < text.length && !SPACE.test(text[to])) to++;
	return { from, to };
}

// Whether a whitespace-delimited token is a path: it holds a slash, as a repository path, a log
// path, or a URL does, whose IDs stay part of it. IDs joined by slashes alone, as in
// S-0514/T-2198, are a list of IDs, not a path.
function isPath(token: string): boolean {
	if (!token.includes('/')) return false;
	const bare = token
		.replace(/^[^\w]+/, '')
		.replace(/'s\W*$/, '')
		.replace(/[^\w]+$/, '');
	return !bare.split('/').every((part) => WHOLE.test(part));
}

/**
 * Split text into plain runs and the artifact IDs in it, each with its link; an ID inside a path,
 * a URL, or a file's name, or directly beside the … or ... of a cut text, stays text. The runs'
 * texts joined give back the text.
 */
export function splitIds(text: string): IdRun[] {
	const out: IdRun[] = [];
	let at = 0;
	// The token the last ID was in, judged once for every ID it holds.
	let token = { from: 0, to: 0, path: false };
	for (const m of text.matchAll(ID)) {
		const [id, prefix] = m;
		const end = m.index + id.length;
		if (m.index >= token.to) {
			const { from, to } = tokenAround(text, m.index, end);
			token = { from, to, path: isPath(text.slice(from, to)) };
		}
		if (token.path) continue;
		if (m.index > at) out.push({ text: text.slice(at, m.index) });
		const kind = KINDS[prefix];
		out.push({ text: id, link: { id, kind, href: hrefOf(kind, id) } });
		at = end;
	}
	if (at < text.length) out.push({ text: text.slice(at) });
	return out;
}
