// S-1047, ADR-0402, ADR-0385: no page of the dashboard shows the operator a flai, git, or sudo
// command to type unless the step stays in a shell and the operators guide's shell list,
// "What you still do in a shell" in docs/operators/index.md, has a row for it. A step the host API
// can take is a button, built through src/lib/actions.ts and drawn by Actions.svelte, and its words
// name no command (ADR-0402 § 3).
//
// What counts as a command shown. The dashboard shows a command as code, so the scan looks for one
// where code is drawn, and leaves prose alone: "flai serve starts the planner" names the daemon,
// "git history" names no command. A command is "flai", "git", or "sudo", a subcommand in lower
// case, and the words after it up to the first that is not command-shaped (a stop word such as
// "in" or "the", or one with punctuation) or a trailing comma or full stop. It is found:
// 1. as the text of a <code> or <pre> element in markup;
// 2. as the whole of a string literal, in quotes or backticks, every word command-shaped: what a
//    page puts in a <code> by name, such as a constant, or what markdown shows as a code span;
// 3. as a code span, \`…\`, written in a template literal that markdown renders;
// 4. in prose after "run", "with", or "type", and after "or", "and", or "then" that follows such a
//    command: a message such as "run flai dashboard, or flai serve start".
// Comments are left out. A command put together at run time, such as `${cmd} --image <x>`, is not
// seen: it is caught where its first part is written, as harnessCommand is.
//
// What settles it, as flai's own guard settles it (flai/internal/serve/operator_text_test.go). A
// row of the shell list names its step's commands in backticks in its first column. A command's
// path is flai and the subcommands it names, as the headings of docs/users/flai-reference.md list
// flai's command tree, or git or sudo and the word after it; a word after flai that is none of
// flai's commands makes no command. A row settles a command shown when both name the same path
// and each further word of the row's span follows in the command shown, in order, a <placeholder>
// standing for any word; the command shown may give more flags and arguments. So
// `flai serve enable settings` settles "flai serve enable settings --all-projects" but not
// "flai serve enable checks" or "flai serve enable ${action}", and a row's `flai serve` settles
// "flai serve" alone, not "flai serve start". A span that is a flag alone, such as
// `--without-kluster`, settles any command that gives it. A command the guide drops, as a story
// that gives the step a button removes its row, then fails here until the code drops it too.
//
// The files below are left out of the scan or allowed a command, each for the reason given. A
// command an allowed file no longer shows fails, so that the list stays true.

import { describe, expect, it } from 'vitest';
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative, resolve } from 'node:path';

/** Where the shell list is, from flaiover/, and its heading; and flai's command reference. */
const GUIDE = resolve('..', 'docs', 'operators', 'index.md');
const REFERENCE = resolve('..', 'docs', 'users', 'flai-reference.md');
const SHELL_LIST = 'What you still do in a shell';

/** Files that are not the dashboard's: tests and what only tests import. */
const TEST_SUPPORT = /\.test\.ts$|\.fixture\.ts$|^src\/lib\/server\/testing\.ts$/;

/** Commands a file shows that are not for the operator to type, each with why. */
const ALLOWED: Record<string, { commands: string[]; reason: string }> = {
	'src/lib/components/design/ProposeChange.svelte': {
		commands: ['flai design css --write', 'flai check'],
		reason: "a proposed story's criterion, the story's agent's own step (ADR-0402 § 3)"
	},
	'src/lib/components/ImportPrompt.svelte': {
		commands: ['flai check --strict'],
		reason: 'says what the import runs in the new project, not a step for the operator'
	},
	'src/lib/viz/explain.ts': {
		commands: ['flai stats --json', 'flai forecast', 'flai order --by cod', 'flai order --by wsjf'],
		reason: "a chart's explanation, naming where its figures come from, not a step to take"
	},
	'src/routes/license/+page.svelte': {
		commands: ['flai license'],
		reason: 'says the license shown is what flai license prints, not a step to take'
	},
	'src/routes/mcp/+server.ts': {
		commands: ['flai mcp', 'flai mcp start', 'flai mcp status'],
		reason: 'answers an MCP client that still asks the dashboard, not a page'
	}
};

/** A remedy for each command the scan finds unsettled. */
const REMEDY =
	'Give the step a button through src/lib/actions.ts and Actions.svelte (ADR-0402), or add a row ' +
	`for it under "${SHELL_LIST}" in docs/operators/index.md, with the reason it stays in a shell ` +
	'or the issue that records it as a gap (ADR-0385).';

