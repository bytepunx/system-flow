import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import NewItemForm from './NewItemForm.svelte';
import { baselineFlow, renamedFlow, testingFlow } from '$lib/lanes.fixture';
import type { Flow } from '$lib/lanes';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, p?: { id: string }) => route.replace('[id]', p?.id ?? '')
}));

const settle = async () => {
	for (let i = 0; i < 6; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const ok = (body: unknown) => ({ ok: true, statusText: 'OK', json: async () => body });
const STORY_BODY = '## Goal\n\n## Acceptance criteria\n- [ ]\n\n## Tasks\n\n## Notes\n';
const EPIC_BODY = '## Outcome\n\n## Stories\n\n## Notes\n';
const EPICS = [
	{ id: 'E-0001', title: 'Standard', status: 'done', archived: false },
	{ id: 'E-0006', title: 'Workbench', status: 'ready', archived: false },
	{ id: 'E-0004', title: 'Documentation', status: 'backlog', archived: false }
];
// What GET /api/paths answers to any prefix (S-0872).
const PATHS = {
	prefix: 'flai/c',
	entries: [{ path: 'flai/cmd/', dir: true }],
	truncated: false
};

function backend(
	create: (body: Record<string, unknown>) => unknown = () => ok({ item: { id: 'S-0099' } }),
	move: (id: string, to: string) => unknown = (id, to) => ok({ id, status: to }),
	flow: Flow = baselineFlow,
	epics: unknown[] = EPICS
) {
	api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
		if (url === '/api/board') return ok(flow);
		if (url.startsWith('/api/paths?')) return ok(PATHS);
		const moving = url.match(/^\/api\/items\/([^/]+)\/move$/);
		if (moving) return move(moving[1], JSON.parse(init!.body!).to);
		if (url.startsWith('/api/items/template'))
			return ok({ body: url.endsWith('epic') ? EPIC_BODY : STORY_BODY });
		if (url.startsWith('/api/items?')) return ok(epics);
		if (url === '/api/items' && init?.method === 'POST') return create(JSON.parse(init.body!));
		throw new Error('unexpected ' + url);
	});
}
const q = <T extends HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`)!;
const type = (el: HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement, value: string) => {
	el.value = value;
	el.dispatchEvent(
		new Event(el instanceof HTMLSelectElement ? 'change' : 'input', { bubbles: true })
	);
	flushSync();
};
const button = () => document.querySelector<HTMLButtonElement>('form button')!;
const has = (id: string) => document.querySelector(`[data-testid="${id}"]`) !== null;
// jsdom's localStorage is shared by every test; each test keeps its drafts in a store of its own
function fakeStorage() {
	const data = new Map<string, string>();
	return {
		getItem: (k: string) => data.get(k) ?? null,
		setItem: (k: string, v: string) => void data.set(k, v),
		removeItem: (k: string) => void data.delete(k),
		clear: () => data.clear()
	};
}

describe('NewItemForm', () => {
	let c: ReturnType<typeof mount> | undefined;
	// jsdom lays nothing out and has no scrollIntoView; record what the form asks to be scrolled to
	const scrolled: Element[] = [];
	const scrollIntoView = Element.prototype.scrollIntoView;
	beforeEach(() => {
		vi.stubGlobal('localStorage', fakeStorage());
		scrolled.length = 0;
		Element.prototype.scrollIntoView = function (this: Element) {
			scrolled.push(this);
		};
	});
	afterEach(() => {
		Element.prototype.scrollIntoView = scrollIntoView;
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
		vi.unstubAllGlobals();
	});

	it('starts from the template’s sections, shows no front matter, and offers open epics only', async () => {
		backend();
		c = mount(NewItemForm, { target: document.body, props: { oncreated: vi.fn() } });
		await settle();
		expect(q<HTMLTextAreaElement>('body').value).toBe(STORY_BODY);
		expect(document.body.textContent).not.toContain('---');
		expect(document.querySelectorAll('input[name], textarea[name]')).toHaveLength(0);
		const options = [...q<HTMLSelectElement>('parent').options].map((o) => o.value);
		expect(options).toEqual(['', 'E-0006', 'E-0004']);
		expect(q('preview').innerHTML).toContain('<h2');
	});

	it('says what each nature means, release consequence included', async () => {
		backend();
		c = mount(NewItemForm, { target: document.body, props: { oncreated: vi.fn() } });
		await settle();
		expect(q('meaning').textContent).toContain('feature: New capability');
		type(q<HTMLSelectElement>('nature'), 'research');
		expect(q('meaning').textContent).toContain('no release');
		expect([...q<HTMLSelectElement>('nature').options].map((o) => o.value)).toEqual([
			'feature',
			'improvement',
			'remediation',
			'research',
			'experiment'
		]);
	});

	it('needs only a title and a body; a story needs no epic (S-0092), an epic needs no parent and gets its own sections', async () => {
		backend();
		c = mount(NewItemForm, { target: document.body, props: { oncreated: vi.fn() } });
		await settle();
		expect(button().disabled).toBe(true);
		type(q<HTMLInputElement>('title'), 'Created from the board');
		expect(button().disabled).toBe(false); // no epic chosen, and none is needed
		expect(q<HTMLSelectElement>('parent').value).toBe('');
		type(q<HTMLSelectElement>('parent'), 'E-0006');
		expect(button().disabled).toBe(false);

		document.querySelector<HTMLInputElement>('input[type=radio][value=epic]')!.click();
		await settle();
		expect(document.querySelector('[data-testid="parent"]')).toBeNull();
		expect(q<HTMLTextAreaElement>('body').value).toBe(EPIC_BODY);
		expect(button().textContent).toContain('Create epic');
		expect(button().disabled).toBe(false);
	});

	it('creates a story with no epic when "No epic" stays chosen', async () => {
		let sent: Record<string, unknown> | undefined;
		backend((body) => {
			sent = body;
			return ok({ item: { id: 'S-0099' } });
		});
		const oncreated = vi.fn();
		c = mount(NewItemForm, { target: document.body, props: { oncreated } });
		await settle();
		type(q<HTMLInputElement>('title'), 'Standalone');
		expect(q<HTMLSelectElement>('parent').value).toBe('');
		q<HTMLFormElement>('new-item').dispatchEvent(
			new Event('submit', { bubbles: true, cancelable: true })
		);
		await settle();
		expect(sent?.parent).toBe('');
		expect(oncreated).toHaveBeenCalledWith('S-0099');
	});

	it("starts as the item page's New link asks: its type, and a story under its epic (S-0171)", async () => {
		let sent: Record<string, unknown> | undefined;
		backend((body) => {
			sent = body;
			return ok({ item: { id: 'S-0099' } });
		});
		c = mount(NewItemForm, {
			target: document.body,
			props: { oncreated: vi.fn(), initialType: 'story', initialParent: 'E-0004' }
		});
		await settle();
		expect(q<HTMLSelectElement>('parent').value).toBe('E-0004');
		type(q<HTMLInputElement>('title'), 'Another under Documentation');
		q<HTMLFormElement>('new-item').dispatchEvent(
			new Event('submit', { bubbles: true, cancelable: true })
		);
		await settle();
		expect(sent?.type).toBe('story');
		expect(sent?.parent).toBe('E-0004');

		unmount(c);
		document.body.innerHTML = '';
		c = mount(NewItemForm, {
			target: document.body,
			props: { oncreated: vi.fn(), initialType: 'epic' }
		});
		await settle();
		expect(document.querySelector<HTMLInputElement>('input[value=epic]')!.checked).toBe(true);
		expect(q<HTMLTextAreaElement>('body').value).toBe(EPIC_BODY);
		expect(button().textContent).toContain('Create epic');
	});

	it('offers the epics open by their lane’s kind on a workflow that renames its states (I-0399)', async () => {
		backend(undefined, undefined, renamedFlow, [
			{ id: 'E-0001', title: 'Shipped', status: 'shipped', archived: false },
			{ id: 'E-0002', title: 'Dropped', status: 'dropped', archived: false },
			{ id: 'E-0003', title: 'Queued', status: 'queued', archived: false },
			{ id: 'E-0004', title: 'Underway', status: 'in-progress', archived: false }
		]);
		c = mount(NewItemForm, {
			target: document.body,
			props: { oncreated: vi.fn(), initialParent: 'E-0001' }
		});
		await settle();
		const options = [...q<HTMLSelectElement>('parent').options].map((o) => o.value);
		expect(options).toEqual(['', 'E-0003', 'E-0004']);
		expect(q<HTMLSelectElement>('parent').value).toBe('');
	});

	it('does not start under an epic that has closed since (S-0171)', async () => {
		backend();
		c = mount(NewItemForm, {
			target: document.body,
			props: { oncreated: vi.fn(), initialParent: 'E-0001' }
		});
		await settle();
		expect(q<HTMLSelectElement>('parent').value).toBe('');
	});

	it('does not replace text the designer has written when the type changes', async () => {
		backend();
		c = mount(NewItemForm, { target: document.body, props: { oncreated: vi.fn() } });
		await settle();
		type(q<HTMLTextAreaElement>('body'), '## Goal\nMine.\n');
		document.querySelector<HTMLInputElement>('input[type=radio][value=epic]')!.click();
		await settle();
		expect(q<HTMLTextAreaElement>('body').value).toBe('## Goal\nMine.\n');
	});

	it('sends the choices and the markdown, and hands the new ID on', async () => {
		let sent: Record<string, unknown> | undefined;
		backend((body) => {
			sent = body;
			return ok({ item: { id: 'S-0099' } });
		});
		const oncreated = vi.fn();
		c = mount(NewItemForm, { target: document.body, props: { oncreated } });
		await settle();
		type(q<HTMLInputElement>('title'), 'Created from the board');
		type(q<HTMLSelectElement>('parent'), 'E-0006');
		type(q<HTMLSelectElement>('nature'), 'improvement');
		type(q<HTMLInputElement>('tags'), 'dashboard, cli');
		type(q<HTMLInputElement>('touches'), 'flaiover/src');
		type(q<HTMLInputElement>('topics'), 'logging release');
		type(
			q<HTMLTextAreaElement>('body'),
			'## Goal\nG\n\n## Acceptance criteria\n- [ ] one\n\n## Tasks\n\n## Notes\n'
		);
		q<HTMLFormElement>('new-item').dispatchEvent(
			new Event('submit', { bubbles: true, cancelable: true })
		);
		await settle();
		expect(sent).toEqual({
			type: 'story',
			title: 'Created from the board',
			nature: 'improvement',
			parent: 'E-0006',
			tags: ['dashboard', 'cli'],
			topics: ['logging', 'release'],
			touches: ['flaiover/src'],
			body: '## Goal\nG\n\n## Acceptance criteria\n- [ ] one\n\n## Tasks\n\n## Notes\n'
		});
		expect(oncreated).toHaveBeenCalledWith('S-0099');
	});

	it('lists the paths that complete what is typed in touches, and sends the one taken (S-0872)', async () => {
		let sent: Record<string, unknown> | undefined;
		backend((body) => {
			sent = body;
			return ok({ item: { id: 'S-0099' } });
		});
		c = mount(NewItemForm, { target: document.body, props: { oncreated: vi.fn() } });
		await settle();
		type(q<HTMLInputElement>('title'), 'Completed paths');
		const touches = q<HTMLInputElement>('touches');
		expect(touches.placeholder).toBe('flaiover/src flai/cmd');
		touches.focus();
		type(touches, 'flai/c');
		await new Promise((r) => setTimeout(r, 200));
		await settle();
		expect(api).toHaveBeenCalledWith('/api/paths?prefix=flai%2Fc');
		const option = document.querySelector<HTMLElement>('[role="option"]')!;
		expect(option.textContent!.trim()).toBe('flai/cmd/');
		option.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }));
		flushSync();
		expect(touches.value).toBe('flai/cmd/');
		q<HTMLFormElement>('new-item').dispatchEvent(
			new Event('submit', { bubbles: true, cancelable: true })
		);
		await settle();
		expect(sent?.touches).toEqual(['flai/cmd/']);
	});

	it('shows a refusal with its findings and keeps the text', async () => {
		backend(() => ({
			ok: false,
			statusText: 'Unprocessable',
			json: async () => ({
				error: 'flai check has 1 finding(s) with this story; nothing was created',
				findings: [
					{
						level: 'warning',
						rule: 'item.heading',
						path: 'wip/x.md',
						line: 1,
						message: 'body is missing the "## Notes" section'
					},
					{
						level: 'warning',
						rule: 'markdown.MD007',
						path: 'wip/x.md',
						line: 23,
						message: 'MD007/ul-indent Unordered list indentation [Expected: 0; Actual: 1]'
					}
				]
			})
		}));
		const oncreated = vi.fn();
		c = mount(NewItemForm, { target: document.body, props: { oncreated } });
		await settle();
		type(q<HTMLInputElement>('title'), 'Refused');
		type(q<HTMLSelectElement>('parent'), 'E-0006');
		type(q<HTMLTextAreaElement>('body'), '## Goal\nNo notes.\n');
		q<HTMLFormElement>('new-item').dispatchEvent(
			new Event('submit', { bubbles: true, cancelable: true })
		);
		await settle();
		const refusal = q('refusal').textContent!;
		expect(refusal).toContain('nothing was created');
		expect(refusal).toContain('item.heading');
		expect(refusal).toContain('missing the "## Notes" section');
		// each finding as the CLI prints it, so a lint finding names its line (S-0240)
		expect(refusal).toContain(
			'wip/x.md:23: warning: markdown.MD007: MD007/ul-indent Unordered list indentation [Expected: 0; Actual: 1]'
		);
		expect(q<HTMLTextAreaElement>('body').value).toBe('## Goal\nNo notes.\n');
		expect(q<HTMLInputElement>('title').value).toBe('Refused');
		expect(oncreated).not.toHaveBeenCalled();
	});

	// I-0263: the refusal is drawn below the body and its preview, under the fold of a long body,
	// so a submit from the title with Enter saw nothing change and the form looked hung
	it('scrolls to and focuses a refusal, and marks the Create button refused until the text changes', async () => {
		backend(() => ({
			ok: false,
			statusText: 'Unprocessable',
			json: async () => ({
				error: 'flai check has 1 finding(s) with this epic; nothing was created',
				findings: [
					{
						level: 'warning',
						rule: 'markdown.MD034',
						path: 'wip/x.md',
						line: 3,
						message: 'MD034/no-bare-urls Bare URL used'
					}
				]
			})
		}));
		c = mount(NewItemForm, {
			target: document.body,
			props: { oncreated: vi.fn(), initialType: 'epic' }
		});
		await settle();
		type(q<HTMLInputElement>('title'), 'Refused epic');
		type(q<HTMLTextAreaElement>('body'), '## Outcome\nSee https://example.com\n');
		expect(button().textContent!.trim()).toBe('Create epic');
		const submit = async () => {
			q<HTMLFormElement>('new-item').dispatchEvent(
				new Event('submit', { bubbles: true, cancelable: true })
			);
			await settle();
		};
		await submit();
		const refusal = q('refusal');
		expect(scrolled).toEqual([refusal]);
		expect(document.activeElement).toBe(refusal);
		expect(button().textContent!.trim()).toBe('Refused: fix it and create epic again');
		expect(button().dataset.refused).toBe('true');
		expect(button().getAttribute('aria-describedby')).toBe(refusal.id);
		expect(button().disabled).toBe(false);

		// the same refusal again is scrolled to and focused again
		q<HTMLInputElement>('title').focus();
		await submit();
		expect(scrolled).toHaveLength(2);
		expect(document.activeElement).toBe(q('refusal'));

		// a change to the text clears the mark; the findings stay until the next submit
		type(q<HTMLTextAreaElement>('body'), '## Outcome\nSee <https://example.com>\n');
		expect(button().textContent!.trim()).toBe('Create epic');
		expect(button().dataset.refused).toBeUndefined();
		expect(button().hasAttribute('aria-describedby')).toBe(false);
		expect(q('refusal').textContent).toContain('markdown.MD034');
	});

	// S-0103: a story's agent over the project's default, of which only what is typed is sent
	it("shows the project's default agent and sends only the story's overrides", async () => {
		let sent: Record<string, unknown> | undefined;
		backend((body) => {
			sent = body;
			return ok({ item: { id: 'S-0100' } });
		});
		const inner = api.getMockImplementation()!;
		api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) =>
			url === '/api/manifest'
				? ok({
						agent: { harness: 'claude-code', model: 'claude-opus-5-5', config: { effort: 'high' } }
					})
				: inner(url, init)
		);
		c = mount(NewItemForm, { target: document.body, props: { oncreated: vi.fn() } });
		await settle();
		expect(q('agent-default').textContent).toContain(
			'project default: claude-code, claude-opus-5-5, effort=high'
		);
		expect(q<HTMLInputElement>('agent-model').placeholder).toBe('claude-opus-5-5');
		type(q<HTMLInputElement>('title'), 'With its own model');
		type(q<HTMLTextAreaElement>('body'), '## Goal\nG\n');
		type(q<HTMLInputElement>('agent-model'), 'claude-sonnet-5');
		type(q<HTMLTextAreaElement>('agent-config'), 'max_turns=20');
		q<HTMLFormElement>('new-item').dispatchEvent(
			new Event('submit', { bubbles: true, cancelable: true })
		);
		await settle();
		expect(sent?.agent).toEqual({ model: 'claude-sonnet-5', config: { max_turns: '20' } });

		// a config line that is not key=value is said, and nothing is sent
		sent = undefined;
		type(q<HTMLTextAreaElement>('agent-config'), 'nonsense');
		q<HTMLFormElement>('new-item').dispatchEvent(
			new Event('submit', { bubbles: true, cancelable: true })
		);
		await settle();
		expect(sent).toBeUndefined();
		expect(q('refusal').textContent).toContain('agent config: "nonsense" is not key=value');
	});

	// S-0359: the provider field shows the project's default and is sent only when typed
	it("shows the project's default provider and sends the story's only when typed", async () => {
		let sent: Record<string, unknown> | undefined;
		backend((body) => {
			sent = body;
			return ok({ item: { id: 'S-0100' } });
		});
		const inner = api.getMockImplementation()!;
		api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) =>
			url === '/api/manifest'
				? ok({ agent: { harness: 'claude-code', provider: 'litellm' } })
				: inner(url, init)
		);
		c = mount(NewItemForm, { target: document.body, props: { oncreated: vi.fn() } });
		await settle();
		expect(q<HTMLInputElement>('agent-provider').placeholder).toBe('litellm');
		expect(q('agent-default').textContent).toContain('project default: claude-code, via litellm');
		type(q<HTMLInputElement>('title'), 'With the default provider');
		type(q<HTMLTextAreaElement>('body'), '## Goal\nG\n');
		q<HTMLFormElement>('new-item').dispatchEvent(
			new Event('submit', { bubbles: true, cancelable: true })
		);
		await settle();
		expect(sent).toBeDefined();
		expect(sent).not.toHaveProperty('agent');

		type(q<HTMLInputElement>('agent-provider'), 'openrouter');
		q<HTMLFormElement>('new-item').dispatchEvent(
			new Event('submit', { bubbles: true, cancelable: true })
		);
		await settle();
		expect(sent?.agent).toEqual({ provider: 'openrouter' });
	});

	// S-0871: what is typed is kept in the browser until flai makes the item
	describe('the draft it keeps', () => {
		const remount = async (props: Record<string, unknown> = {}) => {
			if (c) unmount(c);
			document.body.innerHTML = '';
			c = mount(NewItemForm, { target: document.body, props: { oncreated: vi.fn(), ...props } });
			await settle();
		};

		it('keeps a typed title and body across an unmount and a remount', async () => {
			backend();
			await remount();
			expect(has('new-restored')).toBe(false);
			type(q<HTMLInputElement>('title'), 'Typed before a reload');
			type(q<HTMLTextAreaElement>('body'), '## Goal\nMine.\n');
			await remount();
			expect(q<HTMLInputElement>('title').value).toBe('Typed before a reload');
			expect(q<HTMLTextAreaElement>('body').value).toBe('## Goal\nMine.\n');
			expect(has('new-restored')).toBe(true);
		});

		it('keeps a path taken from the touches list (S-0872)', async () => {
			backend();
			await remount();
			type(q<HTMLInputElement>('touches'), 'flai/c');
			await new Promise((r) => setTimeout(r, 200));
			await settle();
			document
				.querySelector('[role="option"]')!
				.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }));
			flushSync();
			await remount();
			expect(q<HTMLInputElement>('touches').value).toBe('flai/cmd/');
			expect(has('new-restored')).toBe(true);
		});

		it('keeps nothing while every field is as the form filled it', async () => {
			backend();
			await remount({ initialParent: 'E-0006' });
			await remount({ initialParent: 'E-0006' });
			expect(has('new-restored')).toBe(false);
			expect(q<HTMLTextAreaElement>('body').value).toBe(STORY_BODY);
		});

		it('does not write the template over a kept body, and fills a draft that holds none', async () => {
			backend();
			await remount();
			type(q<HTMLTextAreaElement>('body'), '## Goal\nKept.\n');
			await remount();
			expect(q<HTMLTextAreaElement>('body').value).toBe('## Goal\nKept.\n');

			type(q<HTMLTextAreaElement>('body'), STORY_BODY);
			type(q<HTMLInputElement>('title'), 'Only a title');
			await remount();
			expect(q<HTMLInputElement>('title').value).toBe('Only a title');
			expect(q<HTMLTextAreaElement>('body').value).toBe(STORY_BODY);
		});

		it('takes a new link’s epic over one left alone, and keeps one the designer chose', async () => {
			backend();
			await remount({ initialParent: 'E-0004' });
			type(q<HTMLInputElement>('title'), 'Under whichever epic');
			await remount({ initialParent: 'E-0006' });
			expect(q<HTMLSelectElement>('parent').value).toBe('E-0006');
			expect(q<HTMLInputElement>('title').value).toBe('Under whichever epic');

			type(q<HTMLSelectElement>('parent'), 'E-0004');
			await remount({ initialParent: 'E-0006' });
			expect(q<HTMLSelectElement>('parent').value).toBe('E-0004');
		});

		it('discards a restored draft and starts again from the template', async () => {
			backend();
			await remount();
			type(q<HTMLInputElement>('title'), 'Thrown away');
			type(q<HTMLTextAreaElement>('body'), '## Goal\nGone.\n');
			await remount();
			q<HTMLButtonElement>('new-discard').click();
			flushSync();
			expect(has('new-restored')).toBe(false);
			expect(q<HTMLInputElement>('title').value).toBe('');
			expect(q<HTMLTextAreaElement>('body').value).toBe(STORY_BODY);
			await remount();
			expect(has('new-restored')).toBe(false);
		});

		it('drops the draft once flai has made the item', async () => {
			const oncreated = vi.fn();
			backend();
			await remount({ oncreated });
			type(q<HTMLInputElement>('title'), 'Made');
			type(q<HTMLTextAreaElement>('body'), '## Goal\nMade.\n');
			q<HTMLFormElement>('new-item').dispatchEvent(
				new Event('submit', { bubbles: true, cancelable: true })
			);
			await settle();
			expect(oncreated).toHaveBeenCalledWith('S-0099');
			await remount();
			expect(has('new-restored')).toBe(false);
			expect(q<HTMLInputElement>('title').value).toBe('');
			expect(q<HTMLTextAreaElement>('body').value).toBe(STORY_BODY);
		});
	});

	// S-0204: a closed cost of delay panel in the manifest's currency; only the inputs given are sent
	describe('the cost of delay panel', () => {
		const withCurrency = (sent: { body?: Record<string, unknown> }, currency?: string) => {
			backend((body) => {
				sent.body = body;
				return ok({ item: { id: 'S-0099' } });
			});
			const inner = api.getMockImplementation()!;
			api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) =>
				url === '/api/manifest' ? ok(currency ? { planning: { currency } } : {}) : inner(url, init)
			);
		};
		const create = async () => {
			type(q<HTMLInputElement>('title'), 'With a cost of delay');
			q<HTMLFormElement>('new-item').dispatchEvent(
				new Event('submit', { bubbles: true, cancelable: true })
			);
			await settle();
		};

		it('is closed, in the manifest’s currency, and sends the inputs given', async () => {
			const sent: { body?: Record<string, unknown> } = {};
			withCurrency(sent, 'EUR');
			c = mount(NewItemForm, { target: document.body, props: { oncreated: vi.fn() } });
			await settle();
			expect(q<HTMLDetailsElement>('cod-panel').open).toBe(false);
			expect(q('cod-panel').textContent).toContain('revenue per week, EUR');
			type(q<HTMLInputElement>('cod-revenue'), '1200');
			type(q<HTMLInputElement>('cod-time-lost'), '6h');
			expect(q('cod-summary').textContent).toBe('revenue 1,200 EUR/week · 6h lost per cycle');
			await create();
			expect(sent.body?.cost_of_delay).toEqual({
				revenue_per_week: '1200',
				time_lost_per_cycle: '6h'
			});
		});

		it('is on an epic too, in USD when the manifest names no currency, and sends nothing unset', async () => {
			const sent: { body?: Record<string, unknown> } = {};
			withCurrency(sent);
			c = mount(NewItemForm, {
				target: document.body,
				props: { oncreated: vi.fn(), initialType: 'epic' }
			});
			await settle();
			expect(q('cod-panel').textContent).toContain('penalty per week, USD');
			expect(document.querySelector('[data-testid="cod-summary"]')).toBeNull();
			await create();
			expect(sent.body?.type).toBe('epic');
			expect(sent.body && 'cost_of_delay' in sent.body).toBe(false);
		});
	});

	// S-0167: the board's lane menu opens the form on a lane, and the item is moved there once made
	describe('the lane it starts in', () => {
		const submit = async (lane?: string, flow?: Flow) => {
			const moves: string[] = [];
			backend(
				undefined,
				(id, to) => {
					moves.push(`${id}→${to}`);
					return ok({ id, status: to });
				},
				flow
			);
			const oncreated = vi.fn();
			c = mount(NewItemForm, {
				target: document.body,
				props: lane ? { oncreated, initialLane: lane } : { oncreated }
			});
			await settle();
			type(q<HTMLInputElement>('title'), 'From a lane');
			q<HTMLFormElement>('new-item').dispatchEvent(
				new Event('submit', { bubbles: true, cancelable: true })
			);
			await settle();
			return { moves, oncreated };
		};

		it('is backlog unless given, and backlog needs no move', async () => {
			const { moves, oncreated } = await submit();
			expect(q<HTMLSelectElement>('lane').value).toBe('backlog');
			expect([...q<HTMLSelectElement>('lane').options].map((o) => o.value)).toEqual([
				'backlog',
				'ready',
				'in-progress'
			]);
			expect(moves).toEqual([]);
			expect(oncreated).toHaveBeenCalledWith('S-0099');
		});

		it('moves a new item to ready, and through ready to in-progress', async () => {
			let run = await submit('ready');
			expect(run.moves).toEqual(['S-0099→ready']);
			expect(run.oncreated).toHaveBeenCalledWith('S-0099');
			unmount(c!);
			document.body.innerHTML = '';
			run = await submit('in-progress');
			expect(run.moves).toEqual(['S-0099→ready', 'S-0099→in-progress']);
			expect(run.oncreated).toHaveBeenCalledWith('S-0099');
		});

		// S-0753: the lanes and the moves are the workflow's, as the board answers them
		it("starts an item in the workflow's lanes, through its moves, and anywhere else initial", async () => {
			let run = await submit('testing', testingFlow);
			expect([...q<HTMLSelectElement>('lane').options].map((o) => o.value)).toEqual([
				'backlog',
				'ready',
				'doing',
				'testing'
			]);
			expect(run.moves).toEqual(['S-0099→ready', 'S-0099→doing', 'S-0099→testing']);
			unmount(c!);
			document.body.innerHTML = '';
			run = await submit('in-progress', testingFlow);
			expect(q<HTMLSelectElement>('lane').value).toBe('backlog');
			expect(run.moves).toEqual([]);
		});

		it('says which move was refused, links the item made, and does not make it again', async () => {
			backend(undefined, () => ({
				ok: false,
				statusText: 'Unprocessable',
				json: async () => ({ error: 'rule: a story needs an acceptance criterion' })
			}));
			const oncreated = vi.fn();
			c = mount(NewItemForm, {
				target: document.body,
				props: { oncreated, initialLane: 'in-progress' }
			});
			await settle();
			type(q<HTMLInputElement>('title'), 'Not ready');
			q<HTMLFormElement>('new-item').dispatchEvent(
				new Event('submit', { bubbles: true, cancelable: true })
			);
			await settle();
			expect(q('refusal').textContent).toContain(
				'S-0099 was created, but moving it to ready was refused: rule: a story needs an acceptance criterion'
			);
			expect(q<HTMLAnchorElement>('created').getAttribute('href')).toBe('/items/S-0099');
			expect(oncreated).not.toHaveBeenCalled();
			expect(button().disabled).toBe(true);
		});
	});
});
