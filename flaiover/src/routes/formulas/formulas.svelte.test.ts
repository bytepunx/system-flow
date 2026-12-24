// S-0984, I-0494: the Formulas page lists the formulas GET /api/formulas gives, each with its
// title, description, steps, and a field per input with its description, its default as the
// placeholder, and required ones marked, and the formula files that do not load with why; Run
// posts /api/formulas with the inputs typed, the epic, and Make it ready, and links the story and
// tasks it made; a formula with a finding shows it and cannot be run; flai's refusal shows word for
// word; a 501 draws UpgradeNotice with what this flai cannot do yet and Upgrade flai (S-1038).
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';

vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\w+)\]/, (_, k) => params[k] ?? '')
}));
const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

import FormulasPage from './+page.svelte';

const answer = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});
const settle = async () => {
	for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};

const releaseCheck = {
	name: 'release-check',
	title: 'Release check',
	description: 'Check a release before it is published.',
	nature: 'improvement',
	path: 'design/workflows/formulas/release-check.md',
	inputs: [
		{ name: 'version', description: 'The version to check.', required: true },
		{ name: 'channel', description: 'Where it goes.', default: 'stable', required: false }
	],
	steps: [
		{ id: 'smoke', title: 'Run the smoke tier', kind: 'flai' },
		{ id: 'notes', title: 'Write the release notes', kind: 'role' }
	],
	findings: []
};
const broken = {
	...releaseCheck,
	name: 'broken-step',
	title: 'Broken step',
	path: 'design/workflows/formulas/broken-step.md',
	findings: [
		{
			path: 'design/workflows/formulas/broken-step.md',
			line: 9,
			code: 'formula.role',
			message: 'step notes names role nobody, which no role file defines'
		}
	]
};
const listing = {
	formulas: [releaseCheck, broken],
	unloaded: [
		{
			path: 'design/workflows/formulas/nope.md',
			line: 1,
			code: 'formula.parse',
			message: 'no front matter'
		}
	]
};
const made = {
	story: 'S-0990',
	path: 'wip/kanban/stories/S-0990-release-check.md',
	status: 'ready',
	tasks: [
		{ id: 'T-5000', step: 'smoke' },
		{ id: 'T-5001', step: 'notes' }
	],
	formula: 'release-check',
	inputs: { version: '1.2.0', channel: 'stable' },
	commit: 'abc1234def'
};

const q = (id: string, within: ParentNode = document) =>
	within.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const qa = (id: string, within: ParentNode = document) => [
	...within.querySelectorAll<HTMLElement>(`[data-testid="${id}"]`)
];
/** The text of the element, its runs of white space as one space. */
const text = (el: Element | null) => (el?.textContent ?? '').replace(/\s+/g, ' ').trim();
/** The element that describes the field, by its aria-describedby. */
const hint = (el: Element) => document.getElementById(el.getAttribute('aria-describedby')!);
const formula = (name: string) => document.querySelector<HTMLElement>(`[data-formula="${name}"]`)!;
const field = (name: string, input: string) =>
	formula(name).querySelector<HTMLInputElement>(`[data-input="${input}"]`)!;
const type = (el: HTMLInputElement, value: string) => {
	el.value = value;
	el.dispatchEvent(new Event('input', { bubbles: true }));
};
const posts = () =>
	api.mock.calls.filter(([, init]) => (init as RequestInit | undefined)?.method === 'POST');
const bodyOf = (call: unknown[]) => JSON.parse(String((call[1] as RequestInit).body));

