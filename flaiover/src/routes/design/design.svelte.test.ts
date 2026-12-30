// S-0382: the design page shows the project's design system, its token sheet, its guidance, and
// the live preview; tells a project with no token file so; and reads it all again when a document
// changes, as the other pages follow theirs.
// S-1045: a project with no token file is offered Start the design system while the dashboard can
// write, design.init through /api/actions, in place of the command; once it passes, the page reads
// the design system again and shows it.
// S-0383: in Edit mode the tokens change in place with the preview following before saving; Save
// writes the edits into the token file through /api/design/tokens, and a refusal or a conflict is
// shown with the edits kept, and a flai too old to save draws UpgradeNotice (S-1038), the edits kept
// too; Discard goes back to the saved tokens; leaving with unsaved changes asks first.
// S-0441: the unsaved edits are kept in this browser per project, restored over the saved tokens
// when the page loads again, and dropped on save and on discard.
// S-0384: the page lists the open stories that propose a change to the design system, compares
// the one chosen with the main branch's tokens, closes it when it leaves the list, and offers the
// form that requests a change under an open epic; a flai too old to list them draws UpgradeNotice
// (S-1038).
// S-0838 (I-0399): an epic is open by its lane's kind in the board's flow, not by its state's name.
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { DesignSystem, DesignToken } from '$lib/server/repo';
import { composeTokenFile, editKey } from '$lib/design/tokens';
import { draftKey, loadDraft, saveDraft } from '$lib/design/draft';
import { projectState } from '$lib/project.svelte';
import type { Flow } from '$lib/lanes';
import { baselineFlow, renamedFlow } from '$lib/lanes.fixture';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
const navigation = vi.hoisted(() => ({
	before: null as null | ((nav: { cancel: () => void }) => void)
}));
vi.mock('$app/navigation', () => ({
	beforeNavigate: (f: (nav: { cancel: () => void }) => void) => {
		navigation.before = f;
	}
}));
vi.mock('$app/paths', () => ({
	resolve: (route: string, p?: { id: string }) => route.replace('[id]', p?.id ?? '')
}));
const enhance = vi.hoisted(() => vi.fn(async () => {}));
vi.mock('$lib/markdown', async (actual) => ({
	...(await actual<typeof import('$lib/markdown')>()),
	enhance
}));
// Each follow's callback, by the kinds it follows joined with commas.
const followed = vi.hoisted(() => ({
	kinds: [] as string[][],
	of: {} as Record<string, () => void>
}));
vi.mock('$lib/events', () => ({
	listen: () => () => {},
	follow: (kinds: string[], f: () => void) => {
		followed.kinds.push(kinds);
		followed.of[kinds.join()] = f;
		return () => {};
	}
}));

import DesignPage from './+page.svelte';

const answer = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});
/** Each ID link inside an element: its ID, where it leads, and the tab it opens in (S-1084). */
const leads = (el: Element) =>
	[...el.querySelectorAll<HTMLAnchorElement>('a[data-id]')].map((a) => [
		a.dataset.id,
		a.getAttribute('href'),
		a.getAttribute('target')
	]);
const NAMED = ['S-0042', '/items/S-0042', '_blank'];
const settle = async () => {
	for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};

const colour = (name: string, hex: string): DesignToken => ({
	path: `color.${name}`,
	type: 'color',
	value: { colorSpace: 'srgb', hex },
	css: hex,
	variables: [{ name: `--color-${name}`, value: hex }],
	line: 1
});
const GUIDANCE = 'design/system/design-system.md';
const TOKENS = 'design/system/design-system.tokens.json';
const NO_FILE = `${TOKENS} does not exist: write it with flai design init.`;

const withSystem: DesignSystem = {
	path: TOKENS,
	exists: true,
	guidance: GUIDANCE,
	headings: ['Design system', 'Colour'],
	resolver: true,
	themes: [
		{ name: 'light', tokens: [colour('background', '#ffffff'), colour('primary', '#2563eb')] },
		{ name: 'dark', tokens: [colour('background', '#0f172a'), colour('primary', '#60a5fa')] }
	],
	problems: [{ path: 'color.brand', line: 30, message: 'color.brand has no $value' }],
	css: '',
	tailwind: '',
	contrast: []
};
const without: DesignSystem = {
	path: TOKENS,
	exists: false,
	no_token_file: NO_FILE,
	guidance: '',
	headings: [],
	resolver: false,
	themes: [],
	problems: [],
	css: '',
	tailwind: '',
	contrast: []
};
const guidanceDoc = {
	path: GUIDANCE,
	frontMatter: { title: 'Design system' },
	body: '\n# Design system\n\nUse the primary colour for one action per view.\n'
};
const guidanceUrl = `/api/docs/file?path=${encodeURIComponent(GUIDANCE)}`;
const PROPOSALS = '/api/design/proposals';
const EPICS = '/api/items?type=epic&archived=false';
const BOARD = '/api/board';

