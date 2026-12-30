import { describe, expect, it } from 'vitest';
import { idHref, idKind, splitIds } from './idlinks';

// S-1048: where an artifact ID leads, and text cut into plain runs and the IDs in it.
const ids = (text: string) => splitIds(text).flatMap((r) => (r.link ? [r.link.id] : []));
const joined = (text: string) => splitIds(text).reduce((all, r) => all + r.text, '');

describe('idHref', () => {
	it('leads each kind to its page', () => {
		for (const [id, href] of [
			['E-0045', '/items/E-0045'],
			['S-1048', '/items/S-1048'],
			['T-4456', '/items/T-4456'],
			['TH-1595', '/threads?thread=TH-1595'],
			['MS-0001', '/messages#MS-0001'],
			['ADR-0017', '/go/ADR-0017'],
			['I-0037', '/go/I-0037'],
			['D-0012', '/go/D-0012']
		]) {
			expect(idHref(id), id).toBe(href);
		}
	});

	it('gives undefined for what is not an ID', () => {
		for (const s of ['', 'S-', 'S-12', 'MS-DOS', 'XS-1234', 'S-1048 ', 'S-1048-title', 'story']) {
			expect(idHref(s), s).toBeUndefined();
			expect(idKind(s), s).toBeUndefined();
		}
	});

	it('names the kind of each ID', () => {
		const fixtures = ['E-001', 'S-001', 'T-001', 'TH-001', 'MS-001', 'ADR-001', 'I-001', 'D-001'];
		expect(fixtures.map(idKind)).toEqual([
			'epic',
			'story',
			'task',
			'thread',
			'conversation',
			'adr',
			'issue',
			'digest'
		]);
	});
});

