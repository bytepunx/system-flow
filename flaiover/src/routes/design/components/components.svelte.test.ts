// S-0439: the Components page lists the catalogue by sub-project and folder with a filter, frames
// the picked component from its dev server's harness in light, dark, or both at a chosen width,
// sends it the theme and the component, sizes the frame from the harness, shows a harness error in
// its place, starts a stopped dev server and shows a failed start's output, offers Turn on for
// the host action, draws UpgradeNotice for a flai too old (S-1038), and asks again every minute.
// S-0440: beside the frame,
// the props panel sends the component its props, a change as a props message, keeps them in the
// URL, and shows a required prop without a value in the frame's place; the event log lists the
// calls of its function props. S-0441: the frames are sent the tried tokens, the Design page's
// unsaved edits kept in this browser, on load and on another tab's change, and again on each
// ready; the page says it shows them, and drops them on request. S-0449: a JSON prop without a
// literal default starts at its skeleton, which is sent. S-0476: the answers panel sends the
// harness the answers with every select and props message, loads them from the example chosen,
// holds back text that is not a JSON array, empties on another pick, and saves them with the
// example, never in the URL.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type {
	Component,
	ComponentAnswer,
	ComponentExample,
	ComponentProp,
	ComponentsCatalogue,
	ComponentsStatus,
	DesignSystem,
	DesignToken
} from '$lib/server/repo';
import { fromQuery, toQuery } from '$lib/explorer/controls';
import { draftKey } from '$lib/design/draft';
import { colorFromHex } from '$lib/design/tokens';
import { baselineFlow } from '$lib/lanes.fixture';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
const goto = vi.hoisted(() => vi.fn(async () => {}));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('$app/paths', () => ({ resolve: (route: string) => route }));
const where = vi.hoisted(() => ({ url: new URL('http://localhost/design/components') }));
vi.mock('$app/state', () => ({ page: where }));
const followed = vi.hoisted(() => ({ kinds: [] as string[][], f: () => {} }));
vi.mock('$lib/events', () => ({
	listen: () => () => {},
	follow: (kinds: string[], f: () => void) => {
		followed.kinds.push(kinds);
		followed.f = f;
		return () => {};
	}
}));

import ComponentsPage from './+page.svelte';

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

const HARNESS = 'http://127.0.0.1:5199/__flai/components/';
const DEV = 'http://127.0.0.1:5199';
const ENABLE = 'flai serve enable components';
const BUTTON = 'src/lib/components/Button.svelte';
const SWATCH = 'src/lib/components/design/Swatch.svelte';
const BROKEN = 'src/lib/components/Broken.svelte';
const VITE_LINES = 'vite did not answer in 60s; its last lines:\nerror: port 5199 in use';

const component = (path: string, props: ComponentProp[] = []): Component => ({
	project: 'flaiover',
	path,
	name: path.slice(path.lastIndexOf('/') + 1, -'.svelte'.length),
	props
});
const SWATCH_PROPS: ComponentProp[] = [
	{ name: 'label', kind: 'string', type: 'string', required: true },
	{ name: 'count', kind: 'number', type: 'number', default: '3', required: false },
	{ name: 'items', kind: 'array', type: 'string[]', required: false },
	{ name: 'children', kind: 'snippet', type: 'Snippet', required: false },
	{ name: 'onpick', kind: 'function', type: '(n: number) => void', required: false }
];
const LOGGED = { functions: ['onpick'], snippets: ['children'] };
const catalogue: ComponentsCatalogue = {
	projects: [
		{
			name: 'flaiover',
			path: 'flaiover',
			kind: 'sveltekit',
			supported: true,
			components: [
				{ ...component(BROKEN), error: 'Unexpected token' },
				component(BUTTON),
				component(SWATCH, SWATCH_PROPS),
				component('src/routes/Chart.svelte')
			]
		},
		{ name: 'flai', path: 'flai', kind: 'go', supported: false, components: [] }
	]
};
const running: ComponentsStatus = {
	enabled: true,
	enable: ENABLE,
	idle_seconds: 600,
	servers: [{ project: 'flaiover', running: true, url: HARNESS, port: 5199, pid: 42 }]
};
const stopped: ComponentsStatus = {
	...running,
	servers: [{ project: 'flaiover', running: false }]
};

type Fake = { postMessage: ReturnType<typeof vi.fn> };
type Posted = Record<string, unknown>;