describe('the design page (S-0382)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		followed.kinds = [];
		followed.of = {};
		document.body.innerHTML = '';
	});

	function serve(design: () => unknown, guidance: () => unknown = () => answer(guidanceDoc)) {
		api.mockImplementation(async (url: string) => {
			if (url === '/api/design') return design();
			if (url === guidanceUrl) return guidance();
			if (url === PROPOSALS || url === EPICS) return answer([]);
			if (url === BOARD) return answer(baselineFlow);
			return answer({ error: `unexpected ${url}` }, 404);
		});
	}
	const q = (testid: string) => document.querySelector(`[data-testid="${testid}"]`);
	const show = async () => {
		c = mount(DesignPage, { target: document.body });
		await settle();
	};

	it('shows the token sheet, the problems, the guidance rendered, and the preview in both themes', async () => {
		serve(() => answer(withSystem));
		await show();
		expect(document.querySelector('h1')!.textContent).toBe('Design system');
		expect(q('token-sheet')).not.toBeNull();
		expect(q('swatch-color.primary')).not.toBeNull();
		expect(q('design-problems')!.textContent).toContain('line 30');
		expect(q('design-problems')!.textContent).toContain('color.brand has no $value');
		const article = q('design-guidance')!.querySelector('article')!;
		expect(article.querySelector('h1')!.textContent).toBe('Design system');
		expect(article.textContent).toContain('Use the primary colour for one action per view.');
		expect(enhance).toHaveBeenCalled();
		const frame = q('design-preview') as HTMLIFrameElement;
		expect(frame.tagName).toBe('IFRAME');
		const panels = [...frame.contentDocument!.querySelectorAll<HTMLElement>('[data-ds-theme]')];
		expect(panels.map((p) => p.dataset.dsTheme)).toEqual(['light', 'dark']);
		expect(frame.contentDocument!.querySelector('style[data-ds-tokens]')!.textContent).toContain(
			'--ds-color-primary: #60a5fa;'
		);
	});

	it('says so when the guidance document is missing, and still shows the tokens', async () => {
		serve(
			() => answer(withSystem),
			() => answer({ error: 'not found' }, 404)
		);
		await show();
		expect(q('design-guidance')!.textContent).toContain(
			`The guidance document ${GUIDANCE} is missing.`
		);
		expect(q('design-guidance')!.querySelector('article')).toBeNull();
		expect(q('token-sheet')).not.toBeNull();
	});

	it('tells a project with no token file so, naming no command, and nothing else', async () => {
		serve(() => answer(without));
		await show();
		const none = q('no-design-system')!;
		expect(none.textContent!.replace(/\s+/g, ' ')).toContain(
			`This project has no design system: ${TOKENS} is missing.`
		);
		expect(none.textContent).not.toContain('flai design init');
		// the board answers without writable here, so the dashboard cannot write: no button
		expect(q('design-start')).toBeNull();
		expect(q('token-sheet')).toBeNull();
		expect(q('design-preview')).toBeNull();
		expect(q('design-guidance')).toBeNull();
		expect(api).not.toHaveBeenCalledWith(guidanceUrl);
	});

	it('reads the design system again when a document changes', async () => {
		let current: DesignSystem = without;
		serve(() => answer(current));
		await show();
		expect(followed.kinds).toEqual([['document'], ['item']]);
		expect(q('no-design-system')).not.toBeNull();

		current = withSystem;
		followed.of.document();
		await settle();
		expect(q('no-design-system')).toBeNull();
		expect(q('token-sheet')).not.toBeNull();
		expect(q('design-guidance')!.textContent).toContain('one action per view');
		expect(q('design-preview')).not.toBeNull();
	});

	it('shows the error of a host flai older than design.get, as the other pages show theirs', async () => {
		const older = 'flai on the host is older than this dashboard: it does not offer design.get';
		serve(() => answer({ error: older }, 501));
		await show();
		expect(document.querySelector('[role="alert"]')!.textContent!.trim()).toBe(older);
		expect(document.querySelector('[role="alert"] a')).toBeNull();
		expect(q('token-sheet')).toBeNull();
	});

	it('links the IDs in why the design system could not be read, in a new tab (S-1084)', async () => {
		serve(() => answer({ error: 'S-0042 broke the token file' }, 500));
		await show();
		const alert = document.querySelector('[role="alert"]')!;
		expect(alert.textContent!.trim()).toBe('S-0042 broke the token file');
		expect(leads(alert)).toEqual([NAMED]);
	});

	it('links the IDs in why the guidance could not be read (S-1084)', async () => {
		serve(
			() => answer(withSystem),
			() => answer({ error: 'S-0042 moved the guidance' }, 500)
		);
		await show();
		const said = q('design-guidance')!.querySelector('p')!;
		expect(said.textContent!.trim()).toBe('S-0042 moved the guidance');
		expect(leads(said)).toEqual([NAMED]);
	});

	it("links the IDs in a token file problem's message, and leaves one cut short as text (S-1084)", async () => {
		serve(() =>
			answer({
				...withSystem,
				problems: [
					{ path: 'color.brand', line: 30, message: 'S-0042 left color.brand with no $value' },
					{ path: '', line: 31, message: 'quotes S-108...' }
				]
			})
		);
		await show();
		const [named, cut] = [...q('design-problems')!.querySelectorAll('li')];
		expect(named.textContent!.replace(/\s+/g, ' ').trim()).toBe(
			'line 30 · color.brand: S-0042 left color.brand with no $value'
		);
		expect(leads(named)).toEqual([NAMED]);
		expect(cut.textContent!.trim()).toBe('line 31: quotes S-108...');
		expect(leads(cut)).toEqual([]);
	});
});

// flai's design.get of its test token file, and that file's raw text, as flai's tests hold them.
const TESTDATA = resolve('../flai/internal/designsystem/testdata');
const SHOWN = JSON.parse(readFileSync(`${TESTDATA}/show.json.golden`, 'utf8')) as DesignSystem;
const RAW = readFileSync(`${TESTDATA}/themes.tokens.json`, 'utf8');
// The token file as someone else saved it meanwhile: without font.mono.
const CURRENT = RAW.replace(/,\s*"mono": \{[^}]*\}/, '');

const PRIMARY = { colorSpace: 'srgb', components: [0.2, 0.4, 0.6], hex: '#336699' };
const MONO = ['Fira Code', 'monospace'];
const CANNOT_SAVE = 'This flai cannot save the token file yet.';
/** The UpgradeNotice inside the element: its sentence and its action buttons' labels. */
const noticeIn = (e: Element | null) => {
	const n = e!.querySelector('[data-upgrade-notice]')!;
	return {
		need: n.querySelector('[data-testid="upgrade-need"]')!.textContent,
		buttons: [...n.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent)
	};
};

