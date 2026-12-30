import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import PromptEditor, { type Prompt } from './PromptEditor.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

const FRONT = '---\ntitle: Assistant\nupdated: 2026-12-12\nstatus: active\n---\n';
const BASELINE = '\n# Assistant\n\nYou are the assistant.\n\n';
const MARKER = '<!-- system-flow:end-of-baseline -->';
const PROMPT: Prompt = {
	path: 'design/workflows/roles/assistant.md',
	frontMatter: FRONT,
	baseline: BASELINE,
	additions: '## Project additions\n\n- Be brief.\n',
	hash: 'h1',
	editable: true,
	enable: 'flai serve enable settings'
};

const settle = async () => {
	for (let i = 0; i < 6; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const json = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: String(status),
	json: async () => body
});
type Reply = ReturnType<typeof json>;

/** Route the mocked api: GET the prompt, PUT the save, POST the lint of what is sent. */
function backend(
	prompt: Prompt,
	put: (body: { additions: string; hash: string }) => Reply = () => json({}),
	lint: (content: string) => Reply = () => json({ findings: [] })
) {
	api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
		if (url.startsWith('/api/docs/lint')) return lint(JSON.parse(init!.body!).content);
		if (url === '/api/assistant/prompt' && init?.method === 'PUT')
			return put(JSON.parse(init.body!));
		if (url === '/api/assistant/prompt') return json(prompt);
		if (url === '/api/host') return json({ host_enabled: true });
		return json({});
	});
}
const q = <T extends Element>(id: string) => document.querySelector<T>(`[data-testid="${id}"]`);
const labels = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent!.trim());
const box = () => q<HTMLTextAreaElement>('prompt-editor-additions')!;
const saveButton = () => q<HTMLButtonElement>('prompt-editor-save')!;
/** Each ID link inside an element: its ID, where it leads, and the tab it opens in (S-1084). */
const leads = (el: Element) =>
	[...el.querySelectorAll<HTMLAnchorElement>('a[data-id]')].map((a) => [
		a.dataset.id,
		a.getAttribute('href'),
		a.getAttribute('target')
	]);
const STORY = ['S-0042', '/items/S-0042', '_blank'];
function type(value: string) {
	box().value = value;
	box().dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
}