const COMMAND = /^(?:flai|git|sudo)$/;
const SUBCOMMAND = /^[a-z][a-z0-9-]*$/;
/** A word a command is made of: letters, digits, paths, flags, key=value, and placeholders. */
const WORD = /^(?:[\w./:@=+~"-]|<[^<>\s]*>|\$?\{[^{}]*\})+$/;
/** Words of prose that end a command. */
const STOP = new Set([
	...'a an the is are was were be been not no this that these those it its'.split(' '),
	...'to of on in at for and or then with as by from has have had when while if so but'.split(' '),
	...'which who there here again'.split(' ')
]);

type Shown = { line: number; command: string };
/** flai's command tree, each command by its subcommands' names. */
type Tree = Map<string, Tree>;
/** A step the shell list names: its command's path and the further words its span gives. */
type Step = { command: string[]; rest: string[] };
type ShellList = { tree: Tree; steps: Step[] };

/** The words of a command at the start of text, whether they are all of it, and where they end. */
function commandWords(text: string): { words: string[]; whole: boolean; end: number } {
	const tokens = [...text.matchAll(/(?:[^\s{}]|\$?\{[^{}]*\})+/g)];
	const words: string[] = [];
	let end = 0;
	for (const [i, m] of tokens.entries()) {
		const stop = /[.,;:!?)]+$/.exec(m[0]);
		const word = stop ? m[0].slice(0, stop.index) : m[0];
		if (!WORD.test(word) || STOP.has(word)) return { words, whole: false, end };
		words.push(word);
		end = m.index + word.length;
		if (stop) return { words, whole: false, end };
		if (i === tokens.length - 1) return { words, whole: true, end };
	}
	return { words, whole: false, end };
}

/** Whether words make a command: flai, git, or sudo, and a subcommand. */
function isCommand(words: string[]): boolean {
	return words.length >= 2 && COMMAND.test(words[0]) && SUBCOMMAND.test(words[1]);
}

/** The source with its comments blanked, line breaks kept so that lines still count. */
function uncommented(source: string): string {
	const blank = (m: string) => m.replace(/[^\n]/g, ' ');
	return source
		.replace(/<!--[\s\S]*?-->/g, blank)
		.replace(/(^|\s)\/\*[\s\S]*?\*\//g, (m, lead: string) => lead + blank(m.slice(lead.length)))
		.replace(/(^|[ \t])\/\/[^\n]*/gm, (m, lead: string) => lead + blank(m.slice(lead.length)));
}

/** The commands a source shows for the operator to type, by line. */
function commandsShown(source: string): Shown[] {
	const text = uncommented(source);
	const found = new Map<number, string>();
	const lineOf = (at: number) => text.slice(0, at).split('\n').length;
	const add = (at: number, words: string[]) => {
		if (isCommand(words) && !found.has(at)) found.set(at, words.join(' '));
	};
	const CMD = '(?:flai|git|sudo) ';
	// 1. The text of a <code> or <pre> element.
	for (const m of text.matchAll(new RegExp(`(<(?:code|pre)\\b[^>]*>\\s*)(${CMD}[^<]*)`, 'g')))
		add(m.index + m[1].length, commandWords(m[2]).words);
	// 2. The whole of a string literal.
	for (const m of text.matchAll(new RegExp(`(?<![\\w\\\\])(['"\`])(${CMD}[^'"\`\\n]*)\\1`, 'g'))) {
		const { words, whole } = commandWords(m[2]);
		if (whole) add(m.index + 1, words);
	}
	// 3. A code span written in a template literal.
	for (const m of text.matchAll(new RegExp(`\\\\\`(${CMD}[^\`\\\\\\n]*)\\\\\``, 'g')))
		add(m.index + 2, commandWords(m[1]).words);
	// 4. Prose after run, with, or type, and the commands the sentence chains with or, and, or then.
	const CHAIN = new RegExp(`^[^.\\n]*?[,;]?\\s+(?:or|and|and then|then)\\s+(?=${CMD})`);
	for (const m of text.matchAll(new RegExp(`\\b(?:run|with|type):?\\s+(?=${CMD})`, 'gi'))) {
		let at = m.index + m[0].length;
		for (;;) {
			const rest = /^[^\n'"`<]*/.exec(text.slice(at))?.[0] ?? '';
			const { words, end } = commandWords(rest);
			if (!isCommand(words)) break;
			add(at, words);
			const chain = CHAIN.exec(rest.slice(end));
			if (!chain) break;
			at += end + chain[0].length;
		}
	}
	return [...found.entries()]
		.sort(([a], [b]) => a - b)
		.map(([at, command]) => ({ line: lineOf(at), command }));
}

/** flai's command tree from the headings of its command reference, one heading a command. */
function commandTree(reference: string): Tree {
	const root: Tree = new Map();
	for (const m of reference.matchAll(/^#+ flai((?: [a-z][a-z0-9-]*)*)$/gm)) {
		let n = root;
		for (const w of m[1].split(' ').filter(Boolean)) {
			const next = n.get(w) ?? new Map<string, Tree>();
			n.set(w, next);
			n = next;
		}
	}
	return root;
}

/** How many of the words name the command's path; 0 when they name no command. */
function pathLength(words: string[], tree: Tree): number {
	if (!isCommand(words)) return 0;
	if (words[0] !== 'flai') return 2;
	let n = tree;
	let i = 1;
	for (; i < words.length; i++) {
		const next = n.get(words[i]);
		if (!next) break;
		n = next;
	}
	return i > 1 ? i : 0;
}

/** The steps the shell list's rows name, from the guide's markdown. */
function shellSteps(guide: string, tree: Tree): Step[] {
	const start = guide.search(new RegExp(`^## ${SHELL_LIST}$`, 'm'));
	if (start < 0) throw new Error(`docs/operators/index.md has no "## ${SHELL_LIST}" section`);
	const end = guide.indexOf('\n## ', start + 1);
	const rows = guide
		.slice(start, end < 0 ? undefined : end)
		.split('\n')
		.filter((l) => l.startsWith('|') && !/^\|\s*(Step\s*\||-)/.test(l));
	return rows.flatMap((row) =>
		[...row.split('|')[1].matchAll(/`([^`]+)`/g)].flatMap((m) => {
			const words = m[1].trim().split(/\s+/);
			if (words[0].startsWith('--')) return [{ command: [], rest: words }];
			const n = pathLength(words, tree);
			return n ? [{ command: words.slice(0, n), rest: words.slice(n) }] : [];
		})
	);
}

/** Whether a step settles a command shown, as the comment at the top says. */
function settles(step: Step, shown: string[], tree: Tree): boolean {
	const n = step.command.length ? pathLength(shown, tree) : 0;
	if (step.command.join(' ') !== shown.slice(0, n).join(' ')) return false;
	let k = n;
	return step.rest.every((r) => {
		while (k < shown.length && shown[k] !== r && !/^<.*>$/.test(r)) k++;
		return k++ < shown.length;
	});
}

/** What fails for one source: each command it shows that no row settles, as a message. */
function unsettled(path: string, source: string, { tree, steps }: ShellList): string[] {
	const allowed = ALLOWED[path]?.commands ?? [];
	return commandsShown(source)
		.filter(({ command }) => !allowed.includes(command))
		.map(({ line, command }) => ({ line, command, words: command.split(' ') }))
		.filter(({ words }) => pathLength(words, tree) > 0)
		.filter(({ words }) => !steps.some((step) => settles(step, words, tree)))
		.map(
			({ line, command }) =>
				`${path}:${line}: "${command}" is shown for the operator to type with no action and ` +
				`no row in the operators guide's shell list. ${REMEDY}`
		);
}

function sources(dir: string, out: string[] = []): string[] {
	for (const name of readdirSync(dir)) {
		const path = join(dir, name);
		if (statSync(path).isDirectory()) sources(path, out);
		else if (/\.(ts|svelte)$/.test(name)) out.push(relative('.', path).split('\\').join('/'));
	}
	return out.filter((p) => !TEST_SUPPORT.test(p));
}

describe('no page shows a command to type without an action or a shell-list row', () => {
	const tree = commandTree(readFileSync(REFERENCE, 'utf8'));
	const shell: ShellList = { tree, steps: shellSteps(readFileSync(GUIDE, 'utf8'), tree) };

	it("reads flai's command tree and the steps of the shell list", () => {
		expect(tree.size).toBeGreaterThan(20);
		expect(tree.get('serve')?.has('enable')).toBe(true);
		expect(shell.steps.length).toBeGreaterThan(20);
		expect(shell.steps).toContainEqual({
			command: ['flai', 'serve', 'enable'],
			rest: ['settings']
		});
		expect(shell.steps).toContainEqual({ command: ['flai', 'dashboard', 'token'], rest: [] });
	});

	it('finds every command shown in flaiover/src settled', () => {
		const files = sources('src');
		expect(files.length).toBeGreaterThan(100);
		const offences = files.flatMap((p) => unsettled(p, readFileSync(p, 'utf8'), shell));
		expect(offences, offences.join('\n')).toEqual([]);
	});

	it('allows only commands a file still shows', () => {
		const stale = Object.entries(ALLOWED).flatMap(([path, { commands }]) => {
			if (!existsSync(path)) return [`${path}: no longer exists; drop it from ALLOWED`];
			const shown = new Set(commandsShown(readFileSync(path, 'utf8')).map((s) => s.command));
			return commands
				.filter((c) => !shown.has(c))
				.map((c) => `${path}: no longer shows "${c}"; drop it from ALLOWED`);
		});
		expect(stale, stale.join('\n')).toEqual([]);
	});
});

describe('the scan', () => {
	const reference = [
		'# flai command reference',
		'## flai',
		'### flai accept',
		'### flai dashboard',
		'#### flai dashboard token',
		'### flai serve',
		'#### flai serve agent',
		'##### flai serve agent harness',
		'#### flai serve enable',
		'#### flai serve start',
		'### flai stats'
	].join('\n');
	const guide = [
		'# Operators',
		`## ${SHELL_LIST}`,
		'',
		'| Step | Why it stays |',
		'|------|--------------|',
		'| Read the login link, with `flai dashboard token` | A login |',
		'| Turn `settings` on, with `flai serve enable settings` | Consent |',
		'| Grant a folder, with `flai serve agent harness <name> --outside <folder>` | Consent |',
		'| Start `flai serve` again | No connection |',
		'| Remove a branch, with `git push origin --delete` | Gap |',
		'| Accept without its checks, with `--without-kluster` | Consent |',
		'',
		'## Running the dashboard',
		'| Step | Why |',
		'| Not a row, with `flai stats` | elsewhere |'
	].join('\n');
	const tree = commandTree(reference);
	const shell: ShellList = { tree, steps: shellSteps(guide, tree) };

	it('fails on a command with no action and no row, naming where, what, and the remedies', () => {
		const page = [
			'<script lang="ts">',
			"\tconst note = 'shown below';",
			'</script>',
			'',
			'<p>Turn it on with <code>flai serve enable checks</code> on the host.</p>'
		].join('\n');
		const offences = unsettled('src/routes/fixture/+page.svelte', page, shell);
		expect(offences).toHaveLength(1);
		expect(offences[0]).toContain('src/routes/fixture/+page.svelte:5:');
		expect(offences[0]).toContain('"flai serve enable checks"');
		expect(offences[0]).toContain('src/lib/actions.ts and Actions.svelte (ADR-0402)');
		expect(offences[0]).toContain(`"${SHELL_LIST}" in docs/operators/index.md`);
		expect(offences[0]).toContain('(ADR-0385)');
	});

	it('passes a command a shell-list row names', () => {
		const page = '<p>Open the link <code>flai dashboard token</code> prints.</p>';
		expect(unsettled('src/routes/fixture/+page.svelte', page, shell)).toEqual([]);
	});

	it('passes a step drawn as a button, which names no command', () => {
		const page = [
			'<script lang="ts">',
			"\timport Actions from '$lib/components/Actions.svelte';",
			"\timport type { Action } from '$lib/actions';",
			'\tlet { actions }: { actions: Action[] } = $props();',
			'</script>',
			'',
			'<p>The checks host action is off.</p>',
			'<Actions {actions} />'
		].join('\n');
		expect(unsettled('src/routes/fixture/+page.svelte', page, shell)).toEqual([]);
	});

	it('finds a command in each place code is shown, and in prose after run or with', () => {
		const source = [
			"const ENABLE = 'flai serve enable push';",
			'const SET = `flai manifest set ${KEY}=<n>`;',
			"const how = 'run flai stats in the project, or flai board';",
			'const md = `See \\`git diff\\` for the rest.`;',
			'// run flai hidden, a comment',
			"const prose = 'flai serve starts the planner when you ask';",
			'const version = `flai ${v} runs on the host`;'
		].join('\n');
		expect(commandsShown(source)).toEqual([
			{ line: 1, command: 'flai serve enable push' },
			{ line: 2, command: 'flai manifest set ${KEY}=<n>' },
			{ line: 3, command: 'flai stats' },
			{ line: 3, command: 'flai board' },
			{ line: 4, command: 'git diff' }
		]);
	});

	it('reads only the first column of the shell list', () => {
		expect(shell.steps).toHaveLength(6);
		expect(shell.steps).toContainEqual({ command: ['flai', 'serve'], rest: [] });
		expect(shell.steps).toContainEqual({ command: [], rest: ['--without-kluster'] });
	});

	it('settles a command whose row names the same path and the words after it in order', () => {
		const ok = (shown: string) => shell.steps.some((s) => settles(s, shown.split(' '), tree));
		expect(ok('flai serve agent harness x --outside /srv')).toBe(true);
		expect(ok('flai serve agent harness ${shellName(name)}')).toBe(false);
		expect(ok('flai serve agent harness x --image y')).toBe(false);
		expect(ok('flai serve enable settings --all-projects')).toBe(true);
		expect(ok('flai serve enable ${action}')).toBe(false);
		expect(ok('flai serve')).toBe(true);
		expect(ok('flai serve start')).toBe(false);
		expect(ok('git push origin --delete story/S-0001')).toBe(true);
		expect(ok('git push')).toBe(false);
		expect(ok('flai accept S-0001 --without-kluster')).toBe(true);
	});

	it('leaves out a word after flai that is none of its commands', () => {
		const page = '<p>Then <code>flai doctor</code> says.</p>';
		expect(unsettled('src/routes/fixture/+page.svelte', page, shell)).toEqual([]);
	});
});