// Every test here mounts the whole page on flai's golden token set and renders its editors: up to
// 3.2 s at a load of 25 to 60, nearly all in the page's own render, not the settles' timer turns,
// so a load of 110 took one past vitest's 5 s default (I-0330).
describe('editing the design system on the design page (S-0383)', { timeout: 15_000 }, () => {
	let c: ReturnType<typeof mount> | undefined;
	let design: DesignSystem;
	const readRaw = () => answer({ path: TOKENS, content: RAW, hash: 'h1' });
	const saveRaw = () => answer({ path: TOKENS, hash: 'h2', log: '' });
	let get: () => unknown = readRaw;
	let put: (body: Record<string, unknown>) => unknown = saveRaw;
	let gets: number;
	let puts: Record<string, unknown>[];
	const confirm = vi.fn(() => false);

	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		confirm.mockClear();
		vi.unstubAllGlobals();
		get = readRaw;
		put = saveRaw;
		followed.of = {};
		navigation.before = null;
		document.body.innerHTML = '';
		localStorage.clear();
		projectState.current = null;
	});

	// Serves design.get, the guidance, and the token file's GET and PUT.
	function serve() {
		gets = 0;
		puts = [];
		api.mockImplementation(async (url: string, init?: RequestInit) => {
			if (url === '/api/design') return answer(design);
			if (url === guidanceUrl) return answer(guidanceDoc);
			if (url === PROPOSALS || url === EPICS) return answer([]);
			if (url === BOARD) return answer(baselineFlow);
			if (url === '/api/host') return answer({ host_enabled: true });
			if (url === '/api/design/tokens' && init?.method === 'PUT') {
				const body = JSON.parse(String(init.body)) as Record<string, unknown>;
				puts.push(body);
				return put(body);
			}
			if (url === '/api/design/tokens') {
				gets++;
				return get();
			}
			return answer({ error: `unexpected ${url}` }, 404);
		});
	}

	// Mounts the page on the test token file.
	async function open() {
		vi.stubGlobal('confirm', confirm);
		design = structuredClone(SHOWN);
		serve();
		c = mount(DesignPage, { target: document.body });
		await settle();
	}

	// Mounts the page on the test token file, and enters Edit mode.
	async function edit() {
		await open();
		button('Edit tokens').click();
		await settle();
	}

	// Loads the page again, as a reload does.
	async function reload() {
		unmount(c!);
		document.body.innerHTML = '';
		await open();
	}

	const q = (testid: string) => document.querySelector<HTMLElement>(`[data-testid="${testid}"]`);
	const words = (e: Element | null) => e!.textContent!.replace(/\s+/g, ' ').trim();
	function button(text: string) {
		const found = [...document.querySelectorAll('button')].find(
			(b) => b.textContent!.trim() === text
		);
		if (!found) throw new Error(`no button ${text}`);
		return found;
	}
	const field = (label: string) => {
		const found = document.querySelector<HTMLInputElement>(`[aria-label="${label}"]`);
		if (!found) throw new Error(`no field labelled ${label}`);
		return found;
	};
	function type(label: string, text: string) {
		const input = field(label);
		input.value = text;
		input.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
	}
	const changedMarks = () =>
		[...document.querySelectorAll('[data-testid="changed"]')].map(
			(m) => m.closest<HTMLElement>('[data-testid^="edit-"]')!.dataset.testid
		);
	// The preview's token stylesheet, split at its dark block.
	function preview() {
		const frame = q('design-preview') as HTMLIFrameElement;
		const css = frame.contentDocument!.querySelector('style[data-ds-tokens]')!.textContent!;
		const [light, dark] = css.split("[data-ds-theme='dark']");
		return { light, dark };
	}
	// Answers the save of the hash first read with a conflict, and any other save with success.
	function conflictFirst(diff?: string) {
		const conflict = { error: 'the token file changed', current: CURRENT, hash: 'h2', diff };
		return (body: Record<string, unknown>) =>
			body.hash === 'h1' ? answer(conflict, 409) : saveRaw();
	}
	const lightPrimary = editKey('light', 'color.primary');

	it('enters Edit mode with an editor per namespace, in the token sheet order, and reads the raw file', async () => {
		await edit();
		expect(q('design-edit')).not.toBeNull();
		expect(gets).toBe(1);
		const editors = [...document.querySelectorAll<HTMLElement>('[data-testid="token-editor"]')];
		expect(editors.map((e) => e.dataset.namespace)).toEqual([
			'color',
			'font',
			'text',
			'spacing',
			'radius',
			'shadow'
		]);
		expect(button('Save').disabled).toBe(true);
		expect(button('Discard changes').disabled).toBe(true);
	});

	it('moves the preview with each change before saving, a light edit reaching dark where dark does not override it', async () => {
		await edit();
		expect(preview().light).not.toContain('#336699');
		type('color.primary, light', '#336699');
		await settle();
		expect(preview().light).toContain('--ds-color-primary: #336699;');
		// dark overrides color.primary, so its own value stays
		expect(preview().dark).not.toContain('#336699');
		// nothing in dark overrides radius.md, so the light edit reaches it
		type('radius.md, light and dark', '0.5');
		await settle();
		expect(preview().light).toContain('--ds-radius-md: 0.5rem;');
		expect(preview().dark).toContain('--ds-radius-md: 0.5rem;');
		expect(words(q('design-edit'))).toContain('unsaved changes');
		expect(puts).toEqual([]);
	});

	it('flags a failing contrast beside the token and in the token sheet after an edit', async () => {
		await edit();
		const muted = () => q('edit-color.text-muted')!.querySelector('[data-cell-theme="light"]')!;
		expect(muted().querySelector('[data-testid="contrast-fail"]')).toBeNull();
		type('color.text-muted, light', '#bbbbbb');
		await settle();
		expect(words(muted().querySelector('[data-testid="contrast-fail"]'))).toContain(
			'Fails 4.5:1 on color.background in light'
		);
		const pair = q('pair-color.text-muted-on-color.background')!;
		const verdict = (theme: string) =>
			words(pair.querySelector(`[data-sheet-theme="${theme}"] [data-testid="verdict"]`));
		expect(verdict('light')).toBe('fails 4.5');
		expect(verdict('dark')).toBe('passes 4.5');
	});

	it('saves the edits composed into the raw token file with its hash, then takes the saved values as the base', async () => {
		await edit();
		type('color.primary, light', '#336699');
		type('What changed', 'A bluer primary');
		await settle();
		const reads = api.mock.calls.filter(([url]) => url === '/api/design').length;
		button('Save').click();
		await settle();
		expect(puts).toEqual([
			{
				path: TOKENS,
				content: composeTokenFile(RAW, { [lightPrimary]: PRIMARY }),
				hash: 'h1',
				message: 'A bluer primary'
			}
		]);
		expect(puts[0].content).toContain(
			'"$value": {"colorSpace":"srgb","components":[0.2,0.4,0.6],"hex":"#336699"}'
		);
		expect(api.mock.calls.filter(([url]) => url === '/api/design').length).toBe(reads + 1);
		expect(gets).toBe(2);
		expect(words(q('design-notice'))).toBe(`Saved ${TOKENS}.`);
		expect(changedMarks()).toEqual([]);
		expect(field('What changed').value).toBe('');
		expect(button('Save').disabled).toBe(true);
	});

	it("shows flai's refusal and each finding, keeping the edits", async () => {
		const refusal = {
			error: 'flai refused the token file',
			findings: [
				{
					level: 'error',
					rule: 'design.tokens',
					path: TOKENS,
					line: 9,
					message: 'color.text-muted fails 4.5:1'
				}
			]
		};
		put = () => answer(refusal, 422);
		await edit();
		type('color.primary, light', '#336699');
		button('Save').click();
		await settle();
		const alert = q('design-save-error')!;
		expect(alert.getAttribute('role')).toBe('alert');
		expect(words(alert)).toContain('flai refused the token file');
		const finding = `${TOKENS}:9: error: design.tokens: color.text-muted fails 4.5:1`;
		expect(words(alert)).toContain(finding);
		expect(changedMarks()).toEqual(['edit-color.primary']);
		expect(field('color.primary, light').value).toBe('#336699');
		expect(preview().light).toContain('--ds-color-primary: #336699;');
		expect(button('Save').disabled).toBe(false);
	});

	it("links the IDs in a refused save and in a finding's message, in a new tab, keeping the edits (S-1084)", async () => {
		const finding = { level: 'error', rule: 'design.tokens', line: 9 };
		put = () =>
			answer(
				{
					error: 'S-0042 holds the token file',
					findings: [
						{ ...finding, path: TOKENS, message: 'S-0042 needs 4.5:1' },
						{ ...finding, path: 'wip/threads/TH-0007-x.md', message: 'needs a title' }
					]
				},
				422
			);
		await edit();
		type('color.primary, light', '#336699');
		button('Save').click();
		await settle();
		const alert = q('design-save-error')!;
		expect(alert.querySelector('p')!.textContent).toBe('S-0042 holds the token file');
		expect(leads(alert.querySelector('p')!)).toEqual([NAMED]);
		const [named, plain] = [...alert.querySelectorAll('li')];
		expect(named.textContent).toBe(`${TOKENS}:9: error: design.tokens: S-0042 needs 4.5:1`);
		expect(leads(named)).toEqual([NAMED]);
		// the ID in the path is no link
		expect(plain.textContent).toBe(
			'wip/threads/TH-0007-x.md:9: error: design.tokens: needs a title'
		);
		expect(leads(plain)).toEqual([]);
		expect(field('color.primary, light').value).toBe('#336699');
	});

	it('draws a refused save with no findings and no ID as before, with no link (S-1084)', async () => {
		put = () => answer({ error: 'the folder is read-only' }, 400);
		await edit();
		type('color.primary, light', '#336699');
		button('Save').click();
		await settle();
		expect(q('design-save-error')!.textContent!.trim()).toBe('the folder is read-only');
		expect(q('design-save-error')!.querySelector('a')).toBeNull();
	});

	it('links the IDs in why the token file could not be read, in a new tab (S-1084)', async () => {
		get = () => answer({ error: 'S-0042 moved it' }, 500);
		await edit();
		const said = [...q('design-edit')!.querySelectorAll('p')].find((p) =>
			p.textContent!.includes('Could not read')
		)!;
		expect(words(said)).toBe(
			'Could not read the token file, so it cannot be saved: S-0042 moved it'
		);
		expect(leads(said)).toEqual([NAMED]);
	});

	it('shows a conflict with its diff, and saves mine over it with the hash the conflict gives', async () => {
		put = conflictFirst('-a\n+b');
		await edit();
		type('color.primary, light', '#336699');
		button('Save').click();
		await settle();
		const alert = q('design-save-error')!;
		expect(words(alert)).toContain('the token file changed');
		expect(alert.querySelector('pre')!.textContent).toBe('-a\n+b');
		expect(changedMarks()).toEqual(['edit-color.primary']);

		button('Save mine over it').click();
		await settle();
		expect(puts.map((p) => p.hash)).toEqual(['h1', 'h2']);
		expect(puts[1].content).toBe(puts[0].content);
		expect(q('design-save-error')).toBeNull();
		expect(changedMarks()).toEqual([]);
	});

	it('loads the current version on a conflict, keeping the edits that still have a place in it', async () => {
		put = conflictFirst();
		await edit();
		type('color.primary, light', '#336699');
		type('font.mono, light and dark', MONO.join(', '));
		button('Save').click();
		await settle();
		button('Load the current version').click();
		await settle();
		expect(words(q('design-notice'))).toBe(
			'Loaded the current version. Your edits are kept where its tokens still take them; 1 had no place in it and was discarded.'
		);
		expect(changedMarks()).toEqual(['edit-color.primary']);
		expect(q('design-save-error')).toBeNull();

		button('Save').click();
		await settle();
		expect(puts[1]).toMatchObject({
			hash: 'h2',
			content: composeTokenFile(CURRENT, { [lightPrimary]: PRIMARY })
		});
	});

	it('edits with the preview following when flai cannot read the token file, offering Upgrade flai', async () => {
		get = () => answer({ error: 'flai on the host is older than this dashboard' }, 501);
		await edit();
		expect(noticeIn(q('design-cannot-save'))).toEqual({
			need: CANNOT_SAVE,
			buttons: ['Upgrade flai']
		});
		expect(document.body.textContent).not.toContain('upgrade flai on the host');
		type('color.primary, light', '#336699');
		await settle();
		expect(preview().light).toContain('--ds-color-primary: #336699;');
		expect(changedMarks()).toEqual(['edit-color.primary']);
		expect(button('Save').disabled).toBe(true);
		expect(puts).toEqual([]);
	});

	it('keeps the edits and offers Upgrade flai when the save answers 501 with what it needs', async () => {
		put = () =>
			answer(
				{
					error: 'This flai cannot save the token file yet.',
					needs_flai: { what: 'save the token file', method: 'file.save', release: '1.40.0' }
				},
				501
			);
		await edit();
		expect(q('design-cannot-save')).toBeNull();
		type('color.primary, light', '#336699');
		button('Save').click();
		await settle();
		expect(noticeIn(q('design-cannot-save'))).toEqual({
			need: 'This flai cannot save the token file yet; flai 1.40.0 or newer can.',
			buttons: ['Upgrade flai']
		});
		expect(changedMarks()).toEqual(['edit-color.primary']);
		expect(field('color.primary, light').value).toBe('#336699');
		expect(button('Save').disabled).toBe(true);
	});

	it('discards the edits, and text that made none, back to the saved tokens', async () => {
		await edit();
		const saved = field('color.primary, light').value;
		type('color.primary, light', '#336699');
		type('color.text, light', 'not a colour');
		await settle();
		button('Discard changes').click();
		await settle();
		expect(changedMarks()).toEqual([]);
		expect(field('color.primary, light').value).toBe(saved);
		expect(field('color.text, light').hasAttribute('aria-invalid')).toBe(false);
		expect(preview().light).not.toContain('#336699');
		expect(words(q('design-edit'))).not.toContain('unsaved changes');
		expect(puts).toEqual([]);
	});

	it('keeps the edits when a document change reloads the design system, refreshing the saved tokens only', async () => {
		await edit();
		type('color.primary, light', '#336699');
		const surface = design.themes[0].tokens.find((t) => t.path === 'color.surface')!;
		surface.value = { colorSpace: 'srgb', components: [0.933, 0.933, 0.933], hex: '#eeeeee' };
		surface.css = '#eeeeee';
		surface.variables = [{ name: '--color-surface', value: '#eeeeee' }];
		followed.of.document();
		await settle();
		expect(field('color.surface, light').value).toBe('#eeeeee');
		expect(changedMarks()).toEqual(['edit-color.primary']);
		expect(preview().light).toContain('--ds-color-primary: #336699;');
		expect(gets).toBe(1);
	});

	it('asks before leaving with unsaved changes, in the app and out of it', async () => {
		await edit();
		const cancel = vi.fn();
		const unload = () => {
			const e = new Event('beforeunload', { cancelable: true });
			window.dispatchEvent(e);
			return e.defaultPrevented;
		};
		navigation.before!({ cancel });
		expect(confirm).not.toHaveBeenCalled();
		expect(unload()).toBe(false);

		type('color.primary, light', '#336699');
		navigation.before!({ cancel });
		expect(confirm).toHaveBeenCalledWith('Leave without saving your changes?');
		expect(cancel).toHaveBeenCalledTimes(1);
		expect(unload()).toBe(true);

		confirm.mockReturnValueOnce(true);
		navigation.before!({ cancel });
		expect(cancel).toHaveBeenCalledTimes(1);
	});

	it('keeps each edit in this browser under the project, and restores it over the saved tokens on a reload', async () => {
		projectState.current = 'alpha';
		await edit();
		type('color.primary, light', '#336699');
		await settle();
		expect(loadDraft('alpha')).toEqual({ [lightPrimary]: PRIMARY });
		expect(loadDraft('beta')).toEqual({});

		await reload();
		expect(q('design-edit')).not.toBeNull();
		expect(words(q('design-notice'))).toBe(
			'Your unsaved changes, kept in this browser, are restored: save or discard them.'
		);
		expect(field('color.primary, light').value).toBe('#336699');
		expect(changedMarks()).toEqual(['edit-color.primary']);
		expect(preview().light).toContain('--ds-color-primary: #336699;');
		expect(gets).toBe(1);
		expect(button('Save').disabled).toBe(false);
		expect(puts).toEqual([]);
	});

	it("restores another project's draft only in that project, and none that matches the saved tokens", async () => {
		saveDraft('beta', { [lightPrimary]: PRIMARY });
		const savedPrimary = SHOWN.themes[0].tokens.find((t) => t.path === 'color.primary')!.value;
		saveDraft('alpha', { [lightPrimary]: savedPrimary });
		projectState.current = 'alpha';
		await open();
		expect(q('design-edit')).toBeNull();
		expect(localStorage.getItem(draftKey('alpha'))).toBeNull();
		expect(loadDraft('beta')).toEqual({ [lightPrimary]: PRIMARY });
	});

	it('drops the kept draft once the edits are saved, and keeps it while a save is refused', async () => {
		put = conflictFirst();
		projectState.current = 'alpha';
		await edit();
		type('color.primary, light', '#336699');
		button('Save').click();
		await settle();
		expect(q('design-save-error')).not.toBeNull();
		expect(loadDraft('alpha')).toEqual({ [lightPrimary]: PRIMARY });

		button('Save mine over it').click();
		await settle();
		expect(puts.map((p) => p.hash)).toEqual(['h1', 'h2']);
		expect(localStorage.getItem(draftKey('alpha'))).toBeNull();
		await reload();
		expect(q('design-edit')).toBeNull();
	});

	it('drops the kept draft when the edits are discarded', async () => {
		projectState.current = 'alpha';
		await edit();
		type('color.primary, light', '#336699');
		await settle();
		expect(loadDraft('alpha')).toEqual({ [lightPrimary]: PRIMARY });
		button('Discard changes').click();
		await settle();
		expect(localStorage.getItem(draftKey('alpha'))).toBeNull();
		await reload();
		expect(q('design-edit')).toBeNull();
	});

	it('takes up the draft another tab writes, and drops its edits when another tab drops it', async () => {
		projectState.current = 'alpha';
		await open();
		const other = (newValue: string | null) =>
			window.dispatchEvent(
				new StorageEvent('storage', { key: draftKey('alpha'), newValue, storageArea: localStorage })
			);
		localStorage.setItem(draftKey('alpha'), JSON.stringify({ [lightPrimary]: PRIMARY }));
		other(localStorage.getItem(draftKey('alpha')));
		await settle();
		expect(field('color.primary, light').value).toBe('#336699');
		expect(changedMarks()).toEqual(['edit-color.primary']);

		localStorage.removeItem(draftKey('alpha'));
		other(null);
		await settle();
		expect(changedMarks()).toEqual([]);
		expect(button('Save').disabled).toBe(true);
		expect(localStorage.getItem(draftKey('alpha'))).toBeNull();
	});
});