describe('PromptEditor', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		vi.useRealTimers();
		document.body.innerHTML = '';
	});

	it("reads the prompt, shows the baseline read-only, and saves only the project's text", async () => {
		const sent: { additions: string; hash: string }[] = [];
		backend(PROMPT, (body) => {
			sent.push(body);
			return json({
				...PROMPT,
				additions: body.additions,
				hash: 'h2',
				committed: true,
				commit: 'abc1234'
			});
		});
		const onsaved = vi.fn();
		c = mount(PromptEditor, { target: document.body, props: { onsaved } });
		await settle();
		const baseline = q<HTMLElement>('prompt-editor-baseline')!;
		expect(baseline.tagName).toBe('PRE');
		expect(baseline.textContent).toBe('# Assistant\n\nYou are the assistant.');
		expect(document.body.textContent).toContain("flai's baseline, read-only");
		expect(box().value).toBe(PROMPT.additions);
		expect(saveButton().disabled).toBe(true); // nothing changed yet
		type('## Project additions\n\n- Be very brief.\n');
		expect(saveButton().disabled).toBe(false);
		saveButton().click();
		await settle();
		expect(sent).toEqual([{ additions: '## Project additions\n\n- Be very brief.\n', hash: 'h1' }]);
		expect(q('prompt-editor-notice')!.textContent).toContain('committed as abc1234');
		expect(onsaved).toHaveBeenCalledWith(expect.objectContaining({ hash: 'h2' }));
		expect(saveButton().disabled).toBe(true);
	});

	it('disables the editor and Save while the settings host action is off, naming no command', async () => {
		backend({ ...PROMPT, editable: false });
		c = mount(PromptEditor, {
			target: document.body,
			props: { prompt: { ...PROMPT, editable: false } }
		});
		await settle();
		expect(box().disabled).toBe(true);
		expect(saveButton().disabled).toBe(true);
		const off = q('prompt-editor-off')!.textContent!.replace(/\s+/g, ' ');
		expect(off).toContain('settings host action is off');
		expect(off).toContain('The settings host action is turned on only in a shell on the host.');
		expect(q('prompt-editor-off')!.querySelector('[data-testid="refusal-why"]')).not.toBeNull();
		expect(labels()).toEqual([]);
		expect(document.body.textContent).not.toContain('flai serve enable');
		// given its prompt, it does not read it again
		expect(api.mock.calls.some((call) => call[0] === '/api/assistant/prompt')).toBe(false);
	});

	it('lints the whole file as Save would write it and places a finding in the text', async () => {
		const lints: string[] = [];
		backend(PROMPT, undefined, (content) => {
			lints.push(content);
			return json({
				findings: content.includes('\n\n\n')
					? [
							{
								line: 15,
								rule: 'MD012',
								alias: 'no-multiple-blanks',
								message: 'Multiple consecutive blank lines'
							}
						]
					: []
			});
		});
		c = mount(PromptEditor, { target: document.body, props: { prompt: PROMPT } });
		await settle();
		expect(lints).toEqual([`${FRONT}${BASELINE}${MARKER}\n\n${PROMPT.additions}`]);
		expect(q('prompt-editor-lint')!.textContent).toContain('No findings');
		vi.useFakeTimers();
		type('## Project additions\n\n\n- Be brief.\n');
		vi.advanceTimersByTime(399);
		expect(lints).toHaveLength(1); // a pause in typing comes first
		vi.advanceTimersByTime(1);
		vi.useRealTimers();
		await settle();
		expect(lints.at(-1)).toBe(
			`${FRONT}${BASELINE}${MARKER}\n\n## Project additions\n\n\n- Be brief.\n`
		);
		// the file's line 15 is the third line of the text: 12 lines above it
		const panel = q('prompt-editor-lint')!.textContent!;
		expect(panel).toContain('line 3');
		expect(panel).toContain('MD012/no-multiple-blanks');
	});

	it('says a lint refusal beside the editor with each finding', async () => {
		backend(PROMPT, () =>
			json(
				{
					error: "flai's markdown lint refuses the text: 1 finding",
					findings: [
						{ line: 13, rule: 'MD022', message: 'Headings should be surrounded by blank lines' }
					]
				},
				422
			)
		);
		c = mount(PromptEditor, { target: document.body, props: { prompt: PROMPT } });
		await settle();
		type('## Project additions\n- Be brief.\n');
		saveButton().click();
		await settle();
		const alert = q<HTMLElement>('prompt-editor-refusal')!;
		expect(alert.getAttribute('role')).toBe('alert');
		expect(alert.textContent).toContain('markdown lint refuses');
		expect(alert.textContent).toContain(
			'line 1: MD022: Headings should be surrounded by blank lines'
		);
		expect(box().value).toBe('## Project additions\n- Be brief.\n'); // what was typed stays
	});

	it('says a stale hash was refused and loads the current version on request', async () => {
		backend({ ...PROMPT, additions: '## Project additions\n\n- Theirs.\n', hash: 'h3' }, () =>
			json(
				{ error: 'design/workflows/roles/assistant.md changed after it was loaded', hash: 'h3' },
				409
			)
		);
		c = mount(PromptEditor, { target: document.body, props: { prompt: PROMPT } });
		await settle();
		type('## Project additions\n\n- Mine.\n');
		saveButton().click();
		await settle();
		expect(q('prompt-editor-refusal')!.textContent).toContain('changed after it was loaded');
		q<HTMLButtonElement>('prompt-editor-reload')!.click();
		await settle();
		expect(box().value).toBe('## Project additions\n\n- Theirs.\n');
		expect(q('prompt-editor-refusal')).toBeNull();
	});

	it('says the gate refused a save, that settings is turned on only in a shell, and no command', async () => {
		backend(PROMPT, () =>
			json(
				{
					error: 'The settings host action is off for this project.',
					action: 'settings',
					enable: 'flai serve enable settings'
				},
				403
			)
		);
		c = mount(PromptEditor, { target: document.body, props: { prompt: PROMPT } });
		await settle();
		type('x\n');
		saveButton().click();
		await settle();
		const alert = q('prompt-editor-refusal')!;
		expect(alert.textContent).toContain('settings host action is off');
		expect(alert.querySelector('[data-testid="refusal-shell-only"]')).not.toBeNull();
		expect(labels()).toEqual([]);
		expect(document.body.textContent).not.toContain('flai serve enable');
	});

	describe('a save refused for a host action (S-1036)', () => {
		const OFF =
			'the host action "assistant" is not enabled for this project. On the host, in the project, run: flai serve enable assistant';
		const turnOn = (enabled: boolean) => ({
			method: 'settings.action',
			params: { action: 'assistant', on: true },
			label: 'Turn on assistant',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled
		});
		const save = async (body: unknown) => {
			backend(PROMPT, () => json(body, 403));
			c = mount(PromptEditor, { target: document.body, props: { prompt: PROMPT } });
			await settle();
			type('x\n');
			saveButton().click();
			await settle();
		};

		it('draws its Turn on as a button while settings is on', async () => {
			await save({ error: OFF, action: 'assistant', actions: [turnOn(true)] });
			expect(q('refusal-message')!.textContent).toBe(
				'the host action "assistant" is not enabled for this project.'
			);
			expect(labels()).toEqual(['Turn on assistant']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it("offers Upgrade flai for an older flai's refusal with only the command", async () => {
			await save({ error: OFF, enable: 'flai serve enable assistant' });
			expect(q('refusal-upgrade')).not.toBeNull();
			expect(labels()).toEqual(['Upgrade flai']);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});

		it('draws no Turn on while settings is off, but that it is turned on only in a shell', async () => {
			await save({ error: OFF, action: 'assistant', actions: [turnOn(false)] });
			expect(labels()).toEqual([]);
			expect(q('action-shell-only')!.textContent).toContain(
				'settings is turned on only in a shell'
			);
			expect(document.body.textContent).not.toContain('flai serve enable');
		});
	});

	it('says why the prompt could not be read', async () => {
		api.mockImplementation(async () =>
			json({ error: 'design/workflows/roles/assistant.md does not exist in this project' }, 404)
		);
		c = mount(PromptEditor, { target: document.body, props: {} });
		await settle();
		const alert = q<HTMLElement>('prompt-editor-load-error')!;
		expect(alert.getAttribute('role')).toBe('alert');
		expect(alert.textContent).toContain('design/workflows/roles/assistant.md does not exist');
	});

	describe('the IDs flai names (S-1084)', () => {
		const open = async (props: { prompt?: Prompt } = { prompt: PROMPT }) => {
			c = mount(PromptEditor, { target: document.body, props });
			await settle();
		};
		const save = async () => {
			type('## Project additions\n\n- Mine.\n');
			saveButton().click();
			await settle();
		};

		it("links them in a refused save and in a finding's message, in a new tab, and keeps the text", async () => {
			const findings = [
				{ line: 13, rule: 'MD013', message: 'S-0042 asks for a shorter line' },
				{ line: 14, rule: 'MD038', message: 'Spaces in code [Context: "as in S-108..."]' }
			];
			backend(PROMPT, () => json({ error: 'S-0042 holds the file', findings }, 422));
			await open();
			await save();
			const alert = q('prompt-editor-refusal')!;
			expect(alert.querySelector('p')!.textContent).toBe('S-0042 holds the file');
			expect(leads(alert.querySelector('p')!)).toEqual([STORY]);
			const [named, cut] = [...alert.querySelectorAll('li')];
			expect(named.textContent).toBe('line 1: MD013: S-0042 asks for a shorter line');
			expect(leads(named)).toEqual([STORY]);
			expect(cut.textContent).toBe('line 2: MD038: Spaces in code [Context: "as in S-108..."]');
			expect(leads(cut)).toEqual([]);
			expect(box().value).toBe('## Project additions\n\n- Mine.\n');
		});

		it('draws a refusal with no findings and no ID as before, with no link', async () => {
			backend(PROMPT, () => json({ error: 'the file is locked' }, 400));
			await open();
			await save();
			const alert = q('prompt-editor-refusal')!;
			expect(alert.textContent!.trim()).toBe('the file is locked');
			expect(alert.querySelector('ul')).toBeNull();
			expect(alert.querySelector('a')).toBeNull();
		});

		it("links them in a lint finding's message, and leaves one the lint cut as text", async () => {
			backend(PROMPT, undefined, () =>
				json({
					findings: [
						{ line: 13, rule: 'MD013', message: 'S-0042 asks for a shorter line' },
						{ line: 14, rule: 'MD038', message: 'Spaces in code [Context: "as in S-108..."]' }
					]
				})
			);
			await open();
			const [named, cut] = [...q('prompt-editor-lint')!.querySelectorAll('li')];
			expect(named.lastElementChild!.textContent).toBe('S-0042 asks for a shorter line');
			expect(leads(named.lastElementChild!)).toEqual([STORY]);
			expect(cut.lastElementChild!.textContent).toBe('Spaces in code [Context: "as in S-108..."]');
			expect(leads(cut)).toEqual([]);
		});

		it('links them in why the prompt could not be linted', async () => {
			backend(PROMPT, undefined, () => json({ error: 'S-0042 broke the lint' }, 500));
			await open();
			const said = q('prompt-editor-lint')!.querySelector('p')!;
			expect(said.textContent).toBe('Could not lint: S-0042 broke the lint');
			expect(leads(said)).toEqual([STORY]);
		});

		it('links them in why the prompt could not be read', async () => {
			api.mockImplementation(async () => json({ error: 'S-0042 moved the file' }, 404));
			await open({});
			const alert = q('prompt-editor-load-error')!;
			expect(alert.textContent!.trim()).toBe(
				"Could not read the assistant's prompt: S-0042 moved the file"
			);
			expect(leads(alert)).toEqual([STORY]);
		});

		it('links them in why a saved prompt was not committed', async () => {
			backend(PROMPT, ({ additions }) =>
				json({ ...PROMPT, additions, committed: false, commit_error: 'S-0042 is merging' })
			);
			await open();
			await save();
			const notice = q('prompt-editor-notice')!;
			expect(notice.textContent!.trim()).toBe('Saved, not committed: S-0042 is merging');
			expect(leads(notice)).toEqual([STORY]);
		});

		it('reads a committed save as before, with no link', async () => {
			backend(PROMPT, ({ additions }) =>
				json({ ...PROMPT, additions, committed: true, commit: 'abc1234' })
			);
			await open();
			await save();
			const notice = q('prompt-editor-notice')!;
			expect(notice.textContent!.trim()).toBe('Saved and committed as abc1234.');
			expect(notice.querySelector('a')).toBeNull();
		});
	});
});
