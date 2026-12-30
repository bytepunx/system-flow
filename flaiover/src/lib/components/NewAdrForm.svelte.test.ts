import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import NewAdrForm from './NewAdrForm.svelte';
import { projectState, resetForTests } from '$lib/project.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

const settle = async () => {
	for (let i = 0; i < 6; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const ok = (body: unknown) => ({ ok: true, statusText: 'OK', json: async () => body });
const TEMPLATE = '## Context\n\n## Decision\n\n## Consequences\n\n## Alternatives considered\n';

function backend(
	create: (body: Record<string, unknown>) => unknown = () =>
		ok({ id: 'ADR-0027', path: 'design/adrs/0027-x.md' })
) {
	api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
		if (url === '/api/adrs/template') return ok({ body: TEMPLATE });
		if (url === '/api/docs/adrs')
			return ok([
				{ id: 'ADR-0000', title: 'Template', status: 'template' },
				{ id: 'ADR-0007', title: 'SvelteKit SPA', status: 'accepted' },
				{ id: 'ADR-0018', title: 'Dashboard token', status: 'accepted' }
			]);
		if (url === '/api/adrs' && init?.method === 'POST') return create(JSON.parse(init.body!));
		throw new Error('unexpected ' + url);
	});
}
const q = <T extends HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`)!;
const type = (el: HTMLInputElement | HTMLTextAreaElement, value: string) => {
	el.value = value;
	el.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
};
/** Each ID link inside an element: its ID, where it leads, and the tab it opens in (S-1084). */
const leads = (el: Element) =>
	[...el.querySelectorAll<HTMLAnchorElement>('a[data-id]')].map((a) => [
		a.dataset.id,
		a.getAttribute('href'),
		a.getAttribute('target')
	]);
const STORY = ['S-0042', '/items/S-0042', '_blank'];
const box = (group: string, id: string) =>
	q(group).querySelector<HTMLInputElement>(`input[value="${id}"]`)!;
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
const submit = async () => {
	q<HTMLFormElement>('new-adr').dispatchEvent(
		new Event('submit', { bubbles: true, cancelable: true })
	);
	await settle();
};

describe('NewAdrForm', () => {
	let c: ReturnType<typeof mount> | undefined;
	beforeEach(() => {
		vi.stubGlobal('localStorage', fakeStorage());
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		document.body.innerHTML = '';
		vi.unstubAllGlobals();
	});

	it('starts from the template’s sections, proposed, with no front matter and no template to pick', async () => {
		backend();
		c = mount(NewAdrForm, { target: document.body, props: { oncreated: vi.fn() } });
		await settle();
		expect(q<HTMLTextAreaElement>('body').value).toBe(TEMPLATE);
		expect(document.body.textContent).not.toContain('---');
		expect(button().textContent).toContain('Record as proposed');
		expect(button().disabled).toBe(true); // no title yet
		const ids = [...q('supersedes').querySelectorAll('input')].map(
			(i) => (i as HTMLInputElement).value
		);
		expect(ids).toEqual(['ADR-0007', 'ADR-0018']);
		expect(q('preview').innerHTML).toContain('<h2');
	});

	it('sends the title, the status, the chain, and the markdown, and hands the new path on', async () => {
		let sent: Record<string, unknown> | undefined;
		backend((body) => {
			sent = body;
			return ok({ id: 'ADR-0027', path: 'design/adrs/0027-one-token-per-project.md' });
		});
		const oncreated = vi.fn();
		c = mount(NewAdrForm, { target: document.body, props: { oncreated } });
		await settle();
		type(q<HTMLInputElement>('title'), 'One token per project');
		document.querySelector<HTMLInputElement>('input[type=radio][value=accepted]')!.click();
		box('supersedes', 'ADR-0007').click();
		box('refines', 'ADR-0018').click();
		type(q<HTMLTextAreaElement>('body'), '## Context\nc\n\n## Decision\nd\n');
		flushSync();
		expect(button().textContent).toContain('Record as accepted');
		await submit();
		expect(sent).toEqual({
			title: 'One token per project',
			status: 'accepted',
			supersedes: ['ADR-0007'],
			refines: ['ADR-0018'],
			body: '## Context\nc\n\n## Decision\nd\n'
		});
		expect(oncreated).toHaveBeenCalledWith('design/adrs/0027-one-token-per-project.md', 'ADR-0027');
	});

	it('will not record an ADR that both supersedes and refines the same decision', async () => {
		backend();
		c = mount(NewAdrForm, { target: document.body, props: { oncreated: vi.fn() } });
		await settle();
		type(q<HTMLInputElement>('title'), 'X');
		box('supersedes', 'ADR-0007').click();
		box('refines', 'ADR-0007').click();
		flushSync();
		expect(q('both').textContent).toContain('ADR-0007 cannot be both');
		expect(button().disabled).toBe(true);
	});

	describe('links to the ADRs it names (S-1053)', () => {
		const adrLinks = (root: HTMLElement) =>
			[...root.querySelectorAll<HTMLAnchorElement>('a[data-testid="adr-link"]')].map((a) => [
				a.textContent,
				a.getAttribute('href'),
				a.getAttribute('target'),
				a.getAttribute('rel')
			]);

		afterEach(() => {
			resetForTests();
		});

		it('links each ADR in both pickers, opening it in a new tab, its title as text', async () => {
			backend();
			c = mount(NewAdrForm, { target: document.body, props: { oncreated: vi.fn() } });
			await settle();
			for (const group of ['supersedes', 'refines']) {
				expect(adrLinks(q(group))).toEqual([
					['ADR-0007', '/go/ADR-0007', '_blank', 'noopener'],
					['ADR-0018', '/go/ADR-0018', '_blank', 'noopener']
				]);
				const label = box(group, 'ADR-0007').closest('label')!;
				expect(label.textContent).toContain('SvelteKit SPA');
				expect(label.querySelectorAll('a')).toHaveLength(1);
			}
		});

		it('adds the project this tab views to the link', async () => {
			projectState.current = 'alpha';
			backend();
			c = mount(NewAdrForm, { target: document.body, props: { oncreated: vi.fn() } });
			await settle();
			expect(adrLinks(q('supersedes'))[0][1]).toBe('/go/ADR-0007?project=alpha');
		});

		it('leaves the box as it is when its link is clicked', async () => {
			backend();
			c = mount(NewAdrForm, { target: document.body, props: { oncreated: vi.fn() } });
			await settle();
			const link = (group: string) =>
				box(group, 'ADR-0007').closest('label')!.querySelector<HTMLAnchorElement>('a')!;
			// the click is not prevented, by the form or the test: the box keeps its state because a
			// click on a link in a label does not activate the label's control
			const clicked: boolean[] = [];
			const watch = (e: Event) => clicked.push(e.defaultPrevented);
			document.addEventListener('click', watch);
			link('supersedes').click();
			flushSync();
			expect(box('supersedes', 'ADR-0007').checked).toBe(false);
			box('refines', 'ADR-0007').click();
			flushSync();
			link('refines').click();
			flushSync();
			expect(box('refines', 'ADR-0007').checked).toBe(true);
			document.removeEventListener('click', watch);
			expect(clicked[0]).toBe(false);
		});

		it('links the ADRs of the line that refuses one both superseded and refined, in a new tab', async () => {
			backend();
			c = mount(NewAdrForm, { target: document.body, props: { oncreated: vi.fn() } });
			await settle();
			for (const id of ['ADR-0007', 'ADR-0018']) {
				box('supersedes', id).click();
				box('refines', id).click();
			}
			flushSync();
			expect(q('both').textContent).toContain('ADR-0007, ADR-0018 cannot be both superseded');
			expect(adrLinks(q('both'))).toEqual([
				['ADR-0007', '/go/ADR-0007', '_blank', 'noopener'],
				['ADR-0018', '/go/ADR-0018', '_blank', 'noopener']
			]);
		});
	});

	it('shows a refusal with its findings and keeps the text', async () => {
		backend(() => ({
			ok: false,
			statusText: 'Unprocessable',
			json: async () => ({
				error: 'flai check has 1 finding(s) with this ADR; nothing was created',
				findings: [
					{
						level: 'warning',
						rule: 'adr.index',
						path: 'design/adrs/README.md',
						line: 9,
						message: 'the row links to a file that is not there'
					}
				]
			})
		}));
		const oncreated = vi.fn();
		c = mount(NewAdrForm, { target: document.body, props: { oncreated } });
		await settle();
		type(q<HTMLInputElement>('title'), 'Refused');
		type(q<HTMLTextAreaElement>('body'), '## Context\nmine\n');
		await submit();
		expect(q('refusal').textContent).toContain('nothing was created');
		expect(q('refusal').textContent).toContain(
			'design/adrs/README.md:9: warning: adr.index: the row links to a file that is not there'
		);
		expect(q<HTMLTextAreaElement>('body').value).toBe('## Context\nmine\n');
		expect(oncreated).not.toHaveBeenCalled();
	});

	// S-0871: what is typed is kept in the browser until flai records the ADR
	describe('the draft it keeps', () => {
		const remount = async (oncreated = vi.fn()) => {
			if (c) unmount(c);
			document.body.innerHTML = '';
			c = mount(NewAdrForm, { target: document.body, props: { oncreated } });
			await settle();
		};

		it('keeps every typed field across an unmount and a remount', async () => {
			backend();
			await remount();
			expect(has('adr-restored')).toBe(false);
			type(q<HTMLInputElement>('title'), 'Typed before a reload');
			document.querySelector<HTMLInputElement>('input[type=radio][value=accepted]')!.click();
			box('supersedes', 'ADR-0007').click();
			box('refines', 'ADR-0018').click();
			type(q<HTMLTextAreaElement>('body'), '## Context\nMine.\n');
			flushSync();
			await remount();
			expect(has('adr-restored')).toBe(true);
			expect(q<HTMLInputElement>('title').value).toBe('Typed before a reload');
			expect(document.querySelector<HTMLInputElement>('input[value=accepted]')!.checked).toBe(true);
			expect(box('supersedes', 'ADR-0007').checked).toBe(true);
			expect(box('refines', 'ADR-0018').checked).toBe(true);
			expect(q<HTMLTextAreaElement>('body').value).toBe('## Context\nMine.\n');
		});

		it('keeps nothing while every field is as the form filled it', async () => {
			backend();
			await remount();
			await remount();
			expect(has('adr-restored')).toBe(false);
			expect(q<HTMLTextAreaElement>('body').value).toBe(TEMPLATE);
		});

		it('does not write the template over a kept body, and fills a draft that holds none', async () => {
			backend();
			await remount();
			type(q<HTMLTextAreaElement>('body'), '## Context\nKept.\n');
			await remount();
			expect(q<HTMLTextAreaElement>('body').value).toBe('## Context\nKept.\n');

			type(q<HTMLTextAreaElement>('body'), TEMPLATE);
			type(q<HTMLInputElement>('title'), 'Only a title');
			await remount();
			expect(q<HTMLInputElement>('title').value).toBe('Only a title');
			expect(q<HTMLTextAreaElement>('body').value).toBe(TEMPLATE);
		});

		it('discards a restored draft and starts again from the template', async () => {
			backend();
			await remount();
			type(q<HTMLInputElement>('title'), 'Thrown away');
			box('supersedes', 'ADR-0007').click();
			type(q<HTMLTextAreaElement>('body'), '## Context\nGone.\n');
			flushSync();
			await remount();
			q<HTMLButtonElement>('adr-discard').click();
			flushSync();
			expect(has('adr-restored')).toBe(false);
			expect(q<HTMLInputElement>('title').value).toBe('');
			expect(box('supersedes', 'ADR-0007').checked).toBe(false);
			expect(q<HTMLTextAreaElement>('body').value).toBe(TEMPLATE);
			await remount();
			expect(has('adr-restored')).toBe(false);
		});

		it('drops the draft once flai has recorded the ADR', async () => {
			const oncreated = vi.fn();
			backend();
			await remount(oncreated);
			type(q<HTMLInputElement>('title'), 'Recorded');
			type(q<HTMLTextAreaElement>('body'), '## Context\nRecorded.\n');
			await submit();
			expect(oncreated).toHaveBeenCalledWith('design/adrs/0027-x.md', 'ADR-0027');
			await remount();
			expect(has('adr-restored')).toBe(false);
			expect(q<HTMLInputElement>('title').value).toBe('');
			expect(q<HTMLTextAreaElement>('body').value).toBe(TEMPLATE);
		});
	});

	describe('the IDs flai names (S-1084)', () => {
		const refuse = async (body: unknown) => {
			backend(() => ({ ok: false, statusText: 'Unprocessable', json: async () => body }));
			c = mount(NewAdrForm, { target: document.body, props: { oncreated: vi.fn() } });
			await settle();
			type(q<HTMLInputElement>('title'), 'Refused');
			await submit();
		};

		it("links them in a refusal and in a finding's message, in a new tab, and keeps the title", async () => {
			const finding = { level: 'warning', rule: 'adr.links', line: 9 };
			await refuse({
				error: 'S-0042 is recording an ADR',
				findings: [
					{ ...finding, path: 'design/adrs/README.md', message: 'refines ADR-0007 twice' },
					{ ...finding, path: 'wip/threads/TH-0007-x.md', message: 'needs a title' }
				]
			});
			const why = q('refusal').querySelector('p')!;
			expect(why.textContent).toBe('S-0042 is recording an ADR');
			expect(leads(why)).toEqual([STORY]);
			const [named, plain] = [...q('refusal').querySelectorAll('li')];
			expect(named.textContent).toBe(
				'design/adrs/README.md:9: warning: adr.links: refines ADR-0007 twice'
			);
			expect(leads(named)).toEqual([['ADR-0007', '/go/ADR-0007', '_blank']]);
			// the ID in the path is no link
			expect(plain.textContent).toBe(
				'wip/threads/TH-0007-x.md:9: warning: adr.links: needs a title'
			);
			expect(leads(plain)).toEqual([]);
			expect(q<HTMLInputElement>('title').value).toBe('Refused');
		});

		it('draws a refusal with no findings and no ID as before, with no link', async () => {
			await refuse({ error: 'the folder is read-only' });
			expect(q('refusal').querySelector('p')!.textContent).toBe('the folder is read-only');
			expect(q('refusal').querySelector('ul')).toBeNull();
			expect(q('refusal').querySelector('a')).toBeNull();
		});
	});
});