const STYLESHEET = 'flaiover/src/routes/layout.css';
const BLUER = { id: 'S-0390', title: 'A bluer primary', status: 'in-progress', paths: [TOKENS] };
const ACCENT = {
	id: 'S-0391',
	title: 'Say when to use the accent',
	status: 'ready',
	paths: [TOKENS, GUIDANCE]
};
const EPIC_LIST = [
	{ id: 'E-0001', title: 'Dashboard', status: 'in-progress' },
	{ id: 'E-0002', title: 'Shipped', status: 'done' },
	{ id: 'E-0003', title: 'Dropped', status: 'cancelled' },
	{ id: 'E-0004', title: 'Design system', status: 'backlog' }
];
// The same epics on a workflow whose accepted and cancelled lanes are named shipped and dropped.
const RENAMED_EPICS = [
	{ id: 'E-0001', title: 'Dashboard', status: 'in-progress' },
	{ id: 'E-0002', title: 'Shipped', status: 'shipped' },
	{ id: 'E-0003', title: 'Dropped', status: 'dropped' },
	{ id: 'E-0004', title: 'Design system', status: 'queued' }
];
const STORY = '/api/design?story=';

describe('the proposals and the request for a change on the design page (S-0384)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let main: DesignSystem;
	let list: () => unknown;
	let story: (id: string) => unknown;
	let epicList: unknown[];
	let flow: Flow;

	// S-0390's design system: the main branch's with a bluer light primary.
	const proposed = () => {
		const d = structuredClone(withSystem);
		d.problems = [];
		d.themes[0].tokens[1] = colour('primary', '#336699');
		return d;
	};
	const withStylesheet = () => ({ ...structuredClone(withSystem), stylesheet: STYLESHEET });

	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		followed.kinds = [];
		followed.of = {};
		document.body.innerHTML = '';
		projectState.current = null;
	});

	// Serves design.get, the guidance, the proposals, the epics, the board's flow, and a
	// proposal's design.get.
	async function show(
		proposals: unknown[] = [BLUER, ACCENT],
		design: DesignSystem = withStylesheet(),
		epics: unknown[] = EPIC_LIST,
		board: Flow = baselineFlow
	) {
		main = design;
		epicList = epics;
		flow = board;
		list = () => answer(proposals);
		story = (id) => (id === 'S-0390' ? answer(proposed()) : answer({ error: `no ${id}` }, 404));
		api.mockImplementation(async (url: string) => {
			if (url === '/api/design') return answer(main);
			if (url === guidanceUrl) return answer(guidanceDoc);
			if (url === PROPOSALS) return list();
			if (url === EPICS) return answer(epicList);
			if (url === BOARD) return answer(flow);
			if (url === '/api/host') return answer({ host_enabled: true });
			if (url.startsWith(STORY)) return story(decodeURIComponent(url.slice(STORY.length)));
			return answer({ error: `unexpected ${url}` }, 404);
		});
		c = mount(DesignPage, { target: document.body });
		await settle();
	}

	const q = (testid: string) => document.querySelector<HTMLElement>(`[data-testid="${testid}"]`);
	const words = (e: Element | null) => e!.textContent!.replace(/\s+/g, ' ').trim();
	const compare = (id: string) => q(`proposal-${id}`)!.querySelector('button')!;
	const pathsOf = (row: Element) =>
		[...row.querySelectorAll('[data-testid="proposal-path"]')].map(words);
	const storyReads = () =>
		api.mock.calls.map(([url]) => String(url)).filter((url) => url.startsWith(STORY));
	// the story links in an element, each as its text and its href (S-1054)
	const idLinks = (e: Element | null) =>
		[...e!.querySelectorAll('[data-testid="id-link"]')].map((a) => [
			a.textContent,
			a.getAttribute('href')
		]);
	function button(text: string) {
		const found = [...document.querySelectorAll('button')].find(
			(b) => b.textContent!.trim() === text
		);
		if (!found) throw new Error(`no button ${text}`);
		return found;
	}

	it('lists each proposal with its link, title, state, and which of the token file and guidance it changes', async () => {
		await show();
		const bluer = q('proposal-S-0390')!;
		expect(idLinks(bluer)).toEqual([['S-0390', '/items/S-0390']]);
		expect(words(bluer)).toContain('A bluer primary');
		expect(words(bluer)).toContain('in-progress');
		expect(pathsOf(bluer)).toEqual([`token file ${TOKENS}`]);
		const accent = q('proposal-S-0391')!;
		expect(idLinks(accent)).toEqual([['S-0391', '/items/S-0391']]);
		expect(words(accent)).toContain('ready');
		expect(pathsOf(accent)).toEqual([`token file ${TOKENS}`, `guidance ${GUIDANCE}`]);
		expect(q('proposals-none')).toBeNull();
		expect(q('proposal-chosen')).toBeNull();
	});

	it('says no open story proposes a change, pointing to the form, when the list is empty', async () => {
		await show([]);
		expect(words(q('proposals-none'))).toBe(
			'No open story proposes a change to the design system. Request one below.'
		);
		expect(q('propose-change')).not.toBeNull();
	});

	it("offers Upgrade flai when the host's flai is too old to list the proposals", async () => {
		await show();
		list = () =>
			answer(
				{
					error: 'This flai cannot list the proposals yet.',
					needs_flai: { what: 'list the proposals', method: 'design.proposals' }
				},
				501
			);
		followed.of.item();
		await settle();
		const notice = q('proposals-cannot-list')!.querySelector('[data-upgrade-notice]')!;
		expect(words(notice.querySelector('[data-testid="upgrade-need"]'))).toBe(
			'This flai cannot list the proposals yet.'
		);
		expect(words(notice.querySelector('[data-testid="action-button"]'))).toBe('Upgrade flai');
		expect(document.body.textContent).not.toContain('upgrade flai on the host');
		expect(q('proposal-S-0390')).toBeNull();
	});

	it("compares the chosen proposal's tokens with the main branch's, and closes it when chosen again", async () => {
		await show();
		compare('S-0390').click();
		await settle();
		expect(storyReads()).toEqual([`${STORY}S-0390`]);
		expect(compare('S-0390').getAttribute('aria-pressed')).toBe('true');
		const heading = q('proposal-compare')!.querySelector('h3');
		expect(words(heading)).toBe('Proposal S-0390: A bluer primary');
		const row = q('difference-light-color.primary')!;
		expect(row.dataset.change).toBe('changed');
		expect(words(row.querySelector('[data-side="main"]'))).toBe('#2563eb');
		expect(words(row.querySelector('[data-side="proposal"]'))).toBe('#336699');
		expect(q('difference-dark-color.primary')).toBeNull();

		compare('S-0390').click();
		await settle();
		expect(q('proposal-chosen')).toBeNull();
		expect(compare('S-0390').getAttribute('aria-pressed')).toBe('false');
	});

	it('closes the comparison with its close control', async () => {
		await show();
		compare('S-0390').click();
		await settle();
		button('Close comparison').click();
		await settle();
		expect(q('proposal-chosen')).toBeNull();
	});

	it("shows flai's message when it refuses to read a proposal's design system", async () => {
		await show();
		story = () => answer({ error: 'S-0391 has no worktree: start it again' }, 400);
		compare('S-0391').click();
		await settle();
		expect(storyReads()).toEqual([`${STORY}S-0391`]);
		const refused = q('proposal-error')!;
		expect(refused.getAttribute('role')).toBe('alert');
		expect(words(refused)).toBe(
			"Could not read S-0391's design system: S-0391 has no worktree: start it again"
		);
		expect(leads(refused)).toEqual([
			['S-0391', '/items/S-0391', '_blank'],
			['S-0391', '/items/S-0391', '_blank']
		]);
		expect(q('proposal-compare')).toBeNull();
	});

	it("links the IDs in why a proposal's design system could not be read, in a new tab (S-1084)", async () => {
		await show();
		story = () => answer({ error: 'S-0042 took its worktree' }, 400);
		compare('S-0391').click();
		await settle();
		const refused = q('proposal-error')!;
		expect(words(refused)).toBe("Could not read S-0391's design system: S-0042 took its worktree");
		expect(leads(refused)).toContainEqual(NAMED);
	});

	it('links the IDs in why the proposals and the epics could not be read, in a new tab (S-1084)', async () => {
		await show();
		api.mockImplementation(async () => answer({ error: 'S-0042 is deploying' }, 502));
		followed.of.item();
		await settle();
		const proposals = [...q('design-proposals')!.querySelectorAll('p')].find((p) =>
			p.textContent!.includes('Could not list')
		)!;
		expect(words(proposals)).toBe('Could not list the proposals: S-0042 is deploying');
		expect(leads(proposals)).toEqual([NAMED]);
		const epics = q('design-request')!.querySelector('p')!;
		expect(words(epics)).toBe('Could not read the epics: S-0042 is deploying');
		expect(leads(epics)).toEqual([NAMED]);
	});

	it('links the story whose design system is being read, and the one compared, in its project', async () => {
		projectState.current = 'alpha';
		await show();
		story = () => new Promise(() => {});
		compare('S-0390').click();
		await settle();
		const chosen = q('proposal-chosen')!;
		expect(words(chosen)).toContain("Reading S-0390's design system…");
		expect(idLinks(chosen)).toEqual([['S-0390', '/items/S-0390?project=alpha']]);
		expect(idLinks(q('proposal-S-0390'))).toEqual([['S-0390', '/items/S-0390?project=alpha']]);
	});

	it('closes the comparison when its proposal leaves the list, and keeps it while it stays', async () => {
		await show();
		compare('S-0390').click();
		await settle();
		list = () => answer([BLUER]);
		followed.of.item();
		await settle();
		expect(q('proposal-compare')).not.toBeNull();
		expect(q('proposal-S-0391')).toBeNull();

		list = () => answer([ACCENT]);
		followed.of.item();
		await settle();
		expect(q('proposal-S-0390')).toBeNull();
		expect(q('proposal-chosen')).toBeNull();
	});

	it('reads the proposals and the chosen proposal again when a document changes', async () => {
		await show();
		compare('S-0390').click();
		await settle();
		const lists = () => api.mock.calls.filter(([url]) => url === PROPOSALS).length;
		const before = lists();
		followed.of.document();
		await settle();
		expect(lists()).toBe(before + 1);
		expect(storyReads()).toEqual([`${STORY}S-0390`, `${STORY}S-0390`]);
		expect(q('proposal-compare')).not.toBeNull();
	});

	it('offers the request form with the open epics, the token file, and the stylesheet', async () => {
		await show();
		const request = q('design-request')!;
		expect(words(request.querySelector('h2'))).toBe('Request a change');
		expect(request.querySelector('[data-testid="propose-change"]')).not.toBeNull();
		const offered = [...q('propose-epic')!.querySelectorAll('option')].map((o) => o.value);
		expect(offered).toEqual(['', 'E-0001', 'E-0004']);
		expect(words(q('propose-about'))).toContain(`${TOKENS} and ${STYLESHEET}`);
	});

	it("offers only the epics in an open lane by the board's flow, whatever the lanes are named", async () => {
		await show([], withStylesheet(), RENAMED_EPICS, renamedFlow);
		const offered = [...q('propose-epic')!.querySelectorAll('option')].map((o) => o.value);
		expect(offered).toEqual(['', 'E-0001', 'E-0004']);
		expect(words(q('propose-about'))).toContain("moved to queued for a story's agent to pull");
	});

	it("says so when the board's flow cannot be read, offering no epic", async () => {
		await show();
		api.mockImplementation(async (url: string) =>
			url === BOARD ? answer({ error: 'flai is not answering' }, 502) : answer([])
		);
		followed.of.item();
		await settle();
		expect(words(q('design-request')!.querySelector('p'))).toBe(
			'Could not read the epics: the board answered flai is not answering'
		);
	});

	it('closes the comparison and holds compare back while the tokens are edited', async () => {
		await show();
		compare('S-0390').click();
		await settle();
		button('Edit tokens').click();
		await settle();
		expect(q('design-edit')).not.toBeNull();
		expect(q('proposal-chosen')).toBeNull();
		expect(compare('S-0390').disabled).toBe(true);
	});

	it('offers neither the proposals nor the request form to a project with no token file', async () => {
		await show([BLUER], without);
		expect(q('no-design-system')).not.toBeNull();
		expect(q('design-proposals')).toBeNull();
		expect(q('design-request')).toBeNull();
		expect(api).not.toHaveBeenCalledWith(PROPOSALS);
		expect(api).not.toHaveBeenCalledWith(EPICS);
	});
});