describe('splitIds', () => {
	it('splits a text into its plain runs and the IDs in it, with their links', () => {
		expect(splitIds('S-1048 waits for TH-1595')).toEqual([
			{ text: 'S-1048', link: { id: 'S-1048', kind: 'story', href: '/items/S-1048' } },
			{ text: ' waits for ' },
			{
				text: 'TH-1595',
				link: { id: 'TH-1595', kind: 'thread', href: '/threads?thread=TH-1595' }
			}
		]);
	});

	it('links an ID followed by sentence punctuation, without the punctuation', () => {
		for (const text of [
			'see S-1048.',
			'see S-1048, then',
			'see S-1048: it',
			'(see S-1048)',
			"S-1048's goal",
			'S-1048—the module',
			'see S-1048; then',
			'"S-1048"',
			'`S-1048`'
		]) {
			expect(ids(text), text).toEqual(['S-1048']);
			expect(joined(text), text).toBe(text);
		}
		expect(splitIds('see S-1048.')).toEqual([
			{ text: 'see ' },
			{ text: 'S-1048', link: { id: 'S-1048', kind: 'story', href: '/items/S-1048' } },
			{ text: '.' }
		]);
	});

	it('leaves an ID in a log path as part of the path', () => {
		for (const text of [
			'its output is in .flai-cache/agents/S-1048/run.log on the host',
			'read ~/.flai/serve/agents/S-1048.log',
			'read /home/op/.flai/serve/agents/S-1048-run.log.'
		]) {
			expect(splitIds(text), text).toEqual([{ text }]);
		}
	});

	it('leaves an ID in a repository path or a URL as part of it', () => {
		for (const text of [
			'see wip/threads/TH-1595-plan.md',
			'edit wip/kanban/stories/S-1048-one-module.md:12 next',
			'read design/adrs/ADR-0017.md.',
			'open http://localhost:4242/items/S-1048 now',
			'the conversation /messages#MS-0001'
		]) {
			expect(splitIds(text), text).toEqual([{ text }]);
		}
	});

	it('links each ID of IDs joined by slashes alone, which are no path', () => {
		expect(ids('S-0514/T-2198 took it')).toEqual(['S-0514', 'T-2198']);
		expect(ids('(I-0205/S-0494).')).toEqual(['I-0205', 'S-0494']);
		expect(ids("S-0514/T-2198's change")).toEqual(['S-0514', 'T-2198']);
		expect(joined('a S-0514/T-2198 b')).toBe('a S-0514/T-2198 b');
		expect(ids('S-0514/notes.md')).toEqual([]);
	});

	it('leaves an ID in a file name as part of it', () => {
		for (const text of ['S-1048-one-module.md', 'D-0017.md', 'TH-1595-plan']) {
			expect(ids(text), text).toEqual([]);
		}
	});

	// flai cuts a stream line, a conversation's title, and a search snippet at a character count, and
	// marks the cut with …, so the ID beside it may be part of a longer one (S-1083)
	it('leaves an ID directly before or after …, which flai may have cut, as text', () => {
		for (const text of ['waits for S-108…', 'waits for S-1083…', '…S-1083 waits', '…S-1083…']) {
			expect(splitIds(text), text).toEqual([{ text }]);
		}
		expect(ids('…S-0123 asks S-0042 for S-105…')).toEqual(['S-0042']);
		expect(ids('S-0514/T-219…')).toEqual(['S-0514']);
		expect(ids('…S-0514/T-2198')).toEqual(['T-2198']);
		expect(joined('S-0514/T-219…')).toBe('S-0514/T-219…');
	});

	it('links an ID with a space, or other text, between it and … (S-1083)', () => {
		expect(ids('S-1083 … and … TH-1741')).toEqual(['S-1083', 'TH-1741']);
		expect(ids('S-1083, then…')).toEqual(['S-1083']);
		expect(ids('…then S-1083')).toEqual(['S-1083']);
	});

	// flai check's markdown lint cuts the line a finding quotes with ..., so the ID beside it may be
	// part of a longer one too (S-1084)
	it('leaves an ID directly before or after ..., which flai may have cut, as text', () => {
		for (const text of [
			'S-1084...',
			'S-108...',
			'...S-1084',
			'T-...S-1084',
			'[Context: "waits for S-108..."]',
			'...S-1084...'
		]) {
			expect(splitIds(text), text).toEqual([{ text }]);
		}
		expect(ids('...S-0123 asks S-0042 for S-105...')).toEqual(['S-0042']);
		expect(ids('S-0514/T-219...')).toEqual(['S-0514']);
	});

	it('links an ID with a space, or other text, between it and ..., or before a full stop (S-1084)', () => {
		for (const text of ['S-1084 ...', '... S-1084', 'S-1084.', 'S-1084, ...', '.S-1084']) {
			expect(ids(text), text).toEqual(['S-1084']);
			expect(joined(text), text).toBe(text);
		}
		expect(idKind('S-1084')).toBe('story');
		expect(idKind('S-1084...')).toBeUndefined();
	});

	it('links a three-digit fixture ID', () => {
		expect(ids('S-001 and T-001 and ADR-001')).toEqual(['S-001', 'T-001', 'ADR-001']);
	});

	it('links an ID at the start and at the end of a text', () => {
		expect(ids('E-0045 holds S-1048')).toEqual(['E-0045', 'S-1048']);
		expect(splitIds('S-1048')).toEqual([
			{ text: 'S-1048', link: { id: 'S-1048', kind: 'story', href: '/items/S-1048' } }
		]);
	});

	it('does not link look-alikes', () => {
		for (const text of ['MS-DOS', 'S- is a prefix', 'S-12', 'XS-1234', 'S-1234a', 'foo_S-1234']) {
			expect(ids(text), text).toEqual([]);
		}
	});

	it('does not find a shorter ID inside a longer one', () => {
		const kinds = splitIds('ADR-0017 and MS-0001 and TH-1595').map((r) => r.link?.kind);
		expect(kinds).toEqual(['adr', undefined, 'conversation', undefined, 'thread']);
		expect(ids('ADR-0017 MS-0001 TH-1595')).toEqual(['ADR-0017', 'MS-0001', 'TH-1595']);
	});

	it('gives a text with no IDs back as one plain run, and nothing for no text', () => {
		expect(splitIds('no IDs here, only S- and MS-DOS')).toEqual([
			{ text: 'no IDs here, only S- and MS-DOS' }
		]);
		expect(splitIds('')).toEqual([]);
	});

	// TH-1756: the old scan sliced and searched all the text before each ID, and took 3.7 s on
	// 148 KB holding 4,000 IDs; walking out to the whitespace takes a few milliseconds.
	it('splits a long text holding many IDs in time linear in its length', () => {
		const n = 4000;
		const line = Array.from(
			{ length: n },
			(_, i) =>
				`S-${String(i + 1000).padStart(4, '0')} waits on wip/threads/TH-${i + 1000}-a.md and`
		).join(' ');
		const glued = Array.from({ length: n }, (_, i) => `T-${i + 1000}`).join('/');
		const started = performance.now();
		const found = ids(line);
		const gluedIds = ids(glued);
		const took = performance.now() - started;
		expect(line.length).toBeGreaterThan(148_000);
		expect(found).toHaveLength(n);
		expect(found[n - 1]).toBe(`S-${n + 999}`);
		expect(gluedIds).toHaveLength(n);
		expect(joined(line)).toBe(line);
		expect(took).toBeLessThan(1000);
	});

	it('gives back the input when its runs are joined', () => {
		for (const text of [
			'S-1048 waits for TH-1595 (asked in MS-0001); see wip/threads/TH-1595-plan.md.',
			'  ADR-0017, I-0037 and D-0012\nE-0045\tT-4456  ',
			'.flai-cache/agents/S-1048/run.log names S-1048'
		]) {
			expect(joined(text), text).toBe(text);
		}
	});
});