describe('the components page (S-0439)', () => {
	let c: ReturnType<typeof mount> | undefined;
	beforeEach(() => {
		where.url = new URL('http://localhost/design/components');
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		goto.mockClear();
		followed.kinds = [];
		followed.f = () => {};
		vi.useRealTimers();
		document.body.innerHTML = '';
	});

	const serve = (status: ComponentsStatus = running) =>
		api.mockImplementation(async (url: string) =>
			url === '/api/components'
				? answer({ catalogue, status })
				: answer({ error: `unexpected ${url}` }, 404)
		);
	const q = (testid: string) => document.querySelector(`[data-testid="${testid}"]`);
	const gets = () => api.mock.calls.filter(([url]) => url === '/api/components').length;
	const show = async () => {
		c = mount(ComponentsPage, { target: document.body });
		await settle();
	};
	const click = async (el: Element | null) => {
		(el as HTMLElement).click();
		await settle();
	};
	const text = (e: Element) => e.textContent!.replace(/\s+/g, ' ').trim();
	const named = (b: Element, name: string) =>
		text(b) === name || b.getAttribute('aria-label') === name;
	const buttonNamed = (name: string) =>
		[...document.querySelectorAll('button')].find((b) => named(b, name))!;
	const frames = () =>
		[...document.querySelectorAll('[data-testid="component-frame"]')] as HTMLIFrameElement[];

	/** Gives each frame a fake window, which records what the page posts to it. */
	function fakeWindows(): Fake[] {
		return frames().map((f) => {
			const w: Fake = { postMessage: vi.fn() };
			Object.defineProperty(f, 'contentWindow', { value: w, configurable: true });
			return w;
		});
	}
	/** The harness in a frame posts a message, from the dev server's origin, without settling. */
	const post = (from: Fake, m: Record<string, unknown>) => {
		const e = new MessageEvent('message', {
			data: { source: 'flai-components', version: 1, ...m },
			origin: DEV
		});
		Object.defineProperty(e, 'source', { value: from });
		window.dispatchEvent(e);
	};
	/** The harness in a frame answers, and the page settles. */
	const harness = async (from: Fake, m: Record<string, unknown>) => {
		post(from, m);
		await settle();
	};
	const posted = (w: Fake) => w.postMessage.mock.calls.map(([m]) => m as Posted);

	it('lists each sub-project by folder, an unsupported one with its kind', async () => {
		serve();
		await show();
		expect(document.querySelector('h1')!.textContent).toBe('Components');
		const flaiover = q('component-project-flaiover')!;
		const folder = (f: Element) => ({
			dir: f.querySelector('h3')!.textContent,
			names: [...f.querySelectorAll('button')].map(text)
		});
		const folders = [...flaiover.querySelectorAll('[data-testid="component-folder"]')].map(folder);
		expect(folders).toEqual([
			{ dir: 'src/lib/components', names: ['Broken props unreadable', 'Button'] },
			{ dir: 'src/lib/components/design', names: ['Swatch'] },
			{ dir: 'src/routes', names: ['Chart'] }
		]);
		const flai = q('component-project-flai')!;
		expect(flai.textContent).toContain('go');
		expect(flai.querySelector('[data-testid="component-project-unsupported"]')).not.toBeNull();
		expect(flai.querySelectorAll('button')).toHaveLength(0);
		expect(q('components-frames')).toBeNull();
	});

	it('filters on name and on path, case-insensitively', async () => {
		serve();
		await show();
		const input = document.querySelector<HTMLInputElement>(
			'input[aria-label="Filter components by name or path"]'
		)!;
		const testid = (e: Element) => e.getAttribute('data-testid');
		const listed = () =>
			[...document.querySelectorAll('[data-testid="component-list"] li button')].map(testid);
		input.value = 'BUTT';
		input.dispatchEvent(new Event('input'));
		flushSync();
		expect(listed()).toEqual([`component-${BUTTON}`]);
		// the unsupported sub-project has no match, so it is left out under a filter
		expect(q('component-project-flai')).toBeNull();
		input.value = '/design/';
		input.dispatchEvent(new Event('input'));
		flushSync();
		expect(listed()).toEqual([`component-${SWATCH}`]);
		input.value = 'nothing-like-it';
		input.dispatchEvent(new Event('input'));
		flushSync();
		expect(q('component-list-none')!.textContent).toContain('nothing-like-it');
	});

	it('frames the picked component at the harness URL with the page origin, and keeps it in the URL', async () => {
		serve();
		await show();
		await click(q(`component-${BUTTON}`));
		expect(q(`component-${BUTTON}`)!.getAttribute('aria-current')).toBe('true');
		const [frame] = frames();
		const src = new URL(frame.src);
		expect(src.origin + src.pathname).toBe(HARNESS);
		expect(src.searchParams.get('origin')).toBe(location.origin);
		expect(src.searchParams.get('c')).toBe(BUTTON);
		expect(goto).toHaveBeenCalledWith(
			`/design/components?p=flaiover&c=${encodeURIComponent(BUTTON)}`,
			expect.objectContaining({ replaceState: true })
		);
	});

	it('frames the component the URL names on a reload', async () => {
		where.url = new URL(`http://localhost/design/components?p=flaiover&c=${SWATCH}`);
		serve();
		await show();
		expect(new URL(frames()[0].src).searchParams.get('c')).toBe(SWATCH);
		expect(q(`component-${SWATCH}`)!.getAttribute('aria-current')).toBe('true');
	});

	it('lists a component whose props are unreadable and still frames it', async () => {
		serve();
		await show();
		await click(q(`component-${BROKEN}`));
		expect(q('component-props-error')!.textContent).toContain('Unexpected token');
		expect(new URL(frames()[0].src).searchParams.get('c')).toBe(BROKEN);
	});

	it('posts the theme and the select to the dev server once the harness is ready, and a new pick as a select', async () => {
		serve();
		await show();
		await click(q(`component-${BUTTON}`));
		const [w] = fakeWindows();
		const src = frames()[0].src;
		expect(w.postMessage).not.toHaveBeenCalled();
		await harness(w, { type: 'ready' });
		expect(posted(w).map((m) => m.type)).toEqual(['theme', 'select']);
		expect(posted(w)[0]).toMatchObject({ source: 'flai-components', version: 1, theme: 'light' });
		expect(posted(w)[1]).toMatchObject({ component: BUTTON });
		expect(w.postMessage.mock.calls.every(([, origin]) => origin === DEV)).toBe(true);

		await click(q(`component-${SWATCH}`));
		expect(posted(w).at(-1)).toMatchObject({ type: 'select', component: SWATCH });
		// the frame is not reloaded for a new pick
		expect(frames()[0].src).toBe(src);
	});

	it('shows a harness error in place of the frame, with its file and line, until it renders again', async () => {
		serve();
		await show();
		await click(q(`component-${BUTTON}`));
		const [w] = fakeWindows();
		await harness(w, { type: 'ready' });
		await harness(w, {
			type: 'error',
			component: BUTTON,
			message: 'label is not defined',
			file: BUTTON,
			line: 12,
			column: 4
		});
		const shown = q('component-error')!;
		expect(shown.textContent).toContain('label is not defined');
		expect(q('component-error-place')!.textContent).toBe(`at ${BUTTON}:12:4`);
		expect((q('component-frame-box') as HTMLElement).hidden).toBe(true);
		// still mounted, so the next hot update's render comes back
		expect(frames()).toHaveLength(1);
		await harness(w, { type: 'rendered', component: BUTTON });
		expect(q('component-error')).toBeNull();
		expect((q('component-frame-box') as HTMLElement).hidden).toBe(false);
	});

	it('takes a message only from its own frame', async () => {
		serve();
		await show();
		await click(q(`component-${BUTTON}`));
		const [w] = fakeWindows();
		await harness({ postMessage: vi.fn() }, { type: 'size', width: 300, height: 999 });
		await harness(w, { type: 'size', width: 300, height: 412.4 });
		expect(frames()[0].style.height).toBe('413px');
	});

	it('frames both themes side by side, each sent its own theme', async () => {
		serve();
		await show();
		await click(q(`component-${BUTTON}`));
		await click(buttonNamed('Both'));
		expect(buttonNamed('Both').getAttribute('aria-pressed')).toBe('true');
		expect(q('component-frame-light')).not.toBeNull();
		expect(q('component-frame-dark')).not.toBeNull();
		const [light, dark] = fakeWindows();
		await harness(light, { type: 'ready' });
		await harness(dark, { type: 'ready' });
		expect(posted(light).find((m) => m.type === 'theme')).toMatchObject({ theme: 'light' });
		expect(posted(dark).find((m) => m.type === 'theme')).toMatchObject({ theme: 'dark' });

		await click(buttonNamed('Dark'));
		expect(frames()).toHaveLength(1);
		expect(q('component-frame-dark')).not.toBeNull();
		expect(posted(light).at(-1)).toMatchObject({ type: 'theme', theme: 'dark' });
	});

	it('sizes the frame to the width chosen, or the panel', async () => {
		serve();
		await show();
		await click(q(`component-${BUTTON}`));
		const box = () => q('component-frame-box') as HTMLElement;
		expect(buttonNamed("The panel's width").getAttribute('aria-pressed')).toBe('true');
		expect(box().style.width).toBe('');
		await click(buttonNamed('768 pixels wide'));
		// the frame is 768 pixels inside the box's 1-pixel border
		expect(box().style.width).toBe('770px');
		expect(q('component-frame-light')!.textContent).toContain('768px');
		await click(buttonNamed('375 pixels wide'));
		expect(box().style.width).toBe('377px');
		await click(buttonNamed("The panel's width"));
		expect(box().style.width).toBe('');
	});

	it('offers the host action’s Turn on when the host refuses with 403', async () => {
		const off = { error: 'the action is off', action: 'components', enable: ENABLE };
		api.mockImplementation(async (url: string) =>
			url === '/api/settings' ? answer({ here: true }) : answer(off, 403)
		);
		await show();
		expect(text(q('components-off')!)).toContain(
			'The components host action is off for this project.'
		);
		expect(q('components-off')!.textContent).not.toContain('flai serve enable');
		expect(buttonNamed('Turn on components')).toBeDefined();
	});

	it('offers the host action’s Turn on when the status says it is off, and no Start', async () => {
		const status = { ...stopped, enabled: false };
		api.mockImplementation(async (url: string) =>
			url === '/api/components'
				? answer({ catalogue, status })
				: url === '/api/settings'
					? answer({ here: true })
					: answer({ error: `unexpected ${url}` }, 404)
		);
		await show();
		expect(text(q('components-off')!)).toContain(
			'The components host action is off for this project.'
		);
		expect(q('components-off')!.textContent).not.toContain('flai serve enable');
		expect(buttonNamed('Turn on components')).toBeDefined();
		expect(buttonNamed('Start')).toBeUndefined();
		// the catalogue is still listed
		expect(q(`component-${BUTTON}`)).not.toBeNull();
	});

	it('offers Upgrade flai when it answers 501 with what it needs', async () => {
		api.mockImplementation(async (url: string) =>
			url === '/api/host'
				? answer({ host_enabled: true })
				: answer(
						{
							error: 'This flai cannot show the components yet.',
							needs_flai: {
								what: 'show the components',
								method: 'components.list',
								release: '1.60.0'
							}
						},
						501
					)
		);
		await show();
		const notice = q('components-too-old')!.querySelector('[data-upgrade-notice]')!;
		expect(notice.querySelector('[data-testid="upgrade-need"]')!.textContent).toBe(
			'This flai cannot show the components yet; flai 1.60.0 or newer can.'
		);
		expect(notice.querySelector('[data-testid="action-button"]')!.textContent).toBe('Upgrade flai');
		expect(document.body.textContent).not.toContain('upgrade flai on the host');
		expect(q('component-list')).toBeNull();
	});

	it('starts a stopped dev server for the picked sub-project and frames the component', async () => {
		where.url = new URL(`http://localhost/design/components?p=flaiover&c=${BUTTON}`);
		let release: () => void = () => {};
		api.mockImplementation(async (url: string, init?: RequestInit) => {
			if (url === '/api/components') return answer({ catalogue, status: stopped });
			if (url === '/api/components/start') {
				expect(init?.method).toBe('POST');
				expect(JSON.parse(String(init?.body))).toEqual({ project: 'flaiover' });
				await new Promise<void>((r) => (release = r));
				return answer(running);
			}
			return answer({}, 404);
		});
		await show();
		expect(frames()).toHaveLength(0);
		await click(buttonNamed('Start'));
		expect(q('components-starting')).not.toBeNull();
		release();
		await settle();
		expect(q('components-starting')).toBeNull();
		expect(frames()).toHaveLength(1);
		expect(new URL(frames()[0].src).searchParams.get('c')).toBe(BUTTON);
	});

	it('shows a server that is starting as waiting', async () => {
		serve({ ...running, servers: [{ project: 'flaiover', running: false, starting: true }] });
		await show();
		expect(q('components-starting')).not.toBeNull();
		expect(buttonNamed('Start')).toBeUndefined();
	});

	it("shows a failed start's output whole, and asks the status again for the last error", async () => {
		api.mockImplementation(async (url: string) => {
			if (url === '/api/components')
				return answer({
					catalogue,
					status: { ...stopped, servers: [{ ...stopped.servers[0], last_error: VITE_LINES }] }
				});
			if (url === '/api/components/start') return answer({ error: VITE_LINES }, 500);
			return answer({}, 404);
		});
		await show();
		expect(q('components-last-error')!.textContent).toBe(VITE_LINES);
		expect(gets()).toBe(1);
		await click(buttonNamed('Start'));
		expect(q('components-start-error')!.textContent).toBe(VITE_LINES);
		expect(q('components-start-error')!.tagName).toBe('PRE');
		expect(gets()).toBe(2);
		expect(buttonNamed('Start')).toBeDefined();
	});

	describe('the props panel and the event log (S-0440)', () => {
		const field = <T extends HTMLElement = HTMLInputElement>(name: string) =>
			document.querySelector<T>(`#props-panel-${name}`)!;
		const type = async (el: HTMLInputElement | HTMLTextAreaElement, text: string) => {
			el.value = text;
			el.dispatchEvent(new Event('input', { bubbles: true }));
			await settle();
		};
		// The props the URL was last given, as the page writes it.
		const urlProps = () => {
			const [href] = goto.mock.lastCall as unknown[];
			const url = new URL(String(href), 'http://localhost');
			return { c: url.searchParams.get('c'), props: fromQuery(url.searchParams.get('props')) };
		};
		const box = () => q('component-frame-box') as HTMLElement;
		const entries = () => [...document.querySelectorAll('[data-testid="event-log-entry"]')];

		it("sends the picked component its defaults, logs and snippets, and shows a required prop's want in the frame's place", async () => {
			serve();
			await show();
			await click(q(`component-${SWATCH}`));
			const [w] = fakeWindows();
			await harness(w, { type: 'ready' });
			expect(posted(w).map((m) => m.type)).toEqual(['theme', 'select']);
			expect(posted(w)[1]).toMatchObject({ component: SWATCH, props: { count: 3 }, ...LOGGED });
			expect(urlProps()).toEqual({ c: SWATCH, props: { count: 3 } });
			expect(q('prop-label')!.querySelector('[data-testid="prop-missing"]')).not.toBeNull();
			expect(q('component-missing')!.textContent).toContain('needs a value for label');
			expect(box().hidden).toBe(true);
			// the harness rendering it does not lift the want
			await harness(w, { type: 'rendered', component: SWATCH });
			expect(q('component-missing')).not.toBeNull();
		});

		it('sends each change as props without remounting, keeps it in the URL, and holds back invalid JSON', async () => {
			serve();
			await show();
			await click(q(`component-${SWATCH}`));
			const [w] = fakeWindows();
			await harness(w, { type: 'ready' });
			await type(field('label'), 'Go');
			expect(posted(w).at(-1)).toEqual({
				source: 'flai-components',
				version: 1,
				type: 'props',
				props: { count: 3, label: 'Go' },
				...LOGGED,
				answers: []
			});
			expect(urlProps()).toEqual({ c: SWATCH, props: { count: 3, label: 'Go' } });
			expect(q('component-missing')).toBeNull();
			expect(box().hidden).toBe(false);

			const sent = posted(w).length;
			const written = goto.mock.calls.length;
			await type(field<HTMLTextAreaElement>('items'), '["a",');
			expect(q('prop-items')!.querySelector('[data-testid="prop-error"]')).not.toBeNull();
			expect(field<HTMLTextAreaElement>('items').value).toBe('["a",');
			expect(posted(w)).toHaveLength(sent);
			expect(goto.mock.calls).toHaveLength(written);
			// another prop's change is held back too, until the JSON parses
			await type(field('count'), '4');
			expect(posted(w)).toHaveLength(sent);
			await type(field<HTMLTextAreaElement>('items'), '["a", "b"]');
			expect(posted(w).at(-1)).toMatchObject({
				type: 'props',
				props: { count: 4, label: 'Go', items: ['a', 'b'] }
			});
			await type(field<HTMLTextAreaElement>('children'), 'Hello');
			expect(posted(w).at(-1)).toMatchObject({ props: { children: 'Hello' }, ...LOGGED });

			(q('props-reset') as HTMLElement).click();
			await settle();
			expect(posted(w).at(-1)).toMatchObject({ type: 'props', props: { count: 3 } });
			expect(Object.keys(posted(w).at(-1)!.props as object)).toEqual(['count']);
			expect(urlProps().props).toEqual({ count: 3 });
			expect(q('component-missing')).not.toBeNull();
			// one select: every change went to the component mounted
			expect(posted(w).filter((m) => m.type === 'select')).toHaveLength(1);
		});

		it('renders the props a link gives, and starts another component from its defaults', async () => {
			const props = toQuery({ label: 'Hi', count: 5, items: ['x'] });
			where.url = new URL(
				`http://localhost/design/components?p=flaiover&c=${SWATCH}&props=${props}`
			);
			serve();
			await show();
			expect(field('label').value).toBe('Hi');
			expect(field('count').value).toBe('5');
			expect(JSON.parse(field<HTMLTextAreaElement>('items').value)).toEqual(['x']);
			const [w] = fakeWindows();
			await harness(w, { type: 'ready' });
			expect(posted(w).find((m) => m.type === 'select')).toMatchObject({
				component: SWATCH,
				props: { label: 'Hi', count: 5, items: ['x'] },
				...LOGGED
			});
			expect(q('component-missing')).toBeNull();

			await click(q(`component-${BUTTON}`));
			expect(urlProps()).toEqual({ c: BUTTON, props: {} });
			await click(q(`component-${SWATCH}`));
			expect(field('label').value).toBe('');
			expect(field('count').value).toBe('3');
		});

		it('fills a JSON prop without a literal default with its skeleton, sends it, and resets to it (S-0449)', async () => {
			const skeleton = [{ id: '', tasks: 0 }];
			const stories: ComponentProp = {
				name: 'stories',
				kind: 'array',
				type: 'Story[]',
				required: true,
				skeleton
			};
			const [flaiover, ...others] = catalogue.projects;
			const components = flaiover.components.map((x) =>
				x.path === SWATCH ? component(SWATCH, [stories]) : x
			);
			const listed = { projects: [{ ...flaiover, components }, ...others] };
			api.mockImplementation(async (url: string) =>
				url === '/api/components'
					? answer({ catalogue: listed, status: running })
					: answer({ error: `unexpected ${url}` }, 404)
			);
			await show();
			await click(q(`component-${SWATCH}`));
			const [w] = fakeWindows();
			await harness(w, { type: 'ready' });
			expect(JSON.parse(field<HTMLTextAreaElement>('stories').value)).toEqual(skeleton);
			expect(posted(w)[1]).toMatchObject({
				type: 'select',
				component: SWATCH,
				props: { stories: skeleton }
			});
			expect(urlProps()).toEqual({ c: SWATCH, props: { stories: skeleton } });
			expect(q('component-missing')).toBeNull();
			expect(box().hidden).toBe(false);

			await type(field<HTMLTextAreaElement>('stories'), '[{"id": "S-1", "tasks": 2}]');
			expect(posted(w).at(-1)).toMatchObject({
				type: 'props',
				props: { stories: [{ id: 'S-1', tasks: 2 }] }
			});
			(q('props-reset') as HTMLElement).click();
			await settle();
			expect(posted(w).at(-1)).toMatchObject({ type: 'props', props: { stories: skeleton } });
			expect(JSON.parse(field<HTMLTextAreaElement>('stories').value)).toEqual(skeleton);
		});

		it("lists the calls of the component's function props, and clears them on another pick", async () => {
			serve();
			await show();
			await click(q(`component-${SWATCH}`));
			const [w] = fakeWindows();
			await harness(w, { type: 'ready' });
			expect(q('event-log-none')).not.toBeNull();
			await harness(w, { type: 'event', component: SWATCH, name: 'onpick', args: [2] });
			await harness(w, { type: 'event', component: SWATCH, name: 'onpick', args: [{ n: 3 }] });
			// a late call of the component picked before is not its
			await harness(w, { type: 'event', component: BUTTON, name: 'onclick', args: [] });
			expect(entries().map((e) => e.querySelector('code')!.textContent)).toEqual([
				'[{"n":3}]',
				'[2]'
			]);
			expect(entries()[0].textContent).toContain('onpick');
			expect(entries()[0].querySelector('time')).not.toBeNull();
			// a burst of calls, posted with no settling between them (I-0319), lands whole
			for (let i = 0; i < 55; i++)
				post(w, { type: 'event', component: SWATCH, name: 'onpick', args: [i] });
			await settle();
			expect(entries()).toHaveLength(50);
			// the newest first, the oldest dropped past the cap of 50
			expect(entries().map((e) => e.querySelector('code')!.textContent)).toEqual(
				Array.from({ length: 50 }, (_, k) => `[${54 - k}]`)
			);

			await click(q(`component-${BUTTON}`));
			expect(entries()).toHaveLength(0);
		});
	});

	describe('the answers (S-0476)', () => {
		const PATH = 'design/components/flaiover/src/lib/components/design/Swatch.examples.json';
		const THREADS: ComponentAnswer[] = [
			{ path: '/api/threads', body: [{ id: 'TH-1', title: 'Which width?' }] },
			{ path: '/api/events', events: [{ event: 'change', data: { kind: 'thread' } }] }
		];
		const ANSWERED: ComponentExample = {
			name: 'Answered',
			props: { label: 'Go' },
			answers: THREADS
		};
		const PLAIN: ComponentExample = { name: 'Plain', props: { label: 'Hi' } };
		let saved: unknown[] = [];

		/** Serves the catalogue with SWATCH's examples, and takes each save of one. */
		function serveExamples() {
			const [flaiover, ...others] = catalogue.projects;
			const components = flaiover.components.map((x) =>
				x.path === SWATCH ? { ...x, examples: [ANSWERED, PLAIN], examples_path: PATH } : x
			);
			const listed = { projects: [{ ...flaiover, components }, ...others] };
			saved = [];
			api.mockImplementation(async (url: string, init?: RequestInit) => {
				if (url === '/api/components') return answer({ catalogue: listed, status: running });
				if (url === '/api/components/examples' && init?.method === 'PUT') {
					const { example } = JSON.parse(String(init.body));
					saved.push(example);
					return answer({ examples: [ANSWERED, PLAIN, example] });
				}
				return answer({ error: `unexpected ${url}` }, 404);
			});
		}
		const area = () => q('components-answers-text') as HTMLTextAreaElement;
		const type = async (text: string) => {
			area().value = text;
			area().dispatchEvent(new Event('input', { bubbles: true }));
			await settle();
		};
		/** Frames SWATCH, with the harness ready. */
		async function framed() {
			serveExamples();
			await show();
			await click(q(`component-${SWATCH}`));
			const [w] = fakeWindows();
			await harness(w, { type: 'ready' });
			return w;
		}
		/** Saves the panels as the example name. */
		async function saveAs(name: string) {
			await click(q('example-save-as'));
			const input = q('example-name') as HTMLInputElement;
			input.value = name;
			input.dispatchEvent(new Event('input', { bubbles: true }));
			flushSync();
			(q('example-save-form') as HTMLFormElement).requestSubmit();
			await settle();
		}

		it('sends none on the select, and loads and sends the answers of the example chosen', async () => {
			const w = await framed();
			expect(q('components-answers')!.querySelector('h3')!.textContent).toBe('Answers');
			expect(area().value).toBe('');
			expect(posted(w).at(-1)).toMatchObject({ type: 'select', component: SWATCH, answers: [] });

			await click(q('example-Answered'));
			expect(JSON.parse(area().value)).toEqual(THREADS);
			expect(posted(w).at(-1)).toEqual({
				source: 'flai-components',
				version: 1,
				type: 'props',
				props: { count: 3, label: 'Go' },
				...LOGGED,
				answers: THREADS
			});
			// the answers stay out of the URL, which keeps the props alone
			const [href] = goto.mock.lastCall as unknown[];
			const url = new URL(String(href), 'http://localhost');
			expect([...url.searchParams.keys()].sort()).toEqual(['c', 'p', 'props']);
			expect(fromQuery(url.searchParams.get('props'))).toEqual({ count: 3, label: 'Go' });

			// a reloaded harness is sent them again
			w.postMessage.mockClear();
			await harness(w, { type: 'ready', component: SWATCH });
			expect(posted(w).at(-1)).toMatchObject({ type: 'props', answers: THREADS });

			await click(q('example-Plain'));
			expect(area().value).toBe('');
			expect(posted(w).at(-1)).toMatchObject({
				type: 'props',
				props: { label: 'Hi' },
				answers: []
			});
		});

		it('sends an edit of the answers at once, with the props as they stand', async () => {
			const w = await framed();
			const field = document.querySelector<HTMLInputElement>('#props-panel-label')!;
			field.value = 'Go';
			field.dispatchEvent(new Event('input', { bubbles: true }));
			await settle();
			const edited = [{ path: '/api/board', status: 503, body: 'down' }];
			await type(JSON.stringify(edited));
			expect(posted(w).at(-1)).toEqual({
				source: 'flai-components',
				version: 1,
				type: 'props',
				props: { count: 3, label: 'Go' },
				...LOGGED,
				answers: edited
			});
			// blank is none
			await type('  ');
			expect(posted(w).at(-1)).toMatchObject({ type: 'props', answers: [] });
			expect(posted(w).filter((m) => m.type === 'select')).toHaveLength(1);
		});

		it('shows text that does not parse, or is not an array, with its error and sends nothing', async () => {
			const w = await framed();
			await click(q('example-Answered'));
			const sent = posted(w).length;
			await type('[{"path": ');
			expect(q('components-answers-error')!.textContent).toMatch(
				/^\s*Invalid JSON: .+; not sent\.\s*$/
			);
			expect(area().value).toBe('[{"path": ');
			expect(area().getAttribute('aria-invalid')).toBe('true');
			expect(posted(w)).toHaveLength(sent);
			await type('{"path": "/api/threads"}');
			expect(q('components-answers-error')!.textContent!.trim()).toBe('Not an array; not sent.');
			expect(posted(w)).toHaveLength(sent);
			// a change of props meanwhile goes with the answers last sent
			const field = document.querySelector<HTMLInputElement>('#props-panel-label')!;
			field.value = 'Stop';
			field.dispatchEvent(new Event('input', { bubbles: true }));
			await settle();
			expect(posted(w).at(-1)).toMatchObject({ props: { label: 'Stop' }, answers: THREADS });
			await type('[]');
			expect(q('components-answers-error')).toBeNull();
			expect(posted(w).at(-1)).toMatchObject({ type: 'props', answers: [] });
		});

		it('empties the answers on another pick', async () => {
			const w = await framed();
			await click(q('example-Answered'));
			await click(q(`component-${BUTTON}`));
			expect(area().value).toBe('');
			expect(posted(w).at(-1)).toMatchObject({ type: 'select', component: BUTTON, answers: [] });
			await click(q(`component-${SWATCH}`));
			expect(area().value).toBe('');
			expect(posted(w).at(-1)).toMatchObject({ type: 'select', component: SWATCH, answers: [] });
		});

		it('saves the answers with the example, and leaves them out when there are none', async () => {
			await framed();
			await click(q('example-Answered'));
			await saveAs('With threads');
			expect(saved.at(-1)).toMatchObject({
				name: 'With threads',
				props: { count: 3, label: 'Go' },
				answers: THREADS
			});
			await type('');
			await saveAs('Without');
			expect(saved.at(-1)).toMatchObject({ name: 'Without', props: { count: 3, label: 'Go' } });
			expect(saved.at(-1)).not.toHaveProperty('answers');
		});
	});

	describe('the tried tokens (S-0441)', () => {
		const colour = (name: string, hex: string): DesignToken => ({
			path: `color.${name}`,
			type: 'color',
			value: { colorSpace: 'srgb', hex },
			css: hex,
			variables: [{ name: `--color-${name}`, value: hex }],
			line: 1
		});
		const tokens = [colour('background', '#ffffff'), colour('primary', '#2563eb')];
		// a plain token file: its one value serves both themes
		const design: DesignSystem = {
			path: 'design/system/design-system.tokens.json',
			exists: true,
			guidance: 'design/system/design-system.md',
			headings: [],
			resolver: false,
			themes: [
				{ name: 'light', tokens },
				{ name: 'dark', tokens }
			],
			problems: [],
			css: '',
			tailwind: '',
			contrast: []
		};
		const primary = (hex: string) => ({ 'light:color.primary': colorFromHex(hex) });
		// The tokens message a draft of primary at hex gives: dark is light's, so it carries none.
		const triedTokens = (hex: string) => ({
			source: 'flai-components',
			version: 1,
			type: 'tokens',
			light: { '--color-background': '#ffffff', '--color-primary': hex },
			dark: {}
		});
		const EMPTY = { source: 'flai-components', version: 1, type: 'tokens', light: {}, dark: {} };
		const KEY = draftKey(null);

		const serveTried = () =>
			api.mockImplementation(async (url: string) => {
				if (url === '/api/components') return answer({ catalogue, status: running });
				if (url === '/api/design') return answer(design);
				return answer({ error: `unexpected ${url}` }, 404);
			});
		const designGets = () => api.mock.calls.filter(([url]) => url === '/api/design').length;
		/** Another tab writes the draft, or clears it with null. */
		const fromAnotherTab = async (newValue: string | null) => {
			window.dispatchEvent(
				new StorageEvent('storage', { key: KEY, newValue, storageArea: localStorage })
			);
			await settle();
		};
		const tokensSent = (w: Fake) => posted(w).filter((m) => m.type === 'tokens');
		/** Frames the button, and the harness is ready. */
		const framed = async () => {
			await click(q(`component-${BUTTON}`));
			const [w] = fakeWindows();
			await harness(w, { type: 'ready' });
			return w;
		};

		afterEach(() => localStorage.clear());

		it('sends a kept draft as tokens before the component, and says it shows tried tokens', async () => {
			localStorage.setItem(KEY, JSON.stringify(primary('#ff0000')));
			serveTried();
			await show();
			expect(designGets()).toBe(1);
			// a plain token file needs no raw text to carry a light edit into dark
			expect(api.mock.calls.some(([url]) => url === '/api/design/tokens')).toBe(false);
			const w = await framed();
			expect(posted(w).map((m) => m.type)).toEqual(['theme', 'tokens', 'select']);
			expect(posted(w)[1]).toEqual(triedTokens('#ff0000'));
			expect(text(q('components-tried')!)).toContain('Showing tried tokens');
			expect(buttonNamed('Drop tried tokens')).toBeDefined();
		});

		it("reads nothing and sends nothing without a draft, then follows another tab's draft", async () => {
			serveTried();
			await show();
			const w = await framed();
			expect(designGets()).toBe(0);
			expect(tokensSent(w)).toHaveLength(0);
			expect(q('components-tried')).toBeNull();

			await fromAnotherTab(JSON.stringify(primary('#ff0000')));
			expect(designGets()).toBe(1);
			expect(posted(w).at(-1)).toEqual(triedTokens('#ff0000'));
			expect(q('components-tried')).not.toBeNull();

			await fromAnotherTab(JSON.stringify(primary('#00ff00')));
			// the saved tokens are read once while the draft lasts
			expect(designGets()).toBe(1);
			expect(posted(w).at(-1)).toEqual(triedTokens('#00ff00'));

			// saved or discarded on the Design page: the frame is told to drop them
			await fromAnotherTab(null);
			expect(posted(w).at(-1)).toEqual(EMPTY);
			expect(q('components-tried')).toBeNull();
			await fromAnotherTab(JSON.stringify(primary('#0000ff')));
			// a later draft is laid over the tokens saved by then
			expect(designGets()).toBe(2);
			expect(posted(w).at(-1)).toEqual(triedTokens('#0000ff'));
		});

		it('drops the draft and the tried tokens on request', async () => {
			localStorage.setItem(KEY, JSON.stringify(primary('#ff0000')));
			serveTried();
			await show();
			const w = await framed();
			await click(buttonNamed('Drop tried tokens'));
			expect(localStorage.getItem(KEY)).toBeNull();
			expect(posted(w).at(-1)).toEqual(EMPTY);
			expect(q('components-tried')).toBeNull();
		});

		it('sends the tried tokens again on each ready, so a reloaded harness keeps them', async () => {
			localStorage.setItem(KEY, JSON.stringify(primary('#ff0000')));
			serveTried();
			await show();
			const w = await framed();
			const before = posted(w).length;
			await harness(w, { type: 'ready' });
			const again = posted(w).slice(before);
			expect(again.map((m) => m.type)).toEqual(['theme', 'tokens', 'select']);
			expect(tokensSent(w)).toEqual([triedTokens('#ff0000'), triedTokens('#ff0000')]);
		});

		it('reads the saved tokens again on a document change while a draft is kept', async () => {
			localStorage.setItem(KEY, JSON.stringify(primary('#ff0000')));
			serveTried();
			await show();
			expect(designGets()).toBe(1);
			followed.f();
			await settle();
			expect(designGets()).toBe(2);
		});
	});

	describe("a story's worktree (S-0442)", () => {
		const STORY = 'S-0442';
		const STORY_HARNESS = 'http://127.0.0.1:5299/__flai/components/';
		const board = {
			...baselineFlow,
			columns: {
				ready: [{ id: 'S-0443', type: 'story', title: 'Examples', status: 'ready' }],
				'in-progress': [
					{ id: STORY, type: 'story', title: "A story's worktree", status: 'in-progress' }
				],
				review: [{ id: 'S-0440', type: 'story', title: 'Props', status: 'review' }]
			}
		};
		// main's dev server runs; the story's is its own, on another port
		const both: ComponentsStatus = {
			...running,
			servers: [
				running.servers[0],
				{ project: 'flaiover', story: STORY, running: true, url: STORY_HARNESS, port: 5299 }
			]
		};
		const diff = {
			story: STORY,
			files: [
				{ path: `flaiover/${BUTTON}`, status: 'modified' },
				{ path: 'flaiover/src/lib/explorer/changed.ts', status: 'added' }
			]
		};
		let posts: unknown[] = [];
		const serveStory = (status: ComponentsStatus = both) => {
			posts = [];
			api.mockImplementation(async (url: string, init?: RequestInit) => {
				if (url === '/api/board') return answer(board);
				if (url === '/api/components' || url === `/api/components?story=${STORY}`)
					return answer({ catalogue, status });
				if (url === `/api/items/${STORY}/diff`) return answer(diff);
				if (url === '/api/components/start') {
					posts.push(JSON.parse(String(init?.body)));
					return answer(status);
				}
				return answer({ error: `unexpected ${url}` }, 404);
			});
		};
		const urls = () => api.mock.calls.map(([url]) => url as string);
		const select = () => q('source-picker-select') as HTMLSelectElement;
		const choose = async (value: string) => {
			select().value = value;
			select().dispatchEvent(new Event('change', { bubbles: true }));
			await settle();
		};
		const lastUrl = () => String((goto.mock.lastCall as unknown[])[0]);

		it('offers Main and the stories in progress or in review, Main picked without a story', async () => {
			serveStory();
			await show();
			expect([...select().options].map((o) => o.value)).toEqual(['', STORY, 'S-0440']);
			expect(select().value).toBe('');
			expect(q('source-changed')).toBeNull();
			expect(urls()).not.toContain(`/api/items/${STORY}/diff`);
		});

		it('reads the story the URL names from its worktree, and lists first, marked, the components its branch changes', async () => {
			where.url = new URL(
				`http://localhost/design/components?story=${STORY}&p=flaiover&c=${SWATCH}`
			);
			serveStory();
			await show();
			expect(select().value).toBe(STORY);
			expect(urls()).toContain(`/api/components?story=${STORY}`);
			expect(urls()).not.toContain('/api/components');
			expect(urls()).toContain(`/api/items/${STORY}/diff`);
			const marked = [...document.querySelectorAll('[data-testid^="source-changed-src/"]')];
			expect(marked.map((b) => b.getAttribute('data-testid'))).toEqual([
				`source-changed-${BUTTON}`
			]);
			expect(marked[0].querySelector('[data-testid="source-changed-mark"]')).not.toBeNull();
			// in the catalogue too, the changed component comes first in its folder, marked
			const folder = q('component-folder')!;
			const listed = [...folder.querySelectorAll('button')];
			expect(listed.map((b) => b.getAttribute('data-testid'))).toEqual([
				`component-${BUTTON}`,
				`component-${BROKEN}`
			]);
			expect(listed[0].querySelector('[data-testid="component-changed-mark"]')).not.toBeNull();
			expect(listed[1].querySelector('[data-testid="component-changed-mark"]')).toBeNull();
			// the frame is the story's dev server's
			expect(new URL(frames()[0].src).origin + new URL(frames()[0].src).pathname).toBe(
				STORY_HARNESS
			);
			await click(marked[0]);
			expect(q(`component-${BUTTON}`)!.getAttribute('aria-current')).toBe('true');
			expect(new URL(lastUrl(), 'http://localhost').searchParams.get('story')).toBe(STORY);
		});

		it('keeps the source chosen in the URL and reads it afresh, Main as no story', async () => {
			where.url = new URL(`http://localhost/design/components?p=flaiover&c=${BUTTON}`);
			serveStory();
			await show();
			expect(new URL(frames()[0].src).origin).toBe(DEV);
			await choose(STORY);
			expect(lastUrl()).toBe(
				`/design/components?p=flaiover&c=${encodeURIComponent(BUTTON)}&story=${STORY}`
			);
			expect(urls()).toContain(`/api/components?story=${STORY}`);
			expect(new URL(frames()[0].src).origin).toBe('http://127.0.0.1:5299');
			expect(q(`source-changed-${BUTTON}`)).not.toBeNull();
			await choose('');
			expect(lastUrl()).toBe(`/design/components?p=flaiover&c=${encodeURIComponent(BUTTON)}`);
			expect(urls().at(-1)).toBe('/api/components');
			expect(new URL(frames()[0].src).origin).toBe(DEV);
			expect(q('source-changed')).toBeNull();
		});

		it("starts the story's dev server while only main's runs", async () => {
			where.url = new URL(`http://localhost/design/components?story=${STORY}`);
			serveStory(running);
			await show();
			expect(buttonNamed('Start')).toBeDefined();
			await click(buttonNamed('Start'));
			expect(posts).toEqual([{ project: 'flaiover', story: STORY }]);
		});

		it("says when the story's branch cannot be read, and still lists its catalogue", async () => {
			where.url = new URL(`http://localhost/design/components?story=${STORY}`);
			serveStory();
			const served = api.getMockImplementation()!;
			api.mockImplementation(async (url: string, init?: RequestInit) =>
				url.endsWith('/diff')
					? answer({ error: `${STORY} has no branch story/${STORY}` }, 400)
					: served(url, init)
			);
			await show();
			expect(q('source-changed-error')!.textContent).toContain('has no branch');
			expect(q(`component-${BUTTON}`)).not.toBeNull();
		});
	});

	it('asks the status again every minute, and on a change to the project', async () => {
		vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] });
		serve();
		await show();
		expect(gets()).toBe(1);
		await vi.advanceTimersByTimeAsync(59_000);
		await settle();
		expect(gets()).toBe(1);
		await vi.advanceTimersByTimeAsync(1_000);
		await settle();
		expect(gets()).toBe(2);
		expect(followed.kinds).toEqual([['document']]);
		followed.f();
		await settle();
		expect(gets()).toBe(3);
		unmount(c!);
		c = undefined;
		await vi.advanceTimersByTimeAsync(120_000);
		expect(gets()).toBe(3);
	});
});