describe('starting the design system on the design page (S-1045)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const posted: unknown[] = [];
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		posted.length = 0;
		followed.kinds = [];
		followed.of = {};
		document.body.innerHTML = '';
	});

	const INIT = {
		tokens: TOKENS,
		guidance: GUIDANCE,
		topics: ['design'],
		committed: false
	};

	/** Serves the design system current holds, a board that can write or not, and design.init. */
	function serve(writable: boolean, init: () => unknown = () => answer({ data: INIT })) {
		let current: DesignSystem = without;
		api.mockImplementation(async (url: string, opts?: RequestInit) => {
			if (url === '/api/actions' && opts?.method === 'POST') {
				posted.push(JSON.parse(String(opts.body)));
				const r = await init();
				if ((r as { ok: boolean }).ok) current = withSystem;
				return r;
			}
			if (url === '/api/design') return answer(current);
			if (url === guidanceUrl) return answer(guidanceDoc);
			if (url === PROPOSALS || url === EPICS) return answer([]);
			if (url === BOARD) return answer({ ...baselineFlow, writable });
			return answer({ error: `unexpected ${url}` }, 404);
		});
	}
	const q = (testid: string) => document.querySelector(`[data-testid="${testid}"]`);
	const start = () =>
		[...document.querySelectorAll<HTMLButtonElement>('[data-testid="action-button"]')].find(
			(b) => b.textContent === 'Start the design system'
		);
	const show = async () => {
		c = mount(DesignPage, { target: document.body });
		await settle();
	};
	const designReads = () => api.mock.calls.filter(([url]) => url === '/api/design').length;

	it('offers Start the design system, naming no command, while the dashboard can write', async () => {
		serve(true);
		await show();
		const none = q('no-design-system')!;
		expect(none.querySelector('[data-testid="design-start"]')).not.toBeNull();
		expect(start()).toBeDefined();
		expect(none.textContent).not.toContain('flai design init');
	});

	it('offers no button while the dashboard cannot write', async () => {
		serve(false);
		await show();
		expect(q('no-design-system')).not.toBeNull();
		expect(start()).toBeUndefined();
	});

	it('posts design.init to /api/actions, then reads the design system again and shows it', async () => {
		serve(true);
		await show();
		const before = designReads();
		start()!.click();
		await settle();
		expect(posted).toEqual([{ method: 'design.init', params: {}, request_id: expect.any(String) }]);
		expect(designReads()).toBeGreaterThan(before);
		expect(q('no-design-system')).toBeNull();
		expect(q('token-sheet')).not.toBeNull();
		expect(q('design-guidance')!.textContent).toContain('one action per view');
	});

	it("keeps the button and shows flai's refusal when the project has a design system already", async () => {
		const refused = 'the project already has a token file';
		serve(true, () => answer({ error: refused }, 409));
		await show();
		const before = designReads();
		start()!.click();
		await settle();
		expect(q('action-failed')!.textContent).toContain(refused);
		expect(designReads()).toBe(before);
		expect(q('no-design-system')).not.toBeNull();
	});
});