describe('Formulas page (S-0984)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let read: ReturnType<typeof answer>;
	let ran: ReturnType<typeof answer>;

	const show = async () => {
		c = mount(FormulasPage, { target: document.body });
		await settle();
	};
	const runIt = async (name: string) => {
		(q('formula-form', formula(name)) as HTMLFormElement).requestSubmit();
		await settle();
	};

	beforeEach(() => {
		read = answer(listing);
		ran = answer(made);
		api.mockReset();
		api.mockImplementation(async (path: string, init?: RequestInit) => {
			if (path === '/api/host') return answer({ host_enabled: true });
			if (path !== '/api/formulas') throw new Error(`unexpected ${path}`);
			return init?.method === 'POST' ? ran : read;
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		document.body.innerHTML = '';
	});

	it('lists each formula with its description, steps, and a field per input', async () => {
		await show();
		expect(document.querySelector('h1')!.textContent).toBe('Formulas');
		const f = formula('release-check');
		expect(f.querySelector('h2')!.textContent).toBe('Release check');
		expect(text(q('formula-description', f))).toBe('Check a release before it is published.');
		expect(qa('formula-step', f).map(text)).toEqual([
			'Run the smoke tier smoke flai',
			'Write the release notes notes role'
		]);
		const version = field('release-check', 'version');
		const channel = field('release-check', 'channel');
		expect(version.required).toBe(true);
		expect(version.placeholder).toBe('');
		expect(version.value).toBe('');
		expect(channel.required).toBe(false);
		expect(channel.placeholder).toBe('stable');
		expect(text(hint(version))).toBe('The version to check.');
		expect(text(hint(channel))).toBe('Where it goes. Left empty, it is stable.');
		expect(text(document.querySelector(`label[for="${version.id}"]`))).toBe('version required');
		expect(text(document.querySelector(`label[for="${channel.id}"]`))).toBe('channel');
		const ready = q('formula-ready', f) as HTMLInputElement;
		expect(ready.checked).toBe(false);
		expect(text(ready.closest('label'))).toBe('Make it ready');
		expect(text(hint(ready))).toContain("flai serve then starts its story's agent");
		expect((q('formula-run', f) as HTMLButtonElement).disabled).toBe(false);
	});

	it('lists each formula file that does not load with why', async () => {
		await show();
		expect(text(q('formula-unloaded'))).toBe('design/workflows/formulas/nope.md:1 no front matter');
	});

	it('shows a formula’s finding and refuses to run it', async () => {
		await show();
		const f = formula('broken-step');
		expect(text(q('formula-finding', f))).toBe(
			'design/workflows/formulas/broken-step.md:9 formula.role: ' +
				'step notes names role nobody, which no role file defines'
		);
		expect((q('formula-run', f) as HTMLButtonElement).disabled).toBe(true);
		expect(field('broken-step', 'version').disabled).toBe(true);
		expect(q('formula-findings', formula('release-check'))).toBeNull();
	});

	it('runs a formula with the inputs typed, the epic, and Make it ready, and links what it made', async () => {
		await show();
		const f = formula('release-check');
		type(field('release-check', 'version'), '1.2.0');
		type(q('formula-epic', f) as HTMLInputElement, 'E-0007');
		(q('formula-ready', f) as HTMLInputElement).click();
		flushSync();
		await runIt('release-check');
		expect(posts()).toHaveLength(1);
		expect(bodyOf(posts()[0])).toEqual({
			name: 'release-check',
			inputs: [{ name: 'version', value: '1.2.0' }],
			epic: 'E-0007',
			ready: true
		});
		const story = q('formula-story', f) as HTMLAnchorElement;
		expect(story.textContent).toBe('S-0990');
		expect(story.getAttribute('href')).toBe('/items/S-0990');
		expect(text(q('formula-made', f))).toContain('It made the story S-0990');
		expect(text(q('formula-made', f))).toContain('In ready.');
		expect(text(q('formula-made', f))).toContain('Committed in abc1234.');
		const tasks = qa('formula-task', f).map((a) => [a.textContent, a.getAttribute('href')]);
		expect(tasks).toEqual([
			['T-5000', '/items/T-5000'],
			['T-5001', '/items/T-5001']
		]);
		expect(q('formula-refused', f)).toBeNull();
	});

	it("shows flai's refusal of a run word for word, with the findings it gave", async () => {
		const rule = 'E-0099 is not an open epic: give an epic in backlog, ready, or in progress';
		ran = answer({ error: rule }, 400);
		await show();
		const f = formula('release-check');
		type(field('release-check', 'version'), '1.2.0');
		type(q('formula-epic', f) as HTMLInputElement, 'E-0099');
		await runIt('release-check');
		expect(bodyOf(posts()[0])).toEqual({
			name: 'release-check',
			inputs: [{ name: 'version', value: '1.2.0' }],
			epic: 'E-0099',
			ready: false
		});
		expect(text(q('formula-refused', f))).toBe(rule);
		expect(q('formula-made', f)).toBeNull();

		ran = answer(
			{
				error: 'the story is refused by flai check',
				findings: [{ path: 'wip/kanban/stories/S-0990.md', line: 3, rule: 'r1', message: 'bad' }]
			},
			422
		);
		await runIt('release-check');
		expect(text(q('formula-refused', f))).toContain('the story is refused by flai check');
		expect(text(q('formula-refused-finding', f))).toBe('wip/kanban/stories/S-0990.md:3 r1: bad');
	});

	it('offers Upgrade flai when it is older than formula.list', async () => {
		read = answer(
			{
				error: 'This flai cannot list or run the formulas yet.',
				needs_flai: { what: 'list or run the formulas', method: 'formula.list', release: '1.120.0' }
			},
			501
		);
		await show();
		const notice = q('formulas-too-old')!.querySelector('[data-upgrade-notice]');
		expect(text(q('upgrade-need', notice!))).toBe(
			'This flai cannot list or run the formulas yet; flai 1.120.0 or newer can.'
		);
		expect(qa('action-button', notice!).map(text)).toEqual(['Upgrade flai']);
		expect(document.body.textContent).not.toContain('upgrade flai on the host');
		expect(q('formula')).toBeNull();
	});

	it('says what it cannot do in its own words when the 501 names no need', async () => {
		read = answer({ error: 'flai offers no method formula.list' }, 501);
		await show();
		expect(text(q('upgrade-need'))).toBe('This flai cannot list or run the formulas yet.');
		expect(qa('action-button').map(text)).toEqual(['Upgrade flai']);
	});

	it('says when the project has no formula', async () => {
		read = answer({ formulas: [], unloaded: [] });
		await show();
		expect(q('formulas-none')).not.toBeNull();
		expect(q('formulas-unloaded')).toBeNull();
	});
});
